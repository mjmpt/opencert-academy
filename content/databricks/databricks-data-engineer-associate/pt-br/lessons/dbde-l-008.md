---
id: dbde-l-008
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-ing-6
lang: pt-br
title: Selecione um método de ingestão conforme o perfil da carga de trabalho
summary: Associe a ingestão em lote, por streaming, por conector, JDBC e API à escala, à frequência, ao formato dos dados e à governança.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/ingestion
  title: Ingest with SQL and Spark APIs (Databricks)
  checked: '2026-12-13'
  expect:
  - Databricks recommends starting with the most managed layer
- url: https://docs.databricks.com/aws/en/ingestion/cloud-object-storage
  title: Ingest data from cloud object storage (Databricks)
  checked: '2026-12-13'
  expect:
  - SQL users can idempotently and incrementally ingest data
- url: https://docs.databricks.com/aws/en/ingestion/lakeflow-connect/file-connectors-overview
  title: File connectors (Databricks)
  checked: '2026-12-13'
  expect:
  - Managed file connectors handle authentication for each source
- url: https://docs.databricks.com/aws/en/ingestion/lakeflow-connect/saas-overview
  title: Managed SaaS connectors (Databricks)
  checked: '2026-12-13'
  expect:
  - Each connector handles source-specific authentication, incremental reads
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
Um grupo de análise de varejo tem três novas fontes de dados. Um fabricante envia alguns milhares de arquivos CSV por mês, eventos de ponto de venda chegam continuamente pelo Kafka e a equipe financeira quer um conector compatível para um aplicativo SaaS. A equipe tem um sprint para escolher o primeiro projeto de produção. Ela precisa equilibrar atualização dos dados, responsabilidade operacional, mudanças de esquema e governança, em vez de selecionar uma ferramenta de ingestão para todas as fontes.
:::

## O que você precisa saber

### Comece pela fonte e pelo nível de serviço

A ingestão é a movimentação de dados da origem para um destino onde eles possam ser governados e usados. Comece registrando o tipo de origem, o padrão de chegada, a atualização aceitável, o volume esperado ao longo do tempo, a estabilidade do esquema, as necessidades de transformação e as restrições de acesso. Esses fatores restringem as opções com mais confiabilidade do que uma preferência genérica por processamento em lote ou por streaming. Uma fonte noturna com uma janela de relatórios de quatro horas não precisa de um pipeline em execução contínua. Um evento de pagamento usado em controles de fraude em tempo real pode exigir processamento contínuo e outro projeto de recuperação.

A Databricks descreve camadas que vão de APIs de SQL e Spark altamente personalizáveis a conectores mais gerenciados. A orientação é começar pela camada mais gerenciada que atenda aos requisitos e passar para mais personalização somente quando uma fonte ou comportamento exigir isso. Conectores gerenciados podem cuidar de detalhes operacionais, como autenticação e leituras incrementais. APIs personalizadas dão à equipe controle sobre análise, transformações e execução, mas também acrescentam responsabilidades por monitoramento, novas tentativas e tratamento de esquemas.

### Trabalho em lote, acionado e contínuo

Um pipeline acionado processa os dados disponíveis conforme uma agenda ou quando um operador o inicia. Isso atende a extrações periódicas, recargas controladas e cargas de trabalho cujo objetivo de atualização é medido em horas ou dias. O streaming contínuo processa novos dados à medida que chegam e pode reduzir a latência. Também envolve considerações sobre pontos de verificação, recuperação, estado e computação de longa duração. A existência de uma API de streaming não significa que toda fonte deva ser executada continuamente. Selecione a frequência com base na necessidade de negócios e no modelo de entrega da origem.

Os arquivos apresentam uma segunda escolha: `COPY INTO` ou Auto Loader. `COPY INTO` é idempotente e ingere arquivos de forma incremental do armazenamento de objetos na nuvem para tabelas Delta. Pode atender a um padrão moderado de chegada de arquivos, especialmente quando um operador precisa recarregar um subconjunto específico. O Auto Loader foi projetado para descoberta e ingestão escaláveis de arquivos e é preferível quando a quantidade de arquivos chega a milhões ou mais, ou quando a inferência e a evolução de esquema são importantes. Uma tabela de streaming ou um pipeline Lakeflow pode adicionar orquestração gerenciada a essa origem.

### Formato dos dados e taxa de mudança

Linhas relacionais estruturadas com esquema estável podem ser carregadas por JDBC, por um conector gerenciado ou por um recurso de federação compatível, dependendo de ser necessário copiar os dados. JSON semiestruturado pode se beneficiar do Auto Loader, da inferência de esquema, de um analisador tipado ou de uma coluna VARIANT flexível de aterrissagem. Arquivos não estruturados, como PDFs, exigem uma estratégia de aterrissagem binária ou orientada a arquivos, seguida de processamento adequado ao seu conteúdo. Escolher um formato de tabela não elimina as diferenças entre linhas estruturadas, eventos aninhados e objetos binários opacos.

Mudanças frequentes de esquema aumentam o valor dos recursos gerenciados de evolução, mas a evolução deve ser deliberada. Em um pipeline Delta, o esquema do leitor e o esquema da tabela de destino são separados. Se a origem detectar uma nova coluna enquanto o destino a rejeitar, a gravação poderá falhar. Uma equipe que aceita novos campos automaticamente pode preservar a disponibilidade, mas precisa avaliar se esses campos são seguros e significativos. Uma equipe que exige aprovação pode colocar dados inesperados em quarentena ou recuperá-los e atualizar o destino por meio de uma mudança revisada.

### Governança e responsabilidade

Um conector só é adequado se atender às necessidades da origem, do workspace, da região, da autenticação e da governança. Uma conexão do Unity Catalog pode centralizar credenciais para acesso JDBC. Uma origem gerenciada do Lakeflow Connect pode reduzir o código personalizado e as tarefas operacionais. As APIs de SQL e Spark continuam sendo apropriadas quando a cobertura das fontes de dados ou o controle das transformações as exige. Para dados externos somente leitura, a federação pode evitar cópias, mas não atende a um requisito de aterrissar fisicamente um snapshot bronze ou manter uma cópia independente.

O modelo de responsabilidade faz parte da decisão. Identifique quem alterna as credenciais, opera o pipeline, lida com a limitação de taxa da origem, revisa mudanças de esquema e responde a falhas parciais. Uma opção gerenciada transfere algumas tarefas de implementação para o serviço, mas a equipe de dados ainda é responsável pelas permissões do destino, pelas verificações de qualidade e pelo significado dos dados usados em etapas posteriores. Um trabalho personalizado oferece controle, mas também torna a equipe responsável por novas tentativas, estado incremental e alertas. Evite escolher apenas pela rapidez de configuração.

| Característica da carga de trabalho | Abordagem candidata | Por que é adequada | Principal ponto de revisão |
|---|---|---|---|
| Chegadas periódicas e moderadas de arquivos na nuvem | `COPY INTO` em um trabalho acionado | Carregamento incremental e idempotente de arquivos | Reprocessamento de um subconjunto específico e retenção dos arquivos de origem |
| Populações de arquivos muito grandes ou em crescimento | Auto Loader com orquestração de streaming ou pipeline | Descoberta escalável de arquivos e tratamento de esquema | Responsabilidade pelo estado do ponto de verificação e do esquema |
| Origem contínua de eventos | Structured Streaming ou conector de pipeline gerenciado | Processa eventos à medida que chegam | Recuperação, dados atrasados e objetivo de atualização |
| Origem SaaS empresarial com suporte | Conector gerenciado do Lakeflow Connect | Reduz a autenticação personalizada e a lógica incremental | Compatibilidade do conector e adequação à governança |
| Banco de dados relacional externo que exige uma cópia carregada | JDBC ou conector gerenciado de banco de dados | Lê os dados de origem no Delta para uso independente | Carga na origem, credenciais e limites incrementais |
| Dados externos somente leitura que devem permanecer no local | Lakehouse Federation quando houver suporte | Consulta sem etapa de cópia | Disponibilidade da origem e desempenho da consulta |

## Como funciona na prática

Para a fonte CSV do fabricante, a equipe estima alguns milhares de arquivos por mês e precisa de um relatório noturno. Ela escolhe um trabalho `COPY INTO` agendado porque o volume é limitado e a reprodução de um grupo específico é importante. A equipe define uma tabela de destino estável, testa o comportamento idempotente com os mesmos arquivos duas vezes e registra o local de armazenamento de objetos e a identidade do serviço. Ela configura um alerta para execuções com falha e compara a quantidade de arquivos de origem com a quantidade de arquivos processados.

Para os eventos de ponto de venda, a empresa pede que novos registros estejam disponíveis em poucos minutos. A equipe usa um projeto de streaming, escolhe uma integração adequada com Kafka ou com pipeline gerenciado e testa o comportamento de reinicialização com uma interrupção controlada. Ela verifica se o consumidor posterior aceita eventos atrasados ou duplicados e projeta a chave da tabela e a lógica de mesclagem de acordo com isso. O ponto de verificação do fluxo é armazenado em um local que o pipeline pode acessar de forma consistente. A equipe não agenda uma nova leitura independente de todo o histórico a cada minuto, pois isso varreria repetidamente dados antigos da origem e complicaria o tratamento de duplicatas.

Para a fonte SaaS, a equipe primeiro verifica se o Lakeflow Connect oferece um conector gerenciado para o aplicativo e se o workspace atende aos pré-requisitos do conector. Se oferecer, a equipe usa o método gerenciado e valida as tabelas de destino. Caso contrário, usa uma API ou um SDK aprovado e implementa explicitamente a paginação, o recuo exponencial, a persistência do cursor e o tratamento de segredos. A equipe documenta o ponto em que o cursor da origem avança para que uma nova tentativa não pule uma página silenciosamente.

Um registro de decisão simples pode ser incluído em um tíquete de revisão:

```text
Origem: armazenamento de objetos do fornecedor
Chegada: toda noite, alguns milhares de arquivos por mês
Prazo para atualização: manhã do próximo dia útil
Esquema: estável na maior parte, com revisão das novas colunas opcionais
Escolha: job de COPY INTO acionado por gatilho
Reprocessamento: repetir a execução com os mesmos arquivos e testar a idempotência
Responsável: plantonista da plataforma de dados
```

A equipe valida sua escolha com dados representativos de um mês, e não apenas com uma pequena amostra. Ela registra a quantidade de arquivos, a quantidade de linhas, os registros malformados, a duração da tarefa e o efeito sobre a origem. A implantação em produção começa com uma partição da fonte ou um intervalo de tempo restrito. Depois que a execução atende às verificações acordadas de atualização e integridade, a agenda pode ser ampliada. Se o volume mudar de forma significativa, os limites documentados acionam uma revisão do projeto, em vez de um aumento silencioso do tamanho do cluster.

### Reavalie a escolha quando as condições mudarem

Uma abordagem de ingestão não é uma resposta permanente. Uma fonte de arquivos que cresce de milhares para dezenas de milhões pode ultrapassar as características operacionais que tornaram `COPY INTO` conveniente. Uma necessidade de negócios noturna pode se tornar uma necessidade quase em tempo real. Um serviço SaaS pode adicionar um conector oficial. Estabeleça sinais observáveis: idade da fila, cota da API de origem, tempo de descoberta de arquivos, quantidade de registros com falha e frequência de mudanças de esquema. Use esses sinais para decidir se é necessário migrar para uma camada mais escalável ou gerenciada.

Não associe maior personalização a maior qualidade. O código personalizado se justifica quando os requisitos o exigem, como um cursor de API especial ou uma transformação específica da origem. Caso contrário, cada componente personalizado acrescenta um ponto em que é preciso tratar a alternância de segredos, execuções parciais, novas tentativas e alertas. Da mesma forma, um conector gerenciado não é automaticamente adequado se não atender aos requisitos de governança ou latência. A escolha correta é o método compatível mais simples que atende à carga de trabalho medida e tem um responsável operacional bem definido.

:::predict Um fornecedor envia uma entrega noturna e aceita um relatório pela manhã. Um serviço de processamento em fluxo contínuo proposto ficaria ativo o dia todo. Que requisito justificaria esse tempo adicional de operação?
Pergunte se os arquivos chegam ao longo do dia e precisam ser processados antes do próximo lote. Compare o custo e o comportamento de recuperação de uma carga incremental agendada com a necessidade real de atualização dos dados.
:::

:::warning Armadilhas comuns
- **Usar streaming contínuo para um relatório diário sem necessidade de atualização frequente.** Ajuste o comportamento da computação ao objetivo de serviço.
- **Usar `COPY INTO` para uma população enorme e continuamente crescente de arquivos sem avaliar a escala da descoberta.** Considere o Auto Loader para milhões de arquivos.
- **Escolher um conector gerenciado antes de verificar o suporte à origem e ao workspace.** Verifique os pré-requisitos e a semântica do destino.
- **Supor que a inferência de esquema altera automaticamente a tabela Delta em todos os métodos.** Configure o comportamento de evolução de cada componente do pipeline.
- **Copiar dados quando uma consulta federada governada e somente leitura atende à necessidade.** Decida se a retenção independente ou a transformação exige uma cópia de aterrissagem.
- **Tratar o sucesso da ingestão como sucesso da qualidade dos dados.** Compare a cobertura esperada da origem, as linhas malformadas, as duplicatas e as concessões no destino.
:::

:::exam-lens Foco no exame
- Escolha um padrão em lote, acionado ou contínuo com base na atualização desejada e no comportamento de chegada.
- Compare `COPY INTO` e Auto Loader considerando a escala de arquivos e as necessidades de reprodução.
- Selecione a ingestão gerenciada ou personalizada com base na cobertura da origem e na responsabilidade operacional.
- Inclua mudanças de esquema, formato dos dados e governança na decisão do método.
:::

## Resumo

- Comece pelo tipo de origem, frequência, volume, mudanças de esquema, atualização e governança.
- Prefira a abordagem compatível mais gerenciada que atenda aos requisitos.
- Use `COPY INTO` para arquivos incrementais de armazenamento de objetos e avalie o Auto Loader em grande escala.
- O streaming é apropriado quando a chegada contínua e a baixa latência justificam seu modelo operacional.
- Atribua responsabilidades por credenciais, novas tentativas, decisões de esquema, verificações de qualidade e alertas.
