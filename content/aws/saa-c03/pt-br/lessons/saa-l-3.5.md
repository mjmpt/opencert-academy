---
id: saa-l-3.5
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.5]
lang: pt-br
title: "Ingestão de dados e streaming: Kinesis, Firehose, MSK e padrões de ingestão"
summary: "Escolha um padrão de ingestão, dimensione um stream por taxa de registros e bytes e trate um lote de produtor parcialmente bem-sucedido."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
    title: "What is Amazon Kinesis Data Streams?"
    checked: 2026-12-23
    expect: ["data streams", "shard"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/service-sizes-and-limits.html
    title: "Amazon Kinesis Data Streams quotas and limits"
    checked: 2026-12-23
    expect: ["1,000 records/sec", "10 mib"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/developing-producers-with-sdk.html
    title: "Develop Kinesis Data Streams producers"
    checked: 2026-12-23
    expect: ["failedrecordcount", "partition key"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/kinesis/put-records.html
    title: "AWS CLI reference: kinesis put-records"
    checked: 2026-12-23
    expect: ["raw-in-base64-out", "partitionkey"]
  - url: https://docs.aws.amazon.com/firehose/latest/dev/what-is-this-service.html
    title: "What is Amazon Data Firehose?"
    checked: 2026-12-23
    expect: ["apache iceberg", "deliver"]
  - url: https://docs.aws.amazon.com/msk/latest/developerguide/what-is-msk.html
    title: "What is Amazon MSK?"
    checked: 2026-12-23
    expect: ["apache kafka", "msk serverless"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Leituras de medidores sobrecarregam o banco no início de cada minuto
Dois milhões de medidores enviam leituras por minuto. Uma empresa precisa gerar alertas em segundos e manter uma cópia durável para análises posteriores. Hoje, cada solicitação abre uma conexão com um banco de dados relacional. Os workers ficam lentos quando muitos dispositivos informam os dados ao mesmo tempo. O chamado pede consumidores independentes para alertas e arquivamento, uma forma de reproduzir o trabalho ausente e capacidade suficiente tanto para a quantidade de registros quanto para o volume de dados.
:::

## Decida quem lê o evento e quando ele precisa chegar

Uma carga em lote pode aceitar uma exportação diária e processar um arquivo completo. Uma carga de streaming precisa agir enquanto os eventos chegam. Defina objetivos separados para o prazo do alerta e o destino de arquivamento. O sistema de alertas talvez precise analisar cada leitura em segundos. Um job de entrega ao S3 pode agrupar vários eventos em objetos maiores se os analistas puderem esperar o buffer. Armazene o ID do dispositivo, o ID do evento e o horário registrado pelo dispositivo para que os consumidores detectem repetições e tratem eventos atrasados.

| Requisito | Serviço ou padrão | O que verificar |
|---|---|---|
| Vários consumidores precisam de replay e checkpoints independentes | Kinesis Data Streams ou Amazon MSK | Cada consumidor retoma a leitura dentro do período de retenção configurado |
| Produtores e consumidores existentes usam APIs Kafka | Amazon MSK | Chaves de mensagem, plano de tópico e partição, comportamento do consumer group e compatibilidade do cliente |
| Entregar dados de um stream com buffer a um destino S3 | Amazon Data Firehose | Tempos de entrega, resultados da conversão de formato e registros de falha na entrega |
| Juntar leituras a limites e calcular uma janela móvel | Um consumidor de processamento de stream, como Managed Service for Apache Flink | Saída para leituras atrasadas e duplicadas e regras de atraso da janela |
| Atribuir uma unidade de trabalho a um entre vários workers | Amazon SQS | Confirmação e processamento seguro diante de repetições |

O Kinesis Data Streams retém dados para que consumidores independentes possam lê-los durante o período de retenção. Verifique se os consumidores compartilham a capacidade de leitura ou se usam enhanced fan-out, com capacidade e custo próprios. O Amazon MSK preserva o protocolo Kafka e seu ecossistema para aplicativos existentes. Os offsets de consumer groups fazem parte do modelo de replay. O Amazon Data Firehose oferece entrega gerenciada a destinos compatíveis e pode transformar ou converter dados em formatos suportados. Mantenha o stream ou outra fonte autoritativa para consumidores do aplicativo que precisem de replay independente. O buffer de entrega do Firehose tem temporização diferente da leitura direta do stream por um consumidor sensível à latência.

## Dimensione os dois limites de throughput e verifique a distribuição

Dois milhões de registros por minuto equivalem a cerca de 33.333 registros por segundo se os envios forem distribuídos uniformemente. Com 500 bytes por registro, isso representa cerca de 16,7 milhões de bytes por segundo. No modo provisionado, cada shard aceita até 1.000 registros por segundo ou 1 MB por segundo em gravações. O limite de registros exige pelo menos 34 shards, embora cerca de 17 shards bastassem apenas para o cálculo de bytes por segundo em unidades decimais. Esse é um limite inferior, antes da capacidade para picos, tentativas repetidas ou chaves de partição desiguais. No início do minuto, se chegar o dobro da taxa média de registros e o volume de dados crescer na mesma proporção, a estimativa sobe para 67 shards considerando somente o limite de registros.

Uma partition key baseada no identificador do dispositivo oferece muitos valores de chave distintos. Confira a distribuição de tráfego observada. Um único dispositivo que envie dados com frequência excepcional ainda pode concentrar demanda excessiva em seu shard. Use um identificador correspondente para associar eventos que precisem de processamento relacionado e mantenha um timestamp do evento ou uma sequência por dispositivo para o consumidor reconhecer chegadas fora de ordem. A AWS documenta até 10 MiB de payload por registro individual do Kinesis Data Streams e descreve o suporte a registros grandes como capacidade de burst. Use os limites sustentados de gravação e a distribuição real de tamanho dos registros para decidir como transportar amostras maiores. A capacidade on-demand muda o modelo de gestão, mas ainda é preciso considerar quotas, chaves quentes e crescimento esperado do tráfego.

Ao medir capacidade, registre a taxa média e o maior pico curto. Um serviço que coleta 33.333 leituras por segundo em média ainda pode receber um lote muito maior quando os dispositivos se alinham no mesmo instante. Se a frota permitir, distribua os horários de envio e compare o pico resultante. Mantenha capacidade livre para que um consumidor recupere o backlog. Registre separadamente o throttling e a idade da leitura mais antiga ainda não processada. Assim, um aumento de capacidade no caminho de gravação não esconde um aplicativo de alertas lento.

## Execute o exemplo em lote do fornecedor com registros de treinamento

O [exemplo de PutRecords na AWS CLI para Kinesis](https://docs.aws.amazon.com/cli/latest/reference/kinesis/put-records.html#examples) envia registros com partition keys diferentes em uma chamada. Esta adaptação usa um stream já criado pelo aluno em um sandbox e dois eventos descartáveis de medidores. Substitua o nome ilustrativo do stream e a Região. A opção de entrada bruta permite que o contêiner JSON transporte cada registro como uma string que a CLI envia como dados binários.

```bash
aws kinesis put-records --region eu-west-1 --stream-name meter-training \
  --cli-binary-format raw-in-base64-out \
  --records '[{"Data":"{\"eventId\":\"E-001\",\"kwh\":1.82}","PartitionKey":"meter-4417"},{"Data":"{\"eventId\":\"E-002\",\"kwh\":2.04}","PartitionKey":"meter-7025"}]'
```

O [guia de produtores da AWS](https://docs.aws.amazon.com/streams/latest/dev/developing-producers-with-sdk.html) mostra um lote com uma combinação de registros bem-sucedidos e com falha. Esta saída simulada usa a mesma estrutura de resposta. A primeira entrada foi aceita. A segunda retornou um erro de throughput do shard. A ordem da resposta permite que o cliente associe cada resultado à entrada original.

```json
{
  "FailedRecordCount": 1,
  "Records": [
    {"SequenceNumber": "21269319989900637946712965403778482371", "ShardId": "shardId-000000000001"},
    {"ErrorCode": "ProvisionedThroughputExceededException", "ErrorMessage": "Write capacity exceeded"}
  ]
}
```

Tente novamente somente a entrada com falha, depois do backoff aplicável, preservando seu ID de evento. Reenviar o lote inteiro pode duplicar registros já aceitos. Se o cliente perder a resposta inteira, o resultado pode ser incerto. Por isso, os consumidores devem processar com segurança diante de repetições, usando o ID do evento. Um registro posterior que teve êxito pode chegar ao stream antes da nova tentativa de um registro anterior. Use um desenho de ordenação adequado aos requisitos que não toleram essa reordenação.

```oca-lab
{
  "id": "saa-l-3-5-batch-retry",
  "type": "branch",
  "title": "Trate um lote do Kinesis parcialmente bem-sucedido",
  "prompt": "O exemplo da AWS CLI retorna um número de sequência e um erro de throughput. Decida o que enviar em seguida e como o consumidor deve tratar repetições.",
  "trademark": "Amazon Kinesis e AWS são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. OpenCert Academy não é afiliada à AWS.",
  "start": "response",
  "nodes": {
    "response": {
      "prompt": "E-001 teve êxito e E-002 retornou um erro de throughput. O que você envia agora?",
      "choices": [
        {"label":"Tentar E-002 novamente com o mesmo ID de evento após o backoff","verdict":"best","explain":"A resposta identifica a entrada que falhou. Mantenha o ID do evento igual entre as tentativas.","next":"duplicate"},
        {"label":"Reenviar os dois eventos imediatamente","verdict":"avoid","explain":"O evento aceito pode ser entregue de novo e as tentativas imediatas podem aumentar a pressão.","next":"response"}
      ]
    },
    "duplicate": {
      "prompt": "Um consumidor recebe E-002 duas vezes depois de uma interrupção de rede. Como deve aplicar o efeito?",
      "choices": [
        {"label":"Comparar E-002 com o registro durável de processamento","verdict":"best","explain":"Um ID de evento estável permite que o consumidor detecte uma entrega repetida antes de gravar outro resultado."},
        {"label":"Tratar a segunda entrega como outra leitura do medidor","verdict":"avoid","explain":"A entrega repetida pode ser uma nova tentativa do evento original. Confira o ID antes de aplicá-lo.","next":"duplicate"}
      ]
    }
  }
}
```

## Observe os dois caminhos de consumidores durante o pico

Registre os registros do produtor limitados por throttling, a idade dos dados em cada consumidor de alertas e os dados mais antigos que ainda precisam ser arquivados. Uma operação bem-sucedida do produtor não garante que os dois destinos processaram o registro. Entregue uma janela de teste com IDs conhecidos pelo pipeline. Compare os alertas com leituras esperadas fora do intervalo e conte os IDs esperados no destino de arquivo. Reexecute um subconjunto a partir de uma posição salva do consumidor, evitando alertas duplicados. Inclua uma leitura depois da janela de horário do evento e confirme que o aplicativo a trata conforme a política acordada.

Limite o acesso às operações de produtor e consumidor necessárias. Inclua um estado durável do evento ou uma reconciliação downstream se um destino puder rejeitar um registro depois do sucesso upstream. Defina metas de retenção e recuperação para que a equipe consiga acompanhar o backlog dentro da janela de replay disponível. Registre separadamente o tempo até o alerta, o tempo até o objeto arquivado e os resultados do replay.

Use um conjunto de treinamento com uma leitura dentro do intervalo, outra acima do limite de alerta e um evento duplicado. Se o teste de limite gerar um alerta e o arquivo contiver dois IDs de evento distintos, confirme que eles correspondem às leituras esperadas. Repita com uma entrada atrasada de propósito. Documente se ela atualiza uma janela calculada anteriormente ou vai para um processo separado de registros atrasados.

:::exam-lens Verifique replay, entrega e capacidade separadamente
Use um stream retido quando os consumidores precisarem de checkpoints e replay. Use Firehose quando a tarefa for automatizar a entrega a um destino compatível. Dimensione um stream provisionado pela taxa de registros e de bytes por segundo, depois verifique assimetria e picos. Inspecione o resultado de cada entrada em uma gravação em lote.
:::
