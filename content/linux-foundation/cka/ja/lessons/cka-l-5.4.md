---
id: cka-l-5.4
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-5.4]
lang: ja
title: "Container output stream: 実践的なlogとeventの確認"
summary: "現在と前回のcontainer logを読み、streamを追跡し、複数containerとrestartをまたいで出力を評価します。"
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/reference/kubectl/generated/kubectl_logs/
    title: "kubectl logs (Kubernetes v1.37 CLI reference)"
    checked: 2026-12-23
    expect: ["--since-time", "--previous"]
  - url: https://v1-37.docs.kubernetes.io/docs/reference/kubectl/generated/kubectl_events/
    title: "kubectl events (Kubernetes v1.37 CLI reference)"
    checked: 2026-12-23
    expect: ["--for pod/web-pod-13je7", "--types"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/cluster-administration/logging/
    title: "Logging Architecture (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["latest log file", "Log rotation"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-application/debug-running-pod/
    title: "Debug Running Pods (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["previous container's crash log", "Examining pod logs"]
---

:::brief 再起動後のログに終了直前のエラーが見当たらない
`reports` 名前空間のキュー処理コンテナがロールアウト中に二度再起動しました。現在のログには処理待ちと表示され、同じ Pod のサイドカーも正常です。記録された時刻を手掛かりに、前回のコンテナのログ、終了状態、Pod イベントを照合します。
:::

## 対象のコンテナと実行回を指定する

一つの Pod にアプリケーションとサイドカーが同居する場合、Pod の仕様または `describe` の出力からコンテナ名を確認します。`kubectl logs` の `-c` で対象を指定し、同じ Pod 内で終了した直前の実行回を調べるには `--previous` を指定します。Deployment が別の Pod を作り直した場合は、その古い Pod のログをこのオプションで取得することはできません。

最後の終了理由と終了コードを確認します。初期化時のエラーは前回の標準エラー出力に残ることがあります。イメージ取得の失敗など、アプリケーションを開始する前の問題は Pod イベントで確認します。正常終了した場合でも再起動ポリシーに従って再起動する場合があります。ログ、終了情報、イベントの時刻と識別子をそろえてください。

:::predict worker と proxy が同居する Pod で worker だけが再起動しました。worker の前回の出力を選ぶには、どのオプションを使いますか。
`kubectl -n reports logs report-worker-6f7d -c worker --previous` を使います。`-c worker` で worker コンテナを指定し、`--previous` で保持されている直前のコンテナインスタンスのログを表示します。
:::

## 調査対象の時間範囲を決める

[公式の logs リファレンス](https://v1-37.docs.kubernetes.io/docs/reference/kubectl/generated/kubectl_logs/#examples)、[前回のコンテナのログ取得](https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-application/debug-running-pod/#examining-pod-logs)、[events の対象指定](https://v1-37.docs.kubernetes.io/docs/reference/kubectl/generated/kubectl_events/#examples)を事故チケットの名前に合わせています。読み取り時の context と名前空間を合わせます。

```bash
kubectl -n reports describe pod report-worker-6f7d
kubectl -n reports logs report-worker-6f7d -c worker --previous --timestamps --tail=80
kubectl -n reports events --for pod/report-worker-6f7d
kubectl -n reports logs report-worker-6f7d -c worker --since=15m --timestamps
```

期間の指定には `--since` または RFC3339 形式を受け取る `--since-time` のどちらかを使います。引き継ぎでは固定の開始時刻を共有すると同じ範囲を再現できます。`--tail` は直近の出力を絞り込むので、再試行の出力が多い場合は最初の失敗が含まれないことがあります。アプリケーションが表示した時刻、ログに付いたタイムスタンプ、イベント時刻を区別して記録します。

`-f` で対象コンテナの出力を追い、別の端末から承認済みのテスト要求を送ります。観測中にコンテナが再起動した場合は、Pod の状態を読み直して、見ている実行回を確かめます。

```bash
kubectl -n reports logs -f report-worker-6f7d -c worker --tail=20 --timestamps
```

レプリカが複数ある場合は要求 ID やジョブ ID から担当 Pod を特定します。複数のログを検索するときは `--prefix` を利用して発生元を識別できます。ロールアウトの前後でラベルを共有していることがあるため、Pod の所有者と作成時刻も確認します。

## シミュレーションで前回のログとイベントを照合する

```oca-lab
{
  "id": "cka-l-5-4-previous-logs",
  "type": "terminal",
  "title": "前回の worker のエラーを見つける",
  "prompt": "読み取り専用の kubectl コマンドを使い、再起動時の worker を調べます。",
  "promptText": "stage-admin$",
  "hostTitle": "Kubernetes ログとイベント演習",
  "envBadge": "シミュレーション",
  "welcome": "読み取り専用です。report-worker-6f7d には worker と proxy があり、worker が再起動しました。",
  "trademark": "Kubernetes 公式ドキュメントに基づくブラウザーシミュレーションです。Kubernetes は The Linux Foundation の商標です。OpenCert Academy は The Linux Foundation と提携していません。",
  "tasks": [
    {
      "id": "previous",
      "prompt": "worker の前回の出力を最後の 80 行に絞り、タイムスタンプを付けて表示します。",
      "hint": "kubectl -n reports logs report-worker-6f7d -c worker --previous --timestamps --tail=80 を実行します。",
      "accept": [
        "^kubectl -n reports logs report-worker-6f7d -c worker --previous --timestamps --tail=80$"
      ]
    },
    {
      "id": "events",
      "prompt": "reports 名前空間でこの Pod のイベントを表示します。",
      "hint": "kubectl -n reports events --for pod/report-worker-6f7d を実行します。",
      "accept": [
        "^kubectl -n reports events --for pod/report-worker-6f7d$"
      ]
    }
  ],
  "commands": {
    "kubectl -n reports logs report-worker-6f7d -c worker --previous --timestamps --tail=80": "2026-12-23T09:18:04Z ERROR worker startup: report template path /app/templates/receipts.yaml does not exist",
    "kubectl -n reports logs report-worker-6f7d -c worker": "worker ready; waiting for new reports",
    "kubectl -n reports events --for pod/report-worker-6f7d": "LAST SEEN   TYPE      REASON    OBJECT                   MESSAGE\n3m          Warning   BackOff   pod/report-worker-6f7d   Back-off restarting failed container worker"
  }
}
```

前回のログはテンプレートのパスがないことを示しています。`BackOff` は kubelet がコンテナの再試行を行った証拠です。マウントを用意するボリュームとアプリケーションの参照パスを調べ、マニフェストと実際の Pod を比べます。修正後は Ready 状態と再起動回数を確認し、既知の要求でレポートを一件処理できるか試します。

## ログの保持範囲を確認する

[ログの仕組み](https://v1-37.docs.kubernetes.io/docs/concepts/cluster-administration/logging/#log-rotation)によると、標準出力と標準エラー出力はランタイムのログに記録され、`kubectl logs` で取得できるのは最新のログファイルです。ローテーション前の出力や削除された Pod の出力が必要な場合は、保存されていれば集約先で検索します。アプリケーションが独自のファイルだけに書く構成では、そのファイルを対象とする収集設定が必要です。保存録には名前空間、Pod 名と必要に応じて UID、コンテナ名、終了理由とイベントの時刻を記載し、共有に必要な範囲だけログを抜き出します。

:::exam-lens エラーが発生した実行回を選ぶ
名前空間、Pod 名とコンテナ名を指定します。同じ Pod 内で前回の再起動を調べるには `--previous` を使い、アプリケーションの外側で生じた障害はイベントと照合します。
:::
