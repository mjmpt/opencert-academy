---
id: cks-l-012
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-2.1
lang: ja
title: 監査バインディングを確認し、実効アクセス境界を明らかにする
summary: RBACバインディングをたどってIDを追跡し、名前空間とリソースのスコープを考慮してアクセスをテストします。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/reference/access-authn-authz/rbac/
  title: RoleBinding scope
  checked: '2026-12-13'
  expect:
  - A RoleBinding grants permissions within a specific namespace
- url: https://kubernetes.io/docs/reference/access-authn-authz/authorization/
  title: Authorization modules
  checked: '2026-12-13'
  expect:
  - When multiple authorization modules are configured, each is checked in sequence
- url: https://kubernetes.io/docs/concepts/security/rbac-good-practices/
  title: RBAC wildcard permissions
  checked: '2026-12-13'
  expect:
  - Avoid providing wildcard permissions when possible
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
マネージド Kubernetes プロバイダーが、メディア企業の本番環境とステージング環境の名前空間をホストしています。監査中、エンジニアは、サービスアカウントがステージング専用として意図されているにもかかわらず、デプロイ自動化グループが本番環境のワークロードを更新できることを発見しました。ステージング環境の直接的な RoleBinding は正しく見えるため、権限を変更する前に、継承されたグループメンバーシップ、クラスタ全体のバインディング、間接的なアクセス経路を追跡する必要があります。
:::

## 知っておくべきこと

### 実効アクセスは許可の集合

Kubernetes RBAC は加算方式です。適用可能なルールが許可すれば、リクエストは許可されます。別のロールによる権限を取り消す RBAC の拒否ルールはありません。つまり、スコープを慎重に限定した RoleBinding でも、より広範な ClusterRoleBinding を無効にはできません。監査では、他のプラットフォームチームやインストール済みコンポーネントが作成した許可を含め、認証されたユーザーとグループに適用されるすべてのルールを考慮する必要があります。

まず、API サーバーが認識する正確なIDを確認します。人間のユーザーは、ユーザー名と複数のグループを含む外部認証システムを介して接続することがあります。ワークロードは、名前空間と名前を含む ServiceAccount ID を使用します。バインディング内のサブジェクトは、そのIDと一致する必要があります。誤字や予期しないグループクレームによってバインディングが機能しないことがあります。一方、部署間で共通のグループを再利用すると、意図より多くの人に許可が及ぶ可能性があります。

バインディングの roleRef は Role または ClusterRole を指定します。サブジェクトリストは、誰が権限を受け取るかを指定します。Kubernetes では既存のバインディングの roleRef を編集して別のロールを指すように変更できません。置き換えは管理された変更として行います。この不変性により、既存の許可の意味が気付かないうちに変わるのを防げますが、自動化では置き換えを明示的に管理し、結果として得られるサブジェクトとスコープを確認する必要があります。

### 名前空間のスコープとリソースのスコープは異なる

Role と RoleBinding は名前空間内で機能します。Role のルールは、その名前空間内の名前空間スコープのリソースを対象にできます。ClusterRole では、Nodes などのクラスタスコープのリソースや、非リソースエンドポイントに対するルールも定義できます。ClusterRoleBinding は、クラスタ全体に割り当てる仕組みです。ClusterRole を参照する RoleBinding は、そのロールの名前空間スコープの権限を RoleBinding がある名前空間にだけ適用します。名前空間スコープの権限をクラスタ全体のアクセスに変えるものではありません。

一部の権限は間接的な権限を生みます。Pod の作成権限があれば、他の制御にもよりますが、名前空間内の ServiceAccount として Pod を実行できる可能性があります。ワークロードを作成または更新する権限でも、同様に ServiceAccount を選択できる場合があります。そのアカウントに権限があれば、ワークロードの作成者がそれを行使できる可能性があります。したがって、機密性の高いアクセスを確認する際は、機密リソースに対する直接的な `get` ルールだけでなく、誰がワークロードを作成できるか、またそれらのワークロードがどの ServiceAccount を使用できるかも確認する必要があります。

### 権限昇格経路を閉じておく

RBAC には権限付与に関する保護策があります。ロールやバインディングの作成、更新自体が機密性の高い操作になることがあります。より強力なロールをバインドできるユーザーは、アクセスを拡大できる可能性があります。自分が持っていない権限を付与できるユーザーは、境界を越えられる可能性があります。管理者はこれらの動詞を制限し、ロール定義、バインディング、アドミッション制御を変更できるユーザーを調査する必要があります。

ワイルドカードを使うと、時間の経過とともに権限を予測しにくくなります。すべてのリソースまたはすべての動詞を対象とする項目は、ロールの承認時に存在しなかった将来の API まで対象にする可能性があります。明示的なリストを優先し、定期的に確認してください。組み込みロールは出発点として役立ちますが、そのルールを調べ、意図した業務に適したスコープかどうかを理解してください。`view`、`edit`、`admin`などの名前だけでは、機密リソースや権限昇格経路の確認に代わるものではありません。

## 実際の動作

監査チームは、影響を受けるID、操作、リソース、名前空間を記録します。まず RoleBinding と ClusterRoleBinding のサブジェクトを列挙し、次に各 roleRef をたどってルールを確認します。次のコマンドは、初期インベントリを作成します。外部IDプロバイダーのグループメンバーシップを自動的に説明するものではないため、チームは出力をプロバイダーのIDレコードと照合します。

```sh
kubectl get rolebindings,clusterrolebindings -A -o wide
kubectl get role,clusterrole -A
kubectl describe rolebinding deploy-bot -n staging
kubectl describe clusterrolebinding platform-operators
kubectl get clusterrole workload-maintainer -o yaml
```

`deploy-bot`が`staging`内の ServiceAccount であり、意図されたグループが`release-automation`だとします。`staging`内の RoleBinding は、ステージング環境で Deployment の更新権限を含む ClusterRole を付与する場合があります。さらに ClusterRoleBinding が`release-automation`をより広範なロールにバインドしていれば、そのグループのメンバーが本番環境にアクセスできる可能性があります。RoleBinding の名前だけでなく、ClusterRoleBinding のサブジェクトを調べてください。名前は説明用のラベルであり、境界を強制するものではありません。

次に、そのIDで代表的な操作をテストします。ServiceAccount の偽装では、完全な Kubernetes ユーザー名形式を使用し、テストを実行するオペレーターにそのIDを偽装する権限があることを確認してください。本番環境の更新アクセスに対する肯定的なチェックは、許可が存在することを確認しますが、どのバインディングが許可したかは特定しません。適用可能な許可をそれぞれたどり、どれを削除または限定すべきか判断します。

```sh
kubectl auth can-i update deployments -n production \
  --as=system:serviceaccount:staging:deploy-bot
kubectl auth can-i update deployments -n staging \
  --as=system:serviceaccount:staging:deploy-bot
kubectl auth can-i create rolebindings -n production \
  --as=system:serviceaccount:staging:deploy-bot
kubectl auth can-i get secrets -n production \
  --as=system:serviceaccount:staging:deploy-bot
```

観測された結果を意図したマトリックスと照合します。デプロイ用IDには、ステージング環境の Deployment を更新する権限が必要な場合がありますが、本番環境での権限、RoleBinding の作成権限、Secrets の読み取り権限は不要な場合があります。本番環境のテストが「はい」を返した場合は、直接的な許可とグループ経由で付与された許可をすべて調べます。1つの ClusterRoleBinding を削除すると他のチームにも影響することがあるため、変更前にすべてのサブジェクトと利用者を把握してください。その後、レビュー済みの変更を通じて、範囲を限定した名前空間の Role と RoleBinding を作成または調整します。

変更後は、肯定的なチェックと否定的なチェックの両方を繰り返します。また、ワークロードの所有者とともに、機密性の低い実際のワークフローもテストしてください。認可に成功しても、アドミッションポリシー、API 検証、コントローラーが操作を受け入れるとは限りません。後日の監査でチェックを再現できるよう、使用したID文字列、コマンド、コンテキスト、名前空間、結果を記録します。インベントリの取得やオブジェクトの変更を行う前に、アクティブな kubeconfig コンテキストを確認してください。正しいコマンドでも、誤ったクラスタに対して実行すると深刻な影響が生じる可能性があります。

### よくあるスコープの組み合わせを確認する

| 定義 | 割り当て | 名前空間スコープのルールが及ぶ範囲 |
|---|---|---|
| Role | RoleBinding | 1つの名前空間 |
| ClusterRole | RoleBinding | 1つの名前空間 |
| ClusterRole | ClusterRoleBinding | 名前空間をまたぐ |
| Role | ClusterRoleBinding | 無効な組み合わせ |

このマトリックスは名前空間スコープのルールに適用されます。ClusterRole にはクラスタスコープのリソースも含められます。ロールの名前から結果を推測しないでください。ルールとバインディングの種類を確認します。安定した監査を行うには、オブジェクトのスコープとサブジェクトのスコープの両方を含めます。グループには多数のユーザーが含まれることがありますが、ServiceAccount サブジェクトは名前空間とアカウント名に紐付いています。

:::warning よくある落とし穴
- **1つの RoleBinding だけを確認する。** RBAC の許可はバインディング間で累積するため、クラスタ全体と名前空間レベルの割り当ても含めて確認します。
- **ロール名がスコープを決めると思い込む。** 名前空間スコープのルールが適用される範囲は、バインディングの種類と名前空間によって決まります。
- **否定的なチェックを、すべてのIDに関する証拠として扱う。** 実際のリクエストで使用される正確なユーザー名またはグループをテストします。
- **ServiceAccount の間接利用を忘れる。** 誰がワークロードを作成できるか、またワークロードがどのアカウントを選択できるかを確認します。
- **影響分析をせず共有バインディングを削除する。** 再利用可能な許可を変更する前に、すべてのサブジェクトとワークロードの所有者を列挙します。
- **権限昇格につながる動詞を使える状態にしておく。** ロールやバインディングを作成または変更できるユーザーを、データアクセスと同じように慎重に確認します。
:::

:::exam-lens 試験のポイント
- サブジェクトから roleRef のルールとバインディングのスコープまで追跡する。
- RBAC 権限が累積する理由と、範囲を限定した許可では広範な許可を取り消せない理由を説明する。
- ClusterRole を参照する RoleBinding と ClusterRoleBinding を区別する。
- ワークロード権限とバインディング権限が、間接的な権限昇格経路になり得ることを認識する。
- 正確なIDと名前空間に対して、許可されるリクエストと拒否されるリクエストの両方を検証する。
:::

:::predict ステージングのRoleBindingでは`deploy-bot`を指定していますが、監査記録によると本番リクエストのIDは`system:serviceaccount:prod:deploy-bot`で、グループクレームには`release-operators`が含まれています。ClusterRoleBindingはそのグループにDeploymentの`update`を許可しています。本番アクセスの理由は何ですか？
ClusterRoleBindingは一致する`release-operators`グループに適用されるため、ステージングのRoleBindingは別個の本番権限付与を制限しません。認証されたグループを確認し、バインディング所有者に意図しないSubjectの削除または範囲縮小を依頼して、両方のNamespaceで実効アクセスを検証します。
:::

```oca-lab
{
  "id": "cks-l-012-admin-branch",
  "type": "branch",
  "title": "本番RBACの範囲を監査する",
  "prompt": "提示された管理上の証拠を使い、範囲が限定され、根拠を示せる判断を選んでください。",
  "start": "binding",
  "nodes": {
    "binding": {
      "prompt": "本番リクエストのIDにはrelease-operatorsが含まれ、このグループにDeploymentの更新を許可するClusterRoleBindingがあります。監査担当者はどうすべきですか？",
      "choices": [
        {
          "label": "すでにレビュー済みの唯一のバインドであるため、ステージングのRoleBindingを削除する。",
          "verdict": "avoid",
          "outcome": "本番の権限付与が残る",
          "explain": "証拠が示すのは別のクラスター全体に適用される権限付与です。ステージングアクセスを削除すると正当な作業を妨げる一方、本番の問題は解決しません。"
        },
        {
          "label": "バインドの所有者とグループメンバーを確認し、意図しない本番の対象を限定または削除してから、ステージングで許可、本番で拒否されることをテストする。",
          "next": "verify",
          "verdict": "best",
          "outcome": "実効権限に対処できる",
          "explain": "一致するグループとClusterRoleBindingが本番アクセスの理由です。意図した範囲と禁止する範囲の両方を検証します。"
        }
      ]
    },
    "verify": {
      "prompt": "変更後、ステージングで更新が成功し、本番で更新が拒否されました。監査記録には何を含めますか？",
      "choices": [
        {
          "label": "IDのクレーム、バインドの変更、許可と拒否の両方の認可結果を記録する。",
          "verdict": "best",
          "outcome": "境界を証拠で示せる",
          "explain": "記録によって、観測されたID、修正した権限付与、両方の範囲での結果を関連付けます。"
        },
        {
          "label": "本番のコマンドが1回失敗したことだけを記録する。",
          "verdict": "avoid",
          "outcome": "結果を再現できない",
          "explain": "1回の失敗だけではIDとリクエストの文脈が不足します。バインドと許可、拒否を確認したテストの証拠を残します。"
        }
      ]
    }
  }
}
```

## まとめ

- 実効 RBAC アクセスは、ユーザーとそのグループに適用されるすべての許可から成ります。
- バインディングの種類と名前空間が、名前空間スコープの権限が及ぶ範囲を定義します。
- ClusterRole のルールにはクラスタスコープのリソースを記述できます。バインディングがそれらのルールを割り当てます。
- ワークロードの作成とバインディングの管理は、間接的な権限昇格経路を生み出すことがあります。
- 認可チェックは特定のリクエストを検証しますが、許可の追跡によってその出所が明らかになります。
- 変更レビューでは、意図したアクセスと、閉じたままにすべき境界の両方をテストします。
