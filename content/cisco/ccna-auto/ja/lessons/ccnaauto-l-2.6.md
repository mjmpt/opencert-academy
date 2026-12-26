---
id: ccnaauto-l-2.6
exam: ccna-auto
exam_version: v1.1
lang: ja
objective_ids:
- ccnaauto-2.6
title: HTTP応答のステータス、ヘッダー、ボディを解釈する
summary: HTTP応答の各部分を読み、データ、非同期タスク、空の結果、エラーを見分けます。
scenario: An automation script receives a response that has a successful status but does not contain the device data it expected. The operator
  must inspect the full HTTP response to determine whether the API returned an empty result, an asynchronous task reference, an unexpected media
  type, or a structured error.
sources:
- url: https://developer.cisco.com/docs/catalyst-center/2-3-7-5/api-quick-start/
  title: API Quick Start, Cisco Catalyst Center
  checked: 2026-12-19
  expect:
  - task-based response architecture
  - GET requests are in JSON format
- url: https://www.rfc-editor.org/rfc/rfc9112.html
  title: RFC 9112, HTTP/1.1 message syntax
  checked: 2026-12-19
  expect:
  - status-line
  - response to a HEAD request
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
自動化スクリプトは成功ステータスの応答を受け取ったものの、期待した機器データがありません。オペレーターは完全なHTTP応答を確認し、空の結果、非同期タスク参照、予期しないメディアタイプ、構造化エラーのどれかを判断します。ステータスコードだけでは、クライアントの次の処理は決められません。
:::

:::predict Catalyst Centerの変更呼び出しがHTTP 202とタスク識別子を含むJSONを返しましたが、最終的な機器状態は含まれていません。クライアントは次に何をしますか？
202を処理が受理された状態として扱い、文書化されたタスク識別子を取り出します。タスクリソースを最終状態になるまで確認してから、変更完了を報告します。
:::

## 知っておくこと
### HTTP/1.1の応答はステータス行、ヘッダー、任意のボディから成る
HTTP/1.1の応答は、プロトコルバージョンとステータスコードを含むステータス行で始まります。その後に応答ヘッダーが続き、ヘッダーとメッセージボディは空行で区切られます。操作とステータスに応じ、ボディにはJSON、XML、テキスト、バイナリ、または何も含まれない場合があります。

ステータス行は、サーバーが成功、リダイレクト、クライアントエラー、サーバーエラーのどれを示したかを大まかに表します。結果の全容ではありません。ヘッダーとボディが文脈を補います。ボディ解析に失敗しても、ステータスと関連ヘッダーを保持してください。操作結果を理解する手掛かりになることがあります。

たとえばHTTPクライアントはステータスコード200と、`response` フィールドを持つJSONオブジェクトを受け取ることがあります。`response` の値は機器配列かもしれません。配列が空なら、要求は成功したが機器に一致しなかった可能性があります。転送失敗と扱わず、スキーマと検索範囲を確認します。

### ヘッダーは表現形式と処理状況を示す
`Content-Type` 応答ヘッダーは、JSONなどボディのメディアタイプを示し、デコード方法の判断に使えます。JSON形式か確認せずJSON解析してはいけません。204応答にはボディがありません。エラーがプレーンテキスト、プロキシのHTML、JSONエラーオブジェクトで返る場合があります。応答契約に従ってデコードし、解析失敗はHTTPステータスエラーと分けて扱います。

ボディを含む通常のGET応答では、`Content-Length` はボディのバイト数を示します。HEAD応答では同じ値を返すことがありますが、ボディは送信しません。`Location` ヘッダーは作成したリソースや非同期タスクの場所を示す場合があります。他のヘッダーにリクエストID、レート制限、再試行時刻が含まれることもあります。HTTPのヘッダー名は大文字小文字を区別しませんが、ライブラリの表示方法は異なる場合があります。文書化された名前を使い、表示順に依存しないでください。

予期しない中継機器がヘッダーに表れる場合があります。API要求にHTMLログインページやプロキシメッセージが返り、メディアタイプも違うなら、目的のAPIではなくゲートウェイや認証層に届いた可能性があります。安全な診断ヘッダーを保存し、ホスト、TLS証明書、プロキシ経路を想定環境と比較します。

### ボディには操作データや診断詳細が入る
ボディは要求したリソース、要約オブジェクト、エラーメッセージ、タスク参照を含む場合があります。API応答スキーマを確認します。JSONの最上位オブジェクトが、`response`、`data`、その他のフィールドに値を含む場合があります。製品をまたいでフィールド名が共通とは限りません。

エラーでは、どのパラメーターが無効か、タスクがなぜ失敗したか説明されることがあります。非同期操作では、直後のボディが最終結果ではなく識別子と状態を含む場合があります。Catalyst CenterはPUT、POST、DELETEにタスクベースの応答方式を文書化しています。変更を完了と報告する前に、文書化されたtask URLや識別子を使って最終状態を調べます。

空ボディにも意味があります。DELETE成功の期待結果である場合や、表現を返さない操作の場合があります。期待された空ボディと、応答の切り詰め、プロキシエラー、解析バグを区別するために、ステータス、ヘッダー、メソッド、操作ドキュメントを確認します。

| 応答部分 | 分かること | 診断での利用例 |
| --- | --- | --- |
| ステータス行 | プロトコルと大まかな結果分類 | 成功、クライアントエラー、サーバーエラーを分ける |
| `Content-Type` | ボディの解釈方法 | HTMLや空データをJSON解析しない |
| `Location` またはタスクヘッダー | リソースや非同期タスクの確認先 | 作成やタスク処理を追跡する |
| リクエストまたはレート系ヘッダー | 相関や再試行の情報 | リクエストIDを伝える、再試行指示に従う |
| ボディ | リソースデータ、処理状態、エラー詳細 | スキーマを検証し、具体的な結果を読む |

### 各部分を組み合わせて読む
POSTが202、タスク識別子を含むJSONボディ、タスクURLを含むヘッダーを返したとします。正しい解釈は、要求が受理され、クライアントがタスクエンドポイントを確認すべきということです。この段階で機器設定変更完了と報告するのは早すぎます。タスクが失敗を返したら、そのエラーを記録し、停止するか文書化された復旧方法に従います。

GETが200とJSON配列を返したら、項目とページング情報を検証します。200でもボディがHTMLなら、応答経路とメディアタイプを調べます。204ならJSON解析しません。4xxまたは5xxでは、文書化されたエラーボディを読み、ステータスとリクエストIDを診断に使います。

## 実務での手順
クライアントライブラリで応答の各部分を確認してからボディの解析方法を決めます。

```python
response = requests.get(url, headers=headers, timeout=20)
status = response.status_code
content_type = response.headers.get("Content-Type", "")
request_id = response.headers.get("X-Request-ID")

if status == 204:
    result = None
elif "application/json" in content_type:
    result = response.json()
else:
    result = response.text

if status >= 400:
    raise RuntimeError(f"API failed with status {status}, request {request_id}")
```

本番コードでは実APIのヘッダー名とスキーマを使います。クライアントが自動でリダイレクトを追う場合は動作を確認し、機密ボディをログに出しません。タスクベース操作では、文書化された識別子を取り出し、契約に沿ってタスクリソースを確認します。通常の機器一覧GETでは、想定コレクションとページング完了を確認します。

```oca-lab
{
  "id": "ccnaauto-2-6-response-inspection",
  "type": "branch",
  "title": "HTTP応答全体を確認する",
  "start": "ccnaauto-2-6-response-inspection-start",
  "nodes": {
    "ccnaauto-2-6-response-inspection-start": {
      "prompt": "APIクライアントは成功を報告しましたが、機器データが見つかりません。記録された応答はHTTP 200、Content-Typeはapplication/jsonで、JSONボディにタスク識別子が含まれています。",
      "choices": [
        {
          "label": "ステータスが200なので、機器一覧は空だと判断する。",
          "verdict": "avoid",
          "outcome": "この対応は避ける",
          "explain": "タスク識別子が示すとおり、文書化された操作仕様に従ってボディを解釈する必要があります。"
        },
        {
          "label": "文書化されたタスク参照を読み取り、状態リソースを確認する。",
          "verdict": "best",
          "outcome": "次に取る最善の手順",
          "explain": "応答ボディは非同期処理を示しています。機器データが存在しないと判断する前に、その参照先を確認します。",
          "next": "ccnaauto-2-6-response-inspection-followup"
        }
      ]
    },
    "ccnaauto-2-6-response-inspection-followup": {
      "prompt": "後続の応答はステータス204で、ボディがありません。この情報に合う解析方法はどれですか？",
      "choices": [
        {
          "label": "JSONデコーダーを実行し、解析エラーをAPI障害として扱う。",
          "verdict": "avoid",
          "outcome": "この対応は避ける",
          "explain": "204応答にはデコードする内容がありません。パーサーエラーはクライアント側の処理不備を示します。"
        },
        {
          "label": "ボディなしの応答として処理し、JSONデコードを省略する。",
          "verdict": "best",
          "outcome": "次に取る最善の手順",
          "explain": "ステータスと空のボディは一致しています。JSONを解析せず、エンドポイント仕様に沿って処理を続けます。"
        }
      ]
    }
  }
}
```

:::warning よくある誤り
- ステータスだけ見て、ボディ中のタスク識別子やエラー詳細を無視する。
- `Content-Type` やボディの有無を確認せず、すべてJSONとして解析する。
- 空の200コレクションを転送失敗と考える。フィルターと範囲を調べます。
- 202を処理完了と扱う。最終状態までタスクを確認します。
- 診断や安全な再試行に役立つリクエストIDや再試行ヘッダーを無視する。
- 認証情報、個人情報、機密設定を含むボディ全体をログに出す。
:::

:::exam-lens 試験で確認すること
- 応答例からステータス行、ヘッダー、ボディを特定する。
- コンテンツ形式とステータスで、解析方法とボディの有無を判断する。
- 通常のリソースボディ、空の成功、非同期タスク、エラーペイロードを区別する。
- ステータス、ヘッダー、ボディを組み合わせて次の動作を決める。
:::

## まとめ
- ステータス行が大まかな結果を示し、ヘッダーとボディが文脈や操作データを提供します。
- ボディのデコード前に `Content-Type` とAPIスキーマを確認します。
- タスク参照は最終完了の別確認が必要です。
- 操作によって空の結果や空ボディが有効な場合があります。
- 機密情報を保護しながら、安全なリクエストIDとエラー情報を保持します。
