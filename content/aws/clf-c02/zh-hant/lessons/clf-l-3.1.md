---
id: clf-l-3.1
exam: clf-c02
lang: zh-hant
title: "在 AWS 上部署與營運的方式：主控台、CLI、SDK、CloudFormation 與連線"
summary: "人員與程式如何連上 AWS，為什麼基礎設施即程式碼勝過一次性的手動點選，雲端、混合與地端部署模式，以及把據點連到 AWS 的選項。"
---

## 情境

某物流公司的第一個 AWS 環境是靠主控台一步步點出來的。六個月後，沒有人說得出第三個子網路為什麼存在，而且在一次失誤後重建測試環境花了兩週。另外，倉庫需要一條穩定、私有的線路連到 AWS，讓庫存系統使用。目前這套系統走公用網際網路，在尖峰時段會斷線。團隊主管在同一個衝刺週期收到兩張工單：「讓環境可以重複建立」與「決定倉庫如何連到 AWS」。

## 核心知識

### 存取 AWS 的方式

所有操作 AWS 的方式，最後都會呼叫 AWS API。不同工具的差別在於誰會使用它，以及結果能不能被重複產生。

| 方式 | 說明 | 最適合 |
|---|---|---|
| **AWS Management Console** | 瀏覽器中的網頁介面 | 學習、一次性任務、儀表板、視覺檢查 |
| **AWS Console Mobile Application** | 手機應用程式 | 在外查看警示與資源 |
| **AWS CLI** | 適用於 Windows、macOS 與 Linux 的命令列工具 | 腳本，以及從終端機執行的可重複指令 |
| **AWS CloudShell** | 瀏覽器中的殼層，已登入 CLI | 不需安裝任何東西就能快速執行指令 |
| **AWS SDK** | 適用於 Python、Java、JavaScript、.NET、Go 等語言的程式庫 | 從程式碼呼叫 AWS 的應用程式 |
| **基礎設施即程式碼** | 描述資源的範本或程式碼 | 納入版本控制、可重複建立的環境 |

### 一次性操作或可重複的流程

考試會要求您分辨這兩者。一次性任務，例如查看帳單或檢查警示，適合用主控台完成。凡是會再做一次的事，例如建立環境，或在 50 台伺服器上套用修補程式，都應該寫成腳本或程式碼描述。可重複的流程能減少人為錯誤，讓變更可以被審查，也能快速重建。

### 使用 AWS CloudFormation 的基礎設施即程式碼

**AWS CloudFormation** 讓您建立一份以 YAML 或 JSON 撰寫的**範本（template）**，描述您想要的 AWS 資源。CloudFormation 會依正確順序建立這些資源，並自行判斷相依關係，建立結果稱為**堆疊（stack）**。更新範本與堆疊會變更資源，刪除堆疊則會移除資源。同一份範本可以一模一樣地建立測試與正式環境，而且每次變更都要經過程式碼審查。**變更集（change set）**會在套用更新前，先顯示這次更新會改變哪些內容。**AWS Cloud Development Kit（AWS CDK）**讓開發人員用程式語言撰寫相同的基礎設施，它最後會產生 CloudFormation 範本。

### 部署模式

AWS 概觀白皮書描述了三種雲端部署模式：

| 模式 | 意義 | 範例 |
|---|---|---|
| **雲端** | 應用程式的所有部分都在雲端執行 | 一間只使用 AWS 服務建置新應用程式的新創公司 |
| **混合** | 雲端資源與既有的地端系統相連 | 倉庫在地端，庫存應用程式在 AWS |
| **地端（私有雲）** | 資源位於自家資料中心，使用虛擬化與管理工具 | 為禁止使用公有雲的監管機關建置的私有雲 |

混合模式是既有企業最常見的模式，因為很少有公司會一次把所有東西搬上雲端。不要把這些模式與 IaaS、PaaS、SaaS 這些服務模式混為一談，後者描述的是供應商管理的程度。

### 連線選項

| 選項 | 說明 | 何時選用 |
|---|---|---|
| **AWS Site-to-Site VPN** | 透過網際網路在您的網路與 AWS 之間建立加密的 IPsec 通道 | 設定快速、成本較低，效能取決於網際網路 |
| **AWS Direct Connect** | 從您的據點或共置機房到 AWS 的專用私有網路連線 | 頻寬與延遲穩定、資料量大、流量不經過公用網際網路 |
| **AWS Client VPN** | 供個人使用者在筆電上使用的受管 VPN | 需要存取私有資源的遠端員工 |

許多公司會組合使用這些選項：以 Direct Connect 作為主要路徑，並以 Site-to-Site VPN 作為備援。Direct Connect 的設定時間較長，因為必須先安裝實體線路。

## 實務運作方式

團隊主管以一份網路 CloudFormation 範本回應第一張工單。以下是簡化版本：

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

現在每個子網路都有一個寫下來的存在理由。部署只需要一個指令：

```text
aws cloudformation deploy --template-file network.yaml --stack-name inventory-test --parameter-overrides EnvName=test
```

用另一個堆疊名稱與參數執行同一個指令，就能建立第二個完全相同的環境。原本需要兩週的重建，現在只要幾分鐘。

### 選擇倉庫連線

```text
需求                                VPN     Direct Connect
兩週內上線                          是      否（線路交付時間）
尖峰時段的穩定延遲                  否      是
流量不經過公共網際網路              否      是
成本                                較低    較高
```

決策是：先立即啟用 Site-to-Site VPN，讓倉庫馬上獲得改善；為主要倉庫訂購 Direct Connect；線路上線後，保留 VPN 作為備援。

### 讓營運維持可重複

團隊也把例行工作從主控台移出。修補程式由 AWS Systems Manager 依排程執行，而變更紀錄就是 git 中的範本歷史。

## 常見誤區

- **在主控台手動建置正式環境。** 第一次能動，但沒有人能用同樣的方式重建。凡是未來還需要的東西，都應使用 CloudFormation。
- **混淆部署模式與服務模式。** 雲端、混合與地端是部署模式；IaaS、PaaS、SaaS 是服務模式。
- **以為 Direct Connect 預設就會加密。** 它是私有且專用的連線；需要時，團隊會另外加上加密，例如在其上建立 VPN。
- **期限是下週，卻選擇 Direct Connect。** 它需要實體線路，VPN 部署得比較快。
- **忘記主控台、CLI 與 SDK 使用的是同一組 API。** 無論使用哪種工具，權限的套用方式都相同。

## 考試重點

- 針對描述的任務，選出適合的主控台、CLI、SDK 或基礎設施即程式碼。
- 分辨一次性操作與可重複的流程，後者應優先自動化。
- 辨識雲端、混合與地端部署模式。
- 依部署速度、穩定性與使用情境，比較 Site-to-Site VPN、Direct Connect 與 Client VPN。
- 認出 CloudFormation 的範本與堆疊，知道它是 AWS 的基礎設施即程式碼服務。

## 總結

- 主控台、CLI、CloudShell 與 SDK 都會呼叫同一組 AWS API。
- 可重複的工作應放在腳本或基礎設施即程式碼中，而不是手動點選。
- CloudFormation 依範本建立堆疊；刪除堆疊會移除其中的資源。
- 雲端、混合與地端是三種部署模式；混合模式在既有企業中很常見。
- Site-to-Site VPN 部署快速且經由網際網路；Direct Connect 則是專用的私有連線。
