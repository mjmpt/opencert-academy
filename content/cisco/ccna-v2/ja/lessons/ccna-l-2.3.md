---
id: ccna-l-2.3
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.3]
lang: ja
title: "CDP と LLDP: 隣接機器の検出とネットワーク図の検証"
summary: "CDP と LLDP による機器情報の通知、隣接機器の表示、配線図との照合、検出を無効にする場所を説明します。"
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.1AB/6047/
    title: "IEEE 802.1AB, Station and Media Access Control Connectivity Discovery"
    checked: 2026-11-23
    expect: ["Station and Media Access Control Connectivity Discovery"]
  - url: https://standards.ieee.org/ieee/802.3/10422/
    title: "IEEE 802.3, Standard for Ethernet"
    checked: 2026-11-23
    expect: ["Ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 配線図の監査: 古いラック図と見えない Cisco 以外のスイッチ
インフラ監査では、フロア図に `DS1` の `Gi1/0/24` から小さなプリンター用スイッチへ配線するとあります。しかしトラフィックからは、フロア全体の uplink が接続されているように見えます。さらに、新しく設置した Juniper switch は `Gi1/0/30` にありますが、`show cdp neighbors` に表示されません。レイヤ2の隣接機器検出 **CDP** と **LLDP** を使えば、古い表に頼らずスイッチから実配線を確認できます。
:::

## レイヤ2隣接機器検出: CDP と LLDP

### 検出プロトコルが存在する理由

ネットワーク図やスプレッドシートは、すぐに古くなります。検出プロトコルを使うと、各機器は直接接続された隣接機器に、自分が何であるかを伝えられます。これらは**レイヤ2**で動作するため、IP アドレスが存在する前でも、IP がまったくないリンクでも動きます。隣接機器のテーブルは、配線がドキュメントと一致しているかを確認する最良の方法です。

### CDP と LLDP の比較

| 機能 | CDP | LLDP |
|---|---|---|
| 由来 | Cisco 独自 | IEEE 802.1AB、ベンダー非依存 |
| Cisco IOS XE での既定 | グローバルとインターフェイスで有効 | 無効 |
| 既定のタイマー | 60 秒ごとに通知、ホールドタイム 180 秒 | 30 秒ごとに通知、ホールドタイム 120 秒 |
| 宛先 | マルチキャスト 01:00:0C:CC:CC:CC | マルチキャスト 01:80:C2:00:00:0E |
| 運ぶ情報 | デバイス ID、プラットフォーム、機能、ポート、IP アドレス、ネイティブ VLAN、デュプレックス、VTP ドメイン | シャーシ ID、ポート ID、システム名と説明、機能、管理アドレス、任意の TLV |
| 電話のサポート | CDP による音声 VLAN と電力 | 音声 VLAN、電力、位置情報のための LLDP-MED |

どちらのプロトコルも、スイッチが転送しない予約されたマルチキャストアドレスにフレームを送るため、直接接続された機器だけがそれを見ます。直接接続されていない機器は決して表示されません。

### CDP と LLDP のコマンド

| 作業 | CDP | LLDP |
|---|---|---|
| グローバルに有効または無効にする | `cdp run` または `no cdp run` | `lldp run` または `no lldp run` |
| インターフェイスごと | `cdp enable` または `no cdp enable` | `lldp transmit`、`lldp receive` または `no` 形式 |
| 隣接機器の一覧 | `show cdp neighbors` | `show lldp neighbors` |
| 詳細 | `show cdp neighbors detail` | `show lldp neighbors detail` |
| タイマー | `cdp timer`、`cdp holdtime` | `lldp timer`、`lldp holdtime` |
| グローバル情報 | `show cdp` | `show lldp` |
| インターフェイスごとの情報 | `show cdp interface` | `show lldp interface` |

### タイマーと古いデータの意味

どちらのプロトコルも、タイマーに従って通知を送り、各隣接機器のエントリをホールドタイムの間保持します。Cisco 機器では、CDP の既定はタイマー 60 秒とホールドタイム 180 秒で、LLDP はタイマー 30 秒とホールドタイム 120 秒です。そのため、1 分前に移動されたケーブルは、しばらくの間、古い隣接機器を表示することがあります。変更の直後にドキュメントを検証する場合は、ホールドタイムが過ぎるのを待つか、出力を信頼する前に `clear cdp table` または `clear lldp table` でテーブルを消去してください。

## 現在の配線を監査し Juniper switch を検出する

CDP neighbor の一覧で、機器 ID、`DS1` 側のローカルポート、相手側のポート、機器種別を確認します。図に Gi1/0/24 はプリンター用 `SW-F3-P` とある一方、neighbor table は `SW-F3` の Gi1/0/48 と示すなら、ケーブルではなく図を直します。

```text
DS1# show cdp neighbors
Device ID        Local Intrfce     Holdtme    Capability  Platform  Port ID
CORE1            Gig 1/0/47        150        R S I       C9500     Twe 1/0/1
SW-F3            Gig 1/0/24        162        S I         C9200L    Gig 1/0/48
AP-F3-02         Gig 1/0/12        140        R T         C9120AXI  Gig 0
```

`Local Intrfce` は `DS1` 側、`Port ID` は相手側のポートです。`Capability` の `R` は Router/L3 switch、`S` は Switch、`P` は Phone、`T` は Trans Bridge/AP を示します。`show cdp neighbors GigabitEthernet1/0/24 detail` は相手の管理 IP (`10.1.99.13`)、Catalyst model、IOS XE version、native VLAN (`999`)、duplex (`full`) を表示し、配線と native VLAN/duplex の両方を確認できます。

Juniper switch は CDP を使わないため、両側で LLDP を有効にします。

```text
DS1(config)# lldp run
DS1(config)# interface GigabitEthernet1/0/30
DS1(config-if)# lldp transmit
DS1(config-if)# lldp receive

DS1# show lldp neighbors
Device ID           Local Intf     Hold-time  Capability      Port ID
jun-sw-12           Gi1/0/30       120        B,R             ge-0/0/10
```

Juniper 側では `set protocols lldp interface all` で LLDP を設定します。Junos は多くのプラットフォームで既定 off なので、機種を確認します。

## CDP/LLDP を無効にする場所

検出フレームは機器 hostname、hardware model、software version、管理 IP、native VLAN ID を平文で知らせます。壁ジャックや ISP handoff から接続した攻撃者が情報を集めるおそれがあります。

- switch/router 間や、Voice VLAN/PoE 交渉が必要な電話/AP のポートでは有効にします。
- 信頼されない user、guest、WAN/ISP-facing ポートでは `no cdp enable`、`no lldp transmit`、`no lldp receive` でポート単位に無効にします。
- IP 電話の Voice VLAN 検出に CDP/LLDP-MED を使うアクセススイッチでグローバル無効にしません。

管理スイッチ間に unmanaged switch/hub があると、1 ポートに複数 neighbor が表示されることがあります。neighbor が 0 件でも、remote peer で discovery が無効なだけならリンク断とは限りません。

### `detail` 出力で隠れた L2 不一致を見つける

- **Native VLAN mismatch**: CDP は trunk の native VLAN ID を通知します。`DS1` の Gi1/0/24 が `999`、`SW-F3` の Gi1/0/48 が既定の `1` なら IOS XE は `%CDP-4-NATIVE_VLAN_MISMATCH` を記録します。`show cdp neighbors Gi1/0/24 detail` で `Native VLAN: 1` を確認できます。
- **古い copper uplink の duplex mismatch**: 一方が `100/full`、相手が `auto` で auto-negotiation に失敗して `100/half` になると、late collision と低速が発生します。CDP の `%CDP-4-DUPLEX_MISMATCH` と `detail` 出力で相手側 duplex を確認します。
- **電話のポート単位の確認**: 登録できない電話で `show lldp neighbors Gi1/0/5 detail` を実行し、`MED Information` の `Power: 6.3 W` と `Network Policy: Voice VLAN 130` を見て PoE と Voice VLAN TLV の交渉を確認します。

### 変更時間帯の確認と試験の選択肢

キャンパス配線監査や firewall cutover では、core/distribution switch で `show cdp neighbors` と `show lldp neighbors` を実行し、rack spreadsheet の `Local Intrfce` (local) と `Port ID` (remote) を照合します。パッチケーブルを移動した後は `clear cdp table` または `clear lldp table` を実行して、古い 180 秒/120 秒の cache が図面確認を誤らせないようにします。WAN/ISP handoff と guest jack では `show cdp interface` と `show lldp interface` を確認し、`no cdp enable`、`no lldp transmit`、`no lldp receive` が適用されたか検証します。試験では、CDP が L3 router を越えて検出する、IOS XE で LLDP が既定有効、`Local Intrfce` が neighbor 側ポートを示すという選択肢を除外します。

:::predict `show cdp neighbors` の行を読んでください。`SW-A` で `Device ID: SW-B | Local Intrfce: Gig 1/0/12 | Holdtme: 145 | Capability: S I | Platform: C9200L | Port ID: Gig 1/0/48` と表示されます。`Gig 1/0/48` を所有するのはどちらですか？
**`SW-B`** が `Gig 1/0/48`、**`SW-A`** が `Gig 1/0/12` を所有します。CDP/LLDP の表から構成図を描く際、`Local Intrfce` と `Port ID` を逆にするのが典型的な誤りです。
:::

:::warning CCNA 200-301 v2.0 でよくある CDP/LLDP の誤り
- IOS XE で LLDP が既定有効だと思う: CDP は既定 on、LLDP は `lldp run` まで off です。
- CDP で Juniper、Aruba、Linux switch を検出できると思う: CDP は Cisco 独自です。複数ベンダーには IEEE 802.1AB の **LLDP** を使います。
- ISP-facing WAN interface で CDP/LLDP を有効にしたままにする: router IOS version と内部管理 IP が外部に漏れます。
- router hop を越えて検出できると思う: どちらも L2 link-local multicast で直接接続された peer までです。
- `Holdtme` のカウントダウンを障害と混同する: 値は通常減少し (例: 180 -> 121)、CDP frame を受信する 60 秒ごとに戻ります。
:::

:::exam-lens CCNA 200-301 v2.0 objective 2.3 neighbor discovery
- CDP (Cisco 独自、既定 ON、60 s / 180 s、`01:00:0C:CC:CC:CC`) と LLDP (IEEE 802.1AB、IOS XE で既定 OFF、30 s / 120 s、`01:80:C2:00:00:0E`) を比較します。
- `show cdp neighbors [detail]` と `show lldp neighbors [detail]` の `Local Intrfce`/remote `Port ID`、capabilities、管理 IP、native VLAN、duplex を読み、配線図を検証します。
- 電話/インフラリンクを維持しつつ、信頼されない/ISP port では discovery をポート単位に無効にします。
:::
