---
id: pca-l-6.5
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-6.5]
lang: ja
title: "品質管理の手段を評価する"
summary: "Google Cloudでソリューションの品質を評価し、改善する方法です。パイプラインの品質ゲート、コードレビューとテストのカバレッジ、アーキテクチャとセキュリティのレビュー、構成とポリシーの検証、SLOに基づく品質、欠陥の測定を扱います。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/build/docs/overview
    title: "Cloud Build overview"
    checked: 2026-11-24
    expect: ["cloud build"]
  - url: https://cloud.google.com/binary-authorization/docs/overview
    title: "Binary Authorization overview"
    checked: 2026-11-24
    expect: ["binary authorization"]
  - url: https://cloud.google.com/architecture/framework/operational-excellence
    title: "Well-Architected Framework: operational excellence pillar"
    checked: 2026-11-24
    expect: ["operational excellence"]
  - url: https://docs.cloud.google.com/binary-authorization/docs/cloud-build
    title: "Create a Binary Authorization attestation in a Cloud Build pipeline"
    checked: 2026-12-23
    expect: ["builds and tests", "attestation", "attestor"]
  - url: https://docs.cloud.google.com/binary-authorization/docs/attestations
    title: "Attestations overview"
    checked: 2026-12-23
    expect: ["image digest", "attestor"]
  - url: https://docs.cloud.google.com/artifact-analysis/docs/ods-cloudbuild
    title: "Use On-Demand Scanning in your Cloud Build pipeline"
    checked: 2026-12-23
    expect: ["On-Demand Scanning", "list-vulnerabilities"]
  - url: https://docs.cloud.google.com/build/docs/configuring-builds/substitute-variable-values
    title: "Substituting variable values in Cloud Build"
    checked: 2026-12-23
    expect: ["user-defined substitutions", "environment variables"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 品質ゲートが未検証コンテナのステージング投入を阻止する
ある医療ソフトウェアの提供者の顧客は、リリースのたびに新しいバグが入ると苦情を言っています。同社にはテストがありますが、カバレッジにはばらつきがあり、コードレビューは素早い承認にすぎず、インフラストラクチャの変更はレビューを飛ばしています。本番に届く欠陥の数を、誰も測定していません。品質の責任者は、現在の品質管理を評価し、配信を大幅に遅らせることなく、問題をより早く捕まえる手段を提案するよう、アーキテクトに求めています。
:::

## 単体、結合、契約、セキュリティ、リリース各テストを評価する

### ライフサイクル全体にわたる品質

品質管理は、すべての段階に存在します。

| 段階 | 管理策 |
|---|---|
| 設計 | 要件とWell-Architected Frameworkに照らしたアーキテクチャのレビュー、脅威のモデリング |
| コード | チェックリストを使ったコードレビュー、静的解析、リンティング、セキュアコーディングの標準 |
| ビルド | カバレッジのしきい値を伴うユニットテスト、依存関係のスキャン、再現可能なビルド |
| テスト | 統合、コントラクト、エンドツーエンド、性能、アクセシビリティのテスト |
| インフラストラクチャ | Terraformの計画のレビュー、ポリシーの検証、ドリフトの検出 |
| リリース | SLOの検証を伴うカナリア、Binary Authorizationのアテステーション |
| 本番 | SLOの監視、エラーの追跡、利用者のフィードバック、ポストモーテム |

### 品質ゲート

**品質ゲート**は、変更が次に進む前に合格しなければならない自動化されたチェックです。テストが合格すること、カバレッジがしきい値を下回らないこと、重大度の高い脆弱性がないこと、ポリシーのチェックが通ること、必要なレビューアが承認したことです。Cloud Buildなどの CI ツールのゲートと、デプロイ時の**Binary Authorization**のポリシーが、これらを強制します。ゲートは速く、信頼できるものである必要があります。不安定なテストは信頼を損ない、回避されてしまいます。

### 品質の測定

役に立つ指標は次のとおりです。

- **流出した欠陥**: リリースごと、または月ごとに本番で見つかったバグです。
- **変更の失敗率**: インシデントやロールバックを引き起こしたデプロイの割合です。
- **検知と復旧までの平均時間**。
- 主要な利用者のフローに対する**SLOの達成度**。
- **テストの有効性**: 本番の前に捕まえられた欠陥の割合と、不安定なテストの割合です。
- **レビューの質**: 変更ごとのレビュー時間とコメント数です(形式的な承認を見つけるためです)。

### レビュー

- 重要な変更に対する**アーキテクチャのレビュー**。決定の記録を伴います。
- 機微なデータを扱う新機能に対する**セキュリティのレビュー**と脅威のモデル。
- 短いチェックリスト(正しさ、テスト、セキュリティ、可観測性、性能)を使った**コードレビュー**。
- 特に削除とIAMの変更に注目した、Terraformの計画の**インフラストラクチャのレビュー**。

### ポリシーと構成の検証

デプロイの前に、ルールに照らして構成を検証します。組織のポリシーの制約、パイプラインでのカスタムのTerraformのポリシーチェック、GKE Policy Controllerの制約(例えば特権コンテナの禁止、必須のラベル)です。これによって、テストでは捕まらない設定ミスを捕まえられます。

### 品質の継続的な改善

ポストモーテムと欠陥の分析を使って、欠陥がどこから来ているか(要件、設計、コード、構成)を見つけ、その段階の管理策を強化してください。テストで捕まえられたはずの欠陥は、新しいテストになります。

### 品質を要件に組み込む

多くの欠陥は、不明確な要件から始まります。各機能の受け入れ基準を、テスト可能な言葉で書いてください(入力、期待される結果、エラー時の動作、性能の限界)。開発の前に、プロダクトオーナーと合意します。そうすれば、自動化されたテストがそれを直接確認でき、レビューアは「完了」が何を意味するかを知っています。遅延やアクセシビリティのような非機能要件は、文書のメモとしてではなく、SLOとテストのスイートの一部として定義してください。

### データとモデルの品質

データとAIの機能では、品質はデータの品質とモデルの品質も意味します。パイプラインのスキーマチェックと鮮度チェック、学習の前のデータの検証、モデルの評価セット、そして公開後のドリフトの監視です。失敗したデータ品質のチェックは、失敗したユニットテストと同じように扱ってください。誰かが確認するまで、パイプラインを止めます。

## シフトレフト検証ゲートで欠陥流出を防ぐ

アーキテクトによる評価と提案は次のとおりです。

1. **ベースライン**: 3か月間で、流出した欠陥は41件でした。変更の失敗率は18パーセントでした。欠陥の60パーセントは、コードのロジックではなく、構成と統合から来ていました。
2. **ゲート**:
   - 変更されたコードについて、ユニットテストのカバレッジのしきい値を75パーセントにします。低下は許しません。
   - 患者のデータを交換する12のサービス間のコントラクトテスト。
   - Terraformの計画は、2人目のエンジニアがレビューします。さらに、自動化されたポリシーチェックを行います(公開されたバケットなし、CMEKの必須化、ラベルの存在)。
   - Binary Authorizationで、「テストに合格」と「脆弱性スキャンに合格」のアテステーションを必須にします。
3. **レビュー**: コードレビューのチェックリスト。患者のデータに触れる変更には、セキュリティのレビュー。新しいサービスには、アーキテクチャのレビュー。
4. **リリース**: 自動的なSLOの検証を伴うカナリア。
5. **測定**: 流出した欠陥、変更の失敗率、SLOの達成度、不安定なテストの数を含む、月次の品質レポート。

この Cloud Build のゲートでは、ステージング用の Artifact Registry にイメージを登録済みとします。digest を含む完全なイメージ URI を置換変数 `_IMAGE` で渡します。ビルドのサービス アカウントには、イメージと On-Demand Scanning API へのアクセスが必要です。Python のステップでは `requirements-dev.txt` に pytest と pytest-cov を用意します。

```yaml
steps:
- name: python:3.13
  entrypoint: bash
  args: ["-c", "pip install -r requirements-dev.txt && pytest --cov=app --cov-fail-under=75"]
- name: gcr.io/cloud-builders/gcloud
  entrypoint: bash
  env: ['IMAGE_URI=${_IMAGE}']
  args:
  - -c
  - |
    set -euo pipefail
    if [[ ! "$$IMAGE_URI" =~ @sha256:[0-9a-f]{64}$$ ]]; then
      echo "Provide an Artifact Registry image URI with its digest."
      exit 1
    fi
    scan=$$(gcloud artifacts docker images scan "$$IMAGE_URI" --remote \
      --format='value(response.scan)')
    test -n "$$scan"
    gcloud artifacts docker images list-vulnerabilities "$$scan" \
      --format='value(vulnerability.effectiveSeverity)' > /workspace/severity.txt
    while IFS= read -r severity; do
      case "$$severity" in
        HIGH|CRITICAL) echo "Blocked: $$severity vulnerability."; exit 1 ;;
      esac
    done < /workspace/severity.txt
```

スキャン、署名、デプロイ要求に同じ不変のイメージ digest を使います。カバレッジが 75 パーセントを下回る場合、HIGH または CRITICAL の脆弱性がある場合、スキャンに失敗した場合は、このゲートでビルドを停止します。前回のカバレッジとの比較は別に行います。すべてのチェックに合格した digest に署名し、アテステーションを作成するステップを設定してください。ステージングで、必須アテステーションがそろった digest と、1 つ欠けた digest のデプロイを試します。Binary Authorization ポリシーは前者を許可し、後者を拒否する必要があります。 詳細は [Cloud Build での On-Demand Scanning](https://docs.cloud.google.com/artifact-analysis/docs/ods-cloudbuild) と [アテステーションの作成手順](https://docs.cloud.google.com/binary-authorization/docs/cloud-build) を参照してください。

2四半期後、流出した欠陥は四半期あたり14件に減り、変更の失敗率は7パーセントになりました。一方で、デプロイの頻度は変わりませんでした。

### 速さと管理のバランス

品質ゲートは、安全な道を速くすべきであり、すべての変更を遅くすべきではありません。最も速いチェック(リンティングとユニットテスト)を最初に置き、数分でフィードバックが届くようにします。重いテストは並列で実行します。手作業のレビューは、本当にリスクのある変更(セキュリティに関わるコード、IAM、データの削除)のために残します。パイプラインの所要時間も品質の指標として測定してください。ゲートに何時間もかかると、エンジニアは変更をまとめてしまい、リスクが増えます。

変更失敗率と欠陥流出率を四半期ごとに追い、テストスイートの実効性を評価してください。

:::predict 結合テストで正常系だけでなく外部API障害処理も検証すべき理由は何ですか。
グレースフルデグラデーション、タイムアウト、リトライにより下流障害の連鎖停止を防げるためです。
:::

:::warning 本番リリースのたびに手動QAクリックだけへ依存しない
- **カバレッジを唯一の指標にする。** アサーションの弱い高いカバレッジは、ほとんど何も捕まえません。欠陥のデータと組み合わせてください。
- **不安定なテストを放置する。** チームは失敗を無視することを覚えてしまいます。修正するか、隔離してください。
- **形式的なレビュー(ゴム印)。** レビューが形式だけになります。チェックリストを使い、レビューの大きさを制限してください。
- **インフラストラクチャのチェックがない。** 構成が多くのインシデントの原因になります。Terraformをレビューし、検証してください。
- **何時間もかかるゲート。** チームはそれを回避します。ゲートは速く、並列に保ってください。
- **流出した欠陥を測定しない。** 品質が向上しているかを判断できません。それを追跡し、報告してください。

- **誰も行動しない品質レポート。** 担当者がいなければ、指標は何も変えません。毎月レビューし、改善のアクションを選んでください。
- **データの品質の無視。** 悪いデータは、コードのテストを通り抜けます。パイプラインにデータのチェックを追加してください。
:::

:::exam-lens アーキテクチャのリスク水準に合う自動品質ゲートを選ぶ
- 設計、コード、ビルド、テスト、インフラストラクチャ、リリース、本番の品質管理を特定できること。
- CI/CDの品質ゲートを設計し、Binary Authorizationで強制できること。
- ポリシーの検証と構成のチェックを使えること。
- 流出した欠陥、変更の失敗率、SLOの達成度で品質を測定し、ポストモーテムから改善できること。

主なポイント:

- 品質管理は、テストだけでなく、すべての段階に必要です。
- 自動化されたゲートが、リリースの前にテスト、スキャン、ポリシーを強制します。
- レビューは、ツールが見逃す設計とセキュリティの問題を捕まえます。
- 流出した欠陥と変更の失敗率を測定し、改善を判断してください。
- ゲートは速く保ち、配信を妨げるのではなく、助けるようにしてください。
- テスト可能な受け入れ基準を書き、データの品質チェックは、パイプラインを止めるユニットテストのように扱ってください。
- パイプラインの所要時間を測定し、速いチェックを最初に置いてください。
:::
