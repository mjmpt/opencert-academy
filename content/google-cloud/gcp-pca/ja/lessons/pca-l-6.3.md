---
id: pca-l-6.3
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-6.3]
lang: ja
title: "本番環境でのデプロイとリリース管理"
summary: "Google Cloudでリリースを管理する方法です。リリースの計画、Cloud Deployとトラフィック分割による段階的デリバリー、フィーチャーフラグ、ロールバックの戦略、変更の時間帯、リリースのメトリクスを扱います。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/deploy/docs/overview
    title: "Cloud Deploy overview"
    checked: 2026-11-24
    expect: ["cloud deploy"]
  - url: https://cloud.google.com/run/docs/overview/what-is-cloud-run
    title: "What is Cloud Run"
    checked: 2026-11-24
    expect: ["cloud run"]
  - url: https://cloud.google.com/artifact-registry/docs/overview
    title: "Artifact Registry overview"
    checked: 2026-11-24
    expect: ["artifact registry"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief カナリアのエラー急増を検知し不良リリースを自動ロールバックする
ある配車サービス企業は、乗客向けアプリのバックエンドを週2回リリースしています。最近のリリースでインシデントが2件起きました。1つは、誰も気づくまでに40分間、ある都市の決済を壊しました。もう1つは、古いバージョンが必要としていた列をデータベースの変更が削除していたため、ロールバックができませんでした。エンジニアリングの責任者は、問題のあるリリースの影響を抑え、ロールバックを常に可能にし、事業部門が都市ごとに機能を立ち上げられるリリース管理を求めています。
:::

## ブルー/グリーン、カナリア、ローリングデプロイを管理する

### リリースとデプロイの違い

**デプロイ**は、新しいコードをインフラストラクチャに置くことです。**リリース**は、変更を利用者に見せることです。両者を(フィーチャーフラグと段階的デリバリーを使って)分離すると、頻繁にデプロイし、慎重にリリースできます。

### 段階的デリバリー

- **カナリア**: 新しいバージョンに少量のトラフィックを送り、SLOを監視してから、増やします。
- **青/緑**: 古いバージョンを動かし続け、すべてのトラフィックを一度に切り替えます。すぐに切り戻せます。
- **ローリング**: インスタンスを少しずつ置き換えます。
- **リングまたはコホートのリリース**: まず社内の利用者に、次に1つの都市またはリージョンに、そして最後に全員にリリースします。

Google Cloudでは、GKEとCloud Runのカナリアと検証を伴う**Cloud Deploy**のデリバリーパイプライン、タグ付きのURLとパーセンテージによるトラフィック分割を備えた**Cloud Runのリビジョン**、**GKE Gatewayのトラフィック分割**、VMのためのMIGのカナリア更新を使います。

### フィーチャーフラグ

フィーチャーフラグは、デプロイせずに、実行時に利用者、セグメント、リージョンごとに機能のオンとオフを切り替えます。非公開のローンチ、都市ごとのロールアウト、インシデント中の素早いキルスイッチ、実験を可能にします。フラグは少なく、短命に保ってください。機能が完全にリリースされたら、フラグは削除してください。

### ロールバックの戦略

- **コードをロールバックする**: トラフィックを前のリビジョンまたはリリースに戻します(Cloud Deployのロールバック、Cloud Runで前のリビジョンへトラフィックを戻す)。
- **前に進める(ロールフォワード)**: ロールバックのほうが難しい場合は、修正をすばやくデプロイします。
- **データベースの変更**: **拡張と縮小(expand and contract)**を使います。まず、新しい列またはテーブルを追加します(古いコードと新しいコードの両方と互換性を持たせます)。それらを使うコードをデプロイします。データを移行します。そして、どのバージョンも必要としなくなってから、古い列を後で削除します。これによって、ロールバックが可能なまま保たれます。
- Artifact Registryの、タグまたはダイジェストを付けた**不変のアーティファクト**によって、どこへロールバックするかが明確になります。

### 変更の時間帯とガバナンス

変更の中には、時間帯の指定(大規模なデータベースの移行など)と承認が必要なものがあります。日常的な低リスクの変更は、自動化されたチェックを通じて継続的に流すべきです。凍結期間(ショッピングのピーク日、試験の時期)は、事業が最も敏感なときのリスクを減らします。すべてのリリースを、バージョン、変更内容、承認者、結果とともに記録してください。

### リリースのメトリクス

**デプロイの頻度**、**変更のリードタイム**、**変更の失敗率**、**サービス復旧までの時間**を追跡します。これらによって、リリースの実践が速度と安全性を同時に向上させているかが分かります。

### リリースの準備を確認する質問

本番のリリースを承認する前に、リリースの責任者は5つの質問にすべて「はい」と答えられるべきです。同じアーティファクトがステージングでテストに合格しましたか。データベースの変更は下位互換がありますか。ロールバック先が分かっていて、テストされていますか。カナリアのSLOチェックは定義されていますか。サポートと運用は、利用者に見える変更を知っていますか。これらの質問のうち1つでも満たさないリリースは、待つか、フィーチャーフラグの後ろで出すべきです。これらの質問には1分しかかからず、リリースに関連するインシデントのほとんどを防ぎます。

### サービスをまたぐリリースの調整

1つの機能が複数のサービスにまたがる場合、すべての組み合わせが動き続けるような順序でリリースしてください。提供側を利用側より先に出します。新しいAPIのフィールドは、最初はオプションにします。すべての提供側が稼働したら、利用側をフィーチャーフラグで有効にします。各パイプラインのコントラクトテストで、提供側の変更が既存の利用側を壊さないことを確認します。

```oca-walkthrough
{
  "id": "pca-l-6-3-canary-flow",
  "mode": "flow",
  "platform": "Cloud Build & Cloud Deploy",
  "title": "自動ロールバック付きプログレッシブカナリア展開",
  "caption": "全体展開前に少量のトラフィックで新バージョンを検証します。",
  "trademark": "Google Cloud Professional Cloud Architect 試験ガイドに基づく構成図解です。Google Cloud、BigQuery、GKE、Cloud Run、Pub/Sub、Dataflow、Cloud Interconnect は Google LLC の商標です。OpenCert Academy は Google LLC と提携していません。",
  "nodes": [
    {
      "id": "build",
      "label": "Cloud Build",
      "sub": "テストと署名"
    },
    {
      "id": "reg",
      "label": "Artifact Registry",
      "sub": "不変ダイジェスト"
    },
    {
      "id": "canary",
      "label": "Canary (5%)",
      "sub": "SLO監視"
    },
    {
      "id": "full",
      "label": "全体展開 / 切り戻し",
      "sub": "100% または復旧"
    }
  ],
  "steps": [
    {
      "label": "1. ビルドと検証",
      "note": "自動テスト、脆弱性スキャン、コンテナ署名を実施します。",
      "activeNodes": [
        "build"
      ]
    },
    {
      "label": "2. 不変ダイジェスト登録",
      "note": "SHA256ダイジェスト固定でArtifact Registryへ保存します。",
      "activeNodes": [
        "reg"
      ]
    },
    {
      "label": "3. 5%カナリア配信",
      "note": "レイテンシ、5xxエラー、飽和度SLOを監視します。",
      "activeNodes": [
        "canary"
      ]
    },
    {
      "label": "4. 昇格または切り戻し",
      "note": "健全なら100%展開し、SLO悪化時は即座に切り戻します。",
      "activeNodes": [
        "full"
      ]
    }
  ]
}
```

## Automate rollback triggers using error-budget and health metrics

The architect's release design:

1. **Pipeline**: Cloud Build builds once; Cloud Deploy promotes the release through dev, staging and prod.
2. **Production strategy**: canary at 5 percent for 20 minutes, 25 percent for 20 minutes, then 100 percent; verification jobs check payment success rate and latency SLOs at each step and roll back automatically on failure.
3. **City launches**: features ship behind flags keyed by city; operations turn a feature on in Lisbon, watch metrics for a day, then enable more cities.
4. **Database rule**: schema changes only by expand and contract, reviewed by a database owner; destructive changes wait at least two releases.
5. **Freeze**: no feature releases during New Year's Eve and major events; fixes allowed with approval.

Cloud Run traffic shifting used during an incident:

```bash
# Send all traffic back to the previous good revision
gcloud run services update-traffic rider-api --region=europe-west1 \
  --to-revisions=rider-api-00187-xuz=100
# Later, test the fixed revision with a tag before shifting traffic
gcloud run services update-traffic rider-api --region=europe-west1 \
  --set-tags=candidate=rider-api-00189-pqd
```

次の問題のあるリリースは、自動ロールバックまでの6分間、リクエストの5パーセントに影響します。そして、都市のフラグのシステムによって、事業部門は、他の市場に危険を及ぼすことなく、ある市場で新しい決済手段を立ち上げられます。

### リリースを伝える

利用者とサポートチームは、何が変わったかを知る必要があります。本番のリリースごとにリリースノートを公開し、利用者に見える変更はサポートに事前に伝え、メンテナンスの時間帯を告知してください。社内では、各リリースをそのチケットとプルリクエストに結び付けてください。そうすれば、インシデントの対応者は、何がいつ出たのかを数秒で確認できます。

DB変更にはexpand-and-contractパターンを使い、アプリ切り戻しの安全性を保ってください。

:::predict カナリアリリースは一括デプロイと比べてどう影響範囲を抑えますか。
まず少数の実トラフィックだけを新バージョンへ流すことで、全面展開前に回帰を検知できます。
:::

:::warning アプリ展開と同時に不可逆なDBスキーマ削除を行わない
- **全員へ一度にリリースする。** 問題のある変更がすべての利用者に当たります。カナリアとコホートを使ってください。
- **自動チェックのないカナリア。** 人は回帰を見逃します。SLOを検証し、自動的にロールバックしてください。
- **同じリリースに含まれる破壊的なスキーマ変更。** ロールバックが不可能になります。拡張と縮小を使ってください。
- **長く残りすぎるフィーチャーフラグが多い。** コードが理解しにくくなります。ロールアウトの後にフラグを削除してください。
- **latest のような可変のタグ。** 何が動いているのかが不明確になります。ダイジェストか不変のバージョンでデプロイしてください。
- **リリースの記録がない。** インシデントの診断に時間がかかります。バージョン、変更、承認者を記録してください。

- **金曜日の夕方にリリースする。** 問題に気づいて直せる人が少なくなります。チームがカナリアを見守れる勤務時間にリリースしてください。
- **「小さい」変更のためにステージングを省略する。** 小さな構成の変更が大きなインシデントを起こします。すべての変更を同じパイプラインに通してください。
:::

:::exam-lens 安全な段階的配信と自動ロールバック戦略を設計する
- デプロイとリリースを分離し、フィーチャーフラグを使えること。
- カナリア、青/緑、ローリング、コホートのリリースを選び、Cloud Deployとトラフィック分割を使えること。
- 拡張と縮小によるデータベースの変更を含めて、ロールバックを設計できること。
- 変更の時間帯、凍結、リリースのメトリクスを適用できること。

主なポイント:

- 頻繁にデプロイし、段階的デリバリーとフラグによって慎重にリリースしてください。
- 自動の検証とロールバックが、問題のあるリリースによる被害を抑えます。
- 拡張と縮小によって、データベースの変更を元に戻せる状態に保てます。
- 不変のアーティファクトによって、ロールバック先が明確になります。
- リリースのメトリクスは、配信が速く安全になっているかを示します。
- 本番のリリースを承認する前に、5つのリリース準備の質問に答えてください。複数のサービスのリリースは、提供側が先に出て、利用側がフィーチャーフラグの後ろで続くように調整してください。
- 勤務時間にリリースし、すべての変更をパイプラインに通し、カナリアが完了するまで監視してください。
- 本番のリリースごとにリリースノートを公開してください。
:::
