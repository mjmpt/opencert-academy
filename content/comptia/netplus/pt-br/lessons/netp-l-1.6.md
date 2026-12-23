---
id: netp-l-1.6
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.6]
lang: pt-br
title: "Topologias, arquiteturas e tipos de rede"
summary: "Topologias físicas e lógicas, projetos de três camadas e spine-leaf, fluxo de tráfego e os tipos comuns de rede, do PAN ao WAN."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc7348
    title: "RFC 7348, VXLAN (IETF)"
    checked: 2026-11-23
    expect: ["virtual extensible"]
  - url: https://www.ieee802.org/1/pages/802.1w.html
    title: "IEEE 802.1w Rapid Spanning Tree (IEEE)"
    checked: 2026-11-23
    expect: ["spanning"]
  - url: https://csrc.nist.gov/glossary/term/software_defined_networking
    title: "Software-defined networking (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["software"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Queda do switch core isola três prédios em topologia estrela antiga
Uma empresa cresceu além do seu único switch de armário. Agora tem três andares, um data center com 40 servidores e duas filiais remotas. O CIO pede um projeto que sobreviva à falha de qualquer switch, que aumente a capacidade sem redesenho e que mantenha rápido o tráfego leste-oeste entre servidores. O engenheiro pondera um projeto hierárquico de campus para os usuários contra um fabric spine-leaf para os servidores, e precisa explicar o layout físico e lógico em termos que a diretoria consiga acompanhar.
:::

## Comparar topologias estrela, malha, anel, barramento, spine-leaf e WAN

### Topologia física versus lógica

A **topologia física** é a forma como os dispositivos são cabeados. A **topologia lógica** é a forma como os dados fluem. Uma rede com cabeamento em estrela usando um hub é fisicamente uma estrela, mas logicamente um barramento, porque cada quadro chega a todas as portas. O Ethernet comutado moderno é uma estrela física e lógica.

| Topologia | Descrição | Ponto forte | Ponto fraco |
|---|---|---|---|
| Estrela | Cada dispositivo se conecta a um switch central | Fácil de gerenciar; uma falha afeta um dispositivo | O centro é um ponto único de falha |
| Barramento | Um único cabo compartilhado | Barato, obsoleto | Uma quebra para tudo; colisões |
| Anel | Cada dispositivo se conecta a dois vizinhos | Acesso previsível (token ring, FDDI, SONET) | Uma quebra pode isolar nós, a menos que haja anel duplo |
| Malha (completa) | Cada nó se conecta a todos os outros | Alta redundância | Custo e número de cabos crescem como n(n-1)/2 |
| Malha parcial | Alguns links redundantes | Equilíbrio entre custo e resiliência | Exige mais planejamento |
| Hub e spoke | Filiais se conectam a um site central | WAN simples, controle centralizado | O tráfego das filiais passa pelo hub, que é um gargalo |
| Ponto a ponto | Dois dispositivos diretamente | Simples | Não escala |

Uma malha completa de 5 sites precisa de 5 x 4 / 2 = 10 links, e 10 sites exigem 45.

### Projeto hierárquico de três camadas

As redes de campus tradicionalmente usam três camadas.

- **Acesso**: conecta os dispositivos finais, oferece PoE, VLANs e port security.
- **Distribuição**: agrega os switches de acesso, aplica políticas, roteia entre VLANs e se conecta ao core.
- **Core**: backbone de alta velocidade, sem políticas, rápido e redundante.

Um **core colapsado** (duas camadas) junta distribuição e core em sites pequenos e médios, o que é comum. Cada switch de acesso se conecta a dois switches de distribuição para eliminar pontos únicos de falha.

### Arquitetura spine-leaf

Os data centers preferem um fabric de duas camadas. Cada switch **leaf** se conecta a todos os switches **spine**, e os servidores se conectam aos leaves.

```
        [Spine1]   [Spine2]
        /  |   \  /   |   \
   [Leaf1] [Leaf2] [Leaf3] [Leaf4]
     servers  servers servers servers
```

Qualquer servidor alcança qualquer outro com o mesmo número de saltos (leaf, spine, leaf). O fabric escala acrescentando spines para mais banda e leaves para mais portas, e usa roteamento multicaminho de custo igual (ECMP) entre todos os spines. Overlays como o VXLAN (RFC 7348) estendem segmentos de Camada 2 sobre esse underlay roteado.

### Fluxos de tráfego

- O tráfego **norte-sul** vai entre clientes e o data center ou a Internet (entrando e saindo do site).
- O tráfego **leste-oeste** vai entre servidores dentro do data center. A virtualização e os microsserviços o aumentaram muito, e por isso o spine-leaf (com caminhos de mesmo comprimento) substituiu o modelo de três camadas nos data centers.

### Tipos de rede por escala

| Tipo | Alcance | Exemplo |
|---|---|---|
| PAN | Os dispositivos de uma pessoa | Headset Bluetooth |
| LAN | Um prédio ou campus | Ethernet e Wi-Fi de escritório |
| WLAN | LAN sem fio | Wi-Fi de escritório |
| CAN | Campus | Prédios de uma universidade |
| MAN | Uma cidade | Anel de fibra municipal |
| WAN | Entre cidades e países | MPLS, VPN pela Internet, SD-WAN |
| SAN | Rede de armazenamento | Fibre Channel ou iSCSI |
| SDWAN | WAN sobreposta controlada por software | Conexões de filiais por banda larga e MPLS |

Outras categorias para reconhecer: o **SD-WAN** escolhe caminhos por aplicação sobre vários links, o **SASE** combina SD-WAN e segurança em nuvem, e o **MPLS** é um serviço de operadora que encaminha por rótulos, com caminhos garantidos. Uma **VPN overlay** roda sobre a Internet. A **interconexão de data centers (DCI)** liga data centers.

### Redundância e loops

Links redundantes em uma rede de Camada 2 criam loops. O Spanning Tree (IEEE 802.1D, versão rápida 802.1w) bloqueia algumas portas para deixar uma árvore sem loops, e as desbloqueia em caso de falha. Projetos roteados evitam loops com o protocolo de roteamento e com o TTL.

## Escolher arquiteturas sem ponto único de falha

Para o requisito do CIO, o engenheiro escolhe:

1. **Campus (usuários):** cada andar tem dois switches de acesso em stack. Cada stack tem um uplink para cada um de dois switches de distribuição (um core colapsado). A Camada 3 fica no par de distribuição, com um protocolo de redundância de primeiro salto.
2. **Data center (servidores):** dois spines e quatro leaves. Cada leaf tem dois uplinks (um para cada spine) de 40 Gbps. Os servidores se conectam em dupla a dois leaves, com agregação de links.
3. **Filiais remotas:** um hub-and-spoke SD-WAN até a sede, com dois links de Internet por site e um caminho até a nuvem.

O estado do spanning tree mostra qual uplink fica ocioso em um switch de acesso do campus:

```
Switch# show spanning-tree vlan 10
Interface   Role  Sts   Cost  Prio.Nbr Type
Gi1/0/49    Root  FWD   4     128.49   P2p
Gi1/0/50    Altn  BLK   4     128.50   P2p
```

A `Gi1/0/50` está bloqueada (porta alternativa), então o loop é evitado, mas o segundo link fica ocioso até que o primeiro falhe. No fabric spine-leaf, os dois uplinks carregam tráfego ao mesmo tempo, o que é uma vantagem do roteamento sobre a comutação em ponte.

Cálculo de capacidade do fabric: com quatro leaves, cada um com dois uplinks de 40 Gbps, cada leaf tem 80 Gbps de uplink. Se um leaf tem 24 servidores de 10 Gbps (240 Gbps), a taxa de oversubscription é 240:80 = 3:1. Uma taxa de 3:1 é aceitável para cargas de trabalho gerais, enquanto fabrics de armazenamento costumam buscar 1:1.

### Escolhendo um projeto

| Situação | Use |
|---|---|
| Escritório pequeno, um switch | Estrela |
| Campus com muitos andares | Três camadas ou core colapsado |
| Data center, muito tráfego entre servidores | Spine-leaf |
| Muitas filiais, serviços centrais | Hub and spoke ou SD-WAN |
| Máxima resiliência entre poucos sites críticos | Malha completa ou parcial |

Inclua caminhos de failover explícitos, velocidades e circuitos elétricos separados nos diagramas.

:::predict Por que data centers modernos preferem spine-leaf à árvore clássica de três camadas?
Spine-leaf mantém latência leste-oeste previsível (até dois saltos entre leaves) e escala horizontalmente adicionando spines.
:::

:::warning Evitar ignorar tráfego leste-oeste em clusters virtualizados
- **Confundir topologia física e lógica.** Um hub faz uma estrela se comportar como barramento.
- **Deixar um ponto único de falha.** Um switch de distribuição ou um link WAN únicos anulam a redundância do resto.
- **Ter loops de Camada 2 sem spanning tree.** Uma tempestade de broadcast pode derrubar a rede em segundos.
- **Ignorar o oversubscription.** Portas de acesso demais por uplink causam congestionamento.
- **Aplicar três camadas a um data center.** Tráfego servidor a servidor que atravessa o core cria atrasos irregulares.
- **Usar malha completa em redes grandes.** O número de links cresce com o quadrado do número de nós.
:::

:::exam-lens Alinhar topologias físicas e lógicas à resiliência e ao fluxo de dados
- Identificar topologias e o comportamento delas em caso de falha, a partir de um diagrama ou descrição.
- Descrever os papéis de acesso, distribuição e core, e um core colapsado.
- Explicar o spine-leaf e por que ele atende bem o tráfego leste-oeste.
- Diferenciar LAN, WAN, MAN, PAN, SAN e WLAN, e reconhecer SD-WAN e MPLS.
- Calcular o número de links em uma malha completa.

Pontos principais:

- Topologias em estrela dominam as LANs cabeadas, e a malha acrescenta resiliência a um custo maior.
- Projetos de três camadas atendem campi, e o spine-leaf atende data centers.
- O tráfego leste-oeste prefere caminhos de mesmo comprimento, e o norte-sul atravessa a borda.
- O spanning tree bloqueia caminhos redundantes de Camada 2, enquanto o roteamento usa todos eles.
- Os tipos de rede são nomeados pelo alcance, do PAN ao WAN.
:::
