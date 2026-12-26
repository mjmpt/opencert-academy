---
id: netp-l-5.2
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-5.2]
lang: pt-br
title: "Solução de problemas em cabeamento e interfaces físicas"
summary: "Como encontrar e corrigir problemas da camada 1: falhas e categorias de cabos, atenuação, diafonia e interferência, problemas em fibra, incompatibilidade de transceptores, contadores de interface (CRC, runts, giants), problemas de PoE e status de porta."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/3/
    title: "IEEE 802.3 Ethernet Working Group"
    checked: 2026-11-24
    expect: ["ethernet"]
  - url: https://standards.ieee.org/ieee/802.3/10422/
    title: "IEEE 802.3 Standard for Ethernet"
    checked: 2026-11-24
    expect: ["ethernet"]
  - url: https://www.ieee802.org/3/bt/
    title: "IEEE 802.3bt DTE Power via MDI over 4-Pair (IEEE 802.3 WG)"
    checked: 2026-11-24
    expect: ["4-pair"]
  - url: https://www.man7.org/linux/man-pages/man8/ethtool.8.html
    title: "ethtool(8), Linux manual page"
    checked: 2026-12-23
    expect: ["ethtool"]
  - url: https://man7.org/linux/man-pages/man8/ip.8.html
    title: "ip(8), Linux manual page"
    checked: 2026-12-23
    expect: ["statistics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Estação cai para 100 Mbps half-duplex com erros CRC crescentes
Um escritório de um armazém relata que três computadores perto da doca de carga "caem da rede o tempo todo" durante o dia, e uma nova câmera de segurança instalada na parede da doca não liga de jeito nenhum. O switch mostra as portas desses computadores subindo e caindo. O gerente do armazém diz que os cabos "funcionavam bem por anos", mas no mês passado empilhadeiras foram movidas e um novo motor de esteira foi instalado. O técnico suspeita de problemas físicos e precisa comprovar isso.
:::

## Diagnosticar cabos abertos, curtos, atenuação, duplex e diafonia

### Sinais de um problema de camada 1

- Luzes de link apagadas, âmbar ou piscando.
- Ciclos de **up/down** da interface nos logs do switch.
- Velocidade negociada menor que a esperada (100 Mbps em vez de 1 Gbps).
- **Contadores de erro** crescendo na interface.
- Problemas que dependem do horário, do clima, de movimento ou de máquinas próximas.

### Contadores de interface

| Contador | Significado | Causa comum |
|---|---|---|
| Erros CRC / erros FCS | Quadros chegaram danificados | Cabo ruim, interferência, conector defeituoso, incompatibilidade de duplex |
| Runts | Quadros menores que 64 bytes | Colisões, incompatibilidade de duplex, placa de rede defeituosa |
| Giants | Quadros maiores que o tamanho permitido | Incompatibilidade de MTU, quadros jumbo em apenas um dos lados |
| Late collisions | Colisões após os primeiros 64 bytes | Incompatibilidade de duplex, cabo longo demais |
| Input ou output drops / discards | Quadros descartados nos buffers | Congestionamento (não é físico), QoS |
| Link flaps | Porta muda de estado repetidamente | Conector solto, cabo danificado, problemas de energia no dispositivo |

Zere os contadores, aguarde e verifique de novo: erros antigos de um evento passado podem enganar você.

### Problemas em cabos de cobre

- **Categoria errada**: o Cat 5e suporta 1 Gbps até 100 m; o Cat 6 suporta 10 Gbps até cerca de 55 m; o Cat 6A suporta 10 Gbps até 100 m.
- **Comprimento acima de 100 m** em Ethernet de par trançado causa erros e links que falham.
- **Atenuação**: o sinal enfraquece com a distância.
- **Diafonia (crosstalk)**: o sinal de um par vaza para outro par, em geral por pares destrançados nas terminações (diafonia no fim próximo NEXT e no fim distante FEXT).
- **EMI e interferência**: motores, lâmpadas fluorescentes e cabos de energia perto dos cabos de dados corrompem os sinais. Mantenha distância ou use cabo blindado (STP) aterrado corretamente.
- **Terminações ruins**: pinagem errada (T568A numa ponta e T568B na outra forma um cabo cruzado), pares partidos, pinos danificados.
- **Dano físico**: cabos esmagados, dobrados ou cortados, entrada de água.

### Problemas em fibra

- **Conectores sujos**: a falha mais comum em fibra. Inspecione e limpe antes de qualquer outra coisa.
- **Raio de curvatura** ultrapassado: a luz vaza.
- **Tipo errado**: monomodo e multimodo não se misturam; as fibras multimodo OM3 e OM4 têm alcances diferentes.
- **TX/RX invertidos**: um filamento transmite para o transmissor do outro equipamento.
- **Transceptor incompatível**: módulos SFP com comprimentos de onda ou padrões diferentes em cada ponta (por exemplo, 10GBASE-SR de um lado e LR do outro), ou óptica de terceiros não suportada.
- **Perda de sinal**: verifique os orçamentos de perda em **dB** e os níveis de luz (leituras DOM em `show interfaces transceiver`).

### Problemas de PoE

- **Orçamento excedido**: o switch não consegue alimentar todos os dispositivos.
- **Padrão errado**: uma câmera que precisa de 802.3at (PoE+, até cerca de 30 W na origem) ou de 802.3bt (4 pares, potência maior) em uma porta que só fornece 802.3af.
- **Cabos longos ou de má qualidade** aumentam a queda de tensão.

### Ferramentas

Testadores de cabo e **certificadores** (mapa de fios, comprimento, NEXT, aprovado ou reprovado conforme a categoria), **gerador de tom e sonda** para rastrear cabos, **reflectômetro no domínio do tempo (TDR)** para encontrar a distância até uma falha, **TDR óptico (OTDR)** para fibra, **medidores de luz** e **escopos de inspeção de fibra**, **plugues de loopback** e os diagnósticos de cabo do próprio switch.

### Checklist da camada 1

Antes de testes mais profundos: verifique a luz de link e o status da porta; recoloque os dois conectores; teste um patch cord que você sabe que funciona; teste outra porta do switch; verifique velocidade e duplex; leia e zere os contadores de erro; no caso de fibra, inspecione e limpe os dois conectores e confirme que os tipos de transceptor são compatíveis. Essas verificações levam minutos e resolvem grande parte dos problemas físicos.

```oca-lab
{
  "id": "netp-l-5-2-phy-terminal",
  "type": "terminal",
  "title": "Diagnosticar interface física degradada",
  "prompt": "Inspecione velocidade/duplex do link e contadores de erro em eth0 para isolar falha de cabeamento ou incompatibilidade de duplex. Saídas simuladas. Estes comandos apenas leem o estado da interface; não alteram as configurações do link.",
  "trademark": "Laboratório simulado no navegador alinhado aos tópicos do exame CompTIA Network+ (N10-009). CompTIA e Network+ são marcas registradas da CompTIA, Inc. A OpenCert Academy não é afiliada à CompTIA.",
  "cwd": "/home/netops",
  "tasks": [
    {
      "id": "ethtool",
      "prompt": "Confira velocidade negociada, duplex e detecção do link em eth0.",
      "hint": "ethtool eth0",
      "accept": [
        "^ethtool\\s+eth0\\s*$"
      ],
      "output": "Settings for eth0:\n  Speed: 100Mb/s\n  Duplex: Half\n  Auto-negotiation: off\n  Link detected: yes",
      "diagnostics": [
        {
          "match": "ping",
          "why": "Inspecione os parâmetros físicos com ethtool eth0 antes de fazer testes de camada 3."
        }
      ]
    },
    {
      "id": "iplink",
      "prompt": "Inspecione erros agregados RX/TX e colisões da interface eth0.",
      "hint": "ip -s link show eth0",
      "accept": [
        "^ip\\s+-s\\s+link\\s+show\\s+eth0\\s*$"
      ],
      "output": "2: eth0: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500\n    RX: bytes packets errors dropped missed mcast\n    9482100 10122 412 0 0 0\n    TX: bytes packets errors dropped carrier collsns\n    4819900 9911 0 0 0 289",
      "diagnostics": [
        {
          "match": "^ip\\s+addr",
          "why": "Inspecione os parâmetros físicos com ethtool eth0 antes de fazer testes de camada 3."
        }
      ]
    }
  ],
  "hostTitle": "netops@phy-lab:~ - bash (SSH)",
  "promptText": "[netops@phy-lab ~]$",
  "envBadge": "RHEL 9 | CLI simulada somente leitura"
}
```

## Usar testadores de cabos, OTDRs, loopbacks e contadores de interface

Investigação do técnico:

1. **Contadores de interface** nas portas dos três PCs:

```
switch# show interfaces GigabitEthernet1/0/14 counters errors
Port    Align-Err  FCS-Err  Xmit-Err  Rcv-Err  UnderSize
Gi1/0/14     212     4180         0     4392        37
switch# show logging | include 1/0/14
%LINK-3-UPDOWN: Interface GigabitEthernet1/0/14, changed state to down
%LINK-3-UPDOWN: Interface GigabitEthernet1/0/14, changed state to up
```

Há muitos erros FCS e oscilações de link nas três portas, que compartilham a mesma bandeja de cabos.

2. **Percorrer o trajeto**: agora a bandeja passa ao lado do cabo de alimentação do novo motor da esteira por 8 metros. Os cabos são Cat 5e sem blindagem.
3. **Testar**: um certificador de cabos mostra valores de NEXT reprovados em dois dos três trechos. Um teste TDR no terceiro indica uma falha a 63 m, onde uma empilhadeira esmagou a bandeja.
4. **Corrigir**: redirecionar os cabos por uma bandeja separada, a pelo menos 30 cm da linha de alimentação do motor; substituir o trecho danificado por Cat 6A; refazer as terminações seguindo T568B nas duas pontas; depois, recertificar os três trechos.
5. **Câmera**: `show power inline` mostra que a porta fornece 15.4 W (classe 802.3af), mas a câmera precisa de PoE+ com cerca de 25 W. A porta é movida para um switch compatível com PoE+.

```
switch# show power inline GigabitEthernet1/0/22
Interface Admin  Oper   Power  Device  Class  Max
Gi1/0/22  auto   faulty 0.0    n/a     n/a    15.4
```

6. **Verificar**: contadores zerados, nenhum erro novo após um dia de trabalho completo, câmera transmitindo.

Em um endpoint Linux, as duas primeiras verificações são somente leitura e dão uma boa referência antes de alguém reconectar ou substituir o hardware:

```
$ ethtool eth0
Speed: 100Mb/s
Duplex: Half
Auto-negotiation: off
Link detected: yes
$ ip -s link show dev eth0
RX: bytes packets errors dropped
   9482100 10122    412     0
TX: bytes packets errors dropped carrier collsns
   4819900  9911      0       0       289
```

Considere essa saída uma amostra simulada de chamado, não um formato obrigatório para todo driver. O link está fisicamente ativo, mas half-duplex e os contadores de erro e colisão crescentes justificam verificar a porta do switch e todo o canal de cabeamento. Compare `ethtool eth0` nas duas pontas quando o endpoint também for um host Linux, e compare o duplex e os contadores negociados no switch. Não force full-duplex em apenas um lado como solução rápida: configurações diferentes podem gerar mais colisões. Se as duas pontas negociarem corretamente e os erros continuarem, teste os patch cords e o trecho na parede com um certificador, depois procure danos ou EMI no ambiente. Zere ou registre os contadores somente conforme o procedimento de mudança do local e compare um intervalo novo para que totais antigos não pareçam uma falha atual.

Compare sempre as duas pontas: velocidade, duplex, autonegociação e potência óptica RX.

:::predict O que costuma causar colisões tardias e aumento contínuo de erros FCS/CRC em porta de cobre?
Incompatibilidade de duplex (full vs half) ou dano físico no cabo / EMI.
:::

:::warning Evitar ignorar contadores CRC ou erros de entrada em links ativos
- **Trocar switches antes de testar os cabos.** A maioria dos links que oscilam tem problemas de cabo ou de conector.
- **Ignorar contadores antigos.** Zere-os e meça os erros novos.
- **Cabos de dados junto a cabos de energia ou motores.** Mantenha a separação ou use cabo blindado aterrado corretamente.
- **Não limpar a fibra.** Um conector sujo parece bom e falha. Inspecione e limpe primeiro.
- **Tipos de transceptor misturados.** As duas pontas de um link de fibra precisam usar óptica e tipo de fibra compatíveis.
- **Portas PoE com potência insuficiente.** Verifique a classe do dispositivo e o padrão PoE da porta.
- **Esquecer o patch cord e a ponta do dispositivo.** Técnicos costumam testar o link permanente na parede e pulam os cabos curtos e a placa de rede do dispositivo. Teste o canal inteiro, da porta do switch até o dispositivo, e troque primeiro os patch cords, porque eles são os que mais falham.
:::

:::exam-lens Relacionar sintomas físicos a cabos, ópticas e testadores
- Interprete o status e os contadores da interface: CRC, runts, giants, late collisions, drops, flaps.
- Identifique problemas de cobre: limites de categoria e de comprimento, atenuação, diafonia, EMI, pinagem errada, danos.
- Identifique problemas de fibra: conectores sujos, raio de curvatura, troca de TX/RX, transceptores e tipos de fibra incompatíveis.
- Diagnostique incompatibilidades de orçamento e de padrão de PoE.
- Escolha a ferramenta certa: certificador, testador, gerador de tom, TDR, OTDR, medidor de luz.

Pontos principais:

- Problemas de camada 1 aparecem como links que oscilam, velocidades baixas e contadores de erro.
- Cobre falha por comprimento, categoria, diafonia, interferência e terminações ruins.
- Fibra falha por sujeira, curvas, filamentos trocados e ópticas incompatíveis.
- Problemas de PoE vêm de orçamentos e de padrões.
- Teste com a ferramenta certa antes de trocar equipamentos.
:::
