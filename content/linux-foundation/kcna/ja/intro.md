---
exam: kcna
lang: ja
level: Associate
summary: オブジェクト、アーキテクチャ、名前空間、kubectl、クラスターリソース制御について実践的に学び、Kubernetesの中核概念と管理を習得します。
audience: Kubernetesのオブジェクト、コンポーネント、管理境界の仕組みを明確に理解し、Kubernetes and Cloud Native Associate試験に備える学習者。
goal: Kubernetesの望ましい状態と調整動作を説明し、コントロールプレーンとノードの主な役割を特定し、一般的なワークロードおよび構成リソースを選択し、クラスターのスコープを安全に確認し、クォータ、スケジューリング、実行時の制約を区別します。
topics:
- Kubernetesオブジェクトと調整動作
- コントロールプレーンとノードのコンポーネント
- ワークロード、Service、構成
- 名前空間とkubectlによる管理
- ResourceQuotaとLimitRange
origin: ai-draft
status: draft
sources:
- url: https://training.linuxfoundation.org/certification/kubernetes-cloud-native-associate/
  title: Kubernetes and Cloud Native Associate（Linux Foundation）
  checked: '2026-12-12'
  expect:
  - Kubernetes and Cloud Native Associate
  - 90 minutes
- url: https://kubernetes.io/docs/concepts/overview/what-is-kubernetes/
  title: Kubernetesとは
  checked: '2026-12-12'
  expect:
  - Kubernetes is a
  - open source platform
---

このコースでは、KCNAの4つのドメインすべてに備えます。Kubernetesの基礎では、中核概念、管理、スケジューリング、コンテナを扱います。コンテナオーケストレーションでは、ネットワーク、セキュリティ、トラブルシューティング、ストレージを扱います。クラウドネイティブアプリケーションのデリバリーでは、リリースワークフローとデバッグを扱います。クラウドネイティブアーキテクチャでは、可観測性、エコシステムの原則、コミュニティへの貢献を扱います。レジストリに記載された各ドメインの比率は、44%、28%、16%、12%です。

Linux Foundationは、90分の多肢選択式試験について説明していますが、現行の資料では問題数や合格点を公表していません。このコースでは、推定値として60問、90分の練習形式と、練習用の目標正答率70%を採用します。これらの練習用の値は推定であり、公式の試験仕様ではありません。問題はオリジナルのシナリオと知識確認で、登録された試験目標に対応しています。根拠を読み取り、コンポーネントの責任を区別し、適切な次の手順を選び、クラウドネイティブのツールや実践を比較する力を問います。試験で出題された問題の再現ではありません。

レッスンでは、ロールアウト、スケジューリングの遅延、ネットワーク障害、ストレージの問題、テレメトリの欠落、上流プロジェクトへの貢献など、管理上の状況を取り上げます。コマンド例は読み取り専用の確認操作または代表的なマニフェストとして扱い、変更を観察されたステータスやイベントと結び付けてください。学習時間の配分を決める際はドメイン比率を参考にしつつ、一覧にあるすべての能力を学習してください。
