---
id: ccna-l-2.4b
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.4]
lang: ja
title: ping と traceroute で送信元ごとの到達性と経路 MTU を調べる
summary: 支店ルーターからの ping が成功しても端末から接続できない理由を調べます。送信元、パケット長、TTL を変えて結果を読み取ります。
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
  - url: https://www.rfc-editor.org/rfc/rfc1191
    title: "RFC 1191, Path MTU Discovery"
    checked: 2026-12-26
    expect: ["Path MTU Discovery"]
  - url: https://www.rfc-editor.org/rfc/rfc4861
    title: "RFC 4861, Neighbor Discovery for IP version 6"
    checked: 2026-12-26
    expect: ["Neighbor Discovery"]
  - url: https://www.rfc-editor.org/rfc/rfc9293
    title: "RFC 9293, Transmission Control Protocol"
    checked: 2026-12-26
    expect: ["Maximum Segment Size"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 変更後の障害: HQ に ping が通る BR1 から、支店利用者は接続できない
経路変更後、支店ルーター BR1 から本社の給与サーバー `10.100.5.20` への ping は成功します。ところが、支店 LAN（`192.168.40.0/24`）の端末からは接続できません。別の VPN では小さなパケットは通りますが、大きなファイルの転送が止まります。それぞれの障害に合わせて送信元を選び、一度に一つの条件を変えて調べます。
:::

## ICMP ping の記号と応答から分かること

`ping` は ICMP Echo Request (IPv4 は RFC 792、ICMPv6 は RFC 4443) を送り、Echo Reply を待ちます。IOS XE では各 probe が 1 文字で表示されます。

```text
記号    意味
  !     Echo Reply を受信
  .     制限時間内に応答なし
  U     ICMP Destination Unreachable を受信
  M     DF が設定され、断片化が必要なため転送できない
  &     転送中に TTL が尽きた
```

成功した ping は、**指定した source IP** から宛先 IP までの双方向 L3 routing と途中での ICMP 許可を示します。TCP 443 やアプリケーション daemon が listen していることまでは証明しません。

## 通常の `ping` が誤解を招く理由と Extended Ping

router から `ping 10.100.5.20` を実行すると、通常は egress WAN interface (`172.16.0.1` など) が source になります。HQ はそこへ戻せても、支店 LAN (`192.168.40.0/24`) への戻り route や、その subnet の source を filter する ACL は検証できません。**Extended ping** は対話形式 (`ping` -> `Extended commands [n]: y`) または IOS XE の 1 行構文で 4 項目を上書きします。

| Option | IOS XE 構文 | 切り分ける問い |
|---|---|---|
| **Source IP/interface** | `ping 10.100.5.20 source 192.168.40.1` | LAN subnet の戻り routing、NAT、ACL は機能するか |
| **Repeat count** | `ping 10.100.5.20 repeat 100` | 5 回では見逃す 2% の断続 loss があるか |
| **Datagram size + DF bit** | `ping 10.100.5.20 size 1500 df-bit` | 1500 バイトの IPv4 データグラムは断片化せずに通るか |
| **Sweep range** | 対話形式 `Sweep range of sizes: y` | GRE/IPsec tunnel が drop する byte threshold はどこか |

## IP TTL で hop をたどる `traceroute`

`traceroute` (IOS/Linux/macOS、Windows は `tracert`) は `TTL = 1`、次に `TTL = 2`、`TTL = 3` の 3 probe ずつ送ります。各 router が TTL を 1 減らし、`0` にした router が packet を破棄して ICMP Time Exceeded と IP/RTT を返します。Cisco IOS/Linux は高位 port (`33434+`) への UDP probe を使うため、最終宛先は ICMP Port Unreachable を返します。Windows `tracert` は ICMP Echo Request を使い、Echo Reply を受けます。

| 表示 | 運用上の意味 |
|---|---|
| hop 2 が `* * *`、hop 3 から応答 | hop 2 の応答は時間内に届きませんでした。後続のプローブはさらに先に到達しています。 |
| router IP 2 個が交互に続く | L3 routing loop |
| hop 3 で `H`/`N` unreachable | hop 3 が route 不在/ACL 等で packet を拒否 |
| hop 4 で RTT が 12 ms から 140 ms に上昇 | 複数回の結果と宛先の RTT を比較します。応答処理や戻り経路も測定値に影響します。 |

## `BR1` から支店の 2 つの障害を診断

### 1. 支店への戻り経路を調べる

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

hop 3 の HQ-R1 から支店 LAN の送信元に応答が届いています。そこで、給与サーバーのデフォルトゲートウェイを確認します。この事例では HQ-R1 とは別の機器です。その機器で `192.168.40.1` への経路を調べると、支店への経路もデフォルト経路もありません。変更前に正しい次ホップを経路の担当者と確認します。

### 2. トンネルを通過できるサイズを絞り込む

```text
BR1# ping 10.100.5.20 size 1500 df-bit
Packet sent with the DF bit set
MMMMM
Success rate is 0 percent (0/5)
```

`M` は断片化が必要でも DF の指定で転送できなかったことを示します。経路が一定で 1400 バイトが成功し、1420 バイトが `M` なら、経路 MTU は **1400〜1419 バイト** の範囲です。送信元と宛先を固定し、次は 1410 バイトを試します。隣り合うサイズで結果が変わるまで範囲を絞ります。タイムアウトだけでは上限を確定できません。

1400 バイトで繰り返し成功し、1401 バイトで断片化が必要なら、測定値は 1400 バイトです。IPv4 と TCP のヘッダーが各 20 バイトなら、TCP データは 1360 バイトです。MSS の調整は新しい TCP 接続に作用します。ICMP のサイズや戻り経路は変わりません。

### 非対称 routing、IPv6、TCP と ICMP の盲点

- **非対称 routing と stateful firewall**: `BR1` から HQ へは fiber (`Gi0/0/0`)、戻りは backup tunnel (`Tu1`) を通ると、stateless router の ping は成功しても、outbound `SYN` を見ていない firewall が TCP `SYN-ACK` を落とすことがあります。両端から source を指定した `traceroute` で path の非対称を確認します。
- **IPv6 の隣接機器**。Ethernet では Neighbor Discovery で次ホップのリンク層アドレスを解決します。同一リンクなら宛先自身、別のリンクなら通常はルーターです。キャッシュがあれば新しい問い合わせは不要です。リンクローカルアドレスには出力インターフェイスを指定します。IPv6 ルーターは中継パケットを断片化しないため、経路 MTU の検出には ICMPv6 Packet Too Big が重要です。
- **ICMP が block された場合の L4 確認**: Echo を落とす server firewall では `. . . . .` でも port 443 の状態は分かりません。先に `show ip arp` と `show ip route <dest>`、続いて `telnet <ip> 443`、`curl`、`Test-NetConnection` で TCP handshake を確認します。

### 変更後の検証と試験の判断

承認済みの経路変更後、支店 LAN を送信元として再試験し、支店の端末から給与システムに接続します。トンネルの障害では DF 付きの試験と新しいファイル転送を行い、両方の結果を記録します。断片化が必要という応答があれば送信元に通知が届いています。経路 MTU のブラックホールでは大きなパケットが失われ、必要な通知が届きません。

:::predict 確認前に診断する: `traceroute` は hop 2 で `* * *` なのに hop 5 まで 24 ms で到達します。なぜですか？
後続の応答から、少なくとも一部のプローブが先に進んだと分かります。ICMP 応答のレート制限、遅延、フィルターなどが考えられます。断続的な損失がないか、障害が起きた端末から実際のアプリケーションを確認します。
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

MTU の調査では、DF を設定した IPv4 データグラム全体のサイズを段階的に変え、成功する最大値を記録します。 tunnel の暗号化 header や GRE header は内側の packet より余分な bytes を使うため、物理 interface の MTU が通常値でも tunnel 上の実効 MTU は小さくなります。ICMP fragmentation-needed が遮断されると送信側は失敗理由を受け取れず、small ping は通るのに大きな transfer が停止する PMTUD black hole になります。適切な MTU/MSS を変更した後、small と large probe、TCP application test の順で再確認します。

:::exam-lens CCNA 200-301 v2.0 試験範囲 2.4 `ping`/`traceroute`
- IOS ping の reply、`.` timeout、`U` unreachable、`M` could not fragment、`&` TTL exceeded を解釈し、ping 成功が証明する範囲を説明します。
- `source`、`repeat`、`size`、`df-bit` で戻り route、ACL、tunnel MTU blackhole (`ip tcp adjust-mss`) を切り分けます。
- TTL を増やす `traceroute`、hop ごとの ICMP Time Exceeded、IOS の UDP と Windows の ICMP probe を説明し、loop と filter を区別します。
:::
