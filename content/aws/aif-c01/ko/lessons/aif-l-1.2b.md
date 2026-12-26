---
id: aif-l-1.2b
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-1.2
lang: ko
title: AWS 관리형 AI 서비스와 전통적 ML 또는 파운데이션 모델 선택 기준
summary: Amazon Comprehend, Transcribe, Translate, Polly, Lex, Rekognition, Textract, Personalize, SageMaker AI의 역할과 규제, 설명 가능성, 운영 조건에 따른 전통적
  ML과 FM 선택 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/comprehend/latest/dg/what-is.html
  title: What is Amazon Comprehend?
  checked: 2026-11-24
  expect:
  - comprehend
  - natural language
- url: https://docs.aws.amazon.com/transcribe/latest/dg/what-is.html
  title: What is Amazon Transcribe?
  checked: 2026-11-24
  expect:
  - transcribe
  - speech
- url: https://docs.aws.amazon.com/translate/latest/dg/what-is.html
  title: What is Amazon Translate?
  checked: 2026-11-24
  expect:
  - translate
- url: https://docs.aws.amazon.com/polly/latest/dg/what-is.html
  title: What is Amazon Polly?
  checked: 2026-11-24
  expect:
  - polly
  - speech
- url: https://docs.aws.amazon.com/lexv2/latest/dg/what-is.html
  title: What is Amazon Lex V2?
  checked: 2026-11-24
  expect:
  - lex
  - conversational
- url: https://docs.aws.amazon.com/rekognition/latest/dg/what-is.html
  title: What is Amazon Rekognition?
  checked: 2026-11-24
  expect:
  - rekognition
- url: https://docs.aws.amazon.com/textract/latest/dg/what-is.html
  title: What is Amazon Textract?
  checked: 2026-11-24
  expect:
  - textract
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
  title: What is Amazon SageMaker AI?
  checked: 2026-11-24
  expect:
  - sagemaker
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
보험사의 고객 센터가 현대화를 추진하고 있습니다. 프로젝트 개요서에는 여섯 가지 요구 사항이 나열되어 있습니다. 녹음된 모든 통화를 텍스트로 변환하기, 고객이 화가 났는지 감지하기, 포르투갈어나 폴란드어로 작성된 고객 서신 번역하기, 스캔된 PDF로 도착한 보험 청구 양식 읽기, 전화로 첫 사고 접수를 받을 수 있는 음성 봇 제공하기, 그리고 각 청구의 사기 위험 점수 산정하기입니다. IT 부서장은 데이터 사이언티스트가 없는 소규모 팀을 이끌고 있습니다. 아키텍처 검토 회의에서 부서장이 묻습니다. "이 중 어떤 것을 바로 쓸 수 있는 AWS 서비스로 구매하고, 어떤 것에 커스텀 모델이 필요하며, 어디에 파운데이션 모델이 적합할까요?"
:::

## 알아야 할 핵심 내용

### 관리형 AI 서비스: 사전 학습되어 API로 호출

AWS는 이미 AWS가 학습시켜 둔 모델이 포함된 AI 서비스를 제공합니다. API로 데이터를 보내면 결과를 받습니다. ML 전문 지식, 학습 데이터 또는 서버가 필요하지 않습니다. 시험에서 알아두어야 할 서비스는 다음과 같습니다.

| 서비스 | 기능 | 고객 센터 활용 |
|---|---|---|
| Amazon Transcribe | 자동 음성 인식: 음성을 텍스트로 변환 | 녹음된 통화 전사 |
| Amazon Comprehend | NLP: 감성, 개체, 핵심 구문, 언어 감지, PII 감지, 사용자 지정 분류 | 화난 고객 감지, 텍스트에서 증권 번호 찾기 |
| Amazon Translate | 언어 간 신경망 기계 번역 | 고객 서신 번역 |
| Amazon Polly | 텍스트 음성 변환: 자연스러운 음성 | 음성 봇에서 응답을 소리 내어 읽기 |
| Amazon Lex | 인텐트와 슬롯을 갖춘 대화형 인터페이스(챗봇 및 음성 봇) 구축 | 전화 첫 사고 접수 봇 |
| Amazon Rekognition | 이미지 및 비디오 분석: 객체, 얼굴, 이미지 내 텍스트, 콘텐츠 조정 | 차량 파손 사진 확인 |
| Amazon Textract | 문서에서 인쇄 및 필기 텍스트, 양식, 표 추출 | 스캔된 청구 양식 읽기 |
| Amazon Personalize | 상호 작용 데이터를 기반으로 실시간 개인화 추천 제공 | 관련 추가 보장 상품 제안 |

문제가 해당 서비스의 기능과 일치할 때 이 서비스들은 보통 가장 빠르고 저렴한 경로입니다. 여러 서비스를 조합할 수도 있습니다. Transcribe가 통화를 텍스트로 바꾸고, Comprehend가 감성 점수를 매기며, Translate가 다른 언어를 처리합니다.

### Amazon SageMaker AI: 직접 구축

**Amazon SageMaker AI**는 자체 ML 모델을 구축, 학습 및 배포하기 위한 플랫폼입니다. 자체 청구 이력으로 학습한 사기 모델처럼 적합한 관리형 서비스가 없을 때 사용합니다. 데이터 준비, 학습, 튜닝, 엔드포인트 배포 및 모니터링을 포괄합니다. 관리형 서비스보다 더 많은 기술이 필요하지만 데이터, 알고리즘 및 모델에 대한 완전한 제어권을 제공합니다.

### 파운데이션 모델

**파운데이션 모델(FM, Foundation Model)**은 방대한 데이터로 사전 학습되어 프롬프트를 통해 요약, 질의응답, 글쓰기, 분류 등 다양한 작업을 처리할 수 있는 매우 큰 모델입니다. AWS에서는 **Amazon Bedrock**(관리형 API) 또는 **SageMaker JumpStart**(자체 SageMaker 환경에 모델 배포)를 통해 FM을 사용할 수 있습니다. FM은 유연하지만 작고 작업에 특화된 모델보다 크기가 크고 호출당 속도가 느리며 설명하기 어렵습니다.

### 전통적 ML과 파운데이션 모델 중 선택

시험 가이드는 세 가지 결정 요인을 제시합니다: 규제 문제, 설명 가능성 요구 사항, 운영 제약 조건입니다.

| 요인 | 전통적 ML이 적합한 경우 | 파운데이션 모델이 적합한 경우 |
|---|---|---|
| 규제 | 규제 기관이 감사하는 결정(신용, 보험 청구, 채용)에는 문서화되고 안정적인 모델이 필요함 | 사람이 출력을 검토하는 초안 작성 및 요약 |
| 설명 가능성 | 어떤 입력이 결정을 이끌었는지 보여 주어야 함 | 그럴듯하고 검토된 답변으로 충분함 |
| 데이터 형태 | 레이블이 있는 정형 테이블형 데이터 | 비정형 텍스트, 이미지, 개방형 질문 |
| 운영 | 짧은 지연 시간, 대용량, 호출당 낮은 비용, 예측 가능한 출력 | 다양한 작업, 학습 데이터 없이 빠른 시작 |
| 출력 | 점수, 클래스, 숫자 | 자연어 또는 생성된 콘텐츠 |

테이블형 청구 데이터에 대한 사기 점수는 전형적인 ML 문제입니다. 대규모로 일관되고 감사 가능한 결과가 필요하기 때문입니다. 청구 담당자를 위해 40분짜리 통화를 요약하는 작업은 훌륭한 FM 과제입니다. 입력이 비정형이고 출력이 텍스트이며 사람이 이를 읽기 때문입니다.

## 실무 작동 방식

아키텍처 검토 회의에서 여섯 가지 요구 사항에 대한 서비스 매핑표를 작성합니다.

```text
콜센터 현대화: 서비스 맵 (아키텍처 검토 AR-212)

요구 사항                         접근 방식               서비스
통화 녹음 -> 텍스트                관리형 AI 서비스        Amazon Transcribe
화난 고객 감지                     관리형 AI 서비스        Amazon Comprehend (감성 분석)
포르투갈어 / 폴란드어 서신          관리형 AI 서비스        Amazon Translate
스캔된 보험금 청구서                관리형 AI 서비스        Amazon Textract (양식, 표)
최초 신고용 음성 봇                 관리형 AI 서비스        Amazon Lex + Amazon Polly
보험금 사기 위험 점수               맞춤형 전통적 ML        Amazon SageMaker AI
담당자용 통화 요약                  파운데이션 모델         Amazon Bedrock (사람이 검토)

필요한 역량: 7개 항목 중 5개에 대한 API 통합, 사기 모델을 위한 ML 엔지니어 1명(계약직).
```

### 순서대로 본 통화 파이프라인

1. 통화 녹음이 Amazon S3 버킷에 저장됩니다.
2. Amazon Transcribe가 녹취록을 생성합니다.
3. 언어가 영어가 아니면 Amazon Translate가 녹취록을 번역합니다.
4. Amazon Comprehend가 감성을 반환하고 증권 번호와 같은 개체를 감지합니다.
5. Amazon Bedrock의 FM이 청구 담당자를 위해 통화의 짧은 요약을 작성합니다.
6. 청구 필드가 SageMaker AI 사기 엔드포인트로 전달되어 위험 점수를 반환합니다.

### 사기 모델에 FM을 쓰지 않는 이유

규정 준수 책임자는 거절되거나 에스컬레이션된 모든 청구를 고객과 규제 기관에 설명할 수 있어야 합니다. 레이블이 지정된 청구 데이터로 SageMaker AI에서 학습한 그레이디언트 부스팅 트리 모델은 안정적인 점수를 제공하고, 특성 기여도(feature attributions)로 설명할 수 있으며, 호출당 비용이 1센트 미만입니다. FM에 "사기 위험을 평가하라"고 프롬프트를 줄 수도 있지만, 실행할 때마다 답변이 달라지고 설명하기 어려우며 연간 100만 건의 청구에서는 비용이 훨씬 더 많이 듭니다.

### 예제: API와 맞춤형 개발의 경계 정하기

고객 센터의 경우 통화마다 필요한 결과를 나열하고, 표준 기능인지 사업별 예측인지 확인하세요. 음성 전사, 감정 분석, 번역, 문서 텍스트 추출은 일반적인 작업이며 모델 개발 역량이 제한적이므로 관리형 API 호출로 평가할 수 있습니다. 음성 봇은 단순한 전사 엔드포인트가 아닙니다. 음성 입력, 대화형 응답, 승인된 작업 경로를 결합해야 하므로 아키텍처 검토에서 바로 사용할 수 있는 서비스와 파운데이션 모델이 유용한 부분을 구분해야 합니다. 부정 거래 점수는 자체 라벨이 붙은 보험 청구 결과로 학습한 위험 추정치가 필요하다는 점에서 다릅니다. 범용 생성 모델은 그 작업 정의를 대체하지 않습니다. 각 서비스에서 애플리케이션 밖으로 나가는 데이터, 저장되는 결과, 불확실하거나 중대한 결과를 사람이 처리할 지점을 정하세요. 호출량과 비용을 추산한 뒤 운영 도입을 결정하기 전에 대표 표본으로 시험하세요. 관리형 서비스를 사용하면 인프라 작업은 줄지만, 개인정보 보호, 품질 확인, 예외 처리, 청구 결정에 결과가 적합한지 판단할 책임까지 없어지는 것은 아닙니다.

### 검토 메모: 파이프라인의 경계 보호하기

서비스에 보내기 전에 표본 언어와 문서를 확인하고, 저장된 결과에 대한 접근을 민감도에 맞게 제한하세요. 추출 오류를 원본까지 추적할 수 있도록 원본 파일 참조를 추출 텍스트와 함께 보관하세요. 서비스 시간 초과 시 재시도 동작을 정하고, 워크플로가 재시도할 때 결과가 중복 저장되지 않게 하세요. 음성 봇에서는 답변을 말하는 일과 청구 기록 변경 같은 작업을 실행하는 일을 분리하세요. 권한 확인과 승인은 애플리케이션 흐름에서 처리해야 합니다. 이러한 확인 절차를 갖추면 소규모 팀도 관리형 기능을 활용하면서 데이터와 사업 결정에 대한 책임을 유지할 수 있습니다.

:::predict 보험사는 음성 전사, 감정 분석, 번역, 스캔 양식 추출, 음성 봇, 부정 거래 점수를 원하지만 데이터 과학 팀은 없습니다. 아키텍처 검토에서는 무엇을 구분해야 합니까?
일반적인 음성 전사, 감정 분석, 번역, 문서 추출 작업에는 관리형 API를 평가하세요. 대화형 음성 봇 경험에는 작업 통제를 명시한 파운데이션 모델을 검토하세요. 라벨이 붙은 결과와 검증 근거가 뒷받침한다면 청구 부정 거래 점수는 맞춤형 지도 ML 문제로 유지하고, 일반 텍스트 생성으로 취급하지 마세요.
:::

:::warning 흔한 실수
- **이미 해결된 문제에 커스텀 모델을 학습시키는 것.** 음성 텍스트 변환, 번역 및 OCR은 이미 관리형 서비스로 존재합니다. 거기서 시작하세요.
- **Polly와 Transcribe를 혼동하는 것.** Transcribe는 음성을 텍스트로 바꿉니다. Polly는 텍스트를 음성으로 바꿉니다.
- **Textract와 Rekognition을 혼동하는 것.** Textract는 문서, 양식 및 표를 읽습니다. Rekognition은 객체, 얼굴 및 장면을 찾기 위해 이미지와 비디오를 분석합니다.
- **규제 대상 점수 산정에 FM을 사용하는 것.** 비결정적이고 설명하기 어려운 출력은 정형 데이터에 대한 감사 대상 결정에 적합하지 않습니다.
- **봇에 Lex를 잊는 것.** Lex는 인텐트, 슬롯 및 대화 관리를 제공하며 대화형 인터페이스를 위한 관리형 서비스입니다.
:::

:::exam-lens 시험 핵심 포인트
- 비즈니스 요구 사항을 Comprehend, Transcribe, Translate, Polly, Lex, Rekognition, Textract, Personalize 또는 SageMaker AI와 연결할 수 있어야 합니다.
- 관리형 AI 서비스는 사전 학습되어 ML 전문 지식이 필요 없는 반면, SageMaker AI는 커스텀 모델용임을 설명할 수 있어야 합니다.
- 규제, 설명 가능성 및 운영 제약을 사용하여 전통적 ML과 FM 중에서 결정할 수 있어야 합니다.
- Transcribe 후 Comprehend를 사용하는 것과 같은 결합된 파이프라인을 인식할 수 있어야 합니다.
:::

## 요약

- 관리형 AI 서비스는 학습 없이 API를 통해 사전 학습된 기능을 제공합니다.
- Transcribe는 음성-텍스트 변환, Polly는 텍스트-음성 변환, Translate는 언어 번역, Comprehend는 텍스트 인사이트, Lex는 봇, Rekognition은 이미지 및 비디오, Textract는 문서를 담당합니다.
- SageMaker AI는 적합한 관리형 서비스가 없을 때 커스텀 모델을 구축, 학습 및 호스팅합니다.
- 전통적 ML은 설명이 필요한 정형, 규제 대상, 대용량 점수 산정에 적합합니다.
- 파운데이션 모델은 사람이 출력을 검토하는 비정형, 개방형 작업에 적합합니다.
