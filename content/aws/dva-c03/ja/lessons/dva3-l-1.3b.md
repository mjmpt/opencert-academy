---
id: dva3-l-1.3b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.3
lang: ja
title: DynamoDBのインデックス、QueryとScanの違い、読み取りの整合性
summary: グローバルセカンダリインデックスとローカルセカンダリインデックス、プロジェクション、QueryとScanの動作、ページネーションとフィルター、強い整合性と結果整合性の読み取りについて説明します。
sources:
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/GSI.html
  title: Global secondary indexes
  checked: 2026-12-13
  expect:
  - global secondary index
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/LSI.html
  title: Local secondary indexes
  checked: 2026-12-13
  expect:
  - local secondary index
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Query.html
  title: Querying tables in DynamoDB
  checked: 2026-12-13
  expect:
  - query
  - key condition
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Scan.html
  title: Scanning tables in DynamoDB
  checked: 2026-12-13
  expect:
  - scan
  - filter
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/HowItWorks.ReadConsistency.html
  title: DynamoDB read consistency
  checked: 2026-12-13
  expect:
  - strongly consistent
  - eventually consistent
---

:::brief 管理画面の遅い検索が高コストな DynamoDB Scan に依存している
前の章の注文テーブルは、`customerId`と`orderKey`をキーにしています。ここで倉庫チームは「`OPEN`ステータスのすべての注文を古い順に」を求めており、カスタマーサービスは「その顧客の注文を合計金額順に」を求めています。ある開発者は、フィルター付きの夜間`Scan`を提案しました。テーブルには8,000万件のアイテムがあるため、そのスキャンはすべてを読み、非常に高くつき、遅くなります。この章では、セカンダリインデックスと`Query`を使い、フィルターではスキャンが安くならない理由を説明します。また、ユーザーが住所を更新した直後にしばらく古い住所が表示されるというバグ報告も扱います。
:::

## LSI、GSI、Query と Scan、読み込み整合性を比較する

### QueryとScan

- **`Query`** は**パーティションキーの値**を使ってアイテムを探します(等価条件が必須です)。必要に応じてソートキーの条件(`=`、`<`、`>`、`between`、`begins_with`)も指定できます。読み取るのはそのパーティションの一致する範囲だけなので、コストは返されるデータ量に応じて決まります。結果はソートキーの順に並びます。既定は昇順で、`ScanIndexForward=false`を指定すると降順になります。
- **`Scan`** は、テーブルまたはインデックスの**すべてのアイテム**を読み、その後で必要に応じてフィルターをかけます。読み取りの方法としては最も高くつきます。小さなテーブル、一度きりのジョブ、エクスポートなら許容できます。**並列スキャン**(`Segment`と`TotalSegments`)を使うと、作業を複数のワーカーに分割できます。

**フィルター式**(`Query`または`Scan`で使う)は、アイテムを読んだ**後に**適用されます。読み取られたすべてのアイテムの読み取り容量は消費されます。フィルターが減らすのは、返される結果だけです。フィルターは適切なキーの代わりにはなりません。

どちらの操作も、1回の呼び出しで返すデータは最大**1MB**です。上限に達すると、レスポンスに`LastEvaluatedKey`が含まれます。続きを取得するには、次の呼び出しで`ExclusiveStartKey`としてそれを渡します。これを無視するループは、不完全なデータを返します。`Limit`は、合計ではなく1ページあたりに評価されるアイテムの数を制限します。`ProjectionExpression`は、指定した属性だけを返します。これによって帯域幅は節約されますが、読み取り容量は減りません。

### グローバルセカンダリインデックス(GSI)

**GSI**は、ベーステーブルとは**異なるパーティションキーと、必要に応じてソートキー**を持つインデックスです。これにより、他の属性で問い合わせられるようになります。覚えておくべき点は次のとおりです。

- GSIは独自のキースキーマを持ち、(プロビジョニングモードでは)**独自のプロビジョニング済みスループット**を持ちます。いつでも追加や削除ができます。
- テーブルは既定で最大**20**個のGSIを持てます。
- GSIの読み取りは**結果整合性のみ**です。GSIに対して強い整合性を要求することはできません。
- ベーステーブルへの書き込みは、非同期でGSIにコピーされます。GSIが追いつけない場合(書き込み容量が足りない場合)、**ベーステーブルの書き込みをスロットリングします**。GSIの書き込み容量は慎重に設定してください。
- GSIのキーは一意である必要はありません。
- **スパースインデックス**: インデックスのキー属性を持つアイテムだけがインデックスに現れます。「未処理」の注文にだけ属性を付け、注文が完了したときにその属性を削除すると、未処理の注文だけを含む小さなインデックスになります。これが倉庫チームの問いへの答えです。

### ローカルセカンダリインデックス(LSI)

**LSI**は、テーブルと**同じパーティションキーと、異なるソートキー**を持ちます。覚えておくべき点は次のとおりです。

- **テーブルを作成するときに**作成する必要があります。後から追加することはできません。
- テーブルは最大**5**個のLSIを持てます。
- ベーステーブルとスループットを共有します。
- **強い整合性**の読み取りをサポートします。
- アイテムコレクション(1つのパーティションキー値を持つすべてのアイテム)のサイズを10GBに制限します。

1つのパーティションキーの中で別のソート順が必要で、強い整合性も必要な場合、かつ設計時にそれが分かっていた場合にLSIを使います。それ以外の場合は、GSIの方が柔軟です。

### プロジェクション

各インデックスについて、どの属性をインデックスにコピーするかを選びます。

| プロジェクション | コピーする内容 | トレードオフ |
|---|---|---|
| `KEYS_ONLY` | インデックスとテーブルのキー | 最も小さく安価ですが、他の属性には2回目の`GetItem`が必要 |
| `INCLUDE` | キーと指定した属性 | 中間 |
| `ALL` | すべての属性 | 最も大きく、読み取りは最も速いが、ストレージと書き込み容量のコストが高い |

クエリがプロジェクションされていない属性を要求した場合、LSIはテーブルから属性を取得します(追加コストがかかります)。一方、GSIはそれができないため、プロジェクションされた属性だけを返します。

### 読み取りの整合性

DynamoDBは、データを複数のアベイラビリティゾーンに格納します。書き込みの後の読み取りは、次のいずれかになります。

- **結果整合性**(既定): 書き込み直後は、わずかに古いデータを返すことがあります。読み取り容量は半分で済み、可用性は最も高くなります。
- **強い整合性**(`ConsistentRead=true`): 最新のコミット済みの書き込みを返します。結果整合性の読み取りの2倍の容量を使い、レイテンシが高くなることがあります。GSIや、リージョンをまたぐ読み取りのグローバルテーブルでは利用できません。
- **トランザクション**による読み取りは`TransactGetItems`を使い、強い整合性の読み取りの2倍のコストがかかります。

バグ報告については次のとおりです。ユーザーが住所を更新しましたが、次の読み取りは結果整合性で行われ、まだ追いついていないレプリカに当たりました。この1回の読み取りを強い整合性にするか、書き込みのレスポンス(`ReturnValues`)から値を読んでください。

**リクエストの処理経路で`Scan`を使うこと。** スケールしません。インデックスを追加してください。

## 強い整合性と結果整合性の読み込みを適切に使い分ける

未処理の注文のためにスパースなGSIを追加します。`openSince`を持つのは未処理の注文だけです。

```bash
aws dynamodb update-table --table-name Orders \
  --attribute-definitions AttributeName=warehouseId,AttributeType=S \
                          AttributeName=openSince,AttributeType=S \
  --global-secondary-index-updates '[{
    "Create": {
      "IndexName": "open-by-warehouse",
      "KeySchema": [
        {"AttributeName":"warehouseId","KeyType":"HASH"},
        {"AttributeName":"openSince","KeyType":"RANGE"}],
      "Projection": {"ProjectionType":"INCLUDE","NonKeyAttributes":["total","customerId"]}
    }
  }]'
```

(プロビジョニング容量モードのテーブルでは、新しいインデックスに`ProvisionedThroughput`も指定します。)古い順に問い合わせ、すべての結果をページ送りで取得します。

```python
import boto3
from boto3.dynamodb.conditions import Key

t = boto3.resource("dynamodb").Table("Orders")
items, start = [], None
while True:
    kwargs = dict(
        IndexName="open-by-warehouse",
        KeyConditionExpression=Key("warehouseId").eq("W7"),
        ScanIndexForward=True,                 # ascending by openSince
    )
    if start:
        kwargs["ExclusiveStartKey"] = start
    resp = t.query(**kwargs)
    items += resp["Items"]
    start = resp.get("LastEvaluatedKey")
    if not start:
        break
```

注文が出荷されたら、`REMOVE openSince`でアイテムから`openSince`を削除します。すると、そのアイテムはインデックスから消えます。インデックスは小さいままで、問い合わせは安く、スキャンは必要ありません。

ベーステーブルの1つのアイテムに対する強い整合性の読み取りは次のとおりです。

```python
t.get_item(Key={"customerId": "42", "orderKey": "2026-11-23#9017"}, ConsistentRead=True)
```

同じ呼び出しで`IndexName`を指定し、GSIに対して`ConsistentRead=True`を付けると、検証エラーで失敗します。

コストを比較するために、スキャンのフィルターの例を示します。

```python
t.scan(FilterExpression="#s = :o",
       ExpressionAttributeNames={"#s": "status"},
       ExpressionAttributeValues={":o": "OPEN"})
```

これはテーブル全体を読みます(1ページ最大1MBで、多くのページに分かれます)。返されるのは未処理の注文だけでも、読んだすべてのアイテムに対して容量が課金されます。

:::predict DynamoDB の Global Secondary Index (GSI) へのクエリで強い整合性の読み込みを指定できますか。
いいえ。ベーステーブルからの更新が非同期に複製されるため、GSI は結果整合性の読み込みのみサポートします。
:::

:::warning レイテンシに厳しい経路へ Scan を入れない
- **キーで絞る代わりにフィルターを使うこと。** フィルター式は消費される容量を減らしません。
- **`LastEvaluatedKey`を無視すること。** 最初の1MBを受け取って、それが全部だと思い込みます。
- **GSIに強い整合性を期待すること。** GSIでは利用できません。ベーステーブルを読むか、古いデータを許容してください。
- **GSIの容量が不足していること。** GSIのスロットリングは、ベーステーブルへの書き込みを遅くします。オンデマンドモードを使うか、適切にプロビジョニングしてください。
- **後からLSIを追加する計画を立てること。** LSIはテーブル作成時に存在していなければなりません。
- **どこでも`ALL`をプロジェクションすること。** ストレージと書き込みのコストが何倍にもなります。クエリが必要とする属性だけをプロジェクションしてください。
:::

:::exam-lens GSI が結果整合性のみとなる条件を見抜く
- 要件(新しいパーティションキー、同じパーティションキー、強い整合性、後から作成するか)から、GSIかLSIかを選べるようにします。
- `Query`と`Scan`を区別し、フィルターが実際に節約するものを説明し、`LastEvaluatedKey`でページ送りできるようにします。
- 最小のコストでクエリを満たすプロジェクションの種類を選べるようにします。
- 結果整合性と強い整合性の読み取りを選び、容量への影響を答えられるようにします。
- スパースインデックスと、GSIが書き込みに与える逆方向の圧力(バックプレッシャー)を見分けられるようにします。

重要なポイント:

- `Query`はパーティションキーを使います。`Scan`はすべてを読みます。フィルターは読んだ後に適用されます。
- 1回の呼び出しで返されるのは1ページあたり最大1MBです。`LastEvaluatedKey`を使って続きを取得します。
- GSIは、異なるキーを持ち、いつでも作成でき、最大20個で、結果整合性のみ、独自の容量を持ちます。
- LSIは、同じパーティションキーと異なるソートキーを持ち、作成時にのみ作れ、最大5個で、強い読み取りを使えます。
- 結果整合性の読み取りのコストは、強い整合性の読み取りの半分です。
:::
