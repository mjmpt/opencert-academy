---
id: cka-l-1.6
exam: cka
lang: ja
title: "CustomResourceDefinitionでAPIを拡張する"
summary: "CustomResourceDefinitionでcustom resourceを宣言し、schema validationとversionの役割を理解します。"
---

## シナリオ

プラットフォームチームはDeployment、Service、ConfigMap、scaling ruleをひとつの宣言にまとめるApplication objectを必要としています。Kubernetes coreにはApplication kindがないため、CustomResourceDefinitionを定義してinstanceを作り、controllerに処理させます。CRDは宣言的にAPIを拡張する機能で、CKAの明示的なcompetencyです。

## 押さえておく知識

### CRDはAPI serverに新しいkindを登録する

CustomResourceDefinitionはgroup、kind、plural name、scope（NamespacedまたはCluster）、versionを宣言します。適用するとAPI serverはそのkindのobjectを受け付け、一覧とwatchを可能にし、組み込みtypeと同様にetcdへ保存します。kubectl get applicationsのように通常のresourceとして扱えます。CRDはschema契約であり、instanceはそのdataです。CRDをinstallしただけでは挙動は生まれません。instanceを読み取り、reconcileするoperator controllerなどが必要です。この役割分担が、platform stackでCRDとoperatorが一緒に使われる理由です。

CRDはAPIへの登録です。挙動はinstanceを読むcontrollerが実装します。

### Versionとschemaでinstanceの妥当性を守る

CRDでは複数のserved versionとひとつのstorage versionを指定できます。versionごとのOpenAPIV3 schema validationは、必須field、type、enum、数値の範囲などを定義します。構造schemaがあれば、形式の誤ったinstanceはapply時に拒否されます。upgrade中に複数versionを併存させることができ、構造schemaではAPI serverがconversionを扱います。事例の管理者はstagingでApplication CRDのv1alpha1を試し、validation ruleが安定してからv1beta1をstorage versionにします。schemaを適切に定めると、controllerが安全にreconcileできない不正dataを防げます。

API境界でschema validationを行うと、後段のcontrollerを保護できます。

### Scopeでinstanceの配置場所を決める

Namespaced CRDのobjectはnamespace内に作られ、teamが通常使うRBACやquotaの対象になります。Cluster scoped CRDはplatform全体に関係するobjectを作ります。scopeの選択はsecurityに関わるAPI設計判断です。application用CRDの多くはNamespacedです。clusterやstorage classなどplatform資源を記述するCRDはCluster scopeにします。試験taskではgroup、version、kind、scopeを指定してCRDを作り、instanceを作成してkubectl getで確認する場合があります。YAML fieldを正確に書く力が評価されます。

application objectにはNamespaced、platform objectにはCluster scopeを使います。

### Lifecycleでは適用、検証、version管理、退役を行う

CRDは他のmanifestと同様にkubectl applyでinstallします。CRDを削除するとすべてのinstanceも消えるため、本番では慎重に扱う破壊的操作です。operator projectではcontroller-genやkubebuilderがGo typeからCRDを生成しますが、CKA受験者は小さなCRDを正しく手書きできる必要があります。事例のチームはApplication CRDのversionを管理し、stagingで削除手順も先に試します。operatorの導入手順を理解する上でもCRDが重要です。operator packageにはCRD、RBAC、controller Deploymentが一緒に含まれるためです。

CRDを削除すると全instanceが削除されます。退役手順はstagingで練習します。

検証では、操作した記憶に頼らず、別のcommandでclusterの状態を読み取ります。Application platform objectでは、kubectl getとkubectl describeを使い、採点対象のimage、replica数、ready数、endpoint、権限付与、conditionを確認します。controllerは非同期に状態を調整するため、APIが要求を受け付けた時点で完了とせず、rolloutとreadinessが落ち着くまで待ちます。周辺objectも確認します。selectorの誤ったService、誤ったPVにboundされたPVC、意図しないpodを選択するNetworkPolicyは、applyに成功しても機能しません。試験ではcontrollerから見える状態が採点の証拠であり、修正後の挙動が確認対象です。timestamp付きのkubectl出力をticketに記録します。

Application platform objectの作業は、単一commandではなくclusterが望ましい状態に収束するまでの作業です。API serverがmanifestを受け付けても完了ではありません。controller、kubelet、cloud integrationが各自の処理を終えて、望ましい状態が実際の挙動に表れる必要があります。objectに応じて複数の確認方法を使います。DeploymentはReplicaSet数とrollout statusで確認します。ServiceはYAMLだけでなくDNS応答とEndpointSliceを確認します。storage claimはBound statusと、その後のpod mount成功を確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。確認結果が食い違う場合は設定の意図ではなくcontrollerが示す実行時状態を基準とし、誤った情報を供給している設定元を直します。timestamp付きの出力を残し、同僚が説明なしで確認手順を再現できてから完了とします。そうすれば偶然成功した操作を根拠ある運用にできます。時間制限のある試験でも、前のtaskが収束していないまま次へ進む失点を防げます。まず短時間でできる読み取り専用確認を実施し、時間が許せば収束を続けて監視します。

## 実践手順

Application CRDを定義し、instanceを作成してschemaの挙動を確認します。

1. group、Namespaced scope、v1beta1 versionを持つCRDを記述します。
2. imageとreplicasを必須にするOpenAPIV3 schemaを追加します。
3. CRDを適用し、kubectl api-resourcesにkindが表示されることを確認します。
4. 正しいinstanceと不正なinstanceを作り、schemaによる拒否を確かめます。
5. kubectl getとdescribeでinstance fieldを確認します。

```yaml
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: applications.platform.example.com
spec:
  group: platform.example.com
  scope: Namespaced
  names:
    kind: Application
    plural: applications
  versions:
  - name: v1beta1
    served: true
    storage: true
    schema:
      openAPIV3Schema:
        type: object
        required: [spec]
        properties:
          spec:
            type: object
            required: [image, replicas]
            properties:
              image: {type: string}
              replicas: {type: integer, minimum: 1}
```

このCRDはNamespaced scopeでplatform.example.com groupを登録し、servedかつstorageとなるversionをひとつ定義します。schemaはapply時にspec.imageとspec.replicasを必須にします。定義を適用するとApplicationをkubectlのresourceとして扱えます。不正instanceはその場でvalidation errorとなり、後からreconcileするcontrollerへ誤ったdataを渡しません。

| Field | 意味 | 試験での注意点 |
|---|---|---|
| group | API groupのprefix | plural suffixと整合させる |
| scope | NamespacedまたはCluster | 誤るとinstanceの配置が変わる |
| versions[].storage | dataの保存先version | CRDごとにstorage versionはひとつ |
| schema | instanceのvalidation | 必須fieldがなければapply時に拒否 |

## よくある落とし穴

- **CRD単独で挙動が生じると考える。** 挙動を作るのはcontrollerです。CRDはtypeを登録します。
- **CRDを気軽に削除する。** 定義とともに全instanceが消えます。先にinstanceをbackupします。
- **storage versionを複数指定する。** dataを保存するversionはひとつです。他versionは変換します。
- **schema validationを省略する。** 不正instanceでcontrollerが処理できなくなります。API境界で検証します。
- **scopeを誤って選ぶ。** namespaced applicationをcluster scopeにするとRBAC設計が複雑になります。意図して選びます。

## 試験のポイント

- group、kind、scope、versionを指定してCRDを宣言する。
- OpenAPIV3構造schemaでinstanceを検証する。
- custom resource instanceを作成し、内容を確認する。
- CRDのversion管理と退役を安全に計画する。

## まとめ

- Application platform objectを変更する前に、現在のcluster状態を読み取ります。
- **CRDはAPI serverに新しいkindを登録する。** CustomResourceDefinitionはgroup、kind、plural name、scope、versionを宣言します。
- **Versionとschemaでinstanceの妥当性を守る。** CRDはserved version、storage version、必須fieldやtypeを定めるOpenAPIV3 schemaを指定できます。
- **Scopeでinstanceの配置場所を決める。** Namespaced CRDはnamespace内にobjectを作り、通常のRBACとquotaの対象になります。
- **Lifecycleでは適用、検証、version管理、退役を行う。** CRDは他manifestと同様にkubectl applyでinstallします。
- applyの成功だけではなく、describe出力やready数でcontrollerから見える状態を証明します。
