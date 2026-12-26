---
id: soa-l-4.1c
exam: soa-c03
exam_version: exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)
objective_ids:
- soa-4.1
lang: ja
title: Organizations、IAM Identity Center、AWS Config による複数アカウント環境のセキュリティ確保
summary: サービスコントロールポリシー、IAM Identity Center のアクセス許可セット、Config の適合パック、Trusted Advisor のセキュリティチェックを、アカウントをまたいでどう連携するかとともに解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
  title: Service control policies (SCPs)
  checked: 2026-12-08
  expect:
  - management account
  - explicit
- url: https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html
  title: What is IAM Identity Center?
  checked: 2026-12-08
  expect:
  - IAM Identity Center
  - permission sets
- url: https://docs.aws.amazon.com/config/latest/developerguide/conformance-packs.html
  title: Conformance packs for AWS Config
  checked: 2026-12-08
  expect:
  - conformance pack
  - remediation
- url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
  title: AWS Trusted Advisor
  checked: 2026-12-08
  expect:
  - Trusted Advisor
  - close security gaps
review:
  expert:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
会社は、AWS アカウントを 1 つから 12 に移行しました。財務、開発、本番環境にはそれぞれ独自のアカウントがあり、共有のログ記録アカウントに監査証跡があります。監査人から 3 つの要求がありました。本番環境で誰も CloudTrail を停止できないことの証明、エンジニアが IAM ユーザーではなく会社の ID でサインインしていることの証明、暗号化のベースラインを満たしていないアカウントを示すレポートです。変更作業は 1 回の週末だけで、本番チームはサービスを停止できません。

このレッスンでは、複数アカウントの制御がどのように組み合わさるかを扱います。AWS Organizations は、サービスコントロールポリシーを通じて各アカウントの外枠を設定します。IAM Identity Center は、アクセス許可セットを使って人にアカウントへのアクセスを与えます。AWS Config はリソースの設定をルールと照合し、適合パックはそのルールをまとめます。Trusted Advisor はアカウント単位のセキュリティチェックを追加します。それぞれの制御は別の質問に答えるため、試験では、要件に合う制御を選べるかが問われます。
:::

## 押さえておくべきこと

### サービスコントロールポリシーは外枠を設定する

サービスコントロールポリシー（SCP）は、AWS Organizations のルート、組織単位（OU）、またはアカウントに付与されるポリシーの種類です。SCP は権限を付与しません。影響を受けるアカウントの ID が使える最大の権限を制限します。現在のドキュメントによると、アカウントより上のレベルの Allow ステートメントに含まれていない権限や、Deny ステートメントに含まれている権限は使えません。ユーザー自身の IAM ポリシーでその権限が許可されていても、ユーザーはその権限を使えません。

SCP は、メンバーアカウントにのみ影響します。管理アカウントのユーザーやロールは制限しません。これはよく出る試験のポイントです。すべてのメンバーアカウントで `cloudtrail:StopLogging` をブロックするガードレールがあっても、管理アカウントの管理者は止められません。管理アカウントは、少人数での管理、MFA、監視など、別の制御で保護します。

よくあるガードレールは、監査証跡を無効化するアクション（`cloudtrail:StopLogging` や `cloudtrail:DeleteTrail` など）を、すべてのメンバーアカウントで拒否します。

### 従業員のアクセスには IAM Identity Center

IAM Identity Center は、AWS アカウントと対応するアプリケーションへのシングルサインオンを提供します。ID ソースに接続します。既存の ID プロバイダーがない場合は、Identity Center で直接ユーザーを作成して管理できます。人は一度サインインし、アカウントとロールを選びます。主要な概念はアクセス許可セットです。アクセス許可セットは、割り当てられた各アカウントで IAM Identity Center が IAM ロールに変換するテンプレートです。グループにアクセス許可セットを使ってアカウントを割り当てると、そのグループの人はロールを使ってそのアカウントにサインインできます。

これは「エンジニアが IAM ユーザーを使うべきではない」という要件への答えです。アクセスはグループとアクセス許可セットから得られ、サインインは一元化されます。人に長期的なアクセスキーは不要です。

Identity Center は Organizations と連携します。管理アカウントで有効にし、管理作業を別のアカウントに委任できます。

### AWS Config のルールと適合パック

AWS Config は設定項目を記録し、ルールに照らして評価します。Config ルールは AWS が管理するものもあれば、カスタムのものもあります。適合パックは、Config ルールと修復アクションをまとめて 1 つの単位としてデプロイするものです。AWS マネージドの適合パックは事前定義されています。カスタムの適合パックは、ルールを列挙した YAML テンプレートを使います。

アカウントとリージョンにデプロイされた適合パックは、各ルールのコンプライアンス結果を生成します。監査の要求では、同じパックを各アカウントにデプロイし、コンプライアンスの概要を読みます。非準拠のルールは、ベースラインに違反しているリソース（暗号化されていないボリュームなど）を示します。

Config は、まず検出のためのツールです。修復アクションで設定を修正できますが、自動修復を本番環境で安全に使えるかどうかは、自分で判断する必要があります。

### アカウント単位のチェックには Trusted Advisor

AWS Trusted Advisor は環境を検査し、対応すべきアクションを推奨します。チェックは、サービスの制限、セキュリティ、耐障害性などのカテゴリに分けられています。セキュリティと耐障害性のカテゴリには、セキュリティ上の不備を指摘するチェックが含まれます。使えるチェックは、サポートプランによって決まります。ドキュメントによると、ベーシックサポートプランでは、すべてのサービスの制限のチェックと、選択されたセキュリティおよび耐障害性のチェックを利用できます。全体のセットは、ビジネスサポート、エンタープライズサポート、Unified Operations で利用できます。チェックの結果は推奨事項であり、設定を強制するものではありません。

### 4 つの制御の比較

| 制御 | 対象範囲 | 役割 | 強制するか、検出するか |
|---|---|---|---|
| サービスコントロールポリシー | 組織、OU、またはアカウント | メンバーアカウントで使える権限の上限を制限する | 強制する |
| IAM Identity Center | アカウントへの従業員のサインイン | アクセス許可セットを通じて、人に一時的なロールセッションを与える | アクセスを強制する |
| Config の適合パック | アカウントとリージョン | リソースの設定をルールのまとまりと照合する | 検出する。修復もできる |
| Trusted Advisor | アカウント | セキュリティやサービスの制限などのカテゴリで修正を推奨する | 推奨する |

## 実際の仕組み

CloudTrail のガードレールとして、証跡を停止または削除するアクションを拒否する SCP を作成します。このポリシーを `deny-cloudtrail-changes.json` として保存し、本番環境の組織単位に付与します。

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Sid": "DenyAuditTrailChanges",
    "Effect": "Deny",
    "Action": [
      "cloudtrail:StopLogging",
      "cloudtrail:DeleteTrail",
      "cloudtrail:UpdateTrail"
    ],
    "Resource": "*"
  }]
}
```

```bash
aws organizations create-policy \
  --name deny-cloudtrail-changes \
  --type SERVICE_CONTROL_POLICY \
  --description "Protect the audit trail in member accounts" \
  --content file://deny-cloudtrail-changes.json

aws organizations attach-policy \
  --policy-id p-examplepolicyid \
  --target-id ou-exampleroot-exampleou
```

上記のポリシー ID と OU ID はプレースホルダーです。ガードレールが有効であると判断する前に、`aws organizations list-policies-for-target` で結果を確認してください。

Identity Center の要件については、アクセス許可セットと、エンジニアグループのアカウント割り当てを一覧表示します。これにより、人がすでに Identity Center を通じてサインインしているかどうかを確認できます。

```bash
aws sso-admin list-permission-sets --instance-arn arn:aws:sso:::instance/ssoins-exampleinstance
```

暗号化のレポートについては、対象のすべてのアカウントとリージョンに AWS マネージドの適合パックをデプロイし、そのパックのコンプライアンスの概要を読みます。

```bash
aws configservice describe-conformance-packs
aws configservice describe-conformance-pack-compliance \
  --conformance-pack-name Operational-Best-Practices-for-Encryption
```

上記のパック名は例です。デプロイの結果に表示された名前を使ってください。非準拠のルールごとに、不合格のリソースが一覧表示されます。その一覧が、本番チームの変更計画になります。

:::warning よくある落とし穴
- **SCP が管理アカウントを止めると想定すること。** SCP は管理アカウントに影響しません。別の制御で保護してください。
- **SCP で権限を付与しようとすること。** SCP は制限するだけです。ID は、自分のポリシーまたはリソースポリシーで許可を受けている必要があります。
- **Identity Center の稼働後にエンジニア用の IAM ユーザーを作成すること。** 長期的なキーを持つユーザーは、一元化されたサインインとセッションの有効期限を回避してしまいます。
- **Config ルールの非準拠を修正済みとして読むこと。** 非準拠の結果は検出結果です。修復には、本番環境への影響についての判断が必要です。
- **Trusted Advisor を完全な監査とみなすこと。** そのチェックは推奨事項であり、使えるチェックはサポートプランによって異なります。
- **適合パックを 1 つのアカウントにだけデプロイすること。** 12 アカウントの監査では、対象のすべてのアカウントとリージョンにパックが必要です。
:::

:::exam-lens 試験のポイント
- SCP を選んでメンバーアカウントの権限の上限を設定し、管理アカウントには影響しないことを覚えておく。
- 従業員のアカウントアクセスにはアクセス許可セットを使う IAM Identity Center を選ぶ。
- Config の適合パックがルールをまとめ、非準拠を検出すること、そして修復がその後に非準拠を修正できることを知っておく。
- Trusted Advisor はカテゴリごとに推奨事項を提示し、使えるチェックはサポートプランによって決まることを理解する。
- 複数アカウントの要件を適切な制御に対応付け、誤った制御で権限を付与しないようにする。
:::

```oca-lab
{
  "id": "org-guardrail-review",
  "title": "組織の統制レイヤーを追跡する",
  "type": "branch",
  "start": "org",
  "nodes": {
    "org": {
      "prompt": "財務チームにアクセス許可セットが割り当てられていますが、サービス操作が拒否されます。アクセス許可セットは操作を許可しています。アカウントが属する OU の SCP には明示的な拒否があります。どのレイヤーをレビューすべきですか。",
      "choices": [
        {
          "label": "アカウントに適用される OU ポリシーの継承を追跡し、組織の変更手順に沿って SCP の明示的な拒否をレビューする。",
          "verdict": "best",
          "outcome": "継承された制限が明らかになります。",
          "explain": "SCP はアカウントで使用できる権限の上限を設定します。ID のアクセス許可セットで明示的な拒否を上書きすることはできません。",
          "next": "verify"
        },
        {
          "label": "アクセス許可セットにアクションを再度追加し、ユーザーへの割り当てをもう 1 つ作る。",
          "verdict": "avoid",
          "outcome": "割り当てを追加しても拒否は解除されません。",
          "explain": "アクセス許可セットはすでにアクションを許可しています。割り当てを重複させても、組織レベルの境界は変わりません。"
        }
      ]
    },
    "verify": {
      "prompt": "SCP がブロック要因だと確認されました。サービス所有者は、1 つのワークロードアカウントでそのアクションが必要だと記録しています。展開前に管理者は何を確認すべきですか。",
      "choices": [
        {
          "label": "ワークロードがすぐ再試行できるように、組織全体から SCP を削除する。",
          "verdict": "avoid",
          "outcome": "無関係なアカウントまで保護を失います。",
          "explain": "組織全体からの削除は、記録されたアカウントの必要範囲を超え、関係のないワークロードのガードレールも取り除きます。"
        },
        {
          "label": "提案された SCP の対象範囲とアカウントの配置をレビューし、ガードレール変更後もアクセス許可セットが必要なタスクだけを許可することを確認する。",
          "verdict": "best",
          "outcome": "対象アカウントに限定して例外を検証できます。",
          "explain": "組織の境界変更と ID への許可付与は別々の判断です。意図したアカウント範囲と、最小権限の ID 許可の両方を確認します。"
        }
      ]
    }
  }
}
```

:::predict ユーザーに財務アカウントのアクセス許可セットが割り当てられていますが、サービス設定の変更が拒否されます。アクセス許可セットにはそのアクションが含まれていますが、アカウントが属する組織単位の SCP はそのサービスを拒否しています。どのレイヤーが結果を説明しますか。
組織レベルの SCP が説明します。SCP はメンバーアカウントで使用できる権限の上限を定めるため、ID のアクセス許可セットがアクションを許可していても、SCP の明示的な拒否が優先されます。組織の変更手順で OU のポリシー継承と拒否を確認します。
:::

## まとめ

- AWS Organizations の SCP は、メンバーアカウントの権限の上限を制限します。権限を付与するものではなく、管理アカウントには影響しません。
- IAM Identity Center は、アクセス許可セットを通じて人にロールのアクセスを与えます。これにより、IAM ユーザーは不要になります。
- AWS Config の適合パックは、ルールと修復アクションをまとめ、非準拠のリソースを報告します。
- Trusted Advisor は、カテゴリごとに修正を推奨します。使えるチェックはサポートプランによって決まります。
- 制御を組み合わせて使います。ガードレールで防止し、Config で検出し、Trusted Advisor で推奨します。
