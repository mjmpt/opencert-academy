---
id: cka-l-1.1
exam: cka
lang: ja
title: "RBAC: Role、roleの付与設定、最小権限"
summary: "Role、ClusterRole、RoleBinding、ClusterRoleBindingを使って、role based access controlを管理します。"
---

## シナリオ

プラットフォームチームは作業を止めないため、すべての開発者にcluster-adminを付与しています。1か月後、CI service accountが本番namespaceを削除しました。全員に同じ権限があったため、誰が実行したのか特定できません。管理者はroleを使ってアクセスを再構築します。delivery teamにはnamespace内の狭い範囲のRoleを使い、cluster全体の権限が本当に必要な場合だけClusterRoleを使い、付与設定には対象を明示します。以後のコンポーネントは、識別情報を場当たり的に追加するのではなく、設計することを前提とします。そのためRBACはカリキュラムの出発点です。

## 押さえておく知識

### Roleはスコープ内のリソースに操作を許可する

Roleは、get、list、watch、create、update、deleteなどの操作を、pod、deployment、configmapなどのリソースに許可する規則の集合です。Roleは単一namespaceに属し、そのnamespace内だけで有効です。ClusterRoleはcluster全体の対応物です。全namespaceのnamespaced リソースや、node、persistent volumeなどのcluster全体のリソースを対象にできます。規則にはresourceNamesで対象objectを限定したり、apiGroupsでAPI groupを指定したり、nonResourceURLsでpathを対象にしたりできます。権限は操作単位です。listとwatchはread権限ですが、secretへのgetと同様に情報を外部へ漏らす可能性があります。最小権限の設計ではこの点を考慮します。

規則の範囲はnamespaceの必要性に合わせます。ClusterRoleは意図的な権限拡大です。便利だからという理由で既定にしません。

### roleの付与設定は対象とroleを結び付ける

RoleBindingは、user、group、service accountなどの対象に、RoleまたはClusterRoleを単一namespace内で付与します。ClusterRoleBindingはClusterRoleをcluster全体に付与します。対象には個人user、識別情報 providerが設定したgroup、ワークロード用service accountがあります。誰が何を実行できるかは付与設定を読めば確認できます。結果から推測する必要はありません。事例のCI事故は、広く共有された対象に強いClusterRoleを与える付与設定が原因でした。その付与設定を削除し、pipeline用のnamespace Roleを発行するのが修正パターンです。各権限付与の有効性は、kubectl auth can-iで対象を指定して検証します。

権限付与の意図だけで判断せず、対象としてkubectl auth can-iを実行して確認します。YAMLに書いた内容がそのまま有効権限になるとは限りません。

### Service accountはワークロードの識別情報である

Podは既定で、namespace内のdefaultというservice account 識別情報を使います。service accountへの付与設定により、ワークロードにはcontrollerが必要とするAPIアクセスだけを付与できます。権限過多のワークロード 識別情報はclusterのリスクになります。podが侵害されると、その権限も引き継がれるためです。deploymentごとに専用service accountを作り、狭いRoleを付与設定すれば、実行時にも最小権限を守れます。platformが明示的に付与する基本的な読み取り専用権限を除き、default service accountには付与設定をほとんど付けない設計にします。試験のtaskでは名前を指定したservice accountに対するcan-iの結果が問われるため、YAMLの量より対象の指定が重要です。

ワークロードごとにservice accountを分け、必要な範囲だけ付与設定します。default accountは意図的にほぼ権限を持たせません。

### Aggregationと既定roleは監査する

cluster-admin、admin、edit、viewなどの組み込みClusterRoleには、既知の範囲があります。view roleはnamespaced リソースを読み取り専用で参照できますが、広いread権限はtopologyを漏らす場合があります。secretの読み取りが規則で制限されていても、情報の露出には注意が必要です。Aggregated ClusterRoleはlabelを手掛かりに他のroleから規則を集約します。platform運用担当者が慎重に扱う仕組みです。監査では付与設定を一覧し、verb: *やresource: *のようなワイルドカードを調べ、それぞれの必要性を確認します。事例では、すべての権限付与に業務上の理由を付けた付与設定一覧を作ります。

ワイルドカード権限は、理由が確認できるまで監査所見として扱います。理由を添えて付与設定を一覧化します。

検証では、実行したapplyを覚えておくのではなく、別のcommandでclusterの状態を読み返します。cluster-admin共有の再構築では、kubectl getとkubectl describeでobjectを確認し、採点対象のfieldを見ます。たとえばimage、replica数、ready数、endpoint、付与設定、conditionです。APIが受け付けた時点で完了とせず、rolloutとreadinessが落ち着くまで確認します。controllerは非同期にreconcileするためです。試験の採点もready stateを待ちます。関連objectも確認します。誤ったselectorのService、違うPVにboundされたPVC、意図しないpodを選ぶNetworkPolicyは、applyに成功しても動作しません。performance examではcontrollerから見えるstateと修正後の挙動が証拠になります。ticketにはtimestamp付きの正確なkubectl出力を記録します。

cluster-admin共有の修正は、単一commandではなく収束の問題として扱います。API serverがmanifestを受け付けても、それは開始の合図です。controller、kubelet、cloud integrationがそれぞれreconciliationを行って初めて、望ましいstateが観測可能な挙動になります。objectの種類に応じて、別の情報源でも検証します。DeploymentはReplicaSet数とrollout statusで確認します。ServiceはService YAMLだけでなく、DNS応答とEndpointSliceで確認します。storage claimはBound statusと、その後のpod mount成功を確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。情報源が食い違う場合は、設定上の意図よりcontrollerが示す実行時stateを優先します。誤った情報を供給している層で修正します。ticketにはtimestamp付きのcommand出力を記録し、説明なしで同僚が検証を再現できることを確認してから完了にします。この手順なら、偶然成功したapplyを根拠のある作業に変えられます。時間制限のあるperformance examでも、収束していないtaskを残したまま次へ進む失点を防げます。時間が足りない場合は、まず短時間でできる読み取り専用の確認を行い、証拠を残します。その後、時間が許す範囲で収束状況を長めに監視します。

## 実践手順

最小権限のRoleと付与設定を使って、developerとCIのアクセスを再構築します。

1. 既存の付与設定を一覧し、ワイルドカードや、共有対象に対するcluster-admin 権限付与を特定します。
2. delivery team向けに、podとdeploymentの必要な操作だけを持つnamespace Roleを作成します。
3. developer groupと専用CI service accountを明示してRoleを付与設定します。
4. 広範なClusterRoleBindingを削除し、対象ごとにcan-iの結果を確認します。
5. 通常のdelivery 操作は許可され、許可していないdeleteは拒否されることをcan-iで確認します。

```bash
kubectl get rolebindings,clusterrolebindings -A | head -30
kubectl auth can-i delete pods --as=developer-alice -n team-a
kubectl auth can-i delete namespace --as=developer-alice
cat role-team.yaml
kubectl apply -f role-team.yaml
kubectl get role,rolebinding -n team-a
```


監査はYAML上の意図ではなく、can-iで有効権限を調べるところから始めます。aggregationや継承によって、想定外の権限付与が生じることがあるためです。置き換えるRoleはnamespace内のdelivery 操作に限定し、CI service accountを含む対象を明示します。許可される操作と拒否される権限拡大の両方を確認します。

| Object | 範囲 | 代表的な用途 |
|---|---|---|
| Role | 単一namespace | teamのdelivery 操作 |
| ClusterRole | cluster全体のpattern | platform staffによるnodeとPVの管理 |
| RoleBinding | 単一namespace | namespaceごとにRoleまたはClusterRoleを付与 |
| ClusterRoleBinding | cluster全体 | 監査済みのcluster全体の 権限付与のみ |

## よくある落とし穴

- **全員にcluster-adminを付与する。** 当面は便利でも、後から事故を調査できません。namespaceの必要性に合わせて範囲を限定します。
- **強いroleをdefault service accountに付与設定する。** その権限をすべてのpodが引き継ぎます。専用accountに必要な権限だけ付与します。
- **理由なくワイルドカード権限を使う。** *は将来追加されるリソースを含め、すべてを許可します。操作を明示します。
- **有効権限を調べずYAMLを信頼する。** aggregationや継承による差に注意します。対象ごとにauth can-iを実行します。
- **read権限の機密性を見落とす。** secretへのgetやlistは情報漏えいにつながります。read 操作も最小権限の対象です。

## 試験のポイント

- 範囲、操作、リソースを指定してRoleとClusterRoleを作成する。
- service accountを含む対象を明示し、追跡可能な付与設定を作る。
- kubectl auth can-iで有効権限を確認する。
- ワイルドカード 権限付与と組み込みroleの前提を監査する。

## まとめ

- cluster-adminを共有した事例の再構築では、変更前に現在のclusterの状態を読み取ります。
- **Roleはスコープ内のリソースに操作を許可する。** Roleはpod、deployment、configmapなどにget、list、watch、create、update、deleteを許可する規則の集合です。
- **roleの付与設定は対象とroleを結び付ける。** RoleBindingはuser、group、service accountなどに、単一namespace内でRoleまたはClusterRoleを付与します。
- **Service accountはワークロードの識別情報である。** Podは既定でnamespace内のdefault service account 識別情報を使います。
- **Aggregationと既定roleは監査する。** cluster-admin、admin、edit、viewなどの組み込みClusterRoleには既知の範囲があります。
- applyの成功だけではなく、describe出力やready数でcontrollerから見えるstateを証明します。
