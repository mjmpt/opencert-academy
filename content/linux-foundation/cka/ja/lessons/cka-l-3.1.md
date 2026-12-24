---
id: cka-l-3.1
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.1]
lang: ja
title: "Pod間の接続性とcluster network model"
summary: "container、Pod、Serviceのtraffic pathを追跡し、クライアントが依存できるaddressを検証します。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/
    title: "Services, Load Balancing, and Networking (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["without the use of proxies or address translation"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/workloads/pods/
    title: "Pods, networking (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["share an IP address and port space"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/service/
    title: "Service (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["ephemeral resources", "logical set of endpoints"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-application/debug-service/
    title: "Debug Services (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Does the Service work by IP?", "Are the Pods working?"]
---

:::brief ワーカーが廃止済み Pod のアドレスにまだ接続している
リリース中に reporting API が別ノードへ移動しました。ワーカーは昨日の Pod から保存したアドレスへの接続を試み続けています。API の新しいサイドカーはループバック経由でアプリケーションへ到達できます。該当ネットワーク経路上のクライアントとリスナーを特定し、バックエンドへの直接リクエストと Service リクエストを比較し、レプリカ変更後の復旧を検証します。
:::

## Pod ネットワーク名前空間と Kubernetes namespace を区別する

コンテナは所属する Pod のネットワーク名前空間に参加します。同じ Pod 内の別コンテナも同じネットワーク名前空間を使います。これには Pod のアドレス、ネットワークインターフェース、ポート空間が含まれます。サイドカーとアプリケーションが同じ Pod で動いているなら、サイドカーは `127.0.0.1` のリスナーへリクエストを送れます。その Pod 内で 2 つのコンテナが同じアドレス、プロトコル、ポートにバインドしようとすると、通常同じソケットを奪い合います。別々の通常の Pod ならそれぞれポート 8080 にバインドできます。

Kubernetes の namespace は API オブジェクトを整理し、Service セレクターなどの操作範囲を区切るものです。namespace 内の全 Pod に共通のループバックインターフェースを作るわけではありません。同じ Kubernetes namespace のままサイドカーを別 Pod に分離すると、ワーカーとサイドカーはループバックで互いのコンテナに到達できなくなります。到達可能なネットワークアドレスと、そのアドレスで待受するリスナー設定が必要です。

移動を解釈する前に、プロセスが実際にどこへバインドしているか確認します。Pod ローカルのループバックだけに設定されたアプリケーションは、別 Pod から呼び出す場合に明示的なリスナーと承認済みネットワーク経路が必要になります。

ループバックを証拠に使う前に、適用済みの Pod を確認します。ループバック専用の別リスナーを持っている場合があります。Pod IP 宛てのトラフィックは独立してテストします。`hostNetwork: true` の Pod はノードのネットワーク名前空間を使い、ノード上の他プロセスとポートを共有し得ます。このモードは component が本当に必要とし環境が許可する場合のみ使います。[Pod ネットワークのリファレンス](https://v1-37.docs.kubernetes.io/docs/concepts/workloads/pods/#pod-networking)は通常の Pod 内通信を説明しています。

## バックエンドアドレスと安定した Service 経路を区別する

[Kubernetes ネットワークモデル](https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/#the-kubernetes-network-model)では、通常の Pod は対応するアドレスファミリごとにアドレスを持ち、Pod ネットワークはすべてのコンテナをノードポートへマップすることなく別ノードの Pod 間でルーティングできます。接続性はネットワーク実装が提供します。Pod のネットワークアイデンティティを保ちつつ、ノード間でルーティングリンクやトンネルを使うことができます。NetworkPolicy やインフラ側の制御により特定クライアントの通信を制限でき、IP がクラスタ外から到達可能である必要はありません。

代替 Pod には別のアドレスが割り当てられる場合があります。既存 Pod 内の 1 コンテナの再起動は新しい Pod への置き換えなしに起こり得ます。Pod UID、ノード配置、現在の Pod IP、コンテナ再起動回数は別の証拠として扱います。同じ Pod 名が 2 回見えても同じ Pod と決めつけず UID を確認します。controller によっては置き換え後に予測可能な名前を再利用します。

通常の ClusterIP Service は、選択されるバックエンドが入れ替わってもクラスタ内で安定したアドレスと DNS 名を提供します。`targetPort` はバックエンドリスナーに対応し、Service ポートは呼び出し元が使うポートです。Service のセレクターは同一 namespace 内の Pod ラベルに一致します。ネットワークが許可すれば別 namespace のワーカーも完全修飾名で Service を呼び出せます。どの Pod が応答するかが変わっても、通常変化するのは関連 EndpointSlices であり、ワーカーに設定した名前ではありません。

| チケット内の接続 | 宛先アドレス | 得られる証拠 |
|---|---|---|
| 同一 Pod 内のサイドカーからアプリ | アプリのリスナーポート上のループバック | 共有名前空間内でアプリが応答する |
| ワーカーから現在のバックエンド | Pod IP と解決済みバックエンドポート | 特定の遠隔プロセスとテストした Pod 経路が応答する |
| ワーカーから ClusterIP Service | Service IP または Service DNS 名と Service ポート | そのクライアント経路で名前解決と転送が機能する |
| クラスタ外のクライアント | デプロイで承認された入り口 | クラスタ境界と公開ルートがそのリクエストを処理する |

:::predict 2 つのレポート用 Pod がポート 8080 を使います。1 つのノード上で両方が正常に動けるのに、1 つの Pod 内の 2 コンテナでは同じポートが競合し得るのはなぜですか。
別々の Pod はそれぞれネットワーク名前空間と Pod IP を持つため、どちらもポート `8080` を使用できます。同じ Pod のコンテナは IP アドレスとポート空間を共有します。同じアドレスとポートで待ち受けようとすると、後から起動するコンテナはバインドに失敗することがあります。
:::

## 公式の hostnames 接続確認を応用する

[Debug Services の手順](https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-application/debug-service/#are-the-pods-working)は、Service 転送の問題とみなす前に個別バックエンドを直接テストします。このチケットでも、`curl` を含む許可されたワーカーから同じ比較を行います。サンプルの Pod とアドレスは説明用です。先に実際の Pod と Service のアドレスを取得し、API から Service ポートと対応する slice ポートを読み取ります。

```bash
kubectl -n reports get pods -l app=reports-api -o wide
kubectl -n reports get service reports-api
kubectl -n reports get endpointslices -l kubernetes.io/service-name=reports-api -o yaml
kubectl -n workers exec report-worker -- curl --max-time 4 -fsS http://10.244.2.17:8080/health
kubectl -n workers exec report-worker -- curl --max-time 4 -fsS http://reports-api.reports.svc.cluster.local:80/health
```

この例では直接アドレスに IPv4 を使い、クラスタ DNS ドメインを `cluster.local` と想定しています。URL 内の IPv6 リテラルには角括弧が必要です。チケットの Service ポートは 80、選択された Pod のリスナーは 8080 です。宛先とリクエスト経路の両方を同時に変えると想定外の結果の原因を切り分けにくくなります。2 つのテストでは同じヘルスパスとプロトコルを使い、エンドポイントがクライアントアイデンティティと Service レベルの HTTP ホスト設定を許可することを確認します。

バックエンド経路は応答するのに Service トラフィックが失敗する場合は、slice 選択、Service ポート、Service 転送経路を確認します。Service IP は機能するのに完全修飾 Service 名が失敗する場合は、そのワーカーからの名前解決を確認します。Pod IP での失敗では、リスナー、ネットワークポリシー、Pod ルーティングが原因候補に残ります。1 つのバックエンドへの成功だけでは全 CNI 経路やこの Service の別バックエンドまで検証できません。事象がノード固有に見える場合は、影響ノードと同等ノードの両方のクライアントから同じ証拠を集め、ラベルとアドレスを記録します。

## 通常のリリースを通じて安定したディスカバリを検証する

ワーカーの設定を意図した Service 名とポートに更新します。修正後のワーカーが既知のリクエストを送ることを確認し、応答とアプリケーション記録を以前の失敗例と比較します。次の承認済みテストロールアウトで、Service アドレスが安定している間に新旧の Pod 名、UID、エンドポイントがどう変わるかを観察します。エンドポイント構成が変わった後に再検証します。古いアドレスが別 Pod へ再割り当てされ得るため、確認済みのバックエンド IP を恒久設定に残すと後から無関係なリスナーに接続する危険があります。診断メモでは現在のバックエンドアドレスに時刻とオブジェクト識別子を添えます。

クライアントが単一の Service アドレスではなくレプリカごとのアイデンティティを必要とする場合は、公式ドキュメントにある headless Service の挙動を設計候補にします。これは別のディスカバリ契約でありバックエンドアドレスを返せます。このチケットでは Ready などの reporting API レプリカも同じリクエストを処理できるため、通常の ClusterIP Service が適しています。

:::exam-lens テスト対象の経路に合う宛先を選ぶ
ループバックは Pod 内接続を検証します。現在の Pod アドレスは 1 つのバックエンドを確認します。このアプリケーションでクライアントが向くべき宛先は Service 名とポートです。
:::
