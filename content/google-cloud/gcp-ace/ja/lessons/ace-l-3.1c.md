---
id: ace-l-3.1c
exam: gcp-ace
lang: ja
title: "本番環境での GKE と Cloud Run の運用"
summary: "クラスタのアップグレード、ワークロードのスケーリングとトラブルシューティング、Cloud Run のリビジョン、トラフィック、構成の管理を行います。"
---

## シナリオ

リリース後に GKE Pod が再起動を繰り返し、セール前にノード プールにより大きなマシンが必要になり、さらにデプロイ後に Cloud Run のフォーム API がリクエストの 5% でエラーを返しています。原因を迅速に特定する方法、安全にキャパシティを変更する方法、および直前の正常なバージョンに戻す方法が必要です。

## 押さえておくべきこと

### Kubernetes ワークロードの状態の確認

外側から内側へと確認を進めます。`kubectl get pods` はステータス、再起動回数、経過時間を表示します。`kubectl describe pod` は、スケジューリングの失敗、イメージのプル、プローブの失敗などのイベントを表示します。`kubectl logs` はアプリケーションの出力を表示し、`--previous` は最後にクラッシュしたコンテナのログを表示します。一般的な Pod の状態と主な意味は次のとおりです。

| 状態 | 考えられる原因 |
|---|---|
| `Pending` | 空き容量 (CPU、メモリ) のあるノードがない、未バインドのボリューム、ノード セレクターの不一致 |
| `ImagePullBackOff` | イメージ名またはタグの誤り、または Artifact Registry への権限不足 |
| `CrashLoopBackOff` | アプリケーションの終了、設定ミス、起動失敗 |
| `OOMKilled` | メモリ制限が低すぎる |
| `Running` だが準備未完了 | Readiness プローブの失敗により、Service がトラフィックを送信しない |

**プローブ**は重要です。**readiness プローブ**は Pod がトラフィックを受信するかどうかを制御し、**liveness プローブ**はハングしたコンテナを再起動し、**startup プローブ**は起動が遅いコンテナに対して他のプローブが適用される前に猶予を与えます。

### キャパシティの変更

Standard クラスタでは、ノード プールのサイズを変更したり (`gcloud container clusters resize`)、自動スケーリングの上限を変更したり、別のマシン タイプのプールを追加したりできます。既存のプールはインプレースでマシン タイプを変更できないため、新しいプールを作成し、古いノードを cordon および drain してから削除します。Autopilot では Pod のリクエストを変更すると、Google がノードを提供します。HPA はレプリカ数を調整し、**PodDisruptionBudget** はアップグレードなどの自発的な中断時に利用可能な Pod の最小数を維持します。

### アップグレード

GKE は最初にコントロール プレーンをアップグレードし、次にノードをアップグレードします。**リリース チャンネル** (Rapid、Regular、Stable) と**メンテナンス ウィンドウ**でタイミングを制御します。Standard ノード プールでは、**サージ アップグレード**によって一時ノード (サージ) を追加し、利用不可になるノード数を制限します。Autopilot はノードのアップグレードを自動で処理します。

### Cloud Run の運用

デプロイごとに**リビジョン**が作成されます。サービスは**最新のリビジョン**、または複数のリビジョンに固定の割合でトラフィックを送信します。リビジョンにタグを付けると、本番トラフィックを受ける前にテスト用のプライベート URL を付与できます。環境変数やメモリ制限を変更した場合も新しいリビジョンが作成されます。ログとメトリクスはリビジョンごとに記録されるため、カナリアと安定版を比較できます。主なメトリクスには、リクエスト数、リクエスト レイテンシ、コンテナ インスタンス数、CPU とメモリの使用率があります。

## 実際の仕組み

クラッシュしている Pod を診断します。

```bash
kubectl get pods -l app=catalog
kubectl describe pod catalog-6d9c7b8f5-abcde | tail -20
kubectl logs catalog-6d9c7b8f5-abcde --previous
kubectl rollout history deployment/catalog
kubectl rollout undo deployment/catalog --to-revision=3
```

`describe` の出力に `OOMKilled` と 256Mi の制限が表示される場合は、マニフェストでメモリ リクエストと制限を引き上げて適用します。`FailedScheduling: Insufficient cpu` が表示される場合、Standard クラスタにはより多くのノードまたはより大きなノード プールが必要です。

```bash
gcloud container clusters resize retail-std --node-pool=default-pool --num-nodes=3 --region=europe-west4
gcloud container node-pools create big-pool --cluster=retail-std --region=europe-west4 \
  --machine-type=e2-standard-8 --num-nodes=1 --enable-autoscaling --min-nodes=1 --max-nodes=6
kubectl cordon -l cloud.google.com/gke-nodepool=default-pool
kubectl drain -l cloud.google.com/gke-nodepool=default-pool --ignore-daemonsets --delete-emptydir-data
gcloud container node-pools delete default-pool --cluster=retail-std --region=europe-west4
```

ドレイン中は少なくとも 2 つの Pod を維持します。

```yaml
apiVersion: policy/v1
kind: PodDisruptionBudget
metadata:
  name: catalog-pdb
spec:
  minAvailable: 2
  selector:
    matchLabels: { app: catalog }
```

Cloud Run エラーのスパイクを処理します。リビジョンを比較し、調査中にトラフィックを元のリビジョンに戻します。

```bash
gcloud run revisions list --service=form-api --region=europe-west4
gcloud run services update-traffic form-api --region=europe-west4 --to-revisions=form-api-00041-xyz=100
gcloud run services describe form-api --region=europe-west4 --format="value(status.traffic)"
gcloud logging read 'resource.type="cloud_run_revision" AND resource.labels.service_name="form-api" AND severity>=ERROR' --limit=20 --freshness=1h
```

原因がコードではなく飽和である場合は、スケーリングと同時実行数を調整します。

```bash
gcloud run services update form-api --region=europe-west4 --max-instances=40 --concurrency=40 --memory=1Gi
```

同時実行数を下げると各リクエストの CPU シェアが増え、メモリを増やすとメモリ不足による再起動を防げます。変更後に Cloud Monitoring で **Container instance count** (コンテナ インスタンス数) と **CPU utilization** (CPU 使用率) のグラフを確認します。

### 対応の選択

| 症状 | 最初のアクション |
|---|---|
| 新しいリリースで障害が発生 | ロールバック (`kubectl` の undo、または古いリビジョンへのトラフィック切り替え) |
| Pod が Pending のままでキャパシティ不足 | ノードやより大きなプールを追加するか、リクエストを削減する |
| メモリ不足で強制終了される | メモリ制限を引き上げ、メモリ リークを確認する |
| スパイク時のレイテンシ増加 | 最小インスタンス数または HPA の上限を引き上げる |
| ノード アップグレードの影響 | PodDisruptionBudget とメンテナンス ウィンドウを追加する |

### 運用中のオブザーバビリティ

どちらのプラットフォームでも Google Cloud Observability を使用します。GKE はデフォルトでシステム ログとアプリケーション ログを Cloud Logging に送信し、メトリクスを Cloud Monitoring に送信します。また、**Google Cloud Managed Service for Prometheus** を追加すると、サーバーを運用せずに Prometheus メトリクスを収集できます。クラスタ、名前空間、Pod 名を指定して `resource.type="k8s_container"` でログをフィルタリングします。Cloud Run の場合、ログは標準出力に書き込まれて `cloud_run_revision` の下に表示され、組み込みダッシュボードにはリクエスト数、レイテンシ パーセンタイル、リビジョンごとのインスタンス数が表示されます。

アラートは、しきい値を超えるエラー率、上限を超える 95 パーセンタイル レイテンシ、Pod 再起動回数の増加など、ユーザー体験を反映させる必要があります。オンコール チームの通知チャンネルにアラート ポリシーをアタッチします。リリース時は、多くの障害が実際の負荷のもとでのみ発生するため、すべてのトラフィックを移行する前に新しいリビジョンまたは ReplicaSet を 10 分間監視します。オンコール担当者が緊迫した状況で調べる必要がないよう、Runbook のデプロイ コマンドの横にロールバック コマンドを記載しておきます。

## よくある落とし穴

- **ロールバックする前にデバッグを始める。** 本番環境では、まずサービスを復旧させ、その後に調査します。
- **readiness プローブがない。** 準備が整っていない Pod にもトラフィックが到達し、最初のリクエストが失敗します。
- **requests を設定しない。** スケジューラが Pod を適切に配置できず、Autopilot ではデフォルト値が課金されます。
- **代替ノードなしでプールの最後のノードをドレインする。** Pod が Pending のままになります。
- **Cloud Run の環境変数変更をデプロイではないと思い込む。** 新しいリビジョンが作成され、動作が変わる可能性があります。
- **アップグレード時に PodDisruptionBudget を無視する。** すべてのレプリカが同時に強制排除される可能性があります。

## 試験のポイント

- Pod の状態を診断し、適切な是正アクションを選択します。
- 可用性を失わずにノード プールのサイズ変更または置き換えを行います。
- Deployment をロールバックするか、Cloud Run のトラフィックを以前のリビジョンに切り替えます。
- 各プローブの役割と、readiness が重要な理由を理解します。
- リビジョンごとのログとメトリクスを使用してリリースを比較します。

## まとめ

- `get`、`describe`、`logs` を使用して Pod が正常に動作しない原因を特定します。
- プローブは準備完了状態と再起動を制御し、PodDisruptionBudget はアップグレード中のキャパシティを保護します。
- ノード プールのマシン タイプを変更するには、新しいプールを作成して古いプールをドレインします。
- リリース チャンネルとメンテナンス ウィンドウによってアップグレードのタイミングが決まります。
- Cloud Run のリビジョンにより、トラフィックの変更だけでロールバックできます。
- まずロールバックし、その後ログとメトリクスを使って調査します。
