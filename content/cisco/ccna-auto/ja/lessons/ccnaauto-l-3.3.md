---
id: ccnaauto-l-3.3
exam: ccna-auto
exam_version: v1.1
lang: ja
objective_ids:
- ccnaauto-3.4
- ccnaauto-3.5
title: コラボレーションとセキュリティplatformを自動化する
summary: WebexやCisco Security APIを安全に使い、通知と現在状態を区別します。
scenario: A service workflow creates a Webex space for a change and checks security events before implementation. The engineer must use the right
  platform API, separate user-facing collaboration actions from security policy, and handle asynchronous event delivery safely.
sources:
- url: https://developer.cisco.com/docs/webex-meetings/xml-to-rest-migration-guide/
  title: Webex Meetings XML to REST Migration Guide
  checked: 2026-12-19
  expect:
  - Webex REST APIs
  - access token
- url: https://developer.cisco.com/docs/security-cloud-control/
  title: Cisco Security Cloud Control API
  checked: 2026-12-19
  expect:
  - single integrated interface
  - standard HTTP methods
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
予定されたnetwork変更の前に、自動化jobがWebex spaceを作り、変更概要を掲載し、実装前にsecurity eventを確認します。別のsecurity workflowがpolicyまたはincident状態を参照する場合もあります。異なるCisco platformとデータを扱うため、必要な権限だけを取得し、collaboration情報、telemetry、security判断を混ぜない設計が必要です。
:::

## 知っておくこと
### コラボレーションAPIは会話と利用者のworkflowを支援する
Cisco Webex APIはpeople、space、membership、message、meeting、deviceなどのresourceを扱います。変更調整scriptはspace作成、参加者追加、message投稿、meeting取得ができます。APIリファレンスでresource path、method、必須項目、authorization scope、rate制限を確認します。UIがSpaceと呼んでも、一部API pathでは “Room” が残ります。画面名へ置き換えず文書化パスを使います。

呼び出し側に合う認証モデルを選びます。user integrationは認可済み利用者の委任アクセスで動作します。botは専用のアプリケーションidentityとして、所属やcontent制約の下で動作します。administrator integrationは広い範囲にアクセスできるため、scopeを慎重に制御します。本番jobに個人開発tokenを使わないでください。操作に必要な最小scopeを選び、どのuserまたはbotが実行主体として表示されるか把握します。

Collaboration APIではresource作成とmember追加、content投稿が別操作の場合があります。space作成応答のIDを後続操作に使うことがあります。必要なIDだけ保存し、access tokenをmessageやログへ複製しません。投稿前に宛先、受信者、情報区分を確認します。要求は技術的に正しくても、自動化の誤りで変更詳細を誤った利用者へ漏らす可能性があります。

### Security platformはpolicy、event、調査情報を提供する
Cisco Security Cloud Controlは対応security製品とpolicyを管理できます。Secure Firewall APIはfirewall resourceを操作します。Cisco XDRなどのsecurity serviceはeventやincident workflowを公開します。ThousandEyesは到達性とサービス状態の判断に使えるnetwork/application測定情報を提供します。これらのplatformは共通のschemaや権限モデルを使うわけではありません。

作業がtelemetry読取、policy変更、asset管理、incident対応のどれか特定します。event recordは調査の証拠であり、必ずしも完全な根本原因分析ではありません。monitoring testは設定済みagent、対象、間隔、test種別に従って測定します。security policy変更は広い通信に影響することがあります。製品ごとの正確なAPI操作を使い、書込み前に対象範囲を検証します。

platformのAPI indexと認証ガイドを読みます。必要なrole、token、organization、対応操作、ページング、rate制限、エラー形式を確認します。monitoring dataを読める資格情報でもfirewall変更が許可されるとは限りません。別操作のAPIを成功させるためにintegration roleを広げないでください。必要な狭い権限を申請し、承認を記録します。

### event通知を合図として扱い、状態を確認する
Collaborationやsecurity serviceはwebhookまたはevent subscriptionで通知を送ることがあります。受信側はprovider署名またはsecret方式を検証し、event typeを確認し、不正入力を拒否します。APIが迅速な応答を求める場合は速やかにacknowledgeし、時間のかかる処理はqueueに入れます。network checkや複数API呼び出し中にcallback接続を保持しないでください。

eventは重複、遅延、順序逆転して届く場合があります。製品が定義するevent IDやresourceとtimestampの組み合わせで重複排除します。webhookはmessage、membership、alert、incidentの変化を示しても、完全な現在状態が含まれるとは限りません。必要なら現在のobjectを取得します。古いeventで新しい観測を上書きしないでください。通知漏れに備えて定期的な再照合を設けます。

同じaccountを使うアプリケーション間でrate制限が共有される場合があります。messageやsecurity queryの急増が他の統合へ影響します。応答headerとAPIの送信間隔指示を守ります。429ではretry指示に従い、回数制限のあるbackoffを使います。複数accountへの分割は製品の推奨と組織規則の両方が許す場合だけ行います。未承認のidentity作成で制限を回避してはいけません。

### 複数platform情報を慎重に関連付ける
変更記録はticket ID、Webex space ID、monitoring test ID、security incident IDを関連付けられます。各値は異なるシステムに属します。platformの文脈を保持し、数値IDが全体で一意と思い込まないでください。関連付け記録には、どのplatformがIDを発行したか、観測時刻、現在状態か履歴eventかを記載します。

変更前のmonitoring値をbaselineとして取得できます。変更中は進捗をcollaboration messageで知らせます。変更後は同じtestを問い合わせ、結果を比較します。window中にsecurity eventが来ても、明示承認なしにalertを止めるためpolicyを自動的に緩めないでください。rolloutを停止する結果、警告にする結果、参考情報の結果を定義します。

workflowに必要なデータだけを使います。messageには個人情報や機密情報が含まれる場合があります。monitoringやsecurity eventにaddress、username、topologyが含まれることもあります。組織の保持とアクセス規則を適用し、secretを伏せ、payload複製を最小限にします。message本文やincident根拠を含むログはstatus codeより機密度が高いことがあります。

| 作業 | platform data | 安全な自動化パターン |
| --- | --- | --- |
| 変更を調整する | Webex space、membership、message | 宛先確認、scope付きtoken、resource ID記録 |
| サービス状態を確認 | ThousandEyes testと結果 | 設定済み測定を読み、制限を守る |
| security状態を調べる | policyまたはincident resource | 最小権限とincident文脈を保つ |
| eventへ応答 | webhookまたはsubscription | 送信元を検証し、重複排除して現在状態を取得 |
| 結果を関連付ける | 複数serviceのIDと時刻 | platform名を維持し、データ複製を抑える |

## 実務での手順
変更通知では、まず記録システムから承認済み概要を取得します。対象Webex spaceとmembershipを確認します。管理されたticketへのlinkとサニタイズ済み概要だけを投稿します。次に文書化されたmonitoring testを照会し、時刻と結果を保存します。window中にsecurity incidentが来たらIDを記録し、規則に従って審査へ回します。時刻が近いだけで変更がeventを発生させたと判断しません。

開発ではsandboxまたはtest tenant資格情報を使います。権限拒否、webhook重複、不正payload、rate制限応答を試します。ログにtoken、機密message、security contentがないことを確認します。自動化提案のpolicy変更は、承認済みworkflowが自動実行を明示していない限り、運用者による承認を必要とします。

:::predict Webexスペースは作成され、実施通知も投稿されました。その後のセキュリティイベント照会はタイムアウトしましたが、コラボレーション操作が成功したため、処理全体を「準備完了」としています。何を記録し、何を未解決のままにしますか？
Webex操作はリソースIDと要求IDを添えて完了と記録し、セキュリティ照会はタイムアウト後の結果不明として記録します。イベントを審査済みと主張せず、変更票を準備完了にしません。文書化された照会方法でセキュリティプラットフォームの正本状態を確認してから、処理を進めてよいか判断します。
:::

:::warning よくある誤り
- 本番Webex統合に個人開発tokenを使う。
- Webex、ThousandEyes、security製品が共通の権限方式を使うと思う。
- 宛先を確認せず機密変更情報をspaceへ投稿する。
- webhook通知が現在resource全体を表すと思い込む。
- sourceと文脈を確認せずsecurity eventに基づいて処理する。
- 同一accountを使う他アプリとの共有rate制限を無視する。
- timestamp相関を変更とalert間の因果関係と見なす。
:::

:::exam-lens 試験で確認すること
- Collaborationとsecurity workflowを適切なCisco platform APIに対応させる。
- resource ID、認可、範囲、応答検証要件を特定する。
- event通知と現在状態の取得を区別する。
- 安全なwebhook処理、重複排除、rate制限対応を適用する。
- IDや権限を共用可能と考えず、platform間の観測を関連付ける。
:::

### コラボレーション処理とセキュリティ状態を分ける

変更調整担当者は、自動化ジョブにWebexのスペース作成、実施通知の投稿、セキュリティイベントの確認を依頼しました。最初の案では、一つのトークンと一つの汎用的な「成功」フラグで三つの操作を扱っています。この設計では重要な違いが見えません。Webex APIの応答はコラボレーション用リソースの操作を示しますが、セキュリティプラットフォームには独自の認証、リソースモデル、権限があります。メッセージを投稿できても、セキュリティイベントを審査したことや、方針上の判断を下したことにはなりません。

処理を明確な段階に分けます。承認済み変更IDと参加者一覧を確認し、文書化されたWebex操作でスペースを作成するか既存のものを特定します。返された識別子を保存してから、参加者に必要な運用情報だけを含むメッセージを投稿します。別の段階で、文書化された絞り込み条件と権限を使い、セキュリティプラットフォームから対象イベントを照会します。イベントIDと状態が返されたら両方を保持します。APIが返したからといって、機密性の高いイベント情報を広く共有されるスペースへコピーしません。

通知が見つからないとき、スペース作成の失敗が一つの可能性です。そう結論づける前に、応答状態と返されたスペースIDを確認します。作成が成功して投稿でエラーになったなら、失敗箇所はメッセージ操作です。403は権限または範囲、429は要求回数制限を示唆します。タイムアウトでは結果を確定できません。タイムアウト後に投稿を再試行する前に、安全な検索がAPIで可能ならスペースまたは投稿履歴を調べます。できなければ、承認済みの相関IDを使うか、結果不明として担当者へ引き継ぎます。

イベント配信には別の証拠上の課題があります。Webhookは遅延したり重複したりするため、同じイベントを二度受け取っても、対処や告知を重複させてはいけません。文書化された方法で送信元を検証し、識別子を記録し、重複しても同じ結果になる処理にします。本文が通知だけなら、処理を始める前にセキュリティプラットフォームから現在のイベント状態を取得します。配信後に状態が変わっていることがあり、イベントの発生順とシステムが処理する順が異なることもあります。

監査記録は必要な範囲に絞ります。サービス、操作、対象ID、要求ID、応答状態、時刻を保存します。アクセストークンを伏せ、必要性が定義されていない個人情報やセキュリティ情報を保持しません。セキュリティ照会に失敗しても、変更手順が部分状態を許すなら、コラボレーション用スペースだけを作成することはできます。ただし確認未完了と明記し、解除済みと受け取られるメッセージを防ぎます。これは通信結果ではなく、処理方針として決めることです。

## まとめ
- Webex APIはcollaboration resourceを管理し、securityとmonitoringは別のデータと操作を提供します。
- platform固有のドキュメント、identity方式、最小権限scopeを使います。
- event通知を検証し、必要なら現在状態を取得します。
- messageやsecurity根拠をログと投稿で保護します。
- 複数platformの関連付けではplatform文脈を保って慎重に解釈します。
