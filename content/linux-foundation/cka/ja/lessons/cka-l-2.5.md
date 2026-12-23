---
id: cka-l-2.5
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.5]
lang: ja
title: "Admissionとschedulingの上限: request、limit、quota"
summary: "リソースrequestとlimitを設定し、LimitRangeとResourceQuotaを適用し、admissionへの影響を理解します。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/configuration/manage-resources-containers/
    title: "Resource management for Pods and containers (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["cpu throttling", "requests and limits"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/policy/limit-range/
    title: "Limit Ranges (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Default", "403 Forbidden"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/policy/resource-quotas/
    title: "Resource Quotas (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["aggregate resource consumption per namespace", "403 FORBIDDEN"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/workloads/pods/pod-qos/
    title: "Pod Quality of Service Classes (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["BestEffort", "Burstable", "Guaranteed"]
---

:::brief キャパシティチケット: 新しい ReplicaSet が全 Pod を作成できない
チームが `stage` に画像ワーカー用 Deployment を適用しました。Deployment は存在しますが、ReplicaSet が 4 つ目の Pod を作成できません。同じサービスの過去の障害では、Pod は作成成功したものの Pending のまま残りました。運用者はクォータ拒否、スケジューリング制約、実行中コンテナの limit 超過を切り分ける必要があります。
:::

## ワークロードライフサイクルのどの段階の制御か特定する

API server は Pod を永続化する前に admission を処理します。LimitRange は不足している request や limit に既定値を補い、制約外の値を拒否できます。ResourceQuota は namespace 予算を超える操作を拒否できます。admission 後、scheduler が Pod の request や他制約を使って適格ノードを探します。コンテナ実行後は kubelet とランタイムが limit を強制します。各判断は異なる証拠を残します。

| 段階 | 制御の例 | 失敗の証拠 |
|---|---|---|
| Admission | `LimitRange` の最小・最大、`ResourceQuota` のハード上限 | API 拒否または ReplicaSet の `FailedCreate` イベント |
| Scheduling | Pod request とノードの割り当て可能量および割当済み request の比較 | 受理済み Pod がスケジューリングイベント付きで Pending に残る |
| Runtime | CPU およびメモリの limit | CPU スロットリングや `OOMKilled` などのコンテナ終了 |

request はコンテナが必要とする容量の見積もりで、scheduler の配置計算に使われます。CPU とメモリの request は別のリソース量です。CPU の `250m` は 1 CPU の 4 分の 1、`256Mi` は 2 進数のメモリ量です。CPU limit を超えようとしたコンテナはノードに空きがあってもスロットリングされ得ます。過剰なメモリを使うプロセスは代わりに終了させられる場合があります。メモリ limit は予約量ではありません。namespace クォータに空きがあっても request を満たすノードがなければスケジューリング問題です。

## ロールアウト中の新旧 Pod 分を見込んで予算を組む

公式の [ResourceQuota ドキュメント](https://v1-37.docs.kubernetes.io/docs/concepts/policy/resource-quotas/#requests-vs-limits)は request 合計と limit 合計を区別しています。[LimitRange ガイド](https://v1-37.docs.kubernetes.io/docs/concepts/policy/limit-range/)は既定値付与と検証を説明しています。下の例は namespace 全体の request 予算とコンテナの既定 request・limit を設定します。サンドボックス namespace `stage` を想定しています。共有 namespace では既存クォータを確認し、適用前に所有者と協議します。

```yaml
apiVersion: v1
kind: LimitRange
metadata:
  name: worker-defaults
  namespace: stage
spec:
  limits:
    - type: Container
      defaultRequest:
        cpu: "250m"
        memory: "256Mi"
      default:
        cpu: "500m"
        memory: "512Mi"
---
apiVersion: v1
kind: ResourceQuota
metadata:
  name: worker-budget
  namespace: stage
spec:
  hard:
    requests.cpu: "1"
    requests.memory: "1Gi"
    pods: "4"
```

他にクォータを使うワークロードがなければ、既定 request を持つ単一コンテナ Pod 4 つで予算を満杯にします。合計は 1 CPU と 1,024 MiB です。5 つ目は request 予算とオブジェクト数上限の両方を超えます。実際の namespace では既存使用量とサイドカーの request も確認します。`requests.cpu` の予算は `limits.cpu` の予算とは別です。このマニフェストは LimitRange で個別コンテナの既定値を与えていますが、limit の namespace 合計は宣言していません。

ローリングアップデート中は新旧 ReplicaSet の Pod が同時に存在し得ます。空の namespace の例では旧 3 Pod に対して追加 1 Pod の余地がありますが、旧 4 Pod でクォータが満杯の状態で可用性を落とさずサージしようとすると追加 Pod が拒否され得ます。ロールアウト設定とクォータ使用量の両方を確認します。`maxSurge: 1` が admission を回避したりノード容量を増やしたりできるとは約束しないでください。サービスの可用性要件を保つ承認済みクォータ変更かロールアウト戦略を選びます。

## 適用済み Pod とテンプレートを比較する

Deployment の Pod テンプレートだけを見て適用済み Pod と同じと思い込みがちですが、提出テンプレートに書かれていない既定値が admission で追加されている場合があります。調査時は実際の Pod の request と limit を読みます。既定値を変えたときは承認済み namespace で新規 Pod を作成して確認します。既存コンテナには変更後の LimitRange が遡って適用されません。init コンテナやサイドカーが計算に影響するワークロードではそれらの設定も比較します。

```bash
kubectl -n stage describe resourcequota worker-budget
kubectl -n stage describe limitrange worker-defaults
kubectl -n stage get replicasets
kubectl -n stage get pods -o wide
kubectl -n stage get events --sort-by=.metadata.creationTimestamp
```

ReplicaSet が `FailedCreate` を繰り返している場合は、イベント内の実際の admission 応答を探します。クォータエラーには通常、制限されたリソースと要求値が表示されます。ノード容量を増やしてもその API ポリシーは満たせません。Pod が存在して `FailedScheduling` を報告しているなら、ノードの割り当て可能量とスケジュール済み request を調べます。配置を阻んでいるのが request のとき、limit を減らしても効果はありません。コンテナが起動後に `OOMKilled` で終了したなら、limit、実測メモリ、ワークロード変更有無を確認します。これはランタイム段階の証拠です。

## 適切な問いに QoS クラスを当てはめる

一般的なコンテナ単位のモデルでは、全コンテナで CPU とメモリの request・limit が設定され等しい場合が Guaranteed、どちらもない場合が BestEffort、その他の組み合わせは通常 Burstable です。割り当てられたクラスは `status.qosClass` で確認できます。QoS はリソース逼迫時の検討順序に影響しますが、スケジュール不能ノードにリソースを生んだり namespace クォータを上書きしたりはしません。期待と異なる場合は適用済みリソース設定を見直します。

:::predict ReplicaSet がサージ Pod の作成で `requests.cpu` 超過になると報告していますが、クラスタにはアイドル状態のノードがあります。ノード追加でロールアウトは直りますか。
アイドルノードは namespace クォータを変えません。クラスタ容量を変える前に、クォータ、同時稼働する全 Pod の request、許可されたロールアウト戦略を確認します。
:::

## キャパシティ変更をサービス要件に合わせる

クォータ引き上げは namespace 所有者と合意した上限の変更です。まず定常状態の予算と、選択したロールアウトが生み出す一時的な最大数の両方を計算します。たとえば `250m` CPU の 3 レプリカは定常状態で `750m` を使い、同サイズの 4 つ目で例の CPU request クォータに達します。追加サイドカーや既存ワーカーも同じ予算を消費します。アイドルノードがあるのにサージが拒否される場合は、namespace 全体の request 合計と admission イベントの値を変更依頼に含めます。

クォータに余裕があって Pod が Pending なら、各適用済み Pod の request と単一の適格ノードのリソースを比較します。別ノードプールに空き容量を足しても専用プールに固定された Pod には役立ちません。イベントの配置理由、Pod セレクター、ノード taint を併せて確認します。実行中コンテナがスロットリングを示す場合は、負荷下の処理進行度を測り CPU limit を個別に確認します。スループット低下という同じ症状でも対処と検証証拠はまったく異なります。

変更を適用したら、要求数の Pod が受理・スケジュール・Ready になるまで ReplicaSet を追跡します。次回のロールアウトで同じ余力を見込めるよう、namespace 予算と実稼働 request 値をセットで記録します。

:::exam-lens タスクが指定する層を検証する
namespace 予算とコンテナごとの値を別々に読みます。実際の Pod とコントローラーイベントを使って、拒否、Pending 配置、ランタイム強制を区別します。
:::
