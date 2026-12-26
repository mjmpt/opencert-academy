---
id: ccst-l-4.5
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-4.5
lang: pt-br
title: Conceitos básicos de comutação
summary: Explique tabelas de endereços MAC, filtragem MAC e fundamentos de VLAN, incluindo escopo de broadcast e portas trunk versus portas de
  acesso.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc894.txt
  title: Transmission of IP Datagrams over Ethernet Networks (RFC 894)
  checked: 2026-12-09
  expect:
  - Standard for the Transmission of IP Datagrams over Ethernet Networks
  - Ethernet
- url: https://www.rfc-editor.org/rfc/rfc826.txt
  title: Ethernet Address Resolution Protocol (RFC 826)
  checked: 2026-12-09
  expect:
  - Address Resolution Protocol
  - Ethernet address
- url: https://www.kernel.org/doc/html/latest/networking/index.html
  title: Networking (Linux Kernel Documentation)
  checked: 2026-12-09
  expect:
  - Networking
  - Ethernet
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Cenário
Um switch de laboratório começa a manhã sem conhecer nenhum endereço. Em poucos minutos, PCs conectados, uma impressora e um gateway roteador aparecem todos em sua tabela de encaminhamento. À tarde, o instrutor muda um PC para um ponto de parede diferente e o mesmo endereço aparece em uma nova porta enquanto o tráfego continua fluindo. Comutação é comportamento aprendido com memória curta. Entender essa memória explica o fluxo normal de tráfego, mistérios de endereço duplicado, reações de segurança de porta e por que VLANs existem. O exame espera lógica da tabela MAC sem memorizar telas de um fabricante campo a campo.
:::

## O que você precisa saber

### Como um switch aprende e encaminha

Um switch constrói uma tabela de endereços MAC mapeando endereços MAC de origem para portas de entrada e identificadores de VLAN. Todo quadro que chega em uma porta ensina ao switch que a origem mora além daquela porta naquela VLAN. Quando um quadro chega para um destino conhecido, o switch o encaminha apenas pela porta aprendida. Quadros unicast desconhecidos inundam dentro da VLAN até que o aprendizado os alcance. Quadros de broadcast inundam todas as portas na VLAN por definição. O tratamento de multicast varia de inundação a projetos com snooping que restringem a entrega às portas interessadas.

Entradas da tabela expiram após um intervalo de inatividade, comumente de alguns minutos por padrão em muitas plataformas. Um dispositivo silencioso pode exigir nova inundação até falar novamente. Um dispositivo movido ensina sua nova porta no próximo quadro de saída, motivo pelo qual reconectar um PC movido geralmente restaura o encaminhamento sem ação do administrador. Um dispositivo que nunca transmite não pode ser aprendido, portanto equipamentos de teste silenciosos podem parecer inalcançáveis até responderem ou enviarem algo. Ferramentas de descoberta por consulta, portanto, fazem ping primeiro e leem tabelas depois.

Enlaces comutados full duplex eliminaram domínios de colisão da Ethernet comum. Cada porta do switch é seu próprio domínio de colisão com um caminho dedicado. A largura de banda em uma porta é compartilhada apenas com o dispositivo na outra ponta. O congestionamento aparece então como descartes na fila de saída em portas ocupadas, em vez de colisões em um cabo compartilhado. Hubs, em contraste, repetiam bits para todos e não aprendiam nada. Contrastes de exame entre comportamento de hub e de switch continuam recorrentes.

### Filtragem MAC e ideias de segurança de porta

A filtragem MAC compara os endereços de origem dos quadros com listas permitidas. Entradas estáticas podem fixar um endereço MAC a uma porta para uma conexão fixa de laboratório ou servidor. A segurança de porta limita a quantidade de endereços MAC permitidos por porta e reage a violações descartando tráfego, gerando alertas ou desligando a porta em estado err-disabled conforme a configuração. Um pequeno switch de mesa ligado em cascata a uma porta protegida pode violar um limite de um endereço com vários dispositivos atrás dele. Os sintomas no chamado mostram então luzes de enlace acesas com caminhos de dados silenciosos.

Filtrar por endereço MAC é um controle de identidade fraco porque endereços podem ser falsificados por software em muitos sistemas operacionais. Serve para disciplina de laboratório, fixação simples de dispositivos e limitação de danos. Não substitui autenticação 802.1X, certificados ou política de firewall para controle de acesso real. Endereços seguros estáticos sobrevivem a reinicializações em portas configuradas para salvá-los. O aprendizado sticky grava endereços aprendidos dinamicamente na configuração em execução onde houver suporte. Orientação do engenheiro é obrigatória antes de alterar reações de segurança em portas de produção.

Ataques de exaustão da tabela de endereços inundam um switch com endereços de origem fabricados até a tabela encher e o comportamento degradar para inundação. Limites de segurança de porta, controle de tempestade (storm control) para taxas de broadcast e monitoramento do tamanho da tabela defendem pequenas redes. A equipe de nível inicial reconhece o padrão de sintomas: o tráfego funciona em um dia calmo e desaba sob carga desconhecida. O escalonamento inclui modelo do switch, contagens da tabela quando o engenheiro solicitar, mudanças recentes de cabeamento e qualquer novo dispositivo introduzido naquela manhã.

### VLANs dividem um switch em domínios de broadcast lógicos

Uma LAN virtual particiona portas de switch em domínios de broadcast separados dentro de um único switch físico. Quadros em uma VLAN não fazem broadcast para dentro de outra. Roteadores ou switches de camada 3 roteiam entre VLANs. Portas de acesso pertencem a uma única VLAN sem marcação para dispositivos finais. Portas trunk transportam quadros marcados para muitas VLANs entre switches e para roteadores, usando tags 802.1Q por padrão em projetos estilo Cisco. Uma VLAN nativa transporta quadros sem marcação em um trunk e precisa coincidir nas duas pontas ou ocorrem vazamentos e incompatibilidades.

Uma atribuição típica dá aos usuários uma VLAN, aos telefones de voz uma VLAN de voz, às impressoras uma VLAN de dispositivos, aos servidores uma VLAN de servidores e ao gerenciamento uma VLAN restrita. Benefícios incluem domínios de broadcast menores, posicionamento mais claro de firewall e flexibilidade física quando funcionários mudam entre pontos de parede ligados aos grupos corretos de portas. Custos incluem disciplina de projeto para planos de endereçamento, consistência de trunks e posicionamento de gateway. Um PC conectado a um ponto de parede da VLAN de impressoras recebe o escopo DHCP errado e pode parecer cabeado, porém inutilizável.

Mover um dispositivo entre portas na mesma VLAN é transparente após o reaprendizado. Mover entre VLANs altera gateway, escopo DHCP, caminho de firewall e frequentemente a alcançabilidade de aplicações. A documentação precisa, portanto, registrar a VLAN por porta ao lado dos rótulos de switch e tomada. Comandos `show` para participação em VLAN e tabelas MAC, solicitados ao engenheiro, confirmam suposições feitas a partir dos sintomas. A equipe de nível inicial coleta rótulos e estados. Engenheiros alteram modos e trunks.

## Como funciona na prática

Leia o cache de vizinhos ativo em um PC e, em seguida, interprete o que o switch próximo deve ter aprendido com o tráfego que ele encaminha.

```
Visualização de vizinhos no Windows
arp -a

Visualização de vizinhos no Linux
ip neighbor show

Conceito de tabela do switch
MAC aa:bb:cc:11:22:33 aprendido na Gi1/0/8 VLAN 20
Quadro para esse MAC sai somente pela Gi1/0/8 na VLAN 20
Unicast desconhecido é inundado dentro da VLAN 20
```

O cache do PC comprova qual endereço MAC de gateway ele usa para quadros remotos. O conceito da tabela do switch explica a entrega depois que esse cache resolve: o aprendizado de origem vincula cada remetente a uma porta e VLAN, destinos conhecidos saem por uma única porta e desconhecidos inundam dentro do limite da VLAN. Mova o PC e o próximo quadro de saída reaprende sua porta. Mova-o para uma porta de VLAN diferente e o endereçamento muda porque o domínio de broadcast mudou. Observação no host mais lógica de tabela no switch explica todo o conjunto de sintomas.

| Mecanismo | Escopo | Efeito no tráfego | Pista de suporte |
| --- | --- | --- | --- |
| Aprendizado de origem | Porta mais VLAN | Unicast conhecido sai por uma porta | Dispositivo movido reaprende rápido |
| Inundação | Domínio de broadcast da VLAN | Desconhecidos e broadcast chegam a todas as portas | Dispositivos silenciosos podem exigir consulta |
| Segurança de porta | Porta de acesso única | Limita contagem de MAC, ação de violação | Enlace ativo com caminho de dados silencioso |
| Porta de acesso | Uma VLAN sem marcação | Conexão de dispositivo final | VLAN errada gera escopo DHCP errado |
| Porta trunk | Muitas VLANs marcadas | Enlace switch para switch ou roteador | VLAN nativa precisa coincidir nas duas pontas |

:::predict Um PC que foi movido agora aparece em outra porta do switch, mas seu endereço e gateway mudaram após a mudança. O que o técnico deve verificar?
Compare a atribuição de VLAN da nova porta com o mapa documentado, pois outro domínio de broadcast pode fornecer um escopo DHCP e um gateway diferentes.
:::

:::warning Armadilhas comuns
- Esperar que um switch roteie entre VLANs sem um dispositivo de camada 3.
- Chamar um endereço IP de gerenciamento de entrada da tabela de encaminhamento para hosts.
- Desconectar dispositivos e esperar que entradas aprendidas sumam instantaneamente. Temporizadores de expiração governam a validade.
- Tratar filtragem MAC como autenticação forte contra falsificação.
- Conectar um PC em uma porta da VLAN de impressoras e culpar servidores DHCP.
:::

:::exam-lens Foco no exame
- Switches aprendem endereços MAC de origem por porta e VLAN.
- Unicast conhecido sai por uma porta. Unicast desconhecido inunda na VLAN.
- Broadcast permanece dentro do domínio de broadcast da VLAN.
- VLANs precisam de roteadores ou switches de camada 3 entre si.
- Portas de acesso transportam uma VLAN. Trunks transportam muitas VLANs marcadas.
:::

## Resumo

- O aprendizado explica a autocorreção após mudanças de porta.
- A expiração explica a nova inundação para dispositivos silenciosos.
- A segurança de porta explica padrões de enlace ativo com dados silenciosos.
- Mapas de VLAN pertencem ao lado de mapas de portas na documentação.
- Comandos show do engenheiro confirmam o estado da tabela e da VLAN.
