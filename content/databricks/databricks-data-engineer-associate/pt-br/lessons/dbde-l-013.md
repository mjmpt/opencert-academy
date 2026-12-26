---
id: dbde-l-013
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-xform-4
lang: pt-br
title: Remova registros duplicados e agregue na granularidade correta
summary: Remova registros duplicados e agregue na granularidade correta.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/pyspark/reference/classes/dataframe/dropDuplicates
  title: DataFrame dropDuplicates reference
  checked: '2026-12-13'
  expect:
  - List of columns to use for duplicate comparison
- url: https://docs.databricks.com/aws/en/structured-streaming/deduplication
  title: Deduplicate streaming records
  checked: '2026-12-13'
  expect:
  - Drop exact duplicate records
  - The operator doesn’t evict state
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
Um distribuidor regional de alimentos recebe eventos repetidos de ponto de venda após os terminais das lojas se reconectarem. O setor financeiro também precisa de totais diários por loja e produto, enquanto os auditores exigem uma explicação reproduzível de como as novas tentativas foram tratadas. O engenheiro de dados precisa definir a identidade do evento antes da agregação, preservar vendas repetidas legítimas e explicitar a granularidade da saída.
:::

## O que você precisa saber

### Comece pela identidade do registro
A remoção de duplicatas é uma regra de negócio expressa por uma chave. Duas linhas só são duplicatas quando os campos escolhidos representam o mesmo evento conforme o contrato da fonte. Um ID de transação pode ser suficiente se a fonte garantir unicidade global. Se os IDs forem únicos apenas dentro de uma loja, a chave precisa incluir a loja. Incluir atributos mutáveis, como valor ou nome do cliente, pode fazer com que uma cópia corrigida sobreviva como um segundo evento. Deixar esses atributos de fora significa que a linha mantida pode ser arbitrária quando chegarem versões conflitantes. Identifique se a fonte está reenviando eventos idênticos ou enviando revisões. Revisões precisam de ordenação e lógica de atualização, não de remoção cega de duplicatas.

Para um DataFrame em lote, `dropDuplicates()` compara todas as colunas por padrão. O fornecimento de um subconjunto compara apenas os campos listados. A operação retorna um DataFrame, portanto atribua o resultado e continue a transformação a partir dele. Ela não indica qual linha conflitante é a mais recente. Quando uma regra diz “manter a versão mais recente”, use uma janela ordenada por um carimbo de data e hora do evento confiável e por um critério de desempate estável, depois filtre pelo número da linha igual a um. Documente como os empates e os identificadores nulos são tratados.

### Agregações e granularidade
Uma agregação agrupa linhas por colunas-chave e calcula medidas como contagens, somas, mínimos e máximos. As colunas de agrupamento definem a granularidade da saída. Se o requisito for uma linha por data comercial, loja e item, agrupe exatamente por esses valores. Adicione campos como forma de pagamento somente quando a saída desejada precisar dividir os totais por forma de pagamento. Um defeito comum é incluir uma coluna descritiva na lista de agrupamento, produzindo acidentalmente várias linhas quando as partes interessadas esperavam uma.

Agregue após a remoção de duplicatas quando eventos duplicados da fonte inflariam as medidas. Valide ambas as etapas: compare as contagens de eventos de entrada e distintos, e reconcilie as somas com um relatório confiável da fonte. Um total que parece plausível ainda pode estar errado se a chave tiver agrupado eventos separados legítimos. Use `countDistinct` somente quando a métrica solicitada for de entidades distintas; isso não substitui a definição da identidade do evento.

Os valores nulos exigem uma política. O agrupamento reúne em um grupo as linhas com valores nulos nas colunas de agrupamento, mas uma chave de evento nula não identifica com segurança uma nova tentativa. Isole essas linhas ou trate-as explicitamente antes de remover duplicatas. Da mesma forma, os dados monetários devem usar um tipo de precisão fixa apropriado desde a ingestão. Arredondar cada linha antes de somar pode produzir um resultado diferente de somar os valores exatos e arredondar uma única vez.

### Comportamento em lote e em fluxo
No processamento em fluxo, a remoção de duplicatas mantém estado entre gatilhos. Sem estado limitado, um fluxo de longa duração pode reter chaves indefinidamente. Uma marca d'água informa ao mecanismo até que ponto dados atrasados com base no tempo do evento podem ser considerados e permite remover estados antigos. Com `dropDuplicates`, a coluna de tempo do evento com marca d'água precisa fazer parte da chave para que o estado possa ser removido. Isso significa que registros com o mesmo ID de transação, mas com carimbos de data e hora diferentes, são chaves distintas. `dropDuplicatesWithinWatermark` pode remover duplicatas por uma chave que exclui o tempo do evento, mas a marca d'água de tempo do evento ainda é necessária, e registros atrasados que estejam fora do horizonte aceito podem ser descartados. Escolha o horizonte com base no contrato de atraso da fonte e na tolerância do negócio; em seguida, monitore os dados atrasados e as duplicatas descartadas.

Uma marca d'água não garante que todos os eventos atrasados sejam retidos. Ela é um limite usado para gerenciar o estado e tratar dados atrasados. Se a reconciliação financeira exigir correções sem limite temporal, use um processo durável de correção ou preenchimento retroativo. Não escolha uma marca d'água curta apenas para reduzir o tamanho do estado sem confirmar o impacto sobre os envios atrasados das lojas.

## Como funciona na prática

O distribuidor recebe um lote com transaction_id, store_id, event_time, item_id, quantity, unit_price e metadados de novas tentativas. O contrato da fonte diz que os IDs de transação são únicos apenas dentro de uma loja. Primeiro, o engenheiro remove cópias exatas de novas tentativas usando a chave composta do evento e, depois, agrega na granularidade de relatório acordada. O exemplo a seguir pressupõe que unit_price é uma coluna decimal e que as chaves inválidas foram isoladas em uma etapa anterior.

```python
from pyspark.sql import functions as F

unique_events = raw_sales.dropDuplicates(["store_id", "transaction_id"])
daily_item_sales = (
    unique_events
    .withColumn("business_date", F.to_date("event_time"))
    .groupBy("business_date", "store_id", "item_id")
    .agg(
        F.sum(F.col("quantity") * F.col("unit_price")).alias("gross_sales"),
        F.count("*").alias("sale_events"),
        F.sum("quantity").alias("units")
    )
)
```

A primeira operação expressa a identidade da nova tentativa. Em seguida, a agregação produz uma linha por data, loja e item. Antes de publicar, compare a quantidade de eventos únicos com a contagem bruta e examine exemplos em que a mesma chave composta tem valores diferentes. `dropDuplicates` selecionaria uma dessas linhas sem implementar uma regra para escolher a versão mais recente. Se a fonte enviar correções, ordene por uma sequência de atualização confiável e selecione a versão pretendida antes de calcular os totais. Grave a saída em uma tabela Silver ou Gold somente após a reconciliação.

| Requisito | Operação adequada | Verificação importante |
|---|---|---|
| Remover novas tentativas idênticas em um lote | `dropDuplicates` com a chave da fonte | Confirme o escopo da chave e se há cargas úteis conflitantes |
| Manter a correção mais recente | Janela ordenada pela versão da fonte | Defina um tratamento determinístico de empates |
| Contar eventos por granularidade de relatório | `groupBy` e `count` | Garanta que as colunas de agrupamento correspondam à granularidade solicitada |
| Remover duplicatas de um fluxo com atraso limitado | Marca d'água e remoção de duplicatas em fluxo | Entenda o descarte de linhas atrasadas e o horizonte do estado |

Para um fluxo, defina explicitamente o tempo do evento e a marca d'água. Se as duplicatas exatas incluírem o carimbo de data e hora do evento, `dropDuplicates(["store_id", "transaction_id", "event_time"])` poderá usar esse carimbo na chave com uma marca d'água. Se a chave de duplicação pretendida excluir o tempo do evento, use o operador documentado para deduplicação dentro do período da marca d'água e valide seu comportamento em relação aos atrasos no runtime selecionado. Um lote que seja reproduzido também deve ser idempotente na fronteira de saída, para que sua execução repetida não conte novamente dados já publicados.

:::predict Um distribuidor recebe duas cópias idênticas do mesmo pedido de compra e uma revisão posterior com nova quantidade. O que uma contagem de linhas distintas não detecta?
Ela pode remover a duplicata exata e ainda manter as duas versões. Defina a chave do pedido e da linha, a sequência de revisão oficial e uma regra para empates. Selecione a versão aplicável antes de somar as quantidades.
:::

```oca-lab
{
  "id": "dbde-013-review",
  "type": "branch",
  "title": "Reconcilie um pedido de compra revisado",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A revisão mais antiga chegou por último. Qual campo deve determinar o pedido atual?",
      "choices": [
        {
          "label": "Use a sequência de revisão verificada pelo produtor.",
          "verdict": "best",
          "outcome": "A correção continua sendo a versão atual apesar do atraso na entrega.",
          "explain": "O horário de chegada pode divergir da ordem de negócio.",
          "next": "second"
        },
        {
          "label": "Mantenha o último arquivo recebido.",
          "verdict": "avoid",
          "outcome": "A quantidade antiga substitui a correção.",
          "explain": "Atrasos no transporte podem inverter a ordem de entrega."
        }
      ]
    },
    "second": {
      "prompt": "Duas linhas têm o mesmo número de revisão, mas quantidades diferentes. Qual total pode ser defendido?",
      "choices": [
        {
          "label": "Use automaticamente a quantidade maior.",
          "verdict": "avoid",
          "outcome": "O total inclui uma escolha sem respaldo.",
          "explain": "A quantidade não indica a revisão."
        },
        {
          "label": "Retenha a linha em conflito para reconciliação com a origem.",
          "verdict": "best",
          "outcome": "O conflito fica visível antes da agregação.",
          "explain": "A regra de revisão não determina um vencedor nesse empate."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Tratar um ID de transação como globalmente único.** Confirme se a fonte o delimita por locatário ou loja antes de remover duplicatas.
- **Agrupar correções com novas tentativas.** Compare as versões da carga útil e use uma regra de atualização ordenada quando os eventos puderem mudar.
- **Adicionar casualmente um campo descritivo à lista de agrupamento.** Verifique se cada coluna de agrupamento pertence à granularidade de relatório solicitada.
- **Usar count quando a métrica representa clientes únicos.** Escolha a medida que corresponde à definição de negócio.
- **Ignorar chaves nulas.** Encaminhe os registros sem identidade por uma política explícita de isolamento ou correção.
- **Presumir que a marca d'água preserva todos os eventos atrasados.** Defina a tolerância a atrasos e reconcilie os eventos que ficarem fora dela.
:::

:::exam-lens Foco no exame
- Definir uma chave de remoção de duplicatas com base no contrato da fonte.
- Diferenciar novas tentativas duplicadas de registros alterados que exigem tratamento de correção.
- Inferir a granularidade da saída a partir das colunas de agrupamento da agregação.
- Diferenciar a remoção de duplicatas em lote da remoção de duplicatas com estado em fluxo e marcas d'água.
- Validar que a remoção de duplicatas não elimina eventos legítimos nem infla os totais.
:::

## Resumo

- A remoção de duplicatas só é correta quando sua chave reflete o contrato do evento.
- A granularidade da agregação é determinada pelas colunas de agrupamento.
- A remoção de duplicatas em fluxo usa estado e comportamento de marca d'água que precisam atender às necessidades de tolerância a atrasos.
- O ajuste de desempenho do Spark começa com uma linha de base, um gargalo medido e uma alteração controlada.
- A seleção do tipo de Dataset depende da persistência, atualidade, consumidores e padrões de atualização da fonte.
