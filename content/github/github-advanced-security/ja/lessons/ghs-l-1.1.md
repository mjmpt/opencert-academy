---
id: ghs-l-1.1
exam: github-advanced-security
lang: ja
title: "GitHub Security スイート、ライセンス階層、およびスキャンアーキテクチャ"
summary: "すべての GitHub プランに含まれる基本機能と GitHub Secret Protection および GitHub Code Security の違いを見極め、アクティブコミッターライセンスの仕組みと各スキャンワークロードの実行場所を整理します。"
---

:::brief 月曜朝の調達と監査レビュー
あるフィンテック企業のエンジニアリングディレクターが、180 のプライベートリポジトリと 12 のパブリック SDK リポジトリを GitHub Enterprise Cloud へ移行しようとしています。財務部門は有料アドオンライセンスをシークレットブロックと CodeQL 解析が本当に必要なチームのみに限定したいと考えており、一方でコンプライアンス部門は Security タブの全機能が Enterprise の基本シート料金に自動的に含まれると想定しています。リポジトリをセキュリティ構成へ割り当てる前に、すべての GitHub プランで動作する機能と、GitHub Secret Protection または GitHub Code Security が必要な機能を切り分ける必要があります。
:::

## GitHub におけるセキュリティ機能のパッケージ構成

GitHub はセキュリティカタログを、すべての GitHub プランに含まれる基本機能、**GitHub Secret Protection**、および **GitHub Code Security** の 3 階層に分けて提供しています。従来は、GitHub Advanced Security (GHAS) という 1 つのバンドルライセンスとして購入されていました。現在の製品パッケージでは、シークレット保護とアプリケーションコードセキュリティが 2 つの独立した製品として分離され、GitHub Team および GitHub Enterprise Cloud の Organization 向けに提供されています。一方で、GitHub.com 上のパブリックリポジトリに対しては、多くのスキャン機能を引き続き無償で提供しています。

基本機能と有料スイートの境界を理解しておくことで、リポジトリオンボーディング時の設計ミスを防げます。`SECURITY.md` セキュリティポリシー、**dependency graph**、**Dependabot alerts**、**Dependabot security updates**、**Dependabot version updates** といった基本機能は、GitHub Free、GitHub Team、GitHub Enterprise のプライベートリポジトリを含むすべての GitHub プランで動作します。Dependabot の脆弱性アラートや自動セキュリティアップデートプルリクエストを受け取るために、有料の Advanced Security 製品を購入する必要はありません。

**GitHub Secret Protection** は、プライベートおよびインターナルリポジトリにおける資格情報漏洩の防止と検出をカバーします。Git 履歴全体、Issue、プルリクエスト、Discussion、Wiki を対象とした secret scanning に加え、push protection、パートナー有効性チェック (validity checks)、汎用パターン検出、AI によるシークレット検出、カスタム正規表現パターン、委任バイパス (delegated bypass) ワークフローを提供します。**GitHub Code Security** は脆弱性の発見とサプライチェーンの統制をカバーし、CodeQL code scanning、サードパーティ製 SARIF アップロード、code scanning アラート向けの Copilot Autofix、プルリクエスト上の **dependency review**、およびカスタムの自動トリアージルールなどの高度な Dependabot 機能を含みます。

| 機能 | すべての GitHub プラン (パブリックおよびプライベート) | GitHub.com のパブリックリポジトリ (無料) | GitHub Secret Protection | GitHub Code Security |
|---|---|---|---|---|
| **セキュリティポリシー (`SECURITY.md`) とアドバイザリ** | 含まれる | 含まれる | 含まれる | 含まれる |
| **Dependency graph と Dependabot alerts** | 含まれる | 含まれる | 含まれる | 含まれる |
| **Dependabot security updates と version updates** | 含まれる | 含まれる | 含まれる | 含まれる |
| **Secret scanning アラートと push protection** | パブリックのみ | 含まれる | 含まれる (プライベート/インターナル) | 含まれない |
| **カスタムシークレットパターンと委任バイパス** | パブリック (制限あり) / 有料 Org | 一部対応 | 含まれる | 含まれない |
| **CodeQL code scanning と SARIF アップロード** | パブリックのみ | 含まれる | 含まれない | 含まれる (プライベート/インターナル) |
| **Dependency review と PR 強制チェック** | パブリックのみ | 含まれる | 含まれない | 含まれる (プライベート/インターナル) |
| **Security Overview ダッシュボードとキャンペーン** | リスク評価のみ | N/A | シークレットのビューとキャンペーン | コードとサプライチェーンのビューとキャンペーン |

:::exam-lens GH-500 における製品境界の見極め
試験シナリオでは、要件に対して **GitHub Secret Protection**、**GitHub Code Security**、あるいはアドオンライセンス不要のいずれが適切かが頻繁に問われます。プライベートリポジトリで依存関係の脆弱性アラートと自動バージョン更新だけが必要であれば、すべてのプランに含まれる基本の Dependabot で対応できます。プライベートリポジトリでプルリクエストの dependency review チェック、CodeQL SAST、または SARIF 取り込みを行いたい場合は、**GitHub Code Security** が必要です。ハードコードされたトークンがプライベートブランチに入る前にブロックするには、**GitHub Secret Protection** が必要になります。
:::

## リポジトリの可視性とライセンスの仕組み

リポジトリの可視性 (visibility) によって、有効化される機能と有料ライセンスの消費対象が直接変わります。GitHub.com では、パブリックリポジトリは有料アドオンシートを消費することなく CodeQL 解析、dependency review、secret scanning アラートを利用できます。さらに、GitHub はすべてのパブリックリポジトリとパブリック Gist に対してパートナー secret scanning を自動的に実行し、鍵が公開された際に資格情報プロバイダーへ通知します。また、ユーザー個人のパブリックリポジトリへのプッシュに対しても、push protection がデフォルトで有効になっています。

GitHub Team または GitHub Enterprise Cloud の Organization 内にあるプライベートおよびインターナルリポジトリでは、**GitHub Secret Protection** と **GitHub Code Security** は **アクティブコミッター (active committer)** 単位で課金されます。アクティブコミッターとは、過去 90 日間に該当製品が有効化された少なくとも 1 つのリポジトリへプッシュされたコミットを作成したユーザーを指します。1 人の開発者が同じ Enterprise 内の保護対象リポジトリ 10 個にコミットしても、触れた各有効製品につき消費するライセンスは 1 シートのみです。逆に、リポジトリをアーカイブしたり機能を無効化したりすると、90 日間のスライディングウィンドウが経過した時点で新しいコミットがアクティブコミッター数に計上されなくなります。コードをプッシュせずにアラートを確認するだけの読み取り専用レビュアー、Issue コメンター、セキュリティ管理者はコミッターシートを消費しません。

Organization はライセンス購入前に、Organization の Security タブから無料の **Secret risk assessment (シークレットリスク評価)** を実行することもできます。この評価はアクセス可能なリポジトリをスキャンし、継続的な push protection やアラートワークフローを有効化することなく過去の露出シークレット数を報告するため、ライセンス予算見積もりの具体的な根拠になります。

:::warning Bot と複数のメールアドレスエイリアスによるライセンス消費の注意点
アクティブコミッターの計測では、GitHub アカウントに紐づけられた一意の Git コミット作成者メールアドレス (または Enterprise シート計算時は未紐づけのコミットメールアドレス) が追跡されます。バージョン更新を別々の作成者メールでプッシュする自動 CI Bot や、ローカル Git 設定で未確認の個人メールアドレスを使ってプッシュする開発者がいると、GitHub ユーザーアカウントへ適切にマップまたは統合しない限りアクティブコミッター消費数が膨らむおそれがあります。
:::

## スキャンエンジンの実行場所

GHAS の各機能は、すべてが同じコンピュート環境で実行されるわけではありません。**GitHub マネージドのサービススキャン** と **ランナーで実行される CI ジョブ** を区別すると、トグルを切り替えて数秒で動き始める機能と、ワークフロー時間やビルドツールを要する機能の違いが明確になります。

1. **GitHub ホスト型プラットフォームサービス**: dependency graph パーサー、GitHub Advisory Database に対する Dependabot アラートの照合、Dependabot プルリクエスト作成、コミットおよびコード以外の領域 (Issue、PR、Wiki、Discussion) を対象とした secret scanning、および push protection の pre-receive チェックは、GitHub のマネージドインフラストラクチャ上で直接実行されます。push protection は `git push` の間に受信した Git オブジェクトをリモート参照更新前に同期的に評価するため、GitHub Actions ワークフローの待機時間は発生せず、`.github/workflows/*.yml` ファイルも不要です。
2. **GitHub Actions および外部 CI ランナー**: **CodeQL code scanning** (default setup と advanced setup の両方)、**SARIF** ファイルを出力するサードパーティ製静的解析ツール、**Dependency Review Action** (`actions/dependency-review-action`)、およびビルド時の **Dependency Submission API** スナップショットは CI ランナー内部で実行されます。Java、C#、C/C++、Go、Swift などのコンパイル言語では、CodeQL 解析中にエクストラクタがコンパイラ呼び出しを追跡できるよう完全なビルドステップが必要になることが多く、Actions の実行時間またはセルフホステッドランナーのリソースを消費します。

:::predict 確認前に予測してみましょう: ある Organization がプライベートモノレポで GitHub Secret Protection を有効にしたところ、開発者から「`.github/workflows/` にファイルが追加されないのはなぜか。また、スキャンは月間の GitHub Actions ランナー時間を消費するのか」と質問されました。正確な回答はどうなりますか。
secret scanning と push protection は、GitHub Actions ワークフローではなく **GitHub プラットフォームサービス** として実行されます。ワークフロー YAML ファイルは不要であり、secret scanning や push protection のチェックで GitHub Actions の実行時間が消費されることはありません。対照的に、CodeQL の default setup や advanced setup、または Dependency Review Action を有効にした場合は、GitHub Actions ランナー (または外部 CI) 上でジョブが実行され、ランナーリソースを消費します。
:::

## GitHub CLI を使用したセキュリティステータスの確認

管理者は Organization 全体のポリシーを適用する前に、`gh` CLI と REST API を使用してリポジトリの可視性、プラン機能、現在のセキュリティ有効化状況をプログラムから監査します。以下のコマンドは、Organization 内のリポジトリセキュリティ設定を確認し、単一リポジトリの構成を更新する例です。

```bash
# リポジトリの security_and_analysis ステータスを確認する
gh api repos/octo-fintech/payments-api \
  --jq '{visibility: .visibility, security_and_analysis: .security_and_analysis}'

# 脆弱性アラート (Dependabot alerts) が有効か確認する (HTTP 204 = 有効、404 = 無効)
gh api -i repos/octo-fintech/payments-api/vulnerability-alerts

# REST API 経由でプライベートリポジトリの secret scanning と push protection を有効にする
gh api --method PATCH repos/octo-fintech/payments-api \
  -f 'security_and_analysis[secret_scanning][status]=enabled' \
  -f 'security_and_analysis[secret_scanning_push_protection][status]=enabled'
```

`repos/{owner}/{repo}` からの JSON レスポンスでは、`security_and_analysis` オブジェクトが `secret_scanning`、`secret_scanning_push_protection`、`secret_scanning_non_provider_patterns`、`secret_scanning_ai_detection`、`dependabot_security_updates` といった個別のキーを公開しています。なお、Dependabot alerts は有料の Advanced Security 製品ではなく基本プラットフォーム階層に属するため、`vulnerability-alerts` は有効時に `204 No Content` を返す別の専用エンドポイントを使用している点に注目してください。

## 月曜の調達レビューへの回答

このアーキテクチャをフィンテック企業の移行へ当てはめると、財務部門とコンプライアンス部門の双方に明確なデプロイ計画を提示できます。

- **12 のパブリック SDK リポジトリ**: GitHub.com 上のパブリックリポジトリは追加ライセンス費用なしで CodeQL、dependency review、secret scanning を利用できるため、有料ライセンスは割り当てません。
- **全 180 のプライベートリポジトリ**: 追加ライセンス費用ゼロで、Organization 全体に基本機能の Dependabot alerts と Dependabot security updates を有効化します。
- **クラウドキー、決済トークン、規制対象コードを扱うプライベートリポジトリ**: プッシュ時にハードコードされた資格情報を止めるために **GitHub Secret Protection** を適用し、CodeQL SAST やプルリクエストの dependency review ゲートが必要なリポジトリには **GitHub Code Security** を適用します。
- **ランナーキャパシティ計画**: push protection、secret scanning、Dependabot alerts については GitHub ネイティブのプラットフォームインフラストラクチャを利用しつつ、CodeQL のビルドおよび `dependency-review-action` チェック専用に GitHub Actions の実行時間またはセルフホステッドランナーを見積もります。
