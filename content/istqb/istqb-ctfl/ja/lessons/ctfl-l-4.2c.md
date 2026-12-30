---
id: ctfl-l-4.2c
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: ja
title: "状態遷移テスト: 状態図、状態表、およびカバレッジ基準"
summary: "状態、イベント、ガード条件、アクションでシステムのライフサイクルをモデル化し、状態図を無効な遷移を露出させる状態表に変換した上で、全状態・有効遷移（0-スイッチ）・全遷移・マルチスイッチの各カバレッジを比較します。"
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Test Analysis
  - url: https://csrc.nist.gov/glossary/term/black_box_testing
    title: "Black box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - black box testing
      - functional
  - url: https://csrc.nist.gov/glossary/term/verification
    title: "Verification glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - verification
      - confirmation
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief 不正な状態遷移によって発生した二重返金
あるオンラインショップは、注文状態を `Draft`、`Paid`、`Shipped`、`Delivered` と遷移させ、出荷前は `Cancel` 操作が可能になるようモデル化していました。モバイル回線のタイムアウト中に、倉庫作業員が小包を `Shipped` にマークした後、顧客が**Cancel**を2回タップします。APIが `Shipped` 状態からの `Cancel` をブロックしていなかったため、荷物が配送トラックに乗っているにもかかわらず全額返金が実行されてしまいました。状態遷移テストは有効なパスと禁止されたジャンプの両方を可視化し、リリース前にライフサイクルのバグを洗い出します。
:::

## 状態遷移モデルの構成要素（FL-4.2.4）

多くのソフトウェアコンポーネントは、現在の入力だけでなく**履歴**に応じて異なる振る舞いをします。まったく同じ `cancel()` 呼び出しでも、`Paid` 状態の注文では成功し、`Delivered` 状態の注文では失敗しなければなりません。**状態遷移テスト**は、こうした履歴依存の振る舞いを4つの基本概念を使ってモデル化します。

- **状態（State）**: システムがイベントを待ちながらとどまる条件またはモード（例: `Draft`、`Paid`、`Shipped`、`Delivered`、`Cancelled`）。
- **イベント（Event）**: 遷移を引き起こす可能性のある外部または内部のトリガー（例: `pay`、`ship`、`deliver`、`cancel`）。
- **ガード条件（Guard condition）**: 遷移が発生するために真と評価されなければならない、角括弧付きのブール条件（`[guard]`）（例: `[payment approved]`、`[stock reserved]`）。
- **アクション（Action）**: 遷移の発生に伴って実行される操作で、スラッシュの後に記述されます（`/action`）。例として `/charge card` や `/send receipt` があります。

標準的な遷移ラベルの構文では、これらの要素を次のように連結します。

```text
event [guard condition] / action
```

ガード条件とアクションは任意です。存在しない場合やテスト目的に寄与しない場合は省略します。遷移は、遷移元の状態から遷移先の状態への**瞬間的な**変化としてモデル化されます。

### インタラクティブ注文ライフサイクルのウォークスルー

以下のEC注文ライフサイクルの有効な遷移をステップごとにたどってみましょう。

```oca-walkthrough
{
  "id": "ctfl-l-4-2c-state-flow",
  "mode": "flow",
  "platform": "注文ライフサイクル状態マシン",
  "title": "EC注文における有効な状態と遷移",
  "caption": "イベント、ガード条件、アクションが注文をDraftからDeliveredまたはCancelledへどのように進めるかを追跡します。",
  "trademark": "ISTQBはInternational Software Testing Qualifications Boardの登録商標です。OpenCert Academyは独立したプロジェクトであり、ISTQBと提携または承認されたものではありません。",
  "nodes": [
    {"id": "draft", "label": "Draft", "sub": "カート作成済み"},
    {"id": "paid", "label": "Paid", "sub": "決済承認済み"},
    {"id": "shipped", "label": "Shipped", "sub": "配送業者へ引き渡し"},
    {"id": "delivered", "label": "Delivered", "sub": "受取確認済み"},
    {"id": "cancelled", "label": "Cancelled", "sub": "注文クローズ"}
  ],
  "steps": [
    {"label": "Draft -> Paid", "note": "イベント: submit_payment [card approved] / capture_funds。注文をDraftからPaidへ移動し、明細価格を確定します。", "activeNodes": ["draft", "paid"]},
    {"label": "Paid -> Shipped", "note": "イベント: dispatch [inventory picked] / notify_carrier。一度出荷されると、通常の顧客キャンセルは許可されなくなります。", "activeNodes": ["paid", "shipped"]},
    {"label": "Shipped -> Delivered", "note": "イベント: confirm_delivery / close_invoice。順方向のフルフィルメントライフサイクルを完了します。", "activeNodes": ["shipped", "delivered"]},
    {"label": "Draft -> Cancelled", "note": "イベント: cancel / release_cart。放棄または取り下げられた未払いのドラフトは、返金不要でクリーンに終了します。", "activeNodes": ["draft", "cancelled"]},
    {"label": "Paid -> Cancelled", "note": "イベント: cancel [before pickup] / issue_refund。集荷前にトリガーされた場合、決済を取り消して在庫を戻します。", "activeNodes": ["paid", "cancelled"]}
  ]
}
```

## 状態図 vs 状態表

**状態図**は、有効なパスをステークホルダーへ素早く視覚的に伝えるのに役立ちます。その盲点は*描かれていないもの*にあります。禁止された遷移は矢印として現れないため、見落としやすいのです。

**状態表**は、これと同等の表形式表現です。**行**が現在の状態、**列**がイベント（関連する場合はガード条件ごとのバリアントも含む）、**セル**が遷移先の状態とアクションを表します。重要な点として、**空のセルが、適切に拒否または無視されるべき無効な遷移を明示的に露呈します**。

| 現在の状態 \ イベント | `submit_payment` | `dispatch` | `confirm_delivery` | `cancel` |
|---|---|---|---|---|
| **Draft** | Paid / `capture_funds` | *（無効）* | *（無効）* | Cancelled / `release_cart` |
| **Paid** | *（無効）* | Shipped / `notify_carrier` | *（無効）* | Cancelled / `issue_refund` |
| **Shipped** | *（無効）* | *（無効）* | Delivered / `close_invoice` | *（無効）* |
| **Delivered** | *（無効）* | *（無効）* | *（無効）* | *（無効）* |
| **Cancelled** | *（無効）* | *（無効）* | *（無効）* | *（無効）* |

状態表を使うと件数がどれほど素早くわかるか確認してみましょう。

- **総状態数**: `5`（`Draft`、`Paid`、`Shipped`、`Delivered`、`Cancelled`）。
- **有効遷移数**: `5` 個の入力済みセル（`Draft->Paid`、`Draft->Cancelled`、`Paid->Shipped`、`Paid->Cancelled`、`Shipped->Delivered`）。
- **無効遷移数**: `15` 個の空セル（`5 * 4 = 20` セルから有効 `5` セルを引いた数）。

状態モデルから作成するテストケースは、通常、初期状態から始まる**一連のイベントシーケンス**として記述し、各ステップで結果の状態とアクションを確認します。1つのテストケースが連続する複数の遷移を実行することも一般的です（例: `Draft -> Paid -> Shipped -> Delivered` は1つのエンドツーエンドフローで3つの有効遷移をカバーします）。

:::warning 1つのテストケースにつき無効な遷移は1つだけテストする
無効な遷移を確認する際は、各テストケースに含める無効イベントの試行を**1回だけ**にしてください。2つの無効試行を連結して最初の試行がクラッシュしたり注文を破損状態にしたりすると、2つ目の無効チェックが正しく動作するかどうか判別できなくなるおそれがあります。無効な遷移を分離することで、ある欠陥が別の欠陥を隠してしまう**欠陥のマスキング**を防げます。
:::

## カバレッジ基準の比較

CTFL v4.0では、弱い順に次の3つの形式的なカバレッジ基準に焦点を当てます。

| カバレッジ基準 | カバレッジアイテム | 計算式 | 強さと典型的な用途 |
|---|---|---|---|
| **全状態カバレッジ** | すべての異なる状態 | `(States visited / Total states) * 100` | **最も弱い**: 有効な矢印をスキップしたまま全状態を訪問できてしまう |
| **有効遷移カバレッジ** *（0-スイッチ）* | すべての単一有効遷移 | `(Valid transitions exercised / Total valid transitions) * 100` | **最も広く利用される**: 100% 全状態カバレッジを保証する |
| **全遷移カバレッジ** | 状態表内の全セル（有効＋無効） | `((Valid + attempted invalid transitions) / Total table cells) * 100` | **3つの中で最も強い**: 全状態と有効遷移の両方を保証。ミッション/セーフティクリティカルなソフトウェアの基準 |

### 注文テーブルでのカバレッジ計算例

チームが `Draft` から開始する**2つ**のテストケースを実行したとします。

- **TC1**: `submit_payment` -> `dispatch` -> `confirm_delivery`（`Draft`、`Paid`、`Shipped`、`Delivered` を訪問し、3つの有効遷移をカバー）。
- **TC2**: `cancel`（`Draft`、`Cancelled` を訪問し、1つの有効遷移 `Draft->Cancelled` をカバー）。

各基準を測定してみましょう。

1. **全状態カバレッジ**: `{Draft, Paid, Shipped, Delivered, Cancelled}` を訪問 = `5 / 5 * 100 = 100%`。
2. **有効遷移（0-スイッチ）カバレッジ**: `5` 個中 `4` 個の有効遷移をカバー（`Paid->Cancelled` が未実行）。カバレッジ = `4 / 5 * 100 = 80%`。
3. **全遷移カバレッジ**: 有効 `4` ＋ 無効 `0` = `4 / 20 * 100 = 20%`。

**有効遷移カバレッジを100%にする**には、未実行の `Paid->Cancelled` を通る **TC3**: `submit_payment` -> `cancel`（`Draft->Paid->Cancelled`）を追加します。TC3を追加すると、有効遷移は `5 / 5 = 100%`、全遷移は `5 / 20 = 25%` に達します。**全遷移100%**に到達するには、残る15個の空セルをそれぞれ試行する必要があります（通常は各無効セルに対して1件の独立したネガティブテストケースを用意し、エラーメッセージを確認して注文が元の状態にとどまることを検証します）。

:::predict 0-スイッチ（有効遷移）カバレッジが全状態カバレッジより厳密に強いのはなぜでしょうか。
すべての有効遷移は状態に入り、状態から出ていきます。連結されたモデルで有効遷移カバレッジ100%を達成するにはすべての矢印を通らなければならず、必然的にすべての状態を少なくとも1回は訪問することになります。しかしその逆は成り立ちません。上記のTC1＋TC2が示した通り、全5状態を訪問していながら重要な `Paid->Cancelled` の返金パスが未テストのまま残っていました。
:::

### 0-スイッチの先: 1-スイッチシーケンスについての補足

より広いテスト文献では（そしてCTFL v4.0で出題される3つの主要基準の枠外として）、**0-スイッチ**は単一の有効遷移（`A -> B`）のテストを指し、**1-スイッチ**は**連続する2つの有効遷移のペア**（`A -> B -> C`）のテストを指します。1-スイッチシーケンスをテストすると、たとえば注文が `Draft -> Paid -> Cancelled` と進んだ後に新規チェックアウトを開始した際にクーポンフラグがクリアされないといった、微妙な状態残留の欠陥を発見できます。CTFL v4.0試験では、**有効遷移カバレッジ＝0-スイッチカバレッジ**であることを押さえ、全状態・有効遷移・全遷移の3つのシラバス基準の計算に集中してください。

## 実践のヒント: ガード条件に依存する重複矢印に注意する

同じ遷移元状態と同じイベント名を共有しつつ**相互排他的なガード条件**を持つ2つの遷移がある場合（例: `submit_payment [card valid]` -> `Paid` と `submit_payment [card declined]` -> `PaymentFailed`）、状態図と状態表の両方で**2つの別個の有効遷移**として扱います。カバレッジ計算時にどちらの分岐も消えてしまわないよう、列ヘッダーを分割するか各ガード条件を明示的に記載してください。

:::exam-lens CTFL v4.0 FL-4.2.4の試験チェックポイント
- 標準構文 **`event [guard] / action`** を暗記してください。
- **状態図**は無効な遷移を視覚的に隠しやすく、**状態表**は空セルとして明示的に露出させます。
- **欠陥のマスキングを避ける**ため、**1つのテストケースにつき無効な遷移は1つだけ**テストします（無効な遷移を連結しない）。
- 階層関係を覚えてください。**全遷移100%**は**有効遷移（0-スイッチ）100%**を包含し、それはさらに**全状態100%**を包含します。
- 問題が求めているのが最小の**テストケース数**（初期状態からのイベントシーケンス）なのか、**総カバレッジアイテム数**（状態数や遷移数）なのかを必ず確認してください。
:::
