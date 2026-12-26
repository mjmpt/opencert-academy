---
id: ckad-l-4.1
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-4.1
lang: ja
title: コントローラーとともにカスタムリソースを安全に使用する
summary: 観測可能な Kubernetes の状態に基づく、再現可能な手順に従います。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/extend-kubernetes/api-extension/custom-resources/
  title: Custom Resources (Kubernetes)
  checked: 2026-12-12
  expect:
  - resource types added to Kubernetes through API extensions
- url: https://kubernetes.io/docs/concepts/extend-kubernetes/api-extension/
  title: API extensions (Kubernetes)
  checked: 2026-12-12
  expect:
  - The CustomResourceDefinition (CRD) mechanism allows you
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
あるメディア企業が、テストクラスターに承認済みの証明書オペレーターをインストールします。このオペレーターは、カスタムリソース `CertificateRequest` を追加します。開発者がリソースを1つ作成しますが、待機状態のままで Secret は作成されません。変更チケットには、アプリケーションチームが CRD を手動で作成するよう記載されています。プラットフォームエンジニアは、API の型が存在するか、コントローラーがインストールされているか、そしてオペレーターがどの namespace とフィールドを想定しているかを確認する必要があります。
:::

## 知っておくべきこと

### Kubernetes API は拡張できる

Kubernetes は、Pod、Service、Deployment などの組み込みリソース型を API 経由で公開します。CustomResourceDefinition (CRD) は、API サーバーに追加のリソース型を登録します。登録が完了すると、認可の範囲内で、クライアントは `get`、`describe`、`create`、`delete` などの使い慣れた操作をその型に対して実行できます。カスタムリソースは、登録された型のインスタンスです。CRD のスキーマに沿ったデータを含み、Kubernetes API を通じて保存されます。

CRD は、その型のグループ、名前、スコープ、バージョン、スキーマを定義します。グループ名と複数形のリソース名は、API パスの一部になります。namespaced リソースは namespace に属しますが、cluster-scoped リソースは namespace に属しません。スキーマはフィールドを検証し、バージョンを記述できます。コントローラーが動作する前に、スキーマに違反するオブジェクトを API サーバーが拒否する場合があります。そのため、マニフェストが拒否された場合は、まずスキーマを確認すると実務的です。

### CRD は動作を実装しない

CRD が提供するのは API の形式です。動作を提供するのはコントローラーです。オペレーターは通常、1つ以上のカスタムリソース型と、それらのオブジェクトを監視して関連リソースを調整するコントローラーを組み合わせます。証明書リクエストのオブジェクト自体が証明書を発行するわけではありません。オペレーターが稼働し、必要な権限を持ち、バックエンドの発行元に接続またはそれを利用する設定になっている必要があります。

コントローラーは調整ループを使用します。API 上の望ましい状態と観測された状態を比較し、その差を縮めるための処理を実行します。status フィールドやイベントは進行状況やエラーを示しますが、具体的なフィールドは各 API によって異なります。カスタムオブジェクトが存在していても、コントローラーにとって無効な内容である場合や、参照先の発行元が存在しない場合、ポリシーによって阻止される場合があります。見慣れたフィールド名に共通の意味があると決めつけず、インストール済みの CRD とオペレーターの公式ドキュメントを確認してください。

### オブジェクトを作成する前に型を調べる

`kubectl api-resources` は、リソース名、API グループ、スコープ、対応する動詞を一覧表示します。`kubectl get crd` は、インストール済みの定義を一覧表示します。API スキーマでフィールドが公開されている場合は、`kubectl explain` でフィールドを表示できます。これらのコマンドが答える問いはそれぞれ異なります。CRD がインストール済みでも、まだ確立されていない場合があります。リソースを検出できても、現在の ID ではアクセスできない場合があります。また、フィールドが API に受け入れられても、その意味はオペレーター固有の場合があります。

まず API の検出情報を確認し、次に CRD を調べ、その後、既存の例またはオペレーターの公式ドキュメントを確認します。カスタムリソースに `kubectl describe` を実行して、status とイベントを確認してください。オブジェクトが受け入れられても進行しない場合は、コントローラーの Deployment とログを確認します。タスクで必要な型が見つからないからといって、本番クラスターにオペレーターをインストールしないでください。CRD とコントローラーは、共有 API の範囲とクラスターの権限に影響します。

### バージョンとライフサイクルには注意が必要

CRD は、1つまたは複数の API バージョンを提供できます。`served` と `storage` の設定によって、API がどのバージョンを提供し、どのバージョンで保存するかが決まります。バージョン間でスキーマが異なる場合は、変換が必要になることがあります。CRD を削除すると API 型も削除され、その API 経由でカスタムオブジェクトにアクセスできなくなる場合があります。CRD のアップグレードや削除は、無害なマニフェスト整理ではなく、ライフサイクルの変更として扱ってください。

オペレーターのスコープと権限も重要です。namespace を1つだけ監視するコントローラーもあれば、クラスター全体を監視するコントローラーもあります。インストール用マニフェストによって、クラスター ロール、Webhook、追加の CRD が作成される場合があります。適用する前に、公式のインストール元と実際に作成されるリソースを確認してください。制限時間のあるタスクで通常求められるのは、未確認のコントローラーを導入することではなく、すでにインストールされている拡張機能を正しく使うことです。

## 実際の動作

チームは `media-test` に namespaced な `CertificateRequest` があることを想定しています。複数形やグループを決めつけずに API を調べます。

```sh
kubectl get crd
kubectl api-resources --api-group=certificates.example.io
kubectl get crd certificaterequests.certificates.example.io -o yaml
kubectl explain certificaterequest --api-version=certificates.example.io/v1
```

上記のサンプルグループは説明用です。実際のクラスターでは、検出したグループとリソース名に置き換えてください。CRD からスコープと提供バージョンを確認します。次に namespace とコントローラーを調べます。

```sh
kubectl get certificaterequests -A
kubectl -n media-test describe certificaterequest checkout-tls
kubectl -n operator-system get deploy,pods
kubectl -n operator-system logs deploy/certificate-controller --tail=80
```

オブジェクトに、参照先の発行元が見つからないと表示されたとします。API サーバーはスキーマに基づいて受け入れているため、これは CRD 登録の失敗ではありません。発行元リソースのスコープと正確な名前を確認し、オペレーターのドキュメントに従って参照先を修正します。必須フィールドを確認してから、小さなマニフェストを適用します。

```yaml
apiVersion: certificates.example.io/v1
kind: CertificateRequest
metadata:
  name: checkout-tls
  namespace: media-test
spec:
  issuerRef:
    name: internal-test
    kind: Issuer
  dnsNames:
    - checkout.test.example
```

この例は手順を示すものであり、すべての環境に共通する `CertificateRequest` スキーマではありません。グループ、kind、フィールドは、インストールされている拡張機能によって異なります。適用後は、`status`、イベント、想定される出力リソースを調べてください。コントローラーが動作しない場合は、カスタムオブジェクトを何度も作り直すのではなく、コントローラーの健全性と監視対象のスコープを確認します。

| コンポーネント | 責任 | 診断のための問い |
|---|---|---|
| CRD | 型とスキーマを登録する | API の検出情報に、この型とバージョンが表示されていますか？ |
| カスタムリソース | 望ましい設定を1つ保存する | このオブジェクトは有効で、適切なスコープにありますか？ |
| コントローラーまたはオペレーター | 望ましい状態を調整する | 正常なコントローラーがこのオブジェクトを監視していますか？ |
| 生成されるリソース | 調整によって作成される出力 | コントローラーは想定されるオブジェクトを作成または更新しましたか？ |

Custom Resource は、独自のライフサイクルを持つ API contract として扱います。サンプル manifest を適用する前に、インストール済み CRD で提供される version、scope、schema を確認します。resource は namespace 単位または cluster 単位の場合があり、オブジェクト名だけでは scope を判断できません。Operator がインストールされ、正常に動作していることを確認します。Custom Resource 作成後は status conditions と events を読みます。CRD は API server が型を認識できるようにします。オブジェクトを監視して reconciliation を行うのは controller です。controller がない、または停止している場合、API がオブジェクトを受け付けても実際の処理は起きないことがあります。アップグレードでは Operator の互換性と変換動作に関する文書を確認します。

:::warning よくある落とし穴
- **CRD がコントローラーだと思い込む。** API 型が存在しても、その動作を実装するプロセスがない場合があります。
- **API グループや複数形を推測する。** 先にリソースを検出し、CRD を調べてください。
- **すべてのカスタムリソースが namespaced だと考える。** namespace を選ぶ前に CRD のスコープを確認してください。
- **別のオペレーターバージョンの例をそのまま使う。** インストール済みの提供バージョンとスキーマを確認してください。
- **オブジェクト1つを削除するために CRD を削除する。** その型のすべてのカスタムオブジェクトに影響する可能性があります。
- **調整が阻止されているのに、受け入れ済みのオブジェクトを作り直す。** status、イベント、コントローラーの健全性、参照先のオブジェクトを確認してください。
:::

:::exam-lens 試験のポイント
- CRD、カスタムリソース、それに作用するコントローラーの違いを説明する。
- kubectl を使ってリソースのグループ、複数形、スコープ、バージョンを調べる。
- 受け入れられたオブジェクトが調整されないままになる理由を説明する。
- 拡張機能のインストールを変更する前に、status とコントローラーの健全性を調べる。
:::

:::predict namespaced な report カスタムリソースは受け付けられていますが、status が更新されません。コントローラーログには、そのリソース種別への更新が forbidden と記録されています。管理者は次に何を調べますか？
コントローラーの ServiceAccount に対する Role または ClusterRole のバインディングで、report リソースへの個別の update 権限を確認します。可能な場合は対象 namespace に範囲を限定します。
:::

```oca-lab
{
  "id": "ckad-41-report-controller-triage",
  "type": "branch",
  "title": "停止した report リソースを追跡する",
  "start": "accepted",
  "nodes": {
    "accepted": {"prompt": "report カスタムリソースは存在しますが、status が変化していません。コントローラーは稼働中です。変更を提案する前に、どの証拠を集めますか？", "choices": [
      {"label": "保存されたオブジェクト、イベント、コントローラーログを同じオブジェクトと時刻で照合する", "verdict": "best", "outcome": "検証、調整、後続処理の障害を区別できます。", "explain": "受け付けられたことだけでは調整の成功を証明できません。オブジェクトの状態、イベント、コントローラー出力を照合すると、どの段階で停止したかを特定できます。", "next": "forbidden"},
      {"label": "カスタムリソースをすぐに削除して作り直す", "verdict": "avoid", "outcome": "障害が再発し、有用な証拠を失うおそれがあります。", "explain": "作り直しても、調整の遅延や拒否の原因は診断できません。まず現在の証拠を取得します。"}
    ]},
    "forbidden": {"prompt": "コントローラーログに report 種別への status 更新が forbidden と記録されています。適切な次の確認はどれですか？", "choices": [
      {"label": "調整を続行できるよう、コントローラーに cluster-admin を付与する", "verdict": "avoid", "outcome": "無関係な権限まで付与され、具体的に不足する権限が分かりにくくなります。", "explain": "1つの操作が拒否されたからといって、広範なアクセス権は正当化されません。ServiceAccount、動詞、リソース、範囲を確認します。"},
      {"label": "ServiceAccount のバインディングで、範囲を限定した status 更新権限を確認し、限定的でレビュー済みの修正を提案する", "verdict": "best", "outcome": "明示された認可エラーに対し、最小限の範囲で証拠を確認します。", "explain": "バインディングとリソースの範囲を確認し、承認された修正後に同じオブジェクトの調整が進むかを観察します。"}
    ]}
  }
}
```

## まとめ

- CRD は API の検出情報を拡張し、型のスキーマを定義します。
- カスタムリソースは、その型のインスタンスです。
- コントローラーは調整動作を提供し、オペレーターとしてパッケージ化される場合があります。
- 検出、スキーマ検証、認可、調整はそれぞれ別の段階です。
- 拡張機能のインストールと CRD の削除は、クラスターのライフサイクル変更として扱ってください。
