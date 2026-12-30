---
id: ghs-l-6.1
exam: github-advanced-security
lang: ja
title: "エンタープライズ、組織、およびリポジトリ全体への GitHub Security スイートの展開"
summary: "GHEC と GHES のアーキテクチャ上の違いを考慮し、エンタープライズ、組織、リポジトリ階層にわたる GitHub Code Security および GitHub Secret Protection の段階的展開を計画します。"
---

:::brief クラウド環境とオンプレミス環境をまたぐエンタープライズセキュリティ展開
あるグローバル製造企業は、GitHub Enterprise Cloud (GHEC) 上で 14 個の組織を運用するとともに、独自の組み込みファームウェアリポジトリをホストするエアギャップ環境の GitHub Enterprise Server (GHES) アプライアンスも運用しています。経営陣は 1,200 人の開発者全員向けにスタンドアロン **GitHub Secret Protection** シートを、顧客向けプラットフォームを構築する 450 人のエンジニア向けに **GitHub Code Security** シートを購入しました。プラットフォームチームは、ライセンス境界を尊重し、パブリックリポジトリとプライベートリポジトリの権利を区別し、GHES インフラの制約を考慮した段階的な展開計画を必要としています。
:::

## GitHub Security スイートとライセンス適用範囲の理解

GitHub はアプリケーションセキュリティ機能を、以前は **GitHub Advanced Security** (GHAS) として一括提供していた 2 つのモジュラー型セキュリティ製品を通じて提供しています。

- **GitHub Secret Protection**: シークレットスキャンアラート、Push Protection、対応パートナートークンの有効性チェック、カスタムシークレットパターン、および AI 支援による汎用パスワード検出をカバーします。
- **GitHub Code Security**: CodeQL およびサードパーティ SARIF コードスキャン、Copilot Autofix、Dependabot security updates と自動トリアージルール、および Dependency Review の強制をカバーします。

どちらのスイートも、製品が有効になっている **プライベートおよび内部リポジトリ** 全体で、直近 **90 日間** の **アクティブコミッター** 数によってライセンス消費量が算出されます。1 人の開発者が同じエンタープライズ内の有効化された 5 つのプライベートリポジトリにコミットした場合でも、GitHub はその開発者を **1 シート** のライセンス対象コミッターとしてカウントします。GitHub.com 上の **パブリックリポジトリ** では、有料シートを消費することなく追加ライセンス費用なしで中核のコードスキャン、シークレットスキャン、および依存関係セキュリティ機能を利用できます。

GitHub は Code Security と Secret Protection を独立して提供しているため、エンタープライズは認証情報漏洩をどこでも止めるために **Secret Protection** をすべての組織に広く有効化しつつ、**Code Security** はリスクの高いアプリケーション組織や段階的な展開ウェーブにスコープを限定できます。

## 多層ロールアウト階層: エンタープライズ、組織、リポジトリ

セキュリティスイートをリポジトリ単位で 1 つずつ有効化すると設定ドリフトが発生し、新しく作成されたリポジトリが保護されないままになります。代わりに、GitHub は入れ子になった 3 つの階層で管理を構造化しています。

1. **エンタープライズレベル**: Enterprise Owner は総アクティブコミッター消費量を監視し、**エンタープライズセキュリティポリシー** (組織が Code Security や Secret Protection を有効化できるか、あるいは特定の組織で禁止するかを制御) を定義し、メンバー組織へ公開できる **エンタープライズセキュリティ構成** を作成します。
2. **組織レベル**: Organization Owner および **Security Manager** は、すべてのリポジトリ、選択したリポジトリグループ、または新規作成リポジトリのデフォルトに対して **セキュリティ構成** (*GitHub recommended* やカスタム構成など) を作成・適用します。また、**Security Overview** で導入状況、アラート傾向、カバレッジギャップを追跡します。
3. **リポジトリレベル**: リポジトリ管理者は、組織またはエンタープライズのセキュリティ構成が強制によって設定を明示的にロックしていない限り、機能を有効化またはカスタマイズできます (CodeQL を Default setup から高度な `.github/workflows/codeql.yml` ワークフローへ切り替えるなど)。

実績のあるエンタープライズ展開手順は次の 4 段階で進行します。

1. **ベースラインの可視化 (第 1 週)**: 対象組織全体で **Security Overview** と Dependency Graph を有効化し、有効化トグルを切り替える前に **Enterprise Settings > Billing** (または REST API) からアクティブコミッター数を見積もります。
2. **プッシュ時の認証情報防御 (第 2 週から第 3 週)**: まずプライベートおよび内部リポジトリで **Push Protection** を備えた **Secret Protection** を展開し、チームが過去のシークレットアラートをトリアージしている間にも新しい漏洩が即座に止まるようにします。
3. **非ブロック型の Code Security パイロット (第 4 週から第 6 週)**: パイロットリポジトリでマージブロック用ルールセットを付けずに **Code Security** (CodeQL の **Default setup** と `default` クエリスートから開始) を有効化し、ランナーキャパシティと Autofix の採用状況を確認します。
4. **強制とキャンペーン (第 7 週以降)**: `main` 上で新規導入された High/Critical アラートをブロックするブランチ **rulesets** をアタッチし、**委任されたアラート却下** を有効化し、レガシーアラートを解消するための **security campaigns** を開始します。

:::exam-lens パブリックリポジトリとプライベートリポジトリの挙動
GH-500 では、可視性によって機能の利用可否とライセンスがどう変わるかを覚えておいてください。GitHub.com では、**パブリックリポジトリ** には有料シートなしで CodeQL スキャン、シークレットスキャン、Dependency Review が含まれますが、**プライベートおよび内部リポジトリ** には 90 日アクティブコミッターごとに有効な **GitHub Code Security** または **GitHub Secret Protection** ライセンスが必要です。また、エンタープライズの Security Overview やカスタムエンタープライズガバナンスルールセットなどの**エンタープライズ限定機能**は、引き続きエンタープライズライセンス階層を必要とする点にも注意してください。
:::

## GitHub Enterprise Cloud (GHEC) と GitHub Enterprise Server (GHES) の比較

GHEC と GHES はどちらも同じ中核の CodeQL、Secret Protection、Dependabot ワークフローを共有していますが、セルフホスト型の GHES 環境では、管理者がセキュリティ機能を展開・保守する方法を変える運用上の依存関係が発生します。

| 運用機能 | GitHub Enterprise Cloud (GHEC) | GitHub Enterprise Server (GHES) |
|---|---|---|
| **Actions ランナーのホスティング** | GitHub ホストの標準および大型ランナーを即座に利用可能 | CodeQL の RAM/CPU に合わせてセルフホスト Actions ランナーをプロビジョニングおよびサイジングする必要がある |
| **CodeQL CLI およびクエリ更新** | `github/codeql-action` および Default setup 経由で自動更新 | エアギャップネットワークでは定期的な CodeQL アクションバンドル同期またはオフラインバンドルのアップロードが必要 |
| **GitHub Advisory Database** | 自動的にライブ同期 | **GitHub Connect** 経由で同期。完全なエアギャップアプライアンスでは手動のアドバイザリバンドルインポートが必要 |
| **AI 支援機能 (Copilot Autofix、AI シークレット検出)** | GitHub クラウドサービス経由でネイティブ利用可能 (ポリシーで有効な場合) | 対応する GHES バージョンとクラウド接続 / Copilot 統合ポリシーが必要。厳格なエアギャップオフラインアプライアンスでは利用不可 |
| **スタンドアロンモジュラー SKU** | GitHub Code Security と Secret Protection を独立して利用可能 | 最近の GHES リリース (3.17 以降) でサポート。古い GHES バージョンでは統合型 GHAS ライセンスを使用 |
| **シークレットスキャンパートナー有効性チェック** | HTTPS 経由で直接有効化 | 外部パートナー検証エンドポイントへ到達するための送信接続 (または GitHub Connect / プロキシルール) が必要 |

**GHES** では、キャパシティ計画が展開上の最大の制約となります。十分なセルフホスト Actions ランナーをプロビジョニングせずに 500 個のリポジトリで CodeQL Default setup を同時に有効化すると、ビルドが何時間もキューに滞留します。管理者は組織バッチごとに展開を段階化し、十分な RAM (大規模な C++ や Java モノレポ向けには少なくとも 16 GB から 32 GB) を備えたセルフホストランナーをサイジングし、送信インターネットアクセスが制限されている場合はランナーイメージや社内パッケージレジストリに CodeQL バンドルを事前キャッシュします。

:::warning エアギャップ GHES とクラウド依存機能
GitHub.com への送信 HTTPS 接続がない隔離またはエアギャップ環境の GHES デプロイでは、自動的な **GitHub Connect** 同期、シークレットスキャン向けのライブ **パートナー有効性チェック**、およびクラウドホスト型 **Copilot Autofix** サービスは外部エンドポイントへ到達できません。エアギャップアプライアンスでは、手動の CodeQL バンドルおよび Advisory Database 同期スケジュールを計画し、決定論的な CodeQL 解析と社内向け修正ガイドに依存してください。
:::

## Security Overview を用いた展開カバレッジの追跡

組織またはエンタープライズへの展開中、**Security Overview** は中央のコントロールプレーンとして機能します。**Organization > Security > Overview** (または **Enterprise > Code Security**) から、Security Manager は 4 つの主要ビューを検査します。

- **Coverage ビュー**: どのリポジトリで Code Security (CodeQL Default setup または Advanced setup)、Secret Protection、Push Protection、Dependabot アラート、および Dependency Review が有効か無効かを表示します。
- **Risk ビュー**: 3 つの柱 (`Code scanning`、`Secret scanning`、`Dependabot`) すべてにわたるオープンアラート数を表示し、チーム、リポジトリ可視性、重大度、またはアラート経過日数でフィルタリングできます。
- **Alerts ビュー**: リポジトリ横断のアラートを一覧表示し、Security Manager が **security campaigns** を開始したり、体系的な弱点 (20 個のフロントエンドリポジトリに広がる `CWE-79` など) を見つけたりできるようにします。
- **Metrics / Enablement trends**: 時間経過に伴うアラートの発生数とクローズ数の推移、シークレットの Push Protection ブロック数、およびバイパス率を追跡します。

```bash
# GitHub CLI で組織の Code Security 構成サマリーを確認する
gh api /orgs/acme-mfg/code-security/configurations \
  --jq '.[] | {id, name, target_type, code_scanning_default_setup, secret_scanning, secret_scanning_push_protection}'
```

:::predict 確認前に予測してみましょう: あなたのエンタープライズでは、300 人の開発者が `org-web` (Secret Protection のみが有効) のプライベートリポジトリにコミットしており、その同じ開発者のうち 100 人が `org-core` (Secret Protection と Code Security の両方が有効) のプライベートリポジトリにもコミットしています。エンタープライズ全体で **Secret Protection** シートと **Code Security** シートはそれぞれ何シート消費されますか。
エンタープライズが消費するのは **300** シートの Secret Protection (重複する 100 人の開発者を二重カウントせず、両方の組織にわたる一意のアクティブコミッターをカウント) と **100** シートの Code Security (Code Security が有効になっているリポジトリにコミットする開発者のみ) です。
:::

グローバル製造企業の展開に立ち返ると、プラットフォームチームはまず 14 個の GHEC 組織すべてで **Secret Protection** を有効化し、パイロットリポジトリで **Code Security** の Default setup を段階的に適用し、エアギャップ環境の GHES ファームウェア環境向けには専用の 32 GB セルフホスト Actions ランナーと合わせてスケジュールされたオフライン CodeQL および Advisory Database バンドルのインポートを構成しました。
