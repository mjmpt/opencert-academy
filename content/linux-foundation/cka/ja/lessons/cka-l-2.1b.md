---
id: cka-l-2.1b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.1]
lang: ja
title: "Deploymentのrollbackとrollout履歴の確認"
summary: "kubectl rollout undoで失敗したrolloutを戻し、履歴を確認してrolloutを安全にpauseします。"
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/workloads/controllers/deployment/
    title: "Deployments, rollback and revision retention (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["revisionHistoryLimit", "You cannot rollback a paused Deployment"]
  - url: https://kubernetes.io/docs/reference/kubectl/generated/kubectl_rollout/kubectl_rollout_history/
    title: "kubectl rollout history"
    checked: 2026-12-23
    expect: ["--revision"]
  - url: https://kubernetes.io/docs/reference/kubectl/generated/kubectl_rollout/kubectl_rollout_undo/
    title: "kubectl rollout undo"
    checked: 2026-12-23
    expect: ["--to-revision", "--dry-run"]
---

:::brief リリース障害、準備完了でもチェックアウトが失敗する
`stage` の `checkout` Deployment は、リビジョン 12 への更新後に 3 レプリカが Available になりました。しかし、テスト用の注文を送るとアプリケーションエラーが返ります。リリース担当者は、正常動作を確認したリビジョン 11 のテンプレートを復元する判断を承認しました。障害時の証拠を保存し、パイプラインによる問題の再発を防ぎ、同じテスト注文が復旧後に成功することを確認します。
:::

## 復元先を決める前に変更内容を特定する

最初に kubeconfig の現在のコンテキストを表示し、チケットで指定された Namespace の Deployment を読み取ります。現在のテンプレートの設定、イメージ、リリースの注釈を記録します。実際に使用中のイメージが分からなければ、Deployment が管理する ReplicaSet を確認します。障害の発生時刻をロールアウトやパイプラインの実行履歴と照合してください。ロールアウトの成功はコントローラーの完了条件を満たした証拠です。アプリケーションのすべてのリクエストが成功することまでは確認できません。

`kubectl rollout history` で対象 Deployment の利用可能なリビジョンを確認します。次に `--revision` を指定して候補を調べます。出力には保存された Pod テンプレートの内容が表示されます。変更理由が表示されない場合も、イメージ名、環境変数、ボリュームの参照を照合できます。変更理由は注釈に由来するので、リリース手順で記録していない情報は表示されません。候補のテンプレートで同じ機能試験が成功したかをチケットやリポジトリで確認します。

Kubernetes は古い ReplicaSet にリビジョンの情報を保持します。残す古い ReplicaSet の数を `revisionHistoryLimit` が指定し、既定値は 10 です。整理は Deployment が完了してから実行されます。連続してロールアウトに失敗した場合は、一時的に上限より多く残ることがあります。0 を指定すると、整理が完了した後は古い履歴を使えません。必要な履歴がなければ、ソース管理上の承認済みマニフェストを用意し、参照先のイメージと設定が利用可能か確認します。番号が小さいという理由だけで復元先を選ぶと、別の障害を再発させるおそれがあります。

| 証拠 | 確認できること | 次に調べること |
|---|---|---|
| `kubectl rollout history` | 対象の利用可能なリビジョン | 選んだリビジョンのテンプレート |
| `kubectl rollout status` | 監視中のロールアウトの進行状況 | アプリケーションへのテストリクエスト |
| `kubectl get replicasets` | テンプレート別のレプリカ数と準備状態 | イメージと使用中のエンドポイント |
| パイプラインのログとマニフェストのリポジトリ | デリバリーツールが適用する望ましい状態 | 復旧後の設定を適用元にも反映 |

## 指定した Pod テンプレートを復元する

Kubernetes の[ロールバック例](https://v1-37.docs.kubernetes.io/docs/concepts/workloads/controllers/deployment/#rolling-back-a-deployment)では `--to-revision` で復元先を指定します。ここでは `stage` にある `checkout` に合わせて、対象名とリビジョン番号を変更しています。許可された検証環境で、把握している対象と復元先に置き換えてください。履歴の参照は読み取りです。`--dry-run` を付けない `undo` は Deployment を変更し、Pod の入れ替えを招くことがあります。

```bash
kubectl config current-context
kubectl -n stage rollout history deployment/checkout
kubectl -n stage rollout history deployment/checkout --revision=11
kubectl -n stage rollout undo deployment/checkout --to-revision=11 --dry-run=server
kubectl -n stage rollout undo deployment/checkout --to-revision=11
kubectl -n stage rollout status deployment/checkout --timeout=2m
```

サーバー側のドライランは要求の妥当性を確認しますが、変更を保存しません。Pod の起動、イメージ取得、マイグレーションの互換性、readiness は検証できません。実行前に復元先の内容を確認します。デプロイツールが問題のある版を継続的に適用する場合は、運用担当者と手順を調整するか、ツール経由で修正を適用します。手動で復旧しても、次の同期で以前の設定に戻されることがあるためです。

`undo` は古い Pod テンプレートを使って新たなロールアウトを開始します。Deployment のすべての設定や、ほかのオブジェクトが元に戻るわけではありません。ロールバック前に 5 レプリカへ増やしていた場合、元の 3 レプリカを前提とせず、復旧計画と照合します。以前のテンプレートが同じ名前の ConfigMap を参照する場合、新しい Pod は現在の ConfigMap を使用します。データベースのスキーマ変更も別の作業です。古いアプリケーションにリクエストを流す前に互換性を確認し、必要なら承認済みのデータ復旧手順を実施します。

:::predict リビジョン 11 は `checkout-settings` を参照していました。リビジョン 12 の変更では名前を保ったまま ConfigMap の値を変えました。`undo` で以前の値も戻りますか。
戻りません。復元するテンプレートに含まれるのは参照です。ConfigMap は別の API オブジェクトです。値を戻すには承認済みの設定を別途復元します。
:::

## 一時停止は複数の変更をまとめて準備するときに使う

Deployment を一時停止すると、複数の Pod テンプレート変更を準備してからロールアウトを開始できます。一時停止中にテンプレートを編集しても、再開まで新しいロールアウトは始まりません。GitOps コントローラーやパイプラインからの書き込みは別に調整します。この操作自体でトラフィックを停止したり、クライアントに影響している変更を取り消したりはできません。

一時停止中の Deployment は再開するまでロールバックできません。再開時には保留中の変更が適用される可能性があるため、一時停止中のテンプレート編集を先に調べます。リリース担当者と復旧対象と操作順を決めてください。障害時は、一時停止を現在の ReplicaSet やエンドポイントの確認の代わりにしません。`ProgressDeadlineExceeded` を記録した場合は、その原因を調査します。Kubernetes は進行期限を超えた状態を報告しますが、それだけでロールバックは開始しません。

## コントローラーの完了とアプリケーションの復旧を個別に確認する

`undo` の後、同じコンテキストと Namespace で Deployment を監視します。望ましいレプリカ数、更新済み数、Available 数をチケットと比較します。リビジョン番号の一致だけで判断せず、実際のテンプレートのイメージを調べます。リビジョン 11 のテンプレートを復元した更新が、履歴上は新しい番号で記録されることがあります。可変タグを使う場合は、稼働中の Pod のイメージダイジェストも確認すると、どのイメージが実行されているかをより確実に判断できます。

監視がタイムアウトしたら、Deployment の条件を確認し、復元された Pod が起動して Ready になれるかを調べます。承認済みの古いイメージがレジストリから削除されていた場合、元のリリースに記録されたダイジェストから不足するアーティファクトを特定できます。probe の条件を変えても、取得できないイメージは起動しません。レジストリの手順でアーティファクトを復旧するか、互換性が確認されたリリースを選び直します。

必要な Pod が Available になったら、障害時と同じテスト注文を送信します。顧客情報を転記せずに、テストの経路、結果、時刻を記録します。デプロイの適用元に復旧済みのテンプレートが反映され、パイプラインが障害のある版を再適用しないことを確認します。望ましい状態、デプロイ結果、アプリケーションの動作は別々の証拠で確認します。

:::exam-lens 求められた結果に合わせてコマンドを選ぶ
`history --revision` は保存された内容の確認、`undo --to-revision` はテンプレートの再適用、`status` は収束の監視です。対象 Namespace で復元後のテンプレートとレプリカの状態を調べます。ConfigMap の値やデータベースの状態の復元は別の操作です。
:::
