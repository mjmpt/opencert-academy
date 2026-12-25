---
id: pmp-l-prc-8b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-8]
lang: zh-hant
title: "規劃與管理時程：分析與控制"
summary: "執行時程管理計畫、透過網路邏輯分析差異，並穩妥地復原要徑進度。"
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["People 33%", "Process 41%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "New PMP exam (PMI)"
    checked: 2026-12-11
    expect: ["July 2026"]
  - url: https://www.pmi.org/learning/library/schedule-101-basic-best-practices-6701
    title: "Scheduling 101 (PMI)"
    checked: 2026-12-24
    expect: ["longest path through the project", "critical path"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 專案情境
第 30 週狀態截點結束時，碼頭升級團隊檢視兩條路徑延誤。起重機製造預計於第 30 週完工，接著海運需時六週；岸壁加固與就緒是平行前置作業，原定同樣於第 36 週完工，最新預測卻延誤兩週至第 38 週。架設作業唯有在海運與岸壁就緒兩者均完成後方可啟動，需時六週，緊接著進行兩週調試驗收。疏浚與泊位工程構成另一條獨立的 42 週路徑，移交延誤三個工作天。經核准的外部驗收關卡為第 48 週。此簡化模型採用每週五個工作天、完成到開始（FS）關係、無前置或滯後量，且不做資源撫平。專案經理必須清楚區分網路路徑浮時與關卡餘裕（gate margin）。
:::

## 分析差異與控制時程

### 要徑分析找出延誤真正產生衝擊的位置

**要徑分析找出延誤真正產生衝擊的位置**：時程差異分析始於網路邏輯，而不是看誰抱怨最大聲。前後邏輯明確如下：起重機製造於第 30 週結束，海運接續至第 36 週；岸壁加固與就緒為平行前置作業，基準完工為第 36 週、目前預測則為第 38 週。架設須等待兩項前置作業均完成，因此改於第 38 週開工、第 44 週完工（相較基準第 42 週），調試驗收則於第 46 週完工（相較基準第 44 週）。核准的基準路徑原為 `30 + 6 + 6 + 2 = 44 週`。如今延誤的岸壁就緒分支主導了第 46 週的預測完工日；海運分支相對於岸壁就緒擁有兩週（即 10 個工作天）的網路相對浮時。現行預測仍比第 48 週外部關卡早兩週（10 個工作天關卡餘裕）。既有滑落已消耗原本 20 個工作天餘裕的一半，但尚未移動外部關卡；若再額外延誤 10 個工作天將耗盡剩餘餘裕使預測完工貼齊關卡，若無復原或核准變更，任何進一步延誤都會突破關卡。疏浚工程的 3 天延誤位於另一條路徑上，只要其浮時維持正值便不會改變這條主導預測。

檢視分析品質時，應確認延誤影響是否逐條路徑沿著網路邏輯計算得出。

### 浮時是有意識使用的共享資產

**浮時是有意識使用的共享資產**：浮時必須對照具名參照點呈報。針對起重機與岸壁路徑，第 46 週預測比第 48 週關卡提早 10 個工作天；海運分支於第 36 週完工，比第 38 週的岸壁就緒早兩週，因此具備 10 個工作天的網路相對浮時。這兩個數字彼此獨立：一個是距離關卡前的空間，另一個是後續作業開工前的空間。至於泊位路徑，第 42 週基準完工加上 3 個工作天延誤得出第 42.6 週預測，距離第 48 週關卡尚餘 27 個工作天，相對於第 46 週主導完工日則有 17 個工作天。此次延誤同時消耗了兩項泊位浮時各 3 個工作天。每週更新這兩項比較，能揭露哪條路徑何時將轉為主導路徑，以及關卡是否依然可達成。浮時是這套網路及其明定限制計算出的屬性，而非每個團隊都能各自花用的私房預備金。

檢視浮時管理時，應確認是否依各路徑追蹤消耗量並商定警戒門檻。

### 復原方案須對照關卡計算成本代價

**復原方案須對照關卡計算成本代價**：搶救受威脅的關卡意味著在重新排序、投入額外資源、範圍分期與接受日期移動之間做出選擇，且每一項都須標明成本、風險與品質後果。既然目前預測是第 46 週，經理絕不應將第 48 週關卡描述為已經延誤。復原方案須呈現能否保住部分或全部剩餘的 10 個工作天。團隊可評估岸壁就緒改採兩班制施工、不違反開工邏輯的事前工程與檢驗準備，或在驗收標準允許時採用分階段調試驗收。每個方案都需要經過資源查核、額外成本估算、品質與安全影響評估以及清晰的完工預測。快速跟進（fast tracking）不能違反「兩項必要前置皆完成才可架設」的硬邏輯；未計入岸壁混凝土養護品質風險便對要徑趕工（crashing），只會以新形式重演原本錯誤。已估價方案讓港務營運得以在金錢、分期干擾與日期移動之間有意識地抉擇。

檢視復原方案時，應確認在請求裁決前是否皆已說明關卡影響、成本與品質風險。

### 執行管理計畫讓差異每週保持可見

**執行管理計畫讓差異每週保持可見**：依據管理計畫執行時程意味著以實際開工與完工日期進行每週更新、重算網圖，並對照基準門檻呈報差異。兩週的岸壁就緒預測差異已突破時程管理計畫中五個工作天的升級門檻。在第 30 週，團隊記錄第 38 週的完工預測、查核海運與資源假設，並針對剩餘的 10 個工作天關卡餘裕向上升級。每週重算也能揪出邏輯異動：即使某項前置作業不按順序提早完工，未經資源查核前也不應自動把後續任務往前拉。這份紀律使時程維持為預測儀器而非報表儀式，且任何復原決策僅能透過變更控制更新基準，藉以完整保留供經驗教訓學習的原始差異紀錄。

檢視執行品質時，應看每週重算是否在突破門檻後一個週期內推動復原決策。

## 安全運用趕工（Crashing）與快速跟進（Fast Tracking）

在第 30 週分析碼頭時程差異，並為調試驗收關卡準備已估價的復原方案。

1. 依據實績重算網路並計算各路徑長度，識別當前要徑。
2. 將岸壁延誤與疏浚延誤歸入各自路徑，並分別陳述對關卡的影響。
3. 追蹤每條路徑的浮時消耗，並將近要徑標記為觀察狀態。
4. 替復原方案估價：夜間施工、平行事前準備、分階段驗收、調整日期。
5. 向港務營運端呈報各方案，載明成本、風險、品質與浮時後果。
6. 記錄選定的復原方案、每週更新預測，並完整保留原始基準差異紀錄。

```text
critical path check (worked extract)
status date: end of week 30; approved commissioning gate: week 48
calendar: 5 working days/week; finish-to-start links; no leads/lags; no resource leveling
crane manufacture: finish week 30; shipment: 6 weeks, finish week 36
quay reinforcement/readiness: baseline finish week 36; current forecast week 38, 2 weeks late
erection waits for shipment and quay readiness; 6 weeks from week 38 to week 44
commissioning: 2 weeks; current controlling finish week 46
baseline controlling path: 30 + max(6 shipment, 6 quay readiness) + 6 erection + 2 commissioning = 44 weeks
baseline gate margin: 48 - 44 = 4 weeks = 20 working days
current gate margin: 48 - 46 = 2 weeks = 10 working days; existing slip consumed 10 of 20 days
additional 10 working days reaches week 48; any more delay breaches gate absent recovery/change
shipment branch relative float: week 38 - week 36 = 2 weeks = 10 working days
berth path: baseline week 42 + 3 working days = week 42.6 forecast
berth gate float: 48 - 42.6 = 5.4 weeks = 27 working days
berth relative float: 46 - 42.6 = 3.4 weeks = 17 working days
```

這組計算顯示岸壁延誤消耗了原本關卡餘裕的一半，同時維持第 48 週外部里程碑未受移動。海運與岸壁就緒屬平行前置作業，因此兩者現行完工預測之間的兩週落差，正是海運分支的網路相對浮時。泊位路徑距離關卡尚有 27 個工作天，相對於現行第 46 週主導完工日則有 17 個工作天。這些數值讓營運委員會得以檢驗接下來哪項延誤會躍升為主導瓶頸；任何復原提案在承諾前仍須經過資源與品質審查。

| 路徑 | 路徑長度 | 關卡影響 |
|---|---|---|
| 海運與岸壁就緒（平行） | 海運第 36 週，岸壁第 38 週 | 海運分支具 10 個工作天相對浮時 |
| 架設與調試驗收 | 第 38 週開工，第 46 週完工 | 距離第 48 週關卡尚餘 10 個工作天 |
| 泊位工程 | 基準第 42 週，目前預測第 42.6 週 | 相對浮時 17 天，距關卡 27 天 |
| 軟體增量 | 對齊整合事件 | 透過分期選項獲得保護 |

## 應避免的常見失誤

- **先處理最吵的延誤。** 會議焦點跟隨抱怨聲量，而非跟隨網路邏輯。
- **無聲消耗浮時。** 未受追蹤的消耗讓原本健康的路徑在毫無預警下變成要徑。
- **不估價就強行復原。** 未核算代價的趕工只是拿品質失敗交換時程風險。
- **每月才更新一次進度。** 過晚才發現突破門檻，便失去了低成本復原視窗。
- **靠重新基準化洗白差異。** 抹除原始日期只會摧毀問責機制與學習價值。

```oca-walkthrough
{
  "id": "pmp-l-prc-8b-schedule-control",
  "mode": "flow",
  "platform": "PMI Schedule Control",
  "title": "要徑監測與時程壓縮流程",
  "caption": "透過追蹤浮時、差異與受控壓縮方案保護里程碑。",
  "trademark": "Illustrative scenario simulation based on the PMP Examination Content Outline (July 2026 update). PMP and PMI are registered trademarks of Project Management Institute, Inc. OpenCert Academy is not affiliated with or endorsed by PMI.",
  "nodes": [
    {
      "id": "cp",
      "label": "要徑",
      "sub": "路徑與關卡浮時"
    },
    {
      "id": "var",
      "label": "時程差異",
      "sub": "實際對比基準"
    },
    {
      "id": "comp",
      "label": "壓縮方案",
      "sub": "趕工或快速跟進"
    },
    {
      "id": "upd",
      "label": "重訂基準與監測",
      "sub": "風險與成本查核"
    }
  ],
  "steps": [
    {
      "label": "1. 監測要徑",
      "note": "對照第 48 週關卡比較最長預測路徑；目前第 46 週完工仍保留 10 個工作天關卡餘裕。",
      "activeNodes": [
        "cp"
      ]
    },
    {
      "label": "2. 衡量差異",
      "note": "於第 30 週對照第 36 週基準記錄第 38 週的岸壁就緒預測，並重新計算各路徑日期。",
      "activeNodes": [
        "var"
      ]
    },
    {
      "label": "3. 評估壓縮方案",
      "note": "唯有在查核前置邏輯、資源可用性、成本與重工風險後，才評估趕工或快速跟進。",
      "activeNodes": [
        "comp"
      ]
    },
    {
      "label": "4. 更新與溝通",
      "note": "對照維持不變的第 48 週關卡，預測為第 46 週；若預測餘裕逼近零則立即升級。",
      "activeNodes": [
        "upd"
      ]
    }
  ]
}
```

:::predict 贊助者要求針對固定期限上線追回兩週進度。您正在考慮**快速跟進（fast tracking）**兩個原本循序的階段（讓資安審查與功能開發平行進行）。您必須最先點出哪項權衡？
相較於**趕工（crashing）**，**快速跟進**能避免立即增加額外人力成本，但會顯著提高**重工、缺陷與遺漏合規發現**的風險。動工前務必記錄風險上升程度並取得贊助者簽核同意。
:::

:::warning 僅針對要徑活動進行壓縮
對擁有充裕浮時的任務增加加班或投入額外資源，只會多花錢，卻無法將專案結束日期提前哪怕一天。
:::

### 誠實溝通復原選項

當要徑滑落威脅到承諾里程碑時，請向贊助者呈現具體復原方案，清楚比較額外成本（**趕工**）、增加的重工風險（**快速跟進**）、分階段範圍發布（**縮減範圍**），或修訂基準日期。透明的權衡對話能建立長久信任，並預防註定失敗的過勞趕工時程。

:::exam-lens 2026 年 7 月 ECO 考試重點
- 透過網路邏輯與計算出的路徑長度分析時程差異。
- 將浮時視為具備警戒門檻的共享資產，按路徑追蹤消耗。
- 對照關卡替復原方案估價，並載明成本與品質風險。
- 每週依實績更新並於變更控制下維持基準差異清晰可見。
:::

## 資料來源說明

PMI 的 [Scheduling 101](https://www.pmi.org/learning/library/schedule-101-basic-best-practices-6701) 說明了貫穿活動網路的最長路徑以及檢視低寬裕度路徑的必要性。本案例推演的工期與關卡均屬示範假設；承諾任何復原日期前，請先驗證核准時程中的真實行事曆、邏輯連結、限制條件與資源分派。
