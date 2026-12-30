---
id: oci-l-2.2e
exam: oracle-1z0-1072-26
lang: ja
title: "Load Balancer、Network Load Balancer、および Web Application Acceleration"
summary: "OCI Flexible Load Balancer (L7) と Flexible Network Load Balancer (L4) を適切に選択し、バックエンドのヘルスチェックを調整し、WAA キャッシュおよび圧縮によって HTTP 配信を高速化します。"
---
:::brief 高頻度テレメトリ取り込みと高速化された Web ポータル
あるコネクテッドカープラットフォームは、`us-ashburn-1` で 2 つのパブリックエンドポイントを公開しています。1 つは動的 API 呼び出しと並行して静的ダッシュボードアセットを配信する HTTP/HTTPS ドライバーポータルであり、もう 1 つはバックエンドの IDS/ロギングデーモンがプロキシヘッダーの解析なしにパケットヘッダー内の元のクライアント送信元 IP アドレスを必要とする、生の UDP/TCP 車両テレメトリリスナーです。チームは各ワークロードに適した OCI ロードバランサーを選択し、ヘルスチェックを検証して、ドライバーポータルのオリジン CPU 負荷を軽減する必要があります。
:::

## Flexible Load Balancer (L7) と Flexible Network Load Balancer (L4)

OCI は 2 種類の異なるマネージドロードバランシングサービスを提供しています。誤った階層を選択すると、プロトコルや送信元 IP 要件が満たされなくなるか、レイヤー 7 ルーティングおよび TLS オフロードを利用できなくなります。

| 機能 | Flexible Load Balancer | Flexible Network Load Balancer (NLB) |
|---|---|---|
| OSI レイヤー | レイヤー 7 (HTTP、HTTPS、HTTP/2、gRPC、WebSocket) およびレイヤー 4 TCP | レイヤー 4 パススルー (**TCP、UDP、および ICMP**) |
| 帯域幅スケーリング | フレキシブルシェイプ (最小および最大 Mbps を設定。例: 10 Mbps から 8,000 Mbps) | 超低遅延での自動エラスティックスケーリング |
| クライアント送信元 IP の可視性 | TCP を終端し `X-Forwarded-For` HTTP ヘッダーを挿入 (オプションで Proxy Protocol) | パケットヘッダー内の **元のクライアント送信元 IP をそのまま保持** |
| TLS/SSL 処理 | SSL 終端、エンドツーエンド SSL、および SSL トンネリングをサポート | パススルーのみ (バックエンドが TLS 終端を処理) |
| L7 ルーティングと永続性 | ホスト名ルーティング、URL パスルーティング、Cookie セッション永続性、ヘッダールール | L4 5 タプルハッシュ永続性 (HTTP パスや Cookie 検査はなし) |
| Web Application Acceleration (WAA) | サポート対象 (HTTP/HTTPS LB に WAA ポリシーをアタッチ) | 非サポート |

アプリケーションで HTTPS 終端、HTTP/2、パスベースまたはホスト名ベースのルーティング、Cookie ベースのセッションアフィニティ、あるいは Web Application Acceleration が必要な場合は、必ず **Flexible Load Balancer** を使用します。ワークロードで **UDP または ICMP** を使用する場合、超低パススルー遅延が求められる場合、IP パケット層での **クライアント送信元 IP 保持** が必要な場合、または **VTAP** パケットミラーリングやインラインファイアウォールアプライアンスのターゲットとして機能する場合は、**Flexible Network Load Balancer (NLB)** を使用します。

### Flexible Load Balancer の SSL/TLS モード

レイヤー 7 Flexible Load Balancer 上で HTTPS リスナーを構成する場合、証明書の所有権およびコンプライアンス要件に基づいて 3 つの TLS モードから 1 つを選択します。

- **SSL 終端 (エッジ SSL)**: Load Balancer が TLS 証明書を保持し、着信 HTTPS トラフィックを復号して HTTP ヘッダー/パスルーティングまたは WAA キャッシュを適用し、バックエンドには平文の HTTP (または内部ネットワーク上で再暗号化されたトラフィック) を転送します。
- **エンドツーエンド SSL**: Load Balancer がリスナー上のパブリック証明書を使用して着信 HTTPS を復号し、レイヤー 7 ヘッダーを検査したうえで、バックエンドセットに構成されたバックエンド証明書を使用して新しい TLS セッションを開きます。
- **SSL トンネリング**: Load Balancer は暗号化された TLS バイトを復号することなく TCP レベルで直接バックエンドへ転送します (バックエンドが証明書を直接処理するため、パスルーティングや WAA などの L7 HTTP 機能は実行できません)。

### パブリック公開とプライベート公開および高可用性

どちらのロードバランサータイプも、**パブリック** (パブリックサブネット内でパブリック IP が割り当てられ、複数の AD にまたがるプライベートサブネット内のバックエンドへルーティング) または **プライベート** (内部マイクロサービス向けにプライベートサブネット内でプライベート IP のみが割り当てられる) としてプロビジョニングできます。マルチ AD リージョンの **リージョナルサブネット** にデプロイすると、OCI は高可用性のためにプライマリとスタンバイのロードバランサーノードを別々のアベイラビリティドメインに自動的にプロビジョニングします。シングル AD リージョンでは、OCI はプライマリとスタンバイのノードを別々のフォルトドメインにデプロイします。

## バックエンドセット、リスナー、およびヘルスチェックのチューニング

すべてのロードバランサーは、トラフィック処理を 3 つの連携した構成レイヤーに分離します。

1. **リスナー**: 特定のポートとプロトコル (例: HTTPS ポート 443) でリッスンし、SSL 証明書、暗号スイート、およびルーティングポリシーをアタッチします。
2. **バックエンドセット**: ロードバランシングアルゴリズム (L7 では Weighted Round Robin、Least Connections、または IP Hash、NLB では 5 タプル、3 タプル、または 2 タプルハッシュ) および **ヘルスチェックポリシー** と組み合わされたバックエンドサーバーの論理グループです。
3. **バックエンド**: バックエンドセット内に登録された個々の Compute インスタンス (プライベート IP とポートで指定) です。

ヘルスチェックは、バックエンドにトラフィックを流すかどうかを決定します。

- **プロトコルオプション**: HTTP、HTTPS、または TCP (さらに NLB ではサポートされている場合に UDP)。
- **HTTP ヘルスチェック条件**: `URL Path` (`/healthz` など)、期待される `Status Code` (`200`)、オプションの `Response Body Regex`、`Interval` (ms)、`Timeout` (ms)、および `Retries` を設定します。
- **タイムアウトのルール**: 重複したプローブがバックエンドのワーカースレッドを枯渇させないよう、ヘルスチェックの `Timeout` は常に `Interval` より厳密に短く保ってください。
- **セキュリティルール**: バックエンドの NSG/Security List が、アプリケーションポートとヘルスチェックポートの両方で **ロードバランサーサブネット CIDR** (または LB の NSG) からのトラフィックを許可していることを確認します。NLB 特有の重要な違いに注意してください。NLB はクライアントの送信元 IP を保持するため、NLB バックエンドの NSG では、データトラフィック用に **クライアント送信元 CIDR** (パブリックトラフィックの場合は `0.0.0.0/0` など) を許可し、さらにヘルスチェック用に NLB ヘルスチェッカーの CIDR/サブネットを許可する必要があります。

:::warning 送信元 IP 保持によってバックエンド NSG が NLB トラフィックをブロックする問題
L7 Flexible Load Balancer では、バックエンドから見た接続元は Load Balancer のプライベート IP になるため、Load Balancer の NSG を許可するだけで十分です。送信元 IP 保持が有効な NLB では、バックエンドから **元のクライアント IP** が見えるため、NLB サブネットのみを許可しているとクライアントパケットがバックエンドの NSG でドロップされます。
:::

:::predict ある管理者が、リージョナルパブリックサブネットにパブリック Flexible Load Balancer をデプロイし、Web の Compute インスタンスをリージョナルプライベートサブネットに配置しました。Load Balancer がインターネットクライアントへサービスを提供するために、Web インスタンスにパブリック IP は必要ですか。
いいえ、不要です。パブリックサブネット内でパブリック IP アドレスを必要とするのはパブリック Load Balancer のみです。Load Balancer がクライアント接続を終端し、プライベート IP 経由でプライベートサブネット内のバックエンドインスタンスへリクエストを転送します。
:::

## Web Application Acceleration (WAA) による HTTP 配信の高速化

**OCI Web Application Acceleration (WAA)** は、既存のレイヤー 7 **Flexible Load Balancer** に直接アタッチされ、**WAA Policy** で構成された 2 つの主要機能によってオリジンサーバーの負荷を軽減し、レスポンス遅延を改善します。

1. **HTTP レスポンスキャッシュ**: 対象となるレスポンスをロードバランサー層で直接キャッシュします。デフォルトでは、WAA は `GET` および `HEAD` リクエストに対する HTTP `200` レスポンスをデフォルトの最大キャッシュオブジェクト上限 (総キャッシュ容量のデフォルトは 100 MB で、満杯になると最もアクセス頻度の低いエントリを破棄) までキャッシュします。WAA はオリジンヘッダーを自動的に尊重し、(キャッシュルールごとに別途設定しない限り) `Set-Cookie`、`Cache-Control: private`、または `Cache-Control: no-cache` を含むレスポンスは **キャッシュしません**。
2. **HTTP 圧縮**: 対象となる HTTP レスポンス MIME タイプに gzip 圧縮を適用してからクライアントへ送信するため、バックエンドアプリケーションのコードを変更することなく、エグレス帯域幅とページ読み込み時間を削減できます。

キャッシュルールと圧縮ルールを定義する再利用可能な **WAA Policy** を作成し、**Web Application Acceleration** リソースを作成して 1 つ以上の Load Balancer にバインドします。WAA はレイヤー 7 Load Balancer の HTTP/HTTPS リスナー上でのみ動作し、Network Load Balancer や非 HTTP の TCP/UDP トラフィックには適用されない点に注意してください。

## OCI CLI による Load Balancer と WAA のプロビジョニング

`oci lb`、`oci nlb`、および `oci waa` を使用して、フレキシブル帯域幅シェイプを持つ L7 Load Balancer の作成、L4 NLB のプロビジョニング、および WAA ポリシーの作成を自動化します。

```bash
# 1. パブリック L7 Flexible Load Balancer を作成 (最小 10 Mbps、最大 100 Mbps)
oci lb load-balancer create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --display-name driver-portal-lb \
  --shape-name flexible \
  --shape-details '{"minimumBandwidthInMbps":10,"maximumBandwidthInMbps":100}' \
  --subnet-ids '["ocid1.subnet.oc1.iad.examplepubsubnet"]' \
  --is-private false

# 2. パブリック L4 Flexible Network Load Balancer を作成
oci nlb network-load-balancer create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --display-name vehicle-telemetry-nlb \
  --subnet-id ocid1.subnet.oc1.iad.examplepubsubnet \
  --is-private false \
  --is-preserve-source-destination false

# 3. キャッシュと gzip 圧縮を有効にした WAA Policy を作成
oci waa web-app-acceleration-policy create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --display-name portal-waa-policy \
  --response-caching-policy '{"isResponseCachingEnabled":true}' \
  --response-compression-policy '{"gzipCompression":{"isEnabled":true}}'
```

WAA ポリシーを作成したら、`oci waa web-app-acceleration create --load-balancer-id <lb-ocid> --web-app-acceleration-policy-id <policy-ocid>` を実行して Flexible Load Balancer にバインドします。

:::exam-lens 1Z0-1072-26 におけるロードバランシングと WAA の出題ポイント
L7 の HTTP/HTTPS ルーティング、SSL 終端、Cookie 永続性、および **Web Application Acceleration** (キャッシュと gzip 圧縮) には **Flexible Load Balancer** を選択してください。L4 の TCP/UDP/ICMP、超低遅延、および **クライアント送信元 IP 保持** には **Flexible Network Load Balancer** を選択してください。送信元 IP 保持が有効な場合は NLB バックエンドの NSG で元のクライアント CIDR を許可する必要があること、およびパブリック Load Balancer はプライベートサブネット内のバックエンドを安全にフロントエンドできることを覚えておいてください。
:::
