---
id: snowcsa-l-4.2
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-4.2]
lang: ja
title: "Service Catalog の設定: アイテム、変数、フルフィルメント"
summary: "要求が漏れなく適切な経路で届くように、適切な変数、変数セット、フルフィルメント タスクを備えたカタログ アイテムを構築する方法を説明します。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/servicenow-platform/service-catalog/c_ServiceCatalogVariables.html
    title: "Service catalog variables (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Service catalog variables capture and pass on information"]
  - url: https://www.servicenow.com/docs/r/servicenow-platform/service-catalog/t_CreateAVariableForACatalogItem.html
    title: "Create a service catalog variable (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["gather information from users ordering a catalog"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief カタログ再設計チケット: ノート PC 申請が不要な項目を集め、廃止されたグループへ承認を回している
標準ノート PC を注文する社員が、無線接続モデルなのに無関係な「壁面 LAN ポート」の質問に答えさせられ、自由記述のオフィス所在地がルーティングを壊し、さらに承認先が退職・廃止済みのグループを指しているために何日も待たされています。適切な **Variable 型**、再利用可能な **Variable Sets**、**Catalog UI Policies**、**User Criteria**、そして **`REQ -> RITM -> SCTASK`** のエンドツーエンド検証を用いてカタログ アイテムを再設計することで、申請をクリーンで自動化されたフルフィルメントへ変えられます。
:::

## Service Catalog の注文が `REQ -> RITM -> SCTASK` を生成する仕組み

Service Catalog の注文を送信すると、3 層構造のレコード階層（各テーブルは `task` を拡張）が作成され、送信された **Catalog Variables（カタログ変数）**が承認とフルフィルメント タスクへ確実に引き継がれます。これら 3 つのテーブルの関連を理解することで、停滞した要求の原因究明、より明確なフルフィルメント フロー設計、およびショッピング カート全体の合計と個別タスク キューの切り分けが行えます。

```oca-walkthrough
{
  "id": "snowcsa-l-4-2-catalog-flow",
  "mode": "flow",
  "title": "Service Catalog フルフィルメント階層: REQ -> RITM -> SCTASK",
  "caption": "1 回のチェックアウト カートから 1 件の Request (sc_request)、変数を添付した注文アイテムごとの Requested Item (sc_req_item)、および履行用 Catalog Tasks (sc_task) がどのように生成されるかを確認します。",
  "trademark": "Original OpenCert Academy instructional diagram based on ServiceNow Service Catalog documentation. ServiceNow is a proprietary product and trademark of ServiceNow, Inc. OpenCert Academy is not affiliated with or endorsed by ServiceNow, Inc.",
  "nodes": [
    { "id": "item", "label": "Catalog Item フォーム", "sub": "Variables + Variable Sets + UI Policy" },
    { "id": "req", "label": "Request (REQ)", "sub": "sc_request | カート注文全体" },
    { "id": "ritm", "label": "Requested Item (RITM)", "sub": "sc_req_item | 承認とフロー" },
    { "id": "task", "label": "Catalog Task (SCTASK)", "sub": "sc_task | 割り当て済み実作業" }
  ],
  "edges": [
    { "from": "item", "to": "req" },
    { "from": "req", "to": "ritm" },
    { "from": "ritm", "to": "task" }
  ],
  "steps": [
    {
      "active": ["item"],
      "label": "ステップ 1: 申請者がポータル上で Catalog Item の変数を入力する",
      "note": "catalog_admin が定義した Reference（Location、Requested for）、Select Box（Laptop model）、共有 Variable Sets が構造化された入力を収集し、Catalog UI Policies が該当しない質問を非表示にします。"
    },
    {
      "active": ["item", "req"],
      "label": "ステップ 2: チェックアウトにより 1 つの親 Request (REQ / sc_request) が作成される",
      "note": "REQ はショッピング カートのチェックアウト全体（注文番号）を表します。1 つの REQ が複数の異なる注文アイテムを保持できます。"
    },
    {
      "active": ["req", "ritm"],
      "label": "ステップ 3: 注文アイテムごとに Requested Item (RITM / sc_req_item) が作成される",
      "note": "各 RITM は紐づく Workflow Studio Flow（または Execution Plan）を起動し、送信された Variables を使って上長/グループ承認を評価し、アイテムのステージを追跡します。"
    },
    {
      "active": ["ritm", "task"],
      "label": "ステップ 4: 承認された RITM が Catalog Tasks (SCTASK / sc_task) を生成する",
      "note": "フルフィルメント チーム（調達、キッティング、配送など）は、送信された Variables が Variable Editor に表示された状態で各グループ キューの SCTASK を処理します。すべてのタスクがクローズされると RITM と REQ もクローズされます。"
    }
  ]
}
```

チェックアウト時、ServiceNow はカート全体のコンテナと注文された各成果物を分けて管理します。**`sc_request`（REQ）**レコードは全体の注文番号、申請者（`requested_for`）、合計金額や配送状況を保持します。その REQ の配下に、ServiceNow は注文されたアイテムおよび数量単位ごとに 1 件の **`sc_req_item`（RITM）**レコードを作成し、ユーザーが送信した変数の回答をその特定の RITM へ紐づけます。関連する **Flow**（または旧ワークフロー / 実行プラン）を所有しているのは RITM であるため、1 つのカートにノート PC とソフトウェア ライセンスが入っていても、ノート PC はハードウェア調達へ、ライセンスはソフトウェア資産管理へとそれぞれ独立してルーティングできます。

各 RITM は **Stages**（*Waiting for Approval*、*Fulfillment*、*Delivery*、*Completed* など）を通じて可視進捗を追跡し、内部のグループ名を晒すことなく Service Portal 上の社員へ正確な状況を見せます。承認が完了すると、Flow は担当チームへ割り当てる 1 つ以上の **`sc_task`（SCTASK）**レコードを生成します。なお、Variables は `sc_req_item` 上の物理列ではなく質問回答テーブル（`sc_item_option` および `sc_item_option_mtom`）に格納される点に注意してください。担当者がタスク内でその回答を閲覧・編集できるようにするには、RITM と SCTASK のフォーム レイアウトに **Variable Editor** フォーマッターが配置されている必要があり、各変数の **Global** チェックボックス（または Flow のタスク変数選択）が下流の Catalog Task に回答を表示するかどうかを決定します。

### カタログ所有権を安全に委任する

カタログ管理には明確な権限境界が設けられており、業務部門のオーナーがプラットフォーム全体の `admin` 権限を持たずにアイテムを保守できるようになっています。

- **`catalog_admin`**: 全カタログにわたる Service Catalog 設定、カテゴリ、Catalog Items、Variables、Variable Sets、Catalog UI Policies、User Criteria に対する完全な管理権限を持ちます。
- **`catalog_manager`**: カタログ レコード上で割り当てられた特定のカタログとそのカテゴリを管理し、対象カタログ内のアイテム公開を承認します。
- **`catalog_editor`**: グローバルなカタログ プロパティを変更することなく、割り当てられたカタログまたはカテゴリ内のアイテムとカテゴリを保守します。

完全な `admin` ではなく `catalog_admin` や `catalog_editor` を付与することで、HR や総務のアイテム所有者をコア セキュリティ テーブル、ACL 定義、システム スクリプトから隔離したまま、フォームやフルフィルメント説明を維持してもらえます。

## Variable 型、Variable Sets、Record Producers vs Order Guides の選定

適切なカタログ成果物と Variable 型を選ぶことで、Flow、承認、レポートにおける脆い場当たり対応を防げます。自由記述欄はタイプミスを誘発して条件分岐を壊しますが、構造化された参照型は信頼できる `sys_id` キーをそのまま自動化へ引き渡します。

| カタログの概念 | 役割と CSA 試験の重要ルール |
|---|---|
| **Catalog Item** | **`REQ -> RITM -> SCTASK`** を生成する標準的な注文可能な製品またはサービス |
| **Record Producer** | Service Portal 上ではカタログ フォームのように見えますが、`REQ`/`RITM` ではなく**タスクベースのレコード（`Incident` や `HR Case` など）を直接作成**します |
| **Order Guide** | **Rule Base** ロジックと **Cascade Variables** を使い、複数の関連 Catalog Item（例: *新入社員オンボーディング*: ノート PC + 入館証 + VPN アクセス）を 1 つのガイド付きウィザードに束ねます |
| **Catalog Variables** | アイテム上の質問項目（`catalog_admin` が構築）。下流の Flow や承認が自由記述の誤字ではなく正確なキーを受け取れるよう、ユーザー・拠点・グループには **Reference**、固定選択肢には **Select Box / Choice** を使います |
| **Variable Sets** | 多くの Catalog Item で共有される再利用可能な変数セット（Single-Row または Multi-Row。例: `Requested For + Site Location`）。**警告**: Variable Set を編集するとそれを参照する**すべての** Catalog Item が即座に変わるため、必ず依存アイテムを先に確認してください |
| **Catalog UI Policies** | スクリプトを書かずに、カタログ フォーム、RITM、SCTASK 上の特定 Variables を動的に表示/非表示、必須、読み取り専用に切り替えます |

### 下流の自動化に適した Variable 型の選定

アイテムの Variables を設計するときは、承認、Flow、担当チームがその回答をどのように読み取るかを基準に選びます。

- **Reference**: `sys_user`、`cmn_location`、`sys_user_group` などのプラットフォーム テーブルに直接紐づきます。無効化されたアカウント、廃止拠点、空の割り当てグループを選ばれないよう、Reference 変数には必ず **Reference Qualifier**（たとえば `active=true`）を組み合わせてください。
- **Select Box / Lookup Select Box**: 安定したバックエンド値を持つ事前定義選択肢またはテーブル参照に入力を制限します。Flow が *Standard 14"* と *Engineering 16"* で分岐する場合、Select Box によって大文字小文字の揺れや誤字を防げます。
- **Yes / No と CheckBox**: 明確な真偽条件を収集します。ユーザーに必ず片方を選ばせたい（または既定値を置きたい）場合は **Yes / No** を使い、複数の独立した追加オプションを選ぶ場合は **Label** 変数の下に **CheckBox** フィールドをまとめます。
- **Multi-Row Variable Set（MRVS）**: `port_1`、`port_2`、`port_3` のような番号付き重複質問を廃止し、申請者が 1 行以上の構造化データ（例: ファイアウォールの送信元、宛先、TCP ポート）を追加できるインラインのミニ テーブルを提供します。Single-Row Variable Set は `Requested For` や `Cost Center` といった単一メタデータに適し、MRVS は複数行の繰り返し明細に適しています。
- **Masked**: 一時 PIN や機密トークンなどの機微な入力値を画面上で伏せ字にし、フォーム上に平文で見えないように保護します。

### 可視性と動的フォーム挙動の制御

チェックアウト前に申請者へ何を見せるかと、入力中のフォーム挙動は 2 つの独立した仕組みが制御します。

1. **User Criteria（`Available For` / `Not Available For`）**: 部署、拠点、会社、グループ、ロール、またはスクリプトに基づいて、**誰が Catalog Item やカテゴリを閲覧・注文できるか**を制御します。役員専用のハードウェア アイテムを User Criteria で制限すれば、カスタム ACL の細工なしに一般社員の検索結果から除外できます。
2. **Catalog UI Policies と Catalog Client Scripts**: **開いているフォーム内部のフィールド挙動**を制御します。変数の非表示・必須化・ロックには、宣言的な **Catalog UI Policies**（`Applies on a Catalog Item view`、`Applies on Requested Items`、`Applies on Catalog Tasks` チェックボックスと `Reverse if false` を設定）を優先してください。**Catalog Client Scripts**（`onLoad`、`onChange`、`onSubmit`）は、希望開始日が 5 営業日以上先であることの検証や `GlideAjax` を使った上長メールアドレスの自動入力など、UI ポリシーでは対応しにくい処理のみに留めます。

実行時によく起きる罠にも注意してください。Catalog UI Policy で変数を非表示のまま必須（Mandatory）にしてしまったり、同じ `Order` を持つ 2 つの Catalog UI Policy が同じ変数を逆向きに切り替えたりすると、画面上に必須項目が見えないまま送信がブロックされます。UI Policy の `Order` 値は重複させず、表示状態と必須フラグを必ずセットで検証してください。

### 公開前のエンドツーエンド検証コントラクト

Catalog Item を更新セットで昇格させる前に、ACL、User Criteria、Flow 権限が実態どおりに動作するよう、非生産テスト インスタンス（`TEST`）で非管理者申請者になりすました例示的な検証チェックリストを実行してください。

```text
Catalog Item: Standard Corporate Laptop
Variables:
  - requested_for (Reference -> sys_user, 共有Variable Set「Requester Details」内)
  - delivery_location (Reference -> cmn_location, 共有Variable Set内)
  - laptop_model (Select Box: Standard 14" | Engineering 16")
  - business_justification (Multi-line text; Engineering 16"選択時はCatalog UI Policyで必須)
TESTでのテスト注文:
  - REQ -> RITM -> Manager Approval -> Hardware Fulfillmentへ割り当てられたSCTASKの流れを確認。
  - SCTASKのVariable Editorに送信した値がすべて正しく表示されることを確認。
```

テストでは**両方の**パスを確認してください。Standard 14" の申請を 1 件送信して `business_justification` が非表示かつ任意のまま保たれること、そして Engineering 16" の申請を 1 件送信して `business_justification` が必須になり SCTASK の Variable Editor に正しく表示されることを確認します。また、すべての SCTASK をキャンセルまたはクローズした際に親 RITM のステージが更新され、孤立した未完了 REQ を残さず REQ が意図どおりクローズされることも確かめてください。

:::predict 構築する前に区別してください: HR 部門が、標準の **`incident`** レコードを直接開く（「`REQ`/`RITM`」ではなく）社員向けセルフサービス ポータル フォーム「破損したデスク モニターの報告」を作りたいと考えています。どの Service Catalog オブジェクトを構築すべきでしょうか。
**Record Producer** です。標準の **Catalog Item** が `REQ -> RITM -> SCTASK` を作成するのに対し、**Record Producer** はエンド ユーザーに親しみやすいカタログ変数フォームを提示し、回答内容を `incident` などの対象テーブルへ直接マッピングします。
:::

:::warning ServiceNow CSA における Service Catalog のよくある落とし穴
- **Flow ルーティングに使われる拠点、ユーザー、モデルに Single-Line Text 変数を使う**: ユーザーの誤字で条件判定が壊れます。Reference Qualifier 付きで **Reference** や **Select Box** 型を使ってください。
- **どの Catalog Item が使っているか確認せずに共有 Variable Set を編集する**: 1 回のうっかり変更で 5 つの別フォームを同時に壊す恐れがあります。まず Variable Set の **Catalog Items** 関連リストを確認してください。
- **Flow や Client Script が参照した後に Variable のバックエンド `Name` を変更する**: `current.variables.<name>`、Record Producer の `producer.<name>` マッピング、Flow のデータ ピル紐づけが静かに壊れます。
- **Catalog Items、Record Producers、Order Guides を混同する**: Catalog Item = `REQ/RITM/SCTASK`、Record Producer = 直接ターゲット テーブル レコード（`incident`）、Order Guide = Rule Base と Cascade Variables を使う複数アイテム ウィザードです。
- **`Applies on Catalog Tasks` のチェック漏れやタスク フォームへの Variable Editor 配置忘れ**: 担当者に、申請者が何を注文したかまったく見えない SCTASK が届いてしまいます。
- **TEST で一般ユーザーとしてのチェックアウトを完結させずに Catalog Item を公開する**: User Criteria、承認、生成された SCTASK 割り当てグループ、変数の引き継ぎを検証するため、必ず標準社員になりすましてテストしてください。
:::

:::exam-lens ServiceNow CSA 試験目標 snc-4.2 Service Catalog チェックリスト
- **`REQ (sc_request)` -> `RITM (sc_req_item)` -> `SCTASK (sc_task)`** 階層を追い、**Catalog Items**、**Record Producers**、**Order Guides** を対比できること。
- **Catalog Variables**（`catalog_admin` ロール、Reference Qualifier 付き Reference、Select Box、Yes/No、Multi-line Text）、再利用可能な **Variable Sets**（Single-Row vs Multi-Row、編集前の依存アイテム確認）、**User Criteria**、**Catalog UI Policies** を適切に設定できること。
- サブプロダクション環境でのエンドツーエンドのテスト注文を通じて、承認、ルーティング、フルフィルメント タスクへの変数引き継ぎを検証できること。
:::
