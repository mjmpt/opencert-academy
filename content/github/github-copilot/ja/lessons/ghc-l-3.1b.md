---
id: ghc-l-3.1b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-3.1
lang: ja
title: 入力処理、プロンプト構築、プロキシフィルタリング、ポストプロセッシング
summary: コンテキスト収集とFIMプロンプト構築から、Azure proxy、toxicity、security、public-code filtersまで、GitHub Copilotのインバウンドおよびアウトバウンド処理パイプラインをたどります。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/training/modules/introduction-prompt-engineering-with-github-copilot/3-github-copilot-user-prompt-process-flow
  title: GitHub Copilot user prompt process flow (Microsoft Learn)
  checked: 2026-12-23
  expect:
  - fill-in-the-middle
  - proxy filter
  - post-processing
- url: https://docs.github.com/en/copilot/how-tos/manage-your-account/manage-policies
  title: Managing GitHub Copilot policies as an individual subscriber (GitHub Docs)
  checked: 2026-12-18
  expect:
  - 150 characters
  - suggestions matching public code
  - near match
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
アプリケーションセキュリティアーキテクトが、開いているエディター内の数行のTypeScriptが、GitHub Copilotによってどのようにcompletionへ変換されるかを確認しています。プロンプトがLLMに届く前に何が起こるのか（prefixとsuffixのコードがどのように組み立てられるか、prompt-extraction攻撃を何が防ぐか、PIIや攻撃的なテキストが除去されるか）と、LLMの応答後に何が起こるのか（安全でないコードやpublic repositoryとの重複が、開発者の画面に届く前にどう検出されるか）を知りたいと考えています。インバウンドとアウトバウンドの両方のパイプラインを正確にたどる必要があります。
:::

## 知っておくべきこと

### インバウンドフロー: コンテキスト収集とプロンプト構築

AI modelへのリクエストが送られる前に、Copilot clientとbackendは、次の3つのインバウンド段階にわたって構造化されたプロンプトを構築します。

1. **コンテキストの収集と安全なHTTPS送信**: エディターでの入力によって起動された場合も、chatの質問を送信した場合も、clientは暗号化されたHTTPS経由でリクエストを送信します。同時に、Copilotはローカルのコンテキスト情報を収集します。
   - カーソル位置の**前後**のコード。
   - アクティブファイルの**ファイル名とファイル形式/拡張子**。
   - IDEで**隣接するopen tab**のスニペット（content exclusionによってブロックされたファイルは除外）。
   - **プロジェクト構造、ファイルパス、検出された言語/framework**。
2. **Fill-in-the-Middle (FIM) の前処理**: Copilotは、カーソルより*上*のテキストだけから予測するのではなく、**Fill-in-the-Middle (FIM)**を使って、カーソル前のprefixとカーソル後のsuffixの両方を取り込みます。これにより、カーソルより下にすでにある閉じ波括弧、return文、cleanup logicをcompletionが重複して出力することを防ぎます。
3. **プロンプトの構築**: system instruction、（有効な場合は）repository custom instruction、会話履歴またはchat mention、収集したファイルコンテキストが、対象modelのtoken budget内に収まるよう組み立てられます。

### インバウンドのproxy filteringとtoxicity/privacy screening

組み立てられたプロンプトは、LLMに届く前に**proxy server**を通過します。

- **Proxy filter（不正利用対策とprompt security）**: proxyは通信を検査し、内部instructionやmodelの生成内部情報を明かすようシステムを操作するprompt-hackingの試みをブロックします。
- **Toxicity filtering**: content-filtering algorithmがインバウンドテキストをスキャンし、intent extractionと生成に進む前に、ヘイトスピーチ、攻撃的な言葉、有害な内容をブロックします。
- **Personal data filtering**: インバウンドfilterは、LLMのinference前に、ユーザーのプライバシー保護のため個人データ（氏名、住所、識別番号など）を積極的に検出して除外します。

### コード生成とアウトバウンドのポストプロセッシング

インバウンドfilterを通過すると、プロンプトは選択されたLLM（またはルーティングされたmodel）に届き、候補completionまたはchat tokenが生成されます。IDEに1 byteでも表示される前に、応答は**アウトバウンドのポストプロセッシング**を通過します。

1. **アウトバウンドtoxicity filter**: 有害または攻撃的な生成結果を除去します。
2. **コード品質とsecurityのチェック**: proxyがポストプロセッシングのチェックを適用し、cross-site scripting (XSS)やSQL injection patternなど、一般的なsecurity上の欠陥やbugを検出します。
3. **Matching public code filter（任意のpolicy）**: 有効な設定が`Block`の場合、Copilotはコード提案と、その前後およそ**150文字**のコードをGitHub上のpublic repositoryと比較します。一致または類似が見つかった場合、ユーザーに届く前に**切り詰めるか破棄**します。`Allow`に設定されている場合（または`Block`に対応していないtoolの場合）、一致するpublic codeにはrepositoryとlicenseの参照情報が注記されます。
4. **配信とフィードバックループ**: すべてのチェックを通過した提案だけが整形され、clientに配信されます。その後のユーザー操作（accept、edit、dismiss）は運用telemetryに反映され、提案の関連性向上に役立ちます。

| パイプライン段階 | 方向 | 実行場所 | 主な役割 |
| --- | --- | --- | --- |
| コンテキスト収集とFIM | インバウンド | Client IDE / prompt builder | prefix、suffix、ファイル名、open tabを収集し、Fill-in-the-Middleを適用 |
| Proxy filter | インバウンド | GitHub の Azure テナントまたは別のモデルプロバイダー | prompt-extraction/hackingの試みをブロックし、通信を検証 |
| Toxicityとpersonal dataのfilter | インバウンド | Copilot safety pipeline | ヘイトスピーチ、攻撃的な入力、個人データ（氏名、住所、ID）を検査 |
| LLM inference | コア | ホストされたCopilot model endpoint | プロンプトとコンテキストに基づいて候補tokenを生成 |
| ポストプロセッシングの品質チェックとpublic-code check | アウトバウンド | Copilot proxy / safety layer | XSS/SQLi、toxicity、および約150文字のpublic codeとの一致を検査し、問題があれば破棄または切り詰め |

## 実際の動作

開発者がVS Codeで`src/orders/lookup.ts`を編集し、隣接するtabで`src/orders/types.ts`を開いているとします。カーソル位置（`|`）のエディター内容を確認してください。

```typescript
import { OrderRecord } from "./types";

export async function findOrderByCustomer(db: Database, customerId: string): Promise<OrderRecord | null> {
  // Query orders table safely for this customerId
  |
  if (!row) {
    return null;
  }
  return mapRowToOrder(row);
}
```

このcompletionリクエストをインバウンドとアウトバウンドのパイプラインがどのように処理するか、順を追って確認します。

1. **コンテキスト収集とFIM**: Copilotはprefix（`findOrderByCustomer`のsignatureとcomment）、suffix（`if (!row) { return null; } return mapRowToOrder(row);`）、ファイル名（`lookup.ts`）、隣接tabの`types.ts`にある`OrderRecord`の定義を収集します。FIMによって、Copilotは`if (!row)`の直前に`row`が必要であることを認識します。
2. **Proxyとtoxicity/PII filtering**: 組み立てられたプロンプトはHTTPS経由でGitHubのAzure proxyに送信され、prompt injection exploit、ヘイトスピーチ、個人データそのものが含まれていないか確認されます。
3. **LLM inference**: modelは`const row = await db.queryOne("SELECT * FROM orders WHERE customer_id = $1", [customerId]);`を生成します。
4. **アウトバウンドのポストプロセッシング**:
   - Toxicityとsecurityのfilterが提案をチェックします（parameterized queryの`$1`は通過しますが、`"SELECT ... " + customerId`のような単純なSQL連結は検出対象になります）。
   - 組織で**Suggestions matching public code = Block**を適用している場合、約150文字の重複検出機能が、そのスニペットがGitHub上のpublic fileと一致しないかを確認します。一致すれば、提案は破棄されます。
5. **配信**: 安全なparameterized statementだけが`if (!row)`の直前にghost textとして表示されます。

:::predict TypeScript の補完にはカーソルの前後のコードが含まれ、生成されたSQLにはパラメーター用プレースホルダーがあります。また、組織では公開コード一致ポリシーを Block にしています。コードがエディターに表示される前の確認を、どのような証拠に基づいて説明できますか。

**回答:** インバウンド処理ではコンテキストを収集し、推論前にプロキシと安全性フィルターを適用します。アウトバウンド処理では候補コードの有害な内容、一般的なセキュリティパターン、設定された公開コード一致を確認します。すべての確認を通過した提案だけが配信されます。
:::

:::warning よくある落とし穴
- **Copilotはカーソルより上の行だけを読むと思い込む**: CopilotはFill-in-the-Middle (FIM)を使用するため、カーソル*より下*のコードもcompletionに大きく影響します。カーソルより下にある古いコードや矛盾したコードは、提案の品質を下げます。
- **アウトバウンドfilterを完全なSASTの代わりにする**: アウトバウンドのsecurity checkはSQLiやXSSのような一般的なpatternを検出しますが、CodeQL、Dependabot、完全なintegration testの代わりにはなりません。
- **インバウンドPII filterがすべての内部secretやAPI keyを検出すると期待する**: content filterが対象にするのは一般的な個人データの形式であり、すべての独自tokenやconfig stringではありません。content exclusionとsecret scanningを使用してください。
- **無関係なファイルを隣接するeditor tabで開いたままにする**: 隣接tabもコンテキスト収集に使われるため、閉じるか除外しないと、無関係なscriptがプロンプトに混入します。
- **提案がアウトバウンドfilterに失敗した場合の動作を誤解する**: 失敗した部分は、warning bannerを表示せずに、切り詰めるか破棄されます。
:::

:::exam-lens 試験のポイント
- **インバウンド**パイプラインの順序を説明する: HTTPS送信とコンテキスト収集（カーソル前後、ファイル名、open tab、プロジェクト構造）と**Fill-in-the-Middle (FIM)** -> **proxy filter** -> **toxicityとpersonal dataのfiltering** -> **LLMによるコード生成**。
- **アウトバウンド**パイプラインの順序を説明する: **ポストプロセッシング**（toxicityの除去、XSS/SQLiを対象とするコード品質/security check、任意の約150文字の**matching public code** filterによる一致箇所の破棄または切り詰め） -> **配信とフィードバックループ**。
- **Fill-in-the-Middle (FIM)**が解決する問題、つまりカーソル前後のprefixとsuffixの両方を取り込むことを説明する。
- prompt-hackingの試みがmodelに届く前にAzure proxy layerでブロックされる理由を理解する。
:::

## まとめ

- Copilotのインバウンドパイプラインはローカルコンテキストを収集し、Fill-in-the-Middle (FIM)の前処理を適用してから、proxyにHTTPS経由でプロンプトを送信します。
- インバウンドのproxyとsafety filterは、LLM inferenceの前にprompt manipulation、ヘイトスピーチ、個人データをブロックします。
- アウトバウンドのポストプロセッシングは、生成コードのtoxicity、XSSやSQL injectionなどの一般的な脆弱性、そして任意の約150文字のpublic GitHub codeとの一致を検査します。
- アウトバウンドcheckに失敗した提案は、開発者のeditorに届く前に切り詰めるか破棄されます。
