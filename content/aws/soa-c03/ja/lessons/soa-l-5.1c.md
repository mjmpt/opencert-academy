---
id: soa-l-5.1c
exam: soa-c03
exam_version: exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)
objective_ids:
- soa-5.1
lang: ja
title: '1 つのアカウントにおけるネットワーク保護サービスの監査: Network Firewall、AWS WAF、Shield、DNS Firewall'
summary: 各保護サービスがどの層をフィルタリングするか、1 つのアカウントで各サービスをどう監査するか、そして監査をトラフィックとコストに見合った規模に保つ方法を解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/network-firewall/latest/developerguide/what-is-aws-network-firewall.html
  title: What is AWS Network Firewall?
  checked: 2026-12-08
  expect:
  - Network Firewall
  - stateful
- url: https://docs.aws.amazon.com/waf/latest/developerguide/what-is-aws-waf.html
  title: What are AWS WAF, AWS Shield Advanced, and AWS Firewall Manager?
  checked: 2026-12-08
  expect:
  - AWS WAF
  - web ACL
- url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/resolver-dns-firewall-overview.html
  title: How Resolver DNS Firewall works
  checked: 2026-12-08
  expect:
  - DNS Firewall
  - domain list
review:
  expert:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
外部監査で、クラウドチームは、ある本番アカウントについて、どのネットワーク保護サービスが導入されているか、それぞれが何を対象としているか、そしてどのような不備が残っているかを示すよう求められています。このアカウントには、パブリックの Application Load Balancer、アウトバウンドのインターネットアクセスを持つ VPC、ワークロードからの DNS クエリの一群があります。監査人はマルチアカウントの設計は求めていません。チームには 2 週間と限られた予算があります。1 つのアカウントの在庫を作成し、保護されていない経路を見つけ、重要な不備を解消するための最小限の変更を提案する必要があります。

このレッスンは、ドメイン 5.1 のタスクで挙げられている保護サービスを扱います。各サービスは異なる層で動作します。AWS WAF は Web リクエストをフィルタリングし、AWS Network Firewall は VPC 内を通過するトラフィックを検査し、Route 53 Resolver DNS Firewall は DNS クエリをフィルタリングし、AWS Shield は分散型サービス妨害（DDoS）攻撃からの保護を提供します。試験では、ある制御がどの層を保護するか、そして問題に示されたトラフィックに合うかどうかを知っているかが問われます。
:::

## 押さえておくべきこと

### AWS WAF: アプリケーションの入口における Web リクエスト

AWS WAF は、Web リクエストを検査することで Web アプリケーションを保護します。Web アクセスコントロールリスト（Web ACL）を作成し、Application Load Balancer、Amazon CloudFront ディストリビューション、API など、対応するリソースに関連付けます。Web ACL には、リクエストのプロパティに基づいてリクエストを許可、ブロック、またはカウントするルールが含まれます。ドキュメントによると、新しいルールをテストするときは、ブロックする前に一致したリクエストをカウントできます。新しいルールが実際のユーザーをブロックするおそれがある場合は、カウントモードを使ってください。

WAF のログには、リクエストと、それに一致したルールが記録されます。これらのログは、ルールが機能していることを示す監査の証拠になります。ログは CloudWatch Logs、Amazon S3 バケット、または Amazon Data Firehose の配信ストリームに送ることができます。

### AWS Shield: DDoS 保護

AWS Shield は DDoS 攻撃からの保護を提供します。WAF のドキュメントでは、AWS Shield Advanced を、必要なアプリケーションに対して Web ACL の上に追加される保護として説明しています。監査では、Shield Advanced の対象となるリソースと、サービスに標準で付属する保護に依存するリソースを示してください。保護リストに含まれていないリソースに対して Shield Advanced の保護を主張しないでください。

### AWS Network Firewall: VPC 内の検査

AWS Network Firewall は、VPC 向けのステートフルなマネージドのネットワークファイアウォールであり、侵入検知と侵入防止のサービスでもあります。これを通過するトラフィックを検査します。アウトバウンドの経路のトラフィックをファイアウォールのエンドポイントを経由させると、ファイアウォールがルールグループを適用します。要件が Web リクエストだけでなく、VPC レベルでアウトバウンドやイースト・ウエストのトラフィックを検査することである場合に使います。

ファイアウォールには、専用のサブネットとルートテーブルの変更が必要です。誤ったルートでアウトバウンドのトラフィックがすべて止まることがあるため、デプロイの前にルーティングを計画してください。

### Route 53 Resolver DNS Firewall: DNS クエリ

Resolver DNS Firewall は、Route 53 VPC Resolver を通じて VPC の外に出る DNS クエリについて、サイトへのアクセスを制御し、DNS レベルの脅威をブロックします。ドメインリストとルールをルールグループにまとめ、そのルールグループを VPC に関連付けます。ドキュメントによると、DNS Firewall はドメイン名でフィルタリングします。その後に続くトラフィックの内容は検査しません。ドメインリストを使うルールでは、特定の種類のクエリを通過させることができ、ブロックされたクエリへの応答をカスタマイズすることもできます。

### 層の選び方

| リスク | 制御 | 層 | 監査の証拠 |
|---|---|---|---|
| アプリケーションへの悪意のある Web リクエスト | AWS WAF の Web ACL | アプリケーション（HTTP） | Web ACL のルール、WAF のログ |
| インターネットに公開されたリソースへの大規模な DDoS | AWS Shield Advanced | ネットワークとアプリケーション | 保護対象のリソースの一覧 |
| VPC 内の望ましくないアウトバウンドまたはイースト・ウエストのトラフィック | AWS Network Firewall | ネットワーク（VPC 内の検査） | ファイアウォールのルールグループ、フローログ |
| 悪意のあるドメインを解決しているワークロード | Resolver DNS Firewall | DNS | ルールグループ、クエリのログ |

## 実際の仕組み

アカウントとリージョンの保護サービスの在庫を作成します。以下のコマンドは、Web ACL、ファイアウォール、DNS Firewall のルールグループを一覧表示します。WAF のコマンドにはスコープが必要で、リージョナルスコープは、そのリージョンのロードバランサーと API ゲートウェイに適用されます。

```bash
aws wafv2 list-web-acls --scope REGIONAL
aws networkfirewall list-firewalls
aws route53resolver list-firewall-rule-groups
```

次に、ロードバランサーの Web ACL を確認します。以下のコマンドは、リソースの ARN に関連付けられた Web ACL を取得します。ARN は、ご自身のアカウントのロードバランサーに置き換えてください。

```bash
aws wafv2 get-web-acl-for-resource \
  --resource-arn arn:aws:elasticloadbalancing:us-east-1:111122223333:loadbalancer/app/shop/0example
```

コマンドが Web ACL を返さない場合、そのロードバランサーには WAF の保護がありません。その結果は、担当者とリスクを付けて不備の一覧に記載します。

続いて、DNS Firewall の関連付けを確認します。ルールグループは、作成されているだけでなく、VPC に関連付けられている必要があります。Resolver のコマンドで関連付けを一覧表示し、VPC ID が表示されることを確認します。

```bash
aws route53resolver list-firewall-rule-group-associations
```

最後に、レポートを作成します。各行には、リソース、保護サービス、層、証拠となるコマンド、判断を記載します。不備とは、サービスが設定されていない行、テスト期間を超えてカウントモードのままになっているサービスを持つ行、またはログがないサービスを持つ行です。不備ごとに変更を 1 つ提案し、新しいツールの長いリストは避けてください。要件どおり監査は 1 つのアカウントに限定し、マルチアカウントの可視化は別のプロジェクトであることを記してください。

提案ではコストが重要です。各サービスが検査するトラフィックを明記し、リスクをカバーできる最小の層を選んでください。大量のインターネットトラフィックの経路にあるファイアウォールは、1 つのロードバランサーに付ける Web ACL よりも運用コストがかかります。このレッスンは価格を示していないため、判断の前に、料金ページで現在の料金を確認してください。料金は変わるためです。

```oca-lab
{
"id":"soa-531-protection-audit-branch","type":"branch","title":"保護コントロールを追跡する","prompt":"インシデントの証拠から、最初に確認すべきコントロールプレーンを特定します。","start":"request","nodes":{"request":{"prompt":"監査チケットにはリクエスト URI、WAF のブロックアクション、一致したマネージドルールが記録されています。Network Firewall のフローレコードでは接続が検査サブネットに到達しています。管理者は最初に何を確認すべきですか？","choices":[{"label":"記録された URI について web ACL のルール一致と変更履歴を確認する。","verdict":"best","outcome":"証拠はアプリケーションリクエストに対する判断を示しています。","explain":"WAF のレコードには web ACL のルールとリクエスト URI が記録されています。この証拠はアプリケーション層の判断を直接特定し、承認済みの変更と比較できるルールとイベントを示します。","next":"scope"},{"label":"ブロックされたリクエストは必ず VPC の検査レイヤーで失敗したはずなので、Network Firewall のルートを変更する。","verdict":"avoid","outcome":"このリクエストの証拠ではネットワークルートの変更は裏付けられません。","explain":"記録されたフローは検査サブネットに到達し、WAF イベントには明示的なブロックとルール一致が記録されています。ルーティングを変更しても記録された web ACL の判断には対処できず、無関係なトラフィックに影響する可能性があります。"}]},"scope":{"prompt":"ルール履歴には新しい URI 条件があり、同じホストへの他のリクエストは成功しています。影響に見合った次の対応は何ですか？","choices":[{"label":"条件を承認済みのアプリケーション要件と比較し、変更管理プロセスで範囲を絞ったルール調整をテストして、一致したリクエストを確認する。","verdict":"best","outcome":"修正は変更された条件と観測可能な証拠に結び付いています。","explain":"範囲を絞った比較で意図した保護を維持しながら、新条件を有効なリクエストと照合できます。変更記録とその後の WAF の一致結果で、調整が今回の問題を解決したか確認できます。"},{"label":"監査が終わるまでサイト全体の web ACL を無効にする。","verdict":"avoid","outcome":"この対応は無関係なリクエスト保護まで取り除きます。","explain":"証拠は1つの条件に絞られ、他のリクエストは成功しています。web ACL 全体を無効にすると影響範囲が広がり、問題と関係のないコントロールも失われます。"}]}}}
```

:::warning よくある落とし穴
- **HTTP ではないトラフィックに WAF を使うこと。** Web ACL は Web リクエストを検査します。VPC のトラフィックの検査には Network Firewall を使ってください。
- **新しい WAF ルールをカウントモードのまま放置すること。** カウントモードはテストです。テストの後に、ブロックするかどうかを判断してください。
- **DNS Firewall が内容を検査すると想定すること。** DNS Firewall は、ドメイン名で DNS クエリをフィルタリングします。
- **ルールグループを作成し、VPC への関連付けを忘れること。** ルールグループは、VPC に関連付けられるまで効果がありません。
- **保護対象のリソースの一覧を確認せずに Shield Advanced の保護を主張すること。** 意図ではなく、一覧を監査してください。
- **ルートを計画せずに Network Firewall をデプロイすること。** ルートテーブルがファイアウォールのエンドポイントを誤った場所に向けていると、トラフィックが止まることがあります。
:::

:::predict WAF では終端ブロックルールによるリクエストが記録され、Network Firewall のフローレコードでは接続が検査サブネットに到達したと示されています。管理者はまずどのサービスを確認しますか？
WAF ルールの一致内容と、その URI に関する最近の変更を確認します。記録はアプリケーション層での判断を示しています。この証拠からネットワークルートの変更は導けません。
:::

:::exam-lens 試験のポイント
- 各サービスを層に対応付ける。Web リクエストには WAF、VPC のトラフィック検査には Network Firewall、DNS クエリには DNS Firewall、DDoS 保護には Shield を選ぶ。
- 在庫用のコマンドで 1 つのアカウントを監査し、各制御の証拠を保管する。
- WAF ルールでトラフィックをブロックする前に、カウントモードでテストする。
- DNS Firewall のルールグループは、クエリをフィルタリングするために VPC に関連付けられている必要があることを知っておく。
- 記載されたリスクをカバーする最小の制御を選び、検査対象のトラフィックのコストを考慮する。
:::

## まとめ

- AWS WAF は、Web ACL のルールで Web リクエストを保護します。WAF のログには、一致したルールが示されます。
- AWS Shield Advanced は、保護リストにあるリソースに DDoS 保護を追加します。
- AWS Network Firewall は、VPC 向けのステートフルなマネージドファイアウォールであり、侵入検知と侵入防止を備えています。
- Resolver DNS Firewall は、VPC に関連付けられたルールグループによって、DNS クエリをドメイン名でフィルタリングします。
- 監査では、各制御、その層、その証拠、そして不備を一覧にし、不備を解消する最小の変更を提案します。
