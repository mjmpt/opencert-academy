---
id: sfadmin-l-8.2b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-8.2]
lang: ja
title: "Agent の監視、フィードバック、および継続チューニング"
summary: "Agentforce の主要 KPI、週次トランスクリプト/Reasoning Trace 監査、原因層の特定、安全ロールバック、段階展開を解説します。"
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/agentforce-agents-quick-look/discover-agentforce-agents
    title: "Discover Agentforce (Trailhead)"
    checked: 2026-12-11
    expect: ["Discover Agentforce", "Guardrails"]
  - url: https://www.salesforce.com/agentforce
    title: "Agentforce (Salesforce)"
    checked: 2026-12-11
    expect: ["Agentforce", "autonomous"]
  - url: https://help.salesforce.com/s/articleView?id=005298966&language=en_US&type=1
    title: "Salesforce Certified Platform Administrator Exam Guide (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Version: Exam questions align to Summer ’25", "Agentforce: 8%"]
  - url: https://help.salesforce.com/s/articleView?id=ai.copilot_reports_dashboards.htm&language=en_US&type=5
    title: "Agent Analytics (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Agent Analytics dashboards", "Sessions & Intents"]
  - url: https://help.salesforce.com/s/articleView?id=ai.generative_ai_session_trace.htm&language=en_US&type=5
    title: "Agentforce Session Tracing (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Data 360", "detailed agent interaction data"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 運用チケット: 稼働中 Agentforce パイロットの監視と安全な改善
公開 2 週間後の評価に向け、解決率、不要なエスカレーション、古い返品規定回答の原因を特定し、**Analytics / Event Logs**、**Reasoning Trace**、およびバージョン管理された改善ループを確立してください。
:::

## 稼働後に追うべき 5 つの運用指標

| 指標 | 分かること | 改善トリガー |
|---|---|---|
| **Resolution / Deflection Rate** | 人間へ転送せず完了した割合 | 急低下や対象 Topic の停滞 |
| **Escalation Rate & Reason** | Omni-Channel 転送率と理由 | 対象内 Topic の高転送率は指示/Action 不足 |
| **Action Failure Rate** | Flow/Apex 例外や空応答 | 権限切れ、入力規則競合、タイムアウト |
| **Customer Feedback / CSAT** | 評価スコア | Topic 別の低評価クラスタ |
| **Guardrail / Trust Events** | 有害性/PII/範囲外ブロック | 誤ブロック有無と防御状況 |

## 週次レビューで修正すべき「正しい層」を特定する

毎週 20 会話(エスカレーション 10、低 CSAT 5、通常完了 5)をサンプリングし、変更前に原因層を 1 つへ特定します。

1. **Knowledge / Grounding 層**: 古い規定回答が出た場合は元記事を更新し再インデックス(壊れた記事をプロンプトで打ち消さない)。
2. **Topic 分類層**: 誤 Topic に振り分けられた場合は顧客表現で `Classification Description` を磨く。
3. **Instruction 層**: 重複質問やトーン不整合は手順と禁止事項を明確化する。
4. **Action / Flow 層**: エラーや空データは Flow Debug と Agent User 権限を確認する。

変更は**一度に 1 層ずつ** Sandbox で行い、15 件のゴールデン回帰プロンプトを再実行してから新バージョンを有効化してください。

:::warning 見かけの自己解決率を上げるためエスカレーションを抑え込まない
強引な転送抑制は CSAT を悪化させます。解決品質(より良い Action、正確な Knowledge、明確な Instructions)を改善してください。
:::

:::predict 送料無料しきい値が `$75` に変更されたのにエージェントが `$50` と回答しています。恒久修正はどこに行うべきですか。
**Published Knowledge 記事 / Data Library の Grounding 元データ**を `$50` から `$75` へ更新します(古い PDF も削除)。
:::

追加で変更を共有する際は、回帰プロンプトの実行日と対象エージェントのバージョンを記録し、次の運用担当が同じ比較を再現できる状態にします。

## チューニング変更を規律ある手順で管理する

Action 障害時の人間キュー即時切替手順を事前にテストし、パイロット安定後は **1 スプリント 1 Topic** で段階拡張します。`Escalated: Knowledge Missing` を記事作成チケットへ還元し、経営陣には解決率・転送理由・エラー件数・CSAT を透明に報告してください。

## Agent を一時停止しロールバックする判断を決める

誤った返金案内、権限外データ露出、急増する Flow fault、極端な遅延が見つかったら、CSAT や解決率が見た目上高くても公開範囲を止めます。あらかじめ誰が Agent を無効化し、どの Omni-Channel Queue に切り替え、顧客へどの案内を出すかを runbook に書きます。既知の正常版へ戻す前に、失敗した入力と Trace を保存し、修正で同じ問題を再発させないようにします。誤った Knowledge を参照した場合は、元記事を直して再インデックスし、Prompt だけで矛盾を覆い隠さないでください。

## Pilot から複数 Topic/subagent と Channel へ慎重に拡張する

安定した Pilot の後も一度に広い範囲を開放せず、1 Sprint につき 1 Topic/subagent を追加する運用を基本にします。各追加で新しいゴールデンプロンプトを用意し、既存ケースも再実行します。チャネル拡張では認証、共有、PII masking、エスカレーション先が同じ条件を満たすか別々に確認してください。Web Messaging で成功したからといって、SMS や Voice に同じ権限・入力品質があるとは限りません。

## 関係者へ成果とリスクを透明に報告する

週次報告では自己解決率だけを強調せず、解決率、転送理由、Action 失敗、CSAT、Guardrail の誤ブロック、残るリスクを並べます。Knowledge 不足のエスカレーションは記事作成チケットに変換し、対応責任者と期限を設定します。経営陣には対象ユーザー数、対象外範囲、ロールバック条件、次の承認ゲートも共有します。数値が改善しても、ユーザーを無理に人間から遠ざけていないかサンプル会話で確認します。

現行運用では Agentforce Studio の **Observe & Optimize** / **Agent Analytics** で集計傾向を見て、**Sessions & Intents** から個別会話を確認します。詳細な Agentforce Session Tracing は Data 360 上に保存されるため、Data 360 の利用可否、計測設定、閲覧権限を事前に確かめます。表示される機能はエディション、ライセンス、権限、組織への機能提供状態で異なるため、旧 Builder の画面名をそのまま現在の運用手順にしないでください。

:::exam-lens 原因層ごとの修正先を押さえる
古い事実 = **Knowledge/Data Library**、誤 Topic = **Classification Description**、手順/口調 = **Instructions**、データ欠落/例外 = **Action/Flow と Agent User 権限**を修正し、必ず **Preview** で回帰テストします。
:::
