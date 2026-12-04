---
id: saa-l-1.2b
exam: saa-c03
lang: ko
title: "엣지에서 애플리케이션 보호: WAF, Shield, CloudFront, Cognito 및 API 보안"
summary: "AWS WAF, AWS Shield, CloudFront, Amazon Cognito 및 API Gateway 권한 부여자를 사용하여 DDoS 및 웹 공격으로부터 퍼블릭 애플리케이션을 방어하고 사용자 액세스를 제어합니다."
---

## 시나리오

한 온라인 티켓 판매 업체가 인기 콘서트 티켓 판매를 시작합니다. 지난 판매 당시 봇이 로그인 페이지에 대량의 요청을 보냈고, 검색 엔드포인트에는 SQL 인젝션 시도가 들어왔으며, 볼류메트릭 공격으로 사이트가 잠시 느려졌습니다. 또한 모바일 앱이 자체 데이터베이스에 사용자 비밀번호를 저장하고 있어 보안 팀이 이를 중단하려 합니다. 애플리케이션 엣지를 보호하고 사용자 로그인을 관리형 서비스로 이전해야 합니다.

## 알아야 할 핵심 내용

### AWS 외부의 위협 벡터

시험 안내서에는 DDoS와 SQL 인젝션 같은 위협이 언급됩니다. 이러한 위협은 OSI 모델의 계층에 매핑되며, AWS는 각 계층에 맞는 서비스를 제공합니다.

| 위협 | 계층 | 일반적인 방어 수단 |
|---|---|---|
| SYN 플러드, UDP 리플렉션, 볼류메트릭 DDoS | 3계층 및 4계층 | AWS Shield, CloudFront, Route 53, Global Accelerator |
| HTTP 플러드, 봇 트래픽 | 7계층 | AWS WAF 속도 기반 규칙, Bot Control, CloudFront |
| SQL 인젝션, 크로스 사이트 스크립팅 | 7계층 | AWS WAF 관리형 규칙 그룹 |
| 크리덴셜 스터핑, 계정 탈취 | 7계층 | WAF 계정 탈취 방지, Cognito, MFA |
| 노출된 오리진 | 네트워크 | 오리진을 CloudFront로 제한, 보안 그룹, 프라이빗 서브넷 |

### AWS Shield

**Shield Standard**는 모든 AWS 고객에게 추가 비용 없이 자동으로 활성화되며 일반적인 네트워크 및 전송 계층(3계층 및 4계층) 공격으로부터 보호합니다. **Shield Advanced**는 유료 구독 서비스로 특정 리소스(CloudFront 배포, Route 53 호스팅 영역, Global Accelerator 액셀러레이터, Elastic Load Balancer, 탄력적 IP 주소)에 대한 보호, 대규모 공격 탐지 및 완화, Shield 대응팀(SRT) 지원, 공격으로 인한 확장 비용 보호, 거의 실시간에 가까운 공격 가시성을 제공합니다. 시험에서는 "기본 보호 포함"에 대해 Shield Standard가 기본 정답이며, 문제에서 대응팀, 비용 보호 또는 고급 공격 진단을 언급하면 Shield Advanced가 정답입니다.

### AWS WAF

AWS WAF는 HTTP 및 HTTPS 요청을 검사하는 웹 애플리케이션 방화벽입니다. CloudFront 배포, Application Load Balancer, API Gateway REST API, AppSync API, Cognito 사용자 풀 또는 App Runner 서비스 등 지원되는 리소스에 **웹 ACL**을 연결합니다. 웹 ACL은 Allow, Block, Count 또는 CAPTCHA/Challenge 작업을 가진 규칙과 규칙 그룹을 포함합니다. 규칙 유형은 다음과 같습니다.

- **관리형 규칙 그룹**: AWS(핵심 규칙 세트, SQL 데이터베이스, 알려진 잘못된 입력, IP 평판) 또는 마켓플레이스 판매자가 제공합니다. SQL 인젝션과 크로스 사이트 스크립팅을 빠르게 차단하는 방법입니다.
- **속도 기반 규칙**: 지정된 시간 창 내에 IP(또는 다른 집계 키)에서 들어오는 요청 수를 세어 임계값을 초과하면 차단합니다. 단순한 HTTP 플러드와 무차별 대입 공격을 막습니다.
- **사용자 지정 규칙**: IP 세트, 지리적 위치, 헤더, 본문, 쿼리 문자열 및 정규 표현식을 기준으로 일치 여부를 검사합니다.

WAF는 ALB, API Gateway 등에서는 리전 단위로 동작하고 CloudFront를 보호할 때는 글로벌로 동작합니다. 새 규칙은 Count 모드로 시작해 로그를 확인한 후 Block 모드로 전환합니다.

### 보안 계층으로서의 CloudFront

Amazon CloudFront를 통해 트래픽을 제공하면 오리진을 숨기고 엣지에서 볼류메트릭 공격을 흡수할 수 있습니다. 뷰어와 CloudFront 간, 그리고 CloudFront와 오리진 간에 HTTPS를 사용합니다. S3 오리진의 경우 **오리진 액세스 제어(OAC)**를 사용하여 버킷이 해당 배포의 요청만 수락하고 버킷 자체는 프라이빗 상태로 유지되도록 합니다. ALB 같은 사용자 지정 오리진의 경우 오리진이 확인하는 비밀 헤더를 추가하거나 ALB 보안 그룹을 CloudFront 관리형 접두사 목록으로 제한합니다. 서명된 URL과 서명된 쿠키는 유료 또는 비공개 콘텐츠에 대한 액세스를 제한합니다. 지리적 제한은 국가별로 차단하거나 허용합니다.

### Amazon Cognito

Cognito는 애플리케이션 고객의 로그인을 관리합니다. 두 가지 구성 요소가 있습니다.

- **사용자 풀(User pools)**은 사용자 디렉터리입니다. 가입, 로그인, 비밀번호 정책, MFA, 계정 복구, 소셜 및 SAML 또는 OIDC 페더레이션을 처리하고 JSON 웹 토큰(ID, 액세스, 새로 고침 토큰)을 발급합니다.
- **자격 증명 풀(Identity pools)**은 사용자 풀, 소셜 공급자 또는 다른 자격 증명 공급자의 토큰을 임시 AWS 자격 증명으로 교환하여 모바일 앱이 제한된 권한으로 S3나 DynamoDB를 직접 호출할 수 있게 합니다. 자격 증명 풀은 제한된 역할을 가진 비인증 게스트도 지원합니다.

API Gateway REST API는 코드 없이 사용자 풀 토큰을 검증하는 **Cognito 권한 부여자**를 사용할 수 있습니다. **Lambda 권한 부여자**는 다른 시스템의 토큰에 대해 사용자 지정 로직을 실행합니다. IAM 권한 부여(SigV4)는 서비스 간 호출에 적합합니다. API 키와 사용량 계획은 사용량 측정 및 조절(throttling) 용도이며 인증 메커니즘이 아닙니다.

### 애플리케이션을 위한 기타 보호 기능

**AWS Firewall Manager**를 사용하여 조직 내 여러 계정에 WAF, Shield Advanced 및 보안 그룹 정책을 배포할 수 있습니다. **AWS Network Firewall**은 VPC 내부에서 상태 저장 검사 및 도메인 필터링을 추가합니다. **ACM**은 TLS 인증서를 제공합니다. **Amazon Route 53**은 DNS 계층 공격에 복원력이 있으며 보호된 엔드포인트를 위한 별칭(alias) 레코드를 지원합니다.

## 실무 작동 방식

티켓팅 사이트 보안을 강화하는 단계는 다음과 같습니다.

1. ALB 앞에 CloudFront 배포를 배치합니다. DNS(별칭 레코드)가 배포를 가리키도록 설정합니다.
2. ALB가 CloudFront에서만 접근 가능하도록 만듭니다. ALB 보안 그룹에서 CloudFront 관리형 접두사 목록을 허용하고 사용자 지정 헤더 확인을 추가합니다.
3. AWS 관리형 핵심 규칙 세트, SQL 데이터베이스 규칙 그룹 및 IP 평판 목록이 포함된 글로벌 웹 ACL을 생성하여 배포에 연결합니다.
4. `/login` 경로에서 5분 동안 IP당 요청을 500회로 제한하는 속도 기반 규칙을 추가합니다. 먼저 Count를 사용하고 샘플 요청을 검토합니다.
5. Amazon Data Firehose 또는 S3로 WAF 로깅을 활성화하고 차단된 요청을 검토합니다.
6. 로그인을 MFA가 활성화된 Cognito 사용자 풀로 이전합니다. API Gateway 경로에 Cognito 권한 부여자를 추가합니다.
7. 비즈니스에 대응팀과 비용 보호가 필요한 경우 중요 리소스를 Shield Advanced에 구독합니다.

WAFv2 JSON 형식의 속도 기반 규칙 일부:

```json
{
  "Name": "LoginRateLimit",
  "Priority": 1,
  "Action": { "Block": {} },
  "Statement": {
    "RateBasedStatement": {
      "Limit": 500,
      "AggregateKeyType": "IP",
      "ScopeDownStatement": {
        "ByteMatchStatement": {
          "SearchString": "/login",
          "FieldToMatch": { "UriPath": {} },
          "TextTransformations": [{ "Priority": 0, "Type": "NONE" }],
          "PositionalConstraint": "STARTS_WITH"
        }
      }
    }
  },
  "VisibilityConfig": { "SampledRequestsEnabled": true, "CloudWatchMetricsEnabled": true, "MetricName": "LoginRateLimit" }
}
```

## 흔한 실수

- **보안 그룹이 SQL 인젝션을 막아줄 것으로 기대.** 보안 그룹은 3계층과 4계층에서 작동합니다. 애플리케이션 페이로드에는 WAF를 사용합니다.
- **오리진을 퍼블릭으로 방치.** 공격자가 ALB나 버킷 주소를 찾으면 CloudFront와 WAF를 우회할 수 있습니다. 오리진을 잠급니다.
- **테스트 전에 차단.** 새 규칙을 Block 모드로 바로 적용하면 정상 사용자까지 차단할 수 있습니다. 먼저 Count로 실행합니다.
- **사용자 풀과 자격 증명 풀 혼동.** 사용자 풀은 인증을 담당합니다. 자격 증명 풀은 AWS 자격 증명으로 권한을 부여합니다.
- **API 키를 보안 수단으로 취급.** API 키는 사용량 조절을 위해 클라이언트를 식별할 뿐입니다. 액세스 제어에는 권한 부여자를 사용합니다.
- **웹 ACL 리전 규칙 간과.** CloudFront용 웹 ACL은 글로벌 범위에서 생성하고, ALB용 ACL은 ALB와 동일한 리전에서 생성합니다.

## 시험 핵심 포인트

- 위협(DDoS, 인젝션, 봇)을 Shield, WAF, CloudFront 또는 속도 제한과 연결합니다.
- Shield Standard와 Shield Advanced를 구분합니다.
- 로그인에는 Cognito 사용자 풀을, 임시 AWS 자격 증명에는 자격 증명 풀을 선택합니다.
- 사용자, 사용자 지정 토큰 및 서비스에 맞는 API 권한 부여 방식을 선택합니다.
- 엣지를 우회할 수 없도록 OAC 또는 접두사 목록으로 오리진을 보호합니다.

## 요약

- Shield Standard는 자동 적용됩니다. Shield Advanced는 대응팀, 비용 보호 및 더욱 풍부한 탐지를 추가합니다.
- WAF는 웹 ACL의 관리형 규칙, 속도 기반 규칙 및 사용자 지정 규칙으로 7계층을 필터링합니다.
- CloudFront는 트래픽을 흡수하고 오리진을 숨기며, OAC는 S3를 프라이빗하게 유지합니다.
- Cognito 사용자 풀은 고객 로그인을 처리합니다. 자격 증명 풀은 임시 AWS 자격 증명을 제공합니다.
- API Gateway는 Cognito, Lambda 및 IAM 권한 부여자를 제공합니다.
- Firewall Manager는 조직 전체에 보호 정책을 적용합니다.
