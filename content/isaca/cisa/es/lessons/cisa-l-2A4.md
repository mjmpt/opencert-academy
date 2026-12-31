---
id: cisa-l-2A4
exam: cisa
lang: es
title: Usar arquitectura empresarial para evaluar alineación y riesgo
summary: Una red regional de salud consolida aplicaciones de pacientes, pero mantiene almacenes de identidad separados, flujos
  de datos duplicados y herramientas locales de informes.
---
:::brief Caso operativo
Una red regional de salud consolida aplicaciones de pacientes. Varias sedes usan almacenes de identidad separados, flujos de datos duplicados y herramientas locales de informes. La auditoría debe evaluar si la arquitectura objetivo respalda metas comerciales y cambios controlados.
:::

## La arquitectura modela cómo la tecnología respalda a la empresa

La arquitectura empresarial describe relaciones entre capacidades de negocio, procesos, información, aplicaciones, tecnología y servicios externos. Ayuda a líderes a entender el entorno actual, planificar un estado objetivo y gestionar la transición. Un modelo arquitectónico sirve cuando informa decisiones. Una colección de diagramas que nadie mantiene no es supervisión eficaz.

La red de salud tiene flujos de datos de pacientes duplicados y almacenes locales de identidad. Estos elementos pueden causar registros inconsistentes, rutas de acceso adicionales y costos de soporte. La auditoría debe determinar si la arquitectura tiene un responsable claro, refleja cómo funcionan realmente los servicios y respalda la meta de acceso confiable a pacientes. También debe examinar si los líderes consideran riesgos y capacidad operativa al aprobar el estado objetivo.

:::brief El diagrama objetivo omite una herramienta local de informes
El diagrama empresarial muestra un portal de pacientes y un servicio central de identidad. El gerente de una clínica explica que el personal usa una herramienta local de informes con una lista de cuentas separada. El auditor debe conciliar el diagrama con inventarios, compras, registros de identidad y flujos de datos. La omisión puede indicar TI no autorizada, gobernanza arquitectónica incompleta o un sistema legítimo que debe agregarse al modelo.
:::

## Compare los estados actual y objetivo

El estado actual muestra lo que existe, incluidos sistemas, interfaces, responsables, almacenes de datos, proveedores y dependencias. El estado objetivo describe las capacidades y relaciones previstas. Un plan de transición explica cómo avanzará la organización de uno a otro. El auditor debe comparar los tres. Si se aprobó el estado objetivo, pero el plan de transición carece de controles de migración, la organización puede saber adónde quiere llegar sin controlar cómo llegar.

Valide la vista del estado actual. Compare registros de arquitectura con inventarios de activos, diagramas de red, contratos, catálogos de aplicaciones, plataformas de identidad y entrevistas con responsables de servicio. Busque hojas de cálculo no oficiales, herramientas creadas por usuarios, extracciones de datos e integraciones de proveedores. Un modelo puede omitir un componente porque la propiedad no está clara o porque no se considera estratégico. Esas omisiones pueden implicar riesgo.

La arquitectura objetivo debe relacionarse con metas de negocio. Si la meta es acelerar el acceso clínico, identifique sistemas y flujos de datos que lo permiten. Si se busca reducir registros duplicados, determine qué aplicación será autoritativa y cómo se conciliarán los datos locales. Un diagrama tecnológico por sí solo quizá no exprese propiedad de negocio, medidas de servicio ni aceptación de riesgo.

## Evalúe las decisiones de arquitectura

La gobernanza arquitectónica define quién revisa diseños, qué normas aplican, cómo se autorizan excepciones y cómo se registran decisiones. La revisión debe ocurrir en momentos útiles, como aprobación de inversión, diseño, cambios importantes y reevaluación periódica. No todo cambio menor necesita un comité empresarial. La organización debe establecer umbrales basados en riesgo y delegar claramente las decisiones rutinarias.

El auditor puede seleccionar una integración de aplicación importante y rastrear su caso de negocio, revisión de diseño, evaluación de seguridad, propiedad de datos, controles de interfaz, aprobación de implementación y monitoreo operativo. Compruebe que los revisores tenían autoridad y experiencia apropiadas. Determine si una persona autorizada aceptó riesgos pendientes y si la aceptación tiene fecha de revisión.

Las normas de arquitectura pueden abarcar tecnología aprobada, identidad, intercambio de datos, disponibilidad y capacidad de soporte. Una norma solo sirve cuando los equipos la conocen y las excepciones están controladas. Compare sistemas seleccionados con normas pertinentes. Si un diseño se desvía, inspeccione la justificación, salvaguardas compensatorias, responsable, vencimiento y aprobación.

## Examine relaciones entre información y aplicaciones

La arquitectura de datos identifica información importante, fuentes, propiedad, movimiento y uso. La arquitectura de aplicaciones muestra qué sistemas ejecutan funciones empresariales y cómo intercambian información. La arquitectura tecnológica describe plataformas y servicios que alojan aplicaciones. Estas vistas deben conectarse. Un cambio en identidad o almacenamiento de datos puede afectar múltiples aplicaciones y procesos de negocio.

Para registros de pacientes, determine qué sistema es la fuente autoritativa de identidad, información clínica e informes. Rastree cómo se propagan las correcciones por las interfaces. Si dos sistemas pueden actualizar el mismo registro, busque gestión de conflictos, conciliación y propiedad. Si un proveedor aloja un componente, entienda qué puede inspeccionar la red y qué evidencia proporciona el proveedor.

Las interfaces merecen atención especial. Una transferencia de datos puede omitir registros, duplicar transacciones o alterar valores. Identifique origen y destino, frecuencia, manejo de errores, monitoreo y conciliación. Pruebe un evento de interfaz desde el origen hasta el destino. Un diagrama con una conexión no demuestra que la interfaz preserve integridad.

| Vista de arquitectura | Enfoque de auditoría | Evidencia |
| --- | --- | --- |
| Capacidad de negocio | ¿La tecnología respalda el servicio previsto? | Estrategia, mapas de proceso, medidas de servicio |
| Información | ¿Se entienden propiedad, calidad y movimiento? | Catálogo de datos, linaje, registros de conciliación |
| Aplicaciones | ¿Se conocen funciones y dependencias? | Inventario de aplicaciones, mapa de interfaces, contratos |
| Tecnología | ¿Las plataformas tienen soporte y controles? | Normas, configuración, planes de ciclo de vida y capacidad |
| Transición | ¿Se gestionan migraciones y dependencias? | Hoja de ruta, aprobaciones de cambio, pruebas y corte |

## Evalúe ciclo de vida y deuda técnica

Las decisiones de arquitectura crean responsabilidades operativas de largo plazo. Una plataforma puede tener soporte hoy y acercarse al fin de su vida útil. Una solución local puede resolver una necesidad inmediata y aumentar costo y riesgo futuros. La auditoría debe determinar si los líderes entienden deuda técnica, restricciones de soporte, dependencia de proveedores y costos de migración.

Revise planes de ciclo de vida y excepciones. Compruebe si quedan componentes sin soporte, si hay responsables y fechas de migración y si los controles compensatorios son proporcionales. No suponga que una plataforma nueva es automáticamente más segura. Una migración puede causar errores de conversión de datos, brechas de acceso o problemas de disponibilidad. La transición necesita pruebas y planificación de reversión.

La arquitectura también debe considerar resiliencia y concentración. Si muchos servicios críticos dependen de un proveedor de identidad o enlace de red, una falla de esa dependencia puede afectar toda la empresa. Determine si la revisión de arquitectura considera rutas de recuperación y capacidad, además de la entrega de funciones.

## Monitoree la arquitectura en operación

La revisión periódica comprueba si los sistemas y la arquitectura todavía se alinean con los objetivos. Cambios regulatorios, adquisiciones, demanda de servicios, uso de nube, amenazas o contratos de proveedores pueden alterar el diseño adecuado. La revisión debe producir decisiones: mantener, corregir, reemplazar, aislar o aceptar un riesgo documentado.

Use medidas con responsables claros. Algunos ejemplos son sistemas sin dueño responsable, excepciones vencidas, interfaces sin revisión, componentes sin soporte o fuentes de datos duplicadas. Estos indicadores deben validarse y vincularse con acciones. Un tablero de deuda técnica no es gobernanza si los líderes no lo usan para definir prioridades y recursos.

## Revisión práctica de la red de salud

El equipo de auditoría selecciona una integración de identidad de pacientes. Compara diagramas arquitectónicos con inventarios de aplicaciones, contratos de proveedores y configuraciones de identidad reales. Rastrea una actualización de paciente por la aplicación de origen, la interfaz, el almacén central y la herramienta de informes. Comprueba conciliación y manejo de excepciones. También revisa aprobación de diseño, evaluación de privacidad y seguridad, y excepciones locales.

El equipo encuentra que el diagrama objetivo omite una herramienta de informes de clínica y que su lista de cuentas no se sincroniza. El auditor prueba si la herramienta contiene datos de pacientes, quién puede acceder, si se conoce a su responsable y cómo se usan los informes. El hallazgo debe describir la exposición y evidencia específicas. No debe afirmar que todos los artefactos arquitectónicos son incorrectos a partir de una omisión.

## Evalúe dependencias entre áreas empresariales

Las decisiones de arquitectura deben considerar dependencias que cruzan áreas y límites de proveedores. Un servicio clínico puede depender de identidad administrada por un equipo central, capacidad de red provista por una compañía de telecomunicaciones y un componente de coincidencia de pacientes operado por un proveedor. Si cada equipo revisa solo su componente, nadie evalúa el servicio integral. Identifique al responsable del servicio que coordina esas dependencias y determine si contratos, procedimientos operativos y responsabilidades de monitoreo coinciden. El mapa de dependencias debe incluir modos de falla y expectativas de recuperación. Pruebe un ejemplo práctico, como revocar una cuenta comprometida en aplicaciones conectadas. Si un sistema conserva el acceso después de desactivar la identidad central, el hallazgo afecta la arquitectura del servicio y sus controles operativos.

## Comunique conclusiones de arquitectura con claridad

Los informes deben conectar brechas arquitectónicas con objetivos de negocio y riesgo. Indique qué modelo o sistemas se examinaron, cómo se validó el estado actual y qué controles de transición o decisión se probaron. Distinga un diagrama incompleto de una falla de control. Explique qué datos, servicios o dependencias están afectados y qué evidencia demostraría la corrección.

Las recomendaciones pueden mejorar propiedad, conciliación de inventarios, gestión de excepciones, monitoreo de interfaces o planificación del ciclo de vida. Deben ajustarse a la estructura de gobernanza de la organización. Auditoría no debe diseñar cada componente ni asumir responsabilidad por decisiones de arquitectura. La gerencia es responsable del estado objetivo y de la respuesta al riesgo.

## Qué evalúa este objetivo

Busque alineación entre metas comerciales, arquitectura, sistemas, flujos de datos y planes de transición. Pruebe el modelo frente a las operaciones reales. Considere interfaces, propiedad, excepciones y riesgo del ciclo de vida. Un diagrama es una entrada al trabajo de auditoría, no prueba de alineación empresarial.

:::exam-lens Pruebe arquitectura con un servicio real
Elija la respuesta que valida el modelo, rastrea una dependencia o flujo de datos clave y comprueba si las decisiones siguen objetivos y riesgos empresariales. Evite conclusiones basadas solo en un diagrama aprobado o el nombre de un comité.
:::
