---
id: ccna-l-3.2
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-3.2]
lang: ja
title: "IPv4 と IPv6 のスタティックルートのトラブルシューティング: デフォルト、ネットワーク、ホスト、フローティングスタティック"
summary: "IPv4 と IPv6 で、IOS 上の各種スタティックルートを設定する方法、各ネクストホップの形式と必要な場面、そしてスタティックルートを静かに失敗させる誤り (決して引き継がないフローティングスタティックを含む) を説明します。"
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-24
  - url: https://www.rfc-editor.org/rfc/rfc8200
    title: "RFC 8200, Internet Protocol, Version 6 (IPv6) Specification (IETF)"
    checked: 2026-11-24
    expect: ["IPv6"]
  - url: https://www.rfc-editor.org/rfc/rfc4632
    title: "RFC 4632, Classless Inter-domain Routing (CIDR) (IETF)"
    checked: 2026-11-24
    expect: ["Classless Inter-domain Routing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 支店回線切替の事後検証: 上流 fiber 断後も backup LTE 静的経路が有効にならない
支店のルーターには、ISP への光ファイバのリンクと、バックアップの LTE ルーターがあります。エンジニアは、光ファイバ経由のスタティックのデフォルトルート、LTE 経由のフローティングスタティックのデフォルトルート、パートナーのサブネットへのネットワークルート、監視サーバへのホストルートを設定していました。先週、光ファイバの事業者で、支店自身の機器の範囲を超える障害がありました。光ファイバのインターフェイスは up のままで、トラフィックは LTE に移らず、支店は 3 時間オフラインになりました。インシデントレビューでは、その理由を説明し、他のスタティックルートに隠れた障害がないかを確認し、次の変更作業時間の修正案を出すよう求められています。
:::

## 押さえておくべきこと

### スタティックルートが今も重要な理由

スタティックルートは単純で予測可能であり、プロトコルのトラフィックを使いません。ISP へのデフォルトルート、出口が 1 つしかないスタブ拠点、バックアップの経路、特定のサーバへのホストルートなどによく使われます。その弱点は、トラッキングを追加しない限り、ローカルのインターフェイスを超える障害に反応しないことです。

### スタティックルートの種類

| 種類 | IPv4 の例 | IPv6 の例 |
|---|---|---|
| **デフォルト** | `ip route 0.0.0.0 0.0.0.0 203.0.113.1` | `ipv6 route ::/0 2001:db8:f::1` |
| **ネットワーク** | `ip route 10.80.0.0 255.255.0.0 10.1.1.2` | `ipv6 route 2001:db8:80::/48 2001:db8:1::2` |
| **ホスト** | `ip route 10.9.9.9 255.255.255.255 10.1.1.2` | `ipv6 route 2001:db8:9::9/128 2001:db8:1::2` |
| **フローティングスタティック** | `ip route 0.0.0.0 0.0.0.0 198.51.100.1 5` | `ipv6 route ::/0 2001:db8:e::1 5` |

IPv4 のスタティックルートは、ドット区切りの 10 進数のマスクを使います。IPv6 のスタティックルートは、プレフィックス長の表記を使います。フローティングスタティックの末尾の数字は、その管理距離です。

### フローティングスタティックルート

**フローティングスタティック**は、同じプレフィックスに対するプライマリのルートより高い管理距離を持ちます。プライマリがテーブルにある間、フローティングのルートは外に留まります。プライマリが消えると、フローティングのルートがインストールされます。その AD は、プライマリの AD より高くなければなりません。プライマリがスタティックなら 1 より大きく、プライマリが OSPF から学習されたものなら 110 より大きくなければなりません。

### ネクストホップの形式

| 形式 | 例 | 補足 |
|---|---|---|
| **ネクストホップの IP** | `ip route 10.80.0.0 255.255.0.0 10.1.1.2` | ルーターは再帰的なルックアップを行い、出力インターフェイスを見つける |
| **出力インターフェイス** | `ip route 10.80.0.0 255.255.0.0 Serial0/1/0` | ポイントツーポイントのリンクでは問題ない。Ethernet では、すべての宛先についてルーターが ARP を出してしまう |
| **完全指定** | `ip route 10.80.0.0 255.255.0.0 GigabitEthernet0/0/1 10.1.1.2` | インターフェイスとネクストホップを一緒に指定する |

IPv6 では、**リンクローカル** のネクストホップは 1 つのリンク上でしか意味を持たないため、完全に指定しなければなりません。例: `ipv6 route ::/0 GigabitEthernet0/0/0 fe80::1`。

### IPv6 の前提条件

`ipv6 unicast-routing` が設定されるまで、ルーターは IPv6 のパケットを転送しません。これがないと、IPv6 のスタティックルートは設定に表示されていても、ルーターはホストのように動作します。

### スタティックルートがインストールされるとき

ネクストホップの IP を持つスタティックルートは、そのネクストホップが別のルートで到達可能であればインストールされます。出力インターフェイスを持つスタティックルートは、そのインターフェイスが up している間インストールされます。どちらも、次の機器を超えた経路は確認しません。これが支店の停止の根本原因です。光ファイバのインターフェイスが up のままだったため、プライマリのデフォルトルートはテーブルに残り、フローティングスタティックは引き継がなかったのです。

### 実際の経路を追跡する

よくある修正は、プライマリのルートを到達性のテストに結びつけることです。IOS では、これは IP SLA とオブジェクトトラッキングで行います。IP SLA はプローブを送り、トラックオブジェクトがそのプローブの結果に従い、トラックが down したときにスタティックルートが削除されます。これは CCNA の目標を少し超えますが、あなたがトラブルシューティングしている障害を説明します。

## 実際の仕組み

まず設定とテーブルを確認します。



### 見つかった障害

1. **デフォルトルートがフェイルオーバーしなかった。** プライマリの AD 1、フローティングの AD 5 は正しいのですが、ISP の経路がインターフェイスを超えて失敗したとき、プライマリを削除するものがありません。
2. **パートナーのルートのマスクが誤っている。** パートナーは 10.80.0.0/16 を所有していますが、ルートは 255.255.255.0 を使っているため、10.80.0.0/24 しかカバーされていません。10.80.1.0 以上のホストは、デフォルトルートに流れてしまいます。
3. **ホストルートがテーブルにない。** 10.1.1.6 はどの接続されたサブネットにもないため、再帰的なルックアップが失敗し、ルートはインストールされません。正しいネクストホップは 10.1.1.2 です。
4. **IPv6 のデフォルトルートが無効。** 出力インターフェイスのないリンクローカルのネクストホップは、拒否されるか、決して使えません。インターフェイスが必要です。

### 修正後の設定



実際のネットワークでは、プローブの宛先は ISP の最初の機器より先にあるもの、たとえば、事業者が ping を許可しているサーバにするべきです。そうすると、テストが失敗した経路をカバーできます。

### 確認



次の変更作業時間に、チームはテストとして ISP 側の光ファイバのインターフェイスをシャットダウンし、`show track 1` が down になるのを確認し、`show ip route 0.0.0.0` が、AD 5 の LTE のネクストホップを表示することを確認します。

:::predict upstream fiber が down したとき、floating static LTE route が RIB に現れる条件は何ですか？
primary route が routing table から消え、floating route の AD が残った route source より高く、next hop が解決できる必要があります。interface state だけでなく追跡対象も確認します。
:::

:::warning Static route のよくある失敗
- exit interface だけの Ethernet static route は隣接 subnet に広く ARP することがあります。適切な next-hop、または fully specified route を選びます。
- recursive next hop が別 route で解決されるか確認します。IPv6 link-local next hop には interface を指定します。
- floating static の AD が primary route より低いと、backup でなく通常の route になります。
- upstream reachability を判定するには必要に応じて object tracking/IP SLA を使います。
:::

:::exam-lens CCNA 200-301 v2.0 objective 3.2 static routes
- default、network、host、floating static route の prefix と用途を判別します。
- recursive、directly attached、fully specified next-hop form を選びます。
- IPv4/IPv6 の route、AD、next-hop resolution から failover 条件を説明します。
:::

## IOS XE の参照出力と console example

```text
Branch# show running-config | include ip route|ipv6 route
ip route 0.0.0.0 0.0.0.0 203.0.113.1
ip route 0.0.0.0 0.0.0.0 198.51.100.1 5
ip route 10.80.0.0 255.255.255.0 10.1.1.2
ip route 10.9.9.9 255.255.255.255 10.1.1.6
ipv6 route ::/0 fe80::1
```

```text
! Corrected config with IP SLA object tracking for real failover
ip sla 1
 icmp-echo 203.0.113.1 source-interface GigabitEthernet0/0/0
 frequency 10
ip sla schedule 1 life forever start-time now
track 1 ip sla 1 reachability

ip route 0.0.0.0 0.0.0.0 203.0.113.1 track 1
ip route 0.0.0.0 0.0.0.0 198.51.100.1 5
ip route 10.80.0.0 255.255.0.0 10.1.1.2
ip route 10.9.9.9 255.255.255.255 10.1.1.2
ipv6 route ::/0 GigabitEthernet0/0/0 fe80::1
```
