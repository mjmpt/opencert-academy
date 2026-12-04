---
id: netp-l-3.4
exam: netplus
lang: pt-br
title: "Serviços de rede IPv4 e IPv6: DHCP, DNS, NTP e atribuição de endereços"
summary: "Como implementar os serviços de rede essenciais: escopos DHCP, opções, reservas e relay, SLAAC e DHCPv6, registros DNS, zonas e segurança, e a sincronização de horário com NTP."
---

## Cenário

Uma empresa inaugura um novo andar de escritórios com 150 usuários, 40 telefones IP, 20 impressoras e uma rede Wi-Fi de visitantes. No primeiro dia, os notebooks novos recebem endereços na faixa 169.254, os telefones não encontram o servidor de chamadas, usuários de uma VLAN não conseguem resolver nomes internos, e o controlador de domínio registra erros de autenticação porque os switches mostram a hora errada. Cada sintoma aponta para um serviço de rede essencial. O técnico precisa configurar DHCP, DNS e NTP corretamente, para IPv4 e IPv6.

## O que você precisa saber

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

## Como funciona na prática

O técnico configura os serviços do novo andar (usuários na VLAN 10, telefones na VLAN 20, impressoras na VLAN 30, visitantes na VLAN 40):

1. **Escopos DHCP** no servidor central, um por VLAN, com exclusões para os primeiros 20 endereços. Lease de 8 dias para os usuários, 4 horas para os visitantes. Reservas de impressoras pelo endereço MAC. Escopo de telefones com a opção do servidor de chamadas.
2. **Relay** no switch de Camada 3, porque o servidor DHCP fica no data center:

```
interface Vlan10
 ip address 10.10.10.1 255.255.255.0
 ip helper-address 10.0.5.10
interface Vlan20
 ip address 10.10.20.1 255.255.255.0
 ip helper-address 10.0.5.10
```

A falta do relay na VLAN 10 foi a causa dos endereços 169.254.

3. **IPv6**: Router Advertisements com o prefixo `2001:db8:10:10::/64`, a flag O ativada e DHCPv6 stateless entregando os servidores DNS.
4. **DNS**: zona interna `corp.example` com registros A e AAAA para os servidores, registros PTR nas zonas reversas e registros SRV criados pelo Active Directory. A VLAN de visitantes usa apenas resolvedores públicos.
5. **NTP**: dois servidores NTP internos que se sincronizam com fontes públicas stratum 1 e 2; todos os switches e servidores apontam para eles:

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

## Armadilhas comuns

- **Sem relay DHCP em uma VLAN nova.** Os clientes recorrem a endereços APIPA. Configure o helper address.
- **Escopos sobrepostos a endereços estáticos.** Surgem conflitos de endereço. Exclua as faixas estáticas.
- **Registros PTR ausentes.** Algumas aplicações e logs dependem de consultas reversas. Crie as zonas reversas.
- **TTLs DNS longos antes de uma migração.** Os clientes mantêm os endereços antigos por horas. Reduza os TTLs antecipadamente.
- **Dispositivos sem NTP.** A autenticação falha e os logs não podem ser correlacionados. Aponte tudo para as mesmas fontes de tempo.
- **Servidores DHCP não autorizados.** Um roteador doméstico ligado por engano distribui endereços errados. Ative o DHCP snooping nos switches.

## Foco do exame

- Configurar escopos DHCP, exclusões, reservas, tempos de lease, opções e relay.
- Explicar SLAAC, DHCPv6 stateless e stateful, e o endereçamento link-local.
- Escolher tipos de registro DNS, tipos de zona e opções de segurança do DNS (DNSSEC, DoH, DoT).
- Explicar o NTP, os níveis de stratum e por que a sincronização de horário importa.
- Reconhecer sintomas como endereços APIPA e falhas de resolução de nomes.

## Resumo

- O DHCP atribui configurações IPv4 pelo DORA; agentes de relay levam as requisições pelos roteadores.
- Hosts IPv6 usam SLAAC, DHCPv6 stateless ou DHCPv6 stateful.
- Registros DNS associam nomes a endereços e serviços; zonas, TTLs e DNSSEC controlam o comportamento e a confiança.
- O NTP mantém os relógios alinhados para autenticação, logs e certificados.
- Muitos problemas do primeiro dia são relays, registros ou fontes de tempo ausentes.
