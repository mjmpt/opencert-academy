---
id: cdl-l-6.1
exam: gcp-cdl
lang: es
title: "Controlar los costos de la nube: de CapEx a OpEx, gobernanza financiera, la jerarquía de recursos y controles de consumo"
summary: "Cómo el paso a la nube cambia CapEx por OpEx y modifica el TCO, quién debería administrar los costos de la nube, cómo las personas, los procesos y la tecnología mantienen el gasto bajo control, cómo ayuda la jerarquía de recursos y qué herramientas controlan el consumo."
---

## Escenario

Seis meses después de pasar a Google Cloud, una empresa de educación en línea recibe una factura un 40% más alta de lo planificado. Finanzas no puede saber qué equipo la causó. Un entorno de pruebas ejecutó VMs grandes todo el fin de semana. Un proyecto de ciencia de datos entrenó modelos en GPUs caras sin fecha de fin. Nadie recibió una advertencia. La CFO envía un correo al CTO con el asunto "¿Quién es dueño de la factura de la nube?" y pide un plan de control de costos para el próximo comité directivo.

## Lo que necesita saber
### De CapEx a OpEx

El **gasto de capital (CapEx)** es dinero que se gasta por adelantado en activos de larga duración, como servidores, arreglos de almacenamiento y espacio en un centro de datos. Compras para el pico esperado y luego amortizas los activos durante años. El **gasto operativo (OpEx)** es el gasto continuo en servicios a medida que los usa, como una factura mensual de nube.

Pasar a la nube cambia la mayor parte del gasto de TI de CapEx a OpEx. Eso trae beneficios claros: sin grandes compras, sin pagar capacidad ociosa y con un gasto que puede seguir a la demanda. También trae un riesgo nuevo: el gasto es fácil de empezar y fácil de olvidar. En un centro de datos, un proyecto necesitaba una orden de compra para el hardware. En la nube, un ingeniero puede iniciar un recurso caro en un minuto.

### Costo total de propiedad (TCO)

El **TCO** es el costo completo de ejecutar una carga de trabajo a lo largo del tiempo, no solo el precio de los servidores. En las instalaciones propias, el TCO incluye hardware, licencias de software, energía, refrigeración, espacio, personal, mantenimiento y ciclos de renovación. En la nube, gran parte de eso está en el precio del servicio, y los costos restantes son su uso, las licencias y las personas que lo operan y optimizan. Una comparación justa cuenta todo eso en ambos lados. El TCO en la nube suele ser menor, pero solo cuando el uso se administra.

### Gobernanza financiera de la nube

Google recomienda tratar el costo como una responsabilidad compartida con responsables claros:

- **Identificar quién administra los costos de la nube**: normalmente un equipo central (a menudo llamado equipo de FinOps o de costos de nube) que define políticas y herramientas, con finanzas, tecnología y los dueños de negocio responsables cada uno de su parte. Cada proyecto debería tener un dueño que responda por su gasto.
- **Usar las herramientas de administración de costos de Google Cloud**: reportes de Cloud Billing, presupuestos y alertas, exportación de facturación a BigQuery para un análisis detallado, etiquetas para clasificar costos por equipo o producto, y recomendaciones sobre recursos ociosos o sobredimensionados.

### Personas, procesos y tecnología

El control de costos necesita las tres cosas:

- **Personas**: ingenieros que ven el costo de sus decisiones, socios de finanzas que entienden los precios de la nube y líderes que patrocinan el esfuerzo. La capacitación y los objetivos compartidos importan.
- **Procesos**: revisiones periódicas de costos, presupuestos por equipo, reglas de etiquetado, aprobación para recursos caros y limpieza de recursos sin uso.
- **Tecnología**: las herramientas que imponen y reportan, como presupuestos, cuotas, etiquetas y reportes.

Una herramienta sin un proceso se ignora. Un proceso sin personas a las que les importe es una lista de verificación que nadie sigue.

### La jerarquía de recursos

Google Cloud organiza los recursos en una jerarquía de padres e hijos:

- **Nodo de organización**: la raíz, ligada al dominio de la empresa.
- **Carpetas**: grupos opcionales, a menudo por departamento, unidad de negocio o entorno. Las carpetas pueden contener carpetas.
- **Proyectos**: la unidad base para habilitar servicios, administrar recursos y facturar. Cada recurso pertenece a un proyecto.
- **Recursos**: VMs, buckets, bases de datos, etc.

Beneficios que menciona el examen:

- **Control de acceso**: otorgar roles de IAM en el nivel adecuado.
- **Herencia y propagación**: las políticas definidas en la organización o en una carpeta bajan a todo lo que está debajo, así que una regla definida una vez se aplica en todas partes.
- **Seguridad y cumplimiento**: las políticas de organización (como las regiones permitidas) se aplican de forma coherente.
- **Visibilidad y auditoría**: los costos y los registros pueden verse por proyecto o carpeta, lo que muestra quién gasta qué.

### Controlar el consumo

| Herramienta | Qué hace | Ejemplo |
|---|---|---|
| Cuotas de recursos | Limitan cuánto de un recurso puede usar un proyecto; Google usa cuotas para mantener un uso justo y reducir picos, y usted puede bajarlas | Limitar las GPUs en el proyecto sandbox |
| Presupuesto de solo alertas | Notifica cuando el gasto real o previsto supera un umbral | Alertas al 50%, 90% y 100% (valores predeterminados) |
| Presupuesto con límite de gasto (servicios compatibles) | Limita el uso del proyecto al alcanzar el límite | Reduce el uso de servicios compatibles |
| Reportes de Cloud Billing | Muestran tendencias de costo por proyecto, servicio, SKU y etiqueta | Encontrar el pico de VMs del fin de semana |
| Dynamic Workload Scheduler | Obtiene capacidad escasa de GPU y TPU para un trabajo, con los modos Flex Start y Calendar | Programar el entrenamiento de modelos de forma eficiente |
| Spot VMs | VMs con grandes descuentos que pueden interrumpirse | Trabajos por lotes y pruebas que pueden reiniciarse |

Los presupuestos de solo alertas notifican; no detienen el uso ni la facturación. Los presupuestos con límite de gasto son una función distinta para servicios compatibles y limitan el uso del proyecto. Para otras respuestas automáticas, los equipos pueden conectar las notificaciones a Pub/Sub. La automatización personalizada no garantiza un límite estricto de gasto.

## Cómo funciona en la práctica

El CTO presenta un plan de control de costos al comité directivo.

```text
Hierarchy
  Organization: example-edu.com
    Folder: production   -> projects per product
    Folder: non-prod     -> dev, test projects
    Folder: data-science -> one project per experiment
Ownership
  every project has an owner label and a cost-center label
  FinOps lead (finance + platform) runs a monthly cost review
Budgets
  per folder; alerts at 50%, 90%, 100% actual, and 110% forecasted
  alerts go to the project owner and the FinOps lead
Quotas
  data-science: GPU quota set to what the approved plan needs
  non-prod: lower CPU quota than production
Process
  non-prod VMs stop at 20:00 and on weekends (scheduled)
  GPU training: plan through Dynamic Workload Scheduler; Spot VMs for retryable jobs
Reporting
  Cloud Billing reports by label; billing export to BigQuery for dashboards
```

### Encontrar las causas del mes pasado

Los reportes de Cloud Billing filtrados por proyecto muestran el pico de fin de semana del proyecto de pruebas. El proyecto de ciencia de datos no tenía presupuesto ni cuota. Ahora ambos tienen dueños, presupuestos y límites.

### El mes siguiente

Las alertas del 50% llegan a la líder de ciencia de datos a mitad de mes. El equipo pausa un experimento de poco valor. Las VMs que no son de producción se detienen por la noche. La factura queda dentro del 5% de lo planificado, y finanzas puede explicar cada línea importante.

## Errores comunes

- **Suponer que OpEx significa automáticamente más barato.** El uso sin control puede costar más que el viejo centro de datos.
- **Tratar un presupuesto de solo alertas como un límite de gasto.** Use presupuestos con límite de gasto cuando el servicio lo admita, o cuotas y automatización cuidadosamente diseñada para otros límites.
- **No tener un dueño por proyecto.** El gasto sin dueño es un gasto que nadie controla.
- **Omitir las etiquetas.** Sin etiquetas, no puede dividir el costo por equipo o producto.
- **Usar Spot VMs para trabajo que no puede interrumpirse.** Pueden interrumpirse en cualquier momento.
- **Ignorar la herencia.** Define las políticas comunes en el nivel de organización o de carpeta en lugar de hacerlo por proyecto.

## Enfoque del examen

- Explique cómo la nube cambia CapEx por OpEx y qué efecto tiene en el TCO.
- Describa la gobernanza financiera de la nube: quién administra los costos y qué herramientas ayudan.
- Reconoce el papel de las personas, los procesos y la tecnología en el control de costos.
- Describa la jerarquía de recursos (organización, carpetas, proyectos, recursos) y sus beneficios.
- Elija cuotas, umbrales de presupuesto, reportes de Billing, Dynamic Workload Scheduler o Spot VMs para controlar el consumo.

## Resumen

- La nube convierte un gran CapEx por adelantado en un OpEx de pago por uso.
- El TCO compara todos los costos en el tiempo, no solo el hardware.
- Dé un dueño a cada proyecto y haga revisiones de costos periódicas.
- La jerarquía permite que las políticas y los accesos bajen y muestra el costo por carpeta y proyecto.
- Las cuotas limitan recursos, los presupuestos de solo alertas notifican y los presupuestos con límite de gasto limitan el uso de servicios compatibles.
- Dynamic Workload Scheduler y las Spot VMs hacen más eficiente el gasto en cómputo.
