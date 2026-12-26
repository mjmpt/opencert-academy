---
id: dbx-l-3.4
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-3.4
lang: pt-br
title: Aumentar prompts com contexto do usuário de campos-chave, termos e intenções
summary: Perguntas elípticas precisam de campos resolvidos antes de recuperação ou geração. Campos, termos e intenção são as três fontes de aumento.
  Fatos rotulados e filtros de direitos pertencem ao prompt aumentado. Referências não resolvidas acionam esclarecimento, nunca suposição do modelo.
  Vazamento de contexto entre usuários é falha de desenho de aumento.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/agents/retrieval-augmented-generation
  title: RAG on Databricks (Databricks docs)
  checked: 2026-12-10
  expect:
  - retrieval-augmented generation
  - Delta Lake
- url: https://docs.databricks.com/aws/en/large-language-models/ai-playground
  title: AI Playground (Databricks docs)
  checked: 2026-12-10
  expect:
  - AI Playground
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
Usuários fazem perguntas curtas como e no mês passado, ou o premium, supondo que o assistente conhece sua conta, região e nível de produto pelo formulário enviado. O prompt nu responde genericamente ou adivinha. O engenheiro deve aumentar o prompt com contexto estruturado extraído de campos-chave, termos e intenção detectada, sem vazar o contexto de um usuário para outra conversa.
:::

## O que você precisa saber

### Perguntas curtas precisam de contexto resolvido antes da recuperação

Perguntas elípticas são comportamento humano normal e entradas quebradas de aplicação. A frase mês passado precisa de uma conta e de uma interpretação de data. O premium precisa de um nível de produto do formulário enviado. O aumento resolve essas referências a partir de entrada estruturada do usuário antes de recuperação ou geração, para o prompt carregar fatos explícitos em vez de pronomes. Campos-chave são valores de formulário que a aplicação já guarda, como identificador de conta, região, produto e direito. Resolvê-los em código e depois apresentá-los ao modelo como contexto rotulado é determinístico e testável. Deixar o modelo adivinhar os referentes ausentes a partir da prosa é o defeito no cenário.

### Termos e intenções moldam recuperação e instruções

Além dos campos de formulário, o texto do usuário carrega termos que identificam entidades e uma intenção que identifica a tarefa. Extrair um nome de produto, um padrão de número de política ou uma expressão de data permite à recuperação filtrar para o subconjunto certo e ao prompt declarar a tarefa com precisão. A detecção de intenção roteia o pedido: uma pergunta de faturamento, uma de cobertura e uma de como fazer precisam de evidência diferente e formatos diferentes de resposta. O aumento tem, portanto, três fontes, campos, termos e intenção, cada uma com método diferente de extração. Enunciados de exame que descrevem uma pergunta vaga respondida corretamente após adição de contexto testam este modelo de três fontes, e opções que adicionam apenas uma instrução genérica de ser útil o perdem.

### Aumente com fatos rotulados, e não com despejos brutos

O contexto pertence ao prompt como fatos rotulados e delimitados: região da conta é X, período pedido é mês passado interpretado como um intervalo nomeado de datas, nível de produto é premium. Despejos brutos de todo o formulário, ou pior, de outro histórico de conversa, desperdiçam orçamento e convidam vazamento entre usuários. Campos de direito também atuam como filtros, porque evidência que o usuário não pode ver nunca deve entrar no prompt. A etapa de aumento fica, portanto, antes da recuperação, aplicando campos resolvidos como filtros e como contexto de prompt. Enunciados que mencionam um usuário vendo outro nível de preço descrevem aumento sem disciplina de direitos, e a correção é campos rotulados mais filtros de recuperação pertencentes a direitos por usuário.

### Contexto ausente é um desfecho desenhado

Às vezes o campo necessário está ausente ou ambíguo. O comportamento correto é uma pergunta de esclarecimento ou uma recusa a adivinhar, declarada no desenho antes do lançamento. O código de aumento deve marcar referências não resolvidas explicitamente, em vez de passar espaços esperançosos ao modelo. A avaliação inclui perguntas elípticas com campos ausentes, porque é aí que referentes inventados aparecem. No exame, uma opção que pede ao modelo inferir a conta pelo tom, ou que carrega o contexto do usuário anterior adiante, é a armadilha. A opção disciplinada resolve campos em código, rotula-os, filtra por direito e pergunta quando a resolução falha.

## Como funciona na prática

O exemplo resolve uma pergunta elíptica usando campos de formulário e apresenta o resultado como contexto rotulado. Filtros de recuperação usariam os mesmos valores resolvidos em uma aplicação completa.

```python
def augment(question, form):
    facts = []
    if form.get('region'):
        facts.append(f"region: {form['region']}")
    if form.get('tier'):
        facts.append(f"product tier: {form['tier']}")
    return {
        'question': question,
        'context': facts,
        'needs_clarification': 'last month' in question and not form.get('account_id'),
    }
```

A função nunca adivinha um identificador de conta. Ela rotula o que o formulário forneceu, sinaliza a referência de data não resolvida para esclarecimento e retorna uma estrutura sobre a qual a recuperação pode filtrar. Na aplicação completa, região e nível resolvidos restringiriam a busca no índice antes de qualquer trecho chegar ao prompt, o que evita que evidência de nível errado seja recuperada. Note que o tratamento de intenção ficaria ao lado desta função, classificando a pergunta em faturamento ou cobertura antes de instruções serem montadas. Cenários de exame comprimem essas etapas em uma única edição tentadora de prompt. O desenho correto mantém a resolução em código, rotula o contexto para o modelo, filtra por direito e esclarece quando uma referência não pode ser resolvida.

O tratamento de intenção merece regras explícitas de precedência quando sinais entram em conflito. Um campo de formulário dizendo nível premium e uma pergunta mencionando plano padrão não podem ambos orientar a recuperação, então o desenho declara qual fonte vence e quando esclarecimento é exigido em vez disso. Regras de precedência pertencem ao código de aumento com testes para entradas conflitantes, porque o modelo de outro modo fará média de contexto contraditório em ficção confiante. Registre o contexto resolvido por pedido em traces, para uma resposta de nível errado poder ser rastreada a um erro de resolução, em vez de culpar a recuperação. Enunciados de exame plantam campos conflitantes deliberadamente. A resposta disciplinada os resolve em código por precedência declarada, rotula o resultado para o modelo e esclarece quando precedência não resolve a referência.

### Comparação

| Fonte de contexto | Exemplo | Usado para |
| --- | --- | --- |
| Campos-chave de formulário | Região, nível, identificador de conta | Filtros de recuperação e fatos rotulados de prompt |
| Termos na pergunta | Nome de produto ou padrão de política | Busca e filtros conscientes de entidades |
| Intenção detectada | Faturamento versus cobertura versus como fazer | Seleção de evidência e formato de resposta |
| Campos ausentes | Conta ou data não resolvida | Pergunta de esclarecimento em vez de suposição |

O contexto deve ser resolvido, rotulado e verificado quanto a direitos antes da recuperação, e não adivinhado pelo modelo.

Um cliente escreve que a substituição chegou atrasada. O registro do pedido contém tanto o envio original quanto uma substituição. Passe o identificador e a data prometida da substituição ao prompt e verifique se a resposta cita o envio correto.

:::predict Um usuário pergunta “e no mês passado?” e “a opção premium”, mas o prompt não contém a conta, a região nem o nível do produto informado no formulário. O assistente faz suposições. O que o enriquecimento do prompt deve fazer?
Resolva e passe explicitamente como contexto os campos estruturados disponíveis, os termos detectados e a intenção. Se a conta ou a data estiver ausente ou ambígua, faça uma pergunta de esclarecimento em vez de supor. Use esses campos nos filtros de recuperação e no formato da resposta e teste se somente o contexto autorizado está incluído.
:::

:::warning Armadilhas comuns
- Deixar o modelo inferir conta, nível ou datas pelo tom e pela redação.
- Despejar todo o formulário ou uma conversa anterior no prompt como contexto bruto.
- Recuperar antes de resolver campos, para evidência de nível errado entrar no prompt.
- Passar referências não resolvidas em branco ao modelo em vez de esclarecer.
- Carregar o contexto de um usuário para outra sessão por estado compartilhado de prompt.
:::

:::exam-lens Foco do exame
- Resolva referências elípticas a partir de campos estruturados antes de a recuperação executar.
- Extraia termos e intenção para guiar filtros, escolha de evidência e formato de resposta.
- Apresente o contexto como fatos rotulados e delimitados com filtros de direitos aplicados.
- Esclareça quando uma referência necessária não puder ser resolvida dos campos fornecidos.
:::

## Resumo

- Perguntas elípticas precisam de campos resolvidos antes de recuperação ou geração.
- Campos, termos e intenção são as três fontes de aumento.
- Fatos rotulados e filtros de direitos pertencem ao prompt aumentado.
- Referências não resolvidas acionam esclarecimento, nunca suposição do modelo.
- Vazamento de contexto entre usuários é falha de desenho de aumento.
