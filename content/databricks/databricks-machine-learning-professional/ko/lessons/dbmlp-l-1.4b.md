---
id: dbmlp-l-1.4b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-1.4
lang: ko
title: 분산 학습에서 병렬화 방법 선택
summary: GPU 학습의 병목을 측정하고 DDP, 모델 상태 샤딩, 수직 및 수평 확장 중 알맞은 접근을 고릅니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/ai-runtime/examples/gpu-ddp
  title: Distributed Data Parallel training
  checked: '2026-12-19'
  expect:
  - full model is replicated
  - data batches are split
- url: https://docs.databricks.com/aws/en/lakehouse-architecture/performance-efficiency/best-practices
  title: Best practices for performance efficiency
  checked: '2026-12-19'
  expect:
  - Vertical scaling
  - Horizontal scaling
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---
:::brief 시나리오
미디어팀은 GPU compute에서 image classifier를 학습합니다. 모델은 GPU 하나에 들어가지만 학습 epoch가 릴리스 일정보다 오래 걸립니다. 다른 팀에는 accelerator 메모리 하나에 들어가지 않는 더 큰 network가 있습니다. 두 팀 모두 GPU 추가를 요청하지만 제약이 다릅니다. Platform engineer는 각 workload에 알맞은 병렬화 방식을 선택해야 합니다.
:::

## 알아야 할 내용
### 확장 전에 병목 진단
Cluster 크기를 바꾸기 전에 현재 workload를 측정합니다. 모델 메모리, batch 메모리, accelerator 사용률, 데이터 입력 속도, host에서 device로 옮기는 시간, 동기화 시간을 확인합니다. GPU가 입력을 기다린다면 accelerator를 추가하기보다 data pipeline을 개선하는 편이 효과적일 수 있습니다. 모델이 이미 GPU 메모리를 채운 상태라면 호환되는 분산 알고리즘 없이 두 번째 GPU를 효율적으로 쓸 수 있다고 가정하지 않습니다.

수직 확장은 한 machine에 memory, CPU, accelerator 같은 자원을 더합니다. 한 process가 더 많은 용량을 쓰게 하는 가장 단순한 방법일 수 있지만 machine 크기는 한정되고 큰 node는 비용이 더 듭니다. 수평 확장은 분산 시스템에 machine을 더합니다. Training algorithm이 worker 사이에 작업을 나눌 수 있으면 처리량을 높일 수 있지만 통신, scheduling, network 비용이 추가됩니다. Node를 늘려도 지원되지 않는 code가 자동으로 분산되지는 않습니다.

모델 학습에서 이 구분이 중요합니다. GPU worker를 더 늘려도 framework, model, data loader가 worker를 조율할 때만 효과가 있습니다. 단일 process의 Python fit은 cluster에 GPU가 여러 개 있어도 GPU 하나만 계속 쓸 수 있습니다. 문서화된 distributed API를 사용하고 실행 시간 비교 전에 모든 worker가 참여하는지 확인합니다.

### 각 worker에 모델이 들어가면 데이터 병렬 학습
Distributed Data Parallel(DDP)은 각 GPU에 완전한 모델 복사본을 둡니다. 학습 데이터는 worker별 batch로 나뉩니다. 각 worker는 자기 batch의 gradient를 계산하고 분산 학습 과정이 gradient update를 동기화해 복사본 간 모델을 일치시킵니다. 모델이 GPU 하나에 들어가고 입력 pipeline이 모든 worker에 데이터를 공급할 수 있다면 처리량을 높일 수 있습니다.

처리량이 worker 수에 비례해 늘어난다고 보장되지 않습니다. 각 step에는 update 동기화 통신이 포함됩니다. Batch가 작으면 시간의 큰 부분을 통신에 쓸 수 있습니다. 입력 pipeline이 느리면 GPU 일부가 놀게 됩니다. 데이터 partition이 고르지 않으면 동기화 지점에서 느린 worker를 기다릴 수 있습니다. Worker 수를 바꿀 때 examples per second, GPU 사용률, step 시간을 측정합니다.

Data parallelism은 batch 의미도 바꿉니다. Worker별 batch 크기를 유지하며 worker 수를 늘리면 전체 batch가 커집니다. 최적화 동작이 바뀌어 learning rate 또는 schedule 조정이 필요할 수 있습니다. 유효 batch를 그대로 두고 경과 시간만 줄이려면 전체 batch를 worker별로 나누고 framework의 gradient accumulation 및 reduction 동작이 계획과 맞는지 확인합니다.

### 모델 복사본 하나가 들어가지 않으면 상태를 샤딩
모델 parameter, gradient, optimizer state가 accelerator 메모리를 넘으면 각 worker에 전체 모델을 복제하는 방식으로는 해결되지 않습니다. Fully Sharded Data Parallel(FSDP) 또는 DeepSpeed 같은 framework 접근법은 모델 상태를 shard하여 여러 장치에 나눌 수 있습니다. 절약되는 메모리와 필요한 통신은 선택한 전략과 모델에 달려 있습니다. Databricks의 distributed training 예제는 모델이 GPU 하나에 들어가는 DDP 상황과 이 경우를 구분합니다.

샤딩은 계산에 쓸 모델 상태 일부를 모으고 update를 동기화하기 위해 통신할 수 있습니다. 더 큰 모델을 학습 가능하게 할 수 있지만 모든 메모리 한계를 없애지는 않습니다. Batch activation, optimizer state, 임시 tensor, sequence length도 메모리를 사용합니다. Per-device batch를 줄이거나 gradient checkpointing을 쓸 때는 training code에서 지원되는지 확인하고 효과를 측정합니다. Parameter 수만 보지 말고 실제 peak memory를 측정합니다.

Model parallelism과 data parallelism은 서로 다른 제한을 해결합니다. Model parallel 접근법은 모델 상태나 계산을 나눕니다. Data parallel 방식은 모델을 복제하고 example batch를 나눕니다. 일부 training system은 두 기법을 함께 씁니다. 문제에서 모델이 GPU 하나에 들어가고 데이터 처리량이 걱정이라면 DDP가 자연스러운 선택입니다. 모델 자체가 GPU 하나에 너무 크다면 전체 모델을 복제하지 말고 지원되는 샤딩 방법을 고릅니다.

### 용량 계획에 통신 포함
Distributed training은 worker끼리 데이터를 교환합니다. Network bandwidth, topology, gradient 크기, 동기화 빈도가 확장성에 영향을 줍니다. GPU가 많은 cluster라도 worker가 서로 기다리는 시간이 크면 작은 cluster보다 느릴 수 있습니다. 지원되는 cluster 구성을 선택하고 대표 데이터셋으로 시험합니다. Baseline, worker 2개, 더 많은 worker 수를 비교하며 실행 시간과 품질을 기록합니다.

Accelerator 밖에서도 자원 한계가 생길 수 있습니다. Data loading은 CPU worker와 storage 처리량이 필요합니다. CPU를 모두 GPU training에 할당하면 preprocessing이 굶을 수 있습니다. Batch가 크면 준비 과정에서 host memory가 부족해질 수 있습니다. 어느 부분이 처리량을 제한하는지 보도록 CPU, GPU, storage 측정값을 같은 experiment 기록에 포함합니다.

| Workload 조건 | 후보 접근 | 확인할 내용 |
|---|---|---|
| 모델은 각 GPU에 들어가고 example 처리량이 병목 | DDP 같은 data parallel training | Worker 참여, 전체 batch, 동기화 overhead |
| 모델 상태가 GPU 하나 메모리를 초과 | 지원되는 FSDP 또는 DeepSpeed 계열 샤딩 | Peak memory, 통신, 수렴 |
| 한 process가 node memory 또는 accelerator 수에 제한 | 더 큰 node로 수직 확장 | 모델과 runtime이 추가 장치를 쓸 수 있는지 |
| 현재 GPU에 input pipeline이 데이터를 공급하지 못함 | Data loading 및 preprocessing 개선 | 입력 대기 시간과 accelerator 사용률 |

## 실제 적용
미디어팀은 대표 training step을 먼저 profile합니다. Model weight와 optimizer state는 GPU 하나에 들어가지만 accelerator 사용률이 높고 데이터셋이 커지면서 step 시간이 늘어납니다. 두 worker DDP 예제를 시험하고 유효한 전체 batch를 검토하며 validation metric을 비교합니다. 통신 시간이 허용되는 경우에만 worker 수를 더 늘립니다.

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

두 번째 팀은 memory profile로 완전한 모델 복사본 하나가 GPU에 들어가지 않음을 확인합니다. DDP 복제본을 늘리는 대신 framework가 지원하는 샤딩 방법을 평가합니다. Model 크기, peak accelerator memory, throughput, 통신 시간, validation score를 기록합니다. 샤딩 뒤 input pipeline이 병목이 되면 data loading을 별도로 개선합니다.

:::predict 두 번째 팀의 전체 모델 복제본은 GPU 하나의 메모리를 초과하지만, 이미지 분류기는 각 GPU에 들어가고 예제 처리량이 병목입니다. 두 팀 모두 DDP 워커를 추가해야 할까요?
프레임워크와 입력 경로가 지원한다면 분류기에 DDP를 사용하고 동기화와 배치 영향을 측정합니다. 메모리를 초과하는 모델에는 지원되는 FSDP 또는 DeepSpeed 같은 상태 샤딩을 검토합니다. DDP 복제본만으로는 GPU 하나에 들어가지 않는 모델을 해결할 수 없습니다.
:::

```oca-lab
{
  "id": "dbmlp-1-4b-parallelism-branch",
  "type": "branch",
  "title": "병목 리소스에 맞는 병렬화 선택",
  "start": "classifier",
  "nodes": {
    "classifier": {
      "prompt": "이미지 분류기는 GPU 하나에 들어가고 대부분의 시간을 계산에 씁니다. 두 워커 시험에서 초당 예제 수는 늘었지만 동기화 대기가 추가됩니다. 다음으로 무엇을 평가해야 할까요?",
      "choices": [
        {
          "label": "워커 네 개면 워커 하나보다 처리량이 정확히 네 배가 된다고 가정합니다.",
          "verdict": "avoid",
          "outcome": "통신과 입력 비용을 고려하지 않았습니다",
          "explain": "워커는 업데이트를 동기화하고 데이터를 공급받아야 합니다. 워커 수를 직접적인 속도 배수로 보지 말고 확장 곡선을 측정합니다."
        },
        {
          "label": "워커를 더 추가하기 전에 처리량, 동기화, 입력 대기, 유효 배치 동작, 검증 품질을 비교합니다.",
          "verdict": "best",
          "outcome": "측정한 속도와 모델 동작으로 확장 여부를 결정합니다",
          "explain": "전체 복제본이 GPU마다 들어가므로 데이터 병렬화가 도움이 될 수 있습니다. 하지만 이득은 선형이 아니며 전역 배치 동작을 바꾸면 수렴에 영향을 줄 수 있습니다.",
          "next": "large-model"
        }
      ]
    },
    "large-model": {
      "prompt": "두 번째 모델의 전체 복제본은 GPU 하나의 메모리를 초과합니다. 첫 대응으로 DDP 복제본을 늘려야 할까요?",
      "choices": [
        {
          "label": "GPU를 추가하면 모델 상태가 자동으로 나뉘므로 DDP 복제본을 사용합니다.",
          "verdict": "avoid",
          "outcome": "전체 모델이 여전히 각 GPU에 들어가지 않을 수 있습니다",
          "explain": "DDP는 전체 모델을 복제하고 데이터 배치를 나눕니다. 메모리를 초과하는 모델 복제본을 샤딩하지는 않습니다."
        },
        {
          "label": "프레임워크의 모델 상태 샤딩 지원을 확인한 다음 대표 실행에서 최대 메모리, 통신, 수렴을 측정합니다.",
          "verdict": "best",
          "outcome": "모델 메모리 제약에 맞는 해결책을 선택합니다",
          "explain": "지원되는 샤딩 방식은 복제본 하나가 들어가지 않을 때 모델 상태를 분산할 수 있습니다. 그래도 메모리와 통신 비용을 측정해야 합니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **단일 process code에 worker만 추가합니다.** Training framework가 각 worker를 시작하고 사용하는지 확인합니다.
- **완전한 모델이 GPU 하나에 들어가지 않는데 DDP를 사용합니다.** 지원되는 model state 샤딩을 평가합니다.
- **수평 확장이 선형이라고 가정합니다.** 동기화, 입력 대기, 처리량을 측정합니다.
- **전체 batch 크기 변화를 무시합니다.** Worker별 batch와 worker 수가 달라지면 학습 동작을 재검증합니다.
- **Model weight만 확인합니다.** Gradient, optimizer state, activation, 임시 tensor도 메모리를 씁니다.
- **Profile 전에 compute를 늘립니다.** Accelerator가 놀고 있다면 입력 또는 preprocessing 병목부터 개선합니다.
:::

:::exam-lens 시험 초점
- 수직 확장과 수평 확장을 구별합니다.
- 전체 모델 복사본이 각 worker에 들어가고 batch 분할의 이점을 얻을 때 DDP를 선택합니다.
- 모델 상태가 accelerator 하나에 들어가지 않으면 지원되는 샤딩을 선택합니다.
- 동기화, 입력 처리량, batch 의미, weight 외 메모리도 고려합니다.
- Worker 사용과 validation 결과를 측정해 분산 실행을 확인합니다.
:::

## 요약
- 확장 전에 모델, 입력, 메모리, 동기화 중 실제 병목을 찾습니다.
- DDP는 모델 복사본을 worker마다 두고 데이터 batch를 나눕니다.
- Model state가 한 GPU에 들어가지 않으면 지원되는 샤딩을 평가합니다.
- Worker 추가는 통신과 batch 동작을 바꾸므로 실제 처리량과 수렴을 확인합니다.
- 학습 성능은 GPU뿐 아니라 CPU 및 storage 입력 한계에도 달려 있습니다.
