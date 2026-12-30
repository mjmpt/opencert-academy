---
id: ghs-l-5.1
exam: github-advanced-security
lang: ja
title: "CVE、CWE、および GitHub Advisory Database の修正ワークフローのマッピング"
summary: "CVE、CWE、GHSA の各識別子を区別し、レビュー済み GitHub Advisory Database メタデータをトリアージに活用して、プライベートフォーク経由でリポジトリのセキュリティアドバイザリを調整します。"
---

:::brief 誤分類されたアドバイザリのインシデント事後検証
四半期ごとの脆弱性レビューにおいて、あるアプリケーションセキュリティチームは同じ日に 2 つのアラートを受け取りました。1 つは Java ロギング依存関係の `GHSA-jfh8-c2jp-5v3q` (`CVE-2021-44228`) を参照する Dependabot アラート、もう 1 つは社内シリアライゼーションヘルパー内の `CWE-502` (`java/unsafe-deserialization`) がタグ付けされた CodeQL アラートです。若手エンジニアが社内ヘルパー用の CVE パッチを探そうとし、CVE ID だけが重要だと思い込んで GHSA 識別子を無視してしまいました。弱点クラスと公開パッケージ脆弱性を明確に分離することで、両方の修正トラックを即座に整理できます。
:::

## CVE、CWE、および GHSA 識別子の区別

GitHub Code Security と Supply Chain Security にまたがるセキュリティアラートは、3 つの相互補完的な分類標準に依存しています。これらを互換性のあるものとして混同すると、ライブラリのアップグレードとファーストパーティソースのパッチのどちらにルーティングすべきか判断が遅れます。

- **CVE (Common Vulnerabilities and Exposures)**: CVE Numbering Authority (CNA) によって**特定の公開されたソフトウェアパッケージまたは製品における特定の脆弱性**に割り当てられる標準化された識別子 (`CVE-2024-3094` など) です。ベンダーやメンテナーがパッチ済みパッケージバージョンをリリースするため、Dependabot アラートやサードパーティのコンテナスキャナーは CVE を参照します。
- **CWE (Common Weakness Enumeration)**: **根本的なソフトウェアの弱点クラス**の分類体系 (SQL インジェクションの `CWE-89`、クロスサイトスクリプティングの `CWE-79`、信頼できないデータのデシリアライゼーションの `CWE-502` など) です。ファーストパーティのカスタムアプリケーションコードには公開 CVE が付くことはほとんどないため、CodeQL ルールはアラートに CWE ID をタグ付けします。開発者は上流パッケージを上げるのではなく、コードパターン自体を修正します。
- **GHSA (GitHub Security Advisory)**: **GitHub Advisory Database** 内における GitHub ネイティブの識別子 (`GHSA-xxxx-xxxx-xxxx` など) です。GitHub が追跡するすべてのパッケージアドバイザリには、CVE がすでに発行されているかどうかにかかわらず GHSA ID が付与されます。多くのアドバイザリは GHSA ID とマッピングされた CVE ID の両方を持ち、さらに欠陥カテゴリを示す CWE タグも備えています。

| 識別子 | 対象範囲 | 主な GitHub ソース | 一般的な修正アクション |
|---|---|---|---|
| **CVE** | リリースされたサードパーティまたはオープンソース成果物における特定の欠陥 | Dependabot アラート、Advisory Database | パッチ済みバージョンへ依存関係をアップグレード、またはベンダーの回避策を適用 |
| **CWE** | 言語を問わない一般的なコーディング上の弱点パターン | CodeQL アラート、SARIF ルール、Advisory メタデータ | ファーストパーティコードをリファクタリング (クエリのパラメーター化、入力検証、危険なシンクの除去) |
| **GHSA** | GitHub Advisory Database 内の正規アドバイザリレコード | Dependabot アラート、Repository Security Advisories | エコシステムの影響範囲、パッチ済みバージョン、CVSS/EPSS コンテキストを追跡 |

:::exam-lens 識別子と GitHub ツールの対応付け
GH-500 の問題では、カスタムアプリケーションコードに付与された **CWE** タグは **CodeQL / Code Security** による修正 (コード編集と Autofix) を指します。マニフェストやロックファイル (`pom.xml`、`package-lock.json`) にマッピングされた **CVE** または **GHSA** レコードは、**Dependabot / Supply Chain Security** (バージョンアップとセキュリティアップデート) を指します。
:::

## GitHub Advisory Database の内部構造

**GitHub Advisory Database** は、National Vulnerability Database (NVD)、エコシステムフィード (npm、PyPI、Maven、NuGet、RubyGems、Go、Rust、Composer、Actions、Swift、Erlang など)、メンテナーが公開したリポジトリアドバイザリ、および GitHub のセキュリティキュレーションチームからの脆弱性インテリジェンスを集約しています。

GitHub はグローバルアドバイザリを 2 つの階層に分けています。

1. **GitHub レビュー済みアドバイザリ (GitHub-reviewed advisories)**: 正確性、厳密な影響セマンティックバージョン範囲、パッチ済みバージョン、CWE マッピング、および CVSS スコアについて GitHub のセキュリティアナリストがキュレーションおよび検証したものです。**Dependency Graph を使用するリポジトリで Dependabot アラートを生成するのは、GitHub レビュー済みアドバイザリのみです。** このキュレーションにより、未検証のノイジーなフィードが大量の誤検知アラームをエンジニアリングチームに送り付けるのを防いでいます。
2. **未レビューアドバイザリ (Unreviewed advisories)**: NVD などの外部ソースから自動インポートされたエントリー (非エコシステムソフトウェア、OS パッケージ、または不完全なバージョンメタデータを含むことが多い) であり、GitHub アナリストのレビューがまだ完了していません。Dependabot アラートを自動発生させることなく、脅威インテリジェンス向けにグローバルデータベースや API 経由で検索できます。

各レビュー済みアドバイザリは、構造化された修正コンテキストを公開しています。

- **エコシステムとパッケージ座標** (`npm`、`maven`、`pip`、`go` など) に加え、厳密な **影響を受けるバージョン範囲** と **最初にパッチが適用されたバージョン (first patched version)**。
- **CVSS ベクターと重大度** (`Critical`、`High`、`Medium`、`Low`)。さらに Dependabot では **EPSS (Exploit Prediction Scoring System)** 確率と **既知の悪用された脆弱性 (KEV)** コンテキストが補完され、チームは発生確率の低い理論上の問題よりも、到達可能で実際に標的にされている欠陥を優先できます。
- **マルウェア分類**: GitHub レビュー済みアドバイザリは悪意のあるパッケージにもフラグを立てます (従来の CVE を待たずに直接 GHSA ID が割り当てられることがよくあります)。これにより、チームは無害なパッチアップグレードを探すのではなく、侵害された依存関係を即座に削除できます。

```bash
# GitHub CLI でレビュー済みアドバイザリを直接照会する
gh api /advisories/GHSA-jfh8-c2jp-5v3q \
  --jq '{ghsa_id, cve_id, severity, cwes: [.cwes[].cwe_id], vulnerabilities: [.vulnerabilities[] | {package: .package.name, patched: .first_patched_version}]}'
```

## アラートとアドバイザリを横断するエンドツーエンドの修正ワークフロー

脆弱性を一貫して解決するには、検出シグナルをプライベートリポジトリおよび上流のオープンソースプロジェクト全体での協調的な修正に結び付ける必要があります。

**社内のファーストパーティコードおよび下流のコンシューマー** に対して、チームは統一された 4 段階の修正ループに従います。

1. **検出とエンリッチメント**: リポジトリの **Security** タブおよび組織の **Security Overview** 内で、CodeQL アラート (CWE タグ付きのファーストパーティ欠陥)、Dependabot アラート (GHSA/CVE 依存関係エクスポージャー)、および Secret Protection アラートを統合します。
2. **コンテキスト化**: 依存関係については、脆弱なパッケージが本番ランタイム依存関係にあるか開発専用テストツールにあるか (`scope`) を調べ、EPSS 悪用可能性を確認し、パッチ済みバージョンが存在するかを検証します。CodeQL の検出結果については、**Show paths** データフローグラフをソースからシンクまで追跡します。
3. **修正**: Dependabot security updates (`first_patched_version` へ更新する自動プルリクエスト) を適用するか、CodeQL の CWE 検出結果に対して Copilot Autofix または手動コードリファクタリングを適用します。
4. **検証とクローズ**: CI テストと Code Security PR チェックが合格したらマージし、デフォルトブランチ上でアラートが `fixed` に遷移することを確認します。

自社組織が **オープンソースパッケージまたは共有社内ライブラリを保守しており** 脆弱性報告を受け取った場合、パッチ未適用のバグを公開 Issue に投稿すると、修正が存在する前に下流ユーザーを危険にさらしてしまいます。代わりに、GitHub は **Repository Security Advisories** と **Private Vulnerability Reporting** を提供しています。

1. **Private Vulnerability Reporting の有効化**: 外部の研究者が公開 GitHub Issue を開く代わりに、**Security > Advisories** 配下から構造化されたドラフトアドバイザリを非公開で提出できるようにします。
2. **一時的なプライベートフォーク (temporary private fork) での協働**: メンテナーはドラフトアドバイザリから直接 **一時的なプライベートフォーク** を作成します。コラボレーターは公開リポジトリ上にコミットやブランチ名を漏洩させることなく、非公開でパッチを開発、テスト、ピアレビューできます。
3. **CVE のリクエスト (CNA が許可されている場合)**: メンテナーは公開前に、ドラフトアドバイザリフォーム内から直接 GitHub (CNA として機能) に対して CVE 識別子をリクエストできます。
4. **公開と下流アラートのトリガー**: プライベートフォークを公開リポジトリへマージし **Publish advisory** をクリックすると、修正が公開され、GitHub Advisory Database に **GHSA** が公開され、GitHub がレコードをレビューした時点で Dependabot アラート経由で下流リポジトリへ自動的に通知されます。

:::warning アドバイザリ調整前に公開 PR でゼロデイパッチを開示しない
パッチ済みバージョンのリリースやセキュリティアドバイザリの準備を行う前に、「Fix SQL injection in auth middleware」といったタイトルの公開プルリクエストを作成すると、公開コミットストリームを監視している攻撃者に脆弱性を知らせることになります。パッチ済み成果物を出荷する準備が整うまでは、ドラフトの Repository Security Advisory に紐付いた **一時的なプライベートフォーク** を使用してください。
:::

:::predict 確認前に予測してみましょう: ある研究者が Private Vulnerability Reporting 経由で、あなたの公開 npm ライブラリにおける Critical 脆弱性を報告しました。あなたはドラフトアドバイザリから一時的なプライベートフォークを作成し、そこに修正をプッシュしました。招待されていないリポジトリのフォーク作成者や一般のコントリビューターは、その一時的なプライベートフォーク内のあなたのコミットを見ることができますか。
**いいえ。** 一時的なプライベートフォークを閲覧できるのは、リポジトリ管理者、アドバイザリ権限を持つ Security Manager、およびそのドラフトアドバイザリに明示的に招待されたコラボレーターのみです。マージしてアドバイザリを公開するまで、そのコミットは公開フォークやコミットフィードから隔離された状態を保ちます。
:::

四半期レビューの事後検証に立ち返ると、チームは `GHSA-jfh8-c2jp-5v3q` (`CVE-2021-44228`) を GitHub レビュー済みアドバイザリのパッチ済みバージョンを使用する Dependabot security update PR へルーティングし、`CWE-502` の CodeQL アラートをバックエンドチームへ割り当てて安全でない Java デシリアライゼーションを厳格な型許可リストへ置き換えました。
