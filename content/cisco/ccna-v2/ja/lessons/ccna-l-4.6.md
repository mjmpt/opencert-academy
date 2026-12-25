---
id: ccna-l-4.6
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-4.6]
lang: ja
title: "IPv4 アクセス コントロール リスト: 標準、拡張、番号付き、名前付き"
summary: "ACL がワイルドカード マスクでトラフィックを照合する方法、標準 ACL と拡張 ACL の違い、各種類の配置場所、暗黙の拒否、インターフェイスと VTY 回線での読み取り、編集、適用の方法を扱います。"
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.rfc-editor.org/rfc/rfc791
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-11-25
    expect: ["Internet Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc9293
    title: "RFC 9293, Transmission Control Protocol (IETF)"
    checked: 2026-11-25
    expect: ["Transmission Control Protocol"]
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/c9000/security/acls/acls-configuration-guide/access-control-lists.html
    title: "Cisco IOS XE ACL configuration guide and named extended IPv4 examples"
    checked: 2026-12-23
    expect: ["implicit deny", "ip access-list extended", "ip access-group"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 学内のアクセス制御見直し: 成績サーバを隔離しながら学生の Web と DNS を維持する
ある学校のネットワーク チームは、学生が成績サーバーにアクセスする事故の後、IT 責任者からチケットを受け取りました。ルールはこれで文書化されました。192.168.20.0/24 の学生は Web を閲覧できますが、10.1.1.10 の成績サーバーには決して到達してはなりません。192.168.10.0/24 の教職員は、すべてに到達できます。IT サブネット 192.168.99.0/24 だけが、ルーターへの SSH セッションを開けます。ACL を書き、適用する場所を選び、学生の DNS を壊さずに、カウンターで動作を証明しなければなりません。
:::

## standard/extended ACL と wildcard mask の基本

### ACL とは

**アクセス コントロール リスト (ACL)** は、許可と拒否のステートメントを順序付けたリストです。各ステートメントは **アクセス コントロール エントリ (ACE)** です。ルーターは ACL を使って、インターフェイス上のトラフィックをフィルタリングし、管理アクセスを制限し、NAT などほかの機能の対象トラフィックを選択します。

### 照合の仕組み

- ACE は **上から下へ** 順番に確認されます。**最初に一致したもの** で判断が決まり、それ以降の行は確認されません。
- すべての ACL の最後には、目に見えない **暗黙の deny any** があります。どの行にも一致しないトラフィックは破棄されます。
- 拒否の行だけからなる ACL は、すべてをブロックします。残りのトラフィックは暗黙の拒否に該当するためです。
- ACL はインターフェイスに 1 方向で適用されます: `ip access-group NAME in` または `out`。各インターフェイスは、方向ごとに 1 つの IPv4 ACL を持てます。
- 参照されているのに存在しない ACL は、ほとんどの IOS バージョンですべてのトラフィックを許可します。そのため、ミスが見えにくくなります。

### ワイルドカード マスク

ACL は、アドレスの範囲を **ワイルドカード マスク** で照合します。ワイルドカード マスクはサブネット マスクの反転です。0 のビットは「一致しなければならない」、1 のビットは「無視する」を意味します。

| 範囲 | アドレスとワイルドカード | キーワード形式 |
|---|---|---|
| 192.168.20.0/24 | `192.168.20.0 0.0.0.255` | |
| 10.1.1.0/26 | `10.1.1.0 0.0.0.63` | |
| ホスト 1 台 10.1.1.10 | `10.1.1.10 0.0.0.0` | `host 10.1.1.10` |
| すべてのアドレス | `0.0.0.0 255.255.255.255` | `any` |

サブネット マスクに対応するワイルドカードを求めるには、各オクテットを 255 から引きます。255.255.255.192 は 0.0.0.63 になります。

### 標準 ACL と拡張 ACL

| | 標準 | 拡張 |
|---|---|---|
| 照合する対象 | 送信元アドレスのみ | プロトコル、送信元、宛先、ポートなど |
| 番号の範囲 | 1 から 99、1300 から 1999 | 100 から 199、2000 から 2699 |
| 配置 | **宛先の近く** | **送信元の近く** |
| 一般的な用途 | VTY アクセス、NAT とルーティングのフィルター | インターフェイスのトラフィック フィルタリング |

送信元の近くに標準 ACL を置くと、その送信元からのすべての通信をブロックしてしまいます。標準 ACL は宛先を見られないためです。送信元の近くに拡張 ACL を置くと、不要なトラフィックがネットワークを横断する前に破棄されます。

### 番号付き ACL と名前付き ACL

番号付き ACL は、グローバル コンフィギュレーションで `access-list 101 ...` と入力して作成します。**名前付き ACL** は `ip access-list standard NAME` または `ip access-list extended NAME` を使い、独自のコンフィギュレーション モードを持ちます。名前付き ACL は読みやすく編集しやすいのが特徴です。各行には **シーケンス番号** (既定では 10、20、30) があるため、リスト全体を書き直さずに、2 行の間に行を挿入したり、1 行を削除したりできます。`remark` の行で、各エントリの目的を記載できます。

### 拡張 ACE の構文



プロトコルには `ip`、`tcp`、`udp`、`icmp` があります。演算子には `eq`、`gt`、`lt`、`neq`、`range` があります。ポートには、番号のほか、`www` や `domain` のような名前を指定できます。

## ACL policy の設定と確認

### 学生用 ACL

学生のゲートウェイは、VLAN 20 のスイッチ仮想インターフェイスです。そこに拡張 ACL を受信方向で適用すると、ルーテッド ネットワークに入るトラフィックを送信元の近くでフィルタリングできます。



順序が重要です。ポート 443 の permit が先頭にあり、成績サーバーが 443 で待ち受けていた場合、学生はそのサーバーに到達できてしまいます。10 行目は permit より上に置いたままにしてください。40 行目がないと、学生は名前を解決できず、閲覧も失敗します。ACL は VLAN 20 にだけ適用されるため、教職員のトラフィックには影響しません。

### SSH をルーターに制限する



ここでは標準 ACL が適しています。ルーターは送信元を確認するだけでよく、宛先はルーター自身だからです。`access-class` は、この ACL を VTY 回線に適用します。

### 書き直さずに編集する

1 週間後、学生が実験のために ping を必要とするようになりました。チームは行を 1 つ挿入します。



`no 30` を実行すると、30 行目が削除されます。多数の編集の後で行番号を振り直すには、`ip access-list resequence STUDENTS-IN 10 10` を使います。

### 動作の証明



10 行目の 12 件の一致は、成績サーバーへのブロックされた試行を示します。カウンターは証拠としてチケットに記載します。

:::predict students VLAN から `grades-srv 10.1.1.10:443` への通信は deny され、Internet HTTPS と DNS は通す必要があります。ACL の ACE をどう並べますか？
特定の grades server deny を広い HTTPS permit より前に置き、DNS permit も追加します。ACL は上から最初に一致した ACE で判定し、末尾に暗黙の deny any があります。
:::

:::warning ACL のよくある設定誤り
- standard ACL は source address のみを照合し、destination に近い場所へ配置します。extended ACL は protocol、source、destination、port を照合し、通常は source に近い位置へ置きます。
- wildcard mask の `0` は一致必須、`1` は無視です。subnet mask と読み違えません。
- named ACL の sequence number で編集し、permit/deny の順序を見直します。既存 session に効く `established` は完全な stateful firewall ではありません。
- VTY ACL を適用する前に管理元を許可し、lockout しないことを確認します。
:::

:::exam-lens CCNA 200-301 v2.0 objective 4.6 IPv4 ACL
- standard/extended、numbered/named ACL と wildcard mask を区別します。
- first-match と implicit deny any を適用し、ACE の順序と配置方向を判断します。
- interface/VTY への適用後に hit counter と許可/拒否 traffic を確認します。
:::

Cisco IOS XE の名前付き extended ACL の作成と interface への適用は、[IOS XE ACL 設定ガイド](https://www.cisco.com/c/en/us/td/docs/switches/lan/c9000/security/acls/acls-configuration-guide/access-control-lists.html)を参照してください。本文の例は同じ first-match 判定を学内 VLAN に合わせています。

## IOS XE の設定例と診断出力

```oca-lab
{
  "id": "ccna-l-4-6-acl-policy",
  "type": "policy",
  "evaluation": "first-match",
  "title": "Vlan20 の拡張 ACL を上から確認 (STUDENTS-IN)",
  "prompt": "STUDENTS-IN の ACE を有効/無効にし、学生が Internet HTTPS と DNS を使えるようにし、grades-srv (10.1.1.10) を遮断し、implicit deny で SSH を拒否してください。",
  "trademark": "Illustrative Cisco IOS XE IPv4 ACL evaluation exercise. Cisco, IOS XE, and CCNA are registered trademarks of Cisco Systems, Inc. OpenCert Academy is not affiliated with Cisco Systems, Inc.",
  "rules": [
    {
      "id": "seq10-deny-grades",
      "effect": "DENY",
      "subject": "students-vlan20",
      "action": "*",
      "resource": "grades-srv",
      "enabled": false
    },
    {
      "id": "seq30-permit-https-any",
      "effect": "ALLOW",
      "subject": "students-vlan20",
      "action": "tcp_443",
      "resource": "*",
      "enabled": true
    },
    {
      "id": "seq35-late-deny-grades",
      "effect": "DENY",
      "subject": "students-vlan20",
      "action": "*",
      "resource": "grades-srv",
      "enabled": true
    },
    {
      "id": "seq40-permit-dns",
      "effect": "ALLOW",
      "subject": "students-vlan20",
      "action": "udp_53",
      "resource": "dns-srv",
      "enabled": false
    },
    {
      "id": "seq99-bad-permit-ssh",
      "effect": "ALLOW",
      "subject": "students-vlan20",
      "action": "tcp_22",
      "resource": "core-router",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "学生 -> 成績サーバ (10.1.1.10) TCP 443",
      "subject": "students-vlan20",
      "action": "tcp_443",
      "resource": "grades-srv",
      "expect": "DENY",
      "explain": "seq10-deny-grades を有効化して seq30 より前に特定 deny を一致させます。seq35 だけでは seq30 が先に許可します。"
    },
    {
      "label": "学生 -> Internet Web server TCP 443",
      "subject": "students-vlan20",
      "action": "tcp_443",
      "resource": "internet-web",
      "expect": "ALLOW",
      "explain": "先行 rule が一致しなければ seq30-permit-https-any が HTTPS を許可します。"
    },
    {
      "label": "学生 -> 学内 DNS server UDP 53",
      "subject": "students-vlan20",
      "action": "udp_53",
      "resource": "dns-srv",
      "expect": "ALLOW",
      "explain": "seq40-permit-dns を有効化します。TCP 80/443 が許可されても UDP 53 がなければ名前解決できません。"
    },
    {
      "label": "学生 -> core router TCP 22 (SSH)",
      "subject": "students-vlan20",
      "action": "tcp_22",
      "resource": "core-router",
      "expect": "DENY",
      "explain": "seq99-bad-permit-ssh を無効にし、見えない implicit deny any で学生の SSH を拒否します。"
    }
  ]
}
```

```text
! Extended Named ACL applied INBOUND on student SVI Vlan20 (close to source)
ip access-list extended STUDENTS-IN
 remark Block grades server BEFORE broad web permits
 10 deny   ip  192.168.20.0 0.0.0.255 host 10.1.1.10
 20 permit tcp 192.168.20.0 0.0.0.255 any eq 80
 30 permit tcp 192.168.20.0 0.0.0.255 any eq 443
 40 permit udp 192.168.20.0 0.0.0.255 host 10.1.1.53 eq 53
 45 permit tcp 192.168.20.0 0.0.0.255 host 10.1.1.53 eq 53
interface Vlan20
 ip access-group STUDENTS-IN in

! Standard ACL restricting router SSH management on VTY lines (uses access-class!)
access-list 10 remark IT Admin subnet only
access-list 10 permit 192.168.99.0 0.0.0.255
line vty 0 15
 access-class 10 in
 transport input ssh
```

```text
School-R1# show access-lists STUDENTS-IN
Extended IP access list STUDENTS-IN
    10 deny ip 192.168.20.0 0.0.0.255 host 10.1.1.10 (12 matches)
    20 permit tcp 192.168.20.0 0.0.0.255 any eq www (1830 matches)
    30 permit tcp 192.168.20.0 0.0.0.255 any eq 443 (25410 matches)
    40 permit udp 192.168.20.0 0.0.0.255 host 10.1.1.53 eq domain (9102 matches)
    45 permit tcp 192.168.20.0 0.0.0.255 host 10.1.1.53 eq domain (45 matches)
```
