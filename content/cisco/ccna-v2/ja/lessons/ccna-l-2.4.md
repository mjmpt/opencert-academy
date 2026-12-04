---
id: ccna-l-2.4
exam: ccna-v2
lang: ja
title: "show コマンドとデバイスのログ: インターフェイス、ARP、MAC、ルーティング、ログの出力を読む"
summary: "レイヤ2とレイヤ3のトラブルシューティングに使う show コマンドの実用的なセット、ログバッファの読み方、そして障害をすばやく見つける順序を説明します。"
---

## シナリオ

8 時 40 分に、財務部の VLAN のユーザーから、ERP アプリケーションに到達できないという報告がありました。変更チケットはありません。あなたはアクセススイッチの端末の前にいて、朝の混雑までは 10 分しかありません。障害がポート、VLAN、MAC アドレス、ゲートウェイ、ルートのどれにあるかを示す、短いコマンドのリストが必要です。また、夜間に何が変わったかを示すログも必要です。

## 押さえておくべきこと

### レイヤごとのコマンドのセット

| 質問 | コマンド |
|---|---|
| ポートは up していて、速度は何か | `show interfaces status`、`show ip interface brief` |
| ポートにエラーはあるか | `show interfaces <id>`、`show interfaces counters errors` |
| VLAN とトランクは正しいか | `show vlan brief`、`show interfaces trunk`、`show interfaces <id> switchport` |
| MAC はどこで学習されているか | `show mac address-table`、`show mac address-table address <mac>` |
| ARP は解決されているか | `show ip arp` (または `show arp`) |
| ルーティングテーブルと次のホップ | `show ip route`、`show ip route <address>` |
| 隣接機器 | `show cdp neighbors`、`show lldp neighbors`、`show ip ospf neighbor` |
| スパニングツリー | `show spanning-tree vlan <id>` |
| 機器の状態 | `show version`、`show processes cpu sorted`、`show memory statistics` |
| 設定 | `show running-config`、`show running-config interface <id>` |
| ログ | `show logging` |

役立つ出力の修飾子は、`| include text`、`| exclude text`、`| begin text`、`| section text` です。たとえば `show running-config | section interface Vlan` は、SVI のブロックだけを表示します。

### ログを読む

`show logging` は、ログの設定と、最近のメッセージのバッファを表示します。各メッセージは次のパターンに従います。

```
*Nov 23 03:12:45.221: %LINK-3-UPDOWN: Interface GigabitEthernet1/0/14, changed state to down
```

構成要素は、タイムスタンプ、**ファシリティ** (LINK)、**重大度**の番号 (3)、**ニーモニック** (UPDOWN)、そしてテキストです。重大度は 0 (緊急) から 7 (デバッグ) までで、これは syslog のレッスンで扱います。ログを役立てるために、次の 3 つの習慣が有効です。

- 日付つきのタイムスタンプを設定する: `service timestamps log datetime msec`。日付がないと、メッセージには稼働時間だけが表示されます。
- 時計が正しいことを確認する (NTP)。そうでないと、機器間でタイムスタンプを突き合わせられません。
- メッセージをバッファに保存する: `logging buffered 16384 informational`。サイズとレベルは設定項目で、既定のバッファは小さいです。

役立つログメッセージのファミリは次のとおりです。

| ニーモニック | 意味 |
|---|---|
| `%LINK-3-UPDOWN`、`%LINEPROTO-5-UPDOWN` | インターフェイスまたはそのプロトコルの状態が変わった |
| `%SPANTREE-...` | トポロジ変更や BPDU ガードなどのスパニングツリーのイベント |
| `%PM-4-ERR_DISABLE` | ポートが err-disable になった。理由を含む |
| `%SW_MATM-4-MACFLAP_NOTIF` | MAC アドレスがポート間で移動した。ループの兆候 |
| `%DUAL`、`%OSPF-5-ADJCHG` | ルーティングの隣接機器の変化 |
| `%SYS-5-CONFIG_I` | 誰かが設定を変更した。ユーザー付き |

### 障害を見つける方法

1. ユーザーのポートから症状を確認する: `show interfaces status | include <port>`。
2. ホストが学習されていることを確認する: `show mac address-table interface <port>`。
3. ホストとゲートウェイの ARP を確認する: ゲートウェイで `show ip arp <address>`。
4. 宛先へのルートを確認する: `show ip route <destination>`。
5. ユーザーが報告した時刻の近くで、変更がないかログを確認する: `show logging | include <port>`。

### 長い出力のフィルタリング

混雑したスイッチの show コマンドは、何百行も表示することがあります。IOS の出力修飾子で絞り込めます。`| include` は一致する行を残し、`| exclude` は除外し、`| begin` は最初の一致から始め、`| section` は `show running-config | section router ospf` のように設定のブロック全体を表示します。たとえば、`show interfaces | include line protocol|CRC` は、すべてのインターフェイスの状態とエラーの行だけを表示します。フィルタリングは、障害中の時間を節約し、チケットに正確な証拠を貼り付けやすくします。

## 実際の仕組み

財務部のユーザーのポート Gi1/0/14 です。

```
SW-FIN# show interfaces status | include Gi1/0/14
Gi1/0/14  fin-desk-14   err-disabled 40         auto   auto  10/100/1000BaseTX

SW-FIN# show logging | include Gi1/0/14
Nov 23 03:12:45.221: %PM-4-ERR_DISABLE: bpduguard error detected on Gi1/0/14, putting Gi1/0/14 in err-disable state
Nov 23 03:12:44.980: %SPANTREE-2-BLOCK_BPDUGUARD: Received BPDU on port Gi1/0/14 with BPDU Guard enabled. Disabling port.
```

ログには原因が示されています。03:12 に、誰かがデスクのポートに小さなスイッチを接続しました (清掃員がデスクを動かしたようです)。隣接機器を確認して誰かを突き止め、まず物理的な原因を直してください。

```
SW-FIN# show interfaces status err-disabled
Port      Name           Status       Reason               Err-disabled Vlans
Gi1/0/14  fin-desk-14    err-disabled bpduguard            40
```

不正な機器を取り除いたら、ポートをリセットします。

```
SW-FIN(config)# interface GigabitEthernet1/0/14
SW-FIN(config-if)# shutdown
SW-FIN(config-if)# no shutdown
```

`errdisable recovery cause bpduguard` と間隔を設定して、スイッチに自動で回復させることもできますが、原因を再試行しても安全な場合に限ってください。結果を確認します。

```
SW-FIN# show interfaces status | include Gi1/0/14
Gi1/0/14  fin-desk-14   connected    40         a-full a-1000 10/100/1000BaseTX
SW-FIN# show mac address-table interface Gi1/0/14
Vlan    Mac Address       Type        Ports
40      0050.b6a1.0e14    DYNAMIC     Gi1/0/14
```

MAC は VLAN 40 で学習されています。ゲートウェイで確認します。

```
DS1# show ip arp 10.40.0.114
Protocol  Address      Age (min)  Hardware Addr   Type   Interface
Internet  10.40.0.114        2   0050.b6a1.0e14  ARPA   Vlan40
```

ARP エントリが MAC と一致するので、レイヤ2とゲートウェイは正常です。残る確認は、ERP サーバへのルートと、アクセスリストです。この手順により、5 つのコマンドで物理ポートからゲートウェイまで進むことができました。

### 役立つログを有効にする

```
SW-FIN(config)# service timestamps log datetime msec
SW-FIN(config)# logging buffered 32768 informational
SW-FIN(config)# logging host 10.10.10.60
SW-FIN(config)# logging trap informational
SW-FIN(config)# ntp server 10.10.10.1
```

`terminal monitor` を使うと、Telnet または SSH のセッションでも、メッセージが発生するたびに表示されます。終わったら `terminal no monitor` を忘れずに実行してください。

## よくある落とし穴

- **混雑した機器で `debug` を使ってデバッグする。** CPU に過負荷をかけることがあります。show コマンドを優先し、その後は `undebug all` を使ってください。
- **日付や時計のソースがないログを読む。** メッセージをチケットと関連付けられません。
- **カウンタやログを早すぎる時点で消去する。** `clear logging` は証拠を消してしまいます。
- **原因を見つけずに err-disable のポートをリセットする。** ポートは再び失敗します。
- **片方の端だけを見る。** リンクの障害には、両端が必要です。
- **`show running-config` を動作の証明だと受け取る。** 運用状態も `show` の出力で確認してください。

## 試験のポイント

- ある質問に答える show コマンドを選び、その出力を読む。
- ログのメッセージを解釈する: ファシリティ、重大度、ニーモニック、そしてそれが障害について何を言っているか。
- ポートから MAC、ARP、ルートをたどり、接続性がどこで途切れているかを見つける。
- フィルタ (`include`、`section`) を使って、長い出力の中から行を見つける。

## まとめ

- ポートから上へ順に確認します: 状態、VLAN、MAC、ARP、ルート。
- ログのメッセージは、ファシリティ、重大度、ニーモニックを示します。日付つきのタイムスタンプと正しい時計が、ログを役立てます。
- `show interfaces status err-disabled` は、ポートが停止された理由を表示します。
- `include` や `section` のようなフィルタは、長い出力を短くします。
- ポートをリセットする前に、原因を直してください。
