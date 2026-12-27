---
id: aip-l-1.4b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.4
lang: ja
title: メタデータの仕組みと Knowledge Base を最新に保つこと
summary: ドキュメントと CSV のメタデータを準備し、S3 オブジェクトのメタデータを管理し、データソースを同期して、AWS Lambda で取り込みをカスタマイズします。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/annotations-overview.html
  title: "Annotating your objects"
  checked: 2026-12-27
  expect: ["1 MiB", "1,000 annotations"]
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-metadata.html
  title: Include metadata in a data source to improve knowledge base query
  checked: 2026-12-06
  expect:
  - RECORD_BASED_STRUCTURE_METADATA
  - fieldsToInclude
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingMetadata.html
  title: Working with object metadata
  checked: 2026-12-06
  expect:
  - user-defined metadata
  - S3 Metadata
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-how-data.html
  title: Turning data into a knowledge base
  checked: 2026-12-06
  expect:
  - direct ingestion
  - vector store
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-custom-transformation.html
  title: Use a custom transformation Lambda function to define how your data is ingested
  checked: 2026-12-06
  expect:
  - customTransformationConfiguration
  - chunk-level metadata
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-build.html
  title: Build a knowledge base with vector stores
  checked: 2026-12-06
  expect:
  - Sync your data
  - resync the changes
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
ある不動産ポータルは、Amazon S3 に保存された数千件の物件掲載の CSV エクスポートと、近隣地域のガイドの PDF を対象に、Amazon Bedrock Knowledge Base を運用しています。エージェントからは、価格の問い合わせで過去数か月に売却済みの物件が返されるとの報告があり、また都市で掲載をフィルタリングできないとも報告されていました。一方、エンジニアリングチームは、数十ファイルしか変更されていなくても、完全な取り込みの同期に時間がかかりすぎることに気づきました。さらに、カスタムの PDF のセクションには、フィルタリング用のセクションレベルのタグがありませんでした。オブジェクトとドキュメントのメタデータを構造化し、更新を効率化し、取り込み時にチャンクレベルの属性を注入する必要があります。
:::

## 押さえておくべきこと

### S3 オブジェクトのメタデータと S3 Metadata テーブル

ドキュメントが Knowledge Base に届く前に、Amazon S3 はシステム定義の属性（`Last-Modified`、`ETag`、`x-amz-version-id`、暗号化ヘッダー）に加えて、3 つのカスタムのオブジェクトメタデータの仕組みを提供します。

- **ユーザー定義メタデータ。** `x-amz-meta-` のプレフィックスを使い、`PUT` または `POST` のアップロード時に付与されるキーと値のペアです。キーは小文字で保存され、ユーザー定義のメタデータは 8 KB の PUT リクエストヘッダー内で 2 KB に制限されます。また、オブジェクトをコピーしない限り、アップロード後に値を編集することはできません。オブジェクトの本体をダウンロードせずにメタデータを読むには `HeadObject` を使います。
- **オブジェクトタグ。** オブジェクトごとに最大 10 組の変更可能なキーと値のペアを持ち、ファイルを整理したり、IAM ポリシー、バケットポリシー、S3 ライフサイクルのルール、コスト配分レポートを動かしたりするために使います。
- **アノテーション。** オブジェクトの各バージョンに最大 1,000 個まで付けられます。1 個につき最大 1 MiB の UTF-8 テキストの名前付きペイロード（分類結果や AI が生成した要約など）です。基盤となるオブジェクトを変更せずに、アップロード後に付与、一覧表示、または削除できます。

大規模なバケット全体のメタデータを一覧化してクエリするため、**S3 Metadata** は、システム定義のメタデータ、カスタムメタデータ（タグ、ユーザー定義のヘッダー）、オブジェクトの更新と削除のイベントのメタデータを、S3 テーブルバケット内の読み取り専用のマネージド Apache Iceberg メタデータテーブルに自動的に取り込みます。これらは Amazon Athena、Amazon Redshift、AWS Quick を通じてクエリできます。アノテーションを検索するには、アノテーションテーブルを別途有効にします。

### CSV と非構造化ドキュメントのための Knowledge Base メタデータファイル

Amazon Bedrock Knowledge Base の内部では、メタデータの属性が検索範囲を絞り込み、クエリの精度を高めます。Knowledge Base は、Amazon S3 の 2 つのファイルパターンを使って、4 つのメタデータのデータ型（`STRING`、`NUMBER`、`BOOLEAN`、`STRING_LIST`）をサポートします。

- **サイドカーの `.metadata.json` ファイル。** Amazon S3 データソース内の任意の非構造化ドキュメントについて、付随する `.metadata.json` ファイルが、サポートされているデータ型のすべてを使って属性を付与し、`includeForEmbedding` オプションをサポートします。
- **CSV のメタデータ構成（`fileName.csv.metadata.json`）。** 表形式のエクスポートを何千もの個別のテキストファイルとメタデータファイルに分割する代わりに、RFC4180 準拠の UTF-8 エンコードの CSV を 1 つ（1 行目にヘッダーを持ち、空行は無視）、`fileName.csv.metadata.json` ファイルと一緒にアップロードします。`documentStructureConfiguration` の内部で、`type` を `RECORD_BASED_STRUCTURE_METADATA` に設定し、`recordBasedStructureMetadata` を定義します。`contentFields` はチャンク化して埋め込む 1 つの列を指定し（Knowledge Base は CSV ごとに 1 つのコンテンツ列をサポート）、`metadataFieldsSpecification` は `fieldsToInclude` または `fieldsToExclude` で列を選択します。

CSV のメタデータを構成するときは、3 つのルールに注意してください。第一に、`fieldsToInclude` と `fieldsToExclude` の両方を省略した場合、コンテンツ以外のすべての列がメタデータになります。両方のリストに同じ `fieldName` を入れると、Amazon Bedrock は検証例外を投げます。第二に、ドキュメントレベルの `metadataAttributes` は、CSV のすべての行に静的に適用されます。第三に、CSV の列から抽出されたすべてのメタデータの値は、`NUMBER` や `BOOLEAN` ではなく `STRING` の値として保存されます。

### データソースの同期と直接取り込み

Bedrock Knowledge Base がサポートする非構造化データソースには、Amazon S3、Confluence、Custom、Google Drive、Microsoft OneDrive、Microsoft SharePoint、Web Crawler があり、OpenSearch Serverless、Amazon OpenSearch Service マネージドクラスター、Amazon Neptune、Amazon Aurora（RDS）、Pinecone、Redis Enterprise Cloud、MongoDB Atlas、Amazon S3 Vectors などのベクトルストアに書き込みます。（対照的に、Amazon Redshift や AWS Lake Formation を使った AWS Glue Data Catalog などの構造化データストアは、行をベクトル化せずにクエリを SQL に変換します。）

データソースを接続した後、同期を実行すると取り込みが行われます。つまり、解析、チャンク化、埋め込み、ベクトルのストアへの書き込みです。データソース内でファイルが追加、変更、削除されるたびに、古いベクトルが更新または削除されるように**変更を再同期する**必要があります。ただし、サポートされているデータソースでは、Bedrock は**ファイルの直接の取り込みまたは削除**をサポートしているため、個々のドキュメントが変更されるたびに、上流のバケットを変更して完全な同期を実行する必要がなくなります。

### カスタム変換の Lambda 関数

ネイティブのパーサーやファイルレベルの `.metadata.json` ファイルでは不十分な場合、`vectorIngestionConfiguration.customTransformationConfiguration` を介して、AWS Lambda 関数を取り込みに組み込めます。`intermediateStorage` の Amazon S3 の場所（AWS KMS キーで任意に暗号化）と、`stepToApply` を `POST_CHUNKING` に設定した `transformationLambdaConfiguration.lambdaArn` を指定します。

2 つのアーキテクチャのパターンがサポートされています。

- **カスタムのチャンク化。** Knowledge Base で `no chunking` の戦略を選択すると、Bedrock は解析されたファイル（ウェブコネクタは HTML ではなく markdown を提供することに注意）を中間の S3 バケットに書き込み、カスタムルールでテキストを分割する Lambda を呼び出し、チャンク化された `contentBatches` を読み戻します。
- **チャンクレベルのメタデータの拡張。** デフォルトや固定サイズのチャンク化などのネイティブなチャンク化戦略を選択すると、Bedrock は Lambda を呼び出す前に、ドキュメントを中間バケットで事前にチャンク化します。関数は、各 `fileContents` エントリ内の `contentMetadata` にチャンクごとの属性を追加します。チャンクレベルのメタデータのキーがファイルレベルの `fileMetadata` と衝突した場合、**チャンクレベルのメタデータが優先され、ファイルレベルのメタデータを上書きします**。

## 実際の仕組み

不動産チームは、`properties.csv` 用の CSV メタデータ仕様と、近隣地域の PDF 用の `POST_CHUNKING` の Lambda 変換構成を組み合わせます。以下は `properties.csv.metadata.json` ファイルです。`description` の列のみを埋め込み、`city`、`price`、静的な `source` の属性をフィルタリング可能なメタデータとして公開します（`bedrooms` は除外）。

```json
{
  "metadataAttributes": {
    "source": "property_listings_2024"
  },
  "documentStructureConfiguration": {
    "type": "RECORD_BASED_STRUCTURE_METADATA",
    "recordBasedStructureMetadata": {
      "contentFields": [
        {
          "fieldName": "description"
        }
      ],
      "metadataFieldsSpecification": {
        "fieldsToInclude": [
          {
            "fieldName": "city"
          },
          {
            "fieldName": "price"
          }
        ]
      }
    }
  }
}
```

近隣地域の PDF ガイドについては、Knowledge Base の取り込み構成が、後処理されたチャンクのバッチを、`inputFiles` を読み取り、`fileContents` の `contentMetadata` にセクションのタグを付け、`outputFiles` を返すカスタム Lambda 関数を経由させます。

```json
{
  "vectorIngestionConfiguration": {
    "customTransformationConfiguration": {
      "intermediateStorage": {
        "s3Location": {
          "uri": "s3://amzn-s3-demo-bucket/kb-intermediate/"
        }
      },
      "transformations": [
        {
          "transformationFunction": {
            "transformationLambdaConfiguration": {
              "lambdaArn": "arn:aws:lambda:us-east-1:111122223333:function:kb-chunk-metadata"
            }
          },
          "stepToApply": "POST_CHUNKING"
        }
      ]
    },
    "chunkingConfiguration": {
      "chunkingStrategy": "FIXED_SIZE",
      "fixedSizeChunkingConfiguration": {
        "maxTokens": 300,
        "overlapPercentage": 20
      }
    }
  }
}
```

### メタデータと取り込みのカスタマイズの仕組みの比較

| 仕組み | 範囲 | 可変性または挙動 | 最適な用途 |
|---|---|---|---|
| S3 のユーザー定義メタデータ（`x-amz-meta-`） | オブジェクトのアップロードヘッダー（最大 2 KB） | オブジェクトをコピーしない限り変更不可 | 軽量なアップロード時のファイル属性 |
| S3 のオブジェクトタグとアノテーション | 最大 10 個のタグ。1 MiB の UTF-8 アノテーション | アップロード後、コピーせずに変更可能 | アクセス制御、ライフサイクル、リッチな AI 出力のペイロード |
| サイドカーの `.metadata.json` | 単一の S3 ドキュメント | `STRING`、`NUMBER`、`BOOLEAN`、`STRING_LIST`、`includeForEmbedding` をサポート | PDF、HTML、テキストファイルの型付きメタデータ |
| `fileName.csv.metadata.json` | 複数行の CSV ファイル（`RECORD_BASED_STRUCTURE_METADATA`） | 1 つの `contentFields` 列。列のメタデータは文字列として保存 | 何千ものサイドカーファイルなしで、大規模な表形式の掲載情報を扱う |
| カスタム変換の Lambda | 中間の S3 を経由する `POST_CHUNKING` のバッチ | カスタムのチャンク化（`no chunking`）またはチャンクレベルのメタデータによる上書き | 特殊な分割、またはチャンクごとのセクションレベルの属性 |

:::predict 元文書ファイルのメタデータでは部門が Finance ですが、変換処理ではチャンクの部門に Legal が設定されています。同じ名前のメタデータキーが競合した場合、どちらの値が使われますか。
チャンク単位の値が優先されるため、そのキーでは Legal が検索対象になります。変換処理を修正するか、異なる属性名を使い、利用者が依存する前にフィルターの動作をテストしてください。
:::

メタデータが役立つのは、情報源から検索まで意味が一貫している場合に限られます。サイドカーファイルや CSV メタデータを生成する前に、フィールド名、型、使用可能な値を合意してください。場所や文書分類のフィルターで検索範囲を絞れますが、属性が誤っていると、有効な根拠が除外されたり、本来一致してはならない情報が含まれたりします。既知の例でフィルターをテストし、含まれる結果と除外される結果の両方を確認してください。情報源の変更と再同期の手順について明確な責任者を定め、更新した文書がいつ検索可能になるか利用者に分かるようにしてください。

Lambda の変換処理では、入力と出力の契約を明確にし、同じ入力から同じ結果が得られるようにしてください。再試行しても、同じ情報源のバージョンに対して異なるチャンク属性が作られてはいけません。失敗したバッチの診断に必要な識別子と結果を記録し、機密文書の本文を運用ログにコピーしないでください。チャンク単位のメタデータとファイル単位のメタデータに同じキーがある場合、仕様で定められた優先順位によりチャンクの値が使われます。意味が異なる場合は別々のキーを使い、一方の意味で他方を置き換える場合は、意図した上書きが起きることをテストしてください。情報源を編集または削除した後は、同期処理またはサポート対象のファイル操作によって、インデックス内の表現が更新されたことを確認してください。

```oca-lab
{
  "id": "aip14b-branch-01",
  "type": "branch",
  "title": "運用上の判断を確認する",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "S3 上の文書を変更しましたが、検索結果には以前のチャンクが表示されます。責任者は何を確認すべきですか。",
      "choices": [
        {
          "label": "必要な同期処理またはサポート対象の直接更新を実行し、その後インデックスの検索結果を検証します。",
          "verdict": "best",
          "outcome": "情報源を変更した後にインデックスを確認する。",
          "explain": "情報源を編集しても、ベクトルは自動更新されません。",
          "next": "second"
        },
        {
          "label": "何もしなくても検索が変更に気付くまで待つ。",
          "verdict": "avoid",
          "outcome": "検索結果に古い内容が残ることがあります。",
          "explain": "インデックスの更新には、仕様で定められた取り込み処理が必要です。"
        }
      ]
    },
    "second": {
      "prompt": "チャンク属性がファイル単位のキーと競合しています。意図しないフィルター結果を防ぐには、チームはどうすべきですか。",
      "choices": [
        {
          "label": "常にファイル単位の値が優先されると考える。",
          "verdict": "avoid",
          "outcome": "その結果、フィルターが誤った値を使う可能性があります。",
          "explain": "チャンクメタデータの競合時の優先順位は定められています。"
        },
        {
          "label": "意図を明確にした別のキーを使うか、チャンクによる上書きの動作をテストします。",
          "verdict": "best",
          "outcome": "フィルターの意味が明確になり、検証されています。",
          "explain": "キーが競合した場合はチャンク単位のメタデータが優先されます。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **同じ列を `fieldsToInclude` と `fieldsToExclude` の両方に入れること。** 包含リストと除外リストの重なりは、Amazon Bedrock に検証例外を投げさせ、取り込みを失敗させます。
- **CSV の列のメタデータに対して数値の範囲比較を期待すること。** `RECORD_BASED_STRUCTURE_METADATA` で抽出された列は文字列として保存されます。`NUMBER` や `BOOLEAN` の型が必要な場合は、サイドカーの `.metadata.json` ファイルを使ってください。
- **`x-amz-meta-` ヘッダーをその場で更新しようとすること。** ユーザー定義の S3 メタデータはアップロード時に固定され、オブジェクトのコピーが必要です。一方、S3 のタグとアノテーションはアップロード後に変更できます。
- **ファイルレベルのメタデータが Lambda のチャンクメタデータを上書きすると想定すること。** カスタム変換中にキーが衝突した場合、チャンクレベルの `contentMetadata` が `fileMetadata` を上書きします。
- **更新の再同期や直接取り込みを忘れること。** S3 のソースオブジェクトを変更しても、ベクトルインデックスは自動的には更新されません。データソースの同期を実行するか、ファイルの直接の取り込みや削除を使ってください。
:::

:::exam-lens 試験のポイント
- S3 のメタデータの違いを知る。変更不可の `x-amz-meta-` ユーザー定義メタデータ（2 KB の上限）、最大 10 個のオブジェクトタグ、1 MiB のアノテーション、分析クエリ用の S3 Metadata の Iceberg テーブル。
- `RECORD_BASED_STRUCTURE_METADATA` のルールを知る。ヘッダー行を持つ RFC4180 準拠の UTF-8 CSV、単一の `contentFields` 列、`fieldsToInclude` と `fieldsToExclude` の競合時の挙動、CSV のメタデータ列における文字列の保存。
- ベクトルストアを最新に保つため、ファイルの直接の取り込みや削除と、データソースの完全な同期のどちらを使うべきかを知る。
- 2 つの `customTransformationConfiguration`（`POST_CHUNKING`）の Lambda パターンを知る。`no chunking` によるカスタムのチャンク化と、ネイティブのチャンク化によるチャンクレベルの `contentMetadata` の拡張。
:::

## まとめ

- Amazon S3 は、ソースファイルを整理して見つけるために、`x-amz-meta-` のユーザー定義ヘッダー、変更可能なオブジェクトタグ、1 MiB の UTF-8 アノテーション、S3 Metadata の Iceberg テーブルを提供します。
- Bedrock Knowledge Base は、サイドカーの `.metadata.json` ファイル（4 種類の型付き形式をサポート）、または単一のコンテンツ列を持つ CSV 用の `fileName.csv.metadata.json`（`RECORD_BASED_STRUCTURE_METADATA`）を使って、フィルタリング可能なメタデータを付与します。
- データソースの追加、変更、削除を同期するか、サポートされているソースでファイルの直接の取り込みと削除を使うことで、ベクトルストアを正確に保ちます。
- 中間の S3 ストレージを伴う `POST_CHUNKING` のカスタム変換 Lambda により、ファイルレベルの属性を上書きする、カスタムのドキュメント分割やチャンクごとのメタデータが可能になります。
