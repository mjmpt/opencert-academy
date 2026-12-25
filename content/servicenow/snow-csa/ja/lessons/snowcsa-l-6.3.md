---
id: snowcsa-l-6.3
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-6.3]
lang: ja
title: "clientとserverのscript基礎を適用する"
summary: "安全なclient/server JavaScriptを書き、Glide APIを正しく使い、taskに合う実行環境を選びます。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/api-reference/scripts/scripting-landing.html
    title: "Scripting (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["scripting"]
  - url: https://www.servicenow.com/docs/r/api-reference/c_GlideFormAPI.html
    title: "GlideForm g_form client API (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["GlideForm"]
  - url: https://www.servicenow.com/docs/r/api-reference/scripts/client-scripts.html
    title: "Client scripts (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["run JavaScript on the client"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief コードレビューの仕分け: 2つの独自scriptがUATで失敗しました。1つ目はClient Scriptから`GlideRecord`で`cmdb_ci`を同期queryし、担当者のbrowserを止めます。2つ目はBefore Business Ruleから`g_form.setVisible('work_notes', false)`を呼び、保存時に`ReferenceError`になります。共通原因は**client-side**と**server-side**のGlide APIを混ぜたことです。
:::

## script作業をClientとServerへ分ける

JavaScriptを書く前に、**対話フォームのbrowser**を制御するのか、**server-sideのDB recordや検証**を扱うのか分類します。Client codeはロード済みDOMフォームをbrowser内で操作し、server codeはServiceNow application nodeで動いてDB tableやsystem serviceへアクセスします。

| 実行環境 | どこで動くか | 起動種別 | API | 用途と制限 |
|---|---|---|---|---|
| **Client-side** | userのweb browser | Client Script（`onLoad`、`onChange`、`onSubmit`、`onCellEdit`）、UI Policy script | `g_form`、`g_user`、`GlideAjax` | 即時field案内、message、表示切替、動的必須。直接DB検索やsecurity enforcementは不可 |
| **Server-side** | ServiceNow application node | Business Rule、Script Include、Scheduled Job、Flow script action | `GlideRecord`、`GlideAggregate`、`gs`、`current`、`previous` | table読書き、保存前検証、business rule。`g_form`や`alert()`は不可 |

Clientの**`g_form`（`GlideForm`）**には`getValue()`、`setValue()`、`setMandatory()`、`setReadOnly()`、`setVisible()`（空白を残す）、`setDisplay()`（空白を畳む）、`addOption()`、`removeOption()`、`showFieldMsg()`があります。Referenceを設定するとき`g_form.setValue('caller_id', userId, userName)`のように`sys_id`とdisplay nameを渡せば、表示名の追加検索を避けられます。**`g_user`（`GlideUser`）**は`userID`、`userName`、`hasRole('itil')`を提供します。`hasRole`はadminにもtrueですが、`hasRoleExactly`はadmin overrideなしで厳密に見ます。どちらもUI便宜でありアクセス制御ではありません。

browser上でcallerのVIP SLA tierやactive asset件数などserver値が必要でも、同期`GlideRecord`や`getXMLWait()`は使いません。browser UI threadを止め、Service PortalやNext Experience workspaceでも失敗します。**Client-callable Script Include**（`AbstractAjaxProcessor`継承）への非同期**`GlideAjax`**（`getXMLAnswer(callback)`、`getXML(callback)`）を使うか、フォーム読込時に**Display Business Rule**から読み取りcontextを`g_scratchpad`へ入れます。

## onChange Client Scriptを直す演習

`priority`が`1`（Critical）になったbrowser formで、`g_form.setMandatory`により`assignment_group`を必須にし、`g_form.showFieldMsg`でinline warningを出します。server専用API（`GlideRecord`、`gs`）はbrowser codeに入れません。

```oca-lab
{
  "id": "snowcsa-l-6-3-client-onchange",
  "type": "code",
  "lang": "javascript",
  "file": "priority_onchange_client.js",
  "title": "GlideForm (g_form)を使うclient-side onChange script",
  "prompt": "onChange(control, oldValue, newValue, isLoading)を完成。(1) isLoading || newValue === ''なら早期return。(2) newValue == '1'ならg_form.setMandatory('assignment_group', true)とg_form.showFieldMsg('assignment_group', 'Critical incidents require an assignment group.', 'error')を呼ぶ。(3) client codeでGlideRecordやgs.infoを呼ばない。",
  "trademark": "Simulated ServiceNow GlideForm client script exercise. ServiceNow is a proprietary product and trademark of ServiceNow, Inc. OpenCert Academy is not affiliated with or endorsed by ServiceNow, Inc.",
  "starter": "function onChange(control, oldValue, newValue, isLoading) {\n  if (isLoading || newValue === '') {\n    return;\n  }\n  // TODO: when newValue == '1', make assignment_group mandatory and show a field message\n\n}",
  "hint": "if (newValue == '1') { g_form.setMandatory('assignment_group', true); g_form.showFieldMsg('assignment_group', 'Critical incidents require an assignment group.', 'error'); }",
  "tests": [
    {
      "name": "Priority 1（newValue == '1'）を判定する",
      "mustMatch": "newValue\\s*===?\\s*['\"]?1['\"]?",
      "okMsg": "priorityが1へ変化した場合に分岐します。",
      "failMsg": "Critical処理の前にnewValueが'1'か判定してください。"
    },
    {
      "name": "assignment_groupへg_form.setMandatoryを使用する",
      "mustMatch": "g_form\\.setMandatory\\(\\s*['\"]assignment_group['\"]\\s*,\\s*true\\s*\\)",
      "okMsg": "GlideFormでbrowser formのassignment_groupを必須にします。",
      "failMsg": "g_form.setMandatory('assignment_group', true)を呼んでください。"
    },
    {
      "name": "g_form.showFieldMsgでフィールド案内を表示する",
      "mustMatch": "g_form\\.showFieldMsg\\(\\s*['\"]assignment_group['\"]",
      "okMsg": "担当者向けの明確なfield messageを表示します。",
      "failMsg": "g_form.showFieldMsg('assignment_group', ..., 'error')を呼んでください。"
    }
  ],
  "diagnostics": [
    {
      "match": "GlideRecord",
      "why": "Client Scriptで同期GlideRecord queryをしないでください。browser threadを塞ぎます。Script Include経由のGlideAjaxか、Display Business Ruleのg_scratchpadを使います。"
    },
    {
      "match": "\\bgs\\.",
      "why": "gs（GlideSystem）はserver APIでbrowser Client Scriptにはありません。clientではg_form.addInfoMessageまたはg_form.showFieldMsgを使います。"
    },
    {
      "match": "current\\.",
      "why": "currentはBusiness Ruleのserver GlideRecordで、Client Scriptにはありません。browserではg_form.getValue()、g_form.setValue()を使います。"
    }
  ]
}
```

scriptは最初に`isLoading`を確認し、`newValue`を判定してから`g_form`を更新します。`assignment_group`の横へfield messageを出せば、同期server待ちなしに案内できます。`g_form`のmessageと必須チェックはフォーム利用性だけを守ります。同じtableをREST APIやImport Setが更新する場合は、重要なデータ要件をserver-side **Data Policy**または**Before Business Rule**でも強制します。

## Server側のGlideRecord pattern

**`GlideRecord`**は`sys_dictionary`の正確な**column name**を使ってDB tableを検索、読み取り、挿入、更新する基礎APIです。次はactiveかつPriority 1のIncidentを検索します。

```javascript
// Server-side GlideRecord pattern (Business Rule or Script Include)
var inc = new GlideRecord('incident');
inc.addQuery('active', true);
inc.addQuery('priority', 1);
inc.query();
while (inc.next()) {
  gs.info(inc.getValue('number') + ' caller=' + inc.getDisplayValue('caller_id'));
}
```

1. **`getValue()`と`getDisplayValue()`を使う**: `inc.number`はprimitive stringではなく変更可能な`GlideElement`参照です。while loop内でarrayへ入れると各slotが最後のrowを指す場合があります。`getValue('number')`はstring値、`getDisplayValue('caller_id')`は32文字の`sys_id`でなく表示名を返します。
2. **集計だけなら`GlideAggregate`**: `query()`後の`getRowCount()`は件数だけでも一致record全体を転送します。`addAggregate('COUNT')`ならDB内で`SELECT COUNT(*)`を行います。存在確認なら`setLimit(1)`と`hasNext()`を使います。
3. **名前の衝突と危険なbulk更新を避ける**: globalの`gr`や`current`を隠さないよう`inc`、`chgGr`のような変数名にします。`gs.getUserID()`、`gs.hasRole()`、`gs.info()`、`gs.addErrorMessage()`を使います。

### `GlideAjax`とDisplay Business Rule

client scriptがserver由来の値（選択CIのopen P1数、callerのsupport contractなど）を必要とする場合、非同期**GlideAjax**を使います。

1. `AbstractAjaxProcessor`継承の**Client callable Script Include**を作り、`this.getParameter('sysparm_<name>')`で入力を読み、`GlideRecord`または`GlideRecordSecure`で検索し、短いstring/JSONを返します。
2. Client Scriptで`new GlideAjax('<ScriptIncludeName>')`を作り、`ga.addParam('sysparm_name', '<method>')`と入力を追加し、`ga.getXMLAnswer(callback)`を呼びます。browserは非同期で処理しformを止めません。
3. record表示時に分かる固定contextは**Display Business Rule**で`g_scratchpad`に載せ、`onLoad`から追加network callなしに読みます。

Clientからserverへ値を取りに行く場合も、返す情報は必要最小限にします。Script Include側で入力parameterの形式と対象recordの権限を確認し、`GlideRecordSecure`を使うか明示的に`canRead()`を判定します。成功/失敗の両方をTESTで試し、callback内でformがまだ開いているか、返却値が選択中のrecordに対応するかを確認してください。`g_scratchpad`はform load時に分かる読み取りcontext向けであり、ユーザーが後から変更した値を自動更新する仕組みではありません。

API lookupが遅い場合は、browser側で同期的に待つのではなく、読み込み中表示や適切な失敗messageを出します。古い応答で新しい選択値を上書きしないよう、callbackが対象recordと一致することも検証します。

## 4種類のClient Script

**Client Script（`sys_script_client`）**は4つのbrowser hookから選びます。親table（例:`task`）上で作るなら**UI Type**（*Desktop*、*Mobile / Service Portal*、*All*）と**Inherited**も適切に設定します。

- **`onLoad()`**: form描画後、ユーザー編集前に1回動きます。初期bannerや`g_scratchpad`によるoption設定に適します。
- **`onChange(control, oldValue, newValue, isLoading, isTemplate)`**: 監視field変更時に動き、initial load中にも実行されます。ロード時でなくユーザー操作に反応させる場合、`if (isLoading || newValue === '') return;`でguardします。`isTemplate`はtemplateから値が入ったか示します。
- **`onSubmit()`**: Save、Update、Submitを押した時に動きます。`false`を返すとbrowserでsubmitを止めて複数fieldを検証できます。
- **`onCellEdit(sysIDs, table, oldValues, newValue, callback)`**: **List**のセル編集時に動きます。listでは`onChange`は動きません。`sysIDs`配列を受け取り、保存は`callback(true)`、拒否は`callback(false)`で非同期に返します。

:::warning script前に宣言的機能を確認する
独自scriptは継続保守、性能確認、upgrade skip reviewの負担を増やします。Client Script前に**UI Policy**だけで解決できないか確認します。server Business Rule前にも**Data Policy**または**Workflow Studio Flow**が同じ結果を宣言的に実現しないか検討します。
:::

:::predict 開発者が`g_form.setValue('caller_id', parentGr.getValue('caller_id'));`をIncidentの`Before` Business Ruleへコピーしました。担当者が保存すると何が起きますか。
**Server scriptはruntime error（`g_form is not defined`）を投げます。** `g_form`（`GlideForm`）はbrowserにだけあります。server-side Business Ruleでは`current.setValue('caller_id', parentGr.getValue('caller_id'));`のようにserver recordを直接変更します。
:::

:::exam-lens CSA Client/Server Scriptingの確認点
- **client API**（`g_form`、`g_user`、`GlideAjax`）をClient Script/UI Policyで、**server API**（`GlideRecord`、`GlideAggregate`、`gs`、`current`、`previous`）をBusiness Rule/Script Include/Scheduled Jobで使います。
- 4つのClient Script type（`onLoad`、`onChange`、`onSubmit`、`onCellEdit`）、**UI Type**（`All`/`Desktop`）、onChangeの`isLoading` guardを理解します。
- `GlideRecord` loopでは`getValue()`/`getDisplayValue()`を使い、件数には`getRowCount()`より**GlideAggregate**を使います。
- clientからserverデータを得るには非同期**GlideAjax**とclient-callable Script Include、またはDisplay Business Ruleの`g_scratchpad`を使い、同期client `GlideRecord`や`getXMLWait()`を避けます。
:::
