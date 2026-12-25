---
id: ccna-l-5.5
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-5.5]
lang: ja
title: "Ansible による構成管理: インベントリ、プレイブック、コマンドの実行"
summary: "Ansible がエージェントなしでネットワーク デバイスに接続する仕組み、インベントリ、プレイブック、モジュール、コレクションの関係、多数の機器に対して show コマンドと設定コマンドを安全に実行する方法を扱います。"
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://docs.ansible.com/ansible/latest/network/getting_started/index.html
    title: "Network Getting Started (Ansible documentation)"
    checked: 2026-11-25
    expect: ["network"]
  - url: https://docs.ansible.com/ansible/latest/collections/cisco/ios/ios_command_module.html
    title: "cisco.ios.ios_command module (Ansible documentation)"
    checked: 2026-11-25
    expect: ["ios_command"]
  - url: https://docs.ansible.com/ansible/latest/inventory_guide/intro_inventory.html
    title: "How to build your inventory (Ansible documentation)"
    checked: 2026-11-25
    expect: ["inventory"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 全拠点向け変更依頼: 150 台の IOS XE version を確認し、NTP を更新
あるセキュリティ勧告が、一連のスイッチ ソフトウェア バージョンに影響します。ネットワーク チームは、保有する 150 台のアクセス スイッチのうち、どれが該当するバージョンで動いているかを調べなければなりません。同じ週に、セキュリティ チームはそれらすべてに新しい NTP サーバーを設定したいと考えています。手作業で各スイッチにログインすると、2 人のエンジニアで 2 日かかり、ほぼ確実に数台を見落とすでしょう。チーム リーダーは、この 2 つの作業をどちらも Ansible で行い、まず 1 台のスイッチでテストし、結果を変更依頼に添付するよう求めています。
:::

## Ansible の構成要素と playbook

### Ansible の仕組み

- **エージェントレス。** Ansible は、Linux サーバーやエンジニアのワークステーションなどの **コントロール ノード** で実行され、**SSH** またはデバイスの API を通じてネットワーク デバイスに接続します。スイッチには何もインストールされません。
- **プッシュ モデル。** プレイブックを実行すると、コントロール ノードがコマンドと設定を送ります。
- **YAML。** プレイブックとインベントリは YAML で書かれます。読みやすく、バージョン管理にも適しています。
- **モジュールが対応している場合は冪等。** 設定モジュールは、まず現在の状態を確認し、違いがある部分だけを変更します。そのため、プレイブックを 2 回実行しても結果は同じになります。

### 構成要素

| 要素 | 目的 | 例 |
|---|---|---|
| **インベントリ** | どのデバイスが存在するか、どのグループに属するか、どの接続設定を使うか | 150 台のホストを含む `access_switches` グループ |
| **プレイブック** | プレイの YAML ファイル。各プレイはホストを対象にし、タスクを並べる | `ntp.yml` |
| **タスク** | モジュールを呼び出す 1 つの手順 | 「バージョンを表示」 |
| **モジュール** | 実際の処理を行うコード | `cisco.ios.ios_command`、`cisco.ios.ios_config` |
| **コレクション** | プラットフォーム向けのモジュールとプラグインのパッケージ | `cisco.ios`、`ansible.netcommon` |
| **変数** | ホストやグループごとに異なる値 | `ansible_host`、NTP サーバーのアドレス |

### IOS デバイスの接続設定

ネットワーク デバイスでは、通常 `ansible.netcommon.network_cli` の接続を使います。これは SSH セッションを開き、CLI コマンドを実行します。インベントリは、`ansible_network_os` によってプラットフォームを Ansible に伝えます。これにより、Ansible は正しいプロンプトと解析方法を使えます。

### CCNA に必要なモジュール

| モジュール | 役割 |
|---|---|
| `cisco.ios.ios_command` | show コマンドなどの EXEC コマンドを実行し、出力を返す |
| `cisco.ios.ios_config` | 設定行を適用し、実行中の設定と比較する |
| `cisco.ios.ios_facts` | バージョン、モデル、インターフェイスなどの構造化された情報を収集する |

`ios_command` は設定を変更しません。`ios_config` は変更します。また、不足している行だけを送ります。

### 変数とテンプレート

実際のネットワークは同一ではありません。店舗ごとに VLAN ID、管理アドレス、地域ごとの NTP サーバーが異なります。Ansible はこれを変数で扱います。値は、インベントリでグループに設定することも、1 つのホストに設定することも、別々の `group_vars` と `host_vars` のファイルに設定することもできます。タスクは、たとえば `ntp server {{ ntp_server }}` のように、二重の波括弧でその値を参照します。すると、同じプレイブックから拠点ごとに正しい設定が生成されます。設定のまとまりが大きい場合、チームは Jinja2 で書かれたテンプレートを使います。テンプレートは固定の文章と変数、単純なループを組み合わせます。

### 実行結果の要約を読む

Ansible は、実行のたびに、ホストごとの recap (要約) の行を表示します。そこには、ok、changed、unreachable、failed などの件数が含まれます。unreachable は通常、SSH またはネットワークの問題を意味します。たとえば、誤ったアドレスやブロックされたポートです。failed は、Ansible は接続できたものの、タスクが成功しなかったことを意味します。たとえば、デバイスが拒否したコマンドです。チームは、どのデバイスが変更され、どのデバイスがフォローアップを必要とするかの証拠として、recap を変更チケットに保存します。

## 安全な段階展開と実行結果の確認

### インベントリ



実際のファイルには、150 台すべてのスイッチが記載されます。パスワードはインベントリには書きません。Ansible Vault またはシークレット マネージャーから取得します。`ansible-inventory -i inventory.ini --graph` は、グループとホストを表示します。何かを実行する前の簡単な確認に使います。

### プレイブック



- `register` は、コマンドの出力を変数に保存します。
- `debug` はその出力を表示するため、実行ログには各スイッチのバージョンが記録されます。
- `save_when: modified` は、タスクが何かを変更したときにだけ、実行中の設定を保存します。

### 安全な実行



1. 1 台のスイッチで **チェック モード** (`--check --diff`) を実行すると、モジュールがチェック モードに対応している場合、変更せずに、何が変わるかを表示します。
2. 1 台のスイッチで実際に実行し、結果を確認します。エンジニアはログインし、`show running-config | include ntp` を実行します。
3. 完全な実行で、すべてのスイッチを対象にします。出力の要約には、ホストごとの `ok`、`changed`、`failed` が表示されます。

プレイブックをもう一度実行すると、すべてのスイッチで NTP タスクは `changed=0` と報告されます。これは冪等性を示しています。

### アドホック コマンド

一度きりの簡単な確認には、プレイブックを書かずに、アドホック コマンドを使えます。



### ベスト プラクティス

インベントリとプレイブックは Git に保存します。変更はコードと同じようにレビューします。認証情報は Ansible Vault またはシークレット マネージャーに保存します。必要な権限だけを持つ、専用の自動化アカウントを使います。そして、必ずラボのデバイスか、本番のデバイス 1 台で先にテストします。

:::predict `--check --diff` で NTP task の差分が正しいと確認できました。150 台へ安全に展開する次の手順は何ですか？
少数の試験対象を `--limit` で選び、変更時間帯と同時実行数を制限して実行します。実行後は play recap、NTP の状態、必要なら保存状態を確認し、段階的に対象を広げます。
:::

:::warning Ansible network automation の注意
- inventory の group/host var を確認し、credential は vault 等で保護します。
- check mode と diff を先に確認し、`--limit` で対象範囲を絞ります。
- module が intended state を実現すること、繰返し実行が idempotent であることを確かめます。
- play recap の failed/unreachable を見落とさず、post-change assertion と rollback を用意します。
:::

:::exam-lens CCNA 200-301 v2.0 objective 5.5 Ansible
- control node、inventory、playbook、module、collection、managed device の関係を説明します。
- network_cli と Cisco IOS collection/module の役割を理解します。
- `--limit`、`--check --diff`、idempotency、保存/検証手順を選びます。
:::

## Ansible YAML lab と安全な実行例

```oca-lab
{
  "id": "ccna-l-5-5-ansible-yaml",
  "type": "code",
  "lang": "yaml",
  "file": "ntp.yml",
  "title": "Ansible Cisco IOS playbook で NTP を安全に設定・保存",
  "prompt": "ntp.yml の 2 つ目の task を cisco.ios.ios_config module の lines: と save_when: modified に修正し、NTP を idempotent に設定して startup-config に保存してください。",
  "trademark": "Simulated Ansible YAML playbook exercise. Cisco and CCNA are registered trademarks of Cisco Systems, Inc. Ansible is a registered trademark of Red Hat, Inc. OpenCert Academy is not affiliated with either company.",
  "starter": "- name: Check version and set NTP\n  hosts: access_switches\n  gather_facts: false\n  tasks:\n    - name: Show version\n      cisco.ios.ios_command:\n        commands: show version | include Version\n      register: ver\n\n    - name: Set NTP server\n      cisco.ios.ios_command:\n        commands:\n          - ntp server 10.0.0.10",
  "hint": "cisco.ios.ios_config を使い、lines: に NTP server command、save_when: modified を指定します。",
  "diagnostics": [
    {
      "match": "Set NTP server[\\s\\S]*cisco\\.ios\\.ios_command",
      "why": "ios_command は show version などの運用 EXEC command を実行します。設定行を冪等に適用するには cisco.ios.ios_config を使います。"
    },
    {
      "match": "ios_config[\\s\\S]*commands:",
      "why": "cisco.ios.ios_config で設定文を指定するキーは 'commands:' ではなく 'lines:' です。"
    }
  ],
  "tests": [
    {
      "name": "lines と save_when: modified を指定して cisco.ios.ios_config を使う",
      "mustMatch": "cisco\\.ios\\.ios_config[\\s\\S]*lines:[\\s\\S]*ntp server 10\\.0\\.0\\.10[\\s\\S]*save_when:\\s*modified",
      "okMsg": "Playbook は cisco.ios.ios_config の lines と save_when: modified を使い、変更を冪等に NVRAM へ保存します。",
      "failMsg": "Set NTP server task を cisco.ios.ios_config に変更し、lines: と save_when: modified を指定してください。"
    }
  ]
}
```

```text
# 1. Dry-run preview on ONE pilot switch first (no live changes)
ansible-playbook -i inventory.ini ntp.yml --limit sw-store-001 --check --diff

# 2. Apply to ONE pilot switch and verify via SSH
ansible-playbook -i inventory.ini ntp.yml --limit sw-store-001

# 3. Roll out to all 150 switches
ansible-playbook -i inventory.ini ntp.yml

# Quick one-off ad-hoc read check without writing a playbook
ansible access_switches -i inventory.ini -m cisco.ios.ios_command -a "commands='show clock'"
```
