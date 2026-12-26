---
id: vcfadm-l-4.3c
exam: vmware-vcf-admin
exam_version: 2V0-17.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-admin-4.3
title: Policy を適用し、Alert と Log Event に対応する
summary: Policy の Scope と Alert の証拠を使い、運用作業の優先順位を決めて有用な Event 記録を保ちます。
scenario: An overnight alert reports a host connectivity change, while a policy violation appears on a newly onboarded workload domain. The on-call
  operator must separate urgent impact from configuration drift.
sources:
- url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modern-infrastructure-operations-vcf-9-0/
  title: 'Operations in VMware Cloud Foundation 9.0: The Modern Way to Build and Manage Your Private Cloud'
  checked: 2026-12-18
  expect:
  - a vcf fleet is a new vcf 9.0 term
  - multiple instances of vcf can be deployed
- url: https://blogs.vmware.com/cloud-foundation/2025/09/18/10-vmware-cloud-foundation-9-enhancements-simplifying-your-day-2-operations/
  title: '10 VMware Cloud Foundation 9.0 Enhancements: Simplifying Your Day 2 Operations'
  checked: 2026-12-18
  expect:
  - new workload domains are deployed through vcf operations
  - host commissioning and decommissioning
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
午前2時10分、オンコール管理者に、本番 Cluster の Host が Management Endpoint への接続を失ったという Alert が届きました。2時14分には、新しくオンボーディングした Workload Domain が想定する Configuration Policy と一致しなくなったという別の通知が届きます。Service Desk は、Workload を切り替えるか、構成を修正するか、証拠を待つかを尋ねています。

運用者はすべての通知を同種の障害として扱うべきではありません。Policy は望ましい状態または評価規則を定めます。Alert は条件が設定 Threshold を超えた、または運用上の所見が発生したことを知らせます。Log Event は Component または Service で発生した出来事を記録します。これらを関連付けることで順序や範囲を確認できますが、通知だけでは影響の確定にも変更許可にもなりません。
:::

## 知っておくべきこと

### Policy は期待状態を示す

Policy は Object を評価または統制する方法を表します。Operations では、重要な条件、Object の分類や評価方法、注意すべき逸脱を定義できます。Scope と意図が明確な場合に有効です。広すぎる Rule は本番と復旧 Cluster の正当な違いまで警告することがあります。狭すぎる Rule は重要 Object の監視漏れにつながります。

Policy を変更する前に、対象 Object Type、Group、継承 Scope、除外を確認します。状態の検出、Object の分類、特定の運用結果のどれが目的かを明確にします。期待値と必要な理由を記録します。Domain を新たに追加した場合は、Discovery が完了したか、その Object に Policy が適用されるか確かめます。見かけ上の違反は、古い Inventory、誤った Grouping、未記録の例外が原因の場合があります。

Policy の修復は慎重に行います。Baseline との差異は情報提供かもしれませんが、重要 Service への到達不能は迅速な対応が必要な場合があります。Policy は文脈を示しますが、業務影響、変更権限、依存リスクの評価は別途必要です。Dashboard を正常表示にするためだけに Policy を無効にしてはいけません。状態を修正するか、担当者と見直し日を定めた承認済み例外を記録します。

### Severity と証拠から Alert を解釈する

Alert は調査の Signal であり、それ自体が診断ではありません。Severity、影響 Object、Trigger 条件、開始時刻、現在状態を確認します。Active か、解消済みか、繰り返し発生しているかを見ます。親子 Object の関連 Alert も確認します。Host 接続 Alert が複数 VM の症状を説明することもあれば、複数 Alert が1つの上流事象の結果であることもあります。

影響と緊急性で優先順位を付けます。本番 Control Component の High Severity Alert は迅速な対応が必要ですが、Severity Label は Service の重要性や冗長性と合わせて解釈します。非本番 Object の Warning は、同じ Metric でも優先度が低い場合があります。Service の Runbook と Escalation Policy に従います。誤検知の可能性がある場合も、抑制前に証拠を保持して状態を確かめます。

Alert Threshold は運用に影響します。厳しすぎる Threshold は Noise を増やし、無視を招きます。緩すぎると検知が遅れます。Service 要件、観測 Baseline、見逃しのコストを基準に定めます。容量、Topology、Workload が変化したら見直します。Threshold の理由とレビュー担当者を記録します。

### Log と Event から順序を把握する

Log と Event は何がいつ発生したかを説明する助けになります。Log Entry は Task、Component、Error、状態遷移を示すことがあります。Event は Object に関連付けられ、運用状態の変化を示すことがあります。関係システムの Timestamp を照合し、時刻同期を考慮します。Clock が異なると実際とは異なる順序に見えることがあります。Incident Timeline を作る際は同じ Time Zone を使うか、明示的に変換します。

まず対象 Object と限定した時間で Filter し、証拠から親 Component や共有依存関係が疑われたら範囲を広げます。Source、Timestamp、Object Identity、Message を含め元の Event 情報を保存します。記録に書かれていないことまで推測しません。Task Failure の Event は Task が失敗した証拠ですが、根本原因を示すとは限りません。関連 Component の Log や Workflow 詳細を追います。

| 記録 | 分かること | 単独では証明しないこと |
|---|---|---|
| Policy 所見 | Object が評価条件に一致したか | 差異が障害原因か、直ちに修復が必要か |
| Alert | 設定条件への対応が必要 | 根本原因や業務影響 |
| Event | 記録された状態変更または発生事象 | 関連 Component すべてが同じ状態だったか |
| Log Message | Component が記録した Task または診断詳細 | Message が Incident Timeline 全体を表すか |

### Alert 対応を実行可能にする

対応が必要な Alert には担当者と次の手順が必要です。Alert Type と証拠収集、Escalation、安全な封じ込めを結び付けた Runbook を使います。Object Scope、依存関係、変更制限を含めます。Alert の Acknowledge は担当者が引き受けたことを示し、状態が修正された意味ではありません。解決まで追跡するか、誤検知として閉じた理由を記録します。

繰り返す Alert は発生源を調べます。実際の断続障害、Threshold 不一致、収集問題、重複通知経路が原因かもしれません。一括抑制は避けます。Policy や Threshold の変更は運用影響を確認し、判断を記録してから行います。Fleet 全体の View では VCF Instance と Workload Domain を残し、影響境界の担当チームへ確実に割り当てます。

## 実践での進め方

Host 接続 Alert と Policy 所見が数分以内に届きました。運用者は変更前に Incident Timeline を作成します。

1. Alert の Severity、Object、Trigger、初回検出時刻、最終更新、Active または Cleared の状態を記録します。
2. Host が本番 Cluster に属することを確認し、VCF Instance と Workload Domain を特定します。Policy 所見が似た名前の Test Object ではなく、新規 Domain を対象にするか確認します。
3. 親子 Object の関連 Alert を調べます。他 Host、VM、Management Component に同じ症状があるか判断します。
4. 発生時刻前後の Event と Log を確認します。Timestamp をそろえ、元 Source の詳細を保存します。状態遷移、Task 失敗、復旧 Event を探します。
5. Policy の Scope と期待値を確認します。構成が本当に非準拠か判断する前に Inventory の新しさと例外を確かめます。
6. 本番 Runbook に従って冗長性と Service 影響を評価します。Management Path または重要 Workload が危険なら速やかに Escalate します。
7. 承認済み変更経路でのみ変更します。所見、影響、対応、Rollback 条件を記録し、担当が定まった時点で Alert を Acknowledge します。
8. 修正後、Host 状態、Policy 評価、関連 Alert を確認します。証拠とともに Incident を閉じ、今回見つかった不足に応じて Runbook を更新します。

この手順は、通知1件だけを根拠に本番環境を変更することと、Policy Warning を日常的なものと見て実障害を無視することの両方を防ぎます。Policy を文脈として使い、Alert を担当作業にし、Log を Timeline にまとめます。

:::predict ホスト接続のAlertが02:10に始まりました。新たに追加したDomainで02:14にPolicy所見が発生しましたが、インベントリの更新時刻は01:50です。修復前に運用者が確認すべきことは何ですか？
Alertの対象と現在の接続状態を確認し、Policyの対象範囲と更新記録を検証して所見が最新か判断します。時刻が近いことだけでは関連性を証明できません。古いインベントリや別オブジェクト範囲の可能性も調べ、タイムスタンプを保存して本番Runbookに従ってから変更します。
:::

:::warning よくある落とし穴
- 承認済み Baseline の異なる環境へ同じ Policy をそのまま適用する。Scope を調整し例外を記録します。
- Alert を根本原因の説明として扱う。Object 関係、Metric、Event、Log を関連付けます。
- Alert を Acknowledge すれば解決したとみなす。解決または記録済み終了まで所有者が追跡します。
- 繰り返す通知の原因を調べず抑制する。実障害か設定問題か判断します。
- 同期されていない Timestamp から Timeline を作る。時刻設定を確認し、Source の時刻をそろえます。
- Discovery と Object Scope を確認せず Policy 所見を修正する。最新の所見で対象が正しいか確かめます。
:::

:::exam-lens 試験のポイント
- Policy 評価、Alert、Event、Log Record の違いを説明します。
- Severity、Service 影響、冗長性、担当範囲から Alert の優先度を決めます。
- Timestamp と Object 関係を関連付け、Event の順序を組み立てます。
- 調査、修復、Escalation、例外記録のいずれを選ぶか判断します。
:::

## まとめ

- Policy は評価対象の期待状態を定め、明確な Scope、意図、担当者が必要です。
- Alert は対応を促しますが、原因を単独で診断するものではありません。
- Timestamp と Object Identity を確認した Event と Log は順序の把握に役立ちます。
- Alert の Acknowledge は担当への引き継ぎであり、状態解決を意味しません。
- 証拠を保ち、承認済み変更を行い、修復後の Policy と Service 状態を確認します。
