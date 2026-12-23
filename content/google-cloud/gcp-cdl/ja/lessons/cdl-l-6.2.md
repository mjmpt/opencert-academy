---
id: cdl-l-6.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-6.2]
lang: ja
title: "現代的な運用: オブザーバビリティ、信頼性、回復力、ゴールデンシグナル、SRE"
summary: "Google Cloud Observability のツール、オペレーショナルエクセレンス、信頼性と高可用性、回復力のあるインフラストラクチャとプロセスの設計方法、4つのゴールデンシグナル、そして SLI、SLO、SLA を説明します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/stackdriver/docs
    title: "Google Cloud Observability documentation"
    checked: 2026-11-24
    expect: ["Observability"]
  - url: https://cloud.google.com/monitoring/docs/monitoring-overview
    title: "Cloud Monitoring overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Monitoring"]
  - url: https://cloud.google.com/logging/docs/overview
    title: "Cloud Logging overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Logging"]
  - url: https://cloud.google.com/trace/docs/overview
    title: "Cloud Trace overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["latency"]
  - url: https://cloud.google.com/profiler/docs/about-profiler
    title: "About Cloud Profiler (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Profiler"]
  - url: https://cloud.google.com/stackdriver/docs/solutions/slo-monitoring
    title: "Concepts in service monitoring (Google Cloud Observability documentation)"
    checked: 2026-12-23
    expect: ["slo", "error budget"]
  - url: https://cloud.google.com/architecture/framework/reliability
    title: "Well-Architected Framework: Reliability pillar (Google Cloud)"
    checked: 2026-11-24
    expect: ["reliability"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 土曜の夕食ピークに40分の停止
food delivery appが土曜の夕食ピークに40分停止し、online上で苦情が広がりました。on-call engineerは最初の25分を、どのmicroserviceが故障したか探すことに費やしました。logは複数VMに散らばり、共通dashboardがありませんでした。incident後、engineering VPは3つの目標を示します。顧客がSNSに投稿する前に問題を検出すること、合意した信頼性目標を設定すること、単一障害で注文全体が止まらないserviceを設計することです。
:::

## Google Cloud Observability: 5つの連携tool

**Google Cloud Observability**はmetric、log、trace、profile、errorを一つの運用platformに集約します。

| Observability tool | 答える診断の問い | incidentでの利用例 |
|---|---|---|
| **Cloud Monitoring** | 今serviceは健全か。pageすべきか | dashboard、uptime check、**SLO alert** |
| **Cloud Logging** | いつ、どのeventが起きたか | service横断の検索可能なcentral log |
| **Cloud Trace** | 分散callのどこでlatencyが生じたか | 遅い外部payment API hopを特定 |
| **Cloud Profiler** | どのcode functionがCPU / memoryを使うか | 低overheadでhotspotを継続最適化 |
| **Error Reporting** | 新規または急増したcrashはどれか | stack traceをまとめregressionをalert |

## 信頼性、回復力、4つのgolden signal

**Operational excellence**はautomation、明瞭なrunbook、blamelessなincident学習でsystemを改善し続けます。**Reliability**は期待する機能を一貫して提供すること、**high availability**はsingle point of failureを減らし停止を最小化することです。

回復力あるinfrastructureには4つのpatternがあります。**Redundancy**は複数zoneで稼働、**replication**はzone / region間にstandby copyを維持、**scalable infrastructure**はload balancingとautoscalingでburstを吸収、**tested separate backup**は削除、破損、ransomwareから復旧する仕組みです。replicationは誤った変更も複製するためbackupの代用になりません。

Googleの**Site Reliability Engineering（SRE）**は利用者向けserviceを4つの**golden signal**で測ります。

- **Latency**: requestを返すまでの時間。成功requestと失敗requestのlatencyを別に追います。
- **Traffic**: demandの量。1秒あたりrequest、同時checkoutなど。
- **Errors**: 失敗requestの割合。HTTP 5xx、timeout、誤ったpayloadなど。
- **Saturation**: 重要resourceがlimitにどれだけ近いか。CPU、memory、disk I/O、queue depthなど。

## DevOps、SRE、SLI、SLO、SLA、error budget

**DevOps**は開発と運用を連携させ、速く信頼できるdeliveryを目指します。**SRE**は定量的な信頼性合意を使い、software engineeringを運用課題へ適用します。利用者が成功したかを示すSLIを決めるときは、requestの母数、成功条件、計測windowを明確にします。例えばHTTP 2xx率だけでは遅いresponseを成功と数えるため、latency条件も加えます。SLOはそのSLIに対する目標を、期間とともに表します。

| 用語 | 平易な意味 | 主な利用者 | delivery例 |
|---|---|---|---|
| **SLI**（Indicator） | service healthの定量測定 | engineering | 500 ms未満で完了するHTTP 2xx order callの割合 |
| **SLO**（Objective） | rolling期間の内部信頼性目標 | engineering、product | 直近30日間の有効な注文リクエストの99.9%が基準を満たす |
| **SLA**（Agreement） | remedy / creditを伴う顧客契約 | 顧客、legal | 30日間の有効な注文リクエストの99.5%が同じ基準を満たす |

SLOを意図的に**100%未満**にすると、許容する停止や失敗の範囲である**error budget**ができます。例として0.1%です。budgetが残る間はfeatureを速くreleaseし、重大incidentで使い切ったら危険なlaunchを止めてreliability改善へ投資します。

## live incidentでObservability toolを連携する

本番停止時にengineerが一つのtelemetry paneだけを見ることは稀です。各**Google Cloud Observability** serviceが次のtriage質問に答えます。

1. **Cloud Monitoring**がgolden signalまたは**SLO burn rate**のthreshold超過をalertし、顧客影響を確認してon-callを呼び出します。
2. **Error Reporting**が同じstack traceをまとめ、直近deploy後に新しいexceptionが急増したかを示します。
3. **Cloud Trace**がmicroservice、DB、外部API間のrequest timingを示し、latencyを増やしたhopを特定します。
4. **Cloud Logging**がroot cause確認に必要なstructured event payload、request ID、IAM audit contextを提示します。
5. **Cloud Profiler**が低overheadで継続実行され、peak時の遅延や費用増につながるCPU loop、memory leakを探します。

個別VMからlogを中央の**Cloud Logging**へ集めると、複数serverへSSHする代わりに一つのconsoleから全serviceをqueryでき、incident対応の貴重な時間を節約します。

## architectureとteam cultureの両方にresilienceを組み込む

技術的redundancyはhardware faultを処理します。stateless computeを**複数zone**へ分散すれば単一zoneの停止に耐え、DBを**zoneまたはregion間**でreplicateすれば可用性を高め、**Cloud Load Balancingとautoscaling**でtraffic急増を吸収します。しかし**replicationだけではbackupの代わりになりません**。誤った `DROP TABLE` やransomwareがlive rowを壊すと、同期replicaも誤りをすぐ複製します。別に保存し、自動化し、**定期restore test済みのbackup**を保ちます。

同様に重要なのは運用processです。alert内に03:00のon-call担当が対処commandをすぐ見つけられる簡潔な**runbook**を置き、持続可能な**on-call rotation**を行います。**staged rollout**（canary / blue-green）と、個人を責めずsystem改善に集中する**blameless post-incident review**も実施します。

## error budgetがproductとengineeringをそろえる理由

エラーバジェットは、指標と同じ単位で表します。30日間の稼働時間を基準とする99.9%の目標では、許容停止時間は約43分です。一方、リクエストを数える99.9%の目標では、有効なリクエストのうち基準を外れてよい割合が0.1%です。アクセスが集中する時間帯の8分間の障害は、深夜の長い障害より多くの予算を消費することがあります。予算を使い切った場合の対応は事前に合意します。

engineering、product、executiveが見る共通の**reliability dashboard**を用意します。weekly release planningでSLI傾向、30日error budget残量、golden signal alert、blameless reviewのfollow-upを確認します。visibilityに四半期のfailover drillとrunbook更新を組み合わせると、operational excellenceが速く安全なreleaseを支えます。

## `order-api`のObservabilityとresilienceを再構築する

```text
Service: order-api
  SLI:  Eligible order requests returning HTTP 2xx in < 500 ms / all eligible order requests
  SLO:  At least 99.9% meet that indicator over the latest 30 days
  SLA:  At least 99.5% meet the same indicator over 30 days

Golden signal alerting (Cloud Monitoring):
  Latency    p95 > 800 ms for 5 min     -> page on-call
  Errors     5xx > 1% for 5 min         -> page on-call
  Traffic    drop > 50% vs. last week   -> page on-call (possible upstream outage)
  Saturation CPU > 85% or deep queue    -> ticket for scaling review

Resilience:
  3-zone load-balanced deployment with autoscaling; standby DB + tested daily backups
  Blameless post-incident review within 48 hours of every page
```

翌月、決済の応答が遅くなりました。**Cloud Trace** で遅延の原因となった決済事業者を特定し、当番の担当者が予備の事業者へ切り替えました。障害は8分間続き、遅延または失敗した注文が800件増えました。直近30日間の有効なリクエストは200万件で、SLOが99.9%なら基準を外れてよいのは2,000件です。すでに1,000件を記録していたので、残りは200件です。障害時間は記録し、このエラーバジェットはリクエスト数で評価します。

:::predict product ownerが内部SLOを100.0% uptimeにし、外部SLAもSLOと同じ値にしたいと言います。SRE teamが両方を避ける理由は何ですか？
**100% reliabilityは実現できず、feature velocityを止めます。** すべてのreleaseにriskがあるためです。また、**SLAを内部SLOより緩く保つ**と、契約上の金銭penaltyが発生する前にengineeringが問題を修正するwarning bufferを持てます。
:::

:::warning noiseの多いmetricへのalertは顧客停止を見えにくくする
on-callを呼び出すのは**顧客影響のあるgolden signalとSLO burn rate**に限定し、軽微なbackground CPU変動ではpageしません。backupの**月次restore test**も省略しません。未検証backupは必要なとき失敗することがあります。
:::

:::exam-lens cdl-6.2で問われること
**Google Cloud Observability**の5 tool（Monitoring、Logging、Trace、Profiler、Error Reporting）、4 golden signal（latency、traffic、errors、saturation）、**SLI、SLO、SLA**の違い、feature速度とreliabilityを調整する**error budget**を説明します。
:::
