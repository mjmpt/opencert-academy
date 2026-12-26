---
id: dbde-l-012
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-xform-3
lang: pt-br
title: Reestruture linhas e colunas preservando o significado dos dados
summary: Use projeções, filtros, conversões de tipo e expansão de arrays enquanto documenta o grão resultante das linhas.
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
Um fabricante de dispositivos recebe eventos de telemetria com um array de leituras de sensores e um objeto de localização aninhado. Os analistas precisam de uma linha por leitura, com campos selecionados renomeados e dispositivos de teste fora do escopo removidos. Uma transformação anterior achatou o array, mas multiplicou os campos no nível do evento e dificultou rastrear cada leitura até sua origem. O engenheiro precisa reestruturar os dados mantendo claros o grão e a linhagem.
:::

## O que você precisa saber
### Colunas, linhas e esquemas
As operações de coluna alteram os campos representados em cada linha. Use `select` para definir o contrato de saída, `withColumn` para derivar um valor, `withColumnRenamed` para alterar um nome, `cast` para converter um tipo e `drop` para remover campos. Cada operação retorna um DataFrame. Projeções explícitas são mais fáceis de auditar do que carregar todos os campos de origem por várias etapas. Quando expressões referenciam nomes sobrepostos após uma junção, qualifique-os com o alias da origem.

As operações de linha determinam quais registros permanecem ou como as linhas são organizadas. `filter` e `where` mantêm as linhas que satisfazem um predicado. `union` acrescenta linhas de outro DataFrame. `distinct` remove linhas completas idênticas, e não duplicatas segundo uma chave de negócio arbitrária. A ordenação é uma operação explícita e pode ser custosa em grande escala. Um DataFrame armazenado não garante que leituras posteriores preservem a ordem exibida, portanto os consumidores devem aplicar sua própria ordenação quando precisarem dela.

### Explode altera o grão das linhas
Um array é uma coleção armazenada em uma linha de entrada. `explode` emite uma linha para cada elemento do array. Se um evento contiver quatro leituras, explodir suas leituras produzirá quatro linhas. Valores no nível do evento, como o ID do dispositivo e o registro de data e hora do evento, são repetidos nessas linhas de saída. Isso é adequado quando o grão de destino é uma linha por leitura, mas altera as contagens e exige um identificador estável da leitura ou um índice se for necessário distinguir elementos individuais.

O comportamento comum de explode não produz nenhuma linha de saída para um array nulo ou vazio. `explode_outer` preserva a linha pai com um elemento nulo nesses casos. Escolha com base no contrato de destino. Se o destino significa “uma linha por leitura real”, pode ser correto omitir eventos sem leituras. Se o destino também acompanha eventos que não relataram leituras, talvez seja necessário usar uma forma externa ou uma tabela de eventos separada. Não use uma expansão externa e depois filtre elementos nulos sem entender por que ela foi escolhida.

Estruturas aninhadas podem ser selecionadas por caminho de campo. Projete apenas os elementos necessários à tabela de destino. Se os arrays contiverem structs, explodir o array produzirá uma coluna do tipo struct cujos campos poderão ser selecionados em seguida. Mantenha um identificador do evento e metadados de ingestão quando forem úteis para a rastreabilidade. Evite duplicar grandes cargas brutas em cada linha expandida, a menos que os consumidores precisem delas, pois isso pode aumentar o volume de armazenamento e de embaralhamento.

### Filtros e alterações estruturais
Um filtro antes de explode pode remover eventos pai inteiros com eficiência quando o predicado usa apenas campos do nível do evento. Um filtro após explode pode avaliar cada leitura. As duas operações não são intercambiáveis. Filtrar eventos pai pelo tipo de dispositivo válido e depois filtrar valores de leitura expressa regras separadas. Se a lógica combinar ambas, nomeie cada etapa para que os revisores entendam qual nível está sendo avaliado.

Use `withColumn` para um valor derivado, como uma unidade normalizada ou um indicador de validade. Use `select` para definir um esquema final em vez de adicionar e depois remover repetidamente campos temporários. Uma conversão de tipo deve vir acompanhada de validação quando valores malformados forem relevantes. Renomear um campo não é o mesmo que alterar seu tipo físico. Trate alterações no esquema da tabela como mudanças que afetam os consumidores e coordene-as com os leitores downstream.

### Comparação de operações
| Requisito | Operação | Efeito na saída |
|---|---|---|
| Manter eventos de dispositivos aprovados | `filter` | Remove linhas pai que não atendem a uma condição |
| Renomear ou derivar um campo | `select` ou `withColumn` | Altera colunas mantendo a contagem de linhas, a menos que a expressão a altere |
| Expandir elementos de um array | `explode` | Pode criar várias linhas a partir de um pai |
| Preservar pais com arrays vazios | `explode_outer` | Pode emitir uma linha com um elemento nulo |
| Remover registros duplicados exatos | `distinct` | Compara a linha selecionada completa |
| Definir um formato voltado aos consumidores | `select` | Mantém apenas as colunas e expressões de saída nomeadas |

## Como funciona na prática
A tabela de origem contém `event_id`, `device_id`, `event_time`, `device_type` e `readings`, em que cada leitura é um struct com `sensor`, `value` e `unit`. O destino é uma linha por leitura válida do sensor. Primeiro, filtre os eventos pai para manter o tipo de dispositivo aprovado. Em seguida, expanda o array, selecione campos do struct, normalize os nomes e valide o valor da leitura.

```python
from pyspark.sql import functions as F

bronze = spark.table("factory.bronze.device_events")
scoped = bronze.filter(F.col("device_type") == "production")
expanded = scoped.select(
    "event_id", "device_id", "event_time",
    F.explode("readings").alias("reading"))
readings = (expanded
    .select(
        "event_id", "device_id", "event_time",
        F.col("reading.sensor").alias("sensor_name"),
        F.col("reading.value").cast("double").alias("reading_value"),
        F.lower(F.trim(F.col("reading.unit"))).alias("unit"))
    .filter(F.col("sensor_name").isNotNull())
    .filter(F.col("reading_value").isNotNull()))
```

O grão pretendido mudou de uma linha por evento para uma linha por leitura. Assim, a contagem de linhas da saída pode exceder o número de eventos de origem. Valide-a contando os elementos do array na origem delimitada pelo escopo ou comparando as contagens por evento antes e depois. Se leituras malformadas forem filtradas, registre a contagem delas separadamente para que a contagem da saída não as oculte. O filtro para resultados nulos da conversão captura valores que não se tornaram uma medição numérica utilizável, mas uma regra de produção também pode exigir verificações de faixa por tipo de sensor.

Suponha que os analistas também precisem de eventos sem leituras para gerar relatórios de cobertura. Mantenha essas informações em um conjunto de dados separado no nível do evento ou use uma expansão externa e identifique o caso de leitura ausente. Misturar linhas de espaço reservado com valores nulos e linhas de medições válidas em uma tabela pode confundir as agregações. O esquema deve indicar se um `sensor_name` nulo significa “sem leitura”, “registro de origem inválido” ou “sensor desconhecido”. Um campo com vários significados é difícil de interpretar de forma confiável.

A posição no array pode ser relevante quando uma origem envia nomes de sensores repetidos. Se a ordem tiver significado, preserve um índice com a função posexplode apropriada e inclua-o na chave de destino. Não presuma que o nome do sensor, sozinho, identifica uma leitura. Por outro lado, se a ordem não tiver significado para o negócio, evite adicionar um campo posicional apenas porque ele existe. Registre o grão de destino escolhido na descrição da tabela e use uma verificação de unicidade para a chave resultante.

Antes de gravar, inspecione o esquema de saída e uma pequena amostra. Verifique se os registros de data e hora mantêm o tipo esperado, se os valores numéricos usam uma precisão adequada e se a normalização de unidades não combina unidades semanticamente diferentes. Por exemplo, converter `mW` para minúsculas alteraria a capitalização, mas não converteria miliwatts em watts. A normalização da grafia e a conversão de quantidades são operações distintas. A conversão de unidades exige um mapeamento e uma fórmula explícitos, com revisão do domínio.

O pipeline também deve se preparar para mudanças no esquema. Um novo campo adicionado ao struct aninhado pode ser ignorado com segurança se estiver fora do contrato de destino. Uma alteração no tipo de campo ou a renomeação do array pode interromper a transformação e deve acionar uma falha visível ou um fluxo de quarentena. Evite o tratamento amplo de exceções que transforma um esquema inválido em uma saída vazia. O status de sucesso de uma tarefa deve indicar que os registros esperados foram processados de acordo com as regras declaradas.

:::predict Uma operação de pivot gera uma coluna por tipo de dispositivo. Um novo tipo de sensor não aparece nas colunas publicadas, embora seus eventos estejam presentes. O que o responsável deve inspecionar?
Compare as categorias observadas com a lista de pivot aprovada e o esquema dos sistemas consumidores. Defina explicitamente como tratar novas categorias e reconcilie as contagens antes e depois da transformação.
:::

:::warning Erros comuns
- **Esquecer que explode altera a contagem de linhas.** Defina e valide o grão da saída antes de comparar os totais.
- **Perder a chave do evento.** Mantenha um identificador de origem durante a transformação para preservar a linhagem.
- **Usar `distinct` como deduplicação baseada em chave.** Defina explicitamente a chave e a política de desempate.
- **Filtrar no nível errado.** Separe as condições do evento pai das condições dos elementos.
- **Descartar arrays vazios sem considerar as necessidades dos relatórios.** Escolha uma expansão comum ou externa com base no contrato de destino.
- **Confundir limpeza de texto com conversão de unidades.** Aplique a lógica de conversão apenas com um mapeamento explícito.
:::

:::exam-lens Foco no exame
- Preveja como filtros de linhas, projeções, conversões de tipo e renomeações afetam um DataFrame.
- Explique por que explodir um array altera a contagem e o grão das linhas.
- Escolha uma expansão externa quando for necessário manter representadas as linhas pai com arrays vazios ou nulos.
- Preserve as chaves e defina o esquema de destino antes de gravar.
:::

## Resumo
- As operações de coluna definem nomes, tipos e valores derivados.
- As operações de linha filtram, acrescentam ou removem registros de acordo com regras explícitas.
- Explode transforma elementos de arrays em linhas e altera o grão dos dados.
- Mantenha os identificadores pai e valide elementos malformados ou vazios.
- Um contrato de saída claro torna as alterações estruturais mais seguras para os consumidores.
