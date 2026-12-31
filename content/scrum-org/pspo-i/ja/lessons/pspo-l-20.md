---
id: pspo-l-20
exam: pspo-i
lang: ja
title: 範囲を適応しながらSprint Goalを守る
summary: 選択項目を固定契約にせず、新しい製品情報に対応します。
---

:::brief 住所検証でアパート番号が拒否される
配送製品チームは、誤った住所による配達失敗を減らすSprint Goalを立てました。Sprint途中に、一般的なアパート番号形式を新しい検証が拒否するとサポートから分かります。Developersは住所フォーム改善のBacklog itemを計画済みです。Product OwnerはGoalを捨てるのでも、選択項目を変えないと固執するのでもなく、どう対応するかを判断します。
:::

## Sprint Goalが作業の目的を示す

Sprint Goalは一つのSprintの目的です。Scrum Teamに一貫性と焦点を与え、別々の施策ではなく協働を促します。Sprint Backlogに対するコミットメントです。DevelopersはProduct Backlog itemを選び、Goal達成の計画を作ります。選択した項目は重要ですが、目的を与えるのはGoalです。

配送チームのGoalは、住所不備による配達失敗を減らすことです。アパート番号の問題は、これに関係するかもしれません。変更が不具合なのか、住所データの不足なのか、新しい要件なのかをProduct Ownerは明確にし、Developersと選択肢を検討します。

Goalに向けて計画を適応できるなら、そのGoalを保ちます。選択作業の一部を削除、置換、縮小するかもしれません。DevelopersがSprint Backlog計画を更新します。Product Ownerは製品上の影響を説明し、最も重要な成果を示します。

## 計画を変えられない契約としない

Sprintは、学びへの対応を禁止する固定契約ではありません。新しい証拠が得られればProduct OwnerとDevelopersは範囲を明確にし再交渉できます。これはProduct Ownerが一方的にSprint Goalやタスクを変える意味ではありません。Scrum TeamでGoalの有効性を検査し、計画を適応します。

チームは郵便番号の正規化、確認メッセージ、配送区域の表示を予定したとします。アパート番号問題で新しい正規化規則が使えないなら、対応がGoal達成に必要かDevelopersが判断します。残り容量が少なければ、確認メッセージを後回しにできます。Product Ownerは製品影響を話し、Developersは計画を変えます。

| 新情報 | Product Ownerが話し合うこと | Developerが計画すること |
|---|---|---|
| 正しいアパート住所を拒否 | 配達失敗削減に直結するか | どの変更とテストが必要か |
| 新しい地図表示依頼 | 現在のSprint Goalを支えるか | Goalにリスクを与えず実施できるか |
| ベンダーのデータが不完全 | どの成果ならまだ実現できるか | 安全な代替策はあるか |
| 現在のGoalが無効 | Sprintを取り消すべきか | どの作業が依然有用か |

Product Ownerは顧客が説明に来たからと無関係な依頼を即座にSprintへ加えません。別項目には価値があっても、将来のProduct Backlogに置けます。焦点を保ちつつ、何が重要かを変える証拠を受け入れます。

## Sprint Goalが古くなったかを見極める

新情報でGoalが古くなることもあります。規制当局が住所要件を撤回したり、安全問題で製品の優先事項が変わったりすれば、同じSprintを続ける意味がないかもしれません。Product OwnerはSprint Goalが無効になった時にSprintを中止できます。予測が変わっただけ、ステークホルダーが別作業を望むだけでは中止しません。

中止は重大な判断です。Scrum Teamは証拠を理解し、範囲を調整すれば価値を作れるかを検討します。Goalに価値があれば、計画の変更で十分かもしれません。Goalが無価値なら、続けると能力を浪費します。Product Ownerは判断理由と次のProduct GoalまたはBacklog選択肢を説明します。

Sprint Goalを逃しただけでSprintが無効になるわけではありません。Scrum Teamは成果を検査し学べます。Sprint Reviewは成果と将来の適応を話し合う機会です。RetrospectiveではScrum Teamが作業方法を改善します。

## 範囲を変えても製品品質を守る

Sprint Goalを達成する圧力で品質を下げません。アパート番号を拒否しないために全住所検証を無効にすれば、別顧客の配達失敗を招くかもしれません。Developersは利用可能なIncrementとDefinition of Done遵守に責任を持ちます。Product Ownerは成果を支える範囲を話しますが、Doneでない作業をDoneとして報告するよう求めません。

チームは広い正規化変更より、限定修正の方が安全と分かるかもしれません。最大の配送業者が使うアパート形式に対応し、非対応形式は追加調査の記録をするIncrementが考えられます。Definition of Doneを満たしSprint Goalを支えるなら有用でしょう。制限を透明にし、他顧客を除外するリスクを理解します。

Product Ownerは「何とかして」と言わないようにします。Developersに品質妥協やリスク隠蔽を迫る可能性があります。成果、制約、顧客影響を説明し、Developersの計画案を聞きます。その後、範囲が実現可能か、残る学びは何か検査します。

## Sprintの成果から学ぶ

Sprint Reviewで成果を示し、住所変更が配達失敗にどう影響したかを説明します。アパートでは動き、地方住所では問題が残るなら、その差を伝えます。ステークホルダーが新しい情報を共有できます。Product Ownerは検討後、Product Backlogを順序付けます。

Retrospectiveではアパート形式を早く発見できなかった理由をScrum Teamが調べます。顧客例をリファインメントで見なかったのか、テストデータが標準住所しか扱わなかったのか。責任追及を避けて作業を改善します。Developersは代表的な住所例を追加できます。Product Ownerはサポート証拠を早く提供します。Scrum Masterは変更の効果を検査します。

Sprint Goalは焦点を与えますが、現実を無視する盾ではありません。不要な変更を抑えつつ、目標に役立たない計画を完了するのも避けます。ScrumではGoalに集中しながら計画を適応します。

:::predict 正しいアパート住所が拒否され、修正には予定済み地図表示を外す必要があります。Product Ownerは何を話しますか。
配達失敗を減らすSprint Goalにどちらが直接貢献するかを話します。Developersが計画を適応します。両方を固定したり作業を割り当てたりしません。
:::

:::exam-lens Sprint Goalを保ちつつ範囲を変える
選択したProduct Backlog itemは固定契約ではありません。Sprint Goalが焦点です。新たに学んだことに応じてProduct OwnerとDevelopersは範囲を交渉し、Developersは品質を保ってSprint Backlogを適応します。
:::

## 顧客への影響を見続ける

Sprint中の選択肢は、作業量だけでなく顧客への結果で比べます。アパート住所を処理できない不具合を直すため地図表示を延期するなら、配達失敗の減少と住所修正の負担軽減が、Sprint Goalに対して重要な成果かを確認します。延期によって顧客が住所を確認できず誤配送が増えるなら、影響の見立ては変わります。Product Ownerは顧客やサポートの証拠を共有し、Developersと範囲を相談します。どの案でも、Definition of Doneを下げて品質を隠すことはしません。Sprint Reviewでは、完成したIncrementと実際の顧客影響を確かめ、次の判断に使います。
