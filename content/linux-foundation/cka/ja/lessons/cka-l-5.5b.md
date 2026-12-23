---
id: cka-l-5.5b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-5.5]
lang: ja
title: "Network debugging総まとめ: DNS、policy、pathの組み合わせ"
summary: "DNS、NetworkPolicy、endpoint、routingの証拠を組み合わせて、複合的なnetworking incidentを解決します。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/dns-debugging-resolution/
    title: "Debugging DNS Resolution (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["nslookup kubernetes.default", "Check if the DNS pod is running"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/network-policies/
    title: "Network Policies (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["implicitly allowed", "both the egress policy"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-application/debug-service/
    title: "Debug Services (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Does the Service have any EndpointSlices?", "Does the Service work by IP?"]
---

:::brief メンテナンス後に 2 つの利用者で別々の障害が発生した
ロールアウト後、定期レポートのクライアントはどの内部名も解決できなくなりました。請求書クライアントは API 名を解決できるのに接続失敗を受け取っています。リリースではレポート用 namespace の egress ポリシーが変更され、新しい請求書 Pod が展開されました。各症状が何を示すのか、そして 2 つの障害を切り分ける確認手順を決めます。
:::

## クライアントごとに個別のベースラインを保持する

各設定修正の前後で、同じ宛先、ポート、プロトコルを測定します。まずクライアント Pod のアイデンティティ、namespace、ラベル、ノード、DNS ポリシー、対象 Service を記録します。コンテナに必要なツールがあり承認されている場合は、影響を受けたワークロードからテストを実行します。デバッグ用 Pod はラベル、DNS 設定、namespace、ノード配置が異なることがあります。比較対象として使う際はそれらの違いを記録します。デバッグ Pod から到達できてワークロードから到達できない場合は、トラフィック経路のどこが異なるか特定します。

影響を受けているレポートクライアントから既知の内部名を確認します。[Kubernetes の DNS 診断ガイド](https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/dns-debugging-resolution/#check-the-local-dns-configuration-first)では `kubernetes.default` のテストと診断 Pod のリゾルバー設定確認を行います。以下の読み取り専用コマンドは既存のレポートクライアント向けに応用したものです。既知のテストで解決される名前もクライアントのクラスタ DNS 検索設定に依存します。

```bash
kubectl -n reports exec report-client -- cat /etc/resolv.conf
kubectl -n reports exec report-client -- nslookup kubernetes.default
kubectl -n kube-system get service kube-dns
kubectl -n kube-system get pods -l k8s-app=kube-dns -o wide
```

DNS ガイドでは CoreDNS の確認に `kube-dns` Service 名と `k8s-app=kube-dns` ラベルを使っています。Pod のリゾルバー設定にある実際のアドレスを確認します。環境によってはノードローカルキャッシュやカスタム DNS 経路を使います。その構成に対応する Service と Pod を照会します。正常な比較対象でも同じ内部名が期待されるサーバー経由で解決されるか確認します。応答がタイムアウトか、ネガティブ応答か、有効だが想定外のアドレスかを記録します。パターンによって次の確認先が異なります。

テスト用のクラスタ名は解決できるのにアプリケーション名が失敗する場合は、照会した名前、検索サフィックス、期待するレコードを比較します。別 namespace からのテストでは同じ短縮名が別サフィックスで解決される場合があります。チケットにはサーバー名と照会名を含めた成功例と失敗例を 1 つずつ残します。その Pod からの照会が一切応答を得ない場合は、グローバルな DNS 設定を編集する前に正常なクライアントとリゾルバー到達性を比較します。上流解決だけで失敗する場合は別の症状です。内部名が解決できて外部転送だけ失敗することもあるため、内部 DNS 障害と決めつける前に該当する名前区分を確認します。

## 適用済みのラベルと egress・ingress を比較する

NetworkPolicy は対応するネットワークプラグインに依存します。送信元を選択する egress ポリシーと宛先を選択する ingress ポリシーを確認します。分離は各方向で独立して効きます。分離された方向では、該当する全ポリシーの許可ルールが許可集合に寄与します。クライアントの egress とバックエンドの ingress の両方が分離されている場合、双方が意図した接続の開始を許可する必要があります。許可された接続への返信は暗黙に許可されます。逆方向から新しく開く接続には独自のポリシー判定が適用されます。

```bash
kubectl get namespaces reports invoices kube-system --show-labels
kubectl -n reports get pods --show-labels -o wide
kubectl -n invoices get pods --show-labels -o wide
kubectl -n reports get networkpolicies -o yaml
kubectl -n invoices get networkpolicies -o yaml
```

DNS については、送信元が実際に使う経路の宛先を確認します。TCP ポート 53 だけのルールは多くのクライアントの通常の UDP クエリを取り逃がします。クラスタ DNS の構成と承認済みポリシーに従い、UDP と TCP の両方を考慮します。必要に応じて宛先側のポリシーも確認します。変換後の Service アドレス周辺のポリシー適用はプラグインやトラフィック経路に依存する場合があるため、実際の構成を確認し許可されたリクエストを検証します。変更はワークロードに承認された範囲だけに限定します。その後、元のワークロードからの名前解決を確認し、意図的に制限した経路も合意済みポリシー通りに動作することを確かめます。

セレクターを読む際は、適用済みポリシーのインデントを確認します。1 つのピア項目に namespace セレクターと Pod セレクターを書くと両方が必須になります。別のリスト項目に分けると OR 条件になり、許可集合が広がります。宛先 namespace を選ぶラベルと Pod の実際のラベルを比較します。送信元 Pod のラベルが egress ポリシーのトップレベルセレクターに一致しない場合、そのポリシーは適用されません。フローのタイムアウト報告はこれらの確認やネットワーク実装の承認済みテレメトリを調べる理由になりますが、それだけで原因のルールを特定するものではありません。

レポートのチケットでは、承認済みの DNS トラフィックがワークロードの運用契約に含まれます。1 つのマニフェストを編集する前に既存の有効な許可ルール全体を確認します。送信元を選ぶ別のポリシーがそのリゾルバーをすでに許可している可能性があります。その場合、1 つのルールでの記述漏れだけではタイムアウトを説明できません。同じノード上で期待通りのリゾルバーを使える別クライアントがあるなら、両クライアントの namespace ラベルとセレクター一致を正確に比較します。これによりノード配置の影響を揃えたままポリシー差を調査できます。

## 2 つ目の症状のために Service のエンドポイントを読む

請求書クライアントで DNS が成功しているため、障害箇所は絞り込まれます。返された IP が意図した請求書 Service に一致することを確認します。次に Service セレクター、マッチした Pod、EndpointSlices を確認します。[Debug Services の手順](https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-application/debug-service/#does-the-service-have-any-endpointslices)は Service ラベルで slice を検索します。以下のようにラベルと namespace をチケットに合わせます。

```bash
kubectl -n invoices get service invoice-api -o yaml
kubectl -n invoices get pods --show-labels -o wide
kubectl -n invoices get endpointslices -l kubernetes.io/service-name=invoice-api -o yaml
```

| 観測したクライアント | DNS 結果 | Service の証拠 | 次の検証 |
|---|---|---|---|
| レポートクライアント | 既知の内部名がタイムアウト | 請求書 slice とは無関係 | リゾルバー宛先とそのクライアントに適用されるポリシーを確認 |
| 請求書クライアント | 名前が意図したアドレスへ解決 | ロールアウト後に適格メンバーがない | 適用済み Service セレクターと稼働中 Pod ラベルおよびポート名を比較 |
| 別ノード上の比較クライアント | 同じリゾルバーと適用ポリシー | 同じ現在の slice データ | 1 つのクライアントだけ失敗が続くならそのノードの Service 経路を比較 |

別箇所で DNS 障害が続いていても、slice データからセレクター不整合を特定できます。セレクターを変える前に各ラベルをどのリリースが管理しているか確認します。広範なポリシーを無効化したり無関係なワークロードを戻したりして症状が消えても、複数経路に影響するため根拠としては弱くなります。限定されたレビュー済み修正と両元のクライアントでの再確認によって、何が回復したかを明確に示せます。

請求書 Pod が正しく選択されているのに slice エントリが未準備なら、対象レプリカの readiness の証拠を調べます。セレクターを原因とみなす前に、プローブ失敗理由と依存先を確認します。更新中のロールアウト状態に古いレプリカが含まれているか、対応する slice に Ready バックエンドがあるかも確認します。各プローブ時点のアドレスと条件を記録しておくと、一時的な readiness 遷移と継続的なセレクター不整合を区別できます。

## 2 つの観測結果が何を証明するか判断する

```oca-lab
{
  "id":"cka-l-5-5b-network-evidence",
  "type":"branch",
  "title":"DNS 到達性とバックエンド欠落を切り分ける",
  "prompt":"レポート Pod は既知の DNS プローブでタイムアウトします。請求書 Pod は宛先名を解決できますが、請求書 Service には適格なエンドポイントがありません。",
  "trademark":"Kubernetes 公式ドキュメントに基づくブラウザーシミュレーションです。Kubernetes は The Linux Foundation の商標です。OpenCert Academy は The Linux Foundation と提携していません。",
  "start":"dns",
  "nodes":{
    "dns":{
      "prompt":"同等のレポート Pod はリゾルバーへ到達できます。影響を受けたレポート Pod は新しく egress ポリシーに選択されています。何を比較すべきですか。",
      "choices":[
        {"label":"影響を受けた Pod の DNS 宛先と適用される egress ルールを確認する","verdict":"best","next":"invoice","outcome":"シミュレーション上のポリシーにレポートクライアントの設定済みリゾルバーが抜けています","explain":"必要な DNS トラフィックのルールを準備する前に、実際の Pod と宛先を確認します。"},
        {"label":"両クライアントを直すために請求書 Service の名前を変更する","verdict":"avoid","outcome":"レポートクライアントの既知 DNS クエリはタイムアウトのままです","explain":"別の Service 名を変えてもレポートクライアントの DNS 到達性は測定できません。"}
      ]
    },
    "invoice":{
      "prompt":"請求書 Service は app=invoice-api を選択していますが、新しい Pod には app=billing-api しか付いていません。意図した復旧を検証する手順はどれですか。",
      "choices":[
        {"label":"ソースでセレクターまたはラベルを修正し、slice と元のリクエストを検証する","verdict":"best","outcome":"正しい Pod が現れ、元の請求書リクエストが成功しました","explain":"EndpointSlices で選択を確認し、元のリクエストでクライアントのトラフィック経路を確認します。"},
        {"label":"レポートクライアントの最初の名前解決が成功した時点で両チケットを閉じる","verdict":"avoid","outcome":"請求書クライアントにはまだ適格なバックエンドがありません","explain":"DNS の修正は請求書 Service のメンバー選択について何も示しません。"}
      ]
    }
  }
}
```

クライアントのポリシー、バックエンド構成、トラフィックポリシーが同等であることを確認した後に、ノード配置に伴う差としてノードレベルの調査を行います。ノード比較は局所的な症状を見分けられますが、原因 component はクラスタの DNS、Pod ネットワーク、Service の実装方式によって異なります。2 つの修正済み設定は別々に記録します。レポートクライアントから既知の DNS チェックと元のアプリケーションリクエストを繰り返します。請求書側も DNS 照会、slice 確認、元のアプリケーションリクエストを繰り返します。結果を同じクライアントに紐付けておくと復旧レビューを再現できます。

:::exam-lens 2 つのクライアント経路を独立して追跡する
DNS の成功とエンドポイントの適格性は異なる問いに答えます。ライブのセレクターでポリシーを確認し、失敗を経験したワークロード自身から各結果を検証します。
:::
