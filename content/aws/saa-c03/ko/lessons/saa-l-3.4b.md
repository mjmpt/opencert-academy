---
id: saa-l-3.4b
exam: saa-c03
lang: ko
title: "엣지 및 하이브리드 네트워킹: CloudFront, Global Accelerator, 로드 밸런서 선택, VPN 및 Direct Connect"
summary: "지연 시간을 줄이고 네트워크 액세스를 확장하기 위해 엣지 서비스, 로드 밸런서 및 하이브리드 연결 옵션을 선택합니다."
---

## 시나리오

한 멀티플레이어 게임 스튜디오가 프랑크푸르트와 버지니아에서 서버를 호스팅하고 있습니다. 아시아 지역의 플레이어들은 공용 인터넷을 통해 250ms의 지연 시간과 간헐적인 패킷 손실을 겪고 있습니다. 스튜디오의 마케팅 사이트는 정적 콘텐츠와 동적 콘텐츠가 혼합되어 있으며 단일 리전에서 제공됩니다. 또한 스튜디오 사무실은 하루 수 테라바이트 규모의 빌드 아티팩트를 위해 AWS VPC로의 안정적이고 빠른 프라이빗 연결이 필요합니다. 적합한 엣지, 로드 밸런싱 및 하이브리드 연결 옵션을 선택해야 합니다.

## 알아야 할 핵심 내용

### Amazon CloudFront

CloudFront는 수백 개의 엣지 로케이션을 갖춘 콘텐츠 전송 네트워크입니다. HTTP 및 HTTPS 콘텐츠를 캐시하며, 가까운 위치에서 뷰어 연결을 종료하고 오리진까지 AWS 네트워크를 사용하여 동적 요청도 가속합니다. 웹사이트, API, 비디오 스트리밍, 소프트웨어 다운로드 및 S3 정적 콘텐츠에 사용합니다. 주요 기능으로는 캐시 정책 및 오리진 요청 정책, TTL, 무효화, 서명된 URL 및 쿠키, 필드 수준 암호화, 장애 조치용 오리진 그룹, WebSocket 지원, Lambda@Edge 및 CloudFront Functions, WAF 및 Shield 통합, S3용 오리진 액세스 제어 등이 있습니다. HTTP 지연 시간 개선과 오리진 부하 감소에 적합한 선택입니다.

### AWS Global Accelerator

Global Accelerator는 애플리케이션 앞단에 두 개의 고정 **애니캐스트** IP 주소를 제공합니다. 트래픽은 가장 가까운 엣지 로케이션에서 AWS 글로벌 네트워크로 진입하여 백본을 거쳐 하나 이상의 리전에 있는 정상 엔드포인트(ALB, NLB, EC2 인스턴스 또는 탄력적 IP)로 이동합니다. TCP와 UDP를 지원하므로 게임, VoIP 및 IoT에 적합합니다. 상태 확인과 **트래픽 다이얼**은 DNS 캐싱 지연 없이 몇 초 만에 리전 간 트래픽을 전환합니다. 비 HTTP 워크로드와 고정 IP가 필요한 HTTP 워크로드에서 성능과 빠른 장애 조치를 개선합니다.

| 요구 사항 | CloudFront | Global Accelerator |
|---|---|---|
| 정적 및 동적 HTTP 콘텐츠 캐시 | 예 | 캐싱 없음 |
| 프로토콜 | HTTP, HTTPS, WebSocket | TCP, UDP |
| 고정 애니캐스트 IP | 아니요(DNS 이름) | 예, 두 개 |
| DNS TTL 없는 빠른 리전 장애 조치 | 오리진 그룹 | 예, 기본 제공 |
| 일반적 용도 | 웹사이트, 미디어, API | 게임, VoIP, 비 HTTP, 고정 IP 허용 목록 |

### 로드 밸런서 선택

마케팅 사이트의 백엔드에는 경로 기반 라우팅이 가능한 ALB가 적합합니다. 고정 IP가 필요한 게임 서버의 UDP 및 TCP 트래픽에는 NLB를 사용하며, 선택적으로 Global Accelerator 뒤에 배치합니다. Gateway Load Balancer는 검사 어플라이언스에 적합합니다. 인터넷 연결용 로드 밸런서는 퍼블릭 서브넷에, 내부용 로드 밸런서는 프라이빗 서브넷에 배치합니다. 여러 AZ, 적합한 경우 교차 영역 로드 밸런싱, ACM 인증서를 통한 TLS 오프로드를 활성화합니다. 블루/그린 및 카나리아 배포에는 가중치 기반 대상 그룹을 사용합니다.

### Site-to-Site VPN

AWS Site-to-Site VPN은 인터넷을 통해 온프레미스 네트워크와 가상 프라이빗 게이트웨이 또는 트랜짓 게이트웨이 간에 IPsec 터널을 생성합니다. 각 연결에는 이중화를 위해 서로 다른 AZ에 두 개의 터널이 포함됩니다. 설정이 빠르고 비용이 저렴합니다. 처리량은 터널당 제한되며(표준 터널 최대 약 1.25Gbps) 품질은 인터넷 상태에 따라 달라집니다. 트랜짓 게이트웨이를 사용하면 **동일 비용 다중 경로(ECMP)**로 여러 터널을 집계하여 더 많은 대역폭을 확보할 수 있습니다. 라우팅은 BGP(동적) 또는 정적 경로를 사용합니다. **가속화된 VPN**은 성능 향상을 위해 Global Accelerator 엣지 로케이션을 통해 터널을 전송합니다. **AWS Client VPN**은 개별 사용자용 관리형 VPN입니다. Transit Gateway 또는 AWS Cloud WAN에 연결되는 지원 Large Bandwidth Tunnel은 최대 5 Gbps입니다. 실제 처리량을 측정하십시오.

### AWS Direct Connect

Direct Connect는 온프레미스 사이트(또는 파트너 위치)에서 AWS로의 전용 프라이빗 네트워크 연결을 제공하여 일관된 지연 시간과 대역폭을 보장합니다. 전용 연결은 1, 10 또는 100Gbps(제공되는 경우 그 이상) 속도를 지원하며, 파트너의 호스팅 연결은 더 낮은 속도를 제공합니다. 다음과 같은 가상 인터페이스를 사용합니다.

- **프라이빗 VIF**: 가상 프라이빗 게이트웨이 또는 Direct Connect 게이트웨이를 통해 VPC에 연결합니다.
- **트랜짓 VIF**: Direct Connect 게이트웨이를 통해 트랜짓 게이트웨이에 연결합니다.
- **퍼블릭 VIF**: 퍼블릭 IP를 사용하여 S3와 같은 AWS 퍼블릭 서비스에 연결합니다.

**Direct Connect 게이트웨이**는 여러 리전의 VPC에 연결합니다. Direct Connect는 **기본적으로 암호화되지 않습니다**. 암호화가 필요한 경우 그 위로 VPN을 실행하거나 지원되는 전용 연결에서 MACsec을 사용합니다. 복원력을 위해 AWS는 서로 다른 위치의 이중화된 연결과 백업용 VPN을 권장합니다. 새 연결의 리드 타임은 수 주가 걸릴 수 있습니다.

| 옵션 | 설정 시간 | 대역폭 | 일관성 | 암호화 |
|---|---|---|---|---|
| Site-to-Site VPN | 수 분에서 수 시간 | 표준 터널당 최대 1.25 Gbps, 지원되는 Large Bandwidth Tunnel당 최대 5 Gbps | 가변적(인터넷) | IPsec |
| Direct Connect | 수 주 | 연결당 1~100Gbps | 일관적 | 선택 사항(MACsec 또는 VPN) |
| Direct Connect 위 VPN | 수 주 | 터널당 제한 | 일관적 | IPsec |

### AWS PrivateLink 및 엔드포인트

PrivateLink는 인터페이스 엔드포인트를 통해 VPC에서 AWS 서비스, 자체 서비스 및 SaaS에 프라이빗하게 액세스할 수 있도록 하며, 트래픽은 인터넷을 거치지 않고 엔드포인트 외의 라우팅 테이블 변경도 필요하지 않습니다. 서비스 공급자 VPC에서는 NLB(또는 GWLB)를 서비스 프런트엔드로 결합합니다.

## 실무 작동 방식

게임 스튜디오를 위한 구성입니다.

1. 두 개의 리스너(UDP 7777 및 TCP 443)를 갖춘 Global Accelerator를 생성하고, 프랑크푸르트와 버지니아의 NLB를 가리키는 엔드포인트 그룹을 만든 뒤 트래픽 다이얼을 각각 100%로 설정합니다. 플레이어는 두 개의 고정 IP를 사용합니다.
2. 마케팅 사이트 앞단에 CloudFront를 배치하고 정적 자산용 S3 오리진과 동적 페이지용 ALB 오리진을 연결합니다. WAF 웹 ACL을 추가합니다.
3. 사무실의 경우 인근 위치에서 10Gbps Direct Connect 전용 연결을 주문하고, 트랜짓 게이트웨이와 연결된 Direct Connect 게이트웨이로 향하는 트랜짓 VIF를 구성합니다.
4. BGP를 사용하는 백업 경로로 동일한 트랜짓 게이트웨이에 Site-to-Site VPN을 생성하고, Direct Connect 경로에 더 높은 로컬 기본 설정(local preference)을 사용합니다.
5. CloudWatch에서 `ConnectionState`와 터널 상태를 모니터링합니다.

```bash
aws globalaccelerator create-accelerator --name game-accel --ip-address-type IPV4 --enabled
aws ec2 create-vpn-connection --type ipsec.1 --customer-gateway-id cgw-0abc --transit-gateway-id tgw-0abc
```

전송량 추정: 하루 5TB는 40 x 10^12비트이며 86,400초로 나누면 평균 약 460Mbps입니다. 단일 1Gbps Direct Connect 링크로 평균적으로는 충분하지만 여유가 거의 없으므로 10Gbps를 사용합니다.

## 흔한 실수

- **UDP 게임 트래픽에 CloudFront 사용.** CloudFront는 HTTP와 HTTPS를 처리합니다. Global Accelerator와 NLB를 사용합니다.
- **Direct Connect가 암호화된다고 가정함.** 필요한 경우 MACsec 또는 VPN을 추가합니다.
- **단일 Direct Connect 링크 구성.** VPN 백업과 함께 서로 다른 위치에 이중화를 구축합니다.
- **빠른 전환을 위해 DNS 장애 조치에 의존함.** 리졸버는 캐시합니다. Global Accelerator는 대기 없이 전환합니다.
- **안정적인 멀티 기가비트 처리량에 VPN 사용.** Direct Connect를 사용하거나 최소한 여러 터널에 걸쳐 ECMP를 사용합니다.
- **BGP 경로 기본 설정 누락.** 두 경로가 동일한 접두사를 광고하므로 트래픽이 잘못된 경로로 이동할 수 있습니다.

## 시험 핵심 포인트

- 프로토콜, 캐싱 및 고정 IP 요구 사항에 따라 CloudFront와 Global Accelerator 중 선택합니다.
- 계층 7 라우팅, 계층 4 및 고정 IP에 적합한 로드 밸런서를 선택합니다.
- 속도, 비용, 설정 시간 및 암호화 요구에 따라 VPN, Direct Connect 또는 두 가지 조합을 선택합니다.
- 프라이빗 서비스 액세스에는 PrivateLink를 사용합니다.
- 사용자와 대역폭이 증가함에 따라 확장할 수 있도록 설계합니다.

## 요약

- CloudFront는 엣지 로케이션에서 HTTP 콘텐츠를 캐시하고 가속합니다.
- Global Accelerator는 TCP 및 UDP에 대해 고정 애니캐스트 IP와 빠른 장애 조치를 제공합니다.
- 계층 7에는 ALB, 계층 4 및 고정 IP에는 NLB, 어플라이언스에는 GWLB를 사용합니다.
- Site-to-Site VPN은 빠르고 암호화됩니다. Direct Connect는 프라이빗하고 일관적이지만 기본적으로 암호화되지 않습니다.
- 백업이나 암호화를 위해 Direct Connect와 VPN을 결합합니다.
- PrivateLink는 전체 네트워크 연결 없이 서비스를 프라이빗하게 노출합니다.
