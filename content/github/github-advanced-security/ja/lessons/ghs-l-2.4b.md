---
id: ghs-l-2.4b
exam: github-advanced-security
lang: ja
title: "カスタムシークレットパターンの作成、テスト、および管理"
summary: "独自トークン向けの高精度なカスタム正規表現パターンを構築し、前後コンテキストと追加の一致要件で精度を高め、ドライランで検証してから push protection へ昇格させます。"
---

:::brief パートナー検出器が見逃した社内課金トークンの漏洩
プラットフォームチームは、`OCTO_LIVE_` に続いて 32 桁の 16 進数文字が並ぶ社内サービストークン (例: `OCTO_LIVE_9a4f...`) を発行しています。これらのトークンは GitHub のパートナープログラムに参加している外部クラウドベンダーが発行したものではなく自社独自形式であるため、標準のパートナーパターンでは認識されません。先週、開発者がそのトークンを共有デプロイスクリプトへ貼り付けてしまい、最初に試した正規表現 (`[A-Za-z0-9_]{42}`) は関数名やコミットハッシュに対して 1,800 件もの誤検知を発生させてしまいました。
:::

## カスタムシークレットパターンのスコープ階層

カスタムパターンは、Secret Protection の検出対象を独自の資格情報、社内署名キー、カスタム環境文字列へ拡張します。カスタムパターンは 3 つの明確な階層レベルで定義できます (**GitHub Secret Protection** が有効なリポジトリで利用可能)。

- **リポジトリレベル**: Repository Admin が **Settings** > **Advanced Security** > **Secret Protection** > **Custom patterns** で作成します。その単一リポジトリのみに適用されます。
- **Organization レベル**: Organization Owner または Security Manager が Organization の **Settings** > **Advanced Security** > **Global settings** (または **Custom patterns**) で作成します。Organization 内の Secret Protection が有効なすべてのリポジトリで評価されます。
- **Enterprise レベル**: Enterprise 管理者が Enterprise の **Code security** / **Secret Protection** ポリシー配下で作成し、Enterprise 内のすべての Organization にわたり均一な検出を強制します。

パターンスコープは整理して運用してください。`OCTO_LIVE_` のような全社共通トークンは、120 個のリポジトリに正規表現を複製するのではなく、**Organization** または **Enterprise** レベルで 1 度だけ定義します。リポジトリレベルのパターンは、他所ではノイズになる単一アプリ固有のレガシーシークレットに限定してください。

## 高精度なカスタムパターンの構造

任意の英数字列に一致する単純な正規表現は、チームに誤アラートの洪水を招きます。GitHub はカスタムパターンを 4 つの明確なマッチングフィールドに構造化しており、壊れやすい単一の巨大正規表現を書かずにコンテキストを固定し、プレースホルダー値を除外できます。

| パターンフィールド | 目的 | `OCTO_LIVE_` 社内トークンの例 |
|---|---|---|
| **Pattern name** | アラート、`GH013` ブロック、API 出力に表示される人間可読なラベル | `Octo Internal Live Service Token` |
| **Secret format** | シークレット値自体に一致する正規表現 | `OCTO_LIVE_[0-9a-f]{32}` |
| **Before secret** | シークレットの直前に必須となる文字列に一致する正規表現 (デフォルト `\A\|[^A-Za-z0-9_]`) | `(?:OCTO_TOKEN\|api_key)\s*[:=]\s*["']?` |
| **After secret** | シークレットの直後に必須となる文字列に一致する正規表現 (デフォルト `\z\|[^A-Za-z0-9_]`) | `["']?(?:\s\|$\|;)` |
| **Additional match requirements** | 候補シークレットに対して評価される 2 次的な **Must match** または **Must not match** 正規表現 | Must not match: `^OCTO_LIVE_(?:0{32}\|deadbeef)` |

**Before secret** と **After secret** を **Secret format** から分離することで、アラートのハイライト表示と push protection の行一致が資格情報そのものをきれいに切り出せます。**Additional match requirements** (`Must match` / `Must not match`) を使用すると、メインの正規表現を複雑化させることなく、`OCTO_LIVE_00000000000000000000000000000000` のような予測可能なプレースホルダーや `OCTO_LIVE_example...` といったドキュメント例を排除できます。

:::exam-lens 有限量指定子と正規表現の安全性
GitHub はリポジトリの全履歴にわたって高スループットな線形時間正規表現エンジン (Hyperscan/RE2 スタイル) を用いてカスタムパターンを評価します。非有界の繰り返し (シークレット形式内の `.*` や `.+`)、任意の先読み/後読み (lookahead/lookbehind)、あるいは `(a+)+` のような曖昧なネスト量指定子は拒否されるか検証に失敗します。常に **有限量指定子 (bounded quantifiers)** (`{32}` や `{16,64}` など)、明示的な文字クラス (`.` ではなく `[0-9a-f]`)、およびバックトラックのない単純なグループを使用してください。
:::

## ドライランと Copilot 正規表現生成によるテスト

カスタムパターンを公開して Organization 全体でライブアラートを生成したりプッシュをブロックしたりする前に、必ず **ドライラン (dry run)** を実行します。

1. **正規表現の下書き (必要に応じて Copilot を使用)**: GitHub の Custom Patterns フォームでは、シークレット形式を自然言語で説明してサンプルの一致文字列を提供することで Copilot に初期正規表現を生成させ、その後自分で文字クラスを確認して絞り込むことができます。
2. **代表的なテストリポジトリを選択する**: 3 から 10 個のリポジトリ (トラフィックの多いモノレポ、テストが多いリポジトリ、そのトークンを使用するサービスリポジトリを含む) を選び、**Save and dry run** をクリックします。
3. **ドライランの一致結果を検査する**: ドライランは **可視アラートを作成したり開発者に通知したりすることなく** 過去のコミットをスキャンします。返されたサンプル一致結果を最大数まで確認し、UUID、ビルドハッシュ、単体テスト用プレースホルダーが含まれている場合は、**Before secret** を厳密化するか **Must not match** フィルターを追加してドライランを再実行します。
4. **最初はアラートのみで公開し、その後 push protection を有効にする**: ドライランの精度がクリーンに見えたらパターンを公開します。数日間アラートを収集し、ノイズとなる誤検知がゼロであることを確認してから、そのカスタムパターンで **Push protection** を有効化し、今後の `OCTO_LIVE_` トークンを含むコミットを着地前にブロックできるようにします。

:::warning 未テストのカスタムパターンで push protection を有効化するリスク
新しい広範なカスタムパターンで即座に push protection をオンにすると、ドキュメントのスニペットやハッシュが偶然一致した際に Organization 内のすべての開発者のプッシュが停止する可能性があります。必ず最初に **ドライラン** で誤検知率を確認し、アラートモードで公開して実際のシグナルを確認した上で、その後に push protection へオプトインさせてください。
:::

## コードラボ: クリーンなカスタムパターン仕様の作成

`OCTO_LIVE_` 社内トークン向けの以下のカスタムパターン YAML 仕様例を完成させ、厳密な有限 16 進マッチング、現実的な代入プレフィックスの必須化、オールゼロのプレースホルダートークンの除外、および push protection 前のドライラン検証を有効にしてください。

```oca-lab
{
  "id": "ghs-l-2-4b-custom-pattern",
  "type": "code",
  "lang": "yaml",
  "file": "custom-pattern-spec.yaml",
  "title": "高精度な GitHub カスタムシークレットパターンの設計",
  "prompt": "custom-pattern-spec.yaml を更新して、OCTO_LIVE_ に続く厳密に 32 文字の小文字 16 進数に一致させ、before_secret に代入キーを必須設定し、must_not_match でオールゼロのプレースホルダーを除外して、dry_run: true を設定してください。",
  "trademark": "GitHub Secret Protection のフィールドをモデル化したカスタムパターン仕様の例です。GitHub は GitHub, Inc. の商標です。OpenCert Academy は GitHub と提携しておらず、GitHub による承認も受けていません。",
  "starter": "name: Octo Internal Live Service Token\nscope: organization\nsecret_format: TODO_REGEX\nbefore_secret: TODO_BEFORE\nafter_secret: \"[\\\"']?(?:\\\\s|$)\"\nadditional_match_requirements:\n  must_not_match: \"TODO_PLACEHOLDER\"\ndry_run: false\npush_protection: false\n",
  "hint": "secret_format を OCTO_LIVE_[0-9a-f]{32}、before_secret を (?:OCTO_TOKEN|api_key)\\s*[:=]\\s*[\"']?、must_not_match を ^OCTO_LIVE_0{32}$、そして dry_run: true に設定してください。",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "すべての TODO プレースホルダーを具体的な正規表現または真偽値に置き換えてください。"
    },
    {
      "match": "\\.\\*",
      "why": "secret_format 内では非有界の .* ワイルドカードを避け、明示的な文字クラスと {32} 量指定子を使用してください。"
    }
  ],
  "tests": [
    {
      "name": "有限 32 文字小文字 16 進数の secret_format を使用している",
      "mustMatch": "^secret_format: +[\"']?OCTO_LIVE_\\[0-9a-f\\]\\{32\\}[\"']? *\\r?$",
      "okMsg": "secret_format は OCTO_LIVE_ に続く 32 文字の小文字 16 進数に一致します。",
      "failMsg": "secret_format: OCTO_LIVE_[0-9a-f]{32} を設定してください。"
    },
    {
      "name": "before_secret を代入コンテキストに固定している",
      "mustMatch": "^before_secret: +.*(?:OCTO_TOKEN|api_key).*[:=].*\\r?$",
      "okMsg": "before_secret が代入コンテキストを確認することで誤検知を削減します。",
      "failMsg": "before_secret に OCTO_TOKEN または api_key に続いて : または = が来るパターンを設定してください。"
    },
    {
      "name": "must_not_match でオールゼロのプレースホルダートークンを除外している",
      "mustMatch": "^ {2}must_not_match: +[\"']?\\^?OCTO_LIVE_0\\{32\\}\\$?[\"']? *\\r?$",
      "okMsg": "must_not_match によりオールゼロのダミートークンが除外されます。",
      "failMsg": "must_not_match を ^OCTO_LIVE_0{32}$ に設定してください。"
    },
    {
      "name": "push protection 有効化前に dry_run を有効にしている",
      "mustMatch": "^dry_run: +true *\\r?$",
      "okMsg": "dry_run が有効になっており、アラート生成前に過去の一致結果を確認できます。",
      "failMsg": "まずサンプルリポジトリで検証するため dry_run: true を設定してください。"
    }
  ]
}
```

## REST API 経由でのカスタムパターン検査の自動化

Organization 管理者は `gh api` を使用して、Organization レベルのカスタムパターンをプログラムから一覧表示、検査、管理できます。

```bash
# Organization に定義されたカスタムシークレットパターンを一覧表示する
gh api orgs/octo-platform/secret-scanning/custom-patterns \
  --jq '.[] | {id: .id, name: .name, version: .version, push_protection_enabled: .push_protection_enabled}'

# 特定のカスタムパターン定義とその一致ルールを検査する
gh api orgs/octo-platform/secret-scanning/custom-patterns/42 \
  --jq '{name: .name, secret_format: .secret_format, before_secret: .before_secret, push_protection_enabled: .push_protection_enabled}'
```

自動化で `.version` と `.push_protection_enabled` を追跡することで、セキュリティチームはどのパターンが積極的にプッシュをブロックしており、どのパターンがアラートのみで動作しているかを把握できます。

## リポジトリ横断でのカスタムパターン品質の検証

カスタムシークレットパターンは本番環境のファイアウォールルールと同様に扱い、特異性をテストし、一致件数を計測して、置き換えられた式を適切に廃止してください。Organization または Enterprise レベルでルールを公開する前に、ステージングサンプルで 3 つのチェックを確認します。第 1 に、`.*` のような非有界の量指定子を有限の文字クラスと明示的な長さ指定に置き換え、正規表現が破滅的バックトラック (ReDoS) を引き起こさないことを確認します。第 2 に、現実的な陽性文字列を少なくとも 5 件と、よく似た陰性フィクスチャ (コミットハッシュ、UUID、マスク済みログ行、ドキュメントのプレースホルダー) 5 件をテストし、`before_secret` ルールと `must_not_match` ルールによってノイズをほぼゼロに抑えられることを確認します。第 3 に、すべてのカスタムパターンについて社内の担当チームとローテーション手順書 URL を記録し、push protection のブロックに遭遇した開発者が例外を推測する代わりに、露出した社内資格情報を即座に失効させて再発行する方法を把握できるようにします。

:::predict 確認前に予測してみましょう: `OCTO_LIVE_[0-9a-f]{32}` の Organization カスタムパターンを定義し、クリーンなドライランの後にそのカスタムパターンの push protection トグルを有効にしないまま公開しました。開発者が新しいブランチに一致するトークンをコミットし、`git push` を実行しました。何が起こりますか。
そのカスタムパターンでは push protection がまだ有効化されていないためプッシュは **成功** し、GitHub は非同期でリポジトリの Security タブに **secret scanning アラート** を生成します。今後 `OCTO_LIVE_` トークンを含むコミットがリポジトリへ到達する前に停止させるには、カスタムパターン設定を開いてそのパターンの **Push protection** を有効化してください。
:::

## 社内課金トークンのギャップ解消

カスタムパターンのベストプラクティスを適用することで、見逃された漏洩と 1,800 件の誤検知の両方を解消できます。

- **汎用正規表現を Organization レベルの `OCTO_LIVE_[0-9a-f]{32}` に置き換える**: これによりすべてのサービスリポジトリが 1 つの信頼できるルールを共有できます。
- **`before_secret` / `after_secret` コンテキストを追加する**: さらにダミーのゼロ (`^OCTO_LIVE_0{32}$`) や既知のテストプレフィックス向けの **`must_not_match` ルール** を設定します。
- **代表的なリポジトリでドライラン検証を行う**: まずアラートモードで公開して既存の漏洩を監査し、露出したトークンをローテーションした上で、その後にパターンを **push protection** へ昇格させます。
