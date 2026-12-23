---
id: cdl-l-2.3
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-2.3]
lang: ja
title: "スマートな分析とストリーミング: Looker、BigQuery、Pub/Sub、Dataflow、Managed Service for Apache Spark"
summary: "Looker が管理されたデータをすべてのチームに届ける仕組み、リアルタイムのストリーミング分析が重要な理由、そして最新のデータパイプラインを構築する Google Cloud のプロダクトを説明します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/looker/docs/intro
    title: "Looker documentation introduction (Google Cloud)"
    checked: 2026-11-24
    expect: ["Looker", "LookML"]
  - url: https://cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["data warehouse"]
  - url: https://cloud.google.com/pubsub/docs/overview
    title: "What is Pub/Sub? (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Pub/Sub", "asynchronous"]
  - url: https://cloud.google.com/dataflow/docs/overview
    title: "Dataflow overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Apache Beam", "streaming"]
  - url: https://cloud.google.com/dataproc/docs/concepts/overview
    title: "Managed Service for Apache Spark on clusters overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["managed service for apache spark"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 急増料金の遅れと3週間のBI待ち行列
ライドシェア事業者では、金曜夜の苦情が続いています。需要ダッシュボードは前日のバッチ出力から夜間に一度だけ作り直すため、運転手が追う急増料金ゾーンは数時間前に消えています。さらに地域の都市運営責任者が分析チームへ都度スプレッドシートを依頼し、処理待ちは3週間です。運用責任者は2つの問題をまとめて依頼します。「数分以内にライブ需要情報を届け、指標の一貫性を壊さずに事業担当者が自分で質問に答えられるようにする」
:::

## Lookerと統制されたセルフサービス分析

**Looker**はGoogle Cloudの現代的なビジネスインテリジェンス (BI)およびデータプラットフォームです。差別化要因は**LookML**で定義する集中型の**セマンティックレイヤー**です。データエンジニアが「稼働中の乗客」「完了した乗車」「純収益」などの標準的な定義を一度宣言すると、Lookerはライブデータに対する一貫したSQLを動的に生成します。

これにより、**データの利用が民主化**されます。技術者でない管理者がSQLを書いたり分析担当へメールしたりせずに、都市ごとの切り口を調べ、フィルターを設定し、アラートを組めます。同時に、すべてのグラフが同じ統制済みLookMLモデルを参照するので各チームの数値は揃います。**BigQuery**と直接連携すると、古いCSVをPCに散らさず、新しいウェアハウステーブルをその場で照会できます。これにより次の事業機能を実現します。

- **リアルタイムダッシュボード**: イベントが届くたびにライブ指標を追跡し、経営や運用の状況を示す。
- **統制されたセルフサービス分析**: 共通の信頼できる情報源を保ちながら事業部門に分析を提供する。
- **ワークフロー連携**: しきい値アラート (Slack、メール、webhook)、定期PDF報告、顧客ポータルへの埋め込み分析を自動化する。

## リアルタイムストリーミングとバッチパイプライン

**バッチ処理**は取引を集めて定期的 (毎時、夜間など) に変換します。月次決算、給与集計、大規模な予定済みML再学習などに向きます。**ストリーミング分析**はイベント発生時に継続処理し、洞察の価値が急速に失われる場面で重要です。

- ライドシェアやeコマースの動的価格設定と需要供給調整。
- 決済完了前に不正カード利用を止める。
- 産業用センサーや車両テレメトリーによる予知保全。
- 買い物中のカートに合わせたアプリ内パーソナライズ。

基本の設計質問は簡潔です。**この回答の価値はどれだけ早く失われるか。** 数分が重要ならストリーミングを使い、翌日でよければバッチにより運用コストを抑えられる場合があります。

| パイプライン製品 | 主な役割 | 選択する状況 |
|---|---|---|
| **Pub/Sub** | 非同期でスケーラブルなイベント取り込みとメッセージング | 多くの発行元を下流コンシューマーから疎結合にする |
| **Dataflow** | 完全マネージドで自動スケールする**Apache Beam**のストリームおよびバッチ処理 | クラスター運用をせずストリーミングとバッチ変換を統一する |
| **Managed Service for Apache Spark** | マネージドApache SparkおよびHadoop基盤 (旧Dataproc) | 既存Sparkコードやチームのスキルを継続利用する |
| **BigQuery** | サーバーレス企業データウェアハウス | 大量の新しいデータをSQLで保存、照会する |
| **Looker** | 統制されたBIセマンティックレイヤー、ダッシュボード、アラート | 共通定義を使うセルフサービス報告 |

```oca-walkthrough
{
  "id": "cdl-2-3-streaming-pipeline-flow",
  "mode": "flow",
  "title": "ライドシェアのリアルタイム分析パイプライン",
  "caption": "モバイルアプリの乗車イベントが、非同期取り込み、ストリーミング変換、サーバーレスウェアハウス、統制されたBIへ進む流れを確認します。",
  "trademark": "Google Cloudスマート分析パイプラインの概念図。Google Cloud、Pub/Sub、Dataflow、BigQuery、LookerはGoogle LLCの商標です。OpenCert AcademyはGoogleと提携していません。",
  "nodes": [
    { "id": "pubsub", "label": "Pub/Sub (取り込み)" },
    { "id": "dataflow", "label": "Dataflow (変換)" },
    { "id": "bq", "label": "BigQuery (分析)" },
    { "id": "looker", "label": "Looker (BIで活用)" }
  ],
  "steps": [
    {
      "label": "1. 非同期イベント取得",
      "note": "乗客と運転手のアプリはtrip_requestedやGPSイベントをPub/Subトピックに発行します。下流の分析を待つ間、アプリが停止することはありません。",
      "activeNodes": ["pubsub"],
      "badge": "疎結合"
    },
    {
      "label": "2. ウィンドウ単位のストリーム処理",
      "note": "Dataflow (Apache Beam)が不正イベントを除外し、座標を地区へ対応付け、1分単位の需要供給を自動集計します。",
      "activeNodes": ["pubsub", "dataflow"],
      "activeEdge": "pubsub->dataflow",
      "badge": "自動スケール"
    },
    {
      "label": "3. 継続的なウェアハウス読み込み",
      "note": "整形済みの1分ごとの地区集計をBigQueryテーブルへ直接ストリーミングし、過去の乗車データとともにすぐSQLで検索できるようにします。",
      "activeNodes": ["dataflow", "bq"],
      "activeEdge": "dataflow->bq",
      "badge": "新しいデータ"
    },
    {
      "label": "4. セルフサービスBIとアラート",
      "note": "LookerはLookML指標を使ってBigQueryを直接照会します。都市運営ダッシュボードは最新状態に更新され、需要比率が2.0を超えると通知します。",
      "activeNodes": ["bq", "looker"],
      "activeEdge": "bq->looker",
      "badge": "LookML"
    }
  ]
}
```

## ストリーミングと既存Spark投資の両立

すべての分析ジョブをApache Beamへ書き換える必要はありません。ライドシェア会社が運転手評価を計算する既存の週次Apache Sparkジョブも引き継いだ場合、**Managed Service for Apache Spark**へ直接移行すれば、既存のチームスキルとオープンソースライブラリを維持できます。クラスターのプロビジョニング、スケール、保守の負担はGoogle Cloudが引き受けます。

## 現代的な分析チームで各層を運用する担当者

明確な所有権があると、公開後もストリーミング基盤を有効に使えます。**データエンジニア**はPub/Subトピック、Dataflowジョブ、Sparkワークロードを保守し、**分析エンジニア**はLookML定義を作りGitで版管理します。**ビジネス分析担当者と都市運営責任者**は統制されたダッシュボードを調べ、運用アラートを起動し、**経営層**は週次計画会議で同じ精選指標を確認します。

## オープンなApache BeamとSQLが長期的な機敏性を守る理由

オープンソースの**Apache Beam**上に構築された**Dataflow**には移植性の利点があります。バッチとストリーミングの両方を1つのプログラミングモデルで処理し、丸めやタイムゾーン規則が食い違う重複パイプラインを減らします。自動**ウィンドウ処理**では、乗客の携帯通信が一時切れてイベントが数分後に届いても、1分、5分、1時間などのまとまりに正しく集計できます (**遅着データ**)。

同様に、**Looker**から**BigQuery**を直接照会すれば、共有ドライブやメールに散らばる古い抽出ファイルをなくせます。マーケティング、財務、運用が同じライブ**LookMLセマンティックレイヤー**を確認すれば、「どの表計算が正しいか」ではなく「金曜夜の運転手配置をどう改善するか」を話し合えます。

## スマート分析のコストと鮮度を監視

リアルタイムパイプラインは24時間365日動くため、コスト統制が必要です。**Cloud Monitoring**でPub/Subのバックログ経過時間、Dataflowワーカーの自動スケール上限、BigQueryのスロットや処理バイト数にアラートを設定し、上流の再試行急増による請求を見逃さないようにします。鮮度は事業要件に合わせます。不正利用の遮断なら秒未満のレイテンシを支える継続ストリーミングが必要ですが、経営KPIなら時間ごとのマイクロバッチでもほぼ同じ価値を低コストで得られます。

アプリ提供者と分析利用者の間で**データ契約**を記録し、JSONのフィールド名、型、nullの扱いをアプリリリース前に合意します。モバイル更新でDataflowの解析やLookerダッシュボードが繁忙時に突然壊れるのを防ぎます。

## ストリーミング洞察を運用ワークフローへつなぐ

ダッシュボードの手動更新を待たなくなったときに事業価値が生まれます。**Looker**をライブ**BigQuery**テーブルへ接続すれば、運用管理者はインシデントチャットへアラートを送信し、webhookで価格を自動調整し、毎週月曜に地域責任者へモバイル対応の定期スコアカードを配信できます。**Pub/Sub**のデッドレタートピックと**Dataflow**の再試行ポリシーを組み合わせると、不正なペイロードがライブパイプラインを止めず、問題メッセージは調査用キューへ分離され、正常な乗車イベントは流れ続けます。

## チーム拡大に合わせてガバナンスとレイテンシを両立

より多くの部門が**Looker**のダッシュボードやストリーミングデータセットを使うようになったら、期待鮮度 (ライブ急増指標は1分遅延、月次財務報告は24時間ごとなど)、スキーマ変更の通知期間、エスカレーション先を記す**パイプラインSLA**を定義します。所有権を記録し四半期ごとに復旧経路を試せば、休日のピークや上流モバイル更新でも**スマート分析**を信頼できます。レイテンシ、エラー数、クエリ費用を毎月一緒に追い、分析を速く経済的に保ちます。

:::predict プロダクト責任者が、生の運転手位置イベントをBigQueryだけに保存すべきか、先にPub/SubとDataflowを通すべきか尋ねました。なぜPub/SubとDataflowの組み合わせがよいのですか？
**Pub/Subは発行元を分析負荷から疎結合にし**、コンサート後の急増でもモバイルアプリが要求を落とさないようにします。**Dataflow**はイベントをその場で検証、補完、集計してから、整形済みの1分集計を**BigQuery**へ書き込みます。
:::

:::warning 重複スプレッドシート出力やPub/Subと処理の混同を避ける
**Pub/Sub**はメッセージを移動、バッファリングしますが、結合、ウィンドウ集計、スキーマ整形は行いません。それは**Dataflow**の役割です。BigQueryテーブルを多くのPC用ファイルに出力すると、部門間でKPIが再び食い違います。
:::

:::exam-lens Cloud Digital Leaderがcdl-2.3で問う内容
**Looker**と**LookML**が指標のずれを防ぎながら統制データを広く使えるようにする理由を説明します。**バッチとストリーミング**を比較し、**Pub/Sub** (メッセージングと取り込み)、**Dataflow** (Apache Beamによるストリーミングとバッチ処理)、**Managed Service for Apache Spark** (既存Spark/Hadoopワークロード)、**BigQuery** (ウェアハウス)、**Looker** (BI)をパイプライン上の役割に対応付けます。
:::
