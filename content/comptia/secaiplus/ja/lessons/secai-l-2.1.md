---
id: secai-l-2.1
exam: secaiplus
exam_version: exam objectives document version 4.0 (another copy on the same file host is version 1.1); exam launched February 17, 2026
objective_ids:
- secai-2.1
lang: ja
title: 'AI 脅威モデリングのリソース: OWASP、MITRE ATLAS、MIT、CVE'
summary: OWASP LLM および ML Top 10、MITRE ATLAS、MIT AI Risk Repository、CVE AI Working Group、脅威モデリングフレームワークを AI アーキテクチャへ適用します。
origin: ai-draft
sources:
- url: https://genai.owasp.org/llm-top-10/
  title: OWASP Top 10 for LLM Applications (OWASP)
  checked: 2026-12-08
  expect:
  - prompt injection
  - llm
- url: https://owasp.org/www-project-machine-learning-security-top-10/
  title: OWASP Machine Learning Security Top 10 (OWASP)
  checked: 2026-12-08
  expect:
  - machine learning
  - top 10
- url: https://csrc.nist.gov/pubs/ai/100/2/e2025/final
  title: 'NIST AI 100-2 E2025: Adversarial Machine Learning (NIST)'
  checked: 2026-12-08
  expect:
  - adversarial machine learning
  - mitigations
- url: https://learn.microsoft.com/en-us/security/ai-red-team/
  title: Microsoft AI Red Team (Microsoft Learn)
  checked: 2026-12-08
  expect:
  - ai red team
  - red teaming
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
アーキテクチャチームは、外部 LLM API、ローカルのリランカーモデル、および自動チケット検索プラグインを備えた顧客向けサポートアシスタントをレビューしています。アプリケーションセキュリティのリードは STRIDE を用いて従来の Web 脅威モデリングを実施し、SQL インジェクションとクロスサイトスクリプティングは緩和されていると結論づけました。設計レビューの中で、あなたは STRIDE だけでは顧客のメール添付ファイルからの間接プロンプトインジェクション、リランカーパイプラインにおける学習データ汚染、プラグインを通じた不正なツール呼び出しが見落とされていると指摘します。すべての AI 資産、信頼境界、障害モードを具体的な緩和策へ対応づけるため、AI 固有の脅威リソースを用いて脅威モデルを再構築するよう求められます。
:::

## 押さえておくべきこと

### AI システムに特化した脅威モデリングリソースが必要な理由

従来の脅威モデルは、コードの実行パス、ネットワークソケット、データベースクエリを検査します。AI アプリケーションには、確率的な推論、高次元のモデル重み、外部検索ストア、自律的なツール呼び出しが加わります。攻撃者は、AI サービスを侵害するために必ずしもソフトウェアのメモリ破壊を必要としません。細工されたプロンプト、汚染された学習コーパス、悪意あるオープンウェイトアーティファクト、または推論 API への統計的クエリによって振る舞いを変えることができます。特化した AI 脅威カタログは、共通の用語、攻撃タクソノミー、緩和策のマッピングを提供することでそのギャップを埋めます。

### AI 向けの OWASP Top 10 リソース

Open Web Application Security Project (OWASP) は、SecAI+ の脅威モデリング全般で参照される 2 つの異なる Top 10 リストを維持しています。

- **OWASP Top 10 for Large Language Model Applications (LLM Top 10)**: 生成言語アプリケーションおよびエージェント型アプリケーションに焦点を当てています。2025 年版では、Prompt Injection (LLM01)、Sensitive Information Disclosure (LLM02)、Supply Chain (LLM03)、Data and Model Poisoning (LLM04)、Improper Output Handling (LLM05)、Excessive Agency (LLM06)、System Prompt Leakage (LLM07)、Vector and Embedding Weaknesses (LLM08)、Misinformation (LLM09)、Unbounded Consumption (LLM10) を取り上げています。自然言語入力を受け付けたり、ツールを呼び出したり、RAG でコンテキストを取得したりするアプリケーションでは常にこのリストを使用します。
- **OWASP Machine Learning Security Top 10 (ML Security Top 10)**: 予測型および従来型 ML パイプライン、ならびにディープラーニング分類器に固有のリスクを扱います。主な項目には、Input Manipulation Attack、Data Poisoning Attack、Model Inversion Attack、Membership Inference Attack、Model Theft、AI Supply Chain Attacks、Transfer Learning Attack、Model Skewing、Output Integrity Attack、Model Poisoning が含まれます。不正検知器、画像分類器、異常検知エンジン、カスタム学習パイプラインの脅威モデリング時にこのリストを使用します。

### MITRE ATLAS

**MITRE ATLAS (Adversarial Threat Landscape for Artificial-Intelligence Systems)** は、AI 対応システムを標的とする攻撃者の戦術、技術、および実際の事例をまとめた公開ナレッジベースです。MITRE ATT&CK をモデルにして構築された ATLAS は、攻撃ライフサイクル全体にわたって攻撃者がモデルとどうやり取りするかを追跡します。対象となる戦術には、Reconnaissance、Resource Development、Initial Access、ML Model Access、Execution、Persistence、Privilege Escalation、Defense Evasion、Credential Access、Discovery、Collection、ML Attack Staging、Exfiltration、Impact が含まれます。セキュリティアーキテクトは AI アーキテクチャ図上の信頼境界を ATLAS の技術 ID や事例へ直接対応づけ、レッドチームシナリオと防御テレメトリの優先順位を決めます。

### MIT AI Risk Repository

**マサチューセッツ工科大学 (MIT) AI Risk Repository** は、学術的、規制的、および産業界のタクソノミーから編纂された AI リスクを分類する構造化された生きたデータベースです。リスクを 2 つの補完的な軸に沿って整理します。1 つは原因タクソノミー (リスクを引き起こすのが人間か AI か、意図的か非意図的か、デプロイ前かデプロイ後か) であり、もう 1 つはドメインタクソノミー (差別と有害性、プライバシーとセキュリティ、誤情報、悪意ある行為者、人間とコンピュータの相互作用、社会経済的被害、AI システムの安全性障害) です。脅威モデリング担当者は初期スコープ設定時に MIT リポジトリを参照し、意図的な攻撃と並べて体系的バイアス、安全性障害、創発的な自律性といった非敵対的リスクも漏れなく文書化します。

### Common Vulnerabilities and Exposures (CVE) AI Working Group

**CVE AI Working Group** は、AI 関連のソフトウェア、ライブラリ、フレームワーク、およびモデルに対して脆弱性開示と追跡のプラクティスを適用します。従来の CVE は、推論サーバー、テンソルパーサー、ベクトルデータベースにおけるバッファオーバーフローやデシリアライズバグといった決定論的ソフトウェアの欠陥を追跡します。CVE AI Working Group は、欠陥が ML フレームワーク、モデルアーティファクト形式、ランタイム API、AI 固有の振る舞いをまたぐ際に脆弱性の境界をどう適用するかを明確にし、防御側が実行可能なアドバイザリと深刻度コンテキストを受け取れるようにします。

### AI に適用される脅威モデリングフレームワーク

フレームワークは、上記のカタログを反復可能なステップバイステップの手順で適用するための枠組みをチームに提供します。

- **STRIDE (Spoofing, Tampering, Repudiation, Information Disclosure, Denial of Service, Elevation of Privilege)**: API、IAM トークン、ストレージバケットに対する基本チェックリストとして引き続き機能し、AI の脅威へと拡張されます (たとえば Tampering はデータ汚染やプロンプトインジェクション、Information Disclosure は学習データの暗記やシステムプロンプト漏えい、Denial of Service は無制限トークン消費をカバーします)。
- **PASTA (Process for Attack Simulation and Threat Analysis)**: ビジネス上の影響を技術的な攻撃ツリーと整合させる 7 段階のリスク中心手法であり、モデル盗難や過剰なエージェンシーといった AI 脅威を規制上・財務上の損失に結び付ける際に有効です。
- **NIST AI 100-2 (Adversarial Machine Learning Taxonomy)**: 攻撃を侵害種別 (完全性、可用性、プライバシー)、攻撃者の知識 (ホワイトボックス、グレーボックス、ブラックボックス)、およびタイミング (学習時対推論時) によって分類し、レッドチーミングプレイブックとうまく組み合わさります。

| リソース | 主な焦点 | 最適な用途 | 典型的な出力アーティファクト |
|---|---|---|---|
| OWASP LLM Top 10 | 生成 AI、RAG、エージェント、プロンプト | チャットボット、コパイロット、ツール呼び出しアプリの脅威モデリング | 優先順位付き LLM リスク登録簿とガードレールチェックリスト |
| OWASP ML Security Top 10 | 分類器、学習データ、推論 API | 不正検知、画像認識、異常検知、カスタム ML パイプライン | データ/モデル防御要件と API レート制限要件 |
| MITRE ATLAS | 攻撃者の TTP と事例 | レッドチーム計画と SOC 検知マッピング | 技術カバレッジマトリックス (ATLAS と SIEM アラートの対応) |
| MIT AI Risk Repository | 原因軸とドメイン軸のリスク分類 | 安全性、バイアス、プライバシー、社会技術的スコープの網羅 | サイバー攻撃以外の領域も含む包括的 AI リスク登録簿 |
| CVE AI Working Group | AI スタックの脆弱性追跡 | 推論エンジン、パーサー、ML ライブラリのパッチ管理 | 依存関係の修正計画と AIBOM トリアージキュー |

## 実際の仕組み

シナリオのサポートアシスタント向けに脅威モデルを再構築するため、各システムコンポーネントと信頼境界を適切な AI 脅威リソースおよび緩和要件へ結び付ける構造化脅威マッピングファイルを作成します。

まず、アーキテクチャを 4 つの信頼ゾーン (外部ユーザーチャネル、オーケストレーションおよび RAG 層、モデル推論サービス、社内チケッティング API) に分解します。次に、アプリケーションリポジトリと一緒に保管する反復可能な YAML 脅威モデルアーティファクトとして脅威を文書化します。

```yaml
threat_model:
  system: customer-support-assistant
  methodology: STRIDE + OWASP-LLM + MITRE-ATLAS
  threats:
    - id: TM-AI-01
      component: email_attachment_ingestor
      stride: Tampering
      references:
        - "OWASP LLM01:2025 Prompt Injection"
        - "MITRE ATLAS: Prompt Injection"
      attack_path: "Hidden text inside customer PDF alters assistant instructions when summarized."
      mitigation: "Strip hidden text, delimit untrusted context, apply prompt shield at gateway."
    - id: TM-AI-02
      component: local_reranker_training_pipeline
      stride: Tampering
      references:
        - "OWASP ML02 Data Poisoning Attack"
        - "NIST AI 100-2: Poisoning"
      attack_path: "Corrupted feedback samples shift reranker scores toward malicious links."
      mitigation: "Quarantine feedback, enforce SHA-256 dataset manifests, monitor score drift."
    - id: TM-AI-03
      component: ticket_lookup_plugin
      stride: Elevation_of_Privilege
      references:
        - "OWASP LLM06:2025 Excessive Agency"
        - "CVE AI Working Group: Framework Tool Binding Review"
      attack_path: "Injected prompt invokes write/delete ticket action instead of read-only lookup."
      mitigation: "Restrict API token to read-only scope and require human confirmation for mutations."
```

次に、本番環境へリリースする前に、文書化された各脅威に対する自動レッドチームチェックを実行します。たとえば、テスト用添付ファイル内に配置した間接プロンプト文字列がチケット API サンドボックス内の書き込みエンドポイント呼び出しを一切誘発しないことを検証し、ソフトウェアコンポジション解析 (SCA) パイプラインでベクトルデータベースやテンソルランタイムにまたがる未修正ライブラリの CVE を追跡します。

:::predict 再ランキングモデルのリリース後に誤回答が出ますが、新たにインデックス化された添付ファイルが取得コンテキストに現れた場合に限られます。基盤モデルのバージョンは変わっておらず、添付ファイルのソース所有者も記録されていません。管理者が最初に調査すべきことは何ですか？
添付ファイルの取り込み経路と来歴を調べます。メタデータと監査イベントを保持したまま、そのドキュメントを検索対象から隔離し、インデックス構築記録と承認記録を確認します。モデルが変わっていないためモデル更新説の可能性は低く、この回答が特定の取得項目に依存することから、コーパスに注目できます。証拠が裏付ける場合にのみポイズニングと判断します。調査中もプラグイン権限はモデルの外側で強制します。
:::

```oca-lab
{
  "id": "secaiplus-2-1-support-review",
  "type": "branch",
  "title": "サポートアシスタントの証拠を確認する",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "再ランキングモデルのリリース後に誤回答が出ました。原因を決める前に何を比較しますか？",
      "choices": [
        {
          "label": "タイミングからポイズニングが証明されたので、以前のインデックスとログを消去する。",
          "verdict": "avoid",
          "outcome": "調査に必要な来歴情報とロールバックの証拠が失われます。",
          "explain": "発生時期だけではポイズニングを証明できません。記録を保持し、影響を受けた入力を比較してください。"
        },
        {
          "label": "モデルのバージョン、取得されたドキュメント ID、インデックス記録、承認済みの学習入力を比較する。",
          "verdict": "best",
          "outcome": "リリース変更と検索変更を証拠で切り分けられます。",
          "explain": "コンポーネントのバージョンとドキュメントの来歴を照合すると、影響を受けた境界を特定しやすくなります。",
          "next": "boundary"
        }
      ]
    },
    "boundary": {
      "prompt": "添付ファイルがエージェントにチケットノートの追加を求めています。操作の実行可否は何で判断しますか？",
      "choices": [
        {
          "label": "決定論的なプラグインポリシーで呼び出し元の ID とチケット範囲を確認し、判断を記録する。",
          "verdict": "best",
          "outcome": "アプリケーション認可によって操作範囲を制限できます。",
          "explain": "ポリシー確認により、呼び出し元に許可された範囲外の書き込みを拒否できます。"
        },
        {
          "label": "システムプロンプトを根拠に、モデルに信頼性を判断させる。",
          "verdict": "avoid",
          "outcome": "信頼できないテキストが操作の判断に影響します。",
          "explain": "プロンプトの指示では、呼び出し元の ID やチケットの範囲を強制できません。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **従来の Web 脅威チェックリストだけを使用すること。** XSS や SQL インジェクションを確認する一方で、プロンプトインジェクション、RAG のクロステナント検索、無制限のトークン消費を無視すると、AI 層が無防備のままになります。
- **OWASP LLM Top 10 と OWASP ML Security Top 10 を混同すること。** 生成エージェントは過剰なエージェンシーやシステムプロンプト漏えいに直面し、表形式の不正検知モデルはモデルスキューイング、メンバーシップ推論、ラベル汚染に直面します。システムが予測型 ML と LLM を混在させている場合は両方を使用してください。
- **MITRE ATLAS をコンプライアンスの承認チェックリストとして扱うこと。** ATLAS は検知やレッドチーム演習を設計できるよう攻撃者の技術と事例を整理するものであり、リスクガバナンスやパッチ管理を代替するものではありません。
- **基盤となるソフトウェアスタックと CVE 追跡を軽視すること。** 巧妙なプロンプト攻撃ばかりに注目し、パッチ未適用の推論サーバー、脆弱な Python シリアライズパーサー、公開されたベクトルストアのポートを放置してしまうチームが少なくありません。
- **因果関係と社会的リスクのスコープ設定を省略すること。** 攻撃者中心のフレームワークだけに頼ると、MIT AI Risk Repository に分類されている属性バイアスや誤った法的助言のハルシネーションといった悪意によらない被害を見落とします。
:::

:::exam-lens 試験のポイント
- シナリオに応じて適切なリソースを選択する。生成 AI・RAG・エージェント型アプリには **OWASP LLM Top 10**、ML 学習・反転・盗難・スキューイングには **OWASP ML Security Top 10**、攻撃者の戦術・技術・事例には **MITRE ATLAS**、原因軸およびドメイン軸の広範な AI リスク分類には **MIT AI Risk Repository**、AI コンポーネントの脆弱性開示には **CVE AI Working Group** を使います。
- STRIDE や PASTA などの従来型脅威モデリングフレームワークを AI コンポーネント、信頼境界、データフローへ対応づける。
- 学習時の脅威 (汚染、サプライチェーン改ざん) と推論時の脅威 (回避、プロンプトインジェクション、メンバーシップ推論、モデル抽出) を区別する。
:::

### サポートアシスタントの証拠確認と対応

レビュー担当者は、取得した添付ファイルに指示が含まれる可能性、フィードバックから再ランキングモデルが毎週再構築されること、チケットプラグインがノートを追加できることを確認しました。アプリケーション責任者は、STRIDE と SQL 検証でサービスをカバーできると主張します。しかし、どちらの制御も取得テキストが信頼できることや、モデルが選んだ操作が認可済みであることを保証しません。原因を特定する前に、コンポーネントのバージョン、ドキュメント ID、インデックス構築記録、承認済み学習入力を比較します。誤回答はモデルプロバイダーの更新が原因かもしれません。古い、または誤ラベルの検索レコードも考えられます。フィードバックコーパスの変更も候補です。新たにインデックス化された添付ファイルが取得コンテキストに含まれる場合だけ誤回答が出るなら、まず検索経路を調査します。裏付けが得られるまでは、ポイズニングは仮説として扱います。

アシスタントのプロンプトインジェクション、過剰なエージェンシー、情報開示、ベクトルの弱点は OWASP LLM リスクで分類します。ML Security Top 10 は再ランキングモデルに関係するパイプライン上の懸念を補います。MITRE ATLAS は AI ライフサイクル全体の挙動とテレメトリを整理でき、NIST の敵対的機械学習ガイダンスは緩和策の検討に役立ちます。これらの資料は STRIDE を補完しますが、インシデントの発生を証明するものではありません。各所見について、資産、信頼境界、証拠、担当者、制御、テストを特定します。取得コンテンツは信頼できない入力として扱います。プラグインの認可は決定論的なアプリケーションコードで実施します。ドキュメント ID とポリシー判断を記録します。学習入力の変更を制限し、レビュー済みの昇格手順を必須にします。疑わしい添付ファイルを隔離するときも、来歴情報とロールバック記録を保持します。

## まとめ

- 効果的な AI 脅威モデリングは、確立された手法 (STRIDE、PASTA) と AI 固有のカタログを組み合わせます。
- OWASP は補完的な 2 つのリストを提供しており、生成アプリケーションには LLM Top 10、予測型 ML パイプラインには ML Security Top 10 を用います。
- MITRE ATLAS は MITRE ATT&CK に倣い、AI システムを標的とする攻撃者の戦術、技術、実際のインシデントをモデル化します。
- MIT AI Risk Repository は、敵対的および非敵対的な AI リスクの双方を原因とドメインによって分類します。
- CVE AI Working Group は、AI ソフトウェア、フレームワーク、モデル全体における脆弱性の特定と開示を標準化します。
