---
id: saa-l-1.2c
exam: saa-c03
lang: ko
title: "위협 탐지 및 거버넌스 서비스: GuardDuty, Macie, Inspector, Security Hub, Config 및 CloudTrail"
summary: "위협을 탐지하고, 민감한 데이터를 찾으며, 취약점을 스캔하고, 활동을 기록하는 AWS 보안 서비스를 선택합니다."
---

## 시나리오

한 물류 회사가 고객으로부터 계정의 EC2 인스턴스가 알려진 암호화폐 채굴 풀과 통신하고 있다는 알림을 받았습니다. 일주일 동안 아무도 이를 눈치채지 못했습니다. 보안 책임자는 또한 S3 버킷에 주민등록번호가 포함된 고객 스프레드시트가 저장되어 있고, 여러 AMI가 취약한 패키지를 실행 중이며, 지난달 누가 보안 그룹을 삭제했는지 아무도 파악할 수 없다는 사실도 발견했습니다. 팀은 탐지 파이프라인을 직접 구축할 여력은 없고 관리형 서비스를 도입할 예산만 확보한 상태입니다.

## 알아야 할 핵심 내용

시험에서는 많은 보안 서비스를 사용 사례별로 설명합니다. 각 서비스가 어떤 질문에 답하는지 확인하면 신뢰성 있게 구분할 수 있습니다.

| 질문 | 서비스 |
|---|---|
| 지금 누군가 내 계정이나 워크로드를 공격하거나 오용하고 있는가? | Amazon GuardDuty |
| S3 어디에 민감한 데이터가 저장되어 있는가? | Amazon Macie |
| 인스턴스, 컨테이너 이미지 및 Lambda 함수에 취약점이 있는가? | Amazon Inspector |
| 계정과 서비스 전반의 통합 보안 태세는 어떠한가? | AWS Security Hub |
| 누가, 어디서, 언제 어떤 API를 호출했는가? | AWS CloudTrail |
| 리소스 구성은 어떠하며 규칙에서 벗어났는가? | AWS Config |
| 조사 결과의 원인은 무엇이며 어디까지 확산되었는가? | Amazon Detective |

### Amazon GuardDuty

GuardDuty는 관리형 위협 탐지 서비스입니다. CloudTrail 관리 및 데이터 이벤트, VPC 흐름 로그, DNS 쿼리 로그를 분석하며, 선택적 보호 플랜을 활성화하면 S3 데이터 이벤트, EKS 감사 로그 및 런타임 활동, RDS 로그인 활동, Lambda 네트워크 활동, EBS 볼륨이나 S3 객체의 악성코드까지 분석합니다. 위협 인텔리전스 피드와 기계 학습을 사용하여 심각도가 포함된 조사 결과를 생성합니다. 기본 데이터 소스를 위해 에이전트를 설치할 필요가 없으며 로그를 직접 활성화하지 않아도 됩니다. 조직에서는 하나의 위임된 관리자 계정이 모든 멤버 계정에 대해 GuardDuty를 활성화할 수 있습니다. 조사 결과는 Lambda나 Systems Manager를 호출해 인스턴스를 격리하는 EventBridge 규칙을 트리거할 수 있습니다.

### Amazon Macie

Macie는 Amazon S3에서 민감한 데이터를 검색하고 보호합니다. 버킷 목록을 작성하고 퍼블릭이거나 암호화되지 않은 버킷을 표시하며, 관리형 데이터 식별자(예: 신용카드 번호 및 주민등록번호)와 사용자 지정 식별자를 사용하는 검색 작업을 실행합니다. 결과는 Security Hub와 EventBridge로 전달되는 조사 결과로 생성됩니다. 요구 사항이 "S3에서 개인 식별 정보 찾기"일 때 Macie를 사용합니다.

### Amazon Inspector

Inspector는 Amazon EC2 인스턴스, Amazon ECR의 컨테이너 이미지 및 AWS Lambda 함수에서 소프트웨어 취약점과 의도치 않은 네트워크 노출을 스캔합니다. 지속적으로 실행되며 새로운 취약점이 게시되거나 워크로드가 변경될 때 다시 스캔합니다. 조사 결과에는 악용 가능성과 노출 수준을 기반으로 한 위험 점수가 포함됩니다. EC2 스캔은 Systems Manager 에이전트를 사용하거나, 에이전트가 없는 인스턴스의 경우 에이전트리스 방식을 사용합니다.

### AWS Security Hub

Security Hub는 GuardDuty, Inspector, Macie, Firewall Manager, IAM Access Analyzer 및 파트너 제품의 조사 결과를 수집하여 표준 형식으로 정규화하고, AWS Foundational Security Best Practices 및 CIS AWS Foundations Benchmark 같은 표준에 따라 자동화된 검사를 실행합니다. 계정과 리전 전반의 보안 점수와 추세를 한곳에서 확인할 수 있습니다.

### AWS CloudTrail

CloudTrail은 API 호출과 콘솔 작업을 이벤트로 기록합니다. **관리 이벤트**(컨트롤 플레인, 예: `CreateBucket`)는 기본적으로 90일 이벤트 기록에 저장됩니다. **데이터 이벤트**(예: S3 `GetObject` 및 Lambda `Invoke`)는 추가 비용이 발생하며 별도로 활성화해야 합니다. **추적(trail)**은 이벤트를 S3로, 선택적으로는 CloudWatch Logs로 전달하며 모든 리전과 전체 조직을 포괄할 수 있습니다. 변조를 탐지하기 위해 로그 파일 검증을 켜고, KMS로 암호화하며, 액세스가 제한된 별도의 로그 아카이브 계정으로 로그를 전송합니다. CloudTrail Lake는 이벤트에 대한 SQL 쿼리를 제공합니다.

### AWS Config

Config는 지원되는 리소스의 구성 변경을 기록하고 이력을 유지합니다. **Config 규칙**은 원하는 설정(예: "S3 버킷은 암호화가 활성화되어 있어야 함" 또는 "보안 그룹은 포트 22에서 0.0.0.0/0을 허용해서는 안 됨")과 비교하여 리소스를 평가합니다. **수정 작업**은 Systems Manager Automation 문서를 사용하여 비준수 상태를 해결합니다. **적합성 팩(Conformance packs)**은 규칙을 묶어 관리합니다. 집계기(Aggregator)는 여러 계정에서 데이터를 수집합니다.

### 같은 계열의 기타 서비스

- **Amazon Detective**는 CloudTrail, VPC 흐름 로그 및 GuardDuty 조사 결과로 그래프를 구축해 근본 원인을 조사합니다.
- **IAM Access Analyzer**는 신뢰 영역 외부에 공유된 리소스와 사용되지 않는 액세스를 찾습니다.
- **AWS Systems Manager Patch Manager**는 패치를 적용합니다. Inspector가 취약점을 찾고 Patch Manager가 이를 수정합니다.
- **Amazon Security Lake**는 계정 내에 표준 형식(OCSF)으로 보안 데이터를 중앙 집중화합니다.

## 실무 작동 방식

관리형 서비스로 구축한 채굴 사고 대응 계획은 다음과 같습니다.

1. 조직의 위임된 관리자를 통해 모든 계정과 리전에서 GuardDuty를 활성화합니다. 콘솔에 `CryptoCurrency:EC2/BitcoinTool.B!DNS` 같은 조사 결과가 나타납니다.
2. 심각도 높은 GuardDuty 조사 결과와 일치하는 EventBridge 규칙을 생성합니다.
3. 인스턴스의 보안 그룹을 격리 그룹으로 교체하고 볼륨 스냅샷을 찍으며 인스턴스에 태그를 지정하는 Lambda 함수(또는 SSM Automation)를 대상으로 지정합니다.
4. 스프레드시트가 있는 버킷에 Macie를 활성화하고 검색 작업을 실행합니다. 암호화와 더 엄격한 정책으로 버킷을 수정합니다.
5. EC2 및 ECR에 대해 Inspector를 활성화합니다. 조사 결과를 사용하여 패치 우선순위를 정하고 새 골든 AMI를 빌드합니다.
6. CloudTrail 이벤트 기록에서 `DeleteSecurityGroup`을 확인하고 `userIdentity`를 읽어 누가 실행했는지 찾습니다.
7. Config를 사용하여 변경 전 보안 그룹 구성을 확인하고 열린 SSH를 알리는 규칙을 추가합니다.

심각도 7 이상인 GuardDuty 조사 결과용 EventBridge 이벤트 패턴:

```json
{
  "source": ["aws.guardduty"],
  "detail-type": ["GuardDuty Finding"],
  "detail": { "severity": [{ "numeric": [">=", 7] }] }
}
```

CLI에서 이벤트 조회:

```bash
aws cloudtrail lookup-events \
  --lookup-attributes AttributeKey=EventName,AttributeValue=DeleteSecurityGroup \
  --max-results 5
```

## 흔한 실수

- **민감한 데이터를 찾기 위해 GuardDuty 사용.** 이는 Macie의 역할입니다. GuardDuty는 위협을 찾습니다.
- **CloudTrail이 알림을 보낼 것으로 기대.** CloudTrail은 기록만 합니다. CloudWatch 지표 필터, EventBridge 또는 GuardDuty와 함께 사용합니다.
- **데이터 이벤트를 꺼 둔 상태로 둠.** 관리 이벤트에는 누가 S3 객체를 읽었는지 나타나지 않습니다.
- **공격자가 접근할 수 있는 동일 계정에 추적 보관.** 잠긴 로그 아카이브 계정으로 로그를 보냅니다.
- **Config와 CloudTrail 혼동.** CloudTrail은 누가 무엇을 했는지이고, Config는 리소스 상태가 어떠하며 규정 준수 여부를 충족하는지입니다.
- **단일 리전에서만 서비스 활성화.** 위협은 사용하지 않는 리전에서도 발생합니다.

## 시험 핵심 포인트

- 요구 사항을 GuardDuty, Macie, Inspector, Security Hub, Detective, Config 또는 CloudTrail과 매핑합니다.
- EventBridge, Lambda 및 Systems Manager를 사용한 자동화된 수정을 설계합니다.
- 조직 수준 기능으로 여러 계정의 로그와 조사 결과를 중앙 집중화합니다.
- 검증, KMS 암호화 및 별도 계정으로 감사 로그를 보호합니다.
- 규정 준수 편차에는 Config 규칙을, API 감사에는 CloudTrail을 선택합니다.

## 요약

- GuardDuty는 로그와 피드에서 위협을 탐지하고, Macie는 S3에서 민감한 데이터를 찾으며, Inspector는 취약점을 찾습니다.
- Security Hub는 조사 결과를 집계하고 표준을 점검합니다. Detective는 조사를 돕습니다.
- CloudTrail은 API 활동을 기록합니다. 관리 이벤트는 이벤트 기록에 기본 활성화되며, 데이터 이벤트는 선택적 활성화가 필요합니다.
- Config는 리소스 상태를 추적하고 규칙을 평가하며 선택적 수정을 제공합니다.
- EventBridge는 조사 결과를 자동화된 대응에 연결합니다.
- 조직을 통해 모든 계정과 리전에서 서비스를 활성화합니다.
