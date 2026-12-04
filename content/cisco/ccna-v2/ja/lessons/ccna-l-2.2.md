---
id: ccna-l-2.2
exam: ccna-v2
lang: ja
title: "ホスト向けのエッジポート: アクセス VLAN、音声 VLAN、PoE、ポート単位の設定"
summary: "デスクトップ、プリンタ、IP 電話向けにアクセスポートを設定する方法を、音声 VLAN、PortFast、Power over Ethernet を含めて説明します。"
---

## シナリオ

40 台の新しいデスクがある階には、データ用の VLAN と音声用の VLAN が必要です。各デスクには、IP 電話があり、その電話に PC が接続されています。電話はスイッチから給電される必要があります。同じ階にあるプリンタには、ループのリスクのない静かなアクセスポートが必要です。音声とデータが分離され、PoE の予算が守られるように、ポートを設定しなければなりません。

## 押さえておくべきこと

### アクセスポート

**アクセスポート**は、1 つの VLAN をタグなしで運びます。ホスト向けのポートの設定コマンドは短いです。

- `switchport mode access` で、ポートをアクセスポートにし、トランクのネゴシエーションをオフにします。
- `switchport access vlan <id>` で、データ VLAN に配置します。
- `spanning-tree portfast` で、その背後にあるのはホストだけなので、ポートがすぐに転送を始められるようにします。
- `spanning-tree bpduguard enable` で、スイッチが接続された場合にポートをシャットダウンします。

`switchport access vlan` がないと、ポートは VLAN 1 のままです。

### 音声 VLAN

スイッチを内蔵した IP 電話には、背後に PC があります。スイッチのポートは電話に接続され、PC は電話に接続されます。電話は自身のトラフィックを**音声 VLAN** で**タグ付き**で送り、PC のトラフィックはアクセス (データ) VLAN で**タグなし**で通します。

`switchport voice vlan <id>` でこれを設定します。スイッチは、CDP または LLDP-MED を通じて、音声 VLAN の番号を電話に伝えます。ポートは引き続きアクセスポートとして扱われますが、2 つの VLAN を運びます。データはタグなし、音声はタグ付きです。

音声とデータを分ける理由は 3 つあります。QoS が音声をマークして優先できること、セキュリティポリシーが異なること、PC からのブロードキャストトラフィックが電話に届かないようにできることです。

### Power over Ethernet

PoE は、銅線のペアで電力を供給します。スイッチは**電源供給機器 (PSE)** であり、電話や AP は**受電機器 (PD)** です。

| 規格 | 一般的な名称 | ポートあたりの PSE 電力 | 機器での電力 (概算) |
|---|---|---|---|
| IEEE 802.3af | PoE | 15.4 W | 12.95 W |
| IEEE 802.3at | PoE+ | 30 W | 25.5 W |
| IEEE 802.3bt Type 3 | PoE++ | 60 W | 51 W |
| IEEE 802.3bt Type 4 | PoE++ | 最大 100 W | 71 W |

スイッチは PD を検出し、必要な電力量を分類します。機器は、ハードウェアによって分類されることもあれば、CDP や LLDP-MED の電力ネゴシエーションによって分類されることもあります。スイッチには、合計の**電力予算**があります。すべてのポートが最大値を要求すると、予算が尽き、最後の機器には電力が供給されなくなります。

コマンド: `power inline auto` (既定で、検出して給電)、`power inline never` (給電しない)、`power inline static max <milliwatts>` (固定量を確保)、`power inline police` (割り当てられた量に消費を制限)。

### エッジでのポートチャネルと LACP

複数のリンク、または冗長性のあるリンクを必要とするホストもあります。サーバ、ストレージアプライアンス、ハイパーバイザのホストなどです。これらは LACP バンドル (前のレッスン) で接続します。スイッチポートは、同一の VLAN 設定を持つ `channel-group` に入ります。

## 実際の仕組み

範囲指定を使って、40 台のデスクポートを設定します。

```
SW-F3(config)# vlan 30
SW-F3(config-vlan)# name DATA-F3
SW-F3(config-vlan)# vlan 130
SW-F3(config-vlan)# name VOICE-F3
SW-F3(config-vlan)# exit
SW-F3(config)# interface range GigabitEthernet1/0/1, GigabitEthernet1/0/2, GigabitEthernet1/0/3
SW-F3(config-if-range)# description DESK
SW-F3(config-if-range)# switchport mode access
SW-F3(config-if-range)# switchport access vlan 30
SW-F3(config-if-range)# switchport voice vlan 130
SW-F3(config-if-range)# spanning-tree portfast
SW-F3(config-if-range)# spanning-tree bpduguard enable
SW-F3(config-if-range)# power inline auto
```

実際には、ポートの範囲全体を一覧にします。ポートと音声 VLAN を確認します。

```
SW-F3# show interfaces GigabitEthernet1/0/1 switchport
Name: Gi1/0/1
Switchport: Enabled
Administrative Mode: static access
Operational Mode: static access
Access Mode VLAN: 30 (DATA-F3)
Voice VLAN: 130 (VOICE-F3)

SW-F3# show vlan brief | include 30
30   DATA-F3       active    Gi1/0/1, Gi1/0/2, Gi1/0/3
130  VOICE-F3      active    Gi1/0/1, Gi1/0/2, Gi1/0/3
```

そのポートは両方の VLAN に表示されます。PoE の状態と予算を確認します。

```
SW-F3# show power inline
Available:740.0(w)  Used:132.4(w)  Remaining:607.6(w)

Interface Admin  Oper       Power   Device              Class Max
                           (Watts)
--------- ------ ---------- ------- ------------------- ----- ----
Gi1/0/1   auto   on         6.3     Cisco IP Phone 8851 3     30.0
Gi1/0/2   auto   on         6.3     Cisco IP Phone 8851 3     30.0
Gi1/0/3   auto   off        0.0     n/a                 n/a   30.0
```

ポート 3 は `off` と表示されています。受電機器が接続されていないか、その機器が PoE 機器ではないか (プリンタは独自の電源を持っています)、または障害で検出が止まっています。プリンタの場合、電力が供給されないことを確実にしたいなら、通常のアクセスポートで `power inline never` を使ってください。

検出プロトコルを通じて、電話とその音声 VLAN を確認するには次のとおりです。

```
SW-F3# show cdp neighbors GigabitEthernet1/0/1 detail
SW-F3# show lldp neighbors GigabitEthernet1/0/1 detail
```

### 電話が音声 VLAN を知る仕組み

電話は起動すると、アクセス VLAN でタグなしで動作し、CDP または LLDP-MED のフレームを送ります。スイッチは音声 VLAN の ID で応答します。すると電話は音声 VLAN でネットワークスタックを再起動し、タグ付きのフレームを送って、その VLAN で DHCP によりアドレスを要求します。スイッチポートに `switchport voice vlan` がない場合、またはそのポートで隣接機器のプロトコルが無効になっている場合 (`no cdp enable`、`no lldp transmit`)、電話はデータ VLAN にとどまり、誤った DHCP のスコープを得て、登録に失敗します。電話の後ろの PC には影響がないため、ポートを確認するまで障害は不可解に見えます。

音声 VLAN を `dot1p` または `untagged` に設定することもできます。これは、電話に優先度のタグだけを使わせるか、タグを使わせないことを意味します。通常の設計では、実際の音声 VLAN の番号を使います。

### よくある障害

電話には給電されているのに、登録されません。音声 VLAN が設定されていないか、VLAN 130 用の電話の DHCP スコープがありません。PC は動きます。データ VLAN は正常だからです。音声 VLAN については `show interfaces switchport` を確認し、次にその VLAN の DHCP を確認してください (オプション 150、または電話のプロビジョニング用のベンダーオプション)。

## よくある落とし穴

- **ポートを VLAN 1 のままにする。** アクセス VLAN とモードを必ず設定してください。
- **IP 電話に向けてトランクモードを使う。** 音声 VLAN を持つアクセスを使ってください。
- **BPDU ガードなしで PortFast を使う。** デスクのポートにスイッチが接続されると、ループが発生することがあります。
- **PoE の予算を無視する。** PoE+ 機器が多数あると、合計を超えることがあります。
- **ポートで LLDP-MED または CDP を忘れる。** 電話は音声 VLAN を知ることができません。
- **PoE 非対応の機器に強制的に給電する。** 何にも給電すべきでないポートでは、`power inline never` を使ってください。

## 試験のポイント

- データ VLAN と音声 VLAN を持つアクセスポートを設定する。
- PortFast と BPDU ガードは、ホストのポートに付けるものだと知る。
- PoE の規格とおよその電力を挙げる。
- `show power inline`、`show interfaces switchport`、`show vlan brief` を読み、音声 VLAN の欠落または電力の問題を見つける。

## まとめ

- アクセスポートは 1 つの VLAN を運びます。音声 VLAN は、電話のためにタグ付きの 2 つ目の VLAN を追加します。
- スイッチは、CDP または LLDP-MED を通じて、電話に音声 VLAN を伝えます。
- PoE: 802.3af は約 15 W、802.3at は 30 W、802.3bt は最大 60 W または 100 W。合計の予算に注意してください。
- PortFast と BPDU ガードは、ホストのポートを保護し、速くします。
- より多くの帯域が必要なサーバやアプライアンスは、エッジで LACP バンドルを使います。
