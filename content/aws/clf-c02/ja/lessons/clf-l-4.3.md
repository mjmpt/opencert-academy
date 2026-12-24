---
id: clf-l-4.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.3]
lang: ja
title: "AWS Support と technical resource: Health、Trusted Advisor、help"
summary: "Support plan、AWS Health event、Trusted Advisor recommendation、公式 help resource を incident evidence に沿って選びます。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/awssupport/latest/user/aws-support-plans.html
    title: "AWS Support plans (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["AWS Business Support+", "AWS Enterprise Support", "AWS Unified Operations", "24x7 phone, web, and chat"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/support-plans-eos.html
    title: "Developer, Business, and Enterprise On-Ramp end of support (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["January 1, 2027", "throughout 2026", "AWS GovCloud (US) Region"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
    title: "AWS Trusted Advisor (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["save money", "Service Limits category", "all Trusted Advisor checks"]
  - url: https://docs.aws.amazon.com/health/latest/ug/what-is-aws-health.html
    title: "What is AWS Health? (AWS documentation)"
    checked: 2026-12-24
    expect: ["AWS Health Dashboard", "Amazon EventBridge", "AWS Health API"]
  - url: https://docs.aws.amazon.com/health/latest/ug/cloud-watch-events-integration.html
    title: "Configuring Amazon EventBridge for AWS Health (AWS documentation)"
    checked: 2026-12-24
    expect: ["specific AWS Health events", "when events change"]
  - url: https://docs.aws.amazon.com/marketplace/latest/buyerguide/what-is-marketplace.html
    title: "What is AWS Marketplace? (AWS documentation)"
    checked: 2026-12-24
    expect: ["third-party software"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["AWS Support plans", "AWS knowledge center", "AWS Trust and Safety team"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/support/describe-services.html
    title: "AWS CLI reference: describe-services"
    checked: 2026-12-24
    expect: ["--service-code-list", "SubscriptionRequiredException"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 午前 3 時の checkout outage
深夜の checkout outage で team は AWS 側の service event、構成上の security recommendation、technical support case を切り分ける必要があります。AWS Health、Trusted Advisor、Support plan と公式 help resource の役割を混同せず、account scope と incident evidence を記録します。
:::

ある小売チェーンが AWS 上でレジ決済システムを運用しています。先月、午前 3 時にデータベース障害が発生しましたが、同社は Basic Support しか契約していなかったため技術ケースで AWS に連絡できず、朝まで待つしかありませんでした。店舗では 4 時間にわたりカード決済が停止しました。CTO は今、本番環境向けの 24 時間 365 日体制の技術サポート、繁忙期前のアーキテクチャレビューを担当する専任の AWS 窓口、自社リソースに影響する AWS 側インシデントを把握する手段、そしてケースを起票する前にエンジニアが確認すべきリソース一覧を求めています。クラウドマネージャーにそのチケットが割り当てられました。

## 要件に合う AWS Support plan を選ぶ

### AWS Support プラン（現行ラインナップ）

| プラン | 主な機能 |
|---|---|
| **Basic** | すべてのアカウントに標準付属。アカウントと請求のサポート、サービスクォータ引き上げ、ドキュメント、ホワイトペーパー、AWS re:Post、Trusted Advisor の基本チェック、AWS Health Dashboard |
| **AWS Business Support+** | 顧客環境を把握する AI 支援付きの 24 時間 365 日技術サポートと AWS エンジニアへのアクセス。Trusted Advisor の全チェック |
| **AWS Enterprise Support** | 上記すべてに加え、専任の**テクニカルアカウントマネージャー（TAM）**、ビジネスクリティカルなケースへのより迅速な応答、および AWS Security Incident Response を標準付帯 |
| **AWS Unified Operations** | ミッションクリティカルな運用向けに最も密接な連携を提供する最上位プラン |

AWS は、従来の **Developer**、**Business**、**Enterprise On-Ramp** プランを 2027 年 1 月 1 日に終了すると発表しています。それらのプランを掲載した古い学習教材は、新規顧客向けの現行情報としては古くなっています。AWS GovCloud (US) Region は例外で、従来の 3 プランも引き続き利用できます。Enterprise On-Ramp の既存顧客は、2026 年中の契約更新時や段階的な移行で Enterprise Support に移り、事前にメールで通知を受け取ります。

### プランの選び方

| 要件 | 要件を満たす最下位プラン |
|---|---|
| 請求に関する質問とクォータ引き上げのみ | Basic |
| 本番環境向けの 24 時間 365 日技術ケース | Business Support+ |
| 専任 TAM とプロアクティブなレビュー | Enterprise Support |
| 最も密接な連携を伴うミッションクリティカル運用 | Unified Operations |

### AWS Trusted Advisor

**AWS Trusted Advisor** は顧客の AWS 環境を検査し、コスト削減、システムの可用性やパフォーマンス向上、セキュリティギャップ解消の機会がある場合に推奨事項を提示します。カテゴリにはコスト最適化、パフォーマンス、セキュリティ、耐障害性、サービス制限（クォータ）、運用上の優秀性があります。Basic では基本チェックのみが利用でき、Business Support+ 以上ではすべてのチェックが利用可能になり、AWS Support API からも利用できます。

### AWS Health

**AWS Health** は、使用中のリソースと AWS サービスの状態を継続的に可視化します。**AWS Health Dashboard** には、1 つの AZ での障害、予定されたメンテナンス、対応が必要な通知など自社アカウントに影響するイベントと、一般的なサービスステータスが表示されます。Amazon EventBridge のルールで AWS Health イベントをチャットチャネルなどへ転送できます。AWS Health API への直接アクセスは対象プランの条件を確認します。

### ケース起票前に答えを探すリソース

| リソース | 提供内容 |
|---|---|
| **AWS ドキュメント**と**ホワイトペーパー** | 各サービスの公式リファレンスおよびアーキテクチャ指針 |
| **AWS Prescriptive Guidance** | 移行やアーキテクチャのための検証済み戦略、ガイド、パターン |
| **AWS Knowledge Center** | よくあるサポート質問に対する回答集 |
| **AWS re:Post** | AWS エキスパートも参加するコミュニティ Q&A |
| **AWS ブログ**と **AWS Skill Builder** | 最新情報、事例、トレーニング |

### パートナーと Marketplace

- **AWS Partner Network (APN)** には、ワークロードの設計・移行・運用を支援するコンサルティングパートナーである**システムインテグレーター**と、AWS 上で動作または連携するソフトウェアを販売する**独立系ソフトウェアベンダー（ISV）**が含まれます。パートナーにはトレーニングや認定などの特典が提供されます。
- **AWS Marketplace** は、AWS 上で検索、購入、デプロイ、管理できるサードパーティ製ソフトウェア、データ、サービスの厳選デジタルカタログです。料金は AWS の請求書にまとめられ、コスト管理、ガバナンス、利用権管理のツールも提供されます。
- **AWS プロフェッショナルサービス**および **AWS ソリューションアーキテクト**は、大規模案件や設計ガイダンスを支援する AWS 自身の専門家です。

### 不正利用（Abuse）の報告

スパム、ポートスキャン、サービス拒否（DoS）攻撃、違法コンテンツなどに AWS リソースが悪用されている場合、自社リソースか他顧客のリソースかを問わず、**AWS Trust and Safety チーム**へ報告します。

## 実際の仕組み

クラウドマネージャーはサポート方針をまとめます。

```text
要件                                     回答
決済システム向け 24x7 技術サポート       AWS Business Support+（最低ライン）
アーキテクチャレビューの専任窓口         AWS Enterprise Support（TAM）
自社リソースに影響する AWS 側障害        AWS Health Dashboard、EventBridge へイベント連携
コスト・セキュリティ・制限の健全性確認   Trusted Advisor（有料プランで全チェック利用）
決定: 本番アカウントに Enterprise Support を採用
```

### 午前 3 時のケース起票

新しいプランにより、オンコール担当エンジニアは **Support Center** を開き、技術サポート、対象サービス（Amazon RDS）、本番影響に見合う重要度を選択してケースを起票します。CLI を使う場合は、起票前に有効なサービスコードとカテゴリコードを取得します。次の参照には AWS Support API を利用できるプランが必要です。取得した値から実際のサービスとカテゴリを選び、重要度は本番影響に応じて決めます。

```bash
aws support describe-services \
  --region us-east-1 \
  --query 'services[].{Name:name,Code:code,Categories:categories[].code}' \
  --output json
```

### AWS Health イベントのルーティング

チームは RDS と EC2 に関する AWS Health イベントに一致する EventBridge ルールを作成し、オンコールチャネル向けの SNS トピックへ送信します。AWS がデータベースホストのメンテナンスを予定した際も、障害発生時ではなく数日前に把握できるようになります。

### エンジニアが最初に確認するリスト

ケースを起票する前に、エンジニアはまず AWS Health Dashboard で AWS 側のイベントを確認し、次にエラーメッセージを Knowledge Center と AWS ドキュメントで調べ、その後 re:Post を確認します。繁忙期前のアーキテクチャレビューは TAM と予約し、Trusted Advisor の検出結果レビューも併せて実施します。

## よくある落とし穴

- **Basic プランで技術ケースを起票できると思い込むこと。** Basic はアカウントと請求のサポートのみです。技術サポートには有料プランが必要です。
- **Business Support+ に TAM が含まれると思い込むこと。** 専任 TAM が付くのは Enterprise Support 以上です。
- **古いプラン名を使うこと。** Developer、Business、Enterprise On-Ramp は終了予定であるため、現行ラインナップを覚えてください。
- **Trusted Advisor と AWS Health を混同すること。** Trusted Advisor は顧客の設定を検査し、AWS Health は顧客に影響する AWS 側イベントを通知します。
- **不正利用の報告をサポートケースだけで済ませようとすること。** 不正利用の報告先は AWS Trust and Safety チームです。

## 試験のポイント

- 現行の AWS Support プランを比較し、要件を満たす最下位のプランを選ぶ。
- Trusted Advisor のチェック項目と、全チェックを利用できるプランを把握する。
- 自社リソースに影響するイベントを把握する手段として AWS Health Dashboard と AWS Health API を識別する。
- セルフヘルプリソースとしてドキュメント、Prescriptive Guidance、Knowledge Center、re:Post を識別する。
- APN、システムインテグレーター、ISV、AWS Marketplace、Trust and Safety チームの役割を説明する。

## まとめ

- 現行プランは Basic、Business Support+、Enterprise Support、Unified Operations です。
- Business Support+ で 24 時間 365 日の技術サポートが加わり、Enterprise Support で専任 TAM が加わります。
- Trusted Advisor はコスト、パフォーマンス、セキュリティ、耐障害性、制限に関する改善提案を行います。
- AWS Health は自社アカウントに影響する AWS イベントを表示し、自動化にも連携できます。
- パートナー、Marketplace、ドキュメント、re:Post、Trust and Safety チームがサポート体制を補完します。

## インシデントの調査に必要な情報源を選ぶ

AWS Health は service event と resource status を示し、Trusted Advisor は設定・cost・security recommendation を提供します。technical engineer の回答が必要なら Support plan の case entitlement を確認します。Health event は support engineer response ではなく、recommendation も outage root cause の証明ではありません。

checkout case には account、Region、service/resource ID、発生時刻と timezone、影響 user、直近変更、error rate、復旧状況を記録します。password、access key、顧客 card data を添付しません。最初に公式 documentation/Knowledge Center を検索し、必要なら適切な severity と plan で case を作成します。

## 作業に合った支援を探す

AWS Docs は product configuration、Knowledge Center はよくある troubleshooting、AWS Health は service/account event、Trusted Advisor は recommendation を扱います。AWS Marketplace partner は契約と製品選定の対象で AWS Support case と同じものではありません。RDS resource の予定変更 alert と unencrypted storage recommendation は別 service で確認します。technical case の利用可否は現在の plan と entitlement に依存するため、現行 plan page を確認します。

:::predict 確認前に予測する: manager が RDS resource に影響する AWS scheduled change alert と、unencrypted storage 等の定期 configuration recommendation を求めています。どの service が適し、technical case を開く際に何を確認しますか。
AWS Health scheduled change event と Trusted Advisor check を使います。technical case の entitlement は現行 AWS Support plan によって確認します。
:::
:::warning event、finding、engineer response を混同しない
AWS Health event は service/resource event、Trusted Advisor finding は recommendation、Support case response は plan に応じた technical support です。各 source の時間範囲と account/Region scope を確認します。
:::
:::exam-lens CLF-C02 objective clf-4.3: technical resource と Support option
- AWS Health は service event、Trusted Advisor は recommendation、AWS Support は plan に応じた case response です。
- 公式 docs、Knowledge Center、Marketplace の役割を区別し、現在の plan entitlement を確認します。
:::
