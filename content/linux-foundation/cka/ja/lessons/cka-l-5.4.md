---
id: cka-l-5.4
exam: cka
lang: ja
title: "Container output stream: 実践的なlogとeventの確認"
summary: "現在と前回のcontainer logを読み、streamを追跡し、複数containerとrestartをまたいで出力を評価します。"
---

## シナリオ

crashするapplicationはrestartのたびにerrorの記録を失い、multi-container podではlogがsidecar間に分散しています。管理者は前回のcontainer logを読み、障害中にstreamを追跡し、出力にtimestampを付け、init containerとapp containerのlogを順に集めます。output streamの管理はCKAで明示されたtroubleshooting competencyです。

## 押さえておく知識

### kubectl logsでcontainerのstdoutとstderrを読む

containerはstdoutとstderrへlogを書き、runtimeが取得します。kubectl logs pod -c containerで参照できます。incident中にstreamの範囲を絞るには、--tail、--since、--since-time、--timestamps、-fを使います。init containerのlogもcontainer名で個別に取得できます。このシナリオのcrashするappは終了の数秒前にfatal errorを書き込みます。restart後も取得できる可能性があります。logを取得するにはpodとcontainerの名前を正確に指定します。必要に応じて-l selectorで対象podを選びます。

同じcontainerの終了済みinstanceにlogが残っている場合は--previousを使います。rotation済みfileは取得できません。kubectl logsで取得できるのは選択したinstanceの最新log fileだけです。

### Multi-container podでは情報が分散する

sidecar、proxy、main containerはそれぞれ別のstreamに出力します。効果的なdebugでは依存関係に沿って各containerのstreamを読みます。applicationの問題を推測する前にproxyのerrorを確認します。kubectl logsでcontainer名を指定するか、kubectlの新しいversionではall-containers optionを使うと、pod全体の情報を集められます。このシナリオではenvoy sidecarのlogにupstream resetがあり、application自身のcodeを疑ったのは誤りでした。streamが別々だと理解していれば、incident中にapplicationだけを疑う誤りを防げます。

application codeを疑う前にsidecar streamを読みます。

### Log rotationとretentionで履歴が制限される

kubeletはcontainer runtimeと連携してcontainer logのrotationを管理します。retentionの制限値は設定可能でkubelet設定とruntime integrationに依存します。cluster共通の固定sizeやfile数を想定してはいけません。defaultではrestart後、kubeletは終了したinstanceを1つとそのlogを保持します。podをevictすると、そのnode上のcontainer logが削除されます。/var/log/podsと/var/log/containersにあるnode log fileから、host上で元のrecordを調べられます。このscenarioではnode pressureのlessonで直したrotationが診断履歴の保存にも役立ちます。crashの証拠が前回のlogに残るため、試験ではprevious logの取得も求められます。

rotationの上限に達すると古いnode内log dataは削除されます。nodeのlocal fileより長く保持する必要がある場合は、cluster単位のlogging backendへexportします。

### Eventをlogと合わせてcluster上の因果関係を調べる

probe failure、pull error、scheduling判断、eviction理由はeventに記録され、applicationの挙動はlogに記録されます。platformの動作はevent、applicationの応答はlogで確認し、両方を読んで診断します。このシナリオではreadiness failureのeventとapplication logのerrorを時系列に並べ、原因を判断します。kubectl describeではobjectごとの最近のeventを手軽に表示できます。streamの評価には、問いに応じて適切な証拠の情報源を選ぶことも含まれます。

logはapplicationの挙動を説明します。eventはplatformの動作を説明します。両方を読みます。

検証では、実行したapplyを記憶に頼るのではなく、2つ目のcommandでcluster stateを読み返します。消えていくcrashの証拠を調べる場合、kubectl getとkubectl describeでobjectを確認し、採点対象のfield、たとえばimage、replica数、ready数、endpoint、binding、conditionを調べます。APIが受け付けたからといってclusterが収束したと決めつけず、rolloutとreadinessが落ち着くまで確認します。controllerは非同期にreconcileし、試験のsnapshotはready stateを待つためです。関連objectも確認します。selectorが誤ったService、誤ったPVにbindされたPVC、誤ったpodを選択するNetworkPolicyは、applyに成功しても期待する動作になりません。performance試験ではcontrollerから見えるstateだけが証拠となり、graderが修正後の挙動をsimulateするため、timestamp付きのkubectl出力をticketに記録します。消えていくcrashの証拠を単一commandではなく収束の問題として扱います。API serverがmanifestを受け付けたのは開始の合図であり、完了ではありません。望ましいstateが観測可能な挙動になるまで、controller、kubelet、cloud integrationがそれぞれreconciliationを行う必要があります。objectの種類に合わせて、別の情報源を使った確認を組み立てます。DeploymentはReplicaSet数とrollout statusで収束を確認します。ServiceはService YAMLだけで判断せず、DNS応答とEndpointSliceで確かめます。storage claimはBound statusとpod mountの成功を順に確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。情報源が食い違う場合は、設定上の意図よりcontrollerから見えるruntime stateを優先し、誤った表示を生んでいるsource layerを修正します。timestamp付きcommand出力をticketに記録し、説明を聞かなくてもpeerが同じ確認を再現できるようにしてから完了を宣言します。この手順により、偶然成功したapplyを根拠ある運用に変えられます。また時間制限のあるperformance試験では、前のtaskが収束していないのに次へ進むという最も大きな失敗を防げます。時間が限られているときは、まず短時間でできるread-onlyの確認を実施し、次に時間のかかる収束の監視を行います。これにより、時間配分を決める前に部分的な進捗を証拠として残せます。

## 実務での使い方

crashするcontainerの証拠をrestartをまたいで取得します。

1. 障害が発生中にtimestamp付きの現在のlogを読みます。
2. crash restart後に前回のcontainer logを取得します。
3. sidecarとapplicationのstreamを分けて、順に集めます。
4. logのtimestampとpod eventを照合します。
5. 現在のcontainer出力から消えているfatal errorを特定します。

```bash
kubectl logs pod/api-7d9 -c api --tail=100 --timestamps
kubectl logs pod/api-7d9 -c api --previous --tail=100
kubectl logs pod/api-7d9 -c proxy --tail=50
kubectl describe pod api-7d9 | grep -A12 Events
```

最初にtimestamp付きの現在のlogを確認し、次にrestartで失われたfatal errorの記録をprevious logから探します。sidecarのproxy logでnetwork障害とapplication障害を分けます。describe eventからprobe failureとrestart前後のplatform側の因果関係を確認します。streamを合わせると、個別の情報だけでは見えなかったcrashの順序を復元できます。

| 情報源 | restart後の保持 | 主な用途 |
|---|---|---|
| 現在のlog | 保持されない | 実行中の障害追跡 |
| previous log | 1 restart前まで | CrashLoopの原因調査 |
| Sidecar log | containerごとにstream | proxyとmeshの障害 |
| Event | objectごとの保持期間内 | platform側の因果関係 |

## よくある落とし穴

- **crash後に現在のlogだけを読む。** fatal errorはprevious logにあります。最初に取得します。
- **containerを1つだけ見て判断する。** sidecarが原因の半分を持つ場合があります。すべてのstreamを読みます。
- **timestampなしでincident logを読む。** 発生順が推測になります。常にtimestampを付けます。
- **rotationの保持上限を超えるまで待つ。** 履歴が気付かないうちに消えます。早めに保存します。
- **eventと照合せずlogだけで診断する。** applicationの症状だけではplatform側の原因が分かりません。両方を使います。

## 試験のポイント

- kubectl logsでtail、since、timestampを指定する。
- crashloopの診断にprevious logを取得する。
- 依存関係に沿ってmulti-container streamを集める。
- logとeventを照合して因果関係を確認する。

## まとめ

- まず消えていくcrashの証拠を含め、変更前のcluster stateを読み取ります。
- **kubectl logsでcontainerのstdoutとstderrを読む。** containerはstdoutとstderrへlogを書き、runtimeが取得してkubectl logs pod -c containerから参照できるようにします。
- **Multi-container podでは情報が分散する。** sidecar、proxy、main containerはそれぞれ別のstreamに出力します。
- **Log rotationとretentionで履歴が制限される。** kubeletはcontainer runtimeと連携してcontainer logのrotationを管理します。retentionの制限値は設定可能でkubelet設定とruntime integrationに依存します。
- **Eventをlogと合わせてcluster上の因果関係を調べる。** probe failure、pull error、scheduling判断、eviction理由はeventに記録され、applicationの挙動はlogに記録されます。
- applyの成功だけではなく、describe出力やready数でcontrollerから見えるstateを証明します。
