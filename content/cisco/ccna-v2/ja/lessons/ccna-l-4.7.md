---
id: ccna-l-4.7
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-4.7]
lang: ja
title: "レイヤー 2 のセキュリティ: DHCP スヌーピング、ダイナミック ARP インスペクション、ストーム コントロール、RA ガード、ポート セキュリティ"
summary: "不正な DHCP サーバー、ARP スプーフィング、ブロードキャスト ストーム、不正な IPv6 ルーター、許可されていない機器を防ぐスイッチ機能、それらの相互依存関係、違反の検証と復旧の方法を扱います。"
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.juniper.net/documentation/us/en/software/junos/security-services/topics/concept/port-security-dhcp-snooping.html
    title: "DHCP snooping (Juniper documentation, vendor-neutral concepts)"
    checked: 2026-11-25
    expect: ["DHCP snooping"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/security-services/topics/example/port-security-protect-from-arp-spoofing.html
    title: "Protecting against ARP spoofing (Juniper documentation)"
    checked: 2026-11-25
    expect: ["ARP"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/security-services/topics/concept/rate-limiting-storm-control-understanding.html
    title: "Understanding storm control (Juniper documentation)"
    checked: 2026-11-25
    expect: ["storm control"]
  - url: https://www.rfc-editor.org/rfc/rfc6105
    title: "RFC 6105, IPv6 Router Advertisement Guard (IETF)"
    checked: 2026-11-25
    expect: ["Router Advertisement Guard"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/security-services/topics/concept/port-security-mac-limiting-and-mac-move-limiting.html
    title: "MAC limiting (Juniper documentation, the equivalent of port security)"
    checked: 2026-11-25
    expect: ["MAC limiting"]
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-15/configuration_guide/ip/b_1715_ip_9300_cg/configuring_dhcp.html
    title: "IP Addressing Services Configuration Guide, Cisco IOS XE 17.15.x (Catalyst 9300 Switches), Configuring DHCP (Cisco)"
    checked: 2026-12-25
    expect: ["DHCP Snooping", "trusted interfaces", "DHCP snooping binding database"]
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-13/configuration_guide/sec/b_1713_sec_9300_cg/configuring_dynamic_arp_inspection.html
    title: "Security Configuration Guide, Cisco IOS XE 17.13.x (Catalyst 9300 Switches), Configuring Dynamic ARP Inspection (Cisco)"
    checked: 2026-12-25
    expect: ["Configuring Dynamic ARP Inspection", "DHCP snooping binding database", "IP-to-MAC address bindings"]
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-15/configuration_guide/sec/b_1715_sec_9300_cg/configuring_port_based_traffic_control.html
    title: "Security Configuration Guide, Cisco IOS XE 17.15.x (Catalyst 9300 Switches), Port-Based Traffic Control (Cisco)"
    checked: 2026-12-25
    expect: ["Port-Based Traffic Control", "Storm Control", "threshold level"]
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-15/configuration_guide/sec/b_1715_sec_9300_cg/configuring_ipv6_first_hop_security.html
    title: "Security Configuration Guide, Cisco IOS XE 17.15.x (Catalyst 9300 Switches), Configuring IPv6 First Hop Security (Cisco)"
    checked: 2026-12-25
    expect: ["IPv6 Router Advertisement Guard", "block or reject unwanted or rogue Router Advertisement", "the RA is dropped"]
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-15/configuration_guide/sec/b_1715_sec_9300_cg/port_security.html
    title: "Security Configuration Guide, Cisco IOS XE 17.15.x (Catalyst 9300 Switches), Port Security (Cisco)"
    checked: 2026-12-25
    expect: ["Port Security", "restrict input to an interface by limiting and identifying MAC addresses"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 学内 network の security 強化: 5 種の Layer 2 attack を依存関係の順に防ぐ
ある大学では、1 か月のあいだにネットワーク チームが 5 件のインシデントに対応しました。学生の自宅のルーターを寮のポートに接続したところ、誤ったアドレスを配布し、フロア全体がアクセスを失いました。誰かがラボで ARP スプーフィング ツールを実行し、ほかの学生のトラフィックを盗み見ようとしました。机の下でケーブルがループし、建物全体がブロードキャストで溢れました。図書館のノートパソコンは、不正な IPv6 ルーターを取り込み、そのルーターにトラフィックを送っていました。講義室のポートには、未知の機器が現れました。セキュリティ マネージャーは、5 件すべてを防ぐ 1 つの変更計画を求めています。依存関係を壊さないよう、各機能は正しい順序で適用しなければなりません。
:::

## Layer 2 attack と switch defense の対応

### レイヤー 2 に独自の保護が必要な理由

スイッチは、既定ではホストが送ってくるものを信頼します。アクセス ポートに接続されたどの機器も、DHCP 要求に応答し、ARP 応答を送り、IPv6 ルーターとして自分を広告し、VLAN をフラッディングできます。レイヤー 3 のファイアウォールや ACL は、これらの問題を見ることができません。トラフィックが VLAN から出ることがないためです。各攻撃には、それを止めるスイッチ機能があります。

| 攻撃または障害 | 機能 |
|---|---|
| 不正な DHCP サーバー | DHCP スヌーピング |
| ARP スプーフィング (中間者攻撃) | ダイナミック ARP インスペクション |
| ブロードキャストまたはマルチキャストのストーム | ストーム コントロール |
| 不正な IPv6 ルーター アドバタイズメント | RA ガード |
| ポートに接続された未知の機器、または多すぎる機器 | ポート セキュリティ |

### DHCP スヌーピング

DHCP スヌーピングは、ポートを **信頼** ポートと **非信頼** ポートに分けます。信頼ポートは本物の DHCP サーバーやアップリンクに向かうポートです。非信頼ポートは、それ以外のすべてのポートです。非信頼ポートに到着した Offer や Ack などの DHCP サーバー メッセージは破棄されます。スヌーピングは、各クライアントの MAC アドレス、IP アドレス、VLAN、ポート、リース時間を記録する **バインディング テーブル** も作成します。ほかの機能はこのテーブルを使います。非信頼ポートにレート制限を設定すると、クライアントが DHCP 要求をフラッディングすることを防げます。

既定では、スヌーピングを有効にした Cisco スイッチは、クライアントの要求に DHCP オプション 82 を挿入します。一部の DHCP サーバーは、非信頼のリレーからオプション 82 付きで届いた要求を破棄します。スヌーピングを有効にした後にクライアントがアドレスを取得できなくなった場合、よくある対処法は `no ip dhcp snooping information option` です。

### ダイナミック ARP インスペクション

**ダイナミック ARP インスペクション (DAI)** は、非信頼ポートで ARP パケットを検査します。DHCP スヌーピングのバインディング テーブルにない IP と MAC の組を主張する ARP 応答は破棄されます。そのため DAI は、DHCP スヌーピングに依存します。固定アドレスのホストには ARP ACL が必要です。必要な ACL がないと、そのホストはブロックされます。ほかのスイッチやルーターに向かうアップリンクは、信頼として設定します。非信頼ポートには既定の ARP レート制限もあり、超過したポートは err-disable になります。

### ストーム コントロール

ストーム コントロールは、ポート上のブロードキャスト、マルチキャスト、未知のユニキャストのトラフィックを測定します。帯域幅の割合またはパケット レートで指定したしきい値を超えると、スイッチは残りの間隔のあいだ超過分を破棄します。`storm-control action shutdown` を設定すると、ポートは err-disable になります。`action trap` を設定すると、SNMP トラップも送信されます。

### RA ガード

IPv6 ホストは、既定ゲートウェイとプレフィックスを **ルーター アドバタイズメント** から学習します。誤ったアドバタイズメントを送る機器は、VLAN 内のすべてのユーザーにとって不正なルーターになります。**RA ガード** は、ホストに面したポートのアドバタイズメントをブロックし、本物のルーターに向かうポートでのみ許可します。

### ポート セキュリティ

ポート セキュリティは、アクセス ポートを使用できる MAC アドレスの種類と数を制限します。アドレスは、静的に設定することも、動的に学習させることも、**スティッキー** にすることもできます。スティッキーは、学習したアドレスを実行中のコンフィギュレーションに書き込みます。

| 違反モード | 違反した MAC からのトラフィック | ログとカウンター | ポートの状態 |
|---|---|---|---|
| **Protect** | 破棄される | なし | 稼働を続ける |
| **Restrict** | 破棄される | あり | 稼働を続ける |
| **Shutdown** (既定) | 破棄される | あり | err-disable になる |

### これらの機能を支える基本的な対策

上記の機能は、単純なアクセス ポートの基本対策の上に置いたときに最もよく働きます。使われていないポートはシャットダウンして未使用の VLAN に入れ、空いている壁のジャックに差し込まれたケーブルがアクセスを得られないようにします。ホスト ポートは `switchport mode access` に設定し、`switchport nonegotiate` を使って、DTP を話す機器との間でトランクを形成しないようにします。VLAN 1 はユーザーに使わず、トランクのネイティブ VLAN はホストを運ばない VLAN に設定します。これらの手順はコストがかからず、簡単に狙える攻撃経路を多くふさぎます。

## access switch の防御設定と復旧

変更計画では、依存関係の順序で機能を適用します。まず DHCP スヌーピング、次に DAI、そのほかの機能の順です。



ポート セキュリティでは、ポートが静的なアクセス (またはトランク) ポートである必要があります。そのため `switchport mode access` を最初に設定します。

### 検証



VLAN で DAI を有効にする前に、バインディング テーブルに各クライアントが載っている必要があります。チームは、DAI をすべての場所で有効にする前に、パイロット スイッチで 1 日かけて確認します。こうすると、リースの長いクライアントが先に学習されます。

### ポートの復旧

ポート セキュリティ、DAI のレート制限、またはストーム コントロールによってシャットダウンされたポートは、err-disabled と表示されます。原因を取り除いた後、エンジニアはインターフェイスで `shutdown` と `no shutdown` を入力するか、その原因に対して `errdisable recovery cause` を設定して自動復旧を有効にします。

:::predict DHCP Snooping が enabled なのに DAI が正規 host ARP を drop します。最初にどの依存関係を調べますか？
Snooping binding table が正しく学習されているか、DHCP server 側 uplink が trusted か、client VLAN が snooping 対象かを確認します。DAI は binding を使って ARP sender の IP/MAC を検証します。
:::

:::warning Layer 2 security の配置と復旧
- trusted は DHCP server/DHCP relay 側 uplink のみに設定し、client port は untrusted のままにします。
- DAI を有効にする VLAN で DHCP Snooping binding を準備します。static address の host は必要に応じて ARP ACL を用意します。
- storm control は broadcast/multicast/unknown unicast の rate を制限しますが、正しい閾値を確認し、正常 traffic を落とさないようにします。
- RA Guard は user access edge で rogue IPv6 Router Advertisement を抑止します。port-security violation は設定した restrict/protect/shutdown mode に応じて調査します。
- err-disabled port を復旧する前に、rogue device や loop の原因を取り除きます。
:::

:::exam-lens CCNA 200-301 v2.0 objective 4.7 Layer 2 security
- DHCP Snooping、DAI、storm control、RA Guard、port security が防ぐ攻撃を対応させます。
- trusted/untrusted port と snooping binding の DAI 依存関係を説明します。
- violation counter、err-disabled state、safe recovery を確認します。
:::

## IOS XE の設定例と診断出力

```oca-lab
{
  "id": "ccna-l-4-7-l2sec-cli",
  "type": "terminal",
  "title": "SW-DORM の DHCP Snooping、DAI、Port Security を監査",
  "prompt": "SW-DORM#",
  "welcome": "SW-DORM access switch の Layer 2 security を確認します。DHCP Snooping、DAI、port security の状態と違反 counter を調べてください。",
  "trademark": "Simulated Cisco IOS XE CLI exercise. Cisco, Catalyst, IOS XE, and CCNA are registered trademarks of Cisco Systems, Inc. OpenCert Academy is not affiliated with or endorsed by Cisco Systems, Inc.",
  "commands": {
    "show ip dhcp snooping": "Switch DHCP snooping is enabled\nDHCP snooping is configured on following VLANs: 10,20\nInsertion of option 82 is disabled\nInterface                  Trusted    Allow option    Rate limit (pps)\n-----------------------    -------    ------------    ----------------\nTenGigabitEthernet1/1/1    yes        yes             unlimited\nGigabitEthernet1/0/20      no         no              10",
    "show ip dhcp snooping binding": "MacAddress          IpAddress        Lease(sec)  Type           VLAN  Interface\n------------------  ---------------  ----------  -------------  ----  --------------------\n00:50:56:AA:10:20   10.10.0.45       84210       dhcp-snooping  10    GigabitEthernet1/0/20\n00:50:56:BB:20:31   10.20.0.88       83900       dhcp-snooping  20    GigabitEthernet1/0/21",
    "show ip arp inspection statistics": "Vlan      Forwarded        Dropped     DHCP Drops      ACL Drops\n----      ---------        -------     ----------      ---------\n10             1420             17             17              0\n20              984              0              0              0",
    "show port-security interface Gi1/0/20": "Port Security              : Enabled\nPort Status                : Secure-up\nViolation Mode             : Restrict\nAging Time                 : 0 mins\nMaximum MAC Addresses      : 2\nTotal MAC Addresses        : 1\nSticky MAC Addresses       : 1\nSecurity Violation Count   : 3",
    "show port-security interface GigabitEthernet1/0/20": "Port Security              : Enabled\nPort Status                : Secure-up\nViolation Mode             : Restrict\nAging Time                 : 0 mins\nMaximum MAC Addresses      : 2\nTotal MAC Addresses        : 1\nSticky MAC Addresses       : 1\nSecurity Violation Count   : 3"
  },
  "tasks": [
    {
      "prompt": "show ip dhcp snooping で VLAN、Option 82、trusted uplink Te1/1/1 を確認",
      "accept": [
        "^show\\s+ip\\s+dhcp\\s+snooping$"
      ],
      "hint": "show ip dhcp snooping を実行",
      "success": "VLAN 10,20 で snooping 有効、Option 82 無効、Te1/1/1 は Trusted=yes、host port は untrusted、rate limit は 10 pps です。"
    },
    {
      "prompt": "show ip dhcp snooping binding で DAI が参照する IP-to-MAC lease を確認",
      "accept": [
        "^show\\s+ip\\s+dhcp\\s+snooping\\s+binding$"
      ],
      "hint": "show ip dhcp snooping binding を実行",
      "success": "VLAN 10 (Gi1/0/20) と VLAN 20 (Gi1/0/21) の有効な snooping binding を確認しました。"
    },
    {
      "prompt": "show ip arp inspection statistics で forged ARP の drop を確認",
      "accept": [
        "^show\\s+ip\\s+arp\\s+inspection\\s+statistics$"
      ],
      "hint": "show ip arp inspection statistics を実行",
      "success": "DAI は DHCP binding 検証で spoofed ARP 17 件を遮断し、有効な ARP 1,420 件を転送しました。"
    }
  ]
}
```

```text
! 1. DHCP Snooping (enable FIRST + trust uplink + disable Option 82 on L2 access)
ip dhcp snooping
ip dhcp snooping vlan 10,20
no ip dhcp snooping information option
interface TenGigabitEthernet1/1/1
 ip dhcp snooping trust
interface range GigabitEthernet1/0/1 - 48
 ip dhcp snooping limit rate 10

! 2. Dynamic ARP Inspection (depends on snooping bindings + trust uplink)
ip arp inspection vlan 10,20
interface TenGigabitEthernet1/1/1
 ip arp inspection trust

! 3. Storm Control & IPv6 RA Guard on host-facing ports ONLY
ipv6 nd raguard policy HOSTS
 device-role host
interface range GigabitEthernet1/0/1 - 48
 storm-control broadcast level 5.00
 storm-control action trap
 ipv6 nd raguard attach-policy HOSTS

! 4. Port Security (requires static switchport mode access first!)
interface GigabitEthernet1/0/20
 switchport mode access
 switchport port-security
 switchport port-security maximum 2
 switchport port-security mac-address sticky
 switchport port-security violation restrict
```
