---
id: cplus-l-2.4
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-2.4]
lang: ja
title: "テンプレート、状態、ドリフト: コードでデプロイする"
summary: "宣言的なテンプレートと構成ファイルがコンソールのクリックをどう置き換えるか、状態ファイルが次の変更を決める理由、バージョン管理とテストが作り直しを正しく保つ方法を示します。"
origin: ai-draft
sources:
  - url: https://developer.hashicorp.com/terraform/intro
    title: "Introduction to Terraform (HashiCorp)"
    checked: 2027-01-02
    expect:
      - "terraform is an infrastructure as code tool that lets you build, change, and version cloud and on-prem resources safely and efficiently."
      - "the core terraform workflow consists of three stages"
  - url: https://developer.hashicorp.com/terraform/language/state
    title: "State (HashiCorp Terraform)"
    checked: 2027-01-02
    expect:
      - "the primary purpose of terraform state is to store bindings between objects in a remote system and resource instances declared in your configuration."
      - "we recommend storing state in hcp terraform or a remote backend to securely store state and collaborate with team members."
  - url: https://learn.microsoft.com/en-us/azure/azure-resource-manager/templates/overview
    title: "What is Azure Resource Manager (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "to implement infrastructure as code for your azure solutions, use azure resource manager templates (arm templates)."
      - "templates are idempotent, which means you can deploy the same template many times and get the same resource types in the same state."
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/Welcome.html
    title: "What is AWS CloudFormation (AWS)"
    checked: 2027-01-02
    expect:
      - "when you provision your infrastructure with cloudformation, the cloudformation template describes exactly what resources are provisioned and their settings."
      - "if at any point you need to reverse changes to your infrastructure, you can use a previous version of your template."
  - url: https://docs.ansible.com/projects/ansible/latest/playbook_guide/playbooks_checkmode.html
    title: "Validating tasks: check mode and diff mode (Ansible)"
    checked: 2027-01-02
    expect:
      - "modules that support check mode report the changes they would have made."
      - "modules that do not support check mode report nothing and do nothing."
  - url: https://developer.mozilla.org/en-US/docs/Glossary/JSON
    title: "JSON (MDN)"
    checked: 2027-01-02
    expect:
      - "json does not natively represent more complex data types like functions, regular expressions, dates, and so on."
review:
  expert: { by: "Hermes Japanese translation AI", date: "2027-01-02" }
  second: { by: "Hermes Japanese editorial AI", date: "2027-01-02" }
status: published
---

:::brief 手作業で作り直したラボ クラスター

Ashgrove Institute の材料ラボは、大学院生 3 人と技術員 1 人が管理するクラウド アカウントで、測定器クラスターを動かしています。ストレージ キーが公開フォーラムに投稿されたあと、チームはコンソールのスクリーンショットを見ながら 11 時間でクラスターを作り直しました。作り直しは近かったものの同一ではなく、ファイアウォール規則が 2 つ異なり、1 つのサブネットが別の IP アドレス範囲を使い、バックアップ スケジュールは再作成されませんでした。研究部長は、ラボをバージョン管理のファイルから再現可能にし、すべての規則に書面の変更記録を残すよう求めました。次の作り直しが考古学ではなく 1 つのコマンドになるようにするためです。

:::

## コンソールのクリックではなく宣言的なファイル

コードとしてのインフラ (infrastructure as code、IaC) ツールは、環境の望ましい状態を、人が読めてバージョン管理システムが差分を取れるテキスト ファイルに保存します。HashiCorp は Terraform を、クラウドとオンプレミスのリソースのためのコードとしてのインフラ ツールと説明します。チームは人が読める構成を書き、バージョン管理し、共有し、1 つのワークフローを実行して環境をプロビジョニングし管理します。その中核ワークフローは 3 段階です。構成を書き、構成と現状を比べて変更を計画し、承認後に適用します。

Azure は同じ考え方に別の構文を使います。ここでのコードとしてのインフラは Azure Resource Manager テンプレート、つまりリソースとそのプロパティを宣言する JSON ファイルです。ドキュメントはテンプレートを冪等と呼び、同じテンプレートをもう一度適用してもリソースの種類は意図した状態のままになります。また、what-if 操作が何かを実行する前に作成、更新、削除をプレビューします。

CloudFormation はテンプレートとスタックを使います。テンプレートはリソースと設定を記述し、スタックはまとめて管理するリソースを記録します。変更セットは更新を適用する前に、提案された変更をプレビューします。以前のテンプレートはバージョン管理に残し、レビューして元に戻す案を作れるようにします。古いテンプレートを再適用しても、データ変更や外部への副作用が自動的に元に戻るわけではありません。ロールバック手順では、それらを別に特定する必要があります。

| ツールまたは形式 | ファイルの形 | 状態を保つもの | 変更前のプレビュー |
|---|---|---|---|
| Terraform | HCL の構成 | 状態ファイルまたはリモート バックエンド | terraform plan (ID 単位の差分) |
| ARM テンプレート | JSON テンプレート | Azure Resource Manager | what-if 操作 |
| CloudFormation | JSON または YAML のテンプレート | CloudFormation のスタック | 変更セット |
| Ansible | YAML のプレイブック | モジュールが対象システムと望ましい状態を照合 | `ansible-playbook --check`。モジュールの対応範囲に限られるシミュレーション |


## 構成ロジックを試す

このブラウザー演習はクラウド アカウントに接続せず、リソースも作成しません。再現可能なデプロイにつながる小さなスクリプト判断、環境入力、条件、算術、決定的な名前を確認します。出力はシミュレーションした plan の要約です。実際のワークフローでは、apply の前に Provider による検証と plan または what-if の確認が必要です。

```oca-lab
{
  "id": "cloudplus-24-iac-plan-v1",
  "type": "code",
  "lang": "python",
  "file": "plan_names.py",
  "title": "再現可能なデプロイ計画を計算する",
  "prompt": "production では基本ノード数を 2 倍にし、それ以外の環境では変更しない条件を完成させます。nodes の 1 からの名前を作り、個数と各名前を出力してください。production の期待出力は 6 ノード、ashgrove-prod-1 から ashgrove-prod-6 です。",
  "trademark": "HashiCorp Terraform および Microsoft Azure Resource Manager ドキュメントに基づく構成シミュレーション演習です。Terraform は HashiCorp の商標です。Microsoft および Azure は Microsoft Corporation の商標です。OpenCert Academy はこれらの組織と提携していません。",
  "hint": "if environment == \"prod\": の次の行をインデントして nodes = base_count * 2 とします。print(nodes) の後で index を使って range(1, nodes + 1) を反復し、接頭辞と environment と str(index) をハイフンでつないで出力します。",
  "starter": "environment = \"prod\"\nbase_count = 3\nnodes = base_count\n# Apply the production rule here.\nprint(nodes)\n# Print each planned name here.\n",
  "tests": [
    {
      "name": "環境ごとに条件分岐して台数を計算する",
      "mustMatch": "if\\s+environment\\s*==\\s*[\\\"]prod[\\\"]\\s*:\\s*nodes\\s*=\\s*base_count\\s*\\*\\s*2",
      "failMsg": "基本台数は 3 のまま、本番環境ではその 2 倍にする条件を加えます。"
    },
    {
      "name": "各ノードの名前を規則に従って生成する",
      "mustMatch": "for\\s+index\\s+in\\s+range\\s*\\(\\s*1\\s*,\\s*nodes\\s*\\+\\s*1\\s*\\)\\s*:\\s*print\\(",
      "expectOutput": "6\nashgrove-prod-1\nashgrove-prod-2\nashgrove-prod-3\nashgrove-prod-4\nashgrove-prod-5\nashgrove-prod-6",
      "failMsg": "台数を出力してから、1 から nodes まで反復し、名前を 1 行ずつ出力します。"
    }
  ]
}
```

シミュレーション出力の成功が確認するのは、演習に示した算術と命名だけです。Provider がリソース定義を受理することや、アカウントにクォータがあることは確認しません。実際のデプロイでは、リソース型、リージョン、権限、ポリシー、容量、必要な承認を確認します。生成した plan を証拠として残し、適用前に実際のプレビューと意図した変更を比較してください。

## 状態: ツールが照合する台帳

宣言的なツールは、自分が作った実オブジェクトがどれかを知る必要があります。Terraform はそれを状態ファイルに保ち、構成内のどのリソース インスタンスに、どのリモート オブジェクト (リソース ID) が属するかを記録します。操作の前に状態を実際の環境に対して更新し、その像を構成と比べて何を変えるか決めます。

ファイルは JSON ドキュメントで、HashiCorp は手で編集しないよう警告し、基本的な変更には terraform state コマンドを指します。既定では構成の隣に terraform.tfstate としてバックアップ付きで置かれ、1 人なら問題ありませんがチームには危険です。チームでは、HCP Terraform または、安全な共有アクセスとロックを構成したリモート バックエンドを使います。すべてのバックエンドに同じ機能があると仮定せず、その機能とアクセス制御を確認してください。状態ファイルにはシークレットが含まれる場合があるため、こうした保護なしにバージョン管理へ保存しないでください。

これが、うまくいく作り直しと、ほぼうまくいく作り直しの違いです。Ashgrove のコンソールでの作り直しは、スケジュールの存在を記録するものがなかったためバックアップ スケジュールを失いました。状態ファイルとテンプレートは、リソースと、ツールがそれを所有しているという事実の両方を記録します。

:::warning 状態ファイルはシークレットを漏らす

Terraform の状態ファイルは属性値を保存し、その属性の一部はパスワード、接続文字列、キーです。構成に何も含まれていなくても、公開リポジトリにコミットされた状態ファイルは資格情報を漏らしています。状態はアクセス制御と暗号化のあるバックエンドに置き、読める人を絞り、それを保持するバケットやワークスペース自体をセキュリティ境界として扱います。

:::

## ドリフト: コンソールが 1 ラウンド取るとき

ドリフトは、宣言した状態と実際の環境の差で、ふつう誰かがツールの外 (UI や CLI) で何かを変えたときに起きます。インシデント中に開けられたファイアウォール規則、慌てた当番のエンジニアがサイズを変えたディスク、手で削除して作り直したサブネット。いずれもテンプレートからは見えず、次の plan から見えます。

ドリフト検出は比較であり、ある製品だけの機能ではありません。terraform plan は状態、構成、更新後の実環境の差を報告します。ARM の what-if 操作 (リソース ID 単位の差分) はどのプロパティが変わるかを示します。夜間に plan を実行し、予期しない差があれば失敗するパイプラインは、ドリフトを障害中に発見するものから翌朝に起票されるチケットに変えます。修正には 2 つの方向があります。テンプレートを意図した新しい状態に合わせて変えるか、環境をテンプレートに合わせて戻すかです。どちらも判断であり、どちらも記録すべきものです。

## テンプレートの中の変数、条件、関数

テンプレートのスクリプト ロジックは意図的に小さいものです。変数やパラメーターは環境ごとに異なる値を持ち、条件はサイズや数を選び、演算子は値を比べ、関数は文字列を変換して名前を作り、データ型は入力を正しく保ちます。

次はロジック部分であり、そのままデプロイできる完全な構成ではありません。型付き入力、条件式、演算子、補間による名前の組み立て、再現可能な命名を示しています。実際のデプロイには、対象環境に存在する Provider とリソース型、および Provider 固有の必須プロパティが必要です。依存関係を宣言した後で `terraform validate` を実行すると、構成の構造を確認できます。構文検証に合格しても、選んだサイズ、権限、クォータ、可用性設定が要件を満たす証明にはなりません。

```hcl
variable "environment" {
  type    = string
  default = "lab"
}

variable "node_count" {
  type    = number
  default = 3
}

locals {
  name_prefix = "ashgrove-${var.environment}"
  is_prod     = var.environment == "prod"
  nodes       = local.is_prod ? var.node_count * 2 : var.node_count
}

output "planned_names" {
  value = [for index in range(local.nodes) : "${local.name_prefix}-${index + 1}"]
}
```

ARM テンプレートでの同じ考え方は、パラメーター、変数、式、三項演算子を使い、リソースのプロパティは resourceGroup().location のような関数を参照します。JSON 自体はデータ形式にすぎません。数値、文字列、真偽値、null、配列、オブジェクトを表し、関数、正規表現、日付を自然には表せません。だからこそテンプレートの式が拡張として存在し、日付は文字列として届きます。CloudFormation と Ansible が使う YAML は、同じ構造をインデントで表し、人には読みやすい一方で、余分な空白 1 つで壊れやすくなります。

## バージョン管理、テスト、監査証跡

バージョン管理されたテンプレートは、ラボに変更履歴を与えます。誰がファイアウォール規則を、いつ変えたか、その前のファイルがどうだったかです。以前のテンプレートはロールバック案を作る助けになりますが、実環境がそのバージョンと今も一致することを証明せず、外部への副作用も元に戻しません。plan または変更セットを現在の環境と比較し、元に戻す操作を適用する前に、データとサービスの互換性を確認します。

テストには 3 つの段階があります。構文とスキーマの検証は、デプロイ前に不正なファイルを捕まえます。本番以外のアカウントに対する plan や what-if の実行は、予期しない置き換え (ディスクを削除して作り直す変更など) を捕まえます。ポリシーのチェックとテンプレートのリンターは、必須タグやパブリック アクセス設定など、組織が強制する規則を捕まえます。ラボでは、パイプラインがすべての PR で検証と plan を実行し、マージされた変更だけが測定器アカウントに適用できます。

ドキュメントはコードの隣のリポジトリに置きます。スタックごとに所有者、アカウント、入力、復旧コマンドを記す短い README は、誰も更新しない wiki ページより価値があります。目標は、新しい学生が、退職した技術員に聞かずに火曜日の午後にクラスターを作り直せることです。

:::exam-lens コードでデプロイすることが問うもの

目標 2.4 では、コードを使ってリソースをデプロイし構成することが求められ、構文と同じくらいコードをめぐる概念を問います。判断の基準は、問題を性質に結び付けることです。同じ環境が 2 つ必要なら、再現可能なデプロイの宣言的テンプレートです。変わる前に何が変わるか知りたいなら、記録された状態に対する plan や what-if です。本番がリポジトリと違う理由を知りたいなら、ドリフトの比較です。悪い変更を戻したいなら、テンプレートの以前のバージョンです。よくある間違いは、JSON や YAML を問われる技術と見なし、冪等性、状態、バージョン管理を無視することです。誤答の選択肢はたいていこの 3 つを入れ替えています。

:::
