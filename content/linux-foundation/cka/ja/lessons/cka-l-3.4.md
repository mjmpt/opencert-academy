---
id: cka-l-3.4
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.4]
lang: ja
title: "Gateway API: Ingressを超えたHTTP routing"
summary: "GatewayClass、Gateway、HTTPRouteリソースを使い、委譲や優先順位を含めたingress trafficをモデル化します。"
sources:
  - url: https://gateway-api.sigs.k8s.io/guides/user-guides/multiple-ns/
    title: "Gateway API"
    checked: 2026-12-23
    expect: ["Cross-Namespace routing"]
  - url: https://gateway-api.sigs.k8s.io/reference/api-types/referencegrant/
    title: "ReferenceGrant (Gateway API)"
    checked: 2026-12-23
    expect: ["ReferenceGrant"]
  - url: https://gateway-api.sigs.k8s.io/guides/user-guides/traffic-splitting/
    title: "Traffic splitting (Gateway API)"
    checked: 2026-12-23
    expect: ["relative weights"]
  - url: https://gateway-api.sigs.k8s.io/reference/api-spec/
    title: "Gateway API specification"
    checked: 2026-12-23
    expect: ["ResolvedRefs", "RefNotPermitted"]
---

:::brief ステージングのリスナーを 1 つのアプリケーション namespace と共有する
プラットフォームチームは `edge` namespace に Gateway を所有しています。レポートチームは `reports` namespace に HTTPRoute と Service を所有しています。ルートは `reports.example.com` の `/reports` 配下のリクエストを受け付ける必要があります。プラットフォームチームは他 namespace のルートをそのリスナーへ付けたくないと考えています。リソースのアタッチと設定アドレス経由のアプリケーションリクエストの両方を検証します。
:::

## Gateway API オブジェクト間で所有権を辿る

Gateway API は拡張リソースを使用します。これらのマニフェストを使う前に、環境が Gateway API リソースを提供し互換実装を持つことを確認します。CustomResourceDefinition は API に型を追加するだけです。Gateway controller が対応クラスのリソースを監視し、ルーティングのデータプレーンを設定します。型を導入しただけではルートを reconcile する実装が存在しません。クラスタ向けに文書化されたクラスを読み、選択前にステータスを確認します。

GatewayClass はクラスタスコープのリソースです。コントローラー名を通じて実装を識別し、コントローラー固有の設定を公開できます。namespace スコープの Gateway はそのクラスを参照し、リスナーのポート、プロトコル、ホスト名、アタッチを許可するルート種別や namespace を記述します。namespace スコープの HTTPRoute は親 Gateway と HTTP マッチおよび転送ルールを宣言します。バックエンドは通常の Service で構いません。この分離により、プラットフォームチームは各アプリケーション担当者にリスナー変更権限を渡さずにルート変更を委譲できます。

ルート所有者は Route を作る前にプラットフォーム所有者から Gateway namespace、リスナー名、許可ホスト名を受け取ります。これらの値はアプリケーションのアクセス契約の一部です。プラットフォーム所有者は実装がそのリスナーで HTTPRoute をサポートすることを確認します。後から 2 つ目のリスナーを追加する場合、必要に応じて parentRefs の `sectionName` を明示し続けます。これによりレビュー時に選択リスナーが見えやすくなり、他アプリは成功しているのに特定ルートだけ失敗するときにステータス確認箇所が明確になります。

クラスタに複数の Gateway がある場合、最初に意図したクラスとリスナーを持つ Gateway のアドレスと namespace を特定します。共有実装でも別構成の入り口を複数プロビジョニングできるため、別ゲートウェイアドレスへの成功ではこのリスナーやルートを検証できません。元のクライアントホスト名をリスナーおよび HTTPRoute のホスト名と比較します。

## namespace を跨いで承認済みリスナーにアタッチする

下のマニフェストは公式の [Cross-Namespace routing](https://gateway-api.sigs.k8s.io/guides/user-guides/multiple-ns/) 例を応用したものです。明示的なリスナー許可と HTTPRoute の親参照を使い、このフィクスチャ用のステージング HTTP リスナーを定義しています。`edge` と `reports` の namespace、例示の `shared-gateway-class`、Service ポート 8080 の Service `reports-api` が存在する前提です。実際のステージング環境では導入済みで承認済みのクラスを使ってください。

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata:
  name: shared-gateway
  namespace: edge
spec:
  gatewayClassName: shared-gateway-class
  listeners:
    - name: reports-http
      protocol: HTTP
      port: 80
      hostname: reports.example.com
      allowedRoutes:
        namespaces:
          from: Selector
          selector:
            matchLabels:
              kubernetes.io/metadata.name: reports
---
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: reports
  namespace: reports
spec:
  parentRefs:
    - name: shared-gateway
      namespace: edge
      sectionName: reports-http
  hostnames:
    - reports.example.com
  rules:
    - matches:
        - path:
            type: PathPrefix
            value: /reports
      backendRefs:
        - name: reports-api
          port: 8080
```

親参照は Gateway の namespace とリスナーセクション名を指定します。リスナー側は独立して、セレクターに一致する namespace からの Route だけを許可します。両方の設定が重要です。所有者がリスナー名を変えると元の `sectionName` は選択できません。namespace がセレクター外なら、正しく書かれた親参照でもアタッチできません。HTTPRoute とリスナーのホスト名は重なる必要があります。`/reports` の PathPrefix は `/reports/health` のようなパスにセグメント単位で一致し、`/reports-extra` には一致しません。バックエンドポートは Service ポートであり、別のアプリケーション `targetPort` へ転送される場合があります。

この Route は同一 namespace 内のバックエンドを参照しています。もしチームが Service を別 namespace へ移す場合は、Service の namespace 側にある [ReferenceGrant](https://gateway-api.sigs.k8s.io/reference/api-types/referencegrant/) が、その Route 種別と送信元 namespace からの参照を許可しているか確認します。リスナーの受け入れ制御は Gateway への Route アタッチを規定し、ReferenceGrant はクロス namespace バックエンドなど対応種別のオブジェクト参照を規定します。レビューでは両方を分けて確認します。範囲が広すぎる grant はこのアプリケーションに不要な参照まで許可し得ます。

マッチ条件とバックエンドでは観測結果が異なります。バックエンド名を変えると、マッチしたリクエストが別の正常アプリケーションへ届き得ます。プレフィックスを誤ると一致しなくなるか、より具体的な別ルートが処理します。リクエストのホスト名とパス、選択された親、返されたアプリケーション識別子を記録します。パス書き換えが必要な場合は実装のフィルタ対応を確認して明示的に設定します。プレフィックス一致は適用ルールを決めるだけで、転送前にプレフィックスを自動削除するわけではありません。

:::predict Gateway は reports からのルートを受け入れますが、HTTPRoute は古いリスナー名を選択しています。最初にどのオブジェクトフィールドを比較しますか。
`HTTPRoute.spec.parentRefs[].sectionName` と、対象 Gateway の `spec.listeners[].name` を比較します。親参照の Gateway 名と名前空間を確認し、HTTPRoute のステータスにあるその親の `Accepted` 条件を確認します。
:::

## ステータスを読み意図したリクエストを送る

レビュー済みのステージング適用後、Gateway のリスナーステータスと、選択した親に対する HTTPRoute ステータスを確認します。[Gateway API 仕様](https://gateway-api.sigs.k8s.io/reference/api-spec/)に記載された条件を使い、`observedGeneration` が現在のリソースと一致することを確認します。古い成功状態は変更前の結果かもしれません。Route が受理されていてもルールの参照解決に失敗することがあるため、`Accepted` と `ResolvedRefs` の両方を理由とメッセージ込みで読みます。Service 不在と権限不足のクロス namespace バックエンドでは必要な修正が異なります。Gateway の公開アドレスと `Programmed` 条件を確認し、実際のアプリケーションリクエストで設定パスが応答することを検証します。

```bash
kubectl get gatewayclass shared-gateway-class
kubectl -n edge get gateway shared-gateway -o yaml
kubectl -n reports get httproute reports -o yaml
kubectl -n reports get service reports-api
kubectl -n reports get endpointslices -l kubernetes.io/service-name=reports-api
curl --max-time 5 --resolve reports.example.com:80:192.0.2.40 http://reports.example.com/reports/health
```

`curl` コマンドのアドレスは文書用の予約アドレスです。ステージングリスナーに割り当てられた実際の IPv4 アドレスに置き換えてください。URL にホスト名を残すことで意図したバーチャルホストを検証できます。リスナーが HTTPS を使う場合は、期待ホスト名と信頼された証明書で検証します。バックエンド Service への直接応答だけでは、Gateway がルートにマッチしたことを示せません。期待する応答とどのバックエンドが処理したかを記録します。負例パスの `/reports-extra` はこのルールに当たるべきではありませんが、リスナーに別ルートがあるかもしれません。単一の既定ステータスコードに頼らずバックエンドに基づいて結果を帰属させます。

Gateway にアドレスがあり Route の Service 参照も解決している場合は、その Service に適格なエンドポイントがあるか調べます。参照解決は参照先の存在と妥当性を示すだけで、バックエンド Pod の Ready 状態やリクエスト成功まで保証しません。正常に動いている Gateway リスナーを変更する前に、Service のポートマッピングとアプリケーションの readiness を比較します。

## 基本ルートが動いてから重み付き更新を計画する

公式の [Traffic splitting ガイド](https://gateway-api.sigs.k8s.io/guides/user-guides/traffic-splitting/)は、1 つのマッチルール配下の複数 backendRefs に重みを設定します。健全な 2 つの Service 間で重みを 9 と 1 にすると相対配分は 90% と 10% になります。1 回のリクエストでは配分を確認できません。各バックエンドが到達可能か確認し、ステージングで代表的なサンプルを集め、アプリケーションのバージョンやリクエスト証跡で振り分け先を確認します。ロールバック時は意図したルールを復元し、最新ステータスと実際の応答を再検証します。

:::exam-lens クラス、リスナー、アタッチ、バックエンドを検証する
担当する実装を特定し、HTTPRoute が指名するのと同じ親とリスナーを確認します。ステータス条件と実際のホスト・パスへのリクエストはそれぞれ別の証拠です。
:::
