---
id: ccnaauto-l-3.4
exam: ccna-auto
lang: ja
title: "IOS XEとNX-OSのmodel-driven interfaceを使う"
summary: "YANG、NETCONF、RESTCONFとCisco機器APIの違いを理解します。"
---
## シナリオ
自動化チームがIOS XEとNX-OS機器のinterface状態を集め、VLANを変更します。controller API、NETCONF、RESTCONF、platform固有のdynamic interfaceから使うものを選びます。

## 知っておくこと
### Model-driven programmabilityは構造化data modelを使う
Model-driven programmabilityは、CLI出力の解析ではなくschemaで設定と運用dataを表します。YANGはnode、型、階層、制約、関係を記述するdata modeling言語です。modelは変更可能な設定と読取専用の運用状態を表せます。vendor固有modelと標準modelは共存できます。device releaseと通知されたcapabilityを確認し、対応moduleとrevisionを調べます。

YANG treeからinterface name、description、enabled state、VLAN割当などのleafを探します。pathは階層を表し、型と制約は有効値を定めます。listはinterface名をkeyにできます。leaf-listは値の繰り返しを持てます。containerは関連dataをまとめます。CLI構文からpathを推測しないでください。moduleとtreeまたはschemaを調べます。似たleafでも別moduleなら別の設定objectを表す場合があります。

### NETCONFはsessionでRPC操作を交換する
NETCONFはRPC機構を持つnetwork management protocolです。クライアントは一般にSSHでsessionを作り、XML messageを交換して `get`、`get-config`、`edit-config`、`commit` などの操作を実行します。deviceはcapabilityと対応modelを通知します。これにより、必要な操作やdatastoreが利用可能か判断できます。

`get` は設定と状態を取得し、`get-config` は指定datastoreの設定を取得できます。`edit-config` は対象を選び設定変更を適用します。操作のerror option、既定動作、commit要否を理解します。candidate configurationは適用前の段階的編集を可能にする場合がありますが、対応は実装ごとに異なります。RPC成功応答はprotocol処理の確認であり、サービス動作が意図どおりの証拠ではありません。影響状態を読み戻して検証します。

NETCONF messageはXMLを使うためnamespaceとelement名が重要です。client libraryがencodingを扱っても、model pathとpayloadはserverに一致させます。XML応答をYANG moduleと混同しないでください。YANGがschemaを定め、XMLやJSONはprotocolで使うencodingです。

### RESTCONFはmodel dataをHTTP resourceに対応させる
RESTCONFはYANGでモデル化された設定と運用dataをHTTP interfaceで公開します。GET、POST、PUT、PATCH、DELETEなどを使い、resource pathをmodel nodeへ対応させます。device対応に応じてXMLやJSONで表現できます。RESTCONFはHTTP semanticsを使いますが、data階層と有効fieldはYANGに従います。

GETはresourceを読みます。PUTは通常対象resourceを置換し、PATCHは選択fieldを変更します。POSTはresourceによってlist entryを作成したり、operationを呼び出したりします。DELETEはmodel resourceを削除します。正確な動作、media type、error code、対応操作は実装ごとに異なります。設定変更ではdevice documentまたは生成API仕様のmethodとrequest形式を使います。一つのleafだけ変えるのに親container全体を置換しないでください。

REST pathにmodule名とlist keyが含まれることがあります。必要に応じkey値をURL encodeします。JSON payloadではXML prefixのようなnamespace表現がなくてもmodelのmodule名とfield名が重要です。応答が選択subtreeだけを含む場合があります。空の応答はpathやdatastoreを誤った可能性があり、設定が存在しない証明ではありません。

### IOS XEとNX-OSにはplatform固有interfaceがある
Cisco IOS XEはCiscoがリリースとplatformごとに文書化したmodel-driven interface、NETCONF、RESTCONFなどをサポートします。有効化、認証、証明書、YANG moduleはsoftware版と設定で異なります。Cisco NX-OSはNX-APIなどのprogrammable interfaceや、platformとreleaseに応じた他の自動化方式を提供します。NX-APIはHTTP経由のCLI commandを公開でき、対応環境ならmodel-driven interfaceが構造化dataを交換します。

用途によりdynamic interfaceを選びます。controller APIは複数機器のintentと調整を提供できます。NETCONFやRESTCONFは機器のmodel-based設定を読み書きします。NX-APIはNX-OSのcommand-oriented workflowを支援する場合があります。文書化機能に対応APIがない場合はSSH CLI自動化が残ることがありますが、出力解析とエラー処理が必要です。用途と安全要件に合う対応interfaceを選択します。

展開前にtransport到達性、認証、privilege、model support、release互換性を確認します。capability検査で未対応moduleへの要求を防げます。まず読み取りを試します。書き込みは承認済みの一台で行い、差分を確認後に適用し、状態を読み戻します。candidate configurationやrollback対応があれば文書化されたtransactionに従います。OSごとに同じdefault port、datastore、model revisionを使うと思わないでください。

### Controller APIとdevice APIは範囲が異なる
controllerはsite、policy、workflowなどの上位resourceを公開し、device APIはinterface設定と状態を直接扱う場合があります。controllerは変更調整とインベントリを維持できます。device APIがcontrollerに公開されないmodel dataへ直接アクセスできることもあります。明確な所有設計なしに両方を使うとdriftが起こり、controllerのdesired stateが直接変更を上書きする可能性があります。

変更するpropertyの正本となるsystemを決めます。controller管理機器では、controllerが所有するpropertyに文書化workflowを使います。device APIは所有権が明確で組織プロセスが許可する範囲で使います。直接変更後はcontrollerとdevice stateを照合し、後続自動化が変更を無言で取り消さないようにします。

| Interface | dataと操作モデル | 選定時の確認 |
| --- | --- | --- |
| Controller REST API | platform resource、policy、workflow | controllerが依頼intentを所有するか |
| NETCONF | session上のXML RPC操作 | deviceが必要capabilityとmodelを通知するか |
| RESTCONF | YANG dataに対応したHTTP resource | path、method、media type、modelが対応するか |
| NX-API | 対応NX-OS操作のprogrammable interface | releaseがcommandや構造化出力をサポートするか |
| SSH CLI | command方式のdevice操作 | 対応APIがなく出力検証が可能か |

## 実務での手順
interface一覧取得ではdevice capabilityと利用可能なYANG moduleを確認し、文書化されたinterface listを読みます。応答keyとdevice identityを検証します。VLAN割当を一つ変更するにはmodelのleafとlist keyを特定します。最小限のeditを作成し、前後の値をreviewし、対応protocolで適用して状態を読み戻します。controllerが設定を所有するならcontroller workflowを使い、展開状態を確認します。

IOS XEとNX-OS混在fleetでは、platform、release、管理owner、対応interfaceをinventoryに記録します。hostnameから推測せず、そのデータでhandlerを選びます。各handlerは報告用に結果を正規化しても、診断用の元errorとdevice IDを保持します。capability検査失敗の機器をrollout結果から隠さないでください。

## よくある誤り
- CLI commandや別deviceのmodelからYANG pathを推測する。
- XMLやJSONをschemaそのものと考える。
- すべてのIOS XE、NX-OS releaseが同じinterfaceやmoduleを使うと思う。
- 大きなresourceを置換するPUTを一fieldの変更に使う。
- NETCONFやRESTCONF成功応答をサービス正常の証拠と見なす。
- controller管理値を直接変更してdriftを起こす。
- 一台で確認する前にfleet全体へeditを適用する。

## 試験で確認すること
- YANG、NETCONF、RESTCONFの役割を説明する。
- modelの階層、key、container、leaf値を読み取る。
- platform対応と範囲に応じcontroller、NETCONF、RESTCONF、NX-API、CLIを選ぶ。
- device capabilityとrelease文書からinterface対応を検証する。
- 状態を読み戻して設定変更を確認する。

## まとめ
- YANGが構造化設定と状態を定義し、protocolがdataを運びます。
- NETCONFはsession上のXML RPC、RESTCONFはYANG dataをHTTP resourceに対応させます。
- IOS XEとNX-OSの対応はrelease、platform、設定、modelで異なります。
- 所有権が不明なcontrollerとdevice API併用は競合を起こします。
- 対応する最小変更を行い、device状態を検証します。
