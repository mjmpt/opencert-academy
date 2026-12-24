---
id: clf-l-1.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.3]
lang: ko
title: "AWS Cloud Adoption Framework와 migration strategy"
summary: "CAF 관점, 7R migration strategy, migration tool과 단계적 cutover 근거를 설명합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/overview-aws-cloud-adoption-framework/welcome.html
    title: "An Overview of the AWS Cloud Adoption Framework (AWS whitepaper)"
    checked: 2026-11-24
    expect: ["AWS Cloud Adoption Framework (AWS CAF)"]
  - url: https://docs.aws.amazon.com/prescriptive-guidance/latest/large-migration-guide/migration-strategies.html
    title: "Migration strategies (AWS Prescriptive Guidance)"
    checked: 2026-11-24
    expect: ["Rehost", "Replatform", "Refactor", "Retire", "Retain", "Relocate", "Repurchase"]
  - url: https://docs.aws.amazon.com/mgn/latest/ug/what-is-application-migration-service.html
    title: "What is AWS Transform MGN? (AWS documentation)"
    checked: 2026-12-24
    expect: ["continuous block-level replication"]
  - url: https://docs.aws.amazon.com/prescriptive-guidance/latest/transitioning-from-vmware-to-the-aws-cloud/introduction.html
    title: "Transitioning from VMware to the AWS Cloud (AWS Prescriptive Guidance)"
    checked: 2026-12-24
    expect: ["no longer resold by AWS", "available through Broadcom"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 18개월 data center 종료 계획
회사는 18개월 안에 data center를 종료하고, 기존 VMware와 database workload를 단계적으로 AWS로 이동합니다. migration strategy와 service를 workload 특성에 맞춰 선택하고 되돌릴 수 있는 첫 wave를 계획합니다.
:::

한 병원 그룹은 18개월 뒤 계약이 끝나는 오래된 데이터 센터에 서버 220대를 두고 있습니다. 일부 애플리케이션은 연간 라이선스를 쓰는 벤더 패키지입니다. 일부는 Linux에서 실행되는 자체 개발 Java 애플리케이션입니다. VMware 클러스터에서는 작은 가상 머신 약 60대가 돌아갑니다. 몇몇 시스템은 몇 년째 로그인 기록이 없습니다. CIO는 서버만이 아니라 사람, 예산, 위험까지 포함한 마이그레이션 계획을 요청하며, 다음 달 운영위원회 회의 전에 각 애플리케이션을 분명한 범주에 배치해 두기를 원합니다.

## 알아야 할 핵심 내용

### 왜 옮기는가

시험은 이동의 방법만이 아니라 AWS로 옮기는 이점도 이해하기를 요구합니다. AWS는 클라우드 도입의 이점으로 사업 위험 감소, 환경·사회·지배 구조(ESG) 성과 개선, 매출 증가, 운영 효율 향상 등을 꼽습니다. 이 병원의 경우 데이터 센터 계약 종료가 계기이지만, 사업 근거는 새로운 환자 서비스를 더 빨리 제공하고, 장애를 줄이고, 하드웨어에 쓰는 직원 시간을 줄이는 데 있습니다.

### AWS Cloud Adoption Framework (AWS CAF)

**AWS CAF**는 클라우드 전환을 위한 AWS 지침을 **여섯 가지 관점**으로 정리합니다. 각 관점은 역량을 묶고, 자신만의 이해관계자를 가집니다. 기술 측면만 계획한 마이그레이션은 보통 예산, 기술 인력, 거버넌스에서 막힙니다.

| 관점 | 이해관계자 | 예시 고려 사항 |
|---|---|---|
| **비즈니스** | CEO, CFO, 사업 책임자 | 클라우드 지출을 사업 성과와 연결하기 |
| **사람** | HR, 팀 리더, 직원 | 교육, 새로운 역할, 문화, 변화 관리 |
| **거버넌스** | CIO, 프로그램 관리자, 위험 담당자 | 포트폴리오, 예산, 효익 추적, 위험과 규정 준수 |
| **플랫폼** | 아키텍트, 엔지니어 | 랜딩 존, 네트워크, 환경, 패턴 |
| **보안** | CISO, 보안 팀 | ID, 탐지, 데이터 보호, 사고 대응 |
| **운영** | 운영 및 지원 팀 | 모니터링, 장애 처리, 패치, 용량 |

비즈니스, 사람, 거버넌스는 비즈니스 역량입니다. 플랫폼, 보안, 운영은 기술 역량입니다. CAF는 전환 영역(기술, 프로세스, 조직, 제품)과 단계(envision, align, launch, scale)도 설명합니다.

### 일곱 가지 마이그레이션 전략

AWS Prescriptive Guidance는 일곱 가지 일반 마이그레이션 전략을 나열합니다. 흔히 7R이라고 부릅니다. 애플리케이션마다 가치, 비용, 위험을 살펴본 뒤 하나를 고릅니다.

| 전략 | 일어나는 일 | 일반적인 노력 |
|---|---|---|
| **Rehost** (lift and shift) | 서버를 그대로 Amazon EC2로 옮깁니다 | 낮음. 가장 빠른 경로 |
| **Relocate** | VM을 바꾸지 않고 VMware 환경 전체를 VMware Cloud on AWS로 옮깁니다 | 낮음 |
| **Replatform** (lift and reshape) | 관리형 서비스를 쓰도록 작은 변경을 합니다. 예를 들어 Amazon RDS의 데이터베이스를 씁니다 | 중간 |
| **Refactor** (re-architect) | 서버리스나 컨테이너 같은 클라우드 네이티브 기능을 쓰도록 애플리케이션을 다시 설계합니다 | 높음. 장기적으로 가장 큰 이익 |
| **Repurchase** (drop and shop) | 애플리케이션을 SaaS 제품으로 대체합니다 | 중간. 라이선스와 데이터를 옮겨야 함 |
| **Retain** (revisit) | 의존 관계나 최근 투자 때문에, 당분간 현재 위치에 둡니다 | 지금은 없음 |
| **Retire** | 아무도 쓰지 않으므로 끕니다 | 가장 낮음. 즉시 비용을 절감함 |

### 워크로드와 데이터를 옮기는 서비스

- **AWS Transform MGN**(이전 이름은 AWS Application Migration Service)은 원본 서버를 AWS로 블록 수준에서 지속적으로 복제합니다. 테스트 인스턴스를 시작해 확인한 뒤 전환합니다. Rehost의 대표 서비스입니다. 오래된 학습 자료는 이전 이름을 씁니다.
- **AWS Database Migration Service(AWS DMS)**는 같은 엔진 또는 다른 엔진 사이에서 다운타임을 최소화하며 데이터베이스를 옮깁니다. 이동 중에도 원본은 계속 온라인 상태입니다.
- **AWS DataSync**는 온프레미스 스토리지의 파일 데이터를 네트워크를 통해 Amazon S3나 Amazon EFS 같은 AWS 스토리지 서비스로 복사합니다.

## 실무 작동 방식

마이그레이션 리드는 탐색 작업을 진행하고, 220대 서버를 포트폴리오 시트에 분류합니다.

```text
애플리케이션 포트폴리오 (서버 220대)

분류         수량   예시                                도구
Retire         18   오래된 보고 서버, 로그인 기록 없음        없음, 먼저 데이터 보관
Retain          6   현장 장비에 연결된 실험실 시스템           유지, 2년 차에 재검토
Relocate       60   VMware 클러스터 (소형 VM)                 VMware Cloud on AWS
Rehost         92   Linux에서 실행되는 자체 개발 Java 앱       AWS Transform MGN
Replatform     24   직접 관리하는 PostgreSQL 서버              Amazon RDS, AWS DMS
Repurchase     12   오래된 이메일 및 HR 패키지                 SaaS 제품
Refactor        8   예약 API                                  서버리스 재설계, 2단계

웨이브 계획
  웨이브 1: Retire (라이선스와 랙 공간 확보)
  웨이브 2: Rehost 및 Relocate (계약 기한 충족)
  웨이브 3: Replatform 및 Repurchase
  웨이브 4: 데이터 센터 철수 후 Refactor
```

### Rehost한 서버의 전환

각 Java 서버에 팀은 복제 에이전트를 설치합니다. AWS Transform MGN은 디스크를 대상 계정의 스테이징 영역에 지속적으로 복사합니다. 팀은 테스트 인스턴스를 시작하고 애플리케이션을 확인한 뒤, 변경 기간에 전환을 예약합니다. 전환 시점에는 복제가 따라잡고, 팀은 최종 인스턴스를 시작하고, DNS를 업데이트하며, 원본 서버는 롤백 기간 동안 꺼 두되 그대로 보존합니다.

### 사람 쪽 준비하기

사람 관점을 따라 HR과 팀 리더는 2차 웨이브 전에 운영 직원의 교육을 계획합니다. 거버넌스 관점은 웨이브마다 예산을 정하고, 패치 작업에서 절약되는 시간처럼 추적할 효익을 설정합니다. 보안 관점은 첫 서버를 옮기기 전에 계정 구조와 로깅을 정의합니다. 이것이 CIO가 말한 "서버만이 아니라"는 의미입니다.

## 흔한 실수

- **무엇이든 기본적으로 Rehost하기.** Rehost는 빠르지만, 일부 애플리케이션은 폐기하거나 대체하는 편이 더 많은 비용을 절감합니다.
- **Relocate와 Rehost를 혼동하기.** Relocate는 VM을 건드리지 않고 VMware 환경 전체를 VMware Cloud on AWS로 옮깁니다. Rehost는 개별 서버를 EC2로 옮깁니다.
- **기술 관점만 계획하기.** 교육을 빠뜨리고 예산 책임자가 없으면, 기술 문제만큼이나 자주 마이그레이션이 멈춥니다.
- **마이그레이션 서비스를 혼동하기.** 서버 복제는 AWS Transform MGN입니다. 데이터베이스는 AWS DMS입니다. 네트워크를 통한 파일 데이터는 AWS DataSync입니다.
- **Retain을 잊기.** 애플리케이션을 당분간 온프레미스에 두는 것은 유효하고 문서화된 결정입니다.

## 시험 핵심 포인트

- AWS CAF의 여섯 가지 관점 이름을 말하고, 비즈니스 관점과 기술 관점을 구분합니다.
- 짧은 설명을 일곱 가지 마이그레이션 전략 중 하나와 연결합니다.
- AWS가 나열하는 클라우드 도입 이점, 예를 들어 낮은 사업 위험과 더 나은 운영 효율을 알아봅니다.
- 서버, 데이터베이스, 파일 데이터를 옮기는 알맞은 서비스를 고릅니다.
- 사람 관점은 교육, 역할, 변화 관리를 다룬다는 점을 알아 둡니다.

## 요약

- AWS CAF는 도입 지침을 비즈니스, 사람, 거버넌스, 플랫폼, 보안, 운영의 여섯 가지 관점으로 묶습니다.
- 일곱 가지 전략은 Rehost, Relocate, Replatform, Refactor, Repurchase, Retain, Retire입니다.
- 각 애플리케이션은 가치, 노력, 위험을 살펴본 뒤 고유한 전략을 받습니다.
- AWS Transform MGN은 블록 수준의 지속적 복제로 서버를 Rehost하고, AWS DMS는 다운타임을 거의 두지 않고 데이터베이스를 옮깁니다.
- 마이그레이션 계획은 서버뿐 아니라 사람, 예산, 거버넌스도 포함합니다.

## 첫 migration wave를 되돌릴 수 있게 구성하기

먼저 dependency, owner, data classification, downtime 허용치, rollback trigger를 inventory합니다. VMware guest와 application 변경 없이 이동하면 rehost, application을 cloud 환경에 맞게 바꾸면 replatform/refactor와 구분합니다. database engine을 MySQL에서 RDS MySQL로 바꾸지 않는 이동은 replatform으로 단정하지 말고 actual change를 기준으로 분류합니다. rehearsal에서 data count, cutover duration, DNS TTL, application health를 기록하고 실패하면 source를 authoritative로 유지합니다.
:::predict 확인 전 예측: VMware cluster를 guest OS/app 변경 없이 VMware Cloud on AWS로 옮기고, self-managed MySQL을 code 변경 없이 Amazon RDS로 옮깁니다. 각 migration은 어떤 7R인가요?
첫 사례는 **Relocate**, 두 번째는 engine과 app을 그대로 두고 관리형 DB로 옮기는 조건에 따라 **Replatform**인지 실제 변경 범위를 확인해야 합니다.
:::
:::warning migration 전략 함정
- workload를 옮긴다는 사실만으로 rehost와 relocate를 혼동하지 않습니다.
- cutover rehearsal, data validation, rollback owner 없이 production DNS를 전환하지 않습니다.
:::
:::exam-lens CLF-C02 objective clf-1.3
CAF 관점, 7R 전략, migration service와 cutover 근거를 workload 요구에 연결합니다.
:::
