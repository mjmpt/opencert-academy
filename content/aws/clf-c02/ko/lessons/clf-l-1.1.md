---
id: clf-l-1.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.1]
lang: ko
title: "기업이 AWS로 이전하는 이유: cloud computing의 6가지 장점"
summary: "변동 비용, 규모의 경제, 용량 예측 중단, 속도, data center 유지 부담 감소, global reach를 실제 지표와 연결합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/six-advantages-of-cloud-computing.html
    title: "Six advantages of cloud computing (Overview of Amazon Web Services whitepaper)"
    checked: 2026-11-24
    expect: ["Trade fixed expense for variable expense", "economies of scale", "Stop guessing capacity", "Go global in minutes"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-instance-lifecycle.html
    title: "Amazon EC2 instance state changes (Amazon EC2 User Guide)"
    checked: 2026-12-24
    expect: ["Billing by instance state", "Charges are incurred for the storage of any Amazon EBS volumes"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-regions-availability-zones.html
    title: "Regions and Zones (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Availability Zones"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 하드웨어 교체 결정 요약
지역 소매업체는 임대한 코로케이션 랙의 오래된 서버 6대로 온라인 쇼핑몰을 운영합니다. 11월 연말 판매 때는 checkout이 느려지고, 2월에는 CPU 사용률이 10%에 머뭅니다. 4년 하드웨어 교체 계약에 서명하기 전에 AWS 클라우드의 6가지 장점을 지표와 연결해 검토합니다.
:::

지역 소매업체가 임대한 랙에 있는 서버 여섯 대로 온라인 쇼핑몰을 운영하고 있습니다. 매년 11월 연말 세일 기간에는 쇼핑몰이 느려지고, 작년에는 결제 페이지가 한 시간 동안 두 번 시간 초과로 멈췄습니다. 반면 2월에는 같은 서버의 부하가 10퍼센트에 머뭅니다. 랙 임대 계약과 하드웨어 교체 시점이 모두 내년에 돌아오고, 새 서버에 대한 공급업체 견적서는 재무 이사의 책상 위에 있습니다. 재무 이사는 IT 팀장에게 티켓을 엽니다. "이 견적서에 서명하기 전에, 쇼핑몰을 AWS로 옮기면 무엇이 어떻게 달라지는지 쉬운 말로 설명해 주세요. 그중 측정할 수 있는 변화는 무엇인지도 알려 주세요."

IT 팀장은 AWS 자체가 설명하는 장점으로 답해야 합니다. 각 장점을 예산 항목이나 과거 장애와 연결하고, 클라우드가 스스로 해결할 수 없는 일을 약속하지 않아야 합니다.

## 알아야 할 핵심 내용

### 한눈에 보는 여섯 가지 장점

AWS는 개요 백서에서 클라우드 컴퓨팅의 장점 여섯 가지를 설명합니다. 시험에서는 각 장점을 실제 업무 상황에 맞게 연결하는 문제가 나오므로, 구호처럼 외우기보다 의사 결정의 관점에서 익혀 두어야 합니다.

| 장점 | 실무에서의 의미 | 소매업체 예시 |
|---|---|---|
| **고정 비용을 변동 비용으로 전환** | 서버를 미리 구매하지 않습니다. 사용한 만큼, 사용한 때에 비용을 냅니다 | 서명할 서버 견적이 없고, 청구 금액은 실제로 유지하거나 측정하는 리소스 비용을 반영합니다 |
| **대규모 규모의 경제 활용** | AWS는 어떤 한 회사도 이르지 못할 규모로 구매하고 운영하므로 단위당 가격이 낮습니다 | 시간당 컴퓨팅 비용이 소매업체가 직접 구축할 때보다 저렴합니다 |
| **용량 추측 중단** | 몇 분 안에 용량을 추가하거나 제거할 수 있으므로, 최고 수요에 맞춰 미리 사 둘 필요가 없습니다 | 한 달 내내 쓰지도 않을 서버 여섯 대를 피크 기준으로 맞출 필요가 없습니다 |
| **속도와 민첩성 향상** | 새 리소스는 몇 번의 클릭이나 명령 한 줄이면 준비됩니다 | 새 검색 기능을 시험하기 위해 같은 날 오후에 쇼핑몰 테스트 사본을 만듭니다 |
| **데이터 센터 운영과 유지 관리 비용 절감** | 직원의 시간이 랙 설치와 케이블 작업에서, 고객이 체감하는 작업으로 옮겨 갑니다 | 디스크를 교체하던 직원 두 명이 쇼핑몰 개선 작업을 합니다 |
| **몇 분 만에 전 세계 배포** | 전 세계의 AWS 리전에 몇 번의 클릭으로 배포할 수 있습니다 | 해당 국가에 데이터 센터 계약을 맺지 않고도 해외 고객을 위한 매장을 열 수 있습니다 |

### 고정 비용을 변동 비용으로 전환

온프레미스에서는 쇼핑몰이 한 개를 팔든 만 개를 팔든 서버 여섯 대의 비용을 냅니다. 이것이 **고정 비용**이며, 흔히 **자본 지출(CapEx)**에 해당합니다. 가치가 떨어지는 자산에 미리 쓰는 돈입니다. AWS에서는 실행 중인 인스턴스에 대해 초 단위 또는 시간 단위로, 스토리지에 대해 GB 단위로, 외부로 보낸 데이터에 대해 GB 단위로 비용을 냅니다. 이것이 **변동 비용**이며, 보통 **운영 비용(OpEx)**으로 처리합니다. 2월에 트래픽이 줄어도 유지 중인 storage, license, reservation, data transfer 비용은 남을 수 있습니다. 삭제한 리소스의 compute 요금은 종료될 수 있지만 보존된 EBS volume 등은 계속 비용이 발생할 수 있습니다. 청구서의 어떤 항목이 실제로 줄었는지 확인해야 합니다.

### 대규모 규모의 경제 활용

AWS는 수십만 고객을 위해 수백만 대의 서버를 운영합니다. 이 규모에서 하드웨어, 전력, 네트워크 용량을 구매하면 단위 비용이 낮아지고, AWS는 그렇게 낮아진 가격을 시간이 지나며 고객에게 돌려주었습니다. 서버 여섯 대를 가진 소매업체가 이런 가격을 협상할 수는 없습니다. 이 장점이 의미하지 않는 것도 짚어 둡니다. 소매업체가 리소스를 적게 쓰게 된다는 뜻이 아닙니다. 그것은 적정 규모화(right-sizing)이며, 클라우드 경제성 수업에서 따로 다루는 개념입니다.

### 용량 추측 중단

하드웨어를 직접 사면 용량을 추측해야 합니다. 너무 많이 잡으면 2월에 놀고 있는 서버 비용을 냅니다. 너무 적게 잡으면 11월에 결제 페이지가 시간 초과로 멈춥니다. 클라우드에서는 작게 시작하고, 필요할 때 용량을 추가할 수 있습니다. 종종 자동으로 추가됩니다. 소매업체가 겪은 연말 장애 두 건에 답을 주는 것이 바로 이 장점입니다.

### 속도와 민첩성 향상

온프레미스에서 새 서버를 쓰려면 구매 주문, 배송, 랙 설치, 케이블 작업, 운영 체제 설치가 필요합니다. 몇 주가 걸릴 수도 있습니다. AWS에서는 같은 서버를 몇 분 안에 쓸 수 있습니다. 리소스를 만들고 지우는 비용이 낮아서 팀은 더 많은 아이디어를 시도합니다. 실패한 실험은 몇 시간 분의 컴퓨팅 비용으로 끝나며, 4년 동안 구석에 놓여 있는 서버가 되지 않습니다.

### 데이터 센터 운영과 유지 관리 비용 절감

데이터 센터를 운영하려면 전력, 냉각, 물리적 보안, 예비 부품, 고장 난 디스크를 교체할 담당자가 필요합니다. AWS가 이 작업을 맡습니다. 소매업체의 직원은 제품, 쇼핑몰 속도, 고객에게 시간을 쓸 수 있습니다. AWS는 이를 비즈니스를 차별화하는 일에 집중하는 것이라고 부릅니다.

### 몇 분 만에 전 세계 배포

AWS는 여러 대륙에 리전을 두고 있습니다. 각 리전에는 여러 **가용 영역(Availability Zone)**이 있으며, 이는 각자 전원과 네트워크를 갖춘 독립된 위치입니다. 회사는 같은 애플리케이션을 다른 리전에 배포하여 그곳 사용자에게 더 낮은 지연 시간으로 서비스할 수 있습니다. 해외에 임대 계약을 맺을 필요가 없습니다.

### 고가용성, 탄력성, 민첩성

시험의 과제 설명에는 서로 관련된 세 가지 이점이 나옵니다. 이름이 비슷하므로 주의 깊게 비교해야 합니다.

| 이점 | 답하는 질문 | AWS가 제공하는 방식 |
|---|---|---|
| **고가용성** | 구성 요소에 장애가 나도 워크로드가 계속 실행되는가? | 둘 이상의 가용 영역에 복제본을 두고, 정상 서버에만 트래픽을 보내는 로드 밸런서를 사용합니다 |
| **탄력성** | 용량이 수요에 따라 자동으로 늘고 줄어드는가? | Amazon EC2 Auto Scaling이 피크 때 인스턴스를 추가하고, 이후에 제거합니다 |
| **민첩성** | 아이디어에서 실행 중인 테스트까지 얼마나 빨리 갈 수 있는가? | 온디맨드 리소스, 관리형 서비스, 코드형 인프라(IaC) |

**확장성**은 탄력성과 비슷하지만 같지 않습니다. 확장 가능한 시스템은 더 많은 부하를 처리하도록 커질 수 있습니다. 탄력적인 시스템은 부하가 변하면 스스로 커지고 줄어듭니다. 탄력적인 시스템은 모두 확장 가능하지만, 1년에 한 번 사람이 손으로 확장하는 시스템은 확장 가능하기는 해도 탄력적이지는 않습니다.

## 실무 작동 방식

IT 팀장은 재무 이사를 위해 한 페이지짜리 비교표를 작성합니다. 여기에 들어가는 숫자는 가격이 아니라 계획용 단위입니다. 그래야 가격이 바뀌어도 비교 내용이 유효하게 유지됩니다.

```text
Today (on premises)
  Servers bought for peak:          6
  Average use outside November:     10 percent
  Hardware refresh every 4 years:   1 quote, paid up front
  Staff time on hardware:           about 1 day per week

Proposed (AWS, single Region, two Availability Zones)
  Baseline web servers:             2 (one per Availability Zone)
  November peak:                    up to 8, added by Auto Scaling
  Database:                         managed, with a standby in the second zone
  Up-front hardware cost:           none
  Staff time on hardware:           none

What finance will see
  Monthly bill rises in November, falls from January
  No refresh quote in year 4
```

### 각 항목을 장점에 연결하기

- 선불 견적이 없고 청구 금액이 트래픽을 따름: **고정 비용을 변동 비용으로 전환**.
- 대부분의 기간은 서버 두 대, 11월에는 여덟 대: **용량 추측 중단**. **탄력성**을 통해 제공됩니다.
- 두 가용 영역에 서버 한 대씩, 데이터베이스 대기 인스턴스: **고가용성**. 한 영역에 문제가 생기면 다른 영역이 쇼핑몰을 계속 열어 둡니다.
- 템플릿에서 몇 분 만에 만든 쇼핑몰 스테이징 사본: **속도와 민첩성**.
- 디스크 교체와 랙 방문이 없음: **데이터 센터 운영 비용 절감**.

### 전 세계 배포 범위 확인하기

IT 팀장은 계정에서 리전과 영역이 어떻게 보이는지 재무 이사에게 보여 줍니다. AWS Management Console에서는 상단 바의 리전 선택기에 리전 목록이 나타납니다. 터미널에서는 다음 명령을 사용합니다.

```text
aws ec2 describe-availability-zones --region eu-west-1 --query "AvailabilityZones[].ZoneName"
```

이 명령은 한 리전의 영역 이름을 나열합니다. 각 영역은 쇼핑몰이 사용할 수 있는 별도의 장애 도메인입니다.

### 이전 후 측정할 항목

재무 이사는 측정 가능한 결과를 요구했습니다. IT 팀장은 첫 해의 네 가지 수치를 약속합니다. 주문당 월 비용, 결제 중단 시간(분), 테스트 환경을 만드는 데 걸리는 시간, 하드웨어에 쓰는 직원 시간입니다. 각 수치는 장점 하나와 연결되므로, 12개월 뒤의 검토는 의견이 아니라 비교가 됩니다.

## 흔한 실수

- **규모의 경제를 덜 써서 아끼는 것으로 혼동하기.** 규모의 경제는 AWS가 제공하는 낮은 단위 가격입니다. 놀고 있는 서버를 끄는 것은 적정 규모화이며, 고객이 직접 해야 하는 작업입니다.
- **탄력성과 고가용성을 혼동하기.** 탄력성은 수요를 따르고, 고가용성은 장애를 견딥니다. 설계에는 둘 중 하나만 있을 수도 있습니다.
- **클라우드가 항상 더 저렴하다고 가정하기.** 전체 크기로 1년 내내 켜 둔 서버는 계획보다 더 많은 비용이 들 수 있습니다. 이 장점은 비용을 사용량에 맞출 수 있다는 것이지, 비용이 저절로 줄어든다는 뜻이 아닙니다.
- **클라우드에 서버 한 대만 두고 고가용성이라고 생각하기.** 고가용성은 클라우드라는 단어에서 나오지 않고, 두 가용 영역에 복제본을 두는 것과 같은 설계에서 나옵니다.
- **"전 세계 배포"를 데이터를 기본적으로 해외로 옮기는 것으로 여기기.** 데이터는 여러분이 선택한 리전에 머뭅니다. 전 세계 배포는 선택 사항이며, 자동으로 복사되는 것이 아닙니다.

## 시험 핵심 포인트

- "선불 투자가 없음" 같은 업무 설명을 여섯 가지 장점 중 하나에 연결합니다. 예를 들어 변동 비용과 연결합니다.
- 짧은 시나리오에서 탄력성, 확장성, 고가용성, 민첩성을 구분합니다.
- 규모의 경제는 AWS 가격을 낮추고, 적정 규모화는 고객 자신의 낭비를 줄인다는 점을 알아 둡니다.
- CapEx에서 OpEx로의 전환을 쉬운 말로 설명할 수 있어야 합니다.
- 가용 영역이 한 리전 안에서 고가용성을 만드는 기본 단위라는 점을 알아 둡니다.

## 요약

- AWS는 여섯 가지 장점을 제시합니다. 변동 비용, 규모의 경제, 용량 추측 불필요, 속도와 민첩성, 데이터 센터 운영 부담 해소, 전 세계 도달입니다.
- 변동 비용은 실행한 만큼 비용을 내는 것이며, 보통 운영 비용으로 처리합니다.
- 탄력성은 수요에 따라 용량을 자동으로 바꿉니다. 고가용성은 장애가 나도 워크로드를 계속 실행합니다.
- 민첩성은 아이디어에서 실행 중인 실험까지 걸리는 짧은 시간이며, 실패 비용이 낮습니다.
- 리전과 가용 영역은 전 세계 도달과 고가용성을 가능하게 하지만, 설계가 이를 실제로 사용해야 합니다.

## 탄력성을 글로벌 확장과 혼동하지 말고 측정하기

평일 checkout이 분당 1,200건이고 web instance 2대가 p95 응답 시간을 450ms 이하로 유지한다고 가정합니다. holiday campaign은 3시간 동안 분당 4,800건을 예측합니다. load test와 통제된 scale-out으로 목표 latency가 깨지기 전에 capacity가 늘고 traffic 감소 후 줄어드는지 확인합니다. 네 배 요청 증가가 항상 instance 네 배를 뜻하지는 않습니다. CPU, memory, database connection, cache hit rate가 먼저 병목이 될 수 있습니다.

초기/최종 instance 수, 신호부터 healthy capacity까지의 시간, checkout 실패 수, p95 latency를 기록합니다. 예를 들어 2대에서 6대까지 8분 이내에 확장하고 실패율 0.2% 미만을 유지하는 기준은 retailer가 정한 목표이지 AWS 기본값이 아닙니다. CPU가 높아도 database connection pool이 포화라면 web instance 추가가 문제를 키울 수 있으므로 각 tier를 확인하고 결제 오류가 합의한 기준을 넘으면 load test를 중지합니다.

variable expense는 provisioned resource에 따른 청구를, economies of scale은 AWS provider의 구매·운영 규모를 뜻합니다. idle capacity를 제거하는 right-sizing은 고객의 cost optimization 업무입니다. staging stack을 만들고 실험 후 제거하면 speed/agility를 측정할 수 있지만 application 운영 책임까지 AWS로 옮겨지는 것은 아닙니다. global reach도 다른 Region을 선택할 수 있다는 뜻이지 data가 자동 복제된다는 뜻이 아닙니다.

portable하다고 가정하기 전에 database extension, OS package, payment provider allowlist, DNS TTL, backup을 inventory합니다. container와 IaC는 배포 재현성을 높일 수 있지만 data format이나 managed service feature의 호환성을 보장하지 않습니다. nonproduction workload로 배포 절차, 복구 시간, data export를 시험한 뒤 이동 제한 요소를 기록합니다.

:::predict 확인 전 예측: 단일 web server를 AWS로 옮긴 startup이 자동 고가용성과 자동 글로벌 복제를 얻었다고 주장합니다. 어떤 오해 두 가지가 있나요?
**첫째, 고가용성은 여러 Availability Zone에 걸친 설계가 필요합니다.** 단일 AZ의 EC2 한 대는 단일 장애점입니다. **둘째, 몇 분 만에 global deployment가 가능하다는 것은 선택 기능입니다.** cross-Region replication을 구성하지 않는 한 data는 선택한 Region 안에 있습니다.
:::
:::warning Cloud 개념 시험 함정
- AWS의 규모의 경제와 고객의 right-sizing을 혼동하지 않습니다.
- 자동 탄력성과 장애를 견디는 고가용성은 서로 다른 요구입니다.
- peak 용량을 1년 내내 켜 두면 cloud가 항상 더 저렴한 것은 아닙니다.
:::
:::exam-lens CLF-C02 Domain 1 (clf-1.1) 확인 항목
- 변동 비용, 규모의 경제, 용량 추측 중단, 속도/민첩성, 데이터센터 유지 부담 절감, 글로벌 배포라는 6가지 장점을 연결합니다.
- 고가용성은 AZ 장애 대응, 탄력성은 수요에 따른 자동 scale out/in, 확장성은 성장 능력, 민첩성은 빠른 실험입니다.
- 고객 data는 cross-Region replication을 설정하지 않는 한 선택한 AWS Region을 자동으로 벗어나지 않습니다.
:::
