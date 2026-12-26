---
id: ccnaauto-l-2.1
exam: ccna-auto
exam_version: v1.1
lang: ja
objective_ids:
- ccnaauto-2.1
title: APIドキュメントからRESTリクエストを構成する
summary: APIリファレンスから操作、識別子、ヘッダー、応答形式を読み取り、RESTリクエストを作ります。
scenario: An operations analyst needs a current device list for a change review. The team has API documentation for Cisco Meraki Dashboard but
  no approved script yet. The analyst must identify the exact operation, required path value, authentication header, and response format before
  writing a client.
sources:
- url: https://raw.githubusercontent.com/meraki/openapi/fb8015cc0f90d2c687af9ff0a7b2d13a672a4db6/openapi/spec3.json
  title: Meraki Dashboard API v1.77.0 OpenAPI specification
  checked: 2026-12-23
  expect:
  - /organizations/{organizationId}/devices
  - getOrganizationDevices
- url: https://documentation.meraki.com/Platform_Management/Dashboard_Administration/Operate_and_Maintain/How-Tos/How_to_Use_the_Cisco_Meraki_Dashboard_API
  title: How to use the Cisco Meraki Dashboard API
  checked: 2026-12-23
  expect:
  - 'Authorization: Bearer'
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
運用アナリストは変更レビュー用に最新の機器一覧を必要としています。チームにはCisco Meraki DashboardのAPIドキュメントがありますが、承認済みスクリプトはまだありません。クライアントを書く前に、操作、必須パス値、認証ヘッダー、応答形式を特定します。読み取り専用のリクエストで、対象組織を限定します。
:::

:::predict 変更レビュー担当者は組織88421の機器一覧を必要としています。文書化されたGETパスは /organizations/{organizationId}/devices、認証方式はBearer、応答スキーマは機器配列です。アナリストが最初に検証すべきリクエストはどれですか？
HTTPSで文書化された `Authorization: Bearer` 資格情報を使い、`GET /organizations/88421/devices` を実行します。その後、仕様に照らして返された機器配列とページングを検証します。
:::

## 知っておくこと
### APIリファレンスをリクエストの契約として読む
REST APIドキュメントには、リソース、操作、パラメーター、認証、応答の動作が記載されています。タスクに合う操作から選びます。名前が似ているだけのエンドポイントを使わないでください。HTTPメソッド、パス、必須パスパラメーター、利用可能なクエリパラメーター、必要ヘッダー、リクエストボディの規則を確認します。

`GET /organizations/:organizationId/devices` のような操作では、パスパラメーターで組織を指定します。ドキュメントのコロン表記はプレースホルダーであり、URLにそのまま書く文字列ではありません。承認済み情報源の識別子に置き換えます。APIで明記されない限り、組織表示名で代用しません。フィルターやページングに対応する場合は、文書化されたパラメーター名と値だけを使います。

メソッドは操作意図を表します。GETは表現を取得します。POSTはAPIによりデータ送信または操作呼び出しに使います。PUTやPATCHは置換と部分更新の意味が異なり、DELETEはリソースを削除します。各エンドポイントの動作や冪等性も重要なので、API固有の説明を読みます。読み取り専用のインベントリ作業に更新エンドポイントを使ってはいけません。

### リクエストを構成要素に分ける
リクエストにはメソッド、URL、ヘッダーがあり、操作によってボディも含みます。URLはベースアドレス、パス、任意のクエリパラメーターから成ります。ヘッダーはコンテンツ形式の指定や認証などのメタデータを運びます。ボディは操作で定義されるデータを送ります。GETで一覧を取得する場合、ドキュメントに明記がなければ通常JSONボディは不要です。

パスパラメーターとクエリパラメーターを区別します。組織などのパス値はリソースや範囲を識別します。クエリパラメーターは、APIで定義されている場合に結果を絞り込み、並べ替え、ページ分割します。可能ならエンコード処理をクライアントライブラリに任せます。信頼できない値を手作業で連結すると、エンコードが壊れたりリクエストの意味が変わったりすることがあります。

エンドポイントを呼び出す前に、ホストとAPIバージョンを確認します。正しいパスでもホストを誤ると別環境へ接続することがあります。ベースURL、バージョン、リソースパス、識別子は承認済みドキュメントや設定から取得します。ブラウザーのアドレスバーから、セッション情報やポータル専用経路を含むURLをコピーしないでください。

### 応答の契約も読む
APIリファレンスには、成功時の応答、エラー応答、返されるフィールドも記載されています。成功ステータスでも、アプリケーション側で応答構造を検証する必要があります。利用する前に、ボディが期待する最上位の型と必須フィールドを持つか確認します。空のリストとリクエスト失敗は区別します。

ステータスコードとヘッダーもボディと併せて使います。認証失敗、認可拒否、未検出、スロットリング、サーバーエラー、タイムアウトを個別に扱います。すべての失敗を同じ方法で再試行してはいけません。訂正すべきリクエストや権限の問題もあります。APIの指針と操作の安全性に従い、一時的エラーには再試行が適する場合があります。

ページ分割された結果では、ドキュメントにある方式を確認します。APIはカーソル、ページ番号、offset、limit、リンクヘッダーなどを使う場合があります。ある製品の方式が別製品にも適用されるとは限りません。最初のページしか読まないスクリプトは、不完全なインベントリを誤って返すことがあります。タスクで一ページだけか全結果が必要かを決めます。

| リクエスト部分 | APIリファレンスで確認すること | 機器一覧の例 |
| --- | --- | --- |
| メソッド | 読み取り、作成、更新、削除の意味 | `GET` |
| パス | リソースと必須識別子 | `/organizations/{organizationId}/devices` |
| クエリ | 文書化された絞り込みやページ制御 | 対応する値だけ追加する |
| ヘッダー | 認証とコンテンツ形式の要件 | `Authorization` 認証ヘッダー |
| ボディ | 必須フィールドとメディアタイプ | 一覧取得では通常なし |
| 応答 | ステータス、スキーマ、ページング、エラー | レポート前に一覧形式を検証する |

### 調査中も認証情報を保護する
認証ヘッダー全体、トークン、機密機器データを出力しないでください。操作名、対象環境、ステータスコード、利用可能ならリクエストID、簡潔なエラー理由を記録します。テスト用組織または匿名化フィクスチャで安全に再現できる方法を用意します。実際の認証情報をソースコードや教材例へ入れてはいけません。

## 実務での手順
Meraki APIドキュメントには、組織内の機器を取得するGET操作があります。Pythonクライアントで秘密をソースファイルの外に置き、パス値に組織識別子を渡し、利用前に応答を検証します。

```python
import os
import requests

api_key = os.environ["MERAKI_API_KEY"]
organization_id = os.environ["MERAKI_ORG_ID"]
url = f"https://api.meraki.com/api/v1/organizations/{organization_id}/devices"
headers = {"Authorization": f"Bearer {api_key}", "Accept": "application/json"}

response = requests.get(url, headers=headers, timeout=20)
response.raise_for_status()
devices = response.json()
if not isinstance(devices, list):
    raise ValueError("expected a device list")
```

このリクエストはGETと文書化されたリソースパスを使います。パス値は設定から取得し、認証情報は環境変数から取得します。`raise_for_status` により、HTTPエラーページを正常な機器一覧と誤認しません。その後、応答の最上位構造を確認します。本番コードでは各機器の必須フィールドも検証し、組織の全インベントリが必要ならAPIのページング指示に従います。

結果を変更に使う前に、組織識別子と変更チケットを照合します。スクリプトが正しいベースURLを使い、認証情報に読み取り権限があることを確認します。レビューに必要な情報だけ保存します。リストが空なら、組織と権限が正しいと確認した後に限り、有効な空の結果として記録します。

:::warning よくある誤り
- `:organizationId` のようなドキュメント上のプレースホルダーをそのまま送る。検証済み識別子に置き換えます。
- ドキュメント上のパス値をクエリに置いたり、その逆にしたりする。操作定義に従います。
- クエリ名やAPIバージョンを推測する。現在のAPIリファレンスにある名称と値を使います。
- 定義のない操作ボディを送る。メソッドとリクエストスキーマに合わせます。
- HTTP応答をすべて機器一覧として扱う。ステータスとボディの型を検証します。
- 呼び出し失敗の調査で認証ヘッダーをログに出す。安全なリクエスト情報だけ記録し、認証情報は伏せます。
:::

:::exam-lens 試験で確認すること
- API操作の説明からメソッド、パス、パス値、クエリ、ヘッダー、ボディを選ぶ。
- ドキュメント上のプレースホルダーと実際のリクエスト文字列を区別する。
- 応答スキーマやページング情報から、結果が完全で利用可能か判断する。
- すべてを同じ方法で再試行せず、エラーごとに次の対応を選ぶ。
:::

## まとめ
- APIリファレンスが操作とリクエスト項目の契約です。
- 文書化された値からメソッド、ホスト、パス、クエリ、ヘッダー、ボディを構成します。
- パスのプレースホルダーを検証済み識別子に置き換え、認証情報をソースコード外に置きます。
- 返却データを使う前にステータス、応答構造、ページングを確認します。
- 自動化が結果に作用する前に対象環境と範囲を確認します。
