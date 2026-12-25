---
id: snowcsa-l-4.1b
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-4.1]
lang: ja
title: "ナレッジ ロール、所有権、記事品質の運用"
summary: "ナレッジ ロールを適切に割り当て、カテゴリとフィードバック キューの所有権を持ち、検索精度を保つ定例品質業務を回す方法を説明します。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/servicenow-platform/knowledge-management/r_KnowledgeFeedback.html
    title: "Provide feedback on knowledge articles (ServiceNow Docs)"
    checked: 2026-12-17
    expect: ["view and contribute to feedback on knowledge articles", "provide a rating value for the article"]
  - url: https://www.servicenow.com/docs/r/servicenow-platform/knowledge-management/create-knowledge-article.html
    title: "Create a knowledge article (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["knowledge article"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief ナレッジ ガバナンス監査: 滞留した 300 件のドラフトと未割り当てのフラグ付き記事
四半期監査の結果、あるチームでは記事執筆が順調である一方、フィードバック キューの所有者がいないためにフラグ付き記事が 6 週間も放置され、さらに別カテゴリには退職した業務委託者が作った 300 件の孤立ドラフトが溜まっていることが判明しました。ナレッジ品質を持続的に維持するには、明確な **ナレッジ ロール**、**User Criteria**、**Ownership Group / 記事とカテゴリの所有権**、および毎週のトリアージ リズムが必要です。
:::

## Knowledge Management のロールと User Criteria アクセス モデル

ServiceNow は、**プラットフォーム管理ロール**と**Knowledge Base ごとの User Criteria** を明確に分離しています。

| ロール / ガバナンス オブジェクト | 主な責務 | 典型的な保持者 |
|---|---|---|
| **`knowledge_admin`** | すべての Knowledge Base、プロパティ、ワークフロー、テンプレート、カテゴリの全面管理 | プラットフォーム / ナレッジ管理者 |
| **`knowledge_manager`** | 担当する Knowledge Base の管理、記事のレビュー/承認/公開/廃止、カテゴリとフィードバックの管理 | Knowledge Base マネージャー |
| **`knowledge`** | `Can Contribute` を満たす Knowledge Base 内での Draft 記事の作成、編集、提出 | サポート エンジニア / SME |
| **User Criteria（`Can Read` / `Cannot Read`）** | 特定の Knowledge Base 内で公開記事を**誰が閲覧できるか**を制御（User、Group、Role、Company、Location、Department 単位） | KB ごと（任意で記事ごと）に設定 |
| **User Criteria（`Can Contribute` / `Cannot Contribute`）** | その Knowledge Base 内で記事を**誰が作成・編集・廃止できるか**を制御 | KB ごとに設定 |

**User Criteria** の評価順序を覚えておいてください。明示的な **`Cannot Read`** / **`Cannot Contribute`** は、常に **`Can Read`** / **`Can Contribute`** より優先されます（上書きします）。また、たとえ Knowledge Base 上の `Can Read` 条件を満たしていても、**Draft** および **Retired** 状態の記事は一般のセルフサービス閲覧者には表示されません。

### ロール、User Criteria、Ownership Group の相互作用

正確な優先順位を理解することで、意図しない情報漏えいや空白の検索画面を防げます。

- **Knowledge Base レベルと記事レベル**: KB レベルの User Criteria はコンテナ（`IT Internal KB` vs `Employee Self-Service KB`）への既定アクセスを制御します。機密性の高いセキュリティ手順書に記事レベルの User Criteria を追加した場合は、その特定レコードを誰が閲覧・編集できるかをさらに絞り込みます。
- **ロールと User Criteria の分離**: `knowledge_admin` は KB 全体にわたるナレッジ アプリケーションを管理し、`knowledge_manager` は特定 KB のカテゴリ・承認・フィードバック キューを管理し、`knowledge` は標準執筆機能を有効にしますが、**各 KB の中で誰が閲覧または執筆できるかを最終的に制御するのは、その KB の `Can Read` / `Cannot Read` / `Can Contribute` / `Cannot Contribute` User Criteria**（または Ownership Group 権限）です。
- **管理者バイパスに関する注意**: `knowledge_admin` は全 Knowledge Base の設定を閲覧できるため、`admin` や `knowledge_admin` でログインしたまま社員向け KB をテストすると誤った安心感を得てしまいます。必ず TEST 環境で一般社員（`itil` も `knowledge` も持たない `snc_internal`）と外部委託業者になりすまし、`Cannot Read` が制限付き記事を確実に遮断することを検証してください。
- **承認とフィードバックのルーティング**: Feedback Tasks（`kb_feedback_task`）や公開承認は、（設定されていれば）**Ownership Group** へ、あるいは個別の作成者/KB マネージャーへルーティングされます。Ownership Group を使うことで、エンジニアがチーム異動や退職をしても記事が孤立しなくなります。

## Ownership Group、カテゴリ所有者、定例品質キュー

| 所有権ロール | 空席のままにすると何が壊れるか | ベスト プラクティス |
|---|---|---|
| **Knowledge Base 所有者とマネージャー** | 承認ワークフローが停滞し、`Can Read` / `Can Contribute` が実態から乖離する | 主担当の所有者とバックアップ マネージャーを指定する |
| **Ownership Group（記事 / カテゴリ）** | 個人の作成者 1 人が退職すると、Feedback Task が非アクティブ ユーザー宛てになり無期限に滞留する | 不在時にもグループ メンバーが記事を編集・対応できるよう、個人作成者だけに頼らず **Ownership Group** を割り当てる |
| **週次の品質トリアージ** | 重複記事、低評価ガイド、期限切れ `Valid to` 記事が検索精度を落とす | 未処理の `kb_feedback_task`、期限切れ間近の記事、閲覧数が多いのに低評価のガイド、重複統合を扱う毎週の定例キューを配置する |

## ガバナンスの監査と非管理者アカウントによる可視性検証

```text
1. Inventory Knowledge Base owners, managers, and User Criteria (Can Read / Cannot Read / Can Contribute).
2. Reassign orphaned articles/categories from inactive users to active Ownership Groups.
3. Run an end-to-end feedback drill in TEST:
   - Flag a published article -> confirm kb_feedback_task routes to the active Ownership Group.
   - Update article, republish through approval, close feedback task with resolution notes.
4. Impersonate an ordinary self-service employee (no itil/knowledge role):
   - Confirm Published articles in employee KB are visible.
   - Confirm Draft articles and internal IT-only KB articles are strictly HIDDEN.
   - Impersonate an External Contractor in TEST and verify Cannot Read blocks restricted internal guides even if they belong to a broader Can Read group.
```

### 典型的な失敗モードと試験選択肢の見分け方

CSA のシナリオ問題では、ナレッジ ガバナンスに関する次の 3 つの罠が頻繁に出題されます。

- **`Cannot Read` の除外を確認せずに `Can Read` を付与する**: 大きな部門を `Can Read` に追加しても、重複する `Cannot Read` ルールに該当するユーザーにはアクセス権が与えられません。**常に `Cannot` が `Can` に勝つ**ためです。
- **Ownership Group ではなく個人の作成者のみを記事に割り当てる**: 1 人のエンジニアが別部署へ異動すると、フィードバック タスクや改訂承認が非アクティブな受信トレイで止まってしまいます。すべての運用手順書に **Ownership Group**（`Network Operations KB Owners` など）を割り当て、アクティブなグループ メンバー全員が保守できるようにしてください。
- **`knowledge` ロールと `Can Contribute` User Criteria を混同する**: 誰かに `knowledge` ロールを付与しても、対象の KB の **`Can Contribute`** User Criteria に本人（または所属グループ/ロール）が含まれていなければ、その Knowledge Base 内に記事を執筆できません。

### 四半期ナレッジ アクセス・品質監査の実践例

CISO やナレッジ リードから、業務委託者が社内インフラ手順書を閲覧できないこと、および古い記事が継続的に保守されていることの証明を求められた場合は、TEST と PROD で次の 4 ステップの監査を実施します。

1. **KB レベルと記事レベルの User Criteria を検証する**: `IT Internal KB` を確認し、`Can Read` に `IT Fulfillers`（`itil`）が含まれ、一方で `Cannot Read` に `External Contractors` と `Vendor Accounts` が明記されていることを確認します。業務委託者が全社配布グループを継承していても **`Cannot Read` が `Can Read` を上書きする**点に留意してください。
2. **TEST でのなりすましによって重複メンバーシップをテストする**: TEST の Employee Center で 3 つの実ペルソナ（`Employee`、`Contractor`、`ITIL Support Engineer`）になりすまし、同じキーワード検索を実行します。社内手順書がエンジニアにのみ表示され、業務委託者へ一切漏れないことを確認します。
3. **退職・異動した個人作成者の孤立記事を解消する**: `kb_knowledge` で `Active = true` かつ `Author.Active = false` または `Ownership group` が空の記事を検索し、有効な **Ownership Group**（`Server Operations KB Owners`）を割り当てて `kb_feedback_task` 通知が滞留しないようにします。
4. **`Valid to` 期限切れと低評価フィードバックを見直す**: 未処理の `kb_feedback_task` レコードを記事閲覧数順に並べ、壊れた手順が残っている高トラフィックのガイドから優先して更新・再承認します。

:::predict アクセス権を変更する前に予測してください: ある社員が `All Employees` グループ（IT Knowledge Base の `Can Read` に登録）に所属し、同時に `External Contractors` グループ（同じ Knowledge Base の `Cannot Read` に登録）にも所属しています。この社員はその Knowledge Base 内の記事を読めるでしょうか。
**いいえ、読めません。** ServiceNow ナレッジの User Criteria では、**`Cannot Read` が `Can Read` より優先されます**（同様に `Cannot Contribute` が `Can Contribute` を上書きします）。重複するグループ所属がある場合は、必ず非本番環境で実際のテスト ユーザーになりすまして検証してください。
:::

:::warning ナレッジ ガバナンスと所有権のよくある落とし穴
- **記事を書きたいだけの SME 全員に `knowledge_admin` を付与する**: 最小権限の原則に反します。特定の Knowledge Base に対する `knowledge` ロールと `Can Contribute` User Criteria のみを付与してください。
- **Ownership Group を使わず個人の作成者だけを記事に割り当てる**: 社員が退職した途端に、フラグ報告された Feedback Task が非アクティブ アカウント上で止まります。
- **`admin` または `knowledge_admin` でログインしたまま Draft や社内 KB の可視性をテストする**: 管理者は Draft や制限 KB も閲覧できます。必ず一般社員や外部ユーザーになりすまして検証してください。
- **ナレッジの整理を年 1 回のプロジェクトとして扱う**: 毎週のフィードバック タスク処理と `Valid to` 点検がなければ、検索品質は継続的に劣化します。
- **組織再編後に所有者のいない孤立カテゴリを放置する**: 退職処理や組織変更ワークフローのたびにナレッジ所有権を見直してください。
:::

:::exam-lens ServiceNow CSA 試験目標 snc-4.1 ナレッジ ガバナンス チェックリスト
- `knowledge_admin`、`knowledge_manager`、`knowledge` ロールと、**User Criteria**（`Can Read`、`Cannot Read`、`Can Contribute`、`Cannot Contribute`。`Cannot` が `Can` を上書き）を区別できること。
- 作成者が異動・退職しても Feedback Task が滞留しないよう、**Ownership Groups** と存続するカテゴリ/KB 所有者を置く理由を説明できること。
- 毎週の品質トリアージ（フィードバック キュー、評価、重複、`Valid to` 期限切れ）を実行し、非管理者なりすましによって Draft や KB の可視性を検証できること。
:::
