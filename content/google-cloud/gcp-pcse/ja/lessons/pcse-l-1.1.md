---
id: pcse-l-1.1
exam: gcp-pcse
lang: ja
title: "Cloud Identityの管理"
summary: "Cloud Identity、Google Cloud Directory Sync、サードパーティSSO、特権管理者保護、ユーザーライフサイクルの自動管理、Admin SDKスクリプト、Workforce Identity Federationを構成します。"
---

## シナリオ

ある大手銀行が、オンプレミスのActive Directoryドメインで管理されている従業員2,400人の地方金融機関を買収しました。セキュリティチームは、社内準備レビューからの4つの指摘事項を含む高優先度チケットを起票したところです。1つ目は、エンジニアがGoogle Cloudプロジェクトにアクセスするために、管理されていない個人のコンシューマーアカウントを作成していることです。2つ目は、Active Directoryからのオフボーディングを行ってもクラウドアクセスが削除されないため、退職した業務委託者3名が依然としてGoogle Cloud IAMバインディングに残っていることです。3つ目は、6名のエンジニアが日常業務のためにCloud Identityの特権管理者ロールを保持していることです。4つ目は、外部の監査法人が30名の監査人向けにGoogle Cloud Identityユーザーアカウントをプロビジョニングせずに一時的なコンソールアクセスを必要としていることです。これら4つの指摘事項をすべて解決するCloud Identityおよびフェデレーションアーキテクチャを設計する必要があります。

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

## よくある落とし穴

- **削除しきい値を設定せずにGCDSを実行すること。** 到達不能なLDAPコンテナがGCDSから空に見えると、Cloud Identity内のすべてのユーザーが一時停止されるおそれがあります。必ず安全制限を構成し、最初にシミュレーションモードでテストしてください。
- **日常のIAM作業に特権管理者アカウントを使用すること。** 特権管理者はSAML SSOをバイパスし、ドメインと組織のリンクに対する完全な制御権を保持します。ハードウェアセキュリティキーを適用した厳格な緊急用アカウントとして維持してください。
- **GCDSでパスワードを移行できると期待すること。** GCDSはユーザーオブジェクトとグループメンバーシップを同期しますが、Active Directoryのパスワードハッシュは同期しません。ユーザーをオンボーディングする前に、SAML SSOまたはPassword Syncを別途計画してください。
- **Google WorkspaceやネイティブのGoogleグループが必要な場合にWorkforce Identity Federationを使用すること。** Workforce Identity FederationはGoogle Cloud API、`gcloud`、Cloudコンソール用の認証情報のみを発行します。WorkspaceのメールボックスやCloud Identity管理対象グループはプロビジョニングしません。
- **企業ドメイン上で管理されていないコンシューマーアカウントを許可すること。** ドメイン検証とコンシューマーアカウントの移行を行わないと、エンジニアが会社のメールアドレスで個人アカウントを作成でき、オフボーディングやMFAポリシーを回避されてしまいます。

## 試験のポイント

- Active DirectoryやLDAPからの一方向同期には**GCDS**を選択し、SAML SSOと組み合わせた自動化されたクラウドユーザーライフサイクル管理には**SCIM / IdPプロビジョニング**を選択する。
- **特権管理者はSAML SSOをバイパスする**ため、数を最小限に抑え、ハードウェア2SVキーで保護し、日常の管理業務から分離しなければならないことを覚えておく。
- ユーザーとグループをプログラムで管理するには、**Admin SDK Directory API**および**Cloud Identity Groups API**（セキュリティラベル付きグループを含む）を使用する。
- **Cloud Identity + SSO**と**Workforce Identity Federation**（外部ユーザーやマルチクラウドユーザー向けにCloud Identityアカウントの管理を不要にする）を区別する。

## まとめ

- Cloud Identityは検証済みドメインに紐づく管理されたID境界を確立し、管理されていない個人アカウントを置き換えます。
- GCDSは、パスワードを同期せずにLDAPやActive Directoryからユーザーとグループを一方向同期します。
- 特権管理者アカウントはサードパーティSSOをバイパスするため、フィッシング耐性のあるMFAで保護された緊急用復旧アカウントに限定する必要があります。
- Admin SDK、Cloud Identity API、セキュリティグループによるプログラム的なユーザーおよびグループライフサイクルの自動化により、古いアクセス権限の残存を防ぎます。
- Workforce Identity Federationを使用すると、外部IdPユーザーはCloud Identityアカウントを作成せずにIAM経由でGoogle Cloudに直接アクセスできます。
