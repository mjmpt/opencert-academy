---
id: aif-l-1.2b
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-1.2
lang: zh-hant
title: AWS 代管式 AI 服務，以及何時選擇傳統 ML 或基礎模型
summary: Amazon Comprehend、Transcribe、Translate、Polly、Lex、Rekognition、Textract、Personalize 與 SageMaker AI 各自的功能，以及法規、可解釋性與營運如何決定採用傳統 ML 還是 FM。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/comprehend/latest/dg/what-is.html
  title: What is Amazon Comprehend?
  checked: 2026-11-24
  expect:
  - comprehend
  - natural language
- url: https://docs.aws.amazon.com/transcribe/latest/dg/what-is.html
  title: What is Amazon Transcribe?
  checked: 2026-11-24
  expect:
  - transcribe
  - speech
- url: https://docs.aws.amazon.com/translate/latest/dg/what-is.html
  title: What is Amazon Translate?
  checked: 2026-11-24
  expect:
  - translate
- url: https://docs.aws.amazon.com/polly/latest/dg/what-is.html
  title: What is Amazon Polly?
  checked: 2026-11-24
  expect:
  - polly
  - speech
- url: https://docs.aws.amazon.com/lexv2/latest/dg/what-is.html
  title: What is Amazon Lex V2?
  checked: 2026-11-24
  expect:
  - lex
  - conversational
- url: https://docs.aws.amazon.com/rekognition/latest/dg/what-is.html
  title: What is Amazon Rekognition?
  checked: 2026-11-24
  expect:
  - rekognition
- url: https://docs.aws.amazon.com/textract/latest/dg/what-is.html
  title: What is Amazon Textract?
  checked: 2026-11-24
  expect:
  - textract
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
  title: What is Amazon SageMaker AI?
  checked: 2026-11-24
  expect:
  - sagemaker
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
一家保險公司的客服中心想要現代化。專案說明列出六項需求：把每一通錄音通話轉成文字，偵測客戶是否生氣，翻譯以葡萄牙文或波蘭文寫來的信件，讀取以掃描 PDF 形式送來的理賠表單，提供能透過電話受理首次出險通報的語音機器人，以及為每件理賠評估詐欺風險分數。資訊長底下的團隊人手不多，也沒有資料科學家。她在架構審查會議中提出問題：「這些需求中，哪些可以直接購買現成的 AWS 服務，哪些需要自訂模型，而基礎模型又在哪裡有意義？」
:::

## 核心知識

### 代管式 AI 服務：預先訓練好，透過 API 呼叫

AWS 提供的 AI 服務已內建 AWS 預先訓練好的模型。您把資料送到 API，就能取得結果。您不需要機器學習專業、訓練資料或伺服器。以下是考試預期您能辨識的服務：

| 服務 | 功能 | 客服中心的用途 |
|---|---|---|
| Amazon Transcribe | 自動語音辨識：語音轉文字 | 將錄製的通話轉成文字 |
| Amazon Comprehend | NLP：情緒、實體、關鍵片語、語言偵測、PII 偵測、自訂分類 | 偵測生氣的來電者，在文字中找出保單號碼 |
| Amazon Translate | 神經機器翻譯，支援多種語言之間的互譯 | 翻譯客戶來信 |
| Amazon Polly | 文字轉語音：逼真的語音 | 在語音機器人中朗讀回覆 |
| Amazon Lex | 以意圖與槽位建立對話式介面（聊天機器人與語音機器人） | 透過電話受理首次出險通報的機器人 |
| Amazon Rekognition | 圖像與影片分析：物件、人臉、圖像中的文字、內容審核 | 檢查車損照片 |
| Amazon Textract | 從文件中擷取印刷與手寫文字、表單與表格 | 讀取掃描的理賠表單 |
| Amazon Personalize | 根據互動資料提供即時個人化推薦 | 推薦相關的附加保障 |

當問題與這些服務的功能相符時，它們通常是最快也最便宜的途徑。多項服務可以組合使用：Transcribe 把通話轉成文字，Comprehend 評估情緒，Translate 處理其他語言。

### Amazon SageMaker AI：建置您自己的模型

**Amazon SageMaker AI** 是用來建置、訓練與部署您自己的 ML 模型的平台。當沒有任何代管式服務符合需求時使用它，例如以您自己的理賠歷史資料訓練的詐欺模型。它涵蓋資料準備、訓練、調校、部署到端點以及監控。它比代管式服務需要更多技能，但能完整掌控資料、演算法與模型。

### 基礎模型

**基礎模型（FM）** 是以廣泛資料預先訓練的超大型模型，能透過提示處理許多任務：摘要、回答問題、寫作、分類等等。在 AWS 上，您可以透過 **Amazon Bedrock**（代管式 API）或 **SageMaker JumpStart**（把模型部署到您自己的 SageMaker 環境）使用 FM。FM 很有彈性，但與針對特定任務的小型模型相比，它們體積較大、每次呼叫較慢，也較難解釋。

### 傳統 ML 還是基礎模型？

考試指南列出三個決定因素：法規考量、可解釋性需求與營運限制。

| 因素 | 指向傳統 ML | 指向基礎模型 |
|---|---|---|
| 法規 | 監管機關會稽核的決策（信用、理賠、招募）需要有文件紀錄、穩定的模型 | 起草與摘要，且由人員審閱輸出結果的情境 |
| 可解釋性 | 必須能說明哪些輸入驅動了決策 | 合理且經過審閱的答案就已足夠 |
| 資料形態 | 具標籤的結構化表格資料 | 非結構化文字、圖像、開放式問題 |
| 營運 | 嚴格的延遲、大量流量、每次呼叫成本低、輸出可預測 | 任務種類多元，且能在沒有訓練資料的情況下快速啟動 |
| 輸出 | 分數、類別、數字 | 自然語言或生成的內容 |

以表格式理賠資料進行的詐欺評分，是典型的 ML 問題：它需要大規模且一致、可稽核的結果。為理賠處理人員摘要一段 40 分鐘的通話，則是很適合 FM 的任務：輸入是非結構化的，輸出是文字，而且由人員閱讀。

## 實務運作方式

架構審查會議為六項需求產出一份服務對應圖。

```text
客服中心現代化：服務對應圖（架構審查 AR-212）

需求                              做法                    服務
通話錄音 -> 文字                  代管式 AI 服務          Amazon Transcribe
偵測生氣的客戶                    代管式 AI 服務          Amazon Comprehend（情緒）
葡萄牙文／波蘭文信件              代管式 AI 服務          Amazon Translate
掃描的理賠表單                    代管式 AI 服務          Amazon Textract（表單、表格）
首次出險通報語音機器人            代管式 AI 服務          Amazon Lex + Amazon Polly
理賠詐欺風險分數                  自訂傳統 ML             Amazon SageMaker AI
處理人員的通話摘要                基礎模型                Amazon Bedrock（人員審閱）

所需技能：7 項中有 5 項需要 API 整合；詐欺模型需要一位 ML 工程師（約聘）。
```

### 依序的通話處理管線

1. 通話錄音檔案落入一個 Amazon S3 儲存貯體。
2. Amazon Transcribe 產生逐字稿。
3. 如果語言不是英文，Amazon Translate 會轉換逐字稿。
4. Amazon Comprehend 回傳情緒，並偵測保單號碼等實體。
5. Amazon Bedrock 中的 FM 為理賠處理人員撰寫一段簡短的通話摘要。
6. 理賠欄位送到 SageMaker AI 的詐欺端點，由它回傳風險分數。

### 為什麼詐欺模型不是 FM

法遵人員要求，每一件被拒絕或被升級處理的理賠，都必須能向客戶與監管機關說明。在 SageMaker AI 中以已標記理賠資料訓練的梯度提升樹模型，能給出穩定的分數，能以特徵歸因來解釋，而且每次呼叫的成本只是幾分之一美分。FM 雖然也可以被提示「評估詐欺風險」，但它的答案會因每次執行而不同，難以解釋，而且每年一百萬件理賠的成本會高得多。

### 範例解析：劃分 API 與客製化工作的界線

針對客服中心，列出每通電話所需的輸出，並確認它是標準功能還是業務專屬的預測。由於所需任務普遍常見，且團隊建立模型的能力有限，語音轉文字、情緒分析、翻譯與文件文字擷取可評估採用代管 API。語音機器人不只是語音轉文字端點：它必須整合語音輸入、對話回覆，以及任何獲准的動作流程，因此架構審查應確認哪些部分已有可用服務，以及基礎模型在哪些環節有用。詐欺評分則不同，公司需要根據自身已標註的理賠結果，學得風險估計；通用生成式模型無法取代這項任務定義。對每項服務，請說明哪些資料會離開應用程式、哪些結果會被儲存，以及由誰處理不確定或後果重大的結果。估算呼叫量與成本，再用具代表性的樣本測試，之後才承諾正式營運。代管服務能減少基礎架構工作，但不會免除隱私、品質檢查、例外處理，或判斷輸出是否適用於理賠決策的責任。

### 審查備註：保護流程各環節的界線

在將樣本語言與文件送往任何服務前先行檢查，並依儲存輸出的敏感程度限制存取權。將原始檔案參照與擷取文字一併保留，讓審查人員能追查錯誤來源。定義服務逾時時的重試行為，並避免工作流程重試時儲存重複結果。對語音機器人，應將口頭回答與變更理賠紀錄等動作分開；授權與確認必須納入應用程式流程。這些檢查能讓小型團隊使用代管功能，同時繼續負責資料與業務決策。

:::predict 保險公司想要語音轉文字、情緒分析、翻譯、掃描表單擷取、語音機器人與詐欺評分，但沒有資料科學團隊；架構審查應如何區分？
常見的語音轉文字、情緒分析、翻譯與文件擷取任務可評估採用代管 API；對話式語音機器人體驗可評估採用基礎模型，並明確控制其動作。若有已標註結果且驗證結果支持，應將理賠詐欺評分視為客製化監督式 ML 問題，而非通用文字生成。
:::

:::warning 常見誤區
- **為已經解決的問題訓練自訂模型。** 語音轉文字、翻譯與 OCR 早已有代管式服務。先從這些服務開始。
- **混淆 Polly 與 Transcribe。** Transcribe 把語音轉成文字，Polly 把文字轉成語音。
- **混淆 Textract 與 Rekognition。** Textract 讀取文件、表單與表格；Rekognition 分析圖像與影片中的物件、人臉與場景。
- **把 FM 用於受監管的評分。** 結果不確定且難以解釋的輸出，不適合用在結構化資料上需要稽核的決策。
- **忘記機器人可以使用 Lex。** Lex 提供意圖、槽位與對話管理，是對話式介面的代管式服務。
:::

:::exam-lens 考試重點
- 把業務需求對應到 Comprehend、Transcribe、Translate、Polly、Lex、Rekognition、Textract、Personalize 或 SageMaker AI。
- 說明代管式 AI 服務已經預先訓練，不需要 ML 專業，而 SageMaker AI 用於自訂模型。
- 依據法規、可解釋性與營運限制，在傳統 ML 與 FM 之間做選擇。
- 辨識組合式管線，例如先 Transcribe 再 Comprehend。
:::

## 總結

- 代管式 AI 服務透過 API 提供預先訓練好的能力，不需要自行訓練。
- Transcribe：語音轉文字。Polly：文字轉語音。Translate：語言。Comprehend：文字洞察。Lex：機器人。Rekognition：圖像與影片。Textract：文件。
- 當沒有代管式服務符合需求時，SageMaker AI 用來建置、訓練並代管自訂模型。
- 傳統 ML 適用於結構化、受監管、大量且必須能解釋的評分。
- 基礎模型適用於非結構化、開放式的任務，並由人員審閱輸出結果。
