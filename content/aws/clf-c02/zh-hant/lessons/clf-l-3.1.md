---
id: clf-l-3.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.1]
lang: zh-hant
title: "在 AWS 上部署與維運的方式：主控台、CLI、SDK、CloudFormation 與連線選項"
summary: "了解人員與程式如何存取 AWS、為何基礎設施即程式碼優於手動點擊、雲端與混合及地端部署模型，以及站點連接至 AWS 的各種選項。"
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
:::brief 衝刺優先事項：可重複建置與倉庫連線
一家物流公司在主控台中手動建立了第一個 AWS 環境；六個月後，沒有人知道第三個子網路當初為何存在，而重建測試環境竟花了整整兩週。同時，各倉庫需要穩定的私人連線來存取 AWS 庫存系統，因為公網中斷會嚴重影響尖峰揀貨作業。要同時解決這兩張工單，需要導入**基礎設施即程式碼（AWS CloudFormation）**，並清楚區分 **AWS Site-to-Site VPN** 與 **AWS Direct Connect** 的適用場景。
:::

## 與 AWS API 互動的方式

主控台、CLI 與 SDK 都是向 AWS API 發送經過驗證的請求，授權結果取決於目前作用中的主體與 API 動作。主控台工作流程可能會代表維運人員呼叫多項 API；CloudFormation 在操作堆疊資源時，也可以使用預先設定的服務角色。

| 存取工具 | 介面 | 最適合的使用情境 |
|---|---|---|
| **AWS Management Console** | 瀏覽器圖形介面（搭配 **AWS Console Mobile App** 進行值班檢查） | 學習、探索、檢視儀表板、一次性視覺化檢查 |
| **AWS CLI** 與 **AWS CloudShell** | 命令列工具（`aws ...`）；**CloudShell** 在瀏覽器中預先完成驗證，無需本機安裝 | 可重複執行的管理指令碼與快速終端機任務 |
| **AWS SDKs** | 程式語言函式庫（Python、Java、JS、Go、.NET） | 在應用程式程式碼中直接呼叫 AWS 服務 |
| **AWS CloudFormation** 與 **AWS CDK** | 宣告式 YAML/JSON **範本**以**堆疊（stacks）**部署（可搭配 **Change Sets** 預覽變更）；**CDK** 使用熟悉的程式語言產生範本 | 為測試與正式環境提供可重複、可版本控制的**基礎設施即程式碼（IaC）** |

請將主控台保留給**一次性操作**，並使用 CLI 指令碼、**AWS Systems Manager** 或 **CloudFormation** 來執行**可重複的流程**，讓環境維持一致且可供稽核。

## 在 AWS CloudShell 中讀取身分與限縮範圍的清冊

AWS CloudShell 是由瀏覽器託管的 Shell，可從已登入的 AWS Management Console 直接啟動。它會將主控台工作階段憑證轉交給 AWS CLI，因此維運人員不必將長期金鑰複製到終端機。CloudShell 環境具 Region 感知特性：選擇 Region 會於該 Region 啟動 Shell 環境，並透過 `AWS_REGION` 環境變數設定 CLI 預設值。命令層級的 `--region` 參數則可針對該指令覆寫預設值。主控台選擇器與明確的 CLI 覆寫都是相關脈絡控制，但它們本身不能證明作用中角色有權存取目標帳戶。

本維運請求刻意設計為唯讀操作。首先使用 STS 確認帳戶與主體；預期的模擬資料是帳戶 `111122223333` 以及所擔任的 `TrainingReadOnly` 角色。只要有任何一項不符，請立即停止，切勿嘗試切換其他設定檔、Region 或角色來強行符合條件。唯有在身分驗證通過後，才使用 EC2 的 `describe-instances`，明確指定 `eu-west-1` Region 與 `Environment=training` 標籤篩選條件。JMESPath 會將回傳的 reservation 結果精簡為執行個體 ID、狀態與 Availability Zone。本機模擬資料中唯一的結果是位於 `eu-west-1a` 且已停止（stopped）的執行個體。已停止並不代表完全免費：附加的 EBS 儲存空間與其他保留資源仍可能產生費用，而一般已停止執行個體的運算費用則通常會停止。此查詢僅能證明該回應所回傳的欄位內容。

一個常見但不安全的捷徑，是在拿到空結果後直接移除篩選條件。在模擬資料中，將請求標籤改成 `production` 會刻意回傳 `[]`；正確作法是回報查無符合條件的訓練環境紀錄，而非擴大讀取範圍。指定錯誤的 Region 同樣會回傳空集合。環境徽章明確標示這是本機模擬環境，它不會建立任何真實 AWS 連線，也無法證明真實使用者的權限是否足夠。在真實訓練帳戶中，請使用核准的唯讀角色與必要的帳戶邊界。

CloudShell 的主目錄儲存空間是特定於單一 Region 且容量有限的，同一個主目錄不會跟著使用者切換到其他 Region。暫存路徑則會在工作階段結束時回收。需要保留的檔案請放在受支援的主目錄中，不要把暫存檔當成持久證據，也絕不可將憑證儲存在課程輸出裡。此外，能開啟 CloudShell 並不代表跳過帳戶存取控制。AWS 仍會依據目前主體及其原則逐筆授權 API 請求。身分查詢成功並不代表後續的 EC2 動作一定被允許；若清冊查詢遭到拒絕，請保留錯誤訊息並請沙箱管理員檢視角色權限，切勿在基礎練習中自行提升權限。

此練習呼應了考試中的介面選擇目標：主控台適合視覺探索，CloudShell 適合免本機安裝的互動式 CLI，本機 CLI 適合指令碼管理，SDK 適合應用程式程式碼，CloudFormation 則適合宣告式、可重複的資源管理。它不會要求學習者修改任何基礎設施。

```oca-lab
{
  "id": "clf-l-3-1-awscli-terminal",
  "type": "terminal",
  "title": "在 AWS CloudShell 中檢查唯讀訓練帳戶",
  "prompt": "請先確認訓練帳戶與角色，接著才檢查 eu-west-1 中帶有 training 標籤的執行個體。若身分不符，請立即停止。",
  "trademark": "Illustrative local AWS CLI fixture based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "promptText": "cloudshell$",
  "hostTitle": "AWS CloudShell 唯讀檢查",
  "envBadge": "本機 AWS CLI 模擬資料",
  "welcome": "訓練沙箱：預期帳戶為 111122223333，角色為 TrainingReadOnly。此模擬資料僅在本機執行，不會發送任何 AWS 請求。",
  "helpText": "任務 1 為身分檢查。任務 2 為清冊查詢，只有在確切的限縮指令通過後才會回傳模擬輸出。production 標籤指令屬於選用的反向檢查，非必要任務。",
  "commands": {
    "aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=production' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json": "[]",
    "aws ec2 describe-instances --region eu-west-2 --filters 'Name=tag:Environment,Values=training' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json": "[]"
  },
  "tasks": [
    {
      "id": "identity",
      "prompt": "任務 1：執行確切的身分查詢指令。確認帳戶為 111122223333 且 ARN 包含 assumed-role/TrainingReadOnly/。若有任一項失敗請停止。",
      "hint": "aws sts get-caller-identity --query '{Account:Account,Arn:Arn}' --output json",
      "accept": [
        "^aws sts get-caller-identity --query '\\{Account:Account,Arn:Arn\\}' --output json$"
      ],
      "output": "{\n  \"Account\": \"111122223333\",\n  \"Arn\": \"arn:aws:sts::111122223333:assumed-role/TrainingReadOnly/student\"\n}",
      "success": "身分符合訓練帳戶與唯讀角色，現在可以進行清冊查詢任務。",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-instances",
          "why": "在請求任何 EC2 清冊之前，請先執行並驗證 STS 身分檢查。"
        },
        {
          "match": "^aws sts get-caller-identity",
          "why": "請保留確切的 Account 與 Arn 查詢及 JSON 輸出格式，以便檢查兩個身分欄位。"
        }
      ]
    },
    {
      "id": "inventory",
      "prompt": "任務 2：在確認身分後，僅列出 eu-west-1 中帶有 training 標籤的執行個體並回傳三個指定欄位。",
      "hint": "aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=training' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json",
      "accept": [
        "^aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=training' --query 'Reservations\\[\\]\\.Instances\\[\\]\\.\\{InstanceId:InstanceId,State:State\\.Name,AZ:Placement\\.AvailabilityZone\\}' --output json$"
      ],
      "output": "[\n  {\n    \"InstanceId\": \"i-0123456789abcdef0\",\n    \"State\": \"stopped\",\n    \"AZ\": \"eu-west-1a\"\n  }\n]",
      "success": "限縮範圍的精準讀取回傳了一台位於 eu-west-1a 的已停止訓練執行個體。Describe 操作僅讀取狀態，不會啟動或修改執行個體。",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-instances --region eu-west-2",
          "why": "此工單限定在 eu-west-1。eu-west-2 的空回應是刻意的反向檢查，不代表完成任務。"
        },
        {
          "match": "^aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=production'",
          "why": "此選用的 production 標籤反向檢查會回傳空清單，並非訓練清冊任務的必要步驟。"
        },
        {
          "match": "^aws ec2 describe-instances",
          "why": "請保留任務提示中的確切 Region、Environment=training 篩選條件、三欄位查詢與 JSON 輸出。"
        }
      ]
    }
  ]
}
```

## 互動實驗：完成宣告式 CloudFormation YAML 範本

本練習改編自官方 [CloudFormation IPv4 子網路範例](https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-subnet.html#aws-resource-ec2-subnet--examples)。官方範例展示子網路如何參照範本中另一處定義的 VPC。在這裡，網路團隊會在同一個檔案中控管兩項資源，並使用不同的位址範圍與 Availability Zone。

請完成 `network.yaml`，將 `AppSubnetA` 連結至 `Vpc` 邏輯 ID，並在 VPC 的 `10.20.0.0/16` 範圍內選用 `10.20.1.0/24`。子網路屬性必須正確縮排於 `AppSubnetA` 之下。選擇 `eu-west-1a` 會將此子網路置於 `eu-west-1` 的其中一個 Availability Zone 內。此頁面僅於本機檢查範例值，不需 AWS 帳戶，也不會發送任何部署請求。

```oca-lab
{
  "id": "clf-l-3-1-cfn-yaml",
  "type": "code",
  "lang": "yaml",
  "file": "network.yaml",
  "title": "完成並驗證 CloudFormation VPC 與子網路",
  "prompt": "完成 network.yaml，使 Resources 同時包含 Vpc 資源與 AppSubnetA 資源。該子網路必須使用 Type AWS::EC2::Subnet、Properties 區塊、VpcId: !Ref Vpc、CidrBlock 10.20.1.0/24 與 AvailabilityZone eu-west-1a。請勿使用註解取代 YAML 屬性。",
  "trademark": "Simulated AWS CloudFormation Infrastructure-as-Code exercise. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "starter": "AWSTemplateFormatVersion: \"2010-09-09\"\nDescription: Repeatable inventory network\nResources:\n  Vpc:\n    Type: AWS::EC2::VPC\n    Properties:\n      CidrBlock: 10.20.0.0/16\n  AppSubnetA:\n    Type: AWS::EC2::Subnet\n    Properties:\n      VpcId: TODO\n      CidrBlock: TODO\n      AvailabilityZone: TODO\n",
  "hint": "在 Resources > AppSubnetA 下，使用 Type: AWS::EC2::Subnet 並於縮排的 Properties 中填入 VpcId: !Ref Vpc、CidrBlock: 10.20.1.0/24、AvailabilityZone: eu-west-1a。",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "請將實際 YAML 對應中的每個預留位置都替換掉。"
    }
  ],
  "tests": [
    {
      "name": "在 Resources 下將 AppSubnetA 宣告為 EC2 子網路",
      "mustMatch": "^Resources:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  Vpc:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::VPC[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*10\\.20\\.0\\.0/16[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  AppSubnetA:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::Subnet[ \\t]*$",
      "okMsg": "AppSubnetA 已成為具有所需資源類型的真實資源對應。",
      "failMsg": "請將 AppSubnetA 放在 Resources 下，並將其 Type 設為 AWS::EC2::Subnet。"
    },
    {
      "name": "將 Vpc 宣告為具有所需 CIDR 的 EC2 VPC",
      "mustMatch": "^Resources:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  Vpc:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::VPC[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*10\\.20\\.0\\.0/16[ \\t]*$",
      "okMsg": "所宣告的 Vpc 資源具有預期的類型與上層位址範圍。",
      "failMsg": "在參照 Vpc 之前，請先在 Resources 下將其宣告為 AWS::EC2::VPC，且 CidrBlock 為 10.20.0.0/16。"
    },
    {
      "name": "將必要屬性放在 AppSubnetA 的 Properties 中",
      "mustMatch": "^  AppSubnetA:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::Subnet[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      VpcId:[ \\t]*!Ref[ \\t]+Vpc[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*(?:10\\.20\\.1\\.0/24|\"10\\.20\\.1\\.0/24\"|'10\\.20\\.1\\.0/24')[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      AvailabilityZone:[ \\t]*(?:eu-west-1a|\"eu-west-1a\"|'eu-west-1a')[ \\t]*$",
      "okMsg": "三個屬性值已正確巢狀位於子網路 Properties 對應之下。",
      "failMsg": "請將這三個值依照要求結構縮排於 AppSubnetA > Properties 之下。"
    },
    {
      "name": "參照所宣告的 VPC 而非寫死實體 ID",
      "mustMatch": "^      VpcId:\\s*!Ref\\s+Vpc\\s*$",
      "okMsg": "!Ref 會將子網路連接至 VPC 邏輯 ID 並宣告相依關係。",
      "failMsg": "請在實際的 Properties 對應中使用 VpcId: !Ref Vpc。"
    },
    {
      "name": "使用位於 VPC 範圍內的指定子網路 CIDR",
      "mustMatch": "^      CidrBlock:\\s*[\\\"\\']?10\\.20\\.1\\.0/24[\\\"\\']?\\s*$",
      "okMsg": "10.20.1.0/24 位於所宣告的 10.20.0.0/16 VPC 範圍內。",
      "failMsg": "請將實際的 CidrBlock 屬性設為 10.20.1.0/24。"
    },
    {
      "name": "將範例之網路固定在 eu-west-1a",
      "mustMatch": "^      AvailabilityZone:\\s*[\\\"\\']?eu-west-1a[\\\"\\']?\\s*$",
      "okMsg": "訓練範例已明確配置於 eu-west-1a。",
      "failMsg": "請將實際的 AvailabilityZone 屬性設為 eu-west-1a。"
    }
  ]
}
```

### 本機驗證與已知正確的參考範本

在將範本上傳前，本機 Linter 可以先找出文字編輯器看不出來的結構綱要錯誤。官方 `cfn-lint` 指南說明了如何依據 CloudFormation 資源提供者綱要與額外規則進行檢查，同時也清楚指出本機驗證並不等於實際部署。在驗證本課所用的沙箱中，`cfn-lint` 1.64.0 接受下方參考範本並回報一則 W3010 提醒：這個訓練案例刻意明確指定 `eu-west-1a` 來示範 AZ 屬性，而正式環境範本通常會偏好不綁定特定 AZ 的設計。對於這個固定範例而言，該提醒是預期中的現象，並非語法錯誤。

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

一份語法完全合法的 YAML 文件，仍然可能是無效的 CloudFormation 範本。`VpcId` 必須放在 `AppSubnetA.Properties` 內部；VPC 參照必須精確符合邏輯 ID；子網路 CIDR 必須落在 VPC CIDR 範圍內且不可與其他子網路重疊。以 `#` 開頭的註解不是屬性，而縮排層級錯誤的內容也不屬於子網路資源。本實驗會檢驗這些結構關係，而不只是單純搜尋字詞。此參考範本尚未包含路由表、網際網路閘道或公用路由，因此它只描述子網路位址配置，並不提供網際網路連線能力。

完成本機驗證後，請使用變更集（change set）在執行前檢視預期影響。`cfn-lint` 執行成功並不代表已檢查過帳戶權限、配額、即時服務可用性，或替換既有資源的安全性。請務必核對目標帳戶與 Region、堆疊名稱，以及預計新增、替換與刪除的資源。若替換作業會影響使用中的子網路，請先停下來規劃遷移。如果部署途中資源失敗，請檢視堆疊事件並維持範本作為單一事實來源；手動修改資源卻沒有回寫協調 IaC，會讓後續審查與重複部署變得不可靠。

## 驗證範本，並在套用前檢視變更集

在經過授權的 AWS 測試帳戶中，可參考 [AWS CLI deploy 範例](https://docs.aws.amazon.com/cli/latest/reference/cloudformation/deploy.html)來預覽庫存堆疊。`--no-execute-changeset` 選項會建立變更集，並在實際套用資源變更前停下來。回報的變更集可以在堆疊的 Change sets 分頁中檢查。請先確認帳戶、Region 與堆疊名稱。對既有堆疊建立的變更集，除了新增之外，也可能包含替換或刪除動作。

```bash
aws cloudformation deploy --template-file network.yaml \
  --stack-name inventory-test --region eu-west-1 --no-execute-changeset
```

堆疊會將相關資源集中管理。`Vpc` 與 `AppSubnetA` 是範本內的邏輯 ID。`!Ref Vpc` 會解析為目標帳戶中的實際 VPC ID，因此您可以將這份範本重複用於其他帳戶，而不必從第一次部署複製實體 VPC ID。CloudFormation 會根據這個參照得知必須先建立 VPC 再建立子網路，省去維運人員手動協調建立順序的麻煩。

請檢查變更集中的 VPC 與子網路是否符合預期。如果預覽結果顯示會替換既有子網路，請先調查有哪些資源正在使用該子網路，並安排遷移維護視窗後再套用。即使變更集看起來完全正確，部署仍可能因為配額或權限不足而失敗。請追蹤堆疊事件以找出失敗的資源與服務回應。任何緊急手動變更都應妥善記錄，並於事後將範本協調回一致狀態，以確保下次部署符合預期。

## 部署模型與混合連線選項

請將**部署模型**（**Cloud**、**Hybrid**、**On-premises / Private Cloud**）與**服務模型**（IaaS、PaaS、SaaS）明確區分：
- **Cloud（雲端）**：所有應用程式元件都原生執行在 AWS 上。
- **Hybrid（混合雲）**：將既有的地端系統（例如倉庫系統）連接至 AWS 工作負載。
- **On-premises / Private Cloud（地端／私有雲）**：使用虛擬化與資源管理工具在自有資料中心內部署資源。

| 混合連線選項 | 路徑與加密 | 部署速度 | 最適合的情境 |
|---|---|---|---|
| **AWS Site-to-Site VPN** | 透過公網建立加密的 **IPsec** 通道（常見架構） | 取決於客戶閘道的準備情況 | 快速連接站點、較低成本，或作為 Direct Connect 的**備援路徑** |
| **AWS Direct Connect** | 連接至 AWS Direct Connect 站點的專用連線，並搭配獨立加密選項 | 取決於專線佈建時間 | 為高流量倉庫或資料中心提供穩定、可預期的頻寬與延遲 |
| **AWS Client VPN** | 供個別筆記型電腦使用的受管 VPN | 快速 | 讓遠端員工安全連線至私有 VPC 資源 |

只要既有的倉庫閘道器支援，物流團隊可以先測試 **Site-to-Site VPN**。不過 VPN 仍然仰賴底層網路路徑；如果倉庫唯一的 ISP 線路中斷，跑在該線路上的 VPN 也會隨之中斷。為了提高韌性，網路團隊除了檢查 AWS 端之外，還必須一併檢視最後一哩線路與地端設備。至於遠端個人員工的連線需求則完全不同，**AWS Client VPN** 用於連接個別使用者，而不是將整座倉庫網路串接起來。

在訂購 **Direct Connect** 之前，請確認交接位置、適用專線、目標帳戶與必須可達的網段，並評估既有 VPN 是否作為備援路徑。當兩條路徑都上線後，請在排定的變更視窗內測試容錯移轉，確認庫存用戶端仍能連線到應用程式。驗證時除了倉庫往 AWS 的方向之外，也必須確認回程路由。如果回程流量走了不同路徑，或防火牆阻擋了應用程式連接埠，即使路由器測試通過，應用程式仍可能無法使用。

:::predict 檢查前先預測：某間倉庫需要在 **48 小時內**建立通往 AWS 的私有連線，同時也預計在六個月後獲得保證且不經公網的頻寬。本週應先上線哪一種連線路徑，六個月後又應訂購哪一種？
本週先部署 **AWS Site-to-Site VPN**（透過網際網路建立加密 IPsec 通道可快速啟用），並同時訂購 **AWS Direct Connect** 供六個月後使用（需要佈建實體專用線路），日後將 VPN 保留作為備援路徑。
:::

:::warning 常見的部署與連線陷阱
- **誤以為 AWS Direct Connect 預設會加密流量**：Direct Connect 是獨立於公網之外的專用線路，但不會自動加密；需要加密時請在其上層疊加 VPN 或 MACsec。
- **將部署模型與服務模型混淆**：Cloud／Hybrid／On-premises 是**部署模型**；IaaS／PaaS／SaaS 是**服務模型**。
- **刪除堆疊時忽略資源保留設定**：在把刪除堆疊當作清理方案之前，請先檢查任何 `DeletionPolicy` 與服務專屬的保留限制。
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.1) 檢查重點
- 配對存取方式：**Console**（一次性視覺操作）、**CLI/CloudShell**（終端機指令碼）、**SDKs**（應用程式程式碼）、**CloudFormation/CDK**（可重複的 IaC 範本、堆疊、變更集）。
- 區分三種**部署模型**：**Cloud**、**Hybrid** 與 **On-premises (Private Cloud)**。
- 對比 **AWS Site-to-Site VPN**（透過公網快速建立 IPsec）、**AWS Direct Connect**（專用實體線路、穩定延遲、前置時間較長）與 **AWS Client VPN**（供個別遠端筆記型電腦連線）。
:::
