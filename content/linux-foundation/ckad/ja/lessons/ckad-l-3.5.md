---
id: ckad-l-3.5
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-3.5
lang: ja
title: ワークロードの症状から原因を特定するトラブルシューティング
summary: 観測可能な Kubernetes の状態に基づく、再現可能な手順に従います。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/debug/debug-application/
  title: Debugging common containerized application issues
  checked: 2026-12-12
  expect:
  - Debugging common containerized application issues
- url: https://kubernetes.io/docs/tasks/debug/debug-cluster/
  title: Debugging common cluster issues
  checked: 2026-12-12
  expect:
  - Debugging common cluster issues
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
ある地域のオンライン小売業者が、季節キャンペーンの前にチェックアウト API をデプロイします。Deployment では希望レプリカ数が 3 と報告されていますが、Ready なのは 1 つだけです。Service は存在し、DNS も名前を解決しますが、リクエストで断続的にエラーが返ります。インシデントチケットには、最近のイメージ変更とノードの交換が記載されています。アプリケーションチームは再起動を求めていますが、プラットフォームエンジニアには、コンテナの不具合、プローブの失敗、スケジューリングの問題、ネットワーク経路の問題を区別できる証拠が必要です。
:::

## 知っておくべきこと

### まず、観測できる最も限定的な症状を確認する

Kubernetes のトラブルシューティングでは、外部から見える症状を手がかりに、それを引き起こしているコンポーネントを特定していきます。リクエストの失敗だけでは、コンテナが正常でないとは断定できません。Service にエンドポイントがない、Pod が Ready ではない、プロセスが別のポートで待ち受けている、NetworkPolicy がトラフィックを遮断している、といった可能性があります。チケットに記載された namespace とオブジェクトから調査を始めてください。`kubectl get` では簡潔なステータスを確認でき、`kubectl describe` では条件、イベント、セレクター、直近の状態変化を確認できます。

オブジェクトのステータスを、調査の道しるべとして使います。Pod が `Pending` の場合、通常のコンテナ実行にまだ到達していません。スケジューリングイベント、リソースの割り当て可能性、ノードセレクター、taint、PVC のバインドを確認してください。`ContainerCreating` は、多くの場合、イメージの取得、ボリュームのマウント、サンドボックスのセットアップに関係します。`ImagePullBackOff` は、イメージ取得の失敗が繰り返されていることを示します。`CrashLoopBackOff` は、コンテナが繰り返し終了し、再起動までの待ち時間が延びている状態を表します。それ自体は診断結果ではありません。ワークロードを変更する前に、直前のコンテナログと終了状態を確認してください。

### コントローラーの連鎖をたどる

Deployment は ReplicaSet を管理し、ReplicaSet は Pod を作成します。Deployment の利用可能なレプリカ数が希望数に満たない場合は、ReplicaSet、続いてその Pod を調べてください。新しい Pod が Ready にならなくても、ロールアウトが API サーバーに受け付けられている場合があります。`kubectl rollout status` は収束状況を報告し、`kubectl rollout history` はリビジョンの特定に役立ちます。最初の対応として Pod を削除するのは避けてください。コントローラーが同じ問題を含む仕様で Pod を再作成し、有用な証拠が失われる可能性があります。

Service の障害を調べるときは、Service のセレクターと Pod のラベルを比較し、EndpointSlice を確認してください。Service が存在していても、Ready なバックエンドが 0 個の場合があります。target port がプロセスの待ち受けポートと一致することを確認し、適切な場合は同じ namespace 内の Pod からテストしてください。DNS の成功で確認できるのは名前解決までであり、エンドポイントの健全性やアプリケーションの正しさは確認できません。テストは段階的に行います。名前解決、接続、HTTP レスポンス、アプリケーションの動作の順に確認してください。

### イベントとログを状況に照らして読む

イベントは時系列の手がかりであり、永続的な監査記録ではありません。対象の namespace に絞り、関連するオブジェクトを確認してください。`FailedScheduling` イベントには、CPU 不足、ノードセレクターの不一致、許容されていない taint が報告されることがあります。イメージ取得イベントからは、無効なタグやレジストリの認証問題が分かる場合があります。ボリュームのイベントからは、存在しない claim やマウントエラーを特定できることがあります。タイムスタンプを、インシデントの時系列にあるロールアウトやノード交換と照らし合わせてください。

コンテナログが答えるのは別の問いです。プロセスが標準出力と標準エラーに何を書き込んだかを確認できます。現在のインスタンスには `kubectl logs` を使い、再起動後には `kubectl logs --previous` を使います。複数コンテナの Pod では、コンテナ名を明示してください。ログから、環境変数の不足やアプリケーション起動時の例外が分かる場合があります。プロセスの開始前に起きたカーネルレベルの障害はログに表示されないため、Pod のイベントやノード状態の確認と組み合わせてください。

### アプリケーションの障害とクラスターの障害を区別する

同じノード上の複数の無関係なワークロードが同時に失敗する場合は、各ワークロードを編集する前に、ノードや共有依存関係を疑ってください。ノードの Ready 状態、圧迫状態、最近のイベントを調べます。健全な複数のノードにまたがって 1 つのアプリケーションだけが失敗する場合は、そのイメージ、コマンド、設定、プローブ、リソース設定を調べてください。namespace 内のすべての Pod が 1 つのバックエンドにアクセスできなくなった場合は、Service セレクター、EndpointSlice、ネットワークポリシーを確認してください。有用な診断では、直接のエラーだけでなく影響範囲も説明します。

`kubectl debug` を使うと、クラスターのバージョンとポリシーに応じて、一時的なデバッグコンテナや Pod のコピーを作成して調査できます。アプリケーションイメージにシェルツールが含まれていない場合に便利です。デバッグコンテナには独自のイメージとセキュリティコンテキストがあります。アプリケーションコンテナを自動的に修復するものではありません。接続や共有 namespace の調査に使い、一時リソースはチームの運用手順に従って削除してください。

## 実際の動作

チェックアウトのインシデントでは、Ready なレプリカが 1 つあり、新しい Pod が 2 つ再起動を繰り返しています。まず、状態を変更せずに記録します。

```sh
kubectl -n shop get deploy,rs,pods -o wide
kubectl -n shop describe deploy checkout
kubectl -n shop get events --sort-by=.lastTimestamp
kubectl -n shop describe pod checkout-7c9f8b6d9f-km2r4
kubectl -n shop logs checkout-7c9f8b6d9f-km2r4 -c api --previous
```

直前のログに、プロセスが `/etc/checkout/config.yaml` を読み取れないとあり、Pod のイベントには投影された ConfigMap ボリュームのマウント成功が記録されているとします。この場合、原因はスケジューリングやイメージ取得ではなく、アプリケーションが想定するパスに絞られます。Pod テンプレートと ConfigMap のキーを確認してください。

```sh
kubectl -n shop get deploy checkout -o yaml
kubectl -n shop get configmap checkout-config -o yaml
kubectl -n shop get pods -l app=checkout --show-labels
kubectl -n shop get endpointslices -l kubernetes.io/service-name=checkout
```

ボリュームがキーを `settings.yaml` としてマウントしている一方で、プロセスが `config.yaml` を想定している場合は、通常の変更手順に従って、ソースマニフェストまたはアプリケーション設定を修正します。その後、収束を確認します。

```sh
kubectl -n shop rollout status deploy/checkout --timeout=120s
kubectl -n shop get pods -l app=checkout
kubectl -n shop get endpointslices -l kubernetes.io/service-name=checkout
```

2 つ目の確認も重要です。Ready な Pod が EndpointSlice に現れない場合は、セレクターまたは readiness の問題が考えられます。ロールアウトの成功が証明するのは Deployment の可用性条件であり、すべてのユーザーリクエスト経路が機能することではありません。許可されたクライアントまたはテスト用 Pod から制御されたリクエストを実行し、ステータスコードとタイムスタンプをチケットに記録してください。

| 観測結果 | 確認する層 | 次に役立つ確認 |
|---|---|---|
| Pod が Pending のまま | Scheduler、PVC、ノード制約 | Pod イベントと claim の状態 |
| コンテナが繰り返し終了する | プロセスの起動または設定 | 直前のログと終了状態 |
| Pod は Ready だが、Service にバックエンドがない | ラベル、readiness、セレクター | EndpointSlice と Service セレクター |
| 1 つのノード上で多数のワークロードが失敗する | ノードまたは共有ランタイム | ノードの条件とイベント |
| DNS は解決するが、接続できない | ポート、エンドポイント、ポリシー | 待ち受け、targetPort、NetworkPolicy |

:::warning よくある落とし穴
- **backoff の表示を根本原因とみなす。** まず終了状態、イベント、直前のログを確認してください。
- **証拠を集める前に再起動する。** 再起動によって最も有用な障害情報が消えることがあります。まずステータスとログを記録してください。
- **Service オブジェクトがあれば、トラフィックの宛先も存在すると考える。** EndpointSlice と readiness を確認してください。
- **ログだけを証拠にする。** スケジューリングやマウントの障害は、アプリケーションプロセスが何も書き込む前に発生することがあります。
- **複数の変数を一度に変更する。** 対象を絞って 1 つ修正し、同じステータス指標を比較してください。
- **API に受け付けられたことを復旧と混同する。** ロールアウトの収束を待ち、実際のリクエスト経路を確認してください。
:::

:::exam-lens 試験のポイント
- スケジューリング、イメージ、プロセス、プローブ、Service の症状を区別できるコマンドを選びます。
- イベントと直前のコンテナログを使って、最近の障害を特定します。
- 編集する前に、Deployment から ReplicaSet、Pod へとたどります。
- Service の存在だけで判断せず、セレクターと Ready なエンドポイントを確認します。
:::

:::predict checkout のロールアウトは Ready ですが、その Service の EndpointSlice にアドレスがありません。ユーザー向けリクエスト経路が復旧したと判断する前に、どの証拠を確認しますか？
Service の selector と Ready な Pod のラベルを比較し、target port を確認してから、承認された経路を通じて制御されたリクエストを実行します。
:::

## まとめ

- 対象の namespace から調査を始め、オブジェクトを変更する前にステータスを確認します。
- `CrashLoopBackOff` は症状として扱い、ログとイベントで証拠を確認します。
- トラフィック障害では、セレクター、ラベル、readiness、EndpointSlice を比較します。
- ノード単位とワークロード単位の影響範囲から、クラスターの障害とアプリケーションの障害を区別します。
- rollout status とリクエスト経路の確認によって復旧を確かめます。
