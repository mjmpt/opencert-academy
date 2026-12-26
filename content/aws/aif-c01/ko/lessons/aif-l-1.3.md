---
id: aif-l-1.3
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-1.3
lang: ko
title: 'AI/ML 개발 수명 주기: 파이프라인 단계, 모델 출처 및 프로덕션 옵션'
summary: 비즈니스 목표부터 모니터링까지 ML 파이프라인의 단계, 모델의 출처, 프로덕션에서 모델을 제공하는 방식, 각 단계를 지원하는 AWS 서비스를 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
  title: What is Amazon SageMaker AI?
  checked: 2026-11-24
  expect:
  - sagemaker
- url: https://docs.aws.amazon.com/wellarchitected/latest/machine-learning-lens/machine-learning-lens.html
  title: Machine Learning Lens (AWS Well-Architected)
  checked: 2026-11-24
  expect:
  - machine learning lens
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/sms.html
  title: Amazon SageMaker Ground Truth
  checked: 2026-11-24
  expect:
  - ground truth
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/feature-store.html
  title: Amazon SageMaker Feature Store
  checked: 2026-11-24
  expect:
  - feature store
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/studio-jumpstart.html
  title: SageMaker JumpStart (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - jumpstart
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
  title: What is Amazon Bedrock?
  checked: 2026-11-24
  expect:
  - amazon bedrock
  - foundation models
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain1.html
  title: AIF-C01 exam guide, Domain 1 (AWS)
  checked: 2026-11-24
  expect:
  - kiro
  - amazon quick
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
전력 회사는 정전 전에 현장 작업팀이 교체할 수 있도록 향후 90일 이내에 고장 날 가능성이 높은 변압기를 예측하고자 합니다. 지난 분기에 한 데이터 사이언티스트가 노트북에서 유망한 모델을 만들었지만, 이를 프로덕션에 올리는 방법이나 소유자, 정확도를 유지하는 방법을 아는 사람이 없습니다. 운영 관리자는 티켓을 올립니다. "2단계 자금을 승인하기 전에 데이터에서 라이브 모델까지 명확한 단계와 지정된 AWS 서비스를 갖춘 반복 가능한 프로세스가 필요합니다." 클라우드 아키텍트가 수명 주기를 수립합니다.
:::

## 알아야 할 핵심 내용

### ML 파이프라인의 단계

AWS Well-Architected Machine Learning Lens는 ML 수명 주기를 일련의 단계로 설명합니다. 쉽게 풀면 다음과 같습니다.

1. **비즈니스 목표 및 문제 프레이밍(Business goal and problem framing).** 모델이 어떤 결정을 지원할 것이며 성공은 어떻게 측정할 것인가? "계획되지 않은 변압기 정전을 20% 줄인다"는 목표입니다. 프레이밍은 이를 ML 작업으로 바꿉니다: 90일 이내 고장 여부(예/아니오)를 예측하는 이진 분류입니다.
2. **데이터 수집(Data collection).** 센서 판독값, 유지보수 기록, 날씨 및 자산 연식을 원본 시스템에서 Amazon S3와 같은 중앙 저장소로 모읍니다.
3. **데이터 준비(전처리, Data preparation / pre-processing).** 결측치를 정리하고 단위를 통일하며 소스를 조인한 뒤 학습, 검증 및 테스트 세트로 분할합니다.
4. **특성 공학(Feature engineering).** 원시 데이터를 모델이 학습할 수 있는 입력으로 변환합니다. 예를 들어 "30일간 평균 오일 온도" 또는 "마지막 점검 이후 경과 일수"입니다. 특성은 특성 저장소(feature store)에 저장하고 공유할 수 있습니다.
5. **레이블링(Labeling).** 지도 학습에서는 각 학습 예시에 정답이 필요합니다. 여기서는 해당 변압기가 판독 시점으로부터 90일 이내에 고장 났는지 여부입니다.
6. **모델 학습(Model training).** 학습 데이터에서 알고리즘을 실행합니다.
7. **하이퍼파라미터 튜닝(Hyperparameter tuning).** 트리 깊이나 학습률과 같은 알고리즘의 여러 설정을 시도하고 최상의 값을 유지합니다.
8. **평가(Evaluation).** 프레이밍 시점에 선택한 지표를 사용하여 모델이 보지 못한 데이터에서 성능을 측정합니다.
9. **배포(Deployment).** 엔드포인트, 배치 작업 또는 API를 통해 모델을 추론에 사용할 수 있게 만듭니다.
10. **모니터링 및 피드백(Monitoring and feedback).** 프로덕션에서 모델을 관찰하고 데이터나 품질의 드리프트(drift)를 감지하며 새로 레이블이 지정된 데이터를 다시 학습에 투입합니다.

파이프라인은 직선이 아니라 순환 고리입니다. 모니터링 결과는 다시 데이터 수집과 학습으로 작업을 보냅니다.

### 각 단계별 AWS 서비스

| 단계 | AWS 서비스 또는 기능 |
|---|---|
| 데이터 수집 및 저장 | Amazon S3, AWS Glue |
| 데이터 준비 | SageMaker Data Wrangler, AWS Glue |
| 특성 저장 및 공유 | SageMaker Feature Store |
| 데이터 레이블링 | SageMaker Ground Truth |
| 학습 및 튜닝 | SageMaker AI training jobs, automatic model tuning |
| 코드 없이 구축 | SageMaker Canvas |
| 사전 학습 및 공개 모델 | SageMaker JumpStart, Amazon Bedrock |
| 모델 등록 및 승인 | SageMaker Model Registry |
| 배포 | SageMaker AI endpoints, batch transform |
| 모니터링 | SageMaker Model Monitor |
| 전체 흐름 자동화 | SageMaker Pipelines |

시험 가이드는 비즈니스 사용자가 데이터, 보고서 및 AI 어시스턴트를 다루는 작업 공간인 **Amazon Quick**과 개발자가 코드를 작성하고 수정할 수 있도록 돕는 AWS AI 도구인 **Kiro**도 언급합니다. 각 도구가 어디에 위치하는지만 파악하면 됩니다: Quick은 비즈니스 사용자 측, Kiro는 개발자 측, Bedrock과 SageMaker AI는 모델 구축 및 실행용입니다.

### 모델의 출처

- **오픈소스 또는 서드파티 사전 학습 모델.** 다른 사람이 대규모 데이터로 이미 학습한 모델에서 시작합니다. SageMaker JumpStart와 Amazon Bedrock이 많은 모델을 제공합니다. 시간과 학습 비용을 절약할 수 있습니다.
- **파인튜닝된 모델(Fine-tuned models).** 사전 학습된 모델을 가져와 자체 데이터로 특정 작업에 맞게 추가 학습합니다.
- **처음부터 학습한 커스텀 모델(Custom models trained from scratch).** 자체 데이터로 직접 모델을 구축합니다. 변압기 고장 예측 같은 테이블형 문제에서는 흔하고 비용도 합리적입니다. 거대 파운데이션 모델의 경우 처음부터 학습하는 것은 비용 대비 가치가 거의 없습니다.

### 프로덕션에서 모델을 사용하는 방법

| 옵션 | 의미 | 트레이드오프 |
|---|---|---|
| 관리형 API 서비스(Managed API service) | Amazon Bedrock의 파운데이션 모델처럼 공급자가 호스팅하는 모델 호출 | 관리할 인프라 없음, 사용량 기반 과금, 런타임에 대한 제어권 감소 |
| 자체 호스팅 API(Self-hosted API) | SageMaker AI 엔드포인트나 직접 운영하는 컨테이너 등 자체 엔드포인트에 모델 배포 | 완전한 제어권과 사용자 지정 가능, 용량 산정, 확장, 패치 및 비용 부담 필요 |

## 실무 작동 방식

아키텍트는 2단계 수명 주기 계획을 작성합니다.

```text
변압기 고장 모델: 수명 주기 계획 (티켓 OPS-3310)

목표       12개월 안에 계획되지 않은 변압기 정전을 20% 줄임
문제 설정  이진 분류: 90일 이내 고장 여부(예/아니요), 자산별 주간 점수
데이터     SCADA 센서 내보내기 + 유지 보수 시스템 + 기상 -> s3://grid-ml-raw/
준비       Glue 작업을 매일 밤 실행: 자산별 주간 정제, 결합, 집계
특성       oil_temp_avg_30d, load_peak_7d, age_years, days_since_service
           -> SageMaker Feature Store (신뢰성 팀과 공유)
레이블     정전 기록에서 도출: failed_within_90d = 1 / 0
학습       SageMaker AI 학습 작업, XGBoost 내장 알고리즘, 재현율 기준 튜닝
평가       2025년 홀드아웃, 정밀도 0.30에서 최소 재현율 0.75
등록       SageMaker Model Registry, 상태 PendingManualApproval
배포       매주 월요일 05:00에 배치 변환 -> 현장 작업팀용 목록
모니터링   입력 데이터에 SageMaker Model Monitor 적용, 재현율은 분기별 검토
재학습     분기마다, 또는 드리프트 경보가 울릴 때
```

### 여기서 배치와 자체 호스팅을 선택한 이유

현장 작업팀은 월요일 아침에 주간 계획을 세웁니다. 밀리초 단위의 점수가 필요하지 않으므로 주간 배치 변환이 실시간 엔드포인트보다 저렴합니다. 모델은 전력 회사의 자체 데이터로 만든 커스텀 XGBoost 모델이므로 관리형 FM API로 호출하지 않고 SageMaker AI에서 자체 호스팅합니다.

### 단계별 담당자 지정

계획에는 단계별 소유자를 명시합니다. 데이터 엔지니어링 팀은 수집과 준비를 담당하고, 데이터 사이언티스트는 학습과 평가를 담당하며, 운영 관리자는 레지스트리에서 모델을 승인하고, 플랫폼 팀은 배포와 모니터링을 담당합니다. 명확한 소유권이 노트북 실험을 실제 제품으로 바꾼 핵심입니다.

### 예제: 인수인계 단계에서 수명 주기를 감사 가능하게 만들기

전력 회사의 노트북은 실험일 뿐, 아직 운영 절차가 아닙니다. 문제 정의 단계에서 고장 대응 시간 범위, 점수 계산 주기, 사업 측정 지표를 기록해 데이터 파이프라인과 평가가 같은 목표를 지원하게 하세요. 데이터 원본마다 담당자를 지정하고 재현 가능한 스냅샷 또는 버전 참조를 보존하세요. 전처리 단계에서는 조인, 결측값, 특성 계산을 문서화해 다음 실행에서 비교 가능한 입력을 만들도록 하세요. 학습 기록에는 코드, 데이터, 매개변수를 모델 산출물과 연결해야 합니다. 평가에는 분할 보류 표본과 고장 누락 대 불필요한 점검의 운영 비용을 반영하는 지표를 사용하세요. 배포 전에 결과를 검토하고 승격을 승인할 사람을 기록하세요. 출시 후에는 점수마다 모델 버전을 기록하고 기준선과 비교해 입력 데이터 및 모델 품질을 모니터링하세요. 감지된 변화는 검토 작업을 생성해야 하며, 조용히 재학습해 배포 산출물을 교체해서는 안 됩니다. 팀의 담당자 표에는 데이터 수집, 특성, 학습, 승인, 엔드포인트 또는 배치 운영, 재학습을 포함해야 합니다. 이러한 기록이 있으면 운영팀은 주간 목록을 어떤 모델이 생성했는지 설명하고, 결과를 재현하며, 품질이 나쁜 버전으로 되돌릴 수 있습니다. 또한 모델 결과가 데이터 수집 및 처리 비용을 계속 정당화하는지도 확인할 수 있습니다.

### 출시 검토: 롤백 경로 보존하기

전력 회사는 후보 모델을 노트북 지표만이 아니라 현재 운영 절차와 비교해야 합니다. 예상 주간 목록의 크기, 정상 변압기에 작업 인력을 보내는 비용, 임박한 고장을 놓칠 위험을 문서화하세요. 새 버전이 예상 밖의 변화를 만들면 롤백할 수 있도록 이전 승인 모델을 사용할 수 있게 유지하세요. 점수 목록에는 모델 버전과 생성 시각을 표시해야 합니다. 현장 피드백은 검증을 거친 뒤에만 라벨이 붙은 근거로 팀에 전달하세요. 이러한 결정은 기술 모니터링을 책임 있는 서비스 담당자와 품질 변화에 대한 실질적인 대응으로 연결합니다.

:::predict 변압기 모델은 노트북에서 유망해 보였지만 운영 담당자를 알 수 없고 학습을 재현할 수도 없습니다. 두 번째 단계에서 어떤 수명 주기 근거를 요구해야 합니까?
수집 및 전처리된 데이터부터 특성, 라벨, 학습, 튜닝, 분할 보류 평가까지 반복 가능하고 버전이 관리되는 파이프라인을 요구하세요. 지정된 담당자가 승인을 기록하며 모델을 등록하고, 점수와 함께 배포 버전을 기록하고, 모니터링과 재학습 담당자를 정하세요. 지속 사용을 정당화하는 운영 지표도 정의하세요.
:::
```oca-lab
{
  "id": "aif-c01-transformer-lifecycle-release",
  "type": "branch",
  "title": "변압기 노트북을 통제되는 운영 모델로 전환하기",
  "start": "repeat",
  "nodes": {
    "repeat": {
      "prompt": "전력 회사에는 유망한 노트북이 있지만 학습을 재현할 수 없고 모델 담당자도 지정하지 못했습니다. 두 번째 단계 계획에서 먼저 무엇을 정해야 합니까?",
      "choices": [
        {
          "label": "지정된 단계별 담당자와 함께 데이터, 코드, 특성, 학습 구성을 버전 관리하는 반복 가능한 파이프라인을 만드세요.",
          "verdict": "best",
          "outcome": "팀은 실행을 재현하고 각 인수인계 단계의 책임자가 누구인지 확인할 수 있습니다.",
          "explain": "노트북만으로는 반복 가능한 운영 절차를 기록할 수 없습니다. 입력, 코드, 설정, 담당자를 연결하면 학습 과정을 추적할 수 있습니다.",
          "next": "promote"
        },
        {
          "label": "노트북 결과를 곧바로 배포하고 각 현장 팀이 어떤 점수 목록이 최신인지 판단하게 하세요.",
          "verdict": "avoid",
          "outcome": "현장 팀마다 추적되지 않는 모델 산출물을 근거 없이 평가하거나 담당자도 정하지 않은 채 사용할 수 있습니다.",
          "explain": "운영에는 확인된 모델 버전, 통제된 배포, 명확한 책임이 필요합니다. 비공식 배포로는 수명 주기 근거를 확보할 수 없습니다."
        }
      ]
    },
    "promote": {
      "prompt": "반복 가능한 실행으로 후보 모델이 만들어졌습니다. 현장 팀이 주간 점수를 사용하기 전에 어떤 관문을 거쳐야 합니까?",
      "choices": [
        {
          "label": "합의한 고장 지표로 분할 보류 데이터에서 평가하고, 후보를 등록한 뒤, 배포 전에 지정된 담당자의 승인을 받으세요.",
          "verdict": "best",
          "outcome": "승격된 산출물에는 문서화된 근거와 책임 있는 승인자가 있습니다.",
          "explain": "분할 보류 평가는 일반화 성능을 확인합니다. 등록과 승인은 운영에 사용할 모델을 감사 가능하게 합니다. 지표는 명시된 운영 목표를 반영해야 합니다."
        },
        {
          "label": "최근 학습한 모델이 더 정확하다는 근거로 가장 최신 실행 결과를 승격하세요.",
          "verdict": "avoid",
          "outcome": "새 모델은 품질이 전력 회사 요건을 충족한다는 증거 없이 현장 팀에 전달될 수 있습니다.",
          "explain": "최신이라는 사실은 평가 결과가 아닙니다. 승격 전에 보지 않은 데이터에서 후보 성능을 비교하고 승인 기록을 남기세요."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **문제 프레이밍을 건너뛰는 것.** 명확한 목표와 성공 지표가 없으면 팀은 모델이 충분히 좋은지 판단할 수 없습니다.
- **테스트 데이터가 학습으로 유출되는 것.** 테스트 세트가 학습이나 특성 설계에 영향을 미치면 평가 점수가 실제 성능보다 부풀려져 보입니다.
- **배포를 끝으로 취급하는 것.** 데이터가 변함에 따라 모델 성능이 저하됩니다. 모니터링과 재학습은 수명 주기의 일부입니다.
- **파운데이션 모델을 처음부터 학습하는 것.** 사전 학습된 모델에서 시작하여 적용하세요. 전체 사전 학습은 비용이 훨씬 더 많이 듭니다.
- **Ground Truth와 Model Monitor를 혼동하는 것.** Ground Truth는 학습 전에 데이터를 레이블링합니다. Model Monitor는 배포 후에 모델을 감시합니다.
:::

:::exam-lens 시험 핵심 포인트
- ML 파이프라인 단계를 순서대로 나열하고 각 단계의 산출물을 말할 수 있어야 합니다.
- 주어진 단계를 지원하는 AWS 서비스(Ground Truth, Feature Store, Data Wrangler, Model Registry, Model Monitor, Pipelines)를 지명할 수 있어야 합니다.
- 모델 출처인 사전 학습 오픈소스 모델, 파인튜닝된 모델, 커스텀 학습을 설명할 수 있어야 합니다.
- 프로덕션에서 모델을 사용할 때 관리형 API 서비스와 자체 호스팅 API를 비교할 수 있어야 합니다.
- Amazon Bedrock, SageMaker AI, Amazon Quick 및 Kiro가 어디에 속하는지 구분할 수 있어야 합니다.
:::

## 요약

- ML 수명 주기는 비즈니스 목표에서 출발해 데이터, 특성, 학습, 평가, 배포를 거쳐 모니터링으로 이어지며 다시 순환합니다.
- SageMaker AI는 Ground Truth, Feature Store, 학습, Model Registry, 엔드포인트, Model Monitor, Pipelines 등 대부분의 단계를 다룹니다.
- 모델은 사전 학습된 소스, 파인튜닝 또는 커스텀 학습을 통해 확보합니다.
- 관리형 API는 인프라 작업을 없애 주고, 자체 호스팅 엔드포인트는 더 많은 노력과 비용 대신 더 큰 제어권을 제공합니다.
- 모델이 지속적으로 관리되도록 각 단계에 담당자를 지정해야 합니다.
