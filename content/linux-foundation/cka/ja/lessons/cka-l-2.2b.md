---
id: cka-l-2.2b
exam: cka
lang: ja
title: "Secretでworkloadの機密dataを扱う"
summary: "type別にSecretを作成して利用し、RBACと暗号化で保護し、値の漏えいを防ぎます。"
---

## シナリオ

applicationにはdatabase credentialとTLS private keyが必要です。developerが両方をConfigMapに入れてgitへcommitし、監査で翌日に発覚しました。管理者は値をSecretへ移し、必要なpodだけにmountし、RBACで読み取りを制限して、漏えいしたcredentialをrotationします。CKA scenarioではSecretを適切に扱い、troubleshootingでも値を表示しないことが問われます。

## 押さえておく知識

### Secretはbase64 encodingした機密dataを保存する

Secretのdata valueは転送時の安全性のためYAMLではbase64 encodingされていますが、encodingは暗号化ではありません。typeには一般用途のOpaque、certificateとkeyの組み合わせに使うkubernetes.io/tls、registry credential向けのkubernetes.io/dockerconfigjson、service account tokenなどがあります。kubectl create secretはliteral、file、docker registryから作成できます。StringDataはapply fileで平文を受け取り、保存時にencodingします。事例ではcertとkey fileからTLS Secret、database credential用のOpaque Secretを作ります。encodingの有無にかかわらず、Secretをgitにcommitした場合は監査上のincidentです。

base64はencodingであり保護ではありません。Secret YAML自体を機密dataとして扱います。

### ConfigMapと同様の方法でcontainerに渡す

Secretはcontainer内へのfile mountまたは環境変数で利用し、更新時の性質も同じです。volumeは後から更新され、環境変数は起動時の値に固定されます。mountしたsecret fileには既定で制限されたpermissionが適用されます。service account image pull secretはpod単位でregistry credentialを設定します。TLS Secretはnameを参照してIngress TLS terminationに使います。事例ではTLS Secretをingress controller podだけにmountし、application podからcredentialを分離します。利用先を必要最小限にすることも設計事項です。

必要な利用先だけにSecretを渡します。露出範囲は設計で決まります。

### RBACとetcd暗号化でリスクを抑える

namespace内でget secrets権限を持つ利用者は、resourceNamesで対象を制限していない場合、そのnamespace内の全Secretを読めます。そのためRBACでsecret読み取りを厳しく制限します。本格運用clusterではKMS providerを使ったetcd encryptionで保存dataを保護できます。rotationではSecretを更新して利用側をrolloutし、issuer側で漏えいcredentialを無効化します。事例のgit漏えいではdatabase passwordをdatabase自体で変更する必要があります。ConfigMapを削除してもgit履歴からは消えません。Secret incidentはidentity incidentであり、単なるYAMLの問題ではありません。

secret読み取りのRBACは特に厳しく設定します。

### Troubleshootingでsecret valueを出力しない

kubectl get secret -o yamlは権限を持つ利用者にencoding済みvalueを表示します。すぐにdecodeできるので、出力の扱いに注意します。試験環境ではvalueを読む必要はなく、Secretの存在と利用側の挙動だけを確認する場合があります。podのdescribeではnameによる参照を確認でき、構造を検証するには十分です。管理者はprivate keyをcatしてticketへ貼るのではなく、container内のfile一覧でmountを確認します。chat、ticket、記録映像へsecret valueを載せません。表示しない判断も専門的なCKA運用の一部です。

Secret referenceを構造で確認します。valueはticketにも記録対象terminalにも出しません。

検証では、操作した記憶に頼らず、別のcommandでclusterの状態を読み取ります。credentialをcommitしたincidentではkubectl getとkubectl describeを使い、採点対象のimage、replica数、ready数、endpoint、権限付与、conditionを確認します。controllerは非同期に状態を調整するため、APIが要求を受け付けた時点で完了とせず、rolloutとreadinessが落ち着くまで待ちます。周辺objectも確認します。selectorの誤ったService、誤ったPVにboundされたPVC、意図しないpodを選択するNetworkPolicyは、applyに成功しても機能しません。試験ではcontrollerから見える状態が採点の証拠であり、修正後の挙動が確認対象です。timestamp付きのkubectl出力をticketに記録します。

credentialをcommitしたincidentへの対応は、単一commandではなくclusterが望ましい状態に収束するまでの作業です。API serverがmanifestを受け付けても完了ではありません。controller、kubelet、cloud integrationが各自の処理を終えて、望ましい状態が実際の挙動に表れる必要があります。objectに応じて複数の確認方法を使います。DeploymentはReplicaSet数とrollout statusで確認します。ServiceはYAMLだけでなくDNS応答とEndpointSliceを確認します。storage claimはBound statusと、その後のpod mount成功を確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。確認結果が食い違う場合は設定の意図ではなくcontrollerが示す実行時状態を基準とし、誤った情報を供給している設定元を直します。timestamp付きの出力を残し、同僚が説明なしで確認手順を再現できてから完了とします。そうすれば偶然成功した操作を根拠ある運用にできます。時間制限のある試験でも、前のtaskが収束していないまま次へ進む失点を防げます。まず短時間でできる読み取り専用確認を実施し、時間が許せば収束を続けて監視します。

## 実践手順

gitへcommitされたcredentialをSecretへ移し、漏えいした値をrotationします。

1. valueをgitへcommitせず、保護したfileからOpaqueとTLS Secretを作ります。db-passwordには意図したbyteだけを入れ、末尾改行を含めません。
2. TLS Secretはingress controller podだけにmountします。
3. application podにはdatabase credentialを環境変数で渡します。
4. resourceNames ruleを使ってsecret読み取りRBACを制限します。
5. issuerで漏えいcredentialをrotationし、利用側をrolloutします。

```bash
kubectl create secret tls web-tls --cert=tls.crt --key=tls.key -n production
kubectl create secret generic db-creds --from-file=password=./db-password -n production
kubectl get secret web-tls -n production
kubectl describe pod -l app=ingress -n production | grep -i secret
```

fileからのSecret作成ならvalueがshell historyやmanifestに残りません。TLS typeではingressが想定するkey名でcertとkeyを組み合わせます。describe出力はvalueを表示せず参照を確認できます。RBAC制限とissuer側rotationを行い、git commitで発生した漏えいを閉じます。削除だけではcredentialを無効にできません。

| Type | 用途 | Keyの要件 |
|---|---|---|
| Opaque | 一般的なcredential | 任意のkey |
| kubernetes.io/tls | certificate pair | tls.crtとtls.key |
| dockerconfigjson | registry pull credential | registry server entry |
| Service account token | API authentication | 管理対象token type |

## よくある落とし穴

- **Secretをgitへcommitする。** encodingしても履歴を保護できません。漏えい後はissuer側でrotationします。
- **ticketにvalueを表示する。** encoding済みsecretもdecodeできます。nameだけを記録します。
- **広すぎるget secrets RBACを与える。** namespaceのreaderが全credentialを取得できます。resourceNamesで制限します。
- **あらゆるpodにSecretをmountする。** 利用先ごとに露出が増えます。必要最小限にします。
- **環境変数のSecretが即時更新されると考える。** 起動時の値に固定されます。rotation後にpodをrolloutします。

## 試験のポイント

- literalとfileからtype別のSecretを作る。
- 必要な利用先だけにSecretをmountまたは注入する。
- RBACのresourceNamesでsecret読み取りを制限する。
- cluster内の更新だけでなくissuer側で漏えいcredentialを無効化する。

## まとめ

- credentialがcommitされたincidentを修正する前に、現在のcluster状態を読み取ります。
- **Secretはbase64 encodingした機密dataを保存する。** encodingは転送表現であり、暗号化ではありません。
- **ConfigMapと同様の方法でcontainerに渡す。** Secretはfileまたは環境変数で使い、volumeは更新されますが環境変数は開始時に固定されます。
- **RBACとetcd暗号化でリスクを抑える。** resourceNamesで制限しないget secrets権限はnamespace内の全Secretを読めます。
- **Troubleshootingでsecret valueを出力しない。** kubectl get secret -o yamlはencoding済みvalueを表示し、容易にdecodeできます。
- applyの成功だけではなく、describe出力やready数でcontrollerから見える状態を証明します。
