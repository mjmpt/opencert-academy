---
id: cdl-l-6.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-6.1]
lang: es
title: "Controlar los costos de la nube: de CapEx a OpEx, gobernanza financiera, la jerarquía de recursos y controles de consumo"
summary: "Cómo el paso a la nube cambia CapEx por OpEx y modifica el TCO, quién debe gestionar los costos en la nube, cómo las personas, procesos y tecnología controlan el gasto, cómo ayuda la jerarquía de recursos y qué herramientas controlan el consumo."
origin: ai-draft
sources:
  - url: https://cloud.google.com/resource-manager/docs/cloud-platform-resource-hierarchy
    title: "Resource hierarchy (Resource Manager documentation)"
    checked: 2026-11-24
    expect: ["organization", "folders", "projects"]
  - url: https://cloud.google.com/billing/docs/how-to/budgets
    title: "Create, edit, or delete budgets and budget alerts (Cloud Billing documentation)"
    checked: 2026-12-12
    expect: ["threshold", "forecasted"]
  - url: https://cloud.google.com/docs/quotas/overview
    title: "Cloud Quotas overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["quota"]
  - url: https://cloud.google.com/billing/docs/reports
    title: "View your Cloud Billing reports and cost trends (Cloud Billing documentation)"
    checked: 2026-11-24
    expect: ["reports"]
  - url: https://cloud.google.com/compute/docs/instances/spot
    title: "Spot VMs (Compute Engine documentation)"
    checked: 2026-11-24
    expect: ["Spot VMs"]
  - url: https://cloud.google.com/blog/products/compute/introducing-dynamic-workload-scheduler
    title: "Introducing Dynamic Workload Scheduler (Google Cloud blog)"
    checked: 2026-11-24
    expect: ["Dynamic Workload Scheduler", "Flex Start"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Correo del comité: "Quién es dueño de la factura de la nube?"
Seis meses después de migrar a Google Cloud, una empresa de educación en línea recibe una factura 40% superior a lo previsto. Finanzas no puede identificar qué equipo la causó: un entorno de pruebas dejó VMs grandes encendidas todo el fin de semana y ciencia de datos lanzó clústeres GPU sin fecha de término ni alertas. El CFO escribe al CTO: "Entreguen un plan de gobernanza financiera con propiedad clara, barreras y visibilidad antes del próximo cierre".
:::

## De CapEx a OpEx, TCO y FinOps

El **gasto de capital (CapEx)** compra servidores por adelantado y los deprecia durante años; el **gasto operativo (OpEx)** paga mensualmente el consumo real en nube. El **costo total de propiedad (TCO)** compara el ciclo de vida completo (hardware, energía, licencias, espacio, personal y renovaciones frente a uso en nube, licencias administradas y gobierno FinOps). La nube solo reduce el TCO cuando el consumo se gestiona activamente uniendo **personas**, **procesos** y **tecnología**.

```oca-walkthrough
{
  "id": "cdl-6-1-resource-hierarchy-flow",
  "mode": "flow",
  "title": "Jerarquía de recursos y flujo de herencia en Google Cloud",
  "caption": "Las políticas, permisos IAM y restricciones organizativas se propagan hacia abajo desde la Organización hasta cada recurso facturable.",
  "trademark": "Esquema ilustrativo de jerarquía para Google Cloud Digital Leader. Google Cloud y Resource Manager son marcas comerciales de Google LLC. OpenCert Academy no está afiliada con Google.",
  "nodes": [
    { "id": "org", "label": "Nodo Organización" },
    { "id": "folder", "label": "Carpetas (Depto / Ent.)" },
    { "id": "proj", "label": "Proyectos (Unidad Billing)" },
    { "id": "res", "label": "Recursos (VMs / BDs)" }
  ],
  "steps": [
    {
      "label": "1. Raíz de organización",
      "note": "Anclada al dominio corporativo (example-edu.com). Defina reglas globales una vez, como regiones permitidas o bloqueo de almacenamiento público.",
      "activeNodes": ["org"],
      "badge": "Global root"
    },
    {
      "label": "2. Carpetas para estructura",
      "note": "Agrupe departamentos o entornos (production, non-prod, data-science). Las carpetas se anidan y propagan IAM automáticamente hacia abajo.",
      "activeNodes": ["org", "folder"],
      "activeEdge": "org->folder",
      "badge": "Inheritance"
    },
    {
      "label": "3. Proyectos aíslan facturación y APIs",
      "note": "Cada habilitación de servicio, cuota y atribución de gasto pertenece a un proyecto. Las etiquetas marcan propietario y centro de costo.",
      "activeNodes": ["folder", "proj"],
      "activeEdge": "folder->proj",
      "badge": "Owner & budget"
    },
    {
      "label": "4. Recursos facturables individuales",
      "note": "VMs, buckets de Cloud Storage, datasets de BigQuery y GPUs viven en un solo proyecto y heredan todas las reglas superiores.",
      "activeNodes": ["proj", "res"],
      "activeEdge": "proj->res",
      "badge": "Full audit trail"
    }
  ]
}
```

## Herramientas de control de consumo y economía unitaria

| Herramienta | Función central | Ejemplo operativo |
|---|---|---|
| **Cuotas de recursos (quotas)** | Limitan uso máximo por proyecto (ajustables hacia abajo) | Limitar GPUs en sandbox para evitar sorpresas |
| **Presupuestos solo alerta** | Notifican al cruzar umbrales reales o **pronosticados** | Alertas por defecto en **50%, 90% y 100%** |
| **Presupuestos con tope (spend cap)** | Limitan uso de **servicios compatibles** al alcanzar el tope | Reducir consumo automático de APIs compatibles |
| **Cloud Billing reports** | Muestran tendencias por proyecto, servicio, SKU y **etiqueta** | Detectar picos de VMs de prueba de fin de semana |
| **Dynamic Workload Scheduler** | Reserva GPUs/TPUs escasas (**Flex Start**, **Calendar**) | Programar entrenamientos ML de forma eficiente |
| **Spot VMs** | Capacidad sobrante interrumpible con alto descuento | Jobs batch y runners CI tolerantes a reinicio |

Distinción esencial: los **presupuestos solo alerta notifican, NO detienen el gasto automáticamente**. Quienes requieran límites automáticos deben utilizar **presupuestos con tope** (solo en servicios compatibles), bajar **cuotas de recursos** o conectar notificaciones Pub/Sub de presupuesto a automatización propia.

## Integrar FinOps entre personas, procesos y tecnología

Ninguna herramienta detiene el desperdicio si la cultura ignora las facturas. Los programas **FinOps** exitosos alinean tres pilares:

- **Personas**: reúna analistas financieros (pronósticos, TCO) con ingenieros de nube (tamaño de VMs, clases de storage, apagados programados) bajo patrocinio ejecutivo visible. Comparta tableros simples de costos para que los dueños de producto vean el impacto económico de cada decisión semanalmente.
- **Procesos**: establezca revisiones mensuales de costos, exija **propietarios de proyecto** y etiquetas `cost-center` antes de aprovisionar, apruebe GPUs costosas por adelantado, automatice apagados nocturnos en dev/test y elimine discos huérfanos, IPs sin uso y snapshots obsoletos.
- **Tecnología**: exporte datos detallados de **Cloud Billing a BigQuery** para análisis personalizado en **Looker**, configure alertas de presupuesto (`50%`, `90%`, `100%` real y pronosticado), fije cuotas conservadoras en sandboxes y aplique recomendaciones automáticas de ajuste de tamaño.

## Opciones de precios y economía unitaria

Alinee la previsibilidad de cada carga con el modelo de precios correcto: **bajo demanda** para experimentos cortos o tráfico nuevo; **descuentos por uso comprometido (CUDs)** a 1 o 3 años para cargas estables 24x7; **Spot VMs** interrumpibles con alto descuento para batch, CI/CD y entrenamiento ML con puntos de control; y **Dynamic Workload Scheduler** (**Flex Start** y **Calendar**) para reservar GPUs/TPUs escasas con eficiencia.

Más allá del total mensual, mida **economía unitaria** (costo por estudiante activo, por 1,000 llamadas API o por pedido procesado). Si la factura sube 20% mientras los estudiantes activos se duplican, la eficiencia mejoró notablemente. Los tableros unitarios trimestrales alinean a **Finanzas, Ingeniería y Producto** en un crecimiento rentable y sostenido. Combine estos tableros con limpiezas automáticas periódicas para convertir el control de costos en un hábito diario de ingeniería.

## Herencia en la jerarquía y prevención de facturas sorpresa

El mayor ahorro en la nube se logra *antes* de que se enciendan recursos caros. Al estructurar **Organización -> Carpetas -> Proyectos -> Recursos**, una sola política colocada en la carpeta `non-prod` restringe tipos de máquina gigantes, limita cuotas de GPUs y fija regiones aprobadas en decenas de proyectos de prueba al instante. Cuando cada proyecto nace con su propietario nombrado, su etiqueta `cost-center`, alertas de presupuesto reales y pronosticadas (`50%`, `90%`, `100%`) y apagado automático nocturno, la visibilidad financiera acompaña cada despliegue sin frenar la innovación.

Realice una breve reunión FinOps mensual de treinta minutos revisando las tres mayores variaciones del mes, oportunidades de **Committed Use Discounts** para cargas estables, candidatos a **Spot VMs** y proyectos sin actividad listos para archivarse o retirarse. Ese ritmo ligero sostiene presupuestos predecibles trimestre tras trimestre.

Recuerde que **FinOps** no busca recortar inversión estratégica ni bloquear equipos de producto; busca eliminar desperdicio evitable para que cada dólar invertido en **Google Cloud** respalde crecimiento de clientes, innovación en datos e IA y resiliencia operativa medible. Documentar acuerdos claros de propiedad desde el primer proyecto evita fricciones entre finanzas e ingeniería cuando la plataforma escala. Asimismo, vincular las exportaciones de **Cloud Billing** con tableros ejecutivos semanales mantiene la transparencia en cada unidad de negocio y facilita proyecciones presupuestarias más precisas durante el cierre fiscal.

## Aplicación del plan FinOps en la empresa educativa

```text
Jerarquía:   example-edu.com -> carpetas: production, non-prod, data-science
Etiquetas:   etiqueta obligatoria de propietario + centro de costos en cada proyecto
Presupuestos: 50%, 90%, 100% real + 110% previsto -> notificar al propietario + responsable de FinOps
Cuotas:      cuota de GPU reducida en data-science; límite estricto de CPU en non-prod
Programación: detener automáticamente las VMs no productivas a las 20:00 y los fines de semana
Cómputo:     Dynamic Workload Scheduler + Spot VMs para trabajos de ML reintentables
Visibilidad: informes de Cloud Billing por etiqueta + exportación a BigQuery para paneles
```

:::predict Un equipo crea un presupuesto solo alerta de 10,000 USD en un proyecto sandbox y deja cuatro GPUs encendidas todo el fin de semana. Google Cloud apagará las VMs automáticamente al llegar a 10,000 USD?
**No.** Los **presupuestos solo alerta únicamente envían notificaciones**. Combínelos con **cuotas** más bajas, apagados programados o **presupuestos con tope** en servicios compatibles.
:::

:::warning Nunca omita propietarios de proyecto ni etiquetas obligatorias de costo
Un gasto sin **propietario** ni etiqueta `cost-center` se convierte rápidamente en una línea inexplicable para Finanzas. Exija etiquetas desde la creación del proyecto y realice revisiones mensuales.
:::

:::exam-lens Qué evalúa Cloud Digital Leader en cdl-6.1
Contraste **CapEx vs. OpEx** y **TCO**, la tríada **personas, procesos y tecnología**, la jerarquía **Organización -> Carpeta -> Proyecto -> Recurso** y las diferencias entre **cuotas**, **presupuestos solo alerta**, **presupuestos con tope**, **Billing reports**, **Dynamic Workload Scheduler** y **Spot VMs**.
:::
