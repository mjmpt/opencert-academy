---
id: dva3-l-2.3
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.3
lang: ja
title: AWS AI サービスを使うアプリケーションフローを保護する
summary: モデルアクセス、入出力、エージェントの操作、監視ログ内の機密データを管理します。
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain2.html
  title: 'Content Domain 2: Security in the AWS DVA-C03 exam guide'
  checked: 2026-12-13
  expect:
  - Identify and mitigate security risks associated with using and integrating AI services into application development
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-prereq.html
  title: Prerequisites for running model inference (Amazon Bedrock)
  checked: 2026-12-13
  expect:
  - allow it to perform the model invocation API actions
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/vpc-interface-endpoints.html
  title: Use interface VPC endpoints with AWS PrivateLink (Amazon Bedrock)
  checked: 2026-12-13
  expect:
  - without the use of an internet gateway, NAT device, VPN connection, or Direct Connect connection
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-sensitive-filters.html
  title: Remove PII from conversations by using sensitive information filters (Amazon Bedrock)
  checked: 2026-12-13
  expect:
  - block or mask PII data
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-userconfirmation.html
  title: Get user confirmation before invoking action group functions (Amazon Bedrock)
  checked: 2026-12-13
  expect:
  - requesting confirmation from your application users before invoking the action group function
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-invocation-logging.html
  title: Monitor model invocation using CloudWatch Logs and Amazon S3 (Amazon Bedrock)
  checked: 2026-12-13
  expect:
  - Model invocation logging is disabled by default
  - model input data, and model output data
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/data-retention.html
  title: Data retention (Amazon Bedrock)
  checked: 2026-12-17
  expect:
  - retains your inputs and outputs within the AWS boundary for up to 30 days
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/resource-based-policies.html
  title: Resource-based policies for Amazon Bedrock AgentCore
  checked: 2026-12-13
  expect:
  - Runtime, Gateway and Memory
  - identity-based and resource-based policies
---

:::brief 生成 AI アシスタントが PII 漏えいや無承認ツール実行のリスクを抱える
地域の保険金請求チームが、文書を要約しフォローアップチケットを作成できるアシスタントを導入します。アプリケーションロールはすべてのモデルを呼び出せ、通信はパブリック経路を使い、デバッグログには請求内容が記録されています。悪意ある文書は、許可されていないチケットを作成するようアシスタントに指示しようとします。レビューでは、ID、ネットワーク、データ、操作、可観測性に別々の制御を設けます。
:::

## AWS AI サービス統合フローのセキュリティリスクを特定する

### AI サービスへのアクセス
アプリケーションは、実行用 IAM ロールなどのワークロード ID を使ってサービスを呼び出します。ロールを承認済みモデルの必要な推論操作とリソースに限定します。 選択したモデルリソースに対する Converse API 呼び出しには、Bedrock の `bedrock:InvokeModel` 権限が必要です。権限や guardrail を設定するデプロイ用ロールと分けます。アプリケーション自身が権限を広げたり、アカウント設定を管理したりできないようにします。

### プライバシーとデータ経路
AWS PrivateLink を使う VPC インターフェイスエンドポイントは、インターネットゲートウェイや NAT なしで対応する Bedrock API へプライベート接続できます。エンドポイントはユーザーを認証せず、IAM の代わりにもなりません。プロンプトを作る前に、その請求記録を閲覧する権限を確認し、タスクに必要なデータだけを送ります。使用するモデルとサービスのデータポリシーを個別に確認します。あるモデルの条件を全モデルに一般化しません。

Amazon Bedrock では、データ送信前に現在のデータ保持モードと選択したモデルの要件を確認します。保持設定はリージョン内のアカウントまたはプロジェクト単位で行えます。モデルによっては保持または AWS のレビューを許可するモードが必要です。AWS の説明では、Bedrock は現在モデルプロバイダーとコンテンツを共有しませんが、取り扱いと保持は選択モデルと設定モードによって異なります。入力と出力が学習に使われない、または保持されないと説明する前に、最新の規約と設定を確認します。外部 AI プロバイダーについては、契約と制御を別途確認します。

Bedrock Guardrails は機密情報、拒否トピック、望ましくない指示へのフィルターを適用できます。選択した PII パターンをブロックまたはマスキングできますが、請求データへのアクセス認可にはならず、すべての値を検出する保証もありません。アプリケーションは入力を検証し、取得するコンテキストを絞り、出力を表示または操作に使う前に確認します。文書、プロンプト、応答を信頼できないデータとして扱います。

### ツールとエージェント操作を制限する

テキスト応答だけのアシスタントは、システムの状態を変更する能力が限られます。業務 API に接続されたエージェントは、チケット作成、レコード変更、クレジット発行ができます。アプリケーションは呼び出し元を認証し、対象レコードと操作への権限を確認し、すべてのパラメーターを検証し、API で制限を適用します。これらの確認をモデルに任せないでください。

財務、法務、運用に影響する操作では、対応していれば明示的な確認を使います。Amazon Bedrock Agents は、選択したアクショングループ関数の実行前に確認ステップを返せます。操作案とパラメーターを表示し、ユーザーの確認後に続行します。関数側でも認可と入力検証が必要です。確認は意図しない呼び出しを減らしますが、権限を付与しません。

各セッション ID を認証済みユーザーに紐付け、別ユーザーのセッションを選択できないようにします。会話状態は機密データとして扱います。Amazon Bedrock AgentCore を使う設計では、リソースベースポリシーにより Runtime や Gateway を呼び出せるプリンシパルを制限できます。ツール API 側でも、データと操作に対するユーザー権限を確認します。

### 記録する内容を決める

Bedrock のモデル呼び出しログはデフォルトで無効です。有効にすると、リクエスト、応答、メタデータを CloudWatch Logs または Amazon S3 に記録できます。大きなペイロードは S3 オブジェクトに保存される場合があります。有効化する前に、データ種別、保存先のアカウントとリージョン、アクセスロール、暗号化、保持期間、削除方法を決めます。

通常のアプリケーションログには、リクエスト ID、モデル、状態、レイテンシ、エラー分類を使います。生のプロンプト、認証情報、個人情報、モデル出力は通常記録しません。限定的な調査でペイロード記録が必要なら、有効化前に閲覧者と保持期間を決めます。入力と出力が学習に使われない、または一定期間保持されると説明する前に、対象サービスとモデルの規約と設定を確認します。

```oca-lab
{
  "id": "dva3-l-2-3-ai-bedrock-policy",
  "type": "policy",
  "title": "Amazon Bedrock を呼ぶ AI アシスタントの最小権限ポリシー",
  "prompt": "assistant_role に承認済みモデルの InvokeModel だけ許可し、機密 PII バケットの読み取りは拒否してください。",
  "trademark": "AWS 公式ドキュメントに基づくブラウザーシミュレーションです。Amazon Web Services および AWS は Amazon.com, Inc. またはその関連会社の商標です。OpenCert Academy は AWS と提携していません。",
  "rules": [
    {
      "id": "allow-bedrock-invoke",
      "effect": "ALLOW",
      "subject": "assistant_role",
      "action": "bedrock:InvokeModel",
      "resource": "arn:aws:bedrock:us-east-1::foundation-model/approved-model",
      "enabled": true
    },
    {
      "id": "allow-confidential-export-legacy",
      "effect": "ALLOW",
      "subject": "assistant_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-confidential-pii/*",
      "enabled": true
    },
    {
      "id": "deny-confidential-pii",
      "effect": "DENY",
      "subject": "assistant_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-confidential-pii/*",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "assistant_role が承認済み Bedrock モデルを呼ぶ",
      "subject": "assistant_role",
      "action": "bedrock:InvokeModel",
      "resource": "arn:aws:bedrock:us-east-1::foundation-model/approved-model",
      "expect": "ALLOW",
      "explain": "承認済みモデルに対する InvokeModel のみ許可します。"
    },
    {
      "label": "assistant_role が機密 PII バケットの読み取りを試みる",
      "subject": "assistant_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-confidential-pii/*",
      "expect": "DENY",
      "explain": "deny-confidential-pii を有効にするか既存 Allow を無効化してください。"
    },
    {
      "label": "assistant_role が iam:AttachRolePolicy を試みる",
      "subject": "assistant_role",
      "action": "iam:AttachRolePolicy",
      "resource": "*",
      "expect": "DENY",
      "explain": "IAM 権限変更を許可するルールはありません。"
    }
  ]
}
```

## 最小権限、ガードレール、出力検証を徹底する

変更レビューでは、ロールを承認済みモデルと操作に限定し、対応するサービス用のプライベートエンドポイントを作成します。プロンプトにデータを入れる前に、サインインしたユーザーが請求を閲覧できるか確認します。guardrail は拒否トピックをブロックし、指定した識別子をマスキングします。

アシスタントはチケット案を作れますが、チケット API はユーザーの権限を再確認し、項目と制限を検証して、影響の大きい操作には確認を求めます。セッション ID はアプリケーションが生成して認証済みユーザーに紐付けます。別のユーザーの状態を取得する ID をクライアントに選ばせません。

通常の診断では、リクエスト ID、モデル、状態、レイテンシ、エラー分類を記録します。承認された必要がない限り、プロンプトと応答の呼び出しログは無効にします。短期間の調査で有効化する場合、アクセス、保存先、暗号化、保持期間、削除方法を記録します。プライバシー設定はモデルとサービスにより異なるため、学習への利用に関する説明は個別に確認します。


| 制御 | 実施できること | 代わりにならないもの |
|---|---|---|
| IAM ロール権限 | ワークロードが呼び出せる API とモデルを制限 | 個々の記録に対するユーザー認可 |
| VPC エンドポイント | 対応 API へのプライベート接続 | IAM、プロンプトフィルター、内容の安全性 |
| Guardrail | 指定したパターンやトピックをフィルター | 認可、完全な検証、確実な注入防止 |
| ユーザー確認 | 設定した操作を承認まで停止 | サーバー側の権限確認と入力検証 |
| ログ制御 | プロンプトと応答の保存先を制限 | アプリログの最小化とアクセス管理 |

:::predict AI アシスタントがワイルドカード IAM ロールで DB へ直接書き込んではいけないのはなぜですか。
プロンプトインジェクションで意図しない操作へ誘導され得るため、最小権限と決定論的な検証で影響範囲を抑える必要があります。
:::

:::warning 未検証の LLM 出力を特権操作にそのまま信用しない
- 実行ロールに全モデルへのフルアクセスを許可する。操作とリソースを限定します。
- プライベートエンドポイントがプロンプトをフィルターすると考える。制御を分けます。
- Guardrails を認可や完全な注入検出として扱う。アプリケーションでも検証します。
- ユーザーが請求を読めるかをモデルに決めさせる。データ取得前に認可します。
- API で検証せず、モデル生成のツール引数を受け入れる。
- アクセス、保持、保存先を確認せずに完全な内容のログを有効化する。
:::

:::exam-lens プロンプトインジェクション、データ漏えい、過剰な権限を緩和する
- アプリケーションから AI サービスやモデルへのアクセスを限定する。
- IAM と混同せずにプライバシー制御とプライベート経路を選ぶ。
- PII、PHI、拒否トピック、操作指示を含めて入出力をフィルターする。
- 各ツール操作を認可し、セッションを分離し、機密操作には人の承認を求める。
- 監視ログ内の機密内容を保護し、呼び出しログを有効化する影響を理解する。

重要なポイント:

- 各セッションを認証済み ID に紐付け、状態を機密データとして保護します。
- データ送信前に保持モードとモデルの条件を確認します。
- 実行ロールは承認済み操作とモデルだけを必要とします。
- PrivateLink はネットワーク経路を制御します。IAM とアプリケーション認可も必要です。
- データを最小化し、フィルターを適用しても、それだけに依存しません。
- ツールにはサーバー側の認可、検証、必要に応じた確認が必要です。
- 呼び出しログは機密データの別コピーを作る可能性があるため、保存先とライフサイクルを制御します。
:::
