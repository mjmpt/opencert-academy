---
id: ghs-l-5.3
exam: github-advanced-security
lang: ja
title: "CodeQL クエリスートと言語固有解析のカスタマイズ"
summary: "default、security-extended、security-and-quality スートを使い分け、paths-ignore、query-filters、カスタム CodeQL パックを構成し、スレットモデルを調整します。"
---

:::brief レガシー Python および Java コードベースにおけるノイズ調整
ある保険会社のエンジニアリングチームは、15 年の歴史を持つ Java と Python のプラットフォーム全体で `security-and-quality` クエリスートを使って CodeQL を実行しています。プルリクエストにはセキュリティとは無関係な保守性の警告が大量に並び、`tests/fixtures/` や `legacy/vendor/` 内のノイジーな検出結果も重なって、開発者が CodeQL 通知をミュートしてしまいました。一方でセキュリティチームは、脆弱な暗号アルゴリズムやローカル CLI コマンドインジェクションの検出を強化したいと考えています。CodeQL クエリスート、パスフィルター、およびスレットモデルを調整することで、実際のリスクに即したアラートに整えられます。
:::

## 組み込み CodeQL クエリスートの比較

CodeQL には言語ごとに 3 つの主要な組み込みクエリスートが用意されています。各スートは、精度 (誤検知の少なさ) と網羅性 (より広いルールカバレッジ) および保守性診断とのトレードオフになっています。

| クエリスート | 含まれるクエリ | 誤検知の傾向 | 最適な運用用途 |
|---|---|---|---|
| **`default`** | 中核となる高精度・高重大度のセキュリティクエリ | 誤検知が非常に少ない | 組織への初期導入、厳格な PR ブロックゲート |
| **`security-extended`** | すべての `default` クエリに加え、低重大度または中精度のセキュリティクエリ | 中程度。微妙な暗号、SSRF、エッジケースの欠陥を検出 | セキュリティ要件の高いサービス、AppSec レビュー対象チーム、キャンペーン |
| **`security-and-quality`** | すべての `security-extended` クエリに加え、コード品質、デッドコード、保守性チェック | アラート量が多い。品質上の欠陥とセキュリティ欠陥が混在 | 非セキュリティルールで PR をブロックしないコード健全性監査 |

**Default setup** では、YAML を記述することなくリポジトリまたは組織の設定から `default` と `security-extended` を直接切り替えられます。`security-and-quality` を実行したり、個別ルールをフィルタリングしたり、カスタム `.ql` クエリを読み込んだり、CodeQL アナライザー内のパス除外を調整したりするには、**Advanced setup** に切り替えて設定ファイルを提供するか (`github/codeql-action/init@v3` で `queries` や `packs` を直接渡すことも可能)、構成を行います。

## `.github/codeql/codeql-config.yml` の構成

専用の CodeQL 設定ファイル (通常は `.github/codeql/codeql-config.yml` に保存し、`init@v3` で `config-file: ./.github/codeql/codeql-config.yml` として参照) を使用すると、クエリガバナンスを CI ランナーの仕組みから分離できます。同じ組織内の別プライベートリポジトリに保存された一元設定ファイル (`config-file: my-org/security-configs/.github/codeql/org-config.yml@main` など) を参照することもできるため、数十個のリポジトリで一貫したクエリルールを継承できます。

主な設定ブロックは次のとおりです。

- **`queries` と `disable-default-queries`**: デフォルトでは、追加の `queries` を指定すると `default` スートと並行して追加実行されます。デフォルトスートを完全に置き換える場合 (`default` を `security-extended` に置き換える、あるいは厳選された社内クエリパックのみを実行するなど) は `disable-default-queries: true` を設定します。`uses: security-extended` にはすでに `default` クエリが含まれているため、`disable-default-queries: true` を設定することで `default` クエリの二重実行や除外設定との競合を防げます。
- **`paths` と `paths-ignore`**: CodeQL がスキャンするソースパス (インタープリター言語) または結果を報告する対象パス (コンパイル言語) を制御します。コンパイル言語では、`paths-ignore` はコンパイル自体をスキップするのではなく解析結果のアラートをフィルタリングする点に注意してください。
- **`query-filters`**: `id`、`tags`、`severity`、または `precision` によって特定のクエリを含めたり除外したりします (たとえば、非セキュリティのテストモジュールで `py/weak-sensitive-data-hashing` を除外する、あるいは `experimental` タグのついたすべてのクエリを除外するなど)。
- **`packs`**: GitHub Container Registry (`ghcr.io`) に公開されたバージョン付き CodeQL クエリパックやモデル拡張 (`my-org/custom-java-queries@1.2.0` など) を取得します。

```yaml
name: "Enterprise AppSec CodeQL Config"

disable-default-queries: true

queries:
  - uses: security-extended
  - uses: ./custom-queries/internal-auth.ql

paths:
  - src
  - services
paths-ignore:
  - "**/test/**"
  - "tests/fixtures/**"
  - "legacy/vendor/**"

query-filters:
  - exclude:
      id: java/overly-permissive-file-permissions
  - exclude:
      tags contain:
        - maintainability
```

:::exam-lens `disable-default-queries` と `queries` の相互作用
`disable-default-queries: true` を設定せずに `queries:` 配下に `uses: security-extended` を追加すると、CodeQL は暗黙の `default` スートと `security-extended` の両方を実行します (`default` クエリを除外する `query-filters` 自体は機能するものの、冗長なスート解決が発生します)。さらに困ったことに、カスタム社内クエリパック (`my-org/custom-pack`) *だけ*を実行したい場合に `disable-default-queries: true` を省略すると、組み込みの `default` クエリもすべて実行され続けてしまいます。
:::

ブラウザ上のワークベンチでリポジトリの CodeQL 設定ファイルを構成しましょう。

```oca-lab
{
  "id": "ghs-l-5-3-codeql-config",
  "type": "code",
  "lang": "yaml",
  "file": ".github/codeql/codeql-config.yml",
  "title": "CodeQL クエリスート、パス除外、およびクエリフィルターをカスタマイズする",
  "prompt": "CodeQL が暗黙の default スートを無効化し、security-extended を使用し、test/** ファイルを無視し、ノイジーなクエリ ID js/redundant-operation を除外するように codeql-config.yml を更新してください。",
  "trademark": "GitHub ドキュメントに基づくブラウザシミュレーション。GitHub、CodeQL、および GitHub Advanced Security は GitHub, Inc. の商標です。OpenCert Academy は GitHub と提携しておらず、承認も受けていません。",
  "starter": "name: Custom CodeQL Config\ndisable-default-queries: TODO_DISABLE\nqueries:\n  - uses: TODO_SUITE\npaths-ignore:\n  - TODO_PATH\nquery-filters:\n  - exclude:\n      id: TODO_QUERY_ID\n",
  "hint": "disable-default-queries: true、uses: security-extended、paths-ignore: test/**、および id: js/redundant-operation を設定してください。",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "すべての TODO プレースホルダーを必要な設定値に置き換えてください。"
    }
  ],
  "tests": [
    {
      "name": "暗黙の default クエリを無効化している",
      "mustMatch": "^disable-default-queries:\\s*true\\s*$",
      "okMsg": "暗黙の default スートが無効化されました。",
      "failMsg": "disable-default-queries: true を設定してください。"
    },
    {
      "name": "security-extended クエリスートを有効化している",
      "mustMatch": "^\\s+-\\s+uses:\\s*security-extended\\s*$",
      "okMsg": "security-extended スートが選択されました。",
      "failMsg": "queries 配下に uses: security-extended を設定してください。"
    },
    {
      "name": "test/** パスを無視している",
      "mustMatch": "^\\s+-\\s+[\"']?test/\\*\\*[\"']?\\s*$",
      "okMsg": "テストパスが解析対象から除外されました。",
      "failMsg": "paths-ignore 配下に test/** を追加してください。"
    },
    {
      "name": "js/redundant-operation を除外している",
      "mustMatch": "^\\s+id:\\s*js/redundant-operation\\s*$",
      "okMsg": "ノイジーなクエリ ID が除外されました。",
      "failMsg": "query-filters の exclude 配下に id: js/redundant-operation を設定してください。"
    }
  ]
}
```

## スレットモデルと言語固有の解析チューニング

クエリの選択だけでなく、CodeQL は **threat models** (スレットモデル) を使用して**どの入力ソースを信頼できない入力と見なすか**をモデル化します。デフォルトでは、CodeQL は **`remote`** スレットモデルを有効化しており、ネットワークソケット、HTTP リクエストヘッダー、URL パラメーター、および外部 Webhook ペイロードを信頼できないテイントソースとして扱います。

信頼できないローカルファイル、環境変数、または標準入力を処理する CLI ツール、デスクトップクライアント、バッチプロセッサ、または CI ヘルパーでは、`github/codeql-action/init@v3` (または `codeql-config.yml` 内) で **`local`** スレットモデルを有効にできます。

```yaml
- name: Initialize CodeQL with extended threat model
  uses: github/codeql-action/init@v3
  with:
    languages: java-kotlin, python
    threat-models: remote, local
    config-file: ./.github/codeql/codeql-config.yml
```

`remote` とともに `local` を有効にすると、CodeQL はコマンドライン引数 (`sys.argv`、`args[]`)、ローカルファイルの読み取り、および環境変数を攻撃者が制御し得るソースとして追跡するようになります。厳格に隔離されたバックエンドサービスではローカルソースは無害であるため、`local` はすべての Web マイクロサービスに一律有効にするのではなく、CLI ユーティリティ、パーサー、開発者ツールに選択的に有効化してください。

**言語固有のフレームワークカバレッジ** については、CodeQL は社内の独自ラッパー (内製の Java RPC フレームワークやカスタム Python データベースヘルパーなど) を理解するために **model packs (data extensions)** に依存します。複雑な `.ql` クエリを書き直す代わりに、セキュリティチームはカスタムの `sourceModel`、`sinkModel`、および `summaryModel` シグネチャを宣言する YAML データ拡張モデルを作成し、CodeQL 拡張パックとして公開することで、標準の `security-extended` クエリが社内 SDK をまたいでテイントを正確に追跡できるようにします。

さらに、**query packs** を使用すると、AppSec チームはカスタム `.ql` ルールや `.qll` ライブラリを `qlpack.yml` マニフェストとともにパッケージ化してバージョン管理し、GitHub Packages (`ghcr.io`) へ公開できます。`codeql-config.yml` 内で `packs: [my-org/internal-auth-queries@1.4.0]` を介して公開パックを参照することで、数十個のリポジトリに生の `.ql` ファイルを複製せずに済み、製品ライン全体でセマンティックバージョンの固定が可能になります。

:::warning パスフィルターはワークフロートリガーでの CodeQL 実行を止めない
`.github/workflows/codeql.yml` 内の `on.pull_request.paths-ignore` と、`codeql-config.yml` 内の `paths-ignore` の違いに注意してください。`codeql-config.yml` 内に `tests/fixtures/**` を記述すると、ワークフロー自体は実行して必須 PR ステータスチェックを満たしつつ、それらのディレクトリからの検出結果をスキップまたは除外するよう CodeQL に指示できます。一方、GitHub Actions ワークフロートリガーに `paths-ignore` を設定すると、ワークフロー実行全体がスキップされます。
:::

## カスタムクエリパックのガバナンスとロールアウト検証

カスタム `.ql` クエリパックや変更した `codeql-config.yml` を数十個のリポジトリへ昇格展開することには、ブロックモードで新しい WAF ルールをデプロイするのと同様の運用リスクが伴います。検出変更は制御された 3 つのフェーズで段階的に展開してください。

1. **代表的なリポジトリでのベンチマーク**: 異なるフレームワークを使用する 2 から 3 個の稼働中サービスに対して候補のクエリパックを実行し、ベースラインの `security-extended` スートと比較した実行時間オーバーヘッドとアラート件数を記録します。
2. **セマンティックバージョンタグ経由でのリリース**: イミュータブルなタグを使用してクエリパックおよび拡張パックを GitHub Packages (`ghcr.io`) に公開し、チームが既知の正常バージョン (`@1.4.0`) を固定して、新しいルールが誤検知を生んだ場合にクリーンにロールバックできるようにします。
3. **ゲート強制前のシグナル対ノイズ比の測定**: ブロッキング用のリポジトリルールセットへクエリカテゴリを追加する前に、アドバイザリ期間中のトリアージ結果 (`fixed` 対 `false positive`) を収集します。

この段階的なロールアウトにより、組織固有のフレームワークや社内セキュリティ不変条件に対する検出カバレッジを着実に広げながら、CodeQL チェックに対する開発者の信頼を維持できます。

:::predict 確認前に予測してみましょう: Java CLI ツールがディスク上の信頼できない `.xml` 設定ファイルを読み取り (`Files.readString`)、その値を XML パーサーに渡しています。デフォルトの CodeQL 設定 (`threat-models: remote`) では、この XXE 脆弱性は検出されません。なぜでしょうか。また、どの単一の変更によって検出できるようになりますか。
デフォルトの **`remote`** スレットモデルでは、ローカルファイルシステムの読み取りは信頼済みとして扱われるためです。(`init@v3` または `codeql-config.yml` で) **`threat-models: remote, local`** を追加すると、ローカルファイル読み取りや CLI 引数が信頼できないソースとしてマークされ、既存の XXE クエリがテイントパスを追跡できるようになります。
:::

保険会社のエンジニアリングチームに立ち返ると、`.github/codeql/codeql-config.yml` 内で `security-and-quality` を `security-extended` に置き換え、`tests/fixtures/**` と `legacy/vendor/**` を除外し、ノイジーな保守性タグをフィルタリングして、CLI 取り込みユーティリティのみに `local` スレットモデリングを有効化したことで、より高リスクな欠陥を捉えつつ開発者の信頼を取り戻すことができました。
