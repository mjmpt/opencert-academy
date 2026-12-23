---
id: saa-l-2.1b
exam: saa-c03
lang: pt-br
title: "Arquiteturas sem servidor: Lambda, Fargate, API Gateway e Step Functions"
summary: "Decida quando usar computação sem servidor e projete APIs e fluxos de trabalho com Lambda, API Gateway e Step Functions."
---

## Cenário

Uma startup desenvolve o backend de um aplicativo de compartilhamento de fotos. O tráfego é irregular: quase nada à noite e grandes picos depois dos e-mails de marketing. A equipe de quatro pessoas não tem profissionais de operações. As fotos enviadas precisam ser redimensionadas, verificadas e indexadas, e o fluxo de cadastro de novos usuários tem várias etapas que podem falhar e precisam de novas tentativas. A equipe quer não ter servidores para aplicar patches, custos que acompanhem o uso e um projeto que escale sem planejamento de capacidade.

## O que você precisa saber

### O que significa sem servidor

Um serviço sem servidor não tem servidores para você provisionar ou aplicar patches, escala automaticamente conforme a demanda, tem alta disponibilidade integrada e cobra pelo uso, e não pela capacidade ociosa. Os principais blocos de construção sem servidor na AWS são Lambda (computação), Fargate (contêineres), API Gateway (APIs), Step Functions (fluxos de trabalho), DynamoDB, S3, SQS, SNS, EventBridge e Aurora Serverless.

### AWS Lambda

O Lambda executa o seu código em resposta a eventos, em funções. Propriedades principais:

- **Gatilhos**: eventos do S3, API Gateway, SQS, SNS, EventBridge, DynamoDB Streams, Kinesis e outros.
- **Configuração**: memória de 128 MB a 10.240 MB. A CPU é alocada proporcionalmente à memória, então uma função limitada por CPU costuma ser mais rápida e às vezes mais barata com mais memória. As Lambda Event Functions sob demanda podem executar por até 30 minutos por invocação. No Lambda Managed Instances, invocações assíncronas e de mapeamentos de origem de eventos elegíveis podem durar até 90 minutos. Armazenamento efêmero de até 10.240 MB em `/tmp`.
- **Concorrência**: cada requisição simultânea precisa de um ambiente de execução. Uma conta tem uma cota padrão de concorrência regional (1.000 por Região, que pode ser aumentada). A **concorrência reservada** garante e limita a parcela de uma função. A **concorrência provisionada** mantém ambientes inicializados para eliminar a latência de partida a frio.
- **Partidas a frio** (cold starts): a primeira requisição em um novo ambiente paga um atraso de inicialização. Reduza-o com pacotes menores, runtimes mais leves, concorrência provisionada ou SnapStart nos runtimes compatíveis.
- **Tipos de invocação**: síncrona (o API Gateway espera), assíncrona (S3 e SNS, com novas tentativas e uma DLQ ou destino em caso de falha) e mapeamento de fonte de evento (o Lambda faz polling no SQS, Kinesis e DynamoDB Streams).
- **Acesso à VPC**: uma função pode se conectar a sub-redes privadas para alcançar um banco RDS. Use o RDS Proxy para evitar esgotar as conexões com o banco.
- **Camadas e imagens de contêiner** empacotam as dependências. As funções Lambda não mantêm estado, então o estado fica no DynamoDB, no S3 ou no ElastiCache.

O Lambda se adapta a trabalhos curtos, orientados a eventos e com picos. Para processos que precisam rodar continuamente por mais tempo, compare o limite do modo de invocação com o tempo de execução de uma tarefa no Fargate.

### AWS Fargate

O Fargate é um mecanismo de computação sem servidor para contêineres no ECS e no EKS. Você define CPU e memória por tarefa ou pod, e a AWS a executa sem que você gerencie instâncias EC2. Ele serve para serviços de longa duração, tarefas além dos limites do Lambda e equipes que já usam contêineres.

### Amazon API Gateway

O API Gateway cria, publica e protege APIs em qualquer escala.

| Tipo | Uso |
|---|---|
| API REST | Conjunto completo de recursos: chaves de API, planos de uso, validação de requisições, cache, WAF, políticas de recurso, APIs privadas |
| API HTTP | Menor custo e latência, autorizadores JWT, recursos mais simples |
| API WebSocket | Comunicação bidirecional, chat e painéis ao vivo |

Ele se integra com Lambda, backends HTTP, outros serviços da AWS e recursos de VPC por meio de links de VPC. Recursos a conhecer: limitação de taxa (limite padrão por conta, com ajustes por estágio e por método), um **cache** de respostas para APIs REST, estágios e implantações canário, autorizadores (IAM, Cognito, Lambda) e transformação de requisições e respostas. O API Gateway devolve HTTP 429 quando há limitação.

### AWS Step Functions

O Step Functions orquestra fluxos de trabalho como **máquinas de estados** definidas na Amazon States Language. Os estados incluem Task, Choice, Parallel, Map, Wait, Pass, Succeed e Fail. Novas tentativas (retry) e captura de erros (catch) integradas, tratamento de erros e histórico visual de execução eliminam a necessidade de código de coordenação personalizado. Existem dois tipos de fluxo de trabalho:

| Tipo | Duração | Uso típico |
|---|---|---|
| Standard | Até um ano, com execução exatamente uma vez | Processos de negócio de longa duração, aprovação humana |
| Express | Até cinco minutos, pelo menos uma vez, taxas muito altas | Processamento de dados em streaming, IoT, tratamento de eventos de alto volume |

O Step Functions se integra diretamente com mais de 200 serviços da AWS, então muitas etapas não precisam de código Lambda. Use-o em vez de encadear funções Lambda que chamam umas às outras, o que cria acoplamento e esconde falhas.

### Outros blocos gerenciados

O AWS Transfer Family oferece endpoints gerenciados de SFTP, FTPS e FTP apoiados por S3 ou EFS, então uma integração legada com parceiros não precisa de servidor. O Amazon Cognito cuida do login. O AWS AppSync oferece GraphQL gerenciado. Escolher **serviços gerenciados específicos para a finalidade** elimina trabalho operacional: use o DynamoDB em vez de um armazenamento chave-valor autogerenciado, e o SQS em vez de um broker que você mesmo opera.

## Como funciona na prática

Pipeline de fotos:

1. O aplicativo móvel envia uma foto para o S3 com uma URL pré-assinada.
2. O evento do S3 invoca uma função Lambda que cria miniaturas (memória definida como 1.024 MB após os testes).
3. Um fluxo de trabalho Standard do Step Functions é executado: verifica a imagem com o Amazon Rekognition, ramifica o resultado com um estado Choice, grava os metadados no DynamoDB e notifica o usuário pelo SNS. Cada tarefa tem uma nova tentativa com recuo exponencial e um Catch que encaminha para um manipulador de falhas.
4. O API Gateway (API HTTP com um autorizador JWT do Cognito) expõe a lista de fotos a partir de uma função Lambda que lê o DynamoDB.
5. Uma concorrência reservada de 200 na função de miniaturas protege o banco e as outras funções contra uma enxurrada de requisições.

Um trecho de uma máquina de estados com nova tentativa:

```json
{
  "StartAt": "ScanImage",
  "States": {
    "ScanImage": {
      "Type": "Task",
      "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": { "FunctionName": "scan-image", "Payload.$": "$" },
      "Retry": [{ "ErrorEquals": ["States.TaskFailed"], "IntervalSeconds": 2, "MaxAttempts": 3, "BackoffRate": 2 }],
      "Catch": [{ "ErrorEquals": ["States.ALL"], "Next": "NotifyFailure" }],
      "Next": "SaveMetadata"
    },
    "SaveMetadata": { "Type": "Succeed" },
    "NotifyFailure": { "Type": "Fail" }
  }
}
```

Defina memória e tempo limite pela CLI:

```bash
aws lambda update-function-configuration --function-name thumbnailer --memory-size 1024 --timeout 60
```

## Armadilhas comuns

- **Usar Lambda para um trabalho que roda por uma hora.** Confira o limite de tempo do modo de invocação antes de atribuir um trabalho longo. Considere Fargate ou Batch quando ele exceder esse limite.
- **Deixar o Lambda escalar contra um banco de dados.** Milhares de conexões simultâneas podem sobrecarregar o RDS. Use o RDS Proxy ou a concorrência reservada.
- **Guardar estado dentro da função.** Os ambientes são reutilizados ou descartados quando a AWS quiser. Use DynamoDB ou S3.
- **Encadear funções com chamadas diretas.** Use Step Functions ou filas.
- **Tratar chaves de API como autenticação.** Use autorizadores.
- **Ignorar as partidas a frio em caminhos sensíveis à latência.** Use concorrência provisionada ou outro modelo de computação.

## Foco do exame

- Decida quando o modelo sem servidor se encaixa e quando contêineres ou instâncias se encaixam melhor.
- Dimensione o Lambda com memória, tempo limite e concorrência, e conheça os seus limites.
- Escolha o tipo de API do API Gateway e um método de autorização.
- Escolha o Step Functions para orquestração, com Standard versus Express.
- Use o Transfer Family e outros serviços gerenciados em vez de servidores autogerenciados.

## Resumo

- Serviços sem servidor escalam automaticamente, não precisam de patches e cobram pelo uso.
- O Lambda executa código curto e orientado a eventos: até 30 minutos por invocação sob demanda, até 10.240 MB, com controles de concorrência.
- O Fargate executa contêineres sem servidores e não tem limite de tempo curto.
- O API Gateway publica APIs REST, HTTP e WebSocket com limitação de taxa, cache e autorizadores.
- O Step Functions coordena etapas com novas tentativas e tratamento de erros.
- Use serviços gerenciados e específicos para a finalidade para reduzir a operação.
