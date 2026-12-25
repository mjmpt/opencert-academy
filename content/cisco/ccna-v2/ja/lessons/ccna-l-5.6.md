---
id: ccna-l-5.6
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-5.6]
lang: ja
title: "syslog の読み方: メッセージの形式、重大度レベル、ファシリティ"
summary: "IOS のログ行の読み方、8 段階の syslog 重大度レベルと設定したレベルに含まれるもの、ファシリティ、ログの送信先と保存場所、正確な時刻がログを役立てる理由を扱います。"
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.rfc-editor.org/rfc/rfc5424
    title: "RFC 5424, The Syslog Protocol (IETF)"
    checked: 2026-11-25
    expect: ["Emergency", "Debug"]
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-14/configuration_guide/sys_mgmt/b_1714_sys_mgmt_9300_cg/configuring_system_message_logs.html
    title: "System Management Configuration Guide, Cisco IOS XE 17.14.x (Catalyst 9300 Switches), Configuring System Message Logs [Cisco Catalyst 9300 Series Switches]"
    checked: 2026-12-25
    expect: ["severity level", "Single-digit code from 0 to 7"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 02:13 の障害調査: 中央ログが欠けた支店停止の 4 分間を再構成
02:13 に支店が 4 分間オフラインになり、朝のレポートでは、ルーターが故障したのかどうかが問われています。ルーターのログ バッファには数百行がありますが、中央の syslog サーバーにはその一部しかありません。2 台のルーターの時刻が数分ずれているため、イベントの前後関係を揃えるのが困難です。エンジニアは、停止の原因を説明するログ行を見つけ、どの重大度レベルを中央サーバーに送るべきかを決め、次の調査がしやすくなるよう設定を修正しなければなりません。
:::

## IOS syslog message の読み方

### syslog とは

syslog は、ネットワーク デバイスがイベントを報告する標準的な方法です。報告されるのは、インターフェイスのアップとダウン、ルーティングの隣接機器の変化、設定の変更、ログイン、ハードウェアの警告などです。デバイスはメッセージをローカルに保存でき、既定では UDP ポート 514 を使って中央の **syslog サーバー** に送ることもできます。中央に集めておくと、デバイスが再起動してもログが残り、デバイスをまたいだ検索もできます。

### IOS のメッセージの読み方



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



`service sequence-numbers` は各メッセージに通し番号を付けます。これにより、メッセージが欠けている場合がわかります。

### 設定変更のログ記録

IOS は、設定変更をそれを行ったユーザーとともに記録することもできます。`archive` の設定で `log config` と `logging enable` を使う設定変更ロガーは、コンフィギュレーション モードで入力されたコマンドを 1 つずつ記録します。さらに `notify syslog` を使うと、その記録を syslog サーバーに送ります。調査の際、この記録があれば、推測せずに「停止の直前に何が変更されたか」がわかります。

## log の転送、時刻、障害調査

### 停止の確認



WAN インターフェイスは 02:13:07 にダウンし、02:17:11 に復旧しました。OSPF はその動きに続きました。`%SYS-5-RESTART` のような再起動のメッセージはないため、ルーターは再起動していません。これは WAN リンクのフラップであり、次の手順は、これらのタイムスタンプを添えてキャリアにチケットを作成することです。

### 一部のログが中央に届かなかった理由



`logging trap errors` はレベル 0 から 3 だけを送ります。OSPF と回線プロトコルのメッセージはレベル 5 なので、サーバーには届きませんでした。インターフェイスダウンのメッセージはレベル 3 なので、届きました。

### 新しい設定



レベル 0 から 5 がサーバーに送られるようになりました。これには、隣接機器と回線プロトコルの変化が含まれますが、情報メッセージの量は増えません。バッファにはより詳細な情報がローカルに保存されます。送信元インターフェイスとしてループバックを使うと、サーバーは各デバイスを安定したアドレスで認識できます。

:::predict リモート syslog に `%LINK-3-UPDOWN` はありますが、設定変更の原因が分かりません。何を追加で照合しますか？
時刻同期の状態、ローカル buffer とリモート送信先の severity、`%SYS-5-CONFIG_I`、AAA accounting、config archive を確認します。severity threshold の値によって、対象となる重大度の範囲も変わる点に注意します。
:::

:::warning Syslog の読み違い
- severity 0 が最も重大で、数値が大きくなるほど重要度は下がります。設定 level はその値と、より重大な値を含みます。
- facility は発信 subsystem、severity は重要度、mnemonic は event の種類を表します。
- timestamp が揃わないと複数 device の event order が誤ります。NTP と millisecond timestamp を確認します。
- ACL `log` は一致 event を記録します。広い ACL logging や debug は CPU/log volume を増やすため範囲を絞ります。
:::

:::exam-lens CCNA 200-301 v2.0 objective 5.6 syslog
- IOS syslog header の timestamp、facility、severity、mnemonic を読む。
- severity 0〜7 と console/buffer/terminal/remote logging destination を区別します。
- NTP、remote syslog、configuration-change logging を組み合わせて event sequence を再構成します。
:::

## Syslog の例と IOS XE 設定

```text
*Nov 22 02:13:07.412: %LINEPROTO-5-UPDOWN: Line protocol on Interface GigabitEthernet0/0/0, changed state to down
```

```text
ntp server 10.0.0.10
service timestamps log datetime msec localtime show-timezone
service sequence-numbers
logging buffered 64000 informational
logging host 10.0.0.20
logging trap notifications
logging source-interface Loopback0
logging facility local7
logging console warnings
archive
 log config
  logging enable
  notify syslog
```

```text
Nov 22 02:13:07.412: %LINK-3-UPDOWN: Interface Gi0/0/0, changed state to down
Nov 22 02:13:07.415: %LINEPROTO-5-UPDOWN: Line protocol on Interface Gi0/0/0, changed state to down
Nov 22 02:13:07.430: %OSPF-5-ADJCHG: Nbr 10.255.0.1 on Gi0/0/0 from FULL to DOWN
Nov 22 02:17:11.902: %LINK-3-UPDOWN: Interface Gi0/0/0, changed state to up
Nov 22 02:17:20.118: %OSPF-5-ADJCHG: Nbr 10.255.0.1 on Gi0/0/0 from LOADING to FULL
```
