---
id: oci-l-4.1c
exam: oracle-1z0-1072-26
lang: ja
title: "OCI IAM ポリシー: 構文、動詞、リソースタイプ、継承および最小権限"
summary: "加算評価のみの OCI IAM Allow ステートメントの仕組み、累積的な動詞、集約リソースタイプと個別リソースタイプの違い、コンパートメントのアタッチ規則、および条件付きポリシーを解説します。"
---

:::brief 過剰権限を持つ運用グループの監査
社内監査により、レガシーな導入時ポリシーで `manage all-resources in tenancy` が付与されていた `AppOps` グループが指摘されました。担当業務では `AppProd` でのコンピュートインスタンスの閲覧、`AppProd` でのブロックボリュームのアタッチ・デタッチ、および `NetworkShared` での VCN 構成の閲覧しか必要としないにもかかわらず、現状では運用者が `FinanceProd` コンパートメント内のオブジェクトストレージバケットを削除できる状態です。この広範なルールを最小権限の OCI IAM ポリシーへ置き換える必要があります。
:::

## 加算評価のみの仕組み: OCI IAM に Deny ステートメントがない理由

OCI IAM では、すべてのリクエストが **暗黙の拒否 (implicit deny)** から始まります。アクセスは IAM ポリシードキュメント内の **Allow** ステートメントのみを通じて付与されます。AWS IAM とは異なり、**OCI IAM には明示的な `Deny` ステートメントが存在しません**。ポリシーは厳密に **加算的 (additive)** であり、ユーザーが 2 つのグループに所属していて、どちらかのグループが要求されたアクションとコンパートメントをカバーする `Allow` ステートメントを持っていれば、リクエストは成功します。

広すぎる許可を上書きする `Deny` キーワードが存在しないため、OCI で最小権限を徹底するには次の 3 つの仕組みに頼ります。

1. 例外ルールを書こうとするのではなく、**広範な `Allow` ステートメントを削除または狭める**。
2. `in tenancy` ではなく、最も狭い適切なコンパートメントへ **`location` 句のスコープを絞る**。
3. **`where` 条件を追加して**、`Allow` ステートメント自体で操作、権限、リージョン、タグ、またはネットワークソースを制限する。

## OCI IAM ポリシーの構文、動詞、リソースタイプ

すべての OCI ポリシーステートメントは、次の構造化された文法に従います。

```text
Allow <subject> to <verb> <resource-type> in <location> [where <conditions>]
```

各句は認可チェックの特定の部分を制御します。

- **`<subject>`**: 通常は `group <name>` (非デフォルトのアイデンティティドメインの場合は `'DomainName'/'GroupName'`) または `dynamic-group <name>` です。特別なキーワードとして `any-user`、`any-group`、`service <service_name>` があります。
- **`<verb>`**: 最も狭いものから最も広いものへと順に累積されるアクセスレベルです。
- **`<resource-type>`**: `all-resources`、**集約ファミリー (aggregate family)** (`instance-family`、`virtual-network-family`、`volume-family`、`object-family` など)、または **個別リソースタイプ (individual resource type)** (`instances`、`vcns`、`subnets`、`volumes`、`buckets`、`objects` など) のいずれかを指定します。
- **`<location>`**: `in tenancy` または `in compartment <compartment_name>` (あるいは `in compartment Parent:Child` のような入れ子パス) を指定します。
- **`where <conditions>`**: `=`、`!=`、`in (...)` を使用するオプションのフィルタで、`all { ... }` または `any { ... }` で組み合わせることができます。

| 動詞 (Verb) | 含まれる機能 | 使用例 |
|---|---|---|
| `inspect` | 機密メタデータやリソース内容を読み取らずにリソースを一覧表示する | リソースインベントリの監査 (`inspect vcns`) |
| `read` | `inspect` に加えて、完全なメタデータと実際のリソース内容を読み取る | オブジェクトデータやインスタンスメタデータの読み取り (`read instances`) |
| `use` | `read` に加えて、既存リソースの操作 (更新、起動/停止、アタッチ) を行う (作成と削除は不可) | 既存ブロックボリュームのアタッチや既存サブネットへのインスタンス起動 (`use volumes`) |
| `manage` | `use` に加えて、作成や削除を含むすべての権限を持つ | アプリケーションチームによる完全なライフサイクル所有 (`manage instance-family`) |

**集約ファミリー** と **個別リソースタイプ** の使い分けを理解しておくと、原因不明の失敗を防げます。たとえば、コンピュートインスタンスを起動するには、`manage instance-family` (または `manage instances` とイメージに対する `read`)、`use volume-family` (ブートボリュームおよびブロックボリューム用)、および `use virtual-network-family` (VNIC をサブネットにアタッチするため) が必要です。`instances` のような個別リソースタイプだけを指定するとインスタンスオブジェクトの一覧表示や管理はできますが、`instance-family` には `instances`、`instance-images`、`volume-attachments`、`console-histories` などの関連コンピュートリソースがまとめられています。

## 対話型ラボ: OCI IAM 最小権限ルールの適用

以下のポリシー評価ツールを使用して、`app_ops_group` に関する監査指摘を是正します。OCI IAM には明示的な `Deny` ステートメントがないため、有効な `ALLOW` ルールでカバーされていないリクエストは暗黙の拒否にフォールバックします。レガシーな広範ルールを無効化し、`app_ops_group` が `app-prod` 内のインスタンスを `read` し、`app-prod` 内のボリュームを `use` し、`network-shared` 内の VCN を `inspect` できるようにする最小限の `ALLOW` ルールだけを有効化して、`finance-prod` のバケットは拒否されたままにしてください。

```oca-lab
{
  "id": "oci-l-4-1c-iam-policy",
  "type": "policy",
  "title": "OCI IAM 加算的最小権限の評価",
  "prompt": "レガシーな広範テナンシルールを無効化し、スコープを絞った ALLOW ルールのみを有効にして、app_ops_group が app-prod のインスタンスを読み取り、app-prod のボリュームを使用し、network-shared の VCN を検査でき、finance-prod のバケットは削除できない状態にしてください。",
  "trademark": "Oracle Cloud Infrastructure の公式ドキュメントに基づくローカル環境向けの学習演習です。Oracle および Oracle Cloud Infrastructure は、Oracle およびその関連会社の商標または登録商標です。OpenCert Academy は Oracle と提携しておらず、Oracle による承認も受けていません。",
  "rules": [
    {
      "id": "allow-tenancy-manage-all",
      "effect": "ALLOW",
      "subject": "app_ops_group",
      "action": "*",
      "resource": "compartment:*",
      "enabled": true
    },
    {
      "id": "allow-app-read-instances",
      "effect": "ALLOW",
      "subject": "app_ops_group",
      "action": "read:instances",
      "resource": "compartment:app-prod/instances",
      "enabled": false
    },
    {
      "id": "allow-app-use-volumes",
      "effect": "ALLOW",
      "subject": "app_ops_group",
      "action": "use:volumes",
      "resource": "compartment:app-prod/volumes",
      "enabled": false
    },
    {
      "id": "allow-net-inspect-vcns",
      "effect": "ALLOW",
      "subject": "app_ops_group",
      "action": "inspect:vcns",
      "resource": "compartment:network-shared/vcns",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "app_ops_group が app-prod のインスタンスを読み取る",
      "subject": "app_ops_group",
      "action": "read:instances",
      "resource": "compartment:app-prod/instances",
      "expect": "ALLOW",
      "explain": "運用者が app-prod のインスタンスメタデータを閲覧できるよう、allow-app-read-instances を有効にします。"
    },
    {
      "label": "app_ops_group が app-prod のボリュームをアタッチする",
      "subject": "app_ops_group",
      "action": "use:volumes",
      "resource": "compartment:app-prod/volumes",
      "expect": "ALLOW",
      "explain": "運用者が既存ボリュームを削除せずにアタッチして利用できるよう、allow-app-use-volumes を有効にします。"
    },
    {
      "label": "app_ops_group が network-shared の VCN を検査する",
      "subject": "app_ops_group",
      "action": "inspect:vcns",
      "resource": "compartment:network-shared/vcns",
      "expect": "ALLOW",
      "explain": "読み取り専用の VCN インベントリ可視性を確保するため、allow-net-inspect-vcns を有効にします。"
    },
    {
      "label": "app_ops_group が finance-prod のバケット削除を試みる",
      "subject": "app_ops_group",
      "action": "manage:buckets",
      "resource": "compartment:finance-prod/buckets",
      "expect": "DENY",
      "explain": "allow-tenancy-manage-all を無効にします。OCI IAM には明示的な Deny がないため、広範な Allow を削除することで finance-prod は暗黙の拒否になります。"
    }
  ]
}
```

## ポリシーの継承、アタッチ規則、権限委任

ポリシーをどこに **アタッチ** するかによって、誰がポリシーを編集できるかと、ポリシー内でどのコンパートメントを参照できるかが決まります。

1. **継承は下向きに流れる**: ルートコンパートメント (`tenancy`) にアタッチされたポリシーは、その配下のすべてのコンパートメントに適用されます。`Engineering` にアタッチされたポリシーは、`Engineering` およびそのサブコンパートメント (`AppProd`、`Sandbox`) に適用されます。
2. **アタッチスコープの規則**: ポリシーで `in compartment X` を参照できるのは、そのポリシーが `X` または `X` の祖先コンパートメントにアタッチされている場合のみです。`AppProd` にアタッチしたポリシーに `in tenancy` と記述したり、`AppProd` にアタッチしたポリシーに `in compartment Finance` と記述したりすることはできません。
3. **委任境界**: `AppProd` 向けのポリシーをルートコンパートメント (`in compartment Engineering:AppProd`) にアタッチした場合、ルートレベルのポリシー管理者しか編集できません。そのポリシーを `AppProd` に直接アタッチすれば、`manage policies in compartment AppProd` を付与されたコンパートメント管理者が、兄弟コンパートメントの権限を得ることなくローカルで保守できるようになります。

:::predict 確認する前に予測してみましょう: テナンシ管理者が `NetworkAdmins` に `manage policies in compartment SharedServices` を付与しました。`NetworkAdmins` のメンバーは、`Allow group Auditors to inspect all-resources in tenancy` という新しいポリシーを `SharedServices` にアタッチできますか。
いいえ、できません。ポリシーの `in <location>` 句では、ポリシーがアタッチされているコンパートメントよりも上位のコンパートメントを参照できません。`in tenancy` を参照するステートメントは、必ずルートコンパートメント (`tenancy`) にアタッチする必要があります。
:::

## 条件付きポリシーと CLI での検証

動詞とコンパートメントだけでは粒度が粗い場合は、`where` 句を追加します。たとえば、`AppOps` に `AppProd` 内のインスタンス管理を許可しつつインスタンスの削除 (`INSTANCE_DELETE`) だけを除外したり、アクションを 1 つのリージョン (`us-ashburn-1`) に制限したりするには、`where` 内で `request.permission` または `request.region` を組み合わせます。

```text
Allow group AppOps to read instances in compartment Engineering:AppProd
Allow group AppOps to use volumes in compartment Engineering:AppProd
Allow group AppOps to inspect vcns in compartment SharedServices:CoreNetwork
Allow group AppDevs to manage instances in compartment Engineering:Sandbox where all {request.region='us-ashburn-1', request.permission!='INSTANCE_DELETE'}
```

認可されたホームリージョンの CLI セッションから `oci iam policy` を使用してポリシーを適用・確認します。

```bash
# Engineering コンパートメントにアタッチされたスコープ限定ポリシーを作成
oci iam policy create \
  --compartment-id "$ENGINEERING_COMPARTMENT_OCID" \
  --name "AppOps-AppProd-Policy" \
  --description "AppOps 向けの最小権限コンピュートおよびボリュームアクセス" \
  --statements '[
    "Allow group AppOps to read instances in compartment AppProd",
    "Allow group AppOps to use volumes in compartment AppProd"
  ]'

# コンパートメント内で有効なポリシーを一覧表示
oci iam policy list --compartment-id "$ENGINEERING_COMPARTMENT_OCID" --output table
```

ポリシーを `Engineering` に直接アタッチしている場合、`AppProd` は `Engineering` の子コンパートメントであるため、ステートメントでは `in compartment AppProd` (または `Engineering:AppProd`) を使用でき、有効な構文となります。ポリシー作成後もユーザーが API 呼び出しに失敗する場合は、次の 4 点を順に確認してください。ユーザーのグループ所属とアイデンティティドメインプレフィックス、正確なコンパートメント階層パス、依存リソース (サブネットや KMS キーなど) が別のコンパートメントにあって独自のポリシー付与が欠けていないか、および `where` 条件がリクエストを拒否していないかです。

:::warning ポリシー障害と過剰権限のトラブルシューティング
- **コンパートメント間の権限付与漏れ**: `manage instance-family in compartment AppProd` を付与しただけでは、`CoreNetwork` 内のサブネットにインスタンスを起動できません。`use virtual-network-family in compartment CoreNetwork` (または `SharedServices` 上) を追加してください。
- **AWS IAM の前提を引きずる**: `Allow group AllStaff to manage all-resources in compartment Sandbox` を明示的な `Deny` ルールで上書きしようとしても、OCI IAM には `Deny` 構文がないため失敗します。必ずグループを分割するか、広範な `Allow` ステートメントを削除してください。
- **誤ったアタッチ先コンパートメント**: `in compartment AppProd` を含むポリシーを `AppStage` にアタッチしようとすると、`AppProd` は `AppStage` の子ではなく兄弟であるため検証エラーになります。
:::

:::exam-lens 試験対策: OCI IAM ポリシーの評価 (oci-4.1)
次のシナリオ問題が出題されやすいため押さえておきましょう。(1) **Deny ステートメントのない加算評価**。(2) **`inspect` < `read` < `use` < `manage`** という累積的な動詞の順序。(3) **アタッチ先コンパートメント** と `in compartment` 対象の一致規則 (同一または祖先)。(4) 入れ子になったコンパートメント全体への **下向きの継承**。(5) 共有 VCN サブネットへインスタンスを起動する際、コンピュートとネットワークの両方のコンパートメントに権限を付与する必要があること。
:::
