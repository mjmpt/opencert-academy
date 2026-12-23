---
id: saa-l-3.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.2]
lang: ko
title: "고성능 컴퓨팅: EC2 인스턴스 유형, 배치 그룹 및 탄력적 크기 조정"
summary: "제한 리소스를 식별하고 EC2 인스턴스 유형을 비교하며 실측 성능에 따라 배치와 크기 조정을 검증합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-types.html
    title: "Amazon EC2 instance types"
    checked: 2026-12-23
    expect: ["compute optimized", "memory optimized"]
  - url: https://aws.amazon.com/ec2/instance-types/r7i/
    title: "Amazon EC2 R7i instances"
    checked: 2026-12-23
    expect: ["r7i.8xlarge", "r7i.24xlarge"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instance-types.html
    title: "AWS CLI reference: ec2 describe-instance-types"
    checked: 2026-12-23
    expect: ["--instance-types", "sizeinmib"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/placement-strategies.html
    title: "Placement strategies for EC2 placement groups"
    checked: 2026-12-23
    expect: ["seven running instances", "high-bisection"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/efa.html
    title: "Elastic Fabric Adapter for AI/ML and HPC workloads"
    checked: 2026-12-23
    expect: ["os-bypass", "availability zone"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/burstable-credits-baseline-concepts.html
    title: "Key concepts for burstable performance instances"
    checked: 2026-12-23
    expect: ["cpucreditbalance", "baseline utilization"]
  - url: https://docs.aws.amazon.com/compute-optimizer/latest/ug/view-ec2-recommendations.html
    title: "Viewing EC2 instance recommendations"
    checked: 2026-12-23
    expect: ["under-provisioned", "memory"]
  - url: https://aws.amazon.com/ec2/instance-types/inf2/
    title: "Amazon EC2 Inf2 instances"
    checked: 2026-12-23
    expect: ["inferentia2", "text summarization"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 세 팀이 서로 다른 EC2 병목을 보고합니다
한 연구소가 세 작업에 같은 범용 패밀리를 씁니다. 인메모리 비교는 피크 시 600 GiB를 쓰고, 64노드 시뮬레이션은 데이터 교환에 많은 시간을 보내며, 상태 포털은 밤에는 한산하고 업무 시간에 버스트가 발생합니다. 용량 티켓은 각 워크로드의 후보 인스턴스와 반복 가능한 비교를 요청합니다.
:::

## 대표 실행으로 병목을 분류하십시오

메모리 바운드 분석에서는 피크 메모리, 스왑 및 실행 시간을 추적하고 OS·병렬 프로세스·성장 여유를 두십시오. vCPU만 늘려서는 데이터가 들어간다는 보장이 없습니다. 시뮬레이션은 계산 시간과 통신 대기 시간을 분리해 측정하십시오.

포털은 버스트 중 p95 응답 지연과 요청률을 측정하고 일시적 고CPU와 CPU 크레딧을 소진할 수 있는 지속 부하를 비교하십시오. DB 재연결이나 다운스트림 API 대기가 원인이라면 웹 플릿 확장은 압박만 키웁니다.

| 실측 병목 | 평가할 카테고리 | 결정 전 확인 사항 |
|---|---|---|
| CPU 집약적 인코딩 또는 분석 | 컴퓨팅 최적화(C 패밀리) | 동일 입력 실행 시간 및 가용 vCPU |
| 대규모 인메모리 작업 세트 | 메모리 최적화(R 또는 X) | 상주 메모리, 스왑 및 OS 여유 |
| 임시 고처리량 로컬 스크래치 | instance store 지원 스토리지 최적화 | 로컬 데이터 소실 시 앱 복구 |
| GPU·가속기 기반 추론 | 가속 컴퓨팅(예: Inf2) | 모델·런타임 호환성, 처리량 및 지연 |
| 평균 저CPU·짧은 버스트 | 버스트 성능(T 패밀리) | 크레딧 잔액, 기준선 및 초과 요금 |
| 밀결합 병렬 시뮬레이션 | 네트워크 지원 HPC EC2 | 노드 간 통신 시간 및 배치 가용성 |

EC2 유형은 패밀리, 세대, 속성 및 크기를 나타냅니다. x86 바이너리가 Arm 기반 AWS Graviton에서 수정 없이 돌아간다고 가정하지 말고 빌드와 벤치마크를 수행하십시오. 예를 들어 [AWS Inf2 인스턴스 페이지](https://aws.amazon.com/ec2/instance-types/inf2/)는 텍스트 요약을 포함한 추론용 AWS Inferentia2를 설명합니다.

## 문서화된 인스턴스 용량을 점검하십시오

[AWS CLI describe-instance-types 예제 1](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instance-types.html#examples)을 조정해 두 R7i 크기를 읽기 전용으로 비교합니다.

```bash
aws ec2 describe-instance-types --region eu-west-1 \
  --instance-types r7i.8xlarge r7i.24xlarge \
  --query 'InstanceTypes[].{Type:InstanceType,VCPUs:VCpuInfo.DefaultVCpus,MemoryMiB:MemoryInfo.SizeInMiB}' \
  --output json
```

출력은 문서 용량을 표시합니다. [R7i 사양](https://aws.amazon.com/ec2/instance-types/r7i/)의 메모리는 GiB이므로 1,024를 곱해 CLI의 MiB와 비교합니다.

```json
[
  {"Type": "r7i.8xlarge", "VCPUs": 32, "MemoryMiB": 262144},
  {"Type": "r7i.24xlarge", "VCPUs": 96, "MemoryMiB": 786432}
]
```

256 GiB 옵션은 측정된 600 GiB를 수용할 수 없습니다. 768 GiB는 피크에서 168 GiB 여유를 남깁니다. 운영 동시성 스파이크, 완료당 비용, 대상 AZ 제공 여부와 할당량을 확인하십시오.

## 통신 및 장애 경계에 맞춰 배치를 선택하십시오

클러스터 배치 그룹은 단일 AZ의 고대역폭 네트워크 구간에 밀결합 노드를 배치합니다. Elastic Fabric Adapter(EFA)는 지원 HPC 앱에 저지연 전송을 제공합니다. 체크포인트는 AZ 밖에 보관하십시오.

32노드 80분에서 64노드 50분으로 줄면 속도는 1.6배 개선되지만 소비는 2,560 대 3,200 노드-분입니다. EFA로 인한 통신 시간 단축은 따로 기록하십시오.

분산(spread) 배치 그룹은 리전 내 랙 수준 분산에서 AZ·그룹당 실행 인스턴스 7대까지 서로 다른 랙에 둡니다. 파티션 배치 그룹은 분산 데이터 시스템용으로 파티션 간 랙을 분리합니다. AZ 전체 손실에 대비하려면 여러 AZ를 사용하십시오.

## 피크에 대한 포털 응답을 테스트하십시오

버스트 인스턴스는 기준선 초과 시 CPU 크레딧을 씁니다. Standard 모드에서는 잔액 소진 시 기준선으로 제한되고 Unlimited 모드에서는 초과 요금이 발생할 수 있습니다. 전체 수요 주기에서 크레딧과 지연을 확인하십시오.

업무 시간 피크가 예측 가능하면 시작 전 예약 증설과 target tracking을 결합하십시오. AWS Compute Optimizer 권장 사항도 참고하되 계절 피크나 메모리 지표가 빠졌으면 축소를 거부하십시오.

릴리스 기록에 이전·새 유형, CPU 아키텍처, 소프트웨어 버전, 이미지, 테스트 크기 및 피크 부하를 남기고 동일 쿼리로 재검증하십시오.

:::exam-lens 사양, 배치 및 탄력성을 구분하십시오
실측 병목으로 인스턴스 카테고리를 고르고, 통신·격리 제약에는 배치와 적합한 네트워크 인터페이스를, 변동 수요에는 탄력적 용량을 사용하십시오. 변경 후 대상 리전에서 같은 테스트 데이터로 검증하십시오.
:::
