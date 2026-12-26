---
id: sap-l-1.1
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.1
lang: es
title: 'Diseño de arquitecturas pensadas para la nube: principios y Well-Architected Framework'
summary: El diseño en la nube sustituye la capacidad fija para picos por capacidad elástica que sigue la demanda. Los niveles sin estado, las
  comprobaciones de estado y varias Availability Zones hacen soportable el fallo de un componente. Los pilares de Well-Architected estructuran
  la revisión en operaciones, seguridad, confiablidad, rendimiento, coste y sostenibilidad. Las copias de seguridad solo cuentan cuando una restauración
  se ha probado y cronometrado. Infrastructure as code convierte la reconstrucción en una segunda Region en un procedimiento, no en un proyecto.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
  title: AWS Well-Architected Framework (AWS)
  checked: 2026-12-10
  expect:
  - well-architected framework
- url: https://docs.aws.amazon.com/aws-certification/latest/solutions-architect-professional-03/solutions-architect-professional-03.html
  title: AWS Certified Solutions Architect Professional (SAP-C03) exam guide (AWS)
  checked: 2026-12-10
  expect:
  - aws certified solutions architect
  - sap-c03
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/Welcome.html
  title: What is CloudFormation (AWS)
  checked: 2026-12-10
  expect:
  - cloudformation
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
Un grupo minorista ejecuta un portal de clientes en dos servidores físicos en una oficina. En cada promoción de diciembre el sitio se ralentiza hasta casi detenerse, un único fallo de disco dejó el catálogo fuera de servicio un día, y el equipo compra hardware nuevo en febrero que luego permanece inactivo diez meses. La dirección pide un diseño en la nube que atienda el tráfico máximo sin capacidad permanente excedente, que sobreviva al fallo de un componente sin un incidente con pérdida de datos, y que pueda reconstruirse en una segunda Region si la primera queda no disponible. Usted necesita explicar qué principios de diseño impulsan esos resultados y cómo revisar el resultado.
:::

## Lo que necesita saber

### Los principios de la nube sustituyen las suposiciones de servidor

El diseño tradicional parte de capacidad fija: se estima la carga máxima, se compran servidores para ese pico y se acepta el desperdicio en periodos tranquilos. El diseño en la nube parte de señales de demanda. La capacidad de cómputo, almacenamiento y red puede solicitarse en minutos, liberarse cuando queda inactiva y repartirse entre Availability Zones para que el fallo de una instalación no se convierta en una interrupción de la aplicación. Los seis principios de diseño de Well-Architected que más importan aquí son dejar de adivinar la capacidad, probar en producción a pequeña escala, automatizar para que el cambio sea rutina, permitir arquitecturas evolutivas mediante acoplamiento débil, protegerse con planes de continuidad ensayados y perfilar antes de optimizar. Cada principio responde a un modo de fallo del escenario: adivinar la capacidad creó los servidores inactivos, el cambio manual ralentizó la recuperación y un solo disco definió el radio de impacto.

Un segundo conjunto de hábitos separa lo nativo de la nube de lo simplemente alojado en la nube. La infraestructura se define en código para poder recrear un entorno completo de forma idéntica. Los datos se tratan como un activo con ciclo de vida, clasificación y decisiones de replicación, no como archivos en un disco local. La seguridad se incorpora en las decisiones de identidad, red y cifrado en tiempo de diseño, en lugar de añadirse después como compra de cortafuegos. Las cargas de trabajo son observables desde el inicio, con métricas, registros y trazas emitidos desde el primer día. Nada de esto exige reescribir la lógica de negocio el primer día. Una carga con lift and shift puede adoptar balanceo de carga administrado, colocación Multi AZ de datos y escalado automático manteniendo el mismo código de aplicación. El examen espera que se reconozca esa distinción: trasladar un servidor sin cambios es un paso de migración; diseñar para elasticidad y tolerancia a fallos es el objetivo de arquitectura.

### Well-Architected Framework como herramienta de revisión

AWS Well-Architected Framework organiza la revisión de diseño en pilares: Operational Excellence, Security, Reliability, Performance Efficiency, Cost Optimization y Sustainability. Operational Excellence cubre ejecutar y supervisar sistemas, hacer cambios pequeños y reversibles y aprender de los fallos. Security cubre proteger datos, sistemas y activos mediante identidad, detección, protección de infraestructura y protección de datos. Reliability cubre recuperarse de fallos, escalar horizontalmente y dejar de adivinar capacidad. Performance Efficiency cubre usar los recursos adecuados, llegar a escala global en minutos, usar opciones sin servidor cuando encajan y experimentar pronto. Cost Optimization cubre gastar con sensatez ajustando la oferta a la demanda y analizando el coste por unidad de negocio. Sustainability cubre utilización, servicios administrados y decisiones sobre vida útil del hardware.

Use el marco como lista de comprobación durante el diseño, no como puntuación que perseguir. Para cada pilar, nombre la pregunta de diseño, el mecanismo de AWS que la responde y la evidencia que inspeccionará. Para el portal minorista, Reliability pregunta cómo se recupera el diseño del fallo de infraestructura y del fallo de sistema distribuido. Los mecanismos son varias Availability Zones, comprobaciones de estado que retiran una instancia fallida, sustitución automática de instancias y procedimientos de restauración probados. Performance Efficiency pregunta cómo se atiende la carga: un grupo de Auto Scaling tras un balanceador de carga, una red de distribución de contenido para los activos estáticos del catálogo y capacidad de lectura en una base de datos administrada. Cost Optimization pregunta qué ocurre con el coste cuando el tráfico cae tras la promoción: la capacidad se contrae automáticamente. Sustainability sigue el mismo punto de utilización, con menos hardware inactivo que alimentar y sustituir.

### Diseñar para el fallo y para el cambio

La arquitectura en la nube supone que los componentes fallan. Un disco, una Availability Zone, un despliegue o una Region pueden quedar no disponibles, así que el diseño decide de antemano qué hace el sistema a continuación. Los niveles de aplicación sin estado pueden sustituirse libremente porque cualquier instancia puede atender cualquier solicitud. Los datos con estado se replican mediante un servicio administrado, se copian con una programación con restauraciones probadas, o ambas cosas. Los despliegues son pequeños y reversibles porque un cambio grande mezcla muchas causas de fallo en un solo incidente. Los feature flags y la separación de entornos permiten probar un cambio en una porción del tráfico antes de liberarlo por completo. Este es el sentido práctico de diseñar para el fallo: la ruta de fallo se diseña, se ejercita y se supervisa, no se improvisa durante una interrupción.

Quedan compromisos, y el examen los evalúa. Los diseños Multi Region activos mejoran el tiempo de recuperación, pero añaden coste de replicación de datos, decisiones de consistencia y complejidad operativa. Los servicios sin servidor eliminan la gestión de capacidad, pero introducen límites de concurrencia, comportamiento de arranque en frío y nuevas formas de coste con tasas altas de solicitudes. Las bases de datos administradas reducen el trabajo operativo, pero limitan cierta personalización frente a instancias autogestionadas. Una buena respuesta nombra la restricción que impone la decisión: objetivos de tiempo y punto de recuperación, presupuesto de latencia, necesidades de consistencia de datos, habilidades del equipo o techo de coste. Evite respuestas que añaden una segunda Region, una segunda base de datos o una cola a cada escenario por defecto. Añada el mecanismo que exige el requisito indicado y exponga qué cuesta en complejidad.

## Cómo funciona en la práctica

Trabaje el rediseño del portal como registro de revisión. El bloque de comandos enumera la vista de carga de trabajo de Well-Architected que crearía para la revisión, seguida de notas de diseño que emparejan cada requisito con su mecanismo.

```bash
aws wellarchitected list-workloads --region us-east-1
aws wellarchitected get-workload --workload-id retail-portal-review --region us-east-1
```

Paso 1: nombre los requisitos como objetivos, no como productos. El tráfico máximo debe atenderse sin aprovisionamiento manual, el fallo de una sola instancia o disco no debe detener el catálogo, y la recuperación en una segunda Region debe ser un procedimiento ensayado con objetivos acordados de tiempo y punto de recuperación.

Paso 2: coloque el nivel de aplicación sin estado tras un balanceador de carga en un grupo de Auto Scaling que abarque al menos dos Availability Zones. Las comprobaciones de estado retiran una instancia fallida y el grupo lanza un reemplazo. Los activos estáticos del catálogo pasan a una red de distribución de contenido para que la capacidad de origen atienda solo solicitudes dinámicas.

Paso 3: coloque los datos relacionales en un servicio administrado con copias automáticas y una opción Multi AZ para la base de datos de producción. Pruebe la restauración en una cuenta aislada antes de la promoción, porque una copia no probada es solo un ajuste de retención. Defina la infraestructura en plantillas para poder reconstruir el entorno del portal en la segunda Region desde el mismo código.

Paso 4: revise el diseño pilar por pilar y registre un elemento de evidencia por pilar: alarmas para el pilar operativo, ajustes de identidad y cifrado para seguridad, pruebas de fallo para confiablidad, resultados de prueba de carga para rendimiento y una previsión de coste por mil pedidos para coste. La revisión termina con riesgos residuales explícitos, como el retardo de replicación si después se exige un diseño activo entre Regions.

### Comparación

| Requisito | Mecanismo de diseño | Evidencia que debe inspeccionar |
| --- | --- | --- |
| Atender picos elásticamente | Grupo de Auto Scaling con seguimiento de objetivo tras un balanceador de carga | Actividad de escalado y tiempo de respuesta durante la prueba de carga |
| Sobrevivir al fallo de un componente | Dos o más Availability Zones con comprobaciones de estado | Tiempo de sustitución de instancia tras una terminación forzada |
| Recuperar datos tras una pérdida | Copias administradas más procedimiento de restauración probado | Duración de la restauración en una cuenta aislada |
| Reconstruir en una segunda Region | Infrastructure as code con plantillas regionales | Tiempo de despliegue de la plantilla y resultado de la prueba de humo |
| Evitar el coste de capacidad inactiva | Capacidad que se contrae tras el pico | Coste por unidad de negocio en semanas tranquilas y de pico |

### Revisión resuelta: separar el pico estacional del objetivo de recuperación

La desaceleración de diciembre y los servidores inactivos durante todo el año de la tienda minorista señalan dos requisitos de diseño distintos. El escalado atiende el aumento previsible, pero por sí solo no hace inocua una falla de disco ni crea una ruta de recuperación en otra Region. Registra un objetivo para el tiempo de respuesta durante el pico y otro objetivo de recuperación para el catálogo y sus datos. Después, prueba el diseño con evidencia de fallas: una comprobación de estado debe retirar una instancia de aplicación que no esté sana, la capacidad de reemplazo debe iniciarse en otra Availability Zone y una copia restaurada de la base de datos debe poder usarse en un entorno de recuperación aislado. Para el asunto estacional, compara la actividad de escalado y la latencia en el pico medido con la capacidad y el costo de febrero. Un diseño que supera la prueba del pico pero mantiene capacidad fija todo el año no cumple el requisito de costo. Una copia de seguridad que existe pero nunca se ha restaurado no demuestra que sea posible recuperarse. Por eso, la revisión debe vincular la disponibilidad, la evidencia de restauración y las mediciones de costo con el ticket original, en vez de aceptar un diagrama como prueba.

:::predict El tráfico de diciembre multiplica varias veces el nivel de febrero, y la única base de datos del catálogo está en un disco de la oficina. ¿Qué evidencia debe exigir la revisión del diseño antes de considerar que la propuesta es resiliente y elástica?
Exige una prueba de carga que demuestre que la capa de aplicación se escala entre varias Availability Zones y mantiene el tiempo de respuesta dentro del objetivo acordado. Añade una prueba de restauración desde copias de seguridad administradas y un procedimiento documentado para reconstruir en una segunda Region, con una prueba rápida del catálogo completada con éxito. Compara la capacidad y el costo de los períodos de máxima y baja actividad para confirmar que la capacidad se reduce después de la promoción.
:::

:::warning Errores comunes
- Diseñar para la carga media y comprar capacidad de pico de forma permanente, lo que recrea el problema del servidor inactivo en la nube.
- Tratar una programación de copias como prueba de recuperabilidad sin realizar nunca una restauración.
- Añadir una cola, una segunda Region o una reescritura sin servidor a cada problema, aun cuando el requisito es una simple colocación Multi AZ.
- Revisar solo el pilar Reliability e ignorar Operational Excellence, así nadie es responsable de alarmas, control de cambios ni aprendizaje de incidentes.
- Suponer que un servicio administrado elimina la necesidad de comprobaciones de estado, límites de capacidad y alarmas de coste.
:::

:::exam-lens Enfoque del examen
- Explique cómo dejar de adivinar capacidad más la automatización cambia un diseño para tráfico máximo.
- Asigne cada requisito al pilar responsable y nombre el mecanismo y la evidencia.
- Distinga un servidor alojado en la nube de una arquitectura diseñada para la nube.
- Indique las consecuencias en tiempo y punto de recuperación cuando se propone una segunda Region.
- Elija el mecanismo menos complejo que cumpla el objetivo indicado.
:::

## Resumen

- El diseño en la nube sustituye la capacidad fija para picos por capacidad elástica que sigue la demanda.
- Los niveles sin estado, las comprobaciones de estado y varias Availability Zones hacen soportable el fallo de un componente.
- Los pilares de Well-Architected estructuran la revisión en operaciones, seguridad, confiablidad, rendimiento, coste y sostenibilidad.
- Las copias de seguridad solo cuentan cuando una restauración se ha probado y cronometrado.
- Infrastructure as code convierte la reconstrucción en una segunda Region en un procedimiento, no en un proyecto.
