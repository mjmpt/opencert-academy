---
id: cka-l-1.4
exam: cka
lang: ja
title: "cluster componentをHelm releaseで管理する"
summary: "chartとして配布されるcluster componentをHelmでinstall、構成、upgrade、rollbackします。"
---

## シナリオ

新しいclusterにnode exporterとingress controllerが必要です。manifestを手作業で導入すると、3つの環境で設定がずれていきます。管理者はchart repositoryを登録し、環境別values fileを指定してreleaseをinstallします。変更したvaluesでupgradeし、問題のあったupgradeはrollbackします。Helmは、cluster componentの導入方法としてcurriculumがKustomizeとともに扱うpackage管理層です。

## 押さえておく知識

### Chartはtemplate化したKubernetes manifestをまとめる

Helm chartにはKubernetes objectを生成するtemplateと、parameterを設定するvalues fileが含まれます。releaseをinstallすると、valuesに従ってtemplateを展開し、APIを通じてobjectを作り、cluster内にrelease情報を記録します。repositoryには利用可能なchartのindexがあります。local directoryやarchiveからrepositoryを使わずにinstallすることもできます。valuesをchart logicから分ければ、同じchartをstagingとproductionで使い分けられます。helm templateを使うと、clusterを変更する前に生成後のYAMLを確認でき、想定外のobjectを防ぐreviewになります。

install前にrenderします。templateの出力がreviewする対象です。

### Releaseはrollback用のrevision履歴を持つ

install、upgrade、rollbackのたびにrelease revisionが増えます。helm historyはrevision、status、descriptionを一覧します。helm rollbackは以前のrevisionのrender済みmanifestを再適用します。過去のtemplateを記憶から再構成せず、記録されたmanifestを使うため、rollbackは速く実行できます。upgradeが失敗するとそのrevisionはfailedとなりますが、直前の正常revisionはrollbackできます。事例ではvalues変更でingress controllerが壊れた後、1つのcommandでrollbackしてserviceを復旧します。release履歴は、いつ何が実行されたかを示す監査証跡にもなります。

履歴があれば、rollbackは再構築ではなくcommandで行えます。戻す前にrevisionのstatusを確認します。

### Values fileに環境ごとの差を記録する

-f values flagはchartの既定値にYAML overrideを重ねます。--setはdotted keyによる一時的なoverrideを指定し、fileの値と統合します。環境ごとのvalues fileをversion管理すれば、clusterを再現できます。secretはgitにcommitした平文chart valueではなく、ExternalSecretsや暗号化したvaluesの方法で扱います。新しいvalueを使うupgradeでは、Helmがmanifest差分を計算し、変更箇所を適用します。試験taskではvaluesを指定してinstallし、値を変更してupgradeし、生成したobjectを確認します。

環境差分はchartのforkではなくvalues fileに置きます。secretを通常のvaluesに含めません。

### Repositoryの信頼性と管理も必要

helm repo addはnameとURLを指定してchart repositoryを登録します。helm repo updateはindexを更新します。searchでchartとversionを探します。自動化でchart versionを固定すれば、浮動参照による予想外のupgradeを避けられます。repository URLもcontainer imageと同様にsoftware supply chainの入力として確認します。事例では環境ごとにexporter chart versionを固定し、values fileとともにgitへ記録します。CI pipelineでhelm lintを使えばpackage前にchartを検証できます。こうした管理により、platformの導入を再現可能にし、各端末での場当たり的な作業を減らします。

chart versionを固定し、意図してindexを更新します。浮動参照は想定外の変更を招きます。

検証では、操作した記憶に頼らず、別のcommandでclusterの状態を読み取ります。exporter releaseのrollback練習では、kubectl getとkubectl describeを使い、採点対象のimage、replica数、ready数、endpoint、権限付与、conditionを確認します。controllerは非同期に状態を調整するため、APIが要求を受け付けた時点で完了とせず、rolloutとreadinessが落ち着くまで待ちます。周辺objectも確認します。selectorの誤ったService、誤ったPVにboundされたPVC、意図しないpodを選択するNetworkPolicyは、applyに成功しても機能しません。試験ではcontrollerから見える状態が採点の証拠であり、修正後の挙動が確認対象です。timestamp付きのkubectl出力をticketに記録します。

exporter releaseのrollback練習は、単一commandではなくclusterが望ましい状態に収束するまでの作業です。API serverがmanifestを受け付けても完了ではありません。controller、kubelet、cloud integrationが各自の処理を終えて、望ましい状態が実際の挙動に表れる必要があります。objectに応じて複数の確認方法を使います。DeploymentはReplicaSet数とrollout statusで確認します。ServiceはYAMLだけでなくDNS応答とEndpointSliceを確認します。storage claimはBound statusと、その後のpod mount成功を確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。確認結果が食い違う場合は設定の意図ではなくcontrollerが示す実行時状態を基準とし、誤った情報を供給している設定元を直します。timestamp付きの出力を残し、同僚が説明なしで確認手順を再現できてから完了とします。そうすれば偶然成功した操作を根拠ある運用にできます。時間制限のある試験でも、前のtaskが収束していないまま次へ進む失点を防げます。まず短時間でできる読み取り専用確認を実施し、時間が許せば収束を続けて監視します。

## 実践手順

monitoring exporterのreleaseをinstallし、upgrade後に問題をrollbackします。

1. chart repositoryを追加、更新して、exporter chartを検索します。
2. 環境別valuesを使ってchartをrenderし、manifestを確認します。
3. monitoring namespaceにreleaseをinstallし、podを確認します。
4. valuesを変更してupgradeし、staging環境で設定を意図的に壊して障害を確認します。
5. 直前のrevisionにrollbackし、serviceが復旧することを確かめます。

```bash
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm repo update
helm template node-exporter prometheus-community/prometheus-node-exporter -f values-prod.yaml | head -40
helm install node-exporter prometheus-community/prometheus-node-exporter -n monitoring -f values-prod.yaml
helm history node-exporter -n monitoring
helm upgrade node-exporter prometheus-community/prometheus-node-exporter -n monitoring -f values-staging.yaml
helm rollback node-exporter 1 -n monitoring
```

repositoryを登録してからchartを検索します。install前にtemplateをrenderしてobjectを確認し、環境差分はchartのforkではなくvalues fileで管理します。履歴は各revisionを記録し、監査とrollbackに使えます。stagingで意図的に誤ったupgradeを試すと、正常revisionのmanifestを再適用してserviceを復旧するHelmの仕組みを確認できます。

| command | 目的 | 検証方法 |
|---|---|---|
| helm template | manifestをlocalでrender | YAML出力をreview |
| helm install | releaseを作成 | helm listとpodの稼働を確認 |
| helm upgrade -f | 新しいvaluesを適用 | 新revisionの展開を確認 |
| helm rollback | 前revisionへ戻す | 履歴とservice復旧を確認 |

## よくある落とし穴

- **renderせずchartをinstallする。** 想定外のobjectが後から分かります。先にrenderします。
- **自動化でchart versionを固定しない。** 予想外のupgradeを避けるためgitでversionを固定します。
- **平文values fileにsecretを入れる。** git履歴に残ります。外部secret管理を使います。
- **Helm管理下のlive objectを直接編集する。** 次のupgradeで上書きや競合が起きます。valuesを変更してupgradeします。
- **rollbackを練習しない。** 深夜の障害時に手順が分からなくなります。stagingで事前に練習します。

## 試験のポイント

- values fileを指定し、chartからcluster componentをinstallする。
- releaseをupgradeし、revision履歴を管理する。
- 失敗したreleaseを記録済みのrevisionにrollbackする。
- chart versionを固定し、renderしたmanifestを確認する。

## まとめ

- exporter releaseをrollbackする前に、現在のcluster状態を読み取ります。
- **Chartはtemplate化したKubernetes manifestをまとめる。** Helm chartはKubernetes objectをrenderするtemplateとparameter用のvalues fileを持ちます。
- **Releaseはrollback用のrevision履歴を持つ。** install、upgrade、rollbackのたびにrelease revisionが増えます。
- **Values fileに環境ごとの差を記録する。** -f values flagはchartの既定値にYAML overrideを重ねます。
- **Repositoryの信頼性と管理も必要。** helm repo addはnameとURLを使ってchart repositoryを登録します。
- applyの成功だけではなく、describe出力やready数でcontrollerから見える状態を証明します。
