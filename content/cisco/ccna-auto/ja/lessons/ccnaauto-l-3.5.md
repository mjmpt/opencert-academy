---
id: ccnaauto-l-3.5
exam: ccna-auto
exam_version: v1.1
lang: ja
objective_ids:
- ccnaauto-3.9
title: Cisco APIの仕様に沿って処理を実装する
summary: 複数のプラットフォームでAPIの仕様を確認し、処理の一部が失敗した場合の対応を設計します。
scenario: A change workflow must check a Catalyst Center device, read a Meraki network value, and post a Webex update. The engineer needs one
  maintainable program while respecting the separate APIs, identities, schemas, and failure modes.
sources:
- url: https://developer.cisco.com/docs/catalyst-center/quickstart/
  title: Quickstart, Cisco Catalyst Center SDK
  checked: 2026-12-19
  expect:
  - API operations using simple terms aligned with the API docs
  - CatalystCenterAPI
- url: https://raw.githubusercontent.com/meraki/openapi/fb8015cc0f90d2c687af9ff0a7b2d13a672a4db6/openapi/spec3.json
  title: Meraki Dashboard API v1.77.0 OpenAPI specification
  checked: 2026-12-23
  expect:
  - /organizations/{organizationId}/devices
  - getOrganizationDevices
- url: https://documentation.meraki.com/Platform_Management/Dashboard_Administration/Operate_and_Maintain/How-Tos/How_to_Use_the_Cisco_Meraki_Dashboard_API
  title: How to use the Cisco Meraki Dashboard API
  checked: 2026-12-23
  expect:
  - 'Authorization: Bearer'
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
保守workflowはCatalyst Centerの機器を確認し、Meraki network値を読み、Webexへ更新を投稿します。保守可能な一つのprogramにまとめながら、API、identity、schema、失敗方式の違いを守ります。
:::

## 知っておくこと
### 明示的な操作計画から始める
コーディング前に順序を書き出します。変更記録を特定し、対象機器を検証し、必要状態を読み、承認済み変更を行い、完了を確認して結果を報告します。各段階についてplatform、操作、resource ID、必要権限、期待応答、失敗時動作を記録します。似た別製品のendpointを誤用するscriptを防げます。

すべての操作を最新APIリファレンスで確認します。API版、method、path、parameter、要求schema、応答field、status code、ページングを確認します。SDKがあれば文書化操作を対応methodに結び、package対応版を検証します。異なるreleaseの生成methodとpayload例を混ぜないでください。SDK未対応なら直接HTTP callを小さく保ち、契約を明記してreviewします。

### clientを分けて一貫させる
Cisco platformごとにbase URL、API版、資格情報、header、response wrapperが異なる場合があります。serviceごとにclientまたはfunctionを設けます。platform固有処理をその境界内に置き、orchestratorへ正規化した結果を返します。MerakiとCatalyst Centerのdevice recordにhostnameがあっても、IDやfieldは異なります。出典IDを保持し、同じ値として扱いません。

設定を明示します。資格情報は保護された実行時secretから取得します。service間で誤用される可能性がある汎用token変数を避けます。各clientに時間上限、証明書検証、安全な要求loggingを設定します。認証やheaderが異なるならsessionやSDK objectを分けます。HTTPを使うからといってWebex tokenをMeraki要求へ付けないでください。

### service境界で入力と出力を検証する
要求前にorganization、network、device、change ticketが対象環境と一致するか確認します。user入力を検証せずAPI pathやpolicy名に直接使いません。APIがIDを要求する場合、表示名ではなくplatformの安定IDを使います。

応答後にHTTP結果、次にAPI schemaを確認します。200でも空配列やwrapperを返すことがあります。必須fieldとページングを検証します。書き込み応答が最終状態でなくtaskを示す場合はdeadline内で完了まで照会します。API callが失敗したら、明示された安全なfallbackがない限り後続依存処理を停止します。

`completed`、`rejected`、`pending`、`unknown` のような状態を正規化しつつ、診断用にplatformのstatusも保持します。例外を空の成功objectへ変換しないでください。失敗serviceと段階、安全な要求IDを報告します。結果内の機器設定や個人情報を保護します。

### 依存関係と部分失敗を設計する
複数platform作業は一つのtransactionではありません。Catalyst Center taskが完了してもWebex通知が失敗することがあります。Catalyst Center書き込み拒否前にMeraki読取が成功する場合もあります。段階ごとに状態を管理します。再開時は過去の状態を調べ、完了済み操作の重複を避けます。APIが対応していれば冪等性keyやtask IDを保存します。

依存関係で順序を決めます。通常、読取確認は書き込み前です。外部通知は受付後ではなく検証済み完了後に行います。一つのplatform変更後に別段階が失敗したら、失敗段階だけ再試行するか、完了変更を補償するか、運用者判断で止めるかを決めます。承認計画なしに別platform操作を自動rollbackしません。

並行処理数に上限を設け、rate制限を守ります。fan-out要求を増やし過ぎるとcontrollerやaccount quotaを圧迫します。対象別エラー報告を維持したまま、効率が上がる場合はplatformごとに処理をまとめます。件数が多い場合や応答時間にばらつきがある場合はqueueを使います。

### 本番に頼らず契約を試験する
unit testではHTTP transportまたはSDK clientを置き換えて制御応答を返せます。method、resource path、header、query値、payload、401、403、404、429、5xx、timeout、不正JSON、task failureを検証します。ログにsecretがないこともassertします。空結果と複数ページを試し、完全なinventory成功と取り違えないようにします。

統合試験は専用資格情報と破棄可能resourceを使ったCisco sandboxまたは承認済みtest organizationで実行します。cleanupを含めます。版ごとの応答shapeを検証します。sandboxは本番と同一ではないため、本番preflightでbase URL、organization、変更承認、対象一覧を確認してから書き込みます。

dry-runは書き込みなしで解決resourceと意図した操作を示します。確認した内容と省略した内容を正確に表示します。ローカル入力検証に成功しただけで変更成功と主張してはいけません。実行ではoperator/job identity、承認済みchange ID、対象ID、各段階結果、時刻を簡潔な監査記録に出します。

| 設計項目 | 実装方法 | 理由 |
| --- | --- | --- |
| API対応 | platform操作ごとにreferenceに基づくfunction | 製品契約を明示する |
| 資格情報 | service別の実行時secret | service間の誤用を防ぐ |
| 結果 | schemaを検証後に状態を正規化 | errorを隠さず安定した判断ができる |
| 長時間処理 | task IDを最終状態まで追跡 | 受付と完了を分ける |
| 復旧 | 段階ごとに結果を保存し再開前に確認 | 部分失敗後の重複書き込みを防ぐ |
| 検証 | unit testとsandbox統合試験 | 本番影響なく契約を試す |

## 実務での手順
まずCatalyst Centerで承認済み対象を解決し、到達性を確認します。続いてMerakiの文書化されたorganizationとdevice IDで必要resourceを読みます。両方の前提条件が通れば、対象設定を所有するplatformから承認済み変更を送ります。task最終状態を待ち、変更値を読み戻し、その後で変更IDと結果を含むWebex messageを投稿します。

書き込み成功後にWebexが429を返してもnetwork変更は完了済みです。通知だけを上限付きbackoffで再試行し、最終的に運用者へ通知失敗を示します。network書き込みを繰り返しません。controller処理中のtimeoutでは、再送前にtaskや現在resourceを照会します。これはreport再試行と結果不明な状態変更の再試行の違いです。

:::predict 処理記録には、完了したCatalyst Center処理、Merakiの一ページ目と次ページのカーソル、二ページ目で受けたHTTP 429、Webex投稿で受けたHTTP 429があります。実行結果は「全システム失敗」となり、すべての段階を再試行しています。復旧記録と再試行計画には何を記載しますか？
Catalyst Center処理は完了と記録し、状態確認なしには再送しません。カーソルがあるためMeraki一覧は部分取得とし、依存する書き込みの前に、文書化された回数制限の範囲で二ページ目を再試行します。Webex通知だけを上限付きの待機を挟んで再試行します。一覧取得の依存関係と必要な通知状態が解決するまでは、処理全体を未完了とします。
:::

:::warning よくある誤り
- 他platformのbase URL、token、resource IDを流用する。
- 現在のschemaと権限を確認せずendpoint名だけで実装する。
- method returnや202を設定完了とする。
- timeoutやAPI errorを空配列または成功値に変換する。
- 部分失敗の完了段階を調べず、全段階を再実行する。
- 変更完了前に未検証通知を送る。
- 本番資格情報や未管理対象で書き込みを試す。
:::

:::exam-lens 試験で確認すること
- Cisco API文書からnetworkとWebex taskのコードを作る。
- 製品固有認証、resource、応答検証を分離する。
- 対応SDKを使い、未対応操作には文書化されたHTTPを使う。
- 長時間task、ページング、rate制限、部分失敗を処理する。
- 出力を検証し、ログとmessage内の資格情報を保護する。
:::

### 複数サービスの処理をまたいで証拠を保つ

定期変更の処理では、Catalyst Centerから機器を読み、Meraki Dashboardから組織内の機器一覧を取得し、変更を送信して、Webexに更新を投稿します。最後の通知が受理されたため、実行記録は「成功」となっています。しかし、通知が届いていてもネットワーク処理が失敗したり、一覧取得が未完了だったりする可能性があります。信頼できる報告には段階ごとの証拠を残し、全体状態は必須の依存関係から導きます。

サービス操作ごとに結果記録を定義します。サービス名、操作、対象識別子、要求または処理ID、状態、時刻、安全に検証したフィールドの要約を含めます。機器名が同じでも、プラットフォームごとのIDは分けて保持します。機器名は変更されたり、複数組織で重複したり、異なる形式で返ったりします。各サービスが必要とする識別子で対象を解決し、対応づけの根拠も残します。

Catalyst Centerの処理が完了した一方で、Merakiの一覧取得が二ページ目でHTTP 429になったとします。Merakiの一覧全体が利用できないという説明も考えられますが、一ページ目を全件だと誤認した可能性もあります。応答のカーソルが続きの記録を示し、要求回数制限で取得が中断したことが証拠から分かります。一覧は部分取得と記録し、APIの回数制限指針に従って上限を設けて再試行します。完全な一覧を前提とする書き込みは止めます。変更状態から追加処理が必要と分からない限り、完了済みのCatalyst Center処理は再開しません。

次に、ネットワーク側の処理がすべて完了した後、Webexが429を返したとします。これは通知の配信失敗であり、ネットワーク変更の失敗ではありません。上限を設けた待機を挟み、通知だけを再試行します。処理全体を再開するときは、保存した各段階の結果を読み、書き込みを繰り返す前に処理状態を確認します。書き込み後のタイムアウトは結果不明ですが、通知の429は再試行範囲を判断しやすい状態です。両方を同じ失敗として扱うと、変更を重複させたり、重要な通知を欠落させたりします。

サービスごとにクライアントと資格情報の範囲を分けます。Catalyst Center、Meraki Dashboard、Webexには、それぞれ別の接続先、権限、ヘッダー、データ形式、サービス制限があります。共通の制御プログラムで連携しても、認証の前提は統合しません。時間制限を設定し、証明書を検証します。例外やログから秘密情報を伏せます。形式を正規化する前に応答の構造を検証します。空の一覧、不正なオブジェクト、アクセスエラーは別々の状態として実行報告に残します。

本番で使う前に、各操作を制御された応答と承認済みの検証環境またはテスト組織で試します。ページ分割、不正なJSON、401、403、429、サーバーエラー、タイムアウト、非同期処理の失敗を確認します。事前確認では、解決済みの対象と予定操作を示し、未実施の遠隔確認も明記します。ローカル検証を通っただけで、変更が成功すると主張してはいけません。最終報告は簡潔かつ正確にし、完了事項、保留事項、根拠となる要求IDを示します。

## まとめ
- 複数platform workflowは独立したAPI契約の連続です。
- client、資格情報、ID、schemaを各serviceに限定します。
- 各境界で要求入力と応答構造を検証します。
- 段階結果を保存し、結果不明な書き込みを再試行する前に状態を確認します。
- 分離環境で試験し、完了確認後にだけ通知します。
