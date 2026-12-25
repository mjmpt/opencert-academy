---
id: ccna-l-2.5
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.5]
lang: ja
title: "スパニングツリーの基礎: ループが起きる理由、ルートブリッジの選出、Rapid PVST+ の設定"
summary: "レイヤ2のループがネットワークに何をするか、スイッチがルートブリッジになる仕組み、パスコストとプライオリティがトポロジをどう決めるか、そして Rapid PVST+ の設定と確認の方法を説明します。"
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.1Q/10323/
    title: "IEEE 802.1Q, Bridges and Bridged Networks"
    checked: 2026-11-23
    expect: ["Bridges and Bridged Networks"]
  - url: https://standards.ieee.org/ieee/802.3/10422/
    title: "IEEE 802.3, Standard for Ethernet"
    checked: 2026-11-23
    expect: ["Ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 学内ネットワーク障害の事後検証: unmanaged switch の loop と古い closet switch の root 選出
ある学校のネットワークは、教員が小さな管理されていないスイッチを壁の 2 つのポートに接続したときに、完全に麻痺しました。別の件では、ルートブリッジが、クローゼットにある古いアクセススイッチであることが判明しました。最も小さい MAC アドレスを持っていたためです。コアが常にルートになり、トポロジが予測可能になるように、スパニングツリーを設計し直す必要があります。
:::


## レイヤ2ループがネットワークを停止させる理由と STP の種類

### スパニングツリーが存在する理由

冗長なレイヤ2のリンクはループを作ります。Ethernet のフレームには TTL がないため、ブロードキャストは永遠に回り続け、すべてのスイッチで増殖し、すべてのリンクを埋め尽くします。これが**ブロードキャストストーム**です。同じ送信元が 2 つのポートで見えるため、MAC アドレステーブルもフラップします。スパニングツリーは、冗長なポートをブロックし、アクティブな経路が故障した場合にはブロックを解除することで、ループのない論理的なツリーを作ります。

### スパニングツリーのバージョン

| バージョン | 標準 | インスタンス | 収束 |
|---|---|---|---|
| **PVST+** | Cisco、802.1D ベース | VLAN ごとに 1 つ | 30 から 50 秒 |
| **Rapid PVST+** | Cisco、802.1w (RSTP) ベース | VLAN ごとに 1 つ | 数秒 |
| **MSTP** | IEEE 802.1s | インスタンスごとに複数の VLAN | 高速 |

Rapid PVST+ は、試験で扱うバージョンであり、Cisco のキャンパスネットワークでの既定の推奨です。`spanning-tree mode rapid-pvst` で設定します。新しい Catalyst のソフトウェアは、既定で Rapid PVST+ を使いますが、`show spanning-tree summary` で確認してください。

### ブリッジ ID とルートの選出

各スイッチは、VLAN ごとに**ブリッジ ID** を持ちます。これは、16 ビットのプライオリティとスイッチの MAC アドレスからなります。PVST+ では、プライオリティのフィールドに、設定されたプライオリティと VLAN 番号 (システム ID 拡張) が入ります。そのため、既定値は VLAN 1 で 32769 (32768 と 1 の合計)、VLAN 10 で 32778 と表示されます。プライオリティは 4096 単位で設定します。

すべてのスイッチは、2 秒ごと (hello タイム) に **BPDU** (ブリッジプロトコルデータユニット) を送ります。**最も小さいブリッジ ID** を持つスイッチが勝ち、その VLAN の**ルートブリッジ**になります。まずプライオリティが比較され、次に MAC アドレスが比較されます。既定のプライオリティでは、最も小さい MAC アドレスを持つスイッチが勝ちます。それは多くの場合、最も古いハードウェアです。学校で起きたのはこれでした。

### ルートを制御する



`root primary` は、プライオリティを 24576 に設定します (必要なら現在のルートより低くなるように)。`root secondary` は 28672 に設定します。コアには 4096、バックアップのコアには 8192 といった明示的なプライオリティを設定するほうが分かりやすく、自動的には変わりません。

### パスコスト

ルートではない各スイッチは、ルートまでの最良の経路を、**ルートパスコスト** (経路に沿ったポートコストの合計) が最も低いもので見つけます。Catalyst スイッチは既定で **short** のパスコスト方式を使います。**long** の方式 (`spanning-tree pathcost method long`) は、高速なリンクに対してより細かい値を与えます。

| リンク速度 | Short (既定) | Long |
|---|---|---|
| 10 Mbps | 100 | 2,000,000 |
| 100 Mbps | 19 | 200,000 |
| 1 Gbps | 4 | 20,000 |
| 10 Gbps | 2 | 2,000 |

ドメイン内のすべてのスイッチは、同じ方式を使うべきです。EN の campus design では DS1 が VLAN 10/20 の primary root、DS2 が VLAN 30 の primary root で、各 switch の priority は 4096 の倍数です。

同点は、送信側のブリッジ ID が最も小さいもの、次に送信側のポートプライオリティが最も小さいもの、次にポート番号が最も小さいもので決まります。トラフィックを誘導するために、ポートで `spanning-tree vlan 10 cost 10000` を使うと、VLAN ごとにコストを変更できます。また、異なるスイッチを異なる VLAN のルートにすることで、2 本のアップリンクの間で VLAN の負荷を分散できます。

## VLAN ごとの Root Bridge 設計と `show spanning-tree` による確認

学校の campus change では、DS1 が VLAN 10 と 20 の root、DS2 が VLAN 30 の root になるように設計します。各 switch を Rapid PVST+ にそろえ、priority 4096 と 8192 を VLAN ごとに設定して、root の負荷を分散します。



確認します。



重要な行は、「This bridge is the root」と、プライオリティ 4106 (4096 に VLAN 10 を加えたもの) です。アクセススイッチでは、同じコマンドがルートのアドレスと、そこへ至るポート (ルートポート) をコストとともに表示します。



アクセススイッチはルートではなく、ルートへの経路は Gi1/0/49 を通ります。すべての VLAN の要約は次のとおりです。



アクセススイッチが、ある VLAN のルートとして自分を表示している場合、誰かがプライオリティを変更したか、不正なスイッチが現れています。次のレッスンでは、ポートの役割と状態を説明し、その次のレッスンで保護を扱います。

### Root Path Cost と upstream の tie-breaker

non-root switch は、各 path の cumulative Root Path Cost を比較し、合計が最小の経路を選びます。BPDU が到着した側の ingress port cost を加算します。例えば DS1 へ直結する 1 Gbps の cost 4 は、DS2 まで 10 Gbps の cost 2 でも DS2 から DS1 への 100 Mbps cost 19 が加わる経路、合計 21 より優先されます。同じ cost なら、順に送信側 Bridge ID、送信側 port priority、送信側 port number の小さいものを選びます。最後の 2 項目は同じ隣接 switch への parallel cable がある場合にも区別できます。

short cost と long cost の値を switch 間で混在させると比較の尺度が一致せず、遅い link が選ばれる可能性があります。2 台以上を通る path では各区間の cost を足し、同じ path-cost method が全 Layer 2 domain で使われていることを確認します。change window では全 switch の `show spanning-tree summary`、各 VLAN の root 所有、access switch の Root Port と cost、5 分間の TCN 発生を確認し、結果を ticket に残します。

### トポロジ変更を読む

よくある苦情は、MAC テーブルがフラッシュされ、接続が一時的に切れるというものです。`show spanning-tree detail | include occurr|from` を確認してください。これは、トポロジ変更が何回起きたか、そして最後の変更がどのポートから来たかを一覧します。PortFast のないフラップするホストのポートが、通常の原因です。

## change window での検証と試験の判断

STP 標準化の change window では、全 switch の `show spanning-tree summary` が `Switch is in rapid-pvst mode` を示し、legacy 802.1D への fallback がないことを確認します。`show spanning-tree vlan 10,20,30` で DS1 が VLAN 10/20、DS2 が VLAN 30 の root であること、5 分間の soak 中に `show spanning-tree detail | include occurr|from` の TCN spike がないことも記録します。試験では 4096 の倍数でない priority、同じ VLAN で 2 台に `root primary` を設定する答え、MAC address を priority より先に比べる説明を除外します。

## DS1/DS2 の per-VLAN root 設定と確認

```text
! DS1: primary root for VLANs 10 & 20, secondary for VLAN 30
DS1(config)# spanning-tree mode rapid-pvst
DS1(config)# spanning-tree vlan 10,20 priority 4096
DS1(config)# spanning-tree vlan 30 priority 8192

! DS2: primary root for VLAN 30, secondary for VLANs 10 & 20
DS2(config)# spanning-tree mode rapid-pvst
DS2(config)# spanning-tree vlan 30 priority 4096
DS2(config)# spanning-tree vlan 10,20 priority 8192
```

```text
DS1# show spanning-tree vlan 10
VLAN0010
  Spanning tree enabled protocol rstp
  Root ID    Priority    4106
             Address     0cd2.9a41.1100
             This bridge is the root
  Bridge ID  Priority    4106   (priority 4096 sys-id-ext 10)
             Address     0cd2.9a41.1100

SW-F2# show spanning-tree vlan 10
  Root ID    Priority    4106
             Address     0cd2.9a41.1100
             Cost        4
             Port        49 (GigabitEthernet1/0/49)
```

:::predict VLAN 20 の Root Bridge を確認前に決めてください。
Switch A は priority 32768、MAC `0001.aaaa.1111`、Switch B は priority 8192、MAC `ffff.9999.8888`、Switch C は priority 8192、MAC `00aa.1111.2222` です。System ID Extension を加えると A は 32788、B と C は 8212 です。最小 priority の B と C を比べ、MAC が小さい Switch C が Root Bridge になります。
:::

:::warning STP root election と設定でよくある誤り
- `root primary` は現在の競合状態に応じて priority を設定する macro です。固定設計では明示的な priority と実際の Bridge ID を確認します。
- root の選出は VLAN ごとです。VLAN 10 の結果を VLAN 20 にそのまま当てはめません。
- root port は root bridge 側の port ではありません。各 non-root switch が root へ向かう最良の port を選びます。
- 冗長 link を変更する前に、STP の役割・状態と change plan を確認します。PortFast は end host の edge port に限定します。
:::

:::exam-lens CCNA 200-301 v2.0 objective 2.5 STP basics
- loop が broadcast storm と MAC flapping を起こす理由を説明します。
- Bridge ID、System ID Extension、priority、MAC address の順で Root Bridge election を判断します。
- root path cost と tie-breaker を読み、Rapid PVST+ の設定後に VLAN ごとの Root/Root Port と forwarding state を検証します。
:::
