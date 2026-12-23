---
id: saa-l-1.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.2]
lang: ko
title: "보안 VPC 설계: 서브넷, 보안 그룹, 네트워크 ACL, NAT 및 엔드포인트"
summary: "3계층 VPC를 설계하고 승인된 통신 경로와 차단 상태를 유지해야 하는 네트워크 경로를 분리해 검증합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/route-table-options.html
    title: "Example VPC routing options"
    checked: 2026-12-23
    expect: ["internet gateway", "private subnet"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html
    title: "Control AWS resource traffic using security groups"
    checked: 2026-12-23
    expect: ["stateful", "security group"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
    title: "Control subnet traffic with network ACLs"
    checked: 2026-12-23
    expect: ["stateless", "lowest numbered"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html
    title: "Regional NAT gateways for automatic multi-AZ expansion"
    checked: 2026-12-23
    expect: ["regional nat gateway", "availability zone"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/gateway-endpoints.html
    title: "Gateway endpoints"
    checked: 2026-12-23
    expect: ["gateway endpoint", "dynamodb"]
  - url: https://docs.aws.amazon.com/vpc/latest/reachability/what-is-reachability-analyzer.html
    title: "What is Reachability Analyzer?"
    checked: 2026-12-23
    expect: ["reachability analyzer", "configuration analysis tool"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-network-insights-analyses.html
    title: "AWS CLI reference: describe-network-insights-analyses"
    checked: 2026-12-23
    expect: ["networkpathfound", "eni_sg_rules_mismatch"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 보고서 애플리케이션이 프라이빗 서브넷으로 이동합니다
한 소매업체가 단일 서버를 퍼블릭 Application Load Balancer, 프라이빗 애플리케이션 대상 및 격리된 PostgreSQL 계층으로 교체하고 있습니다. 변경 티켓은 고객이 로드 밸런서에만 접근하도록 허용합니다. 애플리케이션 대상은 데이터베이스와 S3에 도달해야 합니다. 운영자는 승인된 워크플로가 작동하고 프라이빗 애플리케이션 및 데이터베이스 리소스에 대한 직접 액세스가 계속 제한된다는 점을 입증해야 합니다.
:::

## 규칙을 작성하기 전에 예상 네트워크 경로를 정의하십시오

가용성 목표에 필요한 AZ 전반에 걸쳐 로드 밸런서, 애플리케이션 및 데이터베이스 계층용 서브넷을 각각 분리해 생성하십시오. 퍼블릭 서브넷에는 인터넷 트래픽을 위한 인터넷 게이트웨이 경로가 있습니다. 인터넷 액세스는 주소 지정과 네트워크 규칙에도 좌우됩니다. 해당 퍼블릭 경로가 필요한 리소스만 그곳에 배치하십시오. 애플리케이션 대상은 ALB 뒤에서 프라이빗 IP 주소를 사용할 수 있습니다. 데이터베이스 서브넷은 내부 VPC 연결만 필요하고 일반 인터넷 경로가 필요 없을 때 격리된 라우팅 테이블을 사용할 수 있습니다.

| 원본 | 대상 | 설계상 허용되는 내용 |
|---|---|---|
| 고객 클라이언트 | 퍼블릭 ALB 리스너 | HTTPS 애플리케이션 진입점 |
| ALB | 애플리케이션 대상 | 예상 애플리케이션 및 상태 검사 트래픽 |
| 애플리케이션 대상 | PostgreSQL 엔드포인트 | 승인된 앱 계층에서 들어오는 데이터베이스 리스너 |
| 애플리케이션 대상 | S3 | 의도한 엔드포인트와 범위가 제한된 역할을 통한 필요한 객체 작업 |
| 보고 운영자 | 관리 인터페이스 | 수명이 짧고 감사되는 권한을 사용하는 승인된 액세스 방법 |

계층 간 예상 트래픽을 설명하려면 security group을 사용하십시오. 데이터베이스 security group은 애플리케이션에 할당된 security group에서 들어오는 필수 PostgreSQL 리스너를 허용할 수 있습니다. 그러면 프라이빗 서브넷의 인스턴스가 바뀔 때마다 데이터베이스 규칙을 수정할 필요가 없습니다. 규칙을 추가하기 전에 티켓에서 서비스 프로토콜과 포트를 확인하십시오. 원본의 아웃바운드 규칙도 검토하십시오. 트래픽이 허용되면 security group 연결 추적이 해당하는 응답 트래픽을 허용합니다. 서브넷 network ACL은 상태 비저장(stateless)이므로 반환 트래픽에도 적절한 방향의 규칙이 필요합니다.

## 서브넷과 리소스 적용 역할을 분리하십시오

network ACL은 서브넷 경계에서 순서가 지정된 규칙을 평가합니다. 먼저 평가해야 하는 사례에는 더 낮은 규칙 번호를 사용하고 양방향에서 처음 일치하는 규칙을 확인하십시오. 클라이언트 연결 응답은 서비스의 수신 대기 포트와 다른 포트를 사용합니다. 사용자 지정 ACL을 사용하는 경우 클라이언트가 기대하는 응답 경로를 고려하십시오. security group은 리소스에 적용 가능한 허용 규칙을 결합하고 일치하는 트래픽을 추적합니다. 이 설계에서는 일관된 서브넷 정책과 그룹 간의 정밀한 리소스 권한을 함께 사용할 수 있습니다.

애플리케이션이 한 AZ에서는 데이터베이스 연결을 열 수 있지만 다른 AZ에서는 열지 못한다고 가정하십시오. 두 AZ의 원본 security group, 서브넷 ACL 및 라우팅 연결을 비교하십시오. 데이터베이스 엔드포인트 소유자와 현재 라이터가 위치한 서브넷을 확인하십시오. 거부가 문서화된 데이터베이스 허용 목록에서 비롯된 경우 예상 애플리케이션 그룹이나 서브넷 정책만 업데이트하십시오. 모든 인바운드 규칙을 넓히면 요청은 작동하더라도 관련 없는 서비스가 노출될 수 있습니다. 수정이 필요했던 특정 경로의 기록을 명확히 유지하십시오.

## 프라이빗 서비스 경로 또는 제어된 이그레스를 선택하십시오

gateway endpoint는 해당 트래픽에 NAT gateway를 요구하지 않고 VPC에서 S3 및 DynamoDB 같은 지원 서비스로 트래픽을 라우팅할 수 있습니다. 관련 서브넷 라우팅 테이블에 연결하고 워커가 해당 리전과 서비스 엔드포인트를 사용하는지 확인하십시오. 워크로드에는 여전히 IAM 및 리소스 권한이 필요합니다. 다른 서비스에서 지원하는 프라이빗 액세스 방식이라면 interface endpoint를 사용하십시오. 엔드포인트의 네트워크 인터페이스, DNS 동작, 허용된 호출자 및 적용 가능한 엔드포인트 정책을 확인하십시오. 연결된 네트워크만으로 객체 읽기 권한이 입증되는 것은 아닙니다.

인터넷으로 향하는 아웃바운드 IPv4 연결에는 영역별 NAT gateway 설계 또는 적격 Regional NAT gateway를 평가하십시오. 장애 시 생존하는 AZ가 승인된 이그레스 경로를 유지하도록 보장하십시오. 그러면 프라이빗 인스턴스가 자체 퍼블릭 인바운드 주소 없이도 승인된 외부 서비스로 트래픽을 시작할 수 있습니다. 아웃바운드 전용 IPv6 액세스가 필요한 워크로드의 경우 IPv6 서브넷용 egress-only internet gateway 라우팅과 네트워크 규칙을 검토하십시오. 인터넷 의존성이 없는 데이터베이스는 격리 상태를 유지할 수 있습니다. 넓은 기본 경로를 자동으로 추가하지 말고 각 앱 계층에 필요한 특정 이그레스만 부여하고 종속 서비스를 확인하십시오.

## 승인된 Reachability Analyzer 결과를 점검하십시오

[AWS CLI Reachability Analyzer 예제](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-network-insights-analyses.html#examples)는 성공적으로 완료된 분석과 도달 가능한 경로를 구분합니다. 예제 결과는 선택한 security group 규칙이 지정된 포트를 허용하지 않을 때 `ENI_SG_RULES_MISMATCH`를 사용합니다. 다음 읽기 전용 조정 예제는 테스트 앱 인터페이스에서 학습 데이터베이스 인터페이스 같은 단일 샌드박스 경로의 분석을 조회합니다. 예시 분석 ID를 교체하고 분석이 실행된 리전을 사용하십시오.

```bash
aws ec2 describe-network-insights-analyses --region eu-west-1 \
  --network-insights-analysis-ids nia-02207aa13eb480c7a \
  --query 'NetworkInsightsAnalyses[0].{Status:Status,PathFound:NetworkPathFound,Explanations:Explanations[].ExplanationCode}' \
  --output json
```

이 예시 결과는 분석이 완료되었고 모델링된 경로가 차단되었음을 보여 줍니다. 데이터베이스 리스너 상태나 인증된 SQL 쿼리의 결과는 보여 주지 않습니다.

```json
{"Status":"succeeded","PathFound":false,"Explanations":["ENI_SG_RULES_MISMATCH"]}
```

후속 조치로 해당 security group을 검사해 티켓과 비교하십시오. Reachability Analyzer는 구성된 경로를 모델링합니다. 정책 변경 후 승인된 테스트 대상에서 별도의 애플리케이션 검증을 수행하십시오. 연결 성공에는 네트워크 경로와 정상 작동하며 승인된 서비스가 모두 필요합니다. 분석된 원본과 대상, 선택한 프로토콜 및 일반 애플리케이션 연결 결과를 기록하십시오. 두 번째 승인된 부정 테스트로 퍼블릭 서브넷이 직접 데이터베이스 세션을 열 수 없는지 확인하십시오. 예상 실패 경계를 유지하면서 두 가지를 모두 테스트하십시오.

:::exam-lens 라우팅, 트래픽 필터링 및 애플리케이션 액세스를 구분하십시오
라우팅 테이블은 다음 홉을 선택합니다. security group과 network ACL은 서로 다른 범위에서 트래픽을 제어하고 반환 트래픽을 다르게 처리합니다. 엔드포인트 경로와 IAM 정책은 서비스에 도달하는 방법과 도달한 후 보안 주체가 수행할 수 있는 작업이라는 별개의 결정을 다룹니다.
:::

## 리허설 중에 반환 경로를 테스트하십시오

각 긍정 테스트마다 원본, 대상, 프로토콜 및 대상 포트를 기록하십시오. 상태 비저장 서브넷 제어 검토에 클라이언트 응답 경로를 포함하십시오. 정상적인 정방향 흐름에서 응답이 삭제되면 클라이언트에는 연결 불가능한 서비스처럼 보입니다. 프라이빗 엔드포인트와 실행 중인 애플리케이션이 모두 있어도 서브넷 제어가 예상 요청 성공을 계속 막을 수 있습니다.

구성 분석 후 선택한 애플리케이션 인스턴스에서 연결을 테스트하십시오. 의도한 서비스 호스트 이름으로 TLS 협상이 성공하고 허용된 학습 요청에 예상 응답이 돌아오는지 확인하십시오. 애플리케이션에 권한 부여 오류가 발생하면 자격 증명과 엔드포인트 정책을 확인하십시오. 시간 초과가 발생하면 해당 원본에 기록된 DNS 확인 및 네트워크 경로를 검토하십시오. 차단된 에지-데이터베이스 경로 테스트도 변경 기록에 남기십시오.

배포 시에는 한 번에 한 계층씩 변경하고 이전 검토 규칙을 계속 유지하십시오. 각 변경 후 요청과 로드 밸런서 대상 상태를 점검하십시오. 한 AZ에서 작동하는 구성도 다른 서브넷 연결이 적용된 다른 AZ에서 요청을 처리할 때는 실패할 수 있습니다.
