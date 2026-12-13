---
id: cka-l-5.3
exam: cka
lang: ja
title: "metricsとtopによるresource使用量の監視"
summary: "metrics server、kubectl top、describeの割り当て済みresource情報でnodeとpodの使用量を監視します。"
---

## シナリオ

userから遅いと報告されますが、CPU飽和、memory増加、特定podの過剰使用のどれが原因か分かりません。管理者はkubectl top nodesとpodsでmetricsを確認できるようにし、requestsとlimitsを照合して、requestの4倍を消費するpodを見つけます。resource監視はmetrics serverの運用を含むtroubleshooting competencyです。

## 押さえておく知識

### Metrics serverがresource metricsを提供する

metrics serverはkubeletのsummary dataを集約し、kubectl topとHPAのutilisationを支えるmetrics.k8s.io APIに提供します。定期的にkubeletをscrapeするため、値には数秒から1分ほどの遅れがあります。metricsが利用できない場合、top commandはmetrics not availableのerrorになります。通常はkube-systemに標準manifestをapplyして導入し、kubelet scrapingのTLS設定を行います。このシナリオではkubectl topの結果を信頼する前にmetrics server podがReadyか確認します。resource監視ではmetricsの流れが存在することと鮮度の限界を理解する必要があります。

topのdataはmetrics pipelineと同程度に新しいだけです。最初にpipelineを確認します。

### kubectl topで使用量の多い対象をすぐに特定する

kubectl top nodesはnodeのCPUとmemory使用量をcapacityに対する割合で比較し、使用量順に表示します。kubectl top pods -n namespaceはnamespace内のpod使用量を表示し、--sort-byで並べ替えられます。このシナリオではproduction namespaceを並べ、requestを継続的に超える過剰なpodを見つけます。requestsと比較すると競合のriskが分かり、limitsと比べるとthrottlingやkillの可能性が分かります。top出力にnodeの割り当て済みresourceをdescribeで確認した結果を合わせると、需要と予約を比較できます。試験ではtopの読み取りとresource fieldの解釈が問われます。

まず多い順に並べ、次にrequestと比較して解釈し、その後に対処します。

### describeの割り当て済みresourceに予約量が表示される

kubectl describe nodeの末尾には、各podのrequestとlimitの合計がnode allocatableとともに表示されます。現在の使用量が低くてもovercommitのriskが分かります。schedulingのlessonで扱ったResourceQuotaとLimitRangeも、ここでは診断の背景情報になります。管理者はpressure eventが起きる前に、nodeの予約量が安全な範囲を超えていることを発見します。監視では稼働中の使用量と予約capacityを合わせて見ます。同じfleetを異なる観点で見るrisk情報です。

使用量は今の負荷を示します。予約量は将来のpressureを予測します。両方を確認します。

### 監視結果から対象を絞って対処する

過剰なpodではrequestを実態に合わせるかCPU limitを調整します。nodeが飽和していればcapacity追加または再配置を判断します。memoryの増加傾向からleakを疑う場合はlogやheap profileを調べます。このシナリオでは過剰なpodのrequestを実測に合わせ、topの値が新しい予約量に対して正常化する様子を確認します。対処につながらない監視は、単なる情報収集です。CKA taskでは使用状況を再現し、最も多く使う対象を特定してresourceを修正することが求められ、cluster stateで採点されます。

監視結果はrequest、limit、または配置の変更につなげます。そうしなければ飾りにすぎません。

検証では、実行したapplyを記憶に頼るのではなく、2つ目のcommandでcluster stateを読み返します。原因が分からない遅延の場合、kubectl getとkubectl describeでobjectを確認し、採点対象のfield、たとえばimage、replica数、ready数、endpoint、binding、conditionを調べます。APIが受け付けたからといってclusterが収束したと決めつけず、rolloutとreadinessが落ち着くまで確認します。controllerは非同期にreconcileし、試験のsnapshotはready stateを待つためです。関連objectも確認します。selectorが誤ったService、誤ったPVにbindされたPVC、誤ったpodを選択するNetworkPolicyは、applyに成功しても期待する動作になりません。performance試験ではcontrollerから見えるstateだけが証拠となり、graderが修正後の挙動をsimulateするため、timestamp付きのkubectl出力をticketに記録します。原因が分からない遅延を単一commandではなく収束の問題として扱います。API serverがmanifestを受け付けたのは開始の合図であり、完了ではありません。望ましいstateが観測可能な挙動になるまで、controller、kubelet、cloud integrationがそれぞれreconciliationを行う必要があります。objectの種類に合わせて、別の情報源を使った確認を組み立てます。DeploymentはReplicaSet数とrollout statusで収束を確認します。ServiceはService YAMLだけで判断せず、DNS応答とEndpointSliceで確かめます。storage claimはBound statusとpod mountの成功を順に確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。情報源が食い違う場合は、設定上の意図よりcontrollerから見えるruntime stateを優先し、誤った表示を生んでいるsource layerを修正します。timestamp付きcommand出力をticketに記録し、説明を聞かなくてもpeerが同じ確認を再現できるようにしてから完了を宣言します。この手順により、偶然成功したapplyを根拠ある運用に変えられます。また時間制限のあるperformance試験では、前のtaskが収束していないのに次へ進むという最も大きな失敗を防げます。時間が限られているときは、まず短時間でできるread-onlyの確認を実施し、次に時間のかかる収束の監視を行います。これにより、時間配分を決める前に部分的な進捗を証拠として残せます。

## 実務での使い方

稼働中の使用量から最も負荷の高いworkloadを見つけて修正します。

1. kubectl top nodesでmetrics serverが動作していることを確認します。
2. production namespace内でCPUとmemoryのpodを使用量順に並べます。
3. 使用量の多いpodとrequest、limitを比較します。
4. 過剰なpodのresource量を調整し、schedulingの再評価を監視します。
5. nodeの割り当て済み予約量が妥当な範囲に戻ったことを確認します。

```bash
kubectl top nodes
kubectl top pods -n production --sort-by=cpu
kubectl top pods -n production --sort-by=memory
kubectl describe node node2 | grep -A8 "Allocated resources"
```

top nodesでcluster全体の飽和状況を確認してからpod単位の原因を探します。並べ替えたpod一覧から過剰なconsumerを特定します。割り当て済みresourceのdescribe出力から、現在の使用量だけでなく将来のscheduling問題も予測できます。調整により予約量を実測に合わせ、cluster stateに反映されたところで監視を完了します。

| View | 分かること | 見えないこと |
|---|---|---|
| top nodes | fleetの飽和状況の順位 | workloadごとの原因 |
| top pods | consumerの順位 | 予約量の合計 |
| describe allocated | 予約量とallocatableの比較 | 稼働中のusage spike |
| HPA metrics | scalingに使う値 | 長期的な傾向 |

## よくある落とし穴

- **古いtop出力を信じる。** pipelineの遅れでpeakの判断を誤ります。鮮度を確認します。
- **一度のsampleでresource量を調整する。** 一時的なpeakは判断を歪めます。継続して計測します。
- **予約量を無視する。** 使用量が落ち着いていてもovercommitしている場合があります。describe末尾を読みます。
- **監視だけして対処しない。** 順位をspecの変更につなげます。確認結果に基づいて調整します。
- **pod負荷をnodeのせいにする。** 順位からconsumerを特定できます。最初にworkloadを修正します。

## 試験のポイント

- metrics serverとkubectl topを使って確認する。
- nodeとpodのresource consumerを順位付けする。
- 使用量をrequestとlimitに照らして解釈する。
- 実測結果に基づいてworkloadのresource量を調整する。

## まとめ

- まず原因が分からない遅延について、変更前のcluster stateを読み取ります。
- **Metrics serverがresource metricsを提供する。** metrics serverはkubeletのsummary dataを集約し、metrics.k8s.io APIに提供します。
- **kubectl topで使用量の多い対象をすぐに特定する。** kubectl top nodesはnodeのCPUとmemory使用量をcapacityに対する割合で比較し、使用量順に表示します。
- **describeの割り当て済みresourceに予約量が表示される。** kubectl describe nodeの末尾には、各podのrequestとlimitの合計がnode allocatableとともに表示されます。現在の使用量が低くてもovercommitのriskが分かります。
- **監視結果から対象を絞って対処する。** 過剰なpodではrequestを実態に合わせるかCPU limitを調整します。
- applyの成功だけではなく、describe出力やready数でcontrollerから見えるstateを証明します。
