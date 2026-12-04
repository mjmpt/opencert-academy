---
id: aif-l-4.2
exam: aif-c01
lang: pt-br
title: "Modelos transparentes e explicáveis: ferramentas, compromissos e design centrado no humano"
summary: "A diferença entre modelos transparentes e opacos, as ferramentas que documentam e explicam os modelos (SageMaker Model Cards, avaliações do Bedrock, Clarify, modelos abertos e licenciamento), o compromisso entre interpretabilidade e desempenho, e o design centrado no humano para IA explicável."
---

## Cenário

Uma financeira de crédito ao consumidor recusa online um pedido de empréstimo. O cliente reclama junto ao regulador de que "um computador disse não e ninguém conseguiu me explicar o motivo". O regulador pede que a financeira mostre como o modelo de crédito chega às decisões, com quais dados foi treinado, como foi testado e o que é informado aos clientes. A equipe de risco de modelos da financeira descobre que a documentação do modelo é uma apresentação de slides de dois anos atrás, e a carta ao cliente diz apenas "sua solicitação não atendeu aos nossos critérios". A chefe de risco de modelos precisa corrigir tanto as evidências quanto a experiência do cliente.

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

## Armadilhas comuns

- **Presumir que explicável significa transparente.** Um modelo complexo pode ser explicado decisão por decisão sem ser transparente no conjunto.
- **Escolher o modelo mais preciso sem pesar a explicabilidade.** Em decisões reguladas, um pequeno ganho de acurácia pode não justificar um modelo opaco.
- **Explicações cheias de jargão.** Os clientes precisam de motivos simples e acionáveis.
- **Não ter um caminho de feedback.** Os usuários precisam poder questionar e recorrer das decisões.
- **Documentação que nunca é atualizada.** Mantenha os model cards atuais a cada versão.

## Foco do exame

- Diferencie modelos transparentes, explicáveis e opacos.
- Identifique as ferramentas: SageMaker Model Cards, avaliações do Bedrock, Clarify, modelos de código aberto, documentação de dados e licenciamento.
- Explique os compromissos entre interpretabilidade e desempenho, e entre segurança e transparência.
- Descreva os princípios de design centrado no humano: transparência da decisão e mecanismos de feedback do usuário.

## Resumo

- Modelos transparentes podem ser lidos diretamente; modelos explicáveis conseguem dar motivos para cada saída.
- Os Model Cards documentam finalidade, dados, avaliação, donos e limites em um só lugar.
- As atribuições de características SHAP explicam quais entradas levaram a uma previsão.
- Pese interpretabilidade contra desempenho, e transparência contra segurança.
- Informe as pessoas quando a IA decide, dê motivos simples e ofereça um caminho para recorrer.
