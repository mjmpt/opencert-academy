---
id: saa-l-1.2b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.2]
lang: ja
title: "エッジでのアプリケーション保護: AWS WAF、Shield、CloudFront、API 認可"
summary: "エッジ制御を選び、段階的な AWS WAF ロールアウトを検証し、アプリ認可を呼び出し元の権限に結び付けて維持します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/web-acl-testing.html
    title: "Testing and tuning AWS WAF protections"
    checked: 2026-12-23
    expect: ["count mode", "web acl"]
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-rule-statement-type-rate-based.html
    title: "Using rate-based rule statements in AWS WAF"
    checked: 2026-12-23
    expect: ["evaluation window", "aggregate"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wafv2/get-web-acl.html
    title: "AWS CLI reference: wafv2 get-web-acl"
    checked: 2026-12-23
    expect: ["cloudfront", "us-east-1", "webacl"]
  - url: https://aws.amazon.com/shield/faqs/
    title: "AWS Shield frequently asked questions"
    checked: 2026-12-23
    expect: ["shield standard", "shield advanced"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-jwt-authorizer.html
    title: "Control access to HTTP APIs with JWT authorizers"
    checked: 2026-12-23
    expect: ["issuer", "audience", "scope"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/restrict-access-to-load-balancer.html
    title: "Restrict access to an Application Load Balancer"
    checked: 2026-12-23
    expect: ["cloudfront", "origin"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief チェックアウト保護の変更が正当な顧客をブロックしている
あるチケット販売会社は、次のセール前に AWS WAF ルールグループを追加します。ステージングテストで正当なチェックアウトリクエストが検出されました。公開の CloudFront エントリーポイントは引き続き有効なリクエストをルーティングし、プライベートな注文詳細は正しいサインイン済み顧客だけがアクセスできる状態を保つ必要があります。変更チケットには、フィルター、オリジン経路、顧客認可それぞれの別個の証跡が求められます。
:::

## どの制御がどのリクエストを処理するか決める

| 要件 | サービスまたは制御 | 確認事項 |
|---|---|---|
| HTTP リクエストを検査してポリシーを適用する | AWS WAF 保護パック（web ACL とも呼ばれる） | 観察されたルール、スコープ、優先度、アクション、意図した関連リソース |
| 分散型サービス拒否（DDoS）イベントを緩和する | AWS Shield | 保護対象エンドポイントの適用範囲と選択された Advanced 保護スコープ |
| 再利用可能なコンテンツをキャッシュしてオリジンへルーティングする | CloudFront | ビヘイビアー、オリジンアクセス制限、クライアント応答 |
| ユーザーを認証しアプリケーショントークンを発行する | Amazon Cognito user pool または互換アイデンティティプロバイダー | サインイン、発行者、オーディエンス、意図したトークンスコープ |
| 特定注文に対する呼び出し元権限を強制する | API Gateway オーソライザーとアプリ認可 | 保護対象操作のポジティブおよびネガティブテスト |

AWS WAF は関連付けられた対応リソースへ送信される Web リクエストを評価します。保護パックには AWS Managed Rules、カスタムルール、レートベースルールを含められます。ルールの優先度とアクションが結果に影響します。チームが CloudFront ディストリビューションと別個のリージョンエンドポイントの両方を持つ場合、どのリソースが意図した保護パックへ関連付けられているか確認してください。実際のリクエスト経路をテストします。CloudFront のオリジンアクセス制限とエッジの WAF ルールは異なる制御です。想定した接続経路を受け入れるようオリジンを設定し、ロールアウトの一環で検証してください。ALB オリジンの場合は、クライアントが常に CloudFront アドレスを使うと仮定するのではなく、アーキテクチャに適した AWS ドキュメント記載のオリジン制限を使用します。

AWS Shield Standard は対応 AWS サービスに対する自動的なベースライン保護を提供します。AWS Shield Advanced は適切に設定された対象リソースに対する追加の DDoS 保護要件に対応します。特定の保護や対応能力に依存する前に、サービス条件と実際の保護対象資産を確認してください。分散型のボリューム攻撃と誤設定された API 認可ルールでは、必要な証跡も担当者も異なります。

## 段階的にフィルタリングを導入する

チェックアウト、サインイン、カタログ検索、想定されるパートナーリクエストなど、通常の有効なステージングトラフィックから始めます。[AWS WAF テストガイド](https://docs.aws.amazon.com/waf/latest/developerguide/web-acl-testing.html)を確認し、適用前に新しいルールをカウント（count）モードで検査してください。ステージング動作を理解したら、AWS が推奨する本番ロールアウトレビューも含めます。count モードはそのルールのブロックアクションを実行せずに一致を示します。別の終了ルールが引き続きリクエストを決定する場合があります。ブロックアクションを有効化する前に、一致数、ステータスコード、レイテンシ、変更の正確な影響を確認してください。

レートベースルールは、設定された基準、評価ウィンドウ、リクエスト上限、アクションを使ってリクエストを集計します。その集計がサイトにとって何を意味するか決めてください。たとえば多くの実顧客が企業のインターネットアドレスを共有し得るため、個別ブラウザテストで問題なさそうなアドレス単位のしきい値でも企業顧客に影響することがあります。承認済みサンプルから典型的な購入ウィンドウのリクエスト数を集計し、提案しきい値を超えないか確認します。デプロイ要件を満たす保護の組み合わせを選び、理由を記録してください。

直前の承認済みルールセットへ制御付きでロールバックできるようにし、ロールバック後に維持すべき既存ルールを確認します。想定ステータスコードだけを見るテストでは、オリジンが返すリダイレクトや失敗を見逃すことがあります。応答がエッジ制御、API オーソライザー、ビジネスサービスのどれから返されたか記録してください。顧客に見える結果と対応する可観測性シグナルを比較します。

## ドキュメント化された AWS CLI で段階的設定を調べる

[AWS CLI の get-web-acl リファレンス](https://docs.aws.amazon.com/cli/latest/reference/wafv2/get-web-acl.html)では、名前、ID、スコープ、リージョンを使って WAF 保護パックを特定します。CloudFront スコープのパックでは CLI 呼び出しに `CLOUDFRONT` と `us-east-1` を使用します。リージョナルアタッチメントでは対象リージョンと `REGIONAL` を使用します。この読み取り専用版は既存のトレーニング用パックを前提とします。サンプル名と ID を置き換えてください。

```bash
aws wafv2 get-web-acl --scope CLOUDFRONT --region us-east-1 \
  --name checkout-training --id 11111111-2222-4333-8444-555555555555 \
  --query 'WebACL.{Name:Name,DefaultAction:DefaultAction,Rules:Rules[].{Name:Name,Priority:Priority,Action:Action,Override:OverrideAction}}' \
  --output json
```

対象ルールが count アクションか適用アクションかを記録します。マネージドルールグループを調べる際は、完全な設定内でグループオーバーライドと個別ルールアクションオーバーライドの両方を確認してください。上の射影はグループレベルの設定を表示します。どのディストリビューションまたはリージョナルリソースが調査対象パックを使用しているか確認します。パックが正しくても対象関連付けが別パックを指している場合、テスト経路で意図したロールアウト段階は有効になっていません。変更比較には WAF メトリクスと保護対象サービスの一致するタイムスタンプを使ってください。

## リクエストフィルタリングとは別に顧客を認可する

API Gateway HTTP API では、JWT オーソライザーでアイデンティティプロバイダーの発行者、オーディエンス、関連トークンクレームを検証できます。該当する場合は保護対象ルートに必要な認可スコープを設定します。注文詳細 API では、正しく認証された顧客であっても自分の注文しか取得できません。アプリケーション側でそのリソース固有の所有権判定を強制する必要があります。有効な顧客が自分の合成注文を取得するケース、サインイン済みテスト顧客が他人の注文を要求するケース、必須認証なしのリクエストをテストしてください。トークンや機密注文データを記録せずにテスト結果を保存します。

チェックアウト、カタログ、保護対象アカウントの動作を明示的に保ちます。適切な箇所ではバージョン付き公開アセットをキャッシュし、顧客固有データを共有しないようプライベート応答を設定します。キャッシュ動作やオリジンリクエストオプションが関わる場合でも、想定認可状態がアプリへ届くことをテストしてください。ポジティブテストは更新後の制御下での実際の合成購入とアカウント表示です。ネガティブテストは範囲外のテスト ID がデータを見られないことの確認です。ブロックルール有効化前と次の設定調整後の両方で、制御されたリリース演習として実行します。

:::exam-lens 求められた判断を行う制御を選ぶ
WAF は Web リクエストをフィルタリングし、Shield は DDoS 保護を担い、CloudFront はエッジとオリジン経路を提供します。トークンオーソライザーは API ルートへのアクセスを検査しますが、認証済み顧客がどのレコードへアクセスできるかは引き続きアプリケーションが判断します。
:::

## 昇格しきい値とロールバックトリガーを決める

新しい WAF ルールを導入する前に、ルートごとの許可リクエスト数、応答ステータス、WAF 一致数を記録します。観察と適用で同じ Regional または CloudFront スコープを維持してください。繁忙時間帯と閑散時間帯のそれぞれで確認します。ブラウザからのチェックアウトリクエストと承認済みクライアントによるサービス間リクエストを含めます。全体のエラー率が横ばいでも、注文確定経路での誤検知は重大なビジネスインシデントになり得ます。

変更所有者に短いチェックリストを渡します。ルール名と優先度を確認し、機密データ取扱いに配慮しつつサンプリングリクエストをレビューし、リリース時刻を記録し、レビュー済み count 動作へ戻せる担当者を特定します。昇格後は WAF カウントをエッジ応答とアプリログと比較してください。有効なリクエストが失敗し始めたら、まずどの層が拒否したか特定します。トレーニング環境で再現した後に狭いルールスコープを調整し、許可リクエストテストを繰り返してから再昇格してください。
