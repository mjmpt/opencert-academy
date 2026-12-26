---
id: sap-l-2.5
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.5
lang: es
title: 'Controles de seguridad y de AI responsable: guardrails, protección de datos y acceso a modelos'
summary: Las guardrails imponen política fuera del prompt. Los filtros de datos sensibles enmascaran identificadores en ambas direcciones. El
  aislamiento por inquilino debe sostenerse en recuperación, caché y registros. El registro de invocaciones es un almacén sensible que necesita
  diseño de retención. El acceso a modelos exige la misma disciplina de IAM que cualquier API privilegiada.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails.html
  title: Amazon Bedrock Guardrails (AWS)
  checked: 2026-12-10
  expect:
  - guardrails
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
  title: Amazon Bedrock overview (AWS)
  checked: 2026-12-10
  expect:
  - bedrock
- url: https://docs.aws.amazon.com/kms/latest/developerguide/overview.html
  title: AWS Key Management Service (AWS)
  checked: 2026-12-10
  expect:
  - aws key management service
  - aws kms
- url: https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html
  title: What is IAM Identity Center (AWS)
  checked: 2026-12-10
  expect:
  - iam identity center
- url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html
  title: AWS WAF (AWS)
  checked: 2026-12-10
  expect:
  - aws waf
  - firewall manager
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Escenario
Un banco prueba un asistente de chat con clientes construido sobre un modelo fundacional. Cumplimiento teme que el modelo revele datos de un cliente a otro, produzca consejos dañinos o de inversión que no debería dar, o filtre prompts a registros. La prueba también envía texto de usuarias a un proveedor externo de modelos. Usted necesita controles en torno a la llamada al modelo que protejan datos, restrinjan la salida y dejen un rastro de auditoría.
:::

## Lo que necesita saber

### Guardrails como política de salida y de entrada

Amazon Bedrock Guardrails aplica políticas configurables a interacciones con modelos, incluidos temas denegados, filtros de contenido para categorías dañinas, filtros de palabras, filtros de información sensible que detectan y redactan datos personales, y comprobaciones de fundamentación contextual que verifican respuestas frente a una fuente. Una guardrail se adjunta a una configuración de invocación del modelo, así la política viaja con la aplicación en lugar de depender solo de la redacción del prompt. Las instrucciones del prompt siguen siendo necesarias para el comportamiento de la tarea, pero la lógica de imposición pertenece a guardrails y código de aplicación, porque un prompt de usuaria siempre puede intentar convencer a un modelo de abandonar sus instrucciones.

Los filtros de información sensible merecen énfasis en el escenario bancario. Los identificadores personales en la entrada de usuarias pueden detectarse y enmascararse antes de que el modelo los procese, y los identificadores en la salida pueden redactarse antes de que la persona usuaria vea la respuesta. Los temas denegados detienen categorías de consejo regulado que la prueba no está aprobada para dar, enrutando esas conversaciones a una ruta de asesoría humana en su lugar. Los filtros de contenido por toxicidad y sesgo reducen la probabilidad de salida dañina. Ningún control vuelve incapaz de errar a un modelo, así que el diseño también necesita requisitos de cita, comportamiento de rechazo para temas fuera de alcance y escalado humano, con métricas de intervenciones de guardrail revisadas por cumplimiento.

El ajuste de guardrails es una práctica operativa en lugar de un ajuste de lanzamiento. Los temas denegados demasiado amplios empujan a clientes legítimas a colas humanas y entrenan a usuarias a reformular en torno a controles, mientras filtros demasiado laxos dejan pasar los casos dañinos que los conjuntos de evaluación fueron construidos para capturar. Las métricas de intervención por política, revisadas con responsables de cumplimiento, impulsan cambios de umbral que a su vez se versionan y evalúan como cambios de prompt. Los filtros de información sensible necesitan el mismo cuidado, porque un enmascaramiento que rompe referencias legítimas de pedidos destruye la utilidad mientras un enmascaramiento que pierde identificadores falla la revisión de privacidad, y la revisión por muestreo de decisiones del filtro resuelve qué error domina. Las comprobaciones de fundamentación contextual se comportan de forma similar, ya que un evaluador calibrado tan estrictamente que rechaza respuestas correctas crea un canal de soporte en la sombra fuera del sistema registrado. El patrón maduro registra por tanto la versión de la guardrail junto a la versión del modelo en cada invocación, revisa semanalmente tasas de intervención y rechazo, y trata los cambios de ajuste como lanzamientos gobernados con el conjunto de evaluación adversarial reejecutado antes de promover.

### Protección de datos en torno a llamadas al modelo

Los datos del prompt son datos de negocio. La aplicación debe minimizar lo que envía: recuperar solo los pasajes y campos que la tarea necesita, tokenizar o enmascarar identificadores que el modelo no necesita, y evitar colocar datos de un inquilino en el contexto de otro mediante cachés compartidas o filtros de recuperación. Las invocaciones a Bedrock corren bajo políticas de IAM limitadas a los recursos de modelo y guardrail, con VPC endpoints donde se requiere conectividad privada, y cifrado KMS para artefactos de conversación almacenados. La configuración de registro para invocaciones al modelo debe ser una decisión deliberada, porque prompts y respuestas en registros se vuelven un almacén sensible con su propio diseño de retención y acceso.

El tratamiento de datos del proveedor forma parte del registro de arquitectura. El diseño indica qué proveedor aloja el modelo elegido, dónde se procesan los datos, el comportamiento de retención del proveedor, y si los datos del cliente entrenan modelos del proveedor. Para cargas con reglas estrictas de residencia o confidencialidad, la elección del modelo puede limitarse a proveedores y Regions que cumplan la política, y los perfiles de inferencia deben respetar esos límites. Los perfiles de inferencia entre Regions mueven solicitudes entre Regions dentro de una geografía, lo que interactúa con declaraciones de residencia y debe elegirse deliberadamente. Estas son decisiones de arquitectura que una persona auditora puede probar, a diferencia de una afirmación genérica de que los datos están cifrados.

### Control de acceso, prevención de abuso y auditoría

El acceso a modelos es una capacidad privilegiada. Las políticas de IAM limitan qué roles pueden invocar qué modelos, guardrails y bases de conocimiento, y CloudTrail registra las API de invocación para auditoría. API Gateway o una capa de aplicación ante el modelo autentica personas usuarias, aplica limitación y cuotas por inquilino, y bloquea patrones de abuso, con reglas WAF para tráfico común de ataques web. El abuso de coste es una preocupación de seguridad para endpoints generativos, porque un cliente comprometido puede quemar presupuesto de tokens rápidamente, así que las alarmas de uso por inquilino y la limitación automática pertenecen al diseño.

La auditabilidad cierra el bucle. Los registros llevan identidad de usuaria, identificador del modelo, identificador y versión de guardrail, identificadores de documentos recuperados, latencia y uso de tokens, con retención de prompt y respuesta fijada por política. Los conjuntos de evaluación incluyen prompts adversariales para cada tema denegado y pruebas de fuga de datos sensibles entre inquilinos. La respuesta a incidentes ante una salida mala del modelo necesita una ruta de reversión de prompt y configuración, más un interruptor de parada que desactive el asistente o fuerce modo solo humano sin un despliegue de código. El examen espera que las respuestas de seguridad de AI generativa superpongan IAM, guardrails, privacidad de red, registro y controles de abuso en torno al modelo, no que dependan del secreto del prompt.

## Cómo funciona en la práctica

Coloque el asistente tras API Gateway con límites por inquilino, invoque Bedrock con una guardrail, y guarde registros redactados. El bloque de comandos aplica una forma de listado de guardrails de Bedrock e invoca un modelo con su identificador registrado.

```bash
aws bedrock list-guardrails --region us-east-1
aws bedrock-runtime invoke-model --cli-binary-format raw-in-base64-out --model-id amazon.nova-lite-v1:0 --body file://request.json --region us-east-1
```

Paso 1: construya la guardrail con temas denegados para consejo regulado, filtros de información sensible para identificadores personales, filtros de contenido ajustados para el canal de clientes, y una política de fundamentación contextual ligada a la base de conocimiento de consejos.

Paso 2: limite IAM para que solo el rol del servicio asistente pueda invocar el modelo elegido con esa guardrail. Añada acceso por VPC endpoint y almacenamiento de registros respaldado por KMS, y fije la retención del registro de invocaciones por decisión de cumplimiento en lugar del valor por defecto.

Paso 3: anteponga el servicio con autenticación de API Gateway, limitadores por inquilino y reglas administradas de WAF. Alarme ante velocidad de gasto de tokens y picos de intervención de guardrail, y registre versiones de modelo y guardrail en cada conversación.

Paso 4: pruebe casos adversariales antes del lanzamiento: intentos de recuperación entre inquilinos, solicitudes de consejo denegado, datos personales en prompts, e inyección de prompt dentro de documentos recuperados. Mantenga un interruptor de parada de configuración que fuerce respuestas solo humanas.

### Comparación

| Riesgo | Capa de control | Evidencia |
| --- | --- | --- |
| Los datos personales llegan al modelo o a la usuaria | Filtros de información sensible y enmascaramiento | Métricas de intervención de guardrail y registros redactados |
| Consejo regulado dado sin aprobación | Temas denegados más ruta de rechazo | Resultados del conjunto de pruebas de temas denegados |
| Datos de un inquilino en otro contexto | Recuperación filtrada por inquilino y aislamiento de caché | Auditoría de recuperación con identificadores de inquilino |
| Inyección de prompt en documentos | Jerarquía de instrucciones y validación de herramientas en código | Resultados del conjunto de evaluación adversarial |
| Abuso de coste por el endpoint | Limitadores por inquilino y alarmas de gasto | Registros de uso por inquilino y versión del modelo |

:::predict La protección del asistente oculta los identificadores de clientes en la salida del modelo, pero un registro de la aplicación guarda la instrucción original en un bucket al que pueden acceder muchas personas. ¿Qué brecha de control debe corregirse?
Trata el registro de instrucciones como un almacén independiente de datos sensibles. Siempre que sea posible, minimiza u oculta los identificadores antes de invocar el modelo. Después, restringe el acceso a los registros a los roles operativos que lo necesiten, cifra el almacén y establece la conservación durante el periodo aprobado. Confirma si el registro de invocaciones es necesario para este caso y evita conservar el contenido completo de las instrucciones cuando los metadatos o los registros redactados satisfagan las necesidades de auditoría. El filtro de salida protege lo que ve el cliente, pero no protege retroactivamente las copias que escribe la aplicación. Valida el aislamiento entre clientes durante la recuperación y el registro, y conserva las versiones del modelo y de la protección en el registro de auditoría sin exponer texto innecesario de los clientes.
:::

:::warning Errores comunes
- Confiar en un prompt del sistema como único control contra salida dañina o regulada.
- Registrar prompts y respuestas completos en un bucket general con acceso amplio de lectura.
- Compartir contexto recuperado o cachés entre inquilinos sin filtrado.
- Conceder derechos de invocación de modelos ampliamente a roles de desarrollo en producción.
- Lanzar sin interruptor de parada, versión de reversión ni conjunto de pruebas adversarial.
:::

:::exam-lens Enfoque del examen
- Imponga política de contenido, temas, datos sensibles y fundamentación con Bedrock Guardrails.
- Limite el acceso a modelos por IAM a modelos, guardrails y roles de servicio concretos.
- Minimice y enmascare datos enviados a modelos y gobierne deliberadamente la retención de registros.
- Limite por inquilino y alarme ante gasto e intervenciones de guardrail.
- Pruebe casos adversariales y entre inquilinos y mantenga un interruptor de parada con reversión.
:::

## Resumen

- Las guardrails imponen política fuera del prompt.
- Los filtros de datos sensibles enmascaran identificadores en ambas direcciones.
- El aislamiento por inquilino debe sostenerse en recuperación, caché y registros.
- El registro de invocaciones es un almacén sensible que necesita diseño de retención.
- El acceso a modelos exige la misma disciplina de IAM que cualquier API privilegiada.
