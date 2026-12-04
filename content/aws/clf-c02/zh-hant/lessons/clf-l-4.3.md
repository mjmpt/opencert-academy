---
id: clf-l-4.3
exam: clf-c02
lang: zh-hant
title: "技術資源與 AWS Support 方案"
summary: "目前的 AWS Support 方案、Trusted Advisor 與 AWS Health、合作夥伴與 AWS Marketplace、文件與社群解答的位置，以及如何回報濫用行為。"
---

## 情境

一家零售連鎖店把結帳系統跑在 AWS 上。上個月凌晨 3 點，資料庫發生問題，但公司只有 Basic 支援方案，因此必須等到早上，AWS 也無法針對技術案件聯絡到人。門市因此損失了四小時的刷卡付款。技術長（CTO）現在希望正式環境能獲得全天候的技術協助，在假期旺季前能有 AWS 指定的聯絡窗口進行架構審查，能看見影響公司資源的 AWS 端事件，並取得一份清單，列出工程師在開案前應該先查看哪些資源。雲端經理接到這張工單。

## 核心知識

### AWS Support 方案（目前的方案）

| 方案 | 主要功能 |
|---|---|
| **Basic** | 每個帳戶都包含。提供帳戶與帳單協助、服務配額提高、文件、白皮書、AWS re:Post、核心 Trusted Advisor 檢查，以及 AWS Health Dashboard |
| **AWS Business Support+** | 全天候 24 小時技術支援，並提供 AI 協助，能理解您的環境，還可以直接聯絡 AWS 工程師。提供完整的 Trusted Advisor 檢查 |
| **AWS Enterprise Support** | 包含以上所有功能，另加指定的**技術客戶經理（TAM）**、對業務關鍵案件更快的回應，並內含 AWS Security Incident Response |
| **AWS Unified Operations** | 最高等級，適用於關鍵任務營運，提供最緊密的合作 |

AWS 已宣布，舊的 **Developer**、**Business** 與 **Enterprise On-Ramp** 方案將於 2027 年 1 月 1 日結束。仍列出這些方案的舊學習資料，對新客戶而言已經過時。

### 如何選擇方案

| 需求 | 符合條件的最低方案 |
|---|---|
| 只有帳單問題與配額提高 | Basic |
| 正式環境的全天候技術案件 | Business Support+ |
| 指定的 TAM 與主動式審查 | Enterprise Support |
| 關鍵任務營運，需要最緊密的合作 | Unified Operations |

### AWS Trusted Advisor

**AWS Trusted Advisor** 會檢視您的 AWS 環境，並在有機會節省成本、改善系統可用性與效能，或協助填補安全漏洞時提出建議。類別包括成本最佳化、效能、安全性、容錯、服務限制（配額）與營運卓越。Basic 包含一組核心檢查；Business Support+ 以上的方案則可使用全部檢查，並可透過 AWS Support API 使用。

### AWS Health

**AWS Health** 可持續呈現您的資源與所用 AWS 服務的狀態。**AWS Health Dashboard** 會顯示影響您帳戶的事件，例如某個可用區的中斷、排定的維護，或需要執行的動作，以及一般服務狀態。**AWS Health API** 可讓您自動化回應，例如將事件送到 Amazon EventBridge，再轉送到聊天頻道。

### 開案前先找答案

| 資源 | 提供的內容 |
|---|---|
| **AWS 文件**與**白皮書** | 每項服務的官方參考資料，以及架構指引 |
| **AWS Prescriptive Guidance** | 針對遷移與架構，經過測試的策略、指南與模式 |
| **AWS Knowledge Center** | 最常見支援問題的解答 |
| **AWS re:Post** | 社群問答，AWS 專家也會參與 |
| **AWS 部落格**與 **AWS Skill Builder** | 最新消息、範例與訓練 |

### 合作夥伴與 Marketplace

- **AWS Partner Network（APN）**包括**系統整合商**（負責設計、遷移與營運工作負載的顧問型合作夥伴），以及**獨立軟體供應商（ISV）**（銷售可在 AWS 上執行或與 AWS 整合的軟體）。合作夥伴可以取得訓練、認證與其他福利。
- **AWS Marketplace** 是經過篩選的數位目錄，提供第三方軟體、資料與服務，您可以在 AWS 上尋找、購買、部署與管理。費用會列在您的 AWS 帳單上，並提供成本管理、治理與授權管理工具。
- **AWS Professional Services** 與 **AWS 解決方案架構師**是 AWS 自家的專家，負責較大型的專案與設計指引。

### 回報濫用

如果 AWS 資源被用於濫用行為，例如垃圾郵件、埠掃描、阻斷服務攻擊或非法內容，無論資源屬於您或其他客戶，都應向 **AWS Trust and Safety 團隊**回報。

## 實務運作方式

雲端經理撰寫支援決策。

```text
需求                                     答案
結帳流程的 24x7 技術支援                 AWS Business Support+（最低等級）
架構檢視的指名聯絡人                     AWS Enterprise Support（TAM）
我們資源在 AWS 端發生的事故             AWS Health Dashboard，事件送到 EventBridge
成本、安全與配額的健康檢查               Trusted Advisor，付費方案可使用完整檢查
決策：正式環境帳戶採用 Enterprise Support
```

### 凌晨 3 點開案

使用新方案後，值班工程師會開啟 **Support Center**，選擇技術支援、服務（Amazon RDS），以及符合正式環境影響程度的嚴重性。也可以從 CLI 開案：

```text
aws support create-case --subject "RDS checkout DB unreachable" --service-code amazon-rds --severity-code urgent --category-code connectivity --communication-body "Production checkout database not accepting connections since 03:05 UTC."
```

這個指令所使用的 AWS Support API 需要付費的支援方案。

### 路由 AWS Health 事件

團隊建立一條 EventBridge 規則，比對 RDS 與 EC2 的 AWS Health 事件，並將其送到值班頻道使用的 SNS 主題。當 AWS 為資料庫主機排定維護時，團隊會提前數天得知，而不是在事故發生當下才發現。

### 工程師的第一站清單

開案前，工程師會先查看 AWS Health Dashboard，確認是否有 AWS 端事件；接著查看 Knowledge Center 與 AWS 文件，搜尋錯誤訊息；最後再查看 re:Post。假期前的架構審查已與 TAM 預約，TAM 也會安排一次 Trusted Advisor 發現事項的檢視。

## 常見誤區

- **以為 Basic 方案可以開技術案件。** Basic 涵蓋帳戶與帳單協助；技術支援需要付費方案。
- **以為 Business Support+ 會有 TAM。** 指定的 TAM 隨 Enterprise Support 以上方案提供。
- **使用舊的方案名稱。** Developer、Business 與 Enterprise On-Ramp 即將結束；請熟悉目前的方案。
- **混淆 Trusted Advisor 與 AWS Health。** Trusted Advisor 檢查您的設定；AWS Health 則回報影響您的 AWS 事件。
- **只透過支援案件回報濫用。** 濫用回報應交給 AWS Trust and Safety 團隊。

## 考試重點

- 比較目前的 AWS Support 方案，並選出滿足需求的最低方案。
- 了解 Trusted Advisor 會檢查什麼，以及哪些方案可使用完整檢查。
- 辨識 AWS Health Dashboard 與 AWS Health API，用來查看影響您資源的事件。
- 將文件、Prescriptive Guidance、Knowledge Center 與 re:Post 視為自助資源。
- 說明 APN、系統整合商、ISV、AWS Marketplace 與 Trust and Safety 團隊各自的角色。

## 總結

- 目前的方案包括 Basic、Business Support+、Enterprise Support 與 Unified Operations。
- Business Support+ 增加全天候技術協助；Enterprise Support 增加指定的 TAM。
- Trusted Advisor 針對成本、效能、安全性、容錯與限制提出改善建議。
- AWS Health 顯示影響您帳戶的 AWS 事件，並可為自動化流程提供資料。
- 合作夥伴、Marketplace、文件、re:Post 與 Trust and Safety 團隊，構成其餘的資源。
