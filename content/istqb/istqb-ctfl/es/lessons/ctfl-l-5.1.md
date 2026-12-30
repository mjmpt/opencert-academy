---
id: ctfl-l-5.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.1]
lang: es
title: "Planificación de pruebas, contribuciones en iteraciones y criterios de entrada o salida"
summary: "Estructurar un plan de prueba abarcando alcance, cronograma, riesgos y enfoque; explicar cómo los evaluadores aportan valor durante la planificación de entregas e iteraciones; y contrastar los criterios de entrada (Definición de Preparado) con los criterios de salida (Definición de Terminado)."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Managing The Test Activities"]
  - url: https://scrumguides.org/scrum-guide.html
    title: "The Scrum Guide"
    checked: '2026-12-30'
    expect: ["Definition of Done", "Product Backlog", "Increment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Disputa sobre la preparación para el lanzamiento en un operador de transporte regional
Un operador de trenes suburbanos planifica una actualización trimestral de su aplicación móvil de boletos, añadiendo el tope de tarifa por pago sin contacto y la validación de boletos sin conexión. Tres semanas antes de la transición programada, el líder de desarrollo declara completado el congelamiento de funcionalidades y solicita a QA la aprobación para el lanzamiento a producción. El líder de pruebas se niega y señala que el hardware validador de tarifas de preproducción llegó solo dos días antes, tres historias principales de la API aún carecen de criterios de aceptación acordados y la automatización de regresión para la sincronización sin conexión todavía no se ha ejecutado. Ambos equipos trabajaron con intensidad, pero ninguno compartió un plan escrito que definiera qué debía cumplirse antes de iniciar las pruebas o antes de dar por terminadas las pruebas de la entrega.
:::

## Por qué existe un plan de prueba antes de iniciar la ejecución

Un **plan de prueba** recoge los objetivos de prueba, los recursos disponibles, el cronograma, los riesgos y el enfoque general para un proyecto o entrega de pruebas. Ponerlo por escrito obliga al equipo a afrontar preguntas prácticas incómodas de manera temprana, cuando aún hay tiempo para contratar especialistas, aprovisionar hardware, negociar alcance o ajustar hitos.

En ISTQB CTFL v4.0 (objetivo de aprendizaje FL-5.1.1, K2), un plan de prueba cumple cuatro propósitos principales:

1. **Registra los medios y el cronograma para alcanzar los objetivos de prueba.** En lugar de depender de acuerdos verbales informales, el equipo documenta qué actividades se ejecutan en cada fase, quién es responsable de ellas y cuándo deben estar listos los entornos o los datos.
2. **Demuestra que las pruebas se alinean con la política y la estrategia.** Las organizaciones suelen mantener una política de prueba de alto nivel y una estrategia de prueba transversal a varios productos. Un plan de prueba de proyecto muestra cómo esta iniciativa concreta sigue esos estándares, o bien documenta y justifica explícitamente cualquier desviación (por ejemplo, omitir una matriz formal de compatibilidad porque la aplicación apunta únicamente a una revisión de hardware de quiosco).
3. **Coordina las expectativas entre las partes interesadas.** Gerentes de producto, desarrolladores, responsables de cumplimiento, ingenieros de operaciones y proveedores externos interpretan "probado" de maneras distintas, a menos que el plan traduzca los objetivos de prueba en entregables concretos, hitos y cadencias de informe.
4. **Verifica que las actividades de prueba puedan satisfacer los criterios acordados.** Al vincular directamente los niveles de prueba planificados, los objetivos de cobertura y el personal con los criterios de entrada y salida, el plan ofrece una comprobación realista sobre si el cronograma realmente respalda el nivel de calidad esperado.

Nótese que el *proceso* de crear el plan suele aportar tanto valor como el documento terminado. En un programa en cascada, el plan de prueba puede ser un único documento con línea base que sigue una plantilla alineada con ISO/IEC/IEEE 29119-3. En un equipo de entrega ágil, la planificación es más ligera y continua: partes del plan viven en una wiki compartida, un tablero de entregas o la configuración de un pipeline de CI, actualizándose conforme el equipo aprende más sobre el producto y sus riesgos. De cualquier manera, el razonamiento detrás del plan no puede omitirse.

## Anatomía de un plan de prueba completo

Aunque los equipos adaptan la profundidad y el formato según el contexto, un plan de prueba completo suele abordar siete áreas. Usar estas áreas como lista de verificación evita puntos ciegos, como presupuestar horas de ejecución de pruebas olvidando el tiempo de anonimización de datos de prueba o de renovación de entornos.

| Sección del plan de prueba | Preguntas que responde | Ejemplo concreto (aplicación móvil de boletos) |
|---|---|---|
| **Contexto de las pruebas** | ¿Qué está dentro y fuera del alcance, cuáles son los objetivos de prueba y qué sirve como base de prueba? | Dentro del alcance: tope de tarifa sin contacto y validación QR sin conexión; fuera del alcance: firmware de los torniquetes de estación; base de prueba: especificación tarifaria v3.2 y notas de PCI DSS. |
| **Supuestos y restricciones** | ¿Qué debe cumplirse para que el plan funcione y qué límites estrictos restringen la ejecución? | Se supone que los terminales validadores de preproducción replican el firmware de producción; restricción de una ventana de seis semanas antes del cambio de horario de otoño. |
| **Partes interesadas** | ¿Quién participa, qué roles desempeña y se requiere capacitación o contratación? | Nombra al líder de QA, ingenieros iOS/Android, arquitecto de seguridad de transporte y dos evaluadores externos de accesibilidad que requieren capacitación en lectores de pantalla. |
| **Comunicación** | ¿Con qué frecuencia circula el estado, por qué canales y con qué plantillas? | Triaje diario de defectos a las 09:30 por chat, tablero de CI automatizado para ejecuciones de humo y resumen semanal de progreso por correo a los directores de operaciones. |
| **Registro de riesgos** | ¿Qué riesgos de producto y riesgos de proyecto amenazan la calidad, el cronograma o el cumplimiento? | Riesgo de producto: cobrar doble a los pasajeros tras una pérdida de señal celular; riesgo de proyecto: entrega tardía de tarjetas NFC certificadas por parte del proveedor. |
| **Enfoque de prueba** | ¿Qué niveles, tipos, técnicas, entregables, nivel de independencia, criterios de entrada/salida, métricas, datos de prueba y entornos se requieren? | Verificaciones de contratos de API en CI, partición de equivalencia y análisis de valores límite en topes tarifarios, prueba de penetración independiente y perfiles sintéticos de pasajeros. |
| **Presupuesto y cronograma** | ¿Cuánto esfuerzo y dinero se asignan y cuándo ocurren los hitos clave? | 480 horas de evaluador, cuota de $14,000 en granja de dispositivos en la nube y ventana de UAT fijada del 12 al 19 de octubre. |

La sección de **enfoque de prueba** es el núcleo operativo del plan. Conecta la estrategia de prueba organizacional (lineamientos generales sobre automatización, independencia y herramientas) con los riesgos específicos de la entrega actual. También es el lugar exacto para indicar las **desviaciones** respecto de la política o estrategia de prueba, junto con quién las aprobó.

:::predict Imagine que un equipo decide guardar su plan de prueba como una página breve y viva en Confluence en lugar de un PDF firmado de 40 páginas. ¿Sigue calificando como un plan de prueba válido según CTFL v4.0?
Sí. Un plan de prueba se define por su contenido y propósito, no por su formato de archivo ni su extensión en páginas. Mientras recoja objetivos, alcance, enfoque, riesgos, criterios, roles, comunicación y cronograma, un documento ligero y vivo (o un tablero estructurado vinculado a configuraciones de CI) funciona bien en contextos iterativos y de DevOps.
:::

## Cómo los evaluadores aportan valor durante la planificación de entregas e iteraciones

En los SDLC iterativos y ágiles, la planificación ocurre en dos horizontes anidados (FL-5.1.2, K1): la **planificación de entregas** (release planning) mira varias iteraciones hacia adelante hacia un incremento de producto desplegable o un hito importante, mientras que la **planificación de iteraciones** (iteration planning) se concentra estrechamente en lo que el equipo se comprometerá a entregar dentro de un único sprint o iteración próxima.

Los evaluadores nunca deberían esperar a que termine la planificación para recibir una lista de tickets. Esperar convierte a las pruebas en un cuello de botella y oculta la ambigüedad hasta que el código ya existe. Llevar la experiencia en pruebas directamente a ambos horizontes desplaza la prevención de defectos hacia la izquierda:

- **Durante la planificación de entregas**, los evaluadores ayudan a dar forma al backlog de producto con historias de usuario claras y comprobables y criterios de aceptación concretos. Colaboran con propietarios de producto y arquitectos para detectar tempranamente riesgos de producto y riesgos de proyecto de alto nivel, aportan estimaciones de esfuerzo para el trabajo de pruebas asociado a los próximos elementos del backlog, ayudan a definir el enfoque de prueba general de la entrega y trazan actividades de prueba transversales a varias iteraciones, como líneas base de rendimiento, revisiones de seguridad o aprobaciones regulatorias.
- **Durante la planificación de iteraciones**, los evaluadores examinan cada historia individual con mucho mayor detalle. Realizan un análisis de riesgos minucioso sobre cada historia candidata, cuestionan redacciones no comprobables (como "pago rápido" o "mensajes de error intuitivos"), descomponen las historias en tareas explícitas de ingeniería y pruebas (preparación de datos, comprobaciones automatizadas, cartas exploratorias, auditorías de accesibilidad), estiman el esfuerzo de prueba de cada tarea y aclaran requisitos tanto funcionales como no funcionales antes de comenzar a codificar.

Considere la historia del tope de tarifa de la aplicación de trenes suburbanos. Durante la planificación de entregas, el evaluador pregunta si los topes diarios se reinician a la medianoche hora local o a las 03:00 en el cambio de día de servicio de transporte. Responder esa pregunta en el horizonte de entrega evita un retrabajo arquitectónico tres sprints más tarde. Durante la planificación de iteraciones, el evaluador divide esa historia en tareas concretas: escribir pruebas unitarias y de límite alrededor de las 02:59:59 y 03:00:00, preparar secuencias sintéticas de validaciones que crucen transiciones de horario de verano y verificar la conciliación de sincronización sin conexión cuando dos registros llegan fuera de orden.

## Criterios de entrada y criterios de salida: control de calidad en ambos extremos

Cada nivel y actividad de prueba funciona mejor cuando está delimitado por **criterios de entrada** y **criterios de salida** explícitos (FL-5.1.3, K2). Los criterios de entrada establecen las condiciones previas necesarias para comenzar una actividad de manera responsable; los criterios de salida establecen las condiciones que deben cumplirse antes de declarar esa actividad completada.

| Dimensión | Criterios de entrada | Criterios de salida |
|---|---|---|
| **Pregunta central** | ¿Estamos listos para iniciar esta actividad de prueba sin desperdiciar esfuerzo? | ¿Hemos reunido suficiente evidencia para finalizar esta actividad de prueba de forma responsable? |
| **Equivalente ágil** | **Definición de Preparado (DoR)** aplicada a las historias de usuario que ingresan a desarrollo o pruebas | **Definición de Terminado (DoD)** que define estándares objetivos de calidad para un incremento liberable |
| **Enfoque** | Preparación de insumos, personas, herramientas, datos, entornos y estabilidad base de la compilación | Exhaustividad de las pruebas, nivel de riesgo residual, estado de defectos y finalización de entregables |
| **Ejemplos típicos** | Requisitos o historias comprobables aprobadas; entorno de prueba aprovisionado; datos de prueba anonimizados cargados; suite de pruebas de humo en verde; casos de prueba revisados | Cobertura objetivo de requisitos o código alcanzada; cero defectos críticos abiertos; todas las revisiones estáticas planificadas completadas; suite de regresión automatizada y aprobada; todos los defectos encontrados registrados |
| **Consecuencia si se ignoran** | El trabajo se bloquea con frecuencia, los defectos se acumulan en retrabajo, las pruebas cuestan más y el cronograma se retrasa de forma impredecible | El riesgo no verificado se filtra al siguiente nivel de prueba o a los clientes en producción, provocando correcciones urgentes o interrupciones costosas |

Los equipos suelen redactar los criterios de salida utilizando dos estilos complementarios:

- **Medidas de exhaustividad:** siguen umbrales numéricos, como cobertura de sentencias o ramas alcanzada, densidad de defectos por debajo de un límite objetivo, máximo permitido de defectos sin resolver por severidad o porcentaje de casos de prueba fallidos resueltos.
- **Criterios binarios (sí o no):** siguen puntos de verificación inequívocos, como si se ejecutó cada caso de prueba planificado, si se realizaron las revisiones estáticas, si todas las anomalías descubiertas quedaron registradas en el gestor de defectos o si las comprobaciones automatizadas de regresión pasaron dentro de CI.

Conviene recordar una regla sutil del programa de estudios CTFL: **quedarse sin tiempo o presupuesto también puede actuar como un criterio de salida válido.** A nadie le agrada detener las pruebas antes de tiempo porque llegó una fecha regulatoria de lanzamiento o se agotaron los fondos. Sin embargo, terminar las pruebas bajo esas condiciones es profesionalmente aceptable *solo* cuando las partes interesadas revisan explícitamente las brechas de cobertura restantes y los defectos sin resolver, comprenden el riesgo residual y aceptan formalmente el riesgo de continuar sin más pruebas.

:::warning Evite tratar la Definición de Preparado como un muro burocrático rígido
En Scrum y marcos iterativos similares, la **Definición de Terminado** es un compromiso formal que protege la calidad del Incremento, mientras que la **Definición de Preparado** es una lista de verificación compartida útil durante el refinamiento del backlog. Si un equipo se niega a colaborar en una historia urgente solo porque una casilla está vacía, los criterios de entrada perjudican el flujo. Use los criterios de entrada para exponer el riesgo y detonar conversaciones rápidas, no para esconderse detrás de reglas de proceso.
:::

## Aplicación de los criterios de entrada y salida a la disputa de la aplicación de transporte

Volver a la disputa del lanzamiento de los trenes suburbanos deja claro el valor práctico de la planificación de pruebas. Si ambos equipos hubieran acordado un plan de prueba de entrega ligero seis semanas antes, habrían aflorado tres hechos de forma automática:

1. **No se cumplían los criterios de entrada para las pruebas de sistema.** La falta de criterios de aceptación en tres historias de la API significaba que la base de prueba estaba incompleta, y la entrega tardía del hardware validador NFC dejaba en rojo la condición previa del entorno. En lugar de fingir que las pruebas iban "según el plan", el equipo habría levantado un riesgo de proyecto de inmediato.
2. **Los criterios de salida distinguían claramente la finalización de pruebas del congelamiento de código.** Que desarrollo completara el congelamiento de código cumple una condición de *entrada* para las pruebas de regresión del sistema, no una condición de *salida* para el lanzamiento a producción.
3. **Las partes interesadas tienen la decisión sobre el riesgo.** Si la dirección insiste en mantener la fecha de transición pese a la regresión incompleta de sincronización sin conexión, el líder de pruebas registra los criterios de salida no cumplidos, cuantifica el riesgo de cobro doble a pasajeros y solicita al propietario del producto y al director de operaciones que pospongan el lanzamiento o firmen explícitamente la aceptación de ese riesgo residual.

:::exam-lens Cómo evalúa CTFL v4.0 las secciones 5.1.1 a 5.1.3
Espere preguntas de escenario que pidan identificar en qué sección de un plan de prueba corresponde un artefacto dado (por ejemplo, las desviaciones de la estrategia de prueba organizacional pertenecen al **enfoque de prueba**, mientras que el retraso de hardware del proveedor corresponde al **registro de riesgos** o a **supuestos y restricciones**). También espere comparaciones K2 que distingan la **planificación de entregas** (horizonte amplio, backlog de producto, enfoque de prueba general) de la **planificación de iteraciones** (un solo sprint, comprobabilidad de historias, desglose en tareas), y que diferencien la **Definición de Preparado** (criterios de entrada) de la **Definición de Terminado** (criterios de salida). Cuando una pregunta plantee si las pruebas pueden detenerse válidamente antes de cumplir el 100% de los criterios de salida, busque la opción que indique que el agotamiento de tiempo o presupuesto puede detenerlas *siempre que las partes interesadas revisen y acepten el riesgo*.
:::
