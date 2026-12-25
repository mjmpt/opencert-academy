---
id: snowcsa-l-2.2
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-2.2]
lang: ja
title: "インスタンスと共通インターフェースのパーソナライズとカスタマイズ"
summary: "プロパティ駆動の動作、ブランディング、ランディング ページを適切に設定し、個人設定とインスタンス全体の設定を明確に区別する方法を説明します。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-user-interface/next-experience-landing-page.html
    title: "Next Experience UI (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["personalized experience to drive productivity"]
  - url: https://www.servicenow.com/docs/r/platform-administration/c_ServiceNowPlugins.html
    title: "ServiceNow plugins (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["After a plugin is activated, you cannot disable or deactivate it"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief アップグレード後のサポート チケット: サービス デスク担当者が汎用ページへ遷移しヘッダー ツールを失った
ファミリー アップグレードの直後、サービス デスク担当者がログインすると稼働中のチーム キューではなく空白の既定ランディング ページが表示され、ヘッダーのツール行が消え、さらに 1 人の担当者は個人用のサイドバー ショートカットも失いました。他のチームの業務を壊さずにこの問題をきれいに解消するには、**システム プロパティ（`sys_properties`）**、**共有ブランディング/ランディング設定**、**個人ユーザー設定（User Preferences）**、および**更新セットによる昇格**を正確に切り分ける必要があります。
:::

## 4 つの設定レイヤーとそれぞれの影響範囲

| 設定レイヤー | 保存先 | 影響範囲（ブラスト半径） | 昇格パス |
|---|---|---|---|
| **システム プロパティ** | `sys_properties` テーブル（例: `glide.ui.next_experience.instance_tools_disabled`） | **インスタンス全体**（そのプロパティを参照するすべてのスクリプト/UI パス） | 更新セットで捕捉（DEV で構築し上位へ昇格） |
| **ブランディングと共有ランディング ページ** | Basic Configuration UI16 / Next Experience テーマ、バナー、共有ランディング ページ | **全ユーザー**（または該当 Experience/ロールの全ユーザー） | 更新セットで捕捉 |
| **パーソナライズ（ユーザー設定）** | `sys_user_preference`（Favorites、リスト列、個人テーマ、個人のランディング設定） | **単一の個人ユーザー アカウントのみ** | そのインスタンス内のユーザー アカウントに留まる（1 人のために共有設定を変えない） |
| **アクセス制御（ロールと ACL）** | `sys_security_acl` / `sys_user_has_role` | **セキュリティ強制**（ブランディングやメニュー非表示は ACL の代わりにならない） | 更新セットで捕捉 |

## `sys_properties` を安全に扱う手順

ServiceNow は何百ものランタイム機能フラグやしきい値を **`sys_properties`**（`sys_properties.list` で移動）に格納しています。たとえば、`glide.ui.next_experience.instance_tools_disabled` を `false` に設定すると、Unified Navigation のインスタンス ツール行がグローバルに復元されます。

1 つのプロパティ値を変更するだけでインスタンス全体の挙動が即座に変わるため、次の手順を厳守してください。
1. レコードを開き、編集前に**説明（Description）とデータ型（Type: `true|false`、`integer`、`string`）を必ず確認します**。
2. ロールバックを確実に行えるよう、変更チケットに**変更前の正確な値を記録します**。
3. DEV、TEST、PROD で個別に手入力するのではなく（手入力は静かな環境ドリフトを招きます）、**DEV の名前付き更新セット内で編集**し、TEST で検証してから上位へ昇格させます。

### インスタンス全体の `sys_properties` とユーザー単位の `sys_user_preference` の比較

CSA の試験問題では、ある設定が **システム プロパティ（`sys_properties`）**、**ユーザー設定（`sys_user_preference`）**、**リスト/フォーム レイアウト**のどれに属するかが頻繁に問われます。

- **システム プロパティ（`sys_properties`）**: セッション タイムアウト時間、添付ファイル サイズ上限、テスト環境でのメール リダイレクト先、Next Experience テーマの既定値、グローバル ヘッダー ツールの切り替えといったインスタンス全体のルールを定義します。変更はインスタンス上の全ユーザーに影響します。
- **ユーザー設定（`sys_user_preference`）**: 1 ページあたりの表示行数、タイムゾーンの上書き、日付書式、ピン留めされた Favorites や Workspaces といった個人向けの表示設定を保持します（なお、`System = true` かつ `User` が空のレコードは組織の既定値として機能しますが、各ユーザーがローカルで上書きすることも可能です）。
- **Configure > List Layout / Form Layout**: 個人が「Personalize List Columns」を適用しない限り、特定のビュー（`Default view`、`Self Service`、`Workspace`）を使用する全員に対してどの列やフィールドを表示するかを定義するテーブル メタデータです。

## ブランディング、Next Experience ランディング ページ、実ユーザーでの検証

- **企業ブランディング**（ロゴ、`DEVELOPMENT: DO NOT USE FOR LIVE TICKETS` のようなインスタンス バナー文言、アクセント カラー、ブラウザー タブ タイトル）は、DEV・TEST・PROD を視覚的に瞬時に見分けられるようにし、誤ったタブでの作業を防ぎます。ただし、ブランディングはあくまで見た目の識別であり、**セキュリティを強制する機能は一切ありません**。
- **ランディング ページ**: Next Experience のランディング ページは、ログイン後最初の 10 秒間でロールに応じたキュー、指標、Workspace を提示します。アップグレード後は、ランディング リンクが廃止済みのクラシック ホームページや削除済みダッシュボードを指していないか必ず確認してください。
- **検証ルール**: **`admin` でサインインした状態だけでランディング ページの修正完了を証明してはなりません**。管理者は追加メニューが見え、多くのロール制限をバイパスします。必ずTEST 環境で**一般エージェントとして新規ログイン（またはなりすまし）**を行い、ランディング ページ、ヘッダー ツール行、個人のお気に入りをそれぞれ独立して検証してください。シミュレーション例をライブ テナントの認証テストとして扱わないでください。

### ブランディングおよびプロパティ更新時のよくある失敗モード

展開時によく繰り返される 3 つのミスに注意してください。

1. **クローンによって PROD 専用の識別ヒントが上書きされる**: クローン後のスクリプトや保護設定（Preserve/Exclude）で `glide.product.description` やバナー配色を適切に再適用しないと、クローン直後の TEST と DEV が本番環境とまったく同じ見た目になってしまいます。
2. **プロパティ変更後のキャッシュ残留**: UI バナーや Next Experience テーマがすぐ反映されない場合、プロパティが失敗したと決めつける前にインスタンスの UI キャッシュをクリアするか、シークレット ブラウザー セッションでテストしてください。
3. **`Personalize` とグローバル レイアウトの混同**: ユーザー設定を変えたりリストの歯車アイコンをクリックしたりしても変わるのは自分自身のセッションだけであり、他の担当者の画面は変わりません。グローバルなプロパティやリスト レイアウトを直すには DEV の更新セットを使用します。

### 試験選択肢の見分け方: `sys_properties` vs `sys_user_preference` vs `Configure`

CSA のシナリオで管理者の要件が提示されたら、選択肢を選ぶ前にその変更の適用スコープを照合してください。

- **「全ユーザー向けに `TEST INSTANCE` という全社バナーを表示し、30 分のアイドル タイムアウトを強制する」**: DEV の更新セットで **システム プロパティ（`sys_properties`）** を編集して TEST と PROD へ昇格します（昇格後に環境固有のバナー文言のみ適切に調整します）。
- **「新規担当者の既定の 1 ページ表示行数を 50 行にしつつ、シニア担当者がローカルで 100 行を選べる余地を残す」**: `System = true`、`User` 欄を空にした **ユーザー設定（`sys_user_preference`）** を作成または調整し、個人の上書きをロックせずに既定値を提供します。
- **「`Self Service` ビューでインシデント リストを見るすべての担当者から `Assigned to` 列を削除する」**: `sys_properties` を触るのではなく、更新セット内で対象ビュー（`Self Service`）の **Configure > List Layout** を編集します。
- **「Next Experience ヘッダー上でのみインスタンス ツール行を無効化/有効化する」**: 正確なシステム プロパティの説明（`glide.ui.next_experience.instance_tools_disabled`）を確認し、TEST 環境で非管理者の ITIL ユーザーになりすましてテストし、admin バイパスによって権限問題が隠れていないことを証明します。

### サービス デスク チケットのレイヤー別修正サマリー

```text
1. System Property (instance-wide):
   Table: sys_properties
   Name:  glide.ui.next_experience.instance_tools_disabled
   Old -> New: true -> false  (captured in Update Set)

2. Shared Landing Configuration (team-wide):
   Point the Service Desk Next Experience landing shortcut to the active team queue.

3. Personalization (single agent):
   Guide the individual analyst to re-pin her personal Favorite shortcut (do not change global menus).

4. Validation:
   Fresh login in TEST as a standard ITIL analyst confirms landing queue + header tools + personal favorite.
   Confirm DEV and TEST banner captions and accent colors remain distinct from Production.
```

:::predict 編集する前に影響範囲を予測してください:
ある担当者が「使わないのでインシデント リストから `Category` 列を消してほしい」と依頼してきました。**Configure > List Layout** を編集すべきでしょうか、それとも **Personalize List（歯車アイコン）** を使うよう案内すべきでしょうか。
**Personalize List**（個人レイヤー）を使うよう案内してください。**Configure > List Layout** を編集すると**インスタンス上の全ユーザー**の共有既定列が変更されてしまいますが、Personalize List はその本人のアカウントのみに影響する `sys_user_preference` を保存します（本人はいつでも *Reset to column defaults* で元に戻せます）。
:::

:::warning インスタンスのパーソナライズとカスタマイズにおけるよくある落とし穴
- **1 人のユーザーの好みに合わせるために `Configure > List Layout` や共有メニューを編集する**: ユーザー単位のパーソナライズで済む場面で同僚全員の画面を変えてしまいます。
- **変更前の値を記録せずに `sys_properties` レコードを変更する**: 下流の画面が壊れたときに切り戻し値がわからなくなります。
- **DEV、TEST、PROD にブランディングやプロパティ設定を手入力で再設定する**: 環境ドリフトを引き起こします。共有設定の変更はすべて更新セットにまとめてください。
- **DEV と PROD でバナーの色を分けたりメニュー項目を隠したりすることをアクセス制御と思い込む**: 見た目の設定は API、リスト URL、テーブル アクセスを一切制限しません。セキュリティはロールと ACL で強制してください。
- **`admin` のままランディング ページ変更にサインオフする**: ロール制限で壊れたウィジェットを見逃します。必ず一般の非管理者ユーザーで検証してください。
:::

:::exam-lens ServiceNow CSA 試験目標 snc-2.2 カスタマイズ チェックリスト
- **パーソナライズ**（単一ユーザー設定: Favorites、Personalize List の歯車アイコン）と**カスタマイズ/設定**（インスタンス全体の `sys_properties`、共有ブランディング、ランディング ページ、Configure List/Form Layout）を明確に区別できること。
- システム プロパティ（`sys_properties.list`）を検索して安全に更新し、変更前後の値を記録して更新セット経由で昇格できること。
- 共有ブランディングや Next Experience ランディング ページの更新を、新規の非管理者ログインまたは下位環境でのなりすましによって検証できること。
:::
