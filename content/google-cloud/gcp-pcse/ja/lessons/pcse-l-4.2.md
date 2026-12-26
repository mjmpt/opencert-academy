---
id: pcse-l-4.2
exam: gcp-pcse
exam_version: English exam guide PDF, no version number or date printed (guide mentions securing AI workloads and Gemini Enterprise Agent Platform)
objective_ids:
- pcse-4.2
lang: ja
title: ロギング、モニタリング、検出の構成
summary: Cloud Audit Logs、VPCフローログ、Cloud NGFWログ、Packet Mirroring、Cloud IDS、Log Analytics、集約ログシンク、安全なログアクセス、外部SIEMエクスポート、Security Command Centerを構成します。
origin: ai-draft
sources:
- url: https://cloud.google.com/logging/docs/audit
  title: Cloud Audit Logs overview (Google Cloud)
  checked: 2026-12-08
  expect:
  - cloud audit logs
- url: https://cloud.google.com/logging/docs/routing/overview
  title: Route log entries (Google Cloud)
  checked: 2026-12-08
  expect:
  - sinks
- url: https://cloud.google.com/logging/docs/log-analytics
  title: Analyze logs using Logs Explorer and Observability Analytics (Google Cloud)
  checked: 2026-12-08
  expect:
  - logs explorer
  - observability analytics
- url: https://cloud.google.com/vpc/docs/using-flow-logs
  title: Configure VPC Flow Logs (Google Cloud)
  checked: 2026-12-08
  expect:
  - vpc flow logs
- url: https://cloud.google.com/vpc/docs/packet-mirroring
  title: Packet Mirroring (Google Cloud)
  checked: 2026-12-08
  expect:
  - packet mirroring
- url: https://cloud.google.com/intrusion-detection-system/docs/overview
  title: Cloud IDS overview (Google Cloud)
  checked: 2026-12-08
  expect:
  - cloud ids
- url: https://cloud.google.com/security-command-center/docs/concepts-security-command-center-overview
  title: Security Command Center overview (Google Cloud)
  checked: 2026-12-08
  expect:
  - security command center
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
インシデント対応チームが本番GKEクラスタからの不審なアウトバウンド接続を調査していますが、4つの盲点に突き当たりました。Cloud StorageとBigQueryでData Access監査ログが一度も有効化されておらず、どのオブジェクトが読み取られたかをチームが特定できないこと、本番サブネット上でVPCフローログとCloud NGFWファイアウォールロギングがオフになっていること、プロジェクトEditorアクセス権を持つ攻撃者がアプリケーションプロジェクト内のログを削除しようとしたこと、そしてSOCの外部SIEM（Splunk / Google SecOps）がリアルタイムのGoogle Cloudテレメトリを一切受信していないことです。改ざん耐性のあるロギング、ネットワークテレメトリ、脅威検出アーキテクチャを設計する必要があります。
:::

## 押さえておくべきこと

### Cloud Audit LogsとData Accessログ

**Cloud Audit Logs**は、Google Cloud全体で誰が、何を、どこで、いつ行ったかを記録します。

- **Admin Activity（管理アクティビティ）**: デフォルトで有効、無効化不可、取り込み料金無料、`_Required`ログバケットに**400日間**保持されます。リソースやIAMポリシーを作成、変更、構成するAPI呼び出しを記録します。
- **System Event（システムイベント）**: デフォルトで有効、無効化不可、無料、`_Required`に**400日間**保持されます。Googleが開始したシステムアクション（VMのライブマイグレーションなど）を記録します。
- **Policy Denied（ポリシー拒否）**: デフォルトで有効（`_Default`バケット、30日間）、セキュリティポリシー（VPC Service ControlsやIAM拒否ポリシー違反など）によりGoogle Cloudサービスがアクセスを拒否したときに記録します。
- **Data Access（`ADMIN_READ`、`DATA_READ`、`DATA_WRITE`）**: ログ量とコストが大きいため、ほとんどのサービスで**デフォルトは無効**です（デフォルトでData Accessをログに記録するBigQueryを除く）。フォレンジックやコンプライアンス上、誰がデータを読み書きしたかを知る必要がある場合は、機密サービス（Cloud Storage、Cloud KMS、Secret Manager、IAM）で明示的に有効にする必要があります。注意: Data Accessログは`_Default`（延長またはルーティングしない限りデフォルト保持期間30日間）に出力されます。

### ネットワークロギングとディープパケットインスペクション

Google Cloudは4つの補完的なネットワーク可視化レイヤーを提供しています。

- **VPCフローログ**: サブネットごとに有効化します。L3/L4フローメタデータ（5タプル、バイト数、パケット数、VM/GKEアノテーション、レイテンシ）をサンプリングします。オーバーヘッドが低く、ラテラルムーブメント、ポートスキャン、異常なエグレス量の検出に最適です。サンプリングレート（`--logging-flow-sampling`）と集計間隔（`--logging-aggregation-interval`）を構成して、可視性とログ量のバランスを取ります。
- **Cloud NGFW / ファイアウォールルールのロギング**: ファイアウォールルールまたはファイアウォールポリシールールごとに有効化します。その特定のルールによって許可または拒否された各TCP/UDP接続を記録し（`--enable-logging`）、オプションでコスト削減のためにメタデータを省略（`exclude-all`）できます。監査中にファイアウォールルールのヒットを証明するのに最適です。
- **Packet Mirroring**: ミラーリングされたサブネットインスタンスまたはタグからVPC内の内部ロードバランサーコレクターVMへ、完全なネットワークパケット（ペイロード + ヘッダー）をクローンします。ディープパケットキャプチャ（`pcap`）フォレンジックやサードパーティのNDRアプライアンスが必要な場合に不可欠です。
- **Cloud Intrusion Detection System（Cloud IDS）**: 内部でPacket Mirroringを使用してマネージド型のゾーンエンドポイントとしてデプロイされる、Palo Alto Networks搭載のGoogle管理侵入検知サービスです。VPCトラフィック内のマルウェア、スパイウェア、コマンドアンドコントロール（C2）、エクスプロイトのシグネチャを検出し、**Security Command Center**に直接アラートを表示します。

### 効果的なロギング戦略と集約シンクの設計

プロジェクトオーナーがローカルログを無効化または削除するのを防ぎ、分析を一元化するには次のようにします。

- **組織またはフォルダレベルの集約シンク**: `--include-children`を指定して集約ログシンクを作成し、すべての子プロジェクトのログが専用の**セキュリティロギングプロジェクト**（アプリケーションチームの書き込み/削除権限がゼロで、セキュリティ管理者が所有）へ一元的にルーティングされるようにします。
- **シンクの送信先**:
  - **Cloud Loggingバケット**（バケット上で**Log Analytics / Observability Analytics**をアップグレード）: データを複製せずにCloud Logging内でSQLを使用して膨大なログ量を直接クエリし、WORM不変性のために**バケットロック**保持ポリシーを適用します。
  - **BigQuery**: 長期的なSQL分析および脅威インテリジェンステーブルとの結合。
  - **Cloud Storage**: オブジェクトライフサイクル管理とバケットロックを備えた低コストのコールドアーカイブ保持（数年間）。
  - **Pub/Sub**: DataflowまたはネイティブのPub/Subコネクタを介して、外部**SIEM**プラットフォーム（Splunk、QRadar、Microsoft Sentinel、Google Security Operations）へリアルタイムストリーミングします。
- **ログへの安全なアクセス**: 集約Cloud Loggingバケット上の**ログビュー**を使用して、アプリケーションチームには自プロジェクトのログ（`_AllLogs`またはフィルタリングされたビュー）への読み取りアクセス権のみを付与しつつ、セキュリティアナリストがすべてを閲覧できるようにします。バケットロックとIAM拒否ポリシーを使用して、誰による監査証跡の削除も防止します。

### Security Command Center（SCC）とインシデント対応

**Security Command Center（SCC）**は、Google Cloudの一元化されたCloud Security Posture Management（CSPM）および脅威検出プラットフォームです。

- **Security Health Analytics（SHA）**: 構成ミス（パブリックバケット、オープンなRDP/SSH、OS Login無効、未ローテーションのKMS鍵、デフォルトサービスアカウント）を検出する組み込みの態勢スキャナー。
- **Event Threat Detection（ETD）**: Cloud Audit LogsとVPCフローログをほぼリアルタイムで分析し、クリプトマイニング、認証情報の持ち出し、異常なIAM付与、マルウェアC2トラフィックなどのアクティブな脅威を検出します。
- **Container Threat Detection（CTD）**および**VM Threat Detection（VMTD）**: ゲストエージェントをインストールすることなく、GKEおよびCompute Engineでリバースシェル、改ざんされたバイナリ、クリプトマイナー、カーネルルートキットを検出するカーネル/ハイパーバイザーレベルのランタイムモニター。
- **Cloud Infrastructure Entitlement Management（CIEM）**および**攻撃パスシミュレーション**（SCC Enterprise）: 価値の高いアセットにつながる危険な組み合わせをマッピングします。
- **自動是正**: Pub/Sub通知経由でSCC検出結果をCloud Run関数またはSecurity Operations SOARプレイブックにルーティングします（たとえば、侵害されたサービスアカウントキーの自動無効化や、感染したVMへの隔離ファイアウォールタグのアタッチ）。

### Google Cloudネットワークおよび監査テレメトリの比較

| テレメトリソース | キャプチャ内容 | ストレージ / デフォルト保持期間 | 最適なユースケース |
|---|---|---|---|
| Admin Activity監査ログ | コントロールプレーンの作成、更新、IAM変更 | `_Required`バケット（400日） | 構成およびIAM変更の監査 |
| Data Access監査ログ | データオブジェクト、シークレット、KMSへの読み取り/書き込み | `_Default`（30日、BQを除きデフォルトオフ） | 誰がPIIを読み取り、またはシークレットを復号したかのフォレンジック |
| VPCフローログ | サブネットごとのL3/L4 5タプルフローサンプル | Cloud Logging / BigQuery | ラテラルムーブメント、スキャン、エグレス急増の検出 |
| Cloud NGFWルールロギング | 特定のファイアウォールルールに一致する接続 | Cloud Logging | 拒否されたインバウンドやルールヒット数の監査 |
| Packet Mirroring / Cloud IDS | 完全なパケットペイロード / マネージドIDSシグネチャ | コレクターVM / Cloud IDS + SCC | 深層フォレンジック`pcap`およびC2/エクスプロイトシグネチャアラート |

## 実際の仕組み

組織向けに一元化された改ざん耐性のあるロギングと脅威検出アーキテクチャをデプロイします。

まず、機密サービス（`storage.googleapis.com`、`secretmanager.googleapis.com`、`cloudkms.googleapis.com`）に対して、IAMポリシー（`auditConfigs`）経由で組織または本番フォルダレベルで**Data Access監査ログ**（`DATA_READ`、`DATA_WRITE`、`ADMIN_READ`）を有効にします。

2番目に、すべての監査ログ、フローログ、ファイアウォールログを`sec-logging-01`プロジェクト内のロックされた**Log Analytics有効Cloud Loggingバケット**にルーティングする**集約組織シンク**を作成し、さらに高重大度のセキュリティログを外部SIEM向けに**Pub/Sub**へストリーミングする2つ目の集約シンクを作成します。

```bash
# Create a centralized Log Analytics bucket with 365-day retention in the security logging project
gcloud logging buckets create org-security-logs \
  --location=global \
  --retention-days=365 \
  --enable-analytics \
  --project=sec-logging-01

# Lock the bucket retention policy so even admins cannot shorten retention or delete logs
gcloud logging buckets update org-security-logs \
  --location=global \
  --locked \
  --project=sec-logging-01

# Create an aggregated sink at the organization level capturing all child projects
gcloud logging sinks create org-central-security-sink \
  logging.googleapis.com/projects/sec-logging-01/locations/global/buckets/org-security-logs \
  --organization=123456789012 \
  --include-children

# Create a Pub/Sub topic and aggregated sink to stream security alerts to the external SIEM
gcloud pubsub topics create siem-security-events --project=sec-logging-01

gcloud logging sinks create org-siem-stream-sink \
  pubsub.googleapis.com/projects/sec-logging-01/topics/siem-security-events \
  --organization=123456789012 \
  --include-children \
  --log-filter='logName:"cloudaudit.googleapis.com" OR logName:"vpc_flows" OR logName:"ids.googleapis.com"'
```

各シンクを作成した後は、シンクの`writerIdentity`サービスアカウントに`sec-logging-01`上の`roles/logging.bucketWriter`（またはPub/Subトピック上の`roles/pubsub.publisher`）を付与することを忘れないでください。

3番目に、本番GKEサブネットで**VPCフローログ**をオンにし、重要なファイアウォールルールでロギングを有効にします。

```bash
# Enable VPC Flow Logs on the production GKE subnet with 50% sampling and 1-minute aggregation
gcloud compute networks subnets update prod-gke-subnet \
  --region=us-central1 \
  --enable-flow-logs \
  --logging-aggregation-interval=interval-1-min \
  --logging-flow-sampling=0.5 \
  --logging-metadata=include-all \
  --project=net-host-01
```

4番目に、重要な本番サブネット向けのPacket MirroringポリシーとともにVPC内に**Cloud IDS**をデプロイし（`gcloud ids endpoints create`）、Event Threat Detection（`ETD`）アラートが数秒以内に自動封じ込め（侵害されたVMの隔離やトークンの失効）をトリガーするよう**Security Command Center**のPub/Sub通知を構成します。

```oca-lab
{
  "id": "pcse-4-2-central-telemetry-review",
  "type": "branch",
  "title": "インシデント証拠のカバレッジを復旧する",
  "prompt": "インシデントの証拠を使い、中央ログの修正と適切なネットワーク可視化レイヤーを選択してください。",
  "start": "audit",
  "nodes": {
    "audit": {
      "prompt": "調査担当者は、誰がCloud Storageオブジェクトを読み取ったのか特定できません。Admin Activityログはありますが、Data Accessロギングは有効になっていませんでした。ログ管理者は何をすべきですか？",
      "choices": [
        {
          "label": "必要なCloud Storage Data Access監査ログカテゴリを有効にし、集約シンク経由でセキュリティプロジェクトにルーティングして、シンクの書き込み権限を確認する。",
          "next": "network",
          "verdict": "best",
          "outcome": "オブジェクトアクセスの証拠を保護された中央の送信先に届けられる",
          "explain": "Admin Activityはコントロールプレーンの変更を記録するもので、欠落しているオブジェクト読み取りイベントは記録しません。Data Accessの設定と正常に動作する中央ルートによって、証拠の生成と配信の両方に対処できます。"
        },
        {
          "label": "既存のAdmin Activityバケットの保持期間を延ばし、オブジェクト読み取りを再度検索する。",
          "verdict": "avoid",
          "outcome": "存在しないイベントカテゴリは引き続き記録されない",
          "explain": "保持期間を延ばすと、存在するレコードを長く保存できます。サービスで有効にされていなかったData Accessイベントが新たに作られることはありません。"
        }
      ]
    },
    "network": {
      "prompt": "インシデントのタイムラインを作るため、まずサンプリングされた接続先とバイト数が必要です。ペイロードの証拠は求められていません。この要件に合う可視化レイヤーはどれですか？",
      "choices": [
        {
          "label": "すべてのネットワーク調査に完全なパケットキャプチャが必要なため、直ちにPacket Mirroringをデプロイする。",
          "verdict": "avoid",
          "outcome": "選択した収集範囲が証拠の要求より広い",
          "explain": "ここでの問いはフローメタデータに関するものです。Packet Mirroringはパケットをコレクターに複製し、この初期段階の証拠収集には不要な運用要件と容量要件を追加します。"
        },
        {
          "label": "対象サブネットでVPC Flow Logsを有効化して調整し、記録をアプリケーションログおよびインシデントの時間帯と照合する。",
          "verdict": "best",
          "outcome": "タイムライン分析に適した接続メタデータをチームが得られる",
          "explain": "Flow Logsは接続先、ポート、通信量などのサンプリングされたネットワークメタデータを提供します。アプリケーション記録と照合すれば、問いに合った収集範囲を保ちながら状況を補足できます。"
        }
      ]
    }
  },
  "trademark": "Google Cloudのロギングとネットワーク可視化に関する例示的な演習です。Google CloudはGoogle LLCの商標です。OpenCert AcademyはGoogleと提携しておらず、Googleから推奨も受けていません。"
}
```

:::warning よくある落とし穴
- **送信先に対するログシンクの`writerIdentity`権限付与を忘れること。** シンクを作成すると一意の`writerIdentity`サービスアカウントが返されます。送信先に`roles/pubsub.publisher`、`roles/bigquery.dataEditor`、または`roles/logging.bucketWriter`を付与するまで、エクスポートされたログは警告なしに破棄されます。
- **組織集約シンク（`--include-children`）の代わりにプロジェクトレベルのシンクを作成すること。** プロジェクトレベルのシンクは新規作成されたプロジェクトを取りこぼし、プロジェクトオーナーによって変更されるおそれがあります。セキュリティテレメトリには必ず組織またはフォルダの集約シンクを使用してください。
- **Cloud StorageやSecret ManagerでData Access監査ログがデフォルトでオンになっていると思い込むこと。** BigQueryを除き、Data Access監査ログ（`DATA_READ`、`DATA_WRITE`）はデフォルトでオフであり、`auditConfigs`で明示的に有効にする必要があります。
- **基本的なトラフィック量チェックにVPCフローログの代わりにPacket Mirroringを有効にすること。** Packet Mirroringはネットワーク全体で完全なパケットペイロードを複製するため、帯域幅とコレクターVMのコストが発生します。接続メタデータには**VPCフローログ**を使用し、Packet Mirroring / **Cloud IDS**はディープペイロード検査とシグネチャIDSのために確保してください。
- **保持日数を確認する前にCloud Loggingバケットをロックすること。** Cloud Loggingバケットに`--locked`を設定すると、すべてのログの保持期限が切れるまで保持期間を短縮したりバケットを削除したりできなくなります。事前にコンプライアンスの保持要件を再確認してください。
:::

:::predict SOCは本番サブネットからのアウトバウンド接続をVPC Flow Logsで確認しましたが、記録にアプリケーションのペイロードは含まれていません。インシデント責任者は正確なHTTPリクエスト本文の証拠を求めています。フローログのサンプリング率を上げれば、その証拠を得られますか？
いいえ。VPC Flow Logsは接続メタデータを記録し、HTTP本文は記録しません。フローのサンプリング率を上げてもペイロードは得られません。承認された監視設計に従い、対象範囲を限定したPacket Mirroringと適切なコレクターを使ってパケット内容を調査してください。Cloud IDSはシグネチャベースの脅威検出を提供しますが、完全なHTTP本文の証拠を保証するものではありません。
:::

:::exam-lens 試験のポイント
- **Cloud Audit Logs**のデフォルトを把握する: **Admin Activity**と**System Event**は常時オン（`_Required`に400日間、無料）、**Policy Denied**はデフォルトでオン（`_Default`）、**Data Access**ログは**デフォルトでオフ**（BigQueryを除く）でありストレージコストが発生する。
- 改ざん耐性のある集約保持には**バケットロック**を備えた別の**セキュリティプロジェクト**へルーティングする**集約シンク（`--include-children`）**を選択し、Cloud LoggingでのSQLクエリには**Log Analytics**、外部SIEMへのリアルタイムストリーミングには**Pub/Sub**を選択する。
- **VPCフローログ**（L3/L4メタデータ）、**Cloud NGFWファイアウォールルールロギング**（ルールヒット監査）、**Packet Mirroring**（コレクターへの完全なL3-L7ペイロードクローン）、**Cloud IDS**（マネージド型のシグネチャベース脅威検出）を区別する。
- **Security Command Center**の機能を把握する: **Security Health Analytics**（構成ミス）、**Event Threat Detection**（ログベースのランタイム脅威）、**Container/VM Threat Detection**（エージェントレスのランタイムカーネル/ハイパーバイザー検出）、およびPub/Sub経由の自動是正。
:::

## まとめ

- データの読み取りと書き込みがフォレンジック証跡に残るよう、Cloud Storage、Cloud KMS、Secret Managerなどの機密サービスでData Access監査ログを明示的に有効にします。
- 集約シンク（`--include-children`）を使用して組織またはフォルダからログを一元的にルーティングし、ロックされたCloud Loggingバケット（Log Analytics / Observability Analytics対応）、BigQuery、Cloud Storage、または外部SIEM向けのPub/Subへ送信します。
- VPCフローログ、ファイアウォールルールロギング、Packet Mirroring、マネージドCloud IDSを組み合わせてネットワークの可視性を多層化します。
- Security Command Center（SHA、ETD、CTD、VMTD）と自動Pub/Sub通知を使用して、クラウドの脅威を迅速に検出して対応します。
