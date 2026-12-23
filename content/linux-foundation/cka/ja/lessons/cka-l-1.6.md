---
id: cka-l-1.6
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.6]
lang: ja
title: "CustomResourceDefinition: API を拡張する"
summary: "CustomResourceDefinition でカスタムリソースを宣言し、スキーマ検証とバージョン管理を理解します。"
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/tasks/extend-kubernetes/custom-resources/custom-resource-definitions/
    title: "CustomResourceDefinitions (Kubernetes)"
    checked: 2026-12-23
    expect: ["CustomResourceDefinition"]
  - url: https://kubernetes.io/docs/concepts/extend-kubernetes/operator/
    title: "Operator pattern (Kubernetes)"
    checked: 2026-12-23
    expect: ["operator"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief プラットフォームチケット: 検証付き Application リソースタイプの定義
プラットフォームチームは、アプリチームが定型マニフェストを大量に管理する代わりに、`Application` という単一のカスタムオブジェクトでイメージ、レプリカ数、環境ティアを宣言できるようにしたいと考えています。コントローラーのロジックを書く前に、必須フィールドを検証し最小レプリカ数を強制し、標準の RBAC と ResourceQuota がきれいに適用される Namespace スコープの `CustomResourceDefinition` (CRD) を API サーバーへ登録する必要があります。
:::

## CRD は API サーバーに新しいリソースタイプを登録する

**CustomResourceDefinition** (`apiextensions.k8s.io/v1`) を使うと、`kube-apiserver` を再コンパイルまたは再起動せずに Kubernetes API を動的に拡張できます。CRD マニフェストを適用すると、API サーバーが新しい REST エンドポイントを公開し、提出されたインスタンスを検証して `etcd` に保存し、RBAC を適用し、`kubectl` から即座に操作できるようにします。

CRD が定義する 4 つの基本要素は次の通りです。

- `spec.group`: API グループ名(例: `platform.example.com`)。CRD の `metadata.name` は `<plural>.<group>` の正確な形式(例: `applications.platform.example.com`)にする**必要があります**。
- `spec.scope`: `Namespaced`(Namespace 内に作成され、Namespace RBAC とクォータが適用)または `Cluster`(StorageClass やクラスタポリシーのようにクラスタ全体で管理)のいずれかです。
- `spec.names`: `kind`(CamelCase 単数形、例: `Application`)、`plural`(API URL で使う小文字複数形、例: `applications`)、任意の `singular`、および CLI 短縮用の `shortNames`(例: `["myapp"]`)を含みます。
- `spec.versions`: このリソースがサポートする API バージョン一覧(`v1alpha1`、`v1beta1`、`v1` など)です。

最も重要な区別を覚えておいてください。**CRD を登録すると作られるのはストレージと API エンドポイントであり、実行時の振る舞いではありません。** 監視するコントローラーや Operator を導入する前に `Application` カスタムリソースを作成しても、Kubernetes は YAML を etcd に保存するだけで何も起きません。カスタムリソースを実際の Pod、Service、ConfigMap に変換するのはコントローラーの役割です。

## 構造化スキーマが適用時にカスタムリソースを検証する

`apiextensions.k8s.io/v1` では、すべての `served` バージョンで構造化された **OpenAPIV3 スキーマ**(`schema.openAPIV3Schema`)を定義する**必要があります**。構造化スキーマにより、コントローラーが読み込む前の API 境界で不正な型や欠損フィールドを拒否できます。

```yaml
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: applications.platform.example.com
spec:
  group: platform.example.com
  scope: Namespaced
  names:
    kind: Application
    plural: applications
    singular: application
    shortNames:
      - myapp
  versions:
    - name: v1beta1
      served: true
      storage: true
      schema:
        openAPIV3Schema:
          type: object
          required: ["spec"]
          properties:
            spec:
              type: object
              required: ["image", "replicas"]
              properties:
                image:
                  type: string
                replicas:
                  type: integer
                  minimum: 1
                  maximum: 20
                tier:
                  type: string
                  enum: ["dev", "staging", "prod"]
      additionalPrinterColumns:
        - name: Image
          type: string
          jsonPath: .spec.image
        - name: Replicas
          type: integer
          jsonPath: .spec.replicas
```

`additionalPrinterColumns` を追加しておくと、`kubectl get applications` の概要テーブルに `NAME` と `AGE` だけでなくイメージやレプリカ数も直接表示され、日常運用が快適になります。

| CRD フィールド | 用途 | よくある誤り |
|---|---|---|
| `metadata.name` | CRD の一意識別子 | `<spec.names.plural>.<spec.group>` と完全一致が必須 |
| `spec.scope` | `Namespaced` または `Cluster` | チーム所有リソースに `Cluster` を選ぶと分離が崩れる |
| `versions[].served` | HTTP 経由での有効/無効 | `served: false` にするとそのバージョンを読めない |
| `versions[].storage` | `etcd` に保存するバージョン | リスト内で `storage: true` は**ちょうど 1 つ**のみ |
| `openAPIV3Schema` | API サーバー入力検証 | `required` や `minimum` 漏れで不正データが入る |

## 複数バージョンの安全な管理

プラットフォーム API は時間とともに進化します。既存チームが停止なしで移行できるよう、CRD で `v1beta1` と新しい `v1` を同時に提供できます。`spec.versions` 内では複数のエントリに `served: true` を設定できますが、`storage: true` にできるのは**常に 1 つだけ**です。

Kubernetes は `storage: true` が付いたバージョンでカスタムリソースを etcd に保存します。クライアントが別の `served` バージョンを要求すると、API サーバーが動的に変換します(スキーマ互換時は既定の `None` 変換、構造が変わる場合は変換 webhook)。古いバージョンを CRD から削除する前には、保存済みオブジェクトを新バージョンへ移行し `status.storedVersions` を安全に更新してください。

## カスタムリソースインスタンスの作成と確認

CRD を適用して条件に `Established=True` が表示されたら、Kubernetes が新しい kind を公開していることを確認し、インスタンスを作成します。

```bash
kubectl apply -f application-crd.yaml
kubectl get crd applications.platform.example.com
kubectl api-resources | grep -i platform.example.com
kubectl apply -f sample-app.yaml
kubectl get myapp -n payments
```

`replicas: 0` や `tier: "sandbox"` のマニフェストを適用すると、API サーバーは違反したスキーマルールを示す明確なエラーで即座に拒否します。

:::warning CRD を削除すると全カスタムリソースインスタンスも削除される
`kubectl delete crd applications.platform.example.com` を実行すると、API 定義だけでなく**全 Namespace のすべての `Application` オブジェクトが自動的にガベージコレクションされます**。本番では削除前に既存マニフェストをエクスポートし、依存する Operator やアプリが存在しないことを確認してください。
:::

:::predict ある CRD に `v1beta1` (`served: true`, `storage: true`) と `v1` (`served: true`, `storage: true`) の 2 バージョンを定義して `kubectl apply` を実行するとどうなりますか。
API サーバーに拒否されます。etcd の保存形式を一意に保つため、各 `CustomResourceDefinition` で `storage: true` を指定できるのは**ちょうど 1 つのバージョンだけ**です。
:::

## スコープ、RBAC、および試験での探索コマンド

新しくインストールした CRD に対し、一般ユーザーへの RBAC 権限が自動付与されることはありません。管理者は新しい `apiGroups`(例: `platform.example.com`)と `resources`(複数形の `applications`)を指定した Role/ClusterRole を作成するか、集約ラベルを使って `view` に読み取り権限を組み込みます。

カスタムリソースも標準のラベル、アノテーション、`ownerReferences`、`finalizers` を持ち、`-l` セレクターや `-o jsonpath` で扱えます。インスタンスマニフェストの `apiVersion` は `spec.group` とバージョン名(`platform.example.com/v1beta1`)の組み合わせで、`kind` は `spec.names.kind`(`Application`)に一致させます。また本番 CRD の多くは `subresources.status: {}` を有効にして、コントローラーの `.status` 更新がユーザーの `.spec` を上書きしないよう分離しています。

不慣れなクラスタを調査する際は、名前やバージョンを推測せず次の探索コマンドを使ってください。

- `kubectl get crds` でクラスタに登録済みの全 CustomResourceDefinition を一覧表示します。
- `kubectl api-resources --api-group=<group>` で正確な複数形、shortNames、API バージョン、Namespaced かどうかを確認します。
- `kubectl explain <resource>.spec --recursive` で稼働中の API サーバーから OpenAPIV3 スキーマを直接表示します。
- `kubectl get <plural> -A` でどの Namespace に属するか不明なインスタンスを横断検索します。

新規適用した CRD は API サーバーが新しい REST エンドポイントを公開し終えるまでわずかな時間がかかるため、`kubectl describe crd <name>` で `Established=True` を確認してからインスタンス作成を実行してください。`NamesAccepted=False` の場合は、同一 API グループや `shortNames` での名前衝突メッセージを確認します。

監査時には `kubectl get crd <name> -o yaml` 内の `status.storedVersions` も確認してください。`storage: true` を新バージョンへ切り替えた後も古いバージョンが残っている場合、etcd 上の既存カスタムリソースがまだ新バージョンで書き直されていません。

:::exam-lens kubectl explain を活用し CRD スコープを確認する
CKA 試験では、既存 CRD の確認、バージョンやスキーマ項目の抽出、全 Namespace のカスタムリソース一覧、あるいは小さな `CustomResourceDefinition` マニフェストの作成が出題されます。`kubectl get crds`、`kubectl api-resources`、`kubectl explain` を活用し、正確なフィールド名、複数形規約、`Namespaced` と `Cluster` のスコープを確認してください。
:::
