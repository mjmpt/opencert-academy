---
id: ccnaauto-l-3.2
exam: ccna-auto
lang: ja
title: "ネットワークとコンピュート管理APIを選ぶ"
summary: "管理対象の所有プラットフォームとAPIワークフローを特定します。"
---
## シナリオ
データセンターの変更依頼には、switch一覧の確認、キャンパスポリシー更新、server profile変更が含まれます。ネットワークコントローラーとcompute管理サービスは異なるリソースモデルを公開します。すべての要求を一つのAPIへ送るスクリプトでは、失敗したり誤った層へ作用したりします。エンジニアは、変更後の状態を所有するプラットフォームを特定します。

## 知っておくこと
### 管理プラットフォームは運用状況を提供する
ネットワーク管理プラットフォームは、インベントリと状態を集め、workflowと管理機器操作のAPIを提供します。Catalyst Centerには統合とネットワーク自動化APIがあります。Cisco Meraki Dashboardはorganization、network、device、監視リソースのAPIを提供します。Cisco SD-WAN管理には制御と設定の専用操作があります。利用できる機能は製品の所有範囲、license、リリース、API版で決まります。

APIは通常、機器へ任意コマンドを送るのではなく、プラットフォームのモデル上で動作します。コントローラーは意図を検証し、複数機器を調整し、タスクを追跡し、正規化した応答を返せます。反復可能なworkflowに有用ですが、API成功応答だけでは全管理機器が期待状態に達した保証になりません。操作の完了条件、task status、機器別結果を確認します。

読取モデルと設定workflowを区別します。インベントリAPIは機器ID、software、到達性、site所属を返すことがあります。設定APIはtemplate、policy object、workflowを要求する場合があります。コントローラーでは「policyを作る」と「policyを展開する」が別操作のこともあります。非同期操作ならtask IDを記録し、展開状態を確認します。objectを変更すれば対象全機器に自動適用されると思い込まないでください。

### ドキュメントからリソースの所有者を探す
利用者の結果から所有者を特定します。キャンパスアクセスpolicyはキャンパスコントローラー、Meraki組織設定はDashboard、edge機器のローカル設定は直接管理またはorchestratorが所有する場合があります。プラットフォーム概要、リソース階層、操作リファレンスを読みます。IDが資格情報と同じorganization、site、tenant、controllerに属するか確認します。

APIまたはOpenAPI仕様から必須パラメーター、権限、ページング、状態値、task動作を調べます。SDKは呼び出しを簡単にしますが、操作範囲とリリース対応をサービスに合わせます。ドキュメントにnetworkやsite resourceとある場合、schemaを確認せず似たdevice fieldで置き換えないでください。IDは一つのサービス内で一意でも製品間で共用できない場合があります。

### Computeプラットフォームはサーバーライフサイクルを扱う
Cisco IntersightはCisco UCSなどの接続インフラを管理するクラウドREST APIを提供します。APIはリソース情報モデルにアクセスし、照会とリソース変更の両方を支援します。JSON over HTTPS、OpenAPI仕様、SDKを提供します。それらの機能で操作を発見しやすくなりますが、正しいリソース種別、region、account、認可を使う必要があります。

Compute管理にはserver inventory、profile、policy、firmware、ライフサイクル操作があります。server profileは物理サーバーに関連づける設定意図を表せます。policyは複数profileから再利用できます。共有policy変更は依頼対象より多くのサーバーへ影響することがあるため、関連付けを確認します。操作がpreview、validation、applyのどれかを調べます。

Compute管理はクラウド型もオンプレミス型もあります。API endpointやidentity方式は展開先やregionで異なる場合があります。別Intersight accountやregionのURL、API keyを流用しないでください。key作成、署名またはtoken形式、要求署名、ローテーション手順を読みます。秘密鍵はパスワードと同様に保護し、ソース管理へ入れません。

### ネットワークとcomputeの調整境界を守る
ネットワークコントローラーはswitchやrouter policyを所有する場合があります。computeプラットフォームはserver identity、profile関連付け、firmware workflowを管理します。仮想化managerがVM配置とvirtual networkを管理する場合もあります。一つの業務変更に複数のAPIが必要でも、権限や非同期状態は独立しています。

前提条件と確認点を決めた順序で横断変更を計画します。たとえばnetwork接続を変える前にserver identityとinterface対応を検証します。最初はラボまたは承認済みの一対象だけに適用します。各システムのtask IDと最終状態を記録します。先のplatformが成功して後のplatformが失敗する場合に備え、復旧または補償処理を設計します。すでに完了した操作を含むworkflow全体を盲目的に再実行しないでください。

変更ticket IDと各platformのresource IDなど、安全な相関値を調整記録に使います。一つの製品の要求IDを別製品で照会できるとは限りません。資格情報や設定全体ではなく、安全なIDと時刻を保管します。どのplatformがどの段階を受け付け、完了したか運用者が追えるようにします。

| 目的 | 該当するプラットフォーム境界 | 確認する結果 |
| --- | --- | --- |
| キャンパス機器とsite所属を探す | ネットワーク管理controller | インベントリと到達状態 |
| network policyまたはtemplateを適用 | ネットワーク設定workflow | task完了と機器展開結果 |
| UCS server profileを読む | computeライフサイクル管理 | profile状態とserver identity |
| 共有firmwareやpolicyを変える | compute管理サービス | 影響profileと最終準拠状態 |
| serverをnetwork segmentへ接続 | 複数platformの調整 | network接続とcompute側状態 |

### APIを運用インターフェイスとして扱う
API呼び出しは単なるCLI置換ではありません。広い影響を持つ変更を開始し、schedulerや通信断後の再試行により重複する場合があります。読取で現状を調べ、依頼状態と比較します。preview、validation、dry-runがあれば使います。書き込み前に対象範囲を確認し、文書化されたrollbackまたは復旧手順を用意します。

大量一覧はページング方式に従います。task応答なら最終状態まで追います。resource更新なら再読込し、依頼対象の具体的フィールドを検証します。依頼値と実測値は分けて記録し、要求された内容と実際の結果を報告します。

## 実務での手順
switch policyとserver profileを更新する依頼では、各platformから該当するswitch IDとserver IDを解決します。範囲、現状、権限を確認します。network変更を文書化されたworkflowで送り、機器への展開完了を待ちます。依存順序があればその後にcompute profileを変更します。どちらかが非同期taskを返したらIDを保存し、適切な間隔でポーリングします。最終失敗を記録したら依存する段階を止めます。

対象を増やす前に、Cisco sandboxまたは指定ラボで同じメソッドを試します。ID、enum値、API版が本番と一致するか調べます。sandboxはclientの動作を検証しますが、本番権限や対象IDの対応までは保証しません。本番範囲には別途承認を設けます。

## よくある誤り
- どちらもREST APIだからとserver profile要求をnetwork controllerへ送る。
- controller objectの更新で機器設定も適用済みと思う。
- 関連する全profileや機器を調べず、共有policyを変更する。
- 製品、組織、regionをまたいでID、資格情報、URLを再利用する。
- 一つのplatformのtask IDを別platformで使う。
- 完了済み段階を確認せず、複数platform workflowを再実行する。
- APIの受付だけで成功と報告し、実状態を検証しない。

## 試験で確認すること
- networkとcomputeの仕事をresource所有Cisco platformに対応させる。
- Catalyst CenterとIntersight APIの役割およびリソースモデルを認識する。
- APIとOpenAPIドキュメントから操作、引数、版、権限を特定する。
- 非同期workflowの完了と機器またはresource状態を検証する。
- 明示的なcheckpointと失敗処理でplatform横断自動化を計画する。

## まとめ
- 管理platformは自らのインベントリとライフサイクルモデルのAPIを公開します。
- network policy、機器展開、server profile、firmwareは別workflowの場合があります。
- Intersightは文書化されたREST APIと情報モデルで接続インフラを管理します。
- 複数platformの変更には範囲を絞ったID、checkpoint、個別の完了確認が必要です。
- 成功を報告する前に実際のresource状態を確認します。
