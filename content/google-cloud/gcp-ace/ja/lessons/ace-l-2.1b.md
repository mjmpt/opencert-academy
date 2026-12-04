---
id: ace-l-2.1b
exam: gcp-ace
lang: ja
title: "Google Kubernetes Engine: Autopilot、Standard、およびワークロード"
summary: "GKE クラスタを計画して作成し、Autopilot または Standard を選択し、kubectl を使用してワークロードをデプロイして公開します。"
---

## シナリオ

小売業者のカタログ サービスはコンテナとしてパッケージ化されており、複数のレプリカを実行し、ダウンタイムなしで新しいバージョンを展開し、販売中に拡張する必要があります。チームには Kubernetes の経験がほとんどなく、ノードの管理を望んでいません。GKE モードを選択し、クラスタを作成し、サービスをデプロイして、ロードバランサを通じてインターネットに公開する必要があります。

## 押さえておくべきこと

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

## 実際の仕組み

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

## よくある落とし穴

- **Autopilot でリソース リクエストを省略すること。** Autopilot はデフォルト値を設定し、リクエストに基づいて課金します。リクエストが欠落しているか小さすぎると、スロットリングや予期しない結果につながります。
- **本番環境にゾーン クラスターを選択すること。** ゾーン障害が発生するとコントロール プレーンとノードの両方が停止します。本番環境にはリージョン クラスターを使用してください。
- **1 つのレプリカのみで実行すること。** ローリング アップデート時に予備の容量がなくなります。少なくとも 2 つか 3 つのレプリカを使用してください。
- **サービス アカウント キーを Secret に保存すること。** Workload Identity Federation for GKE を使用してください。
- **リージョン クラスターで `--num-nodes` がゾーンあたりの数であることを忘れること。** コストとクォータがゾーン数倍に増えます。
- **多数のサービスがある場合にすべて LoadBalancer で直接公開すること。** 1 つの Ingress または Gateway で複数のホストを提供できます。

## 試験のポイント

- ノード制御、運用負荷、コスト モデルの要件から Autopilot と Standard のいずれかを選択します。
- クラスターを作成し、認証情報を取得して、kubectl で Deployment と Service をデプロイします。
- 可用性を確保するため、ゾーンではなくリージョンを選択します。
- HPA (Pod) とクラスター オートスケーラー (ノード) を区別します。
- 問題のあるリリースに対してロールアウトおよびロールバック コマンドを使用します。

## まとめ

- GKE は Kubernetes コントロール プレーンを管理し、Autopilot はノードも管理します。
- Autopilot は Pod のリクエストに基づいて課金され、デフォルトでセキュリティが強化されています。Standard はノードの細かな制御を提供します。
- 本番環境の可用性を確保するには、リージョン クラスターを使用します。
- Deployment、Service、HPA でロールアウト、公開、スケーリングをカバーできます。
- 保存されたキーではなく、Workload Identity Federation for GKE でワークロードを認証します。
- リリースが失敗した場合は、`kubectl rollout undo` でロールバックします。
