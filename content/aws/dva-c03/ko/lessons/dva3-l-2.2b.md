---
id: dva3-l-2.2b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.2
lang: ko
title: '코드에서 민감한 데이터 관리하기: Secrets Manager, Parameter Store, AppConfig'
summary: 비밀번호, API 키, 설정을 소스 코드 밖에 두는 방법을 설명합니다. 교체 기능이 있는 AWS Secrets Manager, Systems Manager Parameter Store SecureString, AWS AppConfig, Lambda에서 비밀 값을 캐시하는 방법을 다룹니다.
sources:
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
  title: What is AWS Secrets Manager?
  checked: 2026-12-13
  expect:
  - secret
  - rotation
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/rotating-secrets.html
  title: Rotate AWS Secrets Manager secrets
  checked: 2026-12-13
  expect:
  - rotation
  - lambda
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-parameter-store.html
  title: AWS Systems Manager Parameter Store
  checked: 2026-12-13
  expect:
  - securestring
  - parameter
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/parameter-store-advanced-parameters.html
  title: Managing parameter tiers (Parameter Store)
  checked: 2026-12-13
  expect:
  - advanced
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/retrieving-secrets_lambda.html
  title: Use AWS Secrets Manager secrets in AWS Lambda functions
  checked: 2026-12-13
  expect:
  - extension
  - cache
- url: https://docs.aws.amazon.com/appconfig/latest/userguide/what-is-appconfig.html
  title: What is AWS AppConfig?
  checked: 2026-12-13
  expect:
  - feature flag
  - rollback
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/mask-sensitive-log-data.html
  title: Help protect sensitive log data with masking (CloudWatch Logs)
  checked: 2026-12-13
  expect:
  - audit and mask sensitive data
  - logs:Unmask
  - not masked
---

:::brief DB 비밀번호 교체 후 이전 시크릿을 캐싱한 워커가 중단되었습니다
결제 서비스에 대한 보안 검토에서 세 가지 문제가 발견되었습니다. 데이터베이스 비밀번호가 리포지토리의 `config.py` 파일에 들어 있습니다. 서드파티 API 키가 Lambda 환경 변수에 평문으로 들어 있고, 2년 동안 바뀌지 않았습니다. 새 결제 흐름을 켜고 끄는 기능 스위치는 하드코딩된 `if` 문이어서, 장애 중에 끄려면 전체 배포가 필요합니다. 티켓은 팀에 비밀을 코드 밖으로 옮기고, 데이터베이스 비밀번호를 자동으로 교체하며, 릴리스 없이 기능 스위치를 바꿀 수 있게 해 달라고 요청합니다. 이 레슨에서는 이 문제들을 해결하는 세 가지 AWS 서비스와, 개발자가 이들로부터 안전하게 읽는 방법을 다룹니다.
:::

## Secrets Manager, Parameter Store, AppConfig 비교하기

### 민감한 데이터의 범위

애플리케이션 코드의 민감한 데이터에는 데이터베이스 자격 증명, API 키와 OAuth 클라이언트 시크릿, 서명 키, 비밀번호가 포함된 연결 문자열, 앱이 다루는 개인 데이터(이름, 이메일, 카드 데이터)가 포함됩니다. 개발자 측면의 목표는 세 가지입니다. 비밀을 소스 코드와 빌드 산출물에서 떼어 두는 것, 최소 권한으로 실행 시점에 비밀을 가져오는 것, 로그와 출력에서 민감한 값을 보호하는(마스킹, 정제) 것입니다. Git 기록에 있는 비밀은 나중 커밋에서 지워도 그 기록에 그대로 남습니다. 따라서 유출된 비밀의 해결책은 삭제만이 아니라 항상 **교체**입니다.

### AWS Secrets Manager

Secrets Manager는 비밀(텍스트 또는 JSON 키-값 쌍)을 저장하고, AWS KMS 키로 암호화하며, IAM과 리소스 정책으로 접근을 제어하고, 모든 조회를 AWS CloudTrail에 기록합니다. 주요 개발자 기능은 다음과 같습니다.

- **교체**: Secrets Manager는 일정에 따라 비밀을 교체할 수 있습니다. Amazon RDS, Aurora, Redshift, DocumentDB 자격 증명에는 관리형 교체 옵션이 있습니다. 그 밖의 비밀은 교체 작업이 **Lambda 교체 함수**를 실행합니다. 이 함수는 직접 작성하거나 AWS 템플릿에서 가져올 수 있습니다. 함수는 네 단계를 따릅니다. 비밀의 새 버전을 만들고, 데이터베이스나 서비스에 설정하고, 테스트한 뒤, `AWSCURRENT` 레이블을 새 버전으로 옮기며 마무리합니다.
- **버전과 스테이징 레이블**: 각 비밀에는 버전이 있습니다. `AWSCURRENT`는 클라이언트가 사용해야 하는 버전을, `AWSPREVIOUS`는 그 이전 버전을, `AWSPENDING`은 교체 중인 버전을 나타냅니다. 항상 `AWSCURRENT`를 요청하는 클라이언트는 코드를 바꾸지 않아도 새 값을 받습니다.
- **교차 계정 접근**은 비밀에 대한 리소스 정책과, 다른 계정을 허용하는 키 정책이 있는 고객 관리형 KMS 키를 함께 사용해 동작합니다(AWS 관리형 키는 공유할 수 없습니다).
- **조회**: SDK의 `GetSecretValue`를 사용합니다. 요청마다 API를 한 번씩 호출하지 않으려면 값을 캐시하십시오. AWS SDK 캐싱 라이브러리나 **AWS Parameters and Secrets Lambda Extension**을 사용할 수 있습니다. 이 확장은 Lambda 실행 환경 안에서 실행되며, 캐시된 값을 로컬 HTTP 엔드포인트로 제공합니다.

### Systems Manager Parameter Store

Parameter Store는 `/payments/prod/db/host`와 같은 계층 구조로 설정 값을 보관합니다. 매개변수 유형은 `String`, `StringList`, `SecureString`입니다. **SecureString** 값은 KMS 키로 암호화되며, `GetParameter --with-decryption`으로 복호화해 읽습니다. 이때 `ssm:GetParameter`와 `kms:Decrypt` 권한이 모두 필요합니다. 매개변수에는 두 가지 티어가 있습니다. **Standard**(추가 요금 없음, 값 크기 제한이 작음)와 **Advanced**(더 큰 값, 만료 같은 매개변수 정책, 매개변수당 요금)입니다. Parameter Store에는 내장 교체 기능이 없습니다. 팀은 흔히 비밀이 아닌 설정은 Parameter Store에, 교체가 필요한 비밀은 Secrets Manager에 둡니다. CloudFormation 템플릿은 동적 참조(`{{resolve:ssm:<parameter-name>}}`와 `{{resolve:secretsmanager:<secret-name>}}`)로 둘 다 참조할 수 있으며, 이렇게 하면 값이 템플릿 텍스트에 들어가지 않습니다.

### AWS AppConfig

AWS AppConfig는 Systems Manager의 기능으로, 코드 배포 없이 실행 중인 애플리케이션에 **애플리케이션 설정과 기능 플래그**를 배포합니다. 애플리케이션, 환경(예: `prod`), 구성 프로필(기능 플래그 또는 자유 형식 JSON이나 YAML)을 만듭니다. **배포 전략**은 새 설정이 클라이언트에 도달하는 속도를 제어합니다. 예를 들어 10분에 걸친 선형 배포와 안정화 시간(bake time)을 설정할 수 있습니다. 배포 중 CloudWatch 경보가 울리면 AppConfig가 자동으로 롤백할 수 있습니다. 검증기(JSON 스키마 또는 Lambda 함수)는 잘못된 설정을 배포 전에 거부합니다. 애플리케이션은 AppConfig 데이터 API로 설정을 가져오거나, Lambda에서는 설정을 캐시하는 AppConfig Lambda 확장을 통해 가져옵니다.

### 선택 기준

| 요구 사항 | 가장 적합한 서비스 | 이유 |
|---|---|---|
| 교체가 필요한 데이터베이스 비밀번호 | Secrets Manager | Lambda를 이용한 내장 교체, 스테이징 레이블 |
| 여러 서비스가 공유하는 서드파티 API 키 | Secrets Manager | 리소스 정책, 교차 계정, 감사 추적 |
| 비밀이 아닌 설정(호스트 이름, 테이블 이름) | Parameter Store String | 계층 구조, Standard 티어에서 추가 요금 없음 |
| 교체 필요가 없고 비용이 낮은 비밀 값 | Parameter Store SecureString | KMS 암호화, IAM 제어 |
| 기능 플래그와 런타임 스위치 | AWS AppConfig | 점진적 롤아웃, 검증, 경보 기반 롤백 |
| 템플릿에서 배포 시점에만 필요한 값 | CloudFormation 동적 참조 | 값이 템플릿에 저장되지 않음 |

### 환경 변수와 그 한계

Lambda 환경 변수는 KMS 키로 저장 시 암호화되지만, 함수 구성을 볼 권한이 있는 누구나 이를 읽을 수 있고, 함수 설정을 덤프하는 도구에도 나타납니다. 테이블 이름 같은 비밀이 아닌 설정에는 괜찮습니다. 비밀의 경우에는 환경 변수에 **참조**(비밀 이름 또는 ARN)를 저장하고, 실행 시점에 값을 가져오십시오.

### 로그에서 민감한 데이터 제외하기

구조화된 로그는 디버깅에 도움이 되지만, 요청 전체를 출력하는 로그 한 줄은 토큰, 비밀번호, 개인 데이터를 유출할 수 있습니다. 로깅 전에 필드를 마스킹하고(예: 카드 번호의 끝 네 자리만 남김), `Authorization` 헤더는 절대 로그에 남기지 않으며, CloudWatch Logs **데이터 보호 정책**을 사용해 로그 그룹에서 민감한 데이터 패턴을 찾아 마스킹하십시오. 비밀이 포함된 스택 트레이스를 API 클라이언트에 반환하지 마십시오.

### 로그의 민감한 데이터 마스킹

로그도 또 다른 데이터 저장소로 취급합니다. 불필요한 개인정보와 건강 정보는 기록 전에 제거합니다. CloudWatch Logs 데이터 보호 정책은 수집된 이벤트에서 선택된 관리형 또는 사용자 지정 데이터 식별자를 감사하고 마스킹할 수 있습니다. 마스킹은 지원되는 출력 지점에 적용되며 `logs:Unmask` 권한이 있는 주체는 원본을 볼 수 있습니다. 정책 설정 전에 수집된 이벤트는 소급 마스킹되지 않습니다. 탐지는 선택한 식별자와 패턴에 따라 달라지므로 애플리케이션 측 데이터 최소화와 접근 제어를 계속 적용합니다.

- 애플리케이션: 기록 전에 불필요한 필드를 생략하거나 수정
- CloudWatch Logs: 수집 시 선택한 식별자를 감사하고 마스킹
- IAM: logs:Unmask를 승인된 대응 담당자에게만 허용

## 시크릿을 신중히 캐싱하고 인증 실패 시 갱신하기

팀은 각 문제를 하나씩 해결합니다.

**1. 데이터베이스 비밀번호를 교체 기능과 함께 Secrets Manager로 옮깁니다.**

```bash
aws secretsmanager create-secret \
  --name payments/prod/db \
  --secret-string '{"username":"app","password":"<generated>","host":"payments.cluster-abc.eu-west-1.rds.amazonaws.com"}'

aws secretsmanager rotate-secret \
  --secret-id payments/prod/db \
  --rotation-lambda-arn arn:aws:lambda:eu-west-1:111122223333:function:rds-rotation \
  --rotation-rules '{"ScheduleExpression":"rate(30 days)"}'
```

함수의 실행 역할에는 이 권한만 부여합니다(고객 관리형 키라면 그 키에 대한 `kms:Decrypt`를 추가합니다).

```json
{
  "Effect": "Allow",
  "Action": "secretsmanager:GetSecretValue",
  "Resource": "arn:aws:secretsmanager:eu-west-1:111122223333:secret:payments/prod/db-*"
}
```

**2. 캐싱을 사용해 Lambda에서 읽습니다.** AWS Parameters and Secrets Lambda Extension을 레이어로 추가하면, 함수는 로컬 엔드포인트에서 읽고, 확장은 TTL에 따라 캐시를 갱신합니다.

```python
import json, os, urllib.request

PORT = os.environ.get("PARAMETERS_SECRETS_EXTENSION_HTTP_PORT", "2773")
URL = f"http://localhost:{PORT}/secretsmanager/get?secretId=payments/prod/db"

def get_db_secret():
    req = urllib.request.Request(URL)
    req.add_header("X-Aws-Parameters-Secrets-Token", os.environ["AWS_SESSION_TOKEN"])
    with urllib.request.urlopen(req) as r:
        return json.loads(json.loads(r.read())["SecretString"])
```

확장을 쓰지 않는 경우에도 같은 원리를 SDK로 구현할 수 있습니다. 핸들러 바깥에서 `get_secret_value`를 한 번 호출하고, 인증 실패가 발생하면 값을 다시 가져오십시오. 그러면 교체가 실행 중인 함수를 깨뜨리지 않습니다.

**3. 평문 API 키 변수를 교체합니다.** 키는 Secrets Manager로 옮겨집니다. 이제 Lambda 환경 변수에는 `API_KEY_SECRET=payments/prod/partner-key`만 남습니다. 키가 노출되었으므로 기존 키는 파트너 측에서 폐기합니다.

**4. 기능 스위치를 AppConfig로 옮깁니다.** 기능 플래그 프로필 `checkout`에는 `{"newFlow": {"enabled": false}}`가 들어 있습니다. 팀은 선형 전략과 결제 오류율에 대한 CloudWatch 경보를 함께 설정해 `true`로 바꾸는 변경을 배포합니다. 경보가 울리면 AppConfig는 코드 릴리스 없이 플래그를 롤백합니다.

**5. 비밀이 아닌 설정.** 테이블 이름과 파트너 API 기본 URL은 `/payments/prod/` 아래의 Parameter Store에 두고, 콜드 스타트 시 `get_parameters_by_path`로 한 번 읽습니다.

:::predict 기본 자동 시크릿 교체와 교차 계정 시크릿 관리를 제공하는 AWS 서비스는 무엇입니까?
AWS Secrets Manager가 Lambda 기반 자동 교체, KMS 암호화, 리소스 정책을 제공합니다.
:::

:::warning 검토 없이 평문 시크릿을 Lambda 환경 변수에 저장하지 않기
- **유출된 비밀을 교체하지 않고 코드에서만 지우는 경우.** 그 비밀은 리포지토리 기록과 이전 빌드 산출물에 계속 남습니다. 먼저 교체하고, 그다음 정리하십시오.
- **요청마다 비밀을 가져오는 경우.** 지연 시간, 비용, 스로틀링 위험이 늘어납니다. SDK 캐시나 Lambda 확장으로 캐시하고, 실패할 때 다시 가져오십시오.
- **`*` 리소스에 `secretsmanager:*`를 부여하는 경우.** 역할의 범위를 비밀 ARN과 `GetSecretValue`로 제한하십시오. `kms:Decrypt`는 그 비밀을 보호하는 키에만 추가하십시오.
- **AWS 관리형 키로 여러 계정이 비밀을 공유하는 경우.** 교차 계정 접근에는 고객 관리형 KMS 키가 필요합니다.
- **복호화 없이 SecureString을 읽는 경우.** `WithDecryption`을 전달하지 않으면 호출이 암호문을 반환하며, 역할에는 `kms:Decrypt`도 필요합니다.
- **이벤트 전체를 로깅하는 경우.** 토큰과 개인 데이터가 CloudWatch Logs에 남습니다. 필드를 마스킹하고 데이터 보호 정책을 사용하십시오.
:::

:::exam-lens Secrets Manager 대 Parameter Store 대 AppConfig 선택하기
- 시나리오에 교체, RDS 자격 증명, 교차 계정 비밀이 나오면 Secrets Manager를 고르십시오. 계층형 설정과 저비용 SecureString 값에는 Parameter Store를 고르십시오.
- 재배포 없이 기능 플래그와 설정을 바꾸고, 점진적 롤아웃과 롤백이 필요하면 AppConfig를 고르십시오.
- Lambda 함수가 비밀을 효율적으로 읽는 방법(캐싱, 확장)과 필요한 IAM 및 KMS 권한을 알아 두십시오.
- 환경 변수는 비밀이 아닌 설정에 적합하며, 코드나 변수에 있는 비밀은 옮기고 교체해야 한다는 점을 인식하십시오.
- 민감한 데이터를 로그와 응답에서 제외하는 방법을 알아 두십시오.

핵심 요약:

- 비밀은 Secrets Manager 또는 Parameter Store SecureString에 두어야 하며, 코드, 템플릿, 평문 환경 변수에 두어서는 안 됩니다.
- Secrets Manager는 Lambda 함수를 통한 교체, 스테이징 레이블, 고객 관리형 키를 이용한 교차 계정 공유를 제공합니다.
- Parameter Store는 Standard 또는 Advanced 티어에 계층형 설정을 보관합니다. SecureString은 KMS를 사용합니다.
- AppConfig는 검증과 경보 기반 롤백을 갖추고 기능 플래그와 설정을 점진적으로 배포합니다.
- 실행 시점에 비밀을 캐시하고, 특정 리소스에 대해서만 `GetSecretValue`와 `kms:Decrypt`를 부여하십시오.
- 로그의 민감한 값은 마스킹하고, 유출된 것은 모두 교체하십시오.
:::
