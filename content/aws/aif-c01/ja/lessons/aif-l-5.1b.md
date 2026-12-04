---
id: aif-l-5.1b
exam: aif-c01
lang: ja
title: "セキュアなデータエンジニアリング、データリネージ、およびグラウンディング: 出所証明、プライバシー、ハルシネーション対策"
summary: "AI データの出所を文書化する方法（データリネージ、カタログ化、出典引用、モデルカード）、セキュアなデータエンジニアリングのベストプラクティス（品質、プライバシー強化技術、アクセス制御、完全性）、および RAG、検証、信頼度スコアによるハルシネーション検出とグラウンディングを解説します。"
---

## シナリオ

ある製薬会社の社内研究アシスタントは、臨床試験報告書や公開論文をもとに研究者の質問に回答しています。規制当局の査察に向けて準備していた監査人から、チームが答えられない 3 つの質問が投げかけられました。「このモデルのナレッジベースはどのドキュメントから構築され、誰が承認したのか」「承認後に誰も試験報告書を改ざんしていないとどうして言えるのか」「アシスタントが投与量の数値を答えたとき、それが作り話ではないとどうして確認できるのか」。データプラットフォーム責任者は 1 か月以内に、出所証明（プロベナンス）、データ保護、グラウンディングの統制を整備する必要があります。

## 押さえておくべきこと

### 出典引用とデータ出所の文書化

- **データリネージ（Data lineage）**: データがどこから来て、どのような変換が加えられ、どこへ渡されたかを記録します（例：生の試験報告書 -> 解析済みテキスト -> チャンク -> 埋め込み -> ナレッジベース）。リネージがあれば、回答から参照元へさかのぼって確認でき、参照元に誤りが見つかった場合も影響範囲をすべて特定できます。
- **データカタログ化（Data cataloging）**: データセットのスキーマ、所有者、分類、保存場所の一覧を管理します。**AWS Glue Data Catalog** は Amazon S3 などのデータに関するメタデータを保存し、**AWS Lake Formation** はその上に一元的なきめ細かい権限管理を追加します。
- **出典引用（Source citation）**: RAG の回答において各主張を裏付けるドキュメントと箇所を示すことで、ユーザーが検証できるようにします。Amazon Bedrock Knowledge Bases は生成された応答とともに引用を返します。
- **Amazon SageMaker Model Cards**: モデルのトレーニングデータソース、意図された用途、評価結果を文書化し、モデルとデータリネージを結び付けます。

### セキュアなデータエンジニアリングのベストプラクティス

- **データ品質の評価**: トレーニングや検索に使う前に、完全性、正確性、重複、最新性を確認します。品質の低いデータは低品質で、ときには有害な出力を生みます。
- **プライバシー強化技術（Privacy-enhancing technologies）**: データの有用性を保ちながら個人データの露出を抑えます。例として、PII のマスキングや墨消し（Amazon Comprehend は PII エンティティを検出でき、Amazon Macie は S3 内の機密データを検出します）、トークン化・仮名化、集約、差分プライバシーなどが挙げられます。
- **データアクセス制御**: バケット、カタログ、ベクトルストアに対する最小権限の適用、取り込み・トレーニング・クエリ用のロール分離、Lake Formation によるきめ細かい権限管理を行います。
- **データの完全性（Data integrity）**: 検知されずにデータが改ざんされないようにします。バージョニング、承認時に記録するチェックサムやハッシュ値、必要に応じてライトワンスストレージ（Amazon S3 Object Lock など）、および変更の監査ログを活用します。

### ハルシネーションの検出とグラウンディング

**ハルシネーション**とは、事実や参照元に裏付けられていない流暢な出力のことです。これを減らし検出するための手法は次のとおりです。

| 手法 | 仕組み |
|---|---|
| RAG グラウンディング | 信頼できるパッセージを検索し、それらのみに基づいて引用付きで回答するようモデルに指示する |
| コンテキストグラウンディングチェック（Bedrock Guardrails） | 各応答についてグラウンディング（参照元による裏付け）と関連性（質問への適合）を採点し、しきい値を下回る応答をブロックまたはフラグ付けする |
| Automated Reasoning チェック（Bedrock Guardrails） | 論理ルールのセットに対して応答を検証し、裏付けのない主張を強調表示する |
| 出力検証（Output validation） | コードで回答を検査する（数値が参照元と一致するか、必須項目があるか、形式が正しいか） |
| 信頼度スコアリング（Confidence scoring） | グラウンディングスコアや検索類似度スコアを使って、そのまま回答するか、警告を添えるか、人間に引き継ぐかを判断する |
| 人間によるレビュー | リスクの高い回答を利用前に専門家が確認する |

コンテキストグラウンディングのしきい値は 0 から 0.99 の範囲で設定します。しきい値を高くすると根拠のない内容をより多くブロックできますが、妥当な回答までブロックしてしまう可能性もあるため、実際の例で調整します。

### 各コントロールの責任者

出所証明やグラウンディングの統制は、責任者が明確でないと機能しなくなります。各統制に責任者を割り当てます。たとえば、QA チームがドキュメント承認と承認記録、データプラットフォームチームがカタログ、Object Lock 設定、ハッシュ検証、セキュリティチームが Macie の検出結果とアクセスレビュー、アプリケーションチームがガードレールしきい値と出力バリデータを担当します。各責任者は定期的に例外を報告します（例：隔離されたファイル、ハッシュ不一致、ブロックされた回答の週次サマリー）。ブロックされた回答は確認する価値があり、急増した場合はドキュメントの欠落、不適切なチャンク設定、あるいはコーパスがカバーしていない新しい種類の質問を示していることがあります。

## 実際の仕組み

データプラットフォーム責任者は次の統制を実装します。

```text
Research assistant: provenance and grounding controls (AUD-512)

Lineage and catalog
  s3://rd-approved-docs/ : only documents with QA approval
  Each document: metadata file (doc_id, study_id, version, approver, approved_date, sha256)
  Glue Data Catalog table "approved_docs" lists all files with owner and classification
  Lake Formation: scientists read catalog; only QA role can write to the approved prefix
  Model card for the assistant lists the knowledge base, data sources and sync schedule

Integrity
  S3 Versioning + Object Lock (compliance mode) on the approved prefix
  Nightly job recomputes sha256 and compares with the approval record -> alert on mismatch

Privacy
  Patient-level data excluded from the corpus; Macie scan on each new upload
  Comprehend PII detection on parsed text; any hit -> quarantine for review

Grounding
  Bedrock Knowledge Base with citations (doc_id, version, page)
  Guardrail contextual grounding: grounding threshold 0.85, relevance 0.7
  Output validator: every number in the answer must appear in a cited chunk
  If grounding fails or no source found -> "No approved source answers this question."
```

### 監査人が 1 件の回答に対して確認できる証拠

```text
Question: maximum daily dose tested in study RX-221 phase II?
Answer:   The highest daily dose tested was the value in table 4 of the RX-221
          phase II report (version 3), page 37. [doc RX221-P2-CSR v3, p.37]
Grounding score 0.94, relevance 0.91 -> passed
Validator: number found in cited chunk -> passed
Lineage: RX221-P2-CSR v3, approved by QA on 2026-05-02, sha256 matches approval record
```

監査人の 3 つの質問すべてに証拠がそろいました。カタログとモデルカードによってどのドキュメントが使われ誰が承認したかが分かり、Object Lock とハッシュ検証によって改ざんされていないことが証明され、引用・グラウンディングスコア・バリデータによって数値が承認済みソースに基づいていることが裏付けられます。

## よくある落とし穴

- **回答から参照元へたどるリネージがないこと。** これがないと事実の出典を証明できず、誤りがあった際の影響箇所も修正できません。
- **RAG だけでハルシネーションが完全になくなると思い込むこと。** 軽減はされますが、グラウンディングチェックや出力検証も組み合わせる必要があります。
- **テストせずにグラウンディングしきい値を設定すること。** 低すぎると誤りを見逃し、高すぎると正しい回答までブロックしてしまいます。
- **機密データを「一時的に」トレーニングセットへコピーすること。** 管理下のストアから持ち出す前にマスキングとアクセス制御を適用する必要があります。
- **変更可能なソースドキュメント。** 承認済みドキュメントが気付かれずに書き換えられる状態では、それに基づくすべての回答の信頼性が揺らぎます。

## 試験のポイント

- データの出所を文書化するためのデータリネージ、データカタログ化、出典引用、モデルカードについて説明する。
- 品質チェック、プライバシー強化技術、アクセス制御、完全性といったセキュアなデータエンジニアリングの実践を適用する。
- RAG グラウンディング、コンテキストグラウンディングチェック、出力検証、信頼度スコアリングによるハルシネーション検出とグラウンディングを説明する。

## まとめ

- データリネージとカタログは、AI データの出所と変換過程を明らかにします。
- 出典引用とモデルカードにより、ユーザーや監査人が回答やモデルを参照元まで追跡できます。
- セキュアなデータエンジニアリングは、品質、プライバシー強化技術、最小権限アクセス、完全性を網羅します。
- RAG グラウンディング、グラウンディングスコア、出力検証、人間レビューによってハルシネーションを抑え検出します。
- グラウンディングしきい値は実例で調整し、信頼度の低い回答は人間へエスカレーションします。
