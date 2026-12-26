---
id: encor-l-3.1b
exam: encor
exam_version: v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network
  Core Technologies')
objective_ids:
- encor-3.1
lang: ja
title: 'MST とスパニングツリー保護: root guard、BPDU guard、loop guard'
summary: MST は VLAN グループを、一致したリージョン設定内部のインスタンスへマッピングします。root guard は、決してルートになってはならないスイッチに面するポートをブロックします。BPDU guard は、BPDU を受け取るホスト エッジ ポートを errdisable
  します。loop guard は、期待された BPDU の到着が止まったときに反応します。guard 状態出力は、ブロックの原因となった予期しないイベントを記録します。
origin: ai-draft
sources:
- url: https://standards.ieee.org/ieee/802.1Q/10323
  title: IEEE 802.1Q-2022, Bridges and Bridged Networks (IEEE)
  checked: 2026-12-10
  expect:
  - 802.1Q-2022
- url: https://standards.ieee.org/ieee/802.3/6047/
  title: IEEE 802.3, Ethernet (IEEE)
  checked: 2026-12-10
  expect:
  - Ethernet
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
キャンパスが配線クローゼットに部門スイッチを加え、新しいデバイスが予期せず財務 VLAN のスパニングツリー ルートになりました。財務トラフィックは午後いっぱいクローゼットを通ってトロンボーンし、ディストリビューション リンクに loop guard イベントが現れます。チームは複数スパニングツリー インスタンスを説明し、他のスイッチに面するポートに root guard を置き、ホスト エッジ ポートに BPDU guard を使うしなければなりません。このレッスンは、試験問題文が孤立したコマンドとして提示する 3 つの guard 機能とインスタンス マッピングを結び付けます。
:::

## 押さえておくべきこと

### MST は多数の VLAN を少数インスタンスへマッピングする

Multiple Spanning Tree である MST リージョンは、VLAN をインスタンスにグループ化します。そのため 1 つのスパニングツリー トポロジが、同じ経路計画を共有する VLAN セットを担当できます。1 つの MST リージョン内のスイッチは、リージョン名、リビジョン、VLAN からインスタンスへのマッピングで合意しなければなりません。そうでなければ別リージョンを形成し、境界で 1 つの共通内部スパニングツリーとして情報を交換します。各インスタンスは独自のルートを選出します。そのためインスタンス1 にマッピングされた VLAN は 1 台のコア スイッチにルートし、インスタンス2 にマッピングされた VLAN はもう一方のコアにルートできます。その負荷共有が、複数の VLAN ファミリーを持つキャンパスで学生が MST のために引用する設計理由です。そのため設定検証ではルート配置の前にインスタンス マッピングを確認します。別リージョンに属するスイッチで優先度を下げても、それがキャンパス リージョンの所有するインスタンスのルートにはなりません。試験出力問題では、スイッチが同じ MST リージョンにないと訴えることが示されます。これはハードウェア障害ではなくマッピングの言明です。Cisco の rapid per VLAN モードは小規模ネットワークで依然として一般的です。MST の答えは、リージョン、インスタンス、多数の VLAN を少数ツリーへマッピングすることに言及する問題文に属します。

### Root guard はルート配置を保護する

Root guard は、ルートが現れるはずのない方向から superior BPDU が到着したときにポート状態を変えます。アクセス スイッチに面するディストリビューション ポートでは、superior BPDU は、アクセス デバイスが自分がルートに近いと信じていることをディストリビューション スイッチに伝えます。Root guard はポートを root inconsistent 状態へ移動させ、superior BPDU の到着が止まるまでその VLAN インスタンスでユーザートラフィックの転送を止めます。この guard は永久停止なしに意図したルート位置を保護します。違反デバイスが取り除かれたり修正されたりすれば、BPDU が正常化した後にポートは設計状態に戻ることができます。試験の配置ルールは正確です。root guard はアクセス レイヤへ下向きに面するポート、または決してルートになってはならない他のスイッチに面するポートに属します。意図したルートへ向かう本当の root ポートには属しません。それらのポートは正当に superior BPDU を受け取るためです。クローゼット スイッチを通る予期しないルートを表す問題文は、ディストリビューション側ポートの root guard を求めます。ホスト ポートが BPDU を受け取ることを表す問題文は、代わりに BPDU guard を求めます。コマンド名は時間的プレッシャー下で入れ替えるほど似ているため、不要な BPDU の方向が判別点です。

### BPDU guard と portfast はエッジ ポートを保護する

BPDU guard は、ホスト向けに portfast 扱いを使うエッジ ポートを保護します。期待は、エンドポイント ポートが決してスパニングツリー BPDU を送らないことです。そのようなポートに BPDU が到着すれば、スイッチは不正スイッチまたは誤接続されたネットワーク デバイスを仮定し、ポートを errdisable 状態に置きます。ポートは即座に転送を止め、errdisable 復旧アクションまたは手作業の介入を必要とします。その強い反応は、正規ワークステーションがブリッジを動かすべきでないため、ユーザー アクセス ポートに適します。対照的に root guard はスイッチに面するポートを柔らかくブロックし、superior BPDU が止まったときに復旧できます。Loop guard は異なる障害に対処します。トポロジ変更以外の理由で BPDU の受け取りが止まったポートは、自分が今 designated になったと誤って結論付け、転送を開始し、ループを作ることがあります。Loop guard はそのようなポートを、BPDU が再開するまで loop inconsistent 状態へ移動させます。試験問題文はメッセージにより原因を区別します。下から来る superior BPDU は root guard、ホスト エッジ ポート上の BPDU は BPDU guard、forwarding の驚きを伴う BPDU 欠落は loop guard です。

### 設計テーブルとしての guard 配置

Guard は、ポートで誰が何を送ってよいかに答えることで配置します。意図したルートへ向かうポートは superior BPDU を受け取ってよいため、root guard はオフのままです。ルート選出で決して勝ってはならないアクセス スイッチに面するポートは root guard を受け取ります。portfast を持つホスト エッジ ポートは、グローバル spanning tree portfast bpduguard default 設定下またはポートごとの設定で BPDU guard を受け取ります。壊れた隣接機器が BPDU を止めるディストリビューション スイッチ間のアップリンクは、より遅い復旧期待とのバランスを取りながら loop guard 検討の利益を受けます。試験資料にある関連機能のフィルタ提供、すなわち BPDU filter と BPDU restrict は異なって作用します。フィルタリングは BPDU を黙って取り除きループを作ることがあり、portfast ポートの BPDU 送出を制限することはトポロジ反応を遅らせることがあります。それらの選択肢は、黙ったフィルタリングが意図した保護であることはまれなため、guard 問題ではディストラクターです。健全な設計は、文書でスイッチに面するすべてのポートについて期待される BPDU 方向を述べます。トラブルシューティング中は、inconsistent 状態出力が作用した guard に名前を付けます。これは一般的なスパニングツリー障害ではなく予期しない BPDU イベントを直接指します。その出力駆動診断が、このレッスンが築く習慣です。

## 実際の仕組み

財務クローゼット スイッチは隔離され、ディストリビューション ポートは root guard を受け取り、ホスト エッジは BPDU guard を保ちます。以下の IOS XE 断片は、クローゼット スイッチを復旧する前に運用担当者が確認する MST インスタンス配置と guard 状態を示します。

```text
CORE1# show spanning-tree mst configuration
Name      FinanceRegion
Revision  10
Instance  Vlans mapped
  1       10,20
  2       30,40
CORE1# show spanning-tree vlan 30
VLAN0030 is executing the mstp protocol
Instance 2
Bridge Identifier has priority 4096, id 2.001c
Root Port: Gi1/0/49, Cost 19, Fwd Time 15
DIST1# show spanning-tree interface GigabitEthernet1/0/24 detail
Port Gi1/0/24 is root-inconsistent (Root Guard), forwarding blocked
DIST1# show interfaces status | include err-disabled
```

出力はリージョン設計と guard アクションを分けます。MST 設定により、VLAN 30 がインスタンス2 に属し、財務リージョン名とリビジョンがキャンパス スイッチ全体で一致することが確認されます。root ポート行はそのインスタンスの意図したディストリビューション経路を示します。クローゼットに面するポートのインターフェイス詳細は root inconsistent 状態を報告します。これは部門スイッチからの superior BPDU に作用する root guard です。クローゼット スイッチがより細い優先度の主張を止めるまで、そのポートのユーザートラフィックは設計上ブロックされます。一方財務 VLAN の残りは意図したルートを保ちます。

クローゼット スイッチの優先度が修正され、リージョン マッピングが検証された後、ポートは手作業の停止サイクルなしに inconsistent 状態を離れます。ホスト エッジ ポートは別々に保護されたままです。portfast エッジ ポートに BPDU を注入するテスト ケーブル移動により、そのポートはヘルプデスクが調査するために errdisable に入ります。両方の振る舞いをランブックに記録することで、障害中にすべての guard をクリアするよくある誤りを防ぎます。各 guard 状態は予期しないデバイスやケーブルに関する証拠であり、原因を記録せずに証拠を消すと、不正な接続が再発の準備をしたまま残ります。

### 比較

| Guard 機能 | トリガー イベント | ポート結果 |
| --- | --- | --- |
| Root guard | 非ルート方向からの superior BPDU | Root inconsistent、VLAN ごとに転送ブロック |
| BPDU guard | Portfast エッジ ポートへの BPDU 到着 | 復旧アクションが起きるまで errdisable |
| Loop guard | ポートへの期待 BPDU 到着停止 | BPDU 再開まで loop inconsistent |
| MST マッピング確認 | リージョン名、リビジョン、VLAN マップ不一致 | 境界で別リージョンとして扱われるスイッチ |

:::warning よくある落とし穴
- 本当の root ポートに root guard を置き、ルート ブリッジへの意図した経路をブロックすること。
- BPDU が期待され必要なスイッチ間リンクに BPDU guard を使うこと。
- MST リージョン外のスイッチでルート優先度を下げ、インスタンス制御を期待すること。
- ホスト ポートで BPDU を送ったデバイスを特定せずに errdisable 状態をクリアすること。
- Loop guard が表すイベントに root guard で答える欠落 BPDU 問題文。
:::

:::exam-lens 試験のポイント
- VLAN を MST インスタンスへマッピングし、リージョン名とリビジョンの一致を検証すること。
- 非ルート方向から superior BPDU が到着したときに root guard を置くこと。
- Portfast ホスト エッジに BPDU guard を置き、結果として errdisable に名前を付けること。
- Superior BPDU ではなく欠落 BPDU で loop guard を区別すること。
:::

:::predict 光トランシーバー交換後、ディストリビューションリンクで断続的な損失が発生しています。インターフェイスは up のままですが、混雑時だけ入力エラーが増えます。ルーティングやキューポリシーを変更する前に、変更担当者は何を確認すべきですか？
両端でサポート対象の光トランシーバーが一致していること、正しく装着されていること、取得可能な場合は光レベル、さらに速度と duplex の設定が一致していることを確認します。同じ時間帯のカウンター差分も比較します。リンク固有の物理エラーは、ルーティングポリシーより光トランシーバーまたは媒体の問題を示します。
:::

## まとめ

- MST は VLAN グループを、一致したリージョン設定内部のインスタンスへマッピングします。
- Root guard は、決してルートになってはならないスイッチに面するポートをブロックします。
- BPDU guard は、BPDU を受け取るホスト エッジ ポートを errdisable します。
- Loop guard は、期待された BPDU の到着が止まったときに反応します。
- Guard 状態出力は、ブロックの原因となった予期しないイベントを記録します。
