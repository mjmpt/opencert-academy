---
id: ghs-l-3.3b
exam: github-advanced-security
lang: ja
title: "高度な Dependabot version updates、グループ化、クールダウン、および自動トリアージ"
summary: "グループ化された更新、リリース クールダウン、ignore ルール、プライベートレジストリを備えた本番向け .github/dependabot.yml を作成し、自動却下・自動トリアージルールで Dependabot アラートのノイズを絞り込みます。"
---

:::brief 火曜の PR ノイズとサプライチェーン侵害防御
プラットフォームチームが、npm Web アプリと 12 個の GitHub Actions ワークフローを含むモノレポで基本的な Dependabot version updates をオンにしました。すると 1 週間以内に Dependabot がマイナーおよびパッチリリース向けに 26 本もの別々のプルリクエストを開き、CI ランナーとレビュアーが逼迫しました。さらに悪いことに、セキュリティアーキテクチャ部門からは、メンテナーが不正リリースを取り下げる前の短時間のレジストリ乗っ取りに対する露出を減らすため、公開後数時間以内の新しい npm パッケージを Dependabot が自動提案しないようにする猶予期間を設けること、かつ開発専用の Dependabot アラートノイズを管理可能な水準に抑えることが求められています。
:::

## `.github/dependabot.yml` の基本構造

**Dependabot version updates** は、既知の脆弱性が存在しない場合でもパッケージや GitHub Actions を先回りして最新に保ちます。トグルから有効化する Dependabot security updates とは異なり、version updates はリポジトリの **デフォルトブランチ** に `.github/dependabot.yml` をコミットすることによってのみ有効になります。

すべての `dependabot.yml` ファイルには `version: 2` と `updates:` リストが必要であり、各エントリで次の 3 つの必須キーを宣言します。

1. **`package-ecosystem`**: パッケージマネージャーまたはエコシステム識別子 (`npm`、`pip`、`maven`、`gomod`、`cargo`、`docker`、`terraform`、`github-actions` など)。
2. **`directory`** (またはモノレポ向けの **`directories`** リスト): リポジトリルートからのマニフェストまたはワークフローファイルの相対位置 (例: `"/"`、`"/apps/web"`、または `["/services/auth", "/services/billing"]`)。
3. **`schedule.interval`**: 実行間隔 (`daily`、`weekly`、`monthly`、`quarterly`、`semiannually`、`yearly`、または `cron`)。オプションで `day`、`time`、`timezone` キーを指定できます。

アプリケーションライブラリと並行してサードパーティのワークフローアクション (`actions/checkout` や `actions/dependency-review-action` など) も最新のパッチ適用状態に保てるよう、`directory: "/"` を対象とする専用の `package-ecosystem: "github-actions"` ブロックを忘れずに追加してください。

## `groups`、`cooldown`、`ignore` による PR 数とサプライチェーンリスクの抑制

未調整の version updates は古いパッケージごとに 1 本の PR を生成します。成熟したチームは `.github/dependabot.yml` 内で `groups`、`cooldown`、`ignore`、`open-pull-requests-limit` を組み合わせて、26 本のうるさい PR を週 1 回の整ったバンドルへ集約します。

| `dependabot.yml` オプション | 目的 | security updates にも影響するか | 動作例 |
|---|---|---|---|
| **`groups`** | パターン、依存タイプ、更新タイプごとに複数パッケージの更新を 1 つのグループ化 PR に統合 | はい (`applies-to: security-updates` 設定時、または grouped security updates 有効時) | すべての `minor` と `patch` npm 更新を週 1 本の PR にまとめる |
| **`cooldown`** | 新規公開されたパッケージバージョンに対するバージョンアップデート PR の作成を遅延 | いいえ (セキュリティパッチは迅速に着地させる必要があるため) | 新規リリースされたバージョンの PR を作成する前に 7 日間 (`default-days: 7`) 待機 |
| **`ignore`** | 指定したパッケージやバージョン範囲 (`semver-major`、`semver-minor`、`semver-patch`) をスキップ | はい (一致するバージョン範囲に対して) | 計画スプリントまで `react` の `version-update:semver-major` を無視 |
| **`open-pull-requests-limit`** | エコシステムエントリごとの同時オープンなバージョンアップデート PR の上限を設定 (デフォルト 5) | いいえ (security updates は別枠の PR クォータを使用) | バージョン PR を一時停止するには `open-pull-requests-limit: 10` または `0` を設定 |
| **`allow`** | リストされた `dependency-name` または `dependency-type` (`direct`、`indirect`、`production`、`development`) のみに更新を制限 | はい | 安定性重視のサービスで `production` 依存関係のみを更新 |
| **`registries`** | Dependabot シークレットを使用してプライベート npm、Maven、PyPI、または Docker レジストリへ認証 | はい | GitHub Packages または Artifactory から社内 `@octo/*` パッケージを取得 |

特に **`cooldown`** オプション (`default-days`、`semver-major-days`、`semver-minor-days`、`semver-patch-days`、`include`、`exclude`) に注目してください。攻撃者がメンテナーの npm や PyPI アカウントを侵害して毒入りパッチバージョンを公開した場合、悪意あるリリースは 24 から 72 時間以内に検出され非公開化されることが多くあります。通常のバージョンアップデートに 5 日または 7 日の `cooldown` を設定すると、Dependabot が未検証の真新しいリリースを急いで PR キューに入れるのを防ぎつつ、**security updates** はクールダウン遅延をバイパスするため、検証済みの CVE 修正は引き続き即座に届きます。

:::exam-lens `groups` 内の `applies-to` と `multi-ecosystem-groups` の知識
GH-500 では、`groups` 設定の細部に注意を払ってください。
- デフォルトでは、`updates` エントリ内の `groups` ルールは **`version-updates`** に適用されます (`applies-to: security-updates` を明示的に設定するか、grouped security updates を有効にしない限り)。
- トップレベルの **`multi-ecosystem-groups`** を使用すると、アプリケーションが複数のマニフェストにまたがる場合に、エコシステム横断の更新 (一致する Docker ベースイメージと Python パッケージの更新など) を単一の調整された PR にバンドルできます。
- **`open-pull-requests-limit: 0`** を設定すると、そのエコシステムの Dependabot **version updates** は無効になりますが、`labels`、`assignees`、`registries` のような `.github/dependabot.yml` の設定を引き続き **security updates** の制御に利用できます。
:::

## 自動トリアージルールによる Dependabot アラートノイズの絞り込み

グループ化がプルリクエストのノイズを減らすのに対し、**Dependabot 自動却下および自動トリアージルール (auto-dismiss and auto-triage rules)** は、脆弱性スキャンをオフにすることなく Security タブ上の **アラート** ノイズを減らします。

- **GitHub キュレーションのプリセットルール**: Organization は GitHub 組み込みのルールを有効にして、影響の低いアラート (たとえば開発専用依存関係における特定の脆弱性や、標準的な使用法では影響しにくいアラート) を自動的に却下し、チームが本番リスクに集中できるようにします。
- **カスタム自動トリアージルール** (Organization レベルで **GitHub Code Security** とともに利用可能): Security manager は、**CVE/GHSA ID**、**CWE**、**深刻度**、**EPSS スコア**、**パッケージ名**、**エコシステム**、または **依存関係スコープ** (`development` 対 `runtime`) などのメタデータフィールドに一致するカスタムルールを定義します。一致したアラートは自動的に却下 (`tolerable_risk`、`not_used` など) したり優先対応フラグを付けたりでき、状況が変わった場合は Security タブで確認および取り消しが可能です。

:::warning `dependabot.yml` の `ignore` と自動トリアージルールの違い
`.github/dependabot.yml` に `ignore` エントリを追加しても、Security タブ上の Dependabot アラートは却下も非表示も**されません**。停止されるのは自動 PR の作成のみです。逆に、Organization の **自動トリアージルール** は一致する **アラート** を自動的に却下します (これにより、それらの却下済みアラートに対するセキュリティアップデート PR も抑止されます)。自動 PR なしで脆弱性アラートを手動追跡したい場合は `ignore` を選び、Organization として一定クラスのアラートを正式に受容または除外する場合は自動トリアージルールを使用してください。
:::

## コードラボ: `.github/dependabot.yml` でのグループ化更新とクールダウンの構成

以下の `.github/dependabot.yml` 構成を完成させ、週次で `npm` (`/apps/web`) と `github-actions` (`/`) の両方を監視し、7 日間のリリース `cooldown` を追加し、minor/patch の npm 更新をグループ化して、オープンな npm プルリクエスト上限を 5 に設定してください。

```oca-lab
{
  "id": "ghs-l-3-3b-dependabot-yml",
  "type": "code",
  "lang": "yaml",
  "file": ".github/dependabot.yml",
  "title": "クールダウン付きのグループ化された Dependabot version updates の構成",
  "prompt": ".github/dependabot.yml を更新し、version を 2、npm が /apps/web を週次 (weekly) で 7 日間のクールダウン付きで監視し、minor/patch 更新を npm-minor-patch 配下にグループ化し、open-pull-requests-limit を 5 にし、github-actions を / で週次監視するように設定してください。",
  "trademark": "GitHub Dependabot ドキュメントに基づく構成例です。GitHub は GitHub, Inc. の商標です。OpenCert Academy は GitHub と提携しておらず、GitHub による承認も受けていません。",
  "starter": "version: TODO\nupdates:\n  - package-ecosystem: \"npm\"\n    directory: \"/apps/web\"\n    schedule:\n      interval: \"TODO\"\n    open-pull-requests-limit: TODO\n    cooldown:\n      default-days: TODO\n    groups:\n      npm-minor-patch:\n        update-types:\n          - \"minor\"\n          - \"patch\"\n  - package-ecosystem: \"TODO\"\n    directory: \"/\"\n    schedule:\n      interval: \"weekly\"\n",
  "hint": "version: 2、interval: \"weekly\"、open-pull-requests-limit: 5、cooldown default-days: 7、2 つ目の package-ecosystem: \"github-actions\" を設定してください。",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "すべての TODO プレースホルダーを必要な Dependabot v2 構成値に置き換えてください。"
    }
  ],
  "tests": [
    {
      "name": "Dependabot 構成バージョンを 2 に設定している",
      "mustMatch": "^version: +2 *\\r?$",
      "okMsg": "トップレベルの version: 2 が現在の Dependabot スキーマに一致しています。",
      "failMsg": ".github/dependabot.yml の先頭に version: 2 を設定してください。"
    },
    {
      "name": "週次の npm 更新をスケジュールし、オープン PR 上限を 5 に設定している",
      "mustMatch": "interval: +[\"']?weekly[\"']?[\\s\\S]*open-pull-requests-limit: +5",
      "okMsg": "週次スケジュールと PR 上限によりプルリクエスト数が予測可能に保たれます。",
      "failMsg": "schedule.interval を \"weekly\"、open-pull-requests-limit を 5 に設定してください。"
    },
    {
      "name": "npm 更新に 7 日間のリリースクールダウンを追加している",
      "mustMatch": "cooldown:\\s*\\r?\\n\\s+default-days: +7",
      "okMsg": "7 日間のクールダウンにより新規公開リリースのバージョン PR が遅延されます。",
      "failMsg": "cooldown default-days: 7 を設定してください。"
    },
    {
      "name": "github-actions の package-ecosystem を含めている",
      "mustMatch": "package-ecosystem: +[\"']?github-actions[\"']?",
      "okMsg": "github-actions エコシステムによりワークフローアクションのバージョンが最新に保たれます。",
      "failMsg": "2 つ目の package-ecosystem を \"github-actions\" に設定してください。"
    }
  ]
}
```

## CLI による Dependabot 更新ジョブステータスの確認

`.github/dependabot.yml` を `main` にマージした後、`gh` CLI を使用して GitHub が構文エラーなしでファイルを解析したか確認し、オープンな Dependabot PR を検査します。

```bash
# リポジトリ内で Dependabot が作成したオープンなプルリクエストを一覧表示する
gh pr list --repo octo-web/monorepo --author "app/dependabot" \
  --json number,title,headRefName,createdAt

# デフォルトブランチに .github/dependabot.yml が存在することを確認する
gh api repos/octo-web/monorepo/contents/.github/dependabot.yml \
  --jq '{name: .name, path: .path, html_url: .html_url}'
```

また、リポジトリ UI の **Insights** > **Dependency graph** > **Dependabot** も確認し、最終更新チェックのタイムスタンプや YAML 解析警告、プライベートレジストリの認証エラーがないか確認してください。

:::predict 確認前に予測してみましょう: `npm` 向けの `.github/dependabot.yml` に `cooldown: { default-days: 7 }` を追加したところ、2 日後にセキュリティ研究者が新規公開のクリティカル CVE を修正する `lodash@4.17.21` を公開し、Dependabot アラートが発生しました。`cooldown` は `lodash` に対する Dependabot のセキュリティアップデート PR を 7 日間遅らせますか。
いいえ。**`cooldown` は Dependabot version updates に適用される** ものであり、Dependabot security updates には適用されません。`lodash` にはオープンな Dependabot セキュリティアラートがありパッチ適用済みバージョンが存在するため、Dependabot security updates は 7 日間のバージョンアップデートクールダウンを待たずに迅速にパッチ PR を作成します。
:::

## PR 量とアラートノイズの統制

火曜日のプラットフォームエンジニアリングからの要望への対応は次のとおりです。

- **日常的な更新をバンドルする**: `weekly` スケジュールで `npm` と `github-actions` 全体にわたり `minor` と `patch` 更新の `groups` を定義し、`open-pull-requests-limit: 5` と組み合わせることで、26 本の個別 PR を予測可能な週次バッチへ集約します。
- **危険な新規リリースを緩衝する**: `cooldown: { default-days: 7 }` を追加して、セキュリティアップデートをブロックすることなく、バージョンアップデートが新規公開リリースの提案まで 1 週間待機するようにします。
- **対応不要なアラートを中央でフィルタリングする**: Organization レベルで GitHub Code Security のカスタム **自動トリアージルール** を有効化し、監査上の可視性を保ちつつ文書化された低リスクの `development` スコープアラートを自動却下します。
