---
id: cka-l-1.6b
exam: cka
lang: ja
title: "Operator: custom resourceをreconcileするcontroller"
summary: "Operatorをinstall、構成し、controllerがcustom resourceをcluster状態へreconcileする仕組みを理解します。"
---

## シナリオ

Database operatorを使うと、PostgreSQL instanceを自分で宣言できます。Postgres custom resourceを作成すれば、operatorがstorage、Deployment、Service、backupを用意します。管理者はoperator packageをinstallし、instanceを作ってchild objectが作成される様子を確認します。OperatorはCRDの上に構築する自動化patternであり、設定と管理はCKAの明示的なcompetencyです。

## 押さえておく知識

### Operatorは運用知識をcontrollerに実装する

Operatorはcustom resourceを監視し、child objectを望ましい状態へ近づけるcontrollerです。PVCを先に作る、startup順序を制御する、upgradeを処理する、credentialをrotationするといったrunbook logicを組み込みます。Kubernetes documentationのoperator patternは、application固有の自動化に使うこのcontrol loopを説明しています。controller-runtimeを使うcontrollerは、instanceを取得し、実際の状態と比較し、処理して再queueする共通patternを持ちます。custom resourceのstatus fieldは進捗とerrorを利用者へ返します。特定vendorのoperatorを暗記するより、reconcile loopを理解するほうが障害時の挙動を判断できます。

reconcile loopの理解は、どのoperatorにも応用できます。

### Install packageにはCRD、RBAC、Deploymentが含まれる

Operator bundleはCustomResourceDefinition、管理対象resourceへのRBAC ruleを持つservice account、controller Deploymentをinstallします。Helm chartやOLM subscriptionを通じて導入する場合があります。管理者はCRDが登録され、operator podがReadyで、child objectを操作するRBAC権限が十分かを確認します。事例ではHelmでPostgreSQL operatorをinstallし、postgres CRD kindが使えることを確かめてからstagingに最初のinstanceを作ります。RBAC不足ではoperator logにforbidden errorが出て、instanceがreconcileされません。処理が止まったinstanceを調べる際はoperator logから確認します。

operator logのforbidden errorは、instanceよりRBACを調べる手掛かりです。

### Custom resourceでapplicationの望ましい状態を宣言する

利用者はdatabase version、storage size、replica数、backup policyなどを指定したcustom resource instanceをapplyします。Operatorはその宣言をpod、service、PVC、secret、NetworkPolicyに反映します。status conditionにはReady、Progressing、Degradedなどの状態が示されます。instanceのspecを編集すればscaleやversion upgradeをreconcileできます。instanceを削除するとfinalizerが動き、child objectを意図どおりcleanupします。人がscriptで実装しがちなlifecycle処理をひとつのobjectから管理できることが、複雑なworkloadでoperatorが広く使われる理由です。

ひとつのcustom resourceがapplication lifecycle全体の宣言を担います。

### Reconcile loopに沿ってoperatorをtroubleshootする

instanceが止まっている場合、loopが望ましい状態に収束していません。順にoperator pod log、instanceのevent、child objectの状態、RBAC errorを調べます。custom resourceのkubectl describeにはcontroller eventが表示されます。statusが指すchild objectから収束が止まった場所を特定できます。事例ではinstanceが存在しないStorageClassを参照していたため、specを修正してreconciliationが完了するまで監視します。operatorの理解はKubernetes controllerの理解を応用したものであり、そのためcurriculumではcluster architectureの一部です。

取得、比較、処理、再queueの順に調べます。止まった段階が障害箇所を示します。

検証では、操作した記憶に頼らず、別のcommandでclusterの状態を読み取ります。自動化database operatorを確認するときは、kubectl getとkubectl describeを使い、採点対象のimage、replica数、ready数、endpoint、権限付与、conditionを確認します。controllerは非同期に状態を調整するため、APIが要求を受け付けた時点で完了とせず、rolloutとreadinessが落ち着くまで待ちます。周辺objectも確認します。selectorの誤ったService、誤ったPVにboundされたPVC、意図しないpodを選択するNetworkPolicyは、applyに成功しても機能しません。試験ではcontrollerから見える状態が採点の証拠であり、修正後の挙動が確認対象です。timestamp付きのkubectl出力をticketに記録します。

自動化database operatorの作業は、単一commandではなくclusterが望ましい状態に収束するまでの作業です。API serverがmanifestを受け付けても完了ではありません。controller、kubelet、cloud integrationが各自の処理を終えて、望ましい状態が実際の挙動に表れる必要があります。objectに応じて複数の確認方法を使います。DeploymentはReplicaSet数とrollout statusで確認します。ServiceはYAMLだけでなくDNS応答とEndpointSliceを確認します。storage claimはBound statusと、その後のpod mount成功を確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。確認結果が食い違う場合は設定の意図ではなくcontrollerが示す実行時状態を基準とし、誤った情報を供給している設定元を直します。timestamp付きの出力を残し、同僚が説明なしで確認手順を再現できてから完了とします。そうすれば偶然成功した操作を根拠ある運用にできます。時間制限のある試験でも、前のtaskが収束していないまま次へ進む失点を防げます。まず短時間でできる読み取り専用確認を実施し、時間が許せば収束を続けて監視します。

## 実践手順

database operatorをinstallし、sample instanceがReadyになるまでreconcileします。

1. operator chartをinstallし、CRDとcontroller podを確認します。
2. storageとreplica設定を指定してPostgres instanceを作成します。
3. child objectが生成され、instance statusがReadyになるまで監視します。
4. spec fieldを意図的に壊し、operator logとeventを調べます。
5. specを修正し、objectを作り直さずreconciliationが完了することを確認します。

```bash
helm install pg-operator community-charts/postgresql-operator -n operators
kubectl api-resources | grep -i postgres
kubectl apply -f postgres-instance.yaml
kubectl get postgresql -n databases
kubectl describe postgresql sample-db -n databases
kubectl logs -n operators deploy/pg-operator --tail=50
```

instance作成前にAPI登録を確認します。instanceがchild objectを生成し、status fieldで収束状況を示します。spec fieldの誤りはdescribeのcontroller eventに表示されます。operator logにはreconcile errorが記録され、原因を追跡できます。

| 層 | Artifact | 確認方法 |
|---|---|---|
| API | CustomResourceDefinition | kubectl api-resourcesにkindが表示される |
| Controller | Operator Deployment | podがReadyでlogにerrorがない |
| Instance | custom resource object | status conditionの進捗を確認 |
| Child object | pod、PVC、Service | controllerが作成した全objectを確認 |

## よくある落とし穴

- **RBAC障害をinstanceのせいにする。** operator logがforbidden actionを示します。権限を確認します。
- **即時に収束すると考える。** reconcile loopには複数回の処理が必要です。status conditionを監視します。
- **child objectを直接編集する。** 次のreconcileで変更が戻ります。custom resourceのspecを修正します。
- **instance削除にCRDを削除する。** 定義とともに全instanceが消えます。instanceを個別に削除しfinalizerを尊重します。
- **削除時のfinalizerを無視する。** cleanup処理が実行中です。強制操作の前にeventを確認します。

## 試験のポイント

- CRD、RBAC、controllerを含むoperatorをinstallする。
- custom resourceを作りreconciliationを監視する。
- operator logとinstance eventから障害を調べる。
- child objectではなくinstance specで変更を指示する。

## まとめ

- 自動化database operatorを使う前に、現在のcluster状態を読み取ります。
- **Operatorは運用知識をcontrollerに実装する。** custom resourceを監視してchild objectを望ましい状態へreconcileし、runbook logicを実行します。
- **Install packageにはCRD、RBAC、Deploymentが含まれる。** Operator bundleはCustomResourceDefinition、service account、controller Deploymentをinstallします。
- **Custom resourceでapplicationの望ましい状態を宣言する。** database version、storage size、replica数、backup policyをinstanceに指定します。
- **Reconcile loopに沿ってoperatorをtroubleshootする。** operator log、instance event、child object、RBAC errorの順に確認します。
- applyの成功だけではなく、describe出力やready数でcontrollerから見える状態を証明します。
