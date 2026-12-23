---

id: cdl-l-3.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-3.2]
lang: ja
title: "Google Cloud の AI を選ぶ: 戦略的な検討事項、事前学習済みAPI、Gemini、AI Hypercomputer"
summary: "AI のアプローチを選ぶ際に、速度、作業量、差別化、スキル、柔軟性をどう比較するか、どの事前学習済みAPIやモデルがユースケースに合うか、そして AI Hypercomputer が何を提供するかを説明します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/vertex-ai/docs/start/introduction-unified-platform
    title: "Introduction to machine learning on Gemini Enterprise Agent Platform (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["gemini enterprise agent platform"]
  - url: https://cloud.google.com/vision/docs/features-list
    title: "Cloud Vision API features (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["label", "text"]
  - url: https://cloud.google.com/translate/docs/overview
    title: "Cloud Translation overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["translation"]
  - url: https://cloud.google.com/speech-to-text/docs
    title: "Speech-to-Text documentation (Google Cloud)"
    checked: 2026-11-24
    expect: ["Speech-to-Text"]
  - url: https://cloud.google.com/tpu/docs/intro-to-tpu
    title: "Introduction to Cloud TPU (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["TPU"]
  - url: https://cloud.google.com/ai-hypercomputer/docs
    title: "AI Hypercomputer documentation (Google Cloud)"
    checked: 2026-11-24
    expect: ["AI Hypercomputer"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief AI案4つ、小規模なMLチーム1つ
地域の物流会社は革新ロードマップに4つのAI案を載せています。5言語の運転手通話を文字起こしして翻訳する、倉庫写真から破損小包ラベルを読む、出荷状況を答える親しみやすい顧客チャットボットを作る、10年分の独自ルート履歴から貨物料金を予測する、という案です。MLエンジニアが少ないため、CTOはすぐ使える機能、基盤モデルを根拠付けして使う機能、カスタム学習に値する機能を決める必要があります。
:::

## AIアプローチを選ぶ5つの戦略要因

Google CloudはAIアーキテクチャの選択を5つの事業上のトレードオフで考えます。

- **実装スピード**: 価値を届ける期限です。事前学習済みAPIなら数日、独自学習なら数か月かかることがあります。
- **開発負荷**: モデルの構築、試験、監視、再学習に必要なエンジニア作業です。
- **事業差別化の可能性**: 独自データが競合より長く有利な位置を作るかです。荷札を読む作業は一般的ですが、独自ルート料金は利益を左右します。
- **必要な技術専門性**: 既存のSQL分析担当、ソフトウェア開発者、専門MLエンジニアのスキルに手法を合わせます。
- **選択肢と柔軟性**: Google、パートナー、オープンモデルを採用し、後から切り替える自由です。

| AIアプローチ | 開始速度 | 負荷 | 差別化 | 必要なスキル |
|---|---|---|---|---|
| **事前学習済みAPI** | 最速 | 最小 | 低 (一般的な作業) | アプリ開発者 |
| **基盤モデル (Gemini) + グラウンディング** | 速い | 低から中 | 中 | 開発者 + プロンプト設計 |
| **低コードのカスタム (AutoML / BigQuery ML)** | 中 | 中 | 高 | 分析担当 / 軽いML |
| **完全なカスタムモデル学習** | 最遅 | 最大 | 最も高い | MLエンジニア / データサイエンティスト |

## 事前学習済みAPI、Gemini、グラウンディング

**事前学習済みAPI**は、学習データを用意せず、Googleが学習したモデルを使ってすぐ結果を返します。

- **Vision API**: 画像のラベル、物体、ロゴ、顔、ランドマーク、印刷または手書き文字 (OCR)を検出します。
- **Cloud Translation API**: 多数の言語間で文章を翻訳します。
- **Speech-to-Text API**: 録音またはストリーミング音声を文字起こしします。
- **Agent Platform API**: Gemini Enterprise Agent Platformの機能とモデルをプログラムから統合利用します。

**Gemini**はテキスト、コード、画像、音声、動画を扱うGoogleのマルチモーダル基盤モデル群です。**Gemini Enterprise Agent Platform**でGemini (パートナーやオープンモデルも含む)を最新の社内記録へ**グラウンディング**すると、モデル重みを再学習せずに現在の配送状況を回答へ反映できます。プロンプトとグラウンディングで足りないことが分かってから**チューニング**や完全なカスタム学習へ進みます。

```oca-lab
{
  "id": "cdl-3-2-ai-choice-branch",
  "type": "branch",
  "title": "判断ツリー: 要件に合うGoogle Cloud AIサービスを選ぶ",
  "prompt": "必要な差別化を実現する、最も速く負担の小さいGoogle Cloud AIの方法を、実際のビジネス課題に対応付けます。",
  "trademark": "Google Cloud Digital Leader向けのAI選択演習図。Google Cloud、Gemini、Vision API、Cloud Translation API、Speech-to-Text、BigQuery ML、AI HypercomputerはGoogle LLCの商標です。OpenCert AcademyはGoogleと提携していません。",
  "start": "a1",
  "nodes": {
    "a1": {
      "prompt": "一般的で差別化につながらない課題 (荷札のOCR、文章翻訳、音声文字起こし)ですか？",
      "choices": [
        {
          "label": "はい。一般的な画像認識、翻訳、音声文字起こし",
          "outcome": "事前学習済みAPI (Vision、Translation、Speech-to-Text)",
          "verdict": "best",
          "explain": "完成済みを使います。事前学習済みAPIはML学習なしで数日で導入でき、エンジニアを差別化につながる開発へ振り向けられます。"
        },
        {
          "label": "いいえ。社内知識、独自の推論、独自データに基づく予測が必要",
          "next": "a2"
        },
        {
          "label": "一般的な印字ラベルの読み取りで Vision API を試す前に独自の OCR モデルを学習する",
          "outcome": "要件を確かめる前に学習の作業が増える",
          "verdict": "avoid",
          "explain": "まず代表的なラベルを使って Vision API を試します。独自モデルではデータのラベル付けやモデルの運用が必要です。試験で求める精度に届かなかった場合に、独自の学習を検討します。"
        }
      ]
    },
    "a2": {
      "prompt": "アプリケーションはどのような結果を出す必要がありますか？",
      "choices": [
        {
          "label": "最新の社内文書やDBに根拠を置くチャット回答、要約、下書き",
          "outcome": "グラウンディングを使うAgent Platform上のGemini",
          "verdict": "best",
          "explain": "グラウンディングを使うと、独自モデルを再学習するよりも少ない作業でGeminiを最新の社内記録へ問い合わせ時に接続できます。"
        },
        {
          "label": "独自の構造化ウェアハウステーブルから得る数値予測または分類",
          "outcome": "BigQuery ML or AutoML",
          "verdict": "best",
          "explain": "完全なカスタムニューラルネットワーク学習へ投資する前に、データがある場所でSQLを使うBigQuery ML、または低コードのAutoMLを試します。"
        },
        {
          "label": "完全な設計制御とGPU/TPUを要する高度に専門化した独自モデル",
          "outcome": "Agent Platform + AI Hypercomputerでのカスタム学習",
          "verdict": "best",
          "explain": "完全なカスタム学習は、専任MLエンジニアが支える中核的な競争優位のモデルに限定します。"
        }
      ]
    }
  }
}
```


## AI Hypercomputer: ハードウェア、オープンソフトウェア、柔軟な利用

大規模な基盤モデルや独自モデルを学習または提供する場合、**AI Hypercomputer**は3層を統合したスーパーコンピューターシステムとしてまとめます。

- **性能最適化ハードウェア**: 最新の高性能GPUと、大規模ニューラルネットワークの計算に特化したGoogle独自の**TPU (Tensor Processing Unit)**。
- **オープンソフトウェアとオーケストレーション**: PyTorch、JAX、TensorFlow、**GKE**上のKubernetesを第一級でサポート。
- **柔軟な利用方式**: オンデマンド容量、確約利用割引、耐障害性のある学習に使う**Spot VM**、希少なアクセラレータ容量を確保する**Dynamic Workload Scheduler**。

多くの企業はGeminiなどのマネージドサービス内でAI Hypercomputerを**間接利用**します。専門AIチームは独自モデルを大規模学習するときにアクセラレータへ直接アクセスします。

## 物流会社の4案に優先順位を付ける

```text
提案               差別化?  推奨するGoogle Cloud経路                       期間
-----------------  ------  ----------------------------------------------  --------
運転手通話の記録   いいえ  Speech-to-Text + Cloud Translation API          2週間
破損荷札の読み取り いいえ  Vision API (OCR文字検出)                         2週間
配送状況チャット   一部    Agent Platform上のGemini + ライブDBグラウンディング 1か月
独自ルート価格ML   はい    Agent Platform + Spot GPUでカスタムモデル          1四半期
```

この順序にすれば、小規模なMLチームが解決済みの画像や音声認識を作り直さず、利益率を守るルート価格モデルへカスタム開発を集中できます。

## AIリーダーが理解するグラウンディング、チューニング、コスト管理

経営層は「プロンプトが返金規則を知らなかった」からすぐに「独自LLMを学習しよう」と考えることがあります。Google Cloudでは必要になるまで作業を増やさない段階的な選択肢があります。

1. **プロンプトエンジニアリング**: 指示内で役割、出力形式、制約、例を明確にします。学習費はなく、数時間でできます。
2. **グラウンディング (RAG)**: **Gemini**などの基盤モデルをライブ社内DB、PDF、検索インデックスへ問い合わせ時に接続し、現在の事実を正確に引用できるようにします。重みを再学習せずに幻覚を減らします。
3. **ファインチューニング/アダプターチューニング**: 大量の呼び出しで文体、用語、専門形式を一貫させる必要があるとき、厳選した業務例でモデル挙動を調整します。
4. **完全なカスタム学習**: 独自ラベル付きデータ、専任MLエンジニア、GPUまたはTPUを備えた**AI Hypercomputer**を使う、独自の競争差別化用途に限定します。

大規模学習やバッチ推論では、大幅割引の中断可能な**Spot VM**と**チェックポイント**を組み合わせると計算費を下げられます。**Dynamic Workload Scheduler**は、予定されたリリース期限に向けて希少なアクセラレータ枠を確保します。**1,000リクエストあたり費用**や**解決チケットあたり費用**を追跡し、トークンやGPU利用が際限なく増えるのではなく持続可能な利益につながることを確認します。

## ハイブリッド、パートナー、オープンモデルの柔軟性を計画

AIは急速に進み、現在最良の基盤モデルも12か月以内に追い越されることがあります。1つのモデル名に強く結び付いたワークフローは避けられる**ロックイン**を生みます。**Gemini Enterprise Agent Platform**ではGoogleの**Gemini**、厳選パートナー、オープンウェイトモデルを統制された共通APIで評価できます。プロンプト、グラウンディング保存先、評価スイートを移植可能に保てば、毎四半期顧客アプリを書き換えずに品質を上げたり推論遅延を減らしたりできます。

外部の事前学習済みAPIや基盤モデルには**データ利用とプライバシーの確認**を組み合わせます。処理リージョンを確認し、IAMサービスアカウント権限を監査し、急な利用増が財務を驚かせないよう**Cloud Billing予算アラート**を設定します。

## 本番展開前に規律あるパイロットを実施

AIを短く測定可能な試験として始め、終了条件を明記します。まず人間の正確性や処理時間の基準値を定めます。**Vision**、**Translation**、**Speech-to-Text**、**Gemini**を現実的な社内例外データで試し、遅延と1回あたり費用を記録します。測定可能なKPIが改善した場合にだけ本番へ進めます。小さく開始すると、エンジニアの集中を守り、後続AI施策に使うガバナンステンプレートを再利用できます。明確な事業指標で比べ、顧客対応、正確性、利益率を本当に改善する機能へ予算を向けます。Google Cloudが新しいGemini機能、低コストのアクセラレータ、APIを提供するたびに、モデル評価を四半期ごとに見直します。

:::predict MLエンジニアがいないチームから、倉庫バーコードラベルを読む独自の深層学習OCRモデルをゼロから学習したいと言われました。よりよい提案は何ですか？
**事前学習済みCloud Vision API**を使います。ラベルOCRは一般的に解決済みのタスクです。カスタム学習は競争差別化なしに数か月の作業と予算を使います。
:::

:::warning チューニングやカスタム学習よりプロンプトとグラウンディングから始める
多くの生成AI案件は高価なファインチューニングへ早く進みすぎます。まず**グラウンディング**をライブ企業データとよく作ったプロンプトで試し、評価でより簡単な方法が足りないと分かってからチューニングや独自モデルへ進みます。
:::

:::exam-lens Cloud Digital Leaderがcdl-3.2で問う内容
**スピード、負荷、差別化、専門知識、柔軟性**を比較します。**Vision API**、**Translation API**、**Speech-to-Text**、**Gemini/Agent Platform**、**BigQuery ML**を事業状況に対応付け、**AI Hypercomputer**の3本柱 (**GPU/TPU**、**オープンソフトウェア**、**柔軟な利用方式**)を把握します。
:::
