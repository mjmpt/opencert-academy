---
id: dva3-l-3.2
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-3.2
- dva3-3.1
lang: ko
title: '개발 환경에서 테스트하기: SAM 로컬 실행, Lambda 버전과 별칭, API Gateway 스테이지'
summary: 운영 전에 코드를 테스트합니다. SAM CLI로 Lambda 함수와 API를 로컬에서 실행하고, 테스트 이벤트와 모의 객체를 사용하며, Lambda 버전, 별칭, API Gateway 스테이지와 스테이지 변수로 환경을 분리하는 방법을 설명합니다.
sources:
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/serverless-sam-cli-using-invoke.html
  title: Introduction to testing with sam local invoke
  checked: 2026-12-13
  expect:
  - sam local invoke
  - event
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/using-sam-cli-local-start-api.html
  title: Introduction to testing with sam local start-api
  checked: 2026-12-13
  expect:
  - sam local start-api
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-versions.html
  title: Manage Lambda function versions
  checked: 2026-12-13
  expect:
  - $latest
  - version
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-aliases.html
  title: Create an alias for a Lambda function
  checked: 2026-12-13
  expect:
  - alias
  - weight
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/stage-variables.html
  title: Use stage variables for a REST API in API Gateway
  checked: 2026-12-13
  expect:
  - stage variable
---

:::brief 로컬 테스트가 별칭 라우팅을 건너뛰어 버그가 스테이징에 유입되었습니다
개발자가 주문 함수의 할인 로직을 바꿉니다. 지금까지 테스트하는 유일한 방법은 공유 개발 계정에 배포하고 앱을 직접 클릭해 보는 것인데, 한 번 시도할 때마다 10분이 걸립니다. 이번 달에는 두 번이나, 모두가 `$LATEST`에 배포했기 때문에 테스트되지 않은 변경이 운영 트래픽을 받는 함수에 도달했습니다. 팀 리더가 티켓을 엽니다. 개발자는 현실적인 이벤트로 로컬에서 테스트해야 하고, 각 환경은 자기 코드 버전을 호출해야 하며, API는 별도의 코드 없이 개발, 테스트, 운영 트래픽을 맞는 함수로 라우팅해야 합니다. 이 레슨은 그 작업에 쓰는 도구를 보여 줍니다.
:::

## SAM CLI, Lambda 버전 및 별칭, API 스테이지로 테스트하기

### 서버리스 코드의 테스트 수준

- **단위 테스트**는 AWS 호출을 모의 객체로 대체하고 핸들러의 로직을 실행합니다(예: Python의 `botocore.stub.Stubber` 또는 `moto`, JavaScript의 `aws-sdk-client-mock`). 빠르게 실행되며 모든 커밋마다 돌립니다.
- **로컬 통합 테스트**는 SAM CLI로 Lambda와 비슷한 컨테이너에서 함수를 실행하며, 샘플 이벤트를 사용합니다. 필요하면 실제 개발 리소스를 대상으로 합니다.
- **클라우드 통합 테스트**는 개발 또는 테스트 스테이지에 배포된 API나 함수를 호출합니다. 일부 동작(IAM 권한, 이벤트 소스 매핑, VPC 접근, 서비스 할당량)은 AWS 안에서만 드러나기 때문입니다.

시험에서는 각 수준에 어떤 도구가 맞는지, 그리고 로컬 에뮬레이션으로는 IAM 정책을 테스트할 수 없다는 점을 알아야 합니다.

### SAM CLI로 로컬 테스트하기

- `sam local invoke`는 Lambda 런타임을 흉내 내는 Docker 컨테이너에서 함수를 한 번 실행합니다. 이벤트 파일(`-e event.json`)과 환경 변수 재정의(`--env-vars env.json`)를 사용할 수 있습니다.
- `sam local generate-event`는 여러 소스에 대한 샘플 이벤트를 만듭니다. 예를 들어 `sam local generate-event s3 put`이나 `sam local generate-event apigateway aws-proxy`를 실행한 뒤 필요에 맞게 편집합니다.
- `sam local start-api`는 API Gateway처럼 요청을 함수로 라우팅하는 로컬 HTTP 서버를 실행합니다. 그래서 `curl`이나 브라우저로 테스트할 수 있습니다. 인터프리터 런타임은 서버를 다시 시작하지 않아도 코드 변경을 반영합니다.
- `sam local start-lambda`는 SDK나 AWS CLI가 Lambda 서비스인 것처럼 호출할 수 있는 로컬 엔드포인트를 노출합니다. 자동화된 테스트에 적합합니다.
- `sam sync --watch`는 코드 변경을 몇 초 안에 클라우드의 개발 스택으로 보냅니다. 실제 리소스를 대상으로 빠르게 테스트하는 방법입니다(개발 스택에만 사용하고, 운영에는 사용하지 않습니다).

로컬 실행은 코드가 AWS를 호출할 때 내 프로필의 자격 증명을 사용하므로, 함수가 실제 리소스를 건드릴 수 있습니다. 로컬 테스트는 개발 리소스를 대상으로 하십시오.

### Lambda 버전

**버전을 게시**하면 Lambda는 함수의 코드와 설정을 스냅샷으로 찍고 번호(1, 2, 3)를 부여합니다. 게시된 버전은 불변입니다. `$LATEST`는 편집 가능한, 게시되지 않은 사본입니다. 버전은 자체 ARN(`arn:aws:lambda:region:account:function:orders:7`)을 가지므로, 버전 7을 호출하는 클라이언트는 항상 같은 코드를 받습니다.

### Lambda 별칭

**별칭**은 버전을 가리키는 이름 붙은 포인터입니다. 예를 들어 `dev`, `test`, `prod`가 있으며, 각자 자체 ARN(`arn:aws:lambda:region:account:function:orders:prod`)을 가집니다. 이벤트 소스, API Gateway 통합, 그 밖의 서비스는 `$LATEST`가 아니라 별칭을 호출해야 합니다. 릴리스를 승격하려면 별칭을 새 버전으로 갱신하고, 롤백하려면 다시 이전 버전을 가리키게 합니다. 별칭은 **가중치 라우팅 구성**도 가질 수 있습니다. 예를 들어 호출의 90%는 버전 7로, 10%는 버전 8로 보낼 수 있습니다. 이것이 카나리 배포의 기반입니다(CI/CD 레슨에서 다룹니다). 별칭의 권한은 따로 관리됩니다. API Gateway가 `orders:prod`를 호출하도록 허용하는 리소스 정책이 있더라도, 그것이 `orders:dev` 호출까지 허용하지는 않습니다.

### API Gateway 스테이지와 스테이지 변수

REST API의 **배포**는 API 구성의 스냅샷이고, **스테이지**(`dev`, `test`, `prod`)는 배포를 가리키는 이름 붙은 참조입니다. 스테이지는 자체 URL, 설정, 로깅, 스로틀링, 캐시를 가집니다. **스테이지 변수**는 스테이지에 붙는 이름-값 쌍으로, API의 환경 변수와 같습니다. Lambda 통합은 함수 ARN에 스테이지 변수를 사용할 수 있습니다. 예를 들어 `arn:aws:lambda:eu-west-1:111122223333:function:orders:${stageVariables.lambdaAlias}`처럼 쓰면, API 정의 하나로 `dev` 스테이지는 `dev` 별칭을, `prod` 스테이지는 `prod` 별칭을 호출합니다. API Gateway는 자기가 호출하는 각 별칭에 권한이 있어야 합니다.

### 구성 요소의 대응 관계

| 환경 관심사 | Lambda | API Gateway |
|---|---|---|
| 불변 스냅샷 | 게시된 버전 | 배포 |
| 환경별 이름 포인터 | 별칭(`dev`, `prod`) | 스테이지(`dev`, `prod`) |
| 환경별 설정 | 버전별 환경 변수 | 스테이지 변수, 스테이지 설정 |
| 점진적 트래픽 이동 | 가중치 별칭 | 스테이지의 카나리 릴리스 |
| 롤백 | 별칭을 이전 버전으로 지정 | 스테이지를 이전 배포로 지정 |

### 테스트 데이터와 모의 객체

API Gateway는 **모의 통합**(백엔드 없이 응답을 반환)을 사용할 수 있습니다. 백엔드가 아직 없을 때 프런트엔드 팀에 유용합니다. 데이터의 경우, 환경마다 별도의 테이블이나 버킷을 사용하십시오(템플릿의 `Stage` 매개변수로 이름을 붙입니다). 합성 레코드로 채우고, 운영 개인 데이터를 복사해 쓰지 마십시오.

## $LATEST 대신 불변 버전을 가리키는 별칭 승격하기

개발자가 할인 변경을 로컬에서 테스트합니다.

```bash
sam build
sam local generate-event apigateway aws-proxy --method POST --path /orders \
  --body '{"items":[{"sku":"A1","qty":3}],"coupon":"WINTER10"}' > events/create.json
sam local invoke CreateOrderFunction -e events/create.json --env-vars env.dev.json
```

`env.dev.json`은 함수가 개발 테이블을 가리키게 합니다.

```json
{ "CreateOrderFunction": { "TABLE_NAME": "orders-dev", "STAGE": "dev" } }
```

그다음 빠른 수동 테스트를 위해 API 전체를 로컬에서 실행합니다.

```bash
sam local start-api --env-vars env.dev.json
curl -X POST http://127.0.0.1:3000/orders -d '{"items":[{"sku":"A1","qty":3}],"coupon":"WINTER10"}'
```

단위 테스트는 DynamoDB를 모의 객체로 대체하므로 파이프라인에서 밀리초 단위로 실행됩니다. 병합 후 파이프라인은 배포하고 버전을 게시한 뒤, 별칭을 옮깁니다.

```bash
aws lambda publish-version --function-name orders --description "discount fix"
# returns "Version": "8"
aws lambda update-alias --function-name orders --name dev --function-version 8
# after tests pass in dev and test:
aws lambda update-alias --function-name orders --name prod --function-version 8
```

API 쪽에서는 `dev` 스테이지에 스테이지 변수 `lambdaAlias=dev`가, `prod` 스테이지에 `lambdaAlias=prod`가 있습니다. 통합 URI는 `${stageVariables.lambdaAlias}`를 사용하며, 팀은 API Gateway가 각 별칭을 호출하도록 권한을 부여합니다.

```bash
aws lambda add-permission --function-name "orders:prod" \
  --statement-id apigw-prod --action lambda:InvokeFunction \
  --principal apigateway.amazonaws.com \
  --source-arn "arn:aws:execute-api:eu-west-1:111122223333:a1b2c3d4e5/prod/POST/orders"
```

버전 8이 운영에서 잘못 동작하면 `update-alias --function-version 7`을 실행해 새 빌드 없이 몇 초 만에 롤백합니다.

:::predict 프로덕션 API Gateway 스테이지가 `$LATEST` 대신 게시된 버전을 가리키는 별칭을 호출해야 하는 이유는 무엇입니까?
게시된 버전은 불변이므로 별칭을 사용하면 예측 가능한 라우팅과 즉각적 롤백이 가능합니다.
:::

:::warning 릴리스 검증 중 $LATEST를 직접 편집하지 않기
- **통합이 `$LATEST`를 가리키는 경우.** 어떤 배포든 운영 동작을 바꿉니다. 별칭을 사용하십시오.
- **로컬 테스트로 IAM 문제를 잡을 수 있다고 기대하는 경우.** 로컬 실행은 내 자격 증명을 사용합니다. 권한은 배포된 개발 스테이지에서 테스트하십시오.
- **별칭마다 권한을 주는 것을 잊는 경우.** 스테이지 변수가 API Gateway가 호출할 수 없을 수도 있는 별칭을 가리키면, API Gateway는 500 오류("invalid permissions")를 반환합니다.
- **게시된 버전을 편집하는 경우.** 버전은 불변입니다. `$LATEST`를 바꾼 뒤 새 버전을 게시하십시오.
- **개발 환경에서 운영 데이터를 쓰는 경우.** 합성 데이터를 쓰고, 스테이지마다 리소스를 분리하십시오.
- **API를 다시 배포했지만 스테이지는 갱신하지 않는 경우.** REST API 변경은 스테이지에 새 배포를 만들어야 적용됩니다.
:::

:::exam-lens 불변 Lambda 버전과 가변 별칭 구분하기
- 함수에는 `sam local invoke`, API에는 `sam local start-api`처럼 로컬 테스트용 SAM CLI 명령을 고르고, 이벤트를 만드는 방법을 알아 두십시오.
- Lambda 버전과 별칭의 차이를 설명하고, 환경과 롤백에는 별칭을 사용하십시오.
- API Gateway 스테이지와 스테이지 변수를 사용해 각 스테이지를 Lambda 별칭으로 연결하십시오.
- 모의 객체를 언제 쓰는지(단위 테스트, API 모의 통합)와 배포된 테스트 환경이 언제 필요한지 아십시오.
- 가중치 별칭이 새 버전을 일부 트래픽으로 테스트하는 방법임을 알아보십시오.

핵심 요약:

- 계층별로 테스트하십시오. 모의 객체를 쓰는 단위 테스트, SAM CLI로 하는 로컬 실행, 그다음 배포된 개발과 테스트 스테이지입니다.
- `sam local invoke`, `generate-event`, `start-api`, `start-lambda`가 로컬 테스트를 다룹니다.
- Lambda 버전은 불변 스냅샷이고, 별칭은 하나 또는 둘 이상의 버전을 가리키는 이동 가능하고 권한이 제한된 포인터입니다.
- API Gateway 스테이지는 배포를 가리키며, 스테이지 변수는 하나의 API가 스테이지마다 다른 별칭을 호출하게 합니다.
- 승격과 롤백은 재빌드가 아니라 별칭과 스테이지 갱신입니다.
:::
