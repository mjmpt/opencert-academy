---
id: clf-l-4.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.1]
lang: ja
title: "AWS pricing model: On-Demand、Savings Plans、Spot、capacity"
summary: "workload に応じた購入 option、commitment の残余費用、Spot interruption、tenancy と license requirement を評価します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-purchasing-options.html
    title: "Amazon EC2 billing and purchasing options (AWS documentation)"
    checked: 2026-12-24
    expect: ["On-Demand Instances", "Spot Instances", "Dedicated Hosts", "Reserved Instances", "Savings Plans", "Capacity Reservations"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/what-is-savings-plans.html
    title: "What are Savings Plans? (AWS documentation)"
    checked: 2026-12-24
    expect: ["one or three year period", "All upfront", "Partial upfront", "No upfront"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/concepts-reserved-instances-application.html
    title: "How billing works with Reserved Instances (AWS documentation)"
    checked: 2026-12-24
    expect: ["pay for the entire term", "upfront, partially upfront, or monthly"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["capacity reservations", "pricing models"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/spot-instance-termination-notices.html
    title: "EC2 Spot Instance interruption notices (AWS documentation)"
    checked: 2026-12-24
    expect: ["two-minute warning", "hibernation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 動画分析 workload の compute 更新
動画分析会社は、平日 1 日 8 時間、20 台の EC2 を使う batch workload を更新します。購入案を比べる際は利用パターン、契約の時間単位 commitment、残る storage/network charge、Spot interruption を一緒に確認します。
:::

ある動画分析スタートアップは 4 種類のコンピューティングワークロードを運用していますが、請求額が売上より速いペースで増えています。Web API は年間を通じて 24 時間一定の負荷で稼働しています。夜間のバッチジョブは映像を処理するもので、中断されても再開でき、完了時刻に厳密な制約はありません。ライセンス付きデータベースはライセンスがソケット単位でカウントされるため、物理サーバーが必要です。また年に 2 回、大規模な顧客デモを実施するため、その日は特定の 1 つのアベイラビリティゾーンに確実にキャパシティを確保しておく必要があります。財務リードがチケットを起票しました。「各ワークロードについて、要件を満たす最も安価な選択肢と、何にコミットすることになるかを整理してください。」

## ワークロードの実測値から購入オプションを選ぶ

### コンピューティング購入オプション

| オプション | 仕組み | コミットメント | 適した用途 |
|---|---|---|---|
| **オンデマンドインスタンス（On-Demand Instances）** | 稼働した分を秒または時間単位で支払う | なし | 短期間、予測不能、新規ワークロード、テスト |
| **Savings Plans** | 1 年または 3 年間、1 時間あたりのコンピューティング利用額（ドル）にコミットして割引を受ける | 1 年または 3 年 | インスタンスタイプやサービスが変わる可能性のある定常利用 |
| **リザーブドインスタンス（Reserved Instances, RIs）** | リージョンまたは AZ 内の特定インスタンス構成に 1 年または 3 年間コミットする | 1 年または 3 年 | 構成が決まっている定常利用。RDS など他サービスでも提供 |
| **スポットインスタンス（Spot Instances）** | 余剰の EC2 キャパシティを大幅割引で利用。AWS は 2 分前の通知で回収する場合がある | なし | 耐障害性があり柔軟なジョブ: バッチ、CI ビルド、レンダリング、分析 |
| **Dedicated Hosts** | 顧客専用の物理サーバー。ソケット数やコア数が可視化される | オンデマンドまたは予約 | ソケット単位・コア単位のライセンス、コンプライアンス要件 |
| **Dedicated Instances** | 他顧客と共有しないハードウェア上でインスタンスを実行（ホストレベルの制御なし） | オンデマンドまたは予約 | ライセンス要件はないが物理分離が必要な場合 |
| **オンデマンドキャパシティ予約（On-Demand Capacity Reservations）** | 特定 AZ のキャパシティを任意の期間予約し、オンデマンド料金で支払う | なし。いつでもキャンセル可能 | イベントや復旧計画向けにキャパシティを確実に確保したい場合 |

### Savings Plans の詳細

Savings Plans にはいくつかの種類がありますが、本試験で特に重要なのは次の 2 つです。

- **Compute Savings Plans**: インスタンスファミリー、サイズ、AZ、リージョン、OS を問わず EC2 の利用に適用され、さらに AWS Fargate と AWS Lambda にも適用されます。最も柔軟性が高いプランです。
- **EC2 Instance Savings Plans**: 1 つのリージョン内の特定のインスタンスファミリーに適用され、柔軟性を抑える代わりに割引率が大きくなります。

たとえば 1 時間あたり 10 ドルのコンピューティング利用額にコミットした場合、その金額までの利用には割引料金が適用され、超過分はオンデマンド料金で課金されます。

### 前払いオプション

Savings Plans とリザーブドインスタンスでは、**全額前払い（all upfront）**、**一部前払い（partial upfront）**、**前払いなし（no upfront）**を選べます。前払い額が大きいほど割引率が高くなります。また、3 年契約は 1 年契約より割引率が高くなります。

### AWS Organizations での割引共有

AWS Organizations の一括請求（コンソリデーティッドビリング）を使うと、あるアカウントで購入したリザーブドインスタンスや Savings Plans の割引を、同じ組織内の別アカウントの一致する利用量に適用できます。管理アカウントから特定アカウントへの共有をオフにすることも可能です。これにより、中央チームが全社分のコミットメントをまとめて購入できます。

### データ転送料金

| トラフィック | 一般的な課金 |
|---|---|
| インターネットから AWS への**インバウンド** | 原則無料 |
| AWS からインターネットへの**アウトバウンド** | GB 単位で課金。利用量が増えるほど単価が下がる |
| **リージョン間** | GB 単位で課金 |
| 同一リージョン内の**アベイラビリティゾーン間** | 多くのサービスで課金 |
| プライベート IP を使った**同一 AZ 内** | 多くの場合無料 |

アウトバウンドデータ転送は、コンピューティング、ストレージと並ぶ 3 大コスト要因の 1 つです。Amazon CloudFront を使うと、ユーザーへのコンテンツ配信コストを下げられる場合があります。

### ストレージ料金

ストレージは主に GB・月単位で課金されます。安価なクラスではストレージ単価を下げる代わりに、取り出し料金、最小保管期間、またはアクセス速度の低下というトレードオフがあります。S3 Standard は S3 Glacier Deep Archive より GB 単価が高いものの、取り出し料金はかかりません。EBS ボリュームタイプは性能によって価格が異なり、プロビジョンド IOPS を追加するとコストが増えます。S3 の PUT や GET などのリクエスト数にも課金されます。

## 実際の仕組み

財務リードとアーキテクトは各ワークロードを整理します。

```text
ワークロード             パターン                          選択
Web API                  24x7 定常稼働、来年コンテナへ     Compute Savings Plan（1 年、
                         移行する可能性あり                前払いなし、ベースラインに合わせて購入）
夜間バッチ               中断可能、開始・終了時刻は柔軟    スポットインスタンス（複数インスタンスタイプ、
                                                           ジョブで進捗をチェックポイント保存）
ライセンス付き DB        ソケット単位のライセンス          Dedicated Host
デモ実施日               年 2 日、特定 AZ で確実に確保     デモ期間中のみオンデマンドキャパシティ予約、
                                                           終了後にキャンセル
ベースライン超過分       ピーク、テスト                    オンデマンド
```

### Savings Plan のサイズ決定

アーキテクトは Billing and Cost Management コンソールで Savings Plans の推奨事項を開きます。過去 30 日間の実績に基づき、推奨される時間あたりのコミットメント額と推定削減額が表示されます。チームはコミットした金額を無駄なく使い切れるよう、定常ベースラインよりやや少なめの金額にコミットし、ピーク分はオンデマンドで実行します。

### スポットインスタンスを安全に使う工夫

バッチジョブは動画ファイル 1 本ごとに進捗を保存します。AWS がスポットインスタンスを停止または終了するときの通知は通常 2 分前ですが、通知の配信はベストエフォートです。休止の場合は、通知と同時に休止の処理が始まります。ファイルの処理中も進捗を定期的に保存し、次のインスタンスが直前のチェックポイントから再開できるようにします。複数のインスタンスタイプを指定しておくことで、余剰キャパシティを確保できる可能性を高めます。

### 請求額の比較

```text
月間コンピューティング（計画単位）
                     変更前（すべてオンデマンド）  変更後
Web API                      100                    72   (Savings Plan)
夜間バッチ                    60                    18   (スポット)
ライセンス付き DB             40                    40   (Dedicated Host、必須)
デモ用キャパシティ             0                     3   (キャパシティ予約、2 日間)
合計                         200                   133
```

## よくある落とし穴

- **中断可能なバッチジョブをオンデマンドで実行すること。** 大幅な割引が得られるスポットインスタンスが適しています。
- **停止できない本番データベースをスポットに配置すること。** スポットキャパシティは回収される可能性があります。中断を許容する設計が必要です。
- **定常利用量を超えるコミットメントを購入すること。** 未使用のコミットメントにも料金が発生するため、ベースラインに合わせてサイズを決めてください。
- **Dedicated Hosts と Dedicated Instances を混同すること。** ライセンス管理に必要なソケット数とコア数の可視性を提供するのは Dedicated Hosts のみです。
- **キャパシティ予約を割引オプションだと考えること。** オンデマンド料金でキャパシティを保証する仕組みです。割引を得るには Savings Plan と組み合わせてください。

## 試験のポイント

- ワークロードの要件に応じて、オンデマンド、Savings Plans、リザーブドインスタンス、スポット、Dedicated Hosts、Dedicated Instances、キャパシティ予約を使い分ける。
- 1 年および 3 年の契約期間と前払いオプションを把握する。
- AWS Organizations 内のアカウント間で割引がどのように共有されるかを説明する。
- データ転送料金（インバウンドは原則無料、アウトバウンドとリージョン間は課金）を説明する。
- ストレージクラスによってストレージ価格と取り出しコスト・速度のバランスが変わることを理解する。

## まとめ

- オンデマンドはコミットメント不要であり、Savings Plans とリザーブドインスタンスは 1 年または 3 年のコミットメントと引き換えに割引料金を提供します。
- Compute Savings Plans は最も柔軟で、Fargate や Lambda にも適用されます。
- スポットは中断可能な処理に最も安価であり、回収前には 2 分前の通知が行われます。
- Dedicated Hosts はソケット単位のライセンスに対応し、キャパシティ予約は特定 AZ のキャパシティを保証します。
- インバウンドデータ転送は原則無料、アウトバウンドとリージョン間転送は課金され、ストレージ価格はクラスによって異なります。

## 利用コミットメントと追加費用を分けて見積もる

Savings Plans は対象 compute usage の料金を下げますが、利用されない commitment を無駄にすることがあります。まず 4 週間以上の時間別 usage を見て、最低限継続する量だけを commitment 候補にします。EC2 Instance Savings Plans、Compute Savings Plans、On-Demand、Spot は柔軟性や対象が異なります。Savings Plan は capacity reservation ではなく、discount も請求額の上限ではありません。

On-Demand Capacity Reservation は指定 Availability Zone に capacity を確保する仕組みで、単独では 40% discount を提供しません。Dedicated Instance は host tenancy 分離を提供しますが、per-socket license requirement を自動的に満たす Dedicated Host と同じではありません。license term と placement requirement を別々に確認します。

Spot は interruption を許容できる workload に限ります。checkpoint、retry、job queue を用意し、通知を受けて安全に終了できるかを test します。Spot は常時 capacity 保証ではありません。storage、data transfer、load balancer など compute 以外の費用も月次 estimate に含めます。

## 購入変更を小さな証拠セットで検証する

承認前に Cost Explorer で instance family、Region、時間帯ごとの実利用を確認し、Pricing Calculator で同じ構成を見積もります。購入後は請求明細と Savings Plans utilization/coverage を比較し、予測外の idle commitment や residual cost を調べます。estimate と実績が違う場合は、利用時間、data transfer、storage、license、shared discount eligibility を分けて調査します。

:::predict 確認前に予測する: finance lead が 20 台分の On-Demand Capacity Reservation に 40% discount があると言い、Dedicated Instance で socket 単位 database license 要件を満たすと主張しています。何を訂正しますか。
Capacity Reservation は指定 AZ の capacity を予約しますが、それ自体で 40% discount を与えません。Dedicated Instance は Dedicated Host と同じ socket/host 可視性を提供しません。割引、capacity、license 条件を分けて確認します。
:::
:::warning commitment は請求額の上限ではない
- Savings Plans は適格 compute usage の料金を下げますが、unused commitment や非 compute charge を消しません。
- Spot は中断され得ます。checkpoint 可能な job に使い、予測可能な連続 capacity と取り違えないでください。
- Dedicated Instance と Dedicated Host は同じ tenancy/license control ではありません。
:::
:::exam-lens CLF-C02 objective clf-4.1: pricing model を比較する
- On-Demand は柔軟性、Savings Plans/Reserved Instances は適格な継続利用への割引、Spot は中断可能 workload、Capacity Reservation は AZ capacity 予約です。
- 購入前に実利用と残余費用を測り、購入後に utilization、coverage、請求差を確認します。
:::
