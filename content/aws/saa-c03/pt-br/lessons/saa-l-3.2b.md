---
id: saa-l-3.2b
exam: saa-c03
lang: pt-br
title: "Computação em lote, big data e orientada a eventos: dimensionamento do Lambda, AWS Batch, EMR e Fargate"
summary: "Escolha computação gerenciada para cargas de lote, análise e eventos, e dimensione o Lambda e os contêineres para atender às metas de desempenho."
---

## Cenário

Uma empresa de análise de marketing tem quatro cargas de trabalho: o processamento noturno de 40.000 arquivos de imagem com um contêiner personalizado, um job Spark sobre vários terabytes de dados de cliques, uma função que redimensiona imagens no upload em menos de um segundo e um serviço de API de execução longa. A equipe hoje roda um grande cluster EC2 24 horas por dia para tudo isso e paga pelo tempo ocioso. Você deve associar cada carga ao serviço de computação gerenciada certo e dimensioná-lo.

## O que você precisa saber

### Escolhendo o modelo de computação

| Formato da carga | Serviço | Por quê |
|---|---|---|
| Curta, disparada por eventos, irregular, até 30 minutos com Event Functions sob demanda | AWS Lambda | Sem servidores, escala por requisição |
| Serviços de contêiner de execução longa | ECS ou EKS no Fargate | Sem gestão de nós, sem limite de tempo |
| Fila de muitos trabalhos independentes, em contêineres ou scripts, com agendadores de lote | AWS Batch | Filas de trabalhos, agendamento e gestão de capacidade |
| Frameworks de big data (Spark, Hive, Presto, Hadoop) | Amazon EMR | Clusters gerenciados, EMR Serverless, EMR no EKS |
| Constante, controle total, hardware especial | EC2 | Máxima flexibilidade |
| Orquestração de etapas entre serviços | Step Functions | Máquinas de estados com novas tentativas |

### Dimensionando o AWS Lambda

O Lambda tem um principal controle de desempenho: a **memória**, de 128 MB a 10.240 MB. O poder de CPU, a largura de banda de rede e (acima de um limite) o número de vCPUs crescem com a memória. Uma função limitada pela CPU costuma rodar mais rápido com mais memória e, como a cobrança é memória multiplicada pela duração, o custo total pode ficar estável ou cair. Encontre o melhor ponto testando várias configurações ou usando o AWS Lambda Power Tuning ou o Compute Optimizer para Lambda. Outras alavancas:

- **Concorrência provisionada** mantém ambientes inicializados prontos, eliminando as partidas a frio em caminhos sensíveis à latência.
- **Concorrência reservada** reserva capacidade para uma função e a limita, protegendo os sistemas a jusante.
- **SnapStart** acelera as partidas a frio nos runtimes compatíveis, retomando a partir de um snapshot.
- **Arquitetura**: arm64 (Graviton) costuma ser mais barato e mais rápido.
- **Inicialização fora do manipulador**: crie clientes do SDK e conexões com o banco uma vez por ambiente.
- **Tempo limite e novas tentativas**: defina o tempo limite um pouco acima da duração esperada. Para invocações assíncronas, configure as tentativas e uma DLQ ou um destino em caso de falha.
- **Tamanho do lote do mapeamento de fonte de evento**: para SQS e Kinesis, lotes maiores melhoram o throughput.

### Fargate e contêineres para desempenho

Os tamanhos de tarefa do Fargate combinam vCPU e memória (por exemplo, 1 vCPU com 2 a 8 GB). Escolha o menor tamanho que atenda à necessidade medida. Use o auto scaling de serviço por CPU, memória ou número de requisições do ALB. O Fargate Spot oferece preços menores para tarefas que podem ser interrompidas. Para GPUs ou tipos específicos de instância, use o ECS sobre capacidade EC2.

### AWS Batch

O Batch executa trabalhos de computação em lote como contêineres sobre capacidade EC2 gerenciada, Spot ou Fargate. Você define uma **definição de trabalho** (imagem do contêiner, vCPU, memória, comando), **filas de trabalhos** com prioridades e **ambientes de computação**. O Batch lança o número certo de instâncias para processar a fila e reduz de volta a zero. **Trabalhos em array** executam milhares de cópias de um trabalho com um índice. Dependências entre trabalhos e a integração com o Step Functions montam pipelines. Ele se encaixa no processamento noturno de imagens: envie 40.000 itens como um trabalho em array e use Spot para economizar.

### Amazon EMR

O EMR oferece frameworks de big data gerenciados, como Apache Spark, Hive, Presto/Trino, Flink e HBase. Opções de implantação: clusters EMR em EC2 (de execução longa ou transitórios), o **EMR Serverless** (envie um job, sem clusters para gerenciar) e o EMR no EKS. Os dados normalmente ficam no S3 (o EMR File System, EMRFS), então os clusters podem ser transitórios: iniciam, processam, gravam os resultados e são encerrados. Use instâncias Spot para os nós de tarefa. Em comparação com o AWS Glue: o Glue é um ETL sem servidor com catálogo de dados, e o EMR dá mais controle sobre o framework e o cluster.

### Computação distribuída na borda

O CloudFront Functions e o Lambda@Edge executam código nos pontos de borda para reescrita de cabeçalhos, redirecionamentos e autorização com latência mínima. As **AWS Local Zones**, a **Wavelength** e o **Outposts** colocam a computação mais perto dos usuários ou dos dados locais. O AWS IoT Greengrass executa funções em dispositivos. Escolha-os quando a latência até o usuário ou a localização dos dados for o requisito principal.

### Desacoplamento para escalonamento independente

Coloque filas entre o produtor e esses serviços de computação, para que cada lado escale sozinho. Uma fila SQS com o Lambda como consumidor escala as funções conforme o backlog. Uma fila SQS com um grupo do Auto Scaling escala instâncias EC2 pelo backlog por instância.

## Como funciona na prática

Para a empresa de análise:

1. Lote de imagens: construa o processador de imagens como um contêiner, registre uma definição de trabalho do Batch (2 vCPU, 4 GB), crie um ambiente de computação baseado em Spot e envie um trabalho em array com 40.000 filhos.
2. Cliques: execute um cluster EMR transitório (ou EMR Serverless) que lê do S3, roda Spark e grava Parquet no S3.
3. Redimensionamento de imagens no upload: evento do S3 para o Lambda com 1.024 MB em arm64, com concorrência reservada para proteger a API a jusante.
4. Serviço de API: serviço ECS no Fargate com ALB e rastreamento de alvo por número de requisições.

```bash
aws batch submit-job --job-name resize-nightly --job-queue spot-queue \
  --job-definition resize:3 --array-properties size=40000
aws lambda update-function-configuration --function-name resizer --memory-size 1024 --architectures arm64
aws emr-serverless start-job-run --application-id 00abc123 --execution-role-arn arn:aws:iam::111122223333:role/emr-job \
  --job-driver '{"sparkSubmit":{"entryPoint":"s3://jobs/clicks.py"}}'
```

Meça a função Lambda em 512, 1.024, 2.048 e 3.008 MB. Se a duração em 2.048 MB for menor que a metade da duração em 1.024 MB, a configuração maior é mais barata e também mais rápida.

## Armadilhas comuns

- **Rodar trabalhos longos no Lambda.** As Lambda Event Functions sob demanda podem executar por até 30 minutos por invocação. No Lambda Managed Instances, invocações assíncronas e de mapeamentos de origem de eventos elegíveis podem durar até 90 minutos. Para trabalhos contínuos mais longos, compare Batch, Fargate ou EMR.
- **Manter a memória padrão de 128 MB.** Ela também limita a CPU. Teste tamanhos maiores.
- **Clusters EMR persistentes para trabalhos noturnos.** Use clusters transitórios ou o EMR Serverless.
- **Esquecer os limites de concorrência.** Uma rajada de eventos pode esgotar a concorrência da conta e limitar outras funções.
- **Ignorar o tratamento de interrupções do Spot.** O Batch faz novas tentativas, mas os trabalhos devem ser idempotentes.
- **Abrir uma conexão com o banco a cada invocação.** Reutilize as conexões ou use o RDS Proxy.

## Foco do exame

- Escolha entre Lambda, Fargate, Batch, EMR e EC2 para uma carga descrita.
- Dimensione a memória do Lambda para atender às metas de desempenho e explique a relação com a CPU.
- Use concorrência provisionada e reservada corretamente.
- Selecione o EMR para Spark e Hadoop, e o Glue para ETL sem servidor.
- Desacople produtores e consumidores com filas, para que cada um escale de forma independente.

## Resumo

- O Lambda serve a trabalhos curtos e orientados a eventos. A memória define a CPU, e mais memória pode sair mais barato por trabalho.
- O Fargate executa contêineres de longa duração sem servidores.
- O Batch enfileira e executa trabalhos em contêineres sobre capacidade gerenciada ou Spot.
- O EMR executa frameworks de big data, de preferência como clusters transitórios ou sem servidor.
- A computação na borda reduz a latência para usuários e dados locais.
- Filas permitem que produtores e computação escalem de forma independente.
