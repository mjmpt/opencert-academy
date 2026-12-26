---
id: pcd-l-3.2b
exam: gcp-pcd
exam_version: English exam guide PDF, no version number or date printed
objective_ids:
- gcp-pcd-3.2
lang: ja
title: Kubernetesのプローブで起動とリクエストの受け付けを制御する
summary: 起動中、通信を受け付けられない状態、再起動が必要な状態を判別します。
origin: ai-draft
sources:
- url: https://cloud.google.com/kubernetes-engine/docs/troubleshooting/crashloopbackoff-events
  title: Troubleshoot CrashLoopBackOff events in GKE
  checked: 2026-12-19
  expect:
  - CrashLoopBackOff
  - liveness probe
- url: https://kubernetes.io/docs/concepts/configuration/liveness-readiness-startup-probes/
  title: Kubernetes probes
  checked: 2026-12-19
  expect:
  - startup probe
  - readiness probe
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
Document変換サービスはコールドスタート時にlanguage モデルの読み込みで数分かかります。Initialization完了前にliveness 確認が失敗し、新PodがKubernetesから再起動され始めました。同時に別インスタンスではワーカーが停止しているのに、プロセスの存在しか確認しない確認のためリクエストを受け続けます。Teamは起動、準備完了状態、livenessの役割を分けます。
:::

## 押さえておくべきこと

### 3種類のprobeは異なる問いに答える

起動 probeはアプリケーションの起動完了を判定します。起動 probeが設定され成功するまで、Kubernetesはそのコンテナの準備完了状態とliveness 確認を実行しません。これにより、遅いアプリケーションへbounded 起動時間を与えつつ、liveness ルールを稼働期間全体で緩くせずに済みます。

準備完了状態 probeはコンテナがトラフィックを受け取れる状態か示します。準備完了状態失敗時、Podはサービスが使う準備完了エンドポイントから外されます。復旧中もプロセスは稼働を続けられます。新workを止めたいが再起動は不要な場合に準備完了状態が適します。

liveness probeはコンテナを再起動すべきか示します。設定に従い一定回数失敗するとkubeletがコンテナを再起動します。liveness 確認はdeadlockまたは回復不能なプロセス状態を検出します。Optionalなremote サービスに依存すると、一時障害で全Podが再起動しインシデントを悪化させることがあります。

### probe設計はアプリケーション失敗モードに合わせる

HTTP probeはエンドポイントを確認し、TCPまたはコマンド probeは別の条件を試します。ヘルスエンドポイントは軽量で決定的にします。Web サーバーが接続を受け付けるだけでアプリケーションがリクエスト処理不能なのに成功を返さないでください。逆に、有用なworkを処理できるのに非重要依存先の一時障害で失敗にしないでください。

観測した起動と復旧動作に合わせ初期 delay、タイムアウト、間隔、失敗しきい値を設定します。Kubernetes probe 構成にはtiming 制御があります。通常起動または負荷より短いタイムアウトはfalse 失敗を招きます。長すぎる間隔は検出を遅らせます。Peak トラフィック下でprobe エンドポイントを負荷テストし、ヘルスチェック自体が負荷源にならないようにします。

probe動作はローリングアップデートと関係します。準備完了状態 probeは新Podが処理可能になるまでサービスエンドポイントから外します。デプロイロールアウト strategyは更新中に何PodがUnavailableになり得るか決めます。probe 成功はリリースが正しい証拠ではないため、スモークテストと利用者向けメトリクスをリリースプロセスに加えます。

### Cascading 再起動ループを避ける

liveness probeがデータベースを呼び出す場合、一時データベース障害で全Podがliveness 失敗になることがあります。再起動で復旧が妨げられ、復旧時に接続の急増も起き得ます。liveness 確認はローカルプロセスヘルスに限定します。リクエスト処理不能の一時状態には準備完了状態を使い、依存先可用性は監視アラートで扱います。

Worker プロセスでは、新メッセージを受けられることを準備完了状態で示せます。liveness 確認はイベントループが停止していないか確認します。probeでワーカーと同じ高負荷処理を実行しないでください。アプリケーションが更新する内部ヘルス状態を使います。

| probe | 確認する内容 | 失敗応答 |
|---|---|---|
| 起動 | Initializationが完了したか | 成功するまで他probeを遅らせる |
| 準備完了状態 | このPodは新トラフィックを受けるべきか | サービスの準備完了エンドポイントから外す |
| liveness | コンテナは回復不能な状態か | コンテナを再起動 |

## 実際の仕組み

変換サービスは異なる意味を持つ`/起動`、`/準備完了`、`/live` エンドポイントを公開します。モデル読み込み完了まで起動は成功になりません。Worker draining中またはローカルキューが上限なら準備完了状態を失敗させます。livenessではイベントループが進行し続けているか調べます。依存先確認は別監視とし、全レプリカの自動再起動にはつなげません。

```yaml
startupProbe:
  httpGet:
    path: /startup
    port: 8080
  periodSeconds: 10
  failureThreshold: 30
readinessProbe:
  httpGet:
    path: /ready
    port: 8080
  periodSeconds: 5
livenessProbe:
  httpGet:
    path: /live
    port: 8080
  periodSeconds: 10
```

値は説明用です。Teamはしきい値選択前に起動時間と復旧動作を測定します。遅い起動、停止ワーカー、満杯のローカルキュー、データベース interruptionをテストします。起動が準備完了状態とliveness 確認を遅らせること、準備完了状態がPodをサービスから外すこと、livenessが本当に停止したプロセスだけを再起動することを確認します。

ロールアウト中は準備完了レプリカ数、再起動数、リクエストエラー、レイテンシを監視します。Podが準備完了でない場合はイベントを確認します。probe 失敗時にはしきい値を変える前に構成エラーとアプリケーション失敗を区別します。ロールアウトをgreenに見せるため、すべてのしきい値を無闇に増やしません。

```oca-lab
{
  "id": "gcp-pcd-gke-probe-triage",
  "type": "branch",
  "title": "起動状態とトラフィック状態を分けて確認する",
  "start": "diagnose",
  "nodes": {
    "diagnose": {
      "prompt": "モデルの読み込み中に Pod が再起動します。一方、過負荷の別 Pod はエンドポイントに残っています。",
      "choices": [
        {
          "label": "すべての Pod で liveness の待機時間を延ばし、readiness は変更しない。",
          "verdict": "avoid",
          "outcome": "readiness によって過負荷の Pod をトラフィックから外します。",
          "explain": "liveness を広範囲に変更すると障害検出が遅れる一方、過負荷の Pod が引き続き処理を受ける可能性があります。"
        },
        {
          "label": "起動時間を測定して上限のある startup probe を設定し、過負荷時には readiness を失敗させる。",
          "next": "verify",
          "verdict": "best",
          "outcome": "起動の遅さに測定に基づく猶予を設けます。",
          "explain": "startup と readiness は異なる状態を表すため、それぞれ別の証拠が必要です。"
        }
      ]
    },
    "verify": {
      "prompt": "モデルが起動期限内に読み込まれるようになりました。テスト用Podがトラフィックを受け付けられないと報告したとき、どの観測結果がreadinessの動作を示しますか。",
      "choices": [
        {
          "label": "プロセスは動作したまま、そのPodにService経由の新規リクエストが届かなくなる。",
          "verdict": "best",
          "outcome": "再起動せずにPodが回復する時間を確保できます。",
          "explain": "readinessはServiceの配信対象になるかどうかを制御します。稼働中でも一時的に新しい処理を受け付けられない場合があります。"
        },
        {
          "label": "readinessチェックが失敗するたびにコンテナが再起動する。",
          "verdict": "avoid",
          "outcome": "別の障害要因が考えられます。",
          "explain": "readinessの失敗だけでコンテナは再起動しません。livenessと終了記録を確認してください。"
        }
      ]
    }
  }
}
```

### 食い違う証拠を突き合わせる

新しいPodはmodelの読み込み中に再起動します。一方、古いPodは稼働していますが、queueが飽和していてもリクエストを受けています。起動猶予が短すぎる問題と、容量を見ないreadiness signalは別の原因です。イベントの時刻、ログ、probe結果、endpointへの登録状況を調べます。正常な起動に実測で必要な時間が設定を超えている場合に限り、しきい値を延ばします。初期化が本当に停止している場合は、遅延を延ばすのではなく原因を調べます。飽和時にはreadinessで新しいトラフィックを止め、livenessでは回復不能なプロセス状態を検出します。まず1つのPodでテストし、広範なrolloutの前にready endpointを観察します。

probe endpointは通常負荷で低コストかつ決定的に応答するようにします。依存先の障害で再起動が連鎖しないよう、アプリケーション担当者と応答の意味を確認します。繰り返す失敗を通知し、しきい値を変える前にイベントを調べます。

:::warning よくある落とし穴
- **遅い起動の待機にlivenessを使う。** Initialization時間には起動 probeを使います。
- **準備完了状態を再起動条件にする。** 準備完了状態はトラフィックを外し、livenessはコンテナを再起動します。
- **livenessをremote データベースに依存させる。** 依存先障害時の連鎖再起動を防ぎます。
- **高負荷処理を行うエンドポイントをprobeする。** Checkを軽量で代表的にします。
- **推測でしきい値を設定する。** 負荷下の起動と復旧時間を測ります。
- **probe 成功をfeature correctnessの証拠とみなす。** End-to-end スモークテストとメトリクスを追加します。
:::

:::predict 1つのPodは読み込み中に再起動し、別の飽和したPodはトラフィックを受けています。どのシグナルを使いますか？
実測に基づく起動猶予、トラフィック可否を示すreadiness、回復不能な状態を検出するlivenessを使います。
:::

:::exam-lens 試験で問われる観点
- 起動、準備完了状態、liveness probeの目的を区別する。
- アプリケーション失敗モードに合うprobe結果を選ぶ。
- 準備完了状態のサービスルーティング効果とlivenessの再起動効果を説明する。
- 依存先基準liveness ループを避ける。
- 観測した起動とサービス動作に基づいてprobe timingを調整する。
:::

## まとめ

- 起動は早すぎるヘルスチェックから遅い初期化を保護します。
- 準備完了状態はPodがサービスのトラフィックを受けるか制御します。
- livenessはその場で回復不能なコンテナを再起動します。
- probeは軽量にし、ローカルアプリケーション状態に合わせます。
- 失敗テストでprobeを検証しロールアウトヘルスを監視します。
