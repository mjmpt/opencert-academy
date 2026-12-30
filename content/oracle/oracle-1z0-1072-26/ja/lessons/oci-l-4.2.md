---
id: oci-l-4.2
exam: oracle-1z0-1072-26
lang: ja
title: "OCI 動的グループ、マッチングルール、インスタンスプリンシパルおよびリソースプリンシパル"
summary: "動的グループが All または Any のマッチングルール、インスタンスプリンシパル、およびリソースプリンシパルを使用して、API キーを保存せずにコンピュートインスタンスや OCI サービスを認証する仕組みを解説します。"
---

:::brief 静的キー撤去チケット
セキュリティスキャンにより、夜間バッチワーカーがオブジェクトストレージへレポートをアップロードできるようにするため、アプリケーション用コンピュートイメージ内に OCI API 秘密鍵とユーザー設定ファイルが焼き込まれていることが判明しました。このイメージはオートスケーリングされたインスタンス群へクローンされるため、ユーザーキーのローテーションや失効を行うと本番ジョブが停止し、ディスク上に静的認証情報を保持し続けることはセキュリティポリシー違反となります。バッチワーカーを **動的グループ (dynamic group)** に支えられた **インスタンスプリンシパル (instance principal)** へ移行し、すべてのローカル API キーを削除する必要があります。
:::

## 動的グループとパスワードレスの OCI プリンシパル

**動的グループ** とは、人間のユーザーではなく OCI クラウドリソースをメンバーとする特別な IAM グループです。メンバーシップは、コンパートメント OCID、インスタンス OCID、リソースタイプ、定義済みタグなどのリソース属性に対して **マッチングルール (matching rule)** を評価することで動的に決定されます。

IAM ユーザーの RSA 秘密鍵を `~/.oci/config` 内に保存する代わりに、コンピュートインスタンスやサーバーレスワークロードは OCI が自動的に発行する X.509 証明書と短命なセッショントークンを使用します。

- **インスタンスプリンシパル (Instance principal)**: インスタンスメタデータサービス (`http://169.254.169.254/opc/v2/`) から取得したインスタンスのアイデンティティ証明書を使用して、OCI API を呼び出すコンピュートインスタンスを認証します。
- **リソースプリンシパル (Resource principal)**: ユーザー認証情報を使わずに他の OCI API を呼び出す、コンピュート以外の OCI サービス (OCI Functions、Autonomous Database、Data Science、DevOps パイプラインなど) を認証します。

動的グループは **アイデンティティドメイン** 内に配置されます。動的グループを作成するだけでは権限は一切付与されません。人間のユーザーからなる標準グループと同様に、`dynamic-group <name>` (非デフォルトのアイデンティティドメインの場合は `dynamic-group '<DomainName>'/'<name>'`) を参照する IAM ポリシーを記述して初めて権限が付与されます。

## マッチングルールの記述: All と Any、インスタンス属性とリソース属性

動的グループを作成する際は、一致モードを選択して 1 つ以上のマッチングルールを記述します。

- **`Any`**: ブロック内のルールのうち **少なくとも 1 つ** に一致した場合、リソースが動的グループに参加します。
- **`All`**: ブロック内の **すべて** のルールを満たした場合にのみ、リソースが動的グループに参加します。

`All` と `Any` の選択誤りは、インスタンスへ過剰な権限を与える頻出原因です。`AppProd` コンパートメント内の `App=Batch` タグ付き本番インスタンスだけを対象にしたい場合に `Any` を使うと、`AppProd` 内の **すべて** のインスタンスに加えてテナンシ全体で `App=Batch` が付いたすべてのインスタンスがメンバーに入ってしまいます。`All` で両方の条件を組み合わせることで、メンバーシップを積集合だけに限定できます。

| マッチングルールパターン | 一致対象 | 代表的なプリンシパル種別 |
|---|---|---|
| `instance.id = 'ocid1.instance.oc1.iad.aaaa...'` | 特定の 1 台のコンピュートインスタンス | インスタンスプリンシパル |
| `instance.compartment.id = 'ocid1.compartment.oc1..aaaa...'` | 指定されたコンパートメント内のすべてのコンピュートインスタンス | インスタンスプリンシパル |
| `All {instance.compartment.id = 'ocid1.compartment...', tag.Operations.Role.value = 'batch'}` | そのコンパートメント内にあり、かつ定義済みタグを持つインスタンス | インスタンスプリンシパル |
| `All {resource.type = 'fnfunc', resource.compartment.id = 'ocid1.compartment...'}` | 指定されたコンパートメントにデプロイされたすべての OCI Functions | リソースプリンシパル |
| `resource.type = 'autonomousdatabase'` | テナンシ全体の Autonomous Database リソース (通常はコンパートメントやタグで絞り込む) | リソースプリンシパル |

属性プレフィックスの違いに注目してください。コンピュート固有のルールでは `instance.id` や `instance.compartment.id` を使用し、OCI Functions、Vaults、API Gateways、その他の PaaS サービスでは `resource.type` や `resource.compartment.id` を使用します。

:::predict 確認する前に予測してみましょう: `All {instance.compartment.id = '<AppProd_OCID>'}` で動的グループ `batch-dg` を作成し、ワーカー VM が `AppProd` 内で稼働していることを確認しました。その VM から `oci os object put --auth instance_principal ...` を実行したところ、HTTP 404 または `NotAuthorizedOrNotFound` が返りました。何が欠けていますか。
対象コンパートメント内のオブジェクトストレージに対する権限を `batch-dg` へ付与する IAM ポリシーです。動的グループはアイデンティティのメンバーシップを定義するだけであるため、`Allow dynamic-group batch-dg to ...` ポリシーステートメントがなければ、インスタンスプリンシパルはすべての OCI API で暗黙の拒否となります。
:::

## コンピュート VM からのインスタンスプリンシパル認証の仕組み

コンピュートインスタンス上で動作するアプリケーションが `--auth instance_principal` 付きで OCI CLI を呼び出すか、SDK の `InstancePrincipalsSecurityTokenSigner` を初期化すると、認証フローは完全にローカルのリンクローカルメタデータエンドポイント経由で実行されます。

1. CLI または SDK が、`http://169.254.169.254/opc/v2/identity/` からインスタンスのリーフ証明書、中間証明書、秘密鍵を取得します。
2. クライアントはその秘密鍵を使って OCI Auth Service を呼び出し、インスタンスの X.509 証明書を、そのインスタンスが一致する動的グループにスコープされた短命のセキュリティトークンと交換します。
3. クライアントはその一時トークンで API リクエスト (`PutObject` など) に署名し、OCI IAM が対象コンパートメントまたはテナンシにアタッチされたすべての `Allow dynamic-group` ポリシーを評価します。

OCI では v2 メタデータリクエストに `Authorization: Bearer Oracle` ヘッダーが必須となっているため、このヘッダーを持たない未認証リクエストはローカルで拒否され、認証情報がインスタンスのブートボリュームへ保存されることもありません。管理者が削除するまで有効であり続ける静的なユーザー API キーとは異なり、インスタンスプリンシパルの証明書とセキュリティトークンはコンピュートインスタンスの再起動やアプリケーション設定ファイルの更新なしにバックグラウンドで自動ローテーションされます。

## Functions、Autonomous Database、DevOps 向けのリソースプリンシパル

OCI API を呼び出すワークロードはコンピュートインスタンスだけではありません。サーバーレス関数、Autonomous Database、Data Science ノートブック、および OCI DevOps ビルドパイプラインはユーザーコードに対してコンピュートインスタンスのメタデータエンドポイントを公開しないため、代わりに **リソースプリンシパル** として認証します。

1. **動的グループのマッチング**: `resource.type` と `resource.compartment.id` を使用してマッチングルールを記述します (例: `All {resource.type = 'fnfunc', resource.compartment.id = '<FunctionsCompartment_OCID>'}`)。
2. **IAM ポリシーの付与**: `dynamic-group <name>` に対して、対象リソースに必要な権限を正確に付与します (例: `Allow dynamic-group fn-processors-dg to read objects in compartment InboundUploads`)。
3. **SDK サイナーの選択**: Python、Java、または Go の関数コード内で、インスタンスプリンシパルサイナーではなくリソースプリンシパルサイナー (Python の場合は `oci.auth.signers.get_resource_principals_signer()`) を呼び出します。

| プリンシパル機能 | インスタンスプリンシパル | リソースプリンシパル |
|---|---|---|
| ワークロード基盤 | OCI コンピュート VM およびベアメタルホスト | OCI Functions、Autonomous Database、Vaults、DevOps、Data Science |
| 動的グループ属性 | `instance.id`、`instance.compartment.id` | `resource.type`、`resource.id`、`resource.compartment.id` |
| 認証情報の配布方法 | ローカル v2 IMDS (`169.254.169.254/opc/v2/`) | マネージドサービスの環境変数およびランタイムトークンエンドポイント |
| OCI CLI フラグ | `--auth instance_principal` | `--auth resource_principal` |

**カスタムアイデンティティドメイン** 内で動的グループをトラブルシューティングする際は、動的グループが作成先のアイデンティティドメインにスコープされる点を覚えておいてください。`WorkloadsDomain` というカスタムドメイン内に `app-workers-dg` を作成した場合、それを参照するすべての IAM ポリシーでドメインプレフィックス `Allow dynamic-group 'WorkloadsDomain'/'app-workers-dg' to ...` を使用する必要があります。

## 対話型ラボ: 動的グループとインスタンスプリンシパル認証の確認

`app-worker-01` 上で以下のガイド付き OCI CLI ワークフローを順番に実行し、メタデータからインスタンスのコンパートメント OCID を取得し、`app-workers-dg` のマッチングルールとオブジェクトストレージポリシーを確認したうえで、`--auth instance_principal` を使ったアップロードを実行してください。

```oca-lab
{
  "id": "oci-l-4-2-dynamic-group-cli",
  "type": "terminal",
  "guidedCLI": true,
  "title": "動的グループとインスタンスプリンシパルアクセスの検証",
  "prompt": "app-worker-01 上のガイド付き OCI CLI シミュレーションです。各ステップを順に実行し、インスタンスのコンパートメント、動的グループルール、IAM ポリシー、および instance_principal によるアップロードを確認してください。",
  "hostTitle": "opc@app-worker-01:~",
  "envBadge": "OCI CLI シミュレーション",
  "welcome": "app-worker-01 (シミュレートされた OCI コンピュートインスタンス) に接続しました。\nメタデータ、動的グループメンバーシップ、IAM ポリシー、および instance_principal によるアップロードを検証します。",
  "placeholder": "現在のステップに対応する OCI CLI または curl コマンドを入力してください",
  "inputLabel": "シミュレートされた OCI ワーカーターミナル",
  "trademark": "Oracle Cloud Infrastructure の公式ドキュメントに基づくローカル環境向けの学習演習です。Oracle および Oracle Cloud Infrastructure は、Oracle およびその関連会社の商標または登録商標です。OpenCert Academy は Oracle と提携しておらず、Oracle による承認も受けていません。",
  "tasks": [
    {
      "id": "step1",
      "prompt": "OCI v2 インスタンスメタデータエンドポイントに問い合わせて、この VM の compartmentId を取得してください。",
      "promptText": "[opc@app-worker-01 ~]$",
      "hint": "curl -s -H \"Authorization: Bearer Oracle\" http://169.254.169.254/opc/v2/instance/compartmentId",
      "accept": [
        "^curl\\s+.*169\\.254\\.169\\.254/opc/v2/instance/compartmentId$"
      ],
      "output": "ocid1.compartment.oc1..aaaaaaaaprodappworkers"
    },
    {
      "id": "step2",
      "prompt": "テナンシルート内の動的グループを一覧表示し、app-workers-dg のマッチングルールを確認してください。",
      "promptText": "[opc@app-worker-01 ~]$",
      "hint": "oci iam dynamic-group list --compartment-id ocid1.tenancy.oc1..aaaaaaaatenancyroot",
      "accept": [
        "^oci\\s+iam\\s+dynamic-group\\s+list\\s+--compartment-id\\s+ocid1\\.tenancy\\.oc1\\.\\.aaaaaaaatenancyroot$"
      ],
      "output": "{\n  \"data\": [\n    {\n      \"compartment-id\": \"ocid1.tenancy.oc1..aaaaaaaatenancyroot\",\n      \"id\": \"ocid1.dynamicgroup.oc1..aaaaaaaworkersdg\",\n      \"lifecycle-state\": \"ACTIVE\",\n      \"matching-rule\": \"Any {instance.compartment.id = 'ocid1.compartment.oc1..aaaaaaaaprodappworkers'}\",\n      \"name\": \"app-workers-dg\"\n    }\n  ]\n}"
    },
    {
      "id": "step3",
      "prompt": "AppStorage コンパートメント内の IAM ポリシーを一覧表示し、app-workers-dg 向けの Allow ステートメントを確認してください。",
      "promptText": "[opc@app-worker-01 ~]$",
      "hint": "oci iam policy list --compartment-id ocid1.compartment.oc1..aaaaaaaastorage",
      "accept": [
        "^oci\\s+iam\\s+policy\\s+list\\s+--compartment-id\\s+ocid1\\.compartment\\.oc1\\.\\.aaaaaaaastorage$"
      ],
      "output": "{\n  \"data\": [\n    {\n      \"id\": \"ocid1.policy.oc1..aaaaaaastoragepol\",\n      \"lifecycle-state\": \"ACTIVE\",\n      \"name\": \"AppWorkers-Object-Write\",\n      \"statements\": [\n        \"Allow dynamic-group app-workers-dg to manage objects in compartment AppStorage where target.bucket.name='exports-prod'\"\n      ]\n    }\n  ]\n}"
    },
    {
      "id": "step4",
      "prompt": "インスタンスプリンシパル認証を使用して、/var/log/nightly.json をバケット exports-prod にアップロードしてください。",
      "promptText": "[opc@app-worker-01 ~]$",
      "hint": "oci os object put --auth instance_principal -bn exports-prod --file /var/log/nightly.json --name nightly.json",
      "accept": [
        "^oci\\s+os\\s+object\\s+put\\s+--auth\\s+instance_principal\\s+-bn\\s+exports-prod\\s+--file\\s+/var/log/nightly\\.json\\s+--name\\s+nightly\\.json$"
      ],
      "output": "{\n  \"etag\": \"9f8c7a21-4b11-4091-a210-81c922e4f001\",\n  \"last-modified\": \"Wed, 30 Dec 2026 17:10:00 GMT\",\n  \"opc-content-md5\": \"d41d8cd98f00b204e9800998ecf8427e\"\n}"
    }
  ]
}
```

## OCI CLI による動的グループとポリシーの作成

管理者ワークステーションからホームリージョンに対して新しい動的グループをプロビジョニングする際は、マッチングルール文字列と対象のアイデンティティドメインまたはテナンシコンパートメントを指定します。

```bash
# AppWorkers 内にあり、かつ Role=batch タグが付いたインスタンスに一致する動的グループを作成
oci iam dynamic-group create \
  --compartment-id "$TENANCY_OCID" \
  --name "app-workers-dg" \
  --description "AppWorkers 内のバッチワーカーコンピュートインスタンス" \
  --matching-rule "All {instance.compartment.id = '$APP_WORKERS_COMPARTMENT_OCID', tag.Operations.Role.value = 'batch'}"

# その動的グループ用に最小権限ポリシーを AppStorage にアタッチ
oci iam policy create \
  --compartment-id "$APP_STORAGE_COMPARTMENT_OCID" \
  --name "AppWorkers-Object-Write" \
  --description "バッチワーカーが exports-prod 内のオブジェクトを管理できるようにする" \
  --statements '["Allow dynamic-group app-workers-dg to manage objects in compartment AppStorage where target.bucket.name='\''exports-prod'\''"]'
```

**リソースプリンシパル** を使用する OCI Function の場合は、`instance.compartment.id` を `All {resource.type = 'fnfunc', resource.compartment.id = '$FUNCTIONS_COMPARTMENT_OCID'}` に置き換え、Python の関数コード内で `oci.auth.signers.get_resource_principals_signer()` を初期化します。コンテナイメージ内に `~/.oci/config` ファイルを含める必要はありません。

:::warning 動的グループの運用上の落とし穴
- **「バックアップとして」インスタンス上に静的 API キーを残す**: コンピュート VM 上に `~/.oci/config` を残すと、意図せずユーザー認証情報へフォールバックするリスクが生じ、パスワードレスのセキュリティ衛生に反します。`--auth instance_principal` を検証できたら、静的キーは必ず削除してください。
- **`All` を意図していた箇所で `Any` を使う**: `Any {instance.compartment.id = '...', tag.Env.value = 'prod'}` と書くと、タグを持たない同じコンパートメント内のすべての VM と、他コンパートメントにあるタグ付きのすべての VM にメンバーシップが付与されてしまいます。
- **カスタムドメインの動的グループでドメインプレフィックスを忘れる**: `AppsDomain` というカスタムアイデンティティドメイン内に動的グループを作成した場合、IAM ポリシーでは必ず `dynamic-group 'AppsDomain'/'app-workers-dg'` を参照する必要があります。
- **時刻同期の放置**: インスタンスプリンシパルのトークンリクエストにはタイムスタンプによる署名が含まれるため、カスタム Linux VM イメージで NTP の時刻ずれが大きくなると `NotAuthenticated` エラーが発生します。
:::

:::exam-lens 試験対策: 動的グループとプリンシパル (oci-4.2)
`oci-4.2` では次の 3 つのルールを覚えておきましょう。(1) コンピュートインスタンス (インスタンスプリンシパル) または Functions などの PaaS サービス (リソースプリンシパル) がディスクに認証情報を保存せず OCI API を呼び出す必要がある場合は、必ず **動的グループ + IAM ポリシー** を使用すること。(2) **`All { ... }`** はすべてのルールの一致を要求するのに対し、**`Any { ... }`** はいずれか 1 つのルールが一致すれば適用されること。(3) コンピュートは `instance.id` / `instance.compartment.id` を使用し、Functions やその他のサービスは `resource.type` / `resource.compartment.id` を使用すること。
:::
