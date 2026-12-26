---
id: ccnaauto-l-6.1
exam: ccna-auto
exam_version: v1.1
lang: ja
objective_ids:
- ccnaauto-6.1
- ccnaauto-6.2
- ccnaauto-6.3
- ccnaauto-6.4
- ccnaauto-6.5
title: 同一ネットワーク内の通信とルーターを経由する通信を追う
summary: MACアドレス、VLAN、IP経路を手掛かりに、通信を中継する機器と各プレーンの役割を確認します。
scenario: An automation job can reach a controller but cannot reach one group of managed devices. The engineer is given a topology diagram, VLAN
  assignments, interface addresses, routes, and management endpoints.
sources:
- url: https://www.cisco.com/c/en/us/td/docs/routers/ios-xe/lan-wan/lan-wan/m_lsw-conf-rout-vlan.html
  title: Configuring Routing Between VLANs, Cisco IOS XE
  checked: 2026-12-19
  expect:
  - logically segmented
  - broadcast domain
- url: https://www.cisco.com/c/en/us/support/docs/ip/routing-information-protocol-rip/13788-3.html
  title: Configure IP Addresses and Unique Subnets for New Users
  checked: 2026-12-19
  expect:
  - network portion and host portion
  - subnet mask
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
origin: ai-draft
status: draft
---
:::brief シナリオ
自動化hostからcontrollerへ届きますが、管理対象deviceの一部へは到達できません。topology図、VLAN割当、interface address、route、管理endpointが与えられています。
:::

## 知っておくこと
### MAC addressとVLANはlocal転送範囲を識別する
MAC addressはdata link層のnetwork interfaceを識別します。Ethernet switchはportでsource MACを学習し、VLAN内でframeを転送します。tableはMAC addressとVLANの組を出力portへ対応させます。unknown unicastやbroadcastはswitch動作に従い該当VLAN内でfloodされます。MAC addressはrouting網全体で一意にdeviceを識別せず、virtual interface移動や交換で変わる場合もあります。

VLANは論理的なLayer 2 broadcast domainです。物理場所にかかわらずswitch portと接続systemをまとめます。Access portは通常設定済み一つのVLANを扱います。Trunkはnetwork機器間で複数VLANを運び、tagでVLAN IDを保ちます。trunk両端で許可VLANとnative VLAN動作を一致させます。portが誤VLANに属すと、正しいIPを設定してもlocal gatewayへ届かない場合があります。

VLANは分割しbroadcast範囲を制限しますが、routingされたsegment間のsecurity policyそのものではありません。VLAN間通信にはLayer 3 routing機能が必要で、firewall policyを通る場合があります。switch portがupだから二つのdeviceが通信できると決めつけないでください。VLAN ID、port mode、trunk許可、gateway位置を確認します。

### IP address、prefix、route、gatewayがLayer 3経路を決める
IP addressはIP network内のinterfaceを識別します。prefix lengthまたはsubnet maskがnetwork部分とhost部分を分けます。deviceは宛先がlocalかrouter経由か判断します。Default gatewayはlocal subnet外宛先に使うnext-hop routerです。

Routeはdestination prefixをnext-hopまたは出力interfaceへ対応させます。routerは宛先addressとrouting tableを照合し、routing policyと到達性に従って最長一致routeを選びます。hostのaddressが正しくてもprefixやgatewayが誤ることがあります。local peerへ届いてもcontrollerやdevice管理subnetへ失敗する場合があります。

往復両方向を追います。送信hostには宛先routeが必要です。宛先networkには送信元へのreturn routeが必要で、firewallは必要flowを許可しなければなりません。非対称routeはstateful deviceが応答をdropする原因になります。NATがaddressを書き換えるとendpoint側に自動化hostと異なるsourceが見えます。各境界の実際routeとaddressを確認します。

IPv4とIPv6ではaddress長や設定細部が異なりますが、両者ともprefixとrouteを使います。addressの見た目からnetworkを推定しないでください。prefixを読みます。たとえば `/24` prefixは先頭24bitを共有します。IPv4 `/32` は単一host routeです。管理endpointがlocalかrouting対象か検証するには正確なprefix計算が重要です。

### Network機器は異なる転送とpolicy役割を担う
Layer 2 switchはMAC学習でVLAN内frameを転送します。Layer 3 switchはIP network間routingもできます。Routerはrouteに基づきnetwork間でpacketを転送し、異なるrouting domainを接続できます。Firewallはflow、state、application identityに対するsecurity policyを適用します。Load balancerはservice instance間でapplication要求を分散し、TLS終端やsession affinityを担う場合があります。

一つの物理または仮想製品が複数役割を統合する場合でも、論理機能は別です。firewallがroutingすることも、switchがaccess controlを提供することもあります。load balancerはhealth checkを行う場合があります。障害時には失敗hopの責任機能と証拠を特定します。Firewall flow拒否はroute欠落やbackend health失敗と異なります。

### Topology図を装飾でなく経路として解釈する
label、interface名、link種別、VLAN ID、subnet、gateway、security境界を読みます。clientからAPIまたはdeviceへの経路を追います。代替linkとfailover場所を確認します。図中の線が交差しても、接続点記号がなければ接続とは限りません。addressがdevice interface、subnet、virtual serviceのどれか判別します。

sourceとdestinationを印し、各hopを追跡します。各Layer 2 segmentでVLANとMAC学習を確認します。Layer 3境界でprefix、next hop、routeを調べます。security境界ではpolicyとstateを確認します。load balancerではvirtual service、pool、backend healthを見ます。proxyでは名前解決と外向き経路を確認します。図を検証可能な到達性質問に分解できます。

### Management、control、data planeを区別する
Management planeは設定、監視、管理アクセスを運びます。Control planeはrouting protocolを含むnetwork topologyとforwarding pathを判断します。Data planeは決定に従いpacketを転送します。controllerはmanagementまたはcontrol機能を集中できますが、planeは必ずしも別の物理boxを意味しません。

自動化jobはAPIやdevice interfaceへmanagement plane経由で接続することが多いですが、通信はdata-plane転送とcontrol-plane routeに依存します。management APIが正常でもdevice forwardingは壊れている場合があります。user通信が動いてもmanagement routeがblockされることもあります。taskが必要とするflowとplaneを試します。SSHやHTTPS成功をuser trafficの正常経路の証明にしないでください。

| 図での証拠 | 想定layerまたは機能 | 次の確認 |
| --- | --- | --- |
| 想定外portでMAC学習 | Layer 2 switching | 配線、VLAN、interface状態を追う |
| local peerだけ到達可能 | IP prefixまたはgateway | address、mask、default routeを比較 |
| routeがあり通信拒否 | Firewallまたはsecurity policy | source、destination、port、state確認 |
| API名解決後に接続失敗 | routing、ACL、TLS、listener | DNS、route、policy、endpoint healthを追う |
| Load balancer poolにhealthy memberなし | load balancerまたはapplication | health checkとserver状態を調査 |

## 実務での手順
管理到達性では、自動化host addressとprefixを管理subnetに照合します。gatewayとdevice subnetへのrouteを確認します。switch portのVLANとtrunk linkを調べます。topologyに沿ってrouterとfirewallを進み、管理protocolのdestination portとreturn pathを検証します。controller前段にload balancerやproxyがあればservice nameとbackend healthを別々に試します。

endpointにTCP接続が届かない時は資格情報変更ではなくhopごとに確認します。特にNATがある場合、各routing境界で観測されるsource addressを記録します。API接続はできてもconfiguration taskがdeviceへ届かない場合、controllerの管理経路は自動化hostと別かもしれません。双方を検証します。

:::warning よくある誤り
- MAC addressを全routing網で使える識別子と考える。
- switch port upならVLANも正しいと思う。
- 一方向だけ追跡しreturn routeやfirewall stateを無視する。
- prefixやsubnet maskなしでIP addressを読む。
- Firewall、routing、load balancing、proxyを混同する。
- junction記号なしの交差線を接続とみなす。
- Management accessでdata-plane forwardingも正常と判断する。
:::

:::exam-lens 試験で確認すること
- MAC学習、VLAN分割、trunk状況を説明する。
- 経路上のIP address、prefix、gateway、routeを解釈する。
- switch、router、firewall、load balancerを区別する。
- Topologyを追い、障害境界候補を特定する。
- Management、control、data planeの動作を分離する。
:::

:::predict 10.44.18.27/24 のデバイスには VLAN 318 のノート PC から到達できますが、VLAN 410 の自動化ホストからは到達できません。ホストはゲートウェイ 10.44.10.1 に到達できます。ルーターには 10.44.18.0/24 への経路があり、ファイアウォール ログには試行した SSH 接続のセッションがありません。同僚の一人はデバイスのマスク変更を提案し、別の同僚はスイッチのトランク確認を提案しています。両方の説明を最もよく切り分ける確認は何ですか？
既存の経路がありファイアウォール セッションがないため、直近の不足箇所は送信元側の転送またはポリシーです。まず自動化ホストの経路、選択された送信元アドレス、VLAN 410 のゲートウェイ経路を確認します。次に、ルーターがその送信元をファイアウォールへ転送するか、ポリシーが TCP 22 を許可する設計か確認します。VLAN 318 のホストから到達でき、デバイスのアドレスも示された /24 に属するため、デバイスのマスクが原因だという根拠はありません。
:::

## 判断ラボ

```oca-lab
{
  "id": "ccnaauto-6-1-vlan-path-branch",
  "type": "branch",
  "title": "管理経路を追跡する",
  "start": "source",
  "nodes": {
    "source": {
      "prompt": "VLAN 410 のホストは 10.44.10.1 に到達しますが、ファイアウォールに SSH セッションがありません。まずどの証拠を集めますか？",
      "choices": [
        {
          "label": "ホスト経路、選択された送信元アドレス、ゲートウェイから先への転送経路を確認する",
          "verdict": "best",
          "outcome": "送信元経路を確認",
          "explain": "ゲートウェイ到達で証明できるのはローカル ホップだけです。送信元選択とその先の転送は未確認です。",
          "next": "policy"
        },
        {
          "label": "対象デバイスのマスクを VLAN 410 に合わせて変更する",
          "verdict": "avoid",
          "outcome": "根拠のないエンドポイント変更",
          "explain": "デバイスは指定された /24 にあり、VLAN 318 からすでに到達可能です。この変更を裏付ける証拠はありません。"
        }
      ]
    },
    "policy": {
      "prompt": "ルーティングはホストの送信元をファイアウォールへ送りますが、この管理フローに対するポリシー ルールがありません。安全な解決策は何ですか？",
      "choices": [
        {
          "label": "VLAN 410 からデバイス サブネットへのすべてのトラフィックを許可する",
          "verdict": "avoid",
          "outcome": "範囲が広すぎる",
          "explain": "証拠が示すのは特定の管理フローであり、VLAN 全体への無制限アクセスではありません。"
        },
        {
          "label": "必要な送信元とデバイスに限定した承認済み SSH ルールを申請し、戻りトラフィックを検証する",
          "verdict": "best",
          "outcome": "限定した経路を復旧",
          "explain": "観測された経路にルールを合わせ、最小権限を保ちながら応答経路も確認できます。"
        }
      ]
    }
  }
}
```

## まとめ
- VLANとMAC学習がlocal Layer 2転送を制御します。
- Prefix、route、gatewayがLayer 3経路を決めます。
- 一製品が統合してもnetwork機器の論理役割は異なります。
- Topology図を境界ごとにhop単位で追います。
- Managementアクセスとuser data転送は異なるnetwork機能に依存します。
