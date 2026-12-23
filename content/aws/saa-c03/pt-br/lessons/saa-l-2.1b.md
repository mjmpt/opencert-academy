---
id: saa-l-2.1b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: pt-br
title: "Arquiteturas serverless: Lambda, Fargate, API Gateway e Step Functions"
summary: "Separe o atendimento de solicitações do processamento assíncrono de mídia e verifique o comportamento de novas tentativas em um fluxo do Step Functions."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lambda/latest/dg/gettingstarted-limits.html
    title: "Lambda quotas"
    checked: 2026-12-23
    expect: ["30 minutes", "90 minutes", "10,240 mb"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-concurrency.html
    title: "Understanding Lambda function scaling"
    checked: 2026-12-23
    expect: ["reserved concurrency", "provisioned concurrency"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS"
    checked: 2026-12-23
    expect: ["fargate", "task"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-vs-rest.html
    title: "Choose between REST APIs and HTTP APIs"
    checked: 2026-12-23
    expect: ["jwt", "api keys"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/choosing-workflow-type.html
    title: "Choosing workflow type in Step Functions"
    checked: 2026-12-23
    expect: ["at-most-once", "at-least-once"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/concepts-error-handling.html
    title: "Handling errors in Step Functions workflows"
    checked: 2026-12-23
    expect: ["maxdelayseconds", "backoffrate"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/connect-lambda.html
    title: "Invoke an AWS Lambda function with Step Functions"
    checked: 2026-12-23
    expect: ["lambda:invoke", "payload"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/stepfunctions/validate-state-machine-definition.html
    title: "AWS CLI reference: stepfunctions validate-state-machine-definition"
    checked: 2026-12-23
    expect: ["--definition", "diagnostics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Os uploads chegam mais rápido do que os processos conseguem atendê-los
Uma pequena equipe de mídia aceita uploads de fotos. Após uma campanha, o backend sofre tempo limite enquanto cria miniaturas e analisa imagens. A equipe precisa que os usuários vejam um upload durável com status pendente e depois o resultado quando o processamento terminar. É preciso lidar com repetições e inspecionar tarefas com falha sem manter uma frota de servidores web.
:::

## Decida quando o navegador pode sair

O usuário pede permissão para enviar, envia o objeto ao S3 usando a URL pré-assinada retornada e depois consulta o status do processamento na API. Armazene o status de forma durável com um ID de upload estável. O serviço pode confirmar o armazenamento enquanto mostra que o processamento está pendente. Um processo pode consumir uma notificação de upload ou tarefa em fila e usar o ID para evitar criar vários registros públicos. Antes de iniciar outra tarefa após um tempo limite, o processo pode verificar quais etapas já estão registradas.

Use uma HTTP API do Amazon API Gateway para uma API de status simples com autorizador JWT e integração Lambda. Se o requisito incluir planos de uso do API Gateway com chaves de API, cache gerenciado de API ou recursos disponíveis apenas em REST API, escolha uma REST API. Chaves de API identificam clientes para planos de uso e um autorizador controla o acesso. Use uma WebSocket API se a aplicação precisar de conexão bidirecional para atualizações de progresso em tempo real. Consultar periodicamente um endpoint de status é uma alternativa se não for necessária uma conexão persistente.

Planeje onde o cliente descobre a contrapressão. O API Gateway pode limitar solicitações recebidas. Um chamador que recebe HTTP 429 pode aguardar e tentar novamente com um limite. Uma fila oferece um lugar separado para reter trabalho aceito até que os processos estejam prontos. Mantenha visíveis para a equipe as métricas de idade da fila e falhas. Uma resposta bem-sucedida da API de upload não prova que a verificação em fila avançou.

## Defina limites para trabalhos em pico e de longa duração

| Trabalho | Opção da AWS | Limite de projeto |
|---|---|---|
| Redimensionar uma miniatura em segundos | Lambda | Escolha memória, tempo limite e simultaneidade com base no trabalho medido |
| Transcodificar um lote que pode levar 100 minutos | Tarefa do Fargate com ECS | Dimensione CPU e memória e observe a conclusão da tarefa |
| Aguardar várias etapas e registrar falhas | Step Functions | Escolha o tipo de fluxo e defina novas tentativas e captura de erros |
| Reter tarefas quando o serviço posterior está saturado | SQS | Acompanhe o atraso e torne o processo seguro para repetições |

Uma invocação sob demanda de Lambda Event Function pode ser executada por até 30 minutos. Lambda Managed Instances também oferece suporte a até 30 minutos para invocações síncronas e até 90 minutos para invocações assíncronas e de mapeamento de origem de eventos elegíveis. Mapeamentos de origem de eventos do Amazon MQ e Amazon DocumentDB são exceções ao limite de 90 minutos. Para funções sob demanda, a memória configurada também determina a alocação de CPU. Teste uma configuração maior de memória em ambiente de treinamento e compare duração e custo de computação para o mesmo conjunto de entradas antes de escolher. O armazenamento temporário pode guardar arquivos intermediários durante o processamento. Grave registros finais e objetos derivados de forma durável para que um ambiente de execução possa ser substituído sem perder estado.

A simultaneidade reservada do Lambda separa uma parcela da simultaneidade da conta para uma função e limita quantas execuções simultâneas ela pode ter. Use-a para proteger um banco de dados ou outra dependência após medir um nível adequado. A simultaneidade provisionada inicializa ambientes antecipadamente para necessidades previsíveis de inicialização e gera custo de capacidade. Se a API precisa de respostas rápidas de status enquanto miniaturas chegam em rajadas, separe em funções distintas com ajustes de simultaneidade diferentes. Confirme cotas da conta e Região antes de configurar reservas.

O Fargate fornece computação para contêineres em serviços como o Amazon ECS. A equipe fornece a imagem e requisitos da tarefa (CPU e memória) e a AWS opera a computação subjacente. Um trabalho contínuo de transcodificação de 100 minutos pode rodar como tarefa ECS porque excede a invocação única mais longa de Event Function descrita acima. Mantenha logs da aplicação e estado do trabalho fora do contêiner. Decida como o chamador sabe que uma tarefa Fargate parou, como resultados intermediários são gravados e quais tarefas com falha podem ser repetidas.

## Adapte o exemplo de nova tentativa limitada do fornecedor

O guia do AWS Step Functions inclui um [exemplo de Retry com MaxDelaySeconds](https://docs.aws.amazon.com/step-functions/latest/dg/concepts-error-handling.html) e um [exemplo otimizado de invocação do Lambda](https://docs.aws.amazon.com/step-functions/latest/dg/connect-lambda.html). Combine esses padrões em um fluxo JSONPath de exemplo. O nome da função e o fluxo de upload são ilustrativos. Conceda a um fluxo real permissão para chamar sua função Lambda específica e verifique o contrato de resposta antes da implantação.

```json
{
  "StartAt": "ScanImage",
  "States": {
    "ScanImage": {
      "Type": "Task",
      "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": {
        "FunctionName": "scan-image-training",
        "Payload.$": "$"
      },
      "Retry": [
        {
          "ErrorEquals": ["Lambda.TooManyRequestsException"],
          "IntervalSeconds": 2,
          "MaxAttempts": 3,
          "BackoffRate": 2,
          "MaxDelaySeconds": 5
        }
      ],
      "Catch": [
        {
          "ErrorEquals": ["States.ALL"],
          "ResultPath": "$.scanError",
          "Next": "ProcessingFailed"
        }
      ],
      "End": true
    },
    "ProcessingFailed": {
      "Type": "Fail",
      "Error": "ScanFailed"
    }
  }
}
```

Se o Lambda limitar a chamada em todas as tentativas, as esperas antes de tentar novamente são dois, quatro e cinco segundos. O orçamento de novas tentativas é de três tentativas adicionais após a invocação inicial. Quando esgotadas, o bloco Catch armazena a saída de erro em `scanError` em uma entrada de objeto e transfere o controle para `ProcessingFailed`. Uma resposta bem-sucedida encerra este exemplo. No sistema completo, conecte esse resultado a uma etapa que decida o que fazer com a análise e defina o status correspondente. Uma imagem malformada que sempre falhará na validação é diferente de limitação temporária. Novas tentativas extras em uma falha permanente consomem tempo sem recuperar a tarefa.

Para verificar a definição sem criar uma máquina de estados, salve o JSON como `photo-scan.asl.json` e use o [comando de validação documentado](https://docs.aws.amazon.com/cli/latest/reference/stepfunctions/validate-state-machine-definition.html). Use credenciais configuradas da AWS CLI v2 em seu ambiente isolado e sua Região.

```bash
aws stepfunctions validate-state-machine-definition --region eu-west-1 \
  --type STANDARD --definition file://photo-scan.asl.json \
  --severity WARNING
```

Inspecione o resultado e as mensagens de diagnóstico. Um resultado `OK` ainda pode conter avisos. Uma validação sintática bem-sucedida não testa a função de execução, a função real nem sua resposta. Em um exercício isolado, teste o resultado bem-sucedido e uma falha temporária controlada. Confirme que eventos duplicados de um upload não publicam vários registros. Use o mesmo ID de upload em cada etapa para que uma nova tentativa identifique qualquer operação concluída.

Use um objeto de treinamento conhecido e registre quando a API aceita o upload, quando a primeira tarefa do fluxo inicia e quando a aplicação mostra o status final. Durante o exercício de falha, mantenha o ID de upload de entrada, nome do erro e tempo das tentativas. Isso permite distinguir um atraso na fila de atrasos por novas tentativas após o início do fluxo. Se o operador repetir a tarefa, reutilize seu ID e garanta que uma miniatura ou metadado concluído seja reconhecido. Por exemplo, uma miniatura pode usar uma chave baseada na versão do objeto de entrada e dimensões selecionadas. Confirme que a nova tentativa não sobrescreve uma saída mais recente quando um usuário enviou imagem substituta.

O exemplo captura erros tratáveis no nível da tarefa. Revise as regras documentadas de correspondência de erros antes de usar `States.ALL` como fallback geral. Mantenha um alarme para execuções que terminam sem gravar um status final da aplicação.

## Escolha um tipo de fluxo conforme o processo de negócio

O Step Functions Standard oferece histórico durável de execução, suporta fluxos de até um ano e pode aguardar atividades como uma revisão. A execução do fluxo Standard tem semântica exactly-once, enquanto novas tentativas configuradas podem invocar uma tarefa novamente de propósito. Projete operações externas capazes de reconhecer trabalho repetido. Fluxos Express duram até cinco minutos. Express assíncrono fornece execução at-least-once. Express síncrono fornece execução at-most-once. Seus requisitos de novas tentativas, logs e integração merecem verificação separada antes de trocar o tipo de fluxo. Escolha o tipo conforme duração máxima, padrão de integração e efeito de negócio da repetição.

:::exam-lens Associe processamento, orquestração e admissão a requisitos distintos
Uma solicitação pode retornar enquanto o trabalho posterior continua. Uma função Lambda executa uma tarefa, o Step Functions coordena etapas e uma fila armazena trabalho. Uma tarefa que não cabe no limite de tempo do Lambda precisa de um ambiente compatível com sua duração. Quando uma pergunta exigir novas tentativas confiáveis, verifique o que uma repetição faria com dados já gravados.
:::
