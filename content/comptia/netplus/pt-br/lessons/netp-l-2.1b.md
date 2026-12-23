---
id: netp-l-2.1b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-2.1]
lang: pt-br
title: "Seleção de rotas, NAT em roteadores e redundância de primeiro salto"
summary: "Como os roteadores escolhem entre rotas concorrentes, como o NAT e o PAT são configurados e como o HSRP e o VRRP mantêm vivo um gateway padrão."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc9568
    title: "RFC 9568, Virtual Router Redundancy Protocol Version 3 for IPv4 and IPv6 (IETF)"
    checked: 2026-12-23
    expect: ["Active Router"]
  - url: https://www.cisco.com/c/en/us/td/docs/routers/ios-xe/network-services/network-services/m_fhp-hsrp-0.html
    title: "Configuring HSRP (Cisco IOS XE)"
    checked: 2026-12-23
    expect: ["First Hop Redundancy Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc2663
    title: "RFC 2663, IP Network Address Translator Terminology and Considerations (IETF)"
    checked: 2026-12-23
    expect: ["nat"]
  - url: https://www.rfc-editor.org/rfc/rfc5880
    title: "RFC 5880, Bidirectional Forwarding Detection (BFD) (IETF)"
    checked: 2026-12-23
    expect: ["bidirectional forwarding detection"]
  - url: https://www.rfc-editor.org/rfc/rfc1812
    title: "RFC 1812, Requirements for IP Version 4 Routers (IETF)"
    checked: 2026-12-23
    expect: ["router"]
  - url: https://www.cisco.com/c/en/us/td/docs/routers/ios-xe/ip-addressing/ip-addressing/m_iadnat-stateful-int-chass.html
    title: "Configuring Stateful Interchassis Redundancy (Cisco IOS XE)"
    checked: 2026-12-23
    expect: ["NAT sessions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Failover de roteador gera queda de 45 segundos sem FHRP
Às 03:12, o roteador principal de uma filial perde energia. O telefone do helpdesk começa a tocar: ninguém alcança a Internet, mesmo com um segundo roteador instalado ao lado. Os hosts têm `192.168.10.1` configurado como gateway padrão, e esse endereço estava no roteador que morreu. O segundo roteador está saudável, mas ocioso. A filial precisa de um endereço de gateway que se mova automaticamente, e, já que o engenheiro está no local, a regra de NAT overload do equipamento com falha precisa ser reproduzida no equipamento de standby.
:::

## Configurar redundância de gateway com HSRP, VRRP e pools NAT

### A ordem de seleção de rotas

Quando um roteador tem mais de um candidato para um destino, ele aplica estes critérios, nesta ordem:

1. **Correspondência de prefixo mais longo.** `/28` vence `/24`, que vence `0.0.0.0/0`, independentemente do protocolo.
2. **Distância administrativa.** Entre rotas com o mesmo tamanho de prefixo, vence a menor AD.
3. **Métrica.** Entre rotas do mesmo protocolo, vence a menor métrica.
4. **Métricas iguais.** O roteador pode instalar várias rotas e balancear a carga.

Uma tabela de exemplo:

| Rota | Origem | AD | Métrica |
|---|---|---|---|
| 10.5.0.0/16 | OSPF | 110 | 30 |
| 10.5.1.0/24 | RIP | 120 | 2 |
| 10.5.0.0/16 | Estática (flutuante) | 200 | 0 |

Um pacote para `10.5.1.20` segue a rota RIP `/24`, porque é mais específica, mesmo que o OSPF tenha AD menor. Um pacote para `10.5.9.9` usa a rota OSPF `/16`, já que a rota estática tem AD mais alta e não é instalada.

### Decisões baseadas em política e na origem

Normalmente o roteamento usa apenas o endereço de destino. O **roteamento baseado em política** (PBR) pode escolher um próximo salto com base no endereço de origem, na porta ou no protocolo, por exemplo enviando o tráfego dos visitantes por um link mais barato. **Rotas estáticas para null** (`Null0`) descartam tráfego deliberadamente.

### NAT em um roteador

- **Inside local**: o endereço privado de um host interno.
- **Inside global**: o endereço público que o representa.
- **Outside global**: o endereço real do host externo.

Padrão de configuração, usando overload na interface externa:

```
interface GigabitEthernet0/0
 ip address 198.51.100.2 255.255.255.252
 ip nat outside
interface GigabitEthernet0/1
 ip address 192.168.10.2 255.255.255.0
 ip nat inside
access-list 1 permit 192.168.10.0 0.0.0.255
ip nat inside source list 1 interface GigabitEthernet0/0 overload
```

O redirecionamento de porta para um servidor web é uma entrada estática:

```
ip nat inside source static tcp 192.168.10.50 443 198.51.100.2 443
```

### Protocolos de redundância de primeiro salto (FHRP)

Os hosts têm um único endereço de gateway padrão e não conseguem trocá-lo rapidamente. Um FHRP dá a dois ou mais roteadores um **IP virtual** e um **MAC virtual** compartilhados. Um roteador fica ativo, e os outros ficam em standby e assumem se as mensagens Hello pararem.

| Protocolo | Padrão | Papéis | Observações |
|---|---|---|---|
| HSRP | Proprietário Cisco | Ativo, standby | A versão 2 oferece suporte a IPv6 |
| VRRP | Aberto (RFC 5798) | Master, backup | Multifabricante, protocolo IP 112 |
| GLBP | Proprietário Cisco | Gateway virtual ativo mais forwarders | Balanceia carga dando MACs virtuais diferentes |

A prioridade decide o roteador ativo (vence o maior, padrão 100). O **preemption** permite que um roteador de prioridade mais alta retome o papel depois da recuperação. Os hosts mantêm o mesmo IP e o mesmo MAC de gateway, então o cache ARP continua válido.

### Outras ferramentas de redundância e de caminho

- **Múltiplas rotas padrão** com AD diferentes para um ISP principal e um secundário.
- **Agregação de links** para links redundantes entre switches.
- **IP SLA ou tracking** remove uma rota estática quando um alvo remoto para de responder, para que uma rota flutuante possa assumir (o link pode estar "up" enquanto o ISP está fora).
- **BFD** (RFC 5880) detecta falhas em milissegundos e avisa os protocolos de roteamento.

## Evitar roteamento assimétrico e perda de rotas de retorno

O engenheiro configura o VRRP nos dois roteadores da filial, com o IP virtual `192.168.10.1`. Os endereços reais das interfaces passam a ser `.2` e `.3`.

```
R1(config)# interface GigabitEthernet0/1
R1(config-if)# ip address 192.168.10.2 255.255.255.0
R1(config-if)# vrrp 10 ip 192.168.10.1
R1(config-if)# vrrp 10 priority 110
R2(config)# interface GigabitEthernet0/1
R2(config-if)# ip address 192.168.10.3 255.255.255.0
R2(config-if)# vrrp 10 ip 192.168.10.1
```

Verificação:

```
R1# show vrrp brief
Interface   Grp Pri Time Own Pre State   Master addr     Group addr
Gi0/1       10  110 3570      Y   Master  192.168.10.2    192.168.10.1
R2# show vrrp brief
Gi0/1       10  100 3609      Y   Backup  192.168.10.2    192.168.10.1
```

Quando o R1 perde energia, o R2 deixa de receber anúncios, espera cerca de três vezes o intervalo de anúncio e se torna o master. Em um PC, o failover é quase invisível:

```
C:\> arp -a 192.168.10.1
  192.168.10.1   00-00-5e-00-01-0a   dynamic
```

O MAC `00-00-5e-00-01-0a` é o MAC virtual IPv4 do VRRP para o grupo 10. Os clientes mantêm o gateway virtual enquanto o equipamento de standby assume. O tráfego pode ser interrompido durante a detecção da falha e a convergência. Meça esse intervalo e verifique se as sessões NAT existentes sobrevivem.

A configuração de NAT também é copiada para o R2, e uma rota estática com tracking é usada para o link do ISP:

```
ip sla 1
 icmp-echo 198.51.100.1 source-interface GigabitEthernet0/0
 frequency 5
ip sla schedule 1 life forever start-time now
track 1 ip sla 1 reachability
ip route 0.0.0.0 0.0.0.0 198.51.100.1 track 1
ip route 0.0.0.0 0.0.0.0 203.0.113.1 250
```

Se o próximo salto do ISP parar de responder a pings pelo período configurado, a rota com tracking é retirada e a rota com AD 250 pelo segundo ISP é instalada. Lembre-se de que o NAT precisa existir nos dois uplinks e nos dois roteadores, porque as traduções não são compartilhadas a menos que um recurso de NAT stateful esteja configurado. As sessões existentes são interrompidas no failover; as novas funcionam.

### FHRP em resumo

| Pergunta | Resposta |
|---|---|
| O que os hosts usam como gateway? | O IP virtual |
| Quem responde ao ARP por ele? | O roteador ativo ou master |
| O que dispara o failover? | Ausência de mensagens Hello ou de anúncios, ou falha de um objeto rastreado |
| Como preferir um roteador? | Prioridade mais alta, com preemption |

Associe o rastreamento HSRP/VRRP ao uplink real e teste tabelas NAT em falhas programadas.

### Verificar o failover pelo caminho inteiro, não apenas pelo estado do gateway

Durante o teste da filial, registre os papéis ativo e standby antes da mudança e confira-os novamente depois que a sonda de upstream falhar. No IOS, `show standby brief` ou `show vrrp brief` identifica quem controla o gateway; `show track` e `show ip route 0.0.0.0` mostram se o caminho monitorado e a rota padrão mudaram como esperado. Um roteador pode continuar informando um estado FHRP ativo quando a interface LAN está ativa, mas o caminho do provedor caiu. Por isso, acompanhe uma condição real de upstream e configure a redução de prioridade ou a retirada de rota compatível com a plataforma. Teste isso numa janela programada, sem depender de desconectar um cabo durante o expediente. Em um cliente de teste, verifique o DNS e uma aplicação externa aprovada. Depois consulte `show ip nat translations` para confirmar que as novas sessões usam a política de tradução do roteador promovido. Sessões PAT existentes podem ser reiniciadas, a menos que a plataforma tenha sincronização de tradução com estado configurada e validada. Confira também o tráfego de retorno e o estado do firewall: uma solicitação de saída que funciona mas não recebe resposta pode indicar uma rota assimétrica. Registre a duração da interrupção, as transições de estado, os fluxos de teste que falharam e passaram e as condições de reversão. Se o standby assumir mas não conseguir encaminhar, mantenha o caminho antigo isolado até corrigir a rota de retorno e a política NAT.

:::predict Qual é o objetivo principal de protocolos FHRP como HSRP e VRRP?
Compartilhar um IP virtual de gateway entre roteadores para manter a rede ativa se o principal falhar.
:::

:::warning Evitar esquecer rotas de retorno ou regras NAT no roteador standby
- **Apontar os hosts para o endereço físico de um roteador.** Use o IP virtual, ou o failover não ajuda.
- **Sem preemption ou tracking.** O roteador com o uplink morto pode continuar ativo e descartar tráfego em silêncio.
- **Esquecer o NAT no standby.** O failover funciona, mas o acesso à Internet continua falhando.
- **Presumir que as sessões NAT sobrevivem ao failover.** Sem sincronização de estado, elas são reiniciadas.
- **Empate de prioridade.** Vence o roteador com o maior IP de interface, o que pode não ser o desejado.
- **Misturar HSRP e VRRP.** Eles não interoperam. Use VRRP em ambientes multifabricante.
:::

:::exam-lens Diagnosticar transições FHRP, preempção e comportamento NAT
- Aplicar a ordem de prefixo mais longo, distância administrativa e métrica.
- Descrever como um protocolo de redundância de primeiro salto mantém um gateway padrão disponível.
- Diferenciar HSRP, VRRP e GLBP e a terminologia de cada um.
- Ler uma configuração simples de NAT e identificar endereços inside local e inside global.
- Descrever a finalidade do tracking e do BFD.

Pontos principais:

- Um roteador escolhe primeiro o prefixo mais específico, depois a menor AD e, por fim, a menor métrica.
- O NAT overload mapeia muitos hosts internos para um único endereço público usando portas.
- Os FHRPs compartilham um IP e um MAC virtuais entre roteadores, para que a falha de um gateway não deixe os hosts isolados.
- O VRRP é o padrão aberto, e o HSRP e o GLBP são protocolos Cisco.
- Tracking e BFD fazem o failover reagir rapidamente a problemas reais no caminho.
:::
