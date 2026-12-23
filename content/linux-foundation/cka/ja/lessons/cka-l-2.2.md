---
id: cka-l-2.2
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.2]
lang: ja
title: "ConfigMapでworkloadの外部設定を管理する"
summary: "literalやfileからConfigMapを作り、volumeや環境変数でmountし、利用側を安全に更新します。"
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/configuration/configmap/
    title: "ConfigMaps (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["subPath", "environment variables", "immutable"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/configure-pod-container/configure-pod-configmap/
    title: "Configure a Pod to use a ConfigMap (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Add ConfigMap data to a specific path", "ConfigMapKeyRef"]
---

:::brief 変更作業：イメージを変えずにレポート間隔を変更する
在庫レポートサービスは `/etc/report-config` にある設定ファイルを読み取ります。同じワークロードの別のコンテナは、環境変数 `REPORT_LEVEL` を参照します。両方とも同じ Namespace にある ConfigMap から設定します。障害記録によるとファイルには変更が反映されましたが、環境変数は古い値のままです。2 通りの配布経路を区別して、実際にどのプロセスが更新後の設定を使ったか確認します。
:::

## アプリケーションに合った受け渡し方法を選ぶ

ConfigMap は、機密情報として扱う必要のない設定を保持する Namespace 内の API オブジェクトです。`data` には UTF-8 文字列を、`binaryData` にはバイナリ値を格納します。リテラルやファイルの内容を値として使用できます。改行を含む設定ファイル全体を 1 つの `data` キーに格納して、ボリュームから読ませる方法もあります。`data` の値は文字列なので、アプリケーションが秒数として解釈する値も、YAML 上では `"30"` のように引用符で囲みます。

Pod は `env[].valueFrom.configMapKeyRef` で個別の設定を読み取れます。ConfigMap のキーをアプリケーションの環境変数名に対応付けます。`envFrom` は ConfigMap からまとめて環境変数を取り込みます。環境変数名の形式や、名前が重複する場合の規則が適用されます。必要な値が少ない場合やアプリケーション側の名前が決まっている場合は、個別の参照を使います。アプリケーションにファイルを読ませる場合や、プロセスの動作とは別にファイルの反映を確認したい場合は、ボリュームを選択します。

| 参照方法 | 適した用途 | ConfigMap をその場で更新したときの影響 |
|---|---|---|
| `configMapKeyRef` | 1 つの値を指定の環境変数に渡す | 実行中のプロセスは起動時の値を保持 |
| `envFrom` | 環境変数の名前に一致する複数の設定 | Pod を置き換えると新しい値が渡る |
| ディレクトリに ConfigMap ボリュームをマウント | 1 つ以上の設定ファイルを読ませる | kubelet が投影ファイルを後から更新。プロセスによる再読込は別 |
| `subPath` でボリューム上の単一ファイルをマウント | 同じディレクトリの既存ファイルを保つ | マウントしたファイルに後の変更は反映されない |

権限のあるプログラムが API から ConfigMap を直接取得する構成もあります。通常の環境変数やボリューム参照では、オブジェクトは Pod と同じ Namespace に存在する必要があります。必須の参照は Pod を作成する前に用意します。任意設定にすると、見つからない設定があっても Pod が起動できるため、欠落時の既定値で安全に動くか確認してから使います。

## 公式のボリューム例を使って 1 つのキーを投影する

Kubernetes の[ConfigMap ボリュームのチュートリアル](https://v1-37.docs.kubernetes.io/docs/tasks/configure-pod-container/configure-pod-configmap/#add-configmap-data-to-a-specific-path-in-the-volume)では、`items` のキーをファイル名に対応付けます。この例ではレポート用の設定に名前を変更し、別のキーを環境変数として読み取ります。検証用 Pod は機密性のない 2 つの設定を表示して終了します。`stage` Namespace を作成済みの許可された検証環境で使ってください。ディレクトリにボリュームをマウントすると、イメージ内に既にある同じパスのファイルが見えなくなるので、マウント先を別に用意します。

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: report-settings
  namespace: stage
data:
  log-level: info
  report.ini: |
    interval=30
---
apiVersion: v1
kind: Pod
metadata:
  name: report-config-check
  namespace: stage
spec:
  restartPolicy: Never
  containers:
    - name: check
      image: registry.k8s.io/busybox:1.27.2
      command: ["/bin/sh", "-c", "printf 'REPORT_LEVEL=%s\\n' \"$REPORT_LEVEL\"; cat /etc/report-config/worker.ini"]
      env:
        - name: REPORT_LEVEL
          valueFrom:
            configMapKeyRef:
              name: report-settings
              key: log-level
      volumeMounts:
        - name: config
          mountPath: /etc/report-config
          readOnly: true
  volumes:
    - name: config
      configMap:
        name: report-settings
        items:
          - key: report.ini
            path: worker.ini
```

2 つの YAML ドキュメントを `report-config-check.yaml` に保存します。`report.ini` はデータのキーで、`worker.ini` はマウント先で見えるファイル名です。`items` に指定したのは 1 つのキーなので、`log-level` のファイルは作られません。Pod は別の環境変数参照から `log-level` を読み取ります。投影されたファイルはコンテナに対して読み取り専用です。設定は ConfigMap 側で変更するか、新しい版を作って参照先を更新します。

```bash
kubectl apply -f report-config-check.yaml
kubectl -n stage get pod report-config-check
kubectl -n stage logs pod/report-config-check
```

想定する出力は `REPORT_LEVEL=info` と `interval=30` です。この Pod は一度だけ設定を読み取って終了するため、後の変更を出力しません。稼働中のサービスを確認する場合は、稼働中の Pod のファイルを調べるか、アプリケーションを再読み込みして動作を確認します。起動時にだけファイルを読むアプリケーションでは、ファイルに変更が見えてもロールアウトが必要な場合があります。API から見える設定と、実行中のプロセスが利用する設定は別です。

## 変更をアプリケーション側から確認する

ConfigMap を更新し、正しい Namespace で値を読み直します。ディレクトリマウントでは kubelet の同期とキャッシュ反映に時間がかかります。更新直後に変更が見えるとは限りません。設定のファイルを目的のコンテナで確認してから、アプリケーション側を調べます。新しい内容が見えてもレポート間隔が変わらない場合は、アプリケーションが設定を再読み込みできるか確認します。サポートされる方法が Deployment の再起動である場合は、承認された手順で行います。

環境変数を使うワークロードでは、Pod テンプレートを更新するか、承認済みの再起動手順で Pod を置き換えます。`kubectl rollout restart deployment/<name>` は、現在のリソース参照を維持したまま Pod を作り直せます。宣言的なリリースでは、`report-settings-v2` のように版を含む名前の ConfigMap を作り、Deployment の参照を変更する方法もあります。これにより設定とテンプレートのリビジョンを対応付けられます。ロールバックや保存要件に必要な間は旧オブジェクトを残します。

不変の ConfigMap ではデータの上書きができないため、新しい ConfigMap を作り、利用側の参照を更新します。元の名前で削除と再作成を行うと、参照を持つワークロードに影響することがあります。版を含む名前を使えば、Pod の置き換え前に新旧設定を並べて確認できます。

Pod が起動しない場合は `kubectl -n stage describe pod report-config-check` のイベントを確認します。ConfigMap が存在しない場合、必須キーがない場合、コンテナイメージを取得できない場合を区別します。別の Namespace にだけ存在するオブジェクトは、名前の入力ミスと似た症状になります。Namespace、オブジェクト名、キーのパスを正確に調べます。参照元が正しく、稼働中の Pod でも古いファイルが見える場合は、キャッシュを疑う前に `subPath` を確認します。

同じテンプレートとイメージを持つ 2 つの Pod でも、作成時刻が異なり、途中で同名の ConfigMap の値が変わると、読み込んだ値が異なる可能性があります。全レプリカで同じ設定が必要なら、ロールアウトの一部として設定を更新します。新しいリビジョンが同じ設定オブジェクトの版を参照していることを確認し、古いエンドポイントがサービスから外れてから整合したと判断します。

:::predict API 上で `log-level` が変わりました。すでに稼働しているコンテナは `configMapKeyRef` から `REPORT_LEVEL` を設定しています。Pod を置き換えずに何が変わりますか。
API の ConfigMap の値は変更されます。プロセスが起動時に受け取った環境変数はそのままです。新しい値を起動時に読み取らせるには Pod を置き換えます。
:::

:::exam-lens アプリケーションの入力形式を確認してから参照方法を選ぶ
Namespace、キー、ファイル名を正確に合わせます。環境変数は起動時に値を渡し、ディレクトリマウントではファイルを更新できます。新しいファイルを読み直すかどうかはプロセス側で決まります。
:::
