---
id: snowcsa-l-2.1
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-2.1]
lang: ja
title: "アプリケーションのインストールとプラグインの有効化"
summary: "適切なインスタンスでプラグインとアプリケーションを有効化し、依存関係とサブスクリプションを遵守して、新機能が動作することを証明する方法を説明します。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-administration/c_ServiceNowPlugins.html
    title: "ServiceNow plugins (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["After a plugin is activated, you cannot disable or deactivate it"]
  - url: https://www.servicenow.com/docs/r/platform-administration/t_ActivateAPlugin.html
    title: "Activate a plugin (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["activate most plugins to expand features"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 変更ウィンドウ依頼: 本番ライセンスを侵害せずに Knowledge Feedback Tasks を有効化する
ナレッジ マネージャーが来月の本稼働に向けて Knowledge Feedback Tasks の有効化を求めています。しかし同僚が本番環境（PROD）を開いたところ、**Activate** ボタンがグレーアウトされていました。ServiceNow のプラグインや Store アプリケーションを安全に有効化するには、**ライセンス付与ルート（Entitlement）**、**前提プラグインの依存チェーン**、**デモ データの取り扱い**、そしてプラグイン有効化が**不可逆**である理由を理解する必要があります。
:::

## プラグインと Store アプリケーションによるプラットフォーム拡張

**プラグイン**と **ServiceNow Store アプリケーション**（**All > System Applications > All Available Applications > All** から管理）は、新しいテーブル、ロール、メニュー、ビジネス ロジック、および任意の**デモ データ**をインスタンスへ組み込みます。

- **既定で有効なプラグイン（Default active plugins）**: 新規インスタンス上で最初から有効化された状態で提供されます。
- **セルフサービス管理者プラグイン**: `admin` ロールを持つ管理者が下位環境（およびライセンス付与済みの場合は本番環境）で直接有効化できます。
- **サブスクリプション/サポート制御付きプラグイン**: 有効なライセンス契約が必要です。本番環境では **Activate** ボタンが利用不可になっていることが多く、ライブ スキーマを変更する前に ServiceNow が契約資格を確認できるよう **Now Support** 経由で有効化を申請しなければなりません。

| シナリオ | 正しい対処 | プラットフォームの基本ルール |
|---|---|---|
| DEV または TEST でのライセンス対象/無料プラグイン | **All Available Applications > All** から有効化する | 先に依存関係とデモ データ有無を確認する |
| PROD で有償/グレーアウトされたプラグイン | **Now Support** 経由で有効化申請を提出する | グレーアウトされたボタンはバグではなく資格管理制御 |
| 誤って有効化または後から廃止する機能 | **ロール、メニュー、ACL でアクセスを制限する** | **一度有効化したプラグインは無効化・非アクティブ化できない** |
| 前提プラグインを必要とするプラグイン | 確定前に依存関係ツリー全体を確認・承認する | 依存関係なしで導入すると画面が中途半端に動作する |

## CSA 試験で頻出の 4 つの運用ルール

1. **不可逆性（Irreversibility）**: 一度プラグインを有効化すると、**後から無効化（Disable）または非アクティブ化（Deactivate）することはできません**。必ず**非本番インスタンス（DEV/TEST）で先に有効化して検証**してください。後から機能を隠す必要が生じた場合は、ロールと ACL を使ってモジュールとテーブルへのアクセスを遮断します（ロールバック コンテキストは緊急復旧手段であり、日常的なオフ スイッチではありません）。
2. **依存関係のカスケード**: あるプラグインを有効化すると、前提となるパートナー プラグインも自動的に有効化される場合があります。DEV、TEST、PROD の構成を完全に一致させるため、影響を受けた**すべての**プラグインを変更チケットに記録してください。
3. **デモ データの規律**: 多くのプラグインには **「Load demo data」** チェックボックスが用意されています。デモ レコードはサンドボックスやトレーニング環境では有用ですが、本番環境（PROD）へ投入すると実際のインシデント キュー、CMDB 件数、経営レポートを汚染します。本番環境ではデモ データのチェックを外したままにしてください。
4. **ステータス表示よりも機能検証を重視する**: Application Manager 上で `Installed` / `Active` と表示されるだけでは確認の半分に過ぎません。TEST 環境で**新しいアプリケーション ロールを持つ非管理者ユーザーになりすまし**、メニューを開き、新しいテーブルにレコードを作成し、関連画面が問題なく読み込まれるかという一連の操作を最後まで実行して実機能を証明してください。

### Store アプリケーション、プラットフォーム プラグイン、更新セットの使い分け

管理者は**プラットフォーム プラグイン**、**ServiceNow Store アプリケーション**、**更新セット（Update Set）**の違いも明確に区別する必要があります。

- **プラットフォーム プラグイン（`sys_plugins`）**: ファミリー リリースに同梱されるコア機能です。一部は **All > System Applications > All Available Applications > All** から直接有効化できますが、ライセンス対象プラグインは顧客組織に紐づく **Now Support** 経由での有効化申請が必要です。
- **ServiceNow Store アプリケーション**: ライセンス同期後、ServiceNow Application Manager を通じてファミリー アップグレードとは独立して提供・更新されます。ただし Store アプリにもインスタンス分離の原則は適用されるため、PROD へ同じバージョンを導入する前に DEV と TEST でインストールして検証してください。
- **更新セットでの捕捉範囲**: プラグインの有効化自体は、更新セットによってインスタンス間を移動する**わけではありません**。DEV、TEST、PROD の各インスタンスでそれぞれプラグイン（および同一バージョンの Store アプリ）を有効化し、更新セットはその後に行った*設定カスタマイズ*（カスタム フォーム、プロパティ、ACL、プラグイン上に構築した UI ポリシーなど）の昇格にのみ使用します。

### ナビゲーション パスの確認と有効化後の ACL 点検

**Next Experience** では、個別のモジュール フォルダーを探し回るのではなく、**All > System Applications > All Available Applications > All**（または新しいリリースでは **Application Manager**）を開きます。有効化の後、UAT にサインオフする前に次の 3 つのセキュリティ項目を確認してください。
- プラグインによって追加された新しい**ロール**が、審査なしに `itil` や `snc_internal` へ広く付与されず、認可されたグループにのみ割り当てられていること。
- TEST 環境で一般ユーザーになりすまして対象モジュールをテストした際、テーブルの **ACL（`read`、`create`、`write`、`delete`）**が最小権限を強制していること。
- プラグインに同梱されたスケジュール ジョブや受信統合が、下位環境（DEV/TEST）では一時停止されるかサンドボックス エンドポイントに向けられており、顧客へ実メールを送ったり本番外部ツールへ書き込んだりしないこと。

### 試験選択肢の見分け方: プラグイン vs 更新セット vs アプリケーション カスタマイズ

**Performance Analytics Premium** や **Agent Workspace** のような新機能を複数環境へ展開する方法を問う問題では、「DEV から PROD へ更新セットでプラグインをエクスポートする」あるいは「関係者が却下したら本番環境でプラグインを無効化する」といった選択肢を即座に除外してください。どちらも ServiceNow のアーキテクチャに反しており、プラグインはインスタンスごとに明示的な有効化が必要であり、一度有効化すると無効化はできません。

### 有効化ログとクローン後の整合維持

新しいアプリケーションを環境全体に展開するときは、変更レコード内に簡潔な有効化マニフェストを残してください。

1. **プラグイン ID と Store バージョン**: Major Incident Management なら `com.snc.incident.mim` といった正確な技術 ID や Store アプリのバージョン文字列に加え、自動有効化されたすべての依存プラグインを記録します。
2. **デモ データの状態**: 履歴指標やインシデント テーブルを汚染しないよう、TEST と PROD で `Load demo data = false` であることを明記します。
3. **ロールと ACL の差分**: プラグインで導入された新規ロール（`major_incident_manager`、`communication_manager` など）を一覧化し、DEV の設定レコードを通じて適切なグループへ割り当てたうえで、本番展開前に TEST で非管理者なりすましテストを実施します。
4. **クローン後の同期**: DEV がリフレッシュ待ちの間に PROD で Store アプリやプラグインを有効化した場合は、次のカスタマイズ スプリントに入る前に PROD から DEV へのクローンを計画し、すべての下位インスタンスを同期させてください。

## TEST から PROD への安全な有効化チェックリスト

```text
1. Navigate to All > System Applications > All Available Applications > All in TEST.
2. Search exact plugin/application name; inspect description, licensing, and Dependencies list.
3. Click Install / Activate; confirm whether "Load demo data" should stay UNCHECKED.
4. Record the main plugin ID plus all dependent plugins activated in the change ticket.
5. Impersonate a test user with the newly installed role and execute a real end-to-end record workflow.
6. After UAT sign-off, activate in PROD during the change window (or request via Now Support if entitlement-gated).
7. Restrict access immediately via roles and ACLs if business approval changes after activation, because plugins cannot be deactivated.
```

:::predict クリックする前に予測してください: ある管理者が本番環境で余分なプラグインを誤って有効化してしまい、5 分後にきれいにアンインストールしたいと考えています。何ができるでしょうか。
プラグインを**無効化（Disable）または非アクティブ化（Deactivate）することはできません**。ServiceNow はプラグインの有効化を恒久的なスキーマ インストールとして扱います。不要な機能をユーザーから隠すには、**ロールと ACL** を使ってアプリケーション メニュー、モジュール、テーブルへのアクセスを制限してください（そして今後の検証は必ず DEV/TEST から実施するようにします）。
:::

:::warning プラグインとアプリケーション有効化のよくある落とし穴
- **新しいプラグインを本番環境（PROD）でいきなり有効化する**: スキーマ変更は恒久的であり簡単にオフに戻せません。必ず DEV/TEST で先に検証してください。
- **本番環境で「Load demo data」にチェックを入れる**: 架空のユーザー、CI、タスクが実際のキューとレポートへ直接混入します。
- **PROD でグレーアウトされた Activate ボタンをブラウザーの不具合と思い込む**: それはライセンス契約（Entitlement）または Now Support 経由の申請が必要であることを示す制御です。
- **前提となる依存関係の通知を見落とす**: TEST で暗黙に有効化されたパートナー プラグインが記録されず、本番変更ウィンドウで漏れてしまいます。
- **`Active` 表示を見たあと `admin` のみでサインオフする**: `admin` は多くのロール制限をバイパスするため、必ず通常のロール保持者になりすまして最初から最後まで検証してください。
:::

:::exam-lens ServiceNow CSA 試験目標 snc-2.1 プラグイン・アプリケーション チェックリスト
- **All > System Applications > All Available Applications > All** からプラグインやアプリケーションを検索・導入し、セルフサービス有効化と **Now Support** 申請ルートの違いを区別できること。
- プラグインの依存関係カスケード、**Load demo data** を避けるべき場面、そして**一度有効化したプラグインは無効化できない**（代わりにロールと ACL で制限する）という厳格なルールを説明できること。
- `Active` 表示だけに頼らず、まず非本番環境で対象ロール保持者になりすまして実機能のエンドツーエンド検証を行えること。
:::
