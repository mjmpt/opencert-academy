---
id: ccna-l-2.5
exam: ccna-v2
lang: ja
title: "スパニングツリーの基礎: ループが起きる理由、ルートブリッジの選出、Rapid PVST+ の設定"
summary: "レイヤ2のループがネットワークに何をするか、スイッチがルートブリッジになる仕組み、パスコストとプライオリティがトポロジをどう決めるか、そして Rapid PVST+ の設定と確認の方法を説明します。"
---

## シナリオ

ある学校のネットワークは、教員が小さな管理されていないスイッチを壁の 2 つのポートに接続したときに、完全に麻痺しました。別の件では、ルートブリッジが、クローゼットにある古いアクセススイッチであることが判明しました。最も小さい MAC アドレスを持っていたためです。コアが常にルートになり、トポロジが予測可能になるように、スパニングツリーを設計し直す必要があります。

## 押さえておくべきこと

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

```
spanning-tree vlan 10,20,30 root primary
spanning-tree vlan 10,20,30 root secondary
spanning-tree vlan 10 priority 4096
```

`root primary` は、プライオリティを 24576 に設定します (必要なら現在のルートより低くなるように)。`root secondary` は 28672 に設定します。コアには 4096、バックアップのコアには 8192 といった明示的なプライオリティを設定するほうが分かりやすく、自動的には変わりません。

### パスコスト

ルートではない各スイッチは、ルートまでの最良の経路を、**ルートパスコスト** (経路に沿ったポートコストの合計) が最も低いもので見つけます。Catalyst スイッチは既定で **short** のパスコスト方式を使います。**long** の方式 (`spanning-tree pathcost method long`) は、高速なリンクに対してより細かい値を与えます。

| リンク速度 | Short (既定) | Long |
|---|---|---|
| 10 Mbps | 100 | 2,000,000 |
| 100 Mbps | 19 | 200,000 |
| 1 Gbps | 4 | 20,000 |
| 10 Gbps | 2 | 2,000 |

ドメイン内のすべてのスイッチは、同じ方式を使うべきです。

同点は、送信側のブリッジ ID が最も小さいもの、次に送信側のポートプライオリティが最も小さいもの、次にポート番号が最も小さいもので決まります。トラフィックを誘導するために、ポートで `spanning-tree vlan 10 cost 10000` を使うと、VLAN ごとにコストを変更できます。また、異なるスイッチを異なる VLAN のルートにすることで、2 本のアップリンクの間で VLAN の負荷を分散できます。

## 実際の仕組み

学校の設計です。DS1 は VLAN 10 と 20 のルート、DS2 は VLAN 30 のルートで、ほかはバックアップです。

```
DS1(config)# spanning-tree mode rapid-pvst
DS1(config)# spanning-tree vlan 10,20 priority 4096
DS1(config)# spanning-tree vlan 30 priority 8192

DS2(config)# spanning-tree mode rapid-pvst
DS2(config)# spanning-tree vlan 30 priority 4096
DS2(config)# spanning-tree vlan 10,20 priority 8192
```

確認します。

```
DS1# show spanning-tree vlan 10
VLAN0010
  Spanning tree enabled protocol rstp
  Root ID    Priority    4106
             Address     0cd2.9a41.1100
             This bridge is the root
             Hello Time   2 sec  Max Age 20 sec  Forward Delay 15 sec

  Bridge ID  Priority    4106   (priority 4096 sys-id-ext 10)
             Address     0cd2.9a41.1100
             Hello Time   2 sec  Max Age 20 sec  Forward Delay 15 sec
             Aging Time  300 sec

Interface           Role Sts Cost      Prio.Nbr Type
------------------- ---- --- --------- -------- --------------------
Gi1/0/1             Desg FWD 4         128.1    P2p
Te1/1/1             Desg FWD 2         128.25   P2p
Po1                 Desg FWD 3         128.4096 P2p
```

重要な行は、「This bridge is the root」と、プライオリティ 4106 (4096 に VLAN 10 を加えたもの) です。アクセススイッチでは、同じコマンドがルートのアドレスと、そこへ至るポート (ルートポート) をコストとともに表示します。

```
SW-F2# show spanning-tree vlan 10
  Root ID    Priority    4106
             Address     0cd2.9a41.1100
             Cost        4
             Port        49 (GigabitEthernet1/0/49)
```

アクセススイッチはルートではなく、ルートへの経路は Gi1/0/49 を通ります。すべての VLAN の要約は次のとおりです。

```
SW-F2# show spanning-tree summary
Switch is in rapid-pvst mode
Root bridge for: none
```

アクセススイッチが、ある VLAN のルートとして自分を表示している場合、誰かがプライオリティを変更したか、不正なスイッチが現れています。次のレッスンでは、ポートの役割と状態を説明し、その次のレッスンで保護を扱います。

### トポロジ変更を読む

よくある苦情は、MAC テーブルがフラッシュされ、接続が一時的に切れるというものです。`show spanning-tree detail | include occurr|from` を確認してください。これは、トポロジ変更が何回起きたか、そして最後の変更がどのポートから来たかを一覧します。PortFast のないフラップするホストのポートが、通常の原因です。

## よくある落とし穴

- **既定のプライオリティのままにする。** 最も古い、MAC が最も小さいスイッチがルートになり、トラフィックが悪い経路を通ります。
- **偶然に VLAN ごとに異なるルートになる。** VLAN 1 だけでなく、すべての VLAN を確認してください。
- **モードを混在させる。** 古いモードのスイッチとのリンクでは、Rapid PVST+ は遅い PVST+ の動作にフォールバックします。
- **4096 の倍数ではないプライオリティを設定する。** IOS はそれを拒否します。
- **許可リストで VLAN をブロックし、なぜスパニングツリーがそのポートを別扱いするのかと不思議に思う。** スパニングツリーは、トランク上で VLAN ごとに動作します。
- **2 台のスイッチで root primary を使い、それが対になっていると考える。** 1 台には `root primary`、もう 1 台には `root secondary` を使ってください。

## 試験のポイント

- ループの影響とスパニングツリーの役割を説明する。
- ブリッジ ID からルートを特定する。プライオリティが先、MAC が次。
- システム ID 拡張とパスコストの影響を計算する。
- `spanning-tree mode rapid-pvst`、プライオリティ、root primary と secondary を設定し、`show spanning-tree` を読む。

## まとめ

- レイヤ2のループは、ブロードキャストストームと MAC のフラップを起こします。スパニングツリーは冗長な経路をブロックします。
- Rapid PVST+ は、VLAN ごとに 802.1w を動かし、数秒で収束します。
- 最も小さいブリッジ ID (プライオリティ、次に MAC) がルートになります。プライオリティは 4096 単位で変わり、VLAN 番号を含みます。
- パスコストは、ポートコストの合計です。速いリンクほどコストが小さくなります。
- ルートは意図的に設定してください。primary を 1 台、secondary を 1 台です。
