---
id: dbx-l-4.9
exam: dbx-genai
exam_version: Exam published and guide updated 2026-03-18
objective_ids:
- gai-4.9
lang: pt-br
title: Identificar cargas de inferência em lote e aplicar ai_query corretamente
summary: Inferência em lote aplica modelos a tabelas dentro de uma janela de conclusão. ai_query invoca endpoints governados por expressão SQL
  por linha. Chamadas estilo fundação usam o endpoint e formato de pedido documentados. Amostragem, custo, permissões e registro de falhas completam
  o desenho. Chat interativo e lote durante a noite são formatos diferentes de carga.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/sql/language-manual/functions/ai_query
  title: ai_query function (Databricks docs)
  checked: 2026-12-10
  expect:
  - ai_query
  - Model Serving endpoint
- url: https://docs.databricks.com/aws/en/machine-learning/foundation-model-apis
  title: Databricks Foundation Model APIs (Databricks docs)
  checked: 2026-12-10
  expect:
  - Foundation Model APIs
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
Durante a noite, a equipe de dados deve classificar dois milhões de tickets de suporte e inserir resumos gerados por modelo em uma tabela governada para revisão na manhã. Laços de notebook de uma hora chamando um endpoint de chat ticket a ticket não terminarão na janela. O engenheiro deve identificar isto como carga de inferência em lote e usar ai_query em SQL sobre a tabela, em vez de chamadas de aplicação linha por linha.
:::

## O que você precisa saber

### Inferência em lote é uma carga em formato de tabela

Inferência em lote aplica um modelo a muitas linhas sob um único trabalho governado, escrevendo resultados de volta como dados de tabela para consumo posterior. A assinatura da carga é volume, tolerância para conclusão dentro de uma janela, em vez de latência por pedido, e resultados que pertencem a tabelas. Classificação de arquivos de tickets, sumarização em massa e enriquecimento de colunas de entrada servem todos. Chat interativo não serve, porque usuários esperam por resposta. Enunciados de exame plantam números de volume, janelas durante a noite e saídas em tabela como sinal de lote. Quando você vê milhares ou milhões de linhas com resultados pousando em uma tabela, pense em inferência SQL em lote antes de laços de aplicação.

### ai_query invoca endpoints a partir de linhas SQL

A função ai_query invoca um endpoint Model Serving existente a partir de uma expressão SQL do Databricks e retorna a resposta analisada como uma coluna. Para endpoints estilo fundação ou externo de chat, o pedido é uma expressão de string, e a assinatura da função na documentação atual é ai_query(endpoint, request) para esses casos, com formas adicionais para esquemas personalizados. O endpoint é um literal de string nomeando um endpoint governado que o definidor pode consultar. Essa cláusula de permissão importa: autores SQL ainda precisam de direitos sobre o endpoint que invocam. Enunciados que descrevem falhas de permissão de endpoint em trabalhos em lote testam este ponto de direitos de quem chama, e não sintaxe SQL.

### O desenho em lote ainda precisa de prompts, amostragem e atenção a erros

Mover o laço para SQL não remove desenho de prompt, controle de custo nem tratamento de falhas. Texto de prompt é construído por linha com expressões de string sobre colunas de entrada. Endpoints caros em escala de tabela precisam primeiro de amostras delimitadas, LIMIT durante o desenvolvimento e custo acompanhado por trabalho. Linhas cujos pedidos falham precisam de comportamento declarado sob os argumentos da função e desenho do trabalho, em vez de lacunas silenciosas na saída. Colunas de saída devem pousar ao lado de chaves de entrada em uma tabela governada para equipes de revisão unirem resultados de volta a tickets. O exame espera identificação de lote mais estes elementos operacionais, e não a alegação ingênua de que SQL torna inferência gratuita.

### Caminhos interativo e em lote podem compartilhar endpoints de modos diferentes

O mesmo endpoint governado pode servir chamadas interativas de uma aplicação e chamadas em lote de SQL, mas seu planejamento de capacidade difere. Explosões em lote podem congestionar latência interativa se vazão do endpoint é compartilhada sem reflexão. Desenhos frequentemente separam endpoints ou agendam janelas para trabalhos pesados. Declare qual caminho cada carga usa e como contenção é gerenciada. Um enunciado que contrasta um assistente ao vivo com um trabalho de enriquecimento durante a noite testa esta separação. Chamar ai_query para o caminho ao vivo linha por linha dentro de um tratador de pedidos perde a razão de existir da função, enquanto laçar à mão o lote em um notebook perde escala. Combine mecanismo com formato de carga.

## Como funciona na prática

O exemplo constrói uma coluna de prompt por linha e chama ai_query contra um endpoint nomeado em uma única declaração SQL. Nomes de endpoint e tabelas de entrada são valores de implantação para o espaço de trabalho em uso.

```sql
SELECT
  ticket_id,
  ai_query('support-classifier', summary_text) AS label
FROM main.support.tickets
LIMIT 100;
```

O LIMIT é disciplina deliberada de ensino: desenvolva e precifique o prompt em uma amostra antes de executar dois milhões de linhas. Em produção, o mesmo formato executa sobre a tabela governada completa com resultados escritos em uma tabela de saída sob o desenho do trabalho. Note que o argumento de endpoint é um literal de string nomeando um endpoint gerenciado, e o pedido é a expressão de texto por linha, combinando com a forma documentada ai_query(endpoint, request) para endpoints estilo fundação. Revisores verificam três coisas ao lado da sintaxe: permissão do chamador sobre o endpoint, construção de prompt por linha e onde linhas com falha são registradas. Identificação de lote no exame é fácil uma vez que volume e saídas em tabela são detectados. Aplicação correta de ai_query é o restante avaliado.

Custos de trabalhos em lote devem ser amostrados em formatos de prompt de produção antes de a janela ser prometida. Execute a declaração ai_query sobre uma fatia representativa, meça tempo decorrido e uso de endpoint e extrapole com margem para novas tentativas e linhas distorcidas. Linhas mais longas e segmentos pesados em erros frequentemente dominam tempo de execução de modos que médias escondem. Registre tamanho da amostra, versão do prompt e identidade do endpoint ao lado da estimativa para a execução completa poder ser auditada contra seu prognóstico. Enunciados de exame às vezes prometem conclusão durante a noite a partir de temporização de demonstração em dez linhas. O hábito profissional converte amostras em planos de janela com registro de falhas, que é o que equipes de operações realmente precisam do engenheiro.

### Comparação

| Sinal de carga | Mecanismo para o qual aponta | Elemento de desenho a declarar |
| --- | --- | --- |
| Milhões de linhas, janela durante a noite | ai_query sobre uma tabela governada | Amostre primeiro e depois execução completa com custo acompanhado |
| Usuário ao vivo esperando uma resposta | Chamada interativa ao endpoint a partir da aplicação | Orçamento de latência e tratamento por pedido |
| Resultados revisados em tabelas na manhã seguinte | Saída escrita ao lado de chaves de entrada | Tabela governada de saída e registro de falhas |
| Permissão de endpoint negada em SQL | Direitos de consulta do definidor sobre o endpoint | Conceda e teste direitos de chamador antes da janela |

ai_query transforma linhas de tabela em inferência governada em lote. Volume e saídas em tabela são os sinais de identificação.

Um relatório precisa classificar os chamados encerrados de ontem até a manhã seguinte. Mantenha um identificador estável de chamado com cada solicitação e resultado. Em caso de falha parcial, concilie os identificadores ausentes antes de reenviar o trabalho, para que as linhas já concluídas não inflem o relatório.

:::predict Dois milhões de chamados precisam de resumos antes da revisão matinal; laços seriais de notebook chamam o endpoint de chat uma vez por chamado. Que padrão de inferência deve ser avaliado?
Use inferência em lote com SQL `ai_query` sobre o conjunto de chamados e grave os resultados por meio de um pipeline governado. Valide o esquema, a qualidade em uma amostra representativa, a capacidade de processamento e o custo no volume planejado, em vez de fazer chamadas seriais por linha.
:::

```oca-lab
{
  "id": "dbx-genai-4-9-batch-inference",
  "type": "branch",
  "title": "Execute resumos de chamados dentro da janela de processamento em lote",
  "start": "pattern",
  "nodes": {
    "pattern": {
      "prompt": "Dois milhões de chamados de suporte precisam ser resumidos antes da revisão matinal. Um laço de notebook envia uma solicitação de chat por chamado e não consegue terminar dentro da janela. Que padrão deve ser avaliado?",
      "choices": [
        {
          "label": "Acrescente mais células ao notebook que chamem o endpoint uma vez por linha, em sequência.",
          "verdict": "avoid",
          "outcome": "O gargalo serial continua na carga de trabalho matinal",
          "explain": "Mais células não alteram o padrão de chamadas seriais por linha nem demonstram que o lote cumprirá o prazo."
        },
        {
          "label": "Use SQL `ai_query` em todo o conjunto de chamados e grave as saídas pelo pipeline em lote governado.",
          "verdict": "best",
          "outcome": "A inferência é expressa como uma carga de trabalho de conjunto de dados",
          "explain": "O caso de uso é inferência em lote em grande escala. Um caminho baseado em SQL evita um laço serial de solicitações de uma hora e se integra ao processamento governado de tabelas.",
          "next": "validate"
        }
      ]
    },
    "validate": {
      "prompt": "A consulta em lote termina em uma amostra. Que evidências devem qualificá-la para a execução matinal?",
      "choices": [
        {
          "label": "Verifique o esquema de saída, a qualidade dos resumos em chamados representativos, a capacidade de processamento e o custo no volume planejado.",
          "verdict": "best",
          "outcome": "O caminho em lote é verificado quanto à correção e à adequação operacional",
          "explain": "Uma consulta bem-sucedida, por si só, não comprova que os resumos sejam úteis nem que o prazo será cumprido. Valide o contrato e a escala da carga de trabalho antes do lançamento."
        },
        {
          "label": "Aprove porque a consulta de amostra retornou texto para cada linha.",
          "verdict": "avoid",
          "outcome": "A qualidade e o tempo de execução em volume total continuam desconhecidos",
          "explain": "A presença de saída não comprova a qualidade do conteúdo, a compatibilidade do esquema, o custo nem a conclusão dentro da janela matinal."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Laçar um notebook sobre milhões de linhas quando uma única declaração SQL em lote serve.
- Usar ai_query para respostas interativas onde usuários esperam por pedido.
- Executar a tabela completa antes de amostrar qualidade de prompt e custo em um pequeno limite.
- Esquecer permissão do definidor sobre o endpoint que o SQL invoca.
- Perder linhas com falha silenciosamente, em vez de registrá-las para revisão.
:::

:::exam-lens Foco do exame
- Identifique cargas em lote por volume, tolerância a janela e saídas em formato de tabela.
- Aplique ai_query(endpoint, request) sobre tabelas governadas com prompts por linha.
- Amostre, precifique e teste permissões do trabalho antes da execução completa na janela.
- Separe contenção em lote de latência interativa no desenho de serviço.
:::

## Resumo

- Inferência em lote aplica modelos a tabelas dentro de uma janela de conclusão.
- ai_query invoca endpoints governados por expressão SQL por linha.
- Chamadas estilo fundação usam o endpoint e formato de pedido documentados.
- Amostragem, custo, permissões e registro de falhas completam o desenho.
- Chat interativo e lote durante a noite são formatos diferentes de carga.
