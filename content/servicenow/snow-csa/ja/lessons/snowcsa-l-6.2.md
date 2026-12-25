---
id: snowcsa-l-6.2
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-6.2]
lang: ja
title: "Update Setでカスタマイズを安全に移動する"
summary: "名前付きUpdate Setに変更を記録し、commit前にpreviewと試験を行い、競合や部分commitから安全に復旧します。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/application-development/system-update-sets/system-update-sets.html
    title: "System update sets (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["group of configuration changes that can be moved from one instance to another"]
  - url: https://www.servicenow.com/docs/r/xanadu/application-development/business-rules-classic/c_BusinessRules.html
    title: "Classic Business rules (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["A business rule is a server-side script that runs when a record is displayed, inserted, updated, or deleted"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief リリース障害: DEVで2人の管理者が同じsprint中にIncidentフォーム レイアウトを編集し、別々のUpdate Setを使いました。TESTへの昇格で2つ目のUpdate Setにcollision警告が出ましたが、担当者はversionを比較せず「Accept remote update」をクリックし、先行チームの必須フィールドがフォームから消えました。変更を正しく記録、取得、previewし、全競合を確認してcommit、テストし、必要なら前向き修正する手順に従います。
:::

## Update Set昇格のライフサイクル

**Update Set（`sys_update_set`）**は、開発instance（**DEV**）で記録した構成snapshotの集合です。**Customer Update**（`sys_update_xml`）として保存し、TESTで検証して本番（**PROD**）へ昇格します。構成を編集する前に、instance header pickerでチケット単位の名前付きUpdate Setを作成し選択します。**Application Scope**が変更対象と一致することも確かめます。Update Setは単一scopeに属します。pickerが独自scoped setを指している状態でGlobal Business Ruleを編集すると、そのGlobal編集は機能setではなくGlobalの`Default`へ入ることがあります。

```oca-walkthrough
{
  "id": "snowcsa-l-6-2-updateset-flow",
  "mode": "flow",
  "title": "Update Setの昇格と競合解決",
  "caption": "追跡対象の設定変更をDEVからRetrieve、Preview、Commit、commit後の試験へ安全に移動し、必要なら前向き修正を行います。",
  "trademark": "Original OpenCert Academy architectural diagram based on ServiceNow Update Set documentation. ServiceNow is a proprietary product and trademark of ServiceNow, Inc. OpenCert Academy is not affiliated with or endorsed by ServiceNow, Inc.",
  "nodes": [
    { "id": "dev", "label": "1. DEVで記録", "sub": "名前付きset (In Progress -> Complete)" },
    { "id": "ret", "label": "2. TESTでRetrieve", "sub": "Update Source / XML import" },
    { "id": "prev", "label": "3. Previewして比較", "sub": "競合を解決 (Skip vs Accept)" },
    { "id": "comm", "label": "4. 保守時間にCommit", "sub": "対象へrecordを適用" },
    { "id": "test", "label": "5. Commit後の試験", "sub": "formとロジックの動作を確認" },
    { "id": "fix", "label": "6. 前向き修正", "sub": "欠陥があれば新しい修正set" }
  ],
  "edges": [
    { "from": "dev", "to": "ret" },
    { "from": "ret", "to": "prev" },
    { "from": "prev", "to": "comm" },
    { "from": "comm", "to": "test" },
    { "from": "test", "to": "fix" }
  ],
  "steps": [
    {
      "active": ["dev"],
      "label": "関連変更を名前付きUpdate Setに記録",
      "note": "機能またはチケットごとにUpdate Setを作成し、Defaultでは開発しません。DEVで作業と単体試験が終わったらStateをIn ProgressからCompleteに変えます。"
    },
    {
      "active": ["dev", "ret"],
      "label": "完了セットを対象instanceへRetrieve",
      "note": "TESTでUpdate Sources（Retrieve Completed Update Sets）から取得するか、export済みXMLをimportします。取得セットはLoaded状態で待機し、まだTESTを変更しません。"
    },
    {
      "active": ["ret", "prev"],
      "label": "すべての競合を比較して解決",
      "note": "Previewで受信レコードとTESTを比較します。各競合で差分を確認してSkip remote updateまたはAccept remote updateを選ぶか、DEVで統合レイアウトを再構築します。"
    },
    {
      "active": ["prev", "comm", "test"],
      "label": "変更時間にCommitして動作を確認",
      "note": "解決済みセットをCommitします。Commitが正常でも実行時の相互作用不具合はあり得るため、TESTで両チームの手順をすぐ検証します。"
    },
    {
      "active": ["test", "fix"],
      "label": "修正Update Setで前向きに復旧",
      "note": "Commit済みセットが必要な変更を上書きした場合、対象側の不安定なBack Outに頼らず、DEVで正しい統合状態を作り新しい修正Update Setを昇格します。"
    }
  ]
}
```

昇格では**Update Source（`sys_update_source`）**から対象環境が上流を取得します。DEVからファイルをpushするのではなく、**TEST**にログインしDEVの**Retrieve Completed Update Sets**を実行します。その後PRODへ昇格する際もTESTまたはDEVからretrieveします。Update Sourceが取得するのは**State = Complete**のセットだけです。**In Progress**は一覧に出ません。対象の**Retrieved Update Sets（`sys_remote_update_set`）**に入ると、セットは**Loaded**状態で待機し、DB変更はまだ適用されません。管理者が**Preview Update Set**を実行し、すべての**Preview Problem**を解決してから明示的に**Commit Update Set**を選びます。

複数sprintやscope横断変更（例: Global ACLとscoped IntegrationHub spoke）を調整するなら、**Update Set Batching**で依存setをParent Update Setにまとめます。階層を順序付きの単位としてretrieve、preview、commitし、子の監査履歴も維持できます。旧**Merge Update Sets**はDEVで複数setを1つへ統合し、元setを*Ignore*にします。PRODをDEV/TESTへcloneする前に、未昇格セットをXMLへexportするかclone preservationを確認し、pending DEV設定が消えないようにします。

## Update Setに入るもの、既定では入らないもの

CSA試験では、辞書コレクションの`update_synch=true`に該当する**追跡構成テーブル**と、**追跡対象外のデータ/運用テーブル**を区別します。

| Update Setに記録（`update_synch=true`） | 既定で記録されない |
|---|---|
| Table、Dictionary entry、Form/List layout | 取引レコード（`incident`、`problem`、`change_request`、`task`） |
| Business Rule、Client Script、UI Policy、Script Include | User（`sys_user`）、Group（`sys_user_group`）、Group Membership |
| ACL、Role、Notification、Workflow、Flow、Report | CMDB CI（`cmdb_ci`）、Knowledge Article（`kb_knowledge`） |
| Service Catalog Item、Variable、Variable Set | Scheduled job実行ログ、Homepage（明示追加を除く） |

この違いを理解するとリリース後の調査を減らせます。新Assignment RuleやFlowが新しい`Cloud Operations` Assignment Group（`sys_user_group`）やCI location（`cmn_location`）を参照しても、ルールだけがUpdate Setに入り、Group recordはDEVに残ります。少数の参照/基礎レコードは**Export XML / Import XML**（Flow Data PillとReference条件がTEST/PRODで解決するよう同じ`sys_id`を維持）で移すか、大量データなら**Import Set**を使います。古いHomepageやPerformance Analytics dashboardは*Unload Portal Page*や*Unload Dashboard*など明示的なunload操作がないとUpdate Setに入らない場合があります。

### Application Fileを記録し、孤立snapshotを防ぐ

DEVで追跡対象artifactを更新すると、ServiceNowはXML snapshotを**`sys_update_xml`（Customer Updates）**へ保存し、ローカルの有効な**`sys_update_set`**に関連付けます。同じローカルUpdate Set内で2人が同じruleを変更すると、通常そのsetには最新snapshotが残ります。別々のsetで同じruleを編集すると独立snapshotとなり、TESTのPreviewでcollisionします。**Complete**にする前に**Customer Updates**関連リストを見て、テスト編集や誤ったtable削除が混ざっていないか確認します。デバッグ中に不要な変更が機能setへ入ったら、最終化前にその`sys_update_xml` entryだけ削除するかscratch setへ戻します。

## 競合解決と復旧

- **Accept remote updateを比較なしに選ばない**: Previewでincoming XMLと対象recordのversion/timestampを比較します。`Remote update is older`や`Found a local update that is newer`は、TEST/PRODで同一artifactが先に変更された印です。**Compare with Local**でXML差分を並べて見てから**Skip remote update**（target維持）か**Accept remote update**（incomingで上書き）を選びます。Form Section（`sys_ui_section`）のような複合UI recordは全field配置が1snapshotです。Accept/Skipのどちらも、別チームのform追加を自動統合しません。両チームが同じlayoutを編集したらDEVで統合版を再構築します。
- **Previewの参照不足は上流で直す**: `sys_user_group`の参照先が見つからない場合、missing parentをXMLまたは依存Update SetでTESTへ入れ、Previewを再実行します。エラーをskipすると参照切れを残します。
- **Complete後にUpdate Setを開き直さない**: CompleteにしてTESTへretrieve済みのsetをIn Progressへ戻して修正を追加すると、TESTの古いsnapshotと一致しません。元setは閉じたまま、新規名前付きset（例:`CHG0042-Cloud-Routing-v2`）に修正を記録し、必要ならbatchします。
- **緊急Back Outより前向き修正を優先**: commit済みsetのBack Outは選べますが、dictionary列変更、field削除、後続リリースが編集したrecordでは部分失敗やデータ欠落の恐れがあります。障害を直すときはDEVで前向き修正setを作り、同じRetrieve -> Preview -> Commit -> Verify経路で昇格します。

:::warning Default Update Setで開発しない
`Default`は関連のない試行や背景のplatform変更を集めるsystem catch-allです。まとまったreleaseとして安全に昇格できません。設定を触る前にbannerの**Update Set picker**がチケット用の名前付きsetと正しいApplication Scopeを示すことを確認します。
:::

:::predict TESTへ何が移動するか予測してください。管理者が名前付きUpdate Set `CHG0042-Cloud-Routing`内でIncident用Business Ruleを作り、`Cloud Operations`というAssignment Groupを新規作成し、テストIncidentを3件作りました。setをCompleteにしTESTへcommitすると何が届きますか。
**Update Set経由で届くのはBusiness Ruleだけです。** Assignment Group（`sys_user_group`）とIncident（`incident`）recordは既定ではUpdate Setに入らないデータテーブルです。GroupはXML exportやGroup管理など別経路で移す/作成します。
:::

:::exam-lens CSA Update Setの確認点
- **Update Set**は`update_synch=true`のtable、form、rule、script、ACL、catalog item、Flowなど**構成変更**を記録し、Incident、User、Group、membership、CI、KBなど**データrecord**は除外します。
- 必須手順: **DEVで作成/記録（ScopeとSet picker確認） -> Complete -> Update SourceからTargetへRetrieve -> Previewして競合比較 -> Commit -> commit後テスト**。
- **Default**で開発せず、retrieve後の**Complete**セットを開き直しません。複数setの順序には**Update Set Batching**を使い、clone前にはXML exportします。
- Preview競合は**Compare with Local**で確認します。form layoutの競合やcommit後の欠陥はDEVで修正版を組み立て、**forward corrective Update Set**で昇格します。
:::
