---
id: cks-l-005
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-1.3
lang: ja
title: IngressでクライアントTLSを終端する
summary: ホスト名、TLS Secret、Ingressルールを関連付け、コントローラーが意図した証明書を提示するようにします。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/services-networking/ingress/
  title: TLS Secret requirements
  checked: '2026-12-13'
  expect:
  - The TLS secret must contain keys named tls.crt and tls.key
  - hosts in the tls section need to explicitly match the host in the rules section
- url: https://kubernetes.io/docs/reference/kubernetes-api/networking/ingress-v1/
  title: Ingress networking API reference
  checked: '2026-12-13'
  expect:
  - secretName is the name of the secret used to terminate TLS traffic on port 443
  - hosts is a list of hosts included in the TLS certificate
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
ある地域信用組合が、会員ポータルをKubernetes Ingressの背後に移行しています。アプリケーションチームはすでにHTTP Serviceを公開していますが、セキュリティレビューで、現在パブリックホスト名に対してコントローラーが生成した証明書が提示されていることが判明しました。変更では、既存のServiceルートを維持しながら、コントローラーがポータルのホスト名用に発行された証明書を提示するようにする必要があります。
:::

## 知っておくべきこと

### Ingress TLSが提供する境界

Ingressは、HTTPまたはHTTPSのルーティングルールを記述するAPIオブジェクトです。コントローラーはそれらのオブジェクトを監視し、ロードバランサーまたはプロキシを使って実装します。Ingressオブジェクトを作成しただけでは、コントローラーは提供されません。コントローラーのクラスと設定によって、そのオブジェクトが処理されるかどうか、およびTLSの動作方法が決まります。有効なマニフェストを適用する前に、クラスターにインストール済みのコントローラーとクラスを確認してください。

標準的なKubernetes Ingress TLSモデルでは、コントローラーはポート443のIngress地点でクライアントTLSを終端します。その地点からバックエンドのServiceおよびPodまでのトラフィックは、その経路に対して別途暗号化を設定しない限り、平文です。この境界は重要です。エッジでのHTTPSはブラウザーからIngressまでの接続を保護しますが、それだけではクラスター内の東西トラフィックを暗号化しません。ポリシーでワークロードまでの暗号化が求められる場合は、別途バックエンドTLSまたはサービスメッシュの設計を計画し、個別に検証してください。

`spec.tls`エントリーは、1つ以上のホスト名をSecret名に関連付けます。SecretはIngressと同じnamespaceに属します。Secretには`tls.crt`の証明書と、それに対応する`tls.key`の秘密鍵が含まれている必要があり、タイプは`kubernetes.io/tls`である必要があります。KubernetesはTLS Secretのキー名とタイプを検証しますが、それによって証明書がクライアントから信頼されていること、ホスト名に対して有効であること、期限内であること、または意図した発行チェーンと対になっていることが証明されるわけではありません。これらの属性は運用上の検証が必要です。

### ホストの照合と証明書の選択

TLS証明書は、その証明書で提供できる名前を示します。`spec.tls`の下にある`hosts`は、対応するHTTPルールのホストと一致させる必要があります。たとえば、TLSの`portal.example.net`とルールの`portal.example.net`を指定すると、コントローラーにホスト名と証明書、およびホスト名とバックエンドの明確な対応関係を示せます。このホスト名は、Server Name Indication（SNI）をサポートするクライアントによるTLSネゴシエーションでも使用されます。不一致があると、別の証明書で接続が成立したり、ホスト名の検証に失敗したりすることがあります。

デフォルト証明書がアプリケーションのホスト名をカバーすると想定しないでください。リクエストがIngressのホストに一致しない場合、コントローラーは設定済みのフォールバック証明書を使用することがありますが、これは全ホストに対する動作であり、アプリケーション固有のTLSエントリーの代わりにはなりません。同様に、ホストのないルールは全ホストに一致するルーティングルールであり、考えられるすべての名前に有効な証明書を提供することはできません。公開するサービスには、明示的なDNS名を定義してください。

`secretName`参照は、Kubernetesに証明書の取得を要求するものではありません。これは、すでに存在するか、承認済みの証明書管理コントローラーによって作成されるSecretを指します。Secretがない場合、Secretが誤ったnamespaceにある場合、またはキーペアが一致しない場合、コントローラーが証明書を読み込めないことがあります。秘密鍵へのアクセスは制限してください。秘密鍵の内容を広く読み取り可能なソースリポジトリに置いたり、コマンド出力やチケットに含めたりしないでください。

### コントローラーの動作も設計の一部

Ingress APIフィールドは、望ましいルーティングとTLSの関連付けを記述しますが、実装によってはコントローラー固有の動作が追加されます。たとえば、HTTPクライアントをHTTPSにリダイレクトする動作は、コントローラーとその設定に依存することがあります。すべての実装が自動的にリダイレクトすると想定せず、インストール済みコントローラーの動作を確認してください。HTTPSテストに成功しても、平文HTTPがリダイレクトまたはブロックされることの証明にはなりません。

エッジにTLS Secretを設定しても、バックエンドが自動的にHTTPSを使うわけではありません。Ingress内のバックエンドServiceポートはKubernetesのServiceポートです。実装や設定によっては、コントローラーはデフォルトでそのポートにHTTPで接続することがあります。クライアントTLSとバックエンドTLSは、証明書、信頼、監視がそれぞれ異なる別の接続として扱ってください。この区別により、外部HTTPS URLをクラスター内のすべてのトラフィックが暗号化されている証拠として報告する、よくある監査上の誤りを防げます。

| 設定項目 | 目的 | ロールアウト前の確認事項 |
|---|---|---|
| `spec.rules[].host` | HTTP仮想ホストとルートを選択する | DNS名が意図したパブリックホストと一致する |
| `spec.tls[].hosts` | 名前をTLS処理に関連付ける | 名前がルールおよび証明書の名前と一致する |
| `spec.tls[].secretName` | 証明書Secretを参照する | SecretがIngressのnamespaceに存在する |
| Secret `tls.crt`と`tls.key` | 証明書チェーンと秘密鍵 | キーペアが一致し、チェーンが正しく、有効期限内である |
| `spec.ingressClassName` | コントローラークラスを選択する | クラスがエンドポイントを処理するコントローラーに対応している |

## 実際の動作

信用組合はnamespace `member`、ポート8080のService `portal-web`、DNS名`portal.example.net`を使用します。承認済みの証明書プロセスによって`portal.crt`と`portal.key`が生成されています。SecretはIngressと同じnamespaceに作成します。保護された管理用ワークステーションからコマンドを実行し、シェルトレースやトランスクリプトへの鍵の記録を避けてください。

```sh
kubectl create secret tls portal-edge-tls \
  --cert=portal.crt \
  --key=portal.key \
  --namespace=member
```

TLS SecretはAPIオブジェクトなので、通常のKubernetes認可制御が適用されます。読み取り権限を持つユーザーを制限してください。データを表示せずに、タイプとメタデータを確認します。

```sh
kubectl get secret portal-edge-tls -n member \
  -o custom-columns=NAME:.metadata.name,TYPE:.type
```

Ingressマニフェストには、クラスターにインストールされているクラスを指定します。正確なクラスは、例からそのままコピーせず、クラスターで確認する必要があります。以下のパスは、`/`へのリクエストを既存のServiceとポートにルーティングします。

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: member-portal
  namespace: member
spec:
  ingressClassName: edge-public
  tls:
    - hosts:
        - portal.example.net
      secretName: portal-edge-tls
  rules:
    - host: portal.example.net
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: portal-web
                port:
                  number: 8080
```

まず、変更を永続化せずにAPIサーバーのスキーマに対して検証します。その後、承認済みの変更プロセスを通じて適用します。作成されたオブジェクトとイベントを確認し、意図したコントローラーがそれを認識したことを検証してください。Ingressコントローラーのログには証明書のインポートエラーが示されることがあり、ステータスとServiceエンドポイントを確認すると、オブジェクトが認識されていない問題と外部DNSまたはロードバランサーの問題を見分けるのに役立ちます。

```sh
kubectl apply --dry-run=server -f member-portal.yaml
kubectl apply -f member-portal.yaml
kubectl describe ingress member-portal -n member
kubectl get ingressclass
kubectl get events -n member --sort-by=.lastTimestamp
```

期待するホスト名を使ってパブリックエンドポイントをテストします。DNSがまだ伝播していない場合は、`curl --resolve`を使うと、HostヘッダーとTLS SNIを維持したまま、テスト用ホスト名を既知のIngressアドレスに向けられます。環境の実際のロードバランサーアドレスを使い、組織のTLS検査手順に従って提示された証明書を個別に検証してください。一般的なHTTP成功応答だけでは、期待する証明書が送信されたことを確認できません。

```sh
curl --resolve portal.example.net:443:203.0.113.40 \
  https://portal.example.net/ -I
```

証明書の発行者、サブジェクト代替名、有効期間、更新担当者を変更記録に記載します。秘密鍵は記録にコピーしないでください。期待するホスト名と、意図的に無関係なホスト名の両方を確認し、コントローラーがポータルの証明書を汎用フォールバックとして誤って公開していないことを確認します。この否定的な確認には、本番以外の名前と承認済みのテストエンドポイントを使用してください。

:::warning よくある落とし穴
- **Secretを別のnamespaceに置く。** Secret参照はnamespaceごとに管理されます。承認済みの方法でSecretをIngressのnamespaceに作成するか、同期してください。
- **異なるDNS名用の証明書を使う。** ロールアウト前に、証明書のサブジェクト代替名とTLSホストおよびルールのホストを照合してください。
- **Secret参照が証明書を発行すると考える。** 別の証明書コントローラーが設定されていない限り、既存オブジェクトを指定するだけです。
- **エッジのHTTPSをバックエンドの暗号化として扱う。** コントローラーからServiceへのプロトコルを確認し、必要な場合はその区間を別途設定してください。
- **コントローラークラスを確認し忘れる。** Ingressが有効になると期待する前に、インストール済みのIngressClassとコントローラーのServiceを確認してください。
- **ページ本文だけをテストする。** 証明書の識別情報を確認し、HTTPS応答とは別にリダイレクトまたはHTTPポリシーをテストしてください。
:::

:::exam-lens 試験のポイント
- TLS Secretの役割と、必要な`tls.crt`および`tls.key`エントリーを特定する。
- TLSホスト名とルーティングルールのホスト名を一致させる。
- Ingress TLSは通常Ingress地点で終端し、バックエンドトラフィックの暗号化を意味しないことを理解する。
- Kubernetes Ingress APIの設定とコントローラー固有の動作を区別する。
:::

## 事例の証拠と解決
証明書のトラブルシューティングは、クライアントが実際に要求した内容から始めます。URL hostname、DNS 結果、Ingress class、選択された Ingress、TLS secret 名、secret 内の証明書と鍵の有無、証明書の有効期間と SAN を記録します。複数の Ingress が同じ hostname を使う場合は、controller の選択動作を確認してから secret を変更します。ローテーションでは、承認済みの証明書と鍵を管理された経路で配布し、参照先を更新してから controller が新しい証明書を提示することを確認します。秘密鍵や token をチケットやログに貼らないでください。変更後はクライアント側から実際の endpoint を検証し、提示された証明書が対象 hostname に一致することを確かめます。

:::predict DNS は正しい endpoint を返しますが、クライアントには古い証明書が提示されます。最初に何を照合しますか？
要求 hostname、Ingress class と選択状態、TLS secret の参照、secret 内証明書の有効期間と SAN、controller が稼働中に提示する証明書を照合します。証明書 material を変更する前に、実際にどの Ingress が要求を処理するか特定します。
:::

## まとめ

- Ingressコントローラーは、Ingressリソースに記述されたルーティングとTLSの動作を実装します。
- `spec.tls`は、明示的なDNS名を同じnamespaceにあるSecretに関連付けます。
- 証明書名、キーペア、チェーン、namespace、コントローラークラスを検証します。
- クライアントからIngressまでのTLSと、Ingressからバックエンドまでの暗号化は別々の設計判断です。
- パブリックエンドポイントで実際に提示される証明書をテストし、鍵の機密性を保ってください。
