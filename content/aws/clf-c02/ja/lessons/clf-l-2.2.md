---
id: clf-l-2.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.2]
lang: ja
title: "セキュリティ、ガバナンス、コンプライアンス: Artifact、暗号化、CloudTrail、Config"
summary: "AWS のコンプライアンスレポートの入手先、AWS KMS による転送中・保存時の暗号化、およびアクティビティ・構成・監査証跡を記録するサービスを解説します。"
sources:
  - url: https://docs.aws.amazon.com/artifact/latest/ug/what-is-aws-artifact.html
    title: "What is AWS Artifact? (AWS documentation)"
    checked: 2026-11-24
    expect: ["on-demand downloads of aws security and compliance documents"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/overview.html
    title: "AWS Key Management Service (AWS documentation)"
    checked: 2026-11-24
    expect: ["create and control the keys used to encrypt and sign your data"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
    title: "What Is AWS CloudTrail? (AWS documentation)"
    checked: 2026-11-24
    expect: ["auditing"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html
    title: "What Is AWS Config? (AWS documentation)"
    checked: 2026-11-24
    expect: ["configuration"]
  - url: https://docs.aws.amazon.com/audit-manager/latest/userguide/what-is.html
    title: "What is AWS Audit Manager? (AWS documentation)"
    checked: 2026-11-24
    expect: ["evidence"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/view-cloudtrail-events.html
    title: "Working with CloudTrail event history"
    checked: 2026-12-24
    expect: ["past 90 days", "management events", "data events"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/config-concepts.html
    title: "AWS Config terminology and concepts"
    checked: 2026-12-24
    expect: ["configuration history", "AWS Config rule", "COMPLIANT"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/data-protection.html
    title: "Data protection in AWS KMS"
    checked: 2026-12-24
    expect: ["Encryption at rest", "Encryption in transit"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudtrail/lookup-events.html
    title: "lookup-events (AWS CLI command reference)"
    checked: 2026-12-24
    expect: ["within the last 90 days", "--lookup-attributes", "--region"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/configservice/get-resource-config-history.html
    title: "get-resource-config-history (AWS CLI command reference)"
    checked: 2026-12-24
    expect: ["--resource-type", "--resource-id", "configurationItems"]
---

:::brief 年次 PCI DSS 評価チェックリスト

ある決済会社が年次の PCI DSS 評価に向けて準備を進めています。評価者から 3 つの項目が提示されました。第 1 に、自社が利用しているインフラストラクチャについて AWS 自体が PCI DSS に準拠している証明。第 2 に、保存されているカードデータが暗号化されており、自社が鍵を管理している証明。第 3 に、先月 14 日に決済 API の前面にあるセキュリティグループを誰が変更したのか、そして変更前後の状態がどうだったのかを示す記録です。コンプライアンスマネージャーはクラウドチームへ一覧を転送し、「それぞれの回答にどの AWS サービスを使うのか教えてほしい。来年は半日で対応できるよう仕組みも整えておきたい」と依頼しました。

:::

## コンプライアンス、暗号化、監査サービスを問いに対応付ける

### コンプライアンス文書: AWS Artifact

**AWS Artifact** では、ISO 認証、PCI DSS 準拠証明書、SOC レポートといった AWS のセキュリティおよびコンプライアンス文書をオンデマンドでダウンロードできます。これらは AWS が運用するコントロールについて独立した監査人が作成したレポートです。また Artifact は、医療データ向けのビジネスアソシエイト契約など、アカウントや組織における AWS との契約を確認・同意する場所でもあります。コンソールから無料で利用できます。

Artifact が証明するのは **AWS の責任範囲** です。顧客自身の構成が準拠している証明にはなりません。顧客側は自前の証跡を示す必要があり、ここにも責任共有モデルが当てはまります。

### コンプライアンスプログラムはサービスごとに異なる

AWS は数多くのコンプライアンスプログラムに参加しており、プログラムごとに対象サービスの一覧が定められています。規制対象データをサービスに保存する前に、そのサービスが該当プログラムの対象に含まれているか確認する必要があります。一般的なデータには問題ないサービスでも、使用中のリージョンで特定フレームワークの対象外である場合があります。

## 転送中と保存時の暗号化、および AWS KMS の鍵種別

- **転送中（In transit）**: クライアントと AWS エンドポイント間の通信には TLS が使われます。アプリケーションとデータベースの間など、自社コンポーネント間の通信でも TLS を使用します。
- **保存時（At rest）**: ほとんどの AWS ストレージおよびデータベースサービスはディスク上のデータを暗号化でき、現在では多くがデフォルトで暗号化を行います。たとえば Amazon S3 は新しいオブジェクトをデフォルトで暗号化します。

### AWS Key Management Service（AWS KMS）

**AWS KMS** を使うと、データの暗号化や署名に使う鍵を作成・管理できます。鍵はハードウェアセキュリティモジュール（HSM）で保護され、平文のまま KMS の外に出ることはありません。Amazon S3、Amazon EBS、Amazon RDS などのサービスは、データキーを保護するために KMS を呼び出します。

| 鍵の種類 | 管理者 | 主な用途 |
|---|---|---|
| **AWS 所有キー** | AWS（複数アカウント間で共有） | 鍵を閲覧・管理する必要がないデフォルト暗号化 |
| **AWS マネージドキー** | AWS（顧客アカウント内にサービスごとに作成） | アカウント内で確認・監査できる鍵による暗号化 |
| **カスタマーマネージドキー** | 顧客 | 独自のキーポリシー、ローテーション設定、鍵の無効化制御 |

誰が鍵を使用・管理できるかは**キーポリシー**で決まります。評価者に対しては、カスタマーマネージドキーを使うことでカードデータ用鍵のアクセスを自社が制御していることを示せ、鍵の使用履歴はすべて CloudTrail に記録されます。

### アクティビティ、構成、証跡を記録するサービス

複数のサービスが異なる監査上の問いに答えます。セットで覚えておきましょう。

| サービス | 答える問い | 例 |
|---|---|---|
| **AWS CloudTrail** | 誰が、いつ、どこから、何をしたか | 22:41 にユーザー dana が実行した `AuthorizeSecurityGroupIngress` 呼び出し |
| **AWS Config** | このリソースの構成はどう変化し、ルールに準拠しているか | セキュリティグループの変更前後の状態、ポート 22 の全公開を検知するルール |
| **Amazon CloudWatch** | パフォーマンスはどうか、アラートを出すべきか | 決済 API のメトリクス、ログ、アラーム |
| **AWS Audit Manager** | 証跡をどのように収集しフレームワークへ対応付けるか | PCI DSS コントロール向けの証跡を継続的に収集 |
| **AWS Security Hub** | セキュリティ検出結果と基準への適合状況はどこで見るか | 複数アカウントにわたる検出結果の一元表示 |

### CloudTrail の詳細

CloudTrail はアカウント内の API アクティビティ（コンソール操作、CLI や SDK の呼び出し、顧客に代わって AWS サービスが行う呼び出し）を記録します。コンソールの**イベント履歴**では、直近 90 日間の管理イベントを追加料金なしで確認できます。より長期に保持したい場合は、ログファイルを S3 バケットへ配信する**証跡（トレイル）**を作成するか、CloudTrail Lake でイベントをクエリします。

### AWS Config の詳細

AWS Config は対象リソースの構成を記録し、変更履歴を保持します。**Config ルール**は「すべての EBS ボリュームが暗号化されている」「どこからでも SSH を許可するセキュリティグループがない」といった望ましい設定に対してリソースを評価し、準拠または非準拠として記録します。**適合パック（Conformance packs）**は特定フレームワーク向けにルールをまとめたものです。

### 大規模環境でのガバナンス

より大きな組織では、すべてのメンバーアカウントで特定の操作を禁止するサービスコントロールポリシー（SCP）を備えた **AWS Organizations** や、ガードレール付きのマルチアカウント環境を構築する **AWS Control Tower** も活用します。これらはアクセス管理や請求のレッスンでも登場します。

## 監査調査で API 変更を照会する

クラウドチームは評価者の項目に 1 つずつ回答し、翌年以降の作業を自動化しました。

```text
項目 1: AWS の PCI DSS 証跡
  コンソール: AWS Artifact > Reports > "PCI" で検索
  最新の準拠証明書をダウンロードし、監査フォルダへ保存

項目 2: 保存カードデータの暗号化
  S3 バケット card-vault: デフォルト暗号化 SSE-KMS、カスタマーマネージドキー
  RDS データベース payments: 同じ鍵ファミリーでストレージ暗号化
  キーポリシー: payments-app ロールのみ復号を許可
  証跡: キーポリシー JSON、Config ルール結果、CloudTrail の Decrypt イベント

項目 3: 14 日のセキュリティグループ変更
  CloudTrail: AuthorizeSecurityGroupIngress イベント（ユーザー、送信元 IP、時刻）
  Config: sg-0a1b2c3d の構成タイムライン（変更前と変更後）
```

### CloudTrail で変更を検索する

エンジニアは CLI からイベント名で検索します。

```text
aws cloudtrail lookup-events --lookup-attributes AttributeKey=EventName,AttributeValue=AuthorizeSecurityGroupIngress --max-results 20
```

結果には、実行ユーザー、時刻、送信元 IP、さらに追加されたポートや CIDR 範囲を含むリクエストパラメーターが表示されます。

### 来年の監査を楽にする仕組み

1. **組織の証跡（organization trail）**を作成し、全アカウントの CloudTrail ログを長期保持設定の保護された 1 つの S3 バケットへ集約する。
2. 利用中のすべてのアカウントとリージョンで **AWS Config** を有効にし、決済環境向けの適合パックを適用する。
3. PCI DSS フレームワークを使った **AWS Audit Manager** の評価を設定し、証跡を継続的に収集する。
4. 準拠証明書は毎年更新されるため、Artifact からのダウンロード手順を監査ランブックに残しておく。

:::predict 確認する前に考えましょう。監査人は過去 6 か月の EC2 Security Group 構成履歴と、EBS 暗号化ルールへの準拠評価を求めています。どの AWS サービスで両方を確認しますか。
**AWS Config** です。ただし対象リージョンと期間に対して Config recorder がリソース種別を記録している必要があります。構成履歴は記録済み状態を示し、設定済みルールは EBS 暗号化を評価します。API を呼んだ主体を特定するには CloudTrail を確認します。
:::

:::warning コンプライアンスと監査の試験上の誤解

- **「変更前後の構成がどうだったか」を調べるのに CloudTrail を使うこと。** CloudTrail は API 呼び出しを記録します。変更後の構成と準拠状態を記録するのは AWS Config です。
- **Artifact が自社の準拠を証明すると思い込むこと。** Artifact がカバーするのは AWS 側のコントロールのみです。自社のコントロールには自前の証跡が必要です。
- **90 日間のイベント履歴だけに頼ること。** 監査では 1 年以上の保持が求められることが多いため、S3 への証跡を作成します。
- **すべてのサービスがすべてのプログラムの対象だと決めつけること。** フレームワークごとの対象サービス一覧を確認する必要があります。
- **CloudWatch を監査ログとして扱うこと。** CloudWatch はメトリクス、ログ、アラーム向けであり、API 操作の監査記録は CloudTrail です。

:::
:::exam-lens CLF-C02 Domain 2 (clf-2.2) の確認点

- AWS Artifact が AWS のコンプライアンスレポートと契約をオンデマンドで提供することを知っておく。
- CloudTrail（誰が何をしたか）、AWS Config（リソース状態とルール）、CloudWatch（パフォーマンスとアラーム）を区別する。
- 転送中および保存時の暗号化と、鍵管理における AWS KMS の役割を説明できるようにする。
- フレームワークに対応付けた継続的な証跡収集サービスとして AWS Audit Manager を識別する。
- コンプライアンス要件はサービスおよびプログラムごとに異なることを理解する。
:::


- AWS Artifact では、AWS の監査レポートの無料ダウンロードや契約への同意ができます。
- AWS KMS は暗号化キーを作成・管理し、キーポリシーによって使用権限を制御します。
- CloudTrail は API アクティビティを記録します。イベント履歴は 90 日間ですが、証跡を作成すれば長期保存できます。
- AWS Config は構成履歴を記録し、ルールに対する準拠状況を評価します。
- AWS Audit Manager はフレームワーク向けの証跡を収集し、AWS Security Hub は検出結果を一元表示します。


## 監査証拠と構成評価を分ける

監査人は Security Group `sg-0a1b` について、変更 API を呼び出した主体と、変更前後の構成という別々の証拠を求めます。CloudTrail は API 操作の記録です。管理イベントには時刻、呼び出し元、送信元アドレス、API 操作、リクエスト詳細が含まれる場合があります。AWS Config はリソース構成の履歴とルール評価を記録します。両方を同じリージョンと時間帯で照合してください。

CloudTrail Event History は 1 リージョンの過去 90 日分の管理イベントを表示します。S3 のすべてのオブジェクト読み取りなどのデータイベントを表示する機能ではありません。6 か月前の調査では、Event History だけで完結できません。必要な保持期間とイベント種別を事前に記録する trail または event data store が必要です。記録設定前の期間にイベントは遡って収集されません。CloudTrail は API リクエストを示しますが、変更後の状態が継続して準拠していたことまでは証明しません。

AWS Config では対象リソース種別とリージョンの recorder が有効である必要があります。Security Group が記録されていなければ完全な履歴が存在しない可能性があります。現在の Config ルール状態と過去の構成項目も異なる証拠です。ルール結果は定義済みのチェックに対する評価であり、フレームワーク全体の準拠を証明するものではありません。ルール名、リソース ID、捕捉時刻、結果を保存します。

承認済み監査アカウントから必要な範囲だけを読み取ります。AccessDenied が返った場合は、エラーを保存してアカウント所有者に適切に制限された読み取りロールを依頼します。監査記録の読み取りだけを目的に広い書き込み権限を要求しないでください。

暗号化はガバナンス記録とは別のコントロールです。TLS はクライアントとサービス間の転送中データを保護し、KMS キーは連携サービスの保存時暗号化を支援します。KMS キーを作成しても全 S3 バケット、EBS ボリューム、RDS データベースへ自動適用されるわけではありません。実際のリソース設定、キーポリシー、利用に必要なサービス権限を確認します。カスタマーマネージドキーの無効化や削除は、その鍵で保護されたデータを利用不能にすることがあるため、ライフサイクル管理も顧客の責任です。

AWS Artifact は AWS のコンプライアンスレポートや契約を提供しますが、顧客アプリケーションやアカウント構成の準拠証明ではありません。レポート名、対象期間、対象サービス、契約の状態を証拠資料に記録し、顧客側 Security Group や暗号化の証拠とは分けます。

監査パケットには要求、アカウントとリージョン、CloudTrail イベントまたはアーカイブ検索結果、Config のリソース履歴とルール評価、EBS 暗号化所見を含めます。保持範囲に該当日がなければ、現在の構成から呼び出し元を推測せず、履歴の欠落として記録します。

### チケットに必要な範囲だけを読み取る

次のコマンドは最近の CloudTrail 管理イベントと 1 つの Security Group の Config 履歴を取得します。AWS リソースは変更しません。例の日付は架空です。6 か月前の調査では、適切な保持期間とイベント種別で事前に設定した trail または event data store を使います。

```bash
aws cloudtrail lookup-events \
  --lookup-attributes AttributeKey=EventName,AttributeValue=AuthorizeSecurityGroupIngress \
  --start-time 2026-11-14T00:00:00Z --end-time 2026-11-14T23:59:59Z \
  --region eu-west-1 --max-items 20 \
  --query 'Events[].{Time:EventTime,User:Username,Event:EventName,Resources:Resources}' \
  --output table

aws configservice get-resource-config-history \
  --resource-type AWS::EC2::SecurityGroup --resource-id sg-0123456789abcdef0 \
  --region eu-west-1 --max-items 20 \
  --query 'configurationItems[].{CapturedAt:configurationItemCaptureTime,Status:configurationItemStatus}' \
  --output table
```

CloudTrail の結果が空なら、何も起きなかったと結論する前にリージョン、イベント名、時間範囲、90 日の制限を確認します。Config がリソース未記録を返した場合は、履歴がクリーンだとは言えません。顧客固有のアカウント ID は保護された監査保管先に保存し、教材ページに公開しません。
