---
id: ghs-l-3.1
exam: github-advanced-security
lang: ja
title: "Dependency graph、GitHub Advisory Database、および SBOM エクスポート"
summary: "GitHub がマニフェスト、ロックファイル、Dependency Submission API からどのように dependency graph を構築し、GitHub Advisory Database と照合して SPDX SBOM をエクスポートするかを理解します。"
---

:::brief エンタープライズ顧客の調達アンケート
あるエンタープライズのヘルスケア顧客が、契約更新の前に自社の Java および Node.js バックエンドサービスについて機械可読な **Software Bill of Materials (SBOM)** を要求してきました。リリースマネージャーが Java リポジトリから SBOM をエクスポートしたところ、`pom.xml` に記載された 14 個の直接パッケージしか表示されず、Maven がビルド時に取得する 110 個の推移的ライブラリが欠落していました。一方で、Node.js サービスはネストされたすべての依存関係をきれいにエクスポートできています。GitHub が **dependency graph** を構築する仕組みを理解すれば、この差異の原因が即座に判明します。
:::

## GitHub による dependency graph の構築方法

**dependency graph** は、Dependabot alerts、Dependabot security updates、Dependency Review、および SBOM エクスポートの基盤です。すべての GitHub プランで利用可能 (パブリックリポジトリではデフォルト有効、プライベートリポジトリではリポジトリまたは Organization レベルでオプトイン) であり、リポジトリの **デフォルトブランチ** について 2 つの関係性を追跡します。

- **Dependencies (依存関係)**: リポジトリが依存しているアップストリームのエコシステム、ライブラリ、GitHub Actions ワークフロー。
- **Dependents (依存元)**: 自リポジトリに依存している GitHub 上のパブリックまたはインターナルリポジトリとパッケージ (パッケージが公開・追跡されている場合に表示)。

GitHub は 3 つの異なる入力メカニズムを用いて dependency graph を生成し、それぞれ **直接 (direct)** パッケージと **推移的 (transitive / indirect)** パッケージの可視性レベルが異なります。

| 入力ソース | 主なファイルまたはメカニズム | 直接依存関係 | 推移的依存関係 | 正確な固定バージョン |
|---|---|---|---|---|
| **マニフェストファイルのみ** | `package.json`、`pom.xml`、`requirements.txt`、`pyproject.toml` | あり | なし (ロックファイルまたはビルド送信が存在しない限り) | バージョン範囲 (`^4.18.0` など) であることが多い |
| **ロックファイル** | `package-lock.json`、`yarn.lock`、`pnpm-lock.yaml`、`go.sum`、`Cargo.lock`、`poetry.lock` | あり | あり | あり (解決済みの正確なバージョン) |
| **Dependency Submission API** | ビルド時に依存関係スナップショットを投稿する CI ワークフローやビルドツール (Maven/Gradle プラグイン、Go/C++ 検出器) | あり | あり (実際のビルド中に解決) | あり (ビルドフラグと OS マトリクスを反映) |

`pom.xml` は直接依存関係のみを宣言しており、標準でコミットされるロックファイルを持たないため、GitHub の静的パーサー単体ではそれら 14 個の直接 Java アーティファクトしか認識できません。Maven または Gradle の依存関係送信アクションを使用する GitHub Actions ワークフロー (あるいは GitHub Code Security におけるサポート対象エコシステム向けの **automatic dependency submission**) を実行すると、ビルド中に完全な Maven 依存関係ツリーが解決されて GitHub の **Dependency Submission API** へスナップショットが送信され、110 個すべての推移的依存関係がグラフに取り込まれます。

:::exam-lens ロックファイルとビルドスナップショットがアラート精度を左右する理由
GH-500 では、Node.js や Go のリポジトリは脆弱な推移的ライブラリに対する Dependabot アラートを受信するのに、Maven や Gradle のリポジトリでは推移的な脆弱性を見逃す理由が問われることがあります。`package-lock.json` や `go.sum` の静的解析は推移的パッケージを自動的に検出しますが、コミットされたロックファイルを持たないエコシステム (Maven、Gradle、C/C++ ビルドなど) では、推移的依存関係を捕捉するために CI ビルド中の **Dependency Submission API** が必要になります。
:::

## GitHub Advisory Database でのパッケージ照合

dependency graph がパッケージ座標 (エコシステム、パッケージ名、バージョン) を把握すると、GitHub はそれらを **GitHub Advisory Database** と継続的に照合します。生の CVE フィード単体とは異なり、GitHub Advisory Database は精査された複数のインテリジェンスストリームを統合しています。

1. **GitHub レビュー済みアドバイザリ**: GitHub セキュリティ研究者が精査し、検証済みパッケージ名、正確な影響バージョン範囲、パッチ適用済みバージョン、CVSS スコア、CWE 分類、および標準の **CVE** ID と並んだエコシステム固有の **GHSA** 識別子を付与した情報。
2. **National Vulnerability Database (NVD) およびベンダーアドバイザリ**: サポート対象パッケージエコシステム (`npm`、`pip`、`maven`、`nuget`、`rubygems`、`go`、`cargo`、`composer`、`pub`、`actions` など) へマッピングされた情報。
3. **マルウェアアドバイザリ**: パブリックレジストリへ公開された悪意あるパッケージをフラグするエントリ (チームが即座に除去できるよう通常クリティカル深刻度が割り当てられます)。

GitHub がデータベースにアドバイザリを追加・更新したとき、またはデフォルトブランチへのプッシュによってマニフェスト、ロックファイル、送信済み依存関係スナップショットが変更されたときはいつでも、Dependabot はスケジュールされた CI ジョブを待つことなく dependency graph を再評価します。

:::warning フォークおよびベンダリングされたコードの制約
dependency graph が解析するのは、認識されたパッケージマニフェスト、ロックファイル、GitHub Actions ワークフローファイル (`.github/workflows/*.yml`)、および Dependency Submission API スナップショットです。チームがサードパーティの C ライブラリや JavaScript バンドルをマニフェストやビルドスナップショットなしで `vendor/` に直接コピーした場合、dependency graph はそのベンダリングされたコピーを自動的にインベントリ登録**しません**。
:::

## SPDX Software Bills of Materials (SBOM) のエクスポート

大統領令 14028、FDA 医療機器ガイドライン、エンタープライズ調達アンケートなどのコンプライアンス基準では、機械可読な **SBOM** の提出がますます求められています。GitHub は任意のリポジトリの dependency graph を業界標準の **SPDX** (System Package Data Exchange) JSON 形式で、リポジトリ UI (**Insights** > **Dependency graph** > **Export SBOM**) または REST API から直接エクスポートできます。

エクスポートされる各 SPDX ドキュメントには以下が含まれます。

- **ドキュメントメタデータ**: `spdxVersion` (`SPDX-2.3`)、作成タイムスタンプ、作成ツール (`GitHub.com-Dependency-Graph`)、およびドキュメント名前空間。
- **Packages 配列**: 追跡されているすべての依存関係の名前、解決済み `versionInfo`、宣言/検出された `licenseConcluded` または `licenseDeclared` (レジストリメタデータから取得可能な場合)、および **Package URL (`purl`)** 外部参照 (例: `pkg:npm/express@4.19.2`)。
- **Relationships**: ルートリポジトリパッケージを直接コンポーネントおよび推移的コンポーネントに結び付ける `DESCRIBES` および `DEPENDS_ON` エッジ。

SBOM の完全性は基盤となる dependency graph の完全性に依存することを忘れないでください。リポジトリがロックファイルやビルド時の依存関係送信を省略していると、エクスポートされた SPDX JSON でも推移的コンポーネントが欠落します。また、SBOM をエクスポートしておくと、調達チームやインシデント対応チームはゼロデイ公開時に時点ごとのインベントリをオフラインで照会でき、過去のタグを再クローンしたり古いコンテナイメージを再ビルドしたりすることなく、アーカイブ済みのすべてのリリース SBOM から新たに対象となったパッケージ名とバージョンを検索できます。エンタープライズポートフォリオ全体で SBOM の完全性を評価する際は、すべてのコンパイル対象サービスがリリースタグ付けの前にスナップショットを生成していることを確認してください。

:::predict 確認前に予測してみましょう: リポジトリでロックファイルなし・固定されていない `>=` 範囲の `requirements.txt` を使用しており、`Dependabot` が有効になっています。GitHub は SPDX SBOM をエクスポートできますか。また、エクスポートされた `packages` リストにはどのような制約が現れますか。
GitHub は静的マニフェストパーサーによって直接依存関係を抽出できるため、`requirements.txt` から SPDX JSON SBOM をエクスポート**できます**。ただし、ロックファイルまたは Dependency Submission API のビルドスナップショットがないため、SBOM には正確な解決済みバージョンや **推移的** Python 依存関係ではなく、宣言された制約文字列を伴う **直接** パッケージのみが記載されます。
:::

## CLI を使用した dependency graph の検査と SBOM のエクスポート

プラットフォームおよびリリースエンジニアは `gh api` を使用してリリースパイプライン全体で SBOM 収集を自動化し、タグ付けされたすべてのリリースで検証済みの SPDX アーティファクトをアーカイブします。

```bash
# リポジトリの現在の dependency graph を SPDX JSON としてエクスポートする
gh api /repos/octo-health/patient-portal/dependency-graph/sbom > sbom-patient-portal.spdx.json

# エクスポートされた SPDX SBOM からパッケージ数とサンプル PURL を要約する
jq '{
  spdxVersion: .sbdxVersion // .sbom.spdxVersion,
  name: .sbom.name,
  packageCount: (.sbom.packages | length),
  samplePackages: (.sbom.packages[:5] | map({name: .name, version: .versionInfo, license: .licenseConcluded}))
}' sbom-patient-portal.spdx.json

# リポジトリメタデータ経由で自動 dependency graph が有効か確認する
gh api repos/octo-health/patient-portal \
  --jq '{dependency_graph: .security_and_analysis.dependency_graph.status}'
```

REST エンドポイント `/repos/{owner}/{repo}/dependency-graph/sbom` は、SPDX ペイロードをトップレベルの `.sbom` オブジェクトでラップして返す点に注意してください。リリース自動化で `.sbom` を展開すると、下流のコンプライアンススキャナーや顧客提供ポータルですぐに利用できる独立した SPDX 2.3 JSON ドキュメントが得られます。

## ヘルスケア調達 SBOM ギャップの解消

契約更新前に Node.js と Java の両サービスについて完全な SBOM を提供するための対策は次のとおりです。

- **Node.js サービス**: `package-lock.json` を `main` にコミットして同期を維持します。GitHub のネイティブパーサーがすでに SPDX エクスポート内に直接および推移的 npm パッケージを取り込んでいます。
- **Java サービス**: CI ビルド中に Maven 依存関係ツリーを解決し、**Dependency Submission API** 経由でスナップショットを投稿する GitHub Actions ワークフローステップを追加します (または GitHub Code Security を使用している場合は Java 向けの automatic dependency submission を有効にします)。
- **リリースアーカイブ**: リリースワークフロー内で `gh api /repos/{owner}/{repo}/dependency-graph/sbom` を実行し、署名済みビルドアーティファクトと並べて完全な `.sbom` SPDX JSON を保存します。
