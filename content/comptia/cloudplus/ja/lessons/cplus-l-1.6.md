---
id: cplus-l-1.6
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-1.6]
lang: ja
title: "コンテナーとオーケストレーション、コンテナーの状態が置かれる場所"
summary: "単独のコンテナーとオーケストレーター管理下のワークロードを区別し、ポート マッピングとボリュームが残せるものをどう決めるか、イメージ レジストリの役割を説明します。"
origin: ai-draft
sources:
  - url: https://docs.docker.com/get-started/docker-overview/
    title: "Docker overview (Docker Docs)"
    checked: 2027-01-02
    expect:
      - "what a container is, what an image is"
      - "where images come from"
  - url: https://kubernetes.io/docs/concepts/storage/persistent-volumes/
    title: "Persistent Volumes (Kubernetes)"
    checked: 2027-01-02
    expect:
      - "persistentvolume types are implemented as plugins"
      - "each pv contains a spec and status"
  - url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
    title: "Deployments (Kubernetes)"
    checked: 2027-01-02
    expect:
      - "a deployment provides declarative updates for pods and replicasets"
      - "gradually scale down the old replicasets and scale up the new one"
  - url: https://docs.docker.com/registry/
    title: "Docker Registry (Docker Docs)"
    checked: 2027-01-02
    expect:
      - "served as the open-source implementation"
      - "automatically analyzed images pushed to acr registries"
review:
  expert: { by: "Hermes Japanese translation AI", date: "2027-01-02" }
  second: { by: "Hermes Japanese editorial AI", date: "2027-01-02" }
status: published
---

:::brief Northport Newsroom の写真消失

Northport Newsroom は前四半期に編集システムをコンテナーへ移しました。ビルドは再現可能で、ステージングは数秒で起動します。ところが再起動のたびに、前回リリース以降の写真が消えます。写真はマウントしたボリュームではなく実行中のコンテナー内に書かれ、次のリリースがそのコンテナーを置き換えました。プラットフォーム責任者は選挙報道までに 3 つのサイト プロセスをオーケストレーター配下へ移したいと考えています。論点は 2 つです。アップロード ファイルをどこに置くか、オーケストレーターが `docker run` に何を加えるかです。

:::

## 1 プロセス、1 ファイルシステム、1 書き込み層

コンテナーは、独自のファイルシステム、プロセス リスト、ネットワーク インターフェイス、ホスト名を持つ通常のプロセスで、メモリと CPU も制限できます。OS は起動しません。ホストのカーネルを共有するので起動は約 1 秒で、1 台のマシンに多数を置けます。仮想マシンはゲスト OS と独自のカーネルを持ち、隔離は強いが起動とパッチ適用のコストがかかります。

イメージはコンテナーの起動元になる読み取り専用パッケージで、OS のファイル、ランタイム、依存関係、コード、実行コマンドを含みます。不変で、レイヤーから構築されます。起動したコンテナーはそれを再利用し、上に薄い書き込み可能レイヤーを足します。書き込みはすべてそこに入り、コンテナーを削除すればレイヤーも消えます。これが編集部の写真消失の原因で、ワークロードが再起動でデータを失ったときに最初に確認する点です。

## ポート マッピングが到達方法を決める

コンテナーは独自のネットワーク ネームスペースを持つので、内部でポート 80 を待ち受ける Web サーバーはホストのポート 80 からは届きません。ポート マッピングはホスト ポートをコンテナー ポートへ公開し、そこで受けた接続を転送します。

```
docker run -d --name site -p 8080:80 -v site-uploads:/var/lib/site site:2027.01
# host 8080  ->  container 80   (the process listens on 80 inside)
# curl http://localhost:8080/   reaches that process
```

組は左から右へ、ホスト ポートが先です。よくある誤りは順序を逆にすること、イメージが 80 で待ち受けるのに 8080:8080 と対応付けることです。オーケストレーターでは同じ考え方がポッド仕様の `containerPort` と `Service` です。`Service` は独自のクラスター IP と DNS 名を持つので、呼び出し側は名前を使います。

| トラフィック元 | ポート マッピング | 変わる点 |
|---|---|---|
| 同一ホスト、テスト | 8080:80 | ホスト外には何も公開されない |
| ホスト ポートが使用中 | 8081:80 | コンテナー ポートは 80 のまま |
| 前方にロード バランサー | 443:8443 | TLS はバランサーで終端する |
| オーケストレーターの `Service` | `containerPort` 80 | 呼び出し側は `Service` 名を使う |

## 既定では揮発性、意図して永続化

コンテナーのストレージは 2 つあります。書き込み可能レイヤーは揮発性で、1 つのインスタンスに属し、置き換えで消えます。再起動、再スケジュール、再デプロイを越えるものはボリュームに置きます。

`Docker` はコンテナー外にデータを置く方法を 2 つ用意します。同社が管理する名前付きボリュームと、ホストのパスを対応付けるバインド マウントです。`Kubernetes` は 2 つの API オブジェクトで進みます。`PersistentVolume` はクラスター内のストレージを表し、使うポッドから独立したライフサイクルを持ちます。`PersistentVolumeClaim` はサイズとアクセス モードを指定した要求で、コントロール プレーンが一致するボリュームへ 1 対 1 でバインドします。

要求を満たすボリュームができるまでクレームはバインドされないので、50Gi のボリュームしかないクラスターは 100Gi の要求を満たしません。アクセス モードも重要です。`ReadWriteOnce`、`ReadOnlyMany`、`ReadWriteMany`、`ReadWriteOncePod` が、マウントできるノード数やポッド数を表します。クレームを削除すると、再利用ポリシーがデータを残すか、削除するか、リサイクルするかを決めます。`Kubernetes` は動的プロビジョニングを優先して `recycle` ポリシーを非推奨としています。クレームを使い捨てと見なすと、そうしてデータベースを失います。

| ストレージの選択肢 | 再起動を越える | ポッド置き換えを越える | 典型的な内容 |
|---|---|---|---|
| 書き込み可能レイヤー | いいえ | いいえ | 一時ファイル、キャッシュ |
| 名前付きボリュームまたはバインド マウント | はい | 同一ホストなら はい | アップロード、ローカル状態 |
| PersistentVolume とクレーム | はい | クレームに従い はい | データベース、共有レコード |

## オーケストレーターが加えるもの

単独のコンテナーは手作業で管理します。インスタンスごとに 1 回の `docker run`、再起動用のスクリプト、停止に気づく人です。ビルド エージェントや社内ツール 1 つなら許容できますが、複数のコピーを動かし、リリースでリクエストを落とさず、ホスト障害でサービスを止めないなら許容できません。

`Kubernetes` は望ましい状態を `Deployment` に記述します。`Deployment` が `ReplicaSet` を、`ReplicaSet` がポッドを所有し、コントローラーが実際の状態を宣言へ近づけます。ローリング更新はポッドを段階的に置き換えます。新しい `ReplicaSet` が増え古い方が減るので、サービスは応答を続けます。古い `ReplicaSet` は履歴に残り、ロールバックは再構築ではなくリビジョン変更になります。

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  labels: { tier: web }
  name: site
spec:
  replicas: 3
  selector:
    matchLabels: { app: site }
  template:
    metadata:
      labels: { app: site }
    spec:
      containers:
        - name: site
          image: registry.example.net/newsroom/site:2027.01
          ports:
            - containerPort: 80
          volumeMounts:
            - name: uploads
              mountPath: /var/lib/site
      volumes:
        - name: uploads
          persistentVolumeClaim:
            claimName: site-uploads
```

3 レプリカは 3 ポッドで、各ポッドが独自の書き込み可能レイヤーを持ち、同じクレームをマウントします。`Deployment` はアプリケーションをステートレスにせず、ストレージも選びません。どちらも設計判断です。

## レジストリ、リポジトリ、タグ

イメージはクラスターが取得できる場所に必要で、それがレジストリです。リポジトリはレジストリ内の名前付きイメージ群で、通常は 1 アプリケーションに対応します。タグはリポジトリ内の 1 つのイメージに名前を付け、通常はバージョンです。ダイジェストは内容ハッシュで常に同じバイト列を指しますが、タグは後で別のビルドを指せます。

完全な名前 `registry.example.net/newsroom/site:2027.01` にはレジストリ、名前空間、リポジトリ、タグの 4 つが入ります。レジストリを省くと既定の `Docker Hub` を使います。タグを省くと `latest` を使います。デモでは便利ですが本番では危険で、次の `pull` が別のイメージを返すことがあります。同じタグでの再ビルドが問題なら、本番のマニフェストでダイジェストを固定します。

| 部分 | 例 | 目的 |
|---|---|---|
| レジストリ | `registry.example.net` | イメージを保存し、`pull` できる人を制御する |
| 名前空間 | `newsroom` | チームごとにリポジトリをまとめる |
| リポジトリ | `site` | 1 つのアプリケーションの版を保持する |
| タグ | 2027.01 | リポジトリ内の版に名前を付ける |
| ダイジェスト | `sha256:55fb...` | 正確な内容を識別する |

レジストリは `pull` できる人が違います。パブリックは誰にでも開かれ、プライベートはアカウントかトークンが要ります。クラウド レジストリはスキャンとライフサイクル機能を加えます。オープンソース実装は現在 `CNCF` の `Distribution` で、`Docker` のレジストリ ページは、ネイティブの `ECR` と `ACR` スキャン統合が 2026 年 9 月 1 日に終了したと記録しています。どのレジストリでも、`pull` と `push` の認証と、ストレージ請求が膨らむ前に古いタグを削除する保持ルールが重要です。

:::exam-lens 揮発性レイヤーと永続ボリューム

目標 1.6 は、コンテナーが残せるものを分けます。1 つの規則で解きます。書き込み可能レイヤーのデータはそのコンテナーとともに消えるので、越えて残すならボリュームかクレームを使います。よくある誤りは、コンテナーを小さな仮想マシンと見なし、ディスクが残ると考えることです。2 つ目は、オーケストレーターが自動で永続化すると考えることです。`Deployment` はポッドをスケジュールし、`PersistentVolumeClaim` がストレージを提供し、再利用ポリシーが削除後を決めます。選択肢が置き換わったポッドのファイル保持を述べていてボリュームの指定がなければ、誤りと判断してください。

:::

:::warning 気づかぬうちに動いたタグ

チームが本番で `site:latest` を固定し、毎晩イメージを再ビルドしています。ある朝、2 つのポッドが同じタグから別のコードを実行していました。各ノードが別の時刻に `pull` したためです。マニフェストは変わらないので、インシデントは見えにくいです。バージョン タグ、できればダイジェストを固定し、新しいダイジェストをステージングから昇格させます。

:::
