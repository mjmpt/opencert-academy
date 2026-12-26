---
id: secai-l-2.4
exam: secaiplus
exam_version: exam objectives document version 4.0 (another copy on the same file host is version 1.1); exam launched February 17, 2026
objective_ids:
- secai-2.4
lang: ja
title: AI システム向けデータセキュリティ制御の実装
summary: 匿名化、分類ラベル、墨消し (redaction)、マスキング、データ最小化と合わせて、転送時・保存時・使用時の暗号化を適用します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/data-protection.html
  title: Data protection in Amazon Bedrock (AWS)
  checked: 2026-12-08
  expect:
  - encryption
  - data protection
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-sensitive-filters.html
  title: Remove PII from conversations with sensitive information filters (AWS)
  checked: 2026-12-08
  expect:
  - pii
  - sensitive information
- url: https://cloud.google.com/vertex-ai/docs/general/cmek
  title: Customer-managed encryption keys (CMEK) in Vertex AI (Google Cloud)
  checked: 2026-12-08
  expect:
  - customer-managed encryption keys
  - cmek
- url: https://cloud.google.com/vertex-ai/generative-ai/docs/data-governance
  title: Generative AI data governance and zero data retention (Google Cloud)
  checked: 2026-12-08
  expect:
  - zero data retention
  - encryption
- url: https://csrc.nist.gov/pubs/sp/800/188/final
  title: 'NIST SP 800-188: De-Identifying Government Datasets (NIST)'
  checked: 2026-12-08
  expect:
  - de-identifying
  - datasets
- url: https://learn.microsoft.com/en-us/purview/ai-microsoft-purview
  title: Microsoft Purview data security and compliance for generative AI (Microsoft Learn)
  checked: 2026-12-08
  expect:
  - sensitivity labels
  - data loss prevention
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
病院ネットワークが、クラウドホスト型 LLM を用いた社内向けの診療記録要約サービスを構築しています。プライバシー影響評価 (PIA) の中で、法務顧問から 3 つの異議が出されます。API に送信される生のプロンプトに患者名や診療記録番号が含まれていること、クラウドプロバイダーの保持設定がデフォルトのままで悪用審査のためにプロンプトが一時保存されていること、そして元ドキュメントに付いていた社内の「Confidential」機密ラベルが RAG ベクトルインデックスへのテキスト抽出時に消えてしまうことです。保護対象医療情報 (PHI) を転送時、保存時、使用時のすべてで保護しつつ、病院エンクレーブの外に出るデータを最小限に抑える暗号化およびデータ安全制御を設計する必要があります。
:::

## 押さえておくべきこと

### 3 つのデータ状態すべてにわたる暗号化要件

AI ワークロードを保護するとは、学習パイプライン、ベクトルストア、推論ペイロード、モデルの重みにまたがるデータを、あらゆる状態で安全に保つことを意味します。

- **転送時の暗号化 (Encryption in transit)**: 強力な暗号スイートを備えた TLS 1.2 または TLS 1.3 を用い、クライアント、AI ゲートウェイ、ベクトルデータベース、推論サーバー間を移動するデータを保護します。マルチサービス構成の内部では、オーケストレーターと GPU ノード間で相互 TLS (mTLS) を強制し、内部ネットワークの盗聴や不正な Pod が生のプロンプトや埋め込みを傍受できないようにします。
- **保存時の暗号化 (Encryption at rest)**: AES-256 または同等の対称暗号化を用いて、保存された学習セット、ファインチューニング済みの重み、プロンプト/レスポンスログ、評価キャッシュ、ベクトルインデックスを保護します。規制産業では通常、プロバイダー管理のデフォルトキーではなく**カスタマーマネージド暗号鍵 (CMEK / KMS)** が求められます。CMEK を使用すると、組織が鍵のローテーション、アクセスポリシー、暗号学的失効を制御でき、鍵アクセスを取り消せばモデルアーティファクトやベクトルインデックスを即座に読み取り不能にできます。
- **使用時の暗号化 (Encryption in use)**: **コンフィデンシャルコンピューティング** (CPU エンクレーブやコンフィデンシャル GPU ノードなどのハードウェアベースの信頼実行環境 / TEE) を用い、学習や推論中にシステムメモリまたは GPU メモリへアクティブに読み込まれているデータを保護します。使用時の暗号化により、計算実行中にクラウド管理者、侵害されたハイパーバイザー、メモリスクレイピング攻撃が平文のプロンプト、患者記録、独自のモデル重みを読み取るのを防ぎます。

### AI パイプライン向けのデータ安全制御

暗号化だけでは、許可されたアプリケーションが不必要な PII をモデルに送り込み、モデルがそれを暗記したり別ユーザーへ返したりする事態は止められません。5 つのデータ安全技術が推論前後の露出を抑えます。

- **データ匿名化 (Data anonymization)**: 直接識別子 (氏名、国民 ID) を不可逆的に削除または変換し、準識別子 (正確な生年月日、完全な郵便番号) を一般化することで、補助データセットと照合しても個人を再識別できないようにします。NIST SP 800-188 は、学習データセット向けの k-匿名性や差分プライバシーなどの統計的手法を詳述しています。マスキングやトークン化とは異なり、真の匿名化は元のレコードへ復元できません。
- **データ分類ラベル (Data classification labels)**: 元ドキュメント、学習シャード、ベクトルチャンクに機密メタデータ (`Public`、`Internal`、`Confidential`、`Restricted` など) を付与します。分類ラベルは自動化されたデータ損失防止 (DLP) ポリシーを駆動し、AI オーケストレーターが外部モデルへコンテキストを送る前にソースラベルを検査したり、生成された要約に最も高い分類ラベルを継承させたりします。
- **データ墨消し (Data redaction)**: 学習データ、プロンプト入力、モデル出力、保存された監査ログから機密フィールドを恒久的に削除または置換 (`[REDACTED_SSN]` など) します。可逆的なトークン化とは異なり、墨消しはそのテキストのコピーから機密値を完全に破棄します。
- **データマスキング (Data masking)**: 形式や部分構造を維持したまま機密値を覆い隠すか、外部推論の前に AI ゲートウェイで可逆トークン (`<PERSON_1>`) へ置き換え、レスポンスが返った後にローカルで本名を復元します。マスキングにより、外部モデルは実際の従業員 ID を一切見ることなく関係性 (「<PERSON_1> は <PERSON_2> の申請を承認した」) について推論できます。
- **データ最小化 (Data minimization)**: タスクに厳密に必要なフィールドと最短のコンテキストウィンドウのみを収集、保持、送信します。最小化には、プロバイダー側のプロンプトログ記録を無効化することや、プロンプトと生成結果がベンダーのディスクに書き込まれず基盤モデルの学習にも使われないことを保証する**ゼロデータ保持 (ZDR)** 契約を有効にすることが含まれます。

| データ安全制御 | 可逆か | 適用箇所 | 主な目的 |
|---|---|---|---|
| データ匿名化 | いいえ | 学習/評価データセット | 統計的有用性を保ちつつ再識別リスクを除去 |
| データ分類ラベル | メタデータタグ | 元ファイル、ベクトルチャンク、出力 | DLP ルールの強制と生成テキストへの機密継承 |
| データ墨消し (Redaction) | いいえ | ログ、プロンプト、応答、学習テキスト | 保存または推論前に PII/PHI/シークレットを恒久除去 |
| データマスキング / 仮名化 | 任意 (トークンマップ) | AI ゲートウェイの前後処理 | コンテキストを保ちつつ外部モデルから実 ID を隠蔽 |
| データ最小化 | ポリシー範囲 | API ペイロード、保持設定 | 送信フィールドの制限とベンダー保持の無効化 (ZDR) |

## 実際の仕組み

シナリオにある病院のプライバシーレビューの指摘を満たすため、CMEK 暗号化、推論前 PII マスキングプロキシ、機密ラベル強制、およびゼロデータ保持設定を組み合わせます。

まず、クラウド AI 環境で CMEK とプライベート経路の設定を確認します (ここでは、データセットまたはエンドポイントへの Vertex AI CMEK 鍵バインディングを Google Cloud CLI 構文で示します)。

```bash
gcloud kms keys create vertex-ai-cmek \
  --location=us-central1 \
  --keyring=clinical-ai-keyring \
  --purpose=encryption

gcloud kms keys add-iam-policy-binding vertex-ai-cmek \
  --location=us-central1 \
  --keyring=clinical-ai-keyring \
  --member="serviceAccount:service-1234567890@gcp-sa-aiplatform.iam.gserviceaccount.com" \
  --role="roles/cloudkms.cryptoKeyEncrypterDecrypter"
```

次に、`Restricted` ファイルがエンクレーブの外に出るのを阻止し、外部推論前に患者識別子をマスクし、病院 UI の内部でのみマスクされたトークンを復元するゲートウェイマスキングおよび分類ゲートを Python で実装します。

```python
import re

PATIENTS = {"Jane Doe": "<PATIENT_1>", "MRN-884120": "<ID_1>"}

def prepare_prompt(text: str, doc_label: str) -> tuple[str, dict]:
    if doc_label == "Restricted":
        raise PermissionError("Restricted documents may not be sent to external LLM APIs")
    masked = text
    reverse_map = {}
    for raw, token in PATIENTS.items():
        if raw in masked:
            masked = masked.replace(raw, token)
            reverse_map[token] = raw
    # Redact any remaining 9-digit SSN patterns permanently
    masked = re.sub(r"\b\d{3}-\d{2}-\d{4}\b", "[REDACTED_SSN]", masked)
    return masked, reverse_map

def unmask_response(response_text: str, reverse_map: dict) -> str:
    for token, raw in reverse_map.items():
        response_text = response_text.replace(token, raw)
    return response_text
```

さらに、医師がチャット欄へマスクされていない識別子を直接貼り付けた場合の安全網として、このゲートウェイをクラウド側の機密情報フィルター (Amazon Bedrock Guardrails の PII 墨消し機能や Microsoft Purview DLP ポリシーなど) と組み合わせ、入力と出力の両方でブロックまたは墨消しモードを有効にします。

:::predict RAG テストで、ソース文書には Restricted ラベルが付いていますが、抽出されたベクトルチャンクにはラベルがなく、外部要約要求に返されることが分かりました。管理者が最初に修正すべき点は何ですか？
取り込み時のラベル伝播を復元し、検索時または推論前に送信先ポリシーを強制します。該当する Restricted チャンクを外部要求からブロックした後、分類メタデータを付けてインデックスを再構築または修復し、認可経路をテストします。暗号化では欠落したラベルを復元できません。また、識別子をマスクするだけでは Restricted コンテンツの開示は認可されません。
:::

:::warning よくある落とし穴
- **「保存時の暗号化」がモデルの暗記や API 漏えいを防ぐと思い込むこと。** 保存時の暗号化はディスク盗難には有効ですが、学習バッチ内で処理される平文データや、権限のないプロンプトへ返される出力は防げません。暗号化は最小化、墨消し、アクセス制御と組み合わせてください。
- **ドキュメントのチャンキング時に分類ラベルを失うこと。** ラベル付きの Word や PDF ファイルから平文テキストを抽出してベクトルデータベースへ格納すると、取り込みパイプラインが機密ラベルをベクトルメタデータへコピーしてクエリ時に DLP を強制しない限り、ドキュメント保護が剥がれ落ちます。
- **可逆マスキングと不可逆匿名化を混同すること。** 患者 ID を決定論的ハッシュや参照トークンに置き換える処理は仮名化 (鍵や対応表が漏えいすれば復元可能) であり、NIST SP 800-188 のような基準における完全な匿名化ではありません。
- **ベンダー側のプロンプト記録や学習オプトアウト設定を放置すること。** TLS で通信していても、悪用審査のための人間による閲覧や将来のモデル学習用にプロンプトを保持するサードパーティエンドポイントへ未墨消しの顧客レコードを送れば、厳格なデータ最小化に違反します。
- **高度に規制されたワークロードでコンフィデンシャルコンピューティングを見落とすこと。** 共有 GPU ホスト上の平文メモリへのクラウドプロバイダーのアクセスをポリシーが禁じている場合、コンフィデンシャル VM やコンフィデンシャル GPU を使わない限り、通常の TLS とディスク暗号化だけでは使用中のメモリ状態が露出したままになります。
:::

:::exam-lens 試験のポイント
- **転送時の暗号化** (TLS/mTLS)、**保存時の暗号化** (AES-256、KMS/CMEK による鍵管理)、**使用時の暗号化** (アクティブなメモリを保護するコンフィデンシャルコンピューティング / TEE) を区別する。
- **匿名化** (再識別リスクの不可逆的な除去)、**墨消し / Redaction** (テキストやログからの恒久的な削除・置換)、**マスキング** (形式や文脈を保ったままの値の隠蔽またはトークン置換)、**分類ラベル** (DLP を駆動する機密メタデータ)、**最小化** (最小フィールドの送信と不要な保持の無効化) を対比する。
- CMEK が、保存された学習データセット、ファインチューニング済みの重み、ベクトルインデックスに対する暗号学的な制御権と失効権を顧客にどう与えるかを特定する。
:::

### 診療要約データ経路を追跡する

プライバシーレビューでは、プロンプト内の患者を直接特定できる情報、デフォルトのままのプロバイダー保持設定、抽出されたベクトルチャンクから欠落したソースラベルという 3 種類の露出が見つかりました。エンジニアリングチームはサービスが暗号化されていると説明します。暗号化は重要ですが、認可済みリクエストが送るデータを減らすことも、取り込み時に失われたラベルを復元することも、プロバイダーのプロンプト保持期間を決めることもできません。名前を固定トークンに置き換えた結果を匿名と呼ぶ案もあります。ローカルの対応表で名前を復元できるなら、それは可逆的なマスキングまたは仮名化であり、不可逆的な匿名化ではありません。

ソース文書からチャンク、埋め込み、プロンプト、応答、監査ログまで、1 件のレコードを追跡します。ソースの分類が各チャンクへコピーされ、検索時に呼び出し元の権限が適用されることを確認します。外部推論の前に、ラベルポリシーで送信先が禁止されるレコードをブロックし、要約に不要なフィールドを削除します。タスクがプレースホルダーで処理できる場合は識別子をマスクします。トークン対応表は承認済み境界内でアクセスを制限して保管し、削除予定を定めます。復元が不要な場合は、保存する診断データから値を墨消しします。転送時と保存時には適切な暗号化を使い、脅威モデルにアクティブメモリへのアクセスが含まれる場合は使用時の暗号化も評価します。顧客管理鍵は保存リソースの制御に役立ちますが、鍵の所有は認可や最小化の代わりにはなりません。

保持設定は別途検証します。選択したサービス設定と適用されるプロバイダー規約を読み、承認済み設定を記録したうえで、サポートされる制御を使って実際の動作を確認します。通信が暗号化されているだけでゼロ保持と推定してはいけません。プロバイダー設定がポリシーを満たさない場合は、承認済み環境へワークロードを移すか、データをローカルに保ちます。代表的なラベルと識別子を含む合成レコードで経路全体をテストします。禁止されたレコードがブロックされること、許可された要約が生の値を露出しないこと、生成出力が適切な分類を継承することを確認します。例外を記録し、モデルエンドポイント、インデックス、データポリシーの変更時に見直します。

## まとめ

- AI データの保護には、転送時 (TLS/mTLS)、保存時 (CMEK 付き AES-256)、使用時 (コンフィデンシャルコンピューティングエンクレーブ) の 3 状態すべてにわたる暗号化が必要です。
- データ分類ラベルは、元リポジトリからベクトルチャンキングおよび生成要約に至るまでコンテンツに追従させる必要があります。
- 墨消しはプロンプト、レスポンス、ログから PII/PHI を恒久的に除去し、マスキングはモデルが実識別子を見ずにプレースホルダー上で推論できるようにします。
- 真の匿名化は学習セット内の再識別を防ぎ、ゼロデータ保持と組み合わせたデータ最小化は外部推論 API における露出を抑えます。
