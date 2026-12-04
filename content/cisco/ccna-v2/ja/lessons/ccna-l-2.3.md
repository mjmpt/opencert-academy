---
id: ccna-l-2.3
exam: ccna-v2
lang: ja
title: "CDP と LLDP: 隣接機器の検出とネットワークドキュメントの検証"
summary: "CDP と LLDP が機器の識別情報をどう通知するか、どのコマンドで隣接機器を一覧できるか、出力をネットワーク図と比較する方法、そして検出をいつオフにするかを説明します。"
---

## シナリオ

監査で、3 階のプリンタ用スイッチが、ディストリビューションスイッチのポート Gi1/0/24 に接続されているとネットワーク図に描かれていることが分かりました。しかし、実際にはそのポートは、管理されていない拠点へのトランクを運んでいます。同じラックにある Juniper のスイッチが CDP の隣接機器として表示されないと、請負業者も不満を述べています。隣接機器の検出を使って正確な全体像を作り直し、検出をどこでオンのままにするかを決める必要があります。

## 押さえておくべきこと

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

## 実際の仕組み

ディストリビューションスイッチの CDP の隣接機器を一覧します。

```
DS1# show cdp neighbors
Capability Codes: R: Router, T: Trans Bridge, B: Source Route Bridge
                  S: Switch, H: Host, I: IGMP, r: Repeater, P: Phone,
                  D: Remote, C: CVTA, M: Two-port Mac Relay

Device ID        Local Intrfce     Holdtme    Capability  Platform  Port ID
CORE1            Gig 1/0/47        150        R S I       C9500     Twe 1/0/1
SW-F3            Gig 1/0/24        162        S I         C9200L    Gig 1/0/48
AP-F3-02         Gig 1/0/12        140        R T         C9120AXI  Gig 0
```

各行は、次のことに答えます。どのデバイスが、どのローカルポートに、隣接機器のどのポートで、どの種類の機器として接続されているか。図と比べてください。図では Gi1/0/24 がプリンタ用スイッチ SW-F3-P に接続されているとなっていますが、隣接機器は SW-F3 のポート Gi1/0/48 です。図が間違っているので、修正するのはケーブルではなくドキュメントです。

詳細を確認するには次のとおりです。

```
DS1# show cdp neighbors GigabitEthernet1/0/24 detail
-------------------------
Device ID: SW-F3.corp.example
Entry address(es):
  IP address: 10.1.99.13
Platform: cisco C9200L-48P-4G,  Capabilities: Switch IGMP
Interface: GigabitEthernet1/0/24,  Port ID (outgoing port): GigabitEthernet1/0/48
Holdtime : 162 sec
Version :
Cisco IOS Software [Cupertino], Catalyst L3 Switch Software ...
native VLAN: 999
Duplex: full
```

隣接機器の管理 IP、プラットフォーム、ソフトウェアのバージョン、ネイティブ VLAN、デュプレックスも表示されるため、1 つのコマンドでネイティブ VLAN やデュプレックスの不一致を見つけられます。

Juniper のスイッチは CDP を話さないため、両側で LLDP を有効にします。

```
DS1(config)# lldp run
DS1(config)# interface GigabitEthernet1/0/30
DS1(config-if)# lldp transmit
DS1(config-if)# lldp receive

DS1# show lldp neighbors
Capability codes:
    (R) Router, (B) Bridge, (T) Telephone, (C) DOCSIS Cable Device
    (W) WLAN Access Point, (P) Repeater, (S) Station, (O) Other
Device ID           Local Intf     Hold-time  Capability      Port ID
jun-sw-12           Gi1/0/30       120        B,R             ge-0/0/10
Total entries displayed: 1
```

Juniper 機器は、そのポート名とともに表示されます。Juniper 側では、LLDP は `set protocols lldp interface all` で設定します (Junos は多くのプラットフォームで既定でオフになっているため、機種を確認してください)。

### 検出を本来いるべきでない場所でオフにする

隣接機器のフレームには、ソフトウェアのバージョンとアドレスが含まれます。アクセスポートに接続した攻撃者は、多くのことを知ることができます。よい方法は次のとおりです。

- ネットワーク機器同士のリンク、および必要な電話やアクセスポイントに接続するポートでは、CDP または LLDP を有効のままにする。
- ユーザー、ゲスト、インターネットに向いたポートでは、オフにする。`no cdp enable` と `no lldp transmit` / `no lldp receive` を使います。
- 音声 VLAN のために電話に依存しているキャンパスで、グローバルに無効にしないでください。

### 検出では分からないこと

2 台の機器の間にあるハブや管理されていないスイッチは、本当の隣接機器を隠すか、1 つのポートに複数の機器を表示します。検出がオフになっている機器は見えません。隣接機器が見えないことは、障害の証拠ではありません。単に一方の端でプロトコルがオフになっているだけかもしれません。

## よくある落とし穴

- **CDP が非 Cisco の機器を見つけると思い込む。** LLDP を使ってください。
- **LLDP が既定で有効だと思い込む。** IOS XE では、`lldp run` まで無効です。
- **ホールドタイムを障害だと読む。** それは減っていき、通知のたびにリセットされます。
- **隣接機器のテーブルより古い図を信頼する。** テーブルには、今日のケーブルが反映されています。
- **信頼できないポートに向けて CDP を有効のままにする。** プラットフォーム、バージョン、アドレスが漏れます。
- **検出はレイヤ3の最初のホップで止まることを忘れる。** フレームはルーティングされません。

## 試験のポイント

- 混在するベンダーのネットワークには CDP か LLDP かを選び、それぞれの既定値を知る。
- `show cdp neighbors` と `show lldp neighbors` を読み、配線の誤りを見つける。
- `detail` の出力を使って、隣接機器の IP アドレス、ネイティブ VLAN、プラットフォームを見つける。
- プロトコルをどこでオフにするかを決める。

## まとめ

- CDP は Cisco 専用で、既定で有効です。LLDP は IEEE 802.1AB で、IOS XE では有効にする必要があります。
- どちらもレイヤ2で、直接接続された隣接機器にだけ届きます。
- `show cdp neighbors` と `show lldp neighbors` は、各ポートの反対側にいる機器を一覧します。
- `detail` は、管理アドレス、プラットフォーム、ネイティブ VLAN を表示します。
- ユーザーや信頼できないネットワークに面したポートでは、プロトコルをオフにしてください。
