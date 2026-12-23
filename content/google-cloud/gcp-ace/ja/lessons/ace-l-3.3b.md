---
id: ace-l-3.3b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.3]
lang: ja
title: "DNS とロード バランサーの運用"
summary: "ロード バランサーと DNS の運用として、バックエンドの変更、ヘルス チェックの調整、証明書、Cloud CDN、ロギング、一般的な障害対応を学びます。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/load-balancing/docs/health-checks
    title: "Health checks overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["health check"]
  - url: https://cloud.google.com/dns/docs/overview
    title: "Cloud DNS overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["cloud dns"]
  - url: https://cloud.google.com/load-balancing/docs/load-balancing-overview
    title: "Cloud Load Balancing overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["load balancer"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 運用シナリオ
金曜日のリリース後、顧客がショップで断続的な 502 エラーを目にしています。ロード バランサーでは 1 つのバックエンド グループが異常と表示され、証明書はまもなく期限切れになり、さらにマーケティング チームがサイトを新しい IP に移行したにもかかわらず、一部のユーザーがまだ古い IP にアクセスしていると訴えています。ロード バランサーの状態を読み取り、原因を修正し、ダウンタイムなしで DNS の変更を処理する必要があります。
:::

## Cloud DNS とロードバランサの運用

### ロード バランサーの健全性の確認

各バックエンド サービスは、正常なバックエンドの数を表示します。プローブが**異常しきい値**を超えて失敗するとバックエンドは **unhealthy (異常)** とマークされ、十分な回数の成功が続くと再び正常に戻ります。ヘルス チェックで調整できる設定は次のとおりです。

| 設定 | 意味 |
|---|---|
| チェック間隔 (Check interval) | 各プローバーからのプローブ間の時間 |
| タイムアウト (Timeout) | 応答を待つ時間 |
| 正常しきい値 (Healthy threshold) | 正常とマークされるまでの連続成功回数 |
| 異常しきい値 (Unhealthy threshold) | 異常とマークされるまでの連続失敗回数 |
| ポートとリクエスト パス | プローブ対象。理想的には実際の readiness エンドポイント |

プローブはファイアウォールで許可が必要な Google の IP 範囲から送信されます。**すべて**のバックエンドが異常な場合、グローバル外部 Application Load Balancer は 502 または 503 を返します。1 つのゾーンのみが異常な場合は、キャパシティ設定に従ってトラフィックが正常なバックエンドに移行します。

**接続ドレイン (Connection draining)** (バックエンド サービス上の設定) は、削除されたバックエンドや異常になったバックエンドに対し、処理中のリクエストを完了するまでの時間 (秒数指定) を与えます。これによりローリング アップデート中のエラーを防げます。

### バックエンドとキャパシティの動作

バックエンドには**バランシング モード** (使用率、レート、または接続数) と**キャパシティ**があります。トラフィックは空きキャパシティのある最も近いリージョンへ送信され、その後他のリージョンへ溢れます。**セッション アフィニティ**は、アプリケーションが必要とする場合にクライアントを同じバックエンドに維持しますが、負荷が偏るデメリットがあります。バックエンド サービスの**タイムアウト**はロード バランサーが応答を待つ時間を制御し、長時間のアップロードやレポートにはより大きな値が必要になる場合があります。

### 証明書

**Google マネージド証明書**は、ロード バランサーを指すドメインに対して自動的に発行および更新され、DNS が正しく設定されてから有効になるまでに少し時間がかかります。**セルフマネージド証明書**では、有効期限前に新しいファイルをアップロードする必要があります。多数の証明書やワイルドカード証明書を管理するには **Certificate Manager** を使用します。Monitoring で有効期限までの残日数にアラートを設定できます。

### Cloud CDN と Cloud Armor

**Cloud CDN** は、キャッシュ モードとヘッダーに従って、バックエンド サービスまたはバケットのコンテンツを Google のエッジ ロケーションにキャッシュします。**Cloud Armor** は、WAF や DDoS ルール、レート制限、地域ルールをエッジで適用します。どちらもバックエンド サービス単位で有効にします。

### DNS の運用

Cloud DNS では、**マネージド ゾーン**内の**レコード セット**を編集します。**TTL** (Time to Live) は、リゾルバーが回答をキャッシュする時間を制御します。変更を計画するときは、変更の 1 日前に TTL を 60 秒に下げ、レコードを切り替え、後で TTL を元に戻します。**ルーティング ポリシー**を使うと回答の重み付けや位置情報ベースのルーティングができ、フェイルオーバー ポリシーではヘルス チェック失敗時にバックアップへ向けられます。変更は**トランザクション**で適用されるため、複数のレコードをまとめて変更できます。

## ヘルスチェック、証明書、ルートを確認する

どのバックエンドが異常なのか、その理由を確認します。

```bash
gcloud compute backend-services get-health web-be --global
gcloud compute health-checks describe web-hc
gcloud compute firewall-rules list --filter="allowed.ports:8080" --format="table(name,sourceRanges.list(),targetTags.list())"
```

出力で 1 つの MIG 内のすべてのインスタンスが `UNHEALTHY` になっている場合、プローブ パスと新しいリリースが提供するパスを比較します。新しいリリースで `/healthz` が `/health` に変更されたのであれば説明がつきます。ヘルス チェックまたはアプリケーションを修正し、復旧を確認します。

```bash
gcloud compute health-checks update http web-hc --request-path=/health --unhealthy-threshold=3 --timeout=5s
gcloud compute backend-services update web-be --global --connection-draining-timeout=60
```

証明書のステータスとドメイン検証を確認します。

```bash
gcloud compute ssl-certificates describe web-cert --global --format="value(managed.status,managed.domainStatus)"
```

ステータスが長期間 `PROVISIONING` のままである場合、通常は DNS レコードがまだロード バランサーの IP を指していません。DNS を修正して待ちます。

ユーザーへの影響を最小限に抑えながらサイトを新しい IP に移行します。TTL を下げ、1 つのトランザクションでレコードを変更し、確認します。

```bash
gcloud dns record-sets update shop.retail.example. --zone=retail-zone --type=A --ttl=60 --rrdatas=203.0.113.20
gcloud dns record-sets list --zone=retail-zone --name=shop.retail.example.
dig +short shop.retail.example @ns-cloud-a1.googledomains.com
```

すべての場所で古い TTL の有効期限が切れるまで古い IP でもトラフィックを処理し続けます。古い TTL が切れるまでは古いアドレスに到達するユーザーがいるためです。バックエンド サービスでリクエスト ログを有効にし、リクエストごとのレスポンス コードとレイテンシを確認できるようにします。

```bash
gcloud compute backend-services update web-be --global --enable-logging --logging-sample-rate=0.5
```

502 エラーについてログをクエリします。

```bash
gcloud logging read 'resource.type="http_load_balancer" AND httpRequest.status=502' --limit=10 --format="value(timestamp,jsonPayload.statusDetails)"
```

`statusDetails` フィールドには `backend_connection_closed_before_data_sent_to_client` や `failed_to_connect_to_backend` などの理由が示され、アプリケーションのクラッシュとファイアウォールの問題を切り分けられます。

### 典型的な症状

| 症状 | 考えられる原因 | 修正方法 |
|---|---|---|
| すべてのバックエンドが異常な 502 | ヘルス チェックの失敗、またはファイアウォールによるプローブのブロック | パス、ポート、ファイアウォール範囲を確認します |
| アイドル期間後の 502 | バックエンドが LB より早く keep-alive を閉じている | サーバー側の keep-alive を LB タイムアウトより長く設定します |
| ロード バランサーからの 404 | URL マップに一致するルールがない | ホストまたはパスのルールを修正します |
| 証明書がプロビジョニング中のまま停止 | DNS が LB を指していない | A レコードを更新します |
| ユーザーに古いサイトが表示される | DNS がキャッシュされている | TTL の期限切れを待ち、今後は変更前に TTL を下げます |

### 知っておくべきキャパシティとフェイルオーバーの動作

グローバル外部 Application Load Balancer は、設定したバランシング モードに基づいて測定された、余剰キャパシティのある最も近いバックエンドへ各リクエストを送信します。3 台の VM のグループで使用率を 80% に設定していて 1 つのゾーンが停止した場合、設定されたキャパシティに達するまで負荷は残りのゾーンに移り、その後別のリージョンへ溢れます。設計上吸収できるはずの障害時に顧客にエラーが出ないよう、キャパシティ設定が障害発生を見込んだ余裕を持っているか確認します。ヘルス チェックが失敗するとフェイルオーバーは自動的に行われますが、内部パススルー バランサーの**フェイルオーバー グループ**を使うと、アクティブなセットがしきい値を下回ったときにトラフィックを受け取るバックアップ バックエンドを指定できます。

内部 Application Load Balancer では、プロキシ専用サブネットとリージョン スコープを忘れないようにします。パススルー ネットワーク ロード バランサーでは、クライアント IP が保持され、戻りトラフィックがバックエンドから直接返されるため、バックエンドはロード バランサー IP 宛てのトラフィックを受け入れる必要があり、ファイアウォール ルールでは実際のクライアント範囲を対象にする必要があります。試験ではよく、バックエンドがプロキシのアドレスを認識し、実際のクライアント IP が `X-Forwarded-For` ヘッダーで渡されるプロキシ型と、パススルー型との対比が問われます。

## 運用上の注意点

- **データベースに依存するルート ページでヘルス チェックする。** データベースが一瞬不調になるだけで全バックエンドが除外されます。軽量なチェックを使用します。
- **長い TTL のまま DNS を変更する。** ロールバックに数時間かかります。
- **バックエンド サービスでロギングを有効にしていない。** 5xx エラーの原因を推測に頼ることになります。
- **DNS レコードを削除してマネージド証明書を失効させる。** 更新にはドメインが引き続きロード バランサーを指している必要があります。
- **あらゆる場面でセッション アフィニティを使う。** 負荷が偏り、ステートフル設計の問題が隠れてしまいます。
- **バックエンドを即座に切り離す。** 接続ドレインがないと、処理中のリクエストが失敗します。

:::warning Load balancerの502はbackendまたはhealth checkを示すことが多い
Application Load BalancerがHTTP `502`を返す、またはbackend pool全体を`UNHEALTHY`とする場合、まずGoogle Cloud health check probe (`35.191.0.0/16`、`130.211.0.0/22`) をfirewall ruleが許可しているか確認します。backendが設定済みの**named port**で実際にlistenしていること、health checkのrequest pathがHTTP `200`を返すことも確認します。
:::

cutover前に**Cloud DNS**のTTLを確認します。計画移行の1日前などにTTLを60秒程度へ下げると、clientが新しいtarget IPを早く取得できます。切替後はresolver trafficを減らすためTTLを上げます。DNSをproduction trafficの新frontend IPへ向ける前に、**SSL/TLS managed certificate**のstatusが`ACTIVE`であることを確認します。

:::exam-lens 試験で問われるポイント
- ヘルス チェックとファイアウォール ルールから異常なバックエンドの原因を診断します。
- ヘルス チェック、タイムアウト、接続ドレインを調整します。
- マネージド証明書のプロビジョニングと DNS への依存関係を理解します。
- TTL を活用して DNS 変更を計画します。
- ロード バランサーのログを読み取って 5xx エラーの原因を特定します。
:::
