---
id: saa-l-4.2
exam: saa-c03
lang: ko
title: "비용 최적화된 컴퓨팅: 구매 옵션, Spot, Savings Plans 및 적정 크기 조정"
summary: "On-Demand, Savings Plans, Reserved Instances 및 Spot 중에서 선택하고, Compute Optimizer로 적정 크기를 조정하며, Graviton 및 서버리스를 사용하고, 비프로덕션 리소스를 예약 중지하여 EC2 및 컨테이너 컴퓨팅 비용을 절감하는 방법을 알아봅니다."
---

## 시나리오

한 온라인 소매업체가 모두 On-Demand로 120대의 EC2 인스턴스를 실행하고 있습니다. 프로덕션 웹 서버는 큰 인스턴스 유형에서 약 15%의 CPU 사용률로 24시간 가동됩니다. 야간 이미지 처리는 하루 20시간 동안 유휴 상태인 플릿에서 실행됩니다. 개발 및 테스트 환경은 주말 내내 실행됩니다. CFO는 고객 사이트의 성능 저하 없이 이번 분기에 컴퓨팅 지출을 3분의 1로 줄일 것을 아키텍처 팀에 요청했습니다.

## 알아야 할 핵심 내용

### 구매 옵션

| 옵션 | 약정 | 할인 | 최적 용도 |
|---|---|---|---|
| On-Demand | 없음 | 없음 | 단기, 예측 불가능하거나 새로운 워크로드 |
| Savings Plans (Compute) | 시간당 달러($) 지출 1년 또는 3년 약정 | 상당함 | 패밀리 또는 리전과 무관하게 EC2, Fargate 및 Lambda 전반의 안정적 사용 |
| Savings Plans (EC2 Instance) | 단일 리전 내 특정 인스턴스 패밀리 1년 또는 3년 약정 | 더 높음 | 특정 패밀리의 안정적 사용 |
| Reserved Instances (Standard, Convertible) | 특정 속성에 대한 1년 또는 3년 약정 | 상당함 | 안정적 EC2 및 RDS 등 일부 관리형 서비스 |
| Spot Instances | 없음 | 대폭 할인 가능 | 내결함성 있고 유연하며 중단 가능한 작업 |
| 전용 호스트 / 전용 인스턴스 | 다양함 | 없음(프리미엄) | 라이선스 또는 규정 준수 요구 사항 |

**Savings Plans**는 약정된 시간당 금액까지 일치하는 사용량에 자동으로 적용됩니다. **Compute Savings Plans**는 인스턴스 패밀리, 크기, OS, 리전 전반과 Fargate 및 Lambda에도 적용되므로 가장 유연합니다. **Reserved Instances**는 인스턴스 속성에 연결되며 **Convertible** RI는 교환할 수 있습니다. **용량 예약(Capacity Reservations)**은 AZ 내 용량을 보장하지만 자체적으로 할인을 제공하지는 않으므로 Savings Plans 또는 RI와 결합하십시오.

### Spot Instances

Spot은 대폭 할인된 가격으로 예비 EC2 용량을 사용합니다. AWS는 **2분 전 중단 알림**과 함께 용량을 회수할 수 있습니다. Spot은 배치 작업, CI 빌드, 렌더링, 빅 데이터 및 상태 비저장 컨테이너에 적합합니다. 중단에 대비한 설계를 위해 작업을 체크포인트하고, **혼합 인스턴스가 포함된 Auto Scaling 그룹**(On-Demand 기본 용량 + Spot)을 사용하며, 여러 인스턴스 유형과 AZ에 분산하고, 용량 최적화(capacity-optimized) 할당 전략을 사용하여 중단률을 낮춥니다.

### 적정 크기 조정(Right-sizing)

**AWS Compute Optimizer**는 CloudWatch 지표를 분석하여 EC2, Auto Scaling 그룹, EBS, Lambda 및 Fargate 기반 ECS에 더 나은 인스턴스 유형과 크기를 추천합니다. 약정을 구매하기 전에 먼저 적정 크기를 조정해야 하며, 그렇지 않으면 낭비되는 리소스에 약정하게 됩니다. 더 나은 추천을 받으려면 메모리 지표용 CloudWatch 에이전트를 설치하십시오.

### 비용을 낮추는 아키텍처 선택

- **Graviton**(Arm 기반) 인스턴스는 호환되는 워크로드에서 더 나은 가성비를 제공하는 경우가 많습니다.
- **Auto Scaling**은 하루 종일 피크 기준으로 크기를 잡는 대신 수요에 맞춰 용량을 조정합니다.
- Lambda 및 Fargate와 같은 **서버리스** 서비스는 실제 사용량에 대해서만 요금을 청구하므로 스파이크가 있거나 볼륨이 낮은 워크로드에 좋습니다.
- **컨테이너**는 인스턴스당 더 많은 워크로드를 집적합니다.
- **예약(Scheduling)**: Instance Scheduler 또는 EventBridge 규칙을 사용하여 업무 시간 외에 개발 및 테스트 인스턴스를 중지합니다.

### 가시성

서비스, 계정 및 태그별 사용량을 보려면 **Cost Explorer**를, 약정 규모를 파악하려면 **Savings Plans 추천**을, 알림에는 **AWS Budgets**를 사용하고, 각 팀이 자체 비용을 확인할 수 있도록 **비용 할당 태그**를 사용합니다.

## 실무 작동 방식

소매업체의 계획입니다.

```text
1. 가시성: 비용 할당 태그 활성화(team, env). 태그별 Cost Explorer 확인
2. 적정 크기 조정: Compute Optimizer -> CPU 15%의 웹 계층 m5.2xlarge -> 부하 테스트 후 m7g.large (Graviton)
   Auto Scaling 최소 4, 최대 16, 대상 추적 CPU 50%
3. 약정: 적정 크기 조정 후 안정적 기준선(적정 크기 조정 후 On-Demand 지출의 약 70%)에 대해
   1년 Compute Savings Plan 구매
4. Spot: 혼합 인스턴스 정책을 적용한 Auto Scaling 그룹으로 이미지 처리 플릿 구성,
   OnDemandBaseCapacity 0, 6개 인스턴스 유형에 걸친 Spot, capacity-optimized, S3에 작업 체크포인트 저장
5. 예약: 개발/테스트 인스턴스는 평일 19:00 중지, 07:00 시작, 주말에는 중지 유지
6. 추적: Cost Explorer에서 매월 절감액 검토, 목표의 80%에서 Budgets 알림 설정
```

배치 플릿을 위한 혼합 인스턴스 정책 조각입니다.

```text
"MixedInstancesPolicy": {
  "InstancesDistribution": {
    "OnDemandBaseCapacity": 0,
    "OnDemandPercentageAboveBaseCapacity": 0,
    "SpotAllocationStrategy": "capacity-optimized"
  },
  "LaunchTemplate": {
    "Overrides": [ {"InstanceType":"c6i.xlarge"}, {"InstanceType":"c6a.xlarge"},
                   {"InstanceType":"c7g.xlarge"}, {"InstanceType":"m6i.xlarge"} ]
  }
}
```

### 대략적인 절감액 계산

웹 계층 비용이 On-Demand로 월 40,000 USD이고 적정 크기 조정을 통해 절반인 20,000 USD로 줄어든다면, 그중 70%(14,000 USD)를 30% 할인율의 Savings Plan으로 커버할 경우 약 4,200 USD를 추가로 절감합니다. 배치 플릿용 Spot과 개발/테스트 일정 관리는 추가 절감을 가져옵니다. 순서가 중요합니다. 먼저 적정 크기를 조정하고, 그다음 약정하고, 나머지를 최적화하십시오.

### 약정 모니터링

약정은 실제로 사용될 때만 비용을 절감합니다. **Savings Plans 사용률(utilization)** 및 **적용 범위(coverage)** 보고서를 모니터링합니다. 사용률이 낮으면 너무 많이 약정한 것이고, 적용 범위가 낮으면 더 약정할 수 있다는 뜻입니다. 분기마다 검토하고, 곧 떠날 인스턴스 패밀리에 약정하지 않도록 계획된 마이그레이션과 새 약정을 조율하십시오.

### 컨테이너 및 서버리스 비용

컨테이너의 경우 **EC2 기반 ECS 및 EKS**를 사용하면 Savings Plans, Spot 용량 공급자 및 빈 패킹(bin packing)을 활용해 인스턴스를 채울 수 있습니다. **Fargate**는 인스턴스 관리를 제거하고 중단 가능한 태스크용 **Fargate Spot**을 지원하며 Compute Savings Plans도 Fargate에 적용됩니다. Lambda의 경우 비용은 요청 수, 기간 및 메모리 크기에 따라 달라지며, 메모리가 클수록 더 빨리 끝나 비용이 더 적게 드는 경우도 있으므로 실제 측정으로 튜닝하십시오. 높은 볼륨으로 상시 실행되는 Lambda 함수는 컨테이너가 더 저렴할 수 있습니다. 사용 패턴에 따라 모델을 선택하십시오. 안정적인 고부하는 약정이 적용된 인스턴스가 유리하고, 스파이크성 또는 저부하는 서버리스가 유리합니다.

### 절감을 유지하는 거버넌스

아무도 책임지지 않으면 절감 효과가 사라집니다. 각 팀에 태그별 월간 비용 보고서를 제공하고, 소유자에게 알림이 가는 계정별 AWS Budgets를 설정하며, AWS Organizations 서비스 제어 정책 또는 태그 정책을 사용해 새 리소스에 비용 할당 태그를 필수로 지정하십시오. 매달 상위 10개 비용 변동을 간단히 검토하면 잊혀진 부하 테스트 플릿이나 데모용으로 시작된 과도한 크기의 인스턴스 같은 새로운 낭비를 조기에 발견할 수 있습니다.

## 흔한 실수

- **적정 크기 조정 전에 Reserved Instances 또는 Savings Plans 구매.**
- **폴백 없이 상태 저장형, 중단 민감 워크로드를 Spot에서 실행.**
- **단일 Spot 인스턴스 유형만 사용하여** 중단 가능성 증가.
- **비프로덕션 환경을 연중무휴 24시간 가동 상태로 방치.**
- **호환되는 워크로드에 대한 Graviton 간과.**
- **태그 지정 누락으로** 어느 팀도 비용을 책임지지 않음.

## 시험 핵심 포인트

- 워크로드에 맞게 On-Demand, Savings Plans, Reserved Instances, Spot 및 전용 옵션 중에서 선택합니다.
- 중단을 허용하는 Spot 기반 아키텍처를 설계합니다.
- Compute Optimizer로 적정 크기를 조정하고 Auto Scaling을 사용합니다.
- 서버리스, 컨테이너, Graviton 및 예약 중지를 사용하여 컴퓨팅 비용을 절감합니다.

## 요약

- 먼저 적정 크기를 조정한 다음 안정적 사용량에 대해 Savings Plans 또는 RI로 약정합니다.
- Spot은 중단 가능하고 유연한 워크로드에 대해 큰 할인을 제공합니다.
- Compute Savings Plans는 여러 서비스와 리전에 걸쳐 가장 높은 유연성을 제공합니다.
- 비프로덕션 리소스를 예약 중지하고 가변 부하에는 Auto Scaling을 사용합니다.
- 약정의 사용률과 적용 범위를 추적합니다.
