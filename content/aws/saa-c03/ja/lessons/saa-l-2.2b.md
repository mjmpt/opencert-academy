---
id: saa-l-2.2b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: ja
title: "災害復旧戦略: RPO、RTO、4つのDR方式"
summary: "復旧方式を選び、Region演習で復旧pointとservice復旧時間を検証します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/disaster-recovery-options-in-the-cloud.html
    title: "Disaster recovery options in the cloud"
    checked: 2026-12-23
    expect: ["pilot light", "warm standby", "backup and restore"]
  - url: https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/business-continuity-plan-bcp.html
    title: "Business continuity plan (BCP)"
    checked: 2026-12-23
    expect: ["recovery time objective", "recovery point objective"]
  - url: https://docs.aws.amazon.com/drs/latest/userguide/what-is-drs.html
    title: "What is AWS Elastic Disaster Recovery?"
    checked: 2026-12-23
    expect: ["disaster recovery", "recovery instances"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/restore-testing.html
    title: "AWS Backup restore testing"
    checked: 2026-12-23
    expect: ["restore testing plan", "validation"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/backup/describe-restore-job.html
    title: "AWS CLI reference: backup describe-restore-job"
    checked: 2026-12-23
    expect: ["--restore-job-id", "validationstatus"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/dns-failover.html
    title: "Configuring DNS failover"
    checked: 2026-12-23
    expect: ["health check", "failover"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 予約サービスは1時間以内に復旧する必要がある
病院グループはフランクフルトで予約サービスを運営しています。業務側はリージョン障害に備えて、目標復旧時点を5分、目標復旧時間を1時間に設定しました。現在のbackupは毎晩実行され、フランクフルトに残っています。復旧責任者は方式を選び、復元した予約を最初から最後まで計測し、新規予約を受け付けてもよい時刻を受付担当者へ伝える必要があります。
:::

## 復旧siteを設計する前に2つの時間目標を定義する

目標復旧時点(RPO)は、業務が許容するデータ損失を中断前の時間幅で表します。模擬障害が14:00 UTCに始まる場合、5分の目標では少なくとも13:55までの変更を復旧します。復旧databaseに13:57のrecordがあっても、それ以前のtransactionがすべてそろっている証拠にはなりません。training dataに順序付きmarkerを入れ、復旧可能な最新時点と欠落を調べます。予約内容と、予約を完了するために必要な関連eventも確認します。

目標復旧時間(RTO)は、中断から合意済みservice levelで復旧するまでの許容経過時間です。同じ例では、operatorが14:06にalarmへ気付いても14:00から計測します。障害検知、判断、resource準備、application確認、clientのサービス復帰を含めます。必要な負荷の下で、復旧Regionから予約workflowが初めて完了した時刻を記録します。databaseがavailableになった時刻は、そのtimelineの一工程です。

目標それぞれの対象範囲も記録します。予約serviceは1時間で戻す一方、reminder emailは半日遅らせてよい場合があります。そのqueueには独自の復旧要件と再生手順が必要です。Region障害では、復旧teamが使うinfrastructure定義、application image、identity設定、runbookも復旧環境から参照できる必要があります。

## どの程度を事前に稼働させるか決める

[AWS disaster recovery whitepaper](https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/disaster-recovery-options-in-the-cloud.html)で4つの構成を比べます。実際のRTOとRPOはworkloadによって異なります。演習で測定し、実装が目標を満たすか判断します。

| 戦略 | 障害前にあるもの | 利用者へ提供するまでの作業 |
|---|---|---|
| backup and restore | 復旧可能なdataとstackを再作成する手段 | dataをrestoreし、environmentをdeployしてapplicationを試験してから利用者を誘導する |
| pilot light | replicate済みdataと受け入れ用のcore infrastructure | application componentをdeployまたはstartし、復旧dataを利用可能にしてscaleする |
| warm standby | 縮小capacityで稼働する完全なenvironment | 復旧時のdata accessを整え、本番需要までcapacityをscaleする |
| multi-site active/active | 複数siteがすでに本番trafficを処理 | 確立済みwriteと整合性設計に基づいてcapacityとtrafficを切り替える |

pilot lightではrequest処理前に起動する必要があるapplication componentが残ります。warm standbyは縮小capacityですでにrequestを処理できます。single-writer databaseなら、通常のwriterをprimary Regionに置いたままstandbyでreadやhealth checkを実行できる場合があります。完全なstandbyと見なす前に、必要なwrite pathをどう利用可能にするか確認します。予約受付前にreplicaをpromoteする必要があるなら、その時間も復旧依存関係として計測します。multi-site active/activeにはwrite ownershipの明示、またはapplicationの並行更新modelに対応するdata layerが必要です。2 Regionへtrafficを送るだけでは同じ予約への同時変更は解決しません。

病院ではpilot lightの計測結果とstandby fleetの費用を比較します。dataをすでにreplicateしており、訓練でcapacityを20分でdeployできても、残りのworkflowも時間を測ります。判断に10分、data復旧に10分、client確認に20分かかれば、訓練の合計はちょうど1時間です。判断ごとの担当者と時刻をrunbookへ記録します。pilot lightの起動が繰り返し遅い、または不安定なら縮小standbyを維持します。

AWS Elastic Disaster Recoveryはsource server dataをstaging areaへ継続replicateし、必要なときrecovery instanceを起動できます。復旧単位がserverの場合に役立ちます。共有serviceへのaccessやtraffic到達方法を含む、復旧stackのdependencyを測定します。AWS Backupはschedule backupと対応するcopy/restore処理を自動化できます。replicationはcopyを最新に保ちますが、誤削除も伝播することがあります。recovery pointには確認と復元が可能な過去状態が残ります。

## restore試験記録を読み、applicationを確認する

AWS Backupの[restore testing](https://docs.aws.amazon.com/aws-backup/latest/devguide/restore-testing.html)は対応resourceのrecovery pointからrestoreをscheduleできます。jobと完了時刻を記録し、任意のvalidationで復元dataが検査を通ったか報告できます。sandboxに既存restore testing jobがある場合、jobと同じRegionで確認します。次のcommandは[AWS CLI reference](https://docs.aws.amazon.com/cli/latest/reference/backup/describe-restore-job.html)を使ってfieldを選択表示します。例示job IDを置き換えてください。読み取り専用操作です。

```bash
restore_job_id='11111111-2222-4333-8444-555555555555'
aws backup describe-restore-job --region eu-west-1 \
  --restore-job-id "$restore_job_id" \
  --query '{Status:Status,ValidationStatus:ValidationStatus,CreationDate:CreationDate,CompletionDate:CompletionDate}' \
  --output json
```

jobの作成と完了時刻を記録します。validationが送信されていれば、実dataの検査結果と併せて確認します。validation時間切れでtest resourceがcleanup対象になる前に、隔離された復元resourceで検査します。synthetic予約dataを使います。既知のmarker recordがあること、schedule applicationで開けること、test resourceが対応するなら使い捨て予約を作成して読み戻せることを確認します。復元recordのtimestampと予約成功時刻を演習記録に残します。

jobが成功してvalidationが失敗した場合、data選択、dependency不足、application設定のどこに問題があるかvalidation evidenceから調べます。application確認前にtest job自体が失敗することもあります。その場合はrestore job errorを記録し、必要resource設定とrecovery pointを次回試験と比較します。

## Region演習の結果を計算する

この模擬訓練ではAWS disaster recovery patternを病院のticketに当てはめます。timestampは架空の1回のrehearsalから得た観測値で、AWS serviceの復旧時間を予測するものではありません。

```oca-walkthrough
{
  "id": "saa-l-2-2b-dr-exercise",
  "mode": "flow",
  "platform": "AWS",
  "title": "2つの復旧目標を測る",
  "caption": "AWS disaster recovery whitepaperに基づく病院の模擬訓練。",
  "trademark": "AWS is a trademark of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "nodes": [
    {
      "id": "outage",
      "label": "障害",
      "sub": "14:00 UTC"
    },
    {
      "id": "data",
      "label": "復旧ポイントを確認",
      "sub": "13:56 UTC"
    },
    {
      "id": "ready",
      "label": "復旧endpointを開く",
      "sub": "14:46 UTC"
    },
    {
      "id": "client",
      "label": "利用者の予約を完了",
      "sub": "14:52 UTC"
    }
  ],
  "steps": [
    {
      "label": "RTOの計測を開始",
      "note": "中断は14:00 UTCに始まります。検知と承認にかかった時間も測定に含めます。",
      "activeNodes": [
        "outage"
      ]
    },
    {
      "label": "復旧データを測定",
      "note": "検証済み復旧ポイントは13:56 UTCです。4分の差は5分のRPOを満たします。",
      "activeNodes": [
        "data"
      ]
    },
    {
      "label": "復旧endpointを確認",
      "note": "14:46 UTCに復旧Regionでwriteを確認し、traffic切替を有効にします。",
      "activeNodes": [
        "ready"
      ]
    },
    {
      "label": "サービス復旧を測定",
      "note": "14:52 UTCに外部probeが合意したservice levelで予約を完了します。52分のRTOは1時間の目標を満たします。",
      "activeNodes": [
        "client"
      ]
    }
  ]
}
```

利用者をrouteする前に、選択したpoint-in-time、write可能endpoint、継続するdependencyを確認します。通常のDNS resolverを使うclientからRoute 53変更をrehearseします。clientによっては以前のDNS応答をcacheしています。障害後に旧primaryへの予約writeをどう防ぐか、trafficを戻す前に受理済みwriteをどう照合するかも確認します。site readinessにはapplication capacity、関連Region service quota、復旧経路上のpartner access controlが含まれます。

後の演習でservice復旧に43分、復旧pointが13:52なら、1時間RTOは満たしますが5分RPOには3分足りません。利用可能なcopyと障害の間の差を調べます。web capacityを増やせばtraffic提供時間は短縮できても、古いrecovery pointはdata取得と復旧方法の改善が必要です。

:::exam-lens 要件に合わせて費用と復旧作業をそろえる
stack再作成に数時間かけられる問題では、scheduleされたrecovery pointがdata損失目標に合うか確認します。より厳しいservice目標なら、復旧siteで稼働中のcomponentと、起動またはscaleが必要なcomponentを見分けます。復旧dataと完了したclient workflowを、それぞれの目標で測定します。
:::
