---
id: ghc-l-6.2
exam: github-copilot
lang: ja
title: 公開コードとの一致フィルタリングの設定
summary: 個人および組織のポリシーで GitHub Copilot の公開コードとの一致フィルタリングを有効化して設定し、許可されている場合は公開コード参照ログを確認します。
---

## シナリオ

オープンソースコンプライアンスの責任者が、プルリクエスト内の `fizzbuzz.js` のコード片が、GitHub 上の GPL-3.0 ライセンスの公開リポジトリと一致していることに気づきました。彼女は、GitHub Copilot が公開コードとの一致をどのようにチェックするのか、別のチームが一致コードをブロックしていると思っていたのに、そのコード片が開発者の JetBrains IDE に表示されたのはなぜか、また、一致コードが許可されている場合にエンジニアが正確なリポジトリ URL とライセンスの種類をどう確認できるのかを尋ねています。公開コードフィルタリングを適切に設定し、`[Public Code References]` を監査する方法を示す必要があります。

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

## よくある落とし穴

- **`Allow` モードではオープンソースライセンスとの一致が記録されないと思い込む**: `Allow` を選択しても、対応 IDE は正確なリポジトリ URL とライセンスタグを含む `[Public Code References]` をログに記録するため、チームは一致を監査できます。
- **20文字の一行コードで約150文字のフィルタが作動すると期待する**: 比較ウィンドウに満たない短い定型コードはブロックされません。基本的な言語構文は普遍的だからです。
- **org のシートを使いながら、個人の GitHub 設定で公開コードの設定を変更しようとする**: Organization と Enterprise のポリシーは、個人の設定を上書きしてロックします。
- **Neovim のような非対応エディターを使い、コード参照ログがあると思い込む**: Copilot Feature Matrix によると、コード参照は VS Code、Visual Studio、JetBrains IDE、Eclipse でサポートされていますが、Xcode と Neovim ではサポートされていません。
- **`[NOASSERTION]` を「パブリックドメイン / 自由にコピー可能」と扱う**: `[NOASSERTION]` は、GitHub のライセンス検出機能が標準ライセンスファイルを識別できなかったことを示すだけです。別途確認できない限り、法律上はすべての権利が留保されます。

## 試験のポイント

- アウトバウンドの post-processing 中に Copilot の公開コードとの一致フィルタで使われる**約150文字**の比較ウィンドウを理解します。
- **`Block`**（一致または類似一致する提案を表示前に抑制し、商用知的財産の保護に必要）と **`Allow`**（提案を表示し、リポジトリ URL とライセンス識別子を含む **`[Public Code References]`** を生成）を区別します。
- ユーザーに org から割り当てられたシートがある場合、個人設定が Organization または Enterprise のポリシーで上書きされることを覚えておきます。
- IDE の参照ログで、`[NOASSERTION]` と明示的な SPDX ライセンス（`[GPL-3.0]` など）を見分けます。

## 要約

- GitHub Copilot の公開コードフィルタは、提案とその周辺約150文字のコードを、GitHub 上の公開リポジトリと照合します。
- ポリシーを `Block` に設定すると、一致コードや類似コードは表示前に破棄され、商用知的財産を保護するための重要な対策を満たせます。
- ポリシーを `Allow` に設定するか、`Block` モードのないサーフェスを使うと、開発者は一致する URL とライセンスの種類を示す `[Public Code References]` ログを確認できます。
- Organization と Enterprise のポリシーは、org から割り当てられたすべてのシートについて、個人のサブスクライバー設定より優先されます。
