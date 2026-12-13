---
id: cka-l-2.2
exam: cka
lang: ja
title: "ConfigMapでworkloadの外部設定を管理する"
summary: "literalやfileからConfigMapを作り、volumeや環境変数でmountし、利用側を安全に更新します。"
---

## シナリオ

application設定がcontainer imageに含まれているため、環境ごとの小さな変更でもimageを再buildしなければなりません。teamはproperties fileを/etc/appにmountし、key valueを環境変数として渡すConfigMapに設定を移します。挙動を変えるにはimageを作り直さず、ConfigMapを更新してpodを再起動します。CKAでは複数の利用方法を問うため、ConfigMapは明示的なcompetencyです。

## 押さえておく知識

### ConfigMapにkey value形式の設定を保存する

ConfigMapはstring keyのdataを保持します。literal、file全体、またはbinaryData内のbinary形式の値を登録できます。kubectl create configmap --from-literal、--from-file、宣言的YAMLの方法があります。ConfigMapはnamespace内のresourceで、同じnamespaceのpodから利用します。size limitがあるためbulk dataではなく設定値に使います。事例ではapplication.propertiesをfileから取り込み、feature flagをliteralとして同じConfigMapに置きます。mountと環境変数の参照先となるため、key名を一貫させます。

ConfigMapのkeyは利用側との契約です。予測しやすい名前を付けます。

### Mountするとkeyごとにcontainer内のfileになる

volume mountは各keyを指定path下のfileとして投影します。item mappingでkey名を変えたり、使うkeyを選んだりできます。ConfigMap keyの環境変数はcontainer開始時に値を注入します。envFromはすべてのkeyを一括で環境変数にします。mount fileはConfigMap変更後に内容が更新されますが、application側でreloadまたはrestartが必要です。環境変数は実行中containerでは更新されません。管理者はhot reloadできる設定をfileでmountし、起動時に読む設定には環境変数を使います。

volume内のfileは後から更新され、環境変数は起動時の値に固定されます。reload方法に応じて選択します。

### 更新時にrolloutの必要性を考える

ConfigMapを変更してもpodは自動restartしません。fileを読むapplicationはreload処理が必要で、環境変数方式ではpodを再起動します。deployment rollout restartやpod template annotationにhashを付けることで更新後のrolloutを促せます。GitOpsではconfig checksumをtemplate annotationに付け、ConfigMap変更時に自動restartする方法があります。事例ではDeploymentにconfig hashをannotationとして持たせます。試験taskでは実行中container内でmount fileと環境変数を確認します。

ConfigMapの変更だけではpodは再起動しません。rolloutを明示して連動させます。

### Immutable optionで共有設定を保護する

ConfigMapをimmutableに作成すると、変更を禁止し、多数のpodが共有する設定への誤操作を防げます。immutableでもpod開始時のvolume mountにはfileが投影されます。安全性を高める代わりに、更新には作り直しが必要です。事例では共有ConfigMapの誤編集がstagingからproductionへ波及したため、productionの重要設定をimmutableにします。namespace分離と併用すると影響範囲を制限できます。immutable fieldもCKAで必要な知識です。

Immutable ConfigMapは更新を明示的に拒否します。それが望ましい場合もあります。

検証では、操作した記憶に頼らず、別のcommandでclusterの状態を読み取ります。image再buildなしの設定変更ではkubectl getとkubectl describeを使い、採点対象のimage、replica数、ready数、endpoint、権限付与、conditionを確認します。controllerは非同期に状態を調整するため、APIが要求を受け付けた時点で完了とせず、rolloutとreadinessが落ち着くまで待ちます。周辺objectも確認します。selectorの誤ったService、誤ったPVにboundされたPVC、意図しないpodを選択するNetworkPolicyは、applyに成功しても機能しません。試験ではcontrollerから見える状態が採点の証拠であり、修正後の挙動が確認対象です。timestamp付きのkubectl出力をticketに記録します。

image再buildなしの設定変更は、単一commandではなくclusterが望ましい状態に収束するまでの作業です。API serverがmanifestを受け付けても完了ではありません。controller、kubelet、cloud integrationが各自の処理を終えて、望ましい状態が実際の挙動に表れる必要があります。objectに応じて複数の確認方法を使います。DeploymentはReplicaSet数とrollout statusで確認します。ServiceはYAMLだけでなくDNS応答とEndpointSliceを確認します。storage claimはBound statusと、その後のpod mount成功を確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。確認結果が食い違う場合は設定の意図ではなくcontrollerが示す実行時状態を基準とし、誤った情報を供給している設定元を直します。timestamp付きの出力を残し、同僚が説明なしで確認手順を再現できてから完了とします。そうすれば偶然成功した操作を根拠ある運用にできます。時間制限のある試験でも、前のtaskが収束していないまま次へ進む失点を防げます。まず短時間でできる読み取り専用確認を実施し、時間が許せば収束を続けて監視します。

## 実践手順

volumeと環境変数の両方から利用するConfigMapへapplication設定を移します。

1. properties fileとliteral flagからConfigMapを作ります。
2. Deployment templateでConfigMapをvolumeとしてmountします。
3. 起動時の設定に使うkeyを環境変数へ注入します。
4. pod templateにconfig checksumをannotationとして付け、変更時にrolloutさせます。
5. ConfigMap更新後にmount内容とrolling restartを確認します。

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: app-config
  namespace: production
data:
  application.properties: |
    server.port=8080
    feature.cache=v2
  LOG_LEVEL: "INFO"
```

ConfigMapのひとつのkeyにproperties file全体、別keyにlog levelを保存します。選択したpathにmountするとkey名のfileが置かれます。環境変数投影はcontainer起動時にLOG_LEVELを読み込みます。ConfigMap更新でmount fileは更新されますが、環境変数利用側にはrestartが必要です。この違いを理解します。

| 利用方法 | 更新時の挙動 | 適した設定 |
|---|---|---|
| Volume mount | file内容が更新される | reload可能なfile設定 |
| env valueFrom | container開始時に固定 | 起動時設定 |
| envFrom | map全体を開始時に固定 | 単純な一括設定 |
| Immutable map | 更新を拒否 | 共有する重要設定 |

## よくある落とし穴

- **restartせず環境変数が更新されると考える。** 値は起動時に固定されます。podを再起動します。
- **bulk dataをConfigMapに保存する。** size limitとetcd負荷が問題になります。設定値に限定します。
- **別namespaceのConfigMapを参照する。** ConfigMapはnamespacedです。同じnamespaceで利用します。
- **key名を気軽に変える。** mountや環境変数参照が壊れます。keyをAPI契約として扱います。
- **rollout計画なしにlive ConfigMapを編集する。** fleetの一部だけ古い設定を読みます。意図した順序でrolloutします。

## 試験のポイント

- literalとfileからConfigMapを作る。
- item選択を含めてConfigMapをvolumeとしてmountする。
- ConfigMapの値を環境変数に注入する。
- 設定変更に合わせてrolloutを起動する。

## まとめ

- image再buildなしで設定を変更する前に、現在のcluster状態を読み取ります。
- **ConfigMapにkey value形式の設定を保存する。** literal、file全体、binaryDataを保持できます。
- **Mountするとkeyごとにcontainer内のfileになる。** volume mountは各keyをpath下のfileとして投影します。
- **更新時にrolloutの必要性を考える。** ConfigMapを変更してもpodは自動restartしません。
- **Immutable optionで共有設定を保護する。** immutable ConfigMapは更新できず、共有設定の誤変更を防ぎます。
- applyの成功だけではなく、describe出力やready数でcontrollerから見える状態を証明します。
