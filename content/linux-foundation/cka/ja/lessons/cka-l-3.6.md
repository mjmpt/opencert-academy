---
id: cka-l-3.6
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.6]
lang: ja
title: "CoreDNS: クラスタ名前解決サービス"
summary: "CoreDNS の運用、設定の確認、および Service DNS 名前解決障害のデバッグを行います。"
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/services-networking/service/
    title: "Service (Kubernetes)"
    checked: 2026-12-23
    expect: ["Service abstraction enables this decoupling"]
  - url: https://kubernetes.io/docs/concepts/cluster-administration/networking/
    title: "Cluster Networking (Kubernetes)"
    checked: 2026-12-23
    expect: ["networking"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief インシデントチケット: Corefile 編集後にクラスタ全体で Service DNS 解決が失敗
カスタム内部ドメインの転送設定を追加するメンテナンス作業の後、複数 Namespace のアプリ Pod が `api.payments.svc.cluster.local` のような Service 名の解決に突然失敗しました。監視では `kube-system` の `coredns` Pod が `CrashLoopBackOff` で再起動を繰り返しています。クライアント検索から `coredns` ConfigMap まで段階的に調査し、Corefile の構文エラーを修正して、クラスタ内 Service 解決と外部名前転送の両方を検証してください。
:::

## CoreDNS がクラスタのサービスディスカバリを提供する仕組み

Kubernetes は **CoreDNS** を `kube-system` Namespace 内の Deployment(通常は冗長性のため 2 レプリカ以上)として稼働させ、`kube-dns` という名前の ClusterIP Service を前段に置きます。各ノードの `kubelet` は、Pod が `dnsPolicy` を明示的に上書きしていない限り、その ClusterIP と検索ドメイン、オプションを各 Pod の `/etc/resolv.conf` に注入します。

既定では、`payments` Namespace で動く Pod には次のような設定が入ります。

```text
nameserver 10.96.0.10
search payments.svc.cluster.local svc.cluster.local cluster.local
options ndots:5
```

既定で `ndots:5` が設定されているため、ドットが 5 個未満のホスト名は、絶対外部ドメインとして問い合わせる前に各検索ドメインが順に付与されます。これにより、同一 Namespace 内なら `api` だけで `api.payments.svc.cluster.local` を解決でき、他 Namespace からは `api.payments` や完全修飾ドメイン名 `api.payments.svc.cluster.local` を使えます。

CoreDNS は Kubernetes API サーバーを継続的に監視し、DNS レコードをリアルタイムに生成します。

- **ClusterIP / NodePort Service**: `<service>.<namespace>.svc.cluster.local` が Service の ClusterIP へ解決される `A` / `AAAA` レコード、および名前付きポートの `SRV` レコード。
- **Headless Service**(`clusterIP: None`): Ready 状態の実 Pod IP を直接返す `A` / `AAAA` レコード、および StatefulSet 向けの Pod 個別レコード(`<pod-name>.<service>.<namespace>.svc.cluster.local`)。
- **Pod**: `<pod-ip-dashed>.<namespace>.pod.cluster.local`(例: `10-244-1-15.payments.pod.cluster.local`)形式の任意の `A` / `AAAA` レコード。

## coredns ConfigMap 内の Corefile を読む

CoreDNS は `kube-system` の `coredns` ConfigMap 内にある `Corefile` キーから設定を読み込みます。各サーバーブロックに並んだプラグインがパイプライン順に DNS クエリを処理します。

```text
.:53 {
    errors
    health {
       lameduck 5s
    }
    ready
    kubernetes cluster.local in-addr.arpa ip6.arpa {
       pods insecure
       fallthrough in-addr.arpa ip6.arpa
       ttl 30
    }
    prometheus :9153
    forward . /etc/resolv.conf {
       max_concurrent 1000
    }
    cache 30
    loop
    reload
    loadbalance
}
```

管理者が押さえるべき主要プラグインは次の通りです。

- `kubernetes`: Kubernetes API から `cluster.local` ゾーンの問い合わせに応答します。
- `forward`: クラスタ外の問い合わせ(パブリックドメインや社内 DNS ゾーン)を `/etc/resolv.conf` や指定 IP の上流リゾルバーへ転送します。
- `reload`: ConfigMap の変更を検知し、少し待ってから Corefile を自動再読み込みします(トラブル時は Deployment ロールアウトで確実に置き換えます)。
- `loop`: 上流 DNS が CoreDNS へ戻すような無限転送ループを検出し、クラスタ障害を避けるためエラー終了します。
- `health` と `ready`: kubelet の readiness/liveness プローブが使う HTTP エンドポイントをポート `8080` および `8181` で提供します。

:::warning 編集前に動作中の Corefile をバックアップする
`coredns` ConfigMap 内の波括弧の欠落やプラグイン名の誤記 1 つで、全 CoreDNS レプリカが同時に CrashLoopBackOff となりクラスタ全体のサービスディスカバリが停止します。編集前に必ず現在の ConfigMap YAML(`kubectl -n kube-system get cm coredns -o yaml > coredns-backup.yaml`)を保存してください。
:::

## DNS 応答コードを正確に解釈する

DNS の応答コードを区別すると、調査すべきレイヤーがすぐに絞り込めます。

| DNS 症状 | 意味 | 最初に確認すべき層 |
|---|---|---|
| `NXDOMAIN`(存在しないドメイン) | 名前が存在しないと権威的に応答 | Service 名や Namespace の誤記、Service 削除 |
| 空 / `NODATA` 応答 | 名前は存在するが一致するレコード型がない | Ready エンドポイント 0 の Headless Service、ポート/レコード型不一致 |
| `SERVFAIL` | CoreDNS または上流リゾルバーの内部/上流エラー | `forward` 先到達不能、ループ検知、Corefile エラー |
| タイムアウト / 接続拒否 | UDP/TCP ポート `53` で CoreDNS に到達できない | CoreDNS Pod 停止、`kube-dns` EndpointSlice 欠損、NetworkPolicy の egress ブロック |

## クライアント Pod から Corefile まで段階的にデバッグする

常に上から下の順序で進めます。Pod 内での再現、`kube-dns` Service と EndpointSlice の確認、CoreDNS Pod の状態とログ、そして `Corefile` ConfigMap の点検です。

```oca-lab
{
  "id": "cka-l-3-6-coredns-debug",
  "type": "terminal",
  "title": "CrashLoopBackOff になった CoreDNS 障害を診断する",
  "prompt": "CoreDNS Pod の状態を確認し、ログから Corefile の構文エラーを特定し、coredns ConfigMap を確認したうえで修正後の Deployment ロールアウトを検証してください。",
  "trademark": "Browser simulation based on Kubernetes documentation. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with The Linux Foundation.",
  "promptText": "admin$",
  "hostTitle": "Kubernetes CoreDNS debugging lab",
  "envBadge": "kubectl v1.37 simulation",
  "welcome": "直近の Corefile 編集後、クラスタ全体で Service 名前解決がタイムアウトしています。kube-system の CoreDNS を調査し、原因特定と復旧確認を行ってください。",
  "helpText": "このコンソールでサポートされている kubectl コマンドは Hint を参照してください。",
  "commands": {
    "kubectl get pods -n kube-system -l k8s-app=kube-dns": "NAME                      READY   STATUS             RESTARTS      AGE\ncoredns-66bc5c9577-4b2xk  0/1     CrashLoopBackOff   5 (32s ago)   6m\ncoredns-66bc5c9577-9m7pq  0/1     CrashLoopBackOff   5 (28s ago)   6m",
    "kubectl logs -n kube-system -l k8s-app=kube-dns --tail=20": "plugin/forward: too many arguments for 'forward' or unknown directive\n.:53\nCorefile:14 - Error during parsing: Unknown directive 'forwrd'",
    "kubectl get configmap coredns -n kube-system -o yaml": "apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: coredns\n  namespace: kube-system\ndata:\n  Corefile: |\n    .:53 {\n        errors\n        health\n        ready\n        kubernetes cluster.local in-addr.arpa ip6.arpa\n        forwrd . /etc/resolv.conf\n        cache 30\n        reload\n    }",
    "kubectl rollout status deployment/coredns -n kube-system": "deployment \"coredns\" successfully rolled out"
  },
  "tasks": [
    {
      "id": "pods",
      "prompt": "k8s-app=kube-dns ラベルセレクターで kube-system の CoreDNS Pod を一覧表示します。",
      "hint": "kubectl get pods -n kube-system -l k8s-app=kube-dns",
      "accept": ["^kubectl get pods -n kube-system -l k8s-app=kube-dns$"],
      "success": "両方の CoreDNS レプリカが CrashLoopBackOff であり、クラスタ全体の DNS タイムアウトの原因になっています。"
    },
    {
      "id": "logs",
      "prompt": "kube-system の CoreDNS ログの末尾 20 行を確認します。",
      "hint": "kubectl logs -n kube-system -l k8s-app=kube-dns --tail=20",
      "accept": ["^kubectl logs -n kube-system -l k8s-app=kube-dns --tail=20$"],
      "success": "ログから Corefile 14 行目の構文エラー Unknown directive 'forwrd' が特定できました。"
    },
    {
      "id": "configmap",
      "prompt": "kube-system の coredns ConfigMap の YAML を確認します。",
      "hint": "kubectl get configmap coredns -n kube-system -o yaml",
      "accept": ["^kubectl get configmap coredns -n kube-system -o yaml$"],
      "success": "Corefile サーバーブロック内の誤記 'forwrd' を確認しました。kubectl edit cm で 'forward' に修正します。"
    },
    {
      "id": "rollout",
      "prompt": "誤記修正後、kube-system の deployment/coredns ロールアウト状態を確認します。",
      "hint": "kubectl rollout status deployment/coredns -n kube-system",
      "accept": ["^kubectl rollout status deployment/coredns -n kube-system$"],
      "success": "確認完了です。CoreDNS のロールアウトが成功しました。アプリ Pod から nslookup を再実行して名前解決を確認してください。"
    }
  ]
}
```

:::predict `payments` Namespace の Pod が `api.payments.svc.cluster.local` を解決できずタイムアウトします。`kubectl get pods -n kube-system -l k8s-app=kube-dns` を実行すると両方の CoreDNS Pod が再起動 0 回で `1/1 Running` でした。Corefile を編集する前に何を確認すべきですか。
`payments` 内の `NetworkPolicy` が `kube-system` への UDP/TCP ポート `53` の egress を制限していないか確認し、`kubectl get endpointslices -n kube-system -l kubernetes.io/service-name=kube-dns` に健全な CoreDNS Pod IP が並んでいるか検証してください。
:::

## 実際の Pod から復旧を検証する

Pod 状態だけで CoreDNS インシデントをクローズしないでください。Corefile 修正と `kubectl rollout status deployment/coredns -n kube-system` 確認の後、一時 Pod(または影響を受けたアプリ Pod)から内部 Service 解決と外部転送の両方を確認します。

```bash
kubectl run dns-check --rm -it --restart=Never --image=busybox:1.36 -- \
  nslookup kubernetes.default.svc.cluster.local
kubectl get endpointslices -n kube-system -l kubernetes.io/service-name=kube-dns
```

解決された ClusterIP(既定 kubeadm では `10.96.0.1`)を記録し、EndpointSlice に健全な全 CoreDNS Pod IP が含まれていることを確認し、特定 Namespace のみ失敗する場合は `ndots` や NetworkPolicy を確認してください。

## DNS ポリシーのカスタマイズと CoreDNS のスケール

すべての Pod が既定の `ClusterFirst` を使うわけではありません。Kubernetes は 4 種類の `spec.dnsPolicy` をサポートします。

- `ClusterFirst`: 通常 Pod の既定。クラスタ内クエリを CoreDNS へ、外部名を上流へ転送します。
- `ClusterFirstWithHostNet`: `hostNetwork: true` の Pod が引き続き CoreDNS でクラスタ Service を解決したい場合に必須です。
- `Default`: CoreDNS をバイパスし、Linux ノードの `/etc/resolv.conf` を直接継承します。
- `None`: `spec.dnsConfig` で `nameservers`、`searches`、`options` を自由に指定できます。

数百ノード規模のクラスタや短縮名検索による DNS 遅延が目立つ場合は、CoreDNS の CPU スロットリング、pod anti-affinity による複数ノードへの分散(最低 2 レプリカ)、そして外部 FQDN への末尾ドット付与(例: `api.vendor.example.`)による不要な `ndots:5` 展開の回避を確認してください。

特定 Namespace だけの遅延や断続的失敗を調べるときは、短縮名と FQDN の両方をテストし、さらに CoreDNS Pod IP へ直接問い合わせて CoreDNS 本体、`kube-proxy` ルーティング、上流転送のどこに原因があるか切り分けます。あわせて `kubectl get svc kube-dns -n kube-system` の IP がノード上の kubelet `clusterDNS` 設定と一致することも確認してください。

パブリックインターネットを経由させたくないカスタム内部ドメインは、既定の `.:53` ブロックを書き換えるのではなく専用のサーバーブロック(例: `corp.internal:53` を社内 DNS IP へ転送)として追加します。ブロックを分離すると `cluster.local` 解決への影響を防げます。ロールアウト後は少なくとも 2 つの異なる Namespace から `cluster.local` Service とカスタムドメインの両方で `nslookup` が成功するまで古い ConfigMap バックアップを保管してください。

:::exam-lens DNS 命名規則、Corefile 編集、NetworkPolicy の落とし穴を押さえる
CKA では Service/Pod FQDN 形式(`<svc>.<ns>.svc.cluster.local` と `<pod-ip-dashed>.<ns>.pod.cluster.local`)、`kube-system` の `coredns` ConfigMap 編集による構文や転送ルールの修正、`kube-dns` EndpointSlice の確認、制限的 NetworkPolicy 適用時に UDP/TCP ポート `53` の egress 許可を忘れないことが頻出です。
:::
