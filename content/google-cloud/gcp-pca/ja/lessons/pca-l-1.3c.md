---
id: pca-l-1.3c
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-1.3]
lang: ja
title: "コンピュートの選択: Compute Engine、GKE、Cloud Run、専用のマシン"
summary: "ワークロードをCompute Engine（マシンファミリー、カスタムVMとSpot VM）、GKE StandardとAutopilot、Cloud Runのサービス、ジョブ、関数、そしてGoogle Cloud VMware Engineに対応づける方法を説明します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/compute/docs/machine-resource
    title: "Machine families resource and comparison guide"
    checked: 2026-11-24
    expect: ["machine"]
  - url: https://cloud.google.com/compute/docs/instances/spot
    title: "Spot VMs (Google Cloud)"
    checked: 2026-11-24
    expect: ["spot vm"]
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/autopilot-overview
    title: "GKE Autopilot overview"
    checked: 2026-11-24
    expect: ["autopilot"]
  - url: https://cloud.google.com/run/docs/overview/what-is-cloud-run
    title: "What is Cloud Run"
    checked: 2026-11-24
    expect: ["cloud run"]
  - url: https://cloud.google.com/vmware-engine/docs/overview
    title: "Google Cloud VMware Engine overview"
    checked: 2026-11-24
    expect: ["vmware engine"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 基盤チームがCloud Run、GKE Autopilot、Compute Engineを比較する
ある eコマースグループが、買収後にプラットフォームを統合しています。VMware上にあるJavaのモノリス、コンテナで動く25のマイクロサービス、顧客をスコアリングする夜間のバッチジョブ、ベンダーのライセンスに縛られたレガシーなWindowsアプリケーション、そしてGPUを必要とする新しい画像認識機能があります。経営陣は、各ワークロードの要件を満たしつつ、運用の手間を最も少なくしたいと考えています。アーキテクトは、各ワークロードをGoogle Cloudのコンピュートの選択肢に対応づけ、その選択を説明しなければなりません。
:::

## サーバーレス、コンテナオーケストレーション、VM、GPU基盤を選ぶ

### Compute Engine

OSを完全に制御できる仮想マシンです。

- **マシンファミリー**: 汎用（コスト効率の良いワークロード向けのE2、バランスの良い性能向けのN2、N4、C3など）、コンピュート最適化（C2、Hシリーズ）、メモリ最適化（SAP HANAのような大規模データベース向けのMシリーズ）、アクセラレータ最適化（GPUを備えたAとGのシリーズ）、ストレージ最適化の選択肢。
- **カスタムマシンタイプ**では、vCPUとメモリを自分で選べるので、使っていないキャパシティに料金を払わずに済みます。
- **Spot VM**は、余剰のキャパシティを大幅な割引で使いますが、Googleがいつでも停止させることがあります。障害に強いバッチ、レンダリング、CIのワークロードに適しています。
- **マネージドインスタンスグループ**は、オートスケーリング、自動修復、ローリングアップデートを提供します。
- **ソールテナントノード**は、ライセンスやコンプライアンスのために、VMを専用のホストに隔離します。
- **確約利用割引**は、安定した利用に対してコストを下げます。

### Google Kubernetes Engine

マネージドのKubernetesです。

- **Autopilot**モード: Googleがノード、スケーリング、セキュリティの設定を管理します。料金はポッドのリソースに対して支払います。ノードレベルのカスタマイズが不要な、ほとんどの新しいクラスタに推奨されます。
- **Standard**モード: ノードプール（マシンタイプ、GPU、Spotノード、OSの設定）を自分で管理します。
- 機能: ゾーンをまたぐリージョナルクラスタ、キーなしでGoogle APIにアクセスするためのGKE向けWorkload Identity Federation、ノードの自動プロビジョニング、GPUとTPU、多数のクラスタのフリート管理。

### Cloud Run

サーバーレスのコンテナです。

- **サービス**は、リクエスト（HTTP、gRPC、イベント）を処理します。トラフィックに応じてスケールし、ゼロまで縮小できます。最小インスタンス数、同時実行の設定、リビジョン間のトラフィック分割をサポートします。
- **ジョブ**は、コンテナを完了まで実行します。タスクを並列に実行でき、バッチ処理に使います。
- **Cloud Run functions**（旧Cloud Functions）は、ソースからコードを関数としてデプロイし、イベントトリガーで起動します。
- Cloud Runは、一部の推論ワークロードに対してGPUもサポートします。

### Google Cloud VMware Engine

Google Cloudのベアメタル上で動く、完全マネージドのVMware環境です。VMを変換せずに、同じvSphereのツールを使ってVMwareのワークロードを移行できます。リファクタリングがまだできない場合に、データセンターを離れるための速い経路になります。

### ワークロードの対応づけ

| 要件 | 適した選択肢 |
|---|---|
| ステートレスなHTTPコンテナ、変動するトラフィック、運用の手間を最小限にしたい | Cloud Runのサービス |
| ソースから作るイベント駆動の関数 | Cloud Run functions |
| 完了まで実行されるバッチのコンテナ | Cloud Runのジョブ。大規模なHPC型のジョブならCompute EngineのBatch |
| Kubernetesの機能を必要とする多数のマイクロサービス | GKE Autopilot（ノードの制御が必要ならStandard） |
| OSレベルの制御、ライセンスのあるソフトウェア、特殊なドライバー | Compute Engine（ライセンスが求めるならソールテナント） |
| 素早く移行したいVMwareの環境 | Google Cloud VMware Engine |
| 障害に強く、中断してもよい処理 | Spot VM、またはGKEのSpotノード |
| GPUまたはTPUによる学習と提供 | アクセラレータ最適化のVM、アクセラレータを使うGKE、またはマネージドのMLプラットフォーム |

### コンピュートのプラットフォームを決める問い

短いリストの問いで、ほとんどのコンピュートの選択は決まります。

- **ワークロードは、OSへのアクセス、カーネルの設定、エージェント、特殊なドライバーを必要とするか？** Compute Engine。
- **コンテナとしてパッケージ化され、ステートレスか？** まずCloud Run。カスタムコントローラー、多数のサービスにまたがるサイドカー、ノードレベルの設定などのKubernetesの機能が必要ならGKE。
- **完了まで実行されるか？** Cloud Runのジョブ、またはBatch。
- **イベントによって起動され、短時間で終わるか？** Cloud Run functions。
- **変更なしでVMwareから移行しなければならないか？** Google Cloud VMware Engine。
- **中断に耐えられるか？** その場合、Spotのキャパシティでコストを大幅に下げられます。
- **チームは何を運用する方法を知っているか？** チームがうまく運用できないプラットフォームは、信頼性のリスクです。

これらの問いに、設計書の中で答えてください。試験のシナリオは、「チームにはKubernetesの経験がない」とか「アプリケーションは特定のLinuxカーネルモジュールを必要とする」といった表現の中に、この問いを隠していることがよくあります。

```oca-lab
{
  "id": "pca-l-1-3c-compute-choice",
  "type": "branch",
  "title": "最適なGoogle Cloudコンピュートを選ぶ",
  "prompt": "制御範囲と運用負荷のバランスが最も良い環境を選んでください。",
  "trademark": "Google Cloud Professional Cloud Architect 試験ガイドに基づくブラウザシミュレーションラボです。Google Cloud および gcloud は Google LLC の商標です。OpenCert Academy は Google LLC と提携していません。",
  "start": "stateless",
  "nodes": {
    "stateless": {
      "prompt": "予測不能なバーストがありノード管理ゼロを望むステートレスコンテナAPIにはどれが適切ですか。",
      "choices": [
        {
          "label": "Cloud Run",
          "next": "custom",
          "verdict": "best",
          "outcome": "ゼロスケールを含め運用負荷最小で自動拡張",
          "explain": "Cloud Runはクラスタノード管理を不要にします。"
        },
        {
          "label": "手動ノード更新のGKE Standard",
          "verdict": "avoid",
          "outcome": "単純なAPIには不要なクラスタ運用負荷が生じる",
          "explain": "GKE Standardは特殊ノード/DaemonSet要件向けです。"
        }
      ]
    },
    "custom": {
      "prompt": "専用GPUドライバやカーネル調整が必要な長時間VMにはどれが適切ですか。",
      "choices": [
        {
          "label": "GPU搭載Compute Engine",
          "verdict": "best",
          "outcome": "OS・ドライバ・ハードウェアを完全制御可能",
          "explain": "マネージド層で対応できない特殊要件にCompute Engineが適します。"
        },
        {
          "label": "Cloud Run functions",
          "verdict": "avoid",
          "outcome": "カーネルモジュールや専用OSドライバを自由に変更できない",
          "explain": "サーバーレス関数はホストOSを抽象化します。"
        }
      ]
    }
  }
}
```

## Right-size runtime flexibility against operational overhead

The architect's mapping:

1. **Java monolith on VMware**: move to **Google Cloud VMware Engine** first to meet the data center exit date, then refactor parts into services later.
2. **25 microservices**: **GKE Autopilot** regional cluster, because the services use Kubernetes features (custom resources, service mesh) the team already depends on.
3. **Nightly scoring**: **Cloud Run jobs** with 50 parallel tasks reading from BigQuery and writing results back; no cluster or VM to maintain.
4. **Windows app with vendor license**: Compute Engine VMs on **sole-tenant nodes**, because the license is bound to physical cores.
5. **Image recognition**: a GKE node pool with GPUs for model serving, and **Spot** GPU VMs for nightly retraining, with checkpoints so interruptions only lose minutes.

Deploying the scoring job:

```bash
gcloud run jobs create score-customers \
  --image=europe-docker.pkg.dev/acme/batch/scorer:2.4.0 \
  --region=europe-west1 --tasks=50 --parallelism=50 \
  --max-retries=2 --task-timeout=3600s \
  --service-account=scorer@acme-batch.iam.gserviceaccount.com
gcloud run jobs execute score-customers --region=europe-west1
```

運用チームは、今や140台のVMではなく、1つのVMware Engineのプライベートクラウド、1つのAutopilotクラスタ、そして少数のVMを管理します。

Cloud Run、GKE、Compute EngineはいずれもOCIコンテナを実行できるため、特殊要件が出たときだけ上位制御へ移行できます。

:::predict ステートレスなHTTP APIでGKE StandardよりCloud Runを選ぶべき場面はいつですか。
ゼロスケールやクラスタ運用負荷の最小化を求めるステートレスなコンテナAPIにCloud Runが最適です。
:::

:::warning 単一WebhookのためにフルGKEクラスタを構築しない
- **Autopilotで足りるのにGKE Standardを使うこと。** Standardではノードの管理が増えます。ノードの制御が必要でなければAutopilotを使ってください。
- **ステートレスなWebアプリにCompute Engineを使うこと。** Cloud Runなら、パッチ適用とスケーリングの作業が要りません。
- **中断できないワークロードにSpot VMを使うこと。** チェックポイントや再試行を備えた場合だけ使ってください。
- **データセンターを離れる前にすべてをリファクタリングすること。** VMware Engineやリホストなら期日に間に合います。モダナイズはその後にしてください。
- **ライセンスを無視すること。** ライセンスによっては、ソールテナントノードや、持ち込みライセンスのルールが必要です。
- **どこでもデフォルトのマシンタイプを使うこと。** カスタムタイプと推奨事項を使って、適切なサイズに調整してください。
- **起動時間を忘れること。** Cloud Runのコールドスタートや、VMの起動時間は、レイテンシに敏感なサービスに影響します。Cloud Runには最小インスタンス数を、VMには事前にインストールしたイメージを、GKEにはレディネスプローブを使い、新しいキャパシティが準備できてからトラフィックを受けるようにしてください。
- **状態の計画がないこと。** VMやコンテナのローカルディスクは、インスタンスが置き換えられると消えます。状態は、マネージドデータベース、Cloud Storage、またはFilestoreに保存してください。
:::

:::exam-lens 移植性、制御範囲、運用負荷の観点からコンピュートを選ぶ
- ワークロードを、Compute Engine、GKE（AutopilotまたはStandard）、Cloud Runのサービス、ジョブ、関数、またはVMware Engineに対応づける。
- マシンファミリー、カスタムマシンタイプ、Spot VM、ソールテナントノード、確約利用割引を選ぶ。
- 要件が許す場合は、マネージドとサーバーレスの選択肢を優先する。
- GPU、TPU、専用のマシンが必要になる場面を見分ける。

主なポイント:

- Compute Engineは完全な制御を提供する。マシンファミリー、カスタムタイプ、Spotを適した場面で選ぶ。
- GKE Autopilotは、Googleがノードを管理してKubernetesを動かす。Standardはノードの制御を与える。
- Cloud Runは、バッチジョブを含むコンテナと関数をサーバーレスで動かす。
- VMware Engineは、変換せずにVMwareの環境を移行する。
- 要件を満たす中で、最もマネージドな選択肢を選ぶ。
:::
