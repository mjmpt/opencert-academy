---
id: ghc-l-2.4b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-2.4
lang: ja
title: REST APIを使用したCopilotのアクティビティ監査とサブスクリプション管理
summary: エンタープライズおよびOrganizationの監査ログでポリシーとシートの変更を追跡し、GitHub REST APIを使用してCopilotシート管理を自動化します。
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/how-tos/administer-copilot/manage-for-enterprise/review-audit-logs
  title: Reviewing audit logs for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - action:copilot
  - actor:copilot
  - 180 days
- url: https://docs.github.com/en/rest/copilot/copilot-user-management
  title: REST API endpoints for Copilot user management (GitHub Docs)
  checked: 2026-12-18
  expect:
  - get copilot seat information and settings for an organization
  - manage_billing:copilot
  - github copilot business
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
コンプライアンス監査の後、セキュリティチームは、Copilotシートの割り当てまたは取り消し、ポリシーの切り替え、GitHub.comでのエージェントによるアクティビティが発生するたびに記録した週次レポートを求めています。一方、IT運用チームは、GitHub UIを操作する代わりにAPIを通じてシート数を確認し、エンジニアリングチームのCopilot Businessライセンスを割り当てたり削除したりするオンボーディングスクリプトを自動化したいと考えています。監査ログのクエリとGitHub Copilot REST APIを組み合わせる必要があります。
:::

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

:::predict 監査ログには、アクターが自動化システムであるシート割り当てイベントが記録されています。シートAPIでは、あるメンバーの `last_activity_at` が92日前です。この証拠だけで割り当てた個人を特定したり、シートを取り消したりできますか。

**回答:** できません。チーム単位の割り当てイベントでは、変更した人ではなくシステムや自動処理がアクターとして表示されることがあります。また、利用が古いというだけでは、人事ポリシー上そのシートを回収してよいとは判断できません。操作の前にチーム所属の証拠と、休職および回収に関する組織の規則を照合します。
:::

```oca-lab
{
  "id": "ghc-l-2.4b-audit-seat-review",
  "type": "branch",
  "title": "シート変更の前に証拠を確認する",
  "prompt": "合成した監査ログとシート記録を使い、レビュー可能な管理判断を行います。",
  "trademark": "合成した証拠を使うGitHub Copilot管理・ワークフロー学習用の例題です。",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "`backend-platform` のチーム単位の割り当てイベントでは、`actor: github-actions[bot]` となっています。シートAPIには `last_activity_at` が古いメンバーが1人いますが、チーム所属イベントや休職状況は添付されていません。次に行う、根拠に基づいた手順は何ですか。",
      "choices": [
        {
          "label": "古い利用時刻を理由に、直ちにシートを取り消す。",
          "verdict": "avoid",
          "outcome": "利用時刻が古いだけでは、メンバーが休職中か、HRポリシー上回収の対象かは分かりません。",
          "explain": "利用状況は確認の手掛かりとして扱い、回収前に組織の休職および回収ルールを適用します。"
        },
        {
          "label": "シートを割り当てた個人として `github-actions[bot]` を報告する。",
          "verdict": "avoid",
          "outcome": "このアクターフィールドは、チーム単位の割り当てに関する人間の判断者を示していません。",
          "explain": "イベントに自動処理が表示される場合があります。このアクターから個人を推測しないでください。"
        },
        {
          "label": "チーム所属の監査イベントと割り当てを照合し、変更前に承認済みの休職および回収ポリシーを確認する。",
          "verdict": "best",
          "outcome": "これにより、システムアクターを誤って個人に帰属させず、シートに対する操作の適格性を確認できます。",
          "explain": "チーム単位の割り当てイベントでは自動アクターが表示される場合があります。メンバーシップの証拠とポリシーを確認します。",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "ユーザーはチームを離れました。新しいシートレビューでは、個人への直接割り当てが別にあり、チーム経由のアクセスは残っておらず、取り消し保留中でもないことを確認しました。ポリシー上このシートの回収は許可されています。管理者は何を行い、何を記録すべきですか。",
      "choices": [
        {
          "label": "チームに割り当てられたシートをすべて削除し、苦情が出るか確認する。",
          "verdict": "avoid",
          "outcome": "この証拠ではチーム全体の削除を正当化できず、利用中メンバーのアクセスまで取り消す可能性があります。",
          "explain": "レビュー済みのアカウントと承認済みの操作に限定します。"
        },
        {
          "label": "`repo` 権限だけのトークンを使い、応答に本文がなければ成功したとみなす。",
          "verdict": "avoid",
          "outcome": "文書化された課金操作には課金管理権限が必要です。本文が空であることだけでは成功の証拠になりません。",
          "explain": "必要な認可を使い、応答と監査イベントを確認します。"
        },
        {
          "label": "承認済みの書き込み権限で、そのユーザー名の取り消しをスケジュールし、監査記録とAPI結果を保存する。",
          "verdict": "best",
          "outcome": "操作を対象アカウントに限定し、判断と結果を記録できます。",
          "explain": "選択したユーザーの削除は、課金サイクルの終了時に取り消しをスケジュールします。保留中の状態を確認して有効日を記録します。チームメンバーシップが別途アクセスを維持する可能性があります。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **開発者のローカルIDEプロンプトを監査ログで検索する**: ローカルの補完候補やIDEのチャットプロンプトはエンタープライズ監査ログに保存されません。記録されるのはプラン、ポリシー、シート、GitHub.comでのエージェントイベントのみです。
- **`repo`スコープのみのトークンをCopilot billingエンドポイントに使用する**: Copilotユーザー管理エンドポイントには、Classic tokenの場合は`manage_billing:copilot`（読み取り専用の呼び出しでは`read:org`）、Fine-grained tokenの場合は**GitHub Copilot Business**権限が必要です。
- **シートの課金はIDEへの初回サインイン時に始まると考える**: ユーザーがCopilotを一度も開かなくても、シートを割り当てた時点で課金が始まります。
- **複数年のコンプライアンスに180日間のGitHub監査ログだけを頼る**: SIEMストリーミングを設定していない場合、180日より前のイベントはGitHubの監査ログから失効します。
- **`selected_usernames`ではなく`selected_users`をpayloadに指定する**: `selected_users`エンドポイントが受け付けるJSONキーは`selected_usernames`です。一方、`selected_teams`が受け付けるキーは`selected_teams`です。
:::

:::exam-lens 試験のポイント
- 監査ログの修飾子（`action:copilot`、`action:copilot.cfb_seat_assignment_created`、`actor:Copilot`）、**180日間**の保持期間、SIEMへのストリーミングの推奨、ローカルプロンプトは記録されないことを把握する。
- `/orgs/{org}/copilot/billing`配下にある主要なCopilot REST APIエンドポイント（`/billing`、`/billing/seats`、`/billing/selected_teams`、`/billing/selected_users`）と、それぞれのHTTPメソッドを覚える。
- 必要なトークン権限（`manage_billing:copilot`、`read:org`、またはFine-grained tokenの**GitHub Copilot Business** Organization権限）を確認する。
- Copilotシートの課金は割り当て時に開始され、サイクル途中の追加分は日割り計算されることを理解する。
:::

## まとめ

- EnterpriseおよびOrganizationの監査ログには、Copilotのポリシー変更、シートイベント（`action:copilot`）、GitHub.comでのエージェントアクション（`actor:Copilot`）が180日間記録されます。
- ローカルクライアントのプロンプトはGitHub監査ログの対象外です。長期保持とアラートのため、監査ログをSIEMにストリーミングしてください。
- Copilotユーザー管理REST API（`/orgs/{org}/copilot/billing*`）を使うと、Organizationのオーナーはシートを確認し、`last_activity_at`を追跡し、チームやユーザーを追加または削除できます。
- Fine-grained tokenには`GitHub Copilot Business`のOrganization権限が必要です。Classic tokenでは`manage_billing:copilot`または`read:org`を使用します。
