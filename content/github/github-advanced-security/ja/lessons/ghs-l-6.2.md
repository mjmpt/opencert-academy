---
id: ghs-l-6.2
exam: github-advanced-security
lang: ja
title: "Default setup、カスタムセキュリティ構成、および継承の設定"
summary: "GitHub recommended およびカスタムセキュリティ構成を適用し、新規リポジトリへのデフォルト割り当てを管理し、継承と強制による上書きを制御します。"
---

:::brief 250 個のエンジニアリングリポジトリにおける設定ドリフト
あるエンタープライズのプラットフォームチームは、以前はリポジトリ単位で手動によりセキュリティ機能を有効化していました。6 か月以内に、40 個の新規作成リポジトリが Push Protection なしで立ち上がり、18 個のリポジトリではローカルメンテナーによって Dependabot security updates がオフにされ、カスタム C++ ビルドを実行していた 12 個のリポジトリでは誰かが誤って高度な CodeQL ワークフローを上書きしようとした際にビルドが壊れました。明示的なデフォルトと継承ルールを備えた **GitHub security configurations** で標準化することで、カスタムパイプラインを壊さずに設定ドリフトを防止できます。
:::

## GitHub recommended とカスタムセキュリティ構成の比較

**security configuration** (セキュリティ構成) とは、Supply Chain Security、Code Security、および Secret Protection を網羅する有効化設定の再利用可能なテンプレートであり、組織所有者またはエンタープライズ所有者がリポジトリへ一括してアタッチします。

GitHub は **Organization Settings > Code security > Configurations** 配下に 2 種類の構成を提供しています。

1. **GitHub recommended 構成**: GitHub が保守する編集不可の組み込みベースラインです。リポジトリレベルの変更に対して設定をロック (`Enforce`) することなく、Dependency Graph、Dependabot アラート、Dependabot security updates、CodeQL Default setup (標準 `default` クエリスート)、シークレットスキャン、および Push Protection を有効にします。カスタムガバナンスルールなしで標準リポジトリを迅速にオンボーディングする場合に *GitHub recommended* を使用します。
2. **カスタムセキュリティ構成**: 各セキュリティ機能の正確なトグルを指定し、CodeQL Default setup のクエリスート (`default` vs. `security-extended`) とスレットモデルを選択し、**委任されたアラート却下**や**委任バイパス**を有効化し、非プロバイダー/汎用シークレット検出を有効化し、さらにそれらの設定を **Enforce** (強制) するかどうかを選択できる作成可能なテンプレートです。

| 構成機能 | GitHub recommended | カスタムセキュリティ構成 |
|---|---|---|
| **編集可能なトグル** | 不可 (GitHub 管理のベースライン) | 可能 (機能ごとに完全制御: `Enabled`、`Disabled`、または `Not set`) |
| **強制ロック** | 強制なし (リポジトリ管理者がローカル設定を変更可能) | 構成可能 (`Enforce` により管理対象設定をリポジトリ管理者による上書きからロック) |
| **CodeQL クエリスートの選択** | 標準 `default` スート | `default` または `security-extended`、さらに `remote` / `local` スレットモデルを選択 |
| **委任ワークフロー** | 標準デフォルトを使用 | 委任プッシュバイパスおよび委任アラート却下を明示的に構成 |
| **新規リポジトリへのデフォルト割り当て** | 組織デフォルトとして設定可能 | **パブリック**と**プライベート/内部**リポジトリで別々に組織デフォルトとして設定可能 |

## デフォルトの設定と `"Not set"` 継承の扱い

各カスタムセキュリティ構成では、個々の機能を次の 3 つの状態のいずれかに設定できます。

- **`Enabled`**: アタッチされたすべてのリポジトリで機能をオンにします (CodeQL Default setup の場合、上書き設定に従って Advanced setup が適切に処理されない限り Default setup を構成します)。
- **`Disabled`**: アタッチされたすべてのリポジトリで機能をオフにします。
- **`Not set`**: その機能の現在のリポジトリ設定を一切変更せずそのまま残します。

多様なリポジトリが混在する組織では、**`Not set`** を戦略的に使用することが不可欠です。200 個のリポジトリが CodeQL Default setup を使用し、15 個の C++ リポジトリがカスタム `.github/workflows/codeql.yml` の Advanced setup を実行していると仮定します。**Code scanning default setup: `Enabled`** の強制構成を無差別に取り付けると、スコープに応じて高度なワークフローと競合するか無効化してしまいます。代わりに、次の 2 つの構成を作成します。

1. **`Tier-1 Standard Apps`** (新規プライベート/内部リポジトリのデフォルトに設定): `Enforced`、**Secret Protection: Enabled**、**Push Protection: Enabled**、**Dependabot alerts & security updates: Enabled**、**Code scanning default setup: Enabled (`security-extended`)**。
2. **`Tier-1 Custom Build Apps`** (15 個の C++ リポジトリへ明示的に適用): `Enforced`、**Secret Protection: Enabled**、**Push Protection: Enabled**、**Dependabot alerts & security updates: Enabled**、**Code scanning default setup: `Not set`** (Secret Protection と Dependabot をロックしたまま、カスタム `.github/workflows/codeql.yml` ファイルには手を付けない)。

```json
{
  "name": "Tier-1 Custom Build Apps",
  "description": "Enforces Secret Protection and Dependabot while preserving custom CodeQL workflows",
  "enforcement": "enforced",
  "dependency_graph": "enabled",
  "dependabot_alerts": "enabled",
  "dependabot_security_updates": "enabled",
  "code_scanning_default_setup": "not_set",
  "secret_scanning": "enabled",
  "secret_scanning_push_protection": "enabled",
  "secret_scanning_validity_checks": "enabled"
}
```

:::exam-lens `"Not set"` と `"Enforced"` の相互作用
GH-500 では、**Enforced** 構成に関する 2 つのルールを覚えておいてください。
1. 明示的に **`Enabled`** または **`Disabled`** に設定されたフィールドのみが強制によってロックされ、**`Not set`** に設定されたフィールドはリポジトリ管理者の制御下に残ります。
2. ある構成を**新規作成リポジトリのデフォルト** (**パブリック**リポジトリと**プライベート/内部**リポジトリで個別に設定) としてマークすると、すべての新しいリポジトリは作成時点で自動的にその構成を継承し、セキュリティ機能がオンになる前に初回プッシュが行われるギャップを排除できます。
:::

## 構成と Default setup の大規模適用

セキュリティ構成経由または **Security Overview > Coverage** の **Bulk actions** 経由で数十または数百のリポジトリに CodeQL **Default setup** を一括有効化すると、GitHub は各リポジトリに対して自動事前適格性チェックを実行します。

- GitHub はリポジトリの検出された言語を検査します。
- リポジトリに**未対応言語**のみが含まれている場合や、すでに **Advanced setup** の CodeQL ワークフローを使用している場合、GitHub はビルドを静かに失敗させるのではなく、Default setup をきれいに適用できなかった理由を報告します。
- 適格な場合は、選択されたクエリスート (`default` または `security-extended`) とスレットモデル (`remote` または `remote, local`) で Default setup をプロビジョニングし、即座に初期ベースラインスキャンをキューに入れます。

事業部門全体へ展開する前に、GitHub REST API 経由でカスタム構成をプログラム的に検査および作成することもできます。

```bash
# GitHub CLI 経由で組織のカスタムセキュリティ構成を作成する
gh api -X POST /orgs/acme-org/code-security/configurations \
  -f name="Tier-1 Standard Apps" \
  -f description="Enforced Secret Protection, Dependabot, and CodeQL default setup" \
  -f dependency_graph="enabled" \
  -f dependabot_alerts="enabled" \
  -f dependabot_security_updates="enabled" \
  -f code_scanning_default_setup="enabled" \
  -f secret_scanning="enabled" \
  -f secret_scanning_push_protection="enabled" \
  -f secret_scanning_validity_checks="enabled" \
  -f enforcement="enforced"
```

**Security Overview > Coverage** から大規模に Default setup を展開する際は、最初に言語カバレッジ、アクティブ状態、または可視性でリポジトリをフィルタリングしてください。アーカイブ済みリポジトリや未対応言語のリポジトリを除外することで、ノイジーな適格性警告ではなく対応可能なビルド障害に展開診断を集中させることができます。

## 既存の高度なワークフローとの競合の解決

展開時によくある疑問は、すでにカスタム `.github/workflows/codeql.yml` ワークフローを実行しているリポジトリに対して、組織がセキュリティ構成を通じて **Code scanning default setup** を有効化したときに何が起こるかという点です。設計上、1 つのリポジトリで CodeQL Default setup と高度な CodeQL ワークフローを同時に実行することはできません。2 つの仕組みが同じ CodeQL アラートストアをめぐって競合するためです。

`code_scanning_default_setup` を `enabled` に設定する構成を適用すると、GitHub は既存の Advanced setup 構成を確認します。管理者が明示的に高度なセットアップを上書きすることを選択する (または古いワークフローファイルを切り離す) 場合を除き、GitHub はカスタムワークフローを保持するか競合するリポジトリをスキップし、ロールアウトサマリーに競合ステータスを報告します。標準的なマイクロサービスと特殊なコンパイル済みアプリケーションが混在する組織では、2 つの専用カスタム構成 (標準アプリには `Enabled`、カスタムワークフローリポジトリには `Not set`) を維持することで、手調整した C++ やカスタムクエリのパイプラインを誤って消去することなく予測可能な継承を実現できます。

また、エンタープライズレベルで作成されメンバー組織へ配布される **エンタープライズセキュリティ構成** を強制することもできます。エンタープライズ所有の構成により、企業内のすべての組織が同じ精査済みセキュリティベースラインから開始できる一方、エンタープライズポリシーが許可する範囲内で Organization Owner がローカルの非強制設定を管理したり組織固有の構成を割り当てたりできるようになります。

:::warning 強制構成はローカルリポジトリのトグルを上書きする
**Enforced** なカスタムセキュリティ構成がリポジトリにアタッチされると、リポジトリ管理者の **Settings > Code security** 画面では該当コントロールがグレーアウトされ、組織またはエンタープライズ構成によって管理されている旨の通知が表示されます。個別のリポジトリに一時的な例外 (アーカイブ予定のサービスで Dependabot security updates を無効化するなど) を与えるには、そのリポジトリを別の例外構成に切り離すか、強制テンプレート内の該当フィールドを `Not set` に設定する必要があります。
:::

:::predict 確認前に予測してみましょう: あなたの組織が `Push protection: Enabled`、`Code scanning default setup: Not set`、`Enforcement: Enforced` のカスタム構成 `Baseline-Dev` を作成し、新規プライベートリポジトリのデフォルトに設定しました。新しいリポジトリ `billing-worker` が作成され、Repository Admin が Settings を開いて Push Protection をオフにし、CodeQL Default setup を有効化しようとしています。どちらの操作が成功しますか。
Push Protection をオフにする操作は、Push Protection が `Enforced` な構成内で明示的に `Enabled` になっているため**ブロックされます**。CodeQL Default setup の有効化は、`Baseline-Dev` 内で `code_scanning_default_setup` が `Not set` になっておりリポジトリ管理者がローカルで CodeQL を構成する自由が残されているため**成功します**。
:::

250 リポジトリのエンジニアリング環境に立ち返ると、プラットフォームチームは強制カスタム構成を**すべての新規作成プライベートおよび内部リポジトリのデフォルト**として割り当て、235 個のマイクロサービスに標準構成を適用し、15 個のカスタム C++ リポジトリには `code_scanning_default_setup: not_set` の第 2 の強制構成を適用することで、Secret Protection と Dependabot をロックしたまま高度なワークフローをそのまま維持できました。
