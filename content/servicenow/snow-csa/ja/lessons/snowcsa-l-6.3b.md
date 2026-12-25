---
id: snowcsa-l-6.3b
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-6.3]
lang: ja
title: "scope、試験、Glide patternで安全にscriptを書く"
summary: "scope内の検証可能なserver scriptをguardとlogging付きで書き、統制されたtriggerで他システムと連携します。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/api-reference/scripts/scripting-landing.html
    title: "Scripting (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["scripting"]
  - url: https://www.servicenow.com/docs/r/application-development/business-rules-and-script-includes.html
    title: "Business rules and script includes (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["server-side scripts that execute during CRUD (create, read, update, delete) operations on records", "reusable server-side JavaScript functions or classes"]
  - url: https://www.servicenow.com/docs/r/integrate-applications/integration-hub/rest-trigger.html
    title: "REST API trigger (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Start a flow from an inbound API call or webhook"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 運用障害: nightly scheduled scriptが上流alert feedのtimeout retryのたびIncidentを重複作成し、5日で340件増やしました。scriptはerrorを記録せずcatchし、外部alert IDに対応するIncidentがあるか調べずinsertしています。Application Scopeを守り、冪等な存在確認、構造化loggingを実装し、受信eventには統制された**Flow Designer REST API Trigger**を使います。
:::

## Application Scopeはruntime境界

ServiceNowのtable、Business Rule、Script Include、Flowは**Application Scope**に属します。共有**Global**か、`x_acme_ops`などnamespace prefixのある隔離**Custom Scoped Application**です。scopeはfolder名にとどまらず、runtimeがtable、API、scope横断accessを強制します。

| scopeの領域 | 動作 | 開発者の注意 |
|---|---|---|
| **table access** | **Cross-Scope Access**（`Can read`、`Can create`、`Can update`、`Can delete`）が明示されない限り、scoped appは別scopeのtableを書込み/削除できない | target tableのApplication Accessを確認し、target scope内で試験 |
| **Script Include visibility** | **Accessible from**（`This application scope only` / `All application scopes`）で制御 | 意図したpublic APIだけ公開しhelper classはprivateにする |
| **API差（`gs.info` / `gs.log`）** | scoped appは**`gs.info()`**、**`gs.warn()`**、**`gs.error()`**を使う。旧`gs.log()`はGlobal専用 | scoped-safe loggingでportable、upgrade安全にする |

GlobalからScoped Applicationへscriptを動かすとき、2つのguardrailを調べます。

1. **Cross-Scope Privilege（`sys_scope_privilege`）とApplication Access**: 各tableの`sys_db_object` **Application Access** tabで`Accessible from`を選び、`Can read`、`Can create`、`Can update`、`Can delete`、`Allow access to this table via web services`を設定します。scoped scriptが外部tableやScript Includeを呼ぶとCross-Scope Privilege recordが記録されます。状態が*Allowed*でなく*Requested*のまま、またはUpdate Setへ入れ忘れると、syntax compileが成功しても本番でsecurity violationになります。
2. **`GlideRecord`と`GlideRecordSecure`**: 標準**`GlideRecord`**はserverでuser ACLを評価しません。Business RuleやScript Includeが認可なしに使うと制限recordを露出することがあります。end userに代わるserver script（Client callable Script Include、独自portal endpointなど）は**`GlideRecordSecure`**か`gr.canRead()` / `gr.canWrite()`でtable/field ACLを守ります。

## 冪等で観測できるserver script

本番自動化は**non-idempotent**（retryで重複recordができる）か**silent**（空catchで原因が分からない）だと危険です。すべてのserver write pathへ次を適用します。

1. **insert前に外部business keyを確認**: `task`の`correlation_id`など安定した上流IDで`setLimit(1)`と`hasNext()`を使い検索します。webhook retry、重複schedule、手動再実行でも340件の重複Incidentを防ぎます。
2. **前提を先に検証（`gs.nil()`）**: `!gs.nil(alertId)`で必須parameterを確認し、DB操作前に不正入力を止めます。空欄recordを半端に作るよりdiagnostic warningを記録します。
3. **secretを漏らさず件数、correlation ID、errorを記録**: `gs.info()`、`gs.warn()`、`gs.error()`で検索、skip、insert、失敗件数を簡潔に**System Logs > All（`syslog`）**へ出します。API token、password、機密customer payloadはlogへ書きません。
4. **ATFとFix Scriptで安全に試験**: 未レビューの一回writeを本番**Scripts (Background)**から直接実行しません。再実行可能な修復をtracked **Fix Script**にまとめ、clone済みsub-productionで試します。DEV/TESTの**Automated Test Framework（ATF）**はform送信、非admin impersonation、server assertionを検証し、作成したtest recordをrollbackできます。
5. **Scheduled Scriptを制限**: 定期`sysauto_script`にはactive/time-window条件、必要な`setLimit` batch、外部payload parseを囲む`try / catch`を設定します。不正rowでnightly全体を止めずdiagnostic errorを残して継続します。

次は外部key（`correlation_id`）を`setLimit(1)`で調べ、structured `gs.info`を記録します。

```javascript
// Idempotent existence check using an external business key (correlation_id)
var alertId = 'EXT-1042';
var existing = new GlideRecord('incident');
existing.addQuery('correlation_id', alertId);
existing.setLimit(1);
existing.query();

if (existing.hasNext()) {
  gs.info('[AlertSync] Duplicate prevented; incident already exists for ' + alertId);
} else {
  gs.info('[AlertSync] No existing record for ' + alertId + '; safe to insert.');
}
```

`setLimit(1)`と`hasNext()`は`query()`と`getRowCount()`より効率的です。DBは一致する`correlation_id`を1件見つけると検索を止め、大きなIncident tableでmemoryとI/Oを節約します。複数threadが同時に同じalertを処理する可能性も考慮し、business keyのunique制約や再確認を設計します。存在確認だけでは競合する同時insertを必ず防げるとは限りません。

scope変更の試験では、単にscriptが保存できるかだけを見ません。target tableのApplication Access、呼び出すScript IncludeのAccessible from、必要なCross-Scope Privilegeのstateを個別に確認します。DEVではAllowedでも、privilege recordがUpdate Setに含まれずTESTへ来なければ昇格後に失敗します。修正後は正しいscopeで同じ入力を再実行し、許可されたrecordだけが更新されること、拒否時にsecretを含まない診断が残ることを確認します。

試験では、retry時に同じ`correlation_id`を使うことも確かめます。alertごとに異なるIDを生成してしまうと存在確認が役立ちません。Flow Executionの入力と分岐を記録し、成功応答、重複skip、不正payloadの各結果を運用担当が区別できるようにします。

## nightly file dropをREST API Triggerに置き換える

壊れやすいSFTP file dropを独自scheduled JavaScriptでpollするより、**Workflow Studio / Integration Hub**の**REST API Trigger**ならmonitoringまたはpartner systemの認証済みHTTP call/webhookでFlowを直接開始できます。

| 方法 | 認証/検証 | 観測性 | 適する用途 |
|---|---|---|---|
| **REST API Trigger（Flow Designer）** | HTTP method、認証/role、必須header、構造化payloadを入口で検証 | 各callに入力、分岐、record linkを含む**Flow Execution** trace | event alert、webhook、外部ticket連携 |
| **Import Set + Transform Map** | staging table、Coalesce、Transform History | 行ごとのInserted/Updated/Error照合 | HR feed、catalog、CSV/JDBCの定期bulk batch |
| **Ad-hoc Scheduled Script** | 独自の手動validation/error処理 | `gs.info` / `gs.error`次第 | Import SetとFlow Designerに合わない限定保守 |

**REST API Trigger**導入前にinterface契約を決めます。HTTP method、endpoint path、OAuth 2.0または専用`web_service_access_only` integration roleなどの認証、必須header、payload schema、冪等key（`correlation_id`）を記録します。trigger後のFlowは**Look Up Record**で`correlation_id`を最初に検索し、*Update Existing*と*Create New*へ分岐します。これでduplicate webhook配送によるIncident重複を防ぎます。TESTで正常payloadと意図的に不正なpayloadを試し、production前に**Execution Details**を確認します。

:::warning 統合script昇格前に同じ入力を2回試す
統合には重複webhookやnetwork timeout後のretryが届きます。TESTで同一payloadを2回送るかjobを連続2回実行します。1回目がrecordを作り、2回目は安全にskip（または既存をupdate）しduplicateを0件にすることを確かめます。**Cross-Scope Privilege（`sys_scope_privilege`）**recordがUpdate Setに含まれることも確認します。
:::

:::predict scoped custom app（`x_acme_ops`）内のScript Includeが`gs.log('Job finished');`を呼びます。scope内でlive testせずTESTへ昇格すると、実行時にどうなりますか。
**scoped applicationでは`gs.log()`が許可されずruntime errorになります。** scoped scriptは**`gs.info()`**、**`gs.warn()`**、**`gs.error()`**を使い、昇格前に実際のtarget scopeで試験します。
:::

:::exam-lens CSA Safe ScriptingとIntegrationの確認点
- **Application Scope**はtable（**Application Access**）、Script Include（**Accessible from**）、**Cross-Scope Privilege（`sys_scope_privilege`）**を制御します。scoped-safe loggingを使い、end userの代わりに検索する時は**`GlideRecordSecure`**でACLを守ります。
- Insert前に`correlation_id`など安定keyを`setLimit(1)`と`hasNext()`で調べ、server writeを**idempotent**にします。
- secretを含めず分岐と件数をlogし、productionの場当たりscriptでなくsub-productionの**Fix Script**と**ATF**で試験します。
- 認証webhookには**Flow Designer REST API Trigger**、scheduled bulk batchには**Import Set + Transform Map**を使います。
:::
