---
id: netp-l-3.4
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-3.4]
lang: ja
title: "IPv4およびIPv6ネットワークサービス：DHCP、DNS、NTPとアドレス割り当て"
summary: "コアネットワークサービスの実装方法：DHCPスコープ、オプション、予約とリレー、SLAACおよびDHCPv6、DNSレコード、ゾーンとセキュリティ、NTP時刻同期について解説します。"
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc2131
    title: "RFC 2131, Dynamic Host Configuration Protocol"
    checked: 2026-11-24
    expect: ["dynamic host configuration protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc4862
    title: "RFC 4862, IPv6 Stateless Address Autoconfiguration"
    checked: 2026-11-24
    expect: ["stateless address autoconfiguration"]
  - url: https://www.rfc-editor.org/rfc/rfc1035
    title: "RFC 1035, Domain names: implementation and specification"
    checked: 2026-11-24
    expect: ["domain names"]
  - url: https://www.rfc-editor.org/rfc/rfc5905
    title: "RFC 5905, Network Time Protocol Version 4"
    checked: 2026-11-24
    expect: ["network time protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc8415
    title: "RFC 8415, Dynamic Host Configuration Protocol for IPv6 (DHCPv6)"
    checked: 2026-11-24
    expect: ["dhcpv6"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 遠隔拠点クライアントが169.254.x.xのAPIPAアドレスを取得
ある企業で、ユーザー150名、IP電話機40台、プリンター20台、およびゲスト用Wi-Fiネットワークを備えた新しいオフィスフロアを開設しました。初日から、新しいノートPCには169.254の範囲のアドレスが割り当てられ、電話機はコールサーバーを見つけられず、特定のVLAN上のユーザーは社内ホスト名を名前解決できません。さらに、スイッチの時刻がずれているため、ドメインコントローラーに認証エラーが記録されています。それぞれの症状はコアネットワークサービスに起因しています。技術者はIPv4とIPv6の両方に対してDHCP、DNS、NTPを適切に設定する必要があります。
:::

## DHCP DORA、DNSレコード、NTP同期、IPv6 SLAACを運用する

### IPv4におけるDHCP

**Dynamic Host Configuration Protocol（DHCP）**はIP設定を自動的に割り当てます。やり取りの流れは**DORA**と呼ばれ、**Discover**（クライアントからのブロードキャスト）、**Offer**（サーバーからのアドレス提案）、**Request**（クライアントからの割り当て要求）、**Acknowledge**（サーバーからの確定通知）の4段階で行われます。クライアントはUDP 68、サーバーはUDP 67を使用します。

- **スコープ**は1つのサブネットに対して割り当てるアドレス範囲であり、静的デバイス用の**除外（exclusions）**を設定できます。
- **予約（reservation）**は特定のデバイス（MACアドレスで識別）に常に同じアドレスを割り当てる仕組みで、プリンターなどに適しています。
- **リース期間（lease time）**はクライアントがアドレスを保持できる時間を制御します。クライアントはリース期間の半分が経過した時点で更新を試みます。ゲスト用ネットワークには短いリース期間、安定したオフィス環境には長いリース期間が適しています。
- **オプション**は各種設定を配布します。デフォルトゲートウェイ（オプション3）、DNSサーバー（オプション6）、ドメイン名（オプション15）、NTPサーバー（オプション42）のほか、電話機向けのコールサーバーやTFTPサーバーなどのベンダーオプション（一部の電話システムにおけるオプション150やオプション66など）があります。
- DHCPサーバーに到達できないクライアントは、**169.254.0.0/16**の範囲から**APIPA**（リンクローカル）アドレスを自己割り当てします。このアドレスはローカルセグメント内でのみ通信可能です。

**DHCPリレー**：DHCP Discoverはブロードキャストであるため、ルーターを越えられません。**リレーエージェント**（しばしば「IP helper」アドレスとして設定されます）を有効にしたルーターまたはレイヤー3スイッチが、ブロードキャストをユニキャストに変換して中央のDHCPサーバーへ転送し、どのサブネットからの要求かをサーバーに通知します。

### IPv6のアドレス割り当て

- **SLAAC**（ステートレスアドレス自動設定）：ルーターがプレフィックスを含む**Router Advertisement（RA）**を送信し、ホストが自身のアドレス（ランダムまたはプライバシー保護用のインターフェースIDを使用）を生成して、ルーターをデフォルトゲートウェイとして使用します。
- **ステートレスDHCPv6**：アドレスはSLAACで生成し、DNSサーバーなどの追加オプションはDHCPv6で取得します。
- **ステートフルDHCPv6**：IPv4のDHCPと同様に、サーバーがアドレスを割り当てます。
- Router Advertisementのフラグ（MフラグおよびOフラグ）が、どの方式を使用するかをホストに指示します。また、すべてのIPv6インターフェースは**fe80::/10**の範囲の**リンクローカル**アドレスを持ちます。

### DNS

**Domain Name System（DNS）**は名前とアドレスなどを対応付ける仕組みで、UDPおよびTCPポート**53**を使用します。

| レコード | 用途 |
|---|---|
| A / AAAA | 名前からIPv4 / IPv6アドレスへの変換 |
| CNAME | 別名（エイリアス）から正規名への参照 |
| MX | ドメインのメールサーバーの指定 |
| TXT | テキスト情報（SPF、DKIM、ドメイン所有権確認などに使用） |
| PTR | アドレスから名前への変換（逆引き参照） |
| NS | ゾーンのネームサーバーの指定 |
| SOA | Start of Authority：ゾーンのシリアル番号やタイマー設定 |
| SRV | サービスの場所（ホストとポート）、Active DirectoryやVoIPで使用 |

**ゾーン**：**正引き（forward）**ゾーン（名前からアドレス）と**逆引き（reverse）**ゾーン（アドレスから名前）があります。**プライマリ**サーバーが書き込み可能な原本を保持し、**セカンダリ**サーバーは**ゾーン転送**によってコピーを取得します。**再帰（recursive）**リゾルバーはクライアントに代わって名前解決を行い、**権威（authoritative）**サーバーは自身が管理するゾーンについて応答します。**TTL**は応答がキャッシュされる時間を指定します。**スプリットホライズンDNS**は、社内ユーザーに対して社内向けの応答を返します。セキュリティ機能として、**DNSSEC**はレコードに署名してリゾルバーが真正性を検証できるようにし、**DNS over HTTPS（DoH）**および**DNS over TLS（DoT、ポート853）**はクエリを暗号化します。

### NTP

**Network Time Protocol（NTP）**（UDP **123**）は時刻を同期します。**Stratum**は基準時計からの距離を表し、stratum 0が基準時計（GPS、原子時計など）、それに直接接続するサーバーがstratum 1となり、以降順に階層化されます。正確な時刻は認証（Kerberosは大きな時刻差を拒否します）、ログの相関分析、証明書、スケジュールタスクにとって重要です。信頼できる上位サーバーと同期する社内NTPサーバーを少なくとも2台または3台用意してください。**NTS**（Network Time Security）を使用すると認証機能を追加できます。

### IPアドレス管理

ネットワークが拡大すると、スプレッドシートによるアドレス管理はすぐに最新の状態ではなくなります。**IPAM**ツールはサブネット、DHCPスコープ、予約、DNSレコードを一元的に追跡し、多くの場合DHCPサーバーやDNSサーバーと連携して空きアドレスを可視化します。これによりアドレス競合を防ぎ、新しいVLANの計画を迅速化できます。

```oca-walkthrough
{
  "id": "netp-l-3-4-dhcp-dora",
  "mode": "flow",
  "platform": "DHCPv4リース手順",
  "title": "DHCP DORAの4ステップアドレス割当",
  "caption": "クライアントは4パケットでIP未割当からリース稼働状態へ移行します。",
  "trademark": "CompTIA Network+ (N10-009) 試験領域のトピックに基づく図解です。CompTIA および Network+ は CompTIA, Inc. の登録商標です。OpenCert Academy は CompTIA と提携していません。",
  "nodes": [
    {
      "id": "disc",
      "label": "D: Discover",
      "sub": "クライアント通知"
    },
    {
      "id": "off",
      "label": "O: Offer",
      "sub": "サーバー提案"
    },
    {
      "id": "req",
      "label": "R: Request",
      "sub": "クライアント要求"
    },
    {
      "id": "ack",
      "label": "A: Acknowledge",
      "sub": "リース確立"
    }
  ],
  "steps": [
    {
      "label": "1. DHCPDISCOVER",
      "note": "UDP 67でブロードキャスト送信（ルーター越えはリレー転送）。",
      "activeNodes": [
        "disc"
      ]
    },
    {
      "label": "2. DHCPOFFER",
      "note": "UDP 68でIP、マスク、リース期間を提案します。",
      "activeNodes": [
        "off"
      ]
    },
    {
      "label": "3. DHCPREQUEST",
      "note": "選択した提案を正式要求します。",
      "activeNodes": [
        "req"
      ]
    },
    {
      "label": "4. DHCPACK",
      "note": "ゲートウェイやDNS情報と合わせてリースを確定します。",
      "activeNodes": [
        "ack"
      ]
    }
  ]
}
```

## Deploy relay agents and redundant service infrastructure

The technician sets up services for the new floor (VLAN 10 users, VLAN 20 phones, VLAN 30 printers, VLAN 40 guests):

1. **DHCP scopes** on the central server, one per VLAN, with exclusions for the first 20 addresses. Lease 8 days for users, 4 hours for guests. Printer reservations by MAC address. Phone scope with the call server option.
2. **Relay** on the layer 3 switch, because the DHCP server is in the data center:

```
interface Vlan10
 ip address 10.10.10.1 255.255.255.0
 ip helper-address 10.0.5.10
interface Vlan20
 ip address 10.10.20.1 255.255.255.0
 ip helper-address 10.0.5.10
```

The missing relay on VLAN 10 was the cause of the 169.254 addresses.

3. **IPv6**: Router Advertisements with the prefix `2001:db8:10:10::/64`, the O flag set, and stateless DHCPv6 handing out DNS servers.
4. **DNS**: internal zone `corp.example` with A and AAAA records for servers, PTR records in the reverse zones, SRV records created by Active Directory. The guest VLAN uses public resolvers only.
5. **NTP**: two internal NTP servers sync to public stratum 1 and 2 sources; all switches and servers point to them:

```
ntp server 10.0.5.20
ntp server 10.0.5.21
clock timezone UTC 0
```

Testing from a client:

```
ipconfig /all          (address, gateway, DNS from DHCP)
nslookup fileserver.corp.example
nslookup 10.0.5.30     (reverse lookup)
w32tm /query /status   (time source and offset)
```

別セグメントのDHCPサーバーへ届けるためルーターにリレー（`ip helper-address`）を設定してください。

:::predict IPv4 DHCPリース取得を完了する4つのメッセージを順に答えてください。
Discover、Offer、Request、Acknowledge（DORA）です。
:::

:::warning 静的インフラIPを除外せずにDHCPプールを作成しない
- **新しいVLANにDHCPリレーを設定し忘れる。** クライアントがAPIPAアドレスにフォールバックします。ヘルパーアドレスを設定してください。
- **静的アドレスと重複するスコープを作成する。** IPアドレス競合が発生します。静的割り当て範囲を除外してください。
- **PTRレコードが不足している。** 一部のアプリケーションやログは逆引き参照に依存します。逆引きゾーンを作成してください。
- **移行前にDNSのTTLが長いままになっている。** クライアントが数時間古いアドレスを保持し続けます。事前にTTLを短くしてください。
- **NTPを設定していないデバイスがある。** 認証が失敗し、ログの突合ができなくなります。すべての機器を同じ時刻源に向けてください。
- **不正DHCPサーバーの存在。** 持ち込まれた家庭用ルーターなどが誤ったアドレスを配布します。スイッチでDHCPスヌーピングを有効にしてください。
:::

:::exam-lens DHCPリレー、DNSレコード種別、IPv6割当を診断する
- DHCPスコープ、除外、予約、リース期間、オプション、リレーを設定できるようになること。
- SLAAC、ステートレスおよびステートフルDHCPv6、リンクローカルアドレスについて説明できること。
- DNSレコードの種類、ゾーンの種類、DNSセキュリティオプション（DNSSEC、DoH、DoT）を選択できること。
- NTP、stratumレベル、時刻同期が重要である理由を説明できること。
- APIPAアドレスや名前解決の失敗などの症状を識別できること。

主なポイント:

- DHCPはDORAの仕組みでIPv4設定を配布し、リレーエージェントがルーターを越えて要求を転送します。
- IPv6ホストはSLAAC、ステートレスDHCPv6、またはステートフルDHCPv6を使用します。
- DNSレコードは名前とアドレスやサービスを対応付け、ゾーン、TTL、DNSSECが動作と信頼性を制御します。
- NTPは認証、ログ、証明書のために時刻を一致させます。
- 導入初日の問題の多くは、リレー、DNSレコード、または時刻源の設定漏れが原因です。
:::
