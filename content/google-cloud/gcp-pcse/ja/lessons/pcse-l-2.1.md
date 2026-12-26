---
id: pcse-l-2.1
exam: gcp-pcse
exam_version: English exam guide PDF, no version number or date printed (guide mentions securing AI workloads and Gemini Enterprise Agent Platform)
objective_ids:
- pcse-2.1
lang: ja
title: 境界セキュリティの設計と構成
summary: Cloud NGFWルールとL7インスペクション、Identity-Aware Proxy、Cloud Armor WAF、Secure Web Proxy、Certificate Authority Service、Cloud DNSSEC、API制限を使用してGoogle
  Cloudネットワーク境界を保護します。
origin: ai-draft
sources:
- url: https://cloud.google.com/firewall/docs/about-firewalls
  title: Cloud NGFW overview (Google Cloud)
  checked: 2026-12-08
  expect:
  - cloud ngfw
- url: https://cloud.google.com/iap/docs/concepts-overview
  title: Identity-Aware Proxy overview (Google Cloud)
  checked: 2026-12-08
  expect:
  - identity-aware proxy
- url: https://cloud.google.com/armor/docs/cloud-armor-overview
  title: Cloud Armor overview (Google Cloud)
  checked: 2026-12-08
  expect:
  - cloud armor
  - waf
- url: https://cloud.google.com/secure-web-proxy/docs/overview
  title: Secure Web Proxy overview (Google Cloud)
  checked: 2026-12-08
  expect:
  - secure web proxy
- url: https://cloud.google.com/certificate-authority-service/docs/ca-service-overview
  title: Certificate Authority Service overview (Google Cloud)
  checked: 2026-12-08
  expect:
  - certificate authority service
- url: https://cloud.google.com/dns/docs/dnssec
  title: DNSSEC overview (Google Cloud)
  checked: 2026-12-08
  expect:
  - dnssec
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
金融サービスチームが、グローバル外部Application Load Balancerの背後にある外部顧客ポータルと、Compute Engine VM上の社内管理ダッシュボードを運用しています。ペネトレーションテストで、テスターは4つの弱点を報告しました。公開ポータルにOWASP SQLインジェクションおよびDDoSレート制限保護がないこと、エンジニアがバックエンドVMを管理するためにパブリックIPアドレス上でSSHポート22を開放していること、アウトバウンドワークロードがインターネット上の任意のドメインから任意の実行可能ファイルを取得できること、そして内部マイクロサービスが管理された信頼のルートなしに自己署名TLS証明書を使用していることです。インバウンド、アウトバウンド、L7インスペクション、DNS整合性、証明書、API攻撃面の削減を網羅した多層的な境界防御を構築する必要があります。
:::

:::predict 管理VMに外部IPはありません。VPCファイアウォールは `35.235.240.0/20` からの TCP 22 のみを許可し、管理者の IAP トンネルは成功しますが、ゲストへのログインは拒否されます。一方、管理者は IAP 経由で内部運用Webアプリを開けます。失敗境界に直接合致する次の確認事項は何ですか？
管理者の OS Login または承認済みゲストアカウント設定と、必要なログイン権限を含め、VMのゲストログイン経路を確認します。トンネルの成功は IAP とネットワーク経路が機能していることを示します。別のWebアプリにアクセスできても、ゲストOSログインの設定が適切とは限りません。ファイアウォールを広げたり、パブリックIPを追加したりしないでください。
:::

## 押さえておくべきこと

### パブリックIPとプライベートIPのアドレス指定および露出の最小化

Google Cloudにおける最初の境界ルールは、パブリックIPの露出を最小限に抑えることです。

- **プライベートRFC 1918および内部IP**: VPC内のワークロードは、インターネットに露出することなく内部IPv4アドレスを使用して通信します。組織ポリシー`constraints/compute.vmExternalIpAccess`を強制し、明示的に除外されない限りVMがエフェメラルまたは静的な外部IPアドレスを取得できないようにします。
- **パブリックIPの露出**: 外部IPは個別のバックエンドVMではなく、外部**Application Load Balancer**、Cloud NATゲートウェイ、またはVPNエンドポイントなどの管理された境界エントリポイントのみに限定します。

### Cloud Next Generation Firewall（Cloud NGFW）とL7インスペクション

**Cloud NGFW**は、Google Cloud VPC全体でステートフルパケットフィルタリングと高度な**レイヤー7（アプリケーション層）インスペクション**を提供します。

- **階層型ファイアウォールポリシー**: 組織またはフォルダレベルでアタッチすることで、セキュリティチームはプロジェクトオーナーに上書きされることなく、すべての下流VPCにベースラインの拒否ルールまたは`goto_next`ルールを強制できます。
- **グローバルおよびリージョナルネットワークファイアウォールポリシー**: レガシーのVPCファイアウォールルールを、未検証のネットワークタグではなくIAMで管理される**タグ**（`--target-secure-tags`）、さらにFQDNオブジェクトおよび地理的位置マッチングをサポートするポリシーオブジェクトに置き換えます。
- **Cloud NGFW Enterprise（侵入防止サービス、IPS）**: `SecurityProfile`および`SecurityProfileGroup`リソースを使用し、サードパーティのNVAアプライアンス経由で手動ルーティングすることなく、ファイアウォールエンドポイントを介して東西（East-West）、南北（North-South）、またはインターネットトラフィックに対して深い**レイヤー7**インスペクション（シグネチャベースのIPS、脅威防止、構成時のTLSインスペクション）を実行します。

### Identity-Aware Proxy（IAP）

**Identity-Aware Proxy（IAP）**は、従来のVPNなしでゼロトラストのアプリケーションアクセスを実装します。

- **HTTPS Webアプリ**: Application Load Balancer、App Engine、またはCloud Runの前段に配置します。IAPは、トラフィックをバックエンドに転送する前にユーザーID（GoogleアカウントまたはWorkforce Identity Federation）を検証し、**Access Context Manager**の条件（デバイスの態勢、IP、地域）を評価します。バックエンドリクエストには署名付きJWTヘッダー（`X-Goog-IAP-JWT-Assertion`）が含まれるため、アプリはIAP認証を検証できます。
- **TCP転送（SSHおよびRDP）**: エンジニアは、**外部IPアドレスを持たない**VMに対して、`35.235.240.0/20`（GoogleのIAP TCP転送範囲）経由のHTTPS上でSSHまたはRDPを直接トンネリングします。必要なのは、`35.235.240.0/20`からのインバウンドを許可するファイアウォールルールと`roles/iap.tunnelResourceAccessor` IAM権限だけです。

### Google Cloud Armor

**Google Cloud Armor**は、Googleのグローバルネットワークエッジで外部Application Load Balancer（およびCloud CDN / Media CDN）にアタッチされ、トラフィックがVPCに到達する前に攻撃をブロックします。

- **DDoS保護**: Standardは常時稼働のL3/L4ボリューム型およびプロトコル型DDoS保護を提供します。Cloud Armor EnterpriseはManaged Protection Plus、アダプティブ保護（MLベースのL7異常検出）、およびDDoS対応サポートを追加します。
- **WAFルール**: 事前構成済みのCELルールセットにより、OWASP Top 10の脅威（SQLインジェクション `sqli-v33-stable`、クロスサイトスクリプティング `xss-v33-stable`、LFI、RCE）から保護します。
- **レート制限およびボット/地域制御**: IP、クッキー、ヘッダー、またはASNによって悪用しているIPやAPIクライアントをスロットリングし、国コードやreCAPTCHA Enterpriseトークンによってトラフィックを許可/拒否します。

### Secure Web Proxy

Cloud Armorがアプリケーションへの**インバウンド（Ingress）**を保護するのに対し、**Secure Web Proxy（SWP）**はVMにパブリックIPを付与することなく、VPCワークロードからインターネットへの**アウトバウンド（Egress）**HTTPおよびHTTPSトラフィックを保護します。

- **FQDNおよびURLリストによるフィルタリング**: ポート443で`0.0.0.0/0`を許可するのではなく、承認されたドメイン（例: `pypi.org`や`packages.cloud.google.com`）への送信HTTPSトラフィックのみを許可します。
- **TLSインスペクション**: オプションのTLSインターセプションにより、SWPは暗号化された送信HTTPS接続内部の完全なURLパス、ヘッダー、HTTPメソッドを検査できます。
- **ID認識型のエグレスルール**: 送信元CIDRだけでなく、**送信元サービスアカウント**または**セキュアタグ**によって送信トラフィックを照合します。

### Certificate Authority ServiceとCloud DNSセキュリティ

- **Certificate Authority Service（CAS）**: 内部マイクロサービス、相互TLS（mTLS）メッシュ、またはSecure Web Proxy TLSインスペクション用のX.509証明書を発行するための、スケーラブルで管理されたプライベートPKIです。**ルートCA**（通常はDevOpsまたはEnterpriseティアのプールでオフライン/長期運用）と、短い有効期間で日々のワークロード証明書を発行する**下位CA**をデプロイします。
- **Cloud DNSセキュリティ**: パブリックCloud DNSマネージドゾーンで**DNSSEC**を有効にしてDNSレコードに暗号署名し、DNSスプーフィングやキャッシュポイズニングを防止します。プライベートネットワークでは、**Cloud DNSレスポンスポリシー**（DNSファイアウォール）を使用して既知のマルウェアやC2ドメインの検索をブロックし、Cloud DNSロギングでクエリを記録します。

### 構成済みAPIの継続的な監視と制限

有効化されたGoogle Cloud APIはすべて攻撃面を広げます。**Service Usage**（`gcloud services`）と組織ポリシー（`constraints/serviceuser.services`または`constraints/gcp.restrictServiceUsage`）を使用して環境ごとに承認済みAPIのみを許可リストに登録し、有効化されたAPIを継続的に監査して未使用のサービスを無効化してください。

### 境界セキュリティ制御の比較

| 制御 | トラフィック方向 | 主なレイヤー | 中核となる保護 |
|---|---|---|---|
| Cloud Armor | 外部ロードバランサーへのインバウンド | L3/L4およびL7（HTTP/S） | エッジDDoS防御、OWASP WAF、レート制限、地域ブロック |
| Identity-Aware Proxy（IAP） | ユーザー/管理者からのインバウンド | L7（HTTPS）およびTCPトンネル | ゼロトラストID + デバイス認識アクセス。パブリックIPなしでのSSH/RDP |
| Cloud NGFW + Enterprise | 東西および南北VPC | L3/L4およびL7（IPS） | 階層型ポリシー、セキュアタグ、FQDNルール、シグネチャベースのIPS |
| Secure Web Proxy | インターネットへのアウトバウンド | L7（HTTP/HTTPS） | ドメイン/URL許可リスト、TLSインスペクション、サービスアカウント認識エグレス |
| Certificate Authority Service | 内部 / mTLS | PKI / X.509 | mTLSおよびSWPインスペクション用のプライベートルートCAと下位CA |
| Cloud DNSSECとレスポンスポリシー | DNS名前解決 | DNS | 暗号化ゾーン署名（パブリック）および悪意あるドメインのブロック（プライベート） |

## 実際の仕組み

ペネトレーションテストの4つの指摘事項を体系的に是正します。

まず、顧客ポータルのバックエンドサービスに、OWASP SQLi/XSS WAFルールとIPレート制限を備えた**Cloud Armor**セキュリティポリシーをアタッチします。

```bash
# Create a Cloud Armor security policy
gcloud compute security-policies create portal-waf-policy \
  --description="WAF and rate limiting for customer portal"

# Add preconfigured WAF rule to block SQL injection
gcloud compute security-policies rules create 1000 \
  --security-policy=portal-waf-policy \
  --expression="evaluatePreconfiguredWaf('sqli-v33-stable')" \
  --action=deny-403

# Add rate-limiting rule (throttle clients exceeding 100 requests per minute)
gcloud compute security-policies rules create 2000 \
  --security-policy=portal-waf-policy \
  --src-ip-ranges="*" \
  --action=throttle \
  --rate-limit-threshold-count=100 \
  --rate-limit-threshold-interval-sec=60 \
  --conform-action=allow \
  --exceed-action=deny-429 \
  --enforce-on-key=IP

# Attach the policy to the external Application Load Balancer backend service
gcloud compute backend-services update portal-backend \
  --security-policy=portal-waf-policy \
  --global
```

2番目に、管理VMから外部IPアドレスを削除し、**IAP TCP転送**を構成してパブリックSSHアクセスを排除します。

```bash
# Allow SSH only from Google's IAP TCP forwarding IP range
gcloud compute firewall-rules create allow-ssh-from-iap \
  --network=prod-vpc \
  --direction=INGRESS \
  --action=allow \
  --rules=tcp:22 \
  --source-ranges=35.235.240.0/20 \
  --target-tags=iap-ssh

# Grant the ops group IAP tunnel permission on the specific admin VM
gcloud iap web add-iam-policy-binding \
  --resource-type=compute \
  --zone=us-central1-a \
  --instance=admin-bastion-01 \
  --member="group:sec-ops@bank.example" \
  --role="roles/iap.tunnelResourceAccessor"

# Connect securely without an external IP
gcloud compute ssh admin-bastion-01 --zone=us-central1-a --tunnel-through-iap
```

3番目に、`us-central1`に**Secure Web Proxy**ポリシーをデプロイして`build-worker`サービスアカウントを実行するVMから承認済みパッケージレジストリ（`pypi.org`）へのエグレスのみを許可し、Cloud NGFW経由でデフォルトの`0.0.0.0/0`エグレスアクセスを削除します。

4番目に、内部サービス向けの短命なmTLS証明書を発行するためにDevOpsティアで**Certificate Authority Service** CAプール（`internal-sub-ca-pool`）を構築し、パブリックCloud DNSゾーンで**DNSSEC**を有効にし（`gcloud dns managed-zones update public-zone --dnssec-state=on`）、`constraints/gcp.restrictServiceUsage`経由で有効化されたプロジェクトAPIを制限します。

:::warning よくある落とし穴
- **IAPを使用する代わりにTCPポート22で`0.0.0.0/0`を開放すること。** パブリックSSHは自動ブルートフォース攻撃を招きます。必ず外部IPを削除し、`roles/iap.tunnelResourceAccessor`と併用して`35.235.240.0/20`からのインバウンドのみを許可してください。
- **Cloud Armorを有効にしてもバックエンドサービスにアタッチしないこと。** セキュリティポリシーを作成しただけでは、対象の外部ロードバランサーのバックエンドサービスにバインドするまで何も機能しません。
- **アウトバウンドのVPCエグレスフィルタリングにCloud Armorを使用すること。** Cloud Armorは外部ロードバランサーに到達するインバウンドトラフィックのみを検査します。エグレス制御には**Secure Web Proxy**またはCloud NGFWのFQDNルールを使用してください。
- **ファイアウォールルールでネットワークタグとIAM管理のセキュアタグを混同すること。** `compute.instances.setTags`を持つユーザーは誰でもレガシーのネットワークタグをVMにアタッチしてファイアウォール例外を取得できてしまいます。IAMで管理された**セキュアタグ**を持つCloud NGFWファイアウォールポリシーを使用してください。
- **本番環境でブロックする前にWAFプレビューモードをスキップすること。** `--preview`なしで厳格なOWASPルール（`sqli-v33-stable`）を有効にすると、誤検知によって正当なアプリケーションペイロードがブロックされるおそれがあります。最初にプレビューモードでテストし、ログを検査してください。
:::

:::exam-lens 試験のポイント
- 外部Application Load BalancerのエッジDDoS保護、OWASP WAFフィルタリング、地域ブロック、レート制限には**Cloud Armor**を選択する。
- ゼロトラストのWebアプリアクセス（Access Context Managerとの統合）には**Identity-Aware Proxy（IAP）**を選択し、パブリックIPなしのプライベートVMへのSSH/RDPには**IAP TCP転送（`35.235.240.0/20`）**を選択する。
- **Cloud NGFW**（階層型ポリシー、セキュアタグ、ファイアウォールエンドポイント経由のL7 IPS）と**Secure Web Proxy**（エグレスHTTP/HTTPS FQDNフィルタリング、TLSインスペクション、サービスアカウント認識ルール）の使い分けを把握する。
- 管理されたプライベートPKI（mTLS、内部証明書）には**Certificate Authority Service**、パブリックゾーンの整合性には**Cloud DNSSEC**、有効なAPIを最小化するには**Service Usage制限**を使用する。
:::

```oca-lab
{
  "id": "pcse-21-perimeter-triage-branch",
  "type": "branch",
  "title": "境界アクセスとエグレスを切り分ける",
  "start": "portal",
  "nodes": {
    "portal": {
      "prompt": "ポリシー変更後、顧客ポータルで要求が拒否されるとの報告があります。外部ロードバランサーは正常で、Cloud Armorログには特定ルールとの一致が記録されています。次に行う安全な診断手順は何ですか？",
      "choices": [
        {"label": "すべてのセキュリティポリシールールを無効にしてバックエンドを公開状態にする", "verdict": "avoid", "outcome": "拒否の症状は消えるかもしれませんが、無関係な保護も取り除かれます。", "explain": "広範な無効化は証拠の境界を壊し、報告された要求に一致していない制御まで削除します。"},
        {"label": "アプリ所有者と一致した要求サンプルを確認し、限定的なプレビュー調整を検証する", "verdict": "best", "outcome": "強制を変更する前に、誤検知と望ましくない要求を区別できます。", "explain": "バックエンドが正常で特定ルールが一致したため、調査対象はポリシー判断に絞られます。狭い範囲のレビュー済みプレビュー変更なら、有用な証拠を保ち影響を限定できます。", "next": "egress"}
      ]
    },
    "egress": {
      "prompt": "ビルドワーカーが未承認のHTTPSパッケージホストに接続できます。Cloud Armorには、この接続に一致する受信ロードバランサーイベントがありません。ネットワークチームが評価すべき制御は何ですか？",
      "choices": [
        {"label": "ワーカーIDと承認済み宛先セットに対する Secure Web Proxy ポリシーを評価する", "verdict": "best", "outcome": "エグレス要求はアウトバウンドWebトラフィック向けの制御で評価されます。", "explain": "証拠が示すのはアウトバウンドHTTPSです。Secure Web Proxy は、サポートされる構成でワークロードID条件を使うHTTP/HTTPS宛先ポリシーに適しています。"},
        {"label": "ポータルバックエンドに Cloud Armor ルールを追加し、ワーカーのエグレスもフィルターされるとみなす", "verdict": "avoid", "outcome": "ワーカーのアウトバウンド接続はポータルのバックエンドポリシー経路の外に残ります。", "explain": "Cloud Armor はサポートされるロードバランサートラフィックを保護します。バックエンドポリシーはビルドワーカーからの無関係なアウトバウンド接続を制御しません。"}
      ]
    }
  }
}
```

## まとめ

### 観測したトラフィックから境界を切り分ける

サポートチケットには、ポータルでHTTPS要求が大量に拒否されること、管理者がプライベートVMへのアクセスを必要としていることが記載されています。さらに、ビルドワーカーが未承認の外部パッケージ配布先へ接続できます。これらは異なる制御点にまたがります。要求ログとリソース経路を確認し、ポータル要求が外部ロードバランサーのバックエンドに到達したか、管理者がWebアプリを使うのかSSHトンネルを開くのか、ビルドワーカーの宛先がHTTPかHTTPSかを特定します。単一の境界製品ですべての経路は制御できません。

ポータル要求では、該当バックエンドサービスに関連付けられた Cloud Armor セキュリティポリシーを調べ、一致したルールとプレビューまたは強制の結果を確認します。ポリシーオブジェクトを作成しただけで関連付けていなければ、バックエンドは保護されません。レート制限では、同じ企業NAT配下の多数のユーザーを一つの送信元と扱うことがあります。閾値を変える前に、観測されたキーと要求分布を業務パターンと照合します。WAFの一致は悪意ある要求の場合も、ルール署名に似た正当なペイロードの場合もあります。ログ証拠を保全し、可能な範囲で狭いプレビュー調整をテストし、本番の強制を変更する前にアプリ所有者の確認を得ます。

管理者アクセスでは、Identity-Aware Proxy のWebアプリ要求とVMへのTCP接続を区別します。Webアプリ向け IAP と IAP TCP forwarding は別のアクセス経路です。プライベートVMでは、不要な外部アドレスがないこと、ファイアウォールが必要なポートで IAP TCP forwarding の送信元範囲を許可すること、ユーザーに必要なトンネルおよびVMログイン権限があることを確認します。トンネルが開いてもログインに失敗する場合、原因はネットワーク経路ではなくゲストOSのID設定かもしれません。IAM問題の切り分けにSSHを広く開放しないでください。

ビルドのエグレスには Cloud Armor は適しません。Cloud Armor はサポート対象のロードバランサートラフィックを保護します。Secure Web Proxy は、サポートされる構成でワークロードID条件を含むHTTP/HTTPS宛先制御を適用できます。Cloud NGFW はネットワークファイアウォールポリシーとサポートされるL7検査に適します。宛先がドメイン、IP、またはHTTP以外のプロトコルかを見極め、そのトラフィックを観測できる制御を選びます。Certificate Authority Service はプライベート証明書発行に対応し、DNSSEC はDNS応答の完全性を保護します。どちらもエグレスフィルタリングの代替ではありません。組織ポリシーは公開サービス面を減らせますが、個々の要求は検査しません。

すべての変更に検証経路が必要です。WAF更新では代表的なアプリ要求を試し、バックエンドの健全性を確認します。IAPでは承認済み管理者IDで試し、未承認IDが引き続き拒否されることを確認します。エグレスでは必要なパッケージレジストリへの接続が成功し、未承認宛先が意図した制御点で拒否されることを確かめます。ログ、ポリシーバージョン、対象リソース、承認者、ロールバック手順を変更記録に残します。これによりルーティングや健全性の問題と認可問題を分離し、原因を隠す広い例外を避けられます。

- `compute.vmExternalIpAccess`でパブリックIPの露出を最小限に抑え、外部IPは管理された境界ゲートウェイにのみ予約します。
- Cloud Armorは外部ロードバランサーにエッジDDoSおよびL7 WAF防御を提供し、Secure Web ProxyはFQDNとワークロードIDによってアウトバウンドHTTP/HTTPSエグレスを管理します。
- Identity-Aware Proxyは、WebアプリへのID認識・デバイス認識アクセスと、`35.235.240.0/20`経由のプライベートVMへのキーレスSSH/RDPトンネリングを提供します。
- Cloud NGFWは階層型ファイアウォールポリシー、IAM管理のセキュアタグ、L7 IPSインスペクションを強制します。
- Certificate Authority Service、Cloud DNSSEC、Service Usage API制限により、内部の信頼、名前解決、サービスの攻撃面を強化します。
