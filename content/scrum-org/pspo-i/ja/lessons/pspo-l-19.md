---
id: pspo-l-19
exam: pspo-i
lang: ja
title: 製品成果物の透明性と有用性を保つ
summary: Product Backlog、Sprint Backlog、Incrementを実態に合わせます。
---

:::brief 三つのダッシュボードで状態が異なる
経営ダッシュボードはBacklog項目を「確約済み」「90パーセント完了」「準備済み」と示しますが、意味は共有されていません。Product Backlogは役員用表計算と違う順序です。Developersによれば依存関係が見つかり、Sprint計画を変えました。Product Ownerは、Scrum成果物を報告官僚制に変えず、共通の検査可能な状態を作ります。
:::

## 成果物は共通の意味を必要とする

Scrum成果物は作業や価値を表し、重要情報の透明性を最大化するよう設計されています。Product Backlogは製品改善に必要な項目の変化する順序付きリストです。Sprint BacklogはSprint中のDevelopersの計画です。IncrementはProduct Goalに向かう具体的で利用可能な段階です。複数の表示が矛盾すれば、進捗や次の判断が難しくなります。

「確約済み」「準備済み」は人によって意味が異なります。管理者は顧客への約束、DeveloperはSprintで選んだ項目、Product Ownerは上位にある項目を意味するかもしれません。実際の意味を定義し、理解できるようにするか、そのラベルをやめます。

「90パーセント完了」は共通定義がなければ特に危険です。コード実装、テスト通過、統合済み、Definition of Done適合のどれでしょうか。Scrum成果物のコミットメントではありません。実際の状態を隠すなら透明性を弱めます。

## 各成果物をコミットメントに合わせる

Product BacklogのコミットメントはProduct Goalです。製品の目標となる将来状態を示し、Scrum Teamの計画を支えます。Sprint BacklogのコミットメントはSprint Goalです。Sprintの作業に一貫性と焦点を与えます。IncrementにはDefinition of Doneが適用され、作業がIncrementに含まれるための品質状態を示します。

これらのコミットメントが成果物の意味を支えます。Product Backlog itemは製品改善と順序の観点で理解します。Sprint BacklogはSprint Goalに向かうDevelopersの現在の計画です。IncrementにはDefinition of Doneを満たす作業だけを含めます。テストに失敗した機能を役員表では「準備済み」とするなら、表示は品質基準と矛盾します。

| 成果物 | コミットメント | 透明性の確認 |
|---|---|---|
| Product Backlog | Product Goal | 現在の順序と目標が理解されているか |
| Sprint Backlog | Sprint Goal | Developersが計画を検査・適応できるか |
| Increment | Definition of Done | 利用可能で合意品質を満たすか |

ツールを使うだけで透明になるわけではありません。デジタルボードは古いかもしれません。意味を共有し正確に示すなら表計算も有用です。Scrumではツールを定めていません。Product OwnerはProduct Backlogを透明、可視、理解可能にします。DevelopersはSprint Backlog計画を持ちます。Scrum Teamが検査可能なIncrementを作ります。

## 矛盾する状態表示を直す

Product Ownerは役員表計算とProduct Backlogを比較します。顧客約束や予算予測を示すための別用途なら有用な場合があります。目的と意味を示し、現在の製品状態につなぎます。別ファイルが密かに本当の順序表にならないようにします。

依存関係が見つかったためSprint Backlogの計画が変わるのは自然です。学びに応じて最新状態を保ちます。Sprint Planning時点の古い計画では、現在のDevelopersの計画を検査できません。Developersは自分たちの調整に役立つ表現を更新します。

ステークホルダーに大まかな更新が必要なら、Product Ownerは重複ダッシュボードをDevelopersに作らせず要約できます。Doneなもの、未完了のもの、Product Goalに関するリスク、判断が必要なことを示します。個人別の状況報告に変えません。

## 不確実性を隠さず進捗を見せる

前提を示す予測は役立ちますが、Backlog項目の「確約」とは異なります。現在の範囲と依存関係に基づき、何Sprint後にIncrementを検査できそうか伝えられます。計画が変わったら予測を更新し、理由を説明します。

DoneでないProduct Backlog itemも議論に値します。現在の状態、残作業、期待成果を説明できますが、Incrementの一部として示してはいけません。ステークホルダーが一部デモを求めたら、境界を明確にして見せます。試作品と本番機能は違います。

透明性には不確実性も含まれます。Sprint中にベンダー依存を解決できるか分からないなら、その状態を説明します。項目を緑に塗っても不確実性は消えません。何を調べれば分かり、いつ再確認するかを伝えます。

## Scrumと競合する成果物を増やさない

組織では監査やコンプライアンス記録が必要かもしれません。製品チームにはリリースログ、依存関係図、顧客報告も有用です。危険なのは、各ステークホルダー用のボードを作り、それぞれ別の完了定義を持ち、同期作業ばかりになることです。製品を検査する時間を失います。

新しい項目を追加する前に、どの判断を支え、誰が必要とする情報かを確認します。Product BacklogやSprint Backlogにあるなら、リンクするか説明を改善します。別成果物が必要なら、Scrum成果物との関係と責任者を明確にします。地域の報告方法がScrum上の説明責任を変えないようにします。

チームは成果物が役立つかを検査します。Product Backlogに古い項目が多ければProduct Ownerは削除できます。Sprint BacklogがDevelopersに役立たないなら表現を適応できます。品質失敗が隠れるなら、Scrum TeamがDefinition of Doneの報告を強化します。

:::predict ダッシュボードは「90パーセント完了」と言いますが、対応経路のテストに失敗しました。Product Ownerは何を伝えますか。
実際の品質状態を説明し、Definition of Doneを満たすまでIncrementに含まれないと伝えます。割合が誤解を招くなら意味を定義するかやめます。
:::

:::exam-lens 透明性には正確な成果物が必要
Product Backlog、Sprint Backlog、Incrementには各コミットメントがあります。正しい状態を検査するのに使います。定義が衝突する報告項目や古い作業を増やしても透明にはなりません。
:::
