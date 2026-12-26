---
id: ccnaauto-l-3.4
exam: ccna-auto
exam_version: v1.1
lang: ja
objective_ids:
- ccnaauto-3.6
- ccnaauto-3.8
title: IOS XEとNX-OSのmodel-driven interfaceを使う
summary: YANG、NETCONF、RESTCONFとCisco機器APIの違いを理解します。
scenario: An automation team must collect interface state and update a VLAN on IOS XE and NX-OS devices. It needs to decide when to use a controller
  API, NETCONF, RESTCONF, or a platform-specific dynamic interface.
sources:
- url: https://www.cisco.com/c/en/us/td/docs/ios-xml/ios/prog/configuration/1717/b_1717_programmability_cg/m_1717_prog_restconf.html
  title: RESTCONF Protocol, Cisco IOS XE 17.17.x
  checked: 2026-12-23
  expect:
  - restconf protocol
  - yang-defined data
- url: https://developer.cisco.com/docs/cisco-netconf-and-rest-device-management-api-documentation/
  title: Cisco NETCONF and REST Device Management API Documentation
  checked: 2026-12-19
  expect:
  - 'NETCONF: XML'
  - 'RESTCONF: XML/JSON'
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
自動化チームがIOS XEとNX-OS機器のinterface状態を集め、VLANを変更します。controller API、NETCONF、RESTCONF、platform固有のdynamic interfaceから使うものを選びます。
:::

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

:::predict IOS XEルーターは必要なYANGモジュールを通知し、小さなRESTCONF PATCHを受け付けましたが、読み戻すと古いVLAN値のままです。同じスクリプトを使ったNX-OS機器は、そのモジュールを通知せず、未対応リソースエラーを返します。機器ごとに次に行う安全な診断は何ですか？
IOS XEでは、正確な一覧キー、要求データの形式、データストアまたは確定手順、コントローラーの管理範囲を調べ、再試行前に対象リソースを読み戻します。PATCHの受理だけで変更完了とはしません。NX-OSでは未対応のモデルパスを送り続けず、製品と版に対応した接続方法を選びます。たとえば管理元コントローラーか、該当版で利用できる文書化済みNX-API操作を使います。二つの結果は別々の製品証拠として扱います。
:::

```oca-lab
{
  "id": "ccnaauto-3-4-model-capability-branch",
  "type": "branch",
  "title": "異なるデータモデル接続方法の対応状況を判定する",
  "start": "router",
  "nodes": {
    "router": {
      "prompt": "IOS XEルーターは想定したYANGモジュールを通知しています。小規模なRESTCONF PATCHは成功を返しましたが、読み戻すと古いVLAN値です。最初に何を確認すべきですか？",
      "choices": [
        {
          "label": "再試行前に、正確な一覧キーと要求データの形式、データストアまたは確定処理の動作、処理結果、コントローラーの管理範囲を確認します。",
          "next": "switch",
          "verdict": "best",
          "outcome": "受理された要求を正本の状態と照合する",
          "explain": "成功応答だけでは、意図した値になったと確認できません。これらを調べることで、対象の誤り、要求形式の不一致、処理の状態、コントローラーによる再調整を切り分けられます。"
        },
        {
          "label": "VLAN項目を無理に設定するため、推測した要求データで親リソース全体を置き換えます。",
          "verdict": "avoid",
          "outcome": "無関係な設定を上書きするおそれがある",
          "explain": "全体を置き換えると、変更票の対象外の項目を書き換えたり、モデル上の誤った対象を指定したりするおそれがあります。まず正確な仕様を確認します。"
        }
      ]
    },
    "switch": {
      "prompt": "NX-OSスイッチは必要なモジュールを通知せず、未対応リソースエラーを返します。処理をどう進めるべきですか？",
      "choices": [
        {
          "label": "値が返るまで似たRESTCONFパスを試し続け、応答したパスで変更します。",
          "verdict": "avoid",
          "outcome": "パスの推測によって未対応の状態を見えにくくする",
          "explain": "機能情報から、想定したモジュールが利用できないと分かります。パスを推測しても、対応した書き込み仕様を確認したことにはなりません。"
        },
        {
          "label": "その版で文書化された接続方法を選びます。たとえば管理元コントローラーか、適用可能なNX-API操作を使い、その仕様を確認します。",
          "verdict": "best",
          "outcome": "製品の機能情報に基づいて処理方法を選ぶ",
          "explain": "製品と版によって対応状況は異なります。この対象向けに文書化された接続方法を選び、IOS XEでの結果とは分けて扱います。"
        }
      ]
    }
  }
}
```

:::warning よくある誤り
- CLI commandや別deviceのmodelからYANG pathを推測する。
- XMLやJSONをschemaそのものと考える。
- すべてのIOS XE、NX-OS releaseが同じinterfaceやmoduleを使うと思う。
- 大きなresourceを置換するPUTを一fieldの変更に使う。
- NETCONFやRESTCONF成功応答をサービス正常の証拠と見なす。
- controller管理値を直接変更してdriftを起こす。
- 一台で確認する前にfleet全体へeditを適用する。
:::

:::exam-lens 試験で確認すること
- YANG、NETCONF、RESTCONFの役割を説明する。
- modelの階層、key、container、leaf値を読み取る。
- platform対応と範囲に応じcontroller、NETCONF、RESTCONF、NX-API、CLIを選ぶ。
- device capabilityとrelease文書からinterface対応を検証する。
- 状態を読み戻して設定変更を確認する。
:::

### データモデルと通信方式の不一致を診断する

保守時間帯にIOS XEルーター2台とNX-OSスイッチ1台を扱います。両方のルーターからインターフェイス状態を読めますが、スイッチは未対応リソースを返します。最初に「全機器でYANGのパスが誤っている」と考えるのは適切ではありません。ルーターの結果は、その広すぎる結論に反する証拠です。機器ごとに製品、ソフトウェア版、通知された機能、データモデルの版を比べます。ある版で有効なパスが、別の版でも使えるとは限りません。通信方式のエラーと、モデル内に該当項目がない場合も区別します。

書き込み前に、対象ごとの対応接続方法とデータモデルを検出します。NETCONFの機能交換では、サーバーが通知する操作やモジュールを確認できます。RESTCONFのリソース探索と製品文書から、利用可能なパスやデータ形式を確認できます。必要な操作に対してスイッチがNX-APIを公開し、想定したRESTCONFモジュールを持たないなら、文書化されたNX-APIの手順か管理元コントローラーを選びます。値が返るまで推測したYANGパスを変えて試してはいけません。製品の不一致を見えにくくし、変更のレビューも難しくします。

別の事例ではPATCHが成功応答を返したのに、読み戻したVLAN値が変わりません。考えられる原因は、一覧項目のキー違い、別版のモデルにあるフィールドを使った要求、コントローラーによる再調整、受理されたものの確定していない書き込みです。正確な対象パス、応答本文、処理の扱い、設定の管理主体を調べます。候補データストアが関係するなら、文書化された確定手順に従います。設定をコントローラーが管理しているなら、その手順で変更し、展開状態を確認します。プロトコルの成功応答から分かるのは、その操作についてプロトコルが報告した内容までです。

変更範囲をできるだけ小さくします。最初にインターフェイスの情報を読み、無関係な項目を保ったまま対象VLANの末端値を変更し、再度読み取ります。親リソース全体を置き換えると、変更票にない設定を消す可能性があります。変更前後の値を比較し、承認された運用確認でサービスの状態も確かめます。応答本文が空なら、選択したリソースと表現が正しいかを確認します。空の本文だけでは、変更されていないことや設定が存在しないことの証明になりません。

管理機器の記録には、製品、版、管理主体、有効な通信方式、対応モジュールの版、最終検出時刻を保存します。この証拠に基づいて処理方法を選びます。検出情報が古い、または不完全なら、自動書き込みの対象外として、承認された手動確認を依頼します。一部の機器だけを処理した状態を完了に見せず、未対応機器も報告に残します。意味の異なるCLIや別の接続方法へ無言で切り替えるより安全です。

管理境界も安全性と信頼性を左右します。保護された資格情報を使い、適用される箇所ではTLS証明書を検証し、管理接続先へのアクセスを制限して、必要最小限の権限を適用します。慣れていないモデルの動作は、テスト機器か承認済みラボで確認します。復旧手順は、対象プラットフォームがサポートする処理方式に合わせます。

## まとめ
- YANGが構造化設定と状態を定義し、protocolがdataを運びます。
- NETCONFはsession上のXML RPC、RESTCONFはYANG dataをHTTP resourceに対応させます。
- IOS XEとNX-OSの対応はrelease、platform、設定、modelで異なります。
- 所有権が不明なcontrollerとdevice API併用は競合を起こします。
- 対応する最小変更を行い、device状態を検証します。
