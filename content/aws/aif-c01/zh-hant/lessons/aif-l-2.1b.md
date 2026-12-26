---
id: aif-l-2.1b
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-2.1
lang: zh-hant
title: 代理式 AI 概念：工具、MCP、記憶、多代理模式與編排
summary: 什麼讓一個系統具備代理性、代理如何使用工具與 Model Context Protocol、記憶如何運作，以及 AWS 上常見的多代理與工作流程模式。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain2.html
  title: AIF-C01 exam guide, Domain 2 (AWS)
  checked: 2026-11-24
  expect:
  - model context protocol
  - multi-agent
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/what-is-bedrock-agentcore.html
  title: What is Amazon Bedrock AgentCore?
  checked: 2026-11-24
  expect:
  - agentcore
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/memory.html
  title: Add memory to your Amazon Bedrock AgentCore agent
  checked: 2026-11-24
  expect:
  - short-term memory
  - long-term memory
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/gateway.html
  title: Amazon Bedrock AgentCore Gateway
  checked: 2026-11-24
  expect:
  - gateway
  - model context protocol
- url: https://docs.aws.amazon.com/prescriptive-guidance/latest/agentic-ai-frameworks/strands-agents.html
  title: Strands Agents (AWS Prescriptive Guidance)
  checked: 2026-11-24
  expect:
  - strands agents
  - model-driven
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-multi-agent-collaboration.html
  title: Multi-agent collaboration (Amazon Bedrock Agents)
  checked: 2026-11-24
  expect:
  - supervisor agent
  - collaborator agent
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
一家旅遊公司的客服聊天機器人能很好地回答問題，但每一項訂位變更仍然需要人工客服處理。產品負責人希望有一個助理，能在同一段對話中查詢訂位、檢查座位是否可用、改訂班機、計算票價差額，並寄出新的行程表。資安負責人感到擔心：「如果它能改訂班機，要怎麼避免它改錯班次，或是把每一班都改掉？」架構團隊被要求在開始建置之前，先說明代理式 AI 如何運作、需要哪些組成部分，以及 AWS 服務如何搭配。
:::

## 核心知識

### 什麼讓一個系統具備代理性

聊天機器人會回答，**代理**會採取行動。代理式系統把基礎模型當作推理引擎，在一個迴圈中運作：

1. 讀取目標與目前的上下文。
2. **規劃**下一步。
3. **呼叫工具**（一個 API、一次資料庫查詢、一個程式函式）。
4. **觀察**結果。
5. 判斷目標是否達成，或決定接下來要做什麼。

模型選擇要呼叫哪個工具，以及使用哪些參數。周圍的程式碼執行工具，並把結果回饋給模型。這個迴圈有時稱為代理迴圈。Strands Agents 是 AWS 釋出的開放原始碼 SDK，它把自己的方法描述為模型驅動：推理由模型完成，迴圈由框架執行。

### 工具使用

**工具** 是代理可以呼叫的任何函式，以名稱、描述與輸入結構描述來定義。旅遊助理的例子包括：`get_booking(booking_id)`、`search_flights(origin, destination, date)`、`change_booking(booking_id, flight_id)`、`send_email(to, body)`。清楚的工具描述很重要，因為模型就是根據它們決定要使用哪個工具。唯讀工具的風險低。會改變資料或花費金錢的工具則需要控管。

### Model Context Protocol（MCP）

**Model Context Protocol（MCP）** 是一個開放協定，用來標準化代理與外部工具和資料來源的連接方式。**MCP 伺服器** 提供工具與資源；代理應用程式內的 **MCP 用戶端** 會探索並呼叫它們。如果沒有標準，每個代理框架都必須為每個系統撰寫客製的膠合程式碼。有了 MCP，只要寫一次的工具，就能被任何相容 MCP 的代理使用。**Amazon Bedrock AgentCore Gateway** 可以把既有的 API 與 AWS Lambda 函式轉換為相容 MCP 的工具，並連接既有的 MCP 伺服器。

### 記憶管理

FM 是無狀態的：每次呼叫都從頭開始。代理需要記憶。

| 記憶類型 | 範圍 | 範例 |
|---|---|---|
| 短期記憶 | 在一次工作階段內逐輪保存 | 客戶三則訊息前提到「14:00 的班機」 |
| 長期記憶 | 跨工作階段持續保存 | 客戶偏好靠走道的座位，而且會帶小孩旅行 |

**AgentCore Memory** 同時提供兩者：多輪對話的短期記憶，以及能擷取並跨工作階段保留關鍵事實與偏好的長期記憶。記憶必須謹慎處理：它可能包含個人資料，因此需要存取控制與保留規則。

### 多代理系統

複雜的任務通常會被拆分給多個專門的代理，而不是交給一個擁有數十種工具的代理。

| 模式 | 運作方式 | 適用時機 |
|---|---|---|
| 監督者（階層式） | 監督者代理把任務拆分，並把各部分分派給協作代理 | 子領域清楚，例如訂位、付款與忠誠計畫 |
| 循序工作流程／圖形 | 代理依定義好的順序或圖形執行，每個代理把輸出交給下一個 | 步驟已知、可重複執行的流程 |
| 群體／對等協作 | 代理共享上下文，並依需要彼此交接 | 需要不同專長、開放式的問題 |

Amazon Bedrock Agents 記載了監督者與協作代理的模型。Strands Agents 則列出了內建的多代理模式，例如群體、圖形與工作流程。

### 多代理通訊

代理透過傳遞訊息來溝通：任務描述、中間結果與共享狀態。在監督者模式中，溝通經由監督者進行。在群體模式中，代理可以直接交接。MCP（代理到工具）等標準以及代理對代理的協定，能幫助不同的代理與框架協同運作。每多一個跳轉都會增加延遲與 token 用量，因此應讓代理團隊的規模維持在任務所需的最小範圍。

### 工作流程編排

**編排** 決定步驟的順序、處理錯誤與重試，並強制執行檢查點，例如人工核准。有些步驟最好交給模型推理；其他步驟則應寫死在程式碼中。例如，付款步驟無論模型規劃為何，都應該一律接在確認步驟之後。

### AWS 服務的定位

- **Amazon Bedrock AgentCore**：一個平台，能以任何框架與模型安全地大規模部署與營運代理。其服務包括 Runtime（具工作階段隔離的無伺服器託管）、Memory、Gateway（工具與 MCP）、Identity、Policy、Observability 與 Evaluations。
- **Strands Agents**：一個開放原始碼 SDK，用來以程式碼撰寫代理，支援 MCP 並整合 AWS 服務。
- **Amazon Bedrock Agents**：較早推出的代管式代理功能，現在稱為 Agents Classic。AWS 已不再接受新的註冊，並建議新專案改用 AgentCore 與 Strands Agents。既有使用者可以繼續使用。

## 實務運作方式

架構團隊勾勒出改訂助理的設計草圖。

```text
改訂助理：設計草圖（ARCH-907）

框架          Strands Agents（Python），部署於 AgentCore Runtime
模型          來自 Amazon Bedrock 的 FM
代理          supervisor          -> 轉送請求
              booking_agent       -> get_booking、search_flights、change_booking
              payment_agent       -> quote_fare_difference、charge_card
              comms_agent         -> send_email
工具          既有的訂位 REST API + 付款 Lambda -> 透過 AgentCore Gateway 以 MCP 工具公開
記憶          短期：目前的對話
              長期：座位偏好、常飛航線（需同意加入，保留 12 個月）
控管          change_booking 與 charge_card 都需要客戶明確確認
              政策：代理只能變更已登入客戶名下的訂位
              每段對話最多改訂一次；每筆收費有金額上限
可觀測性      記錄每一次工具呼叫（誰、做了什麼、參數、結果）
```

### 一次範例執行

```text
客戶：可以把我週五的班機改到週六早上嗎？
supervisor -> booking_agent
booking_agent: get_booking(ABC123) -> LHR-MAD 週五 18:05
booking_agent: search_flights(LHR, MAD, Sat) -> 07:40、10:15
代理：我找到週六的 07:40 與 10:15 班次。10:15 的票價差額為 35.00。要幫您改嗎？
客戶：好，10:15。
supervisor -> payment_agent: quote_fare_difference -> 35.00，charge_card（已確認）-> OK
supervisor -> booking_agent: change_booking(ABC123, IB3171) -> OK
supervisor -> comms_agent: send_email（新行程表）-> OK
```

### 回答資安負責人

代理只能呼叫它被提供的工具。這些工具的範圍限定在已登入客戶的訂位，變更需要確認，而且模型之外的政策會阻擋其他任何動作。每一次呼叫都會被追蹤。模型負責推理，但由確定性的控管決定它被允許做什麼。

:::predict 重新訂位助理找到兩個星期六的航班和票價差額，但客戶尚未選擇航班，也未同意扣款。代理程式接下來應怎麼做？
它應列出可選航班和金額，然後等待客戶明確確認，再呼叫任何變更或付款工具。工具存取權應僅限於已登入客戶的訂位，並由模型以外的機制執行政策和追蹤。計畫說得流暢，不代表取得了客戶授權。
:::
```oca-lab
{
  "id": "aif21b-rebooking-approval-001",
  "type": "branch",
  "title": "控管訂位變更",
  "start": "review-options",
  "nodes": {
    "review-options": {
      "prompt": "客戶要求將星期五的航班改期。訂位查詢顯示星期六有兩個座位，票價也各不相同。變更訂位前，助理應怎麼做？",
      "choices": [
        {
          "label": "選擇最早的航班，現在就送出訂位變更。",
          "verdict": "avoid",
          "outcome": "助理未經客戶同意就變更訂位。",
          "explain": "模型不得將一般性的要求視為對特定航班和票價的同意。"
        },
        {
          "label": "列出兩個可選航班及其票價差額，然後請客戶選擇。",
          "verdict": "best",
          "outcome": "客戶取得了做出知情選擇所需的資訊。",
          "explain": "唯讀查詢可以協助決定下一步，而不會變更訂位。",
          "next": "confirm-change"
        }
      ]
    },
    "confirm-change": {
      "prompt": "客戶選擇了 10:15 的航班，但尚未同意所列的票價差額。在付款和訂位工具執行前，應先做什麼？",
      "choices": [
        {
          "label": "將選擇航班視為同意支付票價差額。",
          "verdict": "avoid",
          "outcome": "可能會在未明確同意金額的情況下扣款。",
          "explain": "選擇航班不代表也確認了個別的付款步驟。"
        },
        {
          "label": "說明確切的票價差額，並在進行任何變更或扣款前等待客戶明確確認。",
          "verdict": "best",
          "outcome": "執行前可以核對獲授權的金額和訂位變更。",
          "explain": "確認程序會限制具副作用的工具，政策仍會限制訂位和扣款範圍。"
        }
      ]
    }
  }
}
```

:::warning 常見誤區
- **為了「以防萬一」而給代理過於廣泛的工具。** 每一個工具都是攻擊面。應只給最少的工具組合，並限定在使用者的範圍內。
- **只依賴提示來保障安全。** 指示可能被忽略或被操弄。應在程式碼與模型之外的政策中強制執行限制。
- **把 MCP 當成模型。** MCP 是用來連接代理與工具及資料的協定，不是 AI 模型。
- **把所有東西都存進長期記憶。** 只保留對使用者有幫助的內容，並且要有同意與保留期限的限制。
- **為一個簡單的任務建立龐大的多代理團隊。** 每一次交接都會增加 token 用量、延遲與失敗的可能性。
:::

:::exam-lens 考試重點
- 說明代理迴圈：規劃、呼叫工具、觀察、重複。
- 描述 MCP 及其在連接代理與外部系統中的角色。
- 比較代理的短期記憶與長期記憶。
- 辨識多代理模式（監督者、工作流程、群體），並說明何時使用。
- 辨識 AgentCore、Strands Agents 及其在 AWS 上建置代理時的角色。
:::

## 總結

- 代理使用 FM 規劃並在迴圈中呼叫工具，以達成目標。
- MCP 標準化代理探索並呼叫工具與資料來源的方式。
- 短期記憶保存目前的工作階段；長期記憶跨工作階段保存事實。
- 多代理系統在監督者、工作流程或群體之下，把工作分派給各個專家。
- Bedrock AgentCore 提供記憶、Gateway、身分、政策與可觀測性來運行代理；Strands Agents 則是開放原始碼 SDK。
