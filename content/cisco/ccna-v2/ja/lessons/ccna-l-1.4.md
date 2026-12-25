---
id: ccna-l-1.4
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-1.4]
lang: ja
title: "IPv6 アドレッシング：アドレス種別、プレフィックス設計、グローバルユニキャスト、リンクローカル、ULA、マルチキャスト"
summary: "IPv6 アドレスの構造、ネットワークで遭遇する各アドレス種別、プレフィックスのサイジング、およびインターフェイス上のアドレス確認手順を学びます。"
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://www.rfc-editor.org/rfc/rfc8200
    title: "RFC 8200, Internet Protocol, Version 6 (IPv6) Specification"
    checked: 2026-11-23
    expect: ["IPv6"]
  - url: https://www.rfc-editor.org/rfc/rfc4291
    title: "RFC 4291, IP Version 6 Addressing Architecture"
    checked: 2026-11-23
    expect: ["Modified EUI-64"]
  - url: https://www.rfc-editor.org/rfc/rfc4193
    title: "RFC 4193, Unique Local IPv6 Unicast Addresses"
    checked: 2026-11-23
    expect: ["Unique Local"]
  - url: https://www.rfc-editor.org/rfc/rfc4861
    title: "RFC 4861, Neighbor Discovery for IP version 6"
    checked: 2026-11-23
    expect: ["Neighbor Discovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief キャンパス デュアルスタック展開：プロバイダ `/48` の割当と自動 `FE80::` アドレスの仕組み
ISP からキャンパス IPv6 展開向けに `2001:db8:acad::/48` が委任されました。VLAN プレフィックスを割り当て終える前に、若手エンジニアから「なぜすべてのルータインターフェイスにもう `FE80::` アドレスが付いているのか」「ある 1 行のグローバルコマンドを追加するまでなぜホストに IPv6 デフォルトゲートウェイが配られないのか」と質問が出ました。IPv6 短縮ルール、アドレススコープ、`/64` サブネット分割、Neighbor Discovery、および IOS XE 確認コマンドを押さえれば、IPv6 展開のつまずきをすべて解消できます。
:::

## IPv6 表記、短縮ルール、標準プレフィックス設計

IPv6 アドレスは **128 ビット**で、コロン区切りの 16 ビット 16 進数グループ（ヘクステット）8 個で表します。表記を短くする厳格なルールは 2 つだけです。
1. **各ヘクステット内の先頭のゼロを省略する**（`0db8` -> `db8`、`0000` -> `0`）。末尾のゼロは決して削りません（`1000` は `1000` のまま）。
2. **連続するオールゼロのヘクステットの並びを `::` に置き換える**（1 つのアドレスにつき**最大 1 回のみ**。`::` を 2 回使うと省略されたグループ数が曖昧になり構文エラーになります）。

例として、`2001:0db8:0000:0000:0000:0000:0000:0001` は **`2001:db8::1`** に短縮されます。反対に ACL やルーティング監査で短縮表記を 8 個の完全なヘクステットへ戻す際は、明示されているグループ数を数え、合計 8 個になるまで `0000` を補います（例：`2001:db8:acad::10` は `2001:0db8:acad:0000:0000:0000:0000:0010` に展開されます）。

### 16 進ニブルと `/48` から `/64` へのサブネット設計

IPv6 はすべての LAN でネットワークプレフィックスに **64 ビット**、インターフェイス識別子（IID）に **64 ビット**を割り当てるため、煩雑な 2 進数マスク計算ではなく 4 ビット（16 進 1 桁＝1 ニブル）境界で簡潔に分割できます。
- **キャンパス `/48` 委任（`2001:db8:acad::/48`）**：49 ビット目から 64 ビット目までの **16 ビット**（16 進 4 桁フル）を**サブネット ID**（`0000` から `ffff`）として使えるため、`65,536` 個の `/64` VLAN を確保できます。第 4 ヘクステットを VLAN ID に合わせる（VLAN 10 は `:10::/64`、VLAN 20 は `:20::/64`）とパケットキャプチャの可読性が高まります。
- **拠点 `/56` 委任（`2001:db8:acad:ab00::/56`）**：8 ビット（`ab00::/64` から `abff::/64`）が自由に使え、**256** 個の `/64` サブネットを取れます。
- **LAN で `/64` が必須である理由**：SLAAC と Neighbor Discovery は 64 ビットのインターフェイス ID を前提としています。ユーザーサブネットを `/80` や `/96` に長くするとクライアントの自動設定が動かなくなります。

| 標準プレフィックス長 | 残りビット数 | 代表的な運用割当 |
|---|---|---|
| **`/32`** | 96 | ISP／地域レジストリ割当 |
| **`/48`** | 80 | 企業キャンパス拠点（`65,536` 個の標準 `/64` VLAN サブネット） |
| **`/56`** または **`/60`** | 72 または 68 | 小規模オフィス／拠点委任（`256` 個または `16` 個の `/64` サブネット） |
| **`/64`** | 64 | **すべての標準 LAN／VLAN**（SLAAC で必須） |
| **`/127`** | 1 | ポイントツーポイントのルータ間リンク（RFC 6164。`/64` を使う設計も多い） |
| **`/128`** | 0 | 単一ホストまたはルータのループバックインターフェイス |

16 進 1 桁は **4 ビット**に相当します。たとえば `2001:db8:acad:1230::/60` の `/60` 委任では最初の 60 ビット（先頭 15 桁）が固定され、残る 16 桁目（`0` から `f`）で **16 個の `/64` サブネット**（`1230::/64` から `123f::/64`）を作れます。

## IPv6 アドレス種別と Neighbor Discovery（ブロードキャストなし）

| アドレス種別 | プレフィックス／値 | スコープと役割 |
|---|---|---|
| **グローバルユニキャスト（GUA）** | **`2000::/3`**（`2xxx` または `3xxx`） | インターネット上でグローバルに経路制御可能（パブリック IPv4 に相当） |
| **リンクローカル** | **`FE80::/10`** | 単一リンク内のみ有効、**ルーティング不可**。全 IPv6 IF で自動生成され、ND と経路のネクストホップに使用 |
| **ユニークローカル（ULA）** | **`FC00::/7`**（実運用では **`FD00::/8`**） | 内部プライベート用（RFC 4193）。パブリックインターネットではルーティングされない |
| **マルチキャスト** | **`FF00::/8`** | 1 対多配信。**IPv4 ブロードキャストを完全に置き換える** |
| **ループバック** | **`::1/128`** | ローカルホストスタック（IPv4 の `127.0.0.1` に相当） |
| **未指定** | **`::/128`** | 起動時／DAD 実行中の「まだアドレスなし」（なお `::/0` がデフォルトルート） |
| **エニーキャスト** | ユニキャスト空間から割当 | 複数サーバへ同一 IP を設定し、ルーティングで最寄りノードへ届ける |

覚えるべき主要なリンクローカルマルチキャストグループ（`FF02::/16`）：
- **`FF02::1`**：ローカルリンク上の全 IPv6 ノード（ブロードキャストの代替）。
- **`FF02::2`**：ローカルリンク上の全 IPv6 ルータ。
- **`FF02::5` / `FF02::6`**：OSPFv3 全ルータ／DR。
- **`FF02::1:FFxx:xxxx`**：**要請ノードマルチキャスト**。ユニキャストアドレスの末尾 24 ビットから生成され、**ICMPv6 Neighbor Discovery（RFC 4861）** で使用されます（NS/NA メッセージが IPv4 ARP を置き換え、RS/RA メッセージがプレフィックスとデフォルトゲートウェイを配布します）。

## インタラクティブ Cisco IOS XE CLI コンソール：`R1#` で IPv6 インターフェイスと経路を確認

`Vlan10` へ `2001:db8:acad:10::1/64` を設定した後のキャンパスルータ `R1#` で、IPv6 アドレス割当と接続／ローカル経路を確認してください。

```oca-lab
{
  "id": "ccna-l-1-4-ipv6-cli",
  "type": "terminal",
  "title": "R1 での IPv6 インターフェイス、リンクローカルアドレス、接続ルートの確認",
  "prompt": "R1#",
  "welcome": "Cisco IOS XE 17.9 ルータ R1（ラボコンソール）\n拠点プレフィックス：2001:db8:acad::/48。グローバル設定 'ipv6 unicast-routing' は有効化済みです。\n実行できる IOS XE コマンド：show ipv6 interface brief, show ipv6 route connected, show ipv6 neighbors",
  "trademark": "Simulated Cisco IOS XE CLI exercise. Cisco, IOS XE, and CCNA are registered trademarks of Cisco Systems, Inc. OpenCert Academy is not affiliated with or endorsed by Cisco Systems, Inc.",
  "commands": {
    "show ipv6 interface brief": "GigabitEthernet0/0/0   [up/up]\n    FE80::1\n    2001:DB8:ACAD:FF00::\nVlan10                 [up/up]\n    FE80::1\n    2001:DB8:ACAD:10::1\nVlan20                 [up/up]\n    FE80::A2B4:39FF:FE12:3402\n    2001:DB8:ACAD:20::1",
    "show ipv6 int brief": "GigabitEthernet0/0/0   [up/up]\n    FE80::1\n    2001:DB8:ACAD:FF00::\nVlan10                 [up/up]\n    FE80::1\n    2001:DB8:ACAD:10::1\nVlan20                 [up/up]\n    FE80::A2B4:39FF:FE12:3402\n    2001:DB8:ACAD:20::1",
    "show ipv6 route connected": "IPv6 Routing Table - default - 6 entries\nC   2001:DB8:ACAD:10::/64 [0/0]\n     via Vlan10, directly connected\nL   2001:DB8:ACAD:10::1/128 [0/0]\n     via Vlan10, receive\nC   2001:DB8:ACAD:20::/64 [0/0]\n     via Vlan20, directly connected\nL   2001:DB8:ACAD:20::1/128 [0/0]\n     via Vlan20, receive\nC   2001:DB8:ACAD:FF00::/127 [0/0]\n     via GigabitEthernet0/0/0, directly connected",
    "show ipv6 route local": "L   2001:DB8:ACAD:10::1/128 [0/0]\n     via Vlan10, receive\nL   2001:DB8:ACAD:20::1/128 [0/0]\n     via Vlan20, receive\nL   FF00::/8 [0/0]\n     via Null0, receive",
    "show ipv6 neighbors": "IPv6 Address                              Age Link-layer Addr State Interface\nFE80::2                                     1 0050.56a1.0099  REACH Gi0/0/0\n2001:DB8:ACAD:10::55                        0 0050.56a1.0011  REACH Vl10"
  },
  "tasks": [
    {
      "prompt": "show ipv6 interface brief で IPv6 有効インターフェイスの FE80:: と GUA を表示してください",
      "accept": ["^show\\s+ipv6\\s+int(erface)?\\s+brief$"],
      "hint": "実行コマンド：show ipv6 interface brief",
      "success": "FE80:: リンクローカル（Gi0/0/0 と Vlan10 で FE80::1 が重複使用できる点に注目）と 2001:DB8:ACAD:: の GUA を確認しました。"
    },
    {
      "prompt": "show ipv6 route connected で IPv6 RIB の直接接続 /64 プレフィックスと /128 ローカルホストルートを確認してください",
      "accept": ["^show\\s+ipv6\\s+route\\s+connected$"],
      "hint": "実行コマンド：show ipv6 route connected",
      "success": "Vlan10、Vlan20、および /127 アップリンクの C（/64 connected）と L（/128 local）エントリを確認しました。"
    },
    {
      "prompt": "show ipv6 neighbors で ICMPv6 Neighbor Discovery キャッシュ（ARP の代替）を確認してください",
      "accept": ["^show\\s+ipv6\\s+neighbors$"],
      "hint": "実行コマンド：show ipv6 neighbors",
      "success": "ICMPv6 Neighbor Solicitation / Advertisement により学習された REACHable なレイヤ 2 MAC マッピングを確認しました。"
    }
  ]
}
```

## IPv6 転送の有効化と手動リンクローカルアドレス

Cisco IOS XE では、インターフェイスに `ipv6 address` を設定するだけでは IPv6 ルータとして動作しません。IPv6 パケットの転送と ICMPv6 Router Advertisement（RA）の送信を行うには、グローバル設定 **`ipv6 unicast-routing`** を有効にする必要があります。

```text
R1(config)# ipv6 unicast-routing
R1(config)# interface Vlan10
R1(config-if)# ipv6 address 2001:db8:acad:10::1/64
R1(config-if)# ipv6 address FE80::1 link-local
R1(config-if)# no shutdown
```

リンクローカルアドレスは単一リンク内でしか意味を持たないため、ルータの全インターフェイスで `FE80::1` を再利用するとデフォルトゲートウェイの視認性が高まります。なお、`FE80::` の隣接機器へ ping する際は**送出インターフェイス**（`Output Interface: GigabitEthernet0/0/0`）の指定が必須です。

### Neighbor Discovery（NDP）対 IPv4 ARP、およびデュアルスタック移行

IPv6 が IPv4 の ARP をどのように置き換えているかを理解すると、CLI 出力と障害パターンの意味が明確になります。
- **要請ノードマルチキャスト（`FF02::1:FFxx:xxxx`）**：IPv4 のように VLAN 全体へレイヤ 2 ブロードキャスト `FF:FF:FF:FF:FF:FF` で ARP リクエストをばら撒くのではなく、IPv6 はターゲットアドレスの下位 24 ビットを `FF02::1:FFxx:xxxx` へマッピングします。下位 24 ビットが一致する端末だけが Neighbor Solicitation（`NS`）を処理するため、Wi-Fi や大規模 VLAN での不要なマルチキャスト割り込みが激減します。
- **`show ipv6 neighbors` の状態遷移**：`REACH` は双方向到達性が直近で確認済みであることを意味し、`STALE` はタイマー満了により次の送信時に NDP が再確認することを示します。`INCMP` は Neighbor Solicitation に対する応答が未着の状態（IPv4 ARP の `Incomplete` に相当）です。
- **ユニークローカル（ULA `FC00::/7`）とグローバルユニキャスト（`2000::/3`）**：ULA（40 ビットの擬似乱数グローバル ID を持つ `FD00::/8`）は ISP ブロックなしに安定した社内ラボ／管理用アドレスを提供しますが、世界一意ではなくデフォルトで NAT もされないため、境界ファイアウォールで `FD00::/8` がインターネットへ漏洩しないよう遮断する必要があります。

### 変更ウィンドウでの確認と試験選択肢の見極め

本番 SVI で IPv6 を有効化する際は、事前に 3 項目を確認してください。グローバルに `ipv6 unicast-routing` が入っていること、`show ipv6 interface brief` で `[up/up]` と想定どおりの `FE80::`＋`2001:...` が表示されていること、そして `show ipv6 route connected` で **`C`（`/64` 直接接続サブネット）** と **`L`（`/128` ルータ受信ローカルルート）** が揃っていることです。試験問題では、1 つのアドレスに `::` を 2 回含む選択肢や、ユーザー用 SLAAC VLAN に `/80` を推奨する選択肢を直ちに除外してください。

新しい IOS XE ルータの `Vlan10`（`up/up`）に `ipv6 address 2001:db8:acad:10::1/64` を設定しましたが、VLAN 10 のクライアントがグローバルアドレスもデフォルトゲートウェイも学習しません。

:::predict 確認前の予測：なぜ LAN ホストが Router Advertisement を受け取れないのでしょうか？
グローバルコマンド **`ipv6 unicast-routing`** が抜けています。この設定がないと IOS XE は単なる IPv6 ホストとして振る舞い、インターフェイス間のパケット転送も ICMPv6 Router Advertisement の送信も行いません。
:::

:::warning IPv6 アドレッシングのよくある落とし穴
- **`ipv6 unicast-routing` の設定忘れ**：インターフェイスは `[up/up]` で GUA も付いているのに、転送も RA 送信も止まったままになります。
- **1 つのアドレスに `::` を 2 回使う（`2001:db8::1::5`）**：構文エラーです。`::` は最大 **1 回のみ**使えます。
- **LAN サブネットに `/64` より長いプレフィックス（`/80` や `/96`）を使う**：64 ビットの IID を前提とする SLAAC が動作しなくなります。
- **送出インターフェイスを指定せずに `FE80::` リンクローカルへ ping する**：`FE80::/10` は全リンクに存在するため宛先インタフェースが一意に決まりません。
- **`FC00::/7`／`FD00::/8`（ULA）をインターネットで経路制御可能とみなす**：ULA は RFC 1918 に相当するプライベート内部アドレスです。
:::

:::exam-lens CCNA 200-301 v2.0 試験範囲 1.4 IPv6 アドレッシングチェックリスト
- 128 ビット IPv6 アドレスを正確に短縮・展開し（先頭ゼロ削除、`::` は最大 1 回）、`/48`、`/56`、`/60` 委任から切り出せる `/64` サブネット数を算出する。
- GUA（`2000::/3`）、リンクローカル（`FE80::/10`）、ULA（`FC00::/7`）、マルチキャスト（`FF00::/8`、`FF02::1`、`FF02::2`、`FF02::1:FFxx:xxxx`）、ループバック（`::1`）、未指定（`::`）、エニーキャストを識別する。
- `ipv6 unicast-routing` とインターフェイスアドレスを設定し、`show ipv6 interface brief`、`show ipv6 route connected`、`show ipv6 neighbors` で検証する。
:::
