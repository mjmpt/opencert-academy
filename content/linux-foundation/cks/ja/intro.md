---
exam: cks
lang: ja
domain_names:
  cks-1: "クラスターの構築"
  cks-2: "クラスターの堅牢化"
  cks-3: "システムの堅牢化"
  cks-4: "マイクロサービスの脆弱性の低減"
  cks-5: "サプライチェーンのセキュリティ"
  cks-6: "監視、ログ記録、ランタイムセキュリティ"
level: スペシャリスト
summary: クラスタのセットアップとホストの堅牢化から、ワークロードの保護、アーティファクトの検証、ランタイム調査まで、Kubernetesのセキュリティ対策を学びます。
audience: CKSの受験準備をしているKubernetes管理者。kubectlを操作でき、Podネットワークを理解している方。
goal: Kubernetesのワークロードとインフラストラクチャへの不正アクセスを減らす制御を設定し、検証します。
topics:
- NetworkPolicy、CISレビュー、Ingress TLS、メタデータ保護、検証済みプラットフォームバイナリによるクラスタセットアップの保護
- 範囲を限定したRBAC、専用サービスアカウント、API制御、セキュリティアップグレードによるクラスタアクセスの堅牢化
- 最小権限、送信トラフィック制御、AppArmor、seccompによるノードとワークロードの露出低減
- Pod Security Standards、Secret制御、テナント分離、暗号化されたPodトラフィックによるワークロードの保護
- 小型イメージ、SBOM、信頼できるレジストリ、署名、静的解析によるソフトウェアサプライチェーンの保護
- Falco、永続的なログ、監査記録、インシデント証拠によるランタイム動作の検出と調査
sources:
- url: https://training.linuxfoundation.org/certification/certified-kubernetes-security-specialist/
  title: CKS domains and competencies
  checked: '2026-12-13'
  expect:
  - Domains & Competencies
- url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
  title: Network Policies (Kubernetes)
  checked: '2026-12-13'
  expect:
  - NetworkPolicies are an application-centric construct
---

Kubernetesのセキュリティレビューでは、クラスタ、ホスト、ワークロード、ソフトウェアサプライチェーン、ランタイム運用を幅広く確認します。このコースでは、ネットワーク境界、CISレビュー、Ingress TLS、メタデータ保護、検証済みバイナリから、アクセス制御、ノードの堅牢化、Podセキュリティ、Secret、テナント分離、暗号化トラフィックまで、CKSの6つすべてのドメインを扱います。さらに、小型化および検証済みのアーティファクト、ソフトウェアインベントリ、ワークロード分析、ランタイム検出、監査ログ、インシデント調査も扱います。

設定演習には、使い捨てのクラスタまたは承認済みのテスト環境を使用してください。各制御を文書化された要件に対応付け、意図した動作と失敗時の挙動の両方を検証し、保守とインシデント対応を裏付ける証拠を保管してください。各レッスンは公開済みのCKS目標に対応しており、Kubernetes、Linux Foundation、および各ツールの公開ドキュメントを使用します。
