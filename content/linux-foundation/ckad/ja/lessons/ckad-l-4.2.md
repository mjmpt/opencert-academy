---
id: ckad-l-4.2
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-4.2
lang: ja
title: APIリクエストをアクセス制御の各段階で追跡する
summary: APIリクエストをアクセス制御の各段階で追跡します。観測可能な Kubernetes の状態に基づく、繰り返し実行できる手順に従います。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/controlling-access/
  title: Controlling Access to the Kubernetes API
  checked: 2026-12-12
  expect:
  - human users and Kubernetes service accounts
- url: https://kubernetes.io/docs/reference/access-authn-authz/authentication/
  title: Authenticating (Kubernetes)
  checked: 2026-12-12
  expect:
  - All Kubernetes clusters have two categories of users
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
デリバリーパイプラインは `staging` の Deployment を一覧表示できますが、新しい ServiceAccount が導入された後、Deployment を更新できなくなりました。チームメイトはリリースを進めるため、パイプラインの ID に `cluster-admin` をバインドすることを提案します。セキュリティレビュー担当者は、より範囲を絞った修正と、認証、認可、アドミッション制御がどの段階で機能するかの説明を求めています。エンジニアはリクエストの ID を特定し、必要な namespace 権限だけを付与する必要があります。
:::

## 知っておくべきこと

### 認証で呼び出し元を特定する

Kubernetes API リクエストには、まず ID が必要です。認証によって、リクエストを実行している人やプロセスを特定します。人間のユーザーは一般に外部の ID 方式で表され、ワークロードには ServiceAccount が使われます。クライアントは、証明書、Bearer token、外部認証機構の資格情報などを提示します。API サーバーは資格情報を検証し、リクエストにユーザー名とグループを割り当てます。

認証によって、操作を実行する権限が付与されるわけではありません。有効な ID でも、認可によって verb、resource、namespace、または subresource が拒否されると `Forbidden` が返ることがあります。資格情報がない場合や無効な場合は、通常、認証エラーになります。RBAC を編集する前に、応答の内容を正確に読み、クライアントが使用している kubeconfig の context と ID を確認してください。パイプラインが別の ServiceAccount の資格情報を提示しているなら、正しく記述された RoleBinding も役に立ちません。

### 認可で ID に操作を許可するか判断する

認可では、認証済みの ID に対して、要求された操作とオブジェクトを評価します。Kubernetes は複数の認可モードに対応しており、RBAC は一般的なポリシー機構です。Role は単一の namespace 内の権限を定義します。RoleBinding は、その namespace 内で Role または ClusterRole を subject に付与します。ClusterRole は再利用可能な権限を定義し、ClusterRoleBinding はその権限をクラスター全体に付与します。binding の subject には、ユーザー、グループ、または ServiceAccount を指定できます。

RBAC の権限は加算されます。ルールでは API group、resource、verb、および場合によっては resource 名を指定します。ClusterRole を RoleBinding に指定しても、付与される権限は RoleBinding の namespace 内に限定されます。ClusterRoleBinding はクラスター全体に適用されます。タスクで明確に必要とされない限り、verb や resource にワイルドカードを使わないでください。利用できる場合は、対象の ID を指定して `kubectl auth can-i` を実行し、個別の操作を確認します。この確認は有用な根拠になりますが、binding と namespace の確認に代わるものではありません。

### アドミッションで認可後のリクエストを評価する

アドミッション制御は、認証と認可の後、オブジェクトが保存される前に API リクエストを処理します。アドミッションコントローラーはリクエストを検証、拒否、または変更できます。そのため、リクエストが認証され、認可されていても、アドミッションポリシーによって拒否されることがあります。たとえば、リソース制限を必須にするポリシーや、許可されていないイメージレジストリを拒否するポリシーがあります。アドミッションは ID や RBAC の代替ではありません。ほかの条件では許可されているリクエストを、現在の形式のまま受け入れられるかどうかを制御します。

この順序を理解すると、失敗の原因を分類できます。認証エラーは、資格情報や ID のマッピングに問題があることを示します。`Forbidden` は通常、認可に問題があることを示しますが、サーバーからの応答を正確に確認してください。ポリシーによる拒否には、検証条件を説明するメッセージが含まれることがあります。すべての失敗に権限を追加して対応するのではなく、オブジェクトとサーバーの応答を調べてください。

### ServiceAccount でワークロードを API の ID に結び付ける

Pod は、その namespace 内の ServiceAccount として実行できます。ServiceAccount は、Pod 内のプロセスが行う API リクエストの ID になります。ワークロードに特定の ID が必要な場合は、`spec.serviceAccountName` を設定します。default ServiceAccount に、関係のないアプリケーションの権限を積み重ねるのは安全ではありません。専用の ServiceAccount を用意し、必要な verb と resource だけをバインドしてください。

最新のクラスターでは、Pod に投影型の ServiceAccount token を提供できます。token の扱いは Kubernetes の機構によって制御されます。token をマニフェストにコピーしたり、すべての Pod に API アクセスが必要だと考えたりしないでください。アプリケーションが Kubernetes API を呼び出さない場合は、適切に自動 token マウントを無効にしてください。呼び出す場合は、ServiceAccount、binding、namespace、要求する API group を合わせて確認します。

## 実際の動作

まず、パイプラインの context と ServiceAccount を特定します。管理者セッションで、関連するオブジェクトを調べます。

```sh
kubectl -n staging get deploy release-runner -o jsonpath='{.spec.template.spec.serviceAccountName}'
kubectl -n staging get role,rolebinding
kubectl get clusterrole,clusterrolebinding
```

Pod が `release-bot` を使用し、パイプラインが `staging` の Deployment を読み取り、更新する必要があるとします。この境界は、namespace 内の Role で表現できます。

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: deployment-releaser
  namespace: staging
rules:
  - apiGroups: ["apps"]
    resources: ["deployments"]
    verbs: ["get", "list", "watch", "patch", "update"]
```

この Role だけを ServiceAccount にバインドします。

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: release-bot-deployments
  namespace: staging
subjects:
  - kind: ServiceAccount
    name: release-bot
    namespace: staging
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: deployment-releaser
```

承認済みの変更手順で適用した後、必要な操作と、引き続き拒否されるべき操作の両方を確認します。

```sh
kubectl auth can-i patch deployments.apps -n staging --as=system:serviceaccount:staging:release-bot
kubectl auth can-i delete secrets -n staging --as=system:serviceaccount:staging:release-bot
kubectl -n staging describe rolebinding release-bot-deployments
```

偽装による確認を行うには、実行するオペレーターに偽装権限が必要です。patch の確認が成功しても実際のパイプラインが失敗する場合は、同じクラスター、namespace、ServiceAccount を使用していることを確認します。認可後に API からポリシー拒否が報告された場合は、RBAC の範囲を広げるのではなく、アドミッションメッセージとオブジェクトのフィールドを調べてください。

| 段階 | 確認できること | よくある失敗の手掛かり |
|---|---|---|
| 認証 | このリクエストを実行しているのは誰か | 資格情報が無効、または存在しない |
| 認可 | この ID はここでこの操作を実行できるか | `Forbidden`、verb または resource の拒否 |
| アドミッション | このオブジェクトをこの形式で受け入れられるか | ポリシーによる検証または変更の結果 |
| 保存と調整 | 保存されたか、コントローラーが動作したか | オブジェクトが存在しない、状態が保留中、または後続のコントローラーエラー |

アクセス失敗を調べるときは、binding を編集する前に API server、context、namespace、verb、resource、認証された username を記録します。`kubectl auth can-i` は特定のリクエストについて authorization layer に問い合わせますが、結果は確認に使った identity と context に依存します。確認結果が許可でも、controller や admission policy がオブジェクトを受け付けるとは限りません。逆に、admission による拒否は、追加の RBAC 権限が必要という意味ではありません。可能であれば server の応答メッセージと audit 情報を使い、どの段階が拒否したかを特定します。許可される操作と、引き続き拒否されるべき操作の両方をテストとして残します。これにより最小権限の変更をレビューしやすくし、意図しない権限拡大を検出できます。

:::warning よくある落とし穴
- **namespace の問題を解決するために cluster-admin を付与する。** 必要最小限の Role を定義し、対象 namespace 内でバインドします。
- **ID を確認する前に権限を編集する。** 先に kubeconfig の context と ServiceAccount を確認します。
- **`Forbidden` を不正なマニフェストと混同する。** 認可拒否とアドミッションポリシーによる拒否を区別します。
- **慣例で ClusterRoleBinding を使う。** RoleBinding でも ClusterRole をバインドでき、付与範囲を namespace 内に限定できます。
- **ワークロードの default ServiceAccount に広範なアクセス権を与える。** 役割の異なるアプリケーション機能には、専用の ID を使用します。
- **`can-i` の成功だけでワークフロー全体が確認できたと考える。** 実際のクライアント ID と、アドミッションやコントローラーの動作も確認します。
:::

:::exam-lens 試験のポイント
- 認証、認可、アドミッションの正しいリクエスト順序を把握する。
- namespace の範囲には Role と RoleBinding、クラスター全体の範囲にはクラスター用の binding を選ぶ。
- Pod の ServiceAccount を特定し、その API 権限を判断する。
- 応答の根拠を使って、RBAC による拒否とアドミッションによる拒否を区別する。
:::

:::predict ワークロードからのリクエストは認可拒否を受けていますが、名前解決は成功しています。拒否が ID によるものかネットワーク到達性によるものかを特定するには、何を比較しますか？
リクエストで認証された ID と適用される認可ポリシーの判定を調べます。DNS の成功が示すのは名前解決だけである点も考慮します。
:::

## まとめ

- 認証は資格情報を ID に対応付けます。
- 認可は、要求された操作をポリシーに照らして ID ごとに評価します。
- アドミッションは、保存前にリクエストを検証または変更できます。
- RBAC の権限は加算されるため、範囲を絞ったルールで過剰なアクセスを減らせます。
- クライアントの ID を確認し、許可される操作と拒否される操作の両方をテストします。
