---
id: saa-l-1.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.2]
lang: ja
title: "安全な VPC 設計: サブネット、セキュリティグループ、ネットワーク ACL、NAT、エンドポイント"
summary: "3 層 VPC を設計し、承認済みの通信経路とブロックしたままにすべきネットワーク経路を別々に検証します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/route-table-options.html
    title: "Example VPC routing options"
    checked: 2026-12-23
    expect: ["internet gateway", "private subnet"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html
    title: "Control AWS resource traffic using security groups"
    checked: 2026-12-23
    expect: ["stateful", "security group"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
    title: "Control subnet traffic with network ACLs"
    checked: 2026-12-23
    expect: ["stateless", "lowest numbered"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html
    title: "Regional NAT gateways for automatic multi-AZ expansion"
    checked: 2026-12-23
    expect: ["regional nat gateway", "availability zone"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/gateway-endpoints.html
    title: "Gateway endpoints"
    checked: 2026-12-23
    expect: ["gateway endpoint", "dynamodb"]
  - url: https://docs.aws.amazon.com/vpc/latest/reachability/what-is-reachability-analyzer.html
    title: "What is Reachability Analyzer?"
    checked: 2026-12-23
    expect: ["reachability analyzer", "configuration analysis tool"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-network-insights-analyses.html
    title: "AWS CLI reference: describe-network-insights-analyses"
    checked: 2026-12-23
    expect: ["networkpathfound", "eni_sg_rules_mismatch"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief レポートアプリがプライベートサブネットへ移行する
ある小売企業は、単一サーバーをパブリック Application Load Balancer、プライベートアプリケーションターゲット、および分離された PostgreSQL 層に置き換えています。変更チケットでは、顧客が到達できるのはロードバランサーのみとしています。アプリターゲットはデータベースと S3 へ到達できる必要があります。運用担当者は、承認済みワークフローが機能し、プライベートなアプリおよびデータベースリソースへの直接アクセスが制限されたままであることを証明しなければなりません。
:::

## ルールを書く前に想定ネットワーク経路を定義する

可用性目標に必要な複数の AZ にわたり、ロードバランサー、アプリケーション、データベース層ごとに別々のサブネットを作成します。パブリックサブネットはインターネットトラフィック用にインターネットゲートウェイへのルートを持ちます。インターネットアクセスはアドレッシングとネットワークルールにも依存します。そのパブリック経路が必要なリソースだけを配置してください。アプリターゲットは ALB の背後でプライベート IP アドレスを使用できます。データベースサブネットは VPC 内部接続のみが必要で一般的なインターネット経路が不要な場合、分離されたルートテーブルを使用できます。

| 送信元 | 宛先 | 設計上許可される内容 |
|---|---|---|
| 顧客クライアント | パブリック ALB リスナー | HTTPS アプリケーションのエントリーポイント |
| ALB | アプリターゲット | 想定アプリおよびヘルスチェックトラフィック |
| アプリターゲット | PostgreSQL エンドポイント | 承認済みアプリ層からのデータベースリスナー |
| アプリターゲット | S3 | 想定エンドポイント経由でスコープ付きロールを使う必要なオブジェクト操作 |
| レポート運用担当者 | 管理インターフェース | 短期間かつ監査可能な権限による承認済みアクセス方式 |

層間の想定トラフィックを記述するには security group を使用します。データベースの security group は、アプリに割り当てた security group からの必要な PostgreSQL リスナーを許可できます。これにより、プライベートサブネット内のインスタンスが変わるたびにデータベースルールを更新する必要がなくなります。ルール追加前にチケット内のプロトコルとポートを確認してください。送信元のアウトバウンドルールも確認します。トラフィックが許可されると、security group の接続追跡により対応する応答トラフィックが許可されます。サブネットの network ACL はステートレスであるため、戻りトラフィックにも適切な方向のルールが必要です。

## サブネットとリソースの適用役割を分ける

network ACL はサブネット境界で順序付きルールを評価します。先に評価すべきケースには小さいルール番号を使い、双方向で最初に一致するルールを確認してください。クライアント接続への応答にはサービスの待受ポートとは異なるポートが使われます。カスタム ACL を使う場合は、クライアントが期待する応答経路を考慮してください。security group はリソースに適用される許可ルールを組み合わせ、一致するトラフィックを追跡します。この設計では、整合的なサブネットポリシーとグループ間の精密なリソース権限の両方を組み合わせることができます。

ある AZ からはデータベース接続を開けるが別の AZ からは開けない状況を想定します。両 AZ の送信元 security group、サブネット ACL、ルート関連付けを比較してください。データベースエンドポイントの所有者と現在のライターが存在するサブネットも確認します。拒否の原因が文書化されたデータベース許可リストにある場合は、想定アプリグループまたはサブネットポリシーだけを更新します。インバウンドルールをすべて広げるとリクエストは通っても無関係なサービスが露出します。修正が必要だった特定経路の記録を明確に残してください。

## プライベートサービス経路か制御されたアウトバウンドを選ぶ

gateway endpoint は、そのトラフィックに NAT gateway を必要とせず、VPC から S3 や DynamoDB などの対応サービスへトラフィックをルーティングできます。関連するサブネットルートテーブルへ関連付け、ワーカーが適切なリージョンとサービスエンドポイントを使うことを確認します。ワークロードには引き続き IAM およびリソース権限が必要です。別サービスでそれが対応するプライベートアクセス方式である場合は interface endpoint を使用します。エンドポイントのネットワークインターフェース、DNS 動作、許可された呼び出し元、適用可能なエンドポイントポリシーを確認してください。ネットワーク接続はオブジェクト読み取り権限の証明ではありません。

インターネットへのアウトバウンド IPv4 接続では、ゾーン別 NAT gateway 設計または対象となる Regional NAT gateway を評価します。障害時にも生き残る AZ が承認済みアウトバウンド経路を維持できることを確認してください。これにより、プライベートインスタンスは自身へのパブリックインバウンドアドレスを持たずに、承認済み外部サービスへ通信を開始できます。アウトバウンド専用 IPv6 アクセスが必要なワークロードでは、IPv6 サブネット向けの egress-only internet gateway ルーティングとネットワークルールを確認します。インターネット依存のないデータベースは分離したままにできます。広いデフォルトルートを自動追加せず、各アプリ層に必要な出口だけを与え依存サービスを検証してください。

## 承認済み Reachability Analyzer の結果を調べる

[AWS CLI の Reachability Analyzer 例](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-network-insights-analyses.html#examples)では、正常に完了した分析と到達可能な経路を区別します。例示結果では、選択した security group ルールが指定ポートを許可しない場合に `ENI_SG_RULES_MISMATCH` が返されます。次の読み取り専用版は、テスト用アプリインターフェースからトレーニング用データベースインターフェースなど、サンドボックス経路 1 本の分析を照会します。例示の分析 ID は置き換え、分析を実行したリージョンを使用してください。

```bash
aws ec2 describe-network-insights-analyses --region eu-west-1 \
  --network-insights-analysis-ids nia-02207aa13eb480c7a \
  --query 'NetworkInsightsAnalyses[0].{Status:Status,PathFound:NetworkPathFound,Explanations:Explanations[].ExplanationCode}' \
  --output json
```

この例示結果の射影は、分析が完了しモデル化経路がブロックされたことを示します。データベースリスナーの状態や認証済み SQL クエリの結果を示すものではありません。

```json
{"Status":"succeeded","PathFound":false,"Explanations":["ENI_SG_RULES_MISMATCH"]}
```

続いて対象の security group を調べ、チケットと比較します。Reachability Analyzer は設定された経路をモデル化します。ポリシー変更後は承認済みテストターゲットから別途アプリケーション検証を実行してください。接続成功にはネットワーク経路と、動作し認可されたサービスの両方が必要です。分析した送信元と宛先、選んだプロトコル、通常のアプリ接続結果を記録します。さらに承認済みのネガティブテストを行い、パブリックサブネットから直接データベースセッションを開けないことを確認してください。期待される障害境界を保ったまま両方をテストします。

:::exam-lens ルーティング、トラフィックフィルタリング、アプリアクセスを区別する
ルートテーブルはネクストホップを選びます。security group と network ACL は異なる範囲でトラフィックを制御し、戻りトラフィックの扱いも異なります。エンドポイント経路と IAM ポリシーは、サービスへの到達方法と到達後にプリンシパルが実行できる操作という別々の判断を扱います。
:::

## リハーサル中に戻り経路をテストする

各ポジティブテストについて、送信元、宛先、プロトコル、宛先ポートを記録します。ステートレスなサブネット制御のレビューにはクライアント応答経路を含めてください。往路が健全でも応答が破棄されるとクライアントからは到達不能に見えます。プライベートエンドポイントと稼働中のアプリが両方存在しても、サブネット制御が想定リクエストを失敗させる場合があります。

設定分析の後に、選択したアプリインスタンスから接続をテストします。意図したサービスホスト名で TLS ネゴシエーションが成功し、許可されたトレーニングリクエストに対して期待どおりの応答を受け取ることを確認します。アプリに認可エラーが出る場合は、アイデンティティとエンドポイントポリシーを確認します。タイムアウトが発生する場合は、その送信元に対して記録された DNS 名前解決とネットワーク経路を調べてください。エッジからデータベースへのブロック経路テストも変更記録に残します。

デプロイでは 1 層ずつ変更し、直前のレビュー済みルールを維持します。各変更のたびにリクエストとロードバランサーターゲットのヘルスを確認してください。ある AZ で動作する設定でも、異なるサブネット関連付けを持つ別の AZ がリクエストを処理すると失敗することがあります。
