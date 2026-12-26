---
id: ccnaauto-l-4.3
exam: ccna-auto
exam_version: v1.1
lang: ja
objective_ids:
- ccnaauto-4.8
- ccnaauto-4.9
- ccnaauto-4.10
- ccnaauto-4.11
- ccnaauto-4.12
title: アプリケーションと通信経路を保護する
summary: 認証情報の保管方法やWebアプリケーションの保護策を選び、通信経路の各機器の役割を確認します。
scenario: A small Flask service reads device state and accepts approved change requests. Before deployment, the team must protect credentials
  and data, limit web threats, understand the network path, and automate safe local setup with Bash.
sources:
- url: https://developer.cisco.com/docs/security-cloud-control/authentication/
  title: Authentication, Cisco Security Cloud Control API
  checked: 2026-12-19
  expect:
  - API keys, passwords, secrets, and tokens
  - Never share your credentials
- url: https://www.cisco.com/site/us/en/learn/topics/computing/what-is-devops.html
  title: What Is DevOps? Cisco
  checked: 2026-12-19
  expect:
  - CI/CD supports the objective
  - frequent incremental updating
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
小さなFlask serviceは機器状態を読み、承認済み変更要求を受け取ります。展開前に資格情報とdataを保護し、web脅威を制限し、network経路を理解し、安全なlocal setupをBashで自動化します。これらの制御は公開後の最終checkではなく設計と展開に組み込みます。
:::

## 知っておくこと
### secretと機密dataをライフサイクル全体で保護する
Secretにはpassword、API key、access token、秘密鍵、署名材料があります。権限を与える資格情報として扱います。承認済みsecret managerまたは保護された実行時設定へ保管し、アクセスを制限します。開発、試験、本番の資格情報を分けます。統合ごとに作業に必要な権限だけ付与します。漏えい後や規則に従い更新し、統合終了時には失効させます。

secretをソースコード、container image、shell script、設定例へcommitしないでください。環境変数はprocessへ値を渡すのに便利ですが、自動的にsecret storeとなるわけではありません。注入元を保護し、process引数やdebug出力から見えないようにし、logでは秘匿します。URL内のkeyはproxy logやbrowser履歴に漏れる場合があります。Git履歴に入ったら後のcommitから削除しても更新が必要です。

適切に設定した暗号化は転送中と保存中のdataを保護します。API接続では証明書検証付きTLSを使います。保存時はplatform対応の暗号化とaccess controlを使います。暗号化だけで過剰権限や安全でないlogicは修正できません。authorization check、保持規則、偶発的漏えい防止も必要です。workflowに必要なdataだけ収集し、診断出力から個人情報や機密fieldを伏せます。

### application境界のweb脅威を理解する
Cross-site scripting (XSS)は、信頼できない内容を実行scriptとしてページへ含める脆弱性です。出力を利用contextに応じてencodeし、安全でないHTML構築を避け、追加防御にContent Security Policyを使います。一つのcontextで安全な値が別contextで安全とは限らないため、入力検証だけでcontext別output encodingを代替できません。

SQL injectionは、信頼できない入力にdatabase query構造を変更させる攻撃です。parameterized queryまたは安全なdata access layerを使います。username、device ID、filterを連結してSQLを作らないでください。型と許可値を検証し、application database accountの権限を最小限にします。query contextごとに正しい文字列escapeを行うのは困難です。

Cross-site request forgery (CSRF)はbrowserが自動送信するsession資格情報を悪用し、利用者の望まない状態変更要求を送ります。browser sessionではanti-CSRF tokenと `SameSite` など適切なcookie設定を使い、可能な場合はrequest originも確認します。CORSだけをCSRF対策にしないでください。非browser clientの明示Bearer token APIは脅威modelが異なりますが、認証、認可、入力検証は必要です。

安全なerror処理、dependency更新、secretを除いたaccess log、rate制限も重要です。user指定IDを含む状態変更要求ごとに認可を検証します。不透明IDは認可の代わりになりません。公開errorへstack traceや内部host情報を出さないでください。

### 要求経路上のnetwork要素を特定する
Firewallはnetwork zone間またはhost境界の通信policyを適用します。機能に応じてaddress、port、protocol、application、identityで許可または拒否できます。firewallはapplication authorizationの代替ではありません。applicationから依存先と管理endpointへの必要通信だけを許可します。

DNSはnameをaddressなどのrecordへ解決します。誤ったname解決や古い応答は、意図しないendpointへ接続したり接続を失敗させたりします。resolver、search domain、record type、TTL動作、split-horizon DNSを確認します。service nameが正式なinterfaceなら本番addressをsourceへ直書きしません。

Load balancerは複数backendへ要求を分散し、backend healthを確認できます。設定によってTLSを終端するか暗号化のまま通します。health checkが機密endpointを公開せず、session、送信元address、TLS証明書が設計どおりか確認します。load balancerは不健全applicationを修正せず、検出した障害経路を避けるだけです。

Reverse proxyはapplicationの代理で要求を受けbackendへ転送します。TLS終端、routing、要求上限、header処理を提供できます。trusted proxy headerを慎重に設定します。applicationがclient指定forwarding headerを信頼すると送信元情報を偽装される場合があります。proxyだけが接続すべきならapplication listenerをprivateにし、要求sizeとtimeoutを制限します。

### Bashでlocal setupを明示する
Bash scriptでdirectory作成、file確認、環境変数設定、開発tool起動ができます。変数をquoteして空白を含むpathが一つの引数になるようにします。再実行可能なdirectory setupには `mkdir -p` を使います。command exit statusを確認し、必要な失敗時に停止します。破壊的wildcardを避け、再帰削除前に対象pathをquoteします。

環境変数はchild processへ継承されます。commandに必要な値だけ設定し、secretをechoしません。`.env` はversion controlから除外しlocal file権限で保護する場合に限り開発で使えます。本番ではsecret injection systemを使います。`export` なしのshell変数代入は現在shellだけにあり、`export` でchild processに渡ります。

現在working directoryを決めつけず、script自身の場所または明示project rootを使います。変更前に必要commandと設定を検証します。setup commandと本番接続commandを分けます。resource変更scriptならdry-run flagを設け、解決した対象環境を表示して誤指定に気づけるようにします。

### Feedbackと共同所有でDevOpsを実践する
DevOpsは信頼できるserviceを保ちながらfeedbackを速くする開発と運用の実践を組み合わせます。build、test、deploy、monitor、incident学習をteamで担います。自動化は日常手順を反復可能にし、小さな変更と継続feedbackは欠陥発見までの時間を短縮します。Lean実践で仕掛作業を抑え、bottleneckを見えやすくします。

DevOpsは「制御なしにdeploy」という意味ではありません。pipelineには変更リスクに合ったreview、test、security check、承認gateを含められます。release後monitoringでfeedback loopを閉じます。infrastructureとapplication設定をversion管理し、再現可能にします。開発後のhandoffだけにせず、operations feedbackを以降の設計へ反映します。

| 脅威または要素 | 制御または役割 | 確認例 |
| --- | --- | --- |
| API key漏えい | secret manager、scope制限、更新 | Git、image、logにkeyがないか確認 |
| XSS | contextに応じた出力encoding | 攻撃文字列を文字として描画するか試す |
| SQL injection | parameterized query | 入力がquery構造を変えないことを確認 |
| CSRF | request tokenとcookie policy | 有効tokenなしの状態変更を拒否 |
| Firewall | 必要通信だけ許可 | source、destination、port、protocol確認 |
| DNS | service nameを正しく解決 | 期待recordとresolver応答を比較 |
| Load balancer | healthy backendへrouting | health checkとfailoverを試す |
| Reverse proxy | requestを安全に終端または転送 | trusted headerとbackend接続を検証 |

## 実務での手順
local開発用Bash scriptはvirtual environmentを作り、必須設定を確認し、test endpointでserviceを起動します。承認済みlocal secret元から資格情報を読み、表示しません。展開ではreverse proxyがHTTPSを公開し、firewallが必要flowだけ許可し、DNSがservice nameを解決し、load balancerがhealthy instanceへ送ります。applicationはparameterized SQLを使い、render出力をencodeし、browser session書き込みのCSRF tokenを検証します。

teamは変更をreviewし、CIでtestとsecurity checkを行い、小さな変更をdeployしてerror率とlatencyを監視します。health悪化時は文書化rollbackまたはforward-fixを実行します。結果を記録し次のiterationに反映します。これは実際のriskに合った制御を伴うDevOps feedback loopです。

:::warning よくある誤り
- 環境変数を自動的に安全なsecret storageとみなす。
- Git履歴、image、URL、shell出力にsecretを残す。
- string連結でSQLやHTMLを作る。
- CSRF防御にCORSだけを使う。
- firewall filteringとapplication認可を混同する。
- client指定proxy headerを信じるかbackendを直接公開する。
- working directoryを決めつけ、command失敗を無視するBashを書く。
- DevOpsをreview、test、変更管理の削除と解釈する。
:::

:::exam-lens 試験で確認すること
- secretを保護し、dataを適切に暗号化し、保存情報を最小化する。
- XSS、SQL injection、CSRFを区別して対策を選ぶ。
- firewall、DNS、load balancer、reverse proxyの役割を説明する。
- Bashのquote、path、file、directory、環境変数を安全に使う。
- DevOpsのfeedback、自動化、共同所有、段階的deliveryを説明する。
:::

:::predict Python ヘルパーは CSV 行からデバイス名を読み取り、コマンド文字列を組み立てます。テスト行の名前は「edge-west-02」です。スクリプトは期待どおりのコマンドを表示しますが、オプションのサイト欄が空の場合にヘルパーが末尾の 1 文字を削るため、デバイスがコマンドを拒否します。レビュー担当者はデバイス構文の変更を提案しますが、ネットワーク呼び出し前のテスト結果でも名前が切り詰められています。最も有力な診断は何ですか。どこを修正しますか？
証拠から、問題はローカルの入力処理にあります。通信前に表示されたコマンドですでに名前が切り詰められています。デバイス構文は第一候補ではありません。CSV の解析または文字列の切り出しを修正し、オプション欄が空の場合と値を持つ場合のテストケースを追加します。デバイスに接続する前に、生成コマンドに完全なホスト名が含まれることをアサートします。
:::

## まとめ
- 資格情報はscopeを絞って保護、更新し、code、image、logから除きます。
- 出力をencodeし、DB queryをparameterizeし、browser状態変更をCSRFから守ります。
- Network要素は名前解決、filter、routing、proxyの異なる役割を持ちます。
- Bash setupは明示的に書き、quoteし、安全に再実行できるようにします。
- DevOpsは自動化とtest、運用feedback、適切な制御を組み合わせます。
