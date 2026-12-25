---
id: ccna-l-4.2
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-4.2]
lang: ja
title: "SCP と SFTP で設定とソフトウェアを安全に移動する"
summary: "TFTP や FTP の代わりに暗号化されたファイル転送を使って設定をバックアップし、IOS XE のイメージをコピーする方法、機器を SCP サーバまたはクライアントとして設定する方法、そしてコピーしたものを確認する方法を説明します。"
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.rfc-editor.org/rfc/rfc4251
    title: "RFC 4251, The Secure Shell (SSH) Protocol Architecture (IETF)"
    checked: 2026-11-25
    expect: ["SSH"]
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9200/software/release/17-13/configuration_guide/sec/b_1713_sec_9200_cg/configuring_sftp.html
    title: "Security Configuration Guide, Cisco IOS XE 17.13.x (Catalyst 9200 Switches), Configuring SSH File Transfer Protocol [Cisco Catalyst 9200 Series Switches]"
    checked: 2026-12-25
    expect: ["SSH File Transfer Protocol", "SFTP client"]
  - url: https://man.openbsd.org/scp.1
    title: "scp(1), OpenBSD manual pages"
    checked: 2026-12-25
    expect: ["legacy SCP protocol", "Since OpenSSH 9.0"]
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9200/software/release/17-15/configuration_guide/sys_mgmt/b_1715_sys_mgmt_9200_cg/secure_copy.html
    title: "System Management Configuration Guide, Cisco IOS XE 17.15.x (Catalyst 9200 Switches), Secure Copy [Cisco Catalyst 9200 Series Switches]"
    checked: 2026-12-25
    expect: ["privilege level of 15"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 監査で判明した問題: WAN 越しの夜間 router backup が暗号化なしの TFTP で送られている
内部監査で、スイッチの設定が、WAN 越しに TFTP で毎晩バックアップされていることが分かりました。バックアップにはパスワードのハッシュ、SNMP の設定、TACACS+ の鍵が含まれていますが、すべて平文で送られています。また、TFTP サーバは誰からの書き込みでも受け付けます。同じ四半期に、新しい IOS XE のイメージを、アップグレードの時間帯の前に 30 台の支店ルーターにコピーしなければなりません。ネットワークのリーダーはチケットに次のように書きました。「すべてのバックアップとイメージのコピーを暗号化された転送に移行し、イメージファイルが無事であることを証明し、復元の手順を示すこと。」
:::

## SCP/SFTP を使う安全なファイル転送の基本

### TFTP と FTP が許容されない理由

| プロトコル | ポート | 認証 | 暗号化 |
|---|---|---|---|
| **TFTP** | UDP 69 | なし | なし |
| **FTP** | TCP 21 (制御) | 平文のユーザー名とパスワード | なし |
| **SCP** | TCP 22 (SSH) | SSH のユーザー | あり、すべて |
| **SFTP** | TCP 22 (SSH) | SSH のユーザー | あり、すべて |

SCP と SFTP は、どちらも SSH の上で動作するため、ログインとファイルの内容は暗号化されます。SCP は単純なコピーです。SFTP は、ディレクトリの一覧と再開機能を持つ完全なファイル転送プロトコルです。試験では、どちらも安全な選択肢です。

### 機器側の前提条件

どちらの方向でも、機器に動作する SSH が必要です。ホスト名、ドメイン名、RSA の鍵、SSH バージョン 2、そして特権レベル 15 のユーザーです。ユーザーはローカルでも、AAA 経由でもかまいません。

### 設定の保存場所

- **running-config** は RAM にあり、機器が今使っているものです。
- **startup-config** は NVRAM にあり、起動時に読み込まれます。
- `copy running-config startup-config` または `write memory` で、実行中の設定を保存します。
- イメージやそのほかのファイルは flash にあり、プラットフォームによって `flash:` または `bootflash:` と表示されます。

### SCP クライアントとしての機器

機器自身が、サーバとの間でファイルをコピーします。ユーザー名は URL に入れ、機器がパスワードを尋ねます。パスワードを URL や設定に入れてはいけません。



### SCP サーバとしての機器

管理ステーションが、機器との間でファイルを送信または取得します。IOS の SCP サーバは、ユーザーがローカルであっても、ログインと exec の認可に AAA を使います。



Linux または macOS のワークステーションから:



### 2 つの方向の比較

| 必要なこと | 使うもの |
|---|---|
| 中央のサーバが、多数の機器からバックアップをスケジュールに従って集める | 機器をクライアントとして使う (または、機器を SCP サーバとして、サーバが取得する) |
| エンジニアが、ノート PC から 1 つのイメージを送る | 機器を SCP サーバとして使う |
| 自動化ツールが、多数の機器にイメージをコピーする | ツールが操作する、機器を SCP サーバとして使う |

### 完全性の確認

ファイルは、転送中に破損したり、改ざんされたりすることがあります。イメージをインストールする前に、機器上でそのハッシュを計算し、ベンダーが公開している値と比べてください。



多くの IOS XE のリリースは、`verify` で SHA ベースのオプションも提供しています。`verify ?` を使うと、お使いのリリースがサポートしているものが分かります。コピーの前に `dir flash:` で空き容量を確認してください。flash がいっぱいになるコピーは失敗します。

### SSH のホスト鍵と信頼

ワークステーションが初めて SSH で機器に接続すると、機器のホスト鍵のフィンガープリントを表示し、信頼するかどうかを尋ねます。盲目的に受け入れるのではなく、機器上で `show ip ssh` や鍵の表示などを使って、フィンガープリントを機器と照合してください。後から、計画された変更中の鍵の再生成のように、理由のわからない形で鍵が変わったら、作業を止めて調べてください。鍵が変わったということは、誰かがセッションを傍受している可能性があるからです。自動化ツールも、同じ理由で既知のホストのリストを保持すべきです。

### flash の容量とファイル名

イメージファイルは大きく、多くの機器はアップグレードが確認されるまで古いイメージを保持します。コピーの前に、ファイルサイズを `dir flash:` の空きバイト数と比べてください。ベンダーが公開している正確なファイル名を使ってください。そうすると、ハッシュの確認と、後のインストールのコマンドが同じファイルを指します。

## IOS XE の設定とファイル転送手順

### アーカイブ機能による毎晩のバックアップ

`archive` 機能は、設定が保存されるたびに、設定のコピーをリモートのパスに書き込みます。



`$h` はホスト名を入れるため、各機器のバックアップには独自の名前が付きます。チームはまた、バックアップサーバからの取得をスケジュールしておくため、めったに保存されない機器でも毎晩のコピーを得られます。変更の最後に TFTP サーバは停止されます。

### 30 台のルーターにイメージをコピーする



アップグレード自体は、プラットフォームの文書化された手順に従います。たとえば、多くの IOS XE の機器では install モードです。CCNA の目標は、安全な転送と確認であり、アップグレードの全体ではありません。

### 設定を復元する



ファイルを running-config にコピーすると、現在の設定と**マージ**されます。ファイルにない行は削除されません。完全に置き換えるには、IOS はファイルパスを指定した `configure replace` を提供しています。これにより、実行中の設定がファイルと一致し、余分な行が削除されます。復元の後は、`copy running-config startup-config` で保存してください。

### 監査のための証拠

チームは、SFTP サーバのログのサンプル、5 台の機器からのアーカイブされた設定、新しいイメージのハッシュの記録を添付します。TFTP サービスが停止していることが確認されたら、この指摘は完了です。

## OpenSSH の動作と Catalyst 9200 の役割を分けて確認

SCP-only device へ workstation から転送する場合、OpenSSH 9.0 以降の `scp` は既定で SFTP protocol を使います。SCP-only server には `scp -O` を指定して legacy SCP protocol を選びます。host key は初回接続の表示だけで信用せず、独立した承認済み経路で管理する trusted inventory と照合します。一致しない、または予期せず変更された場合は transfer を停止して調査します。

Catalyst 9200 IOS XE 17.13 の SFTP 対応は client 機能です。`ip ssh source-interface Loopback0` は SFTP client connection の source interface を指定します。これは switch 上の SFTP server を有効化しません。inbound SCP server は別に扱い、AAA authentication と exec authorization が必要です。接続する user account には privilege level 15 が必要です。

:::predict OpenSSH 9.0 以降の workstation から SCP-only device に file を送ります。どの command option と host identity check が必要ですか？
`scp -O` で legacy SCP protocol を明示します。host key は独立した trusted inventory と照合し、不一致なら transfer を中止します。Catalyst 9200 の SFTP client source-interface 設定は inbound SCP server を有効化しません。
:::

:::warning SCP/SFTP の運用上の注意
- SCP-only endpoint には OpenSSH `scp -O` を使います。通常の `scp` は OpenSSH 9.0 以降で SFTP を既定利用します。
- SFTP client の `ip ssh source-interface` と inbound SCP server の AAA/privilege 15 要件を混同しません。
- host key は trusted inventory と照合し、未知の fingerprint を無条件に accept しません。
- SCP/SFTP は SSH TCP 22 を使います。FTP の control/data channel と混同しないようにします。
:::

:::exam-lens CCNA 200-301 v2.0 objective 4.2 secure file transfer
- encrypted SCP/SFTP と cleartext TFTP/FTP の違いを説明します。
- IOS XE client/server role と SCP server の AAA/exec authorization prerequisite を識別します。
- OpenSSH 9.0 `scp` default、`-O` legacy SCP flag、trusted host-key verification を適用します。
:::



## IOS XE の設定例と console output

```text
! Pull an IOS XE image into flash over SCP
core-sw1# copy scp://netops@10.0.0.30/images/cat9k_iosxe.17.12.bin flash:

! Push running-config backup to an SFTP repository
core-sw1# copy running-config sftp://netops@10.0.0.30/backups/core-sw1.cfg
```

```text
aaa new-model
aaa authentication login default local
aaa authorization exec default local
ip scp server enable
```

```bash
scp -O cat9k_iosxe.17.12.bin netops@10.0.0.11:flash:cat9k_iosxe.17.12.bin
```

```text
archive
 path sftp://netops@10.0.0.30/backups/$h-
 write-memory
```

```text
core-sw1# dir flash:
core-sw1# verify /md5 flash:cat9k_iosxe.17.12.bin
```
