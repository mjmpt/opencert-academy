---
id: clf-l-3.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.1]
lang: ko
title: "AWS API 접근과 CloudFormation IaC"
summary: "CloudShell, CLI, SDK, CloudFormation, hybrid connectivity를 사용한 반복 가능한 운영을 설명합니다."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/Welcome.html
    title: "What is CloudFormation? (AWS documentation)"
    checked: 2026-11-24
    expect: ["you create a template that describes all the aws resources that you want"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli-chap-welcome.html
    title: "What is the AWS CLI? (AWS documentation)"
    checked: 2026-11-24
    expect: ["command line"]
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/types-of-cloud-computing.html
    title: "Types of cloud computing (Overview of Amazon Web Services whitepaper)"
    checked: 2026-11-24
    expect: ["hybrid deployment", "private cloud"]
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/Welcome.html
    title: "What is AWS Direct Connect? (AWS documentation)"
    checked: 2026-11-24
    expect: ["dedicated"]
  - url: https://docs.aws.amazon.com/vpn/latest/s2svpn/VPC_VPN.html
    title: "What is AWS Site-to-Site VPN? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Site-to-Site VPN"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-subnet.html
    title: "AWS::EC2::Subnet resource reference and IPv4 subnet sample"
    checked: 2026-12-23
    expect: ["subnet with an ipv4 cidr", "vpcid", "availabilityzone"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-vpc.html
    title: "AWS::EC2::VPC resource reference"
    checked: 2026-12-23
    expect: ["aws::ec2::vpc", "cidrblock"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudformation/deploy.html
    title: "AWS CLI command reference: cloudformation deploy"
    checked: 2026-12-23
    expect: ["change set", "--no-execute-changeset"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/cloudshell/latest/userguide/working-with-aws-cloudshell.html
    title: "AWS CloudShell concepts (AWS documentation)"
    checked: 2026-12-24
    expect: ["Working in AWS Regions", "AWS_REGION", "persistent storage"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instances.html
    title: "describe-instances (AWS CLI v2 command reference)"
    checked: 2026-12-24
    expect: ["--filters", "--query", "--region"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/cfn-lint.html
    title: "Validate templates with cfn-lint (AWS documentation)"
    checked: 2026-12-24
    expect: ["resource provider schemas", "before you send a template"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 반복 가능한 build와 창고 연결
물류 회사는 수작업 console 구성으로 test 재구축에 2주가 걸리고 창고의 public internet 연결도 끊깁니다. CloudFormation IaC와 VPN/Direct Connect를 선택합니다.
:::

한 물류 회사는 콘솔에서 클릭하며 첫 AWS 환경을 만들었습니다. 6개월이 지나자 아무도 세 번째 서브넷이 왜 있는지 설명하지 못했습니다. 실수 한 번 뒤에 테스트 환경을 다시 만드는 데 2주가 걸렸습니다. 창고들은 재고 시스템을 위해 AWS와 안정적이고 전용으로 연결되는 회선이 필요합니다. 현재 재고 시스템은 공용 인터넷을 통해 동작하고, 바쁜 시간대에는 연결이 끊깁니다. 팀 리더는 같은 스프린트에서 두 개의 티켓을 받습니다. "환경을 반복 가능하게 만들기"와 "창고가 AWS에 연결되는 방식 정하기"입니다.

## 알아야 할 핵심 내용

### AWS에 접근하는 방법

AWS를 다루는 모든 방식은 결국 AWS API 호출로 이어집니다. 도구마다 누가 쓰는지와 결과를 얼마나 반복해서 재현할 수 있는지가 다릅니다.

| 방법 | 설명 | 적합한 용도 |
|---|---|---|
| **AWS Management Console** | 브라우저에서 쓰는 웹 인터페이스 | 학습, 일회성 작업, 대시보드, 시각적 확인 |
| **AWS Console Mobile Application** | 휴대폰 앱 | 외부에서 경보와 리소스 확인 |
| **AWS CLI** | Windows, macOS, Linux용 명령줄 도구 | 스크립트와 터미널에서 반복 실행하는 명령 |
| **AWS CloudShell** | 이미 로그인된 CLI를 제공하는 브라우저 기반 셸 | 아무것도 설치하지 않고 빠르게 실행하는 명령 |
| **AWS SDK** | Python, Java, JavaScript, .NET, Go 등을 위한 라이브러리 | 코드에서 AWS를 호출하는 애플리케이션 |
| **코드형 인프라** | 리소스를 설명하는 템플릿이나 코드 | 버전 관리되는 반복 가능한 환경 |

### 일회성 작업과 반복 프로세스

시험에서는 이 둘을 구분하라고 요구합니다. 청구서를 보거나 경보를 확인하는 것처럼 한 번만 하는 작업은 콘솔에 적합합니다. 환경을 만들거나 서버 50대에 패치를 적용하는 것처럼 다시 할 작업은 스크립트로 만들거나 코드로 기술해야 합니다. 반복 프로세스는 사람의 실수를 줄이고, 변경 사항을 검토할 수 있게 하며, 빠른 재구축을 가능하게 합니다.

### AWS CloudFormation으로 하는 코드형 인프라

**AWS CloudFormation**을 사용하면 원하는 AWS 리소스를 설명하는 **템플릿**을 YAML 또는 JSON으로 만들 수 있습니다. CloudFormation은 이 템플릿으로 **스택**을 만들고, 올바른 순서로 리소스를 생성하며, 의존 관계도 알아서 처리합니다. 템플릿을 업데이트하고 스택을 갱신하면 리소스가 바뀌고, 스택을 삭제하면 리소스가 제거됩니다. 같은 템플릿으로 테스트 환경과 운영 환경을 똑같이 만들 수 있고, 변경 사항은 코드 검토를 거칩니다. **변경 세트**는 업데이트를 적용하기 전에 무엇이 바뀔지 보여 줍니다. **AWS Cloud Development Kit(AWS CDK)**를 사용하면 개발자가 프로그래밍 언어로 같은 인프라를 작성할 수 있으며, 이때 CloudFormation 템플릿이 생성됩니다.

### 배포 모델

AWS 개요 백서는 세 가지 클라우드 배포 모델을 설명합니다.

| 모델 | 의미 | 예시 |
|---|---|---|
| **클라우드** | 애플리케이션의 모든 부분이 클라우드에서 실행됩니다 | AWS 서비스만으로 만든 신규 스타트업 앱 |
| **하이브리드** | 클라우드 리소스를 기존 온프레미스 시스템과 연결합니다 | 창고는 온프레미스에, 재고 앱은 AWS에 있는 경우 |
| **온프레미스(프라이빗 클라우드)** | 가상화와 관리 도구를 사용해 자체 데이터센터에 리소스를 둡니다 | 퍼블릭 클라우드를 금지한 규제 기관을 위한 프라이빗 클라우드 |

기존 기업에서는 하이브리드가 가장 흔한 모델입니다. 대부분의 기업은 한꺼번에 모든 것을 옮기지 않기 때문입니다. 이 배포 모델을 IaaS, PaaS, SaaS 같은 서비스 모델과 혼동하지 마십시오. 서비스 모델은 제공자가 얼마나 많은 부분을 관리하는지를 설명합니다.

### 연결 옵션

| 옵션 | 설명 | 선택할 때 |
|---|---|---|
| **AWS Site-to-Site VPN** | 사내 네트워크와 AWS 사이를 인터넷을 통해 암호화된 IPsec 터널로 연결합니다 | 빠르게 설정할 수 있고 비용이 낮지만 성능은 인터넷 상태에 좌우됩니다 |
| **AWS Direct Connect** | 사업장이나 코로케이션 시설에서 AWS까지 전용 사설 네트워크 연결을 제공합니다 | 일정한 대역폭과 지연 시간, 대량의 데이터, 공용 인터넷을 거치지 않는 트래픽이 필요할 때 |
| **AWS Client VPN** | 노트북을 사용하는 개별 사용자를 위한 관리형 VPN | 사설 리소스가 필요한 원격 근무 직원 |

여러 회사는 이들을 함께 사용합니다. Direct Connect를 주 경로로 두고 Site-to-Site VPN을 백업으로 두는 식입니다. Direct Connect는 물리적 회선을 준비해야 하므로 설정에 더 오래 걸립니다.

## CloudShell에서 identity와 범위를 제한한 inventory 확인

CloudShell은 console session credential을 CLI에 전달합니다. 먼저 STS account/role을 확인하고, 그 후에만 정확한 Region/tag/query로 inventory를 읽습니다. 빈 결과를 피하려고 filter를 넓히지 않습니다.

```oca-lab
{
  "id": "clf-l-3-1-awscli-terminal",
  "type": "terminal",
  "title": "AWS CloudShell 읽기 전용 inventory 확인",
  "prompt": "먼저 account와 role을 확인한 뒤 eu-west-1의 training tag instance만 조사합니다. identity가 예상과 다르면 중단하세요.",
  "trademark": "Illustrative local AWS CLI fixture based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "promptText": "cloudshell$",
  "hostTitle": "AWS CloudShell read-only check",
  "envBadge": "Local AWS CLI fixture",
  "welcome": "교육용 sandbox의 예상 account는 111122223333, role은 TrainingReadOnly입니다. 예시는 로컬에서 실행되며 AWS 요청을 보내지 않습니다.",
  "helpText": "Task 1은 identity 확인입니다. Task 2는 inventory 조회이며 정확히 범위를 제한한 command가 통과한 뒤에만 예시 결과를 반환합니다. production tag command는 선택적 음성 확인이며 필수 과제가 아닙니다.",
  "commands": {
    "aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=production' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json": "[]",
    "aws ec2 describe-instances --region eu-west-2 --filters 'Name=tag:Environment,Values=training' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json": "[]"
  },
  "tasks": [
    {
      "id": "identity",
      "prompt": "Task 1: identity query를 그대로 실행합니다. account가 111122223333이고 ARN에 assumed-role/TrainingReadOnly/가 포함되는지 확인하세요. 하나라도 다르면 중단합니다.",
      "hint": "aws sts get-caller-identity --query '{Account:Account,Arn:Arn}' --output json",
      "accept": [
        "^aws sts get-caller-identity --query '\\{Account:Account,Arn:Arn\\}' --output json$"
      ],
      "output": "{\n  \"Account\": \"111122223333\",\n  \"Arn\": \"arn:aws:sts::111122223333:assumed-role/TrainingReadOnly/student\"\n}",
      "success": "교육용 account와 read-only role이 일치합니다. 이제 inventory 과제를 진행할 수 있습니다.",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-instances",
          "why": "EC2 inventory를 요청하기 전에 STS identity 확인을 실행하고 검증하세요."
        },
        {
          "match": "^aws sts get-caller-identity",
          "why": "두 identity field를 검증할 수 있도록 Account와 Arn query 및 JSON 출력을 그대로 유지하세요."
        }
      ]
    },
    {
      "id": "inventory",
      "prompt": "Task 2: identity 확인 후 eu-west-1의 training tag instance만 조회해 요청된 세 field를 반환합니다.",
      "hint": "aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=training' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json",
      "accept": [
        "^aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=training' --query 'Reservations\\[\\]\\.Instances\\[\\]\\.\\{InstanceId:InstanceId,State:State\\.Name,AZ:Placement\\.AvailabilityZone\\}' --output json$"
      ],
      "output": "[\n  {\n    \"InstanceId\": \"i-0123456789abcdef0\",\n    \"State\": \"stopped\",\n    \"AZ\": \"eu-west-1a\"\n  }\n]",
      "success": "범위를 정확히 제한한 조회에서 eu-west-1a의 stopped 교육용 instance 한 대가 반환되었습니다. Describe 작업은 상태만 읽으며 instance를 시작하거나 변경하지 않습니다.",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-instances --region eu-west-2",
          "why": "이 작업은 eu-west-1로 범위가 정해져 있습니다. eu-west-2의 빈 결과는 의도된 음성 확인이며 과제 완료가 아닙니다."
        },
        {
          "match": "^aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=production'",
          "why": "선택적 production tag 음성 확인은 빈 목록을 반환합니다. 교육용 inventory 과제의 필수 단계가 아닙니다."
        },
        {
          "match": "^aws ec2 describe-instances",
          "why": "과제 안내에 나온 Region, Environment=training filter, 세 field query와 JSON 출력을 그대로 사용하세요."
        }
      ]
    }
  ]
}
```

## CloudFormation 템플릿을 로컬에서 검증하고 변경 세트 검토하기

이 실습은 AWS의 [CloudFormation IPv4 서브넷 예제](https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-subnet.html#aws-resource-ec2-subnet--examples)를 응용합니다. 네트워크 팀은 한 파일에 VPC와 이를 참조하는 서브넷을 정의합니다. 주소 범위와 가용 영역은 예제와 다릅니다.

```oca-lab
{
  "id": "clf-l-3-1-cfn-yaml",
  "type": "code",
  "lang": "yaml",
  "file": "network.yaml",
  "title": "CloudFormation VPC와 subnet template 완성",
  "prompt": "Resources 안에 Vpc와 AppSubnetA를 정의하고 정확한 subnet property를 입력하세요. comment를 property 대신 사용하지 마세요.",
  "trademark": "Simulated AWS CloudFormation Infrastructure-as-Code exercise. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "starter": "AWSTemplateFormatVersion: \"2010-09-09\"\nDescription: Repeatable inventory network\nResources:\n  Vpc:\n    Type: AWS::EC2::VPC\n    Properties:\n      CidrBlock: 10.20.0.0/16\n  AppSubnetA:\n    Type: AWS::EC2::Subnet\n    Properties:\n      VpcId: TODO\n      CidrBlock: TODO\n      AvailabilityZone: TODO\n",
  "hint": "Resources > AppSubnetA에 Type: AWS::EC2::Subnet을 지정하세요. Properties 아래에 VpcId: !Ref Vpc, CidrBlock: 10.20.1.0/24, AvailabilityZone: eu-west-1a를 들여써서 입력하세요.",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "실제 YAML mapping의 모든 placeholder를 바꾸세요."
    }
  ],
  "tests": [
    {
      "name": "Resources 아래 AppSubnetA를 EC2 subnet으로 선언",
      "mustMatch": "^Resources:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  Vpc:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::VPC[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*10\\.20\\.0\\.0/16[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  AppSubnetA:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::Subnet[ \\t]*$",
      "okMsg": "AppSubnetA는 필요한 resource type을 가진 실제 resource mapping입니다.",
      "failMsg": "AppSubnetA를 Resources 아래에 두고 Type을 AWS::EC2::Subnet으로 설정하세요."
    },
    {
      "name": "필요한 CIDR을 가진 EC2 VPC로 Vpc 선언",
      "mustMatch": "^Resources:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  Vpc:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::VPC[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*10\\.20\\.0\\.0/16[ \\t]*$",
      "okMsg": "선언한 Vpc resource의 type과 상위 주소 범위가 예상과 일치합니다.",
      "failMsg": "참조하기 전에 Resources 아래 Vpc를 AWS::EC2::VPC, CidrBlock 10.20.0.0/16으로 선언하세요."
    },
    {
      "name": "필요한 속성을 AppSubnetA Properties 안에 배치",
      "mustMatch": "^  AppSubnetA:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::Subnet[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      VpcId:[ \\t]*!Ref[ \\t]+Vpc[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*(?:10\\.20\\.1\\.0/24|\"10\\.20\\.1\\.0/24\"|'10\\.20\\.1\\.0/24')[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      AvailabilityZone:[ \\t]*(?:eu-west-1a|\"eu-west-1a\"|'eu-west-1a')[ \\t]*$",
      "okMsg": "세 값이 subnet Properties mapping 안에 포함되어 있습니다.",
      "failMsg": "요청한 구조대로 세 값을 AppSubnetA > Properties 아래에 들여쓰기하세요."
    },
    {
      "name": "physical ID를 복사하지 않고 선언된 VPC 참조",
      "mustMatch": "^      VpcId:\\s*!Ref\\s+Vpc\\s*$",
      "okMsg": "!Ref는 subnet을 VPC logical ID에 연결하고 의존성을 선언합니다.",
      "failMsg": "실제 Properties mapping 안에 VpcId: !Ref Vpc를 사용하세요."
    },
    {
      "name": "VPC 범위 안에서 요청한 subnet CIDR 사용",
      "mustMatch": "^      CidrBlock:\\s*[\\\"\\']?10\\.20\\.1\\.0/24[\\\"\\']?\\s*$",
      "okMsg": "10.20.1.0/24는 선언된 VPC 범위 10.20.0.0/16에 포함됩니다.",
      "failMsg": "실제 CidrBlock 속성을 10.20.1.0/24로 설정하세요."
    },
    {
      "name": "예제 subnet을 eu-west-1a에 지정",
      "mustMatch": "^      AvailabilityZone:\\s*[\\\"\\']?eu-west-1a[\\\"\\']?\\s*$",
      "okMsg": "교육용 예제는 eu-west-1a에 명시적으로 배치됩니다.",
      "failMsg": "실제 AvailabilityZone 속성을 eu-west-1a로 설정하세요."
    }
  ]
}
```

```yaml
AWSTemplateFormatVersion: "2010-09-09"
Description: Repeatable inventory network
Resources:
  Vpc:
    Type: AWS::EC2::VPC
    Properties:
      CidrBlock: 10.20.0.0/16
  AppSubnetA:
    Type: AWS::EC2::Subnet
    Properties:
      VpcId: !Ref Vpc
      CidrBlock: 10.20.1.0/24
      AvailabilityZone: eu-west-1a
```

허가받은 AWS 테스트 계정에서 [AWS CLI 배포 예제](https://docs.aws.amazon.com/cli/latest/reference/cloudformation/deploy.html)를 응용해 변경 사항을 미리 확인하세요. 먼저 계정, 리전, 스택 이름을 확인하세요. `--no-execute-changeset` 옵션은 변경 세트만 만들고 리소스 변경은 적용하지 않습니다. 스택의 Change sets 탭에서 추가 사항뿐 아니라 기존 리소스의 교체나 삭제 여부도 확인하세요.

```bash
aws cloudformation deploy --template-file network.yaml \
  --stack-name inventory-test --region eu-west-1 --no-execute-changeset
```

## 실무 작동 방식

팀 리더는 첫 번째 티켓에 대한 답으로 네트워크용 CloudFormation 템플릿을 작성합니다. 다음은 축약한 버전입니다.

```text
AWSTemplateFormatVersion: "2010-09-09"
Description: Test network for the inventory app
Parameters:
  EnvName:
    Type: String
Resources:
  Vpc:
    Type: AWS::EC2::VPC
    Properties:
      CidrBlock: 10.20.0.0/16
      Tags:
        - Key: env
          Value: !Ref EnvName
  AppSubnetA:
    Type: AWS::EC2::Subnet
    Properties:
      VpcId: !Ref Vpc
      CidrBlock: 10.20.1.0/24
      AvailabilityZone: eu-west-1a
```

이제 모든 서브넷은 그 이유가 문서로 남은 상태로 존재합니다. 배포는 명령 한 줄로 끝납니다.

```text
aws cloudformation deploy --template-file network.yaml --stack-name inventory-test --parameter-overrides EnvName=test
```

스택 이름과 파라미터만 바꿔 같은 명령을 실행하면 동일한 두 번째 환경이 만들어집니다. 2주가 걸리던 재구축이 몇 분으로 줄어듭니다.

### 창고 연결 방식 선택

```text
요구 사항                           VPN     Direct Connect
2주 안에 가동                       예      아니요 (회선 준비 기간)
피크 시간대 일정한 지연 시간         아니요  예
공용 인터넷을 거치지 않는 트래픽     아니요  예
비용                                낮음    높음
```

결정 사항은 다음과 같습니다. 창고가 즉시 개선되도록 지금은 Site-to-Site VPN으로 시작하고, 주요 창고에는 Direct Connect를 주문합니다. 회선이 가동되면 VPN은 백업으로 유지합니다.

### 반복 가능한 운영 유지

팀은 일상적인 작업도 콘솔 밖으로 옮깁니다. 패치는 AWS Systems Manager에서 일정에 따라 실행하고, 변경 기록은 git에 저장된 템플릿 이력으로 남깁니다.

## 흔한 실수

- **운영 환경을 콘솔에서 수작업으로 만드는 것.** 한 번은 동작하지만 아무도 같은 방식으로 다시 만들 수 없습니다. 다시 필요할 것은 모두 CloudFormation으로 만드십시오.
- **배포 모델과 서비스 모델을 섞는 것.** 클라우드, 하이브리드, 온프레미스는 배포 모델이고, IaaS, PaaS, SaaS는 서비스 모델입니다.
- **Direct Connect가 기본적으로 암호화된다고 생각하는 것.** 이 연결은 사설이고 전용이지만 기본 암호화는 아닙니다. 필요하면 팀이 그 위에 VPN을 추가하는 등 암호화를 따로 적용합니다.
- **마감일이 다음 주인데 Direct Connect를 선택하는 것.** 물리적 회선이 필요하므로 VPN이 더 빨리 배포됩니다.
- **콘솔, CLI, SDK가 같은 API를 사용한다는 점을 잊는 것.** 어떤 도구를 쓰든 권한은 같은 방식으로 적용됩니다.

## 시험 핵심 포인트

- 설명된 작업에 맞는 콘솔, CLI, SDK 또는 코드형 인프라를 고릅니다.
- 일회성 작업과 반복 프로세스를 구분하고, 반복 프로세스에는 자동화를 우선합니다.
- 클라우드, 하이브리드, 온프레미스 배포 모델을 식별합니다.
- Site-to-Site VPN, Direct Connect, Client VPN을 배포 속도, 일관성, 사용 사례 기준으로 비교합니다.
- CloudFormation 템플릿과 스택이 코드형 인프라를 위한 AWS 서비스라는 점을 알아봅니다.

## 요약

- 콘솔, CLI, CloudShell, SDK는 모두 같은 AWS API를 호출합니다.
- 반복 작업은 수작업 클릭이 아니라 스크립트나 코드형 인프라에 둬야 합니다.
- CloudFormation은 템플릿으로 스택을 만들며, 스택을 삭제하면 리소스도 제거됩니다.
- 클라우드, 하이브리드, 온프레미스가 세 가지 배포 모델이며, 기존 기업에는 하이브리드가 흔합니다.
- Site-to-Site VPN은 빠르고 인터넷을 통해 동작하며, Direct Connect는 전용 사설 연결입니다.

:::predict 확인 전 예측: 창고는 48시간 안에 AWS로 private connectivity가 필요하고, 6개월 뒤에는 인터넷을 거치지 않는 전용 대역폭이 필요합니다. 이번 주에 연결할 경로와 지금 주문할 경로는 무엇인가요?
이번 주에는 인터넷을 통한 암호화 IPsec 터널인 AWS Site-to-Site VPN을 연결합니다. 전용 물리 회선을 준비해야 하는 AWS Direct Connect는 6개월 일정으로 주문하고 VPN을 백업 경로로 유지합니다.
:::
:::warning Deployment 및 connectivity 시험 함정
- Direct Connect는 인터넷 밖의 전용 회선이지만 기본 암호화를 제공하지 않습니다. 암호화가 필요하면 VPN 또는 MACsec을 추가합니다.
- Cloud/Hybrid/On-premises는 deployment model이고 IaaS/PaaS/SaaS는 service model입니다.
- Stack 삭제 전 DeletionPolicy와 service별 보존 조건을 확인하세요.
:::
:::exam-lens CLF-C02 Domain 3 (clf-3.1) 확인 항목
Console은 시각적 단건 작업, CLI/CloudShell은 terminal script, SDK는 application code, CloudFormation/CDK는 반복 가능한 IaC에 적합합니다. Site-to-Site VPN은 빠른 IPsec 연결, Direct Connect는 전용 회선과 긴 준비 기간, Client VPN은 개별 원격 사용자 연결입니다.
:::
