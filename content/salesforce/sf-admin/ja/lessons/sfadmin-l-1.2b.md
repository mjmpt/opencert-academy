---
id: sfadmin-l-1.2b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-1.2]
lang: ja
title: "ユーザーライフサイクル、List View 管理、Homepage 復旧"
summary: "退職時の Freeze と Deactivate の使い分け、自動化依存関係の移行、List View および Homepage のガバナンスを扱います。"
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-setup-and-objects/get-started-with-administrator-certification-prep
    title: "Get Started with Administrator Certification Prep (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Platform Administrator Certification", "Configuration and setup"]
  - url: https://trailhead.salesforce.com/credentials/administrator
    title: "Salesforce Certified Platform Administrator (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Certified Platform Administrator", "Certified Platform Administrators are Salesforce pros"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief オフボーディングチケット: Case と定期レポートを所有する社員の緊急退職
進行中の更新四半期の午後 2 時に、アカウントエグゼクティブ 1 名が急遽退職することになりました。セキュリティチームは 5 分以内の即時ログイン停止を求めています。一方で営業 VP からは、そのユーザーが進行中の Opportunity を 140 件所有し、Web-to-Case の割り当てルールのデフォルト所有者であり、さらに経営陣向けダッシュボード 2 つの Running User を務めているとの警告が入りました。すぐにアカウントを無効化すると失敗したり自動化が停止したりするため、**Freeze** で先にロックし、依存関係を計画的に移行してから **Deactivate** する正しい手順を踏む必要があります。
:::

## まず Freeze し、次に Deactivate する

Salesforce では、監査証跡、過去のレコード所有履歴、Chatter 投稿、`CreatedById` / `LastModifiedById` が恒久的なユーザー ID に依存しているため、User レコードを削除できません。その代わり、管理者は **Freeze** と **Deactivate** という 2 つの明確に異なるライフサイクル操作を使い分けます。

| 操作 | ログインを即停止できるか | User License を解放するか | 自動化の依存関係でブロックされるか | 主な用途 |
|---|---|---|---|---|
| **Freeze** | はい | **いいえ**(ライセンス消費継続) | いいえ | 緊急退職、休職、セキュリティ調査時の即時ロックアウト |
| **Deactivate** | はい | **はい**(プールへ返却) | **はい**(既定所有者、承認者、Running User など) | 依存関係の移行完了後の恒久オフボーディング |

セキュリティ部門から「今すぐこのユーザーを締め出してほしい」と要請されたら、User 詳細ページで即座に **Freeze** をクリックします。Freeze は自動化の参照先を解きほぐすのを待たずに数秒でアクティブおよび新規のログインを遮断します。ロックアウトが完了してから、落ち着いてすべての依存関係を確認および移管し、最後に **Deactivate** をクリックして有償ライセンスを回収してください。

## 無効化のブロッカーを系統的に解消する

プラットフォームの自動化から参照されているユーザーを無効化しようとすると、Salesforce は操作をブロックし、どの機能が依存しているか警告します。シニアユーザーや管理者を無効化する前には、次の 5 つの代表的なブロッカーを確認してください。

1. **Workflow / Assignment / Escalation Rule**: Case のデフォルト所有者、Lead 割り当て先、または Automated Case User。
2. **Approval Process**: 指定された代理承認者(delegated approver)や固定の承認ステップ担当者。
3. **カスタム階層項目**: 階層カスタム設定や Flow が参照するルックアップ項目内のユーザー参照。
4. **Dashboard と定期レポート**: **Running User** が無効化された Dashboard はエラーとなり、アクティブユーザーへ変更するまで更新されません。
5. **Apex スケジュールジョブおよび Email-to-Case / 外部連携**: 退職ユーザーのコンテキストで動くヘッドレス処理や半自動ジョブが静かに停止するか失敗します。

アクティブな Account、進行中の Opportunity、オープンな Case、未処理の Lead の所有権移管には、**Mass Transfer Records**(Setup > Data > Mass Transfer Records)または Data Loader を使います。Account を移管する際の便利な注意点として、Salesforce は同じウィザード内でクローズ済み Opportunity、他者所有のオープン Opportunity、クローズ済み Case も一緒に移管するかどうかを選択させます。他の現役営業担当が所有する過去レコードまで誤って上書きしないよう、チェックボックスを慎重に確認してください。

:::warning 退職者の User レコードを後任者へ再利用してはいけない
退職した社員の User レコードについて名前、メール、Username を書き換えて後任者に渡すと、監査履歴が破壊され(`CreatedBy` や `LastModifiedBy` で新入社員が数年前の操作をしたことになってしまう)、過去の非公開 Chatter や個人 List View、非公開レポートフォルダが漏えいするリスクがあります。必ず Freeze、Deactivate を行い、後任者には新規 User レコードを作成してください。
:::

## 孤立した個人資産を回収し List View を統治する

退職ユーザーは、チームが依存している共有 **List View**、個人 **Report Folder**、**Dashboard** サブスクリプションを残しがちです。無効化の前後で次のガバナンス確認を行いましょう。

- 現役チームが使っている共有 List View は、専用のサービス/管理者アカウントへ所有権を移すか、`EMEA_Open_Renewals_50k` のような命名規則で作り直します。
- **Manage Public List Views** 権限は管理者とパワーユーザーのみに制限します。無制限に付与すると、`Dave Test 2025` や `Temp Copy` のような放置された一回限りのフィルターで選択画面が埋め尽くされます。
- **Public Group**、**Queue**、**Account/Opportunity Team** から非アクティブユーザーを外し、ラウンドロビン割り当てや Case アラートが誰も監視していない宛先へ飛ばないようにします。

退職者が自身の非公開フォルダに重要な **My Private** レポートを残している場合は、**Manage All Private Reports and Dashboards** 権限を持つ管理者が API や Workbench / Inspector で該当フォルダを検索して取得し、チケットをクローズする前に共有チームフォルダへ移動できます。

## Lightning Home Page の割り当てを保護し復旧する

ユーザーや Profile の整理中によく起きる隠れた障害が、Profile に割り当てた Lightning Home Page を無効化したり、Org Default を設定しないままアプリ割り当てを変更したりすることです。影響を受けたユーザーは、ログイン後に空白キャンバスを見たりユーティリティコンポーネントを失ったりします。

Home Page ガバナンスでは次の 3 つのガードレールを守ってください。

1. どのユーザーも未構成のフォールバック画面に落ちないよう、テスト済みの **Org Default** Home Page を常に割り当てておきます。
2. 異なるダッシュボードグラフやクイックアクションが本当に必要なチームに対してのみ、**App と Profile** ごとに専用 Home Page を割り当て、管理表へ記録します。
3. 本番で削除や再割り当てを行う前に、古い Lightning Page を Sandbox やソース管理へバックアップしておき、万一の復旧を数時間でなく 2 分で終えられるようにします。

:::predict 営業担当者が金曜日の午後に退職しました。管理者は金曜 17:00 に **Freeze** をクリックし、ログインできないことを確認しました。月曜日に人事部から、なぜ **Company Information** の利用可能 Salesforce ライセンス数が 0 のままなのか質問されました。どの手順が抜けていますか。
Freeze はログインを即時遮断しますが、User License は**解放しません**。管理者は自動化の依存関係と所有レコードを移管したうえで、User レコードの **Deactivate** をクリックしてライセンスをプールへ戻す必要があります。
:::

## オフボーディングの監査証跡を記録する

緊急オフボーディングのチケットをクローズするときは、4 つの証跡を記録します。Freeze した時刻、オープン Opportunity と Case を引き継いだ移管先所有者、スケジュール済みダッシュボードと割り当てルールがアクティブユーザーを指していることの確認、そして **Company Information** でライセンスが利用可能枠へ戻った画面記録またはメモです。さらに四半期ごとに **Freeze** 中のユーザーを定期点検し、放置アカウントが何ヶ月も有償ライセンスを消費し続けないよう防ぎます。

## Delegated Administration とパスワードリセットルールを監査する

中規模組織では、パスワードリセットやローカル Public Group へのユーザー追加といった定型管理を、**Delegated Administration**(Setup > Security > Delegated Administration)で地域マネージャーへ委任することがよくあります。オフボーディングチェックリストに委任グループの確認も組み込み、退職するマネージャーが地域チームのユーザー管理権限を保持し続けないようにしてください。

あわせて四半期ごとに **Password Policies** と **Session Settings** も確認します。パスワード有効期限、複雑性要件、ロックアウトしきい値、セッションタイムアウトが組織のセキュリティ基準と一致しているか点検しましょう。ピーク営業時間帯にロックアウトの問い合わせを受けたときは、セキュリティチームへエスカレーションする前に、まず User 詳細ページの **Login History** を確認し、パスワード誤り(`Invalid Password`)、期限切れ SSO アサーション(`SAML Assertion Invalid`)、ログイン時間外(`Restricted Login Hours`)、`Frozen` アカウントのどれなのかを切り分けます。

:::exam-lens Freeze が必要な場面と Deactivate を阻む要因を押さえる
試験では即時退職のシナリオが頻出します。ブロッカー解消を待たず即座にログインを止めるなら **Freeze** を選びます。User License を回収するには **Deactivate** が必須であること、User レコードは削除も再利用もできないこと、そして **Running User** が無効化されるとダッシュボード更新が失敗することを確実に覚えておいてください。
:::
