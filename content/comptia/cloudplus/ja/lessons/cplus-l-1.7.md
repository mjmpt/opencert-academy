---
id: cplus-l-1.7
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-1.7]
lang: ja
title: "仮想化の構成要素: クラスター、クローン、共有ストレージ"
summary: "単独ホストとクラスターの違い、障害ドメインと更新ドメインが守るもの、クローンに新しい ID が必要な理由、ローカル ディスク、SAN、NAS、オーバーレイ ネットワークの関係を示します。"
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/azure/virtual-machines/overview
    title: "Virtual machines in Azure (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "can be used in various ways"
      - "the size that you choose then determines"
  - url: https://learn.microsoft.com/en-us/azure/virtual-machines/availability-set-overview
    title: "Availability sets (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "3 fault domains and 20 update domains"
      - "might share a fault domain"
  - url: https://learn.microsoft.com/en-us/azure/virtual-machines/sizes/overview
    title: "Sizes for virtual machines in Azure (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "one of azure's memory-optimized vm instances"
  - url: https://learn.microsoft.com/en-us/windows-server/virtualization/hyper-v/overview
    title: "Hyper-V virtualization in Windows Server and Windows (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "advanced features like live migration, high availability, and disaster recovery"
  - url: https://learn.microsoft.com/en-us/windows-server/virtualization/hyper-v/deploy/use-gpu-with-clustered-vm
    title: "Use GPUs with Discrete Device Assignment in clustered VMs (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "allows you to dedicate one or more physical gpus to a vm"
      - "the cluster restarts the vm on another server in the cluster"
  - url: https://learn.microsoft.com/en-us/azure/storage/elastic-san/elastic-san-introduction
    title: "Introduction to Azure Elastic SAN (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "simplifies deploying, scaling, managing, and configuring a storage area network"
      - "using the internet small computer systems interface (iscsi) protocol"
  - url: https://learn.microsoft.com/en-us/azure/storage/files/storage-files-introduction
    title: "Introduction to Azure Files (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "azure files provides fully managed file shares"
      - "industry-standard smb and nfs protocols"
  - url: https://www.rfc-editor.org/rfc/rfc7348
    title: "Virtual eXtensible Local Area Network (VXLAN), RFC 7348 (IETF)"
    checked: 2027-01-02
    expect:
      - "inner mac frame is encapsulated"
      - "24-bit value used to designate the individual vxlan overlay network"
review:
  expert: { by: "Hermes Japanese translation AI", date: "2027-01-02" }
  second: { by: "Hermes Japanese editorial AI", date: "2027-01-02" }
status: published
---

:::brief Calder Vale Manufacturing のラボ クラスター

Calder Vale は自社サーバー ルームの 3 台のホストで 18 台の VM を動かしています。2 台は共有ストレージとともにクラスターを組み、3 台目は単独で品質ラボの画像分析サーバーを担当します。先月のファームウェア更新中に、ラボのサーバーがバックアップとしてクラスターへクローンされ、2 つのコピーが同じホスト名、同じアドレス、同じライセンスの分析エージェントで起動しました。ベンダーは 1 つのライセンスの二重登録をサポートしないと回答しました。インフラ責任者には、クローン、ホスト配置、そして分析ソフトウェアが直接見えることを要求する GPU カードについての方針が必要です。

:::

## 仮想マシンは管理が残るハードウェア

Azure 自身の仮想マシンの説明は取引を明確にします。ハードウェアを買わずに仮想化を得られますが、その上で動くソフトウェアの設定、パッチ適用、インストールは自分で行います。ハイパーバイザーは 1 台の物理ホストを多数のゲストに分けます。各ゲストは独自の OS とカーネルを持つので、パッチ サイクル、エージェント、起動処理もそれぞれ独自です。

選ぶサイズが形を決めます。vCPU 数、メモリ、ストレージの選択肢、ネットワーク帯域はそこから決まります。Azure は VM サイズを用途別のファミリにまとめます。汎用、コンピューティング最適化、メモリ最適化、ストレージ最適化、GPU、FPGA です。E ファミリはメモリ最適化グループにあり、データベースやインメモリ キャッシュが汎用サイズ以上のメモリを必要とするときに選びます。名前にはファミリ、vCPU 数、プレミアム ストレージ対応やアクセラレータといった機能が入ります。

| ファミリの用途 | 重視する点 | 適する用途 |
|---|---|---|
| 汎用 | CPU、メモリ、ネットワークの均衡 | Web サーバー、小規模データベース |
| コンピューティング最適化 | メモリあたりの vCPU が多い | バッチ、レンダリング、ビルド エージェント |
| メモリ最適化 | vCPU に対するメモリ比が高い | キャッシュ、分析、大規模 DB |
| GPU アクセラレータ | アクセラレータを接続 | AI の学習、推論、動画処理 |
| ストレージ最適化 | ローカル ディスクのスループットと IOPS | ログ処理、データ レイク |

## 単独ホスト、クラスター、それぞれが耐えるもの

単独ホストは単一障害点です。ゲストはホストが復帰したときだけ再起動を越えます。電源ユニットやメモリ モジュールの故障には耐えられません。1 時間で作り直せるラボ マシンなら許容できますが、稼働率を約束するサービスでは許容できません。

クラスターは複数のホストをまとめ、プラットフォームが仮想マシンを調整できるようにします。Hyper-V はエンタープライズ機能として高可用性とライブ マイグレーションを説明しています。Discrete Device Assignment で GPU を割り当てたクラスター VM について、Microsoft は別ホストに十分な GPU 容量がある場合、VM をそのホストで再起動してフェールオーバーする方法を示しています。GPU 割り当てと移行のサポートは Windows Server のリリースと設定によって異なります。メンテナンスを計画したり移動性を約束したりする前に、現在の DDA サポート表を確認してください。動作はプラットフォーム、ハードウェア、設定によって異なります。すべてのクラスターが、すべてのゲストを必ず別ホストで再起動できると考えてはいけません。

ホスト アフィニティ ルールは配置を制約します。プラットフォームによっては、仮想マシンを同じホストに置く、別々に置く、または対象ホストを限定する指定ができます。プラットフォームがそのルールと効果を文書化している場合に限り使います。配置ルール自体はフェールオーバーを提供せず、稼働率も保証しません。

ハードウェア パススルーは、仮想デバイスだけを提示する代わりに物理デバイスをゲストへ割り当てます。Microsoft が文書化する DDA の例では、1 台以上の物理 GPU を VM 専用にします。この例は、機能とクラスター動作の確認が必要な理由も示します。DDA の GPU VM は文書化された前提条件の下でフェールオーバーできます。GPU 割り当てと移行のサポートは Windows Server のリリースと設定によって異なります。メンテナンスを計画したり移動性を約束したりする前に、現在のサポート表を確認してください。他のデバイスやハイパーバイザーでは共有、スナップショット、移行の制限が異なることがあります。選定したプラットフォームの制限を確認してください。

## 障害ドメイン、更新ドメイン、メンテナンス ウィンドウ

Azure の可用性セットは、VM に対する 2 つの障害パターンを表します。障害ドメインは電源とネットワーク スイッチを共有する仮想マシンのグループです。更新ドメインは、計画メンテナンス中にプラットフォームが同時に再起動する可能性があるグループです。プラットフォームはセット作成時に両方を各マシンへ割り当て、後から変更できません。

数値は小さく、覚える価値があります。可用性セットあたり最大 3 つの障害ドメインと 20 の更新ドメインです。メンテナンス中は 1 つの更新ドメインずつ再起動し、再起動したドメインは次が始まる前に 30 分で復旧します。更新ドメインが 5 つで仮想マシンが 7 台なら配置は折り返します。6 台目は 1 つ目のドメインに入り、7 台目は 2 つ目に入ります。

```text
update domains = 5, virtual machines = 7
domain 1: vm1, vm6
domain 2: vm2, vm7
domain 3: vm3
domain 4: vm4
domain 5: vm5
planned maintenance restarts one domain at a time, 30 minutes to recover
```

可用性セットに 2 台以上置くと 99.95 パーセントのサービス レベル アグリーメントを満たし、セット自体に追加料金はありません。セットはマシンを近くに置くので、往復遅延は可用性ゾーン間より低くなります。注意点は、複数の障害ドメインに及ぶネットワーク障害のようなデータセンター規模の事象を防がないことです。ゾーンはマシンを別のデータセンターに分散し、より高い遅延とコストでより高い信頼性を与えます。

共有障害ドメインには文書化された落とし穴があります。1 台目をデプロイし、停止または割り当て解除してから 2 台目をデプロイすると、2 台目のディスクが 1 台目と同じ障害ドメインに入ることがあります。プラットフォームは空きスロットを見て再利用します。避ける方法は、セットのマシンを間で停止や割り当て解除をせずにデプロイすることです。

## クローン、テンプレート、ID の問題

クローンは仮想ディスクのコピーです。数分で起動し、インストール済みのアプリケーションを引き継ぐので、ラボを作る最速の方法です。同時に、一意であるべきものも引き継ぎます。ホスト名、IP アドレス、マシン識別子、ドメイン メンバーシップ、ベンダーに登録したエージェントの状態です。

Calder Vale はまさにこれに当たりました。1 台のマシンの 2 つのコピーが同じライセンスを登録し、両方が同じアドレスで応答しようとしました。修正はコピーを使う前の汎用化です。マシン固有の ID を削除し、最初の起動で新しい ID を作らせます。ハイパーバイザーはこれをゲストの汎用化またはカスタマイズと呼び、OS にも専用ツールがあります。テンプレートはさらに進み、汎用化したイメージとカスタマイズ手順を保存するので、新しいマシンは初回起動で新しい名前とアドレスを得ます。

| 方法 | コピーのサイズ | 初回起動の作業 | 適する用途 |
|---|---|---|---|
| フル クローン | ディスク全体のコピー | 汎用化してから参加 | 本番コピー、テスト環境 |
| リンク クローン | 親ディスクを共有 | 親は読み取り専用のまま | 短期のラボ |
| テンプレート | 1 イメージから多数のゲスト | デプロイ時にカスタマイズ | 反復可能なビルド |

## ローカル ディスク、SAN、NAS

ストレージの選択肢は接続方法とアクセス モデルで異なります。この例ではローカル ディスクを 1 台のホストに接続しているため、追加のレプリケーションまたは移行の仕組みがなければ、別ホストから共有クラスター ストレージとして使えません。ストレージ エリア ネットワーク（SAN）は、コンピューティング システムへブロック ストレージを提示します。Azure Elastic SAN はベンダーの一例で、ボリュームを iSCSI 経由でコンピューティング リソースに接続します。ホストまたはゲストは共有ディレクトリではなくブロックを扱います。複数ホストから読み書きでマウントする前に、SAN とファイル システムごとのアクセス調整ルールを確認してください。

ネットワーク接続ストレージ（NAS）はネットワーク プロトコル経由で共有ファイルを提示します。たとえば Azure Files は SMB または NFS を使うネットワーク ファイル共有を提供します。複数のクライアントが共有を使えるかどうかは、サービスのプロトコル、権限、一貫性の動作に従います。すべての NAS がどのワークロードにも適するわけではありません。データベースや VM ディスクをファイル共有に置く前に、スループット、遅延、ロック、アプリケーションの要件を確認してください。

| 選択肢 | アクセス モデル | 例または制約 | 典型的な用途 |
|---|---|---|---|
| ローカル ディスク | 1 台のホストに接続したデバイス | それだけではホスト間で共有されない | スクラッチ、単一ホストのラボ |
| SAN | ストレージ ネットワーク経由のブロック ストレージ | Azure Elastic SAN は iSCSI を使用 | 管理された共有ストレージが必要なブロック ワークロード |
| NAS | ネットワーク プロトコル経由のファイル | Azure Files は SMB と NFS の共有に対応 | ユーザー ファイル、アプリケーション ファイル共有 |

## オーバーレイ ネットワークと VM ネットワーク

VM ネットワークは、ホストの仮想ネットワークと物理ネットワークを通じてゲスト インターフェイスを接続します。VLAN はそのネットワーク上のトラフィックを分離する方法の 1 つです。実際のスイッチングとルーティングの動作は、ハイパーバイザーとネットワーク設定によって異なります。

オーバーレイはアンダーレイ上に論理ネットワークを追加します。VXLAN は文書化された一例です。内側の Ethernet フレームを外側のヘッダーでカプセル化し、オーバーレイを識別する 24 ビットの VXLAN Network Identifier（VNI）を運びます。アンダーレイは、関係するトンネル エンドポイント間でカプセル化されたトラフィックを転送する必要があります。オーバーレイ ID は論理セグメントを分けますが、アンダーレイの接続性は不要になりません。トラブルシューティングでは、ゲスト内部のトラフィックとエンドポイント間の外側の経路を両方確認します。

:::exam-lens 何を変える機能かで配置を判断する

目標 1.7 は、仮想化機能を解決したい問題に対応付けます。1 つの規則を使います。要件が配置についてか、ID についてか、デバイス アクセスについてかを判断します。アフィニティ ルールは配置に答え、カスタマイズ付きテンプレートは ID に答え、パススルーはデバイスへのアクセスに対応します。ライブ マイグレーションと再起動を伴うフェールオーバーは別々に確認します。別の GPU ホストで再起動できても、移行時に停止が必要な場合があります。よくある誤りはクローンを新しいマシンと見なすことです。汎用化するまでは古いマシンのコピーです。2 つ目の誤りは、ディスクがローカルのゲストにクラスター ホストが高可用性を提供すると期待すること、オーバーレイがアンダーレイの IP ルーティングを不要にすると期待することです。

:::
