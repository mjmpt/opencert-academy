---
id: ccna-l-2.1c
exam: ccna-v2
lang: ja
title: "EtherChannel と LACP: リンクのバンドル、モード、負荷分散、確認"
summary: "LACP で複数のリンクをポートチャネルにまとめる方法、一致させる必要がある設定、トラフィックの分散方法、そして show etherchannel summary の読み方を説明します。"
---

## シナリオ

ディストリビューションスイッチとコアの間のリンクは、1 本の 1 Gbps ポートで、毎朝飽和しています。空きポートがあと 2 つあり、コアにも空きポートが 2 つあります。チームは、Spanning Tree を再設計せずに、より大きな容量と冗長性を求めています。また、ケーブルが故障しても安全な変更にしたいと考えています。LACP を使った EtherChannel を作成します。

## 押さえておくべきこと

### EtherChannel とは

**EtherChannel** (**ポートチャネル**またはリンクアグリゲーショングループとも呼ばれます) は、複数の物理リンクを 1 つの論理リンクにまとめます。IEEE 802.1AX (以前の 802.3ad) が、標準のプロトコルである **LACP** を定義しています。利点は次のとおりです。

- 帯域の増加: 論理リンクは、メンバーの速度の合計を持ちますが、1 つのフローは 1 つのメンバーを使います。
- 冗長性: 1 つのメンバーが故障しても、トラフィックは 1 秒未満で他のメンバーで継続します。
- Spanning Tree では 1 つの論理リンクとして扱われるため、メンバーのリンクがブロックされません。

### ネゴシエーションのプロトコル

| プロトコル | 標準 | モード |
|---|---|---|
| **LACP** | IEEE 802.1AX | `active` (ネゴシエーションを開始)、`passive` (応答するだけ) |
| **PAgP** | Cisco 独自 | `desirable`、`auto` |
| **静的** | なし | `on` (ネゴシエーションなし) |

モードが互換性を持つとき、EtherChannel が形成されます。active と active、active と passive、desirable と desirable、desirable と auto です。passive と passive では形成されません。`on` は `on` とだけ動作します。標準の選択は、両端で `active` の LACP です。ベンダーに依存せず、`on` では検出できない設定の誤りを検出できるためです。

### 一致させる必要があるもの

すべてのメンバーポートは同じ設定を持つ必要があります。そうでないと、バンドルが形成されないか、ポートが停止 (suspended) されます。

- 速度とデュプレックス。
- スイッチポートのモード (アクセスまたはトランク)、アクセス VLAN、またはトランクの許可 VLAN とネイティブ VLAN。
- ルーテッドバンドルの場合、インターフェイスは同じレイヤ3のモードである必要があります。

制限: バンドル内で最大 8 本のアクティブなリンクを使えます (多くのプラットフォームでは、LACP はさらに最大 8 本をスタンバイに保持できます)。スタッキングや仮想スイッチングなどのマルチシャーシ機能をスイッチがサポートしていない限り、すべてのリンクは同じ 2 台の機器に接続されている必要があります。

論理インターフェイス `interface port-channel N` での設定は、すべてのメンバーに適用されます。バンドルを作成した後は、各メンバーではなくそこで設定してください。

### 負荷分散

トラフィックはフローごとにハッシュされるため、1 つのフローは常に 1 つのメンバーを使います。これにより、フレームの順序が保たれます。ハッシュの入力はグローバルに設定され、たとえば `port-channel load-balance src-dst-ip` です。1 つの大きなフローがあると、1 本のリンクがそれを運び、他のリンクは空いたままになります。トラフィックごとに変化するハッシュを選んでください (可能な場合は IP アドレスとポート)。

## 実際の仕組み

Gi1/0/47 と Gi1/0/48 を、トランクとしてコアにバンドルします。

```
DS1(config)# interface range GigabitEthernet1/0/47, GigabitEthernet1/0/48
DS1(config-if-range)# switchport mode trunk
DS1(config-if-range)# switchport trunk allowed vlan 10,20,30
DS1(config-if-range)# channel-group 1 mode active
DS1(config-if-range)# exit
DS1(config)# interface Port-channel1
DS1(config-if)# description UPLINK-TO-CORE
DS1(config-if)# switchport trunk native vlan 999
DS1(config)# port-channel load-balance src-dst-ip
```

反対側は、`channel-group 1 mode active` (または `passive`) と、同じトランクの設定で構成します。確認します。

```
DS1# show etherchannel summary
Flags:  D: down        P: bundled in port-channel
        I: stand-alone s: suspended
        H: Hot-standby (LACP only)
        R: Layer3      S: Layer2
        U: in use      f: failed to allocate aggregator
Number of channel-groups in use: 1
Number of aggregators:           1

Group  Port-channel  Protocol    Ports
------+-------------+-----------+----------------------------------------
1      Po1(SU)         LACP      Gi1/0/47(P)    Gi1/0/48(P)
```

フラグを読みます。`Po1(SU)` は、レイヤ2で使用中であることを示します。メンバーの `(P)` は、バンドルされていることを示します。メンバーが `(s)` と表示される場合、その設定が他のメンバーと異なるため停止されています。`(I)` (stand-alone) は、LACP のパートナーが応答していないことを意味します。`(D)` は down を意味します。

さらに詳しく確認するには次のとおりです。

```
DS1# show etherchannel 1 detail
DS1# show lacp neighbor
DS1# show interfaces Port-channel1
```

`show lacp neighbor` は、パートナーのシステムと状態フラグを表示します。空の場合は、相手側がそのポートで LACP を動かしていないか、モードが `on` です。

### レイヤ3のポートチャネル

2 台のレイヤ3スイッチの間のルーテッドリンクでは、ポートチャネルをルーテッドとして設定します。

```
DS1(config)# interface Port-channel2
DS1(config-if)# no switchport
DS1(config-if)# ip address 10.1.255.5 255.255.255.252
DS1(config)# interface range GigabitEthernet1/0/45, GigabitEthernet1/0/46
DS1(config-if-range)# no switchport
DS1(config-if-range)# channel-group 2 mode active
```

### LACP の情報のやり取り

各側は、すべてのメンバーポートで LACP データユニット (LACPDU) を送ります。既定では 30 秒ごと (slow) または 1 秒ごと (fast) です。LACPDU には、送信側のシステムプライオリティと MAC、ポートのプライオリティと番号、そして「in sync」や「collecting」などのフラグが入ります。両側がパートナーの識別情報に同意すると、ポートはバンドルに参加します。そのため、すべてのメンバーは同じ隣接機器に接続しなければなりません。LACPDU が止まると、3 回の間隔で応答がないと、そのポートは削除され、トラフィックは他のメンバーに移ります。

8 つを超える候補がある場合、システムプライオリティの低い方が、どのポートがアクティブになるかを決めます。通常はプライオリティを変更しないでください。制御する必要がある場合は、`lacp system-priority` でシステムの値を、`lacp port-priority` でポートの値を設定します。数字が小さい方が優先されます。

### 典型的な障害パターン

| `show etherchannel summary` での症状 | 考えられる原因 |
|---|---|
| メンバーのフラグ `(I)` stand-alone | 相手側が LACPDU を送っていない。未設定、passive または `on` の不一致、または別のスイッチに接続されたケーブル |
| メンバーのフラグ `(s)` suspended | その速度、デュプレックス、VLAN、またはトランクの設定が、他のメンバーまたはバンドルと異なる |
| ポートチャネルのフラグ `(SD)` | レイヤ2で down。すべてのメンバーが down か、バンドルされていない |
| ポートチャネルのフラグ `(RU)` | レイヤ3で使用中。ルーテッドバンドルでは想定どおり |
| `Po1(SU)` だがメンバーは 1 つだけ `(P)` | 2 本目のリンクが down か、そのパートナーポートがバンドルにない |

もう 1 つの静かな問題の原因は、**一貫性のないチャネルでの Spanning Tree** です。スイッチ同士が、どのポートがバンドルされているかについて一致していないと、Spanning Tree はリンクを別々のものと見なし、1 本をブロックします。あるいは、ループが発生することもあります。これが `on` モードが危険な理由です。`show spanning-tree interface Port-channel1` を使って、Spanning Tree が 1 つのポートとして見ていることを確認してください。

### エッジのホスト

NIC を 2 つ持つサーバやアプライアンスも、LACP を使えます。スイッチ側では、ホスト向けのポートに、同じ VLAN の設定で `channel-group` を使います。ホストも LACP (802.3ad) を使うように設定する必要があります。

## よくある落とし穴

- **メンバーの設定が一致しない。** VLAN リストが異なるポートは停止され、バンドルは帯域が足りなくなります。
- **両側で passive。** チャネルは決して形成されません。
- **片側が `on`、もう片側が LACP。** バンドルが形成されず、片側だけがバンドルすると、ループが発生することがあります。
- **バンドルが形成された後にメンバーを設定する。** 変更はポートチャネルのインターフェイスで行うべきです。
- **1 つのフローがすべてのリンクを使うと期待する。** 1 つのフローは 1 つのメンバーに留まります。フローを増やすか、ハッシュを変更してください。
- **速度を混在させる。** メンバーは同じ速度で動く必要があります。

## 試験のポイント

- LACP を設定し、互換性のあるモードを選ぶ。
- メンバー間で一致させる必要がある設定を挙げる。
- `show etherchannel summary` のフラグ (SU、P、s、D、I) を読む。
- 1 つのフローがすべてのメンバーを使わない理由と、負荷分散の方式が分散にどう影響するかを説明する。

## まとめ

- EtherChannel は、複数のリンクを 1 つの論理リンクおよび 1 つの Spanning Tree ポートにまとめます。
- LACP (IEEE 802.1AX) は active と passive を使います。PAgP は desirable と auto を使います。`on` は静的です。
- メンバーは速度、デュプレックス、スイッチポートの設定が一致している必要があります。
- トラフィックは、グローバルに選ばれたハッシュにより、フローごとに分散されます。
- `show etherchannel summary` で、各メンバーがバンドルされているかを確認できます。
