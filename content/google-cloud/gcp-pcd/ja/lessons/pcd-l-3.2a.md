---
id: pcd-l-3.2a
exam: gcp-pcd
exam_version: English exam guide PDF, no version number or date printed
objective_ids:
- gcp-pcd-3.2
lang: ja
title: リソースを指定してコンテナをGKEにデプロイする
summary: Podの実行に必要なCPUとメモリを指定し、DeploymentとServiceの関係を確認します。
origin: ai-draft
sources:
- url: https://cloud.google.com/kubernetes-engine/docs/concepts/kubernetes-engine-overview
  title: GKE overview
  checked: 2026-12-19
  expect:
  - GKE overview
  - containerized applications at scale
- url: https://cloud.google.com/kubernetes-engine/docs/concepts/deployment
  title: GKE Deployments
  checked: 2026-12-19
  expect:
  - Deployment
  - Pods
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
地域media会社はコンテナ化したイメージ処理系を単一VMからGoogle Kubernetes Engineへ移行します。Teamはローリングアップデート、安定サービス discovery、テストと本番環境で分離した構成を必要としています。DeveloperはKubernetes マニフェストを用意しましたが、リソース要求を定義せず、ノード管理をどこまで担うかも決めていません。
:::

## 押さえておくべきこと

### クラスタの運用モデルを選択する

Google Kubernetes Engine（GKE）はKubernetes クラスタを管理します。Autopilotはクラスタインフラストラクチャの多くを管理し、リソース要求を基にワークロードを配置します。Standardはノードプールとクラスタ構成をより細かく制御できますが、ノード管理責任が増えます。必要な制御、ワークロード制約、運用能力からモードを選びます。

アプリケーションデプロイには通常、Pod レプリカ管理とローリングアップデートを行うKubernetes デプロイが含まれます。サービスはラベルで選択したPodに対して安定ネットワーク抽象化を提供します。Namespaceは名前の論理scopeと一部ポリシー境界になりますが、ネットワークトラフィックを自動分離したりleast-privilege アクセスを付与したりはしません。必要な制御にはネットワークポリシーとRBACを使います。

正確なcontentが重要なリリースでは不変のダイジェストでコンテナイメージを指定します。Environment 構成にはConfigMapまたは承認シークレット mechanismと連携したシークレットリソースを使います。本番環境認証情報をマニフェストへコピーしないでください。ソース管理のマニフェストには望ましい状態を記述し、シークレットを含めません。

### リソース要求と上限が配置を決める

Kubernetes リソース要求は想定CPUとメモリ需要を基にスケジューラがPodを配置するのに役立ちます。設定した上限はリソース消費を制約します。リクエストがない、または現実的でない場合、配置と容量判断が悪くなります。過小リクエストは競合を招き、過大リクエストはクラスタ容量を未使用にするかPodを配置不能にします。

代表的負荷でアプリケーションを測定します。起動時の追加負荷、サイドカー、急増動作も含めます。CPU要求はHorizontal Pod 自動スケーリングの対象と同じではありません。入力サイズや同時実行数でメモリ使用量が急増することがあります。メモリ上限を超えたコンテナは終了される場合があります。観測したワークロード動作と運用要件からリクエストと上限を定義します。

### デプロイ可用性にはロールアウト設定も必要

ローリングアップデートは新templateでPodを段階的に置き換えます。更新中も十分な正常なレプリカを維持するよう動作を設定します。準備完了状態 probeはPodがトラフィックを受け取れる状態か制御します。これがないと、まだ処理できないPodにリクエストが届く場合があります。中断予算は計画的な中断を制限できますが、すべての障害を防ぐものではなく複数ゾーン配置の代わりにもなりません。

ワークロードが明確に永続ボリュームを必要としない限り、永続データは一時的なコンテナ外に置きます。イメージ処理系はCloud Storageから発生源 objectを読み、durable storeへresultを書き込みます。Pod 再起動やre配置で顧客fileの唯一のコピーが消えないようにします。

| Kubernetes object | Role | Common mistake |
|---|---|---|
| デプロイ | 宣言したPod数とロールアウト動作を維持 | 望ましい状態でなく稼働Podを直接変更 |
| Pod | 密接に連携する1つ以上のコンテナを実行 | Podをdurable storageとみなす |
| サービス | 選択Podの安定ネットワーク対象 | クライアントから不安定Pod IPを使う |
| Namespace | 名前とポリシーの論理的整理 | 単独でネットワークアクセスを分離すると考える |
| リソース要求 | 配置の需要見積もり | 測定せず推測で設定 |

## 実際の仕組み

Teamはイメージ処理系用Namespaceを作成し、リリース repositoryのデプロイマニフェストを適用します。コンテナは成果物 Registry ダイジェストを使います。Podは測定済みCPUとメモリをリクエストし、ヘルスエンドポイントを公開します。対応するGKE ID機構で実行時IDを受け取ります。サービスが準備完了 Podへ内部リクエストを経路します。

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: image-worker
  namespace: media
spec:
  replicas: 3
  selector:
    matchLabels: { app: image-worker }
  template:
    metadata:
      labels: { app: image-worker }
    spec:
      containers:
        - name: worker
          image: us-central1-docker.pkg.dev/PROJECT_ID/apps/image-worker@sha256:DIGEST
          resources:
            requests: { cpu: "500m", memory: "512Mi" }
            limits: { cpu: "1", memory: "1Gi" }
```

値は例でありdefaultではありません。TeamはKubernetes syntaxをvalidateし、実ワーカーでリクエストと上限を試します。デプロイ pipelineからマニフェストを適用し、ロールアウト状態を待ち、Pod イベントとログを確認します。別サービスまたはキューコンシューマー構成でPodへのwork受け渡しを定義します。

Teamはキューの滞留数とエラー率を監視しながらrolling リリースを試します。新Podの準備完了状態が失敗すればトラフィックは経路されません。Pipelineはリリースポリシーに従いpauseまたはロールバックします。旧イメージダイジェストが利用可能で、データ形式変更に後方互換性があることを確認します。

### 食い違う証拠を突き合わせる

現在のノード数が少ないことを基準にGKEの運用モードを選んだところ、必要なagentには特定のノード制御が必要だと分かりました。管理作業の削減と、必要なカスタマイズが競合する条件です。ノードアクセス、対応するadd-on、分離、メンテナンスの担当、想定容量など、文書化された要件を列挙します。現在の運用モードの機能と照合し、非本番クラスタで検証します。画面上のノード数が少なくても、quota、リージョンの可用性、workloadのリソース要求に関する制約はなくなりません。upgrade、修復、workloadポリシーの担当者を記録します。要件が変わったときに選択を見直し、レプリカ数が増えたというだけで変更しないようにします。

クラスタとworkloadの境界を合わせて文書化します。namespaceの整理はチームによるオブジェクト管理に役立ちますが、アクセス制御、network policy、workload identityはそれぞれ明示的に設定する必要があります。スケジューリングテストの成功だけでは、これらの制御が正しいとは確認できません。

:::warning よくある落とし穴
- **運用を考えずStandardまたはAutopilotを選ぶ。** Team能力と制御要件を合わせます。
- **リリースマニフェストでmutable イメージ tagを使う。** Digestを固定します。
- **リクエストと上限を設定しない。** ワークロードのリソース需要を測定して宣言します。
- **Namespaceをネットワーク boundaryとみなす。** 明示的ネットワークとIAM 制御を使います。
- **Pod filesystemにdurable 状態を保存する。** 必要に応じてマネージドストレージまたはボリュームを使います。
- **マニフェスト更新だけでロールアウト成功と思う。** 準備完了状態、イベント、アプリケーション動作を確認します。
:::

:::predict 運用作業を減らすモードでは、agentに必要なノード制御ができません。何を基準に選択しますか？
ノード数ではなく、文書化された機能と要件を照合し、非本番環境で検証します。
:::

:::exam-lens 試験で問われる観点
- Kubernetes ワークロード制御が必要な場合にGKEを選択する。
- AutopilotとStandardの運用責任を区別する。
- デプロイ、Pod、サービス、Namespaceの役割を説明する。
- 測定動作からリソース要求と上限を設定する。
- 準備完了状態とアプリケーションテレメトリーでロールアウトを検証する。
:::

## まとめ

- GKEはmanaged 制御 plane機能でKubernetes ワークロードを実行します。
- デプロイはPodを管理し、サービスは安定ネットワーク対象を提供します。
- クラスタモードによってteamが担うノード管理範囲が決まります。
- リソース要求と上限は配置と実行時動作に影響します。
- Immutable イメージ、外部永続データ、監視付きロールアウトを使います。
