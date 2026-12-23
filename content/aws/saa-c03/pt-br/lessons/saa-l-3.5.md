---
id: saa-l-3.5
exam: saa-c03
lang: pt-br
title: "Ingestão e streaming de dados: Kinesis, Firehose, MSK e padrões de ingestão"
summary: "Selecione serviços de streaming e de ingestão com base na frequência, no volume, na ordenação e nos consumidores, e proteja os pontos de ingestão."
---

## Cenário

Uma empresa de medição inteligente recebe leituras de dois milhões de dispositivos a cada minuto. A equipe de análise quer painéis em poucos segundos, uma cópia de cada registro no S3 para análises posteriores e um alerta quando uma leitura estiver fora da faixa. O projeto atual grava cada leitura diretamente em um banco relacional, que sofre com a carga de pico. Você deve projetar a camada de ingestão.

## O que você precisa saber

### Padrões de ingestão

Escolha o padrão a partir da frequência e do volume dos dados e da rapidez com que eles são necessários:

| Padrão | Frequência | Exemplos | Serviços |
|---|---|---|---|
| Lote | Periódica (por hora, diária) | Exportações de bancos, logs, envio de arquivos | DataSync, Transfer Family, uploads no S3, Glue, DMS |
| Micro-lote ou quase em tempo real | Segundos a minutos | Cliques para um data lake | Data Firehose |
| Streaming (tempo real) | Contínua, abaixo de um segundo | Telemetria de IoT, detecção de fraude, logs | Kinesis Data Streams, MSK |
| Captura de alterações de dados (CDC) | Contínua | Replicação de bancos de dados | DMS, DynamoDB Streams |

Segurança da ingestão: autentique os produtores (IAM, Cognito, X.509 para IoT), criptografe em trânsito e em repouso com o KMS, restrinja os endpoints com endpoints de VPC e políticas de recurso, e aplique o privilégio mínimo a produtores e consumidores.

### Amazon Kinesis Data Streams

O Kinesis Data Streams ingere e armazena registros ordenados para reprocessamento (replay). Um stream é formado por **shards** (no modo provisionado), em que cada shard aceita até 1 MB por segundo ou 1.000 registros por segundo para gravação, e suporta até 2 MB por segundo para leitura. O modo sob demanda escala os shards automaticamente. A **chave de partição** decide o shard, e os registros com a mesma chave permanecem em ordem. A retenção é de 24 horas por padrão e pode ser estendida para 365 dias. Os consumidores leem com a Kinesis Client Library, com mapeamentos de fonte de evento do Lambda ou com o **fan-out aprimorado** (enhanced fan-out), que dá a cada consumidor uma taxa de leitura dedicada. Use-o quando precisar de processamento em tempo real, reprocessamento, vários consumidores independentes e lógica personalizada.

### Amazon Data Firehose

O Firehose (antes chamado Kinesis Data Firehose) é um serviço de entrega totalmente gerenciado. Ele armazena em buffer os dados recebidos por tamanho ou por tempo, opcionalmente os transforma com o Lambda, converte formatos (de JSON para Parquet ou ORC), comprime e entrega ao S3, Redshift, OpenSearch Service, Splunk, tabelas Apache Iceberg e endpoints HTTP. Não há shards para gerenciar, e a entrega é quase em tempo real, com um buffer de segundos a minutos. Use-o para levar dados de streaming para um data lake. Ele não oferece reprocessamento nem consumidores personalizados.

### Amazon Managed Streaming for Apache Kafka

O Amazon MSK executa clusters Apache Kafka (provisionados ou sem servidor). Escolha-o quando você já usa as APIs, os conectores e as ferramentas do Kafka, ou quando precisa de um número muito alto de tópicos e grupos de consumidores com a semântica do Kafka. O MSK Connect executa conectores do Kafka Connect. O Kinesis é mais simples de operar, e o MSK oferece compatibilidade.

### Amazon Managed Service for Apache Flink

O Flink processa streams com SQL, Java e Python para calcular agregações em janelas, junções e detecção de anomalias. Ele lê do Kinesis ou do MSK e grava no S3, no Kinesis, no OpenSearch ou em bancos de dados.

### Comparando os serviços

| Requisito | Escolha |
|---|---|
| Processamento personalizado em tempo real, reprocessamento, vários consumidores | Kinesis Data Streams |
| Carregar dados de streaming no S3 ou no Redshift sem código | Data Firehose |
| Aplicações Kafka existentes | Amazon MSK |
| Análises em janelas sobre streams | Managed Service for Apache Flink |
| Fila de trabalho desacoplada, sem ordenação entre consumidores | SQS |
| Dispositivos IoT com suporte a protocolos e regras | AWS IoT Core |

### Dimensionamento e capacidade

Estime o throughput: registros por segundo multiplicados pelo tamanho do registro. Para a frota de medidores, 2 milhões de dispositivos enviando uma leitura de 500 bytes por minuto são cerca de 33.333 registros por segundo e cerca de 16,7 MB por segundo. No modo provisionado, o limite de 1.000 registros por segundo por shard exige pelo menos 34 shards. O limite de 1 MB por segundo exige 17 pelo volume de dados, mas é preciso atender aos dois. Reserve margem para picos e distribuição desigual de chaves. No modo sob demanda, verifique cotas e chaves que concentram tráfego. Acompanhe `WriteProvisionedThroughputExceeded` e `GetRecords.IteratorAgeMilliseconds` para ver o atraso.

## Como funciona na prática

Projeto para a empresa de medição:

1. Os dispositivos publicam pelo AWS IoT Core. Uma regra do IoT grava cada leitura em um stream de dados do Kinesis (modo sob demanda), com chave pelo ID do dispositivo.
2. Um consumidor Lambda (ou uma aplicação Flink) avalia os limites e publica alertas no SNS.
3. O Data Firehose lê do mesmo stream (como consumidor) e entrega arquivos Parquet no S3, particionados por data, com um buffer de 5 minutos.
4. Um painel lê os agregados que o Flink grava no OpenSearch Service ou no DynamoDB.
5. Todos os produtores e consumidores usam funções do IAM com privilégio mínimo. O stream é criptografado com uma chave gerenciada pelo cliente no KMS. Endpoints de interface de VPC mantêm o tráfego dos consumidores privado.

```bash
aws kinesis create-stream --stream-name meter-readings --stream-mode-details StreamMode=ON_DEMAND
aws kinesis put-record --stream-name meter-readings --partition-key device-4417 --data "$(echo -n '{"kwh":1.82}' | base64)"
```

Resumo da configuração do stream de entrega do Firehose: stream do Kinesis como origem, conversão do formato dos registros para Parquet usando o esquema de uma tabela do Glue, prefixo de destino no S3 `readings/year=!{timestamp:yyyy}/month=!{timestamp:MM}/`, buffer de 128 MB ou 300 segundos, compressão Snappy.

Ao escolher um serviço de ingestão, estime também o custo no volume esperado: o Kinesis Data Streams cobra por shard ou pelo throughput sob demanda, o Firehose pela quantidade de dados ingeridos e processados, e o MSK pelas instâncias de broker e pelo armazenamento. Uma pequena prova de conceito com dados realistas dá números melhores do que um palpite.

## Armadilhas comuns

- **Gravar cada evento diretamente em um banco.** Use um stream ou uma fila para absorver os picos.
- **Chaves de partição ruins.** Chaves de baixa cardinalidade criam shards quentes e limitação de taxa.
- **Usar o Firehose quando você precisa de reprocessamento ou consumidores personalizados.** Use o Data Streams.
- **Dimensionar shards provisionados abaixo do necessário.** Considere picos e chaves desiguais, ou use o modo sob demanda.
- **Ignorar o atraso dos consumidores.** Acompanhe a idade do iterador. Um consumidor lento perde dados quando a retenção expira.
- **Deixar os endpoints de ingestão abertos.** Exija autenticação e criptografia.

## Foco do exame

- Escolha Kinesis Data Streams, Firehose, MSK ou SQS para a ingestão, com base em latência, reprocessamento e consumidores.
- Dimensione os streams a partir do throughput e escolha uma boa chave de partição.
- Escolha o padrão de ingestão: lote, micro-lote, streaming.
- Proteja a ingestão com IAM, KMS e endpoints de VPC.
- Projete uma arquitetura de streaming que leve os dados a um data lake e dê suporte a alertas em tempo real.

## Resumo

- Escolha o padrão de ingestão pela frequência e pelo volume.
- O Kinesis Data Streams armazena registros ordenados para reprocessamento, com vários consumidores.
- O Firehose entrega dados de streaming ao S3, ao Redshift e a outros destinos, com transformação e conversão de formato.
- O MSK oferece Kafka gerenciado. O Flink processa streams.
- Dimensione os shards a partir de registros por segundo e do tamanho do registro, e use chaves de alta cardinalidade.
- Proteja os produtores, os consumidores e os endpoints.
