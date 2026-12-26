---
id: aip-l-1.5
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.5
lang: ko
title: 청킹 전략, 파싱 옵션 및 Titan Text Embeddings V2
summary: Amazon Bedrock Knowledge Bases에서 문서 파싱과 청킹 전략을 선택하고, Amazon Titan Text Embeddings V2 차원을 정하는 방법을 설명합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-chunking.html
  title: How content chunking works for knowledge bases
  checked: 2026-12-06
  expect:
  - Hierarchical chunking
  - Semantic chunking
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-advanced-parsing.html
  title: Parsing options for your data source
  checked: 2026-12-06
  expect:
  - default parser
  - Bedrock Data Automation
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/titan-embedding-models.html
  title: Amazon Titan Text Embeddings models
  checked: 2026-12-06
  expect:
  - amazon.titan-embed-text-v2:0
  - Requests Per Minute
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
한 엔지니어링 팀이 40,000건의 재무 보고서, 복잡한 다이어그램이 포함된 기술 매뉴얼, 제품 사양 표를 대상으로 Amazon Bedrock Knowledge Base를 구축했습니다. 사용자는 두 가지 검색 실패를 발견했습니다. 표의 행이 청크 사이에서 반으로 잘려 모델이 핵심 수치를 놓쳤고, 수백만 개의 구절이 인덱싱되면서 벡터 스토리지 사용량이 빠르게 늘었습니다. 프로덕션으로 확장하기 전에, 올바른 파서를 고르고, 표와 문맥을 보존하는 청킹 전략을 선택하고, 검색 정확도와 스토리지 비용의 균형을 맞추는 Amazon Titan Text Embeddings V2 차원을 정해야 합니다.
:::

## 알아야 할 핵심 내용

### 파싱 옵션과 비용 트레이드오프

파싱은 청킹이 실행되기 전에 원본 파일에서 원시 콘텐츠를 추출합니다. Amazon Bedrock Knowledge Bases는 세 가지 파서를 제공합니다.

- **Amazon Bedrock 기본 파서.** `.txt`, `.md`, `.html`, `.doc`/`.docx`, `.xls`/`.xlsx`, `.pdf` 파일에서 텍스트만 추출하며 사용 요금이 없습니다. 다만 차트, 그림, 다이어그램 같은 시각 요소는 놓칩니다.
- **Amazon Bedrock Data Automation(BDA) 파서.** `.pdf`, `.jpeg`, `.png` 파일에서 그림, 차트, 표, 이미지를 추출하는 완전 관리형 멀티모달 파서입니다. 추출된 시각 자료는 응답 생성이나 출처 귀속을 위해 S3 대상에 저장됩니다. 사용자 지정 프롬프트 엔지니어링이 필요하지 않으며, 처리된 문서 페이지나 이미지 단위로 과금됩니다.
- **파운데이션 모델 파서.** 파운데이션 모델을 사용하여 멀티모달 콘텐츠를 추출하며, 추출 프롬프트를 사용자 지정할 수 있습니다. 처리된 입력 및 출력 토큰으로 과금되며, 데이터 소스의 모든 파일을 합쳐 **총 100GB 파일 크기 제한**을 적용합니다.

PDF에는 중요한 비용 규칙이 적용됩니다. Bedrock Data Automation이나 파운데이션 모델을 파서로 선택하면, 해당 파서는 텍스트 기반 PDF를 포함하여 데이터 소스의 **모든 `.pdf` 파일**을 처리합니다. 따라서 계정은 전체 PDF 코퍼스에 대해 BDA 페이지 요금이나 FM 토큰 요금을 부담하게 됩니다.

### 표준, 계층적, 의미 기반 청킹

파싱이 끝나면 텍스트 문서는 임베딩 전에 청크로 나뉩니다. 반면 Nova 멀티모달 임베딩이 처리하는 오디오, 비디오, 이미지 파일은 모델 수준에서 1초에서 30초 간격(기본값 5초)으로 청킹되거나, BDA를 사용하는 경우 먼저 전사본과 장면 요약으로 변환됩니다. Bedrock은 다섯 가지 텍스트 청킹 옵션을 제공합니다.

- **기본 청킹.** 문장 경계를 존중하면서 텍스트를 약 **300토큰** 크기의 청크로 나눕니다.
- **고정 크기 청킹.** 청크당 최대 토큰 수와 연속된 청크 사이의 겹침 비율을 설정할 수 있습니다. 고급 파서나 HTML에서 파싱된 콘텐츠에서는 토큰 한도가 더 크더라도 페이지나 섹션 같은 논리적 경계를 존중하며, 경계를 넘어 병합하지 않습니다.
- **청킹 없음.** 파일 전체를 하나의 청크로 취급합니다(대규모 코퍼스에는 미리 분할된 문서가 필요합니다). 청킹 없음을 선택하면 인용의 페이지 번호가 비활성화되고 `x-amz-bedrock-kb-document-page-number`로 필터링할 수 없습니다.
- **계층적 청킹.** 텍스트를 두 단계의 상위(부모)와 하위(자식) 구조로 구성하며, 최대 부모 청크 토큰, 최대 자식 청크 토큰, 연속된 부모 사이와 연속된 자식 사이의 절대 겹침 토큰을 설정합니다. 검색은 정밀하고 작은 자식 청크를 찾은 뒤, 일치한 자식 청크를 더 넓은 부모 청크로 바꿉니다. 여러 자식 일치가 하나의 부모 청크로 합쳐질 수 있으므로, `numberOfResults`보다 적은 결과가 반환될 수 있습니다. 위 구성의 조합이 8,000토큰을 넘으면 벡터 메타데이터 크기 한도에 걸릴 수 있으므로, S3 벡터 버킷과 함께 계층적 청킹은 권장되지 않습니다.
- **의미 기반 청킹.** 파운데이션 모델을 사용하여 의미에 따라 문장을 묶습니다(데이터 양에 따라 FM 사용 비용이 추가됩니다). 세 가지 하이퍼파라미터를 조정합니다. **최대 토큰**(문장 경계를 존중하면서 청크당 상한), **버퍼 크기**(임베딩 비교를 위해 함께 묶는 주변 문장 수, `1`이면 3문장을 평가하며, 버퍼가 클수록 문맥을 더 많이 포착하지만 노이즈 위험도 커짐), **분할 백분위수 임계값**(값이 높을수록 분할 전에 더 큰 차이가 필요하여 청크 수는 적고 크기는 커짐).

최대 토큰 기반 청킹 전략(기본, 고정 크기, 계층적, 의미 기반) 중 어떤 것을 쓰든, 표나 그림이 포함된 마크다운 파싱 문서(`.md`, 고급 또는 FM 파서, 변환된 HTML)에 대해서는, 전체 페이지 텍스트나 전체 표가 **10,000자 이하**이면 더 넓은 문맥으로 붙일 수 있습니다. 이때 공유 문맥 히트는 중복 제거되므로, 다시 `numberOfResults`보다 적은 항목이 반환될 수 있습니다. S3 벡터 버킷에서는 이 문맥을 수용하도록 `AMAZON_BEDROCK_TEXT`와 `AMAZON_BEDROCK_METADATA`를 필터링 불가능한 메타데이터 키로 구성하십시오. 전체 표 교체 대신 표 내부에서 엄격한 청크 수준 일치가 필요하면, 청킹 없음을 선택하고 사용자 지정 변환 Lambda 함수에서 표를 나누십시오.

### Amazon Titan Text Embeddings V2와 차원 크기 산정

`amazon.titan-embed-text-v2:0`은 텍스트를 RAG, 문서 검색, 리랭킹, 분류에 최적화된 `(1 x n)` 벡터로 변환합니다. 비어 있지 않은 문자열을 최대 **8,192토큰** 또는 **50,000자**(영어에서 토큰당 평균 4.7자)까지 받으며, 영어와 미리 보기 단계의 100개 이상 언어를 지원합니다. 다만 언어 간 쿼리(예: 한국어로 인덱싱하고 독일어로 질의)는 최적 이하의 결과를 반환합니다. 8,192토큰 창이 있더라도 AWS는 검색을 위해 문서를 논리적 단락이나 섹션으로 나눌 것을 권장합니다. Titan Text Embeddings V2는 `maxTokenCount`나 `topP` 같은 텍스트 생성 추론 파라미터를 받지 않는다는 점에 유의하십시오.

비용, 용량, 지연 시간을 좌우하는 운영상의 선택은 두 가지입니다.

- **차원(`1,024`, `512`, `256`).** `1,024`가 기본 출력 벡터 크기이고, `512`와 `256`은 더 작은 벡터를 생성합니다. 512 또는 256 차원을 선택하면 OpenSearch k-NN이나 Aurora `pgvector`(`vector(512)` 또는 `vector(256)`) 같은 스토어에서 벡터 스토리지와 메모리 사용량이 줄어들며, 벤치마크된 검색 품질이 목표 기준 안에 머무르면 인프라 비용이 낮아집니다.
- **호출 모드와 스로틀링.** Titan Text Embeddings는 온디맨드와 Provisioned Throughput을 지원하며, **지연 시간 최적화 엔드포인트 호출**(실시간 검색 쿼리에 권장)과 **처리량 최적화 배치 작업**(대량 인덱싱을 빠르게 수행)을 제공합니다. 중요한 점은 Bedrock 임베딩 모델은 TPM(Tokens Per Minute)이 아니라 **RPM(Requests Per Minute)** 기준으로 스로틀링된다는 것입니다. 따라서 용량 계획과 할당량 증가 요청은 RPM을 대상으로 해야 합니다.

## 실무 작동 방식

수집 벤치마킹 중에 팀은 Knowledge Base 임베딩 구성을 확정하기 전에 토큰 수를 측정하고 벡터 응답을 검증하기 위해 `bedrock-runtime`을 통해 `amazon.titan-embed-text-v2:0`을 직접 호출합니다.

```python
import json
import boto3
from botocore.exceptions import ClientError

client = boto3.client("bedrock-runtime", region_name="us-east-1")
model_id = "amazon.titan-embed-text-v2:0"

payload = {
    "inputText": "Quarterly revenue increased across cloud infrastructure segments."
}

try:
    response = client.invoke_model(
        modelId=model_id,
        body=json.dumps(payload),
        accept="application/json",
        contentType="application/json",
    )
    result = json.loads(response["body"].read())
    print("Input tokens:", result.get("inputTextTokenCount"))
    print("Embedding length:", len(result.get("embedding", [])))
except ClientError as err:
    print("Invocation failed:", err.response["Error"]["Message"])
```

`amazon.titan-embed-text-v2:0`에 대해 `invoke_model`을 사용하면, 전체 배치 인덱싱 작업을 실행하고 대상 벡터 스토어에서 일치하는 `vector(n)` 열이나 `knn_vector`의 `dimension`을 설정하기 전에 `inputTextTokenCount`를 확인하고 임베딩 차원을 검증할 수 있습니다.

### 청킹 전략 비교

| 청킹 전략 | 세분성과 동작 | 추가 비용 또는 한도 | 가장 적합한 사용 사례 |
|---|---|---|---|
| 기본 청킹 | 문장 경계를 지키는 약 300토큰 | 추가 FM 비용 없음 | 일반 비정형 텍스트 코퍼스 |
| 고정 크기 청킹 | 사용자 지정 최대 토큰과 겹침 비율. 파싱된 경계를 존중 | 추가 FM 비용 없음 | 경계 겹침이 있는 예측 가능한 청크 크기 |
| 계층적 청킹 | 자식 청크를 검색하고 부모 청크를 반환 | 두 단계. S3 벡터 버킷에서는 8,000토큰 초과 피하기 | 정밀한 벡터 일치와 넓은 문맥의 균형 |
| 의미 기반 청킹 | FM이 버퍼 크기와 분할 백분위수를 기준으로 문장을 묶음 | 코퍼스 규모에 따라 FM 비용 추가 | 주제 전환이 중요한 서술형 문서 |
| 청킹 없음 | 문서 하나가 청크 하나 | 페이지 인용과 페이지 번호 필터 비활성화 | 미리 분할된 파일 또는 사용자 지정 Lambda 청킹 |

:::predict 검색 테스트에서 512차원은 합의된 검색 점수를 충족하고 1,024차원보다 벡터 저장 공간을 적게 사용합니다. 모든 문서를 다시 색인하기 전에 팀은 무엇을 확인해야 합니까?
같은 쿼리 집합과 승인 기준으로 결과를 확인하고, 대상 store에 설정된 벡터 dimension을 점검하며, 대표 ingestion 및 검색 샘플을 검증하십시오. 전체 재색인을 예약하기 전에 배치의 RPM 용량도 추정하십시오.
:::

chunking은 검색 작업과 소스 구성에 맞춰 결정해야 합니다. 정책 설명서에서는 유용한 청크에 section 제목과 규칙을 정의하는 인접 조건이 필요할 수 있습니다. 재무 보고서에서는 표의 행과 레이블을 함께 이해할 수 있어야 합니다. 작은 청크는 일치 항목을 더 구체적으로 만들 수 있고, 더 큰 청크나 parent 청크는 맥락을 유지할 수 있습니다. 검색 관련성과 함께, 검토자가 생략된 내용을 추측하지 않고 반환된 구절을 해석할 수 있는지도 테스트하십시오.

임베딩 dimension도 측정에 근거해 절충해야 합니다. 작은 벡터는 저장 공간과 메모리 요구량을 줄이지만, dimension을 바꾸기 전에 같은 대표 쿼리 집합으로 검색 품질을 비교해야 합니다. 대규모 색인 작업은 요청량을 추정하고 RPM 용량을 검증하십시오. 서비스는 분당 요청 수에 따라 임베딩 요청을 제한합니다. 배치 색인과 실시간 검색은 지연 시간 요구가 다르므로 각 경로에 맞는 호출 방식을 선택하십시오. 임베딩 응답과 대상 store에서 선택한 벡터 dimension을 일치시키고, 전체 corpus를 처리하기 전에 소규모 ingestion 및 검색 샘플을 검증하십시오.

:::warning 흔한 실수
- **비용을 확인하지 않고 혼합 PDF 버킷에 BDA나 FM 파싱을 켜는 것.** 고급 파서는 데이터 소스의 모든 `.pdf`에 실행되며, 무료 기본 파서로 처리할 수 있는 텍스트 전용 PDF도 포함됩니다.
- **Titan Text Embeddings에 TPM 할당량 증가를 요청하는 것.** Bedrock의 임베딩 모델은 TPM(Tokens Per Minute)이 아니라 RPM(Requests Per Minute)으로 스로틀링됩니다.
- **S3 벡터 버킷과 8,000토큰을 넘는 계층적 청킹을 결합하는 것.** 큰 부모 청크와 첨부된 10,000자 표 문맥은 S3 벡터 버킷의 메타데이터 크기 한도를 넘을 수 있습니다.
- **페이지 수준 인용이 필요한데 청킹 없음을 사용하는 것.** 청킹 없음을 선택하면 인용에서 페이지 번호가 제거되고 `x-amz-bedrock-kb-document-page-number`로 필터링할 수 없습니다.
- **Titan Text Embeddings V2에서 언어 간 검색에 의존하는 것.** 한 언어로 문서를 인덱싱하고 다른 언어로 질의하면 최적 이하의 결과가 나옵니다.
:::

:::exam-lens 시험 핵심 포인트
- 세 가지 파서를 비교할 수 있어야 합니다. 기본 파서(무료, 텍스트 전용), Bedrock Data Automation(페이지/이미지 단위 요금, 프롬프트 사용자 지정 없음), 파운데이션 모델(토큰 요금, 사용자 지정 프롬프트, 총 100GB 파일 한도)이며, 고급 파서는 모든 PDF를 처리한다는 점을 알아야 합니다.
- 청킹의 트레이드오프를 알아야 합니다. 기본(약 300토큰), 고정 크기, 계층적(자식 검색 후 부모 반환, 절대 겹침 토큰), 의미 기반(`Maximum tokens`, `Buffer size`, `Breakpoint percentile threshold`, 추가 FM 비용), 청킹 없음의 제약이 여기에 해당합니다.
- 마크다운 표와 그림에 대한 더 넓은 문맥 첨부 기능(최대 10,000자, `numberOfResults`보다 적은 결과, S3 벡터 버킷용 `AMAZON_BEDROCK_TEXT` 및 `AMAZON_BEDROCK_METADATA` 키)을 알아야 합니다.
- `amazon.titan-embed-text-v2:0`의 사양을 알아야 합니다. 8,192토큰 / 50,000자, 출력 크기 `1,024`(기본), `512`, `256`, 지연 시간 최적화 엔드포인트와 배치 작업의 차이, RPM 스로틀링이 여기에 해당합니다.
:::

## 요약

- 무료 텍스트 전용 추출에는 기본 파서를, 프롬프트 없이 페이지/이미지 단위로 과금되는 멀티모달 파싱에는 Bedrock Data Automation을, 100GB 총 한도 안에서 사용자 지정 추출 프롬프트가 필요하면 파운데이션 모델을 선택하십시오.
- 예측 가능한 토큰 크기에는 기본 또는 고정 크기 청킹을, 작은 검색 단위와 넓은 부모 문맥을 짝짓는 데는 계층적 청킹을, 의미 기준 경계에는 의미 기반 청킹을, 미리 분할되었거나 사용자 지정 Lambda 파이프라인에는 청킹 없음을 선택하십시오.
- 마크다운으로 파싱된 파일에 최대 토큰 전략을 적용하면, Bedrock은 전체 페이지나 전체 표 문맥을 붙여 10,000자까지 표와 그림을 보존합니다.
- Amazon Titan Text Embeddings V2(`amazon.titan-embed-text-v2:0`)는 1,024, 512, 256 차원을 지원하고, 최대 8,192토큰을 처리하며, 분당 요청 수(RPM)로 스로틀링됩니다.
