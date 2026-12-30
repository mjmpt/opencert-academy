---
id: oci-l-4.2c
exam: oracle-1z0-1072-26
lang: ja
title: "OCI タグ付け、タグデフォルト、コスト追跡タグおよびタグベースアクセス制御"
summary: "フリーフォームタグと定義済みタグの違い、タグ名前空間とタグデフォルトによるガバナンスの自動化、およびタグベースアクセス制御による OCI IAM ポリシーの制限方法を解説します。"
---

:::brief コスト配分と環境ガードレールの要望
エンジニアがインスタンス作成時に `costcenter`、`Cost_Center`、`dept` といった一貫性のないキー名を独自に付けてしまうため、財務部門が共有の `Apps` コンパートメント内でクラウド支出を分離できなくなっています。同時にセキュリティ部門は、同じ共有コンパートメント内で開発チームが `dev` タグ付きのコンピュートリソースのみを管理できるようにし、`prod` リソースには一切触れられないようにしたいと考えています。構造化されたコスト追跡タグ、新規リソースへの自動作成者記録、およびタグベースアクセス制御の導入が必要です。
:::

## フリーフォームタグと定義済みタグおよびタグ名前空間

OCI では 2 種類のタグ付けモデルが提供されており、どちらを選ぶかによってスキーマ強制、コスト追跡、IAM アクセス制御の可否が決まります。

- **フリーフォームタグ (Free-form tags)**: リソースに直接添付される、検証のない単純な `key: value` メタデータ文字列です。リソースの作成または更新権限を持つ人なら誰でもフリーフォームタグを付与・編集できます。スキーマが不要で許容値の制限もできず、**コスト追跡には使用できず**、**IAM ポリシーで参照することもできません**。
- **定義済みタグ (Defined tags)**: **タグ名前空間 (tag namespace)** と **タグキー定義** によって統制される構造化タグです。`<namespace>.<key>=<value>` 形式 (例: `Operations.Environment=dev`) で適用され、付与や変更には明示的な IAM 権限 (`use tag-namespaces`) が必要であり、事前定義された値リストをサポートし、**コスト追跡タグ** として有効化でき、**タグベースアクセス制御 (TBAC)** を実現します。

| 機能 | フリーフォームタグ | 定義済みタグ |
|---|---|---|
| スキーマとタグ名前空間 | なし | コンパートメント内の **タグ名前空間** で定義 |
| 値の検証 | 自由記述テキストのみ | 自由記述テキストまたは事前定義された許容値リスト |
| 使用状況レポートでのコスト追跡 | 非対応 | 対応 (タグキーでコスト追跡フラグを有効化) |
| タグ変数 (`${iam.principal.name}`) | 非対応 | 対応 (タグデフォルト経由を含む) |
| タグベースアクセス制御 (TBAC) | 非対応 | IAM ポリシーの `where` 句で対応 |
| 編集用の専用 IAM 権限 | なし (リソース管理権限があれば誰でも編集可) | あり (`use tag-namespaces` / `manage tag-namespaces`) |

**タグ名前空間** は関連するタグキー定義をまとめるコンテナであり、コンパートメント (通常はガバナンス用コンパートメントまたはルート) 内に配置されます。タグ名前空間を新規リソースで使わなくする場合は、まず **廃止 (retire)** します。廃止された名前空間は新しいタグの付与には使用できませんが、すでにタグ付けされたリソースのメタデータは削除されるまで保持されます。廃止した名前空間は **再有効化 (reactivate)** でき、廃止後に限って **削除 (delete)** することもできます。

## タグデフォルトとコスト追跡タグによるガバナンスの自動化

デプロイ時にエンジニアがタグ付けを忘れないよう注意するだけでは、タグなしリソースが発生してしまいます。**タグデフォルト (Tag defaults)** は、コンパートメント内に新しく作成されるすべてのリソースへ定義済みタグを自動適用することでこの問題を解決します (子コンパートメントにも継承されます)。

コンパートメントにタグデフォルトを構成する際、管理者は定義済みタグキーを選択して次のいずれかを設定します。

- **静的なデフォルト値** (`Analytics` コンパートメント内に作成されたすべてのリソースへ自動的に `Finance.CostCenter=CC-4100` を設定するなど)。
- **タグ変数** (`${iam.principal.name}` でリソースを作成した IAM ユーザー名やインスタンス/動的グループプリンシパルを記録するほか、`${iam.principal.type}` や `${oci.datetime}` などを使用)。
- **ユーザー適用値 (User-applied value)**。プロビジョニングを成功させる前に、リソースを作成する担当者または自動化パイプラインへ定義済みタグの許容リストから値を指定することを強制します。

**コスト追跡** を有効にするには、名前空間内の定義済みタグキー定義でコスト追跡フラグをオンにします (OCI では 1 テナンシあたり最大 10 個のコスト追跡タグキーを有効化できます)。有効化されると、その定義済みタグキーが OCI Cost Analysis および使用状況レポートのフィルタおよびグループ化ディメンションとして表示されます。

:::predict 確認する前に予測してみましょう: `Apps` コンパートメントに `Operations.CreatedBy=${iam.principal.name}` を設定するタグデフォルトを作成し、`Operations.CostCenter` でコスト追跡を有効にしました。このタグデフォルトにより、先月起動済みの既存コンピュートインスタンスにも `Operations.CreatedBy` が遡って追加されますか。
いいえ、追加されません。タグデフォルトはコンパートメントおよびそのサブコンパートメントで新しく作成されるリソースに対して **作成時** にのみ適用されます。既存リソースは、一括タグ付けや CLI スクリプトなどで明示的に更新するまで現在のタグを保持します。
:::

## IAM ポリシーでのタグベースアクセス制御 (TBAC)

タグベースアクセス制御を使用すると、**対象リソース**、**対象コンパートメント**、または **呼び出し元プリンシパル (またはグループ)** に付与された定義済みタグに基づいてアクセスを許可または制限する、再利用可能な 1 つの IAM ポリシーを記述できます。

| 条件変数 | 検査対象 | `where` 式の例 |
|---|---|---|
| `target.resource.tag.<ns>.<key>` | アクセス対象のリソースに付いている定義済みタグ | `where target.resource.tag.Operations.Environment = 'dev'` |
| `target.resource.compartment.tag.<ns>.<key>` | 対象リソースを含むコンパートメントに付いている定義済みタグ | `where target.resource.compartment.tag.Compliance.Tier = 'pci'` |
| `request.principal.tag.<ns>.<key>` | 呼び出し元のユーザーまたは動的グループに付いている定義済みタグ | `where request.principal.tag.Operations.Team = 'payments'` |
| `request.principal.group.tag.<ns>.<key>` | 呼び出し元が所属する IAM グループに付いている定義済みタグ | `where request.principal.group.tag.Operations.Env = target.resource.tag.Operations.Environment` |

4 行目の動的な一致パターンに注目してください。`request.principal.group.tag` と `target.resource.tag` を比較することで、新しいチームが増えてもポリシーステートメントを増やすことなく、1 つのポリシーステートメントで多数のアプリケーションチームに対して自チームタグ付きリソースのみの管理を許可できます。

## 対話型ラボ: タグベース最小権限の適用

以下のポリシー評価ツールを使用して、共有の `Apps` コンパートメント内で `app_devs` のスコープを制限します。現在、`allow-devs-all-env` によって `app_devs` にすべての `Operations.Env` タグに対するアクセスが許可されています。OCI IAM には明示的な `Deny` ルールがないため、広すぎるルールを無効化し、`Operations.Env=dev` に限定されたルールのみを有効にして、`Operations.Env=prod` のリソースと `tag-namespaces` のガバナンスが制限されたままになるようにしてください。

```oca-lab
{
  "id": "oci-l-4-2c-tbac-policy",
  "type": "policy",
  "title": "OCI タグベースアクセス制御 (TBAC) の評価",
  "prompt": "allow-devs-all-env を無効化し、スコープを絞った ALLOW ルールのみを有効にして、app_devs が Operations.Env=dev のインスタンスを管理して Operations.Env=dev のバケットを読み取れ、prod リソースと tag-namespaces は暗黙の拒否のままになるようにしてください。",
  "trademark": "Oracle Cloud Infrastructure の公式ドキュメントに基づくローカル環境向けの学習演習です。Oracle および Oracle Cloud Infrastructure は、Oracle およびその関連会社の商標または登録商標です。OpenCert Academy は Oracle と提携しておらず、Oracle による承認も受けていません。",
  "rules": [
    {
      "id": "allow-devs-all-env",
      "effect": "ALLOW",
      "subject": "app_devs",
      "action": "*",
      "resource": "tag:Operations.Env=*",
      "enabled": true
    },
    {
      "id": "allow-dev-instances",
      "effect": "ALLOW",
      "subject": "app_devs",
      "action": "manage:instances",
      "resource": "tag:Operations.Env=dev:instances",
      "enabled": false
    },
    {
      "id": "allow-dev-buckets",
      "effect": "ALLOW",
      "subject": "app_devs",
      "action": "read:buckets",
      "resource": "tag:Operations.Env=dev:buckets",
      "enabled": false
    },
    {
      "id": "allow-devs-tag-admin",
      "effect": "ALLOW",
      "subject": "app_devs",
      "action": "manage:tag-namespaces",
      "resource": "tag:Operations.Env=admin:tag-namespaces",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "app_devs が Operations.Env=dev タグ付きのコンピュートインスタンスを管理する",
      "subject": "app_devs",
      "action": "manage:instances",
      "resource": "tag:Operations.Env=dev:instances",
      "expect": "ALLOW",
      "explain": "開発者が dev タグ付きインスタンスを管理できるよう、allow-dev-instances を有効にします。"
    },
    {
      "label": "app_devs が Operations.Env=dev タグ付きのオブジェクトストレージバケットを読み取る",
      "subject": "app_devs",
      "action": "read:buckets",
      "resource": "tag:Operations.Env=dev:buckets",
      "expect": "ALLOW",
      "explain": "dev タグ付きバケットへの読み取りアクセスのため、allow-dev-buckets を有効にします。"
    },
    {
      "label": "app_devs が Operations.Env=prod タグ付きインスタンスの終了を試みる",
      "subject": "app_devs",
      "action": "manage:instances",
      "resource": "tag:Operations.Env=prod:instances",
      "expect": "DENY",
      "explain": "prod タグ付きインスタンスが暗黙の拒否にフォールバックするよう、allow-devs-all-env を無効にします。"
    },
    {
      "label": "app_devs が Operations タグ名前空間の定義変更を試みる",
      "subject": "app_devs",
      "action": "manage:tag-namespaces",
      "resource": "tag:Operations.Env=admin:tag-namespaces",
      "expect": "DENY",
      "explain": "allow-devs-tag-admin は無効のままにします。tag-namespaces を制限することで、ユーザーが prod リソースのタグを dev に書き換えるのを防ぎます。"
    }
  ]
}
```

## タグ名前空間の保護と OCI CLI による TBAC の構築

TBAC の信頼性は、**誰がタグを適用または変更できるか** の制御に依存します。`Apps` で `manage instances` 権限を持つ開発者が `Operations` 名前空間に対する `use tag-namespaces` 権限も併せて持っていると、その開発者は `prod` インスタンスのタグを `Operations.Env=dev` に更新したり (すでに更新権限がある場合)、新規リソースに不適切なタグを付けてアクセス権を取得したりする恐れがあります。そのため、**タグガバナンス** (`manage tag-namespaces`、`use tag-namespaces`、`manage tag-defaults`) をワークロード開発者から分離するか、`where` 条件で `use tag-namespaces` を制限して開発者が特定の値のみを適用できるようにしてください。

OCI CLI を使用して、タグ名前空間、許容値付きのコスト追跡定義済みタグキー、タグデフォルト、および TBAC ポリシーを作成します。

```bash
# 1. Governance コンパートメントにタグ名前空間を作成
oci iam tag-namespace create \
  --compartment-id "$GOVERNANCE_COMPARTMENT_OCID" \
  --name "Operations" \
  --description "ガバナンスおよび環境タグ"

# 2. 事前定義値を持つコスト追跡定義済みタグキーを作成
oci iam tag create \
  --tag-namespace-id "$OPS_NAMESPACE_OCID" \
  --name "Env" \
  --description "ワークロードのライフサイクルステージ" \
  --is-cost-tracking true \
  --validator '{"validatorType":"ENUM","values":["dev","stage","prod"]}'

# 3. 未指定時に新規リソースがデフォルトで dev になるよう Apps にタグデフォルトを設定
oci iam tag-default create \
  --compartment-id "$APPS_COMPARTMENT_OCID" \
  --tag-definition-id "$ENV_TAG_DEF_OCID" \
  --value "dev" \
  --is-required false

# 4. Apps コンパートメントに TBAC ポリシーを作成
oci iam policy create \
  --compartment-id "$APPS_COMPARTMENT_OCID" \
  --name "AppDevs-Dev-TBAC" \
  --description "AppDevs が dev タグ付きコンピュートインスタンスのみを管理できるようにする" \
  --statements '[
    "Allow group AppDevs to manage instance-family in compartment Apps where target.resource.tag.Operations.Env='\''dev'\''",
    "Allow group AppDevs to read buckets in compartment Apps where target.resource.tag.Operations.Env='\''dev'\''"
  ]'
```

:::warning タグ付けと TBAC の設定ミス
- **ポリシー内でフリーフォームタグを参照しようとする**: フリーフォームタグは IAM ポリシー条件から無視されます (`target.resource.tag` は名前空間内の **定義済みタグ** にのみ機能します)。
- **TBAC と併用して `manage all-resources` を付与する**: `AppDevs` が `Apps` で `manage all-resources` (これには `use tag-namespaces` が含まれます) を持っていると、タグを編集してタグ境界を回避できてしまいます。必ず権限を特定のファミリー (`instance-family`、`buckets`) に限定し、`tag-namespaces` は制限したままにしてください。
- **`use tag-namespaces` なしでリソースの `manage` が動くと想定する**: コンパートメントで **必須の** タグデフォルト (`User-applied value`) が強制されている場合、そのコンパートメントでリソースを作成するユーザーは、タグデフォルトで使用される名前空間に対する `use tag-namespaces` 権限を持っている必要があります。
:::

:::exam-lens 試験対策: タグ付け、タグデフォルト、TBAC (oci-4.2)
試験では次の 3 点の区別が問われます。(1) **定義済みタグ** (タグ名前空間が必要、事前定義リストに対応、テナンシあたり最大 10 個の有効なコスト追跡キー、タグデフォルト、TBAC に対応) と **フリーフォームタグ** (アドホック、コスト追跡不可、IAM ポリシー不可) の違い。(2) **タグデフォルト** (リソース作成時に自動適用、`${iam.principal.name}` などの変数をサポート、子コンパートメントへ継承)。(3) **TBAC 変数** (`target.resource.tag.<ns>.<key>`、`request.principal.group.tag.<ns>.<key>`) と `tag-namespaces` 権限の厳格な分離。
:::
