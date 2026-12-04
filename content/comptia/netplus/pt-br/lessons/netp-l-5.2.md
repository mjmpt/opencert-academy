---
id: netp-l-5.2
exam: netplus
lang: pt-br
title: "Solução de problemas em cabeamento e interfaces físicas"
summary: "Como encontrar e corrigir problemas da camada 1: falhas e categorias de cabos, atenuação, diafonia e interferência, problemas em fibra, incompatibilidade de transceptores, contadores de interface (CRC, runts, giants), problemas de PoE e status de porta."
---

## Cenário

Um escritório de um armazém relata que três computadores perto da doca de carga "caem da rede o tempo todo" durante o dia, e uma nova câmera de segurança instalada na parede da doca não liga de jeito nenhum. O switch mostra as portas desses computadores subindo e caindo. O gerente do armazém diz que os cabos "funcionavam bem por anos", mas no mês passado empilhadeiras foram movidas e um novo motor de esteira foi instalado. O técnico suspeita de problemas físicos e precisa comprovar isso.

## O que você precisa saber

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

## Como funciona na prática

A investigação do técnico:

1. **Contadores de interface** nas três portas dos computadores:

```
switch# show interfaces GigabitEthernet1/0/14 counters errors
Port    Align-Err  FCS-Err  Xmit-Err  Rcv-Err  UnderSize
Gi1/0/14     212     4180         0     4392        37
switch# show logging | include 1/0/14
%LINK-3-UPDOWN: Interface GigabitEthernet1/0/14, changed state to down
%LINK-3-UPDOWN: Interface GigabitEthernet1/0/14, changed state to up
```

Muitos erros FCS e flaps nas três portas, que compartilham uma mesma calha de cabos.

2. **Percorrer o caminho**: a calha passa agora ao lado do cabo de energia do novo motor da esteira, por 8 metros. Os cabos são Cat 5e sem blindagem.
3. **Testar**: um certificador de cabos mostra valores de NEXT reprovados em duas das três linhas. Um teste de TDR na terceira mostra uma falha a 63 m, onde uma empilhadeira esmagou a calha.
4. **Corrigir**: refazer o roteamento dos cabos em uma calha separada, a pelo menos 30 cm do cabo de energia do motor, substituir a linha danificada por Cat 6A, refazer as terminações seguindo T568B nas duas pontas e, depois, recertificar as três linhas.
5. **Câmera**: `show power inline` mostra que a porta fornece 15,4 W (classe 802.3af), mas a câmera precisa de PoE+ de cerca de 25 W. A porta é movida para um switch com suporte a PoE+.

```
switch# show power inline GigabitEthernet1/0/22
Interface Admin  Oper   Power  Device  Class  Max
Gi1/0/22  auto   faulty 0.0    n/a     n/a    15.4
```

6. **Verificar**: contadores zerados, nenhum erro novo após um dia de trabalho completo, câmera transmitindo.

## Armadilhas comuns

- **Trocar switches antes de testar os cabos.** A maioria dos links que oscilam tem problemas de cabo ou de conector.
- **Ignorar contadores antigos.** Zere-os e meça os erros novos.
- **Cabos de dados junto a cabos de energia ou motores.** Mantenha a separação ou use cabo blindado aterrado corretamente.
- **Não limpar a fibra.** Um conector sujo parece bom e falha. Inspecione e limpe primeiro.
- **Tipos de transceptor misturados.** As duas pontas de um link de fibra precisam usar óptica e tipo de fibra compatíveis.
- **Portas PoE com potência insuficiente.** Verifique a classe do dispositivo e o padrão PoE da porta.
- **Esquecer o patch cord e a ponta do dispositivo.** Técnicos costumam testar o link permanente na parede e pulam os cabos curtos e a placa de rede do dispositivo. Teste o canal inteiro, da porta do switch até o dispositivo, e troque primeiro os patch cords, porque eles são os que mais falham.

## Foco do exame

- Interprete o status e os contadores da interface: CRC, runts, giants, late collisions, drops, flaps.
- Identifique problemas de cobre: limites de categoria e de comprimento, atenuação, diafonia, EMI, pinagem errada, danos.
- Identifique problemas de fibra: conectores sujos, raio de curvatura, troca de TX/RX, transceptores e tipos de fibra incompatíveis.
- Diagnostique incompatibilidades de orçamento e de padrão de PoE.
- Escolha a ferramenta certa: certificador, testador, gerador de tom, TDR, OTDR, medidor de luz.

## Resumo

- Problemas de camada 1 aparecem como links que oscilam, velocidades baixas e contadores de erro.
- Cobre falha por comprimento, categoria, diafonia, interferência e terminações ruins.
- Fibra falha por sujeira, curvas, filamentos trocados e ópticas incompatíveis.
- Problemas de PoE vêm de orçamentos e de padrões.
- Teste com a ferramenta certa antes de trocar equipamentos.
