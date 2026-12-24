---
id: clf-l-3.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.2]
lang: ja
title: "AWS global infrastructure: Region、Availability Zone、Edge Location"
summary: "Region の選び方、AZ ID による物理配置確認、Multi-AZ の回復性、Edge Location・Local Zones・Wavelength・Outposts の使い分けを解説します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-regions-availability-zones.html
    title: "Regions and Zones (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Availability Zones", "Local Zones", "Wavelength"]
  - url: https://docs.aws.amazon.com/global-infrastructure/latest/regions/aws-regions.html
    title: "AWS Regions (AWS documentation)"
    checked: 2026-11-24
    expect: ["Region"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
    title: "What is Amazon CloudFront? (AWS documentation)"
    checked: 2026-11-24
    expect: ["edge locations"]
  - url: https://docs.aws.amazon.com/global-infrastructure/latest/regions/az-ids.html
    title: "AZ IDs (AWS Regions and Availability Zones documentation)"
    checked: 2026-12-24
    expect: ["accounts created before November 2025", "All other Regions use a uniform mapping", "use1-az1"]
  - url: https://docs.aws.amazon.com/local-zones/latest/ug/how-local-zones-work.html
    title: "How AWS Local Zones work (AWS documentation)"
    checked: 2026-12-24
    expect: ["extension of an AWS Region in geographic proximity to your users", "Local Zones"]
  - url: https://docs.aws.amazon.com/outposts/latest/userguide/what-is-outposts.html
    title: "What is AWS Outposts? (AWS documentation)"
    checked: 2026-12-24
    expect: ["on premises", "Availability Zone"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief ドイツの online bank の infrastructure 判断
ドイツの digital bank は AWS 上に顧客 portal を計画しています。顧客 record は EU 内に保ち、data center 障害時も手動介入なしで利用を続け、ブラジルの顧客には公開画像を速く届ける必要があります。適切な **Region**、**Multi-AZ** layout、**Edge Location** 配信を選べば、EU data residency を崩さず 3 要件を扱えます。
:::

ドイツのオンライン銀行が AWS 上に新しい顧客ポータルを計画しています。法務チームからは、顧客データを欧州連合（EU）内に留めるよう求められています。経営陣は、データセンターで火災や停電が起きてもポータルが動き続けることを望んでいます。マーケティングチームからは、小規模事業を展開するブラジルの顧客で画像や明細の読み込みに数秒かかっているとの報告がありました。アーキテクトは設計レビューまでに、どのリージョンを選ぶか、いくつのアベイラビリティーゾーンを使うか、そしてデータを EU 外へ移さずに遠隔地ユーザーの表示をどう高速化するかという 3 つの判断をまとめる必要があります。

## AWS Region を優先順位に沿って選ぶ


**リージョン（Region）**とは、欧州（フランクフルト）、コード `eu-central-1` のように、AWS がデータセンター群を配置している世界中の物理的な場所です。Region は多くの resource にとって地理的な境界ですが、すべての service や control plane が同じ data residency behavior とは限りません。data を扱う service、feature、replication destination を個別に確認します。顧客が明示的に copy/replication を構成した場合の保存先も要件に含めます。

### Region の選び方

AWS のガイダンスでは 4 つの主要因が挙げられています。次の順序で検討します。

1. **コンプライアンスとデータレジデンシー。** 法律、規制当局、契約によりデータを特定の国や地域に留める必要がある場合があります。選択肢を絞り込む条件なので最優先で検討します。
2. **レイテンシー。** 大多数のユーザーに近いリージョンを選びます。
3. **サービスと機能の提供状況。** 新しいサービスや機能はすべてのリージョンで同時に提供されるわけではありません。必要なものが利用できるか確認します。
4. **料金。** 同じサービスでもリージョンによって料金が異なることがあります。

## Availability Zone と Edge Location、Local Zones、Wavelength、Outposts を区別する

### Availability Zone

**アベイラビリティーゾーン（AZ）**は、1 つのリージョン内にある、冗長化された電源、ネットワーク、接続性を備えた 1 つ以上の独立したデータセンターです。各リージョンには複数の AZ があります。AZ 同士は多くの場合数キロメートル以上物理的に離れており、1 つの AZ で火災、洪水、停電が起きても他の AZ に影響しません。リージョン内の AZ 間は高帯域幅・低レイテンシーのネットワークで接続されているため、アプリケーションを 1 つのシステムとして複数 AZ にまたがって稼働させられます。**2 つ以上の AZ** にアプリケーションを配置するのが高可用性を実現する標準的な方法です。

AZ 名と AZ ID は用途が異なります。一部の legacy Region では 2025 年 11 月より前に作成された account ごとに `us-east-1a` の物理対応が異なる場合があります。同じ legacy Region でも 2025 年 11 月以降に作られた account は共通 mapping です。それ以外の Region は uniform mapping です。したがって、この銀行 scenario の `eu-central-1a` は account ごと mapping の証拠ではありません。異なる account 間で物理 zone を合わせる必要がある場合は stable AZ ID を使います。

### エッジロケーションと Amazon CloudFront

**エッジロケーション**は、リージョンよりもはるかに多くの都市に配置された AWS の拠点です。コンテンツ配信ネットワーク（CDN）である **Amazon CloudFront** は、画像、動画、ファイル、Web ページをエッジロケーションにキャッシュし、ユーザーに最寄りの拠点から配信します。キャッシュにないリクエストは、銀行のリージョンにある S3 バケットやロードバランサーなどの**オリジン**へ取りに行きます。Route 53 の DNS や AWS Global Accelerator もエッジネットワークを活用します。

### ユーザーやオンプレミスにさらに近いインフラ

| オプション | 概要 | ユースケース |
|---|---|---|
| **AWS Local Zones** | 大都市圏のユーザー近くに配置された AWS のコンピュート・ストレージなどのサービス | その都市でのメディア、ゲーム、リアルタイムアプリ向けの 1 桁ミリ秒レイテンシー |
| **AWS Wavelength** | 通信事業者の 5G ネットワーク内に配置された AWS インフラストラクチャ | モバイル端末やコネクテッドデバイス向けの超低レイテンシー |
| **AWS Outposts** | 自社データセンター内に設置する AWS 管理のラックまたはサーバー | オンプレミスに留める必要があるが AWS API やサービスを使いたいワークロード |

## Single-AZ、Multi-AZ、Multi-Region の回復性を比較する

### 高可用性パターン

| パターン | 保護対象 | コストと労力 |
|---|---|---|
| **シングル AZ** | 単一インスタンスの障害を超えた保護はない | 最小。テスト環境向け |
| **Multi-AZ** | データセンターまたは 1 つのゾーンの障害 | 中程度。本番環境の標準 |
| **マルチリージョン** | リージョン規模の障害、他大陸のユーザーへの配信 | 最大。データ複製とフェイルオーバー設計が必要 |

## location 要求を証拠に変換する

顧客 data residency から候補 Region を絞り、法務担当が承認した範囲だけを比較します。各候補で必要な EC2 family、database option、security service、support feature の提供状況を確かめます。適格 Region 同士で実顧客の場所から latency を測り、最後に料金を比較します。近い Region でも必要 service や instance capacity が使えるとは限りません。

architecture ticket には friendly city name だけでなく `eu-central-1` のような Region code を記録します。backup、log、support export、cross-Region replica の保存先も明記します。primary database が Frankfurt にあっても backup を別 Region に複製すれば residency 要件を満たさない場合があります。data owner、許可 destination、必要 service、latency evidence、price estimate を記録します。

## 複数 account の物理配置には AZ ID を使う

```bash
aws ec2 describe-availability-zones \
  --region eu-central-1 \
  --query "AvailabilityZones[].[ZoneName,ZoneId]" \
  --output table
```

legacy independently mapped Region には US East (N. Virginia)、US West (N. California と Oregon)、Europe (Ireland)、Tokyo、Singapore、Sydney、São Paulo、AWS GovCloud (US-West) などがあります。対象 Region と account 作成時期を確認してから letter name を解釈します。`use1-az1` は `us-east-1` を利用する account に共通する物理 zone ID です。上の CLI query は account に見える ZoneName と安定した ZoneId を両方返すため、推測ではなく mapping を記録できます。

2 つの AZ を選んでも自動的に high availability になるわけではありません。各 zone に独立した capacity を動かし、data layer の障害時 behavior を設計し、health check が unavailable target を traffic から外す必要があります。1 subnet に 1 台だけの EC2 は Region に複数 AZ があっても単一 AZ 依存です。Multi-AZ database と EC2 Auto Scaling group は別々の設計要素で、それぞれ recovery test が必要です。

## 実際の latency 境界に合う edge extension を選ぶ

ブラジルからの ticket は公開画像が遅い一方、account data は EU に保つ要求です。CloudFront Edge Location は public static object を viewer の近くに cache し、origin は承認済み Region に残せます。画像を速く見せるために sensitive record を edge cache へ置きません。特定都市に近い compute が必要なら Local Zone の service list と network path を確認します。5G device から carrier network 内で極低 latency が必要なら Wavelength を検討します。自社施設で AWS-managed hardware を必要とする病院には Outposts が適します。それぞれ service support、connectivity、availability、cost が異なります。

## 選んだ場所だけでなく network path を検証する

warehouse との hybrid 接続では、Site-to-Site VPN は既存 internet 上の IPsec tunnel を使えるため早く導入しやすい方法です。予測可能な private bandwidth が必要なら Direct Connect の circuit と handoff location を手配します。VPN を backup に残す場合は routing を設計して failover を試します。唯一の ISP link が切れると、その link 上の VPN も使えません。両方向の route、gateway、customer equipment、必要 application port を記録します。個人 remote employee の Client VPN は、倉庫全体の network 接続とは異なる用途です。

受け入れ条件は requirement と evidence の一致です。data residency 承認、service availability、latency measurement、AZ placement、recovery test を記録します。計画 Region に必要 service がなければ、sensitive data を暗黙に移動せず承認済み候補へ戻します。zone failure 時に application が使えるか、data layer が write を受け付けるか、site link failure 時に別経路が実 traffic を運ぶかを試験します。各 test の owner と launch を止める結果も architecture record に記載します。

:::predict 確認前に予測する: 病院は患者 telemetry を自社施設内に保ちながら EC2/EBS を通常の AWS API で provision したいと考えています。一方、telecom startup は carrier の 5G network 内で極低 latency を求めています。どの 2 つの extension が適しますか。
**1. AWS Outposts** は AWS-managed hardware を病院の data center 内に設置します。**2. AWS Wavelength** は telecom provider の 5G network 内に AWS infrastructure を置きます。
:::

:::warning global infrastructure の落とし穴
- compliance を確認する前に最低料金の Region を選ばないでください。compliance と data residency が最初の filter です。
- workload を実行する AZ と、CloudFront/Route 53/Global Accelerator の traffic を cache・accelerate する Edge Location を混同しないでください。
- Local Zones は都市圏、Wavelength は 5G carrier edge、Outposts は自社 data center 内の rack/server です。
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.2) の確認点
- Region 選択の順序は compliance/residency、latency、service availability、pricing です。
- Multi-AZ は同一 Region 内の 2 つ以上の AZ を使う high-availability design です。
- CloudFront Edge Location は CDN caching、Local Zones は都市圏の低 latency、Wavelength は 5G network、Outposts は自社 facility 内 AWS hardware に対応します。
:::
