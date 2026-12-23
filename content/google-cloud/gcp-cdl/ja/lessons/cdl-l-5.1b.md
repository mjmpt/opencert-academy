---
id: cdl-l-5.1b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-5.1]
lang: ja
title: "ID とセキュリティ運用: 認証、認可、監査、IAM、SecOps の用語"
summary: "認証、認可、監査がどう違うか、多要素認証と2段階認証がどう機能するか、IAM が最小権限をどう付与するか、そしてセキュリティ態勢、脅威インテリジェンス、脅威への対応というセキュリティ運用の用語を説明します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/iam/docs/overview
    title: "IAM overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["IAM", "role", "principal"]
  - url: https://cloud.google.com/iam/docs/using-iam-securely
    title: "Use IAM securely (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["least privilege"]
  - url: https://cloud.google.com/logging/docs/audit
    title: "Cloud Audit Logs overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Audit Logs", "Admin Activity"]
  - url: https://cloud.google.com/learn/what-is-zero-trust
    title: "What is zero trust security? (Google Cloud)"
    checked: 2026-11-24
    expect: ["zero trust"]
  - url: https://services.google.com/fh/files/misc/cloud_digital_leader_exam_guide_english.pdf
    title: "Cloud Digital Leader certification exam guide (Google Cloud, launched 2026-08-12)"
    checked: 2026-11-24
  - url: https://docs.cloud.google.com/policy-intelligence/docs/troubleshoot-access
    title: "Troubleshoot IAM permissions (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["Policy Troubleshooter", "Access state", "Deny rules"]
  - url: https://cloud.google.com/sql/docs/mysql/audit-logging
    title: "Cloud SQL for MySQL audit logging (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["cloudsql.backupRuns.delete", "Admin activity"]
  - url: https://cloud.google.com/iap/docs/concepts-overview
    title: "Identity-Aware Proxy overview (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["Context-aware access"]
  - url: https://cloud.google.com/sql/docs/postgres/pg-audit
    title: "Audit for PostgreSQL using pgAudit (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["pgaudit.log", "Data Access audit logs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 3つの監査指摘: Ownerが12人、元契約者が残存、削除記録なし
外部監査人がソフトウェア会社のGoogle Cloud環境を調査し、重大な指摘を3つ出しました。本番環境では、12人のエンジニアが便宜上、広範な**Owner**ロールを持っています。退職した契約社員2人のログイン認証情報も有効なままでした。さらに、前月に重要なデータベースのバックアップを削除した人物を特定できません。CISOは、**認証**、**認可**、**監査**の3本柱をまとめて是正するチケットを起票します。
:::

## 認証、認可、監査を比較する

| セキュリティの柱 | 核心となる問い | Google Cloudの仕組み |
|---|---|---|
| **Authentication** | あなたは誰か | Google IDへのsign-in、**MFA / 2-step verification（2SV）**、FIDO2 security key |
| **Authorization** | 何を実行できるか | リソース上でプリンシパルをロールへ結び付ける**Cloud IAM** allow / deny ポリシー |
| **Auditing** | 実際に何をしたか | **Cloud Audit Logs**（Admin Activity、Data Access、System Event、Policy Denied） |

**Authentication**は、異なる種類の要素（知っているもの、持っているもの、本人の特徴）を組み合わせた**multi-factor authentication（MFA）**でIDを証明します。Googleは2段階認証を**2-step verification（2SV）**と呼びます。hardware security keyはadminのphishing対策として強力です。

**Authorization**は**Identity and Access Management（IAM）**の3要素で行います。**principal**はuser、group、service account、**role**はpermissionの集合、**resource**はorganization、folder、project、bucket、tableなどです。hierarchyの上位resourceに設定したpolicy bindingは下位へ継承されます。

| IAM ロールの種類 | 例 | 本番での推奨 |
|---|---|---|
| **Basic ロール** | `Owner`、`Editor`、`Viewer` | 広すぎるため通常は避け、Ownerはbreak-glass用に限定 |
| **Predefined ロール** | `Cloud SQL Client`、`Storage Object Viewer` | Google管理。least privilegeの既定候補 |
| **Custom ロール** | 選択した権限だけを含む | predefined ロールでも広すぎる場合に限定利用 |

個人ではなく**group**へroleを付けると、四半期のaccess reviewが簡潔になります。groupから外せば、継承された権限をまとめて回収できます。

### Policy TroubleshooterでIAMのアクセス判断を読む

病院の監査チケットではPolicy Troubleshooterを開きます。Manualを選び、principal、resourceの完全名、permissionを入力してCheck accessを実行します。以下のGoogle公式screenshotは別々の例です。access判断と、その根拠となるruleを記録します。

```oca-walkthrough
{
  "id": "cdl-l-5-1b-iam-troubleshooter",
  "mode": "screen",
  "platform": "Google Cloud console: Policy Troubleshooter",
  "title": "Policy TroubleshooterでIAM access判断を読む",
  "trademark": "Google提供のcaptureを教育目的のscreenshot guidanceに従い無改変で掲載しています。highlightは別に描画されています。Google CloudはGoogle LLCの商標です。",
  "steps": [
    {
      "label": "Tell me moreを開く",
      "img": "/static/course/gcp-cdl/iam-access-state.webp",
      "alt": "Tell me moreを開く",
      "hotspots": [
        { "x": 78.68217054, "y": 58.68544601, "w": 12.1124031, "h": 15.02347418 }
      ],
      "note": "この例ではprincipal access boundaryがaccessを禁止しています。緑色のDeny評価はdeny policyがrequestを妨げていないことを示します。それでも最終OutcomeはCannot accessです。"
    },
    {
      "label": "最初の行のSee deny ruleを開く",
      "img": "/static/course/gcp-cdl/iam-deny-rules.webp",
      "alt": "最初の行のSee deny ruleを開く",
      "hotspots": [
        { "x": 81.96125908, "y": 48.97435897, "w": 12.34866828, "h": 6.92307692 }
      ],
      "note": "別の例では、最初の行に明示的denyがあります。該当ruleを開き、principalとpermissionを確認します。Unknown行は、そのruleを評価する証拠が不足していることを示します。"
    }
  ]
}
```

チケットにはprincipal、resource、permission、timestampを記録します。backup調査ではCloud Audit Logsから実際の操作も確認します。Logs ExplorerでCloud SQL backup deletion methodを絞り込むread-only queryは次のとおりです。

```text
log_id("cloudaudit.googleapis.com/activity")
protoPayload.methodName="cloudsql.backupRuns.delete"
```

Google提供画像は教育目的のscreenshot guidanceに従い無改変で掲載しています。highlightは別に描画されています（[Policy Troubleshooter 文書](https://docs.cloud.google.com/policy-intelligence/docs/troubleshoot-access)、[Google screenshot guidance](https://about.google/brand-resource-center/guidance/)）。

## Cloud Audit Logs、zero trust、SecOpsの基本用語

**Cloud Audit Logs**はCloud Logging内に操作の可視性を作ります。

- **Admin Activity ログ**: 設定変更やIAM ポリシー編集。常時有効です。
- **Data Access ログ**: 対応サービス / methodのreadとwrite。BigQueryでは既定で有効ですが、多くのサービスでは明示的に有効化します。
- **System Event ログ**: VM live migrationなどGoogleによる自動保守操作です。
- **Policy Denied ログ**: IAM deny ruleやOrganization Policyが拒否したrequestを記録します。

**Zero trust**はIDとcontextに基づいてアクセスを判断します。**Identity-Aware Proxy（IAP）**は保護対象appへのアクセスを認可し、構成したcontext-aware ポリシーを適用できます。

SecOpsの用語は3つです。**Security posture**は設定とriskの全体状態で、Security Command Centerで追跡します。**Threat intelligence**は攻撃者のTTPやIOCに関する実行可能な情報です。**Threat response**は調査、封じ込め、eradication、復旧、教訓の記録を含む協調作業です。

## groupを使ったIAM管理とservice accountを運用する

人数が増えると個別accessの管理は難しくなります。社内のID providerと同期したgroupへCloud IAM roleを付与します。

- **新人の受け入れを速める**: 新人を `group:eng-prod-viewers` に追加すると、承認済みの基本権限を対象projectへ適用できます。
- **チーム異動を安全にする**: group membershipを切り替え、以前のfolderに権限が残るprivilege creepを防ぎます。
- **退職時の権限回収を確実にする**: 社内accountを無効化し、IDとgroupの変更が反映されるとconsole login、CLI token、継承permissionを回収できます。
- **access reviewを簡潔にする**: managerは数百のproject bindingでなく、group membershipを四半期ごとに確認します。

人が使わない**service account**も同様に守ります。各app、Cloud Run service、Dataflow jobに専用のleast-privilege service accountを割り当て、権限の広いdefault compute service accountを使い回しません。開発者のlaptopやCI serverへ長期間有効なJSON private keyをdownloadせず、短期間だけ使えるworkload identity federation tokenを優先します。

## Cloud Audit Logsで迅速に調査する

インシデントやcompliance audit時にCloud Audit Logsで推測を減らします。

- **Admin Activity**は追加設定なしで常時有効で、VM作成、IAM ポリシー編集、firewall変更、バックアップ削除などを記録します。
- **Data Access**はCloud Storage object readなどを記録しますが、サービス設定に従います。Cloud SQL for PostgreSQLのSQL statementを監査する場合はpgAuditを構成し、必要なData Access categoryを有効化します。サービスのadministrative audit ログだけでは全SQL クエリを列挙しません。
- **Policy Denied**はIAM deny ポリシーやVPC Service Controlsに拒否された誤設定script、lateral movement probeの調査に役立ちます。
- **System Event**はGoogleのroutine infrastructure maintenanceを示し、root-cause 確認で提供側 イベントとcustomer changeを区別できます。

## BeyondCorpとIAPでzero trustを実現する

IAPで病院のHTTP appを守ると、IAPはrequesting identityを確認し、そのappに対するIAM policyを評価します。deviceとlocationの要件は、構成したcontext-aware access levelに基づきます。利用者が意図した経路だけを通るようappとnetworkを設定します。IAPはbackend databaseへのSQL権限を自動付与しません。appの公開面を守るaccess proxyです。

## security postureの指標を経営層へ示す

月次の3つの指標でIAMの状態を経営層に示します。本番のactive **basic role（`Owner` / `Editor`）binding数**はbreak-glass以外ゼロ、**2SVまたはsecurity keyで保護された人のaccount率**は100%、**退職contractorのaccessを取り消すまでの日数**はゼロを目標にします。四半期ごとのSecurity Command Center posture snapshotと組み合わせ、改善を測定可能にします。

incident対応の準備として、少なくとも2人のsenior engineerがCloud Audit Logs（Admin Activity、Data Access、Policy Denied）を時間制限付きで検索する訓練をします。「誰が、どのIPから、いつIAM bindingを変更したか」に5分以内に答えられれば、incident ticketへ有用な監査証拠を残せます。phishing-resistant認証の訓練と、年2回のbreak-glass testも行います。

## 3つの監査指摘を解消する

```text
指摘1（本番にOwnerが12人）:
  個人のrole / Owner bindingを削除
  group:eng-prod-viewers -> roles/cloudsql.viewerをbinding
  group:eng-oncall -> 必要最小限のCloud SQL / Run predefined roleをbinding
  break-glass Owner accountを1つだけFIDO2 security keyで保護し、使用をalert

指摘2（元contractor accountが有効）:
  退職accountを直ちに無効化し、HRの退職手続きとgroup削除を連携
  組織全体に2-step verificationを強制

指摘3（backup削除の記録がない）:
  Admin Activity logをquery -> 2分未満でprincipal、IP、timestampを特定
  production databaseでData Access audit logを有効化し、四半期ごとにaccess確認
```

`roles/cloudsql.viewer`はCloud SQLのリソース情報を参照するための読み取り専用roleです。instanceや設定は見られますが、databaseへのSQL loginやtable内のrowを読むpermissionは与えません。Cloud SQL Viewerには `cloudsql.instances.login` も `cloudsql.instances.connect` も含まれません。SQL接続とdatabase内の権限は別に設計します（[Cloud SQL IAM roleの権限](https://docs.cloud.google.com/iam/docs/roles-permissions/cloudsql)）。

:::predict エンジニアが「2SVを通過したのに、なぜCloud SQLがdelete requestを拒否したのですか」と尋ねました。どう説明しますか？
**Authentication**はサインインした人物を確認するだけです。principalに必要なdelete permissionを持つIAM roleがなければ、**認可**によって操作は拒否されます。least privilegeはこの境界を意図したものです。
:::

:::warning 本番でbasic ロールや個人単位のIAM bindingを割り当てない
個人へ `Owner` / `Editor` を付けるとorphaned privilegeとaudit failureを招きます。**predefinedまたはcustom ロール**を**グループ**へ必要最小限でbindingし、**2SV**を強制します。regulated データ storeではData Access ログの必要性も確認します。
:::

:::exam-lens cdl-5.1bで問われること
**認証**、**認可**、**監査**を区別します。IAMの**プリンシパル、basic / predefined / custom ロール、リソース**、least privilege、zero trust（BeyondCorp / IAP）、4種類のCloud Audit Logs、posture、脅威 intelligence、脅威 応答を説明します。
:::
