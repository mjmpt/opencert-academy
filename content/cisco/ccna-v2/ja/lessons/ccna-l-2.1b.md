---
id: ccna-l-2.1b
exam: ccna-v2
lang: ja
title: "802.1Q トランク: タグ付け、ネイティブ VLAN、許可する VLAN、DTP、ルータオンアスティック"
summary: "トランクが 1 本のリンクで複数の VLAN をどう運ぶか、設定と確認の方法、そしてネイティブ VLAN の不一致や枝刈りされた VLAN リストで何が問題になるかを説明します。"
---

## シナリオ

月曜日に 2 台のスイッチが接続されました。それ以来、2 階の VLAN 30 のユーザーは、データセンターのサーバに到達できませんが、VLAN 10 と 20 は動いています。syslog には、ネイティブ VLAN の不一致に関するメッセージが繰り返し出ています。支店でも、1 本のルータのリンクで 3 つの VLAN 間をルーティングしているため、その設定も確認する必要があります。

## 押さえておくべきこと

### トランクの役割

**トランク**は、1 本のリンクで複数の VLAN のトラフィックを運びます。IEEE 802.1Q は、Ethernet フレームのヘッダに 4 バイトの**タグ**を挿入します。このタグには 12 ビットの VLAN ID が入ります (使用可能なのは 1 から 4094、標準範囲は 1 から 1005、IOS では 1006 から 4094 が拡張範囲)。受信したスイッチはタグを読み、フレームを正しい VLAN に入れます。

### ネイティブ VLAN

トランク上の 1 つの VLAN は、**タグなし**にできます。これが**ネイティブ VLAN**です。その VLAN のフレームはタグなしでトランクを通り、トランクで受信したタグなしのフレームは、その VLAN に入ります。既定は VLAN 1 です。トランクの両端は、ネイティブ VLAN を一致させる必要があります。不一致は次の原因になります。

- ある VLAN のフレームが、別の VLAN に入ってしまう (VLAN の漏えい)。
- ログに「native VLAN mismatch discovered」などの CDP や Spanning Tree のメッセージが出る。

よい方法は、すべてのトランクでネイティブ VLAN を未使用のもの (たとえば 999) に変更し、ユーザーのトラフィックに VLAN 1 を使わないことです。両端は一致している必要があります。

### 許可する VLAN リストと枝刈り

既定では、トランクはすべての VLAN 1 から 4094 を許可します。`switchport trunk allowed vlan` でリストを制限できます。これは、不要なトラフィックを減らし、到達性を制御するために使われます。よくある障害は 2 つです。

- 片端の許可リストに VLAN がない。その VLAN はそのトランクを通りません。
- `switchport trunk allowed vlan 30` を使い、`switchport trunk allowed vlan add 30` を使わない。前者は、リスト全体を置き換えてしまいます。

### ダイナミックトランキングプロトコル

**DTP** は、トランキングをネゴシエートする Cisco のプロトコルです。

| モード | 動作 |
|---|---|
| `dynamic auto` | 相手が要求した場合にだけトランクになる |
| `dynamic desirable` | 相手にトランクになるよう要求する |
| `trunk` | 常にトランクになる。それでも DTP フレームは送る |
| `access` | 常にアクセス |
| `nonegotiate` | DTP フレームを送らない。`trunk` または `access` と併用する |

2 つの `dynamic auto` のポートは、トランクになりません。よい方法は、トランクには `switchport mode trunk` と `switchport nonegotiate` を明示的に設定し、ホストのポートには `switchport mode access` を設定して、どのポートもネゴシエートしないようにすることです。

ISL と 802.1Q の両方をサポートするプラットフォームでは、`switchport mode trunk` の前に `switchport trunk encapsulation dot1q` が必要です。現在の多くの Catalyst スイッチは 802.1Q だけをサポートしており、そのコマンドを受け付けず、必要ともしません。

### ルータオンアスティック

単一のトランクリンクを持つルータは、VLAN ごとに 1 つの**サブインターフェイス**を使って VLAN 間をルーティングできます。サブインターフェイスは VLAN のタグを運び、ゲートウェイアドレスを持ちます。

## 実際の仕組み

まず、データセンターのトランクを修正します。両方のスイッチで次のように設定します。

```
SW-F2(config)# interface GigabitEthernet1/0/49
SW-F2(config-if)# description TRUNK-TO-DC
SW-F2(config-if)# switchport mode trunk
SW-F2(config-if)# switchport nonegotiate
SW-F2(config-if)# switchport trunk native vlan 999
SW-F2(config-if)# switchport trunk allowed vlan 10,20,30,999
```

確認します。

```
SW-F2# show interfaces trunk
Port        Mode         Encapsulation  Status        Native vlan
Gi1/0/49    on           802.1q         trunking      999

Port        Vlans allowed on trunk
Gi1/0/49    10,20,30,999

Port        Vlans allowed and active in management domain
Gi1/0/49    10,20,30,999

Port        Vlans in spanning tree forwarding state and not pruned
Gi1/0/49    10,20,30,999
```

4 つのブロックは、4 つの問いに答えます。モードとネイティブ VLAN。許可リスト。許可されていて、かつ VLAN データベースにも存在するもの。そして Spanning Tree で転送状態にあるもの。VLAN 30 は、作成されていない場合や Spanning Tree がブロックしている場合に、3 番目または 4 番目のブロックから欠けます。

先ほどの障害では、1 台目のスイッチが `10,20` だけを許可していました。VLAN 30 を追加します。

```
SW-DC(config-if)# switchport trunk allowed vlan add 30
```

もう一方の端を `show interfaces trunk` で確認し、ネイティブ VLAN を `show interfaces GigabitEthernet1/0/49 switchport` で確認してください。不一致は、CDP の隣接機器の詳細とログにも現れます。

```
%CDP-4-NATIVE_VLAN_MISMATCH: Native VLAN mismatch discovered on GigabitEthernet1/0/49 (1), with SW-DC GigabitEthernet1/0/1 (999).
```

### 支店のルータオンアスティック

```
BR1(config)# interface GigabitEthernet0/0/1
BR1(config-if)# no shutdown
BR1(config-if)# interface GigabitEthernet0/0/1.10
BR1(config-subif)# encapsulation dot1Q 10
BR1(config-subif)# ip address 10.2.10.1 255.255.255.0
BR1(config-subif)# interface GigabitEthernet0/0/1.20
BR1(config-subif)# encapsulation dot1Q 20
BR1(config-subif)# ip address 10.2.20.1 255.255.255.0
BR1(config-subif)# interface GigabitEthernet0/0/1.99
BR1(config-subif)# encapsulation dot1Q 99 native
BR1(config-subif)# ip address 10.2.99.1 255.255.255.0
```

物理インターフェイスには IP アドレスがありません。サブインターフェイスの `native` キーワードは、タグなしのフレームを扱います。スイッチ側は、一致するネイティブ VLAN と許可リストを持つトランクです。ルータで `show ip interface brief` と `show vlans` を使って確認します。VLAN 間のすべてのトラフィックは、同じ物理リンクを 2 回通るため、このリンクがスループットを制限します。

### タグの見た目

802.1Q のタグは、2 バイトのタグプロトコル識別子 (値 0x8100) と 2 バイトのタグ制御フィールドを追加します。制御フィールドには、3 ビットの優先度 (802.1p、QoS に使われる)、1 ビットの廃棄可能性、そして 12 ビットの VLAN ID が入ります。余分な 4 バイトにより、最大フレームサイズは 1518 バイトから 1522 バイトに増えますが、スイッチはこれを設定なしで扱えます。タグを理解しない機器 (古い NIC など) は、大きくなったフレームを giant と見なして破棄することがあります。そのため、トランクを普通のホストのポートに接続してはいけません。

### 通らない VLAN の診断

`show interfaces trunk` の 4 つのブロックに対応する 4 つの問いに答えてください。

1. そのポートはトランキングしているか。`show interfaces trunk` は、トランキングしているポートだけを表示します。ポートが表示されない場合は、モードが誤っているか、DTP の合意ができていません。
2. その VLAN は、この側と相手側の両方の許可リストにあるか。両方のスイッチを比べてください。
3. その VLAN は、両方のスイッチに存在するか。許可されていても作成されていない VLAN は、2 番目のブロックに表示され、3 番目には表示されません。
4. そのトランクで、その VLAN の Spanning Tree は転送状態か。ブロックされたポートは、最後のブロックから欠けます。`show spanning-tree vlan 30` を参照してください。

`show vlan id 30` と `show mac address-table vlan 30` で確認を締めくくります。トランクポートで VLAN 30 の MAC アドレスが学習されていれば、フレームが通っていることが証明されます。

## よくある落とし穴

- **許可する VLAN リストを誤って置き換える。** 稼働中のトランクを編集するときは、`add` と `remove` を使ってください。
- **片端のネイティブ VLAN を 1 のままにする。** 両端を一致させ、VLAN 1 から移行してください。
- **DTP にネゴシエートさせたままにする。** 攻撃者がポートにトランクを要求できます。ホストには `switchport mode access` を使ってください。
- **VLAN を作成し忘れる。** トランクで許可されていてもデータベースにない VLAN は、転送しません。
- **サブインターフェイスの native キーワードを忘れる。** ルータへのタグなしのトラフィックが破棄されます。
- **大量のトラフィックにルータオンアスティックを使う。** 1 本のリンクがボトルネックになります。

## 試験のポイント

- ネイティブ VLAN と許可 VLAN を指定して、802.1Q トランクを設定する。
- `show interfaces trunk` を読み、通らない VLAN を見つける。
- ネイティブ VLAN の不一致と DTP モードの組み合わせの影響を特定する。
- サブインターフェイスと `encapsulation dot1Q` を使って、ルータオンアスティックを設定する。

## まとめ

- トランクは、802.1Q でフレームにタグを付けます。ネイティブ VLAN はタグなしで、両端で一致している必要があります。
- 許可リストは VLAN を制限します。稼働中のリストを安全に変更するには `add` を使います。
- トランクとアクセスポートは明示的に設定し、`nonegotiate` で DTP をオフにします。
- `show interfaces trunk` の 4 つのブロックは、VLAN がどこで止まっているかを示します。
- ルータオンアスティックは、`encapsulation dot1Q` を持つサブインターフェイスを使います。
