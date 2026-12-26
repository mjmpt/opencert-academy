---
id: gail-l-4.3b
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-4.3
- gail-4.2
lang: es
title: 'Gobernar la IA generativa día a día: filtros, revisión humana y verificaciones de lanzamiento'
summary: Cómo combinar filtros de seguridad, supervisión humana, gobernanza de Agent Identity y evaluación continua en una lista de verificación
  operativa repetible.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/safety-overview
  title: Safety in Gemini Enterprise Agent Platform
  checked: 2026-12-06
  expect:
  - Multi-layered approach
  - Continuous safety evaluation
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/capabilities/configure-safety-filters
  title: Safety and content filters
  checked: 2026-12-06
  expect:
  - Jailbreak classifier
  - Citation filter
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/govern/safety
  title: Safety (Responsible AI)
  checked: 2026-12-06
  expect:
  - Brand safety risks
  - Gemini as a Filter
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/govern/agent-identity-overview
  title: Agent Identity overview
  checked: 2026-12-06
  expect:
  - Identity and permission lifecycle
  - audit logs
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
Seis semanas después de lanzar un asistente interno de políticas de RR. HH. y un agente de atención al cliente, el equipo de operaciones empresariales detecta tres problemas recurrentes. Un cambio menor en el prompt hizo que el agente de soporte respaldara la oferta de un competidor, dos resúmenes legítimos de políticas de RR. HH. fueron bloqueados por reglas demasiado agresivas, y un equipo de proyecto copió la configuración de un agente a un nuevo despliegue sin limpiar los permisos antiguos. La dirección comprende que aprobar una revisión única de lanzamiento no basta. Piden al responsable de gobernanza que establezca políticas diarias para la moderación de contenido, la revisión humana, el uso compartido de agentes y una lista de verificación de despliegue repetible.
:::

## Lo que necesita saber

### Filtros de seguridad en capas y políticas de moderación de contenido

Las aplicaciones de IA en producción enfrentan cuatro categorías de riesgo distintas: **riesgos de contenido** (lenguaje soez, violencia, sexualización), **riesgos para la seguridad de la marca** (tono fuera de marca, respaldo a competidores, daño reputacional), **riesgos de alineación** (salidas irrelevantes o inexactas) y **riesgos de seguridad y privacidad** (fuga de datos sensibles, inyección de prompts, jailbreaks). Como ningún interruptor único detiene los cuatro, Agent Platform recomienda un enfoque en capas:

- **Modelo predeterminado y filtros no configurables.** Ofrecen protección base contra CSAM y la recitación de contenido protegido por derechos de autor en flujos de bajo riesgo, aunque los atacantes motivados aún pueden intentar jailbreaks.
- **Instrucciones del sistema combinadas con filtros de contenido configurables.** Las instrucciones del sistema orientan la voz de marca y prohíben temas vetados (como comparaciones con competidores o política), mientras que los filtros configurables bloquean Hate Speech, Harassment, Sexually Explicit y Dangerous Content con umbrales ajustables. Tenga en cuenta que los filtros configurables revisan las respuestas generadas y no los prompts de usuario, y que su valor predeterminado es `OFF` a partir de `gemini-3.5-flash`.
- **Sensitive Data Protection (API DLP) y Model Armor.** DLP elimina los valores sensibles detectados mediante redacción, enmascara parcialmente o tokeniza los datos tanto en las entradas como en las salidas, y aplica listas de bloqueo de palabras clave personalizadas. Sustituir un valor por un marcador es una transformación distinta. Model Armor examina tanto los prompts como las respuestas en busca de inyección de prompts, jailbreaks, malware y exposición de datos sensibles.
- **Gemini as a Filter.** Para la seguridad de marca matizada, la desalineación de agentes, la deriva de modelos o las entradas multimodales (texto, imágenes, video, audio), los equipos pueden hacer una segunda llamada a un modelo rápido y rentable, como Gemini Flash o Gemini Flash-Lite, para juzgar la seguridad según políticas personalizadas de la organización. Esto añade costo y latencia, por lo que conviene reservarlo para flujos de usuario de alta exposición.

### Revisión humana y evaluación continua de seguridad

Los filtros automáticos producen ocasionalmente falsos positivos (bloquean contenido seguro) o falsos negativos (no detectan un daño sutil). La gobernanza diaria exige ciclos de revisión humana y pruebas continuas en lugar de reglas estáticas:

- **Calibrar umbrales y escalar.** Revisar con los responsables de dominio muestras de falsos positivos y falsos negativos antes de endurecer o relajar los umbrales de los filtros, y derivar los casos de alto impacto o inciertos a revisores humanos.
- **Ejecutar evaluaciones continuas de seguridad.** Las tácticas de amenaza y las versiones de modelos evolucionan, por lo que los equipos programan evaluaciones periódicas de desarrollo, evaluaciones de aseguramiento, red teaming, evaluaciones externas y pruebas de benchmark. El servicio de evaluación de IA generativa (Gen AI evaluation service) de Agent Platform ayuda a medir la seguridad del contenido, la seguridad de la marca, la relevancia, el sesgo y la equidad, la veracidad y la robustez frente a ataques adversarios, y alimenta los hallazgos en actualizaciones iterativas.

### Compartir, gobernar y dar de baja agentes

A medida que los equipos crean y comparten agentes entre departamentos, la gobernanza debe abarcar identidades, acceso a herramientas y cambios en el ciclo de vida:

- **Catalogar e inspeccionar los agentes compartidos.** Agent Identity funciona junto con **Agent Registry** (que cataloga herramientas y destinos aprobados) y **Agent Gateway** (que aplica políticas de acceso e inspecciona el tráfico de red).
- **Separar la autoridad del agente y la del usuario.** Con Agent Identity y el administrador de autenticación de Agent Identity, los administradores controlan a qué aplicaciones de terceros puede acceder un agente mediante OAuth o claves de API, ven el acceso delegado del usuario final, revocan los permisos delegados cuando es necesario y rastrean tanto el SPIFFE ID del agente como el usuario que inició la acción en los registros de auditoría.
- **Imponer límites estrictos.** Combinar las políticas de permiso y denegación de IAM con las políticas de Principal Access Boundary (PAB) y VPC Service Controls para que los agentes solo puedan acceder a los recursos designados.
- **Gestionar el ciclo de vida de los permisos en actualizaciones y eliminaciones.** Eliminar un agente no quita automáticamente las vinculaciones de IAM que referencian a su principal; estas permanecen como concesiones inactivas que los administradores deben eliminar durante la baja. Del mismo modo, eliminar y volver a desplegar un agente (incluso con el mismo nombre visible y el mismo código) crea un nuevo ID de recurso y un nuevo principal SPIFFE, por lo que las vinculaciones de IAM existentes no se transfieren y deben volver a otorgarse con privilegio mínimo.

### Una lista práctica de verificación para el despliegue de IA responsable

Antes de promover cualquier prompt de IA generativa, actualización de modelo o agente a producción, los equipos de operaciones verifican seis puertas de preparación: evaluación de riesgos y verificación de uso aceptable, calidad de datos y configuración de DLP y privacidad, instrucciones del sistema combinadas con umbrales de filtros de seguridad probados, límites de Model Armor y Agent Identity, escalado con humano en el circuito para salidas de alto impacto, y evaluación continua programada posterior al lanzamiento.

| Capa de seguridad o gobernanza | Protege contra | Compromiso o limitación | Función operativa diaria |
|---|---|---|---|
| Filtros predeterminados no configurables | CSAM y recitación de derechos de autor | No aplica reglas de marca ni detiene los jailbreaks por sí solo | Base mínima en todas las llamadas a Gemini |
| Filtros configurables + instrucciones del sistema | Daños predefinidos y temas fuera de marca | Los filtros revisan solo las respuestas; pueden generar falsos positivos | Barrera principal para apps internas y externas |
| Sensitive Data Protection (API DLP) | Fugas de PII y palabras clave personalizadas prohibidas | Añade latencia; puede bloquear en exceso si las listas son amplias | Escaneo de entradas y salidas en flujos de datos sensibles |
| Model Armor | Inyección de prompts, jailbreaks, fugas, malware | Servicio de pago; añade latencia de inspección en la puerta de enlace | Política de puerta de enlace de ingreso y egreso empresarial |
| Gemini as a Filter | Riesgo de marca matizado, deriva, daño multimodal | Costo y latencia de una llamada adicional al modelo | Asistentes y agentes de alto riesgo orientados al usuario |

## Cómo funciona en la práctica

El responsable de gobernanza publica una lista de verificación estandarizada de despliegue y operaciones que cada unidad de negocio debe completar antes de desplegar o actualizar un agente en Gemini Enterprise Agent Platform.

```text
Lista de comprobación diaria de despliegue de IA responsable (suite de RR. HH. y soporte)

[Control 1: preparación de riesgo y datos]
- Clasificar riesgos del caso de uso (contenido, marca, alineación, seguridad/privacidad)
- Verificar que las fuentes de fundamentación estén actualizadas; habilitar análisis DLP si hay PII

[Control 2: alineación de moderación y barreras de protección]
- Establecer instrucciones del sistema para tono de marca y temas restringidos (sin avalar competidores)
- Configurar umbrales de filtros de contenido (probar consultas benignas de RR. HH. para limitar falsos positivos)
- Habilitar Model Armor en Agent Gateway para análisis de entrada y salida
- Agregar Gemini as a Filter (Flash-Lite) solo para flujos de soporte externos orientados a clientes

[Control 3: uso compartido del agente y ciclo de vida de identidad]
- Asignar Agent Identity dedicada (sin cuentas de servicio compartidas); aplicar política PAB
- Registrar herramientas aprobadas en Agent Registry; verificar que registros de auditoría capturen usuario + ID SPIFFE
- Regla de retiro: eliminar vinculaciones IAM inactivas al retirar o reemplazar un agente

[Control 4: revisión humana y operaciones continuas]
- Definir una ruta de escalación humana para decisiones de baja confianza o sensibles a políticas
- Programar ejercicios recurrentes de red team y ejecuciones del servicio de evaluación Gen AI después de cada actualización
```

:::predict Un filtro nuevo detiene respuestas inadecuadas, pero envía preguntas rutinarias sobre licencias a una cola de revisión que ahora tarda tres días. ¿Qué evidencia debe guiar el siguiente despliegue?
Muestree respuestas bloqueadas y publicadas, mida bloqueos falsos y riesgos omitidos, y compare el tiempo de revisión con el objetivo de servicio. Pruebe cualquier ajuste en un grupo limitado con un responsable de reversión antes de ampliar el acceso.
:::

:::warning Errores comunes
- **Los equipos suponen que los filtros configurables bloquean por defecto en los modelos más nuevos.** En `gemini-3.5-flash` y modelos posteriores, los filtros de contenido configurables tienen `OFF` como valor predeterminado, salvo que se configuren explícitamente.
- **Algunos equipos dejan vinculaciones de IAM obsoletas al dar de baja o volver a desplegar un agente.** Las vinculaciones antiguas persisten como concesiones inactivas, y los agentes redesplegados reciben nuevos IDs de recurso que requieren concesiones nuevas de privilegio mínimo.
- **Algunos equipos usan Gemini as a Filter en todas partes sin sopesar el costo y la latencia.** Hacer una segunda llamada al modelo en cada turno aumenta el gasto y el tiempo de respuesta; conviene aplicarla donde las verificaciones matizadas o multimodales justifiquen el costo adicional.
- **Algunos equipos confían solo en las instrucciones del sistema frente a atacantes motivados.** Los modelos aún pueden ser engañados por inyección de prompts o jailbreaks si no se combinan con capas independientes, como filtros configurables y Model Armor.
- **Algunos equipos omiten las evaluaciones posteriores al lanzamiento tras actualizar prompts o modelos.** La evaluación continua es esencial porque pequeñas ediciones de prompts pueden introducir deriva en la seguridad de marca o falsos positivos.
:::

:::exam-lens Enfoque del examen
- Relacionar las cuatro áreas de riesgo de seguridad (contenido, seguridad de marca, alineación, seguridad y privacidad) con las capas de Agent Platform: filtros predeterminados, instrucciones del sistema, filtros configurables, DLP, Model Armor y Gemini as a Filter.
- Conocer las compensaciones operativas de cada capa, incluidas la latencia, el costo, los falsos positivos frente a los falsos negativos y la cobertura de prompts frente a respuestas.
- Entender cómo Agent Identity, Agent Registry, Agent Gateway, los registros de auditoría y la limpieza del ciclo de vida de IAM gobiernan el uso compartido y la baja de agentes.
- Conocer el papel de la supervisión humana y de los tipos de evaluación continua (desarrollo, aseguramiento, red teaming, externa y pruebas de benchmark) en la gobernanza permanente.
:::

## Resumen

- La gobernanza diaria de la IA exige una defensa en capas que cubra los riesgos de contenido, seguridad de marca, alineación y seguridad y privacidad.
- Las instrucciones del sistema y los filtros de contenido configurables se combinan con Sensitive Data Protection, Model Armor y comprobaciones selectivas de Gemini as a Filter según el riesgo y el presupuesto de latencia.
- Los agentes compartidos se gobiernan con identidades SPIFFE dedicadas, Agent Registry, Agent Gateway, registros de auditoría y limpieza estricta de IAM durante la baja o el reemplazo.
- Los ciclos de revisión humana se combinan con red teaming programado y comprobaciones del servicio de evaluación de IA generativa para detectar pronto la deriva, el sesgo y los falsos positivos.
- Una lista de verificación de despliegue repetible garantiza que cada nuevo despliegue o actualización de prompt cumpla los estándares de seguridad e IA responsable.
