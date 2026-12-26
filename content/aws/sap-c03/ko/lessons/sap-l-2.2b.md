---
id: sap-l-2.2b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.2
lang: ko
title: '인증서, 시크릿 및 전송 중 암호화: ACM, Secrets Manager 및 TLS'
summary: ACM은 AWS 리소스 수동 인증서 교체를 제거합니다. Secrets Manager는 자격 증명을 교체하고 애플리케이션은 런타임에 가져옵니다. 교체는 클라이언트가 자격 증명을 안정적으로 새로 고칠 때만 동작합니다. 전송 중 암호화는 엣지뿐
  아니라 내부 세그먼트도 커버해야 합니다. Parameter Store는 구성에, Secrets Manager는 교체 자격 증명에 맞습니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/acm/latest/userguide/acm-overview.html
  title: What is AWS Certificate Manager (AWS)
  checked: 2026-12-10
  expect:
  - certificate manager
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
  title: What is AWS Secrets Manager (AWS)
  checked: 2026-12-10
  expect:
  - secrets manager
- url: https://docs.aws.amazon.com/kms/latest/developerguide/overview.html
  title: AWS Key Management Service (AWS)
  checked: 2026-12-10
  expect:
  - aws key management service
  - aws kms
- url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
  title: What is Amazon CloudFront (AWS)
  checked: 2026-12-10
  expect:
  - cloudfront
- url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html
  title: AWS WAF (AWS)
  checked: 2026-12-10
  expect:
  - aws waf
  - firewall manager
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
한 고객 포털이 각 웹 서버에 복사한 인증서 파일로 TLS를 종료합니다. 만료한 인증서가 지난 분기에 중단을 일으켰고, 데이터베이스 비밀번호는 배포 패키지 프로퍼티 파일에 앉으며, 내부 API는 여전히 서비스 사이 HTTP 호출을 허용합니다. 수동 파일 처리를 제거하는 인증서 수명 주기, 시크릿 교체 및 전송 암호화 설계가 필요합니다.
:::

## 알아야 할 핵심 내용

### ACM으로 인증서 관리하기

AWS Certificate Manager는 로드 밸런서와 CloudFront 배포 같은 AWS 리소스용 퍼블릭 TLS 인증서를 프로비저닝하고 관리하며 교체합니다. 도메인 검증은 도메인 제어를 증명하고, 이후 검증이 유지되는 동안 ACM이 자동으로 교체합니다. 프라이빗 인증서는 내부 PKI 요구용 ACM 프라이빗 인증 기관에서 발급할 수 있습니다. 가져온 인증서는 ACM이 충족할 수 없는 사례용 옵션으로 남습니다. 운영 이득은 서버별 인증서 파일 제거입니다. 관리형 인증서를 로드 밸런서 리스너에 한 번 연결하면 전체 플릿을 재배포하지 않고 교체가 일어납니다. 가져온 인증서나 온프레미스 엔드포인트용 비관리 인증서 만료 알람은 모니터링에 여전히 속합니다.

TLS 설계는 인증서 보유를 넘어 확장됩니다. 리스너는 최소 프로토콜 버전과 암호 정책을 선택하고, 적합한 곳에서 HTTP를 HTTPS로 리다이렉트하며, 검사 요구에 따라 로드 밸런서에서 종료하거나 통과시킵니다. WAF와 CloudFront 통합은 로드 밸런서용 같은 리전 ACM 인증서, CloudFront용 us-east-1 인증서와 함께 관리형 엣지 지점에서 TLS 종료를 가정합니다. 하이브리드 설계는 내부 이름도 관리형 수명 주기를 얻도록 온프레미스 서버에 ACM Private CA 발급이 필요할 수 있습니다. 시험 답은 수동 인스턴스 인증서 처리를 규정하지 않고 ACM 관리 교체와 리스너 보안 정책을 짝짓습니다.

인증서와 시크릿 운영은 핵심 서비스보다 가장자리에서 가장 자주 실패합니다. 관리형 ACM 인증서는 도메인 검증이 만족되는 동안에만 자동으로 교체되므로 마이그레이션 중 검증 레코드를 제거하는 DNS 변경은 가져온 인증서와 관리형 인증서 모두를 커버하는 만료 모니터링 없이는 몇 달 뒤 즉시 알람 없이 교체를 깰 수 있습니다. 내부 인증서는 다시 다르게 동작합니다. 프라이빗 CA 발급과 서버 설치는 소유와 인벤토리가 필요한 운영 단계로 남기 때문입니다. 시크릿 교체 가장자리 사례는 이 패턴을 미러링합니다. 데이터베이스 비밀번호를 업데이트하지만 보고 도구 같은 두 번째 소비자는 업데이트할 수 없는 교체 Lambda는 그 도구를 일정에 따라 인증 실패하게 두며 교체 로그를 읽을 때까지 애플리케이션 버그처럼 보입니다. 두 패턴 모두 교체 접근, 교체 실패 및 검색 이상에 대한 대시보드를 갖춘 모니터링 프로덕션 시스템으로 수명 주기 자동화를 취급하고 프로덕션이 사용하는 같은 클라이언트로 스테이징에서 테스트할 것을 주장합니다. 시험은 관리형 서비스 구매만이 아니라 자동화 주변의 모니터링과 테스트 경로를 명시하는 답에 보상합니다.

### 시크릿 관리와 교체

Secrets Manager는 데이터베이스 비밀번호, API 키 및 OAuth 토큰 같은 자격 증명을 KMS 아래 암호화 시크릿 객체로 저장하며 일정에 따라 시크릿을 업데이트하고 기반 자격 증명을 변경하며 새 자격 증명을 테스트하기 위해 Lambda 교체 함수를 실행할 수 있는 교체 정책을 갖습니다. 애플리케이션은 범위 지정 IAM 역할로 런타임에 시크릿을 검색하므로 비밀번호가 배포 패키지, 컨테이너 이미지 및 위키를 떠납니다. Systems Manager Parameter Store는 구성 값과 보안 문자열용 형제 서비스로 교체 자격 증명이 아닌 설정에 맞습니다. 설계 선택은 자격 증명 수명 주기입니다. 서비스 통합을 갖춘 교체 시크릿은 Secrets Manager에 유리하고 계층과 버전 관리를 갖춘 일반 구성은 Parameter Store에 유리할 수 있습니다.

교체 설계는 클라이언트를 포함해야 합니다. 교체 데이터베이스 비밀번호는 모든 소비자가 새 값을 검색하거나 교체 Lambda가 조정 방식으로 클라이언트를 업데이트할 때만 도움이 됩니다. 옛 비밀번호로 풀링한 연결은 애플리케이션이 일정대로 또는 인증 실패 시 자격 증명을 새로 고치지 않으면 교체 후 실패합니다. 시크릿은 애플리케이션 역할별 액세스 정책, CloudTrail 검색 감사, 교체가 완료되는 동안 버전 스테이징 레이블이 필요합니다. CloudFormation 템플릿, 컨테이너 환경 파일 또는 Git 저장소에 프로덕션 비밀번호를 저장하면 스토어 암호화가 아무리 강해도 서비스를 완전히 무력화합니다.

### 종단 속성으로서 전송 중 암호화

전송 중 암호화는 엔드포인트 사이 데이터를 보호합니다. 검증 인증서를 갖춘 TLS는 클라이언트 대 로드 밸런서와 서비스 간 HTTPS를 커버합니다. 티어 사이 내부 호출은 위협 모델이 VPC 내부 네트워크 관찰, 예를 들어 공유 VPC와 검사 우회 우려를 포함하는 곳에서 검증 인증서 HTTPS를 사용해야 합니다. VPC 엔드포인트는 AWS 서비스 트래픽을 AWS 네트워크에 유지하고 PrivateLink는 엔드포인트 정책 제어를 더합니다. Direct Connect와 VPN 경로는 각각 프라이버시 또는 IPsec으로 하이브리드 링크를 보호합니다. 설계는 예를 들어 로드 밸런서 TLS 종료 뒤 백엔드 호출 전처럼 짧게라도 평문이 존재하는 곳을 명시합니다. 준수 검토자가 정확히 그걸 물을 것이기 때문입니다.

실용 패턴은 Application Load Balancer에서 TLS를 종료한 뒤 내부 이름용 발급 인증서로 로드 밸런서에서 대상으로 HTTPS를 사용하거나, 평문 세그먼트가 문서화 수용과 함께 프라이빗 티어 보안 둘레 안에 있도록 대상 그룹을 제한합니다. 데이터 이동에서는 DataSync와 Storage Gateway가 전송을 암호화하고, S3 사전 서명 URL이 객체 액세스를 보호하며, KMS 봉투 암호화가 스토리지를 커버합니다. 모니터링은 가져온 인증서 만료, TLS 핸드셰이크 오류 및 시크릿 검색 이상을 봅니다. 프로페셔널 요점은 계층화입니다. ACM은 인증서 운영 고통을 제거하고, Secrets Manager는 자격 증명 파일을 제거하며, TLS 정책은 전송 암호화를 가정하지 않고 검증 가능하게 만듭니다.

## 실무 작동 방식

포털 인증서를 로드 밸런서 ACM으로 이동하고 데이터베이스 비밀번호를 교체와 함께 Secrets Manager로 이동합니다. 명령 블록은 재무 데이터베이스 사용자용 교체 활성화 시크릿을 만듭니다.

```bash
aws secretsmanager create-secret --name finance/prod/db --description "Finance production database credential" --generate-string IncludeSpace=false,SecretStringTemplate='{"username":"finance_app"}' --region us-east-1
```

1단계: 포털 도메인용 ACM 관리형 인증서를 요청하고 DNS를 통해 도메인 검증을 완료한 뒤 현대 TLS 정책과 HTTP 대 HTTPS 리다이렉트와 함께 인증서를 로드 밸런서 HTTPS 리스너에 연결합니다.

2단계: 데이터베이스 비밀번호를 재무 KMS 키 아래 Secrets Manager로 이동합니다. 애플리케이션 역할에 그 시크릿 전용 secretsmanager:GetSecretValue를 부여하고 배포 패키지에서 프로퍼티 파일 비밀번호를 제거한 뒤 노출한 자격 증명을 교체합니다.

3단계: RDS 통합용 Lambda 함수와 함께 교체를 구성하고 애플리케이션 자격 증명 새로 고침 동작을 테스트하며 교체 실패와 비정상 검색 볼륨에 알람을 겁니다.

4단계: 내부 평문 경로를 닫습니다. 내부 서비스 호출은 검증 내부 인증서 HTTPS로 이동하고 남은 종료 세그먼트를 네트워크 제어와 함께 문서화하므로 전송 암호화 이야기가 완성됩니다.

### 비교

| 필요 | 관리형 패턴 | 피할 것 |
| --- | --- | --- |
| 퍼블릭 TLS 인증서 수명 주기 | 로드 밸런서 리스너 ACM 인증서 | 서버마다 복사한 인증서 파일 |
| 데이터베이스 자격 증명 저장 | 일정 교체 Secrets Manager | 배포 패키지나 코드의 비밀번호 |
| 구성 값 | Systems Manager Parameter Store 보안 문자열 | 일반 구성 덤프로 재사용한 시크릿 |
| 내부 서비스 암호화 | 검증 인증서와 타이트 정책을 갖춘 HTTPS | VPC 내부 평문에 대한 가정된 안전 |
| 하이브리드 링크 보호 | VPN IPsec 또는 프라이빗 Direct Connect 경로 | 평문 인터넷 경로의 민감 트래픽 |

:::predict 중앙 외부 송신 검사 계정에서는 어플라이언스가 정상이라고 보고하지만, 워크로드 서브넷의 라우팅 테이블은 새 트래픽을 NAT 게이트웨이로 직접 보냅니다. 운영자는 어디서 조사를 시작해야 합니까?
워크로드 라우팅 테이블부터 확인하고 대상까지의 실제 경로를 추적하십시오. 어플라이언스가 정상이라고 해서 서브넷이 검사 경로를 이용한다는 뜻은 아닙니다. 라우팅 테이블, 게이트웨이 또는 전송 연결, 반환 경로를 비교한 뒤 승인된 롤백 절차를 갖춘 통제된 경로 수정을 수행하십시오. 반환 트래픽의 대칭성을 확인하고 변경 후 흐름 기록을 살펴보십시오. 문서화된 기능이 필요한 곳에서만 NAT 게이트웨이를 유지하고, 의도한 검사 경계를 우회할 수 없게 하십시오. 증거에는 출발지 서브넷, 대상 분류, 다음 홉, 관측된 경로를 명시해야 팀이 승인된 외부 송신 설계가 적용됨을 입증할 수 있습니다.
:::

:::warning 흔한 실수
- 서버마다 손으로 인증서를 교체하다가 만료 하나가 중단을 일으킵니다.
- 시크릿 스토어를 도입한 뒤에도 배포 패키지에 데이터베이스 비밀번호를 유지합니다.
- 풀링 클라이언트 연결이 새 값을 배우는 방식을 설계하지 않고 시크릿을 교체합니다.
- 엣지에서 TLS를 종료하고 내부 호출이 평문인 채 전체 경로가 암호화됐다고 부릅니다.
- 모든 애플리케이션 역할에 모든 시크릿에 넓은 secretsmanager:GetSecretValue를 부여합니다.
:::

:::exam-lens 시험 핵심 포인트
- 현대 TLS 정책과 함께 로드 밸런서와 배포에 ACM 관리형 인증서를 사용합니다.
- KMS 보호와 테스트한 교체와 함께 Secrets Manager에 자격 증명을 저장합니다.
- IAM 역할로 시크릿 검색을 애플리케이션당 시크릿 하나로 범위 지정합니다.
- 내부 호출을 포함해 모든 세그먼트 전송 중 암호화를 설계합니다.
- 가져온 인증서 만료와 교체 실패를 모니터링합니다.
:::

## 요약

- ACM은 AWS 리소스 수동 인증서 교체를 제거합니다.
- Secrets Manager는 자격 증명을 교체하고 애플리케이션은 런타임에 가져옵니다.
- 교체는 클라이언트가 자격 증명을 안정적으로 새로 고칠 때만 동작합니다.
- 전송 중 암호화는 엣지뿐 아니라 내부 세그먼트도 커버해야 합니다.
- Parameter Store는 구성에, Secrets Manager는 교체 자격 증명에 맞습니다.
