---
id: aip-l-1.2c
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.2
lang: ko
title: 파운데이션 모델 사용자 지정과 수명 주기 관리
summary: 미세 조정, 강화 미세 조정, 모델 증류, 사용자 지정 모델 가져오기, SageMaker JumpStart 미세 조정, Model Registry 버전 관리 및 배포 중에서 선택하는 방법을 다룹니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/custom-models.html
  title: Customize your model to improve its performance for your use case
  checked: 2026-12-06
  expect:
  - Supervised fine-tuning
  - Reinforcement fine-tuning
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-distillation.html
  title: Customize a model with distillation in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - synthetic data
  - requestMetadata
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/import-pre-trained-model.html
  title: Import a pre-trained model into Amazon Bedrock
  checked: 2026-12-06
  expect:
  - custom model import jobs
  - proprietary model weights
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-registry.html
  title: Model Registration Deployment with Model Registry
  checked: 2026-12-06
  expect:
  - Model Registry
  - approval status
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/jumpstart-fine-tune.html
  title: Fine-Tune a Model
  checked: 2026-12-06
  expect:
  - transfer learning
  - model.tar.gz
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
의료 소프트웨어 공급업체는 임상 퇴원 요약을 엄격한 기관 JSON 스키마에 맞게 정리하는 추출 모델이 필요합니다. 대형 플래그십 모델에 프롬프트를 보내면 정확도는 높지만, 토큰당 추론 비용과 응답 지연 시간이 프로덕션 예산을 초과합니다. 한편 다른 팀은 이미 Amazon SageMaker AI에서 독자적인 오픈 웨이트 모델을 학습시켰으며, 모델이 프로덕션에 도달하기 전에 통합된 추론, 엄격한 버전 계보, 공식 배포 승인을 원합니다. 각 팀에 맞는 사용자 지정 방식을 선택하고, 버전이 관리되는 수명 주기 거버넌스를 세워야 합니다.
:::

## 알아야 할 핵심 내용

### Amazon Bedrock의 지도 미세 조정과 강화 미세 조정

Amazon Bedrock은 세 가지 관리형 사용자 지정 방식을 지원합니다. 요금은 처리된 토큰(학습 코퍼스의 토큰 수에 에포크 수를 곱한 값)에 사용자 지정 모델별 월간 모델 스토리지 요금을 더해 청구됩니다.

- **지도 미세 조정(Supervised fine-tuning).** `us-east-1`이나 `us-west-2` 같은 지원 리전에서 지원되는 파운데이션 모델(일부 Amazon Nova, Claude 3 Haiku, Meta Llama 모델 등)을 입력과 출력 쌍으로 이루어진 레이블 데이터 세트로 학습시킵니다. 모델 파라미터를 조정하면 학습 데이터에 나타난 정확한 작업 패턴에 대한 정확도가 향상됩니다.
- **강화 미세 조정(Reinforcement fine-tuning).** 레이블이 지정된 출력 쌍 대신 피드백 기반 학습으로 정렬을 개선합니다. 프롬프트 데이터 세트나 기존 Bedrock 호출 로그를 제공하고, 후보 출력을 채점하는 보상 함수를 AWS Lambda에 정의합니다. Bedrock은 반복 학습을 자동화하고 학습 진행 상황을 추적할 수 있도록 실시간 지표를 보여 줍니다.

### 더 작고 빠른 모델을 위한 모델 증류

대형 교사 모델이 이미 품질 목표를 충족하지만 프로덕션에서 비용이 너무 많이 들거나 실행 속도가 너무 느리다면, **모델 증류(model distillation)**는 그 능력을 더 작고, 더 빠르고, 비용 효율적인 학생 모델로 옮깁니다. Amazon Bedrock은 증강된 데이터를 학습 세트와 검증 세트로 나누고, 결과로 만들어진 증류 모델을 계정 안에서 비공개로 유지하는 단일 워크플로로 증류를 자동화합니다.

증류 작업에 데이터를 공급하는 방법은 두 가지입니다.

- **프롬프트 `.jsonl` 데이터 세트(선택적 골든 예시 포함).** Bedrock은 교사 모델을 호출하고, 독자적인 데이터 합성 기법을 적용하여 다양한 합성 데이터(최대 15,000개의 프롬프트-응답 쌍)를 생성할 수 있습니다. 이 합성에는 교사 모델의 온디맨드 추론 요금이 발생합니다.
- **CloudWatch 및 S3 호출 로그.** 호출 로깅이 활성화되어 있으면 `InvokeModel` 또는 `Converse` 호출에 첨부된 `requestMetadata`를 사용하여 로그를 필터링할 수 있습니다. 증류 작업의 교사 모델이 로그에 기록된 모델과 일치한다면, 프롬프트만 전달하여 Bedrock이 교사 응답을 다시 생성하도록 하거나, 기록된 프롬프트-응답 쌍을 교사 응답을 다시 생성하지 않고 그대로 재사용할 수 있습니다.

| 사용자 지정 방식 | 학습 신호 | 주요 장점 | 핵심 요구 사항 또는 비용 참고 |
|---|---|---|---|
| 지도 미세 조정 | 레이블이 지정된 입력-출력 쌍 | 특정 스타일이나 작업 출력을 학습 | 지원 리전의 지원 FM; 토큰 수 곱하기 에포크 수로 청구 |
| 강화 미세 조정 | AWS Lambda 보상 함수 | 완전한 정답 레이블 없이 품질 정렬 | 프롬프트 데이터 세트 또는 로그와 Lambda 보상 로직 필요 |
| 모델 증류 | 교사 응답 또는 호출 로그 | 교사 품질을 더 작은 학생 모델로 압축 | 최대 15,000쌍의 데이터 합성은 교사 온디맨드 요금으로 청구 |
| 사용자 지정 모델 가져오기 | 사전 학습된 외부 가중치 | 독자적인 가중치를 Bedrock으로 가져옴 | 오픈 소스 FM 또는 SageMaker에서 학습한 Amazon Nova 지원 |
| SageMaker JumpStart 미세 조정 | S3의 `data.csv` 또는 `.jpg` 클래스 폴더 | GPU 인스턴스와 하이퍼파라미터에 대한 완전한 제어 | S3 버킷은 동일한 AWS 리전에 있어야 함 |

### 외부 모델과 SageMaker에서 학습한 모델 가져오기

데이터 과학 팀이 Amazon Bedrock 외부에서 이미 모델을 사용자 지정했다면, 두 가지 가져오기 경로가 있습니다.

- **사용자 지정 모델 가져오기 작업.** 독자적인 모델 가중치를 가진 사용자 지정 오픈 소스 파운데이션 모델(예: Llama 또는 Mistral AI)을 가져와 온디맨드 추론을 실행하고 Bedrock 기능을 사용합니다.
- **Amazon Nova용 사용자 지정 모델 생성.** 전문화된 SageMaker AI 학습 레시피를 사용하여 Amazon SageMaker AI에서 미세 조정한 Amazon Nova 모델을 가져옵니다.

Amazon SageMaker JumpStart에서 직접 미세 조정할 때는 모델 카드에 `fine-tunable`이 `Yes`로 표시된 모든 모델에 대해 전이 학습을 수행합니다. 학습 데이터는 **같은 AWS 리전**에 있는 Amazon S3 버킷에 두어야 합니다(텍스트 모델은 1열에 정수 클래스 레이블, 2열에 텍스트가 있는 `data.csv`가 필요하고, 비전 모델은 `.jpg` 파일을 담은 클래스별 하위 디렉터리가 필요합니다). `p3.2xlarge`(GPU 1개), `p3.8xlarge`(GPU 4개), `p3.16xlarge`(GPU 8개), `p3dn.24xlarge`(GPU 8개) 같은 GPU 컴퓨팅을 선택하고, `p2` 또는 `g4` 옵션 중에서도 고를 수 있습니다. 하이퍼파라미터로는 `Epochs`, `Learning rate`, `Batch size`를 조정하며, 다중 GPU 인스턴스에서는 GPU당 배치 크기에 GPU 수를 곱합니다. JumpStart는 학습된 아티팩트를 `model.tar.gz`로 S3에 출력하고, 상위 모델, 학습 작업 ARN, 출력 경로를 기록합니다.

### Model Registry의 버전 관리, 거버넌스 및 수명 주기

사용자 지정 모델을 학습시키는 것은 운영상 과제의 절반일 뿐입니다. 버전이 진화하면서 팀은 재현 가능한 거버넌스도 필요합니다. Amazon SageMaker Model Registry는 프로덕션 모델을 위한 중앙 카탈로그를 제공합니다.

- **카탈로그화와 계보.** 하나의 문제를 해결하는 모델의 반복본을 **Model Package Group**(Model Group)으로 묶고, 각 파이프라인 실행을 번호가 매겨진 **모델 버전**으로 등록하며, 그룹을 **Collections**로 정리합니다. Model Registry는 재현성을 위해 계보를 추적하고, 학습 지표 메타데이터를 연결하며, Amazon SageMaker Model Cards를 보여 줍니다.
- **스테이징, 승인 및 배포.** 모델 수명 주기 진행을 위한 스테이징 구조를 정의하고, 승격 전에 각 버전의 **승인 상태**를 관리하며, 승인된 모델을 사용자 간에 공유하고, 새 버전이 승인되면 자동화된 CI/CD 프로덕션 배포를 트리거합니다.

## 실무 작동 방식

의료 팀은 프로덕션에서 대형 교사 모델을 사용하면서, `Converse` API 호출에 `requestMetadata`로 퇴원 요약 요청에 태그를 답니다. 호출 로깅이 활성화되어 있으면, 이렇게 태그된 로그는 나중에 Amazon Bedrock 모델 증류 작업에 기록된 프롬프트-응답 쌍을 제공하여, 교사 출력을 다시 생성하는 비용을 치르지 않고 더 작은 학생 모델을 학습시키는 데 사용할 수 있습니다.

```python
import boto3

client = boto3.client("bedrock-runtime", region_name="us-east-1")
MODEL_ID = "anthropic.claude-opus-4-7"

response = client.converse(
    modelId=MODEL_ID,
    messages=[
        {
            "role": "user",
            "content": [
                {
                    "text": "Extract diagnosis and follow-up instructions as JSON."
                }
            ],
        }
    ],
    requestMetadata={
        "useCase": "discharge-summary-json",
        "environment": "production",
    },
)

print(response["output"]["message"]["content"][0]["text"])
```

한편 데이터 과학 팀은 SageMaker 파이프라인에서 미세 조정된 JumpStart `model.tar.gz` 아티팩트를 SageMaker Model Registry의 Model Group에 등록합니다. 검토자는 첨부된 학습 지표와 Model Card를 확인하고 모델 버전의 승인 상태를 업데이트합니다. 그러면 CI/CD 파이프라인이 승인된 버전을 스테이징을 거쳐 프로덕션으로 승격하거나, 오픈 웨이트 또는 Nova 사용자 지정 모델을 Amazon Bedrock으로 가져와 통합 호출에 사용합니다.

:::predict 지원팀은 현재 모델이 계획보다 비싸 작은 모델을 원합니다. 후보는 distillation을 완료했지만, holdout 집합에서 필수 필드를 더 자주 누락합니다. 현재 모델을 교체해야 합니까?
아니요. 비용 목표가 응답 계약보다 우선할 수 없습니다. 실패를 조사하고 후보나 예시를 수정한 뒤 배포 전에 holdout 요구 사항으로 평가를 반복하는 동안 현재 버전을 유지하십시오.
:::

측정된 격차에 따라 customization을 선택하십시오. 프롬프트와 retrieval로 필요한 맥락과 형식을 제공할 수 있다면 입증된 이득 없이 추가 학습만 늘어납니다. 반복 가능한 응답 패턴을 가르칠 labeled example이 필요할 때는 supervised fine-tuning이 적합합니다. 정의된 기준으로 출력을 평가하는 학습 신호가 있는 사용 사례에는 reinforcement fine-tuning이 맞습니다. distillation은 더 큰 모델이 생성한 학습 예시로 작은 모델에 동작을 전달할 수 있지만, 팀은 해당 예시와 결과 모델을 검토해야 합니다. Custom 모델 import와 SageMaker JumpStart는 서로 다른 제어 경로를 제공하므로 선택 전에 hosting 및 수명 주기 책임을 비교하십시오.

각 후보와 함께 dataset 출처 및 평가 근거를 보관하십시오. 학습 예시와 동작 확인용 holdout 사례를 분리하고 customization을 정당화한 정확한 작업에서 실패를 살펴보십시오. 학습 작업 성공은 작업이 완료되었다는 뜻일 뿐 애플리케이션에 적합한 모델임을 보여주지 않습니다. Model Registry에서 후보 버전을 관리하고 배포를 의도적이고 검토 가능한 단계로 만드십시오. 출시 후 평가 때 사용한 품질 지표와 운영 신호를 계속 관찰하십시오. 성능이 허용 범위 아래로 떨어지면 최신 버전이 자동으로 더 낫다고 여기지 말고 문서화된 롤백 또는 재학습 절차를 따르십시오.

:::warning 흔한 실수
- **일치하지 않는 호출 로그에서 증류하는 것.** 호출 로그의 프롬프트-응답 쌍을 재사용한다면, 증류 작업에 구성된 교사 모델이 로그에 기록된 모델과 일치해야 합니다. 그렇지 않으면 로그가 무시됩니다.
- **증류에서 합성 데이터 요금을 간과하는 것.** Bedrock 데이터 합성을 활성화하면 데이터 세트가 최대 15,000쌍까지 늘어나며, 계정에는 교사 모델의 온디맨드 추론 요금이 청구됩니다.
- **SageMaker JumpStart 학습 데이터를 다른 리전에 두는 것.** 교차 리전 요청은 지원되지 않으므로, S3 학습 버킷은 SageMaker 환경과 같은 AWS 리전에 있어야 합니다.
- **다중 GPU 인스턴스에서 배치 크기 조정을 잊는 것.** `p3.8xlarge`(GPU 4개) 같은 다중 GPU 인스턴스에서는 전체 배치 크기를 GPU 전체에 나누거나, GPU당 배치 크기에 GPU 수를 곱해야 합니다.
- **Nova와 오픈 소스 모델에 잘못된 Bedrock 가져오기 워크플로를 사용하는 것.** 오픈 웨이트(Llama, Mistral AI)는 사용자 지정 모델 가져오기 작업을 사용하고, SageMaker에서 학습한 Amazon Nova 모델은 전문화된 SageMaker 학습 레시피와 Bedrock 사용자 지정 모델 생성이 필요합니다.
:::

:::exam-lens 시험 핵심 포인트
- Bedrock 사용자 지정 방식을 요구 사항에 맞출 수 있어야 합니다. 지도 미세 조정(레이블 쌍), 강화 미세 조정(Lambda 보상 함수), 모델 증류(`.jsonl` 프롬프트 또는 `requestMetadata`로 필터링된 호출 로그를 사용한 교사-학생 압축)가 여기에 해당합니다.
- Bedrock의 두 가지 가져오기 경로를 알아야 합니다. 오픈 소스 FM은 사용자 지정 모델 가져오기 작업을, 미세 조정된 Amazon Nova 모델은 전문화된 SageMaker AI 레시피와 사용자 지정 모델 생성을 사용합니다.
- SageMaker JumpStart 미세 조정 요구 사항을 기억해야 합니다. `fine-tunable: Yes`, 같은 리전의 S3 버킷, `data.csv` 대 `.jpg` 하위 디렉터리, `Epochs`/`Learning rate`/`Batch size`, `model.tar.gz` 출력이 해당합니다.
- SageMaker Model Registry 개념을 알아야 합니다. Model Package Group, 모델 버전, Collections, Model Cards, 계보, 스테이징 구조, 승인 상태, CI/CD 자동화가 여기에 해당합니다.
:::

## 요약

- 레이블 기반 작업 적응에는 지도 미세 조정을, AWS Lambda 보상 함수가 정적 레이블보다 품질을 더 잘 평가할 때는 강화 미세 조정을, 교사 정확도를 더 작고 저렴한 학생 모델로 옮기려면 증류를 사용하십시오.
- 증류 작업이 기존 호출 로그를 필터링하고 재사용할 수 있도록, 프로덕션 `InvokeModel` 또는 `Converse` 요청에 `requestMetadata` 태그를 붙이십시오.
- 외부 오픈 소스 모델은 사용자 지정 모델 가져오기 작업으로 가져오고, SageMaker에서 학습한 Nova 모델은 전문화된 학습 레시피를 사용하여 Amazon Bedrock으로 가져오십시오.
- SageMaker Model Registry에서 모델 버전, 학습 지표, 계보, 스테이징 수명 주기, 승인 상태를 추적하여 안전한 CI/CD 배포를 자동화하십시오.
