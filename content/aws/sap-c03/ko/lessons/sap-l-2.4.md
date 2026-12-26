---
id: sap-l-2.4
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.4
lang: ko
title: '준수 요구를 충족하는 아키텍처 설계: 로깅, 거주 및 증거'
summary: 중앙 트레일은 워크로드 계정 침해를 견딥니다. 예방, 탐지 및 증거는 세 개의 별도 계층입니다. 거주는 주 지점만이 아니라 데이터 모든 복사본을 포함합니다. 데이터 이벤트는 비용 제어를 위해 민감 스토어로 범위 지정합니다. 보존은 감사 창을
  커버해야 합니다. 그렇지 않으면 증거가 사라집니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/what_is_cloudtrail.html
  title: What is AWS CloudTrail (AWS)
  checked: 2026-12-10
  expect:
  - cloudtrail
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-concepts.html
  title: CloudTrail concepts (AWS)
  checked: 2026-12-10
  expect:
  - management events
  - data events
- url: https://docs.aws.amazon.com/config/latest/developerguide/config-essentials.html
  title: AWS Config (AWS)
  checked: 2026-12-10
  expect:
  - aws config
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/access-control-block-public-access.html
  title: Blocking public access to Amazon S3 storage (AWS)
  checked: 2026-12-10
  expect:
  - block public access
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-endpoints.html
  title: VPC endpoints and PrivateLink concepts (Amazon VPC)
  checked: 2026-12-10
  expect:
  - vpc endpoints
  - privatelink
- url: https://docs.aws.amazon.com/audit-manager/latest/userguide/what-is.html
  title: What is AWS Audit Manager (AWS)
  checked: 2026-12-10
  expect:
  - audit manager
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
한 결제 회사는 관리자가 MFA로 인증되고, API 활동이 1년간 리전 안에 로깅되며, 카드홀더 데이터가 승인 리전을 절대 떠나지 않고, 스토리지 퍼블릭 노출이 정책으로 불가능함을 규제자에게 증명해야 합니다. 감사자는 경고 없이 계정을 표본 선택합니다. 준수 제어가 예방적, 탐지적, 증거적이 동시에 동작하는 아키텍처가 필요합니다.
:::

## 알아야 할 핵심 내용

### 계정 침해를 견디는 로깅

AWS CloudTrail은 트레일에서 AWS API 호출을 기본으로 관리 이벤트로 기록하고, 더 높은 볼륨과 비용으로 S3와 Lambda 같은 서비스 데이터 이벤트를 선택적으로 기록합니다. 관리 계정이나 위임 관리자에서 만든 조직 트레일은 모든 회원 계정을 로그 아카이브 계정 중앙 S3 버킷으로 로깅하며, 워크로드 관리자는 로깅을 멈추거나 이력을 삭제할 수 없습니다. 로그 파일 무결성 검증은 다이제스트 파일로 변조를 탐지 가능하게 합니다. CloudTrail Lake와 CloudWatch Logs 또는 EventBridge 전달은 루트 사용 알람, MFA 없는 콘솔 로그인 알람 같은 쿼리와 알람을 지원합니다.

준수 로깅 설계는 범위, 보존 및 보호를 함께 명시합니다. 관리 이벤트는 감사자가 표본 선택하는 제어 평면을 커버합니다. 데이터 이벤트는 객체 액세스를 증명해야 하는 민감 스토어에 선택적으로 활성화합니다. S3 보존은 핫 기간 뒤 아카이브 클래스로 가는 수명 주기 규칙을 사용하며 규제가 기간 불변성을 요구하는 곳에 Object Lock을 사용합니다. SCP는 보안 역할 밖 cloudtrail:StopLogging과 트레일 삭제를 거부합니다. 모니터링 계정에서 워크로드 관리자가 끌 수 있는 트레일은 실행 중 무엇이든 로깅해도 증거 요구를 실패시킵니다.

증거 보존은 단순 보존 숫자가 숨기는 사고 및 법적 과정과 상호작용합니다. 1년 로그 보존은 규제 최소값을 만족합니다. 그러나 13개월째 11개월째 활동에 열린 조사에는 수명 주기 규칙이 검색 지연과 함께 아카이브 클래스로 이동한 로그가 필요하며 조사 런북에 계획해야 합니다. Object Lock 보존 모드는 계정 루트도 보존을 단축할 수 있는지 여부가 다르므로 모드 선택은 기본값이 아니라 변호사와 기록하는 법적 아키텍처 결정입니다. 보존 만료 뒤 삭제는 CloudTrail Lake 이벤트 데이터 스토어, Athena 쿼리 결과 내보내기, SIEM 수집 복사본 같은 파생 복사본에도 도달해야 합니다. 그렇지 않으면 조직이 분석 티어에서 정책 너머 규제 기록을 유지합니다. 글로벌 서비스 이벤트 리전 전달도 미묘함을 더합니다. 본지 리전용 구성 트레일이 감사자가 다른 맥락에서 표본 선택하는 이벤트를 조직 트레일 범위를 설계하고 테스트하지 않으면 놓칠 수 있기 때문입니다. 이런 가장자리에서 준수 답이 체크리스트 답과 구분됩니다.

### SCP, 엔드포인트 및 암호화 정책 예방 준수

예방 제어는 부준수 상태를 만들기 어렵게 합니다. SCP는 리전을 제한하고, 조건이 지원하는 곳에 암호화되지 않은 스토리지 생성 경로를 거부하며, 민감 리소스 정책에 aws:PrincipalOrgID 같은 승인 조건을 요구합니다. 계정 수준 S3 Block Public Access는 퍼블릭 노출을 도달 가능한 상태로 제거합니다. aws:SourceVpce와 조직 조건을 갖춘 VPC 엔드포인트 정책 및 S3 버킷 정책은 네트워크 둘레를 우회하는 유출 경로를 막습니다. KMS 정책과 그랜트는 데이터 클래스별 복호화 보안 주체를 제한합니다. 이런 제어가 인터뷰 답이 아닌 정책으로 감사자가 검사할 수 있는 준수 경계를 구성합니다.

데이터 거주는 배치와 복제 결정입니다. 리전 제한 SCP는 리소스를 승인 리전에 유지하고, S3 버킷과 KMS 키는 의도적으로 복제해야 하는 리전 구성 요소이며, 백업 복사본, 로그 및 복제본 각각이 거버넌스할 데이터 위치로 셉니다. 미승인 리전으로의 리전 간 백업 복사본은 주 지점이 준수해도 거주를 실패시킬 수 있습니다. 글로벌 서비스는 일부가 본지 리전을 보고 메타데이터를 글로벌 저장하므로 그림을 복잡하게 하며 설계는 숨기지 말고 규제자에게 인정해야 합니다. 거주 답은 모든 복사본을 명명합니다. 주 지점, 복제본, 백업, 로그 아카이브 및 지원 산출물입니다.

### 탐지 제어와 감사자 증거

탐지 제어는 예방 제어가 동작함을 증명합니다. AWS Config 규칙은 암호화, 퍼블릭 액세스 및 로깅 설정을 지속 평가하고, Security Hub는 규제자가 인정하는 표준 대비 계정을 점수화하며, GuardDuty, Macie 및 Inspector는 위협, 데이터 및 취약점 증거를 더합니다. Audit Manager 평가는 검토한 수동 증거와 함께 이 자동 원천에서 제어 증거를 조립하고 프레임워크 제어마다 구성합니다. 보존 기간이 감사 창을 커버하고 증거 계정이 변조에 강하면 표본 선택은 허둥지둥 대신 보존 증거 쿼리가 됩니다.

예외 처리는 준수 설계의 일부입니다. 면제 경로 없이 실패하는 제어는 조용한 우회를 장려합니다. 거버넌스 시스템에 소유자, 만료 및 보상 제어를 갖춘 예외를 기록하고 예외가 활성화된 동안 Config가 부준수 상태를 공개 기록하게 합니다. 사고 증거는 같은 트레일에 합류합니다. CloudTrail은 대응 동작을 포착하고 타임라인 재구성은 침해 계정을 견디는 중앙 로그에 의존합니다. 프로페셔널 준수 답은 따라서 각 요구를 예방 메커니즘, 탐지 메커니즘 및 증거 위치와 짝짓고 각 보존을 명시합니다.

## 실무 작동 방식

로그 아카이브 계정으로 조직 트레일을 만들고 퍼블릭 액세스를 잠그며 리전과 엔드포인트 유출 경로를 제한합니다. 명령 블록은 무결성 검증 전달 모양으로 다중 리전 트레일을 만듭니다.

```bash
aws cloudtrail create-trail --name org-trail --s3-bucket-name audit-log-archive-111122223333 --is-multi-region-trail --enable-log-file-validation --include-global-service-events --region us-east-1
```

1단계: 위임 로그 아카이브 계정에서 로그 파일 검증, 규제 기간 Object Lock 보존, 핫 창 뒤 아카이브 스토리지 수명 주기 전환과 함께 그 S3 버킷으로 조직 트레일을 전달합니다.

2단계: 계정 기준선으로 모든 워크로드 계정에 계정 수준 S3 Block Public Access를 적용하고 예외가 승인되지 않은 곳에 SCP로 퍼블릭 ACL 및 정책 변경을 거부합니다.

3단계: aws:RequestedRegion SCP로 워크로드 계정을 승인 리전으로 제한하고, 조직으로 제한한 엔드포인트 정책과 함께 게이트웨이 엔드포인트로 S3와 DynamoDB 트래픽을 라우팅하며, 민감 버킷 및 키 정책에 조직 조건을 요구합니다.

4단계: 위임 보안 계정에 Config 준수 팩과 Security Hub 표준을 활성화하고 프레임워크용 Audit Manager 평가를 구축한 뒤 감사자 도착 전에 계정 하나로 표본 증거 뽑기를 실행합니다.

### 비교

| 요구 | 예방 메커니즘 | 탐지 및 증거 메커니즘 |
| --- | --- | --- |
| 모든 API 활동 불변 로깅 | SCP 트레일 변조 거부, 위임 로그 아카이브 | 검증과 Object Lock 조직 트레일 |
| 스토리지 퍼블릭 노출 없음 | 계정 Block Public Access 및 SCP 거부 | 퍼블릭 액세스 설정 Config 규칙 |
| 데이터 승인 리전 유지 | 리전 제한 SCP와 거주 인식 복사본 | 리소스 리전 Config 평가 |
| 유출 우회 경로 없음 | 조직별 엔드포인트 및 버킷 정책 | 민감 스토어 CloudTrail 데이터 이벤트 |
| 허둥대지 않고 감사자 표본 선택 | 감사 창에 맞춘 보존 | 자동 증거 Audit Manager 평가 |

:::predict 감사인이 분기 내내 스토리지 버킷이 비공개였다는 증거를 요청합니다. 현재 설정은 준수하지만 한 계정에는 보존된 구성 이력이 없습니다. 어떤 증거 공백이 남아 있습니까?
현재 상태는 지금의 구성만 입증합니다. 이력이 보존되지 않으면 과거 표본 날짜의 버킷 상태를 확인할 수 없습니다. 관련 리소스 유형에 대해 AWS Config 기록을 활성화하고 보존한 뒤 해당 이력을 중앙에서 집계하고 API 변경의 CloudTrail 증거를 로그 보관소에 보존하십시오. SCP나 Block Public Access 같은 예방 통제를 사용해 공개 노출 가능성을 낮추고, 탐지 규칙으로 구성 이탈을 알리십시오. 증거 저장소 자체의 보존 기간과 접근 통제도 검증하십시오. 그러면 감사인은 표본 구성 상태를 변경 이벤트와 비교해 시간에 따른 예방 및 탐지를 모두 입증할 수 있습니다.
:::

:::warning 흔한 실수
- 조사 중인 관리자가 변경할 수 있는 같은 워크로드 계정 버킷으로 로깅합니다.
- 거주용 주 리소스 리전을 세고 백업, 복제본 및 로그 복사본을 잊습니다.
- 예방 SCP 없이 탐지 규칙을 활성화하여 부준수 상태가 자유롭게 만들어졌다 나중에 발견됩니다.
- 민감 데이터로 범위를 정하는 대신 모든 스토어에 높은 비용 데이터 이벤트를 켭니다.
- 소유자, 만료 또는 Config 가시성 없는 채팅 스레드에 예외를 살게 둡니다.
:::

:::exam-lens 시험 핵심 포인트
- 무결성 검증과 불변 보존과 함께 위임 관리 아래 중앙 로깅합니다.
- SCP, Block Public Access 및 엔드포인트 정책으로 부준수 상태를 막습니다.
- 백업과 로그를 포함해 모든 데이터 복사본을 거주로 거버넌스합니다.
- Config, Security Hub 및 Audit Manager 증거로 제어를 증명합니다.
- 보상 제어를 갖춘 기록 만료 면제로 예외를 처리합니다.
:::

## 요약

- 중앙 트레일은 워크로드 계정 침해를 견딥니다.
- 예방, 탐지 및 증거는 세 개의 별도 계층입니다.
- 거주는 주 지점만이 아니라 데이터 모든 복사본을 포함합니다.
- 데이터 이벤트는 비용 제어를 위해 민감 스토어로 범위 지정합니다.
- 보존은 감사 창을 커버해야 합니다. 그렇지 않으면 증거가 사라집니다.
