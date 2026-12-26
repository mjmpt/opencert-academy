---
id: vcfadm-l-4.4d
exam: vmware-vcf-admin
exam_version: 2V0-17.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-admin-4.4
title: Organization と Project Network を管理する
summary: 委任された Organization 管理を構成し、適切な Project 範囲で Network 選択肢を公開します。
scenario: An organization administrator must onboard an application team without exposing a production network to unrelated projects.
sources:
- url: https://blogs.vmware.com/cloud-foundation/2025/11/07/vmware-cloud-foundation-automation-all-apps-organization-configurations/
  title: 'VMware Cloud Foundation Automation: All Apps Organization Configurations'
  checked: 2026-12-18
  expect:
  - org admin
  - networking plumbing is in place
  - organization
- url: https://blogs.vmware.com/cloud-foundation/2025/06/17/unified-cloud-consumption-experience-with-vcf-9-0/
  title: 'Private Cloud Redefined: Deliver a Unified Cloud Consumption Experience with VMware Cloud Foundation 9.0'
  checked: 2026-12-18
  expect:
  - organization portal
  - projects, namespaces, policies, and users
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
プラットフォーム Provider が新しい Organization をアプリケーショングループに引き渡しました。Organization Administrator は、規制対象の決済サービス用 Project と開発用 Project を作成します。どちらのチームにもセルフサービスが必要ですが、本番 Network に接続できるのは決済 Project だけです。Provider は Region と Network Service を準備済みです。Organization Administrator は Provider インフラを変更せず、Project 名をセキュリティ境界とみなさずに、委任されたアクセスを構成します。
:::

## 知っておくべきこと

### Organization Administrator の責任

Provider Administrator は共有インフラを準備し、Organization に Region と利用可能容量を割り当てます。Organization Administrator は委任範囲内で作業します。代表的なタスクは Project の整理、User の割り当て、Organization Content の管理、Provider が提供する Network 選択肢と Policy の定義です。この役割により、共有インフラの所有権を Provider に維持しながら、テナント内の管理を可能にします。

明確な引き継ぎでは、Organization Administrator、割り当て Region、Quota、Network Service、サポート経路、制限事項を記載します。アプリケーションユーザーを登録する前に、割り当てられたアカウントの実際の権限を確認します。Role 名だけでは、意図した範囲のアクセスである証拠になりません。別のテストアカウントを使い、どの Organization、Project、リソース、構成領域が見えるか確認します。

Project は Organization 内の作業領域です。チームやアプリケーションを分離し、Project User を割り当て、利用方法を管理します。運用上の所有者を反映させます。決済 Project には名前付きのサービス所有者と変更手順を設定し、開発 Project には別の User 群とライフサイクル要件を設定できます。Project 自体が Region を作ったり、Network Traffic を自動的に分離したりするわけではありません。

### Network の選択肢と範囲

Network 接続は複数の層から成ります。Provider は基盤 Network Service を提供し、運用します。Organization Administrator は委任された構成内で許可された Network 選択肢のみを公開できます。その後、Project Policy と Entitlement が Consumer の利用可否を決めます。実際のデプロイ経路で Routing、IP 割り当て、DNS、Firewall の動作を確認します。`production` のようなラベルだけで、これらの制御が適用されるわけではありません。

Project が本番 Network を使う必要がある場合、その選択肢を明示し、対象を限定します。文書化された要件がない限り、開発ユーザーには公開しません。Automation の画面に Network 選択肢が表示される場合、User に選択権限があるか、ワークロードが意図したサービスにだけ接続できるかを検証します。Network の表示、接続、許可通信はそれぞれ別の確認事項です。

| 制御 | 対象 | 検証する問い |
|---|---|---|
| Organization Membership | テナント可視性と委任管理 | 管理者に割り当て Organization だけが見えるか |
| Project Membership | Project リソースへのチームアクセス | 開発 User が決済リソースを見られるか |
| Network Entitlement | 選択可能な Network | User に承認済み Network だけが表示されるか |
| Routing と Service | ワークロード到達性 | デプロイ済み VM が対象 Endpoint に到達できるか |
| Firewall Policy | 許可通信 | 必要な通信が許可され、不要な通信が拒否されるか |

### Policy と運用所有者

Policy は申請動作を制限できますが、適用範囲と優先順位を理解する必要があります。Project 固有の規則は Project の申請可能項目を狭める場合があります。Organization 全体の規則はより広い範囲に適用されることがあります。本番アクセスを有効にする前に、意図した結果を記録し、許可と拒否の両方を試します。承認済み Network を使った申請が成功し、禁止 Network は選択肢から除外されるか申請が拒否されることを確認します。User、Project、Network 選択、結果を記録します。

Organization Administration も Provider 依存関係をなくすものではありません。Region に必要な Network Service がなければ、Organization Administrator は共有インフラを変更するのではなく、Provider に対応を依頼します。IP 割り当て失敗、Routing 障害、DNS 問題、Policy 問い合わせの担当者を定めます。責任の明確化により障害対応が速くなり、回避策として過剰な権限を付与せずに済みます。

## 実務での進め方

新しい Organization には決済アプリケーションチームと開発チームがあります。Provider は本番 Network と Sandbox Network を提供しています。Organization Administrator は次の順でテナントを準備します。

1. 委任された Organization Administrator アカウントでサインインします。Organization Portal に表示される Organization、Region 割り当て、Quota を確認します。
2. Provider の引き継ぎ資料を確認します。本番と Sandbox Network の ID、用途、Provider のサポート連絡先を記録します。
3. 所有者を明示して `payments-prod` と `app-dev` の Project を作ります。運用者に分かる名称を使いますが、名称を Access Control とみなしません。
4. 決済サービス所有者と運用担当者を `payments-prod` に追加します。開発者は `app-dev` に追加します。便宜上すべての User を両 Project に追加しないでください。
5. 利用可能な Project と Policy 制御を使い、本番 Network は決済 Project だけの選択肢として構成します。開発 Project には Sandbox Network を構成します。
6. Organization と Project の Policy を確認します。開発 Consumer が本番 Network を選択できる規則になっていないことを確認します。
7. 各チームのテストアカウントで Catalog を確認し、代表的な申請を行います。Project、Network Attachment、IP 構成、DNS、到達性を検証します。
8. 拒否ケースも確認します。開発 User が本番 Network を申請または接続できてはいけません。選択肢が残る場合、Membership、Network Entitlement、Policy 範囲を調べます。
9. 結果と Provider へのエスカレーション経路を Service Runbook に記録します。本番リリース前にアプリケーション所有者がサービスの状態を確認します。

たとえば開発 VM の起動後、チームは Network Adapter と割り当て Address を確認します。想定する内部サービス名を名前解決し、文書化した Sandbox 依存先だけに接続を試します。別の決済テストでは依存サービスへの Route を確認します。開発 VM から制限対象の本番 Endpoint を名前解決または接続できる場合、Entitlement または Firewall の欠陥として扱い、オンボーディングを止めます。Network 名を変更したり Catalog 説明を隠したりするだけでは解決しません。

受け入れ記録に表示対象と対象外のネットワークを明記します。プロジェクトメンバーのロールでテストします。組織管理者には追加の選択肢が表示される場合があり、その画面だけでは申請者が何を選べるかを判断できません。

:::predict 新しい Project では Sandbox Network が見えますが Production は見えません。Ticket が求めているのは Sandbox Access だけです。選択肢を揃えるため Production も公開すべきですか？
いいえ。現在の Project View は申請内容に合っています。境界を維持し、Sandbox Deployment Path を検証します。
:::

:::warning よくある落とし穴
- Organization Administrator を Provider Administrator と同じ権限とみなす。委任タスクを Organization 範囲に限定します。
- Project 名で分離できると思う。Membership、Policy、Network Entitlement を検証します。
- Network が表示されるだけで Routing が正しいと思う。デプロイ後の Address、DNS、到達性を試します。
- すべての User にすべての Project を許可する。アプリケーションの責任に合わせて Membership を設定します。
- Provider Service 不足を広範な権限付与で解決する。Provider に依頼し、Role の境界を維持します。
- デプロイ成功だけを試す。禁止された User が制限 Network を選択または利用できないことも確認します。
:::

:::exam-lens 試験のポイント
- Organization Administrator に委任される責任を説明します。
- Organization Membership、Project Membership、Network Entitlement、Routing、Firewall Policy を区別します。
- Project 要件と Provider の提供状況に応じて Network を選びます。
- Consumer 登録前に許可操作と拒否操作の両方を検証します。
:::

## まとめ

- Provider Administrator は共有インフラを準備し、Organization Administrator は委任されたテナント範囲を構成します。
- Project はアプリケーションの所有権を整理しますが、それだけでは Network 分離を作りません。
- Network の表示、接続、Routing、許可通信を個別に検証します。
- 代表的な User とワークロードを使い、拒否ケースも試します。
- Provider 依存関係とエスカレーション担当を記録します。
