---
id: aplus-l-2-1.6
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-1.6]
lang: ja
title: "Windowsクライアントのネットワーキング：ドメイン、共有、ドライブ割り当て、VPN、プロキシ"
summary: "Windows PCをドメインまたはワークグループへ参加させる方法、フォルダやプリンターの共有、ネットワークドライブの割り当て、静的IPとDNSの設定、VPNとプロキシの構成、適切なネットワークプロファイルとファイアウォール設定の選び方を学びます。"
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-server/identity/ad-ds/get-started/virtual-dc/active-directory-domain-services-overview
    title: "Active Directory Domain Services overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["active directory"]
  - url: https://learn.microsoft.com/en-us/windows-server/storage/file-server/file-server-smb-overview
    title: "SMB overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["smb"]
  - url: https://learn.microsoft.com/en-us/windows/security/operating-system-security/network-security/windows-firewall/
    title: "Windows Firewall overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["windows firewall"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief シナリオ
歯科グループが8台のPCを備えた新しい分院を開設します。各PCは社内ドメインに参加し、共有フォルダ「Patients」をP:ドライブとして割り当て、分院の静的DNSサーバーを参照し、スタッフが在宅勤務する際にはVPNで本社に接続できなければなりません。また、受付の1台はラベルプリンターを他の2台と共有する必要があります。最初のテストでは、あるPCがドメインを見つけられず、別のPCでは「Windows cannot access \\fs01\patients」と表示されました。このレッスンでは、こうした作業の背景にあるクライアント側ネットワーク設定を解説します。
:::

## 押さえておくべきこと

### ワークグループとドメイン

- **ワークグループ（Workgroup）**はピアツーピアのPCグループであり、各PCが独自のローカルアカウントを持ちます。ごく小規模なオフィスには適していますが、台数が増えると管理が困難です。
- **ドメイン（Domain）**は**Active Directory Domain Services**などの中央ディレクトリを使用して、ユーザー、コンピューター、ポリシーを管理します。ユーザーはドメインに参加したどのPCからでもドメインアカウントでサインインでき、グループポリシーによって設定が一元適用されます。参加にはWindows Pro以上のエディション、ドメインコントローラーを名前解決できるDNS、およびコンピューター参加権限を持つアカウントが必要です。
- クラウド管理端末は、代わりに**Microsoft Entra ID**へ参加させ、MDMで管理する場合もあります。

### 共有リソース

- **ファイル共有**はSMBを使用します。フォルダを共有するには**Properties > Sharing > Advanced Sharing**で共有アクセス権を設定し、SecurityタブでNTFSアクセス権を設定します。実際に有効になるアクセス権は、両者のうち**より制限の厳しいほう**です。
- `C$`や`ADMIN$`などの**管理共有**は、管理者向けに既定で存在します。
- **プリンター共有**：プリンターのプロパティで共有を有効にすると、他のPCから`\\pcname\printer`で接続できます。
- **ネットワークドライブの割り当て**：共有フォルダにドライブ文字を割り当てます（`net use P: \\fs01\patients /persistent:yes`、File Explorerの「ネットワークドライブの割り当て」、またはグループポリシーによる割り当て）。

### IP設定

クライアントは通常DHCPを使用します。サーバーやプリンター、特殊な用途で静的IPを設定する場合は、**Settings > Network & internet > Ethernet > IP assignment > Edit**または`ncpa.cpl`のアダプタープロパティで、IPアドレス、サブネットマスク（プレフィックス長）、ゲートウェイ、DNSサーバーを設定します。ドメイン環境では、クライアントがパブリックDNSではなく、ドメインを名前解決できる内部DNSサーバーを参照しなければなりません。

### ネットワークプロファイル

Windowsは各ネットワークにプロファイルを割り当てます。

- **パブリック（Public）**：信頼できないネットワーク向け。ネットワーク探索と共有はオフになり、ファイアウォールルールが厳格になります。
- **プライベート（Private）**：信頼できる自宅やオフィスのネットワーク向け。ネットワーク探索を有効にできます。
- **ドメイン（Domain）**：ドメインコントローラーに到達できる場合に自動検出されます。

オフィスネットワークが誤ってパブリックプロファイルになっていると、ファイルやプリンターの共有がブロックされます。

### VPN、プロキシ、従量制課金接続

- **VPN**：**Settings > Network & internet > VPN**（標準クライアント）から接続を追加するか、ベンダー製クライアントをインストールします。サーバーアドレス、種類（IKEv2、SSTP、L2TP/IPsecまたはベンダー独自）、認証方式（証明書、ユーザー名とパスワード、MFA）を設定します。
- **プロキシ**：**Settings > Network & internet > Proxy**で、自動構成（スクリプトまたは自動検出）または手動構成（アドレス、ポート、例外設定）を設定します。
- **従量制課金接続（Metered connection）**：モバイル回線やテザリング環境でバックグラウンドのデータ通信量を抑えます。

### ファイアウォール

Windows Defender Firewallはプロファイルごとに独立した設定を持ちます。**Windows Security > Firewall & network protection > Allow an app**でアプリの通信を許可するか、**Windows Defender Firewall with Advanced Security（`wf.msc`）**で詳細なルールを作成します。

### NTFSアクセス権と共有アクセス権の組み合わせ

共有アクセス権はネットワーク経由でフォルダにアクセスしたときにのみ適用され、NTFSアクセス権はローカルアクセスとネットワーク経由の両方に適用されます。共有アクセス権はシンプルに「読み取り」「変更」「フルコントロール」の3種類です。NTFSアクセス権は「読み取り」「読み取りと実行」「フォルダーの内容の一覧表示」「書き込み」「変更」「フルコントロール」に加え、特殊なアクセス権まで細かく制御できます。管理しやすい一般的な設計では、共有アクセス権側をAuthenticated Usersに対して「フルコントロール」または「変更」とし、実際の制御をNTFS側のグループ権限で行うことで管理箇所を1つにまとめます。アクセス権は既定で親フォルダから継承されるため、多数のサブフォルダで継承を切ると権限監査が難しくなります。権限は個人ユーザーではなくグループに割り当て、新入社員にはグループ所属を付与するだけで済むようにします。ユーザーからアクセス拒否の報告を受けた場合は、フォルダの**Security > Advanced > Effective Access（有効なアクセス）**タブで、全グループを合算した実際のアクセス権を確認してください。

## 実際の仕組み

**PCがドメインを見つけられない問題への対応**

```text
C:\> ipconfig /all
   DNS Servers . . . . . . . . . . . : 8.8.8.8
C:\> nslookup dental.local
*** can't find dental.local: Non-existent domain
```

パブリックDNSでは社内ドメインを解決できません。DNSを分院のDNSサーバーへ変更（またはDHCPオプションを修正）してからドメインへ参加させます。

```text
PS> Set-DnsClientServerAddress -InterfaceAlias "Ethernet" -ServerAddresses 10.30.0.10,10.30.0.11
PS> Add-Computer -DomainName dental.local -Credential dental\it.join -Restart
```

**「Windows cannot access \\fs01\patients」への対応**

```text
C:\> ping fs01           -> replies
PS> Test-NetConnection fs01 -Port 445   -> TcpTestSucceeded : True
C:\> net use P: \\fs01\patients
System error 5 has occurred. Access is denied.
```

ネットワーク経路には問題がなく、アクセスが拒否されています。ユーザーが「Patients-RW」グループに入っていないため、グループへ追加したうえで一度サインアウトして再サインインしてもらい（グループ所属情報の更新）、再度ドライブを割り当てます。

**受付のラベルプリンター共有設定**
プリンターのプロパティ > 共有タブで「Labels」として共有します。ネットワークプロファイルをPrivateまたはDomainに設定し、ファイアウォールで「ファイルとプリンターの共有」が許可されていることを確認したうえで、他のPCから`\\reception01\Labels`へ接続します。長期的な改善策としては、特定の1台のPCに依存しないようプリンターをネットワーク接続またはプリントサーバー経由に移行するのが望ましいです。

### ネットワークプロファイルの確認

```text
PS> Get-NetConnectionProfile
Name             : dental.local
NetworkCategory  : DomainAuthenticated
```

オフィスネットワークで`Public`と表示されている場合、PCがドメインコントローラーに到達できていないか、ネットワーク分類を誤っています。まずDNSと接続性を修復し、非ドメインネットワークであれば設定アプリでプロファイルを変更します。

各PCのドメイン参加日、IP設定、割り当て済みドライブを分院のドキュメントに記録しておきます。

```oca-lab
{
  "id": "aplus-l-2-1-6-network-triage",
  "type": "branch",
  "title": "ネットワーク接続を証拠から切り分ける",
  "prompt": "2つのチケットを順に調べ、証拠に合う次の手順を選んでください。",
  "start": "domain",
  "nodes": {
    "domain": {
      "prompt": "PCがドメインに参加できません。`ipconfig /all`ではDNSサーバーが`8.8.8.8`で、`nslookup dental.local`は`Non-existent domain`を返します。最初に何を確認しますか？",
      "choices": [
        {
          "label": "DHCPオプションまたはアダプター設定を確認し、承認済みの分院内DNSを設定してから名前解決を再テストします。",
          "next": "share",
          "verdict": "best",
          "outcome": "ドメインのDNS経路を修正",
          "explain": "公開DNSはインターネット上の名前を解決できても、社内ドメインを知らない場合があります。ドメイン参加の前に内部DNSへ到達できることを確認します。"
        },
        {
          "label": "ドメイン参加を何度も試し、ファイアウォールですべての受信通信を許可します。",
          "verdict": "avoid",
          "outcome": "原因を調べずに範囲の広い変更をする",
          "explain": "証拠が示しているのは名前解決の失敗です。すべての受信通信を許可する必要はなく、危険な範囲まで広げます。まず内部DNS経路を修正してください。"
        }
      ]
    },
    "share": {
      "prompt": "`fs01`は名前解決でき、`Test-NetConnection fs01 -Port 445`は`TcpTestSucceeded : True`を返します。しかし`net use P: \\\\fs01\\patients`は`System error 5: Access is denied`を返します。次に何を確認しますか？",
      "choices": [
        {
          "label": "利用者の承認済みアカウントとグループ所属を確認し、共有アクセス権とNTFSアクセス権を合わせた有効アクセスを調べます。",
          "verdict": "best",
          "outcome": "到達性ではなくアクセス権を調査",
          "explain": "名前解決とSMBポートへの到達性は確認できています。アクセス拒否が示すのはアカウントまたは権限の確認です。必要な作業に必要な範囲だけ変更し、同じ利用者で再テストします。"
        },
        {
          "label": "すべてのサブネットから共有へ接続できるようにファイアウォールを無効にします。",
          "verdict": "avoid",
          "outcome": "証拠なしにセキュリティ制御を外す",
          "explain": "SMBポートに到達できているため、ファイアウォール無効化の根拠はありません。範囲も広すぎます。共有とNTFSのアクセス権を調べてください。"
        }
      ]
    }
  },
  "trademark": "例示的なネットワークトラブルシューティング演習。WindowsはMicrosoft Corporationの商標です。OpenCert AcademyはMicrosoftと提携または推奨関係にありません。"
}
```

:::warning よくある落とし穴
- **ドメインクライアントにパブリックDNSを設定すること。** ドメイン参加やサインインが失敗するため、内部DNSを使用してください。
- **オフィス内でネットワークプロファイルがPublicのままになっていること。** 共有とネットワーク探索が機能しなくなります。
- **共有アクセス権とNTFSアクセス権の設計が食い違っていること。** 想定より狭いアクセス権しか得られなくなります。
- **別のアカウントの保存済み資格情報でドライブを割り当ててしまうこと。** `net use * /delete`で接続を解除してから再割り当てしてください。
- **一般ユーザーのPCに接続されたプリンターを共有すること。** そのPCがスリープするたびに印刷できなくなります。
:::

:::predict PCは`fs01`を名前解決でき、`Test-NetConnection fs01 -Port 445`は`TcpTestSucceeded : True`を返します。`\\fs01\patients`を割り当てると`System error 5: Access is denied`が表示されます。DNSを変更するか、ファイアウォールでポート445を開くべきでしょうか？
いいえ。名前解決は成功し、SMBサービスのポートにも到達できます。利用者の承認済みアカウント、グループ所属、共有アクセス権、NTFSアクセス権を確認します。必要なアクセスを妨げる権限だけを変更し、その利用者のアカウントで共有を再テストします。この証拠は広範なファイアウォール変更を正当化しません。
:::

:::exam-lens 試験のポイント
- PCをドメインまたはワークグループへ参加させる手順と要件の理解。
- ファイルおよびプリンターの共有とネットワークドライブの割り当て。
- IPアドレス、DNS、ゲートウェイ、ネットワークプロファイル、プロキシ、VPN、従量制課金接続の構成。
- Windowsファイアウォールでアプリケーション通信を許可する方法。
:::

## まとめ

- ドメインはアカウントとポリシーを一元管理でき、ワークグループは一元管理できません。
- ドメインクライアントは必ず内部DNSを参照する必要があります。
- 共有経由の有効アクセス権は、共有アクセス権とNTFSアクセス権のうちより厳しいほうが適用されます。
- ネットワークプロファイル（Public、Private、Domain）がファイアウォールと共有の挙動を変えます。
- VPNやプロキシは設定アプリまたはベンダー製クライアントで構成します。
