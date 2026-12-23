---
id: pca-l-3.1d
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-3.1]
lang: ja
title: "安全なリモートアクセス、ソフトウェアサプライチェーン、AIの保護"
summary: "Google Cloudでアクセス経路と配信パイプラインを保護する方法です。IAP、サービスアカウントのなりすまし、Workload Identity Federation、Artifact Registry、Binary Authorizationと SLSA 形式の来歴、Model ArmorとSensitive Data ProtectionによるAIシステムの保護を扱います。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/iam/docs/workload-identity-federation
    title: "Workload Identity Federation"
    checked: 2026-11-24
    expect: ["workload identity federation"]
  - url: https://cloud.google.com/iam/docs/service-account-impersonation
    title: "Service account impersonation"
    checked: 2026-11-24
    expect: ["impersonat"]
  - url: https://cloud.google.com/binary-authorization/docs/overview
    title: "Binary Authorization overview"
    checked: 2026-11-24
    expect: ["binary authorization"]
  - url: https://cloud.google.com/software-supply-chain-security/docs/overview
    title: "Software supply chain security overview"
    checked: 2026-11-24
    expect: ["supply chain"]
  - url: https://cloud.google.com/security-command-center/docs/model-armor-overview
    title: "Model Armor overview"
    checked: 2026-11-24
    expect: ["model armor"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief ゼロトラスト推進でリモート技術者とコンテナビルドを保護
あるソフトウェア企業は、GitHub Actionsから Google Cloud にデプロイしています。認証にはサービスアカウントのキーを使い、そのキーはリポジトリのシークレットとして保存されています。エンジニアは、個人の鍵を使って本番のVMにSSHで接続しています。先月、公開パッケージの依存関係が侵害され、誰も気づかないうちにコンテナのイメージに入り込みました。同社はまた、カスタマーサポートのチャットボットを公開しようとしています。セキュリティチームは、パイプラインと人の両方にキーレスのアクセスを求めています。検証済みのイメージだけが実行されるサプライチェーンも求めています。さらに、チャットボットをプロンプトインジェクションと情報漏えいから守ることも求めています。
:::

## リモートアクセス、ソフトウェアサプライチェーン、AIワークロードを堅牢化する

### 人のための安全なリモートアクセス

- **Identity-Aware Proxy(IAP)**は、Webアプリに使います。**IAP TCP フォワーディング**は、SSHとRDPに使います。IAMとコンテキストアウェアアクセスを使い、パブリックIPや踏み台サーバーは不要です。
- **OS Login**は、メタデータに置いたSSHキーの代わりに、Linuxへのアクセスを Google の ID と IAM ロールに結び付けます。2段階認証にも対応しています。
- **サービスアカウントのなりすまし**: サービスアカウントに対する Service Account Token Creator ロールを持つエンジニアは、ある作業のために、そのサービスアカウントとして動作する短期の認証情報を得られます。すべての利用はログに記録されます。これは、サービスアカウントのキーを共有することに置き換わるものです。

### Workload Identity Federation

**Workload Identity Federation**は、Google Cloud の外にあるワークロード(GitHub Actions、GitLab、他のクラウド、IDプロバイダを使うオンプレミス環境など)が、自身のトークン(OIDCまたはSAML)を、短期の Google Cloud 認証情報と交換することを可能にします。**Workload Identity プール**と**プロバイダ**を、属性のマッピングと条件とともに作成します(例えば、1つのリポジトリの `main` ブランチだけに限定する)。そのうえで、そのIDにサービスアカウントのなりすましを許可するか、直接ロールを付与します。どこにもキーは保存されません。

### ソフトウェアサプライチェーン

攻撃は、ソースコード、依存関係、ビルドシステム、デプロイのいずれからでも入り込みます。Google Cloudのツールは次のとおりです。

- **Artifact Registry**は、コンテナイメージとパッケージを保存します。脆弱性のスキャンと、公開ソースをプロキシしてキャッシュするリモートリポジトリを備えています。
- **Cloud Build**は、**来歴(provenance)**(何を、どのソースから、どのビルダーで作ったかの記録)を伴うビルドを作成します。SLSAのレベルをサポートします。
- **Binary Authorization**は、GKEとCloud Runで、デプロイ時のポリシーを強制します。必要な**アテステーション**(例: 「自社のパイプラインでビルドされた」「脆弱性スキャンに合格した」)を持つイメージだけが実行できます。
- **Assured Open Source Software**は、Googleがビルドし、審査されたパッケージを提供します。
- **Security Command Center**とソフトウェアサプライチェーンのインサイトは、パイプライン全体のリスクを示します。

### AIシステムの保護

AIアプリは、新しい攻撃対象を生み出します。

- **プロンプトインジェクションとジェイルブレイク**: モデルに指示を無視させたり、データを明かさせたりしようとする入力です。
- **機密データの漏えい**: モデルが、その文脈や学習データに含まれる個人情報や機密情報を返してしまうことです。
- **有害な出力**と、回答に含まれる**悪意のあるURL**です。

**Model Armor**は、プロンプトと回答を、プロンプトインジェクション、ジェイルブレイクの試み、機密データ、有害なコンテンツ、悪意のあるURLについて審査します。モデルの呼び出しの前に置いたテンプレートを通じて適用されます。**Sensitive Data Protection**は、個人データをモデルに送る前、またはログに保存する前にマスクします。その他の管理策は、エージェントに最小権限のツールを与えること、利用者が見られるデータだけを根拠にすること、攻撃を含む評価セットを用意すること、そしてデータ保護のルールに従ってモデルの入力と出力をログに記録することです。

### AIアシスタントの脅威モデル

攻撃者が試みそうなことと、それぞれに対する管理策を一覧にしてください。利用者の入力や取得した文書を通じて指示を注入すること(Model Armorによる審査を行い、取得したコンテンツをデータとして扱い、指示としては扱いません)。他の顧客のデータを引き出すこと(現在の利用者のレコードだけを根拠にし、ツール内で認可を確認します)。エージェントに有害な操作をさせること(最小権限のツールを使い、返金やアカウントの変更には人による確認を求めます)。サービスを悪用してコストを膨らませること(利用者ごとのクォータとレート制限)。ツールやデータソースを追加するたびに、脅威モデルを見直してください。

## IAP、Binary Authorization、SBOM、プロンプトインジェクション対策を適用する

アーキテクトによる変更は次のとおりです。

1. **パイプライン**: GitHub Actions は Workload Identity Federation で認証します。プロバイダの条件は、`main` ブランチの `repo:acme/app` だけを許可します。デプロイ用のサービスアカウントは、Cloud Run と Artifact Registry のロールだけを持ちます。保存されていたキーは削除し、組織のポリシーでキーの作成をブロックします。

```bash
gcloud iam workload-identity-pools providers create-oidc github \
  --location=global --workload-identity-pool=ci-pool \
  --issuer-uri="https://token.actions.githubusercontent.com" \
  --attribute-mapping="google.subject=assertion.sub,attribute.repository=assertion.repository,attribute.ref=assertion.ref" \
  --attribute-condition="assertion.repository=='acme/app' && assertion.ref=='refs/heads/main'"
```

2. **人**: SSH には OS Login と IAP の TCP フォワーディングを使います。本番へのアクセスは、承認のフローを経て、期限付きの運用サービスアカウントになりすますことで行います。
3. **サプライチェーン**: npm と PyPI のために、スキャン付きの Artifact Registry リモートリポジトリを使います。Cloud Build が来歴を作成します。Cloud Run の Binary Authorization は、ビルドのパイプラインからのアテステーションと、「重大な脆弱性なし」のアテステーションを要求します。
4. **チャットボット**: Model Armor のテンプレートが、すべてのプロンプトと回答を審査します。Sensitive Data Protection が、トランスクリプト内の口座番号をマスクします。エージェントのツールは、現在の顧客のチケットだけを読めます。評価セットには、200件のインジェクションの試みが含まれます。

次に依存関係が侵害されたときは、スキャンが検知します。クリーンなアテステーションを持たないイメージは、デプロイ時に拒否されます。

### 管理策のテスト

テストされない管理策は、静かに失敗することがあります。セキュリティのテストを、パイプラインと定期的な演習に加えてください。署名のないイメージをデプロイしようとして、Binary Authorization がそれをブロックすることを確認します。別のブランチから連携 ID を使おうとして、条件がそれを拒否することを確認します。プロンプトやモデルを変更するたびに、インジェクションのプロンプトを含むチャットボットの評価セットを実行します。IAP となりすましのログを毎月レビューし、普段と違うパターンがないか確認します。

AIの検索バックエンド側でIAM権限を独立適用し、プロンプトインジェクションによる無許可参照を防いでください。

:::predict Binary Authorizationはソフトウェア配信時にGKEクラスタをどう守りますか。
信頼されたビルド基盤で暗号署名・検証されたコンテナイメージのみのデプロイを強制します。
:::

:::warning Identity-Aware Proxyで足りる場面でSSHポート22を全世界公開しない
- **CI システムにサービスアカウントのキーを置く。** キーは漏えいし、期限切れにもなりません。Workload Identity Federation を使ってください。
- **属性の条件がない連携。** 同じプロバイダの、どのリポジトリでもアクセスできてしまいます。リポジトリとブランチで制限してください。
- **本番に個人の SSH キーを使う。** アクセスの取り消しと監査が困難です。OS Login と IAP を使ってください。
- **強制されないスキャン。** 脆弱なイメージが、それでもデプロイされます。Binary Authorization を使ってください。
- **AIアプリを普通のWebアプリとして扱う。** プロンプトインジェクションと情報漏えいには、Model Armor などの専用の管理策が必要です。
- **広すぎるツール権限を持つエージェント。** 操作されたエージェントは、広範囲に作用してしまいます。ツールには最小権限を与えてください。

- **個人データを含むプロンプト全体をログに記録する。** ログが新たな漏えい元になります。ログに記録する前に機密データをマスクし、モデルのログを読める人を制限してください。
:::

:::exam-lens 開発者アクセス、ビルド成果物、AIエンドポイントを端から端まで守る
- 人の安全なアクセスには、IAP、OS Login、サービスアカウントのなりすましを選べること。
- 外部のワークロードには、属性の条件を付けた Workload Identity Federation を使えること。
- Artifact Registry、Cloud Build の来歴、Binary Authorization でサプライチェーンを保護できること。
- Model Armor、Sensitive Data Protection、最小権限のツールでAIシステムを保護できること。

主なポイント:

- 人は IAP と OS Login を通じてシステムにアクセスします。なりすましが、共有キーに置き換わります。
- Workload Identity Federation は、外部のワークロードに、キーレスで条件付きのアクセスを与えます。
- アーティファクトはスキャンし、署名し、アテステーションを付けます。そのうえで、Binary Authorization でデプロイ時に強制してください。
- AIシステムには、プロンプトと回答の審査、そしてデータ保護が必要です。
- セキュリティの管理策は定期的にテストし、正しくブロックすることを確認してください。
- AIアシスタントごとに脅威モデルを持ち、ツールやデータソースが変わったら更新してください。
:::
