---
id: vcfadm-l-4.4c
exam: vmware-vcf-admin
exam_version: 2V0-17.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-admin-4.4
title: Provider Network と共有 Content を準備する
summary: Organization Catalog の公開前に、Provider Network Service と再利用可能な Image を整えます。
scenario: A provider is onboarding application teams and needs consistent images and network options across its service regions.
sources:
- url: https://blogs.vmware.com/cloud-foundation/2025/06/17/unified-cloud-consumption-experience-with-vcf-9-0/
  title: 'Private Cloud Redefined: Deliver a Unified Cloud Consumption Experience with VMware Cloud Foundation 9.0'
  checked: 2026-12-18
  expect:
  - content libraries
  - allocate it to one or more organizations
  - content hub
- url: https://blogs.vmware.com/cloud-foundation/2025/07/02/vmware-virtual-private-cloud/
  title: 'VMware Virtual Private Cloud in VMware Cloud Foundation 9.0: A New Era of Private Cloud Networking'
  checked: 2026-12-18
  expect:
  - source nat (snat) for outbound access from private networks
  - virtual private cloud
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
Provider は Finance と Engineering をセルフサービス型のプライベートクラウドに追加します。両グループは承認済み VM Image を必要としますが、Finance のワークロードは制御された本番 Network を使い、Engineering は Sandbox Network を使います。基盤となる VCF Network はプラットフォームチームが運用しています。管理者は Automation でどの Network を公開するか、また vCenter ごとに一貫性のない Image Copy を作らずに信頼できる Content をどう配布するか判断します。
:::

## 知っておくべきこと

### Provider Network はサービスの依存要素

Provider は Organization が利用できるインフラと Network Service を準備します。Network の選択肢を公開する前に、対象 Region に必要な接続性とセキュリティ動作があることを確認します。Catalog に Network を表示することは、デプロイされたリソースがその Network に接続し、意図した Policy の範囲で動作するというサービス上の約束です。名前を登録するだけでは Routing、Address 割り当て、DNS、Firewall Access は提供されません。

VCF 9 は統合 Network Framework を導入し、VCF Automation などから Virtual Private Cloud (VPC) を利用できるようにします。VPC はワークロード用の論理 Network 構成を提供します。Provider は引き続き Underlay と接続を設計し、利用可能な Network Service を定義し、Route と Security Control が Consumer に与える影響を理解する必要があります。NAT と Firewall Policy は目的が異なります。Source NAT は外向き通信の送信元 Address を変換できます。Firewall Policy は通信を許可するか制御します。変換だけでは通信は認可されません。

Provider と Organization の責任も明確にします。Provider Administrator は共有 Network Service を準備し、どの Region に提供するか決めます。Organization Administrator は委任範囲内でテナントが使える Network を構成します。Project User には、ワークロードに適し Policy で承認された Network のみを提示します。Sandbox から本番 Network を選択できる場合、Network 名が分離を保証すると考えず、Entitlement と Policy を調査します。

### 共有 Content と Content Hub

VM Image と他の Content は一貫性とリスクに影響します。中央管理された Image は既知の OS Baseline を提供できますが、管理されない Template 群は構成の差異を生みます。VCF Automation は vCenter 間の Content Library を検出して同期し、管理者が Library を作成して Organization に割り当てる機能を備えます。Content Hub は Library、VM Image、Blueprint、Orchestrator Workflow などの Content を管理する中央の場所です。

Content の共有には所有権とライフサイクルのルールが必要です。Provider チームは Baseline Image を厳選し、更新承認者を記録し、必要な Organization に承認済み Library を割り当てます。Organization または事業部門の管理者は、自分の責任範囲で Content を管理、公開できます。Consumer には用途とサポートが明確な選択肢を提示し、すべてのインフラ Artifact への無制限アクセスを与えないでください。

| サービス要素 | Provider の責任 | Consumer が得る結果 |
|---|---|---|
| Network Service | 接続性、Service、Policy の検証 | ワークロードに合う Network |
| Content Library | 承認済み Content の選定と割り当て | 認可された範囲で一貫した Image |
| VM Image | 所有者、Source、更新手順の定義 | 既知の状態からデプロイを開始 |
| Content Hub | 共有 Catalog Object の管理 | Content を一貫して検索、公開 |

### 変更管理と検証

Network と Content の変更は多くの Project に影響する可能性があります。新しい Image は Driver、Agent、Package Version、Security Posture を変えます。Network の変更は Address 割り当て、Routing、DNS 到達性、許可通信を変える可能性があります。どちらも管理対象サービスの変更として扱います。Source、所有者、対象テナント、検証結果、廃止手順を記録します。Content や Network Entitlement を変更した後、代表的なデプロイで確認します。

共有 Library を使うからといって、すべての Organization が全 Image を必要とするわけではありません。割り当ては意図的に決めます。同様に、Region に Network が構成されていても、すべての Project がその Network を使うべきとは限りません。Provider が利用可能なサービスを定義し、テナント Policy がアプリケーションチーム向けの適切な選択肢を絞り込みます。

## 実務での進め方

変更依頼では、Finance に強化済み Linux Image、Engineering に汎用 Image を公開します。Finance は本番 VPC を使い、Engineering は Sandbox Network に限定します。管理者は段階的に公開します。

1. 各 Organization に提供する VCF Automation Region を確認し、Provider Network 担当者と Network Service を検証します。
2. VPC または Network ID、Address と Routing の依存関係、DNS 動作、関連 Security Policy を記録します。ワークロードが承認済み依存先だけに接続できることを確認します。
3. Image の Source、OS Baseline、更新担当、検証状態を確認します。不明な Library の Image を本番 Catalog に複製しないでください。
4. 対応する VCF Automation Content 管理 Workflow で Content Library を追加または検出します。強化済み Image Library は Finance に、汎用 Image Library は Engineering に割り当てます。
5. 用途、適用する Project、所有者、ライフサイクルが分かる説明を付けて Catalog Item を公開します。
6. Organization と Project の Network 選択肢を構成し、Finance Project には本番 Network、Engineering には Sandbox Network のみを許可します。
7. Finance User と Engineering User でデプロイを試します。Image、Network Attachment、IP 構成、DNS、アプリケーション到達性を確認します。
8. Engineering User が Finance の本番 Network を選べないこと、Finance のデプロイが Sandbox 専用 Policy を受けないことを確認します。
9. 検証記録と Library 更新手順を残します。Image 変更の審査方法と、廃止 Image を Catalog から削除する方法を定義します。

外部向け通信でプライベートワークロードに想定した変換後 Address を使う場合、Provider は Source NAT を必要とすることがあります。その場合も、適切な Firewall Rule を追加し、宛先までの経路を検証します。NAT Rule が成功しても通信許可が確認できたことにはなりません。Catalog に Network が見えても、必要な Service が機能する証明にはなりません。

利用開始時の受け入れテストを二つに分けます。対象プロジェクトの利用者が承認済みのイメージバージョンを選べるか確認します。次に、同じ利用者が展開先として許可されたネットワークを選べるかを調べます。結果を分けて記録すれば、プロバイダー側のどの依存先に問題があるかを特定できます。

:::predict Library に承認済み Image がありますが、新しい Organization から見えません。Project には Network の選択肢が表示されています。最初に何を確認しますか？
Library Content がその Organization に割り当てられ、公開されているか確認します。観測された事象は Project Network の障害を示していません。
:::

```oca-lab
{
  "id": "vcfadm-l-4-4c-provider-ready",
  "type": "branch",
  "title": "Provider のオンボーディング準備",
  "prompt": "記録されたケースの根拠を使い、次に行う管理操作を選択してください。",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "承認済み Image は Content Library にありますが、新しい Organization から見えません。その Project には意図した Network の選択肢がすでに表示されています。管理者は何を行うべきですか？",
      "choices": [
        {
          "label": "Project Network を変更する前に、Library Content の Organization への割り当てと公開状態を確認する。",
          "verdict": "best",
          "next": "second",
          "outcome": "不足しているコンテンツの利用権限を確認できます。",
          "explain": "根拠が示しているのは Content の可視性です。Network の公開範囲を広げても Library の割り当て問題は解決しません。"
        },
        {
          "label": "Image を見えるようにするため、すべての Provider Network を Organization に公開する。",
          "verdict": "avoid",
          "outcome": "イメージが公開されないまま追加のネットワークが表示されます。",
          "explain": "ライブラリの公開とネットワークの提供は別々に決めます。"
        }
      ]
    },
    "second": {
      "prompt": "新しい根拠：Organization から Image が見えるようになりましたが、Project に承認済み Network の選択肢がないため、Deployment Request はまだ失敗します。次に何をするのが適切ですか？",
      "choices": [
        {
          "label": "Provider Network の準備状態と、その Organization への Project 公開範囲を確認し、承認済みの選択肢をテストする。",
          "verdict": "best",
          "outcome": "対象ネットワークを含めて展開をテストできます。",
          "explain": "可視性の問題は解決しました。新しい失敗は Image の完全性ではなく、Network の利用資格に関係します。"
        },
        {
          "label": "Deployment の失敗は Image の破損を示すため、Image を置き換える。",
          "verdict": "avoid",
          "outcome": "正常なイメージを誤って交換しかねません。",
          "explain": "イメージは表示されるようになりました。残るネットワーク要件は個別に検証します。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- Catalog の Network 名だけで接続性や分離が成立すると考える。実際の Network Service、Policy、経路を確認します。
- NAT を Firewall の許可 Rule と考える。Address 変換と通信認可は別の機能です。
- すべての Organization にすべての Content Library を見せる。テナント要件に基づいて割り当てます。
- 所有者や更新手順のない Image を公開する。Baseline、レビュー担当、廃止手順を記録します。
- 共有 Image を更新しても代表的ワークロードをテストしない。Boot、Network、DNS、アプリケーション動作を確認します。
- 正本を決めずに Library を複製する。Content 管理と同期の方法を定義します。
:::

:::exam-lens 試験のポイント
- Organization に提供する Network Service の準備における Provider の役割を説明します。
- Routing、NAT、Firewall Policy の役割を区別します。
- 管理された Content 配布における Library と Content Hub の用途を説明します。
- テナントと Project の範囲に合う Network と Image を選びます。
:::

## まとめ

- Provider Network はテナント Network が依存するサービスを提供します。
- Catalog の選択肢は Routing、IP 構成、DNS、Security Policy の代わりにはなりません。
- Content Library と Content Hub は再利用可能な Image と自動化 Content の管理、配布を支援します。
- 適切な Organization と Project にのみ Content と Network を割り当てます。
- 実際にデプロイを試し、所有者、更新、廃止手順を記録します。
