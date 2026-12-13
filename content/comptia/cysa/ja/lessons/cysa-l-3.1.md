---
id: cysa-l-3.1
exam: cysa
lang: ja
title: '攻撃手法のフレームワーク: Kill Chain、Diamond Model、MITRE ATT&CK'
summary: Cyber Kill Chain、Diamond Model of Intrusion Analysis、MITRE ATT&CKが攻撃をどう記述し、どう異なるか、調査、検知、報告を体系化するためにアナリストがどう使うかを学びます。
---

## シナリオ

地域の保険会社でSOCがインシデントをクローズしました。フィッシングメールから悪意あるマクロが実行され、エンコードされたPowerShellコマンドがローダーをダウンロードし、社内ファイルサーバーのスキャンを開始した後、EDRがノートPCを隔離しました。CISOからアナリストチームへ2つの依頼があります。取締役会に「攻撃がどのように進んだか」を明確に説明すること、そして防御がもっと早く阻止できた場所を列挙することです。共通フレームワークを使うと、アラートの集まりを、経営陣とエンジニアの両方が行動に移せる説明へ変えられます。

## 知っておくべきこと

### フレームワークが重要な理由

攻撃フレームワークはアナリストに共通言語を提供します。次のことに役立ちます。

- **調査を体系化する:** 確認中のアラートの前後に何が起きたか。
- **ギャップを見つける:** どの段階に検知や予防がなかったか。
- **コミュニケーション:** 経営陣、他のチーム、パートナーにインシデントを一貫して説明する。
- **検知とテストを計画する:** ルール、ハンティング、演習を既知の攻撃者行動に対応付ける。

### Cyber Kill Chain

Lockheed Martinの**Cyber Kill Chain**は侵入を7段階で説明します。

1. **Reconnaissance:** 従業員、メール形式、公開サービスなど、標的を調べる。
2. **Weaponization:** マクロ付きの悪意ある文書など、ペイロードを作る。
3. **Delivery:** メール、Web、USBなどで送る。
4. **Exploitation:** 欠陥やユーザー操作を悪用してペイロードを実行する。
5. **Installation:** マルウェアが永続化する。
6. **Command and control（C2）:** 攻撃者がシステムを制御する通信経路を確立する。
7. **Actions on objectives:** データ窃取、暗号化、妨害などを行う。

重要な考え方は、**どの段階でも断てば連鎖が止まる**ことで、早い段階ほど防御コストが低くなります。限界もあります。直線的で、境界を越えるマルウェア侵入に重点を置き、最初の侵入後に内部ネットワークで起こる行動の詳細は少なめです。

### Diamond Model of Intrusion Analysis

**Diamond Model**は各侵入イベントを、ひし形状につながる4つの中核要素で記述します。

- **Adversary:** 背後にいる攻撃者。
- **Capability:** 使用されたツールや技法（マルウェア、エクスプロイト）。
- **Infrastructure:** 配信と制御に使うもの（ドメイン、IP、メールアカウント）。
- **Victim:** 標的（組織、人、システム）。

追加のメタ要素には、タイムスタンプ、段階、結果、方向、方法、リソースがあります。アナリストは**ピボット**して頂点間をたどります。悪意あるドメイン（インフラ）から、そこへ接続した他の被害者を見つけたり、同じサーバーを使う他のマルウェア（能力）を特定したりします。Diamond Modelは脅威インテリジェンスや、関連イベントを活動の流れに結び付ける場合に適しています。

### MITRE ATT&CK

**MITRE ATT&CK**は実環境の観測に基づく、攻撃者の行動に関する公開ナレッジベースです。次のように整理されています。

- **戦術:** Initial Access、Execution、Persistence、Privilege Escalation、Defense Evasion、Credential Access、Discovery、Lateral Movement、Collection、Command and Control、Exfiltration、Impactなど、攻撃者の目標です。
- **技法とサブ技法:** 目標の達成方法です。各項目にIDがあり、例として**T1566 Phishing**、**T1059.001 PowerShell**があります。
- **手順:** グループやソフトウェアが技法をどう使ったかを示す具体例です。
- データには**groups**、**software**、**mitigations**、**detections**も含まれます。

Enterprise（Windows、macOS、Linux、クラウド、ネットワーク、コンテナ）、Mobile、ICS向けのマトリックスがあります。ATT&CKはKill Chainより詳細で、侵入後の行動もよく扱います。

### 比較

| フレームワーク | 構造 | 長所 | 主な用途 |
|---|---|---|---|
| Cyber Kill Chain | 直線的な7段階 | シンプルで、早期の阻止点を示す | 経営陣への説明、防御計画 |
| Diamond Model | イベントごとの4頂点 | ピボットとイベントの関連付け | 脅威インテリジェンス、帰属分析、キャンペーン追跡 |
| MITRE ATT&CK | 戦術、技法、手順 | 詳細、共通ID、検知範囲の対応付け | 検知エンジニアリング、ハンティング、レッド／パープルチーム、ギャップ分析 |

### テストの方法論

組織はテスト用に公開された方法論も使います。**OSSTMM**（Open Source Security Testing Methodology Manual）は運用セキュリティテスト向けで、**OWASP**のテストガイドはWebアプリケーション向けです。レッドチームやパープルチームはATT&CK技法に沿って演習を計画し、結果を検知へ直接対応付けることがあります。

### フレームワークと脅威インテリジェンスの連携

脅威レポートでは、キャンペーンごとにATT&CK技法IDを示すことが増えています。自社のカバレッジマップと比べ、まだ検知できない技法をハンティングできます。

## 実務での動作

保険会社のインシデントを両方の見方に対応付けます。

```text
Kill Chain stage        ATT&CK tactic / technique                     Evidence
Delivery                Initial Access / T1566.001 Spearphishing Attachment   Email gateway log
Exploitation            Execution / T1204.002 Malicious File                  User opened .docm
Installation            Execution / T1059.001 PowerShell (encoded command)    EDR process tree
C2                      Command and Control / T1071.001 Web Protocols         Proxy log to new domain
Actions (start)         Discovery / T1135 Network Share Discovery             SMB scanning in EDR
```

ここからチームはギャップを特定します。

- **Delivery:** ゲートウェイがインターネットからのマクロ有効文書を許可しました。対応: ブロックするかサンドボックスで実行します。
- **Execution:** OfficeからエンコードされたコマンドでPowerShellが実行されました。対応: Officeの子プロセスをブロックするAttack Surface ReductionルールとPowerShellログを有効にします。
- **C2:** ドメインは登録から2日でした。対応: プロキシで新規登録ドメインをブロックします。
- **Detection:** 共有探索は検知されましたが遅れていました。対応: 通常と異なるSMB列挙をより早くアラートにします。

同じイベントをDiamond Modelで見ると、C2ドメイン（インフラ）がISACフィードにある他の2顧客の報告とつながり、保険業界を狙うキャンペーンの可能性が示されます。

### ATT&CKによるカバレッジの利用

チームは**カバレッジマップ**を作ることがあります。脅威プロファイルに最も関連する技法を一覧にし、予防、検知、どちらもなし、を記録します。その結果を次四半期の検知作業やパープルチーム演習の範囲に使います。現実的に考えてください。すべての技法を網羅することは不可能です。自社の攻撃者が使う可能性が高い技法に集中します。

インシデント報告に対応付けを記録すると、将来のアナリストは技法IDで過去のインシデントを検索し、どの制御が失敗または成功したかを確認できます。

対応付けは毎年見直します。

## よくある落とし穴

- **Kill Chainを完全なモデルとみなす。** 内部脅威や侵入後の活動を十分に扱いません。
- **証拠なしにアラートをATT&CKへ対応付ける。** 根拠のない確信につながります。
- **ATT&CKの100%カバレッジを追う。** 脅威との関連に基づいて優先順位を付けます。
- **報告書だけにフレームワークを使う。** 検知とテストの計画にも価値があります。
- **Diamond Modelのピボットを無視する。** 関連する活動を見逃します。

## 試験のポイント

- Cyber Kill Chainの段階と、どこで防御が攻撃を断てるかを説明します。
- Diamond Modelの頂点と、アナリストがどう行き来するかを説明します。
- MITRE ATT&CKの戦術と技法IDで行動を記述します。
- 作業に適したフレームワークを選び、OSSTMMとOWASPのテストガイドを認識します。

## まとめ

- Kill Chainは7段階と、早期に攻撃を止める機会を示します。
- Diamond Modelは攻撃者、能力、インフラ、被害者を結び付けます。
- ATT&CKは共通IDを持つ詳細な戦術と技法を提供します。
- インシデントをフレームワークに対応付けて制御のギャップを見つけます。
- カバレッジマップで検知と演習を計画します。
