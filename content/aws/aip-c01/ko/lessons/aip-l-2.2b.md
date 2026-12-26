---
id: aip-l-2.2b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.2
lang: ko
title: 배치, 서버리스, 비동기 추론 패턴
summary: 페이로드 크기, 지연 시간 허용 범위, 트래픽 패턴에 따라 Amazon Bedrock 배치 추론, Amazon SageMaker Serverless Inference, SageMaker Asynchronous Inference 중에서 선택하는
  방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/batch-inference.html
  title: Process multiple prompts with batch inference
  checked: 2026-12-06
  expect:
  - generate responses asynchronously
  - Amazon S3 bucket
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/serverless-endpoints.html
  title: Deploy models with Amazon SageMaker Serverless Inference
  checked: 2026-12-06
  expect:
  - Serverless Inference
  - Provisioned Concurrency
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/async-inference.html
  title: Asynchronous inference
  checked: 2026-12-06
  expect:
  - Asynchronous inference
  - AsyncInferenceConfig object
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/monitoring-eventbridge.html
  title: Monitor Amazon Bedrock job state changes using Amazon EventBridge
  checked: 2026-12-06
  expect:
  - GetModelInvocationJob
  - Batch inference jobs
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
한 법률 분석 팀은 매주 대화형이 아닌 워크로드 세 가지를 실행합니다. 첫째는 파운데이션 모델을 사용해 150만 개의 계약 조항을 밤새 추출하는 작업입니다. 둘째는 짧은 폭주 사이사이에 몇 시간씩 유휴 상태로 있는 사용자 지정 PyTorch 문서 분류기 컨테이너입니다. 셋째는 450MB PDF 묶음을 받아 작업당 최대 25분이 걸리는 멀티모달 문서 파서입니다. 실시간 인스턴스를 24시간 돌리면 유휴 시간에 돈이 낭비되고, 동기식 API 게이트웨이는 25분짜리 작업에서 시간 초과가 납니다. 여러분은 Amazon Bedrock 배치 추론, Amazon SageMaker Serverless Inference, Amazon SageMaker Asynchronous Inference 중에서 골라야 합니다.
:::

## 알아야 할 핵심 내용

### Amazon Bedrock 배치 추론

Amazon Bedrock 배치 추론을 사용하면 **Amazon S3 버킷**에 저장된 파일로 많은 프롬프트 묶음을 제출하고, 응답을 S3로 **비동기적으로 생성**받을 수 있습니다. 수백만 건의 온라인 호출을 발생시키고 클라이언트 측 속도 제한을 관리할 필요가 없습니다. `InvokeModel` 또는 `Converse` API 형식으로 레코드를 묶어 배치 작업 하나를 제출하고, 완료되면 S3에서 출력 파일을 가져오면 됩니다.

Bedrock 배치 추론에 대해 문서화된 세 가지 규칙을 잘 살펴보세요:

- **프로비저닝된 모델 불가.** 배치 추론은 Provisioned Throughput 모델에서 지원되지 않습니다.
- **Converse 형식의 도구 호출 제한.** `Converse` 호출 유형으로 구성된 배치 작업은 도구 호출을 지원하지 않습니다. `toolConfig`가 포함된 레코드는 모두 400 오류로 실패합니다. 배치 작업 안에서 도구 호출이 필요하면 `InvokeModel` 호출 유형으로 작업을 만들고, 각 `modelInput`을 모델 고유 형식으로 제공하세요. 구조화된 출력은 두 호출 유형 모두에서 작동합니다.
- **이벤트 기반 모니터링.** `GetModelInvocationJob`을 반복 폴링하는 것(컴퓨팅 낭비와 API 속도 제한 위험이 있음) 대신, Amazon EventBridge 규칙을 사용해 **배치 추론 작업**의 상태 변경에 거의 실시간으로 반응하세요.

(배치 추론 요금 할인에 대한 자세한 내용은 레슨 `aip-l-4.1`에서 다룹니다.)

### Amazon SageMaker Serverless Inference와 콜드 스타트

**Amazon SageMaker Serverless Inference**는 EC2 인스턴스 유형을 고르거나 확장 정책을 작성하지 않고도 사용자 지정 ML 모델을 호스팅합니다. 트래픽이 멈추면 엔드포인트가 0까지 축소되므로, 컴퓨팅 시간과 처리된 데이터량에 대해서만 비용을 냅니다. 드물거나 예측하기 어려운 트래픽 폭주에 비용 효율적입니다.

모델이 Serverless Inference에 맞는지는 핵심 아키텍처 사양과 제한으로 결정됩니다:

- **메모리, CPU, 스토리지.** RAM은 1024MB(1GB), 2048MB, 3072MB, 4096MB, 5120MB, 6144MB(6GB) 중에서 고르며, 일반적으로 모델 크기 이상이어야 합니다. vCPU는 RAM에 비례하여 늘어나며, 모든 서버리스 엔드포인트는 5GB의 임시 디스크 스토리지를 받습니다.
- **컨테이너 설계.** 컨테이너 이미지는 최대 10GB입니다. 실시간 엔드포인트는 vCPU마다 워커 하나를 생성할 수 있지만, AWS는 서버리스 컨테이너에서는 워커를 하나만 실행하고 모델 사본을 하나만 로드할 것을 권장합니다. SageMaker는 이를 참조하는 모든 엔드포인트가 삭제될 때까지 이미지의 에스크로 사본을 SageMaker가 소유한 AWS KMS 키로 암호화합니다.
- **동시성 할당량.** 리전당 최대 50개의 서버리스 엔드포인트를 호스팅할 수 있으며, 개별 엔드포인트의 동시 호출을 최대 200개로 제한할 수 있습니다(이 한도를 넘는 호출은 스로틀링됩니다). 계정 전체의 공유 서버리스 동시성은 주요 리전(미국 동부 N. Virginia, 미국 동부 Ohio, 미국 서부 Oregon, 유럽 Ireland, 유럽 Frankfurt, 아시아 태평양 Tokyo, Singapore, Sydney 등)에서 1,000이고, 그 밖의 지원 리전에서는 500입니다.
- **콜드 스타트와 Provisioned Concurrency.** 유휴 엔드포인트가 트래픽을 받거나 동시 요청이 웜 용량을 넘어서면 컴퓨팅을 띄우는 과정에서 모델 크기, 다운로드 시간, 컨테이너 시작 시간에 따라 콜드 스타트 지연이 생깁니다. CloudWatch의 `OverheadLatency` 지표로 콜드 스타트 시간을 모니터링하세요. 예측 가능한 트래픽 폭주에서 콜드 스타트를 없애려면 **Provisioned Concurrency**를 켜세요(항상 엔드포인트의 최대 동시성 이하여야 합니다). 자원을 초기화된 상태로 유지해 밀리초 단위로 응답합니다. Provisioned Concurrency는 Application Auto Scaling으로 확장할 수 있지만, AWS는 Provisioned Concurrency를 사용하는 Serverless Inference의 Application Auto Scaling이 AWS CloudFormation에서 지원되지 않는다고 밝히고 있습니다.
- **기능 제외와 마이그레이션 규칙.** Serverless Inference는 GPU, AWS Marketplace 모델 패키지, 프라이빗 Docker 레지스트리, 다중 모델 엔드포인트, VPC 구성, 네트워크 격리, 데이터 캡처, 다중 프로덕션 변형, Model Monitor, 추론 파이프라인을 지원하지 않습니다. 서버리스 엔드포인트를 실시간 엔드포인트로 업데이트할 수는 있지만, 전환한 뒤에는 서버리스로 되돌릴 수 없습니다. 실시간 엔드포인트를 서버리스로 전환하려고 하면 `ValidationError`로 실패합니다.

### Amazon SageMaker Asynchronous Inference

**Amazon SageMaker Asynchronous Inference**는 들어오는 요청을 큐에 넣고 비동기로 처리합니다. 따라서 **큰 페이로드(최대 1GB)**, **긴 처리 시간(최대 1시간)**, 거의 실시간에 가까운 지연 시간 허용 범위가 있는 작업에 알맞은 선택입니다. Serverless Inference와 달리 SageMaker 엔드포인트 인스턴스에서 실행되며(문서화된 제외 사항이 없다면 GPU 인스턴스와 VPC 구성을 지원합니다), 요청 큐가 비어 있으면 인스턴스 수를 0까지 자동 확장할 수 있습니다.

`CreateEndpointConfig`를 호출할 때 `EndpointConfig` 안에 **`AsyncInferenceConfig` 객체**를 추가하면 비동기 모드를 켤 수 있습니다. `AsyncInferenceConfig`가 붙은 엔드포인트는 비동기 호출만 받을 수 있습니다. 호출하려면 요청 페이로드를 Amazon S3에 업로드하고, S3 위치를 **`InvokeEndpointAsync`**에 전달합니다. SageMaker는 요청 식별자와 출력 S3 위치를 즉시 반환하고 작업을 큐에 넣으며, 예측 결과를 S3에 기록하고, 선택적으로 성공 또는 오류 알림을 Amazon SNS에 게시합니다.

### 지연 시간, 페이로드, 처리량으로 선택하기

워크로드 특성을 서비스 경계에 직접 맞춰 보세요:

- 관리형 Bedrock FM을 위한 대규모 오프라인 프롬프트 데이터 세트가 있고, 대화형 응답이 필요 없으며, 엔드포인트 관리 없이 S3 입력 및 S3 출력 실행을 원하면 **Bedrock 배치 추론**을 고르세요.
- RAM 6GB 이하, 컨테이너 크기 10GB 이하의 사용자 지정 CPU 모델이고 유휴 기간과 짧은 추론 시간이 있다면 **SageMaker Serverless Inference**를 고르세요. 예측 가능한 폭주에서 `OverheadLatency` 콜드 스타트를 감당할 수 없을 때만 Provisioned Concurrency를 추가하세요.
- 페이로드가 실시간 또는 서버리스 한도를 넘거나(최대 1GB), 처리 시간이 몇 분에서 최대 1시간까지 걸리거나, 모델에 GPU 컴퓨팅이 필요하면서도 작업 사이에 0까지 축소되어야 한다면 **SageMaker Asynchronous Inference**를 고르세요.

## 실무 작동 방식

Amazon Bedrock에서 밤새 실행하는 계약 추출 배치 작업의 경우, S3 입력 파일의 각 줄은 `modelInput` JSON 객체 하나를 제공합니다. 추출 파이프라인이 도구 정의도 함께 넘기므로, 팀은 배치 작업을 `InvokeModel` 호출 유형으로 구성합니다(`Converse` 배치 작업은 `toolConfig`를 400 오류로 거부하기 때문입니다):

```json
{
  "modelInput": {
    "messages": [
      {
        "role": "user",
        "content": "Extract the governing law and termination notice days from clause 14."
      }
    ],
    "max_tokens": 1024
  }
}
```

법률 분석 팀은 이 아키텍처로 세 가지 워크로드를 실행합니다:

1. **밤사이 150만 개 조항 추출:** `modelInput`을 사용하는 JSONL 입력 파일을 Amazon S3에 업로드하고, Bedrock 배치 추론 작업을 시작합니다. `GetModelInvocationJob`을 폴링하는 대신, 작업 완료 이벤트를 잡아내는 Amazon EventBridge 규칙을 연결합니다.
2. **간헐적으로 실행되는 PyTorch 분류기:** 단일 워커 CPU 컨테이너(이미지 10GB 이하, RAM 최대 6144MB)를 SageMaker Serverless Inference에 배포하고, CloudWatch `OverheadLatency`로 콜드 스타트를 추적합니다. 아침 폭주가 지연 시간 목표를 넘을 때만 Provisioned Concurrency를 추가합니다.
3. **450MB 멀티모달 파서(런타임 25분):** 각 묶음을 Amazon S3에 업로드하고, `CreateEndpointConfig`에 `AsyncInferenceConfig`가 있는 SageMaker 엔드포인트를 구성합니다. `InvokeEndpointAsync`를 호출하고, 완료 알림을 위해 Amazon SNS를 구독하며, 큐가 비면 인스턴스를 0으로 자동 확장합니다.

### 배치, 서버리스, 비동기 추론 비교

| 패턴 | 최대 페이로드 / 실행 시간 | 콜드 스타트 / 유휴 확장 | 컴퓨팅 및 호스팅 | 핵심 제한 |
|---|---|---|---|---|
| Bedrock 배치 추론 | 대용량 S3 프롬프트 파일; 오프라인 비동기 작업 | 서버리스 관리형 작업; 유휴 인스턴스 없음 | 관리형 Bedrock 파운데이션 모델 | Provisioned Throughput 미지원; Converse 배치에서 `toolConfig` 불가 |
| SageMaker Serverless Inference | 동기 요청; RAM 최대 6144MB | 0까지 축소; `OverheadLatency`로 측정되는 콜드 스타트(Provisioned Concurrency 제외) | CPU 전용 관리형 컨테이너(이미지 최대 10GB) | GPU 불가, VPC 구성 불가, 프라이빗 레지스트리 불가, 실시간으로 되돌리기 불가 |
| SageMaker Asynchronous Inference | S3 페이로드 최대 1GB; 실행 시간 최대 1시간 | 큐에 쌓인 요청; 인스턴스 수를 0까지 자동 확장 가능 | 완전한 SageMaker 인스턴스(CPU 또는 GPU) | `AsyncInferenceConfig`를 설정하면 엔드포인트가 `InvokeEndpointAsync`만 받음 |

:::predict 보험금 청구팀은 매일 저녁 대용량 archive를 제출하고 분석가는 다음 날 아침까지 결과가 필요합니다. 별도의 고객 채팅 기능은 각 대화 중 응답해야 합니다. 각 워크로드에 어떤 추론 방식을 적용해야 합니까?
완료 기한을 맞출 수 있는 대기 archive에는 배치 추론을 사용하고, 채팅에는 동기식 real-time 경로를 사용합니다. 대화형 요청의 응답이 늦어져도 되고 대기열 응답을 허용한다면 페이로드 및 latency 요구를 기준으로 asynchronous 추론도 평가합니다. 하나의 엔드포인트를 선호할지 여부가 아니라 워크로드 일정과 응답 약정에 따라 선택합니다.
:::

:::warning 흔한 실수
- **Bedrock 배치 추론에서 `toolConfig`가 있는 `Converse` 형식을 쓰는 것.** `Converse` 배치 모드에서는 `toolConfig`가 포함된 레코드가 400 오류로 실패합니다. 배치 작업에 도구 정의가 필요하면 `InvokeModel` 호출 유형으로 바꾸세요.
- **SageMaker 실시간 엔드포인트를 서버리스로 전환하려고 하는 것.** 인스턴스 기반 실시간 엔드포인트를 서버리스로 업데이트하면 `ValidationError`가 발생하며, 서버리스를 실시간으로 바꾸는 것은 단방향입니다.
- **Serverless Inference에 GPU 또는 VPC 격리 모델을 배포하는 것.** Serverless Inference에서는 GPU와 VPC 구성이 모두 제외됩니다. 대신 실시간 또는 비동기 엔드포인트를 사용하세요.
- **서버리스 컨테이너 안에서 워커를 여러 개 띄우는 것.** 실시간 컨테이너와 달리 서버리스 컨테이너는 RAM 6GB 한도를 지키기 위해 워커를 하나만 실행하고 모델 사본을 하나만 로드해야 합니다.
- **배치 완료를 확인하려고 `GetModelInvocationJob`을 계속 폴링하는 것.** 잦은 폴링은 컴퓨팅을 소모하고 API 스로틀링 위험을 높입니다. 다음 단계는 Amazon EventBridge 이벤트로 트리거하세요.
:::

:::exam-lens 시험 핵심 포인트
- Bedrock 배치 추론은 Amazon S3에서 읽고 S3에 쓰며, `Converse` 작업에서 `toolConfig`를 거부하여 대신 `InvokeModel`을 요구하고, 프로비저닝된 모델에서는 실행되지 않으며, 상태 변경을 위해 EventBridge와 통합된다는 점을 알아 두세요.
- SageMaker Serverless Inference의 제한(RAM 1024~6144MB, 임시 스토리지 5GB, 컨테이너 최대 10GB, 엔드포인트당 최대 동시성 200, 리전 계정 동시성 500 또는 1,000, `OverheadLatency`, Provisioned Concurrency, GPU와 VPC 같은 제외 기능)을 알아 두세요.
- SageMaker Asynchronous Inference의 사양(S3를 통한 최대 1GB 페이로드, 최대 1시간 처리 시간, `CreateEndpointConfig`의 `AsyncInferenceConfig`, `InvokeEndpointAsync`, SNS 알림, 0까지 자동 확장)을 알아 두세요.
:::

## 요약

- Bedrock 배치 추론은 엔드포인트 관리 없이 S3에서 S3로 대규모 프롬프트 데이터 세트를 비동기 처리하며, EventBridge와 연동해 폴링을 없앱니다.
- SageMaker Serverless Inference는 유휴 시간에 CPU 모델을 0까지 축소하며, `OverheadLatency`로 콜드 스타트를 측정하고 Provisioned Concurrency로 예측 가능한 폭주를 미리 웜업할 수 있습니다.
- SageMaker Asynchronous Inference는 큐에 쌓인 인스턴스에서 최대 1GB 페이로드와 1시간 실행 시간을 처리하며, 유휴 시에는 0까지 확장할 수 있습니다.
- 페이로드 크기, 실행 시간, GPU/VPC 요구 사항, 지연 시간 허용 범위를 맞추면 실시간 타임아웃과 유휴 컴퓨팅 낭비를 모두 막을 수 있습니다.
