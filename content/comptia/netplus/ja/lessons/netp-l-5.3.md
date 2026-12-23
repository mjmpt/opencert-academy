---
id: netp-l-5.3
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-5.3]
lang: ja
title: "ネットワークサービスのトラブルシューティング：アドレス割り当て、DHCP、DNS、ルーティング、VLANの問題"
summary: "一般的なサービス障害の診断方法：IPアドレス競合、サブネットマスクやゲートウェイの誤り、DHCP枯渇と不正サーバー、DNS障害、VLANとトランクのミス、ルーティングループや経路欠落、ACLによる遮断、NTPの問題を解説します。"
origin: ai-draft
sources:
  - url: https://bind9.readthedocs.io/en/v9.20.19/manpages.html
    title: "ISC BIND 9 dig command reference"
    checked: 2026-12-23
    expect: ["dig", "timeout for a query"]
  - url: https://www.rfc-editor.org/rfc/rfc2131
    title: "RFC 2131, Dynamic Host Configuration Protocol"
    checked: 2026-11-24
    expect: ["dynamic host configuration protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc1035
    title: "RFC 1035, Domain names: implementation and specification"
    checked: 2026-11-24
    expect: ["domain names"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/nslookup
    title: "nslookup (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["nslookup"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
    title: "ipconfig (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["ipconfig"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 内部IPへは届くのにドメイン名が開けない
あるホテルのIT技術者が1回のシフト中に5件のチケットを抱えています。宿泊客は「接続済みだがインターネットに出られない」と言い、フロントのプリンターは新しいノートPCが接続されてから到達不能になり、会議室の利用者は見覚えのない192.168.0.x範囲のアドレスを取得し、スマートTV用の新VLANではまったく通信ができず、さらにリモートスタッフは予約システムにIPアドレスでは接続できるのに名前では接続できません。それぞれのチケットは異なるサービスの問題です。このレッスンでは、それらを素早く特定する手順を解説します。
:::

## DHCP枯渇、DNS障害、ゲートウェイ、VLAN不備を切り分ける

### アドレス割り当ての問題

| 症状 | 考えられる原因 | 確認ポイント |
|---|---|---|
| 169.254.x.xアドレス | DHCPに到達できない | DHCPサーバー、リレー、スコープ、VLAN |
| ローカルホストには届くが他サブネットに届かない | デフォルトゲートウェイの誤りまたは欠落 | `ipconfig`、ゲートウェイへの疎通 |
| 一部のローカルホストに届かない | サブネットマスクの誤り | サブネット計画とマスクを比較 |
| 断続的な接続、「IPアドレスの重複」警告 | IPアドレスの競合 | ARPテーブル、DHCP予約、静的割り当て |
| 想定外の範囲のアドレス | 不正DHCPサーバー | DHCPスヌーピング、MACアドレスで機器を特定 |
| 新規クライアントだけアドレスを取得できない | DHCPスコープ枯渇 | スコープ使用率、リース期間 |

### DNSの問題

- 名前では失敗するがIPでは成功する：DNSサーバー到達不能、DNSサーバー設定の誤り、レコード欠落、または古いキャッシュ。
- 誤った応答が返る：古いレコード、スプリットホライズンの設定ミス、キャッシュポイズニング。
- 初回アクセスが遅い：停止しているプライマリDNSサーバーがタイムアウトしてからセカンダリが応答しているため。
- ツール：`nslookup`、`dig`、`ipconfig /flushdns`、およびTTLの確認。

### VLANとスイッチングの問題

- ポートが**誤ったVLAN**に入っている（アクセスポートの設定ミス）：端末が別サブネットのアドレスを取得するか、何も取得できなくなります。
- **トランクの許可リストからVLANが漏れている**：別スイッチ上の該当VLANに属する端末がゲートウェイに到達できません。
- **ネイティブVLANの不一致**：VLAN間でトラフィックが漏洩し、スイッチがエラーを出力します。
- スイッチ上にVLANが作成されていない、またはSVIがシャットダウン状態になっている。
- トポロジー変更後に**スパニングツリー**が意図しないポートをブロックし、非効率な経路になっている。

### ルーティングの問題

- **経路の欠落（Missing route）**：ルーターに対象サブネットへの経路がなく、tracerouteがそのルーターで止まります。
- **ルーティングループ**：TTLが尽きるまで同じホップが繰り返される様子がtracerouteに現れます。
- **非対称ルーティング**：往路と復路で別の経路を通り、多くの場合ステートフルファイアウォールで通信が遮断されます。
- **デフォルトルートの誤り**、またはリモート側からの戻り経路の欠落。
- ダイナミックルーティングのネイバーが確立しない（エリア、タイマー、認証設定の不一致）。

### その他のサービス問題

- **ACLやファイアウォールルール**によるポート遮断：pingは通るのにアプリケーションが失敗します。`Test-NetConnection`や`nc`でポートをテストします。
- **NTP**：時刻のずれがKerberos認証、証明書、ログを壊します。
- **証明書の問題**：有効期限切れやホスト名の不一致がHTTPSサービスを停止させます。
- **NATまたはPATプールの枯渇**：混雑時に新規の外部向けセッションが失敗します。

### サービストラブルシューティングの順序

ユーザーが「ネットワークが落ちている」と言う場合、クライアントが実際に利用する順にサービスをたどります。

1. **リンク**：インターフェースは正しい速度でリンクアップしているか。
2. **アドレス**：クライアントは正しいサブネット、正しいマスクのアドレスを持っているか。APIPAや見慣れない範囲ならDHCPを疑います。
3. **ゲートウェイ**：クライアントはデフォルトゲートウェイにpingできるか。できない場合はVLAN、SVI、ARPを確認します。
4. **ゲートウェイの先**：別サブネットやインターネット上のIPアドレスに到達できるか。できない場合はルート、ACL、NATを確認します。
5. **名前解決**：名前解決が機能し、正しいアドレスが返るか。返らない場合はDNS設定、レコード、キャッシュを確認します。
6. **アプリケーション**：ポートは開いており、サービスは応答しているか。ポートテストとアプリケーションログを確認します。

最初に失敗したステップが、調査すべきサービスを教えてくれます。エスカレーションが事実に基づいて始められるよう、各ステップの結果をチケットに書き残してください。

ホテルの模擬チケットでは、`198.51.100.10` が別サブネットにある疎通確認先、`10.10.20.53` が社内 DNS リゾルバです。インターフェースの出力から IPv4 アドレスとプレフィックスを確認します。IP アドレスを直接指定した ICMP 応答が 2 件あれば、名前解決なしで対象に到達できています。その後、BIND の `dig` で resolver を明示して問い合わせます。タイムアウトは DNS 応答が戻らなかったことを示します。一方、`NXDOMAIN` はサーバーから返る「名前が存在しない」という応答です。ネットワーク担当者には疎通確認先、リゾルバ、タイムアウトを記録し、DNS の経路とサービスを調査してもらいます。

```oca-lab
{
  "id": "netp-l-5-3-service-terminal",
  "type": "terminal",
  "title": "DHCPとDNSのサービス障害を切り分ける",
  "prompt": "研修用端末で、IPv4 アドレス、IP による疎通、社内 DNS リゾルバを順に確認します。",
  "trademark": "CompTIA Network+ (N10-009) 試験領域のトピックに基づくブラウザシミュレーションラボです。CompTIA および Network+ は CompTIA, Inc. の登録商標です。OpenCert Academy は CompTIA と提携していません。",
  "cwd": "/home/netops",
  "tasks": [
    {
      "id": "ipaddr",
      "prompt": "eth0 の IPv4 アドレスを表示し、予定の 10.10.20.0/24 に属しているか確認してください。",
      "hint": "ip -4 addr show dev eth0",
      "accept": [
        "^ip \\-4 addr show dev eth0$"
      ],
      "output": "2: eth0: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500 qdisc fq_codel state UP group default qlen 1000\n    inet 10.10.20.45/24 brd 10.10.20.255 scope global dynamic eth0\n       valid_lft 3540sec preferred_lft 3540sec",
      "success": "eth0 の 10.10.20.45/24 は予定のサブネットに属しています。"
    },
    {
      "id": "pingip",
      "prompt": "名前を問い合わせず、テスト用 IP アドレスに 2 回 ping を送ってください。",
      "hint": "ping -n -c 2 198.51.100.10",
      "accept": [
        "^ping \\-n \\-c 2 198\\.51\\.100\\.10$"
      ],
      "output": "PING 198.51.100.10 (198.51.100.10) 56(84) bytes of data.\n64 bytes from 198.51.100.10: icmp_seq=1 ttl=60 time=12.4 ms\n64 bytes from 198.51.100.10: icmp_seq=2 ttl=60 time=12.8 ms\n\n--- 198.51.100.10 ping statistics ---\n2 packets transmitted, 2 received, 0% packet loss, time 1001ms\nrtt min/avg/max/mdev = 12.400/12.600/12.800/0.200 ms",
      "success": "ICMP 応答が 2 件ありました。テスト用 IP アドレスへの到達を確認できました。",
      "diagnostics": [
        {
          "match": "^ping \\-n \\-c 2 portal\\.example\\.com$",
          "why": "ping が疎通を調べる前に名前解決に失敗しました。IP アドレスを直接指定して ICMP を確認してください。"
        }
      ]
    },
    {
      "id": "dig",
      "prompt": "10.10.20.53 に portal.example.com の IPv4 レコードを問い合わせます。タイムアウト 1 秒、試行 1 回で実行してください。",
      "hint": "dig @10.10.20.53 portal.example.com A +time=1 +tries=1",
      "accept": [
        "^dig @10\\.10\\.20\\.53 portal\\.example\\.com A \\+time=1 \\+tries=1$"
      ],
      "output": ";; communications error to 10.10.20.53#53: timed out\n\n; <<>> DiG 9.20.24 <<>> @10.10.20.53 portal.example.com A +time=1 +tries=1\n; (1 server found)\n;; global options: +cmd\n;; no servers could be reached",
      "success": "指定した DNS リゾルバから応答がありません。端末の IP 設定を変える前にリゾルバと DNS 経路を確認してください。"
    }
  ],
  "hostTitle": "hotel-frontdesk: Linux network diagnostics",
  "promptText": "netops@hotel-frontdesk$",
  "envBadge": "Linux / BIND dig",
  "welcome": "ホテルの研修用ネットワークを再現した Linux 端末です。アドレス、リゾルバと出力は演習用です。",
  "commands": {
    "ping -n -c 2 portal.example.com": "ping: portal.example.com: Temporary failure in name resolution"
  }
}
```

## Distinguish reachability failures from name-resolution failures

The technician's shift:

1. **Guest "no internet"**: the laptop shows `169.254.33.7`. Other guests are fine. The guest DHCP scope shows 250 of 250 addresses leased with a 7-day lease. **Cause**: scope exhaustion. **Fix**: lease time reduced to 4 hours and the scope widened to a /22.
2. **Front desk printer**: the new laptop was configured with the printer's static IP. `arp -a` on the switch's gateway shows the printer's IP flipping between two MAC addresses. **Cause**: IP conflict. **Fix**: laptop moved to DHCP, printer given a reservation and the address excluded from the scope.
3. **Conference room 192.168.0.x**: a guest plugged in a travel router. `show ip dhcp snooping binding` is empty because snooping is off on that switch. **Fix**: travel router removed, DHCP snooping enabled with only the uplink trusted.
4. **Smart TV VLAN**: the VLAN exists on the access switch, but:

```
switch# show interfaces trunk
Port      Vlans allowed on trunk
Gi1/0/48  10,20,30
```

VLAN 40 is missing from the trunk to the core. **Fix**: `switchport trunk allowed vlan add 40`.

5. **Remote staff by name**: on a remote laptop:

```
C:\> nslookup booking.hotel.example
Server:  dns.isp.example
*** dns.isp.example can't find booking.hotel.example: Non-existent domain
```

VPNプロファイルがスプリットトンネルになっており、社内DNSサーバーを配布していません。**修正**：社内DNSサーバーと社内ドメインサフィックスを配布するようにVPNプロファイルを更新します。

各修正は影響を受けたユーザーとともに確認し、ナレッジベース用にチケットへ原因を記録します。

IP/マスク、ゲートウェイ、外部IP、DNS（`dig`/`nslookup`）の順で切り分けてください。

:::predict `8.8.8.8` へのpingは成功するのに `portal.example.com` が解決できません。最初に確認すべきはどれですか。
IP経路とゲートウェイは正常なため、DNS設定、ポート53到達性、レコードを確認します。
:::

:::warning 数値IPへのpingが通るのにISP回線を疑わない
- **「インターネット不可」を即座にインターネット回線の障害と決めつけること。** まずクライアントのIPアドレスを確認してください。
- **DHCP範囲内に静的アドレスを設定すること。** 競合が発生します。除外または予約を行ってください。
- **VLAN追加時にトランクの設定を忘れること。** そのVLANが1台のスイッチ内でしか動かなくなります。
- **pingだけでテストすること。** アプリケーションポートが遮断されていてもICMPは通ることがあります。ポートをテストしてください。
- **クライアント側だけでDNSをフラッシュすること。** 長いTTLを持った古いレコードがサーバーやリゾルバーのキャッシュに残っている場合があります。
- **戻り経路を見落とすこと。** 片方向だけのルートでは不十分です。双方向の経路を確認してください。
- **複数の設定を同時に変更すること。** VLAN、ルート、DNSレコードをまとめて編集すると、どれが直したのか壊したのか分からなくなります。1つ変更してテストし、それから次へ進んでください。
:::

:::exam-lens IP、DHCP、DNS、VLAN、デフォルトゲートウェイ設定を修復する
- APIPAアドレス、誤ったマスクやゲートウェイ、IP競合、不正DHCP、スコープ枯渇を診断できること。
- DNSの問題（誤ったサーバー、レコード欠落、古いキャッシュ、スプリットトンネルDNS）を診断できること。
- VLANの問題（アクセスVLAN誤り、トランク許可リスト、ネイティブVLAN不一致）を診断できること。
- ルーティングの問題（経路欠落、ループ、非対称パス）を診断できること。
- ACL、NTP、証明書、NAT枯渇の問題を認識できること。

主なポイント:

- まずクライアント自身の設定（アドレス、マスク、ゲートウェイ、DNS）から確認を始めます。
- DHCPの問題はAPIPAアドレス、見慣れない範囲、または新規クライアントへの未割り当てとして現れます。
- DNSの問題は「IPでは通るが名前では通らない」という形で現れます。
- VLANの問題はトランク設定に隠れていることがよくあります。
- ルーティングの問題はtracerouteに現れます。双方向を確認してください。
:::
