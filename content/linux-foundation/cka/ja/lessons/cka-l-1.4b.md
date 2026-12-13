---
id: cka-l-1.4b
exam: cka
lang: ja
title: "環境差分をKustomize overlayで管理する"
summary: "Kustomize baseとoverlayを使い、Helm chartを使わず環境別manifestをrenderします。"
---

## シナリオ

3つの環境で、replica数、image、resource limitだけを変えた同じDeploymentが必要です。YAML directoryを環境ごとに複製すると、数週間で差分が増えます。管理者は共通のbaseをひとつ用意し、環境別の小さなoverlayから参照します。overlayではreplica数、image、namespaceをpatchします。Kustomizeはkubectlに組み込まれたYAML toolです。Helm chartをpackage標準として使わないclusterで利用できます。

## 押さえておく知識

### Baseに共通定義を置く

baseはkustomization.yamlとresourceを含むdirectoryです。Deployment、Service、ConfigMapなどのmanifestを一覧にします。baseは環境中立にし、production用replica数やstaging hostnameを含めません。kubectl apply -k directoryでbaseとoverlayをrenderして最終objectを作ります。Kustomizeはkubectlに含まれるため、試験環境で別binaryを用意する必要はありません。baseはcodeと同様にversion管理し、pull requestでreviewして各overlayから再利用します。環境ごとに複製したfileではなく同じbaseを参照するため、時間とともに静かに差が広がる問題を減らせます。

baseはひとつ、overlayは複数です。複製fileはずれますが、共通参照ならずれません。

### Overlayでは差分だけpatchする

overlay directoryは../baseを参照し、環境ごとのreplica数、image tag、resource request、namespace、ConfigMap valueなどを追加patchします。Strategic merge patchやJSON6902 patchを使うと、object全体を書き直さずfieldを変更できます。overlayごとにname prefixや共通labelを追加できますが、name prefixを付けると名前を固定しているscriptに影響することがあります。stagingとproductionのoverlayが同じ3 fieldを別々にpatchしても、差分だけなのでreviewしやすくなります。kubectl kustomize overlayでapply前にrenderした結果を表示します。Helmと同様、適用前の確認を習慣にします。

適用前にoverlayをrenderします。小さいpatch差分ならreviewしやすく、全体複製はそうではありません。

### Patchはkindとnameでobjectを指定する

patch entryはkindとnameを選び、変更する内容を指定します。新しいKustomize versionではlabel selectorで対象を指定するpatchも利用できます。image transformを使うとimage repositoryとtagを一括変更でき、stagingでpull-through registryを使う場合に便利です。replica transformはscaleを簡潔に変更します。事例ではbase YAMLを書き換えず、overlayの1 stanzaでAPI Deploymentのimageをstaging registry mirrorへ向けます。対象の指定を間違えるとrender時にerrorとなります。誤ったobjectへ気付かず適用するより早く分かります。

render時にpatch errorが出るほうが、実行中clusterへ誤った設定を適用するより安全です。

### KustomizeとHelmはpackage方法が異なる

Helmはtemplate化したchart、values、clusterに保存するrelease履歴を扱います。Kustomizeはplain manifestにYAML patchを重ね、template言語やrelease recordを使いません。複雑なchart ecosystemとupgrade履歴が必要ならHelmを選びます。自分たちが管理するplain manifestのGitOps patchにはKustomizeが適しています。実環境では両方使われるため、CKA curriculumも両者を扱います。環境差分を自主管理manifestに適用するならoverlay、third party componentとupgrade履歴を扱うならchartという判断が試験で問われます。

管理主体で選びます。package化されたcomponentにはchart、自分たちが管理するmanifestにはoverlayを使います。

検証では、操作した記憶に頼らず、別のcommandでclusterの状態を読み取ります。3環境用overlayの構成後は、kubectl getとkubectl describeを使い、採点対象のimage、replica数、ready数、endpoint、権限付与、conditionを確認します。controllerは非同期に状態を調整するため、APIが要求を受け付けた時点で完了とせず、rolloutとreadinessが落ち着くまで待ちます。周辺objectも確認します。selectorの誤ったService、誤ったPVにboundされたPVC、意図しないpodを選択するNetworkPolicyは、applyに成功しても機能しません。試験ではcontrollerから見える状態が採点の証拠であり、修正後の挙動が確認対象です。timestamp付きのkubectl出力をticketに記録します。

3環境用overlayの構成は、単一commandではなくclusterが望ましい状態に収束するまでの作業です。API serverがmanifestを受け付けても完了ではありません。controller、kubelet、cloud integrationが各自の処理を終えて、望ましい状態が実際の挙動に表れる必要があります。objectに応じて複数の確認方法を使います。DeploymentはReplicaSet数とrollout statusで確認します。ServiceはYAMLだけでなくDNS応答とEndpointSliceを確認します。storage claimはBound statusと、その後のpod mount成功を確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。確認結果が食い違う場合は設定の意図ではなくcontrollerが示す実行時状態を基準とし、誤った情報を供給している設定元を直します。timestamp付きの出力を残し、同僚が説明なしで確認手順を再現できてから完了とします。そうすれば偶然成功した操作を根拠ある運用にできます。時間制限のある試験でも、前のtaskが収束していないまま次へ進む失点を防げます。まず短時間でできる読み取り専用確認を実施し、時間が許せば収束を続けて監視します。

## 実践手順

base、staging overlay、production overlayをrenderし、stagingの結果を安全に適用します。

1. Deployment、Service、ConfigMap、kustomization.yamlを含むbase directoryを作ります。
2. replica数、image、resourceを変更するstagingとproduction overlayを作ります。
3. kubectl kustomizeで各overlayをrenderし、出力を比較します。
4. staging namespaceにoverlayを適用し、rolloutを確認します。
5. production overlayではpatch対象fieldだけが異なることを確認します。

```bash
kubectl kustomize overlays/staging/
kubectl apply -k overlays/staging/
kubectl rollout status deployment/api -n staging
kubectl diff -k overlays/production/
```

renderするとAPI serverへ送る前にobjectを確認できます。staging overlayで環境中立のbaseからreplica数、image registry mirror、resource limitを変更します。kubectl diffでproductionの変更内容とlive stateを比較し、予想外の置き換えを防ぎます。applyの成功だけではpodの収束は分からないため、rollout statusを確認します。

| 層 | 内容 | 環境ごとの変更例 |
|---|---|---|
| Base | 共通manifest | 環境に固有の値を置かない |
| Overlay | patchとnamespace | replica数、image、resource |
| Render後の出力 | 最終YAML | applyが作成する内容そのもの |

## よくある落とし穴

- **環境ごとにdirectoryを複製する。** すぐに差分が生じます。共通baseを参照します。
- **環境固有値をbaseに書く。** すべてのoverlayが誤った値を引き継ぎます。baseは中立に保ちます。
- **render結果をreviewしない。** patchミスが誤ったfieldに適用されます。先にYAMLを表示します。
- **name prefixがscriptへ与える影響を見落とす。** 生成名が固定参照を壊します。参照側が想定しない限りprefixを避けます。
- **同じobjectをHelmとKustomizeの両方で変更する。** 2つの管理方法がfieldを奪い合います。objectごとに管理方法をひとつ選びます。

## 試験のポイント

- kustomization.yamlを使ってbaseとoverlayを作成する。
- 環境ごとにimage、replica数、resourceをpatchする。
- 適用前にoverlayをrender、diffする。
- Kustomize overlayとHelm releaseの違いを説明する。

## まとめ

- 3環境用overlayを適用する前に、現在のcluster状態を読み取ります。
- **Baseに共通定義を置く。** baseはkustomization.yamlとDeployment、Service、ConfigMapなどのmanifestを含むdirectoryです。
- **Overlayでは差分だけpatchする。** overlayは../baseを参照し、環境ごとに異なる値を変更します。
- **Patchはkindとnameでobjectを指定する。** patch entryで対象と変更内容を指定します。
- **KustomizeとHelmはpackage方法が異なる。** Helmはtemplate chartとvalues、clusterに保持するrelease履歴を管理します。
- applyの成功だけではなく、describe出力やready数でcontrollerから見える状態を証明します。
