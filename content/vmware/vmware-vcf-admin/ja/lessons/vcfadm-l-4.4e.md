---
id: vcfadm-l-4.4e
exam: vmware-vcf-admin
exam_version: 2V0-17.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-admin-4.4
title: Policy で Catalog Content をガバナンスする
summary: Organization のセルフサービスを有効にする前に、再利用 Content を管理し Policy Guardrail を適用します。
scenario: An organization needs reusable VM images and workflows while preventing unsafe sizes and unapproved network placement.
sources:
- url: https://blogs.vmware.com/cloud-foundation/2025/06/17/unified-cloud-consumption-experience-with-vcf-9-0/
  title: 'Private Cloud Redefined: Deliver a Unified Cloud Consumption Experience with VMware Cloud Foundation 9.0'
  checked: 2026-12-18
  expect:
  - policy as code
  - content hub
  - blueprints, and orchestrator workflows
- url: https://blogs.vmware.com/cloud-foundation/2024/10/28/vmware-cloud-foundation-automation-to-provide-iaas-via-a-self-service-catalog/
  title: 'VMware Cloud Foundation: Automation to Provide IaaS via a Self-Service Catalog'
  checked: 2026-12-18
  expect:
  - extensibility via workflows and scripts
  - self-service catalog
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
origin: ai-draft
---

:::brief シナリオ
プラットフォームチームは3つのアプリケーショングループ向けにセルフサービス Catalog を準備しています。各グループには承認済み VM Image と Deployment Workflow が必要です。Security チームは、以前の Catalog が過大な VM を許可し、開発 Project に本番 Network を使わせていたと報告しました。Organization Administrator は有用な再利用 Content を提供すると同時に、強制可能な Guardrail を追加します。口頭指示を運用者が記憶する方式ではなく、Policy を再現可能な形で管理する方針です。
:::

## 知っておくべきこと

### Content は管理対象サービス

Content には VM Image、Content Library、Blueprint、Orchestrator Workflow などがあります。これらの Artifact は Consumer が何をデプロイできるか、申請後に何が起きるかを左右します。Content Hub はこのような項目を整理、管理する場所です。Content Library には再利用可能な VM Image を格納し、1つ以上の Organization に割り当てられます。管理された Catalog には、所有者、用途、更新手順が明確な Content だけを公開します。

Content のライフサイクルには、Source とレビュー、割り当て、公開、Consumer 利用、更新、廃止があります。Image Owner は作成方法と Baseline、更新を承認する変更手順を把握します。Workflow Owner は入力、権限、外部依存関係、失敗時の処理を理解します。Consumer 向けの説明ではサービスの結果とライフサイクル上の重要事項を明示します。Catalog 項目は単なる技術ファイルへのリンクではなく、サービスの窓口です。

Content の再利用は手作業を減らしますが、広すぎる共有はリスクを増やします。Library は選択した Organization に割り当てられます。Organization 内の管理者は責任範囲に応じて Project 向けの Content を整理、公開できます。運用モデルで認められていない限り、Project User に中央管理 Image の編集権限を与えないでください。所有者と更新手順が異なる場合は、厳選した Baseline Image とチーム固有 Artifact を分けます。

### Guardrail としての Policy

VCF Automation は IaaS Resource の Policy Governance を提供します。VCF 9 は YAML ベースの Policy as Code を導入し、対応する Policy 意図をレビュー、再現しやすい形式で表せます。構成に応じて Request Size、Placement、Approval、Lifecycle などを制御できます。利用中の VCF Version に対応する製品文書で正確な Schema と Field を確認してください。YAML Key を推測したり、どの Policy Type も同じ制御に対応すると仮定したりしないでください。

Policy はリスクまたはサービス要件に対処する必要があります。たとえば Project の申請サイズを承認済みの範囲に制限したり、特定の申請に承認を要求したり、利用できる Network を制限したりできます。適用範囲が重要です。Organization 全体の Policy は複数 Project に影響することがあります。Project Scope の Policy は1つのアプリケーショングループを対象にできます。Policy の組み合わせと優先順位を、実際に導入された Version で確認します。Consumer の実際の手順で申請を試し、動作を確かめます。

Policy と Quota は別の制御です。Quota は Organization が消費できる総リソース量を制限します。Policy は特定の Request が定めた条件を満たすか判断します。Quota に余裕があっても Policy が申請を拒否する場合があります。Policy を満たしていても容量不足で失敗することがあります。トラブルシューティングでは、どちらの制御が結果を生んだか特定します。

| 制御 | 主な目的 | 例 |
|---|---|---|
| Content 割り当て | 再利用 Artifact を利用できるテナントの決定 | Finance に強化済み Image Library を割り当てる |
| Catalog 公開 | Consumer にサポート対象のサービスを提示 | ライフサイクル説明付き VM Offering を公開する |
| Policy | Request 条件を強制 | Project の Network 選択肢を承認済みに限定する |
| Approval | 対象 Request に人の判断を追加 | 影響度の高いデプロイにレビューを要求する |
| Quota | 総リソース使用量を制限 | テナントを Provider の割り当て内に保つ |

### 維持管理しやすい Policy

Policy as Code は、チームが意図的に管理して初めてレビューしやすくなります。承認済みの構成手順で正本を管理し、変更レビューを行い、影響する Project を記録します。運用者が拒否理由を説明できるよう Policy の意図を絞ります。無関係なチームを1つの Policy で制御しようとすると、小さな変更が予想外の影響を生む可能性があります。更新後はテスト用 Project や代表ユーザーで、期待される許可と拒否の両方を確認します。

Content と Policy の変更を連携します。新しい VM Image を公開する際に、新しい Size や Network 選択肢が必要なことがあります。Policy は承認済みの選択肢のみを許可します。外部システムを呼び出す Workflow には必要最小限の権限を与え、途中失敗も処理します。Catalog Item の所有者と、それを制限する Policy の所有者を記録します。これにより障害時に責任が曖昧なままチーム間を移動する事態を防げます。

## 実務での進め方

Organization は Finance 向け強化済み Linux VM と、Engineering 向け開発 Image を公開します。Finance は本番 Network、Engineering は Sandbox Network を使用できます。両 Project には標準 Size Menu が必要です。管理者は次のようにサービスを準備します。

1. 候補の Image、Library、Blueprint、Workflow を確認します。各 Artifact の Source、Owner、対象 Project、Lifecycle 手順を記録します。
2. Platform と Security の担当者と Image をレビューします。非本番 Project で起動、Agent の健全性、Network 動作、アプリケーション依存関係を検証します。
3. 適切な Content Library を Organization に割り当てます。強化済み Offering を Finance に、開発 Offering を Engineering に公開します。
4. Catalog の説明に用途、対応 Image、Size、Network の前提、Owner、デプロイ後の管理方法を記載します。
5. Security Findings に基づいて Policy 要件を定めます。各 Project の Size と Network を承認済みに限定します。承認が必要なら発動条件も定義します。
6. 導入済み VCF Version の文書化 Schema を使って Policy を実装します。通常の変更レビュー対象として正本を保管し、Scope を記録します。
7. Finance と Engineering の有効な申請を試します。各々が意図した Network に接続し、承認済み Size を使うことを確認します。
8. 否定ケースも試します。Size 超過、Engineering からの本番 Network 要求、承認が必要な Request の結果と説明メッセージを確認します。
9. Runbook に Policy Owner、Content Owner、エスカレーション経路、次回レビュー日を記載します。サポート終了 Content は廃止します。

申請が失敗した場合、制御を変更する前に結果を調べます。Quota Error はリソース割り当てを示します。Policy Denial は Request 条件を示します。Catalog Item の欠落は Content の割り当てまたは公開範囲の問題かもしれません。デプロイは成功するが依存先に到達できない場合、Image または Network 構成を調べます。実際の問題を隠すために権限を広げることを避けられます。

サイズだけが異なる二つの申請を再現します。プロジェクト、申請者、イメージ、対象ネットワークを揃えます。どちらも拒否された場合は、それぞれに適用されたポリシーを記録し、評価された条件と予定したサイズ上限を比較します。

:::predict Engineering の過大な Request は拒否されましたが、同じ Policy が承認済み Sandbox Size も拒否しています。Scope を調べる前に Policy を削除すべきですか？
いいえ。両方の Request Record と Policy Condition、Project Scope を比較します。有効な拒否は維持し、限定的な不一致を修正します。
:::

```oca-lab
{
  "id": "vcfadm-l-4-4e-catalog-guardrail",
  "type": "branch",
  "title": "Catalog のガードレールを検証",
  "prompt": "記録されたケースの根拠を使い、次に行う管理操作を選択してください。",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Engineering からのサイズ超過の本番 Network Request は拒否されましたが、承認済み Sandbox Size も予期せず拒否されています。管理者は何を行うべきですか？",
      "choices": [
        {
          "label": "Engineering の Policy をすべて削除し、制限なしで Catalog を再公開する。",
          "verdict": "avoid",
          "outcome": "本番環境の制限まで解除されます。",
          "explain": "二つの申請では期待される結果が異なります。ポリシーの削除では必要な拒否を維持できません。"
        },
        {
          "label": "有効な本番 Network の拒否を維持しながら、両方の Request Record と Policy Scope、Condition を比較する。",
          "verdict": "best",
          "next": "second",
          "outcome": "想定した拒否とサンドボックスの不具合を分けて調査できます。",
          "explain": "有効な拒否と誤った拒否が同時にある場合は、範囲を絞って Policy を修正し、両方のケースを再テストします。"
        }
      ]
    },
    "second": {
      "prompt": "新しい根拠：修正後、Sandbox Size は成功し、サイズ超過の本番 Request は引き続き拒否されます。次に何をするのが適切ですか？",
      "choices": [
        {
          "label": "サイズ超過の Request を完了できるように Engineering の Quota を増やす。",
          "verdict": "avoid",
          "outcome": "拒否すべき申請を通すためにクォータを変更してしまいます。",
          "explain": "過大な申請は予定どおり拒否されました。クォータを増やしても合格済みのサンドボックスのテスト結果は改善しません。"
        },
        {
          "label": "両方の結果を記録し、Policy Version と Project Scope を Change Evidence に残す。",
          "verdict": "best",
          "outcome": "二つのテスト結果と修正したポリシーが対応付けられます。",
          "explain": "観測された違いは総 Quota ではなく Request の適格性です。再テストでガードレールの動作を確認できます。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- Owner や更新手順のない Image を公開する。Consumer が依存する前に責任者を割り当てます。
- Catalog 説明を強制制御と扱う。制限には対応する Policy と Access Control を使います。
- Quota と Policy を混同する。総容量と Request 適格性のどちらが失敗原因か確認します。
- 別 Version の Policy Syntax をコピーする。導入 Version の対応 Schema と Field を確認します。
- Project への影響をテストせず広範な Policy を適用する。代表 User で許可と拒否の両方を試します。
- 廃止 Content を公開したままにする。文書化した Lifecycle 手順で削除または置換します。
:::

:::exam-lens 試験のポイント
- Content Hub と Library が Image および自動化 Artifact の管理された再利用をどう支援するか説明します。
- Content 割り当て、Catalog 公開、Policy、Approval、Quota を区別します。
- Policy Scope を選び、実際の動作を検証します。
- セルフサービスの信頼性に必要な Content Owner と Lifecycle Control を特定します。
:::

## まとめ

- Catalog Content は所有、サポート、更新、廃止を管理するサービスです。
- Content Hub と Library は再利用 Artifact の整理と割り当てを支援します。
- Policy as Code は文書化された Schema を使うことでレビュー可能な Governance を支援します。
- Quota は総容量を制限し、Policy は Request 条件を管理します。
- 広く公開する前に、成功と拒否の両方をテストします。
