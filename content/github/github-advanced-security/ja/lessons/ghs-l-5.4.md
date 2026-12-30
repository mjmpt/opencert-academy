---
id: ghs-l-5.4
exam: github-advanced-security
lang: ja
title: "セキュリティロール、委任例外、およびスイート横断ガバナンスの調整"
summary: "最小権限の Security Manager およびリポジトリ権限を割り当て、委任されたアラート却下とプッシュ保護バイパスを強制し、スイート横断ガバナンスを統合します。"
---

:::brief エンジニアリング速度と監査承認の分離
ある医療ソフトウェア組織の SOC 2 監査において、監査人は 2 つのガバナンス上のギャップを指摘しました。リポジトリへの書き込みアクセス権を持つ開発者がピア承認なしで CodeQL アラートを直接却下できてしまっている点と、120 個のリポジトリ全体で Security Overview を閲覧したいだけのためにセキュリティエンジニアに完全な Organization Owner 権限が付与されていた点です。AppSec アナリストに Organization Owner を付与することは最小権限の原則に反し、開発者による無制限の却下は職務分掌を損ないます。GitHub の Security Manager ロールと委任例外ワークフローにより、両方のギャップを解消できます。
:::

## セキュリティロールと最小権限の境界

効果的なガバナンスでは、単一のチームが不要な破壊的権限を持たないよう、**コード作成**、**セキュリティ監督**、および**組織管理**を明確な GitHub ロールに分割します。

| ロール | 組織全体でのコードアクセス | セキュリティアラートの可視性とトリアージ | 組織のセキュリティ構成と課金 | 主な割り当て対象 |
|---|---|---|---|---|
| **Organization Owner** | すべての組織リポジトリに対するフル管理権限 (有効な場合) | すべての組織リポジトリおよび Security Overview へのフルアクセス | 組織設定全体、課金、ロール割り当て | プラットフォームエンジニアリングリード (少人数グループ) |
| **Security Manager** | すべての組織リポジトリに対する**読み取りアクセス** (デフォルトではコードのプッシュやリポジトリ削除は不可) | すべてのセキュリティアラート、Security Overview、キャンペーン、および却下/バイパス承認に対する**書き込みアクセス** | セキュリティ設定、アラートルール、カスタムパターンの構成 (許可されている場合) | AppSec / SecOps チーム (GitHub チーム経由で割り当て) |
| **Repository Admin** | 割り当てられたリポジトリのみに対するフル管理権限 | 割り当てられたリポジトリのアラートの表示と管理 (強制構成や委任却下で制限されていない限り) | 組織強制によってロックされていないリポジトリレベル設定の管理 | テックリードまたはリポジトリメンテナー |
| **Developer (Write / Maintain)** | 割り当てられたリポジトリへのブランチプッシュ、PR 作成 | アラートの閲覧 (セキュリティアラートアクセスが付与されている場合)。組織構成の編集は不可 | なし | 機能開発エンジニア |

専任の AppSec チームに (**Organization Settings > Security > Security managers** または **Access > Organization roles** から) **Security Manager** ロールを割り当てると、アナリストはリポジトリ削除、課金変更、組織全体のメンバーシップ変更を行える権限を持つことなく、組織内のすべてのリポジトリのコード読み取りアクセス権と、すべてのコードスキャン、シークレットスキャン、および Dependabot アラートへの書き込みアクセス権を取得できます。

## 委任例外: アラート却下とプッシュ保護バイパス

ガバナンスポリシーによって開発者がセキュリティゲートを単独で無効化することが禁じられている場合、GitHub は並行する 2 つの **委任例外 (delegated exception)** メカニズムを提供します。

1. **委任されたアラート却下 (Delegated alert dismissal / Code Security)**: セキュリティ構成またはリポジトリ設定内で構成します。有効にすると、`Write` または `Maintain` アクセス権を持つ開発者は**コードスキャンや Dependabot アラートを直接却下できなくなります**。代わりに **Dismiss** をクリックすると、理由 (`false positive`、`won't fix`、または `used in tests`) と正当化コメントを指定した **却下リクエスト (dismissal request)** が提出されます。指定されたレビュー担当者、具体的には **Organization Owner** および **Security Manager** (またはカスタム指定されたチーム/ロール) がリクエストを受け取り、証跡を確認して却下を **承認 (approve)** または **却下 (deny)** します。承認されるまでアラートはオープンのままとなり、PR 保護チェックもブロックされた状態を保ちます。
2. **委任バイパス (Delegated bypass / Secret Protection Push Protection)**: Secret Protection 配下のセキュリティ構成で構成します。有効にすると、`git push` で Push Protection が作動した開発者は手軽なクリックだけで自己バイパスできなくなります。開発者はそのシークレットが誤検知、テスト用認証情報、または一時的リスクである理由を説明する **バイパスリクエスト (bypass request)** を提出します。**Security Manager** または指定されたレビュー担当者がリポジトリの **Security > Requests** キューでリクエストを検査し、一時的なプッシュバイパスを承認または拒否することで、永続的な監査ログエントリが生成されます。

:::exam-lens 委任された却下と委任バイパスの違い
どちらの機能も、正当な作業を止めることなく**二人体制の整合性 (two-person integrity)** を強制します。**委任されたアラート却下** は検出後の **Code Security** (および Dependabot) アラートのクローズを制御し、**委任バイパス** は `git push` 時の **Secret Protection Push Protection** の上書きを制御します。どちらのワークフローでも、**Security Manager** が Organization Owner と並ぶデフォルトの中央レビュー担当者として機能します。
:::

以下のポリシーエバリュエーターで、ロール権限と委任ポリシーがどのように相互作用するかを確認しましょう。

```oca-lab
{
  "id": "ghs-l-5-4-delegated-policy",
  "type": "policy",
  "title": "委任された却下と Security Manager ガバナンスを評価する",
  "prompt": "最小権限を強制するようにルールを切り替えてください。Developer はアラートの読み取りと却下リクエストの提出が可能で、Security Manager はリポジトリを削除することなく却下リクエストを承認しセキュリティキャンペーンを管理でき、開発者による直接却下は明示的にブロックされる必要があります。",
  "trademark": "GitHub ドキュメントに基づくブラウザシミュレーション。GitHub および GitHub Advanced Security は GitHub, Inc. の商標です。OpenCert Academy は GitHub と提携しておらず、承認も受けていません。",
  "rules": [
    {
      "id": "dev-submit-dismiss-req",
      "effect": "ALLOW",
      "subject": "developer_write",
      "action": "alert:RequestDismissal",
      "resource": "repo:payments-api",
      "enabled": true
    },
    {
      "id": "dev-direct-dismiss",
      "effect": "ALLOW",
      "subject": "developer_write",
      "action": "alert:DismissDirectly",
      "resource": "repo:payments-api",
      "enabled": true
    },
    {
      "id": "delegated-dismiss-lock",
      "effect": "DENY",
      "subject": "developer_write",
      "action": "alert:DismissDirectly",
      "resource": "repo:payments-api",
      "enabled": false
    },
    {
      "id": "sec-mgr-approve-dismiss",
      "effect": "ALLOW",
      "subject": "security_manager",
      "action": "alert:ApproveDismissal",
      "resource": "org:acme-med",
      "enabled": false
    },
    {
      "id": "sec-mgr-delete-repo",
      "effect": "ALLOW",
      "subject": "security_manager",
      "action": "repo:Delete",
      "resource": "org:acme-med",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "Developer がコードスキャンの却下リクエストを提出する",
      "subject": "developer_write",
      "action": "alert:RequestDismissal",
      "resource": "repo:payments-api",
      "expect": "ALLOW",
      "explain": "Developer は引き続きレビュー用に正当な理由付きの却下リクエストを提出できるよう許可される必要があります。"
    },
    {
      "label": "Developer がレビューなしでアラートを直接却下しようとする",
      "subject": "developer_write",
      "action": "alert:DismissDirectly",
      "resource": "repo:payments-api",
      "expect": "DENY",
      "explain": "開発者による直接却下に対して明示的な DENY を強制するため、delegated-dismiss-lock を有効にしてください。"
    },
    {
      "label": "Security Manager が保留中の却下リクエストを承認する",
      "subject": "security_manager",
      "action": "alert:ApproveDismissal",
      "resource": "org:acme-med",
      "expect": "ALLOW",
      "explain": "Security Manager が例外をレビューして承認できるよう、sec-mgr-approve-dismiss を有効にしてください。"
    },
    {
      "label": "Security Manager がリポジトリを削除しようとする",
      "subject": "security_manager",
      "action": "repo:Delete",
      "resource": "org:acme-med",
      "expect": "DENY",
      "explain": "Security Manager が破壊的な管理権限を持たず最小権限の監督権限のみを保持するよう、sec-mgr-delete-repo を無効にしてください。"
    }
  ]
}
```

## チーム間のアラート所有権とスイート横断ルールセット

グローバルダッシュボードでアラートが所有者不在のまま放置されると、ガバナンスは破綻します。高い成果を上げている GitHub 組織は、責任を明確に割り振るために次の 3 つの仕組みを連携させています。

1. **チーム所有権と Security Overview フィルタリング**: すべてのリポジトリを所有するエンジニアリングチーム (`admin`、`maintain`、または `write` チーム権限) にマッピングし、`.github/workflows/`、`.github/codeql/`、`auth/` などの重要パスに `CODEOWNERS` を割り当てます。Security Manager は **Security Overview** をチーム別にフィルタリングし、事業部門ごとのアラート露出状況と平均修正時間を測定します。
2. **チーム間コラボレーションのためのセキュリティキャンペーン**: キャンペーンマネージャーは特定のチームのリポジトリを対象としたスコープ指定キャンペーンを作成し、ガイダンスと Autofix プロンプトを添付します。一方、エンジニアリングリードはリポジトリの Security タブ内で期日を追跡します。
3. **スイート横断ルールセットと強制**: **Repository Rulesets** (`main` へのマージ前に CodeQL ステータスチェック、コードスキャン重大度しきい値、署名済みコミットまたは PR レビューを要求) と **Enforced Security Configurations** (組織内のすべてのリポジトリで Secret Protection、Push Protection、委任バイパス、Dependency Review、および CodeQL default setup をロック) を組み合わせます。強制された構成により個別のリポジトリ管理者が Push Protection や Code Security をオフにできなくなり、リポジトリルールセットにより必須ステータスチェックのバイパスが防がれるため、Code Security、Secret Protection、Supply Chain Security 全体で両方のレイヤーが互いに補強し合います。

:::warning 強制されていない機能はリポジトリ管理者が無効化できる
**Enforce configuration** を選択せずに組織全体へカスタムセキュリティ構成を適用すると、Repository Admin がリポジトリの **Settings > Code security** に移動して Push Protection や CodeQL default setup をオフにできてしまいます。設定をロックしたまま維持するため、本番および規制対象リポジトリ階層では **Enforce** を使用してください。
:::

## 例外とロール境界の経時的な監査

適切に設計された委任ワークフローであっても、チームの再編や一時的な例外が元のインシデントチケットの期限を超えて存続すると、徐々に逸脱が生じます。3 つの具体的なシグナルを用いて、軽量な月次ガバナンスレビューを確立してください。

- **委任バイパス監査ログ**: 組織の監査ログからプッシュ保護バイパスイベントおよび却下承認をエクスポートします。承認されたすべての例外が有効な変更チケットに紐づいており、承認した Security Manager の名前が記録されていること、さらに実際の資格情報が一時的にでも露出した場合はシークレットのローテーションが起動されていることを確認します。
- **ロールメンバーシップレビュー**: **Security Manager** ロールが広範な開発者グループではなく専任の AppSec またはセキュリティエンジニアリングチームに割り当てられていることを検証し、Organization Owner メンバーシップが緊急時対応用の管理者のみに厳格に限定されていることを確認します。
- **構成ドリフトチェック**: 組織のセキュリティ構成 API を照会し、新規作成されたリポジトリが public、private、internal のいずれであっても意図した **Default for new repositories** 構成を自動的に継承しており、強制境界の外に残された未管理の本番サービスがゼロであることを確認します。

明確なロール分離と定期的な例外監査を組み合わせることで、リポジトリ、チーム、脅威モデルが変化しても予防的統制が有効に機能し続けているという検証可能な証跡を監査人に提示できます。

:::predict 確認前に予測してみましょう: Organization Owner が `appsec-analysts` チームに Security Manager ロールを割り当て、強制された組織セキュリティ構成で **Delegated alert dismissal** を有効にしました。`Write` アクセス権を持つ開発者が、`main` 上の Medium SQL インジェクションアラートを `Won't fix` として却下しようとしました。どうなりますか。
GitHub は即座の却下をブロックし、その操作を **却下リクエスト (dismissal request)** に変換します。アラートは `open` のままとなり、`appsec-analysts` のメンバー (**Security Manager** として) または Organization Owner がリクエストをレビューして承認するまで、アラートは `dismissed` に遷移しません。
:::

医療ソフトウェア監査に立ち返ると、組織は AppSec アナリストへの Organization Owner 付与を **Security Manager** ロールに置き換え、**委任されたアラート却下** および **委任プッシュ保護バイパス** を強制し、`main` ブランチのルールセットと組み合わせた強制カスタムセキュリティ構成によって Code Security と Secret Protection をロックしました。
