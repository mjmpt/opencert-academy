---
id: ace-l-4.1b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-4.1]
lang: ja
title: "IAM 条件、拒否ポリシー、監査、組織レベルの制御"
summary: "条件や時間制限の追加、拒否ポリシーによる権限のブロック、アクセス変更の監査、組織ポリシーと VPC Service Controls による追加ガードレールの設定を学びます。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/iam/docs/conditions-overview
    title: "IAM Conditions overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["condition"]
  - url: https://cloud.google.com/iam/docs/deny-overview
    title: "Deny policies (Google Cloud)"
    checked: 2026-11-23
    expect: ["deny"]
  - url: https://cloud.google.com/logging/docs/audit
    title: "Cloud Audit Logs overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["admin activity"]
  - url: https://cloud.google.com/resource-manager/docs/organization-policy/overview
    title: "Introduction to the Organization Policy Service (Google Cloud)"
    checked: 2026-11-23
    expect: ["constraints"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 運用シナリオ
コンサルタントが、ちょうど 2 週間だけ本番ログにアクセスする必要があります。セキュリティ チームは、プロジェクトの Owner であっても誰も中央監査バケットを削除できないようにしたいと考えています。サポート グループは `tier=web` ラベルの付いた VM だけを再起動できるようにする必要があります。また、先月の誤付与を受けて、過去 30 日間のすべての IAM 変更を確認する手段も必要です。条件、拒否ポリシー、監査ログを使用します。
:::

## IAM Condition、Deny ポリシー、監査ログ

### IAM 条件

**IAM 条件**はロール バインディングにアタッチされる式であり、条件が true と評価された場合にのみロールが適用されます。式には Common Expression Language (CEL) が使われ、次のような属性をチェックできます。

| 属性 | 使用例 |
|---|---|
| `request.time` | 指定日時に開始または失効するアクセス、あるいは営業時間内のみのアクセス |
| `resource.name` | 名前のプレフィックスで対象リソースを制限します |
| `resource.type` | リソースの種類を限定します |
| `resource.service` | 対象サービスを限定します |
| リソース タグ | 指定されたタグ (`resource.matchTag`) を持つリソースに限定します |

条件は多くのサービスとロール タイプでサポートされていますが、すべてではありません。基本ロールはすべてのリソースで条件をサポートしているわけではありません。条件を保持するにはポリシー バージョンが 3 である必要があり、条件付きバインディングを追加すると `gcloud` コマンドが自動的に設定します。

### タグとラベル

**ラベル**はフィルタリングやコスト レポートに使う Key-Value メタデータです。セキュリティ境界では**なく**、IAM 条件では使用できません。**タグ**は組織、フォルダー、またはプロジェクト階層にアタッチされる独立したリソースです。タグは IAM 条件と組織ポリシーの両方で利用できるため、「web とタグ付けされた VM のみ」の制御に適したツールです。アクセス制御にはタグを選び、コスト管理や整理にはラベルを選びます。

### 拒否ポリシー

**IAM 拒否ポリシー**は、許可ポリシーの内容にかかわらずプリンシパルが使用できない権限を列挙します。拒否は許可より**前に**評価されるため、拒否が優先されます。拒否ルールを条件で絞り込んだり、特定のプリンシパルに**例外**を追加したりできます。拒否ポリシーは組織、フォルダー、プロジェクトにアタッチし、`gcloud iam policies` で管理します。監査バケットの削除防止、セキュリティ サービスの無効化防止、緊急対応 (break-glass) グループを除く外部公開リソースの作成禁止などのガードレールとして使用します。プリンシパル アクセス境界ポリシーは、特定のプリンシパル群がそもそもアクセスできるリソース範囲を制限することで、さらなる保護層を追加します。

### アクセスの評価

リクエストがあると、IAM は組織ポリシー (構成ルール用)、拒否ポリシー、プリンシパル アクセス境界、条件を含む許可ポリシーの順にチェックします。どの拒否にも一致せず、かつ許可に一致した場合にのみアクセスが許可されます。基本原則は**最初に拒否、次に許可**です。

### IAM の監査

**Admin Activity 監査ログ**は、呼び出し元、時刻、変更前後のポリシーとともにすべてのポリシー変更 (`SetIamPolicy`) を記録します。Data Access ログを有効にすると、IAM データの読み取りも記録されます。新しい Owner の付与やサービス アカウント キーの作成などの重要な変更にはログベースのアラートを使用します。**Policy Analyzer** は継承されたアクセスやグループ メンバーシップを含めて誰が何にアクセスできるかを検索します。**Security Command Center** は過剰に許可された IAM を検出して警告できます。

### アクセスの定期的な見直し

条件や拒否ポリシーは強力なため、他のアクセス権と同様に定期的に確認します。IAM Recommender などの Policy Intelligence ツールはプリンシパルが使用していないロールの削除を提案し、Policy Troubleshooter はプリンシパルが権限を持っている、または持っていない理由を説明します。高権限ロールとすべての拒否ポリシーについて四半期ごとのレビューをスケジュールし、変更履歴を記録します。

## 期間限定と明示的拒否の制御を重ねる

コンサルタントに 2 週間のログ閲覧権限を付与します。条件によりバインディングは自動的に期限切れになります。

```bash
gcloud projects add-iam-policy-binding ecom-web-prod-4821 \
  --member="user:consultant@partner.example" --role="roles/logging.viewer" \
  --condition='expression=request.time < timestamp("2026-12-07T00:00:00Z"),title=consultant-until-dec7,description=Temporary access for audit support'
```

サポート グループを `tier=web` タグが付いた VM のみに制限します。まず組織にタグのキーと値を作成し、次にバインディングで条件を使用します。

```bash
gcloud resource-manager tags keys create tier --parent=organizations/ORG_ID
gcloud resource-manager tags values create web --parent=ORG_ID/tier

gcloud projects add-iam-policy-binding ecom-web-prod-4821 \
  --member="group:support@retail.example" --role="roles/compute.instanceAdmin.v1" \
  --condition='expression=resource.matchTag("ORG_ID/tier","web"),title=web-vms-only'
```

`retail-audit-` で始まるバケットをセキュリティ グループ以外の誰も削除できないようにする拒否ポリシーを作成します。

```bash
cat > deny-audit.json <<'EOF'
{
  "displayName": "Protect audit buckets",
  "rules": [{
    "denyRule": {
      "deniedPrincipals": ["principalSet://goog/public:all"],
      "exceptionPrincipals": ["principalSet://goog/group/security-admins@retail.example"],
      "deniedPermissions": ["storage.googleapis.com/buckets.delete"],
      "denialCondition": {
        "expression": "resource.matchTag('ORG_ID/protect','audit')",
        "title": "audit buckets"
      }
    }
  }]
}
EOF
gcloud iam policies create protect-audit --attachment-point=cloudresourcemanager.googleapis.com/organizations/ORG_ID \
  --kind=denypolicies --policy-file=deny-audit.json
```

正確なプリンシパル文字列と権限文字列は拒否ポリシーの仕様に従うため、適用前に IAM 権限リファレンスで正しい権限名を確認します。

過去 30 日間のすべての IAM 変更を確認します。

```bash
gcloud logging read 'protoPayload.methodName="SetIamPolicy" AND timestamp>="2026-10-24T00:00:00Z"' \
  --project=ecom-web-prod-4821 --limit=50 \
  --format="table(timestamp,protoPayload.authenticationInfo.principalEmail,protoPayload.resourceName)"
```

Policy Analyzer に監査バケットを削除できるプリンシパルを問い合わせます。

```bash
gcloud asset analyze-iam-policy --organization=ORG_ID \
  --full-resource-name=//storage.googleapis.com/projects/_/buckets/retail-audit-archive \
  --permissions=storage.buckets.delete
```

### 制御の階層化

| レイヤー | 答える問い |
|---|---|
| 条件付き許可ポリシー | 誰が、いつ、どのリソースに対して何を実行できるか |
| 拒否ポリシー | いかなる場合でも禁止される操作は何か |
| 組織ポリシー | どのような構成の存在が許可されるか |
| VPC Service Controls | どの境界からデータが外に出られるか |
| 監査ログ | 実際に何が行われたか |

VPC Service Controls (PCA コースで扱うレッスン) は BigQuery や Cloud Storage などのサービスの周囲に**境界**を作成し、有効な IAM 権限を持つユーザーであっても境界外のプロジェクトへデータをコピーできないようにします。

```oca-lab
{
  "id": "ace-l-4-1b-iam-deny",
  "type": "policy",
  "title": "IAM Deny ポリシーの優先順位評価",
  "prompt": "広い Allow ロールがあっても prod-ledger バケット削除を明示的 Deny で阻止しつつ、読取は維持してください。",
  "trademark": "Google Cloud ドキュメントに基づくシミュレーションです。Google Cloud、gcloud、Compute Engine、GKE、Cloud Storage、Cloud IAM は Google LLC の商標です。OpenCert Academy は Google と提携または推奨されていません。",
  "rules": [
    {
      "id": "allow-proj-editor",
      "effect": "ALLOW",
      "subject": "group:platform-ops",
      "action": "storage.buckets.delete",
      "resource": "bucket/prod-ledger",
      "enabled": true
    },
    {
      "id": "deny-prod-delete",
      "effect": "DENY",
      "subject": "group:platform-ops",
      "action": "storage.buckets.delete",
      "resource": "bucket/prod-ledger",
      "enabled": false
    },
    {
      "id": "allow-read-ledger",
      "effect": "ALLOW",
      "subject": "group:platform-ops",
      "action": "storage.objects.get",
      "resource": "bucket/prod-ledger",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "prod-ledger バケット削除",
      "subject": "group:platform-ops",
      "action": "storage.buckets.delete",
      "resource": "bucket/prod-ledger",
      "expect": "DENY",
      "explain": "明示的 Deny ポリシーを有効化すると常に Allow より優先されます。"
    },
    {
      "label": "prod-ledger オブジェクト読取",
      "subject": "group:platform-ops",
      "action": "storage.objects.get",
      "resource": "bucket/prod-ledger",
      "expect": "ALLOW",
      "explain": "対象限定 Deny により読取は影響を受けません。"
    }
  ]
}
```

## 運用上の注意点

- **IAM 条件にラベルを使用する。** サポートされていません。タグを使用します。
- **拒否が許可に優先することを忘れる。** 例外は明示的に列挙する必要があります。
- **未対応サービスに条件を設定する。** バインディングが失敗するか、期待どおりに適用されません。サポート対象のリソース タイプを確認します。
- **有効期限のない一時アクセス。** 放置されて恒久的な権限になってしまいます。`request.time` を使用します。
- **`SetIamPolicy` に対するアラートがない。** 危険な権限付与が見逃されます。
- **広範な拒否で自分自身をロックアウトする。** 緊急用 (break-glass) の例外を残し、小さな範囲からテストします。

:::warning 明示的なDenyはすべてのAllow bindingより優先される
userがfolderまたはorganizationから`roles/owner`や`roles/editor`を継承していても、一致する**IAM Deny policy**があればdeny対象permissionは拒否されます。緊急復旧用break-glass accountがアクセスを失わないよう、**IAM Condition**または**principal exemption**でdeny policyのscopeを慎重に設定します。
:::

:::predict contractorに週末の移行時間だけproject上の`roles/compute.instanceAdmin.v1`を与え、月曜09:00 UTCに手動cleanupなしで自動失効させます。どのIAM機能を使いますか。
IAM role bindingに時間条件式 (`request.time < timestamp("2027-01-01T09:00:00Z")`) を使う**IAM Condition**を付けます。設定時刻になるとaccessが自動失効します。
:::

**IAM Condition** (resource name prefix、tag、時間帯)を**Cloud Audit Logs**のreviewと組み合わせ、機密production folderのleast privilegeを検証可能な状態に保ちます。

有効な**IAM Deny policy**と**IAM Condition**は、business owner、有効期限、exemption groupと併せて文書化します。許可されているadmin commandが失敗した際、on-call responderが原因調査に時間を使わずに済みます。期限付きconditionは毎月確認し、期限切れgrantがpolicy fileやTerraform stateに残っていないことを確かめます。

重要なIAM Deny policyにはMFA保護されたbreak-glass exemption groupを必ず文書化します。緊急担当者がpolicy修正を待たずに誤設定されたproduction projectを復旧できます。

新しいIAM ConditionやDeny policyはnon-production staging folderで先に試します。予期しないdeny ruleがdeployment時間帯にlive customer workloadやCI pipelineを中断しないようにします。監査用に正確なJSON/YAML policy定義をpull request承認と一緒にversion controlへ保存します。

IAM policy変更はnon-production projectで先に確認し、rollbackしやすいよう検証済みpolicy snapshotをchange ticketに保存します。

:::exam-lens 試験で問われるポイント
- ロール バインディングに時間制限またはリソース制限の条件を追加します。
- 「最初に拒否、次に許可」の評価順と、拒否ポリシーが適切なツールとなる場面を説明します。
- タグ (セキュリティ制御) とラベル (整理とコスト管理) を区別します。
- Admin Activity ログと Policy Analyzer を通じて IAM の変更を監査します。
- IAM の上に組織ポリシーと境界を重ねて多層化します。
:::
