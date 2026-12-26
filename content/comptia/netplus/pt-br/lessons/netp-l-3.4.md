---
id: netp-l-3.4
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-3.4]
lang: pt-br
title: "Serviços de rede IPv4 e IPv6: DHCP, DNS, NTP e atribuição de endereços"
summary: "Como implementar os serviços de rede essenciais: escopos DHCP, opções, reservas e relay, SLAAC e DHCPv6, registros DNS, zonas e segurança, e a sincronização de horário com NTP."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc2131
    title: "RFC 2131, Dynamic Host Configuration Protocol"
    checked: 2026-11-24
    expect: ["dynamic host configuration protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc4862
    title: "RFC 4862, IPv6 Stateless Address Autoconfiguration"
    checked: 2026-11-24
    expect: ["stateless address autoconfiguration"]
  - url: https://www.rfc-editor.org/rfc/rfc1035
    title: "RFC 1035, Domain names: implementation and specification"
    checked: 2026-11-24
    expect: ["domain names"]
  - url: https://www.rfc-editor.org/rfc/rfc5905
    title: "RFC 5905, Network Time Protocol Version 4"
    checked: 2026-11-24
    expect: ["network time protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc8415
    title: "RFC 8415, Dynamic Host Configuration Protocol for IPv6 (DHCPv6)"
    checked: 2026-11-24
    expect: ["dhcpv6"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Estações da filial recebem endereços APIPA 169.254.x.x
Uma empresa inaugura um novo andar de escritórios com 150 usuários, 40 telefones IP, 20 impressoras e uma rede Wi-Fi de visitantes. No primeiro dia, os notebooks novos recebem endereços na faixa 169.254, os telefones não encontram o servidor de chamadas, usuários de uma VLAN não conseguem resolver nomes internos, e o controlador de domínio registra erros de autenticação porque os switches mostram a hora errada. Cada sintoma aponta para um serviço de rede essencial. O técnico precisa configurar DHCP, DNS e NTP corretamente, para IPv4 e IPv6.
:::

## Operar DHCP DORA, registros DNS, NTP e IPv6 SLAAC

### DHCP para IPv4

O **Dynamic Host Configuration Protocol** atribui automaticamente as configurações IP. A troca é **DORA**: **Discover** (broadcast do cliente), **Offer** (o servidor propõe um endereço), **Request** (o cliente o solicita) e **Acknowledge** (o servidor confirma). Os clientes usam UDP 68, e os servidores UDP 67.

- Um **escopo** é uma faixa de endereços para uma sub-rede, com **exclusões** para os dispositivos com endereço estático.
- Uma **reserva** sempre dá a um dispositivo (identificado pelo endereço MAC) o mesmo endereço, o que é útil para impressoras.
- O **tempo de concessão (lease)** controla por quanto tempo o cliente mantém o endereço; os clientes renovam na metade do lease. Leases curtos servem bem para redes de visitantes; leases mais longos servem para escritórios estáveis.
- As **opções** entregam configurações: gateway padrão (opção 3), servidores DNS (opção 6), nome de domínio (opção 15), servidores NTP (opção 42) e opções de fabricante, como um servidor de chamadas ou um servidor TFTP para telefones (por exemplo, a opção 150 em alguns sistemas de telefonia, ou a opção 66).
- Um cliente que não consegue alcançar um servidor DHCP se atribui um endereço **APIPA** (link-local) na faixa **169.254.0.0/16**, que funciona apenas no segmento local.

**DHCP relay**: o DHCP Discover é um broadcast e não atravessa roteadores. Um roteador ou switch de Camada 3 com um **agente de relay** (muitas vezes configurado como endereço "IP helper") o encaminha como unicast para um servidor DHCP central e informa ao servidor de qual sub-rede veio a requisição.

### Atribuição de endereços IPv6

- **SLAAC** (stateless address autoconfiguration): o roteador envia **Router Advertisements** com o prefixo; o host constrói o próprio endereço (com um identificador de interface aleatório ou baseado em privacidade) e usa o roteador como gateway.
- **DHCPv6 stateless**: SLAAC para o endereço, e DHCPv6 para opções extras, como os servidores DNS.
- **DHCPv6 stateful**: o servidor atribui endereços, como o DHCP para IPv4.
- As flags M e O do Router Advertisement dizem aos hosts qual método usar. Toda interface IPv6 também tem um endereço **link-local** em **fe80::/10**.

### DNS

O **Domain Name System** associa nomes a endereços e a outras informações, em UDP e TCP na porta **53**.

| Registro | Finalidade |
|---|---|
| A / AAAA | Nome para endereço IPv4 / IPv6 |
| CNAME | Alias para outro nome |
| MX | Servidores de e-mail de um domínio |
| TXT | Texto, usado por SPF, DKIM e verificação de domínio |
| PTR | Endereço para nome (consulta reversa) |
| NS | Servidores de nomes de uma zona |
| SOA | Início de autoridade: número de série e temporizadores da zona |
| SRV | Localização de um serviço (host e porta), usado pelo Active Directory e por VoIP |

**Zonas**: zonas **diretas** (nomes para endereços) e **reversas** (endereços para nomes). Um servidor **primário** mantém a cópia gravável; servidores **secundários** recebem cópias por **transferência de zona**. Resolvedores **recursivos** consultam respostas em nome dos clientes; servidores **autoritativos** respondem pelas próprias zonas. O **TTL** define por quanto tempo as respostas ficam em cache. O **DNS split-horizon** dá aos usuários internos respostas internas. Recursos de segurança: o **DNSSEC** assina os registros para que os resolvedores verifiquem a autenticidade; o **DNS sobre HTTPS (DoH)** e o **DNS sobre TLS (DoT, porta 853)** criptografam as consultas.

### NTP

O **Network Time Protocol** (UDP **123**) sincroniza os relógios. O **stratum** descreve a distância até um relógio de referência: stratum 0 é o relógio (GPS, atômico), servidores stratum 1 se conectam a ele diretamente, e assim por diante. A hora correta importa para a autenticação (o Kerberos rejeita grandes diferenças de relógio), a correlação de logs, os certificados e as tarefas agendadas. Use pelo menos duas ou três fontes NTP internas que se sincronizem com servidores superiores confiáveis; o **NTS** (Network Time Security) acrescenta autenticação.

### Gerenciamento de endereços IP

À medida que as redes crescem, as planilhas de endereços ficam desatualizadas. Uma ferramenta de **IPAM** acompanha sub-redes, escopos DHCP, reservas e registros DNS em um único lugar, muitas vezes integrando-se aos servidores DHCP e DNS, e mostra quais endereços estão livres. Ela ajuda a evitar conflitos e acelera o planejamento de novas VLANs.

```oca-walkthrough
{
  "id": "netp-l-3-4-dhcp-dora",
  "mode": "flow",
  "platform": "Fluxo de lease DHCPv4",
  "title": "Atribuição de endereço em quatro passos DHCP DORA",
  "caption": "Clientes passam de sem IP para lease ativo em quatro pacotes.",
  "trademark": "Diagrama ilustrativo alinhado aos tópicos do exame CompTIA Network+ (N10-009). CompTIA e Network+ são marcas registradas da CompTIA, Inc. A OpenCert Academy não é afiliada à CompTIA.",
  "nodes": [
    {
      "id": "disc",
      "label": "D: Discover",
      "sub": "Broadcast cliente"
    },
    {
      "id": "off",
      "label": "O: Offer",
      "sub": "Oferta servidor"
    },
    {
      "id": "req",
      "label": "R: Request",
      "sub": "Confirmação cliente"
    },
    {
      "id": "ack",
      "label": "A: Acknowledge",
      "sub": "Lease ativo"
    }
  ],
  "steps": [
    {
      "label": "1. DHCPDISCOVER",
      "note": "Cliente envia broadcast na UDP 67 (relays encaminham por unicast).",
      "activeNodes": [
        "disc"
      ]
    },
    {
      "label": "2. DHCPOFFER",
      "note": "Servidor oferece IP, máscara, duração e opções na UDP 68.",
      "activeNodes": [
        "off"
      ]
    },
    {
      "label": "3. DHCPREQUEST",
      "note": "Cliente confirma formalmente a oferta escolhida.",
      "activeNodes": [
        "req"
      ]
    },
    {
      "label": "4. DHCPACK",
      "note": "Servidor confirma o lease com gateway e DNS.",
      "activeNodes": [
        "ack"
      ]
    }
  ]
}
```

## Implantar agentes de relay e infraestrutura redundante de serviços

O técnico configura os serviços para o novo andar (VLAN 10 para usuários, VLAN 20 para telefones, VLAN 30 para impressoras, VLAN 40 para visitantes):

1. **Escopos DHCP** no servidor central, um por VLAN, com exclusão dos primeiros 20 endereços. Lease de 8 dias para usuários e 4 horas para visitantes. Reservas de impressora pelo endereço MAC. Escopo de telefones com a opção do servidor de chamadas.
2. **Relay** no switch de camada 3, pois o servidor DHCP fica no data center:

```
interface Vlan10
 ip address 10.10.10.1 255.255.255.0
 ip helper-address 10.0.5.10
interface Vlan20
 ip address 10.10.20.1 255.255.255.0
 ip helper-address 10.0.5.10
```

A falta do relay na VLAN 10 causou os endereços 169.254.

3. **IPv6**: anúncios de roteador com o prefixo `2001:db8:10:10::/64`, flag O ativada e DHCPv6 stateless fornecendo servidores DNS.
4. **DNS**: zona interna `corp.example` com registros A e AAAA para servidores, registros PTR nas zonas reversas e registros SRV criados pelo Active Directory. A VLAN de visitantes usa apenas resolvedores públicos.
5. **NTP**: dois servidores NTP internos sincronizam com fontes públicas stratum 1 e 2; todos os switches e servidores apontam para eles:

```
ntp server 10.0.5.20
ntp server 10.0.5.21
clock timezone UTC 0
```

Teste a partir de um cliente:

```
ipconfig /all          (endereço, gateway, DNS vindos do DHCP)
nslookup fileserver.corp.example
nslookup 10.0.5.30     (consulta reversa)
w32tm /query /status   (fonte de tempo e deslocamento)
```

Configure o relay DHCP (`ip helper-address`) nos roteadores remotos para converter broadcasts em unicast.

:::predict Quais quatro mensagens concluem em ordem uma concessão DHCPv4 padrão?
Discover, Offer, Request e Acknowledge (DORA).
:::

:::warning Evitar criar pools DHCP sem excluir IPs estáticos de infraestrutura
- **Sem relay DHCP em uma VLAN nova.** Os clientes recorrem a endereços APIPA. Configure o helper address.
- **Escopos sobrepostos a endereços estáticos.** Surgem conflitos de endereço. Exclua as faixas estáticas.
- **Registros PTR ausentes.** Algumas aplicações e logs dependem de consultas reversas. Crie as zonas reversas.
- **TTLs DNS longos antes de uma migração.** Os clientes mantêm os endereços antigos por horas. Reduza os TTLs antecipadamente.
- **Dispositivos sem NTP.** A autenticação falha e os logs não podem ser correlacionados. Aponte tudo para as mesmas fontes de tempo.
- **Servidores DHCP não autorizados.** Um roteador doméstico ligado por engano distribui endereços errados. Ative o DHCP snooping nos switches.
:::

:::exam-lens Diagnosticar relays DHCP, registros DNS e atribuição IPv6
- Configurar escopos DHCP, exclusões, reservas, tempos de lease, opções e relay.
- Explicar SLAAC, DHCPv6 stateless e stateful, e o endereçamento link-local.
- Escolher tipos de registro DNS, tipos de zona e opções de segurança do DNS (DNSSEC, DoH, DoT).
- Explicar o NTP, os níveis de stratum e por que a sincronização de horário importa.
- Reconhecer sintomas como endereços APIPA e falhas de resolução de nomes.

Pontos principais:

- O DHCP atribui configurações IPv4 pelo DORA; agentes de relay levam as requisições pelos roteadores.
- Hosts IPv6 usam SLAAC, DHCPv6 stateless ou DHCPv6 stateful.
- Registros DNS associam nomes a endereços e serviços; zonas, TTLs e DNSSEC controlam o comportamento e a confiança.
- O NTP mantém os relógios alinhados para autenticação, logs e certificados.
- Muitos problemas do primeiro dia são relays, registros ou fontes de tempo ausentes.
:::
