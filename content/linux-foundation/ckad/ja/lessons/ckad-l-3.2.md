---
id: ckad-l-3.2
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-3.2
lang: ja
title: 遅延する在庫 API のプローブ設計
summary: 遅延する在庫 API のプローブ設計。運用上の判断、コマンドの使用、検証、よくある失敗モードを扱います。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/configuration/liveness-readiness-startup-probes/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - define probes to continuously monitor the health
- url: https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - configure liveness, readiness and startup probes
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
地域の薬局チェーンが、ノード再起動後にローカルインデックスの読み込みに約 70 秒かかる在庫 API をデプロイしています。現在の Deployment には、ルートパスを対象とする短い liveness チェックがあります。定期的なロールアウト中、初期化が終わる前に Kubernetes が新しいコンテナーを終了させ、古いレプリカに負荷が集中します。インシデントチケットでは、初期化中、トラフィックを受け入れ可能な状態、処理が進まなくなったプロセスを区別するヘルス動作が求められています。
:::

## 知っておくべきこと

### 3 つの問い、3 種類のプローブ
プローブとは、kubelet がコンテナーに対して繰り返し実行するテストです。startup probe は初期起動が完了したかを判定します。readiness probe は、コンテナーが今、新しい Service トラフィックを受け取るべきかを判定します。liveness probe は、コンテナーの再起動が適切な復旧手段かを判定します。これらの判定には関連がありますが、互いに置き換えることはできません。プロセスが稼働中でも、リクエストを処理する準備ができていない場合があります。反対に、任意のバックグラウンドタスクが異常でも、プロセスがトラフィックを受け入れられる場合があります。

最初に決めるのは、テストでどの障害を検出できるか、そして検出後に Kubernetes が何をすべきかです。readiness probe が失敗すると、コンテナーの稼働を続けたまま、その Pod が一致する Service エンドポイントから除外されます。後続の readiness チェックに合格すれば復旧できます。liveness probe が失敗すると、最終的に kubelet が対象のコンテナーを再起動します。startup probe が失敗すると、起動に成功するまで他のプローブは実行されず、その後、通常の liveness チェックと readiness チェックに切り替わります。これにより、起動時間が長くても上限がある初期化に startup probe を使い、すべてのコンテナーに無期限の liveness 遅延を与えずに済みます。

目的に関係するアプリケーションの動作をテストするプローブを使います。HTTP probe はエンドポイントをチェックし、ドキュメントに定められた成功ステータス範囲の HTTP ステータスを成功として扱います。TCP socket probe は接続を確立できるかをチェックします。exec probe はコンテナー内でコマンドを実行し、その終了ステータスを使います。アプリケーションが gRPC health service を実装し、クラスターのバージョンがそのプローブをサポートしている場合、gRPC probe でチェックできます。ハンドラーがデッドロックしている場合、ポートが待ち受け状態であることは弱いテストです。反対に、下流システムに依存する HTTP パスを使うと、データベースが一時的に利用できないだけで正常なアプリケーションが再起動されることがあります。意図した契約を持つ、対象を絞ったヘルスエンドポイントを選びます。

### タイミングフィールドと失敗しきい値
`initialDelaySeconds` は最初のチェックを遅らせます。`periodSeconds` はチェック間の間隔を設定します。`timeoutSeconds` は 1 回のチェックの時間を制限します。`failureThreshold` は、プローブの失敗アクションを引き起こす連続失敗回数です。`successThreshold` は、プローブを再び成功と判定するために必要な連続成功回数です。readiness では状態のフラッピングを抑えるために使えますが、liveness と startup は通常の 1 回成功の動作を必要とします。これらのフィールドはそれぞれ異なるタイミング上の問いに答えます。timeout は「指定回数だけ再試行する」という意味ではなく、period は個々のチェックの timeout を延長しません。

チェック開始後の大まかな liveness 予算は、`failureThreshold` と `periodSeconds` の積に関連し、各チェックの時間も timeout によって制限されます。startup probe の period と failure threshold を使って、起動時間の予算を設定できます。たとえば、period が 10 秒、failure threshold が 12 の startup probe では、起動成功までおよそ 2 分の猶予があります。大きな threshold をそのままコピーしないでください。実際の起動経路で観測した値を使い、通常のばらつきに対して適度な余裕を持たせます。failure threshold の小さい readiness probe はレプリカをすばやく切り離せます。一方、liveness probe では短いスケジューリング遅延や一時停止を許容する必要があります。

## 実際の動作

### Deployment の設定例
次の設定例は、在庫プロセスがインデックスを構築する時間を確保します。`/health/startup` エンドポイントは初期化後にのみ成功を返します。readiness エンドポイントは、このインスタンスが在庫の読み取りを処理できるかチェックします。liveness エンドポイントは、外部データベースに依存せずプロセスの進行状況をチェックします。

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: inventory-api
spec:
  replicas: 3
  selector:
    matchLabels:
      app: inventory-api
  template:
    metadata:
      labels:
        app: inventory-api
    spec:
      containers:
      - name: api
        image: registry.example.invalid/inventory-api:2.4.1
        ports:
        - name: http
          containerPort: 8080
        startupProbe:
          httpGet:
            path: /health/startup
            port: http
          periodSeconds: 10
          timeoutSeconds: 2
          failureThreshold: 12
        readinessProbe:
          httpGet:
            path: /health/ready
            port: http
          periodSeconds: 5
          timeoutSeconds: 2
          failureThreshold: 2
          successThreshold: 2
        livenessProbe:
          httpGet:
            path: /health/live
            port: http
          periodSeconds: 10
          timeoutSeconds: 2
          failureThreshold: 3
```

この YAML はテンプレートの例です。試験タスクでは値を独自に作らず、指定されたイメージ、ラベル、namespace、必要なパスを使います。マニフェストを適用し、生成された Pod の状態とイベントを確認します。`kubectl describe pod` にはプローブの失敗と再起動回数が表示されます。`kubectl get pods` を使うと readiness の状態をすばやく確認できます。apply が成功しても、API server がオブジェクトを受け付けたことしか証明できず、ヘルス動作が機能することは証明されません。

### 障害を引き起こさないプローブの選び方
readiness エンドポイントは、そのインスタンスがルーティングされたトラフィックを処理できるかを示す必要があります。正しい応答にローカルキャッシュが必要なサービスなら、readiness はキャッシュが設定済みかどうかに依存してもかまいません。コアのリクエストを安全に処理できる状態で、サードパーティの分析エンドポイントが停止している場合、分析機能が使えないという理由だけで readiness を失敗させるべきではありません。readiness チェックの失敗は、利用可能なエンドポイントを減らします。すべてのレプリカが同じ共有依存先をチェックし、その依存先が停止すると、Service のルーティングから全レプリカが同時に外れる可能性があります。

liveness は、プロセス自身では復旧できない障害を厳密に検出する必要があります。一時的なデータベースのタイムアウトは、すべての API プロセスを再起動すれば解決するという証拠には通常なりません。再起動ループはリソースを消費し、元の症状を見えにくくすることがあります。常に成功を返す liveness エンドポイントも、停止したプロセスを検出できないため役に立ちません。ローカルな進行状況のシグナルを設計するか、明確で時間制限のあるチェックを実行するコマンドを使います。

起動時間がデータ量やノードの状態によって変わる場合、startup probe が特に役立ちます。startup probe がある場合、起動が成功するまで Kubernetes は liveness probe も readiness probe も実行しません。これにより、安定したプロセスを対象とする liveness チェックが、正当な初期化処理中のプロセスを終了させるのを防ぎます。起動が成功した後は、liveness と readiness がそれぞれの設定で動作します。startup probe は、それらのチェックを恒久的に置き換えるものではありません。

### HTTP の詳細とコマンドチェック
HTTP probe は、デフォルトで Pod IP を対象とし、パス、ポート、スキーム、ヘッダー、ホストの動作を指定できます。ヘルス判定を曖昧にするリダイレクトや認証フローをエンドポイントで避けます。コンテナーの数値ポートが変わる場合、名前付きコンテナーポートを使うとマニフェストを保守しやすくなります。probe は ClusterIP 経由で通常の Service トラフィックを送らず、コンテナーのエンドポイントを直接チェックします。

exec probe ではコマンドがコンテナー内で実行されます。コマンドは短くし、イメージにそのユーティリティが実際に含まれていることを確認します。プロセス名をチェックするプローブは、イメージによってプロセス名が異なる場合に壊れやすくなります。シェルパイプラインでは、最後に成功したコマンドのステータスをシェルが返すため、失敗が隠れることがあります。終了動作が明確な実行ファイルを直接指定します。TCP チェックはアプリケーションに HTTP エンドポイントがない場合に役立ちますが、証明できるのは接続を開けることだけであり、リクエストが正しく完了することまでは証明しません。

### 比較表
| 問い | プローブ | 失敗時の影響 | 典型的な用途 |
|---|---|---|---|
| 初期化は完了したか | Startup | 起動は未完了のままになり、他のプローブは待機する | インデックス構築、マイグレーション、ウォームアップ |
| Service からここへトラフィックを送るべきか | Readiness | Pod がエンドポイント選択で Ready ではなくなる | 依存先の初期化、またはドレイン状態 |
| 再起動は有効な復旧手段か | Liveness | しきい値到達後にコンテナーが再起動される | デッドロック、または復旧不能なローカル停止 |

### 実際のロールアウト検証
プローブを変更した後は、マニフェストの差分だけに頼らずロールアウトを確認します。`kubectl rollout status deployment/inventory-api -n pharmacy` はロールアウトの状態を待ちます。別のコマンドで `kubectl get pods -n pharmacy -l app=inventory-api` を実行すると、新しいレプリカが Ready になるか確認できます。Ready にならない場合は、`kubectl describe pod` で最新のイベントを確認し、ログでアプリケーション自身の初期化メッセージに到達したかを確認します。プローブのパスの誤記、ポートの誤り、想定外のステータスを返すエンドポイントは、イベントの詳細を確認するまで起動の遅さと似た症状に見えることがあります。

ロールアウト中は readiness によって、新しいレプリカが Service トラフィックを受け取れるタイミングが決まります。コンテナーが稼働中でもキャッシュを準備している最中の場合があるため、これは重要な安全性の特性です。readiness の応答が成功したときは、Service が送るリクエストをそのインスタンスが処理できる状態である必要があります。readiness を Deployment のロールアウト制限やレプリカ数の代わりに使ってはいけません。レプリカが 3 つあるワークロードで利用可能なレプリカが 1 つしかない場合、残りの Pod が Ready でも、さらに障害が起きる余裕はほとんどありません。

命令型のタスクでプローブコマンドが求められた場合は、インストール済みの kubectl バージョンでサポートされる正確な構文を確認し、適用前に生成されたオブジェクトを調べます。複数のプローブを設定する場合は、各アクションとタイミングフィールドをまとめて確認できる宣言型 YAML のほうがレビューしやすいことがよくあります。ヘルスチェックへの対応中に、関係のないイメージ、ラベル、リソースの変更を加えないでください。変更を絞ると検証しやすくなり、別の障害を持ち込む可能性も低くなります。

運用上のトレードオフは、検出速度と誤検出の間にあります。period が非常に短く threshold が低いと、処理が停止したプロセスをすばやく検出できますが、CPU 不足やノードの負荷をアプリケーション障害と誤判定する可能性があります。threshold が非常に高いと、実際のデッドロックからの復旧が遅れます。readiness は後続のチェックに成功すれば再起動なしでトラフィックを受け入れられる状態に戻るため、一般にすばやく反応できます。liveness には、復旧不能な停止を時間内に検出しつつ、想定される一時停止を許容できるだけの余裕を持たせます。インシデントで測定したレイテンシと起動時間の分布を使って値を決め、その後、実際の負荷を代表する条件で結果を観察します。

:::predict 在庫 API の startup probe は成功し、readiness は成功したままですが、共有データベースが利用できないときだけ liveness が失敗し始めます。API を再起動してもデータベースを復旧できない場合、liveness をそのデータベースに依存させるべきですか。
いいえ。証拠から、コンテナーが修復できない共有依存先に liveness の失敗が結び付いていることが分かります。liveness はローカルなプロセスの進行状況を対象にし、障害中にこのインスタンスが在庫リクエストを安全に処理できるかに応じて readiness を定義します。こうすることで、データベース障害が API の一斉再起動につながるのを防げます。
:::

:::warning よくある落とし穴
- それぞれの動作の違いを考えず、3 種類のチェックすべてで同じパスを使う。
- liveness をデータベース、DNS サービス、リモート API に依存させる。共有障害によってすべてのレプリカが再起動される可能性がある。
- 起動時間が変動するのに startup probe を使わず、根拠のない大きな `initialDelaySeconds` を設定する。
- 1 回のチェック失敗で直ちに再起動されると考える。アクションが実行されるタイミングは failure threshold とタイミングフィールドで決まる。
- TCP ポートが待ち受け状態であることを、アプリケーションが正しい応答を返せる証拠とみなす。
- Deployment を適用して作業を終える。ロールアウト後に Pod の readiness、イベント、再起動回数を確認する。
:::

:::exam-lens 試験でのポイント
症状が示されたら、まず求められているアクションを特定します。インスタンスが一時的にトラフィックを受け取らないようにする場合は readiness を使います。異常なプロセスを再起動で復旧できる場合にのみ liveness を使います。起動に時間がかかる場合は startup を使ってその間を保護し、他のプローブを遅らせます。次に、必要な動作をテストするプローブ方式を選び、現実的なタイミングを設定します。コマンドタスクでは、YAML が有効ならロールアウトも健全だと決めつけず、変更を適用した後に実際の状態を確認します。
:::

## まとめ

startup は正当な初期化を保護し、readiness はエンドポイントの利用可否を制御し、liveness は継続的な障害後に再起動を実行します。タイミングフィールドによって検出までの遅延と許容範囲が決まります。チェックはローカルで時間制限のあるものにし、障害時のアクションに対応させます。ワークロードの変更後は状態とイベントを確認します。

- startup probe は初期化が成功するまで liveness と readiness のチェックを遅らせます。
- readiness は Service エンドポイントの利用可否を制御し、liveness は継続的に異常なコンテナーを再起動します。
- HTTP、TCP、exec、gRPC の各プローブは異なるシグナルをチェックし、それぞれ限界があります。
- period、timeout、threshold、起動時間の予算は、アプリケーションの実際の動作を観測して設定します。
- プローブ変更後は Pod の状態、イベント、ロールアウトの状態を確認します。
