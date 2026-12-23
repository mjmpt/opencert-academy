---
id: dva3-l-1.1b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.1
lang: es
title: 'Llamar a AWS desde el código: SDK, CLI, reintentos y resiliencia'
summary: Cómo los SDK y la CLI firman y envían las solicitudes, cómo funcionan los reintentos con retroceso exponencial y variación aleatoria, y cómo crear llamadas resilientes a AWS y a servicios de terceros.
sources:
- url: https://docs.aws.amazon.com/sdkref/latest/guide/feature-retry-behavior.html
  title: Retry behavior (AWS SDKs and Tools reference guide)
  checked: 2026-12-13
  expect:
  - retry
  - backoff
- url: https://docs.aws.amazon.com/sdkref/latest/guide/standardized-credentials.html
  title: Credential providers (AWS SDKs and Tools reference guide)
  checked: 2026-12-13
  expect:
  - credential provider chain
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Programming.Errors.html
  title: Error handling with DynamoDB
  checked: 2026-12-13
  expect:
  - provisionedthroughputexceededexception
  - exponential backoff
- url: https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-files.html
  title: Configuration and credential file settings (AWS CLI)
  checked: 2026-12-13
  expect:
  - credentials
  - profile
- url: https://aws.amazon.com/documentation-overview/kiro/
  title: Kiro documentation overview
  checked: 2026-12-13
  expect:
  - Spec-driven coding
  - generating code, tests
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/conversation-inference.html
  title: Carry out a conversation with the Converse API
  checked: 2026-12-13
  expect:
  - Converse API
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/dva-03-in-scope-services.html
  title: DVA-C03 in-scope AWS services
  checked: 2026-12-13
  expect:
  - Amazon Bedrock AgentCore
  - Amazon Quick
  - Kiro
- url: https://docs.aws.amazon.com/bedrock/latest/APIReference/API_runtime_Converse.html
  title: Converse (Amazon Bedrock Runtime API Reference)
  checked: 2026-12-13
  expect:
  - modelId
  - stopReason
---

:::brief Los reintentos del SDK convierten throttling transitorio en cobros duplicados
El trabajo de importación de su equipo copia 40,000 registros en Amazon DynamoDB cada noche. Dos veces por semana se interrumpe a mitad de camino con `ProvisionedThroughputExceededException`, y una vez se quedó colgado durante una hora porque la API de precios de un socio dejó de responder. El trabajo llama a AWS mediante el SDK y al socio mediante HTTP simple. Debe lograr que ambas llamadas sobrevivan a fallos breves sin saturar un servicio que ya tiene problemas.
:::

## Configurar clientes del SDK, reintentos, timeouts y backoff de forma segura

### Cada servicio de AWS es una API HTTPS

Cada servicio de AWS expone una API HTTPS. Una solicitud indica una acción (`PutItem`, `SendMessage`), lleva parámetros y se **firma** con credenciales mediante Signature Version 4, para que el servicio sepa qué entidad la envió. Rara vez se construye eso a mano:

- Los **SDK de AWS** (boto3 para Python, JavaScript, Java, .NET, Go y otros) envuelven la API en objetos del lenguaje, firman las solicitudes, serializan los datos y reintentan.
- La **AWS CLI v2** es una línea de comandos construida sobre las mismas APIs: `aws <service> <operation> --parameter value`.
- Las **herramientas de infraestructura**, como AWS SAM y CloudFormation, llaman a las mismas APIs por usted.

Todos ellos buscan credenciales en un orden fijo llamado **cadena de proveedores de credenciales**. Una cadena típica revisa primero la configuración explícita en el código, luego las variables de entorno, después los archivos de configuración y credenciales compartidos, luego la identidad web o SSO y, por último, las credenciales del rol del contenedor o de la instancia. El orden exacto varía ligeramente entre SDK, por eso la regla estándar en AWS es que el código no debe contener claves. En los servicios de cómputo, el SDK encuentra automáticamente las credenciales del rol de la función Lambda, la tarea de ECS o la instancia EC2.

### Errores que debe distinguir

| Clase | Ejemplos | ¿Reintentar? |
|---|---|---|
| Error de cliente (4xx), la solicitud es incorrecta | `ValidationException`, `AccessDeniedException`, `ResourceNotFoundException` | No. Corrija la solicitud. |
| Limitación de solicitudes | `ThrottlingException`, `ProvisionedThroughputExceededException`, `TooManyRequestsException` | Sí, con retroceso. |
| Error de servidor (5xx), transitorio | `InternalServerError`, `ServiceUnavailable` | Sí, con retroceso. |
| Tiempos de espera y conexiones cortadas | tiempo de lectura agotado, fallo de DNS | Sí, si la llamada se puede repetir sin riesgo. |

Reintentar una solicitud que nunca podrá tener éxito (por un permiso que falta) desperdicia tiempo y cuota.

### Retroceso exponencial y variación aleatoria

Si muchos clientes reintentan en el mismo momento, vuelven a golpear el servicio todos juntos. El **retroceso exponencial** espera más tiempo después de cada intento fallido (por ejemplo 100 ms, 200 ms, 400 ms, 800 ms). La **variación aleatoria** (*jitter*) añade azar a cada espera para que los clientes no reintenten al mismo ritmo. La documentación de DynamoDB recomienda el retroceso exponencial para las solicitudes limitadas, y los SDK de AWS ya lo hacen por usted. La conducta de reintento del SDK tiene ajustes: un **número máximo de intentos**, un **modo de reintento** (por ejemplo `standard` o `adaptive`) y tiempos de espera. El modo `adaptive` de algunos SDK también reduce el ritmo del cliente cuando detecta limitaciones.

Puede configurarlos sin cambiar el código. Con variables de entorno o con el archivo de configuración compartido:

```ini
# ~/.aws/config
[default]
region = eu-west-1
retry_mode = standard
max_attempts = 5
```

Y para un solo cliente en Python:

```python
import boto3
from botocore.config import Config

cfg = Config(
    retries={"max_attempts": 6, "mode": "standard"},
    connect_timeout=3,
    read_timeout=10,
)
dynamodb = boto3.client("dynamodb", config=cfg)
```

Configure siempre los **tiempos de espera**. Una llamada sin tiempo de espera puede quedarse colgada durante mucho tiempo y retener un hilo, una conexión o una invocación de Lambda por la que paga.

### Resiliencia para llamadas a terceros

El SDK reintenta las llamadas a AWS por usted. Para otras dependencias HTTP, añada usted mismo las mismas ideas:

- **Reintentar con retroceso exponencial y variación aleatoria**, solo para fallos transitorios, con un máximo pequeño.
- **Tiempos de espera** para la conexión y la lectura.
- **Cortacircuitos (circuit breaker)**: tras un número de fallos consecutivos, el cortacircuitos se "abre" y las llamadas fallan de inmediato durante un periodo de enfriamiento, lo que protege sus hilos y al servicio que falla. Pasado el enfriamiento, deje pasar una llamada de prueba ("semiabierto") y se cierra de nuevo si esa llamada tiene éxito.
- **Idempotencia**: un reintento no debe crear un segundo cobro ni un segundo pedido. Envíe una clave de idempotencia que el receptor use para ignorar una repetición, o usa una escritura condicional.
- **Alternativas (fallbacks)**: sirve datos en caché o por defecto cuando la dependencia está caída, y ponga en una cola el trabajo que no puede hacer ahora.
- **Gestión de mensajes fallidos**: los fallos que agotan los reintentos se envían a un lugar donde una persona o un trabajo puedan revisarlos.

### Paginación y lotes

Las operaciones de listado y escaneo devuelven páginas. La respuesta puede incluir un token de continuación (`NextToken`, `LastEvaluatedKey`, `NextContinuationToken`). Un bucle que lo ignora procesa solo la primera página sin avisar. Los SDK ofrecen paginadores. Las operaciones por lotes, como `BatchWriteItem` (hasta 25 elementos) o `SendMessageBatch` de SQS (hasta 10 mensajes), reducen los viajes de ida y vuelta, pero pueden **fallar parcialmente**: la respuesta lista los elementos no procesados y debe reintentar solo esos.

### Desarrollo de código con asistencia de IA

Un asistente de código puede redactar una función a partir de una especificación, sugerir completados, explicar código o proponer una refactorización. Trate cada resultado como un cambio propuesto. El desarrollador todavía debe comprobar el comportamiento, las dependencias, los permisos y los hallazgos de seguridad antes de aprobarlo. Una prueba generada puede omitir un caso límite si la especificación no lo incluye. Mantenga la especificación y las pruebas de aceptación bajo control de versiones para que quienes revisan comparen el cambio con el comportamiento esperado.

Kiro admite el desarrollo basado en especificaciones. Mantenga revisables los requisitos, el diseño y las tareas de implementación; después compruebe el código generado con pruebas y herramientas de seguridad. Amazon Bedrock Runtime permite la inferencia de modelos; Amazon Bedrock AgentCore admite aplicaciones de agentes; Amazon Quick es una aplicación de IA administrada incluida en el alcance. Elija el servicio según la tarea y los controles de datos.

### Integración de un servicio de IA administrado de AWS

Una aplicación puede invocar modelos administrados mediante las API de Amazon Bedrock Runtime. La aplicación envía una solicitud a un modelo aprobado y procesa la respuesta. Mantenga el acceso al modelo en el rol IAM de la aplicación, seleccione el modelo de forma deliberada y valide los datos de solicitud y respuesta. La respuesta del modelo es una entrada no confiable. No debe eludir la autorización ni las reglas del negocio.

Por ejemplo, un servicio de soporte puede enviar un resumen redactado del ticket para obtener una clasificación preliminar y guardar el resultado para que lo revise una persona. La aplicación debe gestionar la limitación de solicitudes y los errores, enviar solo los datos necesarios y no tratar el texto generado como una instrucción ejecutable. La API Converse de Bedrock ofrece una interfaz de mensajes uniforme para los modelos compatibles.

| Tarea de desarrollo | Uso adecuado | Comprobación necesaria |
| --- | --- | --- |
| Completar código | Redactar código local repetitivo | Revisar lógica, dependencias y permisos |
| Asistencia para revisar código | Señalar posibles defectos | Confirmar cada hallazgo con el código y las pruebas |
| Inferencia de un modelo administrado | Clasificar o resumir datos aprobados | Validar el tratamiento de datos y desconfiar de la salida |

Los errores comunes incluyen integrar código generado sin pruebas, enviar datos sensibles sin aprobación de la política, conceder permisos IAM amplios a la aplicación del modelo y ejecutar directamente la salida generada.

```oca-lab
{
  "id": "dva3-l-1-1b-sdk-retry-triage",
  "type": "branch",
  "title": "Diagnosticar reintentos del SDK y cobros duplicados",
  "prompt": "Un worker de pagos observa picos de ThrottlingException y dos cobros duplicados tras una lentitud temporal. Elija el siguiente paso.",
  "trademark": "Simulación en navegador basada en la documentación oficial de AWS. Amazon Web Services y AWS son marcas comerciales de Amazon.com, Inc. o sus afiliadas. OpenCert Academy no está afiliada a AWS.",
  "start": "retry",
  "nodes": {
    "retry": {
      "prompt": "El worker reintenta de inmediato en un bucle sin espera. ¿Qué corrige la tormenta de reintentos de forma segura?",
      "choices": [
        {
          "label": "Usar backoff exponencial acotado con jitter y un token de idempotencia",
          "next": "verify",
          "verdict": "best",
          "outcome": "El tráfico de reintentos se suaviza y cesan los cobros duplicados",
          "explain": "El backoff con jitter reduce la contención y las claves de idempotencia evitan efectos duplicados."
        },
        {
          "label": "Duplicar los reintentos máximos sin espera",
          "verdict": "avoid",
          "outcome": "El throttling empeora y aumentan las escrituras duplicadas",
          "explain": "Reintentar de inmediato satura aún más el servicio afectado."
        }
      ]
    },
    "verify": {
      "prompt": "Una solicitud sigue agotando el tiempo de espera del cliente tras confirmarse en el servidor. ¿Cómo confirmar el estado?",
      "choices": [
        {
          "label": "Reintentar con la misma clave de idempotencia para que el servidor deduplique",
          "verdict": "best",
          "outcome": "El servidor devuelve el resultado existente sin cobrar dos veces",
          "explain": "La idempotencia garantiza reintentos seguros cuando el resultado de red es incierto."
        },
        {
          "label": "Generar un nuevo ID de pedido en cada intento",
          "verdict": "avoid",
          "outcome": "Cada reintento genera un cobro independiente",
          "explain": "Cambiar la clave anula la deduplicación en el servidor."
        }
      ]
    }
  }
}
```

## Combinar reintentos con jitter y claves de idempotencia

Un controlador de soporte recibe un ID de modelo aprobado y un resumen del ticket que el paso de redacción ya sanitizó. La llamada devuelve un borrador en la misma solicitud. Compruebe `stopReason` y envíe el texto a una persona para su revisión antes de usarlo. La salida del modelo sigue siendo contenido no confiable.

```python
import boto3


def summarize_ticket(approved_model_id: str, sanitized_ticket: str) -> str:
    runtime = boto3.client("bedrock-runtime")
    response = runtime.converse(
        modelId=approved_model_id,
        messages=[{
            "role": "user",
            "content": [{"text": f"Summarize this support ticket in one sentence: {sanitized_ticket}"}],
        }],
        inferenceConfig={"maxTokens": 128},
    )

    stop_reason = response["stopReason"]
    if stop_reason != "end_turn":
        raise ValueError(f"Review incomplete model response: {stop_reason}")

    message = response["output"]["message"]
    draft = "".join(
        block["text"] for block in message["content"] if "text" in block
    ).strip()
    return draft
```


Corrija la importación nocturna en tres pasos.

1. **Deje que el SDK reintente las limitaciones.** Suba `max_attempts` y use el modo `standard`. Si DynamoDB sigue limitando después de eso, la solución real es la capacidad (consulte las lecciones de DynamoDB), no más reintentos.
2. **Gestione los fallos parciales de los lotes.** `BatchWriteItem` puede devolver `UnprocessedItems`. Repita con retroceso hasta que la lista esté vacía:

```python
import random
import time

def write_all(client, table, items):
    request = {table: [{"PutRequest": {"Item": i}} for i in items]}
    delay = 0.1
    while request:
        resp = client.batch_write_item(RequestItems=request)
        request = resp.get("UnprocessedItems") or {}
        if request:
            time.sleep(delay + random.uniform(0, delay))  # jitter
            delay = min(delay * 2, 5)                      # exponential, capped
```

3. **Proteja la llamada al socio.** Envuelve la solicitud HTTP en un tiempo de espera, un reintento acotado y un cortacircuitos. Un cortacircuitos mínimo solo necesita un contador de fallos y una marca de tiempo:

```python
import time
import requests

class Breaker:
    def __init__(self, limit=5, cooldown=30):
        self.limit, self.cooldown = limit, cooldown
        self.failures, self.opened_at = 0, 0.0

    def call(self, url):
        if self.failures >= self.limit and time.time() - self.opened_at < self.cooldown:
            raise RuntimeError("circuit open: skipping call")
        try:
            r = requests.get(url, timeout=(3, 10))
            r.raise_for_status()
            self.failures = 0
            return r.json()
        except requests.RequestException:
            self.failures += 1
            self.opened_at = time.time()
            raise
```

Cuando el circuito está abierto, el trabajo escribe el registro en una cola de "reintentar más tarde" en lugar de esperar. La importación termina, y los precios fallidos se procesan por la mañana.

Para comprobar qué credenciales usará la CLI cuando depure un "acceso denegado" en un script, ejecute `aws sts get-caller-identity`. Muestra la cuenta y el ARN de la entidad que resolvió la cadena del SDK, que es la forma más rápida de ver si el trabajo se ejecuta con el rol que cree.

:::predict ¿Por qué añadir jitter al backoff exponencial ayuda durante un breve episodio de throttling?
El jitter distribuye los reintentos en el tiempo para evitar que todos los clientes vuelvan a golpear el servicio simultáneamente.
:::

:::warning Evitar reintentos ilimitados en escrituras no idempotentes
- **Reintentar todo.** `AccessDeniedException` y `ValidationException` volverán a fallar. Reintente solo las limitaciones, los errores 5xx y los errores de red.
- **Reintentos sin retroceso.** Un bucle de reintentos ajustado convierte una lentitud breve en una caída, porque todos los clientes golpean el servicio a la vez.
- **Sin tiempos de espera.** Una dependencia colgada deja su Lambda colgada hasta agotar todo su tiempo límite, y paga por la espera.
- **Ignorar `UnprocessedItems` o los tokens de paginación.** El trabajo informa éxito mientras faltan datos.
- **Codificar claves de acceso** en el código o en una imagen de contenedor. Use roles y la cadena de credenciales, y guarde las claves locales en perfiles de `~/.aws/credentials`.
- **Reintentar a ciegas llamadas no idempotentes.** Un "cobrar tarjeta" reintentado puede cobrar dos veces. Use claves de idempotencia.
:::

:::exam-lens Diagnosticar throttling, timeouts y tormentas de reintentos
- Elija el retroceso exponencial con variación aleatoria para las limitaciones, y sepa que los SDK ya reintentan por defecto.
- Distingue los errores que deben reintentarse (limitaciones, 5xx) de los que deben corregirse (errores 4xx de autorización y validación).
- Reconozca el cortacircuitos como el patrón para una dependencia externa que falla, y la cola de mensajes fallidos para el trabajo que sigue fallando.
- Explique la cadena de proveedores de credenciales y por qué los roles son mejores que las claves incrustadas.
- Gestione correctamente la paginación y los fallos parciales de los lotes en el código.

Puntos clave:

- Los SDK y la CLI firman las llamadas a la API y encuentran las credenciales mediante una cadena de proveedores.
- Reintente las limitaciones y los errores transitorios con retroceso exponencial y variación aleatoria. No reintente errores de autorización ni de validación.
- Configure tiempos de espera y un número máximo de intentos en cada cliente.
- Use cortacircuitos, alternativas y claves de idempotencia para las llamadas a terceros.
- Recorre los tokens de paginación y los `UnprocessedItems` de las llamadas por lotes.
:::
