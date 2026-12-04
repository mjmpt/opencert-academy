---
id: aplus-l-2-1.3
exam: aplus
lang: ja
title: "Windowsツール：タスクマネージャー、MMCスナップイン、システムユーティリティ"
summary: "タスクマネージャー、イベントビューアー、デバイスマネージャー、ディスクの管理、タスクスケジューラ、サービス、パフォーマンスモニター、コンピューターの管理、システム情報、リソースモニター、レジストリエディターを使ってWindowsの問題を診断・修復する方法を学びます。"
---

## シナリオ

経理担当者が「午後になると毎回PCが遅くなる」、さらにWindows Update後にスキャナーが動かなくなったと訴えています。また、午後3時になると誰も使っていない古いバックアップツールのポップアップとともにビープ音が鳴るとのことです。現場での対応時間は30分しかありません。Windowsには、何が動作しているか、何が失敗したか、どのデバイスにドライバーの問題があるか、何が定期実行に設定されているかを確認できる標準ツールが備わっており、追加ソフトを入れずに原因を特定できます。

## 押さえておくべきこと

### タスクマネージャー（Ctrl + Shift + Esc）

- **プロセス（Processes）**：アプリごとのCPU、メモリ、ディスク、ネットワーク使用量を確認し、応答しないタスクを終了します。
- **パフォーマンス（Performance）**：CPU、メモリ、ディスク、ネットワーク、GPUのグラフに加え、稼働時間、メモリスロットと速度、仮想化の有効状態を表示します。
- **アプリの履歴（App history）**：アプリの長期的なリソース使用量を表示します。
- **スタートアップアプリ（Startup apps）**：サインイン時に起動するプログラムの有効・無効を切り替え、起動への影響度を確認します。
- **ユーザー（Users）**：サインイン中のユーザーとそのリソース使用量を表示します。
- **詳細（Details）**：プロセスID（PID）や優先度などを確認します。
- **サービス（Services）**：サービスの開始や停止を素早く行います。

### Microsoft管理コンソール（MMC）スナップイン

| ツール | コマンド | 用途 |
|---|---|---|
| Event Viewer | `eventvwr.msc` | System、Application、Securityログ、エラーと警告の確認 |
| Disk Management | `diskmgmt.msc` | ディスクの初期化、パーティション作成、フォーマット、ドライブ文字割り当て、ボリューム拡張 |
| Task Scheduler | `taskschd.msc` | スケジュールされたタスクの確認、作成、無効化 |
| Device Manager | `devmgmt.msc` | ハードウェアデバイスとドライバーの確認、更新、ロールバック、無効化 |
| Certificate Manager | `certmgr.msc` | ユーザー証明書の管理 |
| Local Users and Groups | `lusrmgr.msc` | ローカルアカウントとグループの管理（Homeエディションには非搭載） |
| Performance Monitor | `perfmon.msc` | パフォーマンスカウンター、データコレクターセット、レポート |
| Group Policy Editor | `gpedit.msc` | ローカルポリシーの編集（Pro以上） |
| Services | `services.msc` | スタートアップの種類、状態、回復オプション、ログオンアカウントの設定 |
| Computer Management | `compmgmt.msc` | 上記の多くのツールを1つのウィンドウに統合 |

### その他のユーティリティ

- **System Information（`msinfo32`）**：ハードウェア構成、ファームウェアモード、セキュアブートの状態、ドライバー、ソフトウェア環境を表示します。
- **Resource Monitor（`resmon`）**：プロセスごとの詳細なCPU、メモリ、ディスク、ネットワーク使用状況（どのプロセスがどのファイルを読み書きしているかを含む）を確認できます。
- **System Configuration（`msconfig`）**：セーフモードなどのブートオプションや、原因切り分けのための選択的スタートアップを設定します。
- **Disk Cleanup（`cleanmgr`）**：一時ファイル、古い更新ファイル、ごみ箱の中身を削除します。
- **Disk Defragment / Optimize Drives（`dfrgui`）**：HDDのデフラグやSSDへのTRIM送信を行います。
- **Registry Editor（`regedit`）**：設定データベースを編集します。明確な手順がある場合のみ編集し、事前に必ずバックアップ（対象キーのエクスポート）を取ってください。

### Event Viewerの基本

ログは**Windowsログ**（Application、Security、Setup、System）と**アプリケーションとサービスログ**に分類されています。各イベントにはレベル（情報、警告、エラー、重大）、ソース、イベントIDが記録されます。問題が発生した時間帯とレベルでフィルターをかけると原因を絞り込めます。**信頼性モニター（Reliability Monitor、`perfmon /rel`）**はクラッシュ、更新の失敗、インストール履歴を時系列で表示するため、全体像を最も素早く把握できる場合が多いです。

### 同じツールによるリモート管理

ほとんどのMMCスナップインは別のコンピューターに接続できます。Computer Managementでは最上位ノードを右クリックして**Connect to another computer（別のコンピューターに接続）**を選びます。Event ViewerやServicesも同様に接続でき、権限とファイアウォールのリモート管理許可があれば、ユーザーの作業を中断せずにPCの状態を調査できます。PowerShellでも`Get-WinEvent -ComputerName`や`Invoke-Command`を使ったリモート調査が可能です。Microsoft無償の**Sysinternals**ツール（Process ExplorerやAutorunsなど）を使えば、プロセスや自動起動設定をさらに詳しく確認できます。

## 実際の仕組み

```text
1. Task Manager > Performance: 15:00にメモリ使用率が92%、Processesで「SyncAgentOld.exe」が2.1 GBを消費
2. Task Manager > Startup apps: SyncAgentOldが有効・影響「高」 -> 無効化
3. Task Scheduler (taskschd.msc): タスク「OldBackup-Daily 15:00」 -> 無効化し、
   マネージャーに確認したうえでタスクを削除して古いツールをアンインストール
4. Device Manager: 「イメージングデバイス」配下のスキャナーに黄色の警告マーク
   - Properties > Driver: 更新日が本日（Windows Updateが汎用ドライバーをインストール）
   - Roll Back Driver（ドライバーを元に戻す）を実行 -> スキャナーが復旧
5. Event Viewer > System: 本日のエラーでフィルター -> ドライバーインストールイベントを確認
6. Reliability Monitor: 同じ日に更新プログラムの適用とスキャナー障害が記録されていることを確認
7. 記録: スタートアップとタスクを無効化し、ドライバーをロールバックしたことを記載し、ベンダーへ更新版ドライバーを問い合わせ
```

### ServicesとPerformance Monitorの活用

サービスがクラッシュしたり、誤った順序で起動したりすることで問題が起きる場合もあります。`services.msc`では**スタートアップの種類**（自動、自動（遅延開始）、手動、無効）、現在の状態、障害発生時にサービスを自動再起動できる**回復（Recovery）**タブを確認します。用途が分からないサービスをむやみに無効化せず、必ず事前に調べてください。

**Performance Monitor**は`% Processor Time`、`Available MBytes`、`Avg. Disk Queue Length`などのカウンターを時系列で収集します。**データコレクターセット**を使えば1日分のログを取得できるため、今回の午後だけ遅くなる現象のような特定時間帯の問題調査に役立ちます。組み込みの**System Performance**レポートは、負荷の高いプロセスとリソースを分かりやすく要約してくれます。

### 症状別の最初に確認すべきツール

| 症状 | 最初に使うツール |
|---|---|
| 今まさにPCが遅い | Task Manager、Resource Monitor |
| 決まった時間帯に遅くなる | Task Scheduler、Performance Monitor |
| デバイスが動作しない | Device Manager |
| クラッシュやエラーメッセージ | Event Viewer、Reliability Monitor |
| ディスク容量不足や新しいディスク | Disk Cleanup、Disk Management |
| ファームウェアやセキュアブートの確認 | System Information |

現場を離れる前に、通常問題が発生する時間帯でもPCが正常に動作することをユーザーと確認し、翌日の午後にチケットを再確認するリマインダーを設定しておきます。

## よくある落とし穴

- **Task Managerでシステムプロセスを終了すること。** Windowsがクラッシュする恐れがあるため、自分が把握しているユーザーアプリのみを終了してください。
- **バックアップなしでレジストリを編集すること。** 必ず先に対象キーをエクスポートしてください。
- **スタートアップアプリを無差別にすべて無効化すること。** セキュリティツールやドライバー関連ツールが必要になる場合があります。
- **Reliability Monitorを見落とすこと。** 何がいつ変わったのかをタイムラインで素早く把握できます。
- **`msconfig`を診断スタートアップやセーフモードのまま放置すること。** 調査後は通常スタートアップに戻してください。

## 試験のポイント

- Task Managerの各タブを使った高負荷アプリの特定・停止とスタートアップ項目の管理。
- タスクに応じたMMCスナップインの選択（Event Viewer、Disk Management、Task Scheduler、Device Manager、Certificate Manager、Local Users and Groups、Performance Monitor、Group Policy Editor）。
- System Information、Resource Monitor、System Configuration、Disk Cleanup、Optimize Drives、Registry Editorの適切な使い分け。

## まとめ

- Task Managerは現在リソースを消費している処理とサインイン時の自動起動項目を示します。
- Event ViewerとReliability Monitorは過去に何が起きたかを説明します。
- Device Managerはロールバックを含めドライバー関連の障害を修復します。
- Task SchedulerとServicesは自動実行される処理を制御します。
- レジストリを編集する前には必ずバックアップを取ってください。
