---
id: ace-l-4.1b
exam: gcp-ace
lang: ja
title: "IAM 条件、拒否ポリシー、監査、組織レベルの制御"
summary: "条件や時間制限の追加、拒否ポリシーによる権限のブロック、アクセス変更の監査、組織ポリシーと VPC Service Controls による追加ガードレールの設定を学びます。"
---

## シナリオ

コンサルタントが、ちょうど 2 週間だけ本番ログにアクセスする必要があります。セキュリティ チームは、プロジェクトの Owner であっても誰も中央監査バケットを削除できないようにしたいと考えています。サポート グループは `tier=web` ラベルの付いた VM だけを再起動できるようにする必要があります。また、先月の誤付与を受けて、過去 30 日間のすべての IAM 変更を確認する手段も必要です。条件、拒否ポリシー、監査ログを使用します。

## 押さえておくべきこと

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

## 実際の仕組み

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

## よくある落とし穴

- **IAM 条件にラベルを使用する。** サポートされていません。タグを使用します。
- **拒否が許可に優先することを忘れる。** 例外は明示的に列挙する必要があります。
- **未対応サービスに条件を設定する。** バインディングが失敗するか、期待どおりに適用されません。サポート対象のリソース タイプを確認します。
- **有効期限のない一時アクセス。** 放置されて恒久的な権限になってしまいます。`request.time` を使用します。
- **`SetIamPolicy` に対するアラートがない。** 危険な権限付与が見逃されます。
- **広範な拒否で自分自身をロックアウトする。** 緊急用 (break-glass) の例外を残し、小さな範囲からテストします。

## 試験のポイント

- ロール バインディングに時間制限またはリソース制限の条件を追加します。
- 「最初に拒否、次に許可」の評価順と、拒否ポリシーが適切なツールとなる場面を説明します。
- タグ (セキュリティ制御) とラベル (整理とコスト管理) を区別します。
- Admin Activity ログと Policy Analyzer を通じて IAM の変更を監査します。
- IAM の上に組織ポリシーと境界を重ねて多層化します。

## まとめ

- 条件により、時間、リソース名、タイプ、またはタグでロールの適用範囲を絞り込めます。
- 拒否ポリシーは許可に優先し、例外付きのガードレールを強制します。
- タグはアクセス制御に使えますが、ラベルは使えません。
- Admin Activity ログは各 IAM 変更を記録し、アラートの入力にできます。
- Policy Analyzer は階層全体での有効なアクセス権を表示します。
- IAM を組織ポリシーおよび境界と組み合わせて多層防御を実現します。
