---
id: ghs-l-5.5
exam: github-advanced-security
lang: ja
title: "プッシュ、PR、および依存関係レイヤー全体での予防的セキュリティによるシフトレフト"
summary: "Secret Protection の Push Protection、プルリクエストの CodeQL と Dependency Review チェック、および継続的な Dependabot 自動化を組み合わせて、多層的な予防優先 SDLC を構築します。"
---

:::brief マージ後修正サイクルからの脱却
ある急成長中の E コマースチームは、以前は週次のマージ後スキャンと月次の手動監査スプレッドシートに頼っていました。毎週月曜日、エンジニアは Git 履歴から漏洩したクラウドキーをローテーションしたり、GPL ライセンスや脆弱な npm パッケージを取り込んだプルリクエストをリバートしたり、すでにステージング環境にデプロイされた SQL インジェクションにパッチを当てたりするのに何時間も費やしていました。多層的な予防優先チェックを中心に SDLC を再設計することで、`git push` 時にシークレットを止め、マージ前のプルリクエスト内で脆弱なコードや依存関係を捕捉できるようになります。
:::

## 予防優先 vs. 事後検出・後日修正

従来のセキュリティプログラムでは、コードがマージされた後に `main` をスキャンし、数日または数週間後に Jira チケットを起票します。その時点ではすでに漏洩した認証情報が Git 履歴や共有フォークに存在し、脆弱な依存関係がステージングビルドに入り込み、開発者も別の機能開発へ移っています。

**シフトレフト (予防優先) セキュリティ** は、次の 3 つの強制チェックポイントによって検出をコード作成時点に可能な限り近づけます。

1. **プッシュ時 (`git push` / Web エディタでのコミット)**: ハードコードされた認証情報がリモートの Git 履歴に入る前にブロックします。
2. **プルリクエスト時 (マージ前)**: 保護されたブランチにコードが取り込まれる前に、コード差分の脆弱性、導入された依存関係の CVE、およびライセンスコンプライアンスを評価します。
3. **継続的なベースブランチ監視**: 既存コードで新たに公開された CVE や新しい CodeQL クエリの検出結果を捕捉し、自動化された修正プルリクエストを作成します。

| SDLC チェックポイント | 予防的 GitHub 機能 | `main` 到達前に食い止める対象 | 開発者の修正速度 |
|---|---|---|---|
| **プッシュ / コミット** | Secret Protection **Push Protection** (およびカスタムパターン) | API トークン、クラウドキー、秘密鍵、カスタム社内シークレット | リモート履歴にシークレットが保存される前にローカルで即時削除し `git commit --amend` |
| **プルリクエスト (コード)** | **Code Security (CodeQL)** + **Copilot Autofix** + 重大度ルールセット | 新規導入されたインジェクション、XSS、認証、およびパス欠陥 | インライン PR アノテーションとワンクリック Autofix 提案により数分で修正 |
| **プルリクエスト (依存関係)** | **Dependency Review** (`dependency-review-action`) | 新規追加された脆弱パッケージや許可されていないオープンソースライセンス | マージ前に PR 内でパッケージバージョンを切り替えて数分で対応 |
| **デフォルトブランチ (マージ後)** | **Dependabot security updates** + スケジュール実行 CodeQL + **Security campaigns** | マージ後に公開されたゼロデイ CVE および新規追加された CodeQL ルール | 自動 Dependabot PR とキャンペーン Autofix バッチ |

## レイヤー 1: プッシュ時のシークレット漏洩防止

共有リモートブランチ上の Git コミットにシークレットが一度取り込まれてしまうと、後のコミットでそれを削除しても無効化されません。履歴を取得した誰の手元にも認証情報が残るため、完全な認証情報ローテーションと履歴書き換えが必要になります。

**Push Protection** (GitHub Secret Protection の一部) は、`git push`、Web UI での編集、および API によるファイル書き込み時に、GitHub パートナーパターンおよび (**Push Protection 向けに有効化された場合は**) **構成されたカスタムパターン** に対してコミットを同期的に検査します。一致が発生すると、次の処理が行われます。

- コミットがリモートブランチに到達する前に GitHub がプッシュを拒否します。
- ターミナル出力には正確なファイル、行番号、シークレットの種類 (`Amazon AWS Access Key ID` やカスタム社内署名トークンなど)、およびバイパスワークフローが許可されている場合はワンタイム URL が表示されます。
- **委任バイパス** が有効な場合、開発者は自己承認で例外を通すことはできず、プッシュを許可する前 (意図的な単体テスト用フィクスチャ文字列である場合など) に Security Manager が正当化理由をレビューします。

:::exam-lens Push Protection がマージ後シークレットスキャンに優れる理由
マージ後シークレットスキャンは、コミットがリモート履歴に**すでに保存された後**で漏洩した認証情報を検出するため、即時のキー失効とローテーションが必要になります。**Push Protection** はそもそもシークレットがリモートリポジトリに入るのを防ぐため、開発者の誤コミットに伴う高コストなインシデント対応ローテーションを排除できます。
:::

## レイヤー 2: マージ前の CodeQL と Dependency Review ゲート

プルリクエストの境界では、相互補完的な 2 つのチェックが、無関係なレガシー負債で開発者を拘束することなく、**その PR によって導入された純増のセキュリティ差分のみ**を検査します。

1. **プルリクエスト Code Security チェック**: `pull_request` で CodeQL (およびサードパーティ SARIF ツール) を実行すると、PR のマージコミットが解析され、ベースブランチの検出結果と比較されます。**code scanning protection ruleset** (セキュリティアラートで `High or higher`) と組み合わせることで、新規導入された欠陥がマージをブロックし、作成者が同じ PR 内で解決できるよう **Copilot Autofix** をインラインで提示します。
2. **Dependency Review と `actions/dependency-review-action`**: プルリクエストの差分にあるマニフェストおよびロックファイル (`package-lock.json`、`pom.xml`、`go.mod`、`requirements.txt`、`Cargo.lock`) の変更を検査します。すべての PR の **Files changed** タブにリッチな **Dependency Review** 差分が表示され、追加、更新、または削除されたパッケージと既知の **GitHub Advisory Database** の CVE が強調表示されます。

Dependency Review を厳格なマージ前ゲートとして強制するには、**`actions/dependency-review-action`** ワークフローを追加し、リポジトリルールセットでそのチェックを必須としてマークする必要があります。

```yaml
name: "Dependency Review"

on:
  pull_request:
    branches: ["main"]

permissions:
  contents: read

jobs:
  dependency-review:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout Repository
        uses: actions/checkout@v4

      - name: Dependency Review
        uses: actions/dependency-review-action@v4
        with:
          fail-on-severity: high
          deny-licenses: GPL-3.0, AGPL-3.0
          comment-summary-in-pr: always
```

このワークフローは、`high` または `critical` の脆弱性を持つ依存関係バージョン (`fail-on-severity: high`)、または制限されたコピーレフトライセンスを持つパッケージ (`deny-licenses`) を導入するプルリクエストを拒否すると同時に、PR 上に直接明確なサマリーコメントを投稿します。法務ポリシーで `MIT, Apache-2.0, BSD-3-Clause` のような明示的な許可リストが義務付けられている場合は、`deny-licenses` の代わりに `allow-licenses` (排他的) を使用できる点にも留意してください。

:::warning 必須ステータスチェックには一貫したトリガーが必要
リポジトリルールセットまたはブランチ保護ルールで `dependency-review` や `CodeQL` を **必須ステータスチェック** としてマークする場合は、`on.pull_request.paths` を使ってマニフェスト以外の PR をスキップすることなく、`main` をターゲットとする `pull_request` でワークフローがトリガーされるようにしてください。`dependency-review-action` はマニフェスト編集のない PR でも数秒で完了するため、マージチェックを滞りなく満たせます。
:::

## レイヤー 3: 継続的なマージ後のレジリエンス

予防的なプッシュおよび PR ゲートは導入時点で**既知の**シークレットや脆弱性を止めますが、1 月に問題なく通過したコードでも、3 月になって GitHub Advisory Database に新しい CVE が公開されたり新しい CodeQL クエリが出荷されたりすれば脆弱になり得ます。

そのマージ後の空白期間を埋めることで、シフトレフトのループが完成します。

- **Dependabot alerts と security updates**: 新たにレビューされた GHSA レコードに対して依存関係グラフを継続的に照合し、脆弱なパッケージをパッチ済みバージョンへ更新するターゲット絞込み型の PR を自動的に開きます。
- **`groups` を備えた Dependabot version updates**: `.github/dependabot.yml` のスケジュール経由で依存関係を予防的に最新に保ち、マイナーおよびパッチの更新をバッチ化された PR にまとめることで、メジャー API を壊すことなくセキュリティアップデートを円滑に適用できます。
- **スケジュールされた CodeQL 実行**: 週次または日次の `schedule` トリガーにより、更新された CodeQL クエリパックに対して `main` を再評価し、新たに検出可能になったパターンを **Security campaigns** に表示して、Agentic または Copilot Autofix で修正を加速します。

レイヤー 3 のレジリエンス向けに `.github/dependabot.yml` を設計する際は、関連する依存関係を単一のバッチ PR にまとめ (たとえば `@aws-sdk/*` のマイナーおよびパッチ更新を毎週グループ化するなど)、`open-pull-requests-limit` を適切に設定して、エンジニアリングチームが何十もの断片的なアラートではなく、テストの行き届いた少数の依存関係 PR をレビューできるようにします。レイヤー 1 のプッシュ保護およびレイヤー 2 の PR チェックと組み合わせることで、継続的なベースブランチ自動化は技術的負債が静かに蓄積するのを防ぎます。

:::predict 確認前に予測してみましょう: あるエンジニアが `main` をターゲットとする PR で、`package.json` と `package-lock.json` に新しい依存関係 `"evil-utils": "1.0.2"` (既知の `Critical` CVE および `AGPL-3.0` ライセンス) を追加しました。Secret Protection の Push Protection は通過し、CodeQL でもアプリケーションの `.js` ファイル内に問題は見つかりませんでした。どのシフトレフトコントロールがマージ前にこの PR を止めますか。
リポジトリルールセットの必須ステータスチェックと組み合わせた **Dependency Review (`actions/dependency-review-action`)** です。Push Protection はシークレットのみをチェックし、CodeQL はサードパーティのパッケージライセンスやアドバイザリメタデータではなくソースコードを解析します。Dependency Review はマニフェスト差分を検査し、`fail-on-severity` と `deny-licenses` の両方で PR を失敗させます。
:::

E コマースのエンジニアリングチームに立ち返ると、すべてのリポジトリで **Push Protection** を有効化し、**CodeQL PR ルールセット** と **Copilot Autofix** を組み合わせ、High 以上の CVE と制限ライセンスに対して `actions/dependency-review-action` を強制し、`main` で **Dependabot security updates** を有効に保つことで、マージ後の認証情報ローテーションをなくし、レビュー完了前にリスクの高い変更を捕捉できるようになりました。
