---
id: aif-l-2.1b
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-2.1
lang: ja
title: 'エージェンティック AI の概念: ツール、MCP、メモリ、マルチエージェントパターン、オーケストレーション'
summary: システムをエージェンティックにする要素、エージェントによるツールと Model Context Protocol の活用、メモリの仕組み、および AWS 上の代表的なマルチエージェント・ワークフローパターンを解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain2.html
  title: AIF-C01 exam guide, Domain 2 (AWS)
  checked: 2026-11-24
  expect:
  - model context protocol
  - multi-agent
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/what-is-bedrock-agentcore.html
  title: What is Amazon Bedrock AgentCore?
  checked: 2026-11-24
  expect:
  - agentcore
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/memory.html
  title: Add memory to your Amazon Bedrock AgentCore agent
  checked: 2026-11-24
  expect:
  - short-term memory
  - long-term memory
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/gateway.html
  title: Amazon Bedrock AgentCore Gateway
  checked: 2026-11-24
  expect:
  - gateway
  - model context protocol
- url: https://docs.aws.amazon.com/prescriptive-guidance/latest/agentic-ai-frameworks/strands-agents.html
  title: Strands Agents (AWS Prescriptive Guidance)
  checked: 2026-11-24
  expect:
  - strands agents
  - model-driven
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-multi-agent-collaboration.html
  title: Multi-agent collaboration (Amazon Bedrock Agents)
  checked: 2026-11-24
  expect:
  - supervisor agent
  - collaborator agent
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
ある旅行会社のカスタマーサービスチャットボットは質問にはうまく回答できますが、予約の変更はすべて人間のオペレーターが行う必要があります。プロダクトオーナーは、1 つの会話の中で予約照会、空席確認、フライトの再予約、運賃差額の決済、新しい旅程表のメール送信まで完了できるアシスタントを求めています。セキュリティ責任者は懸念しています。「フライトを再予約できるとしたら、間違った予約や全件を再予約してしまうのをどうやって防ぐのか。」アーキテクチャチームは、開発を始める前にエージェンティック AI の仕組み、必要な構成要素、そして AWS サービスの役割を説明するよう求められました。
:::

## 押さえておくべきこと

### システムをエージェンティックにする要素

チャットボットは回答します。**エージェント**は行動します。エージェンティックシステムは、基盤モデルを推論エンジンとして次のループで動作させます。

1. 目標と現在のコンテキストを読み取る。
2. 次のステップを**計画**する。
3. **ツールを呼び出す**（API、データベースクエリ、コード関数など）。
4. 結果を**観察**する。
5. 目標が達成されたか、次に何をすべきかを判断する。

どのツールをどのパラメータで呼び出すかはモデルが決定し、周辺のコードがツールを実行して結果をモデルへ返します。このループはエージェントループと呼ばれます。AWS が公開しているオープンソース SDK である **Strands Agents** は、この手法をモデル駆動型（model-driven）と位置付けています。モデルが推論を担い、フレームワークがループを実行します。

### ツールの利用

**ツール**とはエージェントが呼び出せる任意の関数であり、名前、説明、入力スキーマによって定義されます。旅行アシスタントの例では、`get_booking(booking_id)`、`search_flights(origin, destination, date)`、`change_booking(booking_id, flight_id)`、`send_email(to, body)` などが該当します。モデルは説明を読んで使うツールを選ぶため、明確なツール説明が重要です。読み取り専用ツールは低リスクですが、データを変更したり課金したりするツールには厳格な制御が必要です。

### Model Context Protocol（MCP）

**Model Context Protocol（MCP）**は、エージェントが外部のツールやデータソースへ接続する方法を標準化するオープンプロトコルです。**MCP サーバー**がツールやリソースを公開し、エージェントアプリケーション内の**MCP クライアント**がそれらを検出して呼び出します。標準がなければ、エージェントフレームワークごとに各システム用のカスタム連携コードを書く必要があります。MCP を用いれば、一度作成したツールを MCP 対応のあらゆるエージェントから利用できます。**Amazon Bedrock AgentCore Gateway** は、既存の API や AWS Lambda 関数を MCP 対応ツールへ変換し、既存の MCP サーバーへ接続する機能を提供します。

### メモリ管理

FM はステートレスであり、呼び出しのたびに白紙から始まります。そのためエージェントにはメモリが必要です。

| メモリの種類 | スコープ | 例 |
|---|---|---|
| 短期メモリ（Short-term memory） | 1 つのセッション内のターン間 | 顧客が 3 メッセージ前に「14:00 の便」と言った内容 |
| 長期メモリ（Long-term memory） | セッションをまたいで永続化 | 顧客が通路側座席を好み、子ども連れで旅行する傾向 |

**AgentCore Memory** は両方を提供します。マルチターン会話向けの短期メモリと、セッション間で重要な事実や好みを抽出・保持する長期メモリです。メモリには個人データが含まれる可能性があるため、アクセス制御と保持期間ルールを慎重に管理する必要があります。

### マルチエージェントシステム

複雑なタスクは、数十個のツールを持つ単一エージェントではなく、専門化された複数のエージェントに分割されることがよくあります。

| パターン | 仕組み | 適したケース |
|---|---|---|
| スーパーバイザー（階層型） | スーパーバイザーエージェントがタスクを分解し、コラボレーターエージェントへ振り分ける | 予約、決済、ロイヤリティなどサブドメインが明確な場合 |
| シーケンシャルワークフロー / グラフ | エージェントが定義された順序やグラフに従って実行され、出力を次へ渡す | 手順が既知の再現可能なプロセス |
| スウォーム / ピアコラボレーション | エージェント同士がコンテキストを共有し、必要に応じて相互に引き継ぐ | 異なる専門知識を要する自由度の高い課題 |

Amazon Bedrock Agents ではスーパーバイザーエージェントとコラボレーターエージェントのモデルが文書化されており、Strands Agents ではスウォーム、グラフ、ワークフローといった組み込みのマルチエージェントパターンが提供されています。

### マルチエージェント間通信

エージェントは、タスク説明、中間結果、共有状態などのメッセージをやり取りして通信します。スーパーバイザーパターンではスーパーバイザー経由で通信し、スウォームではエージェント同士が直接引き継ぎます。MCP（エージェント対ツール）やエージェント間プロトコルなどの標準により、異なるエージェントやフレームワーク同士の連携が容易になります。ただし、ホップが増えるごとにレイテンシーとトークン消費が増えるため、エージェント構成はタスクに必要な最小限に保つべきです。

### ワークフローオーケストレーション

**オーケストレーション**はステップの順序を決定し、エラーやリトライを処理し、人間の承認などのチェックポイントを強制します。モデルの推論に任せるべきステップもあれば、コードで固定すべきステップもあります。たとえば決済ステップは、モデルがどのような計画を立てたとしても、必ず確認ステップの後に実行されるようにコードで固定すべきです。

### AWS サービスの役割

- **Amazon Bedrock AgentCore**: 任意のフレームワークやモデルを用いて、大規模に安全なエージェントをデプロイ・運用するためのプラットフォームです。Runtime（セッション分離を備えたサーバーレスホスティング）、Memory、Gateway（ツールと MCP）、Identity、Policy、Observability、Evaluations などのサービスが含まれます。
- **Strands Agents**: コードでエージェントを構築するためのオープンソース SDK で、MCP サポートと AWS 連携を備えています。
- **Amazon Bedrock Agents**: 従来のマネージドエージェント機能で、現在は Agents Classic と呼ばれています。AWS は新規サインアップを受け付けておらず、新規構築には AgentCore と Strands Agents を推奨しています（既存ユーザーは継続利用可能）。

## 実際の仕組み

アーキテクチャチームは再予約アシスタントの設計案を作成しました。

```text
再予約アシスタント: 設計案 (ARCH-907)

フレームワーク Strands Agents (Python)、AgentCore Runtimeにデプロイ
モデル         Amazon BedrockのFM
エージェント   supervisor          -> リクエストを振り分け
              booking_agent       -> get_booking, search_flights, change_booking
              payment_agent       -> quote_fare_difference, charge_card
              comms_agent         -> send_email
ツール         既存の予約REST API + 支払いLambda -> AgentCore Gateway経由でMCPツールとして公開
メモリ         短期: 現在の会話
              長期: 座席の希望、よく使う経路 (オプトイン、12か月保持)
制御           change_bookingとcharge_cardには顧客の明示的な確認が必要
              ポリシー: エージェントが変更できるのはサインイン中の顧客自身が所有する予約のみ
              会話ごとの再予約は最大一回、請求ごとに金額上限を設定
可観測性       すべてのツール呼び出しを追跡 (実行者、操作、パラメータ、結果)
```

### 実行例

```text
顧客: 金曜日の便を土曜日の朝に変更できますか?
supervisor -> booking_agent
booking_agent: get_booking(ABC123) -> LHR-MAD Fri 18:05
booking_agent: search_flights(LHR, MAD, Sat) -> 07:40, 10:15
エージェント: 土曜日の07:40と10:15の便が見つかりました。10:15便の運賃差額は35.00です。変更しますか?
顧客: はい、10:15でお願いします。
supervisor -> payment_agent: quote_fare_difference -> 35.00, charge_card (confirmed) -> OK
supervisor -> booking_agent: change_booking(ABC123, IB3171) -> OK
supervisor -> comms_agent: send_email(new itinerary) -> OK
```

### セキュリティ責任者への回答

エージェントは与えられたツールしか呼び出せません。それらのツールはサインイン済み顧客自身の予約にスコープが限定され、変更操作には顧客の明示的な確認が必要であり、モデル外のポリシーによってそれ以外の操作はブロックされます。また、すべての呼び出しがトレースされます。推論はモデルが行いますが、許可される行動は決定論的な制御によって決まります。

:::predict 予約変更アシスタントは土曜日の便を二つと運賃差額を見つけましたが、顧客はまだ便を選択しておらず、支払いも承認していません。エージェントは次に何をすべきですか。
選択肢と金額を提示し、変更または支払いのツールを呼び出す前に、明示的な確認を待つべきです。ツールへのアクセスはログイン中の顧客の予約に限定し、ポリシー適用とトレースはモデルの外側で実施します。流暢な実行計画は顧客の承認にはなりません。
:::
```oca-lab
{
  "id": "aif21b-rebooking-approval-001",
  "type": "branch",
  "title": "予約変更を制御する",
  "start": "review-options",
  "nodes": {
    "review-options": {
      "prompt": "顧客が金曜日の便を変更したいと依頼しました。予約照会では土曜日の空席が二つ見つかり、運賃額も異なります。予約を変更する前に、アシスタントは何をすべきですか。",
      "choices": [
        {
          "label": "最も早い便を選び、今すぐ予約変更を送信する。",
          "verdict": "avoid",
          "outcome": "アシスタントが顧客の承認なしに予約を変更する。",
          "explain": "モデルは、一般的な依頼を特定の便と運賃への承認と見なしてはいけません。"
        },
        {
          "label": "利用可能な二つの便と運賃差額を提示し、顧客に選択を求める。",
          "verdict": "best",
          "outcome": "顧客は、十分な情報に基づいて選ぶために必要な事実を受け取れます。",
          "explain": "読み取り専用の検索なら、予約を変更せずに次の手順を判断できます。",
          "next": "confirm-change"
        }
      ]
    },
    "confirm-change": {
      "prompt": "顧客は10:15の便を選びましたが、提示された運賃差額はまだ承認していません。支払いツールと予約ツールを実行する前に、何をすべきですか。",
      "choices": [
        {
          "label": "便の選択を、運賃差額を請求する許可と見なす。",
          "verdict": "avoid",
          "outcome": "金額の明示的な承認がないまま請求が行われるおそれがあります。",
          "explain": "便を選んでも、別途必要な支払い手続きへの同意にはなりません。"
        },
        {
          "label": "運賃差額を正確に伝え、変更や請求を行う前に明示的な確認を待つ。",
          "verdict": "best",
          "outcome": "実行前に、承認された金額と予約変更の内容を確認できます。",
          "explain": "確認を副作用のあるツール実行の条件とし、ポリシーによって予約と請求の範囲も制限します。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **「念のため」とエージェントに広範なツールを与えること。** ツールが増えるほど攻撃対象領域が広がります。ユーザーにスコープされた最小限のツールだけを与えてください。
- **安全性をプロンプトだけに頼ること。** 指示は無視されたり操作されたりする可能性があります。制限はモデル外のコードやポリシーで強制してください。
- **MCP をモデルと混同すること。** MCP はエージェントをツールやデータへ接続するプロトコルであり、AI モデルではありません。
- **長期メモリに何でも保存すること。** 同意と保持期間ルールのもと、ユーザーに役立つ情報だけを保持してください。
- **単純なタスクに大規模なマルチエージェントチームを作ること。** 引き継ぎが増えるたびにトークン、レイテンシー、障害点が増えます。
:::

:::exam-lens 試験のポイント
- エージェントループ（計画、ツール呼び出し、観察、反復）を説明できるようにする。
- MCP と、エージェントを外部システムへ接続する上での役割を説明する。
- エージェントの短期メモリと長期メモリを比較する。
- マルチエージェントパターン（スーパーバイザー、ワークフロー、スウォーム）と使い分けを認識する。
- AWS 上でのエージェント構築における AgentCore と Strands Agents の役割を識別する。
:::

## まとめ

- エージェントは FM を使ってループ内で計画とツール呼び出しを行い、目標を達成します。
- MCP はエージェントがツールやデータソースを検出し呼び出す方法を標準化します。
- 短期メモリは現在のセッションを保持し、長期メモリはセッションをまたいで事実を保持します。
- マルチエージェントシステムは、スーパーバイザー、ワークフロー、またはスウォームのもとで専門エージェントに作業を分担させます。
- Bedrock AgentCore はメモリ、ゲートウェイ、ID、ポリシー、オブザーバビリティを備えてエージェントを運用し、Strands Agents はオープンソース SDK を提供します。
