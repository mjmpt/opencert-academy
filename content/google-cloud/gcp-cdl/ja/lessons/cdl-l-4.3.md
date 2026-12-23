---
id: cdl-l-4.3
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-4.3]
lang: ja
title: "API のビジネス上の価値と Apigee API Management"
summary: "API とは何か、組織が公開型 API を公開し収益化することで新しいビジネスをどう作るか、そして Apigee API Management がセキュリティ、制御、インサイトにおいて何を加えるかを説明します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/apigee/docs/api-platform/get-started/what-apigee
    title: "What is Apigee? (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Apigee", "proxy", "analytics"]
  - url: https://cloud.google.com/apigee/docs/api-platform/monetization/overview
    title: "Apigee monetization overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["monetization"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief メールで届く天気データを有料のAPI製品にする
全国の気象会社は毎朝CSVをテレビ局へメールで送り、予報を販売しています。航空会社、農業系スタートアップ、配送アプリは、自社ソフトウェアでリアルタイムの予報を使いたいと求めています。営業は利用量に応じた課金を望み、セキュリティチームは不正な収集やDoS攻撃を心配しています。開発チームは外部の連携先が内部DBを直接検索することを避けたいと考えています。製品責任者は「予報を安全に使えるAPI製品にし、呼び出しごとに安定した収益を得る」と目標を定めました。
:::

## APIとは何か、なぜデジタル事業の価値を高めるのか

**Application Programming Interface（API）**は、あるソフトウェアが別のソフトウェアへデータを求めたり操作を依頼したりするための安定した契約です。例えば `GET /v1/forecast?lat=40.4&lon=-3.7` に対し、JSON形式で天気情報を返します。APIは利用側を内部実装から**decouple**します。利用者が依存するのはAPI契約なので、提供側は契約を守る限り、データベースを交換したりVMからCloud Runへ処理基盤を移したりしても連携を保てます。契約にはendpoint、method、request parameter、authentication、response schema、errorの扱いを含めます。schemaやstatus codeを明確に説明し、変更時は互換性のあるversion移行を用意します。APIがあるだけでセキュリティや可用性が自動的に保証されるわけではありません。認証、quota、監視も設計します。

APIは社内ITの機能を新たな事業機会に変えます。**API monetization**では、呼び出しごとの課金、段階別subscription、revenue sharing、開発者向け無料tierで収益を得られます。外部開発者が自社アプリへserviceを組み込むと、新しい販売経路が広がります。社内チームもidentity、料金、notification APIを再利用できます。REST APIで旧式mainframeやERPを包めば、大規模な書き換えを避けながらmobile appと連携できます。管理されたAPIは、認証とquotaの下でAI agentのtool callにも使えます。API利用者は社内の**private**、契約先の**partner**、self-serviceで登録する**public**に分けて管理します。

## Apigee API Management: proxyによるセキュリティ、通信制御、開発者portal、収益化

backend serverを外部からの通信に直接さらすと、不正な収集、急な停止、請求漏れにつながります。Google Cloudの**Apigee**は外部からの呼び出しと内部backendの間にmanaged **API proxy**を置くAPI管理基盤です。

| API管理なし | Apigee API Managementあり |
|---|---|
| 外部利用者がbackendへ直接接続 | managed **API proxy**がbackendを保護し、内部実装を隠す |
| 無制限の急増でcore DBを圧迫 | **rate limit、quota、spike arrest**、cacheで抑制 |
| static認証情報を手作業で共有 | **API key、OAuth 2.0**、threat protection、access control |
| support ticketで連携先を登録 | **developer portal**で文書、sandbox、keyをself-service提供 |
| 利用者の傾向やerrorが見えない | **API analytics**で利用量、latency、errorを確認 |
| 表計算による連携先請求 | **monetization**のrate planとusage billing |

Apigeeは**mediationとversioning**も支援します。旧XML responseをJSONへ変換し、`/v1`と`/v2`を並行稼働させることで、既存の連携先に急な変更を強いずに移行できます。

## Apigeeで `forecast-api` 製品を公開する

```text
API Product: forecast-api
  Proxy endpoint:   /v1/forecast -> internal Cloud Run forecast service
  Authentication:   API key (free tier), OAuth 2.0 (pro / enterprise plans)
  Traffic policies:
    Free tier       -> 1,000 calls/day, spike arrest 10 req/sec
    Pro tier        -> 100,000 calls/day
    Premium tier    -> custom SLA + 5-minute response caching at proxy
  Monetization:     automated billing per 1,000 calls above included tier
  Developer portal: interactive OpenAPI docs, sample code, self-service keys
  Analytics:        top partners, p95 latency, error ratios, endpoint demand
```

公開直後、農業系スタートアップは無料sandbox keyを取得し、開発チームへ連絡せずに接続を確認します。無料keyを使うscraperが `/v1/forecast` を毎秒500回呼び出しても、proxyの**spike arrest**で超過分をedgeで抑え、backend DBへ負荷が届かないようにできます。

## APIの収益化モデルと優れた開発者体験を設計する

APIの商用化には開発チームとproduct managementの連携が必要です。**Freemium tier**では小さな無料quotaを用意して試用を促します。**Tiered subscription**では月間call枠、強いSLA、優先supportをまとめます。**Pay-as-you-go / overage metering**では契約枠を超えたcallへ明確に課金し、**revenue sharing**ではmarketplaceや予約partnerと取引収益を分けます。

開発者が使い始めるまでの体験も重要です。Apigee developer portalに、試せるOpenAPI仕様、sandbox、SDK sample、API keyのself-service、稼働状況dashboardを用意します。初回callまでの手間が少なければ、評価中の開発者が本番利用へ進みやすくなります。無料tierで試せる範囲、quota超過時の動き、本番credentialの申請方法も明記します。導入手順を測ればsupport ticketを減らせます。料金、support窓口、service availabilityの説明を契約とportalでそろえます。quota超過やrate limit発動時のresponse codeとretry方法をsampleで示せば、連携先は障害と一時的な制限を見分けられます。

## 人とAI agentの両方が使うAPIを守る

public / partner APIはmobile appだけでなく自動AI agentも利用します。agentに認証情報を渡す場合は個別のidentity、期限、許可scopeを設定し、人間と同じ無制限の権限を与えません。quotaとrate controlは誤動作や過剰な呼び出しを抑えますが、機密dataを返すAPIの認可設計や入力検証の代わりにはなりません。agentが曖昧な推論を受けて短時間にcallを繰り返すこともあります。Apigee proxyで利用者別quota、OAuth 2.0 scope、spike arrest、threat-protection policy、analyticsを適用します。監査logには呼び出し元identityと利用backendを記録します。

## 連携先に影響を与えずversionを管理し、旧版を提供終了する

公開APIの契約は顧客への約束です。`/v1/forecast` のJSON field名やresponseの意味を黙って変更しません。互換性を壊す変更は `/v2/forecast` に置き、Apigee analyticsでv1利用者を確認して、数か月前に移行案内を送ります。live trafficがなくなってから旧versionを停止します。古いclientが残る場合は利用teamへ連絡し、終了日、影響、rollback方法に合意してから提供を終えます。

## API事業を経営管理と事業指標につなげる

四半期のscorecardには、利用中のpartner app数、sandboxで最初のcallに成功するまでの時間、proxyのp95 latencyとerror率、月次API収益を含めます。engineering、sales、securityが同じ指標を確認すれば、内部DBを直接さらさずに、信頼性と収益を伸ばす判断を共有できます。

## APIのセキュリティ審査とpartner管理を行う

本番公開前に5点を確認します。`API key`または`OAuth 2.0`認証、spike arrestとquota、error responseからの内部header除去、structured analytics logging、実際のschemaとdeveloper portal文書の一致です。契約終了時はproxyでAPI keyを失効させます。backend codeに手を加えずにaccessを止め、監査記録と請求を明確にできます。定期的にAPI catalogを見直し、利用の少ないendpointを提供終了します。

:::predict partnerのキャンペーンでAPI呼び出しが通常の10倍に増え、内部inventory DBが停止しそうです。backendをすぐ保護するApigee機能は何ですか？
**Apigee proxyで適用する通信制御（rate limit、quota、spike arrest）**です。response cacheを使えば、同じread requestが内部DBへ届く回数も減らせます。
:::

:::warning 公開APIを使い捨ての連携scriptとして扱わない
内部 DBやversionのないendpointを連携先へ直接公開しません。ApigeeのようなAPI management proxyを配置し、利用者別quota、文書、`/v1`と`/v2`のversion管理を用意します。
:::

:::exam-lens cdl-4.3で問われること
APIによる呼び出し元とbackendの分離、ecosystemとmonetization、AI agentのtool callを説明します。ApigeeのAPI proxy セキュリティ、rate limit / quota / spike arrest、analytics、開発者 portal、versioning / mediation、monetizationを把握します。
:::
