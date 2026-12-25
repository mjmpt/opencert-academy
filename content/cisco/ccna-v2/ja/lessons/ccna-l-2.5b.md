---
id: ccna-l-2.5b
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.5]
lang: ja
title: "Rapid PVST+ のポートの役割と状態: ルート、指定、代替、バックアップのポート"
summary: "各ポートが役割を得る仕組み、RSTP の状態が従来の 802.1D とどう違うか、リンクの種類が収束をどう速めるか、そして show spanning-tree の出力で役割を読む方法を説明します。"
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.1Q/10323/
    title: "IEEE 802.1Q, Bridges and Bridged Networks"
    checked: 2026-11-23
    expect: ["Bridges and Bridged Networks"]
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-12/configuration_guide/lyr2/b_1712_lyr2_9300_cg/configuring_spanning_tree_protocol.html
    title: "Layer 2 Configuration Guide, Cisco IOS XE Dublin 17.12.x (Catalyst 9300 Switches), Configuring Spanning Tree Protocol"
    checked: 2026-12-25
    expect: ["alternate path to the root bridge", "backup role"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 障害復旧時間の差: 2 階は sub-second、5 階は 30 秒の voice outage
各 access switch は DS1 と DS2 に dual uplink で接続されています。fiber cut drill で Floor 2 は Alternate uplink に数 ms で切り替わり VoIP call を維持しますが、Floor 5 は 30 秒通話が途切れます。RSTP role、state、Proposal/Agreement、half-duplex `Shr` link が legacy timer へ戻す理由を調べます。
:::

## 押さえておくべきこと

### ポートの役割

Rapid スパニングツリーは、各ポートに役割を割り当てます。役割はツリーの中でのポートの仕事を表し、状態はそのポートが今何をしているかを表します。

| 役割 | 場所 | 意味 |
|---|---|---|
| **ルートポート** | ルートではないすべてのスイッチ、スイッチごとに 1 つ | ルートブリッジへのコストが最も低い経路のポート |
| **指定ポート** | すべてのセグメント、リンクごとに 1 つ | そのセグメントの方向へ転送するポート。ルートブリッジのすべてのポートは指定ポート |
| **代替ポート** | ルートではないスイッチ | ルートへの別の経路。別のスイッチからより良い BPDU を受け取る。ルートポートのバックアップ |
| **バックアップポート** | 同じセグメントに 2 回接続されたスイッチ | 同じセグメント上の指定ポートのバックアップ。まれ |
| **Disabled** | 任意 | 管理上ダウン |

役割の選び方は次のとおりです。

1. ルートブリッジが選出されます。そのすべてのポートは指定ポートになります。
2. ルートではない各スイッチは、ルートへの合計コストが最も低いものに基づいて、1 つの**ルートポート**を選びます。同点の決め手は、送信側のブリッジ ID が最も小さいもの、送信側のポートプライオリティが最も小さいもの、送信側のポート番号が最も小さいものです。
3. 各リンクでは、通知されたルートパスコストが最も低い側が**指定ポート**になります。もう一方の端は代替 (またはルート) ポートになります。
4. 残ったポートは代替またはバックアップで、ディスカーディング状態になります。

### ポートの状態

| 状態 (802.1D) | 状態 (802.1w / Rapid PVST+) | フレームを転送 | MAC を学習 |
|---|---|---|---|
| Disabled | Discarding | いいえ | いいえ |
| Blocking | Discarding | いいえ | いいえ |
| Listening | Discarding | いいえ | いいえ |
| Learning | Learning | いいえ | はい |
| Forwarding | Forwarding | はい | はい |

Rapid PVST+ には 3 つの状態があります。従来のスパニングツリーでは、ポートは転送前に Listening で 15 秒、Learning で 15 秒 (フォワードディレイ) 待つため、収束に 30 から 50 秒かかります。RSTP は、ポイントツーポイントのリンクでは、2 つの隣接機器の間の**提案と合意**のハンドシェイクを使い、これらのタイマーを避けます。新しい指定ポートが提案し、もう一方のスイッチが、そのエッジではないポートをブロックして (同期)、合意します。そして、ポートはすぐに転送に移ります。

### リンクの種類

| リンクの種類 | 検出方法 | 動作 |
|---|---|---|
| **ポイントツーポイント** | 全二重のポート | 速いハンドシェイク |
| **共有** | 半二重 | タイマーにフォールバック |
| **エッジ** | PortFast (ホストのポート) | すぐに転送。ハンドシェイクなし |

全二重のリンクは、既定ではポイントツーポイントとして扱われます。半二重に強制されたリンクは、ゆっくり収束します。古い設計から残ったデュプレックスの設定のある階が、回復に数秒かかるのはこのためです。

### 障害時の動作

ルートポートが故障すると、代替ポートは待たずにすぐ新しいルートポートになれます。指定ポートのリンクが故障すると、隣接機器は提案と合意の交換を使います。トポロジ変更は MAC エントリをフラッシュするため、トラフィックは新しい経路を学習します。

BPDU は、すべてのスイッチが指定ポートから 2 秒ごとに送ります。隣接機器から 3 回 (6 秒) 続けて BPDU を受け取れなかったスイッチは、ルートへの経路が失われたと判断します。

## 実際の仕組み

2 本のアップリンクを持つアクセススイッチを見てみます。



読み方は次のとおりです。

- Gi1/0/49 の `Root FWD`: ルートポートで、転送中です。DS1 へのアップリンクです。
- Gi1/0/50 の `Altn BLK`: 代替ポートで、ディスカーディング中です。DS2 へのアップリンクで、引き継ぐ準備ができています。
- Gi1/0/1 と 2 の `Desg FWD ... Edge`: PortFast を使ったホストのポートです。
- 出力で `BLK` はディスカーディングを意味します。RSTP では状態はディスカーディングであり、表示は互換性のために BLK になることがあります。

Gi1/0/49 のファイバを切断します。スイッチはイベントをログに記録し、Gi1/0/50 は 1 秒未満でルートポートになります。



回復が遅い階では、デュプレックスとリンクの種類を確認します。



`Shr` は共有を意味します。そのポートは半二重 (または強制) なので、RSTP はタイマーを使います。デュプレックスの不一致を直す (インターフェイスのレッスンを参照)か、リンクの種類を強制します。インターフェイスで `spanning-tree link-type point-to-point` を設定してください。

### 役割に影響を与える

1 本のアップリンクを優先するためにコストを変更するか、同点の決着をつけるためにポートプライオリティを変更します。



ルートポートの選択を変えるには、上流のスイッチから BPDU を受け取るポートでコストを使います。同じ隣接機器が 2 本の並列リンクにいる同点の決着には、上流スイッチのポートでポートプライオリティを使います。並列リンクには、EtherChannel を使うのが望ましいです。

## よくある落とし穴

- **`BLK` を従来のブロッキング状態だと読む。** RSTP では、それはディスカーディングを意味します。
- **役割と状態を混同する。** 指定ポートが同期の間、一時的にディスカーディングになることがあります。
- **共有 (Shr) のリンクを無視する。** それは半二重と遅い収束を示します。
- **間違った側でコストを変更する。** コストは、ルートに向かって受信するポートで適用されます。
- **ホストのポートで PortFast を忘れる。** それらはハンドシェイクを行い、トポロジをフラップさせることがあります。
- **ルートブリッジにはルートポートがあると思い込む。** ルートブリッジにはルートポートがありません。そのすべてのポートは指定ポートです。

## 試験のポイント

- ポートの役割を挙げ、トポロジとコストから、どのポートがルート、指定、代替かを決める。
- RSTP のポートの状態を挙げ、802.1D の状態と比べる。
- `show spanning-tree` の出力を読み、各ポートの役割と状態を見つける。
- 高速な収束を引き起こすものと、遅くするもの (共有リンク) を知る。

## まとめ

- 役割: ルート、指定、代替、バックアップ。ルートブリッジは指定ポートだけを持ちます。
- 状態: ディスカーディング、ラーニング、フォワーディング。
- 提案と合意は、ポイントツーポイントのリンクで高速な収束をもたらします。
- エッジ (PortFast) のポートはすぐに転送します。半二重のリンクはタイマーにフォールバックします。
- `show spanning-tree vlan <id>` は、各ポートの役割、状態、コスト、リンクの種類を表示します。

### RSTP Proposal/Agreement と PortFast

full-duplex の switch 間 `P2p` link では Proposal/Agreement BPDU を交換し、他の non-edge designated port を短時間同期 block して loop を防いだ後、15 秒ずつの Listening/Learning timer なしで FWD に移ります。PC/server の PortFast `P2p Edge` は sync block から除外され、上位 link の切替中も forwarding を維持します。edge host の reboot は不要な TCN を campus に広げません。

`Altn` は別 switch 経由の Root への backup path です。`Back` は同じ switch が hub/shared segment に二重接続され、自分自身からより良い BPDU を受ける場合の backup です。直接 fiber loss は即時検知できますが、media converter が link を up/up に保ったまま BPDU を落とすと 3 x 2 秒の Hello、合計 6 秒を待ちます。classic 802.1D の Max Age 20 秒より短いものの、物理断より遅れます。

### change window の確認

Floor 5 の duplex mismatch を修正した後、`show interfaces Gi1/0/49 status` で full duplex、`show spanning-tree vlan 10` で Type `P2p`、Gi1/0/49 `Root FWD`、Gi1/0/50 `Altn BLK` を確認します。VLAN 10 と VLAN 30 は per-VLAN tree のため別々に確認します。Root Bridge に Root Port はありません。`BLK` は Rapid PVST+ では Discarding 表示です。port-priority tie-breaker は local receiving port でなく upstream sender port の値を比較します。

:::predict `SW-A` は non-root です。Gi1/0/49 は DS1 へ cost 4、Gi1/0/50 は DS2 経由で total cost 6 です。role/state は何ですか？
Gi1/0/49 は Root / FWD、Gi1/0/50 は Altn / BLK です。低い root path cost 4 が選ばれます。
:::

:::warning Rapid PVST+ port role と state の注意
- Root Bridge には Root Port がありません。有効 port は Designated です。
- Alternate は別 switch 経由の backup、Backup は同じ shared segment 上の自 switch の backup です。
- half-duplex uplink は `Shr` となり Proposal/Agreement を使えず、遅い 802.1D timer へ戻ります。
- equal-cost uplink の tie-breaker は upstream sender の BID、port priority、port number です。
:::

:::exam-lens CCNA 200-301 v2.0 objective 2.5 RSTP roles and states
- Root、Designated、Alternate、Backup role を root path cost と sender BID/priority/port number で判定します。
- Discarding/`BLK`、Learning/`LRN`、Forwarding/`FWD` を 802.1D state と対応させます。
- `P2p`、`Shr`、`P2p Edge` と Proposal/Agreement、6 秒 BPDU loss detection を読みます。
:::


```oca-walkthrough
{
  "id": "ccna-l-2-5b-rstp-flow",
  "mode": "flow",
  "title": "Rapid PVST+ の port role 選出と Alternate port の即時 failover",
  "caption": "SW-F2 が Gi1/0/49 を Root (FWD)、Gi1/0/50 を Alternate (Discarding) に選び、primary fiber 障害時に sub-second で後者を Root (FWD) へ昇格する流れを確認します。",
  "trademark": "Original OpenCert Academy instructional diagram based on IEEE 802.1w Rapid Spanning Tree and Cisco Rapid PVST+. Cisco and CCNA are registered trademarks of Cisco Systems, Inc.",
  "nodes": [
    {
      "id": "ds1",
      "label": "DS1 (Root Bridge)",
      "sub": "Priority 4106 | 全 port は Desg FWD"
    },
    {
      "id": "ds2",
      "label": "DS2 (secondary)",
      "sub": "Priority 8202 | DS1 経由で Root へ"
    },
    {
      "id": "swf2",
      "label": "SW-F2 (access)",
      "sub": "Priority 32778 | P2p uplinks"
    },
    {
      "id": "edge",
      "label": "Host edge ports",
      "sub": "Gi1/0/1-2 Desg FWD (P2p Edge)"
    }
  ],
  "edges": [
    {
      "from": "ds1",
      "to": "ds2"
    },
    {
      "from": "ds1",
      "to": "swf2"
    },
    {
      "from": "ds2",
      "to": "swf2"
    },
    {
      "from": "swf2",
      "to": "edge"
    }
  ],
  "steps": [
    {
      "active": [
        "ds1"
      ],
      "label": "Step 1: DS1 が Root Bridge に選出。全 port は Designated FWD",
      "note": "DS1 は最小の Bridge ID (4106) です。Root Bridge に Root Port はなく、有効な port は Designated Forwarding です。"
    },
    {
      "active": [
        "ds1",
        "ds2",
        "swf2"
      ],
      "label": "Step 2: SW-F2 は Gi1/0/49 を Root FWD、Gi1/0/50 を Altn BLK に選出",
      "note": "Gi1/0/49 から DS1 へは cost 4、Gi1/0/50 から DS2 経由では合計 cost 6 です。後者を Alternate (Discarding/BLK) に保ちます。"
    },
    {
      "active": [
        "swf2",
        "edge"
      ],
      "label": "Step 3: Host port は PortFast (P2p Edge) で稼働",
      "note": "Gi1/0/1-2 は edge port なので即時 FWD になり、PC reboot で STP sync や topology change flush を起こしません。"
    },
    {
      "active": [
        "ds2",
        "swf2"
      ],
      "label": "Step 4: primary fiber 断。Altn Gi1/0/50 が即時 Root FWD へ",
      "note": "Gi1/0/49 が down するか 2 秒の BPDU を 3 回連続で失うと、RSTP は 30 秒待たずに Gi1/0/50 を Root FWD に昇格します。"
    }
  ]
}
```


```text
SW-F5# show spanning-tree vlan 10 | include Shr
Gi1/0/49            Root FWD 4         128.49   Shr
```


```text
SW-F2# show spanning-tree vlan 10
Interface           Role Sts Cost      Prio.Nbr Type
------------------- ---- --- --------- -------- --------------------
Gi1/0/1             Desg FWD 4         128.1    P2p Edge
Gi1/0/49            Root FWD 4         128.49   P2p
Gi1/0/50            Altn BLK 4         128.50   P2p
```
