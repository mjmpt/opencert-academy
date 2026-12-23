---
id: cdl-l-4.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-4.2]
lang: es
title: "Desarrollo moderno de aplicaciones y productos para entornos híbridos o multinube"
summary: "Por qué los microservicios y los servicios administrados aceleran las entregas y reducen costos, y qué productos de Google Cloud funcionan en entornos híbridos y multinube (GKE Enterprise, AlloyDB Omni, BigQuery Omni, Cloud SQL, Looker)."
origin: ai-draft
sources:
  - url: https://cloud.google.com/learn/what-is-hybrid-cloud
    title: "What is hybrid cloud? (Google Cloud)"
    checked: 2026-11-24
    expect: ["hybrid cloud"]
  - url: https://cloud.google.com/learn/what-is-multicloud
    title: "What is multicloud? (Google Cloud)"
    checked: 2026-11-24
    expect: ["multicloud"]
  - url: https://cloud.google.com/alloydb/omni/docs/overview
    title: "AlloyDB Omni overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["AlloyDB Omni"]
  - url: https://cloud.google.com/bigquery/docs/omni-introduction
    title: "Introduction to BigQuery Omni (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["BigQuery Omni", "AWS", "Azure"]
  - url: https://cloud.google.com/sql/docs/introduction
    title: "Cloud SQL overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["MySQL", "PostgreSQL", "SQL Server"]
  - url: https://cloud.google.com/looker/docs/intro
    title: "Looker documentation introduction (Google Cloud)"
    checked: 2026-11-24
    expect: ["Looker"]
  - url: https://services.google.com/fh/files/misc/cloud_digital_leader_exam_guide_english.pdf
    title: "Cloud Digital Leader certification exam guide (Google Cloud, launched 2026-08-12)"
    checked: 2026-11-24
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Entregas trimestrales y datos repartidos en tres entornos
Un banco europeo actualiza su app móvil solo cuatro veces al año porque un único lanzamiento monolítico frena a todos los equipos ante cualquier error. La normativa nacional obliga a mantener los registros centrales de clientes en sus centros de datos domésticos, mientras un negocio de tarjetas adquirido guarda sus logs en otra nube pública. El CTO fija tres objetivos: "Publicar cada semana, conservar datos regulados en el país y analizar datos en todas las nubes sin copiar archivos enormes".
:::

## Valor de negocio del desarrollo moderno de aplicaciones

| Modelo monolítico tradicional | Enfoque moderno cloud-native | Beneficio de negocio |
|---|---|---|
| Gran lanzamiento trimestral único | **Microservicios** entregados independientemente | Menor tiempo al mercado y radio de impacto acotado |
| Servidores y BD autoadministrados | **Servicios administrados y serverless** + CI/CD | Más tiempo en funciones y menos en parches |
| Escalar toda la app por una pantalla | Escalar cada servicio según demanda | **Optimización de costos** |
| Un error cae todo el portal | Fallos aislados por servicio | **Mayor escalabilidad y resiliencia** |
| Listas manuales de despliegue | Contenedores estándar + automatización | **Mayor eficiencia operativa** |

## Productos de Google Cloud para realidad híbrida y multinube

Las regulaciones, fusiones e inversiones heredadas aseguran que la mayoría de las grandes empresas operen en **múltiples entornos** durante años. Google Cloud ofrece cinco productos dedicados para unificar operación, bases de datos y analítica entre centros propios y nubes competidoras:

| Producto | Entornos compatibles | Valor empresarial clave |
|---|---|---|
| **GKE Enterprise** | Google Cloud, local, AWS, Azure | Una flota Kubernetes unificada con política y seguridad central |
| **AlloyDB Omni** | Local, borde, otras nubes, laptops | Rendimiento PostgreSQL de AlloyDB allí donde residen los datos |
| **BigQuery Omni** | **Amazon S3** y **Azure Blob Storage** | Consultar datos multinube **en su sitio** con SQL de BigQuery sin copias masivas |
| **Cloud SQL** | Google Cloud administrado + enlaces híbridos | Motores estándar portátiles MySQL, PostgreSQL y SQL Server |
| **Looker** | BigQuery, AlloyDB, AWS, Azure y más | Una capa semántica gobernada con métricas coherentes entre fuentes |

## Compromisos reales de adopción híbrida y multinube

Muchos ejecutivos buscan **multicloud** esperando evitar dependencia de un solo proveedor, aunque ejecutar servicios idénticos en tres nubes a la vez genera costos ocultos elevados: auditorías duplicadas, cargos de egreso entre nubes, mayor superficie de ataque y escasez de talento especializado. Los arquitectos pragmáticos aplican **multicloud dirigido**:

- **Estandarizar capas portátiles**: imágenes de contenedores OCI sobre **GKE Enterprise**, motores estándar (**PostgreSQL / Cloud SQL / AlloyDB Omni**), analítica SQL (**BigQuery Omni**) y plantillas de infraestructura como código.
- **Mantener cómputo cerca de datos pesados**: evite copiar 50 TB cada noche entre nubes para un reporte matutino; **BigQuery Omni** consulta datos en AWS S3 y Azure Blob Storage directamente en sus regiones nativas.
- **Unificar gobernanza y métricas**: centralice definiciones BI dentro de **Looker** para que directores regionales y filiales adquiridas lean definiciones idénticas de "cliente activo" y "margen bruto".
- **Invertir en ingeniería de plataforma**: un equipo pequeño manteniendo plantillas CI/CD doradas, identidad federada, observabilidad centralizada y etiquetas FinOps transversales permite a los equipos de producto publicar cada semana sin sacrificar cumplimiento ni control presupuestario.

En industrias reguladas como banca o salud, comience contenedorizando un canal no crítico (notificaciones o carga de documentos) sobre **Cloud Run** o **GKE**, conéctelo vía APIs a bases domésticas (**AlloyDB Omni**), demuestre automatización y reversión segura, y migre dominios centrales progresivamente. Las revisiones trimestrales de arquitectura mantienen alineadas las etiquetas de residencia, egresos y definiciones de Looker conforme evolucionan las unidades de negocio.

## Estandarizar operación, seguridad y costos en entornos distribuidos

La verdadera ventaja de **GKE Enterprise**, **AlloyDB Omni**, **BigQuery Omni**, **Cloud SQL** y **Looker** aparece cuando los equipos dejan de construir procesos distintos para cada entorno:

- **Identidad unificada**: federe un solo directorio corporativo hacia Google Cloud IAM, clústeres locales y nubes adquiridas para revocar bajas al instante en todos lados.
- **Observabilidad centralizada**: envíe métricas, registros y alertas SLO desde cargas híbridas hacia tableros comunes para acortar el diagnóstico durante incidentes nocturnos.
- **Gobernanza FinOps transversal**: exija etiquetas coherentes (`owner`, `environment`, `cost-center`) en cada proveedor para comparar costos unitarios reales con transparencia.
- **Portabilidad práctica con contenedores y SQL**: empaquete servicios como imágenes OCI y use SQL estándar para conservar flexibilidad futura sin pagar reescrituras costosas.

De ese modo, los entornos híbridos y multinube dejan de ser caos heredado y se convierten en una arquitectura estable que equilibra regulación local, velocidad de lanzamiento y control financiero centralizado. Las auditorías periódicas confirman que cada unidad cumpla la línea base de seguridad sin frenar entregas semanales.

Cuando los equipos evalúan qué componente modernizar primero, prioricen aplicaciones con alto cambio semanal y fuerte impacto en clientes. Mantener bases heredadas estables detrás de APIs limpias con **AlloyDB Omni** o **Cloud SQL** mientras los nuevos canales digitales corren sobre **GKE** y **Cloud Run** entrega valor visible rápidamente sin asumir riesgos innecesarios de reescritura masiva. Además, mida cada trimestre los costos de transferencia entre nubes, la cobertura de automatización CI/CD y el cumplimiento de residencia de datos para confirmar que la estrategia híbrida y multinube siga generando ahorro medible.

## Arquitectura objetivo para el banco europeo

```text
Mobile banking services (independent weekly releases):
  accounts-svc       -> GKE (Google Cloud)       weekly CI/CD deployments
  payments-svc       -> GKE (Google Cloud)       auto-scales on payday peaks
  notifications-svc  -> Cloud Run                scales to zero overnight

Regulated core customer database (must remain on premises in country):
  AlloyDB Omni inside domestic datacenter
  On-prem Kubernetes nodes managed under the same GKE Enterprise fleet

Acquired card business (resides in another public cloud):
  Raw logs stay inside existing cloud object storage
  BigQuery Omni consulta los objetos en una región de AWS compatible

Unified executive reporting:
  Looker semantic model spanning BigQuery, BigQuery Omni, and AlloyDB Omni
  Single canonical definition of "active customer" across every business unit
```

:::predict Un analista propone copiar 40 TB de logs de tarjetas cada noche desde Amazon S3 hacia Google Cloud solo para ejecutar reportes SQL en BigQuery. Qué producto evita ese costo de transferencia?
**BigQuery Omni.** Ejecuta consultas SQL de BigQuery **directamente sobre datos alojados en AWS S3 o Azure Blob Storage**, eliminando replicaciones nocturnas lentas y costosas.
:::

:::warning Evite dividir en microservicios sin CI/CD ni observabilidad
Fragmentar un monolito en veinte servicios sin pipelines automatizados, logging central ni propiedad clara multiplica la fricción en vez de acelerar entregas.
:::

:::exam-lens Qué evalúa Cloud Digital Leader en cdl-4.2b
Antes de programar un informe, confirme la región y el precio de la consulta. BigQuery Omni permite seleccionar y agrupar filas antes de devolver resultados. La transferencia de datos entre nubes puede tener costos y límites propios.

Relacione **microservicios**, **servicios administrados** y **automatización** con velocidad, costo, resiliencia y eficiencia. Asocie **GKE Enterprise**, **AlloyDB Omni**, **BigQuery Omni**, **Cloud SQL** y **Looker** a sus escenarios híbridos y multinube exactos.
:::
