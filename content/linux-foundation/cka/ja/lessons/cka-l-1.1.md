---
id: cka-l-1.1
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.1]
lang: ja
title: "RBAC: Role、Binding、最小権限"
summary: "Role、ClusterRole、RoleBinding、ClusterRoleBinding を用いたロールベースアクセス制御を管理します。"
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/reference/access-authn-authz/rbac/
    title: "RBAC (Kubernetes)"
    checked: 2026-12-23
    expect: ["Role-based access control (RBAC) is a method of regulating access"]
  - url: https://www.cncf.io/certification/expert/cka
    title: "CKA (CNCF)"
    checked: 2026-12-23
    expect: ["Cluster Architecture, Installation & Configuration", "Troubleshooting"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief インシデントチケット: 広範な cluster-admin 付与により Namespace 削除の実行者が特定できない
プラットフォームチームは移行期間中の申請を減らすため、すべての開発者と CI ランナーに `cluster-admin` を付与しました。1 か月後、パイプラインスクリプトが共有レポートサービスを含む Namespace を削除しました。監査ログには認証済み ID が記録されていましたが、多数のユーザーとボットが同じ無制限権限を共有していました。セキュリティ責任者は最小権限への再設計を求めました。配信チームには Namespace スコープの Role、ワークロードごとに専用の ServiceAccount、真にクラスタスコープが必要な場合のみ ClusterRole を用い、チケット完了前に `kubectl auth can-i` の証拠を示す必要があります。
:::

## Role、ClusterRole、および加算型 RBAC ルール

Kubernetes の Role-Based Access Control (RBAC) は、`rbac.authorization.k8s.io/v1` API グループのオブジェクトで権限を評価します。RBAC ルールは厳密に加算型です。ネイティブ RBAC には明示的な拒否ルールがありません。あるリソースに対する動詞を許可するルールが存在しない場合、API サーバーはそのリクエストを拒否します。このため、ゼロ権限から出発し、作業に必要な最小限の権限だけを付与します。

`Role` は単一 Namespace 内のルールを保持します。`pods`、`deployments`、`configmaps`、`secrets` などの Namespace スコープリソースに対し、`get`、`list`、`watch`、`create`、`update`、`patch`、`delete` といった動詞を許可します。`ClusterRole` は Namespace に属しません。利用方法は 3 つあります。`nodes` や `persistentvolumes` のようなクラスタスコープリソースへの権限付与、`/healthz` のような非リソースエンドポイントへの権限付与、そして `RoleBinding` で各 Namespace に個別に割り当てる再利用可能なルールセットの定義です。

各ルールでは `apiGroups`、`resources`、`verbs` を指定します。コア API グループは YAML で空文字列 `""` と記述し、`pods`、`services`、`configmaps`、`secrets`、`nodes` が含まれます。`deployments` や `statefulsets` は `apps` API グループです。`apiGroups` の指定誤りは、作成した Role が期待通りに機能しない典型的な原因です。`resourceNames` を使って特定の名前付きオブジェクト(例: 単一の ConfigMap)に制限できますが、`create` リクエストでは作成前のオブジェクト名が URL パスに保証されないため制限できません。

動詞はリソースと同様に重要です。読み取り動詞が常に安全とは限りません。`secrets` に対する `get`、`list`、`watch` は、認証情報やトークンを base64 エンコード形式で読み取れる権限です。特権 ServiceAccount が存在する Namespace で `pods` の `create` を許可すると、そのアカウントや Secret をマウントする Pod を起動できてしまいます。便宜上まとめて付与せず、動詞ごとに必要な権限かどうかを判断してください。

| オブジェクト | スコープ | 有効なバインド対象 | 主な管理用途 |
|---|---|---|---|
| `Role` | 単一 Namespace | 同じ Namespace 内の `RoleBinding` | 配信チームによる Pod、Deployment、ConfigMap の操作 |
| `ClusterRole` | クラスタ全体 | `RoleBinding` または `ClusterRoleBinding` | Node、PersistentVolume、CRD、または再利用可能なテンプレート |
| `RoleBinding` | 単一 Namespace | `Role` または `ClusterRole` を付与 | `view` のような `ClusterRole` を 1 つの Namespace に限定 |
| `ClusterRoleBinding` | クラスタ全体 | `ClusterRole` のみ付与 | クラスタ全体のコントローラーや緊急時管理 |

## Binding、Subject、および再利用テンプレート

Binding は 1 つの `roleRef` と 1 つ以上の `subjects` を結び付けます。`roleRef` は作成後に変更できません。Role 名や kind を間違えた場合は、パッチで書き換えるのではなく、Binding を削除して再作成します。Subject には `User`、`Group`、`ServiceAccount` を指定できます。Kubernetes は通常の人間用 User オブジェクトを etcd に保存せず、外部認証プロバイダー、クライアント証明書、トークンからリクエスト時にユーザー名とグループを取得します。

`ClusterRole` と `RoleBinding` の組み合わせは、複数チームが共用するクラスタの標準パターンです。たとえば 5 つのアプリチームに各自の Namespace の読み取り権限だけを与える場合、同じ Role を 5 つ複製するのではなく、組み込みの `view` ClusterRole を各 Namespace 内の `RoleBinding` でバインドします。これにより各チームは自分のリソースだけを参照でき、他 Namespace へのアクセスは拒否されます。

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: delivery-reader
  namespace: payments
rules:
  - apiGroups: [""]
    resources: ["pods", "pods/log", "services"]
    verbs: ["get", "list", "watch"]
  - apiGroups: ["apps"]
    resources: ["deployments", "replicasets"]
    verbs: ["get", "list", "watch"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: payments-ci-reader
  namespace: payments
subjects:
  - kind: ServiceAccount
    name: ci-deployer
    namespace: payments
roleRef:
  kind: Role
  name: delivery-reader
  apiGroup: rbac.authorization.k8s.io
```

`pods/log`、`pods/exec`、`deployments/scale` などのサブリソースは `resources` に明示的な記載が必要です。`pods` の `get` を許可してもコンテナログの取得は許可されません。上記のマニフェストでは `pods/log` を追加することで、`pods/exec` を許可せずに失敗したロールアウトのログ閲覧だけを CI ServiceAccount に認めています。

## ワークロード ID としての ServiceAccount

すべての Namespace には `default` ServiceAccount が作成されます。Pod マニフェストが `spec.serviceAccountName` を省略すると、`default` が割り当てられます。`default` に広い権限をバインドすると、トークンがマウントされた Namespace 内のすべてのコンテナがその API 権限を継承するため危険です。

本番ワークロードではアプリケーションやコントローラーごとに専用の ServiceAccount を作成し、必要な最小限の権限だけを付与します。Kubernetes API を呼び出さない Pod や ServiceAccount では、`automountServiceAccountToken: false` でトークンの自動マウントを無効化します。Binding で ServiceAccount を指定する際は、`name` と `namespace` の両方が作成したアカウントと一致する必要があります。`ci-system` Namespace の ServiceAccount を `payments` Namespace の `RoleBinding` にバインドすれば、中央ランナーを承認済み Namespace 内だけで動作させられます。

`kubectl auth can-i` で ServiceAccount の権限を確認するときは、完全な RBAC ID 形式 `system:serviceaccount:<namespace>:<name>` を指定します。プレフィックスを省略したり Namespace を誤記したりすると、別のユーザー ID が評価され誤った結果になります。

## 組み込み Role、集約、および最小権限監査

Kubernetes には `cluster-admin`、`admin`、`edit`、`view` といった組み込み ClusterRole があります。基準として便利ですが、割り当て前に実際の許可内容を確認してください。`view` は Secret や RoleBinding を意図的に除外していますが、構成や ConfigMap 内の情報は参照可能です。`admin` は Namespace 内で RoleBinding を作成できるため、自身の権限の範囲内で権限委譲が可能です。

集約型 ClusterRole(Aggregated ClusterRole)は、`aggregationRule.clusterRoleSelectors` を用いて複数の小さな ClusterRole からルールを自動統合します。組み込みの `admin`、`edit`、`view` はこの仕組みを使用しています。Operator が CustomResourceDefinition をインストールする際、`rbac.authorization.k8s.io/aggregate-to-view: "true"` ラベルを付けた ClusterRole を同梱すると、`view` を持つユーザーは新しいカスタムリソースの読み取り権限を自動的に得ます。監査時にはカスタムマニフェストだけでなく、集約後の `rules` を確認してください。

:::warning ワイルドカードの動詞とリソースを避ける
`verbs: ["*"]` や `resources: ["*"]` を含むルールは、クラスタアップグレードや新 CRD 導入後に追加されたリソースも含め、一致する API グループ内のすべての操作やオブジェクトへのアクセスを許可します。監査ではワイルドカードを含む Binding を一覧化し、保持する場合は業務上の理由を文書化してください。
:::

## kubectl auth can-i で実効権限を検証する

YAML を読むだけでは設定意図しか分かりません。`kubectl auth can-i` を実行すると、API サーバーの認可レイヤーに対して現時点で何が許可されているかを直接問い合わせられます。許可されるべき操作と拒否されるべき昇格操作の両方を検証してください。冒頭のインシデントでは、`ci-deployer` が `payments` で Pod 一覧と Deployment 参照を実行でき、Namespace 削除や Secret 読み取りが拒否されることを確認します。

```oca-lab
{
  "id": "cka-l-1-1-rbac-audit",
  "type": "terminal",
  "title": "payments Namespace の RBAC 権限を監査する",
  "prompt": "CI ServiceAccount の許可/拒否操作を検証し、payments Namespace の RoleBinding を一覧表示してください。",
  "trademark": "Browser simulation based on Kubernetes documentation. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with The Linux Foundation.",
  "promptText": "admin$",
  "hostTitle": "Kubernetes RBAC audit lab",
  "envBadge": "kubectl v1.37 simulation",
  "welcome": "共有アカウントから cluster-admin を削除した後のシミュレーション環境です。kubectl auth can-i を使って system:serviceaccount:payments:ci-deployer の実効権限を検証します。",
  "helpText": "このコンソールでサポートされている kubectl コマンドは Hint を参照してください。",
  "commands": {
    "kubectl auth can-i list pods -n payments --as=system:serviceaccount:payments:ci-deployer": "yes",
    "kubectl auth can-i get secrets -n payments --as=system:serviceaccount:payments:ci-deployer": "no",
    "kubectl auth can-i delete namespaces --as=system:serviceaccount:payments:ci-deployer": "no",
    "kubectl get rolebindings -n payments": "NAME                  ROLE                   AGE\npayments-ci-reader    Role/delivery-reader   14m"
  },
  "tasks": [
    {
      "id": "allow-pods",
      "prompt": "payments の ci-deployer が payments 内で pods を list できることを確認します。",
      "hint": "kubectl auth can-i list pods -n payments --as=system:serviceaccount:payments:ci-deployer",
      "accept": ["^kubectl auth can-i list pods -n payments --as=system:serviceaccount:payments:ci-deployer$"],
      "success": "許可されています。delivery-reader Role が payments 内の core pods に対する list を付与しています。"
    },
    {
      "id": "deny-secrets",
      "prompt": "payments の ci-deployer が payments 内で secrets を get できないことを確認します。",
      "hint": "kubectl auth can-i get secrets -n payments --as=system:serviceaccount:payments:ci-deployer",
      "accept": ["^kubectl auth can-i get secrets -n payments --as=system:serviceaccount:payments:ci-deployer$"],
      "success": "拒否されています。delivery-reader から secrets の読み取りは除外されています。"
    },
    {
      "id": "deny-ns-delete",
      "prompt": "ci-deployer がクラスタ全体で namespaces を delete できないことを確認します。",
      "hint": "kubectl auth can-i delete namespaces --as=system:serviceaccount:payments:ci-deployer",
      "accept": ["^kubectl auth can-i delete namespaces --as=system:serviceaccount:payments:ci-deployer$"],
      "success": "拒否されています。広範な ClusterRoleBinding の削除により Namespace 削除リスクが解消されました。"
    },
    {
      "id": "list-bindings",
      "prompt": "payments Namespace の RoleBinding を一覧表示してバインド済み Role を確認します。",
      "hint": "kubectl get rolebindings -n payments",
      "accept": ["^kubectl get rolebindings -n payments$"],
      "success": "確認完了です。payments-ci-reader が payments 内で Role/delivery-reader をバインドしています。"
    }
  ]
}
```

:::predict 開発者が `dev` Namespace で `pods` の `get` と `list` を許可する `Role` を作成し、`dev` の ServiceAccount `reporter` に `RoleBinding` でバインドしました。ところが `kubectl auth can-i get pods -n dev --as=reporter` は `no` を返します。なぜでしょうか。
`--as` フラグに ServiceAccount プレフィックスが抜けているためです。RBAC では `--as=reporter` ではなく `--as=system:serviceaccount:dev:reporter` を指定します。プレフィックスがない場合、API サーバーは該当 Binding を持たない人間ユーザー `reporter` を評価します。
:::

## 命令的コマンドによる迅速な作成とクリーンアップ

障害対応や試験時間中は、命令的コマンドを使うと `apiVersion` や `roleRef` のタイプミスなく RBAC マニフェストを作成できます。`resourceNames` や `pods/log` のようなサブリソースを追加する場合は、`--dry-run=client -o yaml` で出力した YAML を確認してください。

```bash
kubectl create serviceaccount ci-deployer -n payments
kubectl create role delivery-reader -n payments \
  --verb=get,list,watch \
  --resource=pods,pods/log,services,deployments.apps
kubectl create rolebinding payments-ci-reader -n payments \
  --role=delivery-reader \
  --serviceaccount=payments:ci-deployer
kubectl get clusterrolebindings -o wide
```

`--resource` の `deployments.apps` 表記は API グループを直接指定するため、誤ったグループが既定値になるのを防ぎます。Binding 変更後は `kubectl auth can-i --list -n payments --as=system:serviceaccount:payments:ci-deployer` を実行して有効な全ルールを確認し、削除した Binding 名とあわせて変更チケットへ記録してください。

:::exam-lens スコープ、API グループ、検証を正確に押さえる
試験課題では、ServiceAccount の作成、Role または ClusterRole の定義、Binding の作成、および権限確認がよく組み合わされます。Namespace スコープの Role か ClusterRole かを確認し、`pods/log` がサブリソースであることや `roleRef` が変更不可であることを覚えておき、必ず許可された操作と隣接する拒否操作の両方を `kubectl auth can-i` で検証してください。
:::
