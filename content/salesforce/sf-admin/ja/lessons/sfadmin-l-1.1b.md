---
id: sfadmin-l-1.1b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-1.1]
lang: ja
title: "検索設定、Locale 監査、組織全体の既定値"
summary: "Global Search の検索性、検索インデックス遅延、Search Layouts、および共有モデルと連動した検索監査を解説します。"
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

:::brief 監査チケット: 大量データ移行後に Global Search からレコードが見つからない
日曜夜に 45,000 件のレガシー Warranty レコードをカスタムオブジェクトへ移行した 2 時間後、サポート担当者からシリアル番号で Global Search を検索しても 0 件になると報告が上がりました。一方でセキュリティレビュー担当者は、新規参画の委託社員がこれまで見えなかった機密 Account メモを検索結果から発見したと指摘しました。レコード欠損、インデックス遅延、検索設定無効、共有設定による新規露出のどれに該当するか切り分けてください。
:::

## Salesforce Global Search が速度、関連性、セキュリティを両立する仕組み

Salesforce Global Search はユーザーがキーワードを入力するたびに全表スキャンを行わず、非同期のトークン化**検索インデックス**を参照します。UI、API、バルクロードでレコードが作成または更新されると、検索インデックスへの反映がキュー投入され、ミリ秒単位で応答できるようになります。

検索結果にレコードが表示されるかは、2 つの独立したゲートで決まります。

1. **検索可能性とインデックス反映**: オブジェクトで Search Status が有効(カスタムオブジェクトでは Object Manager の **Allow Search** がオン)、対象項目が検索可能型(数式項目や一部暗号化項目には制限あり)、かつ作成/更新後のインデックス反映が完了していること。
2. **レコードアクセス(共有モデル)**: Global Search は **Salesforce の共有モデルを厳密に遵守**します。Organization-Wide Defaults (OWD)、Role Hierarchy、Sharing Rules、Teams、Manual Sharing で参照権がないレコードは一切返しません。

| 検索の症状 | 最初に確認する層 | 主な根本原因 |
|---|---|---|
| 管理者を含め誰もカスタムオブジェクトを検索できない | Object Manager > Object Details | カスタムオブジェクトの **Allow Search** が無効 |
| 数分前のインポート分だけ出ず古いレコードは出る | インポート時刻とレコード詳細 URL | 大量バルクロード後の検索インデックス処理待ち |
| 管理者は見つかるが標準ユーザーは 0 件 | Sharing Settings、Role Hierarchy、Sharing Rules | 標準ユーザーに該当レコードの Read 権限がない |
| Name では出るがカスタム Serial Number では出ない | 項目型と External ID / Search 設定 | 検索対象外の項目型(数式項目など) |
| 新規委託社員が想定外のレコードを検索で発見 | Sharing Rules、Public Groups、Permission Sets | 過度に広い共有ルールや `View All` 権限 |

「Global Search からデータが消えた」というチケットでは、移行失敗を疑う前に必ず既知のレコード ID を URL で開くか SOQL で確認してください。データベース内の存在を証明すれば、インデックス問題かデータ欠損かを即座に切り分けられます。

## Search Settings と Search Layouts を構成する

**Setup > Search > Search Settings** では、**Document Content Search**、**Auto-Complete**、**Search Optimization**、および **Number of Search Results Displayed per Object** など組織全体の検索挙動を調整できます。

各オブジェクトの **Search Layouts**(Object Manager > Search Layouts)では、Global Search 結果、ルックアップダイアログ、リストビューのアクションボタンに表示する列を定義します。カスタム Warranty オブジェクトの先頭 3 列に `Serial Number`、`Account`、`Status` を配置すれば、通話中のエージェントが同名レコードを何度も開く手間を減らせます。ルックアップ項目に **Lookup Filters** を設定して、新規 Order で Active Account のみを選べるようにするとデータ品質も保てます。

カスタムタブを持たないカスタムオブジェクトは標準ナビゲーションバーに表示されず、**Allow Search** がオフのままだと権限やタブに関わらず Global Search からも完全に隠れます。有効化するとインデックス処理が始まりますが、既存レコードが多い場合は反映まで時間を要します。

## Einstein Search の拡張動作を理解する

Lightning Experience の **Einstein Search** はパーソナライゼーション、入力中の即時候補、ホバー時のアクション実行を提供します。パーソナライゼーションはユーザーが所有・最近参照・共同作業したレコードの順位を上げます。

重要な点として、Einstein Search のパーソナライゼーションが変えるのは**順位**だけであり、**セキュリティ**は変わりません。委託社員が機密レコードを見つけたのは検索エンジンの不具合ではなく、`Public Read Only` などの広い OWD や共有ルールにより元々参照権を持っていたためです。直ちに共有設定を監査してください。

:::warning バルクロード直後は検索インデックス反映に遅延が出る
Data Loader で数万件をインポートした直後は、すべての新レコードが Global Search に出るまでタイムラグが発生します。移行直後の件数確認は Global Search に頼らず、レポート、リストビュー、SOQL クエリで行ってください。
:::

## 検索監査を Organization-Wide Defaults 確認と組み合わせる

委託社員の露出指摘は典型的なセキュリティ監査ケースです。見えないはずのレコードが検索に出たときは、土台から順に確認します。

1. **Setup > Security > Sharing Settings** で対象オブジェクトの **OWD** を確認します。`Public Read Only` や `Public Read/Write` なら、オブジェクト Read 権限を持つ全内部ユーザーが検索、リストビュー、レポートで見つけられます。
2. ユーザーの **Profile** や **Permission Sets** にオブジェクトの `View All` やシステム全体の `View All Data` がないか確認します。これらはレコード共有を完全にバイパスします。
3. **Public Group** 所属と **Sharing Rules** を点検し、`All Internal Users` や広範な地域グループへ誤って追加されていないか確認します。

:::predict 管理者が 200 件の `Warranty__c` をインポートした直後にシリアル番号を Global Search で検索しましたが 0 件でした。18 桁 ID の URL では正常に開け、`Allow Search` もオンです。なぜ 0 件でしょうか。
新規レコードの検索インデックス反映がまだ完了していないか、シリアル番号項目が検索対象外のデータ型(数式項目など)であるためです。
:::

## 再現性のある Locale と検索の検証チェックリスト

地域ローンチやバルク移行の後は、2 つの視点で検証結果を記録します。1 つ目は System Administrator として `Allow Search`、Search Layouts 列、移行ログとの総件数一致を確認すること。2 つ目は標準ユーザー(および制限付き委託社員/パートナーユーザー)でログインし、対象レコードが正しい Locale 表示で検索でき、機密レコードが確実に隠れていることを確認することです。

:::exam-lens 検索は共有を尊重し、Allow Search が必須
試験でカスタムオブジェクトが Global Search に出ない場合は、**Allow Search** の有効化、対象項目の検索可否/インデックス完了、共有モデルによる Read 権限の 3 点を順に確認します。逆に見てはいけないレコードが見つかる場合は、検索無効化ではなく OWD、Sharing Rules、`View All` を修正します。
:::
