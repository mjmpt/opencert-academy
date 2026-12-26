---
id: dbmlp-l-2.2c
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-2.2
lang: ja
title: ML pipeline の境界と障害時の動作をテストする
summary: ML workflow を本番環境に送る前に、pipeline の境界で schema、欠損データ、障害処理を検証します。
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/mlops/mlops-workflow
  title: MLOps workflow
  checked: '2026-12-19'
  expect:
  - unit tests
  - integration tests
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/model-serving-pre-deployment-validation
  title: Model Serving pre-deployment validation
  checked: '2026-12-19'
  expect:
  - validation
  - endpoint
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
ある医療分析チームはモデル関数の unit test を用意していますが、上流チームが列名を変更した後、本番 scoring job が失敗します。テスト用 notebook は cached DataFrame を使っているため、モデル自体のテストは通っていました。ML engineer は、scheduled pipeline と同じ interface で入力 schema、feature 作成、prediction 出力、障害時の動作を検証する境界テストを追加します。
:::

## What you need to know

### コンポーネントの受け渡し点が境界

ML workflow は ingestion、feature 計算、model scoring、出力書き込みを組み合わせます。それぞれの受け渡しには入力契約があります。契約には必須列、data type、null の意味、key の一意性、timestamp の意味、期待する出力が含まれます。モデルの数学関数だけを検証するテストでは、受け渡し時の非互換性を見逃すことがあります。

Unit test は小さな関数を分離し、管理された入力に対する動作を確認します。高速なので、通常値、境界値、無効な入力を対象にします。feature transformation の unit test では、欠損 category の割り当てや timestamp の timezone 解釈を検証できます。prediction の unit test では、出力次元や既知の fixture を確認します。可能なら fixture は小さな合成データにします。

Integration test は接続されたコンポーネントを一緒に実行します。feature pipeline が model の受け入れる列を作ること、保存済み model をロードできること、出力 writer が期待 schema を受け取ることを検証できます。unit test より遅いため、各 unit case を重複させるのではなく、現実的なコンポーネント境界を対象にします。end-to-end test では workflow 全体の代表的な経路を検証できます。

### 契約と障害パターンをテストする

Schema test は、意図した interface に従って欠落、余分、非互換な field を検出します。余分な field を許すか、失敗させるかを決めてください。nullable 値を明示的に扱います。入力列が数値型の想定なのに string に変わった場合、その動作を意図してテストしていない限り、暗黙の casting に頼らないでください。意図しない cast は値を変えたり、上流の regression を隠したりします。

Data quality check には key 制約と時間の意味を含めます。point-in-time feature では、選択された値が prediction timestamp 時点で利用可能だったことをテストします。batch scoring pipeline では、各 entity に期待数の出力があること、duplicate key が予期せず record 数を増やさないことを確認します。遅延到着 row が有効なら、pipeline が出力をどう更新するか定義します。

障害テストも interface の一部です。無効データが有用な error を返すこと、一時的な service 障害で placeholder prediction を黙って返さないことを確認します。必要に応じて retry 境界、重複処理、idempotent な出力をテストします。不完全な出力を正常完了 batch として扱ってはいけません。secret や不要な個人データを記録せず、失敗した段階を特定する情報を残します。

### テスト層ごとに証明する内容を分ける

Static check と unit test は cluster 実行前に問題を検出できます。Integration test は代表的な環境で、保存済み model と依存する feature logic を検証します。Serving pre-deployment validation は serving configuration のデプロイ準備状態を調べます。これらのどれも、本番データが有効であることや model が業務成果を達成することを単独では証明しません。本番監視も必要です。

リリース予定のコードと artifact を使います。テストは notebook のコピーで実行し、deployment が登録済み model version を読むなら、その間に隔たりがあります。model version、dependency environment、feature version、test fixture または dataset snapshot を記録します。再現性があれば、後の結果の変化が code、data、environment、model artifact のどれによるものか判断しやすくなります。

| テストの段階 | 検証内容の例 | 検証できないこと |
|---|---|---|
| Unit | fixture に対し transformation が期待値を返す | 他の component が正しく呼び出すこと |
| Integration | feature output を schema 通りに保存済み model が読み込む | 本番分布が健全なこと |
| End to end | workflow が入力 key ごとに有効な結果を1件書き込む | 長期的な業務品質 |
| Pre-deployment | serving configuration が readiness check を通る | prediction が利用者に正確なこと |
| Monitoring | 本番 metric が期待範囲にある | あらゆる稀な障害を検出したこと |

## How it works in practice

engineer は本番 pipeline の入力 schema から始め、transformation 境界に test を書きます。fixture には通常の entity、欠損した optional field、null 値、未知の category、feature 更新付近の timestamp を含めます。それぞれのケースで期待動作を明記します。チームは logged model をロードし、feature output を渡して prediction 数、schema、有限値を確認する integration test も追加します。

```python
def test_scoring_contract(scoring_fn, feature_rows):
    result = scoring_fn(feature_rows)
    assert len(result) == len(feature_rows)
    assert "risk_score" in result.columns
    assert result["risk_score"].notna().all()

def test_missing_required_column_fails(scoring_fn, feature_rows):
    broken = feature_rows.drop(columns=["income"])
    try:
        scoring_fn(broken)
    except ValueError as exc:
        assert "income" in str(exc)
    else:
        raise AssertionError("Expected a schema error")
```

この test code は説明用です。実際の framework と model signature に合わせてください。重要なのは、必須入力の欠落時に、もっともらしいが無効な score を返すのではなく、明確に失敗させることです。engineer は変更ごとに unit test を実行し、deployment 候補そのものに対して小規模な integration suite を実行します。

workflow は候補 version とともに test 結果を記録します。失敗時には、どの境界と fixture が失敗したかを示します。release pipeline は deployment 前に停止します。deployment 後は data freshness、schema 変更、serving error、遅れて判明する model quality を監視します。incident で未テストの境界が見つかったら、engineer は同種の障害を再現する regression test を追加します。

### ケース例: スコアリング契約の不一致箇所を特定する

夜間スコアリング実行で、入力より少ない行が返り始めました。モデルは正常に読み込まれ、クラスターにリソースエラーはなく、残った行を書き込んだため最終タスクは緑色です。これらの事実だけでバッチが有効とはいえません。運用担当者は各境界でソースキー数を特徴量出力とスコア出力に照合し、正確な成果物と特徴量コードのバージョンを確認します。調査では、ある生成元が任意フィールドを空文字列として送信し始めていました。変換は値が存在すると扱いましたが、後続の数値変換が行を拒否しました。したがって障害箇所はモデル予測関数ではなくデータ契約境界です。

チームは承認済み隔離経路に元ソース値、エンティティキー、イベント時刻、拒否理由を保持します。契約上そのフィールドが任意か、空文字列と null を同じ意味にすべきか、有効値を変えずに変換を明示できるか確認します。小さな単体テストでは通常の数値、null、空文字列、不正テキスト、境界値を扱います。次に統合テストで記録済みの正確なモデルへ代表的な変換済み行を渡し、出力スキーマ、有限スコア、受理キーごとに 1 結果あることを確認します。不完全な結果を完全に見せることになるため、拒否スコアを既定値で置き換えません。

再試行前に、所有者は writer が冪等か、部分出力がすでにあるかを検証します。修復は固定入力スナップショットでテストし、承認済み手順で影響キーを再処理します。照合では受理数と拒否数の合計をソース数と比較し、キーの二重書き込みがないことと、修正値が期待フィクスチャに一致することを確認します。デプロイ記録にコードリビジョン、モデルバージョン、入力スナップショット、テスト証拠、出力先を結び付けます。この手順で正しいモデルと正しいエンドツーエンドバッチを区別でき、後続レビュー担当者が判断を再現できます。

:::predict スコアリングジョブは最終タスク成功を報告しますが、入力キー 8,000 件のうち 7,842 行しか書き込まれていません。欠落行はすべて最新の生成元変更後に空文字列の `income` 値を持ちます。バッチを受け入れる前にリリース責任者はどの境界証拠を確認すべきですか？
ソース、特徴量、受理、拒否の各キー数を比較し、元の値と拒否理由を保持します。次に正確な候補成果物に対するテストで、宣言済みの null と空文字列の契約を検証します。書き込みタスク成功が証明するのは残った行が書き込まれたことだけです。
:::

```oca-lab
{
  "id": "dbmlp-2-2c-score-contract",
  "type": "branch",
  "title": "スコアリング契約の不一致をトリアージする",
  "start": "boundary",
  "nodes": {
    "boundary": {
      "prompt": "スコアリング実行はソースキー 8,000 件から 7,842 行を書き込みます。欠落行の収入値は空文字列で、モデル成果物は正常に読み込まれます。運用担当者は最初に何を調べるべきですか？",
      "choices": [
        {
          "label": "欠落スコアをそれぞれ 0 で埋めてバッチを完了扱いにする。",
          "verdict": "avoid",
          "outcome": "出力に実在しない予測が入り、失敗行が隠れます。",
          "explain": "空の入力値がリスクスコア 0 を意味する証拠はありません。拒否行を保持し、置き換えを作る前に契約を調べます。"
        },
        {
          "label": "ソース、特徴量、スコアリングの境界でキー数と拒否記録を比較し、元データと候補バージョンを保持する。",
          "verdict": "best",
          "outcome": "不完全な出力を隠さず障害を特定できます。",
          "explain": "書き込みタスク成功とモデル読み込み成功だけでは、欠落キー 158 件を説明できません。境界ごとの件数と拒否詳細でデータ契約を検証します。",
          "next": "repair"
        }
      ]
    },
    "repair": {
      "prompt": "契約では収入は null 可ですが、最新の生成元は空文字列を送ります。部分書き込みがすでにあるかもしれません。修復をどう検証すべきですか？",
      "choices": [
        {
          "label": "固定スナップショットで空文字列処理を明示的にテストし、writer の冪等性を確認してから、影響キーを再処理し件数と値を照合する。",
          "verdict": "best",
          "outcome": "対象を絞った修復を完全性、正確さ、重複書き込みの観点で検証できます。",
          "explain": "テストで null と空文字列を区別し、範囲限定の再処理とキー照合で修正経路の動作を確かめます。"
        },
        {
          "label": "全バッチをすぐ再試行し、最終行数だけを確認する。",
          "verdict": "avoid",
          "outcome": "再試行で既存行が重複したり、不正変換が残ったりする可能性があります。",
          "explain": "部分書き込みと冪等性の動作は不明です。行数だけではキーの一意性やスコアの正確さを確認できません。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **model estimator だけをテストする。** preprocessing、feature の受け渡し、出力書き込みもテストします。
- **古い notebook data を使う。** 現在の入力契約と schema から fixture を作成します。
- **null と未知の値を無視する。** 想定する処理を定義してテストします。
- **endpoint validation を quality の証拠とみなす。** これはdeployment準備を確認するもので、成果ではありません。
- **release 候補と異なる artifact をテストする。** 登録済み version とその dependency をロードします。
- **error 後に placeholder 出力を返す。** 必須入力や依存関係が欠けたら明確に失敗させます。
:::

:::exam-lens 試験のポイント
- Unit、integration、end-to-end、deployment validation を区別する。
- schema、key、timestamp、model output に対する assertion を選ぶ。
- 正常系だけでなく、無効入力と障害処理をテストする。
- release test では実際に配備する保存済み model artifact を使う。
- test 通過後も本番監視が必要な理由を説明する。
:::

## Summary

- コンポーネント境界に応じて、各 test が確認する内容を決めます。
- Unit test はロジックを分離し、integration test は接続契約を検証します。
- null、schema drift、duplicate key、無効入力を意図的に試します。
- release check では実際に配備する artifact をロードします。
- test は既知のリスクを減らし、監視はrelease後の動作を検出します。
