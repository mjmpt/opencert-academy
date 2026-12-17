---
exam: cka
lang: ja
domain_names:
  cka-1: "クラスターのアーキテクチャ、インストール、構成"
  cka-2: "ワークロードとスケジューリング"
  cka-3: "サービスとネットワーキング"
  cka-4: "ストレージ"
  cka-5: "トラブルシューティング"
level: アソシエイト
summary: "kubeadmによるcluster構築、HAとライフサイクル、workloadとscheduling、Gateway APIを含むServiceとnetworking、storage、troubleshootingを学び、Kubernetes v1.37環境のperformance based CKA試験に備えます。"
audience: "実際のclusterを使う感覚でkubectl taskを練習したいcluster administrator向けの学習コースです。選択式問題の理論だけでなく、実践的な操作を身に付けます。"
goal: "kubeadm clusterを高可用性で構築、管理し、rolling updateでDeploymentを運用します。RBAC、ConfigMap、Secret、autoscaling、schedulingを設定し、Service、Gateway API、Ingress、CoreDNS、StorageClassを構成します。時間制限の中でcluster component、resource、log、Service、networkingの問題を調査します。"
topics: ["クラスターのアーキテクチャ、インストール、構成", "ワークロードとスケジューリング", "サービスとネットワーキング", "ストレージ", "トラブルシューティング"]
---

このコースの35 lessonは、CKAの5つのCNCF領域に沿っています。領域はCluster Architecture, Installation & Configuration、Workloads & Scheduling、Services & Networking、Storage、Troubleshootingです。対象versionと試験時間はLinux FoundationのFAQを確認してください。各lessonでは実際のcluster taskを扱い、実行できるkubectl commandを練習します。練習問題ではtaskの判断と入力commandを確認します。実際のclusterでlessonに取り組み、scenarioを読み、手順を実行し、read-onlyの確認で完了状態を検証してから問題に進んでください。
