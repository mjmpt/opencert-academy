---
id: kcn-l-orch-2
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-orch-2
lang: ja
title: Kubernetesのアイデンティティとワークロードのセキュリティ
summary: APIアイデンティティ、RBAC権限、Podのアドミッションポリシー、Secretの保護を分けて考えます。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/overview/
  title: Kubernetes Security Overview
  expect:
  - Authentication
  - Authorization
  - Pod Security Standards
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/concepts/security/rbac-good-practices/
  title: RBAC good practices
  expect:
  - least privilege
  - RoleBindings
  - ServiceAccounts
  checked: '2026-12-12'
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
ある地域小売業者が、決済照合サービス用の新しいnamespaceを準備しています。デプロイチームは、ServiceAccountトークン、Secretsへの広範なアクセス権、そして現在のポリシーではイメージの初期化手順が失敗することを理由に、privileged Podを求めています。プラットフォーム運用者は、それぞれの要求をどのKubernetesセキュリティ制御が扱うのかを特定し、リリース時間枠の前に、範囲を絞って検証可能な変更を提案する必要があります。
:::

## 知っておくべきこと

### アイデンティティ、認証、認可

Kubernetesでは、アイデンティティを証明することと、そのアイデンティティに何が許可されているかを判断することが分かれています。認証は、APIサーバーに提示された認証情報から人間またはワークロードを識別します。認可は、設定されたポリシーに照らしてリクエストを評価します。認証に成功したユーザーでも、適用されるポリシーがそのリソースに対する操作を許可しなければ、Forbidden応答を受け取ることがあります。この違いを理解すると、最初から広範な権限を付与せずに、アクセスの問題を調査できます。

KubernetesのAPIには、汎用的なユーザーオブジェクトが定義されていません。人間のアイデンティティは、通常、外部のアイデンティティプロバイダーや証明書の設定によって提供されます。ワークロードは、クラスター内のアイデンティティとしてServiceAccountを使用します。PodはServiceAccountを使ってAPIリクエストを行えますが、アイデンティティを割り当てただけでは有用な権限は付与されません。認可は、そのアイデンティティに適用されるRoleやbindingによって決まります。

RBACでは、RoleとClusterRoleで許可する操作を定義し、RoleBindingとClusterRoleBindingで対象と権限を結び付けます。Roleはnamespace単位です。ClusterRoleは、クラスター全体の権限、またはnamespace単位のRoleBindingを通じて再利用できる権限を定義できます。ClusterRoleを参照する場合も、RoleBindingが付与する権限は、そのRoleBindingのnamespace内に限られます。ClusterRoleBindingは、参照する権限をクラスター全体に付与します。そのため、bindingのスコープはRoleの名前と同じくらい重要です。

RBACルールでは通常、APIグループ、リソース、verbを指定します。たとえば、`get`、`list`、`watch`は読み取り操作であり、`create`、`update`、`patch`、`delete`は状態を変更できます。特定のリソースとverbの指定で足りる場合は、ワイルドカードを避けてください。Podに対する`get`を許可するルールがあっても、Secretオブジェクトの読み取りが自動的に許可されるわけではありません。ただし、ユーザーがSecretをmountするPodを作成できる場合、Podの作成を通じて間接的にSecretが露出する可能性があります。APIへの直接呼び出しだけでなく、実際のワークフロー全体を確認してください。

### ワークロードのアイデンティティとServiceAccountトークン

Podは、Pod仕様で指定されたServiceAccountを使用します。アカウントが指定されていない場合、Kubernetesはそのnamespaceの`default` ServiceAccountを割り当てます。このデフォルトのアイデンティティは、Kubernetes APIを呼び出さないワークロードに便利です。権限を追加して共有アプリケーション用のアイデンティティとして使うべきではありません。namespace内の無関係なPodにも継承される可能性があるためです。

最近のKubernetesでは、短期間有効な投影型ServiceAccountトークンをPodに提供できます。これらのトークンはaudienceに紐付けられ、kubeletによってローテーションされます。Podの投影トークンボリュームは、手動で作成する有効期間の長いSecretベースのトークンとは別のものです。APIアクセスが不要なワークロードでは、ServiceAccountまたはPodに`automountServiceAccountToken: false`を設定して、自動マウントを無効にしてください。ワークロードにAPIアクセスが必要な場合は、専用のServiceAccountを用意し、スコープを絞ったRBACを設定してから、実際のリクエストを確認してください。

トークンは認証情報であり、認可ポリシーではありません。トークンをマニフェストやチケットにコピーすると、認証情報が露出するリスクが生じます。また、不足しているRoleBindingの解決にもなりません。トークンの内容を保護し、ログへの出力を避け、可能であればプラットフォームがサポートするアイデンティティ連携を使用してください。ServiceAccountに一致する権限がなければ、トークンが有効でもAPIリクエストは失敗します。

### アドミッションとPodのセキュリティ

認証と認可の後、アドミッション制御がAPIリクエストを受け入れるか判断します。アドミッションコントローラーは、オブジェクトを検証または変更できます。Pod Security Admissionは、namespaceレベルでラベルを使い、Pod Security Standardsを適用、監査、警告します。この標準にはBaselineとRestrictedのプロファイルがあり、制限を設けないPrivilegedも定義されています。これらのプロファイルは、権限昇格、host namespace、capability、ボリュームの種類など、Podのセキュリティ設定を対象とします。

enforcementは、違反するPodリクエストを拒否します。auditは違反を記録し、warnはリクエストを拒否せずにAPIクライアントへ通知します。チームはまずauditとwarningのラベルを使って互換性のないワークロードを調べ、修正後にnamespaceをenforcementへ移行できます。ラベルにはポリシーレベルとバージョンが含まれるため、バージョンを固定すると、Kubernetesのアップグレード間でポリシーの動作を予測しやすくなります。展開を計画する前に、クラスターのバージョンとサポートされるアドミッション設定を確認してください。

Pod Security Admissionは、ネットワークポリシー、イメージの信頼性を判定するシステム、ランタイム脅威検出器の代わりにはなりません。Podのセキュリティコンテキストや関連フィールドに基づいて、アドミッションを制御します。NetworkPolicyは、ネットワークプラグインが対応している場合に、選択したネットワークフローを制御します。イメージの来歴や脆弱性に関するポリシーには、別のアドミッション連携が必要になることがあります。セキュリティは複数の層で構成され、それぞれの仕組みが異なる問いに答えます。

### Secretsとnamespaceの境界

KubernetesのSecretオブジェクトは、パスワード、トークン、キーなどの値を保持します。マニフェスト内のBase64エンコードは暗号化ではありません。SecretsへのアクセスはRBACで制限し、クラスター運用者はバックエンドのデータストアに対する保存時暗号化を検討してください。シェルの履歴、課題のコメント、整形済みの診断出力にSecretの値を含めないでください。namespaceはポリシーの適用範囲として役立ちますが、それだけで、権限を持つクラスターレベルの主体が複数のnamespaceにまたがってオブジェクトを読み取ることを防ぐわけではありません。

アクセス経路を慎重に確認してください。namespace内でPodを作成できるユーザーは、API経由では直接読み取れないSecretをPodに使用させることができる場合があります。RoleBindingを作成または変更できるユーザーは、RBACの権限昇格チェックと既存の権限によっては、追加の権限を付与できる可能性があります。デプロイのワークフローに必要な操作だけを許可し、想定するアイデンティティを使って検証してください。

## 実際の動作

運用者はまず、ロールアウトをアイデンティティとアドミッションの問題に分けて考えます。アプリケーションは外部の決済エンドポイントのみを呼び出すため、Kubernetes APIを呼び出す理由はありません。PodではServiceAccountトークンをmountせずに済みます。次にチームは既存のbindingを調べ、Podがnamespaceの現在のPod Security Admissionポリシーに違反するか確認します。

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: reconciler
  namespace: payments
  automountServiceAccountToken: false
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: reconciliation-worker
  namespace: payments
spec:
  replicas: 2
  selector:
    matchLabels:
      app: reconciliation-worker
  template:
    metadata:
      labels:
        app: reconciliation-worker
    spec:
      serviceAccountName: reconciler
       automountServiceAccountToken: false
      containers:
      - name: worker
        image: registry.example.invalid/payments/worker:v4
        securityContext:
          allowPrivilegeEscalation: false
          runAsNonRoot: true
          capabilities:
            drop: ["ALL"]
```

このマニフェストは説明用です。本番環境では、組織で実際に使用しているレジストリを使い、イメージが非rootユーザーに対応していることを確認してください。有効なYAMLでは、ServiceAccountフィールドはmetadataと同じ階層に揃えます。変更を適用する前に、対象クラスターに対してスキーマ検証を実行してください。Podレベルのトークン設定により、このワークロードの意図が明確になります。将来の機能でKubernetes APIへのアクセスが必要になった場合は、namespace全体で共有するdefaultのアイデンティティを再利用せず、別のワークロードアイデンティティを作成して、必要最小限の権限を付与してください。

読み取り専用コマンドを使うと、ポリシーと有効なbindingを調査できます。意図したクラスターを対象とするcontextを使い、調査中にSecretのデータを取得しないでください。

```bash
kubectl config current-context
kubectl get namespace payments --show-labels
kubectl get serviceaccount reconciler -n payments -o yaml
kubectl get role,rolebinding -n payments
kubectl get clusterrole,clusterrolebinding
kubectl auth can-i get secrets -n payments --as=system:serviceaccount:payments:reconciler
kubectl auth can-i create pods -n payments --as=system:serviceaccount:payments:reconciler
```

`kubectl auth can-i`は、指定されたアイデンティティについて認可の可否を確認します。アドミッションポリシー、ランタイムの動作、アプリケーションから外部エンドポイントへの到達性は検証しません。Pod Security Admissionの検出内容について、auditとwarningの出力を確認してください。Podのセキュリティコンテキストを調べ、管理された環境で代表的なデプロイを試してください。初期化の問題について、必要なカーネル操作やデバイス操作を特定せずに`privileged: true`を設定して解決しないでください。

チームは、ワーカーがKubernetes APIを呼び出していない一方、失敗するinitコンテナーがroot所有のパスへ書き込もうとしていることを突き止めます。修正方法は、イメージ内の書き込み可能なディレクトリを直し、対応する非rootユーザーで実行することです。運用者はnamespaceポリシーを維持したままマニフェストを検証し、ロールアウトの状況を監視して、アドミッションの結果を変更チケットに記録します。これにより、パッケージの不具合が恒久的なクラスター権限へと変わるのを防げます。

## 比較

| 制御 | 主に答える問い | スコープまたは効果 | 確認例 |
|---|---|---|---|
| 認証 | APIリクエストを行っているのは誰か | リクエストのアイデンティティ | 呼び出し元は想定したユーザーまたはServiceAccountか |
| RBAC認可 | このアイデンティティはAPI操作を実行できるか | リソース、verb、bindingのスコープ | reconcilerは必要なオブジェクトだけを一覧表示できるか |
| Pod Security Admission | このPod仕様をクラスターに受け入れてよいか | namespaceポリシーのラベルとPodフィールド | Podはprivilegedモードやhost namespaceを要求しているか |
| NetworkPolicy | 選択したネットワーク接続のうち、どれを許可するか | Podのトラフィック。プラグインの対応状況に依存 | ワーカーは必要なサービスだけに接続できるか |
| Secretの保護 | 機密設定を取得できるのは誰か | Secret APIへのアクセスとストレージ保護 | アクセス、暗号化、露出経路が制御されているか |

:::warning よくある落とし穴
- **有効なトークンを権限とみなす。** 認証はアイデンティティを確立し、API操作を許可するかどうかはRBACが決めます。
- **default ServiceAccountに権限を追加する。** 専用のアカウントを使い、無関係なワークロードがアプリケーションのアクセス権を継承しないようにしてください。
- **namespaceを完全なセキュリティ境界だと思い込む。** クラスター範囲のbinding、ネットワーク制御、間接的なアクセス経路を確認してください。
- **Pod Security Admissionをランタイム保護と混同する。** アドミッションはオブジェクトのリクエストを評価しますが、その後のあらゆる動作を検出するわけではありません。
- **Base64エンコードを暗号化と呼ぶ。** Secretへのアクセスを保護し、必要に応じてストレージ暗号化を設定してください。
- **原因が不明なエラーをprivilegedモードで回避する。** 必要なcapabilityやファイルシステム要件を特定し、必要な権限だけを付与してください。
:::

:::exam-lens 試験のポイント
- リクエストの流れにおける認証、認可、アドミッション制御の違いを説明する。
- Role、ClusterRole、それぞれのbindingでスコープがどう異なるか説明する。
- ワークロードに専用ServiceAccountと最小限のRBACを設定すべき理由を理解する。
- Pod Security Admissionのプロファイルとnamespaceラベルの目的を特定する。
- Secretの取り扱いとネットワーク制御を、RBAC権限と区別する。
:::

```oca-lab
{
  "id": "kcna-orch-2-payment-identity-admission",
  "type": "branch",
  "title": "決済ワークロードのアイデンティティとアドミッションを分ける",
  "start": "token",
  "nodes": {
    "token": {
      "prompt": "決済プロセスが呼び出すのは外部エンドポイントだけです。Podにはトークンが自動マウントされており、Forbiddenを受けたチームはSecretの一覧表示権限を求めています。最初に行う限定的な修正は何ですか？",
      "choices": [
        {
          "label": "default ServiceAccountをクラスター全体のSecret読み取りロールにバインドする",
          "verdict": "avoid",
          "outcome": "無関係なPodがSecretオブジェクトへの広範なアクセス権を継承する可能性があります。",
          "explain": "Forbidden応答は、外部決済呼び出しにSecretアクセスが必要である証拠ではありません。"
        },
        {
          "label": "このPodでServiceAccountトークンの自動マウントを無効にし、外部への呼び出しを確認する",
          "verdict": "best",
          "next": "admission",
          "outcome": "未使用のAPI認証情報を取り除きながら、実際のアプリケーション経路を検証できます。",
          "explain": "このワークロードはKubernetes APIを必要としません。Forbiddenは認可を示しますが、Secretへのアクセス権を付与すると不要な特権が増えます。"
        }
      ]
    },
    "admission": {
      "prompt": "トークンのマウントを無効にした後も、新しいPod仕様がprivilegedモードを要求し、namespaceのenforcementに拒否されるため起動に失敗します。リリース担当者はどうすべきですか？",
      "choices": [
        {
          "label": "初期化でprivilegeが要求される理由を調べ、可能なら承認済みの非privileged構成を使う",
          "verdict": "best",
          "outcome": "namespaceのenforcementを維持したまま、拒否されたPodフィールドに対処できます。",
          "explain": "ここではadmission policyが障害要因です。RBACの変更では禁止されたPod仕様を受け入れ可能にできません。"
        },
        {
          "label": "RoleBindingを変更してdeploymentチームに追加のverbを許可する",
          "verdict": "avoid",
          "outcome": "Pod仕様は引き続きadmissionで拒否されます。",
          "explain": "オブジェクトを送信する認可と、そのオブジェクトに対するadmission検証は別の制御です。"
        }
      ]
    }
  }
}
```

:::predict 決済Podには有効なprojected ServiceAccount tokenが届いていますが、Secretを一覧表示するAPIリクエストはForbiddenになります。このPodは決済エンドポイントのためにKubernetes APIを使う必要がなく、namespaceには要求されたprivileged設定に対するPod Security Admissionのwarningがあります。認証、RBAC、admissionを混同せず、ワークロードの実際の要件に対処する直近のセキュリティ変更は何ですか？
このワークロードでは`automountServiceAccountToken: false`を設定し、イメージ初期化の失敗を別途確認したうえで、不要なprivileged要求を取り除きます。有効なtokenでForbiddenになることは認可がないことを示しますが、このワークロードにAPI利用の目的はありません。無関係なadmissionまたは起動の問題を解決するためにSecretアクセス権を付与してはいけません。
:::

## まとめ

- 認証は呼び出し元を識別し、認可は実行できるAPI操作を決定します。
- RoleBindingは参照先のRoleを自分のnamespace内に限定し、ClusterRoleBindingはクラスター全体のスコープを付与します。
- APIを呼び出さないワークロードに、ServiceAccountトークンの自動マウントは必要ありません。
- Pod Security Admissionは、namespaceポリシーを使ってアドミッション時にPod仕様を評価します。
- Secretのエンコードは暗号化ではなく、namespace名だけでは分離が保証されません。
