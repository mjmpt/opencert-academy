---
id: cka-l-3.3b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.3]
lang: ja
title: "Endpoint、headless Service、Service DNSディスカバリ"
summary: "EndpointSlices、readiness条件、通常またはheadless ServiceのDNSレコードを使ってServiceディスカバリを診断します。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/service/
    title: "Service (Kubernetes)"
    checked: 2026-12-23
    expect: ["Service abstraction enables this decoupling"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/endpoint-slices/
    title: "EndpointSlices (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["kubernetes.io/service-name", "publishNotReadyAddresses"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/dns-pod-service/
    title: "DNS for Services and Pods (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Headless Services", "SRV Records"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/workloads/controllers/statefulset/
    title: "StatefulSets (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["responsible for the network identity of the Pods", "serviceName"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/dns-debugging-resolution/
    title: "Debugging DNS Resolution (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["nslookup kubernetes.default"]
---

:::brief Service 名は解決できるが移行がまだ失敗している
ledger チームはサーバーへの到達手段を 2 つ必要としています。リーダーは安定した Service 名を使います。ピアを認識するメンテナンスジョブは個別の StatefulSet Pod を発見する必要があります。ロールアウト後、リーダーは通常通り名前解決できるのに断続的なエラーを受け取り、メンテナンスジョブは起動途中のピアが見えると期待していました。DNS 応答をバックエンドの readiness やアプリケーション状態とは別に調査します。
:::

## DNS を変更する前に EndpointSlices を読む

セレクター付きの Service には Kubernetes が管理する EndpointSlices があります。各 slice はバックエンドアドレスと共有されるポート情報を記述します。新規トラフィックを受け取るべきでない状態でもバックエンドがオブジェクト内に現れることがあります。条件を読み、選択された Pod とアドレスを照合します。デュアルスタック Service では IPv4 と IPv6 の両方の slice が存在し得ます。名前付き `targetPort` はワークロードのリビジョン間で別番号に解決され得るため、単一アドレスファミリのクラスタでも複数の slice が存在する場合があります。

| エンドポイント項目 | 表す内容 | 次の確認 |
|---|---|---|
| `addresses` | バックエンドのアドレス | Pod の識別子、namespace、期待するアドレスファミリ |
| `ports` | slice 内エントリが共有するポート名、番号、プロトコル | コンテナプロセスと Service の `targetPort` |
| `conditions.serving` | 現在のサービス提供可能性 | Pod の readiness と失敗した具体的なチェック |
| `conditions.terminating` | エンドポイントが削除処理中であること | Pod 削除と接続ドレイン状態 |
| `conditions.ready` | 通常は serving かつ terminating 外であること | readiness 公開を変更する Service 設定の有無 |

Pod をバックエンドとするエンドポイントでは、`serving` が Pod の Ready 条件を反映し、`terminating` は Pod に削除タイムスタンプがあることを示します。プロキシは通常 terminating エンドポイントを避けますが、利用可能な全エンドポイントが terminating の場合は serving かつ terminating なものを使うことがあります。`ready` 条件は通常 serving と terminating を組み合わせた値です。`publishNotReadyAddresses: true` を設定した Service は重要な例外で、Pod が Ready になる前でも `ready: true` を示し得ます。これは起動中の Pod 群が互いにピアを見つける必要がある場合に役立ちます。アプリケーションのディスカバリプロトコルと照らして評価し、メンテナンスジョブのためだけに一般のリーダー Service を変更しないでください。

ClusterIP への到達や DNS 応答の成功だけで、Service に Ready バックエンドがあるとは言えません。反対に、ledger プロセスが独自にリーダーを選出している場合、Kubernetes が Ready と報告してもどの Pod がリーダーかは分かりません。グループメンバーシップやリーダー状態はアプリケーションに問い合わせます。Service セレクターの変更は、どの名前がリーダーかという推測ではなく、ワークロードのラベルと本来の役割に基づいて判断します。

## 仮想 IP と headless によるピアディスカバリを比較する

以下の headless Service は [Kubernetes StatefulSet 例](https://v1-37.docs.kubernetes.io/docs/concepts/workloads/controllers/statefulset/#components)の Service を応用したものです。名前とラベルはこのチケット用です。同一 namespace に `spec.serviceName: ledger-peers` を持ち、一致する Pod テンプレートラベルと 8080 番で `peer` という名前付きポートで待受するコンテナを持つ `ledger` という StatefulSet が前提です。namespace と StatefulSet は事前準備が必要です。headless Service は仮想 ClusterIP を割り当てないため、クライアントはエンドポイントを直接発見できます。

```yaml
apiVersion: v1
kind: Service
metadata:
  name: ledger-peers
  namespace: finance
spec:
  clusterIP: None
  selector:
    app.kubernetes.io/name: ledger
  ports:
    - name: peer
      port: 8080
      targetPort: peer
```

クラスタドメインが一般的な `cluster.local` の場合、`ledger-read` という通常 Service の完全修飾名 `ledger-read.finance.svc.cluster.local` は Service IP アドレスに解決されます。一方 headless 名 `ledger-peers.finance.svc.cluster.local` は適格なエンドポイント IP アドレスに解決されます。例の StatefulSet が管理する Pod は `ledger-0.ledger-peers.finance.svc.cluster.local` のような個別 DNS 名を持てます。StatefulSet は Pod が置き換えられても序数とネットワークアイデンティティを保ちますが、更新後の DNS 応答は別の IP を指し得ます。Pod DNS の公開は Service とエンドポイント条件に依存し、リゾルバーは応答や失敗した照会を短時間キャッシュする場合があります。

ピアジョブがポート番号と併せてターゲット名も必要とする場合は名前付き SRV レコードを使えます。形式は `_port-name._protocol.service.namespace.svc.cluster-domain` です。ここでは `_peer._tcp.ledger-peers.finance.svc.cluster.local` がピアエンドポイントのレコードを返します。通常の Service では SRV 応答は Service 名と名前付きポートを示します。どのピアに接続するか、再試行するか、どうリーダーを識別するかはアプリケーション側の責務です。

## ディスカバリのどこが失敗したか判断する

```oca-lab
{
  "id": "cka-l-3-3b-peer-discovery",
  "type": "branch",
  "title": "見つからない ledger ピアを診断する",
  "prompt": "一般の ledger Service は名前解決できますが、特定のピアがディスカバリから抜けています。各層で確認手順を選んでください。",
  "trademark": "Kubernetes 公式ドキュメントに基づくブラウザーシミュレーションです。Kubernetes は The Linux Foundation の商標です。OpenCert Academy は The Linux Foundation と提携していません。",
  "start": "answers",
  "nodes": {
    "answers": {
      "prompt": "通常のリーダー Service は ClusterIP に解決されます。ピアのアドレスが抜けている理由を調べるには何を確認しますか。",
      "choices": [
        {"label":"headless 名を照会し、その EndpointSlices を確認する","next":"ready","verdict":"best","outcome":"slice には ready が false のピアが表示されています","explain":"リーダー側の DNS 応答は別 Service のアドレスであり、この Pod の readiness やピアアドレス公開については何も示しません。"},
        {"label":"1 つのピアが見えないため CoreDNS を再起動する","verdict":"avoid","outcome":"原因はまだ不明のままです","explain":"1 つのピアが抜ける原因はワークロードの readiness かもしれません。DNS インフラを変更する前に選択されたエンドポイントを確認します。"}
      ]
    },
    "ready": {
      "prompt":"対象のエンドポイントは存在しますが Pod がまだ Ready になっていません。管理者が最初に行うべきことは何ですか。",
      "choices": [
        {"label":"Pod の readiness 条件とアプリケーションの readiness イベントを読む","verdict":"best","outcome":"起動が遅いのか readiness チェック失敗なのか区別できました","explain":"挙動を変える前に、ピアプロトコルで未準備ピアアドレスの公開が明示的に必要か確認します。"},
        {"label":"未準備のピアに通常のリーダー向けトラフィックを流す","verdict":"avoid","outcome":"クライアントがエラーを受け取る可能性があります","explain":"アドレスを公開してもリーダー要求を処理できる Ready 状態になるわけではありません。"}
      ]
    }
  }
}
```

## クライアントと同じリゾルバー環境からプローブする

[Kubernetes DNS 診断タスク](https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/dns-debugging-resolution/)は `nslookup` を実行する `dnsutils` Pod を使います。以下の読み取り専用コマンドは、そのツールを持つプローブ Pod がすでに `finance` namespace で動いている前提です。クラスタドメインはプローブの `/etc/resolv.conf` に書かれたサフィックスに置き換えてください。

```bash
kubectl -n finance get endpointslices -l kubernetes.io/service-name=ledger-peers -o yaml
kubectl -n finance exec dnsutils -- nslookup kubernetes.default
kubectl -n finance exec dnsutils -- nslookup ledger-peers.finance.svc.cluster.local
kubectl -n finance exec dnsutils -- nslookup -type=SRV _peer._tcp.ledger-peers.finance.svc.cluster.local
```

ベースライン照会でその Pod からのリゾルバーを確認します。ベースラインが成功してピア照会が失敗する場合は、正確な namespace、Service 名、クラスタドメイン、公開条件を調べます。応答に対象 Pod が含まれているのにジョブが接続できない場合は、選択されたエンドポイントポート、アプリ健全性、そのクライアントのネットワークポリシーを確認します。同じクライアントコンテキストからのアプリレベル確認で接続性を立証し、照会名、DNS 応答、一致するエンドポイントアドレス、ローカルアプリ結果をチケットに残します。クラスタ外ワークステーションで見た異なる応答は、クラスタ障害ではなく別リゾルバーを反映しているかもしれません。

ロールアウトでは、新 Pod が Ready になる前後で観測値を記録します。Pod 名、IP、readiness 理由を記録し、同じプローブからの headless 応答と比較します。新しく Ready になった Pod が EndpointSlices に載っても、リゾルバーやクライアントがキャッシュ応答を更新するまで間がある場合があります。クライアントにリトライさせるか、同じリゾルバー設定の新しいプローブで照会を繰り返します。別 namespace から同じ名前を繰り返し照会すると検索サフィックスが変わってタイミングが分かりにくくなるため、2 クライアントの報告を比較するときは完全修飾名を使います。

Service に複数の EndpointSlice がある場合は最初の 1 つだけでなく全 slice を調べます。ロールアウト中に新旧エンドポイントが混在してリーダーにエラーが出る場合は、slice 間で実効ポートと readiness 条件を比較します。名前付き `targetPort` を使う Service は、各 Pod のアプリが名前付きコンテナポートを正しく使っている限り、ロールアウト中に異なるポート番号を指しても正当です。一方のリビジョンがポート名だけ一致させてプロセスを別ポートで動かしていると、断続的なエラーが起きます。リクエスト時点でエンドポイントが利用可能だったか確認し、承認済みクライアントで応答を別に検証します。DNS レコードと readiness 条件はネットワーク宛先と可用性を表すものでプロトコル状態は表さないため、ピアのリーダー判定には別のアプリケーション確認が必要です。

:::exam-lens 各名前と解決結果を確認する
通常の Service は通常 ClusterIP に解決され、headless Service はエンドポイントレコードを公開します。それらのレコードをセレクター、EndpointSlice 条件、観測したクライアントトラフィックと比較します。
:::
