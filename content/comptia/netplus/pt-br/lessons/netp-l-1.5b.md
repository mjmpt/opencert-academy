---
id: netp-l-1.5b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.5]
lang: pt-br
title: "Conectores, transceptores e padrões de terminação"
summary: "Conectores de cobre e de fibra, transceptores da família SFP, padrões de fiação T568A e T568B e os padrões Ethernet pelo nome."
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
  - url: https://www.rfc-editor.org/rfc/rfc791
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-11-23
    expect: ["internet protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Novo uplink 10G não fecha link por módulos SFP incompatíveis
Um técnico precisa terminar 24 cabos em um armário de telecomunicações e encomendar ópticas para um novo switch. O patch panel está identificado como T568B, as tomadas de parede existentes estão fiadas em T568A, e a lista de compras diz "SFP, SFP+, QSFP, LC, SC, MPO". O técnico precisa saber qual padrão seguir, em que um cabo direto se diferencia de um cruzado e qual conector e transceptor pertencem a cada link. Uma escolha errada não causa incêndio, mas pode custar um dia de troubleshooting.
:::

## Identificar conectores de cobre, fibra e transceptores SFP

### Conectores de cobre

| Conector | Uso | Observações |
|---|---|---|
| 8P8C ("RJ45") | Ethernet | Oito condutores, quatro pares |
| RJ11 | Telefone analógico, DSL | Seis posições, normalmente dois pinos usados na linha |
| Tipo F | TV a cabo e cabo modem | Rosqueado |
| BNC | Ethernet coaxial antiga, vídeo, equipamentos de teste | Travamento por baioneta |
| DB-9 (RS-232) | Console serial | Muitas vezes usado com adaptador USB |
| USB-C, Micro-USB | Console em equipamentos mais novos | |

### Conectores de fibra

| Conector | Descrição | Uso típico |
|---|---|---|
| LC (Lucent) | Formato pequeno, trava push-pull, clipe duplex | Switches modernos e SFPs |
| SC (Subscriber) | Quadrado, push-pull | Patch panels, equipamentos antigos, PON |
| ST (Straight Tip) | Redondo com baioneta | Multimodo antigo |
| MPO/MTP | 12 ou 24 fibras em uma única ferrule retangular | Óptica paralela de 40G e 100G, troncos de alta densidade |
| FC | Redondo rosqueado | Equipamentos de teste, telecomunicações |

Os conectores vêm com diferentes tipos de polimento. O **UPC** (ultra physical contact) costuma ser azul, e o **APC** (angled physical contact, ângulo de 8 graus) é verde. O APC reduz a reflexão de retorno e é usado em TV a cabo e em redes ópticas passivas. Nunca encaixe um APC em um UPC.

### Transceptores

Um transceptor é um módulo de troca a quente que converte sinais elétricos para o meio. As portas do switch oferecem o encaixe, e você escolhe o módulo.

| Formato | Velocidade | Observações |
|---|---|---|
| SFP | 1 Gbps (até 4 Gbps) | Small form-factor pluggable, LC duplex |
| SFP+ | 10 Gbps | Mesmo tamanho do SFP, eletrônica diferente |
| SFP28 | 25 Gbps | |
| QSFP+ | 40 Gbps | Quatro pistas de 10 Gbps, MPO ou LC |
| QSFP28 | 100 Gbps | Quatro pistas de 25 Gbps |
| QSFP-DD / OSFP | 400 Gbps | Oito pistas |
| GBIC | 1 Gbps | Mais antigo e maior que o SFP |

Os nomes dos módulos seguem a nomenclatura IEEE 802.3: `1000BASE-T` (cobre), `1000BASE-SX` (ondas curtas, multimodo), `1000BASE-LX` (ondas longas), `10GBASE-SR` (alcance curto, multimodo), `10GBASE-LR` (alcance longo, monomodo, 10 km) e `10GBASE-T` (par trançado). O primeiro número é a velocidade, BASE indica sinalização em banda base, e o sufixo descreve o meio ou o alcance.

### Padrões de fiação

Os padrões **TIA/EIA-568** definem a ordem dos oito fios em um plugue 8P8C. T568A e T568B diferem apenas porque os pares 2 e 3 trocam de lugar.

| Pino | T568A | T568B |
|---|---|---|
| 1 | Branco/verde | Branco/laranja |
| 2 | Verde | Laranja |
| 3 | Branco/laranja | Branco/verde |
| 4 | Azul | Azul |
| 5 | Branco/azul | Branco/azul |
| 6 | Laranja | Verde |
| 7 | Branco/marrom | Branco/marrom |
| 8 | Marrom | Marrom |

- Um cabo **direto** tem o mesmo padrão nas duas pontas. Ele conecta dispositivos diferentes, como um PC a um switch.
- Um cabo **cruzado** tem T568A em uma ponta e T568B na outra. Era necessário para dispositivos iguais (switch com switch) antes do auto MDI-X. As portas modernas detectam e corrigem o par automaticamente, então cabos cruzados quase não são mais necessários.
- Um cabo **rollover** (console) inverte todos os pinos e conecta a porta serial de um PC ao console de um equipamento.
- Ethernet de 10/100 Mbps usa os pinos 1, 2, 3 e 6. Gigabit e velocidades superiores usam os quatro pares.

### Hardware de terminação

- **Patch panel**: terminação fixa para o cabo horizontal, com patch cords curtos até o switch.
- **Bloco 110** e **bloco 66**: blocos de punch-down. Uma **ferramenta de punch-down** assenta e corta cada condutor. O 110 é usado para dados, e o 66 para voz antiga.
- **Keystone jack** e **espelho de tomada**: a terminação na ponta do usuário.
- **Ponto de demarcação (demarc)**: onde termina a responsabilidade do provedor e começa a do cliente.
- **MDF** (main distribution frame) e **IDF** (intermediate distribution frame): as salas de fiação principal e secundárias.

## Aplicar padrões T568A e T568B de forma consistente

**Terminando um trecho.** Siga o único padrão usado em todo o prédio (T568B aqui), porque misturar padrões em um mesmo trecho gera um par dividido com crosstalk alto.

1. Descasque cerca de 25 mm da jaqueta e destorça apenas o necessário (menos de 13 mm para Cat 6).
2. Organize os pares na ordem T568B e faça o punch-down de cada condutor no bloco do patch panel com a ferramenta 110.
3. Termine a tomada de parede da mesma forma e identifique as duas pontas.
4. Teste com um certificador de cabos ou, no mínimo, com um testador de mapa de fios. Um bom resultado lista cada par de pinos:

```
Wire map: 1-1 2-2 3-3 4-4 5-5 6-6 7-7 8-8   PASS
Length: 47 m    NEXT margin: 6.2 dB   PASS
```

Um par invertido mostraria `3-6, 6-3`, e um par dividido passa na continuidade, mas reprova no crosstalk (NEXT).

**Encomendando as ópticas.** Para o novo switch:

| Link | Distância | Fibra | Módulo |
|---|---|---|---|
| Switch até o rack de servidores | 3 m | nenhuma (DAC) | Cabo SFP+ DAC |
| Switch até a distribuição | 60 m | OM4 | 10GBASE-SR SFP+, LC |
| Prédio a prédio | 600 m | OS2 | 10GBASE-LR SFP+, LC |
| Core a core | 40 km | OS2 | 10GBASE-ER ou ZR |

Você pode verificar o módulo instalado no switch:

```
Switch# show inventory
NAME: "TenGigabitEthernet1/1/1", DESCR: "10GBASE-SR SFP+"
Switch# show interfaces status
Port      Name     Status      Vlan  Duplex  Speed  Type
Te1/1/1   uplink   connected   trunk full    10G    10GBase-SR
```

### Comparando conectores de relance

| Necessidade | Escolha |
|---|---|
| Fibra duplex, alta densidade | LC |
| Uso simples em painel push-pull | SC |
| Fibra paralela de 40G ou 100G | MPO/MTP |
| Eliminar a reflexão de retorno em PON ou CATV | APC (verde) |

Mantenha pares SFP/SFP+ sobressalentes identificados por comprimento de onda, alcance e tipo de fibra em cada rack.

:::predict Por que comprimento de onda e tipo de fibra devem coincidir nos dois lados de um link SFP?
Uma óptica monomodo de 1310 nm não opera de forma confiável com uma multimodo de 850 nm.
:::

:::warning Evitar misturar T568A de um lado e T568B do outro sem intenção
- **Misturar T568A e T568B em um mesmo cabo.** O resultado é um cruzado e, se estiver dentro da parede, um descasamento com o patch panel.
- **Destorcer demais.** Isso aumenta o crosstalk. Mantenha as torções até o conector.
- **Usar módulos de terceiros não suportados.** Alguns switches rejeitam ópticas desconhecidas. Verifique a compatibilidade com o fabricante.
- **Encaixar conectores APC em UPC.** Causa danos e perda alta.
- **Não limpar as pontas da fibra.** Um grão de poeira causa perda. Inspecione e limpe antes de cada encaixe.
- **Presumir que o SFP+ encaixa nas duas direções em gaiolas SFP.** Um módulo SFP+ em uma gaiola SFP apenas de 1 Gbps não negocia 10G.
:::

:::exam-lens Reconhecer conectores, ópticas e padrões de pinagem
- Identificar conectores pela imagem ou descrição (LC, SC, ST, MPO, RJ11, 8P8C, tipo F, BNC).
- Associar formatos de transceptor às velocidades.
- Aplicar T568A e T568B, cabo direto e cruzado corretamente.
- Ler um nome de padrão Ethernet (por exemplo, 10GBASE-LR) e inferir velocidade e meio.
- Nomear o hardware e as ferramentas de terminação (punch-down, patch panel, demarc).

Pontos principais:

- Plugues Ethernet 8P8C seguem T568A ou T568B; pontas com o mesmo padrão formam um cabo direto.
- LC e SC são os conectores duplex de fibra comuns, e o MPO transporta muitas fibras para 40G e 100G.
- SFP é 1G, SFP+ é 10G, SFP28 é 25G, QSFP+ é 40G e QSFP28 é 100G.
- Nomes Ethernet como 10GBASE-SR codificam velocidade, sinalização e meio.
- Termine com um único padrão, identifique as duas pontas e teste com um testador de cabos.
:::
