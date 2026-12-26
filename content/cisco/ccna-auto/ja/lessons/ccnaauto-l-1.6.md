---
id: ccnaauto-l-1.6
exam: ccna-auto
exam_version: v1.1
lang: ja
objective_ids:
- ccnaauto-1.6
title: MVCとObserverパターンで責務を分ける
summary: アプリケーションの表示、状態、入力処理と、イベント通知の役割を整理します。
scenario: An operations dashboard shows device inventory and health events. A new requirement adds a filtered view and sends a notification when
  a site loses connectivity. The team wants to add both features without mixing display code, network state, and event delivery.
sources:
- url: https://developer.cisco.com/site/svm/documents/svm-ios-framework/
  title: Cisco StadiumVision Mobile iOS framework
  checked: 2026-12-19
  expect:
  - Model View Controller (MVC) design pattern separates aspects
  - Model, View and Controller
- url: https://www.cisco.com/c/en/us/td/docs/cloud-systems-management/network-automation-and-management/Catalyst-Center-Platform-Documentation/3-3-x/user-guide/cisco-catalyst-center-platform-ug-3-3-x/b-dnac-platform-ug-3-3-x-chapter-0111/t_work_with_event_notifications.html
  title: Configure event notifications, Cisco Catalyst Center Platform 3.3.x
  checked: 2026-12-23
  expect:
  - event notification
  - webhook
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
origin: ai-draft
status: draft
---
:::brief シナリオ
運用ダッシュボードは、機器インベントリと状態イベントを表示します。新しい要件で絞り込み表示を追加し、拠点の接続が失われたときに通知を送ることになりました。表示コード、ネットワーク状態、イベント配信を混在させずに機能を追加します。責務を分けると、同じインベントリを使う別の処理への影響を抑え、テストしやすくなります。
:::

## 知っておくこと
### MVCはユーザーインターフェイスの役割を分ける
Model-View-Controller（MVC）は、アプリケーションのデータや規則を、表示や入力処理から分ける設計パターンです。modelはアプリケーションの状態とその操作を表します。viewは情報を利用者に提示します。controllerは利用者の入力を受けたり、modelの更新を調整したり、viewに何を表示するかを選んだりします。

この分割により、複数のviewで同じmodelを使えます。インベントリmodelが機器名、拠点、到達性を提供し、一覧viewは全レコードを表示し、拠点viewは絞り込みます。各viewが権威ある状態を別々に複製すべきではありません。そうすると、ある画面には更新後の機器が表示されても、別の画面は古い状態のままになります。

MVCは責務を整理する方法であり、三つの独立プロセスを必須にするものではありません。小規模なアプリケーションでは、一つのプログラム内のモジュールやクラスに分けられます。フレームワークによって名称や詳細な役割は異なる場合があります。どのコードが状態を所有し、どのコードが表示し、どのコードが利用者の操作に反応するかを確認します。API呼び出しや機器変更を明確なインターフェイスの背後に置き、ボタンが押されたときにviewが直接設定を送る設計を避けます。

境界が明確なら、MVCは再利用性とテスト性を高めます。modelはグラフィカル画面を起動せず、入力レコードでテストできます。viewには既知のmodelデータを渡して検査できます。controllerは入力を適切な処理につなぐか確認できます。三つの層が可変変数を共有し、無秩序に呼び合うなら、MVCという名前だけでは分離になりません。

### Observerはイベント発生元とリスナーを分ける
Observerパターンは、publisherまたはsubjectを一つ以上のobserverに結び付けます。observerはイベントや状態変化に関心を登録します。イベントが発生すると、発生元はobserverへ通知します。publisherがすべての利用側の動作を固定で記述する必要はありません。監視コンポーネントは、機器状態の変更時にダッシュボード、チケット連携、監査ログへ通知できます。

イベント検出元とは独立して利用側を変えられる場合に役立ちます。新しい通知リスナーを追加しても、発生元の状態処理を書き換えずに済みます。プラットフォームAPIの購読と通知機能もObserverに似た関係を実装することがあります。利用側がコールバックや通知エンドポイントを登録し、選択したイベントが発生するとプラットフォームが情報を送ります。

Observerにも運用上の課題があります。リスナーが停止中、低速、または誤設定かもしれません。発生元とリスナーで、イベント形式、配信要件、再試行方法、通知漏れの検出方法を定義します。通知を受け取った時点でも、ハンドラー実行時に機器状態が同じとは限りません。処理の前に現在状態を問い合わせる必要があります。

同期通知はpublisherの処理中にリスナーを呼び出します。リスナーが遅いと、publisherや他のリスナーを遅らせます。非同期配信は通知をキューに入れるなど、別のタイミングで配信し、時間的な結合を減らせます。その一方、配信の遅れ、重複、順序逆転を考慮する必要があります。再試行、重複排除、確認応答、状態の再照合を決めます。パターンは通信する役割を示しますが、信頼性の高いイベント処理を自動的に保証しません。

| パターン | 主な役割 | 得られる効果 | 設計上の注意 |
| --- | --- | --- | --- |
| MVC | model、view、controller | 状態、表示、入力処理を分ける | 明確な境界なしに状態を共有すると結合する |
| Observer | publisherまたはsubject、observerまたはlistener | イベント発生時に複数の利用者へ通知する | 遅延や停止中のリスナー、重複や遅延イベントに対処する |

### パターンが解決する問題は異なる
MVCは利用者向けアプリケーションの責務を整理します。Observerは発生元と関心を持つ利用者間の通知を調整します。両方を併用できます。controllerがmodelのイベントを購読し、機器状態の変化時にviewを更新できます。ダッシュボードの利用者操作をcontrollerへ渡し、サービスにmodelを更新させることもできます。

関数の置き場所を決めるのを避けるためだけにObserverを使わないでください。呼び出し元が一つに決まっていて、動的な購読が不要なら直接関数を呼ぶ方が理解しやすい場合があります。利用者が個別に登録する場合や、発生元が各利用者を知る必要がない場合にObserverが役立ちます。一方、フレームワークが可能にするからといって、viewにイベント配信、認証、機器設定を担当させるべきではありません。

### 所有者と障害時の動作を明確にする
誰が権威ある機器状態を持つか、誰が変更できるか、どのイベントを発行するか、リスナーが何を実行できるかを文書化します。読み取り専用の通知と、ネットワークを変更する命令を分けます。接続喪失イベントは情報提供だけかもしれません。経路を自動変更するハンドラーには、強い認可、安全策、冪等性、監査証拠が必要です。

リスナーが失敗した場合、イベントを再生できるか、現在状態を再照合すべきか判断します。viewの描画失敗でmodelを破損させてはいけません。controllerが操作を拒否したら利用者に結果を示し、modelの状態を一貫させます。障害境界を明確にすると、ログ、再試行、テストの場所を決めやすくなります。

## 実務での手順
ダッシュボードでは、インベントリmodel、整形を担当するview、利用者のフィルターを調整するcontrollerを分けます。イベント発生元は状態変化をリスナーへ通知します。以下はCisco製品APIに依存しない、Observer関係の小さなPython例です。

```python
class EventSource:
    def __init__(self):
        self.listeners = []

    def subscribe(self, listener):
        self.listeners.append(listener)

    def publish(self, event):
        for listener in self.listeners:
            listener(event)

def write_audit_entry(event):
    print("audit:", event["device"], event["state"])

events = EventSource()
events.subscribe(write_audit_entry)
events.publish({"device": "edge-07", "state": "unreachable"})
```

実際の連携では、リスナーへ渡す前にイベントスキーマを検証します。一つのリスナーの例外が後続リスナーへの通知を止めるか定義します。非同期イベントなら、イベントIDと処理結果を記録し、再試行で副作用を重複させないようにします。イベント処理を小さく保ちます。ハンドラーはアラート作成や承認済みワークフローのキュー登録を行い、ネットワーク変更は別の保護された処理に任せます。

境界ごとに異なる目的でテストします。modelがインベントリを正しく表すか確認します。既知のmodelフィクスチャをviewが描画するか検査します。controllerのフィルターで無関係な状態が変わらないことを確認します。publisherが登録済みリスナーへ通知するかテストします。統合環境では、プラットフォーム購読で文書化されたフィールドを持つイベントが送信されるか確認します。運用応答に影響するなら、停止中のリスナーや重複イベントもテストします。

:::warning よくある誤り
- MVCを三つの別サーバーと考える。これは責務パターンであり、一つのプロセスでも利用できます。
- 各viewに独自のインベントリコピーを持たせる。権威あるmodelを共有するか、定義済みサービスから再取得します。
- controllerやviewに隠れた設定変更を実行させる。書き込み操作を明示し、保護します。
- Observer通知が常に最新、順序どおり、または一度だけ届くと考える。プラットフォームの保証を確認し、欠落や重複に対処します。
- 一つの決まった関数呼び出しにもObserverを使う。利用側が個別登録しないなら直接呼び出す方が簡潔な場合があります。
- 一つの失敗リスナーが必須の監査や通知を黙って止める。障害時の動作を定義してテストします。
:::

:::exam-lens 試験で確認すること
- 利用者向けワークフローからmodel、view、controllerの役割を特定する。
- MVCで異なるviewが同じアプリケーション状態を再利用できる理由を説明する。
- イベント通知でpublisherとobserverを特定する。
- 結合を弱める効果と、配信、順序、リスナー障害の課題を比較する。
:::

:::predict ダッシュボードの絞り込みインベントリ表示には最新のモデル状態が表示されますが、イベントsubscriberは `branch-14` について同じ `site-unreachable` 通知を2回報告します。表示と重複イベントには、それぞれどの責務を割り当てるべきですか？
Viewはcontrollerを通じて選択されたモデル状態を描画します。イベント処理経路では、イベントIDまたは文書化された配信動作に基づき、通知の重複を識別または許容します。重複通知は、Viewがイベント配信を担うことや、モデルを別のstoreに複製すべきことを示すものではありません。
:::

## まとめ
- MVCはアプリケーション状態、表示、入力調整を分離します。
- Observerはイベント発生元が登録済み利用者へ通知する方法です。
- 二つのパターンは異なる問題に対応し、併用できます。
- 通知だけでは、配信、順序、現在の機器状態は保証されません。
- ネットワーク変更を明示し、各責務の境界でテストします。
