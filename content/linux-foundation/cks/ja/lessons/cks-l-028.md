---
id: cks-l-028
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-4.1
lang: ja
title: ワークロードテンプレートで Restricted Pod の要件を満たす
summary: Restricted ポリシーを満たす Pod レベルのセキュリティ設定を適用し、コンテナテンプレートのアドミッション失敗を診断します。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/pod-security-standards/
  title: Pod Security Standards (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Containers must be required to run as non-root users
  - Privilege escalation
  - Capabilities
- url: https://kubernetes.io/docs/tasks/configure-pod-container/security-context/
  title: Container security context
  checked: '2026-12-13'
  expect:
  - runAsUser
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
あるソフトウェア企業は、payments 名前空間で Restricted の警告を有効にしています。次のリリースには、依然として root で実行される init コンテナが含まれています。一方、アプリケーションコンテナは古い起動スクリプトのために Linux capability を要求しています。デプロイチームは、サービスの動作を維持しながら Pod テンプレートを更新し、すべてのコンテナに対してどのフィールドが検査されるかを理解する必要があります。
:::

:::predict 承認済みのPodテンプレート検査後、特定ノードでのみkubeletの認証情報アクセス失敗が発生し、他ノードは正常です。どの調査が変更範囲を最も適切に絞りますか？
該当ノードのkubelet設定、認証情報ファイルの権限、関連ログを正常ノードと比較します。障害がノード固有なので、全クラスターの認可を広げず、ノード上の差分を先に確認します。
:::

## 知っておくべきこと

### 要件は Pod 全体に適用される

Restricted ポリシーには Baseline のすべてのチェックが含まれ、さらに強化制御が加わります。ポリシーは Pod 仕様を検査し、該当する制御については通常のコンテナ、init コンテナ、ephemeral コンテナが対象となります。1 つのコンテナが要件に適合しないだけで、Pod は検証に失敗することがあります。メインのアプリケーションコンテナだけを確認してはいけません。サイドカーと初期化処理も同じセキュリティ境界の一部です。

標準では、すべてのコンテナが意図した設定を継承できるよう、一部のフィールドを Pod レベルで指定できます。コンテナレベルの設定で明確な選択を示すこともできます。Pod レベルの値を設定した場合は、コンテナに矛盾する値を指定しないでください。テンプレートでポリシーを明確にすると、レビューが容易になり、ワークロード間の設定のずれも抑えられます。

### 非 root での実行と権限昇格

Restricted は、コンテナが非 root で実行されることを要求します。`runAsNonRoot: true` は、実行環境がコンテナを UID 0 として起動してはならないことを示します。イメージで非 root ユーザーを宣言するのは有用ですが、ポリシーに適合する Pod では意図する制約を明示する必要があります。イメージが数値ユーザーを使う場合は、設定した ID がイメージとそのファイル権限に対して有効であることを確認してください。

Restricted は、Linux コンテナに対して `allowPrivilegeEscalation: false` も要求します。これにより、set-user-ID や set-group-ID ファイルなどの仕組みを通じて、プロセスが親プロセスより高い権限を得ることを制限します。すべてのプロセスが無害になるという意味でも、コンテナがマウントされたデータにアクセスできなくなるという意味でもありません。非 root ID、最小権限、慎重に選択したマウントと組み合わせてください。

### Seccomp と Linux capability

Restricted は seccomp プロファイルを明示することを要求します。許可されるタイプは `RuntimeDefault` と `Localhost` です。ランタイムのデフォルトは、コンテナランタイムの既定プロファイルを適用します。Localhost プロファイルは、ノードにインストールされたプロファイルを指定します。Localhost は、ノードのプロビジョニングでそのプロファイルが確実に配布される場合にのみ選択してください。プロファイルが指定されていない場合や `Unconfined` の場合は、Restricted の要件を満たしません。

コンテナでは `ALL` capability を削除する必要があります。Restricted では、`NET_BIND_SERVICE` のみ追加し直すことが許可されます。Linux capability は、選択された特権操作をより細かな単位に分けますが、capability を追加するたびにプロセスが実行できる操作が増えます。アプリケーションが別の capability を要求する場合は、ポート、ファイル所有権、または設計を変更して対応できないか調べてください。操作内容を理解せずに、起動エラーを消すためだけに capability を追加してはいけません。

### その他の重要なチェック

Restricted は、ホスト名前空間の共有、hostPath ボリューム、ホストポート、ボリュームタイプを制限します。許可されるボリュームタイプには、ConfigMap、CSI、DownwardAPI、emptyDir、ephemeral、persistentVolumeClaim、projected など、一般的なものが含まれます。セキュリティコンテキストが適切でも、未対応のボリュームタイプを使用する Pod は失敗することがあります。このプロファイルでは、proc のマウント動作やボリュームグループの扱いといったフィールドも対象です。記憶している一覧が完全だと思い込まず、現在のバージョンに対応した要件を確認してください。

ポリシーによる強制とランタイムの動作は別のものです。アドミッションを通過した Pod でも、非 root UID ではイメージがデータディレクトリに書き込めず、その後に失敗することがあります。代表的な環境で、ファイルシステムの所有権とアプリケーションの起動を検証してください。反対に、より広い権限を与えてアプリケーションを動作させると、制御の効果が損なわれることがあります。選択した ID に対応できるよう、イメージまたはマウント先を調整することを優先してください。

## 実際の動作

payments チームは、init コンテナ、アプリケーションコンテナ、サイドカーを確認します。特権アクセスを必要としていた不要な起動処理を削除し、安定した非 root ID で実行されるようイメージを更新して、共通の Pod 既定値を指定します。簡略化したテンプレートは次のとおりです。

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: payments-check
spec:
  securityContext:
    runAsNonRoot: true
    seccompProfile:
      type: RuntimeDefault
  containers:
  - name: app
    image: registry.example.invalid/payments/app:4.2
    securityContext:
      allowPrivilegeEscalation: false
      capabilities:
        drop:
        - ALL
      runAsUser: 10001
  initContainers:
  - name: prepare
    image: registry.example.invalid/payments/prepare:4.2
    securityContext:
      allowPrivilegeEscalation: false
      capabilities:
        drop:
        - ALL
      runAsUser: 10001
```

この例では、非 root の Pod 既定値と、各コンテナの非 root 数値ユーザーを宣言しています。両方のコンテナで権限昇格を無効にし、すべての capability を削除しています。Pod レベルの seccomp 設定は、上書きしないコンテナにプロファイルを適用します。チームは引き続き、各イメージが UID 10001 に実際に対応していること、および別の書き込み可能なディレクトリを必要とする init 処理がないことを確認する必要があります。

強制を有効にする前に、Restricted の警告ラベルと監査ラベルが設定された名前空間でテンプレートを適用します。警告出力とサーバーイベントを確認し、ワークロードの readiness とファイル書き込みをテストします。Pod が拒否された場合は、アドミッションメッセージを読み、示されたフィールドを該当するプロファイルと照合してください。Pod が許可されたもののクラッシュする場合は、コンテナログとファイルシステムの権限を確認します。これらは異なる種類の失敗であり、必要な修正も異なります。

制御されたリリースを使って、Deployment のロールアウトを確認します。新しい ReplicaSet に ready 状態の Pod があることを検証し、サービスの健全性を確認して、ロールバック用に以前の正常なイメージを保持します。名前空間の準備ができたら、ポリシーを選択した Restricted バージョンで enforce に変更します。デバッグ用の ephemeral コンテナも Pod のコンテナであり、同じ要件の対象になる場合があるため、そのワークフローもテストしてください。

## 比較

| 制御 | Restricted の要件 | 運用上の確認 |
|---|---|---|
| ユーザー ID | 非 root での実行を必須にする | イメージとボリュームの権限が UID に対応していることを確認する |
| 権限昇格 | `allowPrivilegeEscalation` を false に設定する | set-user-ID の動作への依存をなくす |
| Seccomp | `RuntimeDefault` または `Localhost` を設定する | 名前付き Localhost プロファイルが対象となるすべてのノードに存在することを確認する |
| Capability | `ALL` を削除し、必要な場合のみ `NET_BIND_SERVICE` を追加する | アプリケーションを変更する前に、具体的な操作を特定する |
| ボリューム | ポリシーで許可されたタイプを使用する | コンテナ設定だけでなく Pod ボリュームも確認する |

:::warning よくある落とし穴
- **メインコンテナだけを強化する。** init コンテナ、サイドカー、ephemeral コンテナも確認してください。
- **書き込みをテストせずに非 root を設定する。** イメージの所有権とマウントされたディレクトリの権限を検証してください。
- **seccomp を未設定のままにする。** Restricted では、Pod またはコンテナのスコープで許可されたプロファイルを明示する必要があります。
- **1 つのコンテナだけで capability を削除する。** すべてのコンテナを確認し、具体的な理由がある許可済み capability だけを残してください。
- **アドミッションの成功とアプリケーションの健全性を混同する。** ポリシーチェック後に readiness とサービスの動作を検証してください。
- **ノード間の一貫性を確認せずに Localhost プロファイルを使う。** まずノード管理を通じてプロファイルを配布し、検証してください。
:::

:::exam-lens 試験のポイント
- Restricted の要件をユーザー ID、権限昇格、seccomp、capability、ボリュームに対応付ける。
- 含まれるコンテナのいずれかが要件に違反した場合に Pod が失敗する理由を特定する。
- アドミッションによる拒否と、ランタイムの起動または権限に関する問題を区別する。
- 広範なアクセス権を与えるのではなく、最小権限を保ちながら安全に修正する方法を選ぶ。
:::

## まとめ

- Restricted は、コンテナとボリュームを含む Pod 全体をチェックします。
- 非 root での実行を設定し、権限昇格を無効にし、seccomp を構成して、不要な capability を削除します。
- 強制を有効にする前に、イメージとボリュームの権限を確認します。
- ポリシー違反にはアドミッションメッセージを、アプリケーションの失敗にはランタイムの証拠を使用します。
- ポリシーのロールアウト中に、健全性とロールバックの準備状況を確認します。
