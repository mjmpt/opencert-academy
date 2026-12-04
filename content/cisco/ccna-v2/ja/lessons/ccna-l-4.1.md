---
id: ccna-l-4.1
exam: ccna-v2
lang: ja
title: "機器の管理アクセス: ローカルユーザーと、TACACS+ および RADIUS による AAA"
summary: "ローカルアカウントと SSH で機器へのログインを保護する方法、AAA で集中管理する方法、TACACS+ と RADIUS の選び方、そして中央のサーバが停止したときにもログインを維持する方法を説明します。"
---

## シナリオ

ある会社には 120 台のスイッチとルーターがあり、それぞれに同じローカルの「admin」パスワードが設定されていて、6 人のエンジニアが共有しています。先月ひとりのエンジニアが退職しましたが、そのパスワードがどこに書き留められているかは誰も分かりません。セキュリティチームは、3 つの要件を含むチケットを起票しました。すべてのエンジニアが個別のログインを持つこと、すべての設定コマンドがユーザー名とともに記録されること、そして中央の認証サーバの停止中にもエンジニアがログインできることです。変更を設計し、2 台の機器でテストしてから展開する必要があります。

## 押さえておくべきこと

### 共有パスワードが失敗する理由

共有アカウントでは、責任の所在が分かりません。ログには「admin」が VLAN を変更したと記録されますが、誰がしたのかは分かりません。誰かが退職すると、すべての機器を変更しなければなりません。解決策は 2 つの部分からなります。個別のアカウントと、それらを管理する中央の場所です。

### ローカルユーザーと SSH

中央のサーバがあっても、すべての機器には安全なローカルの設定が必要です。ローカルアカウントは、フォールバックとなるからです。

```text
hostname core-sw1
ip domain name corp.example
username netops privilege 15 algorithm-type scrypt secret <password>
crypto key generate rsa modulus 3072
ip ssh version 2
line vty 0 15
 login local
 transport input ssh
 exec-timeout 10 0
```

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

## 実際の仕組み

### TACACS+ の設定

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
```

- `aaa new-model` で AAA を有効にします。その瞬間から、既定のメソッドリストが VTY ラインに適用されます。
- 2 台のサーバは冗長性を与えます。1 台目が応答しなければ、機器は 2 台目を試します。
- 送信元インターフェイスにより、要求は固定のループバックアドレスから送られます。サーバは、それをクライアントのエントリとして持っています。
- レベル 15 のコマンドのアカウンティングは、特権コマンドをすべて、ユーザー名とともにサーバに送ります。

### コンソールを保護する

多くのチームは、AAA の設定が壊れてもロックアウトされないように、コンソールをローカル認証にしておきます。

```text
aaa authentication login CONSOLE local
line con 0
 login authentication CONSOLE
```

### RADIUS の同等の設定

RADIUS しか使えない場合も、構造は同じです。

```text
radius server RAD1
 address ipv4 10.0.0.61 auth-port 1812 acct-port 1813
 key <shared-secret>
aaa group server radius NET-AAA
 server name RAD1
aaa authentication login default group NET-AAA local
```

RADIUS は、TACACS+ のようなコマンドごとの認可を提供しないため、コマンドのログの要件は TACACS+ を指し示します。

### 展開の前にテストする

AAA を変更している間は、もう 1 つの SSH セッションを開いたままにして、ミスでロックアウトされないようにします。その後、テストします。

```text
core-sw1# test aaa group ADMIN-AAA netops <password> new-code
User was successfully authenticated.
core-sw1# show aaa servers
```

`show aaa servers` は、各サーバの状態と要求のカウンタを表示します。フォールバックをテストするには、ラボでテストスイッチから両方のサーバへの TCP 49 をブロックし、ローカルアカウントがまだ動くことを確認します。

### 展開する

2 台の機器でテストした後、チームは自動化ツールを使って同じ設定ブロックを 120 台のすべての機器に送り、共有の「admin」アカウントを削除し、会社のパスワード保管庫に秘密情報を保存した、ローカルの緊急用アカウントを 1 つ残します。

## よくある落とし穴

- **メソッドリストやローカルユーザーなしで `aaa new-model` を有効にする。** VTY ラインから自分をロックアウトしてしまうことがあります。
- **拒否された後にローカルへフォールバックすることを期待する。** フォールバックが起きるのは、サーバが応答しない場合だけです。
- **コマンドごとの認可に RADIUS を使う。** コマンドを分離して制御するプロトコルは TACACS+ です。
- **Telnet を開けたままにする。** VTY ラインでは `transport input ssh` を使ってください。
- **`secret` の代わりに `password` を使う。** 認証情報はハッシュとして保存してください。

## 試験のポイント

- ローカルユーザーに secret を設定し、SSH バージョン 2 を使い、VTY ラインを SSH だけに制限する。
- 認証、認可、アカウンティングを説明する。
- TACACS+ と RADIUS を、トランスポート、暗号化、代表的な用途で比較する。
- AAA のメソッドリストを読み、フォールバックの動作を予測する。
- 管理ログインのために、機器を TACACS+ または RADIUS のクライアントとして設定する。

## まとめ

- 個別のアカウントと AAA は、共有パスワードに代わり、責任の所在を明確にします。
- ハッシュ化された secret を持つローカルユーザーと SSH が、フォールバックとして残ります。
- TACACS+ は TCP 49 を使い、本体全体を暗号化し、コマンドの認可をサポートします。
- RADIUS は UDP 1812 と 1813 を使い、パスワードだけを暗号化し、ネットワークアクセスによく使われます。
- `group NAME local` は、サーバに到達できない場合にだけ、ローカルアカウントにフォールバックします。
