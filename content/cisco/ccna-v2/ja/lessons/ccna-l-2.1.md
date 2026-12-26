---
id: ccna-l-2.1
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.1]
lang: ja
title: "レイヤ 2 とレイヤ 3 インターフェイス：スイッチポート、ルーテッドポート、SVI、マルチレイヤスイッチでの VLAN 間ルーティング"
summary: "スイッチポートとルーテッドポートの違い、SVI が VLAN にゲートウェイを与える仕組み、そして VLAN 間ルーティングを構築・検証するコマンドを学びます。"
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.1Q/10323/
    title: "IEEE 802.1Q, Bridges and Bridged Networks"
    checked: 2026-11-23
    expect: ["Bridges and Bridged Networks"]
  - url: https://www.rfc-editor.org/rfc/rfc1812
    title: "RFC 1812, Requirements for IP Version 4 Routers"
    checked: 2026-11-23
    expect: ["Requirements for IP Version 4 Routers"]
  - url: https://www.rfc-editor.org/rfc/rfc791
    title: "RFC 791, Internet Protocol"
    checked: 2026-11-23
    expect: ["Internet Protocol"]
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-18/configuration_guide/rtng/b_1718_rtng_9300_cg/configuring_ip_unicast_routing.html
    title: "Configuring IP Unicast Routing (Cisco Catalyst 9300, IOS XE 17.18)"
    checked: 2026-12-25
    expect: ["no switchport", "show ip route"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 新オフィス開通作業：VLAN 10 の社員が VLAN 20 のプリンタへ到達できない
新しい支社フロアでは社員（`VLAN 10`、`10.1.10.0/24`）とネットワークプリンタ（`VLAN 20`、`10.1.20.0/24`）を分離しています。各 VLAN 内部の通信は正常ですが社員 PC から印刷ができず、さらに WAN エッジルータへ向かう `Gi1/0/48` では `ip address` コマンドが拒否されます。Catalyst マルチレイヤスイッチでハードウェア速度の VLAN 間ルーティングを実現するには、`ip routing` を有効化し、Switch Virtual Interface（SVI）を立ち上げ、ルータ向けアップリンクをレイヤ 3 ルーテッドポート（`no switchport`）へ切り替える必要があります。
:::

## スイッチポート（レイヤ 2）対 ルーテッドポート（レイヤ 3）

Cisco Catalyst マルチレイヤスイッチでは、すべての物理ポートは初期状態でレイヤ 2 の**スイッチポート**です。物理ポートを純粋なレイヤ 3 **ルーテッドポート**へ変換するには **`no switchport`** が必要です。

| 特性 | スイッチポート（レイヤ 2） | ルーテッドポート（レイヤ 3） |
|---|---|---|
| IOS XE コマンド | `switchport`（初期値） | **`no switchport`** |
| IP アドレスを直接設定できるか | いいえ（`ip address` を拒否） | **はい**（`ip address ...`） |
| VLAN 所属 | アクセス VLAN または 802.1Q トランク | **なし** |
| スパニングツリー（STP）が動くか | はい | **いいえ**（ブロードキャストと STP ドメインを縮小） |
| 確認表示（`show int ... switchport`） | `Switchport: Enabled` | **`Switchport: Disabled`** |
| キャンパスでの代表用途 | ホスト、AP、L2 アクセスアップリンク | WAN ルータ、FW、コア L3 スイッチとのポイントツーポイント接続 |

## Switch Virtual Interface（SVI）と `up/up` になる 3 条件

**SVI（`interface Vlan10`）** はマルチレイヤスイッチ内部の仮想レイヤ 3 ゲートウェイインターフェイスです。SVI が **`up/up`** になり（RIB に `C` 直接接続ルートが登録される）ためには、次の **3 条件すべて**が同時に満たされなければなりません。
1. ローカルの VLAN データベースにその VLAN が**存在する**こと（`show vlan brief` 上の `vlan 10`）。
2. その VLAN を運ぶ**少なくとも 1 本のレイヤ 2 ポート**（VLAN 10 の up なアクセスポート、または VLAN 10 を許可した up なトランクポート）が **STP forwarding 状態**であること。
3. SVI 自体が管理的に停止（shutdown）されていないこと（**`no shutdown`**）。

両方の SVI が `up/up` になっても、グローバルで **`ip routing`** を有効にするまでスイッチは **VLAN 間のパケット転送を行いません**。また Catalyst のレイヤ 3 スイッチと純粋なレイヤ 2 アクセス／トランクスイッチの違いにも注意してください。アクセススイッチ（全ポート `Switchport: Enabled`）は SSH 管理専用の管理 SVI（`Vlan99`）と `ip default-gateway` を持ちますが、`ip routing` が動くマルチレイヤディストリビューションスイッチは `ip default-gateway` を無視し、SVI や `no switchport` リンクを含めた完全な IP ルーティングテーブル（`ip route 0.0.0.0 0.0.0.0 ...`）で転送します。

### VLAN 間ルーティング方式の比較

| 設計方式 | 仕組み | 最適な適用先 |
|---|---|---|
| **SVI を使うマルチレイヤスイッチ** | ASIC によるワイヤスピードで内部 SVI 間を直接ルーティング | キャンパスディストリビューションおよびコアスイッチ（企業標準設計） |
| **Router-on-a-Stick（ROAS）** | 外部ルータへの単一 802.1Q トランク上で `.10` / `.20` サブインターフェイスを使用 | L3 スイッチを置かない小規模拠点 |
| **レガシ（VLAN ごとに 1 物理リンク）** | VLAN ごとに個別のルータ NIC を配線 | 廃れた方式（ポートを浪費） |

## インタラクティブ Cisco IOS XE CLI コンソール：`DS1#` で SVI、ルーテッドポート、ARP を確認

SVI `Vlan10`／`Vlan20`、ルーテッドアップリンク `Gi1/0/48`、および `ip routing` を投入したマルチレイヤスイッチ `DS1#` を検証してください。

この演習では上位ルータ専用のポートは `Gi1/0/48` だけです。このポートに `no switchport` を適用すると、レイヤー 2 のスイッチングと VLAN への所属が解除されます。プリンタ用のアクセスポート `Gi1/0/15` には適用しません。コンソールには変更後に正常動作を確認した時点の出力を抜粋して表示します。

```oca-lab
{
  "id": "ccna-l-2-1-mls-cli",
  "type": "terminal",
  "title": "DS1 でのマルチレイヤスイッチ SVI、ルーテッドポート、ルーティングテーブル検証",
  "prompt": "DS1#",
  "welcome": "Catalyst 9300 マルチレイヤスイッチ DS1（ラボコンソール）\nVLAN 10 (10.1.10.1/24), VLAN 20 (10.1.20.1/24), ルーテッドアップリンク Gi1/0/48 (10.1.255.1/30)。\n実行できる IOS XE コマンド：show ip interface brief, show ip route, show interfaces Gi1/0/48 switchport, show ip arp vlan 20, show vlan brief, show spanning-tree vlan 20",
  "trademark": "Simulated Cisco IOS XE CLI exercise. Cisco, Catalyst, IOS XE, and CCNA are registered trademarks of Cisco Systems, Inc. OpenCert Academy is not affiliated with or endorsed by Cisco Systems, Inc.",
  "commands": {
    "show ip interface brief": "Interface              IP-Address      OK? Method Status                Protocol\nVlan10                 10.1.10.1       YES manual up                    up\nVlan20                 10.1.20.1       YES manual up                    up\nGigabitEthernet1/0/48  10.1.255.1      YES manual up                    up",
    "show ip int brief": "Interface              IP-Address      OK? Method Status                Protocol\nVlan10                 10.1.10.1       YES manual up                    up\nVlan20                 10.1.20.1       YES manual up                    up\nGigabitEthernet1/0/48  10.1.255.1      YES manual up                    up",
    "show ip route": "Gateway of last resort is 10.1.255.2 to network 0.0.0.0\n\nS*    0.0.0.0/0 [1/0] via 10.1.255.2\n      10.0.0.0/8 is variably subnetted, 6 subnets, 3 masks\nC        10.1.10.0/24 is directly connected, Vlan10\nL        10.1.10.1/32 is directly connected, Vlan10\nC        10.1.20.0/24 is directly connected, Vlan20\nL        10.1.20.1/32 is directly connected, Vlan20\nC        10.1.255.0/30 is directly connected, GigabitEthernet1/0/48\nL        10.1.255.1/32 is directly connected, GigabitEthernet1/0/48",
    "show interfaces Gi1/0/48 switchport": "Name: Gi1/0/48\nSwitchport: Disabled",
    "show interfaces GigabitEthernet1/0/48 switchport": "Name: Gi1/0/48\nSwitchport: Disabled",
    "show int Gi1/0/48 switchport": "Name: Gi1/0/48\nSwitchport: Disabled",
    "show ip arp vlan 20": "Protocol  Address      Age (min)  Hardware Addr   Type   Interface\nInternet  10.1.20.1           -   0050.56a0.0114  ARPA   Vlan20\nInternet  10.1.20.15          3   0021.5a3c.7788  ARPA   Vlan20",
    "show int GigabitEthernet1/0/48 switchport": "Name: Gi1/0/48\nSwitchport: Disabled",
    "show vlan brief": "VLAN Name                             Status    Ports\n---- -------------------------------- --------- -------------------------------\n10   STAFF                            active    Gi1/0/4\n20   PRINTERS                         active    Gi1/0/15",
    "show spanning-tree vlan 20": "VLAN0020\n  Spanning tree enabled protocol rstp\n  Root ID    Priority    32788\n             Address     0050.56a0.0114\n             This bridge is the root\n\nInterface           Role Sts Cost      Prio.Nbr Type\n------------------- ---- --- --------- -------- --------------------------------\nGi1/0/15            Desg FWD 4         128.15   P2p Edge"
  },
  "tasks": [
    {
      "prompt": "VLAN 20 が有効か確認し、プリンタのポートを特定します。",
      "accept": [
        "^show\\s+vlan\\s+brief$"
      ],
      "hint": "実行: show vlan brief",
      "success": "PRINTERS は active で Gi1/0/15 が所属しています。所属だけでは転送状態は分かりません。"
    },
    {
      "prompt": "VLAN 20 のアクセスポートのスパニングツリー状態を確認します。",
      "accept": [
        "^show\\s+spanning-tree\\s+vlan\\s+20$"
      ],
      "hint": "実行: show spanning-tree vlan 20",
      "success": "Gi1/0/15 は指定ポートで転送中（Desg FWD）です。次に SVI を確認します。"
    },
    {
      "prompt": "show ip interface brief で Vlan10、Vlan20、ルーテッドアップリンク Gi1/0/48 がすべて up/up であることを確認してください",
      "accept": [
        "^show\\s+ip\\s+int(erface)?\\s+brief$"
      ],
      "hint": "実行コマンド：show ip interface brief",
      "success": "Vlan10 (10.1.10.1)、Vlan20 (10.1.20.1)、および Gi1/0/48 (10.1.255.1) が up/up であることを確認しました。"
    },
    {
      "prompt": "show ip route で直接接続 (C)、ローカル (L)、デフォルトスタティック (S*) ルートを確認してください",
      "accept": [
        "^show\\s+ip\\s+route$"
      ],
      "hint": "実行コマンド：show ip route",
      "success": "ip routing が有効であり、両 VLAN の C/L エントリと 10.1.255.2 経由の S* 0.0.0.0/0 が登録されていることを確認しました。"
    },
    {
      "prompt": "show interfaces Gi1/0/48 switchport で Gi1/0/48 がレイヤ 3 ルーテッドポートであることを証明してください",
      "accept": [
        "^show\\s+int(erfaces)?\\s+(GigabitEthernet|Gi)1/0/48\\s+switchport$"
      ],
      "hint": "実行コマンド：show interfaces Gi1/0/48 switchport",
      "success": "Switchport: Disabled を確認し、Gi1/0/48 が VLAN や STP なしの純粋なレイヤ 3 ポートとして動作していることを証明しました。"
    },
    {
      "prompt": "試験通信後、VLAN 20 のプリンタ 10.1.20.15 に対応する ARP エントリを確認します。",
      "accept": [
        "^show\\s+ip\\s+arp\\s+vlan\\s+20$"
      ],
      "hint": "実行: show ip arp vlan 20",
      "success": "Vlan20 で 10.1.20.15 は 0021.5a3c.7788 に対応します。アドレス解決は確認できましたが、印刷ジョブの受理は別途確認が必要です。"
    }
  ]
}
```

## 完全な IOS XE 設定とパケット書き換えトレース

```text
DS1(config)# ip routing
DS1(config)# vlan 10
DS1(config-vlan)# name STAFF
DS1(config-vlan)# vlan 20
DS1(config-vlan)# name PRINTERS
DS1(config-vlan)# exit
DS1(config)# interface Vlan10
DS1(config-if)# ip address 10.1.10.1 255.255.255.0
DS1(config-if)# no shutdown
DS1(config-if)# interface Vlan20
DS1(config-if)# ip address 10.1.20.1 255.255.255.0
DS1(config-if)# no shutdown
DS1(config-if)# interface GigabitEthernet1/0/48
DS1(config-if)# no switchport
DS1(config-if)# ip address 10.1.255.1 255.255.255.252
DS1(config-if)# no shutdown
DS1(config-if)# exit
DS1(config)# ip route 0.0.0.0 0.0.0.0 10.1.255.2
```

PC `10.1.10.50` がプリンタ `10.1.20.15` へ印刷ジョブを送る際、PC はまず自身のゲートウェイ `10.1.10.1`（SVI `Vlan10`）を ARP で解決します。`DS1` は受信した Ethernet ヘッダを取り外し、IPv4 の **TTL を 1 減算**して（送信元 IP `10.1.10.50` と宛先 IP `10.1.20.15` はそのまま維持）、`Vlan20` 上の `10.1.20.0/24` を検索し、VLAN 20 内の ARP で `10.1.20.15` の MAC を解決したうえで、新しい Ethernet ヘッダ（`src MAC = Vlan20 SVI`、`dst MAC = プリンタの MAC`）を付け直して送出します。

### `show ip route` のサブネット／マスク集計行の読み方と SVI 対 ARP 障害の切り分け

切替作業中にマルチレイヤスイッチを点検する際は、次の 2 つの検証習慣により微妙な誤診を防げます。

1. **ヘッダ行を読み飛ばさず、実際のプレフィックスエントリを `show ip route` で監査する**：上記の `10.0.0.0/8` 配下の直接接続（`C`）およびローカルホスト（`L`）ルートには、**`10.1.10.0/24`**、**`10.1.10.1/32`**、**`10.1.20.0/24`**、**`10.1.20.1/32`**、**`10.1.255.0/30`**、**`10.1.255.1/32`** が含まれています。これは **3 種類の異なるマスク長（`/24`、`/30`、`/32`）にまたがる 6 サブネット**です（`/30` アップリンクがないか別のメジャーネットワークにある場合だけ `2 masks` という表示と一致します）。必ずすべての `/24`、`/30`、`/32` エントリを直接目視し、SVI とアップリンクプレフィックスが実際に RIB へ登録されていることを確認してください。
2. **転送中の VLAN メンバー不在と、SVI `up/up` 後の ARP 失敗を切り分ける**：
   - **転送中の VLAN メンバー不在（`Vlan20` が `down/down`）**：VLAN 20 を運ぶ有効なアクセスポート（`show vlan brief`）またはプルーンされていない転送中トランクポート（`show interfaces trunk`）が 1 本もないため、SVI が条件 2 を満たせていません。STP forwarding 状態のポートが 1 本以上できるまで、`10.1.20.0/24` は `show ip route` にすら現れません。
   - **SVI `up/up` 後の ARP 失敗（`Vlan20` は `up/up` なのにプリンタへ到達不可）**：VLAN 20 で転送中のポートが少なくとも 1 本あるため `10.1.20.0/24` は RIB に存在していますが、**`show ip arp vlan 20`** で `10.1.20.15` が **`Incomplete`**（またはエントリなし）になっています。これはプリンタ側のレイヤ 2 孤立（誤ったアクセス VLAN への接続、下流トランクでの VLAN 20 許可漏れ、またはプリンタ電源断／ローカルマスク誤り）を直ちに示します。

### 試験選択肢の見極め：Catalyst マルチレイヤ 対 ROAS 対 L2 管理 SVI

- **ルーテッドアップリンクポートが `ip address` を拒否する**：物理インターフェイスに **`no switchport`** が不足しています（`show interfaces <id> switchport` がまだ `Switchport: Enabled` のまま）。
- **両方の SVI が `up/up` で自 SVI へ ping できるのに他 VLAN へ通らない**：グローバル設定 **`ip routing`** が抜けています。
- **VLAN 10 と VLAN 20 の間は通るのにインターネット／WAN への ping が失敗する**：ディストリビューションスイッチ上のデフォルトスタティックルート **`ip route 0.0.0.0 0.0.0.0 <next-hop>`**（または動的ルーティング隣接関係）が欠けています。

`vlan 20` を作成し、`interface Vlan20` に `ip address 10.1.20.1 255.255.255.0` と `no shutdown` を設定したにもかかわらず、`show ip interface brief` は `Vlan20 down down` を表示します。

:::predict 確認前の診断：なぜ `no shutdown` した直後なのに `Vlan20` が `down/down` のままなのでしょうか？
`show vlan brief` と `show interfaces trunk` を確認してください。**VLAN 20 を運ぶ up かつ転送中（forwarding）のアクセスポートまたはトランクポートが 1 本もありません**。SVI はその VLAN に属する転送中ポートが少なくとも 1 本存在するまで自動的に `down/down` に留まります。
:::

:::warning CCNA 200-301 v2.0 におけるマルチレイヤスイッチと SVI のよくある落とし穴
- **グローバルの `ip routing` を忘れる**：ホストは自身の SVI ゲートウェイに ping できますが、VLAN 10 と VLAN 20 間の通信が一切通りません。
- **Catalyst の物理ポートで `no switchport` より先に `ip address` を打つ**：まだレイヤ 2 スイッチポートのままなので IOS XE がコマンドを拒否します。
- **SVI が `down/down` に留まる理由を忘れる**：3 条件（DB に VLAN 存在、1 本以上の up かつ forwarding ポート所属、SVI の `no shutdown`）をすべて確認してください。
- **ディストリビューションスイッチでデフォルトルート（`ip route 0.0.0.0 0.0.0.0 ...`）を忘れる**：VLAN 10 と VLAN 20 の間は通信できても、WAN やインターネットへ到達できません。
- **レイヤ 3 ルーティングが送信元／宛先 IP アドレスを書き換えると思い込む**：ルーティングが書き換えるのは**レイヤ 2 MAC ヘッダ**と **TTL（1 減算）**だけであり、送信元・宛先 IP は変わりません（NAT が動く場合を除く）。
:::

:::exam-lens CCNA 200-301 v2.0 試験範囲 2.1 マルチレイヤスイッチングチェックリスト
- レイヤ 2 スイッチポートとレイヤ 3 ルーテッドポート（`no switchport`、`Switchport: Disabled` で確認）を対比する。
- SVI、グローバル `ip routing`、ルーテッドアップリンク、デフォルトルートを設定し、SVI が `up/up` になる 3 条件を診断する。
- VLAN 間転送におけるレイヤ 2 MAC 書き換え、TTL 減算、および `show ip route`（`C`/`L`/`S*`）と `show ip arp vlan <id>` の出力を追跡する。
:::
