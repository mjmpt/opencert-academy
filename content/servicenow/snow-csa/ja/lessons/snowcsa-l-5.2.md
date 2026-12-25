---
id: snowcsa-l-5.2
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-5.2]
lang: ja
title: "ロール、グループ、ユーザーによるアクセス制御"
summary: "グループ経由または直接のロール付与を理解し、最小権限を保ち、対象ユーザーとして確認します。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-administration/user-administration/ua-creating-roles.html
    title: "Managing roles (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["create and configure roles that grant specific permissions"]
  - url: https://www.servicenow.com/docs/r/platform-administration/user-administration/t_AssignRoleToGroup.html
    title: "Assign a group role (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["User Administration > Groups"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief アクセス障害: 新しく配属されたService Desk担当者にはIncidentモジュールがナビゲーションに表示されません。2週間前に契約終了した委託先のアカウントはactiveのままで、直接付与された`itil`を保持しています。ACLを変える前に、ユーザー状態、グループ所属、継承ロール、利用者としての確認の順に調べます。
:::

## Users、Groups、Rolesのアクセス関係

ServiceNowでは、誰かを表すUser、業務チームやキューを表すGroup、権限をまとめるRoleを分けます。

1. **User（`sys_user`）**は個人やサービス アカウントです。`active`、`locked_out`、`web_service_access_only`、`user_name`、`department`、`location`、`manager`などを持ちます。特別なfulfiller権限がない社内ユーザーには構成に応じて`snc_internal`、外部ポータル利用者には`snc_external`が使われます。
2. **Group（`sys_user_group`）**は`Service Desk`、`Network Operations`、`CAB Approval`などのチーム、承認グループ、作業キューです。親グループを設定すると地域チームが共通ロールを継承しながら、別のチケット キューを保てます。**Group Types**はReference Qualifierで使い、承認専用グループをIncidentのAssignment Group候補から除外できます。
3. **Role（`sys_user_role`）**はApplication Menu、Module、UI Action、ACLなどで評価される名前付き権限です。**ロール包含**（`sys_user_role_contains`）では親ロールに含まれる子ロールも付与できます。

権限の由来は関係テーブルから追えます。`sys_user_grmember`はグループ所属、`sys_group_has_role`はグループのロール、`sys_user_has_role`はユーザーが持つロールを記録します。`Inherited`と`Granted by`を見て、グループや親ロールからの継承か、直接付与かを判別します。

## ロールはグループへ、ユーザーはグループへ

**User Administration > Groups**でグループを開き、**Roles**関連リストから必要なロールを付与します。続いて**Group Members**にユーザーを加えます。

| 方式 | 運用とリスク | 使いどころ |
|---|---|---|
| **グループ経由** | メンバー追加でロールを継承し、削除で継承権限を取り消す。参加、異動、退職を監査しやすい | 運用チームの標準 |
| **ユーザーへ直接付与** | 各`sys_user`で個別に付与、削除。異動時に残りやすい | 理由と期限を記録した例外 |
| **ロール包含** | 親ロールが子ロールをまとめる。親を広げると全保持者の権限も増える | 標準ロール再利用時。独自包含はレビューする |
| **アカウント フラグ** | ロール評価前にログイン可否を制御する | ログイン調査、退職処理で最初に確認 |

標準ロールの包含を安易に変えないでください。`itil`に特権ロールを入れると企業全体のITILグループに影響します。必要なら`Problem Coordinators`のような専用グループに狭い権限を割り当てます。サービス アカウントに`web_service_access_only = true`を設定すればREST/SOAP経由に限定し、対話型ブラウザー セッションを防げます。

## アクセス障害を順番に診断する

メニューやレコードが見えないとき、ACLやナビゲーション設定を先に変えずアカウントの基礎状態を確認します。

```javascript
// Step 1: Verify user account state before auditing roles or ACLs
var usr = new GlideRecord('sys_user');
usr.addQuery('user_name', 'starter.jones');
usr.query();
if (usr.next()) {
  gs.info('User=' + usr.getValue('user_name') +
    ' active=' + usr.getValue('active') +
    ' locked_out=' + usr.getValue('locked_out'));
}
```

`active=true`、`locked_out=false`を確認します。人のアカウントでは`web_service_access_only=false`も確認します。次に以下を調べます。

1. **Groups**（`sys_user_grmember`）で正しいチームに所属しているか確認します。似た名前の配布リストや承認グループと混同しません。
2. グループの**Roles**（`sys_group_has_role`）とユーザーの**Roles**（`sys_user_has_role`）で`itil`や包含ロールを調べます。`Inherited = true`と`Granted by`が意図したグループを示すか確認します。
3. **Application Menu**と**Module**のロール要件（`sys_app_application`、`sys_app_module`）を確認します。Incident行をACLで読めても、メニューに`itil`が必要でユーザーがrequester用のロールしか持たないならナビゲーションには出ません。
4. SSO、LDAP、SCIMで同期されるアカウントなら、権威あるディレクトリまたはTransform Mapを直します。ローカルの`sys_user`だけ直しても夜間同期で戻ることがあります。
5. 退職した委託先は`active = false`、`locked_out = true`にし、グループ所属を外し、直接ロール（`Inherited = false`）を削除します。未完了タスクも再割り当てします。

## Impersonationで実効アクセスを証明する

管理者としてロール一覧を見るだけでは実際に作業できる証明になりません。ポリシーが許す場合、サブプロダクション`TEST`で**Impersonate User**（`admin`または委任された`impersonator`が利用）を使います。対象ユーザーに必要なメニューやWorkspaceが見えるか確認し、テストIncidentの作成、`short_description`編集、`work_notes`追加など実作業を行います。不要な管理モジュールが見えないことも確認します。すぐに**End Impersonation**し、対象ユーザーID、インスタンス、結果をチケットに記録します。

Impersonationの開始と終了は監査用システム ログに残ります。`security_admin`昇格や外部SSOリダイレクトの確認には使えません。既に認証されたプラットフォーム セッション内でユーザーを切り替えるだけで、SAML/OIDCのハンドシェイクを試さないためです。

:::warning ロール増殖とライセンス
部署ごとに似た独自ロールを複製すると監査しにくくなります。ロールはSubscription Managementのfulfiller資格に結び付くため、想定外のライセンス消費にもつながります。`itil`、`knowledge`、`catalog_admin`など標準ロールをグループ単位で再利用します。グループからロールを外しても、別グループまたは直接付与で持つユーザーには残ります。直接付与はグループ退職処理を迂回します。
:::

:::predict 担当者が`Service Desk`グループ経由で`itil`を持ち、同じロールを`sys_user`にも直接付与されています。異動時にグループ所属を削除すると、`itil`アクセスはなくなりますか。
**なくなりません。** グループ削除で取り消されるのは`Inherited = true`の継承付与です。直接付与（`Inherited = false`）は個別に削除するまで有効です。
:::

:::exam-lens CSA User Administrationの確認点
- **User Administration > Groups > Roles**でロールをグループへ割り当て、ユーザーをグループへ加えます。直接ロールは理由と期限を記録した例外に限ります。
- グループやACLより先に、`sys_user`の`active`、`locked_out`、`web_service_access_only`を確認します。
- `sys_user_grmember`、`sys_group_has_role`、`sys_user_has_role`、`Inherited`、`Granted by`、ロール包含の違いを理解します。
- 管理者ビューだけで判断せず、サブプロダクションでImpersonateし、対象作業を完了して権限を確認します。
:::
