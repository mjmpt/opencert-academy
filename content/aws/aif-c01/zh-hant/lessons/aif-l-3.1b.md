---
id: aif-l-3.1b
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-3.1
lang: zh-hant
title: 檢索增強生成與 AWS 上的向量儲存
summary: RAG 如何以您自己的文件為基礎支撐基礎模型，Amazon Bedrock Knowledge Bases 如何執行整個管線，以及哪些 AWS 資料庫可以儲存嵌入（OpenSearch Service、搭配 pgvector 的 Aurora 與 RDS for PostgreSQL、Neptune
  Analytics、S3 Vectors）。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base.html
  title: Amazon Bedrock Knowledge Bases
  checked: 2026-11-24
  expect:
  - knowledge bases
  - retrieval augmented generation
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-setup.html
  title: Prerequisites for using a vector store you created for a knowledge base (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - neptune analytics
  - amazon s3 vectors
  - aurora
- url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/knn.html
  title: k-NN search (Amazon OpenSearch Service)
  checked: 2026-11-24
  expect:
  - vector
- url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/AuroraPostgreSQL.VectorDB.html
  title: Aurora PostgreSQL as a vector database (pgvector)
  checked: 2026-11-24
  expect:
  - pgvector
- url: https://docs.aws.amazon.com/neptune-analytics/latest/userguide/vector-index.html
  title: Vector indexing in Neptune Analytics
  checked: 2026-11-24
  expect:
  - vector search index
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-chunking.html
  title: How content chunking works for knowledge bases (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - chunking
  - semantic chunking
  - hierarchical chunking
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
一家製造公司的現場工程師每天多次打電話給服務台，問的問題像是「P-400 泵浦型號的 M12 螺栓要用多少扭力？」答案存放在 Amazon S3 中的 9,000 份 PDF 維修手冊、技術公告與試算表裡。先前的試點聊天機器人只靠基礎模型作答，結果給出了自信但錯誤的扭力值，因為模型從來沒有讀過這些手冊。服務主管開了一張專案工單：「答案必須來自我們的文件，要標示出處，而且工程部門發布新公告時，答案要能保持最新。」
:::

## 核心知識

### 什麼是 RAG

**檢索增強生成（RAG）**結合了搜尋與生成。使用者提出問題時，系統先**檢索**您自己資料中最相關的段落，接著**擴充**提示，把這些段落加入其中，最後由模型根據這些段落**生成**答案。模型的權重不會改變，它的知識來自請求當下檢索到的文字。

RAG 同時解決三個問題：

- **私有知識**：模型可以根據它從未受過訓練的文件回答。
- **時效性**：更新文件後，下一個答案就會反映變更，無需重新訓練。
- **可追溯性**：答案可以引用來源段落，讓使用者查核。

它也能減少幻覺，因為模型被要求依據提供的文字回答，不過無法完全消除幻覺。

### RAG 管線

**擷取（事先完成，內容變更時重複執行）：**

1. 從資料來源讀取文件，例如 S3 儲存貯體。
2. 將文件**解析**為文字（PDF、Word、HTML、表格）。
3. 將文字**切分**為段落。
4. 以嵌入模型為每個段落建立**嵌入**。
5. 將向量、段落文字與中繼資料存入**向量儲存**。

**查詢（每次請求都會執行）：**

1. 以相同的嵌入模型為使用者的問題建立嵌入。
2. 在向量儲存中搜尋與問題向量最接近的段落（通常會結合關鍵字搜尋，稱為混合搜尋）。
3. 可選擇依中繼資料過濾，例如產品型號或文件日期。
4. 將最相關的段落放入提示，並指示模型只能根據這些段落回答。
5. 基礎模型生成答案，並附上段落的引用。

### Amazon Bedrock Knowledge Bases

**Amazon Bedrock Knowledge Bases** 是受管的 RAG 服務。您只要指定資料來源、選擇嵌入模型與向量儲存，它就會處理解析、切分、嵌入、儲存與檢索。應用程式可以只呼叫它檢索段落，或在一次呼叫中檢索並生成附有引用的答案。切分策略包括固定大小、階層式與語意切分，若每個檔案本身就是一個段落，也可以不切分。商業應用包括內部服務台、政策與人資助理、客戶自助服務，以及合約或研究搜尋。

### AWS 上的向量儲存

| 儲存方式 | 說明 | 常見選擇原因 |
|---|---|---|
| Amazon OpenSearch Service 與 OpenSearch Serverless | 具備 k-NN 向量搜尋與全文搜尋的搜尋引擎 | 大規模混合關鍵字與向量搜尋；Knowledge Bases 可以替您建立索引 |
| Amazon Aurora PostgreSQL | 具備 pgvector 擴充功能的關聯式資料庫 | 讓向量與關聯式資料及 SQL 放在一起；團隊已在使用 PostgreSQL |
| Amazon RDS for PostgreSQL | 同樣支援 pgvector 的受管 PostgreSQL | 與 Aurora 相同的概念，但運行在標準 RDS 上 |
| Amazon Neptune Analytics | 具備向量搜尋索引的圖形分析引擎 | 關係很重要時（GraphRAG）：零件、組合件、供應商 |
| Amazon S3 Vectors | 位於 Amazon S3 中的向量儲存貯體與索引 | 大量向量、查詢不頻繁，且需要低成本的情況 |

Bedrock Knowledge Bases 也支援部分第三方儲存，例如 Pinecone、Redis Enterprise Cloud 與 MongoDB Atlas。

AWS 文件中有幾項值得注意的事實：儲存的向量維度必須與嵌入模型相符（例如某些文字嵌入模型使用 1,024 維）；一個 Neptune Analytics 圖形只能有一個向量索引，而且必須隨圖形一起建立；S3 Vectors 的設計目標是在查詢並非持續進行的情況下，提供具成本效益的儲存。

### RAG 與微調的比較

| 問題 | RAG | 微調 |
|---|---|---|
| 模型會改變嗎？ | 不會 | 會，權重會被更新 |
| 知識如何更新？ | 重新同步文件 | 重新訓練 |
| 能否引用來源？ | 自然可以 | 無法提供 |
| 主要成本 | 嵌入、向量儲存、較長的提示 | 訓練工作、模型儲存、託管 |
| 最適合 | 會變動的事實、私有文件 | 風格、格式、任務行為 |

## 實務運作方式

雲端團隊使用 Bedrock Knowledge Bases 建構維修手冊助理。

```text
知識庫：field-service-kb（變更 CHG-6120）

資料來源        s3://svc-manuals-prod/（PDF 手冊、公告、規格表）
中繼資料檔      每份文件一個：product_model、doc_type、published_date
解析            用於規格表表格的基礎模型解析器
分塊            階層式（父段落搭配較小的子區塊）
嵌入            文字嵌入模型，1,024 維
向量儲存        OpenSearch Serverless 向量集合（快速建立）
同步            每晚執行，另外在工程部門發布公告時隨選執行
檢索            混合搜尋，前 6 個區塊，依 product_model = 使用者所選型號過濾
生成            附指示的 FM：只根據來源回答，引用文件與頁碼；
                若來源中沒有答案，則回答 "not found in the manuals"（在手冊中找不到）
存取            應用程式使用 IAM 角色；S3 儲存貯體為私有；KMS 加密
```

### 範例請求

```text
問題：泵浦 P-400 上 M12 螺栓的扭力設定為何？
過濾：product_model = P-400
檢索到：P-400 Service Manual rev 7，第 5.3 節（表 5-2）
        公告 SB-2026-14（序號 >= 40000 時取代表 5-2）
回答：序號低於 40000 者，請使用 P-400 Service Manual rev 7 表 5-2 的數值。序號 40000 及以後者，公告 SB-2026-14 提供了更新的數值。請問這台泵浦的序號是多少？
來源：[手冊 rev 7 第 88 頁] [SB-2026-14 第 1 頁]
```

模型同時找到了手冊與較新的公告，並且詢問序號，而不是隨意猜測。這正是服務主管想要的行為。

### 選擇向量儲存

團隊選擇了 OpenSearch Serverless，原因有兩個：混合搜尋能幫助處理像「M12」這類單靠嵌入可能無法良好匹配的零件編號；而且 Knowledge Bases 可以自動建立向量索引。之後，可靠性團隊想詢問「哪些泵浦與故障型號共用同一個密封件？」這類關係型問題。為了這種問題，他們計畫在 Neptune Analytics 上建立第二個知識庫。

:::predict 當手冊與較新的公告對 P-400 有衝突時，服務台應信任哪項證據？
檢索到的段落列出產品型號、手冊修訂版、公告識別碼，以及公告適用的序號範圍。在提供扭力值之前，先詢問泵浦序號。若低於 40000，引用手冊表格；若為 40000 或以上，引用公告。若檢索結果缺少任一來源，或無法確認範圍，就說明現有段落不足以確定答案，並將工單轉交來源核查。這項判斷使用檢索到的中繼資料與文字，而不是模型的一般記憶。只有在引用能支持所述數值，且確實適用於此設備變體時，才有用。現場作業依據文件之前，操作人員也應透過知識庫同步記錄確認文件為最新版本。
:::

:::warning 常見誤區
- **以為 RAG 會改變模型。** RAG 會在請求時加入上下文，模型權重維持不變。
- **嵌入維度不一致。** 向量索引的維度必須與嵌入模型相符，否則擷取會失敗。
- **段落過大或過小。** 過大的段落會稀釋相關性並耗用權杖；過小的段落會失去上下文。請測試切分策略。
- **沒有「我不知道」的指示。** 若沒有這項指示，檢索找不到內容時，模型可能會用猜測填補空缺。
- **忘記存取控制。** 知識庫可能會讓人看到其索引的所有文件。只索引使用者可以看見的內容，或依中繼資料過濾。
:::

:::exam-lens 考試重點
- 定義 RAG，並說明它如何以公司資料為答案提供依據。
- 描述 Amazon Bedrock Knowledge Bases 及其商業用途。
- 辨識 AWS 向量儲存：OpenSearch Service、搭配 pgvector 的 Aurora 與 RDS for PostgreSQL、Neptune Analytics，以及 Knowledge Bases 支援的其他儲存。
- 在時效性、引用與成本方面比較 RAG 與微調。
:::

## 總結

- RAG 會檢索相關段落並加入提示，模型再根據這些段落回答。
- 擷取流程會解析、切分、嵌入並儲存文件；查詢流程會為問題建立嵌入，並依相似度搜尋。
- Bedrock Knowledge Bases 管理整個 RAG 管線，並回傳引用。
- OpenSearch、搭配 pgvector 的 Aurora 或 RDS、Neptune Analytics 與 S3 Vectors 都可以儲存嵌入。
- 知識會變動或屬於私有時使用 RAG；行為則以微調處理。
