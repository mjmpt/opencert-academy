---
exam: github-advanced-security
lang: ja
domain_names:
  ghs-1: "GitHub Security スイート、機能、およびエコシステムの説明"
  ghs-2: "Secret Protection (旧 secret scanning) の構成と使用"
  ghs-3: "サプライチェーンセキュリティ (旧 Dependabot/Dependency Review) の構成と使用"
  ghs-4: "Code Security (旧 CodeQL による Code Scanning) の構成と使用"
  ghs-5: "セキュリティ運用: ベストプラクティス、優先順位付け、および修復"
  ghs-6: "GitHub Security スイートの管理"
level: アソシエイト
summary: "GitHub Advanced Security (GH-500): Secret Protection、push protection、Dependabot と Dependency Review によるサプライチェーンセキュリティ、CodeQL によるコードスキャン、セキュリティ運用、エンタープライズガバナンスを学びます。"
audience: "GitHub 上でリポジトリ、パイプライン、ソフトウェアサプライチェーンを保護する DevSecOps エンジニア、セキュリティ管理者、開発者向けです。"
goal: "GitHub Secret Protection および GitHub Code Security の構成、資格情報漏洩の防止、依存関係や CodeQL アラートの管理、大規模な修復の優先順位付け、Organization や Enterprise 全体でのセキュリティポリシーの統制ができることを示します。"
topics:
  - "GitHub Security スイート、ライセンス体系、セキュア SDLC 戦略、アラートライフサイクル、アクセスガバナンス"
  - "Secret Protection: secret scanning、push protection、有効性チェック、委任バイパス、除外設定、カスタムパターン"
  - "サプライチェーンセキュリティ: dependency graph、SBOM エクスポート、Dependabot alerts およびアップデート、Dependency Review、セキュリティポリシー"
  - "Code Security: CodeQL およびサードパーティ製 SARIF スキャン、ワークフロー構成、トリアージ、自動化"
  - "セキュリティ運用と管理: EPSS による優先順位付け、セキュリティキャンペーン、Security Overview、カスタムセキュリティ構成"
origin: ai-draft
status: draft
sources:
  - url: https://learn.microsoft.com/en-us/credentials/certifications/github-advanced-security/
    title: "GitHub Advanced Security Certifications (Microsoft Learn)"
    checked: 2026-12-30
    expect: ["GitHub Advanced Security"]
  - url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/gh-500
    title: "Study guide for Exam GH-500: GitHub Advanced Security (Microsoft Learn)"
    checked: 2026-12-30
    expect: ["Study guide for Exam GH-500"]
  - url: https://docs.github.com/en/get-started/learning-about-github/about-github-advanced-security
    title: "About GitHub Advanced Security (GitHub Docs)"
    checked: 2026-12-30
    expect: ["GitHub Code Security", "GitHub Secret Protection"]
---
このコースは、GitHub Advanced Security 試験 (GH-500) の全 6 つのドメインを 28 のレッスンでカバーします。各レッスンは、プルリクエスト内でのパートナートークン露出、本番ロックファイル内の推移的な脆弱性、数百のリポジトリにわたるカスタムセキュリティ構成のロールアウトなど、実際のエンジニアリングやセキュリティ運用のインシデントから始まり、問題を解決する GitHub UI、YAML 構成、CLI ワークフローの手順を解説します。範囲の広い目標は `b` の接尾辞付きサブレッスンに分割し、各構成ファイル、正規表現ルール、ガバナンスポリシーごとに専用の例と比較表を用意しています。模擬試験の問題プールは 100 分間の試験を想定した 75 問のシナリオ問題で構成され、合格基準スコアは 700/1000 です。このコースは英語、スペイン語、ブラジルポルトガル語、韓国語、日本語に対応しています。
