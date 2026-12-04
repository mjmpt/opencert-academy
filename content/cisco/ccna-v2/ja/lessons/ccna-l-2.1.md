---
id: ccna-l-2.1
exam: ccna-v2
lang: ja
title: "レイヤ2とレイヤ3のインターフェイス: スイッチポート、ルーテッドポート、SVI、マルチレイヤスイッチでの VLAN 間ルーティング"
summary: "スイッチポートとルーテッドポートの違い、SVI が VLAN にゲートウェイを与える仕組み、そして VLAN 間ルーティングを構築し確認するためのコマンドを説明します。"
---

## シナリオ

新しいオフィスには、社員用の VLAN 10 と、プリンタ用の VLAN 20 があります。VLAN 10 のユーザーは、VLAN 同士をルーティングするものがないため、印刷できません。ディストリビューションスイッチはマルチレイヤスイッチで、エッジルータへのリンクは、VLAN を使わない普通のルーテッドリンクにする予定です。ゲートウェイを作成し、ルーティングを有効にして、ルータへのリンクをルーテッドポートにする必要があります。

## 押さえておくべきこと

### レイヤ2のポートかレイヤ3のポートか

Catalyst スイッチでは、すべての物理ポートは既定で**スイッチポート**です。スイッチポートは VLAN に属し、MAC アドレスを学習し、IP アドレスを持ちません。**ルーテッドポート**は、`no switchport` を使って、物理ポートをレイヤ3のインターフェイスに変換したものです。IP アドレスを持ち、VLAN には属さず、そのリンクでは Spanning Tree を動かしません。

| 機能 | スイッチポート (レイヤ2) | ルーテッドポート (レイヤ3) |
|---|---|---|
| 設定方法 | `switchport` (既定) | `no switchport` |
| IP アドレス | なし | あり |
| VLAN | アクセスまたはトランク | なし |
| Spanning Tree | あり | なし |
| 一般的な用途 | ホスト、AP、同じ VLAN ドメイン内のスイッチ間リンク | ルータ、ファイアウォール、別の L3 スイッチへのリンク |

ディストリビューションスイッチとコア間のルーテッドリンクは、現代のキャンパス設計では普通です。そのリンクで Spanning Tree を避け、ブロードキャストドメインを制限できるためです。

### スイッチ仮想インターフェイス

**SVI** (スイッチ仮想インターフェイス) は、VLAN 用の仮想的なレイヤ3のインターフェイスです。`interface vlan <id>` で作成します。その VLAN 内のホストのデフォルトゲートウェイとして動作します。SVI が `up/up` になるには、次の 3 つが成り立つ必要があります。

1. その VLAN が VLAN データベースに存在する。
2. その VLAN 内の少なくとも 1 つのポートが起動している。アクセスポートで VLAN に属しているか、その VLAN を運ぶトランクである。
3. SVI が shutdown されていない。

スイッチが SVI 同士をルーティングするには、`ip routing` も必要です。これがないと、スイッチは SVI を持ち、ping にも応答しますが、それらの間でトラフィックを転送しません。

### VLAN 間ルーティングの方法

| 方法 | 動作 | 使われる場面 |
|---|---|---|
| 従来型、VLAN ごとにルータのインターフェイスを 1 つ | VLAN ごとに物理リンクを 1 本 | 廃止された方式 |
| **ルータオンアスティック** | サブインターフェイスを VLAN ごとに持つルータへの 1 本のトランク | 小規模な支店。次のレッスンで扱う |
| **SVI を持つマルチレイヤスイッチ** | スイッチが SVI 間をハードウェアでルーティングする | キャンパスのディストリビューションとコア |

### デフォルトゲートウェイとトラフィックの流れ

ホストは、宛先が別のサブネットにある場合、そのパケットをデフォルトゲートウェイ、つまり SVI のアドレスに送ります。スイッチはルートを調べ、フレームを宛先の VLAN に転送します。これらはすべて 1 台の機器の中で行われるため、コストは低いです。

## 実際の仕組み

VLAN 10 と 20 のゲートウェイと、エッジルータへのルーテッドリンクを構築します。

```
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
DS1(config-if)# description ROUTED-TO-EDGE
DS1(config-if)# no switchport
DS1(config-if)# ip address 10.1.255.1 255.255.255.252
DS1(config-if)# no shutdown
DS1(config-if)# exit
DS1(config)# ip route 0.0.0.0 0.0.0.0 10.1.255.2
```

確認します。

```
DS1# show ip interface brief | exclude unassigned
Interface              IP-Address      OK? Method Status                Protocol
Vlan10                 10.1.10.1       YES manual up                    up
Vlan20                 10.1.20.1       YES manual up                    up
GigabitEthernet1/0/48  10.1.255.1      YES manual up                    up

DS1# show ip route
Gateway of last resort is 10.1.255.2 to network 0.0.0.0

S*    0.0.0.0/0 [1/0] via 10.1.255.2
      10.0.0.0/8 is variably subnetted, 7 subnets, 2 masks
C        10.1.10.0/24 is directly connected, Vlan10
L        10.1.10.1/32 is directly connected, Vlan10
C        10.1.20.0/24 is directly connected, Vlan20
L        10.1.20.1/32 is directly connected, Vlan20
C        10.1.255.0/30 is directly connected, GigabitEthernet1/0/48
L        10.1.255.1/32 is directly connected, GigabitEthernet1/0/48
```

C のルートは直接接続されたネットワークを、L のルートは (IOS XE における) ローカルのインターフェイスアドレスを示します。ゲートウェイ 10.1.10.1 を持つ 10.1.10.50 のユーザーは、10.1.20.15 のプリンタに到達できるようになりました。

### SVI が down/down の場合

```
DS1# show interfaces Vlan20
Vlan20 is down, line protocol is down
DS1# show vlan brief | include 20
20   PRINTERS    active
```

VLAN は存在しますが、アクティブなポートがありません。プリンタのスイッチを接続するか、トランクに VLAN を追加すると、SVI が起動します。`show vlan brief` に VLAN 20 がなければ、作成してください。SVI が管理上 down になっている場合は、`no shutdown` を実行してください。

### ポートがスイッチポートかどうかの確認

`show interfaces GigabitEthernet1/0/48 switchport` を使ってポートを確認します。ルーテッドポートの場合は `Switchport: Disabled` と表示されます。ポートで `ip address` を含む設定が拒否される場合、そのポートはまだスイッチポートです。足りないのは `no switchport` のコマンドです。

### スイッチ内での 1 つのパケットの追跡

10.1.10.50 (VLAN 10) から、10.1.20.15 (VLAN 20) のプリンタへのパケットをたどります。PC は、10.1.20.15 が 10.1.10.0/24 の外にあることを認識するため、ゲートウェイ 10.1.10.1 の ARP を出し、VLAN 10 上のスイッチの MAC アドレスに向けてフレームを送ります。スイッチはレイヤ2ヘッダを取り除き、ルーティングテーブル (Vlan20 に接続されたルート) で 10.1.20.0/24 を調べ、VLAN 20 内で 10.1.20.15 の ARP を出します。その後、送信元を SVI Vlan20 の MAC、宛先をプリンタの MAC とする新しいフレームを作ります。変わったのはレイヤ2ヘッダだけです。IP ヘッダは、TTL が 1 減った以外は同じです。チケットに「ゲートウェイへの ping は通るが、別の VLAN への ping が失敗する」とあるときは、宛先の `show ip route`、プリンタの `show ip arp`、そして両方の SVI のアクセスリストを比べてください。

```
DS1# show ip arp vlan 20
Protocol  Address      Age (min)  Hardware Addr   Type   Interface
Internet  10.1.20.1           -   0050.56a0.0114  ARPA   Vlan20
Internet  10.1.20.15          3   0021.5a3c.7788  ARPA   Vlan20
```

プリンタの ARP エントリが不完全な場合は、VLAN 20 から応答が届いていないことを意味します。プリンタのポート、その VLAN、そのポートのポートセキュリティを確認してください。

## よくある落とし穴

- **`ip routing` を忘れる。** SVI は存在し、スイッチから ping もできますが、VLAN 同士が通信しません。
- **VLAN にアクティブなポートがないため、SVI が down のまま。** VLAN データベースとトランクを確認してください。
- **スイッチポートに `ip address` を適用する。** まず `no switchport` を使ってください。
- **マルチレイヤスイッチの既定ルートを忘れる。** ユーザー同士は通信できますが、インターネットには出られません。
- **同じ VLAN のトランクの隣にルーテッドポートを置く。** ルーテッドポートは VLAN に参加しないため、設計で混在させると、到達性が欠けます。
- **2 つの SVI で同じサブネットを使う。** IOS XE は、2 つ目のアドレスを重複として拒否します。

## 試験のポイント

- リンクをスイッチポートにするかルーテッドポートにするかを決め、設定する。
- SVI を設定し、それが起動するための条件を知る。
- マルチレイヤスイッチには `ip routing` と、ネットワーク全体へのルートが必要であることを知る。
- `show ip interface brief`、`show ip route`、`show interfaces switchport` を読み、ゲートウェイまたはルーティングの欠落を見つける。

## まとめ

- スイッチポートはレイヤ2で、VLAN に属します。ルーテッドポートは IP アドレスを持ち、VLAN は持ちません。
- SVI は VLAN のゲートウェイです。VLAN、アクティブなポート、no shutdown が必要です。
- `ip routing` により、マルチレイヤスイッチは SVI 間で転送を行います。
- ルーテッドリンクは Spanning Tree を避け、ブロードキャストドメインを小さくします。
- C と L のルートは、直接接続されたネットワークとローカルアドレスを示します。
