---
id: ccna-l-3.3
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-3.3]
lang: ja
title: "シングルエリアの OSPFv2 と OSPFv3: 隣接関係、ネットワークの種類、DR/BDR、ルーター ID"
summary: "IPv4 と IPv6 で 1 つのエリアに OSPF を設定する方法、隣接機器が形成されるために一致させる必要があるもの、ポイントツーポイントとブロードキャストのネットワークの違い、ルーター ID と DR の選ばれ方、そしてそのすべての確認方法を説明します。"
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-24
  - url: https://www.rfc-editor.org/rfc/rfc2328
    title: "RFC 2328, OSPF Version 2 (IETF)"
    checked: 2026-11-24
    expect: ["OSPF Version 2", "Designated Router"]
  - url: https://www.rfc-editor.org/rfc/rfc5340
    title: "RFC 5340, OSPF for IPv6 (IETF)"
    checked: 2026-11-24
    expect: ["OSPF for IPv6"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief backbone 導入 ticket: Branch4 の neighbor 欠落と DR 選出の不安定
3 台の支店ルーターが、本社のルーターと共有の Ethernet セグメントに接続しています。また、2 つの支店は互いに直接の Ethernet リンクも持っています。ネットワークは、IPv4 と IPv6 の両方について、エリア 0 で OSPF を動かす必要があります。最初の設定変更の後、ある支店が本社の隣接機器になりません。チームリーダーは、共有セグメントで毎回、本社が指定ルーター (DR) になることを望んでいます。変更チケットでは、隣接関係の障害を見つけ、DR の動作を設定し、支店間のリンクを効率的にし、確認の出力をチケットに残すことが求められています。
:::

## 押さえておくべきこと

### OSPF を使う理由

OSPF はリンクステートのルーティングプロトコルです。各ルーターは、リンクステートアドバタイズメントからエリアのトポロジを学習し、同じマップを作り、最短経路優先 (SPF) アルゴリズムを実行して、すべてのネットワークへの最小コストの経路を見つけます。シングルエリアの設計では、すべてのルーターがバックボーンであるエリア 0 にあります。OSPFv2 は IPv4 を運び、OSPFv3 は IPv6 を運びます。このレッスンのトピックについては、同じように動作します。

### OSPFv2 の有効化

インターフェイスの方式は明確で正確です。



古い方式は、プロセスの下で、ワイルドカードマスクを使った `network` 文を使います。`network 10.0.0.0 0.0.0.255 area 0` は、アドレスがその範囲にあるすべてのインターフェイスで OSPF を有効にします。プロセス ID (ここでは 1) はルーターごとにローカルで、隣接機器の間で一致させる必要はありません。

### IPv6 のための OSPFv3 の有効化



OSPFv3 はインターフェイスのリンクローカルアドレスの上で動作します。それでも、IPv4 アドレスのように書かれる 32 ビットのルーター ID を使います。IPv4 アドレスを持たないルーターでは、ルーター ID を手動で設定しなければなりません。さもないと、プロセスが起動しません。

### ルーター ID

各ルーターには、一意の 32 ビットのルーター ID が必要です。IOS は次の順序で選びます。

1. `router-id` コマンド。
2. 稼働中のループバックインターフェイス上の、最も大きい IPv4 アドレス。
3. 稼働中の物理インターフェイス上の、最も大きい IPv4 アドレス。

ID はプロセスの起動時に選ばれます。新しい `router-id` は、`clear ip ospf process` またはリロードの後に有効になります。ルーター ID が重複すると、隣接関係とデータベースの問題が起きます。

### Hello と一致させる必要があるもの

OSPF のルーターは、hello パケットによって隣接機器を見つけます。hello は、ブロードキャストとポイントツーポイントのネットワークでは既定で 10 秒ごとに送られ、dead 間隔は 40 秒です。2 台のルーターがリンク上で隣接機器になるのは、次の項目が一致する場合だけです。

| 一致させる必要があるもの | 理由 |
|---|---|
| エリア ID | 両端は同じエリアにある必要がある |
| サブネットとマスク | 両方のインターフェイスは同じ IP サブネットにある必要がある |
| Hello と dead のタイマー | タイマーが一致しないと、隣接関係が止まる |
| 認証の設定 | 使われている場合、種類と鍵が一致する必要がある |
| スタブエリアのフラグ | エリアの種類が一致する必要がある |
| MTU | 不一致があると、隣接関係は始まるが、ExStart または Exchange で止まる |

ルーター ID は **異なっている** 必要があります。**パッシブインターフェイス** は hello を送らないため、そこでは隣接機器が形成されませんが、そのネットワークは引き続きアドバタイズされます。

### 隣接機器の状態

Down、Init、2-Way、ExStart、Exchange、Loading、**Full**。Full は、データベースが同期したことを意味します。ブロードキャストのセグメント上の 2 台の DROther の間の 2-Way は正常です。ExStart または Exchange で止まっている隣接機器は、多くの場合 MTU の不一致を指し示します。

### ネットワークの種類

| 種類 | 既定の適用先 | DR/BDR | 一般的な用途 |
|---|---|---|---|
| **ブロードキャスト** | Ethernet | 選出される | 複数のルーターがある共有セグメント |
| **ポイントツーポイント** | シリアルリンク、またはコマンドで設定 | なし | ちょうど 2 台のルーターがあるリンク |

2 台のルーターしかない Ethernet リンクでは、`ip ospf network point-to-point` によって DR の選出がなくなり、隣接関係が速くなります。

### DR と BDR の選出

ブロードキャストのセグメントでは、ルーターが **指定ルーター (DR)** と **バックアップ指定ルーター (BDR)** を選びます。ほかのルーターは DROther です。DR と BDR とは Full で、互いには 2-Way になります。選出は次を使います。

1. 最も大きいインターフェイスの **OSPF プライオリティ** (既定は 1。プライオリティ 0 は、決して DR にも BDR にもならないことを意味する)。
2. 同点の決着には、最も大きいルーター ID。

選出は **プリエンプトしません**。後から参加した、より高いプライオリティのルーターは、DR が故障するか、そのセグメントで OSPF が再起動されるまで、役割を奪いません。

### コスト

インターフェイスごとの OSPF コストは、基準帯域をインターフェイスの帯域で割った値で、既定では 100 Mbps です。`ip ospf cost` で直接設定するか、すべてのルーターで `auto-cost reference-bandwidth` によって基準を上げ、速いリンクのコストを低くすることができます。

## 実際の仕組み

本社で隣接機器を確認します。



支店 4 (10.0.0.4) がありません。支店 4 で確認します。



このセグメントは、ほかの場所ではすべて 10.0.0.0/24 ですが、支店 4 は /25 のマスクを持っています。サブネットが一致しないため、hello は無視されます。

### 変更



支店 3 と支店 4 も、共有セグメントでプライオリティ 0 にします。選出はプリエンプトしないため、チームは変更作業時間内に、セグメントのルーターで OSPF プロセスをクリアし、本社が DR になるようにします。

### チケットのための確認



`show ip ospf interface brief` は、本社のセグメントのインターフェイスでは状態の列に DR、支店間のリンクでは P2P を表示します。`show ipv6 ospf neighbor` は、OSPFv3 について同じ隣接機器を、ルーター ID で識別して表示します。

:::predict Branch4 の OSPFv2 neighbor が FULL にならない場合、最初に何を比較しますか？
Area 0 broadcast segment の subnet mask を両端で比較します。/24 と /25 の mismatch は adjacency を妨げます。次に Hello/Dead timer、area、authentication、network type、MTU、router ID の重複を確認します。
:::

:::warning OSPF adjacency と DR election の注意
- neighbor が表示されることと FULL adjacency は同じではありません。state を確認します。
- DR/BDR は broadcast network で選び、P2P network では election しません。
- priority が高い router が優先され、同点なら router ID が高い方が選ばれます。priority 0 は DR/BDR になりません。
- DR election は non-preemptive です。後から高 priority router が来ても既存 DR が直ちに交代するとは限りません。
:::

:::exam-lens CCNA 200-301 v2.0 objective 3.3 OSPF
- OSPFv2/v3 の single-area setup と neighbor の一致条件を確認します。
- Hello/Dead、area、subnet、authentication、network type、MTU、router ID を比較します。
- broadcast の DR/BDR と P2P の違いを説明し、neighbor/interface output を読みます。
:::

## IOS XE の参照出力と console example

```text
! OSPFv2 (interface method - crisp and exact; process ID 1 is locally significant)
router ospf 1
 router-id 1.1.1.1
 passive-interface GigabitEthernet0/0/2
interface GigabitEthernet0/0/0
 ip ospf 1 area 0

! OSPFv3 (IPv6 - runs over FE80:: link-local; STILL requires a 32-bit IPv4-style router-id)
ipv6 unicast-routing
ipv6 router ospf 1
 router-id 1.1.1.1
interface GigabitEthernet0/0/0
 ipv6 ospf 1 area 0
```

```oca-lab
{
  "id": "ccna-l-3-3-ospf-cli",
  "type": "terminal",
  "title": "HQ で OSPF neighbor、DR/BDR、interface parameter を確認",
  "prompt": "HQ#",
  "welcome": "Cisco IOS XE 17.9 Router HQ (lab console)\nArea 0 broadcast segment は Gi0/0/0 (10.0.0.1/24)、Gi0/0/1 は P2P link です。\nIOS XE command を試してください: show ip ospf neighbor, show ip ospf interface brief, show ip ospf interface Gi0/0/0, show ipv6 ospf neighbor",
  "trademark": "Simulated Cisco IOS XE CLI exercise. Cisco, IOS XE, and CCNA are registered trademarks of Cisco Systems, Inc. OpenCert Academy is not affiliated with or endorsed by Cisco Systems, Inc.",
  "commands": {
    "show ip ospf neighbor": "Neighbor ID     Pri   State           Dead Time   Address         Interface\n2.2.2.2           0   FULL/DROTHER    00:00:35    10.0.0.2        GigabitEthernet0/0/0\n3.3.3.3           0   FULL/DROTHER    00:00:31    10.0.0.3        GigabitEthernet0/0/0\n4.4.4.4           0   FULL/DROTHER    00:00:38    10.0.0.4        GigabitEthernet0/0/0",
    "show ip ospf interface brief": "Interface    PID   Area            IP Address/Mask    Cost  State Nbrs F/C\nLo0          1     0               1.1.1.1/32         1     LOOP  0/0\nGi0/0/0      1     0               10.0.0.1/24        1     DR    3/3\nGi0/0/1      1     0               10.1.12.1/30       1     P2P   1/1",
    "show ip ospf int brief": "Interface    PID   Area            IP Address/Mask    Cost  State Nbrs F/C\nLo0          1     0               1.1.1.1/32         1     LOOP  0/0\nGi0/0/0      1     0               10.0.0.1/24        1     DR    3/3\nGi0/0/1      1     0               10.1.12.1/30       1     P2P   1/1",
    "show ip ospf interface Gi0/0/0": "GigabitEthernet0/0/0 is up, line protocol is up\n  Internet Address 10.0.0.1/24, Area 0, Attached via Interface Enable\n  Process ID 1, Router ID 1.1.1.1, Network Type BROADCAST, Cost: 1\n  Transmit Delay is 1 sec, State DR, Priority 255\n  Timer intervals configured, Hello 10, Dead 40, Wait 40, Retransmit 5",
    "show ip ospf interface GigabitEthernet0/0/0": "GigabitEthernet0/0/0 is up, line protocol is up\n  Internet Address 10.0.0.1/24, Area 0, Attached via Interface Enable\n  Process ID 1, Router ID 1.1.1.1, Network Type BROADCAST, Cost: 1\n  Transmit Delay is 1 sec, State DR, Priority 255\n  Timer intervals configured, Hello 10, Dead 40, Wait 40, Retransmit 5",
    "show ipv6 ospf neighbor": "OSPFv3 Router with ID (1.1.1.1) (Process ID 1)\nNeighbor ID     Pri   State           Dead Time   Interface ID    Interface\n2.2.2.2           0   FULL/DROTHER    00:00:34    4               GigabitEthernet0/0/0\n3.3.3.3           0   FULL/DROTHER    00:00:37    4               GigabitEthernet0/0/0",
    "show ip ospf int Gi0/0/0": "GigabitEthernet0/0/0 is up, line protocol is up\n  Internet Address 10.0.0.1/24, Area 0, Attached via Interface Enable\n  Process ID 1, Router ID 1.1.1.1, Network Type BROADCAST, Cost: 1\n  Transmit Delay is 1 sec, State DR, Priority 255\n  Timer intervals configured, Hello 10, Dead 40, Wait 40, Retransmit 5",
    "show ip ospf int GigabitEthernet0/0/0": "GigabitEthernet0/0/0 is up, line protocol is up\n  Internet Address 10.0.0.1/24, Area 0, Attached via Interface Enable\n  Process ID 1, Router ID 1.1.1.1, Network Type BROADCAST, Cost: 1\n  Transmit Delay is 1 sec, State DR, Priority 255\n  Timer intervals configured, Hello 10, Dead 40, Wait 40, Retransmit 5"
  },
  "tasks": [
    {
      "prompt": "show ip ospf neighbor で OSPFv2 adjacency と state を確認します",
      "accept": [
        "^show\\s+ip\\s+ospf\\s+neighbor$"
      ],
      "hint": "show ip ospf neighbor を実行",
      "success": "mask mismatch を修正後、3 branch (2.2.2.2、3.3.3.3、4.4.4.4) はすべて FULL/DROTHER、Pri 0 です。"
    },
    {
      "prompt": "show ip ospf interface brief で HQ interface state を確認します",
      "accept": [
        "^show\\s+ip\\s+ospf\\s+int(erface)?\\s+brief$"
      ],
      "hint": "show ip ospf interface brief を実行",
      "success": "Gi0/0/0 は State DR (neighbor 3/3 Full)、Gi0/0/1 は Network Type P2P で DR overhead がありません。"
    },
    {
      "prompt": "show ip ospf interface Gi0/0/0 で Hello/Dead timer、Area、priority を確認します",
      "accept": [
        "^show\\s+ip\\s+ospf\\s+int(erface)?\\s+(GigabitEthernet|Gi)0/0/0$"
      ],
      "hint": "show ip ospf interface Gi0/0/0 を実行",
      "success": "Hello 10、Dead 40、Area 0、subnet /24、Priority 255、State DR を確認します。"
    }
  ]
}
```
