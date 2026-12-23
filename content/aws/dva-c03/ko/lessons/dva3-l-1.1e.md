---
id: dva3-l-1.1e
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.1
lang: ko
title: Amazon API Gateway로 API 만들기
summary: REST API와 HTTP API의 차이, Lambda 프록시 통합, 요청 검증, 매핑과 상태 코드 재정의, 스로틀링, 사용 계획, CORS를 설명합니다.
sources:
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/rest-api-jwt-authorizer.html
  title: "Control access to REST APIs using JWT authorizers"
  checked: 2026-12-23
  expect: ["JWT authorizer", "403 Forbidden"]
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-vs-rest.html
  title: Choose between REST APIs and HTTP APIs (Amazon API Gateway)
  checked: 2026-12-13
  expect:
  - http api
  - rest api
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/set-up-lambda-proxy-integrations.html
  title: Lambda proxy integrations in API Gateway
  checked: 2026-12-13
  expect:
  - statuscode
  - body
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-method-request-validation.html
  title: Request validation for REST APIs in API Gateway
  checked: 2026-12-13
  expect:
  - validat
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-api-usage-plans.html
  title: Usage plans and API keys for REST APIs
  checked: 2026-12-13
  expect:
  - usage plan
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/how-to-cors.html
  title: CORS for REST APIs in API Gateway
  checked: 2026-12-13
  expect:
  - cors
---

:::brief 공개 REST API가 과도한 호출을 제한하고 토큰을 인가해야 합니다
모바일 앱 팀에는 제품과 주문을 위한 공개 API가 필요합니다. 1차 버전은 백엔드가 돌려주는 것을 그대로 반환했고, 첫 주에 세 가지 문제가 생겼습니다. 형식이 잘못된 JSON 본문이 Lambda 함수를 죽였고, 한 파트너가 API에 요청을 쏟아부어 모두의 응답이 느려졌으며, 웹 프런트엔드는 CORS 오류 때문에 브라우저에서 API를 호출할 수 없었습니다. 여러분이 API 계층을 맡고 있으며, 백엔드를 다시 작성하지 않고 세 문제를 모두 고쳐야 합니다.
:::

## API Gateway 통합, 스테이지, 스로틀링, 인증 구성하기

### API Gateway가 하는 일

Amazon API Gateway는 API를 위한 관리형 정문입니다. HTTPS 요청을 받아 인증하고 스로틀링하며, 검증하고 변환한 뒤 백엔드로 전달합니다. 백엔드는 Lambda 함수, HTTP 엔드포인트, 다른 AWS 서비스, 또는 프라이빗 통합을 통한 VPC 리소스가 될 수 있습니다. 확장은 자동으로 이루어지며, 서버를 직접 관리할 필요가 없습니다.

API Gateway는 여러 가지 API 유형을 제공합니다.

| 유형 | 설명 |
|---|---|
| **REST API** | 전체 기능 제공: 요청 검증, 요청과 응답 매핑 템플릿, API 키와 사용 계획, 리소스 정책, 캐싱, 카나리 배포, AWS WAF, 프라이빗 API |
| **HTTP API** | 더 단순하고 저렴하며 지연 시간이 짧음. JWT 권한 부여자와 CORS가 기본 제공됨. 기능은 적음 |
| **WebSocket API** | 채팅과 실시간 대시보드를 위한 양방향 통신 |

시험은 REST API의 깊이 때문에 REST API를 중심으로 다룹니다. 하지만 Lambda나 HTTP로 빠르게 프록시하면서 JWT 권한 부여만 필요하고, 사용 계획, 캐싱, 요청 검증은 필요 없을 때는 HTTP API가 맞는 선택이라는 점을 알고 있어야 합니다.

### 리소스, 메서드, 통합

REST API는 **리소스**(`/orders`, `/orders/{id}`)의 트리이며, 각 리소스에 **메서드**(`GET`, `POST`)가 붙습니다. 각 메서드에는 **메서드 요청**(클라이언트가 보내는 것), **통합 요청**(백엔드로 보내는 것), **통합 응답**, 그리고 **메서드 응답**(클라이언트가 받는 것)이 있습니다.

통합 유형은 다음과 같습니다.

- **Lambda 프록시(`AWS_PROXY`)**: 요청 전체(헤더, 경로, 쿼리 문자열, 본문)를 이벤트로 함수에 전달합니다. 함수는 `statusCode`, `headers`, `body`(문자열)를 가진 JSON 객체를 반환해야 합니다. 가장 단순하고 가장 흔한 방식입니다. 함수가 전체 응답을 만들기 때문에 API Gateway가 하는 변환은 거의 없습니다.
- **Lambda 사용자 지정(비프록시)**: Velocity 템플릿 언어(VTL)로 요청과 응답의 모양을 정하는 매핑 템플릿을 정의합니다.
- **HTTP 프록시와 HTTP 사용자 지정**: 기존 웹 백엔드용입니다.
- **AWS 서비스 통합**: 중간에 Lambda 함수 없이 AWS API를 직접 호출합니다. 예를 들어 DynamoDB에 항목을 쓰거나 SQS 메시지를 보냅니다.
- **모의(Mock)**: API Gateway가 직접 응답합니다. 프런트엔드 초기 작업과 테스트에 유용합니다.

### 요청 검증

REST API는 백엔드를 호출하기 **전에** 요청을 검사할 수 있습니다. 본문에 대한 **모델**(JSON Schema)을 정의하고, 필수 쿼리 문자열이나 헤더를 표시합니다. 요청 검증기는 잘못된 요청을 `400 Bad Request`로 거부하며, 이때 Lambda는 호출되지 않습니다. 그래서 비용을 아끼고 형식이 잘못된 입력을 막을 수 있습니다. 메서드마다 "validate body"와 "validate query string parameters and headers"를 켜서 사용합니다.

### 변환과 상태 코드

비프록시 통합에서는 **매핑 템플릿**으로 요청이나 응답의 모양을 바꿀 수 있습니다. 필드 이름을 바꾸거나, 컨텍스트의 값을 추가하거나, JSON을 평탄화할 수 있습니다. **게이트웨이 응답**은 API Gateway가 직접 만드는 오류 응답을 사용자 지정합니다. 예를 들어 키가 없을 때는 `403`, 스로틀링에는 `429`, 통합 시간 초과에는 `504`를 사용합니다. 통합 응답에서는 백엔드 결과나 오류를 특정 HTTP 상태 코드로 매핑할 수 있습니다. 상태 코드를 재정의하는 방법이 이것입니다(예: 오류를 담은 백엔드의 `200`을 `404`로 바꿈). Lambda 프록시에서는 함수가 반환하는 객체에 상태 코드를 직접 설정합니다.

### 스로틀링, API 키, 사용 계획

API Gateway는 여러 수준에서 스로틀링합니다. 리전별 계정 수준(할당량 페이지에 초당 10,000건 요청과 토큰 버킷 알고리즘에 따른 버스트 용량이 나와 있습니다), 스테이지나 메서드별 설정, 그리고 사용 계획을 통한 클라이언트별 제한입니다. **사용 계획**은 스로틀(속도와 버스트)과 할당량(하루, 주, 월 단위 요청 수)을 정의하고, 이를 **API 키**에 연결합니다. API 키는 클라이언트를 식별하고 사용량을 측정합니다. 하지만 인증을 위한 보안 메커니즘이 **아닙니다**. 인증에는 IAM, Cognito 또는 Lambda 권한 부여자를 사용해야 합니다(보안 강의를 참고하십시오). 한도를 넘은 클라이언트는 `429 Too Many Requests`를 받습니다.

### CORS

브라우저는 API가 허용하지 않는 한, 다른 출처의 API를 웹 페이지가 호출하지 못하도록 막습니다. 이것이 **CORS(교차 출처 리소스 공유)**입니다. 사용자 지정 헤더나 JSON 콘텐츠 유형을 쓰는 호출에서는 브라우저가 먼저 `OPTIONS` 프리플라이트 요청을 보냅니다. API는 이 요청에 `Access-Control-Allow-Origin`, `Access-Control-Allow-Methods`, `Access-Control-Allow-Headers`로 응답해야 합니다. API Gateway에서는 리소스에 CORS를 켜면, REST API의 경우 `OPTIONS` 메서드(모의 통합)가 추가됩니다. Lambda 프록시 통합에서는 **실제** 응답(`GET`, `POST`)에도 `Access-Control-Allow-Origin` 헤더가 있어야 합니다. 프록시는 그 헤더를 자동으로 추가하지 않기 때문입니다. HTTP API에는 이를 처리하는 CORS 설정이 있습니다.

**다시 배포하는 것을 잊는 것.** REST API의 변경 사항은 스테이지에 **배포**를 만들어야 적용됩니다.

```oca-walkthrough
{
  "id": "dva3-l-1-1e-apigw-lifecycle",
  "mode": "flow",
  "platform": "Amazon API Gateway",
  "title": "API Gateway REST API에서 POST /orders 요청 추적",
  "caption": "이 REST API는 JWT authorizer, 요청 검증, Lambda 통합을 사용합니다.",
  "trademark": "AWS 공식 문서를 기반으로 한 설명 다이어그램입니다. Amazon Web Services 및 AWS는 Amazon.com, Inc. 또는 그 계열사의 상표입니다. OpenCert Academy는 AWS와 제휴 관계가 없습니다.",
  "nodes": [
    {
      "id": "client",
      "label": "Client",
      "sub": "HTTPS 요청"
    },
    {
      "id": "auth",
      "label": "Authorizer",
      "sub": "JWT / orders.write"
    },
    {
      "id": "throttle",
      "label": "Stage & Throttle",
      "sub": "속도 및 버스트 제한"
    },
    {
      "id": "backend",
      "label": "Integration",
      "sub": "Lambda 또는 HTTP"
    }
  ],
  "steps": [
    {
      "label": "1. HTTPS 요청 수신",
      "note": "API Gateway가 TLS를 종료하고 경로와 메서드를 일치시킵니다.",
      "activeNodes": [
        "client"
      ]
    },
    {
      "label": "2. 인가 평가",
      "note": "JWT authorizer가 POST /orders의 토큰을 검증합니다. 만료된 토큰은 401을 반환합니다. 유효한 토큰에 필수 orders.write 스코프가 없으면 403을 반환합니다.",
      "activeNodes": [
        "auth"
      ]
    },
    {
      "label": "3. 스로틀링 및 검증 적용",
      "note": "요청 검증을 켜면 잘못된 본문에 400이 반환될 수 있습니다. 제한을 넘는 요청은 429를 받을 수 있습니다. 두 오류 모두 Lambda 통합을 호출하기 전에 발생합니다.",
      "activeNodes": [
        "throttle"
      ]
    },
    {
      "label": "4. 백엔드 통합 호출",
      "note": "인가된 요청만 대상 Lambda 또는 HTTP 엔드포인트를 호출합니다.",
      "activeNodes": [
        "backend"
      ]
    }
  ]
}
```

## 백엔드 오류, CORS 헤더, 요청 검증을 깔끔하게 매핑하기

올바른 상태 코드와 CORS 헤더를 반환하는 Lambda 프록시 핸들러는 다음과 같습니다.

```python
import json

def handler(event, context):
    try:
        body = json.loads(event.get("body") or "{}")
        order_id = save_order(body)           # your business code
        status, payload = 201, {"orderId": order_id}
    except KeyError as e:
        status, payload = 400, {"error": f"missing field {e}"}
    return {
        "statusCode": status,
        "headers": {
            "Content-Type": "application/json",
            "Access-Control-Allow-Origin": "https://shop.example.com",
        },
        "body": json.dumps(payload),     # body must be a string
    }
```

`statusCode`가 없는 객체를 반환하거나, `body`를 문자열이 아니라 딕셔너리로 반환하면 API Gateway는 `502 Bad Gateway`("malformed Lambda proxy response")로 응답합니다. 시험에 자주 나오는 전형적인 증상입니다.

본문 모델을 정의하고 검증을 켜는 설정은 다음과 같습니다(SAM과 CloudFormation이 받아들이는 OpenAPI 확장 발췌).

```yaml
x-amazon-apigateway-request-validators:
  all:
    validateRequestBody: true
    validateRequestParameters: true
x-amazon-apigateway-request-validator: all
components:
  schemas:
    NewOrder:
      type: object
      required: [sku, quantity]
      properties:
        sku:      {type: string}
        quantity: {type: integer, minimum: 1}
```

요청을 쏟아붓는 파트너는 AWS CLI v2로 사용 계획을 만들어 스로틀링합니다.

```bash
aws apigateway create-usage-plan --name partner-a \
  --throttle burstLimit=50,rateLimit=20 \
  --quota limit=100000,period=MONTH \
  --api-stages apiId=a1b2c3d4e5,stage=prod

aws apigateway create-api-key --name partner-a-key --enabled
aws apigateway create-usage-plan-key --usage-plan-id "$PLAN_ID" \
  --key-id "$KEY_ID" --key-type API_KEY
```

메서드에서는 "API key required"를 켜야 하며, 클라이언트는 키를 `x-api-key` 헤더에 담아 보냅니다. 이 변경을 마치면 형식이 잘못된 본문은 게이트웨이에서 `400`으로 멈추고, 파트너는 사용 계획을 넘으면 `429`를 받으며, 브라우저의 프리플라이트 요청도 성공합니다.

백엔드가 단순한 테이블 쓰기뿐이라면, **AWS 서비스 통합**으로 Lambda 함수를 없앨 수 있습니다. 통합 요청이 JSON 본문을 DynamoDB `PutItem` 호출로 매핑하고, API Gateway는 `dynamodb:PutItem`을 허용하는 역할을 맡습니다. 구성 요소가 줄어들면 지연 시간과 비용이 줄지만, 테스트하기 어려운 VTL 템플릿을 감수해야 합니다.

:::predict Lambda를 호출하기 전에 API Gateway가 403 또는 401을 반환한다면 어디를 먼저 확인해야 합니까?
Lambda 핸들러를 확인하기 전에 API Gateway 권한 부여자, 리소스 정책, 사용량 계획 키, IAM 권한을 점검합니다.
:::

:::warning 명시적 인가 검증 없이 백엔드 Lambda 노출하지 않기
- **잘못된 프록시 응답 형식을 반환하는 것.** `statusCode`가 없거나 `body`가 문자열이 아니면 `502`가 발생합니다. `json.dumps(payload)`로 반환해야 합니다.
- **CORS를 `OPTIONS`에만 설정하는 것.** 함수가 `Access-Control-Allow-Origin`을 보내지 않으면, 브라우저는 실제 응답도 계속 차단합니다.
- **API 키를 인증 수단으로 쓰는 것.** 누구든 키를 복사할 수 있습니다. IAM, Cognito 또는 Lambda 권한 부여자와 함께 사용해야 합니다.
- **Lambda 안에서만 검증하는 것.** 잘못된 호출 하나하나에 비용을 지불하게 됩니다. 검증은 게이트웨이에서 해야 합니다.
- **게이트웨이 시간 초과를 무시하는 것.** 통합에는 최대 실행 시간이 있습니다. 오래 걸리는 작업은 `202 Accepted`로 응답하고 비동기로(큐, Step Functions) 완료해야 합니다.
- **HTTP API로 충분한데 REST API를 고르거나, 그 반대로 하는 것.** HTTP API에는 사용 계획이나 요청 검증을 추가할 수 없습니다.
:::

:::exam-lens REST 대 HTTP API 및 권한 부여자 동작 구분하기
- 필요한 기능에 따라 REST, HTTP, WebSocket API 중 하나를 고릅니다.
- Lambda 프록시 응답 형식과, 잘못된 응답이 만드는 `502` 증상을 알고 있어야 합니다.
- 모델을 사용하는 요청 검증으로 게이트웨이에서 잘못된 입력을 거부하고, 매핑 템플릿이나 통합 응답으로 데이터를 변환하고 상태 코드를 재정의합니다.
- 사용 계획, API 키, 스로틀링을 적용해 백엔드를 보호하며, 키가 인증이 아니라는 점을 알고 있어야 합니다.
- 프리플라이트 요청과 실제 응답 모두에 올바른 헤더를 넣어 CORS 오류를 해결합니다.

핵심 요약:

- API Gateway는 인증, 스로틀링, 검증, 변환을 갖추고 백엔드 앞에 놓입니다.
- REST API는 기능이 가장 많고, HTTP API는 더 저렴하고 단순합니다.
- Lambda 프록시는 원본 요청을 그대로 전달하며, `statusCode`, `headers`, 문자열 `body`를 기대합니다.
- 모델과 검증기는 백엔드가 실행되기 전에 `400`을 반환합니다.
- 사용 계획은 API 키를 통해 클라이언트의 사용량을 측정하고 제한하지만, 키는 인증을 하지 않습니다.
- CORS는 프리플라이트 응답과 실제 응답 모두에 올바른 헤더가 필요합니다.
:::
