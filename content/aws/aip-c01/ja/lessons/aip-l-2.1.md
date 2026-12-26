---
id: aip-l-2.1
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.1
lang: ja
title: Amazon Bedrock Agents によるタスクのオーケストレーション、アクショングループ、ユーザー入力
summary: Amazon Bedrock Agents のビルド時スキーマ、実行時の前処理とオーケストレーションループ、ナレッジベースとの統合、制御の返却（Return of Control）、ユーザー入力の収集について解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents.html
  title: Automate tasks in your application using AI agents
  checked: 2026-12-06
  expect:
  - Amazon Bedrock Agents Classic
  - At least one action group
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-how.html
  title: How Amazon Bedrock Agents works
  checked: 2026-12-06
  expect:
  - OpenAPI schema
  - returns control
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-action-create.html
  title: Use action groups to define actions for your agent to perform
  checked: 2026-12-06
  expect:
  - Define actions in the action group
  - Handle fulfillment of the action
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-user-input.html
  title: Configure agent to request information from user to increase accuracy of function prediction
  checked: 2026-12-06
  expect:
  - request more information
  - builtin ActionGroup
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
ある宿泊業の企業は、既存の Amazon Bedrock Agents Classic アシスタントを運用しています。このアシスタントを使うと、宿泊客はホテル予約の作成、照会、キャンセルができ、社内の運営マニュアルに基づいてポリシーの質問にも答えます。QA テストの中で、エンジニアは 2 つの重大な問題に直面しました。1 つ目は、宿泊客がチェックイン日を指定せずに部屋の予約を依頼すると、基盤モデルがデフォルトの日付を作り出し、それでも予約 API を呼び出してしまうことです。2 つ目は、セキュリティチームがエージェントの Lambda 実行ロールに規制対象の決済マイクロサービスへの直接書き込み権限を与えることを禁じていることです。そのため、パラメータを確認した後の最後の API 呼び出しは、呼び出し元の Web バックエンドが自ら実行しなければなりません。あなたは、エージェントのビルド時と実行時のアーキテクチャがどのように動作するかを説明し、ユーザー入力の収集でパラメータのハルシネーションを防ぎ、制限された決済アクションには制御の返却を使う必要があります。
:::

## 押さえておくべきこと

### Amazon Bedrock Agents Classic の提供状況とコアアーキテクチャ

まず、ドキュメントに基づくサービスの現在の提供状況を確認します。Amazon Bedrock Agents（現在は **Amazon Bedrock Agents Classic**）の新規登録は受け付けていませんが、既存のユーザーは引き続き利用できます。コードで定義する新しいエージェントについては、AWS は Amazon Bedrock AgentCore 上の Strands Agents SDK を推奨しています。既存のデプロイを維持し、Bedrock のマネージドなオーケストレーションモデルを理解するためには、Agents Classic の動作を把握しておくことが依然として不可欠です。

Amazon Bedrock Agents は、基盤モデル（FM）、ナレッジベース、企業の API、ユーザーとの会話の相互作用を調整することで、複数ステップのタスクを自動化します。API オペレーションは 2 つのグループに分かれます。エージェントを定義して準備する**ビルド時 API オペレーション**と、タスクを実行する**実行時 API オペレーション**（`InvokeAgent`）です。

ビルド時に、エージェントは次の要素を組み合わせます。

- **基盤モデル。** ユーザー入力の解釈、根拠の生成、アクションの選択、応答の作成のために呼び出されます。
- **指示（Instructions）。** エージェントが何をすべきかを定義する、平易な言葉のルールです。
- **アクショングループまたはナレッジベース（少なくとも 1 つが必要）。** アクショングループは実行可能なタスクを定義します。関連付けられたナレッジベースは、検索拡張型の応答とオーケストレーションの文脈に使われる非公開データを提供します。
- **プロンプトテンプレート。** 前処理、オーケストレーション、ナレッジベースの応答生成、後処理を制御する 4 つのデフォルトのベースプロンプトテンプレートがあります。これらの高度なプロンプトテンプレートは、少数例（few-shot）や Lambda 出力パーサーを追加するなどしてカスタマイズできます。トラブルシューティングの際には、任意のステップを無効にすることもできます。

設定が完了したら、エージェントを**準備（prepare）**します。これにより、指示、スキーマ、ナレッジベース、セキュリティ設定がパッケージ化され、`TSTALIASID` テストエイリアスを使ってテストできるようになります。本番環境では、バージョンを発行し、そのバージョンに**エイリアス**を向けることで、アプリケーションが安定したエンドポイントを呼び出せるようにします。

### アクショングループ：スキーマ、Lambda によるフルフィルメント、制御の返却

**アクショングループ**は、エージェントが実行できる操作を定義します。たとえば、`CreateBooking`、`GetBooking`、`CancelBooking` を含む `BookHotel` グループがそれにあたります。アクショングループの構築には 2 つの判断が必要です。パラメータをどのように定義するか、そしてフルフィルメント（実行）をどのように処理するかです。

エージェントがユーザーから収集しなければならないパラメータを定義するには、アクショングループごとに 2 種類のスキーマ形式から 1 つを選びます。

- **OpenAPI スキーマ。** エージェントが呼び出す REST スタイルの API オペレーション、パス、必須パラメータを定義します。
- **関数詳細スキーマ（Function detail schema）。** 完全な OpenAPI ドキュメントを使わず、関数名とパラメータを直接定義します。パラメータがさらなるオーケストレーションやカスタムのアプリケーション処理に渡される場合に適しています。

オーケストレーション中にエージェントがアクションとそのパラメータを特定した後のフルフィルメントを処理するには、2 つの実行パターンから選択します。

| フルフィルメントの選択肢 | 実行される場所 | 使用するタイミング |
|---|---|---|
| AWS Lambda エグゼキューター | マネージド Lambda 関数が API オペレーションとパラメータを受け取り、API または関数の出力を返す | エージェントのサービスロールが Lambda を直接呼び出せる、自動化されたバックエンド連携 |
| 制御の返却（Return of control） | エージェントが特定したオペレーションとパラメータを `InvokeAgent` のレスポンスで返す | 規制対象の呼び出し、クライアント側の状態更新、または呼び出し元のアプリケーションがアクションを承認または実行しなければならないワークフロー |

制御の返却は、ホスピタリティ企業の決済に関する制限をきれいに解決します。エージェントは引き続きオーケストレーションを通じてパラメータを抽出・検証しますが、Lambda 関数を直接呼び出す代わりに、制御を Web バックエンドに戻します。

### 実行時のオーケストレーションループとトレース

**`InvokeAgent`** を呼び出すと実行時のシーケンスが開始されます。また、セッションストアを通じて、ターンをまたいで会話履歴が自動的に保持されます。

1. **前処理。** 前処理プロンプトテンプレートを使って、ユーザー入力を文脈化し、分類し、必要に応じて検証します。
2. **オーケストレーションループ。** プロンプトストアから拡張プロンプトを、セッションストアから会話履歴を取得し、次のステップを説明する**根拠（rationale）**を生成するよう基盤モデルを呼び出します。基盤モデルは、アクショングループ内のアクションを呼び出すか、関連するナレッジベースに照会するか（ナレッジベースの応答生成）、必要なパラメータが不足している場合はユーザーに再度問い合わせるかを予測します。アクションの呼び出しやナレッジベースへの照会は**観察（observation）**を生み、それが次の基盤モデルの反復のためにベースプロンプトを拡張します。このループは、エージェントが最終回答を生成するか、さらなるユーザー入力が必要になるまで繰り返されます。
3. **後処理。** ユーザーに返される最終応答の形式を整えます。このステップはデフォルトでオフになっており、厳密な最終フォーマットが必要な場合に有効化またはカスタマイズできます。

予期しないアクションの選択をデバッグするには、実行時に**トレース**を有効にします。トレースには、エージェントのステップごとの根拠、予測されたアクション、ナレッジベースへの照会、観察、基盤モデルに送信された完全なプロンプト、基盤モデルと API の生の応答が表示されます。

### ユーザー入力によるパラメータのハルシネーションの防止

デフォルトでは、ユーザーがアクショングループまたは API スキーマで定義されたパラメータを省略すると、エージェントはデフォルト値を代入したり、基盤モデルにパラメータ値のハルシネーションを許したりして、リクエストを完了させることがあります。その結果、関数の予測が不正確になり、無効な API 呼び出しが発生します。

モデルが不足しているフィールドを推測するのを防ぐには、コンソール、API、または AWS SDK を通じて**ユーザー入力（User input）**を有効にします。ユーザー入力は、エージェントに追加する**組み込みの builtin ActionGroup** として実装されます。有効にすると、エージェントはオーケストレーション中に必須パラメータの不足を検出し、アクショングループの Lambda を呼び出す前、または制御を返す前に、ユーザーにその値の入力を求めます。

## 実際の仕組み

シナリオにあるホスピタリティ企業の `BookHotel` アクショングループを設定するため、チームは `CreateBooking`、`GetBooking`、`CancelBooking` を記述する OpenAPI 3.0 スキーマを定義します。各パラメータには明示的な説明と `required` フラグを付けます。これにより、フルフィルメント（Lambda または制御の返却）の前に、オーケストレーションモデルが宿泊客から収集すべきフィールドを把握できます。

```json
{
  "openapi": "3.0.0",
  "info": {
    "title": "BookHotel API",
    "version": "1.0.0",
    "description": "Action group operations for hotel reservations."
  },
  "paths": {
    "/CreateBooking": {
      "post": {
        "summary": "CreateBooking",
        "description": "Helps users book a hotel room after collecting check-in date and guest name.",
        "operationId": "CreateBooking",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "required": ["guestName", "checkInDate", "nights"],
                "properties": {
                  "guestName": {
                    "type": "string",
                    "description": "Full name of the guest"
                  },
                  "checkInDate": {
                    "type": "string",
                    "description": "Check-in date in YYYY-MM-DD format"
                  },
                  "nights": {
                    "type": "integer",
                    "description": "Number of nights for the stay"
                  }
                }
              }
            }
          }
        },
        "responses": {
          "200": {
            "description": "Booking confirmation returned"
          }
        }
      }
    },
    "/GetBooking": {
      "get": {
        "summary": "GetBooking",
        "description": "Helps users get information about a hotel they booked.",
        "operationId": "GetBooking",
        "parameters": [
          {
            "name": "bookingId",
            "in": "query",
            "required": true,
            "schema": {
              "type": "string"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "Booking details returned"
          }
        }
      }
    },
    "/CancelBooking": {
      "post": {
        "summary": "CancelBooking",
        "description": "Helps users cancel a booking.",
        "operationId": "CancelBooking",
        "parameters": [
          {
            "name": "bookingId",
            "in": "query",
            "required": true,
            "schema": {
              "type": "string"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "Booking cancellation status"
          }
        }
      }
    }
  }
}
```

続いて、チームは組み込みの User input `ActionGroup` を付加します。これにより、`checkInDate` や `nights` の値が不足している場合、モデルが推測するのではなく、ユーザーへの確認質問が発せられます。キャンセルのルールについてはポリシーのナレッジベースを関連付け、エージェントを準備します。そのうえで、トレースを有効にした状態で `TSTALIASID` を使い、オーケストレーションの根拠と観察を検証してから、本番用のバージョンとエイリアスを発行します。

:::predict ホテルの宿泊客が予約を依頼しましたが、チェックイン日を伝えていません。認可後に支払い API を呼び出すのはウェブバックエンドである必要がありますが、エージェントトレースには推測した日付が示されています。チームは何を変更すべきですか？
アクションスキーマでチェックイン日を必須にし、組み込みの User input アクショングループを有効にして、支払いアクションを return of control に設定します。必須フィールドがあると、オーケストレーションで明確な確認条件を使えます。User input によって、モデルが日付を作り出す代わりに宿泊客へ不足情報を尋ねます。Return of control では、特定された操作とパラメーターがウェブバックエンドに渡されます。そこでアプリケーションは独自のポリシーに従って支払い呼び出しを認可し、実行できます。トレースを有効にして `TSTALIASID` で準備済みのエージェントをテストし、日付がない場合に質問が行われ、バックエンドの確認前に支払い操作が呼び出されないことを確認します。その後、承認済みバージョンを公開し、本番 alias をそのバージョンに向けます。
:::

:::warning よくある落とし穴
- **必須パラメータを持つアクショングループで User input を無効のままにすること。** 組み込みの User input アクショングループがないと、基盤モデルは API 呼び出しを完了させるために既定値を想定したり、不足しているパラメータ値をハルシネーションしたりすることがあります。
- **スキーマや指示を編集した後にエージェントの準備を忘れること。** ビルド時の変更は、更新された設定をパッケージ化するためにエージェントを準備するまで、実行時のテストに反映されません。
- **後処理が自動的に実行されると想定すること。** 後処理はデフォルトでオフになっています。追加の整形パスが必要な場合にのみ有効化するか、そのベースプロンプトテンプレートをカスタマイズしてください。
- **トラブルシューティング中に実行時のトレースを省略すること。** エージェントが誤ったアクションを選んだ理由を推測すると時間を浪費します。トレースを有効にすると、各ステップでの正確な根拠、基盤モデルへの完全なプロンプト、ナレッジベースへの照会、観察が明らかになります。
- **新しい AWS アカウントで Agents Classic を利用できると想定すること。** Amazon Bedrock Agents Classic の新規登録は受け付けていません。新しいコードで定義するエージェントは、Amazon Bedrock AgentCore 上の Strands Agents SDK を使います。
:::

:::exam-lens 試験のポイント
- `InvokeAgent` が引き起こす 3 つの実行時フェーズ（前処理、根拠と観察を生成する反復的なオーケストレーション、デフォルトでオフのオプションの後処理）を理解する。
- アクショングループのスキーマの 2 つの選択肢（OpenAPI スキーマと関数詳細スキーマ）と、フルフィルメントの 2 つの選択肢（Lambda 関数による実行と、`InvokeAgent` レスポンスでの制御の返却）を区別する。
- 必須フィールドが不足しているときにユーザーに尋ねることで、基盤モデルによるパラメータのハルシネーションを組み込みの User input `ActionGroup` が防ぐ仕組みを理解する。
- ビルド時のワークフローを理解する。基盤モデル、指示、少なくとも 1 つのアクショングループまたはナレッジベースを設定し、必要に応じて 4 つのベースプロンプトテンプレートをカスタマイズし、エージェントを準備し、トレースを有効にして `TSTALIASID` でテストし、バージョンとエイリアスでデプロイする。
:::

## まとめ

- Amazon Bedrock Agents Classic は、ビルド時の設定と `InvokeAgent` による実行時処理にわたって、基盤モデル、アクショングループ、ナレッジベース、会話履歴を調整します。
- アクショングループは、OpenAPI または関数詳細スキーマを通じて必要なユーザーパラメータを定義し、Lambda 関数または制御の返却によってアクションを実行します。
- オーケストレーション中、基盤モデルは根拠を生成し、アクションを呼び出すかナレッジベースに照会し、観察をプロンプトループにフィードバックして完了まで繰り返します。
- 組み込みの User input `ActionGroup` を有効にすると、不足している入力をユーザーに求めることで、パラメータのハルシネーションを防ぎます。
- 実行時トレースは、プロンプト、根拠、API 応答、ナレッジベースの結果を明らかにします。`TSTALIASID`、バージョン、エイリアスは、テストと本番のトラフィックを分離します。
