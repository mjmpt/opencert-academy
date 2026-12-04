---
id: cdl-l-4.3
exam: gcp-cdl
lang: es
title: "El valor de negocio de las APIs y de Apigee API Management"
summary: "Qué es una API, cómo las organizaciones crean nuevos negocios exponiendo y monetizando APIs públicas, y qué agrega Apigee API Management en seguridad, control y conocimiento del uso."
---

## Escenario

Una empresa nacional de servicios meteorológicos vende pronósticos a canales de TV enviando archivos por correo cada mañana. Aerolíneas, granjas y apps de reparto piden una y otra vez datos de pronóstico en vivo dentro de sus propios sistemas. El director de ventas quiere cobrar por uso, el equipo de seguridad teme a los scrapers y al abuso, e ingeniería teme que los socios accedan directamente a la base de datos de pronósticos y la vuelvan lenta. El gerente de producto escribe el objetivo: "Convertir los pronósticos en un producto que los socios conecten de forma segura y que genere dinero por llamada."

## Lo que necesita saber
### Qué es una API

Una **interfaz de programación de aplicaciones (API)** es una forma definida en que un software pide datos o acciones a otro. La API indica qué puede pedir, cómo pedirlo y qué recibe. Una app de reparto podría enviar `GET /forecast?lat=..&lon=..` y recibir el clima de las próximas 24 horas en JSON.

La API oculta los sistemas internos. Los socios no necesitan saber qué base de datos o servicio produce el pronóstico. Esa separación permite que el proveedor cambie su back end sin romper a los socios, siempre que el contrato de la API siga igual.

### Por qué las APIs crean valor de negocio

Las APIs convierten capacidades internas en productos y conexiones:

- **Nuevos ingresos**: cobrar a los socios por el acceso, por llamada o por suscripción. Esto es la **monetización de APIs**.
- **Nuevos canales y socios**: otras empresas integran su servicio en sus apps y llegan a clientes a los que usted solo no llegaría.
- **Entrega interna más rápida**: los equipos reutilizan APIs existentes en lugar de construir otra vez la misma integración.
- **Ecosistemas**: una API pública puede atraer desarrolladores que crean productos sobre su plataforma.
- **Modernización**: las APIs pueden envolver sistemas heredados para que las apps nuevas los usen sin cambiar el código antiguo.

Los bancos exponen APIs de pagos, los minoristas exponen catálogos de productos a marketplaces y las empresas de logística exponen el rastreo. En cada caso, la API es la forma en que el negocio se conecta con otros.

### Por qué las APIs necesitan gestión

Abrir una API al mundo plantea preguntas. ¿Quién llama? ¿Cuántas llamadas puede hacer? ¿Qué pasa si un socio envía demasiado tráfico? ¿Cómo se factura? ¿Cómo aprenden los desarrolladores a usarla? Una **plataforma de gestión de APIs** responde estas preguntas en un solo lugar.

### Apigee API Management

**Apigee** es la plataforma de gestión de APIs de Google Cloud. Se ubica entre los consumidores de la API y sus servicios de back end como un **proxy de API**, para que pueda agregar control sin cambiar el back end. Capacidades clave:

- **Seguridad**: autenticar a quienes llaman con API keys o tokens OAuth, bloquear amenazas y proteger los back ends.
- **Gestión del tráfico**: límites de tasa, cuotas y spike arrest para que un socio no pueda saturar el sistema; caché para reducir la carga del back end.
- **Analítica**: ver quién llama a qué APIs, con qué frecuencia, con qué velocidad y con qué errores.
- **Portal para desarrolladores**: un sitio donde los socios descubren APIs, leen la documentación, obtienen claves y prueban llamadas.
- **Monetización**: definir planes de tarifas y cobrar a los desarrolladores por el uso de la API.
- **Mediación y versionado**: transformar solicitudes y respuestas, y ejecutar varias versiones de una API en paralelo.

| Sin gestión de APIs | Con Apigee |
|---|---|
| Los socios se conectan directamente a los back ends | Los socios llaman a un proxy de API administrado |
| Sin límite por socio | Cuotas y límites de tasa por app o plan |
| Alta manual por correo | Portal de autoservicio para desarrolladores |
| Facturación a mano | Planes de tarifas de monetización |
| Poco conocimiento del uso | Dashboards de analítica de tráfico y errores |

### APIs públicas, de socios y privadas

No todas las APIs están abiertas al mundo. Las organizaciones suelen tener tres tipos:

- **APIs privadas (internas)**: conectan los sistemas y equipos propios de la organización. Aceleran la reutilización.
- **APIs de socios**: se comparten con socios de negocio seleccionados bajo un acuerdo, como un proveedor que consulta niveles de inventario.
- **APIs públicas**: están abiertas a desarrolladores externos, a menudo con registro de autoservicio, y pueden monetizarse.

La misma plataforma de gestión puede gobernar las tres, con seguridad y límites distintos para cada público.

### Modelos de monetización

Las formas habituales de ganar dinero con APIs incluyen pago por llamada, planes de suscripción por niveles con una cuota de llamadas al mes, reparto de ingresos con socios que venden a través de la API y planes freemium que dan una pequeña cuota gratuita para atraer desarrolladores. El modelo correcto depende de cómo obtienen valor los socios de los datos. Un nivel gratuito reduce la barrera para probar la API; los niveles pagos capturan el valor de los usuarios intensivos.

### APIs y agentes de IA

Los agentes de IA actúan llamando herramientas, y la mayoría de las herramientas son APIs. Una organización con APIs bien documentadas, seguras y gestionadas puede dejar que sus propios agentes, y los de sus socios, usen sus servicios de forma segura. Gestionar esas APIs con los mismos controles (claves, cuotas, analítica) importa todavía más cuando quien llama es un agente automatizado.

## Cómo funciona en la práctica

El gerente de producto diseña el producto de API de pronósticos en Apigee.

```text
API product: forecast-api
  Proxy base path: /v1/forecast  -> back end: forecast service (internal)
  Security: API key per partner app; OAuth for premium plan
  Traffic:
    free plan     1,000 calls/day, spike arrest 10/sec
    pro plan      100,000 calls/day
    premium plan  custom, cached responses 5 min
  Monetization: pro and premium billed per 1,000 calls
  Developer portal: docs, sample code, sign-up, keys
  Analytics: calls by partner, latency, error rate, top endpoints
```

### La semana del lanzamiento

Una app agrícola se registra en el portal para desarrolladores, obtiene una clave gratuita y prueba la API en una tarde. Una gran aerolínea pasa al plan premium. Cuando un scraper empieza a llamar 500 veces por segundo con una clave gratuita, spike arrest lo bloquea y la base de datos de pronósticos ni se entera. La analítica muestra qué endpoints usan más los socios, así que el equipo sabe dónde invertir.

### El resultado para el negocio

Los pronósticos que antes eran archivos enviados por correo ahora son un producto con ingresos basados en el uso. Los socios nuevos se dan de alta solos. El back end está protegido, y la empresa sabe exactamente cómo se usan sus datos.

## Errores comunes

- **Exponer los back ends directamente a los socios.** Ponga una capa de gestión de APIs delante para la seguridad y los límites.
- **Tratar las APIs solo como un asunto técnico.** Las APIs son productos con clientes, precios y hojas de ruta.
- **No tener cuotas por consumidor.** El pico de un socio puede volver lento el servicio para todos.
- **Descuidar la experiencia del desarrollador.** Sin buena documentación y un portal, los socios no adoptan la API.
- **Romper el contrato.** Cambie las APIs mediante versionado para que los socios existentes sigan funcionando.

## Enfoque del examen

- Defina una API y explique cómo separa a los consumidores de los sistemas de back end.
- Describa cómo exponer y monetizar APIs públicas crea nuevas oportunidades de negocio.
- Describa el valor de negocio de Apigee: seguridad, control del tráfico, analítica, portal para desarrolladores y monetización.

## Resumen

- Una API es un contrato sobre cómo un software pide datos o acciones a otro sistema.
- Las APIs abren nuevos ingresos, socios y ecosistemas, y aceleran la reutilización interna.
- La gestión de APIs agrega seguridad, límites, analítica, altas y facturación.
- Apigee es la plataforma de gestión de APIs de Google Cloud y actúa como proxy delante de los back ends.
- La monetización convierte el uso de la API en ingresos mediante planes de tarifas.
