---
id: dva3-l-1.3b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.3
lang: es
title: Índices de DynamoDB, Query frente a Scan y consistencia de lectura
summary: Índices secundarios globales y locales, proyecciones, comportamiento de Query y Scan, paginación y filtros, y lecturas con consistencia fuerte frente a consistencia eventual.
sources:
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/GSI.html
  title: Global secondary indexes
  checked: 2026-12-13
  expect:
  - global secondary index
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/LSI.html
  title: Local secondary indexes
  checked: 2026-12-13
  expect:
  - local secondary index
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Query.html
  title: Querying tables in DynamoDB
  checked: 2026-12-13
  expect:
  - query
  - key condition
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Scan.html
  title: Scanning tables in DynamoDB
  checked: 2026-12-13
  expect:
  - scan
  - filter
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/HowItWorks.ReadConsistency.html
  title: DynamoDB read consistency
  checked: 2026-12-13
  expect:
  - strongly consistent
  - eventually consistent
---

:::brief Una consulta administrativa lenta depende de un costoso Scan
La tabla de pedidos de la lección anterior tiene como clave `customerId` y `orderKey`. Ahora el almacén quiere "todos los pedidos con estado `OPEN`, del más antiguo al más reciente", y el servicio de atención al cliente quiere "los pedidos de este cliente ordenados por total". Un desarrollador propone un `Scan` nocturno con un filtro. La tabla tiene 80 millones de elementos, así que ese escaneo lee todo, cuesta una fortuna y es lento. Usará índices secundarios y `Query`, y explicará por qué un filtro no hace barato un escaneo. También resolverá un reporte de error en el que un usuario actualiza una dirección y durante un momento ve la anterior.
:::

## Comparar LSI, GSI, Query frente a Scan y consistencia de lectura

### Query y Scan

- **`Query`** busca elementos usando el **valor de la clave de partición** (se requiere una condición de igualdad) y, opcionalmente, una condición sobre la clave de ordenación (`=`, `<`, `>`, `between`, `begins_with`). Lee solo el rango correspondiente de esa partición, así que el costo depende de la cantidad de datos devueltos. Los resultados se ordenan por la clave de ordenación, ascendente por defecto, o descendente con `ScanIndexForward=false`.
- **`Scan`** lee **cada elemento** de la tabla o del índice y, opcionalmente, filtra después. Es la forma más cara de leer. Es aceptable para tablas pequeñas, trabajos puntuales o exportaciones. Un **escaneo paralelo** (`Segment` y `TotalSegments`) reparte el trabajo entre varios workers.

Una **expresión de filtro** (en `Query` o `Scan`) se aplica **después** de leer los elementos. Aun así consume la capacidad de lectura de todo lo que se leyó. Solo reduce lo que se devuelve. El filtrado no sustituye a una buena clave.

Ambas operaciones devuelven como máximo **1 MB** de datos por llamada. Cuando se alcanza el límite, la respuesta contiene `LastEvaluatedKey`. Lo pasa como `ExclusiveStartKey` en la siguiente llamada para continuar. Un bucle que lo ignora devuelve datos incompletos. `Limit` limita el número de elementos evaluados por página, no el total. Un `ProjectionExpression` devuelve solo los atributos que pide, lo que ahorra ancho de banda pero no capacidad de lectura.

### Índice secundario global (GSI)

Un **GSI** es un índice con una **clave de partición distinta y una clave de ordenación opcional** respecto a la tabla base. Le permite consultar por otros atributos. Datos que conviene recordar:

- Un GSI tiene su propio esquema de claves, su **propio rendimiento aprovisionado** (en modo aprovisionado), y se puede añadir o eliminar en cualquier momento.
- Una tabla puede tener hasta **20** GSI por defecto.
- Las lecturas de un GSI son **solo de consistencia eventual**. No puede pedir consistencia fuerte en un GSI.
- Las escrituras en la tabla base se copian de forma asíncrona al GSI. Si el GSI no puede seguir el ritmo (capacidad de escritura insuficiente), **limita las escrituras de la tabla base**. Dimensione la capacidad de escritura del GSI con cuidado.
- Las claves de un GSI no necesitan ser únicas.
- Un **índice disperso (sparse)**: solo aparecen en el índice los elementos que tienen los atributos de clave del índice. Si pone el atributo solo en los pedidos "abiertos" y lo elimina cuando el pedido se cierra, obtiene un índice pequeño de pedidos abiertos. Esta es la respuesta a la pregunta del almacén.

### Índice secundario local (LSI)

Un **LSI** tiene la **misma clave de partición que la tabla pero una clave de ordenación distinta**. Datos:

- Debe crearse **al crear la tabla**. No puede añadirlo después.
- Una tabla puede tener hasta **5** LSI.
- Comparte el rendimiento con la tabla base.
- Admite lecturas con **consistencia fuerte**.
- Limita el tamaño de una colección de elementos (todos los elementos con un mismo valor de clave de partición) a 10 GB.

Use un LSI cuando necesite otro orden de ordenación dentro de una misma clave de partición y consistencia fuerte, y lo sabía en el momento del diseño. Si no, un GSI es más flexible.

### Proyecciones

Para cada índice elige qué atributos se copian en él:

| Proyección | Copia | Compromiso |
|---|---|---|
| `KEYS_ONLY` | Claves del índice y de la tabla | Lo más pequeño y barato, pero se necesita un segundo `GetItem` para los demás atributos |
| `INCLUDE` | Claves más atributos indicados | Intermedio |
| `ALL` | Todos los atributos | Lo más grande, lecturas más rápidas, cuesta más almacenamiento y capacidad de escritura |

Si una consulta pide atributos que no están proyectados, un LSI los obtiene de la tabla (con costo adicional), mientras que un GSI no puede hacerlo, así que devuelve solo los atributos proyectados.

### Consistencia de lectura

DynamoDB guarda los datos en varias zonas de disponibilidad. Después de una escritura, una lectura puede ser:

- **Eventualmente consistente** (la opción predeterminada): puede devolver datos ligeramente desactualizados justo después de una escritura, usa la mitad de la capacidad de lectura y tiene la mejor disponibilidad.
- **Fuertemente consistente** (`ConsistentRead=true`): devuelve la última escritura confirmada, usa el doble de capacidad que una lectura eventualmente consistente, puede tener mayor latencia, y no está disponible en GSI ni en tablas globales para lecturas entre regiones.
- **Lecturas transaccionales** con `TransactGetItems`, que cuestan el doble de una lectura fuertemente consistente.

Para el reporte de error: el usuario actualizó la dirección, la siguiente lectura fue eventualmente consistente y llegó a una réplica que aún no se había actualizado. Haga que esa lectura sea fuertemente consistente, o lea el valor de la respuesta de la escritura (`ReturnValues`).

**Usar un `Scan` en la ruta de una solicitud.** No escala. Añada un índice.

## Elegir lecturas fuertemente consistentes o eventualmente consistentes

Añada un GSI disperso para los pedidos abiertos. Solo los pedidos abiertos llevan `openSince`:

```bash
aws dynamodb update-table --table-name Orders \
  --attribute-definitions AttributeName=warehouseId,AttributeType=S \
                          AttributeName=openSince,AttributeType=S \
  --global-secondary-index-updates '[{
    "Create": {
      "IndexName": "open-by-warehouse",
      "KeySchema": [
        {"AttributeName":"warehouseId","KeyType":"HASH"},
        {"AttributeName":"openSince","KeyType":"RANGE"}],
      "Projection": {"ProjectionType":"INCLUDE","NonKeyAttributes":["total","customerId"]}
    }
  }]'
```

(En una tabla con capacidad aprovisionada también debe pasar `ProvisionedThroughput` para el nuevo índice.) Consúltelo, del más antiguo al más reciente, recorriendo todas las páginas:

```python
import boto3
from boto3.dynamodb.conditions import Key

t = boto3.resource("dynamodb").Table("Orders")
items, start = [], None
while True:
    kwargs = dict(
        IndexName="open-by-warehouse",
        KeyConditionExpression=Key("warehouseId").eq("W7"),
        ScanIndexForward=True,                 # ascending by openSince
    )
    if start:
        kwargs["ExclusiveStartKey"] = start
    resp = t.query(**kwargs)
    items += resp["Items"]
    start = resp.get("LastEvaluatedKey")
    if not start:
        break
```

Cuando el pedido se envía, elimina `openSince` del elemento con `REMOVE openSince`. Desaparece del índice. El índice se mantiene pequeño, las consultas son baratas y no hace falta ningún escaneo.

Una lectura fuertemente consistente de un elemento de la tabla base:

```python
t.get_item(Key={"customerId": "42", "orderKey": "2026-11-23#9017"}, ConsistentRead=True)
```

Si hace lo mismo con `IndexName` definido y `ConsistentRead=True` sobre un GSI, falla con un error de validación.

Para comparar costos, un ejemplo de escaneo con filtro:

```python
t.scan(FilterExpression="#s = :o",
       ExpressionAttributeNames={"#s": "status"},
       ExpressionAttributeValues={":o": "OPEN"})
```

Esto lee la tabla entera (hasta 1 MB por página, muchas páginas) y cobra capacidad por cada elemento leído, aunque solo vuelvan los pedidos abiertos.

:::predict ¿Puede solicitar lecturas fuertemente consistentes al consultar un Global Secondary Index (GSI) de DynamoDB?
No. Los GSI solo admiten lecturas eventualmente consistentes porque las actualizaciones se replican de forma asíncrona desde la tabla base.
:::

:::warning Evitar incluir un Scan en rutas sensibles a la latencia
- **Filtrar en lugar de usar una clave.** Una expresión de filtro no reduce la capacidad consumida.
- **Ignorar `LastEvaluatedKey`.** Obtiene el primer MB y cree que es todo.
- **Esperar consistencia fuerte desde un GSI.** No está disponible. Lea la tabla base, o acepta datos desactualizados.
- **Dimensionar por debajo un GSI.** Su limitación de tráfico ralentiza las escrituras de la tabla base. Use el modo bajo demanda o aprovisiónelo bien.
- **Planear añadir un LSI más tarde.** Debe existir al crear la tabla.
- **Proyectar `ALL` en todas partes.** Multiplica el costo de almacenamiento y de escritura. Proyecte lo que necesita la consulta.
:::

:::exam-lens Identificar cuándo un GSI exige consistencia eventual
- Elija un GSI o un LSI según el requisito (nueva clave de partición, misma clave de partición, consistencia fuerte, creación posterior).
- Distingue `Query` de `Scan`, explica qué ahorra realmente un filtro, y pagina con `LastEvaluatedKey`.
- Elija el tipo de proyección que satisface una consulta al mínimo costo.
- Elija lecturas eventualmente o fuertemente consistentes y explique la consecuencia en capacidad.
- Reconoce los índices dispersos y la presión de escritura que un GSI ejerce sobre la tabla.

Puntos clave:

- `Query` usa la clave de partición. `Scan` lee todo. Los filtros se aplican después de leer.
- Las llamadas devuelven como máximo 1 MB por página. Use `LastEvaluatedKey` para continuar.
- GSI: claves distintas, se puede crear en cualquier momento, hasta 20, solo consistencia eventual, capacidad propia.
- LSI: misma clave de partición, clave de ordenación distinta, solo al crear la tabla, hasta 5, permite lecturas fuertes.
- Las lecturas eventualmente consistentes cuestan la mitad que las fuertemente consistentes.
:::
