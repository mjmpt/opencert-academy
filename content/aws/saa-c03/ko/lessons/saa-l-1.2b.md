---
id: saa-l-1.2b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.2]
lang: ko
title: "엣지에서 애플리케이션 보호: AWS WAF, Shield, CloudFront 및 API 권한 부여"
summary: "엣지 제어를 선택하고 단계적 AWS WAF 롤아웃을 검증하며 애플리케이션 권한 부여를 호출자 권한과 연결해 유지합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/web-acl-testing.html
    title: "Testing and tuning AWS WAF protections"
    checked: 2026-12-23
    expect: ["count mode", "web acl"]
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-rule-statement-type-rate-based.html
    title: "Using rate-based rule statements in AWS WAF"
    checked: 2026-12-23
    expect: ["evaluation window", "aggregate"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wafv2/get-web-acl.html
    title: "AWS CLI reference: wafv2 get-web-acl"
    checked: 2026-12-23
    expect: ["cloudfront", "us-east-1", "webacl"]
  - url: https://aws.amazon.com/shield/faqs/
    title: "AWS Shield frequently asked questions"
    checked: 2026-12-23
    expect: ["shield standard", "shield advanced"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-jwt-authorizer.html
    title: "Control access to HTTP APIs with JWT authorizers"
    checked: 2026-12-23
    expect: ["issuer", "audience", "scope"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/restrict-access-to-load-balancer.html
    title: "Restrict access to an Application Load Balancer"
    checked: 2026-12-23
    expect: ["cloudfront", "origin"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 결제 보호 변경이 정상 고객을 차단합니다
한 티켓 판매 회사가 다음 판매 전에 AWS WAF 규칙 그룹을 추가합니다. 스테이징 테스트에서 정상 결제 요청이 탐지되었습니다. 공개 CloudFront 진입점은 계속 유효한 요청을 라우팅해야 하며, 비공개 주문 세부 정보는 올바르게 로그인한 고객만 접근할 수 있어야 합니다. 변경 티켓에는 필터, 오리진 경로, 고객 권한 부여에 대한 증적이 각각 별도로 필요합니다.
:::

## 어떤 제어가 어떤 요청을 처리할지 결정하십시오

| 요구 사항 | 서비스 또는 제어 | 검증 |
|---|---|---|
| HTTP 요청을 검사하고 정책 적용 | AWS WAF 보호 팩(web ACL이라고도 함) | 관찰된 규칙, 범위, 우선 순위, 작업 및 의도한 연결 리소스 |
| 분산 서비스 거부 이벤트 유형 완화 | AWS Shield | 보호 대상 엔드포인트 범위 및 선택한 Advanced 보호 범위 |
| 재사용 가능한 콘텐츠 캐싱 및 오리진 요청 라우팅 | CloudFront | 동작, 오리진 액세스 제한 및 클라이언트 응답 |
| 사용자 인증 및 애플리케이션 토큰 발급 | Amazon Cognito user pool 또는 호환 자격 증명 공급자 | 로그인, 발급자, 대상 및 의도한 토큰 범위 |
| 특정 주문에 대한 호출자 권한 강제 | API Gateway 권한 부여자 및 애플리케이션 권한 부여 | 보호된 작업에 대한 긍정 및 부정 테스트 |

AWS WAF는 연결된 지원 리소스로 전송된 웹 요청을 평가합니다. 보호 팩에는 AWS Managed Rules, 사용자 지정 규칙 및 속도 기반 규칙을 포함할 수 있습니다. 규칙 우선 순위와 작업이 결과에 영향을 줍니다. 팀이 CloudFront 배포와 별도의 리전 엔드포인트를 모두 운영한다면 어떤 리소스가 의도한 보호 팩에 연결되어 있는지 확인하십시오. 실제 요청 경로를 테스트하십시오. CloudFront 오리진 액세스 제한과 엣지 WAF 규칙은 서로 다른 제어입니다. 의도한 연결 경로를 허용하도록 오리진을 구성하고 롤아웃의 일부로 검증하십시오. ALB 오리진의 경우 클라이언트가 항상 CloudFront 주소를 사용한다고 가정하지 말고 아키텍처에 적합한 AWS 문서 기반 오리진 제한을 사용하십시오.

AWS Shield Standard는 지원되는 AWS 서비스에 자동 기준선 보호를 제공합니다. AWS Shield Advanced는 적절히 구성된 경우 대상 리소스에 대한 추가 DDoS 보호 요구 사항을 충족합니다. 특정 보호나 대응 기능에 의존하기 전에 서비스 조건과 실제 보호 자산을 확인하십시오. 분산 볼륨 이벤트와 잘못 구성된 API 권한 부여 규칙은 서로 다른 증적과 소유자가 필요합니다.

## 단계적으로 필터링을 도입하십시오

결제, 로그인, 카탈로그 검색 및 예상 파트너 요청을 대표하는 일반적이고 유효한 스테이징 트래픽으로 시작하십시오. [AWS WAF 테스트 지침](https://docs.aws.amazon.com/waf/latest/developerguide/web-acl-testing.html)을 검토하고 새 규칙을 적용하기 전에 count 모드에서 검사하십시오. 스테이징 동작을 이해한 뒤에는 AWS가 권장하는 운영 롤아웃 검토도 포함하십시오. count 모드는 해당 규칙의 차단 작업 없이 일치 항목을 보여 줍니다. 다른 종료 규칙은 여전히 요청을 결정할 수 있습니다. 차단 작업을 활성화하기 전에 일치 수, 상태 코드, 지연 시간 및 변경의 정확한 영향을 검토하십시오.

속도 기반 규칙은 구성된 기준, 평가 창, 요청 한도 및 작업에 따라 요청을 집계합니다. 집계가 사이트에 무엇을 의미하는지 결정하십시오. 예를 들어 많은 실제 고객이 기업 인터넷 주소를 공유할 수 있으므로 개별 브라우저 테스트에서는 적절해 보이는 주소 기반 임계값이 기업 고객에게 영향을 줄 수 있습니다. 승인된 샘플에서 일반적인 구매 창 요청 수를 집계하고 제안된 임계값을 넘는지 검토하십시오. 배포 요구 사항을 충족하는 보호 조합을 선택하고 이유를 기록하십시오.

마지막 승인된 규칙 집합으로 제어된 롤백을 유지하고 롤백 후에도 적용되어야 할 기존 규칙을 확인하십시오. 예상 상태 코드만 확인하는 테스트는 오리진이 반환한 리디렉션이나 실패를 놓칠 수 있습니다. 응답이 엣지 제어, API 권한 부여자 또는 비즈니스 서비스 중 어디에서 왔는지 기록하십시오. 고객에게 보이는 결과와 일치하는 관측성 신호를 비교하십시오.

## 문서화된 AWS CLI로 단계별 구성을 점검하십시오

[AWS CLI get-web-acl 참조](https://docs.aws.amazon.com/cli/latest/reference/wafv2/get-web-acl.html)는 이름, ID, 범위 및 리전을 사용해 WAF 보호 팩을 찾습니다. CloudFront 범위 팩에는 CLI 호출에 `CLOUDFRONT`와 `us-east-1`을 사용하십시오. 리전 연결에는 해당 리전과 `REGIONAL`을 사용하십시오. 이 읽기 전용 버전은 기존 학습 팩이 있다고 가정합니다. 샘플 이름과 ID를 교체하십시오.

```bash
aws wafv2 get-web-acl --scope CLOUDFRONT --region us-east-1 \
  --name checkout-training --id 11111111-2222-4333-8444-555555555555 \
  --query 'WebACL.{Name:Name,DefaultAction:DefaultAction,Rules:Rules[].{Name:Name,Priority:Priority,Action:Action,Override:OverrideAction}}' \
  --output json
```

대상 규칙이 count 작업을 사용하는지 적용 작업을 사용하는지 기록하십시오. 관리형 규칙 그룹을 점검할 때는 전체 구성에서 그룹 재정의와 개별 규칙 작업 재정의를 모두 확인하십시오. 위 출력은 그룹 수준 설정을 보여 줍니다. 어떤 배포 또는 리전 리소스가 점검한 팩을 사용하는지 확인하십시오. 팩은 올바르지만 대상 연결이 다른 팩을 가리키면 테스트된 경로에서 의도한 롤아웃 단계가 활성화되지 않은 것입니다. 변경 비교 시에는 WAF 지표와 보호 대상 서비스의 일치하는 타임스탬프를 사용하십시오.

## 요청 필터링과 별도로 고객에게 권한을 부여하십시오

API Gateway HTTP API에서는 JWT 권한 부여자가 자격 증명 공급자의 발급자, 대상 및 관련 토큰 클레임을 검사할 수 있습니다. 해당되는 경우 보호된 경로에 필요한 권한 부여 범위를 구성하십시오. 주문 세부 정보 API에서는 올바르게 인증된 고객이라도 자신의 주문만 조회할 수 있습니다. 애플리케이션이 이러한 리소스별 소유권 결정을 강제해야 합니다. 유효한 고객이 자신의 합성 주문을 조회하는 경우, 로그인한 테스트 고객이 자신의 것이 아닌 주문을 요청하는 경우, 필수 인증이 없는 요청을 모두 테스트하십시오. 토큰이나 민감한 주문 데이터를 기록하지 않고 테스트 결과를 저장하십시오.

결제, 카탈로그 및 보호된 계정 동작을 명시적으로 유지하십시오. 적절한 곳에 버전이 지정된 공개 자산을 캐싱하고 고객별 데이터를 공유하지 않도록 프라이빗 응답을 구성하십시오. 캐시 동작과 오리진 요청 옵션이 개입할 때도 예상 권한 부여 상태가 애플리케이션에 도달하는지 테스트하십시오. 긍정 테스트는 업데이트된 제어 하에서의 실제 합성 구매 및 계정 조회입니다. 부정 테스트는 범위 밖 테스트 자격 증명이 데이터를 볼 수 없다는 확인입니다. 차단 규칙 활성화 전과 다음 구성 조정 후 모두 제어된 릴리스 연습에서 실행하십시오.

:::exam-lens 요청된 결정을 내리는 제어를 선택하십시오
WAF는 웹 요청을 필터링하고, Shield는 DDoS 보호를 처리하며, CloudFront는 엣지와 오리진 경로를 제공합니다. 토큰 권한 부여자는 API 경로 접근을 검사하고, 애플리케이션은 인증된 고객이 어떤 레코드에 접근할 수 있는지 여전히 결정합니다.
:::

## 승격 임계값과 롤백 트리거를 선택하십시오

새 WAF 규칙을 도입하기 전에 경로별 허용 요청, 응답 상태 및 WAF 일치 수를 캡처하십시오. 관찰과 적용에 동일한 리전 또는 CloudFront 범위를 유지하십시오. 혼잡한 구간과 한산한 구간 각각에서 일치 항목을 검토하십시오. 브라우저 결제 요청과 승인된 클라이언트를 사용하는 서비스 간 요청을 모두 포함하십시오. 전체 요청 오류율이 그대로여도 주문 확인 경로의 오탐은 심각한 비즈니스 인시던트가 될 수 있습니다.

변경 소유자에게 짧은 체크리스트를 전달하십시오. 규칙 이름과 우선 순위를 확인하고, 민감 데이터 처리를 준수해 샘플 요청을 검토하며, 릴리스 시간을 기록하고, 검토된 count 동작으로 되돌릴 수 있는 담당자를 지정하십시오. 승격 후에는 WAF 카운트를 엣지 응답 및 애플리케이션 로그와 비교하십시오. 유효한 요청이 실패하기 시작하면 먼저 어느 계층이 거부했는지 식별하십시오. 학습 환경에서 재현한 뒤 좁은 규칙 범위를 조정하고, 허용 요청 테스트를 다시 수행한 다음 재승격하십시오.
