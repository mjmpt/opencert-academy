---
id: ghc-l-6.1
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-6.1
lang: ja
title: プライバシー設定、コンテンツの除外、エディターの構成の管理
summary: 個人アカウントと組織アカウントにわたって、GitHub Copilot のプライバシーポリシー、コンテンツの除外、IDE エディター設定を構成します。
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/how-tos/manage-your-account/manage-policies
  title: Managing GitHub Copilot policies as an individual subscriber (GitHub Docs)
  checked: 2026-12-18
  expect:
  - copilot settings
  - suggestions matching public code
  - organization or enterprise
- url: https://docs.github.com/en/copilot/how-tos/configure-content-exclusion/exclude-content-from-copilot
  title: Excluding content from GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - content exclusion
  - fnmatch
  - organization settings
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/set-up-copilot/configure-in-ide
  title: Configuring GitHub Copilot in your environment (GitHub Docs)
  checked: 2026-12-18
  expect:
  - configure advanced settings
  - disable completions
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
エンジニアリングチームには、サイドプロジェクトで Copilot Free を使っていた個人コントリビューターと、会社の組織から Copilot Business のシートを割り当てられたエンタープライズ開発者が混在しています。セキュリティチームは、どのプライバシー設定が個人の GitHub アカウントにあり、どの設定が組織ポリシーで管理されるか、リポジトリ全体で Copilot の対象から機密ディレクトリを除外する方法、コンプライアンスを損なわずに開発者が安全に調整できるローカル IDE エディター設定を示す、文書化された共通基準を求めています。
:::

## 知っておくべきこと

### プライバシー設定: 個人アカウントと Business および Enterprise の違い

プライバシー設定の管理場所は、開発者が Copilot を利用する方法によって異なります。

- **個人プラン (Free、Student、Pro、Pro+、Max)**: 登録者は GitHub プロフィールの **Profile picture > Copilot settings** で設定を管理します。パブリックコードに一致する提案を許可するかブロックするか、個人リポジトリで Copilot cloud agent を有効にするか無効にするか、モデル改善のために GitHub がプロンプトと提案を使用することを許可するかを選択します（個人設定でオプトアウト可能）。
- **組織から割り当てられたシート (Copilot Business と Copilot Enterprise)**: 組織がユーザーに Copilot シートを割り当てると、ポリシーで制御される機能の**個人設定は、組織またはエンタープライズのポリシーによって上書きされ、ロックされます**。たとえば、Enterprise Cloud 組織からシートを割り当てられた開発者は、個人アカウントページで **Suggestions matching public code** を上書きできません。また、Business と Enterprise のシートでは、GitHub の基盤モデルのトレーニングにプロンプトや補完が使用されることはありません。管理者はこれとは別に **Opt in to user feedback collection** と **Opt in to preview features** を制御します。

### リポジトリと組織のスコープでコンテンツ除外を構成する

コンテンツ除外を設定すると、Copilot が機密ファイルやディレクトリ内で内容を読み取ったり補完を提案したりするのを防げます (Copilot Business と Enterprise のみ)。

- **組織全体の除外**: 組織のオーナーが **Organization Settings > Copilot > Content exclusion** で設定します。その組織からシートを割り当てられたすべてのユーザーは、作業するリポジトリ全体でそのルールを引き継ぎます。リポジトリ管理者には、読み取り専用のグレーのボックスとして表示されます。
- **リポジトリレベルの除外**: リポジトリ管理者が **Repository Settings > Copilot > Content exclusion** で設定します (Copilot が有効になっている組織所有のリポジトリのみ)。ルールは、そのリポジトリで作業するすべての Copilot ユーザーに適用されます。
- **パターン構文**: ルールには、大文字と小文字を区別しない `fnmatch` パス照合を使用します (1 行につき引用符で囲んだパスを 1 つ記述し、コメントには `#` を使用)。例: `"/secrets/**"`、`"*.env"`、`"credentials.*"`。

### ローカルの動作を制御するエディター設定

厳格なエンタープライズポリシーのもとでも、開発者はプライバシーの境界を弱めずにローカル IDE の使いやすさを調整できます。

- **言語ごとの有効化**: IDE のステータスバーアイコンまたはエディター設定 (VS Code の `github.copilot.enable`、JetBrains の **Settings > Tools > GitHub Copilot**) から、特定のファイル形式 (たとえば `markdown`、`plaintext`、`dotenv`) のインライン補完を無効にします。
- **インライン候補の表示とキーバインド**: ゴーストテキストの表示方法を調整し、Next Edit Suggestions を切り替えたり、候補の受け入れや却下のショートカット (`Tab`、`Esc`、部分的な単語や行の受け入れ) を再割り当てしたりできます。
- **プロキシとカスタム証明書の設定**: TLS 検査プロキシを使用する企業ネットワークでは、開発者または管理設定の配布担当者が IDE に HTTP プロキシ URL と CA 証明書を構成し、証明書チェックを無効にせずに Copilot の暗号化接続を検証できるようにします。

| 設定 / 制御 | 構成するユーザー | スコープ | Business/Enterprise 組織によるロック |
| --- | --- | --- | --- |
| パブリックコードとの照合 (`Allow` / `Block`) | 個人または組織/エンタープライズの管理者 | ユーザーまたは組織全体 | はい。組織/エンタープライズの設定が個人設定を上書き |
| テレメトリ / モデルトレーニングのオプトアウト | 個人の登録者 | 個人アカウント | 不要。Business/Enterprise ではトレーニング対象から除外 |
| フィードバックとプレビュー機能へのオプトイン | 組織またはエンタープライズのオーナー | 組織またはエンタープライズのユーザー | 管理者のみが制御 |
| コンテンツ除外 (`fnmatch` パス) | リポジトリ管理者または組織オーナー | 組織所有のリポジトリまたは組織のシート保有者 | 組織ルールはロック。リポジトリ管理者はより厳格なルールを追加可能 |
| 言語ごとの補完切り替えとショートカット | IDE を使う開発者 | ローカルエディター | ローカルの使いやすさに関する設定 (ポリシーで IDE の機能が無効にされている場合を除く) |

## 実際の仕組み

新しい組織リポジトリに、プライバシーとエディターの明確な共通基準を設定します。

まず GitHub.com で、**Organization Settings > Copilot > Policies** にある組織レベルのプライバシー既定値を構成します。

1. **Suggestions matching public code** を **Blocked** に設定します。
2. 内部セキュリティポリシーでプロンプトと応答のサンプル共有が禁止されている場合は、**Opt in to user feedback collection** を無効のままにします。
3. **Organization Settings > Copilot > Content exclusion** で、よくあるシークレットとコンプライアンス関連のパターンをすべてのリポジトリから除外します。

```yaml
# Organization-wide Copilot content exclusions
- "*.pem"
- "*.key"
- "*.p12"
- "**/.env*"
- "/compliance/pii-schemas/**"
```

次に、そのサービス固有のパス (たとえば `"/config/billing-keys.json"`) を **Repository Settings > Copilot > Content exclusion** でリポジトリ固有の除外ルールに追加します。継承された組織パターンは、リポジトリの入力欄の上に読み取り専用のグレーのボックスとして自動的に表示されます。

3 番目に、セキュリティを弱めずに IDE を使いやすくするため、推奨する `.vscode/settings.json` のスニペット (またはエンタープライズ管理設定) を配布します。

```json
{
  "github.copilot.enable": {
    "*": true,
    "plaintext": false,
    "markdown": true,
    "scminput": false
  },
  "github.copilot.editor.enableAutoCompletions": true
}
```

1 つの開発者アカウントで、GitHub.com の個人 Copilot 設定に組織によってロックされたパブリックコードのフィルタリングが表示されることを確認します。また、VS Code で `.env.production` を開いたとき、Copilot のステータスバーアイコンに斜線が表示されることも確認します。さらに、JetBrains IDE または Visual Studio で Copilot を使う開発者が、対応する言語ごとの補完設定とプロキシの CA 証明書を適用し、チームの誰も安全でない SSL バイパスフラグに頼らないことを確認します。この共通基準の構成をオンボーディングチェックリストに記録しておくと、新しいワークステーションを設定したりエディターを切り替えたりする際に、個人のシート保有者が組織のプライバシー基準から逸脱するのを防げます。

### 実例診断: ポリシーとエディター設定を区別する

予期しない結果は適用範囲から診断します。あるチームメンバーが、組織のコンテンツ除外に *.env が登録されているのに、別の開発者はMarkdownファイルで提案を依頼できると報告しています。これは除外の失敗を示していません。パターンは環境ファイルを対象としており、Markdownではありません。また、ローカルの言語別設定はそのファイル形式でインライン補完を表示するかを制御します。ポリシーを変更する前に、正確なパス、適用されるはずの規則、ライセンスとリポジトリのコンテキスト、エディターの状態表示を確認してください。

プライバシー制御と操作性の設定は、別々のレビュー項目として扱います。組織の除外は、対象のライセンスとリポジトリのコンテキストに引き継がれる境界です。ローカルの言語別切り替えは、その言語の補完をエディターに表示するかを変更します。機密パスが除外されたと主張するためにユーザー設定を使ってはいけません。所有者が適用範囲を確認する前に、一致する除外を緩めてもいけません。設定と状態ツールチップを確認し、対象に一致する無害なパスと一致しないパスでテストします。

2つ目のエディターを導入する場合は、設定スニペットがすべての製品で同じようにサポートされると思い込まず、実際に有効な動作を比較します。中央管理のポリシー、ローカル設定、開発者がそれぞれを確認する方法を記録します。サンプルパス、期待する一致、観測した状態表示も含めます。これにより、サポートチケットに機密ソースをコピーせず、後からポリシー変更をレビューできます。

:::predict 証拠: 組織ポリシーは *.env を除外します。開発者には除外マークのないREADME.mdで補完候補が表示され、ローカルではMarkdownだけインライン補完が無効です。組織の除外が壊れていると実証されていますか。
いいえ。README.md は *.env 規則に一致せず、Markdown切り替えは別のローカル設定です。どちらかの制御が失敗したと結論づける前に、対象となる環境ファイルでポリシーを検証し、ローカルの言語設定を別途確認してください。
:::

:::warning よくある落とし穴
- **開発者の個人 GitHub オプトアウトが仕事用ノート PC にも適用されると思い込む**: 開発者が組織のシートではなく個人の Copilot Free/Pro アカウントにサインインすると、企業のコンテンツ除外と組織ポリシーは適用されません。
- **IDE のプロキシ設定で TLS 証明書の検証を無効にする**: 企業プロキシのエラーを回避するために `http.proxyStrictSSL: false` を設定すると、通信のセキュリティが弱まります。代わりに企業のルート CA 証明書を正しくインストールしてください。
- **リポジトリのコンテンツ除外が個人リポジトリも保護すると期待する**: リポジトリレベルのコンテンツ除外は、組織所有のリポジトリでのみ利用できます。
- **大文字と小文字を区別する除外ルールを記述し、`*.ENV` は除外されないと考える**: GitHub Copilot の `fnmatch` コンテンツ除外パターンでは、大文字と小文字が区別されません。
- **Markdown の補完が煩わしいという理由だけで IDE 全体の Copilot をオフにする**: コード言語全体を無効にするのではなく、言語ごとの設定 (`"plaintext": false`、`"markdown": false`) を使用してください。
:::

:::exam-lens 試験のポイント
- **個人の登録者**が管理するプライバシー制御と、**Copilot Business** および **Copilot Enterprise** の組織が適用してロックするポリシーを区別する。
- **コンテンツ除外**の設定場所 (組織設定または組織所有リポジトリの設定)、大文字と小文字を区別しない `fnmatch` パターンを使用すること、組織ルールが読み取り専用でリポジトリに継承される仕組みを理解する。
- 安全な IDE **エディター設定** (言語ごとの補完切り替え、ショートカットの割り当て、Next Edit Suggestions、プロキシ/CA 設定) を把握する。
- シートの割り当てによって個人プランが無効になり、組織のプライバシー方針が適用される理由を理解する。
:::

## まとめ

- 個人の登録者はパブリックコードのフィルタリングとトレーニングのオプトアウトを自分で制御します。一方、Business と Enterprise のシートでは、ロックされた組織/エンタープライズポリシーが継承され、既定でトレーニング対象から除外されます。
- コンテンツ除外では、組織または組織所有リポジトリのレベルで、大文字と小文字を区別しない `fnmatch` パターンを使用します。
- 開発者は、組織の保護策を上書きせずにローカル IDE 設定 (言語ごとの切り替え、ショートカット、表示設定、プロキシ構成) をカスタマイズできます。
- 企業シート、コンテンツ除外、検証済みプロキシ証明書を組み合わせることで、開発者の生産性とプライバシーコンプライアンスの両方を維持できます。
