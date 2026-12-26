---
id: ghc-l-6.2
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-6.2
lang: ja
title: 公開コードとの一致フィルタリングの設定
summary: 個人および組織のポリシーで GitHub Copilot の公開コードとの一致フィルタリングを有効化して設定し、許可されている場合は公開コード参照ログを確認します。
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/how-tos/manage-your-account/manage-policies
  title: Managing GitHub Copilot policies as an individual subscriber (GitHub Docs)
  checked: 2026-12-18
  expect:
  - 150 characters
  - block
  - allow
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/copilot-for-common-tasks/find-matching-code
  title: Finding public code that matches GitHub Copilot suggestions (GitHub Docs)
  checked: 2026-12-18
  expect:
  - '[public code references]'
  - license type
  - log file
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
オープンソースコンプライアンスの責任者が、プルリクエスト内の `fizzbuzz.js` のコード片が、GitHub 上の GPL-3.0 ライセンスの公開リポジトリと一致していることに気づきました。彼女は、GitHub Copilot が公開コードとの一致をどのようにチェックするのか、別のチームが一致コードをブロックしていると思っていたのに、そのコード片が開発者の JetBrains IDE に表示されたのはなぜか、また、一致コードが許可されている場合にエンジニアが正確なリポジトリ URL とライセンスの種類をどう確認できるのかを尋ねています。公開コードフィルタリングを適切に設定し、`[Public Code References]` を監査する方法を示す必要があります。
:::

## 知っておくべきこと

### 公開コードとの一致フィルタリングの仕組み

アウトバウンドの post-processing 中に、GitHub Copilot は候補コードの提案を、GitHub 上で公開されている膨大なコードのインデックスと照合できます。

- **比較ウィンドウ（約150文字）**: ほとんどの Copilot 製品では、重複検出機能が、生成されたコード提案とその周辺コードを合わせた約**150文字**を、GitHub 上の公開リポジトリと照合します。
- **2つのポリシーモード（`Block` と `Allow`）**:
  - **`Block`（公開コードとの一致を無効化）**: 一致または類似一致が検出されると、提案は破棄され、ユーザーには表示されません。これは、プロプライエタリな商用コードベースに推奨される設定であり、商用知的財産の補償を受けるために必要な緩和策です。
  - **`Allow`（公開コードとの一致を有効化）**: 一致する提案が開発者に表示されます。対応 IDE では、Copilot は一致した公開リポジトリの URL と検出されたオープンソースライセンス（`MIT`、`GPL-3.0`、ライセンスファイルが検出されない場合の `NOASSERTION` など）を記載した**コード参照**を記録します。
- **短い定型的なコード片**: 約150文字の比較しきい値に満たない非常に短いコード片や、広く使われている単純な式は、実質的な一致として扱われません。これにより、`for (let i = 0; i < n; i++)` のような基本構文で誤検出が起きるのを防ぎます。

### ポリシーの設定場所と優先順位

- **個人のサブスクライバー**: **Profile picture > Copilot settings > Suggestions matching public code**（`Allow` または `Block`）で設定します。組織による上書きがない限り、変更はユーザーがサインインするすべてのサーフェスに適用されます。
- **Organization および Enterprise アカウント**: **Enterprise > AI controls** または **Organization Settings > Copilot > Policies > Suggestions matching public code** で設定します。Enterprise がこの設定をロックすると、Organization のオーナーは変更できません。また、Organization からシートを割り当てられたユーザーは、個人アカウントの設定が Organization の選択内容で上書きされ、ロックされます。
- **`Block` モードをサポートしない製品**: 特定の Copilot サーフェスまたはクライアントが `Block` モードをサポートしない場合、Copilot は、コード参照に対応している環境では公開コード参照を表示・記録する動作にフォールバックします（Copilot Feature Matrix を確認してください。VS Code、Visual Studio、JetBrains IDE、Eclipse はコード参照に対応していますが、Xcode と Neovim は対応していません）。

### IDE ログでの `[Public Code References]` の確認

`Suggestions matching public code` が `Allow` に設定されている場合、または `Block` による適用がない対応サーフェスを使っている場合、公開コードと一致する提案を受け入れると、IDE のログに **`[Public Code References]`** エントリが書き込まれます。

- **JetBrains IDE**: **Help > Show Log in Finder/Explorer**（例: `idea.log`）を開き、`[Public Code References]` を検索します。
- **Visual Studio Code**: **GitHub Copilot** の出力パネルまたは **GitHub Copilot Log** を開き、`[Public Code References]` エントリを探します（コード参照 UI やチャット UI にはクリック可能な参照リンクも表示されます）。

各ログエントリには次の情報が記録されます。

1. 提案を受け入れた時刻。
2. 対象ファイルのパス、行番号、列番号。
3. 一致した公開 GitHub URL の番号付きリスト。各 URL には固定コミット SHA と、リポジトリの SPDX ライセンスラベル（例: `[GPL-3.0]` または `[NOASSERTION]`）が含まれます。

| モード / シナリオ | 約150文字の公開コードとの一致時の動作 | 開発者に表示される情報 | 最適な用途 |
| --- | --- | --- | --- |
| `Block`（org/enterprise または個人） | 提案はレンダリング前に抑制される | 一致は表示されず、元のコードまたは短い補完のみが表示される | 商用のプロプライエタリ開発とコンプライアンス |
| 対応 IDE（VS Code、JetBrains、VS、Eclipse）での `Allow` | 提案が表示され、一致する参照は受け入れ時にログに記録される | `[Public Code References]` に URL、コミット SHA、ライセンスが表示される | オープンソースの調査やライセンス互換性を監査するチーム |
| `Block` に対応していないサーフェス | 対応している環境では参照表示にフォールバックする | コード参照の対応状況は Copilot Feature Matrix で確認する | 対応するフル機能 IDE への統一を進めるチーム |

## 実際の手順

GitHub 上で Enterprise または Organization 全体の公開コードフィルタリングを確認してロックし、`Allow` を意図的に許可したテスト用サンドボックスで `[Public Code References]` の監査を練習します。

まず、GitHub.com 上の Organization で公開コードとの一致を**ブロック**するには、次の手順に従います。

1. **Organizations > Your Organization > Settings > Copilot > Policies** に移動します（すべての org で設定をロックする場合は **Enterprise > AI controls**）。
2. **Suggestions matching public code** を見つけます。
3. **Disabled**（UI コントロールによっては **Blocked**）を選択し、**Save** を確定します。
4. メンバーの個人用 **Copilot settings** で、ドロップダウンに Organization から継承した設定または無効化された設定が表示されていることを確認します。

次に、**Suggestions matching public code** を **Allowed** に設定しているオープンソース調査用 Organization で、古典的なアルゴリズムの補完（`fizzBuzz` など）を受け入れた後、IDE ログを確認します。

```text
2026-12-18 09:22:12,045 [5581906] INFO - #copilot - [Public Code References] Text found matching public code in file:///Users/dev/repos/sample/fizzbuzz.js [Ln 1, Col 10] near fizzBuzz() ...:
1) [NOASSERTION] https://github.com/example-org/todos/blob/ae427a721c7784da64a619ba17f60637fe1cc819/Loops/fizzbuzz/fizzbuzz.js
2) [GPL-3.0] https://github.com/example-dev/algocasts/blob/34b423517486f908ca167b390d3b8bd05653829f/exercises/fizzbuzz/index.js
```

このログエントリを読むと、エンジニアは一致 #2 に `[GPL-3.0]` のコピーレフトライセンスが付いていることと、一致 #1 が `[NOASSERTION]` であること（ライセンスファイルが存在しない場合、デフォルトではすべての権利が留保されます）をすぐに確認できます。そのため、プルリクエストを作成する前に、ロジックを一から書き直すか、別の実装に置き換えるよう開発者に促せます。

### 実例診断: 公開コード参照をレビューに回す

Public Code Referencesログは、法的な結論を自動的に示すものではなく、確認すべき証拠です。提示された例では、受け入れられた提案にGPL-3.0とNOASSERTIONのラベルが付いた2つのリポジトリURLが関連付けられています。チームが対象の受け入れ済みブロックを特定できるよう、レビュー記録にタイムスタンプ、ファイル位置、コミット参照、ライセンスラベルを保存します。NOASSERTIONをコピー許可と説明しないでください。このレッスンでは、検出器が標準ライセンスファイルを特定できなかったという意味です。

組織ポリシーがBlockの場合、該当する提案が表示されるべきだったか判断する前に、組織またはエンタープライズで有効な設定と開発者のライセンス割り当てを確認します。サンドボックスで意図的にAllowを使っているなら、マージ前に参照を確認し、ライセンス互換性の判断を通常のレビュー担当者に回します。提示された比較範囲より短い一般的な式では参照が生成されない場合があるため、ログにないことは全行が固有だという証明ではありません。フィルターと参照は1つの制御であり、完全な来歴分析ではありません。

一致が重要な場合は提案ブロックを保留し、チーム要件と実装方法を比較したうえで、権限を持つレビュー担当者に適用ライセンスのもとで書き換え、置き換え、続行のどれを選ぶか判断してもらいます。その判断を正確なコードとポリシー状態に関連付けてください。一致したリポジトリコードを新しいプロンプトに貼り付けてCopilotに再現させてはいけません。これはレビューの目的を損ない、プロンプトの安全策にも反します。

:::predict 証拠: Allowのサンドボックスでは、受け入れた提案のログに記録されたファイル位置とともに、GPL-3.0のリポジトリとNOASSERTIONのリポジトリが1つずつ記載されています。2つ目の参照を制限なしのコピー許可として扱い、レビューなしにマージできますか。
いいえ。NOASSERTIONは標準ライセンスが特定されなかったことを示し、コピーが許可されるという意味ではありません。両方の参照を保存し、該当ブロックを保留して、チームのライセンス互換性レビューで適用規約のもとで書き換える、置き換える、続行するかを判断します。
:::

```oca-lab
{
  "id": "ghc-6-2-public-reference-review",
  "type": "branch",
  "title": "マージ前に公開コード参照をレビューする",
  "prompt": "合成ケース: Allowのサンドボックスで、src/fizzbuzz.js に受け入れられた提案のPublic Code Referencesログに2つのリポジトリURLがあり、1つはGPL-3.0、もう1つはNOASSERTIONと表示されています。2つ目のラベルには制限がないように見えるため、開発者はマージを提案しています。証拠に基づく対応と次の手順を選んでください。",
  "trademark": "合成したチーム証拠を使うGitHub Copilotワークフロー学習用の例題です。",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "記録された2つの参照に対し、レビュー担当者はどう対応すべきですか。",
      "choices": [
        {
          "label": "NOASSERTIONをパブリックドメインの許可と見なしてマージする。",
          "verdict": "avoid",
          "outcome": "このラベルは許可を証明しません。またGPL-3.0の参照もレビューが必要です。",
          "explain": "ライセンス情報が特定できないことから許諾を推測しない。"
        },
        {
          "label": "ログを削除し、Copilotに同じ実装を再現するよう依頼する。",
          "verdict": "avoid",
          "outcome": "これは来歴を示す証拠を捨て、プロンプト安全策にも反します。",
          "explain": "レビューを回避するために新しいプロンプトを使わない。"
        },
        {
          "label": "正確なログ情報を保存し、ライセンス互換性レビューのため該当ブロックを保留する。",
          "verdict": "best",
          "outcome": "位置とラベルがあれば、対象の内容を正確にレビューへ回せます。",
          "explain": "来歴の証拠を変更とともに保管する。",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "レビューが始まりました。証拠に合う次の行動はどれですか。",
      "choices": [
        {
          "label": "フィルターがライセンスの完全な分析を行ったと見なす。",
          "verdict": "avoid",
          "outcome": "フィルターと参照は安全策であり、完全な来歴判断ではありません。",
          "explain": "ポリシーと互換性を別々に確認する。"
        },
        {
          "label": "ログがなければ今後の行も固有だと仮定する。",
          "verdict": "avoid",
          "outcome": "短い一般的なコード片では参照が発生しない場合があります。",
          "explain": "明示された限界を踏まえてログを証拠として扱う。"
        },
        {
          "label": "権限を持つレビュー担当者に、適用規約のもとで書き換え、置き換え、続行のどれを選ぶか判断してもらう。",
          "verdict": "best",
          "outcome": "この方法なら判断を既定のライセンスレビュープロセスに委ねられます。",
          "explain": "判断を正確なコードとポリシー状態に関連付ける。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **`Allow` モードではオープンソースライセンスとの一致が記録されないと思い込む**: `Allow` を選択しても、対応 IDE は正確なリポジトリ URL とライセンスタグを含む `[Public Code References]` をログに記録するため、チームは一致を監査できます。
- **20文字の一行コードで約150文字のフィルタが作動すると期待する**: 比較ウィンドウに満たない短い定型コードはブロックされません。基本的な言語構文は普遍的だからです。
- **org のシートを使いながら、個人の GitHub 設定で公開コードの設定を変更しようとする**: Organization と Enterprise のポリシーは、個人の設定を上書きしてロックします。
- **Neovim のような非対応エディターを使い、コード参照ログがあると思い込む**: Copilot Feature Matrix によると、コード参照は VS Code、Visual Studio、JetBrains IDE、Eclipse でサポートされていますが、Xcode と Neovim ではサポートされていません。
- **`[NOASSERTION]` を「パブリックドメイン / 自由にコピー可能」と扱う**: `[NOASSERTION]` は、GitHub のライセンス検出機能が標準ライセンスファイルを識別できなかったことを示すだけです。別途確認できない限り、法律上はすべての権利が留保されます。
:::

:::exam-lens 試験のポイント
- アウトバウンドの post-processing 中に Copilot の公開コードとの一致フィルタで使われる**約150文字**の比較ウィンドウを理解します。
- **`Block`**（一致または類似一致する提案を表示前に抑制し、商用知的財産の保護に必要）と **`Allow`**（提案を表示し、リポジトリ URL とライセンス識別子を含む **`[Public Code References]`** を生成）を区別します。
- ユーザーに org から割り当てられたシートがある場合、個人設定が Organization または Enterprise のポリシーで上書きされることを覚えておきます。
- IDE の参照ログで、`[NOASSERTION]` と明示的な SPDX ライセンス（`[GPL-3.0]` など）を見分けます。
:::

## 要約

- GitHub Copilot の公開コードフィルタは、提案とその周辺約150文字のコードを、GitHub 上の公開リポジトリと照合します。
- ポリシーを `Block` に設定すると、一致コードや類似コードは表示前に破棄され、商用知的財産を保護するための重要な対策を満たせます。
- ポリシーを `Allow` に設定するか、`Block` モードのないサーフェスを使うと、開発者は一致する URL とライセンスの種類を示す `[Public Code References]` ログを確認できます。
- Organization と Enterprise のポリシーは、org から割り当てられたすべてのシートについて、個人のサブスクライバー設定より優先されます。
