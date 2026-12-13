---
id: cka-l-2.4
exam: cka
lang: ja
title: "probeとrestart policyによる自己回復"
summary: "liveness、readiness、startup probeとrestart policyを使ってDeploymentを堅牢にします。"
---

## シナリオ

deadlockしたcontainerはTCP checkに通る一方、error応答を返し、podはServiceから外れません。Kubernetesは正常だと判断し、利用者には障害が続きます。管理者は実際のdependency状態を示すhealth endpointへHTTP readinessとliveness probeを設定します。自己回復機能はCKA curriculumに明記されており、probe設計が正常なfleetと機能しないpodを分けます。

## 押さえておく知識

### Readinessでtrafficを送るpodを決める

readiness probeはpodをService trafficの送信先にするか判断します。失敗するとcontainerを動かしたままendpointから除外し、回復時間を与えます。exec、HTTP GET、TCP socket、gRPCなどprobe typeを用途に応じて選びます。readinessはcritical dependencyを含め、applicationが実際にserviceを提供できるか確認します。事例のapplicationはhealth endpointでreadinessに失敗し、liveness restartより前にtraffic対象から外れます。initialDelaySeconds、periodSeconds、timeoutSeconds、successThreshold、failureThresholdで検知速度と安定性を調整します。

Readinessはtraffic対象を決めます。実際にserviceできるか正直に判定させます。

### Livenessが停止したcontainerをrestartする

liveness probeの失敗を受けてkubeletがcontainerをrestartし、restartPolicyに従います。livenessは外部dependency障害ではなく、内部deadlockを検出する必要があります。dependency障害まで検出すると、全podが一斉restartする可能性があります。管理者は簡潔な内部health endpointをlivenessに使い、より深いdependency状態をreadinessで確認します。pod level restart policyはJobとbare podの挙動も決めます。DeploymentはAlways、Jobは主にOnFailureまたはNeverを使います。describeに表示されるcontainer restart countからlivenessの動作を確認できます。

Livenessはcontainerを終了させます。restart stormを避けるため内部状態だけを浅く確認します。

### Startup probeで起動に時間をかけられる

JVM起動やcache warm-upに時間がかかるapplicationでは、簡単な時間設定のままだとbootstrap完了前にlivenessが失敗します。startup probeが最初に成功するまでlivenessとreadinessを無効にし、periodとfailureThresholdに応じた猶予を与えます。事例ではconnection poolのwarm-upが遅く、APIがrestart loopに入ったためstartup probeを追加します。startup成功後に他probeが有効になるという順序が重要です。試験taskではprobe fieldを設定し、logやdescribe出力でrestart挙動を確認します。

起動の遅いapplicationには、liveness判断より先にstartup probeを設定します。

### Probe用endpointは実態を返す必要がある

常にstaticなOKを返すhealth endpointでは、どのprobe typeでも障害を見つけられません。endpointはprobeの目的に応じてdeadlock flag、dependency接続、queue飽和などを正しく確認します。exec probeがapplication scriptを呼ぶ場合、image内にscriptがあり、短時間で終了する必要があります。遅いdependencyをtimeout内に確認しようとするとprobeが頻繁に失敗し、状態が振動します。管理者はhealth endpointの意味をprobeの役割に合わせ、load testで障害検知時間を確認します。自己回復は適切な検知とcontroller動作の設計であり、YAML fieldを追加するだけでは実現しません。

常にOKを返すendpointではprobeが機能しません。実際のlivenessとreadinessを反映します。

検証では、操作した記憶に頼らず、別のcommandでclusterの状態を読み取ります。deadlockしたpodを調べるにはkubectl getとkubectl describeを使い、採点対象のimage、replica数、ready数、endpoint、権限付与、conditionを確認します。controllerは非同期に状態を調整するため、APIが要求を受け付けた時点で完了とせず、rolloutとreadinessが落ち着くまで待ちます。周辺objectも確認します。selectorの誤ったService、誤ったPVにboundされたPVC、意図しないpodを選択するNetworkPolicyは、applyに成功しても機能しません。試験ではcontrollerから見える状態が採点の証拠であり、修正後の挙動が確認対象です。timestamp付きのkubectl出力をticketに記録します。

deadlockしたpodへの対応は、単一commandではなくclusterが望ましい状態に収束するまでの作業です。API serverがmanifestを受け付けても完了ではありません。controller、kubelet、cloud integrationが各自の処理を終えて、望ましい状態が実際の挙動に表れる必要があります。objectに応じて複数の確認方法を使います。DeploymentはReplicaSet数とrollout statusで確認します。ServiceはYAMLだけでなくDNS応答とEndpointSliceを確認します。storage claimはBound statusと、その後のpod mount成功を確認します。NodeはconditionがReadyに戻り、kubelet logに元の障害がないことを確認します。確認結果が食い違う場合は設定の意図ではなくcontrollerが示す実行時状態を基準とし、誤った情報を供給している設定元を直します。timestamp付きの出力を残し、同僚が説明なしで確認手順を再現できてから完了とします。そうすれば偶然成功した操作を根拠ある運用にできます。時間制限のある試験でも、前のtaskが収束していないまま次へ進む失点を防げます。まず短時間でできる読み取り専用確認を実施し、時間が許せば収束を続けて監視します。

## 実践手順

applicationの挙動に合わせてstartup、readiness、liveness probeを設定します。

1. 起動の遅いapplicationに大きなfailure thresholdを持つstartup probeを設定します。
2. dependency-aware healthを調べるHTTP readinessを設定します。
3. deadlockだけを検出する簡潔な内部livenessを設定します。
4. healthを意図的に壊し、endpoint除外後にrestartすることを確認します。
5. healthを復旧させ、endpointとrestart countが安定することを確かめます。

```yaml
readinessProbe:
  httpGet: {path: /ready, port: 8080}
  periodSeconds: 5
  failureThreshold: 3
livenessProbe:
  httpGet: {path: /live, port: 8080}
  periodSeconds: 10
  failureThreshold: 3
startupProbe:
  httpGet: {path: /live, port: 8080}
  periodSeconds: 2
  failureThreshold: 30
```

3つのprobeは同じportを使い、別pathと時間設定で異なる役割を担います。startupは最大60秒のwarm-upを許容し、その後に他probeが判断を始めます。readinessはtrafficからの除外を早めるため短い間隔で確認します。livenessはrestartが高くつくため、浅く遅い確認にします。describe出力とrestart countで各層の動きを確認します。

| Probe | 失敗時の動作 | Endpointが示すべき状態 |
|---|---|---|
| startup | 他probeを待機させる | bootstrapが最終的に完了したか |
| readiness | Service endpointから除外 | 現在trafficを処理できるか |
| liveness | containerをrestart | process内部が正常か |

## よくある落とし穴

- **常にOKを返すhealth endpoint。** probeが障害を検出しません。目的に応じた実状態を返します。
- **livenessが外部dependencyを確認する。** outage時にrestart stormになります。livenessは内部状態に限定します。
- **起動の遅いappにstartup probeがない。** Ready前にrestart loopへ入ります。bootstrapの猶予を設けます。
- **遅いendpointに短すぎるperiodを使う。** timeoutが続き状態が振動します。処理時間に合わせます。
- **readinessとlivenessを同じにする。** 異なる判断には異なるsignalが必要です。意味を分けます。

## 試験のポイント

- startup、readiness、liveness probeを設定する。
- probe typeとtimingをapplication挙動に合わせる。
- probeごとに実態を示すhealth endpointを設計する。
- 障害後のrestart countとService endpointを確認する。

## まとめ

- deadlockしたpodの修正前に、現在のcluster状態を読み取ります。
- **Readinessでtrafficを送るpodを決める。** readiness probeはService trafficを受けるpodを判定します。
- **Livenessが停止したcontainerをrestartする。** liveness failureによりkubeletがcontainerをrestartし、restartPolicyを適用します。
- **Startup probeで起動に時間をかけられる。** JVMやcacheの準備中にlivenessとreadinessが先走るのを防ぎます。
- **Probe用endpointは実態を返す必要がある。** 常にstaticなOK responseではprobeが機能しません。
- applyの成功だけではなく、describe出力やready数でcontrollerから見える状態を証明します。
