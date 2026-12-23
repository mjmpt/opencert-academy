---
id: netp-l-1.8
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.8]
lang: ja
title: "最新のネットワーク環境: SDN、SASE、IoT、および自動化"
summary: "ソフトウェア定義ネットワーク、Infrastructure as Code、ゼロトラスト、SASE、IoT と OT、VXLAN など、ネットワークの構築方法を変革する最新トレンドを解説します。"
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/software_defined_networking
    title: "Software-defined networking (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["software"]
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "SP 800-207, Zero Trust Architecture (NIST)"
    checked: 2026-12-23
    expect: ["zero trust"]
  - url: https://www.rfc-editor.org/rfc/rfc6241
    title: "RFC 6241, NETCONF (IETF)"
    checked: 2026-12-23
    expect: ["netconf"]
  - url: https://docs.ansible.com/projects/ansible/latest/playbook_guide/playbooks_checkmode.html
    title: "Validating tasks: check mode and diff mode (Ansible Community Documentation)"
    checked: 2026-12-23
    expect: ["check mode", "diff mode"]
  - url: https://docs.ansible.com/projects/ansible/latest/collections/cisco/ios/ios_config_module.html
    title: "Ansible Cisco IOS configuration module"
    checked: 2026-12-23
    expect: ["Apply templated configuration using content parameter", "set of commands"]
  - url: https://docs.ansible.com/projects/ansible/latest/network/user_guide/platform_ios.html
    title: "Ansible Cisco IOS platform connection settings"
    checked: 2026-12-23
    expect: ["network_cli", "cisco.ios.ios"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 拠点展開でSDNとSASEによりVLANポリシーを自動化
ある小売業者は毎月 10 店舗を新規出店しています。各店舗にはルーター、Wi-Fi、カードリーダー、カメラ、スマートシェルフセンサーが必要です。各拠点を手作業で設定すると技術者 1 人あたり丸 1 日かかり、細かな設定差異が原因で障害が発生します。IT 責任者は、テンプレートから新店舗をオンライン化し、カードリーダーをカメラから分離し、店舗スタッフが本社経由の VPN なしでクラウドアプリケーションに到達できるようにしたいと考えています。そのための手段となるのが、SDN と自動化、ゼロトラスト、SASE、IoT セグメンテーションといった「最新のネットワーク」トピックです。
:::

## SDN、SD-WAN、SASE、IaC、分離されたIoTネットを比較する

### ソフトウェア定義ネットワーク（SDN）

SDN は、意思決定を行う**コントロールプレーン**をパケット転送を行う**データプレーン**から分離します。**コントローラー**が API を通じてデバイスをプログラムします。第 3 の層は構成に使用される**管理プレーン（マネジメントプレーン）**です。メリットとして、一元的なポリシー管理、変更の高速化、可視性の向上が挙げられます。

- **ノースバウンド API**: アプリケーションからコントローラーへの通信（多くの場合 REST）。
- **サウスバウンド API**: コントローラーからデバイスへの通信（NETCONF、RESTCONF、OpenFlow、gNMI）。
- **オーバーレイとアンダーレイ**: 物理 IP ネットワークがアンダーレイとなり、VXLAN などのトンネルがオーバーレイを形成して仮想セグメントを運びます。VXLAN は 24 ビットのネットワーク識別子（VNI）を使用し、4094 個の VLAN に対して約 1600 万個のセグメントを提供できます。
- **データセンターファブリック**では VXLAN と EVPN を組み合わせて使用します。**SD-WAN** は同じ考え方を WAN に適用します。

### Infrastructure as Code と自動化

構成をバージョン管理システム上のテキストとして保存し、レビューしてツールで適用することで、再現性と監査性のある変更を実現します。

- **テンプレートと変数**により、単一のソースから各デバイスの構成を生成します。
- **オーケストレーション**は複数のデバイスにまたがる多数の手順を調整します。**自動化（オートメーション）**は単一のタスクを実行します。
- **ツール**には Ansible、Terraform、Python スクリプトなどがあり、SSH、NETCONF、または REST API 経由でデバイスと通信します。NETCONF（RFC 6241）は、構成の取得や編集のための標準操作を提供します。
- **データ形式**: JSON、YAML、XML。
- **ゼロタッチプロビジョニング（ZTP）**により、新しいデバイスは初回起動時に自身の構成とファームウェアを取得できます。
- **構成ドリフト**とは、意図した構成と実際の構成との差異です。自動的に比較し、修復します。

### ゼロトラストアーキテクチャ

ゼロトラストでは、ネットワーク上の位置に基づく暗黙の信頼を前提としません。NIST SP 800-207 では、すべてのアクセス要求について ID、デバイスの状態（ポスチャ）、およびコンテキストを用いて継続的に検証し、リソースごとにポリシー決定ポイントとポリシー適用ポイントを配置する仕組みを記述しています。目標は、最小権限、マイクロセグメンテーション、およびフラットな内部ネットワークの排除です。**ゼロトラストネットワークアクセス（ZTNA）**は、ネットワーク全体ではなく特定のアプリケーションへのアクセスのみをユーザーに許可します。

### SASE と SSE

**セキュアアクセスサービスエッジ（SASE）**は、WAN 機能（SD-WAN）とクラウド提供型セキュリティ（セキュア Web ゲートウェイ、クラウドアクセスセキュリティブローカー［CASB］、ZTNA、Firewall as a Service）を統合します。**セキュリティサービスエッジ（SSE）**はそのセキュリティ側の半分を指します。拠点やリモートユーザーからのトラフィックは、本社を経由するヘアピントラフィックにならず、最寄りのプロバイダーの Point of Presence（PoP）へ向かいます。

### IoT と運用技術（OT）

モノのインターネット（IoT）デバイス（カメラ、センサー、スマートディスプレイ、ビル管理システム）は数が多く、多くの場合セキュリティが弱く、更新もほとんど行われません。厳格な許可リストを設定した専用の VLAN または SSID にセグメント化してください。一般的な無線技術には、Zigbee、Z-Wave、Bluetooth Low Energy、Wi-Fi があります。**運用技術（OT）**および **SCADA/ICS** システムは物理プロセスを制御し、Modbus などの専用プロトコルを使用するため、企業ネットワークからの強力な分離が必要です。

### その他の進化するユースケース

- **IPv6 の採用**と**デュアルスタック**。
- **エッジおよびフォグコンピューティング**により、データソースの近くに処理を配置して遅延を削減します。
- **5G およびプライベートセルラー**により、低遅延のワイヤレス WAN やキャンパスネットワークを提供します。
- **Network as a Service** と**クラウド管理型ネットワーキング**により、オンプレミスのコントローラーを削減します。
- **ソフトウェア定義アクセス**と **NAC** により、ユーザーやデバイスを自動的にグループへ割り当てます。

### 比較表

| アプローチ | 解決する課題 | 核となる考え方 |
|---|---|---|
| SDN | 遅く一貫性のない変更 | 中央コントローラーと API |
| IaC / 自動化 | 手動ミス、構成ドリフト | バージョン管理されたコードとしての構成 |
| ゼロトラスト | フラットな内部信頼 | すべての要求を検証、最小権限 |
| SASE | バックホールとツールの乱立 | クラウド提供型のネットワークとセキュリティ |
| IoT セグメンテーション | 脆弱なデバイス | 分離し、ポリシーで制限 |

## 未管理のOT/IoT機器を業務LANから隔離する

この小売業者は店舗用テンプレートを構築します。

1. 店舗用の**変数**ファイル（YAML）を作成します。

```yaml
store: S0412
wan_ip: 203.0.113.42/30
vlans:
  - { id: 10, name: pos,      subnet: 10.4.12.0/26 }
  - { id: 20, name: cameras,  subnet: 10.4.12.64/26 }
  - { id: 30, name: guest,    subnet: 10.4.12.128/25 }
```

2. テンプレートからルーターとスイッチの設定を生成し、自動化ツールで転送します。`inventory.yml`でIOS XEのカナリー機器を選択します。ラボ機器の認証情報は、インベントリ設定で別途指定します。この例では`cisco.ios` 11.7.1と`ansible.netcommon`接続コレクションを使用します。

```yaml
stores:
  hosts:
    S0412:
      ansible_host: 192.0.2.12
  vars:
    ansible_connection: ansible.netcommon.network_cli
    ansible_network_os: cisco.ios.ios
```

Playbookを`check.yml`、短いIOS XE設定を`templates/store.j2`として保存します。この例では説明文を変更し、ポートに設定済みのVLAN割り当ては維持します。

```yaml
- name: Review the POS access port configuration
  hosts: stores
  gather_facts: false
  tasks:
    - name: Compare intended template to the device configuration
      cisco.ios.ios_config:
        content: "{{ lookup('ansible.builtin.template', 'templates/store.j2') }}"
      register: proposed
    - name: Show proposed commands in check mode
      ansible.builtin.debug:
        var: proposed.commands
      when: ansible_check_mode
```

```text
interface GigabitEthernet1/0/20
 description POS checkout
```

3. **ZTP** により、ルーターは初回起動時に自身のファイルを取得するため、技術者がログインする必要はありません。
4. **セグメンテーション**: ファイアウォールルールは、`pos` が TCP 443 で決済ゲートウェイのみに到達できるよう許可し、`cameras` がビデオサーバーのみに到達できるよう許可し、両者間のすべての経路を拒否します。
5. **SASE**: クラウドアプリケーションへの店舗トラフィックは、本社を通過せず最寄りのセキュリティ Point of Presence へローカルブレイクアウトします。
6. 意図したポリシーを**検証**します。

```
$ ansible-playbook -i inventory.yml check.yml --limit S0412 --check
changed: [S0412]
ok: [S0412] => {
    "proposed.commands": [
        "interface GigabitEthernet1/0/20",
        "description POS checkout"
    ]
}
```

このシミュレーション結果は予定されている設定コマンドを示します。このタスクはチェックモードをサポートし、そのモードではコマンドを適用しません。変更審査で稼働中の設定と意図した設定の差分が必要な場合は、そのための比較を別途明示的に設定してください。予定外の変更が表示された場合、小売業者はチケットを起票します。

カメラがインターネットと通信しているのが見つかった際も、セグメンテーションのおかげで修正は 1 行で済みました。`cameras` VLAN に拒否ルールを追加し、数分で全店舗へ展開できました。

IaCテンプレートはバージョン管理下に置き、本番反映前にラボ検証とピアレビューを実施してください。

### 自動ロールアウトを段階的に進め、復旧手順を確保する

店舗へのロールアウトごとに、変更申請へテンプレートのリビジョン、対象拠点、担当者、メンテナンス時間帯、想定VLAN、復旧用コミットを記載します。担当者は本番に適用する前にレンダリング済み設定を確認します。まず`ansible-playbook -i inventory.yml check.yml --syntax-check`を実行し、続いて1店舗のカナリー機器でチェックモードを実行します。変更対象を意図したインターフェースに限定し、適用前に表示されたコマンドを確認してください。チェックモードだけを唯一の検証手段にしてはいけません。承認後にカナリー機器へ適用し、POSセグメントからTCP 443で決済ゲートウェイへ到達できること、カメラからは録画装置だけに到達できること、2つのゾーン間で相互に通信できないことを確認します。適用後にコントローラーの状態と機器設定も確認します。想定外の経路や広範囲を許可するルールが現れたら、バッチを停止し、通常の変更手順で最後にレビューしたテンプレートへ戻します。カナリーの検証に成功してから小さなグループごとに展開します。後続の店舗でも検証済みの基準を使えるよう、差分、テスト結果、承認、ロールバック用リビジョンをチケットに添付します。

:::predict 制御プレーンとデータプレーンを分離し集中制御を可能にするアプローチはどれですか。
Software-Defined Networking（SDN）が制御プレーンを集中化し、転送機器が高速データプレーンを担います。
:::

:::warning 未管理IoTセンサーをユーザーやサーバーのVLANへ直接接続しない
- **誤った設計を自動化すること**: 自動化は良い変更と同様にミスも素早く拡散します。まずラボ環境やチェックモードでテストしてください。
- **ゼロトラストを単一の製品として扱うこと**: ゼロトラストは ID、デバイスポスチャ、セグメンテーション、監視から構築される戦略です。
- **IoT をメイン VLAN に残すこと**: 1 台の侵害されたカメラから POS ネットワークに到達されてしまいます。
- **コントローラーを露出させること**: 弱いパスワードの SDN コントローラーはネットワーク全体を制御できてしまいます。MFA と管理ネットワークで保護してください。
- **API 認証情報を軽視すること**: トークンはスクリプト内ではなく、シークレット管理用ボールトに保存してください。
- **SASE により SD-WAN や適切なローカル設計が不要になると考えること**: SASE はそれらを補完するものです。
:::

:::exam-lens モダンネットワーク概念と自動化の利点を把握する
- コントロールプレーン、データプレーン、および管理プレーンと、SDN コントローラーがどこに位置するかを説明できるようにしてください。
- VXLAN、Infrastructure as Code、ZTP、およびドリフト検出の用途を挙げられるようにしてください。
- ゼロトラストを説明し、境界セキュリティとの違いを区別できるようにしてください。
- SASE、SSE、ZTNA、および CASB の各コンポーネントを認識できるようにしてください。
- IoT および OT デバイスに対してセグメンテーションを選択できるようにしてください。

主なポイント:

- SDN は意思決定をコントローラーに集約し、API を通じてデバイスをプログラムします。
- Infrastructure as Code と ZTP により、ネットワーク変更を反復可能かつ監査可能にします。
- ゼロトラストは各リクエストを検証し、アクセスをアプリケーション単位に制限します。
- SASE はユーザーの近くにあるクラウドから WAN とセキュリティを提供します。
- IoT および OT デバイスは、最小限のアクセス権を持つ分離されたセグメントに配置します。
:::
