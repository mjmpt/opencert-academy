---
id: dbde-l-016
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-xform-7
lang: pt-br
title: Valide os dados Silver e Gold com regras de qualidade explícitas
summary: Escolha regras de validação e ações de aplicação para um pipeline de receita e, em seguida, monitore as métricas de qualidade resultantes.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/ldp/expectations
  title: Manage data quality with pipeline expectations
  checked: '2026-12-13'
  expect:
  - Retaining invalid records is the default behavior
  - Query data quality or expectations metrics
- url: https://docs.databricks.com/aws/en/ldp/best-practices
  title: Best practices for Lakeflow pipelines
  checked: '2026-12-13'
  expect:
  - expectations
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
Um varejista regional publica totais diários de vendas de um pipeline Lakeflow. Uma alteração no sistema de ponto de venda de origem começou a enviar quantidades negativas e identificadores de transação ausentes para Silver. O setor financeiro precisa de totais Gold confiáveis, enquanto a equipe de suporte precisa de evidências suficientes sobre as linhas rejeitadas para resolver defeitos na origem sem perder toda a carga diária.
:::

## O que você precisa saber

### Uma regra de qualidade é uma condição executável

As verificações de qualidade de dados devem expressar uma propriedade que possa ser avaliada para cada registro ou conjunto de dados. Uma regra no nível da linha pode exigir um identificador de transação, uma quantidade não negativa ou um código de moeda compatível. A condição deve ser precisa o suficiente para que dois operadores classifiquem a mesma entrada de forma consistente. Um comentário dizendo que se espera que uma coluna esteja preenchida não aplica essa expectativa.

No Lakeflow Declarative Pipelines, as expectativas associam expressões SQL Boolean nomeadas a conjuntos de dados. A expressão é avaliada para cada linha. As expectativas podem manter linhas inválidas enquanto registram métricas, descartar linhas inválidas ou interromper o processamento quando uma condição é violada. A ação faz parte do significado operacional da regra. A restrição e a resposta devem ser analisadas em conjunto.

Silver normalmente contém registros padronizados e limpos. Gold normalmente contém agregações ou dimensões prontas para uso empresarial. Uma validação em Silver pode impedir que linhas de transação malformadas contaminem cálculos posteriores. Uma validação em Gold pode afirmar propriedades do resultado publicado, como uma chave empresarial não nula ou um total diário não negativo. Não dependa de uma verificação em Gold para explicar defeitos na origem que deveriam ter sido detectados antes.

### Escolha a resposta conforme a consequência

O comportamento padrão de `expect` mantém os registros que não atendem à condição e emite métricas. Isso é adequado para a fase inicial de implantação ou para condições em que manter a linha é mais seguro do que perdê-la silenciosamente, desde que um consumidor downstream consiga tolerar o registro inválido. `expect_or_drop` remove as linhas que não atendem à condição do conjunto de dados de destino e acompanha as falhas. Descarte registros somente quando se sabe que são inutilizáveis e a organização tem uma forma de contabilizá-los, investigá-los ou recuperá-los.

`expect_or_fail` interrompe o fluxo afetado quando um registro viola a expectativa. Isso é apropriado para uma condição cuja violação torna o conjunto de dados inseguro para publicação, como uma chave inválida necessária para identificar transações financeiras. Uma falha é uma interrupção operacional, portanto, reserve-a para um limite de qualidade definido e certifique-se de que os responsáveis recebam o alerta. As expectativas não corrigem entradas malformadas nem tornam a lógica downstream idempotente.

A escolha não se resume a “mais rigoroso é melhor”. Um feed de alto volume pode conter um número pequeno e explicável de registros atrasados ou malformados. Descartá-los sem visibilidade pode ocultar a deterioração da origem. Por outro lado, manter valores impossíveis em uma tabela Gold pode induzir relatórios ao erro. Alinhe a resposta ao impacto empresarial e documente a ação esperada do responsável.

### As métricas transformam verificações em operações

As expectativas emitem métricas no log de eventos do pipeline, independentemente da política selecionada. Os operadores podem inspecionar as métricas de expectativas na interface do pipeline ou consultar o log de eventos. As métricas podem mostrar contagens e taxas de linhas aprovadas ou reprovadas, ajudando a distinguir um registro inválido isolado de uma regressão repentina em toda a origem. Uma regra que existe no código, mas nunca é monitorada, pode detectar um problema sem que ninguém tome providências.

Acompanhe a métrica ao longo do tempo e compare-a com uma referência útil. Uma porcentagem isolada pode ocultar uma população pequena, mas importante, portanto, combine uma taxa com uma contagem quando a interface ou a consulta permitir. Por exemplo, 0,1 por cento de um milhão de linhas corresponde a mil transações rejeitadas. Os limites de alerta devem refletir o volume do conjunto de dados e o custo do defeito, em vez de uma porcentagem universal arbitrária.

## Como funciona na prática

Considere uma tabela Silver de streaming que recebe registros de vendas. Durante um período de integração monitorado, o pipeline deve manter registros com quantidades inválidas e, depois, decidir se a publicação para o setor financeiro deve ser interrompida pela mesma condição. O exemplo a seguir, no estilo Python para Lakeflow Declarative Pipelines, nomeia as regras para que suas métricas sejam interpretáveis.

```python
from pyspark import pipelines as dp

@dp.table(name="sales_silver")
@dp.expect("transaction_id_present", "transaction_id IS NOT NULL")
@dp.expect_or_drop("quantity_nonnegative", "quantity >= 0")
def sales_silver():
    return spark.readStream.table("sales_bronze")

@dp.table(name="daily_sales_gold")
@dp.expect_or_fail("daily_total_nonnegative", "gross_amount >= 0")
def daily_sales_gold():
    return (
        spark.read.table("sales_silver")
        .groupBy("business_date", "store_id")
        .sum("gross_amount")
        .withColumnRenamed("sum(gross_amount)", "gross_amount")
    )
```

A primeira expectativa registra os identificadores ausentes enquanto mantém esses registros. A segunda descarta os registros com quantidades negativas antes que apareçam em `sales_silver`. A asserção em Gold faz o fluxo falhar se uma agregação publicada for negativa. No código real, confirme os tipos das colunas e a semântica das expressões no esquema do pipeline. O exemplo é um padrão, não uma definição completa de pipeline.

Durante a implantação, o engenheiro de dados inspeciona a atualização do pipeline e as métricas de expectativas. Se a regra de quantidade descartar linhas, o analista também verifica se as falhas estão visíveis no log de eventos e são encaminhadas à equipe responsável pela correção da origem. A equipe deve comparar as contagens rejeitadas com a contagem de entrada bronze e examinar registros representativos por meio de um caminho de depuração aprovado. Não exponha dados brutos confidenciais em um painel amplo apenas para facilitar a verificação.

Se a contagem de falhas aumentar após uma implantação na origem, pause a publicação Gold quando a agregação deixar de ser confiável. Corrija a transformação ou coordene uma reversão na origem e, em seguida, execute novamente o pipeline conforme o plano de recuperação. Não enfraqueça o predicado apenas para que a execução seja concluída com êxito. Primeiro determine se a definição empresarial mudou ou se o produtor violou seu contrato.

| Política | Comportamento para linha inválida | Uso apropriado | Consideração operacional |
|---|---|---|---|
| `expect` | Mantida e contabilizada | Observar violações preservando a entrada | Os leitores downstream precisam lidar com linhas inválidas |
| `expect_or_drop` | Excluída do destino e contabilizada | Descartar registros que não podem ser usados | Investigar e contabilizar os registros descartados |
| `expect_or_fail` | O fluxo falha diante de uma violação | Proteger um limite crítico de publicação | Designar um responsável e um procedimento de recuperação |

:::predict O total Gold corresponde ao Silver no geral, mas as vendas de uma loja dobraram e outra loja desapareceu. Que validação está faltando?
Compare as chaves de loja e data de negócio, as contagens de linhas e os valores na granularidade do relatório. Totais gerais iguais podem esconder erros que se compensam.
:::

```oca-lab
{
  "id": "dbde-016-review",
  "type": "branch",
  "title": "Encontre um desequilíbrio no relatório",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "O valor corresponde ao total da empresa. Falta uma chave de loja obrigatória. O que o responsável pela publicação deve fazer?",
      "choices": [
        {
          "label": "Suspenda a publicação e investigue o mapeamento da loja.",
          "verdict": "best",
          "outcome": "A loja ausente será investigada antes da liberação.",
          "explain": "O contrato exige resultados para cada loja.",
          "next": "second"
        },
        {
          "label": "Aprove o relatório porque o total da empresa confere.",
          "verdict": "avoid",
          "outcome": "Uma loja continua sem relatório.",
          "explain": "A soma geral não valida quais lojas estão incluídas."
        }
      ]
    },
    "second": {
      "prompt": "O mapeamento foi corrigido. Qual teste deve ser repetido?",
      "choices": [
        {
          "label": "Verifique apenas o tamanho final do arquivo.",
          "verdict": "avoid",
          "outcome": "A associação da loja continua sem verificação.",
          "explain": "Arquivos de tamanho parecido podem conter chaves de negócio diferentes."
        },
        {
          "label": "Compare as vendas e a cobertura de chaves de cada loja com o Silver.",
          "verdict": "best",
          "outcome": "O teste pode detectar diferenças que se compensam.",
          "explain": "O defeito original transferiu vendas entre lojas."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Tratar um comentário descritivo como uma verificação de qualidade. Codifique uma expressão Boolean que o pipeline avalie.
- Usar `expect` supondo que as linhas inválidas desapareçam. O padrão as mantém, portanto, selecione uma política de descarte quando a exclusão for necessária.
- Descartar registros sem analisar as métricas. Monitore as contagens e investigue mudanças relevantes na taxa de falhas.
- Aplicar `fail` a todo campo imperfeito. Um campo ruidoso e de baixo impacto pode interromper um processamento útil; reserve a falha para invariantes críticos.
- Validar somente a agregação Gold. Adicione verificações na camada mais inicial em que o significado da regra esteja claro e, em seguida, valide também as saídas publicadas críticas.
- Tratar uma expectativa aprovada como prova de correção geral. As verificações cobrem apenas as condições codificadas e os dados processados pelo pipeline.
:::

:::exam-lens Foco do exame
- Relacione cada política de expectativa ao tratamento necessário para as linhas inválidas.
- Reconheça que a expectativa padrão mantém registros inválidos e emite métricas.
- Selecione condições no nível da linha que expressem requisitos explícitos de qualidade de dados.
- Use as métricas de expectativas do pipeline e os registros do log de eventos para monitorar violações.
- Diferencie validação de correção: uma regra detecta ou controla dados incorretos, enquanto um responsável deve tratar a causa.
:::

## Resumo

- Escreva predicados nomeados e testáveis para propriedades importantes de Silver e Gold.
- Escolha manter, descartar ou falhar com base no impacto e nas necessidades de recuperação.
- As métricas de expectativas estão disponíveis mesmo quando os registros são mantidos.
- Monitore tanto as contagens quanto as taxas de falhas, com um responsável definido pela resposta.
- Um pipeline em verde não pode comprovar regras que nunca foram codificadas.
