---
id: cplus-l-3.3
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-3.3]
lang: ja
title: "完全、増分、差分バックアップと、試した復元"
summary: "完全、増分、差分バックアップを復元の連鎖で比べ、RPO と RTO がスケジュールと復旧方法をどう決めるか、バックアップを使えるものにするボールトの統制と復元テストを扱います。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/whatisbackup.html
    title: "What is AWS Backup (AWS)"
    checked: 2027-01-02
    expect:
      - "policy-based backup with aws backup, you can create backup policies known as backup plans ."
      - "you deploy a backup appliance in your environment and manage those backups from the same console, backup plans, and vaults that you use for your aws resources."
  - url: https://learn.microsoft.com/en-us/azure/backup/backup-overview
    title: "Azure Backup overview (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "stores recovery points : store backup data in a secured vault, which maintains recovery points."
      - "centralized monitoring and management : azure backup provides built-in monitoring and alerting capabilities in a recovery services vault."
  - url: https://learn.microsoft.com/en-us/azure/backup/backup-create-rs-vault
    title: "Create and configure Recovery Services vaults (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "if you use azure as a primary backup storage endpoint, continue to use the default geo-redundant storage (grs)"
      - "if you don't use azure as a primary backup storage endpoint, choose locally redundant storage (lrs) to reduce storage costs."
  - url: https://learn.microsoft.com/en-us/azure/backup/backup-azure-vms-introduction
    title: "About Azure VM backup (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "as part of the backup process, a snapshot is taken , and the data is transferred to the recovery services vault with no impact on production workloads."
      - "snapshot consistency the following table explains the different types of snapshot consistency: snapshot details recovery consideration application-consistent this is the default setting in the vm backup policy."
  - url: https://learn.microsoft.com/en-us/azure/architecture/framework/resiliency/backup-and-recovery
    title: "Backup and recovery (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "recovery time objective (rto) the maximum acceptable time to restore business operations after a disaster occurs."
      - "recovery point objective (rpo) the maximum acceptable amount of data loss measured in time, defining how much data a business can afford to lose during a disaster."
review:
  expert: { by: "Hermes Japanese translation AI", date: "2027-01-02" }
  second: { by: "Hermes Japanese editorial AI", date: "2027-01-02" }
status: published
---

:::brief Northgate University Lab のデータセット喪失

Northgate University Lab の研究助手が金曜の 14:00、誤ったディレクトリにクリーンアップ スクリプトを実行し、4 年分の測定値を削除します。最後に成功した夜間バックアップは、その日の 02:00 に完了していました。復元対応は 15:00 に始まり、完全バックアップと 5 つの増分バックアップを再生して翌日の 00:10 に完了します。学科の助成契約は RTO を 4 時間と定めています。起点は復元開始時刻ではなく、14:00 のインシデントです。レビューでは、復旧が目標をどれだけ超過したか、そしてこの連鎖から最後に復元テストをしたのはいつかを確認します。

:::

## 完全、増分、差分: それぞれが何をつなぐか

完全バックアップは、選択したすべてを毎回コピーします。単独で復元できる唯一のバックアップで、保存と転送が最も高くつきます。

増分バックアップは、何らかのバックアップ (完全でも別の増分でも) 以降の変更をコピーします。実行が最も安く、復元が最も高くつきます。復元には完全バックアップと、すべての増分を順に必要とするからです。

差分バックアップは、最後の完全バックアップ以降の変更をコピーします。週を通して大きくなり、復元には最後の完全と最後の差分だけが必要です。

| 種類 | 含むもの | 復元に必要 | 保存コスト | 復元時間 | 向く用途 |
|---|---|---|---|---|---|
| 完全 | 選択したすべてのブロック | 完全バックアップのみ | 1 回あたり最高 | 1 回あたり最長、最も短い連鎖 | 週次の基準、小さいデータセット |
| 増分 | 直前の任意のバックアップ以降の変更 | 完全と、すべての増分を順に | 最低 | 最も長い連鎖、確認する手順が最多 | 大きいデータセットの日次実行 |
| 差分 | 最後の完全以降の変更 | 完全と最新の差分 | 次の完全まで大きくなる | 2 つのオブジェクト、予測可能 | 復旧目標が厳しい日次実行 |

1 週間分の保存量の計算は紙でやる価値があります。1 日 5 パーセント変わる 800 GB のデータセットで、日曜に完全、平日に 1 日 1 回のバックアップとします。800 GB の 5 パーセントは 1 日 40 GB です。

```text
full = 800 GB

incremental scheme (Mon to Fri, 40 GB each):
  800 + (5 x 40) = 800 + 200 = 1,000 GB stored for the week

differential scheme (Mon 40, Tue 80, Wed 120, Thu 160, Fri 200):
  800 + (40 + 80 + 120 + 160 + 200) = 800 + 600 = 1,400 GB stored for the week

extra cost of the differential scheme = 1,400 minus 1,000 = 400 GB
```

差分方式はその週に 400 GB 多く保存します。代わりに金曜の復元は 6 つではなく 2 つのオブジェクトを読みます。測定例では復元作業が 9 時間 10 分から 3 時間 20 分に短縮されます。それでも対応開始までの 1 時間を加えると停止時間は 4 時間 20 分となり、4 時間の RTO を満たしません。

## RPO がスケジュールを決め、RTO が復旧方法を決める

2 つの用語が判断の大半を担います。復旧ポイント目標は、事業が受け入れられるデータ損失の量を時間で表したものです。復旧時間目標は、インシデント発生から業務が再開するまでに許容される最長時間です。前者の目標はデータを守る頻度を決めます。後者は復旧計画が守るべき期限です。選んだ方法がその期限を守れるかは、復旧設計と復元テストで確認します。

```text
instrument_table:
  measured_data_set        = 800 GB
  current_schedule         = full Sunday 02:00, incremental 02:00 daily
  incident_time           = Friday 14:00
  restore_response_start  = Friday 15:00
  restore_complete        = Saturday 00:10
  response_delay          = 1 h
  measured_restore        = 9 h 10 min (15:00 to 00:10)
  total_outage             = 10 h 10 min (14:00 to 00:10)
  rto                      = 4 h
  over_target              = 10 h 10 min minus 4 h = 6 h 10 min

  last_successful_backup  = Friday 02:00
  rpo_target               = 1 h
  data_age_at_incident     = 12 h
  rpo_overrun              = 12 h minus 1 h = 11 h
```

インシデント発生を起点にすると、復元の連鎖は RTO を 6 時間 10 分超過します。測定された復元時間は 9 時間 10 分ですが、復元対応は削除から 1 時間後に始まるため、停止時間の全体ではありません。最後に成功したバックアップはインシデント時点で 12 時間前のものであり、1 時間の RPO も 11 時間超過します。差分方式は復元の連鎖を短くしますが、対応開始の遅れも、データ保護の頻度も変えません。

```oca-lab
{
  "id": "cplus-l-3.3-recovery-timeline",
  "type": "branch",
  "title": "復旧の時間軸を測る",
  "prompt": "対応開始の遅れと復元時間を分け、インシデントの時間軸を RTO と比べます。",
  "start": "timeline",
  "nodes": {
    "timeline": {
      "prompt": "金曜 14:00 にインシデントが始まりました。復元対応は 15:00 に始まり、土曜 00:10 に完了しました。RTO はインシデント開始から 4 時間です。結果をどう記録しますか。",
      "choices": [
        {
          "label": "復元時間は 9 時間 10 分、停止時間は 10 時間 10 分で、RTO を 6 時間 10 分超過します。",
          "next": "improve",
          "verdict": "best",
          "outcome": "対応開始の遅れと復元時間を両方数えています。",
          "explain": "15:00 から 00:10 までは 9 時間 10 分です。インシデントは 14:00 に始まったため、停止時間は 10 時間 10 分となり、4 時間の目標を 6 時間 10 分超過します。"
        },
        {
          "label": "復元チームの作業開始後は 9 時間 10 分なので、RTO を満たします。",
          "verdict": "avoid",
          "outcome": "経過時間の起点を誤っています。",
          "explain": "RTO の計測は復元開始時ではなく、インシデント開始時です。実際の停止時間は 10 時間 10 分です。"
        }
      ]
    },
    "improve": {
      "prompt": "テスト済みの差分バックアップ連鎖で復元作業が 3 時間 20 分になりましたが、対応開始はインシデントの 1 時間後です。RTO はインシデント開始から 4 時間のままです。何が分かりますか。",
      "choices": [
        {
          "label": "停止時間は 4 時間 20 分で、まだ目標を 20 分超過します。対応の遅れか復元時間を短縮して再テストします。",
          "verdict": "best",
          "outcome": "改善後の方法でも RTO は未達です。",
          "explain": "対応開始の 1 時間に復元時間 3 時間 20 分を加えると、4 時間 20 分です。最低でも 20 分短縮し、測定して再テストする必要があります。"
        },
        {
          "label": "差分復元だけなら 3 時間 20 分で終わるため、RTO を満たします。",
          "verdict": "avoid",
          "outcome": "停止時間の計算から対応開始までの遅れが抜けています。",
          "explain": "目標の計測はインシデント開始時からです。1 時間の遅れも含めると停止時間は 4 時間 20 分です。"
        }
      ]
    }
  }
}
```

スケジュールと保持はポリシーに属します。Azure Backup はバックアップ ポリシーで定義し、AWS Backup はタグでバックアップ プランを適用するため、木曜に追加したリソースも金曜には対象になります。

## コピーがどこに置かれ、誰が消せるか

本番データと同じアレイにあるバックアップは、バックアップではなくコピーです。ソース セットのアーキテクチャのページも同じ線を引きます。バックアップはプライマリ システムから切り離して保存するコピーで、プライマリの喪失や破損がそれも持ち去らないようにします。クラウドでは、別のストレージ アカウントかボールト、通常は別のリージョンを意味します。

レプリケーションの選択がコピーの距離を決めます。Azure Backup には複数のボールト冗長オプションがあります。Azure がプライマリのバックアップ保存先なら、ドキュメント上の既定は geo 冗長ストレージ (GRS) です。Azure がプライマリでない場合、Microsoft は保存コストを抑えるため、ローカル冗長ストレージ (LRS) を推奨しています。リージョン内で停止なくデータを利用でき、データ所在地も保証する要件なら、ゾーン冗長ストレージ (ZRS) を選べます。GRS がすべての構成で既定だと決めつけず、復旧範囲とデータ所在地の要件に合わせて選びます。AWS Backup はオンデマンドまたはスケジュール済みプランの一部として、バックアップを他のリージョンへコピーできます。また、クロスアカウント管理に対応し、組織内の全アカウントを 1 つのポリシーで扱えます。

距離だけが脅威ではありません。侵害された管理者の資格情報は、同じアカウントから到達できるバックアップを削除できます。2 つの統制がそれに対処します。AWS Backup は各バックアップの内容を不変とし、Vault Lock を提供します。これはアカウント所有者を含め誰もバックアップを削除したり保持期間を短縮したりできない、1 回だけ書き込んで何度でも読み出せるモデルです。Azure は論理削除を提供し、削除したバックアップ データを決めた期間保ち、不変バックアップは復旧ポイントを変更や削除から守ります。ボールトを独自のアクセス リストを持つ別のアカウントかサブスクリプションに置けば、本番データを消す資格情報はコピーに届きません。

暗号化は 4 つ目の統制です。Azure の VM バックアップは保存時に暗号化され、暗号化されたゲストの鍵は別のアクセス リストの下に置くべきです。鍵のない復元はブロックの山です。

## スナップショットはバックアップではない

仮想マシンのバックアップはしばしばスナップショットと呼ばれますが、スナップショットは最初の手順にすぎません。Azure の VM バックアップでは、サービスがスナップショットを取り、それからデータを Recovery Services ボールトへ移します。ドキュメントはこれが本番ワークロードに影響しないと記しています。スナップショットは時点のビューで、ボールトのコピーは削除されたディスクを生き延びます。

整合性は細部が効く場所です。VM バックアップ ポリシーの既定はアプリケーション整合で、Windows ではボリューム シャドウ コピー サービスと連携し、アプリケーションがスナップショットの前にバッファーを書き出します。クラッシュ整合はオプトインの設定で、ゲスト内にエージェントを必要としません。便利ですが、その瞬間に電源コードを抜くのと同じです。Linux ゲストは、事前と事後のスクリプトを渡さない限りファイル整合のバックアップを作ります。クラッシュ整合のコピーから復元したデータベースは復旧が必要な場合があり、その時間は RTO の計算に入ります。

転送は最初の完全コピー以降、ディスクごとに増分です。サービスはディスクを読み、変更されたブロックを特定し、それだけを移し、ディスクは並列に処理されます。AWS Backup も対応するリソース タイプで同じことをします。最初のバックアップは完全コピーで、以降は変更だけを運びます。ページは、すべてのリソース タイプが増分バックアップをサポートするわけではなく、そうした場合は実行ごとに完全コピーとなり、それに伴う保存コストがかかると警告しています。

## 復元テスト: 復旧可能性と整合性

バックアップは、復元が証明するまで主張です。予定する価値のあるテストが 2 つあります。復旧可能性テストは、復元が目標時間内に終わり、動くシステムを生むかを問います。整合性テストは、復元されたデータが完全で読めるかを問い、通常はチェックサム、行数、または復元されたコピーへのクエリです。

ソース セットの災害復旧ガイダンスは、演習を、管理された条件で復旧能力を検証する計画された訓練と説明します。演習には範囲、時刻、ロールバック、書面の結果があります。1 ファイルを復元してボールトが読めることは証明できます。アプリケーションが起動することや、復元が 4 時間に収まることは証明しません。

復旧の選択肢は、テストが何を試すかを決めます。インプレイス復旧は既存のリソースにバックアップを上書きします。速く、安く、現在の状態を壊すので、インシデント中の最初の試行には適しません。パラレル復旧は古いものの隣に新しいリソースを作り、検証してからトラフィックを切り替えます。容量とカットオーバーの計画が要りますが、比較のために古いコピーを保ちます。一括復旧はワークロード全体を復元し、粒度の細かい復旧は 1 ファイル、ディスク、データベースを復元します。Azure Backup はワークロード全体の復元と単一ファイルやフォルダーの復元の両方をサポートし、一括の場合だけを書いたプランはインシデント中に即興になります。

:::exam-lens 種類、連鎖、次に目標

この目標では、バックアップの種類を順位付けするのではなく、復旧要件に合わせることが重要です。連鎖から判断します。完全バックアップは単独で復元でき、差分には最後の完全バックアップが必要で、増分には完全バックアップとその後のすべての増分が必要です。復旧時間目標は、インシデントから業務再開までの期限です。復元連鎖のオブジェクト数を固定する値ではありません。連鎖は、テスト済みの復旧が期限を守れるかに影響する要素の 1 つです。よくある誤りは、増分バックアップが差分より速く復元されると答えること、または差分が実行ごとにリセットされると答えることです。リセットは完全バックアップの後にだけ起きます。もう 1 つの誤りは、同じリージョンのスナップショットを完全な答えとすることです。削除を生き延びるのはボールトのコピーです。

:::

:::warning 管理者が空にできるボールト

チームが本番と同じサブスクリプションのボールトにバックアップを保存し、同じ管理者グループが削除権を持つとします。資格情報が盗まれると、攻撃者は VM を消し、次にボールトを消し、復元の連鎖は 1 日の午後で消えます。ボールトを別のアカウントかサブスクリプションへ移し、Vault Lock か不変バックアップを有効にして保持を短縮できないようにし、論理削除を入れます。そして本番の管理者が復旧ポイントを削除できないことをテストします。

:::

## ラボのデータセットに戻る

ラボは平日のバックアップを差分方式に変更し、テスト済みの復元時間は 3 時間 20 分になりました。それでもチームはインシデントの 1 時間後まで復旧を始めません。停止時間は 4 時間 20 分となり、4 時間の RTO を 20 分超過します。対応開始の遅れか復元時間を短縮し、再テストする必要があります。測定データの表には、最悪のデータ損失を 1 時間の RPO 内に収めるため、より短い間隔のトランザクション ログ バックアップも追加します。共有フォルダーの残りは夜間スケジュールのままです。

2 つのことが助成の報告書に書かれます。1 つ目は毎四半期の最初の火曜に復元テストを行い、経過時間とチェックサムの結果を記録することです。2 つ目は、金曜午前の測定値は復旧できなかったという記録です。取り込まれなかった変更を戻すバックアップの種類はないからです。
