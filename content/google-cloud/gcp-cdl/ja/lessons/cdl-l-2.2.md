---
id: cdl-l-2.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-2.2]
lang: ja
title: "Google Cloud のデータプロダクトの選び方: Cloud SQL、AlloyDB、Spanner、Bigtable、Firestore、BigQuery、Cloud Storage"
summary: "リレーショナルデータと非リレーショナルデータ、SQL と NoSQL、オブジェクトストレージ、そして各ビジネス用途にどの Google Cloud のデータプロダクトが合うかを説明します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/sql/docs/introduction
    title: "Cloud SQL overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["MySQL", "PostgreSQL", "SQL Server"]
  - url: https://cloud.google.com/alloydb/docs/overview
    title: "AlloyDB overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["PostgreSQL"]
  - url: https://cloud.google.com/spanner/docs/overview
    title: "Spanner overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Spanner", "horizontal"]
  - url: https://cloud.google.com/bigtable/docs/overview
    title: "Bigtable overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Bigtable", "low latency"]
  - url: https://cloud.google.com/firestore/docs/overview
    title: "Firestore overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["document"]
  - url: https://cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["data warehouse"]
  - url: https://docs.cloud.google.com/bigquery/docs/quickstarts/load-data-console
    title: "Load and query data (BigQuery documentation)"
    checked: 2026-12-23
    expect: ["Preview table data", "Query table data", "assigned_sex_at_birth"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief アーキテクチャ審査: 5つのワークロードに「万能データベース」はない
世界規模の旅行会社がデジタル基盤を再構築し、5つのワークロードをアーキテクチャ審査に提出しました。強整合性を保ったまま継続稼働する必要がある世界予約エンジン、機内でもオフライン同期するモバイル旅程アプリ、提携航空会社から届く大量の飛行センサーイベント、PostgreSQLで構築済みの高負荷な財務システム、そして過去10年分の予約を扱う分析ハブです。審査責任者はこう指示します。「すべてを1つのデータベースに押し込むのはやめよう。各事業要件に合うマネージドGoogle Cloudデータプロダクトを選んでほしい」
:::

## リレーショナル、NoSQL、オブジェクトストレージの基本モデル

適切なマネージドプロダクトを選ぶには、次の基本用語を理解します。

- **リレーショナルデータベース**: 行と列のテーブルに構造化レコードを格納し、キーで関連付けます。厳格なスキーマとトランザクション整合性を保ちます。たとえば支払いと座席予約は両方成功するか、両方とも取り消されます。
- **SQL (Structured Query Language)**: 複数のツールやベンダーでリレーショナルデータを照会、管理するためのオープン標準言語です。
- **非リレーショナルデータベース (NoSQL)**: 固定的に正規化されたテーブルではなく、柔軟なドキュメント、キーと値、ワイドカラムなどでデータを整理します。柔軟なスキーマ、低遅延、水平スケールを重視します。
- **オブジェクトストレージ**: 画像、PDF、動画、バックアップ、生データレイクファイルなどの非構造化バイナリオブジェクトを、行単位の照会ではなくメタデータ付きのフラットな**バケット**に格納します。

## Google Cloudの主要7データプロダクトを比較する

| プロダクト | データモデルとカテゴリ | 得意分野とビジネス上の強み | 旅行会社の例 |
|---|---|---|---|
| **Cloud SQL** | マネージドリレーショナル (MySQL、PostgreSQL、SQL Server) | 標準的な企業アプリ、容易な移行 | 地域バックオフィスのCRM |
| **AlloyDB for PostgreSQL** | 高性能なPostgreSQL互換のマネージドサービス | 高負荷PostgreSQLとリアルタイム混合分析 | 即時レポートを伴う財務台帳 |
| **Spanner** | グローバル分散型リレーショナル、**水平スケール** | 強整合性、SQL、グローバル可用性 | 世界規模の航空券予約エンジン |
| **Bigtable** | マネージドNoSQLの**ワイドカラム** | 大規模データ、数ミリ秒の低遅延キー検索 | 提携航空会社の飛行テレメトリー |
| **Firestore** | サーバーレスNoSQLの**ドキュメント**DB | リアルタイム同期、**モバイルのオフライン対応**、柔軟なJSONドキュメント | モバイル旅程アプリ |
| **BigQuery** | サーバーレス企業向け**データウェアハウス** | ペタバイト規模のSQL分析、BI、組み込みML | 10年分の過去予約 |
| **Cloud Storage** | スケーラブルな**オブジェクトストレージ** | 非構造化メディア、バックアップ、アーカイブ、生データレイク | 搭乗券、ホテル写真 |

これらのサービスはすべて**フルマネージド**または**サーバーレス**です。Google Cloudが基盤サーバーのプロビジョニング、OSのパッチ、レプリケーション、耐久性の設計を担い、利用者のチームはデータモデル、セキュリティポリシー、事業価値に集中できます。

### BigQueryでテーブルプレビューとクエリ結果を比較

旅行会社のチームは、ウェアハウスにある数年分の予約を検索する予定です。小さな公開サンプルを使い、分析担当者が元データの列を確認する場所と、レポートを読む場所を見ます。画像はGoogleのbaby namesクイックスタートを使っています。手順で作成するテーブルは `babynames.names_2024` です。

```oca-walkthrough
{
  "id": "cdl-l-2-2-bigquery-console",
  "mode": "screen",
  "platform": "Google Cloud console: BigQuery",
  "title": "BigQueryでテーブルプレビューとクエリ結果を比較",
  "trademark": "両方のスクリーンショットはGoogleのBigQueryクイックスタートで提供されています。Googleのスクリーンショット利用ガイダンスに従い、教育目的で掲載しています。ハイライトは別レイヤーで描画します。Google CloudとBigQueryはGoogle LLCの商標です。",
  "steps": [
    {
      "label": "Previewを開く",
      "img": "/static/course/gcp-cdl/bigquery-table-preview.webp",
      "alt": "Previewを開く",
      "hotspots": [
        {
          "x": 32.02846975,
          "y": 0.79681275,
          "w": 16.72597865,
          "h": 14.34262948
        }
      ],
      "note": "クエリを書く前に、サンプルテーブルの行からname、assigned_sex_at_birth、count列を確認します。"
    },
    {
      "label": "Resultsを開く",
      "img": "/static/course/gcp-cdl/bigquery-query-results.webp",
      "alt": "Resultsを開く",
      "hotspots": [
        {
          "x": 38.52242744,
          "y": 19.26229508,
          "w": 23.4828496,
          "h": 14.75409836
        }
      ],
      "note": "SQLの実行後、Resultsに表示されたフィルターと並べ替え後の5行を確認します。"
    }
  ]
}
```

```sql
SELECT name, count
FROM `babynames.names_2024`
WHERE assigned_sex_at_birth = 'M'
ORDER BY count DESC
LIMIT 5;
```

Previewタブにはクエリで除外される値も含む元テーブルのサンプル行が表示されます。コンソールのSQLエディタで男性の出生記録を選択し、count順に並べ、上位5件を返します。Resultsタブにはそのジョブで選択された行が表示されます。

キャプチャの出典: [Google BigQueryドキュメント](https://docs.cloud.google.com/bigquery/docs/quickstarts/load-data-console)、[Googleのスクリーンショット利用ガイダンス](https://about.google/brand-resource-center/guidance/)。

## 技術選定を経営層向けの説明に変える

旅行会社の非技術系役員へ説明するときは、データベース用語を並べず、事業機能から話します。

```text
システム                 選んだプロダクト             事業上の理由
-----------------------  ---------------------------  ----------------------------------------
世界規模の予約           Spanner                      国別にDBを分割せずにグローバル拡張できる
モバイル旅程アプリ       Firestore                    機内でオフラインになっても同期できる
飛行テレメトリ           Bigtable                     膨大なセンサーデータを数msで検索できる
財務 (PostgreSQL)        AlloyDB for PostgreSQL       PostgreSQLのスキルを保ち即時レポートを高速化
地域バックオフィス       Cloud SQL (MySQL)            OSパッチが不要なマネージドサービスへ容易に移行
10年分のBIウェアハウス   BigQuery                     財務とマーケティングで使えるサーバーレスSQLハブ
文書と画像               Cloud Storage                あらゆるサイズのファイル向け耐久性の高い低コスト保存先
```

**運用ストア**と**分析ウェアハウス**を分ければ、顧客向け処理の遅延急増を防げます。BigQueryで10年分を集計しても、SpannerやCloud SQLで処理するチケット購入のライブ取引を遅くしません。

## リレーショナルとNoSQLのトレードオフを詳しく見る

経営層から「なぜ1つのデータベースですべてのアプリを動かせないのか」と尋ねられることがあります。各モデルは異なるワークロードを最適化します。

- **Cloud SQL**: 単一リージョンで稼働する既存のMySQL、PostgreSQL、SQL Serverには、まず検討する移行先です。自動バックアップ、ポイントインタイムリカバリ、OSパッチ、ゾーン間の任意の高可用性フェイルオーバーをGoogle Cloudが管理します。小規模なITチームは日々のDB管理作業を減らせます。
- **AlloyDB for PostgreSQL**: 標準インスタンスの性能限界を超えたPostgreSQLアプリや、複雑な夜間ETLを組まずに**トランザクションと分析の混合処理 (HTAP)** を行いたい場合に適します。PostgreSQLとの互換性と開発者の習熟を保てます。
- **Spanner**: **グローバルな水平スケール**と**厳格なリレーショナルSQL整合性**を同時に実現します。複数大陸で稼働する小売、銀行、予約サービスが、国ごとに手動でシャーディングする複雑さを避けるのに役立ちます。
- **Bigtable**: 高度なSQL結合よりも、ペタバイト規模のワイドカラムレコードで高い処理量と**一桁ミリ秒の安定した遅延**を重視します。時系列テレメトリー、IoTセンサー、クリックストリーム、不正検知の特徴量ストアに適します。
- **Firestore**: 対話型の**Webおよびモバイルアプリ**からサーバー管理をなくします。リアルタイムリスナーが接続画面へ更新を送り、**オフライン永続化**が地下鉄、航空機、携帯電波の弱い地域でアプリの応答性を保ちます。

## ストレージ配置、バックアップ、データライフサイクルの連携

データベースとオブジェクトストレージは一体の構成として選びます。運用記録は**Cloud SQL**、**AlloyDB**、**Spanner**、**Bigtable**、**Firestore**に保存します。領収書、PDF、高解像度画像、動画など大きなバイナリ添付は**Cloud Storage**バケットに置き、データベース行には軽量な参照やURLを保存します。データベースのバックアップが小さく速くなり、Cloud Storageは耐久性、ライフサイクル階層化、CDN配信を担います。

どの選択でも、ライブトラフィックを移す前に**リージョンのデータ所在地**と**高可用性**の設定が規制要件や顧客の期待に合うか確認します。マネージドレプリケーションはハードウェア障害への対応を支援しますが、誤削除やスキーマエラーには、分離した復旧プロジェクトで定期的にテストする自動バックアップが必要です。

## マネージドデータサービスが市場投入を早める理由

VM上でデータベースクラスターを自社運用すると、経験豊富なエンジニアがカーネル更新、ストレージ拡張、フェイルオーバーテスト、深夜の呼び出しに時間を取られます。**フルマネージド**および**サーバーレス**のGoogle Cloudデータサービスを採用すれば、差別化につながらない運用負荷をGoogleへ移し、顧客体験、分析レポート、AI対応データパイプラインへ社内時間を使えます。

移行前に各データベースの4項目を記録します。**総サイズ**、**ピーク時の秒間トランザクション数**、**許容停止時間**、**エンジン互換性**です。この4つの測定値があれば、Cloud SQL、AlloyDB、Spanner、Bigtable、Firestore、BigQueryの候補について、長い概念実証をせずに多くの選定議論を解決できます。利用者数、地域、分析要件が変化するため、選定を毎年見直します。

データベースを選ぶときは、**エクスポートと相互運用の経路**も確認します。標準SQLエンジンのCloud SQL、AlloyDB、Spanner、BigQueryは既存BI、移行ツール、災害復旧パイプラインと連携しやすく、切替コストを抑えられます。構成を一貫して記録しておくと、ワークロード拡大後の運用引き継ぎも明確になります。

:::predict 開発者が5 MBのホテル写真をCloud SQL PostgreSQLの列に直接保存し、本番インスタンスで10年分のマーケティング集計も実行したいと言っています。より適切な選択肢を2つ挙げてください。
メディアファイルは**Cloud Storage**へ移し、Cloud SQLにはオブジェクトURLやメタデータだけを保存します。過去の売上レコードは**BigQuery**へ複製し、ライブ取引に負荷をかけず、サーバーレスウェアハウスで分析します。
:::

:::warning Spannerを過剰に選んだり、BigQueryをOLTPに誤用したりしない
**Spanner**はグローバルなマルチリージョン水平スケールに適します。小規模なリージョン内CRMでは、要件に合う**Cloud SQL**より複雑で高コストになる場合があります。逆に、**BigQuery**をライブ取引のチェックアウト用データベースにしないでください。
:::

:::exam-lens Cloud Digital Leader が cdl-2.2 で問う内容
プロダクトごとの判断語を覚えます。**Cloud SQL** (マネージドMySQL/PostgreSQL/SQL Server)、**AlloyDB** (高性能PostgreSQLと混合分析)、**Spanner** (グローバル水平リレーショナルスケール)、**Bigtable** (大規模で低遅延なNoSQL時系列/IoT)、**Firestore** (サーバーレスNoSQLドキュメントとモバイルのオフライン同期)、**BigQuery** (サーバーレスSQLデータウェアハウス)、**Cloud Storage** (非構造化オブジェクトストレージ)です。
:::
