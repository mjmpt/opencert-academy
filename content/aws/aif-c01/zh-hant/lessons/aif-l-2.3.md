---
id: aif-l-2.3
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-2.3
lang: zh-hant
title: 建構生成式 AI 應用程式的 AWS 服務與基礎架構，以及成本取捨
summary: 哪一項 AWS 服務適合哪種生成式 AI 需求（Bedrock、SageMaker AI、JumpStart、AgentCore、Strands Agents、Amazon Quick、Kiro），為何受管服務有幫助，以及隨需、批次、佈建輸送量、區域與自訂模型如何改變成本。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
  title: What is Amazon Bedrock?
  checked: 2026-11-24
  expect:
  - amazon bedrock
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/studio-jumpstart.html
  title: SageMaker JumpStart (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - jumpstart
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/what-is-bedrock-agentcore.html
  title: What is Amazon Bedrock AgentCore?
  checked: 2026-11-24
  expect:
  - agentcore
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prov-throughput.html
  title: Provisioned Throughput (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - provisioned throughput
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/batch-inference.html
  title: Batch inference (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - batch inference
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/cross-region-inference.html
  title: Cross-Region inference (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - cross-region inference
- url: https://aws.amazon.com/bedrock/pricing/
  title: Amazon Bedrock pricing
  checked: 2026-11-24
  expect:
  - input tokens
  - provisioned throughput
- url: https://aws.amazon.com/compliance/shared-responsibility-model/
  title: Shared Responsibility Model (AWS)
  checked: 2026-11-24
  expect:
  - shared responsibility
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief 情境
一家中型保險公司已核准四項生成式 AI 構想，但平台團隊人數不多。理賠部門想要一個文件摘要工具。資料科學團隊想試用可以檢視內容的開放權重模型。IT 部門想要一個內部代理程式，能自動建立服務台工單。業務分析師希望用白話文詢問自己的資料。平台負責人必須建議該用哪些 AWS 服務，而財務夥伴在任何服務上線前都要一份成本模型：「我們要付多少錢、何時付，如果使用量加倍，帳單會怎麼變？」
:::

## 核心知識

### 生成式 AI 的主要 AWS 選項

| 服務 | 用途說明 | 最適合 |
|---|---|---|
| Amazon Bedrock | 受管服務，透過單一 API 使用 AWS 與其他供應商的基礎模型，並提供 Knowledge Bases、Guardrails、評估與模型自訂功能 | 多數生成式 AI 應用程式：呼叫基礎模型，無需管理基礎架構 |
| Amazon SageMaker AI | 在您選擇的執行個體上建構、訓練、微調與託管模型的平台 | 完整掌控模型、訓練與託管 |
| SageMaker JumpStart | SageMaker AI 內的中樞，提供可在您的帳戶中部署與微調的預訓練模型與開放模型 | 在自己的端點上試用開放模型 |
| Amazon Bedrock AgentCore | 大規模部署與營運代理程式的平台服務（Runtime、Memory、Gateway、Identity、Policy、Observability） | 任何框架或模型的正式環境代理程式 |
| Strands Agents | AWS 提供的開源 SDK，用程式碼建構代理程式 | 撰寫可在 AgentCore 或其他環境執行的代理程式邏輯 |
| Amazon Quick | 供業務使用者使用的 AI 工作區：研究、自動化流程、儀表板與助理 | 業務使用者在不寫程式的情況下處理公司資料與 AI |
| Kiro | AWS 的 AI 開發工具，讓代理程式協助撰寫與修改程式碼 | 建構應用程式的開發人員 |

### AWS 生成式 AI 服務的優勢

- **易於取得，降低進入門檻**：透過 API 呼叫模型，不需要自行建置 GPU 叢集。
- **效率與快速上市**：受管功能（檢索、防護機制、評估）可取代數個月的客製開發工作。
- **成本效益**：依用量隨需付費，原型階段不必閒置硬體。
- **符合業務目標**：可選擇多種模型，讓每個使用案例的品質與價格相配。

### AWS 基礎架構的優勢

- **安全性**：IAM 存取控制、AWS KMS 加密、AWS PrivateLink 私有連線，以及 AWS CloudTrail 記錄。
- **合規性**：AWS 服務涵蓋多項合規計畫，相關報告可在 AWS Artifact 取得。
- **共同責任**：AWS 保護基礎架構，您要保護自己的資料、存取權、提示與應用程式。
- **安全防護**：Amazon Bedrock Guardrails 等工具可協助過濾有害內容。
- **資料處理**：Amazon Bedrock 文件說明，模型供應商在 Bedrock 模型部署帳戶中無法存取客戶的提示與完成內容。

### 成本取捨

| 選項 | 付費方式 | 取捨 |
|---|---|---|
| 隨需 | 依輸入與輸出權杖計費 | 無承諾，只為實際用量付費；受配額與共享容量限制 |
| 批次推論 | 依權杖計費，價格低於隨需 | 結果較晚取得；適合大型離線工作 |
| Provisioned Throughput（佈建輸送量） | 依每個模型單位每小時計費，可選擇 1 個月或 6 個月承諾 | 為穩定的高流量保證容量；即使閒置也要付費；部分自訂模型必須使用 |
| 服務層級 | 優先層級比標準層級貴；彈性層級比較便宜 | 在價格與延遲優先順序之間取捨 |
| 跨區域推論 | 將請求路由到同一地理區內的多個區域 | 可用性與輸送量較佳；需確認資料落地規定 |
| 自訂模型 | 依處理的權杖計算訓練成本，另加每月模型儲存費與推論費 | 任務表現較佳；成本與維護負擔較高 |
| 在 SageMaker AI 上自行託管 | 依執行個體小時計費 | 完全掌控；無論是否使用都要為容量付費 |

考試清單中的其他因素還包括：**回應速度**（速度較快的模型與優先容量成本較高）、**可用性與備援**（多區域設計成本較高）、**效能**（較大的模型每個權杖成本較高），以及**區域涵蓋範圍**（並非每個模型都在每個區域提供）。

## 實務運作方式

平台負責人撰寫建議方案與成本模型。

```text
GenAI 平台建議（PLAT-58）

1. 理賠文件摘要工具
   服務：Amazon Bedrock，隨需，中型文字模型
   每晚處理舊理賠積壓：Bedrock 批次推論（價格較低）
2. 開放權重實驗
   服務：SageMaker JumpStart，部署到資料科學帳戶中的 SageMaker AI 端點
   成本控制：開發端點於 19:00 自動停止
3. 服務台代理
   服務：運行於 AgentCore Runtime 的 Strands Agents 程式碼，工單 API 經由 AgentCore Gateway 連接
4. 分析師的資料提問
   服務：供業務使用者使用的 Amazon Quick

第 1 項的成本模型（每月）
  新理賠：40,000 x（3,000 輸入 + 400 輸出權杖）
  輸入：120 M 權杖    輸出：16 M 權杖   -> 隨需價目表 x 用量
  積壓：一次性 200,000 件理賠 -> 以折扣後的批次價格進行批次推論
  若用量加倍：隨需成本也等比例加倍
  檢視點：若穩定用量超過 Provisioned Throughput 的損益平衡點，
          請比較每個模型單位的一個月承諾價格與隨需支出
```

### 讀懂損益平衡點

隨需成本會隨權杖數量等比例增加。Provisioned Throughput 則是每個模型單位的固定每小時費用。在低用量或忽高忽低的用量下，隨需比較便宜，因為閒置時不必付費。在高且穩定的用量下，固定費用可能低於權杖帳單，而且還能保證容量。平台負責人設定每月檢視一次：當摘要工具的隨需支出超過所需模型單位的成本時，團隊就會進行測試並做出決定。

### 區域選擇

保險公司必須將理賠資料保存在歐盟。團隊會選擇所選模型可用的歐盟區域，如果使用跨區域推論，則選擇歐盟地理設定檔，讓請求留在歐盟區域內。

### 範例：依工作負載選擇服務並比較費用

若理賠量尚不確定，保險公司應先使用 Amazon Bedrock 隨需模式執行理賠摘要。團隊仍在衡量請求大小和輸出品質時，這樣可避免支付已配置容量的費用。如果舊理賠案件可以等候排程工作，批次推論可用來處理這批待辦案件。使用相同數量的文件、詞元總量和驗收檢查來比較兩種選項。只有在交付時限符合理賠作業需求時，較低的批次價格才有價值。

資料科學團隊有不同需求：它想檢視並試驗開放模型。SageMaker JumpStart 可用來將選定的模型部署到 SageMaker AI 端點。團隊應將端點執行時數納入估算，因為端點閒置時也可能產生費用。為開發用端點設定自動停止，可減少未使用的執行時間；生產環境的可用性則需要另外設計並審查成本。

對服務台代理程式而言，Strands Agents 可定義代理程式邏輯，AgentCore 則可執行並操作代理程式。Gateway 可將工單 API 提供為工具。平台團隊仍負責工單建立流程中的權限、身分檢查和動作政策。需要面向業務使用者工作區的分析師，使用 Amazon Quick 會比單為提供自然語言存取而建置自訂代理程式更合適。

每月審查應追蹤實際輸入和輸出詞元、批次量、端點執行時數和回應時間。如果互動式用量趨於穩定，應將實測的隨需支出與所需的 Provisioned Throughput 承諾用量比較。選擇 Region 或跨 Region 推論設定檔前，應確認模型是否可用，以及保險公司的 EU 資料需求。建議應依工作負載時程、控管需求和實際用量而定，不應為每個團隊都選用同一項服務。

:::predict 理賠團隊的待辦案件可以等到夜間處理，但新理賠需要互動式回應，而且每月用量仍不確定。這兩種工作負載分別適合哪些推論選項？
新理賠使用隨需模式，並評估以批次推論處理待辦案件，因為這些案件可以延後取得結果。使用實際詞元用量和待辦案件期限來衡量兩種方式。在互動式需求穩定到足以證明按小時支付容量費用合理之前，不要承諾 Provisioned Throughput。
:::
```oca-lab
{
  "id": "aif23-service-cost-branch-001",
  "type": "branch",
  "title": "依工作負載時程匹配服務成本",
  "start": "claims-timing",
  "nodes": {
    "claims-timing": {
      "prompt": "保險公司有需要互動式處理的新理賠，以及可在夜間完成的大量待辦案件。每月用量目前還無法預測。平台負責人應如何開始比較成本？",
      "choices": [
        {
          "label": "互動式請求採用隨需模式，並比較以批次推論處理夜間待辦案件。",
          "verdict": "best",
          "outcome": "衡量用量的同時，讓每種工作負載符合其回應時限。",
          "explain": "隨需模式不必承諾容量，批次推論適合可以等候的工作。",
          "next": "endpoint-hours"
        },
        {
          "label": "在衡量需求前，先為兩種工作負載購買 Provisioned Throughput。",
          "verdict": "avoid",
          "outcome": "保險公司可能會為不確定的工作負載支付未使用的容量費用。",
          "explain": "在用量穩定前，很難證明固定的每小時承諾合理。"
        }
      ]
    },
    "endpoint-hours": {
      "prompt": "資料科學家將開放模型部署到 SageMaker AI 端點，以便在白天進行實驗。端點整夜持續執行，卻沒有任何請求。成本建議中應列入什麼？",
      "choices": [
        {
          "label": "將端點執行時數納入估算，並為開發用途設定經核准的停止排程。",
          "verdict": "best",
          "outcome": "估算反映了容量使用時間，也排除了可避免的閒置執行時間。",
          "explain": "即使沒有執行任何實驗，端點執行時數仍屬於成本的一部分。"
        },
        {
          "label": "只計算科學家使用模型時產生的詞元。",
          "verdict": "avoid",
          "outcome": "估算漏掉了端點閒置時間的費用。",
          "explain": "即使沒有流量，自行代管的端點容量仍可能按執行個體小時計費。"
        }
      ]
    }
  }
}
```

:::warning 常見誤區
- **為試點專案購買 Provisioned Throughput。** 承諾式方案適合穩定且已驗證的用量，應先使用隨需。
- **大量積存工作卻使用即時呼叫。** 結果可以等待時，批次推論比較便宜。
- **讓 SageMaker AI 端點持續運作。** 自行託管的端點即使沒有流量，也會依小時計費。
- **以為每個模型都在每個區域提供。** 設計前要確認模型可用性與資料落地規定。
- **忘記客戶應負的安全責任。** AWS 保護雲端；您要保護自己的資料、存取權與應用程式。
:::

:::exam-lens 考試重點
- 將需求對應到 Bedrock、SageMaker AI、JumpStart、AgentCore、Strands Agents、Amazon Quick 或 Kiro。
- 說明受管生成式 AI 服務的優勢：進入門檻低、速度快、效率高、成本佳。
- 描述 AWS 基礎架構在安全性、合規性與共同責任方面的效益。
- 比較隨需、批次、Provisioned Throughput 與自訂模型的成本，以及延遲、可用性與區域的影響。
:::

## 總結

- Bedrock 是使用多種基礎模型的受管途徑；SageMaker AI 與 JumpStart 則提供開放模型的完整掌控。
- AgentCore 負責營運代理程式，Strands Agents 負責建構代理程式，Amazon Quick 服務業務使用者，Kiro 服務開發人員。
- 隨需依權杖計費，批次較適合離線工作，Provisioned Throughput 則依小時購買固定容量。
- 自訂模型會增加訓練與儲存成本；自行託管的端點即使閒置也會計費。
- 區域、可用性與延遲的選擇都會改變帳單。
