---
id: netp-l-2.4
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-2.4]
lang: pt-br
title: "Instalações físicas: racks, cabeamento, energia e ambiente"
summary: "O que importa na instalação de equipamentos de rede: salas IDF e MDF, unidades de rack e fluxo de ar, patch panels e organização de cabos, energia (UPS, PDU, circuitos), monitoramento ambiental, supressão de incêndio e segurança física."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/3/af/
    title: "IEEE 802.3af DTE Power via MDI (IEEE 802.3 WG)"
    checked: 2026-11-24
    expect: ["power"]
  - url: https://csrc.nist.gov/glossary/term/availability
    title: "Availability (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["availability"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls"
    checked: 2026-11-24
    expect: ["security and privacy controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Armário IDF superaquece após adicionar switches PoE em rack fechado
Um escritório de advocacia em crescimento ocupa um segundo andar. O plano diz "coloque os switches no armário de limpeza". Durante a vistoria, o técnico de rede encontra ausência de refrigeração, uma única tomada de parede dividida com um aspirador de pó, um cano de água passando pelo teto e uma porta sem fechadura. No ano passado, a sala de servidores principal superaqueceu em agosto e dois switches queimaram. O sócio responsável pergunta o que uma instalação adequada exige e quanto ela custará. Esta lição trata do lado físico das redes, que causa mais interrupções do que a maioria dos erros de configuração.
:::

## Planejar fluxo de ar, cabeamento, energia UPS e aterramento

### Salas e distribuição

- O **main distribution frame (MDF)** é a sala central onde costumam ficar os circuitos de Internet, os switches core, os firewalls e os servidores.
- Os **intermediate distribution frames (IDFs)** são armários de fiação menores em cada andar ou seção do prédio, conectados ao MDF por cabeamento de backbone (muitas vezes fibra).
- **Ponto de demarcação (demarc)**: onde termina a responsabilidade do provedor e começa a sua. Saiba onde ele fica e identifique-o.
- Os trechos horizontais de cobre do IDF até as tomadas de parede são limitados a **100 metros** para Ethernet em par trançado (enlace permanente de 90 m mais os patch cords), então pisos grandes precisam de mais de um IDF.

### Racks

- A altura dos equipamentos de rack é medida em **unidades de rack (U)**: 1U = 1,75 polegadas (44,45 mm). Racks comuns têm 42U.
- Racks de **duas colunas** comportam patch panels e switches leves; racks de **quatro colunas** e gabinetes fechados comportam servidores e equipamentos pesados.
- Planeje o **fluxo de ar**: a maioria dos equipamentos de rede e de servidores puxa ar frio pela frente e expele ar quente pela traseira. Organize as fileiras em layout de **corredor quente / corredor frio**, use painéis cegos nos espaços vazios e mantenha a direção do fluxo dos switches (frente para trás ou trás para frente) coerente com a sala.
- Equipamentos pesados ficam embaixo; deixe espaço para a organização dos cabos e para o crescimento.

### Cabeamento e identificação

- **Patch panels** terminam os cabos horizontais no rack; patch cords curtos conectam os panels aos switches.
- Use **organizadores de cabos** horizontais e verticais, separe energia e dados, respeite o raio de curvatura (especialmente na fibra) e evite amarras apertadas que esmagam os cabos.
- **Identifique** as duas pontas de cada cabo e de cada porta, e mantenha a documentação (mapas de portas, diagramas de rack) atualizada.
- Cabo com classificação plenum é exigido em espaços de circulação de ar pelos códigos de obras em muitos lugares.

### Energia

| Componente | Finalidade |
|---|---|
| Circuito dedicado | Impede que outras cargas desarmem o disjuntor dos equipamentos de rede |
| UPS (fonte ininterrupta) | Mantém os equipamentos ligados em quedas curtas e permite um desligamento limpo em quedas longas; dimensionado em VA/W e autonomia |
| PDU (unidade de distribuição de energia) | Distribui energia no rack; PDUs gerenciadas informam a carga e podem desligar tomadas remotamente |
| Fontes redundantes | Duas fontes em PDUs e circuitos separados sobrevivem a uma falha |
| Gerador | Quedas longas, com chave de transferência automática |
| Orçamento de PoE | Potência total que o switch pode fornecer a telefones, APs e câmeras |

Calcule a carga: some a potência de todos os dispositivos, mantenha o UPS em uma fração segura da sua capacidade e verifique a autonomia nessa carga.

### Ambiente

Monitore **temperatura** e **umidade** com sensores que emitam alertas. Calor demais reduz a vida útil do hardware; umidade muito baixa aumenta o risco de estática; umidade excessiva causa condensação. Mantenha os canos de água afastados ou instale detecção de vazamento. As salas precisam de **supressão de incêndio** adequada a equipamentos eletrônicos (sistemas de agente limpo são comuns em salas de servidores; chuveiros automáticos costumam ser exigidos pelo código), além de detecção de fumaça.

### Segurança física

Tranque salas e armários, controle o acesso com crachás e registros, use câmeras quando justificado, e nunca deixe portas de patch ativas em áreas públicas. O acesso físico a um switch dá a um atacante uma porta de console e uma forma de contornar os controles de rede.

### Documentação da sala

Toda instalação precisa de um pequeno conjunto de documentos guardado junto ao rack e na wiki de TI: uma **elevação do rack** (o que fica em cada U), um **mapa de portas** do patch panel até a tomada de parede, um **mapa de energia** (qual dispositivo fica em qual PDU, UPS e circuito), e os contatos e IDs de circuito do provedor no demarc. Quando um técnico é chamado à noite, esses documentos decidem se o conserto leva dez minutos ou duas horas. Atualize-os como parte de cada mudança, e não depois.

## Auditar instalações físicas quanto a resfriamento e carga elétrica

A recomendação do técnico para o novo andar:

1. **Sala**: transforme um pequeno escritório em um IDF, em vez do armário. Ele terá uma porta com fechadura e acesso por crachá, um circuito dedicado de 20 A, uma pequena unidade de ar-condicionado split e um sensor de temperatura e umidade que envia e-mail para a caixa de TI.
2. **Rack**: um gabinete fechado de 24U com fluxo de ar frente para trás, dois patch panels de 48 portas, dois switches PoE de 48 portas, organizadores horizontais entre painéis e switches, e painéis cegos nos espaços não usados.
3. **Backbone**: dois filamentos de fibra multimodo OM4 até o MDF do andar de baixo (cerca de 40 m), com módulos SFP+ para uplinks de 10 Gbps.
4. **Energia**: um UPS de rack line-interactive de 1500 VA. Cálculo de carga:

```
2 x PoE switch (base)          2 x 60 W  = 120 W
PoE devices: 20 phones x 6 W            = 120 W
             6 APs x 15 W               =  90 W
Patch panel lights, sensor               =  10 W
Total                                    ≈ 340 W
UPS 1500 VA / 1000 W -> about 34 % load; vendor chart gives about 25 minutes runtime
```

5. **Documentação**: diagrama de elevação do rack, mapa de portas e identificação (`IDF2-PP1-24` no panel, a mesma no espelho da tomada de parede).

O sócio aprova a conversão do armário em IDF depois de ver que o plano do armário repetiria a falha do verão passado.

Dimensione o orçamento PoE com pico de inicialização e alimentações A/B separadas.

:::predict Por que racks ficam frente a frente e costas com costas em corredores frios e quentes?
Alinhar entradas e saídas impede que o ar quente retorne às entradas de equipamentos vizinhos.
:::

:::warning Evitar ligar switches com fontes duplas no mesmo circuito de UPS
- **Armários sem refrigeração.** Switches e baterias de UPS falham cedo com o calor. Planeje a refrigeração desde o primeiro dia.
- **Compartilhar circuitos com outras cargas.** Uma chaleira ou um aspirador desarmam o disjuntor. Use um circuito dedicado.
- **Ignorar o limite de 100 m do cobre.** Trechos longos causam erros que parecem problemas de software. Adicione um IDF ou use fibra.
- **Falta de identificação.** Cada mudança vira uma caça manual aos cabos. Identifique as duas pontas.
- **Direções de fluxo de ar misturadas.** Switches trás para frente em um rack frente para trás jogam ar quente na entrada. Combine o fluxo de ar.
- **Salas de rede deixadas abertas.** O acesso físico anula a maioria dos controles de segurança de rede.
:::

:::exam-lens Conferir padrões físicos, fluxo de ar, orçamento elétrico e identificação
- Explicar MDF, IDF, demarc e a diferença entre cabeamento de backbone e horizontal.
- Planejar racks: unidades de rack, fluxo de ar, corredores quente e frio, organização de cabos e identificação.
- Escolher componentes de energia: circuitos dedicados, UPS, PDU, fontes redundantes, geradores e orçamento de PoE.
- Explicar os controles ambientais (temperatura, umidade, supressão de incêndio) e a segurança física.

Pontos principais:

- O MDF concentra os equipamentos de core; os IDFs atendem os andares por links de backbone.
- Racks precisam de fluxo de ar planejado, organização de cabos e identificação.
- Circuitos dedicados, UPS, PDUs e fontes redundantes mantêm a energia estável.
- Monitore temperatura e umidade e use supressão de incêndio adequada.
- Tranque as salas de rede; o acesso físico contorna os controles lógicos.
:::
