---
id: clf-l-3.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.2]
lang: ko
title: "AWS global infrastructure: Region과 Availability Zone"
summary: "Region 선택, AZ ID, Multi-AZ, Edge Location, Local Zones, Wavelength와 Outposts를 설명합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-regions-availability-zones.html
    title: "Regions and Zones (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Availability Zones", "Local Zones", "Wavelength"]
  - url: https://docs.aws.amazon.com/global-infrastructure/latest/regions/aws-regions.html
    title: "AWS Regions (AWS documentation)"
    checked: 2026-11-24
    expect: ["Region"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
    title: "What is Amazon CloudFront? (AWS documentation)"
    checked: 2026-11-24
    expect: ["edge locations"]
  - url: https://docs.aws.amazon.com/global-infrastructure/latest/regions/az-ids.html
    title: "AZ IDs (AWS Regions and Availability Zones documentation)"
    checked: 2026-12-24
    expect: ["accounts created before November 2025", "All other Regions use a uniform mapping", "use1-az1"]
  - url: https://docs.aws.amazon.com/local-zones/latest/ug/how-local-zones-work.html
    title: "How AWS Local Zones work (AWS documentation)"
    checked: 2026-12-24
    expect: ["extension of an AWS Region in geographic proximity to your users", "Local Zones"]
  - url: https://docs.aws.amazon.com/outposts/latest/userguide/what-is-outposts.html
    title: "What is AWS Outposts? (AWS documentation)"
    checked: 2026-12-24
    expect: ["on premises", "Availability Zone"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 독일 online bank infrastructure 결정
고객 data는 EU 안에 두고, AZ 장애를 견디며, 브라질 사용자에게 public image를 빠르게 전달합니다. Region, Multi-AZ, Edge Location을 requirement 순서로 선택합니다.
:::

독일의 한 온라인 은행이 AWS에 새 고객 포털을 만들려고 합니다. 법무팀은 고객 데이터가 유럽연합 안에 머물러야 한다고 말합니다. 이사회는 데이터센터에 화재나 정전이 발생해도 포털이 계속 운영되기를 원합니다. 마케팅팀은 은행이 소규모 사업을 운영하는 브라질 고객들이 이미지와 명세서를 불러오는 데 몇 초씩 기다린다고 보고합니다. 아키텍트는 설계 검토 전에 세 가지 결정을 문서로 작성해야 합니다. 어느 리전을 쓸지, 가용 영역을 몇 개 쓸지, 그리고 데이터를 EU 밖으로 옮기지 않으면서 먼 곳의 사용자에게 콘텐츠를 빠르게 전달하는 방법입니다.

## 알아야 할 핵심 내용

### 리전

**리전**은 AWS가 데이터센터 클러스터를 운영하는 세계의 물리적 위치입니다. 예를 들면 유럽(프랑크푸르트), 코드 `eu-central-1`입니다. 각 리전은 다른 리전과 분리되도록 설계되어 있어서, 한 리전에서 발생한 장애의 영향이 제한됩니다. 리전에 저장한 데이터는 복사하거나 옮기기로 선택하지 않는 한 그 리전에 머뭅니다. 대부분의 서비스는 리전 단위로 동작합니다. EC2 인스턴스, RDS 데이터베이스, VPC는 모두 하나의 리전에 속합니다.

### 리전을 고르는 방법

AWS 지침은 네 가지 주요 요소를 제시합니다. 다음 순서대로 검토하십시오.

1. **규정 준수와 데이터 거주.** 법률, 규제 기관, 계약이 데이터를 특정 국가나 지역 안에 두도록 요구할 수 있습니다. 이 기준이 가장 먼저 적용되어야 합니다. 선택지 자체를 줄이기 때문입니다.
2. **지연 시간.** 대부분의 사용자와 가까운 리전을 고르십시오.
3. **서비스와 기능의 제공 여부.** 새 서비스와 기능은 모든 리전에 동시에 나오지 않습니다. 필요한 것이 그 리전에 있는지 확인하십시오.
4. **가격.** 같은 서비스라도 리전에 따라 비용이 다를 수 있습니다.

### 가용 영역

**가용 영역(AZ)**은 한 리전 안에 있는 하나 이상의 독립된 데이터센터로, 전원, 네트워크, 연결성이 이중화되어 있습니다. 각 리전에는 여러 개의 AZ가 있습니다. AZ들은 물리적으로 떨어져 있어서 보통 수십 킬로미터 이상 떨어져 있으며, 한 곳의 화재, 홍수, 정전이 다른 곳에 영향을 주지 않습니다. 리전 안의 AZ들은 대역폭이 크고 지연 시간이 짧은 네트워크로 연결되어 있어서, 애플리케이션을 여러 AZ에 걸쳐 하나의 시스템으로 실행할 수 있습니다. 애플리케이션 복사본을 **두 개 이상의 AZ**에 배치하는 것이 고가용성을 확보하는 표준 방법입니다.

`eu-central-1a` 같은 AZ 이름은 계정마다 실제 물리 영역에 다르게 대응됩니다. AWS는 모든 사용자에게 같은 **AZ ID**, 예를 들면 `euc1-az1`도 공개합니다.

### 엣지 로케이션과 Amazon CloudFront

**엣지 로케이션**은 리전보다 훨씬 많은 도시에 있는 AWS 시설입니다. 콘텐츠 전송 네트워크(CDN)인 **Amazon CloudFront**는 이미지, 동영상, 파일, 웹 페이지를 엣지 로케이션에 캐시하여 사용자가 가까운 곳에서 받을 수 있게 합니다. 캐시에 없는 요청은 **오리진**으로 되돌아갑니다. 은행 리전의 S3 버킷이나 로드 밸런서가 오리진이 될 수 있습니다. Route 53 DNS와 AWS Global Accelerator도 엣지 네트워크를 사용합니다.

### 사용자 가까이 또는 온프레미스에 있는 인프라

| 옵션 | 설명 | 사용 사례 |
|---|---|---|
| **AWS Local Zones** | 사용자와 가까운 대도시 지역에 배치된 AWS 컴퓨팅, 스토리지 및 기타 서비스 | 해당 도시의 미디어, 게임, 실시간 앱을 위한 한 자릿수 밀리초 지연 시간 |
| **AWS Wavelength** | 통신사의 5G 네트워크 안에 있는 AWS 인프라 | 모바일 및 연결된 기기를 위한 초저지연 |
| **AWS Outposts** | 자체 데이터센터에 설치되는 AWS 관리형 랙 또는 서버 | 온프레미스에 머물러야 하지만 AWS API와 서비스를 사용해야 하는 워크로드 |

### 고가용성 패턴

| 패턴 | 보호 대상 | 비용과 노력 |
|---|---|---|
| **단일 AZ** | 인스턴스 하나의 장애 외에는 보호하지 않습니다 | 가장 낮습니다. 테스트에는 적합합니다 |
| **다중 AZ** | 데이터센터 또는 영역의 장애 | 중간 수준입니다. 운영 환경의 기본 구성입니다 |
| **다중 리전** | 리전 전체에 영향을 주는 사건. 다른 대륙의 사용자에게도 서비스합니다 | 가장 높습니다. 데이터 복제와 장애 조치 설계가 필요합니다 |

## AZ ID로 물리 배치를 확인하기

AZ name은 legacy independently mapped Region에서 2025년 11월 이전 생성 account마다 다른 physical zone을 가리킬 수 있습니다. 같은 Region의 이후 account는 공통 mapping을 받으며, 그 외 Region은 uniform mapping입니다. cross-account로 같은 physical zone을 지정해야 할 때 AZ ID를 사용합니다.

```bash
aws ec2 describe-availability-zones \
  --region eu-central-1 \
  --query "AvailabilityZones[].[ZoneName,ZoneId]" \
  --output table
```

## 실무 작동 방식

아키텍트는 인프라 결정 기록을 작성합니다.

```text
결정 기록: 고객 포털 인프라

리전:              eu-central-1 (프랑크푸르트)
  이유:            EU 데이터 거주 (법적 요구), 대부분의 고객과 가까움,
                   필요한 서비스 모두 제공
가용성:            Multi-AZ, AZ 3개
  웹 계층:         eu-central-1a, 1b, 1c에 걸친 Auto Scaling 그룹
  데이터베이스:    Amazon RDS Multi-AZ, 두 번째 AZ의 대기 인스턴스
콘텐츠 전송:       포털 앞의 Amazon CloudFront
  캐시됨:          이미지, 스크립트, 공개 PDF
  캐시되지 않음:   계정 데이터 (프랑크푸르트에서 제공, 암호화됨)
선택하지 않음:     Multi-Region (비용, 규제 기관이 요구하면 재검토)
```

### 리전의 영역 확인

```text
aws ec2 describe-availability-zones --region eu-central-1 --query "AvailabilityZones[].[ZoneName,ZoneId]" --output table
```

표에는 각 영역의 이름과 ID가 나옵니다. 아키텍트는 설계에 ID를 사용합니다. 그래야 다른 팀도 같은 물리 영역을 맞춰 확인할 수 있습니다.

### 이사회의 질문에 맞춰 설계 점검하기

한 AZ의 데이터센터에 장애가 나면, 로드 밸런서는 그 곳의 인스턴스로 트래픽을 보내지 않고, Auto Scaling은 남은 AZ에 대체 인스턴스를 시작하며, RDS는 대기 인스턴스로 장애 조치합니다. 고객은 데이터베이스 장애 조치 중 잠깐 멈춤을 겪을 수 있지만, 포털은 이후 계속 동작합니다.

### 브라질의 느린 이미지 해결하기

CloudFront는 남아메리카의 엣지 로케이션에서 캐시된 이미지를 제공합니다. 어떤 도시에서 처음 들어온 요청은 프랑크푸르트로 가고, 이후 요청은 엣지에서 처리됩니다. 고객 데이터는 캐시되지 않고 EU에 머물므로, 법적 요구 사항을 지키면서 로딩 지연 문제도 해결됩니다.

## 흔한 실수

- **지연 시간을 먼저 보고 규정 준수보다 앞서 리전을 고르는 것.** 데이터 거주 규칙이 먼저입니다. 이 규칙이 선택지를 줄입니다.
- **가용 영역과 엣지 로케이션을 혼동하는 것.** AZ는 리전 안에서 워크로드를 실행합니다. 엣지 로케이션은 콘텐츠를 캐시하고 엣지 서비스를 실행합니다.
- **운영 환경에 AZ 하나면 충분하다고 생각하는 것.** 단일 AZ는 데이터센터 수준에서 단일 장애 지점입니다.
- **모든 서비스가 모든 리전에 있다고 가정하는 것.** 확약하기 전에 제공 여부를 확인하십시오.
- **도시 안의 낮은 지연 시간을 위해 Outposts를 선택하는 것.** Outposts는 AWS를 여러분의 데이터센터 안에 두고, Local Zones는 AWS를 대도시 가까이에 둡니다.

## 시험 핵심 포인트

- 리전, 가용 영역, 엣지 로케이션을 설명하고 이들의 관계를 설명합니다.
- 규정 준수, 지연 시간, 서비스 제공 여부, 가격을 기준으로 리전을 고릅니다.
- 여러 AZ가 고가용성을 어떻게 제공하는지, 그리고 언제 다중 리전이 정당화되는지 설명합니다.
- CloudFront가 엣지 로케이션을 사용해 사용자 가까이에서 콘텐츠를 캐시한다는 점을 알고 있습니다.
- Local Zones, Wavelength, Outposts를 각각의 사용 사례와 짝지을 수 있습니다.

## 요약

- 리전은 여러 가용 영역을 가진 격리된 지리적 영역입니다.
- 가용 영역은 각자 전원과 네트워크를 갖춘 독립 데이터센터 묶음이며, 빠른 네트워크로 연결됩니다.
- 리전은 규정 준수를 먼저 보고, 다음으로 지연 시간, 서비스 제공 여부, 가격을 기준으로 고릅니다.
- 운영 환경은 최소 두 개의 AZ에 걸쳐 실행하십시오. 리전 단위 사건이나 전 세계 사용자에게는 다중 리전을 사용하십시오.
- CloudFront 엣지 로케이션은 사용자 가까이에서 콘텐츠를 캐시합니다. Local Zones, Wavelength, Outposts는 AWS를 필요한 곳에 더 가깝게 가져옵니다.

:::predict 확인 전 예측: 병원은 환자 telemetry를 자체 건물 안에 보관하면서 표준 AWS API로 EC2와 EBS를 배포해야 합니다. 통신 startup은 5G carrier network 안에서 매우 낮은 지연 시간이 필요합니다. 어떤 두 AWS infrastructure extension이 맞나요?
병원에는 자체 시설에 설치하는 AWS Outposts가 적합합니다. 통신사의 5G network 안에 AWS compute/storage를 배치하는 AWS Wavelength는 startup의 지연 요구에 맞습니다.
:::
:::warning Global infrastructure 시험 함정
- Region을 가격으로 먼저 고르지 말고 compliance와 data residency를 우선 확인합니다.
- Availability Zone은 Region 안에서 workload를 실행합니다. Edge Location은 CloudFront, Route 53, Global Accelerator의 전달과 가속에 사용됩니다.
- Local Zones는 대도시, Wavelength는 5G carrier edge, Outposts는 고객 시설 안의 AWS rack입니다.
:::
:::exam-lens CLF-C02 Domain 3 (clf-3.2) 확인 항목
Region 선택 순서는 compliance/residency, latency, service availability, pricing입니다. Multi-AZ는 Region 안의 고가용성 설계입니다. CloudFront Edge Locations는 CDN cache, Local Zones는 대도시 저지연, Wavelength는 5G carrier, Outposts는 고객 시설 내 AWS infrastructure에 맞습니다.
:::
