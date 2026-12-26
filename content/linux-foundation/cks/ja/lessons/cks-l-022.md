---
id: cks-l-022
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-3.2
lang: ja
title: Kubernetes API ID の操作範囲を必要なアクションに限定する
summary: 認証された Kubernetes プリンシパルから Role とバインディングをたどり、人間またはワークロードが必要な API 権限だけを受け取っていることを確認します。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/reference/access-authn-authz/rbac/
  title: Using RBAC Authorization (Kubernetes)
  checked: '2026-12-13'
  expect:
  - If you want to define a role within a namespace, use a Role
  - A RoleBinding grants permissions within a specific namespace
- url: https://kubernetes.io/docs/concepts/security/service-accounts/
  title: Service Accounts (Kubernetes)
  checked: '2026-12-13'
  expect:
  - A service account is a type of non-human account
- url: https://training.linuxfoundation.org/certification/certified-kubernetes-security-specialist/
  title: CKS competencies
  checked: '2026-12-13'
  expect:
  - Domains & Competencies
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
ある地域病院では、患者向けワークロードとレポート用名前空間を分離しています。定期実行のレポート生成ジョブは、少数の設定オブジェクトを読み取る必要がありますが、現在、その Pod は名前空間のデフォルトサービスアカウントを使用しており、古い統合機能による権限が蓄積されています。セキュリティチームは、実際のプリンシパルを特定し、レポートジョブに必要な読み取り権限だけを付与して、ワークロードを変更したり無関係な Secret を読み取ったりできないことを証明する必要があります。
:::

:::predict reports NamespaceではConfigMapを1つ取得できますが、Secretは一覧表示できません。RoleBindingの対象グループはaudit-readersですが、認証ログ上の呼び出し元はaudit-viewersです。最初に何を修正しますか？
権限を広げる前に、認証済みグループのマッピングを確認し、IDが承認済みならBindingのsubjectを修正します。認証された主体とBinding対象の不一致を解消してから、必要な範囲だけを検証します。
:::

## 知っておくべきこと

### 認証によって API の呼び出し元が特定される

Kubernetes API リクエストには、クラスターの認証設定によって確立された ID が付与されます。環境によって、その ID は人間、サービスアカウント、またはその他のサポート対象のプリンシパルを表します。認証によって、誰がリクエストを行っているかがわかります。認証だけでは、呼び出し元がどの API オブジェクトを読み取ったり変更したりできるかは決まりません。認可ポリシーを変更する前に、アクセスレビューで認証された主体をたどる必要があります。

サービスアカウントは、Pod 内で実行され、API に対して自身を識別する必要があるプロセス向けです。Pod の仕様でサービスアカウントを指定します。指定がなければ、Kubernetes は名前空間の `default` サービスアカウントを割り当てます。このデフォルト ID 自体に特権があるわけではありませんが、Role やバインディングが割り当てられている場合があります。`default` を使えば権限がない、または安全な権限だけを持つと決めつけてはいけません。実際のバインディングとワークロードの設定を確認してください。

人間によるアクセスでは、一般に組織が管理する kubeconfig 認証情報を使います。コンテキストはクラスター、名前空間、ユーザーエントリーを選択しますが、その名前はローカルなラベルにすぎません。管理上の変更を行う前に、現在のコンテキストと認証されたユーザーを確認してください。古いコンテキストを使うと、誤ったクラスターを操作する可能性があります。認証情報と RBAC 認可は別の要素です。

### RBAC ルールは動詞、リソース、スコープを記述する

ロールベースアクセス制御（RBAC）は、主体に関連付けられたルールを評価します。ルールでは、API グループ、リソースまたは非リソース URL、動詞を指定します。Role は 1 つの名前空間内で権限を付与します。ClusterRole はクラスター全体のスコープで使用できる権限を記述したり、名前空間内のバインディングを通じて再利用したりできます。RoleBinding は、参照する Role または ClusterRole を、そのバインディングの名前空間内の主体に付与します。ClusterRoleBinding は、参照する ClusterRole をクラスター全体に付与します。主体と権限セットを結び付けるのがバインディングです。

最小権限とは、定義されたタスクに必要なアクションとリソースだけを付与することです。レポートジョブが `reporting` 内の ConfigMap を読み取るなら、すべてのリソースと動詞に対する `*` を付与すべきではありません。ワイルドカードは特に危険です。API の進化に伴い、新しいリソースや動詞まで対象になる可能性があるためです。必要な名前空間、API グループ、既知の場合はリソース名、必要な読み取り動詞に絞ってください。タスクで必要ない場合は `create`、`update`、`patch`、`delete`、`impersonate` を避けてください。

Secret には認証情報が含まれる場合があるため、読み取り権限は慎重に検討してください。Pod は Secret をマウントする必要があっても、Secret を一覧表示する API 権限は必要ない場合があります。ワークロードの必要性に合わせてデータを渡し、API 認可と渡されたデータへのアクセスを確認してください。RBAC が制御するのは API リクエストであり、プロセスにデータが届くすべての経路ではありません。

### 限定的に記述した Role も、バインディングによって範囲が広がる

Role を確認するだけでは、誰がその Role を使えるかはわかりません。Role を参照するすべてのバインディングと各主体を確認してください。RoleBinding は広範な ClusterRole を参照でき、ClusterRoleBinding はその権限をクラスター全体に付与します。名前空間はオブジェクトを整理し、Role のスコープを定めますが、クラスター全体の権限を持つプリンシパルを制限するものではありません。

RBAC による認可は累積されます。限定的な RoleBinding で、別のバインディングによる権限が取り消されることはありません。読み取り専用 Role と管理者グループの両方に属するユーザーは、両方の権限を受け取ります。チケット内のマニフェストだけでなく、その ID、グループ、サービスアカウントに適用されるすべてのバインディングを確認してください。

`kubectl auth can-i` を使うと、実効的な主体とアクションをテストできます。結果が `yes` の場合、認可ではリクエストが許可されています。ただし、オブジェクトの存在や Admission による受け入れを証明するものではありません。必要な権限と重要な拒否ケースをテストしてください。

| RBAC オブジェクトまたは ID | 提供するもの | スコープの確認事項 |
|---|---|---|
| ServiceAccount | 名前空間内のワークロード ID | どの Pod がこれを選択し、どのバインディングがこれを指定しているか？ |
| Role | 1 つの名前空間内の権限 | リソース、動詞、名前は必要な範囲より狭いか？ |
| ClusterRole | クラスターリソースを含む、再利用可能な権限ルール | 名前空間内またはクラスター全体のどちらでバインドされているか？ |
| RoleBinding | 1 つの名前空間内で主体を Role または ClusterRole に結び付ける | 主体に予期しないユーザーやグループが含まれていないか？ |
| ClusterRoleBinding | 主体を ClusterRole にクラスター全体で結び付ける | このタスクにクラスター全体のアクセスが必要か？ |

### ワークロードの ID 選択を明示する

API の必要性が他の Pod と異なるワークロードには、専用のサービスアカウントを作成してください。プロセスが Kubernetes API 認証情報を必要としない場合は、`automountServiceAccountToken: false` を設定します。これにより、その Pod またはサービスアカウント設定でのトークンの自動マウントを防げますが、その ID から RBAC 権限が削除されるわけではありません。Pod が API アクセスを必要としない場合、トークンを無効にすると、使われない認証情報をアプリケーションコードに渡さずに済みます。API アクセスが必要な場合は、目的に応じたバインディングをサービスアカウントに付与し、無関係なワークロードとの共有を避けてください。

サポートされている仕組みを使えば、投影型サービスアカウントトークンの対象オーディエンスを限定し、有効期間を設定できます。トークンをソース管理、ビルドログ、静的マニフェストにコピーしてはいけません。クラスターのトークンフローに従い、アプリケーションが想定するオーディエンスと ID を確認してください。認証情報のローテーションと RBAC のレビューは、それぞれ異なるリスクに対処します。

## 実際の動作

レポートアプリケーションは名前空間 `reporting` 内の、名前を指定した 2 つの ConfigMap を読み取りますが、Pod の管理や Secret の読み取りは行いません。オペレーターは専用のサービスアカウントと、リソース名を明示した名前空間スコープの Role を作成します。

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: report-reader
  namespace: reporting
automountServiceAccountToken: true
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: report-config-reader
  namespace: reporting
rules:
- apiGroups: [""]
  resources: ["configmaps"]
  resourceNames: ["report-settings", "column-map"]
  verbs: ["get"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: report-config-reader
  namespace: reporting
subjects:
- kind: ServiceAccount
  name: report-reader
  namespace: reporting
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: report-config-reader
```

適用する前に、レビュー担当者はコア API グループ、名前空間の一致、および `get` の必要性を確認します。マウントした ConfigMap でアプリケーションの要件を満たせるなら、トークンの自動マウントを無効にしてバインディングを削除します。それ以外の場合はトークンを維持し、ルールを狭めます。

承認されたマニフェストを通常の変更管理システムを通じて適用し、実効的な判定を確認します。サービスアカウントの場合、認可チェックでは完全な主体形式を指定します。

```sh
kubectl auth can-i get configmaps/report-settings \
  --as=system:serviceaccount:reporting:report-reader \
  -n reporting
kubectl auth can-i list secrets \
  --as=system:serviceaccount:reporting:report-reader \
  -n reporting
kubectl auth can-i delete deployments.apps \
  --as=system:serviceaccount:reporting:report-reader \
  -n reporting
```

最初のリクエストは許可され、後のチェックは拒否されるはずです。これらのテストを行うには、オペレーターに対象の主体を偽装する権限が必要です。Pod のサービスアカウント、名前空間、トークン設定を調べ、他のバインディングがより広い権限を付与していないことを確認してください。

人間のオペレーターについては、コンテキスト、認証された主体、グループを確認してください。必要なアクションと禁止すべきアクションをテストします。1 つの名前空間内の Deployment に対する読み取り専用アクセスには、限定的な Role を使います。クラスター全体のスコープが必要な場合は、必要な動詞だけを持つ ClusterRole と、適用可能な範囲で最も狭いバインディングを使います。

目的、所有者、名前空間、リソース、動詞を記録してください。ジョブを廃止したらバインディングを削除します。付与権限が元のタスク終了後も残る可能性があるため、共有 ClusterRole を確認してください。

:::warning よくある落とし穴
- **デフォルトのサービスアカウントには権限がないと思い込む。** その前提に頼る前に、ワークロードの名前空間で実効的なバインディングを確認してください。
- **限定的な Role を作成したものの、広範なバインディングを見落とす。** 主体と参照先の Role について、該当するすべての RoleBinding と ClusterRoleBinding を検索してください。
- **名前空間のアクセス問題を解決するために `cluster-admin` を使う。** 該当する API リソースと動詞を特定し、タスクを満たす最小のスコープを付与してください。
- **`can-i` のチェックが成功すれば操作も成功すると考える。** このチェックで確認できるのは認可であり、オブジェクトの存在、Admission、検証、接続性ではありません。
- **未使用の API トークンを Pod にマウントしたままにする。** プロセスが API を呼び出さない場合は自動マウントを無効にし、不要な権限は別途削除してください。
- **名前空間の境界がクラスター全体の権限を無効にすると考える。** すべてのバインディングとグループ主体に適用される累積権限を確認してください。
:::

:::exam-lens 試験のポイント
- Kubernetes の認証と RBAC による認可を区別する。
- 名前空間内の権限には Role と RoleBinding を選び、クラスター全体のバインディングが持つ広い適用範囲を理解する。
- ルールの名前ではなく、API グループ、リソース、動詞、スコープを基準に評価する。
- Pod の実効アクセスを判断する前に、そのサービスアカウントから該当するすべてのバインディングをたどる。
- 変更後に、許可と拒否の両方の認可チェックを行って最小権限を検証する。
:::

```oca-lab
{
  "id": "cks-022-rbac-review",
  "title": "監査用IDのバインディングを解決する",
  "type": "branch",
  "start": "identity",
  "nodes": {
    "identity": {
      "prompt": "リクエストの送信元はaudit-viewersですが、RoleBindingのsubjectはaudit-readersです。Roleが許可するのはConfigMapsに対するgetだけです。次に行う管理上の判断は何ですか？",
      "choices": [
        {
          "label": "認証済みグループのマッピングを確認し、そのIDが承認済みであればバインディングのsubjectを修正する。",
          "verdict": "best",
          "next": "scope",
          "outcome": "権限を変更する前に、IDの不一致を検証します。",
          "explain": "RoleBindingは記載されたsubjectに権限を付与します。信頼できるIDマッピングを確認してから、意図したグループをバインドします。"
        },
        {
          "label": "リクエストを成功させるため、Roleにすべての動詞とリソースを許可するワイルドカードを追加する。",
          "verdict": "avoid",
          "outcome": "権限の拡大はレビューで却下されます。",
          "explain": "ルールを広げてもsubjectの不一致は修正されず、追加のAPIリソースが露出します。"
        }
      ]
    },
    "scope": {
      "prompt": "バインディングの修正が確認されました。アナリストはreports内のConfigMapsを調査する必要があり、Secretを使う要件はありません。最終的にどの範囲を適用しますか？",
      "choices": [
        {
          "label": "reports内のConfigMapsに対するgetを許可する名前空間Roleを、検証済みグループにバインドする。",
          "verdict": "best",
          "outcome": "アナリストはreports内で承認された参照だけを実行できます。",
          "explain": "名前空間RoleとRoleBindingを使うと、リソースと名前空間の範囲を明示できます。"
        },
        {
          "label": "一時的にcluster-adminを付与し、チケット終了後に削除する。",
          "verdict": "avoid",
          "outcome": "一時的な権限昇格は認められません。",
          "explain": "一時的な広範アクセスは不要な露出を生み、提示された読み取り作業には必要ありません。"
        }
      ]
    }
  }
}
```

## まとめ

- 認証された主体と、その実効権限は API リクエストにおける別個の要素です。
- Role は名前空間内のルールを付与し、バインディングは主体を権限セットに結び付けます。
- RBAC 権限は累積されるため、ユーザー、グループ、サービスアカウントに適用されるすべてのバインディングを確認してください。
- 専用のサービスアカウントを使うと、API の必要性が異なるワークロードを分離できます。
- プロセスが API 認証情報を必要としない場合は、トークンの自動マウントを無効にし、未使用の RBAC 権限を削除してください。
- アクセスを変更するたびに、意図したプリンシパルとして許可されるアクションと拒否されるアクションの両方を確認してください。
