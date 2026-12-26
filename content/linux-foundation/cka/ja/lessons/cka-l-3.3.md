---
id: cka-l-3.3
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.3]
lang: ja
title: "Service の公開方法を選ぶ。ClusterIP、NodePort、LoadBalancer"
summary: "ClusterIP、NodePort、LoadBalancer Serviceでworkloadを公開し、到達範囲の違いを理解します。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/service/
    title: "Service (Kubernetes)"
    checked: 2026-12-23
    expect: ["Service abstraction enables this decoupling"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/cluster-administration/networking/
    title: "Cluster Networking (Kubernetes)"
    checked: 2026-12-23
    expect: ["networking"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/access-application-cluster/service-access-application-cluster/
    title: "Use a Service to Access an Application in a Cluster (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["kubectl expose deployment hello-world", "NodePort"]
---

:::brief 一時的な連携パートナーにサービスアクセスが必要になった
receipts チームは Kubernetes 上で API を運用しています。他のアプリケーションはすでにクラスタ内から到達できます。移行チームが短期テストのため制御されたネットワークからのアクセスを求めており、プラットフォーム責任者は将来ロードバランサーが必要になったときに何が変わるか尋ねています。公開方式を選ぶ前に、アプリケーションポート、Service ポート、外部入り口を辿って確認します。
:::

## 誰がアプリケーションへ到達する必要があるか決める

Pod IP アドレスはロールアウトや復旧の際に変化します。Service は特定の Pod に寿命が依存しないアドレスとポートを呼び出し元へ提供します。セレクター付き Service では、Kubernetes が EndpointSlices を通じて同一 namespace 内の該当 Pod を関連付けます。ロールアウト中に選択バックエンドが入れ替わっても Service 名は同じままです。Service はラベルを読んで候補を探し、エンドポイントを使ってアドレスを見つけます。正しそうなセレクターでも、未準備の Pod や期待ポートで待受していないコンテナを選ぶことがあります。

通常のクラスタ内アクセスで要件を満たす場合は `ClusterIP` を使います。仮想の ClusterIP を提供し、既定の `type` です。NodePort Service も ClusterIP を持ち、同じ Service を対象ノードアドレス上の指定ポートで公開します。control plane は設定された範囲から空きポートを割り当てられます。公式の既定範囲は 30000 から 32767 ですが、運用者は別範囲を設定できます。到達性はネットワーク経路、ファイアウォールルール、クラスタが NodePort に使うアドレスに依存します。

`LoadBalancer` は実装に対して Service 用のロードバランシング準備とステータス公開を要求します。通常クラウドプロバイダーや導入済みコントローラーが関与します。適切な構成では LoadBalancer Service がプライベートアドレスを受け取ることもあります。公開範囲をパブリックと説明する前にプロバイダーと設定を確認します。一部の実装はロードバランサー背後で割り当て済みノードポートを使いますが、Pod へ直接ルーティングできる互換実装ではその割り当てを無効にすることもできます。クラスタに動作する実装がなければ、Service オブジェクトだけでは外部アドレスを用意できません。

| 種別 | 典型的なクライアント入り口 | 記録する証拠 |
|---|---|---|
| `ClusterIP` | クラスタ内からの Service DNS 名と Service ポート | ClusterIP、セレクター、EndpointSlices、承認済みクライアント Pod からのリクエスト |
| `NodePort` | 許可されたノードアドレスと割り当て済みノードポート | `spec.ports[*].nodePort`、ノードアドレス、許可されたネットワーク経路、代表的なリクエスト 1 件 |
| `LoadBalancer` | プロバイダー割り当てのアドレスまたはホスト名と公開ポート | `status.loadBalancer.ingress`、コントローラーまたはプロバイダーの証拠、該当する場合はバックエンド健全性 |

:::predict Service はポート 80 で待ち受け、アプリケーションコンテナはポート 8080 で待ち受け、割り当てられたノードポートは 30007 です。クラスタ内呼び出し元はどのポートを使いますか。承認された外部 NodePort 呼び出し元はどのポートを使いますか。
クラスター内の呼び出し元は Service 名または ClusterIP のポート `80` を使います。許可された外部クライアントは到達可能なノードのアドレスとポート `30007` を使います。コンテナのポート `8080` は転送先です。
:::

## 公式 NodePort 例で 3 つのポートを対応付ける

下の例は [Kubernetes Service リファレンスの NodePort マニフェスト](https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/service/#type-nodeport)を応用したものです。公式のサンプルノードポートを使い、名前と Service ポートをチケットに合わせ、名前付きアプリケーションポートを指定しています。`receipts` namespace のワークロードは Pod に `app.kubernetes.io/name: receipts-api` ラベルを付け、TCP ポート 8080 に対応する `http` というコンテナポートを宣言し、そのポートで待受するプロセスを動かす必要があります。自分で管理する練習用クラスタで試してください。静的ノードポートはクラスタ設定範囲内で空いている必要があります。

```yaml
apiVersion: v1
kind: Service
metadata:
  name: receipts
  namespace: receipts
spec:
  type: NodePort
  selector:
    app.kubernetes.io/name: receipts-api
  ports:
    - name: web
      port: 80
      targetPort: http
      nodePort: 30007
```

内部アプリケーションはポート 80 の Service エンドポイントを使います。承認されたノードアドレスでは NodePort 経路にポート 30007 を使います。エンドポイントポートは一致した各 Pod の `http` に対応する番号へ解決されます。Service が `targetPort` を省略すると Kubernetes は `port` の値を使います。名前付き `targetPort` は、ワークロードのリビジョン間でポート名を保ったまま待受番号が変わる場合に便利です。コンテナポートの宣言や命名だけではアプリケーションは待受を開始しません。エンドポイントがあるのに接続が拒否される場合は、プロセスまたは成功リクエストを確認します。

新しい内部専用デプロイでは `type: ClusterIP` を使い `nodePort` を省きます。移行テストはその一時アクセスに承認されたネットワーク経路で行います。LoadBalancer では対応プロバイダー構成を選び、報告されたアドレスとプロバイダーステータスの両方を確認します。ラボの [Service アクセスタスク](https://v1-37.docs.kubernetes.io/docs/tasks/access-application-cluster/service-access-application-cluster/)では `kubectl expose` で既存 Deployment を公開する方法も示されています。新規 Service に使う際は、先に使用するラベルとポートを確認します。上記のマニフェストはそれらの対応をレビューしやすく保ちます。

## バックエンド経路とクライアントネットワーク経路を独立に検証する

設定済みの `kubectl` context から以下の読み取り専用診断コマンドを使います。名前とセレクターは例示と共通です。クラスタ内クライアントプローブはポート 80 の Service 名へ到達する必要があります。クラスタドメインは環境により異なります。短縮 Service 名はクライアント Pod の namespace 内で解決され、namespace 修飾名 `receipts.receipts` は通常のリゾルバー設定で別 namespace からも使えます。

```bash
kubectl -n receipts describe service receipts
kubectl -n receipts get pods -l app.kubernetes.io/name=receipts-api -o wide
kubectl -n receipts get endpointslice -l kubernetes.io/service-name=receipts -o yaml
kubectl -n receipts get service receipts -o jsonpath='{.spec.ports[0].nodePort}{"\n"}'
```

最初に Service 種別、セレクター、ポートマッピングを確認します。Pod セレクター照会が空ならラベルまたは namespace の問題を示唆します。Pod は一致しているのに EndpointSlice に利用可能な宛先がない場合は、readiness、終了処理、名前付き `targetPort` を確認します。宛先は正常に見えるのに承認済みノードネットワークからのリクエストが失敗する場合は、クラスタ内リクエストと比較します。内部が成功し外部が失敗するなら、ラベルやコンテナイメージを変える前にファイアウォールルール、対象ノードアドレス、上流ルートを確認します。

どの接続が失敗したか記録します。クラスタ内クライアントの DNS 失敗はリクエストが Service に届く前に起こり得ます。名前解決後のタイムアウトはルーティングやパケットフィルタなど別原因があり得ます。別のアプリケーションからの応答は、ネットワーク層では機能していてもラベルが広すぎることを示唆します。各エンドポイントアドレスを意図した Pod のラベルとアプリ応答と比較します。このチケットでは receipt API が Service ポートで自身のヘルスまたはテスト応答を返すことで、接続性を期待バックエンドに結び付けられます。

[公式例](https://v1-37.docs.kubernetes.io/docs/tasks/access-application-cluster/service-access-application-cluster/#creating-a-service)ではノードアドレスを使って選択された NodePort を確認します。承認済みの練習用ノードでも繰り返し、実際の移行クライアントが到達できるアドレスと比較します。externalTrafficPolicy が Local の場合、ローカルエンドポイントを持たないノードはトラフィックを処理しないことがあります。1 回の応答が全ノードに当てはまると仮定せず、実際に使ったノードとポートを記録します。連携にプライベート経路 1 本しか不要なら、受け入れる経路を記録して期待クライアントネットワークから範囲をテストします。

:::exam-lens 公開方式、セレクター、ポートを区別する
クライアントの入り口に合った Service 種別を選びます。どの Pod がセレクターに一致し、どのエンドポイントポートが使えるか確認します。保存されたクラスタ状態と、適切な内部および外部ネットワークからのリクエストを比較します。
:::
