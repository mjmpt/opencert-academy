---
id: ghc-l-2.1
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-2.1
lang: ja
title: IDE での GitHub Copilot の有効化と提案のトリガー
summary: 対応 IDE 全体で GitHub Copilot をインストールして有効化し、インライン補完、Next Edit Suggestions、チャット モード、統合 CLI、およびエージェント モードをトリガーする方法を解説します。
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/concepts/copilot-surfaces/copilot-in-ides
  title: GitHub Copilot in IDEs (GitHub Docs)
  checked: 2026-12-18
  expect:
  - code suggestions
  - agent mode
  - jetbrains
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/chat-with-copilot/chat-in-ide
  title: Asking GitHub Copilot questions in your IDE (GitHub Docs)
  checked: 2026-12-18
  expect:
  - ask mode
  - agent mode
  - plan mode
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/set-up-copilot/configure-in-ide
  title: Configuring GitHub Copilot in your environment (GitHub Docs)
  checked: 2026-12-18
  expect:
  - enable or disable github copilot
  - status icon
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
エンタープライズ プラットフォーム チームは、Visual Studio Code、IntelliJ IDEA、Visual Studio、および Xcode に分かれて作業する開発者をサポートしています。Copilot Business シートを割り当てた後、ヘルプデスクにチケットが届きました。ある開発者は Markdown ファイルだけで補完をオフにしたいと考えており、別の開発者はチャット モード セレクターに `Agent` オプションが表示されないと報告し、3 人目の開発者はインラインのゴースト テキスト、チャット、統合 CLI をいつ使い分けるべきか知りたいと言っています。あなたは、IDE での有効化、設定、およびすべてのトリガー サーフェスを網羅した明確なオンボーディング ガイドを作成する必要があります。
:::

## 押さえておくべきこと

### サポートされている IDE と GitHub Copilot の有効化

GitHub Copilot は、Visual Studio Code、Visual Studio、JetBrains IDE (IntelliJ IDEA、PyCharm、WebStorm、GoLand、Rider、Android Studio など)、Eclipse、Xcode、および Neovim を含む主要なデスクトップ エディタに公式の拡張機能またはプラグインを通じて統合されます。GitHub Copilot 機能マトリックスに文書化されているとおり、エディタによって機能の深さは異なります。VS Code と Visual Studio が最も幅広い機能をサポートし、Neovim はコード補完に重点を置いています。

IDE で Copilot を有効にするには、4 つの前提条件が必要です。

1. 有効な Copilot の利用資格: Copilot Free (月間の補完数およびクレジット制限の対象)、Copilot Student、個人向け有料プラン (Pro、Pro+、Max)、または Copilot Business もしくは Copilot Enterprise 組織によって割り当てられたシートのいずれか。
2. サポートされている最新の IDE バージョン。古い IDE 拡張機能は Copilot バックエンド エンドポイントとの通信に失敗する場合があります。
3. IDE マーケットプレイスからインストールされた公式の GitHub Copilot 拡張機能またはプラグイン。
4. 組織ポリシーがその IDE を許可している場合において、エディタ内での GitHub.com (または Enterprise Managed Users 用のエンタープライズ GHE.com サブドメイン) への OAuth 認証。

サインインすると、エディタ下部のステータス バーにある Copilot ステータス アイコンがライブの状態を表示します。ステータス アイコンをクリックすると、補完をグローバルに切り替えたり、現在のファイルの言語に対してのみ補完を無効にしたりできます (たとえば、Python や TypeScript は有効にしたまま、`markdown` や `plaintext` のオートコンプリートだけをオフにするなど)。JetBrains IDE では高度な設定は **Settings > Tools > GitHub Copilot** にあり、VS Code では `github.copilot.*` および `chat.*` 名前空間の下にあります。

### IDE サーフェス全体での Copilot のトリガー

開発者は、それぞれ異なる作業スコープに適した 5 つの異なるトリガー メカニズムを通じて IDE 内で Copilot を操作します。

- **インライン コード提案 (ゴースト テキスト)**: コードや自然言語のコメント (`// find all images without alternate text`) を入力すると、Copilot はカーソル位置にグレー表示の補完を表示します。`Tab` を押して提案全体を受け入れるか、エディタのショートカット経由で単語単位または行単位で受け入れ、`Esc` で却下し、利用可能な場合は代替案を切り替えます。
- **Next Edit Suggestions (NES)**: カーソル位置のテキストだけを予測するのではなく、Copilot はファイル内の次の編集が「どこ」に属するか、そしてその編集が「何」であるべきか (挿入、変更、削除) の両方を予測します。これにより、関数シグネチャを変更した後に呼び出し元を更新するなど、後続の編集へ次々とジャンプできます。
- **Copilot Chat (Ask モードと Inline Chat)**: 専用のチャット パネルを開いて開いているファイルやワークスペース アーキテクチャについて質問するか、選択したブロック上で直接 Inline Chat を開いてその場でコードをリファクタリングまたは説明します。チャット モード セレクターの **Ask モード**は、ファイルを自動的に変更することなく質問に回答しコードを提案します。
- **Plan モードと Agent モード**: モード セレクターを **Plan モード**に切り替えると、Copilot は読み取り専用ツールでコードベースを検査し、ファイルに触れる前に構造化された実装計画を作成します。**Agent モード**に切り替えると、Copilot はどのファイルを読み取り編集するかを自律的に判断し、複数ファイルの変更をストリーミングし、ターミナル コマンド (設定で別段の指定がない限りユーザーの承認待ち) を実行し、テストが通るまで反復します。ドロップダウンに **Agent** が表示されない場合は、組織またはエンタープライズ管理者がそのポリシーを無効にしているか、IDE バージョンの更新が必要です。
- **統合ターミナルと Copilot CLI**: IDE の統合ターミナル内で、開発者は `copilot` を直接起動し、エディタ、テスト、デバッガと並行してターミナル ネイティブのエージェント ワークフローを実行できます。

| IDE トリガー サーフェス | トリガー方法 | 最適な用途 | 変更を適用する主体 |
| --- | --- | --- | --- |
| インライン提案 | コードまたは自然言語コメントを入力し、`Tab` を押す | 単一行、ボイラープレート、反復パターン、迅速な TDD | 開発者が即座に受け入れまたは無視する |
| Next Edit Suggestions | 予測された編集箇所と差分を受け入れる | ファイル全体へのシグネチャ変更や型編集の伝播 | 開発者が順に進めて編集を受け入れる |
| Inline Chat | コードを選択してインライン チャットのショートカットを呼び出す | 1 つのブロックに対するピンポイントのリファクタ、docstring、修正 | 開発者がインライン差分をレビューする |
| Chat ビュー (Ask / Plan) | チャット サイドバーを開き、`Ask` または `Plan` を選択 | コードベースの Q&A、アーキテクチャの比較検討、編集前計画 | 開発者がスニペットをコピーまたは計画を承認する |
| Agent モード | チャット ドロップダウンで `Agent` を選択 | 編集とターミナル実行を伴う複数ステップのタスク | Copilot が編集し、開発者がコマンドをレビューして承認する |
| 統合 Copilot CLI | IDE ターミナルで `copilot` を実行 | スクリプト生成、シェルのトラブルシューティング、Git/PR タスク | Copilot CLI がディレクトリとツールの信頼を促す |

## 実際の仕組み

Visual Studio Code または JetBrains IDE で開発者をオンボーディングする際は、次の手順でセットアップとトリガー検証を行います。

まず、拡張機能をインストールしてサインインします。

```sh
# Install the GitHub Copilot Chat extension in VS Code from the command line
code --install-extension GitHub.copilot-chat
```

JetBrains IDE では、**Settings > Plugins** を開き、**GitHub Copilot** を検索してプラグインをインストールし、IDE を再起動して、右下の Copilot ステータス アイコンからブラウザの OAuth フローを完了します。

次に、VS Code の `settings.json` で言語ごとの有効化をカスタマイズし、コード ファイルではインライン提案を有効に保ちながら散文ファイルでは気が散らないようにします。

```json
{
  "github.copilot.enable": {
    "*": true,
    "markdown": false,
    "plaintext": false,
    "yaml": true
  },
  "github.copilot.nextEditSuggestions.enabled": true
}
```

最後に、小さなモジュールですべてのトリガー パスを検証します。

1. **インライン補完**: ソース ファイルを開き、空の関数の上に説明的なコメント (`// Parse ISO-8601 timestamps and return UTC epoch seconds`) を入力して少し待ち、ゴースト テキストが表示されたら `Tab` を押します。
2. **Inline Chat と Ask モード**: 関数をハイライト表示して Inline Chat を開き、明示的なエラー処理を依頼するか、**Ask** モードでチャット ビューを開き、`#file` を参照して呼び出し元がそれをどう呼び出すか質問します。
3. **Agent モード**: チャット モード ドロップダウンを **Agent** に切り替え、入力検証を追加してプロジェクトのテスト スイートを実行するよう Copilot に依頼し、提案された各ターミナル コマンドを実行前に確認し、ストリーミングされたファイル差分を保持する前に検査します。
4. **統合ターミナル CLI**: IDE ターミナルを開いて `copilot` を実行し、同じサブスクリプションの下でターミナル アクセスが機能することを確認します。

モード ドロップダウンに `Agent` が表示されない場合は、ローカル設定をトラブルシューティングする前に、IDE 拡張機能のバージョンと GitHub.com 上の組織の **Copilot Policies** ページの両方を確認してください。

:::predict 根拠: 1人はMarkdownだけ提案を無効にしたいと考え、別の人はサインイン後もAgentモードが表示されません。2つの問題を区別して調べる方法は何ですか？
回答: Markdown言語の補完を個別に無効にし、全体は無効にしません。AgentモードについてはIDEと拡張機能のバージョンを確認し、管理者に組織ポリシーの確認を依頼します。
:::

```oca-lab
{
  "id": "ghc-l-2.1-ide-onboarding",
  "type": "branch",
  "title": "2つのIDEオンボーディング報告に対応する",
  "prompt": "合成された開発者の報告を使い、範囲の狭い設定と適切なエスカレーション先を選びます。",
  "start": "language",
  "nodes": {
    "language": {
      "prompt": "開発者はTypeScriptではインライン提案を使い、Markdownでは無効にしたいと考えています。要望に一致する設定範囲はどれですか？",
      "choices": [
        {
          "label": "ステータス アイコンからCopilotを全体的に無効にする。",
          "verdict": "avoid",
          "outcome": "TypeScriptでも提案が停止します。",
          "explain": "全体の無効化は要望より広い範囲に及びます。"
        },
        {
          "label": "他の言語設定を有効にしたまま、Markdown言語のCopilot補完を無効にする。",
          "verdict": "best",
          "outcome": "Markdownでは提案が出ず、TypeScriptでは引き続き利用できます。",
          "explain": "言語ごとの制御が要望の範囲に一致します。",
          "next": "agent"
        },
        {
          "label": "拡張機能をアンインストールし、すべての言語用に再インストールする。",
          "verdict": "avoid",
          "outcome": "対象を絞った設定は構成されません。",
          "explain": "言語ごとの有効化設定を使います。"
        }
      ]
    },
    "agent": {
      "prompt": "2人目の開発者はサインイン済みですが、チャット モード選択にAgentがありません。ヘルプデスクは関係のない設定を変更する前に何を確認すべきですか？",
      "choices": [
        {
          "label": "認証失敗と決めつけ、開発者のアクセストークンを依頼する。",
          "verdict": "avoid",
          "outcome": "根拠なく機密認証情報を求めています。",
          "explain": "すでにサインイン済みなので、クライアント対応状況とポリシーを調べます。"
        },
        {
          "label": "IDEとCopilot拡張機能が最新か確認し、管理者に組織ポリシーを確認してもらう。",
          "verdict": "best",
          "outcome": "クライアントとポリシーの原因を直接確認できます。",
          "explain": "モードが表示されない理由には、クライアント バージョンまたは管理者ポリシーが考えられます。"
        },
        {
          "label": "Agentモードを表示するため、すべてのターミナル ツールを有効にする。",
          "verdict": "avoid",
          "outcome": "広範な権限変更をしても、モードが見えない理由は分かりません。",
          "explain": "ツール権限とモードの利用可否は別の制御です。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **古い IDE や Copilot 拡張機能を実行すること**: 古い拡張機能リリースでは Copilot エンドポイントとの互換性が失われ、Agent モードや Next Edit Suggestions などの新しいサーフェスが欠如しています。
- **言語別ではなくグローバルに Copilot を無効化すること**: Markdown やプレーンテキストのメモだけを静かにしたかったのに、グローバルな **Disable Completions** をクリックするとすべての場所で提案がオフになってしまいます。
- **些細な 1 行の編集に Agent モードを使うこと**: Agent モードは複数ステップのツール呼び出しをオーケストレーションするため、インライン補完よりも速く AI クレジットを消費します。小さな局所的編集にはインライン ゴースト テキストまたは Ask モードを使用してください。
- **Agent モードが表示されないことをローカルのバグと勘違いすること**: 拡張機能がインストールされサインインされていても、組織およびエンタープライズ ポリシーによって Agent モードや MCP ツールが非表示になることがあります。
- **エンタープライズ GHE.com の認証の違いを見落とすこと**: `*.ghe.com` 上の Enterprise Managed Users を使用する開発者は、個人の `github.com` へ認証するのではなく、サインイン前にエンタープライズ ホスト エンドポイントを構成する必要があります。
:::

:::exam-lens 試験のポイント
- サポートされている IDE (VS Code、Visual Studio、JetBrains IDE、Eclipse、Xcode、Neovim) を把握し、機能の可用性がエディタによって異なることを認識します。
- ステータス アイコンまたは IDE 設定を使用して、Copilot をグローバルに切り替える方法と特定の言語に対して切り替える方法を区別します。
- 各 IDE トリガー サーフェス (インライン提案、Next Edit Suggestions、Ask モード、Plan モード、Agent モード、統合 CLI) を適切なタスク スコープに対応付けます。
- IDE チャット ドロップダウンに `Agent` モードが表示されない理由 (管理者ポリシーの制限または古いクライアント) を特定できるようにします。
:::

## まとめ

- GitHub Copilot は VS Code、Visual Studio、JetBrains IDE、Eclipse、Xcode、および Neovim で動作し、個人アカウントまたはエンタープライズ アカウントで認証されます。
- ステータス バーのコントロールとエディタ設定により、補完をグローバルまたは言語ごとに切り替えることができます。
- 開発者はタスクの複雑さに応じて、インライン提案、Next Edit Suggestions、Ask モード、Plan モード、Agent モード、および統合ターミナル CLI を使い分けます。
- 機能の可用性は、IDE マトリックスと組織またはエンタープライズのポリシーの両方に依存します。
