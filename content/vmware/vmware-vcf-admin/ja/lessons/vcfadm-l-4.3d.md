---
id: vcfadm-l-4.3d
exam: vmware-vcf-admin
exam_version: 2V0-17.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-admin-4.3
title: Health、Diagnostics、Application Monitoring を使う
summary: Health 所見から Scope を定めた診断へ進み、Application 影響を評価します。
scenario: A payroll service has intermittent failures during a change window. VCF Operations reports a health finding, and the application team
  needs evidence that separates platform symptoms from application impact.
sources:
- url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modern-infrastructure-operations-vcf-9-0/
  title: 'Operations in VMware Cloud Foundation 9.0: The Modern Way to Build and Manage Your Private Cloud'
  checked: 2026-12-18
  expect:
  - a vcf fleet is a new vcf 9.0 term
  - multiple instances of vcf can be deployed
- url: https://blogs.vmware.com/cloud-foundation/2025/07/28/planning-a-successful-vmware-cloud-foundation-9-0-deployment/
  title: Planning a Successful VMware Cloud Foundation 9.0 Deployment
  checked: 2026-12-18
  expect:
  - each workload domain is built with its own vcenter server
  - a single instance of vcf operations and a single instance of vcf automation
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
変更時間帯に Payroll Service で断続的な障害が起きています。VCF Operations は Health 所見を報告し、Application Monitoring では応答時間の増加が見えます。Application チームは、Platform 症状と Application 影響を切り分ける証拠を必要としています。Payroll の処理時間は限られているため、不必要な Platform 操作で停止が長引くおそれがあります。

Health、Diagnostics、Application Monitoring は異なる証拠を提供します。Health Assessment は注意が必要な状態を示します。Diagnostics は状態を Component、Object、依存関係へ絞り込みます。Application Monitoring は Infrastructure の動きを Service または Application のビューに関連付けます。いずれも Incident の責任者の代わりにはならず、単独で根本原因を証明しません。Service への影響から対象 Infrastructure へ調査し、Scope と時間をそろえます。
:::

## 知っておくべきこと

### Health は調査の出発点

Health Status は管理対象 Object の評価条件をまとめます。所見は障害、リスク、容量懸念、構成問題、確認が必要な状態を示すことがあります。詳細を読み、影響 Object、Severity、時刻、推奨される調査を確認します。Health Color や Summary Count は Triage に使えますが、Service への影響全体を説明するものではありません。

操作前に Object Scope を確認します。Cluster 所見は複数 Workload に影響することがありますが、VM 所見は限定的な場合があります。親子関係と所見が最新かどうかを調べます。状態が解消した後も古い所見が残ることがあり、収集欠落で正常 Object が Unknown に見える場合もあります。最新データを確かめ、Event、Alert、Metric と照合します。

Health の推奨は変更管理の範囲内で扱います。Remediation の前に前提条件、影響、Rollback 方法を確認します。Lab Object では適切な操作でも、Payroll 処理中は危険かもしれません。意図した Instance、Domain、Component が対象か確かめます。

### Diagnostics で調査範囲を絞る

Diagnostics は Component の状態と関係性を調べます。影響 Service または Object から始め、依存関係をたどって Platform を調べます。VM の場合、Host、Cluster、Datastore、Network の文脈を確認します。共有 Service では関係する Management Component と依存 Object も調べます。可能であれば正常な比較対象と影響経路を比べます。

診断証拠は仮説を検証するために使い、先入観を確認するために使ってはいけません。Host Warning と Application 遅延が同時でも、Timeline と Object 経路が関連を裏付ける必要があります。事象が Host Warning より前に始まったなら、その Warning は二次的かもしれません。1つの Application Component だけが影響を受ける場合は、共有 Cluster を変更する前に Guest と Application の依存関係を調べます。

Escalation に必要な Object Identity、時間範囲、現在状態、直近の変更、Event Message、実施した診断を保存します。承認なしに広範な収集や停止を伴うテストを行わないでください。Incident 中は、可能性の高い原因を区別できる最小の証拠を集め、不確実性が残る場合に拡張します。

### Infrastructure を Application 影響に結び付ける

構成された統合に応じて、Application Monitoring は応答、Availability 症状、Application Component 関係など Service 中心の文脈を提供します。どの Business Service が影響を受けているか、Infrastructure Signal とユーザー影響の時間が重なるかを判断できます。表示対象 Application Object と VCF Inventory との対応を検証します。Mapping が不完全だと、影響 Component を見落としたり、Alert を誤った Service に結び付けたりします。

共通の Incident 時間範囲で比較します。Application 症状と同じ時間の Infrastructure 観測値を確認します。監視対象 Application Component が影響 VM 上にあるか、該当 Network や Datastore に依存しているか調べます。相関は調査の手掛かりであり証明ではありません。原因と述べる前に、Application Log、依存関係テスト、Service Owner による確認を得ます。

Infrastructure が回復しても Application Health は低下したままの場合があります。Platform Metric が正常に戻ったことは、Application Queue が処理された、または Transaction が成功した証明ではありません。承認済み Application Check で Service の結果を確認し、Service Owner に確認します。反対に、Application 症状は VCF が管理しない外部依存関係に由来することがあります。責任範囲を明確に保ちます。

| 証拠 | 役立つ用途 | 続けて確認すること |
|---|---|---|
| Health 所見 | 評価済み状態の優先順位付け | 最新か、Scope は正しいか、Service に関連するか |
| Component Diagnostics | Infrastructure 仮説の絞り込み | どの依存関係と時間順序が所見を裏付けるか |
| Application Monitoring | Platform 状態と Service 症状の関連付け | どの Mapping 済み Component とユーザー結果が影響を受けたか |
| Service Owner または Application Log | Transaction または業務影響の確認 | 実際にユーザーや予定処理が失敗したか、いつか |

### 安全な運用判断を行う

最も目立つ所見が必ずしも最優先とは限りません。顧客影響、時間制約、Scope、冗長性、変更の可逆性で順位を付けます。処理時間に制約がある場合、障害 Component を証拠が特定するまで Restart より読み取り専用診断が適切かもしれません。Security または Availability の危険が差し迫っているなら、完全な証拠を待たず Escalation 手順に従います。

修正前に対象と期待結果を決めます。Rollback 条件を記録し、成功の測定方法を定義し、Service Owner と調整します。操作後は Infrastructure Health と Application 動作の両方を確認します。Health が解消しても Service が不調なら、Incident を開いたまま依存関係の調査を続けます。

## 実践での進め方

変更時間帯に Payroll Application の応答時間が上がり、所見は Application Workload Domain の Host を指しています。

1. 影響 Payroll Service、Application Component、VM Identity、Workload Domain、Cluster、Host、Datastore、Network 依存関係を確認します。
2. ユーザー報告、Health 所見、直近の変更を含む時間範囲をそろえます。関連 Object の収集が最新か確かめます。
3. 所見の詳細を確認し、Active、古い情報、収集不完全のどれかを判断します。Severity と影響 Scope を記録します。
4. 影響 VM と正常な比較対象を比べます。環境を変えずに関連 Host、Storage、Network 指標を確認します。
5. 影響 Component の Diagnostics と Event History を調べます。Timestamp をそろえ、状態変化が Application 症状の前後どちらに起きたかを特定します。
6. Application Owner に Transaction Error と依存関係の動作を確認してもらいます。監視 Topology が影響 Infrastructure Object に対応するか検証します。
7. 証拠に基づき、Escalation、可逆的な Platform 操作、追加 Application 調査を選びます。変更時は対象、期待結果、Rollback 条件、Service 検証を明示します。
8. 操作または復旧後に Health と承認済み Payroll Transaction Test を確認します。Infrastructure 指標が復旧してもユーザー影響が続く場合は Case を開いたままにします。
9. Timeline、証拠、判断、Service Owner の確認を記録します。診断経路や Mapping が不明確なら Runbook を更新します。

この方法は Platform 症状を Incident 全体と誤認することを防ぎます。また、Health Indicator の色が変わっただけで成功と宣言することも避けます。運用上の成功とは、Infrastructure と Application の証拠が支える Service 状態の検証です。

変化のないグラフを根拠にする前に、収集間隔と欠測を確認します。同じホスト上の別のアプリケーションと、別ホスト上の給与処理を比較します。共通基盤の問題と、ホストが変わっても給与処理に伴う依存先の問題を区別できます。

:::predict どの根拠を次の調査に使いますか。09:12 に給与処理のエラーが始まり、09:18 に Host の Health Finding が現れました。Peer Workload には同じ Latency がありません。直ちに Host を修復すべきですか？
いいえ。時系列を保全し、Host の Signal と並行して給与処理固有の依存関係を調べます。後から現れた単独の Finding だけでは、それ以前の Application Error を説明できません。
:::

:::warning よくある落とし穴
- Health Summary を根本原因診断とみなす。詳細を開き依存関係を追います。
- 推奨があるだけで Component を Restart する。Impact、前提条件、Rollback を先に確認します。
- 異なる時間範囲の Health と Application Signal を比較する。Interval と収集状態をそろえます。
- Application View が VCF Inventory に完全対応していると思い込む。Object 関係と統合範囲を確かめます。
- Platform Health が戻ったら Incident を閉じる。Service Check が失敗する間は業務結果を検証します。
- 承認なしで重要時間帯に停止を伴う診断を実行する。可能なら読み取り専用証拠から始めます。
:::

:::exam-lens 試験のポイント
- Health Status を調査の入口とし、Scope とデータの新しさを確認します。
- Diagnostics と Object 関係から Infrastructure 仮説を検証します。
- Application 影響と Platform 証拠を関連付け、裏付けのない因果関係を主張しません。
- 安全な次の対応を選び、修復後に Service 復旧を検証します。
:::

## まとめ

- Health 所見は注意を促しますが、単独で根本原因を確定しません。
- Diagnostics は影響 Object の依存関係をたどり、有用な証拠を残します。
- Mapping が正しければ Application Monitoring は Platform 観測値を Service 症状に結び付けます。
- Timestamp をそろえ、Owner または承認済み Check で Application 結果を確認します。
- Infrastructure と Service の両方を検証してから Incident を閉じます。
