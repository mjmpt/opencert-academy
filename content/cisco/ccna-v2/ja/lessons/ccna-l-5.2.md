---
id: ccna-l-5.2
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-5.2]
lang: ja
title: "ネットワーク運用向けのプロンプトの書き方: ペルソナ、指示、出力形式、データ分類"
summary: "ペルソナ、指示、コンテキスト、制約、出力形式から、生成 AI システム向けの有用なプロンプトを作る方法、送信前にデータを分類してマスクする方法、複数の候補プロンプトから最良のものを選ぶ方法を扱います。"
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.nist.gov/itl/ai-risk-management-framework
    title: "AI Risk Management Framework (NIST)"
    checked: 2026-11-25
    expect: ["AI RMF"]
  - url: https://www.cisco.com/c/en/us/td/docs/security/cdo/ai-assistant/cisco-ai-assistant-guide/m_prompt-guide-for-cisco-ai-assistant.html
    title: "Cisco AI Assistant User Guide, Prompt Guide for Cisco AI Assistant [Cisco Security Cloud Control]"
    checked: 2026-12-25
    expect: ["Be clear and specific", "Provide necessary background information"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 障害対応の引継ぎ: OSPF 隣接の断続を解消し、router の機密情報を漏らさない
エンジニアは、会社が承認した AI アシスタントに、2 台の OSPF 隣接機器が数分ごとに切れ続ける理由の説明を求めたいと考えています。最初の試みである「OSPF を直して」というプロンプトでは、デバイスについて一切触れない一般的なアドバイスの長い文章が返ってきました。2 回目の試みとして、同僚が両方のルーターの完全な実行中の設定を、無料の公開チャットボットに貼り付けることを提案しました。その設定には、enable シークレット、TACACS+ のキー、SNMP コミュニティも含まれています。チーム リーダーはそれを止め、ポリシーで許可されたデータだけを使った適切な依頼文を書き、それが以前の 2 回の試みより優れている理由を説明するようエンジニアに求めました。
:::

## 運用 prompt の構成要素と情報の扱い

### プロンプトが重要な理由

生成 AI システムは、受け取った指示とデータに基づいて回答します。曖昧なプロンプトからは曖昧な回答が返ります。誤ったデータを含むプロンプトは、機密情報を漏えいさせることがあります。CCNA v2.0 の目標では、データ分類、出力形式、ペルソナ、指示といったコンポーネントを見て、プロンプトを選ぶことが求められています。

### プロンプトの構成要素

| 構成要素 | 役割 | OSPF の例 |
|---|---|---|
| **ペルソナ** | 回答が使うべき役割と専門性のレベルを設定する | 「あなたは Cisco IOS XE ルーターのトラブルシューティングを行うシニア ネットワーク エンジニアです。」 |
| **指示 (タスク)** | 何をすべきかを正確に示す | 「R1 と R2 の間の OSPF 隣接関係が切れる理由を特定してください。考えられる原因を順位付けしてください。」 |
| **コンテキストとデータ** | 必要な事実だけを与える | 両方のルーターからの `show ip ospf neighbor`、`show ip ospf interface Gi0/0/1`、タイムスタンプ付きの対応するログ行 |
| **制約** | 回答の範囲を制限する | 「IOS XE 17 で有効なコマンドだけを使ってください。インターフェイス Gi0/0/1 以外の変更は提案しないでください。データが不十分な場合はそう述べてください。」 |
| **出力形式** | 回答を使える形に整える | 「原因、出力からの根拠、確認コマンド、修正方法の列を持つ表で回答してください。」 |

一部のプロンプトには、期待する回答形式の **例** も含まれます。これはモデルが形式に従う助けになります。

### 貼り付ける前のデータ分類

多くの会社は、データを公開、社内、機密、制限付きなどに分類しています。AI システムに何かを送る前に、そのデータがどの分類に当たるか、そしてそのツールがそのデータに承認されているかを判断してください。

| データ | 一般的な分類 | 対応 |
|---|---|---|
| パスワード、enable シークレット、事前共有キー、秘密鍵、SNMP コミュニティ、API トークン | 制限付き | 決して含めない。該当行を削除する |
| 公開 IP アドレス、社内のホスト名、顧客名、拠点名 | 機密または社内 | ツールが承認されていない限り、マスクまたは置き換える |
| 識別子をマスクした一般的なコマンド出力 | 社内 | 承認されたツールでは通常問題ない |
| 公開ドキュメント、プロトコルの質問 | 公開 | 問題ない |

マスクとは、実際の値をプレースホルダーに置き換えることです。たとえば 203.0.113.5 を `PUBLIC_IP_1`、支店名を `SITE_A` にします。対応表は非公開のメモとして保管します。承認された企業向け AI ツールは、公開のチャット ツールにはない契約上のデータ保護を備えていることが多いため、ポリシーでは特定のツールを指定します。

### 最良のプロンプトを選ぶ

試験でも実務でも、複数のプロンプトを比較することがあります。最良のプロンプトは次の要素を備えています。

1. タスクに合ったペルソナがある。
2. 「直して」ではなく、具体的な指示がある。
3. 関連するデータだけを含み、すでにサニタイズされている。
4. プラットフォームと変更ルールに合った制約がある。
5. 明確な出力形式がある。

長いプロンプトが自動的に優れているわけではありません。機密情報を含むプロンプトは、ほかの部分がどれほど優れていても誤りです。

### 回答の検証

AI の出力は流暢でも誤っていることがあります。それを仮説として扱ってください。コマンドは、ドキュメントで確認するか、ラボで検証します。本番環境で何かを変更する前に、主張されている各原因をデバイスの出力で確認してください。

## prompt の比較と安全な利用

### 3 つの候補プロンプト



プロンプト A には、ペルソナ、データ、制約、形式がありません。プロンプト B にはペルソナとタスクがありますが、制限付きのデータを承認されていないツールに送り、必要以上の情報を含めています。プロンプト C が最良の選択です。すべての構成要素がそろっており、データは分類され、マスクされています。

### 必要なデータだけを収集する

エンジニアは、設定全体ではなく、質問に必要なものだけを収集します。



貼り付ける前に、エンジニアはインターフェイスの出力から `key`、`secret`、`password` の行を削除し、アドレスをプレースホルダーに置き換えます。

### 回答を読む

アシスタントは表で回答します。最も有力な原因は、Hello タイマーと Dead タイマーの不一致です。根拠として、インターフェイスの出力で R1 は hello 10、R2 は hello 5 と示されています。エンジニアは実際の出力でこれを確認し、先週のテスト中に行われたタイマー変更を見つけて、修正を予定しました。アシスタントが挙げた 2 番目の原因である MTU の不一致は当てはまりません。隣接機器は切れる前に Full に到達しているためです。そこでエンジニアはこの原因を除外しました。

:::predict OSPF neighbor のログと設定を assistant に渡す前に、依頼文に何を含め、何を除外しますか？
役割、目的、機密情報を除いた状況、制約、期待する出力形式を明記します。password、token、private key、公開できない顧客データは除去または伏せ、必要な interface/IP は安全な例に置き換えます。
:::

:::warning Network operations prompt の注意
- “fix it” のような曖昧な依頼でなく、観測事実、制約、検証手順、禁止 action を明記します。
- router config をそのまま貼らず、credential、community string、key、個人情報を分類して除きます。
- model output は案として評価し、実機適用前に syntax、scope、rollback、change approval を検証します。
:::

:::exam-lens CCNA 200-301 v2.0 objective 5.2 prompt design
- persona、task instruction、context、constraint、output format を含めます。
- data classification と sanitization を送信前に実施します。
- candidate prompt を relevance、accuracy、safety、format の基準で比較します。
:::

## 運用 prompt の比較例

```text
Candidate A (FAIL - underspecified):
  "Fix my OSPF."
  -> Zero persona, zero platform, zero device output, zero format.

Candidate B (FAIL - severe security violation):
  "You are a network expert. Here is the full running-config of R1 and R2
   (including enable secret, TACACS+ key, SNMP community). Why does OSPF drop?"
  -> Leaks RESTRICTED secrets and floods context with irrelevant config lines.

Candidate C (BEST CHOICE):
  Persona: Senior network engineer troubleshooting Cisco IOS XE 17.
  Task: Explain why OSPF between R1 and R2 on Gi0/0/1 flaps from FULL to DOWN; rank causes.
  Data (masked): show ip ospf neighbor, show ip ospf interface Gi0/0/1 (both sides),
                 and timestamped %OSPF-5-ADJCHG logs (all keys/secrets stripped).
  Constraints: IOS XE 17 commands only; scope limited to Gi0/0/1; state missing evidence.
  Output: Markdown table (Cause | Evidence | Verify Command | Fix).
```
