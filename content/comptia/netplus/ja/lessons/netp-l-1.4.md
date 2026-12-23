---
id: netp-l-1.4
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.4]
lang: ja
title: "一般的なポートとプロトコル"
summary: "すべてのネットワーク技術者が知っておくべきサービスのポート番号とトランスポートプロトコル、および稼働中のシステムで確認する方法を解説します。"
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc9110
    title: "RFC 9110, HTTP Semantics (IETF)"
    checked: 2026-12-23
    expect: ["method"]
  - url: https://www.rfc-editor.org/rfc/rfc4253
    title: "RFC 4253, SSH Transport Layer Protocol (IETF)"
    checked: 2026-12-23
    expect: ["transport"]
  - url: https://www.rfc-editor.org/rfc/rfc5321
    title: "RFC 5321, Simple Mail Transfer Protocol (IETF)"
    checked: 2026-12-23
    expect: ["smtp"]
  - url: https://www.rfc-editor.org/rfc/rfc6335
    title: "RFC 6335, Service Name and Port Number Procedures (IETF)"
    checked: 2026-12-23
    expect: ["Service Name and Port Number Procedures"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief ファイアウォール監査で境界ゲートウェイの平文管理ポートを検出
小規模なデータセンター向けに新しいファイアウォールポリシーを作成しています。セキュリティチームはネットワーク技術者に、Web ポータル、取引先向け SFTP 受信、メールリレー、監視システム、ディレクトリサービス、データベースというアプリケーション一覧を渡しました。ファイアウォールにはすべての行についてプロトコル (TCP または UDP) とポート番号が必要です。番号を間違えるとアプリケーションが動かなくなるか、セキュリティホールが開いてしまいます。技術者は主要なポート番号を暗記し、馴染みのないものは実稼働システム上で確認できなければなりません。
:::

## 主要なTCP/UDPポートと平文リスクを把握する

### ポートの仕組み

ポートはレイヤー 4 でホスト上のアプリケーションを識別する 16 ビットの番号 (0 から 65535) です。Internet Assigned Numbers Authority (IANA) はこれらを次のように分類しています。

- **ウェルノウンポート (Well-known ports)** 0 から 1023: 標準サービスに割り当てられています。
- **登録済みポート (Registered ports)** 1024 から 49151: ベンダーによって登録されています。
- **動的またはエフェメラルポート (Dynamic / ephemeral ports)** 49152 から 65535: クライアントが送信元ポートとして使用します (多くの OS では若干異なる範囲を使用します)。

**ソケット** とは IP アドレス、プロトコル、ポートの組み合わせです。サーバーはポートで **待機 (listen)** し、クライアントはランダムなエフェメラルポートから接続するため、すべての接続は送信元 IP、送信元ポート、宛先 IP、宛先ポートの 4 つの値で識別されます。

### 必須ポート一覧表

| ポート | プロトコル | サービス | 補足 |
|---|---|---|---|
| 20, 21 | TCP | FTP (データ、制御) | 平文通信のため非推奨 |
| 22 | TCP | SSH、SCP、SFTP | 暗号化されたリモートシェルとファイル転送 |
| 23 | TCP | Telnet | 平文通信のため SSH へ置き換え |
| 25 | TCP | SMTP | サーバー間のメール転送 |
| 53 | UDP および TCP | DNS | ゾーン転送と大きな応答には TCP |
| 67, 68 | UDP | DHCP (サーバー、クライアント) | |
| 69 | UDP | TFTP | 認証なし |
| 80 | TCP | HTTP | |
| 110 | TCP | POP3 | 平文のメール受信 |
| 123 | UDP | NTP | |
| 143 | TCP | IMAP | |
| 161, 162 | UDP | SNMP (エージェント、トラップ) | v3 でセキュリティを追加 |
| 389 | TCP および UDP | LDAP | ディレクトリの問い合わせ |
| 443 | TCP | HTTPS | HTTP over TLS (なお QUIC は UDP 443 を使用) |
| 445 | TCP | SMB | Windows ファイル共有 |
| 514 | UDP | Syslog | TCP 514 や 6514 (TLS) もよく使われる |
| 587 | TCP | SMTP サブミッション | クライアントからメールサーバー (STARTTLS 使用) |
| 636 | TCP | LDAPS | LDAP over TLS |
| 993, 995 | TCP | IMAPS、POP3S | TLS 上でのメール受信 |
| 1433 | TCP | Microsoft SQL Server | |
| 1521 | TCP | Oracle Database | |
| 3306 | TCP | MySQL / MariaDB | |
| 3389 | TCP | Remote Desktop (RDP) | |
| 5060, 5061 | TCP および UDP | SIP、SIP over TLS | VoIP シグナリング |

セキュアな代替プロトコルには明確なパターンがあります。Telnet から SSH、FTP から SFTP または FTPS、HTTP から HTTPS、LDAP から LDAPS、SNMPv1 または v2c から SNMPv3 へと移行します。

### TCP と UDP の比較

| 特徴 | TCP | UDP |
|---|---|---|
| 接続 | 事前にハンドシェイクを実施 | なし |
| 信頼性 | 確認応答あり、再送あり | ベストエフォート |
| 順序保証 | シーケンス番号による整序あり | 保証なし |
| オーバーヘッド | 最小ヘッダー 20 バイト | 8 バイト |
| 主な用途 | Web、メール、ファイル転送、SSH | DNS クエリ、DHCP、音声、動画、NTP、SNMP |

TCP はウィンドウによるフロー制御と輻輳制御も提供します。アプリケーションによっては両方を組み合わせます。DNS は通常のクエリに UDP を使い、応答が 1 つのデータグラムに収まらない場合に TCP を使います。

### IP プロトコル番号

すべてのプロトコルがポートを使うわけではありません。レイヤー 3 のプロトコルは IP ヘッダー内のプロトコル番号で識別されます。ICMP は 1、TCP は 6、UDP は 17、GRE は 47、ESP は 50、AH は 51、OSPF は 89 です。IPsec を通過させるファイアウォールでは、UDP 500 (IKE) や UDP 4500 (NAT トラバーサル) に加えてプロトコル 50 (ESP) を許可する必要があります。

### 稼働中のシステムでポートを調べる

OS にどのポートで待機しているか問い合わせることができます。Windows では `netstat -ano`、Linux では `ss -tuln` を使用します。

```oca-lab
{
  "id": "netp-l-1-4-port-policy",
  "type": "policy",
  "evaluation": "first-match",
  "title": "境界ファイアウォールポート堅牢化 (first-match)",
  "prompt": "TCP 443(HTTPS)とadmin_netからのTCP 22(SSH)を許可し、平文Telnet(23)とHTTP(80)を遮断するよう設定してください。",
  "trademark": "CompTIA Network+ (N10-009) 試験領域のトピックに基づくブラウザシミュレーションラボです。CompTIA および Network+ は CompTIA, Inc. の登録商標です。OpenCert Academy は CompTIA と提携していません。",
  "rules": [
    {
      "id": "deny-telnet",
      "effect": "DENY",
      "subject": "*",
      "action": "tcp:23",
      "resource": "edge/bastion",
      "enabled": false
    },
    {
      "id": "allow-https",
      "effect": "ALLOW",
      "subject": "internet",
      "action": "tcp:443",
      "resource": "edge/portal",
      "enabled": true
    },
    {
      "id": "allow-ssh-admin",
      "effect": "ALLOW",
      "subject": "admin_net",
      "action": "tcp:22",
      "resource": "edge/bastion",
      "enabled": true
    },
    {
      "id": "allow-telnet-old",
      "effect": "ALLOW",
      "subject": "*",
      "action": "tcp:23",
      "resource": "edge/bastion",
      "enabled": true
    },
    {
      "id": "deny-all",
      "effect": "DENY",
      "subject": "*",
      "action": "*",
      "resource": "*",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "外部クライアントがTCP 443でポータル接続",
      "subject": "internet",
      "action": "tcp:443",
      "resource": "edge/portal",
      "expect": "ALLOW",
      "explain": "HTTPS通信は allow-https に一致します。"
    },
    {
      "label": "admin_netからSSH(TCP 22)で踏み台接続",
      "subject": "admin_net",
      "action": "tcp:22",
      "resource": "edge/bastion",
      "expect": "ALLOW",
      "explain": "暗号化SSHは allow-ssh-admin に一致します。"
    },
    {
      "label": "外部クライアントがTCP 23でTelnet試行",
      "subject": "internet",
      "action": "tcp:23",
      "resource": "edge/bastion",
      "expect": "DENY",
      "explain": "allow-telnet-old より上の deny-telnet を有効化してください。"
    },
    {
      "label": "外部クライアントがTCP 80でHTTP試行",
      "subject": "internet",
      "action": "tcp:80",
      "resource": "edge/portal",
      "expect": "DENY",
      "explain": "末尾の暗黙 deny-all が未許可TCP 80を遮断します。"
    }
  ]
}
```

## 安全性の低いプロトコルを置き換えてサービスを保護する

Build the firewall rule table for the list the security team supplied.

| Application | Allow from | To | Protocol/port |
|---|---|---|---|
| Web portal | Internet | web servers | TCP 443 |
| Supplier SFTP | Supplier IPs | SFTP server | TCP 22 |
| Mail relay | Internet | mail gateway | TCP 25 |
| Monitoring | Monitoring server | all devices | UDP 161 (SNMP), ICMP |
| Directory | Servers | Domain controllers | TCP/UDP 389, TCP 636 |
| Database | App servers | DB server | TCP 1433 |

Then verify what each server actually listens on. On a Windows web server:

```
C:\> netstat -ano | findstr LISTENING
  TCP    0.0.0.0:443     0.0.0.0:0   LISTENING   4
  TCP    0.0.0.0:3389    0.0.0.0:0   LISTENING   1020
  TCP    0.0.0.0:445     0.0.0.0:0   LISTENING   4
```

Port 3389 and 445 are open on all interfaces. Neither is on the list for this server, so they should be restricted or closed. On Linux:

```
$ ss -tuln
Netid State  Local Address:Port
tcp   LISTEN 0.0.0.0:22
tcp   LISTEN 0.0.0.0:443
udp   UNCONN 0.0.0.0:123
```

To test reachability from another machine without an application client:

```
$ nc -zv 10.30.4.20 1433
Connection to 10.30.4.20 1433 port [tcp/ms-sql-s] succeeded!
PS C:\> Test-NetConnection 10.30.4.20 -Port 1433
```

UDP にはハンドシェイクがないためテストが難しく、応答がないポートが開いているのかフィルタされているのか判別しにくい場合があります。

Windows と Linux のデフォルト設定では、`services` ファイル (`C:\Windows\System32\drivers\etc\services` または `/etc/services`) で番号とサービス名を対応付けているため、ツールは `1433` の代わりに `ms-sql-s` と表示することがあります。

変更チケットでは、プロトコルと通信方向に加えて送信元と宛先のルールも必ず確認してください。境界ゲートウェイの変更では、アプリケーションの担当者、送信元範囲、宛先ホスト、トランスポートプロトコル、ポート、理由、失効日または見直し日を記録します。HTTPSポータルにはインターネットからWebサーバー層へのTCP 443を許可します。SSHのTCP 22は管理サブネットから踏み台ホストへの通信に限定します。TelnetのTCP 23と平文HTTPのTCP 80は引き続き拒否します。サービス名検索の結果だけを根拠にポートを転記してはいけません。登録ポートであっても、そのサービスが実際に動作している証拠にはなりません。メンテナンス時間帯にHTTPSでポータルを確認し、承認された管理者がSSHで踏み台へ接続できることと、管理者以外の送信元からSSHサービスへ接続できないことを検証します。ホスト上の待ち受けポートを再確認し、ファイアウォールログで想定した許可と拒否を確認してください。インターネット向けホストでTCP 3389または445が見つかり、文書化された用途がない場合は、無害だと決めつけず承認済みの変更で制限します。TCP接続が成功しても、待ち受け側が応答したことしか分かりません。アプリケーションが適切に認証を行うことや安全であることの証明にはなりません。インベントリを更新し、変更前後のルールを示す証拠をチケットに添付します。

:::predict SFTPはどのTCPポートを使い、FTPSとはどう違いますか。
SFTPはSSH上のTCP 22を使い、FTPSは従来のFTP（TCP 21）にTLS暗号化を追加したものです。
:::

:::warning UDPのDNSクエリとTCPのゾーン転送を混同しない
- **暗号化ポートと平文ポートを取り違えること。** 143 と 993、110 と 995、389 と 636、80 と 443 は暗号化の有無が異なります。
- **DNS が TCP も使うことを忘れること。** TCP 53 をブロックすると大きな応答やゾーン転送が失敗します。
- **「念のため」とポートを開けること。** 開いているポートはすべて攻撃対象領域 (アタックサーフェス) になります。アプリケーションが必要とするものだけを許可してください。
- **名前だけを暗記すること。** 試験では番号が与えられてサービスを問われたり、その逆が出題されたりします。
- **ポート番号だけでサービスが決まると思い込むこと。** どのポートでも任意のプロトコルを動かせます。実際のプロトコルはパケットキャプチャやバナーで確認してください。
- **プロトコル番号を忘れること。** ESP や GRE にはポート番号がありません。「ポート 50」をフィルタリングしても意味がありません。
:::

:::exam-lens 代表的なポート番号とトランスポートプロトコルを正確に結び付ける
- サービスとそのポート番号、トランスポートプロトコル (セキュアな代替手段を含む) を結び付けられるようにする。
- 信頼性の必要性に応じてアプリケーションに TCP か UDP かを選択する。
- ESP、AH、GRE、ICMP などのプロトコル番号を識別する。
- 説明されたサービスに対する簡単な許可ルールを作成または解釈できるようにする。
- `netstat` や `ss` を使って何が待機しているかを判断できるようにする。

主なポイント:

- ポート 0 から 1023 はウェルノウンポートであり、クライアントは上位のエフェメラルポートを使用します。
- SSH 22、DNS 53、DHCP 67/68、HTTP 80、HTTPS 443、SMB 445、RDP 3389、SNMP 161、NTP 123、Syslog 514 などを確実に覚えておく必要があります。
- TCP は信頼性と順序保証のある配送を提供し、UDP は低オーバーヘッドの配送を提供します。
- セキュアなプロトコルは、対になる平文プロトコルとは異なるポートを使うことがよくあります。
- ICMP、ESP、AH、GRE などのレイヤー 3 プロトコルはポートではなくプロトコル番号を使用します。
:::
