---
id: dbde-l-011
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-xform-2
lang: pt-br
title: Combine DataFrames sem alterar a granularidade pretendida
summary: Alinhe os esquemas dos feeds, selecione a semântica de junção e valide a cardinalidade das chaves antes de publicar um conjunto de dados
  combinado.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/pyspark/basics
  title: PySpark basics
  checked: '2026-12-13'
  expect:
  - perform basic transformations including row and column operations
- url: https://docs.databricks.com/aws/en/sql/language-manual/sql-ref-syntax-qry-select-join
  title: JOIN
  checked: '2026-12-13'
  expect:
  - Returns the rows that have matching values
  - Returns all values from the left table reference
  - If you omit the join_criteria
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
Um grupo de faturamento de saúde combina linhas de reivindicações de duas clínicas adquiridas. Os feeds têm conceitos correspondentes, mas a ordem das colunas é diferente, e uma dimensão de prestadores contém várias linhas históricas por prestador. O primeiro resultado combinado duplica inesperadamente alguns valores de reivindicações. O engenheiro de dados precisa escolher uma estratégia de união e uma condição de junção que preservem a granularidade pretendida e revelem os registros sem correspondência.
:::

## O que você precisa saber
### Union acrescenta linhas, não corresponde registros
Uma união combina linhas de DataFrames compatíveis. Ela não é uma junção relacional e não deduplica registros. No PySpark, `union` resolve as colunas por posição, portanto esquemas iguais em ordens diferentes podem colocar valores sob nomes incorretos. `unionByName` é mais seguro quando os layouts de entrada variam, desde que os nomes e tipos das colunas tenham sido verificados. Alinhe os tipos e defina uma projeção canônica antes de combinar as fontes. Adicionar colunas ausentes como nulas é uma decisão deliberada sobre o esquema, não um substituto para validar o feed.

Uma união também preserva linhas duplicadas. Se a mesma reivindicação chegar nos dois feeds das clínicas, o resultado poderá conter duas cópias. A deduplicação exige uma chave de negócio e uma regra para escolher o registro oficial. `distinct` sem critérios remove apenas linhas idênticas em todas as colunas selecionadas. Se IDs de reivindicação duplicados diferirem em uma marca temporal ou status, `distinct` manterá ambos. Defina primeiro a granularidade de destino, como uma linha por clínica e linha de reivindicação, e então aplique um tratamento determinístico de conflitos.

### As junções dependem das chaves e da cardinalidade
Uma junção combina colunas de linhas que satisfazem uma condição. Uma junção interna mantém os pares correspondentes. Uma junção à esquerda mantém todas as linhas do lado esquerdo e preenche com valores nulos os valores ausentes do lado direito. Se o lado direito tiver várias correspondências para uma chave, uma linha da esquerda aparecerá várias vezes. Essa costuma ser a causa de totais inflados. Antes de fazer a junção, conte as linhas por chave em cada lado e decida se o lado direito precisa ser reduzido a uma linha por chave.

Use condições de junção explícitas. Uma junção sem critérios pode se comportar como uma junção cruzada, produzindo todos os pares possíveis. Uma junção natural infere sua condição a partir de todas as colunas com o mesmo nome, o que pode mudar quando um campo é adicionado ao esquema. Na modelagem de produção, chaves explícitas tornam a relação pretendida verificável. Se as duas entradas contiverem uma coluna chamada `status`, qualifique-a com aliases ou projete o valor desejado antes de selecionar o resultado.

Uma junção semi retorna linhas do lado esquerdo que têm correspondência, sem adicionar colunas do lado direito. Uma junção anti retorna linhas do lado esquerdo sem correspondência. Elas são úteis para verificações de existência e relatórios de exceções. Podem evitar a criação de colunas de saída duplicadas quando a tabela direita serve apenas como teste de associação. Escolha com base em a saída precisar de atributos do lado direito ou apenas do status de correspondência.

### Valide a granularidade antes de agregar
Anote o que cada linha representa antes e depois de cada operação. Para linhas de reivindicação, a granularidade pode ser clínica, ID da reivindicação e número da linha. Para uma dimensão de prestadores, a junção desejada pode exigir um filtro de registro atual ou uma condição de data de vigência. Fazer a junção apenas pelo ID do prestador pode corresponder a versões históricas e também aos valores atuais. Uma junção sintaticamente válida ainda pode estar semanticamente errada.

Inspecione as contagens em pontos úteis: linhas de origem, linhas após a união, linhas correspondentes, linhas sem correspondência e linhas de saída. Compare as somas de medidas estáveis antes e depois das operações que deveriam preservá-las. Se uma junção deve enriquecer linhas individualmente, a contagem de linhas de saída não deve aumentar. Se aumentar, inspecione as chaves duplicadas e o predicado exato. Isso é validação da qualidade dos dados, não uma garantia fornecida pelo Spark.

### Tabela comparativa
| Operação | Comportamento das linhas | Use quando |
|---|---|---|
| `unionByName` | Acrescenta linhas, correspondendo colunas nomeadas | Combinar feeds equivalentes com contratos alinhados |
| Junção interna | Mantém pares correspondentes | Somente entidades correspondentes devem estar na saída |
| Junção à esquerda | Mantém todas as linhas da esquerda e adiciona valores correspondentes da direita | O lado esquerdo define a população de saída |
| Junção semi | Mantém apenas as linhas correspondentes da esquerda | O lado direito é um filtro de existência |
| Junção anti | Mantém linhas da esquerda sem correspondência | Encontrar registros ausentes de dimensão ou referência |

## Como funciona na prática
As clínicas entregam linhas de reivindicação com ordens de coluna diferentes. Normalize cada feed para usar as mesmas colunas nomeadas e tipos compatíveis e, em seguida, acrescente as linhas. A dimensão é filtrada para manter uma única linha atual aprovada por prestador antes do enriquecimento. Aqui, o valor nulo de `effective_to` é a representação acordada de uma linha atual. Valide essa premissa em relação ao contrato da fonte.

```python
from pyspark.sql import functions as F

north = (spark.table("billing.bronze.north_claims")
    .select(
        F.col("claim_id").cast("string").alias("claim_id"),
        F.col("line_no").cast("int").alias("line_no"),
        F.col("provider_id").cast("string").alias("provider_id"),
        F.col("amount").cast("decimal(12,2)").alias("amount"),
        F.lit("north").alias("clinic")))
south = (spark.table("billing.bronze.south_claims")
    .select(
        F.col("provider").cast("string").alias("provider_id"),
        F.col("amount_paid").cast("decimal(12,2)").alias("amount"),
        F.col("claim").cast("string").alias("claim_id"),
        F.col("line").cast("int").alias("line_no"),
        F.lit("south").alias("clinic")))
claims = north.unionByName(south)
current_provider = (spark.table("billing.silver.providers")
    .filter(F.col("effective_to").isNull())
    .select("provider_id", "display_name", "network"))
result = (claims.alias("c")
    .join(current_provider.alias("p"), on="provider_id", how="left")
    .select("clinic", "claim_id", "line_no", "provider_id",
            "display_name", "network", "amount"))
```

Antes da publicação, verifique se os IDs dos prestadores atuais são únicos. Uma contagem agrupada por `provider_id` não deve mostrar nenhuma chave com mais de uma linha. Se mostrar, pare e resolva a regra da dimensão. Não adicione `dropDuplicates` como solução rápida, pois o Spark poderá manter uma linha arbitrária quando nenhuma ordenação determinística for especificada. Se a fonte tiver datas de vigência, escolha o registro correto com base na data da reivindicação ou use uma dimensão atual mantida conforme o modelo acordado.

O engenheiro também cria um relatório de registros sem correspondência fazendo uma junção anti entre as reivindicações e os prestadores válidos. Esse relatório preserva os campos da reivindicação para correção, sem atribuir um nome de prestador inventado. Uma contagem separada de correspondências e a contagem de saída comprovam se a junção à esquerda alterou a granularidade das reivindicações. Essas verificações devem ser executadas em dados representativos e monitoradas no job de produção.

```python
unmatched = claims.join(current_provider, on="provider_id", how="left_anti")
key_check = (current_provider.groupBy("provider_id")
    .count().filter(F.col("count") > 1))
print("claims", claims.count())
print("enriched", result.count())
print("unmatched", unmatched.count())
print("duplicate dimension keys", key_check.count())
```

O código usa `count()` para maior clareza, mas ações repetidas podem acionar leituras repetidas. Em um pipeline de produção, planeje as métricas ou os resultados intermediários persistidos de acordo com o volume e o custo. A decisão de armazenar em cache, criar um checkpoint ou materializar dados é independente da correção da junção. Vincule a lógica de validação à execução do job para que um revisor possa ver quais dados foram avaliados.

Para um segundo feed com um novo atributo opcional, alinhe deliberadamente o esquema de destino. Com `unionByName` e as colunas ausentes habilitadas, os campos ausentes podem ser preenchidos com valores nulos, mas o contrato de saída deve definir esse comportamento. Se uma nova coluna for inesperada, rejeitar ou colocar o feed em quarentena pode ser mais seguro do que expandir o modelo silenciosamente. A evolução do esquema deve seguir a governança da tabela e o processo de alteração para consumidores.

:::predict Uma solicitação tem três linhas e dois eventos de status. Ao juntar os conjuntos pelo identificador da solicitação, surgem seis linhas. É possível somá-las como linhas da solicitação?
Agora cada linha aparece uma vez para cada evento de status. Selecione o status aplicável ou agregue os eventos para obter uma linha por solicitação antes da junção. Compare as chaves das linhas e o total com as três linhas originais.
:::

:::warning Erros comuns
- **Usar união posicional com colunas reordenadas.** Projete as duas fontes e use `unionByName` para alinhamento por nome.
- **Esperar que a união remova duplicatas.** Defina a chave de negócio e uma regra determinística para conflitos.
- **Fazer a junção com uma dimensão não exclusiva.** Verifique a cardinalidade das chaves do lado direito antes do enriquecimento.
- **Deixar implícita a condição de junção.** Declare explicitamente as chaves pretendidas e qualifique os nomes sobrepostos.
- **Agregar antes de confirmar a granularidade.** Meça as contagens de linhas e os totais estáveis ao redor da junção.
- **Descartar registros sem correspondência sem análise.** Preserve-os em um fluxo de exceção quando a população do lado esquerdo for relevante.
:::

:::exam-lens Foco do exame
- Diferencie o acréscimo de linhas com union da correspondência de linhas com junções.
- Escolha o comportamento interno, à esquerda, semi ou anti de acordo com a população de saída desejada.
- Diagnostique a multiplicação de linhas examinando chaves duplicadas e a cardinalidade da junção.
- Alinhe esquemas e use condições explícitas para obter resultados previsíveis.
:::

## Resumo
- Normalize os nomes e tipos das colunas antes de unir feeds relacionados.
- Union acrescenta linhas e não as deduplica.
- A cardinalidade da saída de uma junção depende da exclusividade das chaves e do tipo de junção.
- Use junções semi e anti para verificar presença e encontrar registros sem correspondência.
- Valide a granularidade, as contagens e as medidas antes de publicar.
