---
id: ckad-l-2.2
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-2.2
lang: ja
title: Deployments とローリングアップデートを管理する
summary: Deployment テンプレートを安全に変更し、ロールアウトの進行状況を監視して、問題のあるリビジョンから復旧します。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
  title: Deployments (Kubernetes)
  checked: '2026-12-12'
  expect:
  - A Deployment provides declarative updates for Pods and ReplicaSets
  - maxUnavailable
- url: https://kubernetes.io/docs/concepts/workloads/controllers/replicaset/
  title: ReplicaSets (Kubernetes)
  checked: '2026-12-12'
  expect:
  - maintain a stable set of replica Pods running
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
決済チームが、予定されたメンテナンス時間中に API イメージを変更します。マニフェストは問題なく適用されますが、新しい Pod は、イメージでヘルスエンドポイントの名前が変更されているため、readiness に失敗します。管理者は Deployment と ReplicaSet の関係を把握し、ロールアウトの状態を調べ、正常な Pod を手作業で削除せずに最後に正常だったリビジョンへ戻す必要があります。このレッスンでは、宣言的な更新とコントローラーの証跡を用いて、変更をレビュー可能にします。
:::

## 知っておくべきこと

### Deployment テンプレートがリビジョンの境界です

Deployment は、一連の Pod の望ましい状態を定義します。Deployment は ReplicaSet を管理し、ReplicaSet は一致するレプリカの安定した集合を維持します。Pod テンプレートのフィールドを変更すると、Deployment は新しい ReplicaSet を作成し、以前の ReplicaSet をスケールダウンしながら新しい ReplicaSet をスケールアップします。レプリカ数だけを変更しても、Pod テンプレートのリビジョンは変わりません。コンテナーイメージ、コマンド、ラベル、またはその他のテンプレートフィールドを変更すると、リビジョンが変わります。

レビューの単位は Pod テンプレートです。Deployment のセレクターは Pod テンプレート内のラベルと一致する必要があり、作成後に変更すべきではありません。イメージだけを変更する更新でも、新しいテンプレートリビジョンが作成されます。テンプレートに追加したラベルは Service や他のセレクターに影響することがあるため、イメージ文字列だけに注目せず、差分全体を確認してください。宣言的なマニフェストを使い、望ましい状態を可視化して再現可能に保ちます。

### ローリングアップデートは可用性と速度のバランスを取ります

RollingUpdate 戦略を使う Deployment では、`maxSurge` によって更新中に望ましいレプリカ数を超えて存在できる Pod 数の上限が決まります。`maxUnavailable` は更新中に使用できなくなるレプリカ数の上限を定めます。これらの値には、絶対数または割合を指定できます。省略した場合は API のデフォルトが適用されます。記憶したデフォルトに頼らず、レンダリングされたオブジェクトを確認してください。両方を 0 にすることはできません。そうすると、コントローラーが Pod を追加も削除もできなくなるためです。

可用性は、レプリカ数、スケジューリング容量、イメージの取得時間、readiness プローブ、アプリケーションの動作によって決まります。新しい Pod が readiness に失敗すると、ロールアウトが停止することがあります。Deployment コントローラーは調整を続けますが、進行期限を過ぎると停止状態が報告される場合があります。`kubectl rollout status` コマンドはロールアウトの状態を待機しますが、失敗しているイメージやプローブを修復するものではありません。進行が止まったら、新しい ReplicaSet と Pod を調査してください。

### リビジョン履歴を使って制御されたロールバックができます

Pod テンプレートが変更されると、Deployment コントローラーはリビジョンを記録します。`kubectl rollout history` はリビジョンを一覧表示し、`kubectl rollout undo` は以前のテンプレートリビジョンに戻します。Undo は以前のテンプレートに向けた新しい更新を作成します。インシデントの履歴を消去するものではありません。復元後のイメージとロールアウトの状態を確認してください。ロールバックはアプリケーションデータのロールバックではありません。新しいバージョンが互換性のない永続データを書き込んでいた場合、古いコンテナーに戻してもサービスが復旧するとは限りません。

複数のテンプレート編集をまとめる間、ロールアウトを一時停止し、その後再開してコントローラーに変更を適用させることもできます。一時停止は明確な意図をもって短時間に限って行ってください。一時停止中の Deployment は期待される進行を行わないため、変更プロセスでは再開の担当者を記録する必要があります。試験の小規模なタスクでは、問題文が編集の一括適用を求めない限り、直接イメージを更新して状態を確認するほうが明確です。

### コントローラーの連鎖を順番に診断します

まず Deployment の望ましいレプリカ数と利用可能なレプリカ数、戦略、状態を確認します。次に ReplicaSet を調べて、古いリビジョンと新しいリビジョンを特定します。最後に、新しい ReplicaSet が所有する Pod を確認し、スケジューリングの失敗、イメージ取得エラー、コンテナーの終了、readiness の失敗を調べます。この順序は所有関係の連鎖をたどり、原因を絞り込みます。失敗中の Pod を削除しても、通常は ReplicaSet が同じ問題を持つテンプレートで別の Pod を作成します。

更新が成功した後も、ロールバックに備えて古い ReplicaSet がスケールダウンされた状態で残ることがあります。これを重複した稼働ワークロードと誤解しないでください。望ましい数、現在の数、ready の数、利用可能な数を比較し、コントローラーが安定するまでロールアウトを監視してください。容量不足で surge Pod をスケジュールできない場合は、可用性への影響を理解したうえでのみ更新戦略を調整します。使用できないレプリカ数を急いで増やすと、復旧可能なリリース障害が停止につながることがあります。

## 実際の動作

現在のイメージとロールアウトの状態を確認してから、Deployment のインターフェースを通じてテンプレートを更新します。この例では、`prod` 名前空間に既存の Deployment `payments-api` があるものとします。

```bash
kubectl -n prod get deployment payments-api -o wide
kubectl -n prod rollout status deployment/payments-api
kubectl -n prod set image deployment/payments-api api=registry.example.invalid/payments/api:v12
kubectl -n prod rollout status deployment/payments-api --timeout=120s
kubectl -n prod get deployment,replicaset,pods -l app=payments-api
```

ロールアウトが停止した場合は、Undo するかどうかを決める前に、イベントと新しい Pod を調べます。

```bash
kubectl -n prod describe deployment payments-api
kubectl -n prod get pods -l app=payments-api
kubectl -n prod describe pod <new-pod-name>
kubectl -n prod rollout history deployment/payments-api
kubectl -n prod rollout undo deployment/payments-api
kubectl -n prod rollout status deployment/payments-api --timeout=120s
```

Undo コマンドは以前の Pod テンプレートを復元します。復元後のイメージが正常動作を確認済みのイメージであることと、利用可能なレプリカが回復することを確認してください。障害の原因がプローブパスの不一致であれば、イベントとコンテナーログからその原因を特定できます。変更記録のために、失敗したリビジョンの証跡を保管してください。コントローラーの履歴とタイムスタンプはインシデントレビューに役立ちます。

| 戦略 | 置き換え動作 | 適する状況 |
|---|---|---|
| `RollingUpdate` | surge と使用不可の上限の範囲内で Pod を追加および削除します | バージョンを短時間併存させられる通常の更新 |
| `Recreate` | 新しい Pod を作成する前に古い Pod を終了させます | バージョンを安全に同時実行できず、停止が許容される場合 |
| 手動での Pod 削除 | コントローラーが同じテンプレートから Pod を再作成します | 個別の Pod 障害からの復旧。テンプレートのロールバックには使いません |

Deployment のイメージを変更するとテンプレートが更新され、ロールアウトが作成されます。異常な Pod を 1 つ削除しても、テンプレートは変わらず、イメージ、コマンド、プローブも修正されません。Recreate 戦略は重複稼働を避けられますが、置き換えの起動中に空白期間が生じます。ローリング戦略は可用性を維持できますが、置き換え中の容量と後方互換性が必要です。

controller が反映するのは desired state であり、リリースチケットやイメージレジストリのイベントではありません。Pod template を更新すると新しい ReplicaSet が作成され、reconciliation が始まります。Deployment の replica 数を変更しても、それだけでは新しい revision は作成されません。新しい Pod が ready にならない場合や、quota によって scheduling できない場合など、進行が止まると rollout が停止することがあります。strategy を変更する前に、Deployment の conditions と ReplicaSet の events を調べます。`maxUnavailable` と `maxSurge` は rolling update 中の一時的な可用性と追加 Pod 数のトレードオフを制限します。値は replica 数とクラスターの空き容量に合わせます。どちらかの値をゼロにした場合の意味は異なるため、同じ挙動だと決めつけず API ドキュメントを確認します。

:::predict 新しい Deployment リビジョンは ReplicaSet の一覧にありますが、その Pod は Ready ではなく、ロールアウトも進行していません。イメージの取得は成功し、イベントには readiness probe の失敗が表示されています。最初の診断手順としてロールバックすべきですか。
いいえ。証拠からは、イメージが見つからないのではなく、起動したリビジョンで readiness の条件が満たされていないことが分かります。まず Pod のイベント、設定されたパスとポート、アプリケーションの応答を調べます。リビジョンに問題があると確認できた場合や、変更時間内の復旧が必要な場合は、意図を明確にしてロールバックし、その後テンプレートを修正します。リビジョン番号だけでは失敗の原因は分かりません。
:::

:::warning よくある落とし穴
- **apply の成功をロールアウトの成功とみなす。** ロールアウトの状態を待ち、利用可能なレプリカを確認してください。
- **失敗した Pod を何度も削除する。** ReplicaSet は同じ問題を持つテンプレートで Pod を再作成します。
- **データへの影響を確認せずに Undo する。** テンプレートのロールバックでは、データベースやキューの変更は元に戻りません。
- **履歴の各リビジョンがすべての編集に対応すると考える。** テンプレートの変更でリビジョンが作成されます。スケール変更だけでは作成されません。
- **リリースを速めるため、可用性の上限を厳しく設定する。** 使用不可になるレプリカが増えると、サービス容量が低下することがあります。
- **更新中に Deployment のセレクターを変更する。** セレクターは安定した所有関係の契約であり、変更すべきではありません。
:::

:::exam-lens 試験のポイント
- Deployment から ReplicaSet、Pod へと続く所有関係をたどる。
- どの編集が新しい Pod テンプレートリビジョンを作成するかを特定する。
- surge と使用不可の上限がローリングアップデートに与える影響を説明する。
- rollout status と history を使って更新を確認または復旧する。
- Pod の削除と Deployment テンプレートの復元を区別する。
:::

## まとめ

- Deployment は ReplicaSet を管理し、ReplicaSet は一致する Pod を維持します。
- テンプレートの変更によって新しいリビジョンと置き換えプロセスが始まります。
- ローリングアップデートの上限は、更新速度と可用性のバランスを取ります。
- ロールアウトの状態は進行状況を報告し、イベントと Pod の詳細から障害の原因を調べられます。
- Undo はテンプレートリビジョンを復元しますが、外部のアプリケーションデータは元に戻しません。
