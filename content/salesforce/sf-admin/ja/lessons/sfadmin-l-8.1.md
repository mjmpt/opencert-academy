---
id: sfadmin-l-8.1
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-8.1]
lang: ja
title: "管理者が説明すべき Agentforce の基本概念"
summary: "自律型エージェント、Topics、Instructions、Actions、Grounding、Einstein Trust Layer、およびチャネル設計を解説します。"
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
  - url: https://help.salesforce.com/s/articleView?id=ai.agent_setup_enable.htm&language=en_US&type=5
    title: "Set Up Your Agent (Salesforce Help)"
    checked: 2026-12-23
    expect: ["November 2026", "Agentforce Studio"]
  - url: https://help.salesforce.com/s/articleView?id=ai.agent_topics_add_custom.htm&language=en_US&type=5
    title: "Create a Custom Subagent (Salesforce Help)"
    checked: 2026-12-23
    expect: ["April 2026", "subagents"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief ステークホルダー調整チケット: Agentforce パイロットの現実的な期待値設定
経営層は導入初日からサポート窓口全体を **Agentforce** へ置き換えることを期待し、サポートマネージャーは誤った返金約束や契約回答を懸念しています。自律型エージェント、**Topics**、**Actions**、**Guardrails**、**Grounding**、**Einstein Trust Layer** を平易に説明し、小さく測定可能なパイロット範囲を定めてください。
:::

## Agentforce と従来型メニューボットの違い

**Agentforce** エージェントは **Atlas Reasoning Engine** によって意図を理解し、承認済み **Topic** へ分類し、信頼できる CRM/Knowledge データに **Grounding** し、**Actions**(Flows、Prompt Templates、Apex、APIs)を実行し、範囲外は人間へエスカレーションします。

```oca-walkthrough
{
  "id": "sfadmin-l-8-1-agentforce-grounding",
  "mode": "flow",
  "platform": "Salesforce Agentforce",
  "title": "Agentforce 推論・Grounding・Einstein Trust Layer フロー",
  "caption": "自律型 Agentforce エージェントが Topic、信頼データ Grounding、Guardrails の範囲内で安全に要求を処理する流れ。",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce, Agentforce, and Einstein Trust Layer are trademarks of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "nodes": [
    {"id": "input", "label": "Customer Message", "sub": "Web, Chat, or Voice"},
    {"id": "trust", "label": "Einstein Trust Layer", "sub": "Mask PII & Guardrails"},
    {"id": "reason", "label": "Atlas Reasoning", "sub": "Select Topic & Plan"},
    {"id": "action", "label": "Grounded Action", "sub": "Flow / Knowledge / Audit"}
  ],
  "steps": [
    {"label": "1. 要求受信", "note": "顧客が Help Center メッセージングチャネルで注文状況を問い合わせます。", "activeNodes": ["input"]},
    {"label": "2. Trust と PII 保護", "note": "Einstein Trust Layer が LLM 呼出前に PII マスク、プロンプトインジェクション防御、ゼロデータ保持を適用します。", "activeNodes": ["trust"]},
    {"label": "3. Topic 分類と計画", "note": "Atlas が明確なスコープと自然言語指示に基づき Order Lookup Topic へ一致させ、除外された契約 Topic へは踏み込みません。", "activeNodes": ["reason"]},
    {"label": "4. 実行と Grounding", "note": "ライブ CRM/Knowledge に裏付けられた Flow や Prompt Template を実行し、有害性/精度検証と監査ログ記録を行います。", "activeNodes": ["action"]}
  ]
}
```

## 管理者が押さえるべき 5 つの概念

| 概念 | 関係者向けの平易な説明 | 管理者にとっての重要性 |
|---|---|---|
| **Topics** | エージェントに許可する業務カテゴリ(例: `Order Status`) | 明確な説明文が意図分類の精度を左右 |
| **Instructions** | Topic 内で「やること/避けること」を示す自然言語ガードレール | ポリシー違反の約束を防止 |
| **Actions** | エージェントが呼べる承認済み処理(Flow、Prompt Template、Apex) | 既存自動化を再利用し権限を遵守 |
| **Grounding** | 信頼できる CRM/Knowledge/Data Cloud 情報をプロンプトへ供給 | 事実に基づかない回答(幻覚)を抑制 |
| **Einstein Trust Layer** | PII マスク、有害性検知、ゼロデータ保持、監査ログ | 顧客データ保護とコンプライアンス確保 |

:::warning 人間へのエスカレーション経路なしで公開しない
範囲外や苦情エスカレーションは、会話履歴ごと **Omni-Channel** のサポート Queue へ確実に引き継ぐ設定にしてください。
:::

:::predict 顧客の `Case.Description` に含まれるメールや番号が外部 AI ベンダーの学習サーバーへ保存されるのではないか、という懸念をどの層が防ぎますか。
**Einstein Trust Layer** です。PII をマスクし、外部モデルプロバイダーとのゼロデータ保持契約を適用し、有害性チェックと監査ログ記録を Salesforce 内で完結させます。
:::

## チャネルが ID、データアクセス、エスカレーションを決める

利用チャネルは公開 Web Messaging、SMS/WhatsApp、Slack や社内 CRM Copilot、Voice などです。最初の試行ではチャネルを一つに絞り、対象者と認証方法を明記します。顧客向け Service Agent は注文詳細を返す前に顧客の本人確認を行い、公開済み Knowledge と用途を限定した Flow だけを使います。社内 Employee Agent はログイン中ユーザーの Profile、Permission Set、FLS、レコード共有の範囲で動くため、管理者権限のデータへ自動的にアクセスできるわけではありません。

現在の作成画面は App Launcher から **Agentforce Studio** を開き、**Agents** で対象エージェントを選んで新しい **Agentforce Builder** を起動します。Setup 内に残る Legacy Agentforce Builder と混同しないでください。2026 年 4 月以降、旧称 **Topics** は **subagents** と呼ばれます。この教材では Summer ’25 試験ガイドの語彙も併記します。2026 年 11 月以降、Agentforce 利用権のある通常の org では Agentforce プラットフォームが既定で有効になり、Setup の Agentforce Agents 画面にあった有効化スイッチは削除されました。Government Cloud はこの変更の例外です。

## 測定できる最初の Pilot の範囲を決める

高頻度で低リスクな用途を一つ選びます。例として `Order Status Lookup` や `Password Reset Guidance` を候補にし、含める Topic/subagent を 3 件、除外するものを 3 件、Grounding に使う Published Knowledge を決めます。成功指標は開始前に記録し、自己解決率だけに偏らないよう **resolution/deflection rate**、**CSAT**、エスカレーションの正確さ、ポリシー外の約束がゼロであることを一緒に測ります。

「返品規定を案内する」範囲と「返金を承認する」権限は別です。エージェントが前者を説明できても、後者の Action が許可されていなければ実行できないようにします。最初は読み取り専用の注文照会と明確な人間への引継ぎから始め、評価が安定してから Case 作成などの書込み Action を追加します。サポート担当がいつ人に切り替えるかも含めて、Pilot の終了条件を合意してください。

## データ準備と部門間合意

AI エージェントは既存 CRM/Knowledge データの品質を増幅します。開始前に Knowledge 記事の整理、主要 CRM 項目の最新化、最小権限の計画、および Support/Legal/Security/Admin 間の合意形成を済ませ、読み取り専用 Topic から段階的に広げてください。季節リリース後は Sandbox で再確認を行います。

## Build 前に Security、Legal、Support の合意を得る

Agent Builder を開く前に 45 分の kickoff を設定し、部門ごとの承認事項を文書に残します。Support Operations は対象 Topic/subagent、目標解決率、CSAT の下限、Omni-Channel キューへの引継ぎを承認します。Legal & Compliance は契約、法的助言、請求紛争など高リスクな除外範囲と Grounding に利用する記事を確認し、Trust Layer のデータ保護を評価します。Security & IT は Agent User の最小権限、PII masking、チャネル認証を決めます。Salesforce Administrator は設計、Sandbox QA、Trace のレビュー、バージョン管理した調整を担当します。

試行から段階拡張へ移る際は、読み取り専用の注文照会から始め、Grounding の正確さと引継ぎが QA を通った後に Case 作成を検討します。含む範囲、除外範囲、Knowledge カテゴリ、Omni-Channel キューを共通の Governance Brief に記録し、各スプリントで実際の顧客質問を踏まえて更新します。正確な回答、適切な引継ぎ、CSAT を確認せずに公開チャネルを拡張しないでください。

:::exam-lens Topics、Actions、Grounding、Einstein Trust Layer を押さえる
自律推論 vs 固定ボット、**Topics**、**Instructions**、**Actions**(Flow/Prompt/Apex)、**Grounding**、および **Einstein Trust Layer**(PII マスク、有害性検知、ゼロデータ保持、監査)を確実に理解してください。
:::
