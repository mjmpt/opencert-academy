---
id: sap-l-3.4b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-3.4
lang: pt-br
title: 'Arquitetura de custo de armazenamento e de banco de dados: sistemas de camadas de ponta a ponta'
summary: O escalonamento em camadas une o tempo de retenção à frequência de acesso. Toda localização de cópia pertence à mesma matriz. Warehouse
  ocioso e capacidade dev são desperdício de agendamento. Cópias de backup precisam de ciclo de vida e expiração como as primárias. A exclusão
  em cronograma é um controle de custo e de risco.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
  title: Managing the lifecycle of objects (Amazon S3)
  checked: 2026-12-10
  expect:
  - lifecycle
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
  title: Understanding and managing Amazon S3 storage classes (AWS)
  checked: 2026-12-10
  expect:
  - storage class
- url: https://docs.aws.amazon.com/aws-backup/latest/devguide/what-is-backup.html
  title: What is AWS Backup (AWS)
  checked: 2026-12-10
  expect:
  - aws backup
- url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Welcome.html
  title: What is Amazon Relational Database Service (AWS)
  checked: 2026-12-10
  expect:
  - relational database service
  - amazon rds
- url: https://docs.aws.amazon.com/redshift/latest/mgmt/welcome.html
  title: What is Amazon Redshift (AWS)
  checked: 2026-12-10
  expect:
  - redshift
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Welcome.html
  title: Amazon DynamoDB (AWS)
  checked: 2026-12-10
  expect:
  - dynamodb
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
Uma plataforma de dados recebe arquivos brutos no S3, os mantém quentes por sete anos, copia-os todas as noites para o Redshift com clusters sempre ligados, faz backup de todo snapshot duas vezes entre Regions, e atende uma API de relatórios a partir do banco de dados transacional. O gasto total de armazenamento e de banco de dados cresce, enquanto ninguém consegue afirmar a necessidade de retenção por conjunto de dados. Você precisa de um projeto de escalonamento de ponta a ponta, em que cada camada justifique o custo, com uma retenção e uma necessidade de acesso declaradas.
:::

## O que você precisa saber

### Escalonar dados em camadas por retenção e acesso, em conjunto

O escalonamento de armazenamento une dois eixos: por quanto tempo os dados devem ser mantidos, e com que frequência são acessados. Os dados operacionais quentes atendem usuários agora e pertencem a camadas precificadas para velocidade, com retenção curta. Os dados analíticos mornos atendem relatórios por meses e pertencem a classes de acesso infrequente ou à capacidade de warehouse otimizada para armazenamento. Os dados frios de arquivo atendem à retenção de auditoria e jurídica, e pertencem a classes Glacier, com a latência de recuperação aceita, ou a cofres de backup, com expiração por ciclo de vida. Dados expirados não pertencem a lugar nenhum, e a exclusão deles é agendada, porque reter dados além da necessidade paga custo de armazenamento e aumenta o escopo de violação e de descoberta ao mesmo tempo.

O escalonamento de ponta a ponta atribui a cada conjunto de dados uma linha em uma matriz de retenção e acesso, antes que as ferramentas sejam escolhidas. Registros com retenção regulatória recebem camadas de arquivo, mais Object Lock onde a imutabilidade é exigida. Telemetria e logs recebem retenção quente curta, transição para acesso infrequente, e depois expiração, porque o valor do log decai mais rápido do que o volume do log cresce. Originais de mídia ficam em classes mais baratas, enquanto derivados e proxies quentes atendem à edição. A matriz é um artefato de financeiro e de conformidade que a engenharia implementa com regras de ciclo de vida, planos de backup e cronogramas de warehouse, e é revista quando as regras de retenção do negócio mudam, em vez de uma vez no lançamento da plataforma.

Matrizes de retenção falham quando descrevem conjuntos de dados em linguagem de negócio que a ferramenta não consegue executar. Cada linha da matriz deve se traduzir em configurações aplicáveis: regras de ciclo de vida do S3 com prefixos nomeados, seleções de plano de backup por tag, cronogramas de pausa de warehouse, e regras de cópia com Regions de destino que a residência permite. A verificação automatizada fecha o ciclo, porque uma matriz que alega expiração de logs em trinta dias, enquanto as regras de ciclo de vida cobrem apenas um de três buckets de log, produz papelada conforme sobre armazenamento não conforme. O relatório de custo por conjunto de dados prova então que a matriz está economizando o que alega, com classes de armazenamento e cópias de backup atribuídas pelas mesmas tags que a matriz atribui. Gatilhos de revisão também precisam de definições operacionais, como mudanças no padrão de acesso medidas pela análise de classe de armazenamento em vez de pesquisas anuais de opinião. A verificação de exclusão pertence ao mesmo ciclo, amostrando conjuntos de dados expirados entre cópias primária, de réplica, de backup e analíticas, para provar que a expiração realmente aconteceu em todo lugar. Ambientes que executam esse ciclo trimestral tratam o escalonamento em camadas como um sistema vivo de controle, enquanto ambientes que definem regras de ciclo de vida uma vez no lançamento acumulam exceções caras a cada conjunto de dados novo que chega fora do projeto original.

### Agendamento de capacidade de warehouse e de banco de dados

Os custos do Amazon Redshift seguem horas de nó sob clusters provisionados, ou uso de armazenamento gerenciado e de computação sob o serverless, então um cluster sempre ligado de desenvolvimento ou de relatório noturno paga horas ociosas todas as noites. Pausar clusters fora das janelas de uso, agendar cargas em janelas de lote, e separar a capacidade de atendimento em produção da capacidade de desenvolvimento são economias diretas de arquitetura. Escolhas de armazenamento entre instâncias RA3, com camadas gerenciadas de armazenamento, e formatos densos de computação seguem o volume de dados e os padrões de consulta medidos nas tabelas do sistema. Configurações de escalonamento de concorrência e de gerenciamento de cargas afetam quanta capacidade um determinado padrão de consulta precisa, o que muda a fatura sem mudar a retenção.

Bancos de dados operacionais seguem a mesma honestidade de agendamento. Instâncias de desenvolvimento e de teste que rodam vinte e quatro horas por dia, o mês inteiro, são precificadas como produção, atendendo a uma fração do valor. Cronogramas de ligar e desligar fora do horário de trabalho, formatos menores para não produção, e atualização baseada em snapshots a partir da produção em vez de réplicas de leitura permanentes, cortam o ambiente de não produção com força. Versões serverless do Aurora e tabelas DynamoDB de acesso infrequente estendem o padrão para cargas variáveis. O exame espera que respostas de custo nomeiem o medidor que o agendamento realmente reduz, como as horas de nó, em vez de invocar o ciclo de vida como um encantamento genérico.

### Cópias de backup como decisões precificadas de camadas

Backups são armazenamento com um propósito de recuperação, então o escalonamento de backup segue os objetivos de recuperação por conjunto de dados. Planos do AWS Backup expressam retenção, transição de ciclo de vida para armazenamento de cofre mais frio, e regras de cópia entre contas ou entre Regions. Copiar todo backup para uma segunda Region dobra o custo de armazenamento de backup e suporta a recuperação diante da perda de Region, o que é correto para conjuntos de dados cujo objetivo de recuperação exige, e desperdício para dados dev que podem ser recriados. Cópias de snapshots de volumes EBS, backups automáticos do RDS, janelas de recuperação point-in-time do DynamoDB e replicação do S3 carregam cada uma cobranças independentes que a matriz de escalonamento deve reconhecer.

O teste de restauração retroalimenta o escalonamento. Um conjunto de dados restaurado trimestralmente a partir de um cofre de classe glacier tem um caminho frio comprovado, enquanto um conjunto cuja restauração perderia o objetivo dele precisa de cópias mais quentes ou de replicação. Cronogramas de exclusão devem alinhar as cópias: expirar a primária enquanto uma cópia de backup esquecida entre Regions permanece, retém dados regulados além da política e continua pagando por isso. O projeto profissional de custo de armazenamento mantém, portanto, uma única matriz cobrindo classes de armazenamento primário, cronogramas de capacidade de warehouse, retenção e cópias de backup, escopo de replicação e expiração, revista em conjunto pelos donos de financeiro, conformidade e plataforma.

## Como funciona na prática

Monte a matriz de escalonamento por conjunto de dados e imponha-a com regras de ciclo de vida, planos de backup e cronogramas de warehouse. O bloco de comandos lista clusters do Redshift, para que a capacidade ociosa possa ser agendada ou pausada.

```bash
aws redshift describe-clusters --region us-east-1
aws backup list-backup-plans --region us-east-1
```

Passo 1: inventarie os conjuntos de dados, com dono, retenção exigida, frequência de acesso medida, objetivo de recuperação e localizações atuais de camada, incluindo toda cópia de backup e de réplica.

Passo 2: defina transições e expirações de ciclo de vida do S3 por linha de conjunto de dados, mova mestres frios para a classe de arquivo comprovada, e agende a expiração de logs, que termina a retenção quente automaticamente.

Passo 3: agende a capacidade de desenvolvimento e de relatórios do Redshift em janelas de uso, pause os clusters fora delas, e dimensione corretamente a capacidade de produção a partir do histórico de consultas nas tabelas do sistema do warehouse.

Passo 4: alinhe o ciclo de vida de cofres do AWS Backup e as regras de cópia à mesma matriz, exclua cópias expiradas entre Regions, ligue e desligue bancos de dados de não produção em cronogramas, e ensaie uma restauração fria para provar o caminho de arquivo.

### Comparação

| Classe de conjunto de dados | Padrão de camada | Gatilho de revisão |
| --- | --- | --- |
| Registros operacionais quentes | Classe de acesso frequente, com retenção operacional curta | O padrão de acesso esfria mensuravelmente |
| Dados mornos de relatórios | Acesso infrequente ou capacidade agendada de warehouse | Mudam a cadência de relatórios ou a regra de retenção |
| Arquivo frio de auditoria | Classe Glacier, com Object Lock onde exigido | A retenção jurídica expira |
| Backups por conjunto de dados | Ciclo de vida de cofre ajustado ao objetivo de recuperação | Um teste de restauração prova que um caminho mais frio funciona |
| Dados expirados | Exclusão agendada em toda localização de cópia | Nenhuma revisão necessária, a exclusão é a política |

:::predict Uma revisão de backup encontra snapshots antigos sem responsável de carga de trabalho vinculado, enquanto o plano de recuperação ainda exige um ponto de restauração recente para um sistema de produção. Qual é a ação de custo segura?
Associe cada snapshot à carga de trabalho e ao requisito de recuperação, mantenha os pontos exigidos pela política aprovada e peça aos responsáveis que confirmem as cópias sem vínculo antes da expiração. Aplique controles de ciclo de vida somente depois que um teste de restauração confirmar que a cadeia mantida atende aos objetivos de recuperação.
:::

:::warning Armadilhas comuns
- Escalonar o bucket primário enquanto cópias de backup esquecidas entre Regions continuam cobrando.
- Rodar clusters de relatório noturno vinte e quatro horas, incluindo noites ociosas.
- Manter bancos de dados de não produção no tamanho e no cronograma de produção, por inércia.
- Manter dados além da retenção porque a exclusão nunca foi agendada em lugar nenhum.
- Escolher camadas de arquivo sem provar o caminho de restauração e o tempo de recuperação dele.
:::

:::exam-lens Foco do exame
- Monte uma única matriz de retenção e acesso, cobrindo primários, warehouses, backups e cópias.
- Imponha as camadas com regras de ciclo de vida, políticas de cofre de backup e cronogramas de capacidade.
- Precifique a capacidade de warehouse e de banco de dados pelas janelas reais de uso.
- Expire os dados em toda localização quando a retenção termina.
- Prove restaurações frias, para que as economias de arquivo sejam reais.
:::

## Resumo

- O escalonamento em camadas une o tempo de retenção à frequência de acesso.
- Toda localização de cópia pertence à mesma matriz.
- Warehouse ocioso e capacidade dev são desperdício de agendamento.
- Cópias de backup precisam de ciclo de vida e expiração como as primárias.
- A exclusão em cronograma é um controle de custo e de risco.
