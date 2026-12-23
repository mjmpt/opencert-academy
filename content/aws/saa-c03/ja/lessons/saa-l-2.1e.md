---
id: saa-l-2.1e
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: ja
title: "マルチティア設計、キャッシング、エッジ高速化、リードレプリカ"
summary: "レイテンシ、鮮度、誤った応答を共有するリスクに基づいてエッジ、アプリ、データベースの読み取り経路を選びます。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/understanding-the-cache-key.html
    title: "Understand the CloudFront cache key"
    checked: 2026-12-23
    expect: ["cache key", "query strings"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/using-managed-cache-policies.html
    title: "Use managed CloudFront cache policies"
    checked: 2026-12-23
    expect: ["cachingdisabled", "4135ea2d-6df8-44a3-9df3-4b5a84be39ad"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/understanding-how-origin-request-policies-and-cache-policies-work-together.html
    title: "How CloudFront origin request policies and cache policies work together"
    checked: 2026-12-23
    expect: ["origin request policy", "cache key"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudfront/get-cache-policy.html
    title: "AWS CLI reference: cloudfront get-cache-policy"
    checked: 2026-12-23
    expect: ["cachepolicyconfig", "minTTL"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html
    title: "Caching strategies for Memcached"
    checked: 2026-12-23
    expect: ["lazy loading", "write-through"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_ReadRepl.html
    title: "Working with Amazon RDS DB instance read replicas"
    checked: 2026-12-23
    expect: ["asynchronous", "read replica"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 新商品発売がストアの読み取り経路を圧迫している
ある小売業者が、商品写真、在庫推定、サインイン済み注文ページを単一のアプリ層から配信しています。国際的な発売によりレイテンシが悪化し、データベース接続プールが満杯になりました。変更チケットでは、チェックアウト時の最新在庫を維持しつつ各注文ページを該当顧客に限定したまま、公開カタログ読み取りを高速化することが求められています。
:::

## 繰り返しリクエストが作業を共有できる場所を選ぶ

エッジキャッシュはオリジンへ行かずにユーザー近くからオブジェクトを返せます。公開かつバージョン付きのカタログ画像は、適切なキャッシュポリシーとオリジンを持つ CloudFront ビヘイビアーに配置します。Amazon ElastiCache などのアプリキャッシュは、繰り返されるバックエンドリクエストで DB 結果や重い計算を再利用できます。RDS DB インスタンスのリードレプリカは DB コピー上でクエリを実行できます。これらはオリジンから別種の負荷を取り除きます。公開 HTTP 応答、計算済みオブジェクト、クエリ全体のどれを再利用すべきか問いかけてください。

| リクエスト | 読み取り経路 | 鮮度または共有の判断 |
|---|---|---|
| パスにバージョンを含むカタログ画像 | S3 オリジン付き CloudFront | 新バージョン公開まで全クライアントが同一バイトを共有可能 |
| わずかな古さを許容する公開商品詳細 | ElastiCache 上のアプリキャッシュ | カタログ変更後に無効化または設定 TTL の期限切れを待つ |
| 多数の注文をスキャンする社内レポート | RDS リードレプリカ | レポートにタイムスタンプを付けレプリカ遅延が許容内か確認 |
| 在庫確認と注文作成 | プライマリトランザクションデータストア | 最新在庫を使い予約をアトミックに記録 |
| サインイン済み顧客の注文表示 | 認証済みアプリリクエスト | 認可はアプリに置きキャッシュ無効ビヘイビアーを使う |

独立した層は別々にスケールできます。CloudFront が画像をキャッシュすれば小規模なアプリワーカー群で済むようになり、社内レポートもライターのクエリ容量を消費せずにリードレプリカで動かせます。在庫予約リクエストは引き続きトランザクション経路を通ります。最後の 1 点が予約された後も古い値が残り得る場合、キャッシュ読み取りを販売判断の根拠にするのは危険です。

## CloudFront のキャッシュキーとオリジンリクエストを一体設計する

CloudFront キャッシュポリシーはキャッシュキーに含めるリクエスト値と許可するオブジェクト寿命を定義します。オリジンリクエストポリシーはキャッシュ応答を区別するキーに使わず追加値をオリジンへ転送できます。国別クエリパラメーターでカタログ応答が変わるならキャッシュキーに含めるか国別パスに分けます。マーケティングキャンペーンパラメーターでページが変わらないならキーから除外し、同一データの重複保存を防ぎます。クエリ文字列、ヘッダー、クッキー選択を実際のオリジン応答と照らし合わせてください。

サインイン済み注文ステータスではキャッシュ無効ビヘイビアーを使い、認証に必要なオリジン転送を設定します。キャッシュ無効化だけでは転送設定はされません。ビヘイビアーのオリジンリクエストポリシーを確認し、アプリが必要な認証情報を受け取れるか検証してください。保護ルートが意図したビヘイビアーに一致するようパスマッチングも確認します。オリジンがプライベート応答を返す場合、経路上の他の共有キャッシュが別ユーザー間へ再利用できないようにします。キャッシュポリシーの最小 TTL が正の値だと、オリジンが非キャッシュを求めても CloudFront がキャッシュする場合があります。

AWS はマネージド [CachingDisabled ポリシー](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/using-managed-cache-policies.html#managed-cache-policy-caching-disabled) の ID をドキュメント化しています。読み取り専用の [get-cache-policy コマンド](https://docs.aws.amazon.com/cli/latest/reference/cloudfront/get-cache-policy.html) で実際のベンダーポリシーを確認してください。ポリシー読み取り権限のある AWS CLI v2 認証情報を使用します。

```bash
aws cloudfront get-cache-policy --id 4135ea2d-6df8-44a3-9df3-4b5a84be39ad \
  --query 'CachePolicy.CachePolicyConfig.{Name:Name,MinimumTTL:MinTTL,DefaultTTL:DefaultTTL,MaximumTTL:MaxTTL}' \
  --output json
```

このポリシーでは 3 つの TTL 値すべてがゼロです。実際に使われるポリシー ID とターゲットオリジンを確認するため、ディストリビューションのビヘイビアー設定も別途確認してください。サンドボックスではバージョン付きカタログアセットを同じ CloudFront ディストリビューション経由で繰り返し要求し、エッジキャッシュ状態とオリジンリクエスト数を比較します。異なるロケーション経由の観測にはオリジンログやメトリクスも役立ちます。注文ページは 2 人の合成ユーザーで確認し、各自が自分のレコードのみ受け取り、他人のサンプル注文は拒否されることを確かめてください。認証ヘッダーやクッキー値は共有ログに残さないでください。

## コールドなアプリキャッシュのコストを制限する

[ElastiCache Memcached キャッシングガイド](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html) は遅延読み込み（lazy loading）の擬似コード例を示しています。この適応版は市場と ID で公開商品テキストを検索します。キャッシュ寿命は公開カタログ鮮度要件に合わせて調整できるトレーニング値です。どの項目を公開共有できるかアプリ側で決定済みであることを前提とします。

```text
key = "catalog:" + market + ":" + product_id
record = cache.get(key)
if record is missing:
    record = catalog_database.read_public_product(market, product_id)
    if record exists:
        cache.set(key, record, ttl_seconds=120)
return record
```

キャッシュミスはキャッシュ参照と DB クエリの両方を消費し、キャッシュ書き込みも加わる場合があります。TTL 内に 2 回要求されることが稀な商品では再利用効果は小さくなります。ノード置換や新キーバージョン導入時のコールドキャッシュは多数のミスを生みます。同時 DB 読み取りに上限を設け、人気カタログ全体の期限が同時に切れないよう分散してください。商品説明が変わった際は更新または無効化し、その短い失敗が何を意味するか定義します。無効化が失敗しないと仮定せず、タイマーと観測可能なミス率を入れてください。

人気商品と希少商品の各 1 点をテストします。まず空のキャッシュで読み取り、再読み取りして DB クエリ数を比較します。次に人気商品の説明をソースで変更し、残り TTL と更新または無効化後の応答を確認します。2 分の遅延を許容する要件なら、設定 TTL と経路全体がその枠に収まるか評価できます。市場ごとにキーが分かれる場合があるため無効化時は両市場を確認してください。

## DB クエリオフロード時も鮮度を可視化する

RDS DB インスタンスリードレプリカは変更を非同期に受け取ります。遅延を許容できるレポートなどの読み取りに使用してください。注文直後の顧客は他読み取りがレプリカ行きでも、確認をすぐ見るためにライターから読む必要がある場合があります。レプリカ遅延とユーザーに表示されるレコードの古さを監視します。ダッシュボードには更新時刻を表示し最大許容遅延を定め、超過時はレポート遅延やタイムスタンプ付き前回結果表示などの方針を決めておきます。

成功した性能改善ではレイテンシと正確性の両方を報告します。サンドボックス展開前後でオリジンリクエスト数、アプリキャッシュヒット率、DB 書き込みレイテンシ、リードレプリカ遅延を記録してください。その後 1 商品を更新し合成注文を行い、公開カタログ、注文ページ、レポートを観察すれば、どの層が各リクエストを処理し変更がいつ見えたか説明できます。

:::exam-lens 鮮度要件と応答レイヤーを一致させる
CloudFront は再利用可能な HTTP 応答のオリジン往復を削減し、ElastiCache はアプリ内の重複計算やクエリを避け、RDS リードレプリカは非同期レプリケートコピーから読み取りクエリを提供します。最新在庫判断は書き込み経路で行い、個別化動作は公開キャッシングとは別に検証してください。
:::
