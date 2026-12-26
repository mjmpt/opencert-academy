---
id: az700-l-security-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-security-1
lang: ja
title: Azure ネットワーク セキュリティ制御の適用とトラブルシューティング
summary: NSG と ASG でワークロードのトラフィックをフィルターし、IP フロー検証で判定を診断し、Bastion と VNet Manager のセキュリティ機能を適切に選択します。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/network-security-groups-overview
  title: Azure network security groups overview (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - A network security group contains security rules
  - lower numbers have higher priority
  - Rules are processed in priority order
- url: https://learn.microsoft.com/en-us/azure/virtual-network/application-security-groups
  title: Application security groups (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - network interfaces assigned to an application security group
  - group virtual machines and define network security policies based on those groups
- url: https://learn.microsoft.com/en-us/azure/network-watcher/diagnose-vm-network-traffic-filtering-problem
  title: Diagnose a virtual machine network traffic filtering problem (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - Using the IP flow verify results, you determine the security rule
  - effective security rules for a network interface to determine
- url: https://learn.microsoft.com/en-us/azure/bastion/bastion-overview
  title: What is Azure Bastion? (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - supports all VMs in the virtual network using private IP addresses
  - your virtual machines don't need a public IP address
- url: https://learn.microsoft.com/en-us/azure/network-watcher/vnet-flow-logs-manage
  title: Manage Virtual Network Flow Logs (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - Create a flow log for your virtual network, subnet, or network interface
  - This flow log is saved in an Azure storage account
- url: https://learn.microsoft.com/en-us/azure/network-watcher/vnet-flow-logs-overview
  title: Virtual Network Flow Logs overview (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - log information about IP traffic flowing through a virtual network
  - Virtual network flow logs are a feature of Azure Network Watcher
- url: https://learn.microsoft.com/en-us/azure/virtual-network-manager/concept-security-admins
  title: Security admin rules in Azure Virtual Network Manager (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - security admin rules have a higher priority than NSGs
  - are evaluated before NSG rules
  - traffic evaluation terminates after the security admin rule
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
あるソフトウェア企業は、複数の Azure 仮想ネットワークに 3 層のアプリケーションを展開しています。新しいデプロイでは、Web 仮想マシンと API 仮想マシンが異なるサブネットに配置され、ネットワーク セキュリティ グループの変更後に API の正常性チェックが失敗しました。また、セキュリティ チームは、管理者がパブリックな管理ポートを開放せずに Linux マシンと Windows マシンへ接続できるようにしたいと考えています。ブロックしているルールを特定し、トラフィック ポリシーを修正して、ローカルおよび中央で適用される制御を説明する必要があります。
:::

## 知っておくべきこと

### ネットワーク セキュリティ グループはフローをフィルターする

ネットワーク セキュリティ グループ (NSG) には、受信および送信のセキュリティ規則が含まれます。規則は、送信元、宛先、プロトコル、ポート範囲、方向、アクセス アクションなどのトラフィック特性に一致します。優先度によって評価順序が決まります。数値が小さい優先度ほど先に評価されます。一致する規則によってアクションが決まると、それ以降の規則でそのアクションを上書きすることはできません。そのため、より広範な拒否規則の後に配置された限定的な許可規則には、到達できない場合があります。

Azure は NSG に既定の規則を提供します。優先度が先に評価されるカスタム規則は、これらの既定規則より優先されます。リソース内のカスタム エントリだけでなく、有効な規則セット全体を確認してください。NSG はサブネットとネットワーク インターフェイスに関連付けられます。両方のレベルが適用される場合、トラフィックは各地点で該当する制御を通過する必要があります。一方のレベルでの許可によって、もう一方のレベルでの拒否が取り消されることはありません。

フローを確認する際は、ステートフルな動作が重要です。受信接続が許可されると、その接続の応答トラフィックは確立済みフローの一部として処理されます。逆方向のすべてのトラフィックに広範な受信規則が必要だと推測しないでください。逆方向から開始される新しい接続については、その方向の規則を個別に評価します。

### アプリケーション セキュリティ グループで規則をロールに対応させる

アプリケーション セキュリティ グループ (ASG) を使うと、NSG 規則で仮想マシンのネットワーク インターフェイスをアプリケーション ロールによって参照できます。複数の規則で変化するプライベート IP アドレスを繰り返し指定する代わりに、インターフェイスを `asg-web` や `asg-api` などのグループに配置し、サポートされている規則でそれらのグループを送信元または宛先として使用します。規則では、Web ワークロードから API ワークロードへアプリケーション ポートで接続できるようにしつつ、その他の受信トラフィックは拒否する設定を表現できます。

ASG 自体はファイアウォールではありません。NSG 規則で使用するグループ参照です。変化したりスケールアウトしたりするワークロードのポリシーを簡素化できますが、ネットワーク インターフェイスと規則には引き続き正しい構成が必要です。インターフェイスが意図した ASG に関連付けられていること、規則の方向と宛先ポートが正しいことを確認してください。

デプロイでは、NSG を作成し、承認済みの受信または送信規則を追加してから、意図したサブネットまたはネットワーク インターフェイスに NSG を関連付けます。ネットワーク インターフェイスを ASG に追加するのは、そのインターフェイスがグループ内の既存のインターフェイスと同じ仮想ネットワークに属する場合に限ります。その後、NSG 規則でグループを参照します。規則の関連付けとインターフェイスのメンバーシップの両方を確認してください。正しく記述された規則でも、その適用範囲外にある VM や、参照先の ASG に属していない VM には影響しません。

### 規則を変更する前に診断する

Network Watcher の IP フロー検証では、特定の VM に適用される有効なネットワーク セキュリティ構成に対して、5 タプル形式のフローを評価します。方向、プロトコル、ローカル アドレスとリモート アドレス、ポートを指定します。結果には、テスト対象のトラフィックが許可されたか拒否されたかと、その原因となった規則が示されます。これは指定した VM とフローに対する、その時点での診断です。アプリケーションの正常性、名前解決の成功、リスニング プロセスの存在を証明するものではありません。

有効なセキュリティ規則には、関連する NSG と既定の規則を Azure が組み合わせた後に、ネットワーク インターフェイスへ適用される規則が表示されます。規則セット全体を確認する必要があるときに使用します。Network Watcher の接続トラブルシューティングは、より広範な到達性の診断に役立ちます。継続的なトラフィック記録には、仮想ネットワーク フロー ログを使用します。対象として仮想ネットワーク、サブネット、ネットワーク インターフェイスを指定でき、記録の保存先としてストレージ アカウントを選択できます。ログを有効にするには、Microsoft.Insights リソース プロバイダーを登録しておく必要があります。フロー レコードには、予期しないフローや拒否されたフローの特定に役立つネットワーク トラフィックの事実と評価情報が記録されます。時刻、送信元と宛先のアドレス、ポート、プロトコル、方向、判定の状況を合わせて解釈してください。レコードは傾向の調査や観測されたトラフィックの確認に使用し、現在の NSG 判定を IP フロー検証でテストする代わりにはしないでください。

ポータルでの手順は、Network Watcher、Logs、Flow logs、Create の順です。ログの種類として Virtual network を選び、対象を指定し、ストレージ アカウントを選択します。利用できる場合は保持期間を設定し、内容を確認して作成します。NSG フロー ログは 2027 年 9 月 30 日に廃止される予定です。Microsoft は仮想ネットワーク フロー ログへの移行を案内しているため、監視要件を満たす新しい設計では、現在の VNet フロー ログ機能を使用してください。

### Bastion で管理者のアクセス経路を変える

Azure Bastion は、仮想マシンのプライベート IP アドレスを使ったブラウザーまたはネイティブ クライアントからのアクセスを提供します。管理者は Bastion サービスに接続し、そこから仮想ネットワーク内の対象 VM に到達します。これにより、各 VM にパブリック IP を割り当てたり、SSH や RDP をインターネットに直接公開したりする必要がなくなります。VM の NSG とルーティングでは、意図した Bastion から VM への管理フローを引き続き許可する必要があります。Bastion を使用しても、最小権限の ID、適切な認可、安全なワークロード構成が不要になるわけではありません。

各役割を明確にしてください。Bastion は管理者向けの接続サービスであり、汎用アプリケーション ロード バランサーでも NSG の代替でもありません。管理者に制御されたアクセス経路を提供します。ネットワーク フローの制御には NSG を使用し、誰が Bastion セッションを開始できるかの判断には ID 制御を使用します。

### VNet Manager のセキュリティ管理規則で中央ポリシーを適用する

Azure Virtual Network Manager は、選択したネットワーク グループ全体にセキュリティ管理規則を適用できます。これらの規則は NSG 規則より先に評価され、Allow、Always Allow、Deny のアクションをサポートします。Deny は NSG の評価前にフローを停止します。Always Allow はフローを許可し、それ以降の NSG 評価を停止します。Allow はトラフィックを NSG の評価に渡すため、NSG で拒否される場合があります。これらの規則は、管理対象のネットワーク範囲全体に中央で適用するためのものです。ワークロード固有のフィルターには、引き続き NSG が役立ちます。中央の規則がフローを拒否した場合、ローカルの NSG 許可規則でそのフローを成功させることはできません。

| 必要なこと | 主な制御 | 評価または提供される内容 | 診断の手掛かり |
| --- | --- | --- | --- |
| ワークロード層間のポートを許可する | NSG、必要に応じて ASG | フローの特性とアプリケーション ロール グループ | IP フロー検証で一致する規則を特定する |
| 層間の規則で VM の IP アドレス一覧を管理しない | NSG 規則から参照する ASG | アプリケーション グループへのネットワーク インターフェイスの所属 | ASG のメンバーシップと有効な規則を調べる |
| 管理対象の仮想ネットワーク全体で中央拒否を適用する | VNet Manager のセキュリティ管理規則 | NSG 評価前の中央ポリシー | 管理規則の範囲とアクションを確認する |
| VM への管理者アクセスを保護する | Azure Bastion と VM のネットワーク制御 | VM のプライベート アドレスへのセッション経路 | Bastion の構成と VM 側の規則を確認する |
| VM インターフェイスに適用された規則を調べる | 有効なセキュリティ規則 | 該当する NSG の規則を組み合わせた結果 | 有効な規則一覧を想定される関連付けと比較する |

## 実際の動作

`vm-web-01` の `10.20.1.4` から `vm-api-01` の `10.20.2.5` に TCP 8443 で接続する必要があるとします。NSG ポリシーでは、この特定のフローを許可し、無関係な受信トラフィックを拒否する必要があります。編集する前に、NSG が API サブネット、API NIC、またはその両方に適用されているかを特定します。API NIC の有効な規則を調べ、そのネットワーク グループを対象とする VNet Manager のセキュリティ管理規則を記録します。

ポータルで Network Watcher を開き、IP flow verify を選択します。API 仮想マシンとそのネットワーク インターフェイスを選択し、方向に inbound、プロトコルに TCP、ローカル IP に `10.20.2.5`、ローカル ポートに `8443`、リモート IP に `10.20.1.4`、クライアント ソース ポートにテストで使用するポートを入力します。結果には、フローを許可または拒否した規則が表示されます。拒否規則が示された場合は、その規則の優先度と適用範囲を、承認済みの Web から API への接続要件と比較します。プローブを成功させるためだけに、`VirtualNetwork` または `Internet` からの広範な許可規則を追加しないでください。

NSG 規則では ASG を使って層間の関係を表現できます。たとえば、API 側の受信規則で、送信元に `asg-web`、宛先に `asg-api`、プロトコルに TCP、宛先ポートに 8443 を設定できます。インターフェイスはこれらのグループのメンバーである必要があります。規則で明示的なアドレスを使う場合は、アドレス変更の管理方法を文書化してください。組織のポリシーに従い、その他すべての送信元に対する拒否の方針を別途維持します。

承認済みの規則変更後、同じタプルで IP フロー検証を再実行します。その後、実際のアプリケーション経路をテストします。DNS が API 名を意図したアドレスに解決すること、API プロセスが 8443 でリッスンしていること、ホスト ファイアウォールとアプリケーション認可が要求を許可することを確認します。IP フロー検証が回答するのは、入力に対する Azure ネットワーク セキュリティの評価だけです。サービスが正常であることは確認しません。

管理セッションには、対象の仮想ネットワーク設計で Azure Bastion をデプロイするか、既存のものを使用します。ユーザーは VM を選び、そのプライベート アドレスを使って Bastion 経由で接続します。Bastion 経由の経路と運用上のアクセス要件を確認してから、不要なパブリック IP とインターネットからの直接管理規則を削除します。VNet Manager が管理フローに常時拒否規則を適用する場合は、VM の NSG を調整する前に中央ポリシーを確認します。先に評価される中央拒否をローカル NSG の変更で上書きすることはできません。

### 規律あるトラブルシューティングの手順

1. 失敗しているアプリケーション フローについて、送信元と宛先のアドレス、プロトコル、ポート、方向を確認します。
2. 対象 VM に対して IP フロー検証を実行し、表示された規則名とアクションを記録します。
3. 有効なセキュリティ規則と、サブネットおよび NIC の両方に対する NSG の関連付けを調べます。
4. NSG 規則より先に適用される VNet Manager のセキュリティ管理規則があるかを確認します。
5. 承認済みの通信要件と競合する規則だけを変更します。
6. 正確なフローを再テストしてから、DNS、ルーティング、ホスト ファイアウォール、リスナー、アプリケーション認可を検証します。

この順序に従うと、実際の接続に沿って診断できます。また、無関係なトラフィック向けの規則を追加したり、ネットワークの許可判定をアプリケーションの正常性と混同したりすることを避けられます。

:::predict IP flow verify では API フローが NSG に許可されていますが、パケットはサービスに届きません。VNet は一元管理されたセキュリティ規則を持つネットワーク グループに属しています。NSG を編集する前に、エンジニアは何を調べるべきですか。
該当する VNet Manager のセキュリティ管理者規則の範囲と動作を確認し、API インターフェイスの有効なセキュリティ規則を意図したフローと比較します。一元管理された拒否規則は NSG より先に評価されるため、ローカルの許可規則では上書きできません。セキュリティ評価でフローが許可されている場合は、経路、ホスト ファイアウォール、リスナー、アプリケーションの順に確認します。広範な NSG 規則を追加せず、正確なタプルと結果を保存します。
:::

:::warning よくある落とし穴
- **優先度の順序を逆に読む。** 数値が小さい NSG 優先度ほど先に評価されます。新しい規則を挿入する前に、有効な規則の順序を確認してください。
- **1 つの NSG しか見ない。** サブネットと NIC の関連付けは両方ともフローに影響することがあります。対象インターフェイスの有効な規則を確認してください。
- **ASG を単独のファイアウォールとして扱う。** ASG は規則用のアプリケーション グループ参照を提供するだけです。ASG を使用する NSG 規則を作成または更新してください。
- **IP フロー検証でアプリケーションがテストされると思い込む。** 指定したフローに対する Azure のセキュリティ判定を確認します。DNS、ルーティング、ホスト ファイアウォール、サービスの正常性は個別に検証してください。
- **利便性のために SSH や RDP をインターネットに公開する。** Bastion または承認済みのプライベート管理経路を優先し、必要なフローだけを残してください。
- **NSG の許可規則で中央ポリシーを上書きしようとする。** VNet Manager のセキュリティ管理規則は NSG より先に評価されます。その適用範囲とアクションを確認してください。
- **廃止予定の NSG フロー ログを前提に新しいテレメトリを設計する。** 2027 年 9 月 30 日の廃止予定を確認し、新しい設計では VNet フロー ログを評価してください。
:::

:::exam-lens 試験のポイント
- 方向、アドレス、プロトコル、ポート、優先度から、フローに一致する NSG 規則を判断する。
- ASG を使い、すべての VM アドレスを固定で記述せずにワークロード間の関係を表現する。
- IP フロー検証と有効なセキュリティ規則を解釈し、アプリケーションの正常性テストとして扱わない。
- VM の管理アクセスを直接パブリックに公開せずに提供する手段として Bastion を選択する。
- VNet Manager のセキュリティ管理規則は NSG 規則より先に評価されることを認識する。
- 監視機能を選択する際に、NSG フロー ログの廃止予定を考慮する。
:::

## 要約

- NSG は、優先度付き規則を使用して受信および送信ネットワーク フローをフィルターします。
- ASG を使うと、NSG 規則でネットワーク インターフェイスをアプリケーション ロールによって参照できます。
- IP フロー検証は、テスト対象のフローに一致する許可または拒否規則を特定します。
- 有効な規則を確認すると、ネットワーク インターフェイスに適用される NSG ポリシーがわかります。
- Bastion は、VM のプライベート アドレスへの管理者接続を提供します。
- VNet Manager のセキュリティ管理規則は、NSG より先に中央で適用されます。
- NSG フロー ログには、2027 年 9 月 30 日という廃止予定日が公表されています。
