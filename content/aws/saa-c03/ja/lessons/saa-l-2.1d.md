---
id: saa-l-2.1d
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: ja
title: "スケーリングとロードバランシング: Auto Scaling、ELB の種類、スケーリング戦略"
summary: "スケーリングシグナルとロードバランサーを選び、チケット販売開始前に新しいキャパシティが間に合うことを検証します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/what-is-amazon-ec2-auto-scaling.html
    title: "What is Amazon EC2 Auto Scaling?"
    checked: 2026-12-23
    expect: ["desired capacity", "auto scaling group"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-scaling-target-tracking.html
    title: "Target tracking scaling policies for Amazon EC2 Auto Scaling"
    checked: 2026-12-23
    expect: ["albrequestcountpertarget", "resourcelabel"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/examples-scaling-policies.html
    title: "Example scaling policies for the AWS CLI"
    checked: 2026-12-23
    expect: ["put-scaling-policy", "disablescalein"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/ec2-auto-scaling-default-instance-warmup.html
    title: "Set the default instance warmup for an Auto Scaling group"
    checked: 2026-12-23
    expect: ["health check grace period", "instance warmup"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/ec2-auto-scaling-scheduled-scaling.html
    title: "Scheduled scaling for Amazon EC2 Auto Scaling"
    checked: 2026-12-23
    expect: ["scheduled action", "desired capacity"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/how-elastic-load-balancing-works.html
    title: "How Elastic Load Balancing works"
    checked: 2026-12-23
    expect: ["cross-zone load balancing", "availability zone"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/network/introduction.html
    title: "What is a Network Load Balancer?"
    checked: 2026-12-23
    expect: ["static ip address", "elastic ip"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 新しいサーバーの準備が整う前にチケット需要が到達する
あるコンサートチケットサイトが販売開始と同時に応答しなくなりました。単一 EC2 インスタンスが飽和しています。リリースチケットでは、顧客が到着する前に複数インスタンスと十分なキャパシティを確保することが求められています。同じ会社はパートナーに固定アドレスが必要な TCP ゲームサービスも運用しています。チームは各ワークロードに適したロードバランサーを選び、到着時刻に対してスケーリング動作をテストする必要があります。
:::

## 新しいコピーが処理を受け付けられる場所をスケールする

インスタンスサイズを大きくすると 1 台に多くの CPU やメモリを与えられます。単一プロセスや広いメモリ空間が必要なワークロードには有効ですが、単一障害点のままです。ステートレスな Web 層は複数 AZ にターゲットを追加して水平スケールできます。ユーザーがターゲット間を移動する必要があるなら、セッションなどの状態は共有サービスへ置きます。最大フリートサイズを増やす前に下流システムを確認してください。Web インスタンスが増えるとデータベース同時接続数やチケット在庫サービスへの呼び出しも増えます。

EC2 Auto Scaling グループは最小・最大キャパシティの間でインスタンス数を管理します。選択したサブネットと起動設定を使って望ましいキャパシティへ到達しようとします。AMI、インスタンスタイプ、設定は起動テンプレート（launch template）で定義します。ターゲットグループをアタッチしてロードバランサーへ登録し、ELB ヘルスチェック失敗インスタンスを置き換える場合は適切な追加ヘルスチェックを有効化してください。望ましいキャパシティを 12 に設定することはその台数へ近づける要求です。起動と準備には時間がかかり、キャパシティ、クォータ、サブネットアドレス不足などの制約に直面する可能性もあります。

| 要件 | ポリシーまたはアクション | 計測対象 |
|---|---|---|
| ターゲット当たりトラフィックを検証済み水準付近に保つ | Target tracking | ターゲット到着時のターゲット当たりリクエスト数と成功率 |
| より大きなアラーム超過時に追加キャパシティを足す | Step scaling | アラームしきい値、調整幅、復旧時間 |
| 既知の時刻に向けて販売準備を始める | Scheduled scaling | 顧客到着前に準備完了したターゲット数 |
| 履歴に基づく周期的負荷に備える | Predictive scaling | 予測品質と、想定外需要に対する動的制御 |

## トラフィックに合わせてロードバランサーを選ぶ

ホスト名やパスで HTTP リクエストを振り分けるチェックアウトには Application Load Balancer を使用します。チェックアウトと在庫リクエストを別々のターゲットグループへ転送できます。安定したアドレスが必要な TCP ゲームトラフィックには Network Load Balancer を使用します。インターネット向け NLB は有効な各 AZ に Elastic IP アドレスを使えます。Gateway Load Balancer 統合が必要な仮想ネットワークアプライアンスは、アプリや TCP サービスとは別に GWLB を評価してください。Classic Load Balancer は既存デプロイ向けのレガシーオプションです。

クロスゾーン負荷分散（cross-zone load balancing）は個別のロードバランサーノードがどのターゲットを選べるかを変えます。無効時は自 AZ 内の登録ターゲットだけを選びます。ALB はロードバランサーレベルでクロスゾーン負荷分散を有効にし、適用可能なグループではターゲットグループ設定で上書きできます。NLB では設定を確認し、有効な各 AZ で可用性とキャパシティを確保します。どちらの設計でも、残りターゲットが運ぶ必要のあるトラフィック水準で 1 AZ 障害をテストしてください。DNS とキャッシュ動作を含めるため通常のサービス DNS 名でテストします。

## トレーニンググループでリクエスト数ポリシーを適用する

[AWS CLI スケーリングポリシーガイド](https://docs.aws.amazon.com/autoscaling/ec2/userguide/examples-scaling-policies.html) の例 3 は `ALBRequestCountPerTarget` を使用し、そのポリシーでのスケールインを無効化しています。この適応例ではターゲット当たり毎分 500 リクエストをトレーニング目標とします。実際のアプリに適した値は負荷テストで決めてください。JSON を `ticket-target-tracking.json` として保存し、`ResourceLabel` のサンプル部分を既存の同じ ALB アタッチメントに対応する ARN サフィックスへ置き換えます。

```json
{
  "TargetValue": 500.0,
  "PredefinedMetricSpecification": {
    "PredefinedMetricType": "ALBRequestCountPerTarget",
    "ResourceLabel": "app/ticket-training/778d41231b141a0f/targetgroup/ticket-web/943f017f100becff"
  },
  "DisableScaleIn": true
}
```

次のコマンドはサンドボックスにポリシーを作成または更新します。ターゲットグループがすでにアタッチされたグループを使ってください。他演習と共有している場合はクリーンアップまたはロールバック記録を残します。

```bash
aws autoscaling put-scaling-policy --region eu-west-1 \
  --auto-scaling-group-name tickets-training \
  --policy-name ticket-requests-scale-out \
  --policy-type TargetTrackingScaling \
  --target-tracking-configuration file://ticket-target-tracking.json
```

`ResourceLabel` はロードバランサーとそのターゲットグループを識別します。総リクエスト数はグループが 2 倍になっても減りません。一方でターゲット当たりリクエスト数は総需要が同じままターゲットを増やせば低下するため、リクエストごとの作業量が概ね均一なら target tracking に適しています。一部が高負荷な座席検索を行う場合はメトリクスとレイテンシの相関を比較してから選んでください。キューワーカーでは最古ジョブの経過時間がユーザー待ち時間を示し、稼働ワーカー当たりバックログのような指標がスケール圧力を表します。

目標値をキャパシティ見積もりと比較します。毎分 6,000 リクエストが定常的に到着し、均等負荷で正常なターゲットが 12 台あれば平均は 1 台当たり毎分 500 です。同じ単純化仮定のもとで 3 台が失われると、残り 9 台は約 667 リクエスト/分ずつ受けます。したがって 12 台は通常平均をカバーする値です。3 台同時障害に耐えつつ生存ターゲットを毎分 500 付近に保つ必要があるなら、障害前に少なくとも 15 台プロビジョニングしてください。見積もりは AZ 間分布と最も忙しいエンドポイントのレイテンシで検証します。

## ピーク前後の準備完了度を計測する

このウォークスルーは EC2 Auto Scaling の target tracking と scheduled scaling に基づく販売リハーサル例です。販売前のキャパシティ変更と、その後の実需要への応答を示します。

```oca-walkthrough
{
  "id": "saa-l-2-1d-sale-capacity",
  "mode": "flow",
  "platform": "Amazon EC2 Auto Scaling",
  "title": "準備完了のターゲットで販売開始時刻を迎える",
  "caption": "AWS Auto Scaling の scheduled scaling および target tracking ガイドに基づくシミュレーション時系列。",
  "trademark": "Amazon EC2 および AWS は Amazon.com, Inc. またはその関連会社の商標です。OpenCert Academy は AWS と提携していません。",
  "nodes": [
    {"id": "schedule", "label": "スケジュール", "sub": "08:30 UTC"},
    {"id": "ready", "label": "正常ターゲット確認", "sub": "08:37 UTC"},
    {"id": "sale", "label": "チケット販売開始", "sub": "09:00 UTC"},
    {"id": "drain", "label": "販売後のドレイン", "sub": "11:00 UTC"}
  ],
  "steps": [
    {"label": "計画キャパシティを引き上げる", "note": "スケジュールされたアクションにより、既知の急増前に最小および望ましいキャパシティを引き上げます。", "activeNodes": ["schedule"]},
    {"label": "トラフィック準備状況を確認する", "note": "ウォーム状態のターゲットで合成チェックアウトが通ることを確認し、各 AZ のキャパシティを調べます。", "activeNodes": ["ready"]},
    {"label": "実需要を追跡する", "note": "リクエストメトリクスにより、グループの最大設定値まで追加のスケールアウトが起動する場合があります。", "activeNodes": ["sale"]},
    {"label": "慎重にベースラインへ戻す", "note": "サンプルポリシーはスケールアウトのみを行います。需要低下後にスケジュール下限を下げ、計画的な縮小を実行します。", "activeNodes": ["drain"]}
  ]
}
```

ターゲットはすべての起動作業が終わる前にヘルスチェックを通過する場合があります。起動から安定性能までの時間を計測し、それに合わせて default instance warmup を設定してください。猶予期間とウォームアップは別の役割です。ヘルスチェック猶予期間はサービス投入後の新しいインスタンスが早期置換されるのを防ぎます。ウォームアップは動的スケーリングへの組み込み方に影響し、早期スケールインを防げます。移行中もターゲットが正常になり、チェックアウトがレイテンシ予算内に収まることを確認してください。

ピーク終了後はスケールイン計画がアクティブな処理を保護するか確認します。ターゲットグループの登録解除遅延は進行中トラフィック完了の時間を与えます。長時間接続やサーバー上のバックグラウンド処理も確認してください。サンプルポリシーはスケールインを無効化しているため、イベント後に別途縮小計画が必要です。最小値を後で下げても縮小が許可されるだけで、現在フリートを強制的にその最小値へ戻すわけではありません。誰がまたは何が新しい望ましいキャパシティを設定するか記録し、販売後チェックに立ち会います。

リハーサル記録には、要求した望ましいキャパシティ、登録済み正常ターゲット数、完了したチケットトランザクション結果を含めます。これらによりインスタンス起動遅延、アプリターゲット異常、下流在庫サービス飽和を区別できます。スケールアウト中と計画縮小後に同じタイムスタンプで取得し、準備時間や顧客応答への効果が見えるよう一度に 1 設定ずつ変更してください。

:::exam-lens スケーリングシグナル、タイミングモデル、プロトコルを選ぶ
既知のイベントにはスケジュールで備え、観測需要の単位当たり調整には target tracking を使います。HTTP ルーティングには ALB、静的アドレス要件の TCP には NLB を選びます。設計がインシデントを解決したと判断する前に、使えるターゲット、生存 AZ 容量、完了した顧客リクエストを確認してください。
:::
