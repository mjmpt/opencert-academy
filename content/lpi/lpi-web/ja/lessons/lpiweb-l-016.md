---
id: lpiweb-l-016
exam: lpi-web
exam_version: 1.0 (objectives version 1.0.0)
objective_ids:
- lpi-web-034.3
lang: ja
title: 条件分岐と関数を使って保守依頼を振り分ける
summary: 比較、ループ、パラメーター化された関数を使って、変更依頼を予測可能な方法で評価します。
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Control_flow_and_error_handling
  title: Control flow and error handling (MDN Web Docs)
  checked: '2026-12-13'
  expect:
  - A switch statement allows a program to evaluate an expression
  - If break is omitted, the program continues execution inside the switch statement
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Loops_and_iteration
  title: Loops and iteration (MDN Web Docs)
  checked: '2026-12-13'
  expect:
  - A for loop repeats until a specified condition evaluates to false
  - for...of statement creates a loop
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Functions
  title: Functions (MDN Web Docs)
  checked: '2026-12-13'
  expect:
  - The return statement specifies the value returned by the function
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
ある地域のWeb制作会社は、複数の部門から保守依頼を受け取ります。各依頼には環境、リスク評価、変更時間帯の前に確認が必要なシステムの一覧が含まれています。以前のスクリプトは緩い比較を使ったため、テスト環境を本番環境として扱い、`break`が欠けていたにもかかわらずswitchの分岐を続行しました。チームは、すべての依頼を処理して明確な結果を返す、小さくテスト可能な判定関数を必要としています。
:::

## 知っておくべきこと

### 条件によって処理経路を選ぶ

`if`文は条件を評価し、結果が真とみなされる場合にブロックを実行します。`else if`は、それより前の条件が失敗した場合にのみ、別の条件をテストします。最後の`else`は既定の処理経路を指定します。順序が重要です。特別な処理が必要なケースを広い条件が拾ってしまわないよう、限定的な条件や例外的な条件を先に置きます。

比較演算子を使って真偽値による判定を行います。厳密等価演算子`===`は、値の型を変換せずに比較します。`<`や`>=`などの関係演算子は値を比較しますが、関係比較では数値文字列が変換される場合があります。予測可能な判定を行うには、比較する前に外部テキストを検証して変換します。両方の条件を満たす必要がある場合は`&&`を、どちらか一方で十分な場合は`||`を使います。複数の部分から成る条件には、括弧を使うと読みやすくなります。

1つの式を複数の固定ケースと比較する場合は、`switch`文が便利です。各`case`ラベルが式と照合され、一致する分岐が実行されます。分岐の処理後に実行を止める場合は`break`を含めます。これがないと、実行は後続のケースにフォールスルーします。認識できない値を処理するには`default`分岐を使います。`low`、`medium`、`high`のようにケースが個別のラベルである場合、switchは長い等価比較の連鎖より通常は明確です。

### ループでシーケンスを処理する

ループは、コレクションを処理する間、または条件が真である間、ブロックを繰り返します。反復回数やインデックスが重要な場合は、`for`ループが便利です。最初に初期化子が実行され、各反復の前に条件がチェックされ、各本体の実行後に後処理式が実行されます。条件が誤っていたり、カウンターが変化しなかったりすると、無限ループが発生する可能性があります。

終了条件が変化する値に依存し、反復回数が事前にわからない場合は`while`ループが適しています。`do...while`ループは本体の後に条件をチェックするため、本体を必ず少なくとも1回実行します。コードを読み、検証プロンプトや再試行が0回か少なくとも1回行われるかを予測する際に、これらの違いが役立ちます。

配列などの反復可能オブジェクトに含まれる値を順に処理するには`for...of`を使います。インデックスが不要な場合、この形式なら手動でインデックスを扱わずに済みます。行番号を生成したり、特定の位置を更新したりするためにインデックスが必要な場合は、通常の`for`ループを使います。`for...in`はプロパティ名を反復するもので、通常の配列値ではなくオブジェクトのキーに適しています。`break`はループを終了し、`continue`は現在の反復の残りをスキップして次の反復に進みます。

### 関数は入力を受け取り、結果を返す

関数は処理をまとめたもので、複数の場所から呼び出せます。パラメーターは、呼び出し側が引数として渡す入力に名前を付けます。関数は`return`を使って呼び出し側に値を返せます。値を返すこととログを出力することは異なります。呼び出し側は返された真偽値、オブジェクト、数値を別の条件で利用できますが、コンソール出力はコンソールを確認する人向けの副作用にすぎません。

明示的な戻り値のない関数は`undefined`を返します。JavaScriptが`return`を実行すると、その関数を終了します。判定が済んだ後にreturnを置き、意図したすべての分岐が有用な値を返すようにします。入力と出力が明確な小さな関数はテストしやすくなります。関係のないグローバル変数を暗黙に読み取り、大量の状態を変更し、結果をログ出力だけで示す関数は避けます。

関数宣言と関数式は、どちらも呼び出し可能な関数を定義します。アロー関数は簡潔な式で、コールバックとしてよく使われます。基本的な制御フローでは、入力、本体、返される値に注目してください。関数は別の関数を呼び出せます。自分自身を呼び出すこともできますが、再帰アルゴリズムには終了条件が必要です。日常的なインベントリ確認では、通常、再帰よりループのほうが確認しやすくなります。

## 実際の動作

変更受付担当は、検証済みの依頼オブジェクトを受け取ります。スクリプトは各依頼を分類し、そのシステム一覧をチェックして、呼び出し側に結果オブジェクトを返します。この例では分類と反復を分けています。

```js
function riskBand(score) {
  if (!Number.isFinite(score) || score < 0 || score > 10) {
    return "invalid";
  }
  if (score >= 7) {
    return "high";
  }
  if (score >= 4) {
    return "medium";
  }
  return "low";
}

function summarizeRequest(request) {
  let systemsChecked = 0;
  for (const system of request.systems) {
    if (system.enabled === true) {
      systemsChecked += 1;
    }
  }

  let action;
  switch (request.environment) {
    case "production":
      action = "require approval";
      break;
    case "staging":
      action = "check the deployment window";
      break;
    default:
      action = "confirm the environment";
  }

  return {
    risk: riskBand(request.score),
    systemsChecked,
    action,
  };
}

const result = summarizeRequest({
  environment: "staging",
  score: 5,
  systems: [{ enabled: true }, { enabled: false }],
});
console.log(result);
```

最初の関数は、この例で使用する文書化済みのローカルポリシー範囲外の値を拒否します。具体的なスコア範囲はアプリケーション上の判断であり、JavaScriptの規則ではありません。次に、最も高いしきい値から確認します。スコアが8の場合は`high`を返し、中程度の条件には続きません。スコアが4未満の場合は、検証に合格した後でのみ`low`を返します。

依頼の概要ではカウンターを初期化し、`for...of`を使ってすべてのシステム値を処理します。`enabled`が厳密にBoolean型のtrueである場合にのみ、値を加算します。データソースが文字列の`"true"`を提供した場合、そのレコードを有効として暗黙に受け入れることはありません。文字列が文書化された入力形式である場合、システムはこの関数を呼び出す前に外部データを検証して正規化する必要があります。

`switch`ブロックは、既知の環境ラベルを処理に対応付けます。各ケースは`break`で終わるため、stagingの依頼に既定の処理が追加で適用されることはありません。既定の処理によって、未知のラベルが本番環境またはstagingとして扱われるのを防ぎます。この関数は個別の値を出力するのではなく、オブジェクトを返します。アプリケーションの別の部分で、そのオブジェクトを表示したり、テストアサーションに記録したり、別の関数に渡したりできます。

1つのテストでは`summarizeRequest`を空の配列で呼び出し、カウントが0であることを確認できます。別のテストでは、有効なシステムと無効なシステムを1つずつ渡し、カウントが1であることを確認できます。各しきい値の直前、ちょうどその値、直後の値を使って、分類境界をテストします。これにより、要件が`>=`を求めている箇所で`>`を使ったことによるエラーを検出できます。

### 制御構造の選択

| 要件 | 適した構文 | 確認点 |
|---|---|---|
| 2通りの判定 | `if`と`else` | 条件が意図したケースを網羅しているか確認する |
| 複数の固定ラベル | `switch` | フォールスルーが意図的でない限り、分岐を`break`で終える |
| 各値を処理する | `for...of` | ループ変数は現在の値を表す |
| 各数値位置を使う | `for` | 初期化、条件、増分を確認する |
| 判定を再利用する | パラメーター付き関数 | 呼び出し側が確認できる値を返す |
| 状態が変化するまで繰り返す | `while` | どの経路でも最終的に条件が偽になることを確認する |

### 診断例: breakの欠落で意図したstagingの処理が上書きされる

リクエスト要約には`environment: "staging"`と`score: 5`が渡されます。`riskBand(5)`は正しく`medium`を返し、システムのループはBooleanの`true`であるレコードだけを数えます。しかし、actionは`check the deployment window`ではなく`confirm the environment`です。`switch`を調べてください。stagingの分岐がactionを設定した後に`default`へフォールスルーすると、後続の代入で正しい文字列が上書きされます。stagingのaction設定後に`break`を追加し、productionと未知の環境の分岐も個別に確認します。比較の前にスコアも検証してください。関数の契約がNumberを求める場合、数値文字列を信頼できるスコアとして暗黙に扱わないでください。

:::predict 要約されたリクエストには`environment: "staging"`、`score: 5`、有効なシステムが1件あります。riskは`medium`、件数は1ですが、actionは`confirm the environment`です。どの制御フローの証拠が不一致を説明しますか?
stagingの`case`が`default`へフォールスルーし、`check the deployment window`を設定した後に既定のactionで上書きしている可能性があります。stagingの代入後に`break`を追加し、staging、production、未知の環境をテストしてください。riskとシステム件数は別の計算であり、入力に対して正しい結果です。
:::

```oca-lab
{
  "id": "lpiweb-l-016-trace-switch-fallthrough",
  "type": "branch",
  "title": "リクエスト要約のswitchフォールスルーを追跡する",
  "prompt": "一致した分岐と次の代入を追い、すべての環境の結果を確認します。",
  "trademark": "ECMAScript言語に基づくJavaScriptの例題です。",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "リクエストには`environment = 'staging'`、`score = 5`、有効なシステムが1件あります。riskはmediumですが、actionは`confirm the environment`です。switchではstagingが`check the deployment window`を設定した後にdefaultへフォールスルーします。最終actionの原因は何ですか。",
      "choices": [
        {"label": "scoreが5なので、環境に対するactionが無効になります。", "verdict": "avoid", "outcome": "risk計算は別に行われ、switchのactionを選択しません。", "explain": "観測されたmedium riskは、指定されたscoreと一致します。"},
        {"label": "stagingのcaseの後にdefault分岐が実行され、`break`がないためactionが上書きされます。", "verdict": "best", "outcome": "最後の代入はdefaultのテキストとなり、観測結果と一致します。", "explain": "一致したcaseで実行を止めないとswitchはフォールスルーします。", "next": "second"},
        {"label": "システムのループが0回実行され、actionをリセットします。", "verdict": "avoid", "outcome": "ループが変更するのは`systemsChecked`だけで、`action`は代入しません。", "explain": "変数と制御フローブロックごとに状態変更を追跡してください。"}
      ]
    },
    "second": {
      "prompt": "stagingのaction後に`break`を追加しました。分岐とfallbackを、アサーションを弱めずに確認する方法はどれですか。",
      "choices": [
        {"label": "staging、production、未知の環境を確認し、それぞれの正確なaction文字列を検証する。", "verdict": "best", "outcome": "各ケースで異なる分岐を確認でき、stagingの結果がdefaultで上書きされません。", "explain": "出力を正確に確認し、フォールスルーやfallback欠落を検出します。"},
        {"label": "すべての結果が空でない文字列であることだけを確認する。", "verdict": "avoid", "outcome": "誤ったdefault文字列でも広い条件を満たします。", "explain": "入力ごとに必要な具体的actionをアサートしてください。"},
        {"label": "default caseを削除し、未知の環境を無視する。", "verdict": "avoid", "outcome": "認識されない環境では、要約がundefinedのactionを返す可能性があります。", "explain": "意図的なdefaultを残し、明示的にテストしてください。"}
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **条件内で誤って`=`を使う。** 代入はバインディングを変更します。値が一致するかどうかを判定するには比較演算子を使います。
- **検証していないフォーム文字列を数値と比較する。** 入力境界で変換し、無効な値を拒否してから比較します。
- **switchの分岐から`break`を省略する。** 後続のケースが実行されることがあります。フォールスルーが意図した設計でない限り、breakを追加します。
- **決して偽にならないループ条件を書く。** 各反復で、条件に使われる値が更新されることを確認します。
- **配列の値を処理するために`for...in`を使う。** これはプロパティ名を提供します。要素自体が必要な場合は`for...of`を使います。
- **値を返さずにログを出力する。** 呼び出し側はコンソール出力を関数の結果として使えません。次の処理で必要な値を返します。
:::

:::exam-lens 試験のポイント
- 条件の順序をたどり、どの分岐が実行されるか判断する。
- `for`、`while`、`do...while`ループの停止動作の違いを説明する。
- 配列値の反復とプロパティ名の反復を区別する。
- switchのcaseがフォールスルーする状況と、`break`が実行に与える影響を特定する。
- 引数とパラメーターを対応付け、戻り値の経路をたどって関数呼び出しを読む。
:::

## まとめ

- 条件は真偽式と比較に基づいて処理経路を選びます。
- 数値比較に使う前に、外部の値を検証します。
- ループは、条件をチェックするタイミングとループ変数が表すものが異なります。
- 関数パラメーターは入力を受け取り、`return`は呼び出し側に結果を渡します。
- 小さくテスト可能な関数と明示的な分岐を使うと、保守に関する判定を監査しやすくなります。
