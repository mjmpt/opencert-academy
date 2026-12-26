---
id: ckad-l-4.7
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-4.7
lang: ja
title: ワークロードのIDとしてのServiceAccount
summary: ワークロードのIDとしてのServiceAccount。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/service-accounts/
  title: Service Accounts (Kubernetes)
  checked: '2026-12-12'
  expect:
  - A service account is a type of non-human account
  - Each service account is bound to a Kubernetes namespace
- url: https://kubernetes.io/docs/tasks/configure-pod-container/configure-service-account/
  title: Configure Service Accounts for Pods (Kubernetes)
  checked: '2026-12-12'
  expect:
  - serviceAccountName
  - automountServiceAccountToken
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
定期レポートのジョブが必要とするのは、`reports` 名前空間で ConfigMap を読み取る権限だけです。専用 ServiceAccount で動く Pod が API から 403 を受け取りました。最小限の認可修正を提案し、ID と適用範囲を確認できる証拠を示してください。
:::

## ワークロードのIDとAPIアクセス

Kubernetes APIを呼び出すPodには、認証されたIDが必要です。ServiceAccountは、ワークロードのプロセスにそのIDを提供する、名前空間スコープのAPIオブジェクトです。ServiceAccount自体が、オブジェクトの一覧表示、読み取り、作成、変更の権限を与えるわけではありません。認可は別途決定され、通常はRole、ClusterRole、Bindingを使うRBACオーソライザーが処理します。この手順を分けて考えると、原因を特定しやすくなります。リクエストが失敗する原因は、使用可能な認証情報が提示されなかったことか、提示されたIDに対象リソースへの要求された動詞の権限がないことのいずれかです。

すべての名前空間には、`default`という名前のServiceAccountがあります。`spec.serviceAccountName`が指定されていないPodは、このアカウントを使用します。Kubernetesが自動的に用意するからといって、defaultアカウントを共有アプリケーションIDとして使うのは適切ではありません。APIアクセスが必要な場合、アクセス権を個別に確認する必要がある場合、またはPod仕様を明示したい場合は、ワークロード専用のアカウントを用意します。ServiceAccount名は名前空間内でのみ一意です。そのため、`tools`の`catalog-reader`と`staging`の同名アカウントは、別々のプリンシパルです。

Podのフィールドは`serviceAccountName`で、Pod specレベルにあります。コンテナレベルのフィールドではなく、名前空間を付けた値も指定できません。アカウントはPodと同じ名前空間に存在する必要があります。Deploymentでは、この選択をPodテンプレートに保存します。既存のDeploymentテンプレートを変更すると、Podが置き換えられます。実行中のPodでServiceAccountをその場で切り替えることはできません。特に、複数の名前空間に同名のアカウントがある場合は、コントローラーのテンプレートとロールアウト後の新しいPodを確認してください。

## 認証と認可は別の仕組み

トークンの自動マウントが有効な場合、Kubernetesは投影された認証情報をPodから利用できるようにします。最近のクラスターでは、永続的なトークンSecretではなく、短期間有効でローテーションされる投影トークンが一般的です。クライアントライブラリはマウントされた認証情報を使ってAPIサーバーに対する認証を行えます。トークンはServiceAccountを識別します。その後、RBACは認証済みユーザー名（通常は`system:serviceaccount:<namespace>:<name>`形式）を、該当するBindingと照合します。

アプリケーションがKubernetes APIの認証情報を必要としない場合は、Podに`automountServiceAccountToken: false`を設定します。この設定はServiceAccountにも指定できます。Podレベルの値は、そのPodに対して優先されます。自動マウントを無効にすると認証情報の露出を減らせますが、アカウントの権限が削除されたり、考えられるすべての認証情報の配布方法が禁止されたりするわけではありません。反対に、自動マウントを有効にしても認証情報が提供されるだけで、認可が付与されるわけではありません。RBACがリクエストを拒否すれば、アプリケーションは引き続き`Forbidden`を受け取ることがあります。

RBACルールはAPIグループ、リソース、動詞を照合します。たとえば、コアAPIグループのConfigMapを読み取るには、目的に応じて`get`、`list`、`watch`が必要です。名前を指定したオブジェクトの読み取りには、多くの場合`get`だけを使えます。Roleは名前空間スコープです。ある名前空間のRoleBindingは、その名前空間のRoleまたはClusterRoleを参照できますが、権限が付与されるのはBindingのある名前空間内だけです。ClusterRoleBindingは、参照先のClusterRoleの権限をクラスター全体に付与します。既存の広い権限を使う利便性ではなく、タスクの要件に基づいてスコープを選んでください。

## catalog workerに最小権限を付与する

`catalog`名前空間のworkerが、`index-settings`という名前の設定オブジェクトを1つ読み取るケースを考えます。このworkerは、すべてのConfigMapを検索したり、Secretを調べたり、リソースを書き込んだりする必要はありません。次のオブジェクトは、この名前空間のConfigMapに対する`get`だけを許可します。ワークロードは専用のIDを参照します。プロセスがAPIを呼び出すため、トークンのマウントも明示しています。

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: catalog-reader
  namespace: catalog
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: read-index-settings
  namespace: catalog
rules:
- apiGroups: [""]
  resources: ["configmaps"]
  resourceNames: ["index-settings"]
  verbs: ["get"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: catalog-reader-settings
  namespace: catalog
subjects:
- kind: ServiceAccount
  name: catalog-reader
  namespace: catalog
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: read-index-settings
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: catalog-worker
  namespace: catalog
spec:
  replicas: 1
  selector:
    matchLabels:
      app: catalog-worker
  template:
    metadata:
      labels:
        app: catalog-worker
    spec:
      serviceAccountName: catalog-reader
      automountServiceAccountToken: true
      containers:
      - name: worker
        image: registry.example.invalid/catalog-worker:v1
```

この例のイメージホスト名は例示用です。デプロイ前に、組織で実際に使用するイメージ参照に置き換える必要があります。`resourceNames`は`get`で許可するオブジェクト名を絞り込みます。同じ方法で単一オブジェクトを指定しない`list`や`watch`には、一般に適していません。workerが後からすべてのConfigMapを監視する必要が生じた場合、それは別の権限要求です。ルールを慎重に更新し、より広い検索が必要な理由を記録してください。

## YAMLだけでなく認可の一連の流れを確認する

実際の名前空間とコントローラーから確認を始めます。`kubectl get deployment catalog-worker -n catalog -o yaml`で、意図したPodテンプレートを確認できます。`kubectl get serviceaccount catalog-reader -n catalog`で、プリンシパルが存在することを確認します。RoleBindingとその`roleRef`を調べてください。正しく記述されたRoleも、Bindingがなければ誰にもアクセスを許可しません。同様に、別のServiceAccount名や名前空間を指定したBindingでは、ワークロードのIDを認可できません。

正確なサブジェクトとアクションを指定して認可を確認します。たとえば、`kubectl auth can-i get configmap/index-settings -n catalog --as=system:serviceaccount:catalog:catalog-reader`は、その名前のオブジェクトを確認します。同じIDで別のConfigMapやSecretを読み取れるかどうかも確認してください。このルールでは拒否されるはずです。偽装クエリを実行するテストアカウント自体に、そのServiceAccountを偽装する権限が必要です。偽装チェックの失敗は、workerのRBAC設定に誤りがある証拠にはなりません。

Deploymentを変更したら、ロールアウトを待って新しく作成されたPodを調べます。`spec.serviceAccountName`、名前空間、トークンの投影動作を確認してください。アプリケーションが認証エラーを報告した場合は、認証情報がマウントされているか、クライアントがクラスター内用の設定を使っているかを確認します。認可拒否を報告した場合は、サブジェクト、動詞、APIグループ、リソース、名前空間、Bindingを調べます。イベントとアプリケーションログを使えば、これらのケースを区別できます。`kubectl apply`が成功を報告しても、オブジェクトが受け付けられたことを示すだけで、プロセスからのAPI呼び出しが成功したことは確認できません。

## IDとスコープの選択肢を比較する

| 仕組み | 結果として得られるスコープ | 適切な用途 |
|---|---|---|
| `default` ServiceAccount | 指定のないPodで共有される、1つの名前空間内のID | 個別のID要件がないシンプルなワークロード |
| 専用のServiceAccount | 名前空間内の、名前が付いた1つのワークロードプリンシパル | 監査証跡の分離、または個別に権限を管理する場合 |
| RoleへのRoleBinding | Bindingのある名前空間におけるRoleの権限 | 1つの名前空間内の名前空間スコープのリソースへのアクセス |
| ClusterRoleへのRoleBinding | Bindingのある名前空間に限定されたClusterRoleのルール | クラスター全体へのアクセスを付与せずにルールセットを再利用する場合 |
| ClusterRoleBinding | クラスター全体のスコープにおけるClusterRoleの権限 | 文書化された機能に広いスコープが必要なコントローラー |
| トークンの自動マウントを無効化 | 自動投影されるAPI認証情報なし | Kubernetes APIでの認証を必要としないアプリケーション |

:::warning よくある落とし穴
- **ServiceAccountを権限付与と混同する。** 呼び出し元を識別するのがServiceAccountで、RBACの認可はBindingが与えます。
- **PodのIDではなく、人間のオペレーターをBindingに指定する。** サブジェクトには、ワークロードと同じ名前空間のServiceAccountを指定する必要があります。
- **1つの名前空間だけでよいのにClusterRoleBindingを使う。** RoleBindingでClusterRoleをBindingすれば、名前空間スコープを保てます。
- **1回の`get`が失敗したために`list`を追加する。** 動詞を広げる前に、実際のAPIリクエストとオブジェクト名を確認してください。
- **プログラムがAPIを呼び出すのにトークン投影を無効化する。** 自動マウントを無効にする前に、アプリケーションがその認証情報を必要としなくなったことを確認してください。
- **IDを変更した後、Deploymentだけを調べる。** 既存のPodは元の仕様を保持するため、置き換えられたPodを確認してください。
:::

:::exam-lens 試験でのポイント
- Pod仕様内の`serviceAccountName`を見つけ、名前空間を確認する。
- トークンベースの認証とRBAC認可を区別する。
- 必要なスコープに応じてRoleBindingまたはClusterRoleBindingを選ぶ。
- ルールのAPIグループ、リソース、動詞、任意のリソース名を合わせて確認する。
- ServiceAccountのサブジェクトを指定した`kubectl auth can-i`で、特定の操作をテストする。
:::

## まとめ

- ServiceAccountは、ワークロードに名前空間スコープのIDを提供します。
- RBACルールとBindingが、認証されたIDに許可される操作を決定します。
- Podレベルのトークン自動マウント設定は、認証情報の自動投影を制御します。
- RoleBindingを使うと、ClusterRoleの権限を1つの名前空間内に付与できます。
- ワークロードのテンプレート、Bindingのサブジェクト、正確な認可リクエストを確認します。

:::predict report-export PodがKubernetes APIからHTTP 403を受け取ります。Pod仕様には`report-reader`が指定され、`reports`名前空間にRoleBindingがあります。誤ったIDと不完全な権限ルールを区別する証拠は何ですか？

稼働中Podの名前空間とServiceAccountを確認し、RoleBindingのサブジェクトとRoleルールを調べます。`system:serviceaccount:reports:report-reader`として、正確なリクエストを`kubectl auth can-i`でテストします。IDが一致して拒否される場合は、ルールのリソース、APIグループ、動詞、または名前空間スコープを確認します。
:::
