---
id: saa-l-1.3b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.3]
lang: ko
title: "전송 중 데이터 암호화: TLS, ACM, 키 교체 및 보안 암호"
summary: "TLS와 AWS Certificate Manager로 전송 중 데이터를 보호하고, HTTPS를 강제하며, 인증서 갱신과 보안 암호 교체를 관리합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/acm/latest/userguide/acm-overview.html
    title: "What is AWS Certificate Manager?"
    checked: 2026-12-23
    expect: ["certificate"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/rotate-keys.html
    title: "Rotate AWS KMS keys"
    checked: 2026-12-23
    expect: ["rotat"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
    title: "What is AWS Secrets Manager?"
    checked: 2026-12-23
    expect: ["secrets manager", "rotation"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/access-control-block-public-access.html
    title: "Blocking public access to your Amazon S3 storage"
    checked: 2026-12-23
    expect: ["block public access"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/acm/describe-certificate.html
    title: "Describe an ACM certificate with AWS CLI"
    checked: 2026-12-23
    expect: ["describe-certificate", "renewaleligibility"]
  - url: https://docs.aws.amazon.com/acm/latest/userguide/managed-renewal.html
    title: "Managed certificate renewal in AWS Certificate Manager"
    checked: 2026-12-23
    expect: ["managed renewal", "imported"]
  - url: https://docs.aws.amazon.com/acm/latest/userguide/export-public-certificate.html
    title: "Export an AWS Certificate Manager public certificate"
    checked: 2026-12-23
    expect: ["public certificate", "export"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/cnames-and-https-requirements.html
    title: "TLS certificate requirements for CloudFront"
    checked: 2026-12-23
    expect: ["us-east-1", "certificate"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## 시나리오

한 SaaS 공급업체가 Application Load Balancer와 CloudFront를 통해 HTTPS로 고객에게 서비스를 제공합니다. 지난 분기에 개발자가 수동으로 업로드한 인증서가 만료되어 로그인 페이지가 3시간 동안 중단되었습니다. 애플리케이션은 또한 암호화되지 않은 연결로 RDS 데이터베이스와 통신하며, 데이터베이스 비밀번호는 출시 이후 변경된 적이 없습니다. 팀은 자동 갱신 인증서, 모든 홉에서의 암호화 및 자동 교체되는 보안 암호를 원합니다.

## 알아야 할 내용

### 전송 중 데이터 암호화

전송 중 데이터는 사용자와 엣지 사이, 계층 사이, 온프레미스 사이트와 AWS 사이에서 네트워크를 통과합니다. TLS(Transport Layer Security)는 기밀성, 무결성 및 서버 인증을 제공합니다. 다음 네 경로에서 암호화를 계획하십시오.

1. **클라이언트에서 엣지**: CloudFront, ALB, NLB(TLS 리스너) 또는 API Gateway의 HTTPS.
2. **엣지에서 오리진**: CloudFront에서 ALB 또는 S3로 HTTPS 사용. 오리진 프로토콜 정책을 HTTPS 전용으로 설정.
3. **계층 간**: 애플리케이션과 데이터베이스 간 TLS, SQS 또는 S3로의 HTTPS 엔드포인트.
4. **하이브리드 링크**: Site-to-Site VPN(IPsec)은 트래픽을 암호화합니다. Direct Connect는 프라이빗하지만 기본적으로 암호화되지 않으므로 그 위에 VPN을 추가하거나 지원되는 전용 연결에서 MACsec을 사용하십시오.

### AWS Certificate Manager

ACM은 AWS 서비스와 함께 사용할 X.509 인증서를 프로비저닝, 저장 및 갱신합니다. 인증서 옵션에는 다음 선택지가 있습니다.

| 종류 | 출처 | 갱신 | 사용 가능 위치 |
|---|---|---|---|
| ACM 발급 퍼블릭 인증서 | Amazon 신뢰 CA | 적격 DNS 검증 인증서는 자동 갱신 | CloudFront, ALB, NLB, API Gateway, App Runner 및 기타 통합 서비스 |
| 가져온 인증서 | 자체 CA 또는 공급업체 | 직접 갱신 후 다시 가져오기 | 동일한 서비스이지만 수동 갱신 |
| 프라이빗 인증서(AWS Private CA) | 자체 프라이빗 CA 계층 | ACM 발급 프라이빗 인증서는 관리형 갱신 | 내부 워크로드, 디바이스, 서비스 메시 |

ACM 퍼블릭 인증서는 통합 서비스에 대해 무료입니다. 고객 관리형 인프라에 설치해야 하는 경우 요청 시 유료 내보내기 가능 퍼블릭 인증서 옵션을 선택하십시오. ACM은 적격 DNS 검증 내보내기 가능 인증서를 갱신할 수 있습니다. 갱신된 인증서를 서버에 설치하는 작업은 여전히 배포 파이프라인이 수행해야 합니다. 가져온 인증서는 별도의 갱신 및 다시 가져오기 절차가 필요합니다. Route 53의 CNAME 레코드를 사용한 **DNS 검증**은 사람 개입 없이 ACM이 갱신할 수 있어 권장됩니다. CloudFront용 인증서는 US East (N. Virginia)에서 요청해야 합니다. 리전 ALB용 인증서는 로드 밸런서와 같은 리전에 있어야 합니다.

### 암호화 강제

- **S3**: `"Condition": {"Bool": {"aws:SecureTransport": "false"}}`와 명시적 거부가 있는 버킷 정책으로 평문 HTTP를 차단합니다.
- **CloudFront**: 뷰어 프로토콜 정책 "Redirect HTTP to HTTPS" 또는 "HTTPS only".
- **ALB**: 포트 80의 HTTP 리스너가 443으로 리디렉션하도록 하고 오래된 TLS 버전을 비활성화하는 보안 정책을 사용합니다.
- **RDS**: SSL을 요구하는 파라미터(PostgreSQL은 `rds.force_ssl`, MySQL은 `require_secure_transport`)를 설정하고 클라이언트가 서버를 검증할 수 있도록 리전 CA 번들을 다운로드합니다.
- **API Gateway** 및 Lambda 함수 URL은 HTTPS만 허용합니다.

### 키 및 인증서 교체

KMS 고객 관리형 키는 자동 교체를 통해 일정에 따라 새 키 자료를 생성합니다(기본값은 매년, 90일에서 2,560일 사이 선택 가능). 키 ID와 ARN은 동일하게 유지되며 이전 자료는 오래된 데이터 복호화를 위해 계속 유지됩니다. 자동 교체는 KMS 생성 자료를 가진 대칭 키에 적용됩니다. 비대칭 키는 새 키를 만들고 호출자나 별칭을 업데이트하는 수동 교체를 수행합니다. 가져온 자료가 있는 적격 대칭 키는 새 자료를 가져온 뒤 온디맨드 교체를 지원합니다. AWS 관리형 키는 매년 자동 교체되며 AWS 소유 키는 AWS 일정에 따라 교체됩니다.

### 보안 암호: Secrets Manager 및 Parameter Store

비밀번호와 API 키는 코드, AMI 또는 환경 파일에 두어서는 안 됩니다. **AWS Secrets Manager**는 KMS로 암호화해 보안 암호를 저장하고, IAM 및 리소스 정책으로 액세스를 제어하며, 리전 간에 복제하고, 지원되는 관리형 교체 또는 Lambda 함수로 일정에 따라 교체합니다. Amazon RDS, Aurora, Redshift 및 DocumentDB용 기본 교체 템플릿을 제공합니다. **Systems Manager Parameter Store**는 구성과 보안 암호를 String, StringList 또는 SecureString(KMS)으로 저장하고 무료 표준 티어를 제공하지만 기본 교체 기능은 없습니다. 교체와 교차 리전 복제가 중요하면 Secrets Manager를, 저렴한 비용의 단순 구성에는 Parameter Store를 선택하십시오.

## 실제 작동 방식

SaaS 공급업체 해결 방안:

1. DNS 검증을 사용해 ACM에서 `app.example.com`용 퍼블릭 인증서를 요청합니다. 검증 레코드가 영구적으로 유지되도록 Route 53에서 "Create records in Route 53"을 선택합니다.
2. 인증서를 ALB HTTPS 리스너에 연결합니다(CloudFront에는 `us-east-1`의 두 번째 인증서를 연결).
3. CloudFront 뷰어 정책을 HTTPS 리디렉션으로, 오리진 정책을 HTTPS 전용으로 설정합니다.
4. RDS 파라미터 그룹에서 SSL 강제를 켜고 서버 인증서를 검증하도록 애플리케이션 연결 문자열을 업데이트합니다.
5. 데이터베이스 비밀번호를 Secrets Manager로 옮깁니다. RDS 템플릿으로 30일마다 교체를 활성화하고 자격 증명이 바뀔 때 애플리케이션이 보안 암호를 새로 고치도록 합니다.
6. 가져온 인증서를 위해 ACM `DaysToExpiry` 지표를 사용하는 CloudWatch 경보를 추가합니다. 변경 창을 닫기 전에 후속 조치 소유자를 지정합니다.

AWS CLI `describe-certificate` 예제에서 조정되었습니다. 학습 계정의 인증서 ARN으로 교체하고 해당 ARN에 `acm:DescribeCertificate` 권한이 있는 읽기 전용 역할을 사용하십시오. 쿼리는 인증서 메타데이터만 출력합니다.

```bash
aws acm describe-certificate \
  --region us-east-1 \
  --certificate-arn arn:aws:acm:us-east-1:111122223333:certificate/11111111-2222-4333-8444-555555555555 \
  --query 'Certificate.{Domain:DomainName,Type:Type,Status:Status,Expires:NotAfter,Renewal:RenewalEligibility}' \
  --output json
```

만료일을 기록하고 인증서 ARN을 실제로 CloudFront 배포에 연결된 ARN과 비교하십시오. 오리진 리스너는 해당 리전에서 별도로 점검하십시오. 다른 발급자의 퍼블릭 인증서는 ACM에서 `ISSUED`로 표시되더라도 ACM 관리형 갱신 대상이 아닐 수 있습니다. 두 경우 모두 인증서 인벤토리와 만료 임박 알림이 유용합니다.

학습 리허설에서 공개 뷰어 점검은 통과하지만 서비스-데이터베이스 프로브가 서버 이름을 확인할 수 없다고 보고할 수 있습니다. 기존 리스너를 유지하고 올바른 RDS 엔드포인트와 신뢰 번들로 데이터베이스 클라이언트를 조정하십시오. 그런 다음 전체 애플리케이션 플릿에 필수 TLS를 활성화하기 전에 앱 서브넷에서 프로브를 다시 실행하십시오.

## 흔한 실수

- **인증서를 수동으로 업로드.** 만료됩니다. DNS 검증이 있는 ACM 퍼블릭 인증서를 사용하십시오.
- **잘못된 리전에서 CloudFront 인증서 요청.** US East (N. Virginia)여야 합니다.
- **발급 시 내보내기 옵션 간과.** 자체 관리 서버에는 미리 내보내기 가능 인증서를 선택하거나 ACM 통합 리스너를 사용하십시오.
- **Direct Connect가 암호화된다고 가정.** 프라이빗할 뿐 암호화되지 않았습니다.
- **데이터베이스 비밀번호 하드코딩.** 재배포 없이 교체할 수 없습니다. Secrets Manager를 사용하십시오.
- **교체 후 클라이언트 갱신 누락.** 애플리케이션은 보안 암호를 영구 캐싱하지 말고 다시 가져와야 합니다.

## 시험 핵심

- 관리형 인증서에 ACM을 선택하고 CloudFront 리전 규칙을 숙지하십시오.
- 엣지, S3 정책 및 데이터베이스 연결에서 HTTPS를 강제하십시오.
- 하이브리드 링크에 암호화를 추가하십시오(Direct Connect 위 VPN).
- 자동 교체는 Secrets Manager, 단순 구성은 Parameter Store를 선택하십시오.
- 자동 및 수동 KMS 교체를 구분하십시오.

## 요약

- 클라이언트에서 엣지, 엣지에서 오리진, 계층 간, 하이브리드 링크의 모든 홉을 암호화하십시오.
- ACM은 통합 서비스용 인증서를 발급 및 갱신하며 DNS 검증으로 자동 갱신을 유지합니다.
- 리스너 규칙, 뷰어 정책, `aws:SecureTransport` 및 데이터베이스 파라미터로 TLS를 강제하십시오.
- KMS 고객 관리형 키는 자동 교체할 수 있습니다. 비대칭 키는 수동 교체가 필요합니다. 적격 가져오기 대칭 자료는 온디맨드 교체를 지원합니다.
- Secrets Manager는 보안 암호를 교체하고 복제합니다. Parameter Store는 더 가볍고 기본 교체 기능이 없습니다.
- 암호화가 필요하면 Direct Connect에 추가 계층이 필요합니다.
