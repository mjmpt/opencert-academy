---
id: dbmlp-l-3.2c
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids:
- dbmlp-3.2
lang: ko
title: Model Serving 요청 및 응답 interface 검증
summary: 지원 요청 경로를 시험하고 request encoding, 권한, endpoint 상태, model 오류를 구별합니다.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/model-serving-quickstart
  title: Model Serving quickstart
  checked: '2026-12-19'
  expect:
  - endpoint
  - REST API
- url: https://docs.databricks.com/aws/en/machine-learning/model-serving/score-foundation-models
  title: Query a model serving endpoint
  checked: '2026-12-19'
  expect:
  - input data
  - serving endpoint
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
상품팀은 custom ranking model을 등록해 serving endpoint에 배포했습니다. Data science notebook은 pandas DataFrame을 보내지만 application은 nested object가 든 JSON을 보냅니다. 첫 요청은 점수를 반환했지만 production 요청은 validation 실패를 일으킵니다. Owner는 모델을 바꾸기 전에 원인이 model logic, request encoding, permission, endpoint availability 중 무엇인지 파악해야 합니다.
:::

## 알아야 할 내용
### Request shape도 배포 모델 계약의 일부
배포된 모델에는 caller와 prediction code 사이 interface가 있습니다. Caller는 endpoint에서 지원하고 모델 signature에 맞는 형식으로 데이터를 보내야 합니다. Column 이름, 값 유형, null 처리, 행 구조가 모두 중요합니다. JSON 문법은 맞더라도 signature와 맞지 않으면 request가 실패할 수 있습니다.

Databricks Model Serving은 REST interface와 client integration 등 endpoint query 경로를 제공합니다. 호출 application과 identity model에 맞춰 경로를 선택합니다. Server application은 service principal 또는 지원 credential mechanism으로 endpoint를 호출할 수 있습니다. Personal access token을 source code나 client-side app에 넣지 않습니다. 조직에서 승인한 secret 및 identity 정책을 사용합니다.

Tabular model은 serving 구성에 따라 split-oriented data, record 또는 다른 문서화된 형식 중 무엇을 기대하는지 확인합니다. Encoding은 모델이 예상한 열 및 유형을 보존해야 합니다. Text 또는 custom PyFunc model은 custom prediction code와 signature가 input object 해석 방식을 정합니다. Notebook cell만 보고 request schema를 추정하지 말고 model signature, serving 문서, endpoint error를 함께 사용합니다.

### Transport, authorization, prediction 실패 구별
HTTP 실패는 model이 실행되기 전 발생할 수 있습니다. Network timeout, 준비되지 않은 endpoint, permission 누락, 잘못된 credential은 model exception과 다른 문제입니다. 가능한 경우 status code, response body, request ID, 시각을 기록합니다. Access token이나 민감 payload field는 support ticket에 남기지 않습니다.

요청이 model에 도달한 뒤의 validation error는 누락 또는 예상 외 column을 가리키는 경우가 많습니다. Prediction error는 dependency 문제, artifact load 실패, code exception에서도 생길 수 있습니다. 실패 요청을 알려진 정상 fixture와 비교합니다. Fixture도 실패하면 model package 또는 serving 환경을 조사합니다. Fixture는 성공하고 live 요청만 실패하면 serialization과 caller payload 구성을 봅니다.

Response 계약도 request 계약만큼 중요합니다. Prediction 수, output field 이름, 값 유형, 행 순서 가정을 확인합니다. Client가 prediction을 잘못된 원본 행과 조용히 연결해서는 안 됩니다. 안정된 request ID를 포함하거나 interface가 보장하는 행 순서를 유지합니다. Client integration test에서 response parsing도 검증합니다.

### Production 호출을 관찰 가능하고 제한된 방식으로 운영
Caller는 endpoint의 문서화된 동작과 application retry 정책에 따라 일시 실패를 처리합니다. 무조건 재시도하면 downstream action이 중복되거나 부하가 늘 수 있습니다. Side effect가 없는 scoring 호출에는 횟수를 제한한 재시도가 적절할 수 있습니다. Payment 결정이나 workflow action은 application 차원에서 idempotency를 처리해야 합니다.

Timeout은 제품의 사용자 경험과 service latency에 맞춰 정합니다. Model startup 또는 실행의 일반 시간보다 짧은 client timeout은 endpoint가 결국 응답해도 반복 실패를 만들 수 있습니다. 반대로 무기한 대기는 application 자원을 묶습니다. 현실적인 payload 크기, concurrency, endpoint scaling 조건에서 p50 및 tail latency를 측정합니다.

| 실패 계층 | 일반적 근거 | 첫 확인 항목 |
|---|---|---|
| Caller encoding | Schema 또는 payload validation 오류 | JSON field와 type을 signature에 대조 |
| Identity 및 permission | Authorization response | Caller identity와 endpoint 접근 확인 |
| Endpoint 상태 또는 network | Timeout 또는 unavailable response | Endpoint 상태, route, network 경로 검사 |
| Model loading | Startup 또는 dependency 오류 | 저장 artifact load 및 dependency 환경 확인 |
| Prediction logic | Model exception 또는 잘못된 output | 최소 유효 fixture로 재현 |

## 실제 적용
Release owner는 integration test와 함께 민감정보를 제거한 sample request를 둡니다. Test가 등록 model signature를 읽고 문서화한 field로 request를 구성하게 합니다. Application과 같은 identity 경로를 사용해 nonproduction endpoint를 호출하고 response를 parsing한 뒤 각 input 행에 기대 output이 있는지 확인합니다. 필수 field 누락 사례를 포함해 오류가 명확하고 조치 가능한지 검증합니다.

```python
import requests

response = requests.post(
    endpoint_url,
    headers={"Authorization": f"Bearer {token}"},
    json={"dataframe_records": [
        {"income": 72000.0, "region": "north"},
        {"income": 51000.0, "region": "west"},
    ]},
    timeout=30,
)
response.raise_for_status()
payload = response.json()
assert len(payload["predictions"]) == 2
```

정확한 request envelope는 배포 모델이 지원하는 interface에 따릅니다. 예시는 설명용이므로 현재 endpoint 문서 및 model signature와 일치시켜야 합니다. Production code는 승인된 runtime identity 또는 secret store에서 credential을 가져옵니다. Token을 출력하거나 notebook에 저장하지 않습니다.

Test가 실패하면 먼저 request가 endpoint에 도달했는지 기록합니다. Payload와 signature를 비교한 뒤 sanitized request를 test deployment에 다시 보냅니다. Serving log와 latency 및 error metric도 확인합니다. Fixture는 통과하고 client 요청만 실패하면 client serializer를 수정합니다. 둘 다 실패하면 package, model code, dependency loading을 조사합니다.

Deployment gate는 endpoint 구성 변경 후 smoke test를 수행합니다. 정상 요청, 잘못된 요청, output parsing, caller identity를 확인합니다. Endpoint health와 model output correctness는 따로 봅니다. Release owner는 model version과 interface version을 기록해 rollback 때 호환되는 application 계약도 되돌릴 수 있게 합니다.

:::predict 클라이언트가 레코드 두 개를 보냅니다. 응답은 유효한 숫자 두 개지만 클라이언트가 점수를 잘못된 계정에 연결합니다. 어떤 테스트가 이 결함을 드러낼까요?
기대 점수가 서로 다른 고정 데이터 두 개를 선택합니다. 각각 따로 실행한 다음 두 레코드를 함께 순서를 바꿔 실행합니다. 합의된 응답 계약에 따라 각 결과가 해당 입력과 연결되는지 확인합니다. 개수와 자료형만 검사하면 두 순서 모두 통과할 수 있습니다.
:::

```oca-lab
{
  "id": "dbmlp-3.2c-review",
  "type": "branch",
  "title": "배치 응답 처리 테스트",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A 단독 요청은 0.12, B는 0.91을 반환합니다. 인터페이스는 위치별 결과를 약속합니다. B, A 순서로 요청하면 어떤 응답이어야 할까요?",
      "choices": [
        {
          "label": "0.91 다음에 0.12가 오는지 확인합니다.",
          "verdict": "best",
          "outcome": "이 단언문은 두 위치를 모두 검사합니다.",
          "explain": "이 계약에 따르면 첫 번째 점수는 첫 번째 제출 레코드에 해당합니다.",
          "next": "second"
        },
        {
          "label": "비교하기 전에 두 점수를 정렬합니다.",
          "verdict": "avoid",
          "outcome": "순서가 뒤바뀐 응답도 통과할 수 있습니다.",
          "explain": "정렬하면 클라이언트가 의존하는 입력과 결과의 연결이 사라집니다."
        }
      ]
    },
    "second": {
      "prompt": "원시 응답은 올바릅니다. 하지만 애플리케이션에는 A가 0.91을 받은 것으로 표시됩니다. 다음 테스트는 어디서 실행해야 할까요?",
      "choices": [
        {
          "label": "두 예제로 모델을 다시 학습합니다.",
          "verdict": "avoid",
          "outcome": "연결 오류를 시험하지 않은 상태로 남깁니다.",
          "explain": "애플리케이션이 처리하기 전 두 예측은 각각의 기준값과 이미 일치합니다."
        },
        {
          "label": "캡처한 응답을 클라이언트 매핑 코드에 다시 입력합니다.",
          "verdict": "best",
          "outcome": "테스트가 연결 단계만 분리해 확인합니다.",
          "explain": "알려진 응답을 사용하면 모델을 바꾸지 않고 매핑을 재현할 수 있습니다."
        }
      ]
    }
  }
}
```

:::warning 흔한 실수
- **모든 request 실패를 model 결함으로 취급합니다.** Transport, authorization, validation, prediction 중 어디인지 분류합니다.
- **Notebook 입력과 endpoint JSON이 같다고 가정합니다.** Client가 실제 전송하는 wire format을 시험합니다.
- **Output 구조를 무시합니다.** Prediction 수, 이름, 유형, 원본 행 연결을 확인합니다.
- **Credential을 client code나 log에 둡니다.** 승인 runtime identity를 사용하고 token을 보호합니다.
- **모든 오류를 제한 없이 재시도합니다.** 횟수를 제한하고 application idempotency를 유지합니다.
- **Endpoint 상태만 시험합니다.** 준비된 endpoint도 잘못된 요청을 받거나 잘못된 결과를 반환할 수 있습니다.
:::

:::exam-lens 시험 초점
- Model signature를 입출력 구조 계약으로 이해합니다.
- Serving, authorization, serialization, model execution 오류를 구별합니다.
- Caller 및 identity에 맞는 지원 API/interface를 고릅니다.
- Rollout 전에 production 유사 요청과 response parsing을 시험합니다.
- Credential 및 request data를 보호하면서 latency와 error를 모니터링합니다.
:::

## 요약
- Request payload는 signature 및 endpoint interface에 맞아야 합니다.
- 전송, 권한, endpoint 상태, model loading, prediction은 서로 다른 실패 계층입니다.
- 승인된 인증, 제한된 timeout과 retry, 명시적 output 검사를 적용합니다.
- Correlation ID 및 version을 기록하되 민감한 request 데이터는 최소화합니다.
