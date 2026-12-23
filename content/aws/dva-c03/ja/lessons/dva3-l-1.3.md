---
id: dva3-l-1.3
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.3
- dva3-1.1
lang: ja
title: 'Amazon DynamoDBのデータモデリング: キー、パーティション、アイテム操作'
summary: テーブル、アイテムと属性、パーティションキーとソートキー、高カーディナリティのキー設計、基本的なアイテム操作、条件付き書き込み、バッチの上限について説明します。
sources:
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/HowItWorks.CoreComponents.html
  title: DynamoDB core components
  checked: 2026-12-13
  expect:
  - partition key
  - sort key
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/bp-partition-key-design.html
  title: Best practices for designing and using partition keys effectively
  checked: 2026-12-13
  expect:
  - partition key
  - uniform
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/WorkingWithItems.html
  title: Working with items and attributes
  checked: 2026-12-13
  expect:
  - getitem
  - putitem
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Expressions.ConditionExpressions.html
  title: Condition expressions
  checked: 2026-12-13
  expect:
  - condition
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html
  title: DynamoDB read and write operations
  checked: 2026-12-13
  expect:
  - batchgetitem
  - batchwriteitem
---

:::brief 不適切なパーティションキーが単一項目群へ読み取りを集中させた
ECサイトのチームは、注文データをリレーショナルデータベースからAmazon DynamoDBに移行しています。最初の設計では、「未処理の注文は常に一覧表示するから」という理由で`status`をパーティションキーにしていました。負荷テストでは、テーブルの容量には十分余裕があるにもかかわらず、想定トラフィックのごく一部でスロットリングが発生しました。原因は容量ではなく設計です。未処理の注文がすべて1つのキー値の下に集まっていたのです。この章では、DynamoDBがデータをどのように格納するかと、トラフィックが分散するようにキーを選ぶ方法を学びます。
:::

## DynamoDB のパーティションキー、ソートキー、項目操作を設計する

### テーブル、アイテム、属性

DynamoDBは、フルマネージドのNoSQLキーバリュー型およびドキュメント型データベースです。**テーブル**には**アイテム**(行)が入り、アイテムは**属性**(フィールド)の集まりです。キー以外のスキーマは柔軟で、アイテムごとに異なる属性を持てます。属性の値は、スカラー(文字列、数値、バイナリ、ブール、null)、ドキュメント(マップ、リスト)、またはセットです。属性名と値を含むアイテムの大きさは、最大400KBです。

### プライマリキー

すべてのテーブルには、各アイテムを一意に識別する**プライマリキー**が必要です。プライマリキーには2種類あります。

- **単純プライマリキー**: **パーティションキー**のみです。DynamoDBは、その値をハッシュしてアイテムが置かれる物理パーティションを選びます。
- **複合プライマリキー**: **パーティションキーとソートキーの組み合わせ**です。同じパーティションキーを持つアイテムはまとめて格納され、ソートキーの順に並びます。この組み合わせは一意でなければなりません。

キーの属性は、文字列型、数値型、またはバイナリ型のスカラーである必要があります。

### パーティションキー設計が重要な理由

DynamoDBは、パーティションキーのハッシュ値によって、データとトラフィックを複数のパーティションに分散させます。スループットは自動的に均等に共有されるわけではありません。リクエストが多くの異なるパーティションキーの値に分散されて初めて、負荷が均衡します。**高カーディナリティ**のパーティションキー(異なる値が多く、どの値もほぼ同じ頻度で使われるキー)は、均衡したアクセスを生みます。一方、**低カーディナリティ**のキーや少数の「ホット」な値では、読み取りと書き込みが1つのパーティションに集中します。そのパーティションはスロットリングされ、他のパーティションは遊んでいる状態になります。ドキュメントでは、異なる値の数が多いパーティションキーを選び、キーを均等にリクエストするよう推奨しています。

良いパーティションキーの例は、`customerId`、`orderId`、`deviceId`、`userId`です。悪い例は、`status`、`date`(全員が今日の日付に書き込む場合)、`country`(1つの国が大半を占める場合)、定数です。

どうしてもホットになるもの(たとえば今日の日付)でキーを作る必要がある場合は、**書き込みシャーディング**を使います。ランダムまたは計算された接尾辞(`2026-11-23#7`)を付けて、書き込みをN個の論理キーに分散させます。読み取りでは、N個すべてのキーを読んで結果をマージします。

### アクセスパターンを基にした設計

リレーショナルデータベースとは異なり、テーブルは**これから行う問い合わせ**から設計します。まずアクセスパターンを挙げ(「IDで注文を取得する」「顧客の注文を新しい順に一覧表示する」「注文の明細を取得する」など)、次に、スキャンを使わずに`GetItem`または`Query`で答えられるキーとインデックスを選びます。よく使われる方法は、汎用的な`PK`と`SK`による複合キーです。

| PK | SK | 属性 |
|---|---|---|
| `CUSTOMER#42` | `PROFILE` | 名前、メール |
| `CUSTOMER#42` | `ORDER#2026-11-20#9001` | 合計、ステータス |
| `CUSTOMER#42` | `ORDER#2026-11-23#9017` | 合計、ステータス |
| `ORDER#9017` | `ITEM#1` | SKU、数量 |

`PK = CUSTOMER#42`かつ`begins_with(SK, "ORDER#")`による1回の`Query`で、その顧客の注文が日付順に返されます。1つのテーブルに複数のエンティティの種類を入れることもできます(シングルテーブル方式)。アクセスパターンが単純な場合は、エンティティごとにテーブルを分けることもできます。試験では、特定の方式を暗記することではなく、パターンからキーを導き出す推論力が問われます。

### 基本的なアイテム操作

| 操作 | 役割 | 容量に関する注意 |
|---|---|---|
| `PutItem` | アイテムを作成するか、全体を置き換える | 書き込みは1KB単位に切り上げ |
| `GetItem` | プライマリキーの完全な指定で1件を読む | 読み取りは4KB単位に切り上げ |
| `UpdateItem` | 一部の属性を変更する(アイテムがなければ作成する) | 変更前と変更後のサイズのうち大きい方を使う |
| `DeleteItem` | アイテムを削除する | 削除したアイテムのサイズに基づく |
| `BatchGetItem` | 1つ以上のテーブルから最大100件 | 各アイテムを個別に数える |
| `BatchWriteItem` | 最大25件の`PutRequest`または`DeleteRequest`(更新は不可) | アトミックではなく、`UnprocessedItems`を返すことがある |
| `Query` | 1つのパーティションキーとオプションのソートキー条件に一致するアイテム | 一致するパーティションだけを読む |
| `Scan` | テーブル全体を読む | コストが高く、大きなテーブルでは避ける |

`UpdateItem`は**更新式**をサポートします。アトミックなカウンター(`SET views = views + :one`)やリストへの追加も含まれるため、値を先に読まずに変更できます。

### 条件付き書き込みと楽観的ロック

**条件式**を使うと、条件が成り立つ場合にのみ書き込みが成功します。条件が成り立たない場合、DynamoDBは`ConditionalCheckFailedException`を返しますが、書き込み容量は消費されます。典型的な使い方は次のとおりです。`attribute_not_exists(PK)`は、アイテムが新規の場合にのみ挿入します(冪等性も得られます)。また、**楽観的ロック**には**バージョン属性**を使います。`ConditionExpression: version = :expected`を付けて`SET version = :new`を実行します。別の書き込み処理が先に更新していた場合、条件が失敗するので、再読み取りして再試行します。同じレコードを2人が編集しても、黙って上書きされることはありません。

### シリアライズ

低レベルAPIでは、値に型の記述子が付きます(`{"N": "5"}`、`{"S": "abc"}`)。SDKのドキュメントインターフェイスとリソースインターフェイス(boto3の`resource`、JavaScriptの`DynamoDBDocumentClient`、Javaのenhanced client)は、ネイティブの型を自動で変換します。精度を保つため、数値は文字列として送られます。Pythonのboto3は`Decimal`を返すので、変換するまでは結果に対する`json.dumps`が失敗します。オブジェクトを格納するには、マップにシリアライズするか、その内部を検索しない場合に限り、1つの属性にJSON文字列または圧縮したバイナリとして格納します。

**アイテムのサイズを無視すること。** 400KBを超えるアイテムは拒否されます。大きなBLOBはS3に保存し、DynamoDBにはそのポインターを残してください。

## アクセスパターン主導のキーで均等分散を実現する

注文テーブルを修正します。パターンは「注文を取得する」「顧客の注文を新しい順に一覧表示する」「倉庫向けの未処理注文を一覧表示する」です。

```bash
aws dynamodb create-table \
  --table-name Orders \
  --attribute-definitions AttributeName=customerId,AttributeType=S \
                          AttributeName=orderKey,AttributeType=S \
  --key-schema AttributeName=customerId,KeyType=HASH \
               AttributeName=orderKey,KeyType=RANGE \
  --billing-mode PAY_PER_REQUEST
```

SDKを使った書き込みと読み取りは次のとおりです。

```python
import boto3
from boto3.dynamodb.conditions import Key

t = boto3.resource("dynamodb").Table("Orders")

# insert only if it does not exist yet (idempotent create)
t.put_item(
    Item={"customerId": "42", "orderKey": "2026-11-23#9017",
          "total": 1999, "status": "OPEN", "version": 1},
    ConditionExpression="attribute_not_exists(customerId)",
)

# newest orders first for one customer
resp = t.query(
    KeyConditionExpression=Key("customerId").eq("42") & Key("orderKey").begins_with("2026-"),
    ScanIndexForward=False,
    Limit=20,
)

# optimistic locking: change status only if the version is still 1
t.update_item(
    Key={"customerId": "42", "orderKey": "2026-11-23#9017"},
    UpdateExpression="SET #s = :s, version = version + :one",
    ConditionExpression="version = :v",
    ExpressionAttributeNames={"#s": "status"},      # status is a reserved word
    ExpressionAttributeValues={":s": "SHIPPED", ":v": 1, ":one": 1},
)
```

`ExpressionAttributeNames`に注目してください。DynamoDBには予約語(`status`、`name`、`size`など多数)があり、`#`で始まるプレースホルダーに置き換えなければなりません。置き換えないと、呼び出しは検証エラーで失敗します。

これで`customerId`がパーティションキーになりました。すべての顧客の注文は、複数のパーティションに分散されます。「倉庫向けの未処理注文を一覧表示する」には別のキーが必要です。次の章では、ベーステーブルのパーティションキーに`status`を入れるのではなく、**グローバルセカンダリインデックス**を使ってこれを解決します。

:::predict テーブル作成前に実際のクエリパターンから DynamoDB キーを設計すべきなのはなぜですか。
DynamoDB は主キーとセカンダリインデックスのみ索引化するため、アクセスパターンに合わせることで高コストな Scan を避けられます。
:::

:::warning status のような低カーディナリティ値をパーティションキーにしない
- **低カーディナリティのパーティションキー**(`status`、`type`、日付)。ホットなパーティションが生まれ、全体の負荷が低くてもスロットリングされます。
- **SQLの感覚で設計してスキャンを使うこと。** アクセスパターンに`Scan`が必要なら、キーを変えるかインデックスを追加してください。
- **式で予約語を使うこと。** `ExpressionAttributeNames`を使ってください。
- **`BatchWriteItem`がアトミックではないことを忘れること。** `UnprocessedItems`は、バックオフを使って再試行してください。
- **更新するつもりで`PutItem`を使うこと。** アイテム全体を置き換えるため、他の属性が消えます。
- **浮動小数点数と`Decimal`。** DynamoDBの数値は10進数です。JSONに変換する際は変換が必要です。お金を扱う場合は、2進の浮動小数点数を避け、セント単位の整数で格納してください。
:::

:::exam-lens GetItem、PutItem、UpdateItem、ConditionExpression を区別する
- アクセスパターンの一覧からパーティションキーとソートキーを選び、ホットキーになる設計を見分けられるようにします。
- プライマリキーの種類とアイテムサイズの上限を知っておきます。
- 冪等性と楽観的ロックのために条件付き書き込みを使い、`ConditionalCheckFailedException`を見分けられるようにします。
- 適切な操作を選べるようにします。完全なキーには`GetItem`、1つのパーティションには`Query`、バッチには`BatchGetItem`と`BatchWriteItem`です。
- SDKのドキュメントインターフェイスによるシリアライズと、予約語を理解します。

重要なポイント:

- DynamoDBのテーブルにはプライマリキーが必要です。パーティションキーだけの場合と、パーティションキーとソートキーの組み合わせの場合があります。
- スループットが均衡するのは、リクエストが多くのパーティションキーの値に分散されたときだけです。高カーディナリティのキーを選んでください。
- アクセスパターンから設計してください。パーティションに対して`Query`を使い、`Scan`は使わないようにします。
- 条件式を使うと、冪等な挿入と楽観的ロックが実現できます。
- バッチ呼び出しはアトミックではなく、未処理のアイテムを返すことがあります。
:::
