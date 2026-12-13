---
id: dva3-l-2.3
exam: dva-c03
lang: es
title: "Proteja los flujos de aplicación que usan servicios de IA de AWS"
summary: "Controle el acceso a modelos, proteja entradas y salidas, limite las acciones de agentes y evite exponer contenido sensible en logs."
---
## Escenario

Un equipo regional de siniestros añade un asistente que resume documentos y puede crear tickets. El rol de la aplicación puede invocar cualquier modelo, el tráfico sale por una ruta pública y los logs de depuración contienen texto de reclamaciones. Un documento malicioso también intenta instruir al asistente para crear un ticket no autorizado. La revisión debe establecer controles independientes para identidad, red, datos, acciones y observabilidad.

## Lo que necesita saber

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

## Cómo funciona en la práctica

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

## Errores comunes

- Dar al rol de ejecución acceso completo a todos los modelos. Limite acciones y recursos.
- Creer que un endpoint privado filtra prompts o concede permisos. Mantenga controles separados.
- Confiar en Guardrails como autorización o detector perfecto de inyección. Valide también en la aplicación.
- Dejar que el modelo decida si quien llama puede leer el registro. Compruebe el acceso antes de recuperar datos.
- Aceptar parámetros de herramientas generados por el modelo sin validarlos en la API.
- Activar logs con contenido completo sin revisar acceso, retención y destino.

## Enfoque del examen

- Limitar acceso de aplicaciones a servicios y modelos de IA.
- Elegir controles de privacidad y rutas privadas sin confundirlos con IAM.
- Filtrar entradas y salidas, incluidos PII, PHI, temas denegados e instrucciones manipuladoras.
- Autorizar cada herramienta, separar sesiones y pedir aprobación humana para acciones sensibles.
- Proteger el contenido sensible en logs y conocer las consecuencias de activar logs de invocación.

## Resumen

- Vincule cada sesión a la identidad autenticada y proteja el estado como dato sensible.
- Compruebe el modo de retención y las condiciones del modelo antes de enviar datos.
- El rol de ejecución solo necesita las acciones y modelos aprobados.
- PrivateLink limita la ruta de red; IAM y autorización de aplicación siguen siendo necesarios.
- Minimice datos y aplique filtros, pero no dependa de ellos como única defensa.
- Las herramientas requieren autorización del servidor, validación y, cuando corresponda, confirmación.
- Los logs de invocación pueden crear otra copia de datos confidenciales; controle destino y ciclo de vida.
