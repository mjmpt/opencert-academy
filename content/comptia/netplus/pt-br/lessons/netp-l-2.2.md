---
id: netp-l-2.2
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-2.2]
lang: pt-br
title: "Tecnologias de comutação: VLANs, troncos, spanning tree e configurações de porta"
summary: "Como os switches encaminham quadros, como VLANs e troncos 802.1Q separam o tráfego, como o spanning tree evita loops e quais configurações de porta (velocidade, duplex, MTU, agregação de links, PoE) importam em instalações reais."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/1/pages/802.1Q.html
    title: "IEEE 802.1Q Bridges and Bridged Networks (IEEE 802.1 WG)"
    checked: 2026-11-24
    expect: ["802.1q"]
  - url: https://www.ieee802.org/1/pages/802.1w.html
    title: "IEEE 802.1w Rapid Reconfiguration of Spanning Tree (IEEE 802.1 WG)"
    checked: 2026-11-24
    expect: ["spanning tree"]
  - url: https://csrc.nist.gov/glossary/term/vlan
    title: "VLAN (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["virtual local area network"]
  - url: https://www.ieee802.org/3/
    title: "IEEE 802.3 Ethernet Working Group"
    checked: 2026-11-24
    expect: ["ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incompatibilidade de VLAN nativa bloqueia STP no novo trunk
A equipe de rede de uma escola recebe um chamado na segunda-feira de manhã: "O segundo andar inteiro caiu, as luzes dos switches piscam sem parar". No fim de semana, uma professora ligou um pequeno switch de mesa em duas tomadas de parede para "ganhar velocidade". Ao mesmo tempo, o responsável de TI quer que os notebooks dos alunos, os PCs da equipe e os telefones IP fiquem separados, para que um aluno não alcance o servidor de arquivos da equipe, mas o prédio tem apenas uma linha de cabo para cada sala de aula. Os dois problemas são de comutação: um loop que o spanning tree deveria ter bloqueado, e a necessidade de VLANs e troncos.
:::

## Configurar VLANs, trunks 802.1Q, STP, LACP e segurança de porta

### Como um switch encaminha quadros

Um switch de Camada 2 aprende qual **endereço MAC** está atrás de qual porta, lendo o endereço de origem de cada quadro e armazenando-o na sua **tabela de endereços MAC** (também chamada de tabela CAM). Quando chega um quadro para um destino conhecido, o switch o envia somente pela porta correspondente. Quadros para destinos desconhecidos e **broadcasts**, como as requisições ARP, sofrem **flooding** por todas as portas da mesma VLAN. As entradas expiram após alguns minutos sem atividade. Cada porta de switch é um **domínio de colisão** próprio; todas as portas de uma mesma VLAN formam um **domínio de broadcast**.

### VLANs

Uma **LAN virtual** divide um switch físico (ou um grupo de switches) em domínios de broadcast separados. Dispositivos da VLAN 10 não conversam com dispositivos da VLAN 20 na Camada 2; o tráfego entre elas precisa passar por um roteador ou um switch de Camada 3, onde pode ser filtrado. Projetos comuns dão a voz, os dados, os visitantes, o gerenciamento e as impressoras cada um a sua própria VLAN. Uma **interface virtual de switch (SVI)** é uma interface virtual em um switch de Camada 3 que atua como gateway padrão de uma VLAN.

### Portas de acesso, troncos e 802.1Q

- Uma **porta de acesso** pertence a uma única VLAN e transporta quadros sem tag. Os dispositivos finais se conectam aqui.
- Uma **porta trunk** transporta várias VLANs entre switches, ou até um roteador, um access point ou um hypervisor. O **IEEE 802.1Q** acrescenta a cada quadro do tronco uma tag de 4 bytes com um ID de VLAN de 12 bits (de 1 a 4094 utilizáveis).
- A **VLAN nativa** é a única VLAN cujos quadros atravessam o tronco sem tag. As duas pontas precisam concordar com ela. Trocar a VLAN nativa da VLAN 1 para uma VLAN sem uso e colocar tag em tudo é um passo comum de hardening.
- **VLAN de voz**: muitos switches permitem que uma porta de acesso transporte dados sem tag para o PC e voz com tag para um telefone IP, de modo que um único cabo atende aos dois.

### Spanning tree

Links redundantes entre switches criam **loops**. Os quadros Ethernet não têm limite de saltos, então um broadcast circula para sempre, as tabelas MAC oscilam e a rede entra em colapso (uma **tempestade de broadcast**). O **Spanning Tree Protocol (STP, IEEE 802.1D)** impede isso: os switches elegem uma **bridge raiz** (menor bridge ID), cada switch escolhe seu melhor caminho até a raiz (**porta raiz**), cada segmento recebe uma **porta designada**, e as portas restantes ficam **bloqueadas**. Se um link ativo cai, uma porta bloqueada assume. O **Rapid Spanning Tree (RSTP, 802.1w)** converge em segundos, em vez de 30 a 50 segundos; o **MSTP (802.1s)** executa árvores separadas para grupos de VLANs. As portas de borda voltadas para dispositivos finais são configuradas como **PortFast** ou porta de borda, para que subam imediatamente, e o **BPDU guard** desliga uma porta se um switch aparecer nela.

### Configurações de porta que causam problemas

| Configuração | O que controla | Problema típico |
|---|---|---|
| Velocidade e duplex | 10/100/1000 Mbps e acima, meio ou full duplex | Um duplex incompatível causa colisões tardias e transferências lentas |
| MTU e jumbo frames | Payload máximo do quadro (1500 bytes padrão, cerca de 9000 para jumbo) | MTU incompatível descarta pacotes grandes, comum em redes de armazenamento |
| Agregação de links (LACP, IEEE 802.1AX) | Agrupa vários links em um único link lógico | Um lado agregado e o outro não causam loops ou descartes |
| Power over Ethernet (802.3af, at, bt) | Energia para telefones, APs e câmeras | Orçamento de energia excedido, dispositivos reiniciam |
| Port security | Limita os endereços MAC por porta | Um dispositivo legítimo bloqueado após trocar a estação de encaixe do notebook |

```oca-lab
{
  "id": "netp-l-2-2-vlan-triage",
  "type": "branch",
  "title": "Diagnosticar trunk VLAN com falha entre dois switches",
  "prompt": "Hosts na VLAN 20 não alcançam o gateway padrão pelo uplink após a mudança.",
  "trademark": "Laboratório simulado no navegador alinhado aos tópicos do exame CompTIA Network+ (N10-009). CompTIA e Network+ são marcas registradas da CompTIA, Inc. A OpenCert Academy não é afiliada à CompTIA.",
  "start": "trunk",
  "nodes": {
    "trunk": {
      "prompt": "Logs indicam divergência de VLAN nativa e ausência da VLAN 20 no uplink. O que checar primeiro?",
      "choices": [
        {
          "label": "Conferir listas de VLANs permitidas e IDs de VLAN nativa nos dois lados do trunk 802.1Q",
          "next": "stp",
          "verdict": "best",
          "outcome": "A divergência nativa e a poda da VLAN 20 são identificadas",
          "explain": "As duas pontas do trunk precisam concordar em VLAN nativa e VLANs permitidas."
        },
        {
          "label": "Desativar Spanning Tree globalmente nos switches",
          "verdict": "avoid",
          "outcome": "Loops de camada 2 podem gerar tempestade de broadcast",
          "explain": "Nunca desative STP para depurar trunks."
        }
      ]
    },
    "stp": {
      "prompt": "VLAN 20 está liberada e as VLANs nativas batem. O que confirma o funcionamento?",
      "choices": [
        {
          "label": "Verificar estado forwarding no STP e MACs aprendidos na VLAN 20",
          "verdict": "best",
          "outcome": "Tráfego flui sem loops e os hosts alcançam o gateway",
          "explain": "STP forwarding e aprendizado MAC validam o trunk."
        },
        {
          "label": "Converter ambos os trunks em portas access VLAN 1",
          "verdict": "avoid",
          "outcome": "Segmentação quebra e outras VLANs caem",
          "explain": "Uplinks multi-VLAN devem continuar como trunks 802.1Q."
        }
      ]
    }
  }
}
```

## Evitar loops de comutação e conexões não autorizadas em portas de acesso

**Corrigir o loop.** O switch de mesa foi conectado a duas tomadas de parede, criando um loop pelo switch do andar. O spanning tree do switch do andar estava desabilitado “para economizar tempo na inicialização”. A equipe habilita RSTP em todos os switches, define o switch core como raiz e ativa PortFast e BPDU Guard nas portas das salas de aula:

```
spanning-tree mode rapid-pvst
spanning-tree vlan 10,20,30 root primary
interface range GigabitEthernet1/0/1 - 44
 spanning-tree portfast
 spanning-tree bpduguard enable
```

Se alguém conectar um switch novamente, a porta entrará no estado error-disabled em vez de derrubar o andar.

**Separar o tráfego com VLANs.** O plano: VLAN 10 para funcionários, VLAN 20 para alunos, VLAN 30 para voz e VLAN 99 para gerenciamento. As portas das salas de aula passam a ser portas de acesso com uma VLAN de voz; o uplink passa a ser um trunk:

```
vlan 10
 name STAFF
vlan 20
 name STUDENTS
vlan 30
 name VOICE
interface GigabitEthernet1/0/5
 switchport mode access
 switchport access vlan 20
 switchport voice vlan 30
interface GigabitEthernet1/0/48
 switchport mode trunk
 switchport trunk allowed vlan 10,20,30,99
 switchport trunk native vlan 999
```

O switch core de Camada 3 tem SVIs para cada VLAN e uma access list que bloqueia a VLAN 20 de alcançar a sub-rede do servidor de arquivos da equipe. A equipe verifica com `show vlan brief`, `show interfaces trunk` e `show spanning-tree`, e depois testa, a partir de um notebook de aluno, se o servidor de arquivos deixou de responder.

Desative portas livres, tire a VLAN nativa da VLAN 1 e habilite BPDU Guard nas portas de borda.

:::predict Por que o Spanning Tree Protocol (STP) bloqueia links redundantes entre switches?
Sem STP, links redundantes de camada 2 geram tempestades de broadcast e loops de MAC; o STP elege a root bridge e bloqueia loops.
:::

:::warning Evitar deixar portas não usadas ativas em VLANs de produção
- **Desabilitar o spanning tree.** Parece inofensivo até alguém criar um loop. Mantenha o RSTP ligado e proteja as portas de borda com BPDU guard.
- **Incompatibilidade de VLAN nativa.** Os quadros caem na VLAN errada e os switches registram erros. Combine a VLAN nativa nas duas pontas.
- **Permitir todas as VLANs em todos os troncos.** Broadcasts e riscos viajam mais longe do que o necessário. Restrinja os troncos às VLANs em uso.
- **Esperar que as VLANs bloqueiem o tráfego sozinhas entre sub-redes.** Um switch de Camada 3 roteia entre SVIs por padrão. Adicione access lists para bloquear o que não deve passar.
- **Fixar velocidade e duplex em apenas um dos lados.** O outro lado pode cair para half duplex. Use auto-negociação nos dois lados ou configure os dois.
- **Exceder o orçamento de PoE.** Verifique a potência total do switch e a classe de cada dispositivo antes de adicionar câmeras e access points.
:::

:::exam-lens Diagnosticar marcação VLAN, pruning de trunk, papéis STP e LACP
- Explicar o aprendizado de MAC, o flooding, os domínios de broadcast e os domínios de colisão.
- Configurar portas de acesso, troncos, a VLAN nativa, VLANs de voz e a tag 802.1Q em um cenário.
- Explicar os papéis do spanning tree, os estados de porta, o RSTP e os recursos de proteção como o BPDU guard.
- Escolher configurações de porta: velocidade, duplex, MTU, agregação de links, PoE e port security.

Pontos principais:

- Switches aprendem endereços MAC e fazem flooding de quadros desconhecidos e de broadcast dentro de uma VLAN.
- As VLANs separam domínios de broadcast; os troncos transportam várias VLANs com tags 802.1Q.
- O spanning tree bloqueia caminhos redundantes para impedir loops; o RSTP converge rapidamente.
- Os recursos de porta de borda (PortFast, BPDU guard) protegem as portas de acesso.
- Velocidade, duplex, MTU, agregação de links e configurações de PoE precisam combinar com o dispositivo conectado.
:::
