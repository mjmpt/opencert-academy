---
id: ica-l-025
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-security-3
lang: ja
title: Istio の Ingress を TLS で保護する
summary: Istio の Ingress を TLS で保護する。段階的な診断手順を使って、意図を検証し、実行時の動作を確認します。
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/tasks/traffic-management/ingress/secure-ingress/
  title: Secure Gateways
  checked: '2026-12-13'
  expect:
  - Secure Gateways
- url: https://istio.io/latest/docs/concepts/security/
  title: Istio Security Concepts
  checked: '2026-12-13'
  expect:
  - mutual TLS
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
ある地域の給与計算サービス事業者が、セキュリティ上の指摘を受けました。公開 API ゲートウェイは HTTPS を受け付けていますが、最近の証明書ローテーション後、1 つのホスト名で以前の証明書が配信されています。プラットフォームチームは、TLS がどこで終端されるのか、Istio が鍵ペアをどのように見つけるのか、指摘を解消する前にゲートウェイが意図した証明書を提示していることをどう証明するのかを明らかにする必要があります。
:::

## 知っておくべきこと

### エッジ TLS とゲートウェイ

TLS は、クライアントと TLS セッションを終端する最初のエンドポイントとの間の接続を保護します。Istio では、Ingress ゲートウェイが外部からの HTTPS を受け付け、要求されたホスト名に基づいて証明書を選択し、メッシュ内のサービスにリクエストを転送するのが一般的です。`Gateway` リソースは、リスナーと TLS の動作を記述します。`VirtualService` または Kubernetes の `HTTPRoute` は、受け付けたリクエストの転送先を記述します。これらのリソースの役割は異なります。有効な証明書だけではアプリケーションのルートは作成されず、ルートだけでは TLS リスナーは設定されません。

Istio networking API では、HTTPS サーバーはポート 443、プロトコル `HTTPS`、ホストエントリ、TLS モード `SIMPLE`、および Kubernetes Secret を参照する `credentialName` を使用します。Secret は、Ingress のデプロイで想定される名前空間内で、ゲートウェイのワークロードから利用できる必要があります。標準的な Kubernetes TLS Secret には `tls.crt` と `tls.key` が含まれます。Istio のセキュアゲートウェイのタスクでは、他のサポート対象のキー名や、相互 TLS 用の個別の CA Secret についても説明されています。運用担当者は、推測でキー名を変更せず、選択した Secret 形式に一貫して従う必要があります。

`SIMPLE` は、ゲートウェイがクライアントにサーバー証明書を提示することを意味します。クライアントに証明書の提示を求めるものではありません。エッジでの相互 TLS では、クライアント証明書の検証と信頼されたクライアント CA が追加されます。これは、メッシュ内のプロキシ間接続を保護するメッシュワークロードの mTLS とは別のものです。外部 HTTPS リスナーでゲートウェイが TLS を終端する場合でも、ゲートウェイからサービスへの区間には独自のメッシュセキュリティポリシーを適用できます。それぞれの接続区間を別々の信頼判断として扱ってください。

### ホスト名、SNI、証明書の選択

クライアントは通常、TLS ハンドシェイク中に Server Name Indication (SNI) で要求する DNS 名を送信します。ゲートウェイは、設定されたホストと SNI の情報を使って、適用するサーバー設定と証明書を選択します。そのため、期待するホストを指定せずにゲートウェイ IP へ接続してテストすると、別のリスナーが使われたり、ハンドシェイクエラーが返されたりすることがあります。DNS 解決と TLS 証明書の選択は関連していますが、別々の確認項目です。DNS はアドレスを選択し、SNI はそのアドレス上の TLS ID の選択に役立ちます。

証明書はクライアントが使用するホスト名を対象としている必要があり、クライアントは発行元の証明書チェーンを信頼する必要があります。プライベートなテスト CA を使う場合は、クライアントでその CA を明示的に信頼する必要があります。証明書検証を無効にして成功した接続では、ID をほとんど確認できません。本番環境の確認では通常の証明書検証を使用してください。管理されたテストでは、`curl --cacert` を使うと、マシン全体の信頼ストアを変更せずにテスト用の信頼ルートを指定できます。

### Secret の配布とローテーション

ゲートウェイエージェントは認証情報を取得し、Secret Discovery Service (SDS) を通じて Envoy に提供します。Kubernetes Secret がクラスター内に存在することは、必要な手順の一部にすぎません。リスナーが正しい認証情報名を参照していること、ゲートウェイがそれを利用できること、データキーがサポート対象の形式に一致すること、証明書が設定されたホストに適していることが必要です。ゲートウェイのログとリスナーの有効なプロキシ設定を確認すると、Secret の欠落とルートの誤りを見分けやすくなります。

ローテーションは管理された変更として計画してください。Secret を更新する前に、新しい証明書のサブジェクト代替名、有効期限、発行元チェーン、対応する秘密鍵を確認します。チケットやシェル履歴に秘密鍵を露出させずに済む、明確なロールバック手順を維持してください。更新後は、実際の公開リスナーを通じて各ホストをテストし、提示された証明書チェーンを検証します。Kubernetes オブジェクトの作成に成功しても、すべてのゲートウェイプロキシが新しい認証情報を読み込んだことの証明にはなりません。

### TLS 終端とパススルー

TLS 終端では、復号後にゲートウェイが HTTP レベルの情報を検査し、パスなどの HTTP 属性に基づいてルーティングできます。TLS パススルーでは、ゲートウェイでクライアントの TLS セッションを終端せず、SNI に基づいて暗号化されたストリームを転送します。その場合、クライアントに提示する証明書はバックエンドが管理します。TLS の信頼境界をどこに置くか、ゲートウェイで HTTP ルーティングを適用する必要があるかに基づいて選択してください。設計上、バックエンドが独自の証明書をそのまま提示する必要がある場合は、終端するリスナーを設定しないでください。

| 設計 | TLS ハンドシェイクの終端箇所 | ゲートウェイで HTTP パスを検査できるか | 証明書の管理者 |
|---|---|---|---|
| `SIMPLE` 終端 | Istio Ingress ゲートウェイ | はい、復号後 | ゲートウェイの Secret |
| 相互 TLS 終端 | クライアント認証後の Istio Ingress ゲートウェイ | はい、復号後 | ゲートウェイの Secret とクライアント CA の信頼設定 |
| SNI パススルー | バックエンドサービス | いいえ、トラフィックは暗号化されたまま | バックエンドサービス |

## 実際の動作

あるチームは `api.example.net` に Istio networking API を使用しています。承認済みの証明書ファイルから名前空間スコープの TLS Secret を作成し、その Secret をリスナーにバインドします。レビュー担当者が TLS の公開設定とアプリケーションのルーティングを個別に確認できるよう、HTTP ルートは分けて管理します。

```sh
kubectl create -n istio-system secret tls api-edge \
  --key=api.example.net.key \
  --cert=api.example.net.crt
kubectl get secret api-edge -n istio-system
kubectl get pods -n istio-system -l istio=ingressgateway
```

```yaml
apiVersion: networking.istio.io/v1
kind: Gateway
metadata:
  name: api-edge
  namespace: istio-system
spec:
  selector:
    istio: ingressgateway
  servers:
  - port:
      number: 443
      name: https-api
      protocol: HTTPS
    tls:
      mode: SIMPLE
      credentialName: api-edge
    hosts:
    - api.example.net
```

関連付けられたルートでは、同じホストとゲートウェイを指定し、トラフィックを意図したサービスとポートに転送する必要があります。適用前に、レビュー担当者は名前空間、セレクターのラベル、ホスト名の表記、Secret 名、証明書の SAN、バックエンドサービスのポートを確認します。適用後、運用担当者はゲートウェイアドレスを取得し、証明書検証を維持したまま、正しい SNI 名を使ってテストします。

```sh
curl --resolve api.example.net:443:203.0.113.20 \
  --cacert organization-root.crt \
  https://api.example.net/health
kubectl logs -n istio-system deploy/istio-ingressgateway
```

実環境では、ここに示すドキュメント用の例示アドレスではなく、実際に割り当てられたアドレスを使用してください。証明書が誤っている場合は、ゲートウェイ Secret とゲートウェイログを確認して、認証情報の配布状況を調べます。証明書が正しいのにリクエストでルートエラーが発生する場合は、ルートのホストとゲートウェイの参照先、および宛先サービスを確認します。IP での接続時にだけハンドシェイクが失敗する場合は、意図した DNS ホストを指定して再試行し、SNI がリスナーに一致するようにします。

ローテーションでは、Secret を更新する前に置き換え用ファイルを検証します。承認された Secret 管理プロセスを通じて更新を適用し、配信をログで確認したうえで、提供しているすべてのホストをテストします。ゲートウェイレプリカが複数ある場合は、サービスの各エンドポイントで動作が一貫していることを確認します。以前の証明書を保持するのは文書化されたロールバック期間内に限り、その秘密鍵を診断用の証拠として公開しないでください。

:::warning よくある落とし穴
- **TLS Secret をリスナーとして扱う。** Secret は認証情報を保存します。Gateway には、その名前を参照する TLS リスナーも必要です。
- **名前空間を間違える。** Ingress ゲートウェイが認証情報を参照する名前空間と、Secret が作成された名前空間を確認してください。
- **IP だけでテストする。** 実際のホスト名を指定し、SNI と証明書のホスト名検証で本番経路をテストしてください。
- **証明書検証を無効にする。** ID 検証を省略したハンドシェイクでは、クライアントが期待するサーバーを信頼していることを確認できません。
- **エッジ TLS とワークロード mTLS を混同する。** それぞれの接続区間を個別に文書化し、検証してください。
- **SDS の配信確認をせずにローテーションする。** 有効なゲートウェイに認証情報が届いたことを確認し、クライアントに見える証明書をテストしてください。
:::

:::exam-lens 試験のポイント
- Gateway リスナー、TLS モード、ホスト、認証情報参照の役割を特定する。
- サーバー側 TLS、相互 TLS、SNI パススルーを区別する。
- Secret の内容、名前空間、ゲートウェイの選択、クライアントの SNI をたどって証明書の問題を調査する。
- 到達可能性だけでなく、信頼性とホスト ID を確認する検証方法を選ぶ。
:::

:::predict 証明書ローテーション後、payroll.example.test は一方の gateway address では新しい証明書を提示しますが、もう一方では古い証明書を提示します。Gateway は credentialName payroll-edge を参照しています。gateway namespace の Secret には意図した証明書と一致する鍵があり、両方の Pod は Ready です。主な説明は hostname 選択、Secret の内容、Pod ごとの gateway 配布のどれですか。再起動前にどの証拠を集めますか？
同じ hostname と credential で、一方の address が意図した証明書を提示し、もう一方が古いものを提示するため、主な説明は Pod ごとの gateway 配布または読み込み状態です。各 address を gateway Pod に対応付け、制御された handshake で提示証明書の fingerprint を取得し、proxy state とログを比較します。両方の Pod が同じ Gateway と credential namespace を選択していることも確認します。Ready であることは、読み込み済み証明書が最新である証拠にはなりません。クライアント側の fingerprint によって、共有 Secret の誤りと区別できます。
:::

```oca-lab
{
  "id": "ica-l-025-gateway-cert-branch",
  "type": "branch",
  "title": "ingress 証明書の配布を確認する",
  "prompt": "クライアントから見える証拠を使い、gateway replica 間の証明書状態を追跡してください。",
  "start": "mapping",
  "nodes": {
    "mapping": {
      "prompt": "203.0.113.20 は payroll.example.test に fingerprint A を提示し、203.0.113.21 は fingerprint B を提示します。参照先 Secret には意図した証明書と一致する鍵があります。",
      "choices": [
        {
          "label": "Secret を変更する前に、各 address を gateway Pod に対応付け、提示 fingerprint、読み込み済み proxy state、logs を比較する。",
          "verdict": "best",
          "outcome": "古い状態の gateway instance を特定した。",
          "explain": "一方の address では同じ host と credential が機能し、Secret も正しいため、Pod ごとの比較で証拠を損なわず配布状態を調べられます。",
          "next": "closeout"
        },
        {
          "label": "不一致があれば内容が誤っている証拠だとして、共有 Secret を再度置き換える。",
          "verdict": "avoid",
          "outcome": "正常なゲートウェイにも再度変更が及びます。",
          "explain": "一方は既に A を返しています。共有 Secret の再更新前に B を返すプロキシへの配信を確認します。"
        }
      ]
    },
    "closeout": {
      "prompt": "影響を受けた proxy が同期した後、両方の address が fingerprint A を提示しました。ticket には何を記録しますか？",
      "choices": [
        {
          "label": "Secret の内容と Pod の Ready condition だけを根拠に完了とする。",
          "verdict": "avoid",
          "outcome": "クライアントに古い証明書が返る可能性が残ります。",
          "explain": "Ready 状態ではこのホスト名の証明書チェーンは分かりません。各アドレスでハンドシェイクを確認します。"
        },
        {
          "label": "両方の address で hostname と chain を再確認し、一致する fingerprint と proxy status を記録して rollback 参照を残す。",
          "verdict": "best",
          "outcome": "すべての address でクライアントから見える動作を確認した。",
          "explain": "Secret の内容と Ready 状態だけでは listener が提示する内容は証明できません。handshake で実際の外部結果を確認します。"
        }
      ]
    }
  },
  "trademark": "Istio is a trademark of the Linux Foundation. OpenCert Academy is not affiliated with or endorsed by the Linux Foundation."
}
```

## まとめ

- エッジ TLS は Ingress リスナーで設定し、Kubernetes Secret などの認証情報ソースを使用します。
- `SIMPLE` は、クライアント証明書を要求せずにゲートウェイ証明書を提示します。
- SNI とホストの一致は、クライアントが到達するリスナーと証明書に影響します。
- TLS 終端ではゲートウェイで HTTP ルーティングが可能になり、パススルーでは TLS をバックエンドに任せます。
- 証明書をローテーションするたびに、配信状況とクライアントから見た ID を検証します。
