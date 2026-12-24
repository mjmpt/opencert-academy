---
id: clf-l-1.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.4]
lang: ko
title: "AWS cloud economics와 총소유비용"
summary: "TCO, license, right-sizing, automation, purchase commitment를 workload 근거로 비교합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/how-aws-pricing-works/key-principles.html
    title: "Key principles (How AWS Pricing Works whitepaper)"
    checked: 2026-11-24
    expect: ["three fundamental drivers of cost with aws: compute, storage, and outbound data transfer"]
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/six-advantages-of-cloud-computing.html
    title: "Six advantages of cloud computing (Overview of Amazon Web Services whitepaper)"
    checked: 2026-11-24
    expect: ["Trade fixed expense for variable expense"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-purchasing-options.html
    title: "Amazon EC2 billing and purchasing options (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Dedicated Hosts"]
  - url: https://docs.aws.amazon.com/pricing-calculator/latest/userguide/what-is-pricing-calculator.html
    title: "What is AWS Pricing Calculator? (AWS Pricing Calculator User Guide)"
    checked: 2026-12-24
    expect: ["cost estimates"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/dedicated-hosts-overview.html
    title: "Amazon EC2 Dedicated Hosts and license eligibility (AWS documentation)"
    checked: 2026-12-24
    expect: ["per-socket, per-core, or per-VM", "subject to your license terms"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief CFO의 5년 TCO 과제
CFO는 5년 동안 직접 운영과 AWS 운영의 총비용을 비교해 달라고 요청했습니다. 계산에는 license, 유지보수, utilization, 잔여 storage/network 비용과 구매 commitment를 포함합니다.
:::

한 제조 회사가 5년짜리 예산 두 가지를 비교합니다. 온프레미스 예산에는 서버 교체, 새 스토리지 어레이, 전력, 냉각, 랙 공간, 그리고 주의 절반을 하드웨어에 쓰는 엔지니어 두 명이 포함되어 있습니다. 가격 계산기로 만든 AWS 견적에는 컴퓨팅, 스토리지, 데이터 전송에 대한 월별 항목이 있습니다. CFO는 AWS 견적이 더 저렴해 보이지만 빠진 항목이 있을 것이라고 의심합니다. 또한 회사가 가진 기존 데이터베이스 라이선스를 옮길 수 있는지도 궁금해합니다. 그녀는 IT 관리자에게 어떤 숫자가 서로 비교 가능한지, 각 쪽이 무엇을 숨기고 있는지, 이전 후에 AWS 청구 금액이 계속 늘지 않게 하려면 어떻게 해야 하는지 묻습니다.

## 알아야 할 핵심 내용

### 고정 비용과 변동 비용

- **고정 비용(온프레미스)**: 하드웨어를 미리 구매하고, 사용 여부와 관계없이 그 비용을 냅니다. 예상 피크에 여유분을 더해 크기를 정하므로, 연중 대부분은 일부 용량이 놀고 있습니다.
- **변동 비용(AWS)**: 사용한 초, 시간, 요청, GB 단위로 비용을 냅니다. 사용량이 줄면 청구 금액도 줄어듭니다.

고정 비용은 흔히 **자본 지출(CapEx)**입니다. 여러 해에 걸쳐 감가상각하는 자산을 구매하는 비용이기 때문입니다. 클라우드 비용은 보통 **운영 비용(OpEx)**이며, 운영 예산에서 사용한 만큼 지불합니다. 이 전환은 재무 계획 방식을 바꿉니다. 이제 청구 금액이 사업과 함께 움직이기 때문입니다.

### AWS 청구 금액을 결정하는 요소

How AWS Pricing Works 백서는 비용을 결정하는 기본 요소 세 가지를 **컴퓨팅**, **스토리지**, **외부 데이터 전송**이라고 밝힙니다. 인터넷에서 들어오는 데이터 전송은 일반적으로 요금이 없습니다. 인터넷으로 나가는 데이터는 GB 단위로 요금이 부과됩니다. 그 밖의 대부분의 요금은 이 세 가지의 변형입니다. 예를 들어 API 요청이나 데이터베이스의 프로비저닝된 처리량 같은 것입니다.

### 총소유비용(TCO)

공정한 비교는 **총소유비용(TCO)**을 봐야 합니다. 온프레미스에서는 많은 비용이 서버 견적서에 나타나지 않습니다.

| 비용 항목 | 온프레미스 | AWS |
|---|---|---|
| 서버 및 스토리지 하드웨어 | 선불로 구매하고 몇 년마다 교체 | 시간 단위 또는 GB 단위 가격에 포함 |
| 데이터 센터 공간, 전력, 냉각 | 임대료와 공과금 | 포함 |
| 물리적 보안 | 경비원, 출입 카드, 카메라 | 포함(AWS 책임) |
| 하드웨어 유지 보수 계약 | 매년 | 필요 없음 |
| 랙 설치, 케이블 작업, 디스크 교체에 쓰는 직원 시간 | 실제로 발생하지만 흔히 보이지 않음 | 더 가치 있는 일로 이동 |
| 소프트웨어 라이선스 | 별도 구매 | 자체 라이선스 사용 또는 라이선스 포함 |
| 운영 체제 패치, 애플리케이션 작업 | 직원이 담당 | EC2에서는 여전히 고객 책임이며, 관리형 서비스를 쓰면 줄어듭니다 |

직원 시간은 가장 자주 빠지는 항목입니다. 엔지니어 두 명이 주의 절반을 하드웨어에 쓴다면, 누군가 적어 두지 않는 한 AWS 견적에는 절감액으로 나타나지 않는 정규직 인건비 한 명분이 있는 셈입니다.

### 라이선스 전략

- **자체 라이선스 가져오기(BYOL)**: 라이선스 약관이 허용한다면, 이미 가진 라이선스를 AWS에서 사용합니다. 일부 라이선스는 물리적 소켓이나 코어 수에 묶여 있습니다. **Dedicated Hosts**는 소켓과 코어를 볼 수 있는 물리 서버를 여러분만 쓰도록 제공하므로, 이런 약관을 충족하는 데 도움이 됩니다.
- **라이선스 포함**: 시간당 가격에 라이선스가 이미 포함되어 있습니다. 예를 들어 Amazon EC2의 Windows Server나 Amazon RDS의 일부 데이터베이스 엔진이 그렇습니다. 라이선스 수를 추적할 필요가 없고, 리소스가 실행되는 동안에만 비용을 냅니다.

어느 쪽이 더 저렴한지는 이미 가진 라이선스와 그 약관에 따라 다릅니다. 시험에서는 두 가지 선택지가 모두 존재한다는 것과, BYOL에서 Dedicated Hosts가 중요한 이유를 알아야 합니다.

### 적정 규모화

**적정 규모화**는 리소스의 크기와 유형을 실제 워크로드에 맞추는 것입니다. 큰 인스턴스에서 평균 CPU 사용률이 8퍼센트인 서버는 지불하는 비용의 대부분을 낭비합니다. 클라우드에서는 중지 후 시작하는 방식으로 인스턴스 유형을 바꿀 수 있으므로, 적정 규모화는 하드웨어 프로젝트가 아니라 일상적인 작업입니다. AWS Compute Optimizer와 AWS Cost Explorer의 권장 사항은 부하에 비해 큰 인스턴스를 보여 줍니다.

### 자동화와 관리형 서비스

- **자동화**는 아무도 쓰지 않을 때 리소스를 끄는 방식으로 돈을 절약합니다. 오후 7시에 멈추고 오전 7시에 시작하는 개발 환경은 일주일 시간의 약 절반만 실행됩니다.
- **AWS CloudFormation을 쓰는 코드형 인프라(IaC)**를 사용하면 프로젝트 후 테스트 환경 전체를 삭제했다가 나중에 다시 만들 수 있으므로, 그 사이에는 비용을 내지 않습니다.
- **Amazon RDS, Amazon ECS on AWS Fargate, AWS Lambda** 같은 관리형 서비스는 패치, 백업, 서버 관리를 팀에서 덜어 줍니다. 시간당 가격은 기본 EC2 인스턴스보다 높을 수 있지만, 직원 시간을 계산에 넣으면 총비용은 흔히 더 낮습니다.

## 실무 작동 방식

IT 관리자는 양쪽이 같은 항목을 계산하도록 비교표를 다시 만듭니다.

```text
Five-year comparison (planning units, not list prices)

On premises
  Hardware refresh (year 1)          400
  Storage array (year 1)             150
  Power, cooling, space (5 years)    250
  Maintenance contracts (5 years)    100
  Staff time on hardware (5 years)   300
  Total                             1200

AWS (after right-sizing)
  Compute, steady workloads          380
  Compute, dev/test (stopped nights)  90
  Storage                            140
  Outbound data transfer              60
  Managed database (patching moved)  180
  Total                              850

Not in either total: application support staff (same on both sides)
```

### AWS 수치를 믿을 만하게 만드는 단계

1. **크기를 정하기 전에 측정하기.** 팀은 현재 서버에서 4주 동안 CPU와 메모리 데이터를 수집합니다. 대부분은 20퍼센트 아래에서 돌아가므로, AWS 견적은 1대1 복제본보다 더 작은 인스턴스 유형을 사용합니다.
2. **안정적인 사용과 가변적인 사용 나누기.** ERP 서버는 매시간 돌아가므로, 나중에 Savings Plan 대상으로 적합합니다. 테스트 서버에는 중지 일정을 설정합니다.
3. **제품별로 라이선스 결정하기.** 데이터베이스 라이선스는 코어 단위이므로, 팀은 Dedicated Hosts의 BYOL과 라이선스 포함 Amazon RDS를 비교합니다. 운영 체제 라이선스는 라이선스 포함으로 전환합니다.
4. **외부 데이터 세기.** 회사는 매일 공급업체에 도면을 보내므로, 견적에 외부 데이터 전송을 포함합니다. 초안에는 이 항목이 빠져 있었습니다.
5. **매달 검토하기.** 이전 후에는 매달 Cost Explorer와 Compute Optimizer를 확인하고, 유휴 리소스마다 이를 설명하거나 제거할 담당자를 둡니다.

## 흔한 실수

- **서버 견적과 AWS 견적을 비교하기.** 총소유비용으로 비교합니다. 공간, 전력, 유지 보수, 직원 시간은 온프레미스 쪽에 넣어야 합니다.
- **서버 크기를 1대1로 복사하기.** 온프레미스 서버는 피크와 성장을 기준으로 크기가 정해집니다. 실제 사용량을 측정하고 적정 규모화하세요.
- **외부 데이터 전송을 잊기.** 들어오는 데이터는 일반적으로 무료이며, 인터넷으로 나가는 데이터는 비용을 발생시키는 요인입니다.
- **BYOL이 항상 더 저렴하다고 가정하기.** 일부 라이선스는 Dedicated Hosts가 필요하거나 클라우드 전용 약관이 있습니다. 라이선스 포함이 더 단순하고 저렴할 수 있습니다.
- **운영 환경이 아닌 리소스를 밤새 켜 두기.** 사용하지 않는 환경을 일정에 따라 끄고 삭제하는 것은 가장 쉽게 얻는 절감 방법 중 하나입니다.

## 시험 핵심 포인트

- 고정 비용과 변동 비용의 차이, 그리고 CapEx에서 OpEx로의 전환을 설명합니다.
- 이전 후 사라지거나 옮겨 가는 비용을 식별합니다. 데이터 센터와 하드웨어 담당 직원의 비용을 포함합니다.
- 세 가지 주요 비용 요인인 컴퓨팅, 스토리지, 외부 데이터 전송을 압니다.
- BYOL, 라이선스 포함, 소켓 또는 코어 단위 라이선스를 위한 Dedicated Hosts의 역할을 알아봅니다.
- 적정 규모화, 자동화, 관리형 서비스가 비용을 줄이는 방식을 설명합니다.

## 요약

- 온프레미스는 대부분 선불로 내는 고정 비용이며, AWS는 사용한 만큼 내는 변동 비용입니다.
- AWS 청구 금액의 대부분은 컴퓨팅, 스토리지, 외부 데이터 전송에서 발생합니다.
- 공정한 비교는 직원 시간을 포함한 총소유비용을 계산합니다.
- BYOL과 라이선스 포함은 모두 선택지이며, Dedicated Hosts는 소켓 기반 라이선스를 지원합니다.
- 적정 규모화, 일정, 코드형 인프라(IaC), 관리형 서비스는 청구 금액을 실제 사용량에 맞춰 줍니다.

## 명시적 가정으로 calculator estimate 만들기

5년 TCO에는 EC2 compute만 넣지 않습니다. storage, backup, data transfer, support, software license, 운영 인력, 기존 facility 종료 비용을 같은 기간과 통화로 비교합니다. usage profile은 월평균뿐 아니라 peak, idle, growth를 나눠 기록합니다. AWS Pricing Calculator 결과는 입력 가정에 대한 estimate이며 invoice guarantee가 아닙니다.

purchase commitment는 예측 가능한 baseline usage에만 맞춥니다. utilization/coverage를 매달 점검하고 workload가 사라지거나 Region/family가 달라질 경우 잔여 commitment를 표시합니다. BYOL license가 physical socket/core에 묶인 경우 Dedicated Host의 host-level visibility/placement가 필요한지 license terms로 확인합니다. Dedicated Instance는 동일 제어를 자동 제공하지 않습니다.
:::predict 확인 전 예측: legacy database license가 물리 socket/core에 엄격히 묶여 있습니다. AWS에서 BYOL을 적용할 때 어떤 EC2 purchase option을 검토해야 하나요?
**Dedicated Hosts**를 검토합니다. 물리 host 수준의 가시성과 배치를 제공하지만, license 약관과 AWS 적용 조건을 별도로 확인해야 합니다.
:::
:::warning cloud economics 함정
- AWS 전환이 자동으로 비용을 절감한다고 가정하지 않습니다.
- commitment는 월 청구액 상한이 아니며, 미사용 commitment와 storage/network 비용이 남을 수 있습니다.
:::
:::exam-lens CLF-C02 objective clf-1.4
TCO에는 compute 외 비용과 운영 가정을 포함하고, BYOL/tenancy 조건을 purchase option과 연결합니다.
:::
