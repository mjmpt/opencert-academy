---
id: aif-l-4.2
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-4.2
lang: pt-br
title: 'Modelos transparentes e explicáveis: ferramentas, compromissos e design centrado no humano'
summary: A diferença entre modelos transparentes e opacos, as ferramentas que documentam e explicam os modelos (SageMaker Model Cards, avaliações
  do Bedrock, Clarify, modelos abertos e licenciamento), o compromisso entre interpretabilidade e desempenho, e o design centrado no humano para
  IA explicável.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-cards.html
  title: Amazon SageMaker Model Cards
  checked: 2026-11-24
  expect:
  - model cards
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain4.html
  title: AIF-C01 exam guide, Domain 4 (AWS)
  checked: 2026-11-24
  expect:
  - sagemaker model cards
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation.html
  title: Evaluate the performance of Amazon Bedrock resources
  checked: 2026-11-24
  expect:
  - evaluation
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/clarify-model-explainability.html
  title: Model explainability (Amazon SageMaker Clarify)
  checked: 2026-11-24
  expect:
  - shap
  - feature attribution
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
Uma financeira de crédito ao consumidor recusa online um pedido de empréstimo. O cliente reclama junto ao regulador de que "um computador disse não e ninguém conseguiu me explicar o motivo". O regulador pede que a financeira mostre como o modelo de crédito chega às decisões, com quais dados foi treinado, como foi testado e o que é informado aos clientes. A equipe de risco de modelos da financeira descobre que a documentação do modelo é uma apresentação de slides de dois anos atrás, e a carta ao cliente diz apenas "sua solicitação não atendeu aos nossos critérios". A chefe de risco de modelos precisa corrigir tanto as evidências quanto a experiência do cliente.
:::

## O que você precisa saber

### Transparente e explicável versus opaco

- Um modelo **transparente** é aquele cujo funcionamento pode ser inspecionado e compreendido: você consegue ver como as entradas levam às saídas. Uma árvore de decisão curta ou um modelo linear com poucas características é transparente: cada peso ou regra pode ser lido.
- Um modelo **explicável** é aquele para o qual você consegue dar um motivo útil para uma saída específica, mesmo que o modelo em si seja complexo. Ferramentas de explicação estimam quais entradas mais pesaram em uma decisão.
- Um modelo **opaco** (caixa-preta), como uma rede neural profunda ou um grande modelo de fundação, tem milhões ou bilhões de parâmetros. Ninguém consegue ler o raciocínio dele diretamente.

A transparência também abrange o **processo**: quais dados foram usados, quem construiu o modelo, como ele foi testado, quais são os seus limites e quem o aprovou.

### Por que isso importa

- **Regulação**: decisões de crédito, seguros, contratações e saúde costumam exigir um motivo que a pessoa consiga entender.
- **Confiança**: clientes e funcionários aceitam decisões que conseguem compreender.
- **Depuração**: as explicações revelam quando um modelo depende de uma característica errada ou injusta.
- **Responsabilização**: modelos documentados têm donos e aprovações.

### Ferramentas de transparência e explicabilidade

| Ferramenta | O que oferece |
|---|---|
| Amazon SageMaker Model Cards | Um único lugar para documentar um modelo: uso pretendido, classificação de risco, detalhes de treinamento, resultados de avaliação, donos, aprovações |
| Amazon SageMaker Clarify | Atribuição de importância das características baseada em SHAP (valores de Shapley), para modelos inteiros e previsões individuais, além de gráficos de dependência parcial (não mais aberto a novos clientes) |
| Avaliações do Amazon Bedrock | Resultados de avaliação documentados e repetíveis para FMs e bases de conhecimento |
| Modelos de código aberto | Pesos e arquitetura publicados que você pode inspecionar e testar |
| Dados abertos e documentação | Informações publicadas sobre as fontes de dados de treinamento |
| Licenciamento | Termos claros sobre como um modelo e suas saídas podem ser usados |

O **SHAP** se baseia no valor de Shapley, da teoria dos jogos cooperativos. Ele atribui a cada característica um valor de importância para uma previsão específica, por exemplo "a razão dívida/renda puxou esta pontuação para baixo com mais força".

### Os compromissos

- **Interpretabilidade versus desempenho**: modelos simples e transparentes são mais fáceis de explicar, mas podem ser menos precisos em dados complexos. Modelos complexos podem pontuar melhor, mas são mais difíceis de explicar. Meça os dois: se um modelo transparente fica dentro de uma margem aceitável do complexo, o transparente pode ser a melhor escolha para uma decisão regulada.
- **Segurança versus transparência**: publicar todos os detalhes das salvaguardas ou dos dados de treinamento de um modelo pode ajudar atacantes a contorná-las ou expor dados privados. Parte da transparência é dada aos auditores, e não ao público.
- **Explicações são aproximações**: as atribuições de características descrevem o comportamento do modelo; não são prova de causalidade.

### Design centrado no humano para IA explicável

- **Transparência da decisão de IA**: diga às pessoas quando a IA participou e o que ela decidiu, em linguagem simples, com os principais motivos.
- **Explicações acionáveis**: diga o que mudaria o resultado ("um saldo menor no cartão de crédito melhoraria seu resultado"), e não uma lista de detalhes internos do modelo.
- **Mecanismos de feedback do usuário**: permita que o usuário questione, corrija ou recorra de uma decisão, e encaminhe esse feedback a um humano e de volta à melhoria do modelo.
- **Nível de detalhe adequado a cada público**: os clientes precisam de motivos simples; os auditores precisam da documentação completa e dos resultados dos testes.
- **Supervisão humana**: uma pessoa pode revisar e anular decisões de alto impacto.

## Como funciona na prática

A equipe de risco de modelos refaz as evidências e a carta ao cliente.

```text
Modelo de crédito: pacote de transparência (solicitação do regulador REG-88)

SageMaker Model Card: credit-score-v7
  Uso pretendido     Empréstimos pessoais sem garantia de até 25.000; não para financiamento imobiliário
  Classificação de risco  Alto
  Dados de treinamento    Solicitações de 2019-2025, 1,2 M de linhas; fontes e exclusões listadas
  Características    24 (sem atributos protegidos; análise de proxies anexada)
  Algoritmo          Árvores com gradient boosting
  Avaliação          AUC 0,81 no conjunto de validação de 2025; resultados por subgrupo de idade e gênero
  Explicabilidade    Atribuições SHAP calculadas por decisão e armazenadas por 7 anos
  Dono / aprovador   Modelagem de risco de crédito / Comitê de risco de modelos, 14/03/2026
  Limitações         Arquivos de crédito finos são pontuados com menos confiabilidade; esses casos vão para revisão manual

Comparação arquivada
  Regressão logística (transparente): AUC 0,78
  Boosted trees + SHAP (escolhido):   AUC 0,81
  Justificativa: ganho considerado relevante; explicabilidade atendida pelo SHAP por decisão
```

### A nova carta ao cliente

```text
Não foi possível aprovar sua solicitação de empréstimo em 12 de novembro.
Os principais motivos foram:
  1. Os saldos atuais do seu cartão de crédito são altos em relação à sua renda.
  2. Você teve dois pagamentos em atraso nos últimos 12 meses.
O que pode ajudar: reduzir os saldos do cartão ou ter um histórico maior de pagamentos em dia.
Você pode pedir que um membro da nossa equipe revise esta decisão: responda a esta carta
ou ligue para nós. Uma pessoa, e não o computador, vai analisar o seu caso.
```

Os motivos vêm das principais atribuições SHAP daquela solicitação, traduzidas para linguagem simples. A via de recurso é um mecanismo de feedback do usuário: cada recurso é registrado, revisado por uma pessoa, e os resultados alimentam a revisão trimestral do modelo.

### O que o regulador recebe

O model card, os resultados da avaliação e por subgrupo, uma amostra de decisões com suas atribuições, o modelo da carta e as estatísticas de recursos. Cada peça responde a uma das perguntas do regulador.

### Revisão guiada de uma solicitação de explicação

Um pacote de explicação deve responder a perguntas diferentes para leitores diferentes. Um cliente precisa de um motivo conciso e correto, além de uma forma de contestar uma decisão de grande impacto. Uma pessoa revisora de riscos de modelos precisa da versão, do uso pretendido, da população avaliada, dos resultados por subgrupo, do método de atribuição de importância às características, das limitações e do registro de aprovação. Uma pessoa engenheira precisa de detalhes suficientes para reproduzir uma previsão específica e investigar uma característica que se comportou de forma inesperada. Repetir os mesmos detalhes brutos do modelo em toda resposta não constitui transparência útil. A equipe deve decidir quais evidências são públicas, quais podem ser fornecidas à pessoa afetada e quais devem ficar em um registro de auditoria com acesso controlado.

Para uma previsão individual, as atribuições de importância das características podem mostrar quais entradas contribuíram para a saída do modelo. Elas descrevem o comportamento do modelo nessa previsão, não uma explicação causal das circunstâncias da pessoa. Uma atribuição alta para uma característica não comprova que alterá-la produziria o resultado previsto. A explicação também depende da referência inicial, da representação das características e da versão do modelo usada pela ferramenta. Mantenha juntas a previsão original e a atribuição, registre a versão e o contexto de avaliação e peça a uma pessoa revisora que compare a explicação com a regra de negócio e os dados de origem. Se a explicação parecer depender de um indicador indireto inválido, registre isso como uma constatação da revisão do modelo, em vez de reescrever a carta ao cliente para transmitir mais confiança.

A documentação torna essas verificações repetíveis. Um Model Card pode registrar o uso pretendido, as fontes dos dados de treinamento, as limitações conhecidas, os resultados dos testes, a classificação de risco, a pessoa responsável e as aprovações. Ele deve ser atualizado quando o modelo, os dados ou o uso mudarem. As avaliações do Bedrock podem fornecer resultados documentados e repetíveis para um modelo de base ou uma base de conhecimento, mas esses resultados não substituem a avaliação da decisão da aplicação e de seus efeitos sobre usuários. Para um modelo treinado ou hospedado em outro lugar, registre a arquitetura, a licença e a documentação dos dados disponíveis, e declare o que continua desconhecido. Não sugira que os pesos publicados revelem todos os dados de treinamento ou o raciocínio interno.

A aparente vantagem de desempenho de um modelo complexo deve ser ponderada em relação ao custo de explicá-lo e governá-lo. Compare os candidatos com os mesmos dados reservados e o mesmo objetivo de decisão. Pergunte se a diferença é relevante para os usuários, se o desempenho por subgrupo é aceitável e se um modelo mais simples atende à qualidade exigida. Em contextos regulados, a revisão humana e o recurso fazem parte do projeto, não são providências posteriores para lidar com erros. Registre quem pode substituir um resultado, como uma contestação é tratada e se o retorno altera avaliações futuras. Uma pessoa revisora deve conseguir rastrear uma decisão sem expor informações privadas sem relação com o caso nem publicar detalhes que enfraqueçam as proteções.

Um pacote de revisão útil também distingue evidências do modelo de evidências do fluxo de trabalho. Uma pontuação estável em um teste de referência mostra o desempenho do modelo em um conjunto de teste declarado. Ela não mostra que as entradas em produção seguem a mesma distribuição, que a aplicação usa a saída corretamente ou que o usuário recebe um aviso compreensível. Mantenha a divisão dos dados, a definição da métrica, a data de avaliação e a versão do modelo junto a cada resultado. Se a população em produção ou a política de decisão mudar, compare a mudança com as premissas originais e programe uma nova avaliação. Evite comparar a pontuação de um candidato obtida em um conjunto de dados com a pontuação de um modelo anterior obtida em outro e chamar a diferença de melhoria do modelo.

As explicações também precisam de uma verificação de qualidade própria. Examine uma amostra de atribuições com especialistas da área e cenários de usuários afetados. Procure motivos instáveis em entradas quase idênticas, características importantes ausentes ou motivos que não possam ser convertidos em uma explicação verdadeira e útil. Uma pessoa revisora deve poder discordar e registrar o motivo. Se a ferramenta de explicação for aproximada, informe essa limitação quando pertinente e não apresente uma classificação de características como afirmação causal. Esses controles permitem que a equipe forneça motivos relevantes sem confundir uma estimativa, uma decisão de política e um fato sobre o cliente.

:::predict O Model Card de um modelo de crédito limita o uso pretendido a empréstimos pessoais sem garantia. Uma equipe de negócios propõe usar a mesma pontuação para definir tarifas de seguro, pois o AUC publicado é alto e há explicações para cada decisão. O que a pessoa responsável pelos riscos do modelo deve exigir antes de qualquer reutilização?
Não considere o desempenho e as explicações da tarefa de empréstimo como aprovação para outro uso. Defina o uso proposto no seguro e a população afetada, examine os requisitos legais e de política e avalie o modelo com dados representativos de seguros, incluindo resultados por subgrupo e consequências dos erros. Documente os novos limites, o processo de explicação e recurso e a supervisão humana exigida no Model Card e no registro de aprovação. Não use a pontuação na precificação de seguros até que o novo uso seja aprovado em sua própria revisão.
:::

```oca-lab
{
  "id": "aif-c01-model-explanation-review",
  "type": "branch",
  "title": "Apresente um motivo útil e preserve as evidências da revisão",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Um cliente contesta a recusa de um empréstimo. O registro atual contém uma atribuição SHAP por decisão, mas a versão preliminar da carta lista nomes brutos de características e não oferece uma forma de recurso. O que a equipe deve preparar?",
      "choices": [
        {
          "label": "Envie a lista de características sem alterações, pois a atribuição é o raciocínio causal exato do modelo.",
          "verdict": "avoid",
          "outcome": "O cliente recebe jargão e uma alegação causal que o método de explicação não comprova.",
          "explain": "A atribuição de características descreve o comportamento do modelo e é uma aproximação, não uma prova de que mudar uma característica causaria um resultado diferente. Converta os motivos sustentados pelas evidências em linguagem simples e preserve uma forma de solicitar revisão."
        },
        {
          "label": "Converta os motivos sustentados pelas evidências em linguagem simples, informe as principais limitações e ofereça um caminho para recurso com revisão humana.",
          "verdict": "best",
          "outcome": "O cliente recebe uma explicação prática e uma forma de contestar a decisão.",
          "explain": "Explicações centradas nas pessoas devem ser compreensíveis e práticas. Mantenha a atribuição por decisão e a versão do modelo no registro controlado para revisores, em vez de apresentar jargão sem explicação ao cliente.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Uma autoridade reguladora pergunta como a decisão foi testada e quem aprovou a versão do modelo. Quais evidências a equipe de riscos deve fornecer?",
      "choices": [
        {
          "label": "Publique todos os parâmetros do modelo e o corpus completo de treinamento interno para todos os clientes.",
          "verdict": "avoid",
          "outcome": "A divulgação pode expor dados privados ou detalhes sensíveis de implementação sem responder às perguntas específicas da autoridade reguladora.",
          "explain": "A transparência deve corresponder ao público. Auditores podem precisar de evidências detalhadas com acesso controlado. Clientes precisam de motivos claros e de uma forma de contestar, não de acesso irrestrito a dados internos."
        },
        {
          "label": "Forneça o Model Card atual, os resultados da avaliação e por subgrupo, a pessoa responsável e o registro de aprovação, além de uma decisão amostrada com sua atribuição.",
          "verdict": "best",
          "outcome": "A pessoa revisora consegue relacionar o uso pretendido e as limitações às evidências de teste versionadas e à responsabilização.",
          "explain": "Um Model Card documenta uso pretendido, risco, dados, avaliações, responsáveis e aprovações. Combine-o com evidências por decisão e mantenha detalhes sensíveis sob controle de acesso."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Presumir que explicável significa transparente.** Um modelo complexo pode ser explicado decisão por decisão sem ser transparente no conjunto.
- **Escolher o modelo mais preciso sem pesar a explicabilidade.** Em decisões reguladas, um pequeno ganho de acurácia pode não justificar um modelo opaco.
- **Explicações cheias de jargão.** Os clientes precisam de motivos simples e acionáveis.
- **Não ter um caminho de feedback.** Os usuários precisam poder questionar e recorrer das decisões.
- **Documentação que nunca é atualizada.** Mantenha os model cards atuais a cada versão.
:::

:::exam-lens Foco do exame
- Diferencie modelos transparentes, explicáveis e opacos.
- Identifique as ferramentas: SageMaker Model Cards, avaliações do Bedrock, Clarify, modelos de código aberto, documentação de dados e licenciamento.
- Explique os compromissos entre interpretabilidade e desempenho, e entre segurança e transparência.
- Descreva os princípios de design centrado no humano: transparência da decisão e mecanismos de feedback do usuário.
:::

## Resumo

- Modelos transparentes podem ser lidos diretamente; modelos explicáveis conseguem dar motivos para cada saída.
- Os Model Cards documentam finalidade, dados, avaliação, donos e limites em um só lugar.
- As atribuições de características SHAP explicam quais entradas levaram a uma previsão.
- Pese interpretabilidade contra desempenho, e transparência contra segurança.
- Informe as pessoas quando a IA decide, dê motivos simples e ofereça um caminho para recorrer.
