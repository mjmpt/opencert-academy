---
id: ocif-l-3.2b
exam: oracle-1z0-1085-26
lang: ja
title: "WAF、Bastion、DDoS 保護、およびネットワークセキュリティ体制"
summary: "OCI Web Application Firewall (WAF)、プライベートホストアクセス向けの OCI Bastion、レイヤー 3/4 DDoS 保護、Network Firewall、および Vulnerability Scanning を理解します。"
---

:::brief エッジおよびリモートアクセス強化チケット
OCI Load Balancer の背後にホストされた公開小売チェックアウトサイトで、最近 `/login` を狙った自動クレデンシャルスタッフィングボットが観測されました。一方、運用エンジニアは依然として固定 SSH キーを持つ長期稼働のパブリック踏み台サーバー経由で、プライベートなバックエンドデータベース VM に接続しています。セキュリティ責任者は、Load Balancer でレイヤー 7 の Web 攻撃をブロックし、恒久的なパブリック SSH 踏み台ホストを完全に廃止したいと考えています。
:::

## OCI Web Application Firewall (WAF)

Security List や Network Security Group などのネットワークファイアウォールは、**IP アドレス、プロトコル、および TCP/UDP ポート** (レイヤー 3 および 4) を検査します。ポート 443 に到着した HTTPS リクエストに SQL インジェクションのペイロード、クロスサイトスクリプティング (XSS) の試み、あるいは `/login` を氾濫させるボットが含まれているかどうかは判別できません。

**OCI Web Application Firewall (WAF)** は、**HTTP および HTTPS アプリケーショントラフィック (レイヤー 7)** を検査し、公開および内部 Web アプリケーションを悪意ある Web トラフィックから保護します。

- **デプロイ配置**: WAF ポリシーを **OCI Load Balancer** (VCN 内のリージョナル適用) に直接アタッチするか、**Edge** (グローバルな公開エンドポイント向けに OCI エッジノードと統合) で構成できます。
- **保護ルール**: **OWASP Top 10** の脅威シグネチャ (SQL インジェクション、XSS、リモートコード実行)、**レート制限** (悪質なクライアントやボットのスロットリング)、**アクセス制御** (国別ジオロケーション、IP アドレス、HTTP ヘッダやパスによる許可/ブロック)、および**ボット管理**を適用します。
- **適用モード**: 正規ユーザーをブロックせずにチューニングを行うためにログ記録のみを行う **Detect (検出)** モード、または悪意あるリクエストを能動的にドロップまたはリダイレクトする **Block / Redirect (ブロック / リダイレクト)** モードでルールを実行できます。

## OCI DDoS Protection と OCI Network Firewall

レイヤー 7 の Web 検査に加えて、OCI はレイヤー 3、4、および 7 でネットワーク境界を保護します。

- **常時稼働のレイヤー 3/4 DDoS Protection**: すべての OCI パブリック IP アドレス、Load Balancer、および Edge DNS エンドポイントには、追加費用なしで自動のボリューム型分散サービス拒否 (DDoS) 緩和がレイヤー 3 およびレイヤー 4 で組み込まれており、VCN が飽和する前に SYN フラッド、UDP リフレクションフラッド、不正パケットをブロックします。
- **OCI Network Firewall**: OCI 内で Palo Alto Networks 社の技術を活用したマネージド型の次世代レイヤー 7 ステートフルファイアウォールサービスです。基本的な Security List や NSG のポートフィルタリングを超えて、VCN 内の東西 (east-west) または南北 (north-south) トラフィックに対してディープパケットインスペクション (DPI)、TLS 復号と検査、URL フィルタリング、または侵入検知・防御 (IDS/IPS) が企業コンプライアンス上必要な場合に VCN 内へデプロイします。

| ネットワークセキュリティサービス | 検査する OSI 層 | 解決する主な課題 | デプロイ場所 |
|---|---|---|---|
| **Security Lists & NSGs** | レイヤー 3/4 (IP、ポート、プロトコル) | VCN 内の仮想ファイアウォールフィルタリング | サブネット (Security Lists) / VNIC (NSGs) |
| **OCI DDoS Protection** | レイヤー 3/4 (ボリューム型フラッド) | SYN/UDP フラッドを自動的に吸収 | OCI パブリックエッジ全体で常時有効 |
| **OCI Web Application Firewall (WAF)** | レイヤー 7 (HTTP/HTTPS) | SQLi、XSS、ボット、レート乱用、地域制限をブロック | OCI Load Balancer または Edge エンドポイント |
| **OCI Network Firewall** | レイヤー 3 から 7 (NGFW / IDS/IPS) | ディープパケットインスペクション、FQDN/URL フィルタリング、脅威防御 | VCN 内の専用サブネット (DRG/IGW/NAT ルーティング) |

:::exam-lens Security Lists/NSGs、WAF、Network Firewall の選択基準
`ocif-3.2` の問題では、説明されている攻撃やフィルタの種類に注目してください。
- **外部 IP からのポート 22 をブロック**する、または **Load Balancer の VNIC からのみポート 8080 を許可**する → **Security List または Network Security Group (NSG)**。
- **SQL インジェクション、クロスサイトスクリプティング (XSS)、HTTP ボットフラッド、または URL パスや国別のリクエストをブロック**する → **OCI Web Application Firewall (WAF)**。
- **IDS/IPS や FQDN フィルタリングを用いて暗号化された東西トラフィックまたはアウトバウンド VCN トラフィックを検査**する → **OCI Network Firewall**。
:::

## OCI Bastion: パブリック IP ゼロでのプライベートホスト管理

従来のクラウド環境では、管理者がプライベートサブネットへ中継接続できるよう、SSH ポートを開放してパブリックサブネットに配置した「踏み台サーバー (jump box)」(ハードニング済み Compute VM) を運用することがよくありました。しかし、踏み台サーバー自体にも OS パッチ適用、SSH キー管理、パブリック IP の露出という負担が残ります。

**OCI Bastion** は、独自のパブリック踏み台ホストを維持する必要をなくします。これは、**パブリック IP アドレスを持たない**プライベートサブネット内のターゲットリソース (Compute VM、Autonomous Database、OKE コントロールプレーン、MySQL HeatWave インスタンスなど) に対して、**制限された時間限定の (エフェメラルな) SSH およびポートフォワーディングアクセス**を提供する**マネージドかつサーバーレスのサービス**です。

- **ターゲットホスト上のパブリック IP ゼロ**: ターゲット VM は完全にプライベートサブネット内に留まり、受信 SSH のための Internet Gateway ルートを必要としません。
- **IAM 認証かつ時間制限付きのセッション**: 認可された IAM ユーザーまたはグループのみが Bastion セッションを開始でき、すべてのセッションに厳格な最大生存時間 (TTL、最大 3 時間) が設定されます。
- **2 種類の主なセッションタイプ**:
  1. **Managed SSH Session**: サポートされている Linux インスタンス上の **Oracle Cloud Agent** Bastion プラグイン経由で接続します (セッション作成時に指定する一時的な SSH キーペアを使用)。
  2. **SSH Port Forwarding (Tunneling) Session**: ローカル PC 上のポートを Bastion 経由で VCN 内のプライベート IP とポートへ転送します (たとえば Windows VM への RDP ポート 3389、データベースポート 1521、または内部 Web ダッシュボードの転送)。
- **完全な監査証跡**: すべてのセッション作成、送信元クライアント CIDR 許可リスト、および接続ウィンドウが **OCI Audit** に記録されます。

## 補完的なセキュリティ可視性: Scanning、OS Management、Audit

運用体制向けの OCI セキュリティサービス群を補完する機能は以下のとおりです。

- **OCI Vulnerability Scanning Service (VSS)**: Compute インスタンスの OS パッケージ、開放ポート、および OCIR コンテナイメージを定期的にスキャンして既知の Common Vulnerabilities and Exposures (CVEs) と CIS ベンチマークからの逸脱を検出し、優先度付けされた修復ガイダンスを OCI コンソールと Cloud Guard 内に直接報告します。VSS はホストスキャンレシピを使用し、Oracle Cloud Agent 経由で本番 CPU 予算に影響を与えずに軽量なエージェントチェックを実行し、重大な CVE を明確な重大度評価とともに提示します。
- **OS Management Hub**: OCI Compute VM (Oracle Linux、Ubuntu、Windows) だけでなくハイブリッドのオンプレミスサーバー全体にわたって OS パッチ管理、パッケージ更新、およびコンプライアンスレポートを一元化します。運用チームは開発、ステージング、本番のホストグループごとにメンテナンスウィンドウをスケジュールし、手動の SSH ループなしで重要なカーネル修正を体系的に展開できます。
- **OCI Certificates**: プライベート認証局 (CAs) および TLS/SSL 証明書を管理し、OCI Load Balancer や API Gateway 向けの証明書発行と更新を自動化して、HTTPS 証明書の期限切れによる突然のチェックアウト障害を防ぎます。
- **OCI Zero Trust Packet Routing (ZPR)** と **VCN Flow Logs**: VCN Flow Logs はフォレンジック調査向けに VNIC インターフェースで許可および拒否されたネットワークフローを記録し、ZPR は変動する IP アドレスに依存せずセキュリティ属性を用いたインテントベースのネットワークアクセスポリシーの強制を可能にします。

:::predict 運用エンジニアが、パブリック IP アドレスを持たないプライベートサブネット上の Windows Server VM をトラブルシューティングするため、一時的な RDP アクセス (TCP ポート 3389) を必要としています。同社にはまだ VPN や FastConnect 回線がありません。エンジニアはどの OCI サービスとセッションモードを使用すべきですか。
**OCI Bastion** と **SSH Port Forwarding セッション**を使用します。Managed SSH セッションは SSH を使用する Linux ホストを対象としているため、SSH Port Forwarding を用いることで、RDP をインターネットへ公開したり踏み台サーバーを構築したりすることなく、エンジニアのワークステーションから Bastion サービス経由でプライベート Windows VM の IP へ TCP 3389 を安全にトンネリングできます。
:::

:::warning 境界および Bastion におけるよくある落とし穴
- **WAF が非 HTTP プロトコルを保護すると想定すること**: OCI WAF は HTTP/HTTPS トラフィックのみを検査します。SSH、データベースプロトコル、カスタムバイナリストリームなどの非 Web TCP/UDP ポートには、Network Security Groups、Security Lists、または OCI Network Firewall を使用してください。
- **Bastion のクライアント CIDR 許可リストに `0.0.0.0/0` を残すこと**: Bastion リソースを作成する際は、Bastion セッションエンドポイントをインターネット全体へ開放するのではなく、許可するクライアント CIDR ブロックを自社のオフィスや VPN エグレス IP に制限してください。
- **ターゲット Linux VM で Bastion プラグインの有効化を忘れること**: Managed SSH セッションでは、ターゲット Compute インスタンス上で Oracle Cloud Agent の **Bastion プラグイン**が有効かつ稼働中である必要があり、さらにインスタンスの NSG/Security List が Bastion サブネットからのインバウンド SSH を許可している必要があります。
:::

小売チェックアウトのチケットに戻ると、OWASP ルールとレート制限ルールを設定した **OCI Web Application Firewall** を Load Balancer にアタッチすることでレイヤー 7 のクレデンシャルスタッフィングと SQL インジェクションを阻止でき、固定踏み台ホストを **OCI Bastion** に置き換えることでプライベート層全体の恒久的なパブリック SSH 公開を排除できます。
