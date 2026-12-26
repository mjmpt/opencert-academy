---
id: gail-l-4.2
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-4.2
lang: ja
title: SAIF、IAM、Security Command Center、Model Armor、Agent Identity による AI ワークロードの保護
summary: Google の Secure AI Framework と Google Cloud のツールが、機械学習のライフサイクル全体にわたって、モデル、データ、自律型エージェントをどのように保護するかを解説します。
origin: ai-draft
sources:
- url: https://safety.google/safety/saif/
  title: Google's Secure AI Framework (SAIF)
  checked: 2026-12-06
  expect:
  - Secure AI Framework
  - Six core elements of SAIF
- url: https://docs.cloud.google.com/iam/docs/overview
  title: IAM overview
  checked: 2026-12-06
  expect:
  - fine-grained authorization
  - Principal Access Boundary
- url: https://docs.cloud.google.com/security-command-center/docs/security-command-center-overview
  title: Security Command Center overview
  checked: 2026-12-06
  expect:
  - Vulnerability detection
  - Threat detection and mitigation
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/govern/configure-model-armor
  title: Configure Model Armor on a gateway
  checked: 2026-12-06
  expect:
  - Agent Gateway
  - prompt injection
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/govern/agent-identity-overview
  title: Agent Identity overview
  checked: 2026-12-06
  expect:
  - SPIFFE standard
  - audit logs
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
ある金融サービス会社は、Gemini Enterprise Agent Platform 上に構築された社内の調達エージェントを公開する準備を進めています。公開前のセキュリティゲートで、CISO のチームは、3 つの弱点を見つけたため設計を却下しました。エージェントが複数のワークロードで 1 つの長期間有効なサービスアカウントを共有していること、スクリーニングされていないユーザーのプロンプトや外部ツールの応答をモデルにそのまま渡していること、そして一元化された脅威監視がないことです。経営陣は AI アーキテクトに対して、Google の Secure AI Framework と Google Cloud のネイティブな制御を使い、機械学習のライフサイクル全体にわたってセキュリティ態勢を作り直すよう求めています。
:::

## 押さえておくべきこと

### 機械学習のライフサイクル全体でのセキュリティと Google の Secure AI Framework（SAIF）

AI システムは、学習データの取り込みやモデルのチューニングから、実行時のプロンプトやツール呼び出し、デプロイ後の監視に至るまで、機械学習のライフサイクルのあらゆる段階でリスクを生みます。Google は、組織が既定で安全な AI システムを構築し、デプロイできるよう支援する概念的なフレームワークとして、Secure AI Framework（SAIF）を発表しました。SAIF は、Responsible AI のセキュリティとプライバシーの側面と直接対応しています。

SAIF は、AI の防御を 6 つの中核要素を中心に整理しています（これらを厳密な時系列順に適用する必要はありません）。

1. **強固なセキュリティの基盤を AI のエコシステムにまで広げる。** 実証済みのアクセス、インフラ、サプライチェーンの保護を、AI のコンポーネントにも適用します。
2. **検知と対応を拡張する。** AI モデルとエージェントを、組織の脅威監視の対象に含めます。
3. **防御を自動化する。** 自動化されたスクリーニングとポリシーの適用によって、急速に変化する脅威に対応し続けます。
4. **プラットフォームレベルの制御を統一する。** アプリごとの場当たり的な修正ではなく、チームやクラウドプラットフォームをまたいで一貫したセキュリティを適用します。
5. **制御を適応させる。** モデルや脅威が変化するのに合わせて、より速いフィードバックのループを使って緩和策を更新します。
6. **周囲のビジネスプロセスの文脈で AI システムのリスクを捉える。** 実際のビジネスワークフローとデータの機微性に基づいてリスクを評価します。

実務者は、SAIF を 4 つのステップで実装します。ビジネス上の用途と学習データを理解すること、セキュリティ、プライバシー、リスク、コンプライアンスを含む部門横断のチームを編成すること、全員に AI モデルのライフサイクルと限界について共通理解を持たせること、そして 6 つの中核要素を適用することです。チームは、SAIF.Google のリソースハブとそのリスク自己評価レポートも利用できます。

### IAM によるアクセス制御と暗号化された Agent Identity

最小権限のアクセスは、Identity and Access Management（IAM）から始まります。IAM は、プリンシパル（人間のユーザーまたはワークロード）をリソースのロールに結び付けることで、Google Cloud 全体にわたってきめ細かな承認を管理します。組織、フォルダ、プロジェクトに付与された許可ポリシーは、リソース階層を通じて下位に継承されます。IAM は、許可ポリシーのほかに、拒否ポリシー、プリンシパルがアクセスできるリソースを厳密に制限する Principal Access Boundary（PAB）ポリシー、属性ベースのルールのための IAM Conditions、そして一時的で監査可能な特権アクセスのための Privileged Access Manager（PAM）もサポートしています。本番環境では、基本ロールを避け、事前定義済みのロールまたはカスタムロールを使うべきです。

自律型エージェントには、従来のサービスアカウントよりも強い分離が必要です。共有のサービスアカウントは、なりすましが可能で、長期間有効な鍵を使えてしまいます。**Agent Identity**（Agent Runtime、Gemini Enterprise、Cloud Run、Google Kubernetes Engine でサポート）は、SPIFFE 標準に基づく一意で暗号的に証明された ID を各エージェントに与えます。また、24 時間有効な X.509 証明書が自動的にプロビジョニングされます。

- **再利用できない認証情報。** エージェントは、Google Cloud の API との間で相互 TLS（mTLS）を使用し、既定の Context-Aware Access ポリシーの下で、Agent Gateway を通じて Demonstrating Proof of Possession（DPoP）を使います。これにより、トークンの窃取と再利用を防ぎます。
- **3 つの ID による委任。** Agent Identity は、操作を開始したユーザーの ID、エージェント自身の SPIFFE ID、そして委任された ID（Agent Identity auth manager が仲介する、範囲を限定した 3 本足の OAuth を使用）を分離します。監査ログには、エージェントと委任元のユーザーの両方が記録されます。
- **ライフサイクルの規律。** エージェントを削除しても、IAM のバインディングは自動的には削除されません。また、エージェントを置き換えると新しいリソース ID とプリンシパルが作られるため、チームは古いバインディングを削除し、置き換えの際にロールを付与し直す必要があります。

### Model Armor と Agent Gateway による実行時のスクリーニング

すべてのエージェントの中に独自の安全チェックをコーディングするのではなく、チームは **Agent Gateway** に **Model Armor** を設定して、管理対象のすべてのトラフィックに統一されたガードレールを適用します。

- **クライアントからエージェントへの（インバウンド）保護。** 受信したユーザーのプロンプトと、送信されるエージェントの応答（サポートされる ADK の `reasoningEngines.streamQuery` フローの場合）を傍受し、`ALLOW` または `BLOCK` の判定を出します。これにより、プロンプトインジェクション、ジェイルブレイクの試み、有害なコンテンツが、モデルや利用者に届く前に止められます。
- **エージェントから任意の宛先への（アウトバウンド）保護。** エージェントと、外部の LLM、サードパーティのエージェント（A2A v1 のペイロード）、Model Context Protocol（MCP）サーバー（`tools/call`、`prompts/get`、MCP ツールの実行エラー）との間の通信をスクリーニングします。これにより、機微なデータが外部に出るのを防ぎ、悪意のあるツールのエラーがプロンプトに混入するのを防ぎます。
- **機微なデータの削除。** `INSPECT_AND_BLOCK` の下で Model Armor のテンプレートと Sensitive Data Protection の de-identify テンプレートを組み合わせると、redaction 変換により、電話番号や国民 ID などの検出値を削除できます。検出値を代替文字列に置換する変換は別の処理です。複数の検出器に違反するペイロードはブロックされます。

### Security Command Center による継続的な態勢と脅威の監視

**Security Command Center** は、Standard、Premium、Enterprise の各サービス階層にまたがる、中央集約型のクラウドのリスク管理ソリューションです（注: Google Cloud のドキュメントでは、Enterprise 階層は 2027 年 5 月 21 日に終了し、組織は自動的に Premium に移行されると案内されています）。主要な機能は 5 つあります。脆弱性の検出（設定ミス、漏えいした認証情報、NIST、HIPAA、PCI-DSS、CIS などのコンプライアンスのベンチマーク）、脅威の検知と緩和、態勢の drift や過剰な権限を持つアカウントを捉えるための態勢とポリシー、コンプライアンスとデータセキュリティのフレームワーク、そして検出結果の BigQuery と Pub/Sub へのエクスポートです。組織レベルのアクティベーションは、Google Cloud Armor、Sensitive Data Protection、そして **Agent Anomaly Detection**（プレビュー）と統合されます。Agent Anomaly Detection は、Agent Runtime にデプロイされた AI エージェントに特化した、監視と監査の層です。

| 制御またはフレームワーク | ライフサイクルの焦点 | 主な保護 | 主な責任者 |
|---|---|---|---|
| Secure AI Framework（SAIF） | 設計から運用まで | 6 つの中核要素とリスクの自己評価 | CISO と AI ガバナンスのリーダー |
| IAM | プロビジョニングと実行時のアクセス | ロールのバインディング、拒否、PAB、Conditions、PAM | クラウドプラットフォームと IAM の管理者 |
| Agent Identity | エージェントの実行とツール呼び出し | エージェントごとの SPIFFE ID、24 時間の X.509、mTLS/DPoP | プラットフォームのセキュリティとエージェント開発者 |
| Agent Gateway 上の Model Armor | インバウンドとアウトバウンドのトラフィック | プロンプトインジェクション、ジェイルブレイク、検出された PII の削除 | AI セキュリティエンジニア |
| Security Command Center | 継続的なクラウド監視 | 態勢の drift、脅威、Agent Anomaly Detection | SecOps とクラウドセキュリティのチーム |

## 実際の仕組み

調達チームは、従業員の購買リクエストのすべての経路にわたって、再構築したセキュリティアーキテクチャを文書化します。

```text
調達エージェントのセキュリティフロー

[Employee] -> (OAuth/OIDC User Identity)
   |
   v  Client-to-Agent（Agent Gateway経由のIngress）
[Model Armor Template: ingress-strict]
   -> プロンプトインジェクション、制限の回避、Sensitive Data Protectionによる秘匿処理を検査
   -> Verdict: ALLOW -> Agent Runtimeへ転送
   |
   v  Runtime Execution（Agent Identity: spiffe://.../reasoningEngines/procure-v2）
[IAM + Principal Access Boundary]
   -> エージェントのアクセス先を承認済みCloud Storage バケットと購入用APIに限定
   -> 利用者に委任されたERP承認にはAgent Identity auth manager経由の3-legged OAuth
   -> 監査ログに利用者の IDとエージェント SPIFFE IDの両方を記録
   |
   v  Agent-to-Anywhere（Agent Gateway経由のEgress）
[Model Armor Template: egress-mcp-guard]
   -> MCP tools/call 要求とツール実行エラーを検査し不正な指示や情報漏えいを検出
   |
   v  継続的な監督
[Security Command Center]
   -> 設定逸脱、過剰権限のバインディング、Agent Anomaly Detectionを監視
```

:::predict 購買アシスタントに必要なのは承認済み価格の読み取りだけです。サービスの ID には仕入先情報の変更権限もあります。編集しないよう指示すればアクセス審査に合格できますか。
ID から不要な書き込み権限を外します。管理された環境で価格の読み取りが成功し、変更は拒否されることを確認します。承認済みロールと対応付けて結果を記録します。
:::

:::warning よくある落とし穴
- **複数の AI エージェントで 1 つのサービスアカウントを共有すること。** 共有のサービスアカウントは、過剰な権限を招き、どのエージェントが操作を行ったのかを見えなくします。Agent Identity を使い、エージェントごとの SPIFFE ID を利用してください。
- **エージェントを置き換える際に、IAM の後片付けを忘れること。** エージェントを削除して再デプロイすると、新しいリソース ID とプリンシパルが生成されます。その結果、古いポリシーには非アクティブなバインディングが残り、更新されるまで置き換えたエージェントのアクセスが壊れます。
- **個々のエージェントの中にフィルタリングのロジックをハードコードすること。** Agent Gateway で Model Armor を適用すると、コードを重複させずに、インバウンドとアウトバウンドのトラフィック全体でポリシーを統一できます。
- **検出された機微データの削除が必要なときに `INSPECT_ONLY` に頼ること。** de-identify テンプレートと `INSPECT_AND_BLOCK` を使うと、ライブトラフィック内の検出値を削除できます。値を代替文字列に置換する変換は別の処理です。`INSPECT_ONLY` はログの機微なデータを削除するだけで、ライブのペイロードは変更しません。
- **AI のセキュリティを一度きりのリリース前レビューとして扱うこと。** SAIF と Security Command Center は、態勢の drift、エージェントの異常、新しい攻撃手法を継続的に監視することを重視しています。
:::

:::exam-lens 試験のポイント
- Google の Secure AI Framework（SAIF）の目的と 6 つの中核要素、そしてそれが Responsible AI とどのように結び付くのかを理解する。
- IAM の構成要素（プリンシパル、ロール、リソース階層の継承、拒否、PAB、PAM）を区別し、Agent Identity が共有のサービスアカウントより優れている理由（SPIFFE、24 時間の X.509 証明書、mTLS/DPoP、3 つの ID による委任、auth manager）を理解する。
- Agent Gateway 上の Model Armor が、クライアントからエージェントへのインバウンドと、エージェントから任意の宛先へのアウトバウンドのトラフィックを、プロンプトインジェクション、ジェイルブレイク、機微なデータの漏えいからどのように保護するかを理解する。
- Security Command Center の役割を特定する。具体的には、脆弱性の検出、脅威の緩和、態勢の drift の監視、コンプライアンスのベンチマーク、Agent Anomaly Detection である。
:::

## まとめ

- 生成 AI を保護するには、機械学習のライフサイクル全体にわたる制御が必要です。その概念的な指針は、Google の 6 つの要素からなる Secure AI Framework（SAIF）です。
- IAM は、許可、拒否、PAB、PAM のポリシーを使い、リソース階層全体で最小権限の細かな承認を適用します。
- Agent Identity は、共有のサービスアカウントを、エージェントごとの SPIFFE ID、短命の X.509 証明書、mTLS/DPoP による紐付け、利用者による委任の監査ログに置き換えます。
- Agent Gateway 上の Model Armor は、プロンプトインジェクション、ジェイルブレイク、有害なコンテンツ、機微なデータの露出を、インバウンドとアウトバウンドのトラフィックで検査します。
- Security Command Center は、クラウド環境全体にわたって、継続的な脆弱性、態勢、コンプライアンス、エージェントの異常の監視を提供します。
