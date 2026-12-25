---
id: ccna-l-3.4
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-3.4]
lang: ja
title: "最初のホップの冗長化: HSRP と VRRP の状態の読み方"
summary: "ルーターが故障したときに仮想ゲートウェイがホストの接続を維持する仕組み、HSRP と VRRP が転送するルーターを選ぶ方法、そして show の出力で active、standby、master、backup の状態を解釈する方法を説明します。"
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-24
  - url: https://www.rfc-editor.org/rfc/rfc2281
    title: "RFC 2281, Cisco Hot Standby Router Protocol (IETF, informational)"
    checked: 2026-11-24
    expect: ["Hot Standby Router Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc9568
    title: "RFC 9568, Virtual Router Redundancy Protocol Version 3 (IETF)"
    checked: 2026-11-24
    expect: ["Virtual Router Redundancy Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 病院の切替監査: Building A は HSRP 切替成功、Building B は二重 Active
病院の VLAN には、ルーティングができる 2 台のディストリビューションスイッチ、DS1 と DS2 があります。すべての PC は、デフォルトゲートウェイとして 10.10.10.1 を使っています。昨夜の変更作業時間に、DS1 がソフトウェアの更新のために再起動しましたが、DS2 が引き継いだため、臨床スタッフは何も気づきませんでした。今朝、別の建物では、別のベンダーのルーター 2 台で VRRP を動かしていますが、両方のルーターが転送していると主張していると報告がありました。ネットワーク管理者は、両方のサイトの状態の出力を読み、それぞれで何が起きたかを説明し、2 つ目の建物の何が間違っているかを言うよう求めています。
:::

## 押さえておくべきこと

### FHRP が解決する問題

ホストは、DHCP または手動で設定された、デフォルトゲートウェイのアドレスを 1 つだけ持ちます。そのルーターが故障すると、同じ VLAN に 2 台目のルーターがあっても、ホストはそのサブネットの外に出られません。**最初のホップの冗長化プロトコル (FHRP)** では、2 台以上のルーターが、**仮想 IP アドレス** と**仮想 MAC アドレス** を共有できます。1 台のルーターが、仮想アドレス宛てのトラフィックを転送します。それが故障すると、別のルーターが同じアドレスを引き継ぎます。ホストは同じゲートウェイの設定と、同じ ARP エントリを保つため、フェイルオーバーは彼らからは見えません。

### HSRP

**ホットスタンバイルーターリダンダンシープロトコル (HSRP)** は Cisco のプロトコルで、情報提供用の RFC に文書化されています。

| 項目 | HSRP の動作 |
|---|---|
| 役割 | **Active** が転送する。**Standby** が引き継ぐ。ほかは **Listen** |
| 選出 | 最も高いプライオリティ (既定 100)、次に最も大きいインターフェイスの IP アドレス |
| プリエンプト | 既定で **オフ**。回復した、より高いプライオリティのルーターは、preempt を設定しない限り Active の役割を取り戻さない |
| タイマー | 既定で hello 3 秒、hold 10 秒 |
| バージョン | IPv4 向けの HSRPv1。HSRPv2 はより大きいグループの範囲と IPv6 のサポートを加える |
| 仮想 MAC | v1: `0000.0c07.acXX`、v2: `0000.0c9f.fXXX` (XX または XXX はグループ番号の 16 進数) |

DS1 の典型的なインターフェイス設定は次のとおりです。



DS2 は同じグループと仮想 IP を持ち、独自の実アドレス 10.10.10.3 と、既定のプライオリティ 100 を持ちます。

### VRRP

**仮想ルーター冗長化プロトコル (VRRP)** は IETF の標準です。VRRP バージョン 3 は IPv4 と IPv6 をサポートします。

| 項目 | VRRP の動作 |
|---|---|
| 役割 | **Master** が転送する。**Backup** が引き継ぐ |
| 選出 | 最も高いプライオリティ (既定 100)。仮想 IP を実アドレスとして所有するルーターはプライオリティ 255 を使う |
| プリエンプト | 既定で **オン** |
| アドバタイズメント | Master が送る。既定では 1 秒ごと |
| 仮想 MAC | IPv4: `0000.5e00.01XX`。XX は仮想ルーター ID |

### HSRP と VRRP の比較

| | HSRP | VRRP |
|---|---|---|
| 標準 | Cisco | IETF のオープン標準 |
| 転送する役割 | Active | Master |
| 待機する役割 | Standby | Backup |
| 既定のプライオリティ | 100 | 100 |
| プリエンプトの既定 | オフ | オン |
| 仮想 IP が実 IP と同じでもよい | いいえ | はい (所有者の場合) |

### グループ間の負荷分散

1 つのグループには、転送するルーターが 1 台しかありません。両方のルーターを使うには、異なる VLAN に 2 つのグループを設定し、DS1 を VLAN 10 の Active に、DS2 を VLAN 20 の Active にします。各ルーターは、互いのバックアップになります。

### トラッキング

どちらのプロトコルも、アップリンクが故障したときに、ルーターのプライオリティを下げられるため、もう一方のルーターが転送役になります。トラッキングは、プリエンプトがオンの場合にだけ、意図したとおりに動きます。それによって、プライオリティが上がったルーターが引き継ぎます。

## 実際の仕組み

### 病院での HSRP の状態を読む



1 行で読みます。VLAN 10 のグループ 1、プライオリティ 110、preempt が設定されている、状態は Active です。Active の列の「local」は DS1 自身を意味します。10.10.10.3 の DS2 は Standby です。仮想 IP は 10.10.10.1 です。

昨夜起きたことを順に示します。



DS1 に `standby 1 preempt` がなければ、DS1 が戻った後も DS2 が Active のままだったでしょう。それでも動きますが、この設計では DS1 が VLAN 10 を転送することが想定されています。

### HSRP の詳細な出力



仮想 MAC は 001 で終わります。これはグループ番号の 16 進数で、HSRP バージョン 2 と一致します。

### 2 つ目の建物での VRRP の状態を読む



両方のルーターが、同じ仮想アドレスの Master ですが、R1 はグループ 10、R2 はグループ 11 を使っています。異なる VRRP グループにあるため、それぞれが自分だけだと考えています。修正は、両方を同じグループ番号にすることです。2 つの転送役の別の原因は、アドバタイズメントをブロックする ACL や VLAN の不一致です。VRRP の正確な設定の構文は、IOS と IOS XE のリリースで異なるため、変更するときはプラットフォームのガイドを確認してください。

:::predict Building B の VLAN 20 で 2 台とも HSRP Active と表示されます。何を疑い、何を確認しますか？
同じ virtual IP/standby group の hello が相互に届かない split-brain を疑います。VLAN 20 の L2 continuity、trunk allowed VLAN、group number、authentication、timer、interface ACL を両 router で比べます。host gateway は virtual IP のままです。
:::

:::warning FHRP status のよくある誤読
- HSRP は Cisco protocol で Active/Standby、VRRP は標準 protocol で Master/Backup を使います。
- preemption が無効なら、復旧 router が自動で forwarding role を奪わない場合があります。
- tracking decrement が priority 差より小さいと、uplink 障害 router が Active のままの場合があります。
- host の default gateway は物理 IP ではなく virtual IP に設定します。
:::

:::exam-lens CCNA 200-301 v2.0 objective 3.4 first-hop redundancy
- HSRP Active/Standby と VRRP Master/Backup の role を区別します。
- virtual IP/MAC、priority、preemption、tracking による forwarding router の選出を説明します。
- `show standby` / `show vrrp` から正常な failover と split-brain を判断します。
:::

## IOS XE の参照出力と console example

```text
! DS1 (Active, pri 110, preempt ON; DS2 has 10.10.10.3, default pri 100)
interface Vlan10
 ip address 10.10.10.2 255.255.255.0
 standby version 2
 standby 1 ip 10.10.10.1
 standby 1 priority 110
 standby 1 preempt

DS1# show standby brief
                     P indicates configured to preempt.
Interface   Grp  Pri P State   Active          Standby         Virtual IP
Vl10        1    110 P Active  local           10.10.10.3      10.10.10.1

DS1# show standby Vlan10
Vlan10 - Group 1 (version 2)
  State is Active
  Virtual IP address is 10.10.10.1
  Active virtual MAC address is 0000.0c9f.f001
  Hello time 3 sec, hold time 10 sec
  Preemption enabled
  Active router is local
  Standby router is 10.10.10.3, priority 100
```

```text
R1# show vrrp brief
Interface  Grp  Pri  Time  Own Pre State   Master addr  Group addr
Gi0/0/1    10   120  3531       Y  Master  10.20.0.2    10.20.0.1

R2# show vrrp brief
Interface  Grp  Pri  Time  Own Pre State   Master addr  Group addr
Gi0/0/1    11   100  3609       Y  Master  10.20.0.3    10.20.0.1
```
