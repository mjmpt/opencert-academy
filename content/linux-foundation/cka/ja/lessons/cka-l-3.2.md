---
id: cka-l-3.2
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.2]
lang: ja
title: "NetworkPolicy: Podの選択とtrafficの許可"
summary: "podSelector、namespaceSelector、ingress/egressルール、port指定を使ってNetworkPolicyを定義します。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/network-policies/
    title: "Network Policies (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Network policies do not conflict", "Targeting a Namespace by its name", "implicitly allowed"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/declare-network-policy/
    title: "Declare Network Policy (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["access-nginx", "Define access label and test again"]
---

:::brief billing API からデータベースへのアクセスだけを許可する
請求データベースは `billing-data` で稼働しています。所有者は TCP 5432 への到達元を `billing-api` namespace 内の billing API Pod だけに制限したいと考えています。同じ namespace のメンテナンス Pod や、`development` namespace にある同ラベルの Pod は許可対象外のままにします。ポリシーを設計し、実効ルールがその要件に一致することを検証します。
:::

## 選択される Pod と分離する方向を特定する

NetworkPolicy はポリシーオブジェクトが存在する namespace 内の Pod を選択します。トップレベルの `spec.podSelector` は、トラフィックを制御する対象 Pod を特定します。ラベル指定のないセレクターはその namespace 内の全 Pod を選択します。請求データベースへの ingress を制御したい場合は、データベースの namespace にポリシーを作成しデータベース Pod を選択します。送信元 namespace のセレクターは ingress ルールのピア定義内に記述します。

ingress と egress の分離は別々です。該当する NetworkPolicy のいずれかがその方向を宣言すると、Pod はその方向で分離されます。ingress ルールが 1 つもない ingress ポリシーは許可を何も追加しませんが、別の適用ポリシーがそのトラフィックを許可している場合があります。実効的な許可集合は、その方向に適用される全ポリシーのルールの和集合です。後から作成したポリシーが既存の許可を上書きする優先順位はありません。排他的なクライアント集合を定義するために新しいポリシーを追加する前に、既存ポリシーを確認します。

新しい接続では、送信元の egress と宛先の ingress が独立して評価されます。分離されていない方向には NetworkPolicy による制限はかかりません。分離されている方向では、少なくとも 1 つの適用ルールがその接続を許可する必要があります。許可された接続に対する応答パケットは、応答専用の別ルールなしに戻れます。データベース側から新規に開始する別接続は、逆方向における新しい判定となります。

この保護は Kubernetes NetworkPolicy を強制するネットワークプラグインに依存します。オブジェクトの受理とルールの適用は異なるタイミングで行われます。ポリシーが制御するのはネットワーク層のピアとトランスポートポートです。トラフィック到達後のデータベースユーザー権限はアプリケーション認証が強制します。[Network Policies リファレンス](https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/network-policies/)では両方向の分離、強制の前提条件、Kubernetes が定義するトランスポート動作が説明されています。

## namespace ラベルと Pod ラベルの両方を必須にする

公式の [NetworkPolicy ピア例](https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/network-policies/#behavior-of-to-and-from-selectors)は、1 つのピアリスト項目に namespace セレクターと Pod セレクターを一緒に置きます。下の例ではその構造と公式の namespace 名ラベルを使います。両方のセレクターを同じピアエントリの下に配置します。送信元 Deployment の Pod テンプレートにあるラベルが、意図したライブのラベルと一致していることを確認します。

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: allow-billing-api-to-db
  namespace: billing-data
spec:
  podSelector:
    matchLabels:
      app: billing-db
  policyTypes:
    - Ingress
  ingress:
    - from:
        - namespaceSelector:
            matchLabels:
              kubernetes.io/metadata.name: billing-api
          podSelector:
            matchLabels:
              app: billing-api
      ports:
        - protocol: TCP
          port: 5432
```

`kubernetes.io/metadata.name` ラベルは Kubernetes が全 Namespace に付与する変更不可ラベルで、ラベルセレクターによる名前指定に使えます。同一ピア内の両条件が一致する必要があります。Pod セレクターだけのピアはポリシー自身の namespace 内の該当 Pod を選び、namespace セレクターだけのピアは一致した namespace 内の全 Pod を含みます。namespace と Pod のセレクターを別々のリスト項目に分けると OR 条件となり、意図した許可範囲が広がります。

この例の単一 ingress ルールは送信元制約とポート制約を組み合わせています。選択されたピアから選択されたデータベース Pod の TCP ポート 5432 への接続である必要があります。ポートは宛先リスナーを表し、クライアントの一時送信元ポートではありません。この例は、承認済みデータベース経路がポート 5432 で Pod に到達し、ネットワーク実装がその Service 経路のポリシーを想定通りに処理する前提です。データベースの通常の TLS と認証要件を保ったまま実際の Service 経路をテストします。

| 分離ラボ内の送信元 | 宛先 | このルールが追加する内容 |
|---|---|---|
| `billing-api` の `app=billing-api` ラベル付き Pod | 選択された DB Pod の TCP 5432 | ingress 許可 |
| `development` の同ラベル Pod | 選択された DB Pod の TCP 5432 | 追加なし |
| `billing-api` の別ラベル付きメンテナンス Pod | 選択された DB Pod の TCP 5432 | 追加なし |
| 正しい API Pod から別 TCP ポート | 選択された DB Pod の別ポート | 追加なし |

これらの行は例示したルール 1 つが寄与する内容を示しています。別の ingress ポリシーがここでの許可なしにいずれかの行を許可している可能性もあります。公式の ingress モデルでは、選択されたデータベース Pod は自ノードからのトラフィックも受信できます。ノードローカルのトラフィックを誤って比較対象にしないよう、アプリケーション確認は通常のワークロード Pod から実行します。

宛先を最初に分離するポリシーを導入する前に、他にどのアプリケーションが接続しているか記録します。これまで無制限の ingress に依存していたクライアントがあると、狭い許可ルールでも可用性に影響し得ます。ステージング設計で定期バックアップジョブ、別 Pod からのヘルスプローブ、許可されたメンテナンスクライアントを洗い出します。追加クライアントが必要なら、その正確な送信元ラベルと宛先ポートを合意済みポリシー集合に含めます。ルールを追加するたびに許可集合が広がります。ピアもポートも指定しない 1 つの ingress ルールは、選択 Pod に対してその方向の全ピアと全ポートを許可します。一方、サーバーを選択して ingress ルールを 1 つも書かないポリシーは許可を何も追加しません。この 2 つのマニフェスト形式は意味が異なります。

## 適用済みポリシーと関連ピアを確認する

強制機能を持つステージングクラスタと各送信元を表すフィクスチャを使います。マニフェストを保存する前に、期待する送信元と宛先のラベルを検証します。公式の [Declare Network Policy タスク](https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/declare-network-policy/#define-access-label-and-test-again)では、ラベルなしのクライアントとラベルありのクライアントからテストします。比較時は承認済みポートと手順を同一に保ちます。以下のコマンドは変更を加えずにラベルと現在の関連ポリシーを表示します。

```bash
kubectl get namespaces billing-api billing-data development --show-labels
kubectl -n billing-data get pods -l app=billing-db --show-labels
kubectl -n billing-api get pods -l app=billing-api --show-labels
kubectl -n development get pods -l app=billing-api --show-labels
kubectl -n billing-data get networkpolicies -o yaml
kubectl -n billing-api get networkpolicies -o yaml
```

レビュー済みのステージング適用後、保存されたポリシーを確認し、承認済みクライアントから期待するデータベース操作をテストします。拒否すべきケースでは新規接続でテストします。変更前に確立された既存接続への影響は実装依存であり、既存セッションが強制結果を分かりにくくする場合があります。期待通りの成功リクエストと期待通りの拒否テストの両方を記録し、データベース自身のメトリクスとアプリケーション挙動から健全性を確認します。承認済みクライアントが到達できない場合は、その namespace がすでに egress を分離しているか、そして宛先を許可するポリシーがあるかを調べます。API ワークロードの DNS や既存要件を保ちつつ、証拠が裏付ける範囲だけを変更します。

次のロールアウト後、データベースの Pod テンプレートと適用済みラベルを比較します。サーバーのトップレベルセレクターが代替 Pod に一致しなくなると、このポリシーは適用されなくなります。通常の変更検証中に、拒否すべき 2 ケースも再確認します。残す証拠では、承認済み呼び出し元が引き続き動作し、合意対象外のピアからはテスト接続を開けなかったことを示します。

:::exam-lens 選択された Pod から外側へポリシーを読む
まずオブジェクトの namespace、トップレベルセレクター、方向を確認します。ingress ピアは 1 項目内で namespace セレクターと Pod セレクターを組み合わせられます。接続を評価するときは双方の実効的な和集合を確認します。
:::
