---
id: ncpmci-l-2.3
exam: nutanix-ncp-mci
lang: ja
title: "ワークロードストレージを管理する"
summary: "エンタープライズワークロード向けに、VM 仮想ディスク、Nutanix Volumes の iSCSI Volume Group、ディスクバス種別、スナップショット、外部ストレージ接続を管理します。"
---

## シナリオ

週末の保守ウィンドウで二つの業務アプリケーションにストレージ変更を行います。一つ目は、データ領域が不足している Web 分析 VM の無停止 vDisk 拡張です。二つ目は、Microsoft SQL Server Always On Failover Cluster Instance（FCI）の両ノードから同時参照できる共有ブロックストレージの提供です。接続方式を誤ったり iSCSI セキュリティ制御を忘れたりすると、フェイルオーバー失敗や拡張領域未認識につながります。

## 知っておくべきこと

### VM 仮想ディスク（vDisk）とバス種別選択

標準の AHV 仮想ディスクは、次のいずれかの仮想バス種別で単一 VM に直接接続されます。

- **SCSI:** 最新の Linux および Windows ゲスト（Windows では VirtIO ドライバー導入済み）における OS/データディスクの推奨バスです。複数ディスク、高い同時実行性、ホットプラグ/ホットアドに対応します。
- **PCI:** 一部の高スループット Linux や対応ワークロード向けの低オーバーヘッド接続ですが、SCSI より VM あたりの最大ディスク数が少ない場合があります。
- **IDE:** 主に CD-ROM/ISO メディアや VirtIO 非対応のレガシー OS 向けです。本番データベースディスクを IDE に配置しないでください。

既存 vDisk を Prism で拡張する際は、必ず二段階で完了させます。まず Prism で仮想ディスクサイズを増やし、次にゲスト OS 内で再スキャンしてパーティションとファイルシステムを拡張します。接続済み vDisk のその場縮小は、ゲストデータ破損リスクがあるためサポートされません。

### Nutanix Volumes と Volume Group

Nutanix Volumes はスケールアウト型ブロックストレージを AOS 内の **Volume Group（VG）** として提供します。Volume Group は 1 つ以上の仮想ディスクを含み、次の方式で提示できます。

- **AHV VM への直接接続（Direct Attach）:** ゲスト内 iSCSI イニシエーター設定なしで Prism から管理します。
- **ゲスト内または外部物理クライアントへの iSCSI 接続:** クラスターの Data Services IP アドレス経由で接続します。

Volume Group はクラスタ化データベース（SQL FCI、Oracle RAC、Windows Server Failover Clustering）や共有アプリデータ、VM ブートディスクとは独立したスナップショット/QoS/バックアップ管理が必要なワークロードに最適です。クラスタ対応ファイルシステムで共有接続構成を行えば、複数の承認済みイニシエーターから同時アクセスできます。

### IQN と CHAP による iSCSI アクセス保護

Volume Group を匿名ネットワーク検出に開放しないでください。各クライアントの iSCSI Qualified Name（IQN）または接続許可 IP リストで明示的に制限します。追加認証が求められる環境では Challenge-Handshake Authentication Protocol（CHAP）を有効化し、セキュリティ方針に従ってパスワードをローテーションします。

iSCSI 通信のネットワーク経路も保護します。Data Services IP が信頼性の高い低遅延アップリンク経由で到達可能であり、承認済みイニシエーターと DSIP 間の TCP ポート 3260 がファイアウォールで許可されていることを確認してください。

### ワークロードストレージ QoS と Flash Mode

共有クラスター上で一部ワークロードが IOPS を奪い合う場合、Prism で vDisk や Volume Group のレイテンシを確認して適切な制御を行います。ストレージ QoS 上限でバッチジョブやテストサーバーの過剰 I/O を抑えることで、遅延に敏感な DB の応答性を守れます。ハイブリッドクラスター上の小規模かつ遅延重視データセットでは、SSD 層へピン留めする Flash Mode で読み取り遅延スパイクを抑えられます。

### Nutanix Files と Objects の概要

複数 VM でブロックディスクを無理やり共有するのではなく、共有ファイルシステムが必要な場合は Nutanix Files（SMB および NFS）を展開します。クラウドネイティブログ、バックアップ、非構造化データ保管庫には、同一プラットフォーム上の S3 互換 Nutanix Objects を利用します。

| ワークロードストレージ選択肢 | プロトコル / 接続方式 | 最適な用途 |
|---|---|---|
| 標準 VM vDisk（SCSI） | 1 VM への直接 VirtIO SCSI | OS ブートディスク、単一 VM アプリデータ |
| Volume Group（Direct Attach） | Prism 経由で AHV VM へ接続 | 独立ライフサイクル、拡張、クラスタ VM |
| Volume Group（iSCSI） | Data Services IP 経由 TCP 3260 | 物理サーバー、SQL FCI、Oracle RAC、コンテナ |
| Nutanix Files | SMB / NFS | 共有フォルダー、ホームディレクトリ、アプリ共有 |
| Nutanix Objects | S3 互換 REST | バックアップ、アーカイブ、ログ、クラウドアプリ |

## 実務での動作

VM ディスク拡張と 2 ノード SQL クラスタ用共有 Volume Group 作成を次の手順で進めます。

1. クラスターに Data Services IP（DSIP）が設定され、対象コンテナに十分な空き容量があることを確認します。
2. 分析 VM を Prism で開き、Disks から対象 SCSI データ vDisk のサイズを増やして保存します。
3. 分析 VM のゲスト OS にログインし、ストレージデバイスを再スキャンしてパーティションとファイルシステムを拡張します。OS と Prism の両方で新容量を確認します。
4. SQL クラスタ用に Prism で新しい Volume Group（`vg-sql-shared`）を作成し、DB コンテナに配置して必要なデータ/ログ仮想ディスクを追加します。
5. 両 SQL ノードの IQN を追加してクライアント承認を構成し、必要に応じて CHAP 認証とフェイルオーバークラスタ向け共有接続を有効化します。
6. 両 SQL ノードで iSCSI イニシエーターをクラスター DSIP へ接続し、永続ターゲット設定を確認したうえで、クラスタマネージャー側からのみ共有ディスクをオンラインにします。
7. クラスタロールを Node 1 から Node 2 へ切り替えるフェイルオーバーテストを行い、共有 Volume Group への継続的な読み書きを確認します。

## よくある誤り

- **非クラスタ構成のスタンドアロン VM 2 台に同じ Volume Group を接続する。** クラスタ対応ファイルシステム（WSFC/CSV など）なしの同時書込はデータを即座に破損させます。
- **Prism で vDisk を拡張した後にゲスト OS 側作業を忘れる。** ゲスト内で再スキャンと拡張を行うまで増分領域は未割り当てのままです。
- **iSCSI Volume Group で IQN や CHAP 認証を省略する。** 未制限の検出は不正ホストからのマウントや上書きを招きます。
- **本番 DB ディスクで IDE を使う。** 性能とホットアド対応のため、常に SCSI（Windows では VirtIO ドライバー付き）を優先します。
- **Prism で vDisk の直接縮小を期待する。** その場縮小は危険なため、新しく接続した小さいディスクへデータ移行します。

## 試験で注目する点

- AHV の SCSI、PCI、IDE バス種別を比較します。
- 標準 vDisk、Volume Group（Direct Attach または iSCSI）、Nutanix Files/Objects を使い分けます。
- Nutanix Volumes における Data Services IP、IQN 承認、CHAP 認証の役割を理解します。
- vDisk 拡張には Prism 側とゲスト OS 側の両方の作業が必要であることを覚えます。

## まとめ

- 標準 SCSI vDisk は VirtIO ドライバーとともに単一 VM の OS/データディスクを効率よく扱います。
- Nutanix Volumes はクラスタ化 DB や物理クライアント向けにスケールアウト型 iSCSI と Direct Attach の Volume Group を提供します。
- iSCSI Volume Group は明示的な IQN 承認、必要に応じた CHAP、安定した DSIP 接続で保護します。
- 共有ファイルは Nutanix Files（SMB/NFS）、S3 ワークロードは Nutanix Objects を使い分けます。
- クラスタ対応ファイルシステムなしで非クラスタ VM から共有ブロックボリュームを同時マウントしないでください。
