---
id: ccna-l-2.2
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.2]
lang: ja
title: "ホスト向けエッジポート: access VLAN、voice VLAN、PoE、ポート設定"
summary: "デスクトップ、プリンター、IP 電話向けのアクセスポートを、voice VLAN、PortFast、Power over Ethernet とともに設定します。"
origin: ai-draft
sources:
  - url: https://www.cisco.com/c/en/us/products/collateral/switches/catalyst-9200-series-switches/catalyst-9200cx-architecture-wp.html
    title: "Catalyst 9200CX Architecture White Paper, Table 1 (Cisco)"
    checked: 2026-12-25
    expect: ["Host PSE Power", "71.3"]
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.3bt/6749/
    title: "IEEE 802.3bt, Power over Ethernet"
    checked: 2026-11-23
    expect: ["Power"]
  - url: https://standards.ieee.org/ieee/802.1Q/10323/
    title: "IEEE 802.1Q, Bridges and Bridged Networks"
    checked: 2026-11-23
    expect: ["Bridges and Bridged Networks"]
  - url: https://standards.ieee.org/ieee/802.1AB/6047/
    title: "IEEE 802.1AB, Station and Media Access Control Connectivity Discovery"
    checked: 2026-11-23
    expect: ["Station and Media Access Control Connectivity Discovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 3 階の導入: IP 電話と PC が連なる 40 台のデスク、PoE 予算の制限
新しい 40 台の従業員用ワークステーションでは、PC を Cisco IP Phone の背面ポートに接続し、電話から 1 本のケーブルでアクセススイッチ `SW-F3` に接続します。音声トラフィックは QoS とセキュリティのため PC のブロードキャストから分離します。電話にはスイッチから PoE を供給しますが、電源予算を超えてはいけません。壁のジャックに不正な小型スイッチが接続されても、Spanning Tree ループを起こさないようにします。
:::

## Standard access port の保護と voice VLAN の設定

### アクセスポート

**アクセスポート**は、1 つの VLAN をタグなしで運びます。ホスト向けのポートの設定コマンドは短いです。

- `switchport mode access` で、ポートをアクセスポートにし、トランクのネゴシエーションをオフにします。
- `switchport access vlan <id>` で、データ VLAN に配置します。
- `spanning-tree portfast` で、その背後にあるのはホストだけなので、ポートがすぐに転送を始められるようにします。
- `spanning-tree bpduguard enable` で、スイッチが接続された場合にポートをシャットダウンします。

`switchport access vlan` がないと、ポートは VLAN 1 のままです。

### 音声 VLAN

スイッチを内蔵した IP 電話には、背後に PC があります。スイッチのポートは電話に接続され、PC は電話に接続されます。電話は自身のトラフィックを**音声 VLAN** で**タグ付き**で送り、PC のトラフィックはアクセス (データ) VLAN で**タグなし**で通します。

`switchport voice vlan <id>` でこれを設定します。スイッチは、CDP または LLDP-MED を通じて、音声 VLAN の番号を電話に伝えます。ポートは引き続きアクセスポートとして扱われますが、2 つの VLAN を運びます。データはタグなし、音声はタグ付きです。

音声とデータを分ける理由は 3 つあります。QoS が音声をマークして優先できること、セキュリティポリシーが異なること、PC からのブロードキャストトラフィックが電話に届かないようにできることです。

### Power over Ethernet

PoE は、銅線のペアで電力を供給します。スイッチは**電源供給機器 (PSE)** であり、電話や AP は**受電機器 (PD)** です。

| 規格 | 一般的な名称 | ポートあたりの PSE 電力 | 機器での電力 (概算) |
|---|---|---|---|
| IEEE 802.3af | PoE | 15.4 W | 12.95 W |
| IEEE 802.3at | PoE+ | 30 W | 25.5 W |
| IEEE 802.3bt Type 3, Class 6 | PoE++ | 60 W | 51 W |
| IEEE 802.3bt Type 4, Class 8 | PoE++ | 90 W | 71.3 W |

スイッチは PD を検出し、必要な電力量を分類します。機器は、ハードウェアによって分類されることもあれば、CDP や LLDP-MED の電力ネゴシエーションによって分類されることもあります。スイッチには、合計の**電力予算**があります。すべてのポートが最大値を要求すると、予算が尽き、最後の機器には電力が供給されなくなります。

コマンド: `power inline auto` (既定で、検出して給電)、`power inline never` (給電しない)、`power inline static max <milliwatts>` (固定量を確保)、`power inline police` (割り当てられた量に消費を制限)。

### エッジでのポートチャネルと LACP

複数のリンク、または冗長性のあるリンクを必要とするホストもあります。サーバ、ストレージアプライアンス、ハイパーバイザのホストなどです。これらは LACP バンドル (前のレッスン) で接続します。スイッチポートは、同一の VLAN 設定を持つ `channel-group` に入ります。

## `SW-F3` の 40 デスクポートを設定して検証する

次の設定を `SW-F3` の 40 デスクポートに適用します。

```text
SW-F3(config)# vlan 30
SW-F3(config-vlan)# name DATA-F3
SW-F3(config-vlan)# vlan 130
SW-F3(config-vlan)# name VOICE-F3
SW-F3(config-vlan)# exit
SW-F3(config)# interface range GigabitEthernet1/0/1 - 40
SW-F3(config-if-range)# description DESK-PHONE-PC
SW-F3(config-if-range)# switchport mode access
SW-F3(config-if-range)# switchport access vlan 30
SW-F3(config-if-range)# switchport voice vlan 130
SW-F3(config-if-range)# spanning-tree portfast
SW-F3(config-if-range)# spanning-tree bpduguard enable
SW-F3(config-if-range)# power inline auto
```

VLAN の所属と PoE 予算を確認します。

```text
SW-F3# show interfaces GigabitEthernet1/0/1 switchport
Name: Gi1/0/1
Switchport: Enabled
Administrative Mode: static access
Operational Mode: static access
Access Mode VLAN: 30 (DATA-F3)
Voice VLAN: 130 (VOICE-F3)

SW-F3# show power inline
Available:740.0(w)  Used:132.4(w)  Remaining:607.6(w)

Interface Admin  Oper       Power(Watts)   Device              Class Max
Gi1/0/1   auto   on         6.3            Cisco IP Phone 8851 3     30.0
Gi1/0/2   auto   on         6.3            Cisco IP Phone 8851 3     30.0
Gi1/0/3   auto   off        0.0            n/a                 n/a   30.0
```

`show vlan brief` では、`Operational Mode` が `static access` のままでも `Gi1/0/1` が VLAN 30 と VLAN 130 の両方に表示されます。電話の検出は `show cdp neighbors Gi1/0/1 detail` または `show lldp neighbors Gi1/0/1 detail` でも確認します。

### PoE 割り当て、LLDP-MED ネゴシエーション、予算計算

- **IEEE 802.3af/at/bt の機器分類と CDP/LLDP-MED**: PSE は 48 V DC を給電する前に低電圧で抵抗検出を行い、約 25 kOhm の有効な PD シグネチャを確認します。非 PoE PC の NIC を損傷させないためです。続いて Class 0 から 8 に分類します。Class 3 の電話は起動時、実消費が **6.3 W** でも **15.4 W** を予約する場合があります。CDP または LLDP-MED の電力ネゴシエーション (TLV) 後に要求量 (例: 6.3 W または 7.1 W) へ割り当てを調整し、未使用分を `Remaining` に戻します。
- **48 ポートの PoE 予算**: 740 W 電源を持つ Catalyst では、筐体分の消費を引いた使用可能量を `show power inline` の `Available` で確認します。40 台の Cisco 8851 電話が各 **6.3 W** を使うと合計約 **252 W** です。Wi-Fi 6E の PoE+ AP を 20 台各 **30 W**、または PoE++ を各 **60 W** で追加すると、2 台目 PSU または UPOE+ スイッチがない限り **740 W** を超える場合があります。予算枯渇時は後半または優先度の低いポートが **`off`** (Power denied) となり、`%ILPOWER-3-CONTROLLER_PORT_ERR` が記録されます。
- **デスクポートの音声 QoS trust boundary**: 電話は RTP 音声に **DSCP EF (46)** / **CoS 5** を付けます。一方、信頼されていない PC は大きなダウンロードに高い CoS を付ける可能性があります。`mls qos trust device cisco-phone` または `auto qos voip cisco-phone` を使い、認証された IP 電話の DSCP/CoS は信頼し、タグなし PC トラフィックを best-effort `0` に書き換える場合があります。

### 変更時間帯の確認

新しいデスクジャックでは、`show interfaces Gi1/0/1 switchport` で `Operational Mode: static access`、`Access Mode VLAN: 30`、`Voice VLAN: 130` を確認します。`show power inline` では `Oper: on` と十分な `Remaining` を見ます。`show cdp neighbors Gi1/0/1 detail` または `show lldp neighbors detail` で電話が VLAN 130 の IP を取得したことを確認します。

### 電話が音声 VLAN を知る仕組み

電話は起動すると、アクセス VLAN でタグなしで動作し、CDP または LLDP-MED のフレームを送ります。スイッチは音声 VLAN の ID で応答します。すると電話は音声 VLAN でネットワークスタックを再起動し、タグ付きのフレームを送って、その VLAN で DHCP によりアドレスを要求します。スイッチポートに `switchport voice vlan` がない場合、またはそのポートで隣接機器のプロトコルが無効になっている場合 (`no cdp enable`、`no lldp transmit`)、電話はデータ VLAN にとどまり、誤った DHCP のスコープを得て、登録に失敗します。電話の後ろの PC には影響がないため、ポートを確認するまで障害は不可解に見えます。

音声 VLAN を `dot1p` または `untagged` に設定することもできます。これは、電話に優先度のタグだけを使わせるか、タグを使わせないことを意味します。通常の設計では、実際の音声 VLAN の番号を使います。

### よくある障害

電話には給電されているのに、登録されません。音声 VLAN が設定されていないか、VLAN 130 用の電話の DHCP スコープがありません。PC は動きます。データ VLAN は正常だからです。音声 VLAN については `show interfaces switchport` を確認し、次にその VLAN の DHCP を確認してください (オプション 150、または電話のプロビジョニング用のベンダーオプション)。

:::predict 確認前に診断する: PC は正常なのに、同じジャックの Cisco IP Phone が登録されないのはなぜですか？
PC と電話は `Gi1/0/5` で給電され link up です。PC は `10.30.0.45` を取得して通信できますが、電話は voice IP の `10.130.x.x` ではなく `10.30.0.46` を取得しています。
`Gi1/0/5` の **`switchport voice vlan 130`** が抜けているか、そのポートで **CDP/LLDP** (`no cdp enable` / `no lldp transmit`) が無効になり、電話に VLAN 130 のタグ付けを通知できていません。
:::

:::warning access port、voice VLAN、PoE でよくある誤り
- デスクの IP 電話に `switchport mode trunk` を設定する: access VLAN と voice VLAN を使います。
- BPDU Guard なしで PortFast を有効にする: 不正な小型スイッチが壁ジャックに接続されるとループの危険があります。
- 音声スイッチで CDP/LLDP をグローバル無効にする: Voice VLAN 検出と PoE 電力ネゴシエーションが壊れます。
- 合計 PoE 予算を忘れる: 48 ポートを PoE+ 30 W で使うには **1,440 W** が必要です。電源が **740 W** のみなら後半ポートは `off` (power denied) になります。
- ホストポートを VLAN 1 に残す: データ VLAN を明示的に設定し、未使用ポートは shutdown にします。
:::

:::exam-lens CCNA 200-301 v2.0 objective 2.2 ホスト向けエッジポート
- `switchport mode access`、`switchport access vlan`、`switchport voice vlan`、`spanning-tree portfast`、`spanning-tree bpduguard enable` を設定します。
- データ (untagged) と音声 (802.1Q tagged) を 1 ポートで共有する仕組みと、CDP/LLDP-MED による Voice VLAN ID の通知を説明します。
- PoE 標準 (`802.3af` 15.4 W、`802.3at` 30 W、`802.3bt` Type 3/Class 6 は PSE 60 W / PD 51 W、Type 4/Class 8 は PSE 90 W / PD 71.3 W)、PSE/PD、`power inline` と `show power inline` / `show interfaces switchport` の出力を説明します。
:::
