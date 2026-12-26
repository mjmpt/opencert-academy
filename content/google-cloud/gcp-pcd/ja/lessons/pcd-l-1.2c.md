---
id: pcd-l-1.2c
exam: gcp-pcd
exam_version: English exam guide PDF, no version number or date printed
objective_ids:
- gcp-pcd-1.2
lang: ja
title: ワークロードのIDでサービス間の呼び出しを認証する
summary: 長期間有効な鍵の配布を避け、デプロイと実行時の権限を分けます。
origin: ai-draft
sources:
- url: https://cloud.google.com/iam/docs/service-account-overview
  title: Service accounts overview
  checked: 2026-12-19
  expect:
  - identities for workloads
  - access to Google Cloud resources
- url: https://cloud.google.com/iam/docs/workload-identity-federation
  title: Workload Identity Federation
  checked: 2026-12-19
  expect:
  - Workload Identity Federation
  - short-lived credentials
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
Google Cloudの外部で動くビルドシステムがコンテナをCloud Runへデプロイしています。現在のパイプラインはリポジトリシークレットにサービスアカウント JSON キーを保存し、四半期ごとにローテーションしています。セキュリティチームは長期キーを廃止し、本番サービスが1つのバケットを読み、1つのトピックにメッセージを公開できる一方でプロジェクト管理権限は持たないようにしたいと考えています。
:::

## 押さえておくべきこと

### サービスアカウントはアプリケーション IDを表す

サービスアカウントは、ワークロードやアプリケーションを表すプリンシパルです。Google Cloudのサービスでは、実行環境にサービスアカウントを割り当てられ、クライアントライブラリはApplication Default Credentialsを使ってAPI呼び出しで使う認証情報を取得できます。このIDは、アプリケーションをデプロイしたユーザーとは別のIDです。この分離により、実行環境は開発者個人の権限を引き継がずに必要な処理を実行できます。

可能な限りワークロードごと、または信頼境界ごとに専用サービスアカウントを割り当てます。必要なタスクだけにロールを付与します。バケットから読み取り、トピックへメッセージを公開するサービスへプロジェクト全体のEditorを与えてはいけません。必要な権限に合う事前定義ロールまたはカスタムロールを選び、適用できる最も狭いリソース範囲で付与します。プロジェクト単位の権限付与は1つのバケットやトピックを超えてアクセスを広げるため、継承権限も確認します。

実行環境にサービスアカウントを割り当てる方法は、非公開鍵を配布するより一般に安全です。実行環境はプラットフォームのID機構を通じて認証情報を取得します。サービスアカウントを割り当てられるワークロード用にキーファイルをダウンロードしないでください。ワークロードがGoogle Cloudの外部で動く場合、IDプロバイダーに対応し信頼を適切に制限できるならWorkload Identity Federationを検討します。

### Workload Identity Federationは信頼済みIDを交換する

Workload Identity Federationにより、外部ワークロードは既存IDプロバイダーを使い短期のGoogle Cloud認証情報を取得できます。Workload Identityプールとプロバイダーが信頼を設定し、属性条件で受け入れる外部IDを絞り込みできます。外部クレームをGoogle Cloud IAMの権限を付与されるプリンシパルへマッピングします。

フェデレーションは匿名アクセスを可能にするものではありません。発行者、対象者、属性マッピング、条件を慎重に設定します。信頼対象を、想定する組織、リポジトリ、ブランチ、環境、ワークロードIDに限定します。条件が広いと、意図しない外部ワークロードがフェデレーションされたプリンシパルを偽装できる場合があります。許可されるIDと拒否されるIDの両方をテストします。

サービスアカウントの偽装は、偽装を許可されたワークロードへ短期認証情報を提供できます。偽装元のプリンシパルには適切な権限が必要で、結果として可能な操作はサービスアカウントに付与されたIAM権限で決まります。監査記録で、信頼された外部ID、偽装されたサービスアカウント、アクセスしたリソースのつながりを明確にします。

### 認証と認可は別の仕組み

認証はIDを証明します。認可はそのIDがリソース上で操作を行えるかを決めます。トークン交換に成功しても、すべてのAPIを使えるわけではありません。サービスアカウントに適切なロールがあり、対象リソースがそのプリンシパルを受け入れる必要があります。必要なAPIを有効化し、正しいプロジェクトとリソース範囲を使います。

認証情報のライフサイクルも設計の一部です。利用できる場合は短期認証情報と自動ローテーションを優先します。旧式の連携システムでキーが避けられない場合は、安全に保管し、用途を限定し、ローテーションとアクセス監視を行い、失効手順を計画します。キーをソース管理システムへコミットしたりイメージへ焼き込んだりしないでください。最新コミットから削除してもリポジトリの履歴に残っていれば不十分です。

| ワークロードの実行場所 | 推奨するIDの割り当て方法 | 鍵に関する注意点 |
|---|---|---|
| Cloud Runサービス | 専用サービスアカウントを割り当てる | 必要なデータとAPIだけにロールを付与 |
| GKE ワークロード | GKE向けWorkload Identity Federation | Kubernetes IDとGoogle IDのIDの関連付けを限定 |
| Compute EngineのVM | VMにサービスアカウントを割り当てる | アクセス範囲とIAMロールを適切に制限 |
| 外部 CI プラットフォーム | Workload Identity Federation | プロバイダーのクレームと属性条件を制限 |
| キーが必要な旧式システム | 例外として保護されたサービスアカウントキー | 安全な保管、ローテーション、監視、失効 |

## 実際の仕組み

プラットフォームチームはコンテナ用の専用サービスアカウントを作ります。そのアカウントに特定バケットのオブジェクト読み取りと特定Pub/Sub トピックへの公開権限を付与し、Cloud RunのリビジョンにこのIDを設定します。アプリケーションはキーファイルではなくGoogle CloudクライアントライブラリとApplication Default Credentialsを使って認証します。

外部のビルドランナー向けに、セキュリティチームはrunnerのID発行者に対するWorkload Identityプールとプロバイダーを設定します。変更されにくいクレームをマッピングし、想定リポジトリと保護されたリリースブランチにプロバイダーを制限します。Federated プリンシパルはデプロイ用サービスアカウントだけを偽装できます。パイプラインは承認済みサービスをデプロイできますが、明示的に付与されない限り実行環境のIDとしてアプリケーションデータへアクセスできません。

```text
External build identity
  -> provider validates issuer and audience
  -> attribute condition accepts approved repository and branch
  -> federated principal impersonates deployment service account
  -> deployment identity updates Cloud Run service

Cloud Run runtime identity
  -> client library obtains platform credentials
  -> service account reads one bucket and publishes to one topic
```

チームは信頼されていないブランチからパイプラインを試し、federation 条件が拒否することを期待します。次に保護されたリリースブランチで試し、デプロイ成功を確認します。別途、実行環境のテストではアプリケーションが必要なバケットとトピックへアクセスできる一方、無関係な管理操作を試すと権限エラーになることを確認します。

セキュリティ所有者はフェデレーションされたプリンシパルとサービスアカウントの監査ログをレビューします。プロバイダーへの信頼設定、属性マッピング、サービスアカウントロール、リソース範囲、失効方法を記録します。ビルドIDが侵害された場合、すべてのシステムで長期非公開キーをローテーションするのではなく、プロバイダー設定または偽装権限を削除できます。

:::warning よくある落とし穴
- **本番で人間の認証情報を使う。** ワークロード専用のサービス IDを使います。
- **管理された実行環境用にサービスアカウントキーを作る。** サービスアカウントを割り当てます。
- **外部IDプロバイダーのすべてのsubjectを信頼する。** 厳格な属性条件を追加します。
- **デプロイを簡単にするためプロジェクト全体のEditorを付与する。** 必要なリソースと操作だけに限定します。
- **認証成功をAPI アクセス許可とみなす。** IAM 認可を別途確認します。
- **リポジトリの履歴にキーを残す。** 侵害キーを失効・交換し、今後の露出も除去します。
:::

:::exam-lens 試験で問われる観点
- Google Cloud上のワークロードには割り当て済みサービスアカウントを選ぶ。
- Workload Identity Federationが長期外部キーをどう避けるか説明する。
- デプロイ用IDとアプリケーションの実行時IDを分ける。
- 最も狭いリソース範囲に最小権限を適用する。
- 無関係な外部ワークロードの認証を防ぐ信頼条件を特定する。
:::

:::predict 外部build runnerはCloud Run revisionをdeployできますが、実行中サービスはbucket読み取りでpermission deniedになります。pipelineはrepository secretにservice account keyを保存しています。リスクを抑えて原因を区別する証拠と次の管理作業は何ですか？
deploy成功が確認するのはbuild identityのdeploy権限であり、実行中サービスのbucketアクセスではありません。Cloud Run revisionに割り当てたservice accountとbucketでの実効IAMを確認し、runtime requestを試験します。不足分だけを専用runtime identityへ付与します。外部runnerは厳格なissuer、audience、repository条件付きWorkload Identity Federationへ移行し、信頼されないbranchが拒否されることを確認してから変更手順で保存済みkeyを失効させます。
:::

```oca-lab
{
  "id": "gcppcd-identity-branch", "type": "branch", "title": "管理上の対応を選ぶ: identity",
  "prompt": "Federated build runnerはdeployに成功しますがruntimeはbucketを読めません。pipelineには長期keyも保存されています。",
  "start": "triage",
  "nodes": {
    "triage": {"prompt": "最初に何を確認しますか？", "choices": [
      {"label": "revisionに割り当てたservice accountと実効bucket IAMをdeployer権限と分けて確認する。", "next": "action", "verdict": "best", "outcome": "revisionのruntime principalとbucket policyを照合すると、deploy権限とは別にdata-planeの拒否を切り分けられます。", "explain": "deployとruntimeは別principalで、それぞれ認可判断が必要です。"},
      {"label": "build identityにproject全体のEditor権限を付与する。", "verdict": "avoid", "outcome": "build principalのproject権限は広がりますが、runtimeのアクセス経路は未確認のままです。", "explain": "deploy権限を広げてもruntime identity経路は確認できません。"}]},
    "action": {"prompt": "runtime identityは正しいものの必要なbucket権限がありません。限定的な修正は何ですか？", "choices": [
      {"label": "runtime service accountへ必要なbucket accessを付与し、許可されるruntime requestと拒否されるrequestを検証する。", "verdict": "best", "outcome": "必要なbucket requestをruntimeで許可し、関係のないrequestは引き続き拒否されることを確認できます。", "explain": "アプリケーションに必要なdata-plane権限だけを付与し、その範囲を確認できます。"},
      {"label": "runtime service account用keyを外部runnerへ渡す。", "verdict": "avoid", "outcome": "長期keyはcredential露出を増やし、runtime principalのアクセス経路も不明なままにします。", "explain": "配布された長期keyはidentity境界を曖昧にしcredential露出を増やします。"}]}
  }
}
```

## ケースの証拠と解決

外部deployerとruntime service accountの少なくとも2つのidentityがあります。deploy成功が証明するのはdeployerがserviceを更新できることだけで、runtime identityのbucket accessではありません。revisionに割り当てたidentity、bucketの実効IAM、runtime errorを調べます。外部runnerには承認済みrelease経路に限ったissuer、audience、repositoryまたはenvironment条件付きWorkload Identity Federationを計画します。

アプリケーションを動かすためdeployerへ広範なproject権限を付けるのは危険な近道です。認証と認可を混同し影響範囲を拡大します。deployment identityにはdeploy権限、専用runtime identityには必要なbucket accessだけを付与します。信頼されないbranchと承認済みbranchからpipelineを試し、前者はfederation条件で拒否されることを確認します。runtime試験では許可されたbucket操作と無関係な管理操作の拒否を確認します。federated経路の検証後、変更手順で長期keyを失効できます。監査記録では外部principal、impersonation chain、resource accessを区別できるようにします。

## まとめ

- サービスアカウントは人間ユーザーと区別されたワークロード IDを提供します。
- 割り当て済みのIDとfederationで長期キーのリスクを減らせます。
- フェデレーションへの信頼設定は発行者、対象者、クレーム、制限された条件に依存します。
- 認証とIAM 認可は別の段階です。
- 許可と拒否のIDをテストし、監査証跡を確認します。
