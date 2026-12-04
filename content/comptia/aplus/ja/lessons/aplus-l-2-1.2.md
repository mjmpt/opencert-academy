---
id: aplus-l-2-1.2
exam: aplus
lang: ja
title: "技術者が日常的に使うWindowsコマンドラインツール"
summary: "Command PromptとPowerShellを使い、適切なスイッチと安全確認のもとでファイルシステムの移動、ファイル管理、ディスクチェック、システムファイルの修復、グループポリシーの管理、ネットワーク確認、シャットダウンを行う方法を学びます。"
---

## シナリオ

リモートユーザーのPCで更新失敗後に奇妙なエラーが発生しています。一部の設定画面が開かず、新しいネットワークドライブ割り当てポリシーも反映されておらず、さらにプロジェクトファイルの入ったフォルダをすべてのサブフォルダとタイムスタンプを保持したままUSBドライブへコピーしたいという依頼があります。設定アプリがクラッシュし続けるため、リモートサポートセッションではCommand Promptしか使えない状態です。このようなチケットを最も速く確実に解決する手段がコマンドラインです。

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

## よくある落とし穴

- **管理者権限なしで修復コマンドを実行すること。** 「access denied」または「must be an administrator」で失敗します。
- **`robocopy /mir`のコピー元とコピー先を逆にして実行すること。** コピー先の余分なファイルが削除されるため、指定を逆にするとデータを失います。
- **`diskpart`で誤ったディスクをフォーマットまたは`clean`すること。** 必ず`list disk`と`detail disk`で確認してください。
- **`sfc`だけを実行すること。** コンポーネントストア自体が破損している場合は、先に`DISM`を実行する必要があります。
- **スペースを含むパスを引用符で囲み忘れること。**

## 試験のポイント

- タスクに応じた適切なコマンドの選択（移動・ファイル操作、コピー、ディスク検査、システム修復、ポリシー適用、ネットワーク確認、シャットダウン）。
- 主要スイッチの理解：`chkdsk /f /r`、`sfc /scannow`、`gpupdate /force`、`gpresult /r`、`shutdown /r /s /t /a`、`robocopy /e /mir`、`xcopy /e`。
- どのコマンドに管理者権限プロンプトが必要かの判断。
- ヘルプ（`/?`）を使った構文の確認。

## まとめ

- 管理者権限は必要なときだけ使い、タイトルバーで昇格状態を確認してください。
- 大規模コピーには堅牢な`robocopy`を使い、`/mir`がコピー先の余分なファイルを削除する点に注意してください。
- `DISM`はコンポーネントストアを修復し、`sfc`はシステムファイルを修復します。
- `gpupdate`はポリシーを適用し、`gpresult`は適用結果を表示します。
- 破壊的なコマンドの前には必ずパスと対象ディスクを再確認してください。
