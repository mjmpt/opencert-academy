---
id: snowcsa-l-4.1
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-4.1]
lang: ja
title: "Knowledge Management の活用: 記事、ライフサイクル、フィードバック"
summary: "ライフサイクルに沿ってナレッジ記事を作成・公開し、カテゴリとテンプレートで構造化し、フィードバックによって継続的に改善する流れを説明します。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/servicenow-platform/knowledge-management/create-knowledge-article.html
    title: "Create a knowledge article (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["knowledge article"]
  - url: https://www.servicenow.com/docs/r/servicenow-platform/knowledge-management/r_KnowledgeFeedback.html
    title: "Provide feedback on knowledge articles (ServiceNow Docs)"
    checked: 2026-12-17
    expect: ["view and contribute to feedback on knowledge articles", "provide a rating value for the article"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief サービス デスク コール削減チケット: 古くなった上位記事が原因で毎週 40 件ものパスワード リセット問い合わせが発生している
壊れた手順のまま古い記事がセルフサービス検索の 1 位に出続けているため、担当者は毎週 40 回も同じ VPN パスワード リセットの質問に答えています。Knowledge Management を体系的なカテゴリ、記事テンプレート、インシデント連携を備えた統制ライフサイクル（**Draft -> Review -> Published -> Feedback -> Retire**）として運用することで、サポート チケットを持続的な自己解決（ディフレクション）へ変えられます。
:::

## ナレッジ記事ライフサイクルとフィードバック改善ループ

```oca-walkthrough
{
  "id": "snowcsa-l-4-1-kb-lifecycle-flow",
  "mode": "flow",
  "title": "ServiceNow ナレッジ記事ライフサイクルと実行可能なフィードバック ループ",
  "caption": "記事がインシデント解決や Draft からナレッジ ベースの承認ワークフローを経て Published 検索へ公開され、ユーザーのフラグ報告によって自動的に Feedback Task が生成される流れを確認します。",
  "trademark": "Original OpenCert Academy instructional diagram based on ServiceNow Knowledge Management documentation. ServiceNow is a proprietary product and trademark of ServiceNow, Inc. OpenCert Academy is not affiliated with or endorsed by ServiceNow, Inc.",
  "nodes": [
    { "id": "draft", "label": "1. Draft", "sub": "新規作成または Incident から生成" },
    { "id": "rev", "label": "2. Review", "sub": "KB 公開ワークフロー承認" },
    { "id": "pub", "label": "3. Published", "sub": "検索対象化とチケットへの添付" },
    { "id": "fb", "label": "4. Feedback Task", "sub": "フラグ / 低評価 -> 所有者キュー" },
    { "id": "ret", "label": "5. Retired", "sub": "廃止保留 -> 検索から除外" }
  ],
  "edges": [
    { "from": "draft", "to": "rev" },
    { "from": "rev", "to": "pub" },
    { "from": "pub", "to": "fb" },
    { "from": "fb", "to": "draft" },
    { "from": "pub", "to": "ret" }
  ],
  "steps": [
    {
      "active": ["draft"],
      "label": "ステップ 1: Draft の作成（手動、テンプレート経由、または解決済み Incident から生成）",
      "note": "記事は Knowledge Base 内で Article Template（Standard、FAQ、KCS、Known Error）と明確な Category を使って Draft 状態から始まります。Draft はエンド ユーザーの検索結果には表示されません。"
    },
    {
      "active": ["draft", "rev"],
      "label": "ステップ 2: 公開ワークフローが Review と承認へルーティングする",
      "note": "各 Knowledge Base には Publish Workflow（例: Knowledge - Approval Publish vs Knowledge - Instant Publish）が設定されています。事前承認により、誤った手順が何百人もの目に触れる前に修正できます。"
    },
    {
      "active": ["pub"],
      "label": "ステップ 3: Published 記事が自己解決検索とインシデント添付で利用される",
      "note": "Published 記事は Portal 検索と Agent Assist（コンテキスト検索）に表示され、担当者がインシデントに直接添付して同種の問い合わせを削減します。"
    },
    {
      "active": ["pub", "fb"],
      "label": "ステップ 4: 閲覧者のフラグ報告や低評価が実行可能な Feedback Task を生成する",
      "note": "ユーザーは記事のフラグ報告（Flag）、星評価（1〜5）、Helpful（Yes/No）、コメントを送信できます。Actionable Feedback が有効な場合、フラグや低評価から記事所有者宛ての Knowledge Feedback Task が自動生成されます。"
    },
    {
      "active": ["ret"],
      "label": "ステップ 5: 古い記事を安全に置き換えまたは廃止（Retire）する",
      "note": "古くなった手順書は KB の Retire Workflow に従って Pending Retirement から Retired へ移行し、監査履歴を保持したまま検索対象から除外します。"
    }
  ]
}
```

## Knowledge Base、カテゴリ、テンプレート、インシデント連携

| ナレッジ構成要素 | 役割と運用上の価値 |
|---|---|
| **Knowledge Base（`kb_knowledge_base`）** | **公開/廃止ワークフロー**、**マネージャー**、**User Criteria**（`Can Read`、`Can Contribute`）、カテゴリを定義する最上位コンテナ |
| **Knowledge Categories** | ブラウズやファセット検索を支える階層型の分類体系（未分類バケットに記事を放り込むのを防ぎます） |
| **Article Templates** | 読みやすさと検索適合性を統一する構造化セクション（*Issue、Environment、Cause、Resolution* など） |
| **Create Knowledge from Incident** | 設定済み環境でインシデント上の **Knowledge** チェックボックスをオンにすると、クローズ時に自動で **Draft** の KB 記事が生成され、正確なまま最新の手順を取り込めます |
| **`Valid to` 有効期限** | 手順が陳腐化する前に担当者へ見直しと更新を促す有効期限日 |
| **Knowledge Feedback（`kb_feedback` / `kb_feedback_task`）** | 星評価、Helpful 投票、コメント、**Flagged** アラートを収集。Actionable Feedback によりフラグが担当者付きタスクへ変換されます |

### バージョン管理、`Valid to` 有効期限、Knowledge Blocks

企業のナレッジ運用では、古くなった手順が予測どおりに表舞台から外れるよう明確なライフサイクル境界を保つことが重要です。

- **記事のバージョン管理（Article Versioning）**: Knowledge Management Advanced が有効な場合、`Published` 記事を編集すると新しい **`Draft`（`v2.0`）** がチェックアウトされ、改訂版が `Review` を通過して公開されるまでのあいだ読者には元の **`v1.0` `Published`** が表示され続けます。書きかけの下書きが本番検索に出ることはありません。
- **`Valid to` による期限切れ**: 公開されるすべての記事には `Valid to` 日付を設定します。`Valid to` を過ぎると（別設定でない限り）記事はアクティブな検索結果から自動的に失効するため、古いファイアウォール手順や VPN 手順が再発インシデントを引き起こすのを防げます。
- **Knowledge Blocks（`kb_knowledge_block`）**: 標準的な VPN 診断時の注意事項や法務上の免責文言といった再利用可能な定型ブロックを独立して管理し、複数記事へ埋め込むことで、重複テキストを持たずに 1 か所の更新を全参照記事へ反映できます。

### 検索の挙動、ピン留め、添付ファイルと本文の可視性

ナレッジ検索の順位付けの仕組みを理解すると、「公開したガイドが見つからない」というチケットを素早く解消できます。
- **ピン留め（`Featured` / Pin to top）** は、重大障害のお知らせや頻度の高い操作ガイドを検索結果の最上部に固定し、**Search Synonyms（同義語）** は社内の略語（`MFA`、`2FA`、`Authenticator`）を同じ記事へ結び付けます。
- **AI Search / Zing インデックス**: 構造化された記事本文内に明確に記述された記事ほど高速にインデックスされ、Employee Center や Agent Assist（`Incident` フォーム上のコンテキスト検索）で有益なスニペットを表示します。一方、手順をインデックスされない画像スクリーンショットの中に隠すと検索精度が大きく落ちます。

### 典型的な失敗モードと試験選択肢の見分け方

CSA の問題ではナレッジ ライフサイクルの次の 3 つの罠が繰り返し出題されます。

- **Approval Publish 設定時に `Review` なしで `Published` 本文を書き換えてしまう**: 作成者がワークフローを迂回したり状態を手動で切り替えたりすると、未検証の手順やリンク切れがそのまま全社員へ届きます。社員向け KB では **Approval Publish** を必ず維持してください。
- **古い記事を廃止（Retire）せず削除（Delete）してしまう**: 削除すると過去のインシデント添付履歴（`m2m_kb_task`）の監査証跡が壊れます。記事を **`Pending Retirement -> Retired`** へ遷移させれば、コンプライアンス記録を保ったまま一般検索から除外できます。
- **インシデントからの `Create Knowledge` が即時公開されると思い込む**: 解決済みインシデントで `Knowledge` チェックボックスを入れて生成されるのは **`Draft`** 記事（または KB 承認フローへの起票）であり、公開前に技術レビュー担当者が社内ホスト名、パスワード、申請者 PII を取り除けるよう設計されています。

### 適切なナレッジ ワークフローとロール引き継ぎの選択

ServiceNow は各 Knowledge Base のリスク水準に合わせられるよう、執筆・レビュー・公開の責務をロールとワークフローで cleanly に分離しています。

- **社員向けセルフサービス KB**: **Knowledge: Approval Publish** と **Knowledge: Approval Retire** ワークフローを設定し、構造化された **Article Templates**（*KCS Article* や *How To* など）を必須とし、6〜12 か月ごとの `Valid to` 見直しと、低評価や古いスクリーンショット報告時に **`kb_feedback_task`** を自動生成する Actionable Feedback を有効化します。
- **IT エンジニア社内専用 KB**: ライブ対応中に素早く更新したい社内チームでは、User Criteria（`itil`）で制限した社内専用 KB 内で **Knowledge: Instant Publish** を使いつつ、**Article Versioning** と **Ownership Groups** を併用して未レビューの上書きや担当者異動時の下書き孤立を防ぎます。
- **Agent Assist と解決時の記事添付**: 担当者が既存の KB 記事を使ってインシデントを解決したとき、**Agent Assist** から記事を直接添付すると利用実績（`m2m_kb_task`）が記録され、Knowledge Manager がピン留めや翻訳を優先すべき影響力の大きいガイドを見極めやすくなります。

### セルフサービス ポータルと担当者画面をまたいだ検証例

Knowledge Base ワークフローの変更を DEV/TEST から PROD へ昇格させる前に、TEST 環境で 3 つの異なる視点を検証してください。
1. **一般執筆者（`knowledge`）になりすます**: 解決済みインシデントから Draft を生成し、カテゴリを選択し、`Valid to` を設定し、直接公開せずに Review へ提出します。
2. **Knowledge Manager（`knowledge_manager`）になりすます**: レビュー タスクを承認し、状態が `Published` へ遷移したことを確認し、**Version** 履歴を確認します。
3. **非管理者社員（`snc_internal`）になりすます**: Employee Center でそのトピックを検索し、新しい記事が廃止済みドラフトより上位に出ることを確認し、テスト コメントでフラグ報告を行って `kb_feedback_task` が割り当て済み所有者へルーティングされることを証明します。

### 試験対策チェック: 記事品質、廃止ワークフロー、添付リンク

CSA のナレッジ問題では次の 2 つの見分けが決め手になることが多くあります。
- インシデントに添付されているナレッジ記事（`m2m_kb_task`）がある場合、古いバージョンを **Pending Retirement -> Retired** で廃止すれば、監査レポート用の過去インシデント リンクを保持しつつ今後の社員検索から古い手順を除外できます。
- **Knowledge: Approval Retire** を使うことで、重要なセルフサービス記事がワンクリックで誤って非公開にされるのを防ぎ、Published から外す前に Knowledge Manager の承認を必須にできます。

### 古くなったパスワード リセット記事の実践修正フロー

```text
1. Inspect existing article metrics: views, star rating, Helpful %, and attached Incidents.
2. Check out / create updated Draft using the Standard Troubleshooting template under Category: Account Access.
3. Submit for Review -> peer Knowledge Approver verifies steps and approves -> transitions to Published.
4. Test Actionable Feedback in TEST: flag a test article -> confirm kb_feedback_task generates and routes to the article owner.
5. Attach the published article to a test Incident via Agent Assist and verify symptom-keyword search ranks it #1.
6. Verify in TEST via non-admin Employee Center impersonation that only the updated article appears in search.
```

:::predict Publish をクリックする前に予測してください: ある担当者が複雑な VPN 障害を解決し、インシデント フォームの `Knowledge` チェックボックスをオンにしました。その記事は直ちに Service Portal の全社員に表示されるでしょうか。
**いいえ**（Approval Publish ワークフローを持つ適切に管理された Knowledge Base では公開されません）。インシデント上で `Knowledge` にチェックを入れると **Draft / Review** 状態の起票が生成され、ナレッジ承認者が社内ホスト名や省略表現を削り、手順を検証してから **Published** へ移行できるようになっています。
:::

:::warning ServiceNow CSA における Knowledge Management のよくある落とし穴
- **一般社員向け Knowledge Base でレビューなしの Instant Publish を使う**: タイプミスや未検証の手順が数千人のユーザーへそのまま公開されます。
- **Knowledge Feedback Tasks を未処理のまま積み上げる**: フラグ報告された誤りが検索上位に残り続け、セルフサービスへの信頼が失われます。
- **顧客向け記事を難解な社内略語で書く**: 記事は事情を知らない読者が手順どおりに辿れるほど明確でなければなりません。
- **`Valid to` 有効期限を無視する**: 期限切れの記事が突然検索から消えたり、OS やアプリの更新後も古い手順のまま残ったりします。
- **Knowledge Base が User Criteria で可視性を制御していることを忘れる**: 各 Knowledge Base 内で誰が検索・閲覧・執筆できるかは `Can Read` と `Can Contribute` が決定します。
:::

:::exam-lens ServiceNow CSA 試験目標 snc-4.1 Knowledge Management チェックリスト
- 記事の完全なライフサイクル（`Draft -> Review -> Published -> Pending Retirement -> Retired`）を追い、**Approval Publish** と **Instant Publish** のワークフローを対比できること。
- **Knowledge Bases**、**Categories**、**Article Templates**、`Valid to` 日付、および **Incident からのナレッジ生成・添付**が自己解決を促す仕組みを説明できること。
- **Knowledge Feedback** の仕組み（フラグ報告、星評価、Helpful Yes/No、コメント）と、**Actionable Feedback** が担当者付きの `kb_feedback_task` 作業項目を生成する仕組みを説明できること。
:::
