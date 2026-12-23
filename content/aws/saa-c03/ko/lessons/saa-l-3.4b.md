---
id: saa-l-3.4b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.4]
lang: ko
title: "엣지 및 하이브리드 네트워킹: CloudFront, Global Accelerator, load balancer 선택, VPN 및 Direct Connect"
summary: "엣지 및 하이브리드 네트워크 경로를 각각 선택하고 트래픽, 준비 상태, 장애 조치를 검증합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
    title: "What is Amazon CloudFront?"
    checked: 2026-12-23
    expect: ["edge location", "origin"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/what-is-global-accelerator.html
    title: "What is AWS Global Accelerator?"
    checked: 2026-12-23
    expect: ["static ip", "anycast"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/about-endpoint-groups-traffic-dial.html
    title: "Use traffic dials to adjust traffic flow to Regions"
    checked: 2026-12-23
    expect: ["traffic dial", "new connections"]
  - url: https://docs.aws.amazon.com/vpn/latest/s2svpn/VPNTunnels.html
    title: "Tunnel options for AWS Site-to-Site VPN"
    checked: 2026-12-23
    expect: ["1.25 gbps", "5 gbps", "transit gateway"]
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/resiliency_toolkit.html
    title: "AWS Direct Connect Resiliency Toolkit"
    checked: 2026-12-23
    expect: ["maximum resiliency", "failover test"]
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/monitoring-cloudwatch.html
    title: "Monitor AWS Direct Connect with CloudWatch"
    checked: 2026-12-23
    expect: ["connectionstate", "connectionbpsingress"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/directconnect/describe-connections.html
    title: "AWS CLI reference: directconnect describe-connections"
    checked: 2026-12-23
    expect: ["connectionstate", "bandwidth"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/concepts.html
    title: "AWS PrivateLink concepts"
    checked: 2026-12-23
    expect: ["endpoint network interfaces", "endpoint policies"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 서로 다른 세 트래픽 경로에는 서로 다른 마감 시간이 있습니다
부품 공급업체는 전 세계에 웹 카탈로그를 게시하고, 유통업체가 사용하는 TCP 통합 서비스를 제공하며, 매일 창고 기록 5십진 TB를 AWS로 보냅니다. 고객은 이미지를 빠르게 내려받아야 합니다. 유통업체는 고정 진입 주소를 allowlist에 등록하고 리전 장애 시 재연결하기를 원합니다. 창고 팀은 연결 사고가 있어도 아침 처리 창 전에 데이터를 받아야 합니다.
:::

## 프로토콜과 진입점에 맞춰 엣지 서비스를 선택합니다

| 요구 사항 | 옵션 | 검증 항목 |
|---|---|---|
| 재사용 가능한 HTTP 객체를 사용자 가까이 전달 | Amazon CloudFront | 캐시 동작, origin 요청 및 클라이언트 응답 시간 |
| 지원되는 애플리케이션에 고정 글로벌 IP 주소 제공 | AWS Global Accelerator | 진입 주소, 엔드포인트 준비 상태 및 장애 조치 후 새 연결 성공 여부 |
| 리전 내부에서 hostname 또는 경로에 따라 HTTP 요청 라우팅 | Application Load Balancer | 경로별 listener 규칙과 target 상태 |
| 고정 주소 요건이 있는 리전 target으로 TCP 흐름 전달 | Network Load Balancer | listener 프로토콜, 주소 및 실제 클라이언트 연결 |
| 다른 VPC에 하나의 프라이빗 서비스 노출 | 적절한 AWS PrivateLink endpoint | DNS 확인, 지원되는 경우 endpoint policy, 허용된 서비스 요청 |

CloudFront는 캐시에 적합한 HTTP 응답을 사용자 가까이 저장합니다. URL에 버전이 포함된 제품 이미지는 더 긴 캐시 수명을 사용할 수 있습니다. 로그인한 사용자의 주문 상태 응답에는 적절한 동작과 인증이 필요합니다. 캐시 적중과 origin 부하를 따로 측정합니다. 한 캐시 객체의 낮은 지연이 캐시되지 않은 요청의 성능까지 알려주지는 않습니다. 애플리케이션에 여러 target group으로 HTTP 라우팅이 필요하면 엣지 뒤에 ALB를 사용합니다.

Global Accelerator 표준 accelerator는 고정 anycast 진입 주소를 제공합니다. AWS 네트워크는 endpoint 상태, 클라이언트 위치 및 accelerator 설정에 따라 관련 트래픽을 리전 endpoint로 전달합니다. 이는 고정 글로벌 주소를 요구하는 유통업체의 TCP 요건에 맞을 수 있습니다. HTTP 응답 캐시는 제공하지 않습니다. 대표적인 유통업체 네트워크에서 두 고정 주소와 새 클라이언트 연결을 테스트합니다. 장시간 유지되는 TCP 연결은 endpoint가 사용할 수 없게 된 후 재연결이 필요할 수 있습니다. 해당 클라이언트 동작을 시간 측정에 포함합니다.

traffic dial은 특정 리전 endpoint group에 이미 전달될 트래픽의 비율을 제어합니다. accelerator 전체가 받은 모든 요청 중의 비율은 아닙니다. 팀이 값을 변경하면 새 연결에 적용되며 기존 연결을 종료해 트래픽을 이동시키지는 않습니다. 샌드박스에서 새 연결의 목적지와 이미 성립되어 계속 실행 중인 연결의 목적지를 비교합니다. endpoint 상태와 애플리케이션 경로가 일치하는지 확인합니다. traffic dial 변경으로 필요한 애플리케이션 프로토콜을 구현하지 않은 endpoint를 고칠 수는 없습니다.

## 사용 가능한 처리량을 기준으로 하이브리드 링크를 산정합니다

하루 5십진 TB라면 payload만 고려한 평균 네트워크 트래픽은 24시간에 분산할 경우 약 463 Mbps입니다. 전송 가능 시간이 6시간뿐이면 overhead 전 평균은 약 1.85 Gbps입니다. 두 번째 수치가 창고 마감에 필요한 최소치입니다. 원본 디스크, 프로토콜 overhead, 재시도를 관찰합니다. 같은 시간대에 링크의 일부를 사용하는 다른 애플리케이션도 고려합니다. 장애 후 따라잡기 전송을 위한 여유를 두고 실제 데이터셋으로 백업 용량을 테스트합니다.

AWS Site-to-Site VPN은 지연 시간 및 용량 요구 사항에 따라 기본 경로나 백업 경로가 될 수 있습니다. 각 연결에는 터널 두 개가 있습니다. 각 터널을 개별적으로 테스트하고 온프레미스 장비 장애까지 견뎌야 한다면 장비와 연결이 독립적인지 확인합니다. [AWS VPN 터널 가이드](https://docs.aws.amazon.com/vpn/latest/s2svpn/VPNTunnels.html)는 표준 터널에 최대 1.25 Gbps, Transit Gateway 또는 Cloud WAN에 연결된 적격 Large Bandwidth Tunnel에 최대 5 Gbps를 문서화합니다. 공개 최대값과 실제 사용 가능한 전송 속도는 다를 수 있습니다. 선택한 attachment 토폴로지, 가용 대역폭 및 라우팅 정책으로 6시간 창을 충족할 백업 설계를 판단합니다.

AWS Direct Connect는 워크로드에 맞는 용량을 선택할 수 있는 전용 연결을 제공합니다. [Resiliency Toolkit](https://docs.aws.amazon.com/directconnect/latest/UserGuide/resiliency_toolkit.html)으로 연결 이중화 모델을 비교하고 장애 조치를 연습합니다. 위치, 장비 또는 공급자 경로를 공유하는 두 회선은 동시에 실패할 수 있습니다. 물리 경로, virtual interface, 라우팅 상태를 확인한 후 창고 클라이언트에서 중복 경로를 테스트합니다. 인터넷 기반 VPN을 정상 데이터 경로로서 Direct Connect로 교체할 때는 조직의 트래픽 보호 요건을 별도로 확인합니다.

## 변경 창에 연결 메타데이터를 확인합니다

[AWS CLI describe-connections 참조](https://docs.aws.amazon.com/cli/latest/reference/directconnect/describe-connections.html)는 각 연결의 상태, 포트 대역폭 및 위치가 응답에 포함된다고 설명합니다. 아래 읽기 전용 명령은 샌드박스 연결 하나를 선택합니다. 예시 ID와 연결을 소유한 리전을 바꿉니다.

```bash
aws directconnect describe-connections --region eu-west-1 \
  --connection-id dxcon-01234567 \
  --query 'connections[].{Id:connectionId,State:connectionState,PortBandwidth:bandwidth,Location:location}' \
  --output json
```

이 시뮬레이션 결과는 연결 상태와 명목 포트 대역폭을 표시합니다. location은 예시 코드입니다. 결과에는 창고 전송에 사용할 수 있는 대역폭이나 virtual interface 상태가 보고되지 않습니다.

```json
[
  {"Id":"dxcon-01234567","State":"available","PortBandwidth":"10Gbps","Location":"example-dx-site"}
]
```

승인된 failover 연습 전에 두 회선을 비교합니다. 물리 경로의 경우 CloudWatch `ConnectionState` 메트릭은 연결이 활성화되면 1, 비활성화되면 0입니다. virtual interface 상태와 온프레미스 라우터가 AWS 대상에 보내고 받는 BGP 경로를 확인합니다. 그런 다음 알려진 창고 기록 묶음을 전송하고 바이트 수, 경과 시간, 검증된 완료 여부를 측정합니다. 중복 경로에서 같은 전송을 다시 수행하거나 대표 샘플을 측정해 따라잡기 시간을 추정합니다. 선택된 경로와 애플리케이션이 다시 사용 가능해진 시점을 기록합니다.

백업 경로가 2분 후 사용 가능해졌지만 700 Mbps만 유지한다고 가정합니다. 그 속도로는 하루치 payload 전체를 옮기는 데 15시간 이상 걸립니다. 빠르게 재연결하면 짧은 네트워크 가용성 목표는 충족하더라도 창고의 아침 마감은 놓칠 수 있습니다. 먼저 중요한 기록을 옮기고 여유 용량이 생길 때 나머지를 보내는 fallback을 테스트합니다. 연속성 계획에는 각 그룹의 검증된 완료 시간을 별도로 기록합니다.

## 광범위한 라우팅이 필요하지 않을 때는 프라이빗 서비스 접근을 사용합니다

다른 VPC의 워크로드가 유통업체 검증 서비스만 필요하다면 적절한 PrivateLink 구성이 제공하는 interface endpoint를 사용해 전체 VPC 간 연결을 열지 않고 접근할 수 있습니다. 필요한 서브넷에 endpoint network interface를 프로비저닝하고 각 네트워크에서 애플리케이션이 확인하는 DNS 이름을 검증합니다. endpoint를 사용할 수 있는 주체와 서비스가 허용된 caller를 식별하는 방식을 확인합니다. 프라이빗 endpoint의 성공 응답과 Transit Gateway attachment 같은 더 광범위한 연결을 거친 응답을 구별합니다.

엣지 경로와 창고 경로는 서로 독립적으로 실패할 수 있습니다. endpoint를 사용할 수 없게 되는 상황을 시뮬레이션하고, 새 유통업체 연결이 복구 리전에 도달하는지 확인한 후 파트너 요건과 시간을 비교합니다. 하이브리드 연습에서는 예상 트래픽 양으로 백업 전송을 테스트합니다. 라우팅, 재연결, 전송 시간을 분리하여 관찰한 애플리케이션 동작과 함께 티켓을 닫습니다.

:::exam-lens 병목을 해당 경로와 연결합니다
CloudFront는 HTTP 콘텐츠를 캐시합니다. Global Accelerator는 고정 진입점을 제공하고 새 연결을 리전 endpoint로 라우팅합니다. Site-to-Site VPN과 Direct Connect는 네트워크를 연결하고 PrivateLink는 선택한 서비스에 접근하게 합니다. 마감 시간에 백업 링크를 의존하기 전에 실제 처리량과 경로 다양성을 확인합니다.
:::
