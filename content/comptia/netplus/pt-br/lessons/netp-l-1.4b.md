---
id: netp-l-1.4b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.4]
lang: pt-br
title: "Protocolos de serviço e tipos de tráfego"
summary: "Protocolos de diretório, arquivos, e-mail, acesso remoto e banco de dados em contexto, e os tipos de tráfego unicast, multicast, broadcast e anycast."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc2131
    title: "RFC 2131, Dynamic Host Configuration Protocol (IETF)"
    checked: 2026-11-23
    expect: ["lease"]
  - url: https://www.rfc-editor.org/rfc/rfc4291
    title: "RFC 4291, IP Version 6 Addressing Architecture (IETF)"
    checked: 2026-11-23
    expect: ["link-local"]
  - url: https://www.rfc-editor.org/rfc/rfc5424
    title: "RFC 5424, The Syslog Protocol (IETF)"
    checked: 2026-11-23
    expect: ["severity"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Tempestade de broadcast ligada a vídeo multicast mal configurado
Três chamados chegam na mesma manhã. Um notebook novo não encontra uma impressora que funciona no notebook antigo. Um streaming de vídeo para uma sala de treinamento envia os mesmos dados para 40 receptores e satura o switch de acesso. Os servidores de nomes de um provedor de DNS respondem a partir de data centers diferentes, conforme a localização dos usuários. As causas são tipos de tráfego diferentes: uma descoberta por broadcast que para no roteador, um multicast que é inundado porque ninguém o gerencia, e o roteamento anycast. Esta lição posiciona os serviços em seus protocolos e explica os quatro tipos de tráfego.
:::

## Comparar tráfego unicast, broadcast, multicast e anycast

### Tipos de tráfego

| Tipo | Enviado para | Exemplos | Observações |
|---|---|---|---|
| Unicast | Um host específico | Navegação web, SSH | A maior parte do tráfego |
| Broadcast | Todos os hosts da rede local | Requisição ARP, DHCP discover | Só IPv4. O IPv6 não tem broadcast. Para nos roteadores |
| Multicast | Um grupo de hosts interessados | Distribuição de vídeo, hellos de protocolos de roteamento | IPv4 `224.0.0.0/4`, IPv6 `ff00::/8` |
| Anycast | O mais próximo de vários hosts que compartilham um endereço | Resolvedores DNS públicos, CDNs | O roteamento escolhe a instância mais próxima |

O endereço de broadcast Ethernet é `ff:ff:ff:ff:ff:ff`. Um grupo multicast como `224.0.0.5` (todos os roteadores OSPF) é mapeado para um MAC que começa com `01:00:5e`. Switches inundam o multicast em todas as portas, a menos que o **IGMP snooping** permita encaminhar apenas para as portas com receptores interessados. O IPv6 usa multicast intensamente, por exemplo `ff02::1` para todos os nós e `ff02::2` para todos os roteadores, e a RFC 4291 define os escopos multicast e link-local.

### Protocolos de serviço em contexto

**Endereçamento e nomes**
- **DHCP** (UDP 67/68) concede por um período um endereço, máscara, gateway e servidor DNS (RFC 2131). A sequência é Discover, Offer, Request, Acknowledge (DORA).
- **DNS** (UDP/TCP 53) resolve nomes em endereços.
- **NTP** (UDP 123) distribui o horário.

**Acesso remoto e arquivos**
- **SSH** (TCP 22) para shell seguro, com SFTP e SCP rodando sobre ele.
- **Telnet** (TCP 23) e **FTP** (TCP 20, 21) enviam credenciais em texto claro.
- **RDP** (TCP 3389) para a área de trabalho remota do Windows.
- **SMB** (TCP 445) para compartilhamento de arquivos e impressoras do Windows. **NFS** (TCP/UDP 2049) para compartilhamentos de arquivos Unix.
- **TFTP** (UDP 69) para inicializar e carregar firmware sem autenticação.

**E-mail**
- **SMTP** (25, ou 587 para submissão) envia. **POP3** (110) baixa e normalmente apaga. **IMAP** (143) mantém o e-mail no servidor e sincroniza as pastas. As versões seguras usam 465 ou 587 com TLS, 995 e 993.

**Diretório e autenticação**
- **LDAP** (389) consulta um diretório, e o **LDAPS** (636) o criptografa. O **Kerberos** (88) oferece autenticação baseada em tickets. **RADIUS** (UDP 1812/1813) e **TACACS+** (TCP 49) autenticam administradores e acesso à rede.

**Gerenciamento e registro de logs**
- **SNMP** (UDP 161 para consultas, 162 para traps) monitora dispositivos. O **Syslog** (UDP 514) encaminha logs, com níveis de severidade de 0 (emergência) a 7 (debug), conforme definido na RFC 5424.

**Voz e tempo real**
- **SIP** (5060/5061) estabelece chamadas, e o **RTP** transporta o áudio e o vídeo. Ambos são sensíveis ao jitter.

### Portas comuns de banco de dados

Microsoft SQL Server 1433, Oracle 1521, MySQL 3306, PostgreSQL 5432.

### Serviços de Camada 3 e descoberta

O ICMP oferece diagnósticos (echo request e reply, destination unreachable, time exceeded). O ARP mapeia IPv4 para MAC. No IPv6, o Neighbor Discovery (ICMPv6) substitui o ARP e também anuncia roteadores.

## Mapear protocolos de serviço aos padrões de tráfego

**Chamado 1: a impressora.** O notebook antigo descobre a impressora por um protocolo baseado em broadcast (como a consulta de nomes NetBIOS ou o multicast mDNS). O notebook novo está em outra VLAN. Broadcasts e multicast link-local não atravessam o roteador, então a descoberta falha. A correção é usar o IP ou o nome DNS da impressora, ou configurar um relay de descoberta.

```
C:\> arp -a
Interface: 10.10.10.55 --- 0x7
  Internet Address      Physical Address      Type
  10.10.10.1            00-aa-bb-11-22-33     dynamic
  10.10.10.255          ff-ff-ff-ff-ff-ff     static
  224.0.0.22            01-00-5e-00-00-16     static
```

As duas últimas linhas mostram o endereço de broadcast e um grupo multicast IGMP mapeado para o prefixo MAC `01-00-5e`.

**Chamado 2: o streaming.** Enviar 4 Mbps em unicast para 40 receptores exige 160 Mbps do remetente. O multicast exige apenas 4 Mbps do remetente, porque a rede replica o fluxo. Mas, sem IGMP snooping, o switch trata o multicast desconhecido como broadcast e o inunda em todas as portas, incluindo os PCs que não se inscreveram. Ativar o snooping e um IGMP querier resolve:

```
ip igmp snooping
ip igmp snooping vlan 40
show ip igmp snooping groups
Vlan  Group          Type  Ports
40    239.10.10.10   igmp  Gi1/0/12, Gi1/0/14
```

**Chamado 3: anycast.** Vários data centers anunciam o mesmo endereço, por exemplo `192.0.2.53`, a partir de locais diferentes, usando BGP. O tráfego de cada usuário segue a rota mais curta até uma instância próxima. Se um data center cai, o anúncio dele é retirado e os usuários migram automaticamente. O anycast atende muito bem trocas curtas e sem estado, como as do DNS.

Uma consulta com dig confirma a identidade do servidor que respondeu, se o provedor oferecer um nome de diagnóstico, e o `traceroute` mostra últimos saltos diferentes a partir de cidades diferentes.

### Lendo uma troca DHCP

Em um cliente que acabou de entrar na rede, os quatro passos DORA aparecem assim em uma captura. Repare que as duas primeiras mensagens são broadcasts, porque o cliente ainda não tem endereço:

```
1 0.0.0.0        > 255.255.255.255  DHCP Discover  (client MAC aa:bb:cc:00:11:22)
2 10.10.10.2     > 255.255.255.255  DHCP Offer     (offers 10.10.10.55, lease 8 hours)
3 0.0.0.0        > 255.255.255.255  DHCP Request   (asks for 10.10.10.55)
4 10.10.10.2     > 255.255.255.255  DHCP ACK       (gateway 10.10.10.1, DNS 10.10.10.2)
```

Se o servidor DHCP estiver em outra rede, o roteador precisa de um **DHCP relay** (`ip helper-address` em dispositivos estilo Cisco), que converte o broadcast em unicast para o servidor. Sem ele, os clientes dessa VLAN recorrem a um endereço privado automático na faixa `169.254.0.0/16` e não alcançam nada fora do seu segmento.

### Escolhendo o tipo de tráfego

| Objetivo | Use |
|---|---|
| Falar com um host | Unicast |
| Descobrir hosts em um segmento | Broadcast (IPv4) ou multicast (IPv6) |
| Enviar um fluxo para muitos | Multicast |
| Alcançar o mais próximo entre várias réplicas | Anycast |

Em redes sem fio lentas, procure protocolos ruidosos como mDNS, NetBIOS e SSDP consumindo airtime.

:::predict Por que o IPv6 substitui broadcasts do IPv4 por grupos multicast?
O multicast entrega pacotes apenas aos nós inscritos em vez de interromper todos os hosts da sub-rede.
:::

:::warning Evitar encaminhar multicast irrestrito por enlaces WAN lentos
- **Esperar broadcasts entre VLANs.** Cada VLAN é um domínio de broadcast. Roteadores param os broadcasts.
- **Multicast sem IGMP snooping.** Ele se comporta como broadcast nos switches.
- **Procurar broadcast no IPv6.** O IPv6 o substituiu por multicast.
- **Escolher POP3 para usuários com vários dispositivos.** O IMAP mantém uma única visão entre os dispositivos.
- **Enviar credenciais por Telnet, FTP ou HTTP.** Use SSH, SFTP ou FTPS, e HTTPS.
- **Tratar o anycast como balanceamento de carga de sessões.** Uma mudança de rota no meio da sessão pode levar uma conexão TCP para outra instância; por isso o anycast serve a trocas curtas e sem estado.
:::

:::exam-lens Distinguir tipos de entrega de tráfego e serviços de rede
- Identificar unicast, broadcast, multicast e anycast a partir de uma descrição e dar um exemplo.
- Associar um protocolo à sua finalidade e porta, incluindo as alternativas seguras.
- Explicar o que fazem o DORA do DHCP, o IGMP snooping e o ARP.
- Prever se a descoberta por broadcast ou por multicast funciona entre VLANs e roteadores.
- Escolher entre POP3 e IMAP, ou entre RADIUS e TACACS+, a partir de um requisito.

Pontos principais:

- Unicast é um para um, broadcast é um para todos no segmento, multicast é um para um grupo e anycast é um para o mais próximo.
- O IPv6 usa multicast e não tem broadcast.
- O DHCP usa DORA, o DNS resolve nomes, o NTP sincroniza o horário, o SNMP monitora e o syslog coleta logs.
- Protocolos seguros (SSH, HTTPS, LDAPS, SNMPv3, IMAPS) substituem os de texto claro.
- O IGMP snooping impede que o multicast seja inundado em todas as portas do switch.
:::
