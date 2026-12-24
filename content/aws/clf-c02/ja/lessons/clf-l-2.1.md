---
id: clf-l-2.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.1]
lang: ja
title: "AWS 責任共有モデル: クラウドのセキュリティとクラウド内のセキュリティ"
summary: "AWS が保護する範囲と顧客が保護する範囲、Amazon EC2・Amazon RDS・AWS Lambda・Amazon S3 で責任境界がどう変わるか、および共有コントロールについて解説します。"
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-risk-and-compliance/shared-responsibility-model.html
    title: "Shared responsibility model (AWS Risk and Compliance whitepaper)"
    checked: 2026-11-24
    expect: ["security of the cloud", "security in the cloud"]
  - url: https://aws.amazon.com/compliance/shared-responsibility-model/
    title: "Shared Responsibility Model (AWS compliance page)"
    checked: 2026-11-24
    expect: ["Security in the Cloud"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/sec-shared-responsibility.html
    title: "The shared responsibility model for security (AWS Well-Architected)"
    checked: 2026-12-24
    expect: ["guest operating system", "database engine", "Customers are responsible for managing their data"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/runtime-management-configure-settings.html
    title: "Managing Lambda runtime updates (AWS Lambda Developer Guide)"
    checked: 2026-12-24
    expect: ["Auto runtime update mode", "publishing updated base images"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_WorkingWithAutomatedBackups.BackupRetention.html
    title: "Backup retention period (Amazon RDS User Guide)"
    checked: 2026-12-24
    expect: ["backup retention period", "can't disable automated backups"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/default-bucket-encryption.html
    title: "Configuring default encryption (Amazon S3 User Guide)"
    checked: 2026-12-24
    expect: ["new objects are automatically encrypted", "AWS Key Management Service"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
---

:::brief Fintech セキュリティ監査の開始

あるフィンテックスタートアップを監査する監査人が、キックオフミーティングで 3 つの質問をしました。EC2 Web サーバーの OS パッチは誰が適用するのか。Amazon RDS インスタンスのデータベースエンジンのパッチは誰が適用するのか。顧客明細を保存する S3 バケットを公開するかどうかを決めるのは誰か。スタートアップのセキュリティリーダーは 1 週間以内に書面で回答する必要があり、監査人からは「AWS がセキュリティを担当している」という答えでは不十分だと明言されています。リーダーは、自社が利用しているサービスごとに AWS とスタートアップの責任境界を明確に示す必要があります。

:::

## Security OF the Cloud（AWS）と Security IN the Cloud（顧客）

### 1 つのモデルにおける 2 つの側面

AWS はセキュリティとコンプライアンスを 2 つの領域に分けています。

- **AWS は「クラウドのセキュリティ（Security of the Cloud）」に責任を負います。** すべての AWS サービスを動かすインフラストラクチャ（施設、物理ホスト、ネットワーク、仮想化レイヤー、および各サービスのマネージド部分を動かすソフトウェア）が対象です。
- **顧客は「クラウド内のセキュリティ（Security in the Cloud）」に責任を負います。** AWS 上に配置するものとその設定（データ、ID とアクセス設定、自社で管理する OS、ネットワークルール、アプリケーションコード、暗号化の選択）が対象です。

物理レイヤーやインフラストラクチャレイヤーを AWS が引き受けることで顧客の負担は減りますが、顧客の責任がなくなるわけではありません。AWS のハードウェア上で動作していても、バケットの設定ミスは顧客の責任です。

```oca-walkthrough
{
  "id": "clf-l-2-1-shared-resp-flow",
  "mode": "flow",
  "platform": "AWS Shared Responsibility Model",
  "title": "AWS サービスごとに変わる Security OF the Cloud と Security IN the Cloud の境界",
  "caption": "Amazon EC2 から RDS、Lambda、S3 へ進むほど AWS が管理する範囲は広がります。それでも顧客データ、IAM アクセス、暗号化の選択は顧客に残ります。",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    {
      "id": "ec2",
      "role": "インフラストラクチャ（IaaS）",
      "label": "Amazon EC2"
    },
    {
      "id": "rds",
      "role": "マネージドデータベース",
      "label": "Amazon RDS"
    },
    {
      "id": "lam",
      "role": "サーバーレス",
      "label": "AWS Lambda"
    },
    {
      "id": "s3",
      "role": "抽象化されたストレージ",
      "label": "Amazon S3"
    }
  ],
  "edges": [
    {
      "from": "ec2",
      "to": "rds",
      "label": "OS と DB エンジンの管理を AWS が引き受ける"
    },
    {
      "from": "rds",
      "to": "lam",
      "label": "ランタイムとスケーリングを AWS が管理"
    },
    {
      "from": "lam",
      "to": "s3",
      "label": "ストレージ層を AWS が管理"
    }
  ],
  "steps": [
    {
      "label": "1. Amazon EC2: 顧客がゲスト OS にパッチを適用し、Security Groups を設定する",
      "note": "AWS は施設、ホストハードウェア、ハイパーバイザーを保護します。顧客は Linux または Windows のゲスト OS にパッチを適用し、Security Groups、IAM、データ暗号化を管理します。",
      "activeNodes": [
        "ec2"
      ],
      "states": {
        "ec2": "ゲスト OS は顧客が管理"
      },
      "badge": "柔軟性が最も高く、顧客の運用範囲も広い"
    },
    {
      "label": "2. Amazon RDS: AWS が選択されたメンテナンスウィンドウ内にホスト OS と DB エンジンを更新する",
      "note": "AWS はエンジンの更新と、有効な場合の自動バックアップを運用します。顧客はメンテナンスウィンドウとバックアップの保持期間を確認し、復元を検証します。DB ユーザー、Security Groups、暗号化設定、データも顧客が管理します。",
      "activeNodes": [
        "ec2",
        "rds"
      ],
      "activeEdge": "ec2->rds",
      "states": {
        "rds": "DB エンジンは AWS が管理"
      },
      "badge": "顧客は DB のファイアウォール、暗号化、ユーザーを管理"
    },
    {
      "label": "3. AWS Lambda: AWS が基盤とマネージドランタイムを保守する",
      "note": "AWS は基盤のホストを運用します。この関数はマネージドランタイムの Auto モードを使います。コンテナイメージを使う場合は、関数の所有者が更新済みイメージから再ビルドして再デプロイします。コード、依存関係、IAM、データは顧客が管理します。",
      "activeNodes": [
        "rds",
        "lam"
      ],
      "activeEdge": "rds->lam",
      "states": {
        "lam": "コードと IAM は顧客が管理"
      },
      "badge": "パッチ対象サーバーはなくても、コードと IAM 権限は顧客の責任"
    },
    {
      "label": "4. Amazon S3: 顧客がバケットポリシー、Block Public Access、データを管理する",
      "note": "AWS はストレージを運用し、新しいオブジェクトを保管時に暗号化します。顧客は S3 Block Public Access とバケットポリシーを確認し、要件に応じて AWS KMS キーを選択し、データを分類します。",
      "activeNodes": [
        "lam",
        "s3"
      ],
      "activeEdge": "lam->s3",
      "states": {
        "s3": "データとアクセスは顧客が管理"
      },
      "badge": "データ、アクセス（IAM）、暗号化の選択は AWS に移らない"
    }
  ]
}
```

### AWS が担当する範囲

- データセンターの**物理セキュリティ**: 入退室管理、警備員、監視カメラ、環境制御。
- **ハードウェアとインフラストラクチャ**: サーバー、ストレージ機器、ネットワーク機器、およびそれらの保守と廃棄。
- **グローバルインフラストラクチャ**: リージョン、アベイラビリティーゾーン、エッジロケーション。
- **仮想化レイヤー**: ある顧客のインスタンスと別の顧客のインスタンスを分離するハイパーバイザー。
- **マネージドサービスのソフトウェア**: たとえば Amazon RDS のデータベースエンジンへのパッチ適用や AWS Lambda のランタイム。

### 顧客が担当する範囲

- **顧客データ**: 何を保存するか、誰が読み取れるか、どの暗号化設定やキーを選ぶか。
- **ID とアクセス管理**: ユーザー、ロール、ポリシー、MFA。
- 自社で管理するインスタンス上の**ゲスト OS** とソフトウェア（パッチ適用を含む）。
- **ネットワークおよびファイアウォール設定**: セキュリティグループ、ネットワーク ACL、ルート。
- **クライアント側およびサーバー側の暗号化選択**と、ネットワークトラフィックの保護。

### サービスによって動く責任境界

AWS が管理する範囲が広いサービスほど、スタックのより多くの部分を AWS が担います。ただし、顧客の責任がゼロになることはありません。

| サービス | AWS の担当範囲 | 顧客の担当範囲 |
|---|---|---|
| **Amazon EC2**（IaaS） | 物理ホスト、ハイパーバイザー、ネットワーク | ゲスト OS パッチ、インストール済みソフトウェア、セキュリティグループ、IAM、データ |
| **Amazon RDS**（マネージドデータベース） | ホスト、OS、データベースエンジンの保守、有効な場合の自動バックアップ | ユーザー、アクセス、暗号化設定、データ、保持期間の確認と復元テスト |
| **AWS Lambda**（サーバーレス） | 基盤ホスト、マネージドランタイム、スケーリング | 関数コード、依存関係、実行ロール、処理データ、コンテナ使用時のイメージ更新 |
| **Amazon S3**（オブジェクトストレージ） | ストレージインフラストラクチャ、耐久性 | バケットポリシー、ブロックパブリックアクセス設定、暗号化の選択、データ |

### 共有コントロール

一部のコントロールは双方に責任が分かれており、AWS はこれらを共有コントロールと呼んでいます。

- **パッチ管理**: AWS はインフラストラクチャにパッチを適用し、顧客はゲスト OS とアプリケーションにパッチを適用します。
- **構成管理**: AWS はインフラストラクチャ機器を構成し、顧客は OS、データベース、アプリケーションを構成します。
- **意識向上とトレーニング**: AWS は自社従業員をトレーニングし、顧客は自社従業員をトレーニングします。

また、物理および環境コントロールのように顧客が AWS からそのまま引き継ぐ**継承されたコントロール**もあります。顧客がデータセンターのドアロックを検査する必要はなく、AWS のコンプライアンスレポートに依拠できます。

### 常に顧客の責任であるもの

どのサービスを使う場合でも、**データ**、誰に**アクセス**を許可するか、そしてサービスが選択肢を提供する場合の**暗号化方式とキー**の 3 つは常に顧客に残ります。これがモデルを覚える最も短い方法です。

## 継承、共有、顧客固有のコントロール

セキュリティリーダーは監査人への回答を責任マトリクスとしてまとめました。

```text
責任マトリクス: 明細プラットフォーム

コントロール                    EC2 Web 層   RDS DB        S3 明細バケット
データセンターの物理セキュリティ AWS          AWS           AWS
ホストハードウェア・ハイパーバイザ AWS          AWS           AWS
OS のパッチ適用                 スタートアップ AWS           該当なし
データベースエンジンのパッチ適用 該当なし      AWS           該当なし
メンテナンスウィンドウの選択     該当なし      スタートアップ 該当なし
ネットワークルール（SG）         スタートアップ スタートアップ 該当なし
データへのパブリックアクセス     スタートアップ スタートアップ スタートアップ
保存時の暗号化設定              スタートアップ スタートアップ スタートアップ
IAM ユーザー・ロール・MFA       スタートアップ スタートアップ スタートアップ
データの分類                    スタートアップ スタートアップ スタートアップ
```

### 3 つの質問への回答

1. **EC2 の OS パッチ**: スタートアップが担当します。自動化されたパッチベースラインと週次の変更ウィンドウを使用し、レポートを証跡として保管します。
2. **RDS エンジンのパッチ**: スタートアップが選択したメンテナンスウィンドウ内で AWS が適用します。ウィンドウの選択とサポート対象バージョンの維持がスタートアップの役割です。
3. **S3 バケットのアクセス**: スタートアップが担当します。アカウントレベルでブロックパブリックアクセスを有効にし、バケットポリシーで明細アプリのロールからのみ読み取りを許可しています。

### S3 設定の確認

S3 コンソールではアカウントレベルとバケットレベルのブロックパブリックアクセスを確認できます。リーダーは証跡フォルダ用に CLI からアカウント設定を取得しました。

```bash
aws s3control get-public-access-block --account-id 111122223333
```

出力には 4 つの設定がすべて true と表示されます。これらを有効にすることは顧客の判断であり、1 つのコマンドで責任共有モデルを示しています。

### AWS 側コントロールの証跡

マトリクスの AWS 側については、リーダーが AWS Artifact から該当する AWS コンプライアンスレポートをダウンロードして添付しました。物理およびインフラストラクチャのコントロールは AWS から継承されるため、監査人はこのレポートを証跡として受理します。

:::predict 確認する前に考えましょう。エンジニアが Ubuntu の Amazon EC2 と PostgreSQL の Amazon RDS を配置しました。EC2 の Linux セキュリティパッチは誰が適用し、RDS の PostgreSQL エンジンパッチは誰が適用しますか。
Amazon EC2 の Ubuntu ゲスト OS は顧客が更新します。Amazon RDS の PostgreSQL エンジンは AWS が管理されたサービスの保守として更新します。顧客はメンテナンスウィンドウを選び、サポート対象のバージョンを維持する責任があります。
:::

:::warning Shared Responsibility Model でよくある誤解

- **EC2 のゲスト OS も AWS がパッチ適用すると思い込むこと。** EC2 の OS は顧客の責任です。AWS がパッチを適用するのはホストとハイパーバイザーのみです。
- **マネージドサービスを使うとデータの責任も AWS に移ると考えること。** データ、アクセス、暗号化の選択はすべてのサービスで顧客に残ります。
- **S3 のパブリックアクセスを AWS 側の設定だとみなすこと。** バケットポリシーとブロックパブリックアクセスは顧客の設定です。
- **共有コントロールを忘れること。** パッチ管理、構成管理、トレーニングには AWS 側と顧客側の両方の役割があります。
- **すべてのサービスで責任分担が同じだと決めつけること。** 境界はサービスごとに変化します。EC2 は RDS より顧客の負担が大きく、RDS は Lambda より顧客の負担が大きくなります。

:::
:::exam-lens CLF-C02 Domain 2 (clf-2.1) の確認点

- 物理セキュリティは AWS、セキュリティグループルールは顧客といったように、各タスクを AWS と顧客のどちらに割り当てるか判断できるようにする。
- EC2、RDS、Lambda、S3 の間で責任がどう移動するか説明できるようにする。
- パッチ管理や構成管理などの共有コントロールを識別する。
- 顧客データ、IAM、暗号化の選択は常に顧客の責任であることを押さえる。
- 「クラウドのセキュリティ（Security of the Cloud）」と「クラウド内のセキュリティ（Security in the Cloud）」を正しく使い分ける。
:::


- AWS はクラウドのセキュリティ（施設、ハードウェア、ネットワーク、ハイパーバイザー、マネージドサービスのソフトウェア）を担います。
- 顧客はクラウド内のセキュリティ（データ、ID、構成、ゲスト OS、コード）を担います。
- マネージド度合いが高いサービスほど AWS の担当範囲は広がりますが、顧客のデータやアクセス判断まで引き受けることはありません。
- パッチ管理、構成管理、トレーニングは共有コントロールです。
- AWS Artifact のコンプライアンスレポートは、顧客が AWS から継承するコントロールの証跡となります。


## 4 つのサービスで責任境界を判断する

| 監査対象 | AWS の責任 | 顧客の責任 | 受け入れ確認に使う証拠 |
|---|---|---|---|
| Amazon EC2 | 施設、ホストハードウェア、ネットワーク、仮想化 | ゲスト Linux/Windows のパッチ、アプリパッケージ、Security Groups、IAM、データ | 現在のパッチ台帳、承認済みの受信ルール、割当済みロール、暗号化設定 |
| Amazon RDS | 基盤、ホスト OS、管理された DB エンジン保守 | DB ユーザーと権限、データ、ネットワークルール、暗号化の選択、メンテナンスウィンドウ | エンジン版と保守時間、DB プリンシパルレビュー、Security Group 範囲、暗号化状態 |
| AWS Lambda | 基盤サーバー、OS、実行プラットフォーム | 関数コード、トリガー、実行ロール権限、アプリデータ、関数設定 | トリガー範囲、ロールポリシー、コードリリース、入力と出力のテスト |
| Amazon S3 | ストレージ基盤と耐久性の仕組み | データ分類、オブジェクトアクセス、バケットポリシー、Block Public Access、暗号化設定 | バケットポリシーと公開アクセス設定の確認、暗号化構成、所有者承認済みアクセス |

この表は責任判断の補助であり、責任を一括で移転するものではありません。RDS では AWS がエンジン基盤と保守を管理しますが、顧客は DB ユーザーとデータ内容を管理します。Lambda の serverless は AWS が基盤運用を担うことを意味し、コード、実行ロール、イベントソース権限、依存パッケージ、出力データまで AWS に移るわけではありません。S3 の耐久性も、特定のオブジェクトを誰が読めるべきかを決めません。

監査ではコントロールごとに所有者を記録します。EC2 のゲストパッチ担当と受信 Security Group の承認者、RDS のエンジン版とメンテナンスウィンドウ、Lambda のコードと実行ロール所有者、S3 のデータ所有者と公開アクセス確認者を記載します。アカウントレベルの S3 Block Public Access の読み取り結果は、その時点のアカウント設定を示すだけで、すべてのバケットポリシー、アクセスポイント、ワークロード ID の安全性を証明しません。アカウント、リージョン、リソース ID、観測時刻、レビュー担当を一緒に保存してください。
