---
id: pca-l-1.2c
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-1.2]
lang: ja
title: "Google Cloudでのバックアップと復旧の設計"
summary: "RTOとRPOを満たすバックアップと災害復旧を設計する方法を説明します。バックアップと災害復旧サービス、スナップショット、データベースのバックアップとレプリカ、ストレージの保護、リージョンをまたぐコールド、ウォーム、ホットの災害復旧パターンを扱います。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/architecture/dr-scenarios-planning-guide
    title: "Disaster recovery planning guide (Google Cloud)"
    checked: 2026-11-24
    expect: ["recovery time objective"]
  - url: https://cloud.google.com/backup-disaster-recovery/docs/concepts/backup-dr
    title: "Backup and DR Service overview (Google Cloud)"
    checked: 2026-11-24
    expect: ["backup"]
  - url: https://cloud.google.com/storage/docs/storage-classes
    title: "Cloud Storage storage classes"
    checked: 2026-11-24
    expect: ["nearline", "coldline"]
  - url: https://cloud.google.com/sql/docs/introduction
    title: "Cloud SQL overview"
    checked: 2026-11-24
    expect: ["cloud sql"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief リージョンDB障害訓練でバックアップとリストア目標を検証する
物流ソフトウェアの会社は、経路計画のSaaSを`europe-west3`のGoogle Cloudでホストしています。ある顧客との契約では、リージョン規模の災害に対してRPOを15分、RTOを4時間とすること、そして誤削除やランサムウェアから35日間保護することが新たに求められています。現在、同社はCloud SQLの高可用性と「クラウドがバックアップを取ってくれる」という前提に頼っています。監査人が復元テストの結果を見せるよう求めましたが、結果はありません。アーキテクトは、復旧戦略を設計し、それが機能することを示さなければなりません。
:::

## RPOとRTOに合わせてバックアップ、複製、災害復旧を設計する

### RTO、RPO、コストの曲線

**目標復旧時間（RTO）**は、アプリケーションが利用できなくなってもよい時間です。**目標復旧時点（RPO）**は、許容できるデータの損失を時間で測ったものです。Googleの災害復旧計画ガイドは、さまざまなパターンを説明しています。RTOとRPOが小さくなるほど、コストと複雑さは増えます。すべてに1つの目標を当てはめるのではなく、アプリケーションごとに事業側と目標を設定してください。

### 災害復旧のパターン

| パターン | 災害復旧のリージョンで動いているもの | 一般的なRTO | コスト |
|---|---|---|---|
| コールド | 何も動いていない。バックアップとイメージは、そのリージョンまたはマルチリージョンのストレージに保存されている。必要になったときにコードからインフラを作成する | 数時間から1日 | 最も低い |
| ウォーム | 規模を縮小したコピーが動いている。データのレプリカと少数のインスタンス | 数分から数時間 | 中程度 |
| ホット | 完全なコピーが動いており、トラフィックを受けられる。多くはアクティブ-アクティブ | ほぼゼロから数分 | 最も高い |

インフラストラクチャ・アズ・コードは、コールドとウォームのパターンを実用的にします。災害復旧の環境をTerraformで1時間以内に再作成できるなら、それを動かし続ける必要はありません。

### コンピュートのバックアップ

- **永続ディスクのスナップショット**は増分で、スナップショットのスケジュールで定期実行でき、マルチリージョンまたは特定のリージョンの場所に保存できます。
- **マシンイメージ**は、VM全体（構成とディスク）を取得します。
- **バックアップと災害復旧サービス**は、Compute Engine、データベース、その他のワークロードのバックアップポリシーを一元管理します。また、保持期間を強制するバックアップボールトを提供し、保持期間が終わる前にはバックアップを削除できないようにします。これにより、ランサムウェアや悪意のある管理者から保護されます。

### データベースのバックアップとレプリカ

- **Cloud SQL**: トランザクションログを使ったポイントインタイムリカバリを備えた、自動の日次バックアップ。オンデマンドのバックアップ。高可用性（別ゾーンの同期スタンバイ）。リージョン規模の災害時に昇格できる**クロスリージョンの読み取りレプリカ**。
- **Spanner**: マルチリージョン構成はリージョン間で同期的に複製されます。バックアップとポイントインタイムリカバリは、論理エラーから保護します。
- **FirestoreとBigtable**: マネージドのレプリケーションの選択肢と、スケジュールされたバックアップ。
- **BigQuery**: タイムトラベルとフェイルセーフの期間が、最近のデータを保護します。データセットのコピーとクロスリージョンのレプリケーションは、リージョンの喪失から保護します。

レプリケーションはインフラの障害から保護し、バックアップは論理的な破損、不正なデプロイ、削除から保護します。レプリケーションは、そうした破損や削除もコピーしてしまいます。

### ストレージの保護

Cloud Storageは、**デュアルリージョンとマルチリージョン**の場所（データを2か所以上に置く）、**オブジェクトのバージョニング**、**ソフトデリート**（削除されたオブジェクトを保持期間の間残す）、**保持ポリシー**、**バケットロック**（保持期間が終わる前にはオブジェクトを削除できない）でオブジェクトを保護します。アーカイブとColdlineのクラスは、アクセスがまれな長期のバックアップコピーに適しています。

### テスト

復元テストのない災害復旧計画は、仮説にすぎません。定期的なテストを予定してください。データベースをある時点に復元する、コードからリージョンを再構築する、レプリカをフェイルオーバーさせる、などです。実際のRTOとRPOを測定し、記録します。

### 災害復旧のランブックを書く

ランブックは、設計を、誰かが午前3時にストレスを受けながらでも従える手順に変えます。災害を宣言する人、復旧の順序（まずIDとネットワーク、次にデータ、次にアプリケーション、最後にDNS）、正確なコマンドやパイプラインのジョブ、各手順の後の確認、顧客への連絡計画、主リージョンが復旧したあとに元に戻す方法を定めます。主リージョンと通常のツールが使えないときにも到達できる場所に保管し、テストのたびに更新してください。

```oca-lab
{
  "id": "pca-l-1-2c-dr-strategy",
  "type": "branch",
  "title": "RTOとRPOに合うDR構成を選択する",
  "prompt": "病院プラットフォームはリージョン障害時にRTO 5分未満、RPOほぼゼロを要求します。",
  "trademark": "Google Cloud Professional Cloud Architect 試験ガイドに基づくブラウザシミュレーションラボです。Google Cloud および gcloud は Google LLC の商標です。OpenCert Academy は Google LLC と提携していません。",
  "start": "tier",
  "nodes": {
    "tier": {
      "prompt": "RTO 5 分、RPO ほぼゼロの目標に向けて、最初にどの復旧方式を試しますか。",
      "choices": [
        {
          "label": "リージョン間のアクティブ アクティブ構成、自動トラフィック切り替えとレプリケーション",
          "next": "test",
          "verdict": "best",
          "outcome": "時間内にトラフィックが切り替わり、レプリカが十分に最新であれば目標を満たせる可能性がある",
          "explain": "訓練で復旧時間とデータ損失を測定してください。継続レプリケーションでも遅延は発生し得ます。"
        },
        {
          "label": "Archiveストレージから手動復元するコールドバックアップ",
          "verdict": "avoid",
          "outcome": "手作業による環境構築、復元、検証、通信切り替えを 5 分で完了するのは困難",
          "explain": "Cloud Storage Archive はオンラインでアクセスできます。この構成ではバックアップからアプリを復旧する時間が問題になります。"
        }
      ]
    },
    "test": {
      "prompt": "DR構成が実際にSLAを満たすことを証明するものは何ですか。",
      "choices": [
        {
          "label": "実復旧時間とデータ鮮度を測る自動・定期フェイルオーバー訓練",
          "verdict": "best",
          "outcome": "検証証拠によりRTO/RPO適合を確認できる",
          "explain": "未訓練のDR計画は実災害で失敗しがちです。"
        },
        {
          "label": "作成済みの構成図のみに依存する",
          "verdict": "avoid",
          "outcome": "クォータやIAMの不備が本番障害時に初めて発覚する",
          "explain": "定期訓練が復旧検証に不可欠です。"
        }
      ]
    }
  }
}
```

## Verify failover procedures through automated recovery tests

The architect's design for the route-planning SaaS:

1. **Database**: Cloud SQL for PostgreSQL with high availability in `europe-west3`, point-in-time recovery enabled with 7 days of logs, and a cross-region read replica in `europe-west1`. Replication lag is monitored with an alert if it exceeds 5 minutes, which protects the 15-minute RPO.
2. **Backups against deletion and ransomware**: Backup and DR Service policies for the database and VMs with 35-day retention in a backup vault with enforced retention; backups are stored in a different project with separate administrators.
3. **Application tier**: stateless services on GKE; the DR region's cluster definition exists in Terraform and can be created in about 40 minutes (warm pattern for data, cold pattern for compute).
4. **Files**: customer uploads in a dual-region bucket covering both regions, with object versioning and soft delete.
5. **DNS failover**: Cloud DNS with a low TTL and a runbook to switch the global load balancer backends.

Key commands from the runbook:

```bash
# Promote the cross-region replica during a regional disaster
gcloud sql instances promote-replica routes-db-replica-ew1

# Point-in-time restore after a bad deployment (to a new instance)
gcloud sql instances clone routes-db routes-db-restore \
  --point-in-time="2026-11-24T08:15:00Z"
```

最初の災害復旧テストでは、レプリカを昇格させ、TerraformからGKEクラスタを作成するまでに2時間10分かかり、データ損失は3分でした。監査人には、そのテストの報告書が渡されます。

誤ったDELETE文はレプリカにも即座に伝播します。連続複製と別プロジェクト保管のポイントインタイムバックアップを併用してください。

:::predict バケットの誤削除やランサムウェア上書きからデータを守るCloud Storage機能はどれですか。
Object Versioningと保持ポリシー（Bucket Lock）および不変バックアップの組み合わせが、不正削除や改ざんを防ぎます。
:::

:::warning 同期レプリケーションだけで論理破損も防げると仮定しない
- **高可用性を災害復旧計画と呼ぶこと。** Cloud SQLの高可用性は、ゾーンの障害から保護するのであって、リージョン規模の災害やデータの破損から保護するものではありません。
- **本番と同じプロジェクトおよびリージョンにバックアップを置くこと。** 攻撃者やリージョンの事象が、両方を消すことがあります。分けてください。
- **レプリケーションをバックアップの代わりにすること。** 削除や破損も複製されます。ポイントインタイムのバックアップと保持されたバックアップを残してください。
- **災害復旧のリージョンにインフラのコードがないこと。** 手作業での再構築は時間がかかり、ストレスの下で失敗します。
- **復元をテストしないこと。** 復旧時間が分からないと、契約を守れません。テストして記録してください。
- **すべてのアプリケーションに1つのRTOを設定すること。** 重要度の低いシステムに過剰な費用をかけ、重要なシステムの保護が不十分になります。アプリケーションごとに目標を設定してください。

- **アプリケーションの外側の依存関係を忘れること。** IDプロバイダー、DNS、シークレット、コンテナイメージ、CIパイプラインも、災害復旧のリージョンで利用できる必要があります。それらを一覧にして、テストに含めてください。
:::

:::exam-lens 事業SLAに合うコールド、ウォーム、ホットDRパターンを選ぶ
- RTOとRPOを、コールド、ウォーム、ホットの災害復旧パターンに変換する。
- Compute Engine、Cloud SQL、Spanner、BigQuery、Cloud Storageに合った、バックアップと復旧の機能を選ぶ。
- レプリケーション（可用性）と、論理エラーからの復旧のためのバックアップを区別する。
- 削除やランサムウェアへの保護と、定期的な災害復旧テストを推奨する。

主なポイント:

- アプリケーションごとのRTOとRPOが、災害復旧のパターンとそのコストを決める。
- スナップショット、マシンイメージ、バックアップと災害復旧サービスがコンピュートを守り、データベースのバックアップとレプリカがデータを守る。
- デュアルリージョンのストレージ、バージョニング、ソフトデリート、保持がオブジェクトを守る。
- バックアップは本番から切り離し、削除から保護する。
- 復元をテストし、実際の復旧時間を記録する。
:::
