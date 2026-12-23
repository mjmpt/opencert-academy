---
id: dva3-l-1.1e
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.1
lang: es
title: Crear APIs con Amazon API Gateway
summary: APIs REST frente a APIs HTTP, integración proxy de Lambda, validación de solicitudes, asignaciones y sustitución de códigos de estado, limitación de tráfico, planes de uso y CORS.
sources:
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/rest-api-jwt-authorizer.html
  title: "Control access to REST APIs using JWT authorizers"
  checked: 2026-12-23
  expect: ["JWT authorizer", "403 Forbidden"]
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-vs-rest.html
  title: Choose between REST APIs and HTTP APIs (Amazon API Gateway)
  checked: 2026-12-13
  expect:
  - http api
  - rest api
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/set-up-lambda-proxy-integrations.html
  title: Lambda proxy integrations in API Gateway
  checked: 2026-12-13
  expect:
  - statuscode
  - body
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-method-request-validation.html
  title: Request validation for REST APIs in API Gateway
  checked: 2026-12-13
  expect:
  - validat
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-api-usage-plans.html
  title: Usage plans and API keys for REST APIs
  checked: 2026-12-13
  expect:
  - usage plan
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/how-to-cors.html
  title: CORS for REST APIs in API Gateway
  checked: 2026-12-13
  expect:
  - cors
---

:::brief Una API REST pública debe limitar clientes abusivos y autorizar tokens
El equipo de una aplicación móvil necesita una API pública para productos y pedidos. La versión uno devuelve lo que sea que devuelva el backend, y en la primera semana aparecieron tres problemas: cuerpos JSON mal formados hacían fallar la función Lambda, un socio saturaba la API con solicitudes y ralentizaba a todos, y el front end web no podía llamar a la API desde el navegador por un error de CORS. Usted es responsable de la capa de la API y debe resolver los tres sin reescribir el backend.
:::

## Configurar integraciones, etapas, throttling y autenticación en API Gateway

### Qué hace API Gateway

Amazon API Gateway es una puerta de entrada administrada para APIs. Recibe solicitudes HTTPS, las autentica y limita su tráfico, las valida y transforma, y las reenvía a un backend: una función Lambda, un punto de conexión HTTP, otro servicio de AWS o un recurso de una VPC mediante una integración privada. Escala por usted y no administra servidores.

API Gateway ofrece varios tipos de API:

| Tipo | Notas |
|---|---|
| **API REST** | Conjunto completo de funciones: validación de solicitudes, plantillas de asignación de solicitudes y respuestas, claves de API y planes de uso, políticas de recursos, caché, despliegue canario, AWS WAF, APIs privadas |
| **API HTTP** | Más simple y barata, menor latencia, autorizadores JWT y CORS integrados, menos funciones |
| **API WebSocket** | Comunicación bidireccional para chats y paneles en vivo |

El examen se centra en las APIs REST por su profundidad, pero debe saber que una API HTTP es la opción correcta cuando solo necesita un proxy rápido hacia Lambda o HTTP con autorización JWT, y no necesita planes de uso, caché ni validación de solicitudes.

### Recursos, métodos e integraciones

Una API REST es un árbol de **recursos** (`/orders`, `/orders/{id}`) con **métodos** (`GET`, `POST`). Cada método tiene una **solicitud del método** (lo que envía el cliente), una **solicitud de integración** (lo que se envía al backend), una **respuesta de integración** y una **respuesta del método** (lo que recibe de vuelta el cliente).

Tipos de integración:

- **Proxy de Lambda (`AWS_PROXY`)**: toda la solicitud se pasa a la función como un evento (encabezados, ruta, cadena de consulta, cuerpo). La función debe devolver un objeto JSON con `statusCode`, `headers` y `body` (una cadena). Es la opción más simple y más común. Como la función construye la respuesta completa, API Gateway hace poca transformación.
- **Lambda personalizada (no proxy)**: defina plantillas de asignación que dan forma a la solicitud y a la respuesta con Velocity Template Language (VTL).
- **Proxy HTTP y HTTP personalizada**: para backends web existentes.
- **Integración con servicios de AWS**: llama directamente a una API de AWS, por ejemplo, escribe un elemento en DynamoDB o envía un mensaje SQS, sin una función Lambda en medio.
- **Simulada (mock)**: API Gateway responde por sí mismo, útil para el trabajo temprano en el front end y para pruebas.

### Validación de solicitudes

Una API REST puede revisar las solicitudes **antes** de invocar el backend. Define un **modelo** (un JSON Schema) para el cuerpo y marca como obligatorias las cadenas de consulta o los encabezados necesarios. Un validador de solicitudes rechaza las solicitudes incorrectas con `400 Bad Request` y su Lambda nunca se invoca, así que ahorra costo y evita entradas mal formadas. Actívelo por método con "validar cuerpo" y "validar parámetros de cadena de consulta y encabezados".

### Transformaciones y códigos de estado

Con las integraciones no proxy, las **plantillas de asignación** pueden cambiar la forma de una solicitud o de una respuesta: renombrar campos, añadir valores desde el contexto o aplanar JSON. Las **respuestas de puerta de enlace** personalizan los mensajes de error que genera API Gateway por sí mismo (por ejemplo `403` para una clave que falta, `429` para la limitación de tráfico, `504` para un tiempo de espera agotado en la integración). En la respuesta de integración puede asignar los resultados o errores del backend a códigos HTTP concretos, que es como se sustituye un código de estado (convertir un `200` del backend que trae un error en un `404`, por ejemplo). Con el proxy de Lambda, la función define el código de estado directamente en el objeto que devuelve.

### Limitación de tráfico, claves de API y planes de uso

API Gateway limita el tráfico en varios niveles: a nivel de cuenta por región (la página de cuotas indica 10,000 solicitudes por segundo más una capacidad de ráfaga según el algoritmo de cubo de fichas), con configuraciones por etapa o por método, y por cliente mediante planes de uso. Un **plan de uso** define el límite de tasa (tasa y ráfaga) y la cuota (solicitudes por día, semana o mes), y los asocia a **claves de API**. Las claves de API identifican y contabilizan a un cliente. **No** son un mecanismo de autenticación. Para eso use IAM, Cognito o un autorizador de Lambda (consulte las lecciones de seguridad). Los clientes que superan los límites reciben `429 Too Many Requests`.

### CORS

Los navegadores bloquean que una página web llame a una API de otro origen, a menos que la API indique que está permitido. Esto es **CORS (uso compartido de recursos de origen cruzado)**. En una llamada con un encabezado personalizado o un tipo de contenido JSON, el navegador primero envía una solicitud **preflight** `OPTIONS`. La API debe responderla con `Access-Control-Allow-Origin`, `Access-Control-Allow-Methods` y `Access-Control-Allow-Headers`. En API Gateway activa CORS en el recurso, lo que añade un método `OPTIONS` (integración simulada) en las APIs REST. Con una integración proxy de Lambda, la respuesta **real** (`GET`, `POST`) también debe incluir el encabezado `Access-Control-Allow-Origin`, porque el proxy no lo añade. Las APIs HTTP tienen una opción de CORS que se encarga de esto.

**Olvidar volver a desplegar.** Los cambios en una API REST solo tienen efecto cuando crea un **despliegue** en una etapa.

```oca-walkthrough
{
  "id": "dva3-l-1-1e-apigw-lifecycle",
  "mode": "flow",
  "platform": "Amazon API Gateway",
  "title": "Seguir una solicitud POST /orders en una API REST de API Gateway",
  "caption": "Esta API REST usa un JWT authorizer, validación de solicitudes e integración con Lambda.",
  "trademark": "Diagrama ilustrativo basado en la documentación oficial de AWS. Amazon Web Services y AWS son marcas comerciales de Amazon.com, Inc. o sus afiliadas. OpenCert Academy no está afiliada a AWS.",
  "nodes": [
    {
      "id": "client",
      "label": "Client",
      "sub": "Solicitud HTTPS"
    },
    {
      "id": "auth",
      "label": "Authorizer",
      "sub": "JWT / orders.write"
    },
    {
      "id": "throttle",
      "label": "Stage & Throttle",
      "sub": "Límites de tasa y ráfaga"
    },
    {
      "id": "backend",
      "label": "Integration",
      "sub": "Lambda o HTTP"
    }
  ],
  "steps": [
    {
      "label": "1. Recibir solicitud HTTPS",
      "note": "API Gateway termina TLS y coincide la ruta y el método configurados.",
      "activeNodes": [
        "client"
      ]
    },
    {
      "label": "2. Evaluar autorización",
      "note": "Para POST /orders, el JWT authorizer comprueba el token. Un token caducado devuelve 401. Un token válido sin el scope obligatorio orders.write devuelve 403.",
      "activeNodes": [
        "auth"
      ]
    },
    {
      "label": "3. Aplicar throttling y validación",
      "note": "Un cuerpo incorrecto puede devolver 400 con la validación activada. Las solicitudes que superen el límite pueden recibir 429. Estos fallos ocurren antes de invocar la integración Lambda.",
      "activeNodes": [
        "throttle"
      ]
    },
    {
      "label": "4. Invocar integración backend",
      "note": "Las solicitudes autorizadas invocan Lambda o el endpoint HTTP y devuelven la respuesta.",
      "activeNodes": [
        "backend"
      ]
    }
  ]
}
```

## Gestionar errores del backend, encabezados CORS y validación de solicitudes

Un manejador de proxy de Lambda que devuelve códigos de estado y encabezados CORS correctos:

```python
import json

def handler(event, context):
    try:
        body = json.loads(event.get("body") or "{}")
        order_id = save_order(body)           # your business code
        status, payload = 201, {"orderId": order_id}
    except KeyError as e:
        status, payload = 400, {"error": f"missing field {e}"}
    return {
        "statusCode": status,
        "headers": {
            "Content-Type": "application/json",
            "Access-Control-Allow-Origin": "https://shop.example.com",
        },
        "body": json.dumps(payload),     # body must be a string
    }
```

Un objeto devuelto sin `statusCode`, o con `body` como diccionario en lugar de cadena, hace que API Gateway responda `502 Bad Gateway` ("respuesta de proxy de Lambda con formato incorrecto"). Es un síntoma clásico del examen.

Defina el modelo del cuerpo y active la validación (fragmento de extensión de OpenAPI, que aceptan SAM y CloudFormation):

```yaml
x-amazon-apigateway-request-validators:
  all:
    validateRequestBody: true
    validateRequestParameters: true
x-amazon-apigateway-request-validator: all
components:
  schemas:
    NewOrder:
      type: object
      required: [sku, quantity]
      properties:
        sku:      {type: string}
        quantity: {type: integer, minimum: 1}
```

Limite al socio que satura la API con un plan de uso mediante AWS CLI v2:

```bash
aws apigateway create-usage-plan --name partner-a \
  --throttle burstLimit=50,rateLimit=20 \
  --quota limit=100000,period=MONTH \
  --api-stages apiId=a1b2c3d4e5,stage=prod

aws apigateway create-api-key --name partner-a-key --enabled
aws apigateway create-usage-plan-key --usage-plan-id "$PLAN_ID" \
  --key-id "$KEY_ID" --key-type API_KEY
```

El método debe tener activada la opción "se requiere clave de API", y el cliente envía la clave en el encabezado `x-api-key`. Después de estos cambios: los cuerpos mal formados se detienen en la puerta de enlace con `400`, el socio recibe `429` cuando supera su plan, y el preflight del navegador tiene éxito.

Cuando el backend es solo una escritura en una tabla, una **integración con un servicio de AWS** puede eliminar la función Lambda: la solicitud de integración asigna el cuerpo JSON a una llamada `PutItem` de DynamoDB, y API Gateway asume un rol que permite `dynamodb:PutItem`. Menos piezas significan menor latencia y costo, al precio de plantillas VTL más difíciles de probar.

:::predict Si API Gateway responde 403 o 401 antes de invocar la función Lambda, ¿qué debe revisar primero?
Revise el autorizador de API Gateway, la política de recursos, la clave del plan de uso o los permisos IAM antes de depurar la función.
:::

:::warning Evitar exponer funciones Lambda sin comprobaciones explícitas de autorización
- **Devolver una forma de proxy incorrecta.** Un `statusCode` que falta o un `body` que no es cadena causa un `502`. Devuelva `json.dumps(payload)`.
- **CORS solo en `OPTIONS`.** El navegador sigue bloqueando la respuesta real si su función no envía `Access-Control-Allow-Origin`.
- **Usar claves de API como autenticación.** Cualquiera puede copiar una clave. Combínelas con IAM, Cognito o un autorizador de Lambda.
- **Validar solo dentro de Lambda.** Paga por cada llamada incorrecta. Valide en la puerta de enlace.
- **Ignorar el tiempo límite de la puerta de enlace.** La integración tiene un tiempo máximo. Los trabajos largos deben responder `202 Accepted` y terminar de forma asíncrona (cola, Step Functions).
- **Elegir una API REST cuando basta una API HTTP**, o al revés: no puede añadir planes de uso ni validación de solicitudes a una API HTTP.
:::

:::exam-lens Distinguir APIs REST frente a HTTP y el comportamiento de autorizadores
- Elija una API REST, HTTP o WebSocket según las funciones que necesite.
- Conoce el formato de respuesta del proxy de Lambda y el síntoma `502` de una respuesta mal formada.
- Use validación de solicitudes con modelos para rechazar entradas incorrectas en la puerta de enlace, y plantillas de asignación o respuestas de integración para transformar datos y sustituir códigos de estado.
- Aplique planes de uso, claves de API y limitación de tráfico para proteger un backend, y sepa que las claves no autentican.
- Corrija errores de CORS con los encabezados correctos tanto en el preflight como en la respuesta real.

Puntos clave:

- API Gateway protege los backends con autenticación, limitación de tráfico, validación y transformación.
- Las APIs REST tienen más funciones; las APIs HTTP son más baratas y simples.
- El proxy de Lambda pasa la solicitud sin procesar y espera `statusCode`, `headers` y un `body` de cadena.
- Los modelos y validadores devuelven `400` antes de que se ejecute el backend.
- Los planes de uso contabilizan y limitan a los clientes mediante claves de API, que no autentican.
- CORS necesita encabezados correctos en el preflight y en la respuesta real.
:::
