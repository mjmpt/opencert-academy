---
id: ckad-l-5.2
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-5.2
lang: ja
title: Serviceを通じたアプリケーションの公開とトラブルシューティング
summary: Serviceを使って安定したサービス検出を行い、エンドポイント、セレクター、ポートの障害を追跡します。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/services-networking/service/
  title: Service (Kubernetes)
  checked: '2026-12-12'
  expect:
  - a method for exposing a network application
- url: https://kubernetes.io/docs/tasks/access-application-cluster/connecting-frontend-backend/
  title: Connecting Frontend to Backend (Kubernetes)
  checked: '2026-12-12'
  expect:
  - frontend exposes the backend using nginx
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
小売チームが、レプリカを3つ持つチェックアウトアプリケーションをデプロイしています。ロールアウト中にPodへ新しいIPアドレスが割り当てられますが、内部クライアントは設定ファイルに保存された古いPodアドレスを参照し続けています。オンコールの管理者には、クラスター内で安定して使えるエンドポイントが必要です。また、現在Serviceに利用可能なバックエンドがない理由を特定する必要があります。修復では、Podが置き換えられてもアプリケーションのポートマッピングを維持しなければなりません。
:::

## 知っておくべきこと

### Serviceはクライアントに安定したエンドポイントを提供します

Kubernetes Serviceは、バックエンドの論理的な集合と、それらにアクセスする方法を定義します。一般的なセレクター方式のServiceでは、Kubernetesが一致するPodを継続的に評価し、そのバックエンドアドレスをEndpointSliceに記録します。クライアントは個々のPodアドレスを追跡する代わりに、Service名と公開ポートを使います。これにより、クライアントの設定をレプリカ数やPodの置き換えから切り離せます。

Serviceオブジェクトがアプリケーションにポートで待ち受けさせるわけではありません。コンテナプロセスが想定されるポートにバインドし、Serviceのtarget portがそのリスナーにつながっている必要があります。一致するPodがない有効なServiceは存在できますが、そのEndpointSliceには準備完了状態のバックエンドアドレスが含まれない場合があります。Serviceオブジェクトがあることをアプリケーションに到達できる証拠と見なさず、選択、準備状態、ポートマッピングを個別に診断してください。

同じNamespace内では、クライアントは通常Service名でServiceにアクセスできます。Namespaceをまたぐクライアントは、Service名とNamespaceを含む完全修飾DNS名を使います。Cluster DNSは、通常のClusterIPタイプでは名前をServiceの仮想IPに解決します。DNS名前解決とアプリケーション通信の成功は別々に確認します。名前が解決しても、宛先にエンドポイントがなかったり、アプリケーションが要求を拒否したりすることがあります。

### Serviceタイプは公開方法を表します

`ClusterIP`はデフォルトのタイプで、クラスター内部に仮想IPを公開します。Pod間のアプリケーション通信に適しています。`NodePort`は各Node上にポートを公開し、クラスターServiceの機能も利用します。`LoadBalancer`は、環境で利用可能な実装を通じて外部ロードバランサーを要求します。外部での具体的な動作は、クラスターのプロバイダーやロードバランサー実装によって異なります。`ExternalName`はDNSを通じてService名をDNS名に対応付け、選択したPodにトラフィックをプロキシしません。

接続する必要があるクライアントに応じてタイプを選択してください。アプリケーションPodだけが使うデータベースには、通常、内部向けのClusterIPが適しています。外部クライアントからのアクセスが必要なサービスでは、サポートされている環境でLoadBalancerを使う場合があります。NodePortは特定の環境で利用できますが、Nodeポートの公開はアプリケーション認証やネットワーク制御の代わりにはなりません。ヘッドレスServiceは`clusterIP: None`を設定して仮想IPを使わず、DNSからバックエンドアドレスを返します。これはピア検出でよく使われます。一般的な単一の仮想エンドポイントとは異なる動作をします。

### セレクターとポートが抽象化をPodにつなぎます

セレクターはPodのラベルに一致します。セレクターの不一致は、バックエンドが空になる最も一般的な原因の一つです。Deployment名や以前のマニフェストで使ったと記憶しているラベルに頼らず、Serviceのセレクターと実際のラベルを比較してください。準備状態も重要です。通常のServiceトラフィックに使うエンドポイントはPodの準備状態に関連付けられているため、ラベルが一致していてもアプリケーションが未準備なら、利用可能なバックエンドがないことがあります。

Serviceの`port`は、クライアントがServiceに接続するときに使うポートです。`targetPort`は各バックエンドPod上の宛先ポートで、省略するとServiceのポートがデフォルトになります。`protocol`のデフォルトはTCPです。任意の`nodePort`はNodePortおよびLoadBalancerでの公開に適用され、クラスターの仕様に従って割り当てるか指定します。名前付きtarget portを使うと、Serviceから名前付きコンテナポートを参照できるため、デプロイ間のポートマッピングを明確にできます。

たとえば、Webプロセスがコンテナポート8080で待ち受けている場合でも、クライアントはServiceポート80に接続できます。Serviceは`port: 80`から`targetPort: 8080`へトラフィックを転送します。これらのフィールドを混同すると、エンドポイントが存在していても接続に失敗します。Service YAMLだけでなく、プロセスのリスナーとコンテナポートの宣言も確認してください。`containerPort`の宣言はポートを記述するものであり、それ自体がリスナーを起動するわけではありません。

### EndpointSliceは診断に役立つ証拠です

EndpointSliceはServiceに関連付けられたネットワークエンドポイントを表し、エンドポイント数が多い場合、従来の単一のEndpointsオブジェクトよりも適切に拡張できます。トラフィックを診断するときはEndpointSliceを確認してください。スライスがない場合やアドレスがない場合は、ServiceのセレクターとNamespaceを確認します。アドレスがあっても準備状態の条件が未準備を示す場合は、Podの準備状態とアプリケーションのヘルス状態を確認します。準備完了のアドレスがある場合は、次にtarget port、リスナー、NetworkPolicy、DNS、クライアントプロトコルを調査します。

セレクターを持たないServiceは、クラスター外のバックエンドを含む適切な設計で、手動管理のEndpointSliceと組み合わせて使用できます。この構成では、運用担当者がエンドポイントデータを維持する必要があります。一致するPodからKubernetesがエンドポイントを導出するセレクター駆動のServiceとは異なります。セレクターのないServiceがPodのエンドポイントを自動検出することは期待しないでください。

## 実際の動作

チェックアウトPodには`app: checkout`が付与され、TCP 8080で待ち受けています。ポート80の内部Serviceを作成し、target port 8080へ転送します。

```yaml
apiVersion: v1
kind: Service
metadata:
  name: checkout
  namespace: retail
spec:
  type: ClusterIP
  selector:
    app: checkout
  ports:
    - name: http
      protocol: TCP
      port: 80
      targetPort: 8080
```

オブジェクト、セレクターに現在一致するPod、EndpointSliceを確認します。その後、イメージで利用可能なツールを使い、クライアントPodから名前解決とアプリケーション応答をテストします。

```bash
kubectl get service checkout -n retail -o yaml
kubectl get pods -n retail -l app=checkout --show-labels
kubectl get endpointslices -n retail -l kubernetes.io/service-name=checkout
kubectl describe service checkout -n retail
```

セレクターがPodを返さない場合は、想定するワークロードを確認してからラベルまたはセレクターを修正します。Podが一致していても未準備の場合は、準備状態の条件とプローブ設定を調べます。準備完了のエンドポイントがある場合は、プロセスが8080で待ち受け、Serviceがそのポートへトラフィックを送っていることを確認します。ルーティングが正しいように見える場合は、該当するNetworkPolicyとクライアントのNamespaceおよび名前を確認します。この順序で調べると、推測で公開タイプを変更せずに障害箇所を絞り込めます。

| Service形式 | クライアントからの経路 | 典型的な用途 |
|---|---|---|
| ClusterIP | 内部仮想IPとDNS名 | クラスター内に限定したアプリケーション通信 |
| NodePort | Nodeアドレスと割り当て済みNodeポート | Nodeレベルでの公開が必要な環境 |
| LoadBalancer | プロバイダーまたは実装が提供するアドレス | サポートされている環境での外部アクセス |
| ExternalName | 別のホスト名へのDNSエイリアス | Podへのプロキシを伴わないDNS転送 |
| Headless ClusterIP | バックエンドアドレスのDNSレコード | 個々のエンドポイントが必要なピア検出 |

:::warning よくある落とし穴
- **Pod IPを永続的な設定として使う。** Podアドレスは変わることがあります。安定したサービス検出にはService名を使います。
- **`port`と`targetPort`を混同する。** クライアントはServiceポートを使い、バックエンドはtarget portでトラフィックを受け取ります。
- **セレクターがワークロード名に一致すると考える。** Serviceのセレクターはラベルを使います。現在のPodラベルを確認してください。
- **Serviceがリスナーを作成すると考える。** アプリケーションプロセスがtarget portにバインドしていることを確認します。
- **DNS解決を正常なバックエンドの証拠と見なす。** EndpointSliceを確認し、アプリケーション応答をテストします。
- **内部ルーティングの問題を解決するために外部公開を選ぶ。** まず選択、準備状態、ポートマッピングを修正します。
:::

:::exam-lens 試験のポイント
- クライアントがクラスター内か外部かに応じてServiceタイプを選択します。
- クライアントからPodのリスナーまで、`port`と`targetPort`を追跡します。
- セレクター、準備状態、EndpointSliceを使って、空または利用できないエンドポイントを診断します。
- ヘッドレスServiceと仮想IPを持つServiceの違いを理解します。
- アプリケーションのサービス検出には、不安定なPodアドレスではなくServiceのDNS名を使います。
:::

## 要約

- Serviceは、変化するバックエンドPodに対してクライアントに安定した抽象化を提供します。
- セレクターと準備状態によって、どのPodが利用可能なエンドポイントになるかが決まります。
- `port`はクライアント向けのServiceポートで、`targetPort`はバックエンドのポートです。
- Serviceタイプは公開経路を制御し、実装の詳細はクラスターによって異なる場合があります。
- EndpointSliceを調べると、セレクターの問題を準備状態やアプリケーションポートの問題と切り分けられます。

:::predict `checkout` ServiceはDNSで解決され、EndpointSliceには3つのアドレスがありますが、ロールアウト後にリクエストが失敗します。Serviceはポート80を公開し、8080をターゲットにしています。アプリケーションのリスナー障害とセレクター障害を区別する証拠は何ですか？

3つのEndpointSliceアドレスは、一致するバックエンドが公開されていることを示すため、セレクターの不一致は可能性が低くなります。エンドポイントの準備状態を確認し、各コンテナプロセスがTCP 8080をリッスンしているかを調べ、Podへの直接リクエストとService経由のリクエストを比較します。
:::

```oca-lab
{
  "id": "ckad-service-endpoint-trace",
  "type": "branch",
  "title": "Service障害の証拠を追跡する",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "DNSはService IPに解決されますが、ロールアウト後にリクエストが失敗します。Serviceのselectorは3つのPodを返し、EndpointSliceにはそれらのアドレスが表示されています。次に何を確認しますか。",
      "choices": [
        {
          "label": "すぐにServiceをNodePortに変更する。",
          "verdict": "avoid",
          "outcome": "新しい入口も同じバックエンドに接続します。",
          "explain": "公開方式を変えても、エンドポイントの準備状態や誤ったバックエンドポートの問題は直りません。"
        },
        {
          "label": "エンドポイントの準備状態を調べ、ServiceのtargetPortとPod内のプロセスのリスナーを比較する。",
          "verdict": "best",
          "outcome": "エンドポイントの利用可否とポート対応に原因を絞れます。",
          "explain": "アドレスが存在するため、selectorに一致する対象がない可能性は低いです。準備状態、またはリスナーとtargetPortの不一致が考えられます。エンドポイントが準備完了なら、Podへの直接リクエストを確認します。",
          "next": "resolution"
        }
      ]
    },
    "resolution": {
      "prompt": "エンドポイントの状態では3つのアドレスすべてが準備完了で、ServiceはTCP 8080を転送先にしています。残る障害を特定するには、次にどの証拠を確認しますか。",
      "choices": [
        {
          "label": "プロセスが8080で待ち受けていることを確認し、Podへの直接リクエストとService経由のリクエストを比較する。",
          "verdict": "best",
          "outcome": "同じポートを 2 つの経路で比較できます。",
          "explain": "既存の公開方式を維持したまま、アプリケーションのリスナー動作とServiceの転送を切り分けられます。"
        },
        {
          "label": "クライアント設定にあるすべてのPod IPを固定アドレスに置き換える。",
          "verdict": "avoid",
          "outcome": "クライアントが一時的な Pod アドレスに依存します。",
          "explain": "Podのアドレスは一時的なものであり、この方法では失敗した経路を診断せずにServiceを迂回します。"
        }
      ]
    }
  }
}
```
