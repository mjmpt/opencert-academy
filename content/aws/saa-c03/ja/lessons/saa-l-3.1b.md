---
id: saa-l-3.1b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.1]
lang: ja
title: "S3 パフォーマンス、ハイブリッドストレージ、データ移動: Storage Gateway、DataSync、Transfer Family"
summary: "継続的なハイブリッドアクセス、パートナー転送、大規模移行を切り分け、Amazon S3 性能と転送スループットを検証します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/optimizing-performance.html
    title: "Best practices for optimizing Amazon S3 performance"
    checked: 2026-12-23
    expect: ["partitioned prefix", "503"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/upload-objects.html
    title: "Uploading S3 objects"
    checked: 2026-12-23
    expect: ["50 tb", "5 gb"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/qfacts.html
    title: "Amazon S3 multipart upload limits"
    checked: 2026-12-23
    expect: ["48.8 tib", "10,000"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/transfer-acceleration-examples.html
    title: "Enabling and using S3 Transfer Acceleration"
    checked: 2026-12-23
    expect: ["use_accelerate_endpoint", "s3-accelerate.amazonaws.com"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/selecting-content-from-objects.html
    title: "Querying data in place with Amazon S3 Select"
    checked: 2026-12-23
    expect: ["no longer available to new customers"]
  - url: https://docs.aws.amazon.com/storagegateway/latest/userguide/WhatIsStorageGateway.html
    title: "What is AWS Storage Gateway?"
    checked: 2026-12-23
    expect: ["storage gateway", "file gateway"]
  - url: https://docs.aws.amazon.com/datasync/latest/userguide/choosing-task-mode.html
    title: "Choosing an AWS DataSync task mode"
    checked: 2026-12-23
    expect: ["enhanced mode", "basic mode"]
  - url: https://docs.aws.amazon.com/transfer/latest/userguide/what-is-aws-transfer-family.html
    title: "What is AWS Transfer Family?"
    checked: 2026-12-23
    expect: ["sftp", "as2"]
  - url: https://docs.aws.amazon.com/transfer/latest/userguide/create-as2-transfer-server.html
    title: "Create a Transfer Family AS2 server"
    checked: 2026-12-23
    expect: ["vpc hosted", "amazon s3"]
  - url: https://docs.aws.amazon.com/snowball/latest/developer-guide/snowball-edge-availability-change.html
    title: "AWS Snowball Edge availability change"
    checked: 2026-12-23
    expect: ["new customers", "data transfer terminal"]
  - url: https://docs.aws.amazon.com/datatransferterminal/latest/userguide/what-is-dtt.html
    title: "What is AWS Data Transfer Terminal?"
    checked: 2026-12-23
    expect: ["reservation", "enterprise support"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 1 つのスタジオが 4 つのデータ移動課題を抱えている
ある映画スタジオは引き続きオンプレミスファイル共有で映像を編集しています。遠隔クルーが別大陸からクリップをアップロードし、パートナーは毎日 SFTP パッケージを送り、アーカイブチームは 10 ペタバイトを転送する必要があります。運用チケットは各経路の完了証跡を求めています。最新映像は全アーカイブのコピー完了前にレンダリングジョブから使える必要があります。
:::

## 各クライアントの目的を特定する

| ワークロード | 候補 | 確認事項 |
|---|---|---|
| 編集者がクラウド裏付けのローカル共有を使い続ける | S3 File Gateway | キャッシュ動作、アップロード完了、ローカルアクセス |
| 遠隔クルーが対応汎用バケットへ大容量オブジェクトを送る | S3 Transfer Acceleration とマルチパートアップロード | 標準経路と比べた所要時間、完了率、コスト |
| パートナーが既存クライアントで SFTP パッケージを送る | AWS Transfer Family | エンドポイント到達性、ID マッピング、指定場所到着 |
| 利用可能ネットワークで大アーカイブをコピーする | AWS DataSync | 実効スループット、ファイル数、権限、検証結果 |
| ネットワーク容量が期限に足りない | 回線増強または対象物理転送オプション | 提供可否、実測取込速度、搬入時間、検証 |

S3 File Gateway は NFS または SMB で共有を公開し、ローカルキャッシュ付きで S3 へ保存します。どの経路で変更され、クラウド消費者がいつ完了オブジェクトを期待すべきか決めておきます。Gateway 共有は S3 への直接書き込みをローカルファイルサーバーでの同時編集と同じにするものではありません。他インターフェースには iSCSI の Volume Gateway や仮想テープライブラリの Tape Gateway があります。

AWS Transfer Family はパートナーの SFTP 接続を処理します。プロトコル、エンドポイントタイプ、ID プロバイダー、保存先の互換性を確認してください。たとえば AS2 サーバーは S3 と VPC ホスト型エンドポイントを使います。本番導入前に使い捨て ID で拒否パスもテストしておきます。

## リクエストパターンに合わせて S3 性能を調整する

ワーカーが異なるオブジェクト群を並列読み取りできるようキープレフィックスを設計します。ドキュメントではパーティション化されたプレフィックスごとに書き込み系 3,500 リクエスト/秒以上、GET/HEAD 11,000 リクエスト/秒以上の基準率が示されています。急な新規トラフィックは初期スケーリングを上回り HTTP 503 Slow Down を返す場合があります。代表演習で並列度を段階的に上げ、ジッター付きバックオフ再試行を使用してください。

マルチパートアップロードにより大容量オブジェクトの各パートを独立して並列送信できます。現在の AWS ドキュメントでは単一 PUT 上限 5 GB、マルチパート最大オブジェクトサイズ 48.8 TiB です。クライアントの対応パートサイズと最大パート数を確認し、未完了マルチパートを破棄するライフサイクルルールも検討します。

バイト範囲 GET リクエストは必要なバイトだけを取得できます。分析向け構造化データには Athena などのクエリエンジンを評価してください。Amazon S3 Select は既存顧客には引き続き利用可能ですが、新規顧客への提供は終了しています。共有 POSIX や SMB ファイルシステムが必要な場合は対応サービスをテストしてください。

## 標準アップロード経路と高速化経路を比較する

[AWS S3 Transfer Acceleration ガイド](https://docs.aws.amazon.com/AmazonS3/latest/userguide/transfer-acceleration-examples.html) は `use_accelerate_endpoint` で高速化エンドポイントを選ぶ方法を示しています。Transfer Acceleration が有効なサンドボックス向けに別プロファイルで比較します。バケット名と使い捨てサンプルを置き換え、同じリージョンを指定してください。

```bash
aws configure set s3.use_accelerate_endpoint false --profile studio-standard
aws configure set s3.use_accelerate_endpoint true --profile studio-accelerated

time aws --profile studio-standard s3 cp sample-clip.mov \
  s3://studio-uploads-training/benchmarks/standard.mov
time aws --profile studio-accelerated s3 cp sample-clip.mov \
  s3://studio-uploads-training/benchmarks/accelerated.mov
```

遅いと報告のある遠隔拠点から実行し、ファイル・バケット・クライアント・回線を固定したまま複数回順序を入れ替えて計測します。両方のサイズと整合性を確認し、所要時間と料金見積もりを残してください。

## 実効スループットからアーカイブ移行を見積もる

DataSync は対応ロケーション間でスケジュール転送できます。エージェント要否を確認しタスクモードを選びます。Enhanced mode は一覧・準備・転送・検証を重ねて実行でき、Basic mode は順次実行で項目数クォータがあります。代表サンプルで測定し、最終差分実行の余力も見込みます。

10 ペタバイト（10 進）を実効 800 Mbps で送ると約 1 億秒（連続 3.17 年）、実効 25 Gbps でもペイロードだけで約 37 日かかります。一覧取得、小ファイルオーバーヘッド、検証、作業中差分も加算し、未レンダリング映像を優先してください。

AWS Snowball Edge は AWS の提供変更により既存顧客限定です。新規顧客は回線増強、パートナー移行、または利用可能な AWS Data Transfer Terminal を評価できます。AWS ドキュメントでは直接利用を AWS Enterprise Support 顧客に限定し、他顧客は AWS Support へ案内しています。輸送とステージング時間も計画に含めてください。

:::exam-lens インターフェース、転送パターン、期限を一致させる
Storage Gateway は継続的ハイブリッドアクセス、DataSync は対応拠点間のデータセット転送、Transfer Family はパートナーの転送プロトコルに対応します。マルチパートと Transfer Acceleration は個別アップロード性能を改善します。実効転送速度と現行の提供条件から移行経路を選んでください。
:::
