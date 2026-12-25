---
id: ccna-l-4.3
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-4.3]
lang: ja
title: "IOS XE での NAT と PAT: スタティック、ダイナミック、オーバーロード"
summary: "インサイドとアウトサイト、ローカルアドレスとグローバルアドレス、IOS XE でのスタティック NAT、ダイナミック NAT、PAT の設定、変換テーブルの読み方、変換が失敗する一般的な原因を扱います。"
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.rfc-editor.org/rfc/rfc3022
    title: "RFC 3022, Traditional IP Network Address Translator (IETF)"
    checked: 2026-11-25
    expect: ["Network Address Port Translation"]
  - url: https://www.rfc-editor.org/rfc/rfc1918
    title: "RFC 1918, Address Allocation for Private Internets (IETF)"
    checked: 2026-11-25
    expect: ["10.0.0.0"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 拠点ルーター交換後の障害: 同時に 1 台しか閲覧できず、顧客向け HTTPS も停止
ある小規模な企業には、192.168.1.0/24 上の 80 台の PC があります。顧客が インターネットから到達する必要がある Web サーバーは 192.168.1.10 です。ISP 回線のルーター インターフェイスには公開アドレスが 1 つ (203.0.113.5) あり、予備の公開アドレスが 1 つ (203.0.113.6) あります。先週末にルーターを交換してから、PC はときどきしかインターネットを閲覧できず、外部から Web サーバーに到達できません。チケットでは、新しい IOS XE ルーターで NAT を正しく設定し、確認結果の出力を残すことが求められています。
:::

## NAT の address 用語と変換方式

### NAT が必要な理由

RFC 1918 で定義されたプライベート IPv4 範囲 (10.0.0.0/8、172.16.0.0/12、192.168.0.0/16) は、インターネット上でルーティングされません。NAT は、送信パケットの送信元アドレスを公開アドレスに書き換え、応答時にその変換を元に戻します。**PAT** (NAT オーバーロードまたは NAPT とも呼ばれます) はポートも書き換えるため、多数のインサイド ホストが 1 つの公開アドレスを共有できます。

### 4 種類のアドレス用語

| 用語 | 意味 | 例 |
|---|---|---|
| **インサイド ローカル** | インサイド ホストの実際のアドレス | 192.168.1.25 |
| **インサイド グローバル** | インサイド ホストを表す公開アドレス | 203.0.113.5 |
| **アウトサイト ローカル** | インサイド ホストから見た、アウトサイト ホストの見え方 | 93.184.216.34 |
| **アウトサイト グローバル** | アウトサイト ホストの実際のアドレス | 93.184.216.34 |

「ローカル」はインサイド側からの見方、「グローバル」はアウトサイト側からの見方を表します。一般的な設計では、アウトサイト ローカル アドレスとアウトサイト グローバル アドレスは同じです。

### NAT の種類

| 種類 | マッピング | 用途 |
|---|---|---|
| **スタティック NAT** | 1 つのインサイド ローカル アドレスを 1 つのインサイド グローバル アドレスに永続的に対応付け、双方向で使用 | 外部から到達できるサーバー |
| **スタティック PAT** (ポート転送) | 1 つの公開アドレスとポートを、1 つの内部アドレスとポートに対応付け | 予備の公開 IP を使わずに 1 つのサービスを公開 |
| **ダイナミック NAT** | インサイド ホストがプールから空きアドレスを取得し、使用中は 1 対 1 で対応付け | 現在では少ない。プールが枯渇しやすい |
| **PAT (オーバーロード)** | 多数のインサイド ホストを 1 つの公開アドレスに対応付け、ポートで管理 | サイト全体のインターネット接続 |

### インサイドとアウトサイトの指定

NAT 設定はすべて、どのインターフェイスがインサイドとアウトサイトに面しているかをルーターに伝えることから始まります。変換は、パケットがこの 2 つの間を移動するときに行われます。



### スタティック NAT



インターフェイス アドレスを共有するスタティック PAT (1 つのポート):



### ダイナミック NAT



ACL は、変換の対象にできるインサイド アドレスを選択します。プールのすべてのアドレスが使用中の場合、新しいホストはエントリがタイムアウトするまで外部に出られません。

### PAT



PAT はプールを使うこともできます: `ip nat inside source list 1 pool PUB overload`。各セッションはインサイド アドレスとポートで追跡され、公開アドレス上の一意のポートに対応付けられます。

### 変換のタイムアウト

ダイナミック エントリと PAT エントリは永続しません。ルーターは、一定期間トラフィックがないとエントリを削除します。デフォルトのタイムアウトは TCP、UDP、DNS のセッションごとに異なります。スタティック エントリはタイムアウトしません。ユーザーが離席するとダイナミック NAT プールが再び空く理由や、`show ip nat translations` の表示が 1 分ごとに変わる理由は、このタイムアウトで説明できます。長時間続くアプリケーション セッションが静かな時間の後に切れる場合は、変換のタイムアウトを確認すべき要素の 1 つです。

### NAT と処理の順序

IOS ルーターでは、インサイド インターフェイスの受信 ACL は変換の前に評価されるため、プライベートなインサイド ローカル アドレスに一致する必要があります。アウトサイト インターフェイスの ACL は、公開のインサイド グローバル アドレスを見ます。変換の誤った側に ACL を書くことは、正しい NAT 設定がそれでも動かないように見える一般的な原因です。

## NAT/PAT の設定と変換表の確認

### 何が問題だったのか



問題は 3 つありました。

1. ルーター交換後、`ip nat inside` と `ip nat outside` のコマンドが誤ったインターフェイスに設定されていました。LAN がアウトサイトになり、ISP がインサイドになっていました。
2. PC は、`overload` なしのダイナミック NAT と 1 つのアドレスだけのプールを使っていたため、一度に変換できるのは 1 台の PC だけでした。これが「ときどき」の原因です。
3. Web サーバー用のスタティック NAT がありませんでした。

### 修正後の設定



ISP は 203.0.113.6 をルーターに向けてルーティングする必要があります。両方のアドレスは顧客に割り当てられたブロック内にあるため、ISP はこれを行います。

### 変換テーブルの読み方



- 1 行目は、サーバー用の永続的なスタティック エントリです。
- 2 行目は、Web サーバーへの顧客のセッションです。
- 最後の 2 行は PAT です。2 台の PC が異なるポートを使って 203.0.113.5 を共有しています。

`show ip nat statistics` では、ヒット数、ミス数、インサイドとアウトサイトのインターフェイスが表示されます。インターフェイスの役割を素早く確認するのに役立ちます。`clear ip nat translation *` は、変更後にダイナミック エントリを消去します。

:::predict 同じ `Inside Local` host の HTTPS session が PAT table に 2 行作るのはなぜですか？
PAT は source address に加えて source port も変換します。複数 host/session は public IP を共有しながら異なる port で区別されます。inside inbound ACL は変換前 private address、outside outbound ACL は変換後 public address を評価します。
:::

:::warning NAT/PAT の切り分け
- `ip nat inside` と `ip nat outside` の役割を取り違えると変換表が作られません。
- NAT ACL は変換対象を選びます。`permit` は通常 packet filter の意味で全 traffic を許可するという意味ではありません。
- route が inside/outside interface を通るか確認し、`show ip nat translations` と `show ip nat statistics` を照合します。
- VPN site-to-site traffic は必要に応じて NAT exemption を設定します。
:::

:::exam-lens CCNA 200-301 v2.0 objective 4.3 NAT/PAT
- Inside/Outside Local/Global の 4 用語を packet の視点で定義します。
- static NAT、dynamic NAT、PAT/overload の mapping と pool behavior を比べます。
- ACL 評価順、interface role、routing prerequisite、translation table を確認します。
:::

## NAT/PAT の IOS XE reference output

```oca-walkthrough
{
  "id": "ccna-l-4-3-nat-pat-flow",
  "mode": "flow",
  "title": "PAT による NAT 変換と inbound ACL の評価順",
  "caption": "2 台の private host が一つの public IP を異なる source TCP port で共有し、inside/outside ACL が見る address の違いを確認します。",
  "trademark": "Original OpenCert Academy instructional diagram based on RFC 3022 NAPT and Cisco IOS XE NAT architecture. Cisco and CCNA are registered trademarks of Cisco Systems, Inc.",
  "nodes": [
    {
      "id": "pc",
      "label": "LAN 内 host",
      "sub": "192.168.1.25 と .31 (Inside Local)"
    },
    {
      "id": "in",
      "label": "Gi0/0/1 (ip nat inside)",
      "sub": "inbound ACL は private IP を照合"
    },
    {
      "id": "nat",
      "label": "IOS XE PAT table",
      "sub": "192.168.1.25:51000 ↔ 203.0.113.5:1025"
    },
    {
      "id": "out",
      "label": "Gi0/0/0 (ip nat outside)",
      "sub": "outbound ACL は public IP を照合"
    },
    {
      "id": "web",
      "label": "Internet server",
      "sub": "93.184.216.34:443 (Outside Global)"
    }
  ],
  "edges": [
    {
      "from": "pc",
      "to": "in"
    },
    {
      "from": "in",
      "to": "nat"
    },
    {
      "from": "nat",
      "to": "out"
    },
    {
      "from": "out",
      "to": "web"
    }
  ],
  "steps": [
    {
      "active": [
        "pc",
        "in"
      ],
      "label": "Step 1: private packet が Gi0/0/1 (ip nat inside) に入る",
      "note": "PC1 は src 192.168.1.25:51000 -> dst 93.184.216.34:443 を送信します。inside から outside へ進む通信では、Gi0/0/1 の inbound ACL が NAT より先に評価され、private IP 192.168.1.25 に一致する必要があります。"
    },
    {
      "active": [
        "nat"
      ],
      "label": "Step 2: PAT が source IP と一意な source port を変換",
      "note": "ACL 1 は 192.168.1.0/24 を許可します。overload により PC1 は 203.0.113.5:1025、PC2 (192.168.1.31:49822) は 203.0.113.5:1026 となり、一つの public IP で多数の session を扱えます。"
    },
    {
      "active": [
        "out",
        "web"
      ],
      "label": "Step 3: 変換後 packet が Gi0/0/0 (ip nat outside) から出る",
      "note": "Internet server が見る source は 203.0.113.5:1025 (Inside Global) で、reply も同じ address/port に返します。"
    },
    {
      "active": [
        "nat",
        "pc"
      ],
      "label": "Step 4: PAT table が戻り通信を PC1 に戻す",
      "note": "outside から inside への reply では NAT が 203.0.113.5:1025 を 192.168.1.25:51000 に戻して LAN へ転送します。dynamic entry は idle timeout 後に消え、static entry は残ります。"
    }
  ]
}
```

```text
interface GigabitEthernet0/0/1
 description LAN
 ip nat inside
interface GigabitEthernet0/0/0
 description ISP
 ip nat outside
!
access-list 1 permit 192.168.1.0 0.0.0.255
ip nat inside source list 1 interface GigabitEthernet0/0/0 overload
ip nat inside source static 192.168.1.10 203.0.113.6
```

```text
Router# show ip nat translations
Pro  Inside global       Inside local         Outside local       Outside global
---  203.0.113.6         192.168.1.10         ---                 ---
tcp  203.0.113.6:443     192.168.1.10:443     198.51.100.7:52114  198.51.100.7:52114
tcp  203.0.113.5:1025    192.168.1.25:51000   93.184.216.34:443   93.184.216.34:443
tcp  203.0.113.5:1026    192.168.1.31:49822   93.184.216.34:443   93.184.216.34:443
```
