---
id: ghc-l-2.4
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-2.4
lang: ja
title: 組織全体のポリシー管理と機能の利用可否
summary: エンタープライズと組織の Copilot ポリシーを設定し、ライセンス不要のレビューを含む Copilot code review を有効にして、IDE と GitHub.com で利用できる機能を管理します。
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/how-tos/administer-copilot/manage-for-organization/manage-policies
  title: Managing policies and features for GitHub Copilot in your organization (GitHub Docs)
  checked: 2026-12-18
  expect:
  - cannot override that setting at the organization level
  - opt in to preview features
  - copilot policies
- url: https://docs.github.com/en/copilot/how-tos/administer-copilot/manage-for-organization/enable-copilot-code-review
  title: Enabling GitHub Copilot code review in your organization (GitHub Docs)
  checked: 2026-12-18
  expect:
  - allow reviews without a copilot license
  - ai credit paid usage
  - copilot code review
- url: https://docs.github.com/en/copilot/reference/supported-surfaces-for-policies
  title: Supported surfaces for GitHub Copilot policies (GitHub Docs)
  checked: 2026-12-18
  expect:
  - supported surfaces
  - copilot in github mobile
  - mcp servers in copilot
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
エンタープライズ管理者は、1 つの GitHub Enterprise Cloud アカウントで `core-payments`、`internal-tools`、`sandbox-labs` の 3 つの GitHub 組織を管理しています。コンプライアンス要件として、すべての場所で公開コードと一致する候補をブロックし、`core-payments` では MCP servers を無効にしたまま、`sandbox-labs` ではテストできるようにし、個人用 Copilot シートを持たないコントラクターにも Copilot code review を有効にし、本番チームの IDE にプレビュー機能が表示されないようにする必要があります。エンタープライズと組織のポリシーを正確に設定する必要があります。
:::

## 知っておくべきこと

### エンタープライズと組織のポリシー階層および競合の解決

**Copilot Business** と **Copilot Enterprise** では、ガバナンスはエンタープライズレベル（**Enterprise > AI controls**）から始まり、組織（**Organization Settings > Copilot > Policies**）へと適用されます。GH-300 ではポリシーの優先順位を理解することが重要です。

- **エンタープライズの 3 状態コントロール**: ほとんどのポリシーでは、エンタープライズ所有者が **Enabled**（すべての組織で強制的に有効）、**Disabled**（すべての組織で強制的に無効）、**Let organizations decide**（各組織所有者に切り替えを委任）のいずれかを選びます。エンタープライズが `Enabled` または `Disabled` を強制すると、組織所有者にはロックされた設定が表示され、上書きできません。
- **エンタープライズから割り当てられたシート**: 組織ではなくエンタープライズレベルで直接 Copilot を付与されたユーザーは、"Let organizations decide" の管理対象ではありません。代わりに、エンタープライズ設定の **Policies for enterprise-assigned users** がそのユーザーの既定の状態を定義します。
- **複数組織および複数エンタープライズ間の競合**: 開発者が同じエンタープライズ内の複数の組織から Copilot シートを持ち、それらの組織が競合するポリシーを設定している場合、通常は**制限の緩い**ポリシーが適用されます（文書化された例外を除く）。一方、ユーザーが**異なるエンタープライズ**からシートを受け取る場合、ほとんどの場合、エンタープライズ間で**最も制限の厳しい**ポリシーが適用されます。個人サブスクライバーが Business または Enterprise プランに追加されると、個人プランはキャンセルされるため、個人設定で企業ポリシーを回避することはできません。

### Copilot code review ポリシーを有効にする

組織では、**Organization Settings > Copilot > Policies** で **Copilot code review** を有効にできます（エンタープライズによってロックされている場合を除く）。また、Copilot ライセンスを持たないプルリクエスト作成者もレビュー対象にできます。

1. 組織（またはエンタープライズ）に Copilot プランがあり、請求方法が登録されていることを確認します。組織が支払うコードレビューを有効にするだけなら、有料 Copilot シートの割り当ては必須ではありません。
2. **Billing** で **AI credit paid usage** を **Enabled** に設定するか、**Enabled for selected products** に設定して Copilot AI Credits の有料利用を有効にします。
3. **Copilot code review** を **Enabled** に設定します。
4. **Choose how members with a Copilot license are billed** を **Organization** に設定します（開発者の個人用 Pro クレジットが尽きてもレビューが停止しないようにします）。
5. **Allow reviews without a Copilot license** を有効にします。これにより、ライセンスを持たない組織コントリビューターからのプルリクエストも、組織の AI Credits で請求されて AI レビューを受けられます。

### IDE と GitHub.com で機能の利用可否を管理する

異なる Copilot のサーフェスと機能は、それぞれ別のポリシーで管理されます。

- **IDE とエディターの機能**: ポリシーでは、**Editor preview features**、**Suggestions matching public code**、**MCP servers in Copilot**（既定では無効）、**Configure models / custom models**、**Copilot Memory**、および別々のポリシーである **Copilot CLI** と **The GitHub Copilot app** を制御します。
- **GitHub.com と Mobile**: **Copilot in GitHub.com** は Web チャットとリポジトリ支援を制御し、有効にすると Business/Enterprise 向けの追加トグルが 2 つ表示されます。**Opt in to user feedback collection** と **Opt in to preview features** です。**Copilot in the cloud** はクラウドエージェントのセッション（クラウドサンドボックスと GitHub Actions）を制御します。子ポリシーの **Copilot in GitHub Mobile** は、モバイルアクセスを機能させるために親のクラウドポリシーとモバイルの子ポリシーの両方を有効にする必要があります。
- **サーフェスごとの適用範囲の違い**: すべてのポリシーがすべてのサーフェスに同じように適用されるわけではありません。たとえば、Copilot in the cloud はクラウドサンドボックス（対話型セッションの既定）と GitHub Actions（issue の割り当て時、または PR で `@Copilot` にメンションしたときに使用）に適用されます。また、MCP の検証済みコネクターはクラウドサンドボックスでは動作しますが、GitHub Actions のセッションでは動作しません。

| ガバナンス要件 | ポリシーレベルと設定 | 開発者への影響 |
| --- | --- | --- |
| 会社全体で公開コードとの一致をブロックする | Enterprise: `Suggestions matching public code` = `Disabled` (Blocked) | すべての組織でロックされ、組織所有者は一致を許可できない |
| 1 つの組織だけで MCP のテストを許可する | Enterprise: `MCP servers in Copilot` = `Let organizations decide`; `sandbox-labs` = `Enabled` | `sandbox-labs` のメンバーだけが MCP servers に接続できる |
| GitHub Mobile で Copilot を有効にする | Enterprise/Org: `Copilot in the cloud` = `Enabled` AND `Copilot in GitHub Mobile` = `Enabled` | アクセスには親ポリシーと子ポリシーの両方で許可が必要 |
| 未審査の IDE/Web ベータ機能を表示させない | Org: `Editor preview features` = `Disabled`; `Opt in to preview features` = unchecked | ユーザーには一般提供済みの機能だけが表示される |
| ライセンスのない作成者の PR をレビューする | Org: `Copilot code review` = `Enabled`, billed to `Organization`, `Allow reviews without a Copilot license` = on | 組織の AI Credits ですべての PR レビューを支払う |

## 実際の設定手順

エンタープライズのシナリオを、Enterprise AI controls から組織ポリシーへと順に設定します。

まず、**Enterprise** レベル（**Enterprise > AI controls > Copilot > Policies**）で次のように設定します。

1. **Suggestions matching public code** を **Disabled**（公開コードとの一致をブロック）に設定し、どの組織も知的財産の保護策を緩和できないようにします。
2. **MCP servers in Copilot** を **Let organizations decide** に設定し、`core-payments` では無効のまま、`sandbox-labs` では有効にできるようにします。
3. **Editor preview features** を **Disabled** に設定します（または、`sandbox-labs` だけでプレビューを試験する場合は **Let organizations decide** に設定します）。

次に、`core-payments`（**Organization Settings > Copilot > Policies**）を設定します。

1. **MCP servers in Copilot** が **Disabled** であることを確認します。
2. **Copilot in GitHub.com** が **Enabled** であり、**Opt in to preview features** が未選択であることを確認します。
3. **Billing** で **AI credit paid usage** と **Copilot code review** を有効にし、ライセンスを持つメンバーの請求先を **Organization** に設定して、**Allow reviews without a Copilot license** を有効にします。
4. **Copilot > Models** で、承認済みの本番モデルだけを許可し、未承認の実験的モデルを無効にします。

最後に、`core-payments` のテストアカウントでポリシーの継承を確認します。VS Code を開き、プレビュー機能と MCP ツールが引き続き利用できないことを確認します。また、ライセンスのないチームメイトが作成したプルリクエストでも Copilot code review が実行されることを確認します。

:::predict `core-payments` では、公開コード一致ポリシーがエンタープライズで Disabled に強制されています。`sandbox-labs` では MCP のテストが必要で、本番チームにはエディターのプレビューを表示させない方針です。どの設定をエンタープライズレベルに置き、どれを組織ごとの選択にしますか。

**回答:** 公開コード一致ポリシーはエンタープライズレベルで Disabled にし、組織が緩和できないようにします。MCP は Let organizations decide に設定し、`core-payments` では Disabled のまま、`sandbox-labs` だけで有効にします。本番組織ではエディターのプレビューを無効にします。
:::

:::warning よくある落とし穴
- **`Copilot in the cloud` が Disabled の状態で `Copilot in GitHub Mobile` を Enabled にする**: Mobile は `Copilot in the cloud` の子ポリシーであるため、両方のポリシーを有効にしない限り、ユーザーはモバイルアクセスを利用できません。
- **組織所有者がエンタープライズの `Enabled` または `Disabled` の選択を上書きできると思い込む**: 組織レベルでカスタマイズできるのは **Let organizations decide** の場合だけです。
- **`Copilot CLI` ポリシーが `The GitHub Copilot app` も制御すると考える**: GitHub はこの 2 つのサーフェスを別々のポリシーで管理します。
- **Copilot code review の請求先を個人ライセンスのままにする**: メンバーが個人クレジットを使用している場合や Copilot ライセンスを持たない場合、クレジットが尽きるとレビューが停止します。また、組織が支払いを行い、ライセンス不要のレビューを有効にしない限り、ライセンスのない PR 作成者のレビューはスキップされます。
- **同じエンタープライズ内の 2 つの組織では、最も厳しい設定が選ばれると思い込む**: 同じエンタープライズ内で競合する組織ポリシーがある場合、通常は**制限の緩い**設定が適用されます。一方、異なるエンタープライズ間の競合では、通常、**最も制限の厳しい**設定が適用されます。
:::

:::exam-lens 試験の重点
- 3 つのエンタープライズポリシーの選択肢（**Enabled**、**Disabled**、**Let organizations decide**）と、競合の解決ルール（同じエンタープライズ内の組織間では制限の緩い設定、異なるエンタープライズ間では最も制限の厳しい設定）を理解する。
- AI credit paid usage の有効化、組織への請求、**Allow reviews without a Copilot license** の有効化を含め、すべての PR で **Copilot code review** を有効にする手順を理解する。
- サーフェスごとのポリシー（`Copilot in GitHub.com`、`Opt in to preview features`、`Opt in to user feedback collection`、`Copilot in the cloud` とその子ポリシー `Copilot in GitHub Mobile`、`MCP servers in Copilot`、CLI とアプリの別々のポリシー）を見分ける。
- ポリシーがどこに適用されるかを判断するときに、対応サーフェスのマトリックス（IDE、クラウドサンドボックス、GitHub Actions、CLI、Copilot アプリ、コードレビュー）を確認する。
:::

## まとめ

- エンタープライズポリシーは組織ポリシーより上位にあり、機能をグローバルにロックするか、`Let organizations decide` を使って組織に委任できます。
- 組織は AI credit paid usage と組織請求を有効にすることで、ライセンス不要の PR レビューを含む Copilot code review を有効にできます。
- IDE、CLI、Copilot アプリ、GitHub.com、クラウドサンドボックス/Actions、GitHub Mobile、MCP servers、モデル、プレビューは、それぞれ別のポリシーで管理されます。
- ポリシーの競合は、同じエンタープライズ内の組織間では制限の緩い設定に、異なるエンタープライズ間では最も制限の厳しい設定に解決されます。
