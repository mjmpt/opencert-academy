---
id: saa-l-3.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.2]
lang: ja
title: "高性能コンピュート: EC2 インスタンスタイプ、プレイスメントグループ、弾性スケーリング"
summary: "ボトルネックとなるリソースを特定し、EC2 インスタンスタイプを比較して、実測性能に対して配置とスケーリングを検証します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-types.html
    title: "Amazon EC2 instance types"
    checked: 2026-12-23
    expect: ["compute optimized", "memory optimized"]
  - url: https://aws.amazon.com/ec2/instance-types/r7i/
    title: "Amazon EC2 R7i instances"
    checked: 2026-12-23
    expect: ["r7i.8xlarge", "r7i.24xlarge"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instance-types.html
    title: "AWS CLI reference: ec2 describe-instance-types"
    checked: 2026-12-23
    expect: ["--instance-types", "sizeinmib"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/placement-strategies.html
    title: "Placement strategies for EC2 placement groups"
    checked: 2026-12-23
    expect: ["seven running instances", "high-bisection"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/efa.html
    title: "Elastic Fabric Adapter for AI/ML and HPC workloads"
    checked: 2026-12-23
    expect: ["os-bypass", "availability zone"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/burstable-credits-baseline-concepts.html
    title: "Key concepts for burstable performance instances"
    checked: 2026-12-23
    expect: ["cpucreditbalance", "baseline utilization"]
  - url: https://docs.aws.amazon.com/compute-optimizer/latest/ug/view-ec2-recommendations.html
    title: "Viewing EC2 instance recommendations"
    checked: 2026-12-23
    expect: ["under-provisioned", "memory"]
  - url: https://aws.amazon.com/ec2/instance-types/inf2/
    title: "Amazon EC2 Inf2 instances"
    checked: 2026-12-23
    expect: ["inferentia2", "text summarization"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 3 チームが異なる EC2 ボトルネックを報告している
ある研究ラボは 3 つのジョブに同じ汎用ファミリーを使っています。インメモリ比較はピークで 600 GiB、64 ノードのシミュレーションはノード間データ交換に時間を費やし、ステータスポータルは夜間静かで営業時間中にバーストします。キャパシティチケットでは各ワークロードの候補インスタンスと再現可能な比較が求められています。
:::

## 代表的な実行でボトルネックを分類する

メモリ制約分析ではピークメモリ使用量、スワップ、実行時間を追跡します。OS や並列プロセス、成長の余白を見込んでください。vCPU を増やすだけではデータが収まる保証はありません。シミュレーションでは計算時間と通信待ち時間を分けて計測します。

ポータルではバースト中の p95 応答レイテンシとリクエスト率を測定し、一時的な高 CPU とクレジットを枯渇させ得る持続負荷を比較します。DB 再接続や下流 API 待ちが原因なら Web 増強で圧迫が増します。

| 実測ボトルネック | 評価するカテゴリ | コミット前の確認事項 |
|---|---|---|
| CPU 集約のエンコードや分析 | コンピューティング最適化（C 系） | 同じ入力での実行時間と利用可能 vCPU |
| 大規模インメモリ作業セット | メモリ最適化（R または X 系） | 常駐メモリ、スワップ、OS 余白 |
| 高スループット一時ローカル領域 | instance store 対応ストレージ最適化 | ローカルデータ消失時の復旧 |
| GPU やアクセラレーター依存推論 | 高速化コンピューティング（例: Inf2） | モデル・ランタイム互換性、スループット、レイテンシ |
| 平均低 CPU で短いバースト | バーストパフォーマンス（T 系） | クレジット残量、ベースライン、超過料金 |
| 密結合並列シミュレーション | 適切なネットワーク付き HPC 対応 EC2 | ノード間通信時間と配置可用性 |

EC2 タイプはファミリー、世代、属性、サイズを示します。x86 バイナリが Arm ベースの AWS Graviton で無変更動作すると仮定せずビルドとテストを行ってください。たとえば [AWS Inf2 インスタンスページ](https://aws.amazon.com/ec2/instance-types/inf2/) はテキスト要約を含む推論向け AWS Inferentia2 を説明しています。同じ入出力長で比較します。

## ドキュメント化されたインスタンス容量を確認する

[AWS CLI describe-instance-types 例 1](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instance-types.html#examples) を適応し、2 つの R7i サイズを読み取り専用で比較します。

```bash
aws ec2 describe-instance-types --region eu-west-1 \
  --instance-types r7i.8xlarge r7i.24xlarge \
  --query 'InstanceTypes[].{Type:InstanceType,VCPUs:VCpuInfo.DefaultVCpus,MemoryMiB:MemoryInfo.SizeInMiB}' \
  --output json
```

出力はドキュメント容量を示します。[R7i 仕様](https://aws.amazon.com/ec2/instance-types/r7i/) のメモリは GiB 単位のため、1,024 倍して CLI の MiB と比較します。

```json
[
  {"Type": "r7i.8xlarge", "VCPUs": 32, "MemoryMiB": 262144},
  {"Type": "r7i.24xlarge", "VCPUs": 96, "MemoryMiB": 786432}
]
```

256 GiB では 600 GiB に足りません。768 GiB ならピーク時に 168 GiB の余白があります。本番同時実行時のスパイク、完了実行当たりコスト、対象 AZ での提供とクォータを確認してください。

## 通信と障害境界に合わせて配置を選ぶ

クラスタープレイスメントグループは密結合ノードを単一 AZ 内の高帯域ネットワークセグメントへ配置します。Elastic Fabric Adapter（EFA）は対応 HPC アプリに低レイテンシ転送を提供します。チェックポイントは AZ 外に保管してください。

32 ノード 80 分から 64 ノード 50 分へ短縮された場合、速度比は 1.6 倍ですが消費は 2,560 対 3,200 ノード分です。EFA による通信時間削減は別個に記録します。

スプレッドプレイスメントグループはリージョン内のラックレベル分散で 1 AZ・1 グループあたり最大 7 実行インスタンスを別ラックへ置きます。パーティションプレイスメントグループは分散データ系向けにラックをパーティション分離します。AZ 全体の喪失に耐えるには複数 AZ を使ってください。

## ピークに対するポータルの応答をテストする

バーストインスタンスはベースライン超えに CPU クレジットを使います。Standard モードでは枯渇時にベースラインへ制限され、Unlimited モードでは超過料金が発生し得ます。需要サイクル全体でクレジットとレイテンシを確認します。

営業時間ピークが予測可能なら開場前のスケジュール増強と target tracking を併用します。AWS Compute Optimizer も参考にできますが、季節ピークやメモリ指標が欠ける場合はサイズ縮小を採用しないでください。

リリース記録に新旧タイプ、CPU アーキテクチャ、ソフトウェア版、イメージ、入力サイズ、ピーク負荷を残し、同一クエリで再検証してください。

:::exam-lens 仕様、配置、弾力性を区別する
実測ボトルネックからインスタンスカテゴリを選び、通信・分離要件には配置と適切なネットワークインターフェースを使い、変動需要には弾性キャパシティを当てます。変更後は対象リージョンで同一テストデータにより検証してください。
:::
