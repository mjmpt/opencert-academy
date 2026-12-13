---
id: cka-l-2.1b
exam: cka
lang: ja
title: "Deploymentのrollbackとrollout履歴の確認"
summary: "kubectl rollout undoで失敗したrolloutを戻し、履歴を確認してrolloutを安全にpauseします。"
---

## シナリオ

canary imageはreadiness checkに通りましたが、実際のtrafficでは誤った応答を返します。release managerにはbuildし直す時間はなく、数分以内に前versionへ戻す必要があります。kubectl rollout historyでrevision 3が不良release、revision 2が正常と分かります。undoは同じrolling機構でrevision 2へ戻します。rollbackに慣れていれば、障害時も落ち着いて復旧できます。

## 押さえておく知識

### 履歴に各rollout revisionが残る

templateを変更するたびに、ReplicaSetの状態を記録したrevisionが作られます。kubectl rollout historyは、annotationやset commandで変更理由が記録されていれば併せて表示します。revision番号は増加し、rollback自体も古いtemplateを指す新しいrevisionを作ります。controllerは既定でrevisionHistoryLimitの範囲、通常10個のReplicaSetを保持し、etcdやobjectの増加を抑えます。履歴はreleaseと稼働中templateをつなぐ監査記録です。変更理由をannotationに残すと、数か月後のincidentでも履歴を読みやすくできます。

履歴はreleaseの監査証跡です。変更理由は覚えているうちに記録します。

### Undoで正常なtemplateを再適用する

kubectl rollout undo deployment/nameは直前のrevisionに戻します。直前のrevisionも正常とは限らない場合は--to-revision=Nを使います。undoは古いtemplateへ向かう通常のrolling updateを実行し、strategyとreadiness gateを守ります。podが瞬時に入れ替わるわけではなく、readinessを待って収束します。事例ではcontainer自体は正常でもbusiness probeが失敗したため、revision 3からrevision 2へ戻します。rollout statusを見て旧podが戻りendpointが安定することを確認します。undoはimageだけでなくresource、probeを含むtemplate全体を復元するため、imageを手作業で戻すより安全です。

undoはimageだけでなくtemplate全体を復元します。手動でimageを編集するより優先します。

### Pauseで進行中のrolloutを止める

kubectl rollout pauseはcontrollerの進行を途中で止めます。半分だけ更新したfleetを調査したり、完了前にprobe failureを調べたりするときに使います。resumeすると目標templateに向かって処理を再開します。pauseはrollbackではなく、一時停止です。undoと併用すると、混在状態のfleetを安定させながら判断できます。Deployment status conditionにはpause中のProgressing状態が示されます。試験taskではpauseしてReplicaSetを調べ、resumeまたはundoする場合があります。command暗記ではなくcontroller状態の理解が問われます。

pauseは止め、undoは戻します。混同するとincident対応に時間を使います。

### 失敗rolloutはconditionで停止する

Progress deadline exceeded conditionはReplicaSetが収束できないrolloutを示します。image pull error、probe failure、podを配置できない状態などが原因です。pipeline内のkubectl rollout statusはtimeoutまで待機し、停止を報告します。describeに理由が表示され、pod eventから原因を調べられます。probeやimageを修正すれば同じrolloutを続けられます。undoすればその変更を破棄できます。事例ではreadiness probe timeoutでrolloutが止まりました。applicationの変更そのものが誤っていたためundoします。conditionを読むと、修正して前進するかrollbackするか判断できます。

deadline conditionは進捗停止を示します。理由はpod eventで調べます。

検証では、操作した記憶に頼らず、別のcommandでclusterの状態を読み取ります。不良canaryのrollbackではkubectl getとkubectl describeを使い、採点対象のimage、replica数、ready数、endpoint、権限付与、conditionを確認します。controllerは非同期に状態を調整するため、APIが要求を受け付けた時点で完了とせず、rolloutとreadinessが落ち着くまで待ちます。周辺objectも確認します。selectorの誤ったService、誤ったPVにboundされたPVC、意図しないpodを選択するNetworkPolicyは、applyに成功しても機能しません。試験ではcontrollerから見える状態が採点の証拠であり、修正後の挙動が確認対象です。timestamp付きのkubectl出力をticketに記録します。

不良canaryのrollbackは、単一commandではなくclusterが望ましい状態に収束するまでの作業です。API serverがmanifestを受け付けても完了ではありません。controller、kubelet、cloud integrationが各自の処理を終えて、望ましい状態が実際の挙動に表れる必要があります。objectに応じて複数の確認方法を使います。DeploymentはReplicaSet数とrollout statusで確認します。ServiceはYAMLだけでなくDNS応答とEndpointSliceを確認します。storage claimはBound statusと、その後のpod mount成功を確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。確認結果が食い違う場合は設定の意図ではなくcontrollerが示す実行時状態を基準とし、誤った情報を供給している設定元を直します。timestamp付きの出力を残し、同僚が説明なしで確認手順を再現できてから完了とします。そうすれば偶然成功した操作を根拠ある運用にできます。時間制限のある試験でも、前のtaskが収束していないまま次へ進む失点を防げます。まず短時間でできる読み取り専用確認を実施し、時間が許せば収束を続けて監視します。

## 実践手順

問題のあるreleaseをrollbackし、前templateでtrafficを処理できることを確認します。

1. 品質管理対象のreleaseではchange cause annotationを記録します。
2. application応答が壊れるimageをdeployします。
3. rollout historyを読み、最後の正常revisionを特定します。
4. そのrevisionへundoし、rollout statusで収束を監視します。
5. endpointが正しい応答を返し、履歴にrollback revisionが記録されたことを確認します。

```bash
kubectl rollout history deployment/api
kubectl rollout history deployment/api --revision=2
kubectl rollout undo deployment/api --to-revision=2
kubectl rollout status deployment/api
kubectl get rs -n production
```

rollback commandを実行する前に履歴でrevision 2が正常templateと確認します。revision 3が不良なので、単に直前のrevisionではなく対象を明示します。rollout statusでreadiness gateを通じた収束を見守ります。ReplicaSet一覧で旧templateのpodが必要数まで戻ったことを確認し、serviceの復旧を確かめます。

| command | 効果 | 使用場面 |
|---|---|---|
| rollout history | revisionと変更理由を表示 | rollback判断の前 |
| rollout undo | 前templateへ戻す | productionでrelease不良 |
| rollout undo --to-revision | 指定revisionへ戻す | 直前revisionも不良 |
| rollout pause/resume | rolloutを停止または再開 | fleetの混在状態を調査 |

## よくある落とし穴

- **imageを手で戻す。** template全体が記録状態からずれます。undoを使います。
- **履歴を読まずundoする。** 直前versionも不良かもしれません。正常revisionを先に確認します。
- **podが即座に入れ替わると思う。** rollbackもprobeを通じて収束します。statusを監視します。
- **change cause annotationを省く。** 後から履歴を解読することになります。release時に記録します。
- **障害時にpauseだけする。** 不良templateのpodはtrafficを処理し続けます。変更が誤りなら戻します。

## 試験のポイント

- rollout historyとchange causeを確認する。
- Deploymentを直前または指定revisionへundoする。
- 調査のためrolloutをpause、resumeする。
- conditionとeventから停止rolloutの原因を調べる。

## まとめ

- 不良canaryをrollbackする前に、現在のcluster状態を読み取ります。
- **履歴に各rollout revisionが残る。** templateを変更するたびにReplicaSet snapshotを記録するrevisionが作られます。
- **Undoで正常なtemplateを再適用する。** kubectl rollout undo deployment/nameは前revisionへ戻します。
- **Pauseで進行中のrolloutを止める。** kubectl rollout pauseはcontrollerの進行を一時停止し、途中の状態を調査できます。
- **失敗rolloutはconditionで停止する。** Progress deadline exceededはimage pull error、probe failure、配置不能などによる収束停止を示します。
- applyの成功だけではなく、describe出力やready数でcontrollerから見える状態を証明します。
