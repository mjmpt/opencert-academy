---
id: cks-l-016
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-2.3
lang: ja
title: API権限を制限し、アクセス境界を検証する
summary: 範囲を絞ったRBACバインディングを適用し、クラスタ権限を広げずにAPIアクセスを検証します。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/reference/access-authn-authz/rbac/
  title: RoleBinding scope
  checked: '2026-12-13'
  expect:
  - A RoleBinding grants permissions within a specific namespace
- url: https://kubernetes.io/docs/reference/access-authn-authz/authorization/
  title: Authorization
  checked: '2026-12-13'
  expect:
  - access is denied by default
  - kubectl provides the auth can-i subcommand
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
ある物流会社は、本番、ステージング、オブザーバビリティの各Namespaceを分離しています。サポートエンジニアは、ロールアウト中にステージングのPodを調査する必要がありますが、Secretの読み取り、Deploymentの変更、他チームのNamespaceの調査はできないようにする必要があります。現在のバインディングは広範なクラスタロールを付与しており、監査で見直しが指摘されました。プラットフォーム管理者はアクセス範囲を狭め、その境界を示す必要があります。
:::

## 知っておくべきこと

### Kubernetesの認可ではリクエスト全体が評価される

APIリクエストには、呼び出し元のアイデンティティ、動詞、リソースまたは非リソースのエンドポイントが含まれます。また、多くの場合、Namespaceとオブジェクト名も含まれます。設定された認可機構は、これらの属性をポリシーと照合して評価します。設定済みの認可機構がリクエスト全体を許可しない場合、Kubernetesの認可はデフォルトで拒否します。認可では通常、オブジェクト内の任意のフィールドは調査しません。特定のオブジェクトの内容に基づくポリシー判断は、アドミッションコントローラーが処理します。

RBACは、多くのクラスタで使われている標準的なポリシーモデルです。Roleには、1つのNamespace内で適用されるルールを定義します。ClusterRoleには、クラスタスコープのリソースに対する権限や、再利用可能なリソース権限を定義できます。RoleBindingは、参照先のロールの権限を1つのNamespace内で付与します。同じNamespace内のRoleまたはClusterRoleを参照できますが、NamespaceスコープのRoleBindingによる権限付与は、そのRoleBinding自身のNamespace内に限定されます。ClusterRoleBindingは、参照先のClusterRoleの権限をクラスタ全体に付与します。バインディングのスコープは、ロール名と同じくらい重要です。

ルールでは、APIグループ、リソース、動詞を指定します。コアAPIグループは空文字列で表されます。たとえばPodはコアグループを使用し、Deploymentは`apps`グループを使用します。`get`、`list`、`watch`などの動詞は、`create`、`update`、`patch`、`delete`とは別のものです。読み取り専用のトラブルシューティングロールには、組み込みロールが便利だからという理由で書き込み動詞を含めてはいけません。ワイルドカードを使うと、後から新しいリソースやアクションまで意図せず含まれる可能性があるため、明示的なルールのほうが監査しやすくなります。

### Namespaceのスコープとリソース名を注意深く確認する

RoleBindingを使って、ClusterRoleをNamespaceにバインドできます。これは、共通のルールセットを再利用しながら、適用範囲を限定する方法です。クラスタスコープのリソースがNamespaceスコープになるわけではありません。たとえばNodeの読み取りには、クラスタスコープの認可が必要です。一方、1つのNamespace内でPodを確認する必要がある開発者に、ロール定義がClusterRoleだからという理由でClusterRoleBindingを付与してはいけません。

`resourceNames`を使うと、特定の権限を名前付きオブジェクトに制限できますが、制約があります。認可時点ではオブジェクト名がまだ分からない場合があるため、トップレベルの作成リクエストをオブジェクト名で制限することはできません。名前で制限したlistまたはwatchリクエストには、一致する`metadata.name`フィールドセレクターが必要です。`resourceNames`を追加すれば、すべての動詞が安全かつ有効になると考えてはいけません。クライアントが実際に送るリクエストの形式をテストしてください。

ServiceAccountは、ワークロードやコントローラーのアイデンティティです。人間のユーザーのロールと、ワークロードのServiceAccountは個別に確認してください。default ServiceAccountにアクセスをバインドすると、Namespace内の多数のPodに影響が広がる可能性があります。ワークロードにAPIアクセスが必要な場合は、専用のServiceAccountと範囲を絞ったバインディングを使い、意図したワークロードだけがそれを使用していることを確認してください。

### 想定するアイデンティティで認可を検証する

`kubectl auth can-i`は、指定した操作が許可されるかどうかを認可レイヤーに問い合わせます。対象を絞った確認に便利ですが、呼び出し元がエンドポイントに到達できること、認証に成功すること、アドミッションを通過すること、またはオブジェクトの内容がポリシーに違反する操作を完了できることを証明するものではありません。実際のクライアントと同じコンテキストおよび認証情報を使ってください。インパーソネーション用フラグを使うと、管理者が特定のアイデンティティを偽装してテストできます。ただし、その管理者に偽装権限がある場合に限られ、外部アイデンティティプロバイダーの動作をすべて再現するものではありません。

RBACには、権限昇格を防ぐためのガードレールもあります。Roleの作成や強力なClusterRoleのバインドには制約があり、呼び出し元は委譲する権限をすでに持っているか、明示的な`escalate`または`bind`の権限を持っている必要があります。こうした保護により、オブジェクトの編集権限を持つユーザーが、より広いアクセス権を自分に付与することを防ぎます。ただし、レビューの代わりにはなりません。権限のある管理者が過剰な権限付与を意図的に作成することは可能であり、広範な組み込みロールを多くの対象にバインドすることには、依然としてリスクがあります。

## 実際の動作

サポートチームが必要としているのは、`staging`内のPodとDeploymentに対する読み取りアクセスであり、書き込み動詞やSecretへのアクセスは不要です。必要な読み取り権限だけを含む再利用可能なClusterRoleを定義し、対象Namespace内でバインドします。

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: staging-rollout-reader
rules:
- apiGroups: [""]
  resources: ["pods"]
  verbs: ["get", "list", "watch"]
- apiGroups: ["apps"]
  resources: ["deployments"]
  verbs: ["get", "list", "watch"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: support-staging-reader
  namespace: staging
subjects:
- kind: User
  name: support-engineer@example.invalid
  apiGroup: rbac.authorization.k8s.io
roleRef:
  kind: ClusterRole
  name: staging-rollout-reader
  apiGroup: rbac.authorization.k8s.io
```

この例のアイデンティティ文字列は説明用です。実際のクラスタでは、設定済みの認証機構が出力するユーザー名またはグループを使用してください。管理対象のアイデンティティプロバイダーが安定したグループを提供する場合は、グループバインディングを使うとオンボーディングを簡略化できます。ただし、そのグループのメンバーシップはKubernetesの外部で検証し、管理する必要があります。ClusterRoleは再利用可能で、RoleBindingによってこの権限付与は`staging`内に限定されます。別のNamespaceでも必要な場合は、2つ目のバインディングが必要になり、スコープが明確になります。

適用前に、提案されたマニフェストを確認してください。APIグループ、リソース名、動詞を確認します。ワイルドカードが含まれていないこと、およびサブジェクトが認証されたアイデンティティと一致することを確認します。バインディングが想定したNamespace内のRoleBindingであり、ClusterRoleBindingではないことを確認してください。承認された変更手順で適用した後、許可されるケースと拒否されるケースを確認します。

```sh
kubectl auth can-i list pods -n staging --as=support-engineer@example.invalid
kubectl auth can-i get deployments.apps -n staging --as=support-engineer@example.invalid
kubectl auth can-i delete pods -n staging --as=support-engineer@example.invalid
kubectl auth can-i get secrets -n staging --as=support-engineer@example.invalid
kubectl auth can-i list pods -n production --as=support-engineer@example.invalid
```

想定されるポリシー設計では、最初の2つの確認は許可され、後の確認は拒否されます。インパーソネーションには、操作者自身の認可が必要であり、APIの認可レイヤーにユーザー名について問い合わせるための手段にすぎません。可能であれば、エンジニア本人の実際のセッションでもテストしてください。外部認証によってアイデンティティやグループのマッピングが異なる場合があるためです。コマンドが拒否された場合は、スコープを変更する前に、リソース名、APIグループ、Namespace、動詞、バインディングのサブジェクトを確認してください。

| 仕組み | 権限付与のスコープ | 主な用途 | レビュー時のリスク |
|---|---|---|---|
| RoleとRoleBinding | 1つのNamespace | チーム固有のワークロード権限 | RoleBindingのNamespaceを見落とす可能性がある |
| ClusterRoleとRoleBinding | Namespaceスコープのリソースに対する1つのNamespace | 共通の範囲を絞ったルールセットの再利用 | ClusterRoleという名前からクラスタ全体への権限付与と誤解される可能性がある |
| ClusterRoleとClusterRoleBinding | クラスタ全体 | クラスタスコープのリソース、または意図的な全体アクセス | Namespaceをまたいで広範な影響が及ぶ |
| `kubectl auth can-i` | 問い合わせた1つの認可アクション | 許可ケースと拒否ケースの検証 | 認証やアドミッションはテストしない |

変更記録には、依頼された作業、ロールルール、バインディングのスコープ、アイデンティティの情報源、許可ケースと拒否ケースの確認結果を残してください。サポート担当のローテーションが終了したら、アクセスを見直してください。必要な作業が変わった場合は、理由を記録したうえで、正確に必要な動詞とリソースだけを追加してください。これにより、将来の運用担当者が確認できる説明を残しつつ、権限の境界を狭く保てます。

:::warning よくある落とし穴
- **習慣でClusterRoleをClusterRoleBindingにバインドする。** Namespace内のアクセス要件には、NamespaceスコープのRoleBindingを使用します。
- **ClusterRoleは常にクラスタ全体へのアクセスを付与すると考える。** バインディングの種類とNamespaceを確認してください。RoleBindingを使えば、1つのNamespaceに範囲を限定できます。
- **利便性のためにリソースや動詞にワイルドカードを使う。** 必要なAPIグループ、リソース、アクションを列挙し、後からAPIが追加されてもアクセス範囲が予期せず広がらないようにします。
- **一般的なサポートロールにSecretの読み取りを追加する。** 機密性の高いアクセスは分離し、作業と承認の両方で必要な場合に限って付与します。
- **`can-i`をエンドツーエンドテストとして扱う。** リクエストに対する認可を確認するものです。認証の成功、ネットワーク到達性、アドミッションを証明するものではありません。
- **フィールドセレクターなしで名前によるlistの制限を試みる。** クライアントが実際に送信するリクエストをテストし、必要な場合は一致するセレクターを含めます。
:::

:::exam-lens 試験のポイント
- リソースのスコープと権限付与のスコープに基づいて、Role、ClusterRole、RoleBinding、ClusterRoleBindingを選ぶ。
- 表示名だけに頼らず、APIグループ、リソース、動詞でルールを読み取る。
- 最小権限を適用し、通常のワークロードやユーザーにはワイルドカードルールを使わない。
- 想定するアイデンティティで、必要なアクセスと重要な拒否対象の操作の両方を検証する。
- `resourceNames`と認可のみの確認の限界を理解する。
:::

:::predict NamespaceスコープのワークロードはデフォルトServiceAccountを使用しています。そのRoleBindingはConfigMapの読み取りを許可していますが、チームによると必要なのは1つのPodだけです。修正の判断に使うべき証拠は何ですか？
利用するPodとそのNamespaceを特定し、専用ServiceAccountを作成または選択して、必要な読み取りルールだけをバインドし、そのワークロードを更新します。対象Podでは成功し、デフォルトIDを使う別のPodでは拒否されることを確認します。共有のデフォルトアカウントにより、既存の許可をより広く利用できます。
:::

## まとめ

- 認可の判断は、アイデンティティ、要求された操作、対象に基づく。
- RoleBindingは、ClusterRoleを参照する場合でも、権限付与をそのNamespace内に限定する。
- ClusterRoleBindingは、クラスタ全体に権限を付与する。
- APIグループ、リソース、動詞を明示すると、意図をレビューしやすくなる。
- `kubectl auth can-i`で確認できるのは認可に関する問いであり、リクエスト処理パイプライン全体ではない。
- 許可ケースと拒否ケースを検証し、アクセス変更とともに証拠を保存する。
