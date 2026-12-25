---
id: ccna-l-4.1
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-4.1]
lang: ja
title: "機器の管理アクセス: ローカルユーザーと、TACACS+ および RADIUS による AAA"
summary: "ローカルアカウントと SSH で機器へのログインを保護する方法、AAA で集中管理する方法、TACACS+ と RADIUS の選び方、そして中央のサーバが停止したときにもログインを維持する方法を説明します。"
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.rfc-editor.org/rfc/rfc8907
    title: "RFC 8907, The TACACS+ Protocol (IETF)"
    checked: 2026-11-25
    expect: ["TACACS+"]
  - url: https://www.rfc-editor.org/rfc/rfc2865
    title: "RFC 2865, Remote Authentication Dial In User Service (RADIUS) (IETF)"
    checked: 2026-11-25
    expect: ["RADIUS"]
  - url: https://www.rfc-editor.org/rfc/rfc4253
    title: "RFC 4253, The Secure Shell (SSH) Transport Layer Protocol (IETF)"
    checked: 2026-11-25
    expect: ["SSH"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief セキュリティ強化 ticket: 120 台で共有する `admin` password を置き換える
ある会社には 120 台のスイッチとルーターがあり、それぞれに同じローカルの「admin」パスワードが設定されていて、6 人のエンジニアが共有しています。先月ひとりのエンジニアが退職しましたが、そのパスワードがどこに書き留められているかは誰も分かりません。セキュリティチームは、3 つの要件を含むチケットを起票しました。すべてのエンジニアが個別のログインを持つこと、すべての設定コマンドがユーザー名とともに記録されること、そして中央の認証サーバの停止中にもエンジニアがログインできることです。変更を設計し、2 台の機器でテストしてから展開する必要があります。
:::

## SSH と AAA による機器管理アクセスの基本

### 共有パスワードが失敗する理由

共有アカウントでは、責任の所在が分かりません。ログには「admin」が VLAN を変更したと記録されますが、誰がしたのかは分かりません。誰かが退職すると、すべての機器を変更しなければなりません。解決策は 2 つの部分からなります。個別のアカウントと、それらを管理する中央の場所です。

### ローカルユーザーと SSH

中央のサーバがあっても、すべての機器には安全なローカルの設定が必要です。ローカルアカウントは、フォールバックとなるからです。



- `password` ではなく `secret` を使います (ハッシュとして保存されます)。
- SSH には、ホスト名、ドメイン名、RSA の鍵ペアが必要です。
- `transport input ssh` は、認証情報を平文で送る Telnet をブロックします。
- `exec-timeout 10 0` は、アイドル状態のセッションを 10 分後に閉じます。
- `login block-for 120 attempts 3 within 60` は、60 秒以内に 3 回失敗した後、120 秒間ログインをブロックして、パスワードの推測を遅らせます。

### 特権レベル

IOS には、特権レベル 0 から 15 があります。レベル 1 はユーザー EXEC (限定された show コマンド)、レベル 15 は特権 EXEC (完全なアクセス) です。`privilege 15` で作成されたユーザーは、直接特権モードに入ります。中央の認可により、ユーザーごとにレベルを割り当てることができます。

### AAA

AAA は次の意味です。

- **認証 (Authentication)**: あなたは誰か。
- **認可 (Authorization)**: 何をしてよいか。
- **課金・記録 (Accounting)**: 何をしたか。

AAA を使うと、機器は中央のサーバ (Cisco ISE、または別の TACACS+ か RADIUS のサーバなど) に、認証情報と権限の確認を依頼します。エンジニアの追加や削除は、1 か所で行えます。

### TACACS+ と RADIUS

| | TACACS+ | RADIUS |
|---|---|---|
| トランスポート | TCP ポート 49 | UDP 1812 (認証)、1813 (アカウンティング) (古い 1645/1646) |
| 暗号化 | パケット本体全体 | パスワードのフィールドだけ |
| AAA の機能 | 分離されている。コマンドごとの認可をサポート | 認証と認可が組み合わされている |
| 主な用途 | **機器の管理** | **ネットワークアクセス**: 802.1X、VPN、Wi-Fi |
| 標準 | RFC 8907 | RFC 2865 と関連する RFC |

コマンドごとのログが必要なエンジニアのログインには、TACACS+ が最も適しています。

### メソッドリストとフォールバック

メソッドリストは、試す情報源を順番に指定します。`group ADMIN-AAA local` は、まず TACACS+ のサーバに問い合わせ、**どのサーバも応答しない場合にだけ** ローカルのデータベースを使うことを意味します。サーバが応答してログインを拒否した場合、機器はローカルを試しません。このルールはあなたを守ります。攻撃者は、ローカルのパスワードを推測して、中央での拒否を回避することはできません。それでも、サーバが停止しているときには、エンジニアはログインできます。

### 実際のアカウンティングの記録

コマンドのアカウンティングは、AAA サーバを監査証跡に変えます。各記録には、機器、ユーザー、時刻、特権レベル、コマンドのテキストが入ります。たとえば、14:02 に、ユーザー dana が core-sw1 で `vlan 30` を入力した、といった記録です。変更によって停止が起きると、チームは誰が何をしたかを推測する代わりに、これらの記録を検索します。監査ポリシーが求める期間は、サーバに記録を保存し、ほかのセキュリティログと同じように保護してください。

## AAA 設定と安全な展開手順

### TACACS+ の設定



- `aaa new-model` で AAA を有効にします。その瞬間から、既定のメソッドリストが VTY ラインに適用されます。
- 2 台のサーバは冗長性を与えます。1 台目が応答しなければ、機器は 2 台目を試します。
- 送信元インターフェイスにより、要求は固定のループバックアドレスから送られます。サーバは、それをクライアントのエントリとして持っています。
- レベル 15 のコマンドのアカウンティングは、特権コマンドをすべて、ユーザー名とともにサーバに送ります。

### コンソールを保護する

多くのチームは、AAA の設定が壊れてもロックアウトされないように、コンソールをローカル認証にしておきます。



### RADIUS の同等の設定

RADIUS しか使えない場合も、構造は同じです。



RADIUS は、TACACS+ のようなコマンドごとの認可を提供しないため、コマンドのログの要件は TACACS+ を指し示します。

### 展開の前にテストする

AAA を変更している間は、もう 1 つの SSH セッションを開いたままにして、ミスでロックアウトされないようにします。その後、テストします。



`show aaa servers` は、各サーバの状態と要求のカウンタを表示します。フォールバックをテストするには、ラボでテストスイッチから両方のサーバへの TCP 49 をブロックし、ローカルアカウントがまだ動くことを確認します。

### 展開する

2 台の機器でテストした後、チームは自動化ツールを使って同じ設定ブロックを 120 台のすべての機器に送り、共有の「admin」アカウントを削除し、会社のパスワード保管庫に秘密情報を保存した、ローカルの緊急用アカウントを 1 つ残します。

:::predict ISE1 と ISE2 が unreachable になったとき、SSH console login を維持するには何を確認しますか？
AAA method list に local fallback が含まれていること、local break-glass account が設定済みであること、console/SSH の別 session で実際に login できることを確認します。AAA server に到達できない時の fallback と authorization の挙動も policy に照らします。
:::

:::warning AAA 展開時のロックアウト防止
- shared local account migration 中に current SSH session を閉じる前に, second session と local fallback login を試します。
- `aaa authentication` login method list と `aaa authorization exec` method list は別の役割です。authentication 成功が exec authorization 成功を保証しません。
- `if-authenticated` fallback は server unreachable の時の認可結果を変えるため、運用 policy と照合して使用します。
:::

:::exam-lens CCNA 200-301 v2.0 objective 4.1 device management access
- local user/SSHv2 hardening、AAA authentication/authorization/accounting の役割を説明します。
- TACACS+ と RADIUS の transport、暗号化範囲、用途を区別します。
- method list fallback と console/SSH lockout recovery を確認します。
:::



## IOS XE の設定例と console output

```text
hostname core-sw1
ip domain name corp.example
username netops privilege 15 algorithm-type scrypt secret <strong-secret>
crypto key generate rsa modulus 3072
ip ssh version 2
login block-for 120 attempts 3 within 60
line vty 0 15
 login local
 transport input ssh
 exec-timeout 10 0
```

```text
aaa new-model
tacacs server ISE1
 address ipv4 10.0.0.60
 key <shared-secret>
tacacs server ISE2
 address ipv4 10.0.1.60
 key <shared-secret>
aaa group server tacacs+ ADMIN-AAA
 server name ISE1
 server name ISE2
 ip tacacs source-interface Loopback0

aaa authentication login default group ADMIN-AAA local
aaa authorization exec default group ADMIN-AAA local
aaa authorization commands 15 default group ADMIN-AAA local
aaa accounting exec default start-stop group ADMIN-AAA
aaa accounting commands 15 default start-stop group ADMIN-AAA

! Keep physical console on local authentication to prevent AAA lockout
aaa authentication login CONSOLE local
line con 0
 login authentication CONSOLE
```

```oca-lab
{
  "id": "ccna-l-4-1-aaa-cli",
  "type": "terminal",
  "title": "core-sw1 で SSHv2 hardening と TACACS+ AAA 到達性を確認",
  "prompt": "core-sw1#",
  "welcome": "Cisco IOS XE core-sw1 の管理アクセス確認です。SSHv2、TACACS+ server、live AAA authentication を検証します。",
  "trademark": "Simulated Cisco IOS XE CLI exercise. Cisco, Catalyst, IOS XE, and CCNA are registered trademarks of Cisco Systems, Inc. OpenCert Academy is not affiliated with or endorsed by Cisco Systems, Inc.",
  "commands": {
    "show ip ssh": "SSH Enabled - version 2.0\nAuthentication methods:publickey,keyboard-interactive,password\nAuthentication timeout: 120 secs; Authentication retries: 3\nMinimum expected Diffie Hellman key size : 2048 bits",
    "show aaa servers": "TACACS+: id 1, priority 1, host 10.0.0.60, auth-port 49, acct-port 49\n         State: current UP, duration 4120s, previous duration 0s\n         Authen: request 42, timeouts 0, fail 1, unexpected 0\nTACACS+: id 2, priority 2, host 10.0.1.60, auth-port 49, acct-port 49\n         State: current UP, duration 4120s, previous duration 0s",
    "test aaa group ADMIN-AAA netops labpass new-code": "User was successfully authenticated."
  },
  "tasks": [
    {
      "prompt": "show ip ssh で SSH version 2.0 を確認",
      "accept": [
        "^show\\s+ip\\s+ssh$"
      ],
      "hint": "show ip ssh を実行",
      "success": "SSHv2 が有効で、DH key minimum が 2048 bit 以上です。"
    },
    {
      "prompt": "show aaa servers で TACACS+ server state と TCP 49 counter を確認",
      "accept": [
        "^show\\s+aaa\\s+servers$"
      ],
      "hint": "show aaa servers を実行",
      "success": "ISE1 (10.0.0.60) と ISE2 (10.0.1.60) が TACACS+ port 49 で UP、timeout は 0 です。"
    },
    {
      "prompt": "test aaa group ADMIN-AAA netops labpass new-code で live authentication を試験",
      "accept": [
        "^test\\s+aaa\\s+group\\s+ADMIN-AAA\\s+\\S+\\s+\\S+\\s+new-code$"
      ],
      "hint": "test aaa group ADMIN-AAA netops labpass new-code を実行",
      "success": "backup SSH session を閉じる前に ADMIN-AAA から User was successfully authenticated. を受信しました。"
    }
  ]
}
```
