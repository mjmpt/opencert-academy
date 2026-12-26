---
id: ghc-l-3.1
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-3.1
lang: ja
title: Copilot プラン間のデータの取り扱い、フロー、共有
summary: 個人向け、Business、Enterprise の各プランにおいて、GitHub Copilot がプロンプト、コードコンテキスト、セッション履歴をどのように送信、保存、保持するかを追跡します。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/training/modules/introduction-prompt-engineering-with-github-copilot/4-github-copilot-data
  title: GitHub Copilot data (Microsoft Learn)
  checked: 2026-12-23
  expect:
  - depends on your copilot plan and settings
  - retention periods can change
- url: https://docs.github.com/en/copilot/concepts/security-governance-and-network-settings/session-data
  title: About GitHub Copilot session data (GitHub Docs)
  checked: 2026-12-18
  expect:
  - session-state
  - ephemeral environment
  - cloud sessions
- url: https://docs.github.com/en/copilot/get-started/plans
  title: Plans for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - copilot free
  - copilot business
  - copilot enterprise
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
欧州の医療機関でデータ保護レビューを行う際、Data Protection Officer は GitHub Copilot Business の承認前に3つの質問をします。VS Code から送信された独自のソースコード断片を、GitHub は将来の基盤モデルのトレーニング用に保持するのか。IDE の補完候補が数日間表示されない一方で、GitHub.com のチャットスレッドは表示され続けるのはなぜか。Copilot CLI は開発者のノート PC のどこにローカルセッション記録を保存するのか。各プランと利用環境を横断した、明確なデータフローと保持期間の全体像が必要です。
:::

## 知っておくべきこと

### Copilot の各利用環境間でデータがどのように移動、共有されるか

すべての Copilot のやり取りは、クライアント（IDE extension、Copilot CLI、Copilot app、GitHub.com、または GitHub Mobile）から GitHub が管理する Copilot サービスおよびホスト型 LLM エンドポイントへの、暗号化された **HTTPS** 通信で始まります。その後のプロンプト、コード断片、提案の取り扱いは、**利用している Copilot プラン**と**利用している環境**の2つの軸によって異なります。

- **IDE のインライン候補（Business と Enterprise）**。GitHub は既定で IDE の入出力を保持しません。確認済みの規約違反の調査やサービス保護には、対象と期間を限定した例外があります。
- **IDE Chat、Copilot app、Copilot CLI（Business と Enterprise）**。サービス上の入出力の既定の処理は、ローカルのセッション記録や利用状況データとは別です。それぞれの保存場所を確認します。
- **GitHub.com と Mobile**。履歴と保持は利用環境、プラン、設定、データ種別によって異なります。利用を承認する前に最新の [GitHub Copilot Trust Center](https://copilot.github.trust.page/faq) を確認します。
- **個人向けプラン**。プランと現在のデータ設定を確認します。Free、Pro、Pro+、Max では、ユーザーがオプトアウトしない場合にやり取りが AI 学習に使われることがあります。標準ポリシーでは Business と Enterprise の顧客データをモデル学習に使用しません。

### ローカルセッションストレージとクラウドセッションストレージ

最新の Copilot ワークフローでは、開発者がタスク間で作業を再開、分岐、巻き戻し、確認できるように、**セッションデータ**（プロンプト、応答、ツール呼び出し、ファイル差分）が記録されます。

- **ローカルの CLI と Copilot app のセッション**: Copilot CLI と GitHub Copilot app は、完全なローカルセッションログを `~/.copilot/session-state/` に書き込みます。また、セッション履歴の検索と `/chronicle` を支えるローカル SQLite セッションストアも使用します。IDE のチャット拡張機能は、エディター固有のワークスペースストレージにローカル会話履歴を保存します。デフォルトでは、ローカルの CLI/app セッションを個人の継続利用のために GitHub アカウントと同期できます。同期しても、セッションが他のユーザーと共有されることはありません。
- **GitHub Actions 上のクラウドセッション**: issue の割り当てや PR での `@Copilot` メンションを通じて起動されたクラウドセッションは、GitHub がホストする**一時的な環境**で実行されます。タスクが完了すると実行環境は破棄されますが、セッションログはリポジトリへのアクセス権を持つユーザーが GitHub.com で引き続き確認できます。
- **クラウドサンドボックス内のクラウドセッション**: 対話型のクラウドサンドボックスセッションは、GitHub がホストする分離環境で実行されます。停止時には状態のスナップショットが保持されるため、ファイルをそのままにして再開できます。クラウドサンドボックスのセッションは、デフォルトで共有されません。

### テレメトリとユーザーエンゲージメントのシグナル

プロンプトコードの保持とは別に、Copilot は信頼性と利用状況を測定するため、限定的な運用テレメトリ（提案が採用、編集、または却下されたかどうか、レイテンシ指標、エラー診断情報）を収集します。Copilot Business と Enterprise でユーザーに**Opt in to user feedback collection** のプロンプトを表示するかどうかは、組織のオーナーが管理します。

| プラン / 環境 | プロンプトと提案の保持（デフォルト） | 基盤モデルのトレーニングに使用されるか | セッションの永続化モデル |
| --- | --- | --- | --- |
| Business / Enterprise: IDE のインライン候補 | 既定で入出力をサービスに保持しない。限定的な例外あり | 標準ポリシーでは使用しない | エディター側の保存は別途確認 |
| Business / Enterprise: IDE Chat とローカル CLI | 既定で入出力をサービスに保持しない。限定的な例外あり | 標準ポリシーでは使用しない | ローカル保存やセッション機能は別 |
| Business / Enterprise: GitHub.com と Mobile | 機能と現在のポリシーによる | 標準ポリシーでは使用しない | 対象の環境で履歴を確認 |
| GitHub Actions 上のクラウドエージェント | リポジトリの PR / セッション画面にセッションログを保持 | いいえ | 実行後に一時 runner を破棄。リポジトリの閲覧権限を持つユーザーと共有 |
| Individual（Free / Pro / Pro+ / Max） | 個人のプライバシー設定に準拠 | 個人のオプトアウト設定で変更可能 | ローカル IDE/CLI と個人アカウント設定 |

## 実際の仕組み

ロールアウト前に、組織設定と開発者のワークステーションの両方で、データ共有とセッションストレージの状態を確認、設定します。

まず、GitHub.com で組織のデータ管理を確認します。

1. **Enterprise > AI controls** または **Organization Settings > Copilot > Policies** を開きます。
2. すべての開発者が **Copilot Business** または **Copilot Enterprise** でプロビジョニングされたシートを使用していることを確認します（管理対象ノート PC で個人アカウントの使用をポリシーで禁止している場合は、企業の proxy/firewall で個人向け Copilot エンドポイントをブロックします）。
3. コンプライアンス要件で明示的な高評価 / 低評価の会話サンプル送信が禁止されている場合は、**Opt in to user feedback collection** を無効にしたままにします。また、規制対象チームでは **Editor preview features** も無効にしておきます。

次に、Linux または macOS の開発者ワークステーションで、ローカルセッションストレージと CLI の設定を調べます。

```sh
# Inspect local Copilot CLI session-state directory and permissions
ls -la ~/.copilot/session-state/

# Verify which Copilot CLI configuration keys are set
copilot config
```

3番目に、企業ネットワーク上でエンドポイントが分離されていることを確認します。Copilot は SKU ごとにエンドポイントを分けているため、ネットワーク管理者は Copilot の許可リストを参照し、企業の firewall が個人アカウントではなく Enterprise のガバナンス下にあるシートの通信だけを許可するよう設定できます。

:::predict 記載されたポリシーでは、Business の IDE 補完は既定で保持されません。一方、`~/.copilot/session-state/` にはローカル CLI の記録があり、Actions ベースのクラウドセッションログはリポジトリ閲覧者に見えます。どの観察が「学習に使わない」という説明と矛盾しますか。

**回答:** どれも矛盾しません。モデル学習、サービス側のプロンプト保持、ローカルのセッション保存、リポジトリから見えるクラウドセッションログは別々のデータ区分です。標準ポリシーでは Business と Enterprise のデータを基盤モデルの学習に使いませんが、すべてのセッション記録が存在しないという意味ではありません。
:::

```oca-lab
{
  "id": "ghc-l-3.1-session-retention-review",
  "type": "branch",
  "title": "学習利用とセッション保存を区別する",
  "prompt": "各記録をデータ区分に分けてから、プライバシー審査に回答します。",
  "trademark": "合成した証拠を使うGitHub Copilot管理・ワークフロー学習用の例題です。",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Business ユーザーには、サービス側では既定で保持されない IDE 補完、`~/.copilot/session-state/` にあるローカル CLI セッションファイル、リポジトリ閲覧者が参照できる GitHub Actions ベースのクラウドセッションログがあります。レビュー担当者はどう説明すべきですか。",
      "choices": [
        {
          "label": "ローカルとActionsのセッション記録は、Business データが基盤モデルの学習に使われる証拠である。",
          "verdict": "avoid",
          "outcome": "セッション保存とモデル学習は別のデータ上の問題であるため、これらの記録は学習利用を証明しません。",
          "explain": "学習、サービス側の保持、セッション記録を別の区分として扱います。"
        },
        {
          "label": "IDE補完が既定で保持されないため、セッション記録も存在しない。",
          "verdict": "avoid",
          "outcome": "この説明はIDE補完の保持ルールを、ローカルおよびクラウドのセッション保存に誤って適用しています。",
          "explain": "各サーフェスと記録の種類に応じて確認します。"
        },
        {
          "label": "説明された保存ルールの下でセッション記録が存在しても、標準ポリシーではBusinessとEnterpriseのデータを学習に使わない。",
          "verdict": "best",
          "outcome": "この結論は、すべてのセッションデータが存在しないとは主張せず、記載された区別を保っています。",
          "explain": "ポリシーの説明は学習に関するものです。ローカルおよびクラウドのセッション保存には別のルールがあります。",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "DPO は、ローカル CLI のプロンプトがエンタープライズ監査ログに表示されるか尋ねています。ロールアウト時の案内ではどう説明しますか。",
      "choices": [
        {
          "label": "監査ログでプロンプトの文面を検索し、結果がなければローカルファイルも存在しないと判断する。",
          "verdict": "avoid",
          "outcome": "監査ログはローカルプロンプトを記録しないため、検索結果から端末上のセッションファイルの有無は分かりません。",
          "explain": "そのサーフェスに該当する保存場所と管理策を使います。"
        },
        {
          "label": "セッションファイルを開き、その内容を監査チケットに貼り付ける。",
          "verdict": "avoid",
          "outcome": "セッション内容にはプロンプトやコードが含まれる場合があります。チケットへの複製は不要な露出を生みます。",
          "explain": "機密性のあるセッション内容を再掲せず、保存場所と適用される管理策を記録します。"
        },
        {
          "label": "ローカルCLIのプロンプトはその監査ログに表示されないと案内し、ローカルセッション保存を個別に確認して、記載された端末管理策を適用する。",
          "verdict": "best",
          "outcome": "これはローカルのセッションファイルとエンタープライズ監査イベントの境界に合っています。",
          "explain": "監査ログ、ローカルセッション状態、クラウドセッション履歴は別々の記録です。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **IDE の規則をほかの環境にも当てはめる**。プラン、機能、データ種別を確認してから保持要件を判断します。Web と Mobile の履歴は最新のポリシーを参照します。
- **ローカルの `~/.copilot/session-state/` ファイルが Enterprise の監査ログで確認できると思い込む**: ローカルの CLI および IDE のセッションファイルは開発者のワークステーション（または個人の同期ストレージ）に保存され、Enterprise の監査ログには表示されません。
- **開発者が会社のリポジトリで個人の Copilot Free/Pro アカウントを使うことを許可する**: 個人アカウントには、Business または Enterprise のシートに置き換えられない限り、企業のゼロトレーニング保証、コンテンツ除外、ポリシー制限は適用されません。
- **クラウドサンドボックスのセッションと GitHub Actions のセッションを混同する**: Actions を利用するクラウドセッションはデフォルトでリポジトリの共同作業者と共有されますが、クラウドサンドボックスのセッションはデフォルトで共有されません。
- **プレビュー機能を有効にしても GA と同じ SLA が適用されると思い込む**: プレビュー機能には異なる条件や挙動が適用される場合があります。組織全体で有効にする前に評価してください。
:::

:::exam-lens 試験のポイント
- Business と Enterprise で、IDE の入出力、ほかの環境、ローカルのセッション状態、利用状況データの既定の扱いを区別します。
- Business と Enterprise のプロンプトやコード断片は GitHub の基盤モデルのトレーニングに**使用されない**ことと、Individual の加入者は個人のオプトアウト設定で共有を管理することを把握します。
- セッションデータの保存先を区別します（ローカルの `~/.copilot/session-state/`、一時的な Actions runner、再開可能なクラウドサンドボックス）。
- 企業のガバナンスに、Business / Enterprise のシートとネットワーク / firewall による管理されていない個人向け Copilot プランのブロックが必要な理由を理解します。
:::

## まとめ

- Copilot のトラフィックはすべて HTTPS で送信されます。保持とトレーニングの規則はプランと利用環境によって異なります。
- GitHub の標準ポリシーでは Business と Enterprise の顧客データをモデル学習に使用しません。保持は機能、環境、データ種別ごとに確認します。
- ローカルの CLI/app セッション記録は `~/.copilot/session-state/` に保存されます。クラウドセッションは、一時的な Actions 環境または再開可能な分離サンドボックスで実行されます。
- 開発者を Individual から Business / Enterprise のシートに移行すると、企業のプライバシー保護とポリシーの適用を一貫させることができます。
