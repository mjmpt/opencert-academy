---
id: vcfadm-l-4.3g
exam: vmware-vcf-admin
exam_version: 2V0-17.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-admin-4.3
title: Compliance と Configuration Posture を維持する
summary: 構成根拠と制御された修正で VCF Workload の Drift を減らします。
scenario: A security review finds inconsistent host settings and unauthorized changes across workload groups.
sources:
- url: https://blogs.vmware.com/cloud-foundation/2026/11/04/announcing-vmware-compliance-and-configuration-management-for-continuous-enforcement-across-workloads/
  title: Announcing VMware Compliance and Configuration Management for Continuous Enforcement Across Workloads
  checked: 2026-12-18
  expect:
  - automated infrastructure hardening
  - unauthorized file changes
  - auto-remediates
- url: https://blogs.vmware.com/cloud-foundation/2026/02/06/why-vcf-9-0-improves-it-operations-and-management/
  title: Why VCF 9.0 Improves IT Operations and Management
  checked: 2026-12-18
  expect:
  - security capabilities
  - SecOps dashboards
  - infrastructure security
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
Security Review で、同じ社内 Baseline に従う想定の2つの Workload Group に異なる Host Setting があることが分かりました。さらに1つの System では承認済み Change Record にない File 変更が検知されました。Operations Administrator は環境が Drift したか、影響範囲はどこか、サービスを中断したり有用な Forensic Evidence を消したりせずに構成を戻す方法を判断します。
:::

## 知っておくべきこと

### Compliance Posture と Configuration Drift

Compliance 作業では、観測された構成を意図した Baseline または Policy と比較します。Configuration Drift は環境が意図した状態から変わることです。承認済み Maintenance が Baseline に反映されていない場合、Operator の一時変更、Automation Defect、未承認操作などで発生します。Alert は調査する状態を示しますが、意図、影響、適切な修正までは確定しません。

VCF Operations は SecOps Dashboard などの Security Visibility を提供します。VMware Compliance and Configuration Management は VMware Salt Remote Execution Engine を使う Advanced Service で、Infrastructure Hardening を自動化します。Vendor は、未承認 File 変更や公開 Port の Event-driven 検知と自動修復を説明しています。利用前に対象環境での提供可否、Version、Scope、License を確認します。Marketing 説明を手順そのものと考えたり、すべての VCF Component が対象だと思い込んだりしないでください。

Baseline は試験可能な具体性が必要です。対象 System、承認者、必要な根拠、例外処理を記録します。異なる Workload Role には別々の Baseline が必要な場合があります。Database Node と Web Server がすべて同じ Setting を必要とするとは限りません。Role を考慮せず単一 Profile を適用すると、対応 Application を中断したり誤解を招く Finding を作ったりします。

| 活動 | 目的 | Operator の対応 |
|---|---|---|
| Assess | 観測された差異の把握 | Finding を Baseline と Change Record に照合 |
| Triage | 範囲と Risk の判断 | 対象 Host、Workload、Service Owner を確認 |
| Approve | 安全な対応の選択 | 影響の大きい変更は Security と Service Owner の意見を得る |
| Remediate | 承認状態への復旧 | 対応する Change または Enforcement を使用 |
| Verify | 結果確認 | 構成を再確認し Workload Health を検証 |
| Document | 説明責任の維持 | 例外、根拠、Owner、レビュー日を記録 |

### Hardening と自動 Enforcement

Hardening は承認済み Security Setting を適用して Exposure を減らします。自動 Enforcement は検知から修復までを短縮しますが、本番 System を迅速に変更する可能性があります。有効化前に、Trigger Event、変更 Setting、対応する Exclusion、不要な変更からの復旧方法を理解します。製品 Workflow で可能なら、対象を明確にしテスト環境から始めます。

Detection と Response 判断を分けます。変更 File は承認済み Package Update、Service 生成 File、未承認変更のいずれかかもしれません。新しい公開 Port は文書化済み Application Release か Security Issue かもしれません。Owner と Change Record を確認します。Compromise の証拠である可能性がある場合、状態を上書きする前に必要な根拠を保全し Incident Process に従います。Security Operations と Platform Operations は緊急修復手順に合意します。

例外にも Governance が必要です。System、Baseline Rule、理由、承認者、代替 Control、期限または Review 日、担当者を記録します。Owner のない例外は恒久 Drift になります。Baseline 変更は Review と Version 管理の後に制御して適用します。これにより Platform 変化後も意図した状態を有効に保てます。

### 運用 Signal と Evidence

Dashboard と Alert は特定時点または観測期間の Posture を示します。Finding を Inventory、Host または Workload Owner、System Log、Change Calendar と関連付けます。実際の差異と古いまたは重複した Finding を区別します。該当 Component がツールの対応範囲にあるか確認します。修復前後の Evidence を保存し、何を変え、意図した状態に戻ったか説明できるようにします。

## 実務での進め方

Security Dashboard が本番 Application を支える Host 上の予期しない構成変更を通知しました。管理者は制御された対応を行います。

1. Alert ID、Host、対象 Setting または File、検知時刻、関連 Workload Owner を記録します。
2. 観測状態を承認済み Baseline と比較し、Change Calendar で承認済み Maintenance または Deployment を探します。
3. Host と Setting が導入済み Compliance Service の対象か、Finding が最新か確認します。
4. 変更理由が不明なら Security Operations に通知し、Incident Process で必要な Evidence を修復前に保全します。
5. Application と Platform Owner と Service 影響を評価します。同じ Setting を共有する他 Host や Workload Group を調べます。
6. 承認済み修復経路を選びます。Baseline Drift が確認された場合、対応する Configuration Management または Hardening Workflow を使います。Fleet 全体に場当たり的な Script を実行しません。
7. 自動修復が有効なら Scope と Action を確認します。Trigger と復旧手順が文書化され、Exclusion が承認されているか確かめます。
8. 修復後に Finding を再確認します。Application Health を検証し、再発を監視します。
9. Root Cause、Baseline 更新または例外、承認、Evidence、Follow-up Review 日を記録します。

承認済み Change が原因なら、Alert を非公式に抑制せず Review Process で Baseline を更新します。未承認なら Scope と原因を調査してから単一 Host の修正で十分か判断します。こうすることで管理された Hardening と盲目的な Automation を区別できます。

構成の例外には対象ホスト、設定項目、許可値、責任者、期限を明記します。検出結果と各項目を照合します。あるホストで承認された差異が、同じクラスターの全ホストに許可されたわけではありません。

:::predict Host が Peer と異なりますが、Change Ticket には来月期限の承認済み Workload Exception が記録されています。未承認 Drift として自動修復すべきですか？
いいえ。まず Exception の Owner、Scope、期限を確認し、無関係な未承認変更は別に評価します。
:::

```oca-lab
{
  "id": "vcfadm-l-4-3g-posture-review",
  "type": "branch",
  "title": "構成状態のレビュー",
  "prompt": "記録されたケースの根拠を使い、次に行う管理操作を選択してください。",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Peer Host が Baseline と異なり、その承認済み Exception は来月期限を迎えます。管理者は何を行うべきですか？",
      "choices": [
        {
          "label": "Exception の Owner、Scope、期限を確認し、無関係な未承認変更は別に評価する。",
          "verdict": "best",
          "next": "second",
          "outcome": "承認された差異を記録済みの範囲に限定できます。",
          "explain": "文書化された Exception は未承認の Drift と同じではありません。修復の前に、それぞれの Finding の Scope を確認します。"
        },
        {
          "label": "差異が報告されたすべての Host に対して直ちに修復を実行する。",
          "verdict": "avoid",
          "outcome": "承認済みの処理に必要な設定が失われるおそれがあります。",
          "explain": "ベースラインとの比較で分かるのは差異です。今回の修正の要否は例外記録で判断します。"
        }
      ]
    },
    "second": {
      "prompt": "新しい根拠：Exception の確認後、評価は最新になりました。2 台目の Host にも、承認済み変更のない同じ未承認値があります。次に何をするのが適切ですか？",
      "choices": [
        {
          "label": "確認済みの未承認値を対象に Scope を限定した修復 Change を起票し、承認済みの修正後に再評価する。",
          "verdict": "best",
          "outcome": "2 台目のホストを個別に審査できます。",
          "explain": "1 台の Host で得た根拠は、もう 1 台の Host の逸脱を承認したり説明したりするものではありません。"
        },
        {
          "label": "1 台の Host に Exception があるため、両方の Host を Compliant と記録する。",
          "verdict": "avoid",
          "outcome": "2 台目に未承認の設定が残ります。",
          "explain": "最初の承認は特定の資産が対象です。設定が同じでも別のホストには適用できません。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- すべての差異を悪意ある操作とみなす。Change Record と System Owner を照合します。
- Scope と Rollback を理解せず自動修復を有効にする。Response と復旧経路を試します。
- Security Review 前に Incident Evidence を上書きする。証拠保全手順に従います。
- 異なる Workload Role に同じ Baseline を適用する。対象 System に合う Profile を定義します。
- Owner のない undocumented Exception を放置する。すべての例外に担当者と Review 日を設定します。
- Dashboard だけで Compliance を主張する。Scope と最新 Evidence を確認し、修復後の Workload Health を検証します。
:::

:::exam-lens 試験のポイント
- Configuration Drift と承認済み Baseline Change の違いを説明します。
- Security Dashboard と Compliance Finding を調査の入力として使います。
- Service Owner と Security の連携を伴う制御された Hardening を選びます。
- 必要に応じ Evidence を保全し、修復後の検証と例外管理を行います。
:::

## まとめ

- Compliance は観測状態を承認済みの意図状態と比較します。
- Drift は偶発的、未記録の承認変更、未承認のいずれでも起きます。
- 自動 Hardening は Scope と復旧計画が明確な場合に修復時間を短縮します。
- 疑わしい状態を上書きする前に Evidence を保全し Incident Response と連携します。
- Workload Health を検証し、例外を記録し、Baseline 変更を Review します。
