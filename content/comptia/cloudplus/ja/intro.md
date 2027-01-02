---
exam: cloudplus
lang: ja
domain_names:
  cplus-1: "クラウド アーキテクチャ"
  cplus-2: "デプロイ"
  cplus-3: "運用"
  cplus-4: "セキュリティ"
  cplus-5: "DevOps の基礎"
  cplus-6: "トラブルシューティング"
level: Associate
summary: "クラウド ワークロードを一貫して運用する講座です。サービス モデルとデプロイ モデルの選択、ネットワークとストレージの構築、セキュリティと可観測性の確保、障害の切り分けまでを扱います。"
audience: "すでにサーバーとネットワークを扱っており、これからクラウド プロバイダー上でワークロードを運用するシステム管理者、クラウド エンジニア、サポート担当者向けです。CompTIA はシステム管理者またはクラウド エンジニアとして 2 年から 3 年の実務経験を推奨しています。"
goal: "CompTIA Cloud+ CV0-004 試験に向けて、クラウド アーキテクチャ、デプロイ、運用、セキュリティ、DevOps の基礎、トラブルシューティングの 6 ドメインを順に学習します。"
topics:
  - "サービス モデル、責任共有、可用性、クラウド ネットワーク、ストレージ階層とディスク、クラウドネイティブ設計、コンテナー、仮想化、コスト、データベース、ワークロードの最適化、新しいサービス"
  - "デプロイ モデル、ブルー/グリーン リリースとカナリア リリース、移行戦略、コードとしてのインフラストラクチャ、要件からのリソース プロビジョニング"
  - "ログ、メトリック、トレースによる可観測性、スケーリング手法、バックアップと復元、パッチ適用と廃止"
  - "脆弱性管理、コンプライアンスとデータに関する規制、ID およびアクセス管理、セキュリティのベスト プラクティス、セキュリティ制御、一般的な攻撃の検知"
  - "ソース管理、CI/CD パイプラインと成果物、システム統合のスタイル、DevOps ツール群"
  - "デプロイ、ネットワーク、セキュリティの障害を、それぞれが残す証拠から切り分ける方法"
origin: ai-draft
review:
  expert: { by: "Hermes Japanese translation AI", date: "2027-01-02" }
  second: { by: "Hermes Japanese editorial AI", date: "2027-01-02" }
status: published
sources:
  - url: https://www.comptia.org/en-us/certifications/cloud/
    title: "CompTIA Cloud+ certification (CompTIA)"
    checked: 2027-01-02
    expect: ["cloud+ validates your skills in cloud infrastructure", "languages: english and japanese", "maximum of 90"]
  - url: https://www.comptia.org/en-us/certifications/continuing-education/
    title: "Continuing Education (CompTIA)"
    checked: 2027-01-02
    expect: ["continuing education", "renew"]
---

この講座は CompTIA Cloud+ CV0-004 試験の 6 ドメインを、試験の出題目標 1 項目につき 1 レッスンの構成でたどります。クラウド アーキテクチャ (23%)、デプロイ (19%)、運用 (17%)、セキュリティ (19%)、DevOps の基礎 (10%)、トラブルシューティング (12%) です。各レッスンは具体的な状況から始まります。たとえば、クラスターのサイズ変更後に請求額が急増した話、ロールアウト中にサブネットのアドレスが尽きた話、ハードコードされたキーを含むパッケージをパイプラインが出荷した話などです。

教材はベンダーのドキュメントと公開標準に基づいています。AWS、Microsoft Azure、Google Cloud のドキュメント、Kubernetes と Docker のドキュメント、Terraform と GitHub Actions のドキュメント、DHCP、DNS、NTP、NAT、BGP、WebSocket、TLS の IETF RFC、そしてクラウドの定義、パッチ管理、ゼロ トラストに関する NIST の刊行物です。出典は独自の言葉で説明し、根拠となるページへのリンクを付けています。試験の回想や問題集から取った内容は一切ありません。

Cloud+ は単一のプロバイダーではなく、複数のクラウドをまたぐ運用を扱います。3 つのプロバイダーが同じ課題を別の方法で解いている場合は、パターンに名前を付け、具体的な例を 2 つか 3 つ示します。勤務先が別のプラットフォームを使っていても判断の基準が通用するようにしています。

模擬試験は、CompTIA が認定ページで公開している試験条件に合わせています。問題数は最大 90 問、試験時間は 90 分、100 から 900 のスケールで採点し、合格点は 750 です。CV0-004 は英語と日本語で受験できます。CompTIA は試験の詳細を更新し、独自のスケジュールでバージョンを廃止するため、受験を予約する前に認定ページで確認してください。

合格の有効期間は認定の有効期限まで続きます。更新は CompTIA の継続教育プログラムで行います。最新バージョンの試験に合格すると自動的に更新され、承認された活動で継続教育単位を取得して有効期限前に継続教育料金を支払う方法もあります。
