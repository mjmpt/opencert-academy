---
id: aip-l-4.1b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-4.1
lang: ja
title: 'コストの追跡と配分: 推論プロファイル、Provisioned Throughput、サービス階層'
summary: アプリケーション推論プロファイルとコスト配分タグで Bedrock の支出を帰属させ、タグ付けのベストプラクティスを徹底し、Provisioned Throughput の規模を決め、サービス階層を選択する方法を解説します。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/cost-mgmt-application-inference-profiles.html
  title: Application inference profiles
  checked: 2026-12-06
  expect:
  - cost allocation tags
  - aggregated billed dollars
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/cost-mgmt-best-practices.html
  title: Best practices for cost attribution
  checked: 2026-12-06
  expect:
  - low-cardinality keys
  - shared client wrapper
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-profiles.html
  title: Set up a model invocation resource using inference profiles
  checked: 2026-12-06
  expect:
  - predefined in Amazon Bedrock
  - Application inference profiles
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prov-throughput.html
  title: Increase model invocation capacity with Provisioned Throughput in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - Model Units
  - commitment term
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/service-tiers-inference.html
  title: Service tiers for optimizing performance and cost
  checked: 2026-12-06
  expect:
  - Reserved Tier
  - where ResolvedServiceTier shows the actual tier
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
ある企業のプラットフォームグループは、財務、法務、カスタマーサポートのチーム向けに、Amazon Bedrock 上で共有の生成 AI サービスを提供しています。財務部門は、毎月の Bedrock の請求書が区別のない 1 つの合計額しか示さず、チャージバックができないと不満を述べています。一方で、チームごとにリクエストへのタグ付けがばらばらで、ある開発者が誤って顧客のメールアドレスをセッションタグに入れてしまいました。プラットフォームアーキテクトは、固定の容量を Provisioned Throughput や Reserved サービス階層で確保するタイミングと、バックグラウンドジョブを Flex 階層にルーティングするタイミングを決める必要があります。正確なコスト配分、一元化されたタグ付けのガバナンス、ワークロードに合った容量階層を実装しなければなりません。
:::

## 押さえておくべきこと

### システム定義の推論プロファイルとアプリケーション推論プロファイル

Amazon Bedrock の推論プロファイルは、基盤モデルと、リクエストをルーティングできる 1 つ以上の AWS リージョンを定義します。Bedrock には 2 種類があります。

- **クロスリージョン（システム定義）の推論プロファイル。** AWS が管理する事前定義のプロファイルで、容量と可用性のために複数のリージョンにまたがります。
- **アプリケーション推論プロファイル（AIP）。** 1 つのリージョンのモデル（リージョンの基盤モデルを参照）または複数のリージョンにまたがるモデル（システム定義のクロスリージョン推論プロファイルを参照）について、コストと使用量のメトリクスを追跡するために作成されるユーザー作成のリソースです。

`InvokeModel`、`InvokeModelWithResponseStream`、`Converse`、`ConverseStream`、ナレッジベースの生成と解析、モデル評価ジョブ、Prompt Management、Bedrock Flows では、`modelId` に推論プロファイルの ARN を渡せます。料金は、常に推論プロファイルを呼び出したリージョンにおけるモデルの価格で計算されます。

### アプリケーション推論プロファイルによるコストの配分

アプリケーション推論プロファイルを使うと、`bedrock-runtime` のワークロード（`InvokeModel`、`Converse`、`Chat Completions`）に AWS のコスト配分タグを付与できるため、請求額が日単位、使用タイプ単位の粒度で AWS Cost Explorer と AWS Cost and Usage Reports（従来の CUR と CUR 2.0）に反映されます。AIP を作成してタグを付けたら、AWS Billing and Cost Management コンソールの「Cost allocation tags」でそれらのタグキーを有効化する必要があります。有効化は遡って適用されず、レポートにタグが現れるまで最大 24 時間かかることがあります。

AIP については、2 つの重要なアーキテクチャ上の制約に注意してください。

- **API の互換性。** アプリケーション推論プロファイルは、どちらのエンドポイント（`bedrock-runtime` または `bedrock-mantle`）でも `Responses` および `Chat Completions` API ではサポートされていません。これらの API に AIP を渡すと、HTTP 400 エラーで失敗します。`bedrock-mantle` ではプロジェクトを使うか、代わりに IAM プリンシパルによる帰属とリクエストごとのメタデータタグ付けを使ってください。システム、地域、グローバルの推論プロファイルは、これらの API で通常どおり動作します。
- **プロファイルの増殖。** 各 AIP は特定の 1 つのモデルに紐付くため、モデル、チーム、タグセットのユニークな組み合わせごとに、個別のプロファイルが必要になります。新しいモデルバージョンがリリースされるたびに、プロファイル数は増えていきます。AWS は、柔軟性のためにプロジェクトを使うこと、AIP をユーザーごとではなくチームまたはコストセンターのレベルでタグ付けすること、そしてユーザーレベルの請求には IAM プリンシパルによる帰属を、プロンプトごとのトークン数にはリクエストのメタデータを組み合わせることを推奨しています。

### コスト帰属のベストプラクティス

多数のチームにまたがって正確にチャージバックするには、それぞれの仕組みを適切な問いに対応させ、タグを一元的に徹底する必要があります。

- **適切なシグナルを選ぶ。** 請求額でユーザーごと、またはチームごとの金額を知るには IAM プリンシパルによる帰属を、アプリケーションごとの金額を知るには（`bedrock-runtime` では）AIP を、または（`bedrock-mantle` では）プロジェクトとワークスペースを使います。プロンプトごとのトークン数には、モデル呼び出しログとリクエストごとのメタデータタグ付けを使います。ネイティブの請求タグと呼び出しログのメタデータを組み合わせ、ログベースのレート見積もりを定期的に CUR と照合してください。
- **低カーディナリティのタグを設計する。** リソースタグと IAM プリンシパルタグは、`team`、`environment`（`production`、`staging`、`development`）、`feature`、`application`、`costCenter` のような、安定した統制された語彙のキーのために予約してください。セッション ID、トレース ID、実験 ID のような高カーディナリティの値は `requestMetadata` にだけ入れ、コスト配分タグの空間を肥大化させないようにしてください。
- **共有ゲートウェイでタグを徹底する。** `requestMetadata` とセッションタグはオプトインであり、Bedrock はタグのない呼び出しを拒否しないため、共有のクライアントラッパーまたは LLM ゲートウェイの内部でこれらを注入してください。SCP または IAM ポリシーを使って、Bedrock への直接アクセスを制限し、すべてのトラフィックがゲートウェイを通るようにします。ゲートウェイが `RoleSessionName` またはセッションタグを使って、ユーザーやテナントごとに IAM ロールを再度引き受ける場合は、AWS STS のレート制限に達しないように、STS の認証情報をセッションの有効期間の間キャッシュしてください。
- **機微なデータを保護し、上限を守る。** PII（メールアドレスなど）、認証情報、規制対象のデータを、`requestMetadata`（呼び出しログに入る）やセッションタグ（CUR 2.0 に表示される）に入れることは決してしないでください。代わりに、ハッシュ化された内部のユーザー ID を使ってください。上限を守ってください。`requestMetadata` はリクエストあたり 16 エントリまで（キーと値はそれぞれ 256 文字まで）、IAM プリンシパルのタグは最大 50 個までです。

### Provisioned Throughput とオンデマンドの容量の比較

Provisioned Throughput は、モデルユニット（MU）で測定される専用のモデル容量を確保します。各 MU は、選択したモデルについて、特定の入力トークン毎分と出力トークン毎分のスループットレートを保証します。課金は、モデル、MU の数、コミットメント期間に基づいて 1 時間単位で行われます。

- **コミットメントなし。** いつでも Provisioned Throughput を削除できますが、最も高い時間単価を支払います。
- **1 か月または 6 か月。** コミットメント期間が終わるまで削除できません。その代わり、期間が長いほど時間単価の割引が大きくなります。

課金は、Provisioned Throughput のリソースが削除されるまで継続的に行われます。容量を保証するために Provisioned Throughput が任意であるベースモデルとは異なり、カスタマイズされたモデルは推論を実行するために Provisioned Throughput が必要です（時間単価は、カスタマイズ元のベースモデルと同じです）。また、推論プロファイルは Provisioned Throughput をサポートしていないことにも注意してください。財務的には、Provisioned Throughput がオンデマンドより有利になるのは、継続的で安定したトークンの利用が MU を十分に稼働させ、割引された固定の時間料金が、同等のオンデマンドのトークン支出を下回る場合だけです。バーストが多い、または稼働率の低いワークロードでは、遊休の MU によって損をします。

### Bedrock のサービス階層によるコストと可用性の最適化

Amazon Bedrock は、任意のリクエストパラメーター `service_tier`（`Converse` では `serviceTier`）で制御される 4 つのサービス階層を提供しています。

- **Reserved 階層。** ミッションクリティカルなワークロード向けに、99.5% の稼働率を目標とする、独立した優先容量を確保します。スロットリングは一切許容されません。課金は、1 か月または 3 か月のコミットメントで、1K TPM あたり毎月行われます（最小で入力 100,000 TPM と出力 10,000 TPM。登録や削除は AWS アカウントチームに問い合わせてください）。予約された上限を超えるトラフィックは、Standard 階層に自動的にあふれます。プロンプトキャッシングが有効な場合は、CloudWatch の `InputTokenCount` と `CacheWriteInputTokens` を合計して、Reserved の入力 TPM の規模を決めてください。
- **Priority 階層。** 標準のオンデマンドより割増料金となりますが、事前予約なしで最速の応答時間を提供します。リクエストは Standard や Flex より優先されます。
- **Standard 階層（`default`）。** 日常的に安定した性能を提供します。`service_tier` が省略された場合、または `"default"` に設定された場合は、この階層でリクエストが処理されます。
- **Flex 階層。** モデル評価、ドキュメントの要約、非同期のエージェントワークフローなど、処理時間が長くても問題ないワークロード向けに、料金の割引を提供します。

`priority`、`default`、`flex` を使うリクエストは、モデルのオンデマンドのクォータを共有します。一方、`reserved` の容量は独自に割り当てられた枠を持ちます。API のレスポンス、CloudTrail のイベント、CloudWatch のメトリクス（`ModelId`、`ServiceTier`、`ResolvedServiceTier`）で、各リクエストが実際にどの階層で処理されたかを確認できます。

## 実際の仕組み

一元化されたゲートウェイのラッパーは、アプリケーション推論プロファイルの ARN を指定し、低カーディナリティと高カーディナリティの `requestMetadata` を（PII を含めずに）付与し、ワークロードの種類ごとに `serviceTier` を選択することで、`bedrock-runtime` でのチームごとの一貫した帰属を徹底します。

```python
import boto3

AIP_ARN = "arn:aws:bedrock:us-east-1:111122223333:inference-profile/my-team-profile"
bedrock_runtime = boto3.client("bedrock-runtime", region_name="us-east-1")


def invoke_governed(prompt_text, team_name, trace_id, workload_priority="default"):
    # Valid serviceTier values: reserved, priority, default, flex
    response = bedrock_runtime.converse(
        modelId=AIP_ARN,
        messages=[{"role": "user", "content": [{"text": prompt_text}]}],
        serviceTier={"type": workload_priority},
        requestMetadata={
            "team": team_name,
            "environment": "production",
            "trace_id": trace_id,
        },
    )
    return {
        "text": response["output"]["message"]["content"][0]["text"],
        "usage": response["usage"],
        "served_tier": response.get("serviceTier"),
    }


summary = invoke_governed(
    prompt_text="Summarize quarterly compliance ticket trends.",
    team_name="risk-analytics",
    trace_id="trace-88412",
    workload_priority="flex",
)
print(summary["usage"], summary["served_tier"])
```

アプリケーション推論プロファイルは、チームごとの日次の請求額を Cost Explorer と CUR 2.0 に届けます。一方、`requestMetadata` は `trace_id` を呼び出しログに送るため、Cost Explorer のタグのカーディナリティを汚すことなく、呼び出しごとのデバッグとコストのモデリングができます。

### Bedrock の容量とコスト帰属の選択肢の比較

| 選択肢 | 課金とコミットメント | クォータの挙動 | 最適な用途 |
|---|---|---|---|
| Standard 階層（`default`） | トークン単位の従量課金、コミットメントなし | オンデマンドのクォータを共有 | 日常的な対話型のタスクや定型的なタスク |
| Flex 階層（`flex`） | トークン単位の割引価格、コミットメントなし | オンデマンドのクォータを共有 | 遅延を許容できる要約、評価、エージェント |
| Priority 階層（`priority`） | トークン単位の割増価格、コミットメントなし | オンデマンドのクォータを共有 | 最優先の処理が必要な顧客向けのバースト |
| Reserved 階層（`reserved`） | 1K TPM あたり毎月、1 か月または 3 か月 | 独立した予約枠。Standard にあふれる | 稼働率 99.5% の目標を必要とするミッションクリティカルなアプリ |
| Provisioned Throughput | MU あたり 1 時間単位、コミットメントなし / 1 か月 / 6 か月 | 専用の固定 MU 容量 | 継続的に高い利用率のトラフィック、またはカスタムモデル |

:::predict チームの月次レポートでは、コスト配分タグを有効にした後にコストが急増しています。しかし、タグを有効にしたのは昨日で、レポートは前月分です。タグによって過去の料金も再分類されると考えるべきですか？
いいえ。タグの有効化は遡及適用されず、Cost Explorer と CUR に反映されるまで最大 24 時間かかることがあります。前の期間の記録はそのまま保持し、タグが有効であることを確認してください。レポートの反映待ち時間後にタグ付き使用量を評価してから、コストについて判断してください。
:::

:::warning よくある落とし穴
- **アプリケーション推論プロファイルの ARN を `Responses` または `Chat Completions` に渡すこと。** どちらの API も、どちらのエンドポイントでも AIP を HTTP 400 で拒否します。代わりに、`bedrock-mantle` のプロジェクトか、IAM プリンシパルによる帰属を使ってください。
- **コスト配分タグを有効化した後、過去のコストが表示されるのを待つこと。** タグの有効化は遡って適用されず、Cost Explorer と CUR に表示されるまで最大 24 時間かかります。
- **リソースタグやセッションタグにユーザーのメールアドレスや高カーディナリティのトレース ID を入れること。** メールアドレスは PII を CUR 2.0 と呼び出しログに漏らし、高カーディナリティのタグは請求分析の性能を低下させます。ハッシュ化された ID を使い、トレース ID は `requestMetadata` に入れてください。
- **プロンプトキャッシングが有効な場合に、Reserved 階層の TPM を過小に見積もること。** トークンのクォータの消費には `InputTokenCount` と `CacheWriteInputTokens` の両方が含まれるため、予約の規模を決める前に、両方の CloudWatch メトリクスを合計する必要があります。
- **Provisioned Throughput がクロスリージョンの推論プロファイルで動作すると想定すること。** 推論プロファイルは Provisioned Throughput をサポートしておらず、Provisioned Throughput は明示的に削除されるまで時間単位で課金され続けます。
:::

:::exam-lens 試験のポイント
- アプリケーション推論プロファイル（`InvokeModel` と `Converse` のモデル固有のコスト配分タグ、日次の CUR と Cost Explorer の金額粒度）と、`requestMetadata`（呼び出しログにおける呼び出しごとのトークン粒度、16 キーの上限）を区別してください。
- ゲートウェイによる帰属のベストプラクティスを把握してください。SCP や IAM の制御の背後にある共有ラッパーでタグを徹底し、STS のスロットリングを避けるためにユーザーごとに STS の引き受けロールの認証情報をキャッシュします。
- Provisioned Throughput（MU 単位の時間課金、コミットメントなし / 1 か月 / 6 か月、カスタムモデルでは必須）と、Reserved サービス階層（TPM 単位の毎月課金、入力 100K / 出力 10K の最小値、1 か月 / 3 か月のコミットメント、Standard への自動あふれ）を比較してください。
- `service_tier` のオプション（`reserved`、`priority`、`default`、`flex`）を理解し、CloudWatch の `ResolvedServiceTier` が実際に実行された階層をどのように追跡するかを把握してください。
:::

## まとめ

- アプリケーション推論プロファイルは、`InvokeModel` と `Converse` について、単一リージョンまたはクロスリージョンのモデルにコスト配分タグを付与し、日次の集計額を Cost Explorer と CUR 2.0 に届けます。
- 効果的なガバナンスは、低カーディナリティの請求タグと、PII を含めず共有ラッパーやゲートウェイで一元的に付与される高カーディナリティの `requestMetadata` を組み合わせます。
- Provisioned Throughput は、安定したワークロードとカスタムモデルのために MU の容量を保証し、削除されるまで 1 時間単位で課金されます。
- サービス階層により、ワークロードは、共有のオンデマンドのクォータ上で価格と優先度を取引する（`priority`、`default`、`flex`）か、専用の TPM を予約し Standard への自動あふれを伴う（`reserved`）ことができます。
