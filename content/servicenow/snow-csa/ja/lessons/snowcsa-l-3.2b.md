---
id: snowcsa-l-3.2b
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-3.2]
lang: ja
title: "フォーム テンプレートと高度なフォーム設定"
summary: "フォーム テンプレートで新規レコードを一貫して事前入力し、2 列セクションやビュー ルールなどの高度なレイアウト選択を適用する方法を説明します。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-administration/configure-form-layout.html
    title: "Configuring the form layout (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Create sections on forms to help group related fields together"]
  - url: https://www.servicenow.com/docs/r/platform-administration/basic-form-administration.html
    title: "Form configuration (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Form configuration involves changing the form layout"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief サービス デスク標準化の依頼: 緊急時の上書きをロックせずに初期フィールドを統一したい
担当者が記憶に頼って入力するため、新しいネットワーク インシデントのカテゴリがばらつき、割り当てグループが抜けたまま登録されています。チーム リーダーは、定型的な拠点ネットワーク障害向けにワンクリックで初期値を埋めるテンプレートを用意しつつ、重大障害時には担当者が Impact や Urgency を上書きできるようにしたいと考えています。**フォーム テンプレート（Form Templates）**、**ビュー ルール（View Rules）**、**Form Layout**、**UI ポリシー**、**ビジネス ルール**のそれぞれが何を制御するかを見極め、各要件を正しいレイヤーへ配置してください。
:::

## フォーム テンプレートと各種強制レイヤーの比較

| プラットフォーム ツール | 初期値を事前入力するか | 送信（Submit）時にルールを強制するか | 既存レコードへ影響するか |
|---|---|---|---|
| **フォーム テンプレート（`sys_template`）** | **はい**（Template Bar からのワンクリック入力） | **いいえ**（ユーザーは事前入力された値を自由に編集可能） | **いいえ** |
| **フォーム レイアウト / ビュー** | いいえ | いいえ（表示順と列のみ） | 表示のみ（データを変更しない） |
| **UI ポリシー** | 値のクリア、Mandatory・Read-only・Visible の設定が可能 | **フォーム上のクライアント側のみ** | UI で開いて保存されたときのみ |
| **データ ポリシー / ビジネス ルール** | ビジネス ルールはサーバー側で値を設定可能 | **UI、API、インポート全体にわたるサーバー側** | レコードの挿入/更新時に適用 |

### フォーム テンプレートが得意なこと（そして絶対にしないこと）

**フォーム テンプレート**（フォーム ヘッダーの `More Options > Toggle Template Bar` で表示される **Template Bar** から適用）は、新規レコード作成時に繰り返しのフィールド組み合わせ（`Category = Network`、`Assignment group = Network Operations`、`Short description` 接頭辞など）を事前入力します。テンプレートは人間の判断余地を残したまま反復入力を削減します。
- ユーザーは送信前に `Impact`、`Urgency`、`Caller` を必要に応じて調整できます。
- テンプレートを編集しても、**既存のレコードが遡って変更されることはありません**。
- テンプレートは **User**、**Group**、または **Global** の可視範囲で共有でき、組織再編で古い初期値が廃止グループへ振り向けられないよう定期的に見直すべきです。
- `sys_template` レコードは静的なフィールド値（`sys_id` 参照や選択肢文字列）を保持するため、グローバル テンプレートを有効化する前に参照先のグループやカテゴリが DEV、TEST、PROD 間で一致していることを確認してください。

### Form Templates、UI Policy、Data Policy、Business Rules の比較

CSA のシナリオ問題では、関係者から「初期値、必須項目、入力検証」を求められた際にこれら 4 つの仕組みの比較が頻繁に出題されます。

- **Form Template（`sys_template`）**: フォーム上でユーザーが選択・クリックして適用するフィールド プリセットです。任意かつ柔軟で、選ばれたときだけ値を埋めます（強制力はありません）。
- **UI Policy（`sys_ui_policy`）**: ユーザーがフォームを対話的に編集するときにフィールドを動的に**必須（Mandatory）**、**読み取り専用（Read-only）**、**表示/非表示（Visible）**へ切り替えるクライアント側ブラウザー ロジックです。REST API、インポート セット、バックグラウンド スクリプト経由の更新では実行されません。
- **Data Policy（`sys_data_policy2`）**: Interactive UI、Workspace、インポート セット、REST/SOAP API、リスト編集など、あらゆる経路で**必須**または**読み取り専用**制約を強制するサーバー側ルールです。**「Use as UI Policy on client」**を有効にすると、ブラウザー上での即時フィードバックとサーバー側での確実な強制を両立できます。
- **Business Rule（`sys_script`）**: データベース操作（`insert`、`update`、`delete`、`query`）の before、after、async、display タイミングで実行されるサーバー側自動化であり、複数テーブルをまたぐ計算や `current.setAbortAction(true)` による保存阻止も行えます。

## 高度なレイアウト密度、複数ビュー、View Rules

- **1 列セクションと 2 列セクション**: Form Design では、`Description` や `Work notes` のような横長テキストや初心者向けガイドに適した 1 列レイアウトと、熟練担当者が高密度なメタデータを縦スクロール少なく扱える 2 列レイアウトをセクションごとに選べます。レイアウト密度の選択は TEST でプロセス オーナーと確認してください。
- **1 つのテーブルに対する複数ビュー**: 単一の `incident` テーブルが `Default view`（ITIL 担当者向け）、`Self Service`（エンド ユーザー向け）、`Major Incident`（インシデント コマンダー向け）、`Workspace` ビューを同時に提供します。変更チケットでは必ず対象ビュー名を明記し、マネージャー向け調整で Tier-1 担当者が使うフィールドを消してしまわないようにしてください。
- **View Rules（`sysrule_view`）**: 定義したレコード条件が一致した際（たとえば、すべての `Major Incident` レコードをユーザーの手動切り替えに頼らず自動で `Major Incident` ビューで開くなど）、特定のフォーム ビューを自動的に強制適用します。なお、View Rule はフォーム描画前に評価され、条件一致時は手動のビュー切り替えよりも優先されます。

## フォーム レイアウトの問題と送信拒否（Submit Rejection）の切り分け

ユーザーから「このフォームを保存できない」と報告を受けたら、レイアウトを編集する前にレイヤーごとに原因を切り分けます。
1. **画面上にフィールドが見当たらない** -> **Form View / Form Layout** または **Personalize Form**（ユーザー歯車アイコン）を確認します。誤った Personalize Form やビュー不一致で隠れてしまった必須フィールドでも保存をブロックする点に注意してください。
2. **フィールドが動的に読み取り専用・非表示・必須に変わる** -> **UI Policies** と **Client Scripts**（同一フィールドを対象とする 2 つの UI ポリシーの Order 番号競合を含む）を確認します。
3. **サーバーが赤いバナーや API エラーで保存を拒否する** -> **Data Policies**、**Business Rules（`current.setAbortAction(true)`）**、**ACL（`write`/`create`）**を確認します。`admin` は通常の分析者が阻まれる ACL 書き込みチェックをバイパスできるため、必ず TEST 環境で対象ユーザー ロールになりすましてデバッグしてください。

### 実践トリアージ例: REST API 経由で必須チェックが素通りした理由

Incident Management 責任者から「`State = Resolved` のときに `Resolution notes` を必須にする **UI Policy** を設定したのに、昨日連携ツールから `Resolution notes` が空のまま 18 件のチケットが解決済みに保存された」という報告を受けたとします。なぜ保存できてしまったのでしょうか。

**UI ポリシーはユーザーのブラウザー上でのみ動作するため**、REST API ペイロード、Transform Map、バックグラウンド スクリプトはクライアント側の UI ポリシー検証を完全にスキップします。この要件を **「Use as UI Policy on client」** をオンにした **Data Policy（`sys_data_policy2`）** へ変換すれば両方の経路を同時に解決できます。担当者は Next Experience や Core UI のフォーム上で赤い必須アスタリスクを引き続き視認でき、同時にプラットフォーム サーバーが REST 挿入、インポート セット変換、リスト編集のすべてに同じ必須ルールを強制します。

### 試験選択肢の見分け方: View Rules vs Personalize Form vs Templates

- ユーザーが直前にどのビューを開いていたかにかかわらず、すべての `Major Incident` を自動で専用レイアウトで開きたい -> **View Rule（`sysrule_view`）**を作成します。
- 1 人の担当者だけが自分の画面から任意フィールドを隠せるようにしたい -> **Personalize Form**（`sys_user_preference`）を使います。
- 担当者が保存前に編集もできる再利用可能な初期値（`Category`、`Assignment group`、`Impact`）をワンクリックで呼び出したい -> **Form Template（`sys_template`）**を公開します。

```text
Template contract recorded in ticket:
- Name: Network Incident (Branch Default)
- Visibility: Group (Service Desk & Network Operations)
- Prefills: Category=Network, Assignment group=Network Operations
- Human-reviewed before submit: Caller, Impact, Urgency, Short description
- Verified: Override Impact=1 succeeds; existing incidents untouched.
```

:::predict 設定する前に予測してください: ある関係者が、承認済み Business Service を選択しない限り P1 インシデントを一切送信できないようにするテンプレートを求めています。フォーム テンプレートだけで十分でしょうか。
**いいえ、不十分です。** フォーム テンプレートは**初期値を事前入力するだけ**であり、フィールドが空のままだったり消されたりしても送信をブロックしません。保存前に `Business service` の入力を確実に保証するには、テンプレートに加えて **UI Policy**（フォーム上のクライアント側必須化）または **Data Policy**（フォーム・リスト・インポート・API 横断での強制）を組み合わせる必要があります。
:::

:::warning フォーム テンプレートと高度なレイアウトにおけるよくある落とし穴
- **フォーム テンプレートが必須項目や読み取り専用ルールを強制すると期待する**: テンプレートは初期値を埋めるだけです。強制には UI ポリシーまたはデータ ポリシーを使ってください。
- **定型テンプレートに `Impact = 1 (High)` のような高リスク値をハードコーディングする**: 忙しい担当者が初期値を調整し忘れた際に、意図しない P1 エスカレーションを多発させます。
- **Assignment Group の名称変更や廃止後にフォーム テンプレートを更新し忘れる**: 新規インシデントが静かに非アクティブなグループへ振り分けられます。
- **マネージャーから役員向けカスタム フォームを求められて `Default view` を編集してしまう**: 担当者が毎日使うフィールドを削るのではなく、専用ビューを作成/編集（必要なら View Rule も併用）してください。
- **サーバー側の保存拒否を Form Design で直そうとする**: フォームが送信をブロックしている場合は、Data Policy、Business Rule、ACL を確認してください。
:::

:::exam-lens ServiceNow CSA 試験目標 snc-3.2 テンプレート・ビュー チェックリスト
- **Form Templates**（Template Bar、User/Group/Global 可視範囲）を作成・公開し、初期値の事前入力のみを行い遡及編集も送信強制も行わないという境界を説明できること。
- 1 列 vs 2 列セクションを構成し、対象者別の **Views** を管理し、条件に応じてビューを自動適用する **View Rules** を活用できること。
- 送信挙動のトラブルシューティング時に、見た目のレイアウト問題と **UI Policies**、**Client Scripts**、**Data Policies**、**Business Rules**、**ACL** を明確に切り分けられること。
:::
