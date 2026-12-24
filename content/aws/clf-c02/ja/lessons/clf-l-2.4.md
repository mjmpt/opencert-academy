---
id: clf-l-2.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.4]
lang: ja
title: "セキュリティサービス: Shield、WAF、GuardDuty、Inspector、Security Hub と支援先"
summary: "攻撃の防御、脅威検知、脆弱性や機密データの発見に使う AWS サービスを区別し、ネットワーク制御、finding の確認、ガイダンスの入手先を学びます。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/shield-chapter.html
    title: "AWS Shield (AWS documentation)"
    checked: 2026-11-24
    expect: ["DDoS"]
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html
    title: "AWS WAF (AWS documentation)"
    checked: 2026-11-24
    expect: ["web application firewall"]
  - url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
    title: "What is Amazon GuardDuty? (AWS documentation)"
    checked: 2026-11-24
    expect: ["threat detection"]
  - url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
    title: "What is Amazon Inspector? (AWS documentation)"
    checked: 2026-11-24
    expect: ["vulnerability", "Amazon EC2 instances", "container images in Amazon ECR", "Lambda functions"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html
    title: "What is AWS Security Hub? (AWS documentation)"
    checked: 2026-11-24
    expect: ["security posture"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
    title: "AWS Trusted Advisor (AWS Support User Guide)"
    checked: 2026-11-24
    expect: ["close security gaps"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-are-securityhub-services.html
    title: "What are Security Hub and Security Hub CSPM?"
    checked: 2026-12-24
    expect: ["Security Hub CSPM", "Security Hub", "GuardDuty", "Inspector"]
  - url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
    title: "What is Amazon Macie?"
    checked: 2026-12-24
    expect: ["sensitive data", "Amazon S3"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 悪い週のインシデント対応計画
オンラインチケット販売会社で 3 日続けて問題が起きました。火曜日のコンサート販売中には大量の DDoS 通信が発生し、水曜日には漏えいした認証情報が悪意ある IP から呼び出され、木曜日には EC2 Web server 2 台で未修正ライブラリの CVE が見つかりました。各脅威を適切な **AWS の防御、検知、スキャン、集約サービス**に結び付ければ、運用チームは一貫した対応計画を立てられます。
:::

## エッジ防御から一元的な可視化までの AWS セキュリティサービス

```oca-walkthrough
{
  "id": "clf-l-2-4-security-pipeline",
  "mode": "flow",
  "platform": "AWS Layered Security Architecture",
  "title": "DDoS、Web 攻撃、進行中の脅威、CVE に適した AWS セキュリティサービスを選ぶ",
  "caption": "Shield は DDoS の大量通信を緩和し、WAF は悪意ある HTTP 通信をフィルタリングします。GuardDuty はログから進行中の脅威を検出し、Inspector はソフトウェア脆弱性をスキャンし、Security Hub は検出結果を集約します。",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    {
      "id": "sh",
      "role": "DDoS 防御",
      "label": "AWS Shield"
    },
    {
      "id": "waf",
      "role": "L7 HTTP フィルター",
      "label": "AWS WAF"
    },
    {
      "id": "gd",
      "role": "脅威検出",
      "label": "Amazon GuardDuty"
    },
    {
      "id": "insp",
      "role": "CVE スキャン",
      "label": "Amazon Inspector"
    },
    {
      "id": "hub",
      "role": "一元表示",
      "label": "AWS Security Hub"
    }
  ],
  "edges": [
    {
      "from": "sh",
      "to": "waf",
      "label": "正常な L3/L4 通信"
    },
    {
      "from": "waf",
      "to": "gd",
      "label": "実行時ログ"
    },
    {
      "from": "gd",
      "to": "hub",
      "label": "脅威の検出結果"
    },
    {
      "from": "insp",
      "to": "hub",
      "label": "CVE の検出結果"
    }
  ],
  "steps": [
    {
      "label": "1. エッジで大量の DDoS 通信を緩和する (AWS Shield)",
      "note": "Shield Standard は全 AWS アカウントで自動的に有効になり無料です (CloudFront/Route 53 の L3/L4 保護)。有料の Shield Advanced は緩和機能を強化し、Shield Response Team (SRT) と DDoS 起因のスケーリング料金保護を追加します。",
      "activeNodes": [
        "sh"
      ],
      "states": {
        "sh": "DDoS を緩和"
      },
      "badge": "Shield は大量通信を止め、WAF は HTTP payload を検査します"
    },
    {
      "label": "2. 悪意ある HTTP リクエストと bot をフィルタリングする (AWS WAF)",
      "note": "CloudFront、Application Load Balancer、API Gateway に関連付けた WAF は SQL injection、XSS、不正 bot、地域条件、高レートのスクレイピング要求をブロックできます。",
      "activeNodes": [
        "sh",
        "waf"
      ],
      "activeEdge": "sh->waf",
      "states": {
        "waf": "SQL インジェクションや過剰なリクエストをルールで制御"
      },
      "badge": "AWS Firewall Manager で Organizations 全体に WAF/Shield ルールを適用"
    },
    {
      "label": "3. ログから進行中の侵害を検出する (Amazon GuardDuty)",
      "note": "GuardDuty は CloudTrail、VPC Flow Logs、DNS logs を脅威情報と機械学習で分析します。エージェントなしで、侵害されたキー、暗号通貨マイニング、不審な IP を検出します。",
      "activeNodes": [
        "gd"
      ],
      "states": {
        "gd": "窃取キーを検知"
      },
      "badge": "リージョン単位のサービスです。利用するすべての Region で有効にします"
    },
    {
      "label": "4. EC2、ECR image、Lambda の CVE をスキャンする (Amazon Inspector)",
      "note": "Inspector は EC2 instance、ECR container image、Lambda function を継続的にスキャンし、既知のソフトウェア脆弱性や意図しないネットワーク露出を検出します。新しい CVE が公開された後も再スキャンします。",
      "activeNodes": [
        "insp"
      ],
      "states": {
        "insp": "古い library の CVE"
      },
      "badge": "S3 内の機密 PII を見つける場合は Amazon Macie を使う"
    },
    {
      "label": "5. 検出結果とセキュリティ状況を集約する (AWS Security Hub)",
      "note": "Security Hub は GuardDuty、Inspector、Macie、パートナーツールの検出結果を複数アカウントの dashboard に集め、セキュリティ標準に照らして確認します。Amazon Detective は根本原因の調査に使います。",
      "activeNodes": [
        "gd",
        "insp",
        "hub"
      ],
      "activeEdge": "insp->hub",
      "states": {
        "hub": "統合されたセキュリティ状況"
      },
      "badge": "散在する alert を優先順位付きの対応キューにまとめる"
    }
  ]
}
```

## AWS セキュリティおよびガイダンスサービスの早見表

| セキュリティ上の課題 | AWS サービス | 試験で識別する語句 |
|---|---|---|
| **DDoS 防御** | **AWS Shield** (**Standard** は無料で自動、**Advanced** は有料で SRT とコスト保護を追加) | DDoS flood、L3/L4、Shield Response Team |
| **Web request のフィルタリング** | **AWS WAF** (CloudFront、ALB、API Gateway 上) | SQL injection、XSS、IP の rate limit、bot 制御 |
| **複数アカウントの firewall ルール** | **AWS Firewall Manager** | AWS Organizations 全体の WAF、Shield Advanced、Security Group を一元管理 |
| **進行中の脅威検知** | **Amazon GuardDuty** | CloudTrail、VPC Flow Logs、DNS logs を脅威情報と ML で分析 |
| **ソフトウェア脆弱性スキャン** | **Amazon Inspector** | **EC2、ECR、Lambda** の CVE とネットワーク露出を自動スキャン |
| **S3 内の機密データ検出** | **Amazon Macie** | **Amazon S3** 内の PII、クレジットカード情報、公開状態を検出 |
| **根本原因の調査** | **Amazon Detective** | アクティビティグラフで検出結果の原因を調査 |
| **検出結果と状況の集約** | **AWS Security Hub** | GuardDuty/Inspector/Macie の検出結果を集約しセキュリティ標準を確認 |
| **instance と subnet の firewall** | **Security Group** (stateful、許可のみ) と **Network ACL** (stateless、許可と拒否) | VPC のネットワーク制御 |
| **設定ガイダンスと第三者製品** | **AWS Trusted Advisor** (security check)、**AWS Marketplace** (第三者 firewall)、**AWS Knowledge Center / Security Center / Docs** | 開いた port や root MFA の不足を改善、partner 製品を購入 |

利用中の Region で GuardDuty を有効にするコマンド例です。

```bash
aws guardduty create-detector --enable --region eu-west-1
```

:::predict 確認前に予測する: エンジニアが (1) EC2 と ECR container image の古い library に含まれる既知 CVE を自動で見つけ、(2) Amazon S3 bucket に公開された顧客の Social Security Number が含まれていないか自動検出したいと考えています。どの 2 つの AWS サービスを選びますか。
**1. Amazon Inspector** は EC2、ECR、Lambda のソフトウェア脆弱性 (CVE) と意図しないネットワーク露出をスキャンします。**2. Amazon Macie** は **Amazon S3** 内の機密データ (PII) と公開・未暗号化 bucket の状態を検出します。
:::

:::warning AWS セキュリティサービスの混同に注意
- 大量の DDoS に WAF を選ばないでください。DDoS flood は **Shield**、HTTP/HTTPS request 内容の SQLi、XSS、rate limit は **WAF** が扱います。
- GuardDuty と Inspector を混同しないでください。**GuardDuty** はログから進行中の脅威を検出し、**Inspector** はソフトウェア脆弱性 (CVE) をスキャンします。
- Shield Standard に有料契約が必要と考えないでください。Standard は全 AWS account で無料かつ自動です。有料 tier は **Shield Advanced** です。
:::

:::exam-lens CLF-C02 Domain 2 (clf-2.4) の確認点
- 脅威とサービスを対応させます。DDoS は **Shield** (Standard は無料、Advanced は有料で SRT などを追加)、SQLi/XSS/rate limit は **WAF**、ログの脅威検出は **GuardDuty**、EC2/ECR/Lambda の CVE は **Inspector**、S3 機密データは **Macie**、根本原因グラフは **Detective**、一元表示は **Security Hub** です。
- **Trusted Advisor** は開いた port や root MFA 不足などの改善を提案します。第三者セキュリティ製品は **AWS Marketplace** で探せます。
:::

## 問いに必要な証拠からインシデントを切り分ける

火曜日の高トラフィックでは、可用性保護と Web request ルールを分けて考えます。AWS Shield Standard は自動 DDoS 保護です。AWS WAF は設定可能な Web ACL で HTTP/HTTPS request の特徴を照合し、allow、block、count、rate-based rule を適用できます。WAF rule はネットワーク層・トランスポート層の DDoS 緩和の代替ではありません。有料 Shield Advanced の機能や SRT を求められたら、Standard に含まれると思い込まず、現行契約と保護対象の適格性を確認します。証拠は保護対象リソース、現在のサービス範囲、dashboard または event record です。本番環境に意図的な flood を送って確かめてはいけません。

水曜日の漏えい credential alert は検知と対応の ticket です。Amazon GuardDuty はセキュリティ信号を分析して疑わしい活動の finding を出しますが、認証情報を利用したアプリを修正したり、どの従業員がキーを所有していたかを自動で証明したりはしません。finding ID、account、Region、影響を受けた principal/resource、初回検出時刻、severity を記録し、承認済み手順で principal を特定してアクセスを封じ込めます。credential を ticket に貼らず、不審な活動を再現しません。問いが既知のソフトウェア脆弱性なら、適切な scanner は Amazon Inspector です。

木曜日の古い library の報告も Inspector が対象です。Inspector は対応対象の EC2、ECR container image、Lambda function を検出し、脆弱性または意図しないネットワーク露出を報告します。対象 asset がスキャン範囲内か確認し、package と修正担当を特定して、承認済み patch 後に finding が解消したことを確認します。Inspector はログベースの脅威検出器ではありません。また finding がないことだけでは、すべての package、未対応 asset、アプリ依存関係が評価済みとは言えません。

S3 内の顧客識別情報に関する問いには Amazon Macie を使います。Macie は S3 の機密データを発見し、bucket のセキュリティ状態やアクセス状況の評価を支援します。finding を受けたデータ所有者は、対象 object、意図した利用、アクセス経路を確認します。機密データ分類は脆弱性スキャンや block rule と同じものではありません。演習に実顧客データをコピーせず、bucket 名、Region、発見時刻、担当者を含む架空 finding を使用します。

現在の AWS 文書では **AWS Security Hub** と **AWS Security Hub CSPM** に関連しつつ異なる役割があります。Security Hub は finding の優先順位付けと対応に向けた一元的な体験を提供し、Security Hub CSPM は標準やベストプラクティスに照らしてセキュリティ状況を評価します。GuardDuty と Inspector の finding は広い Security Hub 体験に連携できます。入門試験では一元的な finding 表示に従来の AWS Security Hub という用語が使われる場合がありますが、運用 ticket では実際に finding を生成した console service/feature を記載します。一元表示と、脅威検出・ソフトウェアスキャン・設定評価を行うサービスを混同しないでください。

短い triage 記録には、何が起きたか、最初の証拠を出すサービス、その証拠で言えること、言えないことを記します。DDoS の兆候なら対象リソースと可用性を記録し、Shield/WAF の証拠を確認します。IAM 異常なら GuardDuty finding と CloudTrail activity を保持します。CVE なら Inspector の asset と package 情報を調べます。S3 の機密データなら Macie finding をデータ所有者へ回します。Security Hub は記録の優先順位付けを助け、Trusted Advisor はアカウントへの推奨を行い、AWS Marketplace は partner 製品を提供しますが、どちらも一次 finding の調査の代わりにはなりません。

このレッスンは防御的なサービス選択と切り分けに限定します。alert には、承認済み証拠を保全し、インシデント手順に従い、封じ込めをサービス所有者に承認してもらいます。教材に攻撃 traffic、exploit code、credential の窃取手順、実 endpoint の調査方法を含めません。架空の finding、無害な log excerpt、変更前後の状態で、サービス選択と担当判断を学べます。
