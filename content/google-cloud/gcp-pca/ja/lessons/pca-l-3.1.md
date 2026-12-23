---
id: pca-l-3.1
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-3.1]
lang: ja
title: "セキュリティの設計: IAM、リソース階層、職務の分離"
summary: "Google Cloudでの ID とアクセスの設計方法です。組織、フォルダ、プロジェクト、IAMロールとポリシー、グループ、サービスアカウントと最小権限、拒否ポリシー、組織のポリシー、職務の分離を扱います。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/iam/docs/overview
    title: "IAM overview"
    checked: 2026-11-24
    expect: ["iam"]
  - url: https://cloud.google.com/resource-manager/docs/cloud-platform-resource-hierarchy
    title: "Resource hierarchy"
    checked: 2026-11-24
    expect: ["resource hierarchy"]
  - url: https://cloud.google.com/resource-manager/docs/organization-policy/overview
    title: "Organization Policy Service overview"
    checked: 2026-11-24
    expect: ["organization policy"]
  - url: https://cloud.google.com/architecture/framework/security
    title: "Well-Architected Framework: security pillar"
    checked: 2026-11-24
    expect: ["security"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief IAM監査で本番プロジェクトのプリミティブOwner権限を廃止
ある フィンテック企業は、2年の間に従業員が10人から300人に増えました。Google Cloudの組織には、場当たり的に作られた180のプロジェクトがあります。「より速く動くため」に、多くのエンジニアが本番プロジェクトのOwnerロールを持っています。サービスアカウントは複数のアプリケーションで共有されています。監査人は、同じ人物が決済コードを変更し、そのリリースを承認できることを発見しました。新しいCISOは、アーキテクトに対し、拡張性があり、最小権限に従い、職務の分離を強制できるように ID とアクセスを再設計するよう求めています。
:::

## リソース階層、IAMポリシー、職務分離を設計する

### リソース階層

Google Cloudのリソースは階層の中にあります。最上位が**組織**で、その下に**フォルダ**(入れ子にできます)、**プロジェクト**、そしてリソースが続きます。ある階層に設定されたIAMポリシーと組織のポリシーは、その下のすべてに**継承**されます。ポリシーをどのように適用したいかを基準に階層を設計してください。例えば、環境(本番、非本番、サンドボックス)ごとにフォルダを作り、その中で事業部門やチームごとに分けるか、その逆にします。プロジェクトは、課金、クォータ、多くのIAMの境界の単位です。アプリケーションと環境ごとに、独立したプロジェクトを割り当ててください。

### IAMの概念

- **プリンシパル**: Googleアカウント、グループ、サービスアカウント、フェデレーションされたID、ドメイン。
- **ロール**: 権限の集まりです。**基本ロール**(Owner、Editor、Viewer)は本番には広すぎます。**事前定義ロール**はサービスやタスクに合わせて作られています(例: `roles/storage.objectViewer`)。**カスタムロール**には、選んだ権限だけが含まれます。
- **許可ポリシー**は、リソース上でプリンシパルをロールに結び付けます。**拒否ポリシー**は、許可ポリシーに関係なく特定の権限をブロックします。ガードレールとして有用です(例: プロジェクトの削除を、プラットフォームグループ以外には拒否する)。
- **IAM条件**は、時間、リソース名、タグなどの属性で結び付けを制限します。
- **プリンシパルアクセス境界**のポリシーは、プリンシパルがアクセスできるリソースを制限します。

ロールは個人ではなく**グループ**に付与してください。そうすれば、参加者と離脱者は、ID プロバイダで処理されます。

### サービスアカウント

サービスアカウントは、ワークロードのためのIDです。よい方法は、アプリケーションやワークロードごとに1つのサービスアカウントを用意し、最小権限のロールを付与し、**ダウンロードしたキーを使わない**ことです(アタッチされたサービスアカウント、GKEのためのWorkload Identity Federation、外部ワークロードのためのWorkload Identity Federationを使います)。また、一時的にサービスアカウントとして動く必要がある人には、なりすまし(impersonation)を使います。組織のポリシーで、キーの作成を無効にできます。

### 組織のポリシー

**Organization Policy Service**は、誰に権限があるかに関係なく、実行できることに制約を設定します。リソースのロケーションを制限する、サービスアカウントのキーの作成を無効にする、OS Loginを必須にする、VMの外部IPを制限する、IAMロールを付与できるドメインを制限する(ドメイン制限付きの共有)、バケットレベルの均一アクセスを必須にする、などです。これらは継承され、許可されている場所でのみ上書きできます。

### 職務の分離

どの1人も、競合する操作を実行できてはいけません。例えば、コードを書くことと、そのデプロイを承認することや、IAMを管理することと、それを監査することです。次の方法で実現します。

- 開発者、リリース承認者、セキュリティ管理者、監査人を、別々のグループにする。
- デプロイはパイプラインだけで行い、人が本番への直接の書き込み権限を持たないようにする。
- パイプラインの承認ステップは、別のグループが行う。
- セキュリティと監査のログは、アプリケーションチームが変更できない別のプロジェクトに置く。
- 緊急時用のブレークグラスアカウントを用意し、監視とレビューを行う。

### 時間をかけた最小権限

**IAM Recommender**と**Policy Analyzer**を使って、未使用の権限を見つけ、広すぎるロールをより狭いロールに置き換えます。アクセスは四半期ごとにレビューしてください。

### フォルダ構造の設計

よく使われるパターンは2つあります。**環境を最初に**(本番と非本番を最上位に置き、その下に事業部門を置く)は、本番全体に厳しいポリシーを一度に適用しやすくします。**事業部門を最初に**(小売、決済などを最上位に置き、その下に環境を置く)は、部門ごとにルールや予算がまったく異なる企業に向いています。多くの組織では、浅い構造を組み合わせます。共有サービス、セキュリティ、サンドボックスのための数個の最上位フォルダを作り、事業部門の中に環境のフォルダを置きます。どちらを選ぶ場合でも、階層は浅く(3〜4段階)保ち、フォルダには一貫した名前を付け、プロジェクト作成を自動化してください。そうすれば、すべてのプロジェクトが正しい場所に作られ、所有者、コストセンター、データ分類のラベルが付きます。

```oca-walkthrough
{
  "id": "pca-l-3-1-org-hierarchy",
  "mode": "flow",
  "platform": "Cloud Resource Manager",
  "title": "階層全体にわたるIAMおよび組織ポリシー継承",
  "caption": "上位ノードで設定したポリシーは下位へ継承され統制を簡素化します。",
  "trademark": "Google Cloud Professional Cloud Architect 試験ガイドに基づく構成図解です。Google Cloud、BigQuery、GKE、Cloud Run、Pub/Sub、Dataflow、Cloud Interconnect は Google LLC の商標です。OpenCert Academy は Google LLC と提携していません。",
  "nodes": [
    {
      "id": "org",
      "label": "Organization",
      "sub": "ルートドメイン"
    },
    {
      "id": "folder",
      "label": "Folders",
      "sub": "本番 / 非本番"
    },
    {
      "id": "proj",
      "label": "Projects",
      "sub": "課金と分離"
    },
    {
      "id": "res",
      "label": "Resources",
      "sub": "VM / Bucket / BQ"
    }
  ],
  "steps": [
    {
      "label": "1. Organizationルート",
      "note": "許可リージョンやドメイン制限共有などの全社ガードレールを適用します。",
      "activeNodes": [
        "org"
      ]
    },
    {
      "label": "2. 部門・環境フォルダ",
      "note": "Production、Staging、Sandboxの方針を分離します。",
      "activeNodes": [
        "folder"
      ]
    },
    {
      "label": "3. プロジェクト信頼境界",
      "note": "API、課金、クォータ、ワークロードIAMを分離します。",
      "activeNodes": [
        "proj"
      ]
    },
    {
      "label": "4. 個別リソース",
      "note": "実効権限は継承Allowの和からDenyポリシーを引いた結果です。",
      "activeNodes": [
        "res"
      ]
    }
  ]
}
```

## Apply least privilege with groups, custom roles, and conditions

The architect's redesign:

1. **Hierarchy**: organization `fintech.example` with folders `production`, `non-production`, `sandbox`, `shared-services`, `security`; inside production, folders per business line; one project per application per environment, created by a project factory pipeline.
2. **Groups** from the identity provider synced to Cloud Identity: `payments-devs`, `payments-release-approvers`, `platform-admins`, `security-admins`, `auditors`.
3. **Roles**: developers get Viewer-level predefined roles in production and full predefined developer roles in non-production; deployments to production run as a pipeline service account; release approvers can approve pipeline steps but cannot change code repositories.
4. **Guardrails**: organization policies for EU-only locations, no service account keys, uniform bucket-level access, domain-restricted sharing; a deny policy preventing anyone but `platform-admins` from deleting production projects.
5. **Audit**: logs routed to a locked log bucket in the `security` folder; `auditors` have read-only access there.

A deny policy as a guardrail:

```json
{
  "displayName": "Deny project deletion except platform admins",
  "rules": [{
    "denyRule": {
      "deniedPrincipals": ["principalSet://goog/public:all"],
      "exceptionPrincipals": ["principalSet://goog/group/platform-admins@fintech.example"],
      "deniedPermissions": ["cloudresourcemanager.googleapis.com/projects.delete"]
    }
  }]
}
```

本番のOwnerの割り当ては、140から、3つのブレークグラスIDに減りました。

### アクセスレビューと参加・異動・離脱

人が仕事を変えると、アクセスの設計は破綻します。Google Cloudのグループを、HR主導の ID のライフサイクルに結び付けてください。誰かが参加したら、その役割に応じたグループのメンバーシップを与えます。チームを異動したら、古いグループを外します。離脱したら、ID プロバイダがすべての場所でそのIDを無効にします。四半期ごとのレビューでは、グループの所有者がメンバーを確認します。IAM Recommenderのレポートを使って、未使用のロールを削除します。

外部CI/CDやKubernetesには静的JSON鍵ではなくWorkload Identity Federationで短期トークンを使ってください。

:::predict IAMポリシーは個人メールではなくGoogleグループへ付与すべきなのはなぜですか。
職務と権限の整合性を保ち、入社・異動・退職時の更新を一元化してポリシー肥大化を防げるためです。
:::

:::warning プリミティブOwner/Editor権限や長期サービスアカウント鍵を付与しない
- **本番での基本ロールの使用。** OwnerとEditorは、あまりにも多くの権限を与えます。事前定義ロールかカスタムロールを使ってください。
- **個人へのロールの付与。** 離脱者がアクセスを保持し続けます。グループに付与してください。
- **サービスアカウントの共有。** 1つの侵害が多くのアプリケーションに影響します。ワークロードごとに1つのサービスアカウントを使ってください。
- **サービスアカウントキー。** キーは漏えいします。アタッチされたIDとフェデレーションを使い、キーの作成をブロックしてください。
- **フラットなプロジェクト構造。** ポリシーを一貫して適用できません。ポリシーの必要性に合わせてフォルダを設計してください。
- **同じ人がコードを書き、承認する。** グループとパイプラインを通じて、職務を分離してください。

- **監視のないブレークグラスアカウント。** 高い権限を持つ緊急用アカウントは、攻撃者にとって魅力的な標的です。認証情報は安全に保管し、サインインのたびにアラートを出し、使われるたびにレビューしてください。
:::

:::exam-lens 組織から個別リソースまでのIAM継承を追跡する
- ポリシーの継承を前提に、組織、フォルダ、プロジェクトを設計できること。
- 基本ロール、事前定義ロール、カスタムロール、許可ポリシーと拒否ポリシー、条件を選べること。
- サービスアカウントのベストプラクティスと、キーを使わない認証を適用できること。
- ガードレールとして組織のポリシーを使えること。
- グループ、パイプライン、独立した監査プロジェクトで、職務の分離を実現できること。

主なポイント:

- リソース階層は、IAMと組織のポリシーをリソースまで引き継ぎます。
- 最小権限のロールはグループに付与し、本番では基本ロールを避けてください。
- ワークロードごとに1つのサービスアカウントを使い、キーは作らないでください。
- 組織のポリシーと拒否ポリシーは、権限に関係なく有効なガードレールです。
- 職務の分離により、リスクの高い操作を1人だけで完了させないようにできます。
- フォルダ構造は浅く保ち、プロジェクト作成は自動化し、所有者、コストセンター、データ分類のラベルを付けてください。
:::
