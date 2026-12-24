---
id: clf-l-3.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.1]
lang: ja
title: "AWS への deploy と operation: Console、CLI、SDK、CloudFormation、connectivity"
summary: "人やプログラムが AWS API に接続する方法、再現可能な Infrastructure as Code、CloudShell での安全な read-only 確認、deployment model と hybrid connectivity を解説します。"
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

:::brief 再現可能な構築と倉庫接続を優先する sprint
物流会社は最初の AWS 環境をコンソールで手作業構築しました。半年後には 3 つ目の subnet の理由が分からず、test 環境の再構築に 2 週間かかっています。倉庫から在庫システムへの public internet 接続も繁忙時間に途切れます。2 つの ticket を解決するには **AWS CloudFormation による Infrastructure as Code** と、**AWS Site-to-Site VPN** と **AWS Direct Connect** の適切な選択が必要です。
:::

## AWS API を操作する方法

ある物流企業は、コンソールをクリックしながら最初の AWS 環境を構築しました。半年後、3 つ目のサブネットがなぜ存在するのか誰も説明できず、設定ミス後にテスト環境を再構築するのに 2 週間もかかりました。さらに、倉庫から在庫システムへの接続は現在パブリックインターネット経由で繁忙期に途切れるため、プライベートで安定した回線も求められています。チームリーダーには同じスプリントで 2 つのチケットが割り当てられました。「環境を再現可能にすること」と「倉庫を AWS へどう接続するか決めること」です。

### 使い分けの概要

### AWS へのアクセス方法

AWS を操作する方法はどれも最終的に同じ AWS API 呼び出しに行き着きます。異なるのは誰が使うかと、結果の再現性です。

| 方法 | 概要 | 最適な用途 |
|---|---|---|
| **AWS Management Console** | ブラウザ上の Web インターフェース | 学習、一度きりの作業、ダッシュボード確認、視覚的なチェック |
| **AWS Console Mobile Application** | スマートフォンアプリ | 外出先でのアラームやリソースの確認 |
| **AWS CLI** | Windows、macOS、Linux 向けのコマンドラインツール | ターミナルからのスクリプト実行や反復可能なコマンド |
| **AWS CloudShell** | CLI がサインイン済みのブラウザベースシェル | 何もインストールせずにすばやくコマンドを実行する |
| **AWS SDK** | Python、Java、JavaScript、.NET、Go などのライブラリ | コードから AWS を呼び出すアプリケーション |
| **Infrastructure as Code** | リソースを記述するテンプレートやコード | バージョン管理下での再現可能な環境構築 |

### 一度きりの操作か、反復可能なプロセスか

試験ではこれらを区別できることが問われます。請求書の確認やアラームの確認といった一度きりのタスクにはコンソールが適しています。環境の構築や 50 台のサーバーへのパッチ適用など、再び実行する作業はスクリプト化するかコードとして記述すべきです。反復可能なプロセスにより人的ミスが減り、変更をレビューでき、迅速に再構築できます。

#
## AWS CloudShell で identity と scope を限定した inventory を読む

AWS CloudShell はサインイン済み AWS Management Console から起動する browser-managed shell です。Console session の認証情報を AWS CLI に渡すため、長期 key を terminal にコピーしません。選択した Region ごとに shell 環境が動き、`AWS_REGION` が CLI の既定値を設定します。command に付けた `--region` はその既定値を上書きします。Console selector と CLI override は context を指定するもので、role に対象 account の権限がある証明ではありません。

読み取り専用 ticket では、最初に STS で account と principal を確認します。fixture の想定値は account `111122223333`、assumed `TrainingReadOnly` role です。どちらかが違えば停止し、別 profile、Region、role に切り替えて一致させようとしません。identity が合った後だけ EC2 `describe-instances` を `eu-west-1` と `Environment=training` tag filter で実行します。JMESPath query は instance ID、state、Availability Zone に結果を絞ります。fixture では 1 台が stopped 状態で `eu-west-1a` にあります。stopped でも attached EBS など保持中の resource は課金される可能性があります。通常の stopped instance では compute 課金は止まりますが、関連リソースや契約を含めて確認します。返された field 以外の状態を query から推測しません。

tag を外して空結果を避けるのは危険です。fixture で `production` に tag を変えると `[]` が返ります。正しい対応は一致する training record がないと報告することであり、読み取り範囲を広げることではありません。誤った Region も空結果になります。環境 badge はローカル simulation を示すだけで、AWS 接続を作らず、実ユーザーの権限も証明しません。CloudShell の home storage は Region ごとで容量が限られ、同じ home が別 Region に付いて回るわけではありません。session 終了時に一時領域は再利用されるため、必要なファイルは対応する home に保存し、認証情報は残しません。API 要求は現在の principal と policy で認可されます。STS が成功しても EC2 権限までは保証しません。拒否された場合は error を保存し sandbox owner に相談します。

```oca-lab
{
  "id": "clf-l-3-1-awscli-terminal",
  "type": "terminal",
  "title": "AWS CloudShell でトレーニング用アカウントを読み取り専用で確認する",
  "prompt": "最初にトレーニングアカウントとロールを確認します。その後に限り eu-west-1 の training tag 付き instance を調べます。ID が想定外なら中止してください。",
  "trademark": "Illustrative local AWS CLI fixture based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "promptText": "cloudshell$",
  "hostTitle": "AWS CloudShell 読み取り専用確認",
  "envBadge": "ローカル AWS CLI fixture",
  "welcome": "トレーニング用 sandbox: 想定 account は 111122223333、role は TrainingReadOnly です。fixture はローカルで動作し、AWS へ要求を送りません。",
  "helpText": "Task 1 は identity 確認です。Task 2 は inventory で、正確に scope された command が通った後にのみ fixture output を返します。production tag の command は任意の否定確認であり、必須課題ではありません。",
  "commands": {
    "aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=production' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json": "[]",
    "aws ec2 describe-instances --region eu-west-2 --filters 'Name=tag:Environment,Values=training' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json": "[]"
  },
  "tasks": [
    {
      "id": "identity",
      "prompt": "Task 1: identity query を正確に実行します。account が 111122223333 で、ARN に assumed-role/TrainingReadOnly/ が含まれることを確認します。どちらかが異なれば中止してください。",
      "hint": "aws sts get-caller-identity --query '{Account:Account,Arn:Arn}' --output json",
      "accept": [
        "^aws sts get-caller-identity --query '\\{Account:Account,Arn:Arn\\}' --output json$"
      ],
      "output": "{\n  \"Account\": \"111122223333\",\n  \"Arn\": \"arn:aws:sts::111122223333:assumed-role/TrainingReadOnly/student\"\n}",
      "success": "identity はトレーニング account と read-only role に一致しました。inventory task を実行できます。",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-instances",
          "why": "EC2 inventory を要求する前に STS identity check を実行して確認してください。"
        },
        {
          "match": "^aws sts get-caller-identity",
          "why": "Account と Arn の query および JSON output を正確に保ち、両方の identity field を確認してください。"
        }
      ]
    },
    {
      "id": "inventory",
      "prompt": "Task 2: identity の確認後、eu-west-1 の training tag 付き instance のみを一覧し、要求された 3 field を返します。",
      "hint": "aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=training' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json",
      "accept": [
        "^aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=training' --query 'Reservations\\[\\]\\.Instances\\[\\]\\.\\{InstanceId:InstanceId,State:State\\.Name,AZ:Placement\\.AvailabilityZone\\}' --output json$"
      ],
      "output": "[\n  {\n    \"InstanceId\": \"i-0123456789abcdef0\",\n    \"State\": \"stopped\",\n    \"AZ\": \"eu-west-1a\"\n  }\n]",
      "success": "scope を正確に指定した読み取りで、eu-west-1a に stopped の training instance が 1 台返りました。Describe 操作は状態を読むだけで、instance を起動・変更しません。",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-instances --region eu-west-2",
          "why": "この ticket の対象は eu-west-1 です。eu-west-2 の空結果は意図した否定確認で、課題の完了ではありません。"
        },
        {
          "match": "^aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=production'",
          "why": "任意の production tag 否定確認は空の一覧を返します。training inventory task では必須ではありません。"
        },
        {
          "match": "^aws ec2 describe-instances",
          "why": "task hint の Region、Environment=training filter、3 field query、JSON output を正確に維持してください。"
        }
      ]
    }
  ]
}
```

## Interactive lab: CloudFormation YAML template を完成させる

AWS の [CloudFormation IPv4 subnet example](https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-subnet.html#aws-resource-ec2-subnet--examples) を応用します。ここでは VPC と subnet の両方を同じ file に記述します。`AppSubnetA` を logical ID `Vpc` に結び、VPC `10.20.0.0/16` 内の `10.20.1.0/24` と `eu-west-1a` を指定します。これは local check であり AWS account も deployment request も不要です。

```oca-lab
{
  "id": "clf-l-3-1-cfn-yaml",
  "type": "code",
  "lang": "yaml",
  "file": "network.yaml",
  "title": "CloudFormation VPC と subnet を完成して検証する",
  "prompt": "network.yaml の Resources に Vpc と AppSubnetA resource を定義します。subnet は Type AWS::EC2::Subnet、Properties block、VpcId: !Ref Vpc、CidrBlock 10.20.1.0/24、AvailabilityZone eu-west-1a を使います。YAML property の代わりに comment を置かないでください。",
  "trademark": "Simulated AWS CloudFormation Infrastructure-as-Code exercise. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "starter": "AWSTemplateFormatVersion: \"2010-09-09\"\nDescription: Repeatable inventory network\nResources:\n  Vpc:\n    Type: AWS::EC2::VPC\n    Properties:\n      CidrBlock: 10.20.0.0/16\n  AppSubnetA:\n    Type: AWS::EC2::Subnet\n    Properties:\n      VpcId: TODO\n      CidrBlock: TODO\n      AvailabilityZone: TODO\n",
  "hint": "Resources > AppSubnetA 内で Type: AWS::EC2::Subnet とし、Properties の下に VpcId: !Ref Vpc、CidrBlock: 10.20.1.0/24、AvailabilityZone: eu-west-1a を indent してください。",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "実際の YAML mapping にある placeholder をすべて置き換えてください。"
    }
  ],
  "tests": [
    {
      "name": "Resources 配下で AppSubnetA を EC2 subnet として定義",
      "mustMatch": "^Resources:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  Vpc:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::VPC[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*10\\.20\\.0\\.0/16[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  AppSubnetA:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::Subnet[ \\t]*$",
      "okMsg": "AppSubnetA は必要な resource type を持つ実際の resource mapping です。",
      "failMsg": "AppSubnetA を Resources 配下に置き、Type を AWS::EC2::Subnet にしてください。"
    },
    {
      "name": "必要な CIDR を持つ EC2 VPC として Vpc を定義",
      "mustMatch": "^Resources:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  Vpc:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::VPC[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*10\\.20\\.0\\.0/16[ \\t]*$",
      "okMsg": "定義した Vpc resource は想定 type と親 CIDR range を持ちます。",
      "failMsg": "参照する前に Resources 配下で Vpc を AWS::EC2::VPC、CidrBlock 10.20.0.0/16 として定義してください。"
    },
    {
      "name": "必要な property を AppSubnetA の Properties 内に配置",
      "mustMatch": "^  AppSubnetA:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::Subnet[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      VpcId:[ \\t]*!Ref[ \\t]+Vpc[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*(?:10\\.20\\.1\\.0/24|\"10\\.20\\.1\\.0/24\"|'10\\.20\\.1\\.0/24')[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      AvailabilityZone:[ \\t]*(?:eu-west-1a|\"eu-west-1a\"|'eu-west-1a')[ \\t]*$",
      "okMsg": "3 つの値は subnet の Properties mapping 配下にあります。",
      "failMsg": "3 つの値を AppSubnetA > Properties の下に正しく indent してください。"
    },
    {
      "name": "physical ID をコピーせず、定義済み VPC を参照",
      "mustMatch": "^      VpcId:\\s*!Ref\\s+Vpc\\s*$",
      "okMsg": "!Ref は subnet を VPC logical ID に接続し、依存関係を定義します。",
      "failMsg": "実際の Properties mapping 内で VpcId: !Ref Vpc を指定してください。"
    },
    {
      "name": "VPC range 内で要求された subnet CIDR を使用",
      "mustMatch": "^      CidrBlock:\\s*[\\\"\\']?10\\.20\\.1\\.0/24[\\\"\\']?\\s*$",
      "okMsg": "10.20.1.0/24 は定義済み VPC range 10.20.0.0/16 内です。",
      "failMsg": "実際の CidrBlock property を 10.20.1.0/24 にしてください。"
    },
    {
      "name": "例の subnet を eu-west-1a に固定",
      "mustMatch": "^      AvailabilityZone:\\s*[\\\"\\']?eu-west-1a[\\\"\\']?\\s*$",
      "okMsg": "training example は eu-west-1a に明示的に配置されています。",
      "failMsg": "実際の AvailabilityZone property を eu-west-1a にしてください。"
    }
  ]
}
```


**AWS CloudFormation** を使うと、必要な AWS リソースを YAML または JSON の**テンプレート**として記述できます。CloudFormation は依存関係を解決しながら正しい順序でリソースを**スタック**として作成します。テンプレートとスタックを更新すればリソースが変更され、スタックを削除すればリソースが削除されます。同じテンプレートでテスト環境と本番環境を同一に構築でき、変更はコードレビューを通せます。**変更セット（Change sets）**を使うと、適用前に更新内容を確認できます。**AWS Cloud Development Kit（AWS CDK）**を使えば、開発者がプログラミング言語で同じインフラを記述し、CloudFormation テンプレートを生成できます。

### デプロイモデル

AWS の概要ホワイトペーパーでは、3 つのクラウドデプロイモデルが説明されています。

| モデル | 意味 | 例 |
|---|---|---|
| **クラウド** | アプリケーションのすべての部分がクラウド上で稼働する | AWS サービスのみで構築されたスタートアップの新規アプリ |
| **ハイブリッド** | クラウドのリソースと既存のオンプレミスシステムを接続する | オンプレミスの倉庫システムと AWS 上の在庫アプリ |
| **オンプレミス（プライベートクラウド）** | 仮想化・管理ツールを使って自社データセンター内でリソースを運用する | パブリッククラウドを禁止する規制向けのプライベートクラウド |

すべてのシステムを一度に移行できる企業は少ないため、既存企業ではハイブリッドが最も一般的です。なお、デプロイモデルを、プロバイダーの管理範囲を表すサービスモデル（IaaS、PaaS、SaaS）と混同しないようにしましょう。

## template を検証して change set をレビューしてから適用する

CloudFormation template を送る前に local linter で schema エラーを調べます。公式 `cfn-lint` は resource provider schema と追加 rule を検証しますが、deployment を行うものではありません。この lesson の sandbox では `cfn-lint` 1.64.0 が既知の reference を受理し、AZ を教材で明示するための W3010 notice を 1 件返します。これは固定例で想定された notice で、syntax failure ではありません。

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

YAML として正しくても CloudFormation template として無効な場合があります。`VpcId` は `AppSubnetA.Properties` 内に置き、VPC logical ID と同じ `Vpc` を参照し、subnet CIDR が VPC range 内に入ることを確認します。`#` comment は property ではなく、indent が違う行も subnet resource の一部ではありません。reference には route table、internet gateway、public route がないため、subnet address の定義であり internet reachability は示しません。

承認済み test account では、変更を実行する前に change set を作成して提案内容を確認します。`--no-execute-changeset` は作成後に停止します。account、Region、stack name と、追加・置換・削除の対象を確認してください。既存 subnet の置換があれば、その subnet の利用者と移行時期を調整するまで適用しません。

```bash
aws cloudformation deploy --template-file network.yaml \
  --stack-name inventory-test --region eu-west-1 --no-execute-changeset
```

`Vpc` と `AppSubnetA` は template 内の logical ID です。`!Ref Vpc` は target account の実 VPC ID に解決され、CloudFormation が VPC 作成後に subnet を作る依存関係も示します。local validation は権限、quota、live service availability、既存 resource 置換の安全性を確認しません。deployment failure では stack event を読み、template を source of truth として保ちます。緊急の手動変更をした場合も後で IaC に反映してください。

## デプロイモデルと hybrid connectivity options

| オプション | 概要 | 選ぶべき場面 |
|---|---|---|
| **AWS Site-to-Site VPN** | 自社ネットワークと AWS 間のインターネット経由の暗号化 IPsec トンネル | すばやく低コストに導入したい場合（性能はインターネット回線に依存） |
| **AWS Direct Connect** | 自社拠点またはコロケーション施設から AWS への専用プライベートネットワーク接続 | 安定した帯域幅とレイテンシー、大容量データ転送、パブリックインターネットを通さない通信が必要な場合 |
| **AWS Client VPN** | ノート PC などの個別ユーザー向けマネージド VPN | リモート勤務の従業員がプライベートリソースへアクセスする場合 |

多くの企業ではこれらを組み合わせ、メイン経路に Direct Connect、バックアップに Site-to-Site VPN を利用します。Direct Connect は物理回線の開通が必要なため、導入に時間がかかります。

### よくある落とし穴

- **本番環境をコンソールで手作業構築すること。** 一度は動いても、誰も同じ構成を再現できません。再構築が必要になるものは CloudFormation を使います。
- **デプロイモデルとサービスモデルを混同すること。** クラウド、ハイブリッド、オンプレミスはデプロイモデル、IaaS、PaaS、SaaS はサービスモデルです。
- **Direct Connect がデフォルトで暗号化されていると思い込むこと。** 専用・プライベートな回線ですが、暗号化が必要な場合は上に VPN を組み合わせるなど別途対策します。
- **来週が期限なのに Direct Connect を選ぶこと。** 物理回線が必要なため時間がかかります。迅速に導入するなら VPN です。
- **コンソール、CLI、SDK が同じ API を呼んでいることを忘れること。** どのツールを使っても IAM 権限は同じように適用されます。

### 試験のポイント

- 説明されたタスクに対し、コンソール、CLI、SDK、Infrastructure as Code の中から最適な手段を選ぶ。
- 一度きりの操作と反復可能なプロセスを区別し、後者には自動化を選ぶ。
- クラウド、ハイブリッド、オンプレミスの各デプロイモデルを識別する。
- 導入速度、安定性、ユースケースの観点で Site-to-Site VPN、Direct Connect、Client VPN を比較する。
- Infrastructure as Code の AWS サービスとして CloudFormation のテンプレートとスタックを理解する。

### まとめ

- コンソール、CLI、CloudShell、SDK はいずれも同じ AWS API を呼び出します。
- 反復する作業は手動クリックではなくスクリプトや Infrastructure as Code にまとめます。
- CloudFormation はテンプレートからスタックを作成し、スタック削除でリソースも削除します。
- デプロイモデルはクラウド、ハイブリッド、オンプレミスの 3 つで、既存企業ではハイブリッドが一般的です。
- Site-to-Site VPN はインターネット経由で迅速に導入でき、Direct Connect は専用のプライベート接続を提供します。

:::predict 確認前に予測する: 倉庫には **48 時間以内の private connectivity** が必要で、6 か月後には internet を通らない安定帯域も求められます。今週どの path を有効にし、6 か月後向けに何を発注しますか。
**今週は AWS Site-to-Site VPN** を既存 internet link 上に導入し、**AWS Direct Connect** は回線開通に時間がかかるため先行して発注します。Direct Connect が使えるようになった後も、VPN を backup として残す場合は routing と failover を計画・試験します。
:::

:::warning deployment と接続のよくある落とし穴
- 本番構成を console の手作業だけで作らないでください。繰り返す構築には review 可能な CloudFormation を使います。
- Cloud、Hybrid、On-premises は deployment model、IaaS/PaaS/SaaS は service model です。
- Direct Connect は専用 private connectivity ですが、標準で暗号化されるとは限りません。必要な場合は別途暗号化を設計します。
- 期限が 48 時間なら Direct Connect の回線開通だけに依存しないでください。
- Console、CLI、SDK は AWS API を呼び出し、同じ principal 権限が適用されます。
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.1) の確認点
- 一度限りの visual check には console、repeatable administration には CLI/CloudShell、application code には SDK、宣言型 IaC には CloudFormation を選びます。
- CloudFormation template は stack としてリソースを宣言し、change set で適用前の差分を確認します。
- Cloud、Hybrid、On-premises の deployment model を IaaS/PaaS/SaaS と区別します。
- Site-to-Site VPN は internet 上の暗号化 IPsec tunnel、Direct Connect は専用回線、Client VPN は個別 remote user 向けです。
:::
