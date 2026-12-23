---
id: pca-l-4.1
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-4.1]
lang: ja
title: "技術プロセス: SDLC、CI/CD、テスト、サービスカタログ"
summary: "アーキテクトがGoogle Cloudで技術プロセスを定義する方法です。ソフトウェア開発ライフサイクル、Cloud Build、Artifact Registry、Cloud Deployによる CI/CD、ソフトウェアとインフラストラクチャのテストと検証、サービスカタログによるセルフサービスのプロビジョニングを扱います。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/build/docs/overview
    title: "Cloud Build overview"
    checked: 2026-11-24
    expect: ["cloud build"]
  - url: https://cloud.google.com/deploy/docs/overview
    title: "Cloud Deploy overview"
    checked: 2026-11-24
    expect: ["cloud deploy"]
  - url: https://cloud.google.com/artifact-registry/docs/overview
    title: "Artifact Registry overview"
    checked: 2026-11-24
    expect: ["artifact registry"]
  - url: https://cloud.google.com/docs/terraform/terraform-overview
    title: "Terraform on Google Cloud"
    checked: 2026-11-24
    expect: ["terraform"]
  - url: https://docs.cloud.google.com/deploy/docs/verify-deployment
    title: "Verify your deployment (Google Cloud)"
    checked: 2026-12-23
    expect: ["verification", "verify", "exit code"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief コンソール手作業デプロイを自動CI/CDパイプラインへ置換
ある物流プラットフォームには18のチームがあり、それぞれが独自の方法でビルドとデプロイを行っています。あるチームはノートPCからデプロイし、保守する人のいないJenkinsサーバーを持つチームもあります。インフラストラクチャは、中央のチームへのチケットによって作られ、1件の依頼に2週間かかります。リリースによって、数週間ごとに本番環境が壊れています。CTOは、標準的な配信プロセスを求めています。コミットから本番までが、テストと承認を伴う1本の経路でつながっていること。そして、セキュリティのルールを満たしたままの、セルフサービスのインフラストラクチャです。
:::

## SDLC、CI/CD、自動テスト、サービスカタログを標準化する

### クラウドにおけるSDLC

ソフトウェア開発ライフサイクルは、計画、コーディング、ビルド、テスト、リリース、デプロイ、運用、監視を含みます。クラウドでの主な変化は、自動化(手作業の手順の代わりにパイプライン)、不変のアーティファクト(一度ビルドして、どこにでも同じアーティファクトをデプロイする)、Infrastructure as Code、そして本番の監視からの迅速なフィードバックです。

### Google Cloud上のCI/CD

- **Cloud Build**は、GitHub、GitLab、Bitbucketなどのリポジトリに対するトリガー(プッシュ、プルリクエスト、タグ)から、コンテナ内でビルドとテストを実行します。ビルドがプライベートなリソースを必要とする場合は、VPC内の**プライベートプール**で実行できます。
- **Artifact Registry**は、コンテナイメージと言語のパッケージを保存します。脆弱性のスキャンと、細かく設定できるIAMを備えています。
- **Cloud Deploy**は、GKE、Cloud Run、その他のターゲットへの継続的デリバリーを、ステージ(dev、staging、prod)からなる**デリバリーパイプライン**を通じて管理します。**承認**、同じリリースをステージ間で**昇格**させること、**カナリア**と**青/緑**に似た戦略、検証ジョブ、ロールバックを備えています。
- **Binary Authorization**は、デプロイの前にパイプラインからのアテステーションを要求できます。

### テストと検証

| テスト | 確認すること | 実行場所 |
|---|---|---|
| ユニットテスト | 関数とクラス | すべてのコミットでのCI |
| 統合テスト | エミュレータやテスト用インスタンスを使った、サービスを組み合わせた動作 | CIまたはステージング |
| コントラクトテスト | チーム間のAPIの互換性 | CI |
| 負荷とパフォーマンスのテスト | キャパシティと遅延 | 大きなリリースの前のステージング |
| セキュリティテスト | 依存関係、イメージ、静的解析 | CIとレジストリのスキャン |
| インフラストラクチャのテスト | Terraformの計画のチェック、ポリシーのチェック、コンプライアンス | インフラストラクチャのリポジトリに対するCI |
| デプロイ後の検証 | デプロイ後のスモークテストとSLOのチェック | Cloud Deployの検証 |

インフラストラクチャにもテストが必要です。`terraform plan` のレビュー、適用の前に組織のルールに対するポリシーの検証、そして同じモジュールから作られるテスト環境です。

### サービスカタログとプロビジョニング

ガードレール付きのセルフサービスです。承認された構成要素の**サービスカタログ**を用意します。標準のネットワークとログを備えたプロジェクト、バックアップとプライベートIPを備えたCloud SQLインスタンス、クォータを備えたGKEの名前空間などです。チームは、ポータルを通じて依頼するか、Terraformにモジュールを追加して依頼します。自動化が、すでにポリシーが適用された状態でプロビジョニングします。選択肢には、プロジェクトファクトリのパイプラインと組み合わせた、プライベートレジストリのTerraformモジュール、Terraformをサービスとして実行する**Infrastructure Manager**、社内の開発者ポータルがあります。

### プロセスとしての災害復旧

試験ガイドは、災害復旧も技術プロセスとして挙げています。DRの計画には所有者が必要で、定期的なテストを行い、変更のたびに更新し、インシデントのプロセスと統合する必要があります(これは復旧の講義で扱います)。

### 環境と昇格のルール

各環境の目的と、誰がそれを変更できるかを定義してください。**開発**は、迅速な反復のためのもので、より小さく安価なリソースを使ってかまいません。**ステージング**は、パフォーマンス、構成、デプロイの手順をテストできる程度に本番に似せます。データは合成データかマスクされたデータを使います。**本番**は、パイプラインを通じてのみ変更されます。昇格のルールは、パイプラインに書き込んでください。合格しなければならないテスト、必要な承認、カナリアの割合、そしてリリースが次に進む前に健全でなければならないメトリクスです。同じTerraformモジュールを異なる変数で使って作られた環境は一貫性を保ちます。これによって、「ステージングでは動いたのに」という失敗のよくある原因を取り除けます。

## Infrastructure as Codeで構成ドリフトを防ぐ

アーキテクトの標準的な配信プラットフォームは次のとおりです。

1. **リポジトリ**: GitHubでブランチ保護を設定します。すべてのプルリクエストで、Cloud Buildのトリガーが、ユニットテスト、静的解析、依存関係のスキャンを実行します。
2. **マージ時**: Cloud Buildが、イメージを一度だけビルドし、コミットのSHAをタグにしてArtifact Registryにプッシュします。来歴とアテステーションを作成し、Cloud Deployのリリースを作成します。
3. **デリバリーパイプライン**:

```yaml
apiVersion: deploy.cloud.google.com/v1
kind: DeliveryPipeline
metadata:
  name: shipments-api
serialPipeline:
  stages:
  - targetId: dev
  - targetId: staging
    strategy:
      standard:
        verify: true
  - targetId: prod
    strategy:
      canary:
        runtimeConfig:
          cloudRun:
            automaticTrafficControl: true
        canaryDeployment:
          percentages: [10, 50]
          verify: true
```

`prod` のターゲットには、リリース承認者のグループによる承認が必要です。検証は、次のカナリアのステップに進む前に、スモークテストを実行し、エラー率のSLOを確認します。

4. **インフラストラクチャ**: プライベートなモジュールレジストリに、Terraformモジュールのカタログを置きます(プロジェクト、ネットワークのアタッチメント、Cloud SQL、GKEの名前空間、Pub/Subトピック)。チームがプルリクエストを提出すると、パイプラインが `terraform plan` とポリシーのチェックで検証します。その後、Infrastructure Managerで適用します。
5. **メトリクス**: デプロイの頻度、リードタイム、変更の失敗率、復旧までの時間を、チームごとに追跡します。

2か月後には、インフラストラクチャの依頼が数週間ではなく数時間で終わるようになりました。失敗したリリースは、10パーセントのカナリアの段階で自動的にロールバックされます。

### canaryの検証ゲートを具体化する

`shipments-api` releaseでは、trafficを次の段階へ進める前に各canary stageでrevisionの正常性を確認します。deploy後に小さなtest imageを実行するCloud Deploy verify taskを設定します。10%の段階ではproduction route経由でsmoke requestを送り、応答、error rate、latencyを合意済みSLOと比較します。full promotion前に50%でも繰り返します。検査に合格した場合だけtest containerがexit code `0`を返すようにします。Cloud Deployはnon-zero exitをverification失敗としてrolloutを失敗させるため、approverはretryや次段階への進行前にrolloutとtest outputを確認します。

Cloud Deployはdeploy後、設定されたtest imageでverificationを実行します。[verification guide](https://docs.cloud.google.com/deploy/docs/verify-deployment)にはtaskとexit codeの動作が記載されています。Cloud RunではCloud Deploy execution environmentでcheckを実行し、deploy済みservice URLへ到達できることを確認します。release、rollout、試験したrevision、sample数、SLO結果、承認を記録します。`verify: true`はverificationを有効にしますが、役に立つsmoke testやlatency thresholdまでは定義しません。

### ゴールデンパスと例外

標準のプラットフォームは、ほとんどのチームがそれを使いたいと思う場合にだけ機能します。ゴールデンパスを、最も簡単な選択肢にしてください。新しいサービス向けのテンプレート、よいドキュメント、速いパイプライン、サポートのためのチャンネルを用意します。特別な事情があるチームには、合わないツールを全員に押し付けるのではなく、レビュー日を付けた文書化された例外を認めてください。採用の状況を測定し、何がチームの足を引っ張っているかを尋ねてください。

PRパイプラインに単体テスト、静的セキュリティスキャン、Policy as Codeを組み込んでください。

:::predict Terraformのstateファイルを技術者PCではなく暗号化リモートバックエンドに置くべき理由は何ですか。
ロック制御で同時上書きを防ぎ、機密属性を保護し、一貫した信頼できる情報源を保つためです。
:::

:::warning IaC管理下リソースへの手動コンソール変更を許さない
- **環境ごとにアーティファクトを再ビルドする。** 本番で動くものは、テストされたものと同じではありません。一度ビルドして、昇格させてください。
- **ノートPCからのデプロイ。** 監査の証跡もテストもありません。パイプラインを通じてのみデプロイしてください。
- **インフラストラクチャのコードにテストがない。** 設定ミスが本番に届きます。計画、ポリシーの検証、テストを行ってください。
- **すべてのリソースに中央のチケット。** チームは数週間待たされます。ガードレール付きのセルフサービスのカタログを提供してください。
- **検証のないカナリア。** エラーが増えていても、トラフィックが移動してしまいます。検証とSLOのチェックを追加してください。
- **広すぎる権限を持つパイプライン。** 侵害されたパイプラインは、何でもできてしまいます。各パイプラインに最小権限を与えてください。

- **長く続くフィーチャーブランチ。** マージが大きくなり、危険になります。小さな変更を頻繁にマージし、フィーチャーフラグの後ろに置き、パイプラインに1つずつテストさせてください。
:::

:::exam-lens 再現可能な品質ゲートで開発速度と安全性を両立する
- Cloud Build、Artifact Registry、Cloud Deploy、Binary Authorizationで CI/CD を設計できること。
- ユニット、統合、負荷、セキュリティ、インフラストラクチャのテストを、ライフサイクルの中に配置できること。
- 承認されたTerraformモジュールのサービスカタログで、セルフサービスのプロビジョニングを提供できること。
- DRとインシデント対応を、定義された技術プロセスとして扱えること。

主なポイント:

- ライフサイクルを自動化します。一度ビルドし、テストし、同じアーティファクトを昇格させてください。
- Cloud Deployは、承認、カナリア、検証を伴って、ステージごとにリリースを昇格させます。
- コードだけでなく、インフラストラクチャもテストしてください。
- サービスカタログは、チームに速く、コンプライアンスに適合したセルフサービスを提供します。
- 配信の性能を測定し、プロセスを改善してください。
- 環境と昇格のルールはパイプラインで定義し、すべての環境を同じモジュールから作ってください。
:::
