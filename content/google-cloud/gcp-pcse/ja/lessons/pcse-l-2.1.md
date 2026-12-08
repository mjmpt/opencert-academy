---
id: pcse-l-2.1
exam: gcp-pcse
lang: ja
title: "境界セキュリティの設計と構成"
summary: "Cloud NGFWルールとL7インスペクション、Identity-Aware Proxy、Cloud Armor WAF、Secure Web Proxy、Certificate Authority Service、Cloud DNSSEC、API制限を使用してGoogle Cloudネットワーク境界を保護します。"
---

## シナリオ

金融サービスチームが、グローバル外部Application Load Balancerの背後にある外部顧客ポータルと、Compute Engine VM上の社内管理ダッシュボードを運用しています。ペネトレーションテストで、テスターは4つの弱点を報告しました。公開ポータルにOWASP SQLインジェクションおよびDDoSレート制限保護がないこと、エンジニアがバックエンドVMを管理するためにパブリックIPアドレス上でSSHポート22を開放していること、アウトバウンドワークロードがインターネット上の任意のドメインから任意の実行可能ファイルを取得できること、そして内部マイクロサービスが管理された信頼のルートなしに自己署名TLS証明書を使用していることです。インバウンド、アウトバウンド、L7インスペクション、DNS整合性、証明書、API攻撃面の削減を網羅した多層的な境界防御を構築する必要があります。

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

## よくある落とし穴

- **IAPを使用する代わりにTCPポート22で`0.0.0.0/0`を開放すること。** パブリックSSHは自動ブルートフォース攻撃を招きます。必ず外部IPを削除し、`roles/iap.tunnelResourceAccessor`と併用して`35.235.240.0/20`からのインバウンドのみを許可してください。
- **Cloud Armorを有効にしてもバックエンドサービスにアタッチしないこと。** セキュリティポリシーを作成しただけでは、対象の外部ロードバランサーのバックエンドサービスにバインドするまで何も機能しません。
- **アウトバウンドのVPCエグレスフィルタリングにCloud Armorを使用すること。** Cloud Armorは外部ロードバランサーに到達するインバウンドトラフィックのみを検査します。エグレス制御には**Secure Web Proxy**またはCloud NGFWのFQDNルールを使用してください。
- **ファイアウォールルールでネットワークタグとIAM管理のセキュアタグを混同すること。** `compute.instances.setTags`を持つユーザーは誰でもレガシーのネットワークタグをVMにアタッチしてファイアウォール例外を取得できてしまいます。IAMで管理された**セキュアタグ**を持つCloud NGFWファイアウォールポリシーを使用してください。
- **本番環境でブロックする前にWAFプレビューモードをスキップすること。** `--preview`なしで厳格なOWASPルール（`sqli-v33-stable`）を有効にすると、誤検知によって正当なアプリケーションペイロードがブロックされるおそれがあります。最初にプレビューモードでテストし、ログを検査してください。

## 試験のポイント

- 外部Application Load BalancerのエッジDDoS保護、OWASP WAFフィルタリング、地域ブロック、レート制限には**Cloud Armor**を選択する。
- ゼロトラストのWebアプリアクセス（Access Context Managerとの統合）には**Identity-Aware Proxy（IAP）**を選択し、パブリックIPなしのプライベートVMへのSSH/RDPには**IAP TCP転送（`35.235.240.0/20`）**を選択する。
- **Cloud NGFW**（階層型ポリシー、セキュアタグ、ファイアウォールエンドポイント経由のL7 IPS）と**Secure Web Proxy**（エグレスHTTP/HTTPS FQDNフィルタリング、TLSインスペクション、サービスアカウント認識ルール）の使い分けを把握する。
- 管理されたプライベートPKI（mTLS、内部証明書）には**Certificate Authority Service**、パブリックゾーンの整合性には**Cloud DNSSEC**、有効なAPIを最小化するには**Service Usage制限**を使用する。

## まとめ

- `compute.vmExternalIpAccess`でパブリックIPの露出を最小限に抑え、外部IPは管理された境界ゲートウェイにのみ予約します。
- Cloud Armorは外部ロードバランサーにエッジDDoSおよびL7 WAF防御を提供し、Secure Web ProxyはFQDNとワークロードIDによってアウトバウンドHTTP/HTTPSエグレスを管理します。
- Identity-Aware Proxyは、WebアプリへのID認識・デバイス認識アクセスと、`35.235.240.0/20`経由のプライベートVMへのキーレスSSH/RDPトンネリングを提供します。
- Cloud NGFWは階層型ファイアウォールポリシー、IAM管理のセキュアタグ、L7 IPSインスペクションを強制します。
- Certificate Authority Service、Cloud DNSSEC、Service Usage API制限により、内部の信頼、名前解決、サービスの攻撃面を強化します。
