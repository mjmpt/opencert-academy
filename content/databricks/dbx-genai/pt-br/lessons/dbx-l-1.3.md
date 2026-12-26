---
id: dbx-l-1.3
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-1.3
lang: pt-br
title: Selecionar componentes de cadeia para entradas e saídas desejadas
summary: Uma cadeia é uma sequência de etapas, cada uma com um formato de entrada e um formato de saída. Trabalhe para trás a partir da saída
  final desejada para encontrar as etapas que devem existir. A recuperação deve preceder a construção do prompt quando a evidência pertence ao
  prompt. Validação e análise após a chamada ao modelo são etapas da cadeia, e não pensamentos posteriores. Diagnostique testando uma etapa com
  uma entrada fixa de cada vez.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/agents/retrieval-augmented-generation
  title: RAG on Databricks (Databricks docs)
  checked: 2026-12-10
  expect:
  - retrieval-augmented generation
  - Delta Lake
- url: https://docs.databricks.com/aws/en/mlflow/
  title: MLflow on Databricks (Databricks docs)
  checked: 2026-12-10
  expect:
  - MLflow
  - Unity Catalog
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
Uma equipe tem um prompt funcionando e endpoints de modelo, mas a aplicação ainda falha. Os usuários digitam perguntas curtas, o sistema precisa de trechos de apoio de um repositório de documentos, o prompt deve combinar pergunta e evidência, e a resposta deve retornar como texto com citações. O responsável pede ao engenheiro que desenhe a cadeia componente por componente e justifique cada componente pelas entradas e saídas que a etapa exige, em vez de descrever toda a aplicação como um único prompt.
:::

## O que você precisa saber

### Uma cadeia é uma sequência de etapas tipadas

Cada componente de uma cadeia consome um formato de dados e produz outro. Um recuperador consome uma pergunta e produz trechos. Um modelo de prompt consome trechos e uma pergunta e produz um texto formatado ou uma lista de mensagens. Um componente de modelo consome esse prompt e produz texto gerado. Um parser consome o texto gerado e produz um registro ou uma forma de exibição. Desenhar a cadeia dessa forma expõe etapas ausentes imediatamente. Se nenhum componente produz citações, a aplicação não pode retornar citações, por melhor que o prompt soe. Enunciados de exame que descrevem uma saída final desejada pedem que você trabalhe para trás pelas etapas que poderiam produzi-la.

### Os componentes são escolhidos pelo contrato

Selecione cada componente perguntando o que ele aceita e o que retorna. Um recuperador de armazenamento vetorial retorna trechos classificados por similaridade com uma consulta incorporada como embedding. Um componente de palavras-chave retorna trechos correspondentes por termos. Um componente SQL retorna linhas. Nenhum deles é universalmente melhor; a pergunta e os dados decidem. A mesma lógica vale no fim da cadeia. Uma chamada de modelo em texto simples serve a um leitor humano, enquanto um componente de saída estruturada serve a um parser. Quando duas opções diferem apenas na ordem dos componentes, teste a ordem pelos contratos. A evidência deve ser recuperada antes de poder ser inserida em um prompt, e um prompt deve ser construído antes de o modelo poder consumi-lo.

### Pré-processamento e pós-processamento também são componentes

Código a montante que reescreve uma pergunta do usuário, extrai um ano ou um nome de produto, ou filtra trechos recuperados pela data do documento faz parte da cadeia mesmo sem nunca chamar um modelo. Código a jusante que valida uma resposta, anexa citações ou converte texto em registro também faz parte da cadeia. Deixar essas etapas implícitas é como as aplicações acabam com formatos que só funcionam para as entradas que o desenvolvedor testou. Em cenários de exame, uma etapa descrita como limpar a pergunta ou verificar a resposta antes da exibição é um componente da cadeia com contrato, e omiti-la do seu desenho é um erro de desenho que o enunciado convida você a detectar.

### Troque um componente de cada vez durante o diagnóstico

Quando uma cadeia se comporta mal, substitua uma etapa por uma entrada conhecida e boa e observe a saída. Alimente o construtor de prompt com um conjunto fixo de trechos e uma pergunta fixa. Se a saída ainda estiver errada, a falha está no prompt ou na etapa do modelo. Se a saída ficar correta, a falha está a montante, na recuperação. Esse método de isolamento espelha como o exame constrói enunciados, com uma etapa descrita como correta e o sintoma localizado em outra. Nomear a etapa com falha pelo contrato, e não por uma vaga impressão sobre a aplicação, é a habilidade avaliada neste objetivo.

## Como funciona na prática

O exemplo esboça uma cadeia como funções pequenas com entradas e saídas explícitas. Cada função pode ser testada sozinha, que é exatamente como uma aplicação com mau comportamento é diagnosticada na prática.

```python
def retrieve(question):
    return ["Passage A", "Passage B"]

def build_prompt(question, passages):
    evidence = "\n".join(passages)
    return f"Question: {question}\nEvidence:\n{evidence}"

def run_chain(question):
    passages = retrieve(question)
    prompt = build_prompt(question, passages)
    return prompt  # the model call consumes this prompt downstream
```

Leia as funções como contratos: retrieve aceita uma pergunta e retorna trechos, build_prompt aceita ambos e retorna um prompt, e a etapa de modelo a jusante aceita esse prompt. Se um requisito aparecer, como retornar citações, uma nova etapa deve ser adicionada ou uma etapa existente deve mudar seu formato de retorno. Esse é o raciocínio que o objetivo testa. Um enunciado pode afirmar que o modelo recebe uma pergunta nua sem evidência e perguntar qual componente está ausente. A resposta é a etapa de recuperação, colocada antes da construção do prompt, porque sem ela o construtor de prompt não tem o que inserir.

Outra verificação de contrato pega um deslize frequente de redação. Escreva a saída final desejada em um cartão antes de desenhar as etapas, incluindo se citações, identificadores ou apenas texto de exibição devem sobreviver até o fim. Depois trace esse cartão para trás pelas etapas de parser, modelo, prompt e recuperador. Uma saída exigida sem etapa produtora fica visível imediatamente quando o traçado é desenhado nessa direção, enquanto redigir para frente a partir da pergunta do usuário tende a esquecer a cauda da cadeia até o teste de integração. Mantenha o cartão no ticket de desenho, porque os revisores podem então auditar a cadeia contra a saída prometida sem reconstruir a intenção a partir do código.

### Comparação

| Etapa da cadeia | Entrada | Saída |
| --- | --- | --- |
| Recuperador | Pergunta do usuário | Trechos ou linhas classificados |
| Construtor de prompt | Pergunta mais evidência recuperada | Prompt formatado para o modelo |
| Chamada ao modelo | Prompt formatado | Texto gerado |
| Parser ou validador | Texto gerado | Registro, texto de exibição ou lista de citações |

Se uma saída desejada não tiver etapa produtora no desenho, o desenho está incompleto independentemente da qualidade do prompt.

:::predict Os usuários fazem perguntas curtas, mas a resposta precisa incluir texto e citações de um repositório de documentos. O endpoint recebe somente a pergunta e retorna texto sem citações. Qual transferência de dados está faltando?
Adicione recuperação que retorne trechos classificados e, em seguida, construa um prompt com a pergunta e as evidências. O modelo gera o texto; um analisador ou validador deve preservar os identificadores dos trechos citados na saída final. Cada etapa precisa de um contrato explícito de entrada e saída.
:::

```oca-lab
{
  "id": "dbx-genai-1-3-chain-handoffs",
  "type": "branch",
  "title": "Monte o fluxo da pergunta à citação",
  "start": "retrieve",
  "nodes": {
    "retrieve": {
      "prompt": "Os usuários fazem perguntas curtas e precisam de trechos de apoio de um repositório de documentos. O endpoint atual recebe somente a pergunta. Qual etapa deve ser adicionada antes da construção do prompt?",
      "choices": [
        {
          "label": "Amplie o prompt e peça ao modelo que cite os manuais internos de memória.",
          "verdict": "avoid",
          "outcome": "O fluxo continua sem evidência recuperada",
          "explain": "Um prompt mais forte não fornece trechos que nunca foram recuperados. O modelo pode produzir citações plausíveis, mas sem respaldo."
        },
        {
          "label": "Recupere do repositório aprovado os trechos ou linhas classificados usando a pergunta.",
          "verdict": "best",
          "outcome": "A próxima etapa recebe evidências junto com a pergunta",
          "explain": "A resposta necessária depende de evidências do corpus. Um componente de recuperação fornece trechos candidatos; o construtor do prompt pode combiná-los com a pergunta do usuário.",
          "next": "format"
        }
      ]
    },
    "format": {
      "prompt": "O modelo retorna texto gerado, mas a aplicação precisa do texto e dos identificadores dos trechos. O que deve completar o fluxo?",
      "choices": [
        {
          "label": "Retorne o texto gerado sem alteração e deixe a interface deduzir qual trecho foi citado.",
          "verdict": "avoid",
          "outcome": "Nenhuma etapa produz a saída de citação necessária",
          "explain": "A interface não consegue deduzir com segurança qual trecho recuperado sustenta a resposta. O contrato de saída precisa incluir explicitamente os identificadores das fontes."
        },
        {
          "label": "Adicione um analisador ou validador que confira a resposta e retorne texto com identificadores de citação.",
          "verdict": "best",
          "outcome": "A saída final corresponde ao contrato da aplicação",
          "explain": "Uma etapa final definida converte a saída do modelo na estrutura exigida de texto e citações, e pode rejeitar uma resposta que omita suas evidências."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Descrever a aplicação como um único prompt quando etapas de recuperação e análise também são exigidas.
- Colocar a construção do prompt antes da recuperação, para a evidência não ter onde entrar no prompt.
- Escolher um componente pela popularidade em vez do contrato de entrada e saída que ele oferece.
- Esquecer o pré-processamento que extrai campos ou reescreve a pergunta antes da recuperação.
- Diagnosticar toda a cadeia pela resposta final em vez de testar uma etapa de cada vez.
:::

:::exam-lens Foco do exame
- Desenhe uma cadeia como etapas com entradas e saídas explícitas para um requisito dado.
- Selecione e ordene componentes combinando seus contratos com os formatos desejados.
- Inclua etapas de pré-processamento e pós-processamento no desenho.
- Isole uma etapa com falha alimentando-a com uma entrada fixa e verificando sua saída.
:::

## Resumo

- Uma cadeia é uma sequência de etapas, cada uma com um formato de entrada e um formato de saída.
- Trabalhe para trás a partir da saída final desejada para encontrar as etapas que devem existir.
- A recuperação deve preceder a construção do prompt quando a evidência pertence ao prompt.
- Validação e análise após a chamada ao modelo são etapas da cadeia, e não pensamentos posteriores.
- Diagnostique testando uma etapa com uma entrada fixa de cada vez.
