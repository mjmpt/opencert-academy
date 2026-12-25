---
id: ccna-l-3.1
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-3.1]
lang: ja
title: "ルーティングテーブルの読み方: コード、プレフィックス、管理距離、メトリック、デフォルトルート"
summary: "IOS が最長プレフィックス一致、管理距離、メトリックを使って、パケットのネクストホップをどう選ぶか、show ip route と show ipv6 route の各フィールドの読み方、そしてデフォルトルートがいつ使われるかを説明します。"
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-24
  - url: https://www.rfc-editor.org/rfc/rfc4632
    title: "RFC 4632, Classless Inter-domain Routing (CIDR) (IETF)"
    checked: 2026-11-24
    expect: ["Classless Inter-domain Routing"]
  - url: https://www.rfc-editor.org/rfc/rfc2328
    title: "RFC 2328, OSPF Version 2 (IETF)"
    checked: 2026-11-24
    expect: ["OSPF Version 2"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 支店経路の対応案件: 給与サーバ宛て通信が優先回線でなく予備 WAN を通る
支店チームからチケットが届きました。「給与サーバ 172.16.5.20 へのトラフィックが、光ファイバではなく、バックアップの WAN リンクを通っています。」支店のルータには、インターネットへのデフォルトルートがあり、光ファイバ経由で学習した 172.16.0.0/16 への OSPF のルートがあります。また、先月テストの最中に誰かが追加した、バックアップリンクを指す 172.16.5.0/24 へのスタティックルートがあります。さらに、古いパートナー接続から来た 172.16.5.0/24 への EIGRP のルートもあります。今夜の変更作業時間に誰かが設定を変える前に、ルーティングテーブルを読み、ルーターが 172.16.5.20 にどのエントリを使っているかを示し、その理由を説明する必要があります。
:::

## 押さえておくべきこと

### ルーティングテーブルの役割

ルーターは、各パケットの宛先アドレスをルーティングテーブルで調べて転送します。各エントリは次のことを示します。このプレフィックスには、このネクストホップへ、この出力インターフェイスから送る。テーブルは 3 種類の情報源から作られます。直接接続されたネットワーク、管理者が入力したスタティックルート、そして OSPF などのルーティングプロトコルから学習したルートです。各プレフィックスについて最良のルートだけがテーブルに入り、ルックアップは、そのインストールされたルートの中から選びます。

### 1 行を読む



| フィールド | 値 | 意味 |
|---|---|---|
| コード | `O` | OSPF で学習された |
| プレフィックスとマスク | `172.16.0.0/16` | このエントリがカバーする宛先の範囲 |
| `[110/3]` | AD 110、メトリック 3 | 管理距離、次にプロトコルのメトリック |
| `via 10.1.1.2` | ネクストホップ | パケットを受け取る隣接ルーター |
| `00:12:44` | 経過時間 | そのルートがテーブルにある時間 |
| `GigabitEthernet0/0/1` | 出力インターフェイス | パケットが出ていく場所 |

### よく使われるルートのコード

| コード | 情報源 |
|---|---|
| `C` | 稼働中のインターフェイスに接続されたネットワーク |
| `L` | ローカル: ルーター自身のインターフェイスアドレス。IPv4 では /32、IPv6 では /128 |
| `S` | スタティックルート |
| `S*` | スタティックのデフォルトルート。デフォルトの候補 |
| `O` | OSPF のエリア内 |
| `O IA` | OSPF のエリア間 |
| `O E2`、`O E1` | OSPF の外部ルート |
| `D` | EIGRP |
| `B` | BGP |

`show ip route` の先頭にある凡例にすべてのコードが載っているため、珍しいものを暗記する必要はありません。

### 判断の順序

1. **最長プレフィックス一致。** パケットごとに、ルーターは宛先を含む、インストールされた中で最も具体的なルートを使います。どのプロトコルから来たかに関係なく、/24 は /16 に勝ち、/16 はデフォルトの /0 に勝ちます。
2. **管理距離 (AD)。** 2 つの情報源が *同じ* プレフィックスと長さを提供すると、AD が低い方の情報源が勝ち、そのルートだけがインストールされます。
3. **メトリック。** 1 つのプロトコルが同じプレフィックスへの複数の経路を知っている場合、メトリックが最も低いものが勝ちます。メトリックが等しい場合は、等コストの負荷分散のために一緒にインストールされることがあります。

ステップ 2 と 3 は、何がテーブルに入るかを決めます。ステップ 1 は、パケットがテーブルのどのエントリを使うかを決めます。

### 既定の管理距離

| 情報源 | AD |
|---|---|
| 接続 | 0 |
| スタティック | 1 |
| eBGP | 20 |
| EIGRP (内部) | 90 |
| OSPF | 110 |
| RIP | 120 |
| EIGRP (外部) | 170 |
| iBGP | 200 |
| 使用不可 | 255 |

AD はルーターごとのローカルな値で、隣接機器に送られることはありません。変更することができ、フローティングスタティックルートはこれを利用しています。

### メトリック

各プロトコルは独自のメトリックを持つため、異なるプロトコルのメトリックは比較されません。OSPF は **コスト** を使います。既定では、基準帯域 100 Mbps をインターフェイスの帯域で割って計算され、経路に沿って合計されます。既定の基準では、100 Mbps 以上のすべてのリンクのコストが 1 になるため、多くのネットワークでは基準帯域を上げています。

### デフォルトルート

デフォルトルート `0.0.0.0/0` (IPv4) または `::/0` (IPv6) は、すべての宛先に一致しますが、可能な限り最も具体性の低いルートです。より具体的なルートが一致しない場合にだけ使われます。IOS は、テーブルの先頭に **gateway of last resort** として表示します。デフォルトルートがなく、一致するエントリもない場合、ルーターはパケットを破棄し、ICMP の到達不能メッセージを送ることがあります。

### IPv6 のテーブル

`show ipv6 route` も同じロジックと、似たコードを使います。IPv6 のルーティングプロトコルは、隣接機器の間でリンクローカルアドレスを使うため、ネクストホップは多くの場合 **リンクローカル** アドレス (`fe80::`) で、出力インターフェイスが表示されます。

## 実際の仕組み

支店のルーターでテーブルを取得します。



### 判断を進める

- 172.16.5.0/24 への EIGRP のルートは表示されません。スタティックと EIGRP は同じ /24 を提供しています。スタティックの AD は 1、EIGRP の AD は 90 なので、インストールされたのはスタティックのルートだけです。
- 172.16.5.20 については、インストールされた 3 つのルートが一致します。デフォルトの /0、OSPF の /16、スタティックの /24 です。最長プレフィックス一致により、/24 が選ばれます。
- /24 は、バックアップリンクの 198.51.100.2 を指しています。これがチケットの原因を説明します。

### 1 つの宛先について確認する



このコマンドは、宛先がどのエントリを使っているかを、AD とネクストホップとともに正確に示します。テーブル全体を目で読むよりも速く、安全です。

### 修正

変更作業時間に、テストの残りのルートを削除すると、OSPF の /16 が給与サーバを再びカバーできるようになります。



変更後、`show ip route 172.16.5.20` は、「Known via ospf 1, distance 110」とネクストホップ 10.1.1.2 を表示するはずです。すると、EIGRP の /24 は、より低い AD のスタティックと競合しなくなるため表示されるようになり、最長一致によって勝ちます。そのため、チームはチケットを閉じる前に、古いパートナーの EIGRP のルートも削除し、結果をもう一度確認します。

:::predict `172.16.5.20` に static `/24` AD 1、OSPF `/16` AD 110、default `/0` が一致します。どの経路が使われますか？
AD より先に Longest Prefix Match を適用するため `/24` が選ばれます。static `/24` を除去して failover する場合、隠れた EIGRP `/24` AD 90 も確認します。
:::

:::warning Routing table のよくある誤読
- route code (`S`, `O`, `D`) と AD を混同しません。
- prefix length を先に比べ、同じ prefix の候補で AD、同じ protocol の候補で metric を比べます。
- 宛先付き `show ip route <address>` で next hop を確認します。
:::

:::exam-lens CCNA 200-301 v2.0 objective 3.1 routing table
- route code、prefix、next hop、metric、AD、gateway of last resort を読みます。
- Longest Prefix Match、AD、protocol metric の順で選択します。
- IPv4/IPv6 table を確認し、具体的な backup route と競合する protocol route を見つけます。
:::

## IOS XE の参照出力と console example

```text
O     172.16.0.0/16 [110/3] via 10.1.1.2, 00:12:44, GigabitEthernet0/0/1
```

```oca-lab
{
  "id": "ccna-l-3-1-rib-cli",
  "type": "terminal",
  "title": "Branch の Routing Table で Longest Prefix Match と AD を調べる",
  "prompt": "Branch#",
  "welcome": "Cisco IOS XE 17.9 Router Branch (lab console)\nTicket: payroll server 172.16.5.20 宛の traffic が fiber (10.1.1.2) でなく backup WAN (198.51.100.2) を通ります。\nIOS XE command を試してください: show ip route, show ip route 172.16.5.20, show ip route ospf, show ip route static",
  "trademark": "Simulated Cisco IOS XE CLI exercise. Cisco, IOS XE, and CCNA are registered trademarks of Cisco Systems, Inc. OpenCert Academy is not affiliated with or endorsed by Cisco Systems, Inc.",
  "commands": {
    "show ip route": "Gateway of last resort is 203.0.113.1 to network 0.0.0.0\n\nS*    0.0.0.0/0 [1/0] via 203.0.113.1\n      10.0.0.0/8 is variably subnetted, 2 subnets, 2 masks\nC        10.1.1.0/30 is directly connected, GigabitEthernet0/0/1\nL        10.1.1.1/32 is directly connected, GigabitEthernet0/0/1\nO     172.16.0.0/16 [110/3] via 10.1.1.2, 00:12:44, GigabitEthernet0/0/1\n      172.16.0.0/16 is variably subnetted\nS        172.16.5.0/24 [1/0] via 198.51.100.2",
    "show ip route 172.16.5.20": "Routing entry for 172.16.5.0/24\n  Known via \"static\", distance 1, metric 0\n  Routing Descriptor Blocks:\n  * 198.51.100.2\n      Route metric is 0, traffic share count is 1",
    "show ip route ospf": "O     172.16.0.0/16 [110/3] via 10.1.1.2, 00:12:44, GigabitEthernet0/0/1",
    "show ip route static": "S*    0.0.0.0/0 [1/0] via 203.0.113.1\nS     172.16.5.0/24 [1/0] via 198.51.100.2"
  },
  "tasks": [
    {
      "prompt": "IPv4 routing table 全体を show ip route で表示します",
      "accept": [
        "^show\\s+ip\\s+route$"
      ],
      "hint": "show ip route を実行",
      "success": "172.16.5.20 に一致する 3 prefix を確認: S* 0.0.0.0/0、O 172.16.0.0/16 (fiber 10.1.1.2)、S 172.16.5.0/24 (backup 198.51.100.2)。"
    },
    {
      "prompt": "show ip route 172.16.5.20 で宛先の選択 route を確認します",
      "accept": [
        "^show\\s+ip\\s+route\\s+172\\.16\\.5\\.20$"
      ],
      "hint": "show ip route 172.16.5.20 を実行",
      "success": "Longest Prefix Match により 172.16.5.0/24 (static, AD 1) が勝ちます (/24 > /16 > /0)。next hop は backup 198.51.100.2 です。"
    },
    {
      "prompt": "show ip route ospf で OSPF route を表示します",
      "accept": [
        "^show\\s+ip\\s+route\\s+ospf$"
      ],
      "hint": "show ip route ospf を実行",
      "success": "OSPF route 172.16.0.0/16 [110/3] via 10.1.1.2 は正常です。stale static /24 を削除する時は隠れた EIGRP /24 competitor (AD 90) も確認します。"
    }
  ]
}
```
