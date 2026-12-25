---
id: ccna-l-2.4
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.4]
lang: ja
title: "Show commands and device logs: reading interface, ARP, MAC, routing and logging output"
summary: "A working set of show commands for Layer 2 and Layer 3 troubleshooting, how to read the log buffer, and the order that finds a fault quickly."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://www.rfc-editor.org/rfc/rfc5424
    title: "RFC 5424, The Syslog Protocol"
    checked: 2026-11-23
    expect: ["syslog"]
  - url: https://www.rfc-editor.org/rfc/rfc826
    title: "RFC 826, An Ethernet Address Resolution Protocol"
    checked: 2026-11-23
    expect: ["Address Resolution"]
  - url: https://standards.ieee.org/ieee/802.3/10422/
    title: "IEEE 802.3, Standard for Ethernet"
    checked: 2026-11-23
    expect: ["Ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 08:40 の朝の障害: 夜間変更チケットがないのに財務 PC がオフライン
08:40、財務アナリストが ERP server に接続できません。夜間の保守 ticket はありません。SSH セッション 1 つ、取引開始まで 10 分という状況で、物理ジャック、MAC table、ARP cache、routing table、夜間の保護機能のどこで障害が起きたか、段階的な `show` コマンドと Cisco syslog で証明します。
:::

## レイヤー別 IOS XE `show` コマンドと pipe filter

| 調査レイヤー | 主な IOS XE コマンド | 確認できること |
|---|---|---|
| **L1 物理/状態** | `show interfaces status`、`show interfaces <id>`、`show interfaces status err-disabled` | link state、速度/duplex、error counter、停止理由 |
| **L2 VLAN/trunk/STP** | `show vlan brief`、`show interfaces trunk`、`show spanning-tree vlan <id>` | VLAN の存在、許可 trunk、STP root/blocked port |
| **L2 MAC 学習** | `show mac address-table [interface <id> \| address <mac>]` | host MAC の学習ポート、MAC flapping |
| **L2/L3 ARP** | `show ip arp [<ip> \| vlan <id>]` | gateway が host IP と MAC を解決したか |
| **L3 routing/neighbor** | `show ip interface brief`、`show ip route [<ip>]`、`show cdp/lldp neighbors`、`show ip ospf neighbor` | SVI/routed port、最長一致 route、protocol adjacency |
| **Control plane/log** | `show logging`、`show processes cpu sorted`、`show running-config \| section ...` | 夜間の状態変更、err-disable、設定変更、CPU spike |

IOS pipe modifier: `| include <regex>` は一致行、`| exclude <regex>` は除外、`| begin <regex>` は一致行から後、`| section <regex>` は設定 stanza 全体を表示します。例: `show interfaces | include line protocol|CRC`、`show ip interface brief | exclude unassigned`、`show running-config | section router ospf`。

## Cisco IOS XE syslog の構造

```text
*Nov 23 03:12:45.221: %PM-4-ERR_DISABLE: bpduguard error detected on Gi1/0/14, putting Gi1/0/14 in err-disable state
```

syslog は **`Timestamp : %FACILITY-SEVERITY-MNEMONIC: Message text`** の形です。Facility (`PM`、`LINK`、`SPANTREE`、`SW_MATM`、`OSPF`、`SYS`) は IOS subsystem、severity (`0`〜`7`) は緊急度で、数値が小さいほど重大です。`0` Emergencies、`1` Alerts、`2` Critical、`3` Errors、`4` Warnings、`5` Notifications、`6` Informational、`7` Debugging です。Mnemonic はイベントの略称です。`%SW_MATM-4-MACFLAP_NOTIF` は L2 loop/MAC flapping、`%SYS-5-CONFIG_I` はユーザー名付き設定変更、`%SPANTREE-2-BLOCK_BPDUGUARD` は BPDU Guard による port shutdown を示します。

事前に NTP (`ntp server 10.10.10.1`) を同期し、日時とミリ秒 (`service timestamps log datetime msec`)、ローカル buffer (`logging buffered 32768 informational`)、中央 collector (`logging host 10.10.10.60`、`logging trap informational`) を設定します。SSH でライブ alert を見るときは `terminal monitor`、終了時は `terminal no monitor` を使います。

## `SW-FIN#` で財務ポート `Gi1/0/14` を調査する

```oca-lab
{
  "id": "ccna-l-2-4-show-triage-cli",
  "type": "terminal",
  "title": "SW-FIN の Gi1/0/14 を段階的に調査する",
  "prompt": "SW-FIN#",
  "welcome": "Catalyst 9200 アクセススイッチ SW-FIN（ラボコンソール）\nチケット：08:40、経理部の Gi1/0/14 に接続した端末から ERP に到達できません。変更申請はありません。\n使用できるコマンド：show interfaces status, show interfaces status err-disabled, show logging, show mac address-table interface Gi1/0/14",
  "trademark": "Simulated Cisco IOS XE CLI exercise. Cisco, Catalyst, IOS XE, and CCNA are registered trademarks of Cisco Systems, Inc. OpenCert Academy is not affiliated with or endorsed by Cisco Systems, Inc.",
  "commands": {
    "show interfaces status": "Port      Name           Status       Vlan       Duplex  Speed Type\nGi1/0/13  fin-desk-13    connected    40         a-full a-1000 10/100/1000BaseTX\nGi1/0/14  fin-desk-14    err-disabled 40         auto   auto   10/100/1000BaseTX\nGi1/0/15  fin-desk-15    connected    40         a-full a-1000 10/100/1000BaseTX",
    "show interfaces status err-disabled": "Port      Name           Status       Reason               Err-disabled Vlans\nGi1/0/14  fin-desk-14    err-disabled bpduguard            40",
    "show logging": "Syslog logging: enabled (0 messages dropped)\nLog Buffer (32768 bytes):\nNov 23 03:12:44.980: %SPANTREE-2-BLOCK_BPDUGUARD: Received BPDU on port Gi1/0/14 with BPDU Guard enabled. Disabling port.\nNov 23 03:12:45.221: %PM-4-ERR_DISABLE: bpduguard error detected on Gi1/0/14, putting Gi1/0/14 in err-disable state",
    "show mac address-table interface Gi1/0/14": "          Mac Address Table\n-------------------------------------------\nVlan    Mac Address       Type        Ports\n----    -----------       --------    -----\n(no dynamic MAC addresses currently learned on Gi1/0/14)",
    "show int status": "Port      Name           Status       Vlan       Duplex  Speed Type\nGi1/0/13  fin-desk-13    connected    40         a-full a-1000 10/100/1000BaseTX\nGi1/0/14  fin-desk-14    err-disabled 40         auto   auto   10/100/1000BaseTX\nGi1/0/15  fin-desk-15    connected    40         a-full a-1000 10/100/1000BaseTX",
    "show int status err-disabled": "Port      Name           Status       Reason               Err-disabled Vlans\nGi1/0/14  fin-desk-14    err-disabled bpduguard            40"
  },
  "tasks": [
    {
      "prompt": "show interfaces status で Gi1/0/14 の状態、VLAN、速度を確認します。",
      "accept": [
        "^show\\s+int(erfaces)?\\s+status$"
      ],
      "hint": "実行: show interfaces status",
      "success": "Gi1/0/14 は VLAN 40 で err-disabled です。両隣の Gi1/0/13 と Gi1/0/15 は接続中です。"
    },
    {
      "prompt": "show interfaces status err-disabled でポートが停止した原因を確認してください。",
      "accept": [
        "^show\\s+int(erfaces)?\\s+status\\s+err-disabled$"
      ],
      "hint": "実行: show interfaces status err-disabled",
      "success": "VLAN 40 の Gi1/0/14 では、Reason 欄に bpduguard と表示されています。"
    },
    {
      "prompt": "show logging で BPDU Guard が作動した時刻と原因を特定してください。",
      "accept": [
        "^show\\s+logging$"
      ],
      "hint": "実行: show logging",
      "success": "03:12:44 に Gi1/0/14 で BPDU を受信しました。%SPANTREE-2-BLOCK_BPDUGUARD と %PM-4-ERR_DISABLE の記録から、BPDU Guard によるポート停止を確認できます。"
    }
  ]
}
```

## err-disabled の安全な復旧と end-to-end 検証

jack 14 から不正な desk switch を物理的に取り外してから interface を bounce し `err-disabled` を解除します。ポリシー上可能なら `errdisable recovery cause bpduguard` で timer recovery を設定します。MAC `0050.b6a1.0e14` が access switch の MAC table と distribution gateway の ARP table の両方にあれば L1/L2 は正常です。それでも ERP が失敗するなら `show ip route <erp-ip>` と SVI ACL を調べます。busy production で raw `debug` は CPU を 100% にする恐れがあります。`show` を優先し、制御した debug は `undebug all` で終えます。

```text
SW-FIN(config)# interface GigabitEthernet1/0/14
SW-FIN(config-if)# shutdown
SW-FIN(config-if)# no shutdown
SW-FIN# show mac address-table interface Gi1/0/14
40      0050.b6a1.0e14    DYNAMIC     Gi1/0/14

DS1# show ip arp 10.40.0.114
Internet  10.40.0.114        2   0050.b6a1.0e14  ARPA   Vlan40
```

### interface error counter と CPU/control plane

`show interfaces status` が `connected` でも遅延や drop があるなら `show interfaces GigabitEthernet1/0/14` を読みます。増加する `CRC`/`input errors` と `runts`/`giants` は patch cord、SFP/fiber、transceiver など L1 の問題です。100 Mbps copper の `late collisions` は duplex mismatch を示します。`output drops` は queue congestion、`reliability 255/255` と error 0 は物理ケーブルを疑いにくい状態です。`show processes cpu sorted` で broadcast storm/STP recalculation が routing protocol を飢えさせていないか確認します。`show logging | include CONFIG_I|LINK-3-UPDOWN` は設定変更や uplink flapping の確認に使えます。

`logging buffered 32768 informational` は severity 0〜6 を RAM に保存し、`logging trap warnings` は remote syslog に 0〜4 を送ります。`logging trap errors` (severity 3) では `%LINK-5-CHANGED`、`%LINEPROTO-5-UPDOWN`、`%SYS-5-CONFIG_I` が中央 server に届かず、監査に欠落が生じます。

### 変更確認と試験の判断

復旧を宣言する前に `show interfaces Gi1/0/14 status` が VLAN 40、`connected`、`a-full`/`a-1000` を示すこと、MAC table に workstation の `DYNAMIC` MAC があること、`DS1# show ip arp 10.40.0.114` が同じ MAC を解決すること、port recovery 後に `%PM-4-ERR_DISABLE` が再発していないことを確認します。試験では、証拠保存前の `clear counters`/log、loop 原因を外す前の bounce、production core での広範な `debug ip packet` を避けます。

`Nov 23 09:04:11.004: %SW_MATM-4-MACFLAP_NOTIF: Host 0050.56a1.1122 in vlan 20 is flapping between port Gi1/0/3 and port Gi1/0/19`

:::predict この syslog を解析してください。どの subsystem、severity、障害ですか？
Facility は **`SW_MATM`**、severity は **`4` (Warning)**、mnemonic は **`MACFLAP_NOTIF`** です。同じ MAC が 2 つの switch port 間で交互に学習されています。典型的には **レイヤ2 switching loop** (または誤った NIC team/重複 MAC) です。
:::

:::warning IOS XE troubleshooting/logging でよくある誤り
- `clear logging`/`clear counters` を証拠保存前に実行する: 原因調査の記録を消します。
- 根本原因を直す前に `err-disabled` port を bounce する: 保護機能が再び停止します。
- production core で詳細な `debug` を有効にする: `show` と pipe filter を優先します。
- `show running-config` を運用状態の証明にする: config は意図で、各 `show` の運用状態を別に確認します。
- `service timestamps log datetime msec` を無効にする: uptime timestamp は複数機器の時刻相関に使えません。
:::

### 08:40 の調査を再現可能な記録にする

最初に実施するのは、障害の範囲と発生時刻の固定です。財務 VLAN 40 の端末 1 台だけか、同じ access switch の複数端末か、他 VLAN の利用者にも影響しているかを確認します。問い合わせ ticket の時刻と、switch の `show clock`、syslog server の受信時刻を照合し、ログの時計がずれていないかを記録します。`show logging` で buffer の先頭と末尾、severity filter、logging source-interface、送信先を見れば、必要なイベントが保存されているか判断できます。変更の証拠がなければ、担当者名や変更時刻を推測せず、`%SYS-5-CONFIG_I` の有無と config archive、AAA accounting を確認します。

障害の切り分けは、端末の物理 link と interface counter から始めます。`connected` は carrier を示すだけで、正しい VLAN や上位経路を保証しません。access port の operational mode と VLAN、switchport の voice/data VLAN、STP の forwarding state を別々に確認します。端末 MAC が見つからない場合は、端末の送信が届いていないか、port が err-disabled か、VLAN が誤っている可能性があります。MAC が別 port に現れるときは、単純なケーブル断より loop や二重接続を疑います。

MAC table に端末が見えて ARP がない場合、同一 VLAN の端末から gateway への ARP request/reply を確認します。ARP entry が incomplete なら、SVI の状態、VLAN の存在、trunk の許可 VLAN、duplicate IP、ACL や port security の記録を確認します。ARP が正しく解決した後で初めて routing table、次 hop、SVI ACL を調べます。これにより L1 の問題を route の問題と取り違えずに済みます。各確認の出力、実行時刻、機器名を ticket に添付し、値が変化したものと正常な観測を区別して引き継ぎます。

:::exam-lens CCNA 200-301 v2.0 試験範囲 2.4 show コマンドとログの確認
- port 状態、err-disable、VLAN、MAC、ARP、route、CPU/memory に合う `show` と `include`、`exclude`、`begin`、`section` を選びます。
- `%FACILITY-SEVERITY-MNEMONIC` と severity 0〜7、`MACFLAP_NOTIF`、`ERR_DISABLE`、`BLOCK_BPDUGUARD`、`CONFIG_I` を読み、NTP/日時付き logging/`terminal monitor` を設定します。
- L1 -> MAC -> ARP -> Route -> ACL の順に調べ、err-disabled port を reset する前に根本原因を直します。
:::
