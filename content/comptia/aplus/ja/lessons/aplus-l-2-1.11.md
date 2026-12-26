---
id: aplus-l-2-1.11
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-1.11]
lang: ja
title: "Linuxクライアントの基本：シェルコマンド、パーミッション、パッケージ管理、サービス管理"
summary: "コマンドラインからLinuxデスクトップやサーバーを操作する方法（ディレクトリ移動とファイル操作、パーミッションと所有権、sudo、パッケージマネージャー、プロセス、サービス、ネットワークコマンド、ディスクおよびファイルシステムツール）を学びます。"
origin: ai-draft
sources:
  - url: https://www.man7.org/linux/man-pages/man1/chmod.1.html
    title: "chmod(1) Linux manual page"
    checked: 2026-11-24
    expect: ["chmod"]
  - url: https://www.man7.org/linux/man-pages/man8/sudo.8.html
    title: "sudo(8) Linux manual page"
    checked: 2026-11-24
    expect: ["sudo"]
  - url: https://documentation.ubuntu.com/server/how-to/software/package-management/
    title: "Package management (Ubuntu Server documentation)"
    checked: 2026-11-24
    expect: ["apt"]
  - url: https://www.man7.org/linux/man-pages/man1/grep.1.html
    title: "grep(1) Linux manual page"
    checked: 2026-11-24
    expect: ["grep"]
  - url: https://man7.org/linux/man-pages/man1/journalctl.1.html
    title: "journalctl(1) Linux manual page"
    checked: 2026-12-26
    expect: ["--disk-usage", "--vacuum-size"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief シナリオ
Web制作会社のエンジニア用ノートPCはUbuntuで稼働しています。担当エンジニアが休暇中のため、ヘルプデスクが同僚のために3つの問題を解決しなければなりません。共有スクリプトが実行できない（「Permission denied」エラー）、ディスクの空き容量がほぼない、設定変更後にローカルのWebサーバーサービスを再起動する必要がある、という状況です。ヘルプデスク担当者はLinuxを使ったことがありませんが、少数の基本コマンドを押さえればすべて対処できます。
:::

## 押さえておくべきこと

### シェル

Linuxのツールは通常、**bash**やzshなどのシェルが動作する**ターミナル（端末）**上で実行します。コマンドの基本構文は`command -options arguments`です。ヘルプを確認するには`man command`（マニュアルページ）または`command --help`を使用します。

### ディレクトリ移動とファイル操作

| コマンド | 用途 |
|---|---|
| `pwd` | 現在の作業ディレクトリを表示する |
| `ls -l` | ファイル一覧を詳細付きで表示する（`-a`で隠しファイルも含める） |
| `cd /var/log` | ディレクトリを移動する（`cd ~`でホームディレクトリへ移動） |
| `cp`, `mv`, `rm` | コピー、移動または名前変更、削除（ディレクトリには`rm -r`。ごみ箱はない） |
| `mkdir` | ディレクトリを作成する |
| `cat`, `less` | ファイルの内容を表示する、ページ単位で閲覧する |
| `nano`, `vi` | テキストファイルを編集する |
| `find /home -name "*.log"` | 名前でファイルを検索する |
| `grep "error" app.log` | ファイル内のテキストを検索する |

### パーミッションと所有権

各ファイルには**所有者（owner）**、**グループ（group）**、および**ユーザー（user）**、**グループ（group）**、**その他（others）**に対するパーミッション（読み取り`r=4`、書き込み`w=2`、実行`x=1`）が設定されています。`ls -l`で確認できます。

```text
-rwxr-x--- 1 dev webteam 2048 Nov 20 deploy.sh
```

- `chmod`でパーミッションを変更します：`chmod 750 deploy.sh`または`chmod u+x deploy.sh`。
- `chown`で所有者とグループを変更します：`sudo chown dev:webteam deploy.sh`。

スクリプトを直接実行するには**実行（execute）**ビットが必要です。

### 管理者権限

Linuxではシステム全体の制御に**root**アカウントを使用します。日常作業では、一般ユーザーが`sudo`を使って個別のコマンドだけをroot権限で実行します。`sudo`は実行者自身のパスワードを求め、実行履歴をログに記録します。`su`は別のユーザー（多くの場合root）へ完全に切り替えるコマンドですが、常時rootで作業することは避けるべきです。sudoの使用が許可されたユーザーはsudoers設定で管理されており、通常は`sudo`や`wheel`などのグループを通じて権限が付与されます。

### パッケージ管理

ソフトウェアはパッケージマネージャーを使用してリポジトリからインストールします。

- DebianおよびUbuntu：`apt`（`sudo apt update`、`sudo apt install package`、`sudo apt upgrade`、`sudo apt remove package`）。
- Red Hat、Fedoraおよび類似ディストリビューション：`dnf`（または古い環境では`yum`）。
- SnapやFlatpakなどのユニバーサルパッケージ形式もあります。

### プロセスとサービス

- `ps aux`でプロセス一覧を表示し、`top`または`htop`でリソース使用状況をリアルタイム表示します。
- `kill PID`でプロセスを終了します（`kill -9`で強制終了）。
- **systemd**がサービスを管理します：`systemctl status nginx`、`sudo systemctl restart nginx`、`sudo systemctl enable nginx`（起動時の自動開始を有効化）。ログの確認は`journalctl -u nginx`を使用します。

### ディスクとネットワーク

- `df -h`でファイルシステムごとの空き容量を確認し、`du -sh *`でフォルダごとの使用量を表示します。
- `lsblk`でディスクとパーティションを一覧表示し、`mount`でファイルシステムを接続し、`fsck`で整合性をチェックします（アンマウント状態で実行）。
- `ip addr`でIPアドレス、`ip route`でルーティングテーブルを確認します。また、`ping`、`traceroute`、`dig`または`nslookup`、さらに待機ポートを確認する`ss -tulpn`を使用します。
- `curl`はURLへアクセスしてWebサービスの動作テストを行う際に便利です。

### その他の便利なコマンド

`man`、`history`、アーカイブ作成・展開用の`tar`および`gzip`、リモートアクセス用の`ssh`、SSH経由のファイルコピー用の`scp`、スケジュールタスク編集用の`crontab -e`、再起動用の`shutdown -r now`、カーネルおよびシステム情報表示用の`uname -a`などがあります。

### ユーザー、グループ、リモートアクセス

ローカルアカウントはUbuntuでは`sudo adduser name`（他のディストリビューションでは`useradd`）で作成し、パスワードは`passwd`で設定します。グループ所属の変更は`sudo usermod -aG groupname user`で行い、反映させるにはユーザーが一度サインアウトして再サインインする必要があります。`id user`でユーザーの所属グループを確認できます。リモート管理の標準は**SSH**です。`ssh dev@10.0.5.20`でセキュアシェルに接続でき、パスワード認証より鍵認証のほうが安全です。SSH経由の直接rootログインは無効化し、SSHサービスは常に最新の状態に保ちます。定期実行ジョブは**cron**で動作するため、毎晩決まった時刻に何かが実行されている場合はまず`crontab -l`で現在のユーザーのジョブを確認します。

### デスクトップ環境

LinuxデスクトップにはGNOMEやKDE Plasmaなどの環境があり、それぞれに設定アプリ、ファイルマネージャー、ソフトウェアセンターが備わっています。ユーザーはソフトウェアセンターからGUIでアプリをインストールでき、その裏側では同じパッケージ管理システムが動作しています。

## 実際の仕組み

**スクリプトで「Permission denied」が発生する問題への対応**

```text
$ ls -l /srv/scripts/build.sh
-rw-r--r-- 1 dev webteam 3120 Nov 20 09:14 /srv/scripts/build.sh
$ sudo chmod 750 /srv/scripts/build.sh
$ ls -l /srv/scripts/build.sh
-rwxr-x--- 1 dev webteam 3120 Nov 20 09:14 /srv/scripts/build.sh
```

同僚は`webteam`グループに所属しているため、グループに対する読み取り権限と実行権限を付与することでスクリプトを実行できるようになります。

**ディスク容量がほぼ満杯の問題への対応**

```text
$ df -h /
Filesystem      Size  Used Avail Use% Mounted on
/dev/nvme0n1p2  468G  455G   13G  98% /
$ journalctl --disk-usage
Archived and active journals take up 22.0G in the file system.
```

```oca-lab
{
  "id": "aplus-l-2-1-11-journal",
  "type": "terminal",
  "cwd": "/home/tech",
  "title": "保存期間を変更する前にディスクの警告を調べる",
  "prompt": "ルートファイルシステムとジャーナルの使用量を調べます。この演習では模擬出力を使います。ファイルは削除されません。",
  "promptText": "tech@studio:~$",
  "hostTitle": "tech@studio:~",
  "envBadge": "シミュレーション",
  "welcome": "ルートファイルシステムとジャーナルの使用量を調べます。この演習では模擬出力を使います。ファイルは削除されません。",
  "tasks": [
    {
      "id": "root",
      "prompt": "ルートファイルシステムの使用量を読みやすい単位で表示します。",
      "hint": "df -h /",
      "accept": [
        "^df\\s+\\-h\\s+/$"
      ]
    },
    {
      "id": "logs",
      "prompt": "使用中とアーカイブ済みのジャーナルファイルの合計容量を確認します。",
      "hint": "journalctl --disk-usage",
      "accept": [
        "^journalctl\\s+\\-\\-disk\\-usage$"
      ]
    }
  ],
  "commands": {
    "df -h /": "Filesystem      Size  Used Avail Use% Mounted on\n/dev/nvme0n1p2  468G  455G   13G  98% /",
    "journalctl --disk-usage": "Archived and active journals take up 22.0G in the file system."
  }
}
```

:::predict 同僚は表示された 22 GB から 2 GB を引き、すぐに 20 GB 空けられると説明しました。この計算で何を見落としていますか？
合計には使用中とアーカイブ済みのファイルが含まれます。`journalctl --vacuum-size=2G` の容量制限はアーカイブ済みのファイルに適用されます。使用中のファイルは残ります。保存方針に従って削除できる容量を確認してから見込みを伝えます。
:::

ファイルシステムには 455 GB のデータがあります。ジャーナルをすべて除いても大部分が残ります。前回の監視結果と比較してください。一晩でディスクの空きがなくなったのにジャーナルが 22 GB のままなら、別の増加要因を探します。新しいビルドの出力先やプロジェクトの大きなローカルコピーなどを所有者と確認します。

障害調査に必要な記録は保存します。管理者が保存期間の短縮を承認した場合は、変更前の値と承認した処置を記録します。変更後に両方の読み取り専用コマンドを再実行します。開発者が新しいビルドを保存できることを確認し、次のジョブの後にもう一度空き容量を測定します。急速に減る場合は増加率と書き込み元のプロセスを調査します。依存関係を確認せずにパッケージを削除すると、別の障害につながります。

**設定変更後のWebサーバーサービス再起動**

```text
$ sudo nginx -t
nginx: configuration file /etc/nginx/nginx.conf test is successful
$ sudo systemctl restart nginx
$ systemctl status nginx
     Active: active (running)
```

先に設定構文のテストを行うことで、記述ミスによってサービスを停止させてしまうリスクを防げます。

### ファイルシステム構成

Linuxでは`/`を頂点とする単一のディレクトリツリーで構成されています。主なディレクトリは`/home`（ユーザーファイル）、`/etc`（設定ファイル）、`/var`（ログやデータ）、`/tmp`（一時ファイル）、`/usr`（プログラム）、`/boot`（カーネルとブートローダー）、`/dev`（デバイス）、`/mnt`または`/media`（マウントされたドライブ）です。設定ファイルはプレーンテキストであるため、編集前には必ずバックアップを取ります（例：`sudo cp /etc/nginx/nginx.conf /etc/nginx/nginx.conf.bak`）。

実施した変更内容と使用した正確なコマンドは、すべてチケットに記録しておきます。

:::warning よくある落とし穴
- **`rm -rf`を不用意に使用すること。** ごみ箱はないため、実行前に必ずパスを確認してください。
- **権限問題を直すために`chmod 777`を設定すること。** 全員にフルアクセスを与えてしまうため、必要なビットだけを設定してください。
- **常時rootユーザーで作業すること。** 個別の管理コマンドには`sudo`を使用してください。
- **設定テストを行わずに設定ファイルを編集して再起動すること。** 利用可能な場合はサービスの構文テストオプションを使用してください。
- **インストール前に`apt update`を忘れること。** パッケージ一覧が古いままになります。
:::

:::exam-lens 試験のポイント
- 基本コマンドの使い分け（`ls`、`pwd`、`cd`、`cp`、`mv`、`rm`、`mkdir`、`cat`、`grep`、`find`、`nano`、`man`、`ps`、`top`、`kill`、`df`、`du`、`ip`、`ping`、`curl`、`dig`、`ssh`）。
- `chmod`と`chown`によるパーミッションおよび所有権の管理と、`sudo`および`su`の適切な使い分け。
- `apt`や`dnf`を使ったソフトウェアのインストールと更新。
- `systemctl`によるサービス管理と`journalctl`によるログ確認。
:::

## まとめ

- シェルと`man`ページがLinux操作の基本ツールです。
- パーミッションはユーザー、グループ、その他に対して読み取り・書き込み・実行の単位で管理されます。
- 管理作業には`sudo`を使用し、常時rootで作業することは避けてください。
- `apt`や`dnf`を使ってリポジトリからソフトウェアをインストールします。
- `systemctl`でサービスを管理し、`df`と`du`でディスク使用状況を調査します。
