---
id: dbde-l-010
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-xform-1
lang: pt-br
title: Limpar registros Bronze em um DataFrame Silver padronizado
summary: Normalize e valide registros Bronze com tipos explícitos, filtros e um fluxo mensurável para exceções.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/pyspark/basics
  title: PySpark basics
  checked: '2026-12-13'
  expect:
  - perform basic transformations including row and column operations
- url: https://docs.databricks.com/aws/en/data-engineering/batch-vs-streaming
  title: Batch vs. streaming data processing in Databricks
  checked: '2026-12-13'
  expect:
  - Batch and streaming are two data processing semantics
  - typically involves both stateless processing
  - Materialized view flow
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
Um distribuidor regional de alimentos recebe todas as noites exportações de pedidos das lojas. Os registros Bronze contêm identificadores preenchidos com espaços, strings de timestamp inconsistentes, quantidades inválidas e algumas transações de teste. A equipe de operações precisa de uma tabela Silver com linhas tipadas e validadas em que os analistas possam confiar. O engenheiro de plantão deve limpar a fonte sem ocultar dados rejeitados nem alterar o significado de pedidos legítimos.
:::

## O que você precisa saber
### Responsabilidades de Bronze e Silver
Bronze é a camada de entrada retida. Ela preserva os detalhes da fonte e permite reprocessamento ou investigação. Silver aplica transformações em linhas e colunas que tornam os dados consistentes para junções e regras de negócio posteriores. Uma tabela Silver limpa não é simplesmente uma cópia com nomes mais bonitos. Seu esquema, política para valores nulos, regras de filtragem e valores aceitos precisam ser explícitos. Preserve os identificadores da fonte e os metadados de ingestão quando eles ajudarem na linhagem e na solução de problemas.

DataFrames do Databricks representam dados tabulares distribuídos. Transformações como `select`, `withColumn`, `filter` e `drop` descrevem um novo resultado. Elas não alteram o DataFrame de origem. O Spark pode otimizar uma cadeia antes da execução, e uma ação, como gravar o resultado, aciona o processamento. Essa distinção ajuda a diagnosticar um notebook que parece executar rapidamente até que um comando de exibição ou gravação seja executado.

### Defina deliberadamente os tipos e a política para valores nulos
A inferência de esquema é conveniente para exploração, mas transformações de produção não devem depender de amostras ocasionais. Uma quantidade em formato de string, como `"12"`, pode ser convertida para um inteiro, enquanto um valor como `"twelve"` não pode ser interpretado dessa forma. Uma conversão de tipo pode produzir null para uma entrada inválida, conforme o comportamento aplicável. Meça os valores inválidos antes de decidir se deve rejeitá-los, colocá-los em quarentena ou corrigi-los. Não preencha silenciosamente todo valor nulo com zero. Zero é um valor de negócio, enquanto null pode significar desconhecido ou ausente.

As condições de filtro devem expressar a regra de negócio, e não apenas fazer uma contagem parecer plausível. Por exemplo, um pedido com quantidade maior que zero pode ser válido, mas uma quantidade negativa pode representar uma devolução em outra fonte. Confirme a semântica com o responsável pelos dados. Coloque entre parênteses as múltiplas condições booleanas e use expressões de coluna do Spark. Um `and` do Python não combina predicados de colunas do Spark como pretendido; use `&` e `|` com parênteses.

### Mantenha a transformação auditável
Selecione explicitamente as colunas necessárias. Isso limita a propagação acidental de campos pessoais ou operacionais e torna as alterações de esquema visíveis na revisão. Renomeie nomes específicos da fonte conforme a convenção do destino. Adicione colunas derivadas somente quando seu significado estiver documentado. Retenha registros rejeitados em um fluxo controlado de quarentena quando forem necessárias investigação ou correção. Se a política permitir descartar linhas inválidas, publique contagens e limites para que uma regressão na qualidade da fonte fique visível.

Uma gravação Silver deve poder ser repetida para o modelo de processamento escolhido. Uma reconstrução em lote pode substituir um destino definido se o pipeline for responsável por esse destino e a operação for deliberada. O processamento incremental precisa de uma estratégia explícita para registros novos e corrigidos. Esta lição se concentra em transformações de limpeza, não em tratar toda gravação como uma inclusão de dados. Confirme a tabela de destino, o catálogo, o esquema e o modo de gravação antes da execução.

### Tabela de decisões
| Necessidade | Escolha de transformação | Pergunta para revisão |
|---|---|---|
| Normalizar o nome de um campo da fonte | `withColumnRenamed` ou alias explícito com `select` | Os consumidores posteriores usarão o nome de destino? |
| Converter um valor para um tipo estável | `cast` com verificações de valores inválidos | O que acontece quando a conversão falha? |
| Excluir registros conforme uma regra | `filter` ou `where` | A condição foi aprovada e pode ser medida? |
| Remover campos confidenciais ou não utilizados | `select` ou `drop` explícito | O esquema de saída contém apenas o necessário? |
| Preservar linhas malformadas da fonte | DataFrame de quarentena separado | Um operador consegue rastrear uma linha rejeitada? |

## Como funciona na prática
Primeiro, o engenheiro lê a tabela Bronze governada e inspeciona seu esquema e os valores de amostra. O código abaixo produz um DataFrame candidato. Ele usa expressões de trim e cast e, em seguida, separa as linhas válidas das que precisam ser revisadas. O exemplo pressupõe que a quantidade da fonte é uma string e que quantidades iguais ou menores que zero são inválidas para este fluxo específico de pedidos. Essa é uma regra documentada da fonte, não uma regra universal para dados de vendas.

```python
from pyspark.sql import functions as F

bronze = spark.table("ops.bronze.store_orders")
normalized = (bronze
    .select(
        F.trim("store_code").alias("store_id"),
        F.trim("order_id").alias("order_id"),
        F.to_timestamp("ordered_at").alias("ordered_at"),
        F.col("quantity").cast("int").alias("quantity"),
        F.col("unit_price").cast("decimal(12,2)").alias("unit_price"),
        "_rescued_data", "_ingested_at"))
valid = normalized.filter(
    F.col("store_id").isNotNull() &
    (F.length("store_id") > 0) &
    F.col("order_id").isNotNull() &
    F.col("ordered_at").isNotNull() &
    (F.col("quantity") > 0) &
    (F.col("unit_price") >= 0))
rejected = normalized.filter(~(
    F.col("store_id").isNotNull() &
    (F.length("store_id") > 0) &
    F.col("order_id").isNotNull() &
    F.col("ordered_at").isNotNull() &
    (F.col("quantity") > 0) &
    (F.col("unit_price") >= 0)))
```

Em produção, evite duplicar um predicado longo se ele puder ficar inconsistente. Uma opção é calcular uma vez um indicador de validação nomeado e, em seguida, separá-lo. Verifique como os valores nulos se comportam no predicado: comparações SQL com null resultam em desconhecido, não em verdadeiro. Portanto, a condição de aceitação precisa de verificações explícitas para valores não nulos nos campos obrigatórios. Compare as contagens válidas e rejeitadas com a contagem da fonte e investigue mudanças inesperadas antes de gravar.

```python
checked = normalized.withColumn(
    "is_valid",
    F.col("store_id").isNotNull() & (F.length("store_id") > 0) &
    F.col("order_id").isNotNull() & F.col("ordered_at").isNotNull() &
    F.col("quantity").isNotNull() & (F.col("quantity") > 0) &
    F.col("unit_price").isNotNull() & (F.col("unit_price") >= 0))
valid = checked.filter("is_valid").drop("is_valid")
rejected = checked.filter("NOT is_valid").drop("is_valid")
```

A equipe registra a contagem de linhas da fonte, válidas e rejeitadas em cada execução. Ela coleta amostras de registros rejeitados sem expor dados confidenciais na saída do notebook. Um aumento repentino nas falhas de conversão pode indicar uma mudança no formato upstream, e não atividade comercial inválida. O operador pausa a etapa de publicação e contata o responsável pela fonte. Somente depois de compreender o esquema e a política de exceções, o trabalho grava a saída Silver.

Para uma atualização completa intencional, o responsável pelo pipeline pode usar uma estratégia controlada de sobrescrita adequada à tabela de destino e ao runtime. Para atualizações contínuas, escolha um padrão de merge ou append conforme a semântica de alterações da fonte. Não altere os modos de gravação para fazer um trabalho com falha passar sem compreender a propriedade da tabela e as expectativas dos sistemas posteriores. Um notebook de transformação deve ser revisado junto com o contrato da tabela, as métricas de qualidade e a configuração do trabalho.

:::predict Uma transformação Silver converte um valor inválido em nulo. O total diário final ainda parece plausível. Que evidência mostraria se essa conversão retirou valores monetários do relatório?
Mantenha o identificador da linha de origem e o valor bruto junto ao resultado da análise. Reconcilie todas as linhas de entrada com as linhas aceitas e rejeitadas, depois compare os valores do subconjunto válido. Um nulo pode desaparecer de uma soma sem fazer a consulta falhar. Por exemplo, um separador monetário inesperado pode afetar um fornecedor inteiro e deixar os demais inalterados. Agrupe as falhas por origem e formato. Confirme com o responsável a convenção decimal esperada antes de corrigir. Reprocesse as chaves afetadas e verifique se cada uma aparece uma única vez nos dados aceitos.
:::

```oca-lab
{
  "id": "dbde-010-review",
  "type": "branch",
  "title": "Resolva uma conversão de valor monetário",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Um fornecedor envia uma vírgula onde o analisador espera um ponto decimal. O que o engenheiro deve preservar?",
      "choices": [
        {
          "label": "Mantenha o valor original e a chave do fornecedor no conjunto de rejeitados.",
          "verdict": "best",
          "outcome": "A correção pode ser rastreada até a origem.",
          "explain": "Um separador pode ter significados diferentes entre formatos.",
          "next": "second"
        },
        {
          "label": "Substitua cada conversão que falhar por zero.",
          "verdict": "avoid",
          "outcome": "O relatório registra um valor inventado.",
          "explain": "Uma falha de análise não comprova saldo zero."
        }
      ]
    },
    "second": {
      "prompt": "O fornecedor confirma o formato. Como a correção deve ser verificada?",
      "choices": [
        {
          "label": "Reconcilie valores conhecidos e IDs de linha após um reprocessamento restrito.",
          "verdict": "best",
          "outcome": "A verificação cobre a precisão dos valores e gravações duplicadas.",
          "explain": "Uma nova tentativa pode corrigir o valor e duplicar a linha."
        },
        {
          "label": "Verifique apenas se não há nenhum campo nulo.",
          "verdict": "avoid",
          "outcome": "Valores incorretos ainda podem passar.",
          "explain": "Completude não comprova precisão numérica."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Converter tipos sem medir as falhas.** Conte os resultados null após a conversão e retenha os dados rejeitados da fonte para revisão.
- **Preencher valores nulos com constantes convenientes.** Use um valor padrão somente quando o significado de negócio permitir.
- **Filtrar registros com base em suposições.** Confirme com o responsável pelos dados a semântica de devoluções, cancelamentos e correções.
- **Usar `and` entre colunas do Spark.** Use expressões de coluna entre parênteses, unidas com `&` ou `|`.
- **Selecionar todas as colunas da fonte.** Defina o contrato Silver e mantenha apenas os campos necessários para seus consumidores.
- **Gravar antes de inspecionar as contagens.** Compare os totais de entrada, aceitos e rejeitados antes de publicar.
:::

:::exam-lens Foco do exame
- Explique como filtros, expressões de coluna, conversões de tipo e projeções criam um DataFrame padronizado.
- Reconheça que as transformações são avaliadas quando uma ação exige resultados.
- Escolha uma resposta explícita para valores malformados e nulos.
- Preserve a diferença entre a retenção da fonte e a saída Silver curada.
:::

## Resumo
- Use Bronze como fonte rastreável e defina explicitamente o contrato Silver.
- Converta e normalize campos somente com uma política conhecida para valores inválidos.
- Mantenha as linhas aceitas e rejeitadas observáveis.
- Use transformações de DataFrame para selecionar, derivar e filtrar registros.
- Verifique as contagens e a semântica do destino antes de gravar dados curados.
