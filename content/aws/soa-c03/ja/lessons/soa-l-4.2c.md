---
id: soa-l-4.2c
exam: soa-c03
exam_version: exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)
objective_ids:
- soa-4.2
lang: ja
title: Security Hub、GuardDuty、Inspector、Config の検出結果の設定と修復
summary: AWS Security Hub CSPM を使って検出サービスの結果を集め、監査の証跡を失わずに、各検出結果をトリアージ、修復、検証します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html
  title: Introduction to AWS Security Hub CSPM
  checked: 2026-12-08
  expect:
  - Security Hub CSPM
  - security standards
- url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
  title: What is Amazon GuardDuty?
  checked: 2026-12-08
  expect:
  - GuardDuty
  - threat detection service
- url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
  title: What is Amazon Inspector?
  checked: 2026-12-08
  expect:
  - Inspector
  - vulnerability management service
- url: https://docs.aws.amazon.com/config/latest/developerguide/conformance-packs.html
  title: Conformance packs for AWS Config
  checked: 2026-12-08
  expect:
  - conformance pack
  - remediation
review:
  expert:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
月曜日の朝、セキュリティ運用のチャンネルに 40 件の新しい検出結果が表示されています。そのうち 3 件は重大です。1 件は、不明なアドレスからの異常な API 呼び出しに関する GuardDuty の検出結果です。もう 1 件は、既知の脆弱性を含むコンテナイメージに関する Inspector の検出結果です。最後の 1 件は、S3 バケットが公開読み取りを許可しているという AWS Config の検出結果です。Security Hub の概要では、同じリソースが複数の標準にまたがって表示されています。あなたの役割は、今日対応が必要な検出結果を判断し、修正し、修正が定着したことを示すことです。変更作業は火曜日の夜で、本番チームは各検出結果、その担当者、ステータスの一覧を求めています。

このレッスンは、ドメイン 4.2 に情報を提供する検出サービスとレポートのサービスを扱います。各サービスは、異なる種類の問題を検出します。Security Hub は結果を 1 つのビューにまとめ、アカウントを標準に照らして評価します。あなたの作業は、トリアージ、修復、検証です。試験では、どのサービスがどの種類の問題を報告するか、そして次に取るべきステップが何かが問われます。
:::

## 押さえておくべきこと

### 各サービスが検出するもの

Amazon GuardDuty は脅威検出サービスです。CloudTrail の管理イベント、Amazon EC2 インスタンスの VPC フローログ、DNS ログなど、AWS のデータソースとログを監視し、そこからセキュリティの検出結果を作成します。GuardDuty の検出結果は、異常な API 呼び出しや、予期しない場所から使われた認証情報など、疑わしい動作を示します。設定ミスの一覧ではありません。

Amazon Inspector は脆弱性管理サービスです。Amazon EC2 インスタンス、Amazon ECR のコンテナイメージ、Lambda 関数をスキャンし、ソフトウェアの脆弱性と意図しないネットワーク上の公開を検出します。Inspector の検出結果には、脆弱なパッケージや公開されたポートが示され、対象のリソースを指します。

AWS Config はリソースの設定を記録し、ルールに照らして評価します。Config の検出結果は、公開読み取りを許可しているバケットなど、設定がルールに違反していることを示します。適合パックは、Config ルールと修復アクションをまとめます。Config は違反しているリソースの一部を修復できますが、自動修復を本番環境で安全に使えるタイミングは、ご自身で判断します。

AWS Security Hub CSPM は、これらのサービスやほかのサービスから検出結果を集めて 1 つのビューにまとめます。セキュリティコントロールに対するチェックを実行し、AWS Foundational Security Best Practices を含むセキュリティ標準をサポートします。Security Hub は、リソースが各標準にどのように適合しているかを示すコントロールの検出結果を生成します。また、組織全体で設定すると、複数のアカウントとリージョンの検出結果を集約します。

### トリアージ: どの検出結果を先に扱うか

検出結果には、重大度とリソースがあります。トリアージでは、これらに露出の度合いを組み合わせて判断します。インターネットからアクセスでき、制限付きのデータを保持しているリソースで発生した重大な検出結果が最優先です。テスト用のリソースの低い重大度の検出結果は後回しにできます。ワークフローのステータスを使って判断を記録し、チームが同じ作業を繰り返さないようにします。リスクとして受け入れた検出結果には、理由と担当者を付けてください。

アクティビティが停止したからといって、GuardDuty の検出結果を閉じないでください。停止したアクティビティでも、ポリシーを変更したり新しいアクセスキーを作成したりしている可能性があるため、プリンシパルについて CloudTrail を確認してください。

### 修復と検証

修復ではリソースを変更します。検証では、変更が機能したことと、検出結果が解決済みに移ったことを確認します。Config の検出結果では、変更後にルールがリソースを再評価します。Inspector の検出結果では、パッチやイメージの更新の後に新しいスキャンを行う必要があります。GuardDuty の検出結果では、アクションの CloudTrail の記録が証拠になります。修正には、認証情報のローテーションやロールセッションの削除が含まれることが多くあります。

Security Hub は、アカウントをまたいだ状態を示します。未解決の重大な検出結果の数が減ったことを監査人に示すために使い、各検出結果の担当者とステータスの一覧を保管してください。

### 比較

| サービス | 検出するもの | 典型的な検出結果 | 最初の対応 |
|---|---|---|---|
| GuardDuty | ログとイベントの中の疑わしい動作 | 不明なアドレスからの異常な API 呼び出し | プリンシパルを CloudTrail で確認し、その後封じ込める |
| Inspector | ソフトウェアの脆弱性とネットワーク上の公開 | EC2 インスタンスまたは ECR イメージ上の脆弱なパッケージ | パッチを適用するかイメージを再構築し、その後再スキャンする |
| AWS Config | ルールに違反する設定 | バケットが公開読み取りを許可している | 設定を修正するか、修復アクションを実行する |
| Security Hub CSPM | 標準に照らして集めた結果 | 標準でコントロールが失敗している | 元のサービスで根本の検出結果をトリアージする |

## 実際の仕組み

まず、サービスが有効になっていること、そして Security Hub がそれらのサービスから検出結果を受け取っていることを確認します。以下のコマンドは、現在のリージョンの検出器と Security Hub の状態を表示します。

```bash
aws guardduty list-detectors
aws securityhub describe-hub
aws inspector2 list-coverage --max-results 20
```

Security Hub が有効な場合、`describe-hub` コマンドはハブの ARN を返します。エラーが返された場合は、そのリージョンでハブが有効になっておらず、ほかのリージョンの検出結果は概要に表示されません。

次に、トリアージの一覧に使うため、Security Hub から重大な検出結果を取得します。以下のフィルターは、重大度ラベルが `CRITICAL` で、アクティブな検出結果を選択します。

```bash
aws securityhub get-findings \
  --filters '{"SeverityLabel":[{"Value":"CRITICAL","Comparison":"EQUALS"}],"RecordState":[{"Value":"ACTIVE","Comparison":"EQUALS"}]}' \
  --max-items 50 \
  --query 'Findings[].{Title:Title,Resource:Resources[0].Id,Status:Workflow.Status}'
```

S3 バケットの検出結果については、その検出結果を生成した Config ルールを確認します。次に、バケットのパブリックアクセスをブロックし、変更の参照番号を付けて検出結果のワークフローステータスを更新します。

```bash
aws s3api put-public-access-block \
  --bucket finance-exports-prod \
  --public-access-block-configuration \
  BlockPublicAcls=true,IgnorePublicAcls=true,BlockPublicPolicy=true,RestrictPublicBuckets=true

aws securityhub batch-update-findings \
  --finding-identifiers Id=finding-id-from-triage,ProductArn=arn:aws:securityhub:us-east-1::product/aws/config \
  --workflow '{"Status":"RESOLVED"}' \
  --note '{"Text":"Public access blocked, change CHG-1042","UpdatedBy":"cloudops"}'
```

バケットと検出結果の識別子は例です。ご自身のアカウントの値を使い、チケットの変更 ID を記録してください。次回の評価で Config ルールが準拠を示した後にだけ、検出結果を解決済みにしてください。

GuardDuty の検出結果については、検出結果のリソースの詳細に記載された封じ込めの手順に従い、その後、検出結果の期間内のプリンシパルについて CloudTrail を照会します。各アクションをチケットに記録してください。Inspector の検出結果については、パッチを適用したパッケージでイメージを再構築し、項目を閉じる前に再スキャンします。

最後に、担当者、ステータス、変更の参照番号を付けた検出結果の一覧を、監査人向けにエクスポートします。エクスポートにアクセスキーやアカウントのシークレットを含めないでください。

:::warning よくある落とし穴
- **GuardDuty を設定のスキャナーとみなすこと。** GuardDuty は疑わしい動作を報告します。設定のチェックには Config と Security Hub を使ってください。
- **検証なしで検出結果を閉じること。** 検出結果は、チケットが完了と記されたときではなく、リソースを確認した後に解決済みへ移すべきです。
- **1 つのリージョンで Security Hub を有効にし、すべてのリージョンが表示されると期待すること。** 集約を設定しない限り、検出結果はリージョンごとに表示されます。
- **すべてを自動修復すること。** 自動修正は本番環境を壊すことがあります。修正が安全かどうかは、ルールごとに判断してください。
- **GuardDuty の検出結果のプリンシパルを無視すること。** 停止したアクティビティでも、アクセスを作成している可能性があります。閉じる前に CloudTrail を確認してください。
- **シークレットを含むエクスポートを共有すること。** エクスポートには、タイトル、リソース、ステータスを含めてください。認証情報は含めないでください。
:::

:::exam-lens 試験のポイント
- 各サービスを検出の種類に対応付けます。疑わしい動作には GuardDuty、脆弱性には Inspector、失敗した設定には Config、標準に照らして集めた結果には Security Hub を選びます。
- 重大度と露出の度合いでトリアージし、リスクとして受け入れたものは理由を付けて記録します。
- 修復は元のサービスで検証してから、ワークフローのステータスを更新します。
- 集約を設定しない限り、Security Hub の検出結果はリージョンごとに表示されることを知っておく。
- GuardDuty の検出結果に対する封じ込めのステップを選び、閉じる前に CloudTrail を確認する。
:::

:::predict Security Hub に重大度が重大のパブリックバケット統制違反が表示され、Inspector はデプロイされていないイメージ内の脆弱なパッケージを検出しました。それぞれの修復判断では、どの証拠を基準にすべきでしょうか。
バケットについては、Config または Security Hub の統制証拠を調べ、承認済みのブロックを適用する前に実際のバケットアクセス設定を確認します。その後、再評価を確認します。イメージについては、Inspector のパッケージとイメージの詳細を確認し、ワークロード所有者にデプロイ状況を確かめます。重大度は重要ですが、露出状況とリソースの文脈によって、直ちに封じ込めるか、計画的に再構築するかを判断します。
:::

## まとめ

- GuardDuty は、CloudTrail の管理イベントや VPC フローログを含む、ログとイベントからの疑わしい動作を報告します。
- Inspector は、EC2 インスタンス、ECR のコンテナイメージ、Lambda 関数をスキャンし、脆弱性とネットワーク上の公開を検出します。
- AWS Config は、リソースの設定をルールに照らして評価します。適合パックは、ルールと修復アクションをまとめます。
- AWS Security Hub CSPM は、検出結果を 1 つのビューにまとめ、セキュリティ標準に照らして評価し、アカウントやリージョンをまたいで集約できます。
- 重大度と露出の度合いでトリアージし、修復し、元のサービスで検証してから、ステータスと変更を記録します。
