---
id: dva3-l-1.3c
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.3
lang: es
title: Capacidad, TTL, flujos y transacciones de DynamoDB
summary: Capacidad aprovisionada frente a bajo demanda, cálculo de unidades de capacidad de lectura y escritura, limitación de tráfico, tiempo de vida (TTL), DynamoDB Streams y transacciones.
sources:
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/capacity-mode.html
  title: DynamoDB capacity modes
  checked: 2026-12-13
  expect:
  - on-demand
  - provisioned
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html
  title: DynamoDB read and write operations
  checked: 2026-12-13
  expect:
  - strongly consistent read request of an item up to 4 kb
  - transactional
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/TTL.html
  title: Using time to live (TTL) in DynamoDB
  checked: 2026-12-13
  expect:
  - time to live
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Streams.html
  title: Change data capture with DynamoDB Streams
  checked: 2026-12-13
  expect:
  - stream
  - 24 hours
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/transaction-apis.html
  title: Working with transactions in DynamoDB
  checked: 2026-12-13
  expect:
  - transactwriteitems
---

:::brief Una venta relámpago dispara ProvisionedThroughputExceededException
El equipo financiero va a lanzar un sitio de venta relámpago. La tabla de DynamoDB verá casi ningún tráfico durante días y luego 20,000 escrituras por segundo durante diez minutos. Las sesiones deben caducar automáticamente a los 30 minutos, un servicio de auditoría necesita cada cambio de la tabla casi en tiempo real, y una transferencia de dinero debe o bien debitar una cuenta y acreditar otra, o no hacer nada. Debe elegir un modo de capacidad y usar TTL, flujos y transacciones correctamente.
:::

## Gestionar capacidad, TTL, streams y transacciones en DynamoDB

### Modos de capacidad

| | Bajo demanda | Aprovisionado |
|---|---|---|
| Usted especifica | Nada | Unidades de capacidad de lectura (RCU) y de escritura (WCU) por segundo |
| Escalado | Acomoda el tráfico de inmediato hasta los límites de la tabla | Manual o Application Auto Scaling |
| Facturación | Por solicitud (unidades de solicitud de lectura y escritura) | Por hora, por la capacidad que configura |
| Ideal para | Tráfico desconocido o con picos, tablas nuevas | Tráfico estable y predecible, costo más bajo con capacidad reservada |

Puede cambiar una tabla de modo (con un límite sobre la frecuencia). La cuota predeterminada de la tabla es de 40,000 unidades de lectura y 40,000 de escritura por segundo por tabla, y se puede aumentar.

### Cálculo de unidades de capacidad (de alto valor para el examen)

Según la documentación de lecturas y escrituras:

- **1 RCU** = una lectura fuertemente consistente por segundo de un elemento **de hasta 4 KB**; o dos lecturas eventualmente consistentes por segundo de hasta 4 KB; o **la mitad** de una lectura transaccional (una lectura transaccional cuesta 2 RCU por cada 4 KB).
- **1 WCU** = una escritura por segundo de un elemento **de hasta 1 KB**. Una escritura transaccional cuesta 2 WCU por cada 1 KB.
- Los tamaños de los elementos se **redondean hacia arriba**: las lecturas al siguiente múltiplo de 4 KB, las escrituras al siguiente múltiplo de 1 KB.

Ejemplos resueltos:

1. Leer 10 elementos por segundo, de 6 KB cada uno, **fuertemente consistente**. Cada lectura se redondea a 8 KB, que son 2 RCU. Total 10 x 2 = **20 RCU**.
2. Las mismas lecturas, **eventualmente consistentes**: la mitad, **10 RCU**.
3. Escribir 5 elementos por segundo, de 2.5 KB cada uno. Redondeados a 3 KB son 3 WCU cada uno. Total 5 x 3 = **15 WCU**.
4. Las mismas escrituras **en transacciones**: el doble, **30 WCU**.
5. Un `Query` que devuelve 10 elementos que suman 40.8 KB se cuenta como una sola operación: el tamaño total se redondea a 44 KB, son 11 unidades si es fuertemente consistente o 5.5 si es eventualmente consistente.

`UpdateItem` consume capacidad según el tamaño mayor entre el elemento antes y después, aunque cambie un solo atributo. Una escritura condicional que falla también consume capacidad de escritura.

### Limitación de tráfico y particiones calientes

Cuando las solicitudes superan la capacidad (aprovisionada) o los límites por segundo de la partición, DynamoDB devuelve `ProvisionedThroughputExceededException` (HTTP 400) o, en tablas bajo demanda, errores de limitación cuando se superan los límites de la tabla. Los SDK reintentan con retroceso exponencial de forma automática. Una limitación persistente significa: añadir capacidad, activar el autoescalado, cambiar a bajo demanda o corregir la clave caliente. La capacidad de ráfaga solo absorbe picos cortos.

### Tiempo de vida (TTL)

**TTL** elimina elementos automáticamente sin consumir capacidad de escritura. Elige un atributo que contenga una hora de caducidad como **marca de tiempo Unix en segundos** (tipo número). Cuando pasa esa hora, DynamoDB elimina el elemento en segundo plano, normalmente en unos pocos días después de caducar. **No** ocurre en el segundo exacto, así que los elementos caducados pueden seguir apareciendo en las lecturas hasta que se eliminan. Fíltrelos en las consultas (`expiresAt > :now`) si la exactitud importa. Las eliminaciones por TTL aparecen en DynamoDB Streams (marcadas como realizadas por el servicio), lo que le permite archivarlas.

### DynamoDB Streams

Un **stream** es un registro ordenado de cambios a nivel de elemento (inserción, modificación, eliminación) que se conserva durante **24 horas**. Elige qué muestra cada registro: `KEYS_ONLY`, `NEW_IMAGE`, `OLD_IMAGE` o `NEW_AND_OLD_IMAGES`. Los registros están ordenados **por elemento**. Los consumidores incluyen Lambda (un mapeo de origen de eventos) y la Kinesis Client Library. Usos típicos: pistas de auditoría, replicación hacia un buscador (OpenSearch), invalidación de caché, envío de un correo de bienvenida al insertar y contadores agregados. Las **tablas globales** replican entre regiones con la misma idea. Para una retención más larga o más consumidores, DynamoDB también puede enviar los cambios a Kinesis Data Streams.

### Transacciones

`TransactWriteItems` agrupa hasta **100** acciones (`Put`, `Update`, `Delete`, `ConditionCheck`) entre elementos y tablas de la misma región y cuenta, y las aplica **todas o ninguna**. `TransactGetItems` lee una instantánea consistente. Cuestan el doble (dos unidades de lectura o escritura por unidad), porque DynamoDB ejecuta una fase de preparación y otra de confirmación. Si una condición falla, toda la transacción se cancela con `TransactionCanceledException`, que indica un motivo por cada acción. Un `ClientRequestToken` hace que la llamada sea **idempotente** durante un periodo corto, así que un reintento tras un error de red no se aplica dos veces. No use transacciones cuando basta con una sola escritura condicional.

**Leer elementos caducados y confiar en ellos.** Compruebe la caducidad en el código.

```oca-lab
{
  "id": "dva3-l-1-3c-dynamodb-throttle",
  "type": "branch",
  "title": "Diagnosticar throttling en DynamoDB durante una venta relámpago",
  "prompt": "Las escrituras de compra reciben ProvisionedThroughputExceededException aunque las métricas totales parecen moderadas. Elija la ruta adecuada.",
  "trademark": "Simulación en navegador basada en la documentación oficial de AWS. Amazon Web Services y AWS son marcas comerciales de Amazon.com, Inc. o sus afiliadas. OpenCert Academy no está afiliada a AWS.",
  "start": "check",
  "nodes": {
    "check": {
      "prompt": "Todas las escrituras comparten una sola clave de partición (productId=PROMO). ¿Qué explica el throttling?",
      "choices": [
        {
          "label": "Una clave de partición caliente concentra el tráfico más allá del límite de una partición",
          "next": "fix",
          "verdict": "best",
          "outcome": "Aísla el sesgo de clave que causa throttling pese a la capacidad disponible",
          "explain": "Una distribución desigual de claves crea particiones calientes incluso con alta capacidad total."
        },
        {
          "label": "Desactivar TTL para liberar capacidad de escritura de inmediato",
          "verdict": "avoid",
          "outcome": "Las eliminaciones TTL son en segundo plano y no corrigen el sesgo de claves",
          "explain": "TTL no consume unidades de capacidad de escritura aprovisionada."
        }
      ]
    },
    "fix": {
      "prompt": "¿Cómo puede el equipo distribuir las escrituras de manera uniforme?",
      "choices": [
        {
          "label": "Añadir una clave de mayor cardinalidad o sufijo de sharding y consultar los fragmentos",
          "verdict": "best",
          "outcome": "La carga se reparte entre particiones y baja el throttling",
          "explain": "Distribuir las claves elimina el cuello de botella de una sola partición."
        },
        {
          "label": "Sustituir llamadas Query por Scans paralelos durante la venta",
          "verdict": "avoid",
          "outcome": "Los Scans consumen mucha más capacidad de lectura y agravan la contención",
          "explain": "Los Scans leen toda la tabla en lugar de ir a ítems específicos."
        }
      ]
    }
  }
}
```

## Diagnosticar particiones calientes, consumo en ráfagas y actualizaciones atómicas

Elija **bajo demanda** para la tabla de venta relámpago y active TTL sobre `expiresAt`:

```bash
aws dynamodb create-table --table-name Sessions \
  --attribute-definitions AttributeName=sessionId,AttributeType=S \
  --key-schema AttributeName=sessionId,KeyType=HASH \
  --billing-mode PAY_PER_REQUEST \
  --stream-specification StreamEnabled=true,StreamViewType=NEW_AND_OLD_IMAGES

aws dynamodb update-time-to-live --table-name Sessions \
  --time-to-live-specification Enabled=true,AttributeName=expiresAt
```

Escriba una sesión que caduca en 30 minutos:

```python
import time, boto3
t = boto3.resource("dynamodb").Table("Sessions")
t.put_item(Item={"sessionId": "s-81f2", "userId": "42",
                 "expiresAt": int(time.time()) + 30 * 60})
```

El servicio de auditoría conecta una función Lambda al stream (consulta la lección de orígenes de eventos de Lambda) y recibe cada cambio con la imagen anterior y la nueva.

La transferencia de dinero, todo o nada:

```python
import boto3
client = boto3.client("dynamodb")

client.transact_write_items(
    ClientRequestToken="transfer-7781",            # idempotency for retries
    TransactItems=[
        {"Update": {
            "TableName": "Accounts",
            "Key": {"accountId": {"S": "A-1"}},
            "UpdateExpression": "SET balance = balance - :amt",
            "ConditionExpression": "balance >= :amt",
            "ExpressionAttributeValues": {":amt": {"N": "250"}}}},
        {"Update": {
            "TableName": "Accounts",
            "Key": {"accountId": {"S": "A-2"}},
            "UpdateExpression": "SET balance = balance + :amt",
            "ExpressionAttributeValues": {":amt": {"N": "250"}}}},
    ],
)
```

Si la cuenta A-1 tiene menos de 250, la condición falla, no cambia nada en ninguna de las dos cuentas, y la llamada lanza `TransactionCanceledException`.

Para dimensionar una tabla aprovisionada: 400 lecturas fuertemente consistentes por segundo de elementos de 6 KB necesitan 400 x 2 = 800 RCU. 100 escrituras por segundo de elementos de 1.5 KB necesitan 100 x 2 = 200 WCU. Añada Application Auto Scaling con una utilización objetivo de alrededor del 70 por ciento para que la capacidad siga a la carga.

:::predict ¿Cuándo debe elegir transacciones de DynamoDB frente a llamadas PutItem y UpdateItem separadas?
Use transacciones cuando varios ítems deban confirmarse o revertirse juntos de forma atómica con garantías ACID.
:::

:::warning Evitar depender de TTL para borrados exactos al segundo
- **Olvidar redondear los tamaños de los elementos hacia arriba.** Una escritura de 1.1 KB son 2 WCU, una lectura de 4.1 KB son 2 RCU.
- **Usar TTL como temporizador exacto.** La caducidad puede retrasarse. Filtre por la marca de tiempo cuando la exactitud importe.
- **TTL en milisegundos.** El atributo debe estar en segundos de época, o los elementos nunca caducan o caducan mal.
- **Suponer que el stream conserva los datos para siempre.** Los registros están disponibles durante 24 horas. Un consumidor que esté caído más tiempo los pierde.
- **Transacciones en todas partes.** Cuestan el doble y tienen límites. Use una escritura condicional para la atomicidad de un solo elemento.
- **Capacidad aprovisionada para una carga con picos.** Limitación durante el pico y desperdicio después. Use bajo demanda o escalado programado.
:::

:::exam-lens Elegir on-demand, provisioned, transacciones o streams según el caso
- Calcule las RCU y las WCU según el tamaño del elemento, la consistencia y las transacciones.
- Elija bajo demanda o aprovisionado según el patrón de tráfico y el objetivo de costo.
- Use TTL correctamente (segundos de época, eliminación no inmediata) y DynamoDB Streams (24 horas, tipos de vista) para procesar cambios.
- Elija `TransactWriteItems` para todo o nada entre elementos, y `ClientRequestToken` para la idempotencia.
- Diagnostique `ProvisionedThroughputExceededException` y responda con retroceso, capacidad o rediseño de la clave.

Puntos clave:

- 1 RCU es una lectura fuertemente consistente de 4 KB por segundo; 1 WCU es una escritura de 1 KB por segundo. Las lecturas eventualmente consistentes cuestan la mitad, las transacciones el doble.
- Bajo demanda encaja con tráfico desconocido o con picos; aprovisionado encaja con carga estable y usa autoescalado.
- TTL elimina los elementos caducados sin costo, pero no de forma instantánea.
- Los streams registran los cambios de elementos durante 24 horas y alimentan a Lambda y otros consumidores.
- Las transacciones son todo o nada entre hasta 100 acciones.
:::
