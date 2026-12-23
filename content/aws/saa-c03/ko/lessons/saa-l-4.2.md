---
id: saa-l-4.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.2]
lang: ko
title: "비용 최적화 컴퓨팅: 구매 옵션, Spot, Savings Plans 및 right-sizing"
summary: "측정된 수요 프로필로 EC2 구매 옵션을 선택하고 가격 약정과 용량 보장을 구분합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/plan-types.html
    title: "AWS Savings Plans types"
    checked: 2026-12-23
    expect: ["compute savings plans", "ec2 instance savings plans", "fargate"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/ce-sp-usingPR.html
    title: "Using the Savings Plans utilization report"
    checked: 2026-12-23
    expect: ["utilization", "commitment"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ce/get-savings-plans-utilization.html
    title: "AWS CLI reference: get-savings-plans-utilization"
    checked: 2026-12-23
    expect: ["--time-period", "usedcommitment"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/spot-instance-termination-notices.html
    title: "Spot Instance interruption notices"
    checked: 2026-12-23
    expect: ["two minutes", "hibernation"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-reserved-instances.html
    title: "Reserved Instances for Amazon EC2 overview"
    checked: 2026-12-23
    expect: ["billing discount", "reserved instances"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-capacity-reservations.html
    title: "Amazon EC2 On-Demand Capacity Reservations"
    checked: 2026-12-23
    expect: ["availability zone", "capacity reservation"]
  - url: https://docs.aws.amazon.com/compute-optimizer/latest/ug/what-is-compute-optimizer.html
    title: "What is AWS Compute Optimizer?"
    checked: 2026-12-23
    expect: ["recommendations", "utilization metrics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 세 가지 컴퓨팅 workload의 비용이 한 청구서에 보입니다
출판사는 EC2 web 플릿을 일주일 내내 실행하고 책 출시 때 worker를 추가하며 checkpoint부터 다시 시작할 수 있는 render job을 실행합니다. staging 플릿은 사용자가 없는 밤에도 실행됩니다. 재무 팀은 어떤 지출에 약정할 수 있고 어떤 비용이 수요에 따라 줄 수 있는지 묻습니다. 운영 티켓은 변경 후에도 출시 트래픽과 렌더링 마감이 유지된다는 증거를 요구합니다.
:::

## 구매 방식을 바꾸기 전에 기준 수요를 측정합니다

각 workload의 시간별 및 월별 사용량을 나열합니다. 안정적이고 적격인 컴퓨팅을 변동 사용량과 분리합니다. AWS Compute Optimizer 권장 사항과 CloudWatch 데이터를 사용해 과대 할당된 리소스를 찾습니다. 항상 지표와 관측 기간을 검토합니다. 월 평균이 낮은 인스턴스라도 매일 한 시간만 발생하는 피크를 처리한다면 크기가 적절할 수 있습니다. 실제 요청 구성으로 피크의 latency, throughput, 리소스 압력을 수집합니다. 팀이 유지할 것으로 예상하는 리소스에 약정을 적용하도록 먼저 workload의 right-sizing을 합니다.

staging 플릿이 정해진 근무 시간에만 서비스를 제공한다면 자동 시작 및 중지 일정을 검토하고 예외별 담당자를 지정합니다. EC2 인스턴스를 중지하면 인스턴스 컴퓨팅 비용은 멈출 수 있지만 EBS volume 같은 다른 리소스 비용은 계속될 수 있습니다. staging은 야간 batch 또는 테스트를 실행해야 할 수도 있습니다. 일정이 이런 작업을 허용하는지 확인하고 시간대를 문서화하며 중요한 테스트를 제때 실행할 수 있는지 검증합니다. 남은 storage와 기타 리소스는 별도로 검토합니다.

| 수요 또는 제약 | 옵션 | 검증 항목 |
|---|---|---|
| 불확실하거나 짧게 실행되는 컴퓨팅 | On-Demand | 실제 시간별 사용과 반복 기준 수요 발생 여부 |
| 인스턴스 family 또는 리전 변경이 예상되는 예측 가능한 비용 | Compute Savings Plans | 시간당 약정에서 적격 지출 및 사용률 |
| 한 리전에서 안정적인 EC2 family 사용 | EC2 Instance Savings Plans | 인스턴스 범위 일치와 계획된 migration의 기준선 영향 |
| 기존 EC2 약정과 구성이 맞음 | 해당 EC2 Reserved Instance | 청구 속성 및 Regional 또는 zonal 여부 |
| 중단을 견딜 수 있는 worker | EC2 Spot Instances | checkpoint 복구와 용량 다양성 |
| 한 AZ의 특정 EC2 속성에 대해 사용 가능한 용량 보장 | 일치하는 On-Demand Capacity Reservation | 가용 용량, 배치, 복구 요건 |

## 가격 할인을 용량 예약과 분리합니다

Compute Savings Plans는 기간 동안 시간당 지출 약정에 따라 적격 EC2, Fargate, Lambda 사용량에 적용됩니다. EC2 Instance Savings Plans는 선택한 인스턴스 family와 리전에 범위가 제한됩니다. 약정 조건과 사용량이 일치하면 플랜의 할인 요율이 적용될 수 있습니다. 적격 사용량이 줄어도 사용하지 않은 약정 부분은 비용으로 남습니다. 출판사가 저수요 시간에도 유지할 것으로 예상하는 기준 사용량부터 모델링한 다음 출시 중 On-Demand 요율로 남는 비용을 비교합니다. 인스턴스 family 또는 리전을 옮길 가능성도 예측에 포함합니다.

Savings Plans는 적격 사용량에 요율을 적용합니다. 복구 상황에서 특정 EC2 구성으로 시작할 수 있어야 한다면 실제 AZ 용량은 별도로 예약합니다. On-Demand Capacity Reservation은 특정 인스턴스 속성을 가진 용량 메커니즘입니다. EC2 Zonal Reserved Instance는 일치하는 범위의 용량 예약을 포함할 수 있지만 Regional Reserved Instance는 특정 AZ의 용량을 예약하지 않고 청구 혜택을 제공합니다. 한 메커니즘으로 다른 메커니즘의 목표를 충족하려 하기 전에 현재 계정 약정, 가용성 요구 사항, 인스턴스 일치 규칙을 확인합니다.

교육용 계산에서 팀이 시간당 10 통화 단위의 약정을 고려하고 한 시간 동안 Savings Plans 요율로 9.8을 사용했다고 가정합니다. 사용률은 98%입니다. 이 수치는 전체 적격 사용량 중 할인된 비율을 나타내지는 않습니다. 후자에는 coverage가 답합니다. 높은 약정 사용률과 함께 상당한 적격 사용량이 On-Demand 요율로 청구될 수 있습니다. 두 보고서를 모두 추적하고 workload별 사용 가정을 추정치와 함께 보관합니다. 더 작은 기준선으로 약정하고 급증분의 일부가 보장되지 않는 것을 의도적으로 수용할 수도 있습니다.

## 실제 보고 기간의 사용률을 읽습니다

[Savings Plans 사용률 가이드](https://docs.aws.amazon.com/savingsplans/latest/userguide/ce-sp-usingPR.html)는 백분율 계산 방법을 설명합니다. [AWS CLI 사용률 참조](https://docs.aws.amazon.com/cli/latest/reference/ce/get-savings-plans-utilization.html)는 기간과 응답 필드를 정의합니다. 아래 읽기 전용 query는 교육용 보고 기간의 집계값을 표시합니다. Cost Explorer 권한이 있는 profile 및 비용 보고 계정을 사용합니다. API의 지원 lookback 기간 안에 있는 완료 기간으로 날짜 경계를 바꿉니다. 시작일은 포함되고 종료일은 제외됩니다.

```bash
aws ce get-savings-plans-utilization \
  --time-period Start=2026-12-01,End=2026-12-08 \
  --query 'Total.Utilization.{Used:UsedCommitment,Unused:UnusedCommitment,Percent:UtilizationPercentage}' \
  --output json
```

선택한 계정의 데이터에 다른 팀과 적용 가능한 모든 AWS 서비스가 포함되는지 기록합니다. 다른 서비스의 지출이 남은 약정 부분을 소비하면서 web workload는 줄었는데 집계가 건강해 보일 수 있습니다. 검토에서 약정이 실제로 무엇을 포함하는지, 그 사용이 지속될지 확인합니다. 같은 보고 범위로 연속 기간을 비교합니다. 이 실습 query는 수치를 읽을 뿐 가격 약정을 만들거나 구매하거나 변경하지 않습니다.

## Spot 중단을 연습하고 결과당 비용을 측정합니다

중지 후 재개할 수 있는 rendering job에 Spot을 사용합니다. durable storage에 checkpoint를 저장하고 교체 인스턴스가 이를 읽을 수 있는지 확인합니다. 일정이 허용하면 호환되는 인스턴스 유형과 용량 pool 범위를 사용해 한 pool의 중단이 전체 대기열을 멈추지 않도록 합니다. EC2는 Spot 인스턴스 중지 또는 종료 전에 보통 2분 전 알림을 보냅니다. 해당 중단 동작에서 hibernation을 선택하면 즉시 시작됩니다. checkpoint 정책이 알림을 제때 받는 것에 의존하지 않게 합니다.

훈련 작업에서 encoding job이 절반 진행된 시점에 worker 하나를 잃는 상황을 시뮬레이션합니다. 다음 worker가 마지막 checkpoint를 복구해 중단 없이 실행한 job과 동일한 최종 output을 만드는지 확인합니다. 작업을 다시 처리하는 시간과 다른 worker를 기다리는 시간을 측정합니다. 재시작이 반복되어 마감이 불가능해지면 단위 요율이 낮아도 적합한 선택이 아닐 수 있습니다. 중단을 견딜 수 없는 요청이나 작업에는 적절한 안정 용량을 유지합니다.

AWS Graviton으로 이전할 때는 절감을 추정하기 전에 애플리케이션 아키텍처와 build dependency를 테스트합니다. Lambda 또는 Fargate로 이전한다면 동일 workload에서 실제 실행 시간, 리소스, 요청 수, 용량 요구 사항을 비교합니다. 서비스 목표와 변경 창을 비교에 포함합니다. 완료한 대표 workload와 그 소비량에 맞춰 확인할 수 있을 때 비용 추정이 유용합니다.

:::exam-lens 예측 가능한 사용, 중단 허용도, 용량 요구 사항을 맞춥니다
실제 안정 사용량을 상용 약정과 비교합니다. 다시 시작할 수 있는 작업에 Spot을 쓰고 동작을 측정합니다. 시나리오에서 특정 AZ의 AWS 용량이 필요하면 해당 용량 보장 메커니즘을 명시적으로 확인합니다.
:::

## 구매 결정을 계약 일정과 비교합니다

현재 애플리케이션 종료일, 계획된 migration, 재무 팀의 승인 예정일을 기록합니다. 겹치는 기간의 보장 사용량을 예측합니다. 이전 환경이 종료된 후 예상 사용률을 다시 계산해 일시적인 migration 급증이 다년 약정을 결정하지 않게 합니다. 재무 약정을 수정하더라도 용량 예약이 필요한 수요가 있다면 메모를 남깁니다.
