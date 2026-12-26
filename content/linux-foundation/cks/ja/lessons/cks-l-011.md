---
id: cks-l-011
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-2.1
lang: ja
title: チームの実際の業務に合わせてRBACロールを設計する
summary: サポートチームの読み取り専用業務を限定的なKubernetesルールに置き換え、そのルールで許可される操作を検証します。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/reference/access-authn-authz/rbac/
  title: Namespace-scoped roles
  checked: '2026-12-13'
  expect:
  - A Role always sets permissions within a particular namespace
- url: https://kubernetes.io/docs/concepts/security/rbac-good-practices/
  title: RBAC least privilege
  checked: '2026-12-13'
  expect:
  - Least privilege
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
ある地域病院では、患者ポータルと内部レポートシステムに別々のNamespaceを使用しています。サービスデスクは、インシデント発生時にPodの状態を確認し、直近のログを読む必要がありますが、スタッフはワークロードを変更したり、Secretの値を調べたりしてはなりません。アクセスレビューで、トラブルシューティングを支援するために、クラスター全体の管理者グループが追加されていたことが分かりました。プラットフォームチームは、この広範な権限付与をチケットのワークフローに合った権限に置き換える必要があります。
:::

## 知っておくべきこと

### 認可はリクエストを評価する

Kubernetesの認証によってIDが確立されます。次に認可によって、そのIDがAPIリソースに対する要求された操作を実行できるかどうかが判断されます。RBACは認可モードの1つです。ルールはAPIグループ、リソース、動詞を組み合わせます。動詞は要求された操作を表し、`get`、`list`、`watch`、`create`、`update`、`patch`、`delete`などがあります。リソース名によってアクセスをさらに制限できます。Podを読み取れるユーザーが、別のルールで許可されない限り、Deploymentを編集できるようになるわけではありません。

レビューでは、リソースと動詞の違いが重要です。`get`は名前を指定したオブジェクトを読み取り、`list`はコレクションを取得し、`watch`は時間の経過に伴う変更を受け取ります。継続的に更新するコンソールでは、`list`に加えて`watch`が必要な場合があります。サービスデスクが名前を指定したPodを取得するコマンドを1つだけ使うなら、必要なのは`get`だけかもしれません。権限を追加する前に、実際のクライアントの動作を確認してください。`*`のような広範な動詞を使うと、後から追加されたAPIがロールのレビューなしに利用可能になります。

### ロールは権限を定義し、バインディングは権限を割り当てる

`Role`は1つのNamespace内の権限を定義します。`ClusterRole`はクラスター全体で使用できる権限、またはNamespaceにバインドできる権限を定義します。`RoleBinding`は1つのNamespace内でRoleまたはClusterRoleの権限を付与します。`ClusterRoleBinding`はクラスター全体でClusterRoleの権限を付与します。バインディングでは、ユーザー、グループ、またはServiceAccountをSubjectとして指定できます。この分離により、管理者は再利用可能な権限セットを定義し、それとは別に適切なIDへ関連付けられます。

バインディングもロールと同じように慎重に扱ってください。ClusterRoleBindingを通じて割り当てられた限定的なRoleでも、クラスター内のすべてのNamespaceにある名前空間スコープのリソースへアクセスできる場合があります。同様に、`portal`Namespace内のRoleBindingは、同じClusterRoleを参照していても、`reports`でのアクセスを許可しません。再利用してもスコープが全体になるわけではありません。権限が適用される範囲は、バインディングの種類とNamespaceによって決まります。

### 限定的なルールで意図しないアクセスを減らす

最小権限は、別のチームからコピーした標準ロールではなく、必要な作業から始めます。ワークフローで必要なオブジェクトと操作を列挙します。サービスデスクにはPod、Podのログ、Eventへの読み取りアクセスが必要な場合があります。一方、Deployment、Secret、RoleBindingへの書き込みアクセスは通常必要ありません。`pods/log`の読み取りはPodオブジェクトの読み取りとは別のサブリソース権限です。ログが業務に含まれる場合は、明示的に追加してください。

業務上必要でない限り、Secretへのアクセスを許可しないでください。Secretの読み取り権限があれば、ユーザーがワークロードを変更できなくても認証情報が漏れる可能性があります。SubjectにRoleBinding、Role、ClusterRoleBindingの作成や変更を許可する権限も避けてください。これらの操作によってアクセス範囲が拡大する可能性があります。APIグループ、リソース、動詞のワイルドカードも特に慎重に確認してください。ロールを最初に作成した時点では考慮されていなかったリソースタイプに対する権限を付与する可能性があります。

## 実際の動作

プラットフォームチームは再利用可能な読み取り専用ClusterRoleを作成し、ヘルプデスクが業務を行う各Namespaceに個別にバインドします。このロールにはSecretとすべての書き込み動詞を含めません。以下の例では、Pod、Podのログ、Eventの読み取りを許可します。チームはまず、本番環境以外のNamespaceでこれをテストします。

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: service-desk-observer
rules:
- apiGroups: [""]
  resources: ["pods", "pods/log", "events"]
  verbs: ["get", "list", "watch"]
```

以下のバインディングは、その権限セットを`portal`に限定します。所有者が必要性を確認した後、2つ目のRoleBindingで同じClusterRoleを`reports`内に使用できます。

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: service-desk-observer
  namespace: portal
subjects:
- kind: Group
  name: service-desk
  apiGroup: rbac.authorization.k8s.io
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: service-desk-observer
```

適用する前にマニフェストを確認し、グループ名がIDプロバイダーのKubernetesグループクレームと一致することを確かめます。レビュー済みの変更プロセスを通じて適用します。次に、代表的なグループIDになりすまして認可チェックを行います。`kubectl auth can-i`は特定の認可に関する質問に答えるものであり、必要なすべてのコマンドが機能することや、IDプロバイダーが想定どおりのグループを出力することを証明するものではありません。

```sh
kubectl apply --dry-run=server -f service-desk-rbac.yaml
kubectl auth can-i list pods -n portal --as-group=service-desk
kubectl auth can-i get pods/log -n portal --as-group=service-desk
kubectl auth can-i get secrets -n portal --as-group=service-desk
kubectl auth can-i list pods -n reports --as-group=service-desk
```

最初の2つのチェックは「はい」、最後の2つは別のバインディングでアクセスが許可されていない限り「いいえ」が期待される結果です。想定どおりの拒否は有益な証拠です。`kubectl auth can-i`でSecretへのアクセスが許可されていると報告された場合、レビュー対象のマニフェストだけでなく、そのIDに適用されるすべてのバインディングを調べてください。実効的な認可は、複数の権限付与の合算で決まることがあります。

### RBACの構成要素を比較する

| オブジェクト | 権限のスコープ | 典型的な用途 |
|---|---|---|
| Role | 1つのNamespace | Namespace固有の権限 |
| ClusterRole | クラスターリソース、または再利用可能な権限定義 | Node、非リソースURL、または再利用する名前空間スコープのルール |
| RoleBinding | 1つのNamespace | そのNamespace内でRoleまたはClusterRoleを割り当てる |
| ClusterRoleBinding | クラスター全体 | クラスター全体に適用されるアクセス権を割り当てる |

チームは変更チケットに、業務上の所有者、グループの情報源、必要な動詞、Namespaceを記録します。定期レビューでは、定義とバインディングの両方を確認します。あるバインディングからSubjectを削除しても、別のバインディングが同じ操作を許可していれば、権限が残ることがあります。同様に、ロールを編集すると、それを参照するすべてのバインディングに影響する可能性があります。そのため、再利用可能なClusterRoleを変更する前に、利用箇所を把握する必要があります。

:::warning よくある落とし穴
- **読み取り専用のサポート業務に`edit`を使用する。** サポートコマンドに必要なリソースと動詞だけを定義します。
- **利便性のためにSecretに対する`get`を許可する。** Secretの値は機密情報です。一般的な診断用ロールには含めないでください。
- **RoleBindingとClusterRoleBindingを混同する。** バインディングの種類とNamespaceを確認し、実際のアクセス範囲を特定します。
- **`list`が`get`と同等だと思い込む。** APIは動詞を個別に評価します。コレクション操作と名前を指定したオブジェクト操作をそれぞれ検証します。
- **将来のメンテナンスを避けるためにワイルドカードを使う。** リソースと動詞を明示的に列挙し、ニーズの変化に応じて変更をレビューします。
- **Roleだけをレビューする。** 権限は複数の許可を通じて積み重なるため、すべてのバインディングとIDのグループを確認します。
:::

:::exam-lens 試験のポイント
- 認証と認可を区別し、RBACの役割を特定する。
- リソースのスコープと再利用の必要性に応じてRoleまたはClusterRoleを選択する。
- 指定された作業に合わせてAPIグループ、リソース、サブリソース、動詞を選ぶ。
- 権限付与の範囲を限定するバインディングの種類とNamespaceを選択する。
- 認可チェックで許可される操作と拒否される操作を検証する。
:::

:::predict portal Namespaceで、サポートグループはPodの一覧表示と`pods/log`の読み取りができますが、Podコレクションを継続的に監視するダッシュボードを開けません。ダッシュボードは`list`の後に`watch`を要求します。証拠に合う限定的な変更は何ですか？
ダッシュボードのIDを確認したうえで、NamespaceスコープのPodルールに`watch`を追加し、`list`、`watch`、ログの読み取り、およびDeployment更新の拒否を再テストします。`edit`やワイルドカードは付与しません。不足している動詞が失敗の原因であり、広いロールでは無関係な書き込み権限まで加わります。
:::

## まとめ

- RBACルールは、APIグループとリソースに対して許可する動詞を表す。
- ロールは権限を定義し、バインディングはその権限をSubjectに割り当てる。
- ClusterRoleを参照していても、RoleBindingによる権限付与はそのNamespace内に限定される。
- `pods/log`へのアクセスとSecretデータへのアクセスは、それぞれ明示的に検討する。
- 複数のバインディングが組み合わさることがあるため、クラスター全体の実効権限をレビューする。
- 認可チェックは、必要なアクセスと意図した拒否の両方を検証するのに役立つ。
