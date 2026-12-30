---
id: ghs-l-1.3
exam: github-advanced-security
lang: ja
title: "GitHub 全体でのセキュリティアラートの検出、トリアージ、および対応"
summary: "リポジトリの Security タブと Organization の Security Overview ビューを使いこなし、シークレット、Dependabot、code scanning アラートの発生と解決の仕組みを理解して、GitHub CLI でトリアージを自動化します。"
---

:::brief 火曜朝のセキュリティ運用トリアージ
AppSec のオンコールエンジニアが Slack を開くと、夜間のアクティビティから 3 件の異なる通知が届いていました。新しく公開されたアドバイザリにより社内の Node サービス全体で 42 件の Dependabot アラートが発生し、CodeQL PR スキャンが API ルートのパストラバーサル欠陥をフラグし、さらにパートナー Webhook がアーカイブ済みのサポートリポジトリ内のアクティブなトークンを報告しています。3 つすべてのアラートを同じ却下ワークフローで扱ったり、1 つのリポジトリタブだけを確認したりすると、関連箇所を見落とし、封じ込めが遅れてしまいます。
:::

## GitHub によるセキュリティアラートの検出とグループ化

GitHub は 3 つの保護エンジンからの検出結果を各リポジトリの **Security** タブ (コード品質ビューが有効な Organization では **Security and quality** と表示される場合もあります) に集約し、Organization や Enterprise 全体では **Security Overview** に統合します。アラートは 1 つの統合ワークスペースに表示されますが、問題の検出方法、監視対象のブランチ、自動クローズの条件はアラート種別ごとに異なります。

- **Secret Protection アラート (secret scanning)**: **すべてのブランチにわたる Git 履歴全体** に加え、Issue のタイトル・本文・コメント、プルリクエストのタイトル・本文・コメント、GitHub Discussions、Wiki、シークレット Gist をスキャンします。古いコミット内のシークレットは後のコミットで行を削除しても読み取り可能なまま残るため、HEAD からシークレットを削除しても secret scanning アラートは自動的にクローズ**されません**。人間または API 呼び出しによって (資格情報を失効させた後に) 明示的にアラートを解決する必要があります。
- **Dependabot アラート (サプライチェーン)**: **デフォルトブランチ** の dependency graph を監視します。追跡中のパッケージに一致する新しいアドバイザリが **GitHub Advisory Database** へ登録されたとき、またはコミットによってデフォルトブランチ上のマニフェストやロックファイルが更新されたときにアラートが発生します。脆弱なパッケージをパッチ適用済みバージョンへ更新する修正をマージすると、Dependabot アラートは自動的にクローズされます。
- **Code Security アラート (code scanning / CodeQL / SARIF)**: CodeQL または SARIF ファイルをアップロードするサードパーティ製ツールによって解析されたコードを評価します。解析対象ブランチ上の新しいコミットがフラグされたデータフローを修正するか脆弱なコードを削除し、次回の解析が実行されると、GitHub はアラートを自動的に `fixed` としてマークします。

| アラート属性 | Secret Protection アラート | Dependabot アラート | Code Security アラート (CodeQL/SARIF) |
|---|---|---|---|
| **ブランチ対象範囲** | 全ブランチと全 Git 履歴、さらに Issue、PR、Wiki、Discussion | デフォルトブランチの dependency graph | 解析対象ブランチおよびプルリクエスト |
| **コード修正時の自動クローズ** | なし (資格情報が Git 履歴に残るため、失効後に明示的にクローズが必要) | あり (デフォルトブランチが脆弱バージョン以降へ更新されたとき) | あり (ブランチの再解析で欠陥解消が確認されたとき) |
| **重複の扱い** | コミットやファイルを跨ぐ同一シークレット出現箇所をアラートロケーションとしてグループ化 | マニフェストと脆弱パッケージ単位でグループ化 | コミットや PR を跨ぐ同一検出結果にフィンガープリントを付与 |
| **有効な却下・解決理由** | `revoked`、`false_positive`、`wont_fix`、`used_in_tests` | `fix_started`、`inaccurate`、`no_bandwidth`、`not_used`、`tolerable_risk` | `false positive`、`won't fix`、`used in tests` |

:::exam-lens HEAD からシークレットを削除してもアラートがオープンなまま残る理由
GH-500 の定番問題として、設定ファイルから API キーを削除するパッチをコミットしたにもかかわらず、開発者の secret scanning アラートが `open` のまま残る理由が問われます。CodeQL や Dependabot とは異なり、secret scanning は **すべてのブランチ上のすべての過去コミット** を検査します。新しいコミットでキーを削除しても以前のコミットはそのまま残るため、シークレットは依然として露出した状態です。チームはまずプロバイダー側で資格情報を **失効およびローテーション** し、その後にアラートを `revoked` としてクローズする必要があります。
:::

## Organization 全体でのトリアージに向けた Security Overview の活用

個別のリポジトリの Security タブを確認する方法は、数個を超えるリポジトリではスケールしません。**Security Overview** は、Organization または Enterprise 内で閲覧権限を持つすべてのリポジトリにわたるアラート状況、有効化カバレッジ、修復トレンドを集約します (メトリクスはコード/依存関係ビューではデフォルトブランチを、シークレットでは全履歴アラートを反映します)。

Security Overview の主なビューは以下のとおりです。

1. **Overview および Risk ビュー**: CodeQL、Dependabot、Secret Protection 全体のオープンなアラートを要約し、重大度クリティカル/高の脆弱性やアクティブなシークレットが集中しているリポジトリを強調表示します。リポジトリの可視性、所有チーム、カスタムプロパティ、アラート深刻度で絞り込むことができます。
2. **Coverage ビュー**: 機能がまだ有効化されていない死角を特定し、push protection、secret scanning、Dependabot alerts、Dependabot security updates、CodeQL が欠けているリポジトリを表示します。
3. **Detection、Remediation、Prevention ビュー**: push protection がリポジトリ到達前にブロックしたシークレット数、修正済みと却下済みのアラート数、平均修復時間など、時間経過に伴うトレンドを示します。
4. **Assessments ビュー**: GitHub Secret Protection を購入する前にシークレット露出を評価する Organization 向けの無料 **Secret risk assessment** をホストしています。

:::warning Security Overview における権限スコープ
Security Overview はリポジトリレベルの権限を尊重します。開発者には自分がアクセス権を持つリポジトリのメトリクスとアラートのみが表示され、**Organization Owner** および **security manager** ロールを付与されたユーザーにはリポジトリ横断の Organization 全体のカバレッジとアラートサマリーが表示されます。エンジニアから重要なサービスの Security Overview にアラートが 0 件と表示されると報告があった場合は、スキャナーの障害を疑う前に、そのユーザーのチームロールとアラート閲覧権限を確認してください。
:::

## アラート対応ワークフローと却下の適切な運用

一貫したトリアージはアラート疲れを防ぎつつ、コンプライアンスレビュー向けの監査可能な記録を残します。新しいアラートをトリアージする際は、次の 4 ステップの対応ループに従ってください。

1. **露出と到達可能性を確認する**: シークレットアラートの場合は **有効性ステータス (validity status)** (`active`、`inactive`、または `unknown`) を確認し、アラートに紐づくすべての **locations (場所)** (コミット SHA、ファイルパス、Issue コメント) を検査します。Dependabot アラートの場合は CVSS 深刻度、**EPSS** 悪用確率、および脆弱な関数がコードベース内で到達可能かどうかを調べます。CodeQL アラートの場合はアラート画面でソースからシンクまでのデータフロー経路を追跡します。
2. **所有者を割り当て、リスクを封じ込める**: アラートをリポジトリメンテナーへ割り当てるか、関連アラートを目標期限付きの **Security campaign** へまとめます。アクティブなシークレットについては、リポジトリのクリーンアップを試みる前に、即座に ID プロバイダーやクラウドプロバイダー側で資格情報をローテーションしてください。
3. **発生源で修正する**: Dependabot security update PR をマージする、CodeQL または Copilot Autofix のパッチを適用する、あるいはハードコードされたシークレットを削除し、Organization ポリシーで失効後の BLOB 削除が求められる場合は `git filter-repo` で Git 履歴を書き換えます。
4. **クローズ内容を正確に記録する**: ダッシュボードの数値を減らすためだけに、本物の脆弱性を `false_positive` としてクローズしてはいけません。GitHub は各アラートを誰が却下したか、選択した却下理由、任意の却下コメント、およびタイムスタンプを **Organization 監査ログ (audit log)** に記録します。Organization が **alert dismissal requests (アラート却下リクエスト)** (CodeQL、Dependabot、Secret Protection 向け) を有効にしている場合、開発者は却下を提案でき、クローズ前にセキュリティレビュアーの承認待ちとなります。

:::predict 確認前に予測してみましょう: AWS アクセスキーのアラートで、3 つのブランチにわたる 14 個の locations が表示されています。AWS IAM でキーをローテーションし、その 1 件のアラートを `revoked` としてクローズした場合、残りの 13 個のアラートを個別にクローズする必要がありますか。
いいえ。GitHub はコミット、ブランチ、ファイルを跨ぐ同一シークレットの出現箇所を、1 つの secret scanning アラート配下の **locations** としてグループ化します。資格情報を 1 度ローテーションしてそのアラートをクローズすれば、追跡されている 14 箇所すべてがまとめて解決されます。ただし、ブランチ全体から Git 履歴をパージする計画がある場合は、それらのロケーションを引き続き確認してください。
:::

## GitHub CLI を使用したアラートの照会とトリアージ

セキュリティチームは日常的に `gh api` を使用して、リポジトリ横断のアラート一覧をチケットや日次トリアージレポートへ取り込みます。アラートエンジンごとに REST エンドポイントとクエリパラメータが異なる点に注意してください。

```bash
# 1. リポジトリ内で有効性 active のオープンな secret scanning アラートを一覧表示する
gh api "repos/octo-fintech/support-archive/secret-scanning/alerts?state=open&validity=active" \
  --jq '.[] | {number: .number, secret_type: .secret_type, validity: .validity, created_at: .created_at}'

# 2. secret scanning アラート #12 のすべてのロケーション (コミット、ファイル、行) を一覧表示する
gh api repos/octo-fintech/support-archive/secret-scanning/alerts/12/locations \
  --jq '.[] | {type: .type, path: .details.path, commit: .details.commit_sha}'

# 3. Organization 全体で重大度 critical または high のオープンな Dependabot アラートを一覧表示する
gh api "orgs/octo-fintech/dependabot/alerts?state=open&severity=critical,high&per_page=100" \
  --jq '.[] | {repo: .repository.name, package: .security_vulnerability.package.name, severity: .security_vulnerability.severity, epss: .security_advisory.epss.percentage}'

# 4. デフォルトブランチ上のオープンな CodeQL / code scanning アラートを一覧表示する
gh api "repos/octo-fintech/payments-api/code-scanning/alerts?state=open&ref=refs/heads/main" \
  --jq '.[] | {number: .number, rule: .rule.id, severity: .rule.security_severity_level, path: .most_recent_instance.location.path}'
```

各コマンドが異なるトリアージ目的に対応している点に注目してください。シークレットアラートを `validity=active` で絞り込むと生きている資格情報が即座に浮かび上がり、`/locations` を取得するとそのシークレットを保持するすべてのブランチとコミットが判明し、`orgs/{org}/dependabot/alerts` を `severity=critical,high` で照会すると、1 人のセキュリティエンジニアが影響を受けた全 42 個の Node サービスを数秒で確認できます。

## 火曜朝のトリアージキューの完了

これらのアラート処理の仕組みを適用することで、夜間の 3 件の通知すべてを確実に対処できます。

- **アーカイブ済みサポートリポジトリ内のアクティブなパートナートークン**: リポジトリがアーカイブされていても、`active` なシークレットはローテーションするまで有効なままです。パートナーポータルで直ちにトークンを失効させ、`/locations` を検査して他のシステムが依存していないことを確認した上で、アラートを `revoked` としてマークします (API の書き込み権限上必要な場合のみ一時的にアーカイブ解除し、その後再アーカイブします)。
- **PR 内のパストラバーサル CodeQL アラート**: CodeQL がマージ前に欠陥を検出したため、開発者がファイルパスを検証・正規化するまで PR をブロックしたままにします。修正後に再スキャンされれば、アラートは自動的にクローズされます。
- **Node サービス横断の 42 件の Dependabot アラート**: `/orgs/{org}/dependabot/alerts` を照会して深刻度と EPSS で並べ替え、対象リポジトリで Dependabot security updates を有効化するか、最も EPSS が高いアラートを **Security campaign** へまとめて、サービス所有者が目標 SLA 内に修復できるようにします。
