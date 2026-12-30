---
id: ocif-l-3.3b
exam: oracle-1z0-1085-26
lang: ja
title: "ポリシー、動的グループ、フェデレーション、MFA、および最小権限"
summary: "動詞とリソースタイプを用いて OCI IAM ポリシーステートメントを記述し、ワークロード向けに Dynamic Groups を構成し、企業 SSO をフェデレーションして MFA を強制します。"
---

:::brief IAM 最小権限監査の指摘事項
内部セキュリティ監査で、OCI テナンシにおける 2 つの問題が指摘されました。アプリケーション VM 上で動作するカスタム Python スクリプトが Object Storage へログをアップロードするために管理者の長期的な静的 API キーをディスクに保存していること、そして運用担当者が企業のシングルサインオンプロバイダを使わずに個別のローカル OCI パスワードを保持していることです。静的キーを **Dynamic Groups** に置き換え、**フェデレーション + MFA** を統合し、**IAM ポリシーの動詞**を引き締めることで、両方の指摘をきれいに解決できます。
:::

## OCI IAM ポリシーステートメントの構造

**OCI IAM Policy** は、どのグループがどこで何を実行できるかを指定する、人間が読める 1 つ以上の `Allow` ステートメントを含んだドキュメントです。一部のクラウドプロバイダとは異なり、**OCI IAM ポリシーには明示的な `Deny` ステートメントが存在しません**。すべてのアクセスは暗黙的に拒否された状態から始まり、ポリシーは特定の権限を許可 (`Allow`) するのみです。

すべての標準 OCI ポリシーステートメントは、次の構文に従います。

`Allow <subject> to <verb> <resource-type> in <location> [where <conditions>]`

各構成要素は明確な役割を持ちます。

1. **Subject (主体)**: `group <group_name>`、`dynamic-group <dg_name>`、または `any-user` (機密性の高い権限では `any-user` を避けてください)。
2. **Verb (動詞)**: リソースタイプに対するアクセスレベルを定義します。権限が最も少ないものから多いものへ厳密に順序付けられています。
   - **`inspect`**: リソースの一覧表示と基本メタデータの閲覧 (機密データや認証情報は含まない)。
   - **`read`**: `inspect` に加えて、実際のリソース内容と完全なメタデータの読み取り (例: オブジェクトのダウンロードや設定ファイルの読み取り)。
   - **`use`**: `read` に加えて、既存リソースの使用または更新 (例: 既存サブネットへの VM の起動、VM の起動・停止)。ただし、対象リソースタイプ自体の作成または削除は含みません (サービス固有のわずかな例外あり)。
   - **`manage`**: `use` に加えて、そのリソースタイプの作成、更新、削除を行う完全な権限。
3. **Resource-type (リソースタイプ)**: 集約ファミリ (`all-resources`、`virtual-network-family`、`instance-family`、`object-family`) または特定のリソース (`buckets`、`objects`、`vcns`、`autonomous-databases`) を指定できます。
4. **Location (場所)**: `tenancy` (テナンシ全体に適用) または `compartment <compartment_name>` (あるいはネストされたパス `compartment Parent:Child`) のいずれかです。
5. **Conditions (任意の `where` 句)**: タグ、ターゲットバケット名、IP **Network Source**、またはリクエスト属性によってステートメントの適用範囲を絞り込みます (`where target.bucket.name='app-logs'`)。

| OCI IAM 動詞 | メタデータ表示 / 一覧 | データ / 設定の読み取り | 既存リソースの変更 / アタッチ | リソースの作成と削除 |
|---|---|---|---|---|
| **`inspect`** | 可 | 不可 | 不可 | 不可 |
| **`read`** | 可 | 可 | 不可 | 不可 |
| **`use`** | 可 | 可 | 可 (更新 / アタッチ) | 不可 |
| **`manage`** | 可 | 可 | 可 | 可 |

:::exam-lens 1Z0-1085-26 における適切な IAM ポリシー動詞の選択
試験問題で説明されている具体的なタスクに細心の注意を払ってください。
- オブジェクトの中身を読まずに、**インベントリの一覧表示とリソース名・タグの確認だけ**を必要とする監査人 → **`inspect`**。
- ルートテーブルを変更したり VCN を削除したりせずに、**既存の VCN/サブネットへ VM をアタッチする**必要があるアプリ開発者 → **`use virtual-network-family in compartment Network`**。
- 自身のコンパートメント内で **Compute VM を作成、サイズ変更、および削除する**必要があるチームリーダー → **`manage instance-family in compartment TeamApp`**。
:::

## Dynamic Groups、Instance Principals、および Resource Principals

Compute インスタンス内にユーザーの API キーやパスワードをハードコードすると、認証情報の乱立やローテーション運用の負担が生じます。**Dynamic Groups** は、(Compute インスタンス、Autonomous Database、OCI Functions などの) **OCI リソース自体**をセキュリティプリンシパルとして扱うことでこれを解決します。

手動でユーザーをグループへ追加する代わりに、コンパートメント OCID、インスタンス OCID、定義タグなどの属性を使用して Dynamic Group に**マッチングルール (matching rule)** を定義します。

- Compute のマッチングルール例: `All {instance.compartment.id = 'ocid1.compartment.oc1..exampleapp'}`
- Functions のマッチングルール例: `All {resource.type = 'fnfunc', resource.compartment.id = 'ocid1.compartment.oc1..examplefn'}`

Dynamic Group がワークロードに一致したら、`dynamic-group <name>` を参照する IAM ポリシーを記述します (例: `Allow dynamic-group app-workers-dg to manage objects in compartment AppLogs where target.bucket.name='daily-logs'`)。Compute インスタンスは **Instance Principals** (OCI メタデータサービスからローカルに取得される短命の証明書) 経由で自動的に認証し、OCI Functions のような PaaS サービスは **Resource Principals** 経由で認証します。静的キーがディスクに触れることは一切ありません。

## アイデンティティフェデレーション、シングルサインオン (SSO)、および MFA

数百人の従業員向けに個別のローカルクラウドパスワードを管理すると、サポート負荷が高まり、退職時にもリスクが残ります。**Identity Federation (アイデンティティフェデレーション)** は、**SAML 2.0** または **OIDC** を使用して OCI Identity Domain を外部の企業 **Identity Provider (IdP)** (Oracle Identity Cloud Service、Microsoft Entra ID、Okta、Ping Identity など) へ接続します。

- **一元化された認証と退職処理**: 従業員は企業の SSO 認証情報を使用して OCI コンソールにサインインします。企業ディレクトリ側で従業員アカウントを無効化すれば、誰かがローカル OCI ユーザーアカウントを手動で無効化するのを待つことなく、即座に OCI コンソールへのサインインが遮断されます。
- **グループマッピング**: 企業 IdP からの SAML/OIDC グループクレームを Identity Domain 内の OCI IAM グループへ直接マッピングすることで、エンジニアがプロジェクトチームへ参加・離脱する際もロール割り当てが自動的に同期されます。
- **Multi-Factor Authentication (MFA)**: サインイン時に第 2 の検証要素 (認証アプリの TOTP、FIDO2/WebAuthn ハードウェアキー、またはプッシュ通知) を強制します。OCI Identity Domains では、管理者が **Sign-On Policies** を構成し、すべての管理者および人間ユーザーに対して (OCI Identity Domains ネイティブまたはフェデレーション先の企業 IdP で) MFA を必須にします。

## 実践における最小権限の組み合わせ

クリーンな IAM ポリシーの作成は、タスクに必要な最小限の**動詞**、最小限の**リソースタイプ**、最も限定された**コンパートメント**を組み合わせることで実現します。

- **読み取り専用のコンプライアンス監査人**: `Allow group Auditors to inspect all-resources in tenancy` に加えて `Allow group Auditors to read audit-events in tenancy` を付与します。監査人は顧客のプライベートオブジェクトをダウンロードすることなく、インフラストラクチャの棚卸しと API ログの検査を実行できます。
- **タグまたはコンパートメントで制限された管理者**: ワークロードポリシーは `tenancy` ではなく `compartment Production:Payments` へ直接アタッチし、Vault キー管理やアイデンティティ管理のような特権操作には `where` 条件 (`where request.networkSource.name='CorpVPN'`) を追加します。
- **ワークロード自動化**: Compute VM、OKE ポッド、または OCI Functions 上のすべての静的ユーザー API キーを、`instance.compartment.id` または `resource.type` のマッチングルールを用いた **Dynamic Groups** に置き換え、メモリ上で認証情報が自動ローテーションされるようにします。

## 対話型判断ラボ: IAM 最小権限監査

以下の 3 つの IAM 監査チケットを順に確認し、運用を止めずに最小権限を強制する OCI 構成を選択してください。

```oca-lab
{
  "id": "ocif-l-3-3b-iam-audit-branch",
  "type": "branch",
  "title": "OCI IAM ポリシー、動的グループ、およびフェデレーションのチケット解決",
  "prompt": "3 つの IAM 監査指摘を確認し、それぞれについて最小権限を実現する OCI IAM 構成を選択してください。",
  "trademark": "Oracle Cloud Infrastructure のドキュメントに基づくローカル演習例です。Oracle および Oracle Cloud Infrastructure は、Oracle および/またはその関連会社の商標または登録商標です。OpenCert Academy は Oracle との提携関係になく、推奨も受けていません。",
  "start": "i1",
  "nodes": {
    "i1": {
      "prompt": "チケット 1: Python ワーカーを実行する Compute VM が、VM 上に静的 API キーを保存することなく、コンパートメント AppStorage 内のバケット app-logs にログファイルをアップロードする必要があります。",
      "choices": [
        {
          "label": "VM のコンパートメントに一致する Dynamic Group を作成し、where target.bucket.name='app-logs' で AppStorage 内のオブジェクト管理権限を付与する",
          "next": "i2",
          "verdict": "best",
          "outcome": "1 つのバケットに限定されたキーレスな Instance Principal 認証を実現",
          "explain": "Dynamic Groups により、Compute インスタンスは静的キーを保存せずに自動ローテーションされる短命トークンを使って Instance Principal として認証できます。"
        },
        {
          "label": "専用の IAM サービスユーザーを作成し、API 署名キーをダウンロードして /home/opc/.oci/ にコピーする",
          "next": "i2",
          "verdict": "avoid",
          "outcome": "長期的な静的認証情報がディスク上に残ってしまう",
          "explain": "Instance Principals が利用できる状況で Compute インスタンスに静的ユーザー API キーを置くことは、認証情報管理のベストプラクティスに反します。"
        },
        {
          "label": "app-logs バケットを書き込みアクセス付きでパブリックに設定する",
          "next": "i2",
          "verdict": "avoid",
          "outcome": "インターネットからの匿名アップロードを許可してしまう",
          "explain": "IAM 認証を回避するためにプライベートなログ用バケットをパブリックに公開してはいけません。"
        }
      ]
    },
    "i2": {
      "prompt": "チケット 2: DevTeam グループの開発者は、SharedNet コンパートメント内の VCN やサブネットを作成、変更、削除することなく、既存サブネットへ Compute インスタンスを起動する必要があります。",
      "choices": [
        {
          "label": "Allow group DevTeam to use virtual-network-family in compartment SharedNet を付与する",
          "next": "i3",
          "verdict": "best",
          "outcome": "ネットワーク管理権限を与えずに既存サブネットへの VNIC アタッチを許可",
          "explain": "'use' 動詞により、開発者は既存サブネットへインスタンスを配置でき、同時に VCN、ルートテーブル、ゲートウェイの変更は防げます。"
        },
        {
          "label": "Allow group DevTeam to manage virtual-network-family in compartment SharedNet を付与する",
          "next": "i3",
          "verdict": "avoid",
          "outcome": "過剰な権限であり開発者が VCN を削除したり 0.0.0.0/0 ゲートウェイを開放したりできてしまう",
          "explain": "'manage' 動詞は共有ネットワーク全体に対する作成、編集、削除の完全な権限を付与します。"
        },
        {
          "label": "Allow group DevTeam to inspect virtual-network-family in compartment SharedNet を付与する",
          "next": "i3",
          "verdict": "avoid",
          "outcome": "制限が強すぎて VNIC アタッチに 'use' が必要なため起動に失敗する",
          "explain": "'inspect' 動詞はメタデータの一覧表示のみを許可し、サブネットへのインスタンス VNIC のアタッチは許可しません。"
        }
      ]
    },
    "i3": {
      "prompt": "チケット 3: セキュリティ要件により、FinanceAdmins グループについて、仮にパスワードが盗まれた場合でも企業 VPN IP 範囲外からのコンソールログインをブロックする必要があります。",
      "choices": [
        {
          "label": "企業 VPN CIDR 用の IAM Network Source を構成し、Sign-On Policies で MFA を強制し、FinanceAdmins ポリシーに where request.networkSource.name='CorpVPN' を追加する",
          "verdict": "best",
          "outcome": "MFA と IP 制限付きポリシー適用を併用",
          "explain": "Network Sources は API およびコンソールの認可を信頼できる企業 IP 範囲に制限し、MFA はパスワード盗難によるログインを阻止します。"
        },
        {
          "label": "テナンシのルートコンパートメントに NSG をアタッチする",
          "verdict": "avoid",
          "outcome": "NSG は VCN VNIC にアタッチするものであり IAM ポリシーやコンソールログインには使えない",
          "explain": "Network Security Groups は VCN パケットトラフィックを制御するものであり、コンソールと API の認可は IAM Network Sources と Sign-On Policies が制御します。"
        },
        {
          "label": "IAM ポリシーに企業外 IP をブロックする Deny ステートメントを追加する",
          "verdict": "avoid",
          "outcome": "無効な構文であり OCI IAM ポリシーは Allow ステートメントのみをサポートする",
          "explain": "OCI IAM ポリシーには明示的な Deny キーワードがないため、where 条件付きの肯定的な Allow ステートメントまたは Sign-On Policies でアクセスを制限します。"
        }
      ]
    }
  }
}
```

:::predict 親コンパートメント `Networking` の下にある子コンパートメント `Hub` (`Root -> Networking -> Hub`) 内の `virtual-network-family` に対する権限を `NetAdmins` へ付与するには、コンパートメント階層のどこにポリシーを配置する必要がありますか。
ポリシーは **`Root`**、**`Networking`**、または **`Hub`** のいずれにも直接アタッチできます (`Root` にアタッチする場合は `in compartment Networking:Hub`、`Networking` または `Hub` にアタッチする場合は `in compartment Hub` を使用)。ポリシーは**下方向へ**継承されるため、`Hub` 自体にアタッチするとスコープが最も狭くなり、`Networking` にアタッチすると `Networking` 配下のすべての兄弟ネットワークコンパートメントをカバーできます。
:::

:::warning よくある IAM ポリシーとフェデレーションの誤り
- **OCI IAM ポリシーに明示的な `Deny` がないことを忘れる**: 広範な `Allow group ... to manage all-resources in tenancy` を `Deny` ルールで上書きできると期待せず、最初から `where` 条件付きの狭い `Allow` ステートメントを記述してください。
- **IAM ポリシーを書かずに Dynamic Group だけを作成する**: マッチングルールは*どのインスタンスがそのグループに属するか*を定義するだけです。`Allow dynamic-group` ポリシーでアクセスを付与するまで、Dynamic Group の権限はゼロのままです。
- **緊急時用のブレイクグラスアカウントで MFA を省略する**: 日常のユーザーが企業 SSO フェデレーションを利用している場合でも、ハードウェアまたは TOTP の MFA を有効化し、認証情報をオフラインで厳重に保管したローカルの緊急用管理者アカウントを維持してください。
:::

狭い範囲の `inspect` / `read` / `use` / `manage` 動詞、ワークロード向けの Dynamic Groups、SAML/OIDC フェデレーション、および MFA を組み合わせることで、すべてのコンパートメントにわたり監査可能で堅牢なアイデンティティガバナンスを維持できます。
