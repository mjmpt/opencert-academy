---
id: gail-l-3.3b
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-3.3
lang: ja
title: サンプリングパラメータと安全フィルタによるモデル出力の制御
summary: サンプリングパラメータ、停止制御、設定可能な安全フィルタが、Agent Platform で応答の長さ、ランダム性、形式、コンテンツの安全性をどのように形作るかを解説します。
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/capabilities/content-generation-parameters
  title: Content generation parameters
  checked: 2026-12-13
  expect:
  - Token sampling parameters
  - Stopping parameters
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/adjust-parameter-values
  title: Experiment with parameter values
  checked: 2026-12-13
  expect:
  - Maximum number of tokens
  - recommended starting value
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/capabilities/configure-safety-filters
  title: Safety and content filters
  checked: 2026-12-13
  expect:
  - Configurable content filters
  - Non-configurable safety filters
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
ある地域の医療保険会社は、同じ Gemini の環境上に 2 つの社内ツールを構築しています。1 つは保険金査定担当者向けの請求サマリーツール、もう 1 つは従業員のウェルネスに関するチャットアシスタントです。月次の品質レビューで、査定担当者から、請求の要約が実行のたびに異なる言い回しでリスク要因を書き、ときには文の途中で途切れるという報告がありました。一方、ウェルネスチームは、アシスタントの話し方が機械的で、一度は汎用的な代替の返答をしたと不満を述べています。法務部門は、利用者に表示される前に、不快な内容や機微な内容がどのようにブロックされるのかを知りたがっています。誰も、ワークロードごとにサンプリングパラメータや安全フィルタを調整していませんでした。
:::

## 押さえておくべきこと

### トークンのサンプリングパラメータ: Top-K、Top-P、temperature

すべての生成リクエストでは、モデルが語彙の中から次のトークンをどのように選ぶかを調整できます。利用できるパラメータはモデルによって異なります。対応しているモデルでは、3 つのサンプリングパラメータが順番に働き、予測可能性と創造性のバランスをとります。

- **Top-K。** 次のトークンの候補を、確率の高い上位 K 個に限定します。`topK` が `1` の場合は、常に最も確率の高い 1 つのトークンを選びます（貪欲な復号）。`3` の場合は、上位 3 つの候補を残します。値が小さいほど応答のランダム性が下がり、値が大きいほど多様性が増します。Gemini 3.5 Flash では、`topK` は `64` に固定されていて変更できません。
- **Top-P（核サンプリング）。** 候補リストを、確率の高いものから低いものへ並べ、その確率の合計が `topP` のしきい値に達するまで絞り込みます。例えば、トークン A、B、C の確率が `0.3`、`0.2`、`0.1` で、`topP` が `0.5` の場合、モデルが検討するのは A と B だけで、C は除外されます。
- **Temperature。** 絞り込まれた候補からサンプリングする際のランダム性の度合いを制御します。Gemini モデルでは、temperature は `0.0` から `2.0` までの値を取り、既定値であり推奨される開始値は `1.0` です。temperature を `0` に設定すると、最も確率の高いトークンを選ぶため、応答はほぼ決定的になります。これは事実の抽出や要約に適しています。ただし、わずかなばらつきは依然として起こりえます。温度を高くすると、より多様で創造的な言い回しになります。モデルの応答が一般的すぎる、短すぎる、または予期せず定型の返答になる場合は、temperature を上げてみてください。無限に繰り返す場合は、temperature を少なくとも `0.1` に上げると改善することがあります。

カスタムのサンプリング値を渡す前に、対象のモデルを確認してください。Gemini 3.6 Flash 以降のモデルでは、`temperature`、`topP`、`topK` のカスタム値はサポートされず無視されます。一方、`frequencyPenalty` と `presencePenalty` のカスタム値を指定するとエラーが返されます。

### 長さ、停止、ペナルティ、形式の制御

サンプリングのランダム性以外にも、Agent Platform には、出力のサイズ、構造、繰り返しを制御するパラメータがあります。

- **最大出力トークン数（`maxOutputTokens`）。** 応答で生成されるトークン数の上限を設定します。1 トークンはおおよそ 4 文字に相当するため、100 トークンはおよそ 60 〜 80 語に対応します。思考機能のないモデルでは、上限を低くすると返答が短くなります。思考機能を持つモデルでは、`maxOutputTokens` は内部の思考トークンと、表示される出力トークンの両方に適用されます。思考がすべての予算を使い切ると、生成は `MAX_TOKENS` の終了理由で停止し、空または途中で切れたテキストが返されます。思考機能を持つモデルで、途中で切れることなく遅延やトークン使用量を減らすには、`maxOutputTokens` を絞るのではなく、思考のレベルや予算を下げてください。
- **停止シーケンス（`stopSequences`）。** 大文字と小文字を区別する文字列で、出現した時点でモデルに直ちに停止するよう指示します。出力は最初の出現箇所で切り詰められます。
- **頻度ペナルティと存在ペナルティ。** Gemini 3.6 Flash より前のモデルでは、`-2.0` 以上 `2.0` 未満の値を指定できます。繰り返し現れるトークン（`frequencyPenalty`）や、すでに現れたトークン（`presencePenalty`）にペナルティを与え、より多様な言い回しを促します。
- **レスポンスの MIME タイプ（`responseMimeType`）。** `text/plain`（既定値）、構造化出力のための `application/json`、または分類スキーマのための `text/x.enum` を強制します。
- **候補数とシード。** `candidateCount`（`generateContent` ではプレビュー）は、複数のバリエーションを返します。入力トークンの料金は 1 回分ですが、出力トークンは全候補分の料金がかかります。`seed` を固定する（プレビュー）と、繰り返しの呼び出しで一貫した出力を返すよう最善を尽くしますが、モデルやパラメータが変わると決定性は保証されません。

### 安全フィルタとブロックの動作

安全フィルタは、有害なプロンプトや応答が通過しないようにする障壁として機能します。ただし、システム命令のようにモデルの口調を誘導するものではありません。Agent Platform は、3 つの異なるフィルタの層を適用します。

- **変更できない安全フィルタ。** 常に有効で、児童性的虐待素材（`PROHIBITED_CONTENT`）や機微な個人情報（`SPII`）のような重大な害を遮断します。
- **設定可能なコンテンツフィルタ。** モデルの応答を、4 つの有害カテゴリ（ヘイトスピーチ、ハラスメント、性的に露骨な内容、危険なコンテンツ）で評価します。各カテゴリには、`0.0` から `1.0` までの確率スコアと重大度スコアが付き、`NEGLIGIBLE`、`LOW`、`MEDIUM`、`HIGH` に分類されます。Gemini API では、既定の `SEVERITY` 方式は確率と重大度の両方を評価しますが、`PROBABILITY` 方式は確率のみを評価します。Gemini API のしきい値には、`BLOCK_LOW_AND_ABOVE`、`BLOCK_MEDIUM_AND_ABOVE`、`BLOCK_ONLY_HIGH`、`OFF`（`gemini-3.5-flash` 以降のデフォルト）、`BLOCK_NONE`（ブロックせずにスコアを返し、アプリが独自のルールを適用できるようにする）があります。コンソールのしきい値は異なるラベルを使います。デフォルトはインターフェース、モデル、バージョンによって異なる場合があるため、使用する API またはコンソールの設定を確認してください。Google Cloud コンソールでは、しきい値は確率のみを使用します（`Off`、`Block few`、`Block some`、`Block most`）。設定可能なコンテンツフィルタは、プロンプトではなく応答を評価する点に注意してください。
- **引用フィルタとジェイルブレイクフィルタ。** 引用フィルタは、既存の Web テキストを長く複製すること（`RECITATION`）を防ぎ、必要に応じて出典を付けます。`gemini-3-flash-preview` では、任意で無料のジェイルブレイク分類器（プレビュー、既定ではオフ）を使えます。これにより、安全ルールを回避しようとするプロンプトもブロックできます。

プロンプトがブロックされた場合、`promptFeedback.blockReason` にその理由が示されます。応答が停止またはクリアされた場合（`Candidate.content` が空になった場合）、`finishReason` には `STOP`、`MAX_TOKENS`、`SAFETY`、`RECITATION`、`SPII`、`PROHIBITED_CONTENT` などのコードが示されます。

| 制御項目 | 対象 | 主な値やオプション | 最適なワークロード |
|---|---|---|---|
| Temperature | サンプリングされたトークン内のランダム性 | 0.0 から 2.0（既定値は 1.0） | 保険金請求の抽出には低い値、自由なチャットには既定値 |
| Top-P | 累積確率のカットオフ | 0.0 から 1.0 | 焦点を絞った予測しやすい言い回しには、より厳しい値 |
| Top-K | 上位の候補トークンの数 | 整数（Gemini 3.5 Flash では 64 に固定） | 語彙の選択を絞るには、より小さい値 |
| 最大出力トークン数 | 生成されるトークンの予算の合計 | トークン数（100 トークンはおよそ 60 〜 80 語） | 思考と表示される回答の両方に必要な量より大きく設定する |
| 停止シーケンス | 出力を止める正確なテキスト | 大文字と小文字を区別する文字列のリスト | 構造化されたテンプレートや単一ターンの対話 |
| 設定可能な安全フィルタ | 生成された出力のブロック | 4 つの有害カテゴリ、重大度または確率 | 顧客向けチャットでより厳しいしきい値 |

## 実際の仕組み

保険会社は、共有の構成を 2 つのワークロードのプロファイルに分け、Agent Studio でテストしてデプロイのテンプレートに記録します。

```text
ワークロード設定A: 保険金査定担当者向け要約（3.6 より前のモデル）
- temperature: 0.0（請求審査ごとのばらつきを抑える）
- topP: 0.85, topK: 20（用語を一定範囲に保つ）
- maxOutputTokens: 1200（構造化フィールドの余裕を確保し、MAX_TOKENSで途切れるのを防ぐ）
- responseMimeType: application/json（機械可読のスキーマを強制）
- safetySettings: 4つすべての有害カテゴリでBLOCK_MEDIUM_AND_ABOVE
-> 結果: 一貫したJSON請求要約。まれな医療用語は試験で確認。

ワークロード設定B: 従業員ウェルネスチャットアシスタント
- temperature: 1.0（自然な応答の推奨初期値）
- maxOutputTokens: 600（表示する回答が空にならないよう思考予算を下げる）
- stopSequences: ["END_TURN"]
- safetySettings: Hate SpeechとHarassmentにBLOCK_LOW_AND_ABOVE
-> 結果: 会話調を保ち、有害な応答を厳格に遮断。
```

両方のプロファイルをテストする際、エンジニアリングリーダーは、ログの `finishReason` も確認します。これにより、`MAX_TOKENS` や `SAFETY` のイベントが発生した場合には、エンドユーザーに空の画面を表示するのではなく、アラートが発報されるようにします。

:::predict 保険会社がサンプリングのばらつきを抑えると、毎回同じ誤った補償限度額が返るようになりました。事実の正確さは改善しましたか。
出力の一貫性は高まりましたが、限度額は基準値と一致していません。取得した箇所を承認済みの約款と照合し、金額を検証します。一貫性と正確さは別々に測ります。
:::

:::warning よくある落とし穴
- **古いサンプリングパラメータを新しいモデルに渡すこと。** Gemini 3.6 Flash 以降のモデルは、カスタムの `temperature`、`topP`、`topK` を無視し、`frequencyPenalty` や `presencePenalty` を送るとエラーを返します。
- **思考機能を持つモデルに、低い maxOutputTokens を与えて飢えさせること。** `maxOutputTokens` は思考トークンと最終テキストの両方を数えるため、上限を厳しくすると、`finishReason` が `MAX_TOKENS` に設定された空の応答が生じることがあります。
- **厳密な決定性を得るために、temperature の 0 や seed に頼ること。** `temperature` が `0` でも、固定した `seed` を使っても、出力にわずかなばらつきが生じることはあります。
- **設定可能なコンテンツフィルタが、ユーザーのプロンプトを審査すると思い込むこと。** 設定可能なコンテンツフィルタは生成された応答を確認します。受け取るプロンプトが信頼できない場合は、システム命令、プロンプトのチェック、または専用のセキュリティ層と組み合わせてください。
- **安全のしきい値をテストしないまま使うこと。** 厳しすぎるしきい値は、無害な医療用語や保険用語までブロックすることがあります。一方、Gemini API では `OFF`（`gemini-3.5-flash` 以降のデフォルト）により、明示的に設定しない限り、設定可能な応答のブロックは無効のままになります。使用するモデルとバージョンについて、コンソールまたは API の設定を確認してください。
:::

:::exam-lens 試験のポイント
- Top-K、Top-P、temperature がトークン選択の中でどのように相互作用するか、そしていつ低い値と高い値を使い分けるかを説明する。
- `maxOutputTokens` が何を数えるか（思考機能を持つモデルでは思考トークンを含む）、`stopSequences` の仕組み、`responseMimeType` が強制する内容を知る。
- 変更できない安全フィルタ（`PROHIBITED_CONTENT`、`SPII`）、設定可能なコンテンツフィルタ（ヘイトスピーチ、ハラスメント、性的に露骨な内容、危険なコンテンツ）、引用フィルタ（`RECITATION`）を区別する。
- `SEVERITY` と `PROBABILITY` のブロック方式の違い、そして `STOP`、`MAX_TOKENS`、`SAFETY` などの `finishReason` の値の意味を理解する。
:::

## まとめ

- Top-K、Top-P、temperature は、カスタムのサンプリングに対応したモデルでランダム性を制御します。推奨される既定の temperature は `1.0` です。
- Gemini 3.6 Flash 以降は、カスタムのサンプリング設定を無視し、ペナルティパラメータを拒否するため、調整する前にモデルの対応状況を確認してください。
- `maxOutputTokens` は応答の長さを制限し、思考機能を持つモデルでは内部の思考トークンを含みます。一方、`stopSequences` は正確な文字列で生成を停止させます。
- 変更できないフィルタは CSAM と SPII を自動的にブロックします。設定可能なフィルタを使うと、4 つの有害カテゴリにわたってしきい値を調整できます。
- パラメータとフィルタの組み合わせは、必ず実際のドメインのプロンプトでテストし、本番環境では `finishReason` と `promptFeedback` を監視してください。
