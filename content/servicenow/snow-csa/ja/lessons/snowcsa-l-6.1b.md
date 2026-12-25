---
id: snowcsa-l-6.1b
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-6.1]
lang: ja
title: "サーバー上のBusiness RuleとScript Include"
summary: "正しいタイミングでserver自動化し、Script Includeで再利用し、再帰更新を防ぎます。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/xanadu/application-development/business-rules-classic/c_BusinessRules.html
    title: "Classic Business rules (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["A business rule is a server-side script that runs when a record is displayed, inserted, updated, or deleted"]
  - url: https://www.servicenow.com/docs/r/application-development/business-rules-and-script-includes.html
    title: "Business rules and script includes (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["server-side scripts that execute during CRUD (create, read, update, delete) operations on records", "reusable server-side JavaScript functions or classes"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incident事後検証: P1 IncidentをResolvedにするたび、フォームが10秒停止してtransaction errorになるか、`resolution_code`が上書きされます。調査では`incident`の**After Business Rule**が再帰guardなしに`current.update()`を呼び、解決処理も3 ruleに重複しています。正しいBusiness Rule timingを選び、再帰updateをなくし、共通処理を**Script Include**へ集約してください。
:::

## Business Ruleのタイミング（`When to run`）

**Business Rule（`sys_script`）**はserver-side ruleです。tableのrecordが検索、表示、insert、update、deleteされると動きます（**CRUD**）。browser DOMではなくserver data pipelineにあるため、Service Portal、Classic UI、Workspace、List Editor、Import Set、Inbound Table REST APIのどこからのticketにも同じく適用できます。固定field値やstate triggerだけなら、**Advanced** editorを使わず**Actions** tabの**Set field values**、**Add message**だけで宣言的に処理できる場合があります。

| When | 実行時点 | 主な用途 | 覚えること |
|---|---|---|---|
| **Before** | DB書込み前、同期 | 入力検証（`current.setAbortAction(true)`）、`current`値設定 | `current.update()`しない。保留saveが自動記録 |
| **After** | DB書込み後、同期 | 子taskや親Problemなど関連record更新、event、metric | `current.update()`は無限loopの危険 |
| **Async** | commit後にscheduled job | 重い計算、SLA、browserを止めない外部連携 | `previous`なし。小さな遅延を許す |
| **Display** | form描画前 | `g_scratchpad`にserver情報を置く | 読み取り用。DB recordを変更しない |

- **Before（Insert、Update、Delete）**は保存予定値の`current`と、更新時のDB前値`previous`を使います。`current.setAbortAction(true)`と`gs.addErrorMessage(...)`でUI/API両方の不正保存を止めます。
- **Before Query**はDB `SELECT`の直前に動き、`current.addQuery(...)`で条件を追加します。非ITIL sessionに見せる行をページング前に絞る例があります。Query Business Ruleは一覧範囲の**ACL補助**で、列/APIを守るACLの代わりではありません。
- **After**は書込み成功後、利用者transaction内で動きます。画面再読込後すぐ反映すべき関連record（子task完了、関連Problemへのcomment転記など）向けです。
- **Async**はcommit後に`sys_trigger` background jobを作り、browserをすぐ解放します。script実行時は**`previous`なし**です。`State changes to Closed`などはjobをqueueする前に条件評価します。
- **Display**はform直前に`g_scratchpad.hasOpenMajorIncident = ...`などを設定します。Client Scriptの`onLoad`/`onChange`が追加GlideAjax callなしで使えます。

## recursive Business Ruleを直す演習

次のstarterは`current`を変更し`current.update()`を呼ぶ**After** ruleで、保存のたび再実行されます。`ResolutionHelper` Script Includeを呼び、空の場合のみ`resolution_code`を`current`に設定する**Before** ruleへ直し、再帰updateを除きます。ここでの`ResolutionHelper`と`resolution_code`は**シミュレーション用の学習名**です。実instanceに実装する前にDictionaryで実際のfield名を確認してください。

```oca-lab
{
  "id": "snowcsa-l-6-1b-before-br",
  "type": "code",
  "lang": "javascript",
  "file": "set_resolution_code_before.js",
  "title": "再帰Business Ruleを安全なBefore ruleへ修正",
  "prompt": "executeRule(current, previous)をBEFORE Business Rule用に修正します。(1) new ResolutionHelper()を作成。(2) current.resolution_code.nil()または!current.getValue('resolution_code')を確認。(3) current.update()を呼ばずcurrent.setValue('resolution_code', helper.defaultCode(current))を設定します。",
  "trademark": "Simulated ServiceNow server-side Business Rule exercise. ServiceNow is a proprietary product and trademark of ServiceNow, Inc. OpenCert Academy is not affiliated with or endorsed by ServiceNow, Inc.",
  "starter": "(function executeRule(current, previous) {\n  // BUG: Calling current.update() inside a Business Rule triggers recursion\n  if (current.getValue('state') == '6') {\n    current.setValue('resolution_code', 'Solved (Permanently)');\n    current.update();\n  }\n})(current, previous);",
  "hint": "var helper = new ResolutionHelper(); if (current.getValue('state') == '6' && current.resolution_code.nil()) { current.setValue('resolution_code', helper.defaultCode(current)); }",
  "tests": [
    {
      "name": "共通処理をScript Include ResolutionHelperへ委ねる",
      "mustMatch": "new\\s+ResolutionHelper\\s*\\(\\s*\\)",
      "okMsg": "ResolutionHelper Script Include経由で共通server処理を再利用します。",
      "failMsg": "重複処理を直接書かずnew ResolutionHelper()を作成してください。"
    },
    {
      "name": "既存resolution_codeの上書きを防ぐ",
      "mustMatch": "(resolution_code\\.nil\\(\\)|!\\s*current\\.getValue\\(['\"]resolution_code['\"]\\)|current\\.getValue\\(['\"]resolution_code['\"]\\)\\s*===?\\s*['\"]['\"])",
      "okMsg": "defaultを設定する前にresolution_codeが空か確認します。",
      "failMsg": "上書き前にresolution_codeが空か確認するguardを追加してください。"
    },
    {
      "name": "helper.defaultCodeを使ってresolution_codeを設定する",
      "mustMatch": "current\\.setValue\\(\\s*['\"]resolution_code['\"]\\s*,\\s*[a-zA-Z_$][a-zA-Z0-9_$]*\\.defaultCode\\(",
      "okMsg": "Before保存処理でcurrentへresolution_codeを直接設定します。",
      "failMsg": "current.setValue('resolution_code', helper.defaultCode(current))を呼び出してください。"
    }
  ],
  "diagnostics": [
    {
      "match": "current\\.update\\s*\\(",
      "why": "current.update()を削除してください。Business Rule内で呼ぶと同じtableのruleが再実行され、無限再帰または二重更新になります。Before ruleではcurrentのfieldが保存時に自動で記録されます。"
    },
    {
      "match": "g_form\\.",
      "why": "g_formはbrowser側APIでserver Business Ruleにはありません。serverではcurrent.getValue / current.setValueを使います。"
    }
  ]
}
```

完成scriptは1回の処理で共通`ResolutionHelper`を呼び、`.nil()`で担当者が選択した`resolution_code`を上書きしないと確認します。default値を`current`へ設定し、Before pipelineに1回のDB transactionで保存させます。追加updateは不要です。

Before ruleにする判断は、formだけをきれいに見せるためではありません。IncidentがRESTやImport Set経由で更新されても、保存されるrecordに値を残す必要があります。条件をState changes to Resolvedに限定し、既存コードがある場合は何も書き換えないようempty guardを保ちます。テストでは空欄のIncidentと、担当者が既に選んだresolution_codeを持つIncidentを別々に保存し、前者だけdefaultが入ること、後者の選択値は維持されることを確認します。

テストで値だけを確認して終わらせず、Before ruleが同じticketの保存を二度起こさないこともログと更新履歴で確かめます。REST経由の入力も同じserver ruleを通るため、フォーム上の表示状態とDBに保存された値の双方を見ます。

## 条件、実行順、Script Include

- **Condition Builderで早期に絞る**: `When to run`（Insert/Update/Delete）と正確なfield遷移（`State changes to Resolved`で、単なる`State is Resolved`ではない）を設定します。条件が空のBusiness Ruleはtable全体の保存で毎回実行され、DB throughputを落としtransaction logを増やします。
- **OrderとDebug Business Rule**: 同一table/timingのruleはOrder昇順（default `100`）です。小さい値が先、大きい値が後で、前の計算を上書きできます。TESTで**System Diagnostics > Session Debug > Debug Business Rule (Details)**を使うと、実行/skipされたruleと段階ごとの値を追えます。
- **共通処理はScript Include（`sys_script_include`）へ**: `Class.create()`のserver JS classやhelper関数を置きます。Business Rule、Flow Action、Scheduled Job、UI Action、`GlideAjax`から明示的に呼ばれた時だけ動きます。Incident、Problem、Catalog Flowで共有計算を1か所に置けば、検証済み修正を全callerへ反映できます。
- **scopeとclient公開を統制**: **Accessible from**（`This application scope only` / `All application scopes`）を確認し、browser `GlideAjax` endpointのため`AbstractAjaxProcessor`を継承する場合以外、**Client callable**を外します。公開した場合は`client_callable_script_include` ACLとmethod内server role/record checkを設けます。管理scriptの`setWorkflow(false)`も慎重に使います。Business Ruleを止め、監査副作用やSLA再計算を飛ばすことがあります。

:::warning Before/After Business Ruleで`current.update()`禁止
Before内の`current.update()`は先にcommitしBusiness Ruleを再実行します。After内ならUpdate cycleを再度起動し、transaction中断または`sys_mod_count`が何度も増えるまで再帰する場合があります。`current`のfieldを変える処理はBefore Business Ruleへ置き、platform saveに単一DB writeを任せます。
:::

:::predict Major Incident終了時に最大4秒かかる外部webhookを呼びます。Before、After、Async Business Rule（またはFlow）のどこに置きますか。
**Async Business Rule（または非同期Flow）です。** BeforeとAfterは利用者のsave transaction中に同期実行され、browserを4秒止めるか外部APIの遅延でsave timeoutになります。AsyncならDB commit後のbackground jobへ回せます。
:::

:::exam-lens CSA Business RuleとScript Includeの確認点
- Business RuleはCRUD（Insert、Update、Delete、Query）とDisplay eventで**server-side**実行し、form、list、import、APIへ一貫適用します。
- **Before**は保存前のcurrent変更/検証/abort、**After**は保存後の関連record更新、**Async**はcommit後の外部/重処理（`previous`なし）、**Display**はform前の`g_scratchpad`設定です。
- recursive loopや二重writeを避けるためBusiness Rule内で`current.update()`を使いません。
- **Script Include（`sys_script_include`）**へ再利用処理を置き、**Client callable**はACLで保護した検証済み`GlideAjax` endpointだけにします。
:::
