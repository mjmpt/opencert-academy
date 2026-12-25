---
id: itil-l-5.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-5.2]
lang: pt-br
title: "Mapeamento e gerenciamento de fluxos de valor"
summary: "Explique o propósito do mapeamento e do gerenciamento, a relação entre eles e os elementos de um mapa útil."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Value Stream Mapping and Management", "identify, map, and manage value streams"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Mapeamento e gerenciamento de fluxos de valor
Uma equipe de alta hospitalar desenha seu fluxo em um quadro branco após um inverno de esperas por macas. A imagem mostra doze etapas e três filas, mas ninguém registra tempos, responsáveis ou onde os resumos de alta retornam para correções. Dois meses depois o cartaz está desatualizado e as esperas estão em outro lugar. O gerente de operações reinicia o trabalho corretamente: mapear o estado atual com tempos medidos de etapas, acordar o estado futuro e depois gerenciar o fluxo semanalmente contra métricas de fluxo para que o mapa permaneça uma ferramenta de trabalho em vez de decoração de parede.
:::

## O que você precisa saber

### Mapeamento torna o fluxo visível e mensurável

O mapeamento de fluxos de valor registra as etapas que uma demanda segue, as filas entre etapas, as passagens e o tempo que cada etapa leva ou espera. Um bom mapa mede o tempo de trabalho separadamente do tempo de espera, porque as esperas geralmente dominam o tempo de fluxo e se escondem nas passagens. Ele também marca ciclos de retrabalho, onde informação ausente envia o trabalho para trás. O propósito é qualidade de decisão: o esforço de melhoria vai para a restrição medida em vez da reclamação mais alta.

Julgue um mapa por saber se tempos, filas e responsáveis estão registrados. Um diagrama de caixas sem medidas é uma opinião, não um mapa de estado atual.

### Gerenciamento mantém o fluxo melhorando após o mapa

O gerenciamento de fluxos de valor é a disciplina contínua que revisa métricas de fluxo, remove bloqueios e ajusta o fluxo à medida que demanda e capacidade mudam. O mapeamento responde onde estamos agora e onde queremos estar. O gerenciamento responde como o fluxo se desempenha nesta semana, o que mudou e qual restrição atacar em seguida. Equipes que mapeiam uma vez e nunca gerenciam geralmente veem a restrição migrar para uma nova etapa enquanto suas melhorias miram a antiga.

Escolha linguagem de gerenciamento quando um cenário envolve revisões semanais, gargalos que migram ou um mapa que parou de corresponder à realidade.

### Elementos de um mapa útil de fluxo de valor

Um mapa utilizável mostra o evento gatilho, cada etapa em sequência, o responsável por cada etapa, tamanhos de fila ou tempos de espera, tempos de trabalho, passagens e suas taxas de falha e a medida de resultado no final. Ele marca etapas de habilitação e fornecedores externos com o mesmo cuidado das etapas internas. Datas e fontes de dados importam, porque um mapa desenhado de memória em janeiro engana decisões em junho. O elemento final é o conjunto de medidas: tempo de fluxo, vazão, taxa de retrabalho e qualidade do resultado.

Quando uma opção do exame lista elementos de mapa, prefira o conjunto completo: etapas, responsáveis, esperas, passagens, retrabalho e métricas de resultado, cada um ligado a uma fonte de dados.

### O desenho do estado futuro segue a restrição medida

Depois que o estado atual é medido, a equipe desenha um estado futuro que ataca o bloco restritivo, o protege com critérios de entrada e limites de trabalho e declara o ganho esperado de tempo de fluxo. Mudanças pequenas e reversíveis testadas no fluxo real vencem redesenhos grandes desenhados em workshops. Cada mudança de estado futuro recebe um responsável e uma data de revisão, o que converte o mapa de análise em gerenciamento. O caso de alta hospitalar melhorou somente quando a qualidade do resumo na etapa da enfermaria foi medida e corrigida, cortando retornos que reabasteciam a fila.

Vincule cada afirmação de estado futuro a um valor medido do estado atual. Benefícios não medidos são esperanças, e respostas de exame raramente recompensam esperanças frente a evidência.


## Como funciona na prática

Construa um mapa de estado atual para a alta hospitalar e depois desenhe e gerencie o estado futuro.

1. Percorra vinte altas recentes de ponta a ponta e cronometre cada etapa e fila a partir dos registros do sistema.
2. Adicione responsáveis, contagens de falhas de passagem e razões de retorno a cada etapa do mapa.
3. Publique o estado atual com o tempo de fluxo dividido em tempo de trabalho e tempo de espera por etapa.
4. Desenhe o estado futuro em torno do maior bloco de espera, com critérios de entrada para essa etapa.
5. Atribua responsabilidade pelo fluxo e uma revisão semanal que acompanhe tempo de fluxo, vazão e retrabalho.
6. Atualize o mapa após cada mudança para que a próxima decisão sobre restrições use medidas novas.

```text
Painel semanal do fluxo de alta hospitalar
- Tempo entre a ordem de alta e a liberação do leito: de 265 para 175 minutos.
- Qualidade na passagem da enfermaria à farmácia (%C&A): de 62% para 91% sem retrabalho.
- Nova fila entre farmácia e transporte: a espera chega a 95 minutos na troca de turno das 16:00.
- Segurança: taxa de reinternação não planejada em 7 dias estável, sem antecipar altas indevidamente.
```

O tempo até a liberação do leito caiu 90 minutos, e a farmácia passou a receber mais pedidos completos. Mesmo assim, o transporte acumula uma fila na troca de turno das 16:00. O responsável pelo fluxo pode testar novos horários de coleta com o fornecedor. Na revisão seguinte, confira a espera nesse horário e a taxa de reinternação em 7 dias para detectar se a pressão por rapidez afetou a segurança.

| Elemento do mapa | O que registrar | Pergunta que ele responde |
|---|---|---|
| Etapas e responsáveis | Sequência mais equipe ou fornecedor responsável | Para onde vai o trabalho, e quem é dono de cada etapa? |
| Tempos e filas | Tempo de trabalho, tempo de espera, tamanho da fila por etapa | Onde o tempo de fluxo realmente se acumula? |
| Passagens e retrabalho | Contagens de falhas e razões de retorno | Onde a qualidade vaza entre etapas? |
| Medidas de resultado | Tempo de fluxo, vazão, qualidade do resultado | O fluxo está melhorando para o consumidor? |

:::predict Antes de conferir: por que o mapeamento do fluxo de valor registra separadamente tempo de trabalho ativo e tempo de espera em fila em cada etapa?
Porque, em muitos fluxos de TI e serviços, a espera em filas de passagem representa a maior parte do tempo total. Misturar trabalho e espera esconde filas e leva a acelerar digitação em vez de remover esperas e retrabalho.
:::

:::exam-lens ITIL Foundation (Version 5), objetivo itil-5.2
- Declare o propósito do mapeamento de fluxos de valor: visibilidade medida do fluxo.
- Declare o propósito do gerenciamento de fluxos de valor: revisão e ajuste sustentados do fluxo.
- Liste os elementos do mapa e associe cada elemento à decisão que ele apoia.
- Prefira remoção medida de restrição a exortações gerais para trabalhar mais rápido.
:::

## Resumo

- O fluxo de alta hospitalar: comece pelo resultado declarado, nomeie o responsável e verifique o registro que prova o resultado.
- **Mapeamento torna o fluxo visível e mensurável**: O mapeamento de fluxos de valor registra as etapas que uma demanda segue, as filas entre etapas, as passagens e o tempo que cada etapa leva ou espera.
- **Gerenciamento mantém o fluxo melhorando após o mapa**: O gerenciamento de fluxos de valor é a disciplina contínua que revisa métricas de fluxo, remove bloqueios e ajusta o fluxo à medida que demanda e capacidade mudam.
- **Elementos de um mapa útil de fluxo de valor**: Um mapa utilizável mostra o evento gatilho, cada etapa em sequência, o responsável por cada etapa, tamanhos de fila ou tempos de espera, tempos de trabalho, passagens e suas taxas de falha e a medida de resultado no final.
- **O desenho do estado futuro segue a restrição medida**: Depois que o estado atual é medido, a equipe desenha um estado futuro que ataca o bloco restritivo, o protege com critérios de entrada e limites de trabalho e declara o ganho esperado de tempo de fluxo.



## Exercício interativo

```oca-walkthrough
{
  "id": "itil-l-5-2-vsm-flow",
  "mode": "flow",
  "platform": "ITIL (Version 5) Value Stream Mapping & Management",
  "title": "Mapear espera, trabalho e handoffs no fluxo de alta hospitalar",
  "caption": "Um mapa útil torna visíveis o trabalho ativo, a espera, os handoffs e os pontos de intervenção ao longo da experiência do paciente.",
  "trademark": "Esquema ilustrativo de gerenciamento de serviços. ITIL é marca registrada da PeopleCert. OpenCert Academy não é afiliada nem endossada pela PeopleCert.",
  "nodes": [
    {
      "id": "trig",
      "role": "Gatilho",
      "label": "Decisão de alta"
    },
    {
      "id": "ward",
      "role": "Etapa 1",
      "label": "Preparar paciente"
    },
    {
      "id": "pharm",
      "role": "Etapa 2",
      "label": "Conferir medicação"
    },
    {
      "id": "trans",
      "role": "Etapa 3",
      "label": "Organizar transporte"
    },
    {
      "id": "bed",
      "role": "Resultado",
      "label": "Leito liberado"
    }
  ],
  "edges": [
    {
      "from": "trig",
      "to": "ward",
      "label": "ordem e prontuário"
    },
    {
      "from": "ward",
      "to": "pharm",
      "label": "lista de alta"
    },
    {
      "from": "pharm",
      "to": "trans",
      "label": "paciente liberado"
    },
    {
      "from": "trans",
      "to": "bed",
      "label": "transporte concluído"
    }
  ],
  "steps": [
    {
      "label": "1. Definir o gatilho e o resultado do fluxo",
      "note": "Mapeie quando a alta começa e qual resultado importa para paciente e hospital.",
      "activeNodes": [
        "trig",
        "ward"
      ],
      "states": {
        "trig": "Alta indicada",
        "ward": "Work 15m / Wait 25m"
      },
      "badge": "Limites do fluxo ficam claros",
      "activeEdge": "trig->ward"
    },
    {
      "label": "2. Observar trabalho ativo e espera",
      "note": "Registre duração de tarefa e fila separadamente em cada etapa.",
      "activeNodes": [
        "ward",
        "pharm"
      ],
      "activeEdge": "ward->pharm",
      "states": {
        "pharm": "Espera e conferência visíveis"
      },
      "badge": "Espera não fica escondida na média"
    },
    {
      "label": "3. Identificar handoffs, devoluções e gargalos",
      "note": "Marque transferências, dados ausentes e trabalho repetido que atrasam o resultado.",
      "activeNodes": [
        "pharm",
        "trans"
      ],
      "activeEdge": "pharm->trans",
      "states": {
        "trans": "Dependência identificada"
      },
      "badge": "Intervenção mira a restrição real"
    },
    {
      "label": "4. Gerenciar o fluxo e medir o resultado",
      "note": "Priorize mudanças e revise o mapa com evidência de tempo, qualidade e experiência.",
      "activeNodes": [
        "trans",
        "bed"
      ],
      "activeEdge": "trans->bed",
      "states": {
        "bed": "Leito liberado e prazo medido"
      },
      "badge": "Mapa e gestão formam um ciclo"
    }
  ]
}
```
