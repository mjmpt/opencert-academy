---
id: ocif-l-2.3b
exam: oracle-1z0-1085-26
lang: ja
title: "File Storage、ライフサイクルルール、バックアップ、レプリケーション、および選定"
summary: "OCI File Storage (NFS)、Object Lifecycle Management、Retention Rules、Pre-Authenticated Requests、Block Volume バックアップ、およびクロスリージョン・レプリケーションを学びます。"
---

:::brief エンタープライズストレージガバナンス監査
あるメディア制作部門では、40 台の Linux レンダーノードが同時にマウントする共有階層型の POSIX ディレクトリ、90 日後に生のカメラ映像を自動的にアーカイブまたは削除する仕組み、IAM ユーザーを作成せずに外部ベンダーへ渡す一時的なダウンロードリンク、およびデータベースの Block Volume に対するオフサイトのディザスタリカバリ用バックアップを必要としています。各要件は、それぞれ異なる OCI ストレージサービスまたはライフサイクル機能に対応します。
:::

## 共有エンタープライズファイルシステム向け OCI File Storage (FSS)

**OCI File Storage** は、従来のディレクトリツリー、POSIX パーミッション、ファイルロック、および数千台の Compute インスタンスや Kubernetes (OKE) Pod からの同時読み書きアクセスを必要とするワークロード向けに設計された、高耐久でスケーラブルなエンタープライズ向け**ネットワークファイルシステム (NFSv3)** サービスです。

OCI File Storage の主な特徴は次のとおりです。

- **共有階層型ディレクトリ**: (HTTP 経由のフラットな Key-Value バケットである) Object Storage や (1 台のホストまたはクラスタへアタッチする生の仮想ディスクである) Block Volume とは異なり、File Storage は NFS 経由でマウントされる標準的なディレクトリとファイルを提供します。
- **サブネット内の Mount Target**: VCN サブネット内に **Mount Target** を作成し、エクスポートパスを通じて 1 つ以上のファイルシステムをエクスポートし、同じ VCN 内やピアリング/FastConnect ネットワーク上の Compute インスタンスからマウントします。エクスポートオプションにより、管理者はクライアント CIDR ごとの読み取り専用/読み書きアクセスを制御し、セキュリティのためのルートスクワッシュを構成できます。
- **エクサバイト規模への弾力的スケーリング**: 固定ディスクサイズを事前プロビジョニングする必要はありません。File Storage は自動的に拡張および縮小し、実際に保存されたデータ量に対してのみ課金されます。
- **スナップショットとクローン**: 読み取り専用の**スナップショット**は `.snapshot` ディレクトリ内にポイントインタイムのファイル状態を記録し、サーバー全体をリストアすることなくユーザー単位のファイル復旧を即座に行えます。また、ファイルシステムを**クローン**したり、ディザスタリカバリ向けに**クロスリージョン File Storage レプリケーション**を有効にしたりできます。
- **暗号化と高可用性**: 他の OCI ストレージサービスと同様に、File Storage は保存時および転送時 (オプションの転送時 TLS マウント経由) のデータを暗号化し、リージョン内の複数の Fault Domain または Availability Domain にわたって冗長コピーを維持します。

## Object Storage マルチパートアップロードと CLI 検査

100 MiB を超える大容量の動画ファイル、データベースダンプ、またはアーカイブ転送では、**Object Storage マルチパートアップロード**が単一の大容量オブジェクトを小さなパーツに分割し、並列スレッドで同時にアップロードします。一時的なネットワーク断により転送途中で 1 つのパーツが失敗しても、数ギガバイトのアップロードを最初からやり直すのではなく、失敗したチャンクのみを再試行します。すべてのパーツが到着すると、Object Storage がそれらをアトミックに結合して最終オブジェクトを構成します。クライアントが転送途中でクラッシュし、未コミットの孤立パーツがストレージを消費したまま残った場合は、`multipart-uploads` を対象とした **Object Lifecycle Management** ルールによって設定日数後に自動クリーンアップできます。

管理者はストレージ監査の際、OCI CLI からバケット階層、ライフサイクルルール、およびボリュームバックアップポリシーを頻繁に確認します。

```bash
# Inspect bucket storage tier and auto-tiering status
oci os bucket get \
  --namespace-name examplens \
  --bucket-name raw-footage-prod

# List active Block Volume backup policies in the compartment
oci bv backup-policy list \
  --compartment-id ocid1.compartment.oc1..exampleprod
```

| ストレージサービス | インターフェース / プロトコル | 同時共有書き込み | 主なワークロード |
|---|---|---|---|
| **Block Volume** | iSCSI / 準仮想化生ディスク | クラスタ対応ファイルシステムが必要 | OS ブートボリューム、Oracle/PostgreSQL データベース、低遅延ディスク |
| **File Storage** | NFSv3 (POSIX ディレクトリ) | 数千ホスト間で組み込み対応 | 共有ホームディレクトリ、OKE 永続ボリューム、メディア/ERP 共有マウント |
| **Object Storage** | HTTPS REST API / SDK / S3 互換 | 無制限の HTTP クライアント間で組み込み対応 | バックアップ、静的 Web アセット、データレイク、ログ、非構造化メディア |

## Object Storage のライフサイクル、PAR、バージョニング、および WORM 保持

ペタバイト規模のオブジェクトを手作業で管理することは不可能です。OCI Object Storage には組み込みのガバナンスおよび自動化制御が備わっています。

1. **Object Lifecycle Management (OLM)**: オブジェクトの経過日数 (最終変更日からの経過日数) および任意のプレフィックスフィルタに基づいて、階層の移行と削除を自動化します。たとえば 1 つのライフサイクルポリシーで、`logs/` オブジェクトを 30 日後に Standard から **Infrequent Access** へ移行し、90 日後に **Archive** へ移行し、365 日後に削除し、7 日後に未完了のマルチパートアップロードを中止できます。
2. **Pre-Authenticated Requests (PAR)**: **OCI IAM ユーザーを作成したりバケットを公開したりすることなく**、特定のオブジェクト、プレフィックス、またはバケットに対する一時的な読み取り、書き込み、または一覧表示アクセスを外部ユーザーやスクリプトへ許可する、期限付きの秘密 HTTPS URL を生成します。PAR の有効期限が切れるか取り消されると、アクセスは即座に終了します。
3. **Object Versioning**: オブジェクトが上書きまたは削除されるたびに以前のバージョンを保持し、誤削除やアプリケーションのバグからの復旧を可能にします。
4. **Retention Rules (WORM)**: **Write-Once-Read-Many (WORM)** のイミュータビリティを強制し、保持期間が満了するまで保護されたオブジェクトを上書きまたは削除できないようにします。保持ルールが (14 日間のロック遅延を経て) **ロック**されると、テナンシ管理者であっても Oracle Support であっても、保護期間を短縮したり早期に解除したりすることはできません。
5. **Object Storage Replication**: ディザスタリカバリのために、新規書き込みまたは削除されたオブジェクトをソースバケットから別の OCI リージョンにある読み取り専用デスティネーションバケットへ非同期レプリケーションします。

## Block Volume のバックアップ、クローン、およびクロスリージョン・レプリケーション

**Block Volume** および **Boot Volume** の保護は、次の 3 つの異なる操作に基づきます。

- **Block Volume Backups**: (**ボリュームをホストする Availability Domain とは切り離された) OCI Object Storage にリージョナル保存**されるポイントインタイムスナップショットを作成します。手動バックアップを実行するか、自動的な日次・週次・月次・年次保持のための **Backup Policies** (Bronze、Silver、Gold、またはカスタムスケジュール) をアタッチできます。バックアップは Object Storage にリージョナル保存されるため、`AD-1` で取得したバックアップを `AD-2` へリストアしたり、DR 用に別のリージョンへコピーしたりできます。
- **Volume Clones**: フルコピーの完了を待たずに、**同じ Availability Domain** 内で Block Volume の即座に書き込み可能なポイントインタイムコピーを作成します (本番環境からテスト用データベースのコピーを立ち上げる用途に最適です)。
- **クロスリージョン非同期レプリケーション**: スケジュールに従って Block Volume をスタンバイリージョンへ継続的にレプリケーションし、フェイルオーバーインスタンスが定期的な手動バックアップコピーよりも低い RPO で複製済みディスクを迅速にアタッチできるようにします。

:::exam-lens バックアップ、クローン、およびクロスリージョン・レプリケーションの違い
次の 3 つの Block Volume 操作を明確に区別してください。
- **同じ Availability Domain 内に書き込み可能なテストコピーがすぐ必要** -> **Volume Clone**。
- **別の AD へリストアできるようリージョナル Object Storage に保存されるバックアップが必要** -> **Block Volume Backup**。
- **低 RPO の DR のために別のリージョンへ継続的な自動ディスク同期が必要** -> **Cross-Region Replication**。
:::

## 対話型判断ラボ: OCI ストレージとガバナンス機能の選定

以下の判断ラボにある 3 つのエンタープライズストレージチケットを進め、各シナリオに最適な OCI サービスまたは機能を選択してください。

```oca-lab
{
  "id": "ocif-l-2-3b-storage-decision-branch",
  "type": "branch",
  "title": "ワークロード要件に合った OCI ストレージおよびライフサイクルツールの選定",
  "prompt": "3 つの運用チケットを確認し、それぞれの要件を過不足なく満たす OCI ストレージサービスまたは機能を選択してください。",
  "trademark": "Oracle Cloud Infrastructure のドキュメントに基づくローカル演習例です。Oracle および Oracle Cloud Infrastructure は、Oracle および/またはその関連会社の商標または登録商標です。OpenCert Academy は Oracle との提携関係になく、推奨も受けていません。",
  "start": "s1",
  "nodes": {
    "s1": {
      "prompt": "チケット 1: VCN 内の 40 台の Linux レンダーノードが、共有プロジェクトアセットを読み書きするために NFS 経由で同じ階層型 POSIX ディレクトリを同時にマウントする必要があります。",
      "choices": [
        {
          "label": "OCI File Storage をプロビジョニングし、Mount Target 経由でマウントする",
          "next": "s2",
          "verdict": "best",
          "outcome": "全ノード間で共有される POSIX NFSv3 ファイルシステム",
          "explain": "OCI File Storage は、数千の同時クライアント向けに弾力的にスケールする標準的な共有 NFSv3 ディレクトリツリーを提供します。"
        },
        {
          "label": "1 つの Block Volume を ext4 で 40 台すべての VM にアタッチする",
          "next": "s2",
          "verdict": "avoid",
          "outcome": "クラスタロックなしでは標準ファイルシステムが破損する",
          "explain": "ext4 のような標準ファイルシステムでは、40 台の書き込みノード間で 1 つのブロックデバイスを安全に共有できません。File Storage はマルチホスト POSIX ファイル共有をネイティブに処理します。"
        },
        {
          "label": "Object Storage バケットを作成し、REST API 経由でアクセスする",
          "next": "s2",
          "verdict": "avoid",
          "outcome": "ネイティブな POSIX ディレクトリ階層と NFS ロックが欠けている",
          "explain": "Object Storage は共有 POSIX NFS ディレクトリマウントではなく、HTTP Key-Value オブジェクトストアです。"
        }
      ]
    },
    "s2": {
      "prompt": "チケット 2: OCI アカウントを持たない外部監査パートナーが、プライベートな Object Storage バケットに保存された 5 つの PDF レポートに対する 48 時間のダウンロードアクセスを必要としています。",
      "choices": [
        {
          "label": "対象プレフィックスにスコープを限定し、48 時間の有効期限を設定した Pre-Authenticated Request (PAR) を作成する",
          "next": "s3",
          "verdict": "best",
          "outcome": "バケットを公開せずに行える期限付き・キーレスのアクセス",
          "explain": "PAR は IAM アカウントを作成したりバケットを公開に切り替えたりすることなく、スコープ限定の一時的な HTTPS アクセスを付与します。"
        },
        {
          "label": "2 日間だけバケットの公開設定を Public に切り替える",
          "next": "s3",
          "verdict": "avoid",
          "outcome": "バケット内の全コンテンツがインターネット全体に公開される",
          "explain": "パブリックバケットは特定ファイルへのアクセス制限ではなく、バケット内のすべてのオブジェクトへの未認証アクセスを許可してしまいます。"
        },
        {
          "label": "5 つのファイルを Block Volume バックアップへ移動する",
          "next": "s3",
          "verdict": "avoid",
          "outcome": "HTTPS リンク経由で外部からダウンロードできない",
          "explain": "Block Volume バックアップはパートナーと共有できるダウンロード手段ではなく、内部ボリュームのスナップショットです。"
        }
      ]
    },
    "s3": {
      "prompt": "チケット 3: コンプライアンス要件により、ログオブジェクトを 90 日後に Standard から Archive へ自動移動し、7 年後に完全削除する必要があります。",
      "choices": [
        {
          "label": "バケットに Object Lifecycle Management ポリシーを構成する",
          "verdict": "best",
          "outcome": "経過日数に基づく自動階層移行と有効期限削除",
          "explain": "Object Lifecycle Management は、オブジェクトを Infrequent Access や Archive へ移動したり、期限切れオブジェクトを削除したりする処理を自動化します。"
        },
        {
          "label": "Object Storage Auto-Tiering を有効にする",
          "verdict": "avoid",
          "outcome": "Standard と Infrequent Access の間しか移動せず、Archive や削除は行わない",
          "explain": "Auto-Tiering は読み取り頻度に基づいて Standard と Infrequent Access の間を最適化しますが、スケジュールに応じたアーカイブや削除は行いません。"
        },
        {
          "label": "Block Volume Silver Backup Policy を作成する",
          "verdict": "avoid",
          "outcome": "Object Storage バケットではなく Block Volume に適用される機能である",
          "explain": "Backup Policy は Object Storage のオブジェクト階層を管理するものではなく、Block Volume と Boot Volume のスナップショットをスケジュールします。"
        }
      ]
    }
  }
}
```

:::predict あなたのチームは監査用バケットに **Retention Rule** を有効化し、構成を確認したうえで恒久的にロックしました。6 カ月後、管理者が空き容量を確保するために古いファイルを前倒しで削除したいと要望してきました。テナンシ管理者はロック済みの保持ルールを削除したり、その保持期間を短縮したりできますか。
いいえ、できません。Retention Rule が一度**ロック**され (かつ 14 日間のロック確認遅延期間が経過する) と、変更不可となります。テナンシ管理者であっても Oracle Support であっても、ルールを削除したり保持期間を短縮したりすることはできず、厳格な規制上の WORM コンプライアンスが保証されます。
:::

:::warning 適切な OCI ストレージサービスの明確な選び分け
- **Auto-Tiering と Lifecycle Management**: Auto-Tiering はオブジェクトを **Standard と Infrequent Access** の間のみで自動移動し、**Archive** への移動や削除は行いません。Archive への移行や自動削除が必要な場合は **Object Lifecycle Management** を使用してください。
- **Volume Clone と Backup**: **Clone** は同じ Availability Domain 内にとどまり、別のバックアップリストア手順を必要としません。一方、**Backup** は Object Storage にリージョナル保存されるため、別の AD へリストアしたりリージョン間コピーを行ったりできます。
:::

生ディスクのワークロードを **Block Volume** に、共有 POSIX ディレクトリを **File Storage** に、非構造化 Web データやバックアップオブジェクトをライフサイクルルールおよび PAR を備えた **Object Storage** に対応付けることで、すべてのデータセットを最もシンプルかつ経済的な OCI 階層へ配置できます。
