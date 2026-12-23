---
id: cka-l-3.2b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.2]
lang: ja
title: "制御されたclient requestによるNetworkPolicy適用確認"
summary: "ライブprobeでpolicy適用を確認し、blockされたflowをdebugし、policy間の相互作用を考慮します。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/declare-network-policy/
    title: "Declare Network Policy (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Define access label and test again", "wget --spider"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/network-policies/
    title: "Network Policies (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["implicitly allowed", "Existing connections", "Pod lifecycle"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/dns-debugging-resolution/
    title: "Debugging DNS Resolution (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["nslookup kubernetes.default", "Check if the DNS pod is running"]
---

:::brief ポリシー変更が受理されたのでトラフィックテストが必要
ステージングの reports API は、ラベル付きワーカーからのリクエストを受け入れ、ラベルなしの診断 Pod からの同じリクエストを拒否する必要があります。API には Ready なバックエンドがあります。別のロールアウトで、ワーカーも egress ポリシーの対象になりました。クライアントの DNS 問題と宛先の ingress フィルタを分けて見極められる許可・拒否の比較テストを計画します。
:::

## 変更前に期待する観測結果を定義する

ポリシーテストには、成功が期待されるクライアントと失敗が期待されるクライアントが必要です。既知の承認済みテスト Pod、管理下の宛先、安全なアプリケーションエンドポイントを使います。正確な namespace、Pod ラベル、アドレス、宛先ポート、プロトコル、アプリケーションパスを書き留めます。2 つのプローブで要求する Service とパスを同一に保ちます。拒否側クライアントで別ポートや別 Service を要求すると、ネットワークポリシー以外の入力まで変わってしまいます。

フィクスチャが新しい場合は先に正常なベースラインを記録します。Ready なバックエンドと機能するアプリケーションエンドポイントがあることを確認します。プラグインの強制機能を初めて確認するときは、期待する差が公式ドキュメントにあるセレクターや承認済みラベルによって生じるようにします。ポリシー変更前にどちらの送信元も到達できないなら、ベースラインを戻すか別のテストフィクスチャを選びます。もともとタイムアウトしていたリクエストでは、分離ルール適用後のタイムアウトに十分な意味がありません。

[公式のポリシー演習](https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/declare-network-policy/#test-the-service-by-accessing-it-from-another-pod)は BusyBox の `wget` で `nginx` にアクセスします。ポリシー適用後、クライアントのラベルを変えて同じ宛先を再試行します。この例では両プローブ Pod が専用のステージング namespace にすでに存在し、BusyBox イメージに `wget` と `nslookup` が含まれています。実際のフィクスチャの Service 名、確認済みクラスタドメイン、ラベルに置き換えてください。以下のコマンドはリソース定義を変更しません。

```bash
kubectl -n reports-test get pods --show-labels -o wide
kubectl -n reports-test get networkpolicies -o yaml
kubectl -n reports-test get endpointslices -l kubernetes.io/service-name=nginx
kubectl -n reports-test exec probe-allowed -- wget --spider --timeout=2 http://nginx/
kubectl -n reports-test exec probe-denied -- wget --spider --timeout=2 http://nginx/
```

短いタイムアウトはこのステージング対象に適した値です。想定されるサービス遅延に応じて増やしてください。各コマンドの終了ステータスとメッセージを記録します。通常の HTTP 応答があれば、トランスポート接続は HTTP アプリケーションまたはプロキシへ到達しています。403 ステータスはすでにアプリケーションからの応答であり認可チェック由来の可能性があるため、NetworkPolicy が接続を遮断した証拠にはなりません。拒否された接続の正確な症状は実装によって異なるため、プローブ結果を観測したポリシーおよびネットワークプラグインの許可された診断結果と照合します。

ロールアウト中にワークロードが移動している場合は、プローブ前後でクライアントの識別子とラベルを記録します。Kubernetes API 名だけでは両テストを同じ Pod が処理したとは言えず、実装によってノードローカルや hostNetwork トラフィックの扱いが異なる場合もあります。共有ステージングクラスタでラベルを検証変数にするなら、同じ namespace かつ同等の配置のテスト Pod を使います。意図するルールが namespace ピアを使う場合は、実際のパートナー namespace と、想定ピア選択だけが異なる同等構成の拒否側 namespace を使います。

プローブがアプリケーションに到達するには、名前解決、トランスポート、アプリケーションハンドラーが必要です。テスト中にエンドポイントの readiness が変化し得るため、コマンド記録と併せて選択バックエンド集合を保存します。1 回目のタイムアウトと次の成功の差は、バックエンド可用性やレプリカ間の違いが原因かもしれません。ラベルの差と結論づける前に安定した期間に両リクエストを繰り返し、バックエンドの証拠を残します。テストするのは実際の対象 TCP 接続です。Kubernetes NetworkPolicy における ICMP の挙動は実装依存であり、ping は別のテストです。

Service が複数のリスナーを束ねている場合は承認済みのアプリケーションパスを使います。別ポートのヘルスリスナーへの成功だけではアプリケーションポートの到達性を検証できません。

## DNS 到達性とアプリケーションポートへのアクセスを切り分ける

承認済みプローブが名前を解決できなくなったら、まずその Pod から既知の内部名を確認します。[DNS 診断タスク](https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/dns-debugging-resolution/#check-the-local-dns-configuration-first)は呼び出し元のリゾルバー設定と `nslookup kubernetes.default` を別の証拠として使います。ホスト名テストの失敗には名前解決の依存関係と接続の依存関係の両方が含まれます。ホスト名ベースのルーティングを必要としない承認済みフィクスチャでは、Service IP を確認することで両者を分離できます。

```bash
kubectl -n reports-test exec probe-allowed -- cat /etc/resolv.conf
kubectl -n reports-test exec probe-allowed -- nslookup kubernetes.default
kubectl -n reports-test get service nginx
```

クライアントが実際の Service アドレスとポートに到達できるのに名前解決だけタイムアウトする場合は、対象 Pod の DNS 到達性を調べます。実効 egress ルールを設定済みリゾルバー宛てトラフィック、およびリゾルバー実際の宛先周りのプラグイン挙動と比較します。Service テストが意図したホスト名や TLS サーバー名でしか動かない場合は、テストにその要件を残します。生 IP へのリクエストはリスナーに届いても別の理由でアプリ側のルーティングチェックに失敗し得ます。承認済み DNS 接続を復旧させる必要がある場合は、導入済み DNS 経路と必要なトランスポートプロトコルだけにルールを絞ります。DNS 処置の後に両方のアプリケーションプローブを繰り返します。

| 観測結果 | 次に確認する証拠 |
|---|---|
| 正常な DNS の下で期待呼び出し元が成功し制限側が失敗する | 全適用ポリシーのピアとポートを確認し、新規接続で再テスト |
| 両呼び出し元が意図アドレスを解決できるのに両方失敗する | エンドポイント、ポート、アプリを確認し、続けて送信元 egress と宛先 ingress の組み合わせを確認 |
| 期待呼び出し元が既知名を一切解決できない | 割り当てられたリゾルバーと選択中の egress ポリシーを確認 |
| 制限側の呼び出し元がまだ成功する | 重複する許可ルールと強制の前提条件を確認 |

## ポリシー変更と接続の寿命を考慮する

選択された各方向は許可ルールの和集合を反映します。制限的に見える新ポリシーでも、すでに接続を許可している別ポリシーを上書きできません。namespace 全体への許可を含め、適用される全ルールを読みます。両端のライブなラベルを評価します。期待した名前のテスト Pod に必要なアクセスラベルが抜けている場合や、Service 名は同じでも新しい Deployment リビジョンがラベルや namespace を変えている場合があります。

ポリシーコントローラーとプラグインは変更を非同期に適用します。実装が変更を処理した承認済み証拠を確認してから、安定した Pod でプローブを繰り返します。変更中の既存接続の扱いは Kubernetes 仕様上実装依存です。特に長時間接続のプールを持つアプリケーションでは、試行ごとに新しい接続を開いてテストします。2 人目のオペレーターが再現できるよう、対象クライアント識別子、ポリシーリビジョン、テスト時刻、アプリケーション結果を記録します。

どちらかの端でバージョンやラベルが変わったときも同じテストを実行します。ポリシーオブジェクトが残っていてもライブセレクターが一致しなくなると、新しいポリシーリビジョンなしに Pod の実効制約が変化します。選択されたバックエンドのラベル、期待する全レプリカが対象に入っているか、意図しないクライアントが別のピア項目に一致していないか確認します。期待した拒否が失敗した場合は、対象ラボのレビュー済み構成を復元し再テストしてから改訂ポリシーの有効性を宣言します。

```oca-lab
{
  "id":"cka-l-3-2b-policy-verification",
  "type":"branch",
  "title":"ポリシー変更の両側を検証する",
  "prompt":"許可されたテストクライアントはステージングの Service IP に到達できます。同じクライアントが既知の内部名を照会するとタイムアウトします。",
  "trademark":"Kubernetes 公式ドキュメントに基づくブラウザーシミュレーションです。Kubernetes は The Linux Foundation の商標です。OpenCert Academy は The Linux Foundation と提携していません。",
  "start":"resolve",
  "nodes":{
    "resolve":{
      "prompt":"次に限定チェックを導くべき観測結果はどれですか。",
      "choices":[
        {"label":"影響を受けた Pod の設定済みリゾルバーと egress ルールを確認する","verdict":"best","next":"verify","outcome":"シミュレーション上のワーカーの egress ポリシーに必要な DNS トラフィックが抜けています","explain":"Service IP の結果と DNS の結果によって 2 つの依存関係を切り分けられます。"},
        {"label":"宛先 ingress ポリシーで全クライアントを許可としてラベル付けする","verdict":"avoid","outcome":"制限された DNS 経路は未確認のままです","explain":"アプリケーションの ingress を広げても Pod のリゾルバーはテストできません。"}
      ]
    },
    "verify":{
      "prompt":"限定的な DNS 修正によって既知の内部名前解決が復旧しました。元のアクセス要件をどう検証しますか。",
      "choices":[
        {"label":"両クライアントから新しい接続で同じアプリケーションリクエストを繰り返す","verdict":"best","outcome":"許可されたリクエストは成功し、制限されたリクエストは失敗したままです","explain":"宛先とリクエストを一定に保つことでポリシーによる違いが明確になります。"},
        {"label":"最初の DNS 解決成功後にテストを完了する","verdict":"avoid","outcome":"アプリケーションアクセスと期待する拒否が未測定のままです","explain":"DNS 応答はアプリケーションへのトランスポートアクセスを検証しません。"}
      ]
    }
  }
}
```

:::exam-lens 両側から実際の制約をテストする
許可されたテストクライアントと制限されたテストクライアントで同じ安定したリクエストを使います。タイムアウトを解釈する前に、DNS、エンドポイントの readiness、ポリシー選択を独立して検証します。
:::
