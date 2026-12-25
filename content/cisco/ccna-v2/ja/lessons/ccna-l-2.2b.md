---
id: ccna-l-2.2b
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.2]
lang: ja
title: "機器の役割に応じたエッジポート設定"
summary: "Local Mode AP、FlexConnect AP、ハイパーバイザー、IoT 機器に適したポートモード、VLAN、保護機能を選びます。"
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.1Q/10323/
    title: "IEEE 802.1Q, Bridges and Bridged Networks"
    checked: 2026-11-23
    expect: ["Bridges and Bridged Networks"]
  - url: https://standards.ieee.org/ieee/802.1AX/6768/
    title: "IEEE 802.1AX, Link Aggregation"
    checked: 2026-11-23
    expect: ["Link Aggregation"]
  - url: https://standards.ieee.org/ieee/802.1AB/6047/
    title: "IEEE 802.1AB, Station and Media Access Control Connectivity Discovery"
    checked: 2026-11-23
    expect: ["Station and Media Access Control Connectivity Discovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 病棟の導入: 1 台のアクセススイッチに 4 種類のエッジ機器
病院の保守時間帯に、Local Mode の軽量 AP、FlexConnect の分岐 AP、臨床 VLAN を 3 つ運ぶ dual-NIC ハイパーバイザ、古い IoT 輸液ポンプ監視機器を接続します。汎用 access port テンプレートを全てに適用すると、FlexConnect の SSID またはハイパーバイザの VM が動かなくなります。IoT を分離しないと、臨床セキュリティポリシーにも違反します。
:::

## Cisco switchport テンプレートを機器の役割に合わせる

### 機器の役割ごとに 1 つのポートの種類

| 機器 | ポートモード | VLAN | 一般的な追加設定 |
|---|---|---|---|
| デスクトップ、プリンタ | アクセス | データ VLAN 1 つ | PortFast、BPDU ガード、ポートセキュリティ |
| 後ろに PC がある IP 電話 | 音声 VLAN を持つアクセス | データと音声 | PortFast、PoE、QoS の信頼 |
| IoT センサー | アクセス | 専用の IoT VLAN | PortFast、小さい上限のポートセキュリティ、ストームコントロール |
| **軽量 AP、ローカルモード** | アクセス | 管理 VLAN 1 つ | PortFast、PoE。ユーザーのトラフィックはコントローラにトンネルされる |
| **軽量 AP、FlexConnect またはスタンドアロン AP** | トランク | 管理 VLAN と SSID の VLAN | PortFast trunk、PoE、ネイティブ VLAN の設定 |
| **ハイパーバイザのホスト** | トランク (多くはポートチャネル) | すべての VM の VLAN | PortFast trunk、LACP、またはハイパーバイザによる負荷分散 |
| **ネットワークアプライアンス** (ファイアウォール、ロードバランサ、コントローラ) | トランクまたはルーテッド。多くは LACP | 設計どおり | 一致する LACP、必要ならジャンボフレーム |

### アクセスポイント

**コントローラ型**の AP は、無線 LAN コントローラに CAPWAP トンネルを構築します。**ローカルモード**では、すべてのクライアントのトラフィックがトンネルを通ってコントローラに届くため、AP が必要とするのは自分自身のための VLAN 1 つだけです。つまりアクセスポートです。クライアントを VLAN に配置するのはコントローラです。**FlexConnect** モード (または複数の SSID を持つスタンドアロン AP) では、クライアントのトラフィックは AP でローカルに交換され、タグが付けられます。そのため、ポートは SSID の VLAN を許可したトランクで、ネイティブ VLAN は AP の管理 VLAN と一致している必要があります。

AP には、DHCP と、コントローラを見つける方法が必要です。DHCP オプション 43、DNS 名、または静的に設定されたアドレスです。

### 仮想化ホスト

ハイパーバイザのホストは、すべての VM の VLAN を運ぶ 1 本以上のアップリンクに接続します (ハイパーバイザのレッスンを参照)。覚えておくべき設定は次のとおりです。

- クラスタ内のすべてのホストに一致する、許可 VLAN リストを持つトランク。
- `spanning-tree portfast trunk`。ポートがすぐに転送を始め、VM のツールがタイムアウトしないようにします。
- ホストが LACP に設定されている場合にのみポートチャネルを使います。そうでなければ、別々のポートを使い、ハイパーバイザに仮想ポート単位で負荷を分散させます。
- 上限の低い MAC アドレス数のポートセキュリティは使わない。ポートはすべての VM を学習するためです。

### ネットワークアプライアンス

ファイアウォール、ロードバランサ、無線コントローラは、多くの場合トランクまたはルーテッドポートを使い、容量のために LACP を使うことも多いです。両側を同じように設定してください。LACP のモード、VLAN リスト、ネイティブ VLAN です。アプライアンスによっては、スイッチポートを 1 つの VLAN のアクセスポートとして求めるもの (管理ポートなど) もあります。モードについては、アプライアンスの設計ガイドを読んでください。

### IoT とプリンタ

IoT 機器は古いことが多く、パッチを当てられず、セキュリティソフトウェアを動かせないことがあります。専用の VLAN に入れ、必要な通信だけを許可するファイアウォールのルールを設定してください。さらに、ポートセキュリティでポート単位の制限を加えます (小さな上限、違反時のモードは restrict または shutdown)。また、ストームコントロールを使い、故障した機器が VLAN にフラッディングするのを止めます。

## `SW-H2` の複数ロール向け Catalyst 設定

次の設定では Local Mode AP、FlexConnect AP、隔離した IoT センサー、ハイパーバイザの uplink を、それぞれの役割に合わせます。

```text
! 1. Local-Mode Lightweight AP (single VLAN via CAPWAP)
SW-H2(config)# interface GigabitEthernet1/0/10
SW-H2(config-if)# description AP-LOCAL-H2-01
SW-H2(config-if)# switchport mode access
SW-H2(config-if)# switchport access vlan 50
SW-H2(config-if)# spanning-tree portfast
SW-H2(config-if)# power inline auto

! 2. FlexConnect AP (trunk with native management VLAN 50 + local SSID VLANs 60,70)
SW-H2(config)# interface GigabitEthernet1/0/11
SW-H2(config-if)# description AP-FLEX-H2-02
SW-H2(config-if)# switchport mode trunk
SW-H2(config-if)# switchport trunk native vlan 50
SW-H2(config-if)# switchport trunk allowed vlan 50,60,70
SW-H2(config-if)# spanning-tree portfast trunk
SW-H2(config-if)# power inline auto

! 3. Isolated IoT Medical Sensor (strict MAC cap + broadcast storm control)
SW-H2(config)# interface GigabitEthernet1/0/12
SW-H2(config-if)# description IOT-PUMP-ROOM-14
SW-H2(config-if)# switchport mode access
SW-H2(config-if)# switchport access vlan 80
SW-H2(config-if)# spanning-tree portfast
SW-H2(config-if)# spanning-tree bpduguard enable
SW-H2(config-if)# switchport port-security
SW-H2(config-if)# switchport port-security maximum 1
SW-H2(config-if)# switchport port-security violation restrict
SW-H2(config-if)# storm-control broadcast level 5.00

! 4. Hypervisor Cluster Host (LACP trunk carrying identical cluster VLANs, NO max-1 MAC cap)
SW-H2(config)# interface range GigabitEthernet1/0/20 - 21
SW-H2(config-if-range)# switchport mode trunk
SW-H2(config-if-range)# switchport trunk allowed vlan 110,120,130
SW-H2(config-if-range)# spanning-tree portfast trunk
SW-H2(config-if-range)# channel-group 5 mode active
```

`show interfaces status` で各ポートの VLAN/状態を確認し、`show port-security interface` で IoT の MAC 上限を確認します。未使用ポートは VLAN 1 に残さず、隔離用 VLAN に割り当てて shutdown します。

```text
SW-H2# show interfaces status
Port      Name              Status       Vlan   Duplex Speed Type
Gi1/0/10  AP-LOCAL-H2-01    connected    50     a-full a-1000 10/100/1000BaseTX
Gi1/0/11  AP-FLEX-H2-02     connected    trunk  a-full a-1000 10/100/1000BaseTX
Gi1/0/12  IOT-PUMP-ROOM-14  connected    80     a-full a-100  10/100/1000BaseTX
Po5       HYP-HOST-3        connected    trunk  a-full a-2000
```

### 新しい AP が WLC に参加できない場合の 4 段階確認

1. **PoE と VLAN**: `show power inline` の `Oper: on` と、管理 VLAN が一致することを確認します。
2. **DHCP lease**: VLAN 50 で AP が IP、mask、gateway を取得したことを確認します。
3. **WLC 到達性**: VLAN 50 と WLC 間の routing、および UDP 5246/5247 (CAPWAP) の firewall rule を検証します。
4. **WLC 検出**: AP 上で DHCP **Option 43**、DNS (`CISCO-CAPWAP-CONTROLLER`)、または静的な WLC IP を確認します。

ここまで確認して初めて、AP image や license を調べます。

### Hypervisor trunk、IoT の分離、未使用ポートの管理

- **Hypervisor NIC teaming と `portfast trunk`**: 20 台の VM を持つ ESXi/KVM ホストは、1 本の物理ポートから 20 個の仮想 MAC を送信します。既定の `maximum 1` で `switchport port-security` を有効にすると、2 台目の VM の起動時に `err-disabled` となります。`switchport mode trunk` と `spanning-tree portfast trunk` を組み合わせます。運用中の trunk では通常の `portfast` ではなく `trunk` を指定します。ホストの再起動後すぐリンクを復旧させ、静的 teaming (`no channel-group`) または 802.3ad LACP (`channel-group 5 mode active`) を Catalyst と hypervisor vSwitch の両側で一致させます。
+- **IoT 分離と storm control**: 輸液ポンプ、badge reader、HVAC controller は更新できない OS を使い、探索用の broadcast を多く送る場合があります。専用 VLAN と `switchport port-security maximum 1`、`violation restrict`、`storm-control broadcast level 5.00` を使い、SVI ACL では臨床サーバーの必要な IP と TCP/UDP port だけ許可します。`restrict` は未許可 MAC を破棄して syslog/SNMP counter を増やします。生命安全機器を完全に遮断する必要があるポリシーの場合を除き、いきなり shutdown しないようにします。
+- **未使用ポートの隔離**: 未使用の壁ジャックは `switchport mode access` とし、隔離された parking VLAN (例: `999`、VLAN `1` ではない) に割り当てて shutdown します。
+- **FlexConnect AP trunk の Native VLAN**: AP 管理トラフィックがタグなしで VLAN `50` を使う場合、Catalyst の `switchport trunk native vlan 50` と WLC 側の FlexConnect VLAN map を一致させます。スイッチが既定の VLAN `1`、AP が `50` を期待すると、初回起動に成功しても設定を取得した直後に WLC から切断されます。

### 変更時間帯の確認と試験の選択肢

`SW-H2` を病院の運用へ戻す前に、`show interfaces status` で各ロールの `connected` と VLAN/trunk を確認します。`show etherchannel summary` は `Po5(SU)` と両 hypervisor link の `(P)`、`show port-security interface Gi1/0/12` は `Secure-up` と `Maximum MAC Addresses: 1` を示す必要があります。`show power inline` では AP が PoE+ (25.5 W または 30 W class) を使い、15.4 W 802.3af に落ちて secondary 5/6 GHz radio や USB port が無効になっていないことを確認します。試験では FlexConnect AP を access port にする、multi-VM hypervisor trunk に `port-security max 1` を設定する、VLAN 1 の未使用ポートを開いたままにする選択肢を除外します。

:::predict 確認前に診断する: FlexConnect AP は WLC に参加できるのに、Guest SSID (VLAN 70) の端末が `169.254.x.x` を取得するのはなぜですか？
技術者が `Gi1/0/11` を VLAN 50 の `switchport mode access` にし、trunk にしていません。
タグなしの管理トラフィックは VLAN 50 を通るため AP は起動して WLC に登録できます。しかし Guest のフレームに **VLAN 70** のタグが付くと、access port はタグ付きフレームを破棄します。`Gi1/0/11` を 802.1Q trunk とし、`native vlan 50` と `allowed vlan 50,60,70` を設定します。
:::

:::warning 機器ロール別エッジ設定でよくある誤り
- FlexConnect または autonomous multi-SSID AP に access port を使う: 管理は動いても、ローカル switching の SSID VLAN が破棄されます。
- Hypervisor trunk に `switchport port-security maximum 1` を設定する: 2 台目の VM が通信すると uplink が停止します。
- 更新できない IoT を企業ユーザー VLAN に入れる: 侵害されたセンサーが社員 laptop と同じレイヤ2へ到達できます。
- 未使用 access port を VLAN 1 で `no shutdown` のままにする: unused parking VLAN に入れて shutdown します。
- 静的 NIC teaming の hypervisor に向かうスイッチポートで LACP を有効にする: 両側で 802.3ad LACP の設定を一致させます。
:::

:::exam-lens CCNA 200-301 v2.0 objective 2.2 複数ロールのエッジポート
- Local Mode AP、FlexConnect/Autonomous AP、hypervisor、appliance、IoT sensor に access、802.1Q trunk、LACP Port-Channel のどれを選ぶか判断します。
- multi-MAC host を壊さず `portfast`、`portfast trunk`、`bpduguard`、`port-security`、`storm-control`、PoE+、unused port parking を適用します。
- `show interfaces status`、`show power inline`、`show port-security interface` で PoE -> DHCP -> routing/CAPWAP -> Option 43/DNS の WLC join を調べます。
:::
