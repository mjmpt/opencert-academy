---
id: cysa-l-4.1
exam: cysa
lang: es
title: Informes y comunicación en la gestión de vulnerabilidades
summary: Cómo comunicar hallazgos de vulnerabilidad a distintas audiencias, crear planes de acción, gestionar impedimentos como sistemas heredados y restricciones del negocio, y usar métricas y SLA para medir el progreso.
---

## Escenario

El escaneo mensual de vulnerabilidades de un hospital produce un PDF de 600 páginas con 14.000 hallazgos. Se envía a todos los equipos de TI, pero nada cambia: el equipo de servidores dice que la lista es ilegible, ingeniería clínica afirma que sus dispositivos médicos «no se pueden parchear» y el CIO hace una pregunta sencilla que nadie puede contestar: «¿Estamos mejorando o empeorando?». El responsable de gestión de vulnerabilidades debe convertir datos sin procesar en informes y planes que impulsen acciones.

## Lo que necesita saber

### Conozca a su audiencia

| Audiencia | Qué necesita |
|---|---|
| Ejecutivos y junta | Tendencia del riesgo, principales riesgos para el negocio, cumplimiento del SLA y decisiones pendientes |
| TI y responsables de activos | Activos, vulnerabilidades, correcciones, fechas límite y responsables concretos |
| Equipo de seguridad | Hallazgos detallados, posibilidad de explotación y contexto de inteligencia de amenazas |
| Auditores y reguladores | Pruebas del proceso: política, escaneos, registros de corrección y excepciones |
| Proveedores | Vulnerabilidades concretas del producto y solicitudes de corrección |

Un informe rara vez sirve para todos. Prepare un resumen ejecutivo breve y listas detalladas filtradas para cada responsable.

### Contenido de informes

Un informe útil incluye:

- **Alcance** y fechas del escaneo, incluido lo que no se escaneó.
- **Hallazgos priorizados:** gravedad, como CVSS; posibilidad de explotación, como fallas conocidas y disponibilidad de exploits; criticidad y exposición del activo, interno o expuesto a Internet.
- **Hosts afectados** y responsables.
- **Acciones recomendadas:** parche, cambio de configuración, actualización o control compensatorio.
- **Tendencias:** hallazgos nuevos, corregidos y vencidos desde el informe anterior.
- **Excepciones** y riesgos aceptados con fecha de vencimiento.

### Planes de acción

Un plan de acción convierte los hallazgos en trabajo: responsable, acción, fecha objetivo, dependencias, ticket de cambio y método de verificación. Agrupe las correcciones por parche o cambio de configuración en vez de por hallazgo individual. Una actualización puede cerrar cientos de hallazgos.

### Impedimentos para la corrección

| Impedimento | Ejemplo | Respuesta |
|---|---|---|
| Sistemas heredados | Sistema operativo sin soporte | Aislar, aplicar controles compensatorios y planificar el reemplazo |
| Sistemas propietarios o controlados por proveedores | Dispositivos médicos certificados por el proveedor | Consultar al proveedor, segmentar y supervisar |
| Interrupción del proceso de negocio | No se permiten interrupciones en quirófanos | Ventanas planificadas y redundancia |
| SLA y contratos | El contrato prohíbe cambios | Revisar contrato y solicitar aceptación del riesgo al responsable |
| Gobernanza de la organización | Aprobaciones de cambio lentas | Aprobar previamente cambios estándar para parches |
| Degradación de funciones | El parche rompe una aplicación | Hacer pruebas, solicitar corrección al proveedor y usar una excepción temporal |

Cuando no sea posible corregir, documente una **aceptación del riesgo** o **excepción** firmada por el responsable del activo, con controles compensatorios y fecha de vencimiento.

### Métricas, KPI y SLA

- **SLA de corrección:** plazo máximo por gravedad, por ejemplo, 15 días para vulnerabilidades críticas y 30 para altas.
- **Tiempo medio de corrección (MTTR)** por gravedad y equipo.
- **Tasa de cumplimiento del SLA:** porcentaje corregido dentro del plazo.
- **Cantidad y antigüedad de hallazgos críticos vencidos.**
- **Cobertura de escaneo:** porcentaje de activos escaneados, de forma autenticada cuando sea posible.
- **Cantidad de excepciones** y cuántas vencieron.
- **Recurrencia:** vulnerabilidades que reaparecen después de corregirse.

Los **indicadores clave de rendimiento (KPI)** muestran si el programa cumple sus objetivos. Elija unos pocos que promuevan el comportamiento adecuado.

### Trabajo con proveedores y terceros

Algunas correcciones dependen de los proveedores: firmware de dispositivos de red, parches de sistemas médicos o industriales y actualizaciones de SaaS. Lleve por separado los hallazgos que dependen de proveedores, junto con la fecha comprometida; escale los retrasos mediante responsables de cuenta y condiciones contractuales; registre controles compensatorios provisionales. Incluya la capacidad de respuesta del proveedor en las decisiones de compra para reducir la selección de productos con poca asistencia para parches.

### Automatización de informes

Las plataformas de escaneo y gestión de tickets pueden generar informes para responsables automáticamente: filtrar por etiqueta de activo, exportar a tickets y actualizar el estado cuando un nuevo escaneo confirme la corrección. La automatización reduce el trabajo manual con hojas de cálculo y mejora la puntualidad y coherencia de los informes.

## Cómo funciona en la práctica

Nuevo formato de informes del hospital:

```text
Executive one-pager (monthly)
  - Critical findings on internet-facing systems: 12 -> 3 (target 0)
  - SLA compliance: critical 71% (target 95%), high 64% (target 90%)
  - Top risks: 4 medical device models on unsupported OS (segmented, vendor plan due Q2)
  - Decision needed: approve weekend maintenance window for imaging servers
Owner reports (weekly, from the scanner, filtered by owner tag)
  - Server team: 38 hosts need the November OS update -> one change ticket closes 4,100 findings
  - Web team: TLS configuration fixes on 6 sites
Exceptions register
  - Infusion pump fleet: vendor-controlled; compensating controls: isolated VLAN,
    allow-list firewall, IDS monitoring; owner: clinical engineering; expires 2027-03-31
```

### Comunicación eficaz

Mantenga los informes breves y coherentes cada mes para ver las tendencias. Explique los riesgos en términos del negocio, como «un atacante podría acceder a historiales de pacientes desde Internet», y no solo con puntuaciones CVSS. Destaque los avances junto con los problemas; los equipos responden mejor al reconocimiento que a listas extensas de fallas. Acuerde una vez qué significa «corregido» y qué activos están incluidos, y mantenga esas definiciones.

### Uso de resultados para mejorar el programa

Los informes deben cambiar el propio programa. Hallazgos recurrentes pueden indicar imágenes de compilación débiles o falta de gestión de configuración; las correcciones lentas señalan problemas de procesos; las brechas de escaneo pueden deberse a agentes o credenciales ausentes. Revise las tendencias cada trimestre con la dirección de TI.

### Revisiones trimestrales con responsables

Organice una reunión breve cada trimestre con los principales responsables de activos. Revise sus hallazgos vencidos, excepciones próximas a vencer y problemas recurrentes, y acuerde prioridades para el siguiente trimestre. Las reuniones crean relaciones de trabajo entre seguridad y TI, que suelen acelerar las correcciones más que un informe. Registre acciones y fechas en el sistema de tickets y compruébelas en la siguiente revisión.

Comparta con el CIO un resumen breve de cada revisión, con prioridades acordadas y decisiones que requieren apoyo de la dirección.

Mantenga las notas breves y basadas en hechos.

Guárdelas con el informe del responsable para que sea fácil encontrar el historial de acuerdos.

## Errores habituales

- **Enviar a todos los resultados sin procesar del escáner.**
- **Informar solo CVSS** sin posibilidad de explotación ni contexto del activo.
- **Omitir responsables y fechas** en los planes de acción.
- **Mantener excepciones permanentes** sin vencimiento ni controles compensatorios.
- **Usar métricas que premian cerrar hallazgos fáciles** mientras los críticos envejecen.

## Enfoque del examen

- Adapte los informes a ejecutivos, responsables de activos, auditores y proveedores.
- Prepare planes de acción con responsables, fechas y verificación.
- Identifique impedimentos y respuestas posibles, incluida la aceptación del riesgo.
- Use métricas, KPI y SLA, como MTTR y cumplimiento del SLA.

## Resumen

- Cada audiencia necesita un informe diferente.
- Priorice por posibilidad de explotación, criticidad y exposición, no solo por CVSS.
- Los planes de acción necesitan responsables, fechas y verificación.
- Documente excepciones con controles compensatorios y vencimiento.
- Registre unos pocos KPI claros a lo largo del tiempo.
