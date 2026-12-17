---
exam: istio-ica
lang: ja
domain_names:
  istio-ica-domain-installation: "インストール、アップグレード、構成"
  istio-ica-domain-traffic: "トラフィック管理"
  istio-ica-domain-security: "ワークロードの保護"
  istio-ica-domain-troubleshooting: "トラブルシューティング"
level: アソシエイト
summary: インストール、ワークロードの登録、トラフィック制御、セキュリティ、アップグレード、トラブルシューティングを通じて、Istioメッシュを準備し運用します。
audience: Istioワークロードのデプロイ、セキュリティ保護、トラブルシューティングに備えるKubernetes管理者およびプラットフォームエンジニア。
goal: インストールとワークロードの登録から、トラフィックポリシー、セキュリティ、診断まで、Istioのライフサイクル全体で安全な判断を行います。
topics:
- istioctlとHelmによるインストール、設定、アップグレード
- サイドカーおよびアンビエントのデータプレーン、登録、ワークロードの接続性
- イングレス、リクエストルーティング、エグレス、再試行、タイムアウト、障害制御
- ワークロードID、相互TLS、JWT認証、認可ポリシー
- テレメトリー、プロキシ設定、コントロールプレーンのステータス、設定分析
sources:
- url: https://docs.linuxfoundation.org/tc-docs/certification/important-instructions-ica
  title: "Linux Foundation ICA candidate instructions"
  checked: 2026-12-13
  expect: ["Istio v1.31"]
- url: https://istio.io/latest/docs/ambient/overview/
  title: Ambient mode overview
  checked: '2026-12-13'
  expect:
  - secure overlay
  - L4 authorization
- url: https://istio.io/latest/docs/concepts/traffic-management/
  title: Traffic management concepts
  checked: '2026-12-13'
  expect:
  - Virtual services
  - Destination rules
- url: https://istio.io/latest/docs/concepts/security/
  title: Security concepts
  checked: '2026-12-13'
  expect:
  - mutual TLS
---

このコースでは、Kubernetes環境でIstioサービスメッシュをインストールし、運用するための管理者向け知識を扱います。まず、クラスタコンテキスト、`istioctl`プロファイル、Helmチャートの適用順序、設定のレビュー、アップグレード計画を学びます。続いて、サイドカーとアンビエントのデータプレーンを比較し、ワークロードの登録と接続性を扱います。

トラフィック管理のトピックには、イングレスゲートウェイ、ホストおよびパスによるルーティング、サブセット、重み付けリリース、外部サービス、エグレスゲートウェイ、再試行、タイムアウト、サーキットブレーカー、制御された障害注入が含まれます。セキュリティのレッスンでは、ワークロードの相互TLS、JWTリクエスト認証、認可ポリシーを扱います。最後のユニットでは、テレメトリー、`istioctl`、Envoyプロキシ設定を使用して、リクエストを追跡し、設定の問題を診断します。ICAの試験環境ではIstio v1.31を使用します。このコースの例ではv1.26を使用します。変更を適用する前に、お使いのリリースの構文を確認してください。
