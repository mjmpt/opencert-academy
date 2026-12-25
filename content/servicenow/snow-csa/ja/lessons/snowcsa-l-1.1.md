---
id: snowcsa-l-1.1
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-1.1]
lang: ja
title: "プラットフォームの概要、機能、インスタンス"
summary: "ServiceNow プラットフォームが提供する機能、インスタンス内部でのアプリケーションとデータの配置、およびサポート業務で管理者がインスタンスを見分ける方法を説明します。"
origin: ai-draft
sources:
  - url: https://learning.servicenow.com/lxp/en/certified-system-administrator-mainline-exam-blueprint?id=kb_article_view&sysparm_article=KB0011554
    title: "CSA Mainline Exam Blueprint KB0011554 (ServiceNow Learning)"
    checked: 2026-12-11
    expect: ["Certified System Administrator", "Mainline Exam Blueprint"]
  - url: https://www.servicenow.com/docs/r/servicenow-platform/capabilities-bundle-landingpage.html
    title: "Extend ServiceNow AI Platform capabilities (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Extend the ServiceNow AI Platform with additional applications and features", "Manage the Configuration Management Database (CMDB)"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief サービス デスク オンボーディング チケット
新しい管理者がサービス デスクに加わり、ブラウザーで開発（DEV）、テスト（TEST）、本番（PROD）の 3 つのタブを開きました。一見すると 3 つとも同じメニューと似たシード データを表示しています。チーム リーダーは、インスタンスとは何か、プラットフォーム サービスがアプリケーションやテーブルとどう異なるか、そして同じ修正を 3 つのタブすべてに手入力してはならない理由をまとめた環境ガイドの作成を求めています。
:::

## インスタンスがデータと設定を分離する仕組み

インスタンスとは、固有のデータベース、テーブル、ユーザー アカウント、設定を持つ単一の ServiceNow デプロイメントです。開発（DEV）、テスト（TEST）、本番（PROD）は同じプラットフォームのコード ベースを共有していますが、データと設定変更を独立して保持する別々のインスタンスです。開発環境で作成したレコードが本番環境に自動的に現れることはありません。

どの環境でも画面がほぼ同一に見えるため、サポート チケットでは最初にブラウザーのホスト名を確認することが欠かせません。インシデント フォームが本番環境でのみ壊れているという報告を受けた場合、URL を確認することで誤った環境を調査したり編集したりするミスを防げます。引き継いだ同僚も必ず同じシステムを検証できるよう、正確なインスタンスのホスト名をチケットの作業メモに記録してください。

## プラットフォーム レイヤー、アプリケーション、システム識別子

ServiceNow は機能を明確なレイヤーに分けて構成しています。要件がどのレイヤーに属するかを理解することで、不要なカスタム テーブルの乱立やアップグレード時のトラブルを防止できます。

### 共有プラットフォーム サービスと標準提供アプリケーション

基盤となるプラットフォームは、テーブル、リスト、フォーム、ユーザー、グループ、ロール、通知、アクセス制御、検索といったあらゆる場所で利用される共有サービスを提供します。そのサービスの上に構築されたアプリケーションが、Incident Management、Change Management、Knowledge Management、Service Catalog、Configuration Management Database（CMDB）などの業務機能を追加します。アプリケーションをアクティブ化すると、そのテーブル、ナビゲーション メニュー、セキュリティ ロールがインストールされ、アプリケーションによっては前提プラグインの事前有効化が必要になります。

関係者からの要望に対してカスタム テーブルを設計する前に、標準提供（OOTB）のアプリケーションがすでに何を備えているかを確認してください。提供済みアプリケーションを拡張または設定して活用すれば、レポート、セキュリティ、将来のアップグレードとの整合性を保てます。

### コア プラットフォームの仕組みと `sys_id` による識別

ServiceNow 内のすべてのテーブルの全レコードには、グローバルに一意な 32 文字の 16 進数 **`sys_id`** が割り当てられています。たとえ 2 つのグループが一時的に同じ表示名を共有したり、組織統合でインシデント番号のプレフィックスが変わったりしても、参照フィールド、更新セット（Update Set）、REST 統合は表示ラベルではなく基盤となる `sys_id` を追跡します。リスト、通知、またはアクセス制御リスト（ACL）を設定する際、テーブル単位（`incident.write`）、レコード スコープ、フィールド単位（`incident.priority`）のどのレベルで評価されるかを理解しておくと、アップグレード後も権限の挙動を予測しやすくなります。

また管理者は、インスタンスに手を加える前に**データ（Data）**と**設定（Configuration）**を明確に区別します。設定レコード（フォーム、UI ポリシー、ビジネス ルール、システム プロパティ、ACL など）は開発環境で作成した更新セットに含めて昇格させます。一方、運用データ レコード（インシデント、ユーザー、CMDB 構成アイテム、ナレッジ記事など）は原則として更新セットには含まれず、インポート セット、厳格に管理された XML エクスポート/インポート、または本番環境から下位環境へのインスタンス クローンによって移動します。

### テーブル、レコード、`sys_id` が重要である理由

すべての運用データはテーブルに格納されます。インシデント レコードは `incident` テーブルに、ユーザー アカウントは `sys_user` テーブルに保存されます。各行が 1 つのレコードであり、短い説明（Short description）、状態（State）、割り当てグループ（Assignment group）などのフィールドを持ちます。

すべてのレコードには、作成日時、更新日時、そしてグローバルに一意な 32 文字の `sys_id` を含むシステム管理フィールドが付与されます。人間が会話やチケットで確認するのは `INC0012345` のような表示番号ですが、URL、REST API、サーバー側スクリプトは `sys_id` を使って正確な行を特定します。

:::predict 先へ進む前に予測してください: スクリプトが `sys_id` ではなく表示番号でレコードを検索した場合、何が壊れるでしょうか。
表示番号は採番ルール変更やテーブル間のプレフィックス違い、インポート後の重複によって一致しなくなる恐れがあり、プラットフォームの直接 URL や参照フィールドは `sys_id` でレコードを解決します。API 呼び出し、URL、参照フィールドには必ず `sys_id` を渡し、表示番号は人間同士のコミュニケーション用として使い分けてください。
:::

## 3 インスタンス間の昇格フローとクローンの方向

**更新セット（Update Set）**によって設定が開発（DEV）からテスト（TEST）、本番（PROD）へと**上位方向**へ昇格する一方、**クローン（Clone）**は現実的なデータを本番環境から下位環境へと**下位方向**へコピーし、事前保護されていない未コミットの作業を上書きする流れを確認してください。

```oca-walkthrough
{
  "id": "snowcsa-l-1-1-promotion-flow",
  "mode": "flow",
  "title": "ServiceNow 3 インスタンス構成: 更新セット昇格と下位クローン",
  "caption": "DEV・TEST・PROD で独立したデータベースがどのように分離されるか、sys_id を保持したまま更新セットで設定を上位へ昇格する流れ、およびクローンでデータを下位へ反映する仕組みを確認します。",
  "trademark": "Original OpenCert Academy architectural diagram based on ServiceNow Platform documentation. ServiceNow is a proprietary product and trademark of ServiceNow, Inc. OpenCert Academy is not affiliated with or endorsed by ServiceNow, Inc.",
  "nodes": [
    { "id": "dev", "label": "DEV インスタンス", "sub": "dev12345 | 更新セットで構築" },
    { "id": "test", "label": "TEST インスタンス", "sub": "test12345 | プレビューとロール UAT" },
    { "id": "prod", "label": "PROD インスタンス", "sub": "prod12345 | 本番変更ウィンドウ" },
    { "id": "clone", "label": "下位へのクローン", "sub": "PROD -> TEST/DEV (上書き注意)" }
  ],
  "edges": [
    { "from": "dev", "to": "test" },
    { "from": "test", "to": "prod" },
    { "from": "prod", "to": "clone" },
    { "from": "clone", "to": "dev" }
  ],
  "steps": [
    {
      "active": ["dev"],
      "label": "ステップ 1: URL のホスト名を確認し、DEV の更新セット内で構築する",
      "note": "各インスタンスは独立したデータベースを持ちます。ブラウザーのアドレス バーで dev12345.service-now.com を確認し、フォーム・ルール・テーブルの変更をすべて名前付きの更新セットに記録します。"
    },
    {
      "active": ["dev", "test"],
      "label": "ステップ 2: TEST で取得（Retrieve）、プレビュー（Preview）、コミット（Commit）を実行する",
      "note": "更新セットを Complete に変更して test12345 に取得し、Preview で競合を解消してから Commit し、非管理者ロールになりすまして動作を検証します。"
    },
    {
      "active": ["test", "prod"],
      "label": "ステップ 3: テスト済みの同一更新セットを PROD へ昇格する",
      "note": "環境ごとに手入力で変更を再現しないでください（sys_id の不一致や設定ドリフトの原因になります）。承認済みの変更ウィンドウ内で、検証済みの更新セットを PROD にコミットします。"
    },
    {
      "active": ["prod", "clone", "dev"],
      "label": "ステップ 4: クローンは PROD のデータを下位へ反映する（作業中データは事前に退避）",
      "note": "クローンはアップグレード検証などの前に本番のデータと設定を TEST や DEV へコピーし、ターゲット側のレコードを上書きします。進行中の DEV 更新セットは事前にバックアップまたはエクスポートしてください。"
    }
  ]
}
```

## 読み取り専用スクリプトでインスタンス分離を証明する

開発環境で読み取り専用のバックグラウンド スクリプトを実行してアクティブなインシデント件数を数え、テスト環境の結果と比較することで、レコードを一切変更せずに 2 つのインスタンスが別々のデータを保持していることを証明できます。

```javascript
var gr = new GlideRecord('incident');
gr.addQuery('active', true);
gr.query();
gs.info('Active incidents on this instance: ' + gr.getRowCount());
```

`GlideRecord` はスクリプトを実行しているインスタンス自身のデータベースだけを参照するため、開発環境と本番環境でまったく同じスクリプトを実行しても返される件数は異なります。なお、`getRowCount()` は `query()` 実行後に現在のフィルター条件へ一致した行数を報告します。

| アーキテクチャ レイヤー | 具体例 | 変更が属する場所 |
|---|---|---|
| ベース プラットフォーム | テーブル、リスト、フォーム、ロール、ACL、通知 | すべてのアプリケーションで共有される基盤設定 |
| 標準提供アプリケーション | Incident Management、Change、Knowledge、CMDB | 固有のテーブル、メニュー、ロールを備えた有効化済みモジュール |
| インスタンス データ | インシデント行、ユーザー レコード、CI | 単一のインスタンス データベース内にのみ存在するレコード |
| 環境ライフサイクル | Development、Test、Production | 下位で構築し、テストで検証し、更新セットで昇格 |

## 昇格ライフサイクルとクローンの挙動

標準的な 3 インスタンス構成のパイプラインでは、構築・検証・本番運用を明確に分離します。

1. **Development（開発）**: 管理者が更新セット内でフォーム、ビジネス ルール、ワークフローを作成または修正します。
2. **Test（テスト）**: チームは本番に近いデータに対して更新セットをプレビューおよびコミットし、非管理者ロールで動作を検証します。
3. **Production（本番）**: 承認済みかつテスト済みの更新セットのみが、認可された変更ウィンドウ内でコミットされます。

クローン（Cloning）は、アップグレード テストの前に現実的なデータを最新化するため、本番環境のスナップショットを下位環境（テストや開発など）へコピーする操作です。クローンはターゲット インスタンスのデータをすべて上書きするため、ターゲット環境にのみ存在する未コミットの作業は、事前に保護（Preserve）または XML エクスポートしておかない限り失われます。

### 典型的な失敗モードと試験選択肢の見分け方

CSA のシナリオ問題では、次の 3 つの昇格トラブルが繰り返し問われます。

- **本番環境での直接編集**: DEV と TEST を飛ばして PROD で直接変更すると、Preview による競合検出が働かず、障害時の切り戻しも遅れます。たとえ小さな UI ポリシーの変更であっても、必ず DEV の更新セットから開始してください。
- **更新セットとクローンの混同**: 更新セットは**設定を前方へ（DEV -> TEST -> PROD）**昇格させる仕組みであるのに対し、クローンは**データベース全体のスナップショットを下方へ（PROD -> TEST/DEV）**コピーし、除外や保護の設定がない限りターゲット側の未エクスポート作業を上書き消去します。
- **`admin` アカウントのみでのテスト完了**: 管理者は多くのロール チェックや ACL をバイパスし、通常とは異なるメニューが表示されます。TEST 環境で非管理者ユーザーになりすまし（Impersonate User）、フォーム、リスト、ACL の挙動を端から端まで確認して初めて検証完了と言えます。

```oca-lab
{
  "id": "snowcsa-l-1-1-env-policy",
  "type": "policy",
  "title": "環境変更管理のガードレール",
  "prompt": "以下のルールを切り替えて安全な 3 インスタンス昇格を強制してください。開発環境での構築を許可し、テスト環境でのプレビュー/コミットを許可し、本番環境での未承認の直接編集をブロックします。",
  "trademark": "Illustrative governance exercise. ServiceNow is a proprietary product and trademark of ServiceNow, Inc. OpenCert Academy is not affiliated with ServiceNow, Inc.",
  "rules": [
    { "id": "R1-dev-build", "effect": "ALLOW", "subject": "admin", "action": "edit_config", "resource": "dev_instance", "enabled": true },
    { "id": "R2-test-promote", "effect": "ALLOW", "subject": "admin", "action": "commit_update_set", "resource": "test_instance", "enabled": true },
    { "id": "R3-prod-direct", "effect": "ALLOW", "subject": "admin", "action": "edit_config", "resource": "prod_instance", "enabled": true },
    { "id": "R4-prod-block", "effect": "DENY", "subject": "admin", "action": "edit_config", "resource": "prod_instance", "enabled": false }
  ],
  "requests": [
    { "label": "DEV でフォーム変更を構築する", "subject": "admin", "action": "edit_config", "resource": "dev_instance", "expect": "ALLOW", "explain": "設定作業は開発インスタンス（DEV）から開始します。" },
    { "label": "更新セットを TEST へ昇格する", "subject": "admin", "action": "commit_update_set", "resource": "test_instance", "expect": "ALLOW", "explain": "TEST 環境では本番適用前にパッケージ化された変更を検証します。" },
    { "label": "PROD でフォームを直接手動編集する", "subject": "admin", "action": "edit_config", "resource": "prod_instance", "expect": "DENY", "explain": "R4-prod-block を有効化（または R3-prod-direct を無効化）すると、明示的な拒否によって本番環境への直接編集をブロックできます。" }
  ]
}
```

:::warning 環境ドリフトを引き起こす運用ミス
- **開いているブラウザー タブ間でレコードが共有されていると思い込む**: 各インスタンスには独自のデータベースがあります。操作前に必ずホスト名を確認してください。
- **DEV、TEST、PROD に同じ修正を手入力で繰り返す**: 手動コピーは気づかないうちに差異を生み、環境間で異なる `sys_id` が生成されます。必ず更新セット経由で昇格させてください。
- **`sys_id` が必要な箇所に表示番号を渡す**: `sys_id` ではなく `INC0012345` を渡すと、統合や直接リンクが失敗したり誤った行に一致したりします。
- **アクティブな開発作業中の環境へ上書きクローンを実行する**: 本番から下位インスタンスへのクローンはターゲット レコードを上書きします。進行中の更新セットは事前にバックアップまたはエクスポートしてください。
- **標準提供されている機能のためにカスタム テーブルを新設する**: カスタム テーブルを作る前に、Incident、Catalog、CMDB に既存テーブルがないか確認してください。
:::

:::exam-lens CSA 試験目標 snc-1.1 のチェックポイント
- インスタンスを定義し、開発・テスト・本番の間でデータと設定が分離されている理由を説明できること。
- ベース プラットフォーム サービス、標準提供アプリケーション、インスタンス データの各レイヤーに機能を正確に分類できること。
- 人間が読むレコード番号（`INC0012345`）と、URL・スクリプト・API で使用するシステム `sys_id` 識別子を区別できること。
- タスクの段階に応じて適切な環境と昇格手段（DEV で構築、TEST で検証、更新セットで昇格、クローンの影響把握）を選択できること。
:::
