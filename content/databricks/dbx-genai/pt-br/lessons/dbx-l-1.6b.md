---
id: dbx-l-1.6b
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-1.6
lang: pt-br
title: 'Construtores Agent Bricks em profundidade: supervisão e extração'
summary: Um supervisor delega conforme descrições e instruções dos subagentes. Cada subagente é uma ferramenta com contrato e permissões dimensionadas
  para quem chama. A consistência da extração vem da orientação por esquema mais revisão de linhas fracas. Construtores delimitados ainda exigem
  perguntas rotuladas de roteamento e exemplos de extração. Descrições e esquemas, e não trocas de modelo, corrigem a maioria dos defeitos dos
  construtores.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/agents/agent-bricks/multi-agent-supervisor
  title: Supervisor Agent for multi-agent systems (Databricks docs)
  checked: 2026-12-10
  expect:
  - Supervisor Agent
  - MCP servers
- url: https://docs.databricks.com/aws/en/agents/agent-bricks/key-info-extraction
  title: Information Extraction (Databricks docs)
  checked: 2026-12-10
  expect:
  - Information Extraction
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
Duas semanas após escolher construtores, a equipe de plataforma enfrenta os detalhes. O supervisor roteia perguntas de manuais para o especialista de dados e deixa perguntas de documentos sem resposta, porque as descrições dos subagentes são vagas. O trabalho de extração retorna valores de fornecedores em formatos inconsistentes, porque o esquema não tem orientação de campos e nenhuma pessoa revisa linhas de baixa confiança. A equipe deve corrigir descrições, esquemas e ciclos de revisão dos dois construtores, em vez de trocar modelos.
:::

## O que você precisa saber

### Um supervisor roteia por descrições, e não por desejos

O supervisor delega combinando um pedido do usuário com descrições dos subagentes, instruções e ferramentas disponíveis. Descrições vagas produzem roteamento vago, e o modelo não pode coordenar especialistas que não consegue distinguir. Cada subagente precisa de uma descrição que declare as perguntas que ele atende, as fontes que pode usar e as respostas que deve recusar ou devolver. Instruções no nível do supervisor devem declarar como combinar resultados de especialistas e o que fazer em caso de conflito. No cenário, reescrever descrições para atender explicitamente perguntas de manuais é a correção, porque o comportamento de roteamento segue o texto que o coordenador lê. Enunciados de exame que descrevem roteamento errado apontam quase sempre para descrições ou instruções, e não para tamanho de modelo.

### Subagentes são ferramentas com contratos

Trate cada subagente, seja um Genie Agent, um endpoint Knowledge Assistant, uma função Unity Catalog ou uma ferramenta de servidor MCP, como uma ferramenta com contrato de entrada e contrato de saída. O supervisor só pode raciocinar sobre o que a ferramenta retorna, então saídas de especialistas devem carregar a evidência ou os campos de que a resposta final precisa. Permissões também importam, porque um supervisor que pode invocar uma ferramenta que quem chama não pode usar se torna um caminho de escalonamento de privilégios. Quando um enunciado descreve um supervisor retornando dados que o usuário não deveria ver, a falha está nas permissões das ferramentas e no desenho de delegação, e não na redação do prompt. Nomear o contrato e a permissão de cada subagente é o hábito avaliado aqui.

### Qualidade da extração é qualidade de esquema mais revisão

Information Extraction aplica um esquema definido pela equipe a documentos não estruturados, de modo que definições de campos, expectativas de formato e exemplos decidem a consistência. Um campo de valor deve declarar se símbolos de moeda e separadores de milhar pertencem ao valor, e um campo de data deve declarar o formato esperado. A revisão fecha o ciclo: amostre linhas, inspecione extrações de baixa confiança e corrija o esquema ou os exemplos onde os erros se agrupam. Sem revisão, o trabalho escala seus erros para milhares de linhas com grande eficiência. O exame codifica isso como um enunciado em que o volume de extração é alto e os defeitos são sistemáticos, o que aponta para orientação de esquema e ciclo de revisão, e não para outro modelo de chat.

### Construtores delimitados ainda precisam de entradas de avaliação

Saber que um construtor é de baixo código não elimina a necessidade de entradas de teste. Para um supervisor, guarde perguntas que pertencem a cada especialista e perguntas que não pertencem a nenhum, porque o comportamento de roteamento e de recusa precisa de evidência. Para extração, guarde documentos rotulados com valores de campos conhecidos, incluindo formatos incômodos. Esses conjuntos de teste são a mesma disciplina de conjuntos de dados de avaliação em outras partes do curso, aplicada no nível do construtor. Um enunciado que celebra uma demonstração de construtor sem perguntas de teste esconde a ausência de evidência. A resposta correta é pedir as entradas rotuladas e as verificações de roteamento ou extração antes de aceitar a demonstração como prova.

## Como funciona na prática

O exemplo escreve uma descrição útil de subagente e uma definição de campo de extração. Ambos os artefatos parecem documentação, que é exatamente a razão de controlarem o comportamento do construtor.

```python
SUBAGENTS = {
    "manuals": (
        "Owns questions about product manuals and policy documents. "
        "Returns cited passages. Refuses questions with no covering passage."
    ),
    "warranty_data": (
        "Owns warranty status and product facts from structured tables. "
        "Returns named fields. Refuses document wording questions."
    ),
}

SCHEMA = {
    "supplier_amount": "decimal amount without currency symbol or thousands separator",
    "invoice_date": "ISO calendar date as YYYY-MM-DD",
}
```

Leia a descrição de manuais como uma regra de roteamento. Ela atende perguntas de documentos, retorna citações e recusa perguntas descobertas, o que diz ao supervisor onde enviar perguntas de manuais e o que esperar de volta. A descrição do especialista de dados atende fatos estruturados e recusa perguntas de redação, o que reduz o roteamento errado visto no cenário. As entradas do esquema removem a ambiguidade de formato antes de a extração executar em volume. Nenhum dos artefatos menciona um modelo. Essa é a lição: a qualidade do construtor vive em descrições, esquemas, permissões e ciclos de revisão que a equipe escreve e mantém.

### Comparação

| Sintoma | Falha provável | Correção dentro do construtor |
| --- | --- | --- |
| Perguntas de manuais roteadas para o especialista de dados | Descrições vagas de subagentes | Reescreva propriedade, fontes e regras de recusa por subagente |
| Supervisor retorna dados que o usuário não pode ver | Permissões de ferramentas mais amplas que os direitos de quem chama | Restrinja permissões dos subagentes e teste com um usuário restrito |
| Valores extraídos em formatos mistos | Esquema sem orientação de formato | Declare regras de formato e exemplos por campo |
| Erros de extração se repetem em volume | Sem revisão de linhas de baixa confiança | Amostre e revise linhas, corrija o esquema por grupo de erro |

Trocas de modelo raramente corrigem defeitos de roteamento ou esquema, porque descrições e definições de campos são as entradas que esses comportamentos leem.

Uma central de atendimento recebe uma mensagem com um relato de pacote danificado e uma pergunta sobre reembolso. A extração pode capturar o número do pedido, a data de entrega e a categoria do dano em um registro previsível. Ela não consegue decidir a qual equipe cada solicitação pertence apenas preenchendo esses campos. Em um projeto supervisionado, registre qual especialista recebe as evidências do dano e qual recebe a pergunta sobre reembolso. Forneça a ambos o mesmo identificador de pedido verificado. Um teste de aceitação útil remove o número do pedido da mensagem. Verifique se o fluxo o solicita antes de qualquer especialista afirmar que inspecionou o pedido ou prometer um reembolso. Inspecione separadamente o registro resultante e os dois encaminhamentos.

:::predict O supervisor encaminha perguntas sobre manuais a um especialista de dados, enquanto Finanças extrai valores em formatos inconsistentes e não revisa linhas de baixa confiança. O que a equipe deve corrigir antes de trocar de modelo?
Esclareça a responsabilidade, as fontes e as regras de recusa de cada subagente; limite as permissões aos direitos do solicitante. Acrescente orientações e exemplos de formato específicos por campo ao esquema de extração e, depois, amostre e revise linhas de baixa confiança por grupo de erro. São lacunas de configuração e revisão do construtor.
:::

:::warning Armadilhas comuns
- Culpar o modelo pelo roteamento errado quando as descrições dos subagentes nunca declararam a propriedade com clareza.
- Invocar ferramentas de especialistas com permissões mais amplas que as do usuário que chama.
- Definir campos de extração apenas por nome, sem orientação de formato ou exemplo.
- Pular a revisão humana de extrações de baixa confiança até os erros chegarem ao financeiro.
- Aceitar uma demonstração de construtor sem perguntas rotuladas de roteamento ou exemplos de extração.
:::

:::exam-lens Foco do exame
- Corrija o roteamento errado reescrevendo descrições de subagentes, instruções e regras de recusa.
- Trate subagentes como ferramentas com contratos e permissões dimensionadas para quem chama.
- Melhore a extração por orientação de esquema, exemplos e revisão baseada em confiança.
- Exija entradas de teste rotuladas para roteamento e extração antes de aceitar uma demonstração.
:::

## Resumo

- Um supervisor delega conforme descrições e instruções dos subagentes.
- Cada subagente é uma ferramenta com contrato e permissões dimensionadas para quem chama.
- A consistência da extração vem da orientação por esquema mais revisão de linhas fracas.
- Construtores delimitados ainda exigem perguntas rotuladas de roteamento e exemplos de extração.
- Descrições e esquemas, e não trocas de modelo, corrigem a maioria dos defeitos dos construtores.
