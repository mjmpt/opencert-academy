---
id: ccna-l-2.5c
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.5]
lang: ja
title: "スパニングツリーの保護: PortFast、BPDU ガード、ルートガード、ループガード"
summary: "各保護機能が何を止めるか、どこで有効にするか、そして不整合の状態と err-disabled の状態を見分けて回復する方法を説明します。"
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.1Q/10323/
    title: "IEEE 802.1Q, Bridges and Bridged Networks"
    checked: 2026-11-23
    expect: ["Bridges and Bridged Networks"]
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-12/configuration_guide/lyr2/b_1712_lyr2_9300_cg/configuring_optional_spanning_tree_features.html
    title: "Layer 2 Configuration Guide, Cisco IOS XE Dublin 17.12.x (Catalyst 9300 Switches), Configuring Optional Spanning-Tree Features"
    checked: 2026-12-25
    expect: ["BPDU guard", "Root Guard", "Loop Guard"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 四半期の停止レビュー: 3 種の STP incident、3 種の guard feature
unauthorized desktop switch による wall jack loop、priority 0 の lab switch による Root Bridge の乗っ取り、片方向 fiber で BPDU が止まり alternate port が forwarding へ移る障害が起きました。各 failure mode に合う guard を適切な port に配置します。
:::

## 押さえておくべきこと

### PortFast

**PortFast** は、アクセスポートをすぐに転送状態にします。その背後にホストがあるため、ハンドシェイクもタイマーも使いません。また、ポートが up または down したときのトポロジ変更通知も止めます。ホスト、サーバ、プリンタ、電話に接続するポートでのみ使ってください。



PortFast だけでは、リスクがあります。誰かがスイッチを接続すると、遅延の保護なしでポートがループを作るかもしれません。

### BPDU ガード

**BPDU ガード**は、PortFast のポートを保護します。ホストは BPDU を送りません。BPDU が届いたということは、スイッチが接続されたということなので、ポートは直ちに **err-disabled** になります。



ポートは、手動でリセットするか、`errdisable recovery` がタイマーの後に回復させるまで、無効のままです。

### ルートガード

**ルートガード**は、ポートがルートポートになることを止めます。ルートへの経路に決してなってはならないスイッチに面したポートで使います。たとえば、アクセススイッチに向いたディストリビューションのダウンリンクや、パートナーへのリンクです。上位の BPDU (そのスイッチをルートにしてしまう BPDU) が届くと、ポートは **root-inconsistent** 状態に入り、ブロックされます。上位の BPDU が止まると、自動的に回復します。



### ループガード

**ループガード**は、単方向のリンクのように、BPDU を受信できないことが原因のループから保護します。指定ポートではないポート (ルートポートと代替ポート) に適用します。BPDU の到着が止まると、通常はそのポートが指定ポートになって転送を始め、ループを作ってしまいます。ループガードがあると、代わりに **loop-inconsistent** 状態になり、ブロックされたままになります。BPDU が戻ると、自動的に回復します。



### 各機能を置く場所

| ポートの種類 | 機能 |
|---|---|
| ホストまたはアクセスポート | PortFast と BPDU ガード |
| アクセススイッチに向いたディストリビューションのダウンリンク | ディストリビューション側のルートガード |
| アクセスからのアップリンク (ルートポートまたは代替ポート) | ループガード (または UDLD) |
| 別の組織または管理されていないスイッチへのリンク | ルートガード。決して BPDU を送るべきでなければ BPDU ガード |
| コアからディストリビューションへのリンク | 通常はルートガードなし。コアがルートだから |

ルートガードとループガードを、同じポートで組み合わせないでください。ルートガードは指定ポートのためのもので、ループガードは指定ポートではないポートのためのものです。UDLD は、別の Cisco のプロトコルで、ファイバの単方向のリンクも検出します。`udld aggressive` がよく一緒に使われます。

### BPDU フィルタ

**BPDU フィルタ**は、ポートが BPDU を送受信することを止めます。ループを隠し、BPDU ガードを無効にするため、正しい選択になることはまれです。存在することを知っておき、インターフェイスに適用すると危険であることを理解してください。

### err-disabled のポートを回復する

BPDU ガードやほかの保護機能がポートをシャットダウンすると、ポートは err-disabled と表示されます。`show interfaces status err-disabled` は、そのようなポートと理由を一覧します。手動で戻すには、まず原因を取り除きます。たとえば、不正なスイッチを抜きます。その後、インターフェイスで `shutdown` と `no shutdown` を入力します。自動で回復させるには、その原因の回復を有効にします。たとえば `errdisable recovery cause bpduguard` で、タイマーを `errdisable recovery interval 300` で設定します。自動回復は便利ですが、原因が残っていると、ポートは up と err-disabled の間を行き来するため、有効にしたあとにはログを確認してください。

## 実際の仕組み

標準的なアクセスのテンプレートです。



ディストリビューションスイッチで、各アクセススイッチに向けて設定します。



状態を確認します。



ラボのスイッチの件のログメッセージです。



ラボのスイッチは、今や上位の BPDU を送っています。ラボのスイッチでプライオリティを直してください。ルートを主張しなくなると、ポートは回復し、`%SPANTREE-2-ROOTGUARD_UNBLOCK` が表示されます。

デスクのループの件です。



機器を取り除き、その後 `shutdown` と `no shutdown` を実行するか、回復タイマーにリセットさせてください。単方向のファイバの件です。



故障したファイバまたは光モジュールを交換してください。BPDU が再び届くと、ポートは通常に戻ります。

有効な機能を表示します。





Root Guard は Designated downlink に配置し、実際の Root Bridge へ向かう access uplink には置きません。Loop Guard は non-designated Root/Alternate uplink の BPDU 欠落を扱います。両 guard は同じ port に重ねません。interface `spanning-tree bpdufilter enable` は BPDU 送受信を止め、BPDU Guard を無効にするため避けます。fiber では `udld aggressive` と Loop Guard を組み合わせます。

`spanning-tree portfast default` は non-trunk access port のみ対象です。hypervisor/AP trunk には `spanning-tree portfast trunk` を明示します。BPDU Guard の `err-disabled` は手動 bounce または `errdisable recovery` が必要です。Root/Loop Guard の inconsistent state は原因がなくなると自動復帰します。

:::predict `SW-F2` の Root Port `Gi1/0/49` は正規 Root Bridge `DS1` に接続されています。ここへ Root Guard を設定すると何が起きますか？
正規 root から superior BPDU を受けて `Root Inconsistent` で block されます。Root Guard は DS1 の SW-F2 向け downlink に置き、SW-F2 uplink には Loop Guard を使います。
:::

:::warning STP protection の注意
- PortFast は host edge port、Root Guard は designated downlink、Loop Guard は non-designated uplink に配置します。
- BPDU Guard の `err-disabled` は自動復帰せず、Root/Loop Guard は条件解消で復帰します。
- `show spanning-tree inconsistentports` と `show interfaces status err-disabled` で状態を分けて確認します。
:::

:::exam-lens CCNA 200-301 v2.0 objective 2.5 STP protection
- PortFast、BPDU Guard、Root Guard、Loop Guard、UDLD を脅威と正しい port role に対応させます。
- global default と per-interface guard を設定し、`err-disabled`、`root-inconsistent`、`loop-inconsistent` を区別します。
- syslog mnemonic と show output から発動原因、recovery 方法を判断します。
:::

## IOS XE configuration and verification output

```text
! Access Switch SW-F3: PortFast + BPDU Guard on edge ports, Loop Guard on uplinks
SW-F3(config)# spanning-tree mode rapid-pvst
SW-F3(config)# spanning-tree portfast default
SW-F3(config)# spanning-tree portfast bpduguard default
SW-F3(config)# errdisable recovery cause bpduguard
SW-F3(config)# errdisable recovery interval 300
SW-F3(config)# interface range GigabitEthernet1/0/49 - 50
SW-F3(config-if-range)# spanning-tree guard loop

! Distribution Switch DS1: Root Guard on downlinks toward access/lab switches
DS1(config)# interface TenGigabitEthernet1/1/1
DS1(config-if)# spanning-tree guard root
```

```text
DS1# show spanning-tree inconsistentports
Name                 Interface                 Inconsistency
-------------------- ------------------------- ------------------
VLAN0010             TenGigabitEthernet1/1/1   Root Inconsistent
Number of inconsistent ports (segments) in the system : 1
```
