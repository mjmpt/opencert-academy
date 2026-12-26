---
id: pcse-l-5.1
exam: gcp-pcse
exam_version: English exam guide PDF, no version number or date printed (guide mentions securing AI workloads and Gemini Enterprise Agent Platform)
objective_ids:
- pcse-5.1
lang: ja
title: クラウドにおける規制および業界標準要件への準拠
summary: 責任共有モデルを適用し、コンプライアンススコープを決定し、Assured Workloads、Access Transparency、Access Approval、組織ポリシー、リージョン化を構成して、規制制御をGoogle Cloudサービスにマッピングします。
origin: ai-draft
sources:
- url: https://cloud.google.com/architecture/framework/security/compliance
  title: Meet regulatory, compliance, and privacy needs (Google Cloud)
  checked: 2026-12-08
  expect:
  - compliance
- url: https://cloud.google.com/docs/security/overview/whitepaper
  title: Google security overview (Google Cloud)
  checked: 2026-12-08
  expect:
  - shared responsibility
- url: https://cloud.google.com/assured-workloads/docs/overview
  title: Overview of Assured Workloads (Google Cloud)
  checked: 2026-12-08
  expect:
  - assured workloads
- url: https://cloud.google.com/cloud-provider-access-management/access-transparency/docs/overview
  title: Overview of Access Transparency (Google Cloud)
  checked: 2026-12-08
  expect:
  - access transparency
- url: https://cloud.google.com/cloud-provider-access-management/access-approval/docs/overview
  title: Overview of Access Approval (Google Cloud)
  checked: 2026-12-08
  expect:
  - access approval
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
ある多国籍のヘルスケア・決済企業が、規制対象ワークロード（米国のHIPAA患者記録、GDPR下のEU主権データ、およびPCI-DSSカード会員データ環境）をGoogle Cloudへ移行しています。コンプライアンス責任者は本番稼働前に3つの必須要件を提示しました。規制対象ワークロードを非規制対象の社内アプリからスコープ上厳格に分離すること、データと管理サポート担当者のアクセスを承認された地理的リージョン内に留め、Googleサポートエンジニアが顧客コンテンツを閲覧する前に顧客による暗号学的承認を必須にすること、そして外部監査人がネットワークセグメンテーション、暗号化、および完全な監査ログの網羅性を証明する技術的証拠を要求することです。コンプライアンス環境を設計し、すべての必須要件をネイティブのGoogle Cloud制御にマッピングする必要があります。
:::

## 押さえておくべきこと

### 責任共有モデルの評価

**責任共有モデル**の下では、セキュリティと規制コンプライアンスはGoogle Cloudと顧客の間で分担され、サービスモデルによって変化します。

- **Googleの責任（クラウド*の*セキュリティ）**: 物理データセンター、ハードウェアライフサイクル、ネットワークバックボーン、ホスト仮想化、および基盤プラットフォームのコンプライアンス認証（ISO 27001、SOC 2、PCI-DSSインフラ、HIPAA BAA対象範囲）。
- **顧客の責任（クラウド*内の*セキュリティ）**:
  - **IaaS（Compute Engine）**: 顧客がOSパッチ適用、ホストファイアウォール、IAM、暗号鍵の選択、VPC設計、アプリケーションコードを管理します。
  - **PaaS / コンテナ（GKE、Cloud Run、App Engine）**: Googleが基盤となるホスト/コントロールプレーンを管理し（AutopilotかStandardかによって部分的または完全）、顧客がコンテナイメージ、ランタイムポリシー、IAM、ネットワークポリシー、データ制御を管理します。
  - **SaaS / マネージドデータ & AI（BigQuery、Cloud Storage、Gemini Enterprise）**: Googleがサービスにパッチを適用して運用し、顧客がIAMガバナンス、データ分類、リージョン配置、CMEK/EKM、VPC Service Controls、監査ログレビューを所有します。
- **コンプライアンスは自動的に継承されない**: PCI-DSSまたはHIPAA認定済みのGoogle Cloudサービス上で実行しても、必要な顧客制御を構成し関連契約（HIPAA BAAなど）に署名するまでは、アプリケーションがコンプライアンスに準拠したことにはなりません。

### スコープと技術的ニーズの決定

**スコープの縮小**は、最も効果の高いコンプライアンスパターンの1つです。

- **規制対象環境を専用のフォルダとプロジェクトに分離する**: カード会員データ（PCI-DSS）やPHI（HIPAA）を一般的なマーケティングWebサイトと同じプロジェクトやVPCに決して混在させないでください。専用の**フォルダ**（`fldr-pci-cde`、`fldr-hipaa`）とプロジェクトにより、監査人が検査しなければならないカード会員データ環境（CDE）や規制境界を縮小できます。
- **コンピュート、データ、ネットワーク、ストレージのニーズを分離する**: 規制によって専用のシングルテナントコンピュート（ハードウェア分離やライセンス用の**単一テナントノード**）、厳格な地理的**リージョン化**（リージョナル、マルチリージョナル、グローバルサービスの選択）、特定のネットワークセグメンテーション（別々のVPC、VPC Service Controls、Cloud NGFW）、または特定のストレージ不変性（**バケットロック**保持ポリシー）が求められるか確認します。

### Assured Workloads

**Assured Workloads**は、特定の規制フレームワーク（**EU Data Boundary**、**HIPAA**、**FedRAMP Moderate/High**、**CJIS**、**IL4**、**オーストラリア**、**カナダ**、**日本**のソブリン制御など）に整合したコンプライアンス対応**フォルダ**の作成と継続的な監視を自動化します。

- **自動化された組織ポリシー**: フォルダ作成時に、Assured Workloadsは厳格な制約を自動的に適用します（リソースのロケーションを承認済みリージョンに制限、利用可能なGoogle Cloudサービスをフレームワーク準拠サービスに制限、義務付けられている場合はCMEKを必須化）。
- **データレジデンシと担当者アクセス制御**: 選択したコンプライアンス体制に応じて、Assured Workloadsは**リージョン化されたサービス**を強制し、地理またはセキュリティクリアランスによってGoogleのサポート/エンジニアリング担当者のアクセスを制限します（たとえば、US PersonsやEU拠点のサポートスタッフ）。
- **継続的コンプライアンス監視**: Security Command Center内で体制のガードレールへの違反を検出します（`ASSURED_WORKLOADS`コンプライアンス検出結果）。注意: Assured Workloadsは、Assured Workloadsによって特別に作成された**フォルダ**にガードレールを適用します（既存の非準拠フォルダに準拠プロジェクトを移動せずに遡って変換することはできません）。

### Access TransparencyとAccess Approval

規制業界では、**クラウドプロバイダーの管理アクセス**（たとえばGoogleサポートがサポートチケットを調査する場合）に対する可視性と制御がしばしば求められます。

- **Access Transparency**: Googleの担当者が顧客コンテンツにアクセスするたびに、ほぼリアルタイムの不変の監査ログ（エンジニアの所在地、理由/サポートチケットID、対象リソース、タイムスタンプを含む）を生成します。注意: Access Transparencyには対象となるGoogle Cloudサポートティア / Assured WorkloadsまたはEnterpriseサポートが必要であり、組織レベルで有効化されます。
- **Access Approval**: Access Transparencyの上に構築され、顧客に**明示的な暗号学的承認制御**を提供します。トラブルシューティング中にGoogleサポート担当者が顧客コンテンツにアクセスする前に、Googleは（Cloud Console、メール、またはPub/Sub宛てに）承認リクエストを送信します。認可された顧客承認者（`roles/accessapproval.approver`）が（期間限定ウィンドウで）リクエストに署名/承認した後でのみアクセスが許可されます。Access Approvalを**Cloud EKM Key Access Justifications**と組み合わせることで、有効な顧客承認済みの正当な理由を持たないリクエストを外部KMS鍵側でも自動拒否できます。

### リージョン化とコンプライアンス要件のマッピング

規制フレームワーク（GDPR、HIPAA、PCI-DSS）をGoogle Cloud制御にマッピングする際は次のようにします。

- **データとサービスのリージョン化**: `constraints/gcp.resourceLocations`を強制して、ストレージ、データベース、KMS鍵、AIエンドポイントを特定のリージョン（例: `in:eu-locations`や`in:us-locations`）に固定します。単一国/単一リージョンの厳格なレジデンシが求められる場合はグローバルまたはマルチリージョンエンドポイントを避け、メタデータやログがどこに保存されるかも確認してください（`global`の代わりに`europe-west4`などのリージョナルバケットにCloud Loggingバケットをルーティングします）。
- **ネットワークとアクセスのセグメンテーション**: セグメンテーション要件を別々のVPC、Cloud NGFWポリシー、Private Service Connect、および**VPC Service Controls**境界にマッピングします。
- **監査ログの網羅性と証拠**: ロギング/モニタリング要件をCloud Audit Logs（Admin Activity + Data Accessログ）、VPCフローログ、一元化されたロック済みCloud Loggingバケット、およびSecurity Command Centerコンプライアンスベンチマークダッシュボード（PCI-DSS、CIS、NIST 800-53、HIPAA）にマッピングします。

### コンプライアンスガバナンス制御の比較

| 制御 | 主な機能 | 予防的または検出的 | 主なコンプライアンス上の利点 |
|---|---|---|---|
| Assured Workloads | コンプライアンス整合フォルダをプロビジョニング | 両方（ポリシー + SCC監視） | リージョン性、サービス許可リスト、担当者制御を強制 |
| 組織ポリシー（`gcp.resourceLocations`） | リソースのリージョンと構成を制限 | 予防的 | リソース作成時のデータレジデンシを保証 |
| Access Transparency | Googleスタッフによる顧客データへのアクセスを記録 | 検出的 / 監査証拠 | Google担当者がいつ、なぜ、どこからコンテンツにアクセスしたかを証明 |
| Access Approval | Googleのアクセス前に顧客の承認を必須化 | 予防的 | サポート/メンテナンスアクセスに対する明示的な承認権を顧客に付与 |
| Security Command Centerコンプライアンスレポート | CIS、PCI、NIST、HIPAAに対する態勢を評価 | 検出的 / 継続的 | 稼働中の制御を監査証拠にマッピングしギャップを指摘 |

## 実際の仕組み

EU GDPR環境とPCI-DSSスコープを分離するセグメント化されたコンプライアンス階層を構築します。

まず、`EU_REGIONS_AND_SUPPORT`コンプライアンス体制を使用してEUワークロード用の**Assured Workloads**フォルダを作成し、初日からリソースロケーション、準拠サービス、EU拠点のサポート制御が自動的に強制されるようにします。

```bash
# Create an Assured Workloads regulated folder for EU workloads
gcloud assured workloads create \
  --organization=123456789012 \
  --location=europe-west4 \
  --display-name="EU-Regulated-Workloads" \
  --compliance-regime=EU_REGIONS_AND_SUPPORT \
  --billing-account=billingAccounts/012345-6789AB-CDEF01
```

2番目に、監査ログ自体がEUリージョンから出ないよう、ロックされた保持ポリシーを備えたリージョナルCloud Loggingバケット（`europe-west4`）を作成します（`global`ロギングバケットはデフォルトではEUストレージに制限されません）。

```bash
# Create a regional locked log bucket inside europe-west4 for EU audit compliance
gcloud logging buckets create eu-audit-logs \
  --location=europe-west4 \
  --retention-days=2555 \
  --enable-analytics \
  --project=sec-eu-logging-01

gcloud logging buckets update eu-audit-logs \
  --location=europe-west4 \
  --locked \
  --project=sec-eu-logging-01
```

3番目に、規制対象フォルダ（または組織）で**Access Transparency**と**Access Approval**を有効にしてすべてのGoogleサポート操作が記録され顧客の認可を要するようにし、Cloud EKMを使用している場合は**Key Access Justifications**も検査します。

```bash
# Enable Access Approval on the regulated project/folder for Compute, Storage, and BigQuery
gcloud access-approval settings update \
  --project=prod-eu-patient-01 \
  --enrolled_services="all" \
  --notification_emails="sec-approvers@enterprise.example"

# Grant the dedicated compliance approvers group permission to approve requests
gcloud projects add-iam-policy-binding prod-eu-patient-01 \
  --member="group:compliance-approvers@enterprise.example" \
  --role="roles/accessapproval.approver"
```

4番目に、PCI-DSSカード会員データ環境（`prod-pci-cde`）を専用のVPCと**VPC Service Controls**境界内に分離し、すべてのCDEデータサービスで**Data Access監査ログ**を有効にし、**CMEK**と**均一なバケットレベルのアクセス**を強制して、継続的な監査証拠を提供するために**Security Command Center**コンプライアンスレポート（PCI-DSS / HIPAA / CISベンチマーク）をエクスポートします。

:::warning よくある落とし穴
- **Google Cloudのコンプライアンス認証によってデプロイしたアプリが自動的に準拠すると考えること。** Googleは基盤となるインフラとサービスを認証しますが（クラウド*の*責任共有）、IAM、暗号化の選択、ネットワークセグメンテーション、ロギング、データレジデンシ（クラウド*内の*責任）は引き続き顧客の責任です。
- **EUまたは主権監査ログをデフォルトの`global` Cloud Loggingバケットにルーティングすること。** コンプライアンスのレジデンシ要件はログも対象とします。リージョナルCloud Loggingバケット（`europe-west4`）を作成し、ログストレージを必要なリージョン内に保持するよう組織/フォルダのログ設定または集約シンクを構成してください。
- **すでにリソースが入った既存のフォルダにAssured Workloadsを遡って適用しようとすること。** Assured Workloadsは新しいコンプライアンスフォルダをプロビジョニングして管理します。（既存リソースがそのポリシーに準拠していることを確認した上で）既存のプロジェクトをAssured Workloadsフォルダへ移行する必要があります。
- **事前のアクセス承認が必須であるにもかかわらずAccess ApprovalなしでAccess Transparencyのみを有効にすること。** Access Transparencyはイベント後またはイベント中にGoogle担当者のアクセスを*記録*します（検出的）が、**Access Approval**は顧客の承認者がリクエストを承認するまでアクセスを*ブロック*します（予防的）。
- **1つのShared VPCやプロジェクト内に規制対象ワークロードと非規制対象ワークロードを混在させること。** 一般の社内ワークロードをカード会員データやPHIワークロードと同じプロジェクトやフラットなVPCに置くと、監査スコープが劇的に拡大し、監査コストとコンプライアンスリスクが増大します。
:::

:::predict 監査人は、規制対象フォルダで承認済みのリソースロケーションが強制されていることを確認しました。監査証拠にはサポート担当者のアクセスイベントがありますが、アクセス前に顧客が承認または拒否できるリクエストはありませんでした。この要件を満たすために不足している制御は何ですか？
対象サービスでAccess Approvalが有効になっていないか、登録されていません。ロケーションポリシーは対応リソースを作成できる場所を制御し、Access Transparencyは対象となるGoogle担当者のアクセスを記録します。どちらも顧客による事前判断を提供しません。サービスが対象か、登録済みかを確認し、権限を絞った承認者グループを割り当ててください。規制対象ワークロードで依存する前に、承認通知と有効期限の動作をテストします。
:::

:::exam-lens 試験のポイント
- IaaS、PaaS、SaaS全体で**責任共有モデル**を適用する: Googleが管理する制御とセキュリティエンジニアが構成しなければならない制御を見極める。
- 自動化されたコンプライアンスフォルダのプロビジョニング（データレジデンシ、許可サービス、リージョン/クリアランス保有サポート担当者の制御、継続的なSCC監視）には**Assured Workloads**を把握する。
- **Access Transparency**（Google担当者のアクセスに関する監査ログ）、**Access Approval**（Googleサポートがデータにアクセスする前に顧客の明示的な承認を必須化）、および**Key Access Justifications**（Cloud EKM併用）を区別する。
- 規制対象ワークロードを専用のフォルダ、プロジェクト、VPC、**VPC Service Controls**境界に分離することでコンプライアンス**スコープ**を最小化し、ワークロードリソースと**リージョナルCloud Loggingバケット**の両方で**リージョン化**を強制する。
:::

## まとめ

- 責任共有モデルの下で、Googleはクラウドプラットフォームを保護し、顧客はクラウド内部のID、ネットワークセグメンテーション、データ暗号化、ロギング、リージョン配置を構成します。
- 規制対象ワークロード（HIPAA、PCI-DSS、GDPR）を専用のフォルダ、プロジェクト、VPC境界に分離することで、コンプライアンス監査スコープを最小限に抑えます。
- Assured Workloadsは、フォルダレベルでコンプライアンス体制の組織ポリシー、リージョン化、担当者アクセス制限を強制します。
- Access TransparencyはGoogleスタッフのアクセスに関する監査ログを提供し、Access Approvalはアクセス前の明示的な顧客認可を追加します。
- リージョナルCloud Loggingバケット、Data Access監査ログ、CMEK、およびSecurity Command Centerコンプライアンスベンチマークが、検証可能な監査証拠を提供します。
