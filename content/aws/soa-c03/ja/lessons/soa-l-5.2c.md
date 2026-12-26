---
id: soa-l-5.2c
exam: soa-c03
exam_version: exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)
objective_ids:
- soa-5.2
lang: ja
title: コンテンツとサービスの配信のための Amazon CloudFront と AWS Global Accelerator の設定
summary: TTL とキャッシュヘッダーを使う CloudFront のエッジキャッシュ、無効化とバージョン付きファイル、固定アドレスを必要とする Web 以外のサービス向けの Global Accelerator の静的 IP アドレスを解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
  title: What is Amazon CloudFront?
  checked: 2026-12-08
  expect:
  - edge location
  - origin
- url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Expiration.html
  title: Managing how long content stays in the cache (expiration)
  checked: 2026-12-08
  expect:
  - Minimum TTL
  - Cache-Control
  - Default TTL
- url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Invalidation.html
  title: Invalidate files to remove content
  checked: 2026-12-08
  expect:
  - Pay for file invalidation
  - versioned file names
- url: https://docs.aws.amazon.com/global-accelerator/latest/dg/what-is-global-accelerator.html
  title: What is AWS Global Accelerator?
  checked: 2026-12-08
  expect:
  - Global Accelerator
  - static IP
review:
  expert:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
あるメディア企業は、製品画像とダウンロード可能なカタログを S3 バケットから配信しています。アジアのユーザーから、修正したカタログファイルが、修正から 1 時間たっても古い価格を表示しているという報告がありました。同じチームはゲームサーバーも運用しており、プレイヤーは、サービスがリージョンを移動しても変わらない、固定のアドレスを求めています。変更作業は金曜日です。古いキャッシュを解消し、コンテンツの種類ごとにキャッシュの有効期間を設定し、ゲームサーバーに CloudFront と Global Accelerator のどちらを使うかを選ぶ必要があります。

このレッスンは、ドメイン 5.2 のコンテンツとサービスの配信を扱います。Amazon CloudFront は、視聴者の近くのエッジロケーションでコンテンツをキャッシュするコンテンツ配信ネットワーク（CDN）です。AWS Global Accelerator は、最も近いリージョンのエンドポイントへ、AWS のグローバルネットワーク経由でトラフィックをルーティングする静的 IP アドレスを提供します。この 2 つのサービスは異なる問題を解決するため、試験では、示された要件にどちらが合うかがよく問われます。
:::

## 押さえておくべきこと

### CloudFront のコンテンツ配信のしくみ

CloudFront は、エッジロケーションと呼ばれる世界中のデータセンターのネットワークを通じてコンテンツを配信します。CloudFront で配信するコンテンツを利用者がリクエストすると、そのリクエストはエッジロケーションにルーティングされます。コンテンツがそのエッジロケーションのキャッシュにあれば、CloudFront はすぐに配信します。キャッシュになければ、S3 バケット、メディアのパッケージングチャネル、HTTP サーバーなど、ご自身が定義したオリジンから取得します。オリジンが正となるソースです。キャッシュは期限切れになるコピーです。

### キャッシュの有効期間: TTL とヘッダー

キャッシュの有効期間は、3 つのキャッシュビヘイビアーの設定から決まります。Minimum TTL、Maximum TTL、Default TTL です。有効期限のページでは、キャッシュビヘイビアーでこれらの設定を変更すると、パスパターンに一致するすべてのファイルのキャッシュ期間を変更できると説明されています。1 つのファイルの期間を設定するには、オリジンが `max-age` または `s-maxage` ディレクティブを含む `Cache-Control` ヘッダー、または `Expires` ヘッダーを追加できます。このページでは、キャッシュポリシーを使わない場合、Default TTL は 24 時間であることも説明されています。

期間を管理するには、キャッシュポリシーが推奨される場所です。カタログのパスに短い Default TTL を設定したキャッシュポリシーは、古いコンテンツが配信されうる期間を短くします。オリジンのヘッダーでも個々のファイルの期間を設定できるため、チームが修正が利用者に届かなかったと言う場合は、両方の場所を確認してください。

### 無効化とバージョン付きのファイル名

無効化は、期限が切れる前に、CloudFront のエッジキャッシュからファイルを削除します。無効化のページでは、2 つの方法が説明されています。ファイルを無効化する方法と、バージョン付きのファイル名を使う方法です。ファイルの無効化には料金がかかります。`catalog-v42.json` のようなバージョン付きのファイル名は、新しい名前が新しいキャッシュキーになり、古いファイルは自然に期限切れになるため、この問題自体を避けられます。頻繁に変わるファイルにはバージョン付きの名前を使い、一度だけの修正には無効化を使ってください。

### Global Accelerator

AWS Global Accelerator は、AWS のエッジネットワークからアニーキャストされる静的 IP アドレスを提供します。既定では、アクセラレーターごとに 2 つの静的 IPv4 アドレスが提供されます。スタンダードアクセラレーターは、AWS のグローバルネットワーク経由で、クライアントにとって最も近いリージョンのエンドポイントへトラフィックを送ります。カスタムルーティングアクセラレーターは、トラフィックを特定の宛先に対応付けます。Global Accelerator はキャッシュではありません。ゲームサーバーのように、固定の IP アドレスと AWS のグローバルネットワーク経由のルーティングを必要とするクライアントに適しています。選ぶ前に、サービスが使うプロトコルがサポートされていることを確認してください。

### 比較

| 必要な機能 | サービス | 理由 |
|---|---|---|
| 視聴者の近くで Web コンテンツをキャッシュする | CloudFront | TTL とヘッダーを使うエッジキャッシュ |
| 古いファイルをすばやく削除する | CloudFront の無効化 | 期限前にキャッシュされたコピーを削除する |
| 頻繁に変わるファイルを扱う | CloudFront のバージョン付きファイル名 | 新しい名前、新しいキャッシュキー |
| Web 以外のサービスに固定の IP アドレスを与える | Global Accelerator | 静的なアニーキャスト IP アドレス |
| 視聴者のリクエストごとのログ | CloudFront の標準ログ | リクエストごとのアクセスログ |

## 実際の仕組み

何かを変更する前に、カタログのパスの現在のキャッシュ設定を確認します。以下のコマンドは、アカウント内のキャッシュポリシーを一覧表示します。ディストリビューションの設定は、各ビヘイビアーが使うポリシーを示します。

```bash
aws cloudfront list-cache-policies --type custom
aws cloudfront get-distribution-config --id E2EXAMPLE12345 \
  --query 'DistributionConfig.CacheBehaviors.Items[].{Path:PathPattern,Policy:CachePolicyId}'
```

カタログのパスで長い Default TTL が使われている場合は、カスタムのキャッシュポリシーでより短い値を設定し、そのビヘイビアーに関連付けます。この変更は設定の更新なので、時間をかけてエッジロケーションに反映されます。

古いファイルについては、その 1 つのパスに対して無効化を作成します。以下のパスは例です。無効化は現在のファイルに適用されるため、一度だけの修正として使ってください。

```bash
aws cloudfront create-invalidation \
  --distribution-id E2EXAMPLE12345 \
  --paths "/catalog/catalog.json"
```

出力の無効化 ID を保管してください。`aws cloudfront get-invalidation --distribution-id E2EXAMPLE12345 --id I2EXAMPLE` で状態を確認し、完了と表示されるまで待ちます。

今後のために、公開ジョブを変更し、`catalog-2026-12-11-1.json` のようにカタログファイルの名前にバージョンを含めて、サイトが使うリンクを更新します。古いファイルは自然に期限切れになります。これにより、リリースのたびに手動で無効化する必要がなくなります。

ゲームサーバーについては、Global Accelerator のアクセラレーターを作成し、サーバーをホストするリージョンのエンドポイントグループを関連付けます。クライアントが使う値は静的 IP アドレスです。クライアントは同じ IP アドレスを保持するため、サーバーが移動しても DNS の変更は不要です。

```bash
aws globalaccelerator create-accelerator \
  --name game-servers \
  --ip-address-type IPV4 \
  --enabled
```

出力の静的 IP アドレスを確認し、運用ランブックに記録してください。プレイヤーを移す前に、ゲームが使うポートのリスナーと、各リージョンのエンドポイントグループを追加します。

最後に、CloudFront の標準ログが有効でない場合は、ディストリビューションで有効にします。アクセスログには視聴者のリクエストごとの記録が残るため、無効化が完了した後に古いファイルが配信されていなかったかを確認できます。

:::warning よくある落とし穴
- **無効化が唯一の修正だと期待すること。** オリジンのヘッダーで、より長い有効期間が設定されていることがあります。古いコンテンツが戻ってきたときは、ヘッダーを確認してください。
- **頻繁に変わるファイルに長い Default TTL を残すこと。** 短い TTL を使うか、バージョン付きのファイル名を使ってください。
- **リリースのたびに無効化を使うこと。** バージョン付きのファイル名は、費用と待ち時間を避けられます。
- **固定の IP アドレスが必要なゲームサーバーに CloudFront を選ぶこと。** CloudFront は Web コンテンツをキャッシュします。固定の IP アドレスを提供するのは Global Accelerator です。
- **Global Accelerator がコンテンツをキャッシュすると想定すること。** トラフィックをルーティングするものであり、ファイルのコピーを保存するものではありません。
- **変更を 1 か所だけで確認すること。** キャッシュビヘイビアー、キャッシュポリシー、オリジンのヘッダーを、まとめて確認してください。
:::

:::predict オリジンのファイルを置き換えた後も、CloudFront のオブジェクトが古いままです。オブジェクトのキャッシュ期間は長く、無効化は依頼されていません。この事象に適したサポート対象の修正は何ですか？
変更したコンテンツにバージョン付きのオブジェクト名を使い、ページからその名前を参照するか、既存のパスを維持する必要がある場合は対象を絞って無効化を依頼します。オリジンのバイト列を置き換えただけでは、キャッシュ済みコピーはすぐに削除されません。
:::

:::exam-lens 試験のポイント
- Web コンテンツのキャッシュには CloudFront、Web 以外のサービスの固定 IP アドレスには Global Accelerator を対応付ける。
- キャッシュの有効期間の設定（Minimum、Maximum、Default TTL）と、オリジンの Cache-Control および Expires ヘッダーを説明する。
- 一度だけの修正には無効化を、頻繁に変わるコンテンツにはバージョン付きのファイル名を選ぶ。
- CloudFront の標準ログは視聴者のリクエストごとに記録し、利用者が受け取った内容の確認に役立つことを知っておく。
- Global Accelerator の静的 IP アドレスは、エンドポイントがリージョンを変えても同じままであることを説明する。
:::

## まとめ

- CloudFront は、エッジロケーションでコンテンツをキャッシュし、欠けているコンテンツをオリジンから取得します。
- キャッシュの期間は、キャッシュビヘイビアーの TTL 設定と、オリジンの Cache-Control または Expires ヘッダーから決まります。
- 無効化は、期限前にキャッシュされたファイルを削除します。ファイルの無効化には料金がかかります。バージョン付きのファイル名を使うと、無効化を避けられます。
- Global Accelerator は静的なアニーキャスト IP アドレスを提供し、AWS のグローバルネットワーク経由でトラフィックをルーティングします。
- CloudFront の標準ログは視聴者のリクエストごとに記録し、古いコンテンツの調査の証拠になります。
