---
id: saa-l-2.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: ja
title: "高可用性の基礎: リージョン、アベイラビリティーゾーン、Route 53、単一障害点の排除"
summary: "複数 AZ、ロードバランシング、ヘルスチェック、Route 53 ルーティングを用いてコンポーネント障害や AZ 障害に耐えるアーキテクチャを設計します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/wellarchitected/latest/reliability-pillar/rel_fault_isolation_multiaz_region_system.html
    title: "REL10-BP01 Deploy the workload to multiple locations"
    checked: 2026-12-23
    expect: ["availability zones", "multiple locations"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/target-group-health-checks.html
    title: "Health checks for Application Load Balancer target groups"
    checked: 2026-12-23
    expect: ["fails open", "target.responsecodemismatch"]
  - url: https://docs.aws.amazon.com/Route53/latest/APIReference/API_AliasTarget.html
    title: "Route 53 AliasTarget API reference"
    checked: 2026-12-23
    expect: ["evaluatetargethealth", "target groups"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/routing-policy.html
    title: "Choosing a routing policy"
    checked: 2026-12-23
    expect: ["latency", "weighted", "geolocation"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/health-checks-how-route-53-chooses-records.html
    title: "How Amazon Route 53 chooses records when health checking is configured"
    checked: 2026-12-23
    expect: ["evaluate target health", "secondary record"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/elbv2/describe-target-health.html
    title: "AWS CLI reference: elbv2 describe-target-health"
    checked: 2026-12-23
    expect: ["--target-group-arn", "targethealthdescriptions"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html
    title: "Regional NAT gateways for automatic multi-AZ expansion"
    checked: 2026-12-23
    expect: ["regional nat gateway", "automatic mode"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes"
    checked: 2026-12-23
    expect: ["standby replica", "synchronously replicates"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 請求ポータルが唯一のアベイラビリティーゾーンを失った
ある保険会社は単一の EC2 インスタンスでポータルと MySQL データベースを実行しています。電源障害でポータルが 5 時間停止しました。変更チケットは、1 つのアベイラビリティーゾーンが障害を起こしても顧客が請求送信を継続できる構成を求めています。事業目標は年間可用性 99.95% です。査定担当者も障害前後に送信された請求が記録されたか明確に判別できる必要があります。
:::

## ブラウザから永続ストレージまで請求を追う

1 つのリージョンには複数のアベイラビリティーゾーン（AZ）が含まれます。EC2 インスタンスとシングル AZ の EBS ボリュームはそれぞれ 1 つの AZ に存在します。サブネットも 1 つの AZ に属するため、同じ AZ 内の 2 サブネットを選んでも同一障害境界内の 2 ネットワーク範囲にしかなりません。Application Load Balancer（ALB）と EC2 Auto Scaling グループは異なる AZ のサブネットにまたがることができます。データ経路では RDS Multi-AZ DB インスタンスが別 AZ にスタンバイを提供します。現在のインスタンスアドレスを保存せずデータベースエンドポイントを使用してください。アップロードは AZ 間で冗長保存される適切な S3 ストレージクラスに置きます。ブロックストレージに依存する自己管理サービス向けには EBS も対応構成で Multi-AZ ボリュームを提供します。コンピュートとアプリの復旧はボリュームフェイルオーバーとは別に計画してください。

ポータルは文書アップロードと対応する DB レコードを含め請求単位で継続できる必要があります。DB コミット後に HTTP 応答を失った顧客は再試行する可能性があります。クライアント生成の送信 ID を使えば重複請求を作らず初回試行を照会できます。セッション状態もターゲット変更に耐える必要があります。ブラウザが任意インスタンスへ再接続できるよう、共有ストアまたはクライアントリクエスト検証で既存セッションを扱います。

明白なブラウザから DB の経路以外にある依存関係も探してください。たとえば外部の住所検証サービスへの通信です。ゾーン別パブリック NAT gateway を使うなら各 AZ に専用ゲートウェイとローカルルートを用意します。一方 Regional NAT gateway が設計に適するなら、単一のリージョナルゲートウェイ ID で複数 AZ のアウトバウンドを提供できます。自動モードではワークロードのある AZ へ拡張されます。[VPC ユーザーガイド](https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html) が両モードとルーティング構成を説明しています。生存サブネットからのアウトバウンド呼び出しをテストし、下流の送信元アドレス許可リストも考慮してください。

## 障害の前にキャパシティを確保する

負荷テストで請求送信ピークが毎秒 180 リクエスト、3 AZ の各ターゲットが安全に処理できる上限が毎秒 90 リクエストだとします。通常時は各 AZ が毎秒 60 リクエストを処理します。1 AZ が停止すると健全な 2 AZ が各 90 を処理し、前提条件下ではちょうどピークを賄えます。偏ったトラフィック、同時デプロイ、DB 接続競合に備えて余力を加えましょう。障害 AZ が外れても既存の健全キャパシティで継続できることを目指します。新インスタンス起動はアプリが許容するより長くかかる場合があります。

年間可用性 99.95% の例示バジェットは 365 日で約 4 時間 23 分です。5 時間の障害はすでに超過しています。Web 層 99.99% と DB 層 99.95% の独立直列依存を概算すると全体は約 99.94% になります。最も復旧が遅いのが DB である場合、滅多に落ちない層を改善しても効果が小さいことを示しています。製品 SLA は独自条件で測定されます。ポータル目標の追跡には外部プローブと本番テレメトリで成功請求トランザクションを計測します。

:::predict 3 AZ フリートがピーク時 180 req/s を必要とし、各 AZ の上限が 75 req/s の場合、ピーク時に 1 AZ を失えますか。
生存する 2 AZ の合計上限は毎秒 150 リクエストです。AZ ごとの事前プロビジョニング容量を増やすか、ピーク負荷を下げるか、需要を容量内に収める縮退モードを定義してください。
:::

## 変更中にターゲットグループを調べる

サンドボックスの請求リスナー向けに最初の [AWS CLI target-health 例](https://docs.aws.amazon.com/cli/latest/reference/elbv2/describe-target-health.html#examples) を適応させます。このコマンドは読み取り専用です。サンドボックスのターゲットグループ ARN とリージョンに置き換えてください。アカウント番号と ID は例示です。

```bash
target_group_arn='arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/claims-training/73e2d6bc24d8a067'
aws elbv2 describe-target-health --region eu-west-1 \
  --target-group-arn "$target_group_arn" \
  --query 'TargetHealthDescriptions[].{Target:Target.Id,State:TargetHealth.State,Reason:TargetHealth.Reason}' \
  --output json
```

下のシミュレーション出力は応答スキーマからターゲット ID、状態、理由を表示します。正常ターゲットには理由コードがありません。2 つ目は設定された成功マッチャー外の応答コードを返しました。

```json
[
  {"Target": "i-0123456789abcdef0", "State": "healthy", "Reason": null},
  {"Target": "i-0fedcba9876543210", "State": "unhealthy", "Reason": "Target.ResponseCodeMismatch"}
]
```

新規デプロイターゲットがすべてヘルスパスでリダイレクトを返すなら、対象ポート・パスと許可ステータスコードを確認してください。そのパスが実際にリクエスト処理可能か検証していることも確かめます。DB 障害が運用担当者に見えるよう、完全な請求トランザクションも別途プローブしてください。有効 AZ 全体でターゲットグループの全ターゲットが異常になった場合、ALB はフェイルオープンして異常ターゲットへルーティングすることがあります。ダッシュボードを緑にするためだけにマッチャーを広げるのではなく、応答コードを診断してください。

## 各エンドポイントの DNS 判定を選ぶ

ターゲットチェックは ALB が特定バックエンドへ送るべきかを答え、Route 53 は DNS 応答を選びます。Route 53 エイリアスが ALB を指し `EvaluateTargetHealth` を有効にする場合、登録ターゲットを持つ各関連ターゲットグループに正常ターゲットが必要であり、登録ターゲットのない関連ターゲットグループは異常とみなされます。ロールアウト中にターゲットグループをアタッチする前に空グループのエイリアス影響を確認してください。フェイルオーバーペアでは健全なセカンダリを維持し、ALB の個別ターゲットとは別にヘルス設定をテストします。

再帰リゾルバーは Route 53 が選択を変更した後もキャッシュ済み応答を返し続けることがあります。アプリも再試行と既存接続を扱う必要があります。演習中は通常リゾルバーを使うクライアントと新しい DNS ルックアップの両方で計測してください。メンテナンスエンドポイントは請求受付可否を顧客へ明確に示すべきです。リージョン障害時の混乱を減らせますが、請求送信目標の達成には稼働する復旧スタックが必要です。

| DNS 要件 | Route 53 ポリシー | 運用上の判断 |
|---|---|---|
| プライマリ異常時にバックアップを使う | Failover | セカンダリも落ちた場合を含めプライマリ障害時動作を検証する |
| 変更中に DNS 応答の一部を移行する | Weighted | DNS キャッシュが重みと実量を分離するため実リクエスト率を確認する |
| ユーザー位置から低レイテンシのリージョンを優先する | Latency | 候補リージョンに準備済みアプリスタックをデプロイする |
| 地理的位置でエンドポイントへ割り当てる | Geolocation | より具体的条件に一致しない場所用のデフォルトレコードを用意する |

## 1 AZ 受け入れテストを実行する

承認済み演習として分離環境で 1 AZ のアプリターゲットを停止します。AZ ごとの正常ターゲット数、請求成功率、復旧時間、テスト請求 ID を記録してください。受け付けた各請求でアップロード結果と DB 結果を照合します。レビュー漏れルート依存を見つけるためアウトバウンド検証呼び出しも含めてください。その後 AZ を復旧して正常キャパシティ回復を確認してから次の障害テストへ進みます。リージョン災害復旧は別の受け入れ基準による演習が必要です。

:::exam-lens デプロイ境界を障害に合わせる
1 AZ 内の複数インスタンスはインスタンス冗長性を高めます。AZ 喪失に耐えるには別 AZ に準備済みキャパシティと生存データ経路が必要です。ALB ヘルスはターゲット選択を制御し、Route 53 ヘルスは DNS 選択を制御します。質問で述べられた障害に適したルーティングポリシーと復旧機構を選んでください。
:::
