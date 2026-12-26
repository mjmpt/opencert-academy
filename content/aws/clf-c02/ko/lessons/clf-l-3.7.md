---
id: clf-l-3.7
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.7]
lang: ko
title: "작업에 맞는 AI 서비스 선택. Transcribe, Comprehend, Textract, Bedrock"
summary: "AI service, custom model platform과 책임 있는 문서 분석을 구분합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon sagemaker ai, amazon lex"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
    title: "What is Amazon SageMaker AI? (AWS documentation)"
    checked: 2026-12-24
    expect: ["SageMaker AI", "Build, train, and deploy ML and foundation models"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
    title: "What is Amazon Bedrock? (AWS documentation)"
    checked: 2026-12-24
    expect: ["foundation models"]
  - url: https://docs.aws.amazon.com/lexv2/latest/dg/what-is.html
    title: "What is Amazon Lex V2? (AWS documentation)"
    checked: 2026-12-24
    expect: ["conversational interfaces"]
  - url: https://docs.aws.amazon.com/decision-guides/latest/decision-guides/bedrock-or-sagemaker.html
    title: "Amazon Bedrock or Amazon SageMaker AI? (AWS Decision Guide)"
    checked: 2026-12-24
    expect: ["Amazon Bedrock", "Amazon SageMaker AI"]
  - url: https://docs.aws.amazon.com/textract/latest/dg/sync.html
    title: "Process single-page documents synchronously with Amazon Textract (AWS documentation)"
    checked: 2026-12-24
    expect: ["single-page documents", "JPEG, PNG, PDF, and TIFF"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 보험금 접수 자동화와 책임 있는 AI 검토
보험사는 손상된 차량 사진과 수리 견적서를 받으며 접수 분류를 빠르게 하고 싶습니다. 운영팀은 이미 구현된 AI API, 생성형 AI, custom ML platform을 구분하고 각 결과의 책임자를 정해야 합니다. 자동 분류는 담당자 확인을 돕지만, 최종 보장 결정은 승인된 직원이 증거와 정책을 검토한 뒤 내려야 합니다.
:::

## 알아야 할 핵심 내용

### AWS의 세 가지 AI 계층

AWS는 세 가지 수준의 AI와 머신 러닝을 제공합니다. 직접 만들수록 더 많은 제어권을 얻지만, 그만큼 더 많은 기술이 필요합니다.

| 계층 | 얻는 것 | 필요한 기술 | 예시 |
|---|---|---|---|
| **AI 서비스** | 일반적인 작업을 위해 API 뒤에 제공되는 학습된 모델 | 개발자가 API를 호출하며, 머신 러닝 기술은 필요 없습니다 | Textract, Comprehend, Rekognition, Lex, Polly, Transcribe, Translate |
| **생성형 AI 서비스** | 기반 모델과 어시스턴트 | 프롬프트 작성, 앱 통합 | Amazon Bedrock, Amazon Q |
| **ML 플랫폼** | 자체 모델을 만들고, 학습시키고, 배포하는 도구 | 데이터 과학자와 ML 엔지니어 | Amazon SageMaker AI |

### 기성 AI 서비스

| 서비스 | 작업 | 보험 사례 |
|---|---|---|
| **Amazon Textract** | 스캔한 문서에서 인쇄 및 손글씨 텍스트, 양식, 표를 추출합니다 | 보험금 청구서 항목을 읽습니다 |
| **Amazon Comprehend** | 자연어 처리. 개체, 핵심 구문, 감정, 언어를 분석합니다 | 부정적인 감정으로 화가 난 이메일을 표시합니다 |
| **Amazon Rekognition** | 이미지와 동영상을 분석합니다. 객체, 장면, 얼굴, 텍스트, 부적절한 콘텐츠를 식별합니다 | 피해 사진에 차량이 찍혀 있는지 확인합니다 |
| **Amazon Lex** | 음성과 텍스트를 사용하는 대화형 인터페이스(챗봇)를 만듭니다 | 업무 시간 외 전화로 보험금을 접수합니다 |
| **Amazon Polly** | 텍스트를 자연스러운 음성으로 바꿉니다 | 전화선에서 청구 상태를 소리 내어 읽어 줍니다 |
| **Amazon Transcribe** | 음성을 텍스트로 바꿉니다 | 검토를 위해 녹음된 통화를 글로 옮깁니다 |
| **Amazon Translate** | 언어 사이에서 텍스트를 번역합니다 | 다른 언어로 접수된 청구를 번역합니다 |
| **Amazon Kendra** | 회사 문서를 대상으로 지능형 검색을 제공합니다 | 질문으로 보험 약관 문서를 검색합니다 |

이 서비스들은 사용한 만큼 비용을 냅니다. 데이터를 API로 보내면 결과를 받습니다. 일부 서비스에서 사용자 지정 레이블이나 어휘를 추가할 수 있지만, 서버를 고르거나 모델을 학습시킬 필요는 없습니다.

### Amazon SageMaker AI

**Amazon SageMaker AI**는 머신 러닝 모델을 만들고, 학습시키고, 배포하는 완전 관리형 서비스입니다. 데이터 준비를 위한 노트북, 확장 가능한 컴퓨팅에서 실행되는 관리형 학습, 자동 모델 튜닝, 예측 결과를 제공하는 엔드포인트를 제공합니다. 데이터 과학자는 기성 서비스가 맞지 않을 때 이를 사용합니다. 예를 들어 회사 자체의 청구 이력으로 학습시키는 사기 탐지 모델이 그렇습니다. SageMaker AI는 머신 러닝 인프라를 만들고 운영하는 일을 줄여 주지만, 데이터와 모델을 이해해야 한다는 필요성까지 없애 주지는 않습니다.

### Amazon Bedrock

**Amazon Bedrock**은 단일 API를 통해 Amazon과 다른 AI 기업의 **기반 모델**에 접근하게 합니다. 인프라를 관리하지 않고도 텍스트를 생성하고, 요약하고, 질문에 답하고, 에이전트를 만드는 데 사용할 수 있습니다. 여러분의 데이터로 모델을 맞춤 설정할 수 있으며, 검색 기능으로 회사 지식에 연결할 수 있습니다. Bedrock은 고객 답변 초안 작성이나 긴 청구 파일 요약 같은 생성형 AI 애플리케이션에 적합합니다.

### Amazon Q

**Amazon Q**는 AWS의 생성형 AI 어시스턴트입니다. **Amazon Q Developer**는 개발자와 IT 직원이 코드를 작성하고, 설명하고, 문제를 해결하며, AWS 리소스를 이해하도록 돕습니다. **Amazon Q Business**는 회사의 데이터 소스를 사용하여 접근 제어를 적용한 채로 질문에 답하고 작업을 완료합니다.

### 어떤 것을 고를지

| 요구 | 선택 |
|---|---|
| OCR, 번역, 음성 같은 일반적인 작업 | AI 서비스(Textract, Translate, Transcribe) |
| 챗봇이나 음성 봇 | Amazon Lex |
| 기반 모델을 사용하는 생성형 AI 앱 | Amazon Bedrock |
| 개발자나 회사 지식을 위한 어시스턴트 | Amazon Q |
| 자체 데이터로 학습시킨 맞춤 모델 | Amazon SageMaker AI |

## 책임 있는 AI 검토와 claim 접수 자동화

Amazon Textract는 문서 image의 text, table, form field를 추출합니다. 아래 CLI는 허가된 training fixture를 분석하는 예시입니다. 고객 claim을 자동 승인하지 않으며 낮은 confidence, 누락 페이지, 손글씨는 담당자가 확인해야 합니다.

```bash
# Extract forms and tables from one synthetic, single-page claim in the training bucket.
aws textract analyze-document \
  --region eu-west-1 \
  --document '{"S3Object":{"Bucket":"oca-training-claims-example","Name":"sample/claim-48213.pdf"}}' \
  --feature-types FORMS TABLES \
  --query '{Pages:DocumentMetadata.Pages,BlockTypes:Blocks[].BlockType}' \
  --output json
```

추출 결과는 문서 내용 확인 자료이지 고객 의도나 보험 적격 판정이 아닙니다. Transcribe는 음성을 text로 바꾸고 Comprehend는 sentiment와 entity를 분석하며 Bedrock은 foundation model application에, SageMaker AI는 custom model workflow에 적합합니다.

## 실무 작동 방식

아키텍트는 각 팀의 요구를 서비스와 연결합니다.

```text
팀                 요구                               서비스
청구 접수         하루 스캔 양식 5,000장 읽기         Amazon Textract (양식과 표)
콜센터            업무 시간 외 음성 청구 접수         Amazon Lex 봇, Amazon Polly 음성,
                                                      콘택트 센터를 통해
민원 처리         화난 이메일 찾기                    Amazon Comprehend 감정 분석
데이터 사이언스   사기 예측 모델                      Amazon SageMaker AI
청구 담당자       긴 청구 파일 요약                   Amazon Bedrock 기반 모델
```

### 접수 흐름

1. 스캔한 PDF가 S3 버킷에 들어옵니다.
2. S3 이벤트가 Lambda 함수를 시작합니다.
3. 함수는 Textract를 호출하여 문서에서 양식과 표를 분석합니다.
4. Textract는 "Policy number"와 같은 키와 값의 쌍을 신뢰도 점수와 함께 반환합니다.
5. 함수는 항목을 청구 데이터베이스에 기록합니다. 신뢰도가 낮은 항목은 직원의 검토로 넘어갑니다.

```text
aws textract analyze-document --document '{"S3Object":{"Bucket":"claims-inbox","Name":"2026/11/claim-48213.pdf"}}' --feature-types FORMS TABLES
```

직원들은 모든 항목을 입력하지 않고, 확실하지 않은 항목만 확인하게 됩니다.

### 사기 탐지 모델

데이터 사이언스 팀은 2년 치 레이블이 붙은 청구 데이터를 S3로 내보내고, SageMaker AI 노트북에서 특징을 준비하며, 관리형 컴퓨팅에서 모델을 학습시키고, 이를 엔드포인트에 배포합니다. 청구 시스템은 새 청구마다 엔드포인트를 호출하여 위험 점수를 받습니다. 사기 패턴이 바뀌면 모델을 다시 학습시켜야 하며, 팀은 이를 분기마다 일정에 넣습니다.

### 책임 있는 사용

아키텍트는 설계에 두 가지 규칙을 추가합니다. 모델이 표시한 청구는 거절되기 전에 사람이 검토합니다. 또한 팀은 고객 집단별로 모델의 결과에 불공정한 편향이 없는지 점검합니다. AWS는 Bedrock과 SageMaker AI 모두에 대한 책임 있는 AI 관행을 문서화하고 있으며, 시험은 사람의 검토와 모니터링이 여전히 여러분의 책임이라는 점을 알고 있기를 기대합니다.

## 흔한 실수

- **AI 서비스가 이미 하는 작업에 SageMaker AI를 선택하는 것.** Textract나 Translate가 맞는다면 그것을 사용하십시오. 학습이 필요 없습니다.
- **Lex, Polly, Transcribe를 혼동하는 것.** Lex는 대화를 만듭니다. Polly는 텍스트를 말합니다. Transcribe는 음성을 텍스트로 바꿉니다.
- **Bedrock이 모델을 처음부터 학습시킨다고 생각하는 것.** Bedrock은 기존 기반 모델에 접근하게 하며, 이 모델은 맞춤 설정할 수 있습니다.
- **Comprehend와 Textract를 혼동하는 것.** Textract는 문서에서 텍스트를 추출합니다. Comprehend는 텍스트에서 의미를 찾습니다.
- **AI 결과에는 검토가 필요 없다고 가정하는 것.** 고객에게 영향을 주는 결정에는 사람을 개입시키십시오.

## 시험 핵심 포인트

- Textract, Comprehend, Rekognition, Lex, Polly, Transcribe, Translate 같은 기성 AI 서비스를 업무 작업과 짝지을 수 있습니다.
- SageMaker AI는 맞춤 모델을 만들고, 학습시키고, 배포하기 위한 서비스라는 점을 압니다.
- Amazon Bedrock을 기반 모델과 생성형 AI 앱을 위한 서비스로 알아봅니다.
- Amazon Q를 개발자와 업무 사용자를 위한 생성형 AI 어시스턴트로 식별합니다.
- AI 서비스는 머신 러닝 전문 지식이 필요 없지만, SageMaker AI는 필요하다는 점을 이해합니다.

## 요약

- AWS AI 서비스는 문서, 텍스트, 이미지, 음성, 채팅을 위해 학습된 모델을 API로 제공합니다.
- Textract는 문서를 읽고, Comprehend는 텍스트를 분석하며, Rekognition은 이미지와 동영상을 분석합니다.
- Lex는 챗봇을 만들고, Polly는 말하며, Transcribe는 듣고, Translate는 번역합니다.
- SageMaker AI는 맞춤 모델을 만들고, 학습시키고, 배포합니다.
- Bedrock은 기반 모델에 대한 접근을 제공하며, Amazon Q는 생성형 AI 어시스턴트입니다.

:::predict 확인 전 예측: 고객 통화를 text transcript로 바꾸고, 화난 고객 email을 분류하며, GPU를 관리하지 않고 긴 claim file을 foundation model로 요약하는 assistant를 만들려 합니다. 세 AWS service를 고르세요.
Amazon Transcribe는 speech-to-text, Amazon Comprehend는 sentiment/NLP, Amazon Bedrock은 foundation model을 사용하는 생성형 AI application에 맞습니다.
:::
:::warning AI/ML service 혼동
- Textract나 Translate에 이미 필요한 API가 있으면 단순 OCR/번역을 위해 custom model을 학습시키지 않습니다.
- Lex는 대화형 bot, Polly는 text-to-speech, Transcribe는 speech-to-text입니다.
- Textract는 문서의 text/form/table을 추출하고, Comprehend는 text의 의미와 sentiment를 분석합니다.
- Bedrock은 foundation model을 API로 제공하며 처음부터 모델을 학습시키는 서비스가 아닙니다.
:::
:::exam-lens CLF-C02 Domain 3 (clf-3.7 AI/ML) 확인 항목
Textract는 문서, Comprehend는 NLP/sentiment, Rekognition은 image/video, Lex는 chatbot, Polly는 text-to-speech, Transcribe는 speech-to-text, Translate는 번역, Kendra는 enterprise search에 맞습니다. Bedrock은 foundation model API, Amazon Q는 AI assistant, SageMaker AI는 custom model 개발·학습·배포를 지원합니다.
:::
:::warning 관리형 AI에도 책임 있는 검토자가 필요
Bedrock과 SageMaker AI는 infrastructure 부담을 줄일 수 있지만 data rights, access, accuracy, bias, privacy 또는 중요한 결정을 대신 검증하지 않습니다. 생성 결과는 책임 있는 담당자가 확인하기 전까지 보조 정보로 취급합니다.
:::
:::exam-lens clf-3.7 service 선택
필요 기능이 이미 API로 제공되면 Textract, Comprehend, Rekognition, Lex, Polly, Transcribe, Translate, Kendra 같은 managed service를 고릅니다. Foundation model 기반 생성형 application에는 Bedrock, custom model 구축·학습·tuning·배포에는 SageMaker AI를 사용합니다. SageMaker는 더 넓은 platform이고 SageMaker AI가 제품 이름인 AI service입니다.
:::
