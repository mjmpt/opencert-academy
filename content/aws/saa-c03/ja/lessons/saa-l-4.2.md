---
id: saa-l-4.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.2]
lang: ja
title: "コスト最適化コンピュート: 購入方式、Spot、Savings Plans、適正化"
summary: "実測需要に基づいてEC2購入方式を選び、料金commitmentと容量保証を区別します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/plan-types.html
    title: "AWS Savings Plans types"
    checked: 2026-12-23
    expect: ["compute savings plans", "ec2 instance savings plans", "fargate"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/ce-sp-usingPR.html
    title: "Using the Savings Plans utilization report"
    checked: 2026-12-23
    expect: ["utilization", "commitment"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ce/get-savings-plans-utilization.html
    title: "AWS CLI reference: get-savings-plans-utilization"
    checked: 2026-12-23
    expect: ["--time-period", "usedcommitment"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/spot-instance-termination-notices.html
    title: "Spot Instance interruption notices"
    checked: 2026-12-23
    expect: ["two minutes", "hibernation"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-reserved-instances.html
    title: "Reserved Instances for Amazon EC2 overview"
    checked: 2026-12-23
    expect: ["billing discount", "reserved instances"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-capacity-reservations.html
    title: "Amazon EC2 On-Demand Capacity Reservations"
    checked: 2026-12-23
    expect: ["availability zone", "capacity reservation"]
  - url: https://docs.aws.amazon.com/compute-optimizer/latest/ug/what-is-compute-optimizer.html
    title: "What is AWS Compute Optimizer?"
    checked: 2026-12-23
    expect: ["recommendations", "utilization metrics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 3つのコンピュートworkloadが1つの請求に載っている
出版社はEC2 web fleetを週を通して稼働させ、書籍発売時にworkerを追加し、checkpointから再開できるrendering jobを実行します。staging fleetは利用者がいない夜間にも動いています。財務部は、どの支出をcommitでき、どの費用を需要に応じて減らせるか尋ねています。運用ticketでは、変更後も発売時のtrafficを支え、rendering期限を守れる証拠が必要です。
:::

## 購入方式を変える前に基準需要を測る

各workloadについて時間別、月別の利用量を一覧にします。安定して対象となるcomputeと変動利用を分けます。AWS Compute Optimizerの推奨とCloudWatch dataから過大なresourceを探します。metricと観測期間を必ず確認します。月平均が低くても、毎回1時間だけ発生するpeakに対応するinstanceなら適正サイズの場合があります。実際のrequest構成でpeak時のlatency、throughput、resource pressureを集めます。先にworkloadを適正化し、今後も使うresourceをcommit対象にします。

staging fleetが予定された勤務時間しか使われないなら、自動start/stop時刻を見直し、例外時の担当者を決めます。EC2 instanceをstopするとinstance compute料金を止められますが、EBS volumeなど他resourceの料金は残ります。stagingで夜間batchやtestを実行する場合もあります。予定に含め、timezoneを記録し、必要なtestが期限内に終わるか検証します。放置されたstorageなどは別途見直します。

| 需要または制約 | 選択肢 | 確認事項 |
|---|---|---|
| 不確実または短期間のcompute | On-Demand | 実際の時間別利用と継続するbaselineの有無 |
| instance familyやRegionの変更を含む予測可能な支出 | Compute Savings Plans | 対象支出と時間commitmentに対するutilization |
| Region内の安定したEC2 family利用 | EC2 Instance Savings Plans | instance scopeとの一致と移行後のbaseline |
| 既存EC2 commitmentと一致する構成 | 該当するEC2 Reserved Instance | 課金属性とRegionalかzonalか |
| 中断に耐えられるworker | EC2 Spot Instances | checkpoint復旧とcapacity poolの分散 |
| 1つのAZで特定EC2属性のcapacityを保証 | 対応するOn-Demand Capacity Reservation | 利用可能capacity、配置、復旧要件 |

## 割引とcapacity予約を分ける

Compute Savings Plansは契約期間中、時間あたりの支出commitmentに基づいて対象のEC2、Fargate、Lambda利用をカバーします。EC2 Instance Savings Plansは選択したinstance familyとRegionにscopeされます。利用が条件と一致する範囲に割引rateが適用されます。対象利用が減っても未使用分のcommitmentは費用として残ります。低需要時間にも出版社が見込むbaselineでmodelを開始し、発売時にOn-Demand rateで残る利用を比較します。instance familyやRegionを変える計画も予測に含めます。

Savings Plansは対象利用にrateを適用します。復旧時に特定EC2構成を起動する必要があるなら、実際のAZ capacityを別に予約します。On-Demand Capacity Reservationは特定instance属性に対するcapacity機能です。EC2 Zonal Reserved Instanceは一致するscopeのcapacity reservationを含むことがあります。一方Regional Reserved Instanceは特定AZのcapacityを確保せず、課金上のbenefitを提供します。一方の目的を他の方式で満たす前に、accountのcommitment、可用性要件、instance matching規則を確認します。

演習で時間commitmentを通貨単位10とし、その1時間にSavings Plans rateで9.8使用したとします。utilizationは98%です。この値は、対象利用全体のうち何割に割引が適用されたかを示しません。後者を示すのはcoverageです。commitment utilizationが高くても、対象利用の相当部分がOn-Demand rateで課金される場合があります。両方のreportを追跡し、workloadごとの利用想定を見積もりに添えます。baselineを小さくし、急増分には割引が適用されないことを意図的に受け入れる方法もあります。

## 実際のreport期間のutilizationを読む

[Savings Plans utilizationガイド](https://docs.aws.amazon.com/savingsplans/latest/userguide/ce-sp-usingPR.html)でpercentageの測定方法を確認します。[AWS CLI utilization reference](https://docs.aws.amazon.com/cli/latest/reference/ce/get-savings-plans-utilization.html)には期間指定と応答fieldが記載されています。次の読み取り専用queryはtraining期間の集計値を表示します。Cost Explorerを利用できるprofileを持つcost-reporting accountを使います。APIの参照可能期間内で完了済みの日付へ変更します。開始日は含み、終了日は含みません。

```bash
aws ce get-savings-plans-utilization \
  --time-period Start=2026-12-01,End=2026-12-08 \
  --query 'Total.Utilization.{Used:UsedCommitment,Unused:UnusedCommitment,Percent:UtilizationPercentage}' \
  --output json
```

選択したaccountのdataに他teamと対象AWS serviceがすべて含まれるか記録します。web workloadが縮小していても別serviceの支出が残額を消費すると、集計値だけは良好に見えることがあります。reviewではcommitmentの実際の対象と、その消費が今後も続くかを特定します。同じreport scopeの連続期間を比較します。このlab queryは数値を読むだけで、料金commitmentを作成、購入、変更しません。

## Spot中断を再現し、結果あたりの費用を測る

停止と再開ができるrendering jobにSpotを使います。checkpointをdurable storageへ保存し、代替instanceが読み取れることを確認します。schedulerが許すなら互換性のあるinstance typeとcapacity poolを複数用意し、1つのpoolの中断でqueue全体が止まらないようにします。EC2はSpot instanceのstopまたはterminate前に通常2分のnoticeを送ります。その中断動作にhibernationを選ぶと、即時に開始します。noticeを受け取る余裕があることにcheckpoint policyを依存させません。

演習ではencoding jobの途中でworkerを1台失う状況を再現します。次のworkerが最後のcheckpointを復元し、中断なしの場合と同じ完成outputを生成するか確認します。やり直した作業時間とworker待ち時間を測ります。unit rateが低くても、再起動で期限を守れないなら適切ではありません。中断を許容しないrequestや処理には安定したcapacityを残します。

AWS Gravitonへの移行では、削減額を見積もる前にapplication architectureとbuild dependencyを試験します。LambdaまたはFargateへの移行では、同一workloadで実時間またはduration、resource、request数、capacity要件を比較します。service targetとchange windowも比較対象に含めます。完了した代表workloadと実際の消費で検証できると、費用見積もりが役立ちます。

:::exam-lens 予測可能な利用、中断耐性、capacity要件を合わせる
安定利用の実測値を商用commitmentと比較します。処理を再開できる場合にSpotを使い、その動作を測定します。特定AZのAWS capacityが必要な場面では、該当するcapacity保証方式を明示して確認します。
:::

## 契約日程に照らして購入判断を確認する

現行applicationの終了日、移行予定、財務部の承認予定日を記録します。移行期間の重複中に対象となる利用を予測します。旧環境の終了後にutilizationを再計算し、一時的な移行peakを根拠に複数年commitmentを結ばないようにします。料金commitmentを見直してもcapacity reservationが必要な需要は記録しておきます。
:::
