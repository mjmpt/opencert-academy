---
id: sap-l-1.5
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.5
lang: pt-br
title: Escolher serviços de armazenamento e de banco de dados pelo padrão de acesso
summary: S3 é objetos, EBS é bloco, EFS e FSx são arquivos compartilhados. RDS e Aurora atendem cargas relacionais, DynamoDB atende acesso por
  chave em escala. Armazenamentos especializados existem para busca, grafo, documentos e warehousing. Atraso de réplica e hot spots de partição
  são restrições de projeto, e não surpresas. O padrão de acesso no enunciado decide o serviço, e não a familiaridade.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
  title: Understanding and managing Amazon S3 storage classes (AWS)
  checked: 2026-12-10
  expect:
  - storage class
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
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Welcome.html
  title: Amazon DynamoDB (AWS)
  checked: 2026-12-10
  expect:
  - dynamodb
- url: https://docs.aws.amazon.com/efs/latest/ug/whatisefs.html
  title: What is Amazon Elastic File System (AWS)
  checked: 2026-12-10
  expect:
  - elastic file system
- url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volumes.html
  title: Amazon EBS volumes (AWS)
  checked: 2026-12-10
  expect:
  - ebs volumes
  - amazon ebs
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
Uma plataforma suporta um catálogo de produtos, sessões de usuários, relatórios noturnos, um compartilhamento de arquivos legado e uma API voltada ao cliente com leituras mistas. O projeto atual coloca tudo em uma única instância relacional e um grande servidor de arquivos. Relatórios deixam a API lenta, bloqueios de arquivo travam editores, e leituras de sessão custam mais do que deveriam. Você precisa de escolhas de serviço orientadas por padrões de acesso, e não por familiaridade.
:::

## O que você precisa saber

### Serviços de armazenamento por interface e modelo de compartilhamento

O Amazon S3 armazena objetos com uma API HTTP, escala para volumes muito grandes e oferece classes de armazenamento que vão do acesso frequente às camadas de arquivo, com custos e latências de recuperação diferentes. Ele se encaixa em backups, mídia, data lakes e conteúdo estático, e não tem semântica de arquivo POSIX, então aplicativos que precisam de bloqueio de arquivo e operações de diretório não pertencem diretamente ali. O Amazon EBS oferece volumes em bloco anexados a uma instância por vez para volumes de inicialização e bancos de dados que precisam de dispositivos em bloco. O Amazon EFS oferece um sistema de arquivos elástico compartilhado com NFS para muitas instâncias montando um único sistema de arquivos, o que atende compartilhamento de arquivos de aplicativo e gerenciamento de conteúdo. O Amazon FSx oferece sistemas de arquivos gerenciados para cargas Windows, computação de alto desempenho com Lustre e NetApp ONTAP, com as necessidades específicas de protocolo de cada uma.

Interface e compartilhamento decidem mais do que a capacidade. Um volume em bloco não pode ser compartilhado por muitas instâncias apenas porque o compartilhamento seria conveniente. Um sistema de arquivos compartilhado entre zonas atende camadas sem estado que ainda precisam de arquivos compartilhados durante a migração. Armazenamento de objetos atende dados gravados e lidos como objetos inteiros por chave. Ciclo de vida e versionamento também diferem: o versionamento e as regras de ciclo de vida do S3 gerenciam gerações de objetos e transições de classe de armazenamento, enquanto sistemas de arquivos contam com snapshots e recursos de replicação do serviço específico. O exame espera que candidatos leiam o padrão de acesso no enunciado, como muitas instâncias, bloqueio POSIX ou recuperação de objetos inteiros, e o associem à interface que o suporta nativamente.

### Serviços de banco de dados por modelo de consulta e consistência

O Amazon RDS oferece bancos de dados relacionais gerenciados para MySQL, PostgreSQL, MariaDB, Oracle e SQL Server, com implantações Multi AZ para disponibilidade e réplicas de leitura para escalonamento de leituras. O Amazon Aurora é um serviço relacional compatível com MySQL e PostgreSQL, com uma camada de armazenamento distribuída, replicação rápida e armazenamento que cresce automaticamente, adequado a cargas relacionais de alta disponibilidade que precisam de mais escala do que uma única instância RDS. O Amazon DynamoDB é um banco de dados serverless chave-valor e de documentos para acesso a itens por chave primária em qualquer escala, com tabelas globais e streams opcionais, adequado a armazenamentos de sessão, consultas de produtos por identificador e tabelas de eventos. O Amazon ElastiCache oferece lojas Redis ou Memcached em memória gerenciadas para leituras em submilésimos de segundo e cache de sessão diante de origens mais lentas.

Além dos três principais, o exame profissional espera consciência dos armazenamentos especializados: DocumentDB para cargas de documentos compatíveis com MongoDB, Neptune para relações em grafo, Amazon OpenSearch Service para busca de texto completo e análise de logs, e Amazon Redshift para warehousing colunar de consultas analíticas. A pergunta de seleção é sempre o padrão de acesso dominante declarado no enunciado: consulta por chave, junções relacionais com transações, busca de texto completo, travessia de grafo, varreduras colunares ou consultas a cache. Um projeto que força todo padrão em uma única instância relacional reproduz a falha do cenário, em que varreduras de relatório concorrem com leituras transacionais na mesma computação. Separar armazenamentos operacionais e analíticos, e guardar leituras quentes em cache, é um primeiro movimento de projeto.

### Comportamento de desempenho que decorre da escolha

Cada serviço traz um comportamento característico de desempenho que o projeto deve respeitar. O desempenho do DynamoDB depende da distribuição da chave de partição, evitando partições quentes, e da capacidade provisionada ou sob demanda ajustada ao formato do tráfego. O escalonamento de leituras do RDS e do Aurora com réplicas melhora a vazão de leitura, mas as réplicas são atualizadas de forma assíncrona, então padrões de ler o que você mesmo escreveu pertencem à primária. O ElastiCache só ajuda quando o conjunto de trabalho cabe na memória e o aplicativo trata falhas de cache com graça. Taxas de requisição e comportamento de prefixo do S3 importam em contagens de operações muito altas, e o cache do CloudFront diante do S3 remove leituras repetidas da origem por completo para conteúdo adequado.

Orçamentos de latência decidem o posicionamento tanto quanto o tipo de serviço. Um cache ao lado da camada de aplicativo na mesma zona responde mais rápido do que uma chamada a banco de dados entre zonas. Uma réplica de leitura na mesma Region atende relatórios sem mover dados entre Regions. Leituras entre Regions para uma API global podem argumentar por uma tabela global ou um armazenamento replicado regionalmente com aceitação explícita de consistência. O custo segue as mesmas escolhas: capacidade provisionada desperdiça dinheiro em vazão ociosa, capacidade sob demanda cobra por requisição em taxas altas e estáveis, e lojas em memória custam por hora de nó, consultadas ou não. A resposta profissional quantifica o padrão de acesso, nomeia o gargalo que ele cria no serviço atual e escolhe o serviço cujo comportamento remove esse gargalo.

## Como funciona na prática

Divida o ambiente por padrão: documentos do catálogo e sessões para o DynamoDB, relatórios para uma réplica ou warehouse, arquivos para o EFS, arquivos mortos para o S3. O bloco de comandos cria a tabela DynamoDB que guardará sessões e consultas ao catálogo por chave.

```bash
aws dynamodb create-table --table-name sessions --attribute-definitions AttributeName=sessionId,AttributeType=S --key-schema AttributeName=sessionId,KeyType=HASH --billing-mode PAY_PER_REQUEST --region us-east-1
```

Passo 1: registre o padrão de acesso dominante por conjunto de dados: consultas por chave primária, transações relacionais, compartilhamento de arquivos, busca de texto completo, varreduras analíticas ou leituras de cache em submilésimos de segundo. Essa lista, e não a preferência do fabricante, orienta o mapeamento de serviços.

Passo 2: mova sessões e consultas ao catálogo por chave para tabelas DynamoDB com chaves projetadas para o padrão de consulta, e ative streams onde o processamento posterior deve reagir a mudanças sem consulta repetida.

Passo 3: mova a carga compartilhada de arquivos para o EFS montado pela camada de aplicativo, e escalone artefatos frios para classes de armazenamento do S3 com regras de ciclo de vida. Mantenha volumes em bloco de inicialização e de banco de dados no EBS onde a semântica em bloco é exigida.

Passo 4: mova as leituras de relatório para fora da primária transacional, para uma réplica de leitura ou uma cópia em warehouse, e coloque o ElastiCache diante das leituras relacionais quentes restantes com um caminho de falha até o banco de dados testado.

### Comparação

| Padrão de carga | Serviço adequado | Por que o encaixe importa |
| --- | --- | --- |
| Objetos inteiros, mídia, backups, arquivos mortos | Amazon S3 com classes de armazenamento | API de objetos, escala e camadas de custo por ciclo de vida |
| Arquivos compartilhados para muitas instâncias | Amazon EFS ou FSx por protocolo | Montagem concorrente e semântica de arquivo |
| Transações relacionais e junções | RDS ou Aurora | Comportamento ACID com opções gerenciadas de disponibilidade |
| Consultas chave-valor em qualquer escala | DynamoDB | Acesso serverless a itens por chave primária |
| Busca de texto completo e análise de logs | OpenSearch Service | Busca por índice invertido que varreduras relacionais não alcançam |

### Análise guiada: separe o caminho das transações de cada padrão de suporte

Os sintomas da plataforma mostram que os serviços foram associados à conveniência da infraestrutura, e não ao comportamento de acesso. Comece com um inventário breve: as leituras de sessão precisam de um caminho de baixa latência baseado em chave; a API de catálogo precisa de um sistema transacional de registro; os editores precisam de semântica de arquivos compartilhados; os relatórios precisam de varreduras analíticas; e o compartilhamento de arquivos legado exige uma decisão de migração ou compatibilidade. Mova os dados de sessão somente depois de definir as chaves, a expiração e o comportamento quando uma sessão não existir. Mantenha as transações no RDS ou Aurora quando forem necessárias consistência relacional e junções, e evite enviar varreduras de relatórios ao mesmo banco de dados primário durante os horários de pico da API. Uma réplica de leitura ou cópia em um armazém de dados pode atender aos relatórios, com as expectativas de atualização registradas para a empresa. EFS ou uma opção adequada do FSx atende ao acesso simultâneo a arquivos de maneira diferente do armazenamento de objetos do S3; níveis de ciclo de vida podem reduzir o custo de artefatos concluídos, mas as características de recuperação devem constar no plano. Adicione ElastiCache somente para leituras frequentes medidas e teste o caminho de falha de cache até o banco de dados. Após a migração, revise a latência da API, a contenção de bloqueios, o atraso da réplica, a taxa de acertos do cache e o custo por padrão de acesso.

:::predict Uma varredura de relatório deixa lenta a API de clientes, bloqueios de arquivos paralisam os editores e consultas de sessão sobrecarregam o banco de dados relacional primário; que mapa de serviços a revisão de arquitetura deve propor?
Separe os padrões: mantenha as transações relacionais no RDS ou Aurora, atenda aos relatórios por uma réplica ou cópia em um armazém de dados, use EFS ou um serviço FSx adequado para arquivos compartilhados e migre as sessões baseadas em chave para um padrão DynamoDB projetado para esse fim. Considere ElastiCache somente para leituras frequentes medidas e verifique o comportamento quando não houver acerto no cache.
:::

:::warning Armadilhas comuns
- Forçar todo padrão de acesso em uma única instância relacional porque a equipe conhece SQL.
- Armazenar arquivos que precisam de bloqueio e semântica de diretório diretamente como objetos do S3.
- Montar um único volume EBS em muitas instâncias e esperar comportamento de arquivo compartilhado.
- Ler de uma réplica assíncrona em fluxos de ler o que você escreveu, que precisam da primária.
- Projetar chaves do DynamoDB sem considerar partições quentes sob o formato real do tráfego.
:::

:::exam-lens Foco do exame
- Associe o armazenamento por interface, modelo de compartilhamento e comportamento de ciclo de vida.
- Associe bancos de dados pelo padrão dominante de consulta: chaves, relações, busca, grafo ou varreduras.
- Separe leituras analíticas de primárias transacionais.
- Respeite o comportamento de desempenho do serviço, como atraso de réplica e distribuição de partições.
- Guarde leituras quentes em cache perto do aplicativo e teste o caminho de falha de cache.
:::

## Resumo

- S3 é objetos, EBS é bloco, EFS e FSx são arquivos compartilhados.
- RDS e Aurora atendem cargas relacionais, DynamoDB atende acesso por chave em escala.
- Armazenamentos especializados existem para busca, grafo, documentos e warehousing.
- Atraso de réplica e hot spots de partição são restrições de projeto, e não surpresas.
- O padrão de acesso no enunciado decide o serviço, e não a familiaridade.
