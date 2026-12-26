---
id: aip-l-3.2b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-3.2
lang: ja
title: プライバシーの管理：Bedrock の PII フィルター、Amazon Comprehend、Amazon Macie、データ保持
summary: Bedrock の機密情報フィルター、Comprehend による PII の検出、Amazon Macie、Bedrock のデータ保持モードを使って、プロンプト、応答、S3 のリポジトリにまたがる機密データを保護する方法を解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-sensitive-filters.html
  title: Remove PII from conversations by using sensitive information filters
  checked: 2026-12-06
  expect:
  - sensitive information filters
  - Amazon CloudWatch log data protection
- url: https://docs.aws.amazon.com/comprehend/latest/dg/how-pii.html
  title: Detecting PII entities
  checked: 2026-12-06
  expect:
  - English or Spanish text documents
  - asynchronous batch job
- url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
  title: What is Amazon Macie?
  checked: 2026-12-06
  expect:
  - Automated sensitive data discovery
  - custom data identifiers
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/data-retention.html
  title: Data retention
  checked: 2026-12-17
  expect:
  - zero data retention
  - set your data retention mode to none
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
ある医療保険会社は、Amazon S3 のドキュメントリポジトリに支えられた、Amazon Bedrock 上の保険金請求アシスタントを運用しています。プライバシーのコンプライアンス監査の後、エンジニアリングチームは 4 つの緊急の対応項目を受け取りました。1 つ目は、Bedrock のガードレールが PII をマスクするように設定されていたにもかかわらず、監査人が、生のメールアドレスと社会保障番号が CloudWatch のモデル呼び出しログの中と、ツール呼び出しの引数の中に含まれていることを発見したことです。2 つ目は、S3 に保存された 50,000 件の過去の保険金請求の記録から、ナレッジベースの取り込みの前に PII を取り除く必要があることです。3 つ目は、セキュリティチームが、新しくアップロードされた暗号化されていない PII や、誤って公開されたバケットを検出するために、すべての S3 バケットを継続的に監視することを望んでいることです。4 つ目は、法務部門が、AWS アカウント全体でゼロデータ保持を強制し、それを Organizations のポリシーで強制することを求めていることです。さらに、人間によるレビューが必要な新しいモデルが、どのように動作するかを明確にすることも求めています。
:::

## 押さえておくべきこと

### Bedrock Guardrails の機密情報フィルター

Amazon Bedrock Guardrails は、**機密情報フィルター**を使って、入力プロンプトとモデルの応答に含まれる PII を検出し、扱います。これは 2 つの検出エンジンを組み合わせています。1 つは、文脈に依存する確率的な機械学習モデルで、組み込みのカテゴリを対象とします（一般的なもの（`NAME`、`EMAIL`、`PHONE`、`ADDRESS`）、金融のもの（`CREDIT_DEBIT_CARD_NUMBER`、`PIN`、`SWIFT_CODE`）、IT のもの（`IP_ADDRESS`、`AWS_ACCESS_KEY`、`AWS_SECRET_KEY`）、さらに米国、カナダ、英国の政府機関の識別子）。もう 1 つは、予約 ID や保険金請求の番号などの組織固有の形式のための、カスタムの正規表現（`regexesConfig`）です。検出は自然言語とコードの両方の領域で機能し、変数名、コメント、文字列リテラルの中にある PII も捕捉します。

PII のエンティティや正規表現のパターンごとに、`BLOCK`（プロンプトまたは応答全体を、ブロックされたメッセージで置き換える）、`ANONYMIZE`（検出されたスパンを、`{NAME}` や `{EMAIL}` などのエンティティの種類でマスクする）、または `NONE`（検出のみ）のアクションを設定します。また、`inputAction` と `inputEnabled`、`outputAction` と `outputEnabled` を、それぞれ別々に設定できます。ML による PII の検出は周囲の文脈に依存するため、短く孤立した単語や数字の列は、見逃されたり誤分類されたりすることがあります。完全な文を与えると精度が上がります。カスタムの正規表現フィルターは、正規表現の先読み（lookaround）のマッチをサポートしていません。

機密情報フィルターが**カバーしない**範囲を理解すると、監査の指摘事項を説明できます。

- **ツール利用のフィールド**: 関数呼び出しのワークロードでは、フィルターはテキストのコンテンツだけを評価します。`toolUse.input`（または `tool_use` のパラメータ）、モデルに返される `toolResult`、`toolSpec` のツール定義は評価しません。ツール呼び出しの引数に生成された PII は、ブロックもマスクもされません。
- **モデル呼び出しのログ**: モデル呼び出しのロギングが有効な場合、CloudWatch Logs や S3 に書き込まれる `input` フィールドには、ガードレールのマスクに関係なく、常に元の、変更されていないリクエストが記録されます。ログの中の機密データをマスクまたは保護するには、**Amazon CloudWatch のログデータ保護**を有効にします。
- **ガードレールのトレース出力**: API のトレースで返される `GuardrailPiiEntityFilter` 内の `match` フィールドには、元のマスクされていない PII の値が含まれます。これにより、アプリケーションのロジックは何がマッチしたかを検査できます。

### Amazon Comprehend による PII の検出と編集

ドキュメントがプロンプトやナレッジベースに入る前に、保存されたドキュメントを検査または浄化する必要がある場合、**Amazon Comprehend** は、英語またはスペイン語のテキストドキュメントから PII のエンティティを、次の 2 つのモードで検出します。

- **リアルタイムの分析（PII エンティティの `Locate`）**: コンソールや API を通じて、最大 100 KB の単一の UTF-8 ドキュメントを同期的に処理し、`Type`、`Score`（信頼度）、`BeginOffset`、`EndOffset` の文字位置を含む `Entities` のリストを返します。アプリケーションは、そのオフセットを使って、独自のマスキング、トークン化、または拒否のルールを適用できます。
- **非同期のバッチジョブ（PII エンティティの `Redact`）**: S3 にあるドキュメントのコレクションを非同期に処理し、検出された PII の文字をアスタリスク（`*`）で置き換えた、編集済みのコピーを出力します。

Amazon Comprehend は、汎用のエンティティの種類（`NAME`、`ADDRESS`、`CREDIT_DEBIT_NUMBER`、`DATE_TIME`、`AWS_ACCESS_KEY`、`PASSWORD`）と、国ごとの識別子（`SSN`、`BANK_ACCOUNT_NUMBER`、`BANK_ROUTING`、`CA_SOCIAL_INSURANCE_NUMBER`、`IN_AADHAAR`、`UK_NATIONAL_INSURANCE_NUMBER`）をカバーします。

### S3 の機密データの検出のための Amazon Macie

Comprehend は取り込みパイプラインの中で個々のドキュメントを変換しますが、**Amazon Macie** は、Amazon S3 の汎用バケットの全体にわたって、継続的なセキュリティの状態の監視と機密データの検出を提供します。有効にすると、Macie はバケットのインベントリを構築し、アクセス制御と暗号化の設定を監視します。バケットが公開アクセス可能になったり、暗号化されていなかったりすると、**ポリシーの検出結果**を生成します。

Macie は、2 つの補完的なオプションで機密のオブジェクトを発見します。

- **自動化された機密データの検出**: S3 のインベントリを継続的に評価し、サンプリング手法を使ってバケット全体の代表的なオブジェクトを検査します。広範な継続的な可視性を提供します。
- **機密データの検出ジョブ**: 深いコンプライアンスのスキャンのために、対象のスコープ、サンプリングの深さ、オブジェクトのプロパティのフィルターを指定した、オンデマンドまたは定期的なジョブです。

Macie は、組み込みの**マネージドデータ識別子**（PII、金融データ、認証情報の ML とパターンマッチング）を、**カスタムデータ識別子**（独自の ID のための、独自の正規表現と、任意の文字列および近接のルール）や、**許可リスト**（テストデータセットや公開されている企業の電話番号などの例外）と組み合わせます。検出結果には重大度の評価が含まれ、**Amazon EventBridge**（Lambda による修復や SNS のアラートをトリガーする）と **AWS Security Hub CSPM** に発行されます。複数のアカウントは、**AWS Organizations** を通じて一元的に管理できます。

### AWS のプライバシーとデータ検出の制御の比較

| 制御 | 動作する場所 | 実行されるアクション | 主な制限または死角 |
|---|---|---|---|
| Bedrock の機密情報フィルター | リアルタイムの FM のプロンプトと応答 | `BLOCK`、`ANONYMIZE`（`{TYPE}`）、または `NONE` | `toolUse.input`/`toolResult`/`toolSpec`、呼び出しログ、トレースの `match` をスキップする |
| Amazon Comprehend の PII | 英語とスペイン語のドキュメント（同期は 100 KB 以下、S3 はバッチ） | 文字のオフセットを返す（同期）、または `*` で編集されたテキストを返す（バッチ） | ドキュメントとテキストの分析サービス。S3 バケットの状態は監視しない |
| Amazon Macie | Amazon S3 の汎用バケット | EventBridge と Security Hub に、ポリシーと機密データの検出結果を生成する | S3 のオブジェクトを発見してアラートを出す。FM のプロンプトをインラインで編集することはしない |
| Bedrock のデータ保持モード | リージョンのアカウントまたはプロジェクトの推論ポリシー | AWS が入力と出力を保持するかどうかを制御する（`none`、`default`、`aws_review`） | `none` を設定すると、保持を必要とするモデルは利用できなくなる（`ValidationException`） |

### Bedrock のデータ保持モードとガバナンス

Amazon Bedrock は、`InvokeModel`、`Converse`、Messages、Chat Completions、Responses の各 API を通じて、推論のプロンプトと出力を保持するかどうかを、リージョン単位で明示的に制御できるようにしています。現在のどのモードでも、Amazon Bedrock は顧客のコンテンツをモデルプロバイダーと共有しません。保持は、最も制限的なものから最も許容的なものまでの、順序付けられた尺度によって管理されます。

`none < default < aws_review < provider_data_share`（また、未割り当ての既定の値として `inherit` があります）

- **`none`**: ゼロデータ保持（ZDR）です。AWS は、リクエストや応答のデータを永続的なストレージに書き込みません。Responses API では、`store` の既定値は `false` で、`store=true` は拒否されます。
- **`default`**: 各モデルの標準の保持の動作を適用します（AWS は、安全性と不正利用の防止のためにデータを保持することがあります。プロバイダーと共有されることはありません）。Responses API で `store=false` を渡すだけでは、ゼロデータ保持は**保証されない**点に注意してください。保持モード を `none` に設定する必要があります。
- **`aws_review`**: 入力と出力を AWS の境界内で最大 30 日間保持し、アクセスの条件として人間によるレビューを必要とするモデルについて、AWS が自動またはヒューマンレビューを行えるようにします（Anthropic の EFS/EDC や OpenAI の PSP などの、信頼されたアクセスプログラムがストレージやレビュー担当者を変更する場合を除きます）。コンテンツがプロバイダーに渡ることはなく、AWS の外に出ることもありません。
- **`provider_data_share`（レガシー）**: 後方互換性のために保持されています。現在はプロバイダーとの共有がサポートされていないため、`aws_review` と同じように動作します。

有効なモードは、リクエストごとに `(project -> account -> model default)` の順で、最初の `inherit` 以外の値として解決されます。各モデルは `allowed_modes` を宣言しています。有効なモードがモデルの要求より低い場合、そのモデルは `bedrock-mantle` で `unavailable` として表示され、`bedrock-runtime` では `ValidationException` を返します。プロジェクトレベルで `aws_review` を設定しても、`none` を許可するモデルがデータを保持するようになるわけではありません。現時点では、データ保持のためのコンソールの UI はないことに注意してください。API、CLI（`aws bedrock update-project`）、または SDK を通じて設定します。組織は、`bedrock:DataRetentionMode` と `bedrock-mantle:DataRetentionMode` の条件キーを使い、IAM または SCP によって保持を一元的に強制します。プロジェクトの設定がアカウントの設定を上書きするため、`PutAccountDataRetention`、`CreateProject`、`UpdateProject` を必ず対象に含めてください。

## 実際の仕組み

プロンプトと応答から PII を取り除きつつ、カスタムの保険金請求番号を捕捉するため、`sensitiveInformationPolicyConfig` を含む `CreateGuardrail` のペイロードを構成します。

```json
{
  "name": "claims-pii-guardrail",
  "description": "Masks standard PII and internal claim identifiers",
  "blockedInputMessaging": "Your input contains restricted personal information.",
  "blockedOutputsMessaging": "The response was blocked due to sensitive information policy.",
  "sensitiveInformationPolicyConfig": {
    "piiEntitiesConfig": [
      {
        "type": "EMAIL",
        "action": "ANONYMIZE",
        "inputAction": "ANONYMIZE",
        "inputEnabled": true,
        "outputAction": "ANONYMIZE",
        "outputEnabled": true
      },
      {
        "type": "US_SOCIAL_SECURITY_NUMBER",
        "action": "BLOCK",
        "inputAction": "BLOCK",
        "inputEnabled": true,
        "outputAction": "BLOCK",
        "outputEnabled": true
      }
    ],
    "regexesConfig": [
      {
        "name": "ClaimNumber",
        "pattern": "CLM-[0-9]{8}",
        "action": "ANONYMIZE",
        "description": "Eight digit internal claim identifier",
        "inputAction": "ANONYMIZE",
        "inputEnabled": true,
        "outputAction": "ANONYMIZE",
        "outputEnabled": true
      }
    ]
  }
}
```

次に、AWS CLI を使い、専用の Bedrock プロジェクト（`proj_abcdefghijklmnopqrst`）でゼロデータ保持を強制し、プロジェクトの構成を確認します。

```bash
aws bedrock update-project \
  --project-identifier proj_abcdefghijklmnopqrst \
  --data-retention mode=none \
  --region us-east-1

aws bedrock get-project \
  --project-identifier proj_abcdefghijklmnopqrst \
  --region us-east-1
```

このプロジェクトレベルの `none` の保持設定を、`none` 以外の `bedrock:DataRetentionMode` の値を拒否する SCP、呼び出しログのロググループに対する CloudWatch のログデータ保護、S3 のナレッジベースの取り込みの前の Comprehend のバッチによる編集、S3 バケットに対する Macie の自動検出と組み合わせると、監査で指摘されたプライバシーのギャップがすべて解消されます。

:::predict 証拠: 監査で、S3 ナレッジベースにコピーされたソースドキュメントに機密項目が含まれていることが判明しました。また、組織では保持される Bedrock データの設定に none を要求しています。何を是正すべきですか。
組織の保持期間制限を適用し、該当する各 Region で有効な設定を確認します。ドキュメントを S3 ナレッジベースに取り込む前に機密項目を redact し、処理後のソースデータと invocation logging の設定を確認します。保持期間 control では、ingestion ソースにすでに含まれる機密値は削除されません。
:::

```oca-lab
{
  "id": "privacy-ingestion",
  "type": "branch",
  "title": "ナレッジベースの入力を保護する",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "チームが S3 ナレッジベースへの取り込み前に、ドキュメント内の顧客アカウント number を見つけました。次に行うべきことは何ですか。",
      "choices": [
        {
          "label": "ドキュメントを変更せずに取り込み、Bedrock の保持期間設定に頼ります。",
          "verdict": "avoid",
          "outcome": "機密値がナレッジベースのソースに残ります。",
          "explain": "保持期間設定が制御するのは保持される推論データであり、既存のソースドキュメントではありません。"
        },
        {
          "label": "取り込み前に機密項目を redact し、処理後のソースドキュメントを確認します。",
          "verdict": "best",
          "outcome": "ナレッジベースにはレビュー済みの内容が取り込まれます。",
          "explain": "保持期間設定では、ソース corpus の機密値は削除されません。",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "redact 済み corpus の準備ができました。アプリケーションを有効にする前に、チームは何を確認すべきですか。",
      "choices": [
        {
          "label": "該当する各 Region で組織の保持期間制限が有効なことを確認し、logging アクセスをレビューします。",
          "verdict": "best",
          "outcome": "デプロイがデータ handling 要件を満たします。",
          "explain": "有効な設定と log アクセスの両方が監査に関係します。",
          "next": ""
        },
        {
          "label": "一つの Region で設定した後、制限が全体に適用されたと判断します。",
          "verdict": "avoid",
          "outcome": "Region によって保持期間設定が異なる場合があります。",
          "explain": "この lesson の control では、該当する Region ごとの確認が必要です。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **Bedrock の PII のマスキングが、CloudWatch の呼び出しログやツール呼び出しを保護すると想定すること**: 呼び出しログは変更されていない入力を記録し、トレースの `match` フィールドには元の PII が含まれ、ツールのフィールド（`toolUse.input`、`toolResult`、`toolSpec`）は機密情報フィルターによって評価されません。
- **ゼロデータ保持を実現するために、Responses API の `store=false` に頼ること**: 保持モード が明示的に `none` に設定されていない限り、一部のモデルは安全性のレビューのためにデータを保持し続けます。
- **データ保持の SCP から `CreateProject` と `UpdateProject` を除外すること**: プロジェクトのモードはアカウントのモードを上書きするため、`PutAccountDataRetention` だけを制限すると、プロジェクトを通じた回避経路が残ります。
- **`regexesConfig` で正規表現の先読み構文を使うこと**: ガードレールのカスタム正規表現フィルターは先読みのマッチをサポートしておらず、検証に失敗します。
- **Bedrock の PII 検出を、単一の単語を入力してテストすること**: ML の検出器は文脈に依存するため、周囲の文章がない単独の単語や数字だけでは、検出の精度が下がります。
:::

:::exam-lens 試験のポイント
- **Bedrock の機密情報フィルター**の正確な死角を知る。`toolUse.input`/`toolResult`/`toolSpec`、CloudWatch のモデル呼び出しログ（CloudWatch のログデータ保護を使う）、トレースの `match` フィールド。
- **Amazon Comprehend の PII**（英語とスペイン語のドキュメントを、オフセット付きで最大 100 KB まで同期的に検出する、または `*` による S3 の非同期バッチ編集）と、**Amazon Macie**（S3 バケットのセキュリティの状態、自動化されたサンプリングによる検出と対象を絞ったジョブ、近接ルールを持つカスタムデータ識別子、EventBridge と Security Hub の検出結果）を、いつ使うかを理解する。
- **Bedrock のデータ保持の優先順位**（`project -> account -> model default` の順で、最初の `inherit` 以外の値）と、モードの順序（`none < default < aws_review < provider_data_share`）を覚える。
- **`aws_review`** は、モデルがそれを必要とする場合にのみ、AWS のレビューのために AWS の内部で最大 30 日間データを保持し、モデルプロバイダーとはコンテンツを決して共有しないこと、そして `none` を設定すると、保持を必要とするモデルが `ValidationException` でブロックされることを理解する。
:::

## まとめ

- Bedrock の機密情報フィルターは、自然言語とコードの両方にわたって、組み込みの PII のエンティティとカスタムの正規表現のパターンをブロックまたはマスク（`{TYPE}`）しますが、ツールのペイロードと呼び出しログはスキップします。
- Amazon Comprehend は、リアルタイムで（最大 100 KB まで）PII のオフセットを特定し、英語またはスペイン語のドキュメントのコレクションを、バッチジョブで非同期に編集します。
- Amazon Macie は、S3 バケットを、アクセスと暗号化のリスクについてインベントリ化し、機密のオブジェクトを継続的に、またはスケジュールされた検出ジョブを通じて検出し、検出結果を EventBridge と Security Hub CSPM にルーティングします。
- Bedrock のデータ保持は、API、CLI、SDK を通じて、リージョンごと、アカウントまたはプロジェクトのレベルで構成されます（`none`、`default`、`aws_review`、`inherit`）。また、Organizations 全体で、`bedrock:DataRetentionMode` の IAM または SCP の条件によって強制されます。
