---
id: dva3-l-4.3b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-4.3
- dva3-1.2
lang: es
title: 'Rendimiento de Lambda: arranques en frío, concurrencia y acceso a VPC'
summary: El ciclo de vida del entorno de ejecución, los arranques en frío y cómo reducirlos, la concurrencia reservada y aprovisionada, el ajuste de memoria y el acceso a recursos privados de una VPC.
sources:
- url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-runtime-environment.html
  title: Understanding the Lambda execution environment lifecycle
  checked: 2026-12-13
  expect:
  - init
  - cold start
- url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-concurrency.html
  title: Understanding Lambda function scaling
  checked: 2026-12-13
  expect:
  - reserved concurrency
  - provisioned concurrency
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-concurrency.html
  title: Configuring reserved concurrency and provisioned concurrency
  checked: 2026-12-13
  expect:
  - provisioned concurrency
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-vpc.html
  title: Giving Lambda functions access to resources in an Amazon VPC
  checked: 2026-12-13
  expect:
  - subnets
  - security groups
- url: https://docs.aws.amazon.com/lambda/latest/dg/best-practices.html
  title: Best practices for working with Lambda functions
  checked: 2026-12-13
  expect:
  - handler
---

:::brief Una Lambda en VPC sufre arranques en frío y agota conexiones
Una API de checkout funciona en Lambda. A las 09:00, los primeros clientes ven una respuesta de cuatro segundos y después todo va rápido. Durante una venta relámpago, la función alcanza su techo de concurrencia, otras funciones de la cuenta empiezan a sufrir limitación de tráfico (throttling) y la función que lee una base de datos RDS privada ya no puede llegar a la API pública de pagos después de que alguien la conectara a una VPC. Son tres comportamientos distintos de Lambda, y cada uno tiene un parámetro documentado.
:::

## Resolver arranques en frío, concurrencia aprovisionada y red VPC

### El ciclo de vida del entorno de ejecución

Lambda ejecuta su código en un **entorno de ejecución**, un espacio aislado con su runtime, su código y sus capas. Su vida tiene tres fases:

1. **Inicialización (Init)**: Lambda arranca el entorno, carga las extensiones y el runtime, y ejecuta su código **fuera del handler** (importaciones, creación de clientes, variables globales).
2. **Invocación (Invoke)**: el handler se ejecuta para un evento.
3. **Cierre (Shutdown)**: Lambda termina el entorno tras un periodo sin uso.

Un **arranque en frío (cold start)** es una invocación que primero tiene que ejecutar la fase de inicialización. Una invocación **en caliente (warm)** reutiliza un entorno existente y omite la inicialización. La reutilización no está garantizada, así que nunca conviene depender de ella para la corrección, pero sí aprovecharla para la velocidad: los clientes del SDK, las conexiones a bases de datos y la configuración cargada se crean **fuera del handler**, para que se construyan una vez por entorno.

Lo que alarga un arranque en frío es un paquete o una imagen grandes, importaciones pesadas, un inicio lento del runtime (Java y .NET arrancan más despacio que Python o Node.js, salvo que se ajusten), la configuración de red y el trabajo hecho en la inicialización, como obtener secretos. Se reduce recortando dependencias, importando de forma diferida, eligiendo un runtime más ligero, asignando más memoria (más CPU acelera la inicialización) y usando funciones de precalentamiento (concurrencia aprovisionada y SnapStart en los runtimes compatibles).

### Concurrencia

La **concurrencia** es el número de entornos de ejecución que atienden solicitudes al mismo tiempo. Un entorno atiende una solicitud a la vez. Si llegan solicitudes mientras todos los entornos están ocupados, Lambda crea más, hasta los límites:

- La **cuota de concurrencia de la cuenta** por Región (la página de cuotas indica un valor predeterminado de 1.000, que se puede aumentar). Todas las funciones la comparten.
- Una **tasa de escalado** por función (1.000 entornos de ejecución cada 10 segundos por función).

Cuando la demanda supera el límite, Lambda aplica **throttling**: los llamadores síncronos reciben un `429` (`TooManyRequestsException`), los eventos asíncronos se ponen en cola y se reintentan, y las fuentes basadas en sondeo se ralentizan.

Dos parámetros controlan la parte que recibe una función:

| Parámetro | Qué hace | Costo | Cuándo se usa |
|---|---|---|---|
| **Concurrencia reservada** | Garantiza a una función una porción del pool de la cuenta **y** la limita a ese número. Con 0, la función se detiene. | Gratis | Proteger una función crítica de quedarse sin capacidad, o proteger una base de datos de downstream de demasiadas conexiones |
| **Concurrencia aprovisionada** | Mantiene un número de entornos inicializados y listos, de modo que esas invocaciones no tienen arranque en frío | Se paga por la cantidad aprovisionada | Tráfico sensible a la latencia con picos previsibles |

La concurrencia aprovisionada se aplica a una **versión o un alias**, no a `$LATEST`. Puede programarse con Application Auto Scaling (escalar hacia arriba antes de las 09:00 y reducir por la noche). Las solicitudes por encima de la cantidad aprovisionada usan entornos bajo demanda normales.

### Ajuste de memoria

La memoria determina la CPU. Una función puede ejecutarse **más rápido y costar lo mismo o menos** con más memoria, porque el precio es la memoria multiplicada por la duración. La forma de encontrar el punto óptimo es ejecutar la función con varios tamaños de memoria y comparar duración y costo. La herramienta de código abierto AWS Lambda Power Tuning lo automatiza con Step Functions. CloudWatch muestra `Max Memory Used` en la línea REPORT del log, así que se puede ver si la función tiene más memoria de la necesaria.

### Acceder a recursos privados: Lambda en una VPC

De forma predeterminada, una función se ejecuta en una red administrada por AWS que tiene acceso saliente a internet, pero no puede llegar a las subredes privadas de su VPC. Para llegar a una instancia de RDS, a un clúster de ElastiCache o a un servicio interno, se conecta la función a la VPC indicando **subredes** y **grupos de seguridad**. Lambda crea interfaces de red elásticas en esas subredes (compartidas entre entornos, mediante Hyperplane).

Una función conectada a una VPC pierde su acceso predeterminado a internet. Usa las tablas de rutas de **sus** subredes. Para llamadas salientes a internet, la función va en **subredes privadas** con una ruta a una **puerta de enlace NAT** en una subred pública. Para los servicios de AWS se puede evitar el NAT creando **endpoints de VPC**: un endpoint de tipo gateway para S3 y DynamoDB, y endpoints de interfaz para la mayoría de los demás (Secrets Manager, SQS, etc.). También conviene comprobar que el grupo de seguridad permite el tráfico saliente y que el grupo de seguridad del destino permite el tráfico entrante desde el grupo de seguridad de la función.

Una función solo debe conectarse a una VPC si necesita recursos privados: añade configuración, y la puerta de enlace NAT tiene un costo por hora y otro por GB.

### Conexiones a bases de datos

Cada entorno mantiene su propia conexión. Con cientos de entornos concurrentes, una base de datos relacional puede quedarse sin conexiones. **Amazon RDS Proxy** agrupa y comparte las conexiones para que las funciones no agoten la base de datos. La concurrencia reservada de la función también puede limitar el paralelismo.

**Suponer que el entorno en caliente se reutiliza.** Use la caché para la velocidad, nunca para la corrección.

```oca-lab
{
  "id": "dva3-l-4-3b-lambda-perf-triage",
  "type": "branch",
  "title": "Diagnosticar arranques en frío y timeouts VPC en Lambda",
  "prompt": "Una Lambda dentro de una VPC agota el tiempo al llamar a Secrets Manager y muestra picos de Init Duration por la mañana. Elija las correcciones.",
  "trademark": "Simulación en navegador basada en la documentación oficial de AWS. Amazon Web Services y AWS son marcas comerciales de Amazon.com, Inc. o sus afiliadas. OpenCert Academy no está afiliada a AWS.",
  "start": "vpc",
  "nodes": {
    "vpc": {
      "prompt": "La función está en una subred privada sin NAT gateway ni endpoint VPC para Secrets Manager. ¿Por qué expira?",
      "choices": [
        {
          "label": "No hay ruta de red al endpoint de Secrets Manager; añada un interface VPC endpoint o NAT",
          "next": "cold",
          "verdict": "best",
          "outcome": "Se restablece la conectividad con Secrets Manager dentro de la VPC",
          "explain": "Las subredes privadas no alcanzan endpoints públicos de AWS sin NAT o VPC endpoint."
        },
        {
          "label": "Subir la concurrencia reservada de Lambda a 500",
          "verdict": "avoid",
          "outcome": "Las 500 ejecuciones siguen agotando el tiempo sin ruta de red",
          "explain": "Los límites de concurrencia no resuelven la falta de enrutamiento VPC."
        }
      ]
    },
    "cold": {
      "prompt": "La conectividad funciona, pero los picos matutinos muestran Init Duration de varios segundos. ¿Qué resuelve los arranques en frío?",
      "choices": [
        {
          "label": "Habilitar concurrencia aprovisionada en la ventana pico y mover la inicialización del SDK fuera del handler",
          "verdict": "best",
          "outcome": "Los entornos precalentados atienden las ráfagas sin picos de arranque en frío",
          "explain": "La concurrencia aprovisionada preinicializa entornos para evitar la latencia inicial."
        },
        {
          "label": "Reducir la memoria Lambda a 128 MB para ahorrar en arranque",
          "verdict": "avoid",
          "outcome": "Menos CPU ralentiza aún más la inicialización",
          "explain": "Bajar la memoria reduce la CPU disponible durante el arranque."
        }
      ]
    }
  }
}
```

## Reutilizar conexiones y verificar rutas NAT o endpoints VPC

Diagnostique la lentitud de las 09:00. En CloudWatch Logs, los arranques en frío muestran un `Init Duration` en la línea REPORT:

```
REPORT RequestId: 7a1f... Duration: 112.40 ms Billed Duration: 113 ms
Memory Size: 512 MB Max Memory Used: 98 MB Init Duration: 3412.55 ms
```

Un tiempo de inicialización de unos 3,4 segundos apunta a importaciones pesadas o a un paquete grande. Mueva la creación de clientes fuera del handler y cargue de forma diferida las bibliotecas poco usadas:

```python
import os, json
import boto3                               # runs once per environment

ssm = boto3.client("ssm")
_config = None                             # cached after the first call

def get_config():
    global _config
    if _config is None:                    # lazy, once per environment
        _config = json.loads(ssm.get_parameter(Name=os.environ["CFG"])["Parameter"]["Value"])
    return _config

def handler(event, context):
    cfg = get_config()
    import pandas as pd                    # only on the code path that needs it
    ...
```

Para el tráfico previsible de la mañana, agregue concurrencia aprovisionada al alias y limite la función que consume demasiado:

```bash
aws lambda put-provisioned-concurrency-config \
  --function-name checkout --qualifier prod \
  --provisioned-concurrent-executions 20

aws lambda put-function-concurrency \
  --function-name report-export --reserved-concurrent-executions 50
```

Para el problema de la VPC, la función necesita una ruta desde una subred privada a una puerta de enlace NAT (o a un endpoint de interfaz de VPC para el servicio de AWS que llama). Conéctela:

```bash
aws lambda update-function-configuration --function-name orders-db \
  --vpc-config SubnetIds=subnet-0a1,subnet-0b2,SecurityGroupIds=sg-0f3
```

Después, confirme que la tabla de rutas de esas subredes envía `0.0.0.0/0` a una puerta de enlace NAT. El rol de ejecución también necesita los permisos administrados `AWSLambdaVPCAccessExecutionRole` (para crear y eliminar las interfaces de red).

La venta relámpago: aumente la cuota de la cuenta con una solicitud en Service Quotas, aplique concurrencia aprovisionada al alias de checkout y reserve concurrencia para las funciones por lotes, de modo que no dejen sin capacidad a checkout.

:::predict ¿La concurrencia reservada elimina los arranques en frío en AWS Lambda?
No. La concurrencia reservada limita y garantiza ejecuciones simultáneas máximas; la concurrencia aprovisionada mantiene entornos preinicializados.
:::

:::warning Evitar conectar Lambda a una VPC salvo que necesite recursos privados
- **Crear clientes dentro del handler.** Cada invocación paga la configuración y puede agotar las conexiones.
- **Concurrencia aprovisionada en `$LATEST`.** No es compatible. Use una versión o un alias.
- **Tomar la concurrencia reservada solo como garantía.** También es un límite estricto. Si se configura demasiado bajo, limita la propia función.
- **Conectar una función a una VPC y perder internet.** Agregue una puerta de enlace NAT o endpoints de VPC. Una subred pública no ayuda, porque las interfaces de la función no tienen IP pública.
- **Ajustar solo el timeout.** La memoria controla la CPU. Mida con varios tamaños de memoria.
- **Abrir una conexión nueva a la base de datos en cada invocación sin proxy.** La concurrencia multiplica las conexiones. Use RDS Proxy.
:::

:::exam-lens Distinguir concurrencia reservada de concurrencia aprovisionada
- Explicar la inicialización, la invocación y el arranque en frío, y decidir dónde va el código de inicialización.
- Elegir entre concurrencia reservada y aprovisionada según el síntoma: falta de capacidad o protección frente a latencia de arranque en frío.
- Resolver la limitación (`429`) con la cuota, la concurrencia reservada o una cola delante.
- Dar a una función de Lambda acceso a la red privada y restaurar el acceso saliente con NAT o endpoints de VPC.
- Ajustar la memoria midiendo, y usar RDS Proxy ante la presión de conexiones.

Puntos clave:

- El código de inicialización se ejecuta una vez por entorno. Conviene crear los clientes y cargar la configuración fuera del handler.
- La concurrencia son entornos en paralelo. El pool de la cuenta se comparte, con una cuota predeterminada de 1.000.
- La concurrencia reservada garantiza y limita. La aprovisionada elimina los arranques en frío y tiene costo.
- Conectar a una VPC solo para recursos privados, y planificar NAT o endpoints para las llamadas salientes.
- Más memoria significa más CPU. El ajuste se hace midiendo.
:::
