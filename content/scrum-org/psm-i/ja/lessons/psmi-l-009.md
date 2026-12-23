---
id: psmi-l-009
exam: psm-i
exam_version: Current PSM I assessment, based on the most recent English Scrum Guide
objective_ids:
- psmi-framework-5
lang: ja
title: 3つの作成物、3つのコミットメント
summary: 各Scrum作成物を対応するコミットメントに結び付け、検査の共通の参照点にします。
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The 2020 Scrum Guide (HTML)
  checked: 2026-12-13
  expect:
  - For the Product Backlog it is the Product Goal
  - For the Sprint Backlog it is the Sprint Goal
  - For the Increment it is the Definition of Done
  - an emergent, ordered list
- url: https://www.scrum.org/professional-scrum-competencies
  title: The Professional Scrum Competencies (Scrum.org)
  checked: 2026-12-13
  expect:
  - Understanding and Applying the Scrum Framework
  - Artifacts, Done
---

:::brief 作成物と確約が前提の食い違いを防ぐ
公共部門の給付チームがSprintを終えましたが、運営グループには3種類の異なる状況報告が届いています。1つは更新リリースの準備ができているとし、別の報告は未完了の統合作業を数え、3つ目はリリースが完了したとしています。Scrum Masterは、次の検査の前に、作成物の情報とそのコミットメントをチームが理解できるよう支援します。
:::

## 各 Scrum 作成物を単一の公式な確約へ対応付ける

### 作成物によって作業と価値を検査できる
Scrumでは、Product Backlog、Sprint Backlog、Incrementの3つを正式な作成物として定めています。これらは作業または価値を表し、重要な情報の透明性を最大化するように設計されています。ステークホルダーは、関連する作成物を確認し、個人的な状況説明に頼らず、その内容を理解できる必要があります。作成物は単なる文書やツールの画面ではありません。検査と適応の共通基盤を可能にする情報です。

各作成物には1つのコミットメントがあります。Product BacklogのコミットメントはProduct Goalです。Sprint BacklogのコミットメントはSprint Goalです。IncrementのコミットメントはDefinition of Doneです。この対応関係は覚えやすいものですが、より重要なのは運用上の目的です。それぞれのコミットメントは、意味のある進捗に検査の焦点を合わせる助けになります。Product Goalと結び付けずに完了したタスクを多く報告するチームは、忙しくても、有用なプロダクトの進捗を示せていないことがあります。

Product Goalは、Scrum Teamが計画の目標として利用できる、プロダクトの将来の状態を示します。これはProduct Backlogに含まれます。残りのバックログは、それを実現するために必要な内容を定義する形で形成されます。チームは、次のProduct Goalに取り組む前に、1つのProduct Goalを完了するか、断念します。これは、開始時点ですべてのバックログ項目が明らかになっているという意味ではありません。何の作業が必要かについての理解は学習によって変わるため、バックログは創発的なものです。

Sprint Goalは、そのSprintの単一の目標です。Developersはこれにコミットし、具体的な作業内容には柔軟性を残しながら、Sprintの作業に一貫性を与えます。Sprint Backlogは、理由、内容、方法をまとめたものです。つまり、Sprint Goal、選択したProduct Backlog項目、実行可能な計画を含みます。Developersはこの計画を所有し、学びに応じて更新します。Sprint Goalのないタスクリストでは、チームが有用な成果を追求し続けているかどうかが見えにくくなることがあります。

Incrementは、Product Goalに向けた具体的な足掛かりです。過去のIncrementに追加され、Increment同士が連携して機能することを確かめるため、十分に検証されています。価値を提供できるよう、利用可能でなければなりません。そのコミットメントであるDefinition of Doneは、プロダクトに求められる品質基準を満たしたIncrementの状態を正式に記述するものです。このコミットメントは、すべてのIncrementを直ちにリリースしなければならないという意味ではありません。Definition of Doneを満たさない作業は、Incrementの一部として数えられないという意味です。

### コミットメントは互いに置き換えられない
Product GoalはSprint Goalより長期的なものです。Sprint Goalは1つのSprintを導きます。Definition of Doneは品質の状態を記述するものであり、ビジネス上の成果やSprintの目標ではありません。チームが「すべてのテストに合格する」をSprint Goalにすると、品質基準とSprintの理由を混同しています。「新しいサービスを開始する」をDefinition of Doneにすると、品質の記述をプロダクトの成果に変えてしまっています。

透明性は、明確で検査可能な内容に依存します。「ポータルを改善する」のような曖昧なProduct Goalでは、意図する将来の状態をチームやステークホルダーが判断しにくくなります。「チケット14から19を完了する」のようなSprint Goalは作業を列挙していますが、それらの項目がなぜまとまっているのかを説明できない場合があります。「品質が良い」とするDefinition of Doneでは、Incrementが完了しているかどうかを判断する共通の基準がありません。Scrum Guideは、これらの記述に使うテンプレートや必須ツールを定めていません。チームは、自分たちの状況に十分合う明確さで情報をまとめます。

Product Ownerは、Product Goalの策定と伝達を含む、効果的なProduct Backlog管理にも責任を持ちます。DevelopersはSprint Backlogの計画を作成し、Definition of Doneを遵守する責任を負います。Scrum Teamは、各Sprintで価値があり有用なIncrementを作成する責任を負います。これらの責任は作成物を結び付けますが、コミットメントを同義語にしたり、すべての作成物に関する作業を1人に移したりするものではありません。

### 作成物の検査で明らかになること
作成物は、現在の理解を見えるようにします。検査により、選択したバックログ項目がSprint Goalを支えていない、あるいはIncrementがDefinition of Doneの品質基準を満たしていないといった不一致が明らかになることがあります。その場合、チームは適応できます。ボード上で未完了の作業を完了と表示して隠したり、予測を確約された成果として説明したりしてはいけません。進捗の根拠は、検査対象の作成物とコミットメントを示す必要があります。

ステークホルダーから、ある機能がリリース可能かと尋ねられることがあります。確認すべきなのは、その作業が利用可能なIncrementに含まれ、Definition of Doneを満たしているかどうかです。開発者がカードを「完了」という列に移動したかどうかではありません。チームのDefinition of Doneを満たさない場合、その作業はIncrementの一部ではありません。今後の検討に向けてProduct Backlogに戻します。これはフレームワーク上のルールであり、状況報告を良く見せるために免除できるチーム独自の好みではありません。

```oca-walkthrough
{
  "id": "psmi-l-009-artifacts-commitments",
  "mode": "flow",
  "platform": "Scrum Framework",
  "title": "Scrum の 3 つの作成物と 3 つの確約",
  "caption": "各作成物は重要な情報の透明性を最大化するための情報を含みます。",
  "trademark": "The 2020 Scrum Guide (CC BY-SA 4.0) に基づく説明図です。Scrum.org および Professional Scrum Master は Scrum.org の商標です。OpenCert Academy は Scrum.org と提携していません。",
  "nodes": [
    {
      "id": "pb",
      "label": "Product Backlog",
      "sub": "Product Goal"
    },
    {
      "id": "sb",
      "label": "Sprint Backlog",
      "sub": "Sprint Goal"
    },
    {
      "id": "inc",
      "label": "Increment",
      "sub": "Definition of Done"
    }
  ],
  "steps": [
    {
      "label": "1. Product Backlog -> Product Goal",
      "note": "プロダクト改善に必要なものの創発的で順序付けられた一覧です。Product Goal が長期目標です。",
      "activeNodes": [
        "pb"
      ]
    },
    {
      "label": "2. Sprint Backlog -> Sprint Goal",
      "note": "Sprint Goal 達成のために Developers が計画する作業のリアルタイムな全体像です。",
      "activeNodes": [
        "sb"
      ]
    },
    {
      "label": "3. Increment -> Definition of Done",
      "note": "Product Goal への具体的な踏み石です。Definition of Done を満たした作業のみ Increment に入ります。",
      "activeNodes": [
        "inc"
      ]
    }
  ]
}
```

## 確約を使って認識のずれを表面化させる

給付チームのProduct Goalは、対象となる住民が電話をかけずにオンラインで更新手続きをできるようにすることです。Sprint Planningで、チームは更新申請者の本人確認の失敗を減らすことに合意します。Developersは、本人確認の再試行フローを改善するバックログ項目を選び、Sprint Backlogに実行可能な計画を記述します。Sprint中にタスクの順序を変えても、Sprint Goalは成果として維持されます。

レビュー時に、Developersは統合されたフローを実演します。ある項目は単体チェックに合格しますが、チームのDefinition of Doneで必須とされているアクセシビリティ検証に失敗します。Product Ownerは、その項目をIncrementの一部として数えられるか尋ねます。答えはいいえです。それは未完了の作業であり、今後の検討に向けてProduct Backlogに戻ります。チームはIncrementの利用可能な部分を検査できますが、失敗した項目を完了したとは主張しません。

Scrum Masterは、短時間の作成物の確認を進行できます。まず、Product Goalがどのような将来の状態を示しているかを尋ねます。次に、Sprint Goalがその状態にどう近づけるかを尋ねます。続いて、Sprint Backlogに現在の計画と選択した作業が記載されているかを確認します。最後に、Definition of Doneに照らしてIncrementを検査します。この順序で作成物に一貫した筋道があるか確かめられ、Sprint Reviewを状況報告会に変えずに済みます。

| 作成物 | コミットメント | 有用な検査の問い |
|---|---|---|
| Product Backlog | Product Goal | チームはどのような将来の状態を目指していますか？ |
| Sprint Backlog | Sprint Goal | このSprintの目標と現在の計画は何ですか？ |
| Increment | Definition of Done | どの作業が利用可能で、求められる品質基準を満たしていますか？ |

:::predict Product Backlog に対する進捗測定の基準として透明性と集中をもたらす確約は何ですか。
Product Goal が Product Backlog の確約です。Scrum Team の長期目標となるプロダクトの将来状態を表します。
:::

:::warning 責任を曖昧にする追加の作成物を増やさない
- **ボード自体が作成物だと考える。** ボードが表している情報と、その情報が透明になっているかを検査します。
- **Product GoalをSprintのタスクリストとして使う。** 長期的なプロダクトの目標と、Sprintの単一の目標を区別します。
- **選択した項目のまとまりをSprint Goalと呼ぶ。** Sprintに価値がある理由を述べ、選択した作業は別に示します。
- **部分的にしか検証されていない作業をIncrementに含める。** Definition of Doneを一貫して適用します。
- **Sprint Reviewをリリース判定の関門だと考える。** Guideでは、利用可能なIncrementはSprint Reviewより前に提供してもよいとされています。
:::

:::exam-lens Product Backlog、Sprint Backlog、Increment の組み合わせを検証する
- 3つの作成物それぞれに対応するコミットメントを答える。
- 長期的なProduct GoalとSprint Goalを区別する。
- コミットメントが透明性を高め、検査の基盤となる仕組みを説明する。
- Definition of Doneを満たさない作業がIncrementに含まれるか判断する。

重要なポイント:

- Scrumには3つの作成物があり、それぞれに異なるコミットメントがある。
- Product GoalはProduct Backlogに含まれ、将来の状態を示す。
- Sprint Goalは、そのSprintにおけるDevelopersの単一の目標である。
- Definition of Doneは、Incrementに求められる状態を記述する。
- 作成物の検査は、現在の根拠が意図した成果と異なる場合の適応を支える。
:::
