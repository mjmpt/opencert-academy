---
id: clf-l-3.7
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.7]
lang: zh-hant
title: "AWS 上的 AI 與機器學習服務"
summary: "介紹用於文件、文字、影像、語音與對話的現成 AI 服務、用於建置自有模型的 Amazon SageMaker AI，以及用於生成式 AI 的 Amazon Bedrock 與 Amazon Q。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon sagemaker ai, amazon lex"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
    title: "What is Amazon SageMaker AI? (AWS documentation)"
    checked: 2026-12-24
    expect: ["SageMaker AI", "Build, train, and deploy ML and foundation models"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
    title: "What is Amazon Bedrock? (AWS documentation)"
    checked: 2026-12-24
    expect: ["foundation models"]
  - url: https://docs.aws.amazon.com/lexv2/latest/dg/what-is.html
    title: "What is Amazon Lex V2? (AWS documentation)"
    checked: 2026-12-24
    expect: ["conversational interfaces"]
  - url: https://docs.aws.amazon.com/decision-guides/latest/decision-guides/bedrock-or-sagemaker.html
    title: "Amazon Bedrock or Amazon SageMaker AI? (AWS Decision Guide)"
    checked: 2026-12-24
    expect: ["Amazon Bedrock", "Amazon SageMaker AI"]
  - url: https://docs.aws.amazon.com/textract/latest/dg/sync.html
    title: "Process single-page documents synchronously with Amazon Textract (AWS documentation)"
    checked: 2026-12-24
    expect: ["single-page documents", "JPEG, PNG, PDF, and TIFF"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 保險理賠 AI 自動化策略
一家保險公司每天以人工處理 5,000 份掃描的 PDF 理賠申請書，同時希望能提供下班後的電話理賠通報、依情緒傾向分流客戶客訴、為理賠專員產出理賠檔案摘要，而且有兩位資料科學家正負責打造專屬的詐欺偵測模型。在**現成 AWS AI API**、**生成式 AI（Amazon Bedrock / Amazon Q）**與 **Amazon SageMaker AI** 之間選對層級，就能避免在現成 API 即可解決問題時重複造輪子建置自訂 ML 基礎設施。
:::

## AWS 上 AI 與機器學習的三個層級

| AI 層級 | 使用對象 | 所需基礎設施與 ML 技能 | AWS 服務 |
|---|---|---|---|
| **1. 現成 AI 服務** | 呼叫受管 API 的應用程式開發人員 | **無須 ML 專業知識**；依 API 呼叫次數計費 | **Textract、Comprehend、Rekognition、Lex、Polly、Transcribe、Translate、Kendra** |
| **2. 生成式 AI 服務** | 開發人員、IT 管理員與業務使用者 | 提示詞設計、RAG、API 整合（無須管理 GPU 叢集） | **Amazon Bedrock**（基礎模型 API）、**Amazon Q**（開發與商業 AI 助理） |
| **3. 自訂 ML 平台** | 資料科學家與 ML 工程師 | 使用自有資料集建置、訓練、調校與部署自訂模型 | **Amazon SageMaker AI** |

## CLF-C02 AI 服務快速配對表

| 業務需求 | 對應 AWS 服務 | 一句話區辨重點 |
|---|---|---|
| 從掃描 PDF 中擷取印刷／手寫文字、**表單與表格** | **Amazon Textract** | 超越基礎 OCR，可回傳結構化的鍵值表單欄位 |
| 分析文字中的**情緒**、關鍵片語、實體或語言 | **Amazon Comprehend** | 自然語言處理（NLP），用於語意理解與負評客訴分流 |
| 分析**影像與影片**（物件、場景、人臉、不當內容） | **Amazon Rekognition** | 電腦視覺驗證（例如核對車輛受損照片） |
| 建置**對話式聊天機器人**（語音與文字） | **Amazon Lex** | 與 Alexa 同源的對話引擎；可與 Amazon Connect 整合 |
| 將**文字轉為自然語音** | **Amazon Polly** | 在電話線路上朗讀理賠狀態 |
| 將**錄音語音轉為文字** | **Amazon Transcribe** | 將客服中心通話音訊轉成可搜尋的逐字稿 |
| 跨語言翻譯文字 | **Amazon Translate** | 快速神經機器翻譯 |
| 自然語言**企業文件搜尋** | **Amazon Kendra** | 針對內部規章知識庫進行智慧搜尋 |
| 透過單一 API 使用**基礎模型**建置生成式 AI 應用 | **Amazon Bedrock** | 無伺服器存取 Amazon 與第三方基礎模型、RAG 知識庫與代理程式 |
| 用於程式碼或企業知識的現成**生成式 AI 助理** | **Amazon Q** | **Q Developer**（程式碼／AWS 疑難排解）與 **Q Business**（具存取控制的企業問答） |
| 建置、訓練、調校與部署**自訂 ML 模型** | **Amazon SageMaker AI** | 受管筆記本、訓練工作、超參數調校與推論端點（例如自訂詐欺評分） |

## 搭配負責任 AI 監督自動化理賠收件

```bash
# 從訓練儲存貯體中的單頁合成理賠單擷取表單與表格。
aws textract analyze-document \
  --region eu-west-1 \
  --document '{"S3Object":{"Bucket":"oca-training-claims-example","Name":"sample/claim-48213.pdf"}}' \
  --feature-types FORMS TABLES \
  --query '{Pages:DocumentMetadata.Pages,BlockTypes:Blocks[].BlockType}' \
  --output json
```

請確認輸出回報為單頁，且包含預期表單欄位與表格對應的 Textract block types。此指令對 AWS 實際執行時會產生分析費用，因此請使用經許可的訓練帳戶以及位於同一 Region 儲存貯體中的合成單頁文件。多頁文件處理須使用非同步工作流程。缺漏或信心度偏低的欄位應分派給承辦人員複核，並將擷取數值暫存為理賠流程的草稿資料。至於自訂的 **Amazon SageMaker AI** 詐欺模型，在做出理賠決策前也必須由人工理賠員覆核標記結果，並在核准審查時比較模型在代表性群體間的誤差差異。

:::predict 檢查前先預測：某位客服系統架構師需要（1）將通話錄音轉為文字逐字稿，（2）偵測哪些客戶電子郵件表達了憤怒情緒，以及（3）在不管理 GPU 的情況下使用基礎模型打造一個能摘要長篇理賠檔案的生成式 AI 助理。請說出這三項確切的 AWS 服務。
**1. Amazon Transcribe**（語音轉文字）、**2. Amazon Comprehend**（情緒／NLP 分析）以及 **3. Amazon Bedrock**（用於摘要與生成式 AI 應用的無伺服器基礎模型 API）。
:::

:::warning 常見的 AI/ML 考試混淆
- **明明有現成 AI API 卻誤選 SageMaker AI**：當 **Textract** 或 **Translate** 已可開箱即用時，切勿自己訓練客製化的 OCR 或翻譯模型。
- **混淆 Lex、Polly 與 Transcribe**：**Lex** = 對話聊天機器人；**Polly** = 文字轉語音（負責說）；**Transcribe** = 語音轉文字（負責聽）。
- **混淆 Textract 與 Comprehend**：**Textract** 從文件中擷取文字、表單與表格；**Comprehend** 從文字中擷取*語意與情緒*。
- **誤以為 Bedrock 是從頭訓練基礎模型**：Bedrock 透過 API 提供預先訓練的**基礎模型**，讓您得以客製化或結合企業資料接地（grounding）。
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.7 AI/ML) 檢查重點
- 即刻配對所有現成 API：**Textract**（文件／表單）、**Comprehend**（NLP／情緒）、**Rekognition**（影像／影片）、**Lex**（聊天機器人）、**Polly**（文字轉語音）、**Transcribe**（語音轉文字）、**Translate**（翻譯）、**Kendra**（智慧企業搜尋）。
- 區分 **Amazon Bedrock**（通往**基礎模型**的無伺服器 API）、**Amazon Q**（開發與商業 AI 助理）與 **Amazon SageMaker AI**（建置／訓練／部署自訂 ML 模型）。
:::

## 在選擇服務前先審查 AI 需求

理賠團隊提出了一張變更申請，希望打造一位能摘要保單文件並提示理賠檔案中哪些部分需要人工覆核的助理。此需求需要既有的基礎模型、從核准企業文件中檢索資訊，以及控制回應內容的機制，但並不需要公司從頭發明全新的模型架構。**Amazon Bedrock** 是應優先評估的服務，因為它提供對基礎模型的受管存取以及建置生成式 AI 應用的工具。不過，團隊仍必須自行設定模型、接地資料、存取權限與安全護欄。「受管」並不代表答案永遠正確，也不代表可以不經原則審查就將敏感理賠資料送入模型。

另一張工單則要求資料科學團隊利用保險公司自有的歷史理賠結果、結構化欄位與已核准標籤來預測詐欺。**Amazon SageMaker AI** 支援更完整的模型開發路徑，涵蓋資料準備、訓練、調校、評估與部署。團隊可以使用保留測試集比較候選模型，並監控各理賠類別的表現。SageMaker AI 訓練工作本身不會決定公司是否拒賠，在企業流程下仍須由人工理賠審查員為不利決策負責。

AWS 也提供涵蓋範圍更廣的 **Amazon SageMaker** 平台，橫跨資料、分析與 AI 能力；而考試中的正式服務名稱 **Amazon SageMaker AI** 則專指模型建置與部署服務。請勿將整個 SageMaker 平台簡化描述成只有訓練筆記本，也不要拿更廣泛的平台名稱來暗示 Bedrock 與 SageMaker AI 可以互相取代。Amazon Bedrock 聚焦於利用基礎模型建置應用程式與代理程式；SageMaker AI 則用於自訂 AI、預測型機器學習與需要更高模型開發控制權的傳統機器學習工作流程。當某個以 SageMaker AI 開發或客製化的模型後續透過生成式應用路徑對外提供服務時，團隊可能會同時使用兩者，但那是一種設計選擇，而非每個專案的必要條件。

### 核准、暫緩或駁回擬議的 AI 範圍

對於助理試點專案，請在串接理賠文件之前先定義驗收測試集。請使用不包含個人識別碼的小型核准樣本、驗證每則回應是否引用或指向來源資料，並刻意測試在核准語料庫中沒有答案的問題。唯有當助理能拒絕憑空編造無根據的保單條款、存取權限保持在核准角色內，且人工審查員能清楚區分生成建議與來源原文時，才可核准試點。若回應在毫無證據的情況下自信地做出理賠決定，請立即暫停上線並修正檢索、提示詞或審查工作流程。

對於自訂詐欺模型，請保留獨立的驗證工單，記錄具版本控制的訓練集、資料切分日期、預期誤報覆核率以及將案件轉送人工覆核的門檻值，並在保留資料上比較基準模型與新模型。成功的結果應在不對任何客戶群體造成大幅未解差距的前提下改善議定指標。如果效能提升僅出現在訓練樣本上，或某個特定客群出現顯著較高的誤報率，請駁回本次發布並重新調查資料與評估設計。Cloud Practitioner 考試關注的是選擇正確的服務類別與監督邊界，而非背誦特定的模型演算法。

:::warning 受管 AI 依然需要決策負責人
Amazon Bedrock 可以減輕基礎模型應用的基礎設施負擔，Amazon SageMaker AI 則能管理模型開發基礎設施。但兩項服務都無法取代企業對資料權利、存取權限、準確度、偏見、隱私與重大決策的審查。在負責任的擁有者核實之前，請一律將生成文字視為輔助性輸出。
:::

:::exam-lens 目標 clf-3.7 的服務選擇原則
當所需功能已以受管 API 形式提供時，請選用現成服務（Textract、Comprehend、Rekognition、Lex、Polly、Transcribe、Translate、Kendra）。當需求為使用基礎模型打造生成式 AI 應用程式時，請選用 Amazon Bedrock。當需求為建置、訓練、調校或部署自訂模型時，請選用 Amazon SageMaker AI。請認清 Amazon SageMaker 是較廣泛的平台，而 Amazon SageMaker AI 是指定的 AI 服務。請選擇能完成任務的最簡服務，並在重大決策中保留人工監督。
:::
