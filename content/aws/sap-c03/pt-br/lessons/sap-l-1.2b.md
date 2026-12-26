---
id: sap-l-1.2b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.2
lang: pt-br
title: 'Arquiteturas de IA generativa com Amazon Bedrock: recuperação, ferramentas e escolha de modelo'
summary: O Bedrock oferece uma API unificada para modelos de base de terceiros. A recuperação fornece fatos da empresa e citações que o modelo
  sozinho não tem. Chamadas de ferramenta são propostas pelo modelo, mas validadas e executadas pelo seu código. Conjuntos de avaliação detectam
  regressões em precisão, citação e comportamento de recusa. A filtragem por tenant deve acontecer no momento da recuperação, antes que o contexto
  chegue ao modelo.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
  title: Amazon Bedrock overview (AWS)
  checked: 2026-12-10
  expect:
  - bedrock
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails.html
  title: Amazon Bedrock Guardrails (AWS)
  checked: 2026-12-10
  expect:
  - guardrails
- url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/what-is.html
  title: What is Amazon OpenSearch Service (AWS)
  checked: 2026-12-10
  expect:
  - opensearch service
- url: https://docs.aws.amazon.com/lambda/latest/dg/welcome.html
  title: What is AWS Lambda (AWS)
  checked: 2026-12-10
  expect:
  - aws lambda
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/welcome.html
  title: What is Amazon API Gateway (AWS)
  checked: 2026-12-10
  expect:
  - api gateway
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
Uma organização de suporte quer um assistente de chat que responda a partir dos próprios manuais e possa verificar o status de um pedido chamando uma API interna. A liderança pede um projeto que não treine um modelo com dados da empresa, que cite fontes, que recuse perguntas fora dos manuais e que possa trocar o modelo subjacente sem reconstruir o aplicativo. Você precisa posicionar recuperação, chamadas de ferramenta e controles de segurança em torno de um modelo de base.
:::

## O que você precisa saber

### Modelos de base por uma API gerenciada

O Amazon Bedrock oferece acesso a modelos de base de provedores líderes por meio de uma API unificada, incluindo modelos de geração de texto, embedding e tradução. O aplicativo envia um prompt e parâmetros para um modelo escolhido e recebe a saída gerada. A escolha do modelo é uma decisão de arquitetura, com concessões em qualidade, latência, comprimento de contexto, idiomas suportados e custo por token. Como os modelos dos provedores mudam ao longo do tempo, o aplicativo deve referenciar modelos por configuração, registrar qual modelo produziu cada resposta e avaliar um substituto candidato em um conjunto de testes fixo antes de promovê-lo. O Bedrock também oferece recursos gerenciados como Knowledge Bases para recuperação e Agents para tarefas orientadas por ferramentas, que reduzem o trabalho indiferenciado de integração.

Um prompt é uma interface. Ele contém a instrução da tarefa, o contexto recuperado, o histórico da conversa e restrições de formato de saída. Contexto longo não é gratuito: cada token enviado em cada requisição adiciona custo e latência, então a recuperação deve selecionar as passagens que importam em vez de enfiar manuais inteiros no prompt. Respostas em streaming melhoram a latência percebida em interfaces de chat. Tempos limite e novas tentativas exigem cuidado, porque uma chamada de modelo é mais lenta e menos previsível do que uma consulta a banco de dados, e uma nova tentativa pode duplicar uma ação de ferramenta se a ferramenta não for idempotente. A camada de API diante do modelo autentica usuários, impõe isolamento entre tenants e limites de taxa, e registra o uso por cliente para alocação de custo.

### Geração aumentada por recuperação e chamadas de ferramenta

A geração aumentada por recuperação, ou RAG, fundamenta as respostas nos seus documentos. Os documentos são divididos em chunks, convertidos em embeddings e armazenados em um índice capaz de operar com vetores, como o Amazon OpenSearch Service. No momento da consulta, a pergunta do usuário é convertida em embedding, os chunks mais relevantes são recuperados e esses chunks são colocados no prompt com instruções para responder a partir deles e citar fontes. A atualidade é um problema de projeto de ingestão: quando um manual muda, os chunks dele devem ser substituídos antes que as respostas fiquem desatualizadas. O controle de acesso também deve filtrar a recuperação por tenant, porque um prompt que contém o documento de outro cliente é um vazamento de dados mesmo se o modelo nunca o imprimir deliberadamente.

Agents e chamadas de ferramenta estendem o padrão de responder para agir. O modelo propõe uma chamada de ferramenta com argumentos, o seu aplicativo valida esses argumentos contra um esquema e as permissões de quem chama, executa a ferramenta e devolve o resultado ao modelo. Uma consulta de status de pedido, um resumo de chamado ou uma verificação de elegibilidade para reembolso podem ser ferramentas. Proteja a fronteira com rigor: o modelo nunca recebe credenciais, a execução da ferramenta roda sob a função do aplicativo, e ferramentas que alteram estado exigem lógica explícita de confirmação no código. Se a qualidade da recuperação for baixa, corrija o particionamento em chunks, os metadados e a recuperação top k antes de ajustar prompts, porque o modelo não pode citar passagens que nunca recebeu.

### Avaliação, custo e comportamento diante de falhas

Sistemas generativos falham de forma suave e confiante, então a avaliação é um componente de produção. Monte um conjunto de testes com perguntas representativas, passagens de origem esperadas e comportamento de recusa esperado. Meça correção da resposta, precisão da citação, recusa em perguntas fora do escopo e taxa de saída insegura antes de cada mudança de modelo ou de prompt. Em produção, amostre conversas ao vivo para revisão, acompanhe sinais de feedback dos usuários e alarme em picos de taxa de recusa que sugiram que a recuperação quebrou após uma atualização de documento. Versões de prompt e de modelo pertencem a cada registro de log, para que uma semana ruim possa ser rastreada até uma mudança específica.

O custo acompanha tokens de entrada e saída, chamadas de embedding para ingestão, capacidade do armazenamento vetorial e taxas de invocação de modelos. As alavancas de projeto incluem contexto recuperado menor, cache de perguntas repetidas, roteamento de perguntas simples para um modelo menor e processamento em lote para sumarização offline. O comportamento diante de falhas precisa de respostas explícitas: se o modelo estourar o tempo limite, devolva uma mensagem gentil e registre a requisição; se a recuperação não devolver nada relevante, recuse ou escale para um humano em vez de improvisar; se uma chamada de ferramenta falhar, relate a falha da ferramenta com honestidade em vez de inventar um status. São esses comportamentos que separam um protótipo demonstrável de um sistema de suporte que uma empresa pode operar.

## Como funciona na prática

Monte o assistente como API Gateway diante de trabalhadores Lambda que chamam o Bedrock, com o OpenSearch guardando os chunks dos manuais. O bloco de comandos invoca um modelo pela API de tempo de execução do Bedrock.

```bash
aws bedrock-runtime invoke-model \
  --cli-binary-format raw-in-base64-out \
  --model-id amazon.nova-lite-v1:0 \
  --body file://request.json \
  --region us-east-1
cat request.json
```

Passo 1: ingira os manuais em chunks com metadados de produto, versão e grupo de acesso. Converta os chunks em embeddings e carregue-os no OpenSearch, e ligue o trabalho de ingestão a eventos de mudança de documento para que manuais atualizados substituam chunks desatualizados.

Passo 2: coloque o API Gateway diante do endpoint de chat. Ele autentica o usuário, aplica o throttling e invoca uma função Lambda que converte a pergunta em embedding, recupera os chunks correspondentes principais filtrados pelo grupo de acesso do usuário e monta o prompt com instruções de citação.

Passo 3: a função Lambda chama o Bedrock, transmite em streaming ou devolve a resposta, e armazena a pergunta, os identificadores dos chunks recuperados, o identificador do modelo e a resposta para avaliação. As chamadas de ferramenta passam por uma função de validação que confere argumentos e permissão de quem chama antes que qualquer API interna seja invocada.

Passo 4: execute o conjunto de avaliação contra a implantação de homologação. Promova uma mudança de modelo ou de prompt apenas quando a precisão da citação e o comportamento de recusa permanecerem dentro dos limites combinados, e mantenha a configuração anterior para uma reversão instantânea.

### Comparação

| Abordagem | Use quando | Risco principal a controlar |
| --- | --- | --- |
| Só prompt, sem recuperação | Redação genérica ou sumarização de texto fornecido | Respostas inventadas sem fatos da empresa |
| RAG sobre os seus documentos | As respostas devem vir dos manuais e citar fontes | Chunks desatualizados ou recuperação entre tenants |
| Agent com ferramentas | O assistente deve consultar ou agir sobre sistemas | Argumentos de ferramenta não validados ou efeitos colaterais |
| Ajuste fino de um modelo | Estilo ou formato deve ser aprendido profundamente | Custo e deriva, raramente necessário para fundamentação factual |
| Caminho de escalonamento humano | A pergunta está fora do escopo ou tem baixa confiança | Respostas erradas silenciosas em vez de recusa |

### Análise guiada: torne visíveis as evidências e a autorização no limite do assistente

O assistente de suporte tem duas responsabilidades distintas: responder a uma pergunta sobre o manual usando o material recuperado e consultar o pedido de um cliente por meio de uma ferramenta interna. Mantenha esses caminhos explícitos. Recupere trechos com metadados de produto, versão e grupo de acesso e, antes de fornecer qualquer contexto ao modelo, filtre-os pelo grupo permitido ao usuário conectado. A resposta deve citar os identificadores das fontes recuperadas para que um revisor possa verificar se a afirmação se baseia na revisão correta do manual. A chamada da ferramenta precisa de uma lista de permissões e validação de esquema próprias: o modelo pode sugerir um identificador de pedido, mas a aplicação verifica a autorização de quem fez a solicitação e valida o identificador antes de chamar a API interna. Retorne somente os campos de situação necessários para o suporte. Defina como recusar perguntas sem trechos aplicáveis ou com recuperação de baixa confiança e teste se o assistente informa que não consegue comprovar a resposta, em vez de improvisar. Mantenha casos de avaliação para versões desatualizadas do manual, consultas entre grupos, argumentos de ferramenta malformados e trocas de modelo. Assim, a precisão das fontes e o controle de acesso se tornam critérios de aceitação independentes.

:::predict Um agente de suporte pede um pedido fora do grupo de clientes que lhe foi atribuído. A recuperação encontra um trecho relevante do manual e o modelo propõe uma chamada à API interna. O que a aplicação deve permitir?
Ela só pode usar o manual se o trecho for permitido para o grupo de acesso do usuário conectado. Deve autorizar a consulta do pedido de forma independente e validar os argumentos da ferramenta antes de chamar a API. Uma recuperação relevante não concede acesso ao registro do cliente. Se qualquer verificação falhar, recuse ou encaminhe o caso para análise e registre o motivo para avaliação.
:::

```oca-lab
{
  "id": "sap-c03-grounded-support-assistant",
  "type": "branch",
  "title": "Baseie as respostas de suporte em evidências autorizadas",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "O assistente recupera um trecho do manual de pedidos, mas os metadados indicam que ele pertence a outro grupo de acesso do suporte. O que a camada de recuperação deve fazer?",
      "choices": [
        {
          "label": "Mantenha o trecho porque é relevante e confie que o modelo não repetirá detalhes confidenciais.",
          "verdict": "avoid",
          "outcome": "O conteúdo não autorizado já entrou no contexto do modelo, então a formulação da resposta não consegue restabelecer o limite de acesso.",
          "explain": "Aplique a autorização durante a recuperação. As instruções do prompt não substituem o filtro de trechos pelo grupo de acesso de quem fez a solicitação."
        },
        {
          "label": "Remova o trecho para esse usuário e responda somente com material permitido ou informe que não há evidências disponíveis.",
          "verdict": "best",
          "outcome": "O assistente não revela um trecho do manual de outro grupo e consegue indicar claramente quando não dispõe de evidências autorizadas.",
          "explain": "A recuperação deve aplicar os metadados do grupo de acesso antes que o contexto chegue ao modelo. Uma passagem relevante não é automaticamente autorizada para todo usuário conectado.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Uma resposta permitida com base no manual está pronta, e o modelo propõe uma chamada à API de situação do pedido com um ID de pedido. Que verificação deve ocorrer antes da chamada?",
      "choices": [
        {
          "label": "Chame a API porque a recuperação do manual foi bem-sucedida e o modelo forneceu um ID sintaticamente plausível.",
          "verdict": "avoid",
          "outcome": "Um identificador aparentemente válido e uma documentação autorizada não concedem permissão para consultar um pedido de cliente.",
          "explain": "A recuperação do manual e o acesso ao pedido são decisões separadas. Aplique a autorização de quem fez a chamada e valide o esquema de entrada da API antes de enviar a solicitação."
        },
        {
          "label": "Valide o argumento da ferramenta e autorize de forma independente quem fez a solicitação para consultar aquele pedido antes de chamar a API interna.",
          "verdict": "best",
          "outcome": "A consulta interna fica limitada a uma solicitação validada que o usuário de suporte conectado tem permissão para fazer.",
          "explain": "A chamada de ferramentas não transfere a autorização ao modelo. A aplicação valida o argumento proposto e verifica os direitos de quem fez a solicitação antes da consulta."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Enfiar manuais inteiros em todo prompt, o que eleva custo e latência enquanto enterra a passagem relevante.
- Recuperar documentos sem filtragem por tenant, o que pode colocar os dados de outro cliente no contexto do prompt.
- Permitir que o modelo execute ferramentas diretamente com credenciais do aplicativo e sem validação de argumentos.
- Promover um modelo novo com base em alegações de marketing em vez de um conjunto de avaliação fixo, mantendo a versão anterior para reversão.
- Tratar um tempo limite ou uma recuperação vazia como motivo para improvisar uma resposta.
:::

:::exam-lens Foco do exame
- Use o Bedrock para chamar modelos de base sem treiná-los nem hospedá-los.
- Fundamente respostas factuais com recuperação sobre documentos particionados em chunks e filtrados por acesso, e exija citações.
- Valide toda chamada de ferramenta no código e execute ferramentas sob a função do aplicativo, nunca com credenciais fornecidas pelo modelo.
- Avalie mudanças de modelo e de prompt em um conjunto de testes fixo antes da promoção.
- Projete o custo pelo tamanho do contexto, pelo cache e pelo roteamento de modelos, e registre a versão do modelo por resposta.
:::

## Resumo

- O Bedrock oferece uma API unificada para modelos de base de terceiros.
- A recuperação fornece fatos da empresa e citações que o modelo sozinho não tem.
- Chamadas de ferramenta são propostas pelo modelo, mas validadas e executadas pelo seu código.
- Conjuntos de avaliação detectam regressões em precisão, citação e comportamento de recusa.
- A filtragem por tenant deve acontecer no momento da recuperação, antes que o contexto chegue ao modelo.
