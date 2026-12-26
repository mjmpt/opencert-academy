---
id: cks-l-014
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-2.2
lang: ja
title: API クライアントには専用の ServiceAccount と有効期間を制限したトークンを付与する
summary: 実際の API タスクに対応するワークロード ID を作成し、必要な RBAC 権限だけを付与して、投影型の短期認証情報を優先します。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/service-accounts/
  title: Service account permissions
  checked: '2026-12-13'
  expect:
  - grant the minimum permissions required
- url: https://kubernetes.io/docs/reference/access-authn-authz/service-accounts-admin/
  title: Managing Service Accounts (Kubernetes)
  checked: '2026-12-13'
  expect:
  - The kubelet fetches time-bound tokens using the TokenRequest API
  - using TokenRequest to obtain short-lived API access tokens is recommended instead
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
ある物流プラットフォームは、`dispatch` 名前空間でコントローラーを実行しています。このコントローラーは、別の保守プロセスが作成した Job を監視し、独自のカスタムリソースのステータスを更新します。現在、コントローラーは名前空間の default アカウントを使用しており、古いデプロイメントでは手動で作成したトークン Secret をマウントしています。クラスタのセキュリティチームは、必要な API アクセスだけを持つ別個の ID と、古い認証情報の移行計画を必要としています。
:::

## 知っておくべきこと

### ID、権限、認証情報を分けて考える

ServiceAccount は、Pod 内で実行されるプロセスや外部クライアントの ID です。アカウントを作成しただけでは、アプリケーションの権限は付与されません。バインディングによって、その ID を Role または ClusterRole に関連付けます。Role または ClusterRole には、許可される API グループ、リソース、動詞が記載されます。その後、Pod は `spec.serviceAccountName` を使用してアカウントを選択する必要があります。これらは、プロセスが誰であるか、何を実行できるか、そしてどのように ID を証明するかという、3 つの別個の決定です。

定義された API の用途があるワークロードには、専用の ServiceAccount を使用します。これにより、無関係なアプリケーションが 1 つの ID に結び付くのを避けられます。アカウントを共有すると、その認証情報にアクセスできるすべての Pod が同じ実効 API ID を持つため、操作の帰属先を特定し、侵害の影響を封じ込めることが難しくなります。ID を分けることで、より限定的なバインディングを設定でき、ログも明確になります。ただし、これによってワークロードが名前空間内の他のリスクから隔離されるわけではないため、適切な Pod と名前空間の制御も組み合わせてください。

RBAC の権限は加算式です。Role は名前空間スコープのアクセス権を付与し、RoleBinding でバインドします。RoleBinding では ClusterRole も参照できますが、その権限は RoleBinding の名前空間に制限されます。ClusterRoleBinding は、ClusterRole の権限をクラスタ全体に付与します。タスクを満たす最も狭いスコープを選択してください。必要な API が特定できている場合は、リソースや動詞にワイルドカードを使用しないでください。`get`、`list`、`watch` は別々の動詞です。Job を監視するコントローラーには通常、適切な読み取り動詞が必要です。一方、ステータスの更新には、その API の status サブリソースと書き込み動詞が必要です。アプリケーションが使用する実際の API グループ名とリソース名を確認してください。

### 自動管理される投影型認証情報を優先する

現在の Kubernetes では、kubelet が TokenRequest API を通じて短期の ServiceAccount トークンを取得し、投影ボリュームを介して Pod に渡します。トークンはローテーションでき、Pod または ServiceAccount が削除されると、バインドされたトークンは無効になります。有効な間は、トークンは機密情報です。ログに記録したり、チケットにコピーしたり、イメージに組み込んだりしないでください。

ServiceAccount トークンを含む Secret を手動で作成する方法は、従来のパターンです。このようなトークンは有効期間が長い場合があり、自動的に投影される認証情報のようにはローテーションされません。Kubernetes のドキュメントでは、短期の API アクセスには TokenRequest が推奨されています。外部から取得したトークンや標準とは異なる audience を必要とする統合もあります。その場合は、正当な理由に基づいて有効期間と audience を明示してトークンを要求し、安全に配布し、失効と更新の手順を文書化してください。古いチュートリアルに記載されているという理由だけで、長期有効なトークン Secret を作成しないでください。

audience は、トークンが意図する受信者を識別します。Kubernetes API 用のトークンを、無関係なサービスで安易に再利用してはいけません。アプリケーションで検証する場合は、想定する audience と適切な検証方法を使用してください。有効期限を短くすると露出期間は制限されますが、トークンが有効な間の RBAC 権限は弱まりません。最小権限の認可は引き続き必要です。

### Role とトークンの選択肢を比較する

| 選択肢 | スコープまたは有効期間 | 使用する場面 | 確認点 |
|---|---|---|---|
| Role と RoleBinding | 名前空間スコープの権限 | コントローラーが名前空間リソースを操作する場合 | API グループ、リソース、動詞、名前空間を確認する |
| ClusterRole と RoleBinding | 名前空間リソースに対する ClusterRole のルールを、バインディングの名前空間に制限 | レビュー済みのルールセットを 1 つの名前空間で再利用する場合 | バインディングが ClusterRoleBinding ではなく RoleBinding であることを確認する |
| ClusterRoleBinding | ClusterRole のルールをクラスタ全体に付与 | タスクで本当にクラスタ全体へのアクセスが必要な場合 | 明示的な正当化を求め、ワイルドカードルールを確認する |
| 投影トークン | 自動管理される短期認証情報 | Pod が ServiceAccount の ID を必要とする場合 | マウントされたトークンを保護し、audience を検証する |
| 手動作成のトークン Secret | 個別に管理しない限り、永続的な認証情報 | 特定のレガシー統合で必要な場合 | 保存、ローテーション、削除の計画を文書化する |

## 実際の動作

プラットフォームチームは、コントローラーの担当者にすべての API 操作を列挙するよう依頼します。その結果、短い権限マトリックスが作成されます。`maintenance` 内の Job の読み取り、`dispatch` 内の `dispatches/status` サブリソースの更新、そして Secret へのアクセスはなし、という内容です。RBAC を記述する前に、チームはテストクラスタで実際の API グループとステータスの動作を確認します。次の例は、ID と認可を分ける方法を示しています。リソース名は、インストール済みコントローラーが提供する API に合わせてください。

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: dispatch-controller
  namespace: dispatch
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: dispatch-status-writer
  namespace: dispatch
rules:
- apiGroups: ["delivery.example.invalid"]
  resources: ["dispatches/status"]
  verbs: ["get", "update", "patch"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: dispatch-status-writer
  namespace: dispatch
subjects:
- kind: ServiceAccount
  name: dispatch-controller
  namespace: dispatch
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: dispatch-status-writer
```

例の API グループは説明用であり、標準の Kubernetes API であることを示すものではありません。コントローラーには、別の名前空間にある Job への読み取り専用アクセスも必要です。これは、`maintenance` に Role を作成し、`dispatch` 内の `dispatch-controller` ServiceAccount をサブジェクトとする RoleBinding をその名前空間に作成することで表現できます。アクセスを許可する名前空間にバインディングを配置します。これにより、1 つの名前空間の境界を越えるだけのために、コントローラーへクラスタ全体の権限を付与せずに済みます。

Deployment でアカウントを選択します。標準の自動マウントが有効な場合、Kubernetes は投影された認証情報を Pod に提供します。特定のサイドカーが API を必要としない場合は、そのコンテナにトークンがマウントされないよう Pod を設定するか、異なる認証情報を必要とするワークロードとしてそのサイドカーを分離します。共有 Pod ボリュームを読み取れるコンテナを確認してください。Pod の ID はコンテナごとに自動的に分離されるわけではありません。

```yaml
spec:
  serviceAccountName: dispatch-controller
  containers:
  - name: controller
    image: registry.example.invalid/dispatch/controller:v4
```

管理された環境でマニフェストを適用した後、正確な ServiceAccount 名と名前空間を指定して認可を確認します。必要な操作と、代表的な禁止操作をそれぞれテストします。`kubectl auth can-i` はリクエスト ID に対する認可を確認します。コントローラーのトークンが存在すること、有効であること、または外部 audience に受け入れられることを証明するものではありません。認証情報の内容を出力せずに、実行中の Pod のボリュームマウントとアプリケーションログを確認してください。

```sh
kubectl auth can-i list jobs --as=system:serviceaccount:dispatch:dispatch-controller -n maintenance
kubectl auth can-i get secrets --as=system:serviceaccount:dispatch:dispatch-controller -n dispatch
kubectl get rolebindings -n maintenance
kubectl get pod -n dispatch -l app=dispatch-controller -o yaml
```

移行では、まず新しい ID とバインディングをデプロイし、その後コントローラーの Pod テンプレートを更新します。準備完了状態、想定される API 呼び出し、無関係な呼び出しが拒否されることを確認します。新しい Pod が正常に稼働したら、古い Secret への参照と不要になったバインディングを削除します。後続のロールアウトで再導入されないよう、マニフェストとデプロイメント値から古い Secret 名を検索してください。レガシー認証情報がクラスタ外に漏えいしていた場合は、認証情報のインシデントとして扱い、クラスタのトークン無効化手順に従ってください。

:::warning よくある落とし穴
- **アカウントを作成すればアクセス権が付与されると思い込む。** 適切な Role をバインドし、付与された権限をテストしてください。
- **名前空間スコープのタスクに ClusterRoleBinding を使用する。** そのスコープで十分な場合は、必要な各名前空間に RoleBinding を作成してください。
- **利便性のために Secret に対する `list` を付与する。** アプリケーションが必要とする具体的なリソースと操作を特定してください。
- **短期トークンを無害だと見なす。** 有効な間は保護し、その ID の RBAC 権限を制限してください。
- **Pod の名前空間にある RoleBinding が別の名前空間も管理すると考える。** 名前空間リソースへのアクセスが必要な場所にバインディングを作成してください。
- **移行後も古いトークン Secret を残す。** 参照とバインディングを削除し、その Secret に依存するワークロードが残っていないことを確認してください。
:::

:::exam-lens 試験のポイント
- ServiceAccount が追加の RBAC 権限を得る前に、なぜバインディングが必要なのかを説明する。
- API タスクのスコープに基づいて RoleBinding または ClusterRoleBinding を選択する。
- 投影型 TokenRequest トークンが、Pod で推奨される短期認証情報のパターンであることを理解する。
- 手動作成の長期有効なトークン Secret は、明示的な正当化を必要とする従来の方法であると認識する。
:::

:::predict コントローラーは名前を指定したConfigMapを取得できますが、一覧取得のリクエストは引き続きforbiddenになります。RoleではそのConfigMapに`resourceNames`を設定しており、リクエストにフィールドセレクターはありません。適切な対応は何ですか？
コントローラーが既知の単一オブジェクトを扱えるなら、名前を指定した`get`を使います。または、一致する`metadata.name`フィールドセレクターで`list`を制限し、クライアントの実際のリクエストを確認します。`resourceNames`ルールだけでは、条件のないコレクション一覧取得は成功しません。
:::

```oca-lab
{
  "id": "cks-l-014-admin-branch",
  "type": "branch",
  "title": "名前で制約されたRBACリクエストに対処する",
  "prompt": "提示された管理上の証拠を使い、範囲が限定され、根拠を示せる判断を選んでください。",
  "start": "request",
  "nodes": {
    "request": {
      "prompt": "コントローラーは既知のConfigMapを1つ必要としていますが、対象を限定しないlistリクエストを送ります。最初に何を確認しますか？",
      "choices": [
        {
          "label": "名前を指定したgetが使えるか確認する。使えない場合はmetadata.nameに一致するフィールドセレクターを使い、実際のリクエストを検証する。",
          "next": "verify",
          "verdict": "best",
          "outcome": "リクエストがオブジェクト制限に合う",
          "explain": "ルールとリクエストの形式を一致させる必要があります。名前指定のget、または一致するセレクターで範囲を限定できます。"
        },
        {
          "label": "resourceNamesを削除し、すべてのConfigMapに対するlistを許可する。",
          "verdict": "avoid",
          "outcome": "チケットの範囲を超えてアクセスが広がる",
          "explain": "必要なのは1つのオブジェクトに関する操作です。名前空間全体の一覧取得を裏付ける根拠はありません。"
        }
      ]
    },
    "verify": {
      "prompt": "選択したリクエストで対象のConfigMapを取得できました。コントローラーの変更をどのように完了しますか？",
      "choices": [
        {
          "label": "今後のコントローラー変更に備え、動詞にワイルドカードを追加する。",
          "verdict": "avoid",
          "outcome": "根拠のない権限が追加される",
          "explain": "将来の動作には別途レビューが必要です。現在の証拠はワイルドカードを正当化しません。"
        },
        {
          "label": "対象が返され、無関係なConfigMapが公開されないことを確認し、リクエストとルールを記録する。",
          "verdict": "best",
          "outcome": "成功と境界の両方を確認できる",
          "explain": "許可されるケースと拒否されるケースの確認で、設定した名前制約を検証します。"
        }
      ]
    }
  }
}
```

## まとめ

- 可能な場合は、API を使用する各ワークロードに専用の ServiceAccount を割り当てる。
- バインディングを作成する前に、API グループ、リソース、動詞、名前空間を正確に定義する。
- タスクを満たす最も狭いスコープのバインディングを使用する。
- TokenRequest による投影型認証情報は短期であり、Kubernetes によって自動管理される。
- トークンを非公開に保ち、移行後に不要となった静的認証情報を削除する。
