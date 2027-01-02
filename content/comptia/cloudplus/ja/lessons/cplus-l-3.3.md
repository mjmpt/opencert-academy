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

Northgate University Lab の研究助手が金曜の 14:00、誤ったディレクトリにクリーンアップ スクリプトを実行し、4 年分の測定値を削除します。ラボは日曜の夜と、それ以降は毎晩バックアップするので、ファイルは存在します。復元は 15:00 に始まり翌朝 00:10 に終わります。完全バックアップと 5 つの増分バックアップを順に再生する必要があるからです。学科は助成契約で 4 時間の復旧目標を持ち、金曜午前の測定値はどちらにせよ失われています。レビューは 2 つを問います。スケジュールは何を約束したのか、そして最後に誰がいつ、そこから復元したのか。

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

差分方式はその週に 400 GB 多く保存します。代わりに金曜の復元は 6 つではなく 2 つのオブジェクトを読み、00:10 に終わった復元と 4 時間の目標を満たす復元の差になります。

## RPO がスケジュールを決め、RTO が復旧方法を決める

2 つの用語が判断の大半を担います。復旧ポイント目標は、事業が受け入れられるデータ損失の量を時間で表したものです。復旧時間目標は、障害から復旧した運用までの許容できる最長の停止です。前者はデータを守る頻度を決め、後者はどのように復元できる必要があるかを決めます。

```text
instrument_table:
  measured_data_set        = 800 GB
  current_schedule         = full Sunday 02:00, incremental 02:00 daily
  measured_restore_friday  = 9 h 10 min  (6 objects: full + 5 incrementals)
  rto                      = 4 h
  gap                      = 9 h 10 min minus 4 h = 5 h 10 min over target

  rpo                      = 1 h for instrument results
  worst_case_loss          = 24 h  (one nightly run)
  shortfall                = 24 h / 1 h = 24 times the allowed loss
```

両方の数値が目標を満たさず、理由が異なります。復元の連鎖が 4 時間の目標に対して長すぎ、差分方式が 6 つのオブジェクトを 2 つに減らして対処します。夜間のスケジュールは、バックアップの種類が何であれ 1 時間の目標を満たせません。1 日 1 回の実行は最大 1 日を無防備に残すからです。その要件を満たすには、より短い間隔のトランザクション ログ バックアップか、変化するデータのレプリケーションが必要です。

スケジュールと保持はポリシーに属します。Azure のバックアップ ポリシーが定義し、AWS Backup はタグでバックアップ プランを適用するので、木曜に追加したリソースは金曜に保護されます。

## コピーがどこに置かれ、誰が消せるか

本番データと同じアレイにあるバックアップは、バックアップではなくコピーです。ソース セットのアーキテクチャのページも同じ線を引きます。バックアップはプライマリ システムから切り離して保存するコピーで、プライマリの喪失や破損がそれも持ち去らないようにします。クラウドでは、別のストレージ アカウントかボールト、通常は別のリージョンを意味します。

レプリケーションの選択がコピーの距離を決めます。Azure のバックアップには複数のレプリケーションの種類があり、ローカル冗長は 1 つのデータセンター内の 1 つのストレージ スケール ユニットに 3 つのコピーを保ち、geo 冗長ストレージは既定で推奨の選択肢で、数百マイル離れた第 2 のリージョンへデータを送ります。AWS Backup はバックアップを他のリージョンへオンデマンドで、または予定プランの一部としてコピーでき、クロス アカウント管理をサポートするので 1 つのポリシーが組織のすべてのアカウントを覆います。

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

この目標は、バックアップの種類を順位付けするのではなく、復旧要件に合わせることにかかっています。連鎖から決めます。完全バックアップは単独で復元でき、差分は最後の完全が必要で、増分は完全とそれ以降のすべての増分が必要です。次に目標を当てます。RPO はバックアップの頻度を決め、RTO は復元が読んでよいオブジェクトの数を決めます。よくある誤りは、増分バックアップが差分より速く復元されると答えること、または差分が実行ごとにリセットされると答えることです。リセットは完全の後にだけ起きます。2 つ目の誤りは、同じリージョンのスナップショットを完全な答えとすることです。削除を生き延びるのはボールトのコピーです。

:::

:::warning 管理者が空にできるボールト

チームが本番と同じサブスクリプションのボールトにバックアップを保存し、同じ管理者グループが削除権を持つとします。資格情報が盗まれると、攻撃者は VM を消し、次にボールトを消し、復元の連鎖は 1 日の午後で消えます。ボールトを別のアカウントかサブスクリプションへ移し、Vault Lock か不変バックアップを有効にして保持を短縮できないようにし、論理削除を入れます。そして本番の管理者が復旧ポイントを削除できないことをテストします。

:::

## ラボのデータセットに戻る

ラボは平日に差分方式へ移り、金曜の復元を 2 つのオブジェクトに減らし、測定時間を 3 時間 20 分にして 4 時間の目標に収めます。測定値の表はより短い間隔のトランザクション ログ バックアップを取り、最悪の場合の損失が 1 時間の目標に収まるようにし、共有の残りは夜間のスケジュールのままです。

2 つのことが助成の報告書に書かれます。1 つ目は毎四半期の最初の火曜に復元テストを行い、経過時間とチェックサムの結果を記録することです。2 つ目は、金曜午前の測定値は復旧できなかったという記録です。取り込まれなかった変更を戻すバックアップの種類はないからです。
