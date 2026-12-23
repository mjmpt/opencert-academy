---
id: saa-l-3.2b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.2]
lang: pt-br
title: "Computação em lote, big data e orientada a eventos: dimensionamento Lambda, AWS Batch, EMR e Fargate"
summary: "Escolha um modelo de computação AWS para processamento de eventos, agendamento de lotes ou análise distribuída, e meça prazo e throughput."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lambda/latest/dg/gettingstarted-limits.html
    title: "Lambda quotas"
    checked: 2026-12-23
    expect: ["30 minutes", "90 minutes", "10,240 mb"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-managed-instances-best-practices.html
    title: "Best practices for Lambda Managed Instances"
    checked: 2026-12-23
    expect: ["90 minutes", "synchronous invocations"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-memory.html
    title: "Configuring Lambda function memory"
    checked: 2026-12-23
    expect: ["10,240", "128 mb"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_lambda_code_examples.html
    title: "Lambda examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-function-configuration", "get-function-concurrency"]
  - url: https://docs.aws.amazon.com/batch/latest/userguide/what-is-batch.html
    title: "What is AWS Batch?"
    checked: 2026-12-23
    expect: ["batch", "fully managed"]
  - url: https://docs.aws.amazon.com/batch/latest/userguide/compute_environments.html
    title: "Compute environments for AWS Batch"
    checked: 2026-12-23
    expect: ["job queues", "compute environments"]
  - url: https://docs.aws.amazon.com/batch/latest/userguide/job_timeouts.html
    title: "AWS Batch job timeouts"
    checked: 2026-12-23
    expect: ["timeout", "fargate"]
  - url: https://docs.aws.amazon.com/emr/latest/EMR-Serverless-UserGuide/emr-serverless.html
    title: "What is Amazon EMR Serverless?"
    checked: 2026-12-23
    expect: ["spark", "hive"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS"
    checked: 2026-12-23
    expect: ["fargate", "task definition"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Três cargas de mídia compartilham um prazo
Uma empresa de mídia recebe clipes o dia todo e publica um relatório de qualidade a cada manhã. Cada clipe novo precisa de uma verificação leve de metadados. A transcodificação completa pode levar mais de uma hora por entrada e precisa terminar antes da publicação. A equipe de relatórios agrega vários dias de registros de eventos com Spark. A equipe quer minimizar o trabalho de infraestrutura, identificar qual arquivo falhou e reproduzir as hipóteses de capacidade por trás do prazo prometido.
:::

## Meça o formato do trabalho antes de escolher a computação

| Requisito | Opção de computação | Consideração principal de dimensionamento |
|---|---|---|
| Validar metadados de cada upload quando os eventos chegam | AWS Lambda Event Functions | Duração da invocação, memória, concorrência e comportamento da origem de eventos |
| Agendar vários jobs de contêiner relacionados com políticas de retry e fila | AWS Batch | Ordem da fila, capacidade do ambiente de computação, vCPU e memória por job e prazo |
| Executar uma tarefa de contêiner longa e independente | Amazon ECS com AWS Fargate | CPU e memória da task, tempo de inicialização, estado no aplicativo e necessidade de scheduler externo |
| Executar uma agregação Spark distribuída existente | Amazon EMR Serverless | Workers, tarefas paralelas, posicionamento dos dados e custo de inicialização e spill |

Para a verificação de metadados, use uma função Lambda pequena com uma origem de eventos adequada à carga. Registre a chave e a versão do objeto de entrada como identificador, para que o consumidor reconheça um resultado anterior. Se um arquivo estiver malformado, o estado do job deve identificá-lo. Uma onda repentina de uploads ainda pode criar backlog de eventos. Em um fluxo assíncrono, monitore idade e erros da fila ou do caminho de eventos, em vez de usar a quantidade de uploads confirmados como métrica de processamento.

Uma Lambda Event Function On-Demand permite até 30 minutos por invocação. Lambda Managed Instances permite até 30 minutos para chamadas síncronas e até 90 minutos para chamadas assíncronas elegíveis e chamadas de event source mapping. O guia de Lambda Managed Instances documenta exceções para event source mappings do Amazon MQ e Amazon DocumentDB. O caller síncrono pode ter um limite menor de espera; portanto, o timeout da função não determina o timeout da solicitação completa. Para uma tarefa de transcodificação sustentada que leva 100 minutos ininterruptos, escolha um caminho baseado em contêiner. Para trabalho elegível abaixo de 90 minutos, compare o custo e o modelo operacional de Managed Instances com os requisitos de duração da tarefa, runtime e tratamento de eventos.

## Inspecione uma versão implantada antes de ajustar memória

O [exemplo da AWS CLI para get-function-configuration](https://docs.aws.amazon.com/cli/latest/userguide/cli_lambda_code_examples.html) inspeciona uma versão publicada adicionando seu número ao nome da função. Esta versão somente leitura adapta o exemplo à função de metadados de mídia e seleciona somente configurações de runtime, memória e timeout. Use um profile de sandbox configurado e substitua a Região e uma versão publicada de treinamento. A projeção evita exibir as configurações de ambiente da função na saída.

```bash
aws lambda get-function-configuration --region eu-west-1 \
  --function-name 'clip-metadata-training:2' \
  --query '{Version:Version,Runtime:Runtime,MemoryMB:MemorySize,TimeoutSeconds:Timeout}' \
  --output json
```

A versão importa porque a configuração candidata pode estar em uma nova versão publicada enquanto a origem de eventos de produção ainda invoca a versão anterior ou aponta para um alias. Registre o destino da origem de eventos e a versão realmente executada no exercício. Um timeout configurado é um limite superior. Use a duração observada para avaliar o efeito do dimensionamento de memória.

Para Lambda On-Demand, a CPU é alocada proporcionalmente à memória. Suponha que uma execução de treinamento com o mesmo conjunto de entradas leve 1,2 segundo com 512 MB e 0,5 segundo com 1.024 MB. Em unidades simplificadas de memória-duração, a primeira configuração usa cerca de 0,6 GB-segundo e a segunda cerca de 0,5 GB-segundo. As cobranças reais podem incluir fatores adicionais. Compare a memória configurada e a duração faturada em arquivos representativos. Inclua casos de teste para a entrada maior e erros de dependências lentas. Ajustar memória para uma carga que espera uma API downstream pode dar menos ganho de velocidade que ajustar uma transformação limitada por CPU.

Use a concorrência para calcular uma estimativa inicial. Se a função recebe 200 solicitações por segundo e cada execução dura em média meio segundo, sob essas hipóteses a carga estável precisa de cerca de 100 execuções concorrentes. Adicione folga para variação e verifique se o armazenamento de metadados downstream suporta o tráfego. Se reserved concurrency limitar a função a 80, parte do trabalho pode sofrer throttling ou ficar em buffer, dependendo da invocação e da configuração da fila. Meça a idade da fila e a taxa de conclusão além da concorrência.

## Defina a fila em lote e as evidências de conclusão

AWS Batch agenda jobs. Uma job definition descreve requisitos, como a imagem de contêiner e os recursos necessários. Uma job queue encaminha jobs enviados ao compute environment associado. Selecione capacidade compatível, como EC2 ou Fargate, de acordo com o tipo de job, o orçamento operacional e a necessidade de controlar as opções de instância. Use filas separadas quando as prioridades de agendamento para publicação e reprocessamento de baixa prioridade forem diferentes. Confira a capacidade máxima e garanta que jobs dimensionados de forma restrita caibam nos recursos de computação disponíveis.

Meça separadamente o tempo de espera por capacidade e o tempo de processamento. Um job pode perder o prazo mesmo com a função de computação saudável se a inicialização ou a espera na fila consumir a maior parte da janela. Suponha que o último upload chegue às 03:00 e a publicação ocorra às 06:00. Uma espera de 15 minutos, 100 minutos de processamento e 20 minutos de verificação consomem 135 minutos, restando 45 minutos para recuperação. Uma execução completa de novo pode perder o prazo. Armazene checkpoints recuperáveis ou particione o trabalho se o encoder oferecer suporte. Uma nova tentativa bem-sucedida deve evitar publicar um asset parcial ou duplicado.

Se cada encoder precisa de quatro vCPUs e a fila precisa executar doze encoders simultaneamente, o plano de computação precisa disponibilizar pelo menos 48 vCPUs para esses jobs. Essa estimativa também pressupõe que os workers selecionados atendam à memória por job e que o armazenamento de saída aceite gravações concorrentes. Monitore a quantidade de encoders na fila e em execução, além do tempo de espera do job mais antigo. Use essas observações para distinguir um limite de capacidade de uma entrada excepcionalmente grande e lenta.

Configure timeout e retries do job com base no comportamento documentado. O [guia de timeout do AWS Batch](https://docs.aws.amazon.com/batch/latest/userguide/job_timeouts.html) diferencia uma tentativa com falha que pode ser repetida pela política de um job que o AWS Batch encerra por exceder o timeout, o qual não é repetido. Não se deve esperar que jobs em Fargate durem mais de 14 dias. Os jobs de mídia são mais curtos, mas a equipe ainda precisa medir explicitamente o cancelamento, as novas tentativas e a limpeza de saídas intermediárias.

## Comprove o resultado Spark independentemente da prontidão da computação

EMR Serverless fornece runtime para frameworks compatíveis, como Spark e Hive, sem um cluster que a equipe precise operar. Para o relatório de qualidade, mapeie o aplicativo Spark às entradas no S3, às permissões de execução e ao formato de saída. Particionar a entrada por data pode limitar o trabalho quando o job lê somente os últimos dias. O desempenho ainda pode depender do layout e da assimetria dos dados. Um estado de job bem-sucedido indica que a consulta terminou sem erro. Confira contagens de linhas e uma agregação de referência de um conjunto de dados pequeno e controlado para verificar o resultado.

A equipe pode então registrar a distribuição de duração das verificações de metadados, os jobs Batch mais longos e antigos e a saída e horário de término do job Spark. Execute um exercício com entradas atrasadas e pressão de capacidade. Confirme se o desenho ainda cumpre o prazo de publicação ou se deve aplicar um cutoff acordado. Compare a opção de computação com o fator limitante medido em cada carga.

:::exam-lens Associe duração de execução, empacotamento e agendamento
Lambda atende ao processamento orientado a eventos que cabe nos limites de invocação e caller. Fargate fornece computação para contêineres, e Batch acrescenta agendamento e filas de jobs. EMR Serverless se encaixa em análise distribuída com frameworks compatíveis. Verifique o prazo usando espera na fila, inicialização, processamento e validação.
:::
