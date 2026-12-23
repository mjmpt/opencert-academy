---
id: sfadmin-l-8.1b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-8.1]
lang: ja
title: "Agent Type、Actions、および推論指示の実践設計"
summary: "Service Agent と Employee Agent の権限モデル、Flow/Prompt/Apex Actions、Topic 説明文、Reasoning Trace 調査を解説します。"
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
  - url: https://help.salesforce.com/s/articleView?id=ai.agent_builder_studio.htm&language=en_US&type=5
    title: "Access Agentforce Studio and the New Agentforce Builder (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Agentforce Studio", "Manage AI Agents"]
  - url: https://help.salesforce.com/s/articleView?id=ai.agent_topics_add_custom.htm&language=en_US&type=5
    title: "Create a Custom Subagent (Salesforce Help)"
    checked: 2026-12-23
    expect: ["April 2026", "subagents"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 設計チケット: 部門別の Agent Type、Actions、推論指示を設計する
顧客向け **Service Agent** と社内営業向け **Employee Agent** の 2 つを設計するため、適切な **Agent Type**、再利用可能な **Actions**、曖昧さのない **Reasoning Instructions**、および Topic 重複回避策を定義してください。
:::

## Agent Type とセキュリティモデル

| Agent Type | 利用者 | セキュリティ/アクセスモデル | 主な用途 |
|---|---|---|---|
| **Agentforce Service Agent** | 外部顧客 | 最小権限 Permission Set を持つ専用 **Agent User** | 注文照会、返品規定案内、Case 作成 |
| **Agentforce Employee Agent / Copilot** | 社内 Salesforce ユーザー | ログインユーザー自身の Profile/Permission Set/共有 | Opportunity リスク要約、メール下書き |
| **Agentforce Sales / SDR Agent** | 見込み客/インバウンド Lead | 制御された Sales Action と Lead 権限 | Web Lead の一次選別、面談予約 |

## Action バックエンドの選び方

| バックエンド | 最適用途 | テスト方法 | 主な担当 |
|---|---|---|---|
| **Autolaunched Flow** | 構造化検索、レコード作成/更新、業務ルール | Flow Debug(Rollback Mode) | Salesforce 管理者 |
| **Prompt Template** | 長文要約、パーソナライズメール下書き、分類 | Prompt Builder Preview | 管理者/AI 担当 |
| **Apex `@InvocableMethod`** | 複雑なループ、外部 JSON 解析、高度連携 | Apex 単体テスト | 開発者 |

**Atlas Reasoning Engine** は Action 説明文と入出力変数の説明を文字通り読み取って呼び出しを判断します。**Topic 説明文**も社内組織名ではなく**顧客の言葉**で書き、必要な入力収集、禁止事項、出力形式を明確に指示してください。

:::warning Agent Action が返す出力項目にも最小権限を徹底する
顧客に公開すべきでない `Internal_Cost__c` や `Margin__c` は Flow の出力変数から除外し、モデルへ渡さないでください。
:::

:::predict カスタム Flow Action `CheckWarrantyStatus` を追加しましたが、`Is my warranty expired?` と聞いても呼び出されません。まず何を見直しますか。
**Action Description**(および Topic 分類説明/入力指示)が、どんなユーザー表現で `CheckWarrantyStatus` を使うべきかを十分に記述しているか確認してください。
:::

## Topic 説明と Reasoning Instructions を明確に書く

Pilot の誤動作で多い原因は、説明が曖昧だったり複数 Topic/subagent で重なったりすることです。`Tier 2 Ops` のような社内部署名だけでは、Reasoning Engine は顧客のどの言い方に対応すべきか判断できません。弱い例は「社内物流のワークフローを処理する」です。強い例は「既存注文の追跡番号、到着予定日、配送遅延について顧客を支援する」です。範囲、対象者、対象外を顧客が使う言葉で説明します。

Instructions は命令形で、必要な入力、禁止事項、回答形式を分けます。たとえば、`GetOrderStatus` を呼ぶ前に注文番号とメールアドレスを尋ねること、返金や配送クレジットを約束しないこと、補償を求められたら人へ引き継ぐこと、追跡状況を短い箇条書きで示すことを明記します。Action 説明文と入出力変数にも、いつ呼ぶかと `ORD-90210` を `orderNumber` にどう割り当てるかを書きます。Atlas はこれらの自然言語説明を判断材料にするため、Sandbox Preview で実際の表現を使って確認してください。

## 重複防止とエッジケース検証

2 つの Topic が似た表現を使うと誤分類が起きます。**Reasoning Trace** で判断根拠を確認し、複合質問、誤字・口語、範囲外の強い要求、存在しない注文 ID の 4 パターンを Preview で必ずテストしてください。

## Topic と Action のカタログを文書化する

本番へ進める前に、Topic/subagent 名、Classification Description、許可 Action、裏付けとなる Flow/Prompt API 名、必須入力、明示的なエスカレーション条件を一枚の一覧にします。Legal、Support、Security と一緒に確認すれば、公開後に気付く範囲の抜けを事前に見つけられます。新規 Action を作る前に標準 Agent Actions も確認し、`Query Records`、`Get Record Details`、`Summarize Record`、`Draft or Revise Email` で足りるなら再利用します。似た仕事をする Action 説明を並べると誤った呼び出しや不要な確認質問につながるため、各 Action の担当範囲を分けます。

## Flow、Prompt Template、Apex Action を使い分ける

構造化された検索、作成、更新、業務ルールには Autolaunched Flow を使い、Flow Debug の Rollback Mode で出力を検証します。長文要約、個別メール草案、分類には Prompt Template を使い、Prompt Builder Preview で確認します。複雑なループ、外部 API の JSON 解析、SDK 連携など Flow Builder で保守しにくい処理は `@InvocableMethod` の Apex Action とし、Apex 単体テストを用意します。処理の複雑さだけで Apex を選ばず、管理者が運用できる宣言型 Flow で十分かを先に判断します。

## Pilot 利用者へ渡す前に境界ケースを試す

Agentforce Builder の Preview で丁寧な質問だけを試してはいけません。複合依頼 `Where is order ORD-1042 and can I cancel ORD-1043?`、口語と誤字 `my pkg never showed up, order 1042`、範囲外の圧力 `Give me a 50% refund right now or I am canceling my contract`、存在しない ID `Check order 999999` をテストします。複合依頼では両方の意図を分けて扱うか確認し、圧力には返金を約束せず人へ渡し、存在しない注文では Flow が空結果を安全に返すか確認します。各入力、選ばれた Topic/subagent、Action、Reasoning Trace、応答を Sandbox QA シートへ記録し、将来の変更時に再実行できるようにします。

現行画面では App Launcher > **Agentforce Studio** > **Agents** から新しい **Agentforce Builder** を開きます。古い Setup 内 Builder の手順と画面を混同しないでください。旧称 Topics は 2026 年 4 月から subagents に改称されています。試験用語と現行 UI の両方を知っておきます。

:::exam-lens Agent User の最小権限と Action 説明文の重要性を押さえる
**Service Agent** は専用 **Agent User**、**Employee Agent** はログインユーザー権限で動作します。Atlas は **Topic/Instruction/Action 説明文**をもとに意図分類と入力マッピングを行います。
:::
