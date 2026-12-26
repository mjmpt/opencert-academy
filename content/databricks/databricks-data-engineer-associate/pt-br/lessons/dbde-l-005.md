---
id: dbde-l-005
exam: databricks-data-engineer-associate
objective_ids:
- dbde-ing-3
lang: pt-br
title: Gerenciar a aplicação e a evolução de esquemas do Auto Loader
summary: Separe a inferência de esquema, a evolução de esquema, os valores resgatados e o progresso do checkpoint ao operar o Auto Loader.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/ingestion/cloud-object-storage/auto-loader/schema
  title: Configure schema inference and evolution in Auto Loader
  checked: '2026-12-13'
  expect:
  - cloudFiles.schemaEvolutionMode
  - schemaLocation
- url: https://docs.databricks.com/aws/en/ingestion/cloud-object-storage/auto-loader/type-widening
  title: Automatic type widening with Auto Loader
  expect:
  - addNewColumnsWithTypeWidening
  - Public Preview in Databricks Runtime 16.4
  checked: '2026-12-13'
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
---

:::brief Cenário
Uma empresa de logística ingere arquivos de eventos de transportadoras com o Auto Loader. Uma transportadora adiciona `dock_code` aos registros JSON, enquanto outra envia uma string onde o esquema acordado especifica um inteiro. O pipeline para durante o período da manhã reservado às entregas. O engenheiro precisa entender onde ocorre a inferência, escolher um modo de evolução e reiniciar sem descartar dados inesperados.
:::

## O que você precisa saber

### A inferência de esquema é um contrato de entrada durável
O Auto Loader descobre arquivos de forma incremental e pode inferir um esquema, em vez de exigir um esquema mantido manualmente antes da primeira execução. Inferência não é o mesmo que uma garantia de qualidade dos dados. Para JSON, CSV e XML, cujos arquivos não codificam tipos de maneira padronizada, o Auto Loader infere colunas como strings por padrão. Isso evita escolher silenciosamente um tipo restrito com base em uma amostra inicial, mas a lógica downstream precisa analisar e validar os valores. Parquet e Avro contêm informações de tipo; o Auto Loader amostra arquivos e mescla os esquemas observados. Portanto, um pipeline deve explicitar os tipos esperados na camada em que o contrato de negócio é aplicado.

As informações do esquema são armazenadas separadamente do checkpoint do fluxo no `cloudFiles.schemaLocation` configurado, em um diretório `_schemas`. O local do esquema registra a forma evolutiva da entrada. O checkpoint acompanha o progresso do fluxo. Esses locais têm funções diferentes e ambos devem persistir entre reinicializações. Recriá-los sem cuidado pode causar reprocessamento, perda do histórico do esquema ou um fluxo que se comporta como uma nova ingestão. Dê a cada carga de trabalho de origem independente seu próprio checkpoint e local de esquema. Não os compartilhe entre prefixos ou tabelas sem relação entre si.

### Os modos de evolução controlam o que acontece quando os campos mudam
Com `addNewColumns`, o Auto Loader detecta colunas adicionadas, atualiza o local do esquema e então para com `UnknownFieldException`. O fluxo precisa ser reiniciado para processar dados com o novo esquema. Essa parada deliberada dá à orquestração do pipeline a oportunidade de reiniciar, preservando a visibilidade da mudança de esquema. Por padrão, ela não amplia campos existentes. Uma coluna que muda de inteiro para string não é simplesmente aceita como uma adição compatível.

Com `rescue`, o fluxo não evolui o esquema declarado para novas colunas. Campos inesperados são mantidos na coluna de dados resgatados, permitindo que os operadores os inspecionem sem parar o fluxo. Isso prioriza a continuidade em vez do acesso estruturado imediato. `failOnNewColumns` para diante de um novo campo e não atualiza o esquema automaticamente, então um operador precisa alterar o esquema fornecido ou resolver a entrada problemática. `none` ignora novos campos, a menos que uma coluna de dados resgatados esteja configurada. Essas opções expressam diferentes tolerâncias a riscos, não apenas conveniência.

Quando um esquema é fornecido diretamente, o comportamento padrão de evolução difere do caso sem esquema. Um esquema fornecido usa `none` por padrão, enquanto a inferência sem esquema fornecido usa `addNewColumns` por padrão. Além disso, `addNewColumns` não é permitido quando o esquema é fornecido explicitamente; dicas de esquema podem orientar a inferência mantendo o padrão de evolução. Durante a revisão, confirme em conjunto o modo e as entradas do esquema. O nome de um modo, por si só, não informa o que acontece quando um campo muda de tipo.

### Lote e streaming são opções de execução separadas
O Auto Loader é usado com frequência por meio do Structured Streaming, no qual a origem é processada de forma incremental e os checkpoints acompanham o progresso. Ele também aceita padrões de execução no estilo de lote. Em ambos os casos, o comportamento de evolução do esquema deve ser planejado junto com a orquestração. A Databricks recomenda configurar os fluxos com Lakeflow Jobs para que sejam reiniciados após a exceção de mudança de esquema. O operador deve saber se uma execução agendada é um lote executado uma única vez, um fluxo em execução contínua ou uma atualização gerenciada por pipeline. Uma política de reinicialização que tenta novamente indefinidamente sem gerar alertas pode ocultar uma mudança repetida de esquema inválida.

| Modo | Resultado de uma nova coluna | Melhor uso operacional |
|---|---|---|
| `addNewColumns` | O esquema é atualizado, o fluxo para e precisa ser reiniciado | Aceitar campos aditivos com reinicialização automática revisada |
| `rescue` | O campo inesperado é armazenado nos dados resgatados | Manter a ingestão em execução enquanto as mudanças são analisadas |
| `failOnNewColumns` | O fluxo para sem atualização automática do esquema | Exigir aprovação explícita do esquema antes de continuar |
| `none` | Novos campos são ignorados, a menos que a coluna de resgate esteja habilitada | Contrato estável no qual campos não modelados são excluídos intencionalmente |

## Como funciona na prática

A equipe de logística configura uma leitura em streaming para JSON. O diretório do esquema e o checkpoint ficam em armazenamento durável e específico para a carga de trabalho. A gravação na tabela é ilustrativa; o controle principal está nas opções da origem e na configuração do trabalho, que considera reinicializações:

```python
from pyspark.sql import functions as F

source = (spark.readStream
    .format("cloudFiles")
    .option("cloudFiles.format", "json")
    .option("cloudFiles.schemaLocation", "/Volumes/main/ops/schema/carrier_events")
    .option("cloudFiles.schemaEvolutionMode", "addNewColumns")
    .option("cloudFiles.rescuedDataColumn", "_rescued_data")
    .load("/Volumes/main/landing/carrier_events"))

(source.writeStream
    .option("checkpointLocation", "/Volumes/main/ops/checkpoints/carrier_events")
    .toTable("main.bronze.carrier_events"))
```

A equipe da plataforma testa o primeiro lote com arquivos históricos representativos. Ela inspeciona os nomes das colunas inferidas, os tipos de dados e a coluna de resgate. Também verifica se o trabalho consegue reiniciar usando o mesmo checkpoint e local de esquema. Em produção, o novo campo `dock_code` aciona um `UnknownFieldException` no modo `addNewColumns` após a atualização do esquema. O Lakeflow Job reinicia a tarefa, disponibilizando o novo campo. A falha da primeira reinicialização pode ser observada e deve estar prevista no monitoramento, em vez de ser tratada como uma interrupção misteriosa.

A incompatibilidade de inteiro para string exige tratamento separado. Adicionar colunas não altera o tipo de um campo existente. Dependendo do formato e do comportamento configurado, dados incompatíveis podem ser resgatados em vez de convertidos silenciosamente. O engenheiro deve inspecionar `_rescued_data`, identificar os registros de origem e decidir se o produtor violou o contrato. Uma conversão de tipo com cast na transformação silver só deve tratar strings numéricas válidas depois que uma regra de qualidade sinalizar os valores malformados. Converter às cegas e descartar as linhas inválidas transformaria uma mudança upstream em perda silenciosa.

A evolução do esquema deve ter um responsável. O produtor de dados é responsável pelo contrato e deve comunicar adições de campos ou mudanças de tipo planejadas. O responsável pela ingestão decide se um novo campo pertence ao bronze e como expô-lo downstream. O consumidor da tabela decide quando uma mudança é segura para painéis e modelos. Para mudanças incompatíveis, versione o feed de origem ou prepare o esquema alterado separadamente. Essas práticas impedem que uma atualização aditiva automática se torne uma mudança incompatível downstream sem revisão.

Use o campo de dados resgatados como evidência, não como substituto permanente do gerenciamento de esquemas. Crie uma consulta de revisão que amostre os valores resgatados, agrupe-os por arquivo de origem e informe as chaves inesperadas ao responsável. Depois que o contrato for atualizado, promova os campos para colunas tipadas e mantenha uma amostra de regressão. Isso oferece um exemplo concreto de entrada para a próxima mudança no pipeline. Mantenha a amostra representativa, mas sem segredos de clientes ou dados pessoais desnecessários.

:::predict Um produtor adiciona um campo e o fluxo para nessa alteração. Um colega quer excluir o checkpoint. Que informações o operador deve obter primeiro?
Inspecione o esquema detectado, o comportamento configurado para evolução e o erro real. Decida se o campo foi aprovado para o destino. Preserve o estado de processamento enquanto a alteração de esquema é resolvida.
:::

:::warning Armadilhas comuns
- **Tratar a inferência de esquema como aplicação de tipos.** Valide os tipos de dados e as restrições de negócio downstream.
- **Compartilhar locais de esquema ou checkpoint.** Isole o estado de cada carga de trabalho de origem independente.
- **Esperar que um modo aditivo altere tipos existentes.** Trate mudanças de tipo como eventos do contrato.
- **Ignorar a reinicialização esperada.** Configure a recuperação do trabalho e gere alertas para falhas repetidas.
- **Escolher `none` sem considerar a perda de dados.** Novos campos podem ser ignorados, a menos que o resgate esteja configurado.
:::

:::exam-lens Foco no exame
- Identifique onde o Auto Loader persiste o esquema e o progresso do streaming.
- Preveja o comportamento quando surgir um novo campo em cada modo de evolução.
- Diferencie a evolução aditiva de colunas de uma mudança de tipo.
- Selecione uma estratégia de reinicialização e resgate que preserve evidências e controle o impacto downstream.
:::

## Resumo

- O Auto Loader armazena o histórico do esquema em `schemaLocation` e o progresso em um checkpoint.
- Por padrão, os campos JSON são inferidos como strings; a inferência não valida o significado de negócio.
- `addNewColumns` atualiza o esquema e para o fluxo para que seja reiniciado quando surgem novas colunas.
- O modo de resgate preserva campos inesperados sem evoluir o esquema declarado.
- Os caminhos do esquema e do checkpoint devem ser duráveis e isolados por carga de trabalho.
