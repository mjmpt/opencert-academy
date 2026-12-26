---
id: dbde-l-028
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-opt-4
lang: pt-br
title: Escolher o layout da tabela com base nos padrões de consulta em mudança
summary: Escolher o layout da tabela com base nos padrões de consulta em mudança.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/tables/clustering
  title: Use liquid clustering for tables
  checked: '2026-12-13'
  expect:
  - Liquid clustering is a data layout optimization technique
  - CLUSTER BY phrase
  - not compatible with partitioning or ZORDER
- url: https://docs.databricks.com/aws/en/optimizations/predictive-optimization
  title: Predictive optimization for Unity Catalog managed tables
  checked: '2026-12-13'
  expect:
  - Predictive optimization automatically runs
  - Unity Catalog managed tables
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
Uma empresa regional de entregas tem uma tabela Delta com vários anos de eventos de encomendas. Agora, os analistas filtram por depósito, classe de serviço e data do evento, enquanto a tabela original é particionada apenas por mês. Uma janela semanal de manutenção é usada para alterar partições e ajustar colunas de Z-order, mas os novos painéis ainda examinam arquivos demais. O engenheiro da plataforma de dados precisa escolher uma estratégia de layout que possa se adaptar sem reconstruir um esquema de particionamento para cada novo padrão de acesso.
:::

## O que você precisa saber

### Liquid clustering

O Liquid clustering organiza os dados da tabela em torno de chaves de clustering selecionadas, para que o data skipping possa reduzir os dados lidos por consultas seletivas. Ele substitui a escolha mais antiga entre particionamento e Z-ordering nas tabelas compatíveis. Diferentemente de um layout de partição fixo, as chaves de clustering podem ser alteradas à medida que os padrões de consulta mudam, sem exigir a regravação de todos os dados existentes no momento da alteração das chaves. O clustering em si é realizado por operações de manutenção, portanto alterar uma definição e reorganizar fisicamente os arquivos são eventos separados.

Para tabelas Delta Lake, a documentação atual identifica o Databricks Runtime 15.4 LTS e versões posteriores para disponibilidade geral. Tabelas Apache Iceberg gerenciadas têm um limite de runtime separado. O objetivo do exame pede que você explique o recurso, não que memorize cada limite de runtime, mas as decisões operacionais ainda precisam verificar o formato da tabela e o runtime da carga de trabalho. O Liquid clustering não pode ser combinado com particionamento ou `ZORDER` na mesma tabela. Um projeto que mantém cláusulas de partição antigas ao adicionar clustering não é um híbrido válido.

Escolha chaves com base nas colunas que aparecem com frequência em filtros seletivos e reavalie-as quando as evidências reais da carga de trabalho mudarem. Um valor de alta cardinalidade, como `depot_id`, pode ser útil quando as consultas isolam consistentemente um depósito. Uma coluna de data pode ser importante quando os analistas solicitam repetidamente períodos recentes. Uma chave não é um comando para particionar um diretório por valor distinto; o clustering permite que o layout dos dados evolua sem esse modelo fixo de diretórios. Evite selecionar todas as colunas. Mais chaves podem diluir a utilidade do layout e dificultar a identificação dos filtros que impulsionam a maior parte da carga de trabalho.

### Predictive optimization

O Predictive optimization automatiza a manutenção de tabelas gerenciadas pelo Unity Catalog. A Databricks documenta operações que incluem `OPTIMIZE`, `VACUUM` e `ANALYZE`. Ele pode selecionar o trabalho com base no uso observado e reduzir a necessidade de um administrador agendar manualmente a manutenção das tabelas. Não é uma configuração genérica para todas as tabelas de um workspace: é compatível com tabelas gerenciadas pelo Unity Catalog e há pré-requisitos de workspace, plano, região, computação e privilégios.

A configuração pode ser herdada nos níveis de conta, catálogo, esquema e tabela, e as escolhas de níveis inferiores podem substituir as configurações herdadas. Isso é importante durante um incidente. Ver uma configuração habilitada na conta não comprova que uma tabela específica é elegível ou que não foi desabilitada explicitamente em um nível inferior da hierarquia. Uma tabela gerenciada também pode precisar de um commit de computação Databricks antes do início da manutenção. Uma flag recém-habilitada não deve ser tratada como evidência de que uma operação de manutenção foi concluída imediatamente.

O Liquid clustering automático e o Predictive optimization estão relacionados, mas são distintos. O Predictive optimization agenda a manutenção de tabelas gerenciadas elegíveis. O clustering automático pode selecionar e ajustar chaves de clustering para tabelas gerenciadas compatíveis com base nos padrões de consulta e depende do Predictive optimization. Uma lista de chaves selecionada manualmente e a escolha automática de chaves são políticas operacionais diferentes. Se uma aplicação exige um layout estável e explicitamente revisado, o engenheiro deve decidir se a seleção automática é adequada, em vez de presumir que ela sempre respeita um projeto manual sem alterações.

### Como analisar as evidências antes de alterar o layout

Use o histórico de consultas e as evidências da carga de trabalho para identificar os filtros relevantes. Uma tabela usada por um painel pode não precisar do mesmo layout que uma tabela compartilhada por dezenas de equipes. Registre padrões de consulta representativos, tamanho da tabela, frequência de gravação e custos atuais de manutenção. Em seguida, compare uma execução controlada antes e depois, usando volume de dados e condições de consulta semelhantes. Uma única consulta mais rápida não comprova que um layout melhora toda a carga de trabalho se as gravações ou as consultas concorrentes se tornarem mais caras.

| Escolha | Responsabilidade pelo layout | Sinal de adequação |
|---|---|---|
| Liquid clustering | A Databricks organiza os arquivos usando chaves de clustering durante a manutenção | Os filtros variam ou evoluem com o tempo |
| Particionamento estático | O projetista da tabela fixa as colunas de partição dos diretórios | Um conjunto pequeno e estável de filtros gerais orienta as leituras |
| Z-order em uma tabela sem clustering | O operador agenda o ordenamento de colunas selecionadas | Um layout compatível existente precisa de um ajuste direcionado |
| Predictive optimization | A Databricks agenda a manutenção de tabelas gerenciadas elegíveis | A equipe quer manutenção automatizada com base no uso da tabela |

## Como funciona na prática

Primeiro, o engenheiro confirma que a tabela de encomendas é uma tabela Delta gerenciada pelo Unity Catalog e não particionada, e que o runtime é compatível com clustering. A equipe escolhe `depot_id` e `event_date` após analisar os filtros dos painéis. Uma tabela pequena e representativa é usada para validar a sintaxe e medir o comportamento das consultas antes de uma janela de alteração em produção.

```sql
CREATE TABLE logistics.analytics.parcel_events_clustered
CLUSTER BY (depot_id, event_date)
AS SELECT * FROM logistics.staging.parcel_events;
```

Para uma tabela existente, a equipe pode definir chaves e, em seguida, disparar o clustering incremental:

```sql
ALTER TABLE logistics.analytics.parcel_events
CLUSTER BY (depot_id, event_date);
OPTIMIZE logistics.analytics.parcel_events;
```

A declaração `ALTER TABLE` define as chaves do layout. `OPTIMIZE` realiza o trabalho de clustering incrementalmente nos arquivos que precisam dele. A equipe mede os bytes examinados e o tempo de execução de um conjunto fixo de consultas representativas, depois verifica a latência de gravação e a duração da manutenção. Se o padrão de acesso mudar significativamente, um responsável autorizado revisa a escolha de chaves. Quando o Predictive optimization está habilitado e é adequado, a equipe evita adicionar um trabalho agendado de manutenção duplicado sem antes entender quais operações a plataforma já realiza.

Para uma tabela gerenciada elegível, um responsável pode inspecionar ou definir o Predictive optimization no nível da tabela:

```sql
ALTER TABLE logistics.analytics.parcel_events ENABLE PREDICTIVE OPTIMIZATION;
```

Essa instrução altera a configuração, mas não garante que uma operação acabou de ser executada. O operador verifica a configuração efetiva, a elegibilidade necessária, os commits subsequentes da tabela e o histórico de operações. O procedimento operacional registra a tabela, o nível da configuração, as chaves selecionadas, o conjunto representativo de consultas e os resultados observados para que administradores futuros possam diferenciar um projeto intencional de um projeto esquecido.

Uma carga de trabalho com tamanhos de depósito muito desiguais exige cuidado adicional. Se um depósito gera a maioria dos eventos, fazer clustering apenas por depósito pode não distribuir o trabalho de forma equilibrada em cada consulta. O engenheiro analisa os predicados da consulta e a distribuição dos dados, em vez de tentar resolver uma etapa do Spark com distribuição desigual adicionando mais chaves de layout às cegas. O Liquid clustering afeta a organização do armazenamento e o data skipping. Por si só, ele não corrige uma junção ineficiente, uma expressão de filtro inadequada ou um gargalo de computação.

:::predict Depois de definir `CLUSTER BY (depot_id, event_date)`, a equipe executou `OPTIMIZE` e observou menos bytes lidos no conjunto fixo de consultas, mas a latência de gravação aumentou e um depósito ainda concentra o volume de eventos. Deve adicionar mais chaves de agrupamento imediatamente?
Não. Separe a redução observada nas leituras do custo de gravação e examine os predicados das consultas e a distribuição por depósito. A assimetria restante pode refletir o formato da carga, não a falta de chaves; o agrupamento líquido não corrige sozinho um gargalo de junção do Spark. Peça a um responsável autorizado que revise medidas representativas de consulta e manutenção antes de alterar o layout.
:::

```oca-lab
{
  "id": "dbde-028-layout-branch",
  "type": "branch",
  "title": "Revise as evidências da organização da tabela",
  "start": "measure",
  "nodes": {
    "measure": {
      "prompt": "Depois de `CLUSTER BY (depot_id, event_date)` e `OPTIMIZE`, os bytes lidos diminuíram no conjunto fixo de consultas, enquanto a latência de gravação aumentou e um depósito domina o volume. O que o responsável deve fazer em seguida?",
      "choices": [
        {
          "label": "Compare predicados das consultas, distribuição por depósito, bytes lidos, latência de gravação e duração da manutenção antes de alterar as chaves.",
          "verdict": "best",
          "outcome": "A próxima decisão usa medidas da carga e da operação",
          "explain": "O Liquid Clustering afeta a organização dos arquivos e a redução das leituras de arquivos desnecessários. Evidências representativas de consultas e gravações ajudam a distinguir benefícios de layout de um estágio de computação assimétrico.",
          "next": "predictive"
        },
        {
          "label": "Adicione imediatamente todas as colunas consultadas com frequência como novas chaves de agrupamento.",
          "verdict": "avoid",
          "outcome": "A organização da tabela muda sem evidências de que as chaves reduzam o custo restante",
          "explain": "A troca observada inclui menos bytes lidos e maior latência de gravação. Mais chaves podem aumentar o custo de manutenção e não equilibram, por si sós, uma carga assimétrica."
        }
      ]
    },
    "predictive": {
      "prompt": "A otimização preditiva está habilitada para a tabela gerenciada elegível. Também existe um job agendado de `OPTIMIZE`. O que o operador deve verificar?",
      "choices": [
        {
          "label": "Pressuponha que habilitar a configuração executou uma otimização e exclua o job sem consultar o histórico.",
          "verdict": "avoid",
          "outcome": "A tabela pode ficar sem a manutenção esperada",
          "explain": "Alterar a configuração não comprova que uma operação específica foi concluída. Primeiro, revise o estado efetivo e o histórico de operações."
        },
        {
          "label": "Inspecione a configuração efetiva, a elegibilidade da tabela, os commits e o histórico de operações antes de decidir se o job agendado duplica trabalho.",
          "verdict": "best",
          "outcome": "A responsabilidade pela manutenção se baseia no comportamento observado da plataforma",
          "explain": "A configuração não comprova que uma operação acabou de ocorrer. Antes de adicionar ou remover manutenção agendada, o operador precisa entender o comportamento existente."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Combinar clustering com particionamento ou Z-order.** Verifique o layout existente da tabela e use uma estratégia compatível, em vez de sobrepor mecanismos incompatíveis.
- **Tratar a alteração de uma chave como uma regravação concluída.** Agende ou verifique a operação de manutenção que aplica clustering fisicamente aos dados elegíveis.
- **Escolher chaves apenas pela intuição.** Confirme-as com base nos padrões reais de filtro e em medições de consultas representativas.
- **Presumir que o Predictive optimization se aplica a tabelas externas.** Confirme que a tabela é uma tabela gerenciada compatível pelo Unity Catalog.
- **Esperar manutenção imediata após habilitar uma configuração.** Valide os pré-requisitos e aguarde o processo assíncrono documentado avaliar a tabela.
:::

:::exam-lens Foco do exame
- Explique como o Liquid clustering difere do particionamento fixo e do Z-ordering.
- Reconheça que as chaves de clustering podem evoluir conforme os padrões de acesso mudam.
- Diferencie a configuração do layout da tabela da operação que aplica clustering aos arquivos.
- Identifique o Predictive optimization como manutenção automatizada para tabelas gerenciadas elegíveis.
- Relacione o tipo de governança da tabela e as evidências da carga de trabalho à abordagem de manutenção adequada.
:::

## Resumo

- O Liquid clustering usa chaves para organizar dados e melhorar o data skipping para filtros relevantes.
- Ele substitui o particionamento e o Z-ordering em tabelas compatíveis com clustering e não pode ser combinado com eles.
- Atualizar as chaves e aplicar clustering aos arquivos são etapas separadas.
- O Predictive optimization automatiza operações de manutenção documentadas em tabelas gerenciadas elegíveis.
- Verifique o tipo da tabela, as configurações efetivas, a carga de trabalho e os resultados medidos antes de alterar o layout de produção.
