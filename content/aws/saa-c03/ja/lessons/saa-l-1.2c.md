---
id: saa-l-1.2c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.2]
lang: ja
title: "脅威検出とガバナンス: GuardDuty、Macie、Inspector、Security Hub CSPM、Config、CloudTrail"
summary: "各 AWS セキュリティサービスを生成する証跡と対応付け、トレーニング用の検出結果で検出からレビューまでのワークフローを検証します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
    title: "What is Amazon GuardDuty?"
    checked: 2026-12-23
    expect: ["foundational data sources", "findings"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_guardduty_code_examples.html
    title: "GuardDuty examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-findings", "detector-id"]
  - url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
    title: "What is Amazon Inspector?"
    checked: 2026-12-23
    expect: ["amazon ec2", "amazon ecr", "lambda"]
  - url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
    title: "What is Amazon Macie?"
    checked: 2026-12-23
    expect: ["sensitive data", "amazon s3"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html
    title: "Introduction to AWS Security Hub CSPM"
    checked: 2026-12-23
    expect: ["security hub cspm", "aggregation"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html
    title: "What is AWS Config?"
    checked: 2026-12-23
    expect: ["configuration", "compliance"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
    title: "What is AWS CloudTrail?"
    checked: 2026-12-23
    expect: ["cloudtrail", "events"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief セキュリティキューに同じアカウントの検出結果が複数届いている
ある小売企業に、脅威検出の検出結果、イメージ脆弱性の検出結果、および S3 バケットに機密データが含まれるというレポートが届いています。監査チームはさらに、誰が security group を変更したか尋ねています。対応チケットでは、各シグナルをどのサービスが生成したか、対象リソースの所有者は誰か、そして問題解決をどう検証するかを特定する必要があります。
:::

## 質問から証跡ソースを選ぶ

| 質問 | サービス | 証跡 |
|---|---|---|
| 脅威調査が必要なアクティビティがあるか | Amazon GuardDuty | サービス、リソース、イベントのコンテキストを含む脅威検出結果 |
| 対応ワークロードにソフトウェア脆弱性や意図しない露出があるか | Amazon Inspector | 対応する EC2 インスタンス、ECR イメージ、Lambda 関数の検出結果 |
| S3 内のどこに機密データが含まれる可能性があるか | Amazon Macie | 検出結果（discovery results）または機密データの検出結果 |
| 現在のリソース設定は承認済みルールを満たしているか | AWS Config | 対応記録リソースの構成履歴とコンプライアンス履歴 |
| 記録された API またはアカウントリクエストを実行したのは誰か | AWS CloudTrail | アイデンティティ、時刻、記録済み API 詳細を含むイベント |
| 設定済みの検出結果とセキュリティコントロールを一か所で確認するには | AWS Security Hub CSPM | 設定済みアカウントとリージョンの中央検出結果およびコントロール結果 |

GuardDuty は CloudTrail 管理イベント、EC2 に関連付けられた VPC フローログ、DNS ログなどの基盤データソースを使用します。保護プランで他の関連ソースのカバー範囲を追加できます。チームが担当するアカウントとリージョンの有効化状況と適用範囲を確認してください。検出結果は防御担当者がレビューするためのコンテキスト付きシグナルであり、それ単体でビジネス影響や正しい修復方法を証明するものではありません。対応を決める前に、検出結果のタイムスタンプと承認済み変更、対象アカウント、関連ロールセッションを比較します。

Inspector は対応ワークロードをスキャンし、対象範囲のソフトウェア問題や露出を報告します。脆弱なイメージへの対応では、実際にどの digest がデプロイされているか確認し、適切な更新済みベースから再ビルドして、新しいデプロイ済み digest と再スキャン状態を確認します。レジストリのイメージタグを修正しても、古いレイヤーを実行中のタスクは置き換わりません。文書化された問題に実用的な修正がない場合は、組織のレビュープロセスに回し、報告サービスとは別に対象ワークロードを記録してください。

Macie は自動検出または設定済み検出ジョブを使って S3 内の機密データを発見できます。検索範囲とサンプリング適用の有無を確認してください。トレーニングには合成データを使い、アクセス制御されたレビューキューに検出結果が届くことを確認します。調査メモに実在の個人データを含めないでください。検出結果はどのプリンシパルがアクセスできるか、バケット・分類・保持の各所有者が対象オブジェクトを安全に特定できるかを確認する起点になりますが、関係する各データセットをどの業務グループが閲覧すべきかまでは自動判定しません。

## 元のアカウントとリージョンからトレーニング検出結果を取得する

[AWS CLI の GuardDuty 例](https://docs.aws.amazon.com/cli/latest/userguide/cli_guardduty_code_examples.html)は既存の検出結果の詳細を取得します。この適応版では ID、カテゴリ、重大度、最終更新日時のみを表示します。サンドボックス内に既存のディテクターと承認済みトレーニング検出結果があることを前提とします。正しいリージョンでそのサンドボックスのディテクター ID と検出結果 ID を置き換えてください。このコマンドは検出結果を読むだけで状態は変更しません。

```bash
detector_id='11111111111111111111111111111111'
finding_id='22222222222222222222222222222222'
aws guardduty get-findings --region eu-west-1 \
  --detector-id "$detector_id" --finding-ids "$finding_id" \
  --query 'Findings[].{Id:Id,Type:Type,Severity:Severity,UpdatedAt:UpdatedAt}' \
  --output json
```

送信元サービス、検出結果 ID、所有アカウント、リージョン、タイムスタンプを記録します。統合が有効な場合は中央システム側のコピーと比較してください。レビューワークフローが期待される検出結果に対して 1 件のインシデントを作成し、再受信時に同じインシデントへ更新を記録することを確認します。繰り返しイベントは既存検出結果の後続状態である場合があります。送信元識別子で適切に重複排除しつつ、同じリソースに影響する別イベントを区別できる文脈を保持してください。

チケットに所有者が割り当てられる仕組みをテストします。たとえば ECR の検出結果はアプリのデプロイ所有者へ、データ分類の検出結果はデータ所有者とクラウドセキュリティチームへ流れます。共有された高重大度の検出結果は合意済みインシデントフローへ速やかに届く必要があります。解決時に所有者が記録すべき証跡、たとえば新しいデプロイ識別子と有効な再スキャン結果、または修正済みアクセスポリシーと意図したクライアントからの検証結果を書き留めておきます。チケット割り当てと復旧証明は別々のステップです。

## 変更、現在状態、ポリシー要件を比較する

security group を変更した記録済みアクティビティの特定とアイデンティティ・時刻の確認には CloudTrail を使用します。変更前後の対応リソース構成と期待ルールへの準拠確認には AWS Config を使用します。記録および配信設定を確認してください。一部オブジェクトレベルの操作にはデータイベント収集が必要なため、特定のデータアクセスが証跡に含まれると仮定する前にイベントカバレッジを確認します。イベントが存在しない場合は、記録設定と配信ステータスを使って利用可能な証跡を評価します。

Security Hub CSPM は設定済みセキュリティ標準を評価し、対応サービスおよび有効化されたアカウント・リージョンの検出結果を集約できます。中央レビューにより所有者割り当ては簡素化されますが、詳細確認では元の検出サービスが引き続き有用です。組織全体のカバレッジを報告する前に、メンバーアカウントとリージョンを想定インベントリと比較し、送信元サービスが無効または未設定のケースを確認します。各主要カバレッジセグメントで合成検出結果をサンプリングし、設定済み統合を通じた伝播を検証してください。通知やインシデントタイトルに機密個人データが含まれていないことも確認します。

:::exam-lens 必要な証跡でサービスを選ぶ
脅威検出には GuardDuty、対応ワークロードの検出結果には Inspector、S3 の機密データには Macie、記録済み構成には Config、記録済みアクティビティには CloudTrail を使用します。設定済みコントロールと集約検出結果のレビューには Security Hub CSPM を使用します。どのアカウント、リージョン、保護プランが証跡を生成したか確認してください。
:::

## 証跡と所有権を添えて検出結果を引き継ぐ

対応担当者は検出結果 ARN、ディテクターリージョン、ソースアカウント、タイプ、リソース、イベント期間を記録します。生のワークロード識別子は制限付きインシデント記録に保管してください。リハーサルには承認済みテスト検出結果を使用します。テレメトリ保全の担当者と、想定ワークロード動作を確認するアプリ所有者を割り当てます。両者で検出期間とデプロイ履歴を比較し、リソースアクティビティが想定内だったか判断できます。

同じ時間帯に隣接ワークロードで予定済みの security group 変更があったとします。CloudTrail から関連 API イベントを取得し、そのリソース ID とタイムスタンプを GuardDuty のリソースと比較します。次に AWS Config 履歴で当時の security group の状態を参照します。これにより同じワークロードへの変更だったか判別できます。関連付けできない場合は低信頼の観察事項としてタイムラインに残し、その証跡だけでケースを閉じないでください。

クローズ確認はセキュリティチームのキューと対象アカウントの両方で行います。完了チケットには修復ステータス、フォローアップ確認の証跡、残存アラート調査の明示的担当者を含める必要があります。
