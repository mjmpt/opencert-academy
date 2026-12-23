---
id: netp-l-1.5
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.5]
lang: pt-br
title: "Meios de transmissão: cobre, fibra e wireless"
summary: "Categorias de par trançado, coaxial, fibra monomodo e multimodo, velocidades, distâncias e quando escolher cada meio."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/3/
    title: "IEEE 802.3 Ethernet Working Group (IEEE)"
    checked: 2026-11-23
    expect: ["ethernet"]
  - url: https://standards.ieee.org/ieee/802.3/10422/
    title: "IEEE 802.3 Standard for Ethernet (IEEE)"
    checked: 2026-11-23
    expect: ["ethernet"]
  - url: https://www.rfc-editor.org/rfc/rfc826
    title: "RFC 826, Ethernet Address Resolution Protocol (IETF)"
    checked: 2026-11-23
    expect: ["ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Quedas de Wi-Fi no galpão causadas por EMI perto de motores
Uma empresa está cabeando um novo andar. O terceirizado da obra cotou cabo categoria 5e porque é barato. O técnico de rede sabe que o prédio vai receber access points Wi-Fi 6, uplinks de 10 Gbps para a sala de servidores e câmeras que precisam de energia pelo cabo. Um segundo chamado do data center informa que um link de 10 Gbps entre dois prédios funciona em um jumper curto, mas falha em uma distância maior. Os dois casos se resumem a escolher o meio certo para a distância, a velocidade e o ambiente.
:::

## Comparar cabo de cobre par trançado, fibra monomodo e multimodo

### Par trançado de cobre

O par trançado é o cabo padrão para desktops, telefones e access points. Pares de fios de cobre são torcidos juntos, de modo que a interferência em um fio é cancelada no seu par. Torções mais apertadas oferecem melhor desempenho. Ethernet sobre par trançado usa conectores 8P8C (comumente chamados de RJ45) e um comprimento máximo de canal de **100 metros** (328 ft), formado por até 90 m de cabo horizontal permanente mais os patch cords.

| Categoria | Uso típico em Ethernet | Classificação de banda | Observações |
|---|---|---|---|
| Cat 5 | 100 Mbps | 100 MHz | Obsoleto |
| Cat 5e | 1 Gbps (1000BASE-T) | 100 MHz | Mínimo para novas instalações gigabit |
| Cat 6 | 1 Gbps, 10 Gbps até cerca de 55 m | 250 MHz | Comum em instalações novas |
| Cat 6a | 10 Gbps (10GBASE-T) até 100 m | 500 MHz | Mais grosso, geralmente blindado |
| Cat 7 e 8 | 25/40 Gbps em trechos curtos (Cat 8, até 30 m) | 600 MHz a 2 GHz | Top-of-rack em data centers |

- **UTP** (sem blindagem) é o mais barato e flexível. Cabos **STP/FTP/S/FTP** (blindados) acrescentam folha ou malha para resistir à interferência eletromagnética (EMI) e ao crosstalk, e exigem aterramento adequado.
- Cabo **sólido** é para trechos permanentes dentro de paredes. Cabo **flexível** (stranded) é flexível e usado em patch cords.
- Jaquetas **com classificação plenum** (CMP) liberam menos fumaça tóxica e são obrigatórias em espaços de circulação de ar. O **PVC** (CMR, riser) é usado nos demais locais.

### Cabo coaxial

O coaxial tem um condutor central, isolamento, uma blindagem trançada e uma jaqueta. Ele transporta TV a cabo e internet por cabo modem até a residência, normalmente com conectores **tipo F**. O RG-6 é o tipo residencial comum, e o RG-59 é usado em trechos curtos de baixa frequência. O coaxial resiste bem à interferência, mas não é mais usado em novas instalações de LAN.

### Cabo de fibra óptica

A fibra transporta pulsos de luz por um núcleo de vidro, por isso é imune à EMI, não vaza sinal e suporta longas distâncias e velocidades muito altas.

| Tipo | Tamanho do núcleo | Fonte de luz | Alcance típico | Uso |
|---|---|---|---|---|
| Multimodo (MMF) OM3 / OM4 | 50 micrômetros | Laser VCSEL (850 nm) | 10 Gbps até cerca de 300 a 400 m | Dentro de um prédio ou campus |
| Monomodo (SMF) OS2 | 9 micrômetros | Laser (1310 ou 1550 nm) | 10 km a 80 km e além | Entre prédios, metro, WAN |

O multimodo tem um núcleo mais largo, então a luz percorre vários caminhos e se espalha (dispersão modal), o que limita a distância. O monomodo permite um único caminho, então os sinais viajam muito mais longe com menos perda. A cor da jaqueta muitas vezes indica o tipo: laranja ou aqua para multimodo, amarelo para monomodo; ainda assim, a prova espera que você leia as etiquetas, e não confie apenas na cor.

### Wireless como meio

Wi-Fi, celular e enlaces de rádio ponto a ponto compartilham um meio aberto a interferências. Eles servem para mobilidade e para locais difíceis de cabear. Oferecem vazão menor e variável, e exigem mais segurança do que os enlaces cabeados.

### Conexão direta e outros cabos

- **Cobre de conexão direta (DAC)** é um cabo twinax curto com transceptores embutidos em cada ponta. É usado entre um switch e um servidor no mesmo rack, em até cerca de 7 m para os tipos passivos.
- **Cabos ópticos ativos (AOC)** têm ópticas acopladas a um cabo de fibra fixo, para trechos de dezenas de metros.
- **Cabos seriais e de console** usam RJ45 para DB9 ou USB para gerenciamento fora de banda.

### Fibra bidirecional e duplex

Os enlaces de fibra padrão usam dois filamentos, um para transmitir e outro para receber (duplex). Os transceptores **bidirecionais (BiDi)** enviam e recebem em comprimentos de onda diferentes por um único filamento, reduzindo à metade a quantidade de fibras.

## Selecionar mídia conforme distância, banda e interferência

Para o novo andar, o técnico escolhe:

1. **Cabeamento horizontal:** Cat 6a para todas as mesas, tomadas de parede e pontos de access point. Ele suporta 10GBASE-T e uplinks Wi-Fi 6 multigigabit (2,5 e 5 Gbps), e entrega PoE com confiabilidade dentro de 100 m.
2. **Prumada até a sala de servidores:** fibra multimodo OM4 para 40 m. Um módulo SFP+ de curto alcance de 10 Gbps é barato.
3. **Entre prédios:** OS2 monomodo, porque o trecho de 600 m excede os limites do multimodo para 10 Gbps.

Para o link do prédio que falha, o técnico lê os detalhes do transceptor no switch:

```
Switch# show interfaces transceiver detail
Gi1/0/49   Temperature: 38.1 C
           Tx Power: -2.1 dBm   Rx Power: -14.8 dBm
           Type: 10GBASE-SR  (850 nm, multimode)
```

O transceptor é um módulo SR para multimodo em 850 nm, mas o cabo entre os prédios é monomodo e tem 600 m. A luz recebida é muito fraca (-14,8 dBm), bem abaixo da sensibilidade do módulo. Usar uma óptica 10GBASE-LR compatível (1310 nm, monomodo) no cabo monomodo resolve o problema. Um jumper curto funcionava porque a perda em alguns metros é mínima.

As regras práticas para a prova:

| Requisito | Meio |
|---|---|
| Desktop, telefone, AP, até 100 m, PoE | Par trançado, Cat 5e ou superior (Cat 6a para 10G) |
| Ambiente com ruído (motores, luminárias) | Par trançado blindado ou fibra |
| Entre prédios, longa distância | Fibra monomodo |
| Dentro do rack, curto, 10/25/40G de baixo custo | DAC |
| Dentro de um prédio, 10G ou mais, de 100 a 400 m | Fibra multimodo |
| Entrega de TV a cabo ou do ISP | Coaxial |

Você pode confirmar, a partir de um host, o que um link negociou:

```
PS C:\> Get-NetAdapter | Format-Table Name, LinkSpeed, FullDuplex
Name        LinkSpeed  FullDuplex
Ethernet    1 Gbps     True
```

Um link de 1 Gbps em um trecho Cat 6a que deveria entregar 10 Gbps sugere um cabo danificado, uma terminação ruim ou uma porta de switch limitada a 1 Gbps.

Confira exigências antichamas (plenum) antes de passar cabos em forros de ventilação e arquive certificações.

:::predict Qual tipo de fibra suporta backbones de campus de vários quilômetros com laser?
A fibra monomodo (SMF) usa núcleo estreito e laser para alcançar distâncias muito maiores.
:::

:::warning Evitar passar cobre comum próximo a cabos de alta tensão
- **Passar de 100 m em par trançado.** A atenuação e o atraso fazem os links cair ou negociar uma velocidade menor.
- **Misturar tipos de fibra.** Monomodo e multimodo não interoperam, e o mesmo vale para comprimentos de onda incompatíveis.
- **Transceptores incompatíveis.** SR precisa de multimodo, LR precisa de monomodo, e as duas pontas de um link devem ser do mesmo tipo.
- **Passar cabo ao lado de linhas de energia.** A interferência causa erros de CRC. Cruze os cabos de energia em ângulo reto ou use blindagem.
- **Usar cabo sem classificação plenum em espaço plenum.** Isso viola o código de incêndio.
- **Dobrar a fibra com raio muito pequeno.** Ultrapassar o raio mínimo de curvatura causa perda. Manuseie com cuidado.
:::

:::exam-lens Adequar categorias de cabo, distâncias e bandas sem fio ao local
- Associar um requisito (distância, velocidade, EMI, tipo de prédio) a um meio de cobre ou de fibra.
- Conhecer o limite de 100 m e as velocidades por categoria.
- Diferenciar monomodo de multimodo pelo núcleo, pela fonte e pela distância.
- Saber quando cabos plenum, blindados ou de conexão direta são apropriados.
- Reconhecer um par de transceptor e fibra compatíveis.

Pontos principais:

- O par trançado cobre os últimos 100 m, com Cat 6a para 10 Gbps e PoE.
- O coaxial transporta o serviço da operadora e é raro em novos projetos de LAN.
- A fibra multimodo atende trechos curtos dentro de prédios; a monomodo atende os longos.
- Blindagem, fibra e jaquetas plenum resolvem necessidades de interferência e de código de incêndio.
- As duas pontas de um link de fibra precisam de ópticas e de tipo de fibra compatíveis.
:::
