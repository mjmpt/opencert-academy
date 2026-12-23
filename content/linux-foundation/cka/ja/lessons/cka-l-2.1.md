---
id: cka-l-2.1
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.1]
lang: ja
title: "Deploymentとrolling update"
summary: "Deploymentを作成し、ReplicaSet管理を理解し、可用性を保ちながらrolling updateを実行します。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/workloads/controllers/deployment/
    title: "Deployments (Kubernetes)"
    checked: 2026-12-23
    expect: ["Create a Deployment to rollout a ReplicaSet"]
  - url: https://kubernetes.io/docs/tasks/debug/debug-cluster/
    title: "Debugging Clusters (Kubernetes)"
    checked: 2026-12-23
    expect: ["Debugging"]
  - url: https://kubernetes.io/docs/reference/kubectl/generated/kubectl_rollout/kubectl_rollout_status/
    title: "kubectl rollout status command reference"
    checked: 2026-12-23
    expect: ["--revision", "--timeout", "--watch"]
  - url: https://kubernetes.io/docs/concepts/configuration/liveness-readiness-startup-probes/
    title: "Liveness, Readiness, and Startup Probes (Kubernetes)"
    checked: 2026-12-23
    expect: ["readiness probe", "endpointslice"]
  - url: https://hub.docker.com/_/nginx
    title: "NGINX Docker Official Image"
    checked: 2026-12-23
    expect: ["official build of nginx", "stable-alpine"]
---

:::brief リリースチケット: 新しい Web Pod が Ready にならない
チームは `stage` namespace で 3 レプリカの小規模な社内サイトを運用しています。最新イメージが起動に失敗しているのに、パイプラインは API が受理した時点でリリース完了とマークしました。オンコール管理者は元の Ready なレプリカを保ちつつ、失敗しているリビジョンを特定する必要があります。変更チケットには Deployment、その ReplicaSet、影響を受けた Pod の証拠が求められます。
:::

## Deployment から Pod への所有関係を辿る

Deployment は期待するレプリカ数、Pod テンプレート、セレクターを宣言します。Deployment controller が ReplicaSet を管理し、ReplicaSet が Pod を管理します。Pod が消えると ReplicaSet が置き換えます。変更によって Pod テンプレートが更新されると、Deployment controller はそのテンプレート用の ReplicaSet を使い、旧レプリカからの移行を制御します。たとえば `kubectl set image` は Pod テンプレート内のコンテナイメージを更新してロールアウトを開始します。`kubectl scale` は Pod テンプレートを変えずに期待レプリカ数だけを変えるため、スケール操作単体では新しいロールアウトリビジョンは作られません。

`apps/v1` の Deployment では、セレクターが Pod テンプレートのラベルに一致している必要があります。このワークロードを識別する安定したラベルを選び、バージョン間で一貫させ、別コントローラー所有の Pod を選択しないようにします。Deployment 名が別環境にも存在する場合があるため、必ず意図した namespace でコマンドを実行します。イメージを変更する前に、有効な namespace と kubeconfig context、および現在のイメージと readiness を確認します。

## ロールアウト上限を設定し readiness を観測可能にする

[Kubernetes v1.37 の Deployment ドキュメント](https://v1-37.docs.kubernetes.io/docs/concepts/workloads/controllers/deployment/)では NGINX Deployment を使って ReplicaSet 作成とローリングアップデートを説明しています。この応用例では使い捨てクラスタ向けに NGINX 公式イメージの `stable-alpine` タグ、3 レプリカ、明示的なロールアウト制限、HTTP readiness チェックを使います。実運用では環境間でタグが変わらないよう、承認済みの固定イメージダイジェストを使用します。

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: rollout-demo
  namespace: stage
spec:
  replicas: 3
  minReadySeconds: 5
  progressDeadlineSeconds: 120
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 0
  selector:
    matchLabels:
      app: rollout-demo
  template:
    metadata:
      labels:
        app: rollout-demo
    spec:
      containers:
        - name: web
          image: nginx:stable-alpine
          ports:
            - containerPort: 80
          readinessProbe:
            httpGet:
              path: /
              port: 80
            periodSeconds: 5
```

この例は `stage` namespace がすでに存在する承認済みサンドボックスにのみ適用します。マニフェストが作成するのは Deployment だけで、クラスタ外に Service を公開しません。この例では `maxSurge: 1` によりロールアウト中に 4 つ目のレプリカを要求でき、`maxUnavailable: 0` により意図的に可用数を 3 未満へ落とさないようにします。そのため空きスケジューリング容量が必要です。また終了処理中の Pod も停止完了までリソースを消費し続けます。ノード障害、誤った readiness チェック、ルーティング障害では引き続きサービス影響が生じ得るため、実際の可用性はアプリケーションレベルのチェックで検証します。

| 設定 | 運用者が制御する内容 | この例での効果 |
|---|---|---|
| `maxSurge` | ローリングアップデート中に追加要求するレプリカ数 | 旧 3 レプリカを保ちつつ新 ReplicaSet が 1 台起動できる |
| `maxUnavailable` | ロールアウト中に可用レプリカをどこまで減らせるか | 旧レプリカ置換中に減少を許可しない |
| `minReadySeconds` | 可用と数えるまで Pod が Ready を維持する時間 | 5 秒間 Ready を維持する必要がある |
| `progressDeadlineSeconds` | ロールアウト進行停滞を報告するまでの時間 | 設定期間進行が止まると `ProgressDeadlineExceeded` を報告 |

パーセンテージ指定では `maxSurge` は切り上げ、`maxUnavailable` は切り捨てられます。既定値はどちらも 25% です。希望レプリカ 3 の場合、25% はサージ 1、利用不可 0 に丸められます。整数指定はレプリカ数が変わっても固定です。新旧 Pod バージョンの共存ができず計画停止を許容できるワークロードでは `Recreate` を使います。どちらの戦略をチケットに入れるかは、アプリの互換性と容量に基づいて判断します。

## 証拠から停滞したロールアウトを診断する

[公式のロールアウト例](https://v1-37.docs.kubernetes.io/docs/concepts/workloads/controllers/deployment/#failed-deployment)は、クラスタが pull できないイメージタグを指定したことで停滞するロールアウトを示しています。このブラウザーラボでは `rollout-demo` に対して同じ診断手順を実行し、シミュレーション出力を返します。実クラスタには接続せずリソースも変更しません。まずステータスを確認し、新旧 ReplicaSet を区別し、Pod イベントからイメージ問題と readiness プローブ失敗を切り分けます。

```oca-lab
{
  "id": "cka-l-2-1-rollout-evidence",
  "type": "terminal",
  "title": "stage namespace でイメージロールアウトを診断する",
  "prompt": "ロールアウト状態の確認、一致する ReplicaSet の一覧表示、失敗中の Pod の詳細確認を行います。3 つのコマンドすべてで stage namespace を指定してください。",
  "trademark": "Kubernetes 公式ドキュメントに基づくブラウザーシミュレーションです。Kubernetes は The Linux Foundation の商標です。OpenCert Academy は The Linux Foundation と提携していません。",
  "promptText": "stage-admin$",
  "hostTitle": "Kubernetes ロールアウトラボ",
  "envBadge": "kubectl v1.37 シミュレーション",
  "welcome": "シミュレーション上の stage namespace です。rollout-demo Deployment には元の Ready レプリカが 3 つあり、新しい Pod が 1 つイメージ pull に失敗しています。対応コマンドはヒントで確認できます。",
  "helpText": "このコンソールはタスクヒントに示す stage namespace の rollout status、get rs、describe pod コマンドに対応しています。",
  "commands": {
    "kubectl -n stage rollout status deployment/rollout-demo --timeout=10s": "Waiting for deployment \"rollout-demo\" rollout to finish: 1 out of 3 new replicas have been updated...\nerror: timed out waiting for the condition",
    "kubectl -n stage get rs -l app=rollout-demo": "NAME                      DESIRED   CURRENT   READY   AGE\nrollout-demo-67d56f9bdc   3         3         3       22m\nrollout-demo-bf85b58fd    1         1         0       58s",
    "kubectl -n stage describe pod rollout-demo-bf85b58fd-cm4lg": "Name: rollout-demo-bf85b58fd-cm4lg\nNamespace: stage\nControlled By: ReplicaSet/rollout-demo-bf85b58fd\nContainers:\n  web:\n    Image: nginx:invalid-training-tag\n    State: Waiting\n      Reason: ImagePullBackOff\nEvents:\n  Warning  Failed   kubelet  Error: ErrImagePull\n  Normal   BackOff  kubelet  Back-off pulling image \"nginx:invalid-training-tag\""
  },
  "tasks": [
    {
      "id": "watch",
      "prompt": "10 秒のクライアントタイムアウト付きで stage の Deployment の rollout status を確認する。",
      "hint": "kubectl -n stage rollout status deployment/rollout-demo --timeout=10s",
      "accept": ["^kubectl -n stage rollout status deployment/rollout-demo --timeout=10s$"],
      "success": "Deployment 完了前に監視が終了しました。旧 Pod はまだ健全な可能性があります。"
    },
    {
      "id": "replicasets",
      "prompt": "stage で app=rollout-demo ラベルを持つ ReplicaSet を一覧表示する。",
      "hint": "kubectl -n stage get rs -l app=rollout-demo",
      "accept": ["^kubectl -n stage get rs -l app=rollout-demo$"],
      "success": "旧 ReplicaSet には Ready な Pod が 3 つあります。新 ReplicaSet には Pod が 1 つありますが Ready は 0 です。"
    },
    {
      "id": "pod-events",
      "prompt": "stage の新 Pod rollout-demo-bf85b58fd-cm4lg を describe する。",
      "hint": "kubectl -n stage describe pod rollout-demo-bf85b58fd-cm4lg",
      "accept": ["^kubectl -n stage describe pod rollout-demo-bf85b58fd-cm4lg$"],
      "success": "Pod はイメージ pull で待機中です。readiness プローブを編集する前にイメージタグとレジストリアクセスを確認します。"
    }
  ]
}
```

コンソール内の `kubectl rollout status --timeout=10s` はクライアント側の監視時間を制限するだけで、Deployment の progress deadline を設定したり更新を取り消したりしません。progress deadline に到達した Deployment は、リリースシステムが判断できるようステータス条件を報告します。Kubernetes は調整を続け、自動で旧リビジョンへロールバックしません。イメージを修正するかロールバックするか決める前に、最新の Deployment 条件と Pod イベントを確認します。

実際の Pod 状態を見ます。`ImagePullBackOff` の Pod はイメージ pull に成功していないため、HTTP readiness プローブを変えても解決しません。稼働中なのに unready のままの Pod は別層の問題であり、プローブのパスとポート、アプリログ、ヘルスチェック応答を調べます。`kubectl describe` は kubelet からの証拠、`kubectl rollout status` は Deployment の要約を示します。変更を選ぶ前に両方比較します。

:::predict Deployment の期待レプリカは 3 です。旧 ReplicaSet には Ready Pod が 3 つ残り、新 ReplicaSet の Pod 1 つが `ImagePullBackOff` です。`maxUnavailable: 0` のとき、なぜロールアウトが進まないのでしょうか。
新しい Pod が可用状態になれないためです。ここで旧 ReplicaSet を減らすと可用数が 3 を下回るため、ローリングアップデートは意図的に旧 Ready Pod を削除しません。
:::

## 復旧を検証し正しいリビジョンを記録する

対象 namespace でイメージを修正したら、新しいロールアウトが完了するまで監視します。最新状態を再取得し、3 レプリカすべてが更新され可用になったことを確認します。アクティブな ReplicaSet を確認し、期待する Pod を所有していることを確かめます。Deployment の前段に Service がある場合は EndpointSlices を確認し、実際の経路でアプリレベルのリクエストを送ります。Service セレクターが間違っていても Deployment 自体は可用と表示され得ます。イメージ、リビジョン、検証結果を更新コマンドと一緒に記録します。

完了したサンドボックステストでは、Deployment と同じラベルセレクターで新 ReplicaSet を支える Pod を確認します。`kubectl rollout history` でイメージ修正が新リビジョンを作ったことを確認します。履歴はテンプレート変更の証拠であり、rollout status と現在のレプリカ数が置換完了を示します。別の運用者が同時にデプロイし得る場合、status コマンドは通常最新リビジョンを追います。特定リリースを観察する要件があるなら `--revision` を使います。別のロールアウトが上書きすると監視はエラーを返します。

```bash
kubectl -n stage rollout history deployment/rollout-demo
kubectl -n stage rollout status deployment/rollout-demo --timeout=2m
kubectl -n stage get deployment rollout-demo
kubectl -n stage get pods -l app=rollout-demo
```

ステータス成功後にリクエストが失敗する場合は、Service とアプリケーションを調査します。レプリカ数だけでサービス復旧を報告しないでください。別の運用者が再現できるよう、実行したリクエストと送信元ネットワーク位置を記録します。

:::exam-lens 操作の種類を証拠から区別する
Pod テンプレート変更はロールアウトを開始します。スケールは期待数を変更します。試験タスクが両方を含む場合は指定の変更を適用し、ライブの読み取りでイメージ、レプリカ数、readiness、namespace を検証します。管理下 Pod を直接編集する前に所有者を特定します。
:::
