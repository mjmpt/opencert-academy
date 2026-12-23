---
id: cka-l-5.2
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-5.2]
lang: ja
title: "Cluster componentのtroubleshooting: control plane health"
summary: "API server、scheduler、controller manager、etcdのhealthを確認し、component障害を特定します。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/reference/using-api/health-checks/
    title: "Kubernetes API health endpoints (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["readyz?verbose", "livez"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/configure-pod-container/static-pod/
    title: "Create static Pods (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["mirror Pod", "crictl ps"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-cluster/
    title: "Troubleshooting Clusters (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["kube-scheduler", "journalctl"]
---

:::brief リリースがワーカーに届く前に停滞している
レポート用 Deployment ではすでに古い 3 レプリカがトラフィックを処理しています。新しい ReplicaSet は Pod を作成しましたが、ノードへ割り当てられていません。一部のオペレーターは他の API オブジェクトを読めますが、別の担当者は応答の遅さを観測しています。障害箇所がクライアント接続、API の readiness、スケジューリング、reconciliation、データストアのどこにあるかを特定します。control plane component を変更する前に証拠を記録します。
:::

## 最初に API の入り口をテストする

現在の context と具体的な症状を確認します。接続タイムアウト、認証エラー、拒否応答、API readiness の失敗では調査の手がかりが異なります。失敗したコマンドが正しいクラスタを向いているなら同じ context を使います。応答が食い違う場合は、承認済みの別のクライアントからの結果と比較します。HTTP の認可エラーはサーバーが応答したことを示しますが、そのアカウントで目的の操作を受け付けられる状態かまでは示しません。接続先ホストや認証情報は正規の手順で確認します。

[Kubernetes API health リファレンス](https://v1-37.docs.kubernetes.io/docs/reference/using-api/health-checks/)には liveness と readiness のルートが記載されています。liveness は API server が再起動を必要とする状態かを示し、readiness は現在トラフィックを受け入れられるかを示します。起動中やデータストア依存の障害では、プロセスが live のまま readiness が停止することがあります。verbose 出力から失敗しているチェック名を読み取ります。verbose のチェック名や本文は診断用で変更され得るため、プログラムでの判定にはエンドポイントのステータスを使います。

```bash
kubectl config current-context
kubectl --request-timeout=8s get --raw='/livez'
kubectl --request-timeout=8s get --raw='/readyz?verbose'
kubectl --request-timeout=8s get nodes
```

これらの読み取り専用コマンドは公式ドキュメントの認証済み `kubectl get --raw` 例を応用したものです。タイムアウト値は環境の運用制約に合わせて調整します。context が複数の API インスタンスを束ねる仮想エンドポイントを使っている場合、成功は通信経路上の 1 インスタンスの健全性を示すだけで、全バックエンドを確認したわけではありません。部分的な障害では、プロバイダーやロードバランサーが提供する診断手段で control plane インスタンスごとに確認します。

## 処理が止まった地点を特定する

| 観測できる症状 | 調査すべき主な component | 収集する証拠 |
|---|---|---|
| クライアントが API 接続を開けない | クライアント設定、エンドポイント、API server プロセスまたはロードバランサー | 具体的なエラー、発生時刻、サーバーまたはプロバイダーの状態 |
| verbose readiness が etcd チェック失敗を示す | API server とデータストア経路 | API server の readiness と etcd メンバーの接続性および健全性 |
| 新しい Pod があるのにノードが割り当てられない | scheduler またはスケジューリング制約 | Pod のイベントと scheduler の可用性 |
| ワークロード仕様は保存されたが子リソースがない | reconciliation controller | Deployment や controller のイベントと関連 component の状態 |
| ノードに割り当てられた後の Pod が失敗する | kubelet、ランタイム、ボリューム、ノードネットワーク | Pod のイベントと割り当て先ノードのログ |

Deployment controller は Deployment を監視し ReplicaSet を調整します。scheduler は未スケジュールの Pod を配置可能な Node にバインドします。新規処理を担う component が一時的に利用できなくても、既存 Pod はトラフィックを処理し続けます。停滞したロールアウトは両方の層に証拠を残します。ReplicaSet がすでに Pod を作成しているなら、Deployment controller が動いていないと決めつける前に Pod を調べます。利用可能なノードがない、あるいは要求メモリが足りないといった `FailedScheduling` イベントは、scheduler がその Pod を評価した証拠です。配置制約を control plane 全体の障害と判断する前に、失敗したアプリケーションと別の承認済みテスト用ワークロードを比較します。

ターミナルから API に到達できる場合は、ワークロード状態とすでに割り当てられているはずの Pod を確認します。クラスタが複数の scheduler を使っている場合は、`spec.nodeName`、Pod イベント、ワークロードが参照する scheduler も調べます。

```bash
kubectl -n reports get deployments,replicasets,pods -o wide
kubectl -n reports describe pod report-worker-6f7d
kubectl -n kube-system get pods -o wide
```

ここでのリソース名はチケットの例です。ログを読む前に実際の環境の名前に合わせて読み替え、証拠に対応する component を選びます。高可用性構成では、通常 1 つの scheduler または controller-manager インスタンスがアクティブな leader Lease を保持します。別のインスタンスは待機中でも Running と表示される場合があります。導入環境が公開するリーダー情報で状態を確認し、API とデータストアの健全性を比較します。1 つの component Pod が存在するだけで全体の進行を保証したとみなさないでください。

段階的なロールアウトではイベントの経過時刻が重要です。症状が出る 15 分前に作られた Pod は割り当て済みでも、新しい兄弟 Pod は未スケジュールのままかもしれません。障害開始後に作成された Pod から確認し、所有者、作成時刻、ノード割り当てを記録します。スケジュール済みで kubelet がボリュームやイメージの問題を報告しているなら、そのノードや依存先を追います。新しいテンプレートに対応する Pod が 1 つも作られていない場合は、scheduler を調べる前に Deployment と ReplicaSet のステータス、条件、関連イベントを確認します。

## Kubernetes API が使えないときはノード上の証拠を使う

control plane component を static Pod として動かす構成では、kubelet がローカル設定から各 component を管理します。kubelet が API に作成できる場合、Kubernetes は mirror Pod を表示します。mirror オブジェクトは可視化のためのものです。static Pod の状態を決めるのは mirror オブジェクトの削除ではなくローカルマニフェストとランタイムです。[static Pod ガイド](https://v1-37.docs.kubernetes.io/docs/tasks/configure-pod-container/static-pod/#observe-static-pod-behavior)では、所属ノード上の実際のコンテナを確認する手順が示されています。

自己管理の systemd ホストへの承認済みアクセスがある場合は、kubelet ログと設定済み CRI エンドポイントから稼働中および終了済みのコンテナを確認します。マネージド Kubernetes では SSH アクセスを前提とせず、プロバイダーが提供する control plane ログとステータス経路を使います。以下の最初のコマンドは systemd 管理の kubelet から指定時間範囲のログを読み、次のコマンドは公式の CRI 一覧形式です。

```bash
sudo journalctl -u kubelet --since '15 minutes ago' --no-pager
sudo crictl ps -a
```

コンテナが繰り返し終了していないか、またコンテナ名が障害中の API、scheduler、controller に対応しているか確認します。static Pod ドキュメントでは `crictl logs` で選択したコンテナのログを読む方法も示されています。対象ノードで正しいコンテナ ID を使い、終了時刻を障害発生時刻と比較します。診断に必要な証拠だけを取得します。etcd の readiness が失敗している場合は、メンバーシップ変更やボリューム復旧を試みる前に、承認済みのデータストア手順書を確認します。API server の readiness 失敗は依存先の状況を示すものであり、データストア再構築の根拠ではありません。

## 復旧した API 経路で元の操作を検証する

同じ承認済みクライアントから失敗していた readiness チェックを繰り返し、元の API 操作種別も検証します。以前のリクエストが複数のバックエンド経路を通っていた場合は、トラフィックを受け入れる設定の全バックエンドが readiness プローブを通過することを確認します。レポートのリリースでは、次の観測可能な結果はノード割り当て、Pod の Ready 状態、Deployment ロールアウトの期待レプリカ数到達です。アプリケーションの実際のリクエストが成功することを確認し、component 修正時刻とワークロード最初の正常応答時刻の両方を記録します。この時系列によって、API の復旧とエンドツーエンドのロールアウト復旧を区別できます。

:::exam-lens 各症状を担当する component に結び付ける
API health エンドポイント、Pod 配置、controller の証拠を使って障害箇所を特定します。API に到達できない場合は、環境がサポートするノード上またはマネージド control plane の診断経路を使います。
:::
