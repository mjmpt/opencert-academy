---
id: itil-l-1.5
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.5]
lang: es
title: "Relaciones de servicio y roles de las partes interesadas"
summary: "Explique las relaciones de servicio y los roles que asumen responsabilidad dentro de ellas."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Digital product and service management concepts", "value creation"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["A shared understanding of how value is defined and delivered", "Measurable performance and informed decision-making"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Auditoría de TI en clínicas tras una fusión
Un grupo hospitalario fusionó tres clínicas regionales en una organización compartida de servicios de TI. Seis meses después, los superusuarios de las clínicas siguen evitando el centro de servicio para llamar directamente a su técnico local preferido, Finanzas pregunta quién autorizó un cambio arriesgado de base de datos en fin de semana que retrasó las citas del lunes y un proveedor externo culpa a un «retraso contractual» sin nombre ni rastro documental. Antes de que otro cambio de fin de semana afecte la agenda de pacientes, la dirección del servicio debe asignar **roles de partes interesadas** con responsabilidad clara dentro de la relación de servicio.
:::

## Cómo conectan las relaciones de servicio los roles en un flujo de valor

Una **relación de servicio** es la cooperación continua entre un **proveedor de servicio** y un **consumidor de servicio** (a menudo respaldada por equipos internos, **suministradores** y **socios**) para cocrear valor mediante la provisión del servicio, el consumo del servicio y la gestión de relaciones.

Las relaciones saludables se gestionan de forma activa como cualquier activo organizativo. Tras una fusión como la consolidación de las tres clínicas, los hábitos antiguos persisten: superusuarios siguen llamando a contactos personales, gerentes solicitan ajustes de base de datos en fin de semana de forma informal y proveedores externos operan según cláusulas estrechas de hardware asumiendo que otro responde por la estabilidad de la agenda. Cuando expectativas, autoridad de riesgo y rutas de escalado quedan sin escribir, los canales paralelos personales reemplazan a los flujos oficiales y nadie puede explicar quién aceptó el riesgo tras un incidente.

Establecer una gobernanza clara de relaciones resuelve tres problemas a la vez:
1. **Elimina canales paralelos de soporte**: Todos los incidentes y cambios fluyen por vías de servicio registradas para que las interrupciones recurrentes se conviertan en datos de tendencia visibles y no en favores privados.
2. **Vincula la aceptación del riesgo a una responsabilidad nominativa**: Cada vez que un cambio de fin de semana o una solución temporal introduce riesgo operativo o de cumplimiento, un único rol responsable aprueba y firma la decisión.
3. **Separa la entrega del suministrador de la propiedad del resultado**: Los vendedores externos responden por sus entregables contratados, mientras que el proveedor interno responde por ensamblar una experiencia de agenda clínica segura y fiable.

## Roles principales de partes interesadas y límites de decisión

Una misma persona puede desempeñar más de un papel en una clínica pequeña, pero dejar por escrito **qué rol** tiene autoridad para cada acción evita decisiones sin trazabilidad:

| Rol de parte interesada | Deber principal en la relación | Límite de autoridad | Confusión frecuente que debe evitarse |
|---|---|---|---|
| **Consumidor del servicio** | Usa el servicio, aporta entradas operativas y juzga resultados logrados | Informa sobre experiencia e impacto en resultados | Suponer que todo consumidor tiene también firma presupuestaria |
| **Proveedor del servicio** | Construye, opera y soporta las capacidades del servicio | Entrega conforme a ofertas y niveles de servicio acordados | Suponer que los técnicos pueden aceptar unilateralmente riesgo clínico |
| **Suministrador** | Aporta hardware, software o soporte especialista bajo contrato | Ejecuta entregables contractuales definidos e informa defectos | Tratar a un vendedor contratado como propietario del resultado integral |
| **Patrocinador (Sponsor)** | Autoriza el presupuesto e impulsa la inversión estratégica a nivel directivo | Aprueba financiación y alcance estratégico | Esperar que el patrocinador ejecutivo gestione el riesgo operativo diario |
| **Propietario del servicio (Service Owner)** | Asume responsabilidad integral por resultado y riesgo operativo de un servicio concreto | Acepta soluciones temporales operativas y autoriza compromisos de riesgo | Dejar que la aceptación de riesgo se diluya en chats informales |
| **Rol de relación de negocio** | Traduce entre restricciones del proveedor y prioridades del consumidor | Facilita revisiones de servicio, alineación de demanda y planes conjuntos de mejora | Convertir las revisiones en sesiones unilaterales de defensa de SLA |

## Gestionar activamente intereses divergentes

Las distintas partes interesadas optimizan naturalmente aspectos diferentes: los proveedores cuidan el esfuerzo operativo y la estabilidad, los consumidores impulsan resultados más rápidos y menor fricción, y los patrocinadores protegen el retorno de la inversión. Esos intereses coinciden en parte, aunque rara vez se alinean por sí solos.

Una **gestión activa de relaciones** saca a la luz las tensiones a tiempo mediante:
- **Revisiones de servicio breves y recurrentes** que analizan evidencias compartidas de resultado en lugar de ceremonias contractuales anuales.
- **Registros explícitos de aceptación de riesgo** que nombran al Propietario del servicio que aprobó una solución temporal o ventana de cambio en fin de semana.
- **Registros de relación publicados** actualizados cada vez que cambia el alcance clínico, un contrato de proveedor o un contacto clave, poniendo fin a «versiones privadas de la verdad».

```text
Mapa consolidado de roles del servicio de programación clínica:
- Servicio: entorno de trabajo clínico y soporte de programación de pacientes
- Consumidores: personal de clínicas regionales y responsables de consultorios
- Proveedor: organización consolidada de servicios de TI del hospital
- Proveedores: operador de red y proveedor de estaciones médicas
- Patrocinador: director de operaciones (autoriza la financiación anual)
- Responsable del servicio: responsable de Sistemas Clínicos (única autoridad para aceptar el riesgo operativo del cambio)
- Frecuencia de revisión: revisión compartida de resultados cada dos semanas y aprobaciones de cambios de fin de semana registradas
```

### Auditar el mapa de roles tras la fusión antes del siguiente cambio en fin de semana

Para comprobar que el mapa de roles funciona bajo presión real en lugar de quedar como un organigrama en la pared, el director de servicio ejecuta tres comprobaciones operativas antes de la siguiente ventana programada de mantenimiento de base de datos:

1. **Comprobación de cumplimiento de canales**: Revise las dos últimas semanas de tickets de las clínicas y confirme que las peticiones de superusuarios entraron por el centro de servicio y no al teléfono móvil del técnico local. Cualquier solicitud por canal paralelo se registra retroactivamente y se orienta al ingreso estándar.
2. **Trazabilidad de cambio y firma de riesgo**: Inspeccione el próximo ticket de mantenimiento en fin de semana para verificar que conste el impacto en citas del lunes por la mañana, el tiempo de reversión y la firma de aceptación de riesgo operativo por el **Propietario de Sistemas Clínicos** (no por un técnico ni por un representante de proveedor).
3. **Alineación de límites con suministradores**: Confirme que el fabricante de estaciones médicas y el operador de red disponen de contactos escritos de escalado y expectativas de respuesta ligadas al orden del día quincenal, eliminando excusas ambiguas de «retraso contractual».

Cuando el director de operaciones (patrocinador), gerentes de clínica (consumidores), Propietario de Sistemas Clínicos (responsabilidad del proveedor) y vendedores (suministradores) actúan dentro de su autoridad definida, el mantenimiento de fin de semana deja de generar sorpresas el lunes.

### Evitar los tres fallos relacionales más frecuentes tras una fusión

Las organizaciones de servicio fusionadas rara vez fallan por falta de capacidad técnica; fallan cuando los hábitos informales heredados chocan con la nueva gobernanza compartida. Tres salvaguardas prácticas cierran esas brechas de inmediato:
- **Retirar con transparencia las vías directas a técnicos**: Combine una sesión informativa de 15 minutos en clínicas con un formulario urgente de un solo clic para que los superusuarios reciban ayuda oficial más rápido que llamando a móviles personales.
- **Exigir registros visibles de traspaso a suministradores**: Requiera que el proveedor de estaciones y el operador de red anoten cada marca de despacho y estado de defecto dentro del sistema compartido de tickets en lugar de usar hilos privados de correo.
- **Publicar una matriz de autoridad de una página**: Indique con claridad qué cambios puede aplicar un técnico bajo criterios estándar preaprobados frente a qué compromisos de riesgo operativo exigen firma escrita del Propietario del servicio.

### Diferenciar opciones similares del examen en itil-1.5

Las preguntas sobre relaciones de servicio comprueban si usted atribuye la autoridad al rol exacto de ITIL que la ostenta:
- Asigne **autorización presupuestaria y patrocinio estratégico** al **Patrocinador**, **uso diario y reporte de resultados** a los **Consumidores**, y **entrega de componentes contratados** a los **Suministradores**.
- Asigne la **responsabilidad integral del resultado y aceptación de riesgo operativo** (por soluciones temporales o cambios arriesgados) al **Propietario del servicio** designado, nunca a un vendedor externo ni a un técnico de primera línea.
- Elija **revisiones regulares de servicio basadas en evidencias** y **registros de relación documentados** frente a confianza informal, favores del técnico preferido o controles contractuales únicamente anuales.

:::predict Anticipe antes de comprobar: durante una incidencia un viernes por la tarde, un proveedor externo de estaciones de trabajo propone una solución temporal que omite el registro habitual de auditoría hasta el lunes por la mañana. ¿Puede el gestor de cuenta del proveedor autorizar esa solución temporal en nombre del hospital?
**No.** El suministrador puede proponer opciones y explicar el impacto técnico, pero **únicamente el Propietario del servicio interno responsable** (con consulta clínica o de gobernanza cuando proceda) posee autoridad para aceptar riesgo operativo y de cumplimiento en nombre del consumidor.
:::

:::warning Patrones de fallo en la gobernanza de relaciones
- **Apoyarse en canales traseros del «técnico favorito»**: los favores informales destruyen la visibilidad, vacían los datos de tendencia y dejan cero rastro de auditoría cuando algo falla.
- **Dejar anónima la aceptación de riesgo**: los cambios en fin de semana y las soluciones temporales deben nombrar al rol responsable que aceptó el impacto en el consumidor.
- **Confundir entregables de suministrador con propiedad del servicio**: los elementos contratados apoyan el servicio, mientras que el proveedor interno responde por el resultado ensamblado.
- **Celebrar revisiones solo anuales**: esperar doce meses para contrastar expectativas permite que desalineaciones silenciosas se conviertan en disputas formales.
:::

:::exam-lens Puntos de control del objetivo itil-1.5 de ITIL Foundation (Version 5)
- Identifique los **roles exactos de partes interesadas** presentes en el escenario (consumidor, proveedor, suministrador, patrocinador, propietario del servicio, rol de relación de negocio) antes de seleccionar una acción.
- Asigne la **aceptación de riesgo operativo** para cambios y soluciones temporales al **Propietario del servicio** designado, nunca a un contacto informal ni a un suministrador externo.
- Prefiera **revisiones de servicio activas y regulares** respaldadas por registros compartidos frente a supuestos tácitos o rituales contractuales anuales.
:::
