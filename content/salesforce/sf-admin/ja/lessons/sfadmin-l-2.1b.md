---
id: sfadmin-l-2.1b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-2.1]
lang: ja
title: "リレーションシップ、Roll-Up Summary、Junction Object"
summary: "Lookup と Master-Detail の比較、Junction Object による多対多モデル、および Roll-Up Summary の制約を解説します。"
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-setup-and-objects/get-started-with-administrator-certification-prep
    title: "Get Started with Administrator Certification Prep (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Platform Administrator Certification", "Configuration and setup"]
  - url: https://trailhead.salesforce.com/content/learn/modules/lightning_app_builder/lightning_app_builder_intro
    title: "Get Started with the Lightning App Builder (Trailhead)"
    checked: 2026-12-11
    expect: ["Lightning App Builder", "Lightning page"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief データモデリングチケット: 多くの社員が取得する認定資格を管理する
人事運用チームは、どの社員がどの技術認定資格を保有しているかを、取得日、有効期限、更新ステータスとともに管理したいと考えています。1 人の社員が複数の資格を取得でき、1 つの資格を数百人の社員が取得できます。`Cert_1__c` から `Cert_5__c` まで 5 つのルックアップ項目を作る設計は、誰かが 6 つ目を取得した時点で破綻し、レポート集計もできなくなります。適切なリレーション種別を選び、**Junction Object(中間オブジェクト)** を構築し、どこに Roll-Up Summary 項目を置くべきか判断する必要があります。
:::

## Lookup リレーションと Master-Detail リレーション

Salesforce はオブジェクト間でレコードを接続する基本リレーションとして、**Lookup** と **Master-Detail** の 2 つを提供します。共有継承、連鎖削除(cascade delete)、所有権、Roll-Up Summary の可否といったアーキテクチャ上の結果は、すべてこの選択から直接決まります。

| 機能・特性 | Lookup リレーション | Master-Detail リレーション |
|---|---|---|
| **子レコードでの必須性** | 既定では任意(空欄可) | **常に必須**(親なしで子は存在不可) |
| **子レコードの Owner 項目** | 独自の `OwnerId` を保持 | **Owner 項目なし**(親から共有・セキュリティを継承) |
| **親削除時の挙動** | 参照クリア、削除制限、または連鎖削除(任意) | **連鎖削除**(親を消すと子もすべて削除) |
| **Roll-Up Summary 項目** | ネイティブ非対応(Flow または Apex が必要) | **ネイティブ対応**(親側で `COUNT`、`SUM`、`MIN`、`MAX`) |
| **親の変更(Reparenting)** | 可能 | 項目設定で **Allow reparenting** が有効な場合のみ可能 |
| **OWD 共有モデル** | 子オブジェクトで独立設定 | **Controlled by Parent**(親レコードのアクセスに従う) |

2 つのレコードの結合が緩く、子レコードに独自のライフサイクルや共有要件がある場合(例: Opportunity に紐づける任意の `Partner_Account__c`)は **Lookup** を選びます。逆に、親なしでは子が意味を持たず、アクセス制御を常に親へ追従させ、ネイティブの Roll-Up Summary を使いたい場合(例: `Invoice__c` 配下の `Invoice_Line__c`)は **Master-Detail** を選びます。

既存の Lookup 項目を Master-Detail に変換する際の実務制約として、**既存の子レコードすべてに Lookup 値が入力済みでなければならない**点に注意してください。1 件でも空欄が残っていると、Salesforce は欠損値のバックフィルが完了するまで変換をブロックします。

## Junction Object で多対多モデルを構築する

業務要件が「多数の A が多数の B と結びつく」(社員と資格、あるいは Opportunity と Product など)という形であれば、**各親オブジェクトへ向かう 2 つの Master-Detail リレーションを持つ Junction Object** を作成します。

今回のシナリオでは、`Employee_Certification__c` というカスタムオブジェクトを作成し、次の項目を持たせます。

- `Employee__c` への **Primary Master-Detail**(中間レコードの主たる共有、見た目、所有制御を決定)。
- `Certification__c` への **Secondary Master-Detail**。
- 組み合わせ自体に属するカスタム項目: `Earned_Date__c`、`Expiration_Date__c`、`Status__c`。

```oca-walkthrough
{
  "id": "sfadmin-l-2-1b-relationship-model",
  "mode": "flow",
  "platform": "Salesforce Object Manager",
  "title": "多対多 Junction Object と Roll-Up Summary の流れ",
  "caption": "2 つの Master-Detail リレーションを使って Employee_Certification__c が Employee__c と Certification__c を結ぶ仕組み。",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce and Object Manager are trademarks of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "nodes": [
    {"id": "emp", "label": "Employee__c", "sub": "Primary Master"},
    {"id": "junc", "label": "Employee_Certification__c", "sub": "Junction (2 Master-Detail)"},
    {"id": "cert", "label": "Certification__c", "sub": "Secondary Master"},
    {"id": "rollup", "label": "Roll-Up Summary", "sub": "COUNT / SUM / MIN / MAX"}
  ],
  "steps": [
    {"label": "1. Primary Master", "note": "Junction Object 上で最初に作成した Master-Detail がプライマリとなり、外観と共有制御を定義します。", "activeNodes": ["emp"]},
    {"label": "2. Junction 作成", "note": "Employee_Certification__c に取得日、有効期限、ステータスなど組み合わせ固有の属性を保持します。", "activeNodes": ["junc"]},
    {"label": "3. Secondary Master", "note": "Certification__c への 2 つ目の Master-Detail を追加して多対多モデルを完成させます。", "activeNodes": ["cert"]},
    {"label": "4. 標準 Roll-Up", "note": "両方の親オブジェクトで有効資格数などの標準 Roll-Up Summary 項目を計算できます。", "activeNodes": ["rollup"]}
  ]
}
```

ある `Employee__c` を削除すると、その社員に紐づく中間レコードだけが削除され、`Certification__c` のマスター定義には影響しません。同様に `Certification__c` を廃止しても、対応する中間行だけが消えて `Employee__c` レコードは無事です。そして**両方**の親オブジェクトで、有効資格数のカウントや直近の有効期限算出にネイティブの Roll-Up Summary 項目を利用できます。

## マスター側の Roll-Up Summary のルールと制限

**Roll-Up Summary** 項目は Master-Detail リレーションの **master(親)** 側(および Account と Opportunity、Opportunity と Opportunity Product といった一部の標準親子ペア)にのみ作成できます。サポートされる集計関数は 4 種類です。

- `COUNT`: 詳細レコードの件数(フィルター条件付きも可能)。
- `SUM`: 詳細レコードの通貨、数値、パーセント項目の合計。
- `MIN`: 数値、通貨、パーセント、日付、日時の最小値。
- `MAX`: 数値、通貨、パーセント、日付、日時の最大値。

Roll-Up Summary に関する代表的な試験トラップは 2 つあります。第 1 に、クロスオブジェクト数式項目や `TODAY()`、`NOW()` のような揮発性関数を参照する項目はフィルター条件に使えません。第 2 に、1 オブジェクトあたりの Roll-Up Summary 項目数には上限があり(既定 25、状況により Salesforce サポートで拡張可)、1 つのオブジェクトに作成できる Master-Detail リレーションは最大 **2 つ**までです。

## 自己リレーションと階層リレーション

Object Manager では、次の 2 つの特殊なリレーションも使われます。

- **自己リレーション(Self-relationship)**: 同じオブジェクト自身を参照する Lookup 項目(例: `Account` 上の `Parent Account`)。企業階層や地域集計レポートを実現できます。
- **階層リレーション(Hierarchical relationship)**: **User オブジェクト専用**のリレーション(例: `Manager`)。循環参照を防ぎながらユーザー同士を紐づけられます。

:::warning レコードを別親へ移すには Allow reparenting の明示設定が必要
既定では、Master-Detail の詳細レコードを一度保存すると、別の親レコードへ付け替えられません。業務上 `Employee_Certification__c` や `Invoice_Line__c` を修正先の親へ移動する可能性があるなら、設計時に Master-Detail 項目定義で **Allow reparenting** をオンにしてください。
:::

:::predict 管理者は関連する `Warranty__c` の `Replacement_Cost__c` を合計する `Total_Warranty_Value__c` 項目を `Account` に作りたいと考えています。現在 `Warranty__c` は **Lookup** で `Account` に紐づいており、古い 12 件で `Account__c` が空欄です。なぜまだ Roll-Up Summary を作れないのでしょうか。
理由は 2 つあります。ネイティブの Roll-Up Summary には **Master-Detail** リレーションが必要であり、かつ既存 `Warranty__c` の全レコードで `Account__c` が埋まっていないと Salesforce が Lookup から Master-Detail への変換を拒否するためです。まず 12 件をバックフィルして変換するか、Lookup のままにするなら Record-Triggered Flow で集計します。
:::

## リレーション種別がレポートと自動化に与える影響

Object Manager でのデータモデリング判断は、数ヶ月後のレポート作成や自動化の保守コストに直結します。**Master-Detail** リレーション(および 2 つの Master-Detail を持つ **Junction Object**)を採用すれば、標準の **Report Type** が自然な内部結合とグループ化に対応し、**Roll-Up Summary** も Flow 保守やガバナ制限リスクなしでネイティブに動作します。

一方、業務要件上どうしても **Lookup** を使わなければならない場合(子レコードが独立した `OwnerId` と `Private` OWD 共有を必要とする場合や、親が任意項目である場合)、ネイティブの Roll-Up Summary は使えません。そのようなケースでは、作成・更新・削除・復元に応じた **Record-Triggered Flow** を構築して親側の集計値を同期します。将来の管理者が手動インポートで上書きしないよう、項目説明に自動更新ロジックの存在を明記してください。

最後に、**Junction Object** の共有継承ルールを確認しましょう。ユーザーが主マスターに `Read Only`、副マスターに `Read/Write` のアクセス権を持つ場合、Salesforce は Master-Detail 項目定義に設定された **Sharing Setting**(`Read Only` または `Read/Write`)に従って中間レコードの編集・削除可否を判定します。

## Junction Object の Sandbox から本番への展開計画

新しい **Junction Object**(`Employee_Certification__c`)を Outbound Change Set で本番へ昇格させるときは、カスタムオブジェクト本体、**両方**の Master-Detail 項目、属性用の全カスタム項目(`Earned_Date__c`、`Expiration_Date__c`、`Status__c`)、`Employee__c` と `Certification__c` に追加した **Roll-Up Summary** 項目、オブジェクト CRUD と FLS を付与する **Permission Set**、そして新しい関連リストを表示する **Lightning Record Page** を漏れなく同梱します。本番で **Validate Only** を実行し、両親オブジェクトの存在とすべての数式・集計のコンパイル成功を確認したうえで、予定変更ウィンドウ内で展開してください。展開後は標準人事ユーザーでテスト用中間レコードを 1 件作成し、共有継承、必須の親ルックアップ、Roll-Up 再計算まで一気通貫で検証します。

:::exam-lens Junction Object と連鎖削除の手がかりを見抜く
問題文に**多対多(many-to-many)**の要件が出てきたら、即座に**2 つの Master-Detail を持つ Junction Object** を探してください。**最初**に作成した Master-Detail が共有や見た目の主マスターになること、どちらかの親を削除すると子も自動削除されること、そしてネイティブ Roll-Up Summary には Master-Detail(または一部の標準親子ペア)が必要な点を覚えておきましょう。
:::
