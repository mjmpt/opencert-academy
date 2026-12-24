---
id: clf-l-4.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.1]
lang: ko
title: "AWS pricing option과 workload risk"
summary: "Savings Plans, Spot interruption, capacity reservation, tenancy와 residual cost를 비교합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-purchasing-options.html
    title: "Amazon EC2 billing and purchasing options (AWS documentation)"
    checked: 2026-12-24
    expect: ["On-Demand Instances", "Spot Instances", "Dedicated Hosts", "Reserved Instances", "Savings Plans", "Capacity Reservations"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/what-is-savings-plans.html
    title: "What are Savings Plans? (AWS documentation)"
    checked: 2026-12-24
    expect: ["one or three year period", "All upfront", "Partial upfront", "No upfront"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/concepts-reserved-instances-application.html
    title: "How billing works with Reserved Instances (AWS documentation)"
    checked: 2026-12-24
    expect: ["pay for the entire term", "upfront, partially upfront, or monthly"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["capacity reservations", "pricing models"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/spot-instance-termination-notices.html
    title: "EC2 Spot Instance interruption notices (AWS documentation)"
    checked: 2026-12-24
    expect: ["two-minute warning", "hibernation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief video analytics compute 갱신
동영상 분석 team은 API, 중단 가능한 encoding batch, 특정 AZ의 demo capacity, 물리 socket license DB를 운영합니다. 요금 할인, capacity 보장, interruption 위험, license 통제를 분리해 구매안을 검토합니다.
:::

한 비디오 분석 스타트업은 네 종류의 컴퓨팅을 사용하고 있으며, 청구액이 매출보다 빠르게 늘고 있습니다. 웹 API는 1년 내내 매 시간 일정한 부하로 실행됩니다. 야간 배치 작업은 영상을 처리하며, 중단되면 다시 시작할 수 있고, 끝나는 시간은 그때그때 다릅니다. 라이선스가 걸린 데이터베이스는 소켓 수를 기준으로 라이선스가 계산되므로 물리 서버가 필요합니다. 회사는 1년에 두 번 대규모 고객 데모를 진행하며, 데모 날에는 한 가용 영역에 용량이 반드시 있어야 합니다. 재무 책임자가 티켓을 엽니다. "워크로드마다 여전히 동작하는 가장 저렴한 옵션은 무엇이며, 무엇을 약정해야 하는가?"

## 알아야 할 핵심 내용

### 컴퓨팅 구매 옵션

| 옵션 | 동작 방식 | 약정 | 적합한 용도 |
|---|---|---|---|
| **온디맨드 인스턴스** | 실행한 만큼 초 단위 또는 시간 단위로 지불합니다 | 없음 | 짧거나 예측할 수 없거나 새로운 워크로드, 테스트 |
| **Savings Plans** | 1년 또는 3년 동안 시간당 일정 금액의 컴퓨팅 사용을 약정하고, 더 낮은 요금을 받습니다 | 1년 또는 3년 | 인스턴스 유형이나 서비스가 바뀔 수 있는 꾸준한 사용 |
| **예약 인스턴스(RI)** | 1년 또는 3년 동안 리전 또는 AZ에서 특정 인스턴스 구성을 약정합니다 | 1년 또는 3년 | 알려진 인스턴스 유형을 꾸준히 사용하는 경우. RDS 및 기타 서비스에도 제공 |
| **스팟 인스턴스** | 남는 EC2 용량을 큰 할인가에 사용합니다. AWS는 용량을 회수할 수 있으며 중단 알림은 최선 노력 방식이므로 특정 선행 시간을 보장하지 않습니다 | 없음 | 장애를 견딜 수 있고 유연한 작업: 배치, CI 빌드, 렌더링, 분석 |
| **전용 호스트** | 소켓과 코어를 확인할 수 있는, 전체를 나만 쓰는 물리 서버입니다 | 온디맨드 또는 예약 | 소켓 또는 코어 단위 라이선스, 규정 준수 |
| **전용 인스턴스** | 다른 고객과 공유하지 않는 하드웨어에서 실행되며, 호스트 수준의 제어는 없습니다 | 온디맨드 또는 예약 | 라이선스 요구는 없지만 격리가 필요한 경우 |
| **온디맨드 용량 예약** | 특정 AZ에 원하는 기간만큼 용량을 예약하며, 온디맨드 요금으로 청구됩니다 | 없음. 언제든 취소할 수 있습니다 | 이벤트나 복구 계획을 위해 보장된 용량 |

### Savings Plans 자세히 알아보기

Savings Plans에는 여러 유형이 있습니다. 이 시험에서 중요한 것은 두 가지입니다.

- **Compute Savings Plans**는 인스턴스 패밀리, 크기, AZ, 리전, 운영 체제와 관계없이 EC2 사용에 적용되며, AWS Fargate와 AWS Lambda에도 적용됩니다. 가장 유연합니다.
- **EC2 Instance Savings Plans**는 한 리전의 인스턴스 패밀리 하나에 적용됩니다. 유연성은 낮은 대신 더 큰 할인을 제공합니다.

시간당 지출 금액을 약정합니다. 예를 들어 컴퓨팅에 시간당 10달러를 쓰겠다고 약정할 수 있습니다. 그 금액까지 사용하면 할인된 요금이 적용되고, 그 이상 사용한 부분은 온디맨드로 청구됩니다.

### 선결제 옵션

Savings Plans와 예약 인스턴스는 **전액 선결제**, **부분 선결제**, **선결제 없음** 옵션을 제공합니다. 선결제 금액이 많을수록 할인이 커집니다. 3년 약정은 1년 약정보다 할인이 큽니다.

### AWS Organizations에서 할인 공유하기

AWS Organizations의 통합 결제에서는 한 계정에서 구매한 예약 인스턴스와 Savings Plans의 할인이 같은 조직의 다른 계정에서 일치하는 사용량에 적용될 수 있습니다. 관리 계정은 특정 계정에 대해 공유를 끌 수 있습니다. 이렇게 하면 중앙 팀이 회사 전체를 위한 약정을 구매할 수 있습니다.

### 데이터 전송 요금

| 트래픽 | 일반적인 요금 |
|---|---|
| **인터넷에서 AWS로 들어오는 트래픽(인바운드)** | 일반적으로 무료 |
| **AWS에서 인터넷으로 나가는 트래픽(아웃바운드)** | GB 단위로 청구되며, 사용량이 많을수록 GB당 요금이 낮아집니다 |
| **리전 간** | GB 단위로 청구됩니다 |
| **한 리전 안의 가용 영역 간** | 많은 서비스에서 청구됩니다 |
| **프라이빗 IP를 사용하는 한 AZ 안** | 대개 무료입니다 |

아웃바운드 데이터 전송은 컴퓨팅, 스토리지와 함께 가장 큰 세 가지 비용 요인 중 하나입니다. Amazon CloudFront를 사용하면 사용자에게 콘텐츠를 제공하는 비용을 낮출 수 있습니다.

### 스토리지 요금

스토리지는 주로 GB-월 단위로 가격이 책정됩니다. 저렴한 클래스는 낮은 스토리지 가격을 얻는 대신 검색 요금, 최소 보관 기간, 또는 느린 접근을 감수하게 합니다. S3 Standard는 S3 Glacier Deep Archive보다 GB당 비용이 높지만 검색 요금이 없습니다. EBS 볼륨 유형은 성능에 따라 가격이 다르며, 프로비저닝된 IOPS는 비용을 더합니다. S3 PUT 및 GET 호출 같은 요청에도 요금이 부과됩니다.

## 실무 작동 방식

재무 책임자와 아키텍트가 워크로드를 하나씩 검토합니다.

Workload                 Pattern                       Choice
Web API                  24x7, steady, may move to     Compute Savings Plan, 1 year,
                         containers next year          no upfront, sized to the baseline
Nightly batch            Interruptible, flexible       Spot Instances, several instance
                         start and finish              types, job checkpoints progress
Licensed database        Per-socket license            Dedicated Host
Demo days                Must have capacity in one AZ  On-Demand Capacity Reservation for
                         two days a year               the demo window, then cancel
Anything above baseline  Peaks, tests                  On-Demand

### Savings Plans 규모 정하기

아키텍트는 Billing and Cost Management 콘솔에서 Savings Plans 추천을 엽니다. 최근 30일을 기준으로 시간당 약정 금액을 제안하고 예상 절감액을 보여 줍니다. 팀은 꾸준한 기준선보다 약간 적게 약정해서 약정한 금액이 모두 사용되도록 하고, 피크 시간에는 온디맨드로 실행합니다.

### 스팟을 안전하게 사용하기

배치 작업은 영상 파일 하나를 처리할 때마다 진행 상황을 저장합니다. AWS가 Spot 인스턴스를 회수할 때 중단 알림을 받을 수 있지만 정해진 완료 시간을 보장하지는 않습니다. 작업은 알림에 의존하지 말고 짧은 구간마다 checkpoint를 저장하여 중단 뒤 마지막 완료 지점부터 재개해야 합니다. 여러 인스턴스 유형을 사용하면 남는 용량을 확보할 가능성이 높아집니다.

### 청구액 비교

Monthly compute, planning units
                     Before (all On-Demand)   After
Web API                      100                 72   (Savings Plan)
Nightly batch                 60                 18   (Spot)
Licensed database             40                 40   (Dedicated Host, needed)
Demo capacity                  0                  3   (reservation, 2 days)
Total                        200                133

## 흔한 실수

- **중단 가능한 배치 작업을 온디맨드로 실행하는 것.** 스팟은 큰 할인을 받으며 이런 작업을 위해 만들어졌습니다.
- **중단할 수 없는 운영 데이터베이스를 스팟에 두는 것.** Spot 용량은 회수될 수 있습니다. 중단 알림은 최선 노력 방식이므로 고정된 선행 시간을 전제로 해서는 안 됩니다.
- **꾸준한 사용량보다 큰 약정을 구매하는 것.** 사용하지 않은 약정도 계속 청구되므로, 규모는 기준선에 맞추십시오.
- **전용 호스트와 전용 인스턴스를 혼동하는 것.** 라이선스에 필요한 소켓과 코어 가시성을 제공하는 것은 전용 호스트뿐입니다.
- **용량 예약을 할인으로 생각하는 것.** 용량 예약은 온디맨드 요금으로 용량을 보장합니다. 할인을 받으려면 Savings Plan과 함께 사용하십시오.

## 시험 핵심 포인트

- 설명된 워크로드에 맞춰 온디맨드, Savings Plans, 예약 인스턴스, 스팟, 전용 호스트, 전용 인스턴스, 용량 예약 중에서 고릅니다.
- 1년과 3년 약정 기간 및 선결제 옵션을 알아 둡니다.
- AWS Organizations에서 계정 사이에 할인이 어떻게 공유되는지 설명합니다.
- 데이터 전송 요금을 설명합니다. 인바운드는 대개 무료이고, 아웃바운드와 리전 간 전송은 요금이 부과됩니다.
- 스토리지 클래스가 스토리지 가격과 검색 비용 및 속도를 맞바꾼다는 점을 이해합니다.

## 요약

- 온디맨드는 약정이 없으며, Savings Plans와 예약 인스턴스는 1년 또는 3년 약정을 대가로 더 낮은 요금을 제공합니다.
- Compute Savings Plans는 가장 유연하며 Fargate와 Lambda에도 적용됩니다.
- 스팟은 중단 가능한 작업에 가장 저렴하며, Spot interruption notice는 best-effort이며 고정된 선행 시간을 보장하지 않습니다. Hibernation은 알림이 발행되면 즉시 시작될 수 있습니다.
- 전용 호스트는 소켓 단위 라이선스를 지원하고, 용량 예약은 AZ의 용량을 보장합니다.
- 인바운드 데이터는 대개 무료이고, 아웃바운드와 리전 간 전송은 요금이 부과되며, 스토리지 가격은 클래스에 따라 다릅니다.

## Spot을 interruption 정책으로 다루기

Spot은 spare EC2 capacity를 할인된 변동 요금으로 사용할 수 있지만 AWS가 instance를 interrupt할 수 있습니다. encoding queue는 짧은 segment마다 checkpoint를 저장하고 input manifest를 worker 외부에 보관합니다. 중간 종료 후 output 손상 없이 재시작하고 같은 item을 중복 과금하지 않는지 시험합니다. interruption 시점이 보장된 특정 시간 안에 온다고 가정하지 않습니다. 재시작할 수 없는 workload에는 Spot을 선택하지 않습니다.

pilot에서는 완료 segment, retry 수, resume 시간, checksum을 기록합니다. interruption 후 누락/중복이 생기면 넓은 배포 전에 checkpoint를 수정합니다. deadline 민감 작업에는 승인된 fallback도 정합니다.

## dedicated tenancy와 license 제어 구분

On-Demand Capacity Reservation은 특정 AZ의 capacity를 예약하지만 그 자체가 할인은 아닙니다. Dedicated Instance는 tenancy 분리를 제공하지만 host/socket 정보와 placement 제어가 필요한 BYOL 조건을 자동으로 충족하지 않습니다. Dedicated Host는 물리 server와 socket/core 가시성이 필요한 license를 검토할 때 적합합니다. contract를 확인합니다.
:::predict 확인 전 예측: 20대 On-Demand Capacity Reservation이 40% 할인을 제공하고 Dedicated Instance가 socket license를 충족한다는 제안에서 무엇을 바로잡아야 하나요?
Reservation은 capacity를 보장하려는 수단이지 그 자체로 할인하지 않습니다. Dedicated Instance와 Dedicated Host의 license/host 통제는 같지 않습니다.
:::
:::warning commitment는 청구 상한이 아니다
Savings Plans/RI의 commitment는 미사용이어도 비용이 발생할 수 있고 EBS, data transfer, license/support 비용을 덮지 않습니다. Spot은 중단에 견디는 job에만 사용합니다.
:::
:::exam-lens CLF-C02 objective clf-4.1
On-Demand는 유연성, Savings Plans/RI는 약정 할인, Spot은 interruptible workload, Capacity Reservation은 AZ capacity, Dedicated Host는 host/license 요구에 대응합니다.
:::
