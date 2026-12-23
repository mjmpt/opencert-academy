---
id: cdl-l-4.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-4.1]
lang: es
title: "Pasar a la nube: términos de migración y conceptos básicos de cómputo"
summary: "Cargas de trabajo, descubrimiento y evaluación, los enfoques de migración desde retirar hasta reimaginar, y los términos de cómputo (VMs, contenedores, microservicios, serverless, Spot VMs, Kubernetes, autoescalado, balanceo de carga, servicios administrados)."
origin: ai-draft
sources:
  - url: https://cloud.google.com/architecture/migration-to-gcp-getting-started
    title: "\"Migrate to Google Cloud: Get started (Cloud Architecture Center)\""
    checked: 2026-11-24
    expect: ["rehost", "replatform", "refactor"]
  - url: https://cloud.google.com/migration-center/docs/migration-center-overview
    title: "Migration Center overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Migration Center"]
  - url: https://cloud.google.com/compute/docs/instances/spot
    title: "Spot VMs (Compute Engine documentation)"
    checked: 2026-11-24
    expect: ["Spot VMs", "preempt"]
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/kubernetes-engine-overview
    title: "GKE overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Kubernetes"]
  - url: https://cloud.google.com/load-balancing/docs/load-balancing-overview
    title: "Cloud Load Balancing overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["load balancing"]
  - url: https://cloud.google.com/compute/docs/instance-groups
    title: "Instance groups (Compute Engine documentation)"
    checked: 2026-11-24
    expect: ["autoscaling"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cerrar dos salas de servidores en veinticuatro meses
Una empresa manufacturera opera 220 servidores repartidos en dos salas antiguas: su ERP principal, una herramienta de reportes de planta que nadie abre hace un año, un portal monolítico de pedidos de diez años, máquinas nocturnas de renderizado por lotes y un mainframe de nómina. Con el mandato de salir en veinticuatro meses, el líder de migración recibe un primer ticket claro: "Inventaríen cada carga y acuerden su disposición usando vocabulario compartido entre finanzas, TI y socios".
:::

## Cargas de trabajo, descubrimiento y los seis enfoques de migración

Los planes se organizan por **carga de trabajo** (aplicación más sus bases de datos, almacenamiento y responsables), nunca servidor por servidor. Primero llega **descubrimiento y evaluación**: **Migration Center** automatiza el inventario, mide uso real, mapea dependencias y estima el costo total en Google Cloud (TCO).

| Enfoque | Cambio en la aplicación | Velocidad | Beneficio en la nube |
|---|---|---|---|
| **Retire** | Se apaga por completo (datos archivados) | Inmediata | Ahorro instantáneo |
| **Retain** | Permanece local temporalmente | N/A | Sin cambio aún (cumplimiento/mainframe) |
| **Rehost** (lift and shift) | Cambios mínimos o nulos en VMs | Rápida | Bajo a medio (sale rápido del centro) |
| **Replatform** (move and improve) | Reemplazar piezas por servicios administrados (Cloud SQL) | Media | Medio (menos parches y respaldos) |
| **Refactor** | Reestructurar código a microservicios o contenedores | Más lenta | Alto (escala elástica y entregas rápidas) |
| **Reimagine** | Rediseñar el proceso con nube, datos e IA | La más lenta | Máximo (nuevo valor transformador) |

```oca-walkthrough
{
  "id": "cdl-4-1-migration-flow",
  "mode": "flow",
  "title": "Ciclo de vida de migración en Google Cloud",
  "caption": "Recorra las cuatro fases estructuradas para trasladar cargas empresariales de forma segura desde centros de datos antiguos.",
  "trademark": "Ciclo ilustrativo basado en la guía de Google Cloud Architecture Center. Google Cloud y Migration Center son marcas comerciales de Google LLC. OpenCert Academy no está afiliada con Google.",
  "nodes": [
    { "id": "assess", "label": "1. Evaluar" },
    { "id": "plan", "label": "2. Planificar" },
    { "id": "deploy", "label": "3. Desplegar" },
    { "id": "optimize", "label": "4. Optimizar" }
  ],
  "steps": [
    {
      "label": "1. Evaluar con Migration Center",
      "note": "Descubra cargas, recolecte métricas reales de uso, mapee dependencias ocultas y estime el TCO en Google Cloud antes de tocar producción.",
      "activeNodes": ["assess"],
      "badge": "Discovery"
    },
    {
      "label": "2. Planificar base y oleadas",
      "note": "Construya IAM, redes, presupuestos y controles de seguridad. Agrupe cargas en oleadas comenzando con pilotos de bajo riesgo.",
      "activeNodes": ["assess", "plan"],
      "activeEdge": "assess->plan",
      "badge": "Landing zone"
    },
    {
      "label": "3. Desplegar por oleadas",
      "note": "Ejecute cortes rehost, replatform o refactor en ventanas acordadas con disparadores de reversión documentados.",
      "activeNodes": ["plan", "deploy"],
      "activeEdge": "plan->deploy",
      "badge": "Cutover"
    },
    {
      "label": "4. Optimizar costo y operación",
      "note": "Ajuste tamaños de VM, adopte Spot VMs o descuentos por compromiso, modernice bases de datos y automatice monitoreo SLO.",
      "activeNodes": ["deploy", "optimize"],
      "activeEdge": "deploy->optimize",
      "badge": "FinOps & SRE"
    }
  ]
}
```

## Vocabulario esencial de cómputo y landing zone

Domine los términos clave que aparecen en todo proyecto de migración:

- **Máquina virtual (VM)**: computadora por software con su propio sistema operativo completo sobre hardware físico (**Compute Engine**).
- **Contenedores y contenedorización**: paquetes ligeros y portátiles que comparten el kernel del host y arrancan igual en portátiles, local o nube.
- **Microservicios**: dividir aplicaciones monolíticas grandes en servicios pequeños e independientes comunicados por APIs.
- **Cómputo serverless**: ejecutar código o contenedores sin administrar servidores; la plataforma escala automáticamente (a menudo hasta cero) y cobra por uso (**Cloud Run**).
- **Spot VMs**: capacidad sobrante con grandes descuentos que Google puede **interrumpir (preempt)** con aviso breve. Ideal para procesos batch tolerantes a fallos, renderizado o pruebas; nunca para bases siempre activas.
- **Kubernetes**: orquestador open source de contenedores (**Google Kubernetes Engine / GKE**).
- **Autoescalado**: agregar o quitar instancias automáticamente según CPU, memoria o carga mediante **managed instance groups**.
- **Balanceo de carga**: repartir tráfico entrante entre backends saludables (**Cloud Load Balancing**).
- **Servicios administrados**: servicios donde Google gestiona parches, replicación, respaldos y disponibilidad (**Cloud SQL**, **BigQuery**).

## Construir una landing zone y gestionar oleadas

Antes de migrar el primer servidor productivo, construya una **landing zone** repetible con cuatro pilares: **identidad e IAM** (SSO federado, 2SV global y cero roles `Owner` cotidianos), **redes y conectividad** (CIDRs VPC sin solapamiento, Private Google Access, Cloud VPN/Interconnect y firewall entrante de denegación por defecto), **facturación y FinOps** (presupuestos 50%/90%/100%, etiquetas obligatorias `owner` y `cost-center`, exportación a BigQuery) y **registros y postura** (**Cloud Audit Logs** centralizados e **Organization Policies** fijando regiones y bloqueando buckets públicos).

Muchas empresas sufren **costos de doble burbuja** durante la migración al pagar alquileres locales y nube en paralelo. Retirar apps obsoletas pronto y ejecutar **rehost** en servidores acoplados acelera la salida antes del vencimiento del arrendamiento; luego dedique un sprint de **optimización posterior** para ajustar VMs, mover lotes a **Spot VMs** y modernizar bases hacia **Cloud SQL**, **GKE** o **Cloud Run**. Trate cada oleada como un cambio formal con pruebas de dependencias, validación de respaldos, disparadores claros de reversión y capacitación previa para los operadores. Mida el éxito con bastidores retirados, velocidad de recuperación ante incidentes, frecuencia de despliegues y costo unitario optimizado. Documente lecciones aprendidas tras cada oleada para que los siguientes cortes sean más rápidos y predecibles.

## Criterios claros de preparación, socios y optimización posterior

Antes de autorizar el corte de cualquier aplicación crítica, exija una lista breve de verificación de cambio firmada por TI y el dueño de negocio:

- **Pruebas de dependencias**: confirme que integraciones externas, lotes nocturnos, impresoras de almacén y tableros BI alcancen la nueva ubicación sin latencia inesperada.
- **Respaldos y recuperación**: compruebe que la base destino cuente con respaldos automáticos probados y políticas de retención equivalentes o superiores al entorno local.
- **Seguridad e IAM**: valide que el acceso siga privilegio mínimo, sin puertos administrativos abiertos a internet ni cuentas compartidas de prueba.
- **Monitoreo y presupuesto**: confirme tableros activos en **Cloud Monitoring**, alertas de presupuesto en **Cloud Billing** y etiquetas de propiedad completas.
- **Plan de reversión con disparador**: acuerde el umbral exacto de error o latencia que revierte DNS y tráfico hacia el origen local.

Defina también responsabilidades RACI claras con socios externos de migración: quién valida el corte, quién cubre hiperatención posterior y quién transfiere runbooks al equipo interno para que el conocimiento permanezca en la empresa cuando finalice el proyecto. Combine ese cierre con revisiones semestrales de uso y costos en **Cloud Billing** para detectar oportunidades tempranas de optimización continua.

## Plan de disposición tras cuatro semanas con Migration Center

```text
Workload                   Users   Disposition   Target architecture
-------------------------  ------  ------------  ----------------------------------------
Shop-floor reports (old)   0       Retire        Decommission; archive to Cloud Storage
Mainframe payroll          HR      Retain        Keep on premises; reassess Year 2
Vendor-certified ERP       600     Rehost        Compute Engine VMs (certified OS image)
ERP relational database    ERP     Replatform    Cloud SQL (managed patching & backups)
Monolithic order portal    2,000   Refactor      Microservices containers on GKE
Manual quote spreadsheets  Sales   Reimagine     Cloud Run web app + Gemini drafting
Nightly batch renders      Eng     Rehost        Spot VMs inside managed instance group
```

:::predict Un ingeniero propone ejecutar la base de datos ERP productiva sobre Spot VMs para ahorrar 70%. Por qué lo rechaza la junta de arquitectura?
**Las Spot VMs pueden interrumpirse en cualquier momento** cuando Google reclama capacidad sobrante. Las bases que exigen disponibilidad continua requieren VMs estándar (con descuentos por compromiso) o **Cloud SQL** administrado. Reserve las Spot VMs para trabajos batch interrumpibles.
:::

:::warning Omitir el descubrimiento rompe dependencias ocultas durante el corte
Apagar un servidor "silencioso" sin mapear quién lo invoca provoca caídas inesperadas el lunes. Ejecute siempre **Migration Center** antes de fijar oleadas.
:::

:::exam-lens Qué evalúa Cloud Digital Leader en cdl-4.1
Distinga **retire, retain, rehost, replatform, refactor y reimagine**, explique el valor de **descubrimiento y evaluación** (**Migration Center**) y defina **VMs, contenedores, microservicios, serverless, Spot VMs, Kubernetes, autoescalado, balanceo de carga y servicios administrados**.
:::
