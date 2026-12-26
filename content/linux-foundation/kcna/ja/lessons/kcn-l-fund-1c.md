---
id: kcn-l-fund-1c
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-fund-1
lang: ja
title: ワークロード、サービス、構成オブジェクト
summary: DeploymentはReplicaSetを通じて、入れ替え可能なレプリカとロールアウトを管理します。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/overview/working-with-objects/
  title: Working with Kubernetes Objects
  checked: '2026-12-12'
  expect:
  - Kubernetes objects
  - labels
  - selectors
- url: https://kubernetes.io/docs/concepts/overview/components/
  title: Kubernetes Components
  checked: '2026-12-12'
  expect:
  - kubelet
  - container runtime
  - Service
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
小売分析チームは、PodがReady状態のDeploymentを運用していますが、ラベルを整理した後、ダッシュボードからアプリケーションに接続できなくなりました。別のチケットでは、機密情報ではないエンドポイント設定の保存先を尋ねられています。運用担当者は、ワークロードコントローラーとネットワーク向けオブジェクトを区別し、構成に適したAPIリソースを選ぶ必要があります。
:::

## 知っておくべきこと


### ワークロードコントローラーはライフサイクルの意図を表す

Podは、Kubernetesがスケジュールする最小のデプロイ単位です。1つ以上のコンテナをまとめ、ネットワークIDを共有し、ボリュームを共有できます。個々のPodは置き換え可能なため、通常はより上位のワークロードコントローラーが管理します。Deploymentはステートレスなレプリケートアプリケーションに適しており、ロールアウト中にReplicaSetを管理します。StatefulSetは、安定したIDや安定したストレージとの関連付けが必要なアプリケーション向けに設計されています。DaemonSetは選択したノードにPodを配置し、一般にノードレベルのエージェントに使われます。Jobは作業を完了するまで実行し、CronJobはスケジュールに従ってJobを作成します。

ライフサイクルの要件に基づいてコントローラーを選びます。レプリカを入れ替え可能なWeb APIには、一般にDeploymentが適しています。各ワーカーノードで必要なログ収集エージェントにはDaemonSetが適しています。完了すべきスキーマ移行にはJobが適しています。順序付きのIDとレプリカごとのClaimを必要とするデータベースにはStatefulSetが必要な場合がありますが、コントローラー自体がアプリケーションを分散型または安全にするわけではありません。試験では、あるコントローラーがあらゆる場面で優れているという主張ではなく、意図された動作を見分ける力が問われます。

DeploymentのPodテンプレートは、新しいレプリカの作成元です。テンプレートを変更すると新しいリビジョンが作成され、ロールアウトが開始されます。実行中のPodを編集しても、コントローラーがテンプレートの状態に戻すため、通常は一時的な変更にとどまります。Readiness Probeは、Podをサービストラフィックに対応可能と見なすかどうかに影響します。単にプロセスが存在することではなく、アプリケーションがリクエストを処理できる能力を表す必要があります。

レプリカ数は目標値です。コントローラーはその数を維持しようとしますが、容量、スケジューリング規則、イメージの入手可能性、アプリケーションの健全性などが妨げになることがあります。Deploymentのスケーリングでは、目標レプリカ数を変更します。すべてのレプリカが有用であることまでは保証されません。Readinessと、ReadyなPodに依存するServiceのエンドポイントを監視してください。

### Serviceは安定した名前解決を提供する

PodのIPアドレスは、永続的なアプリケーションアドレスではありません。Serviceは安定した仮想エンドポイントを定義し、ラベルを使ってバックエンドのPodを選択します。Serviceコントローラーとクラスターネットワーク実装は、一致するPodが対象として利用可能になると、エンドポイントのデータを更新します。ClusterIP Serviceは、クラスタ内部のアドレスを提供します。NodePortとLoadBalancerタイプは、追加のネットワーク機能を通じてServiceへのアクセスを公開します。その詳細はクラスター環境によって異なります。オブジェクトのタイプは要求する公開方法を示しますが、外部から到達できるかどうかはインフラストラクチャとポリシーにも左右されます。

Serviceの選択条件とポートのマッピングは別のものです。selectorはPodを選びます。`port`はクライアントが使用するServiceのポートで、`targetPort`は選択されたPod上の宛先ポートを示します。selectorが正しいServiceでも、アプリケーションが待ち受けていないポートにトラフィックを送ると失敗することがあります。headless Serviceは`clusterIP: None`を使用し、クラスタ仮想IPの代わりに、選択されたエンドポイントのDNSレコードを提供します。

DNSによる名前解決を使うと、クライアントはPodのアドレスを必要とせず、名前で接続できます。ServiceのDNS名にはService名とnamespaceが含まれるため、ワークロードは一時的なPod IPをハードコードせずに通信できます。DNSが解決できても、エンドポイントリストが空なら健全な状態とは限りません。トラブルシューティングでは、名前解決とエンドポイントの登録状況の両方を確認してください。

Serviceのselectorは通常、値の一致によるラベルマッチングを使用します。selectorとラベルを直接確認してください。Deploymentが完全にReadyでも、Serviceのラベルキーや値がずれていれば選択されない場合があります。これは、小売分析チームのインシデントで考えられる境界です。アプリケーションの健全性とServiceによる検出は関連していますが、別々に確認する必要があります。

### 構成と機密データ

ConfigMapは、機密情報ではない構成をキーと値のデータまたはファイルとして保存します。Podは、環境変数、コマンド引数、またはマウントしたボリュームを通じて値を利用できます。これにより、運用担当者は環境設定をイメージから分離できます。Secretは認証情報などの機密データを扱うためのものですが、存在するだけで保存時の暗号化や安全なアクセスが自動的に実現するわけではありません。クラスターの構成でアクセスを制御し、ストレージを保護する必要があります。アプリケーションと運用担当者は、ログやコマンド出力にSecretの値を露出させないようにしてください。

Podは仕様を通じて構成を参照します。参照先のConfigMapまたはSecretが存在しない場合、参照の宣言方法によっては起動が妨げられることがあります。ボリュームマウントでは、キーをファイルとして投影できます。環境変数の値はコンテナ起動時に読み込まれるため、元のオブジェクトを変更しても、すでに設定されたプロセス環境変数は書き換わりません。マウントされたデータの更新は、Kubernetesの投影動作とアプリケーションの再読み込み対応に左右されます。構成の反映を明確にするには、ロールアウトが予測しやすい方法です。

ConfigMapとSecretはnamespaceに属します。Podと参照先のオブジェクトは同じnamespaceにある必要があります。開発用namespaceでは動作するマニフェストでも、本番用namespaceに構成オブジェクトが作成されていなければ失敗する場合があります。Podのイベントとオブジェクト仕様で、正確なnamespaceとキー名を確認してください。

構成の役割を明確に保ちます。機密情報ではない機能フラグやServiceエンドポイントにはConfigMapが適しています。パスワード、トークン、キーにはSecretがAPI上のより適切な表現であり、アクセス制御とストレージ保護を組み合わせる必要があります。どちらのオブジェクトも、汎用のアプリケーションデータベースや、管理されたSecretライフサイクルの代わりにはなりません。

### リソースのrequestsとlimitsが実行に影響する

コンテナでは、CPUとメモリのrequestsおよびlimitsを宣言できます。requestsはスケジューリングの判断材料となり、配置判断のためにKubernetesが確保するよう求められたリソースを表します。limitsは、各リソースの適用方法に従って使用量を制限します。ノード容量がrequestsを満たせない場合、過去の平均使用量が低く見えてもPodがPendingのままになることがあります。スケジューラーは配置判断の一部として宣言されたrequestsを使うため、スケジュールされないレプリカを調べる際は確認してください。

CPUは圧縮可能なリソースです。コンテナがCPU limitを超えると、スロットリングされることがあります。メモリは同じ方法では圧縮できません。メモリlimitを超えると、メモリ不足によって終了させられることがあります。リソース設定は、実測した需要と運用上の目標を反映させてください。すべてのlimitを根拠なく小さく設定すると、スロットリングや再起動を招くことがあります。一方でrequestsを設定しないと、配置や容量計画の予測が難しくなります。

namespaceでは、集計使用量を制限するResourceQuotaやデフォルトポリシーを定義できます。作成しようとするオブジェクトがnamespaceに設定された許容量を超えると、Quotaエラーが発生します。これはノード容量とは異なります。QuotaはAPIレベルのnamespace制約ですが、スケジュール可能かどうかは、配置対象となるノードのリソースやその他の配置条件に依存します。ワークロードのrequestを変更する前に、エラーやイベントを確認してください。

小規模な分析サービスでは、実測した通常時の使用量と負荷時の動作を基にrequestsを設定し、実際の利用状況に近いトラフィックでテストします。具体的な値はアプリケーションごとに異なるため、試験目標から推測しないでください。KCNAで問われるのは、requests、limits、スケジューリングの関係と、進行を妨げている制約の特定方法です。

## 実際の動作

チームはまず、Serviceの選択条件とPodのラベルを照合し、次にtargetPortとエンドポイントリストを確認します。このサンプルはDeploymentと内部向けServiceを使用します。ConfigMapには機密情報ではない機能設定を格納します。認証情報は、適切なアクセス制御を設定したSecretに格納します。

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: dashboard-settings
  namespace: retail-analytics
data:
  REPORT_MODE: "summary"
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: dashboard-api
  namespace: retail-analytics
spec:
  replicas: 2
  selector:
    matchLabels:
      app: dashboard-api
  template:
    metadata:
      labels:
        app: dashboard-api
    spec:
      containers:
        - name: api
          image: registry.example.org/retail/dashboard-api:1.8.0
          ports:
            - containerPort: 8080
          env:
            - name: REPORT_MODE
              valueFrom:
                configMapKeyRef:
                  name: dashboard-settings
                  key: REPORT_MODE
---
apiVersion: v1
kind: Service
metadata:
  name: dashboard-api
  namespace: retail-analytics
spec:
  selector:
    app: dashboard-api
  ports:
    - port: 80
      targetPort: 8080
```

3つのドキュメントの内容が一致していると思い込まず、関係を読み取って確認します。

```bash
kubectl get pods -n retail-analytics --show-labels
kubectl get service dashboard-api -n retail-analytics -o yaml
kubectl get endpointslice -n retail-analytics -l kubernetes.io/service-name=dashboard-api
kubectl get configmap dashboard-settings -n retail-analytics -o yaml
kubectl describe deployment dashboard-api -n retail-analytics
```

EndpointSliceにアドレスが含まれていない場合は、PodのReadinessとselectorのラベルを確認してください。アドレスが含まれている場合は、Serviceのポートとアプリケーションの待ち受けポートを確認します。インシデント対応中にSecretのデータを出力しないでください。値をチケットの記録に露出させず、名前、キーの存在、アクセス方針を確認します。

## 比較

| リソース | 主な用途 | 一般的な存続期間または関係 |
|---|---|---|
| Deployment | ステートレスなワークロードのレプリケーションとロールアウト | ReplicaSetとPodを管理 |
| StatefulSet | 安定したIDまたはストレージとの関連付けが必要なワークロード | 順序付きのIDとClaimの関連付けを維持 |
| DaemonSet | 選択したノード上で動作するノードレベルのワークロード | ノードの選択条件に従ってPodを配置 |
| Job | 完了まで実行する作業 | Podの完了を追跡 |
| Service | 安定したネットワークエンドポイントとPodの選択 | 条件に一致し利用可能なエンドポイントを追跡 |
| ConfigMap | 機密情報ではない設定 | 同じnamespace内のPodから参照 |
| Secret | 機密設定を表すリソース | アクセス保護とストレージ保護が引き続き必要 |

```oca-lab
{
  "id": "kcna-fund1c-retail-selector-config-branch",
  "type": "branch",
  "title": "ダッシュボードの名前解決と構成を復旧する",
  "prompt": "Serviceのバックエンドが見つからない問題を解決し、レポート設定を適切なオブジェクトに格納します。",
  "start": "selector",
  "nodes": {
    "selector": {
      "prompt": "ダッシュボードのPodは2つともReadyですが、ラベル整理後、EndpointSliceにアドレスがありません。次に何を確認しますか。",
      "choices": [
        {
          "label": "アプリケーションコードを変更する前に、Serviceのselectorと実際のPodラベルを比較し、EndpointSliceの状態を確認する。",
          "next": "setting",
          "verdict": "best",
          "outcome": "空のバックエンド一覧を選択関係から調べる",
          "explain": "ReadyなPodでも、selectorに一致し、エンドポイントとして利用可能でなければServiceのエンドポイントにはなりません。EndpointSliceから、Serviceに現在アドレスがないことを確認できます。"
        },
        {
          "label": "PodがServiceのエンドポイントに表示されないため、DeploymentをStatefulSetに置き換える。",
          "verdict": "avoid",
          "outcome": "ワークロードのライフサイクル変更ではselectorの証拠に対処できない",
          "explain": "安定したIDを与えても、ServiceのselectorとPodラベルの不一致は修正されません。空のEndpointSliceから示されている関係を調べます。"
        }
      ]
    },
    "setting": {
      "prompt": "アプリケーションには機密情報ではないREPORT_MODEの値も必要です。オペレーターはどこに定義すべきですか。",
      "choices": [
        {
          "label": "Podと同じnamespaceにConfigMapを作成してREPORT_MODEを格納し、Podテンプレートからそのキーを参照する。",
          "verdict": "best",
          "outcome": "機密性のない構成をイメージから分離する",
          "explain": "ConfigMapには機密情報ではない設定を格納でき、Podから利用できます。参照するワークロードと同じnamespaceにオブジェクトを置きます。"
        },
        {
          "label": "公開されているモード値をSecretに保存し、便宜上その内容をチケットに転記する。",
          "verdict": "avoid",
          "outcome": "誤ったデータ分類によって取り扱いリスクが高まる",
          "explain": "公開された機能設定は機密情報ではないため、ConfigMapが適しています。Secretの値をチケットの記録に露出させてはいけません。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **Pod IPを永続的なエンドポイントとして使う。** 変化するレプリカにはServiceの名前解決を使います。
- **ReadyなPodはすべてのServiceに自動的に選択されると思い込む。** ラベルとselectorを照合します。
- **パスワードをConfigMapに入れる。** Secretを使い、アクセスとストレージを保護します。
- **ConfigMapを更新すれば、実行中のプロセスの環境変数も更新されると期待する。** 再起動するか、サポートされている再読み込み方法を計画します。
- **データを保存するという理由だけでStatefulSetを選ぶ。** 安定したIDとストレージとの関連付けが必要か確認します。
- **Quotaによる拒否とノード容量不足を混同する。** エラーとイベントの内容を正確に確認します。
:::

:::predict ダッシュボードのDeploymentにはReadyなPodが2つありますが、ラベル整理後、ServiceのEndpointSliceにアドレスがありません。チームは機密情報ではないレポートモード設定も必要としています。この2つの問題について、どのオブジェクトを確認または使用すべきですか。
バックエンドが選択されない問題を解決するには、ServiceのselectorとDeployment配下のPodのラベルを比較し、EndpointSliceを確認します。機密情報ではないレポートモードはConfigMapに保存し、Podテンプレートから正しいキーを参照します。Ready状態はPodの健全性条件を示しますが、ServiceがPodを選択している証拠にはなりません。Secretは機密値向けであり、公開してよい機能設定に使っても利点はありません。
:::

:::exam-lens 試験のポイント
- ライフサイクルの動作に基づいて、一般的なワークロードリソースを選択する。
- ServiceのselectorとポートがクライアントをPodにどう接続するか説明する。
- ConfigMapとSecretを区別し、namespaceの要件を特定する。
- リソースのrequestsとlimitsを、配置および実行時の動作に関連付ける。
:::

## まとめ

- DeploymentはReplicaSetを通じて、入れ替え可能なレプリカとロールアウトを管理します。
- Serviceは安定した名前解決を提供し、Podのラベルを使ってエンドポイントを選択します。
- ConfigMapには機密情報ではない構成を格納します。Secretにはアクセス保護とストレージ保護が必要です。
- requestsは配置に影響し、limitsはコンテナのリソース使用量を制限します。
