---
id: cka-l-1.4b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.4]
lang: ja
title: "環境差分を管理する Kustomize オーバーレイ"
summary: "Helm チャートを使わずに、Kustomize の base と overlay で環境固有のマニフェストをレンダリングします。"
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/tasks/manage-kubernetes-objects/kustomization/
    title: "Declarative Management of Kubernetes Objects Using Kustomize (Kubernetes)"
    checked: 2026-12-23
    expect: ["Declarative Management of Kubernetes Objects Using Kustomize"]
  - url: https://kubernetes.io/docs/reference/kubectl/generated/kubectl_diff/
    title: "kubectl diff (Kubernetes)"
    checked: 2026-12-23
    expect: ["kubectl diff", "kustomize"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 変更チケット: 3 環境間の YAML コピーによるドリフトを解消する
あるアプリケーションチームは `dev`、`staging`、`production` ごとに生の Kubernetes YAML ディレクトリを分けて管理しています。`staging` でコンテナポート、liveness プローブ、securityContext を変更するたび、他 2 ディレクトリへ手作業でコピーしています。前四半期に 2 回、本番環境だけプローブパスの更新が漏れました。共通マニフェストを 1 つの Kustomize `base/` に統合し、環境差分(Namespace、レプリカ数、イメージタグ、リソース制限)だけを小さな overlay に保持してください。
:::

## Base は環境に依存しない共通定義を保持する

Kustomize は `kubectl` に標準内蔵されている(`-k` と `kubectl kustomize`)ため、CKA 試験環境や最小構成の踏み台ホストでも追加バイナリは不要です。`{{ .Values.replicas }}` のようなプレースホルダーを埋め込むテンプレートツールと異なり、Kustomize は**有効なプレーン Kubernetes マニフェスト**を扱います。すべての base ファイルは単独で検証、閲覧、適用できます。

標準的なディレクトリ構成では、共通リソースと環境固有の上書きを分離します。

```text
app/
├── base/
│   ├── kustomization.yaml
│   ├── deployment.yaml
│   ├── service.yaml
│   └── configmap.yaml
└── overlays/
    ├── staging/
    │   ├── kustomization.yaml
    │   └── patch-replicas.yaml
    └── production/
        ├── kustomization.yaml
        └── patch-replicas.yaml
```

`base/kustomization.yaml` の `resources:` に共通マニフェストを列挙します。base は厳密に環境中立に保ち、本番レプリカ数、ステージングのホスト名、顧客固有のシークレットをハードコードしないでください。アプリの動作を変えるプルリクエストは `base/` を 1 回修正するだけで、すべての overlay に自動反映されます。

## Overlay は Namespace、トランスフォーマー、パッチを重ねる

overlay ディレクトリは自身の `kustomization.yaml` を持ち、`resources:` で `../../base` を参照したうえで、その環境で異なる項目だけを宣言します。完全なパッチファイルを書かなくても、日常的な調整の大半は次のトランスフォーマーで処理できます。

- `namespace`: base から生成されたすべての Namespace スコープオブジェクトを対象 Namespace(例: `staging` や `production`)へ配置します。
- `namePrefix` と `nameSuffix`: リソース名の先頭または末尾に文字列を付与し、同一 Namespace への複数配置に便利です。
- `labels`(旧 `commonLabels`): リソース横断で一貫した環境ラベルを追加します。ただし既存 Deployment のセレクターラベル変更は不変制約により `kubectl apply` 時にエラーとなる場合があります。
- `images`: Deployment YAML を直接編集せず、コンテナイメージのリポジトリ名、タグ、ダイジェストを一元的に書き換えます。
- `replicas`: 指定した Deployment や StatefulSet の `spec.replicas` を上書きします。

リソース要求、環境変数、プローブ設定といった細かい変更には `patches:` を使います。Kustomize は **strategic merge patch**(対象の `apiVersion`、`kind`、`metadata.name` に一致する部分 YAML)と **JSON 6902 patch**(JSON Pointer パスに対する明示的な `op: replace`、`add`、`remove`)の両方をサポートします。

```yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
namespace: staging
resources:
  - ../../base
images:
  - name: registry.example.com/payments/api
    newTag: v2.4.1-rc2
replicas:
  - name: payments-api
    count: 2
patches:
  - path: patch-resources.yaml
```

`patch-resources.yaml` は最小限に保ち、base からの差分が一目で分かるようにしてください。差分が小さいとレビューが速くなり、本番到達前に意図しない変更を見つけやすくなります。

## Generator がコンテンツハッシュ付き ConfigMap と Secret を生成する

通常の `ConfigMap` におけるよくある運用課題は、データを直接書き換えてもボリュームや環境変数として参照している Pod が自動再起動しない点です。Kustomize は `configMapGenerator` と `secretGenerator` でこれを解決します。

`configMapGenerator` で ConfigMap を定義すると、Kustomize は内容から計算した短いハッシュを名前に付与し(例: `app-config-8k2m9f4t7b`)、Deployment や Pod 内の参照を自動更新します。Git 上の値が変わると、次の `kubectl apply -k` で新しいハッシュ付き ConfigMap が作られ Deployment の Pod テンプレートが変化するため、クリーンなローリングアップデートが自動で始まります。

:::warning ハードコードされた DNS やスクリプトへの namePrefix 影響に注意する
`namePrefix: staging-` を有効にすると Service 名が `payments-api` から `staging-payments-api` に変わります。Kustomize は認識できるマニフェスト内参照を更新しますが、外部 Ingress アノテーション、アプリ設定文字列、監視クエリ内の `payments-api` は書き換わりません。既存ワークロードへ導入する前にレンダリング出力を入念に確認してください。
:::

## 適用前にレンダリングと差分確認を行う

Kustomize でも Helm と同じ「レンダリング優先」の規律を守ります。レンダリング結果や稼働中クラスタとの差分を確認せず、本番 overlay に `kubectl apply -k` を実行しないでください。

```bash
kubectl kustomize overlays/staging/ | head -60
kubectl diff -k overlays/staging/
kubectl apply -k overlays/staging/
kubectl rollout status deployment/payments-api -n staging
```

`kubectl kustomize` は API サーバーに触れずローカルで完全なマニフェストを出力します。`kubectl diff -k` は対象クラスタでサーバー側ドライランを行い、変更される行の unified diff を表示します。base に存在しない Deployment 名をパッチが参照している場合、不完全なオブジェクトを静かに作らずレンダリング時点でエラーを出します。

| 比較項目 | Helm | Kustomize |
|---|---|---|
| 記述モデル | Go テンプレート + `values.yaml` | プレーン YAML base + overlay パッチ |
| `kubectl` 内蔵か | いいえ(別途 `helm` CLI) | はい(`kubectl apply -k`、`kubectl kustomize`) |
| クラスタ内リリース履歴 | あり(`helm rollback` を支える Secret) | なし(切り戻しは Git/CI 履歴に依存) |
| 主な強み | 複雑なサードパーティ製品や Operator の配布 | 自社管理マニフェストの環境差分管理と GitOps |

:::predict `configMapGenerator` で管理している ConfigMap のキーを 1 つ変更し、`kubectl apply -k overlays/staging/` を実行しました。`deployment.yaml` は未編集なのに Deployment のローリングアップデートが始まったのはなぜでしょうか。
Kustomize が更新後の ConfigMap 内容から新しいハッシュ付きリソース名を生成し、Deployment の Pod テンプレート内の参照を書き換えたためです。Pod テンプレートが変化したことで、Deployment コントローラーがローリングアップデートを自動開始します。
:::

## Helm と Kustomize を目的に応じて使い分ける

本番プラットフォームでは両方を使い分けるため、CKA の同じ出題目標に含まれています。パラメータ化されたチャートを提供しクラスタ内リリース管理や `helm rollback` の恩恵が大きいサードパーティ製コンポーネント(Ingress コントローラー、監視スタック、Operator など)には **Helm** が向きます。テンプレート言語を導入せず自社チームのマニフェストを環境ごとに調整する用途には **Kustomize** が適しています。

同じライブオブジェクトに対して手動の `kubectl edit`、Helm アップグレード、Kustomize 適用を混在させないでください。オブジェクトごとに単一の管理元を決めて、コントローラーやパイプライン同士の上書き競合を防ぎましょう。

## よくある overlay とパッチのエラー対処

`kubectl kustomize` が失敗した場合は、Kustomize が曖昧な指定を即座に拒否するため、エラーメッセージを行単位で読んでください。

- **パッチ対象に一致するリソースがない**: strategic merge patch の `apiVersion`、`kind`、`metadata.name` が、親 kustomization の `namePrefix` を含めて base オブジェクトと完全一致しているか確認します。
- **適用時の不変セレクターエラー**: `commonLabels` やセレクターラベル変更は既存 Deployment の `spec.selector.matchLabels` を更新し、Kubernetes が拒否します。稼働中ワークロードへメタデータラベルだけを追加する場合は `labels` と `includeSelectors: false` を使います。
- **base パスの不足**: `resources:` 内のパスは `kustomization.yaml` があるディレクトリ基準の相対パスです。`../../base` が有効な `kustomization.yaml` を含むことを確認してください。
- **ソース編集後に ConfigMap が古いまま**: `configMapGenerator` ではなく通常の `resources:` で参照した ConfigMap は、値変更時に Pod を自動再起動しません。ハッシュによる自動ローリングアップデートが必要なら `configMapGenerator` へ移行します。

CI で overlay を検証する際は、`kubectl kustomize <overlay>` の出力を `kubectl apply --dry-run=server -f -` へパイプするか、対象クラスタへ `kubectl diff -k <overlay>` を実行して、PR レビュー段階でスキーマエラーを検出してください。

:::exam-lens -k フラグと kustomization.yaml の項目を覚える
試験では `kubectl apply -k <dir>`、`kubectl delete -k <dir>`、`kubectl diff -k <dir>`、`kubectl kustomize <dir>` を覚えておきましょう。`resources`、`namespace`、`images`、`replicas`、`patches`、`configMapGenerator` を含んだ小さな `kustomization.yaml` を書けるようにし、適用前に `kubectl kustomize` で出力を確認して、最後に Pod の Ready 状態と配置 Namespace を検証してください。
:::
