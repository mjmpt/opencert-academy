---
id: dbx-l-3.1
exam: dbx-genai
lang: pt-br
title: "Selecionar LangChain e ferramentas similares para uma aplicação de IA generativa"
summary: "['A seleção de framework começa de um inventário de componentes, e não de familiaridade.', 'Integração com a plataforma e suporte a tracing são critérios de seleção no Databricks.', 'Fluxos fixos precisam de cadeias, enquanto escolha dinâmica de ferramentas precisa de um runtime de agente.', 'Propriedade de dependências e teste de atualizações pertencem à decisão.', 'Chamadas escritas à mão continuam certas para superfícies de chamada muito pequenas.']"
---
## Cenário

Uma equipe deve montar uma aplicação RAG no Databricks e debate frameworks. Um desenvolvedor quer chamadas escritas à mão em tudo, outro quer uma framework completa de agentes para um fluxo simples de prompt e recuperação, e um terceiro cita o LangChain porque protótipos anteriores o usaram. O responsável pede uma seleção baseada nos componentes de que a aplicação realmente precisa, no suporte a tracing disponível e no custo da dependência do framework, e não na familiaridade.

## O que você precisa saber

### Selecione o framework pela lista de componentes

Um framework ganha seu lugar fornecendo componentes de que o desenho já precisa: modelos de prompt, wrappers de modelo, recuperadores, ferramentas, parsers e runtimes de cadeia ou agente. Se a aplicação é uma única chamada de prompt, o maquinário do framework adiciona dependência sem adicionar capacidade. Se a aplicação precisa de ferramentas de recuperação, parsers estruturados e agentes que chamam ferramentas, um framework que padroniza esses contratos economiza cola escrita à mão repetida. A pergunta de seleção é, portanto, uma pergunta de inventário. Liste primeiro os componentes exigidos e depois pergunte qual ferramenta, LangChain ou um framework similar como bibliotecas estilo LangGraph ou LlamaIndex, os fornece com encaixe menos incômodo. Opções de exame que escolhem por popularidade ou familiaridade de currículo falham nesse teste de inventário de propósito.

### A integração com o Databricks é critério de seleção

No Databricks, a escolha de framework interage com serviços da plataforma. Wrappers de modelo de chat que falam com endpoints Model Serving ou Foundation Model, componentes recuperadores que consultam índices vetoriais e integrações de tracing automático reduzem código personalizado quando existem e funcionam juntos. O tracing do MLflow apoia o LangChain por integrações estilo autologging, então uma cadeia construída nativamente em LangChain pode produzir spans sem instrumentação manual em cada chamada. Esse benefício de observabilidade pertence à tabela de seleção ao lado do encaixe de componentes. Um framework que se encaixa na lista de componentes, mas não consegue traçar com limpeza na plataforma, custará mais em depuração do que economiza em código de cola, e enunciados que mencionam endpoints do Databricks convidam exatamente a essa comparação.

### Cadeias e agentes são compromissos diferentes de runtime

Alguns frameworks oferecem cadeias lineares, em que etapas executam em ordem fixa, e runtimes de agente, em que um modelo escolhe ferramentas dinamicamente. A escolha segue o formato de raciocínio do domínio um. Um fluxo fixo recuperar, depois prompt, depois resposta é uma cadeia e não precisa de ciclo de agente. Uma tarefa em que o modelo deve decidir qual ferramenta chamar em seguida, inspecionar o resultado e continuar é um runtime de agente. Pagar o custo de complexidade e imprevisibilidade de um agente para um fluxo fixo é erro de desenho, assim como codificar à mão lógica de desvios que um runtime de agente já estrutura. Nomeie o formato de runtime a partir do requisito antes de nomear o framework, e a lista curta costuma colapsar para um candidato honesto.

### O custo de dependência faz parte da decisão

Versões de frameworks se movem, e integrações fixadas como pacotes LangChain do Databricks devem acompanhar mudanças da plataforma. A seleção deve declarar quem é dono de atualizações, como pins de exemplo são testados e qual é o caminho de saída se o framework for descartado. Chamadas escritas à mão para endpoints da plataforma têm o perfil oposto: mais cola inicial, menos peças móveis. Nenhum perfil está universalmente certo. Volume e experiência da equipe decidem. Uma ferramenta interna pequena com duas chamadas raramente justifica uma dependência de framework, enquanto um produto de agente crescente com muitas ferramentas normalmente justifica. Enunciados de exame plantam fatos de tamanho de equipe, contagem de chamadas e propriedade de atualizações para forçar essa troca à tona.

## Como funciona na prática

O exemplo pontua três estilos de montagem contra a mesma lista de componentes. A tabela de pontuação é um artefato de desenho em miniatura e pode ser reusada em qualquer debate de frameworks.

```python
REQUIREMENTS = {
    'prompt template': True,
    'databricks model endpoint': True,
    'vector retriever': True,
    'automatic tracing': True,
    'dynamic tool choice': False,
}

def fits(requirements, capabilities):
    return all(capabilities.get(name, False) for name, wanted in requirements.items() if wanted)
```

Execute o inventário antes de nomear produtos. A coluna de necessidades mostra um fluxo fixo de recuperação com tracing, que aponta para componentes de cadeia de um framework com integrações Databricks e MLflow, e para longe de um runtime de agente cuja escolha dinâmica de ferramentas ninguém exigiu. Se um requisito posterior adicionar seleção genuína de ferramentas, a coluna de capacidades muda e a seleção é revisitada com evidência. Esse hábito de revisão importa para manutenção e é o padrão de resposta que o exame busca: inventário de componentes primeiro, integração com a plataforma depois, formato de runtime em terceiro, propriedade de dependência sempre declarada. Popularidade nunca aparece na função, porque popularidade não é requisito. Trate cada mudança de prompt durante o desenvolvimento como um experimento com uma variável de cada vez. Mude a instrução, ou o contexto recuperado, ou o modelo, e depois reexecute o mesmo pequeno conjunto rotulado. Mudar três coisas ao mesmo tempo produz uma pontuação e nenhuma explicação, e a explicação é a parte de que você precisa quando a pontuação cai em produção. Um registro curto de execução que nomeia a única variável mudada ao lado do desfecho é disciplina suficiente para a maioria das equipes. A busca por casos-limite deve ser agendada, e não deixada à inspiração. Mantenha uma lista de entradas incômodas conhecidas por quebrar sistemas de linguagem, como instruções embutidas em evidência, campos ausentes, fontes conflitantes, entradas muito longas e pedidos em cada idioma suportado. Execute essa lista após cada mudança material em prompts, modelos, recuperação ou guardrails, mesmo quando métricas principais melhoram. Métricas principais fazem média sobre o tráfego que você já trata bem. Listas de borda sondam o tráfego que você trata mal. Cenários de exame são construídos de listas de borda em forma de prosa, razão pela qual candidatos que praticam com entradas incômodas reconhecem o defeito plantado em um enunciado antes de ler as opções. Um pico de seleção resolve debates de frameworks mais rápido do que trocas de opiniões. Construa a fatia mais fina de ponta a ponta, um prompt por um endpoint até uma resposta analisada, em cada abordagem candidata séria, e compare tamanho de diferença, qualidade de tracing e risco de atualização nessa fatia. O pico é descartável por desenho, então seu custo é delimitado e sua evidência é concreta. Equipes que pulam picos escolhem frameworks por familiaridade com tutoriais e descobrem fricção de integração durante a construção real. Enunciados de exame que descrevem um framework que parecia simples em exemplos, mas brigou com o endpoint da plataforma, descrevem realmente um pico ausente. Prototipe primeiro a costura de integração, porque costuras são onde escolhas de frameworks sucedem ou falham.

### Comparação

| Pergunta de seleção | Evidência no cenário | Consequência de desenho |
| --- | --- | --- |
| Quais componentes são exigidos | Modelos, endpoint, recuperador, tracing | O framework deve fornecer contratos padrão |
| Qual formato de runtime serve | Fluxo fixo ou escolha dinâmica de ferramentas | Decisão cadeia versus runtime de agente |
| Que integração com a plataforma existe | Suporte a endpoint Databricks e tracing MLflow | Menos código de cola e spans observáveis |
| Quem é dono da dependência | Dono de atualização e teste de pins | Política sustentável de versões ou chamadas escritas à mão |

Um framework é selecionado contra um inventário. Familiaridade e popularidade não são itens de inventário.

## Armadilhas comuns

- Escolher um framework pela familiaridade do desenvolvedor antes de listar componentes exigidos.
- Comprar um runtime de agente para um pipeline fixo que nunca precisa de escolha dinâmica de ferramentas.
- Ignorar encaixe de tracing e integração de endpoint na plataforma Databricks.
- Escrever à mão cada chamada para um agente grande baseado em ferramentas que precisa de contratos padrão.
- Pular propriedade de atualizações para versões fixadas de framework e pacotes.

## Foco do exame

- Faça inventário de componentes exigidos antes de comparar LangChain e ferramentas similares.
- Pese integração de endpoint Databricks e suporte a tracing MLflow.
- Combine cadeia versus runtime de agente com necessidades fixas versus dinâmicas de raciocínio.
- Declare propriedade de dependência e teste de atualizações na seleção.

## Resumo

- A seleção de framework começa de um inventário de componentes, e não de familiaridade.
- Integração com a plataforma e suporte a tracing são critérios de seleção no Databricks.
- Fluxos fixos precisam de cadeias, enquanto escolha dinâmica de ferramentas precisa de um runtime de agente.
- Propriedade de dependências e teste de atualizações pertencem à decisão.
- Chamadas escritas à mão continuam certas para superfícies de chamada muito pequenas.
