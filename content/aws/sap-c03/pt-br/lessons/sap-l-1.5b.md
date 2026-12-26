---
id: sap-l-1.5b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.5
lang: pt-br
title: 'Padrões de arquitetura de dados: replicação, particionamento e recuperação de armazenamentos'
summary: Multi AZ protege a zona, réplicas escalam as leituras. A replicação assíncrona sempre carrega uma janela de perda de dados. O projeto
  da chave decide se um armazenamento distribuído escala de forma uniforme. Backups respondem a erros lógicos que a replicação copia fielmente.
  Objetivos de recuperação só são reais quando uma restauração foi cronometrada.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Welcome.html
  title: What is Amazon Relational Database Service (AWS)
  checked: 2026-12-10
  expect:
  - relational database service
  - amazon rds
- url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Welcome.html
  title: Amazon Aurora (AWS)
  checked: 2026-12-10
  expect:
  - amazon aurora
  - aurora
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/HowItWorks.html
  title: 'Amazon DynamoDB: How it works (AWS)'
  checked: 2026-12-10
  expect:
  - amazon dynamodb
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/replication.html
  title: Replicating objects (Amazon S3)
  checked: 2026-12-10
  expect:
  - replication
- url: https://docs.aws.amazon.com/aws-backup/latest/devguide/what-is-backup.html
  title: What is AWS Backup (AWS)
  checked: 2026-12-10
  expect:
  - aws backup
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
  title: Managing the lifecycle of objects (Amazon S3)
  checked: 2026-12-10
  expect:
  - lifecycle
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
Um serviço em crescimento armazena pedidos em um banco de dados relacional. Relatórios de fim de mês deixam o checkout lento, uma campanha de marketing satura a primária, e o teste de recuperação de desastres mostra que backups existem, mas ninguém cronometrou uma restauração completa para uma conta limpa. A liderança quer escalonamento de leituras, proteção contra uma falha de zona e uma história de recuperação testada, com limites claros para perda de dados e indisponibilidade. Você precisa de padrões de replicação e recuperação com as garantias exatas de cada um.
:::

## O que você precisa saber

### A replicação de disponibilidade não é escalonamento de leituras

Uma implantação Multi AZ mantém um standby síncrono em outra Availability Zone e faz failover para ele automaticamente, protegendo a disponibilidade dentro da Region enquanto a primária aceita gravações. Os dados são replicados síncronos o bastante para que o standby possa assumir com perda mínima, ao custo de alguma latência de gravação. Uma réplica de leitura é uma cópia replicada de forma assíncrona otimizada para leituras. Ela escala a vazão de leitura e descarrega relatórios, mas o atraso significa que as leituras podem estar desatualizadas, e uma réplica na mesma Region não oferece a mesma semântica de failover automático, a menos que seja promovida deliberadamente com mudanças no aplicativo. Réplicas de leitura entre Regions estendem esse mesmo padrão assíncrono entre Regions para recuperação de desastres e para leituras regionais, com um atraso que deve ser medido.

Confundir esses três mecanismos produz respostas erradas de exame e incidentes errados de produção. Tolerância a indisponibilidade sem tolerância a perda de dados dentro de uma Region aponta para Multi AZ. Vazão de leitura para relatórios aponta para réplicas. Recuperação em outra Region aponta para replicação entre Regions ou backups com um processo de restauração, cada um com implicações de indisponibilidade e perda de dados. O Aurora replica o armazenamento entre zonas e pode adicionar Aurora Replicas e um banco de dados global com replicação entre Regions, cada um com o próprio atraso e comportamento de failover. Tabelas globais do DynamoDB replicam mudanças de itens entre Regions de forma assíncrona para projetos ativos Multi Region. O projeto declara, por mecanismo, o que falha, o que se perde e como o tráfego se move.

### Particionamento e escalonamento dentro de um armazenamento de dados

O DynamoDB distribui itens entre partições pelo hash da chave primária. Uma chave bem distribuída espalha a carga, enquanto uma chave baseada em registro de data/hora ou em um pequeno conjunto de valores concentra o tráfego em poucas partições e cria hot spots que o throttling expõe. Chaves compostas e o comportamento de ordenação determinam quais consultas são operações eficientes por item único ou por intervalo e quais forçam varreduras. Índices secundários suportam padrões alternativos de consulta ao custo de escrita. Quando o formato de uma única tabela não consegue atender padrões conflitantes de forma limpa, tabelas separadas por padrão de consulta costumam ser a resposta profissional, um padrão às vezes chamado de projeto de tabela única ao contrário. O ponto é que projeto de chave é projeto de consulta.

O escalonamento relacional segue outro caminho. O escalonamento vertical e a otimização de armazenamento atendem muitas cargas, réplicas de leitura escalam leituras, e o particionamento ou o sharding por tenant atende casos extremos ao preço de junções entre shards. A separação de armazenamento do Aurora permite escalar a computação em grande parte de forma independente do crescimento do armazenamento. O modo cluster do ElastiCache fragmenta chaves entre nós, para que memória e vazão escalem com o número de nós. Em cada caso, o projeto deve nomear a unidade de distribuição, o roteamento de uma requisição até essa unidade e o comportamento quando uma unidade está quente ou com falha. Alegações genéricas de escala infinita sem uma unidade de distribuição não passam no escrutínio profissional.

### Backup, restauração e retenção como projeto de recuperação

Backups protegem contra perda lógica como exclusões acidentais e corrupção, que a replicação copia fielmente. Serviços gerenciados de backup como o AWS Backup centralizam planos entre serviços e contas, com cofres, regras de retenção e ações de cópia para outro cofre ou Region. Opções de restauração point-in-time para RDS, Aurora e DynamoDB permitem recuperação até um momento anterior ao evento danoso, dentro da janela de retenção do serviço. O versionamento do S3 preserva versões anteriores de objetos, o Object Lock suporta requisitos de imutabilidade, e regras de ciclo de vida movem dados antigos para classes mais baratas ou os expiram conforme a política.

O projeto de recuperação é quantificado pelo objetivo de ponto de recuperação, a perda máxima de dados medida em tempo, e pelo objetivo de tempo de recuperação, a indisponibilidade máxima de restauração. Um cronograma de backup define o piso do ponto de recuperação. A replicação pode reduzir os dois números a um custo e uma complexidade maiores. O procedimento de restauração, testado em uma conta isolada com partes interessadas próprias e cronometragem, converte esses números de afirmações em medições. Requisitos de residência de dados e exclusão também moldam as cópias: um backup entre Regions pode violar regras de residência, e a retenção deve satisfazer retenção legal (legal hold) continuando a expirar dados que a política manda excluir. O exame espera que candidatos associem cada mecanismo de proteção à falha que ele realmente cobre.

## Como funciona na prática

Configure o banco de dados de pedidos para disponibilidade Multi AZ, adicione uma réplica de relatórios e inicie uma rotina de backup testada. O bloco de comandos muda uma instância RDS para Multi AZ e cria uma réplica de leitura para relatórios.

```bash
aws rds modify-db-instance --db-instance-identifier orders-primary --multi-az true --region us-east-1
aws rds create-db-instance-read-replica --db-instance-identifier orders-reporting --source-db-instance-identifier orders-primary --region us-east-1
```

Passo 1: ative o Multi AZ na primária para proteção contra falha de zona, e confirme que o tratamento de conexão do aplicativo sobrevive à mudança de DNS do endpoint durante um teste controlado de failover.

Passo 2: crie uma réplica de leitura para os relatórios de fim de mês e aponte os trabalhos de relatório para ela. Meça o atraso da réplica durante a campanha de marketing e defina a expectativa de atualidade dos relatórios a partir dessa medição.

Passo 3: coloque os backups automáticos do RDS e a restauração point-in-time do DynamoDB sob um plano do AWS Backup na conta de cofres, com regras de cópia que respeitem a residência de dados. Registre os períodos de retenção por classe de dados.

Passo 4: ensaie a recuperação. Restaure o banco de dados e uma tabela DynamoDB em uma conta isolada até um ponto anterior a uma exclusão simulada, cronometre a operação e registre o ponto de recuperação e o tempo de recuperação alcançados em relação aos objetivos definidos pela liderança.

### Comparação

| Mecanismo | Cobre | Não cobre |
| --- | --- | --- |
| Implantação Multi AZ | Perda de uma Availability Zone | Exclusão acidental de dados replicada para o standby |
| Réplica de leitura | Vazão de leitura e descarga de relatórios | Consistência forte para fluxos de ler o que se escreveu |
| Réplica entre Regions ou tabela global | Perda de Region com replicação contínua | Zero perda de dados, porque a replicação é assíncrona |
| Restauração point-in-time | Corrupção lógica antes de um momento escolhido | Recuperação instantânea, a restauração leva tempo para terminar |
| Versionamento do S3 e Object Lock | Sobrescrita de objeto e resistência a adulteração | Disponibilidade da própria camada de aplicativo |

:::predict A réplica de relatórios apresenta um atraso de 14 minutos durante o pico de marketing, enquanto a liderança pergunta se o backup da noite passada comprova a prontidão para recuperação. Quais evidências respondem a cada preocupação?
A medição do atraso responde pela atualidade dos dados da carga de relatórios. A equipe deve confirmar se os relatórios toleram essa demora e ajustar o caminho de leitura ou a capacidade caso não tolerem. Isso não comprova a prontidão para recuperação. Uma restauração cronometrada em uma conta isolada, medida em relação aos objetivos de ponto de recuperação e tempo de recuperação, fornece essa evidência. A replicação pode copiar uma exclusão acidental, portanto o teste de restauração do backup deve incluir um ponto anterior ao erro simulado. Registre o atraso observado, a duração da restauração, o horário dos dados recuperados e as alterações necessárias no aplicativo para reconectá-lo. Essas medições revelam limites que o simples status da tarefa de backup não mostra.
:::

:::warning Armadilhas comuns
- Chamar uma réplica de leitura de solução de alta disponibilidade para gravações, quando a primária ainda aceita todas as gravações sozinha.
- Esperar zero perda de dados de uma réplica assíncrona entre Regions durante uma falha súbita de Region.
- Projetar chaves do DynamoDB a partir de um registro de data/hora que concentra todas as gravações em partições quentes.
- Manter backups apenas na mesma conta e Region dos dados de produção, sem teste isolado de restauração.
- Replicar dados excluídos logicamente e se surpreender que a replicação não protege contra erros.
:::

:::exam-lens Foco do exame
- Distinga disponibilidade Multi AZ, réplicas de leitura para vazão e cópias entre Regions para recuperação de desastres.
- Declare o comportamento de perda de dados e de atraso para todo mecanismo assíncrono.
- Projete chaves de distribuição a partir do padrão de consulta para evitar partições quentes.
- Use backups e restauração point-in-time para perda lógica, testados por restaurações cronometradas.
- Quantifique ponto de recuperação e tempo de recuperação para cada armazenamento de dados.
:::

## Resumo

- Multi AZ protege a zona, réplicas escalam as leituras.
- A replicação assíncrona sempre carrega uma janela de perda de dados.
- O projeto da chave decide se um armazenamento distribuído escala de forma uniforme.
- Backups respondem a erros lógicos que a replicação copia fielmente.
- Objetivos de recuperação só são reais quando uma restauração foi cronometrada.
