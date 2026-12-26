---
id: cysa-l-1.1b
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-1.1
lang: ja
title: 'アナリストが知っておくべきOSの概念: Windows、Linux、プロセス、永続化'
summary: トリアージで確認するOS内部の要素を学びます。プロセス、サービス、レジストリ、ログ、スケジュール済みジョブ、ファイル権限、マルウェアの隠れ場所を扱います。
origin: ai-draft
sources:
- url: https://attack.mitre.org/techniques/T1059/001/
  title: 'Command and Scripting Interpreter: PowerShell, T1059.001 (MITRE ATT&CK)'
  checked: 2026-11-23
  expect:
  - powershell
- url: https://attack.mitre.org/tactics/TA0003/
  title: Persistence, tactic TA0003 (MITRE ATT&CK)
  checked: 2026-11-23
  expect:
  - persistence
- url: https://csrc.nist.gov/pubs/sp/800/92/r1/ipd
  title: SP 800-92 Rev. 1 (initial public draft), Cybersecurity Log Management Planning Guide (NIST)
  checked: 2026-11-23
  expect:
  - log management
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
EDRアラートに、販売担当者のワークステーションで`winword.exe`がエンコードされたコマンドを付けて`powershell.exe`を起動したとあります。ユーザーはすでに退勤しています。ホストへのリモート読み取りアクセスはあります。マクロを使ったドロッパーか管理スクリプトかを判断する前に、攻撃者の視点でOSを読み取る必要があります。どのプロセスが何を起動し、再起動後も残るために何を残し、どのログに記録されたかを調べます。アラートの文面しか知らないアナリストはここで行き詰まります。OSを理解するアナリストは調査を進められます。
:::

## 知っておくべきこと

### プロセスと親子関係

実行中のプログラムはすべてプロセスです。プロセスID（PID）、親プロセスID（PPID）、ユーザーコンテキスト、ディスク上のパスを持ちます。正規のソフトウェアは予測しやすい起動系列をたどります。`explorer.exe`はユーザーアプリケーションを起動し、`services.exe`はサービスを起動します。通常業務で`winword.exe`が`cmd.exe`や`powershell.exe`を起動することはまれですが、悪意のある文書ではよく見られます。

どのプロセスにも、次の点を確認します。

- 親プロセスは何ですか。その親が子にとって通常のものですか。
- 実行ファイルのパスは適切ですか。`C:\Windows\System32\svchost.exe`は想定内です。`C:\Users\Public\svchost.exe`は正規ファイルに見せかけています。
- バイナリには署名がありますか。署名者は誰ですか。
- どのコマンドラインが使われましたか。`-enc`や`-EncodedCommand`の後にある長いBase64文字列は、実際のコマンドを隠します。
- どのネットワーク接続や子プロセスを作成しましたか。

Linuxでは同じ情報が`/proc/<pid>/`にあります。`exe`（バイナリへのリンク）、`cmdline`、`cwd`、`environ`、開いているファイルやソケットの`fd/`です。`exe`が`(deleted)`と示すプロセスは、起動後に削除されたファイルから実行されています。これは典型的なファイルレス手法です。

### 知っておくべきWindowsの内部要素

- **レジストリ。** 階層構造の設定データベースです。`HKCU\Software\Microsoft\Windows\CurrentVersion\Run`や`HKLM\...\Run`などのRunキーは、ログオン時にプログラムを開始します。サービスは`HKLM\SYSTEM\CurrentControlSet\Services`にあります。
- **サービス。** Service Control Managerが管理するバックグラウンドプロセスです。ユーザーが書き込み可能なパスから新しいサービスがインストールされた場合は疑わしい動きです（監査が有効ならSystemログのイベント7045）。
- **スケジュール済みタスク。** `schtasks`またはTask Schedulerライブラリを使う永続化と実行の仕組みです（監査が有効ならタスク作成時にイベント4698）。
- **WMIイベントサブスクリプション。** イベントを契機にコードを実行するファイルレスの永続化手段です。
- **Windows Event Log。** `Security`（4624ログオン、4625ログオン失敗、4688プロセス作成、4720アカウント作成、4732ローカルグループへのメンバー追加）、`System`（サービスのインストール）、`Microsoft-Windows-PowerShell/Operational`（スクリプトブロックログ、イベント4104）があり、Sysmonを導入している場合は`Microsoft-Windows-Sysmon/Operational`もあります。
- **アクセストークンと特権。** プロセスはユーザーのトークンで動作します。`whoami /priv`などのツールで、攻撃者が他のプロセスのメモリを読む際に使う`SeDebugPrivilege`などの特権を確認できます。

### 知っておくべきLinuxの内部要素

- **アカウントと認証。** `/etc/passwd`、ハッシュを含むroot専用の`/etc/shadow`、`/etc/sudoers`、`/etc/sudoers.d/`があります。認証イベントはDebian系の`/var/log/auth.log`、Red Hat系の`/var/log/secure`、またはjournal（`journalctl -u ssh`）に記録されます。
- **永続化の場所。** `cron`（`/etc/crontab`、`/etc/cron.*`、`crontab -l`）、systemdユニットファイル（`/etc/systemd/system/`）、`~/.ssh/authorized_keys`、シェルのプロファイルファイル（`~/.bashrc`、`/etc/profile.d/`）、`LD_PRELOAD`の設定があります。
- **権限。** 所有者、グループ、その他のユーザーに対する`rwx`ビットで表します。SUIDバイナリは所有者の権限で実行されます。見慣れないSUIDファイルは権限昇格の手掛かりです。`find / -perm -4000 -type f 2>/dev/null`で検索できます。
- **ログ。** `/var/log/syslog`または`messages`、auditd稼働時の`/var/log/audit/audit.log`、`/var/log/nginx`や`/var/log/apache2`のWebサーバーログがあります。

### 代表的な永続化手段

| 手段 | Windows | Linux |
| --- | --- | --- |
| ログオン時に開始 | RunキーとRunOnceキー、スタートアップフォルダー | `~/.bashrc`、デスクトップ自動起動ファイル |
| 起動時に開始 | サービス、ドライバー | systemdユニット、initスクリプト |
| 時刻指定で実行 | スケジュール済みタスク | cron、systemdタイマー |
| リモートアクセス | 新しいローカル管理者、RDPの有効化 | `authorized_keys`への新しいSSHキー |
| 隠蔽 | WMIサブスクリプション、DLL検索順序の悪用 | `LD_PRELOAD`、バイナリ改変 |

MITRE ATT&CKではこれらをPersistence戦術（TA0003）に分類しています。レポートに技法名を記載する際に役立つ索引です。

## 実務での動作

アラートに戻ります。プロセスから調査を広げます。

**1. 起動系列を記録する。** EDRには`winword.exe`（PID 4120）が、次のコマンドラインで`powershell.exe`（PID 7788）を起動したとあります。

```text
powershell.exe -NoP -W Hidden -Enc SQBFAFgAIAAoAE4AZQB3AC0ATwBiAGoAZQBjAHQAIABOAGUAdAAuAFcAZQBiAEMAbABpAGUAbgB0ACkA...
```

**2. コマンドをデコードする。** PowerShellのBase64はUTF-16LEです。解析用ホストで実行します。感染端末では実行しません。

```text
$ echo 'SQBFAFgAIAAoAE4AZQB3AC0ATwBiAGoAZQBjAHQA' | base64 -d | iconv -f UTF-16LE -t UTF-8
IEX (New-Object
```

完全にデコードすると、`IEX (New-Object Net.WebClient).DownloadString('http://...')`と分かります。ダウンロードして実行する動作です。これは強い悪意の兆候です。ATT&CKの技法はT1059.001、PowerShellです。

**3. スクリプトブロックログを確認する。** 有効なら、PowerShell Operationalログのイベント4104に、コマンドラインがエンコードされていても難読化解除後のスクリプトが記録されます。

```text
Get-WinEvent -FilterHashtable @{LogName='Microsoft-Windows-PowerShell/Operational'; Id=4104} -MaxEvents 20 |
  Select-Object TimeCreated, @{n='Script';e={$_.Message.Substring(0,[Math]::Min(300,$_.Message.Length))}}
```

**4. 永続化を探す。** アラート時刻付近に作成された項目が、よくある場所にないか調べます。

```text
reg query HKCU\Software\Microsoft\Windows\CurrentVersion\Run
schtasks /query /fo LIST /v | findstr /i "TaskName Task To Run Author"
Get-WinEvent -FilterHashtable @{LogName='System'; Id=7045} -MaxEvents 10
```

**5. 影響範囲を確認する。** 過去30日間に、同じダウンロードURL、ファイルハッシュ、または`winword.exe`からシェルを起動したホストが他にないかSIEMを検索します。

**Linuxでの例。** Webサーバーアカウントから見慣れない`curl | sh`が実行されたというアラートを受け取ったとします。次を確認します。

```text
$ ps -eo pid,ppid,user,etime,cmd --sort=start_time | tail -n 15
$ ls -l /proc/2291/exe /proc/2291/cwd
lrwxrwxrwx 1 www-data www-data 0 Nov 23 02:14 /proc/2291/exe -> /tmp/.x/kworker (deleted)
$ crontab -u www-data -l
*/5 * * * * /tmp/.x/kworker >/dev/null 2>&1
```

カーネルスレッドのような名前のバイナリが`/tmp`から実行され、起動後に削除され、cronで再起動されています。4行の記録から永続化と防御回避が分かります。

## トリアージでWindowsとLinuxを比較する

| 確認事項 | Windows | Linux |
| --- | --- | --- |
| 誰がログインしたか | Security 4624、4625 | `auth.log`、`secure`、`last`、`lastb` |
| 何が起動したか | Security 4688、Sysmon 1 | auditdの`execve`、`ps`、`/proc` |
| 起動時に何が開始するか | サービス、Runキー、タスク | systemd、cron、rcスクリプト |
| 誰が管理者権限を持つか | ローカルAdministratorsグループ | `sudo`グループ、`sudoers`、UID 0 |
| 何が待ち受けているか | `netstat -ano`、`Get-NetTCPConnection` | `ss -tulpn` |

:::predict 証拠: Office 文書がPowerShellを起動し、復号したコマンドがリモート内容を取得し、Linuxでは紛らわしい名前のプロセスが一時的なディレクトリから実行されています。後処理前に分析担当者は何を確定すべきですか？
プロセスツリー、コマンドライン、パス、ハッシュ、関連ログ、現在の接続を保全し、他ホストで同じ指標を検索します。これらの事実は不審な実行と永続化を裏付けます。テレメトリ欠落を記録しツール名だけを証拠としません。
:::
```oca-lab
{
  "id": "cysa-11b-process-triage",
  "type": "branch",
  "title": "予期しないプロセスをトリアージする",
  "start": "parent",
  "nodes": {
    "parent": {
      "prompt": "EDRはユーザーノートPCでwinword.exeがPowerShellを起動したと記録しました。最善の最初のトリアージ手順は何ですか？",
      "choices": [
        {
          "label": "プロセス記録を保全し、コマンドライン、親、パス、署名、時刻を収集する。",
          "verdict": "best",
          "outcome": "分析担当者は実行を評価する証拠を得て、対象範囲を定めたホスト確認へ進める。",
          "explain": "文書からシェル起動は不審ですが、判断には文脈と保全詳細が要ります。",
          "next": "scope"
        },
        {
          "label": "文書を削除してノートPCを直ちに再起動する。",
          "verdict": "avoid",
          "outcome": "イベント理解前に揮発性文脈が失われる可能性がある。",
          "explain": "後処理前に関連証拠を保全しインシデントプロセスに従う。"
        }
      ]
    },
    "scope": {
      "prompt": "コマンドラインとファイルハッシュは保全済みです。このノートPCに限定されるか判断するため次に何を確認しますか？",
      "choices": [
        {
          "label": "アラートが1件なので影響ホストも1台と仮定しケースを終了する。",
          "verdict": "avoid",
          "outcome": "関連活動を見落とす可能性がある。",
          "explain": "対象範囲は他ホストの利用可能記録も確認して決めます。"
        },
        {
          "label": "許可済みSIEM/EDR 記録全体から同じハッシュ、親-子傾向、宛先を検索する。",
          "verdict": "best",
          "outcome": "関連ホストと網羅率制限を特定できる。",
          "explain": "全端末検索で保全イベントの指標を使い対象範囲をテストする。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **名前だけで判断する。** マルウェアは正規の名前をコピーします。パス、署名、親プロセス、ハッシュを確認してください。
- **証拠を変えるツールを疑わしいホストで実行する。** 読み取り専用の収集を優先します。再起動や駆除の前に、プロセスや接続などの揮発性データを取得します。
- **最初に見つけた永続化項目で調査を終える。** 攻撃者は複数の仕組みを設置します。1つだけ削除すると、次の再起動後にホストが再び侵害されることがあります。
- **ログの有効化が任意であることを忘れる。** 4688のコマンドライン記録やスクリプトブロックログが無効なら、レポートに記載し、有効化を推奨します。
- **管理ツールを攻撃の証拠と決めつける。** PowerShell、`psexec`、`wmic`は管理者も使用します。状況と実行順序で判断します。
:::

:::exam-lens 試験のポイント
- 異常な親子プロセス関係と、想定外の実行ファイルパスを特定します。
- WindowsとLinuxの永続化場所、および作成を示すログを挙げます。
- OSごとのトリアージの問いに答えるログまたはコマンドを選びます。
- 調査にコマンドラインログとスクリプトログが重要な理由を説明します。
- ファイル権限、SUID、アカウントファイルが権限昇格の手掛かりになることを理解します。
:::

## まとめ

- トリアージはプロセスツリーから始めます。親、子、パス、署名、コマンドラインを確認します。
- WindowsではレジストリのRunキー、サービス、スケジュール済みタスク、WMIに、Linuxではcron、systemd、SSHキー、シェルプロファイルに永続化します。
- エンコードされたPowerShellとダウンロードクレードルは、よくある実行パターンです（T1059.001）。
- 存在するログを読み、有効化されていなかったログも記録します。
- 複数の永続化手段を探し、同じ指標を全ホストで調べます。
