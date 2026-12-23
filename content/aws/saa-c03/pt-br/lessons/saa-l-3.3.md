---
id: saa-l-3.3
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.3]
lang: pt-br
title: "Escolha de bancos de dados de alto desempenho: engines, relacional versus não relacional e opções especializadas"
summary: "Associe o modelo de dados, padrão de acesso e requisitos de atualidade a um banco de dados e verifique o custo de uma consulta representativa."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html
    title: "What is Amazon DynamoDB?"
    checked: 2026-12-23
    expect: ["key-value", "document"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/capacity-mode.html
    title: "DynamoDB read/write capacity modes"
    checked: 2026-12-23
    expect: ["on-demand", "provisioned"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html
    title: "DynamoDB read and write operations"
    checked: 2026-12-23
    expect: ["4 kb", "strongly consistent", "one-half read unit"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_dynamodb_code_examples.html
    title: "Amazon DynamoDB examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-item", "return-consumed-capacity"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/CHAP_Limits.html
    title: "Quotas and constraints for Amazon Aurora"
    checked: 2026-12-23
    expect: ["256 tib", "128 tib", "storage size limits"]
  - url: https://docs.aws.amazon.com/memorydb/latest/devguide/what-is-memorydb.html
    title: "What is Amazon MemoryDB?"
    checked: 2026-12-23
    expect: ["valkey", "redis oss"]
  - url: https://docs.aws.amazon.com/redshift/latest/mgmt/welcome.html
    title: "What is Amazon Redshift?"
    checked: 2026-12-23
    expect: ["data warehouse", "serverless"]
  - url: https://docs.aws.amazon.com/timestream/latest/developerguide/AmazonTimestreamForLiveAnalytics-availability-change.html
    title: "Amazon Timestream for LiveAnalytics availability change"
    checked: 2026-12-23
    expect: ["close new customer access", "6/20/25"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Um lançamento de jogo combina quatro cargas de banco de dados
Um jogo para dispositivos móveis precisa consultar perfis por ID de jogador, manter um ledger de inventário de itens comprados, exibir um ranking e produzir um relatório noturno de retenção. O protótipo inicial coloca tudo em uma instância MySQL. O relatório examina dados suficientes para atrasar solicitações de perfil durante o pico da noite. O chamado de arquitetura precisa de um modelo de dados separado e de uma verificação de desempenho para cada fluxo.
:::

## Escreva primeiro o contrato de leitura e gravação

Descreva o que o aplicativo conhece antes de buscar dados. Uma consulta de perfil conhece o ID do jogador e lê um item. Um ranking consulta as cem maiores pontuações e aceita um breve atraso de atualização. Uma compra precisa registrar conjuntamente um pedido e uma mudança de inventário. Um relatório de retenção examina um histórico de eventos, agrupa registros e combina vários conjuntos de dados. Cada operação tem formato de solicitação e requisito de consistência diferentes. Copiar o schema de uma operação para outros sistemas pode encarecer ou dificultar a verificação dos novos caminhos de leitura e gravação.

| Operação | Candidato | Motivo para avaliá-lo |
|---|---|---|
| Buscar ou atualizar um jogador por identificador estável | DynamoDB | Consulta direta de item e capacidade de distribuir tráfego entre muitas chaves de jogador |
| Registrar uma compra e conciliar o inventário relacionado | Amazon RDS ou Amazon Aurora | Schema relacional, joins, constraints e semântica de transação |
| Classificar pontuações com atualizações rápidas e leituras em memória | ElastiCache com engine compatível ou MemoryDB | Decida se outro store é a fonte de verdade ou se é necessário um banco primário em memória durável |
| Examinar e agregar o histórico de retenção | Redshift ou desenho analítico com Athena e S3 | O trabalho analítico pode rodar separado do caminho de perfil e compra |

Amazon RDS fornece engines relacionais gerenciadas. Escolha a engine por compatibilidade com o aplicativo, recursos SQL e requisitos de migração. Aurora oferece engines compatíveis com MySQL e PostgreSQL e um volume de cluster distribuído. O tamanho máximo do volume do cluster compatível varia conforme a versão da engine. A documentação atual da AWS lista até 256 TiB para versões compatíveis e limites menores, inclusive 128 TiB, para outras. Verifique suporte a extensões e restrições de tamanho para a versão exata planejada. Use o writer do cluster para uma leitura cujo resultado precise refletir a compra recém-confirmada.

Para um ranking, um sorted set pode manter uma pontuação e fornecer operações de classificação. Verifique o comportamento quando dois jogadores têm a mesma pontuação e quando uma atualização chega duas vezes. Decida se o ranking pode ser reconstruído a partir de um conjunto durável de resultados de partidas. Um ranking reconstruível pode ficar atrás de um cache, enquanto um serviço stateful que usa estruturas de dados em memória como banco primário precisa de um desenho de durabilidade. Amazon MemoryDB oferece compatibilidade com Valkey e Redis OSS. Compare a engine e as versões de comandos escolhidas com o cliente do aplicativo e use uma consulta representativa de ranking no benchmark.

Stores especializados podem expressar outros padrões de acesso diretamente. Amazon Neptune se encaixa em travessias de relações. Amazon DocumentDB se encaixa em cargas de documentos compatíveis com MongoDB após avaliação de compatibilidade de recursos. Amazon OpenSearch Service se encaixa em busca e análise de logs. Avalie uma opção de série temporal para métricas com timestamps. Amazon Timestream for LiveAnalytics fechou o acesso a novos clientes em junho de 2025. Portanto, verifique uma opção de série temporal disponível ao planejar uma implantação nova.

## Meça a capacidade de leitura em uma chave representativa do DynamoDB

Modele a tabela de perfil pela chave que o serviço já conhece. Com partition key `playerId`, uma solicitação pode obter o item daquele jogador. Se a tabela também usar sort key, informe os dois componentes no `GetItem`. Se a equipe de suporte precisa listar jogadores por outra chave, crie um caminho de consulta apropriado e inclua seu custo e efeitos de gravação no desenho. Evite sobrecarregar uma única chave com todos os eventos de um dia movimentado. Uma chave com muitos valores distintos só ajuda se o tráfego real se distribuir entre eles.

O [exemplo GetItem da AWS CLI para DynamoDB](https://docs.aws.amazon.com/cli/latest/userguide/cli_dynamodb_code_examples.html) recupera um item e informa a capacidade de leitura consumida. A adaptação somente leitura a seguir pressupõe uma tabela de treinamento existente com partition key string `playerId` e sem sort key. Substitua o nome da tabela, o ID de jogador de teste e a Região. Use um profile descartável com tamanho de item medido entre 4 KB e 8 KB para o cálculo de exemplo.

```bash
aws dynamodb get-item --region eu-west-1 --table-name PlayersTraining \
  --key '{"playerId":{"S":"player-991"}}' \
  --consistent-read --return-consumed-capacity TOTAL \
  --query 'ConsumedCapacity.{Table:TableName,Units:CapacityUnits}' \
  --output json
```

O [guia de leitura e gravação do DynamoDB](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html) descreve a leitura em unidades de 4 KB. Para um item de 6 KB, arredonde para cima até duas unidades. Neste exemplo, uma leitura fortemente consistente consome duas unidades. Uma leitura eventualmente consistente do mesmo item consome uma unidade, e uma leitura transacional de tamanho equivalente consome quatro. No modo provisionado, uma estimativa de 500 leituras fortemente consistentes por segundo para itens desse tamanho exige 1.000 unidades de capacidade de leitura para essas solicitações. O tráfego de outras partes da tabela ou de seus índices também precisa de capacidade. O comando somente leitura projeta o consumo real sem imprimir o profile.

Capacidade On-Demand é útil quando os padrões de chegada são difíceis de prever. Ainda há quotas e comportamento de escala; portanto, exercite o burst esperado e monitore solicitações limitadas por throttling e latência. O modo provisionado permite definir capacidade para um padrão de demanda estável e usar Auto Scaling. Em qualquer um dos modos, modele a distribuição de tamanhos dos itens, o throughput de pico e o aumento de gravações dos índices. Um load test apenas com perfis minúsculos não representa uma tabela de produção com atributos de inventário grandes.

No desenho de inventário, compare o custo de carregar um perfil com todos os itens históricos com o custo de uma chave que recupera apenas o loadout ativo. Se limites e a maioria das telas de jogo precisam somente desse loadout, talvez ele precise ser um item diferente dos cosméticos arquivados. Use os tamanhos reais dos atributos serializados na medição. Verifique se os dados do jogador são pequenos o bastante para permanecer abaixo do primeiro limite de unidade de leitura e o que acontece quando os jogadores adicionam itens. Preserve as regras de transação ou validação para mudanças que abrangem vários itens.

## Verifique limites de serviço com transações e análise

Durante o ensaio, crie um pagamento sintético e uma mudança de inventário, e confirme que o aplicativo registra os dois conforme o contrato de transação acordado. Verifique uma leitura de perfil com a configuração de consistência apropriada. Exercite o mesmo resultado de partida duas vezes e confirme que o ranking reflete a política de atualização prevista. Execute um conjunto pequeno e conhecido de eventos pela consulta de retenção antes de testar entrada do tamanho de produção. Inclua a quantidade de registros processados e rejeitados e o cutoff do relatório. Essas evidências permitem verificar separadamente o comportamento do banco e da análise.

Para comparar o aplicativo redesenhado com o protótipo antigo, execute o relatório de retenção durante o mesmo tráfego controlado de jogadores usado no benchmark original. Meça separadamente a conclusão do relatório e a latência das solicitações de perfil. Inspecione se uma dependência compartilhada de ingestão está saturada antes de mudar o tamanho do banco de perfis. Confira se o relatório noturno isolado ainda usa o histórico esperado de compras e jogadores quando algumas entradas chegam atrasadas.

Se uma consulta pontual tiver meta de latência na escala de microssegundos, meça qual proporção das leituras se repete e pode tolerar consistência eventual antes de escolher um accelerator. Um cache miss ou leitura fortemente consistente pode exigir acesso à tabela DynamoDB subjacente. Compare a carga mista completa além das solicitações em cache. Se um item crescer muito com o tempo, separe dados que o caminho de perfil raramente usa para que as leituras repetidas continuem pequenas, quando o modelo de acesso permitir.

:::exam-lens Decida pelo padrão de acesso e pelo requisito de correção
Use armazenamento relacional para transações e joins necessários ao aplicativo, DynamoDB para acesso por chave planejado e um mecanismo analítico para varreduras grandes. Formatos diferentes da mesma história de eventos podem atender a cargas diferentes. Confira consistência e tamanho de item antes de converter uma taxa de solicitações em uma estimativa de capacidade.
:::
