---
id: ccna-l-5.3
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-5.3]
lang: ja
title: "ネットワーク管理のアプローチ: デバイスベース、クラウドベース、コントローラーベース、自動化、Infrastructure as Code"
summary: "1 台ずつ CLI で設定する方法から、クラウド ダッシュボード、コントローラー、自動化、宣言的な Infrastructure as Code まで、ネットワークの管理方法を、ノースバウンドおよびサウスバウンドの API、NETCONF、RESTCONF、YANG とともに扱います。"
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.rfc-editor.org/rfc/rfc6241
    title: "RFC 6241, Network Configuration Protocol (NETCONF) (IETF)"
    checked: 2026-11-25
    expect: ["NETCONF"]
  - url: https://www.rfc-editor.org/rfc/rfc8040
    title: "RFC 8040, RESTCONF Protocol (IETF)"
    checked: 2026-11-25
    expect: ["RESTCONF"]
  - url: https://www.rfc-editor.org/rfc/rfc8199
    title: "RFC 8199, YANG Module Classification (IETF)"
    checked: 2026-11-25
    expect: ["YANG"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 設計審査: 300 店舗へ VLAN を展開し、手作業による CLI 設定のばらつきを防ぐ
ある小売チェーンは 300 店舗を管理しており、各店舗にはルーター 1 台、スイッチ 2 台、アクセス ポイント 3 台があります。現在、エンジニアは変更を行うために各デバイスへ SSH で接続しています。前四半期には、決済端末用の新しい VLAN の展開に 2 週間かかり、2 店舗が漏れ、1 店舗では入力ミスによってレジが午前中ずっと停止しました。IT ディレクターは、次の予算会議の前に、4 つの選択肢を比較するようネットワーク チームに求めています。その 4 つとは、クラウド管理のプラットフォーム、オンプレミスのコントローラー、自動化ツールチェーン、そして設定を Git に保存する Infrastructure as Code です。比較表を作成するのがあなたの仕事です。
:::

## ネットワーク管理方式と API

### 5 つの管理アプローチ

| アプローチ | 仕組み | 長所 | 短所 |
|---|---|---|---|
| **デバイスベース** | 各デバイスの CLI または Web GUI で、1 台ずつ設定する | 完全な制御、追加で動かすものがない | 規模が大きいと遅い、構成のドリフト、人為的ミス |
| **クラウドベース** | デバイスがベンダーのクラウド ダッシュボードに接続する (例: Cisco Meraki) | 展開が速い、ゼロタッチでのプロビジョニング、どこからでも一元的に確認できる | インターネット接続とベンダーに依存する、低レベルの制御が少ない、サブスクリプション費用がかかる |
| **コントローラーベース** | オンプレミスまたはプライベートのコントローラー (例: Cisco Catalyst Center) が、中央のポリシーでデバイスを管理する | 中央集権的なポリシー、アシュアランス、分析、インベントリ | コントローラー自体が、運用と保護を必要とする重要なシステムになる |
| **自動化ベース** | Ansible や Python などのツールやスクリプトが、SSH または API 経由で変更を送る | 再現可能、速い、手作業のミスが減る | スキル、テスト、ソース管理が必要 |
| **Infrastructure as Code (IaC)** | あるべき状態はバージョン管理されたファイルに置かれ、パイプラインがそれを適用する | ピア レビュー、履歴、ロールバック、一貫性 | プロセスの変更が必要。レビューを省くと、悪い変更が急速に広がる |

これらのアプローチは組み合わせて使えます。チームは、コントローラーを使い、コントローラーの API を通じて IaC パイプラインから操作することもできます。

### コントローラーのアーキテクチャ

コントローラーは、人とデバイスの間に位置します。

- **ノースバウンド API** により、アプリケーション、スクリプト、ダッシュボードがコントローラーと通信できます。通常は HTTPS 上の REST API です。
- **サウスバウンド API** により、コントローラーがデバイスと通信できます。NETCONF、RESTCONF、SSH の CLI、SNMP などのプロトコルを使います。

コントローラーは、「すべての店舗で決済用 VLAN を使う」といったポリシーを、デバイスの設定に変換し、その結果を確認します。

### モデル駆動のプログラマビリティ

従来の自動化は CLI のテキストを送り、CLI の出力を解析します。そのため、出力形式が変わると壊れてしまいます。モデル駆動のインターフェイスは、**YANG** モデルで記述された **構造化データ** をやり取りします。

| プロトコル | 転送 | エンコード | 補足 |
|---|---|---|---|
| **NETCONF** | SSH | XML | get-config や edit-config などの操作。対応するプラットフォームでは、候補の設定と検証をサポートする |
| **RESTCONF** | HTTPS | JSON または XML | REST スタイル。YANG で定義されたリソースに対して GET、POST、PUT、PATCH、DELETE を使う |

**YANG** はデータ モデリング言語です。たとえば YANG モデルは、インターフェイスの設定に何が含まれ、どの値が有効かを記述します。ベンダーはネイティブ モデルを公開し、標準化団体は共通モデルを公開します。

### 手続き型と宣言型

- **手続き型**: 手順を並べて指定します。「VLAN 40 を作成し、名前を付け、トランクに追加する」。
- **宣言型**: 最終的な状態を記述します。「PAY という名前の VLAN 40 が存在し、アップリンクで許可されている」。ツールが手順を導き出し、状態がすでに一致していれば何も変更しません。

IaC は通常、宣言型で **冪等** です。同じファイルを 2 回適用しても、結果は同じになります。

### Infrastructure as Code のワークフロー

1. あるべき状態は Git リポジトリに置かれます。たとえば拠点ごとの YAML ファイルです。
2. 変更はプル リクエストとして提案されます。
3. 自動チェックが構文とポリシーを検証し、同僚がレビューします。
4. 承認後、パイプラインが変更を適用します。多くの場合、まずテスト用の拠点に適用します。
5. リポジトリの履歴により、誰が何をいつ変更したかがわかります。リバートすると、変更を元に戻せます。

### 構成のドリフト

ドリフトとは、デバイスがどう設定されるべきかと、実際の状態との間に生じる、徐々に広がるずれのことです。たとえば、エンジニアが障害中にスイッチを手作業で直し、その記録を忘れることがあります。また、展開の際に 1 店舗が飛ばされることもあります。デバイスベースの管理では、デバイスを標準と比較する仕組みがないため、ドリフトが起きやすくなります。コントローラー、自動化ツール、IaC パイプラインは、いずれも実行中の設定とあるべき状態を比較し、差異を報告したり修正したりできます。定期的なドリフト レポートは、見えないずれを、次の障害を引き起こす前にチケットに変えます。

## controller と model-driven interface の流れ

### IOS XE でプログラマブル インターフェイスを有効にする



`netconf-yang` は NETCONF エージェントを起動します。`restconf` と HTTPS サーバーは RESTCONF を有効にします。アクセスには、ローカル アカウントまたは AAA を通じて、適切な権限を持つユーザーが引き続き必要です。

### RESTCONF の読み取り



応答は JSON で、インターフェイスの名前、説明、有効状態が含まれます。スクリプトは CLI のテキストを解析せずに、そのまま利用できます。

### ディレクターのための比較



チームは、ゼロタッチの店舗展開とアシュアランスのために中央のプラットフォーム (クラウドまたはコントローラー) を推奨します。その上に IaC を載せ、すべての変更がレビューを通り、履歴が残るようにします。トラブルシューティングには、デバイスの CLI を引き続き使います。決済用 VLAN の展開は、1 つのレビュー済みの変更となり、1 回のメンテナンス時間帯ですべての店舗に適用されます。

:::predict controller は「全 300 店舗に Payment VLAN 40 を作る」という意図を、どのように各 device の設定へ反映しますか？
Northbound REST API で controller に宣言的な意図を渡します。controller は管理対象と現在の状態を、目標状態と比較して差分を把握し、Southbound NETCONF/RESTCONF を使って YANG model に沿う構造化データを device に送ります。同じ設定を再適用しても不要な変更が起きないことを確認します。
:::

:::warning Network management model の選択
- device-based CLI は細かい直接制御に向きますが、大規模展開で手作業 drift が増えます。
- controller/cloud は policy と inventory を集約しますが、API role、scope、controller reachability、rollback を設計します。
- NETCONF/RESTCONF は device-facing southbound interface です。Northbound API は application/controller 間の interface です。
- IaC は desired state を version control と review に置き、secret を repository に含めません。
:::

:::exam-lens CCNA 200-301 v2.0 objective 5.3 network management
- device-based、cloud-based、controller-based、automation、IaC model を比較します。
- northbound/southbound API、NETCONF、RESTCONF、YANG の役割を説明します。
- structured JSON/YAML/XML data と declarative/idempotent rollout を見分けます。
:::

## controller architecture と structured data の例

```oca-walkthrough
{
  "id": "ccna-l-5-3-controller-flow",
  "mode": "flow",
  "title": "controller API: Northbound REST、Southbound NETCONF/RESTCONF、YANG",
  "caption": "Git IaC/application intent が Northbound API から controller へ入り、structured data として Southbound protocol で IOS XE fleet へ配信されます。",
  "trademark": "Original OpenCert Academy instructional diagram based on IETF RFC 6241 (NETCONF), RFC 8040 (RESTCONF), and RFC 8199 (YANG). Cisco and CCNA are registered trademarks of Cisco Systems, Inc.",
  "nodes": [
    {
      "id": "iac",
      "label": "Git IaC / application",
      "sub": "宣言型 YAML と PR review"
    },
    {
      "id": "nbi",
      "label": "Northbound API",
      "sub": "HTTPS 上の REST/JSON"
    },
    {
      "id": "ctrl",
      "label": "SDN controller",
      "sub": "policy、inventory、assurance"
    },
    {
      "id": "sbi",
      "label": "Southbound API",
      "sub": "NETCONF (SSH) / RESTCONF (HTTPS)"
    },
    {
      "id": "dev",
      "label": "IOS XE fleet",
      "sub": "YANG model の structured config"
    }
  ],
  "edges": [
    {
      "from": "iac",
      "to": "nbi"
    },
    {
      "from": "nbi",
      "to": "ctrl"
    },
    {
      "from": "ctrl",
      "to": "sbi"
    },
    {
      "from": "sbi",
      "to": "dev"
    }
  ],
  "steps": [
    {
      "active": [
        "iac",
        "nbi"
      ],
      "label": "Step 1: app と IaC pipeline が Northbound API で controller に接続",
      "note": "Git の peer review 後、CI/CD pipeline は「Payment VLAN 40 を全 300 店舗に配置」のような declarative intent を Northbound REST/HTTPS API に送ります。"
    },
    {
      "active": [
        "ctrl"
      ],
      "label": "Step 2: controller が intent を device state と照合",
      "note": "controller は desired state と live inventory を比較し、手作業変更による configuration drift を見つけます。"
    },
    {
      "active": [
        "ctrl",
        "sbi"
      ],
      "label": "Step 3: controller が Southbound protocol で structured data を送信",
      "note": "Southbound API は network device 側を向きます。NETCONF (RFC 6241、SSH TCP 830、XML) または RESTCONF (RFC 8040、HTTPS TCP 443、JSON/XML) で設定し、壊れやすい CLI screen scraping を置き換えます。"
    },
    {
      "active": [
        "dev"
      ],
      "label": "Step 4: IOS XE が YANG model で検証し idempotent に適用",
      "note": "YANG (RFC 8199) は interface、VLAN、route の structured schema を定めます。desired state に達した後で同じ intent を再送しても不要な変更はありません。"
    }
  ]
}
```

```text
Router(config)# netconf-yang
Router(config)# restconf
Router(config)# ip http secure-server
```

```text
GET https://10.10.1.1/restconf/data/ietf-interfaces:interfaces/interface=GigabitEthernet1
Accept: application/yang-data+json
```
