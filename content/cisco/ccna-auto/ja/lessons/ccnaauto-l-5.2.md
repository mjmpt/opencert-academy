---
id: ccnaauto-l-5.2
exam: ccna-auto
exam_version: v1.1
lang: ja
objective_ids:
- ccnaauto-5.8
- ccnaauto-5.9
- ccnaauto-5.10
- ccnaauto-5.11
- ccnaauto-5.12
- ccnaauto-5.13
- ccnaauto-5.14
title: 自動化の処理手順と変更差分を読み解く
summary: Ansible、Bash、YANGの記述を読み、差分やシーケンス図からAPIの呼び出し順序を確認します。
scenario: A reviewer receives an Ansible playbook, Bash wrapper, YANG payload, unified diff, and sequence diagram for one network change. The
  reviewer must trace what runs, what data changes, and where completion or failure is observed.
sources:
- url: https://developer.cisco.com/docs/nx-os/ansible/
  title: Ansible, Open NX-OS
  checked: 2026-12-19
  expect:
  - Playbooks specify a list of tasks
  - Inventory is the representation of information about hosts
- url: https://developer.cisco.com/docs/cisco-netconf-and-rest-device-management-api-documentation/
  title: Cisco NETCONF and REST Device Management API Documentation
  checked: 2026-12-19
  expect:
  - YANG models
  - 'NETCONF: XML'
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
network変更のreview担当者がAnsible playbook、Bash wrapper、YANG payload、unified diff、sequence diagramを受け取ります。それぞれ実行内容、変更data、完了と失敗の観測箇所を示します。承認前に対象選択、data flow、変更、失敗処理を追跡します。
:::

## 知っておくこと
### Inventoryからtask結果までAnsible playbookを読む
Ansible playbookはplayとtaskを記述するYAMLです。playはinventoryからhostを選び、connection variable、privilege escalationなどを定義します。Inventoryにはhost、group、関連variableがあります。Taskはmoduleやactionを引数付きで実行します。条件、handler、loop、失敗挙動で変化しない限りtaskは順に動きます。

最初に `hosts` を読み、対象範囲を理解します。`all` など広いgroupには意図しないproduction deviceが含まれる場合があります。`gather_facts`、connection type、credential元、`become`、variableを調べます。variableはinventory、command-line、group precedenceで上書きされることがあります。playbook内既定値だけでなく最終値を追います。

`present`、`absent`、`merged` などの宣言stateを持つnetwork moduleか、raw commandか確認します。state moduleは実装が対応する場合に冪等となります。command taskは副作用を繰り返す場合があります。`when`、`loop`、`register`、`changed_when`、`failed_when`、handlerを見て後続taskの実行条件を理解します。green runでも正しいdeviceと設定を対象にした証明ではありません。

### 実行順にBash automationを読む
Bashはcommandを順に実行し、conditional、loop、function、pipeline、exit statusでflowを制御します。引数、環境変数、path、file変更や外部APIを呼ぶcommandを特定します。`"$VAR"` とquoteすると通常一引数を保ちます。quoteしない展開では空白分割やwildcard展開が起こる場合があります。

command失敗後に停止するか確認します。`set -e` にはconditionalやpipeline内の例外があり、重要commandは明示的にstatus処理します。`pipefail` なしのpipelineは最後のcommand statusだけを返す場合があります。temporary file、cleanup trap、破壊的操作をreviewします。`rm -rf "$DIR"` でも `DIR` が空や誤値なら危険です。

wrapperがPythonやCLIへ渡すdataを追います。test scriptへ環境名、device一覧、credential variableが渡る場合があります。production値が無言で既定値にならないか確認します。Bash層自体がstateを変えるのか、別toolを起動するだけかを見ます。呼び出すfileと引数まで追ってworkflow全体を理解します。

### Modelを使ってNETCONFとRESTCONF結果を解釈する
YANGはdata treeを記述します。containerはchild nodeをまとめ、listはkey付きinstanceを含み、leafは型付き値、leaf-listは複数値を持ちます。moduleとnamespaceがmodelを識別します。親pathとlist keyから値がどのdevice objectに属するか特定します。model revisionとdevice capabilityをpayloadに照合します。

NETCONF messageはRPC操作とdataをXMLでencodeします。`<get>` 応答はfilter対象のstateや設定を含むことがあります。`<rpc-reply>` はprotocol成功時に `<ok/>`、error時に詳細付き `<rpc-error>` を含みます。error type、tag、severity、path、messageを確認します。protocol `<ok/>` は想定サービス動作の稼働を証明しません。

RESTCONFはYANG nodeをHTTP resourceに対応させます。HTTP status、media type、resource path、返却JSON/XML treeを解釈します。204はbodyなしの場合があります。200でも要求subtreeだけを返すことがあります。4xxはdata不正、未対応操作、認可を示す可能性があります。返却model値をdesired stateと比較し、task上必要ならdevice運用stateも調べます。

### 基本的なYANG modelを読む
moduleとnamespaceから始め、top-level containerから対象nodeまで追います。`list` はinstance識別keyを一つ以上持つ場合があります。`leaf` はstring、boolean、enumeration、制約付きintegerなどの型を持ちます。`choice` と `case` は共存する選択肢を制限できます。`config false` は書込可能設定ではなく運用stateを示します。defaultとmandatory statementで省略値の意味が変わります。

出力の全値が編集可能とは限りません。modelはdeviceが算出するstateを記述する場合があります。`config true` nodeでもprivilege、feature license、対応releaseが必要です。model説明と操作referenceを読みます。interface nameをkeyにするlistでは、似たlist entryを変更せずpayload内keyを確認します。

### Unified diffを変更前後の証拠として読む
Unified diffの `---` と `+++` headerは旧版と新版のfileを示します。hunk headerはline範囲を示します。`-` 行は旧版から削除、`+` 行は新版へ追加された内容です。先頭spaceのcontext行は両方にあります。diffが示すのはtext差分であり、全runtime影響とは限りません。

変更値、周辺context、影響fileを確認します。一行のvariable変更で対象groupが広がる場合があります。条件削除で全hostにtaskが動くことがあります。YANG leaf変更でinterface全体policyに影響することもあります。生成fileと空白も確認しますが、意味上の範囲と挙動を優先します。diffが大きい時は一貫した変更に分割し、基準revisionを調べます。

### Code reviewで変更リスクを下げる
Code reviewでは実装が依頼に合うか、project規約に従うか、errorを扱うか、意図しない影響を抑えるか確認します。影響範囲、test方法、失敗検出、資格情報扱い、復旧を質問します。testはreviewを支えますがdiff理解に代わりません。

理由を考えられる小さな変更にします。説明と試験根拠を加えます。CIがgreenだけでapproveしません。CIが実device範囲、controller版、service healthを試していない場合があります。試験不足でも限界を明記した有用な根拠になる場合があります。style指摘とsecurityまたは正確性のblock要件を分け、変更依頼の理由を記録します。

### Sequence diagramをmessage flowとして読む
Sequence diagramはlifelineと上から下への時間順messageで構成されます。矢印が要求やcallを示し、return arrowは応答の場合があります。activation barはparticipant処理中を示します。`alt`、`opt`、`loop` などのcombined fragmentは条件、任意、反復処理を示します。

API flowではcaller、identity provider、controller、device、callback receiverを特定します。token取得、API request、task応答、status poll、最終結果を追います。同期callと非同期継続処理を区別します。error、timeout、retry、webhookの分岐を確認します。202やtask IDで終わり完了検証がない図は不完全です。

| Artifact | 最初の確認 | 次の確認 |
| --- | --- | --- |
| Ansible playbook | どのhost/groupが対象か | effective variable、module、条件、変更状態を追う |
| Bash wrapper | 何がどの順に実行されるか | quote、status処理、副作用、呼出scriptを確認 |
| YANG payload | どのmodel resourceとkeyを対象にするか | 型、model版、device capabilityを検証 |
| NETCONF/RESTCONF応答 | protocolと意図stateの両方が成功したか | error、subtree、運用stateを確認 |
| Unified diff | revision間に何が変わったか | contextから範囲、挙動、secret露出を追う |
| Sequence diagram | 誰が誰へいつcallするか | task完了、分岐、失敗経路を追う |

## 実務での手順
VLAN workflowの承認前にinventoryが承認済みlab deviceを選ぶこと、playbookが意図moduleを使うこと、variable値がchange記録に合うことを確認します。YANG pathは正しいinterface list entryを示します。unified diffに無関係なsite-wide variable変更がないことを見ます。sequence diagramに認証、設定要求、task polling、read-back、error分岐が含まれることを確認します。Bash wrapperはtest失敗時に停止しproduction commandへ進まない必要があります。

:::warning よくある誤り
- Ansible task名だけ読み、inventory範囲とvariable優先順位を無視する。
- すべてのAnsible taskが冪等と思う。
- `set -e` が全Bash失敗経路を扱うと思う。
- `<ok/>` やHTTP 200をdesired operational outcomeの証明とする。
- YANG list keyを普通のleafと混同する。
- diff書式だけreviewして意味的範囲を確認しない。
- test環境とcoverageを確認せずCI成功だけでapproveする。
- task受付でsequence diagramが完了すると考える。
:::

:::exam-lens 試験で確認すること
- 一般的なAnsible playbookとBash workflowの動作を追跡する。
- status、error、YANG構造でNETCONF/RESTCONF応答を解釈する。
- modelのcontainer、list、key、leaf、型、設定stateを特定する。
- Unified diffの追加、削除、contextを読む。
- Code reviewの利点と確認根拠を説明する。
- Sequence diagramのAPI call、response、loop、分岐を追う。
:::

:::predict 変更バンドルは「branch_routers」グループを対象に構成タスクを実行し、その後 REST エンドポイントを呼び出します。統合差分には新しい NTP サーバーが示され、シーケンス図では REST 呼び出しに「verify」と付いています。ログでは play は成功しましたが、REST リクエストは 401 を返しました。レビュー担当者の一人はネットワーク変更が失敗したと言い、もう一人は検証失敗でも構成は適用済みかもしれないと言います。結果を判別するには何を確認しますか？
play の結果と差分は、構成タスクが適用された可能性を示します。一方、401 は後続 API 検証が認可されなかったことを示します。構成モジュールのタスク結果を確認し、認可された方法でデバイスの運用 NTP 状態を読み取ります。検証に成功するまではワークフロー全体を失敗または未完了として扱い、検証用認証情報の適用範囲は構成タスクと分けて修正します。
:::

## まとめ
- Workflow reviewは対象範囲と有効入力から始めます。
- BashとAnsibleのcommand、error、副作用を追います。
- YANG pathと型でAPI要求や応答dataを解釈します。
- Diffはtext差分を示し、運用範囲をreviewする必要があります。
- Sequence interactionを最終状態と失敗処理まで追跡します。
