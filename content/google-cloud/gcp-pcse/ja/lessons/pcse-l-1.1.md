---
id: pcse-l-1.1
exam: gcp-pcse
exam_version: English exam guide PDF, no version number or date printed (guide mentions securing AI workloads and Gemini Enterprise Agent Platform)
objective_ids:
- pcse-1.1
lang: ja
title: Cloud Identityの管理
summary: Cloud Identity、Google Cloud Directory Sync、サードパーティSSO、特権管理者保護、ユーザーライフサイクルの自動管理、Admin SDKスクリプト、Workforce Identity Federationを構成します。
origin: ai-draft
sources:
- url: https://cloud.google.com/identity/docs/overview
  title: Overview of Cloud Identity (Google Cloud)
  checked: 2026-12-08
  expect:
  - cloud identity
  - groups
- url: https://support.google.com/a/answer/106368
  title: About Google Cloud Directory Sync (Google Workspace Help)
  checked: 2026-12-08
  expect:
  - google cloud directory sync
- url: https://support.google.com/a/answer/172176
  title: Make a user an admin (Google Workspace Help)
  checked: 2026-12-08
  expect:
  - super admin
- url: https://cloud.google.com/iam/docs/workforce-identity-federation
  title: Workforce Identity Federation (Google Cloud)
  checked: 2026-12-08
  expect:
  - workforce identity federation
  - identity provider
- url: https://cloud.google.com/architecture/identity/single-sign-on
  title: Single sign-on architecture (Google Cloud)
  checked: 2026-12-08
  expect:
  - single sign-on
  - saml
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
ある大手銀行が、オンプレミスのActive Directoryドメインで管理されている従業員2,400人の地方金融機関を買収しました。セキュリティチームは、社内準備レビューからの4つの指摘事項を含む高優先度チケットを起票したところです。1つ目は、エンジニアがGoogle Cloudプロジェクトにアクセスするために、管理されていない個人のコンシューマーアカウントを作成していることです。2つ目は、Active Directoryからのオフボーディングを行ってもクラウドアクセスが削除されないため、退職した業務委託者3名が依然としてGoogle Cloud IAMバインディングに残っていることです。3つ目は、6名のエンジニアが日常業務のためにCloud Identityの特権管理者ロールを保持していることです。4つ目は、外部の監査法人が30名の監査人向けにGoogle Cloud Identityユーザーアカウントをプロビジョニングせずに一時的なコンソールアクセスを必要としていることです。これら4つの指摘事項をすべて解決するCloud Identityおよびフェデレーションアーキテクチャを設計する必要があります。
:::

## 押さえておくべきこと

### ID基盤としてのCloud Identity

**Cloud Identity**は、検証済みの組織ドメイン配下でユーザー、グループ、デバイス、セキュリティポリシーを管理するためのGoogle CloudのIDaaS（Identity as a Service）プラットフォームです。すべてのGoogle Cloud組織リソースは、Cloud IdentityまたはGoogle Workspaceドメインに紐づきます。Cloud Identityがない場合、チームは管理されていないコンシューマーの`@gmail.com`アカウントに頼ることになり、MFA、セッションタイムアウト、自動オフボーディングを強制できなくなります。

Cloud IdentityにはFree版とPremium版があります。どちらのエディションもユーザー、グループ、SAMLシングルサインオン（SSO）、2段階認証プロセス（2SV）を管理できます。Cloud Identity Premiumでは、サードパーティアプリへの自動ユーザープロビジョニング、エンドポイント管理制御、Context-Aware Accessなどのエンタープライズ機能が追加されます。

### Google Cloud Directory Syncによるディレクトリの同期

組織がすでにMicrosoft Active Directoryや別のLDAPサーバーなどの信頼できるユーザーディレクトリを運用している場合、**Google Cloud Directory Sync（GCDS）**を使用して、ユーザー、グループ、組織部門、エイリアスをLDAPディレクトリからCloud Identityへ同期します。

GCDSの主な特性は次のとおりです。

- **一方向同期**: 常にLDAPが信頼できる情報源（Source of Truth）となります。GCDSはLDAPを読み取ってCloud Identityを更新します。Google管理コンソールで行われた変更は、除外設定をしない限り次回の同期で上書きされます。
- **パスワードは同期しない**: GCDSはユーザーのパスワードを同期しません。認証にはCloud Identityのパスワードを使用するか、より一般的にはSAML 2.0 SSOを通じて外部IDプロバイダー（IdP）に認証を委任します。
- **スケジュール実行とシミュレーション実行**: 一時的なLDAP障害や誤った検索ベース設定によって全従業員が停止状態にならないよう、必ず最初に同期シミュレーションを実行し、削除上限などの安全制限を構成してください。

### シングルサインオンとユーザーライフサイクルの自動管理

GCDSでディレクトリエントリを同期することでLDAPディレクトリのアカウント作成や停止は解決できますが、Microsoft Entra ID、Okta、PingFederateなどの最新のクラウドIdPでは、通常**SAML 2.0**または**OIDC** SSOと併せて**SCIM**（System for Cross-domain Identity Management）やGoogle Cloudの自動プロビジョニングコネクタを使用します。

- **ユーザーライフサイクルの自動化**: HRISやIdPで人事部門が新入社員を作成すると、プロビジョニングによってCloud Identityユーザーが自動的に作成され、ロールベースのGoogleグループに配置されます。人事部門がユーザーを退職済みにすると、プロビジョニングが即座にCloud Identityユーザーを一時停止または削除し、SAML SSOが新しいセッションをブロックします。
- **特権管理者のバイパス**: Google Cloud IdentityおよびWorkspaceでは、**特権管理者はサードパーティSAML SSOをバイパスし**、常にGoogleに対して直接認証を行います。これにより、IdPの障害で組織の復旧ができなくなるロックアウトを防げるため、特権管理者アカウントの保護が極めて重要になります。

### 特権管理者アカウントの管理

**特権管理者**は、ユーザーアカウント、SSO設定、セキュリティポリシー、およびGoogle Cloudで自身に組織管理者ロールを付与する権限を含め、Cloud Identityドメインに対する完全な管理制御を持ちます。このロールは最終的な復旧パスであるため、厳格な運用ルールに従ってください。

- **日常業務に特権管理者を使用しない**: 日常作業には、きめ細かい委任管理ロール（ユーザー管理管理者やグループ管理者など）またはGoogle Cloud IAMロールを割り当ててください。
- **少数の専用アカウントに限定する**: 個人に紐づかない2〜3個の緊急用（Break-glass）特権管理者アカウントを維持し、物理的な金庫やエンタープライズ保管庫に保管するか、ログインアラートで厳重に監視します。
- **フィッシング耐性のあるMFAを強制する**: すべての特権管理者アカウントにハードウェアセキュリティキー（FIDO2/WebAuthn）を必須にします。
- **特権管理者とGoogle Cloud IAMを分離する**: デフォルトでは、特権管理者はGoogle Cloudで自身に組織管理者（`roles/resourcemanager.organizationAdmin`）を割り当てられるため、特権管理者の認証情報は厳格に分離し監査してください。

### Admin SDKとCloud Identity APIによるプログラム管理

大規模環境では、セキュリティチームは管理コンソールでクリックする代わりに、ユーザー、グループ、ライセンスの管理をプログラムで自動化します。

- **Google Workspace Admin SDK Directory API**: REST、Python/Go SDK、または自動化ツールを介してユーザー、組織部門、エイリアス、従来のグループ設定を管理します。
- **Cloud Identity Groups API**: Cloud Identityグループ、動的セキュリティグループ（部署や勤務地などのユーザー属性からメンバーシップを自動更新）、ネストされたグループメンバーシップを管理し、`gcloud identity groups`コマンドをサポートします。
- **GAMまたはTerraform**: チームはグループ作成やメンバーシップ変更がピアレビューを通過するよう、これらのAPIをInfrastructure as Codeプロバイダー（`googleworkspace`または`google` Terraformプロバイダー）でラップすることがよくあります。

### Workforce Identity Federation

**Workforce Identity Federation**を使用すると、従業員、業務委託者、パートナーは、Cloud Identityユーザーアカウントを作成または同期することなく、外部IDプロバイダー（Okta、Microsoft Entra ID、PingFederate、または任意のOIDCまたはSAML 2.0プロバイダー）を使用してIAM経由でGoogle Cloudに直接認証できます。

Cloud IdentityとSAML SSOの組み合わせとの違いは次のとおりです。

- **Cloud Identityアカウントが不要**: ユーザーは外部IdPにのみ存在します。Google Cloudはworkforce poolプリンシパル識別子（`principal://iam.googleapis.com/locations/global/workforcePools/...`）を使用してユーザーを表します。
- **きめ細かい属性マッピング**: IdPトークンからのクレーム（メール、部署、グループメンバーシップ）がGoogle Cloud属性（`google.subject`、`google.groups`、`attribute.*`）にマッピングされ、IAM Conditionsで参照できます。
- **アクセス範囲**: Workforce Identity Federationは、Google Cloudコンソール、`gcloud` CLI、Google Cloud APIへのアクセスを付与します。GmailやドライブなどのGoogle Workspaceアプリへのアクセスは付与せず、Cloud Identity内のGoogleグループメーリングリストも提供しません。

### Cloud Identity + SSOとWorkforce Identity Federationの選択

| 機能 | Cloud Identity + GCDS / SAML SSO | Workforce Identity Federation |
|---|---|---|
| Google Cloudアカウントの作成 | はい、Cloud Identity内の管理対象ユーザー | いいえ、外部IdPのIDのみ |
| 主なユースケース | 正社員、長期スタッフ、Workspaceユーザー | マルチクラウドチーム、業務委託者、外部監査人 |
| IAMプリンシパルの種類 | `user:alice@bank.example` または `group:...` | `principal://.../workforcePools/...` |
| Google Workspace / Cloud Groups | GoogleグループおよびAdmin SDKを完全サポート | Workspaceアプリなし、グループはクレーム経由でマッピング |
| 特権管理者の復旧 | Google管理の専用特権管理者アカウント | 組織管理者が管理するGoogle Cloud IAM |
| コンソールおよびCLIのサインイン | GoogleサインインからSAML IdPへリダイレクト | 専用のWorkforce FederationサインインURL |

## 実際の仕組み

4つの監査指摘事項すべてを段階的なロールアウトで対処します。

まず、Cloud Identityでドメイン（`bank.example`）を検証し、そのドメインを使用しているコンシューマーアカウントをUnmanaged Users移行ツールで移行または除外できるようにします。次に、社内ネットワーク内の専用のWindowsまたはLinux同期ホストに読み取り専用のActive Directoryバインドアカウントで**GCDS**を構成し、スケジュール同期を有効にする前にシミュレーションを実行します。

```bash
# Run GCDS in simulation mode to inspect planned user and group changes
/opt/GoogleCloudDirSync/sync-cmd -c /etc/gcds/bank-sync.xml

# Apply changes only after verifying simulation output has no unexpected deletes
/opt/GoogleCloudDirSync/sync-cmd -c /etc/gcds/bank-sync.xml -a
```

次に、**特権管理者**アカウントをロックダウンします。2つの緊急用アカウント（`breakglass-1@bank.example`、`breakglass-2@bank.example`）を作成し、アカウントごとに2つのFIDO2ハードウェアキーを登録し、6名のエンジニアから特権管理者を削除して、代わりにフォルダに対する委任Google Cloud IAMロールを割り当てます。

3番目に、プロジェクトチームが管理対象グループを通じてのみアクセスを受け取るよう、`gcloud`を使用してCloud Identity APIでグループ管理を自動化します。

```bash
# Create a security group in Cloud Identity using gcloud
gcloud identity groups create cloud-sec-ops@bank.example \
  --organization=bank.example \
  --display-name="Cloud Security Operations" \
  --with-initial-owner=with-initial-owner-empty \
  --labels="cloudidentity.googleapis.com/groups.security="
```

グループに`groups.security`ラベルを付けると、セキュリティ以外のグループがその中にネストされるのを防ぎ、より厳格な変更制御が適用されます。

4番目に、30名の外部監査人が永続的なCloud Identityアカウントを受け取らないよう、**Workforce Identity Federation**を使用してオンボーディングします。組織レベルでworkforce poolを作成し、監査法人のOIDCまたはSAML IdPを登録します。

```bash
# Create an organization-level workforce pool (30-minute session duration)
gcloud iam workforce-pools create external-auditors-pool \
  --organization="123456789012" \
  --location="global" \
  --display-name="External Auditors Pool" \
  --session-duration="1800s"

# Add an OIDC provider to the workforce pool and map subject and group attributes
gcloud iam workforce-pools providers create-oidc auditor-idp \
  --workforce-pool="external-auditors-pool" \
  --location="global" \
  --issuer-uri="https://idp.auditfirm.example" \
  --client-id="gcp-pcse-audit-client" \
  --attribute-mapping="google.subject=assertion.sub,google.groups=assertion.groups" \
  --attribute-condition="assertion.audit_engagement == 'bank-2026'"
```

次に、マッピングされたworkforce poolグループプリンシパルに読み取り専用のIAMロール（`roles/viewer`や`roles/logging.viewer`など）を付与します。監査業務が終了したら、プロバイダーを無効化するか`attribute-condition`を更新するだけで、30名の監査人すべてのアクセスを1回の変更で取り消せます。

:::predict ディレクトリチームは、新しいLDAP検索ベースを入力した後、GCDSのシミュレーションで312件の停止候補が報告されたと連絡しました。人事名簿では対象者は在職中で、Google Adminの監査ログにも対応する退職イベントはありません。予定された同期の前に管理者が行うべきことは何ですか？
停止候補を適用しないでください。最後に正常だった同期設定を維持し、LDAP検索ベースとフィルタを正本である人事データと照合して、シミュレーションを再実行します。この件数はスコープまたはデータ元の不一致を示す証拠であり、312人が退職した証拠ではありません。両ディレクトリで代表的なユーザーとグループを確認し、候補変更が名簿と一致した後にのみ、上限を設定した同期を承認します。
:::

### アクセス変更前にIDの証拠を読む

ディレクトリ連携は、制御されたデータパイプラインとして扱います。ユーザーがグループにいない場合は、まずその属性を管理するシステムを特定します。GCDSは通常一方向同期として構成されるため、Admin consoleで編集したグループは次回同期で元に戻ることがあります。SSO障害では別の証拠を確認します。ユーザーがCloud Identityに存在して有効でも、IdPが認証要求を拒否している可能性があります。ユーザー状態、グループメンバーシップ、同期レポート、IdPイベントを個別に確認してください。「コンソールを開けない」という症状だけでは、失敗した層を特定できません。

銀行の312件の停止候補は、プレビューが運用上の証拠になる理由を示しています。合計数だけでなく、対象範囲そのものを照合します。ベースDNが変わると、有効なユーザーが同期クエリから見えなくなることがあります。フィルタの変更でOU全体が除外される場合もあります。本当に人事の一括退職があった可能性もありますが、その説明には元データと変更記録の照合が必要です。部門や雇用状態をまたぐ少数のサンプルを確認し、対象の従業員が範囲内に残り、既知の退職アカウントが選択されることを確かめます。安全上限は誤実行の影響を減らしますが、実行内容が正しい証明にはなりません。

30人の監査人のアクセスは、別のID境界です。Workforce Identity Federationなら、Cloud Identityアカウントを作らずにworkforce pool経由で外部IDにGoogle Cloudリソースへのアクセスを許可できます。pool providerは外部issuerを検証し、安定したclaimをGoogle属性にマッピングする必要があります。IAM bindingは意図したworkforce pool principalまたはprincipal setと対象リソースに限定してください。監査法人テナントの広いgroup claimを、プロジェクト全体へのアクセスとみなしてはいけません。パートナーとclaim値を合意し、本番以外のリソースでテストして、監査に必要な読み取り権限だけを付与します。Google CloudへのフェデレーションはGoogle Workspaceアカウントを作成せず、Driveへのアクセスも付与しません。

復旧経路は通常のフェデレーションから独立させます。保護された特権管理者アカウントを2つ用意すれば、外部IdPやネットワーク経路が利用できない場合もドメイン設定を修復できます。利用は例外扱いとして監視し、各利用後にレビューします。日常のクラウド管理には委任ロールと個人を特定できるIDを使います。これは可用性だけでなく説明責任のためでもあります。共有緊急アカウントを通常業務に使うと、ログにアカウントは残っても、どの担当者が変更したかを確実に特定できません。承認済みの保管手順で復旧資格情報を保護し、管理策を弱めずに文書化済みの復旧手順をテストします。

ライフサイクル自動化も端から端まで検証します。人事での退職処理は、IdPアカウントの停止、ディレクトリグループからの削除、プロビジョニング処理の起動につながることがあります。これらは関連しますが別々のイベントです。通常のグループ手順外で付与された直接IAM bindingやメンバーシップも含め、該当処理がGoogle Cloudアクセスを削除することを確認します。IDを停止すれば新しいSSOセッションは開始できませんが、発行済みセッションや別途プロビジョニングされた認証情報には、それぞれ独自の有効期限や失効動作がある場合があります。オフボーディング手順に各アクセス経路を明記してください。

スクリプトには、狭いスコープ、自動化専用のサービスID、実行者を特定するログを備えた監査可能なAPIワークフローを使います。Admin SDK Directory APIとCloud Identity Groups APIは異なるディレクトリリソースを扱うため、変更対象を管理するAPIを選びます。グループメンバーシップを変更するスクリプトは対象グループを検証し、変更案を報告し、影響の大きい削除には承認境界を設けます。設定はレビュー済みのソース管理に置きますが、ユーザー秘密情報や復旧資格情報をリポジトリに保存しないでください。

このケースの競合する説明は、実際の退職一括処理、LDAPクエリエラー、GCDS設定変更です。人事では対象者が在職中で、監査記録に対応する退職イベントがないため、現時点の証拠は設定スコープの問題を示しています。正確なLDAPクエリとサンプル記録を確認するまでは暫定判断です。データ元の正本に関する証拠と宛先側の症状を分けることで、Google Adminでアカウントを手動削除するような、迅速でも損害を招く「修正」を避けられます。

:::warning よくある落とし穴
- **削除しきい値を設定せずにGCDSを実行すること。** 到達不能なLDAPコンテナがGCDSから空に見えると、Cloud Identity内のすべてのユーザーが一時停止されるおそれがあります。必ず安全制限を構成し、最初にシミュレーションモードでテストしてください。
- **日常のIAM作業に特権管理者アカウントを使用すること。** 特権管理者はSAML SSOをバイパスし、ドメインと組織のリンクに対する完全な制御権を保持します。ハードウェアセキュリティキーを適用した厳格な緊急用アカウントとして維持してください。
- **GCDSでパスワードを移行できると期待すること。** GCDSはユーザーオブジェクトとグループメンバーシップを同期しますが、Active Directoryのパスワードハッシュは同期しません。ユーザーをオンボーディングする前に、SAML SSOまたはPassword Syncを別途計画してください。
- **Google WorkspaceやネイティブのGoogleグループが必要な場合にWorkforce Identity Federationを使用すること。** Workforce Identity FederationはGoogle Cloud API、`gcloud`、Cloudコンソール用の認証情報のみを発行します。WorkspaceのメールボックスやCloud Identity管理対象グループはプロビジョニングしません。
- **企業ドメイン上で管理されていないコンシューマーアカウントを許可すること。** ドメイン検証とコンシューマーアカウントの移行を行わないと、エンジニアが会社のメールアドレスで個人アカウントを作成でき、オフボーディングやMFAポリシーを回避されてしまいます。
:::

:::exam-lens 試験のポイント
- Active DirectoryやLDAPからの一方向同期には**GCDS**を選択し、SAML SSOと組み合わせた自動化されたクラウドユーザーライフサイクル管理には**SCIM / IdPプロビジョニング**を選択する。
- **特権管理者はSAML SSOをバイパスする**ため、数を最小限に抑え、ハードウェア2SVキーで保護し、日常の管理業務から分離しなければならないことを覚えておく。
- ユーザーとグループをプログラムで管理するには、**Admin SDK Directory API**および**Cloud Identity Groups API**（セキュリティラベル付きグループを含む）を使用する。
- **Cloud Identity + SSO**と**Workforce Identity Federation**（外部ユーザーやマルチクラウドユーザー向けにCloud Identityアカウントの管理を不要にする）を区別する。
:::

## まとめ

- Cloud Identityは検証済みドメインに紐づく管理されたID境界を確立し、管理されていない個人アカウントを置き換えます。
- GCDSは、パスワードを同期せずにLDAPやActive Directoryからユーザーとグループを一方向同期します。
- 特権管理者アカウントはサードパーティSSOをバイパスするため、フィッシング耐性のあるMFAで保護された緊急用復旧アカウントに限定する必要があります。
- Admin SDK、Cloud Identity API、セキュリティグループによるプログラム的なユーザーおよびグループライフサイクルの自動化により、古いアクセス権限の残存を防ぎます。
- Workforce Identity Federationを使用すると、外部IdPユーザーはCloud Identityアカウントを作成せずにIAM経由でGoogle Cloudに直接アクセスできます。
