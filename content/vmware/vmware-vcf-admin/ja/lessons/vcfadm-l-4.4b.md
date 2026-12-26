---
id: vcfadm-l-4.4b
exam: vmware-vcf-admin
exam_version: 2V0-17.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-admin-4.4
title: Region とテナント割り当てを計画する
summary: Provider Region、Organization Quota、Project を使ってサービス容量とテナント所有権を設計します。
scenario: A provider must onboard two tenants with different capacity and network needs.
sources:
- url: https://blogs.vmware.com/cloud-foundation/2025/11/07/vmware-cloud-foundation-automation-all-apps-organization-configurations/
  title: 'VMware Cloud Foundation Automation: All Apps Organization Configurations'
  checked: 2026-12-18
  expect:
  - region quota has been allocated
  - networking plumbing is in place
  - org admin
- url: https://blogs.vmware.com/cloud-foundation/2025/06/17/unified-cloud-consumption-experience-with-vcf-9-0/
  title: 'Private Cloud Redefined: Deliver a Unified Cloud Consumption Experience with VMware Cloud Foundation 9.0'
  checked: 2026-12-18
  expect:
  - the org admin can track
  - organization portal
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
サービスプロバイダーが、VCF Automation の共有環境に Finance と Engineering を追加します。Finance は決済サービス向けに予測可能な容量と厳密な可視性境界を必要としています。Engineering は開発中に増減できる Sandbox を必要としています。両グループは承認済み Network Service を使いますが、プラットフォームチームは共通の運用モデルを維持したいと考えています。Provider Administrator は Project を作成する前に、Region とテナント割り当てでサービスをどう表現するか決めます。
:::

## 知っておくべきこと

### Provider 境界としての Region

Region は、Consumer に提供できる Provider 容量とサービスをまとめます。アプリケーションに付ける単なるラベルではありません。Provider は Region モデルを使い、定義したインフラと Network の選択肢を Organization に提供します。Organization のオンボーディング時に、Provider は対象 Region と Quota を割り当てます。これにより、テナントに上限付きのリソースを提供しながら、共有インフラの管理権限は Provider が保持できます。

Region の設計は実際の運用を反映すべきです。2つのサイトで容量、Network 到達性、メンテナンス時間、利用できるサービスが異なる場合、それらを同一の Region のように見せると配置判断が混乱し、障害対応が難しくなります。Provider は Region が提供する内容、サポートチーム、Consumer が知るべき制限を文書化します。`east-prod` のような名前が有効なのは、実際のサービス上の違いを表す場合です。

### テナントと Project の範囲

Organization はテナントの管理と可視性の境界です。Organization Administrator は委任された構成を管理し、Organization の操作画面で Project、User、Policy、リソース使用量を確認できます。Project は Organization 内の作業をアプリケーションやチームの単位に分けます。Region や Organization の境界を置き換えるものではありません。

Quota は容量の割り当てまたは上限です。Organization が意図した量を超えてリソースを使わないようにします。しかし、個別の申請を許可するか、承認が必要か、どの Network を使えるかは、それだけでは決まりません。これらには Policy と Project の構成を使います。容量不足と認可の問題を混同しないよう、各制御を分けてモデル化してください。

| 構成要素 | 範囲 | 例となる判断 |
|---|---|---|
| Region | Provider の供給 | どの容量とサービスを提供するか |
| Organization | テナント | どの管理者と User が利用を所有するか |
| Project | チームまたはアプリケーション | 関連リソースを誰が管理するか |
| Quota | リソース容量 | テナントがどれだけ利用できるか |
| Policy | 申請条件 | どのサイズ、Network、承認が適用されるか |

### 割り当てとガバナンス

割り当ては、利用可能な容量とサービスの約束を把握するところから始まります。Provider は Quota を割り当てる前に、現在の利用量、運用予備、予想される成長を考慮します。Organization Administrator は、Quota が構成済みサービスで強制上限なのか計画値なのかを理解する必要があります。画面のラベルだけで動作を推測しないでください。製品構成を確認し、安全な Project で境界に近い申請を試します。

テナント分離には ID と Network の構成も関係します。Organization Administrator を適切に割り当て、Project のメンバー範囲を限定し、承認済み Network だけを公開します。Quota は通信を分離しません。Project は Routing を作りません。Provider とテナント管理者はこれらの層を連携し、容量枯渇による申請失敗と Network 権限不足による申請失敗を、それぞれ誰が扱うか定めます。

## 実務での進め方

オンボーディング対象の Provider には、2つの Cluster と定義済み Network 群を含む Region が1つあります。Finance には本番用の保守的な割り当てを行います。Engineering には定期レビューを条件として、Sandbox 用の小さな初期割り当てを行います。

1. 利用可能な Compute、Memory、Storage、Network Service を調べます。既存のコミットメントと運用予備を記録します。
2. Region が提供する内容と、共有サービスの障害を担当する Provider チームを定義します。
3. 必要な管理と可視性の境界に基づき、各テナント Organization を作成または選択します。
4. Organization Administrator を割り当て、そのアカウントに委任対象の Organization だけが見えることを確認します。
5. 承認済み需要に基づいて Quota を割り当てます。レビュー日と変更依頼の担当者を記録します。
6. 決済アプリケーションと Engineering Sandbox 用の Project を作成します。User は担当する Project のみに追加します。
7. 関連する Network と申請 Policy を構成します。文書化された要件がない限り、Sandbox から本番 Network を利用できないようにします。
8. 通常の申請、計画 Quota を超える申請、未承認 Network を選択する試行をテストします。実際の動作と利用者に表示されるメッセージを確認します。
9. 各テナント管理者と Organization レベルの使用量を確認します。テナントに共有インフラ権限を与えず、Provider の変更手順で割り当てを調整します。

この構成により、Provider には一貫した供給境界ができ、各 Organization には明確な割り当てができます。すべてのアプリケーションに個別の Provider Region を作らなくても、異なる Project Policy でワークロードの要件を表現できます。

### 割り当て確認の実例

運用レビューの結果、既存コミットメントと Provider の予備を差し引いた後、テナントに割り当て可能な Memory 容量が180単位あるとします。Finance には70単位、Engineering には35単位の需要予測が承認されています。これらの値は説明用の計画値であり、製品の既定値ではありません。Provider は割り当てと予備を明示して記録します。

```text
reserve_after_existing_commitments = 180
finance_allocation = 70
engineering_allocation = 35
unallocated_for_growth = 75
```

残りの75単位を、追跡されない約束に変えてはいけません。次回の計画サイクルで見直す未割り当ての成長枠として記録します。Finance と Engineering には承認済み割り当てに基づく Organization Quota を設定します。Finance 内では、本番 Project とテスト Project に異なる Policy を適用できます。両方が同じ Finance Organization に属していても、テスト Project に本番 Network の権限を引き継がせるべきではありません。

次に、非本番 Project で境界を試します。承認済みのサイズと Network を指定した申請は進み、利用できないサイズを指定した申請には想定した Policy または容量の応答が返る必要があります。Engineering の User から Finance の本番 Network が見えず、選択できないことも確認します。変更チケットには結果、User ID、申請内容を記録します。設計どおりに動かない場合、テナント User に Provider Administrator 権限を付与して解決しようとせず、Quota、Policy、Entitlement を修正してから Consumer をオンボードします。

割り当てと使用量は別の列で管理します。残りのクォータは使用可能な量を示します。選択できるネットワークは、プロバイダーと組織が対象プロジェクトに公開したリソースを反映します。別のプロジェクトの設定をコピーする前に、テナント間の境界を確認します。

:::predict Tenant North には Quota の残りがありますが、Project で必要な Network を選べません。Tenant South では選択できます。North の Quota を増やすべきですか？
いいえ。直近の不足は Network の利用可否または Project への公開範囲です。Allocation を変える前に Provider の準備状況と North の Project 設定を確認します。
:::

:::warning よくある落とし穴
- Project ごとに Region を作る。Region は Provider の供給を示し、Project はテナントの作業を整理します。
- Quota をセキュリティ制御と扱う。Quota は容量を管理し、ID、Network、Policy の制御を置き換えません。
- 利用可能容量をすべて割り当てる。運用予備を残し、既存のコミットメントを考慮します。
- テナント管理者が Provider 割り当てを変更できると思い込む。Provider 側の変更手順を定義します。
- サービスとサポート担当を説明せず Region を公開する。Consumer が申請可能な内容と障害連絡先を把握できるようにします。
- Project 名だけで分離できると思う。メンバー、Policy、Network Entitlement を検証します。
:::

:::exam-lens 試験のポイント
- Region、Organization、Project の範囲の違いを説明します。
- Quota は認可ではなく容量割り当てに関係すると理解します。
- オンボーディング中の Provider とテナントの責任を特定します。
- Network と ID の制御が意図したテナント境界に合うことを検証します。
:::

## まとめ

- Region はテナントに提供する Provider 容量とサービスを表します。
- Organization はテナント管理と可視性の境界を確立します。
- Project は Organization 内の作業を整理します。
- Quota は容量を制御し、Policy と Entitlement は申請条件を制御します。
- Consumer のオンボーディング前に、実際のアクセスと境界動作を試します。
