---
id: cka-l-2.2b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.2]
lang: ja
title: "Secret: 機密ワークロードデータの取り扱い"
summary: "種別ごとにSecretを作成・利用し、RBACと暗号化を意識して保護し、値の漏えいを防ぎます。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/configuration/secret/
    title: "Secrets (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["unencrypted", "subPath", "imagePullSecrets"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/inject-data-application/distribute-credentials-secure/
    title: "Distribute credentials securely using Secrets (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["secretKeyRef", "defaultMode"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/configmap-secret/managing-secret-using-kubectl/
    title: "Managing Secrets using kubectl (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["--from-file", "create secret generic"]
---

:::brief 認証情報のローテーション: ワーカーがまだ前のバージョンを使っている
レポート用ワーカーが Kubernetes Secret から認証情報を読み込んでいます。変更ウィンドウ前に担当者が値を入れ替えましたが、ワーカーはまだ認証に失敗しています。インシデント記録には、ワーカーが正しいオブジェクトとキーを参照し、新しい値を使い、アクセスを回復した証拠が必要です。認証情報そのものはチケット、ターミナルログ、ソースリポジトリに残しません。
:::

## オブジェクトを選び利用者を制限する

Secret は機密ワークロードデータを別の Kubernetes API オブジェクトとして保存します。アプリ固有の値には Opaque、レジストリ認証には `kubernetes.io/dockerconfigjson`、標準の TLS 証明書と秘密鍵フィールドを期待する component には `kubernetes.io/tls` を使います。種別を選ぶことで Kubernetes や利用側 component がキーを解釈できるようになりますが、それだけでワークロードへのアクセス権を付与したり、すでに閲覧権限を持つ利用者から API オブジェクトを保護したりするわけではありません。

マニフェストの `data` フィールドの値は base64 エンコードされていますが、これは転送用表現なのでエンコード済みでも機密として扱います。`stringData` は平文文字列で渡せる利便性がある一方、マニフェストを扱うファイルやパイプラインに非エンコードの値が残ります。実際の値を含む場合はどちらの形式もコミットしないでください。Kubernetes は保存済み API データの保存時暗号化設定をサポートしています。クラスタ所有者に設定を確認し、各 namespace で最小権限の RBAC を設定します。起動時にワークロードが利用可能な値を受け取る必要があるため、保存時の保護と API 認可の両方が重要です。

| 要件 | 参照または制御 | 運用上の意味 |
|---|---|---|
| 起動時に 1 つのキーをアプリに渡す | `env[].valueFrom.secretKeyRef` | 変更後の環境変数を注入するには Pod の置き換えが必要 |
| 1 つのキーをファイルとして公開する | `volumes[].secret.items` と読み取り専用マウント | ファイル投影は更新され得るが、プロセスが再オープンまたは再読み込みする必要がある |
| kubelet にイメージ pull 用レジストリ認証情報を渡す | `imagePullSecrets` | 稼働中コンテナ内のアプリケーション認証とは別 |
| 不要な直接 API 読み取りを防ぐ | namespace RBAC とワークロード分離 | 投影ボリュームを読むだけならアプリに Secret の `get` 権限は不要 |

Secret を直接読める人だけでなく、その namespace で Pod を作成・変更できる人も確認します。任意のワークロードを作成できる運用者は namespace 内のリソースに大きなアクセス権を持ちます。ワークロードには必要な認証情報だけを渡し、それを使うコンテナにだけマウントします。補助コンテナやデバッグアクセスも同じレビュー対象にします。読み取り専用マウントは書き込みを防ぎますが、コンテナ内でコマンドを実行できるユーザーが読み取り権限のあるファイルを読むことまでは防ぎません。

## 値を露出させずに公式のファイルベース例を応用する

Kubernetes の [kubectl Secret ガイド](https://v1-37.docs.kubernetes.io/docs/tasks/configmap-secret/managing-secret-using-kubectl/#create-a-secret)はファイルから Secret を作成し、[安全な認証情報チュートリアル](https://v1-37.docs.kubernetes.io/docs/tasks/inject-data-application/distribute-credentials-secure/#set-posix-permissions-for-secret-keys)は投影 Secret ボリュームを示しています。下の例ではトレーニング用ワークロードに合わせて namespace、オブジェクト名、キー名を変えています。承認済み経路で渡された使い捨てファイルを使い、承認済みサンドボックスの既存 `stage` namespace で試してください。本番の認証情報を例示ファイルにコピーしないでください。

```bash
kubectl -n stage create secret generic report-credentials \
  --from-file=api-token=/path/to/training-token
kubectl -n stage describe secret report-credentials
```

`--from-file` 引数は元ファイル名に関わらずキー名 `api-token` を割り当てます。コマンドは作成結果を返し、続く `describe` はラベル、アノテーション、種別、データキーと長さだけを表示します。機密なアノテーションは付けないでください。通常の調査ではオブジェクト全体を YAML や JSON で取得しないでください。キー名と長さの確認はキーの存在を示すだけで、プロセスが認証に成功したことの証拠にはなりません。

下のテスト Pod は期待するファイルが読めることだけを確認します。公式例は YAML で 8 進数モードを使いますが、この応用例では 8 進数 `0400` と同じ権限ビットである 10 進数 `256` を使っています。サンドボックス内でファイル所有者として使い捨てシェルを実行します。実ワークロードでは承認された実行 ID に合う権限と所有権を選びます。マウントパスが正しくても別 UID で動いていると読み取りに失敗し得ます。

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: report-secret-check
  namespace: stage
spec:
  restartPolicy: Never
  containers:
    - name: check
      image: registry.k8s.io/busybox:1.27.2
      command: ["/bin/sh", "-c", "test -r /var/run/report-auth/token && echo mounted"]
      volumeMounts:
        - name: credentials
          mountPath: /var/run/report-auth
          readOnly: true
  volumes:
    - name: credentials
      secret:
        secretName: report-credentials
        defaultMode: 256
        items:
          - key: api-token
            path: token
```

マニフェストを `report-secret-check.yaml` として保存し、適用してテスト結果だけを確認します。この Pod は起動時に可読性を確認して終了するため、将来のローテーションは報告しません。

```bash
kubectl apply -f report-secret-check.yaml
kubectl -n stage get pod report-secret-check
kubectl -n stage logs pod/report-secret-check
```

## 通常のアプリケーションリクエストでローテーションを確認する

マウントされた Secret が変更されると、通常のボリューム投影はやがて更新されます。単一ファイルの `subPath` マウントにはその更新が届きません。起動時にファイルをメモリへ読み込んだプロセスは、リロードされるまで古い認証情報を保持し得ます。環境変数参照を使っている場合は、新しい値を注入するために Pod の置き換えが必要です。対処方法を選ぶ前に配信方式を確認します。計画ローテーションでは、まず上流サービス側で新しい値を受け入れられるようにし、利用者を切り替え、認証成功を確認してから、プロバイダーの手順に従って旧値を失効させます。

期待コンテナが起動できない場合は Pod イベントを確認します。既定では参照が必須のため、Secret 欠落やキー不一致が起動を止めます。レジストリ認証失敗は通常アプリ起動前のイメージと pull 認証情報に関係します。コンテナ起動後にファイルがない・読めない場合は、選択キー、ディレクトリパス、実行 ID を調べます。アプリケーション認証は上流サービス側で認証情報が有効かにも依存します。そのサービスを実際に叩く承認済みヘルスチェックなら、マウント正常性と認証正常性を区別できます。

:::predict 通常の Secret ボリュームにはローテーション後の値が入りましたが、ワーカーはプロセス起動時にしか認証情報を読みません。ワーカーは切り替わりましたか。
必ずしも切り替わっていません。投影とプロセスは別です。アプリのリロード手順を使うか Pod を置き換え、値をログに出さずに認証を検証します。
:::

認証失敗の報告は症状の証拠であり、Kubernetes が権限を削除した証拠ではありません。まず Pod テンプレートの参照と現在の Secret メタデータを確認します。Pod の作成時刻とローテーションウィンドウを比較し、プロセスがファイルを読むか環境変数を読むか確認します。上流認証テストが新しい 1 レプリカの再起動後だけ成功するなら、残りをロールする前にそのレプリカと失敗中レプリカを比較します。値を記録したり権限を広げたりせずに起動時キャッシュを特定できます。

デプロイ方式で改訂後の Secret 名を使う場合は、同じ変更ウィンドウで Pod テンプレートの参照も更新します。選んだ名前や外部バージョン識別子を記録します。古いオブジェクトを削除するには、どのプロセスがまだ参照しているかとロールバック要否を確認する必要があります。新バージョンが存在することを証明するために Secret 全体を添付資料にコピーしないでください。タイムスタンプ、承認済みバージョン識別子、サービスリクエスト成功の記録で十分です。

:::exam-lens 認証情報を読み出さずに参照と結果を検証する
Secret の種別、名前、キー、namespace を特定します。ワークロードのインターフェースに応じてファイル参照か環境変数参照かを選び、イベントや通常のアプリ操作で結果を確認します。
:::
