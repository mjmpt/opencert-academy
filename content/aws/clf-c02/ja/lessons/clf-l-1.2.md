---
id: clf-l-1.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.2]
lang: ja
title: "AWS における優れた設計: Well-Architected Framework の 6 つの柱"
summary: "運用上の優秀性、セキュリティ、信頼性、パフォーマンス効率、コスト最適化、持続可能性の 6 つの柱と設計原則、そして Well-Architected レビューで課題を改善につなげる流れを解説します。"
sources:
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
    title: "AWS Well-Architected Framework (AWS documentation)"
    checked: 2026-11-24
    expect: ["secure, reliable, efficient, cost-effective, and sustainable"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain1.html
    title: "CLF-C02 exam guide, Domain 1: Cloud Concepts"
    checked: 2026-11-24
    expect: ["Well-Architected"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wellarchitected/get-workload.html
    title: "get-workload (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Get an existing workload", "ReviewOwner"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/APIReference/API_ListAnswers.html
    title: "ListAnswers API and error responses (AWS documentation)"
    checked: 2026-12-24
    expect: ["ResourceNotFoundException", "The requested resource was not found"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wellarchitected/list-answers.html
    title: "list-answers (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["List of answers for a particular workload and lens", "PillarId"]
---

:::brief 歯科予約ワークロードの事後レビュー

あるソフトウェア企業は、歯科クリニック向けの予約アプリを提供しています。前四半期に 2 回の障害が発生しました。1 回目は、疲れていたエンジニアが午前 2 時にロードバランサーを手動で変更したことが原因でした。2 回目は、スタンバイを持たない単一のデータベースサーバーが故障し、バックアップからの復元に 5 時間かかったことが原因です。同じ四半期に、トラフィックは横ばいだったにもかかわらず月額の AWS 請求額が 40% 増加しました。CTO はチケットを起票し、「AWS Well-Architected Framework に照らして予約ワークロードをレビューし、柱ごとに課題を整理したうえで、最も効果の高い 3 つの改善策を提案してほしい」と依頼しました。

:::

## AWS Well-Architected Framework の 6 つの柱

### フレームワークとは

**AWS Well-Architected Framework** は、クラウド上でワークロードを構築・運用するための設計原則、質問集、ベストプラクティスの体系です。AWS はその目的を、安全で信頼性が高く、効率的でコスト効率に優れ、持続可能なシステムの構築を支援することとしています。フレームワークは **6 つの柱** で構成されます。レビューは合否を決める監査ではなく、柱同士のトレードオフを話し合う場です。たとえば、2 つ目のアベイラビリティーゾーンを追加すると信頼性は高まりますがコストも増えるため、そのトレードオフを受け入れるかどうかをチームで判断します。

### 6 つの柱

| 柱 | 焦点 | 代表的な実践例 |
|---|---|---|
| **運用上の優秀性** | システムの運用・監視とプロセスの継続的な改善 | 小さく頻繁で元に戻せる変更、デプロイの自動化、インシデント後の振り返り |
| **セキュリティ** | データ、システム、資産の保護 | 最小権限、ログによる追跡可能性、暗号化、すべてのレイヤーでのセキュリティ |
| **信頼性** | 障害からの回復と需要への対応 | 自動復旧、水平スケーリング、テスト済みのバックアップとフェイルオーバー |
| **パフォーマンス効率** | 需要変化に応じたリソースの効率的な活用 | 適切なリソースタイプの選択、マネージドおよびサーバーレスサービスの活用、新オプションの検証 |
| **コスト最適化** | 不要なコストの回避 | 使った分だけ支払う、支出の計測、ライトサイジング、遊休リソースの停止 |
| **持続可能性** | 環境負荷の低減 | 稼働率の向上、効率的なハードウェアとマネージドサービスの選択、必要なデータのみの保持 |

### 運用上の優秀性

この柱は、日々のワークロード運用を扱います。変更は手動クリックではなくコードとパイプラインを通じて行うべきです。各変更を小さく保つことでロールバックが容易になります。チームはランブックを整備し、メトリクスを監視し、インシデント後には個人を責めない振り返りを実施して再発を防ぎます。午前 2 時のロードバランサー変更は、典型的な運用上の優秀性に関する課題です。

### セキュリティ

セキュリティの柱では、ID、データ、インフラストラクチャをどう守るかを問います。重要な考え方は、最小権限に基づく強固な ID 基盤、ログによる追跡可能性、すべてのレイヤー（ネットワーク、インスタンス、アプリケーション、データ）へのセキュリティ適用、転送中および保存時の暗号化、セキュリティイベントへの備えです。また、セキュリティは責任共有モデルが設計と交わる領域でもあります。AWS がインフラストラクチャを保護し、顧客はその上に構築するものを保護します。

### 信頼性

信頼性とは、ワークロードが期待どおりに適切なタイミングで動作し、故障が起きても回復できることを意味します。複数のアベイラビリティーゾーンでの稼働、故障したコンポーネントの自動置換、1 台の大型サーバーではなく水平スケーリングの採用、必要になる前の復旧手順テストなどが実践例です。単一のデータベースサーバーは信頼性の課題にあたります。

### パフォーマンス効率

この柱では、目的に合った適切なリソースを使っているか、ニーズやサービスの変化に応じて見直し続けているかを問います。サーバーレスやマネージドサービスを利用すると、サーバーのチューニング自体が不要になることが多くあります。ユーザーに近いリージョンやエッジロケーションを使うことでレイテンシーも下げられます。クラウドでは新しいインスタンスタイプをテスト環境で低コストに試せるため、積極的な検証が推奨されます。

### コスト最適化

コスト最適化とは、価値を生むものだけに支払うことを意味します。ワークロード単位でのコスト計測、ライトサイジング、適切な料金モデルの選択、遊休リソースの停止、コストの責任者割り当てなどが実践例です。トラフィックが横ばいなのに請求額が 40% 増えた状況は、この柱に直結する課題です。

### 持続可能性

持続可能性は最も新しい柱です。ワークロードの環境負荷に着目し、稼働率を高めて少ないサーバーで同じ処理を行うこと、インフラストラクチャを共有するマネージドサービスを使うこと、効率的なハードウェアを選ぶこと、不要になったデータを削除することを重視します。持続可能性の実践の多くはコスト削減にもつながります。

## 柱をまたいで問われるクラウド設計原則

- **障害を前提とした設計（Design for failure）**: あらゆるコンポーネントが故障し得ると想定し、自動復旧を組み込みます。
- **コンポーネントの疎結合化（Decouple components）**: Web 層と注文処理層の間にキューを置けば、処理が遅くなってもサイト全体が停止しません。
- **弾力性の実装（Implement elasticity）**: ピークに合わせて固定サイズにするのではなく、需要に応じてスケールアウトおよびスケールインします。
- **並列思考（Think parallel）**: 1 台の大型インスタンスより、多数の小型インスタンスの方が有利な場合が多くあります。
- **自動化（Automate）**: Infrastructure as Code とパイプラインを使い、環境を再現可能にします。

## 無料の AWS Well-Architected Tool でレビューする

コンソールにある **AWS Well-Architected Tool** は無料で利用できます。ワークロードを定義し、各柱の質問に回答すると、高リスクおよび中リスクの課題が改善ガイダンスへのリンク付きで一覧表示されます。**レンズ（Lenses）** を使うと、サーバーレスや SaaS など特定のワークロード種別に合わせた質問を追加できます。

## 改善を優先する前にクリニックのレビューを確認する

Well-Architected Tool には名前付きワークロードのレビュー回答が保存されます。読み取り専用の確認で、対象ワークロードと所有者を特定してから Reliability 柱の回答サマリーを確認できます。以下は架空の ID とローカルのシミュレーション出力を使います。ワークロードの更新、回答の変更、マイルストーンの作成、AWS へのリクエストは行いません。実際のアカウントでは承認済みの読み取り専用 ID を使い、結果を根拠にする前にリージョンと所有者を確認してください。

```oca-lab
{
  "id": "clf-l-1-2-wellarchitected-terminal",
  "type": "terminal",
  "title": "クリニックの Well-Architected レビューを確認する",
  "prompt": "us-east-1 にある Dental Booking Platform ワークロードと所有者を確認します。次に Well-Architected レンズの Reliability 柱の回答だけを一覧表示してください。",
  "trademark": "Illustrative local AWS CLI fixture based on AWS CLI documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "promptText": "aws-cloudshell$",
  "hostTitle": "AWS CloudShell の読み取り専用レビュー",
  "envBadge": "ローカルのシミュレーション用フィクスチャ",
  "welcome": "クリニックレビューのスナップショットです。想定ワークロード: Dental Booking Platform、所有者: Clinic Cloud Team、リージョン: us-east-1。AWS へのリクエストは送信されません。",
  "helpText": "タスク 1 ではワークロード名、所有者、デプロイ先リージョンを確認します。タスク 2 では現在のレビューにある Reliability の回答を読み取ります。どちらのタスクも Well-Architected のマイルストーンを作成したり、AWS の変更を保存したりしません。",
  "commands": {
    "aws wellarchitected list-answers --region us-west-2 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json": "An error occurred (ResourceNotFoundException) when calling the ListAnswers operation: Workload not found in us-west-2.",
    "aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id security --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"LensAlias\": \"wellarchitected\",\n  \"AnswerSummaries\": [\n    {\n      \"PillarId\": \"security\",\n      \"QuestionId\": \"clinic-access-review-01\",\n      \"QuestionTitle\": \"Review workload access\",\n      \"IsApplicable\": true,\n      \"Risk\": \"MEDIUM\"\n    }\n  ]\n}"
  },
  "tasks": [
    {
      "id": "verify-clinic-workload",
      "prompt": "タスク 1: クリニックのワークロードを特定します。WorkloadId がフィクスチャ ID、WorkloadName が Dental Booking Platform、ReviewOwner が Clinic Cloud Team で、AwsRegions に us-east-1 が含まれることを確認します。",
      "hint": "aws wellarchitected get-workload --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --query 'Workload.{WorkloadId:WorkloadId,WorkloadName:WorkloadName,ReviewOwner:ReviewOwner,AwsRegions:AwsRegions,Environment:Environment}' --output json",
      "accept": [
        "^aws wellarchitected get-workload --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --query 'Workload\\.\\{WorkloadId:WorkloadId,WorkloadName:WorkloadName,ReviewOwner:ReviewOwner,AwsRegions:AwsRegions,Environment:Environment\\}' --output json$"
      ],
      "output": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"WorkloadName\": \"Dental Booking Platform\",\n  \"ReviewOwner\": \"Clinic Cloud Team\",\n  \"AwsRegions\": [\n    \"us-east-1\"\n  ],\n  \"Environment\": \"PRODUCTION\"\n}",
      "success": "ワークロード名、所有者、ID、リージョンがクリニックのチケットと一致します。これは照会したレビューを特定した結果であり、設計が柱の実践を満たす証明ではありません。",
      "diagnostics": [
        {
          "match": "^aws wellarchitected list-answers",
          "why": "先にワークロード名とレビュー所有者を確認します。その後、同じワークロード ID とリージョンを指定して柱の回答を調べます。"
        },
        {
          "match": "^aws wellarchitected get-workload",
          "why": "ワークロード ID、us-east-1 リージョン、照会フィールドを正確に保ち、名前、所有者、範囲を確認できるようにします。"
        }
      ]
    },
    {
      "id": "inspect-reliability-answers",
      "prompt": "タスク 2: ID を確認した後、このワークロードの Well-Architected レンズで Reliability 柱の回答を一覧表示し、返されたリスク値を確認します。",
      "hint": "aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json",
      "accept": [
        "^aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '\\{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries\\[\\]\\.\\{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk\\}\\}' --output json$"
      ],
      "output": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"LensAlias\": \"wellarchitected\",\n  \"AnswerSummaries\": [\n    {\n      \"PillarId\": \"reliability\",\n      \"QuestionId\": \"clinic-recovery-review-01\",\n      \"QuestionTitle\": \"Test recovery procedures\",\n      \"IsApplicable\": true,\n      \"Risk\": \"HIGH\"\n    },\n    {\n      \"PillarId\": \"reliability\",\n      \"QuestionId\": \"clinic-change-review-02\",\n      \"QuestionTitle\": \"Manage change automation\",\n      \"IsApplicable\": true,\n      \"Risk\": \"MEDIUM\"\n    }\n  ]\n}",
      "success": "照会範囲は Reliability に限定され、シミュレーションされた回答サマリーが 2 件返りました。HIGH と MEDIUM はレビュー上のリスク値であり、障害確率やテスト結果、コントロールが機能する証明ではありません。優先順位を決める前に回答本文と根拠を確認してください。",
      "diagnostics": [
        {
          "match": "^aws wellarchitected list-answers --region us-west-2",
          "why": "このワークロード ID は us-east-1 にあります。us-west-2 の ResourceNotFoundException は、正しいリージョンの Reliability 回答について何も示しません。"
        },
        {
          "match": "^aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id security",
          "why": "Security は別の柱です。このタスクでは Reliability の証拠を求めているため、--pillar-id reliability を使います。"
        },
        {
          "match": "^aws wellarchitected list-answers",
          "why": "ワークロード ID、リージョン、公式の wellarchitected レンズエイリアス、reliability 柱、指定された 5 つの回答サマリーフィールドをそのまま使います。"
        }
      ]
    }
  ]
}
```

2 つのコマンドは別の問いに答えます。`get-workload` は名前、レビュー所有者、関連付けられた AWS リージョンを含むワークロードレコードを確認します。`list-answers` は指定したレンズと柱のサマリーを返します。出力中の `QuestionId` は架空のクリニック用フィクスチャ ID であり、AWS のベストプラクティス ID ではありません。`HIGH` は調査が必要な所見であり、障害確率や復旧テストの結果ではありません。データベースの所見には、隔離された環境で復元を試し、所要時間とサンプル予約の検証結果を記録する作業が必要です。レビュー記録は作業の整理に役立ちますが、変更を自動でロールバックしません。

## 6 つの柱の課題を順序付けした変更計画にする

チームは Well-Architected Tool でレビューを実施し、結果を次のようにまとめました。

```text
ワークロード: booking-app（本番環境、eu-west-1）
レビュー実施日: 変更ウィンドウ 14

柱                 課題                                             リスク
運用上の優秀性     本番環境での手動コンソール変更                   高
信頼性             スタンバイなしの単一データベースインスタンス     高
信頼性             バックアップからの復元を一度もテストしていない   中
コスト最適化       開発・テスト用インスタンスが 24 時間 365 日稼働  高
コスト最適化       昨年のピークに合わせたインスタンスサイズ         中
セキュリティ       3 名のエンジニアが管理ユーザーを共有             高
持続可能性         古いログファイルをホットストレージに永久保存     中

優先度の高い 3 つの改善策
  1. データベース: Multi-AZ スタンバイを有効化              （信頼性）
  2. 変更管理: テンプレート経由のみでデプロイ               （運用上の優秀性）
  3. 開発・テスト環境の夜間自動停止をスケジュール設定       （コスト最適化）
```

### この 3 つを選んだ理由

CTO は効果の高さを求めました。Multi-AZ スタンバイは 5 時間停止の原因を取り除きます。テンプレートによる変更は午前 2 時の障害の原因をなくし、すべての変更をレビュー可能にします。営業時間外に開発・テスト環境を停止すれば、コスト増加の大部分を一度に抑えられます。共有管理ユーザーも高リスクであるため、セキュリティリーダーは次のスプリントで個別 ID と MFA を導入する計画を立てました。

### チームが記録したトレードオフ

スタンバイデータベースを追加するとデータベース費用は約 2 倍になり、コスト最適化とは逆方向に働きます。それでもチームは、ダウンタイムの方がクリニックにとって大きな損失になると判断して受け入れました。この判断をレビューに記録することで、トレードオフが意図的な意思決定として残ります。改善後は再度レビューを実行し、ツール上にマイルストーンとして保存して進捗を示します。

:::predict 確認する前に考えましょう。インスタンスまたはゾーン障害からの復旧性を高めるために Multi-AZ スタンバイデータベースを追加し、見積もりが 2 倍になることを受け入れます。どの 2 つの柱で意図的なトレードオフがあり、その判断とマイルストーンを記録する無料の AWS コンソールツールは何ですか。
得られるのは **Reliability**、受け入れるコストは **Cost Optimization** とのトレードオフです。判断とマイルストーンは無料の **AWS Well-Architected Tool** で記録します。
:::

:::warning Well-Architected の試験でよくある誤解

- **暗号化や最小権限を信頼性に分類してしまうこと。** これらはセキュリティの柱に属します。信頼性は障害からの回復と需要への対応を扱います。
- **持続可能性を忘れること。** 6 番目の柱であり、一覧から漏れやすい項目です。
- **レビューを監査として扱うこと。** 改善計画につなげるための構造化された対話であり、ツール自体は無料です。
- **パフォーマンス効率とコスト最適化を混同すること。** 速度のために適切なインスタンスタイプを選ぶのはパフォーマンス効率、同じ結果をより安く得るのがコスト最適化です。
- **すべてを一度に直そうとすること。** フレームワークは高リスクの課題に優先順位を付け、一部のトレードオフを受け入れることを前提としています。

:::

:::exam-lens CLF-C02 Domain 1 (clf-1.2) の確認点

- 6 つの柱の名前を挙げ、実践例や課題を正しい柱に結び付けられるようにする。
- 障害を前提とした設計、疎結合化、弾力性、並列思考といった設計原則を見分けられるようにする。
- AWS Well-Architected Tool がレビューを実行するための無料コンソールサービスであることを知っておく。
- 柱同士が相反する場合があり、レビューでトレードオフを記録することを理解する。
- 稼働率向上やマネージドサービスの利用など、持続可能性の実践例を識別できるようにする。


- AWS Well-Architected Framework は、運用上の優秀性、セキュリティ、信頼性、パフォーマンス効率、コスト最適化、持続可能性の 6 つの柱で構成されます。
- 各柱には設計原則と質問があり、レビューによって高リスクおよび中リスクの課題を洗い出します。
- 手動でリスクの高い変更は運用上の優秀性の課題、単一障害点は信頼性の課題です。
- 遊休リソースや過剰サイズのリソースはコスト最適化の課題であり、多くの場合、持続可能性の課題でもあります。
- 無料の AWS Well-Architected Tool を使うと、レビュー結果、リスク、改善計画、マイルストーンを記録できます。
:::
