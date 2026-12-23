---
id: cka-l-3.5
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.5]
lang: ja
title: "Ingress controllerとIngressリソース"
summary: "Ingressルール、TLS、controllerの挙動で外部HTTP trafficをroutingし、Gateway APIとの違いを説明します。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/ingress/
    title: "Ingress (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Each path in an Ingress", "longest matching path", "tls.crt"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/service/
    title: "Service (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["logical set of endpoints", "targetPort"]
  - url: https://gateway-api.sigs.k8s.io/guides/getting-started/migrating-from-ingress/
    title: "Migrating from Ingress (Gateway API)"
    checked: 2026-12-23
    expect: ["Migrating from Ingress", "HTTPRoute"]
---

:::brief 同じ HTTPS 入り口の背後で 2 つのルートを検証する
レポートチームにはダッシュボードと、完全一致パス `/reports/status` 用の別サービスがあります。どちらも同じホスト名と既存の IngressClass を使います。レビュー可能な仕様を作成し、元のホスト名とパスをテストします。変更チケットには、コントローラーが両バックエンドを正しく選択し、意図したリスナー証明書を使った証拠が必要です。
:::

## リソース、クラス、コントローラーを特定する

Ingress は HTTP または HTTPS のルーティングを記述します。ホストとパスのルール、バックエンド参照、任意の TLS 設定を持つ API オブジェクトです。Ingress controller は自身が管理するルーティングインフラを使ってその設定を実装します。`ingressClassName` を選ぶ前に、導入環境がクラスをどのコントローラーに対応付けているか確認します。受理されたマニフェストでも担当 component がなければ API 上に存在するだけになります。IngressClass はクラスタスコープです。Ingress はアプリケーションの namespace に属し、一般に同じ namespace の Service を参照します。

実装によってアドレス割り当て方式や対応機能も決まります。マネージドコントローラーは外部ロードバランサーを reconcile し、クラスタ内コントローラーは前段 Service のアドレスを報告する場合があります。導入済み実装が指定する入り口を確認します。アプリケーションに対するクラスが誤っていれば、別クラスの正常なコントローラーがあってもその Ingress が reconcile された証拠にはなりません。既定の IngressClass を設定することもできますが、このチケットでは明示的に選択して担当所有権を明確にします。

実際のデプロイ構成で要求された入り口がパブリックかプライベートかも確認します。ルーティングルールの `host` フィールドはそのホスト名宛てのトラフィックを選ぶだけで、DNS レコード作成やネットワーク到達性の確保、アプリ認証の追加を行うわけではありません。DNS 更新、証明書発行、想定クライアントの許可リストの担当者を変更チケットに記録します。パブリック経路をテストする前にアプリ所有者の承認を確認します。このステージング例では本番と同じホスト名パターンでも承認済みクライアントとアドレスを使います。

Ingress は HTTP と HTTPS をルーティングします。Service は別役割を持ち、トランスポートエンドポイントの公開や Pod 集合への接続を担います。このアプリケーションでは Ingress が HTTP ルーティングルールで Service を選び、参照された Service ポートが適格バックエンドへのネットワーク経路を選びます。Ingress を読めば Service 名とポートが分かり、Service と slice を読めば実際のバックエンド接続性の証拠が得られます。

## 2 つのバックエンドに明確なパスルールを与える

[Kubernetes Ingress リファレンス](https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/ingress/#path-types)では各パスに明示的な `pathType` と別々の Service ポートを指定しています。下の YAML はその例を、`reports` namespace の既存 2 Service と導入済みクラス `reports-ingress` に合わせたものです。参照する 2 つの Service はどちらも Service ポート 80 を公開します。TLS Secret `reports-edge-tls` は同じ namespace でクラスタの承認済み証明書プロセスが管理しており、マニフェストには Secret 名だけを書きます。

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: reports
  namespace: reports
spec:
  ingressClassName: reports-ingress
  tls:
    - hosts:
        - reports.example.com
      secretName: reports-edge-tls
  rules:
    - host: reports.example.com
      http:
        paths:
          - path: /reports/status
            pathType: Exact
            backend:
              service:
                name: reports-status
                port:
                  number: 80
          - path: /reports
            pathType: Prefix
            backend:
              service:
                name: reports-dashboard
                port:
                  number: 80
```

Prefix 一致はスラッシュ区切りのパス要素単位で評価されます。`/reports` は `/reports/` や `/reports/daily` に一致しますが、`/reports-v2` には一致しません。Exact 一致は文字通りで大文字小文字も区別されます。`/reports/status/` は記載した Exact ルールには一致しないため、ダッシュボードの Prefix ルールへ進み得ます。1 つの Ingress 内に複数の該当ルールがある場合は最長一致が優先され、長さが同じ場合は Exact が Prefix より優先されます。3 つ目のパス種別である ImplementationSpecific は一致規則をクラス実装へ委ねます。期待結果をレビューしやすくするため、明示的な標準種別を使います。

バックエンド参照を確認するときは Deployment のコンテナポートをコピーせず、Service ポートを読みます。Service が 80 を公開してコンテナの 8080 へ転送している場合、Ingress に 8080 を書くと別のポートまたは存在しないポートを参照することになります。ポート名を選ぶ場合は Service のポート項目名と一致させ、Service のターゲットから EndpointSlices、アプリケーションリスナーまで辿ります。このチケットでは両 Service について実施します。status バックエンドが使うポートは dashboard バックエンドの `targetPort` を制約しません。

| 設定ホストへのリクエスト | サンプルで期待されるルール |
|---|---|
| `/reports/status` | Exact の status ルール |
| `/reports/status/` | dashboard の Prefix ルール |
| `/reports/daily` | dashboard の Prefix ルール |
| `/reports-v2` | どちらにも一致しない |

パス一致はリライトを指定しません。ターゲットアプリが実際にどのパスで提供しているか確認します。コントローラーの注釈で表すリライト機能は実装固有です。リライトが必要な場合はサポートされ文書化された設定に頼ります。不一致時の結果は他ルールや実装の既定バックエンドに依存し得るため、テストホストに対して返されたアプリケーション識別子やルーティング結果を検証します。

## クライアント側から実際の証明書とルートを確認する

TLS 設定はホスト名と、証明書および秘密鍵を含む Secret を結び付けます。TLS 設定と host ルールにはクライアントが要求するホスト名を使います。共有リスナーでは対応している場合、TLS はホスト選択に Server Name Indication を使います。別の HTTPS ホスト名へ HTTP Host ヘッダーを送るだけでは正しい証明書を検証できません。許可されたクライアントから URL に意図したホスト名を入れてテストし、通常の信頼ストアで信頼性とホスト名検証を確認します。チケットに秘密鍵の中身を残さないでください。

```bash
kubectl get ingressclass reports-ingress
kubectl -n reports describe ingress reports
kubectl -n reports get service reports-status reports-dashboard
kubectl -n reports get endpointslices -l kubernetes.io/service-name=reports-status
curl --max-time 5 --resolve reports.example.com:443:192.0.2.40 https://reports.example.com/reports/status
curl --max-time 5 --resolve reports.example.com:443:192.0.2.40 https://reports.example.com/reports/daily
```

文書用の予約アドレスを割り当てられたステージングアドレスに置き換えてください。DNS 上書きにより、DNS 切り替え前に既知エンドポイントを期待ホスト名でテストできます。公開後は通常の DNS 経路でも実行します。意図アドレスに解決できるのに TLS ハンドシェイクが失敗する場合はリスナー証明書と信頼経路を調べます。TLS は成功するのに status ルートがダッシュボードへ届く場合は、ホスト、パス、コントローラーに適用された設定を調べます。片方のバックエンドだけエラーを返す場合は、その Service と slice を確認し許可された内部ヘルスリクエストと比較します。受理された Ingress だけでは、バックエンドアプリが起動済みであることも、公開アドレスが想定クライアントから到達可能であることも証明しません。

正確な要求パス、HTTP ステータス、2 つのバックエンドを区別する応答詳細を記録します。テストクライアントがリダイレクトを自動追従すると最初の応答を返したルールが隠れ得るため、アプリやコントローラーがリダイレクトする場合は最初の応答を別に調べます。その後、許可された経路で期待するクライアントワークフローを続行します。

## 移行中に挙動を測定可能に保つ

[Gateway API 移行ガイド](https://gateway-api.sigs.k8s.io/guides/getting-started/migrating-from-ingress/)は Ingress ルーティングから Gateway および HTTPRoute への対応を説明しています。実装を変える前にホスト、パス、TLS 要件、バックエンドポート、コントローラー固有オプションを記録します。置き換え先のルートでは必要な挙動を意図的に保持します。元のテストパスと不一致パスを移行前後のチェックに使います。プラットフォームチームが各エンドポイントの担当コントローラーを判別できるよう、現在の IngressClass とアプリケーション所有権もチケットに含めます。

:::exam-lens クラス、要求ホスト、パス種別、バックエンドポートを検証する
コントローラーの入り口とルールの背後にある Service を区別します。コントローラーが Ingress を reconcile した後に、選択したホストに対して期待するユーザーリクエストと証明書を検証します。
:::
