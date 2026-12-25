---
id: snowcsa-l-6.1
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-6.1]
lang: ja
title: "UI Policyでフォームの動作を制御する"
summary: "UI Policyで必須、読み取り専用、表示を制御し、再評価の限界を理解して、秘密情報をクライアント処理に置かないようにします。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-administration/t_CreateAUIPolicy.html
    title: "Using UI policies (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Conditions are built with the condition builder"]
  - url: https://www.servicenow.com/docs/r/api-reference/scripts/client-scripts.html
    title: "Client scripts (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["run JavaScript on the client"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief フォーム改善依頼: Incident Managementの責任者は、IncidentがNewまたはIn Progressの間、`resolution_code`と`resolution_notes`を非表示にし、担当者が`state`をResolvedへ変えた時点で両方を表示して必須にしたいと考えています。宣言型**UI Policy**と**UI Policy Actions**を設定し、クライアント側の再評価制限を確認し、APIやリスト編集にはサーバー側の強制ルールを組み合わせます。
:::

## UI PolicyとUI Policy Actionで宣言的にフォーム制御する

**UI Policy（`sys_ui_policy`）**はJavaScriptを書かずに、ブラウザーのフォーム上でフィールドや関連リストの動作を変えます。**Condition Builder**で条件（例:`State is Resolved`）を定義し、関連リストの**UI Policy Actions（`sys_ui_policy_action`）**で対象フィールドを制御します。必要に応じて**UI Policy Related List Actions**で関連リスト全体も表示/非表示にできます。

| UI Policy Action属性 | 値 | フォーム上の動作 |
|---|---|---|
| **Mandatory** | `True`、`False`、`Leave alone` | 送信前に入力を要求 |
| **Visible** | `True`、`False`、`Leave alone` | フォーム上の表示/非表示を切替 |
| **Read only** | `True`、`False`、`Leave alone` | 値は見せたままブラウザー上の編集を防止 |
| **Clear the field value** | checkbox（`true` / `false`） | Action発生時にフィールド値を空にする |

UI Policyヘッダーの5つの設定を慎重に行うと、一般的なフォーム不具合を防げます。

- **Reverse if false**: チェック時（既定）、条件がtrueからfalseへ変わるとActionを逆に戻します。Resolvedにすると`resolution_notes`が表示/必須になり、StateをIn Progressへ戻すと非表示/任意へ戻ります。否定条件用の2本目のPolicyは不要です。
- **On load**: チェックすると既存レコードのフォーム読込時に条件を評価します。以前にResolvedとなったチケットを開き直しても`resolution_notes`が表示/必須になります。
- **GlobalとView**: **Global**を有効にするとDefault、Workspace、Self Serviceなど全フォームViewへ適用されます。外す場合は特定の**View**に限定し、Service Deskだけに完了欄を見せてポータル利用者には簡素なフォームを表示できます。
- **Inherit**: `task`のような拡張可能な親テーブルで有効にすると`incident`、`problem`、`change_request`など子へ継承します。無効なら親テーブルのViewだけに適用します。
- **Run scriptsとUI Type**: **Run scripts**を選ぶと軽いメッセージ用の`Execute if true`と`Execute if false` client callback（`onCondition`）を使えます。**UI Type**（*Desktop*、*Mobile / Service Portal*、*All*）でClassic desktopだけかWorkspace、Portal、mobileにも適用するかを選びます。

フォーム設計の重要点として、UI Policy条件に使うフィールドはフォーム レイアウトに含めます。別ルールやSectionで隠れていてもブラウザーのフォームモデル（`g_form`）が評価できる状態にします。また、空のフィールドを`Mandatory = True`にしつつ`Visible = False`にすると、利用者には修正項目が見えないまま保存を妨げます。

## UI Policy、Data Policy、Client Scriptの違い

ルールが**どこで**動き、**どの経路**へ適用され、**何を**変えるかを区別します。

| 仕組み | 実行場所 | フォーム | List Editor / Import Set / REST API | 主な用途 |
|---|---|---|---|---|
| **UI Policy** | クライアント（browser） | 対応。コード不要 | **非対応** | フォームのMandatory、Visible、Read-only、値消去 |
| **Client Script** | クライアント（browser） | 対応。JavaScript | **非対応**（list cellの`onCellEdit`を除く） | 複雑なクライアント処理、alert、field message、選択肢の絞り込み |
| **Data Policy** | **サーバー**。任意でclientにも利用 | 任意（設定時） | **対応**。Import、web service、list edit、mobile | **Mandatory**と**Read-only**のデータ整合性。fieldを隠せない |
| **ACL** | **サーバー** | 対応 | **対応** | 行/列アクセスの本当のセキュリティ境界 |

**Data Policy（`sys_data_policy2`）**はList Editor、Import Set、Inbound REST/SOAP、server scriptでinsert/updateするとき、サーバー側でMandatoryとRead-onlyを強制します。UI Policyと違って`Visible`はなく、フォーム上のfieldを隠したり値を消去したりできません。Data Policyの**Use as UI Policy on client**を選ぶ（またはUI ActionでUI Policy/Data Policyを変換する）と、サーバーとブラウザー両方でMandatory/Read-onlyを適用できます。重複したルールを別々に維持せず同じ条件を統制できます。

## 再評価の制限とクライアント境界

UI Policy条件は**フォームを開いたとき**（`On load`）または**フォーム上のフィールドを変えたとき**だけブラウザーで評価されます。

1. **フォーム以外の更新はUI Policyを通らない**: List Editor、Import Set Transform Map、Table REST API、Flow/Business RuleからStateがResolvedへ変わっても、フォームはロードされずUI Policyは実行されません。Resolvedなら`resolution_code`と`resolution_notes`を必須にするなど、業務データを守る条件は**Data Policy**でサーバーに適用します。必要なら`Use as UI Policy on client`も有効にし、表示制御だけ別UI Policyにします。
2. **クライアント処理はセキュリティ境界ではない**: UI Policyの**Run scripts**で`g_form.showFieldMsg`を呼んだり、機密fieldを`Read only`や`Visible = false`にしても、REST APIや開発者ツールから読書きできる場合があります。機密性はサーバー側**ACL**で守ります。UI Policyは使いやすさとフォーム品質に使い、アクセス制御にはしません。

次の例は任意のUI Policy **Execute if true** scriptで、宣言型Actionに加えて利用者へ案内を表示します。

```javascript
// Optional UI Policy "Execute if true" client script for extra user guidance
function onCondition() {
  g_form.showFieldMsg('resolution_code', 'Select a resolution code before saving.', 'info');
}
```

TESTでフィールドが反応しない、ルールが競合する場合、推測せず標準の**Field Watcher**を使います。Classic UIでフィールド ラベルを右クリックして**Watch '<field>'**を選ぶか、**JavaScript Log and Field Watcher**を開きます。load/change時にその列の`mandatory`、`readOnly`、`display`を変えたUI Policy、Data Policy、Client ScriptとOrderを確認できます。**UI Type = All**ならClassic desktopだけでなくService Operations Workspace / Service Portalでも動作を確認し、desktop専用の設定が残っていないか調べます。

:::warning 複数UI PolicyのOrder競合
`incident`上の2つのUI Policyが同時にtrueとなり、同じfieldへ逆のAction（片方は`resolution_code`を必須、もう片方は任意）を適用する場合、**Order番号が大きい方が後に実行され、最終値になります**。Policyの範囲を整理し、**UI Type**がClassic、Workspace、Portalなど稼働中UIを含むことを確認します。予期しない挙動は**Field Watcher**で重複Actionを調べます。
:::

:::predict この隙間を説明してください。管理者はIncidentフォームで手動テストし、`State is Resolved`なら`resolution_code`を必須にするUI Policyを作りました。その後、外部監視ツールがTable REST APIから`resolution_code`を空のままIncidentをResolvedにしましたが、ServiceNowは受理しました。なぜUI PolicyはAPI呼び出しを止めなかったのですか。
**UI Policyはフォームを操作する利用者のブラウザー上でだけ実行されます。** REST API、Import Set、server scriptの更新では動きません。フォームとAPIの両方で`resolution_code`を必須にするにはサーバー側の**Data Policy**（またはbefore Business Rule）が必要です。
:::

:::exam-lens CSA UI Policyの確認点
- フォームで**Mandatory**、**Visible**、**Read-only**、**Clear value**を設定するだけなら、Client Scriptより先にCondition BuilderとUI Policy Actionsを使います。
- **Reverse if false**、**On load**、**Global / View**、**Inherit**、**UI Type**（`All`または`Desktop`）を意図して設定し、View違いや残留ロックを防ぎます。
- **UI Policyはフォーム上のclient側だけ**で動きます。API、Import、List Editにも適用する必須/Read-only制約は**Data Policy**でサーバーに強制し、必要ならclientにも反映します。
- フィールドを隠す/ロックするUI Policyを機密保護に使わず、**ACL**で守ります。
:::
