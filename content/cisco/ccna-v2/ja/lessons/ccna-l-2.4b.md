---
id: ccna-l-2.4b
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.4]
lang: ja
title: "ping, extended ping and traceroute: testing reachability and finding where a path breaks"
summary: "How to read ping and traceroute symbols, how to use extended ping to set the source, size and repeat count, and what ICMP and TTL tell you about the path."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://www.rfc-editor.org/rfc/rfc792
    title: "RFC 792, Internet Control Message Protocol"
    checked: 2026-11-23
    expect: ["Internet Control Message Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc791
    title: "RFC 791, Internet Protocol"
    checked: 2026-11-23
    expect: ["Internet Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc4443
    title: "RFC 4443, ICMPv6"
    checked: 2026-11-23
    expect: ["Internet Control Message Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 変更後の障害: HQ に ping が通る BR1 から、支店利用者は接続できない
夜間の routing 変更後、`BR1` は HQ payroll server `10.100.5.20` に 100% ping 成功しますが、支店 LAN (`192.168.40.0/24`) の laptop は接続できません。別の VPN tunnel は小さな ping を通す一方、大きな SMB file transfer が止まります。**extended `ping`**、**DF-bit MTU probe**、**TTL による `traceroute`** で非対称な戻り route と Path MTU blackhole を切り分けます。
:::

## ICMP ping の記号と応答から分かること

`ping` は ICMP Echo Request (IPv4 は RFC 792、ICMPv6 は RFC 4443) を送り、Echo Reply を待ちます。IOS XE では各 probe が 1 文字で表示されます。

```text
Symbol  Meaning
------  --------------------------------------------------------------
  !     Echo Reply received (round-trip L3 connectivity succeeded)
  .     Timeout (packet dropped silently or ICMP blocked by firewall)
  U     ICMP Destination Unreachable returned by an intermediate router
  N     Network Unreachable
  P     Protocol / Port Unreachable
  M     Could not fragment (DF bit set and packet exceeds link MTU)
  &     TTL exceeded in transit (often a routing loop)
  ?     Unknown packet type
```

成功した ping は、**指定した source IP** から宛先 IP までの双方向 L3 routing と途中での ICMP 許可を示します。TCP 443 やアプリケーション daemon が listen していることまでは証明しません。

## 通常の `ping` が誤解を招く理由と Extended Ping

router から `ping 10.100.5.20` を実行すると、通常は egress WAN interface (`172.16.0.1` など) が source になります。HQ はそこへ戻せても、支店 LAN (`192.168.40.0/24`) への戻り route や、その subnet の source を filter する ACL は検証できません。**Extended ping** は対話形式 (`ping` -> `Extended commands [n]: y`) または IOS XE の 1 行構文で 4 項目を上書きします。

| Option | IOS XE 構文 | 切り分ける問い |
|---|---|---|
| **Source IP/interface** | `ping 10.100.5.20 source 192.168.40.1` | LAN subnet の戻り routing、NAT、ACL は機能するか |
| **Repeat count** | `ping 10.100.5.20 repeat 100` | 5 回では見逃す 2% の断続 loss があるか |
| **Datagram size + DF bit** | `ping 10.100.5.20 size 1500 df-bit` | router fragmentation なしで Path MTU を測れるか |
| **Sweep range** | 対話形式 `Sweep range of sizes: y` | GRE/IPsec tunnel が drop する byte threshold はどこか |

## IP TTL で hop をたどる `traceroute`

`traceroute` (IOS/Linux/macOS、Windows は `tracert`) は `TTL = 1`、次に `TTL = 2`、`TTL = 3` の 3 probe ずつ送ります。各 router が TTL を 1 減らし、`0` にした router が packet を破棄して ICMP Time Exceeded と IP/RTT を返します。Cisco IOS/Linux は高位 port (`33434+`) への UDP probe を使うため、最終宛先は ICMP Port Unreachable を返します。Windows `tracert` は ICMP Echo Request を使い、Echo Reply を受けます。

| 表示 | 運用上の意味 |
|---|---|
| hop 2 が `* * *`、hop 3 から応答 | hop 2 が ICMP Time Exceeded を filter。link 断とは限らない |
| router IP 2 個が交互に続く | L3 routing loop |
| hop 3 で `H`/`N` unreachable | hop 3 が route 不在/ACL 等で packet を拒否 |
| hop 4 で RTT が 12 ms から 140 ms に上がる | hop 4 以降に WAN congestion/長距離 link |

## `BR1` から支店の 2 つの障害を診断

### 1. HQ の戻り route 不在を証明する

```text
BR1# ping 10.100.5.20
!!!!!  Success rate is 100 percent (5/5)

BR1# ping 10.100.5.20 source 192.168.40.1 repeat 10
Packet sent with a source address of 192.168.40.1
..........  Success rate is 0 percent (0/10)

BR1# traceroute 10.100.5.20 source 192.168.40.1
  1 172.16.0.2 12 msec 11 msec 12 msec
  2 172.16.0.6 19 msec 19 msec 20 msec
  3 10.100.0.1 22 msec 22 msec 21 msec
  4  *  *  *
```

hop 3 の `HQ-R1` (`10.100.0.1`) が最後に応答しています。`HQ-R1# show ip route 192.168.40.0` は `% Network not in table` を返し、支店 LAN への戻り route 不在を証明します。

### 2. GRE/IPsec tunnel の MTU blackhole を確認する

```text
BR1# ping 10.100.5.20 size 1500 df-bit
Packet sent with the DF bit set
MMMMM
Success rate is 0 percent (0/5)
```

`M` は、途中 router が MTU の小さい tunnel (例: 1400 byte) に 1500-byte frame を送る際、fragment が必要でも **Don't Fragment (DF)** bit のため送れないことを示します。成功するまで size を下げます (例: `1400` は成功、`1420` は `M`)。tunnel に `ip mtu 1400` と **`ip tcp adjust-mss 1360`** を設定します。

### 非対称 routing、IPv6、TCP と ICMP の盲点

- **非対称 routing と stateful firewall**: `BR1` から HQ へは fiber (`Gi0/0/0`)、戻りは backup tunnel (`Tu1`) を通ると、stateless router の ping は成功しても、outbound `SYN` を見ていない firewall が TCP `SYN-ACK` を落とすことがあります。両端から source を指定した `traceroute` で path の非対称を確認します。
- **IPv6 ICMPv6 と link-local**: IPv6 に別の ARP はありません。`ping 2001:db8:acad:10::50` は ICMPv6 Neighbor Solicitation (`FF02::1:FF00:0050`) を使います。直接接続された router の `FE80::` を ping すると、`FE80::/10` は全 interface に存在し得るため IOS XE が `Output Interface:` を尋ねます。ICMPv6 Type 2 (`Packet Too Big`) を遮断すると IPv6 Path MTU Discovery が壊れます。IPv6 router は transit 中の packet を fragment しません。
+- **ICMP が block された場合の L4 確認**: Echo を落とす server firewall では `. . . . .` でも port 443 の状態は分かりません。先に `show ip arp` と `show ip route <dest>`、続いて `telnet <ip> 443`、`curl`、`Test-NetConnection` で TCP handshake を確認します。

### 変更後の検証と試験の判断

HQ に `192.168.40.0/24` の戻り route を追加し、GRE tunnel に `ip tcp adjust-mss 1360` を設定した後、`BR1` で `ping 10.100.5.20 source 192.168.40.1 repeat 20` (100% `!`) と `ping 10.100.5.20 size 1400 df-bit` (`!`) を実行します。`traceroute 10.100.5.20 source 192.168.40.1` で最終 hop が応答し、hop 3 以降に `* * *` がないことを確認します。

:::predict 確認前に診断する: `traceroute` は hop 2 で `* * *` なのに hop 5 まで 24 ms で到達します。なぜですか？
hop 2 の firewall/hardened core router は ICMP Time Exceeded を返さないか rate-limit しているのでしょう。hop 3〜5 が低遅延で応答しているため **hop 2 は user traffic を転送しており、packet を drop していません**。
:::

:::warning `ping` と `traceroute` でよくある誤り
- router から普通の `ping` だけを実行する: WAN IP が source となり user LAN の戻り route/ACL 問題を隠します。
- `df-bit` なしで MTU を測る: fragmentation で正確な MTU mismatch が隠れる場合があります。
- 中間 hop の `* * *` だけで router 故障と判断する: 後続 hop の応答を見ます。
- ping 失敗を server offline の証拠とする: host firewall は ICMP Echo を落として TCP 443/22 を許可できます。
- IOS の中断 shortcut を忘れる: hung DNS lookup/長い `traceroute` は **Ctrl+Shift+6** (`^^`) で中断します。
:::

### 2 つの結果を change ticket に結び付ける

BR1 からの成功 probe は BR1 の送信元 address に対する戻り経路しか検査しません。支店 client の source subnet `192.168.40.0/24` を使った test が失敗するなら、HQ 側の route table と ACL にその prefix があるか確認します。`traceroute` の hop が途中で表示されなくても、その後の hop が応答する場合、途中 router が TTL exceeded を返さない設定である可能性があります。星印だけでそこを障害点と断定せず、終点の応答、route、interface counter を照合します。

MTU の調査では、DF を設定した probe の payload サイズを段階的に変え、成功する最大値を記録します。 tunnel の暗号化 header や GRE header は内側の packet より余分な bytes を使うため、物理 interface の MTU が通常値でも tunnel 上の実効 MTU は小さくなります。ICMP fragmentation-needed が遮断されると送信側は失敗理由を受け取れず、small ping は通るのに大きな transfer が停止する PMTUD black hole になります。適切な MTU/MSS を変更した後、small と large probe、TCP application test の順で再確認します。

:::exam-lens CCNA 200-301 v2.0 objective 2.4 `ping`/`traceroute`
- IOS ping の reply、`.` timeout、`U` unreachable、`M` could not fragment、`&` TTL exceeded を解釈し、ping 成功が証明する範囲を説明します。
- `source`、`repeat`、`size`、`df-bit` で戻り route、ACL、tunnel MTU blackhole (`ip tcp adjust-mss`) を切り分けます。
- TTL を増やす `traceroute`、hop ごとの ICMP Time Exceeded、IOS の UDP と Windows の ICMP probe を説明し、loop と filter を区別します。
:::
