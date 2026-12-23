---
id: sfadmin-l-7.1b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-7.1]
lang: ja
title: "Flow デバッグ、Fault Path、および Scheduled Paths"
summary: "ツール選定判断、Rollback Mode デバッグ、Fault Path、Custom Error、Scheduled/Paused Flow Interviews を解説します。"
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/flow-basics/meet-flow-builder
    title: "Meet Flow Builder (Trailhead)"
    checked: 2026-12-11
    expect: ["Meet Flow Builder", "elements, connectors, and resources"]
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-security-and-data-management
    title: "Cert Prep Data and Automation (Trailhead)"
    checked: 2026-12-11
    expect: ["Cert Prep: Platform Administrator: Data and Automation", "Practice Data and Analytics Management"]
  - url: https://help.salesforce.com/s/articleView?id=sf.flow_test_debug.htm&language=en_US&type=5
    title: "Test or Troubleshoot Flows with the Flow Builder Debugger (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Debug", "rollback mode", "Run flow as another user"]
  - url: https://help.salesforce.com/s/articleView?id=platform.flow_test_debug_as_another_user.htm&language=en_US&type=5
    title: "Turn On Debugging and Testing Flows as Another User (Salesforce Help)"
    checked: 2026-12-23
    expect: ["sandbox environments", "Process Automation Settings", "Let admins debug flows as other users"]
  - url: https://help.salesforce.com/s/articleView?id=sf.flow_considerations_troubleshooting.htm&language=en_US&type=5
    title: "Flow Builder Debugger Considerations (Salesforce Help)"
    checked: 2026-12-23
    expect: ["rollback mode", "schedule-triggered flow", "Record-triggered flows always run in rollback mode"]
  - url: https://help.salesforce.com/s/articleView?id=release-notes.rn_automate_flow_debug_failed_list_view.htm&language=en_US&release=232&type=5
    title: "Find Failed Flows Faster (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Paused and Failed Flow Interviews", "Quick Find"]
  - url: https://help.salesforce.com/s/articleView?id=platform.automate_flow_test_mode_scenario.htm&language=en_US&type=5
    title: "Set Up and Run a Test Scenario (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Test Mode", "record-triggered flow", "Run automation as another user", "Run automation in rollback mode"]
  - url: https://help.salesforce.com/s/articleView?id=platform.automate_flow_test_mode.htm&language=en_US&type=5
    title: "Testing Your Flow in Test Mode (Salesforce Help)"
    checked: 2026-12-23
    expect: ["record-triggered flows", "Test Mode", "Expected Results"]
  - url: https://help.salesforce.com/s/articleView?id=platform.automate_flow_test_isolated_test_data_task.htm&language=en_US&type=5
    title: "Test a Flow with Isolated Test Data (Salesforce Help)"
    checked: 2026-12-23
    expect: ["isolated test data", "rollback", "data silo"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief インシデントチケット: Opportunity 保存で Flow Fault が発生
11:15、営業担当 3 名から、Opportunity を保存すると `An unhandled fault has occurred in this flow` という赤いエラーが出ると連絡がありました。管理者には詳細が分かりにくい Flow Interview エラーメールも届いています。実レコードを危険にさらさず **Flow Debug** で原因を絞り、**Fault Path** を追加し、**Scheduled Paths** と一時停止・失敗したインタビューを確認します。
:::

## 自動化ツールの選定と Flow Fault のトリアージ

まず、エラーが起きたからといって必ず Flow に置き換えるとは限りません。入力値そのものを保存前に拒否する要件なら Validation Rule が適しています。処理中の DML や Action が失敗する要件なら Fault Path を設計します。次の分岐を選び、なぜ他の選択肢が不適切か確認してください。

```oca-lab
{
  "id": "sfadmin-l-7-1b-automation-triage",
  "type": "branch",
  "title": "自動化ツール選定と Flow Fault トリアージ",
  "prompt": "各業務要件とエラー状況に最適な宣言的アプローチを選んでください。",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce and Flow Builder are trademarks of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "start": "tool",
  "nodes": {
    "tool": {
      "prompt": "CloseDate が過去日のまま Opportunity を Closed Won で保存するのを阻止し、項目直下にエラーを表示したい場合、どのツールを作るべきですか。",
      "choices": [
        {
          "label": "Validation Rule",
          "next": "fault",
          "verdict": "best",
          "outcome": "不正保存をブロックする最適ツール",
          "explain": "Validation Rule は保存前にインラインエラーでデータ整合性を宣言的に強制します。"
        },
        {
          "label": "After-Save Record-Triggered Flow",
          "verdict": "avoid",
          "outcome": "過剰設計かつ低速",
          "explain": "Validation Rule の方がシンプルで高速であり、項目エラー表示に最適化されています。"
        }
      ]
    },
    "fault": {
      "prompt": "Opportunity クローズ時に子オンボーディング Task を作る After-Save Flow が Task の Validation Rule で失敗します。生クラッシュを防ぎ管理者に通知する Flow 機能はどれですか。",
      "choices": [
        {
          "label": "Fault Path を追加してエラー記録/通知アクション(必要に応じ Custom Error)へ接続",
          "verdict": "best",
          "outcome": "安全なエラー処理を有効化",
          "explain": "Fault Path は DML/Action 失敗を捕捉し、ログ記録、管理者通知、分かりやすい表示を行えます。"
        },
        {
          "label": "本番で Task の Validation Rule を無効化",
          "verdict": "avoid",
          "outcome": "データ品質が低下",
          "explain": "Flow のマッピング不備を隠すために入力規則を消すべきではありません。データ修正と Fault Path 追加を行います。"
        }
      ]
    }
  }
}
```

## 本番データを変更せず Flow Debug で系統的に調べる

メールからFlow API名、Version、失敗Element、Record ID、例外名を控えます。`FIELD_CUSTOM_VALIDATION_EXCEPTION`なら入力規則、`UNABLE_TO_LOCK_ROW`なら同時更新、`MIXED_DML_OPERATION`なら設定オブジェクトと業務データの混在などを疑います。Autolaunched FlowとRecord-Triggered Flowは、Flow Builderの **Test Mode** で確認します。該当Flowを開いて **Test** をクリックします。

1. 手動設定のtest scenarioを作成します。Record-Triggered Flowのテスト経路を選び、**Set Triggering Record** でSandboxの使い捨てOpportunityを指定します。**Updated** を選んでシミュレートする項目値を入力します。Salesforceの説明では、この値の変更はOrgに保存されません。**Run automation in rollback mode** は既定で有効であり、Record-Triggered Flowのscenarioでは解除できません。
2. 利用者ごとのFLS、Object Permission、Sharingを再現する場合、SandboxのSetup Quick Findで `Process` を検索し、**Process Automation Settings** を開きます。**Let admins debug flows as other users** を有効にして保存します。管理者には **Manage Flow** と **View All Data** が必要です。手動Test Mode scenarioの実行オプションで **Run automation as another user** を選び、テストユーザーを指定してscenarioを実行します。この機能はSandboxでのみ利用できます。
3. 期待する証拠は、Test ModeのDetailsに指定したユーザーと実行経路、エラーまたは成功結果が表示され、対象ユーザーの権限下で問題が再現することです。scenario後に対象Opportunityの値が変わっていないこと、テスト用の子Taskが残っていないことも確認します。Record-Triggered scenarioのrollbackはテスト実行によるSalesforceデータベース変更に適用されます。テスト対象は選択したFlowであり、他のRecord-Triggered自動化は実行しません。また外部側の副作用が取り消された証拠にはなりません。権限テストでは外部Actionを使わず、必要ならAction/Subflowのmock outputを設定して、連携を含む検証はSandboxで別に行います。
4. Scheduled Pathを含むRecord-Triggered FlowもTest Modeではテスト経路を選んで確認できます。定期的に複数レコードを処理するSchedule-Triggered Flowとは実行対象や経路が異なるため、一件のrecord-triggered scenarioだけで全件処理や他のFlowまで検証できたとは判断しないでください。

| Flow エラー | よくある原因 | まず行う修正 |
|---|---|---|
| `FIELD_CUSTOM_VALIDATION_EXCEPTION` | 入力規則が Flow の insert/update を拒否 | 必須項目を保存前に設定し、ユーザー入力と業務ルールを再確認 |
| `Too many SOQL queries: 101` | Loop 内に `Get Records` がある | Query を Loop 外へ移し、必要なら Collection Filter を使う |
| `Too many DML statements: 151` | Loop 内で Create/Update/Delete を実行 | 変更レコードを Collection に集め、Loop 後にまとめて DML |
| `UNABLE_TO_LOCK_ROW` | 複数自動化や連携が同じ Account を同時更新 | Entry Conditions を絞り、急がない仕事は Async/Scheduled Path に分離 |
| `CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY` | 再帰起動、または後続 Trigger の失敗 | `$Record__Prior` と `IsChanged` を使って同じ変更の再実行を防ぐ |

## DML と Action に Fault Path を用意する

レコードを作成・更新・削除する要素や外部 Action は失敗する可能性があります。各要素の **Add Fault Path** から、原因を記録し担当者へ伝える経路を作ります。

- **Custom Error** は、保存を中止する Record-Triggered Flow でユーザーに理解しやすい説明を返す選択肢です。内部スタック情報だけを画面へ出さないでください。
- **Create Records** で独自の `Automation_Error_Log__c` を作り、`$Flow.FaultMessage`、対象レコード、時刻、Flow API 名を保存できます。ログ自体の失敗も考慮し、無限にエラー処理を呼び出さない設計にします。
- **Send Email** で監視されている管理者グループへ通知します。個人の退職後も通知が届く宛先か確認します。

Fault Path は元の原因を直す代わりではありません。たとえば Task の Validation Rule が必須としている項目を Flow が渡していない場合、マッピングを修正したうえで、予期しない障害を記録できるよう Fault Path を残します。

## Scheduled Paths と一時停止中の Flow Interview を監視する

**Scheduled Path** はレコードの日付・日時からの相対時間で処理します。例として `CloseDate` の 3 日後や `Renewal_Date__c` の 24 時間前に通知できます。Start の Entry 条件で **Only when a record is updated to meet the condition requirements** を選ぶか `IsChanged` を条件に含めると、条件が成立した時点で予定処理をキューへ登録・取消できるようになります。

一時停止中・失敗したInterviewは、SetupのQuick Findで `Flow` と入力し **Paused and Failed Flow Interviews** を選んで確認します。組織の拡張設定で項目が分かれていない場合は **Flows** を開き、そのページ内のpaused/failed interview一覧を使います。対象Flow、Interviewの状態、次回実行時刻を見ます。対象のFailed InterviewをFlow Builderで開いてDebug Detailsを調べられますが、すべての失敗を本番と同じトランザクションで再生できるとは限りません。不要なInterviewは後続処理が不要と確認してから削除します。

:::warning Scheduled Path の条件変更は待機中の処理に影響する
Flow の Version を切り替える、または Flow を削除する前に、Paused and Failed Flow Interviews を確認してください。不要な Interview を一括削除すると、顧客への更新通知など必要な後続処理も失われる可能性があります。時間ベースの処理は Default Workflow User の状態にも注意し、担当者が無効化された後の実行を確認します。
:::

:::predict Case を Escalated にする Flow が、必須の `Escalation_Reason__c` が空欄のため Validation Rule で失敗しています。実際の本番 Case を変更せずに修正案を試すにはどうしますか。
Record-Triggered Flowを **Test Mode** で開き、**Test** をクリックして手動scenarioを作ります。**Set Triggering Record** で対象Caseを選び、**Updated** と `Escalation_Reason__c` のテスト値を設定して、テストユーザーで **Run automation in rollback mode** を有効にして実行します。Test Mode Detailsで想定した経路と入力規則の結果を確認します。シミュレーションした更新値はOrgに保存されません。scenario後にCaseの値と子レコードが変わっていないことも確認します。
:::

## 実行コンテキストを制御し、再帰を防ぐ

Flow の実行コンテキストは、画面 Flow が利用者の権限で実行するのか、システム権限で処理するのかに関わります。Screen Flow は通常 **User Context** で動き、起動ユーザーの FLS とレコード共有を適用します。利用者が直接編集できない内部ルーティング項目を設定するなど、明確な業務要件がある場合に限り **System Context Without Sharing** を検討します。共有を迂回する範囲が広がるため、入力の検証、対象者の制限、セキュリティレビューを先に行います。

After-Save Flow が同じ Opportunity を更新すると、更新で再び Flow が起動する場合があります。`$Record__Prior` と `IsChanged` を使って、値が実際に変わったときだけ処理します。たとえば `Priority_Flag__c` が既に `Urgent` なら同じ値を再設定しないようにします。単に別の要素を追加して回避するのではなく、再実行条件と各更新の目的を確認してください。

旧 Process Builder や Workflow Rule を Flow に移行するときは Sandbox 回帰チェックリストを使います。旧自動化を Flow 有効化と別日に残すと Task やメールが二重に発生するため、同じデプロイ時間帯で切り替えます。リリースチケットには停止した自動化名と新 Flow Version を記録します。

## Flow の稼働状況を監視し、管理者へ通知する

営業担当から赤いエラーバナーの連絡を待つだけでなく、SetupのQuick Findで `Process Automation Settings` を検索して開き、Flowエラー通知先を監視されているApex Exception Email宛先または管理者配布リストへ設定します。退職した管理者の個人受信箱に通知が残らないよう、定期的に宛先を点検してください。

`Automation_Error_Log__c` を Fault Path から記録する場合は、Flow API 名別の件数を Admin Health Dashboard に表示できます。月曜朝に Paused and Failed Flow Interviews を確認し、古い待機処理と `UNABLE_TO_LOCK_ROW` の再発を調べます。不要な inactive Version を整理するときは、直前の正常 Version を復旧用に残し、Version 数の上限も考慮します。

重要な Record-Triggered Flow ごとに、業務責任者、Active Version、Fault Path の動作、復旧用 Version を短い Runbook にまとめます。四半期末に障害が起きても、担当者が Setup を探し回らずに状況判断できます。通知グループにも年 2 回テストメールを送り、無効化されたユーザーや未監視アドレスへの配送漏れを確認してください。Scheduled Path を持つ Flow にも明確なオーナーを割り当てます。

:::exam-lens Debug rollback、Fault Path、Scheduled Path の役割を整理する
Record-Triggered Flowの安全な検証は **Test Mode (rollback)**、DML/Action 失敗への経路は **Fault Path** と **Custom Error**、失敗実行の調査は **Paused and Failed Flow Interviews** が候補です。Scheduled Path では `Only when a record is updated to meet the condition requirements` または適切な `IsChanged` 条件を確認します。
:::
