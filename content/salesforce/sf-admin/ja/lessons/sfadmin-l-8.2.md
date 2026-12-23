---
id: sfadmin-l-8.2
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-8.2]
lang: ja
title: "管理者向け Agentforce の組織構成手順"
summary: "Einstein Setup から Trust Layer、Permission Set、Agent User、Data Library Grounding、Preview QA、チャネル有効化までを解説します。"
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/agentforce-agents-quick-look/discover-agentforce-agents
    title: "Discover Agentforce (Trailhead)"
    checked: 2026-12-11
    expect: ["Discover Agentforce", "Guardrails"]
  - url: https://trailhead.salesforce.com/credentials/administrator
    title: "Salesforce Certified Platform Administrator (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Certified Platform Administrator", "Certified Platform Administrators are Salesforce pros"]
  - url: https://help.salesforce.com/s/articleView?id=005298966&language=en_US&type=1
    title: "Salesforce Certified Platform Administrator Exam Guide (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Version: Exam questions align to Summer ’25", "Agentforce: 8%"]
  - url: https://help.salesforce.com/s/articleView?id=ai.agent_builder_studio.htm&language=en_US&type=5
    title: "Access Agentforce Studio and the New Agentforce Builder (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Agentforce Studio", "Manage AI Agents"]
  - url: https://help.salesforce.com/s/articleView?id=sf.data_library_setup.htm&language=en_US&type=5
    title: "Setting Up Data Libraries (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Data 360", "knowledge articles"]
  - url: https://trailhead.salesforce.com/content/learn/modules/agentforce-testing-tools-and-strategies/explore-agent-testing-tools-and-considerations
    title: "Agent Testing Tools and Considerations Overview (Trailhead)"
    checked: 2026-12-23
    expect: ["Simulate", "Live Test", "Agentforce Session Tracing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief セットアップチケット: Full Copy Sandbox での Agentforce 有効化と検証
承認済みパイロット設計に従い、Sandbox で **Einstein Setup**、**Agentforce Agents**、**Permission Sets**、最小権限 **Agent User**、**Data Library**、および **Agent Builder Preview** テストを構成してください。
:::

## Setup での依存順序

| フェーズ | Setup 箇所 | 次へ進む前の確認項目 |
|---|---|---|
| **1. 基本 AI 有効化** | Einstein Setup | Einstein がオンになっている |
| **2. Trust とデータ** | Einstein Trust Layer / Data Cloud | PII マスクと監査ログが有効 |
| **3. Agent 有効化** | Agentforce Agents | Agent Builder で下書き作成が可能 |
| **4. 権限設定** | Permission Sets | 最小権限 Agent User と作成者権限 |
| **5. Grounding データ** | Agentforce Data Library / Knowledge | **Published** 済みの承認記事のみインデックス |
| **6. チャネル接続** | Messaging / Omni-Channel | Sandbox QA 合格後にのみライブ接続 |

標準 org では、Agentforce 利用権がある場合にプラットフォームが 2026 年 11 月から既定で有効になり、Setup の Agentforce Agents にあった有効化スイッチは削除されました。Government Cloud は例外です。現在の Builder は App Launcher > **Agentforce Studio** > **Agents** から開きます。Legacy Agentforce Builder は Setup に残る既存 Builder です。

## Agentforce Data Library で Grounding する

Data Library は回答を信頼できる Knowledge 記事、アップロードしたファイル、またはカスタム retriever に結びつけます。利用には Data 360 のセットアップと必要な Data Cloud 管理者および System Administrator 権限が必要です。Agentforce Service Agent などへライブラリを割り当て、Answer Questions with Knowledge または適切な retriever Action から利用します。公開済み記事を登録し、下書きや旧版、同じ返品規定について矛盾する記事を混ぜないでください。知識ソースが更新されたときは、記事が Published であることとインデックス更新が完了したことを確認します。

Web search は新規 Data Library のソースとしてサポートされないため、エージェントの Web 検索には Search the Web standard action を使います。ソースに根拠がない依頼へ作り話で答えないよう、Grounding の範囲外なら確認質問または人への引継ぎを行う指示を追加します。

## Agent Builder Preview で反復テストする

現行画面では App Launcher > **Agentforce Studio** > **Agents** から対象を開き、**new Agentforce Builder** の Preview を使います。**Simulate** はモックデータで構成を試し、実データを変更する Action は実行しないモードです。**Live Test** は実データと Action を使うため、レコードを作成または更新する可能性があります。最初の確認は Simulate で行い、Live Test はテスト用レコードと承認済み副作用を準備してから実施してください。Setup には既存エージェント向けの Legacy Agentforce Builder も残っています。

正常系だけでなく、必要項目不足、曖昧な質問、範囲外の要求、プロンプトインジェクション、権限不足、0 件検索を入力します。Interaction Summary と Trace で選択された Topic/subagent、実行 Action、入力と出力、エラー、最終回答を確認します。Agentforce Session Tracing では詳細を記録できますが Data 360 を必要とします。Data 360 や必要権限のない Sandbox では、Preview 画面に出る情報だけで全詳細を追えるとは限りません。

:::warning 本番チャネル接続前に必ず Sandbox で検証する
Live な **Messaging for In-App and Web** に接続すると顧客へ公開されます。Flow、Permission Set、Knowledge Grounding、人間への Omni-Channel 引継ぎを Sandbox で確認し、最初の本番公開は対象ページまたはトラフィックの一部に限定してください。
:::

:::predict 公開 Knowledge を登録した `Order Status` Agentforce Service Agent に `Check order ORD-4401` と入力すると、Reasoning Trace では Flow Action が実行されたのに 0 件が返りました。注文が実在する場合、まず何を確認しますか。
Flow を実行する専用 **Einstein Agent User** に `Order` オブジェクトまたは Flow が参照する項目の **Read** 権限がない可能性があります。Agent User の Permission Set、Object CRUD、FLS、レコード共有を確認してください。
:::

## Change Set とデプロイ前チェックリストを準備する

Sandbox で承認した設定を本番へ移す前に、Flow、Prompt Template、Permission Set、Agentforce metadata、Data Library、チャネルの依存関係をリリース担当と確認します。コンポーネントの API 名とバージョン、参照先、Permission Set の割当、戻し方を記録します。メタデータを移しても、Knowledge が公開済みであることやデータソースの接続準備が保証されるわけではありません。本番で Data Library の接続、ソース記事、Agent User のアクセスを再検証してから顧客チャネルを有効化します。

## Prompt Builder と Einstein Trust Layer の保護を慎重に設定する

Prompt Template には必要最小限の項目だけを差し込み、顧客に公開できない原価や社内メモが結果に混ざらないことを Preview で確認します。PII masking、Guardrails、監査の設定はパイロットのデータ分類とチャネルに合わせます。Flow が値を返せることと Agent User にその値を読ませてよいことは別の確認です。Sandbox と本番で Profile、Permission Set、FLS、共有が同じだと仮定せず、実行ユーザーの権限を各環境で確認してください。

## Sandbox と本番のデプロイ後衛生を保つ
たとえば返品規定が改訂された週は、旧記事と新記事をどちらも残したまま回答を試すのではなく、旧版をアーカイブして新しい Published 記事を Data Library に反映します。Preview で「注文を取り消せますか」と「返金を今すぐ承認してください」を別々に入力し、前者に根拠付きの規定案内が返ること、後者で許可されていない承認をせず Support Queue へ引き継ぐことを確認します。Data Library のソースだけでなく、Agent User が対象情報へアクセスできるかも検証します。



Knowledge 更新後は公開状態と再インデックスを確認し、Agent User の権限は四半期ごとに Action の要求権限と照合します。Prompt、Flow、Permission Set、Agentforce metadata のバージョンをリリース記録へ残し、チャネルを広く公開する前にロールバック手順も試します。季節リリース後は Builder の機能名、利用権、権限を再確認してください。試験用の Summer ’25 用語と、現在の UI 手順は区別して運用文書に記録します。

:::exam-lens 依存順序と Agent User 共有を押さえる
**Einstein Setup > Agentforce 有効化 > Permission Sets & Agent User > Data Library > Preview QA > チャネル有効化**の順を覚えてください。Flow が空結果を返す場合は **Agent User** の CRUD/FLS/共有不足を疑います。
:::
