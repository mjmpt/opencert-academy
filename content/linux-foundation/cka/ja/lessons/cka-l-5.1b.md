---
id: cka-l-5.1b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-5.1]
lang: ja
title: "Node incidentの実践: pressure、eviction、回復"
summary: "memoryとdisk pressureによるevictionに対処し、nodeを回復してworkloadが正しく再配置されたことを確認します。"
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/scheduling-eviction/node-pressure-eviction/
    title: "Node-pressure Eviction (Kubernetes)"
    checked: 2026-12-23
    expect: ["node-pressure eviction", "Pod Priority"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/cluster-administration/logging/
    title: "Logging Architecture (Kubernetes)"
    checked: 2026-12-23
    expect: ["Log rotation"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/safely-drain-node/
    title: "Safely Drain a Node (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["--ignore-daemonsets", "kubectl uncordon"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-cluster/crictl/
    title: "Debugging Kubernetes nodes with crictl (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["crictl ps -a"]
---

:::brief ワーカーノードでローカルストレージが逼迫した
取り込み処理のピーク時に `worker-east-2` から複数の報告用 Pod が消え、代替 Pod が別のノードで起動しました。元のノードには `DiskPressure` が残っています。一方、別ノードのサービスで `OOMKilled` が記録されました。リソースの種類としきい値、Pod またはコンテナに起きたことをそれぞれ確認します。
:::

## 退避を引き起こしたシグナルを特定する

kubelet は使用可能なメモリ、ディスク容量、inode、PID などを監視します。[Kubernetes のノードプレッシャーによる退避](https://v1-37.docs.kubernetes.io/docs/concepts/scheduling-eviction/node-pressure-eviction/)には、しきい値に達した場合の回収と退避が説明されています。`DiskPressure` は空きバイト数と空き inode のいずれかが不足した結果として発生します。小さいファイルが多い場合、容量に空きがあっても inode が先に不足することがあります。ログ、ランタイム、ローカルボリュームが実際に置かれているファイルシステムを識別し、両方を測ります。

コンテナの上限に達した結果として `OOMKilled` が記録されるとき、ノードに `MemoryPressure` が出るとは限りません。コンテナの前回終了状態、設定上限、使用量の履歴を確認します。kubelet がノード逼迫により Pod を退避した場合は、Pod の状態とイベントに証拠が残ります。コントローラーが作成した代替 Pod には別の識別子が付きます。その Pod の再起動回数がゼロでも、元のノードの逼迫が解消したかは別に確認します。

kubelet が退避前に回収できる対象はファイルシステムの構成によります。イメージの削除で空く領域とログが占める領域は別のことがあります。[ログのローテーション](https://v1-37.docs.kubernetes.io/docs/concepts/cluster-administration/logging/#log-rotation)と、アプリケーションがボリュームに書くデータを分けて確認します。退避順にはリソース要求に対する使用量や Pod Priority が関係します。inode や PID には Pod の要求量がないため Priority が基準になります。QoS クラスだけで個別の退避結果を決めつけず、イベントを確認します。

ソフトしきい値は設定された猶予時間を超えると効きます。ハードしきい値にはその猶予がありません。実際の kubelet 設定を参照し、どの計測項目がどの値を超えたか記録します。容量、保持期間、ファイル増加の原因を調べてから修復方法を決めます。

## API の記録とホストの証拠を突き合わせる

[Kubernetes のクラスタ診断手順](https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-cluster/)に沿って、退避された Pod とノードを確認します。Pod やイベントが消える前に記録を保存します。ホスト側のコマンドは承認済みの対象ノードで、実際のパスとランタイム接続先を確認してから実行します。[CRI の診断手順](https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-cluster/crictl/)も参照できます。

```bash
kubectl describe node worker-east-2
kubectl -n reporting describe pod report-worker-7d9c
kubectl get pods -A --field-selector spec.nodeName=worker-east-2 -o wide
```

```bash
df -h /var/log /var/lib/kubelet
df -i /var/log /var/lib/kubelet
sudo crictl ps -a
```

二つの `df` 出力を比較して、ログと kubelet のデータが同じファイルシステムにあるか確認します。`crictl ps -a` は停止済みコンテナも表示します。ストレージ使用量はファイルシステム上で別に調べます。

## 次に行う確認を選ぶ

```oca-lab
{
  "id": "cka-l-5-1b-pressure-evidence",
  "type": "branch",
  "title": "DiskPressure の原因となったリソースを見つける",
  "prompt": "報告用のワーカーに DiskPressure が出ています。シグナルから原因を特定し、復旧を確認します。",
  "trademark": "Kubernetes 公式ドキュメントに基づくブラウザーシミュレーションです。Kubernetes は The Linux Foundation の商標です。OpenCert Academy は The Linux Foundation と提携していません。",
  "start": "pressure",
  "nodes": {
    "pressure": {
      "prompt": "ノードの空きバイト数には余裕がありますが DiskPressure が出ています。次に何を調べますか。",
      "choices": [
        {
          "label": "ランタイムとログのファイルシステムで空き inode を調べる",
          "next": "recovery",
          "verdict": "best",
          "outcome": "ログのファイルシステムで inode が不足しています。",
          "explain": "DiskPressure は空きバイト数と空き inode の両方を対象にします。該当するマウントを特定し、多数のファイルを作成している処理を探します。"
        },
        {
          "label": "Pod のメモリ上限を引き上げる",
          "verdict": "avoid",
          "outcome": "ディスクの状態は変わりません。",
          "explain": "メモリの上限を変えてもディスク容量や inode は増えません。"
        }
      ]
    },
    "recovery": {
      "prompt": "担当者が対象ファイルシステムでローテーションを修正しました。どの証拠で復旧を確認しますか。",
      "choices": [
        {
          "label": "inode、スケジューリング状態、代替 Pod の Ready 状態を確認する",
          "verdict": "best",
          "outcome": "逼迫が解消し、サービスにアクセスできました。",
          "explain": "ファイルシステムの余裕とノード条件を確認します。Service 経由の要求で代替 Pod が応答することも確かめます。"
        },
        {
          "label": "クリーンアップの終了直後にチケットを閉じる",
          "verdict": "avoid",
          "outcome": "ノードとアプリケーションの復旧が未確認です。",
          "explain": "処置コマンドの終了結果は、ノード条件やサービスの挙動を示しません。"
        }
      ]
    }
  }
}
```

## 逼迫の原因を解消してからノードを戻す

業務上必要な場合は[安全なノードのドレイン手順](https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/safely-drain-node/)に従います。事前に PodDisruptionBudget、DaemonSet、ローカルまたは一時ボリューム上のデータを確認します。PodDisruptionBudget は自発的な中断を制限します。kubelet のノード逼迫による退避は別の処理です。

ローテーションを修正した後、代表的な負荷で空き inode とバイト数を測り、ノード条件の変化を確認します。必要な承認を得て cordon を解除したら、代替 Pod の配置と Ready 状態、Service を介した要求の成功を確認します。ログ保持や転送の要件を確認し、一時データを消すときはアプリケーションの担当者と対象パスを照合します。別サービスのメモリ再起動については、同じ種類の負荷で終了理由とリソース使用量を確認し、Pod が置き換わっても配置条件を満たすことを確かめます。

:::exam-lens ノードの逼迫とコンテナの上限を区別する
実際に発生したシグナルと、Pod またはコンテナの終了状態を確認します。容量を回復したら、代替 Pod とアプリケーションの正常性を個別に検証します。
:::
