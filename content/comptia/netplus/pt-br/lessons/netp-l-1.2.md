---
id: netp-l-1.2
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.2]
lang: pt-br
title: "Dispositivos e appliances de rede"
summary: "Roteadores, switches, firewalls, access points, load balancers, proxies e outros appliances: o que cada um faz e onde fica."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/firewall
    title: "Firewall (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["firewall"]
  - url: https://csrc.nist.gov/glossary/term/router
    title: "Router (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["router"]
  - url: https://csrc.nist.gov/glossary/term/switch
    title: "Switch (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["switch"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Expansão de filial substitui hubs planos por switches gerenciáveis e firewalls
Uma empresa se muda para um novo andar com 60 mesas, uma sala de reunião, uma exigência de Wi-Fi para visitantes e uma pequena aplicação web hospedada em dois servidores. O técnico de rede recebe um orçamento com um roteador, um switch core, quatro switches de acesso, dois firewalls, access points wireless, um controlador e um load balancer. O gerente do escritório pergunta por que são necessárias tantas caixas. O técnico precisa explicar o que cada dispositivo faz, em qual camada ele trabalha e o que acontece se ele for retirado do projeto.
:::

## Comparar roteadores, switches, firewalls, APs e balanceadores

### Switches

Um switch conecta dispositivos dentro de uma mesma rede. Um switch de Camada 2 aprende o endereço MAC de origem de cada quadro recebido, armazena-o na **tabela de endereços MAC** (também chamada de tabela CAM) associado à porta, e encaminha os quadros seguintes apenas para a porta onde está o MAC de destino. Destinos desconhecidos e broadcasts são enviados por flooding em todas as portas da VLAN. Cada porta é um domínio de colisão próprio, por isso a Ethernet comutada full-duplex moderna não tem colisões.

- **Switches gerenciáveis** oferecem suporte a VLANs, spanning tree, port security, SNMP e CLI remota. Os **não gerenciáveis** são plug-and-play e não têm configuração.
- **Switches de Camada 3 (multicamada)** também roteiam entre VLANs, em hardware, usando interfaces virtuais de switch (SVIs).
- **Switches PoE** fornecem energia a telefones, câmeras e access points pelo mesmo par trançado.
- **Acesso, distribuição e core** descrevem papéis: switches de acesso atendem os usuários, a distribuição os agrega, e o core move o tráfego rapidamente entre os blocos de distribuição.

### Roteadores

Um roteador conecta redes IP diferentes e encaminha pacotes usando sua tabela de roteamento (veja as lições de roteamento). Ele é o gateway padrão dos hosts atrás dele. Roteadores de borda conectam um site ao ISP e normalmente executam Network Address Translation (NAT). Roteadores separam domínios de broadcast: um broadcast não atravessa um roteador.

### Firewalls

Um firewall permite ou bloqueia tráfego conforme uma política. Um filtro de pacotes **stateless** julga cada pacote isoladamente, usando origem, destino e porta. Um firewall **stateful** acompanha as conexões e permite automaticamente o tráfego de retorno. Um **firewall de próxima geração (NGFW)** acrescenta consciência de aplicação, identidade do usuário, prevenção de intrusão e inspeção TLS. A NIST descreve o firewall como um gateway que limita o acesso entre redes de acordo com a política de segurança local. Firewalls existem como appliances de hardware, máquinas virtuais, software em host e serviços em nuvem.

### Access points wireless e controladores

Um **access point (AP)** faz a ponte entre clientes Wi-Fi e a rede cabeada, na Camada 2. Um **controlador de LAN wireless (WLC)** configura de forma centralizada muitos APs leves, gerencia o roaming e a administração de rádio. APs **autônomos** são configurados um a um. APs gerenciados pela nuvem são configurados a partir do painel na nuvem do fabricante. Os APs normalmente são alimentados por PoE.

### Load balancers

Um load balancer distribui as requisições dos clientes entre vários servidores, verifica a saúde deles e remove da rotação os que falharam. Ele apresenta um único endereço IP virtual (VIP) aos clientes. Balanceadores de Camada 4 decidem por IP e porta; balanceadores de Camada 7 podem analisar cabeçalhos HTTP, URLs e cookies, e encerrar o TLS. Os algoritmos incluem round robin, menos conexões e distribuição ponderada. A persistência de sessão (sticky sessions) mantém um mesmo usuário no mesmo servidor.

### Proxies e reverse proxies

Um **forward proxy** fica entre os usuários e a Internet, pode fazer cache e filtragem, e oculta os endereços internos. Um **reverse proxy** fica na frente dos servidores, aceitando conexões dos clientes em nome deles e oferecendo cache, encerramento TLS e proteção. Proxies trabalham na Camada 7.

### Detecção e prevenção de intrusão

Um **IDS** inspeciona cópias do tráfego e gera alertas. Um **IPS** fica em linha e pode descartar tráfego malicioso. A detecção é feita por assinatura ou por anomalia. Um sensor baseado em rede recebe o tráfego de uma porta SPAN ou de um tap.

### Outros appliances

| Appliance | Finalidade |
|---|---|
| Modem | Converte entre o meio do provedor (cabo, DSL, ONT de fibra) e Ethernet |
| Repetidor / extensor | Regenera ou retransmite um sinal |
| Hub | Dispositivo obsoleto de Camada 1 que repete para todas as portas |
| Concentrador / gateway VPN | Encerra túneis VPN de acesso remoto e de site a site |
| Armazenamento de rede (NAS, SAN) | Armazenamento em nível de arquivo (NAS) ou de bloco (SAN) na rede |
| Conversor de mídia | Une cobre e fibra |
| Telefone VoIP, câmera, impressora | Endpoints que precisam de endereços, VLANs e PoE |

## Posicionar cada equipamento na camada corporativa adequada

O novo andar pode ser montado assim:

```
Internet --- ISP modem --- [Firewall pair] --- [Core L3 switch] --- [Access switch x4] --- desks, APs
                                |                      |
                          DMZ: [Load balancer] ---- web server 1, web server 2
```

1. O **firewall** é a única conexão com o ISP e aplica a política. A VLAN 10 da equipe pode navegar para fora, a VLAN 30 de visitantes só alcança a Internet, e a DMZ aceita apenas TCP 443 vindo de fora.
2. O **switch core de Camada 3** mantém o endereço de gateway de cada VLAN (SVI), então o tráfego entre VLANs não precisa passar pelo firewall, a menos que a política exija.
3. **Switches de acesso** com PoE alimentam os telefones de mesa e os quatro APs.
4. O **WLC ou o painel na nuvem** envia os mesmos SSIDs a todos os APs.
5. O **load balancer** dá à aplicação web um único VIP, `203.0.113.10`, e verifica `/health` nos dois servidores.

Algumas linhas de configuração no estilo Cisco mostram um switch de Camada 3 roteando entre duas VLANs. A sintaxe muda de fabricante para fabricante, mas a ideia é a mesma.

```
interface vlan 10
 ip address 10.10.10.1 255.255.255.0
interface vlan 30
 ip address 10.10.30.1 255.255.255.0
ip routing
```

Para verificar como o switch aprendeu os hosts, use `show mac address-table`:

```
Vlan    Mac Address       Type        Ports
10      00aa.bb11.2233    DYNAMIC     Gi1/0/5
10      00aa.bb11.4455    DYNAMIC     Gi1/0/7
30      00aa.bb99.0001    DYNAMIC     Gi1/0/22
```

### Escolhendo o dispositivo

| Necessidade | Use | Camada |
|---|---|---|
| Conectar muitos hosts em uma mesma rede | Switch | 2 |
| Conectar redes diferentes ou o ISP | Roteador | 3 |
| Permitir ou bloquear por política | Firewall | 3 a 7 |
| Cobertura Wi-Fi | Access point (com controlador) | 2 |
| Distribuir carga e verificar saúde | Load balancer | 4 ou 7 |
| Ocultar usuários, fazer cache ou filtrar a web | Proxy | 7 |
| Detectar ou bloquear ataques | IDS ou IPS | 3 a 7 |

Documente antes da compra se o local exige gerência out-of-band, orçamento PoE para APs e telefones e fontes redundantes.

:::predict Qual dispositivo inspeciona dados da camada 7 e mantém tabelas de sessão com estado entre zonas?
Um firewall de próxima geração (NGFW) rastreia sessões ativas e inspeciona tráfego de aplicação.
:::

:::warning Evitar usar switches de camada 2 onde há necessidade de roteamento
- **Usar um hub ou um switch não gerenciável onde são necessárias VLANs.** Switches não gerenciáveis não conseguem marcar nem separar o tráfego.
- **Tratar o firewall como a única segurança.** Segmente também dentro da rede.
- **Colocar um IDS onde ele não enxerga o tráfego.** Um IDS precisa de uma porta espelhada ou de um tap no caminho que deve monitorar.
- **Pontos únicos de falha.** Um firewall, um switch core ou um load balancer únicos derrubam o site inteiro. Implante em pares.
- **Confundir forward proxy com reverse proxy.** O forward atende clientes que saem; o reverse protege servidores que recebem conexões.
- **Esquecer o orçamento de PoE.** Um switch tem um limite total de potência. Some os watts dos telefones, câmeras e APs.
:::

:::exam-lens Associar appliances e funções aos requisitos do negócio
- Escolher o appliance correto para um requisito e nomear a camada OSI dele.
- Diferenciar firewalls stateless, stateful e de próxima geração.
- Saber a diferença entre IDS (alerta) e IPS (bloqueio), e entre forward e reverse proxy.
- Explicar o que um controlador acrescenta aos access points e o que um switch de Camada 3 acrescenta a um switch de Camada 2.
- Explicar como um load balancer melhora a disponibilidade.

Pontos principais:

- Switches conectam hosts dentro de uma rede por endereço MAC; roteadores conectam redes por endereço IP.
- Firewalls aplicam política, e os tipos stateful e de próxima geração acompanham conexões e aplicações.
- Access points estendem a LAN pelo rádio, e controladores gerenciam muitos deles.
- Load balancers distribuem requisições e removem servidores com falha usando verificações de saúde.
- Proxies trabalham na Camada 7, e o IDS detecta enquanto o IPS bloqueia em linha.
:::
