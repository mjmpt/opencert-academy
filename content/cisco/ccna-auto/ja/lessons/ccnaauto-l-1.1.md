---
id: ccnaauto-l-1.1
exam: ccna-auto
exam_version: v1.1
lang: ja
objective_ids:
- ccnaauto-1.1
- ccnaauto-1.2
title: 構造化データ形式の選択と解析
summary: JSON、YAML、XMLを選び、Pythonで解析した値を検証する方法を学びます。
scenario: A network team receives inventory exports in JSON, YAML, and XML. An automation job must validate the fields before it changes device
  settings.
sources:
- url: https://www.rfc-editor.org/rfc/rfc8259
  title: 'RFC 8259: The JavaScript Object Notation (JSON) Data Interchange Format'
  checked: 2026-12-19
  expect:
  - JSON
  - object is an unordered collection
- url: https://netascode.cisco.com/docs/guides/branch/03_understanding-nac/
  title: Introduction to Cisco Network as Code
  checked: 2026-12-19
  expect:
  - Declarative models can be represented in various formats, such as YAML, JSON, or XML
  - YAML as the primary format
- url: https://developer.cisco.com/docs/catalyst-center/quickstart/
  title: Cisco Catalyst Center API quickstart
  checked: 2026-12-19
  expect:
  - parsed and represented in Python using dictionaries
- url: https://www.rfc-editor.org/rfc/rfc7303
  title: 'RFC 7303: XML Media Types'
  checked: 2026-12-19
  expect:
  - application/xml
  - Extensible Markup Language (XML)
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
origin: ai-draft
status: draft
---
:::brief シナリオ
ネットワーク運用チームは、複数のシステムから機器一覧を受け取ります。あるシステムはJSON、別のシステムはYAML、古いコントローラーはXMLを出力します。Pythonのジョブは各ファイルを読み、機器設定を変更する前に必須フィールドを検査します。値が欠けている場合に、設定を消去する指示として扱ってはいけません。
:::

## 知っておくこと
### 構造化データは値と関係を表す
構造化形式は、画面上の配置を推測せずにソフトウェアが解析できる形でデータを表します。パーサーはテキストを辞書、リスト、文字列、数値、真偽値、null相当の値などに変換します。解析が成功しても、データがアプリケーションの要件を満たすとは限りません。構文が正しいことだけを示します。

JSONは名前と値の組であるオブジェクトと、順序を持つ配列を表します。HTTP APIでよく使われます。オブジェクト内の項目順序に意味はありません。位置ではなくキーを使って値を取得します。文字列は二重引用符で囲み、true、false、nullは小文字で記述します。

YAMLは設定ファイルで読みやすい形式です。インデントで階層を表し、リスト項目にはハイフンを使います。暗黙の型変換に注意してください。識別子が数値、日付、真偽値に見える場合は、必要な型が文字列になるよう引用符で囲みます。たとえば機器名が `on` の場合、処理系によっては真偽値と解釈される可能性があります。

XMLは開始タグと終了タグを使い、入れ子の要素や属性を表します。名前空間は異なる語彙に属する同名要素を区別します。XMLを読むときは、タグ名だけをテキスト検索せず、構造と名前空間を確認してください。同じローカル名が別の名前空間や階層に現れることがあります。

### 解析と検証は別の処理
パーサーは構文を確認して値を生成します。その後、プログラムが期待する構造と意味を検証します。ルート値の型、必須キー、各値の型、許容パターン、範囲、選択肢を確認してから設定変更に使います。

外部データは信頼できない入力として扱います。解析した文字列を実行したり、APIの値をそのままシェルコマンドや設定テンプレートに渡したりしないでください。解析エラー、スキーマエラー、業務ルール違反を別々に記録すると、原因を特定しやすくなります。

| 形式 | 主な利点 | 運用上の注意 |
| --- | --- | --- |
| JSON | APIで一般的で、基本データ型に対応しやすい | 標準JSONでは引用符が厳密で、コメントを含められない |
| YAML | 人が読みやすく、設定に適する | インデントや暗黙の型変換で値の解釈が変わる |
| XML | 要素と属性で構造が明示される | 名前空間と階層を考慮して走査する必要がある |

## 実務での手順
変更チケットに次のJSONが添付されているとします。

```json
{
  "device": "edge-rtr-07",
  "site": "west",
  "enabled": true,
  "interfaces": ["GigabitEthernet0/0", "GigabitEthernet0/1"]
}
```

Pythonで解析し、変更案を作る前にフィールドを検査できます。

```python
import json
from pathlib import Path

record = json.loads(Path("inventory.json").read_text(encoding="utf-8"))
required = {"device", "site", "enabled", "interfaces"}
if not isinstance(record, dict) or not required.issubset(record):
    raise ValueError("inventory record is missing required fields")
if not isinstance(record["device"], str) or not record["device"]:
    raise ValueError("device must be a non-empty string")
if not isinstance(record["enabled"], bool):
    raise ValueError("enabled must be a boolean")
if not isinstance(record["interfaces"], list):
    raise ValueError("interfaces must be a list")
```

解析だけでは、`west` が有効な拠点か、各インターフェイスが存在するかは分かりません。信頼できるインベントリやAPIを使って確認します。安全な手順では、変更案と元のチケットを記録し、適用前に通常の承認を受けます。

YAMLやXMLでも、独自の文字列分割や正規表現ではなく、保守されているパーサーを使います。外部データを読む場合は、パーサーのセキュリティ指針を確認します。単純なデータ解析で十分なら、任意のオブジェクトを生成する機能は避けてください。各形式のサンプルを小さなファイルとしてバージョン管理に置くと、入力構造の変更をレビューで確認できます。

ジョブが失敗したら、元の入力を保管し、ファイル名、レコード識別子、検証理由を報告します。機密値を含む可能性がある場合は、全ペイロードや認証情報をログに出しません。どの必須フィールドがなぜ不適切かを示し、秘密情報は伏せます。

データ契約では、フィールド名だけでなく許容する値も定義します。たとえば `device` は空でない文字列、`enabled` は真偽値、`interfaces` は文字列のリストと定められます。フィールドがない場合の意味も決めてください。「不明」、「変更しない」、「値を消去する」では処理が異なります。JSON、YAML、XMLはこの業務上の意味を決めません。利用側のコードと契約を対応させ、有効な例と無効な例で検査します。

同じレコードを異なる形式で受け取る場合は、テキストではなく解析結果を比べます。YAMLではコメントや空白の違いがデータを変えないことがあります。XMLは明示的な要素と属性を持ち、JSONはオブジェクトと配列に値をまとめます。変換処理が空白やキーの順番を正規化することはありますが、文字列の識別子を数値に変えたり、欠落した項目を空文字列に置き換えたりしてはいけません。想定外の値を追跡できるよう、チケットと元ファイルを保管します。

ネットワーク自動化では、運用上の境界も検証します。インターフェイス名の形式が正しくても、その機器に存在するとは限りません。拠点名が文字列でも、承認済みインベントリに登録されていない場合があります。信頼できる情報源と照合し、検証に失敗したら機器コマンドを生成する前に停止します。再試行を安全に行えるよう、どのレコードのどの規則が失敗したかを示し、トークン、共有シークレット、個人情報は伏せます。これによりデータ品質の問題と接続障害を分けて調査できます。

:::warning よくある誤り
- 構文が正しければスキーマも正しいと考える。解析後に構造と意味を検証します。
- JSONのオブジェクト項目の順序に依存する。キーで値を参照します。
- 真偽値や数値に見えるYAML識別子を引用符なしで書く。文字列型が必要な値は引用します。
- XMLの名前空間を考慮せず、タグ名だけで検索する。パーサーで名前空間とパスを指定します。
- すべての値を文字列に変換する。真偽値、数値、リスト、nullは型を保ちます。
- 解析直後に変更を適用する。信頼できる状態と照合し、変更承認を通します。
:::

:::exam-lens 試験で確認すること
- 個人の好みではなく、インターフェイスと用途に応じてJSON、YAML、XMLを選ぶ。
- マッピング、シーケンス、入れ子の値、基本スカラー型を見分ける。
- 解析とスキーマ検証が別の工程である理由を説明する。
- 解析後にPythonで作られるデータ構造を読み取る。
:::

:::predict コントローラーのエクスポートでは、サイト `harbor-07` のVLAN IDが文字列の `"210"` ですが、承認済みスキーマは整数を要求し、隣接するJSONレコードでは `210` が使われています。機器を変更する前に、検証ステップは何を報告すべきですか？
解析元の値を保持し、`harbor-07` の型不一致を報告します。スキーマに従って拒否するか明示的に正規化し、レコードが検証に合格するまで変更ワークフローを停止します。構文が正しいJSONでも、データ契約に違反することがあります。
:::

## まとめ
- 構造化形式は、画面配置に頼らずにプログラム間でデータを交換できます。
- JSONはAPI、YAMLは読みやすい設定、XMLはタグ付き要素と属性によく使われます。
- パーサーは値を作りますが、運用上の意味までは検証しません。
- 入力を使う前に必須フィールド、型、範囲、識別子を検査します。
- 取り込むデータを信頼せず、秘密情報をログに残さないでください。
