---
id: gail-l-4.2
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-4.2
lang: es
title: Proteger cargas de trabajo de IA con SAIF, IAM, Security Command Center, Model Armor y Agent Identity
summary: Cómo el Secure AI Framework de Google y las herramientas de Google Cloud protegen modelos, datos y agentes autónomos a lo largo del ciclo
  de vida del aprendizaje automático.
origin: ai-draft
sources:
- url: https://safety.google/safety/saif/
  title: Google's Secure AI Framework (SAIF)
  checked: 2026-12-06
  expect:
  - Secure AI Framework
  - Six core elements of SAIF
- url: https://docs.cloud.google.com/iam/docs/overview
  title: IAM overview
  checked: 2026-12-06
  expect:
  - fine-grained authorization
  - Principal Access Boundary
- url: https://docs.cloud.google.com/security-command-center/docs/security-command-center-overview
  title: Security Command Center overview
  checked: 2026-12-06
  expect:
  - Vulnerability detection
  - Threat detection and mitigation
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/govern/configure-model-armor
  title: Configure Model Armor on a gateway
  checked: 2026-12-06
  expect:
  - Agent Gateway
  - prompt injection
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/govern/agent-identity-overview
  title: Agent Identity overview
  checked: 2026-12-06
  expect:
  - SPIFFE standard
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
Una empresa de servicios financieros prepara el lanzamiento de un agente interno de compras construido sobre Gemini Enterprise Agent Platform. Durante una revisión de seguridad previa al lanzamiento, el equipo del CISO rechaza el diseño tras encontrar tres exposiciones: el agente comparte una cuenta de servicio de larga duración entre varias cargas de trabajo, envía directamente al modelo los prompts de usuario sin revisar y las respuestas de herramientas externas sin filtrar, y carece de monitoreo centralizado de amenazas. La dirección pide al arquitecto de IA reconstruir la postura de seguridad a lo largo de todo el ciclo de vida del ML usando el Secure AI Framework de Google y los controles nativos de Google Cloud.
:::

## Lo que necesita saber

### Seguridad a lo largo del ciclo de vida del ML y el Secure AI Framework de Google (SAIF)

Los sistemas de IA introducen riesgos en cada etapa del ciclo de vida del ML, desde la ingesta de datos de entrenamiento y el ajuste de modelos hasta los prompts en tiempo de ejecución, las llamadas a herramientas y la monitorización posterior al despliegue. Google presentó el Secure AI Framework (SAIF) como marco conceptual para ayudar a las organizaciones a crear y desplegar sistemas de IA seguros por defecto. SAIF se alinea directamente con las dimensiones de seguridad y privacidad de la IA responsable.

SAIF organiza la defensa de la IA en torno a seis elementos centrales (que no necesitan aplicarse en estricto orden cronológico):

1. **Extender fundamentos de seguridad sólidos al ecosistema de IA.** Aplicar protecciones probadas de acceso, infraestructura y cadena de suministro a los componentes de IA.
2. **Extender la detección y la respuesta.** Incorporar los modelos y agentes de IA al universo de monitoreo de amenazas de la organización.
3. **Automatizar las defensas.** Seguir el ritmo de amenazas que evolucionan rápido mediante revisión automatizada y aplicación de políticas.
4. **Armonizar los controles a nivel de plataforma.** Aplicar una seguridad coherente entre equipos y plataformas en la nube, en lugar de correcciones puntuales dentro de cada aplicación.
5. **Adaptar los controles.** Usar ciclos de retroalimentación más rápidos para actualizar las mitigaciones a medida que cambian los modelos y las amenazas.
6. **Contextualizar los riesgos del sistema de IA en los procesos de negocio que lo rodean.** Evaluar el riesgo según el flujo de trabajo de negocio real y la sensibilidad de los datos.

Los profesionales implementan SAIF en cuatro pasos: comprender el uso de negocio y los datos de entrenamiento, reunir un equipo multifuncional (seguridad, privacidad, riesgo y cumplimiento), alinear los conocimientos de todos sobre el ciclo de vida y las limitaciones de los modelos de IA, y aplicar los seis elementos centrales. Los equipos también pueden usar el centro de recursos SAIF.Google y su Risk Self-Assessment Report (informe de autoevaluación de riesgos).

### Control de acceso con IAM y Agent Identity criptográfica

El acceso de mínimo privilegio comienza con Identity and Access Management (IAM), que gestiona la autorización detallada en Google Cloud vinculando principales (usuarios humanos o cargas de trabajo) a roles sobre recursos. Las políticas de permiso asociadas a organizaciones, carpetas y proyectos se heredan hacia abajo en la jerarquía de recursos. Más allá de las políticas de permiso, IAM admite políticas de denegación (Deny), políticas de Principal Access Boundary (PAB) para limitar estrictamente a qué recursos puede llegar un principal, condiciones de IAM para reglas basadas en atributos y Privileged Access Manager (PAM) para acceso privilegiado temporal y auditable. Los roles básicos deben evitarse en producción a favor de roles predefinidos o personalizados.

Los agentes autónomos requieren un aislamiento más fuerte que las cuentas de servicio tradicionales. Las cuentas de servicio compartidas pueden ser suplantadas y permiten claves de larga duración. **Agent Identity** (compatible con Agent Runtime, Gemini Enterprise, Cloud Run y Google Kubernetes Engine) otorga a cada agente una identidad única y certificada criptográficamente, basada en el estándar SPIFFE y en un certificado X.509 aprovisionado automáticamente y válido durante 24 horas.

- **Credenciales no reproducibles.** Los agentes usan TLS mutuo (mTLS) con las APIs de Google Cloud y Demonstrating Proof of Possession (DPoP) a través de Agent Gateway bajo una política predeterminada de Context-Aware Access, lo que evita el robo y la reproducción de tokens.
- **Delegación de tres identidades.** Agent Identity separa la identidad del usuario que inicia la acción, la propia identidad SPIFFE del agente y una identidad delegada (mediante OAuth de tres patas (3-legged) con alcance limitado, gestionado por el administrador de autenticación de Agent Identity). Los registros de auditoría (audit logs) registran tanto al agente como al usuario que delega.
- **Disciplina del ciclo de vida.** Eliminar un agente no limpia automáticamente sus vinculaciones de IAM, y reemplazar un agente crea un nuevo ID de recurso y un nuevo principal, por lo que los equipos deben eliminar las vinculaciones obsoletas y volver a otorgar los roles al reemplazarlo.

### Filtrado en tiempo de ejecución con Model Armor y Agent Gateway

En lugar de programar comprobaciones de seguridad personalizadas dentro de cada agente, los equipos configuran **Model Armor** en **Agent Gateway** para aplicar barreras de protección uniformes a todo el tráfico gobernado:

- **Protección de cliente a agente (ingreso).** Intercepta los prompts de usuario entrantes y las respuestas salientes del agente (en flujos ADK compatibles con `reasoningEngines.streamQuery`), emitiendo veredictos `ALLOW` o `BLOCK` para detener la inyección de prompts, los intentos de jailbreak y el contenido dañino antes de que lleguen al modelo o al usuario.
- **Protección de agente a cualquier destino (egreso).** Filtra las comunicaciones entre el agente y los LLM externos, los agentes de terceros (cargas A2A v1) y los servidores de Model Context Protocol (MCP) (`tools/call`, `prompts/get` y errores de ejecución de herramientas MCP), evitando que los datos sensibles salgan o que errores maliciosos de herramientas inyecten prompts.
- **Eliminación de datos sensibles.** Al combinar plantillas de Model Armor con una plantilla de desidentificación de Sensitive Data Protection bajo `INSPECT_AND_BLOCK`, la transformación de redacción elimina el valor detectado, como un número de teléfono o una identificación nacional. Sustituirlo por un marcador, enmascararlo o tokenizarlo son transformaciones distintas. Las cargas que infringen varios detectores se bloquean.

### Postura continua y monitoreo de amenazas con Security Command Center

**Security Command Center** es la solución centralizada de gestión de riesgos en la nube en los niveles de servicio Standard, Premium y Enterprise (nota: Google Cloud documenta que el nivel Enterprise se cerrará el 21 de mayo de 2027, lo que trasladará automáticamente a las organizaciones al nivel Premium). Cumple cinco funciones principales: detección de vulnerabilidades (configuraciones erróneas, credenciales filtradas, referencias de cumplimiento como NIST, HIPAA, PCI-DSS y CIS), detección y mitigación de amenazas, postura y políticas para detectar la deriva de postura y las cuentas con permisos excesivos, marcos de cumplimiento y seguridad de datos, y exportación de hallazgos a BigQuery y Pub/Sub. Las activaciones a nivel de organización se integran con Google Cloud Armor, Sensitive Data Protection y **Agent Anomaly Detection** (en Preview), una capa de supervisión y auditoría específica para los agentes de IA desplegados en Agent Runtime.

| Control o marco | Enfoque del ciclo de vida | Protección clave | Responsable principal |
|---|---|---|---|
| Secure AI Framework (SAIF) | Desde el diseño hasta las operaciones | Seis elementos centrales y autoevaluación de riesgos | CISO y responsable de gobernanza de IA |
| IAM | Aprovisionamiento y acceso en tiempo de ejecución | Vinculaciones de roles, Deny, PAB, condiciones, PAM | Administrador de plataforma en la nube e IAM |
| Agent Identity | Entorno de ejecución del agente y llamadas a herramientas | SPIFFE ID por agente, X.509 de 24 horas, mTLS/DPoP | Seguridad de plataforma y desarrolladores de agentes |
| Model Armor en Agent Gateway | Tráfico de ingreso y egreso | Inyección de prompts, jailbreak, eliminación de valores PII detectados | Ingeniero de seguridad de IA |
| Security Command Center | Monitoreo continuo de la nube | Deriva de postura, amenazas, Agent Anomaly Detection | Equipo de SecOps y de seguridad en la nube |

## Cómo funciona en la práctica

El equipo de compras documenta su arquitectura de seguridad reconstruida en cada salto de una solicitud de compra de un empleado.

```text
Flujo de seguridad del agente de compras

[Empleado] -> (identidad de usuario OAuth/OIDC)
   |
   v  Cliente a agente (ingreso mediante Agent Gateway)
[Plantilla Model Armor: ingress-strict]
   -> Comprueba inyección de prompt, jailbreaks y redacción de Sensitive Data Protection
   -> Veredicto: ALLOW -> reenvía a Agent Runtime
   |
   v  Ejecución de Runtime (identidad de agente: spiffe://.../reasoningEngines/procure-v2)
[IAM + límite de acceso de principales]
   -> Agente limitado solo al bucket aprobado de Cloud Storage y a la API de compras
   -> OAuth de 3 partes mediante el administrador de autenticación Agent Identity para la aprobación de ERP delegada por el usuario
   -> El registro de auditoría captura AMBAS identidades: usuario e ID SPIFFE del agente
   |
   v  Agente a cualquier destino (egreso mediante Agent Gateway)
[Plantilla Model Armor: egress-mcp-guard]
   -> Inspecciona solicitudes MCP tools/call y errores de ejecución de herramientas para detectar inyección/fugas
   |
   v  Supervisión continua
[Security Command Center]
   -> Observa desviación de postura, vinculaciones con permisos excesivos y Agent Anomaly Detection
```

:::predict Un asistente de compras solo necesita leer precios aprobados. Su identidad de servicio también puede modificar datos de proveedores. ¿Bastaría una instrucción de evitar las ediciones para satisfacer la revisión de acceso?
Elimine los permisos de escritura innecesarios de la identidad. Pruebe en un entorno controlado que las lecturas de precios funcionen y que los cambios se denieguen. Registre los resultados frente al rol aprobado.
:::

:::warning Errores comunes
- **Algunos equipos comparten una cuenta de servicio entre varios agentes de IA.** Las cuentas compartidas favorecen los permisos excesivos y ocultan qué agente realizó cada acción; conviene usar identidades SPIFFE por agente con Agent Identity.
- **Los equipos olvidan la limpieza de IAM al reemplazar un agente.** Eliminar y volver a desplegar un agente genera un nuevo ID de recurso y un nuevo principal, lo que deja vinculaciones inactivas en las políticas antiguas y bloquea el acceso del reemplazo hasta que se actualicen.
- **Algunos equipos programan la lógica de filtrado dentro de cada agente.** Aplicar Model Armor en Agent Gateway armoniza las políticas del tráfico de ingreso y de egreso sin duplicar código.
- **Algunos equipos dependen de `INSPECT_ONLY` cuando se requiere eliminar o sustituir datos sensibles detectados.** Con `INSPECT_AND_BLOCK` y una plantilla de desidentificación, el tráfico en vivo puede eliminar los valores detectados; la sustitución es una transformación distinta. `INSPECT_ONLY` solo elimina datos sensibles de los registros, no de las cargas en vivo.
- **Algunas organizaciones tratan la seguridad de la IA como una revisión única previa al lanzamiento.** SAIF y Security Command Center enfatizan el monitoreo continuo de la deriva de postura, las anomalías de los agentes y las nuevas técnicas de ataque.
:::

:::exam-lens Enfoque del examen
- Conocer el propósito y los seis elementos centrales del Secure AI Framework (SAIF) de Google y cómo se conecta con la IA responsable.
- Distinguir los componentes de IAM (principales, roles, herencia en la jerarquía de recursos, Deny, PAB, PAM) y entender por qué Agent Identity mejora sobre las cuentas de servicio compartidas (SPIFFE, certificados X.509 de 24 horas, mTLS/DPoP, delegación de tres identidades, administrador de autenticación).
- Comprender cómo Model Armor en Agent Gateway protege el ingreso de cliente a agente y el egreso de agente a cualquier destino contra la inyección de prompts, los jailbreaks y las fugas de datos sensibles.
- Identificar el papel de Security Command Center en la detección de vulnerabilidades, la mitigación de amenazas, el monitoreo de la deriva de postura, los referentes de cumplimiento y Agent Anomaly Detection.
:::

## Resumen

- La IA generativa segura requiere controles a lo largo de todo el ciclo de vida del ML, guiados conceptualmente por los seis elementos del Secure AI Framework (SAIF) de Google.
- IAM aplica una autorización detallada de mínimo privilegio en la jerarquía de recursos mediante políticas de permiso, Deny, PAB y PAM.
- Agent Identity reemplaza las cuentas de servicio compartidas por identidades SPIFFE por agente, certificados X.509 de corta duración, vinculación mTLS/DPoP y registros de auditoría de delegación de usuario.
- Model Armor en Agent Gateway inspecciona el tráfico de ingreso y egreso en busca de inyección de prompts, jailbreaks, contenido dañino y exposición de datos sensibles.
- Security Command Center proporciona monitoreo continuo de vulnerabilidades, postura, cumplimiento y anomalías de agentes en todo el entorno de la nube.
