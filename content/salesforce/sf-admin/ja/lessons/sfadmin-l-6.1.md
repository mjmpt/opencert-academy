---
id: sfadmin-l-6.1
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-6.1]
lang: ja
title: "データの安全なインポート、エクスポート、一括更新"
summary: "Data Import Wizard と Data Loader の使い分け、External ID upsert、Export All、Hard Delete、Insert null values を解説します。"
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-security-and-data-management/review-data-management
    title: "Practice Data and Analytics Management (Trailhead)"
    checked: 2026-12-11
    expect: ["Practice Data and Analytics Management", "Data Import Wizard"]
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-security-and-data-management
    title: "Cert Prep Data and Automation (Trailhead)"
    checked: 2026-12-11
    expect: ["Cert Prep: Platform Administrator: Data and Automation", "Practice Data and Analytics Management"]
  - url: https://trailhead.salesforce.com/content/learn/modules/lex_implementation_data_management/lex_implementation_data_import
    title: "Import Data (Trailhead)"
    checked: 2026-12-23
    expect: ["150 million records", "Bulk Data Load Jobs"]
  - url: https://help.salesforce.com/s/articleView?id=configuring_the_data_loader.htm&language=en_US&type=0
    title: "Data Loader settings and bulk API modes"
    checked: 2026-12-23
    expect: ["Insert null values", "Empty field values are ignored"]
  - url: https://trailhead.salesforce.com/content/learn/projects/import-and-export-with-data-management-tools/use-the-data-import-wizard
    title: "Use the Data Import Wizard (Trailhead software screenshot and exercise)"
    checked: 2026-12-23
    expect: ["Launch Wizard", "Address Line 1", "Lead Owner"]
  - url: https://www.salesforce.com/company/legal/intellectual-property/
    title: "Salesforce trademark attribution and software screenshot guidance"
    checked: 2026-12-23
    expect: ["Screenshots of Software", "educational tutorials"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief データ移行チケット: 120,000 件の Account 投入と安全なバックアップ取得
来週金曜日に買収が完了し、旧システムの顧客 Account 120,000 件、Contact 240,000 件、カスタム `Warranty__c` レコード 18,000 件を Salesforce へ投入します。同時にコンプライアンス部門から、アーカイブ済み Task と論理削除済みレコードを含む月次フルバックアップを求められました。適切な入出力ツール(**Data Import Wizard**、**Data Loader**、**Data Export Service**)を選び、External ID 付き CSV を準備し、Sandbox で小規模バッチを検証したうえで自動化を壊さずに一括更新を行う必要があります。
:::

## Data Import Wizard と Data Loader を適切に選ぶ

Salesforce には主要な宣言的データロードツールが 2 つあります。最初に正しい方を選べば切り分け時間を大幅に節約できます。

| 機能・制限 | Data Import Wizard(ブラウザ内) | Data Loader(デスクトップ / CLI) |
|---|---|---|
| **1 回あたり最大件数** | **50,000 件** | **Bulk API は 500 万件、Bulk API 2.0 は 1 億 5,000 万件** |
| **対応オブジェクト** | Account、Contact、Lead、Solution、Campaign Member、**カスタムオブジェクト** | **すべての標準・カスタムオブジェクト**(Opportunity、Case、Product 含む) |
| **サポート操作** | Insert、Update、Upsert | Insert、Update、**Upsert、Delete、Hard Delete、Export、Export All** |
| **自動化 / 重複** | Workflow ルールとプロセスの実行を選べます。Apex トリガーは実行されます。 | 対象のレコード自動化が実行される場合があります。CLI のバッチ処理は Windows で利用できます。 |
| **最適な用途** | 管理者やパワーユーザーによる単発小規模ロード | 大規模移行、夜間自動ロード、削除、Opportunity / Case |

API モードごとの上限は [Data Loader の機能ガイド](https://developer.salesforce.com/tools/data-loader) で確認してください。Apex トリガーや任意の Workflow ルールとプロセスについては、[インポート時の自動化の動作](https://help.salesforce.com/s/articleView?id=000386969&language=en_US&type=1) に記載されています。

完全新規レコードには **Insert**、15 桁または 18 桁の Salesforce `Id` で既存レコードを直すなら **Update**、一意な **External ID**(または Salesforce `Id`)を使って新規挿入と更新を 1 回でまとめるなら **Upsert** を選びます。

## 移行シナリオに適したデータツールを決める

本番レコードを触る前に、この決定ツリーで適切な Salesforce データ管理ツールを確認しましょう。

```oca-lab
{
  "id": "sfadmin-l-6-1-import-tool-choice",
  "type": "branch",
  "title": "Data Import Wizard、Data Loader、Data Export Service の選択",
  "prompt": "各データ量、対象オブジェクト、操作要件に合致するツールを選んでください。",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce and Data Loader are trademarks of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "start": "load",
  "nodes": {
    "load": {
      "prompt": "1 回の移行ウィンドウで CSV から Account 120,000 件と Opportunity 30,000 件を Insert する必要があります。どのツールが対応できますか。",
      "choices": [
        {
          "label": "Data Loader(デスクトップまたは Bulk API 付き CLI)",
          "next": "backup",
          "verdict": "best",
          "outcome": "正しいツールを選択",
          "explain": "Data Import Wizard は 50,000 件が上限で、Opportunity に対応していません。Data Loader は Opportunity に対応し、この件数ならどちらの Bulk API モードでも処理できます。"
        },
        {
          "label": "Setup の Data Import Wizard",
          "verdict": "avoid",
          "outcome": "上限超過および非対応オブジェクト",
          "explain": "Data Import Wizard は 50,000 件で頭打ちとなり、標準 Opportunity はインポートできません。"
        }
      ]
    },
    "backup": {
      "prompt": "監査用に Task のエクスポートにはアーカイブ済み活動、別のカスタム監査オブジェクトのエクスポートには論理削除済みの行を含めます。どの Data Loader 操作を使いますか。",
      "choices": [
        {
          "label": "Export All",
          "verdict": "best",
          "outcome": "削除済み・アーカイブ済み行を含む",
          "explain": "オブジェクトごとに Export All を選びます。条件に一致し、アクセス可能なアーカイブ済み Task や論理削除済みの監査レコードを含めて取得できます。"
        },
        {
          "label": "通常の Export",
          "verdict": "avoid",
          "outcome": "アーカイブ・削除済み行が欠落",
          "explain": "通常の Export は Recycle Bin 内の論理削除行とアーカイブ済み Task/Event を返しません。"
        }
      ]
    }
  }
}
```

### CSV を送信する前に Lead の項目マッピングを確認する

Trailhead Playground または研修用 Sandbox の **Setup** を開き、**Quick Find** で **Data Import Wizard** を選択します。**Launch Wizard**、**Leads**、**Add new records**、**CSV** の順に選択します。テスト用 CSV をアップロードして **Next** に進み、**Address Line 1** 行が未割り当てなら、その行の **Map** を選びます。画面は、この CSV 列のマッピング先を選ぶダイアログです。

住所の列を **Street** に対応付けたら、確認ページでもマッピングを見直します。**City** がマッピングされていても **Street** は入力されません。必須項目と割り当てを確認してから、研修環境で少数のレコードをインポートします。**Quick Find** から **Bulk Data Load Jobs** を開いて結果を調べ、成功した Lead の Street と City を CSV と照合してください。サンプル ファイルと他の項目の手順は [Salesforce の製品画面付き演習](https://trailhead.salesforce.com/content/learn/projects/import-and-export-with-data-management-tools/use-the-data-import-wizard#launch-the-data-import-wizard) を参照できます。

```oca-walkthrough
{
  "id": "sfadmin-l-6-1-import-field-mapping",
  "mode": "screen",
  "platform": "Salesforce Data Import Wizard",
  "title": "CSV を送信する前に Lead の項目マッピングを確認する",
  "trademark": "The Data Import Wizard screenshot is a copyright of Salesforce, Inc. It is reproduced for instruction under the Salesforce educational screenshot guidelines. Salesforce is a trademark of Salesforce, Inc. OpenCert Academy is independent of Salesforce.",
  "steps": [
    {
      "label": "Street を選ぶ",
      "img": "/static/course/sf-admin/import-field-mapping.webp",
      "alt": "Address Line 1 の項目マッピング ダイアログで選択された Street",
      "hotspots": [
        {
          "x": 53.02226935,
          "y": 58.59375,
          "w": 44.75079533,
          "h": 5.46875
        }
      ],
      "note": "CSV の Address Line 1 列の割り当て先として Street を選びます。City は別の項目にマッピングします。"
    },
    {
      "label": "マッピングを確定する",
      "img": "/static/course/sf-admin/import-field-mapping.webp",
      "alt": "Address Line 1 の項目マッピング ダイアログ内の Map ボタン",
      "hotspots": [
        {
          "x": 91.09225875,
          "y": 89.0625,
          "w": 6.36267232,
          "h": 6.0546875
        }
      ],
      "note": "Map を選ぶとこの項目の割り当てが保存されます。表に戻り、Address Line 1 の割り当て先が Street になっているか確認してください。"
    }
  ]
}
```

## 子オブジェクトより先に親オブジェクトを読み込む

レコード間に関連がある場合は投入順序が重要です。今回の買収移行では次の順で進めます。

1. **まず Account を Insert** し、新たに採番された 18 桁の Salesforce `Id` を含む Data Loader の **Success CSV** を保存します。
2. 旧 ERP の Account キー(**External ID** 項目 `Legacy_ID__c` など)をマップするか、Success CSV を VLOOKUP / XLOOKUP で突合して Contact、Opportunity、`Warranty__c` の `AccountId` を埋めます。
3. **Contact、Opportunity、最後に子レコードの順で Insert** し、Flow や Apex トリガーが走る場合はバッチサイズを適切に抑えます。

必ず Full Copy Sandbox で **10 件のパイロットバッチ**を先に流してください。UI 上で作成レコードを確認し、選択リスト値、通貨コード、日付形式(`YYYY-MM-DD`)、所有権が期待どおりであり、実顧客に想定外のメールアラートが飛んでいないことを確かめます。

## 定期バックアップ、Export All、一括更新

組織全体の定期バックアップには、エディションに応じて週次または月次でネイティブの **Data Export Service**(**Setup** の **Quick Find** で **Data Export** を検索)をスケジュールします。48 時間ダウンロード可能な ZIP 圧縮 CSV 一式が生成されます。特定オブジェクトについてゴミ箱内の削除済み行やアーカイブ済み Task / Event を含めオンデマンド取得したいときは **Data Loader `Export All`** を使います。

CSV 往復が不要な定型更新には、Setup 組み込みの一括ツールを確認しましょう。

- **Mass Transfer Records**: Account、Lead、Case、カスタムオブジェクトの所有権再割り当て(退職やテリトリー再編に有効)。
- **Mass Update Addresses**: 一致レコードの都道府県・国表記の標準化。
- **Mass Delete Records**: 不要なテスト Lead、Account、Case の整理(15 日間ゴミ箱へ移動)。

:::warning Hard Delete はゴミ箱をバイパスして恒久削除する
Data Loader の **Delete** はレコードを 15 日間ゴミ箱へ移します(復元可能)。一方 **Hard Delete**(`Bulk API Hard Delete` 権限が必要な Bulk API オプション)はゴミ箱を経由せず**即時かつ恒久的に削除**します。Delete / Hard Delete 実行前には必ず完全な CSV バックアップを取得してください。
:::

:::predict SOAP モードの Data Loader で Account 500 件を更新したところ、CSV が空欄だった BillingCity が消えました。該当する設定は何ですか。Bulk API モードではどうなりますか。
**Settings > Settings** の **Insert null values** を有効にした SOAP モードでは、マッピング済みの空欄が既存の値を消去する場合があります。どちらの Bulk API モードも更新時の空欄を無視します。項目を空にするには CSV に `#N/A` を指定します。Sandbox で編集可能かつ空欄にできる項目を使い、2 件の既存 Account の `BillingCity` にそれぞれ空欄と `#N/A` を入力します。Bulk API では、前者の都市名は残り、後者の値は消去されます。
:::

## すべての本番データロードを文書化する

すべての本番データチケットに 4 つの成果物を添付します。投入前バックアップ CSV(または Data Export 確認)、項目マッピング `.sdl` ファイル、`Success` と `Error` CSV の件数記録、そしてエラー行が解消済みであることの確認記録です。

## Data Loader バッチ更新時にデータ品質を守る

バッチサイズを最大値のまま放置すると、大規模更新が自動化や連携 API を圧迫します。毎回次の 4 つのガードレールを意識してください。

- **API モードの理解**: 大量ロード既定の **Bulk API** は最大 10,000 行単位の非同期並列処理で API コール消費を抑えます(SOAP API は最大 200 行)。複雑な行ロックエラー(`UNABLE_TO_LOCK_ROW`)が出る場合は Bulk API を切るかバッチサイズを下げます。
- **Date/Time インポートのタイムゾーン**: Data Loader は `DateTime` 列に ISO UTC 形式(`YYYY-MM-DDTHH:MM:SS.sssZ`)を期待します。現地時刻文字列をオフセットなしで入れると全時刻が数時間ずれます。
- **`.sdl` マッピングファイルのバージョン管理**: 再利用可能なマッピングファイルを保存しておけば、毎月の定例インポートで列マッピングの手動ミスを防げます。
- **自動化の副作用確認**: **Data Loader は UI 保存と同様に有効な Flow、Validation Rule、Trigger、Email Alert を発火させます**。50,000 件の Case を更新して 50,000 通の誤通知メールを送らないよう、事前に必ず関係者と調整してください。

## ロールバック計画とロード後突合チェックを準備する

本番移行では、Data Loader の Run を押す**前に**ロールバック計画を文書化します。事前バックアップ CSV が開けること、ソース出力との行数が一致していること、開始・終了時刻をチケットへ残すことを徹底します。

ロード直後は独立した 3 つの突合確認を実施してください。

1. **行数突合**: `ソース CSV 行数 = Success CSV 行数 + Error CSV 行数` で説明不能な差分がゼロであること。
2. **UI サンプル確認**: 管理者だけでなく標準ユーザーでもランダム 5 件を開き、ルックアップ、日付、通貨、選択リスト、所有権を検証。
3. **下流自動化確認**: **Paused and Failed Flow Interviews** にエラーが出ていないこと、Duplicate Rule が正規行を誤ブロックしていないこと、定期レポートの集計が一致すること。

`.sdl` マッピングファイルと承認済み突合サマリーを残し、四半期ごとに **Data Export Service** ZIP から Sandbox への復元テストを行って非常時手順の有効性を実証しておきましょう。

:::exam-lens インポート ツールと空欄の処理を確認する
試験では **Data Import Wizard**(最大 50,000 件、Opportunity/Case 非対応、Delete/Export 不可)と **Data Loader**(Bulk API のバージョンにより上限が異なり、Delete/Hard Delete/Export/Export All に対応)の比較が頻出します。**Upsert** には **External ID**(または Salesforce ID)、**Export All** はゴミ箱とアーカイブ行を含むこと、そして**Insert null values** が空欄の上書きを制御するのは SOAP モードの場合です。
:::
