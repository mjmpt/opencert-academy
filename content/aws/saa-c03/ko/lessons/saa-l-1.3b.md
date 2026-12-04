---
id: saa-l-1.3b
exam: saa-c03
lang: ko
title: "전송 중 데이터 암호화: TLS, ACM, 키 교체 및 보안 암호"
summary: "TLS와 AWS Certificate Manager로 전송 중 데이터를 보호하고, HTTPS를 강제하며, 인증서 갱신과 보안 암호 교체를 관리합니다."
---

## 시나리오

한 SaaS 공급업체가 Application Load Balancer와 CloudFront를 통해 HTTPS로 고객에게 서비스를 제공하고 있습니다. 지난 분기에 개발자가 수동으로 업로드한 인증서가 만료되어 로그인 페이지가 3시간 동안 중단되었습니다. 또한 애플리케이션은 암호화되지 않은 연결로 RDS 데이터베이스와 통신하며, 데이터베이스 비밀번호는 시스템 출시 이후 한 번도 변경되지 않았습니다. 팀은 자동으로 갱신되는 인증서, 모든 구간의 암호화, 그리고 자동으로 교체되는 보안 암호를 원합니다.

## 알아야 할 핵심 내용

### 전송 중 암호화

전송 중 데이터는 사용자와 엣지 사이, 계층 사이, 그리고 온프레미스 사이트와 AWS 사이의 네트워크를 통과합니다. TLS(Transport Layer Security)는 기밀성, 무결성 및 서버 인증을 제공합니다. 다음 네 가지 경로에서 암호화를 계획해야 합니다.

1. **클라이언트에서 엣지까지**: CloudFront, ALB, NLB(TLS 리스너) 또는 API Gateway에서의 HTTPS.
2. **엣지에서 오리진까지**: CloudFront에서 ALB 또는 S3로 HTTPS 통신. 오리진 프로토콜 정책을 HTTPS 전용으로 설정합니다.
3. **계층 간**: TLS를 사용한 애플리케이션과 데이터베이스 간 통신, HTTPS 엔드포인트를 통한 애플리케이션과 SQS 또는 S3 간 통신.
4. **하이브리드 연결**: Site-to-Site VPN(IPsec)은 트래픽을 암호화합니다. Direct Connect는 프라이빗하지만 기본적으로 암호화되지 않으므로 그 위에 VPN을 추가하거나 지원되는 전용 연결에서 MACsec을 사용합니다.

### AWS Certificate Manager(ACM)

ACM은 AWS 서비스에서 사용할 X.509 인증서를 프로비저닝, 저장 및 갱신합니다. 다음과 같은 유형이 있습니다.

| 종류 | 출처 | 갱신 | 사용 가능한 위치 |
|---|---|---|---|
| ACM에서 발급한 퍼블릭 인증서 | Amazon 신뢰 CA | DNS 또는 이메일 검증이 유지되는 한 자동 | CloudFront, ALB, NLB, API Gateway, App Runner 및 기타 통합 서비스 |
| 가져온 인증서 | 자체 CA 또는 공급업체 | 직접 갱신 후 다시 가져오기 | 동일한 서비스이지만 갱신은 수동 |
| 프라이빗 인증서(AWS Private CA) | 프라이빗 CA 계층 | ACM에서 발급한 프라이빗 인증서는 관리형 갱신 | 내부 워크로드, 디바이스, 서비스 메시 |

통합 서비스용 ACM 퍼블릭 인증서는 무료입니다. 하지만 EC2 인스턴스에 설치하기 위해 내보낼 수 없다는 제한이 시험에서 중요합니다. 인스턴스 내부 웹 서버에 인증서가 필요하다면 내보낼 수 있는 옵션(제공되는 경우 유료 내보내기 가능 퍼블릭 인증서, 프라이빗 인증서 또는 가져온 인증서)을 사용하거나 대신 로드 밸런서에서 TLS를 종료합니다. Route 53의 CNAME 레코드를 사용하는 **DNS 검증**이 선호되는데, 사람의 개입 없이 ACM이 자동 갱신할 수 있기 때문입니다. CloudFront의 경우 인증서는 미국 동부(버지니아 북부)에서 요청해야 합니다. 리전 ALB의 경우 로드 밸런서와 동일한 리전에 있어야 합니다.

### 암호화 강제 적용

- **S3**: `"Condition": {"Bool": {"aws:SecureTransport": "false"}}` 조건과 명시적 거부가 포함된 버킷 정책으로 일반 HTTP를 차단합니다.
- **CloudFront**: 뷰어 프로토콜 정책을 "Redirect HTTP to HTTPS" 또는 "HTTPS only"로 설정합니다.
- **ALB**: 포트 80의 HTTP 리스너가 443으로 리디렉션하도록 하고, 오래된 TLS 버전을 비활성화하는 보안 정책을 적용합니다.
- **RDS**: SSL을 요구하는 파라미터(PostgreSQL의 경우 `rds.force_ssl`, MySQL의 경우 `require_secure_transport`)를 설정하고 클라이언트가 서버를 검증할 수 있도록 리전의 CA 번들을 다운로드합니다.
- **API Gateway**와 Lambda 함수 URL은 HTTPS만 수락합니다.

### 키 및 인증서 교체

KMS 고객 관리형 키의 경우 자동 교체는 일정에 따라 새 키 구성 요소를 생성합니다(기본값은 매년이며 90일에서 2,560일 사이의 기간을 선택할 수 있습니다). 키 ID와 ARN은 동일하게 유지되며 이전 데이터 복호화를 위해 기존 키 구성 요소는 계속 사용할 수 있습니다. 자동 교체는 KMS에서 생성된 키 구성 요소를 가진 대칭 키에 적용됩니다. 가져온 키 구성 요소와 비대칭 키의 경우 교체는 수동입니다. 새 키를 생성하고 별칭이 새 키를 가리키도록 변경합니다. AWS 관리형 키는 매년 자동으로 교체되며, AWS 소유 키는 AWS의 일정에 따라 교체됩니다.

### 보안 암호: Secrets Manager와 Parameter Store

비밀번호와 API 키는 코드, AMI 또는 환경 파일에 들어가서는 안 됩니다. **AWS Secrets Manager**는 KMS로 암호화된 보안 암호를 저장하고, IAM 및 리소스 정책으로 액세스를 제어하며, 리전 간에 보안 암호를 복제하고, Lambda 함수를 사용해 일정에 따라 교체합니다. Amazon RDS, Aurora, Redshift 및 DocumentDB용 기본 제공 교체 템플릿이 있습니다. **Systems Manager Parameter Store**는 구성과 보안 암호를 String, StringList 또는 SecureString(KMS)으로 저장하며 무료 표준 티어를 제공하지만, 기본 제공 교체 기능은 없습니다. 교체와 교차 리전 복제가 중요할 때는 Secrets Manager를, 더 낮은 비용으로 단순한 구성을 저장할 때는 Parameter Store를 선택합니다.

## 실무 작동 방식

SaaS 공급업체를 위한 해결 방법:

1. DNS 검증을 사용하여 ACM에서 `app.example.com`용 퍼블릭 인증서를 요청합니다. Route 53에서 "Route 53에서 레코드 생성"을 선택해 검증 레코드가 영구적으로 유지되도록 합니다.
2. ALB HTTPS 리스너에 인증서를 연결하고(`us-east-1`의 두 번째 인증서는 CloudFront에 연결합니다).
3. CloudFront 뷰어 정책을 HTTPS로 리디렉션하도록 설정하고 오리진 정책을 HTTPS 전용으로 설정합니다.
4. RDS 파라미터 그룹에서 SSL 강제를 켜고 서버 인증서를 검증하도록 애플리케이션 연결 문자열을 업데이트합니다.
5. 데이터베이스 비밀번호를 Secrets Manager로 옮깁니다. RDS 템플릿을 사용하여 30일마다 교체를 활성화하고, 애플리케이션이 시작 시 보안 암호를 가져오도록 합니다.
6. 가져온 인증서에 대해 ACM `DaysToExpiry` 지표에 Amazon EventBridge 또는 CloudWatch 경보를 추가합니다.

```bash
aws acm request-certificate --domain-name app.example.com --validation-method DNS
aws secretsmanager rotate-secret --secret-id prod/app/db --rotation-lambda-arn arn:aws:lambda:eu-west-1:111122223333:function:SecretsManagerRDSRotation --rotation-rules AutomaticallyAfterDays=30
```

애플리케이션 코드는 매 교체 후에도 계속 작동하도록 현재 값을 가져옵니다.

```python
import boto3, json
secret = boto3.client("secretsmanager").get_secret_value(SecretId="prod/app/db")
creds = json.loads(secret["SecretString"])
```

## 흔한 실수

- **인증서를 수동으로 업로드.** 인증서는 만료됩니다. DNS 검증이 적용된 ACM 퍼블릭 인증서를 사용합니다.
- **잘못된 리전에서 CloudFront 인증서 요청.** 반드시 미국 동부(버지니아 북부)에 있어야 합니다.
- **EC2 서버용으로 ACM 퍼블릭 인증서 내보내기 시도.** 로드 밸런서에서 TLS를 종료하거나 설치 가능한 인증서를 사용합니다.
- **Direct Connect가 암호화되어 있다고 가정.** 프라이빗할 뿐 암호화되어 있지 않습니다.
- **데이터베이스 비밀번호 하드코딩.** 재배포 없이는 교체할 수 없습니다. Secrets Manager를 사용합니다.
- **교체 후 클라이언트 업데이트 누락.** 애플리케이션은 영구적으로 캐싱하지 말고 보안 암호를 다시 가져와야 합니다.

## 시험 핵심 포인트

- 관리형 인증서에는 ACM을 선택하고 CloudFront의 리전 규칙을 숙지합니다.
- 엣지, S3 정책 및 데이터베이스 연결에서 HTTPS를 강제합니다.
- 하이브리드 연결에 암호화를 추가합니다(Direct Connect 위 VPN).
- 자동 교체에는 Secrets Manager를, 일반 구성에는 Parameter Store를 선택합니다.
- 자동 KMS 교체와 수동 KMS 교체를 구분합니다.

## 요약

- 클라이언트에서 엣지, 엣지에서 오리진, 계층 간, 하이브리드 연결까지 모든 구간을 암호화합니다.
- ACM은 통합 서비스용 인증서를 발급하고 갱신합니다. DNS 검증으로 자동 갱신을 유지합니다.
- 리스너 규칙, 뷰어 정책, `aws:SecureTransport` 및 데이터베이스 파라미터로 TLS를 강제합니다.
- KMS 고객 관리형 키는 자동으로 교체할 수 있습니다. 가져온 키와 비대칭 키는 수동으로 교체합니다.
- Secrets Manager는 보안 암호를 교체하고 복제합니다. Parameter Store는 더 가볍고 기본 제공 교체 기능이 없습니다.
- 암호화가 필요한 경우 Direct Connect에는 추가 계층이 필요합니다.
