---
id: ccna-l-2.2b
exam: ccna-v2
lang: ja
title: "アクセスポイント、仮想化ホスト、アプライアンス、IoT 機器向けのエッジポート"
summary: "コントローラ型とスタンドアロン型のアクセスポイント、ハイパーバイザのホスト、ネットワークアプライアンス、IoT 機器のためのポート設定を、それぞれに必要な安全設定とともに説明します。"
---

## シナリオ

ある病院のフロアに、1 週間で 3 種類の新しい機器が届きます。コントローラで管理される無線アクセスポイント、ローカルのシステム用のハイパーバイザのホスト、そして輸液ポンプと職員証用の IoT センサーの一式です。それぞれ異なるポートが必要です。セキュリティチームは、どのセンサーのポートからも臨床サーバに直接到達できてはならず、どのポートもデフォルトの VLAN のままにしてはならないと主張しています。

## 押さえておくべきこと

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

## 実際の仕組み

病院のフロアにある 3 つのポートを設定します。

```
SW-H2(config)# interface GigabitEthernet1/0/10
SW-H2(config-if)# description AP-LOCAL-H2-01
SW-H2(config-if)# switchport mode access
SW-H2(config-if)# switchport access vlan 50
SW-H2(config-if)# spanning-tree portfast
SW-H2(config-if)# power inline auto

SW-H2(config)# interface GigabitEthernet1/0/11
SW-H2(config-if)# description AP-FLEX-H2-02
SW-H2(config-if)# switchport mode trunk
SW-H2(config-if)# switchport trunk native vlan 50
SW-H2(config-if)# switchport trunk allowed vlan 50,60,70
SW-H2(config-if)# spanning-tree portfast trunk
SW-H2(config-if)# power inline auto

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
```

ハイパーバイザのホストには、EtherChannel のレッスンのパターンを使い、2 ポートのバンドルを作ります。

```
SW-H2(config)# interface range GigabitEthernet1/0/20, GigabitEthernet1/0/21
SW-H2(config-if-range)# switchport mode trunk
SW-H2(config-if-range)# switchport trunk allowed vlan 110,120,130
SW-H2(config-if-range)# spanning-tree portfast trunk
SW-H2(config-if-range)# channel-group 5 mode active
```

割り当てと学習されたアドレスを、それぞれ 1 つの表示で確認します。

```
SW-H2# show interfaces status
Port      Name              Status       Vlan   Duplex Speed Type
Gi1/0/10  AP-LOCAL-H2-01    connected    50     a-full a-1000 10/100/1000BaseTX
Gi1/0/11  AP-FLEX-H2-02     connected    trunk  a-full a-1000 10/100/1000BaseTX
Gi1/0/12  IOT-PUMP-ROOM-14  connected    80     a-full a-100  10/100/1000BaseTX
Po5       HYP-HOST-3        connected    trunk  a-full a-2000

SW-H2# show port-security interface GigabitEthernet1/0/12
Port Security              : Enabled
Port Status                : Secure-up
Violation Mode             : Restrict
Maximum MAC Addresses      : 1
Total MAC Addresses        : 1
```

実際の監査では、VLAN 1 に残っているアクセスポートがないこと、そして未使用のポートがシャットダウンされ、未使用の VLAN に移されていることも確認します。

```
SW-H2# show interfaces status | include  1
```

### AP がコントローラに参加しない場合

1. ポートが給電しているか (`show power inline`)、AP が正しい VLAN にあるか。
2. AP が、その VLAN の DHCP からアドレスを得ているか (`show ip dhcp snooping binding` または DHCP サーバ)。
3. AP がコントローラに到達できるか。管理 VLAN とコントローラの間のルーティングと、ファイアウォールを確認してください。
4. AP が、DHCP オプション 43 または DNS からコントローラのアドレスを得ているか。

これらの確認をした後でのみ、AP のイメージやライセンスが問題になります。

## よくある落とし穴

- **FlexConnect AP にアクセスポートを使う。** 管理 VLAN だけが動き、他の VLAN に対応付けられた SSID は失敗します。
- **AP のトランクでネイティブ VLAN が一致しない。** AP の管理トラフィックが誤った VLAN に入ります。
- **ハイパーバイザのポートで最大 1 のポートセキュリティ。** 2 台目の VM が現れると、ポートがシャットダウンします。
- **IoT 機器をユーザーの VLAN に入れる。** 1 台の侵害されたセンサーが、ユーザーのネットワークに到達できてしまいます。
- **VLAN 1 で使っていない未使用のポートを有効のままにする。** それらをシャットダウンして、未使用の VLAN に移してください。
- **クラスタのすべてのポートで VM の VLAN を許可しない。** マイグレーションにより、VM が VLAN に到達できないホストへ移動します。

## 試験のポイント

- 機器ごとにアクセス、トランク、ポートチャネルのどれを選ぶかを決め、必要な VLAN を挙げる。
- ローカルモードの AP のポートと、FlexConnect の AP のポートを区別する。
- どのセキュリティ機能がどのポートの種類に合い、どれが仮想化ホストを壊すかを知る。
- `show interfaces status`、`show interfaces trunk`、`show port-security`、`show power inline` で確認する。

## まとめ

- ポートモードを機器に合わせます。1 つの VLAN の機器はアクセス、複数の VLAN を運ぶ機器はトランクです。
- ローカルモードの AP はアクセスポートを使います。FlexConnect とスタンドアロンの AP はトランクを使います。
- ハイパーバイザのホストには、クラスタのすべてのポートで同一のトランクが必要で、厳しい MAC 上限は設けません。
- IoT 機器は、ポート単位の制限を持つ専用の VLAN に入れます。
- 常に VLAN を設定し、未使用のポートをシャットダウンし、show コマンドで確認してください。
