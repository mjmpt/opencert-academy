---
id: dva3-l-1.3d
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.3
lang: ja
title: Amazon ElastiCacheとDynamoDB Acceleratorによるキャッシュ戦略
summary: 遅延読み込み、ライトスルー、TTLの戦略、ElastiCacheのエンジン、DynamoDB向けのDAX、AWSでほかにキャッシュが使われる場所について説明します。
sources:
- url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html
  title: Caching strategies (Amazon ElastiCache)
  checked: 2026-12-13
  expect:
  - lazy loading
  - write-through
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/DAX.html
  title: In-memory acceleration with DynamoDB Accelerator (DAX)
  checked: 2026-12-13
  expect:
  - dax
  - microsecond
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-caching.html
  title: Cache settings for REST APIs in API Gateway
  checked: 2026-12-13
  expect:
  - cache
  - ttl
---

:::brief 読み込み集中のカタログ照会がセール時の DB CPU を押し上げた
ニュースサイトは、同じ2,000件の人気記事を、毎分数千回データベースから読み取っています。データベースのCPU使用率は80パーセントに達し、ページの表示時間は2倍になりました。編集者からは、誤字を直した後も古い文章が1時間表示されたままになるという苦情も寄せられています。キャッシュは負荷を解決しますが、不適切な戦略を選ぶと、古いデータ、再起動後のコールドスタート、誰も読まない記事で埋まるキャッシュといった問題を招きます。この章では、キャッシュ戦略とサービスを選びます。
:::

## Amazon ElastiCache と DynamoDB Accelerator (DAX) を比較する

### キャッシュを使う理由

**キャッシュ**は、頻繁に読まれるデータを、アプリケーションの近くにある高速なメモリに保持します。データベースの読み取り負荷を減らし、レイテンシをミリ秒からマイクロ秒やミリ秒未満に短縮し、コストを下げます。代償は**古いデータ**(キャッシュがデータベースと食い違うこと)と、構成要素が増えることです。キャッシュが最も効果的なのは、頻繁に読まれ、めったに変更されず、一時的に古くなっても問題ないデータです。

### Amazon ElastiCache

Amazon ElastiCacheは、マネージドのインメモリデータストアです。**Valkey**と**Redis OSS**互換のエンジン、そして**Memcached**をサポートします。試験の文脈では次のように整理できます。

| | Redis OSS / Valkey | Memcached |
|---|---|---|
| データ構造 | 文字列、ハッシュ、リスト、セット、ソート済みセット、ストリーム | 単純なキーバリュー |
| 永続化とレプリケーション | あり(レプリカ、Multi-AZのフェイルオーバー、スナップショット) | なし |
| マルチスレッド | 主な特徴ではない | あり、コア全体にスケールする |
| 典型的な用途 | セッション、ランキング、Pub/Sub、高機能なキャッシュ | 単純で大規模なオブジェクトキャッシュ |

レプリケーション、自動フェイルオーバー、バックアップ、またはソート済みセットのようなデータ構造が必要な場合は、Redis互換のエンジンを選びます。水平方向に分割された単純なオブジェクトキャッシュだけが必要なら、Memcachedで十分です。ElastiCacheはVPCの中で動きます。クライアントはクラスターのエンドポイントを使って接続し、セキュリティグループはアプリケーションからの接続を許可している必要があります。

### キャッシュ戦略

ElastiCacheのドキュメントでは、次の戦略が説明されています。

1. **遅延読み込み**(キャッシュアサイドとも呼ばれます): アプリケーションは、まずキャッシュを確認します。**ヒット**した場合は値を返します。**ミス**した場合はデータベースから読み取り、その値をキャッシュに書き込んでから返します。要求されたデータだけがキャッシュに入り、アプリはキャッシュに障害が起きてもデータベースにフォールバックするため、障害に耐えられます。欠点は、最初のリクエストが遅いこと(ミスには3回の通信がかかります)と、データベースが変更されてもキャッシュを更新する仕組みがないため、データが古くなりうることです。
2. **ライトスルー**: アプリケーションがデータベースに書き込むたびに、キャッシュにも書き込みます。両方の書き込みが成功すれば、2 つのストアを揃えられます。データベースとキャッシュへの書き込みの間で障害が起きると、古いデータや欠落したデータが残ることがあります。どちらかの書き込みが失敗したら、キーを無効化するか修復してください。欠点は、書き込みのペナルティがあること、読み取られないかもしれないデータが大量に入ること、そして新しく作られた、または再起動したキャッシュノードは、書き込まれるまで空であることです。そのため、通常は遅延読み込みと組み合わせます。
3. **TTL(Time to Live)の追加**: キャッシュされたすべてのアイテムが、一定時間後に期限切れになります。遅延読み込みと組み合わせると、古くなる期間に上限を設けられます。キャッシュが無効化されなくても、TTLの後にアイテムは更新されます。TTLは、古いデータをどれくらい許容できるかで決めます(価格なら数秒、記事本文なら数時間)。

よく使われる組み合わせは、遅延読み込みとTTLに加えて、アプリケーションがデータを更新したときに明示的な**無効化**(キーの削除)を行うことです。数千のキーが同じ瞬間に期限切れになって、データベースに**サンダリングハード**(殺到する大量のリクエスト)を生むことがないように、TTLにジッター(ランダムなばらつき)を加えます。

### DynamoDB Accelerator(DAX)

**DAX**は、**DynamoDB専用に作られた**、フルマネージドのインメモリキャッシュです。アプリケーションとDynamoDBの間に置かれ、結果整合性の読み取りを、毎秒数百万件のリクエストでも**マイクロ秒**で返します。API互換で、DynamoDBのクライアントをDAXのクライアントに置き換えるだけで、同じ呼び出しを続けられます。**アイテムキャッシュ**(`GetItem`と`BatchGetItem`用)と、**クエリキャッシュ**(`Query`と`Scan`の結果用)があります。書き込みはDAXを経由してDynamoDBに送られます(ライトスルーの動作です)。強い整合性の読み取りとトランザクション読み取りは、キャッシュを迂回してDynamoDBに送られます。DAXは書き込みが多いワークロードや、強い整合性が必要なアプリケーションには役立ちません。リレーショナルデータベースや任意の計算結果をキャッシュする場合は、代わりにElastiCacheを使います。

### AWSのほかのキャッシュ

- **API Gateway**のキャッシュ(REST API): ステージごとのキャッシュで、リクエストをキーとしてTTLを持ち、バックエンドの呼び出しを避けます。
- **Amazon CloudFront**: キャッシュキーとTTLに基づき、ユーザーに近いエッジロケーションにコンテンツをキャッシュします(最適化の章を参照)。
- **アプリケーションレベルのキャッシュ**: 設定のような小さく、めったに変わらないデータのための、プロセス内のローカルなマップです。各インスタンスが独自のコピーを持つという制限があります。Lambdaでは、ハンドラーの外側の変数が実行環境ごとのキャッシュとして機能します。
- **Amazon S3とCloudFront**: 静的アセットに使います。

**ユーザー単位のデータを共有キーでキャッシュすること。** あるユーザーが別のユーザーのデータを見てしまいます。キーにユーザーまたはテナントを含めてください。

## cache-aside、write-through、TTL 無効化パターンを適用する

TTLと無効化を組み合わせた遅延読み込みを実装します。この例では、ElastiCacheのエンドポイントに対して、Python用の`redis`クライアントを使います。

```python
import json, random
import redis                      # works with Valkey and Redis OSS engines

cache = redis.Redis(host="articles.abc123.use1.cache.amazonaws.com",
                    port=6379, ssl=True, decode_responses=True)

BASE_TTL = 3600

def get_article(article_id: str) -> dict:
    key = f"article:{article_id}"
    cached = cache.get(key)
    if cached:                                   # hit
        return json.loads(cached)
    article = load_from_database(article_id)     # miss: read the source of truth
    ttl = BASE_TTL + random.randint(0, 300)      # jitter avoids synchronized expiry
    cache.setex(key, ttl, json.dumps(article))
    return article

def update_article(article_id: str, data: dict) -> None:
    save_to_database(article_id, data)
    cache.delete(f"article:{article_id}")        # invalidate so editors see fixes at once
```

`update_article`がキーを削除するので、編集者の誤字の修正がすぐに表示されるようになります。ライトスルーを好む場合は、データベースへの書き込みの後で、削除をやめて`cache.setex(f"article:{article_id}", BASE_TTL, json.dumps(data))`に置き換えます。

クラスターを作成します(フェイルオーバー用のレプリカを持つ、Redis互換のレプリケーショングループです)。

```bash
aws elasticache create-replication-group \
  --replication-group-id articles \
  --replication-group-description "article cache" \
  --engine valkey --cache-node-type cache.t4g.small \
  --num-cache-clusters 2 --automatic-failover-enabled \
  --transit-encryption-enabled --at-rest-encryption-enabled
```

DynamoDBをバックエンドにした商品カタログの場合は、代わりにDAXクラスターを作成し、クライアントの構築部分だけを変更します。たとえば、Pythonで`amazondax`パッケージを使う場合は次のとおりです。

```python
import amazondax
dax = amazondax.AmazonDaxClient.resource(endpoint_url="daxs://catalog.abc123.dax-clusters.eu-west-1.amazonaws.com")
table = dax.Table("Products")
item = table.get_item(Key={"sku": "A-100"})["Item"]   # served from the item cache when present
```

導入後は測定します。キャッシュのヒット率、エビクション、データベースの読み取り負荷を監視してください。ヒット率が低い場合は、TTLが短すぎるか、キーが細かすぎるか、作業セットがメモリに収まっていないことを意味します。

:::predict DynamoDB ベースのカタログを最小限のコード変更でマイクロ秒レイテンシにしたい場合、最適なキャッシュは何ですか。
DynamoDB 専用に設計された API 互換インメモリキャッシュの DynamoDB Accelerator (DAX) が適します。
:::

:::warning 強い整合性が必須で頻繁に変わるデータを無計画にキャッシュしない
- **無効化の計画がないこと。** 利用者は、TTLが切れるまで古いデータを見続けます。書き込みのときにキーを削除または更新し、ビジネス上の許容範囲に合うTTLを選んでください。
- **TTLなしでキャッシュすること。** キャッシュは古くて使われないデータで埋まり、役立つキーを追い出してしまいます。
- **多くのキーに同じTTLを設定すること。** 大量の期限切れが、データベースへのスパイクを生みます。ジッターを加えてください。
- **強い整合性の読み取りにDAXを使うこと。** それらはキャッシュを迂回するため、何の利点もありません。
- **キャッシュを唯一のコピーとして使うこと。** キャッシュは使い捨てです。データベースが引き続き信頼できる唯一の情報源です。
- **ElastiCacheをアプリのネットワーク経路の外に置くこと。** ElastiCacheはVPC内専用です。Lambda関数がそこに到達するには、VPCの中にいる必要があります(そこへのルートも必要です)。
:::

:::exam-lens マイクロ秒読み取りの DAX と ElastiCache を使い分ける
- 示された要件(鮮度、書き込みのコスト、キャッシュ障害への耐性)から、遅延読み込み、ライトスルー、TTLのいずれかを選べるようにします。
- 読み取りが多く、結果整合性で十分なDynamoDBへのアクセスにはDAXを、それ以外のデータベースや、より豊富なデータ構造にはElastiCacheを選びます。
- レプリケーション、永続化、データ型の必要性から、Redis互換とMemcachedを選べるようにします。
- API GatewayやCloudFrontのキャッシュが、バックエンドの負荷をどこで減らすかを見分けられるようにします。
- 古いデータ、コールドキャッシュ、サンダリングハードの問題を見つけられるようにします。

重要なポイント:

- キャッシュは、鮮度と引き換えに速度とデータベースの負荷軽減をもたらします。
- 遅延読み込みは、必要に応じてキャッシュを埋めます。ライトスルーは両方の書き込みが成功した場合に、データベース書き込みと合わせてキャッシュを更新します。書き込み間の障害で古いデータや欠落データが残ることがあります。TTLは古くなる期間に上限を設けます。
- ElastiCacheは、ValkeyとRedis OSS互換のエンジンとMemcachedを提供します。DAXは、DynamoDB専用でAPI互換のキャッシュです。
- 強い整合性の読み取りは、DAXを迂回します。
- 書き込み時に無効化し、TTLにジッターを加え、キャッシュのキーを正しく設計してください。
:::
