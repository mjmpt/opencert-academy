---
id: itil-l-3.1
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.1]
lang: pt-br
title: "O ciclo de vida de produto e serviço"
summary: "Explique o ciclo de vida, seus estágios e seu uso iterativo em decisões de gerenciamento."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisão do ciclo de vida da plataforma de transporte
Uma autoridade de transporte opera um serviço de informação ao passageiro que começou como um piloto em uma única cidade. Cinco anos depois, horários, alertas, links de bilhetagem e orientações de acessibilidade chegam de fornecedores diferentes, e nenhuma equipe consegue dizer qual estágio da vida do serviço vem a seguir. Uma grande mudança de horários força lançamentos semanais, mas incidentes graves ainda esperam um ciclo trimestral de planejamento. O responsável pelo serviço precisa mostrar o ciclo de vida completo, explicar onde a iteração acontece dentro dele e parar de tratar cada lançamento como reinício ou como crise.
:::

## O que você precisa saber

### Estágios do ciclo de vida seguem o valor, não as datas do projeto

O ciclo de vida de produto e serviço descreve o período desde descobrir uma necessidade, passando por projetar, construir ou adquirir, fazer a transição, operar, entregar e dar suporte, até melhoria e encerramento. Os estágios se sobrepõem na prática porque o retorno da operação pode provocar redesenho enquanto o serviço ainda funciona. Decisões de aquisição, pessoal e governança diferem por estágio, então interpretar mal o estágio leva a aprovações erradas e medidas erradas. Um serviço estável precisa de medidas operacionais, enquanto uma oferta nova precisa de evidência de descoberta e desenho.

Localize o cenário no ciclo de vida antes de julgar a urgência. Um pedido para encerrar um canal de alerta duplicado pertence a um tipo de decisão diferente de um pedido para descobrir demanda por um canal novo.

### A iteração acontece dentro do ciclo de vida

Iteração significa repetir o trabalho de estágios em ciclos curtos usando retorno, em vez de concluir cada estágio uma vez em uma longa sequência. A descoberta pode ser revista depois que os dados operacionais chegam. O desenho pode ser ajustado após lições da transição. O trabalho de construção pode avançar em incrementos que os clientes testam cedo. A iteração não remove estágios; ela os agenda repetidamente em uma escala adequada ao risco e à velocidade do retorno. Lançamentos semanais de horários precisam de ciclos internos rápidos dentro de um quadro operacional estável.

Escolha iteração quando o retorno é frequente e a reversibilidade é alta. Escolha garantia mais completa quando risco, regulação ou custo de reversão são altos. As opções do exame testam esse julgamento de adequação.

### A responsabilidade pelo ciclo de vida sobrevive ao fim dos projetos

Projetos terminam; produtos e serviços persistem. O ciclo de vida precisa de um responsável que carregue a responsabilidade entre fronteiras de projeto: qualidade do resultado, experiência do consumidor, desempenho do fornecedor e momento do encerramento. Sem essa continuidade, cada projeto otimiza sua própria entrega e ninguém é dono do serviço que envelhece, das gambiarras que se acumulam ou da decisão de encerrar. O pensamento de ciclo de vida atribui a visão longa a um papel nomeado mesmo quando a entrega é organizada como projetos temporários.

Pergunte quem é dono da oferta depois que o projeto encerra. Responsabilidade órfã é a lacuna que o conceito de ciclo de vida existe para prevenir.

### O ciclo de vida evita responsabilidade órfã

Serviços órfãos aparecem quando equipes de construção se dissolvem no lançamento e operadores herdam escolhas não documentadas. O gerenciamento de ciclo de vida mantém responsabilidade, medidas e critérios de encerramento ligados à oferta entre os estágios. A melhoria contínua alimenta cada estágio, enquanto a governança observa transições de estágio onde custo e risco aumentam. A sustentabilidade também pertence aqui: encerrar canais duplicados reduz custo de fornecedor e confusão do usuário ao mesmo tempo.

Pergunte qual estágio é dono da decisão atual e qual registro prova que a oferta pertence ali. Evidência de estágio ausente geralmente significa que responsabilidade, e não esforço, é a lacuna real.


## Como funciona na prática

Mapeie o serviço de informação ao passageiro em seu ciclo de vida e defina regras de iteração para a mudança semanal de horários.

1. Coloque cada capacidade atual em descobrir, projetar, adquirir ou construir, transicionar, operar, entregar e dar suporte ou encerrar.
2. Marque capacidades com responsáveis ausentes ou medidas ausentes como riscos de ciclo de vida no registro.
3. Defina o ciclo semanal de iteração: verificação de dados de horários, lançamento pequeno, aviso ao usuário, monitoramento de incidente.
4. Defina o ciclo mais lento para mudanças de acessibilidade e de aquisição que precisam de garantia mais completa.
5. Defina critérios de encerramento para canais de alerta duplicados, com períodos de aviso ao consumidor.
6. Publique o mapa de ciclo de vida no registro do serviço e revise-o em cada reunião trimestral de planejamento.

```text
Governança do ciclo de vida da plataforma de transporte
- Responsável pelo serviço de informação aos passageiros: responde pelo resultado entre fornecedores.
- Ciclo semanal: horários -> validação automática do esquema e da reversão -> transição -> produção.
- Mudanças maiores: alterações de acessibilidade ou contrato voltam à descoberta e ao desenho antes da avaliação completa.
- Retorno quinzenal: levar temas do suporte e registros de alertas perdidos ao backlog de desenho.
- Retirada: avisar os usuários e desativar o envio duplicado de SMS legado no 3º trimestre.
```

Uma atualização de horários pode seguir o ciclo semanal quando o arquivo passa na validação e a equipe consegue voltar à versão anterior. Já a troca de fornecedor altera responsabilidades e exige nova avaliação. Registre quem avisou os passageiros antes de retirar o SMS antigo e verifique se os alertas continuam chegando pelo canal escolhido.

| Estágio do ciclo de vida | Decisão típica | Evidência necessária |
|---|---|---|
| Descobrir e projetar | Forma do problema e da solução | Evidência de demanda e viabilidade |
| Adquirir e construir | Fazer, comprar ou estabelecer parceria | Testes de custo, risco e adequação |
| Transição | Publicação em uso real | Prontidão e plano de reversão |
| Operar e dar suporte | Executar e melhorar | Medidas de resultado e experiência |



## Percurso visual do ciclo de vida

```oca-walkthrough
{
  "id": "itil-l-3-1-lifecycle-flow",
  "mode": "flow",
  "platform": "ITIL (Version 5) Product and Service Lifecycle",
  "title": "Estágios iterativos no ciclo de vida de produto e serviço",
  "caption": "Os estágios se sobrepõem e se repetem conforme retorno operacional e risco, em vez de ocorrerem uma única vez numa linha rígida.",
  "trademark": "Esquema ilustrativo de gerenciamento de serviços. ITIL é marca registrada da PeopleCert. OpenCert Academy não é afiliada nem endossada pela PeopleCert.",
  "nodes": [
    {
      "id": "disc",
      "role": "Etapa 1",
      "label": "Descobrir e desenhar"
    },
    {
      "id": "build",
      "role": "Etapa 2",
      "label": "Adquirir e construir"
    },
    {
      "id": "trans",
      "role": "Etapa 3",
      "label": "Fazer a transição"
    },
    {
      "id": "ops",
      "role": "Etapa 4",
      "label": "Operar, entregar e apoiar"
    },
    {
      "id": "ret",
      "role": "Etapa 5",
      "label": "Melhorar ou encerrar"
    }
  ],
  "edges": [
    {
      "from": "disc",
      "to": "build",
      "label": "escopo validado"
    },
    {
      "from": "build",
      "to": "trans",
      "label": "versão operável"
    },
    {
      "from": "trans",
      "to": "ops",
      "label": "prontidão aprovada"
    },
    {
      "from": "ops",
      "to": "ret",
      "label": "evidência em uso"
    }
  ],
  "steps": [
    {
      "label": "Descobrir demanda real e definir restrições",
      "note": "Use retorno de passageiros, acessibilidade e obrigações legais para definir o resultado e o escopo.",
      "activeNodes": [
        "disc"
      ],
      "states": {
        "disc": "Demand & design set"
      },
      "badge": "Decisão baseada em necessidade validada"
    },
    {
      "label": "Adquirir ou construir incrementos operáveis",
      "note": "Inclua monitoramento, suporte e capacidade de mudança junto com as funções.",
      "activeNodes": [
        "disc",
        "build"
      ],
      "activeEdge": "disc->build",
      "states": {
        "build": "Increment built"
      },
      "badge": "A construção considera operação futura"
    },
    {
      "label": "Fazer transição segura para o uso real",
      "note": "Verifique dados, treinamento, suporte e recuperação antes da implantação.",
      "activeNodes": [
        "build",
        "trans",
        "ops"
      ],
      "activeEdge": "trans->ops",
      "states": {
        "trans": "Gate passed",
        "ops": "Live service"
      },
      "badge": "Prontidão reduz risco de lançamento"
    },
    {
      "label": "Usar retorno ao vivo para iterar ou encerrar canais duplicados",
      "note": "Compare resultado, custo e risco. Ajuste ciclos curtos quando forem adequados ou encerre ofertas sem valor.",
      "activeNodes": [
        "ops",
        "ret"
      ],
      "activeEdge": "ops->ret",
      "states": {
        "ret": "Iterate or retire"
      },
      "badge": "Evidência operacional orienta o próximo ciclo"
    }
  ]
}
```

:::predict Antes de conferir: um gerente obriga cada atualização semanal dos horários de ônibus a passar pelo mesmo conselho de oito semanas usado para substituir um fornecedor de bilhetagem multimilionário. Qual princípio do ciclo de vida está sendo violado?
**A cadência deve se ajustar ao risco e ao retorno.** Iterar em ciclos curtos é adequado para mudanças reversíveis e frequentes. Mudanças de maior risco precisam de garantia proporcional.
:::

:::warning Armadilhas comuns
- **Tratar o ciclo de vida como uma esteira de mão única.** O retorno legitimamente devolve trabalho para estágios anteriores.
- **Iterar tudo na mesma velocidade.** Mudanças de alto risco precisam de garantia mais completa do que correções de dados de horários.
- **Dissolver a responsabilidade no lançamento.** Operadores herdam custo e risco que construtores devem ajudar a prevenir.
- **Ignorar o encerramento.** Canais duplicados consomem dinheiro e confundem usuários até que alguém os encerre.
- **Confundir datas de projeto com estágios.** Um marco de calendário não prova prontidão de ciclo de vida.
:::

:::exam-lens ITIL Foundation (Version 5), objetivo itil-3.1
- Localize o estágio da oferta antes de julgar qual decisão ou medida se encaixa.
- Adeque a velocidade de iteração à frequência do retorno e ao custo de reversão.
- Mantenha responsabilidade e critérios de encerramento ligados em todos os estágios.
- Rejeite descrições de ciclo de vida de passagem única nas opções do cenário.
:::

## Resumo

- O mapa de ciclo de vida da informação ao passageiro: comece pelo resultado declarado, nomeie o responsável e verifique o registro que prova o resultado.
- **Estágios do ciclo de vida seguem o valor, não as datas do projeto**: O ciclo de vida de produto e serviço descreve o período desde descobrir uma necessidade, passando por projetar, construir ou adquirir, fazer a transição, operar, entregar e dar suporte, até melhoria e encerramento.
- **A iteração acontece dentro do ciclo de vida**: Iteração significa repetir o trabalho de estágios em ciclos curtos usando retorno, em vez de concluir cada estágio uma vez em uma longa sequência.
- **A responsabilidade pelo ciclo de vida sobrevive ao fim dos projetos**: Projetos terminam; produtos e serviços persistem.
- **O ciclo de vida evita responsabilidade órfã**: Serviços órfãos aparecem quando equipes de construção se dissolvem no lançamento e operadores herdam escolhas não documentadas.
