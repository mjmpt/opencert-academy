---
id: snowcsa-l-5.5
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-5.5]
lang: ja
title: "Security Centerと共同責任モデルを適用する"
summary: "Security Centerのハードニング指針を使い、迅速にパッチを適用し、顧客とServiceNowの責務を分けます。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-security/security-center/sec-center-v2.html
    title: "Security Center (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["tools that help your organization maintain the security of your ServiceNow"]
  - url: https://www.servicenow.com/docs/r/platform-security/security-center/best-practices.html
    title: "General security guidelines (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Shared Responsibility Model defines the partnership"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief セキュリティ監査でServiceNow環境に3つの課題が見つかりました。標準ハードニング設定が未変更、本番がセキュリティ パッチを2回分遅延、管理者3人が共通の`sn_admin_ops`アカウントを利用しています。サブプロダクションでSecurity Centerのハードニング確認を行い、共有アカウントを廃止し、パッチを計画し、Shared Responsibility Modelに沿って所有者を明確にします。
:::

## ServiceNow Security Centerでセキュリティ状況を一元確認する

**ServiceNow Security Center**は、セキュリティ姿勢、構成ハードニング、コンプライアンス スコア、リスク指標を管理画面にまとめます。何百もの`sys_properties`を手作業で探したり、監査直前に個別バックグラウンド クエリを実行したりする代わりに、継続的に統制できます。

- **Security Hardening**: 認証、セッション、添付ファイル、スクリプト サンドボックス、ログの設定を推奨ベースラインと比較します。各チェックは理由、現在値と推奨値、変更時の動作影響を示します。
- **Security ScannerとCompliance Metrics**: 過剰な`admin`ロール、90日ログインしていない休眠アカウント、空または広すぎるACL、暗号化されていない統合エンドポイント、無効化された監査ログなどを継続監視します。
- **Security InsightsとPosture Trends**: サブプロダクションと本番でハードニング スコアの推移を追い、セキュリティ統制チームに測定可能な証拠を示します。

### 顧客側で影響の大きいハードニング領域

サブプロダクションの`DEV`または`TEST`でSecurity Centerの指摘を整理するとき、一般的な侵入経路を閉じる次の制御を優先します。

1. **AuthenticationとSession Controls**: 人のユーザーにはSAML 2.0またはOIDCの企業SSO、ローカル非常用管理者にはMFAを適用します。アイドル タイムアウト（`glide.ui.session_timeout`）を調整し、API統合アカウントには`web_service_access_only = true`を設定して対話UIへのログインを防ぎます。
2. **AttachmentとFile Upload制限**: 許可拡張子を絞り、MIME型（`glide.security.file.mime_type.validation`）を検証し、サイズ上限を設定します。社員やポータル利用者が実行スクリプトや過大なペイロードを添付できないようにします。
3. **NetworkとIntegrationの統制**: 方針に応じてIP Address Access Control（`sys_ip_access`）で許可範囲を設定します。受信REST統合では共有Basic AuthよりOAuth 2.0または相互TLSを使い、CORSを承認済みドメインに制限します。
4. **High Security SettingsとScript Guardrails**: `security_admin`による昇格と既定拒否ACLを有効に保ち、`Client callable` Script IncludeのACLを確認します。未検証の`GlideEvaluator`、`eval()`など危険なパターンを独自Global Scriptから除きます。

ハードニング変更はまず**DEV/TEST**で実施します。Change Requestに変更前後の`sys_properties`値を記録し、影響する統合やポータルWidgetを動かして検証します。合格後に昇格します。所有者のない指摘は監査で繰り返されます。高優先度のSecurity Center alertを担当者と期限付きの修復チケットにします。

## Shared Responsibility Modelで役割を分ける

クラウドSaaSのセキュリティは共同運用です。顧客が独自テーブルや社内ユーザーの無効化をServiceNow任せだと思う、またはServiceNowのパッチが顧客の変更計画なしに自動本番適用されると思うと、監査で責任の空白が生じます。

| セキュリティ領域 | 顧客の責任 | ServiceNowの責任 |
|---|---|---|
| **Instance securityとhardening** | ACL、ロール、Security Center設定、IPアクセス、暗号化を構成 | プラットフォーム制御、ハードニング ツール、指針を提供 |
| **Identityとaccess management** | 名前付きユーザーの追加/削除、SSO/MFA、グループ監査、共有管理者の廃止 | 認証フレームワークとIDサービスを運用 |
| **Patchingとupgrades** | 計画し、サブプロダクションでカスタマイズをテストし、迅速に適用 | セキュリティ パッチとプラットフォーム リリースを開発、公開、サポート |
| **Data governance** | データ分類、保持、サードパーティ統合、エクスポート保護 | プラットフォーム基盤、物理データセンター、クラウド ホスト層を保護 |

境界は明確です。**ServiceNowはプラットフォーム層を保護しセキュリティ ツールを提供**します。**顧客はインスタンス内の設定を所有**します。Role、Group、ACL、Catalog User Criteria、Script Include、API secret、IP allowlist、パッチ適用計画が含まれます。緊急パッチが公開されても、顧客がDEV、TEST、本番への適用を数か月延期すれば、既知の脆弱性にさらされ続けます。

## パッチ周期と共有管理者の廃止

1. **追跡可能な周期で迅速にパッチ**: 未適用インスタンスはServiceNowが修正済みの問題にも脆弱です。DEV、TEST、本番のfamily release、patch番号、hotfix状態を正確に管理します。**Upgrade Center**またはUpgrade Monitorでスキップされたカスタマイズを調べ、**Automated Test Framework（ATF）**回帰試験と合わせます。サブプロダクション確認を短縮し、定例保守時間に本番へ適用します。
2. **名前付きアカウントのみ**: `sn_admin_ops`のような共有管理者は`sys_updated_by`、`sys_audit`、system logで誰がACLを変え、認証設定を無効化し、HR情報を出力したか証明できなくします。共有アカウントをロックし非アクティブ（`active = false`、`locked_out = true`）にします。企業SSO/MFAに結び付いた個人管理者アカウントを作り、管理グループ経由で権限を管理し、ACLやセキュリティ設定変更には`security_admin`昇格を要求します。非人間サービス アカウントの秘密情報は承認済みの仕組みで更新します。

```text
監査修復の証拠サマリー:
- TESTでSecurity Centerベースライン スキャンを実施: 顧客管理のハードニング設定6件を修復済み
- 変更前後のsys_properties値と回帰試験メモをCHG0041208に記録済み
- 共有アカウントsn_admin_opsをロックして無効化済み。名前付き管理者3人をグループ ロール経由で登録済み
- パッチ日程を承認済み: DEV (Mon)、TEST (Wed)、PROD保守時間 (Sat 02:00 UTC)
```

この例では修正ごとに確認できる変更証跡をそろえています。Change Request番号`CHG0041208`、昇格前の設定値と回帰試験、名前付きアカウントへの移行、DEV -> TEST -> PRODの順序と保守日程が含まれます。構造化された証拠は一度きりの掃除ではなく、継続的な運用統制を示します。

### 暗号化、証明書、定期レビュー

顧客データの統制はログインとパッチだけでは終わりません。SSO SAML IdP、MID Server相互TLS、送信REST統合の**証明書期限**を管理し、規制対象のHR/財務フィールドには**Platform Encryption**や列マスキングを適用します。機密テーブルの**read/export監査**（`sys_export_history`、添付アクセスログ）も有効にします。年次外部監査まで待たず、新規Storeアプリ、追加ロール、緩和されたIP規則を検出できるよう、パッチ予定と併せてSecurity Centerの月次レビューを設定します。

:::warning ハードニング変更で既存統合が動かなくなる場合がある
添付MIME型制限、TLS/認証要件、旧Basic Authの停止、cross-scope権限の強化は実行時の動作を変えます。まず複製したサブプロダクションで設定し、既存の受信統合、MID Server connector、Service Portal Widgetを検証してから本番へ進めます。
:::

:::predict 共同責任の境界を判断してください。監査で広すぎるテーブルACLにより一般社員が機密の独自給与レコードを読めると分かりました。プラットフォーム所有者は「ホストされた顧客テーブルの保護はServiceNowの責任」と主張しています。正しいですか。
**いいえ。** ServiceNowは基盤を保護しACLやSecurity Centerのツールを提供しますが、インスタンス内のロール、ACL、データアクセス構成は**顧客の責任**です。
:::

:::exam-lens CSA Security Centerと共同責任の確認点
- **ServiceNow Security Center**は**Security Hardening**、**Security Scanner**指摘、インスタンス間のコンプライアンス状況を集約します。
- **Shared Responsibility Model**では顧客が名前付きユーザー、グループ、ロール、ACL、ハードニング、IP/APIルール、独自スクリプト、パッチの計画と試験を所有します。ServiceNowは物理データセンター、基盤、セキュリティ パッチ/制御の提供を担当します。
- ハードニング変更は**サブプロダクションで先に**適用、回帰試験し、変更前後の値を記録します。
- DEV -> TEST -> PRODの追跡可能な周期でパッチを適用し、共有管理者を廃止して`sys_audit`の帰属を保ちます。
:::
