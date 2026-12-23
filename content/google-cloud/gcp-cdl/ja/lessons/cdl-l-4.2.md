---
id: cdl-l-4.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-4.2]
lang: ja
title: "Google Cloud のコンピューティング: Compute Engine、GKE、Cloud Run、Cloud Run functions"
summary: "Compute Engine で VM を実行すること、GKE でコンテナを実行すること、Cloud Run と Cloud Run functions でサーバーレスのコードを実行することのビジネス上の価値と、それらの選び方を説明します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/compute/docs/instances
    title: "Compute Engine instances (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["virtual machine"]
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/kubernetes-engine-overview
    title: "GKE overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Kubernetes", "Autopilot"]
  - url: https://cloud.google.com/run/docs/overview/what-is-cloud-run
    title: "What is Cloud Run (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Run", "scale"]
  - url: https://cloud.google.com/functions/docs/concepts/overview
    title: "Cloud Run functions overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Run functions"]
  - url: https://docs.cloud.google.com/run/docs/configuring/execution-environments
    title: "Cloud Run execution environments"
    checked: 2026-12-23
    expect: ["sandboxed"]
  - url: https://docs.cloud.google.com/run/docs/configuring/billing-settings
    title: "Cloud Run billing settings"
    checked: 2026-12-23
    expect: ["Request-based billing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 選挙の夜の急増で手動スケーリングが追いつかない
デジタルメディア企業は速報サイト、動画変換pipeline、編集者のuploadを契機に動くthumbnail生成scriptを運用しています。大ニュースでは5分でtrafficが10倍になります。技術者は週の半分をVMのpatch適用とclusterの手動拡張に費やしています。選挙の夜の遅延を受け、各workloadを適切な自動拡張型Google Cloud compute serviceへ割り当てます。
:::

## Google Cloudの4つの主要なcompute serviceを比較する

compute serviceは、細かなinfrastructure制御とmanaged運用の簡潔さの間で選択します。

| compute選択肢 | 顧客が管理するもの | scalingと課金 | 適する用途 |
|---|---|---|---|
| **Compute Engine**（VM） | OS、patch、software、scaling設定 | Instance Group。VM稼働中に課金 | OS制御や独自GPUが必要な旧式・商用app |
| **GKE**（managed Kubernetes） | Autopilotではworkload、Standardではnode pool | Podとnodeを自動拡張。Autopilotは要求resourceに課金 | Kubernetes移植性が必要な大規模microservice |
| **Cloud Run**（serverless container） | container imageまたはsource code | requestに応じ自動拡張しゼロまで縮小 | Web app、HTTP API、変動の大きいtraffic |
| **Cloud Run functions**（event駆動） | 小さな単一function | event / HTTP呼び出しごとに実行・課金 | Cloud StorageやPub/Subに応答する処理 |

**Compute Engine**はOSの自由度が高く、既存VMの移行、memory-optimizedやGPU machine、独自OSに向きます。安定した24時間稼働にはcommitted use discount、中断可能なbatchには**Spot VM**が候補です。**GKE**はGoogle管理のKubernetes control planeを提供します。**Autopilot**ではGoogleがunderlying node、security hardening、scalingを管理し、**Standard**では顧客がnode poolを細かく制御します。**Cloud Run**は標準的なstateless containerをHTTPS endpointとして実行し、急増時に拡張、夜間はゼロまで縮小します。**Cloud Run functions**（旧 Cloud Functions）はCloud Storageのfile到着やPub/Sub message等のeventに応答し、常時pollingするserverを不要にします。

```oca-lab
{
  "id": "cdl-4-2-compute-choice-branch",
  "type": "branch",
  "title": "判断ツリー: Compute Engine、GKE、Cloud Run、Cloud Run functionsを選ぶ",
  "prompt": "workloadの技術的制約を満たすGoogle Cloud compute serviceのうち、最もmanagedなものを選択します。",
  "trademark": "Google Cloud Digital Leader向けのcompute選択演習。Google Cloud、Compute Engine、GKE、Cloud Run、Cloud Run functionsはGoogle LLCの商標です。OpenCert AcademyはGoogleと提携していません。",
  "start": "c1",
  "nodes": {
    "c1": {
      "prompt": "workloadにはOSの完全な制御、custom kernel build、またはvendor認定済みの旧式VM imageが必要ですか？",
      "choices": [
        {
          "label": "はい。指定OS imageまたはkernelを直接実行する必要がある",
          "outcome": "Compute Engine",
          "verdict": "best",
          "explain": "Compute Engine ではゲスト OS を選び、管理できます。同じテンプレートからインスタンスを交換したり台数を増減したりする場合は、マネージド インスタンス グループを使います。"
        },
        {
          "label": "いいえ。code、function、標準containerをdeployできる",
          "next": "c2"
        },
        {
          "label": "ベンダー指定のカーネルが必要なアプリを Cloud Run のコンテナで実行する",
          "outcome": "指定のカーネルを実行環境に読み込めない",
          "verdict": "avoid",
          "explain": "Cloud Run は Google が管理する分離環境でコンテナを実行します。コンテナからゲスト OS を起動したり、カーネルを置き換えたりすることはできません。ベンダー認定済みの VM イメージで起動する必要があるなら、Compute Engine を使います。"
        }
      ]
    },
    "c2": {
      "prompt": "workloadの形と運用teamについて、最も適切な説明はどれですか？",
      "choices": [
        {
          "label": "storage uploadまたはPub/Sub eventで起動する小さな単機能script",
          "outcome": "Cloud Run functions",
          "verdict": "best",
          "explain": "Cloud Run functions はマネージド環境で Cloud Storage や Pub/Sub のイベントを処理できます。Cloud Run の料金とイベント配信サービスの費用を見積もります。"
        },
        {
          "label": "container化したstateless web app、REST API、またはtraffic変動の大きいmicroservice",
          "outcome": "Cloud Run",
          "verdict": "best",
          "explain": "Cloud Run がコンテナ インスタンスを管理します。最小インスタンス数が 0 のサービスは、処理するリクエストがなければ 0 まで縮小できます。"
        },
        {
          "label": "Kubernetes移植性と細かなorchestrationが必要な複雑なservice群",
          "outcome": "GKE (まずAutopilotを検討)",
          "verdict": "best",
          "explain": "GKE AutopilotはKubernetes APIを利用でき、Googleがnodeのprovisioning、patch、基本的なhardeningを管理します。"
        }
      ]
    }
  }
}
```

## 課金パターン、cold start、container portability

trafficの形と料金modelを合わせると費用を抑えられます。夜間は静かで短い急増があるserviceはCloud Runが適し、requestがないとzeroまで縮小します。一方、zeroからの再起動には短い**cold start**が発生する場合があります。遅延に敏感なendpointでは小さなminimum instance数を設定して抑えられます。24時間安定して動く処理は、committed use discountを適用したCompute EngineまたはGKEが安くなる場合があります。標準OCI containerなら、Cloud Run向けimageを後にGKEへdeployでき、service meshや複数clusterが必要になってもcodeの書き換えを避けられます。Cloud Runは標準的なcontainerを使うため、アプリの依存関係をimageに含めて同じ実行単位を保てます。運用チームは、移植先のKubernetes運用が必要になるまではcluster管理を引き受けずに済みます。

## 次の選挙に向けてメディア企業を再設計する

```text
Workload                 Legacy setup          Target Google Cloud    Primary business win
-----------------------  --------------------  ---------------------  -----------------------------------
Breaking-news website    6 manually scaled VMs Cloud Run              10x burst scaling; scale to zero
Video transcoding farm   4 oversized VMs       GKE Autopilot          Parallel batch containers; auto nodes
Upload thumbnail script  Cron job on a VM      Cloud Run functions    Triggered by Cloud Storage finalize
Vendor-certified ad srv  2 legacy VMs          Compute Engine (MIG)   Retains vendor-certified OS build
```

この構成ではpatch対象が12台から広告serverの2台へ減り、速報trafficは10倍の急増を自動吸収し、container releaseを数分でrollbackできます。動画処理は並列container jobに分け、upload完了を契機にthumbnail functionを実行します。

## 運用制御、security、team skillの詳しい比較

computeは人と運用体制の選択でもあります。local diskや特殊kernelが必要な旧式ERPはCompute Engineとpersistent disk、automated snapshot、managed instance groupに残します。ここではVMのguest OS、patch適用、image更新を顧客側が継続管理する責任も考慮します。APIが1〜5個ならCloud Runでcluster保守を避けられます。多数のmicroserviceを複数teamで運用する場合は、service分離、discovery、policy管理にGKEが役立ちます。特別なnode構成が不要ならAutopilotを先に検討します。file uploadやPub/Subで動く短いtaskはCloud Run functionsが合います。

securityもserviceごとに確認します。Compute Engineではguest OSを継続patchし、公開SSHを避けてIdentity-Aware Proxy経由のtunnelを使います。managed serviceを選べば全責任がGoogleへ移るわけではありません。顧客はidentity、権限、アプリ設定、データを引き続き保護します。GKEとCloud RunではCI/CDでcontainer imageをscanし、non-root、最小base image、serviceごとの最小権限service accountを採用します。

## peak traffic時によくあるscalingの落とし穴を避ける

autoscalingしても下流依存先に上限があれば詰まります。Cloud Runを2個から200個へ急拡張すると、小さなrelational DBのconnection poolを使い切る場合があります。compute拡張とconnection pooling、read-heavy page向けCloud CDN、非同期job向けPub/Sub bufferを組み合わせます。選挙、製品発売、季節販売などの前に現実的なload testを行い、DBや外部APIのlimitも確認します。

## computeのresilienceとrelease速度をbusiness SLAに合わせる

費用だけでなく安全なdeploy方法も比較します。Cloud Runのtraffic splitとrevision rollbackなら、利用者の5%に新releaseを見せ、latencyとerrorを確認して、悪化時に数秒で戻せます。GKEはrolling update、canary、GitOpsで管理する宣言的manifestを使えます。Compute Engineはmanaged instance group（MIG）のtemplateでVMを順次置換し、手動SSHに頼らないpatch運用を支援します。チーム共通のcompute選択基準を文書化すると、設計議論と新規projectの開始を速められます。

## launch後もcompute postureを継続確認する

workloadは初回release後も変化します。季節campaign向けに始めたCloud Run APIが、持続的なglobal trafficを処理するようになればcommitted use discountやGKE Autopilotを検討します。反対に大きなCompute Engine VMでidleなbatch scriptは、event駆動Cloud Run functionsへ移して費用を減らせます。Cloud Billing reportと合わせて半年ごとにcompute reviewを行います。利用傾向だけでなく、SLAやteam skillの変化も確認し、次の運用期間に合う構成を選び直します。すべてのtierをCloud Logging、Cloud Monitoring、least-privilege service accountに接続し、移行時にも監視やalertの欠落を作らないようにします。

:::predict 2人のstartupが、昼間は散発的に使われ夜は停止するstateless JSON APIを作ります。複数nodeのGKE Standard clusterを用意すべきですか？
**いいえ。** 小さな単一serviceにはKubernetes node運用が過剰です。containerを**Cloud Run**へdeployすれば、Googleが夜間のzeroまでのscaling、HTTPS終端、停止時間を抑えたrollbackを管理します。
:::

:::warning 要件を満たす中で最もmanagedなserviceを選ぶ
licensing、custom OS kernel、特殊hardwareで低レベル制御が必要なときにCompute Engineを選びます。要件に合うならCloud Run、Cloud Run functions、GKE Autopilotを先に検討し、運用負担を抑えます。
:::

:::exam-lens cdl-4.2で問われること
**Compute Engine**（完全な制御、旧式VM、MIG autoscaling）、**GKE**（managed Kubernetes、AutopilotとStandard）、**Cloud Run**（serverless container、zeroまでscaling）、**Cloud Run functions**（event駆動code）を事業要件に応じて使い分けます。trafficの形がserverlessとVMの費用にどう影響するかも理解します。
:::
