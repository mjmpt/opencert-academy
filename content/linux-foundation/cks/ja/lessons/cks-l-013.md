---
id: cks-l-013
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-2.2
lang: ja
title: 不要なデフォルトIDの継承によるワークロードへの影響を止める
summary: NamespaceのデフォルトIDを監査し、Kubernetes APIを呼び出さないPodにAPI認証情報が渡されないようにします。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/configure-pod-container/configure-service-account/
  title: ServiceAccount credential mounting
  checked: '2026-12-13'
  expect:
  - automatically mounted service account credentials
- url: https://kubernetes.io/docs/concepts/security/service-accounts/
  title: Service Accounts (Kubernetes)
  checked: '2026-12-13'
  expect:
  - default API discovery permissions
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
医療分析チームは、`reports` Namespace内の複数のバッチPodがKubernetes APIを一度も呼び出さないにもかかわらず、それぞれがServiceAccountトークンを受け取っていることに気付きました。このNamespaceには、API経由でConfigMapを読み取るワークロードも含まれています。セキュリティ責任者はプラットフォームチームに、正当なクライアントを動作させたまま不要な認証情報を削除するよう依頼します。
:::

## 知っておくべきこと

### 要求しなくてもIDは割り当てられる

Kubernetesは各Namespaceに`default`という名前のServiceAccountを作成します。Pod仕様で`serviceAccountName`が省略されている場合、コントロールプレーンはそのNamespaceの`default` IDを割り当てます。これは互換性を保つための便利な動作ですが、すべてのアプリケーションに認証情報が必要という意味ではありません。アカウント名はAPIサーバーに対するPodの識別に使われます。認可は別の問題であり、設定された認可システムによって決まります。一般的にはRBACが使われます。

RBACが有効な場合、デフォルトのServiceAccountにはKubernetesのデフォルトAPI探索権限が付与されます。これらの権限はAPI探索を支援するものであり、アプリケーションデータへの広範な読み取りアクセスを許可するものではありません。それでもクラスタ管理者は、IDに権限がない、あるいは名前から安全な権限セットだと判断せず、バインディングを確認する必要があります。同じNamespace内のRoleBindingやClusterRoleBindingによって、デフォルトIDに追加のアクセス権を付与できます。これらのバインディングは、そのIDを継承するすべてのPodに影響することがあります。

ServiceAccountトークンはベアラー認証情報です。マウントされたトークンを読み取れるプロセスは、そのIDとしてAPIサーバーに提示できます。プロセスにAPI関連のタスクがない場合、トークンは回避可能な認証情報の経路を生みます。攻撃者がそのコンテナ内でコードを実行できると、攻撃者はそのIDが持つAPI権限を利用しようとする可能性があります。トークンの提供を制限すると露出を減らせます。一方、RBACは提供された認証情報で可能な操作を制限します。これらの制御はリスクの異なる側面に対処します。

### APIアクセスが不要な場合は自動マウントを無効にする

`automountServiceAccountToken`フィールドはServiceAccountまたは個々のPodに設定できます。これを`false`に設定すると、API認証情報の自動マウントをオプトアウトします。PodとServiceAccountの両方で値が指定されている場合は、Podのフィールドが優先されます。この優先順位はインシデント対応時に重要です。アカウントレベルの値がfalseでも、Podが明示的にオプトインできます。そのため、ServiceAccountオブジェクトだけでなく、レンダリング後のPodテンプレートを確認してください。

ワークロードがKubernetes APIアクセスを必要としないNamespaceでは、そのNamespaceのデフォルトServiceAccountでトークンの自動マウントを無効にすると、有用なベースラインを設定できます。これはNamespace全体に適用されるアドミッションポリシーではありません。Podは別のServiceAccountを選択でき、個々のPod仕様でアカウントの自動マウント設定を上書きできます。アドミッション制御やポリシーエンジンでより広範なルールを適用できますが、その動作はクラスタ構成に依存し、マニフェストレベルのこの制御の範囲外です。

ワークロードがAPIを必要とする場合は、専用のIDを使い、必要な権限だけを付与します。トークンエラーを解決するために、デフォルトアカウントへ広範なロールをバインドしないでください。IDにはアプリケーションや機能に基づく名前を付け、Namespaceをまたぐアクセスが正当化されない限り、ワークロードのNamespace内にとどめ、必要な最小限の動詞とリソースをバインドします。意図しない権限付与がないか、RoleBindingとClusterRoleBindingの両方を確認してください。

### 制御方法を比較する

| 制御 | 変更内容 | 適切な用途 | 行わないこと |
|---|---|---|---|
| Podレベルの`automountServiceAccountToken: false` | そのPodへのトークンの自動マウントを停止する | 単一のワークロードにAPIクライアントがない場合 | 明示的なボリュームやその他の認証情報は防止しない |
| ServiceAccountレベルのautomount false | そのIDを使うPodのデフォルトを設定する | 専用IDに認証情報を自動的に付与すべきでない場合 | Podレベルの値が優先されることがある |
| RBAC RoleまたはClusterRoleのバインディング | IDに対するAPI操作を認可する | ワークロードに定義済みのAPIタスクがある場合 | トークンの提供は防止しない |
| アドミッションポリシー | 要件に準拠しないPodを拒否または変更できる | クラスタ全体で一貫した適用が必要な場合 | 別途設定とテストが必要 |

## 実際の動作

プラットフォームエンジニアはまず、対象Namespace内のServiceAccount、Pod、バインディングを調査します。`kubectl auth can-i`は、特定のIDと動詞によるリソースへのアクセスを確認します。これは有効な認可の検証に使い、トークンがマウントされているかどうかの推測には使いません。認証情報が提供されているかどうかは、Pod仕様と実行中のボリュームマウントで確認します。

```sh
kubectl get serviceaccounts -n reports
kubectl get pods -n reports -o custom-columns=NAME:.metadata.name,SA:.spec.serviceAccountName,AUTOMOUNT:.spec.automountServiceAccountToken
kubectl get rolebindings,clusterrolebindings -A
kubectl auth can-i get configmaps --as=system:serviceaccount:reports:report-reader -n reports
```

チームは、使用されていないデフォルトアカウントをオプトアウトに設定します。次に、APIを読み取るワーカーに別のアカウントを割り当てます。この例で示すのはIDの割り当てとトークンの動作だけです。ワーカーに必要なAPI権限を付与するには、RoleとRoleBindingも必要です。

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: default
  namespace: reports
automountServiceAccountToken: false
---
apiVersion: v1
kind: ServiceAccount
metadata:
  name: report-reader
  namespace: reports
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: archive-exporter
  namespace: reports
spec:
  replicas: 2
  selector:
    matchLabels:
      app: archive-exporter
  template:
    metadata:
      labels:
        app: archive-exporter
    spec:
      serviceAccountName: default
      automountServiceAccountToken: false
      containers:
      - name: exporter
        image: registry.example.invalid/reports/exporter:v2
```

上記のイメージ名は説明用であり、取得できません。本番環境では、チームが承認済みの不変なイメージ参照を使用します。APIを読み取るDeploymentでは代わりに`serviceAccountName: report-reader`を設定します。そのPodまたはアカウントで自動マウントが許可されている場合に限り、トークンを受け取ります。セキュリティレビューでは、Helm、Kustomize、または別のデプロイツールでレンダリングした後のPodテンプレートを確認します。ベースマニフェストが正しくても、オーバーレイで設定が維持されているとは限りません。

次に、オペレーターは同じアカウントとテンプレート設定を使用する使い捨てのテストPodを作成します。テストでは、アプリケーションが業務機能を引き続き実行できることと、自動マウントが無効な場合にプロセスが自動マウントされたAPIトークンを読み取れないことを確認します。オペレーターは、想定される動詞と想定外の動詞について`kubectl auth can-i`も実行します。専用IDでは想定される操作が成功し、無関係な読み取りと書き込みは拒否される必要があります。許可される操作と拒否される操作の両方をテストすると、誤った過剰許可を検出できます。

ServiceAccountオブジェクトを編集しただけでは、実行中のPodのIDは遡及的に変わりません。ワークロードテンプレートをロールアウトして、承認済みの仕様から置き換え用Podを作成します。ロールアウト中は、準備状況とアプリケーションエラーを監視します。APIアクセスに依存していたためにアプリケーションが失敗した場合は、専用IDと範囲を絞ったバインディングでサービスを復旧します。症状を抑えるためだけに、広範なデフォルトアカウントを再び有効にしないでください。

変更チケットには、Namespace、ワークロード、選択したServiceAccount、自動マウント設定、確認したバインディング、テスト結果を記録します。これにより、後のワークロード変更でも繰り返し適用できるベースラインが作成されます。重要なサービスでは、デプロイレビューにポリシーチェックを追加して、ServiceAccountの選択漏れや予期しない自動マウント設定を検出します。このチェックでは、Kubernetes APIアクセスを本当に必要とするワークロードも考慮し、すべてのトークンを自動的に禁止するものとして扱わないようにします。

:::warning よくある落とし穴
- **`default`を認可の保証とみなす。** RoleBindingとClusterRoleBindingのどちらも権限を拡張できるため、確認してください。
- **アカウントだけで自動マウントを無効にする。** Podレベルの値が優先されるため、実際のPodテンプレートを確認してください。
- **認証と認可を混同する。** トークンの提供はプロセスにIDを与え、RBACは許可されるAPI操作を決定します。
- **この設定ですべての認証情報経路が遮断されると思い込む。** この設定が制御するのはServiceAccount認証情報の自動マウントであり、明示的なボリュームや外部シークレットではありません。
- **ServiceAccountを変更すれば既存Podにも反映されると思い込む。** ロールアウトし、置き換え後のPodを確認してください。
- **許可されるリクエストだけをテストする。** 不要な読み取りと書き込みも拒否されることを確認してください。
:::

:::exam-lens 試験のポイント
- PodでIDを省略した場合のNamespace `default` ServiceAccountの割り当てを特定する。
- トークンの自動マウントとRBAC認可を区別する。
- PodレベルまたはServiceAccountレベルの自動マウント制御を選び、優先順位を考慮する。
- デフォルトIDに過剰な権限があるか判断する前に、バインディングを確認する。
:::

:::predict `reports` NamespaceのバッチPodは投影されたServiceAccountトークンをマウントしていますが、マニフェストに`serviceAccountName`はなく、アプリケーションは外部キューへの書き込みだけを行います。管理者は何を変更し、何を検証すべきですか？
Podまたは専用ServiceAccountで`automountServiceAccountToken`を`false`に設定し、Podを再作成して、キューへの配信が引き続き機能する一方で投影トークンボリュームが存在しないことを確認します。ワークロードがアカウントを指定していなくても、NamespaceのデフォルトIDが認証情報を提供することがあります。
:::

## まとめ

- 各Namespaceには`default` ServiceAccountがあり、IDが指定されていないPodはこれを使用します。
- デフォルトIDにはRBACバインディング経由で権限が付与されることがあるため、有効な権限付与を確認します。
- ワークロードにAPI認証情報の自動付与が不要な場合は、`automountServiceAccountToken: false`を設定します。
- Podレベルの自動マウント値はServiceAccountの値より優先されます。
- APIアクセスが必要なワークロードには、範囲を絞ったRBACを設定した専用アカウントを使用します。
