---
id: ghc-l-2.4b
exam: github-copilot
lang: ja
title: REST APIを使用したCopilotのアクティビティ監査とサブスクリプション管理
summary: エンタープライズおよびOrganizationの監査ログでポリシーとシートの変更を追跡し、GitHub REST APIを使用してCopilotシート管理を自動化します。
---

## シナリオ

コンプライアンス監査の後、セキュリティチームは、Copilotシートの割り当てまたは取り消し、ポリシーの切り替え、GitHub.comでのエージェントによるアクティビティが発生するたびに記録した週次レポートを求めています。一方、IT運用チームは、GitHub UIを操作する代わりにAPIを通じてシート数を確認し、エンジニアリングチームのCopilot Businessライセンスを割り当てたり削除したりするオンボーディングスクリプトを自動化したいと考えています。監査ログのクエリとGitHub Copilot REST APIを組み合わせる必要があります。

## 知っておくべきこと

### Copilot監査ログイベントの活用

エンタープライズおよびOrganizationの管理者は、GitHub.comの **Settings > Audit log** でCopilotのガバナンスイベントを確認します。監査ログには、Copilotアクティビティの主なカテゴリが2つ記録されます。

- **プラン、ポリシー、ライセンスの変更（`action:copilot`）**: シートの割り当て（`copilot.cfb_seat_assignment_created`）、シートの削除、Copilotのポリシーや設定の変更などのイベントを記録します。チームベースのシート割り当てでは、`copilot.cfb_seat_added`イベントの実行者が、チームメンバーシップを変更した個人ではなく、システムや自動化フローを示す場合があることに注意してください。
- **GitHub.comでのエージェントアクティビティ（`actor:Copilot`）**: GitHub Webサイト上でCopilotエージェントが実行したリポジトリアクション（ブランチやpull requestの作成など）を記録します。

監査ログに関する重要な運用上の境界は次のとおりです。

1. **保持期間**: GitHubが保持する監査ログ履歴は**180日間**です。より長いコンプライアンス期間が必要なOrganizationは、監査ログを継続的に外部のSIEMプラットフォームへストリーミングしてください。
2. **ローカルクライアントのプロンプトは対象外**: GitHub監査ログには、IDE内で入力したプロンプトやローカルのCopilot CLIなど、ローカルクライアントのセッションデータは**記録されません**。ローカルCLIのテレメトリが必要なチームは、カスタムフックまたはOpenTelemetryや監視のインテグレーションを別途設定する必要があります。

### REST APIを使用したCopilotサブスクリプションの管理

GitHubは、`/orgs/{org}/copilot/billing`配下に専用のREST APIエンドポイントを用意しています。Organizationのオーナーや自動化パイプラインは、これらのエンドポイントを使ってサブスクリプションを確認し、プログラムからシートの割り当てを管理できます。

- **`GET /orgs/{org}/copilot/billing`**: OrganizationのCopilotサブスクリプションの概要を返します。シートの内訳（合計、今サイクルで追加された数、キャンセル保留中の数）と有効な機能ポリシーが含まれます。
- **`GET /orgs/{org}/copilot/billing/seats`**: 現在のCopilotシート割り当てをすべて一覧表示します。割り当て先、割り当てを行ったチーム、`last_activity_at`、`last_activity_editor`が含まれ、管理者は非アクティブなライセンスを回収できます。
- **`POST /orgs/{org}/copilot/billing/selected_teams`**および**`DELETE /orgs/{org}/copilot/billing/selected_teams`**: 指定したチームスラッグ（`selected_teams` JSON配列）のCopilotシートを付与または取り消します。
- **`POST /orgs/{org}/copilot/billing/selected_users`**および**`DELETE /orgs/{org}/copilot/billing/selected_users`**: 個別のユーザー名（`selected_usernames` JSON配列）のCopilotシートを付与または取り消します。

Organizationのオーナーがメンバーにアクセス権を付与すると、そのユーザーが初めてCopilotを開くタイミングに関係なく、シートの課金が直ちに始まります。また、サイクルの途中で追加されたシートは、請求サイクルの残り期間に応じて日割り計算されます。

### 認証と必要なAPI権限

Organizationのオーナー、またはオーナーの代理として動作する認可済みトークンのみが、REST APIを使用してCopilot BusinessまたはCopilot Enterpriseのサブスクリプションを管理できます。

- **Classic PATまたはOAuth token**: 読み取りエンドポイントには`manage_billing:copilot`または`read:org`が必要です（書き込みエンドポイントには`manage_billing:copilot`が必要です）。
- **Fine-grained PATまたはGitHub App token**: **GitHub Copilot Business**のOrganization権限（`GET`エンドポイントには`read`、`POST`/`DELETE`エンドポイントには`write`）、または該当する場合は**Administration**のOrganization権限が必要です。

| エンドポイント / クエリ | 目的 | 必要な権限 / フィルター | 主な出力または効果 |
| --- | --- | --- | --- |
| `action:copilot` | 監査ログでポリシーとライセンスのイベントを確認 | EnterpriseまたはOrgのAudit log | 過去`180`日間の`copilot.*`イベントを表示 |
| `actor:Copilot` | GitHub.comでのエージェントアクションを監査 | EnterpriseまたはOrgのAudit log | Copilotによるブランチ、PR、アクションを一覧表示 |
| `GET /orgs/{org}/copilot/billing` | シート数とOrgのポリシーを確認 | `manage_billing:copilot` / `read:org` | シートの内訳とポリシーの概要 |
| `GET /orgs/{org}/copilot/billing/seats` | アクティブなシートとアイドル状態のシートを監査 | `manage_billing:copilot` / `read:org` | 割り当て先、`last_activity_at`、`last_activity_editor` |
| `POST .../selected_teams` | チームにシートを割り当て | `manage_billing:copilot`（write） | アクセス権を付与し、シートの按分課金を開始 |
| `DELETE .../selected_users` | 個別のシートを取り消し | `manage_billing:copilot`（write） | サイクル終了時のシートキャンセルを予約 |

## 実際の動作

まず、GitHub Enterpriseの監査ログUI、またはGitHubの検索修飾子を使った監査ログAPI経由で、最近のライセンスイベントとエージェントイベントを確認します。

```text
# すべてのCopilotポリシーとシート割り当ての変更を表示
action:copilot

# 新たに作成されたシート割り当てに絞り込む
action:copilot.cfb_seat_assignment_created

# GitHub.comでのエージェントアクティビティを確認
actor:Copilot
```

次に、`curl`を使用してOrganizationのサブスクリプション状況を照会し、割り当て済みシートの一覧から非アクティブなシートを特定します。

```sh
# 1. Copilotサブスクリプションの概要とポリシー設定を取得
curl -L \
  -H "Accept: application/vnd.github+json" \
  -H "Authorization: Bearer $GH_ADMIN_TOKEN" \
  -H "X-GitHub-Api-Version: 2026-03-10" \
  https://api.github.com/orgs/acme-eng/copilot/billing

# 2. last_activity_atを確認するため、割り当て済みシートをすべて一覧表示
curl -L \
  -H "Accept: application/vnd.github+json" \
  -H "Authorization: Bearer $GH_ADMIN_TOKEN" \
  -H "X-GitHub-Api-Version: 2026-03-10" \
  "https://api.github.com/orgs/acme-eng/copilot/billing/seats?per_page=100"
```

3つ目に、新しいエンジニアリングチームのオンボーディングや、退職する契約社員のオフボーディングを自動化します。

```sh
# backend-platformチームにCopilotシートを割り当て
curl -L -X POST \
  -H "Accept: application/vnd.github+json" \
  -H "Authorization: Bearer $GH_ADMIN_TOKEN" \
  -H "X-GitHub-Api-Version: 2026-03-10" \
  https://api.github.com/orgs/acme-eng/copilot/billing/selected_teams \
  -d '{"selected_teams":["backend-platform"]}'

# 1人のユーザーのCopilotシートを取り消し
curl -L -X DELETE \
  -H "Accept: application/vnd.github+json" \
  -H "Authorization: Bearer $GH_ADMIN_TOKEN" \
  -H "X-GitHub-Api-Version: 2026-03-10" \
  https://api.github.com/orgs/acme-eng/copilot/billing/selected_users \
  -d '{"selected_usernames":["contractor-alex"]}'
```

ライセンスのクリーンアップを自動化する場合、シートを取り消す前に`/billing/seats`の`last_activity_at`を照合し、一時休暇中の開発者をHRポリシーに従って扱えるようにしてください。また、監査イベントは180日を超えて保持できるよう、SIEMに保存してください。

## よくある落とし穴

- **開発者のローカルIDEプロンプトを監査ログで検索する**: ローカルの補完候補やIDEのチャットプロンプトはエンタープライズ監査ログに保存されません。記録されるのはプラン、ポリシー、シート、GitHub.comでのエージェントイベントのみです。
- **`repo`スコープのみのトークンをCopilot billingエンドポイントに使用する**: Copilotユーザー管理エンドポイントには、Classic tokenの場合は`manage_billing:copilot`（読み取り専用の呼び出しでは`read:org`）、Fine-grained tokenの場合は**GitHub Copilot Business**権限が必要です。
- **シートの課金はIDEへの初回サインイン時に始まると考える**: ユーザーがCopilotを一度も開かなくても、シートを割り当てた時点で課金が始まります。
- **複数年のコンプライアンスに180日間のGitHub監査ログだけを頼る**: SIEMストリーミングを設定していない場合、180日より前のイベントはGitHubの監査ログから失効します。
- **`selected_usernames`ではなく`selected_users`をpayloadに指定する**: `selected_users`エンドポイントが受け付けるJSONキーは`selected_usernames`です。一方、`selected_teams`が受け付けるキーは`selected_teams`です。

## 試験のポイント

- 監査ログの修飾子（`action:copilot`、`action:copilot.cfb_seat_assignment_created`、`actor:Copilot`）、**180日間**の保持期間、SIEMへのストリーミングの推奨、ローカルプロンプトは記録されないことを把握する。
- `/orgs/{org}/copilot/billing`配下にある主要なCopilot REST APIエンドポイント（`/billing`、`/billing/seats`、`/billing/selected_teams`、`/billing/selected_users`）と、それぞれのHTTPメソッドを覚える。
- 必要なトークン権限（`manage_billing:copilot`、`read:org`、またはFine-grained tokenの**GitHub Copilot Business** Organization権限）を確認する。
- Copilotシートの課金は割り当て時に開始され、サイクル途中の追加分は日割り計算されることを理解する。

## まとめ

- EnterpriseおよびOrganizationの監査ログには、Copilotのポリシー変更、シートイベント（`action:copilot`）、GitHub.comでのエージェントアクション（`actor:Copilot`）が180日間記録されます。
- ローカルクライアントのプロンプトはGitHub監査ログの対象外です。長期保持とアラートのため、監査ログをSIEMにストリーミングしてください。
- Copilotユーザー管理REST API（`/orgs/{org}/copilot/billing*`）を使うと、Organizationのオーナーはシートを確認し、`last_activity_at`を追跡し、チームやユーザーを追加または削除できます。
- Fine-grained tokenには`GitHub Copilot Business`のOrganization権限が必要です。Classic tokenでは`manage_billing:copilot`または`read:org`を使用します。
