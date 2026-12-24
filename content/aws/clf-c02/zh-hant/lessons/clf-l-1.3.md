---
id: clf-l-1.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.3]
lang: zh-hant
title: "規劃遷移：AWS CAF 與遷移策略"
summary: "遷往 AWS 的效益、AWS CAF 的六大視角、七種常見遷移策略，以及用於遷移伺服器、資料庫與大規模資料的服務。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/overview-aws-cloud-adoption-framework/welcome.html
    title: "An Overview of the AWS Cloud Adoption Framework (AWS whitepaper)"
    checked: 2026-11-24
    expect: ["AWS Cloud Adoption Framework (AWS CAF)"]
  - url: https://docs.aws.amazon.com/prescriptive-guidance/latest/large-migration-guide/migration-strategies.html
    title: "Migration strategies (AWS Prescriptive Guidance)"
    checked: 2026-11-24
    expect: ["Rehost", "Replatform", "Refactor", "Retire", "Retain", "Relocate", "Repurchase"]
  - url: https://docs.aws.amazon.com/mgn/latest/ug/what-is-application-migration-service.html
    title: "What is AWS Transform MGN? (AWS documentation)"
    checked: 2026-12-24
    expect: ["continuous block-level replication"]
  - url: https://docs.aws.amazon.com/prescriptive-guidance/latest/transitioning-from-vmware-to-the-aws-cloud/introduction.html
    title: "Transitioning from VMware to the AWS Cloud (AWS Prescriptive Guidance)"
    checked: 2026-12-24
    expect: ["no longer resold by AWS", "available through Broadcom"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 18 個月資料中心退租計畫
一家醫院集團必須在 18 個月租期屆滿前撤出一座擁有 220 台伺服器的老舊資料中心。現有資產包含 60 台 VMware 虛擬機器、92 台自研 Linux Java 應用伺服器、24 台自管 PostgreSQL 伺服器、舊版郵件與人資套裝軟體、6 套直連診所硬體的實驗系統，以及 18 台兩年無人登入的遺忘伺服器。要順利退租，需要透過 **AWS Cloud Adoption Framework (AWS CAF)** 達成組織對齊，依 **7 R 策略**分類各應用，並選用合適的 AWS 遷移服務。
:::

## AWS Cloud Adoption Framework (AWS CAF) 的六大視角

純技術遷移計畫常會在預算、培訓或風險簽核卡關。**AWS CAF** 透過四大階段（**Envision、Align、Launch、Scale**）與**六大視角**（三項**商業**能力與三項**技術**能力）組織雲端轉型：

| 分組 | CAF 視角 | 典型利害關係人 | 核心關注點 |
|---|---|---|---|
| **商業（Business）** | **Business** | CEO、CFO、產品負責人 | 確保雲端投資加速業務成果（營收、降低風險、ESG、營運效率） |
| **商業（Business）** | **People** | HR、團隊主管、員工 | 透過**培訓**、技能培養、新角色、文化與組織變革管理連結技術與業務 |
| **商業（Business）** | **Governance** | CIO、專案經理、風險主管 | 雲端財務管理、組合優先排序、效益追蹤及風險與合規控制 |
| **技術（Technical）** | **Platform** | 架構師、平台工程師 | 多帳戶 Landing Zone、網路、可重複模式、CI/CD 流水線 |
| **技術（Technical）** | **Security** | CISO、資安工程師 | 身分管理、威脅偵測、基礎設施與資料保護、事故回應 |
| **技術（Technical）** | **Operations** | 維運與 SRE 團隊 | 監視、可觀測性、事故管理、修補程式更新與韌性 |

## 七種遷移策略（7 R）

盤點資產後，依業務價值、期限與重構工作量將每個應用程式歸入七種策略之一：

| 策略 | 別稱與含義 | 工作量 | 醫院資產組合範例 |
|---|---|---|---|
| **Rehost** | *直接遷移（Lift and shift）*：將伺服器原樣遷至 EC2 | 低 / 快 | 租期屆滿前快速遷移 92 台自研 Linux Java 伺服器 |
| **Relocate** | *Hypervisor 層直接遷移*：不修改 VM 直接搬移 VMware 叢集至支援目標 | 應用變更極低 | 確認目標可用後評估是否完整遷移 60 台小型 VMware VM |
| **Replatform** | *微調遷移（Lift, tinker, and shift）*：不重寫核心程式碼而改用受管服務 | 中 | 將 24 台自管 PostgreSQL 資料庫遷至 **Amazon RDS** |
| **Refactor** | *重構（Re-architect）*：以無伺服器或容器重新設計為雲端原生架構 | 高 | 第 2 階段重構核心掛號 API |
| **Repurchase** | *替換採購（Drop and shop）*：以 SaaS 產品取代舊軟體 | 中 | 以 SaaS 取代舊版郵件與人資套裝 |
| **Retain** | *保留（Revisit）*：因硬體綁定或合規原因暫留地端 | 暫不遷移 | 6 套與診所設備實體連線的實驗系統 |
| **Retire** | 經負責人核准後除役閒置系統 | 無需遷移 | 確認相依性與保留要求後除役 18 台閒置報表伺服器 |

## 將 AWS 遷移服務對應至工作負載

- **AWS Transform MGN**（原 *AWS Application Migration Service*）：對實體機、虛擬機或雲端伺服器進行**持續區塊級複製**，用於低停機時間、可快速演練切換的 **Rehost** 遷移。
- **AWS Database Migration Service (AWS DMS)**：遷移關聯式或 NoSQL 資料庫（同質或異質），並在最終切換前維持來源資料庫上線。
- **AWS DataSync**：在地端 NFS/SMB 儲存與 **Amazon S3**、**Amazon EFS** 或 **Amazon FSx** 之間自動加速線上檔案傳輸。

```text
醫院 4 波次遷移順序：
- 第 1 波（Retire）：                核實 18 台候選伺服器的相依性、資料保留與核准後除役
- 第 2 波（Rehost + Relocate）：     以 AWS Transform MGN 遷移 92 台 Java 伺服器；確認目標可用後再評估 60 台 VMware VM
- 第 3 波（Replatform + Repurchase）：AWS DMS -> Amazon RDS 遷移 24 個 PostgreSQL 資料庫 + SaaS 取代郵件/人資
- 第 4 波（Refactor + Retain）：     退租後現代化改造掛號 API；保留 6 套硬體綁定實驗系統
```

## 以可衡量證據規劃可逆的首波切換

VMware 數量顯示這是 Relocate 候選項目，但團隊排程前必須先確認目標平台。AWS 已停止透過 AWS 管道銷售新的 VMware Cloud on AWS 訂閱與續約。針對現有受支援合約，請核查供應商條款、目標容量與網路連線；若 Relocate 路徑不可用，則改為評估個別 Rehost 或其他合適策略。

首波應用應夠小以便累積經驗，也夠具代表性以驗證流程。變更視窗前先記錄請求量、錯誤率、回應時間、資料庫延遲與最近成功備份作為基準，並建立涵蓋健康檢查、代表性讀取、測試寫入與下游整合的驗證清單。若未達驗收門檻，立即停止導入正式流量、留存日誌並依核准計畫回復。請留意一旦新舊兩端同時接受寫入，僅切換 DNS 恐導致資料分叉，因此必須事先明確定義暫停寫入與確認權威副本的方式。

切換完成後切勿立即關閉來源伺服器，應保留觀察期並完成一次復原演練後再除役舊容量。CAF 六大視角確保切換不僅是伺服器複製，而是組織整體就緒。

:::predict 先預測再查看：一位遷移負責人計畫將 60 台 VMware 叢集直接遷往 **VMware Cloud on AWS** 而不修改客體作業系統或應用程式，同時將自管 MySQL 伺服器遷往 **Amazon RDS** 而不改動程式碼。請準確寫出兩種 7 R 策略。
**1. Relocate**（在 hypervisor 層將整個 VMware 叢集遷往 VMware Cloud on AWS）。**2. Replatform**（進行針對性雲端最佳化，例如將自管資料庫遷至 Amazon RDS 而不重寫核心程式碼）。
:::

:::warning 遷移策略常見陷阱
- **混淆 Rehost 與 Relocate**：**Rehost** 將個別伺服器遷往 EC2（常透過 AWS Transform MGN）；**Relocate** 在基礎設施/hypervisor 層遷移 VMware 或容器平台（如 VMware Cloud on AWS）。
- **遺忘 People 視角**：技能培訓、新雲端角色與組織變革管理歸屬 **People** 視角（Business 分組）。
- **忽視 Retire 與 Retain**：關閉閒置伺服器可立即省錢，而保留硬體綁定系統同樣是合理且刻意的架構決策。
:::

:::exam-lens CLF-C02 第 1 域（clf-1.3）檢查點
- 區分**三項 CAF 商業視角**（**Business、People、Governance**）與**三項技術視角**（**Platform、Security、Operations**）。
- 將每個情境精準對應至全部 **7 R**：**Rehost**、**Relocate**、**Replatform**、**Refactor**、**Repurchase**、**Retain** 與 **Retire**。
- 對應遷移工具：**AWS Transform MGN**（持續區塊級複製遷移伺服器）、**AWS DMS**（最小停機遷移資料庫）與 **AWS DataSync**（向 S3/EFS/FSx 線上傳輸檔案）。
:::
