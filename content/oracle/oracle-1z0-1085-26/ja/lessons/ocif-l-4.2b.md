---
id: ocif-l-4.2b
exam: oracle-1z0-1085-26
lang: ja
title: "コスト追跡のためのタグ付け、コンパートメントクォータ、およびサービスリミット"
summary: "OCI Free-Form Tags と Defined Tags でクラウド支出を整理し、Quotas でコンパートメントのリソース境界を強制し、テナンシの Service Limits を管理します。"
---

:::brief 複数チームにわたるガバナンスエスカレーション
成長中の OCI テナンシで同じ日の午後に 3 つの問題が表面化しました。共有ネットワークコンパートメントへデプロイしている 2 つのチームがプロジェクトごとに個別のコスト帰属を必要としていること、学生サンドボックスグループが誤って高価な GPU シェイプを起動したこと、そしてテナンシがリージョンの VCN または OCPU 上限に達したために本番 Kubernetes の展開が失敗したことです。これらを解決するには、**OCI Tagging**、**Compartment Quotas**、および **Service Limits** が必要です。
:::

## コスト追跡における Free-Form Tags と Defined Tags

複数のアプリケーションが 1 つのコンパートメント (`SharedCompute` や `SharedNetwork` など) を共有している場合、コンパートメント単位でコストをグループ化するだけでは、どのプロジェクトが各リソースを所有しているかを財務部門が把握できなくなります。**OCI Tagging** はクラウドリソースへ直接キーと値のメタデータを付与し、Cost Analysis、Budgets、および Cost Reports で支出を正確に切り分けられるようにします。

OCI は 2 種類のタグを提供しており、その使い分けは運用上も試験上も重要です。

1. **Free-Form Tags**: リソースの作成または更新権限を持つユーザーなら誰でも自由に入力できる、シンプルな非構造化 `key: value` 文字列 (例: `Project: Alpha`) です。スキーマ強制がないため、タイプミス (`costcenter`、`CostCenter`、`cost-center`) が請求レポートを分断してしまい、**Free-Form Tags は Budgets の Cost-Tracking として直接使用できません** (厳格なタグベース IAM ポリシーにも使えません)。
2. **Defined Tags**: 厳格な **Tag Keys** と任意の**事前定義された値のリスト** (例: `Retail`、`Payments`、`Analytics` のみを許可) を備え、**Tag Namespace** (`Finance.CostCenter` など) 内で管理されるスキーマ統制タグです。認可されたタグ管理者のみがネームスペースとキーを定義できるため、表記ゆれを防げます。特に重要な特徴は以下のとおりです。
   - Defined Tags には **Cost-Tracking Tags** としてのフラグを設定でき (テナンシあたり最大 10 個のアクティブなコスト追跡タグキー)、**Cost Analysis**、**Budgets**、および **Cost Reports** に専用のフィルタおよびグループ化列として表示されます。
   - **Tag Defaults** を設定すると、コンパートメント内で誰かがリソースを作成するたびに必須の定義タグ (作成者追跡用の `${iam.principal.name}` のような動的変数を含む) を自動的に適用できます。

| タグ付け機能 | Free-Form Tags | Defined Tags |
|---|---|---|
| **スキーマとネームスペース** | なし (非構造化テキスト) | **Tag Namespace** (`Namespace.Key`) 内で管理 |
| **許可値の検証** | なし (タイプミスの可能性あり) | 事前定義リストと Tag Defaults をサポート |
| **IAM アクセス制御** | リソース更新権限に連動 | ネームスペース管理とタグ適用で IAM 権限を分離可能 |
| **Cost-Tracking Tags と Budgets** | コスト追跡タグとしては非対応 | **対応** (Cost Analysis および Budgets 向けに Cost-Tracking Tag として指定可能) |
| **Tag Defaults (作成時の自動適用)** | 不可 | **可能** (コンパートメントごとにタグを自動強制) |

## Service Limits と Compartment Quotas

OCI におけるリソースのプロビジョニングは、2 つの補完的な境界によって統制されています。**Service Limits** (Oracle がテナンシに対して課す上限) と **Compartment Quotas** (自社のテナンシ管理者が特定のコンパートメントに対して課す上限) です。

- **Service Limits**: Oracle がテナンシごとに (リージョン単位またはアベイラビリティドメイン単位で) 割り当てるデフォルトの最大リソース数です。たとえば、リージョンあたりの VCN 最大数、AD あたりの `VM.Standard.E5.Flex` OCPU 最大数、Object Storage バケット最大数などが該当します。Service Limits は Oracle の共有キャパシティと、自動化の暴走による顧客側の被害の両方を保護します。正当な本番ワークロードでより高いキャパシティが必要になった場合、管理者は **Governance & Administration -> Tenancy Management -> Limits, Quotas and Usage** で現在の使用状況を確認し、Oracle Support へ **Service Limit Increase** リクエストを送信します。
- **Compartment Quotas**: 特定の**コンパートメント**がテナンシの Service Limit のうちどれだけ消費できるかを制限するために、**テナンシ管理者**がポリシー風のステートメントとして記述するハードなリソース数上限です。Compartment Quotas では 3 つのステートメントアクションを使用できます。
  1. **`set`**: コンパートメント内のリソースに対する最大数を設定します (例: `set compute-core quota standard-e5-core-count to 10 in compartment DevSandbox`)。
  2. **`unset`**: 特定のクォータ制限を解除します。
  3. **`zero`**: そのコンパートメント内での特定リソースタイプのプロビジョニングを完全にブロックします (例: `zero compute-core quota gpu-a10-count in compartment DevSandbox`)。

**Compartment Quotas** と **Budgets** の違いに注目してください。Budget は金額を監視してメール警告を送るのに対し、Compartment Quota は認可されていない GPU や過剰サイズのデータベースが作成される*前*に API リクエストをブロックします。

## Quota ポリシーと Tag Defaults の連携

大規模テナンシでは、**Tag Defaults** と **Compartment Quotas** がすべての新しいプロジェクトコンパートメント内で自動化されたガードレールのペアとして機能します。

1. **Tag Defaults が説明責任を強制する**: 管理者が子コンパートメント (`ProjectAlpha`) を作成する際、`Finance.CostCenter = Alpha` および `Operations.Owner = ${iam.principal.name}` を必須とする Tag Default をアタッチします。エンジニアがタグを指定せずに Terraform や CLI で Compute VM を起動しても、OCI が作成時に両方の Defined Tags を自動挿入するため、タグ付けされていない支出が Cost Analysis に漏れ出すことがありません。
2. **Compartment Quotas が技術的境界を強制する**: Tag Default と併せて、テナンシ管理者は `ProjectAlpha` にスコープした Quota ポリシーを記述し、標準 Compute OCPU に上限を設け (`set compute-core quota standard-e5-core-count to 16 in compartment ProjectAlpha`)、高価な GPU や Bare Metal シェイプをゼロにし (`zero compute-core quota ...`)、Block Volume ストレージを制限します (`set block-storage quota total-storage-gb to 2000 in compartment ProjectAlpha`)。
3. **テナンシの Service Limits が保護される**: `ProjectAlpha` は自身の Quota を超えて消費できないため、サンドボックスチームがテナンシ共有のリージョン Service Limits を枯渇させて兄弟コンパートメントの本番オートスケーリングプールを誤って阻害する事態を防げます。

管理者は大規模な切り替えを計画する前に、OCI コンソールまたは CLI を使用して、テナンシの Service Limits に対する現在のリージョン使用状況を確認できます。

```bash
# AD-1 における現在の Compute サービスリミット値とリージョン使用状況を確認する
oci limits value list \
  --compartment-id ocid1.tenancy.oc1..exampletenancy \
  --service-name compute \
  --availability-domain "Uocm:PHX-AD-1" \
  --output table
```

:::exam-lens Service Limits、Compartment Quotas、Budgets の比較
`ocif-4.2` に向けて、これら 3 つのガバナンス制御を明確に区別してください。
- **テナンシが Oracle のデフォルトリージョン上限に達した** (例: `ServiceLimitExceeded`) → Oracle へ **Service Limit Increase** を申請する。
- **管理者が `DevSandbox` 内で開発者が GPU シェイプや 8 OCPU 超を作成するのをブロックしたい** → **Compartment Quota** (`zero` または `set`) を作成する。
- **財務部門が `DevSandbox` の支出が $500 の 80% に達したときにメールアラートを受け取りたい** → **OCI Budget** を作成する。
:::

## 対話型判断ラボ: タグ付け、クォータ、およびリミットのガバナンス

以下の 3 つのガバナンスエスカレーションを順に確認し、各チケットを解決する正確な OCI 制御を選択してください。

```oca-lab
{
  "id": "ocif-l-4-2b-governance-branch",
  "type": "branch",
  "title": "タグ付け、クォータ、およびサービスリミットのガバナンスチケット解決",
  "prompt": "コスト帰属、サンドボックスのガードレール、およびリージョン容量制限に必要な正確な OCI ガバナンス制御を選択してください。",
  "trademark": "Oracle Cloud Infrastructure のドキュメントに基づくローカル演習例です。Oracle および Oracle Cloud Infrastructure は、Oracle および/またはその関連会社の商標または登録商標です。OpenCert Academy は Oracle との提携関係になく、推奨も受けていません。",
  "start": "g1",
  "nodes": {
    "g1": {
      "prompt": "チケット 1: 財務部門は、'cost-center' や 'CostCtr' といったタイプミスを防ぎつつ、共有コンパートメント横断で CostCenter ごとの信頼性の高い Cost Analysis フィルタリングと Budget アラートを必要としています。",
      "choices": [
        {
          "label": "事前定義された許可値を持つ Defined Tag ネームスペース (Finance.CostCenter) を作成し、Cost-Tracking Tag としてマークして、コンパートメントに Tag Default をアタッチする",
          "next": "g2",
          "verdict": "best",
          "outcome": "自動デフォルト適用を伴うスキーマ強制型のコスト帰属を実現",
          "explain": "Defined Tags はタイプミスを防ぎ、自動適用のための Tag Defaults をサポートし、Cost Analysis と Budgets の Cost-Tracking Tags として直接連携します。"
        },
        {
          "label": "開発者に各 VM へ CostCenter という名前の Free-Form Tag を手入力するよう指示する",
          "next": "g2",
          "verdict": "avoid",
          "outcome": "タイプミスが起きやすく Cost-Tracking Tag として使用できない",
          "explain": "Free-Form Tags にはスキーマ強制がなく、Budgets 用の Cost-Tracking Tags として機能しません。"
        },
        {
          "label": "Compartment Quota を使用して CostCenter ラベルを強制する",
          "next": "g2",
          "verdict": "avoid",
          "outcome": "Quotas はメタデータタグではなくリソース数量を制限する",
          "explain": "Compartment Quotas はコンピュートコア、VCN、ボリュームの数を制限するものであり、メタデータタグの付与は行いません。"
        }
      ]
    },
    "g2": {
      "prompt": "チケット 2: 管理者が、StudentSandbox コンパートメント内の誰も GPU インスタンスをプロビジョニングできないようにしたいと考えています。",
      "choices": [
        {
          "label": "StudentSandbox に対して GPU コア向けの 'zero' ステートメントを用いた Compartment Quota を作成する",
          "next": "g3",
          "verdict": "best",
          "outcome": "StudentSandbox での GPU 作成を API レベルでハードブロック",
          "explain": "Compartment Quota の 'zero' ステートメントは、対象コンパートメント内での GPU シェイプ起動を即座にブロックします。"
        },
        {
          "label": "StudentSandbox に $50 の OCI Budget を設定する",
          "next": "g3",
          "verdict": "avoid",
          "outcome": "金額消費後にメールアラートを送るのみで GPU をブロックしない",
          "explain": "Budgets は支出がしきい値を超えた後に通知するだけであり、API による起動を停止しません。"
        },
        {
          "label": "テナンシ全体に対してゼロへの Service Limit 引き下げリクエストを送信する",
          "next": "g3",
          "verdict": "avoid",
          "outcome": "テナンシ全体の本番コンパートメントでも GPU がブロックされてしまう",
          "explain": "Service Limits はリージョンや AD ごとにテナンシ全体へ適用されるため、StudentSandbox のみに制限を絞る場合は Compartment Quotas を使用します。"
        }
      ]
    },
    "g3": {
      "prompt": "チケット 3: フランクフルトでの本番 OKE デプロイが、そのリージョンでテナンシが Oracle のデフォルト上限である 50 個の Virtual Cloud Networks (または OCPU 上限) に達したため失敗しました。",
      "choices": [
        {
          "label": "OCI コンソールの Tenancy Limits ページから Service Limit Increase リクエストを送信する",
          "verdict": "best",
          "outcome": "テナンシ向けに Oracle が強制するリージョン上限を引き上げる",
          "explain": "テナンシ全体のリージョンまたは AD 容量リミットを引き上げられるのは、Oracle によって承認された Service Limit Increase のみです。"
        },
        {
          "label": "テナンシの Service Limit より高い値で Compartment Quota の 'set' ステートメントを記述する",
          "verdict": "avoid",
          "outcome": "Oracle の基盤 Service Limit を超えることはできない",
          "explain": "Compartment Quotas はテナンシの Service Limit 以下の範囲でコンパートメントを制限することしかできません。"
        },
        {
          "label": "月間の OCI Budget 金額を引き上げる",
          "verdict": "avoid",
          "outcome": "Budgets は技術的な容量上限を変更しない",
          "explain": "Budgets は金額ベースの支出のしきい値を追跡するものであり、技術的なリソースリミットには一切影響しません。"
        }
      ]
    }
  }
}
```

:::predict あなたのテナンシでは、`AD-1` における `VM.Standard.E5.Flex` OCPU の Service Limit が 20 です。管理者は `ProdApp` コンパートメントで最大 30 `VM.Standard.E5.Flex` OCPU を許可する Compartment Quota `set` ルールを記述しました。`ProdApp` は `AD-1` で実際にいくつの OCPU を起動できますか。
**20** OCPU のみです。**Compartment Quota** がテナンシの基盤となる **Service Limit** を超える容量を付与することは決してできません。`ProdApp` で 30 OCPU が必要な場合は、管理者がまず Oracle へ **Service Limit Increase** を申請してテナンシの上限を引き上げる必要があります。
:::

:::warning 避けるべきガバナンスの落とし穴
- **Free-Form Tags と Cost-Tracking Tags を混同すること**: 財務部門が正確なコスト配分や Budget のタグフィルタを必要とする場合は、必ず **Defined Tags** を作成してください。
- **数値上限のために Compartment Quotas ではなく IAM ポリシーを使うこと**: IAM ポリシーはグループがリソースタイプを作成*できるかどうか* (`manage instance-family`) を制御するものであり、*いくつ*の OCPU やボリュームを作成できるかは制御しません。数値上限には **Compartment Quotas** が必要です。
- **ローンチ当日まで Service Limits の確認を待つこと**: 大規模な移行やディザスタリカバリのフェイルオーバーの前には早めに **Limits, Quotas and Usage** を確認し、Oracle がより高い GPU、OCPU、または FastConnect の上限を事前に承認できるようにしてください。
:::

明確なコスト帰属のための **Defined Tags** (および Tag Defaults)、内部ガードレールのための **Compartment Quotas**、そして事前の **Service Limit** 追跡を組み合わせることで、OCI の財務および運用ガバナンスが完成します。
