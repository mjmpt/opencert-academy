---
id: cplus-l-2.2
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-2.2]
lang: ja
title: "変更ウィンドウでのブルー/グリーン、カナリア、ローリング、インプレース リリース"
summary: "4 つのリリース戦略を、それぞれが除くリスクで比較します。トラフィックの切り替え方を示し、ロールバックの速さをパターンの選択に結び付けます。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/overview-deployment-options/bluegreen-deployments.html
    title: "Blue/green deployments (AWS)"
    checked: 2027-01-02
    expect:
      - "blue/green deployments can mitigate common risks associated with deploying software, such as downtime and rollback capability."
      - "the blue/green deployment technique enables you to release applications by shifting traffic between two identical environments that are running different versions of the application."
  - url: https://learn.microsoft.com/en-us/azure/app-service/deploy-staging-slots
    title: "Set up staging environments in Azure App Service (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "to swap a staging slot with the production slot, make sure that the production slot is always the target slot."
      - "when auto swap is enabled from a slot into production, every time you push your code changes to that slot, app service automatically swaps the app into production after it's warmed up in the source slot."
  - url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
    title: "Deployments (Kubernetes)"
    checked: 2027-01-02
    expect:
      - "a deployment provides declarative updates for pods and replicasets ."
      - "you can define deployments to create new replicasets, or to remove existing deployments and adopt all their resources with new deployments."
review:
  expert: { by: "Hermes Japanese translation AI", date: "2027-01-02" }
  second: { by: "Hermes Japanese editorial AI", date: "2027-01-02" }
status: published
---

:::brief 金曜のディナー注文を止めたリリース

Marrow Lane Restaurants は 260 のフランチャイズ店舗の注文サイトを運営しています。先月、プラットフォーム チームは金曜の営業中に本番サーバーをインプレースで更新し、新しいチェックアウト サービスをリリースしました。設定キーが 1 つ欠けていたため、ディナーの混雑が始まる時点でチェックアウトが 22 分間停止し、200 件の注文が失われました。フランチャイズ評議会は、今後のすべての変更に書面のリリース計画を求めています。プラットフォームのリーダーは次のリリースに向けて 4 つの候補 (ブルー/グリーン、カナリア、ローリング、インプレース) を持ち、それぞれが先月の何を防げたかをエンジニア以外にも説明しなければなりません。

:::

## 4 つの戦略とそれぞれが除くリスク

4 つのパターンは、リリース中にサービスのコピーがいくつあるか、新しいバージョンが信頼される前にどれだけのトラフィックを受けられるかで異なります。

ブルー/グリーンは、同じ環境を 2 つ (1 つは稼働、1 つは待機) 保ちます。待機側に新しいバージョンをデプロイしてテストし、同じ 2 つの環境の間でトラフィックを 1 段階で切り替えます。古い環境は手を付けないので、復旧は再デプロイではなくトラフィックの切り替えです。このパターンはリリース中に 2 倍の容量が必要で、それが代償です。

カナリアは新しいバージョンをまず実ユーザーの小さな割合に送り、エラー率と遅延を見て、段階的に割合を広げます。実際のトラフィックでしか見つからない問題 (規模が大きくなると崩れるキャッシュ パターンなど) を捕まえます。2 つのバージョンを見分けられる監視と、分割を広げたり止めたりする制御された手段が必要です。

ローリングはサービスのインスタンスをバッチで置き換え、更新中もサービスを容量どおりに保ちます。インスタンス自体が同じ名前の背後で入れ替わるため、2 倍の容量もトラフィック分割も要りません。復旧はバッチを戻すか、更新を逆に進めることです。

インプレースは稼働中のインスタンスを直接更新します。最短の経路で追加容量も要りませんが、22 分の停止を生んだのはこのパターンです。使うのは、2 つ目のコピーを置けない環境 (テンプレートから作り直す単一ホストなど) に限るべきです。

| 戦略 | リリース中の追加容量 | トラフィック制御 | 速いロールバック | 最適な用途 |
|---|---|---|---|---|
| ブルー/グリーン | 期間中は 2 倍 | 環境間の 1 回の切り替え | 可能、戻すだけ | 1 段階の復旧が必要なリリース |
| カナリア | 小さなコピー 1 つとその割合 | バージョンごとの割合分割 | 小さなコピーを止めて落とす | 実トラフィックでしかリスクが現れない変更 |
| ローリング | 容量を超えるバッチ分 | なし、同じ入口 | バッチを逆に戻す | 定期的に更新する安定したサービス |
| インプレース | なし | なし | 再デプロイまたは復元 | 単一ホストとラボ環境 |

## 各パターンがトラフィックを切り替える仕組み

仕組みはプラットフォームごとに異なり、プラットフォームのページは 3 つの実装を示します。Azure App Service では、デプロイ スロットは独自のホスト名を持つ稼働中のアプリです。ステージング スロットにデプロイして検証し、リクエストを落とさずにスロットを本番へスワップします。ドキュメントは、本番スロットが常にスワップの対象でなければならないと明記しており、本番が新しいバージョンを向く前に、操作が新しいバージョンを準備してウォームアップします。スワップのあと、古いバージョンはステージング スロットに残り、すぐ戻せる状態になります。

Kubernetes では、デプロイがサービスの背後のポッドを管理し、ローリング更新が古いものを新しいものに制御された速度で置き換えます。速度を決める設定は 2 つです。`maxUnavailable` は更新中に停止してよいポッドの数、`maxSurge` は希望数より多く作ってよい数です。ドキュメントは両方の既定値を 25 パーセントとし、`maxUnavailable` を 30 パーセントにすると更新中も少なくとも 70 パーセントのポッドが利用可能な例を示します。

```yaml
kind: Deployment
apiVersion: apps/v1
metadata:
  name: checkout
spec:
  replicas: 12
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxUnavailable: 1
      maxSurge: 2
  template:
    metadata:
      labels: { app: checkout }
    spec:
      containers:
      - name: checkout
        image: registry.marrowlane.internal/checkout:2027.02
```

## ロールバックの速さが本当の成果物

先月の停止は、以前の状態を手作業で作り直す復旧になったため、修復に 40 分かかりました。戦略が用意するロールバック経路を比べます。ブルー/グリーンは、古いバージョンが動き続けているので、トラフィックを古い環境に向けるだけで戻り、数分の作業です。App Service ではこれが具体的になります。スワップしたバージョンが不具合を起こせば、同じ 2 つのスロットをもう一度スワップすれば、最後に正常だったサイトに戻ります。Kubernetes はリビジョン履歴を保ち、1 つのコマンドでデプロイを前のリビジョンに戻せます。カナリアは小さなトラフィック分割を閉じて戻します。インプレースのロールバックは古いビルドの再デプロイで、古いビルドを保管してテストしていた場合にだけ速くなります。2 つ目のコピーを置けない場合、残るのはインプレースだけで、それでも、合意した保守ウィンドウ内での内部サービスへの小さな変更に限って価値を持ちます。

フランチャイズ評議会は書面のリリース計画を求めました。計画の要となる行はロールバックの引き金です。境界内に保つべきメトリックと、外れたときに取るアクションです。ロールバックの引き金がないリリース計画は願望にすぎません。評議会は誰がリリースを止めるのかも尋ねました。ロールアウトを停止する権限を持つ役割を 1 つ、議論なしで停止を引き起こす信号を 1 つ (ベースラインを 5 分上回るエラー率など) 名指しします。

## 算術を示したロールアウトの例

チェックアウト サービスでは 12 レプリカを動かします。`maxUnavailable` 1、`maxSurge` 2 では、コントローラーは少なくとも 11 ポッドを利用可能に保ち、更新中に作るポッドの合計を 14 以下に抑えます。

```text
availability floor = replicas minus maxUnavailable = 12-1 = 11
capacity ceiling   = replicas plus maxSurge       = 12+2 = 14
batches            = 12 old pods replaced at 2 new pods per wave
                     12 / 2 = 6 waves, each wave: add 2, wait ready, retire 2 old
```

チームはこれに入口でのカナリア規則を組み合わせます。最初の 5 パーセントのセッションを、ローリング更新が始まる前に 1 時間だけ別のステージング スロットの新しいバージョンへ送ります。2 つのパターンは競合しません。早い段階で実トラフィックの小さな割合を流し、そのあとでバッチ置き換えを行うのは、完全な 2 つ目の環境を用意できないサービスでよく使う組み合わせです。

## データの変更はパターンが直さない部分

上記のどの戦略もコードと構成を入れ替えます。データベースの列を戻す戦略はありません。リリースが列を追加するなら、書き込み経路を互換に保ちます。1 つのリリースでは両方の形を書き、新しい形を読み、古い形は後のリリースで落とします。リリースがストアド プロシージャを書き換えるなら、ロールバック計画はデータベースの変更をアプリケーションの切り替えとは別に名指しする必要があります。ブルー/グリーンではこの判断を避けられません。トラフィックを切り替える瞬間に両方の環境が同じデータ層と通信し、スキーマが両方のバージョンを受け入れる必要があるからです。

:::exam-lens 制約から戦略を選ぶ

目標 2.2 では、シナリオに合わせてデプロイ戦略を実装することが求められます。判断の基準は、ロールバック要件と容量の予算から始めることです。1 段階の復旧と余った容量があればブルー/グリーンです。実トラフィックをテストに使い、影響範囲が小さければカナリアです。余った容量はないがステートレスなサービスならローリングです。インプレースは余った容量も安全なロールバック経路も提供しないため、顧客向けシステムでは避けるパターンです。よくある間違いは、ツールが最初にそうしていたからという理由でインプレースを既定と見なすことです。4 つの中で最も復旧が遅い選択だという点を見落とします。

:::
