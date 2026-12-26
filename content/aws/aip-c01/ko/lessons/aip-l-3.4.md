---
id: aip-l-3.4
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-3.4
lang: ko
title: '실무의 책임 있는 AI: 공정성 점검, 휴먼 리뷰, 남용 탐지'
summary: SageMaker Clarify로 편향 및 설명 가능성 분석을 구현하고, Amazon A2I로 휴먼 리뷰 루프를 구성하며, Amazon Bedrock에서 자동 검토와 휴먼 리뷰를 활용하여 남용을 탐지하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/clarify-configure-processing-jobs.html
  title: Fairness, model explainability and bias detection with SageMaker Clarify
  checked: 2026-12-06
  expect:
  - Pre-training bias metrics
  - shadow endpoint
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/a2i-use-augmented-ai-a2i-human-review-loops.html
  title: Using Amazon Augmented AI for Human Review
  checked: 2026-12-06
  expect:
  - low-confidence predictions
  - built-in human review workflows
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/abuse-detection.html
  title: Amazon Bedrock abuse detection
  checked: 2026-12-06
  expect:
  - abuse detection mechanisms
  - automated offline abuse detection
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/automated-review-human-review.html
  title: Automated review and human review in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - mode to aws_review
  - Enterprise Frontier Safeguards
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
규제를 받는 대출 기관이 AWS에서 두 가지 AI 시스템을 운영합니다. 하나는 Amazon SageMaker AI에서 학습되고 호스팅되는 사용자 지정 신용 위험 분류기이고, 다른 하나는 Amazon Bedrock 위에 만든 내부 심사 어시스턴트입니다. 연례 컴플라이언스 감사를 앞두고 위험 위원회는 세 가지 문제를 제기합니다. 첫째, 팀에는 대출 분류기에 대한 학습 전과 학습 후의 공정성 지표, 특성 기여도, 운영 중 드리프트 기준선이 문서로 정리되어 있지 않습니다. 둘째, 필기가 알아보기 어려운 스캔된 주택담보대출 신청서가 추출 신뢰도가 낮아도 여전히 자동 결정으로 바로 넘어갑니다. 셋째, 법률 자문은 Amazon Bedrock이 남용 탐지를 위해 프롬프트와 출력을 언제 보관하는지, AWS 검토자가 플래그된 대화 기록을 언제 검사할 수 있는지, 그리고 고객 관리 검토 프로그램이나 서비스 제어 정책(SCP)이 이 동작을 어떻게 바꾸는지 알고 싶어 합니다. 자동 편향 점검, 휴먼 리뷰 루프, Bedrock 안전 검토 통제를 포함하는 책임 있는 AI 아키텍처를 설계해야 합니다.
:::

## 알아야 할 핵심 내용

### SageMaker Clarify를 이용한 공정성과 설명 가능성

Amazon SageMaker Clarify는 ML 팀이 편향을 탐지하고, 특성 기여도를 사용하여 예측을 설명하며, 운영 중인 모델을 편향 드리프트와 특성 기여도 드리프트에 대해 모니터링하고, 위험, 컴플라이언스, 규제 담당자를 위한 거버넌스 보고서를 생성하도록 돕습니다. 참고로 Amazon SageMaker Clarify는 더 이상 신규 고객에게 제공되지 않습니다. 기존 고객은 AWS가 보안과 가용성을 유지하는 동안 정상적으로 계속 서비스를 사용할 수 있지만, 새로운 기능은 추가되지 않습니다.

SageMaker Clarify 처리 작업은 전용 SageMaker Clarify 컨테이너 이미지 안에서 실행됩니다. 이 작업은 Amazon S3에서 입력 데이터 세트와 JSON 분석 구성 파일을 읽고, 분석 결과를 다시 S3에 기록합니다. 결과에는 편향 지표와 전역 특성 기여도가 담긴 JSON 파일, 시각화 보고서, 지역 특성 기여도를 위한 별도 파일이 포함됩니다. Clarify 처리 작업은 ML 수명 주기의 여러 단계에서 실행할 수 있습니다.

- **학습 전 편향 지표.** 학습을 시작하기 전에 원시 학습 데이터와 레이블의 편향을 측정하므로, 모델을 만들기 전에 데이터 세트를 수정하거나 균형을 맞출 수 있습니다(예를 들어 파이프라인에서 Synthetic Minority Over-sampling Technique 사용). 학습 전 작업에는 S3 데이터 세트와 JSON 분석 구성 파일만 필요합니다.
- **학습 후 편향 지표.** 알고리즘 선택, 하이퍼파라미터 선택, 또는 원시 데이터에서는 보이지 않는 패턴으로 인해 생긴 편향을 탐지합니다. 학습 후 분석은 모델 예측을 입력 데이터 및 레이블과 비교하므로, 구성에는 모델 이름 또는 엔드포인트 이름이 포함되어야 합니다.
- **Shapley 값.** 학습 후 각 입력 특성이 예측에 어떻게 기여하는지 보여 주는, 모델에 독립적인 특성 기여도를 계산합니다.
- **부분 의존성 그림(PDP).** 다른 특성을 고정한 상태에서 단일 특성의 값을 바꿀 때 예측 대상 변수가 어떻게 변하는지 보여 줍니다.

Clarify 처리 작업에 예측값이 필요하고 기존 엔드포인트 대신 모델 이름을 전달하면, Clarify 컨테이너는 입력을 검증하고, **섀도 엔드포인트**라고 부르는 임시 추론 엔드포인트를 만들고, 데이터 세트를 데이터 프레임에 불러오고, 섀도 엔드포인트에 예측을 요청하고, 편향 지표와 특성 기여도를 계산한 뒤, 최종 결과를 S3에 쓰기 전에 섀도 엔드포인트를 자동으로 삭제합니다. 운영 환경에서는 SageMaker Clarify가 Amazon SageMaker Model Monitor와 통합되어, 배포된 엔드포인트가 학습 기준선에서 벗어나는 편향 드리프트와 특성 기여도 드리프트를 감시합니다.

### Amazon A2I를 이용한 휴먼 리뷰 루프

자동화된 모델도 필기 상태가 나쁘거나 스캔 품질이 떨어지는 경우 같은 예외 사례에서는 여전히 불확실한 예측을 냅니다. Amazon Augmented AI(Amazon A2I)는 사용자 지정 휴먼 리뷰 파이프라인을 구축하고, 작업 대기열을 관리하며, 대규모 검토자 인력을 조율하는 운영 부담을 줄여 줍니다. Clarify와 마찬가지로 Amazon SageMaker A2I도 더 이상 신규 고객에게 제공되지 않지만, 기존 고객은 계속 정상적으로 사용할 수 있습니다.

Amazon A2I는 콘텐츠 검토나 문서 텍스트 추출 같은 일반적인 작업을 위한 기본 제공 휴먼 리뷰 워크플로를 제공하며, SageMaker AI에서 호스팅되는 모델이나 외부 도구를 위한 사용자 지정 워크플로도 정의할 수 있습니다. 신뢰도가 낮은 예측이나 무작위 감사 샘플을 휴먼 검토자에게 보내는 조건을 구성하고, 검토자의 수정 내용을 수집하여 후속 검증이나 점진적 재학습에 사용합니다. 문서화된 통합 패턴은 다음과 같습니다.

- **Amazon Textract.** 주택담보대출 신청서 같은 단일 페이지 스캔 양식의 키-값 쌍을 검토하거나, 품질 감사를 위해 문서를 무작위로 샘플링합니다.
- **Amazon Rekognition.** 노골적인 성인 또는 폭력 콘텐츠에 대한 신뢰도가 낮은 검열 점수를 받은 이미지를 보내거나, 이미지 샘플을 무작위로 감사합니다.
- **Amazon Comprehend 및 Amazon Translate.** 감정, 구문, 개체 탐지 결과를 검증하거나, 신뢰도가 낮은 번역을 검토합니다.
- **Amazon Transcribe.** 오디오와 비디오 전사 결과를 검토하고, 휴먼 수정 내용을 사용자 지정 어휘에 반영하여 향후 전사 정확도를 높입니다.
- **SageMaker AI 엔드포인트 및 정형 데이터 모델.** 호스팅된 엔드포인트나 정형 데이터 파이프라인에서 신뢰도가 낮은 실시간 추론을 휴먼 검토자에게 보내고, S3에 있는 검토된 A2I 출력 데이터를 점진적 모델 재학습에 사용합니다.

### Amazon Bedrock의 남용 탐지와 데이터 보안

생성형 AI 영역에서 고객은 Amazon Bedrock에 보내는 데이터와 최종 사용자가 보내는 데이터, 그리고 그로부터 생성된 콘텐츠에 대해 계속 책임을 집니다. Amazon Bedrock은 운영자 접근 제로(ZOA) 데이터 보안 모델에 따라 작동하며, 모델별 남용 탐지와 보편적인 아동 성적 학대 자료(CSAM) 탐지의 적용을 받습니다.

모델별 남용 탐지에서는 보관과 검토 방식이 서드파티 제공자와 모델에 따라 달라집니다.

- **OpenAI 모델.** GPT OSS Safeguard 120B, GPT OSS Safeguard 20B, `gpt-oss-120b`, `gpt-oss-20b`를 제외한 모든 OpenAI 모델에서, 분류기가 플래그한 트래픽은 자동화된 오프라인 남용 탐지를 위해 최대 30일 동안 보관됩니다. 자격이 있는 계정은 AWS 계정 팀을 통해 전체 제로 데이터 보관(ZDR)을 요청할 수 있습니다. GPT-6 Cyber는 예외로, 30일 데이터 보관이 필요합니다(또는 Private Safety Processing 미리 보기에 따라 보관된 데이터를 자체 S3 버킷에 저장해야 합니다).
- **Anthropic Claude Fable 5, 5.1, 5.2.** Amazon Bedrock은 자동화된 오프라인 남용 탐지를 위해 모든 트래픽을 최대 30일 동안 보관합니다. 계정이 Anthropic Enterprise Frontier Safeguards(EFS) 또는 Anthropic Enterprise Data Controls(EDC)에 등록되어 있지 않다면, 분류기가 플래그한 트래픽은 AWS의 휴먼 리뷰 대상이 될 수 있습니다.

중요한 점은, 보관된 입력과 출력은 AWS가 엄격하게 저장하고 처리하며 서드파티 모델 제공자와 절대 공유되지 않는다는 것입니다. 별도로, 자동화된 CSAM 탐지는 ZDR, EFS, EDC, 보관 설정과 관계없이 모든 AWS 계정과 모든 API 요청에 적용됩니다. Bedrock이 이미지 입력이나 출력에서 명백한 CSAM을 감지하면, HTTP 400 `ValidationException`으로 요청을 차단하고, 플래그된 페이로드를 CSAM 여부를 판단하기 위해서만 저장하고 검토하며, 실종 및 학대 아동 국립센터(NCMEC) 또는 관련 기관에 신고할 수 있습니다. AWS가 정책 준수 문의를 AWS 계정 연락처 이메일로 보내고, 계정이 응답하지 않거나 약관을 위반하면 모델이나 서비스 접근을 중지할 수 있으므로, AWS 계정 연락처 이메일을 최신 상태로 유지하세요.

### 자동 검토, 휴먼 리뷰, 고객 관리 검토

제공자가 접근 조건으로 사용량 검토를 요구하는 모델의 경우, 해당 모델을 호출하는 각 AWS 리전에서 데이터 보관 모드를 `aws_review`로 설정해야 합니다. `aws_review` 모드에서는 Bedrock이 해당 모델의 모든 입력과 출력(플래그된 항목만이 아니라)을 보관하고, 요청이 끝난 뒤 자동 검토를 실행합니다. 이 검토는 단일 프롬프트에 반응하는 대신 여러 요청에 걸쳐 정책 위반 사용 패턴을 스캔합니다. 미국에서 처리되거나 전역 교차 리전 추론 프로필(CRIS)을 통해 처리된 입력과 출력은 미국에서 검토되며, EU에서 처리된 트래픽은 EU에서 검토됩니다. 휴먼 리뷰가 필요하지 않은 모델도 사람이 직접 검사하지 않고 보관된 데이터에 대해 자동 검토를 받을 수 있으며, ZDR이 승인된 계정은 해당 모델에 대해 입력이나 출력을 전혀 보관하지 않습니다.

자동 검토가 의심스러운 활동을 탐지하면, 사례 ID, 상태, 결과가 있는 사례를 열고 플래그된 요청과 보관된 대화 기록을 함께 묶습니다. 이 사례를 누가 검토하는지는 계정의 프로그램 등록 상태(`enabled` 대 `eligible` 또는 `disabled`)에 따라 달라집니다.

- **AWS 휴먼 검토자(EFS 또는 EDC에 등록되지 않은 경우의 기본값).** 검토자는 할당된 사례 안에서 플래그된 대화 기록만 보며(보관된 모든 트래픽은 보지 않음), 제공자가 계정을 특수 사용 사례로 승인했는지 같은 맥락도 함께 봅니다. 접근은 사례 단위로 제한되며 감사 로그에 기록됩니다. 제공자는 사례 메타데이터(사례 ID, 사례 상태, 계정 ID, 검토 결과)만 받으며, 원본 프롬프트나 출력은 받지 않습니다.
- **EFS 또는 EDC에서 고객 자체 검토.** EFS에 등록되면 Bedrock은 AWS KMS 키로 암호화된 고객 자체 S3 버킷에 사례와 대화 기록을 직접 씁니다. 고객은 검토 기간이 끝나기 전에 대화 기록을 검사하고 응답을 제출해야 합니다. EDC에서는 Bedrock이 보관된 데이터를 Amazon 관리형 스토리지에 보관하고 사례 메타데이터를 공유하며, 고객이 S3 버킷을 구성하면 열린 사례와 활성 대화 기록을 그 버킷에 복사합니다. 검토 기간을 넘긴 미해결 사례는 모델 접근 정지로 이어질 수 있습니다.
- **OpenAI 모델용 Private Safety Processing(PSP).** 등록된 계정은 자동 검토만 받으며, AWS나 OpenAI의 휴먼 리뷰는 없습니다.

조직이 프롬프트나 출력에 대한 휴먼 리뷰를 일체 금지한다면, 데이터 보관 모드를 `aws_review`로 설정하는 것을 거부하는 AWS Organizations 서비스 제어 정책(SCP)을 연결하세요. 그러면 휴먼 리뷰가 필요한 모든 모델은 관리되는 계정에서 사용할 수 없게 되지만, 보편적인 CSAM 탐지는 계속 활성 상태로 유지됩니다.

## 실무 작동 방식

운영 중인 Bedrock 게이트웨이에서는 남용 또는 CSAM 필터가 요청을 차단할 때 반환되는 HTTP 400 `ValidationException` 응답을 처리하고, 정책 차단과 일시적 오류를 구분하며, 컴플라이언스 후속 조치를 위해 플래그된 사건의 감사 추적을 유지해야 합니다. 다음 Python 예제는 `boto3`를 사용하여 `bedrock-runtime`에서 `converse`를 호출하고, `ClientError` 코드를 깔끔하게 확인하며, 검증 또는 안전 규칙으로 요청이 거부되면 내부 컴플라이언스 로그 경로를 실행합니다.

```python
import boto3
from botocore.exceptions import ClientError

MODEL_ID = "MODEL_ID"
bedrock_runtime = boto3.client("bedrock-runtime", region_name="us-east-1")


def submit_underwriting_prompt(prompt_text, application_id):
    messages = [
        {
            "role": "user",
            "content": [{"text": prompt_text}],
        }
    ]
    try:
        response = bedrock_runtime.converse(
            modelId=MODEL_ID,
            messages=messages,
        )
        return {
            "status": "completed",
            "application_id": application_id,
            "reply": response["output"]["message"]["content"][0]["text"],
        }
    except ClientError as err:
        error_code = err.response["Error"]["Code"]
        error_message = err.response["Error"]["Message"]
        if error_code == "ValidationException":
            # Route blocked payloads for internal compliance triage without retrying
            return {
                "status": "blocked_validation",
                "application_id": application_id,
                "reason": error_message,
            }
        raise
```

`ValidationException`은 백오프 루프에서 재시도하지 않는다는 점에 유의하세요. 차단된 페이로드를 재시도하면 할당량이 낭비되고 정책 위반이 반복됩니다. 신용 위험 분류기의 경우, 이 게이트웨이를 학습 파이프라인의 SageMaker Clarify 처리 단계와 함께 사용하세요(학습 전과 학습 후 JSON 보고서를 S3에 게시). 기존 A2I 계정이라면, 대출 결정을 확정하기 전에 신뢰도가 낮은 주택담보대출 스캔을 A2I 휴먼 리뷰 워크플로로 보내세요.

### AWS 책임 있는 AI 검토 및 분석 메커니즘 비교

| 메커니즘 | 주된 목적 | 검토 수행 주체 | 핵심 운영 요건 |
|---|---|---|---|
| SageMaker Clarify | 편향 지표, Shapley 값, PDP, 드리프트 점검 | S3 보고서를 생성하는 자동화된 컨테이너 작업 | 학습 후 분석에는 모델 또는 엔드포인트가 필요하며, 신규 고객에게 제공되지 않음 |
| Amazon A2I | 신뢰도가 낮은 ML 예측에 대한 휴먼 리뷰 | 개인 또는 벤더의 휴먼 검토자 | 기본 제공 및 사용자 지정 워크플로를 지원하며, 신규 고객에게 제공되지 않음 |
| Bedrock AWS 휴먼 리뷰 | `aws_review` 모드에서 자동 남용 플래그 검사 | 감사 로그가 있는 범위 지정 AWS 검토자 | 리전별 `aws_review` 보관 모드 필요. 원문은 제공자와 공유되지 않음 |
| Bedrock EFS 또는 EDC | Anthropic 모델 플래그에 대한 고객 소유 검토 | 고객의 보안 또는 컴플라이언스 팀 | 고객이 자체 S3 버킷에서 사례를 검사하고 검토 기간이 끝나기 전에 응답해야 함 |
| Bedrock PSP | OpenAI 모델을 위한 자동 안전 검토 | 자동 검토만 수행(휴먼 검토자 없음) | 고객 S3 버킷에 데이터를 보관하며, AWS나 OpenAI의 휴먼 검사는 없음 |

:::predict 증거: 추출 신뢰도가 낮은 모기지 스캔이 현재 자동 의사 결정으로 넘어가며, 감사에서는 classifier의 공정성 증거도 요구합니다. 두 지적 사항을 해결하는 작업 흐름 변경은 무엇입니까?
대출 결정 전에 추출 신뢰도가 낮은 결과를 사람의 검토 작업 흐름으로 보냅니다. 적절한 training 단계에 Clarify 분석을 추가하고 bias 지표와 feature attribution 보고서를 S3에 보존합니다. 사람의 검토는 개별 불확실 사례를 처리하고, 분석 보고서는 모델 수준의 증거를 제공합니다.
:::

:::warning 흔한 실수
- **제로 데이터 보관이 CSAM 검사를 끈다고 가정하는 것.** CSAM 탐지는 ZDR, EFS, EDC, SCP 설정과 관계없이 모든 계정과 요청에 적용되며, 플래그된 페이로드는 여전히 HTTP 400 `ValidationException`으로 차단될 수 있고, CSAM 여부를 판단하기 위해서만 검토됩니다.
- **서드파티 제공자가 보관된 Bedrock 대화 기록을 읽는다고 생각하는 것.** `aws_review` 보관이나 AWS 휴먼 리뷰가 활성화되어 있어도, AWS는 보관된 입력과 출력을 내부적으로 저장하고 처리하며, 모델 제공자와는 사례 메타데이터(사례 ID, 상태, 계정 ID, 결과)만 공유합니다.
- **EFS 또는 EDC 사례에 응답하지 않아 만료되도록 두는 것.** 자체 검토 프로그램에서는 검토 기간이 끝나기 전에 열린 사례에 응답하지 않으면, 검토가 필요한 모델에 대한 접근이 정지될 수 있습니다.
- **모델 참조 없이 Clarify 학습 후 작업을 실행하는 것.** 학습 전 편향 작업에는 S3 데이터 세트와 JSON 구성만 필요하지만, 학습 후 편향, Shapley 값, PDP에는 Clarify가 섀도 엔드포인트를 시작하고 정리할 수 있도록 엔드포인트 이름이나 모델 이름이 필요합니다.
- **AWS 계정 이메일 알림을 무시하는 것.** Bedrock은 남용 및 컴플라이언스 문의를 AWS 계정의 이메일 주소로 보냅니다. 모니터링되지 않는 사서함을 두면 서비스가 정지될 수 있습니다.
:::

:::exam-lens 시험 핵심 포인트
- SageMaker Clarify의 학습 전 편향 지표(데이터만 사용), 학습 후 편향 지표(모델 예측과 함께 데이터 및 레이블 사용), Shapley 값, PDP, 임시 섀도 엔드포인트의 차이를 알아야 합니다.
- Amazon A2I가 Textract, Rekognition, Comprehend, Transcribe, Translate, SageMaker 엔드포인트에서 신뢰도가 낮은 예측이나 무작위 샘플을 검토하는 관리형 휴먼 개입 패턴임을 알아야 합니다.
- Bedrock `aws_review` 모드를 이해해야 합니다. 자동 검토는 보관된 트래픽에서 요청 간 패턴을 스캔하고, 미국과 전역 CRIS 트래픽은 미국에서, EU 트래픽은 EU에서 검토되며, `aws_review`를 거부하는 SCP는 이를 요구하는 모델을 비활성화하여 휴먼 리뷰를 차단합니다.
- 등록되지 않은 계정의 기본값인 AWS 휴먼 리뷰와, 고객이 관리하는 검토(Anthropic EFS는 KMS로 고객 S3에 직접 쓰고, EDC는 S3 버킷을 추가하면 열린 사례를 복사)와, OpenAI PSP(자동 검토만)를 구분해야 합니다.
:::

## 요약

- SageMaker Clarify는 S3 기반 처리 작업과 섀도 엔드포인트를 통해 학습 전과 학습 후 편향 지표, Shapley 기여도, PDP, 운영 중 드리프트 기준선을 계산합니다.
- Amazon A2I는 AWS AI 서비스와 사용자 지정 SageMaker 모델 전반에서 신뢰도가 낮은 예측과 무작위 감사 샘플에 대한 휴먼 리뷰 워크플로를 간소화합니다.
- Amazon Bedrock은 운영자 접근 제로 모델과 함께, 모델별 오프라인 남용 탐지 및 보편적 CSAM 탐지를 적용하며, 문제가 되는 요청은 HTTP 400 `ValidationException`으로 차단합니다.
- 검토가 필요한 모델은 리전별 `aws_review` 보관 모드를 사용하며, 자동 검토는 AWS가 검토하는 사례(원문은 제공자에게 공개되지 않음) 또는 EFS나 EDC에서 자체 팀이 검토하는 사례를 엽니다.
- 조직은 `aws_review`를 거부하는 SCP를 통해 계정 전반에서 휴먼 리뷰를 막을 수 있으며, 이 경우 휴먼 리뷰를 요구하는 모델 접근을 포기하게 됩니다.
