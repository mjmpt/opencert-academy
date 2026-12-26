---
id: vcfadm-l-4.4a
exam: vmware-vcf-admin
exam_version: 2V0-17.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-admin-4.4
title: VCF Automation の提供モデルを選択する
summary: Provider、Organization、Consumer の責任を VCF Automation のサービスモデルに対応付けます。
scenario: An infrastructure team is replacing email-based VM requests with governed self-service across two business units.
sources:
- url: https://blogs.vmware.com/cloud-foundation/2025/06/17/unified-cloud-consumption-experience-with-vcf-9-0/
  title: 'Private Cloud Redefined: Deliver a Unified Cloud Consumption Experience with VMware Cloud Foundation 9.0'
  checked: 2026-12-18
  expect:
  - the org admin can track
  - content hub is used to manage content
  - policy as code
- url: https://blogs.vmware.com/cloud-foundation/2025/11/07/vmware-cloud-foundation-automation-all-apps-organization-configurations/
  title: 'VMware Cloud Foundation Automation: All Apps Organization Configurations'
  checked: 2026-12-18
  expect:
  - region quota has been allocated
  - networking plumbing is in place
  - org admin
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
インフラチームは、メールによる仮想マシン申請を、2つの事業部門向けのガバナンス付きセルフサービスに置き換えます。各部門には個別のカタログ、異なるネットワークアクセス、明確な月次リソース上限が必要です。プラットフォームチームは物理環境を所有していますが、通常のデプロイを毎回承認したくありません。変更チケットでは、管理者に自動化モデルを選び、各レイヤーの構成担当者を明確にするよう求めています。

設計を成功させるには、Provider の制御を維持しながら、Consumer が迅速に作業できる必要があります。Provider Portal、Organization、Region、Project、Consumer Catalog を関連する境界として理解します。また、この環境で自動化が意味するものを定めます。ポータルを追加すると手動手順の窓口は便利になりますが、有用なプライベートクラウドでは申請がリソース割り当て、ポリシー、ライフサイクル操作、運用状況につながります。
:::

## 知っておくべきこと

### Provider と Consumer の責任

VCF Automation は Provider モデルと Consumer モデルを支援します。Provider Administrator はプラットフォームを準備します。インフラを接続し、Region を確立し、容量を割り当て、Organization が使用するネットワークと ID の基盤を定義します。Organization Administrator は Provider が割り当てた範囲内で、自組織の Project、ユーザー、コンテンツ、ポリシーを構成します。Project User はセルフサービスを通じて承認済みサービスを利用します。

この委任は重要です。Provider は共有インフラと提供容量を管理し続けます。Organization Administrator は Provider 環境全体を無制限に操作せず、割り当てられた容量内でチームの利用方法を整えられます。適切な引き継ぎでは、Organization、Region、Quota、Network、サポート担当を明示します。ログインを作って、依存関係を管理者に探させるだけでは不十分です。

### サービス階層と分離

Region は Provider が定義し、Organization に提供するリソースプールとサービス境界です。Organization はユーザー、Project、Policy、リソース可視性をまとめるテナント境界です。Project は Organization 内の作業単位で、所有権とアクセスルールをさらに細分化できます。Consumer は、これらの境界内で Catalog または対応するインターフェースからリソースを要求します。

それぞれが答える問いは異なります。Region は容量とサービスの供給元を示します。Organization は一連の利用リソースを所有するテナントを示します。Project は Organization 内で作業をどう分けるかを示します。Role はユーザーが実行できる操作を示します。Quota はリソースの上限を設定し、Policy は配置、サイズ、承認、ライフサイクル動作を制限できます。1つの構成要素で別の構成要素を代用しないでください。Project を2つ作成しても、それだけで Provider Region が2つになったり、強いテナント境界が確立されたりするわけではありません。

### 自動化コンポーネント

VCF Automation は Provider と Organization の操作画面を通してサービスを提供します。Provider はインフラとサービスの可用性を構成します。Organization Administrator は Project、Policy、Network、Content を準備します。Catalog は Consumer が承認済みのサービスを選ぶ窓口です。Content Hub は Image、Library、Blueprint、Workflow などの再利用可能な項目を管理します。Policy as Code は、対応するガバナンスルールを YAML として表現し、レビューや再現を容易にします。

自動化では Catalog 申請を Day-2 操作や外部システムに接続できます。Event Subscription はライフサイクルイベントに応答し、Action や Workflow を呼び出します。Orchestrator Workflow は定義済みのタスク列を処理します。外部連携は、申請に記録、承認、デプロイ後の登録が必要な場合に別システムを呼び出せます。これらの機能はサービスを拡張しますが、ID 制御、ネットワーク設計、運用責任の代わりにはなりません。

| 要素 | 主に答える問い | 一般的な担当者 |
|---|---|---|
| Region | どの Provider 容量とサービスを提供するか | Provider Administrator |
| Organization | どのテナントがユーザーと利用を所有するか | Provider と Organization Administrator |
| Project | どのチームやアプリケーションがリソースをまとめるか | Organization Administrator |
| Policy | どの条件で申請を許可するか | スコープに応じた Organization または Provider の担当者 |
| Catalog Item | Consumer が何を申請できるか | Content Owner と Organization Administrator |

### 運用モデルを選ぶ

集中管理モデルでは、Catalog と Policy の多くを Provider チームが担当します。サービスデスクが1つの小規模環境には適しますが、Provider 担当者をボトルネックにする可能性があります。委任モデルでは、Organization Administrator が自組織の Project と承認済み Content を管理します。自律性は高まりますが、Role 割り当てと引き継ぎの明確化が必要です。複数 Region や Organization をまとめる連合運用では、それぞれの境界を越える障害を誰が扱うかも決めます。

適切なモデルは組織の運用責任に沿います。事業部門が自分のユーザーと Policy をサポートできるなら、委任が適する場合があります。Provider が各 Network と Image を制御する必要があるなら、集中管理が安全なことがあります。どちらのモデルでも、Consumer にはサイズ、配置先、ライフサイクルが分かる簡潔な Catalog を提供します。生のインフラオブジェクトを並べて、安全な選択をユーザーに推測させないでください。

## 実務での進め方

Provider チームに Finance と Engineering のオンボーディング依頼が届きます。Finance には厳格な制御が必要なアプリケーション Project、Engineering には Sandbox Project が必要です。チームは Portal を構成する前に判断を記録します。

1. 各 Organization の容量を供給する VCF Automation Region を確認します。Provider が利用できるリソースと Network インベントリも確認します。
2. 個別のテナント管理とリソース可視性が必要なグループには、別々の Organization を定義します。Project 名だけで分離できると思わないでください。
3. 承認済み容量計画に基づいて Region Quota を割り当てます。変更できる Provider Administrator も記録します。
4. 各テナントの Organization Administrator を指定し、委任された Project、ユーザー、Policy の構成に必要な Role だけを付与します。
5. アプリケーションまたはチームの所有権に沿って Project を作成します。Project User を追加し、意図した範囲だけが見えることを確認します。
6. Organization Network を構成し、対応する Network のみを公開します。Consumer にアクセスを渡す前に Routing と Policy を検証します。
7. 承認済み VM Image と Catalog Item を追加します。項目の説明に期待されるサイズ、所有者、ライフサイクル動作を記載します。
8. 必要なガバナンス制御の Policy を作成します。たとえば高コストのサイズに承認を要求し、承認済み Network への配置だけを許可できます。本番以外の Project で許可申請と拒否申請の両方を試します。
9. Consumer に代表的な申請を送信してもらいます。作成されたリソースが正しい Project にあり、意図した Network を使い、適切な Organization Administrator から見えることを確認します。
10. 本番ユーザーに Catalog を公開する前に、Provider へのエスカレーション経路と Organization のサポート責任を記録します。

この手順は、非公式な引き継ぎを確認可能なサービス契約に変えます。Provider はプラットフォーム容量と共有基盤を所有します。Organization Administrator は割り当てられた範囲でテナント構成を担当します。Consumer は組織の運用ルールを反映した申請経路を使います。

ログインした利用者からプロジェクト所属、公開済みカタログ項目まで順に追跡します。両プロジェクトの動作が一致する最後の地点を記録します。申請前の表示の違いと、承認後のプロビジョニング失敗では調査箇所が異なります。

:::predict ある Project User は、別 Project で見える承認済み VM Item を表示できません。Provider は Region の準備完了を確認しています。Provider 全体の Permission を広げるべきですか？
いいえ。該当 User の Organization、Project、Catalog Publication Scope を確認し、必要な範囲に限って修正します。
:::

:::warning よくある落とし穴
- Region を Project と同じものとして扱う。Region は Provider の容量とサービス範囲を示し、Project は Organization 内の利用を整理します。
- 構成を簡単にするため Organization Administrator に Provider レベルのアクセスを付与する。委任作業を完了するために必要な最小の Role を割り当てます。
- Network とライフサイクルの前提を検証せず Image を公開する。代表的なデプロイを先に試します。
- Quota を承認 Policy とみなす。Quota は利用量を制限し、承認 Policy は申請の可否を制御します。
- Catalog をインフラ用語だけで構成する。Consumer が得る結果、所有者、ライフサイクルを説明します。
- エスカレーション経路を決めずに Organization を引き継ぐ。共有インフラ障害とテナント構成の担当チームを記録します。
:::

:::exam-lens 試験のポイント
- Provider、Organization、Project、Policy、Catalog の責任範囲を区別します。
- 組織のサポート体制とガバナンス境界に適した委任モデルを選びます。
- Region と Quota がテナントのリソース利用にどう関係するか説明します。
- Consumer の要求が Catalog、Policy、リソース配置を通過する流れを説明します。
:::

## まとめ

- Provider Administrator は共有容量とサービス基盤を準備します。
- Organization Administrator は Provider の境界内で委任されたテナント構成を管理します。
- Region、Organization、Project はそれぞれ異なる範囲です。
- Catalog、Content Hub、Policy、拡張機能がセルフサービスと統制された運用をつなぎます。
- 本番オンボーディング前にアクセス、配置、Network 動作、Policy 結果、サポート責任を検証します。
