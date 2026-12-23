---
id: saa-l-2.2d
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: ja
title: "信頼性のためのイミュータブルインフラ、自動化、クォータ、監視"
summary: "再現可能なフリートをリリースし、置換、スタンバイリージョンのキャパシティ、アプリの健全性を検証します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-changesets.html
    title: "Update CloudFormation stacks using change sets"
    checked: 2026-12-23
    expect: ["change set", "update"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-stack-drift.html
    title: "Detect unmanaged configuration changes with drift detection"
    checked: 2026-12-23
    expect: ["not_checked", "drift detection"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/start-instance-refresh.html
    title: "Start an instance refresh"
    checked: 2026-12-23
    expect: ["instance warmup", "cloudwatch alarms"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_service-quotas_code_examples.html
    title: "Service Quotas examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-service-quota", "l-1216c47a"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html
    title: "What is Amazon CloudWatch?"
    checked: 2026-12-23
    expect: ["alarm", "metrics"]
  - url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-daemon-timeline.html
    title: "X-Ray SDK and Daemon Support timeline"
    checked: 2026-12-23
    expect: ["maintenance mode", "opentelemetry"]
  - url: https://docs.aws.amazon.com/health/latest/ug/what-is-aws-health.html
    title: "What is AWS Health?"
    checked: 2026-12-23
    expect: ["health dashboard", "events"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-instance-recover.html
    title: "Automatic instance recovery"
    checked: 2026-12-23
    expect: ["simplified automatic recovery", "cloudwatch"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 本番チェックアウトフリートを誰も再現できない
エンジニアが 3 台のチェックアウトサーバーを個別にパッチ適用し、ライブラリバージョンがバラバラになりました。旧パッケージの再構築が必要なためロールバックに 2 時間かかっています。別演習ではスタンバイリージョンで予定した置換フリートを起動できませんでした。次の変更では再現可能なデプロイ、実現可能なスタンバイ容量、顧客影響を検知するチェックアウトアラームを証明する必要があります。
:::

## インスタンスを置換可能にして変更を記録する

バージョン管理されたレシピから Amazon Machine Image（AMI）をビルド・テストし、イメージ ID とビルドマニフェストを記録します。EC2 Image Builder でイメージ構築を管理できます。Auto Scaling グループでは番号付き起動テンプレートバージョンをその AMI に向けます。アプリ設定と永続データはインスタンスイメージから分離してください。置換時に忘れたローカル編集を引き継がず正しい環境設定を取得すべきです。以前の健全な起動テンプレートと AMI があればそのリリースを再構築できます。DB スキーマ変更はアプリ置換では戻らないため別のロールバック計画が必要です。

ネットワーク、ロードバランサー、グループ、アラームを CloudFormation に記述し、宣言スタックと変更要求を比較できるようにします。更新実行前に change set でリソースの追加・変更・削除・置換を確認してください。DB やネットワークの置換にはダウンタイムとデータ取扱いの別確認が必要です。change set は変更予定のプレビューであり、リソース作成失敗やサービス拒否の可能性は残るため実行中はスタックイベントとアプリ健全性を確認します。

ドリフト検出（drift detection）で期待値と異なる対応リソースプロパティを特定します。重要プロパティは明示的に設定し、対象リソースのカバレッジを確認してください。`NOT_CHECKED` はそのリソースの現在設定を確立できなかった意味です。OS パッケージは別層であり、実際のバージョンやマニフェストを承認済みイメージと比較します。緊急手動修正後はソース定義を更新して再ビルドし、次リリースへ正規に取り込みます。

## 置換の停止条件を設定する

EC2 Auto Scaling の instance refresh はインスタンスを順次置換します。望ましい構成で新しい起動テンプレートバージョンを指定でき、最小・最大正常率で維持・追加する容量を制御します。インスタンスウォームアップは次へ進む前に新ターゲットを安定させる時間を与えます。登録、起動、キャッシュロード時間の実測から決めてください。意味のある CloudWatch アラームを関連付け、最新データが入っているか確認します。自動ロールバックには互換性のある望ましい構成と対応起動テンプレートバージョンが必要です。[instance refresh 手順](https://docs.aws.amazon.com/autoscaling/ec2/userguide/start-instance-refresh.html) に設定と前提条件があります。

たとえば 10 台のうちウォームな 9 台でピークを賄えるなら、最小正常率 90% は 9 台を表します。その場合、変更中に別インスタンスが落ちるとピーク余力がなくなります。低リスク時間帯を選ぶか事前に余力を確保してください。最大正常率による追加起動数やサブネット空き IP も確認し、まず少数台で代表チェックアウトリクエストを比較してから進めます。

ALB ターゲットヘルスとビジネスアラームは分離します。ターゲットヘルスは新規リクエスト送付可否を判定し、チェックアウトカナリアは外部クライアントがサインイン・商品追加・注文記録できるか判定します。ヘルスパスが正常でもチェックアウトが失敗するならスモークチェック外の依存問題を示します。専用テスト ID とサンドボックスデータを使ってください。

## スタンバイリージョンの適用クォータを読む

[AWS CLI Service Quotas 例](https://docs.aws.amazon.com/cli/latest/userguide/cli_service-quotas_code_examples.html) は EC2 Standard On-Demand クォータコードに `get-service-quota` を使っています。この読み取り専用版は復旧アカウントと復旧リージョン（トレーニングはアイルランド）で実行します。別カテゴリや購入オプションなら事前に該当コードを探してください。

```bash
aws service-quotas get-service-quota --region eu-west-1 \
  --service-code ec2 --quota-code L-1216C47A \
  --query 'Quota.{Name:QuotaName,AppliedLimit:Value,UsageResource:UsageMetric.MetricDimensions.Resource,Adjustable:Adjustable}' \
  --output json
```

下はサンドボックスの射影出力例です。クォータは vCPU 単位で、`Value` が適用済みクォータ、現在使用量は別計測です。

```json
{
  "Name": "Running On-Demand Standard (A, C, D, H, I, M, R, T, Z) instances",
  "AppliedLimit": 64.0,
  "UsageResource": "vCPU",
  "Adjustable": true
}
```

既存インスタンスが 40 vCPU を使い、追加で 4 vCPU インスタンス 8 台（32 vCPU）が必要だとします。残クォータは 24 のため 8 vCPU 不足します。リフレッシュ時急増や別ワークロードの余力も含めて不足を記録してください。承認されたクォータ引き上げで許可量が増えます。特定 AZ の確実な EC2 容量が必要ならキャパシティ予約を評価し、サブネット空き IP、ロードバランサークォータ、依存先容量も確認します。

演習直前に同じアカウントとリージョンでクォータ確認を繰り返してください。プライマリ環境には新しい復旧環境にない過去の引き上げが蓄積している場合があります。旧新ターゲットが同時稼働するなら両方をピーク計算に含めます。計画変更のリクエスト ID は適用値確認までオープンにします。

## アラームから依存先へ掘り下げる

* Amazon CloudWatch のメトリクスとアラームでチェックアウトエラー増加、レイテンシ悪化、成功トランザクション欠落を検知します。本番サービスとリージョンを区別するディメンションを含めてください。
* CloudWatch Logs Insights と分散トレースで遅延要因の操作を特定します。新規計装は OpenTelemetry で AWS X-Ray へトレース送信できます。X-Ray SDK とデーモンは 2026 年 2 月にメンテナンスモードへ入ったため、新規計装は AWS の案内する移行パスを使用してください。
* AWS CloudTrail API アクティビティと CloudFormation スタックイベントでアラーム前後の変更を特定し、AWS Health イベントでサービスイベントや計画変更を確認します。
* 通常トラフィック時のクォータスロットリングにはジッター付きバックオフを使い、再試行時間を業務期限に制限します。非同期処理可能なワーカー要求はキュー経由で分散してください。

単一サーバーのみ許可するレガシーアプリでも、サイズ 1 の Auto Scaling グループで既知イメージから置換起動できます。対応 EC2 インスタンスでは基礎ハードウェア障害向けの自動復旧も使えます。AWS は簡素化された自動復旧と CloudWatch アクションとしての復旧を区別しています。いずれもインスタンスレベル障害向けであり、AZ 喪失時は別場所の容量とデータが必要です。訓練中はアラーム時刻、置換時間、初回成功チェックアウトを別々に測定します。

リリース記録にイメージ ID、起動テンプレートバージョン、タイムスタンプ、合成注文 ID を保存し、その記録をもとにロールバックをテストしてください。

:::exam-lens 各ツールを生成する証跡に結び付ける
計画中の CloudFormation 変更確認には change set、対応デプロイプロパティの比較には drift detection、アプリノード置換には再現可能イメージを使います。復旧演習前にターゲットリージョンの適用クォータと実使用量を確認し、復旧証明には顧客ワークフロー指標、タイミング説明にはトレースやイベント証跡を使用してください。
:::
