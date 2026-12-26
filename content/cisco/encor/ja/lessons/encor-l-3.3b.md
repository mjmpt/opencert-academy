---
id: encor-l-3.3b
exam: encor
exam_version: v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network
  Core Technologies')
objective_ids:
- encor-3.3
lang: ja
title: 'マルチキャスト サービス: RPF 確認、PIM、IGMP、SSM、BIDIR、MSDP'
summary: RPF 転送には、送信元へ向かうインターフェイスからの到着が必要です。PIM スパース モードは RP で共有ツリーを構築し、ソース ツリーへ切り替えることができます。IGMPv3 はソース固有マルチキャストに必要な送信元リストを加えます。SSM は既知送信元アプリケーションから
  RP を取り除きます。MSDP は独立した PIM ドメイン間でアクティブ送信元を共有します。
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc7761.txt
  title: RFC 7761, Protocol Independent Multicast (IETF)
  checked: 2026-12-10
  expect:
  - Protocol Independent Multicast
- url: https://www.rfc-editor.org/rfc/rfc3376.txt
  title: RFC 3376, Internet Group Management Protocol Version 3 (IETF)
  checked: 2026-12-10
  expect:
  - Group Management Protocol
- url: https://www.rfc-editor.org/rfc/rfc4607.txt
  title: RFC 4607, Source-Specific Multicast for IP (IETF)
  checked: 2026-12-10
  expect:
  - Source-Specific Multicast
- url: https://www.rfc-editor.org/rfc/rfc5015.txt
  title: RFC 5015, Bidirectional Protocol Independent Multicast (IETF)
  checked: 2026-12-10
  expect:
  - Bidirectional Protocol Independent Multicast
- url: https://www.rfc-editor.org/rfc/rfc3618.txt
  title: RFC 3618, Multicast Source Discovery Protocol (IETF)
  checked: 2026-12-10
  expect:
  - Multicast Source Discovery Protocol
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
訓練部門は、3 建物の部屋へライブ クラスをストリーミングします。受信者は 1 建物ではストリームに正しく参加しますが、別の建物では何も見えません。ユニキャスト ルーティング テストはどこでも成功しています。マルチキャスト設計は、本館に rendezvous point を持つ PIM スパース モード、アクセス スイッチ上の IGMP、パートナー向け別々の送信元固有フィードを使います。エンジニアはリバース パス フォワーディング確認を証明し、欠けた join の場所を特定し、SSM と BIDIR が特定アプリケーション向けツリー モデルをどう変えるかを説明しなければなりません。
:::

## 押さえておくべきこと

### マルチキャスト転送は RPF 確認から始まる

マルチキャスト ルーターは、パケットが、ユニキャスト ルーティング テーブルが送信元へ戻るために使うインターフェイス上に到着した場合にのみ転送します。そのリバース パス フォワーディング (RPF) 確認により、1 受信者で定義される単一宛先ツリーを持たないサービスでループが防がれます。パケットが誤ったインターフェイスに到着すれば、グループが出力インターフェイス状態に列挙されていても、ルーターはドロップします。そのためトラブルシューティングでは、送信元へのユニキャスト到達性と RPF 正しさを分けます。誤った方向を指すデフォルト ルートは、すべてのマルチキャスト パケットを確認で失敗させます。一方送信元へのユニキャスト テストは異なる経路を通じて成功します。マルチキャスト ルーティング テーブルは入力インターフェイス、出力インターフェイス リスト、上流隣接機器情報を運び、送信元へのユニキャスト ルーティングが欠けると、入力インターフェイス unknown と表示されることがよくあります。試験ではその語彙を期待します。RPF 隣接機器、入力インターフェイス、出力インターフェイス リストです。join が存在し、送信元が RPF インターフェイスとは異なる次ホップへユニキャストで到達可能で、転送パケットがゼロであるという症状パターンは、RPF 判断を直接指します。送信元へのユニキャスト経路、またはマルチキャスト RIB 選択を直すことで、受信者 join に触れずに転送が復旧します。

### PIM スパース モードは共有ツリーとソース ツリーを構築する

Protocol Independent Multicast スパース モードは、送信元と受信者の出会いの場として rendezvous point (RP) を使います。送信元はまず designated router を通じて RP に登録し、受信者は共有ツリーを構築するために RP へ向けて参加し、トラフィックは共有ツリーを下って流れます。あるルーターが送信元への最短経路ツリーへ切り替えることを決めるまで流れます。その切り替えしきい値は、レートや設定された振る舞いに基づくことが多く、初期パケットが RP 経路で到着し、後続パケットがソース ツリーを取る理由を説明します。Register、register stop、join、prune が、学生が出力で認識する制御メッセージです。Anycast RP 設計は、1 グループ範囲に複数の RP を置き、それらの間で送信元アクティビティを同期します。MSDP は、1 つのグローバル RP を共有せずに独立した PIM ドメインが外部送信元について学べるよう、アクティブ送信元を通知することでドメイン間で RP を接続します。単一 RP 障害がすべてのグループを倒すことに言及する試験問題文は RP 配置を示します。2 ドメインが送信元アクティビティを交換することに言及する問題文は MSDP を示します。受信者が RP 経路へ参加することに言及する問題文は、PIM スパース モードの基礎を示します。

### ラストホップでの IGMP メンバーシップ

ホストは、ローカル ネットワーク上で Internet Group Management Protocol メッセージによりグループへの関心を通知します。IGMPv2 はサブネット上でメンバーシップ レポート、リーブ、クエリア選出を支えます。IGMPv3 は送信元リストを加えます。そのため受信者は特定送信元とグループのペアに参加できます。それが送信元固有マルチキャストが必要とするメンバーシップ モデルです。アクセス スイッチまたはファーストホップ ルーターはインターフェイスごとにグループ メンバーシップ状態を維持し、レイヤ2 スイッチ上のスヌーピング振る舞いを条件として、メンバーを持つインターフェイスへ向けてのみマルチキャストを転送します。レポートを送らない受信者は下流 join を作らず、クエリアを聞かないルーターはメンバーシップ状態をエイジングアウトすることがあります。検証では、受信者サブネット上のグループ メンバーシップ テーブル、入出力インターフェイス、クエリア状態を読みます。IGMP バージョン間の試験対比は機能的です。v2 はグループに参加しますが、v3 はグループ内の送信元に参加できます。受信者が 1 特定送信者を望み、同じグループへの他の送信者を無視しなければならない問題文は、IGMPv3 送信元フィルタを持つ SSM を表します。グループへの任意送信者が許容できる問題文は、古典的 any source マルチキャストを表します。

### SSM、BIDIR、ツリー選択

Source Specific Multicast は、受信者と送信元が既知のアプリケーション向けモデルから RP を取り除きます。受信者は特定送信元とグループに参加します。通常は IGMPv3 または MLDv3 で通知され、ルーターはその送信元へ直接最短経路ツリーを構築します。共有ツリーも、RP 登録も、any source 発見も必要ありません。Bidirectional PIM である BIDIR は、多数対多数アプリケーション向けに反対の利便性経路を取ります。送信元は共有ツリー上の designated forwarder へ送り、designated forwarder がツリーにルートを付け、送信元最短経路切り替えは起きません。試験の答えはアプリケーション形状でモデルを区別します。単純な配信で、1 既知送信元から多数受信者へは SSM に合います。1 グループ上で多数送信元が多数受信者へ送る共有双方向ツリーは BIDIR に合います。RP を伴う一般的な any source 配信は PIM スパース モードに合います。MSDP は、別々の PIM スパース ドメインが送信元アクティビティを共有しなければならないときに現れます。アプリケーション形状、つまり送信元が 1 つか多数か、送信者が既知か未知かを先に名指しすることで、理由なしに設定断片を暗記することを避けてモデルを確実に選べます。

## 実際の仕組み

建物 B はストリームを受け取れませんが、建物 A は機能しています。以下の確認は、送信元向けマルチキャスト ルーティング テーブル、RPF 隣接判断、受信者 VLAN 上の IGMP メンバーシップを読みます。

```text
B-BLDG# show ip mroute 203.0.113.10 239.10.10.10
IP Multicast Routing Table
Flags: S sparse, C connected, P pruned
(203.0.113.10, 239.10.10.10), 00:12:44/00:02:31, flags: SP
  Incoming interface: Null, RPF neighbor: 0.0.0.0
  Outgoing interface list: GigabitEthernet1/0/10  FAST
B-BLDG# show ip igmp groups
IGMP Connected Group membership
Group address: 239.10.10.10
  Interface: Vlan110, Ref count: 3, Querier: 10.110.0.1
B-BLDG# show ip route 203.0.113.10
Routing entry for 203.0.113.10/32
  * 10.255.0.1, via GigabitEthernet1/1
```

出力は異常な明確さで障害を分離します。IGMP グループが受信者 VLAN 上に参照カウントを示すため、受信者は参加しています。マルチキャスト エントリは出力インターフェイスを示すため、下流側は構築されています。入力インターフェイスは RPF 隣接機器 0.0.0.0 とともに Null を報告します。これは、ルーターにマルチキャスト RIB で送信元への有効なリバース パスがないことを意味します。ユニキャスト ルートはコアを通る経路を示すため、修理は受信者メンバーシップではなくマルチキャスト ルート選択と RPF インストールを対象とします。マルチキャスト RIB 問題が修正されると、入力インターフェイスはコアへの GigabitEthernet 経路で埋まり、パケットは出力カウンターを増やします。

同じ確認パターンで、その後パートナー SSM フィードを検証します。受信者は特定送信元エントリに参加し、IGMPv3 送信元状態がアクセス インターフェイスに現れ、そのグループで RP 登録は期待されません。チームは運用ランブックにアプリケーションごとのモデルを記録します。教室ストリームは RP を通じて PIM スパース モードを使い、パートナー フィードは SSM を使い、ファイル配信実験は多数送信者が正当化する場合にのみ BIDIR を使います。グループ アドレスの横にモデルを書くことで、将来の運用担当者が RP が欠けているかのように SSM グループをデバッグすることを防ぎます。

### 比較

| マルチキャスト モデル | ツリー基盤 | 最良の試験の信号 |
| --- | --- | --- |
| PIM スパース モード | RP での共有ツリーとソース ツリー切り替え | Any source、RPへの言及 |
| SSM | 1 既知送信元への最短経路ツリー | IGMPv3 送信元 join、RPなし |
| BIDIR PIM | Designated forwarder を通じる共有双方向ツリー | 多数送信元から多数受信者へ |
| MSDP | PIM ドメイン間のアクティブ送信元交換 | 別ドメイン、独立 RP |

:::warning よくある落とし穴
- mroute エントリが RPF 失敗で入力インターフェイス Null を示すのに、受信者 join をデバッグすること。
- SSM グループに RP を期待し、そのモデルが決して使わない登録を探すこと。
- バージョン3 送信元リストが必要なのに、IGMPv2 グループ join を送信元固有として扱うこと。
- 最短経路が単独では速く聞こえるため、多数送信者アプリケーションを SSM へ切り替えること。
- マルチキャスト RIB だけに送信元経路が欠けているのに、ユニキャスト ルーティング全体を責めること。
:::

:::exam-lens 試験のポイント
- mroute 出力で入力インターフェイス、RPF 隣接機器、出力リスト状態を読むこと。
- 送信者とドメイン形状から PIM スパース モード、SSM、BIDIR、MSDP を選ぶこと。
- IGMP バージョンの違いを使うこと: グループ join 対送信元固有 join。
- 上流で RPF 正しさを下流で join を別々に証明すること。
:::

:::predict あるビルのユーザーは multicast 研修ストリームに参加できませんが、別のビルでは利用できます。送信元への unicast アクセスは成功します。multicast 配信の欠落箇所を特定するため、運用チームは何を比較すべきですか？
影響を受けたアクセスセグメントの IGMP membership と、送信元に向かう multicast route 状態を調べ、正常なセグメントと比較します。membership がなければ受信側のシグナリングが疑われます。membership があるのに上流 multicast 状態がなければ、ルーティングまたは送信元ツリーの問題が疑われます。
:::

```oca-lab
{
  "id": "encor33b-multicast-membership",
  "type": "branch",
  "title": "multicast membership の判断",
  "start": "step1",
  "nodes": {
    "step1": {
      "prompt": "一方の建物にはマルチキャスト映像が届きます。もう一方ではユニキャストは正常ですが映像が届きません。最初にどのローカル情報を調べますか。",
      "choices": [
        {
          "label": "受信側 VLAN にデフォルトルートを追加する。",
          "outcome": "経路を追加しても受信端末がグループに参加したかは分かりません。",
          "verdict": "avoid",
          "explain": "ユニキャストのデフォルト経路は対象 VLAN のグループ参加情報の代わりにはなりません。"
        },
        {
          "label": "受信側が想定した multicast group に参加したか確認する。",
          "outcome": "受信側は参加したと報告していますが、影響を受けた VLAN に group membership がありません。",
          "verdict": "best",
          "explain": "ホストからの報告とセグメント上の IGMP 処理を確認し、membership が現れることを確かめます。",
          "next": "step2"
        }
      ]
    },
    "step2": {
      "prompt": "IGMP の参加情報に正しいグループがありますが、受信端末にパケットが届きません。正常な建物と何を比較しますか。",
      "choices": [
        {
          "label": "配信を強制するため multicast filtering を全体で無効にする。",
          "outcome": "ほかの区間にも不要なマルチキャスト通信が届くおそれがあります。",
          "verdict": "avoid",
          "explain": "フィルタリングを解除しても上流のツリーがこの送信元とグループの通信を運んでいるかは分かりません。"
        },
        {
          "label": "この group の上流 multicast 経路と source-tree 状態を確認する。",
          "outcome": "group はローカルにありますが、上流 multicast route がインストールされていません。",
          "verdict": "best",
          "explain": "承認済みの multicast routing 設定を追跡し、チケットを完了する前に group route を確認します。"
        }
      ]
    }
  }
}
```

## まとめ

- RPF 転送には、送信元へ向かうインターフェイスからの到着が必要です。
- PIM スパース モードは RP で共有ツリーを構築し、ソース ツリーへ切り替えることができます。
- IGMPv3 はソース固有マルチキャストに必要な送信元リストを加えます。
- SSM は既知送信元アプリケーションから RP を取り除きます。
- MSDP は独立した PIM ドメイン間でアクティブ送信元を共有します。
