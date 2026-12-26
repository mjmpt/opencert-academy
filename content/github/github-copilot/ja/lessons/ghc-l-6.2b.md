---
id: ghc-l-6.2b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-6.2
lang: ja
title: トラブルシューティングの提案、content exclusions、ネットワークの問題
summary: GitHub Copilot の提案が表示されない、意図しない content exclusions、古いクライアント、TLS プロキシエラー、ファイアウォールによるブロックを診断して解決します。
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/how-tos/troubleshoot-copilot/troubleshoot-common-issues
  title: Troubleshooting common issues with GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - diagonal line through it
  - older clients cannot communicate
  - status page
- url: https://docs.github.com/en/copilot/how-tos/troubleshoot-copilot/troubleshoot-network-errors
  title: Troubleshooting network errors for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - copilot-proxy.githubusercontent.com/_ping
  - api.githubcopilot.com/_ping
  - --verbose
- url: https://docs.github.com/en/copilot/how-tos/troubleshoot-copilot/troubleshoot-firewall-settings
  title: Troubleshooting firewall settings for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - firewall
  - allowlist
  - urls, ports, and protocols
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
月曜日の朝、プラットフォームのヘルプデスクに緊急のサポートチケットが3件届きます。Developer A は `config/billing.ts` 内で inline completions が表示されませんが、別のリポジトリにある Python ファイルでは正常に動作します。Developer B は、社内 VPN 経由では Copilot Chat も completions もまったく接続できません。Developer C は、リポジトリの content exclusions を20分前に更新したのに、チームメイトには除外対象のファイルでまだ completions が表示されます。提案、content exclusions、社内ネットワーク接続に対応する、体系的なトラブルシューティング手順が必要です。
:::

## 知っておくべきこと

### 提案が表示されない場合やクライアントの問題を診断する

inline suggestions や Copilot Chat が表示されない場合は、ローカルのクライアント状態からサービスの稼働状況へ、順番に確認します。

1. **GitHub Status page**: ローカル設定を変更する前に、GitHub Status page で GitHub Copilot または特定の AI models に影響するインシデントが発生していないか確認します。
2. **Extension と IDE のバージョン**: GitHub は Copilot extensions を頻繁に更新します。**古いクライアントは GitHub Copilot サーバーと通信できないため**、すべてのワークステーションで extension が最新の stable release に更新されていることを必ず確認します。
3. **言語ごとまたは全体での無効化**: 下部のステータスバーアイコンを確認します。completions が全体または現在の言語（Markdown や YAML など）に対して無効になっている場合は、ステータスアイコンのメニューから再度有効にします。
4. **アカウント / GHE.com へのサインイン**: ユーザーが Copilot seat を持つアカウントにサインインしていることを確認します。また、`*.ghe.com` 上の Enterprise Managed Users については、サインイン前に enterprise endpoint settings が更新されていることを確認します。
5. **Organization policy の制限**: inline completions は動作するのに Chat または Agent mode が表示されない場合は、organization または enterprise の policy によって、その機能または IDE surface が無効にされていないか確認します。

### content exclusions のトラブルシューティング

意図しない除外の挙動は、正反対の2つのケースに分かれます。

- **特定のファイルで提案が停止する（意図せずブロックされている）**: IDE の Copilot status icon を確認します。アイコンに**斜線**が入っている場合、現在のファイルに content exclusion rule が一致しているか、開いている context に適用される rule があります。アイコンにカーソルを合わせ、除外の原因が**repository** rule か **organization** rule かを tooltip で確認します。除外されたファイルは、ほかのファイルの提案にも情報を提供できないことを覚えておいてください。
- **content exclusions が適用されない（ファイルにまだ提案が表示される）**:
  1. **適用範囲**を確認します。Repository-level exclusions は、Copilot が有効な organization 所有のリポジトリにのみ適用され、個人リポジトリには適用されません。Organization-level exclusions は、その organization から seat を付与されたユーザーにのみ適用されます。
  2. **クライアントのサポート状況**を確認します。Vim/Neovim や Azure Data Studio などの editor は content exclusions を適用しません。また、古い extension version は新しい exclusion rule を無視することがあります。
  3. **pattern の構文と反映状況**を確認します。大文字と小文字を区別しない `fnmatch` の path syntax（意図しない相対 pattern ではなく `"/dir/**"` など）を確認し、反映されるまで待つか IDE session を再起動します。

### proxy、firewall、TLS certificate エラーを解決する

社内 VPN、HTTP proxy、TLS inspection を行う firewall、DNS filter は、Copilot の通信を妨げることがよくあります。GitHub は completions と Chat/agent の接続を切り分けるための、正確な診断用 endpoint を公開しています。

- **inline completions endpoint のテスト**: `curl --verbose https://copilot-proxy.githubusercontent.com/_ping`（HTTP `200` が返ることを確認します）。
- **Copilot Chat endpoint のテスト**: `curl --verbose https://api.githubcopilot.com/_ping`（HTTP `200` が返ることを確認します）。
- **HTTP proxy 経由のテスト**: `curl --verbose` に `-x http://YOUR-PROXY-URL:PORT -i -L` を追加して、proxy の経路と認証を確認します。
- **certificate revocation / 社内 CA の問題を診断する**: `curl` が certificate または revocation error で失敗し、`--insecure` を使ったテストでのみ成功する場合、ワークステーションまたは IDE の trust store に社内 proxy の root/intermediate CA certificate がありません。**本番環境で `--insecure` や SSL check の無効化を続けないでください**。代わりに、organization CA certificate を OS/Node/IDE trust store にインストールし、社内 firewall の allowlist で必要な GitHub Copilot URL、port（HTTPS `443`）、protocol が許可されていることを確認します。

| 症状 | 最も可能性の高い原因 | 診断用コマンドまたは UI での確認 | 解決方法 |
| --- | --- | --- | --- |
| status icon に斜線が入っている | ファイルが repo または org の content exclusion に一致した | status icon にカーソルを合わせて tooltip を確認 | 機密情報を保護するための想定された挙動であればそのままにします。そうでなければ GitHub settings で `fnmatch` pattern を調整します |
| repo で exclusions が無視される | 個人リポジトリ、未対応 IDE（Neovim）、または glob の誤り | repo owner、IDE 対応状況、`fnmatch` pattern を確認 | repo を org に移動し、対応 IDE を使い、path syntax を修正します |
| 古い IDE で extension の接続に失敗する | 非推奨の Copilot extension version | IDE の Extensions / Plugins version を確認 | IDE と GitHub Copilot extension/plugin を更新します |
| VPN / proxy 経由で completions が失敗する | `copilot-proxy.githubusercontent.com` がブロックされている、または proxy 認証に問題がある | `curl --verbose https://copilot-proxy.githubusercontent.com/_ping` | URL/port を allowlist に追加するか、IDE で `-x` HTTP proxy を設定します |
| completions は動作するが Chat が失敗する（または TLS error が発生する） | `api.githubcopilot.com` がブロックされている、または proxy CA が信頼されていない | `curl --verbose https://api.githubcopilot.com/_ping` | Chat endpoint を allowlist に追加し、社内 root CA cert をインストールします |

## 実際の手順

再現可能な診断手順を使って、ヘルプデスクの3件のチケットを順に確認します。

**Developer A**（`config/billing.ts` で completions が表示されない）の場合:

1. Developer A に、VS Code または JetBrains の下部にある status bar icon を確認してもらいます。
2. Copilot icon に**斜線**が表示され、カーソルを合わせると `Excluded by organization policy: *.ts` または `*/config/**` と表示されます。
3. `config/billing.ts` を exclusion list に含める必要があるか、org owner に確認します。`config/billing.ts` が機密情報を含まないアプリケーションの routing ファイルで、`config/billing-keys.json` に secrets が含まれている場合は、org/repo の `fnmatch` rule を `"/config/**"` から `"/config/*-keys*"` に絞り込みます。

**Developer B**（社内 VPN 経由で接続できない）の場合:

```sh
# 1. Test direct reachability to completions and chat ping endpoints
curl --verbose https://copilot-proxy.githubusercontent.com/_ping
curl --verbose https://api.githubcopilot.com/_ping

# 2. Test via the corporate HTTP proxy
curl --verbose -x http://proxy.corp.example.com:8080 -i -L https://copilot-proxy.githubusercontent.com/_ping
```

`curl` が `unable to get local issuer certificate` または certificate revocation failure を報告する場合:

1. TLS inspection が原因で、firewall による通信遮断ではないことを確認するため、一時的に `--insecure` を使って一度だけテストします。
2. 社内 proxy の root CA `.pem` file をエクスポートし、開発者の OS trust store に登録します。Node-based extensions または Copilot CLI で必要な場合は `NODE_EXTRA_CA_CERTS` も設定します。その後、`HTTP/2 200` が返るまで、`--insecure` を使わずに `curl --verbose` を再実行します。
3. 社内 networking または GitHub Support にエスカレーションする必要がある場合は、IDE diagnostic logs（VS Code の **Output > GitHub Copilot** または JetBrains の **Help > Show Log**）を収集します。

**Developer C**（exclusion が適用されない）の場合: repo が Copilot-enabled organization 所有であること（個人の fork ではないこと）を確認し、開発者が対応 IDE（Neovim ではないもの）を使っていること、`fnmatch` rule の構文が正しいことを確認してから、IDE window を reload します。

### 実例診断: 失敗したエンドポイントを切り分ける

文書化された2つのpingエンドポイントは別々にテストします。サポートシナリオではインライン補完は動く一方、Chatは動きません。copilot-proxy.githubusercontent.com/_pingから成功応答があっても、そのテスト対象エンドポイントへの到達性を示すだけです。同じプロキシ、許可リスト、TLS経路を使うapi.githubcopilot.com/_pingの到達性は証明しません。ネットワーク担当にルール変更を依頼する前に、各コマンドのステータスと証明書エラーを時刻とネットワーク条件とともに個別に記録します。

Developer Aでは、補完候補がないことだけよりも、斜線マークとツールチップの方が除外の強い証拠です。名前が示された規則がそのパスを対象にする想定か、そのファイルが適用範囲内か確認します。Developer Cでは、伝播やクライアント対応とパターン不一致を区別します。除外設定を編集する前に、リポジトリ所有者、対応エディター、パスパターン、拡張機能のバージョン、再読み込みを確認します。こうすれば、1人の補完を再表示するだけのために制御を削除せずに済みます。

詳細ログのリクエストで証明書検証に失敗し、検証を無効にした場合に限って成功するなら、エスカレーションすべき信頼チェーンの問題を示す証拠として使います。安全性を確認しないモードやstrict-SSLを無効にした状態を修正策として残してはいけません。担当するネットワーク管理者に承認済みの社内CAを提供してもらい、関連するOS、IDE、Nodeベースコンポーネントで信頼されることを確認します。その後、通常の検証を有効にして各エンドポイントを再テストします。チケットで共有するログから認証情報とトークンを除いてください。

:::predict 証拠: Developer B は copilot-proxy.githubusercontent.com/_ping から HTTP 200 を受け取りますが、api.githubcopilot.com/_ping では信頼されていない発行者エラーが発生し、証明書確認を無効にした場合だけ成功します。何が分かり、安全な次の手順は何ですか。
テスト対象の補完エンドポイントには到達できますが、Chatではこの経路に証明書信頼の問題があると分かります。検証を無効にすることが安全だとは示されていません。ネットワーク担当に承認済みCAの信頼設定を修正してもらい、証明書検証を有効にしたままChatエンドポイントを再テストします。
:::

:::warning よくある落とし穴
- **SSL verification を恒久的に無効にする（`--insecure` または `http.proxyStrictSSL: false`）**: TLS validation をオフにすると OAuth tokens や独自の source code が傍受されるおそれがあります。必ず適切な CA certificate をインストールしてください。
- **Copilot のトラブルシューティングで `github.com` への接続だけをテストする**: Copilot は専用の endpoint（`copilot-proxy.githubusercontent.com` と `api.githubcopilot.com`）を使用します。`github.com` に接続できても、firewall allowlist で Copilot が許可されている証明にはなりません。
- **org repo の個人 fork でも content exclusions が機能すると想定する**: organization repository を個人の namespace に fork すると、repository-level content exclusions は適用されなくなります。
- **デバッグ前に古い IDE extension を更新し忘れる**: 古い extension build はサーバー protocol との互換性を失い、誤解を招く接続エラーを引き起こします。
- **言語ごとの completion 無効化と content exclusions を混同する**: 言語ごとの無効化では、その言語（例: すべての `.md` files）の completions がオフになりますが、content exclusion を示す斜線付き tooltip は表示されません。
:::

:::exam-lens 試験のポイント
- IDE Copilot status icon の**斜線**と tooltip が、content exclusion の適用中を示すことを認識します。
- content exclusions が適用されない理由（org 所有ではなく個人 repo である、Vim/Neovim など未対応の client を使っている、`fnmatch` pattern が誤っている、extension が古い）を把握します。
- 診断用 endpoint **`https://copilot-proxy.githubusercontent.com/_ping`**（completions）と **`https://api.githubcopilot.com/_ping`**（Chat）、および `curl --verbose` に `-x` proxy flags を付けて firewall、proxy、TLS certificate の問題を切り分ける方法を覚えておきます。
- 提案が表示されない場合の初期 triage 手順、つまり GitHub Status page の確認、古い extensions の更新、言語ごとの toggle の確認、org policies の確認を把握します。
:::

## まとめ

- Copilot の提案が表示されない場合は、GitHub の service incident、古い IDE extensions、言語ごとの toggle、organization policies が原因であることがよくあります。
- content exclusion が適用されると、IDE status icon に斜線が表示され、tooltip に適用元の rule が示されます。
- content exclusions は個人リポジトリや Vim/Neovim などの未対応 editor には適用されず、大文字と小文字を区別しない有効な `fnmatch` patterns が必要です。
- `copilot-proxy.githubusercontent.com/_ping` と `api.githubcopilot.com/_ping` に対して `curl --verbose` を実行し、IDE diagnostic logs も使って、社内 proxy、firewall、TLS inspection の問題をトラブルシューティングします。
