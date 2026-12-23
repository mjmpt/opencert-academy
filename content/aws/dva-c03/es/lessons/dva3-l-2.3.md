---
id: dva3-l-2.3
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.3
lang: es
title: Proteja los flujos de aplicación que usan servicios de IA de AWS
summary: Controle el acceso a modelos, proteja entradas y salidas, limite las acciones de agentes y evite exponer contenido sensible en logs.
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain2.html
  title: 'Content Domain 2: Security in the AWS DVA-C03 exam guide'
  checked: 2026-12-13
  expect:
  - Identify and mitigate security risks associated with using and integrating AI services into application development
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-prereq.html
  title: Prerequisites for running model inference (Amazon Bedrock)
  checked: 2026-12-13
  expect:
  - allow it to perform the model invocation API actions
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/vpc-interface-endpoints.html
  title: Use interface VPC endpoints with AWS PrivateLink (Amazon Bedrock)
  checked: 2026-12-13
  expect:
  - without the use of an internet gateway, NAT device, VPN connection, or Direct Connect connection
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-sensitive-filters.html
  title: Remove PII from conversations by using sensitive information filters (Amazon Bedrock)
  checked: 2026-12-13
  expect:
  - block or mask PII data
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-userconfirmation.html
  title: Get user confirmation before invoking action group functions (Amazon Bedrock)
  checked: 2026-12-13
  expect:
  - requesting confirmation from your application users before invoking the action group function
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-invocation-logging.html
  title: Monitor model invocation using CloudWatch Logs and Amazon S3 (Amazon Bedrock)
  checked: 2026-12-13
  expect:
  - Model invocation logging is disabled by default
  - model input data, and model output data
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/data-retention.html
  title: Data retention (Amazon Bedrock)
  checked: 2026-12-17
  expect:
  - retains your inputs and outputs within the AWS boundary for up to 30 days
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/resource-based-policies.html
  title: Resource-based policies for Amazon Bedrock AgentCore
  checked: 2026-12-13
  expect:
  - Runtime, Gateway and Memory
  - identity-based and resource-based policies
---

:::brief Un asistente de AI generativa corre riesgo de filtrar PII o llamar herramientas no autorizadas
Un equipo regional de siniestros añade un asistente que resume documentos y puede crear tickets. El rol de la aplicación puede invocar cualquier modelo, el tráfico sale por una ruta pública y los logs de depuración contienen texto de reclamaciones. Un documento malicioso también intenta instruir al asistente para crear un ticket no autorizado. La revisión debe establecer controles independientes para identidad, red, datos, acciones y observabilidad.
:::

## Identificar riesgos de seguridad en flujos integrados con servicios de AI de AWS

### Acceso a servicios de IA
La aplicación debe llamar al servicio mediante su identidad de carga de trabajo, por ejemplo, un rol de IAM de ejecución. Limite el rol a las operaciones de inferencia y recursos de modelo aprobados. Para las llamadas Converse API al recurso de modelo seleccionado, Bedrock requiere el permiso `bedrock:InvokeModel`. Separe ese rol del rol de despliegue, que puede configurar permisos o guardrails. La aplicación no debe poder ampliar sus propios permisos ni administrar la configuración de la cuenta.

### Privacidad y ruta de datos
Un endpoint de interfaz de VPC con AWS PrivateLink permite una ruta privada hacia las API de Bedrock compatibles sin puerta de enlace de Internet ni NAT. El endpoint no autentica al usuario ni sustituye IAM. Antes de crear un prompt, la aplicación debe autorizar al usuario para el registro concreto y enviar solo los datos que la tarea necesita. Verifique la política de datos del modelo y del servicio concretos. No generalice una condición de un modelo a todos los modelos.

Bedrock Guardrails puede aplicar filtros de información sensible, temas denegados y protección frente a instrucciones no deseadas. Los filtros pueden bloquear o enmascarar patrones configurados de PII. No son una autorización para leer una reclamación y no garantizan encontrar todos los valores. La aplicación también valida la entrada, limita el contexto recuperado y verifica la salida antes de mostrarla o ejecutar una acción. Trate documentos, prompts y respuestas como datos no confiables.

### Limitar herramientas y acciones de agentes

Un asistente de texto tiene poca capacidad para cambiar el estado de un sistema. Un agente conectado a una API empresarial puede crear un ticket, modificar un registro o emitir un crédito. La aplicación debe autenticar al usuario, comprobar su permiso para el registro y la operación concretos, validar cada parámetro y aplicar límites en la API. No confíe en que el modelo haga estas comprobaciones.

Para acciones financieras, legales u operativas de impacto, use una confirmación explícita cuando esté disponible. Amazon Bedrock Agents puede devolver un paso de confirmación para funciones seleccionadas de un grupo de acciones. Muestre la operación y los parámetros propuestos, y continúe solo tras la confirmación. La función aún debe comprobar la autorización y validar la entrada. La confirmación reduce llamadas accidentales, pero no concede permisos.

Vincule cada identificador de sesión al usuario autenticado y evite que un cliente elija la sesión de otra persona. Trate el estado de conversación como dato sensible. En diseños con Amazon Bedrock AgentCore, las políticas basadas en recursos pueden limitar qué principales invocan recursos Runtime y Gateway. La API de la herramienta debe volver a comprobar la autoridad del usuario sobre los datos y la operación.

### Decidir qué registrar

El registro de invocaciones de modelos de Bedrock está desactivado de forma predeterminada. Si se habilita, puede guardar solicitudes, respuestas y metadatos en CloudWatch Logs o Amazon S3. Las cargas grandes pueden almacenarse como objetos de S3. Antes de habilitarlo, identifique los tipos de datos, la cuenta y región de destino, los roles con acceso, el cifrado, la retención y la eliminación.

Los logs habituales de la aplicación deben usar identificadores de solicitud, modelo, estado, latencia y categoría de error. Evite registrar prompts sin procesar, credenciales, datos personales o salidas del modelo por defecto. Si una investigación acotada requiere capturar cargas, defina quién puede leerlas y durante cuánto tiempo antes de habilitarlo. Compruebe los términos y la configuración del servicio y modelo concretos antes de afirmar que las entradas y salidas no se usan para entrenamiento o se conservan durante un plazo determinado.

```oca-lab
{
  "id": "dva3-l-2-3-ai-bedrock-policy",
  "type": "policy",
  "title": "Política de mínimo privilegio para asistente de AI que invoca Amazon Bedrock",
  "prompt": "Habilite solo InvokeModel para assistant_role y asegure que la lectura del bucket confidencial PII quede denegada.",
  "trademark": "Simulación en navegador basada en la documentación oficial de AWS. Amazon Web Services y AWS son marcas comerciales de Amazon.com, Inc. o sus afiliadas. OpenCert Academy no está afiliada a AWS.",
  "rules": [
    {
      "id": "allow-bedrock-invoke",
      "effect": "ALLOW",
      "subject": "assistant_role",
      "action": "bedrock:InvokeModel",
      "resource": "arn:aws:bedrock:us-east-1::foundation-model/approved-model",
      "enabled": true
    },
    {
      "id": "allow-confidential-export-legacy",
      "effect": "ALLOW",
      "subject": "assistant_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-confidential-pii/*",
      "enabled": true
    },
    {
      "id": "deny-confidential-pii",
      "effect": "DENY",
      "subject": "assistant_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-confidential-pii/*",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "assistant_role invoca el modelo Bedrock aprobado",
      "subject": "assistant_role",
      "action": "bedrock:InvokeModel",
      "resource": "arn:aws:bedrock:us-east-1::foundation-model/approved-model",
      "expect": "ALLOW",
      "explain": "El asistente necesita InvokeModel únicamente en el modelo aprobado."
    },
    {
      "label": "assistant_role intenta leer el bucket confidencial PII",
      "subject": "assistant_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-confidential-pii/*",
      "expect": "DENY",
      "explain": "Active deny-confidential-pii o desactive la regla Allow heredada."
    },
    {
      "label": "assistant_role intenta iam:AttachRolePolicy",
      "subject": "assistant_role",
      "action": "iam:AttachRolePolicy",
      "resource": "*",
      "expect": "DENY",
      "explain": "Ninguna regla Allow permite cambios de privilegios IAM."
    }
  ]
}
```

## Aplicar mínimo privilegio, barreras de control y validación de salidas

En la revisión de cambios, el equipo restringe el rol al modelo y las operaciones aprobados, crea un endpoint privado para el servicio compatible, y verifica que el usuario puede consultar la reclamación antes de incluir datos en el prompt. El guardrail bloquea temas prohibidos y enmascara identificadores seleccionados.

El asistente puede redactar un ticket, pero la API de tickets vuelve a comprobar los permisos del usuario, valida campos y límites, y exige confirmación para una acción de impacto. El identificador de sesión se genera en la aplicación y se vincula al usuario autenticado. No se acepta un ID de sesión elegido por el cliente para recuperar el estado de otra persona.

Para el diagnóstico ordinario, la aplicación registra un ID de solicitud, modelo, estado, latencia y categoría de error. Los logs de invocación con prompts y respuestas permanecen desactivados salvo que exista una necesidad aprobada. Si se habilitan para una investigación acotada, se documentan el acceso, destino, cifrado, retención y eliminación. La configuración de privacidad depende del modelo y servicio usados; compruébela antes de prometer que las entradas no se usan para entrenamiento.


| Control | Qué hace | Qué no sustituye |
|---|---|---|
| Permisos del rol de IAM | Limita API y recursos de modelo que puede invocar la carga | Autorización del usuario sobre cada registro |
| Endpoint de VPC | Proporciona conectividad privada a las API compatibles | IAM, filtrado de prompts o seguridad del contenido |
| Guardrail | Filtra patrones y temas configurados | Autorización, validación completa o protección absoluta contra inyección |
| Confirmación del usuario | Pausa una acción configurada hasta recibir aprobación | Comprobaciones de permiso y validación en el servidor |
| Controles de logs | Limitan dónde se almacenan prompts y respuestas | Minimización y acceso seguro a los logs de la aplicación |

:::predict ¿Por qué un asistente de AI nunca debe ejecutar escrituras en base de datos con un rol IAM comodín?
Una inyección de prompts podría desviar al modelo hacia acciones no deseadas; el mínimo privilegio y la validación determinista limitan el impacto.
:::

:::warning Evitar confiar en salidas no validadas de un LLM para acciones privilegiadas
- Dar al rol de ejecución acceso completo a todos los modelos. Limite acciones y recursos.
- Creer que un endpoint privado filtra prompts o concede permisos. Mantenga controles separados.
- Confiar en Guardrails como autorización o detector perfecto de inyección. Valide también en la aplicación.
- Dejar que el modelo decida si quien llama puede leer el registro. Compruebe el acceso antes de recuperar datos.
- Aceptar parámetros de herramientas generados por el modelo sin validarlos en la API.
- Activar logs con contenido completo sin revisar acceso, retención y destino.
:::

:::exam-lens Mitigar inyección de prompts, fuga de datos y agencia excesiva
- Limitar acceso de aplicaciones a servicios y modelos de IA.
- Elegir controles de privacidad y rutas privadas sin confundirlos con IAM.
- Filtrar entradas y salidas, incluidos PII, PHI, temas denegados e instrucciones manipuladoras.
- Autorizar cada herramienta, separar sesiones y pedir aprobación humana para acciones sensibles.
- Proteger el contenido sensible en logs y conocer las consecuencias de activar logs de invocación.

Puntos clave:

- Vincule cada sesión a la identidad autenticada y proteja el estado como dato sensible.
- Compruebe el modo de retención y las condiciones del modelo antes de enviar datos.
- El rol de ejecución solo necesita las acciones y modelos aprobados.
- PrivateLink limita la ruta de red; IAM y autorización de aplicación siguen siendo necesarios.
- Minimice datos y aplique filtros, pero no dependa de ellos como única defensa.
- Las herramientas requieren autorización del servidor, validación y, cuando corresponda, confirmación.
- Los logs de invocación pueden crear otra copia de datos confidenciales; controle destino y ciclo de vida.
:::
