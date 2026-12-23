---
id: ace-l-2.1b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.1]
lang: ja
title: "Google Kubernetes Engine: Autopilot、Standard、およびワークロード"
summary: "GKE クラスタを計画して作成し、Autopilot または Standard を選択し、kubectl を使用してワークロードをデプロイして公開します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/choose-cluster-mode
    title: "Compare GKE Autopilot and Standard (Google Cloud)"
    checked: 2026-11-23
    expect: ["autopilot", "standard"]
  - url: https://cloud.google.com/kubernetes-engine/docs/how-to/creating-an-autopilot-cluster
    title: "Create an Autopilot cluster (Google Cloud)"
    checked: 2026-11-23
    expect: ["gcloud container clusters create-auto"]
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/horizontalpodautoscaler
    title: "Horizontal Pod autoscaling (Google Cloud)"
    checked: 2026-11-23
    expect: ["horizontal pod autoscaler"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 運用シナリオ
小売業者のカタログ サービスはコンテナとしてパッケージ化されており、複数のレプリカを実行し、ダウンタイムなしで新しいバージョンを展開し、販売中に拡張する必要があります。チームには Kubernetes の経験がほとんどなく、ノードの管理を望んでいません。GKE モードを選択し、クラスタを作成し、サービスをデプロイして、ロードバランサを通じてインターネットに公開する必要があります。
:::

## GKE Autopilot、Standard、主要ワークロード

### GKE が提供するもの

**Google Kubernetes Engine (GKE)** は Kubernetes をマネージドで実行します。Google は **コントロール プレーン** (API サーバー、スケジューラ、etcd) を運用します。コンテナは、Compute Engine VM である **ノード** 上の **Pod** で実行されます。YAML (Deployment、Service、ConfigMap) で望ましい状態を記述すると、Kubernetes が障害の起きた Pod の置き換え、バージョンのロールアウト、レプリカのスケーリングを行ってその状態を維持します。

**クラスター**にはリージョンまたはゾーンの種類があります。**リージョン** クラスターは、複数のゾーンでコントロール プレーンを実行し、ゾーン全体にノードを分散させて、可用性を高めます。**ゾーン** クラスターは単一ゾーンを使用するためコストは安くなりますが、ゾーン障害が発生すると停止します。

### Autopilot と Standard

GKE には 2 つの動作モードがあります。

| | Autopilot | Standard |
|---|---|---|
| ノードの管理者 | Google (ノードは自動管理) | ユーザーがノード プールを構成および管理 |
| 課金 | Pod ごとのリソース リクエスト | ノード VM ごと |
| ノード設定 | 構成不可 | マシン タイプ、ディスク、イメージ、テイント |
| セキュリティのデフォルト | デフォルトで強化済み | セキュリティ強化を自ら適用 |
| 最適な用途 | ほとんどの新しいワークロード、小規模チーム | 特殊なノード要件、大規模環境での細かなコスト調整 |

Autopilot は、ほとんどのワークロードで推奨されるデフォルトです。Autopilot が制限する特定のハードウェアや特権ワークロードなど、ノード構成を制御する必要がある場合は Standard を選択します。Autopilot を選ぶ際の重要な点は、課金とスケジューリングにリソース リクエストが使われるため、Pod に **リソース リクエスト** を設定する必要があることです。

### コア Kubernetes オブジェクト

- **Pod**: ネットワークとストレージを共有する 1 つ以上のコンテナ。
- **Deployment**: 実行する Pod のレプリカ数を宣言し、ローリング アップデートとロールバックを処理します。
- **Service**: Pod の前面に配置する安定したアドレス。`ClusterIP` は内部向け、`LoadBalancer` は Google Cloud ロードバランサーをプロビジョニングし、**Ingress** または **Gateway** は HTTP ルーティングを提供します。
- **ConfigMap と Secret**: 設定値と機密値。
- **HorizontalPodAutoscaler (HPA)**: CPU、メモリ、またはカスタム メトリクスに応じてレプリカ数を変更します。

### スケーリング

3 つのレベルが存在します。HPA は Pod をスケーリングします。Standard モードでは、Pod をスケジュールできない場合に **クラスター オートスケーラー** がノード プール内のノードを追加または削除します。Autopilot では、Pod がスケジュールされるとノードが自動的にプロビジョニングされます。**Vertical Pod Autoscaler** は、Pod のリソース リクエストを調整します。

## GKE ワークロードを展開して公開する

リージョンに Autopilot クラスターを作成します。

```bash
gcloud container clusters create-auto retail-apps \
  --region=europe-west4 \
  --project=ecom-web-dev-4822

gcloud container clusters get-credentials retail-apps --region=europe-west4
kubectl get nodes
```

サービスをデプロイします。オートパイロットにはリソース リクエストが必要なので、マニフェストでリソース リクエストを設定します。

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: catalog
spec:
  replicas: 3
  selector:
    matchLabels: { app: catalog }
  template:
    metadata:
      labels: { app: catalog }
    spec:
      containers:
      - name: catalog
        image: europe-west4-docker.pkg.dev/ecom-web-dev-4822/apps/catalog:1.4.0
        ports:
        - containerPort: 8080
        resources:
          requests: { cpu: "250m", memory: "512Mi" }
---
apiVersion: v1
kind: Service
metadata:
  name: catalog
spec:
  type: LoadBalancer
  selector: { app: catalog }
  ports:
  - port: 80
    targetPort: 8080
```

それを適用して自動スケーリングを追加します。

```bash
kubectl apply -f catalog.yaml
kubectl autoscale deployment catalog --cpu-percent=60 --min=3 --max=15
kubectl get service catalog --watch
```

サービスが外部 IP を表示すると、ロード バランサーの準備が完了しています。ダウンタイムなしで新しいバージョンをロールアウトするには、イメージを更新してロールアウトを確認します。

```bash
kubectl set image deployment/catalog catalog=europe-west4-docker.pkg.dev/ecom-web-dev-4822/apps/catalog:1.5.0
kubectl rollout status deployment/catalog
kubectl rollout undo deployment/catalog     # if the new version misbehaves
```

標準クラスターの場合、作成コマンドはノード設定を定義し、特殊なプールを追加できます。

```bash
gcloud container clusters create retail-std --region=europe-west4 \
  --num-nodes=1 --machine-type=e2-standard-4 --enable-autoscaling --min-nodes=1 --max-nodes=5
gcloud container node-pools create gpu-pool --cluster=retail-std --region=europe-west4 \
  --machine-type=g2-standard-8 --accelerator=type=nvidia-l4,count=1 --num-nodes=0 \
  --enable-autoscaling --min-nodes=0 --max-nodes=2
```

リージョン クラスターの場合、`--num-nodes` はゾーンあたりの数であるため、合計ノード数はゾーン数を掛けた値になります。これは請求額でよくある想定外の原因です。

### アクセスとネットワークに関するメモ

Pod は **Workload Identity Federation for GKE** を使用して Google API にアクセスします。これにより Kubernetes サービス アカウントが IAM ID にマッピングされるため、キー ファイルを Secret に保存する必要がありません (レッスン 4.2b)。**プライベート クラスター**ではノードに内部 IP のみが割り当てられ、コントロール プレーンのエンドポイントを承認済みネットワークに制限できます。

### リリース チャネルとアップグレード

GKE はコントロール プレーンとノードを自動でアップグレードします。**リリース チャネル** (Rapid、Regular、または Stable) によって新しい Kubernetes バージョンが適用される速さが決まり、新しいクラスターのデフォルトは Regular です。**メンテナンス期間**と除外期間を定義して、販売のピーク期間を避けてアップグレードすることもできます。Standard モードでは、ノード プールはサージ アップグレードを使用します。いくつかの追加ノードが作成され、古いノードから Pod がドレインされた後、古いノードが削除されます。ドレインによって Pod が退避されるため、利用可能なレプリカの最小数を維持する **PodDisruptionBudget** により、アップグレード中のサービスが保護されます。変更を緩やかにしたい本番クラスターには Stable チャネルを選択し、その他のほとんどの場合は Regular を選択します。

### Cloud Run ではなく GKE を選択する場合

Cloud Run の方がシンプルなのに、なぜ GKE を実行する必要があるのかとよく質問されます。端的な答えは制御性です。GKE は、サイドカーを伴う多数の連携サービス、カスタム ネットワーク ポリシー、永続ボリュームを備えた StatefulSet、プール全体でスケジュールされる GPU、または既存の Kubernetes ツールチェーン (Helm チャート、オペレーター) を必要とするワークロードに適しています。HTTP リクエストに応答するステートレス コンテナであれば、通常は Cloud Run の方が手間がかかりません。試験では、Kubernetes オブジェクト、ノード プール、または kubectl に言及する要件は GKE を示し、インフラストラクチャ管理不要やゼロへのスケーリングを求める要件は Cloud Run を示します。

```oca-walkthrough
{
  "id": "ace-l-2-1b-gke-deployment",
  "mode": "flow",
  "platform": "Google Kubernetes Engine (GKE)",
  "title": "GKE ロールアウトフロー: Deployment、ReplicaSet、Pod、Service",
  "caption": "GKE Autopilot/Standard で宣言的 Deployment が ReplicaSet と Pod を管理し Service 背後で公開する流れ。",
  "trademark": "Google Cloud ドキュメントに基づくシミュレーションです。Google Cloud、gcloud、Compute Engine、GKE、Cloud Storage、Cloud IAM は Google LLC の商標です。OpenCert Academy は Google と提携または推奨されていません。",
  "nodes": [
    {
      "id": "dep",
      "label": "Deployment",
      "sub": "レプリカ数とイメージ"
    },
    {
      "id": "rs",
      "label": "ReplicaSet",
      "sub": "バージョン管理テンプレート"
    },
    {
      "id": "pod",
      "label": "Pods",
      "sub": "GKE ノード上に配置"
    },
    {
      "id": "svc",
      "label": "Service / LB",
      "sub": "安定した転送"
    }
  ],
  "steps": [
    {
      "label": "1. Deployment 適用",
      "note": "コンテナイメージ更新により Deployment に新しいリビジョンが作成されます。",
      "activeNodes": [
        "dep"
      ]
    },
    {
      "label": "2. ReplicaSet 起動",
      "note": "既存 Pod を健全なまま維持しながら新 ReplicaSet を作成してスケールします。",
      "activeNodes": [
        "rs"
      ]
    },
    {
      "label": "3. Pod 配置と検証",
      "note": "GKE が Pod を配置し(Autopilot は計算資源を自動確保)、readiness probe 成功を待ちます。",
      "activeNodes": [
        "pod"
      ]
    },
    {
      "label": "4. Service 経由転送",
      "note": "Ready な Pod のみが EndpointSlice に加わり、無停止でトラフィックが移行します。",
      "activeNodes": [
        "svc"
      ]
    }
  ]
}
```

## 運用上の注意点

- **Autopilot でリソース リクエストを省略すること。** Autopilot はデフォルト値を設定し、リクエストに基づいて課金します。リクエストが欠落しているか小さすぎると、スロットリングや予期しない結果につながります。
- **本番環境にゾーン クラスターを選択すること。** ゾーン障害が発生するとコントロール プレーンとノードの両方が停止します。本番環境にはリージョン クラスターを使用してください。
- **1 つのレプリカのみで実行すること。** ローリング アップデート時に予備の容量がなくなります。少なくとも 2 つか 3 つのレプリカを使用してください。
- **サービス アカウント キーを Secret に保存すること。** Workload Identity Federation for GKE を使用してください。
- **リージョン クラスターで `--num-nodes` がゾーンあたりの数であることを忘れること。** コストとクォータがゾーン数倍に増えます。
- **多数のサービスがある場合にすべて LoadBalancer で直接公開すること。** 1 つの Ingress または Gateway で複数のホストを提供できます。

:::warning Autopilotはsecurityとresourceのベストプラクティスを自動適用する
**GKE Autopilot**ではGoogleがworker node、scaling、patch、node OS securityを管理します。料金は要求したPodのCPU、memory、ephemeral storageに基づきます。privileged containerや一部のhost-level customizationには制限があります。custom node pool、専用kernel module、node単位の直接調整がworkloadに明確に必要な場合に**GKE Standard**を選びます。
:::

:::predict **Autopilot** modeのGKE workloadをdeployすると、YAMLのsyntax checkは通ったのにPodが`Pending`のままです。最初に何を確認すれば、原因を早く絞れますか。
`kubectl describe pod`を実行し、scheduling eventを調べます。Autopilotでは互換性のないresource比率、未対応のhost option、projectのCPU/GPU quota超過があると、requestの修正またはcapacity上限の解消までworkloadが`Pending`になります。
:::

production trafficに向けてGKE clusterを準備するときは、**VPC-native (alias IP)** networkingを有効にします。Podがnode-level service account keyなしで安全に認証できるよう**Workload Identity Federation for GKE**も有効にし、worker VMがpublic IPを持たないよう**private node**を使います。stagingとproduction間を移るとき、`kubectl` contextをclusterごとに明確に切り替えます。

cluster作成時にGKE release channel (`Rapid`、`Regular`、`Stable`)を確認し、control planeとnode poolのupgradeを、試験済みKubernetes minor versionに沿って予測可能に進めます。想定外の緊急upgradeを避けます。

毎月GKE node poolのutilizationとbin-packing効率を確認します。cluster autoscalerがproject quotaに当たる前に、過剰provisionされたworkloadを適正化します。

:::exam-lens 試験で問われるポイント
- ノード制御、運用負荷、コスト モデルの要件から Autopilot と Standard のいずれかを選択します。
- クラスターを作成し、認証情報を取得して、kubectl で Deployment と Service をデプロイします。
- 可用性を確保するため、ゾーンではなくリージョンを選択します。
- HPA (Pod) とクラスター オートスケーラー (ノード) を区別します。
- 問題のあるリリースに対してロールアウトおよびロールバック コマンドを使用します。
:::
