---
id: pcse-l-3.3
exam: gcp-pcse
lang: ja
title: "AIワークロードの保護"
summary: "GoogleのSecure AI Framework（SAIF）を適用し、IaaSおよびPaaSモデルトレーニングパイプラインを保護し、Model Armorでプロンプトと応答をスクリーニングし、Gemini Enterprise Agent Platformのセキュリティ制御を構成します。"
---

## シナリオ

ある大手ヘルスケアグループが、患者記録で学習させたカスタムの臨床要約ファインチューニングモデルと、社内ナレッジストアをクエリしてバックエンドツールをトリガーする**Gemini Enterprise Agent Platform**上に構築された社内カスタマーサポートエージェントという2つのAIイニシアチブを立ち上げようとしています。ローンチ前に、レッドチームが3つの脅威を特定しました。患者記録に含まれる生のPIIがトレーニング中に記憶されたりプロンプトで漏えいしたりする可能性があること、攻撃者がアップロードされたサポートチケット内に**間接プロンプトインジェクション**の指示を埋め込み、ツール呼び出しを通じてAIエージェントに社内レコードを持ち出させるおそれがあること、そしてCompute Engine VM上のトレーニングクラスタがパブリックIPとオープンなCloud Storageアクセスを持っていることです。トレーニングパイプラインとランタイムのエージェントプラットフォームの両方を保護する必要があります。

## 押さえておくべきこと

### AI/MLシステムのセキュリティおよびプライバシー制御（SAIF）

Googleの**Secure AI Framework（SAIF）**は、AIセキュリティを6つの中核原則に整理しています。すなわち、強力な従来のセキュリティ基盤をAIに拡張すること、検出と対応をAI固有の脅威に拡大すること、防御を自動化すること、プラットフォームレベルの制御を調和させること、より速いフィードバックループに合わせて制御を適応させること、そしてビジネスプロセスにおけるAIシステムのリスクを文脈化することです。

セキュリティエンジニアは、従来の脅威（盗まれた認証情報、露出したバケット）と組み合わさるAI固有のリスクを緩和する必要があります。

- **プロンプトインジェクション（直接および間接）**: ユーザー入力や取得されたRAGドキュメントに含まれる悪意ある指示が、モデルの挙動を乗っ取ったり、不正なツール呼び出しをトリガーしたりします。
- **機密データの露出と記憶**: 墨消しされていないPIIでモデルをトレーニングまたはファインチューニングしたり、プロンプトや応答がテナント境界を越えて規制対象データを漏えいさせたりすることです。
- **データポイズニングとモデルの盗難**: Cloud Storage/BigQuery内のトレーニングデータセットの不正な改ざん、または独自のモデルの重みやエンドポイントの不正なエクスポートです。
- **ゼロデータ保持 / トレーニング分離**: Google Cloud上のエンタープライズ管理基盤モデルは、デフォルトでは顧客のプロンプト、グラウンディングデータ、またはファインチューニングデータをGoogleの共有基盤モデルのトレーニングに使用**しません**。

### IaaSホスト型とPaaSホスト型のトレーニングモデルの保護

Google Cloud上のAIワークロードは主に2つのホスティングモデルで実行され、両者の間でセキュリティ責任が大きく異なります。

- **IaaSホスト型トレーニング（Compute Engine GPU VMまたは自己管理GKEクラスタ）**:
  - **OS、CUDA/GPUドライバ、コンテナランタイム、ネットワークスタックを顧客が管理します**: Shielded VM（またはサポートされているGPU/TEEアーキテクチャ上のConfidential VM）でVMイメージを強化し、VM ManagerでゲストOSにパッチを適用し、外部IPを無効化し（`compute.vmExternalIpAccess`）、Private Google Access / Restricted VIPを使用し、最小権限のワークロードサービスアカウントをアタッチします。
  - **ストレージとサプライチェーン**: アタッチされたPersistent Diskとトレーニングバケットを**CMEK**で暗号化し、Artifact Analysisを使用してArtifact Registry内のカスタムPyTorch/TensorFlowコンテナイメージのCVEをスキャンし、GKE上でBinary Authorizationを強制します。
- **PaaSホスト型のトレーニングと推論（Vertex AI / Gemini Enterprise Agent Platform）**:
  - **Googleが基盤となるコンピュートVM、オーケストレーション、コントロールプレーンを管理し**、顧客は**データ、ID、ネットワーク境界、ランタイムガードレール**を構成します。
  - **主なPaaS制御**:
    - **CMEK**: データセット、モデルアーティファクト、チューニングジョブ、ベクターインデックス、エンドポイント用のCloud KMS暗号鍵を構成します。
    - **VPC Service Controls**: `storage.googleapis.com`や`bigquery.googleapis.com`と並べて`aiplatform.googleapis.com`と`discoveryengine.googleapis.com`を保護するサービス境界内にAIプロジェクトを配置し、トレーニングデータもモデルアーティファクトも境界外にコピーできないようにします。
    - **プライベートエンドポイントとPrivate Service Connect**: 予測トラフィックがパブリックインターネットに触れないよう、Private Service ConnectまたはVPCピアリング経由でプライベート推論エンドポイントをデプロイします。
    - **カスタムサービスアカウント**: 広範すぎるデフォルトのサービスエージェントに頼る代わりに、トレーニングジョブとカスタムエンドポイントで最小権限のカスタムサービスアカウントを明示的に指定します。
    - **Sensitive Data Protection（SDP）**: トレーニングデータを保存したりRAGドキュメントをインデックス化したりする前にSDP匿名化パイプラインを実行し、生のPIIがモデルの重みやベクター埋め込みに入らないようにします。

### ランタイムAIファイアウォール: Model Armor

**Model Armor**は、データがLLMに到達する前、またはユーザーに返される前に、受信する**プロンプト**と送信される**モデル応答**の両方をリアルタイムでスクリーニングするGoogle Cloudサービスです。

- **プロンプトインジェクションとジェイルブレイクの検出**: 取得されたドキュメント内に埋め込まれた間接プロンプトインジェクションを含め、システム指示を上書きしようとする試みを特定します。
- **Sensitive Data Protection統合**: プロンプト内（LLMが処理する前）および応答内（ユーザーが閲覧する前）のPII、認証情報、規制対象識別子を検査して墨消しします。
- **悪意あるURLとセーフティフィルタリング**: 安全でないリンクにフラグを立て、ヘイトスピーチ、ハラスメント、性的表現、危険なコンテンツに対する構成可能なしきい値を強制します。
- **テンプレートとフロア設定**: アプリケーションチームが最小AIセーフティしきい値を弱められないよう、セキュリティエンジニアは再利用可能な**Model Armorテンプレート**（または組織/フォルダの**フロア設定**）を定義します。

### Gemini Enterprise Agent Platformの保護

**Gemini Enterprise**（および**Gemini Enterprise Agent Platform**）は、エンタープライズデータソース、グラウンディング/RAGデータストア、カスタムAIエージェント、およびツール統合（Model Context Protocol、MCPツール、またはAPIアクションなど）を中央ガバナンスの下で接続します。

- **グラウンディングのためのIAMとアクセス制御リスト（ACL）の強制**: 最小権限のIAMロール（`admin`ロールとは分離された`roles/discoveryengine.viewer`、`roles/aiplatform.user`）を適用し、接続されたエンタープライズデータソース上で**ドキュメントレベルのACL**を強制することで、エージェントが呼び出し元ユーザーに読み取り権限があるドキュメント**のみ**を取得して要約するようにします（ユーザーの権限をバイパスする単一の全アクセス権付きサービスアカウントで検索を実行することは決してしないでください）。
- **ツール実行における最小権限（Least Agency）の原則**: 各エージェントが利用できるOAuth認証情報、サービスアカウント、APIアクションをスコープします。影響の大きいアクション（返金の発行やデータベースの変更など）には明示的なユーザー確認（Human-in-the-Loop）を必須とし、静的な管理者認証情報ではなく呼び出し元の委任された権限で実行します。
- **エンタープライズデータガバナンス**: **CMEK**、**データレジデンシ**（組織ポリシーおよびAIエンドポイントロケーションによるマルチリージョン/リージョン固定）、**Access Transparency**、**VPC Service Controls**、およびインラインの**Model Armor**スクリーニングを組み合わせて、プロンプト、エージェントメモリ、RAGインデックス、外部ツール出力を保護します。

### IaaSとPaaSのAIセキュリティ制御の比較

| セキュリティ領域 | IaaSホスト型AI（GCE / GKE） | PaaSホスト型AI（Geminiプラットフォーム / Vertex AI） |
|---|---|---|
| OSおよびGPUドライバのパッチ適用 | 顧客の責任（VM Manager、強化済みイメージ） | Google Cloudが管理 |
| ネットワーク境界 | VPCファイアウォール、外部IPなし、Cloud NAT、VPC-SC | VPC Service Controls（`aiplatform.googleapis.com`）、Private Service Connect |
| 保存データの暗号化 | ディスクとバケットに対する顧客選択のCMEK | データセット、モデル、インデックスに対する顧客選択のCMEK |
| PII衛生 | 保存/トレーニング前にSDPを実行 | トレーニング/インデックス化前にSDPを実行 + インラインModel Armor |
| プロンプト / 応答の安全性 | アプリコードからModel Armor REST APIを呼び出し | インラインModel Armorテンプレートと組織フロア設定 |
| エージェントツールとRAG権限 | アプリがACLとOAuthスコープを強制 | ドキュメントレベルACL、スコープされたエージェントサービスアカウント、IAMロール |

## 実際の仕組み

多層的な制御を使用して、臨床ファインチューニングパイプラインとサポートエージェントランタイムの両方を保護します。

まず、Cloud Storageに保存する前に**Sensitive Data Protection（SDP）**で臨床トレーニングテキストをサニタイズし、その後**CMEK**を有効にしてトレーニングおよびエージェントプロジェクトを**VPC Service Controls**境界内にロックダウンします。

```bash
# Ensure the KMS key is in the same region (us-central1) as the AI workload
# Grant the Vertex AI / Gemini platform service agent permission to use the CMEK key
gcloud kms keys add-iam-policy-binding ai-clinical-key \
  --keyring=ai-keyring \
  --location=us-central1 \
  --member="serviceAccount:service-333333333333@gcp-sa-aiplatform.iam.gserviceaccount.com" \
  --role="roles/cloudkms.cryptoKeyEncrypterDecrypter" \
  --project=sec-kms-01
```

2番目に、VPC Service Controls境界が`aiplatform.googleapis.com`、`discoveryengine.googleapis.com`、`storage.googleapis.com`、および`modelarmor.googleapis.com`をまとめて制限していること、およびIaaS Compute EngineトレーニングノードがCompute Engineデフォルトサービスアカウントではなく`--no-address`、`--shielded-secure-boot`、および最小限のカスタムサービスアカウント（`--service-account=clinical-trainer@prod-ai-01.iam.gserviceaccount.com`）で作成されていることを確認します。

3番目に、プロンプトインジェクション検出、SDP PII検査/匿名化、および責任あるAIセーフティしきい値を強制する**Model Armorテンプレート**を作成し、サポートエージェントに適用します。

```bash
# Create a Model Armor template in us-central1 using gcloud
gcloud model-armor templates create support-agent-guard \
  --location=us-central1 \
  --pi-and-jailbreak-filter-settings-enforcement=enabled \
  --pi-and-jailbreak-filter-settings-confidence-level=medium_and_above \
  --malicious-uri-filter-settings-enforcement=enabled \
  --rai-settings-filters='[{"filterType":"HATE_SPEECH","confidenceLevel":"MEDIUM_AND_ABOVE"},{"filterType":"DANGEROUS","confidenceLevel":"MEDIUM_AND_ABOVE"}]' \
  --project=prod-ai-01
```

Model Armorテンプレートを検証し、個々の開発者がプロンプトインジェクションフィルタリングをオフにできないよう組織レベルの**フロア設定**を強制しつつ、Gemini Enterprise / エージェントアプリケーション構成にバインドします（またはエージェントミドルウェアで`projects.locations.templates.sanitizeUserPrompt`と`sanitizeModelResponse`を呼び出します）。

最後に、サポートエージェントのRAGコネクタが（Workforce Identity Federation / Cloud Identityユーザートークン経由で）**ユーザー単位のACL強制**を維持するよう構成し、明示的なユーザー確認が付与されない限りツール実行サービスアカウントを読み取り専用操作に制限します。

## よくある落とし穴

- **単一の過剰特権サービスアカウントでRAG / エージェント検索を実行すること。** エージェントがユーザーID ACLを渡さずに共有の管理者サービスアカウントを使用してエンタープライズデータストアをクエリすると、すべての従業員が閲覧を許可されていない人事文書や役員文書の要約をエージェントに依頼できてしまいます。
- **墨消しされていないPIIでモデルをトレーニングまたはファインチューニングすること。** CMEKやVPC Service Controlsがあっても、モデルの重みに記憶された機密レコードがモデル出力に現れる可能性があります。必ず最初にSensitive Data Protectionでデータセットを匿名化してください。
- **VPC Service Controlsだけでプロンプトインジェクションを防げると想定すること。** VPC Service Controlsはプロジェクト境界を越える不正な*ネットワーク/API*のデータ持ち出しは阻止しますが、意味的なプロンプトテキストは検査しません。プロンプトおよび応答におけるプロンプトインジェクション、ジェイルブレイク、PII漏えいをブロックするには、VPC-SCと**Model Armor**を組み合わせてください。
- **PaaSトレーニングジョブやIaaS GPU VMにデフォルトサービスアカウントを使用すること。** デフォルトサービスアカウントは広範な権限を保持していることがよくあります。必ず特定のトレーニングバケットとレジストリのみにスコープされた専用のカスタムサービスアカウントをアタッチしてください。
- **CMEK、SDP、Model Armorのリージョン一致を忘れること。** Model Armorテンプレート、KMS CMEK鍵、およびVertex AI / Geminiエンドポイントは、同じサポート対象リージョン（`us-central1`や`europe-west4`など）に一致している必要があります。

## 試験のポイント

- **IaaSホスト型とPaaSホスト型のAIワークロード間での責任共有のシフト**を理解する（IaaSでの顧客によるOS/イメージ/VM強化 対 PaaSでのCMEK、VPC-SC、IAMを備えたプラットフォーム管理コンピュート）。
- ランタイムのLLMおよびエージェントのプロンプト/応答保護には**Model Armor**（プロンプトインジェクション/ジェイルブレイク検出、安全でないURLチェック、SDP PII墨消し、フロア設定）を選択する。
- **Gemini Enterprise Agent Platform**およびエージェント型システムの保護方法を把握する: グラウンディングデータストアでの**ユーザー単位のドキュメントACL強制**、**最小権限ツールスコープ**、**CMEK**、**データレジデンシ**、**Access Transparency**、および**VPC Service Controls**。
- モデルのトレーニングやRAGインデックス作成の前に**Sensitive Data Protection（SDP）**を適用し、**GoogleのSecure AI Framework（SAIF）**に沿って防御を整合させる。

## まとめ

- AIワークロードを保護するには、従来のGoogle Cloud制御（IAM、CMEK、VPC-SC、Private Service Connect）と、SAIFに導かれたAI固有の保護を組み合わせる必要があります。
- IaaSホスト型トレーニング（GCE/GKE）ではOS強化、ドライバのパッチ適用、コンテナスキャンが顧客の責任となりますが、PaaSホスト型AI（Vertex AI / Geminiプラットフォーム）ではインフラ管理がGoogleに移り、データ衛生、IAM、CMEK、境界が顧客側に残ります。
- Model ArmorはAIランタイムファイアウォールとして機能し、SDP経由でプロンプトインジェクション、ジェイルブレイク、悪意あるURL、有害コンテンツ、PIIについてプロンプトと応答をスクリーニングします。
- Gemini Enterprise Agent Platformのセキュリティは、RAG取得時のユーザーレベルドキュメントACLの維持、エージェントツール権限の厳格なスコープ設定、およびCMEK、データレジデンシ、VPC Service Controlsの強制に依存します。
