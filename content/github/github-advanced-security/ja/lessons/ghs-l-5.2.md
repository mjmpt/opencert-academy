---
id: ghs-l-5.2
exam: github-advanced-security
lang: ja
title: "重大度ルールセット、セキュリティキャンペーン、および自動却下によるアラートの優先順位付け"
summary: "プルリクエストに対して重大度ベースのコードスキャンルールセットを強制し、GitHub の制限内でスコープ指定されたセキュリティキャンペーンを開始し、一括トリアージと自動却下を管理します。"
---

:::brief 2,400 件のセキュリティバックログの整理
90 個のリポジトリで CodeQL と Dependabot を有効化した後、あるエンタープライズのセキュリティチームは 2,400 件のオープンアラートに直面しました。その中には 380 件の Critical または High の検出結果と、テストスイート内の数百件の低影響な警告が含まれていました。既存のバックログ負債ですべてのプルリクエストをブロックすると機能リリースが停止してしまいますが、アラートを所有者のないまま放置すると古い脆弱性が無期限に残り続けます。新しいコードに対する PR 重大度ルールセットと、スコープ指定されたセキュリティキャンペーンおよび自動却下ルールを組み合わせることで、新規流入の防止と計画的なバックログ解消を両立できます。
:::

## 重大度および修正ルールセットの強制

新しい脆弱性はマージ前に食い止めるべきであり、一方でレガシー負債は計画的に解消していく必要があります。GitHub の **code scanning protection rulesets** (リポジトリまたは組織の **Settings > Rules > Rulesets**、あるいはコードスキャン設定内で構成) を使用すると、`main` や `release/*` などのターゲットブランチに対して厳密な重大度ゲートを定義できます。

すべての情報的なリント注記でビルドを失敗させるのではなく、コードスキャンルールセットは 2 つのアラートクラスごとにしきい値を分離できます。

- **Security alerts threshold (セキュリティアラートのしきい値)**: `Critical`、`High or higher`、`Medium or higher`、`All`、または `None` から選択します。多くの本番チームでは **High or higher** (または初期展開時は **Critical**) でプルリクエストをブロックし、SQL インジェクション、コマンドインジェクション、パストラバーサルが未レビューのままマージされないようにします。
- **Standard alerts (コード品質 / エラー)**: 非セキュリティ SARIF や `security-and-quality` の検出結果に対して、`Errors`、`Errors and warnings`、`All`、または `None` を選択します。標準アラートを `None` または `Errors` に設定しておけば、スタイル上の警告が緊急ホットフィックスを止めてしまう事態を防げます。

重要な運用ルールを覚えておいてください。**プルリクエストのコードスキャンチェックがブロックするのは、そのプルリクエストによって導入または変更されたアラートのみ**であり、デフォルトブランチの別の場所に残っている無関係なレガシーアラートではありません。既存コードベース全体からレガシーアラートを取り除くために、Security Manager は **security campaigns** を使用します。

## 大規模なセキュリティキャンペーンの運用

**Security campaigns** を使用すると、組織所有者および Security Manager は、複数のリポジトリにまたがる関連オープンアラートを期限付きの修正推進プロジェクトにまとめ、明確な所有者を割り当て、開発者が **Copilot Autofix** を使ってバッチ単位で迅速に修正できるよう支援できます。

GitHub はセキュリティキャンペーンに対して 2 つのハード運用制限を適用しています。

| キャンペーンパラメーター | 強制される上限 | 運用上の意味 |
|---|---|---|
| **1 キャンペーンあたりの最大アラート数** | **1,000 件** | バックログが 1,000 件を超える場合は、CWE、ルール ID、重大度、チーム、または `autofix:supported` でフィルターを絞り込む |
| **最大アクティブキャンペーン数** | 組織あたり **10 件** | 新しいウェーブを開始する前に、完了したキャンペーンをクローズまたは削除する |

すべてのセキュリティキャンペーンには次の要素が必要です。

1. **スコープと選択**: **Security Overview** からフィルタリング (`severity:critical,high` や `cwe:89`、あるいは *SQL Injection* や *High-confidence Autofixable alerts* などの組み込みキャンペーンテンプレートを使用) し、選択したリポジトリ全体で最大 1,000 件のアラートを対象にします。
2. **キャンペーンマネージャーと期日**: 連絡窓口となる 1 人以上のキャンペーンマネージャーを割り当て、エンジニアリングマネージャーがスプリントキャパシティを計画できるよう目標期日を設定します。
3. **開発者による実行**: リポジトリチームには **Security** タブ内に専用のキャンペーンバナーが表示され、1 スプリントに 1 ファイルずつ修正するのではなく、複数のアラートに対して一度に Autofix プルリクエストを生成する (または有効な場合は **Agentic Autofix** にアラートを割り当てる) ことができます。
4. **進捗追跡**: Security Overview には、手動のスプレッドシート出力を必要とせず、リポジトリ横断の完了率 (`Fixed`、`Dismissed`、`In progress`、`Open`) が表示されます。

:::exam-lens セキュリティキャンペーンと PR ルールセットの違い
GH-500 では、**新規アラートの防止** と **既存アラート負債の解消** を区別してください。**Code scanning protection rulesets** は、受信するプルリクエストに対して重大度しきい値を強制します。**Security campaigns** は、リポジトリ横断で最大 **1,000 件** の既存オープンアラート (同時アクティブ数は最大 **10 件**) を期日、マネージャー窓口、Autofix ワークフローとともにグループ化し、過去のバックログを修正します。
:::

## 一括トリアージ、自動却下、および文書化された例外

大量のアラートフィードには、テストディレクトリ、開発専用依存関係、または受容済みのアーキテクチャパターンからの予測可能なノイズが蓄積します。これらを一貫して処理することで、監査証跡を維持しながらアラート疲れを防げます。

**Supply Chain Security (Dependabot)** 向けには、GitHub は **Dependabot alert auto-triage rules** (GitHub プリセットルールおよびカスタム組織ルールを含む) を提供しています。自動トリアージルールは、**開発用依存関係のみに影響する脆弱性** (`scope: development`) や厳格な条件を満たす Low/Medium アドバイザリなど、明示的な基準に一致する低リスクアラートを自動的に却下し、自動的な Dependabot security update PR を優先度の高いターゲットのみに制限することもできます。

**Code Security (CodeQL および SARIF)** 向けには、**Security** タブまたは **Code Scanning REST API** (`PATCH /repos/{owner}/{repo}/code-scanning/alerts/{alert_number}`) から一括トリアージを実行します。一括でアラートを却下する際は、常に次の 2 つの文書化基準を徹底してください。

1. **正確な `dismissed_reason` を使用する**: すべての却下をデフォルトで `false positive` にするのではなく、`used in tests`、`won't fix`、または `false positive` を正確に選択します。
2. **意味のある `dismissed_comment` を必須にする**: チケット ID、補完的コントロール、または検証メモを記録します (例: `"Verified mock fixture only under tests/fixtures; excluded from prod bundle per SEC-412"`)。自動化スクリプトおよび Security Manager は、Security Overview や組織監査ログで一括却下を定期的に監査する必要があります。

:::warning 本番環境の Critical や High アラートを無条件で自動却下しない
90 日以上経過したすべてのアラートや特定の重大度階層のすべてのアラートを自動的に却下する cron スクリプトを作成すると、リスクの可視性が失われ、コンプライアンス監査統制に違反します。明示的なコメントを添えた上で、明確にスコープ定義され悪用不能であることが検証されたカテゴリ (開発専用依存関係ルールや検証済みの非本番テストフィクスチャなど) に限って却下を自動化してください。
:::

以下のガイド付きターミナルで、`gh api` を使用してアラートをトリアージし、一括却下対象を文書化する演習を行いましょう。

```oca-lab
{
  "id": "ghs-l-5-2-gh-api-triage",
  "type": "terminal",
  "guidedCLI": true,
  "hostTitle": "secops@audit-ws: ~ (gh CLI)",
  "envBadge": "GitHub CLI",
  "promptText": "secops@audit-ws:~$",
  "inputLabel": "GitHub CLI コマンド入力",
  "placeholder": "このステップの gh api コマンドを入力してください...",
  "welcome": "GitHub CLI v2.65 が組織 'acme-fintech' に認証済みです。\n対象リポジトリ: acme-fintech/checkout-api\n3 つのアラートトリアージタスクを順番に完了してください。",
  "title": "gh api でテストフィクスチャのアラートをトリアージして却下する",
  "prompt": "gh api を使用してオープンな Critical コードスキャンアラートを一覧表示し、アラート #42 のインスタンスを検査し、理由を文書化してアラート #42 を 'used in tests' として却下してください。",
  "trademark": "GitHub ドキュメントに基づくブラウザシミュレーション。GitHub および GitHub Advanced Security は GitHub, Inc. の商標です。OpenCert Academy は GitHub と提携しておらず、承認も受けていません。",
  "tasks": [
    {
      "id": "list-critical",
      "prompt": "acme-fintech/checkout-api のオープンな Critical コードスキャンアラートを一覧表示する",
      "promptText": "secops@audit-ws:~$",
      "hint": "gh api /repos/acme-fintech/checkout-api/code-scanning/alerts?state=open&severity=critical",
      "accept": [
        "^gh\\s+api\\s+/?repos/acme-fintech/checkout-api/code-scanning/alerts\\?state=open&severity=critical$"
      ],
      "output": "[{\"number\":42,\"rule\":{\"id\":\"js/sql-injection\",\"security_severity_level\":\"critical\"},\"most_recent_instance\":{\"location\":{\"path\":\"tests/fixtures/mock_db.js\",\"start_line\":19}}}]",
      "diagnostics": [
        {
          "match": "state=open",
          "why": "/repos/acme-fintech/checkout-api/code-scanning/alerts に対して state=open と severity=critical の両方のクエリパラメーターを含めてください。"
        }
      ]
    },
    {
      "id": "get-instances",
      "prompt": "コードスキャンアラート #42 のすべてのブランチインスタンスを一覧表示する",
      "promptText": "secops@audit-ws:~$",
      "hint": "gh api /repos/acme-fintech/checkout-api/code-scanning/alerts/42/instances",
      "accept": [
        "^gh\\s+api\\s+/?repos/acme-fintech/checkout-api/code-scanning/alerts/42/instances$"
      ],
      "output": "[{\"ref\":\"refs/heads/main\",\"state\":\"open\",\"location\":{\"path\":\"tests/fixtures/mock_db.js\",\"start_line\":19,\"end_line\":19}}]",
      "diagnostics": [
        {
          "match": "alerts/42",
          "why": "影響を受けるすべての ref とパスを確認するため、アラート 42 の /instances サブリソースを照会してください。"
        }
      ]
    },
    {
      "id": "dismiss-alert",
      "prompt": "PATCH を使って state=dismissed、dismissed_reason='used in tests'、および dismissed_comment を指定してアラート #42 を却下する",
      "promptText": "secops@audit-ws:~$",
      "hint": "gh api -X PATCH /repos/acme-fintech/checkout-api/code-scanning/alerts/42 -f state=dismissed -f dismissed_reason='used in tests' -f dismissed_comment='Mock fixture only, excluded from build'",
      "accept": [
        "^gh\\s+api\\s+(-X|--method)\\s+PATCH\\s+/?repos/acme-fintech/checkout-api/code-scanning/alerts/42\\b.*state=dismissed.*dismissed_reason=[\"']?used in tests[\"']?.*dismissed_comment="
      ],
      "output": "{\"number\":42,\"state\":\"dismissed\",\"dismissed_reason\":\"used in tests\",\"dismissed_comment\":\"Mock fixture only, excluded from build\"}",
      "diagnostics": [
        {
          "match": "PATCH",
          "why": "-f state=dismissed、-f dismissed_reason='used in tests'、および -f dismissed_comment='...' を含めてください。"
        }
      ]
    }
  ]
}
```

## 持続可能なトリアージワークフローと SLA バケットの設計

大規模なアラートバックログが一度きりのクリーンアップスプリントだけで縮小することはまれです。セキュリティ運用チームは、**保護ルールセット** (プルリクエストでの新たなリグレッションを阻止) と、悪用可能性や露出度に紐づけた**階層化修正 SLA** を組み合わせます。実践的な運用サイクルでは、アラートを 3 つのキューに分類します。

1. **即時封じ込め (24 から 72 時間)**: Secret Protection が検出した有効な本番シークレットの露出、EPSS スコアが高いインターネット公開サービス内の Critical Dependabot アラート、および外部から到達可能なエンドポイント上の Critical CodeQL 検出結果。
2. **計画的キャンペーンキュー (7 から 30 日)**: 複数サービスにわたり繰り返される High 重大度のコードスキャンパターンを、1 キャンペーンあたり 1,000 件の上限内に収めた的を絞った **security campaigns** へグループ化し、各所有チームに明確な期日、修正ガイダンス、および Copilot Autofix プルリクエスト提案を届けるもの。
3. **ポリシー主導の衛生管理 (四半期ごと)**: 低リスクの保守性アラート、Dependabot 自動トリアージルールで処理される検証済みの開発専用依存関係、および構造化された `dismissed_reason` 値 (`used in tests`、`false positive`、または `won't fix`) と管理チケットを参照する監査コメントを添えてクローズされる文書化済みテストフィクスチャ。

毎月 Security Overview で却下率を確認してください。あるチーム内で `won't fix` または `false positive` によるクローズが急増している場合、それは本質的なリスク低減ではなく、調整が必要なノイジーなクエリスート、あるいは開発者向けガイダンスの不足を示しているのが一般的です。

:::predict 確認前に予測してみましょう: セキュリティチームが Security Overview で 60 個のリポジトリにまたがる 1,450 件のオープンな High 重大度 XSS アラートを選択し、**Create security campaign** をクリックしました。GitHub は 1,450 件すべてを含む 1 つのキャンペーンを作成しますか。
**いいえ。** 1 つのセキュリティキャンペーンで保持できるのは最大 **1,000 件のアラート** です。組織の上限である **10 件のアクティブキャンペーン** の範囲内で、フィルターを絞り込み (たとえば組織チーム、リポジトリグループ、または `autofix:supported` で分割)、2 つの別々のキャンペーンに分ける必要があります。
:::

2,400 件のエンタープライズバックログに立ち返ると、セキュリティチームは `main` に対して新規の **High or higher** セキュリティアラートをブロックするコードスキャン保護ルールセットを有効化し、検証済みの開発専用アラート向けに Dependabot 自動トリアージルールを設定し、`used in tests` 経由でテストフィクスチャの除外を文書化し、Copilot Autofix と組み合わせたスコープ指定 **security campaigns** (各 1,000 件未満) を立ち上げて 380 件の Critical および High の検出結果を計画的に解消しました。
