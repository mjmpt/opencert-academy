---
id: kcn-l-orch-2b
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-orch-2
lang: ja
title: PodのAdmission Policyと最小権限アクセス
summary: Pod Security Admissionを段階的に導入し、実際のワークロードに必要な範囲にRBACの権限付与を限定します。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/pod-security-admission/
  title: Pod Security Admission
  expect:
  - Pod Security Standards
  - enforce
  - warn
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/concepts/security/pod-security-standards/
  title: Pod Security Standards
  expect:
  - Privileged
  - Baseline
  - Restricted
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/reference/access-authn-authz/rbac/
  title: RBAC Authorization
  expect:
  - RoleBinding
  - ClusterRoleBinding
  - resourceNames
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
医療ネットワークが、ベンダー管理のレポート用ワークロードを共有クラスターに導入しようとしています。セキュリティレビューで、namespaceがhost networkingを使うPodを許可していることが分かりました。一方、ベンダーは設定を調べるためにクラスター全体の読み取りアクセスを求めています。プラットフォームチームは、Pod Security Admissionの導入モードを選び、API権限が本当に必要かを判断しなければなりません。
:::

## 知っておくべきこと

### Pod Security StandardsとAdmission

Pod Security Standardsは、Pod仕様に対する3つのポリシーレベルを定義します。Privilegedは意図的に制限がありません。Baselineは一般的なワークロードのパターンを許可しながら、既知の権限昇格を防ぎます。Restrictedは、現在のPodのセキュリティ強化に関するベストプラクティスを適用するため、より厳格な一連の制御を設けます。これらのレベルを使うことで、PodのフィールドごとにカスタムのAdmissionルールを作成せずに、一貫したポリシーを定められます。

Pod Security Admissionは、これらの基準を適用する組み込みのAdmission Controllerです。namespaceのラベルで、ポリシーレベルと適用モードを選択します。`enforce`モードは、選択されたポリシーに違反する新しいPodを拒否します。`audit`モードは監査コンテキストに違反を記録し、`warn`モードはAPIクライアントに警告を返します。チームがより厳格なポリシーへの移行を準備する間、3つのモードで異なるレベルを指定できます。

たとえば、チームは互換性を保てるレベルで`enforce`を維持しながら、目標とするレベルを`warn`と`audit`に設定できます。これにより、デプロイをすぐにブロックせずに、変更が必要なワークロードを把握できます。警告を確認してマニフェストを修正した後、チームは強制レベルを引き上げられます。これは段階的な移行であり、最終的なポリシーを免除する方法ではありません。namespaceのラベルが変更されても、既存のPodがその変更だけを理由に遡及的に退避されることはありません。ポリシーは、該当するAdmissionリクエストに対して評価されます。ワークロードコントローラーが後からPodを置き換える場合があるため、ラベルを変更する前にコントローラーのテンプレートを確認してください。

ポリシーのバージョンラベルを設定すると、動作をKubernetesのマイナーバージョンに固定できます。固定することで、クラスターのアップグレード時にnamespaceへ適用される基準が意図せず変わるのを防げます。バージョンを固定するか、クラスターのバージョンに追従するかをチームで明示的に選び、代表的なワークロードに対して選択したポリシーをテストしてください。クラスターでAdmission Controllerが有効になっている必要があります。コントロールプレーンの構成は、ディストリビューションやマネージドサービスによって異なる場合があります。

### RBACは実際のAPIワークフローに合わせる

ベンダーが求める広範な読み取りアクセスを、API操作に置き換えて検討する必要があります。アプリケーションがマウントされた自身の設定を読み取り、外部エンドポイントにデータを送信するだけであれば、Kubernetes APIの権限は不要な場合があります。運用ツールが1つのConfigMapを読む必要があるなら、namespace内のRoleで必要なverbとresourceだけを許可できます。クライアントライブラリがAPIを検出できるという理由だけで、すべてのオブジェクトへのアクセスを許可しないでください。

Roleはnamespace内の権限を付与できます。ClusterRoleは、クラスター全体を対象とする権限を付与するか、namespace内の権限付与に再利用できます。権限が適用される範囲はBindingで決まります。あるnamespace内のRoleBindingでは、ClusterRoleを参照しても権限はそのnamespace内に限定されます。ClusterRoleBindingは、参照先のClusterRoleをsubjectにクラスター全体で適用します。これは管理作業でよく出る重要な違いです。Roleの定義とBindingの適用範囲は別々に決めます。

RBACの権限は加算されます。Kubernetes RBACには、別のBindingによる権限付与を取り消すdenyルールがありません。有効なアクセスを把握するには、そのidentityと所属グループに適用されるすべてのBindingを確認してください。ServiceAccountのsubjectには、namespaceと名前が含まれます。ユーザーやグループの文字列はAuthenticatorから渡されるため、Bindingを作成する前に正確な形式を確認してください。

一部の操作では、resource名を限定することで、さらに公開範囲を縮小できます。`resourceNames`の制限により、名前を指定したオブジェクトへのリクエストに絞れますが、すべてのverbやリクエスト形式に対応するわけではありません。特に、listとwatchのリクエストをresource名で制限するには、一致するfield selectorを含める必要があります。実際のクライアントリクエストとの互換性を確認せずにルールを流用しないでください。`kubectl auth can-i`で権限をテストし、可能であれば本番環境以外のidentityでも確認してください。

### Podのフィールドと多層防御

Restrictedのワークロードでは、明示的なsecurity contextが必要になることがよくあります。ポリシーのバージョンによって、関連するフィールドには、root以外のユーザーとして実行すること、Linux capabilitiesを削除すること、権限昇格を無効にすること、許可されたseccomp profileを使うこと、volumeやhost namespaceの使用を制限することなどが含まれます。具体的な要件は、選択された基準のバージョンで定義されます。コンテナーイメージ自体が安全でも、必須フィールドが欠けていると、ワークロードがAdmissionで拒否されることがあります。

security contextの設定は、Podまたはコンテナーのスコープで行います。APIフィールドの仕様に従い、コンテナー単位の値がPodレベルの値を上書きする場合や補完する場合があるため、正しいレベルにフィールドを設定してください。ローカルのスキーマや別のマイナーバージョンが同じだと仮定せず、対象クラスターに対してマニフェストを検証してください。Restrictedポリシーは、Admissionの障壁であると同時に、ワークロード作成者が守るべき互換性の基準です。

Admissionポリシーは、運用上の制御に取って代わるものではありません。namespaceのResourceQuotaは、リソース消費の合計を制限します。NetworkPolicyは、ネットワーク実装が強制に対応している場合に、対象となるトラフィックを制御します。イメージのスキャンと署名検証は、サプライチェーンのリスクに対処します。RBACは、Kubernetes APIへのリクエストを制御します。それぞれの制御は、個別の脅威と障害の種類に応じて選択してください。

## 実際の動作

プラットフォームチームは、対象のプロファイルをwarnモードにしてベンダーのデプロイを確認します。ワークロードはhost networkingを要求し、rootとして実行されるため、ベンダーとともにこれらの設定を検討します。チームはhost networkingを削除し、イメージを修正してroot以外のUIDで実行できるようにし、アプリケーションがAPIリクエストを行うか確認します。APIリクエストは行いません。そのため、アプリケーションに追加のRBAC権限は付与しません。

namespaceの構成で、ポリシーの段階的な導入を表現できます。レベルとバージョンの値は、クラスターで適用するポリシーと、サポート対象のマイナーバージョンに合わせてください。

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: vendor-reports
  labels:
    pod-security.kubernetes.io/enforce: baseline
    pod-security.kubernetes.io/enforce-version: v1.35
    pod-security.kubernetes.io/audit: restricted
    pod-security.kubernetes.io/audit-version: v1.35
    pod-security.kubernetes.io/warn: restricted
    pod-security.kubernetes.io/warn-version: v1.35
```

この構成ではBaselineを強制しながら、Restrictedへの違反を報告します。運用担当者は警告と監査の結果を確認し、アプリケーションの担当者が問題を修正した後にRestrictedを強制するため、別途変更を計画します。`v1.35`への固定が適切なのは、クラスターのチームがそのバージョンをポリシーとして選択し、サポートしている場合に限られます。別のクラスターにそのままコピーしないでください。

1つの指定されたConfigMapを本当に必要とするAPIクライアントには、対象namespaceで必要最小限の権限を定義し、そのクライアントidentityだけにBindingします。この例では指定されたオブジェクトの読み取りを許可しますが、すべてのSecretの一覧表示やワークロードの変更は許可しません。

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: report-config-reader
  namespace: vendor-reports
rules:
- apiGroups: [""]
  resources: ["configmaps"]
  resourceNames: ["report-settings"]
  verbs: ["get"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: report-config-reader
  namespace: vendor-reports
subjects:
- kind: ServiceAccount
  name: report-agent
  namespace: vendor-reports
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: report-config-reader
```

レビュアーはidentityと、隣接する操作が拒否されることの両方を確認します。次の認可チェックは異なる問いに答えるため、意図せず広範な権限が付与されていないかを検出するのに役立ちます。

```bash
kubectl auth can-i get configmap/report-settings -n vendor-reports --as=system:serviceaccount:vendor-reports:report-agent
kubectl auth can-i list configmaps -n vendor-reports --as=system:serviceaccount:vendor-reports:report-agent
kubectl auth can-i get secrets -n vendor-reports --as=system:serviceaccount:vendor-reports:report-agent
kubectl get rolebinding -n vendor-reports
kubectl get namespace vendor-reports --show-labels
```

`can-i`チェックが成功しても、プロセスが安全であることや、PodがAdmissionで受け入れられることの証明にはなりません。評価対象のidentityとリクエストに対する認可の可否だけを示します。デプロイレビューでは、Podのsecurity context、namespaceのラベル、イメージの動作、ネットワーク要件を別途確認します。リリースチケットには、適用するポリシーレベル、警告の内容、権限テストの結果を記録します。

## 比較

| 選択肢 | 結果 | 適切な用途 |
|---|---|---|
| `enforce` | ポリシーに違反するPodリクエストを拒否する | ワークロードとの互換性を確認した後にポリシーを適用する |
| `audit` | 監査処理のためにポリシー違反を記録する | 導入中に不足箇所を把握し、証跡を保持する |
| `warn` | APIクライアントに違反を返す | ワークロード作成者にすぐフィードバックを提供する |
| RoleとRoleBinding | namespace内の権限付与 | 1つのnamespace内で、アプリケーションに限定的な操作を許可する |
| ClusterRoleとRoleBinding | 再利用可能な権限定義で、適用範囲はnamespace内に限定される | 選択したnamespaceに共通のnamespace内ルールを適用する |
| ClusterRoleBinding | クラスター全体に及ぶ権限付与 | subjectが本当にクラスター全体の権限を必要とする場合に限り使用する |

:::warning よくある落とし穴
- **ワークロードを把握せずにRestrictedへ直接切り替える。** 監査と警告の結果を確認し、テンプレートを修正してから、意図的に強制してください。
- **auditやwarnがリクエストを拒否すると考える。** ポリシーに違反するPodリクエストを拒否するのは、enforceモードだけです。
- **ClusterRoleはどの使い方でも自動的にクラスター全体に適用されると考える。** RoleBindingを使えば、権限を1つのnamespaceに限定できます。
- **namespace内のアプリケーション要件にClusterRoleBindingを使う。** ワークフローに適した、最も狭いBindingの適用範囲を選んでください。
- **ライブラリがAPIの検出に対応しているという理由でAPIアクセスを付与する。** アプリケーションが実際にどの呼び出しを行うか確認してください。
- **listやwatchの動作をテストせずに`resourceNames`ルールをコピーする。** 名前による制限は、対応するverbとリクエストのselectorに依存します。
:::

:::exam-lens 試験のポイント
- Privileged、Baseline、Restrictedの違いを概要レベルで比較する。
- namespaceの`enforce`、`audit`、`warn`ラベルの効果を特定する。
- RoleBindingが、参照するClusterRoleの適用範囲にどう影響するか説明する。
- 最小権限を実現するRBACリソース、verb、subject、Bindingの適用範囲を選ぶ。
- PodのAdmission、API認可、ネットワークの強制が、それぞれ異なる問題に対処することを理解する。
:::

:::predict hostPath mountを含むため、deployment requestがPod Security Admissionのenforcementメッセージで拒否されました。同じServiceAccountにはnamespace内でPodを作成する権限があり、そのRoleBindingにはnamespace labelを更新する権限がありません。どの制御がリクエストを拒否しましたか。また、是正策を決める際にどの証拠を確認すべきですか？
namespaceのenforcement profileが要求されたフィールドを許可しないため、admission時にPod Security AdmissionがPodを拒否しました。RBACはcreateリクエストがadmissionへ進むことを許可していました。承認済みのvolumeをワークロードで使えるか、namespace policyがどう設定されているかを確認してから、管理されたprofile変更を検討します。RBAC権限を追加してもPod security違反は解決しません。
:::

## まとめ

- Pod Security Admissionは、Admission時に選択されたPod Security Standardsを適用します。
- 強制モードは違反を拒否し、auditは記録し、warnは報告します。
- ポリシーを段階的に導入すると、強制の変更前に互換性の問題を把握できます。
- ClusterRoleを参照する場合でも、RBAC権限の適用範囲はBindingによって決まります。
- 権限変更を承認する前に、対象identityと、隣接する拒否対象の操作をテストしてください。
