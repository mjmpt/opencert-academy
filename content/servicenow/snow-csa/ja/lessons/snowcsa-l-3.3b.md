---
id: snowcsa-l-3.3b
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-3.3]
lang: ja
title: "チーム作業管理のための Visual Task Boards"
summary: "データ駆動型およびフリーフォーム型のタスク ボードを適切に使い分け、レーンとカードを設定し、ボードが適している場面とリストが適している場面を説明します。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-user-interface/visual-task-boards/r_TaskCards.html
    title: "Working with VTB cards (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Visual Task Board task cards can represent a personal task"]
  - url: https://www.servicenow.com/docs/r/platform-user-interface/visual-task-boards/configuring-vis-task-boards.html
    title: "Customizing and configuring Visual Task Boards (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["customize individual Visual Task Boards to display your tasks"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 朝会（スタンドアップ）の近代化: 08:30 時点の古い CSV エクスポートをライブの Visual Task Board に置き換える
運用チームは午前 9 時からの朝会を、8 時 30 分にエクスポートした時点ですでに古くなっているスプレッドシートで行っています。`incident` テーブル上に**データ駆動型 Visual Task Board（VTB）**を直接構築すれば、レーンがライブの `State` 列になり、朝会中にカードをドラッグするだけで更新された `State` が即座に実際のデータベース レコードへ書き戻されます。
:::

## 3 種類の Visual Task Board（VTB）の比較

ServiceNow は、`task` を拡張する任意のテーブル向けに、**フリーフォーム（Freeform）**ボードと 2 つの**データ駆動型（Data-Driven）**モード（**フレキシブル Flexible** と **ガイド付き Guided**）を提供しています。

| VTB タイプ | カードとレーンのソース | 列（レーン）をまたいでカードをドラッグした効果 | 最適な用途 |
|---|---|---|---|
| **フリーフォーム ボード（Freeform Board）** | 個人用のボード専用カード（`vtb_card` / プライベート タスク）とカスタム レーン名 | ボード上のレイアウトのみを更新し、**実際の Incident/Task レコードは一切変更しません** | 個人のメモ書き、アドホックなプロジェクト チェックリスト |
| **データ駆動型: ガイド付きボード（Guided Board）** | `task` 拡張テーブルのライブ レコード。レーンは**選択肢/参照フィールド**（例: `State`）に厳密にバインド | **移動先のレーンのフィールド値を基盤レコードへ直接書き込みます**（ACL/UI ポリシー/ビジネス ルールの制御を受ける） | カードを動かすだけでチケット状態がリアルタイム更新される毎日のチーム朝会 |
| **データ駆動型: フレキシブル ボード（Flexible Board）** | `task` 拡張テーブルのライブ レコード。単一フィールドから独立したカスタム レーン名 | **基盤レコードの `State` フィールドを変えずに**カスタムの視覚レーン間でカードを移動します | プロセス状態を変更せずにライブ チケットを視覚的にグループ化したい場合 |

**素早い作成ショートカット**: `task` 拡張テーブルの任意のフィルター済みリスト（例: `incident.list`）を開き、任意の選択肢または参照列ヘッダー（`State` や `Assigned to` など）を右クリックして **Show Visual Task Board** を選ぶと、即座にライブのデータ駆動型ボードを起動できます。

### Guided vs Flexible vs Freeform: CSA 試験でのトレードオフ

どの VTB モードを選ぶかによって、ボード上の操作が本番の業務チケットを更新するのか、ローカルな視覚整理に留まるのかが決まります。

- **データ駆動型: Guided** は、`State` や `Assigned to` といった実際のフィールドにレーンが直結するため、ライブの運用トリアージに最適です。カードをドラッグすると実際のチケット列が即座に更新され、ビジネス ルールが走り、SLA 状態が更新され、設定されていれば通知も送信されます。
- **データ駆動型: Flexible** は、カードをライブの `task` レコードに紐づけたまま保持するためカードを開けば最新のチケット項目や更新を確認できますが、レーン自体はデータベース フィールドではなくプライベートな視覚グループ（`Today`、`Waiting on Vendor`、`Follow-up`）です。Flexible レーン間でカードをドラッグしても、基盤テーブルの `State` や `Assignment group` は変更されません。
- **Freeform** は `incident`、`problem`、`task.list` には存在しない独立した `vtb_card` レコードを作成します。スプリントの振り返りや一時的な管理者チェックリストには便利ですが、ITIL の SLA やカタログ ワークフロー、標準的な運用レポートを備えていないため、監査対象のインシデントや変更レコードの代替としては絶対に使ってはなりません。

## スイムレーン、ラベル、WIP 上限、Card View カスタマイズ

- **スイムレーン（Swimlanes）**: 2 つ目のフィールド（`Priority` や `Assignment group` など）でグループ化した水平行を追加し、P1 の滞留ボトルネックを一目で把握できます。
- **ラベル（Labels）**: 朝会で素早く目を引くための色付き視覚タグ（例: `Waiting on Vendor`、`Change Window`）です。
- **レーン WIP（Work-in-Progress）上限**: カード枚数がチームのしきい値を超えた際に過負荷レーンを視覚的に強調します（データベース ロックではなく、朝会リーダー向けのプロセス上の警告シグナルです）。
- **Card View レイアウト**: VTB の **Card View** フォーム レイアウトを通じて、各カードに表示する判断用フィールド（`Priority`、`Assignment group`、`Opened`、`Short description`）を設定します。カードは簡潔に（4〜5 項目程度）保ってください。12 個もの項目を詰め込むと朝会のテンポが落ちますし、Card View はあくまで表示用ビューに過ぎないためカードに表示されていない項目があってもテーブル データが消えているわけではありません。

## 朝会ボードの構成と境界検証

```text
Board: Operations Daily Incident Standup
Type: Data-Driven (Guided) on table: incident
Lanes (Vertical): State (New, In Progress, On Hold, Resolved)
Swimlanes (Horizontal): Priority
Card View fields: Number, Priority, Assignment group, Short description, Opened
Verification:
  1. Drag test INC card from "In Progress" -> "On Hold" -> open INC form -> confirm State updated to On Hold.
  2. Create a private card on a separate Freeform board -> confirm it does NOT appear in incident.list.
```

なお、Guided VTB 上で担当者がカードを `Resolved` へドラッグした際、**Data Policy または Business Rule** によって `Resolution code` と `Resolution notes` が必須化されている場合は、VTB がガバナンスを素通りさせるのではなく、サーバー側がそれら必須フィールドの入力を強制します。

### カードのアクセス権、ACL 可視性、データ駆動型ボードの制限

誰かを Visual Task Board の**ボード メンバー**に追加するとボードのレイアウト自体は閲覧できるようになりますが、**個々のチケット カードの制御は引き続きテーブルおよびフィールド ACL が担います**。複数部門のインシデントを扱うボードで、ある担当者が機密セキュリティ インシデントに対する `read` 権限を持っていない場合、それらのカードは `incident.list` と同様にボード上でも非表示になります。同様に、`incident.state` に対する `write` 権限を持たないユーザーが Guided VTB 上でカードをドラッグすると、無許可の状態遷移を強行するのではなくアクセス エラーで拒否されます。

### 典型的な失敗モードと試験選択肢の見分け方

VTB に関する試験のひっかけは次の 3 パターンが頻出します。

- **Flexible VTB での移動がチケットの `State` を変えると思い込む**: カードを列間でドラッグしたときにレーンに紐づく基盤フィールド（`State`、`Priority`、`Assigned to`）を更新するのは **Guided** データ駆動型ボードだけです。
- **ライブのインシデント キュー管理に Freeform ボードを使う**: Freeform カードは `task` ではなく `vtb_card` に保存されるため、マネージャーが `incident.list` や SLA レポートをフィルターしても Freeform の作業項目は一切出てきません。
- **カードの削除とチケットのクローズを混同する**: Freeform ボード上のプライベート カードを削除してもカードが消えるだけですが、Guided データ駆動型ボードでのカードのアーカイブや除外は、本番インシデントを削除するのではなく基盤のフィルターとレコード ルールに従います。共有トリアージ ボードを展開する前には、必ず TEST 環境で非管理者チーム メンバーになりすましてボード挙動を検証してください。

### チーム リーダー向けの簡易 VTB ガバナンス チェックリスト

新しい Visual Task Board を運用キューへ共有する前に 4 点を確認してください。ドラッグ操作で `State` や `Assigned to` を更新する必要があるなら **Guided** モードになっていること、滞留箇所が視覚的に目立つよう高負荷列に **WIP 上限** を設定すること、情報過多にせず `Priority` と `SLA due` を示すよう **Card View** を調整すること、そして TEST で非管理者になりすまし制限付きチケットが ACL で確実に除外されることを確認することです。

:::predict 回答する前に予測してください: あるエンジニアが**フレキシブル（Flexible）**データ駆動型 VTB 上でインシデント カードを `In Progress` から `On Hold` へドラッグし、その後 `incident.list` を確認したところ、そのインシデントは依然として `In Progress` のままでした。なぜでしょうか。
**Flexible** VTB はライブ レコードを取得しますが、**テーブルのフィールドにバインドされていない**自由なカスタム レーン名を使用しています。レーンのドラッグ操作で基盤レコードの `State`（または `Assigned to`）を自動更新させたい場合は、そのフィールドにバインドした **Guided** データ駆動型ボードを作成してください。
:::

:::warning ServiceNow CSA における Visual Task Board のよくある落とし穴
- **Freeform ボードのカードが `incident.list` に表示されたりチケットを更新したりすると期待する**: Freeform カードはそのボード上にのみ存在します。
- **Guided と Flexible データ駆動型ボードを混同する**: **Guided** はレーン変更をデータベース レコードのバインド先フィールドへ書き戻し、**Flexible** はフィールド値を変えずに視覚的にのみカードを動かします。
- **カードのドラッグが ACL やデータ ポリシーをバイパスすると思い込む**: VTB 操作はサーバー側の ACL、ビジネス ルール、データ ポリシーをすべて遵守します。
- **Card View にフォームの全項目を詰め込みすぎる**: 朝会での判断に必要な項目だけを表示してください。カードをクリックすればいつでも完全なレコード モーダルを開けます。
- **WIP レーン上限をハード ブロックとして扱う**: WIP 上限は朝会中にチームの再配分を促すための視覚的な過負荷警告です。
:::

:::exam-lens ServiceNow CSA 試験目標 snc-3.3 Visual Task Board チェックリスト
- **Freeform**、**Data-Driven Flexible**、**Data-Driven Guided** の 3 種類の Visual Task Board を区別し、カードをドラッグした際に基盤データベース レコードへ書き込まれる条件を正確に述べられること。
- リストの列ヘッダー（`Show Visual Task Board`）から直接データ駆動型 VTB を起動し、**レーン**、**スイムレーン**、**ラベル**、**WIP 上限**、**Card View** を設定できること。
- 静的エクスポートよりライブのデータ駆動型ボードが優れている理由と、カード移動時にも ACL やデータ ポリシーが適用される仕組みを説明できること。
:::
