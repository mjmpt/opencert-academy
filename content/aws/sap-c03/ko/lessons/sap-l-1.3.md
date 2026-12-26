---
id: sap-l-1.3
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.3
lang: ko
title: '하이브리드 클라우드 통합: 연결, 아이덴티티 및 일관된 운영'
summary: VPN은 빠르고 인터넷 기반이며, Direct Connect는 프라이빗하고 예측 가능합니다. Transit Gateway 허브는 분할된 라우팅 테이블로 많은 VPC와 사이트를 확장합니다. 하이브리드 링크는 트래픽을 운반하며 스스로 신뢰를
  부여하지 않습니다. 사람은 Identity Center로 페더레이션하고, 워크로드는 역할을 사용합니다. 모든 워크로드는 링크 장애 시 정의된 동작이 필요합니다.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/Welcome.html
  title: What is Direct Connect (AWS)
  checked: 2026-12-10
  expect:
  - direct connect
- url: https://docs.aws.amazon.com/vpn/latest/s2svpn/what-is-vpn.html
  title: AWS Site-to-Site VPN (AWS)
  checked: 2026-12-10
  expect:
  - site-to-site vpn
- url: https://docs.aws.amazon.com/outposts/latest/userguide/what-is-outposts.html
  title: What is AWS Outposts (AWS)
  checked: 2026-12-10
  expect:
  - outposts
- url: https://docs.aws.amazon.com/vpc/latest/tgw/how-transit-gateways-work.html
  title: How AWS Transit Gateway works (Amazon VPC)
  checked: 2026-12-10
  expect:
  - transit gateway
- url: https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html
  title: What is IAM Identity Center (AWS)
  checked: 2026-12-10
  expect:
  - iam identity center
- url: https://docs.aws.amazon.com/aws-certification/latest/solutions-architect-professional-03/solutions-architect-professional-03.html
  title: AWS Certified Solutions Architect Professional (SAP-C03) exam guide (AWS)
  checked: 2026-12-10
  expect:
  - aws certified solutions architect
  - sap-c03
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief 시나리오
한 제조 그룹은 인터넷 중단 중에도 로컬 운영이 필요해 공장 제어 시스템을 온프레미스에 유지합니다. 재무 시스템은 이미 AWS에서 실행 중이며, 회사는 제어 트래픽을 옮기지 않고 공장 애플리케이션이 클라우드 분석을 사용하고, 하나의 로그인 경험을 공유하며, 양쪽 모두에 같은 로깅과 패칭 규율을 적용하기를 원합니다. 연결, 아이덴티티 및 운영에 대한 의도적인 선택을 갖춘 하이브리드 설계가 필요합니다.
:::

## 알아야 할 핵심 내용

### 하이브리드 링크용 연결 선택

AWS Site-to-Site VPN은 IPsec으로 퍼블릭 인터넷을 통해 온프레미스 라우터를 가상 프라이빗 게이트웨이 또는 Transit Gateway에 연결합니다. 빠르게 구축할 수 있고 지사 사이트와 백업 경로에 맞으며, 처리량과 지연은 인터넷 연결에 의해 제한됩니다. AWS Direct Connect는 시설이나 코로케이션 제공업체에서 AWS로 들어가는 프라이빗 물리 연결을 제공하며, 프로비저닝 시간과 포트 요금을 대가로 더 예측 가능한 성능과 대역폭 옵션을 제공합니다. Direct Connect 트래픽은 퍼블릭 인터넷을 사용하지 않고, Direct Connect 게이트웨이는 연결 하나를 여러 Region의 여러 VPC로 확장할 수 있습니다. 많은 설계가 안정적인 주 경로에 Direct Connect를, 백업이나 물리 회선을 정당화할 수 없는 사이트에 VPN을 사용합니다.

라우팅은 하이브리드 네트워크가 커질 때의 동작을 결정합니다. 가상 프라이빗 게이트웨이를 갖춘 단일 VPC는 사이트 하나에 충분합니다. Transit Gateway는 많은 VPC, VPN 연결 및 Direct Connect 게이트웨이를 연결하는 허브를 더하며, 프로덕션을 개발 및 공유 서비스와 분리하는 라우팅 테이블을 갖습니다. 온프레미스 라우터와 AWS 사이의 BGP는 도달 가능한 접두사를 전파하고 장애 조치를 지원합니다. 접두사 설계는 하이브리드 링크를 구축하기 전에 계획해야 합니다. 온프레미스와 AWS의 CIDR 범위가 겹치면 모든 범위를 다시 번호를 매길 때까지 피어링과 Transit 설계를 막기 때문입니다. 시험은 연결, 라우팅 및 CIDR 계획을 세 개의 독립 구매가 아닌 하나의 설계 결정으로 취급합니다.

### 양쪽에서 동작하는 아이덴티티

사람에게는 일관된 하나의 아이덴티티 이야기가 필요합니다. IAM Identity Center는 외부 아이덴티티 제공업체에 연결하여 직원이 다른 곳에서 사용하는 같은 자격 증명과 MFA로 AWS에 로그인하게 할 수 있고, 권한 집합은 직무 역할을 AWS 계정에 매핑합니다. 워크로드 아이덴티티는 다릅니다. 온프레미스 애플리케이션이 AWS를 호출해야 한다면 공장 서버에 복사한 장기 액세스 키가 아니라 통제된 경로로 얻는 임시 자격 증명을 갖춘 IAM 역할을 사용해야 합니다. Active Directory가 온프레미스에서 여전히 권한을 가질 경우 AWS Managed AD 같은 디렉터리 통합 옵션 또는 아이덴티티 페더레이션이 모든 계정을 손으로 복제하지 않고 AWS에서 그룹 멤버십의 의미를 유지합니다.

신뢰 경계는 명시적 설계가 필요합니다. 하이브리드 링크는 네트워크 경로이지 신뢰 부여가 아닙니다. 보안 그룹, 네트워크 ACL 및 라우팅 테이블은 설계가 의도한 흐름만 허용해야 합니다. 예를 들어 공장 히스토리언에서 S3로 복제하고 운영자가 점프 호스트에 도달하는 흐름은 허용하되 공장 시스템과 클라우드 워크로드 사이의 일반적인 동서 이동은 거부합니다. VPC 엔드포인트를 통한 프라이빗 연결은 서비스 트래픽을 인터넷 경로에서 벗어나게 유지하고, 하이브리드 이름용 DNS 해석은 프라이빗 호스팅 영역이 양쪽에서 일관되게 해석되도록 Route 53 Resolver 규칙이 필요합니다. 아이덴티티, 네트워크 분할 및 DNS는 링크 자체와 함께 시험이 하이브리드 답에서 기대하는 세 가지 제어입니다.

### 경계 전반의 일관된 운영

클라우드 쪽은 관측 가능하고 온프레미스 쪽은 맹점인 상태, 또는 그 반대에서는 하이브리드 운영이 실패합니다. CloudTrail, Config 및 CloudWatch는 AWS 계정을 커버하고, 온프레미스 환경은 같은 운영 보기에서 가능한 경우 동등한 로그 전송, 시간 동기화 및 패치 보고가 필요합니다. Systems Manager는 하이브리드 활성화(hybrid activation)를 통해 하이브리드 인스턴스를 관리하고, AWS에서 사용하는 정의와 같은 패치 정책, 인벤토리 수집 및 Automation 런북을 적용할 수 있습니다. 구성 관리와 Infrastructure as code는 도구가 허용하는 곳에서 양쪽을 설명해야 사이트 재구축이 부족한 지식 대신 검토한 템플릿을 따릅니다.

배치 결정은 지연, 복원력 및 데이터 중력을 따릅니다. WAN 중단 중에도 실행해야 하는 제어 루프는 온프레미스에 남습니다. AWS 관리 아래 로컬에서 AWS 서비스를 실행하는 AWS Outposts 랙에 둘 수도 있습니다. 분석, 버스트 컴퓨팅 및 백업 스토리지는 탄성이 도움이 되는 클라우드로 이동합니다. 자주 바뀌고 로컬에서 읽는 데이터는 로컬에 유지하고 내구성을 위해 클라우드로 복제합니다. 설계는 각 워크로드에 대해 왜 그 자리에 앉는지, 링크 장애 시 무슨 일이 일어나는지, 양쪽 상태 모두에서 어떻게 모니터링하는지를 기록합니다. 링크 장애 동작이 없는 하이브리드 아키텍처는 설계가 아니라 다이어그램입니다.

## 실무 작동 방식

Transit Gateway 허브에서 시작하여 Direct Connect를 주 경로, VPN을 백업으로 공장 사이트를 연결합니다. 명령 블록은 게이트웨이와 사이트 투 사이트 VPN 연결 앞부분을 만듭니다.

```bash
aws ec2 create-transit-gateway --description "hybrid-hub" --region us-east-1
aws ec2 create-vpn-connection \
  --type ipsec.1 \
  --customer-gateway-id cgw-0123456789abcdef0 \
  --vpn-gateway-id vgw-0123456789abcdef0 \
  --options StaticRoutesOnly=false
```

1단계: 온프레미스 네트워크와 모든 AWS VPC에 겹치지 않는 CIDR 범위를 할당하고 피어링이나 Transit 연결 전에 기록합니다. 겹치는 범위는 나중에 고치는 데 가장 비싼 하이브리드 실수입니다.

2단계: 코로케이션 제공업체나 Direct Connect 위치를 통해 본 공장에 Direct Connect를 주문하고, BGP와 함께 상시 사용 가능한 백업으로 Site-to-Site VPN을 구축하여 수동 변경 없이 경로가 장애 조치되게 합니다. 둘 다 네트워크 계정의 Transit Gateway에 연결하고 온프레미스 접두사는 올바른 라우팅 테이블에만 전파합니다.

3단계: IAM Identity Center를 회사 아이덴티티 제공업체에 연결하고 계정별로 권한 집합을 매핑합니다. 공장 점프 호스트와 운영자는 같은 제공업체를 MFA와 함께 사용해 로그인합니다. 온프레미스에서 AWS를 호출해야 하는 워크로드는 승인 경로로 역할과 단기 자격 증명을 사용합니다.

4단계: 양쪽의 로그와 인벤토리를 중앙 계정으로 보냅니다. 온프레미스 도메인용 Route 53 Resolver 포워딩을 구성하고, 공장 서버와 클라우드 인스턴스에서 이름 해석을 테스트하며, 유지보수 창에 주 경로를 철회하여 링크 장애를 연습합니다.

### 비교

| 선택 | 최적 적합 | 기억할 제한 |
| --- | --- | --- |
| Site-to-Site VPN | 빠른 구축, 지사 사이트, 백업 경로 | 성능이 인터넷 경로에 제한됨 |
| Direct Connect | 안정적인 대용량, 예측 가능한 성능 | 프로비저닝 시간과 물리 포트 비용 |
| Transit Gateway 허브 | 분할 라우팅을 갖춘 많은 VPC와 사이트 | 라우팅 테이블 설계가 네트워크 정책이 됨 |
| Outposts 또는 로컬 운영 | WAN 중단 중에도 실행해야 하는 워크로드 | 용량과 서비스 부분집합 계획 |
| Identity Center 페더레이션 | 계정 전반에 걸친 사람들의 단일 로그인 | 권한 집합에도 여전히 최소 권한 설계 필요 |

### 검토 예제: 워크로드 이동 전에 하이브리드 경계를 입증한다

공장 요구는 WAN 장애 중에도 현장 서비스가 계속되는 것이므로 모든 기능이 AWS 연결에 의존한다고 가정하지 않는다. 미래 예약 범위를 포함해 공장 및 VPC CIDR 범위를 조사하고 겹치지 않는지 확인한다. 분석 내보내기와 승인된 애플리케이션 요청만 하이브리드 경로를 사용하게 하고 제어 트래픽은 현장에 둔다. 주 Direct Connect가 안정 트래픽을 맡고 Site-to-Site VPN은 별도 백업 경로를 제공할 수 있다. 라우팅 동작은 가정하지 말고 리허설한다. 애플리케이션이 실제 사용하는 도메인의 양방향 이름 확인을 검증한다. 연합 인증에는 직무별 권한 집합을 쓰고 오프라인에도 운영해야 하는 서비스에는 문서화된 로컬 절차를 둔다. 네트워크, ID, 인벤토리, 애플리케이션 로그를 중앙 운영 화면에 모으고 링크 손실을 시험한다. 링크가 복구되면 현장 제어가 유지되고 클라우드 분석이 재개되며 운영자가 우회 권한을 넓히지 않고 중단을 식별할 수 있다는 증거를 남긴다.

:::predict 두 공장 CIDR 범위가 계획된 VPC 범위와 겹치고 WAN이 없어도 공장 제어 시스템이 운영되어야 한다. 검토에서 먼저 해결할 것은 무엇인가?
피어링이나 Transit Gateway 경로를 만들기 전에 주소 중복을 해결하고 장애 중 중요한 제어 워크로드는 현장에 둔다. 겹치지 않는 계획을 세운 뒤 주 및 백업 링크의 분석 경로를 시험하고 링크 손실 리허설 중에도 로컬 운영이 계속되는지 확인한다.
:::

:::warning 흔한 실수
- CIDR 겹침을 고치기 전에 하이브리드 링크를 구축한 뒤 피어링과 Transit 연결이 범위를 거부함을 발견합니다.
- 프라이빗 링크를 신뢰 경계로 취급하여 기본으로 넓은 공장 대 클라우드 트래픽을 허용합니다.
- 임시 자격 증명을 갖춘 역할 대신 장기 액세스 키를 온프레미스 서버에 복사합니다.
- AWS 쪽만 모니터링하면 사이트 문제의 첫 징후가 로컬 맥락 없는 클라우드 알람이 됩니다.
- WAN 중단 동작이 정의되지 않은 채 지연에 민감한 제어 워크로드를 클라우드에 배치합니다.
:::

:::exam-lens 시험 핵심 포인트
- 속도와 백업에 VPN, 안정적이고 예측 가능한 대역폭에 Direct Connect, 확장에 Transit Gateway를 선택합니다.
- 연결하기 전에 겹치지 않는 CIDR 범위를 계획합니다.
- 사람 아이덴티티는 Identity Center로 페더레이션하고 워크로드에는 임시 자격 증명을 갖춘 역할을 부여합니다.
- 하이브리드 트래픽을 의도적으로 분할하고 하이브리드 DNS를 일관되게 해석합니다.
- 공유 로깅과 패칭, 연습한 링크 장애 동작으로 양쪽을 운영합니다.
:::

## 요약

- VPN은 빠르고 인터넷 기반이며, Direct Connect는 프라이빗하고 예측 가능합니다.
- Transit Gateway 허브는 분할된 라우팅 테이블로 많은 VPC와 사이트를 확장합니다.
- 하이브리드 링크는 트래픽을 운반하며 스스로 신뢰를 부여하지 않습니다.
- 사람은 Identity Center로 페더레이션하고, 워크로드는 역할을 사용합니다.
- 모든 워크로드는 링크 장애 시 정의된 동작이 필요합니다.
