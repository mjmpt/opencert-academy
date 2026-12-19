---
id: dbmlp-l-1.4b
exam: databricks-machine-learning-professional
lang: ja
title: 分散学習をモデルとアクセラレーターの制約に合わせる
summary: メモリ、処理量の制約からデータ並列またはモデルシャーディングを選び、通信とスケーリングコストを考慮します。
---

## シナリオ

メディアチームはGPUコンピュートで画像分類器を学習します。モデルは1 GPUに収まりますが、学習Epochがリリース予定より長くかかります。別チームの大きなNetworkは1 Acceleratorのメモリに収まりません。両チームはGPU追加を求めていますが、制約が違います。プラットフォームエンジニアは各ワークロードの並列方式を選ぶ必要があります。

## 知っておくべきこと

### 拡張前にボトルネックを診断する

クラスターサイズを変える前に現状のワークロードを記録します。モデルメモリ、バッチメモリ、Accelerator利用率、入力速度、HostからDeviceへの転送、同期時間を確認します。GPUが入力待ちなら、Accelerator追加よりデータパイプライン改善の方が有効かもしれません。モデルがGPUメモリを使い切る場合、対応分散アルゴリズムなしに2台目GPUを効率利用できるとは限りません。

垂直スケーリングは、1台のMachineにメモリ、CPU、Acceleratorなどを加えます。単一Processの容量を増やす最も簡単な方法ですが、Machineサイズは有限で大型Nodeはコストが高くなります。水平スケーリングは分散システムにMachineを追加します。学習アルゴリズムがWorker間で作業を分けられるなら処理量を高められますが、通信、Scheduling、Networkコストが伴います。Node追加だけで非対応コードが分散するわけではありません。

モデル学習では特に重要です。GPU Workerを増やして効果があるのはFramework、モデル、Data LoaderがWorkerを協調させる場合です。単一Process Python fitは複数GPUクラスターでも1 GPUしか使わない可能性があります。文書化された分散APIを使い、比較前に各Workerが参加することを確かめます。

### 各Workerにモデルが収まる場合はデータ並列学習を使う

Distributed Data Parallel（DDP）では各GPUにモデル全体の複製を配置します。学習データをWorker間でBatch分割します。各WorkerがBatchの勾配を計算し、分散学習処理が更新を同期して複製モデルの状態を揃えます。モデルが1 GPUに収まり、入力Pipelineが全WorkerへDataを供給できる場合に処理量を改善できます。

速度向上は線形とは限りません。各Stepで更新同期の通信が必要です。小Batchでは通信に時間の大部分を使う場合があります。入力Pipelineが遅ければGPUがIdleになります。Data分割が不均等なら、同期点で最も遅いWorkerを待ちます。Worker数を変え、1秒当たりの例数、GPU利用率、Step時間を測定します。

データ並列はBatchの意味も変えます。Worker数を増やしPer-worker Batch Sizeを維持するとGlobal Batchは大きくなり、最適化の挙動が変わる場合があります。学習率やScheduleを調整する必要もあります。実効Batchを変えずに時間を短縮するなら、Global BatchをWorkerに配分し、FrameworkのGradient AccumulationとReduction挙動が計画に合うか確認します。

### モデルの複製が収まらない場合は状態をShardする

モデルのParameter、Gradient、Optimizer Stateが1 Acceleratorのメモリを超える場合、Workerごとにモデル全体を複製する方法は不十分です。Fully Sharded Data ParallelやDeepSpeedなどFrameworkの方式で、モデル状態をShardして複数Deviceに配分できます。削減されるメモリと必要通信は選択戦略、モデルによって異なります。Databricks分散学習例でも、モデルが1 GPUに収まるDDPとは区別されています。

Shardingは計算時にモデル状態の一部を集めたり更新を同期したりする通信が発生します。より大きなモデルを学習可能にできますが、すべてのメモリ制約を解消しません。Batch Activation、Optimizer State、一時Tensor、Sequence Lengthも関係します。Per-device Batchを下げたりGradient Checkpointingを使ったりする場合、選択コードでの対応と効果を検証します。Parameter数だけでなく実際のピークメモリを測定します。

Model ParallelとData Parallelは異なる制約を解決します。Model Parallel方式はモデル状態や計算を分割します。Data Parallel方式はモデルを複製しExample Batchを分割します。学習システムによって両方を組み合わせます。問題が「完全モデルはGPUに収まり、データ処理量が課題」と示す場合はDDPが自然です。モデル自体がGPUに収まらないなら、複製ではなく対応Sharding方式を選びます。

### 通信も容量計画に含める

分散学習はWorker間でデータを交換します。Network帯域、Topology、Gradientサイズ、同期頻度で拡張性が決まります。Worker数が多いクラスターでも、互いを待つ時間が増えれば小規模クラスターより遅くなる場合があります。対応クラスター構成を選び代表データでテストします。基準、Worker 2台、より多い構成を比較し、実行時間と品質を記録します。

Accelerator以外にもリソース制約は現れます。Data LoadingにCPU WorkerとStorage処理量が必要です。GPU学習へCPUをすべて割り当てると前処理が不足します。大Batchを準備する際にHostメモリが枯渇することもあります。制約を見分けられるよう、CPU、GPU、Storage測定を同じ実験記録に含めます。

| ワークロード条件 | 候補方式 | 検証すること |
|---|---|---|
| 各GPUにモデルが収まり、例数がボトルネック | DDPなどデータ並列学習 | Worker参加、Global Batch、同期負荷 |
| モデル状態がGPUメモリを超える | 対応時にFSDP、DeepSpeed型Sharding | ピークメモリ、通信、収束 |
| 1 ProcessがNodeメモリまたはDevice数で制限 | 垂直スケールで大Nodeを使う | モデルとRuntimeが追加Deviceを使えるか |
| 入力PipelineがGPUへ供給できない | Data Loadingと前処理を改善 | 入力待ち、Accelerator利用率 |

## 実務での動作

メディアチームは代表的な学習StepをProfileします。モデルWeightとOptimizer Stateは1 GPUに収まりますが、Accelerator利用率は高く、データセットとともにStep時間が伸びます。Worker 2台でDDP例を試し、実効Global Batchを確認して検証指標を比較します。通信時間が許容される場合に限り、より多いWorker数を試します。

```python
# Conceptual configuration for a framework's DDP entry point.
# Use the supported Databricks AI Runtime example for the selected framework.
training_config = {
    "strategy": "ddp",
    "num_workers": 2,
    "per_device_batch_size": 16,
    "metric": "validation_loss",
}
```

別チームはメモリをProfileし、モデル全体の複製が1 GPUに収まらないと確認しました。DDPの複製数を増やすのではなく、Framework対応Sharding方式を評価します。モデルサイズ、Acceleratorピークメモリ、処理量、通信時間、検証スコアを記録します。Shardingで収まっても入力Pipelineがボトルネックになったら、Data Loadingを別途改善します。

## よくある落とし穴

- **単一ProcessコードにWorkerを追加する。** 学習Frameworkが各Workerを起動、使用することを確認します。
- **モデル全体がGPUに収まらないのにDDPを使う。** 対応する状態Shardingを評価します。
- **水平スケールが線形だと思う。** 同期、入力待ち、処理量を測ります。
- **Global Batch変更を無視する。** Per-worker BatchとWorker数変更後に学習挙動を見直します。
- **モデルWeightだけを見る。** Gradient、Optimizer State、Activation、一時Tensorもメモリを消費します。
- **Profile前にコンピュートを拡張する。** AcceleratorがIdleなら入力または前処理のボトルネックを直します。

## 試験での着眼点

- 垂直スケーリングと水平スケーリングを区別します。
- モデル全体が各GPUに収まり、分割データで処理量を得られる場合にDDPを選びます。
- モデル状態が1 Acceleratorに収まらない場合、対応Sharding設計を選びます。
- Weight以外のメモリ、同期、入力処理量、Batchセマンティクスを考慮します。
- Worker利用測定と検証結果で分散実行を確認します。

## まとめ

- 垂直スケールは1 Machineのリソースを増やし、水平スケールはWorkerを追加します。
- DDPは各GPUにモデル全体を複製し、学習Batchを分割します。
- モデル状態が1 GPUに収まらない場合は、対応Sharding方式を評価します。
- Global Batch、同期、入力処理量、Optimizer Stateを容量計画に含めます。
- 分散構成を選ぶ前に利用率、メモリ、処理量、検証品質を測定します。
