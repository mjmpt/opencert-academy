---
id: ccna-l-5.6
exam: ccna-v2
lang: ja
title: "syslog の読み方: メッセージの形式、重大度レベル、ファシリティ"
summary: "IOS のログ行の読み方、8 段階の syslog 重大度レベルと設定したレベルに含まれるもの、ファシリティ、ログの送信先と保存場所、正確な時刻がログを役立てる理由を扱います。"
---

## シナリオ

02:13 に支店が 4 分間オフラインになり、朝のレポートでは、ルーターが故障したのかどうかが問われています。ルーターのログ バッファには数百行がありますが、中央の syslog サーバーにはその一部しかありません。2 台のデバイスの時刻が数分ずれているため、イベントの前後関係を揃えるのが困難です。エンジニアは、停止を説明するログ行を見つけ、どの重大度レベルを中央サーバーに送るべきかを決め、次の調査がしやすくなるよう設定を修正しなければなりません。

## 押さえておくべきこと

### syslog とは

syslog は、ネットワーク デバイスがイベントを報告する標準的な方法です。報告されるのは、インターフェイスのアップとダウン、ルーティングの隣接機器の変化、設定の変更、ログイン、ハードウェアの警告などです。デバイスはメッセージをローカルに保存でき、既定では UDP ポート 514 を使って中央の **syslog サーバー** に送ることもできます。中央に集めておくと、デバイスが再起動してもログが残り、デバイスをまたいだ検索もできます。

### IOS のメッセージの読み方

```text
*Nov 22 02:13:07.412: %LINEPROTO-5-UPDOWN: Line protocol on Interface GigabitEthernet0/0/0, changed state to down
```

| 部分 | 値 | 意味 |
|---|---|---|
| タイムスタンプ | `Nov 22 02:13:07.412` | 時刻が正しく設定されていれば、いつ発生したか |
| ファシリティ | `LINEPROTO` | メッセージを生成したソフトウェアのコンポーネント |
| 重大度 | `5` | Notice |
| ニーモニック | `UPDOWN` | イベントの種類を表す短いコード |
| 説明 | Line protocol ... down | 何が起きたか |

形式は `%FACILITY-SEVERITY-MNEMONIC: description` です。多くの IOS リリースでは、タイムスタンプの前のアスタリスクは、時計が権威のある時刻ソースと同期していないことを意味します。

### 8 段階の重大度レベル

| レベル | キーワード | 例 |
|---|---|---|
| 0 | Emergency | システムが使用不能 |
| 1 | Alert | 直ちに対応が必要 |
| 2 | Critical | ハードウェア障害などの重大な状態 |
| 3 | Error | インターフェイスのダウンなどのエラー状態 (`%LINK-3-UPDOWN`) |
| 4 | Warning | 警告状態 |
| 5 | Notice | 通常だが重要な事象。回線プロトコルの変化や OSPF 隣接機器の変化など |
| 6 | Informational | ACL のログ ヒットなどの情報メッセージ |
| 7 | Debug | デバッグ出力 |

数字が小さいほど重大です。ログの重大度レベルを設定すると、デバイスは、そのレベルと **それより重大なすべてのレベル** を送ります。`logging trap warnings` はレベル 0 から 4 を送ります。`logging trap informational` はレベル 0 から 6 を送ります。覚え方としては、「Every Awesome Cisco Engineer Will Need Ice cream Daily」という英語の頭文字が一般的です。

### ファシリティ

「ファシリティ」という言葉は、2 通りの意味で使われます。

- IOS のメッセージでは、ファシリティはコンポーネント名です。たとえば LINK、LINEPROTO、OSPF、SYS などです。
- syslog プロトコルでは、各メッセージに **ファシリティ コード** も付き、送信元の種類をサーバーに伝えます。ネットワーク デバイスは local0 から local7 のファシリティをよく使い、IOS は既定で local7 を使います。サーバーは、ファシリティによって、異なる種類のデバイスからのメッセージを別々のログに振り分けられます。

### 送信先

| 送信先 | コマンド | 補足 |
|---|---|---|
| コンソール | `logging console <level>` | 多くのメッセージが表示されると、デバイスが遅くなる。レベルは低く保つ |
| ターミナル セッション | `logging monitor <level>` と、セッション内の `terminal monitor` | SSH ユーザー向け |
| ローカル バッファ | `logging buffered <size> <level>` | リロードすると失われる |
| syslog サーバー | `logging host <address>` と `logging trap <level>` | 中央に集まり、検索できる |

### 時刻が重要な理由

複数のデバイスのログが揃うのは、それらの時計が一致している場合だけです。すべてのデバイスで NTP を設定し、ミリ秒単位のタイムスタンプを付けてください。

```text
ntp server 10.0.0.10
service timestamps log datetime msec localtime show-timezone
```

`service sequence-numbers` は各メッセージに通し番号を付けます。これにより、メッセージが欠けている場合がわかります。

### 設定変更のログ記録

IOS は、設定変更をそれを行ったユーザーとともに記録することもできます。`archive` の設定で `log config` と `logging enable` を使う設定変更ロガーは、コンフィギュレーション モードで入力されたコマンドを 1 つずつ記録します。さらに `notify syslog` を使うと、その記録を syslog サーバーに送ります。調査の際、この記録があれば、推測せずに「停止の直前に何が変更されたか」がわかります。

## 実際の仕組み

### 停止の確認

```text
Branch# show logging | include UPDOWN|ADJCHG
Nov 22 02:13:07.412: %LINK-3-UPDOWN: Interface GigabitEthernet0/0/0, changed state to down
Nov 22 02:13:07.415: %LINEPROTO-5-UPDOWN: Line protocol on Interface GigabitEthernet0/0/0, changed state to down
Nov 22 02:13:07.430: %OSPF-5-ADJCHG: Process 1, Nbr 10.255.0.1 on GigabitEthernet0/0/0 from FULL to DOWN, Neighbor Down: Interface down or detached
Nov 22 02:17:11.902: %LINK-3-UPDOWN: Interface GigabitEthernet0/0/0, changed state to up
Nov 22 02:17:11.905: %LINEPROTO-5-UPDOWN: Line protocol on Interface GigabitEthernet0/0/0, changed state to up
Nov 22 02:17:20.118: %OSPF-5-ADJCHG: Process 1, Nbr 10.255.0.1 on GigabitEthernet0/0/0 from LOADING to FULL, Loading Done
```

WAN インターフェイスは 02:13:07 にダウンし、02:17:11 に復旧しました。OSPF はその動きに続きました。`%SYS-5-RESTART` のような再起動のメッセージはないため、ルーターは再起動していません。これは WAN リンクのフラップであり、次の手順は、これらのタイムスタンプを添えてキャリアにチケットを作成することです。

### 一部のログが中央に届かなかった理由

```text
Branch# show running-config | include logging
logging host 10.0.0.20
logging trap errors
```

`logging trap errors` はレベル 0 から 3 だけを送ります。OSPF と回線プロトコルのメッセージはレベル 5 なので、サーバーには届きませんでした。インターフェイスダウンのメッセージはレベル 3 なので、届きました。

### 新しい設定

```text
service timestamps log datetime msec localtime show-timezone
service sequence-numbers
ntp server 10.0.0.10
logging buffered 64000 informational
logging host 10.0.0.20
logging trap notifications
logging source-interface Loopback0
logging facility local7
logging console warnings
```

レベル 0 から 5 がサーバーに送られるようになりました。これには、隣接機器と回線プロトコルの変化が含まれますが、情報メッセージの量は増えません。バッファにはより詳細な情報がローカルに保存されます。送信元インターフェイスとしてループバックを使うと、サーバーは各デバイスを安定したアドレスで認識できます。

## よくある落とし穴

- **レベルを逆に読むこと。** 0 が最も重大で、7 がデバッグです。
- **トラップのレベルを重大度の高すぎる値に設定し**、隣接機器の変化などの Notice を見落とすこと。
- **負荷の高いデバイスでデバッグをコンソールに出力すること。** デバイスが遅くなったり停止したりすることがあります。
- **時計が同期していないこと。** デバイスをまたいだイベントの順序を特定できなくなります。
- **ローカル バッファだけに頼ること。** リロードすると失われます。

## 試験のポイント

- IOS のメッセージを、タイムスタンプ、ファシリティ、重大度、ニーモニック、説明に分解できること。
- 8 段階の重大度レベルとその番号を覚えていること。
- 設定したレベルでどのメッセージが送られるかを予測できること。
- コンソール、バッファ、ターミナル、syslog サーバーの一般的な送信先とコマンドを知っていること。
- ログ分析にとって NTP とタイムスタンプが重要な理由を説明できること。

## まとめ

- IOS のメッセージは `%FACILITY-SEVERITY-MNEMONIC: description` の形式に従います。
- 重大度 0 の Emergency が最も重大で、7 の Debug が最も軽いレベルです。
- 設定したレベルには、そのレベルと、それより重大なすべてのレベルが含まれます。
- syslog サーバーは UDP 514 でメッセージを受信します。ファシリティ コードは、メッセージを振り分ける助けになります。
- NTP、タイムスタンプ、シーケンス番号によって、ログは信頼できる証拠になります。
