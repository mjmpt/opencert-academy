---
id: aip-l-3.3b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-3.3
lang: ja
title: 'ガードレールポリシーの大規模な適用: バージョン、IAM 条件、組織レベルの適用、SCP'
summary: 不変の Amazon Bedrock Guardrails のバージョン、bedrock:GuardrailIdentifier の IAM 条件、アカウントレベルおよび組織レベルのガードレール適用、サービスコントロールポリシーを使って、アプリケーション、アカウント、AWS
  Organizations 全体で不変のガードレールを適用する方法を解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-permissions-id.html
  title: Enforce the use of specific guardrails in model inference requests
  checked: 2026-12-06
  expect:
  - bedrock:GuardrailIdentifier condition key
  - guardrail input tags
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-enforcements.html
  title: Apply cross-account safeguards with Amazon Bedrock Guardrails enforcements
  checked: 2026-12-06
  expect:
  - PutEnforcedGuardrailConfiguration API
  - call DescribeEffectivePolicy
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-versions-create.html
  title: Create a version of a guardrail
  checked: 2026-12-06
  expect:
  - CreateGuardrailVersion request
  - Working draft
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
  title: Service control policies (SCPs)
  checked: 2026-12-06
  expect:
  - permission guardrail
  - logical intersection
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
ある企業のプラットフォームグループは、AWS Organizations の下で別々の AWS メンバーアカウントで稼働する 18 のプロダクトチームを管理しています。セキュリティ部門は、すべてのメンバーアカウントにおけるすべての Amazon Bedrock モデル呼び出しに、ベースラインの全社ガードレール（ヘイトスピーチ、プロンプト攻撃、個人情報の漏えいをブロック）を適用するよう求めています。一方で、プロダクトチームが分野固有のより厳格なガードレールを追加することは引き続き許可されます。以前の試みでは、`bedrock:GuardrailIdentifier` 条件キーをチェックする IAM アイデンティティベースのポリシーを使用しましたが、これは `RetrieveAndGenerate` と `InvokeAgent` を呼び出すチームを壊し、呼び出し元が入力タグを使ってプロンプトチェックを回避することも許していました。プラットフォームエンジニアリングには、不変のガードレールバージョン、アカウントレベルと組織レベルのガードレール適用、サービスコントロールポリシー（SCP）を組み合わせた、拡張可能な適用設計が必要です。
:::

## 押さえておくべきこと

### 不変のガードレールバージョンと Working draft の違い

ガードレールを作成すると、Amazon Bedrock は変更可能な **Working draft**（`DRAFT`）を提供するため、本番トラフィックに影響を与えずに安全対策を反復的に調整してテストできます。テスト後は `CreateGuardrailVersion` を呼び出す（またはコンソールで「Create version」を選択する）と、バージョン `1` や `2` のような不変の数値スナップショットを作成できます。`DRAFT` を編集しても、デプロイ済みのアプリケーションが新しいバージョンを参照するまでは、それらのアプリケーションの動作は変わりません。

一元的な適用の仕組みでは、必ず `DRAFT` ではなく数値のバージョンを公開して参照してください。数値のバージョンがあれば、適用が有効になった後に、メンバーアカウントや開発者がガードレールの設定を変更できないことが保証されます。さらに、`DeleteGuardrail` は、アカウントレベルまたは組織レベルの適用設定によって現在参照されているガードレールの削除をブロックします。

### bedrock:GuardrailIdentifier による IAM 条件の適用

`InvokeModel`、`InvokeModelWithResponseStream`、`Converse`、`ConverseStream` を直接呼び出す単一アカウントのワークロードでは、IAM ポリシーは `bedrock:GuardrailIdentifier` 条件キーを使って特定のガードレールを必須にできます。`Allow` ステートメント（`StringEquals` で特定の数値バージョンに一致、バージョン接尾辞のない `DRAFT`、`ArnLike` の `...guardrail-id:*` で任意の数値バージョン、または `...guardrail-id*` で `DRAFT` を含むすべてのバージョン）と、`StringNotEquals` または `ArnNotLike` を使った明示的な `Deny` ステートメントを組み合わせて、他の IAM ポリシーによるバイパスを防ぎます。さらに、ガードレールの ARN に対する `bedrock:ApplyGuardrail` の権限も必要です。

ただし、`bedrock:GuardrailIdentifier` には 3 つの重要な制約があり、これが複雑なマルチアカウントのプラットフォームでは機能しない理由になります。

- **オーケストレーション型 API と非互換**: `bedrock:GuardrailIdentifier` で適用されたロールは、`RetrieveAndGenerate`、`InvokeAgent`、`InvokeInlineAgent` を呼び出すと `AccessDenied` で失敗します。これらの API は、ガードレールを付与せずに、ユーザーの代わりに複数の内部 `InvokeModel` サブ呼び出しを行うためです。
- **ガードレールの入力タグによるプロンプトのバイパス**: 呼び出し元はガードレールの入力タグを使って、入力側のプロンプト評価を回避できます。ただし、ガードレールはモデルの応答に対しては常に実行されます。
- **組織の境界**: アカウントをまたいだガードレールの共有は、同じ AWS Organization 内でのみサポートされています。

### アカウントレベルと組織レベルのガードレール適用

Amazon Bedrock の **Guardrails enforcements** は、呼び出し側がすべての API 呼び出しでガードレール ID を渡す必要なく、指定したガードレールを Bedrock サービス層ですべてのモデル呼び出しに自動的に適用することで、オーケストレーションとバイパスの問題を解決します。

- **アカウントレベルの適用**: 単一アカウントにおいて、リージョンごとに `PutEnforcedGuardrailConfiguration` で設定されます（`ListEnforcedGuardrailsConfiguration` で確認できます）。
- **組織レベルの適用**: AWS Organizations の管理アカウントから、`BEDROCK_POLICY` の宣言型ポリシータイプ（`EnablePolicyType`、`CreatePolicy`、`AttachPolicy`）を使って一元管理されます。アタッチ先は組織のルート、OU、または個別のアカウントです。適用したいすべてのリージョンでガードレールと数値のバージョンを作成し、組織またはメンバーアカウントに `bedrock:ApplyGuardrail` を付与するリソースベースのポリシーをガードレールにアタッチし、メンバーアカウントの IAM ロールに、管理アカウントのガードレールに対する `bedrock:ApplyGuardrail` の権限を付与する必要があります。

ポリシーが両方向でどのように組み合わさるかを理解してください。

- **階層間の多層防御（和集合）**: 1 つのリクエストに、組織で適用されたガードレール、アカウントで適用されたガードレール、アプリケーションが指定したガードレールがすべて存在する場合、3 つすべてが実行時に実行されます。その実質的な効果は**和集合**であり、重複するポリシーについては最も厳格な制御が優先されます。クォータの消費は、適用された各ガードレールの ARN ごとに計算されます（例: 1,000 文字を 3 つのガードレールで評価すると、ガードレールごと、セーフガードごとに 3 テキストユニットを消費します）。
- **Organizations における複数の `BEDROCK_POLICY` のアタッチ（継承であり、和集合ではない）**: `BEDROCK_POLICY` は SCP ではなく宣言型ポリシータイプであるため、ルートと OU の両方に別々の `BEDROCK_POLICY` をアタッチすると、宣言型の継承演算子（`@@assign` など）によって、アカウントごとに 1 つの有効なポリシーに解決されます。両方が同時に適用されると想定しないでください。任意のアカウントで勝つガードレールは、`DescribeEffectivePolicy` を呼び出して確認してください。

適用の設定には、運用上の予期しない事態を防ぐための 2 つの制御があります。第一に、**選択的なコンテンツガード**では、`system` と `messages` を `comprehensive`（より安全なデフォルト。呼び出し元の入力タグに関係なくすべてを評価）または `selective`（呼び出し元のガードコンテンツタグを尊重。タグがない場合、`system` は評価をスキップし、`messages` はすべてのコンテンツを評価）のいずれかに設定します。第二に、**モデルの適用**では、`included_models`（特定の ID または `ALL`）と `excluded_models` を使って例外（埋め込みモデルなど）を設定します。モデルが両方のリストに現れる場合は、除外が優先されます。最後に、**Automated Reasoning ポリシーを適用対象のガードレールに決して含めないでください**。ガードレールの適用ではサポートされておらず、実行時の障害の原因になります。

### 適用の仕組みの比較

| 仕組み | 適用範囲 | `InvokeAgent` / `RetrieveAndGenerate` で動作するか | 呼び出し元の入力タグによるバイパスを防ぐか | 複数のポリシーがどう組み合わさるか |
|---|---|---|---|---|
| IAM `bedrock:GuardrailIdentifier` | 単一の IAM ユーザーまたはロール | いいえ（内部の `InvokeModel` 呼び出しが失敗します） | いいえ（プロンプトタグで入力チェックをスキップできます。出力は常に実行されます） | 標準の IAM の Allow と明示的な Deny |
| アカウントレベルの適用 | リージョンごとの 1 つの AWS アカウント | はい（Bedrock が自動的に適用します） | `selective_content_guarding` が `comprehensive` の場合は、はい | 組織およびリクエストのガードレールとの和集合 |
| 組織の `BEDROCK_POLICY` | ルート、OU、または Organizations 内のアカウント | はい（`ApplyGuardrail` のリソースと IAM ポリシーが必要です） | `selective_content_guarding` が `comprehensive` の場合は、はい | 継承によって 1 つの組織ポリシーに解決されます。アカウントおよびリクエストとの和集合 |
| サービスコントロールポリシー（SCP） | Organizations 内のメンバーアカウント | API の権限を制御します。ガードレールは注入しません | `DeleteGuardrail` や未承認の API を拒否できます | ルートからアカウントまでの論理積 |

### AWS Organizations のサービスコントロールポリシー（SCP）

**サービスコントロールポリシー（SCP）**は、すべての機能が有効な組織（一括請求のみではない）内のメンバーアカウント全体で、**権限のガードレール**として機能します。SCP が権限を**付与することは決してありません**。代わりに、利用可能な最大の権限を定義します。メンバーアカウント内の IAM プリンシパルの実効権限は、SCP、リソースコントロールポリシー（RCP）、権限の境界、およびアイデンティティベースまたはリソースベースのポリシーの**論理積**に等しくなります。メンバーアカウントが `AdministratorAccess` をアタッチしていても、Allow の SCP に含まれていないアクション、または SCP によって明示的に拒否されたアクションは、メンバーアカウントのルートユーザーを含めてブロックされます。

試験のために知っておくべき 4 つの重要な SCP の境界があります。

- **管理アカウントの除外**: SCP は管理アカウントのユーザーやロールを決して制限しません。ただし、委任された管理者として指定されたメンバーアカウントには適用されます。
- **サービスリンクロールと外部のプリンシパル**: SCP はサービスリンクロールを制限できません。また、リソースベースのポリシーを介してリソースにアクセスする、組織外の外部アカウントも制限しません。
- **テストと `FullAWSAccess`**: まずステージング OU でテストせずに、新しい SCP を組織のルートに直接アタッチしないでください。また、明示的な許可リストで置き換えない限り `FullAWSAccess` を削除しないでください。削除すると、すべてのメンバーアカウントの AWS 呼び出しが失敗します。IAM のサービス最終アクセスデータと CloudTrail を使って、最小権限の SCP を精緻化してください。
- **`BEDROCK_POLICY` の補完**: SCP を使って、メンバーアカウントが `PutModelInvocationLoggingConfiguration` を無効にすること、アカウントレベルの適用を削除すること、未承認のリージョンを呼び出すこと、または `bedrock:DataRetentionMode` を変更することを防いでください。

## 実際の仕組み

管理アカウントで `BEDROCK_POLICY` ポリシータイプを有効にし、`us-east-1` のすべてのモデルで（埋め込みモデルを除き）全社ガードレールのバージョン `1` を適用する組織レベルのガードレールポリシーをアタッチします。同時に、呼び出し元が入力タグでプロンプトフィルタリングを回避できないように、`messages` には `comprehensive` のガードを適用します。

```json
{
  "bedrock": {
    "guardrail_inference": {
      "us-east-1": {
        "config_1": {
          "identifier": {
            "@@assign": "arn:aws:bedrock:us-east-1:111122223333:guardrail/corp-baseline-id:1"
          },
          "selective_content_guarding": {
            "system": {
              "@@assign": "selective"
            },
            "messages": {
              "@@assign": "comprehensive"
            }
          },
          "model_enforcement": {
            "included_models": {
              "@@assign": [
                "ALL"
              ]
            },
            "excluded_models": {
              "@@assign": [
                "amazon.titan-embed-text-v2:0",
                "cohere.embed-english-v3"
              ]
            }
          }
        }
      }
    }
  }
}
```

`InvokeModel` を直接呼び出し、IAM レイヤーで単一の数値のガードレールバージョンに固定する必要があるスタンドアロンのアプリケーションロールでは、`bedrock:GuardrailIdentifier` に対する `StringEquals` と `StringNotEquals` を組み合わせます。

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "InvokeFoundationModelStatement1",
      "Effect": "Allow",
      "Action": [
        "bedrock:InvokeModel",
        "bedrock:InvokeModelWithResponseStream"
      ],
      "Resource": [
        "arn:aws:bedrock:us-east-1::foundation-model/*"
      ],
      "Condition": {
        "StringEquals": {
          "bedrock:GuardrailIdentifier": "arn:aws:bedrock:us-east-1:111122223333:guardrail/corp-baseline-id:1"
        }
      }
    },
    {
      "Sid": "InvokeFoundationModelStatement2",
      "Effect": "Deny",
      "Action": [
        "bedrock:InvokeModel",
        "bedrock:InvokeModelWithResponseStream"
      ],
      "Resource": [
        "arn:aws:bedrock:us-east-1::foundation-model/*"
      ],
      "Condition": {
        "StringNotEquals": {
          "bedrock:GuardrailIdentifier": "arn:aws:bedrock:us-east-1:111122223333:guardrail/corp-baseline-id:1"
        }
      }
    },
    {
      "Sid": "ApplyGuardrail",
      "Effect": "Allow",
      "Action": [
        "bedrock:ApplyGuardrail"
      ],
      "Resource": [
        "arn:aws:bedrock:us-east-1:111122223333:guardrail/corp-baseline-id"
      ]
    }
  ]
}
```

`BEDROCK_POLICY` をアタッチした後は、メンバーアカウントから `DescribeEffectivePolicy` で勝っているポリシーを確認し、管理アカウントのガードレールのリソースベースのポリシーと、メンバーアカウントのロールの両方に `ApplyGuardrail` の権限があることを確認してください。

:::predict 証拠: member アカウントは組織の Bedrock ポリシーを継承していますが、チームはどのポリシーが有効か、またアプリケーションがガードレールを呼び出せるかを確認できません。管理者は何を検証すべきですか。
member アカウントから DescribeEffectivePolicy を呼び出し、解決済みのポリシーを確認します。member ロールに必要な ApplyGuardrail 権限があり、ガードレールリソースポリシーが member アカウントを許可しているか調べます。enforcement を前提にする前に、許可された non-production リクエストで検証します。
:::

```oca-lab
{
  "id": "policy-resolution",
  "type": "branch",
  "title": "継承されたポリシーを検証する",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "member アカウントは Bedrock ポリシーを継承していますが、アプリケーションからガードレール call が拒否されたと報告されました。管理者が最初に調べるべきことは何ですか。",
      "choices": [
        {
          "label": "DescribeEffectivePolicy を確認し、ロールとガードレールリソースの権限を検証します。",
          "verdict": "best",
          "outcome": "チームはポリシーの解決結果と認可 failure を切り分けられます。",
          "explain": "effective ポリシーと権限は別々に確認します。",
          "next": "second"
        },
        {
          "label": "解決済みポリシーを確認せず、組織ポリシーを追加で適用します。",
          "verdict": "avoid",
          "outcome": "effective result と拒否の原因が分からないままです。",
          "explain": "ポリシーの適用先を変更する前に、継承された結果を確認します。"
        }
      ]
    },
    "second": {
      "prompt": "effective ポリシーは正しいものの、ロールに ApplyGuardrail 権限がありません。次に何をすべきですか。",
      "choices": [
        {
          "label": "必要な範囲に限定した権限を付与し、許可された test リクエストで検証します。",
          "verdict": "best",
          "outcome": "検証後、アプリケーションは意図したガードレールを利用できます。",
          "explain": "ロールに権限が必要で、リソースポリシーも call を許可する必要があります。",
          "next": ""
        },
        {
          "label": "アプリケーションのリクエストを成功させるため、ガードレールを無効にします。",
          "verdict": "avoid",
          "outcome": "意図した control が取り除かれます。",
          "explain": "承認済みガードレールを維持したまま認可を解決します。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **適用されたガードレールに Automated Reasoning ポリシーを含めること**: 適用されたガードレールは Automated Reasoning ポリシーをサポートしておらず、アタッチされていると実行時に失敗します。
- **エージェントまたはナレッジベースのロールに `bedrock:GuardrailIdentifier` の IAM 条件を使用すること**: `RetrieveAndGenerate`、`InvokeAgent`、`InvokeInlineAgent` は、ガードレールを付与せずに内部の `InvokeModel` 呼び出しを行うため、`AccessDenied` エラーが発生します。
- **Organizations の 2 つの `BEDROCK_POLICY` のアタッチが両方とも実行されると想定すること**: 組織、アカウント、リクエストの階層的なガードレール（和集合を形成する）とは異なり、親と子の `BEDROCK_POLICY` ドキュメントは継承によって 1 つの有効なポリシーに解決されます。`DescribeEffectivePolicy` で確認してください。
- **メンバーの IAM またはリソースベースの `bedrock:ApplyGuardrail` 権限を忘れること**: 管理アカウントのガードレールがクロスアカウントのアクセスを許可し、かつメンバーのロールが `bedrock:ApplyGuardrail` を許可していない限り、組織レベルの適用は実行時に失敗します。
- **SCP が管理アカウントやサービスリンクロールを制限すると期待すること**: SCP はメンバーアカウント（委任された管理者を含む）のみを制限し、管理アカウントやサービスリンクロールには決して適用されません。
:::

:::exam-lens 試験のポイント
- **`bedrock:GuardrailIdentifier`** IAM 条件の正確な制約を把握してください。`RetrieveAndGenerate`、`InvokeAgent`、`InvokeInlineAgent` をブロックし、入力タグによるプロンプトのバイパスを許し（出力は常に実行されます）、同じ Organization 内での共有が必要です。
- **階層間の和集合**（組織、アカウント、リクエストのガードレールがすべて実行され、最も厳格なものが優先される）と、**Organization 内の `BEDROCK_POLICY` の継承**（`DescribeEffectivePolicy` で確認される 1 つのポリシーに解決される）の違いを把握してください。
- **`selective_content_guarding`**（デフォルトの `comprehensive` は呼び出し元の入力タグによるバイパスを防ぎ、`selective` はタグを尊重する）と、**`model_enforcement`**（除外されたモデルは、含まれるモデルより優先される）を把握してください。
- **`CreateGuardrailVersion`** による不変の数値バージョンと、変更可能な `DRAFT` の違い、そして適用されたガードレールに対する `DeleteGuardrail` の保護を把握してください。
- **SCP の基礎**を把握してください。権限のガードレール（権限を決して付与しない）、論理積、管理アカウントとサービスリンクロールの除外、ルートにアタッチする前のステージング OU でのテストです。
:::

## まとめ

- `CreateGuardrailVersion` で作成された不変の数値のガードレールバージョンは、適用済みの設定における本番環境のずれや改ざんを防ぎます。
- `bedrock:GuardrailIdentifier` の IAM 条件は、直接の `InvokeModel` と `Converse` の呼び出しでガードレールの使用を強制しますが、`RetrieveAndGenerate` と `InvokeAgent` では失敗します。
- アカウントレベル（`PutEnforcedGuardrailConfiguration`）と組織レベル（`BEDROCK_POLICY`）の適用は、実行時にガードレールを自動的に適用します（Automated Reasoning ポリシーは除きます）。
- 組織、アカウント、リクエストの階層的なガードレールは和集合として組み合わさりますが、複数の `BEDROCK_POLICY` のアタッチは宣言型の継承によって解決されます。
- サービスコントロールポリシーは、メンバーアカウント（管理アカウントとサービスリンクロールを除く）全体の最大権限の境界を適用し、`BEDROCK_POLICY` のガバナンスを補完します。
