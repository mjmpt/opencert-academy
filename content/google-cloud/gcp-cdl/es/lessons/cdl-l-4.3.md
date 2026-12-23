---
id: cdl-l-4.3
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-4.3]
lang: es
title: "El valor de negocio de las APIs y de Apigee API Management"
summary: "Qué es una API, cómo las organizaciones crean nuevos negocios exponiendo y monetizando APIs públicas, y qué agrega Apigee API Management en seguridad, control y conocimiento del uso."
origin: ai-draft
sources:
  - url: https://cloud.google.com/apigee/docs/api-platform/get-started/what-apigee
    title: "What is Apigee? (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Apigee", "proxy", "analytics"]
  - url: https://cloud.google.com/apigee/docs/api-platform/monetization/overview
    title: "Apigee monetization overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["monetization"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Convertir archivos de pronóstico enviados por correo en una API de pago
Una empresa nacional de meteorología envía pronósticos cada mañana a canales de TV mediante archivos CSV por correo. Aerolíneas, empresas agrícolas y apps de reparto exigen ahora acceso programático en vivo. Ventas quiere facturación por uso, seguridad teme scrapers y abusos, e ingeniería rechaza exponer las bases de datos directamente. El mandato resume el reto: "Empaqueten los pronósticos como un producto API seguro, de autoservicio y rentable por llamada".
:::

## Qué es una API y cómo impulsa valor digital

Una **interfaz de programación de aplicaciones (API)** establece un contrato estable que permite a un software solicitar datos o acciones de otro (por ejemplo, `GET /v1/forecast?lat=40.4&lon=-3.7` devolviendo JSON). Las APIs **desacoplan a los consumidores de la implementación interna**: el proveedor puede cambiar de base de datos o migrar cómputo de VMs a Cloud Run sin romper integraciones de socios mientras el contrato se mantenga intacto.

Las APIs convierten capacidades internas en motores de crecimiento en cinco frentes:

- **Nuevos ingresos (monetización de APIs)**: cobre por llamada, suscripción escalonada, reparto de ingresos o planes freemium para desarrolladores.
- **Nuevos canales y ecosistemas**: desarrolladores externos integran su servicio en sus propias apps, multiplicando alcance comercial sin ampliar la fuerza de ventas.
- **Reutilización interna ágil**: los equipos de producto componen APIs compartidas de identidad, precios y notificaciones en lugar de rehacer integraciones.
- **Modernización heredada**: encapsule mainframes o ERPs antiguos tras APIs REST limpias para integrar apps móviles sin reescrituras arriesgadas.
- **Herramientas seguras para agentes de IA**: la **IA agéntica** actúa sobre sistemas llamando APIs; gobernarlas con cuotas y autenticación permite operar agentes internos y de socios con seguridad.

Las organizaciones suelen gestionar tres audiencias: APIs **privadas (internas)** para equipos propios, APIs **de socios** bajo contrato con proveedores verificados y APIs **públicas** abiertas a desarrolladores externos con registro autoservicio.

## Apigee API Management: seguridad proxy, tráfico, portal y monetización

**Apigee** es la plataforma completa de gestión de APIs de Google Cloud. Se sitúa de forma transparente entre consumidores externos y servicios internos como un **proxy de API** administrado, añadiendo seguridad, control de tráfico, **mediación y versionado** (transformar XML antiguo a JSON y operar `/v1` junto a `/v2` sin cortes).

| Sin gestión de APIs | Con **Apigee** API Management |
|---|---|
| Socios se conectan directo a servidores backend | **Proxy de API** administrado protege y abstrae backends |
| Picos ilimitados saturan bases centrales | **Límites de tasa, cuotas, spike arrest** y caché absorben ráfagas |
| Credenciales compartidas enviadas por correo | **API keys, OAuth 2.0** y protección ante amenazas |
| Alta manual mediante tickets de soporte | **Portal de desarrolladores** autoservicio (docs, sandboxes, claves) |
| Poca visibilidad de consumo y fallos | **Analítica de APIs** en vivo (latencia, errores, demanda) |
| Facturación manual en hojas de cálculo | Planes de **monetización** y cobro automático por uso |

## Modelos de monetización, experiencia de desarrollador y control de agentes

Combine niveles **freemium** (cuota diaria gratuita para pruebas sin fricción), **suscripciones escalonadas** (cuotas predecibles con SLAs más sólidos y soporte prioritario), **pago por uso** y **reparto de ingresos**. Un **portal de desarrolladores de Apigee** ofrece especificaciones OpenAPI interactivas, sandboxes de prueba, ejemplos SDK y llaves autoservicio. Antes de pasar cualquier nuevo proxy a producción, complete cinco controles: autenticación (`API key` u `OAuth 2.0`), límites de tráfico (**spike arrest** y cuotas), ocultamiento de encabezados internos en errores, analítica y documentación actualizada. Gestione cambios incompatibles con **versionado** (`/v1` frente a `/v2`), revoque claves de inmediato al finalizar contratos y mida el éxito trimestralmente con cuatro indicadores: apps activas, tiempo a la primera llamada sandbox, latencia p95/errores e ingresos monetizados.

## Operación continua, seguridad para agentes IA y ciclo de vida

Las APIs públicas y de socios reciben cada vez más tráfico de **agentes automatizados de IA** que pueden entrar en bucles de llamadas si encuentran respuestas ambiguas. Aplicar **cuotas estrictas por consumidor**, scopes **OAuth 2.0** acotados, **spike arrest** y analítica en tiempo real dentro del **proxy de Apigee** contiene tanto scrapers maliciosos como agentes descontrolados antes de afectar bases internas.

Revise además su catálogo publicado cada trimestre: retire endpoints obsoletos con tráfico nulo, publique avisos de deprecación con meses de anticipación y verifique que la documentación interactiva OpenAPI del portal coincida siempre con las respuestas reales de producción. Cuando un contrato de socio concluya, deshabilitar su credencial en Apigee corta el acceso de forma limpia e inmediata sin modificar código backend ni reiniciar servidores. Así, el programa de APIs protege la infraestructura mientras convierte datos internos en una línea de negocio digital sostenible y auditable. Con documentación clara y planes escalonados, los socios externos integran servicios con rapidez y seguridad. Mantenga además alertas de anomalías sobre picos repentinos de consumo, rotación periódica de credenciales y acuerdos de nivel de servicio transparentes por nivel comercial para sostener la confianza de clientes empresariales.

## Lanzamiento del producto `forecast-api` sobre Apigee

```text
API Product: forecast-api
  Proxy endpoint:   /v1/forecast -> internal Cloud Run forecast service
  Authentication:   API key (free tier), OAuth 2.0 (pro / enterprise plans)
  Traffic policies:
    Free tier       -> 1,000 calls/day, spike arrest 10 req/sec
    Pro tier        -> 100,000 calls/day
    Premium tier    -> custom SLA + 5-minute response caching at proxy
  Monetization:     automated billing per 1,000 calls above included tier
  Developer portal: interactive OpenAPI docs, sample code, self-service keys
  Analytics:        top partners, p95 latency, error ratios, endpoint demand
```

Antes de pasar cualquier nuevo proxy a producción, valide autenticación (`API key` u `OAuth 2.0`), límites de tráfico (**spike arrest** y cuotas), ocultamiento de encabezados internos en errores, analítica y documentación actualizada. Gestione cambios incompatibles mediante **versionado** (`/v1` frente a `/v2`) y revoque claves de inmediato al finalizar contratos. Mida el éxito con cuatro métricas trimestrales: apps activas, tiempo a la primera llamada sandbox, latencia p95/errores e ingresos monetizados.

:::predict La campaña de un socio envía 10 veces más tráfico API de lo normal y amenaza con tumbar una base interna. Qué función de Apigee protege el backend de inmediato?
Los **controles de gestión de tráfico (límites de tasa, cuotas y spike arrest)** aplicados en el **proxy de Apigee**, junto con caché de respuestas para absorber lecturas repetidas.
:::

:::warning Trate las APIs públicas como productos administrados, nunca scripts temporales
Nunca exponga bases internas ni endpoints sin versión directamente a socios. Coloque siempre **Apigee** delante, aplique cuotas por consumidor, publique documentación clara y evolucione contratos con versionado explícito.
:::

:::exam-lens Qué evalúa Cloud Digital Leader en cdl-4.3
Explique cómo las **APIs** desacoplan sistemas, habilitan **ecosistemas y monetización** y sustentan llamadas de **agentes de IA**. Recuerde los pilares de **Apigee**: **seguridad proxy**, **tráfico (cuotas/rate limits/spike arrest)**, **analítica**, **portal de desarrolladores**, **versionado/mediación** y **monetización**.
:::
