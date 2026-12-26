---
id: ica-l-024
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-security-2
lang: ja
title: mTLSとJWTでワークロードを認証する
summary: ワークロード間の接続にはピア認証を、JWTにはリクエスト認証を選択し、検証済みのIDクレームを認可ルールで使用します。
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/concepts/security/
  title: Istio Security (Istio)
  checked: '2026-12-13'
  expect:
  - mutual TLS
- url: https://istio.io/latest/docs/tasks/security/authentication/authn-policy/
  title: Authentication Policy (Istio)
  checked: '2026-12-13'
  expect:
  - PeerAuthentication
  - RequestAuthentication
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
ある医療プラットフォームが、予約サービスをIstioメッシュに移行しました。内部サービスはメッシュ内のワークロードからの暗号化された接続のみを受け入れる必要があります。また、公開APIルートでは、IDプロバイダーが発行した署名付きアクセストークンも必要です。運用チームは、暗号化された通信をベアラートークンの有効性の証明と取り違えずに、両方のチェックを設定する必要があります。
:::

## 知っておくべきこと

### ピアIDと相互TLS

相互TLSは接続の両端を認証し、参加するワークロード間のトラフィックを暗号化します。Istioはワークロードの認証情報をプロビジョニングし、ピアがmTLS接続を確立するときにワークロードIDを使用します。`PeerAuthentication`リソースは、ワークロードへの受信接続の処理方法を設定します。その`mtls`モードは`STRICT`、`PERMISSIVE`、または`DISABLE`です。`STRICT`はmTLSを必須にします。`PERMISSIVE`はmTLSと平文の両方を受け入れます。これは移行時に役立ちますが、すべての呼び出し元に暗号化を強制するものではありません。`DISABLE`は、選択したスコープでIstioの相互TLSを無効にします。

ピア認証は、メッシュ、名前空間、またはワークロードのスコープで設定できます。ワークロード固有のポリシーは、選択したPodに対して、より広い範囲のポリシーを上書きできます。ポートレベルの設定が参照するのはワークロードのポートであり、異なるターゲットポートにマッピングされる場合があるサービスのポートではありません。ポリシーを頼りにする前に、デプロイ済みのワークロードからPodのラベルとポートを確認してください。名前空間のデフォルトで基準を設定し、移行中は限定的な例外でレガシーエンドポイントに対応できます。

アウトバウンド接続で使用される自動mTLS動作は、宛先が対応している場合にクライアントがmTLSを選ぶのに役立ちます。このクライアント側の動作は、受信時の強制ポリシーと同じではありません。受信側で平文を拒否する必要がある場合は、有効な厳格なピアポリシーを設定してください。有効な設定を確認し、可能であれば実際の平文クライアントを使ってテストします。認可ポリシーがなければ、暗号化だけでは、どのワークロードが操作を呼び出せるかは決まりません。通信のIDと権限は別々の制御として扱ってください。

### JWTリクエスト認証

`RequestAuthentication`は、設定された発行者のJSON Web Tokenをプロキシが検証する方法を指定します。JWTプロバイダーには、発行者と、署名の検証に使用する公開鍵の情報またはリモートJWKS URIを記述します。また、認可ヘッダーなど、トークンが含まれる場所も指定できます。有効なトークンは、後続のポリシーが検査できるリクエストのプリンシパルとクレームを提供します。

リクエスト認証ポリシーだけでは、すべてのリクエストにトークンを提示するよう要求しません。トークンのないリクエストは、JWT IDなしで認証を通過できます。無効なトークンは拒否されますが、保護されたエンドポイントで有効なIDを必須にするには、トークン検証と、検証済みプリンシパルまたはクレームに一致する`AuthorizationPolicy`ルールを組み合わせます。この分離は意図的なものです。認証は信頼できる属性を確立し、認可はどのリクエストにそれらの属性が必要か、また何にアクセスできるかを決定します。

任意のリクエストヘッダーを検証済みクレームとして扱わないでください。設定済みのJWT検証によって生成された属性に一致させます。受け入れる発行者を限定し、ポリシーが対応している場合は正しいオーディエンスを使用し、JWKSエンドポイントを保護してください。有効な署名だけでは、そのトークンがこのAPI向けに発行されたことも、そのサブジェクトに操作を実行する権限があることも証明されません。

### 両方の制御を組み合わせる

1つのリクエストには、mTLSによるワークロードIDと、JWTによるユーザーまたはアプリケーションのIDが含まれる場合があります。これらは異なる主体を識別します。mTLSのプリンシパルは呼び出し元のワークロードを表します。トークンは署名付きクレームで表されるユーザーまたはクライアントを示します。認可では、信頼モデルに応じて一方または両方を使用できます。たとえば、エンドユーザートークンに承認済みのロールが含まれる場合に限り、内部ゲートウェイのワークロードから予約APIへのアクセスを許可できます。

リクエストが失敗した場合は、各レイヤーを個別に診断してください。TLSハンドシェイクの失敗は、ピア認証、証明書、または信頼設定に原因がある可能性があります。トークン検証によってリクエストが拒否された場合は、発行者、署名、鍵の取得、トークンの場所、またはトークンの有効性を確認します。認証成功後の403は、多くの場合、認可ルールが確立されたプリンシパル、クレーム、メソッド、またはパスに一致していないことを示します。ログとプロキシ設定を使って原因を区別してください。

追跡されない恒久的な解決策として、許容的なモードを導入しないでください。移行中は、まだ平文を使うワークロードを特定して移行し、その後に厳格な強制へ切り替えます。影響を受ける名前空間またはワークロードに範囲を限定したロールバック計画を維持してください。トークンについては、ロールアウト前にIDプロバイダーと鍵のローテーションや発行者の変更を調整します。

## 実際の動作

予約APIは、名前空間`care`内のPodラベル`app: appointments`を使用します。メッシュはすでにワークロード証明書を発行しています。チームはまず、そのサービスへの受信にmTLSを必須とします。次に、公開API向けのJWT発行者を設定します。この例では、鍵サーバーアドレスにドキュメント用のプレースホルダーを使用しています。これは、IDプロバイダーの実際のJWKSエンドポイントに置き換える必要があります。

```yaml
apiVersion: security.istio.io/v1
kind: PeerAuthentication
metadata:
  name: appointments-mtls
  namespace: care
spec:
  selector:
    matchLabels:
      app: appointments
  mtls:
    mode: STRICT
---
apiVersion: security.istio.io/v1
kind: RequestAuthentication
metadata:
  name: appointment-jwt
  namespace: care
spec:
  selector:
    matchLabels:
      app: appointments
  jwtRules:
  - issuer: "https://identity.example.org/"
    jwksUri: "https://identity.example.org/.well-known/jwks.json"
    fromHeaders:
    - name: Authorization
      prefix: "Bearer "
```

別の許可ポリシーで、保護された操作に検証済みクレームを必須にします。次の例はクレームの一致を示すものであり、IDプロバイダーが発行する正確なクレームスキーマの確認に代わるものではありません。

```yaml
apiVersion: security.istio.io/v1
kind: AuthorizationPolicy
metadata:
  name: appointments-read
  namespace: care
spec:
  selector:
    matchLabels:
      app: appointments
  action: ALLOW
  rules:
  - from:
    - source:
        requestPrincipals: ["*"]
    to:
    - operation:
        methods: [GET]
        paths: ["/api/appointments/*"]
    when:
    - key: request.auth.claims[role]
      values: ["scheduler"]
```

まず、リソースを非本番環境の名前空間に適用します。対象のPodを確認し、生成されたプロキシ設定を調べ、有効なトークン、無効な署名、トークンなし、必須ロールのないトークンを使って、制御されたリクエストを送信します。有効なロールを持つリクエストはアプリケーションに到達するはずです。無効な認証情報は拒否され、トークンがない場合は保護された操作の認可に失敗するはずです。メッシュ内のワークロードからmTLSもテストしてください。厳格モードでは、意図したポート例外が適用されない限り、平文プローブは失敗するはずです。

```sh
kubectl apply -f appointment-security.yaml
kubectl get peerauthentication,requestauthentication,authorizationpolicy -n care
istioctl analyze -n care
istioctl proxy-config listeners deploy/appointments -n care
```

本番環境へのロールアウト前に、トークンの発行者文字列が設定値と完全に一致すること、およびプロキシ環境からJWKSエンドポイントに到達できることを確認してください。鍵のローテーションと証明書の問題について、運用上の責任者を定めます。変更中は、想定される失敗コードとプロキシログを監視してください。認証の失敗を広範な許可ルールの追加で解決しないでください。失敗したレイヤーが隠れ、無関係な操作が露出する可能性があります。

### 制御の比較

| リソースまたは動作 | 確立する内容 | 確立しない内容 | 典型的な判断 |
|---|---|---|---|
| PeerAuthentication | ワークロード接続の受信時の通信モード | ユーザートークンの有効性または操作権限 | 暗号化され、相互認証されたワークロードトラフィックを必須にする |
| RequestAuthentication | トークンがある場合の検証済みJWT属性 | すべてのリクエストにトークンを必須にすること | 受け入れる発行者を検証し、クレームをポリシーで利用可能にする |
| AuthorizationPolicy | 一致したリクエストのうち許可するもの | それ自体による暗号学的なID | プリンシパル、クレーム、メソッド、またはパスの条件を必須にする |

:::warning よくある落とし穴
- **PERMISSIVEを強制と見なす。** 移行中は平文とmTLSの両方を許可するため、クライアントの準備ができたら厳格モードに移行します。
- **RequestAuthenticationがトークンを必須にすると考える。** 検証済みのリクエストプリンシパルまたはクレームを必須にする認可ルールと組み合わせます。
- **JWTとワークロードIDを同じものとして扱う。** これらは異なる主体と信頼元を表します。
- **ワークロードポートではなくサービスのポートを設定する。** ポートレベルの例外では、宛先Podのポートを確認します。
- **アプリケーションだけをデバッグする。** TLSまたはJWTの拒否は、リクエストがコンテナに到達する前にプロキシで発生することがあります。
:::

:::exam-lens 試験のポイント
- 受信ワークロードのmTLSモードにはPeerAuthenticationを選択します。
- JWTの発行者とトークンの検証にはRequestAuthenticationを選択します。
- JWT IDを必須にしたりクレームを制限したりするために、認可が必要な理由を説明します。
- 通信、トークン検証、認可の失敗を別々のレイヤーとして診断します。
:::

:::predict appointment service は STRICT peer mTLS を要求し、RequestAuthentication は issuer https://id.example.test を検証します。mesh workload からのリクエストは TLS handshake を完了しますが、401 を受け取ります。プロキシは peer identity を報告しますが、リクエストに Authorization bearer token はありません。不正な token を付けた別のリクエストも 401 です。原因は transport policy と JWT validation のどちらですか。切り分けるために何を確認しますか？
この HTTP 401 の原因は JWT validation です。peer identity は workload mTLS で接続が確立したことを示しますが、bearer token を提供したり検証したりするものではありません。リクエストに token があること、issuer、audience、signature、expiration が RequestAuthentication の条件を満たすことを確認します。その後、有効な token と token なしのリクエストを分けてテストします。STRICT peer mTLS は workload 間の接続を保護しますが、欠落または無効な JWT を受け入れ可能にはしません。
:::

## まとめ

- 厳格なピア認証は、選択したワークロードの受信トラフィックにmTLSを必須とします。
- 許容モードは平文とmTLSを受け入れ、段階的な移行時に役立ちます。
- RequestAuthenticationは設定済みのJWTを検証し、信頼できる属性を提供します。
- AuthorizationPolicyは、認証されたリクエストのうち処理を続行できるものを決定します。
- ワークロードIDとJWT IDは異なるプリンシパルを表します。
