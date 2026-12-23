---
id: saa-l-4.4
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.4]
lang: ko
title: "비용 최적화 네트워크: NAT gateway, VPC endpoint, 데이터 전송 및 CloudFront"
summary: "청구되는 데이터 경로를 추적하고 endpoint 및 egress 설계를 선택하며 서비스에 필요한 가용성을 유지하면서 절감을 검증합니다."
origin: ai-draft
sources:
  - url: https://aws.amazon.com/vpc/pricing/
    title: "Amazon VPC pricing"
    checked: 2026-12-23
    expect: ["regional nat gateway pricing", "data processing"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html
    title: "Regional NAT gateways for automatic multi-AZ expansion"
    checked: 2026-12-23
    expect: ["regional nat gateway", "automatic mode"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/gateway-endpoints.html
    title: "Gateway endpoints"
    checked: 2026-12-23
    expect: ["no additional charge", "dynamodb"]
  - url: https://aws.amazon.com/privatelink/pricing/
    title: "AWS PrivateLink pricing"
    checked: 2026-12-23
    expect: ["interface endpoint pricing", "data processing"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-vpc-endpoints.html
    title: "AWS CLI reference: describe-vpc-endpoints"
    checked: 2026-12-23
    expect: ["vpcendpointtype", "routetableids"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-route-tables.html
    title: "AWS CLI reference: ec2 describe-route-tables"
    checked: 2026-12-23
    expect: ["destinationprefixlistid", "natgatewayid", "state"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/vpc-endpoints-s3.html
    title: "Gateway endpoints for Amazon S3"
    checked: 2026-12-23
    expect: ["route tables", "prefix list", "gateway endpoint"]
  - url: https://aws.amazon.com/cloudfront/pricing/
    title: "Amazon CloudFront pricing"
    checked: 2026-12-23
    expect: ["pay-as-you-go", "flat-rate"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/ce-what-is.html
    title: "Analyzing costs with AWS Cost Explorer"
    checked: 2026-12-23
    expect: ["cost explorer", "usage"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 내부 데이터 이동이 네트워크 청구서에 나타납니다
출판사는 세 AZ에 render worker를 실행합니다. worker는 같은 리전의 S3에서 영상 입력 대부분을 읽고 결과는 제3자 서비스로 보냅니다. 네트워크 보고서에 NAT 처리와 AZ 간 데이터 전송 비용이 표시됩니다. 변경 티켓은 불필요한 transit를 제거하고 AZ 장애 중에도 egress를 유지하며 실제 청구 사용량이 줄었는지 확인하도록 요구합니다.
:::

## 토폴로지를 바꾸기 전에 바이트를 추적합니다

트래픽 원본, 대상, 다음 hop을 확인합니다. 같은 바이트가 네트워크 서비스의 처리 비용과 경계 간 전송 비용을 동시에 만들 수 있습니다. 예를 들어 NAT gateway를 사용하는 프라이빗 worker의 S3 upload에는 같은 리전의 일반 데이터 전송 요금이 없더라도 NAT 처리 비용이 발생할 수 있습니다. AZ를 건너 zonal NAT로 전송하면 별도 비용이 추가될 수 있습니다. 리소스에 tag를 지정하고 Cost Explorer 데이터를 서비스, 리전, 사용 유형, 시간별로 구분합니다. 청구 내역을 트래픽 관측치 및 copy job 바이트와 비교합니다. 입력 파일 크기 증가나 batch replay도 토폴로지 회귀처럼 보일 수 있기 때문입니다.

| 트래픽 | 평가할 옵션 | 비용 또는 가용성 고려 사항 |
|---|---|---|
| 리전의 지원되는 S3 또는 DynamoDB endpoint로 가는 EC2 worker | VPC gateway endpoint | NAT 처리 없이 적격 서비스 트래픽을 라우팅하며 gateway endpoint 추가 비용 없음 |
| 지원되는 다른 AWS 서비스에 프라이빗 접근 | Interface VPC endpoint | AZ별 endpoint 시간, 처리 바이트, 데이터 전송 확인 |
| 파트너의 공개 서비스로 향하는 IPv4 egress | 적절한 NAT gateway 또는 승인된 기존 egress | NAT 시간, 처리, 전송 및 중복성 검증 |
| 공개 재사용 asset 배포 | 적절한 cache policy를 적용한 CloudFront | 요청 및 전송 사용량, cache 동작, 적용 요금제 비교 |
| 온프레미스와 AWS 간 대량 트래픽 | Direct Connect, VPN 또는 다른 적절한 전송 옵션 | 연결 비용, 전송량, 중복 용량, 전달 기한 비교 |

S3 gateway endpoint 경로는 endpoint와 연결된 route table에 적용됩니다. AWS 관리 prefix list route는 지원되는 리전의 서비스 트래픽을 처리할 수 있습니다. 다른 대상으로 향하는 요청은 기존 경로를 계속 사용할 수 있습니다. endpoint permission policy와 bucket 권한에서 render worker가 필요한 action을 허용하는지 확인합니다. gateway endpoint는 지원되는 VPC 원본에 적합합니다. 요구 사항에 온프레미스 네트워크 또는 gateway endpoint가 지원하지 않는 다른 연결 경로가 포함되면 다른 endpoint 유형을 평가합니다.

Interface endpoint는 지원되는 API 트래픽이 NAT를 거치지 않게 할 수 있고 비용과 별개로 프라이빗 접근 요구 사항을 충족할 수 있습니다. [AWS PrivateLink 가격 가이드](https://aws.amazon.com/privatelink/pricing/)는 AZ별 endpoint 시간 및 데이터 처리 비용을 설명합니다. 많은 VPC에 여러 서비스용 endpoint를 따로 배포하면 예상보다 비용이 커질 수 있습니다. endpoint 수와 AZ 배치, 처리 바이트, 추가 데이터 전송 요금을 기준선과 비교합니다. 명목 데이터 비용만 보고 endpoint를 선택하지 말고 dependency 접근성과 policy 동작도 포함합니다.

## Render worker가 실제 사용하는 endpoint를 확인합니다

[AWS CLI endpoint 예제](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-vpc-endpoints.html#examples)는 VPC의 endpoint를 확인하는 `describe-vpc-endpoints`를 소개합니다. [route table CLI 참조](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-route-tables.html)는 route destination, target, state, association 필드를 포함한 `describe-route-tables`를 문서화합니다. [S3 gateway endpoint 가이드](https://docs.aws.amazon.com/vpc/latest/privatelink/vpc-endpoints-s3.html)는 endpoint route table에 서비스 prefix-list route가 추가되고 gateway endpoint가 target이 된다고 설명합니다. 아래 읽기 전용 terminal 실습은 문서화된 명령을 기존 sandbox endpoint와 시뮬레이션된 render worker 두 개에 적용합니다. fixture ID, table association, 출력은 설명용이며 실제 리소스가 아닙니다.

첫 단계는 `VpcEndpointType`, 상태, `RouteTableIds`를 확인합니다. 두 번째 단계는 각 worker subnet에 실제로 연결된 route table을 확인합니다. route projection은 `DestinationPrefixListId`와 `DestinationCidrBlock`을 둘 다 표시하며 `GatewayId`, `NatGatewayId`, `State`도 보여 줍니다. 이를 통해 같은 테이블의 S3 서비스 경로와 기본 egress 경로를 구분합니다.

```oca-lab
{
  "id": "saa-l-4-4-s3-route-path-audit",
  "type": "terminal",
  "title": "S3로 가는 render worker 경로 추적",
  "prompt": "S3 gateway endpoint와 두 render subnet의 실제 경로를 확인합니다. 한 worker가 아직 NAT를 통해 트래픽을 보내는 이유를 찾으세요. 모든 명령은 읽기 전용이며 리소스와 출력은 시뮬레이션입니다.",
  "promptText": "aws-readonly$",
  "hostTitle": "AWS CLI v2 | VPC 경로 감사",
  "envBadge": "읽기 전용 시뮬레이션 | eu-west-1",
  "welcome": "AWS CLI 시뮬레이션입니다. ID와 응답은 교육용 fixture이며 실제 리소스가 아닙니다. 나열된 명령은 읽기 전용입니다.",
  "helpText": "Hint에서 현재 단계에 필요한 정확한 명령을 확인하세요. 이 실습은 describe-vpc-endpoints와 describe-route-tables만 시뮬레이션합니다.",
  "trademark": "Amazon VPC, Amazon S3, AWS는 Amazon.com, Inc. 또는 그 계열사의 상표입니다. OpenCert Academy는 AWS와 제휴하지 않습니다.",
  "commands": {
    "aws ec2 describe-vpc-endpoints --region eu-west-1 --vpc-endpoint-ids vpce-0123456789abcdef0 --query 'VpcEndpoints[0].{Endpoint:VpcEndpointId,Service:ServiceName,Type:VpcEndpointType,State:State,RouteTables:RouteTableIds}' --output json": "{\n  \"Endpoint\": \"vpce-0123456789abcdef0\",\n  \"Service\": \"com.amazonaws.eu-west-1.s3\",\n  \"Type\": \"Gateway\",\n  \"State\": \"available\",\n  \"RouteTables\": [\n    \"rtb-0123456789abcdef0\",\n    \"rtb-0fedcba9876543210\"\n  ]\n}",
    "aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 rtb-0abc1234def567890 --query 'RouteTables[].{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations[].{Subnet:SubnetId,Main:Main},Routes:Routes[].{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State}}' --output json": "[\n  {\n    \"RouteTable\": \"rtb-0123456789abcdef0\",\n    \"VPC\": \"vpc-0123456789abcdef0\",\n    \"Associations\": [\n      {\n        \"Subnet\": \"subnet-0aaa1111bbb222ccc\",\n        \"Main\": false\n      }\n    ],\n    \"Routes\": [\n      {\n        \"CIDR\": \"10.80.0.0/16\",\n        \"PrefixList\": null,\n        \"Gateway\": \"local\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": null,\n        \"PrefixList\": \"pl-63a5400a\",\n        \"Gateway\": \"vpce-0123456789abcdef0\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": \"0.0.0.0/0\",\n        \"PrefixList\": null,\n        \"Gateway\": null,\n        \"NAT\": \"nat-0123456789abcdef0\",\n        \"State\": \"active\"\n      }\n    ]\n  },\n  {\n    \"RouteTable\": \"rtb-0abc1234def567890\",\n    \"VPC\": \"vpc-0123456789abcdef0\",\n    \"Associations\": [\n      {\n        \"Subnet\": \"subnet-0bbb2222ccc333ddd\",\n        \"Main\": false\n      }\n    ],\n    \"Routes\": [\n      {\n        \"CIDR\": \"10.80.0.0/16\",\n        \"PrefixList\": null,\n        \"Gateway\": \"local\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": \"0.0.0.0/0\",\n        \"PrefixList\": null,\n        \"Gateway\": null,\n        \"NAT\": \"nat-0123456789abcdef0\",\n        \"State\": \"active\"\n      }\n    ]\n  }\n]",
    "aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 --query 'RouteTables[].{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations[].{Subnet:SubnetId,Main:Main},Routes:Routes[].{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State}}' --output json": "[\n  {\n    \"RouteTable\": \"rtb-0123456789abcdef0\",\n    \"VPC\": \"vpc-0123456789abcdef0\",\n    \"Associations\": [\n      {\n        \"Subnet\": \"subnet-0aaa1111bbb222ccc\",\n        \"Main\": false\n      }\n    ],\n    \"Routes\": [\n      {\n        \"CIDR\": \"10.80.0.0/16\",\n        \"PrefixList\": null,\n        \"Gateway\": \"local\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": null,\n        \"PrefixList\": \"pl-63a5400a\",\n        \"Gateway\": \"vpce-0123456789abcdef0\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": \"0.0.0.0/0\",\n        \"PrefixList\": null,\n        \"Gateway\": null,\n        \"NAT\": \"nat-0123456789abcdef0\",\n        \"State\": \"active\"\n      }\n    ]\n  }\n]"
  },
  "tasks": [
    {
      "id": "inspect-s3-gateway-endpoint",
      "prompt": "1단계: S3 endpoint 유형과 상태를 확인하고 연결된 RouteTables를 기록합니다. 이것만으로 두 서브넷이 모두 endpoint를 사용한다고 증명할 수 있나요?",
      "hint": "aws ec2 describe-vpc-endpoints --region eu-west-1 --vpc-endpoint-ids vpce-0123456789abcdef0 --query 'VpcEndpoints[0].{Endpoint:VpcEndpointId,Service:ServiceName,Type:VpcEndpointType,State:State,RouteTables:RouteTableIds}' --output json",
      "accept": [
        "^aws ec2 describe-vpc-endpoints --region eu-west-1 --vpc-endpoint-ids vpce-0123456789abcdef0 --query 'VpcEndpoints\\[0\\]\\.\\{Endpoint:VpcEndpointId,Service:ServiceName,Type:VpcEndpointType,State:State,RouteTables:RouteTableIds\\}' --output json$"
      ],
      "success": "Endpoint는 사용 가능하며 유형은 Gateway입니다. RouteTables는 endpoint에 연결된 테이블을 나열합니다. 각 worker subnet에 실제로 연결된 route table도 찾아야 합니다.",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-route-tables",
          "why": "먼저 endpoint 유형과 연결된 RouteTables를 확인합니다. 각 subnet을 검사하기 전에 describe-vpc-endpoints를 사용하세요."
        }
      ]
    },
    {
      "id": "trace-worker-route-tables",
      "prompt": "2단계: render-a와 render-b에 연결된 route table을 비교합니다. 활성 S3 prefix-list route를 찾고 render-b가 계속 NAT를 통해 나가는 이유를 설명하세요.",
      "hint": "aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 rtb-0abc1234def567890 --query 'RouteTables[].{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations[].{Subnet:SubnetId,Main:Main},Routes:Routes[].{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State}}' --output json",
      "accept": [
        "^aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 rtb-0abc1234def567890 --query 'RouteTables\\[\\]\\.\\{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations\\[\\]\\.\\{Subnet:SubnetId,Main:Main\\},Routes:Routes\\[\\]\\.\\{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State\\}\\}' --output json$"
      ],
      "success": "render-a에는 GatewayId vpce-0123456789abcdef0을 가리키는 활성 S3 prefix-list route가 있습니다. render-b는 다른 route table에 연결되어 있습니다. 해당 테이블에는 이 경로가 없고 0.0.0.0/0 대상은 NAT gateway를 사용합니다. 다음 변경 후보는 승인 절차에 따라 render-b의 route table을 endpoint에 연결하고 읽기 전용 확인을 다시 하는 것입니다. 이 실습에서는 리소스를 변경하지 마세요.",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 --query 'RouteTables\\[\\]\\.\\{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations\\[\\]\\.\\{Subnet:SubnetId,Main:Main\\},Routes:Routes\\[\\]\\.\\{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State\\}\\}' --output json$",
          "why": "결과는 유효하지만 render-a의 route table만 보여 줍니다. render-b subnet 정보는 없습니다. 두 route table ID를 포함하고 Associations.Subnet과 각 Routes 대상을 비교하세요."
        },
        {
          "match": "^aws ec2 describe-vpc-endpoints",
          "why": "Endpoint는 자신에게 연결된 route table을 알려 주지만 각 worker가 사용하는 route table은 알려 주지 않습니다. 이제 두 subnet의 route table을 검사하세요."
        }
      ]
    }
  ]
}
```

시뮬레이션 결과에서 `render-a`는 `vpce-0123456789abcdef0`으로 향하는 활성 S3 prefix-list route가 있는 테이블에 연결되어 있습니다. `render-b`는 명시적으로 다른 route table을 사용합니다. 이 테이블의 비로컬 경로는 `0.0.0.0/0`에서 NAT gateway로 향하는 경로뿐이므로 S3 public endpoint 요청은 기본 경로를 따릅니다. endpoint 상태가 `available`이라고 해서 VPC의 모든 route table에 경로가 설치되는 것은 아닙니다. worker가 gateway endpoint를 사용하려면 endpoint 명령의 `RouteTables` 목록에 해당 worker가 사용하는 route table이 포함되어야 합니다.

fixture에는 명시적인 subnet association이 표시됩니다. subnet에 명시적 연결이 없다면 VPC의 main route table을 암시적으로 사용합니다. 이 암시적 연결에서는 `describe-route-tables`가 subnet ID를 반환하지 않습니다. 경로가 없다고 판단하기 전에 `Main` association을 확인하고 main table을 검사합니다. 실제 변경에서는 worker의 route table을 S3 gateway endpoint에 연결한 뒤 추가된 prefix-list route를 확인하고 승인된 object read를 테스트하는 것이 후보 조치입니다. 이 실습에서는 변경하지 않습니다. endpoint route는 같은 리전에 해당하는 S3 트래픽에 우선 적용됩니다. 해당 route가 없으면 활성 기본 경로가 트래픽을 NAT로 보냅니다. public egress가 여전히 필요한 대상의 잔여 NAT 사용량은 별도로 기록합니다.

## AZ 복구 요구 사항을 비용 모델에 포함합니다

각 AZ에 zonal NAT gateway를 두고 프라이빗 서브넷 route를 로컬 gateway로 지정할 수 있습니다. 그러면 egress에 다른 AZ 하나만 의존하지 않고 NAT로 향하는 AZ 간 트래픽을 줄일 수 있습니다. Regional NAT gateway는 gateway ID 하나를 사용해 자동 모드에서 workload AZ로 확장할 수 있습니다. AWS는 Regional NAT gateway가 구성된 각 AZ에 시간당 요금을 부과하며 데이터 처리 및 적용 가능한 전송 요금도 청구합니다. ID가 하나라고 해서 지원되는 세 AZ의 시간 비용이 한 번만 발생하는 것은 아닙니다.

스튜디오에서 S3 gateway endpoint가 현재 월 NAT 처리량 8,000 GB를 우회할 수 있다고 추정한다고 가정합니다. 해당 바이트의 NAT 처리 절감과 남은 AZ 간 또는 인터넷 경로를 따로 모델링합니다. 파트너 서비스에 여전히 NAT가 필요하다면 NAT gateway 사용 시간은 설계 비용에 남습니다. 각 AZ를 독립적으로 사용할 수 있는 모델과 비교한 다음 S3 및 파트너 경로 모두에서 AZ별 worker를 테스트합니다. egress를 gateway 하나로 줄이는 데 기반한 절감 추정은 복구 목표를 깨뜨릴 수 있습니다.

CloudFront distribution은 원본까지 도달하는 공개 영상 preview 요청 수를 줄일 수 있습니다. 요청량, 제공한 바이트, cache hit, origin 부하, 선택한 CloudFront 요금제를 분석합니다. 리전 간 전송 및 AZ를 가로지르는 프라이빗 트래픽의 담당자를 명확히 정합니다. 각 전송을 통합하기 전에 복원력, latency 또는 데이터 이동 요건에 해당하는지 판단합니다. 최신 토폴로지를 원래 전달 기한과 새 비용 보고서 모두에 비춰 측정합니다.

:::exam-lens 청구되는 hop과 필요한 장애 경계를 찾습니다
VPC에서 시작한 적격 S3 및 DynamoDB 트래픽에는 gateway endpoint를 사용합니다. interface endpoint 요금을 NAT 및 프라이빗 연결 요구 사항과 비교합니다. Regional NAT gateway는 라우팅 구성을 단순화하며 지원되는 AZ별 시간을 계산합니다. 전체 절감을 주장하기 전에 전체 트래픽 경로와 가용성을 확인합니다.
:::

## 라우팅 변경 후 청구서를 검토합니다

배포 전에 render 처리에서 비교할 수 있는 두 시간 구간을 선택합니다. 완료한 job, S3에서 읽은 바이트, NAT 바이트, 외부 API로 보낸 바이트를 기록합니다. worker subnet 하나의 경로를 변경하고 같은 workload를 다시 실행합니다. role이 승인된 asset을 계속 읽고 예상 output을 쓸 수 있는지 확인합니다. 완료 job이 늘면 job당 route 비용은 개선되어도 전체 전송 비용은 늘 수 있습니다.

두 번째 AZ에서 프라이빗 endpoint 접근을 확인합니다. 장애 연습 중 대체 서브넷의 worker로 동일한 읽기 및 쓰기 검사를 실행합니다. 실패한다면 남은 workload를 이동하기 전에 route table 연결 및 endpoint policy를 검사합니다. 변경 후 시간별 요금과 트래픽을 검토하고 관측 수요를 기준으로 예상 월 비용을 계산합니다. 청구서에 NAT 처리가 계속 나타나면 default route를 따르는 외부 API 또는 package repository 흐름을 찾아 별도로 계산합니다.
