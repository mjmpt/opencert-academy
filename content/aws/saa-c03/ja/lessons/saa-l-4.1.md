---
id: saa-l-4.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.1]
lang: ja
title: "コスト最適化ストレージ: S3クラス、Lifecycle、適正サイズのEBS"
summary: "アクセス頻度、保持要件、復元時間を使ってストレージ削減額を見積もり、復元を試験します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
    title: "Understanding and managing Amazon S3 storage classes"
    checked: 2026-12-23
    expect: ["intelligent-tiering", "glacier", "minimum storage duration"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/lifecycle-transition-general-considerations.html
    title: "Transitioning objects using Amazon S3 Lifecycle"
    checked: 2026-12-23
    expect: ["128 kb", "transition request"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/lifecycle-configuration-examples.html
    title: "Examples of S3 Lifecycle configurations"
    checked: 2026-12-23
    expect: ["abortincompletemultipartupload", "noncurrent"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html
    title: "AWS CLI reference: get-bucket-lifecycle-configuration"
    checked: 2026-12-23
    expect: ["lifecycle configuration", "rules"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html
    title: "Amazon EBS volume types"
    checked: 2026-12-23
    expect: ["gp3", "io2"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-modify-volume.html
    title: "Modify a volume with Elastic Volumes"
    checked: 2026-12-23
    expect: ["can't decrease", "volume size"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/snapshot-archive.html
    title: "Archive Amazon EBS snapshots"
    checked: 2026-12-23
    expect: ["full snapshot", "archive tier"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 古い映像の費用は高いが、編集者は今も必要としている
映像制作会社は、最近の編集素材と長期保存用の原本を1つのS3 bucketに置いています。6か月を過ぎたobjectの多くはほとんど使われませんが、ストレージ費用は増えています。編集者は直近2か月の素材をすぐ使いたい一方、古い案件は復元にかかる時間を明記できればarchiveから戻すまで待てます。同じaccountには、用途が変わったdatabase向けEBS volumeもあります。チームはarchiveを移す前に総費用を比較し、復元試験を行う必要があります。
:::

## 想定する読み取り頻度と復元期限でobjectを分ける

| 利用パターン | 評価するS3 storage class | 料金または時間の考慮点 |
|---|---|---|
| 新しい案件を頻繁に編集し、利用状況が予測しにくい | S3 Standard | GB単位のretrieval chargeなしで即時アクセス |
| 公開後にアクセス頻度が変わる | S3 Intelligent-Tiering | 対象objectにはmonitoringとautomation料金。任意のarchive tierには復元待ち時間がある |
| 古い案件をたまに読むが、すぐ使いたい | S3 Standard-IA | GB単位のretrieval charge、最短保存期間またはobject sizeの課金 |
| 再作成できるデータをほとんど使わない | S3 One Zone-IA | 単一AZに保存するため低コスト |
| archive objectを時々すぐ取得する | S3 Glacier Instant Retrieval | 最短期間、最小課金object size、retrieval charge |
| 原本の復元を待てる | S3 Glacier Flexible RetrievalまたはS3 Glacier Deep Archive | 復元時間、retrieval option、最短保存期間を考慮 |

法務または記録管理の担当者に、保持対象と期間を確認します。編集者には、古い映像の復元をどこまで待てるか尋ねます。回答に基づいて移行、期限切れ、復元の対象を決めます。bucket全体を単一のstorage priceで見ず、object groupごとに費用を見積もります。保存byte数、object数、取り込みと移行のrequest、retrieval量、最短期間、保持されるnoncurrent versionを分けて計算します。GBあたりの保存価格が低くても、小さなobjectを頻繁に読む場合や最短期間前に削除する場合は総額が増えることがあります。

たとえば古い映像の月額保存費用を似た額だけ減らせるpolicyが2つあるとします。S3 Glacier Flexible Retrievalに保存する方は、編集者が原本を読む前にrestoreが必要です。古いfileを週に何度もすぐ開きたいなら、即時アクセスtierの方が運用上適する場合があります。直近のアクセス記録を使い、復元依頼が特に多い月も比較に含めます。隔離した演習で取り込み、検索、復元、映像を開くまでの時間を測定します。

## 対象prefixにLifecycle ruleを設定する

AWSの[Lifecycle設定例](https://docs.aws.amazon.com/AmazonS3/latest/userguide/lifecycle-configuration-examples.html)には、object移行と未完了multipart uploadの中止例があります。次のJSONはtraining prefix向けに2つのactionを組み合わせた例です。review用資料として使います。日数は演習用であり、変更前に既存bucketの全設定を確認してください。

```json
{
  "Rules": [
    {
      "ID": "training-footage-transition",
      "Filter": {"Prefix": "training/footage/"},
      "Status": "Enabled",
      "Transitions": [
        {"Days": 60, "StorageClass": "STANDARD_IA"},
        {"Days": 180, "StorageClass": "GLACIER"}
      ]
    },
    {
      "ID": "training-abort-incomplete-upload",
      "Filter": {"Prefix": "training/footage/"},
      "Status": "Enabled",
      "AbortIncompleteMultipartUpload": {"DaysAfterInitiation": 7}
    }
  ]
}
```

移行日数はobject作成日から数えます。180日目には、60日目にStandard-IAへ移った対象objectは約120日間そこに保存されています。選んだclassで許可される移行と早期削除料金を確認します。保持目標より前にcurrent objectを削除するruleも対象です。abort actionは指定日数後に未完了uploadのpartを削除し、完了済み映像は残します。7日を選ぶ前に稼働中uploadの長さを調べます。AWS documentationによるとabort actionにはtag-based filterを使えません。

新規または変更されたLifecycle transition設定には、S3の既定最小object sizeが適用されます。128 KB未満のobjectは既定では移行しません。古い設定の一部は異なる既定値を持つ場合があり、明示的なsize filterを使うと文書化された規則の範囲で動作を変えられます。小さなobjectを別に数えます。tiny sidecar fileが100万個あっても、大きな映像fileが同数ある場合より削減額が小さいことがあります。versioningが有効ならcurrentとnoncurrent dataを分けて確認します。業務policyに沿ってnoncurrent retentionを定め、変更後に復旧可能なversionが残ることを確かめます。

[AWS CLI get-bucket-lifecycle-configurationリファレンス](https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html)にある読み取り操作で現在の設定を確認します。設定済みのsandbox profileと既存training bucketを使います。

```bash
aws s3api get-bucket-lifecycle-configuration --bucket studio-archive-training \
  --query 'Rules[].{ID:ID,Status:Status,Prefix:Filter.Prefix,Transitions:Transitions,Abort:AbortIncompleteMultipartUpload}' \
  --output json
```

対象prefixに作業中の映像が含まれず、保持するデータにretention ruleが適用されることを確認します。移行可能時期を過ぎたらtraining bucketのsample objectでstorage classを確認します。有効な設定があればruleの存在は分かりますが、想定objectに処理が済んだとは限りません。後日請求を比べられるよう、予定日と観測結果をticketに残します。

## 実測値からblockとfile storageを適正化する

EBS候補volumeでは、peakと通常時のIOPS、throughput、latency、接続先instanceの上限を集めます。io2のprovisioned performanceを下げる前に、gp3で実測要件を満たすか確認します。volume type変更でlatencyが変わることがあるため、test workloadで確認します。Elastic Volumesは対応条件の下で、instanceを置き換えずにvolume type、容量、performanceを変更できますが、EBS volumeをその場で縮小することはできません。未使用のprovisioned spaceには、小さなvolumeへ移行する計画を立てるか、現行仕様に適合する可変型volumeを検討します。

backupは稼働中storageと分けて数えます。通常のEBS snapshotはincrementalです。archive snapshotはarchive tierでfull snapshotへ変換され、通常利用の前にstandard tierへ戻す必要があります。長期間保持し復元がまれなsnapshotと、保持を続けるincremental snapshotを、適用されるarchive最短期間も含めて比較します。代表的なrestoreを試し、待ち時間を測って復元snapshotから使い捨てvolumeを作ります。担当者が適切なsnapshotを見つけ、データを検証できるまで復旧policyを確定しません。

:::exam-lens access要件を満たす最小費用を選ぶ
requestとretrievalの料金、最短期間、復旧期限を含めて比較します。Lifecycle ruleは対象data setを絞り、移行と保持versionの両方を確認します。稼働中EBSのperformanceを適正化し、backup復旧経路は別に試験します。
:::

## access patternに照らして実際の削減額を測る

最初のreview月は代表cohortを選び、移行前のobject数とbyte数、移行済みobject、retrieval request、retrieval byte数を記録します。保持byte数と処理request数で正規化し、比較可能な期間同士を比べます。保存単価が下がっただけで結論を出さず、移行とretrievalの料金も請求で確認します。

versioningを使う場合は古いversionとcurrent versionを別々にsampleします。current keyに一致するfilterだけでは、noncurrent actionがないと過去versionが蓄積する場合があります。review担当が適用時期を判断できるよう、versionがnoncurrentになった日を保持します。expiration変更前にdata ownerと許容保持期間を合意します。retrieval試験が期限を満たさない場合は、時間制約のあるcohortを適切なtierに残し、残りのobjectでモデルを再計算します。
:::
