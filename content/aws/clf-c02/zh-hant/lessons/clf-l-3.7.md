---
id: clf-l-3.7
exam: clf-c02
lang: zh-hant
title: "AWS 上的 AI 與機器學習服務"
summary: "適用於文件、文字、影像、語音與聊天的現成 AI 服務，用於建立自有模型的 Amazon SageMaker AI，以及用於生成式 AI 的 Amazon Bedrock 與 Amazon Q。"
---

## 情境

一家保險公司每天收到 5,000 份掃描成 PDF 的理賠表單，由文書人員手動把欄位輸入理賠系統。客戶希望在非營業時間也能透過電話申報理賠。客訴團隊必須逐封閱讀電子郵件，找出情緒激動的客戶。資料科學團隊只有兩人，他們想建立一個模型，預測哪些理賠可能是詐欺。營運主管詢問雲端架構師，哪些 AWS 服務能協助各個團隊，又有哪些服務需要機器學習技能。

## 核心知識

### AWS 上的三層 AI

AWS 在三個層級提供 AI 與機器學習。您自行建置的部分越多，掌控權就越大，所需的技能也越多。

| 層級 | 您取得的內容 | 所需技能 | 範例 |
|---|---|---|---|
| **AI 服務** | 透過 API 提供、針對常見任務預先訓練好的模型 | 開發人員呼叫 API，不需要機器學習技能 | Textract、Comprehend、Rekognition、Lex、Polly、Transcribe、Translate |
| **生成式 AI 服務** | 基礎模型與助理 | 提示工程、應用程式整合 | Amazon Bedrock、Amazon Q |
| **機器學習平台** | 用於建置、訓練與部署自有模型的工具 | 資料科學家與機器學習工程師 | Amazon SageMaker AI |

### 現成的 AI 服務

| 服務 | 任務 | 保險情境範例 |
|---|---|---|
| **Amazon Textract** | 從掃描文件中擷取印刷與手寫文字、表單與表格 | 讀取理賠表單欄位 |
| **Amazon Comprehend** | 自然語言處理：實體、關鍵片語、情緒與語言 | 依負面情緒標記憤怒的電子郵件 |
| **Amazon Rekognition** | 分析影像與影片：物件、場景、人臉、文字與不當內容 | 確認損壞照片中確實是車輛 |
| **Amazon Lex** | 建立具語音與文字能力的對話式介面（聊天機器人） | 非營業時間的電話理賠申報 |
| **Amazon Polly** | 將文字轉換為逼真的語音 | 在電話線路上朗讀理賠進度 |
| **Amazon Transcribe** | 將語音轉換為文字 | 將錄製的通話轉寫，供審查使用 |
| **Amazon Translate** | 在不同語言之間翻譯文字 | 翻譯以其他語言寄來的理賠案件 |
| **Amazon Kendra** | 對公司文件進行智慧搜尋 | 依問題搜尋保單文件 |

這些服務採隨用隨付計費。您把資料送到 API，就能取得結果。您不需要選擇伺服器，也不需要訓練模型，不過部分服務允許您新增自訂標籤或自訂詞彙。

### Amazon SageMaker AI

**Amazon SageMaker AI** 是一項完全受管的服務，用於建置、訓練與部署機器學習模型。它提供用於資料準備的筆記本、可擴展運算資源上的受管訓練、自動模型調校，以及用於提供預測的端點。當沒有現成服務符合需求時，資料科學家會使用它，例如以公司自有理賠歷史訓練的詐欺模型。SageMaker AI 免除了建置與執行機器學習基礎設施的工作，但並不能免除您理解資料與模型的需要。

### Amazon Bedrock

**Amazon Bedrock** 透過單一 API，讓您存取來自 Amazon 與其他 AI 公司的**基礎模型**。您可以用它們生成文字、進行摘要、回答問題並建立代理程式，而且不需要管理基礎設施。您可以用自己的資料自訂模型，也可以透過檢索將模型連接到公司知識。Bedrock 適合生成式 AI 應用程式，例如草擬客戶回覆，或摘要冗長的理賠檔案。

### Amazon Q

**Amazon Q** 是 AWS 的生成式 AI 助理。**Amazon Q Developer** 協助開發人員與 IT 人員撰寫、解釋與排除程式碼問題，並協助理解 AWS 資源。**Amazon Q Business** 則利用公司自有的資料來源回答問題並完成任務，並具備存取控制。

### 該選擇哪一種

| 需求 | 選擇 |
|---|---|
| 光學字元辨識、翻譯或語音等常見任務 | AI 服務（Textract、Translate、Transcribe） |
| 聊天機器人或語音機器人 | Amazon Lex |
| 使用基礎模型的生成式 AI 應用程式 | Amazon Bedrock |
| 供開發人員或公司知識使用的助理 | Amazon Q |
| 以自有資料訓練的自訂模型 | Amazon SageMaker AI |

## 實務運作方式

架構師將每個團隊的需求對應到服務。

```text
團隊              需求                               服務
理賠受理          每天讀取 5,000 份掃描表單           Amazon Textract（表單與表格）
客服中心          非營業時間的語音理賠通報            Amazon Lex 機器人、Amazon Polly 語音，
                                                      透過聯絡中心
客訴              找出帶有怒氣的電子郵件              Amazon Comprehend 情緒分析
資料科學          詐欺預測模型                        Amazon SageMaker AI
理賠人員          長篇理賠檔案的摘要                  Amazon Bedrock 基礎模型
```

### 理賠受理流程

1. 一份掃描的 PDF 進入 S3 儲存貯體。
2. S3 事件啟動一個 Lambda 函式。
3. 函式呼叫 Textract，分析文件中的表單與表格。
4. Textract 回傳鍵值組，例如「保單號碼」及其數值，並附上信賴分數。
5. 函式將欄位寫入理賠資料庫。信賴分數低的欄位會交由文書人員審查。

```text
aws textract analyze-document --document '{"S3Object":{"Bucket":"claims-inbox","Name":"2026/11/claim-48213.pdf"}}' --feature-types FORMS TABLES
```

文書人員不再需要逐一輸入每個欄位，只需檢查不確定的欄位。

### 詐欺模型

資料科學團隊將兩年的已標記理賠資料匯出到 S3，在 SageMaker AI 筆記本中準備特徵，在受管運算資源上訓練模型，然後將它部署到端點。理賠系統會為每筆新理賠呼叫該端點，取得風險分數。由於詐欺手法會改變，模型需要重新訓練，團隊會安排每季執行一次。

### 負責任的使用

架構師在設計中加入兩項規則。在拒絕任何被模型標記的理賠之前，必須由人員審查；團隊也必須檢查模型在不同客戶群體上的結果，以找出不公平的偏誤。AWS 針對 Bedrock 與 SageMaker AI 都有記載負責任 AI 的做法，而考試也預期您知道，人工審查與監控仍然是您的責任。

## 常見誤區

- **對於現成 AI 服務已能完成的任務，卻選擇 SageMaker AI。** 如果 Textract 或 Translate 就能符合需求，就直接使用，不需要訓練。
- **混淆 Lex、Polly 與 Transcribe。** Lex 負責建立對話流程；Polly 把文字念出來；Transcribe 則把語音轉成文字。
- **以為 Bedrock 是從頭訓練模型。** 它提供的是存取現有基礎模型的能力，而且您可以加以自訂。
- **混淆 Comprehend 與 Textract。** Textract 從文件中擷取文字；Comprehend 則分析文字中的含義。
- **假設 AI 的輸出不需要審查。** 對於影響客戶的決策，應保留人員參與審查。

## 考試重點

- 將業務任務對應到現成的 AI 服務，例如 Textract、Comprehend、Rekognition、Lex、Polly、Transcribe 或 Translate。
- 知道 SageMaker AI 用於建置、訓練與部署自訂模型。
- 認出 Amazon Bedrock 是提供基礎模型與生成式 AI 應用程式的服務。
- 辨識 Amazon Q 是供開發人員與商業使用者使用的生成式 AI 助理。
- 理解 AI 服務不需要機器學習專業知識，而 SageMaker AI 則需要。

## 總結

- AWS AI 服務透過 API 提供已訓練好的模型，涵蓋文件、文字、影像、語音與聊天。
- Textract 讀取文件，Comprehend 分析文字，Rekognition 分析影像與影片。
- Lex 建立聊天機器人；Polly 負責說話；Transcribe 負責聽寫；Translate 負責翻譯。
- SageMaker AI 用於建置、訓練與部署自訂模型。
- Bedrock 提供基礎模型的存取；Amazon Q 則是生成式 AI 助理。
