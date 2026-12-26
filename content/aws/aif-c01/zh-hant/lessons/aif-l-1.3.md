---
id: aif-l-1.3
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-1.3
lang: zh-hant
title: AI/ML 開發生命週期：管線階段、模型來源與正式環境的部署選項
summary: 從業務目標到監控的 ML 管線各階段、模型的來源、模型在正式環境中的提供方式，以及每個階段由哪些 AWS 服務支援。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
  title: What is Amazon SageMaker AI?
  checked: 2026-11-24
  expect:
  - sagemaker
- url: https://docs.aws.amazon.com/wellarchitected/latest/machine-learning-lens/machine-learning-lens.html
  title: Machine Learning Lens (AWS Well-Architected)
  checked: 2026-11-24
  expect:
  - machine learning lens
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/sms.html
  title: Amazon SageMaker Ground Truth
  checked: 2026-11-24
  expect:
  - ground truth
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/feature-store.html
  title: Amazon SageMaker Feature Store
  checked: 2026-11-24
  expect:
  - feature store
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/studio-jumpstart.html
  title: SageMaker JumpStart (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - jumpstart
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
  title: What is Amazon Bedrock?
  checked: 2026-11-24
  expect:
  - amazon bedrock
  - foundation models
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain1.html
  title: AIF-C01 exam guide, Domain 1 (AWS)
  checked: 2026-11-24
  expect:
  - kiro
  - amazon quick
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
一家能源公司想預測其電網中哪些變壓器在未來 90 天內可能故障，讓現場維修團隊能在停電前更換它們。上一季，一位資料科學家在筆記本中建立了一個看起來很有潛力的模型，但沒有人知道如何把它部署到正式環境、由誰負責，或如何讓它維持準確。營運經理開了一張工單：「在我們為第二階段撥款之前，我們需要一套從資料到上線模型、階段清楚且有指名 AWS 服務的可重複流程。」雲端架構師於是擬定了這套生命週期。
:::

## 核心知識

### ML 管線的階段

AWS Well-Architected 機器學習透鏡把 ML 生命週期描述為一組階段。以白話來說如下：

1. **業務目標與問題界定。** 模型要支援什麼決策？如何衡量成功？「將非計畫性的變壓器停電減少 20%」是一個目標。界定問題能把它轉換成 ML 任務：二元分類，判斷 90 天內是否故障（是或否）。
2. **資料蒐集。** 從來源系統收集感測器讀數、維護紀錄、天氣與資產年齡，集中存放到 Amazon S3 等中央儲存區。
3. **資料準備（前處理）。** 清理遺漏值、修正單位、合併來源，並切分為訓練集、驗證集與測試集。
4. **特徵工程。** 把原始資料轉換成模型可以學習的輸入，例如「過去 30 天的平均油溫」或「距離上次保養的年數」。特徵可以儲存在特徵儲存區中，並與他人共用。
5. **標記。** 對於監督式學習，每一筆訓練範例都需要正確答案。在這個案例中就是：這台變壓器在讀數之後 90 天內是否故障？
6. **模型訓練。** 對訓練資料執行演算法。
7. **超參數調校。** 嘗試演算法的不同設定（例如樹的深度或學習率），並保留最佳者。
8. **評估。** 使用在界定問題時選定的指標，在模型未見過的資料上進行衡量。
9. **部署。** 讓模型可用於推論：一個端點、一個批次作業或一個 API。
10. **監控與回饋。** 在正式環境中觀察模型，偵測資料或品質的漂移，並把新的已標記資料回饋到重新訓練中。

這條管線是一個循環，而不是一條直線。監控的結果會把工作送回資料蒐集與訓練階段。

### 各階段對應的 AWS 服務

| 階段 | AWS 服務或功能 |
|---|---|
| 蒐集並儲存資料 | Amazon S3、AWS Glue |
| 準備資料 | SageMaker Data Wrangler、AWS Glue |
| 儲存並共用特徵 | SageMaker Feature Store |
| 標記資料 | SageMaker Ground Truth |
| 訓練與調校 | SageMaker AI 訓練作業、自動模型調校 |
| 免程式碼建置 | SageMaker Canvas |
| 預先訓練與開放模型 | SageMaker JumpStart、Amazon Bedrock |
| 註冊與核准模型 | SageMaker Model Registry |
| 部署 | SageMaker AI 端點、批次轉換 |
| 監控 | SageMaker Model Monitor |
| 自動化整個流程 | SageMaker Pipelines |

考試指南還列出 **Amazon Quick**，這是一個讓業務使用者處理資料、報表與 AI 助理的工作區；以及 **Kiro**，這是 AWS 為開發人員推出的 AI 工具，協助撰寫與修改程式碼。您只需要辨識它們的位置：Quick 位於業務使用者端，Kiro 位於開發人員端，而 Bedrock 與 SageMaker AI 用於建置與執行模型。

### 模型從何而來

- **開放原始碼或第三方的預先訓練模型。** 您從別人以大量資料訓練好的模型開始。SageMaker JumpStart 與 Amazon Bedrock 提供許多此類模型。這能節省時間與訓練成本。
- **微調模型。** 您拿一個預先訓練好的模型，用自己的資料為您的任務繼續訓練。
- **從頭訓練的自訂模型。** 您用自己的資料從零建置模型。對於像變壓器故障這類表格式問題，這種做法很常見，而且成本可以負擔。對於大型基礎模型，從頭訓練很少值得其成本。

### 在正式環境中使用模型的方式

| 選項 | 意義 | 取捨 |
|---|---|---|
| 代管式 API 服務 | 呼叫由供應商代管的模型，例如 Amazon Bedrock 中的基礎模型 | 不需要自行執行基礎設施；依使用量付費；對執行環境的掌控較少 |
| 自行代管的 API | 把模型部署到您自己的端點，例如 SageMaker AI 端點或您自行執行的容器 | 完整的掌控與客製化；您要自行決定規模、擴展、修補並為容量付費 |

## 實務運作方式

架構師為第二階段撰寫生命週期計畫。

```text
變壓器故障模型：生命週期計畫（工單 OPS-3310）

目標       12 個月內將非計畫性的變壓器停電減少 20%
問題定義   二元分類：90 天內是否故障（是／否），每台資產每週一次分數
資料       SCADA 感測器匯出 + 維護系統 + 天氣 -> s3://grid-ml-raw/
準備       Glue 作業每晚執行：清理、合併、每台資產每週彙總
特徵       oil_temp_avg_30d, load_peak_7d, age_years, days_since_service
           -> SageMaker Feature Store（與可靠度團隊共用）
標籤       來自停電紀錄：failed_within_90d = 1 / 0
訓練       SageMaker AI 訓練作業，XGBoost 內建演算法，以召回率調校
評估       保留的 2025 年資料，精確率 0.30 時最低召回率 0.75
註冊       SageMaker Model Registry，狀態 PendingManualApproval
部署       每週一 05:00 批次轉換 -> 清單提供給現場維修團隊
監控       SageMaker Model Monitor 監看輸入資料；每季檢視召回率
重新訓練   每季一次，或漂移警報觸發時
```

### 為什麼這裡採用批次與自行代管

現場維修團隊在週一早上規劃他們的一週。沒有人需要毫秒級的分數，因此每週一次的批次轉換比即時端點便宜。這個模型是在電力公司自己的資料上訓練的自訂 XGBoost 模型，因此它是自行部署在 SageMaker AI 上，而不是透過代管式 FM API 呼叫。

### 誰負責什麼

計畫為每個階段指定負責人：資料工程團隊負責蒐集與準備，資料科學家負責訓練與評估，營運經理核准註冊表中的模型，平台團隊負責部署與監控。清楚的責任分工，正是把一本筆記本變成產品的關鍵。

### 範例解析：讓交接流程具備可稽核性

公用事業公司的 notebook 是實驗，還不是正式營運流程。在界定階段，記下故障預警時間窗、評分頻率與業務指標，讓資料管線與評估服務於同一目標。為每項資料來源指定負責人，並保留可重現的快照或版本參照。準備資料時，記錄資料表合併、缺漏值與特徵計算方式，確保下次執行能產生可比較的輸入。訓練紀錄必須將程式碼、資料與參數連結到模型成品。評估時應使用保留樣本，並採用能反映漏掉故障與不必要檢查之營運成本的指標。部署前，記錄由誰審查結果並核准升版。發布後，每筆評分都要記錄模型版本，並依基準監控輸入資料與模型品質。監控發現變化時應建立審查工作，不可在未告知的情況下重新訓練並取代已部署成品。團隊的負責人清單應涵蓋資料蒐集、特徵、訓練、核准、端點或批次作業，以及重新訓練。這些紀錄能讓營運人員說明每週清單由哪個模型產生、重現其結果，並在版本不佳時回復舊版。紀錄也能顯示模型輸出是否仍值得投入資料蒐集與處理成本。

### 發布審查：保留回復舊版的途徑

公用事業公司應將候選模型結果與目前營運流程比較，不能只看 notebook 指標。記錄預期每週清單筆數、派員檢查正常變壓器的成本，以及漏掉即將故障變壓器的風險。保留先前核准的模型，以便新版本產生非預期變化時回復舊版。評分清單應標明模型版本與產生時間；只有經驗證後，才將現場回饋作為已標註證據交回團隊。這些決策能將技術監控連結到負責任的服務負責人，並在品質變化時提供實際的應對方式。

:::predict 變壓器模型在 notebook 中看來很有前景，但沒有人能指出正式營運負責人，也無法重現訓練；第二階段應要求哪些生命週期證據？
要求建立可重複且有版本紀錄的管線，涵蓋資料蒐集與準備、特徵、標籤、訓練、調校及保留資料評估。將模型登錄以供指定人員核准，每筆評分都記錄已部署版本，並指定監控與重新訓練負責人，同時定義足以支持持續使用的營運指標。
:::
```oca-lab
{
  "id": "aif-c01-transformer-lifecycle-release",
  "type": "branch",
  "title": "將變壓器 notebook 轉為受控的正式營運模型",
  "start": "repeat",
  "nodes": {
    "repeat": {
      "prompt": "公用事業公司有一份很有前景的 notebook，但無法重現訓練，也說不出模型負責人。第二階段計畫應先建立什麼？",
      "choices": [
        {
          "label": "以可重複的管線管理資料、程式碼、特徵與訓練設定的版本，並為每個階段指定負責人。",
          "verdict": "best",
          "outcome": "團隊能重現執行結果，並找出每個交接階段的責任人。",
          "explain": "單靠 notebook 無法記錄可重複的正式營運流程。將輸入、程式碼、設定與負責人連結，就能追溯訓練過程。",
          "next": "promote"
        },
        {
          "label": "直接部署 notebook 輸出，讓各現場小組自行判斷哪份評分清單才是最新版本。",
          "verdict": "avoid",
          "outcome": "不同小組可能依據未追蹤的模型成品行動，既沒有可重現的評估，也沒有負責人。",
          "explain": "正式營運需要明確的模型版本、受控部署與清楚的責任歸屬。非正式散發無法提供生命週期證據。"
        }
      ]
    },
    "promote": {
      "prompt": "可重複執行流程產生了候選模型。現場人員使用每週評分前，應通過什麼關卡？",
      "choices": [
        {
          "label": "使用保留資料依議定的故障指標進行評估，登錄候選模型，並在部署前要求指定人員核准。",
          "verdict": "best",
          "outcome": "升版的成品具備書面證據，且有明確的核准責任人。",
          "explain": "保留資料評估能檢查模型的泛化能力，登錄與核准則讓正式使用的模型選擇可供稽核。指標應反映已說明的營運目標。"
        },
        {
          "label": "升版最新一次執行的模型，因為近期訓練日期代表它更準確。",
          "verdict": "avoid",
          "outcome": "較新的模型可能在尚未證明品質符合公用事業公司要求前，就送到現場人員手上。",
          "explain": "近期訓練不等於評估結果。升版前應以未見過的資料比較候選模型表現，並保留核准紀錄。"
        }
      ]
    }
  }
}
```

:::warning 常見誤區
- **跳過問題界定。** 如果沒有明確的目標與成功指標，團隊就無法判斷模型是否夠好。
- **把測試資料洩漏到訓練中。** 如果測試集影響了訓練或特徵設計，評估分數會比實際表現好看。
- **把部署當成終點。** 模型會隨著資料變化而退化。監控與重新訓練是生命週期的一部分。
- **從頭訓練基礎模型。** 應從預先訓練好的模型開始並加以調整；完整的預訓練成本高得多。
- **混淆 Ground Truth 與 Model Monitor。** Ground Truth 在訓練前為資料加上標籤。Model Monitor 則在部署後監看模型。
:::

:::exam-lens 考試重點
- 依正確順序排列 ML 管線的階段，並說明每個階段產出什麼。
- 指出支援特定階段的 AWS 服務（Ground Truth、Feature Store、Data Wrangler、Model Registry、Model Monitor、Pipelines）。
- 描述模型來源：開放原始碼的預先訓練模型、微調模型與自訂訓練。
- 比較在正式環境中使用模型時，代管式 API 服務與自行代管 API 的差異。
- 辨識 Amazon Bedrock、SageMaker AI、Amazon Quick 與 Kiro 各自的定位。
:::

## 總結

- ML 生命週期從業務目標出發，經過資料、特徵、訓練、評估與部署到監控，並回到起點形成循環。
- SageMaker AI 涵蓋大多數階段：Ground Truth、Feature Store、訓練、Model Registry、端點、Model Monitor 與 Pipelines。
- 模型來自預先訓練的來源、微調或自訂訓練。
- 代管式 API 省去基礎設施的工作；自行代管的端點提供更多掌控，但需要更多投入。
- 為每個階段指定負責人，模型才能持續獲得維護。
