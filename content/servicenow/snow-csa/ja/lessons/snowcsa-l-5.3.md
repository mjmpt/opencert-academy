---
id: snowcsa-l-5.3
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-5.3]
lang: ja
title: "インポート セットと変換マップでデータを取り込む"
summary: "外部データをステージングし、変換マップで対応付け、コーレスを使い、件数で結果を証明します。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/integrate-applications/system-import-sets/import-sets-landing-page.html
    title: "Import sets (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Import sets enable administrators to import data from various data sources"]
  - url: https://www.servicenow.com/docs/r/integrate-applications/system-import-sets/c_CreatingNewTransformMaps.html
    title: "Transform maps (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["fields in an import set and fields in an existing ServiceNow table"]
  - url: https://www.servicenow.com/docs/r/integrate-applications/system-import-sets/c_ImportDataUsingImportSets.html
    title: "Importing data using import sets (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["define a data source and transform map"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief HRから新入社員90人と既存従業員40人の綴り修正を含む130行のCSVが届きました。照合せず`sys_user`へ直接読み込むと40件の重複ができ、チケット所有者との対応も崩れます。Import Setでステージングし、`user_name`をコーレスにしたTransform Mapを使い、Transform Historyですべての行を照合します。
:::

## Import Setの取込経路

外部ファイルは本番テーブルへ直接入れず、**Import Set**で2段階に分けます。まず一時ステージング テーブルに読み込み、次にField Map、Choice Action、コーレスに従い対象へ変換します。`import_admin`、`import_transformer`または`admin`などのロールで、取込とセキュリティ管理を分離できます。

```oca-walkthrough
{
  "id": "snowcsa-l-5-3-import-flow",
  "mode": "flow",
  "title": "ServiceNowインポート セットとコーレスの流れ",
  "caption": "HRファイルをImport Setテーブルにステージングし、コーレス照合でsys_userへ変換し、Transform Historyで件数を照合する流れです。",
  "trademark": "Original OpenCert Academy architectural diagram based on ServiceNow Platform documentation. ServiceNow is a proprietary product and trademark of ServiceNow, Inc. OpenCert Academy is not affiliated with or endorsed by ServiceNow, Inc.",
  "nodes": [
    { "id": "src", "label": "1. データ ソース", "sub": "CSV / Excel / JDBC / HTTP" },
    { "id": "stg", "label": "2. インポート セット テーブル", "sub": "Staging rows (sys_import_set_row)" },
    { "id": "map", "label": "3. 変換マップ", "sub": "Field Maps + Coalesce: user_name" },
    { "id": "tgt", "label": "4. 対象テーブル", "sub": "sys_user (Update 40 / Insert 90)" },
    { "id": "hist", "label": "5. 変換履歴", "sub": "Inserted, Updated, Skipped, Errors" }
  ],
  "edges": [
    { "from": "src", "to": "stg" },
    { "from": "stg", "to": "map" },
    { "from": "map", "to": "tgt" },
    { "from": "map", "to": "hist" }
  ],
  "steps": [
    {
      "active": ["src", "stg"],
      "label": "外部行を安全にステージング",
      "note": "Load DataでCSVの130行を一時Import Setステージング テーブルに読み込みます。sys_userを変更する前に見出し、文字コード、空欄を確認できます。"
    },
    {
      "active": ["stg", "map"],
      "label": "ステージング列を対象フィールドに対応付け",
      "note": "Transform Mapでステージング列とsys_userフィールドを対応付けます。Auto Map Matching Fields、Mapping Assist、または値を整えるフィールド スクリプトを使えます。"
    },
    {
      "active": ["map", "tgt"],
      "label": "コーレスで更新または挿入を決定",
      "note": "user_nameでCoalesce=trueにすると、既存ユーザー40件は重複せず更新され、未登録ユーザー90件はsys_userに新規挿入されます。"
    },
    {
      "active": ["map", "hist"],
      "label": "変換履歴で件数を照合",
      "note": "Inserted (90) + Updated (40) + Ignored/Skipped (0) + Errors (0)がステージングした130行と一致することを確かめ、sys_userの対象レコードを抜き取り確認します。"
    }
  ]
}
```

単発取込は**System Import Sets > Load Data**、定期取込は**Data Source（`sys_data_source`）**と**Scheduled Data Import（`scheduled_import_set`）**を使えます。ソースはCSV、Excel、XML、JSON、JDBC、LDAP、HTTP/SCP/SFTPなどです。社内ネットワークから取得する場合MID Serverを経由することがあります。読み込み行は`sys_import_set_row`を拡張したステージング テーブルに置き、文字コード、切り詰め、空値を対象変更前に調べます。Import Set Cleanerが古いステージングを削除するため、恒久的な業務データをそこに置きません。

## Transform Mapとコーレス

**Transform Map（`sys_transform_map`）**は1つのステージング テーブルと1つの対象テーブル（`sys_user`、`cmn_location`など）の対応を定義します。検証後はそのステージング テーブルに読み込む次回以降にも再利用できます。複数フィードからCMDBへ取り込む場合は、単一テーブルのコーレスより、IREを使うIntegrationHub ETL / Robust Import Set Transformsを検討します。

| 機能 | 動作 | 注意点 |
|---|---|---|
| **Auto Map Matching Fields** | 名前が一致する列を自動対応 | 見出しと内部名が同じとは限らず、全件確認 |
| **Mapping Assist** | 名前の違う列を画面で選んで対応 | ステージング ディクショナリで型を確認 |
| **Coalesce = true** | 一致なら更新、不一致なら挿入 | `user_name`、`employee_number`など安定キー |
| **複数Coalesce列** | すべて一致した場合だけ既存扱い（AND） | 1列でも違えば新規挿入 |
| **Coalesceなし** | 毎回すべて新規挿入 | 再実行すると重複 |

`Coalesce empty fields`を有効にすると空キー同士が一致し誤更新する場合があります。主キーでは、nullを照合する意図がなければ無効にします。大小文字の違いを含む識別子では`Coalesce case sensitive`も確認します。ReferenceまたはChoice Field Mapの**Choice action**は未知の値への対応を決めます。`create`は未知の参照や選択肢を作る場合があり、`Austin Annex`の誤記から不要な場所レコードができる恐れがあります。`ignore`はそのフィールドだけ適用せず行を処理し、`reject`は行全体を拒否して履歴にエラーを残します。

**Run business rules**は変換時にBusiness Rule、Flow、通知を動かします。無効化は大量処理で性能を上げても監査や参照整合性の自動処理を飛ばすため、承認が必要です。**Enforce mandatory fields**の`None`、`Only mapped fields`、`All fields`も確認します。`sys_transform_script`には`onStart`、`onBefore`、`onAfter`、`onComplete`、`onForeignInsert`、`onChoiceCreate`があります。例えば`onBefore`で`source.u_user_name`が空なら`ignore = true;`として不正行を除外します。

## Transform Historyで照合する

進捗バーが100%でも完了とは限りません。**System Import Sets > Administration > Transform History**から`sys_import_set_run`を開き、結果と入力数を照合します。

```text
Import Set:     ISET0010482 (ステージング済み130行)
Transform Map:  HR User Sync v3 (Coalesce: user_name)
Transform Run:  Inserted 90 | Updated 40 | Ignored 0 | Skipped 0 | Errors 0
Spot Checks:    sys_userで更新ユーザー3件 + 新規挿入ユーザー3件を確認済み
```

この照合は件数だけの作業ではありません。更新対象は既存ユーザーの同じ`sys_id`を保ち、担当チケットやグループ所属が別アカウントへ分離されないことを確認します。挿入されたユーザーには正しい部門や拠点の参照が設定されているかも見ます。異常行を直して再取込する場合は、元のImport SetとTransform Runをチケットに記録し、同じ行を二重処理していないか確かめます。TESTでの記録例です。130行は`Inserted + Updated + Ignored + Skipped + Errors`で説明します。Error、Ignored、Skippedは定期実行前に調査します。更新専用のはずなのにInsertedが多ければ、空白、大小文字、重複キーを疑います。更新3件と挿入3件以上を対象テーブルで確認し、参照が正しい`sys_id`を指すことも調べます。

:::warning 変更される表示名でコーレスしない
`name`のような可変値でユーザーをコーレスすると、氏名変更が重複アカウントになることがあります。Choice actionが`create`のままだと、部署や場所の誤記から不要レコードが作られます。不変のキーを確認し、`ignore`または`reject`を意図して選びます。
:::

:::predict どのフィールドにも`Coalesce = true`を付けずに、130行のHRファイルをTESTで2回変換したら、2回目はどうなりますか。
**130件がさらに挿入されます（2回で計260件）。** コーレスや重複を拒否するScriptがなければ各行は新規として処理されます。
:::

:::exam-lens CSA Import SetsとTransform Mapsの確認点
- **Load Data**またはData Sourceから、外部データをステージング テーブルへ読み込みます。
- Transform Mapはステージング列を1つの対象へ対応させます。Choice action、Run business rules、Transform Scriptも確認します。
- コーレス一致は更新、不一致は挿入です。複数列はANDで照合し、空値の扱いを確認します。
- Transform HistoryのInserted、Updated、Ignored、Skipped、Errorsを入力総数と照合し、本番前に対象レコードを確認します。
:::
