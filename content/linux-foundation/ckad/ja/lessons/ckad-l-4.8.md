---
id: ckad-l-4.8
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-4.8
lang: ja
title: セキュリティコンテキストでコンテナを制限する
summary: セキュリティコンテキストでコンテナを制限します。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/configure-pod-container/security-context/
  title: Configure a Security Context for a Pod or Container (Kubernetes)
  checked: '2026-12-12'
  expect:
  - allowPrivilegeEscalation
  - capabilities
  - readOnlyRootFilesystem
- url: https://kubernetes.io/docs/concepts/security/pod-security-standards/
  title: Pod Security Standards (Kubernetes)
  checked: '2026-12-12'
  expect:
  - The Pod Security Standards define three different policies
  - Restricted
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
保守中にカタログワーカーを非 root の UID に切り替えると、一時ファイルを作成できなくなりました。ヘルスチェックには応答します。イメージは `/var/cache/catalog` にキャッシュを書き込みます。ID の制限を保ったまま必要なパスだけを復旧してください。
:::

## 適切なレベルで制御を設定する

セキュリティコンテキストは、Pod の仕様に Linux プロセスとコンテナの制限を設定します。Pod に設定して、そのコンテナに既定値を適用する制御もあります。プロセスごとに異なる設定が必要な場合は、個々のコンテナに設定します。試験では、アプリケーションの動作を維持しながらマニフェストを修正する課題がよく出ます。そのため、まず制限が必要なプロセスと、引き続き書き込みが必要なパスを特定します。

Pod レベルのフィールドには `runAsUser`、`runAsGroup`、`runAsNonRoot`、`fsGroup`、`seccompProfile` があります。コンテナレベルのフィールドには `allowPrivilegeEscalation`、`readOnlyRootFilesystem`、`privileged`、`capabilities` があります。コンテナレベルの設定は、該当する Pod の既定値を上書きできます。スコープを理解せずに、すべてのフィールドを両方の場所にコピーしないでください。既定値やアドミッションによる変更が最終オブジェクトに影響する可能性がある場合は、アドミッション後の Pod を確認します。

`runAsUser` はプロセスに数値 UID を割り当てます。`runAsGroup` はプライマリグループを設定します。`runAsNonRoot: true` は、有効な ID が root の場合にコンテナの起動を防ぐ安全確認です。それ自体で特定の UID を選択するものではありません。マニフェストで UID を明示的に指定するか、イメージのメタデータに依存できますが、その ID で必要なファイルを読み書きできる必要があります。`fsGroup` は、対応するマウント済みボリュームのグループアクセスに影響することがあります。イメージ内のすべての権限を再帰的に修正するものではなく、ボリュームの動作はボリュームの種類とドライバーによって異なります。

## プロセスを壊さずに権限を減らす

Linux の capabilities は、特定の特権操作を名前付きの権限に分割します。ある操作に失敗したからといって、コンテナに広範な root 権限が必要とは限りません。`capabilities.drop: ["ALL"]` は capabilities を削除し、限定的な `add` リストで既知の操作に必要な capability を戻せます。多くのアプリケーションでは capability は不要です。たとえば、ランタイムやアプリケーションの設定によっては、1024 未満のポートへのバインドに `NET_BIND_SERVICE` が必要な場合があります。インターフェースやルートの変更は別の操作であり、他の capabilities が必要になることがあります。包括的なセットを追加するのではなく、必要なものを正確にテストします。

`allowPrivilegeEscalation: false` は、set-user-ID 実行ファイルなどの仕組みを通じてプロセスが権限を昇格するのを防ぎます。Kubernetes はこの制御を Linux の `no_new_privs` と関連付けて扱います。不要な capabilities の削除、非 root ID の選択、ファイルシステムへの書き込み防止の代わりにはなりません。`privileged: true` ははるかに広範な設定であり、原因が説明できないエラーを消すために使うべきではありません。

読み取り専用の root ファイルシステムを設定すると、コンテナのイメージファイルシステムが読み取り専用になります。すべてのマウントが読み取り専用になるわけではありません。プログラムがキャッシュファイルや一時変換出力を書き込む場合は、必要なディレクトリに明示的な書き込み可能ボリュームをマウントします。書き込み可能な領域は小さく保ち、Pod の設計で明確にします。一時的なスクラッチデータには書き込み可能な `emptyDir` が適しています。Pod を削除すると、そのデータも消えます。永続的な結果は、誤って書き込み可能になったレイヤーではなく、適切に管理された永続ボリュームに保存します。

seccomp プロファイルはシステムコールを制限します。`RuntimeDefault` はコンテナランタイムの既定プロファイルを選択します。対応している場合は有用な基本設定ですが、あらゆるアプリケーションとの互換性を保証するものではありません。必要な呼び出しをブロックするプロファイルは、原因の分かりにくい起動時または実行時エラーを引き起こすことがあります。拒否された操作を調査し、ワークロードでプロファイルをテストします。seccomp はファイル権限を設定せず、API アクセスを許可せず、ネットワークポリシーも制御しません。

## Pod Security Admission

Pod Security Standards は Privileged、Baseline、Restricted の各プロファイルを定義します。Pod Security Admission は、名前空間に対して選択したプロファイルを強制、監査、または警告できます。ポリシーの想定を固定するために、バージョンラベルを使うこともよくあります。Restricted は、権限、ID、capabilities、seccomp、その他のフィールドに関する制御を含む一連の要件を課します。`runAsNonRoot` などのチェックを1つ通過しても、Pod 全体が Restricted を満たすとは限りません。

アドミッションによる拒否は、ワークロードの起動前に発生します。メッセージを読み、該当するフィールドまたはポリシー要件を特定します。安全な修正としては、seccomp プロファイルの明示、capabilities の削除、非 root UID の設定、禁止されている設定の削除などが考えられます。Pod を1つ受け入れさせるためだけに、名前空間の適用レベルを弱めないでください。アドミッションに受け入れられても、アプリケーションが正しく動作することや、すべての書き込み可能なマウントが安全であることは証明されません。確認できるのは、オブジェクトが設定済みのアドミッションチェックを通過したことだけです。

## 実例: メディア変換 Deployment

メディアプロセッサは `/work` の下にだけ一時出力を書き込み、特別な capability を必要とせず、UID 10001、グループ 10001 で実行できます。この Deployment は、イメージの root ファイルシステムを読み取り専用にし、一時的な作業ディレクトリを用意します。ランタイムの既定 seccomp プロファイルと権限昇格の無効化によって、プロセスの動作をさらに制限します。

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: media-converter
  namespace: media
spec:
  replicas: 2
  selector:
    matchLabels:
      app: media-converter
  template:
    metadata:
      labels:
        app: media-converter
    spec:
      securityContext:
        runAsNonRoot: true
        runAsUser: 10001
        runAsGroup: 10001
        seccompProfile:
          type: RuntimeDefault
      containers:
      - name: converter
        image: registry.example.invalid/media/converter:v3
        securityContext:
          allowPrivilegeEscalation: false
          readOnlyRootFilesystem: true
          capabilities:
            drop: ["ALL"]
        volumeMounts:
        - name: work
          mountPath: /work
      volumes:
      - name: work
        emptyDir: {}
```

このレジストリ参照は説明用です。実際に承認されたイメージに置き換えてください。ロールアウト前に、イメージが UID 10001 で起動することと、必要な書き込み可能パスが `/work` だけであることを確認します。`/root/.cache` の下にキャッシュを作成しようとして起動に失敗する場合は、root ファイルシステムを書き込み可能にするよりも、キャッシュを `/work/cache` に移す方が適切です。アプリケーションが別のパスに書き込む場合、そのパスが本当に必要かを確認し、適切な所有権を設定した限定的なマウントを用意します。ファイルシステム権限エラーに対処するため、説明なしに capabilities を追加しないでください。

マニフェストをコントローラー経由で適用し、Deployment のロールアウトが完了するまで待ちます。作成された Pod に保存された securityContext とボリュームマウントを確認します。許可されている場合は `kubectl exec` を使い、プロセスの UID と書き込み動作を確認します。マニフェストの送信に成功しただけでは、どちらも確認できません。イベントとコンテナログで `permission denied`、ブロックされたシステムコール、イメージの前提条件を調べます。クラスターの Pod Security Admission が Pod を拒否した場合は、ポリシーのバージョンと報告された要件を、要求した制御と照合します。原因となったフィールドだけを変更し、ロールアウトの確認を繰り返します。

## 各制御の役割を比較する

| 制御 | 主な効果 | 確立しないこと |
|---|---|---|
| `runAsUser` / `runAsGroup` | プロセスの UID とプライマリ GID を選択します | イメージ内およびマウント済みファイルすべての適切な所有権 |
| `runAsNonRoot` | 有効な ID が root の場合に拒否します | 特定の非 root UID、または Restricted プロファイル全体への適合 |
| `allowPrivilegeEscalation: false` | プロセス実行経路を通じた権限昇格を防ぎます | 現在の capabilities の削除、またはファイルシステムへの書き込み防止 |
| `capabilities.drop` | 指定した Linux capability の権限を削除します | 読み取り専用ストレージ、またはシステムコールのフィルタリング |
| `readOnlyRootFilesystem` | コンテナの root ファイルシステムへの書き込みを防ぎます | 別途マウントされたボリュームが読み取り専用であること |
| `seccompProfile` | システムコールをフィルタリングします | ファイル権限、API 認可、またはネットワークアクセス |
| Pod Security Admission | アドミッション時にオブジェクトを名前空間のポリシーと照合します | Pod のアドミッション後の実行時の正しさ |

:::warning よくある落とし穴
- **`runAsNonRoot` だけを設定する。** 有効な UID を選択または確認し、イメージの権限がその UID に対応していることを確かめます。
- **`fsGroup` がイメージのディレクトリ所有権を修復すると考える。** 対象のパスがマウント済みボリュームか、イメージの一部かを確認します。
- **権限昇格の制御と capability の削除を同じものとみなす。** それぞれの効果に応じて両方を設定します。
- **書き込みパスを割り当てずに root ファイルシステムを読み取り専用にする。** 必要なスクラッチデータには専用の書き込み可能マウントを用意します。
- **ファイル所有権の問題を解決するために capability を追加する。** プロセス権限を変更する前に、失敗した操作を確認します。
- **アドミッションの成功を安全な実行時動作の証明とみなす。** ロールアウト後にプロセス ID、書き込み、アプリケーションログを確認します。
:::

:::exam-lens 試験のポイント
- 文書化された動作に従って、Pod またはコンテナの適切なスコープにフィールドを配置します。
- UID の選択と `runAsNonRoot` ガードを区別します。
- capability の削除と権限昇格の制御を、別々の制限として使用します。
- root ファイルシステムが読み取り専用の場合は、明示的なマウントで必要な書き込みを維持します。
- Pod Security Admission のメッセージを解釈し、作成された Pod を確認します。
:::

## まとめ

- Pod とコンテナのセキュリティコンテキストは、異なるスコープで制御を適用します。
- プロセス ID、capabilities、権限昇格、ファイルシステムアクセス、seccomp は、それぞれ異なる問題に対処します。
- 読み取り専用の root ファイルシステムと、限定的にマウントした書き込み可能なスクラッチ領域は併用できます。
- Pod Security Admission は、オブジェクトのアドミッション時にプロファイルを適用します。
- ロールアウト後に、アドミッション後の Pod とアプリケーションの動作を確認します。

:::predict コンテナをUID 10001で実行し、rootファイルシステムを読み取り専用にしたところ、`/var/cache/catalog`への書き込み時に権限エラーで終了します。以前のイメージはrootでその場所に書き込んでいました。より有力な原因はUID設定とファイルシステム設定のどちらですか。どの証拠で判断できますか？

読み取り専用rootファイルシステムは、そのパスへの書き込み失敗を直接説明します。コンテナのセキュリティコンテキストとマウント一覧を確認し、アプリケーションが必要とするキャッシュパスに専用の書き込み可能ボリュームを用意します。非rootのIDを維持し、ロールアウト後に所有権と書き込み成功を検証します。
:::

```oca-lab
{
  "id": "ckad-security-context-write-path",
  "type": "branch",
  "title": "必要な書き込みパスを1つ復元する",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "非rootで動作するワーカーは、キャッシュへの書き込み以外は正常です。Podのrootファイルシステムは読み取り専用です。security contextを変更する前に、次に確認する証拠を選んでください。",
      "choices": [
        {
          "label": "稼働中のPodで、拒否された正確なパス、有効なUID、マウント済みボリュームを調べる。",
          "verdict": "best",
          "outcome": "キャッシュが属するファイルシステムを特定できます。",
          "explain": "これにより、原因が読み取り専用のrootファイルシステムか、パスの所有権かを確認できます。証拠からキャッシュパスに書き込み可能なマウントがないと分かったら、次のノードに進みます。",
          "next": "resolution"
        },
        {
          "label": "`privileged: true`を設定してPodを再起動する。",
          "verdict": "avoid",
          "outcome": "キャッシュとは無関係な権限まで付与されます。",
          "explain": "原因を確認せずに広範な権限を与えるため、意図した制限が弱まります。"
        }
      ]
    },
    "resolution": {
      "prompt": "プロセスはUID 10001で動作しています。`/var/cache/catalog`は読み取り専用のrootファイルシステム上にあり、そこにはボリュームがマウントされていません。証拠に合う変更はどれですか。",
      "choices": [
        {
          "label": "rootファイルシステム全体を書き込み可能にし、UID 0で実行する。",
          "verdict": "avoid",
          "outcome": "UID 制限とルートの読み取り専用設定が失われます。",
          "explain": "この変更は両方の制御を取り除き、確認されたアプリケーションの必要範囲を超えます。"
        },
        {
          "label": "`/var/cache/catalog`に専用の書き込み可能なボリュームを追加し、非rootでの実行を維持して、キャッシュへの書き込みを確認する。",
          "verdict": "best",
          "outcome": "キャッシュ専用の書き込み先ができます。",
          "explain": "対象を絞った書き込み可能なマウントで、ユーザーIDとrootファイルシステムの制限を保ちながら、確認されたパスに対応できます。"
        }
      ]
    }
  }
}
```
