---
id: dva3-l-1.3
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.3
- dva3-1.1
lang: es
title: 'Modelado de datos en Amazon DynamoDB: claves, particiones y operaciones sobre elementos'
summary: Tablas, elementos y atributos, claves de partición y de ordenación, diseño de claves de alta cardinalidad, las operaciones básicas sobre elementos, escrituras condicionales y límites de los lotes.
sources:
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/HowItWorks.CoreComponents.html
  title: DynamoDB core components
  checked: 2026-12-13
  expect:
  - partition key
  - sort key
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/bp-partition-key-design.html
  title: Best practices for designing and using partition keys effectively
  checked: 2026-12-13
  expect:
  - partition key
  - uniform
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/WorkingWithItems.html
  title: Working with items and attributes
  checked: 2026-12-13
  expect:
  - getitem
  - putitem
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Expressions.ConditionExpressions.html
  title: Condition expressions
  checked: 2026-12-13
  expect:
  - condition
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html
  title: DynamoDB read and write operations
  checked: 2026-12-13
  expect:
  - batchgetitem
  - batchwriteitem
---

:::brief Una clave de partición deficiente concentra lecturas en un solo grupo
El equipo de comercio electrónico pasa sus pedidos de una base de datos relacional a Amazon DynamoDB. El primer diseño usó `status` como clave de partición porque "siempre listamos los pedidos abiertos". Las pruebas de carga muestran limitación de tráfico con una fracción del tráfico esperado, aunque la tabla tiene capacidad de sobra. La causa es un problema de diseño, no de capacidad: todos los pedidos abiertos están bajo un mismo valor de clave. Aprenderás cómo DynamoDB guarda los datos y cómo elegir las claves para que el tráfico se reparta.
:::

## Modelar claves de partición, claves de ordenación y operaciones de ítems

### Tablas, elementos y atributos

DynamoDB es una base de datos NoSQL de clave-valor y de documentos totalmente administrada. Una **tabla** contiene **elementos** (filas), y un elemento es un conjunto de **atributos** (campos). Aparte de la clave, el esquema es flexible: cada elemento puede tener atributos distintos. Los valores de los atributos son escalares (cadena, número, binario, booleano, nulo), documentos (mapa, lista) o conjuntos. Un elemento, incluidos los nombres y los valores de sus atributos, puede tener hasta 400 KB.

### Clave primaria

Cada tabla necesita una **clave primaria** que identifique de forma única cada elemento. Hay dos tipos:

- **Clave primaria simple**: solo una **clave de partición**. DynamoDB aplica un hash a su valor para elegir la partición física donde vive el elemento.
- **Clave primaria compuesta**: una **clave de partición más una clave de ordenación**. Los elementos con la misma clave de partición se guardan juntos, ordenados por la clave de ordenación. La combinación debe ser única.

Los atributos de clave deben ser escalares de tipo cadena, número o binario.

### Por qué importa el diseño de la clave de partición

DynamoDB reparte los datos y el tráfico entre particiones según el hash de la clave de partición. El rendimiento no se comparte de forma pareja por arte de magia: solo se equilibra si las solicitudes se reparten entre muchos valores distintos de la clave de partición. Una clave de **alta cardinalidad** (muchos valores distintos, usados con frecuencia similar) da un acceso equilibrado. Una clave de **baja cardinalidad**, o unos pocos valores "calientes", concentra las lecturas y escrituras en una sola partición, que entonces se limita mientras las demás están inactivas. La documentación indica que elija una clave de partición con un gran número de valores distintos y que las solicitudes de claves se distribuyan de manera uniforme.

Claves de partición buenas: `customerId`, `orderId`, `deviceId`, `userId`. Malas: `status`, `date` (cuando todos escriben el día de hoy), `country` (si un país domina), una constante.

Si necesita una clave caliente (por ejemplo la fecha de hoy), use **fragmentación de escritura** (*write sharding*): añada un sufijo aleatorio o calculado (`2026-11-23#7`) para repartir las escrituras entre N claves lógicas, y al leer lee las N claves y une los resultados.

### Diseñar a partir de los patrones de acceso

A diferencia de una base de datos relacional, diseña la tabla **a partir de las preguntas que va a hacer**. Primero enumere los patrones de acceso ("obtener un pedido por id", "listar los pedidos de un cliente, del más reciente al más antiguo", "obtener los artículos de un pedido") y luego elija claves e índices que respondan a cada uno con un `GetItem` o un `Query`, sin escaneos. Un enfoque habitual es una clave compuesta con un `PK` y un `SK` genéricos:

| PK | SK | Atributos |
|---|---|---|
| `CUSTOMER#42` | `PROFILE` | name, email |
| `CUSTOMER#42` | `ORDER#2026-11-20#9001` | total, status |
| `CUSTOMER#42` | `ORDER#2026-11-23#9017` | total, status |
| `ORDER#9017` | `ITEM#1` | sku, qty |

Un único `Query` sobre `PK = CUSTOMER#42` y `begins_with(SK, "ORDER#")` devuelve los pedidos de ese cliente ordenados por fecha. Varios tipos de entidad pueden vivir en una misma tabla (el estilo de tabla única), o puede usar una tabla por entidad cuando los patrones de acceso son simples. El examen le pide razonar desde los patrones hacia las claves, no memorizar un estilo.

### Operaciones básicas sobre elementos

| Operación | Qué hace | Nota de capacidad |
|---|---|---|
| `PutItem` | Crea o reemplaza por completo un elemento | Escrituras redondeadas a 1 KB |
| `GetItem` | Lee un elemento por su clave primaria completa | Lecturas redondeadas a 4 KB |
| `UpdateItem` | Cambia algunos atributos, o crea el elemento si no existe | Usa el tamaño mayor entre el antes y el después |
| `DeleteItem` | Elimina un elemento | Basado en el tamaño del elemento eliminado |
| `BatchGetItem` | Hasta 100 elementos de una o más tablas | Cada elemento se cuenta por separado |
| `BatchWriteItem` | Hasta 25 solicitudes `PutRequest` o `DeleteRequest` (sin actualizaciones) | No es atómica, puede devolver `UnprocessedItems` |
| `Query` | Elementos con una clave de partición, condición opcional sobre la clave de ordenación | Lee solo la partición correspondiente |
| `Scan` | Lee toda la tabla | Caro, evítelo en tablas grandes |

`UpdateItem` admite **expresiones de actualización**, incluidos los contadores atómicos (`SET views = views + :one`) y la adición a listas, así que puede cambiar un valor sin leerlo antes.

### Escrituras condicionales y bloqueo optimista

Una **expresión de condición** hace que una escritura tenga éxito solo si se cumple una condición. Si falla, DynamoDB devuelve `ConditionalCheckFailedException` y aun así consume capacidad de escritura. Usos típicos: `attribute_not_exists(PK)` para insertar solo si el elemento es nuevo (esto también da idempotencia), y un **atributo de versión** para el **bloqueo optimista**: `SET version = :new` con `ConditionExpression: version = :expected`. Si otro escritor llegó antes, la condición falla, vuelve a leer y reintenta. Dos personas que editan el mismo registro no pueden sobrescribirse en silencio.

### Serialización

Con la API de bajo nivel, los valores llevan descriptores de tipo (`{"N": "5"}`, `{"S": "abc"}`). Las interfaces de documento y de recurso del SDK (`resource` de boto3, `DynamoDBDocumentClient` de JavaScript, el cliente mejorado de Java) convierten los tipos nativos por usted. Los números se envían como cadenas para conservar la precisión, y boto3 de Python devuelve `Decimal`, por eso `json.dumps` sobre un resultado falla hasta que lo convierte. Para guardar objetos, los serializa como mapas, o como cadena JSON o blob binario comprimido en un solo atributo cuando nunca va a consultar dentro de él.

**Ignorar el tamaño del elemento.** Los elementos de más de 400 KB se rechazan. Guarde los blobs grandes en S3 y deje el puntero en DynamoDB.

## Diseñar claves guiadas por patrones de acceso para distribuir carga

Corrija la tabla de pedidos. Los patrones son "obtener un pedido", "listar los pedidos de un cliente, del más reciente al más antiguo" y "listar los pedidos abiertos del almacén".

```bash
aws dynamodb create-table \
  --table-name Orders \
  --attribute-definitions AttributeName=customerId,AttributeType=S \
                          AttributeName=orderKey,AttributeType=S \
  --key-schema AttributeName=customerId,KeyType=HASH \
               AttributeName=orderKey,KeyType=RANGE \
  --billing-mode PAY_PER_REQUEST
```

Escritura y lectura con el SDK:

```python
import boto3
from boto3.dynamodb.conditions import Key

t = boto3.resource("dynamodb").Table("Orders")

# insert only if it does not exist yet (idempotent create)
t.put_item(
    Item={"customerId": "42", "orderKey": "2026-11-23#9017",
          "total": 1999, "status": "OPEN", "version": 1},
    ConditionExpression="attribute_not_exists(customerId)",
)

# newest orders first for one customer
resp = t.query(
    KeyConditionExpression=Key("customerId").eq("42") & Key("orderKey").begins_with("2026-"),
    ScanIndexForward=False,
    Limit=20,
)

# optimistic locking: change status only if the version is still 1
t.update_item(
    Key={"customerId": "42", "orderKey": "2026-11-23#9017"},
    UpdateExpression="SET #s = :s, version = version + :one",
    ConditionExpression="version = :v",
    ExpressionAttributeNames={"#s": "status"},      # status is a reserved word
    ExpressionAttributeValues={":s": "SHIPPED", ":v": 1, ":one": 1},
)
```

Fíjese en `ExpressionAttributeNames`: DynamoDB tiene palabras reservadas (`status`, `name`, `size` y muchas más) que deben sustituirse por un marcador que empiece por `#`, o la llamada falla con un error de validación.

Ahora `customerId` es la clave de partición. Los pedidos de todos los clientes se reparten entre particiones. "Listar los pedidos abiertos del almacén" necesita otra clave, que resuelve la siguiente lección con un **índice secundario global** en lugar de poner `status` en la clave de partición de la tabla base.

:::predict ¿Por qué conviene derivar las claves de DynamoDB de los patrones reales de consulta antes de crear la tabla?
DynamoDB solo indexa la clave primaria e índices secundarios, por lo que alinear los patrones evita costosos Scans de toda la tabla.
:::

:::warning Evitar valores de baja cardinalidad como status como clave de partición
- **Clave de partición de baja cardinalidad** (`status`, `type`, una fecha). Partición caliente, limitación de tráfico con poca carga total.
- **Diseñar como en SQL y escanear.** Si un patrón de acceso necesita un `Scan`, cambia las claves o añade un índice.
- **Palabras reservadas en las expresiones.** Usa `ExpressionAttributeNames`.
- **Olvidar que `BatchWriteItem` no es atómica.** Reintenta los `UnprocessedItems` con retroceso.
- **Usar `PutItem` cuando quería actualizar.** Reemplaza el elemento completo y borra los demás atributos.
- **Números de punto flotante y `Decimal`.** Los números de DynamoDB son decimales. Conviértalos para JSON, y evite los flotantes binarios para el dinero (guarde los céntimos como enteros).
:::

:::exam-lens Distinguir GetItem, PutItem, UpdateItem y ConditionExpression
- Elija las claves de partición y de ordenación a partir de una lista de patrones de acceso, e identifique un diseño con claves calientes.
- Conozca los tipos de clave primaria y el límite de tamaño de los elementos.
- Use escrituras condicionales para la idempotencia y el bloqueo optimista, y reconozca `ConditionalCheckFailedException`.
- Elija la operación adecuada: `GetItem` para una clave completa, `Query` para una partición, `BatchGetItem` y `BatchWriteItem` para lotes.
- Entienda la serialización con la interfaz de documento del SDK y las palabras reservadas.

Puntos clave:

- Una tabla de DynamoDB necesita una clave primaria: solo la clave de partición, o clave de partición más clave de ordenación.
- El rendimiento solo se equilibra cuando las solicitudes se reparten entre muchos valores de clave de partición. Elija claves de alta cardinalidad.
- Diseñe a partir de los patrones de acceso. Use `Query` sobre una partición, no `Scan`.
- Las expresiones condicionales dan inserciones idempotentes y bloqueo optimista.
- Las llamadas por lotes no son atómicas y pueden devolver elementos no procesados.
:::
