---
id: cdl-l-2.3
exam: gcp-cdl
lang: es
title: "Analítica inteligente y streaming: Looker, BigQuery, Pub/Sub, Dataflow y Managed Service for Apache Spark"
summary: "Cómo Looker lleva datos gobernados a todos los equipos, por qué importa la analítica de streaming en tiempo real y qué productos de Google Cloud construyen pipelines de datos modernos."
---

## Escenario

Una empresa de transporte compartido ve errores en las tarifas dinámicas los viernes por la noche. Los conductores se quejan de que la app mostró alta demanda en un distrito cuando los pasajeros estaban en otro. La causa es simple: los reportes de demanda se generan una vez por noche con los datos del día anterior. Mientras tanto, los gerentes de cada ciudad piden por correo hojas de cálculo personalizadas al equipo de datos, que tiene tres semanas de atraso. El jefe de operaciones escribe al CDO: "Necesitamos datos de demanda en vivo, y los gerentes de ciudad deben poder responder sus propias preguntas."

Dos ideas resuelven esto: la **analítica de streaming** para datos en vivo, y una **inteligencia de negocios (BI)** que cualquiera pueda usar de forma segura.

## Lo que necesita saber
### Looker y la democratización de los datos

**Looker** es la plataforma de inteligencia de negocios de Google Cloud. Su idea central es una **capa semántica**, escrita en un lenguaje de modelado llamado **LookML**. Los expertos en datos definen una sola vez las métricas del negocio, como "pasajero activo" o "viaje completado", y Looker genera el SQL para cada pregunta.

Democratizar los datos significa que más personas pueden explorar y usar datos sin escribir SQL ni esperar al equipo de datos. Looker lo logra manteniendo a todos con las mismas definiciones. Un gerente de ciudad filtra los viajes por distrito y hora; el número coincide con el que ve finanzas, porque ambos usan el mismo modelo.

### BigQuery más Looker

Looker consulta los datos donde están, así que con BigQuery lee el warehouse directamente en lugar de copiar extractos. La guía del examen destaca tres valores:

- **Reportes y dashboards en tiempo real** sobre datos frescos en BigQuery.
- **Exploración de autoservicio** para usuarios de negocio sobre métricas gobernadas.
- **Integración de los datos en los flujos de trabajo**, como entregas programadas, alertas cuando una métrica cruza un umbral o insights incrustados en otras aplicaciones.

### Por qué importa el streaming en tiempo real

El procesamiento por lotes reúne datos y los procesa después, por ejemplo cada noche. El **streaming** procesa los eventos de forma continua a medida que llegan. Muchas decisiones pierden valor con cada minuto de retraso:

- Precios y equilibrio de demanda en transporte compartido o comercio minorista.
- Detección de fraude en pagos con tarjeta.
- Monitoreo de máquinas y sensores para evitar fallas.
- Personalizar una oferta mientras el cliente sigue en la app.

La analítica en tiempo real permite que una empresa reaccione mientras el evento todavía importa.

### Productos que modernizan los pipelines de datos

- **Pub/Sub** es un servicio de mensajería asíncrono y escalable. Los productores (como la app de pasajeros) publican mensajes de eventos en un topic; los suscriptores los reciben. Desacopla los sistemas, de modo que la app no espera el procesamiento posterior, y absorbe los picos.
- **Dataflow** es un servicio totalmente administrado para procesar datos en streaming y por lotes, basado en el modelo de código abierto **Apache Beam**. Limpia, enriquece, agrega y divide en ventanas los eventos, y luego escribe los resultados en almacenes como BigQuery. Escala los workers automáticamente.
- **Managed Service for Apache Spark** ejecuta Apache Spark y herramientas de código abierto relacionadas (como Hadoop) como un servicio administrado. Encaja con equipos que ya tienen trabajos de Spark y quieren moverlos sin reescribirlos, o que necesitan el ecosistema Spark para procesamiento de datos y machine learning. (Este servicio antes se llamaba Dataproc.)
- **BigQuery** guarda y analiza los resultados, incluidos los datos que llegan en streaming de forma continua.

| Producto | Rol en el pipeline | Elíjalo cuando |
|---|---|---|
| Pub/Sub | Ingerir y entregar mensajes de eventos | Muchos productores envían eventos; necesita desacoplar |
| Dataflow | Procesar streams y lotes (Apache Beam) | Necesita transformación administrada y con autoescalado |
| Managed Service for Apache Spark | Ejecutar cargas de Spark y Hadoop | Código Spark existente o habilidades en Spark |
| BigQuery | Guardar y analizar | Análisis con SQL sobre datos grandes y frescos |
| Looker | Modelar, visualizar, compartir | BI de autoservicio gobernada y dashboards |

### Lotes y streaming lado a lado

El streaming no reemplaza a los lotes en todas partes. Los reportes financieros mensuales, los resúmenes fiscales anuales y el entrenamiento de modelos grandes pueden ejecutarse por lotes, porque nadie necesita la respuesta en segundos y los trabajos por lotes suelen ser más baratos. Un buen diseño hace una pregunta por caso de uso: ¿qué tan rápido pierde valor esta respuesta? Si la respuesta es "en minutos", use streaming. Si es "puede esperar hasta mañana", los lotes sirven. Dataflow ayuda aquí porque el mismo modelo de pipeline de Apache Beam funciona en ambos modos, así que un equipo no tiene que aprender dos herramientas.

### Quién usa qué

Los ingenieros de datos construyen y operan los pipelines con Pub/Sub, Dataflow y Managed Service for Apache Spark. Los analistas y modeladores de datos escriben el LookML que define las métricas compartidas. Los usuarios de negocio abren dashboards y exploraciones de Looker, configuran alertas y programan reportes. Los directivos ven los mismos números en su revisión semanal. Cada grupo trabaja en su propio nivel, y todos leen los mismos datos gobernados en BigQuery. Eso es lo que el examen quiere decir con que la analítica inteligente agrega valor en todo el negocio.

## Cómo funciona en la práctica

El equipo de datos diseña un pipeline de demanda en vivo.

```text
Rider app / driver app
   | trip_requested, driver_location events
   v
Pub/Sub topic: ride-events
   v
Dataflow streaming job
   + drop malformed events
   + map GPS to district
   + count requests and free drivers per district, 1-minute windows
   v
BigQuery table: demand_by_district (updated every minute)
   v
Looker
   + LookML model: "open requests", "available drivers", "demand ratio"
   + dashboard per city, auto refresh
   + alert: demand ratio > 2.0 for 5 minutes -> notify city ops
```

### Qué cambió para el negocio

La tarifa dinámica ahora lee datos de hace un minuto en lugar de los de ayer. Los gerentes de ciudad abren su propio dashboard de Looker y filtran por distrito y hora. El atraso del equipo de datos baja porque las personas responden sus propias preguntas con definiciones compartidas.

### Dónde encaja Spark

La empresa también tiene un trabajo antiguo de Spark que calcula cada semana la calificación de los conductores. Reescribirlo no es una prioridad, así que pasa tal cual a Managed Service for Apache Spark, leyendo y escribiendo tablas de BigQuery. La compatibilidad con código abierto protege la inversión.

## Errores comunes

- **Tratar la BI como solo gráficos.** El valor de Looker son las métricas gobernadas y compartidas y la integración en los flujos de trabajo, no solo lo visual.
- **Usar lotes donde importan los minutos.** Si la decisión caduca rápido, usa streaming.
- **Confundir Pub/Sub con procesamiento.** Pub/Sub mueve mensajes; Dataflow los transforma.
- **Reescribir trabajos de Spark que funcionan sin un motivo.** Managed Service for Apache Spark los ejecuta tal como están.
- **Copiar datos en muchos extractos.** Consultar BigQuery directamente evita copias desactualizadas y contradictorias.

## Enfoque del examen

- Explique cómo Looker democratiza los datos mediante un modelo semántico compartido.
- Describa el valor de Looker sobre BigQuery: dashboards en tiempo real, autoservicio e integración en los flujos de trabajo.
- Explique por qué la analítica de streaming importa para decisiones sensibles al tiempo.
- Relacione Pub/Sub, Dataflow y Managed Service for Apache Spark con su rol en el pipeline.

## Resumen

- Looker da a todos acceso gobernado a los datos mediante modelos LookML.
- Looker sobre BigQuery ofrece dashboards frescos, alertas e insights incrustados.
- El streaming procesa los eventos cuando ocurren; los lotes los procesan después.
- Pub/Sub ingiere eventos, Dataflow los procesa, BigQuery los guarda y analiza.
- Managed Service for Apache Spark ejecuta cargas existentes de Spark y Hadoop.
