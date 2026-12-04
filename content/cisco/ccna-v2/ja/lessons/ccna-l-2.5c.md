---
id: ccna-l-2.5c
exam: ccna-v2
lang: ja
title: "スパニングツリーの保護: PortFast、BPDU ガード、ルートガード、ループガード"
summary: "各保護機能が何を止めるか、どこで有効にするか、そして不整合の状態と err-disabled の状態を見分けて回復する方法を説明します。"
---

## シナリオ

ある四半期に起きた 3 件の停止には、共通の根本原因がありました。管理されていないデスク用のスイッチがループを作ったこと、ラボのスイッチがより良いプライオリティを通知してルートを奪ったこと、そして 1 本のファイバリンクが一方向にしかトラフィックを運んでいなかったことです。各停止には、異なるスパニングツリーの保護機能が必要です。正しいポートに設定し、それらが作動したときに回復する方法を知らなければなりません。

## 押さえておくべきこと

### PortFast

**PortFast** は、アクセスポートをすぐに転送状態にします。その背後にホストがあるため、ハンドシェイクもタイマーも使いません。また、ポートが up または down したときのトポロジ変更通知も止めます。ホスト、サーバ、プリンタ、電話に接続するポートでのみ使ってください。

```
spanning-tree portfast                 on one interface
spanning-tree portfast default         global, for all access ports
spanning-tree portfast trunk           on a trunk toward a host (hypervisor, appliance)
```

PortFast だけでは、リスクがあります。誰かがスイッチを接続すると、遅延の保護なしでポートがループを作るかもしれません。

### BPDU ガード

**BPDU ガード**は、PortFast のポートを保護します。ホストは BPDU を送りません。BPDU が届いたということは、スイッチが接続されたということなので、ポートは直ちに **err-disabled** になります。

```
spanning-tree bpduguard enable         on one interface
spanning-tree portfast bpduguard default   global, for PortFast ports
```

ポートは、手動でリセットするか、`errdisable recovery` がタイマーの後に回復させるまで、無効のままです。

### ルートガード

**ルートガード**は、ポートがルートポートになることを止めます。ルートへの経路に決してなってはならないスイッチに面したポートで使います。たとえば、アクセススイッチに向いたディストリビューションのダウンリンクや、パートナーへのリンクです。上位の BPDU (そのスイッチをルートにしてしまう BPDU) が届くと、ポートは **root-inconsistent** 状態に入り、ブロックされます。上位の BPDU が止まると、自動的に回復します。

```
spanning-tree guard root               on an interface
```

### ループガード

**ループガード**は、単方向のリンクのように、BPDU を受信できないことが原因のループから保護します。指定ポートではないポート (ルートポートと代替ポート) に適用します。BPDU の到着が止まると、通常はそのポートが指定ポートになって転送を始め、ループを作ってしまいます。ループガードがあると、代わりに **loop-inconsistent** 状態になり、ブロックされたままになります。BPDU が戻ると、自動的に回復します。

```
spanning-tree guard loop               on an interface
spanning-tree loopguard default        global, for point-to-point links
```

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

```
SW-F3(config)# spanning-tree mode rapid-pvst
SW-F3(config)# spanning-tree portfast default
SW-F3(config)# spanning-tree portfast bpduguard default
SW-F3(config)# errdisable recovery cause bpduguard
SW-F3(config)# errdisable recovery interval 300
SW-F3(config)# interface range GigabitEthernet1/0/49, GigabitEthernet1/0/50
SW-F3(config-if-range)# spanning-tree guard loop
```

ディストリビューションスイッチで、各アクセススイッチに向けて設定します。

```
DS1(config)# interface TenGigabitEthernet1/1/1
DS1(config-if)# spanning-tree guard root
```

状態を確認します。

```
DS1# show spanning-tree inconsistentports
Name                 Interface              Inconsistency
-------------------- ---------------------- ------------------
VLAN0010             TenGigabitEthernet1/1/1  Root Inconsistent
Number of inconsistent ports (segments) in the system : 1
```

ラボのスイッチの件のログメッセージです。

```
%SPANTREE-2-ROOTGUARD_BLOCK: Root guard blocking port TenGigabitEthernet1/1/1 on VLAN0010.
```

ラボのスイッチは、今や上位の BPDU を送っています。ラボのスイッチでプライオリティを直してください。ルートを主張しなくなると、ポートは回復し、`%SPANTREE-2-ROOTGUARD_UNBLOCK` が表示されます。

デスクのループの件です。

```
%SPANTREE-2-BLOCK_BPDUGUARD: Received BPDU on port Gi1/0/14 with BPDU Guard enabled. Disabling port.
%PM-4-ERR_DISABLE: bpduguard error detected on Gi1/0/14, putting Gi1/0/14 in err-disable state
```

機器を取り除き、その後 `shutdown` と `no shutdown` を実行するか、回復タイマーにリセットさせてください。単方向のファイバの件です。

```
%SPANTREE-2-LOOPGUARD_BLOCK: Loop guard blocking port GigabitEthernet1/0/50 on VLAN0010.
```

故障したファイバまたは光モジュールを交換してください。BPDU が再び届くと、ポートは通常に戻ります。

有効な機能を表示します。

```
SW-F3# show spanning-tree summary
Portfast Default             is enabled
PortFast BPDU Guard Default  is enabled
Loopguard Default            is disabled
...
SW-F3# show spanning-tree interface GigabitEthernet1/0/49 detail
```

## よくある落とし穴

- **別のスイッチへのリンクで PortFast を使う。** 一時的なループを起こすことがあります。BPDU ガードを使うか、避けてください。
- **エッジポートで BPDU ガードがない。** 最初の不正なスイッチが停止を引き起こします。
- **本当のルートへの経路でルートガードを使う。** 正当なアップリンクをブロックしてしまいます。
- **指定ポートでループガードを使う。** それが意図した役割に対して効果がありません。
- **クイックフィックスとして BPDU フィルタを使う。** 必要な保護を取り除いてしまいます。
- **確認せずに err-disabled のポートをリセットする。** ループを再び有効にしてしまうかもしれません。

## 試験のポイント

- 各機能が何を止めるかを対応付ける: PortFast (遅延)、BPDU ガード (不正なスイッチ)、ルートガード (望まないルート)、ループガード (失われた BPDU)。
- 各機能に適したポートの種類を選ぶ。
- 状態を認識する: err-disabled、root-inconsistent、loop-inconsistent。
- 機能をグローバルとインターフェイスごとに設定し、確認する。

## まとめ

- PortFast は、ホストのポートですぐに転送します。
- BPDU ガードは、BPDU を受信した PortFast のポートを err-disabled にします。
- ルートガードは、ルートへの経路になることを防ぎ、上位の BPDU が届くと root-inconsistent になります。
- ループガードは、BPDU の受信が止まったポートをブロックし、単方向のリンクによるループを避けます。
- `show spanning-tree inconsistentports` とログが、どのガードが作動したかを示します。
