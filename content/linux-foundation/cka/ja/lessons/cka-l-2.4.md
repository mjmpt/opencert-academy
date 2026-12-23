---
id: cka-l-2.4
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.4]
lang: ja
title: "自己修復プリミティブ: probeとrestart policy"
summary: "liveness、readiness、startup probeとrestart policyを使い、Deploymentの堅牢性を高めます。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/workloads/pods/probes/
    title: "Liveness, readiness, and startup probes (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["EndpointSlices", "failureThreshold"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/
    title: "Configure liveness, readiness and startup probes (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Protect slow starting containers", "failureThreshold"]
---

:::brief インシデント: 遅い初期化処理によって reporting API が再起動される
reporting API の新ビルドはインデックス読み込みに最大 75 秒かかります。プロセスが HTTP リスナーを準備している間に kubelet が liveness チェックを開始し、完了前にコンテナが再起動されます。ロールアウト復旧後、チームはアプリがレポート要求を受け付けられないときにもトラフィックを止める仕組みを望んでいます。プローブ設定を変更する前に、起動、トラフィック制御、再起動の各判断を切り分けます。
:::

## 各プローブに 1 つの質問を割り当てる

kubelet はコンテナに対してプローブを実行します。startup probe は初期化が完了したかを判定します。設定されている場合、成功するまで liveness と readiness の両方をゲートします。readiness probe はコンテナがトラフィックを受け入れる準備ができているかを判定し、liveness probe は稼働を続けるのに健全か、再起動すべきかを判定します。異なる質問に答えるため、異なるエンドポイントやコマンドを使えます。

| プローブ | シグナルの例 | 連続失敗時の効果 |
|---|---|---|
| `startupProbe` | 起動時の初期化が完了した | kubelet はコンテナを異常とみなし restartPolicy に従い再起動する |
| `readinessProbe` | プロセスが要求を受信・応答できる | Pod は通常の Service トラフィックから外れるが、コンテナは終了されない |
| `livenessProbe` | 起動後にプロセスが処理を進められる | kubelet は異常コンテナを終了し restartPolicy を適用する |

Deployment の Pod テンプレートは `restartPolicy: Always` を使います。liveness probe 失敗は既存 Pod 内の対象コンテナを再起動します。controller が新しい Pod を作るのは別イベントで、Pod 識別子も異なります。インシデントをロールアウトと呼ぶ前に Pod 名、履歴、再起動回数を確認します。Pod は Running のままでもコンテナが unready になり得ます。だからこそ Service が通常トラフィックを止めても、プロセスからログや診断情報を読めます。

プローブエンドポイントは軽量かつ信頼性が高くあるべきです。liveness は行き詰まったプロセスなど、コンテナ再起動で直り得る障害を検出すべきです。断続的な外部依存を含めると外部障害がローカルの再起動ループへ広がります。readiness には意図したトラフィック処理に必須の依存を含められますが、全 Pod が同時に unready になった場合の影響も評価します。部分サービスが安全なら、アプリがまだ処理できる要求に合わせてヘルスシグナルを設計し挙動を検証します。

## 公式の起動保護例を応用する

Kubernetes の [startup probe 例](https://v1-37.docs.kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/#protect-slow-starting-containers-with-startup-probes)は startup チェックと liveness チェックを組み合わせています。この応用例では readiness を分離し、名前付きポートを使い、reporting API に約 120 秒の起動猶予を与えています。イメージとパスは例示です。実ワークロードの承認済みイメージとヘルスエンドポイントに置き換えてください。この断片単独ではなく、承認済みサンドボックスの Deployment マニフェスト経由で適用します。

```yaml
containers:
  - name: reports
    image: registry.example.com/reports/api:v2
    ports:
      - name: http
        containerPort: 8080
    startupProbe:
      httpGet:
        path: /health/startup
        port: http
      periodSeconds: 5
      failureThreshold: 24
    readinessProbe:
      httpGet:
        path: /health/ready
        port: http
      periodSeconds: 5
      failureThreshold: 2
    livenessProbe:
      httpGet:
        path: /health/live
        port: http
      periodSeconds: 10
      failureThreshold: 3
```

計画見積もりとして、failureThreshold とチェック間隔から起動予算を計算します。実際には initialDelay 設定、リクエストタイムアウト、kubelet のタイミングも停止時点に影響します。startup チェックが成功すると起動フェーズは終了し、その後に liveness と readiness が動き始めてからの障害はカバーしません。旧起動予算より正当に時間がかかるなら、新閾値を決める前に負荷のあるノード上で初期化を計測します。本当にハングした初期化を見逃さない程度に短い値を保ちます。

## 失敗チェック中に何が変化するか解釈する

```oca-lab
{
  "id": "cka-l-2-4-probe-decisions",
  "type": "branch",
  "title": "プローブ失敗の Pod を診断する",
  "prompt": "インシデント記録の状態に合う対応を選んでください。",
  "trademark": "Kubernetes 公式ドキュメントに基づくブラウザーシミュレーションです。Kubernetes は The Linux Foundation の商標です。OpenCert Academy は The Linux Foundation と提携していません。",
  "start": "initialize",
  "nodes": {
    "initialize": {
      "prompt": "プロセス起動に 75 秒かかりますが、liveness チェックが 30 秒で終了させます。liveness と readiness 開始前に初期化を完了させる変更はどれですか。",
      "choices": [
        {
          "label": "計測した起動予算を持つ startup probe を使う",
          "next": "traffic",
          "verdict": "best",
          "outcome": "startup チェックが成功しました",
          "explain": "これで liveness と readiness が独立して動けるようになります。"
        },
        {
          "label": "liveness 再起動を止めるため readiness だけに頼る",
          "verdict": "avoid",
          "outcome": "再起動が続きます",
          "explain": "readiness の失敗はトラフィックに影響するだけで、起動後の liveness チェックを遅らせません。"
        }
      ]
    },
    "traffic": {
      "prompt": "起動後、プロセスは健全ですが一時的にレポート要求を受け付けられません。各チェックはどうあるべきですか。",
      "choices": [
        {
          "label": "liveness は成功させ続け、readiness を失敗させる",
          "verdict": "best",
          "outcome": "プロセスが稼働したまま Pod は unready になります",
          "explain": "readiness が回復すれば Pod はトラフィック処理を再開できます。"
        },
        {
          "label": "レポート要求が失敗するたびに liveness を失敗させる",
          "verdict": "avoid",
          "outcome": "繰り返しの再起動が健全なプロセスまで妨げ得ます",
          "explain": "liveness の失敗は再起動なしで回復できない障害に限ります。"
        }
      ]
    }
  }
}
```

パス、名前付きポート、応答ステータスの誤りは、プロセスが正常でもプローブ失敗を引き起こします。設定した HTTP ポートとコンテナ内のリスナーを比較します。`containerPort` は宣言でありアプリに代わってソケットを開くわけではありません。応答コードだけでなく応答時間も確認します。閾値は正しいのに高負荷ノードで遅すぎる場合は、エンドポイント実装またはノード容量を見直します。

## 遅延を変更する前に証拠を集める

```bash
kubectl -n stage get pods -l app=reports
pod_name="reports-example"
kubectl -n stage describe pod "$pod_name"
kubectl -n stage logs "pod/$pod_name" -c reports --previous
kubectl -n stage get endpointslices -l kubernetes.io/service-name=reports
```

実行前に例示の `pod_name` を最初のコマンドが返した実際の名前に置き換えてください。`describe` はどの種別のプローブがいつ失敗したかを示します。`logs --previous` は利用可能な場合に前回終了したコンテナの証拠を回収します。EndpointSlice の確認はアプリを選ぶ Service を調べる際に役立ちます。ラベル誤りの Ready Pod も意図したバックエンド集合から外れるため、エンドポイント条件と Service セレクターを確認します。

startup probe が成功し、再起動回数が増えなくなり、Pod が Ready になることを確認します。Service 経由で元のレポート要求を送り結果を記録します。アプリプロセスは稼働しているのに Pod が unready なら、トラフィックがないことを再起動の証拠とみなさず readiness の証拠を確認します。起動、エンドポイント、リクエストを独立して確認することで、観測した障害に焦点を絞れます。

## 修正後に失敗経路を検証する

ロールアウト成功は新設定で起動できることしか証明せず、3 つのチェックが設計通りに失敗へ反応するかは示しません。サンドボックスでアプリチームにテストフックを依頼するか制御されたテストビルドを用意します。まず遅い起動のケースで、繰り返し再起動されずに初期化でき、unready の間は Service が通常トラフィックを送らないことを確認します。Ready になったら通常リクエストの成功も確認します。

次にプロセス自体は止めずに新規要求を一時拒否するケースを試します。ドレイン中や内部同時実行上限の場面です。liveness は健全なまま readiness が失敗することを期待し、EndpointSlice の ready 条件と再起動回数を追います。readiness のみの問題では再起動回数は増えません。条件を外したら readiness が回復しサービスリクエストが再び通ることを確認します。

最後に、制御された liveness 失敗が可能であればコンテナ再起動が起き、同じ Pod が再び Ready になることを確認します。可能なら旧コンテナのログも回収します。そもそも起動しないプロセスをアプリ層の liveness 契約失敗と解釈しないでください。先にイメージ、コマンド、startup probe を確認します。逆に、長すぎる起動予算でトラフィック処理開始後の無応答プロセスを隠してはいけません。

プローブ種別、期待応答、観測した状態遷移、テスト時刻を書き留めます。安全に障害を起こせない場合はそのケースの運用記録を集め、変更レポートに未テストと明記します。タイミング予算と再起動証拠はどちらも実際に使ったテスト設定から取得します。

:::exam-lens 症状に合った制御を選ぶ
遅い初期化には startup 保護、トラフィック受け入れには readiness、介入が必要なハングプロセスには liveness を使います。変更後にコンテナ状態とイベントを読み、どのアクションが起きたか検証します。
:::
