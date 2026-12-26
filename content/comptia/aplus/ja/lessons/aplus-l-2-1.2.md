---
id: aplus-l-2-1.2
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-1.2]
lang: ja
title: "技術者が日常的に使うWindowsコマンドラインツール"
summary: "Command PromptとPowerShellを使い、適切なスイッチと安全確認のもとでファイルシステムの移動、ファイル管理、ディスクチェック、システムファイルの修復、グループポリシーの管理、ネットワーク確認、シャットダウンを行う方法を学びます。"
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/windows-commands
    title: "Windows commands (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["commands"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/robocopy
    title: "robocopy (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["robocopy"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/sfc
    title: "sfc (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["sfc"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/gpupdate
    title: "gpupdate (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["gpupdate"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief シナリオ
リモートユーザーのPCで更新失敗後に奇妙なエラーが発生しています。一部の設定画面が開かず、新しいネットワークドライブ割り当てポリシーも反映されておらず、さらにプロジェクトファイルの入ったフォルダをすべてのサブフォルダとタイムスタンプを保持したままUSBドライブへコピーしたいという依頼があります。設定アプリがクラッシュし続けるため、リモートサポートセッションではCommand Promptしか使えない状態です。このようなチケットを最も速く確実に解決する手段がコマンドラインです。
:::

## 押さえておくべきこと

### 適切な権限でコマンドを実行する

多くの管理コマンドには管理者権限のプロンプトが必要です。**Terminal**、**Command Prompt**、または**PowerShell**を右クリックし、**Run as administrator（管理者として実行）**を選択します。タイトルバーに「Administrator（管理者）」と表示されます。昇格は必要なときだけ使い、作業後はウィンドウを閉じてください。

コマンドのヘルプは`command /?`（Command Prompt）または`Get-Help command`（PowerShell）で確認できます。

### ナビゲーションとファイル操作

| コマンド | 機能 | 例 |
|---|---|---|
| `cd` | ディレクトリを変更する | `cd C:\Users\ana\Documents` |
| `dir` | ファイルとフォルダを一覧表示する | `dir /a`（隠しファイルを含む） |
| `md` / `mkdir` | ディレクトリを作成する | `md C:\Temp\Logs` |
| `rmdir` / `rd` | ディレクトリを削除する | `rd /s C:\Temp\Old`（中身ごと削除） |
| `copy` | ファイルをコピーする | `copy report.docx D:\` |
| `xcopy` | ファイルとフォルダをコピーする | `xcopy C:\Proj D:\Proj /e /h` |
| `robocopy` | リトライ、ミラーリング、ログ機能を備えた堅牢なコピー | 下記参照 |
| `del` | ファイルを削除する | `del *.tmp` |

ドライブの切り替えはドライブ文字（`D:`）を使い、1つ上の階層には`..`で移動します。スペースを含むパスは引用符で囲みます。

大容量や重要なデータのコピーには**robocopy**が推奨されます。主なスイッチは`/e`（空のフォルダを含むすべてのサブフォルダ）、`/copy:DAT`（データ、属性、タイムスタンプ）、`/r:2 /w:5`（2回リトライ、待機時間5秒）、`/log:`（ログ出力）、`/mir`（ミラーリング。コピー元にないファイルをコピー先から**削除**するため注意が必要）です。

### ディスク関連コマンド

- `chkdsk C: /f`はファイルシステムエラーを検査・修復します。`/r`を付けると不良セクタの検出も行います。
- `format E: /fs:NTFS /q`はボリュームをフォーマットします（データはすべて消去されます）。
- `diskpart`はディスク、パーティション、ボリュームを対話的に管理します（強力かつ破壊的な操作が可能なため、必ず`list disk`で対象ディスクを確認してください）。

### システム修復

- `sfc /scannow`は保護されたシステムファイルを検証し、破損したファイルをキャッシュ済みのコピーで置き換えます。
- `DISM /Online /Cleanup-Image /RestoreHealth`は`sfc`が参照するWindowsコンポーネントストアを修復します。`sfc`で修復できない場合は先に`DISM`を実行し、その後もう一度`sfc`を実行してください。

### グループポリシー

- `gpupdate /force`は次の定期更新を待たずにすべてのポリシーを即時再適用します。
- `gpresult /r`はコンピューターとユーザーに適用されたポリシーを表示します。`gpresult /h report.html`は詳細なHTMLレポートを生成します。

### ネットワークコマンド

`ipconfig`、`ping`、`tracert`、`pathping`、`nslookup`、`netstat`、`hostname`、およびドライブを割り当てる`net use`（例：`net use Z: \\fs01\projects`）を使用します。`net user`はローカルアカウントを管理します。

### 情報取得とセッションコマンド

- `winver`はWindowsのバージョンを表示します。
- `whoami`は現在のユーザーを表示し、`whoami /groups`は所属グループを表示します。
- `hostname`はコンピューター名を表示します。
- `shutdown /r /t 0`は即座に再起動し、`shutdown /s /t 60`は60秒後にシャットダウンし、`shutdown /a`は保留中のシャットダウンを中止します。

### PowerShellの同等コマンド

PowerShellでは従来のコマンドも実行でき、さらに`Get-ChildItem`（`dir`に相当）、`Copy-Item`、`Get-Service`、`Restart-Service`、`Get-Process`、`Test-NetConnection`などのコマンドレットを利用できます。出力はオブジェクトとして扱われるため、フィルタリングや並べ替えが可能です。

### Command Prompt、PowerShell、Terminal

**Windows Terminal**はWindows 11の既定コンソールホストであり、Command Prompt、PowerShell、WSLディストリビューションをタブで開けます。Command Prompt（`cmd.exe`）は従来のコマンドとバッチファイルを実行します。**PowerShell**は同じ外部コマンドに加えてVerb-Noun形式のコマンドレットを実行でき、パイプラインがテキストではなくオブジェクトを渡すため、`Where-Object`による抽出や`Select-Object`によるプロパティ選択が可能です。なお、PowerShellではエイリアスの関係で従来のコマンドの挙動が異なる場合があります。たとえば`dir`は`Get-ChildItem`に、`del`は`Remove-Item`に割り当てられているため、`/s`などの従来スイッチは機能しません。手順書にコマンドが記載されている場合は、どちらのシェル向けに書かれたものか確認してください。繰り返し使う修正手順はチケットごとに手入力せず、スクリプトとして保存し、1台のPCでテストしたうえでコメント付きでチームのスクリプトライブラリに保管すると安全です。

## 実際の仕組み

管理者権限のコマンドプロンプトからリモートユーザーのPCを修復する流れは以下のとおりです。

```text
C:\> whoami
contoso\it.support
C:\> DISM /Online /Cleanup-Image /RestoreHealth
The restore operation completed successfully.
C:\> sfc /scannow
Windows Resource Protection found corrupt files and successfully repaired them.
C:\> gpupdate /force
Computer Policy update has completed successfully.
User Policy update has completed successfully.
C:\> gpresult /r
    Applied Group Policy Objects
        Drive Mappings - Projects
C:\> robocopy "C:\Users\ana\Projects\Harbor" "E:\Harbor" /e /copy:DAT /r:2 /w:5 /log:C:\Temp\harbor-copy.log
    Total    Copied   Skipped  Mismatch    FAILED    Extras
 Dirs :  42       42         0         0         0         0
Files : 618      618         0         0         0         0
C:\> shutdown /r /t 60 /c "Restart to finish repairs"
```

再起動後、設定アプリが正常に開くようになり、割り当てドライブも表示されました。すべてのファイルがコピーされた証拠として、`robocopy`のログをチケットに添付します。

### コマンドラインでの安全習慣

コマンドは入力したとおりに即座に実行され、ごみ箱は経由しません。破壊的な操作（`del`、`rd /s`、`format`、`diskpart clean`、`robocopy /mir`）を実行する前には、必ず`cd`で現在のパスを確認し、`dir`で影響範囲を一覧表示し、ドライブ文字を再確認してください（Windows通常起動時と回復環境ではドライブ文字が変わることがあります）。コピー作業はまず小さなフォルダでテストし、ログを残します。PowerShellでは多くのコマンドレットで`-WhatIf`を指定でき、実際に変更を加えずに実行結果のプレビューを確認できるため、一括変更前の習慣として有効です。

### 作業例：リモートワークステーションを安全に修復する

このチケットには、設定アプリの障害、ドライブ割り当てポリシーの未反映、プロジェクトフォルダーのコピーという別々の依頼が含まれます。1つのコマンドが成功しただけでチケット全体を完了にせず、結果を分けて確認します。まず`whoami`でリモートコンピューターとサポートアカウントを確認します。出力は使用中のアカウントを示しますが、そのセッションが昇格済みであることの証明ではありません。修復に管理者権限が必要なら、承認済みの昇格セッションを使用し、修復コマンドを実行する前にタイトルバーまたはセッションの状態を確認します。変更前にチケット番号と対象端末を記録してください。

既存の例ではDISMをSFCより先に実行します。Windowsコンポーネントの修復が作業の一部であれば、この順序が役立ちます。表示されたDISMの結果は復元が完了したことを示し、続くSFCの結果は保護されたファイルが修復されたことを示しています。「コマンドを実行した」とだけ書かず、正確な結果を記録します。どちらかがエラーを返した場合は、そのエラーを記録して承認済みの修復手順を確認します。コマンドが起動したことだけで成功と判断してはいけません。続いて`gpupdate /force`を実行し、Computer PolicyとUser Policyの両方の結果を確認します。次に`gpresult /r`で、適用済みオブジェクトにプロジェクトドライブ割り当てポリシーが含まれることを確認します。表示されない場合は、ユーザーとコンピューターの適用範囲、ポリシーの結果を管理者向けに記録します。手動でドライブを割り当ててポリシー問題を隠してはいけません。

コピーの前に、チケットの内容をユーザーと照合してコピー元とコピー先を確認します。例には引用符付きのコピー元パスが使われています。`/e`はサブフォルダーを含め、`/copy:DAT`はデータ、属性、タイムスタンプを保持し、`/r:2 /w:5`は再試行と待機時間を制限し、`/log:`は記録を書き出します。このコマンドには`/mir`がなく、コピー先にある余分なファイルの削除は要求していません。概要にある合計、コピー済み、スキップ、相違、失敗、余分なファイル数を確認します。この例では618ファイルをコピーし、失敗0件、相違0件です。ログを添付し、再起動前にコピー先フォルダーをユーザーと確認します。

最後のコマンドは理由を添えて60秒後の再起動を予約します。ユーザーが作業を保存できるようにし、再起動の承認を確認します。再起動後、設定アプリ、適用されたドライブ割り当て、コピーされたフォルダーを確認します。各要件に個別の結果が得られてからチケットを閉じます。コピーが不完全ならログとコピー元・コピー先パスを保存し、出力された数値を調査します。近道として`/mir`を付けて再実行してはいけません。

:::predict DISMとSFCは修復成功を示していますが、`gpresult /r`にプロジェクトドライブ割り当てポリシーがありません。未確認の要件は何ですか。技術者は次に何を集めるべきですか？
ポリシーによるドライブ割り当てが未確認です。`gpupdate /force`の結果と`gpresult /r`の出力を保存し、管理者にユーザー・コンピューターの適用範囲とポリシー反映を確認してもらいます。承認なしに期待されたポリシーを手動割り当てに置き換えてはいけません。
:::

```oca-lab
{
  "id": "aplus-l-2-1-2-command-evidence",
  "type": "branch",
  "title": "証拠に基づいて次のコマンドを選ぶ",
  "prompt": "チケットの結果から安全な次の手順を選択してください。",
  "trademark": "WindowsとPowerShellはMicrosoft Corporationの商標です。OpenCert AcademyはMicrosoftから独立しています。",
  "start": "policy",
  "nodes": {
    "policy": {
      "prompt": "DISMとSFCは修復成功を示します。`gpupdate /force`は完了しましたが、`gpresult /r`にドライブ割り当てポリシーが表示されません。次はどうしますか？",
      "choices": [
        {"label": "両方の出力を保存し、管理者にポリシーの適用範囲と反映を確認してもらう。", "verdict": "best", "outcome": "未解決のポリシー結果を診断用の証拠として保持できます。", "explain": "修復コマンドの成功はポリシー適用の確認にはなりません。次に必要なのは、正しいユーザーとコンピューターに対する更新結果および適用済みポリシーのレポートです。"},
        {"label": "手動でドライブを割り当てて、ポリシーチケットを閉じる。", "verdict": "avoid", "outcome": "回避策により未確認のポリシー要件が隠れます。", "explain": "チケットが求めているのはポリシーによる割り当てです。オーナーが承認しない限り、手動割り当てで置き換えてはいけません。"},
        {"label": "ポリシーを更新するために`robocopy /mir`を実行する。", "verdict": "avoid", "outcome": "このコマンドはポリシー問題を解決せず、コピー先の余分なファイルを削除する可能性があります。", "explain": "Robocopyはファイルをコピーするもので、グループポリシーを扱いません。レッスンで説明したとおり、`/mir`はコピー元にないファイルをコピー先から削除します。"}
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **管理者権限なしで修復コマンドを実行すること。** 「access denied」または「must be an administrator」で失敗します。
- **`robocopy /mir`のコピー元とコピー先を逆にして実行すること。** コピー先の余分なファイルが削除されるため、指定を逆にするとデータを失います。
- **`diskpart`で誤ったディスクをフォーマットまたは`clean`すること。** 必ず`list disk`と`detail disk`で確認してください。
- **`sfc`だけを実行すること。** コンポーネントストア自体が破損している場合は、先に`DISM`を実行する必要があります。
- **スペースを含むパスを引用符で囲み忘れること。**
:::

:::exam-lens 試験のポイント
- タスクに応じた適切なコマンドの選択（移動・ファイル操作、コピー、ディスク検査、システム修復、ポリシー適用、ネットワーク確認、シャットダウン）。
- 主要スイッチの理解：`chkdsk /f /r`、`sfc /scannow`、`gpupdate /force`、`gpresult /r`、`shutdown /r /s /t /a`、`robocopy /e /mir`、`xcopy /e`。
- どのコマンドに管理者権限プロンプトが必要かの判断。
- ヘルプ（`/?`）を使った構文の確認。
:::

## まとめ

- 管理者権限は必要なときだけ使い、タイトルバーで昇格状態を確認してください。
- 大規模コピーには堅牢な`robocopy`を使い、`/mir`がコピー先の余分なファイルを削除する点に注意してください。
- `DISM`はコンポーネントストアを修復し、`sfc`はシステムファイルを修復します。
- `gpupdate`はポリシーを適用し、`gpresult`は適用結果を表示します。
- 破壊的なコマンドの前には必ずパスと対象ディスクを再確認してください。
