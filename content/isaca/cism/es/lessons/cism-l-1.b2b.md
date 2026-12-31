---
id: cism-l-1.b2b
exam: cism
lang: es
title: Gobierne arquitectura en adquisiciones y transiciones
summary: Use decisiones de arquitectura para revelar riesgo heredado, límites objetivo y condiciones de transición.
---
## Trate adquisición como cambio arquitectónico

Una adquisición cambia límites de negocio, tecnología, personal, proveedores, información y autoridad. No se trata solo de conectar redes. Líderes deben saber qué capacidades se combinan, qué servicios siguen separados y cómo gestionar riesgo durante la transición.

Las empresas usan identidades distintas. Una fusión rápida puede crear cuentas compartidas, acceso duplicado o fallas de baja. Ambas quizá dependan del mismo transportista o proveedor sin saber la concentración. Recuperación también puede diferir. Antes de decidir, obtenga vista actual de ambos entornos.

Asigne dueños de arquitectura de las dos organizaciones y patrocinador ejecutivo para resolver decisiones cruzadas. Incluya dueños de proceso, seguridad, identidad, infraestructura, legal, compras y continuidad. El diseño limitado a red pierde información.

## Construya estado actual con hechos

Inventaríe capacidades esenciales y sistemas que las soportan. Identifique identidades, datos, interfaces, proveedores, instalaciones y dependencias de recuperación. Anote dueño y obligaciones. Si el inventario está incompleto, informe la brecha y descubra primero servicios de alto impacto.

Use diagramas con distintos niveles. La vista ejecutiva presenta capacidades y dependencias principales. Arquitectura muestra identidad, flujo y límites de confianza. Operaciones muestra interfaces y secuencia. Cada vista tiene alcance, fecha y dueño. No oculte incertidumbre con un diagrama elegante.

Trace un envío desde pedido hasta almacén, transportista, factura y aviso. Observe dónde cambia identidad, dónde se copia dato y qué sistemas detienen flujo. Así determina integración inicial y qué aislar hasta tener controles.

| Pregunta actual | Evidencia para transición |
| --- | --- |
| ¿Qué identidad es fuente para cada empleado? | Registros y bajas |
| ¿Qué servicio depende de proveedor? | Contratos y arquitectura |
| ¿Dónde se copia dato de envío? | Flujo e inventario |
| ¿Qué recuperación se comparte? | Dependencias y prueba |
| ¿Quién es dueño de excepción? | Derechos y registro de riesgo |

## Defina objetivo y estados intermedios

Arquitectura objetivo indica destino. Estados de transición describen pasos intermedios. El objetivo puede usar identidad común con federación controlada. Durante transición se conservan cuentas locales, límites separados o datos duplicados. Cada estado necesita salvaguarda y condición de salida.

El objetivo no justifica ignorar riesgo temporal. Migración de meses deja sistema antiguo activo. Defina revisión de acceso, aprobación, correlación de registros y escalamiento. Diga cuándo termina y quién aprueba extensión.

Compare opciones. Conexión rápida aporta valor, pero amplía rutas de ataque. Etapas reducen exposición, pero duplican operación. Separación temporal mantiene control y limita intercambio. Presente efecto, costo, riesgo y reversibilidad al patrocinador.

## Gestione identidad y acceso durante integración

Migrar identidad es decisión de negocio y seguridad. Determine equivalencias de usuario y rol, y cuentas por quitar. No fusione solo por nombre o correo similar. Aclare dueño y autoridad.

Use acceso gradual. Empiece con grupo y servicios limitados. Confirme autenticación, permisos, registros y recuperación. Pruebe ingreso, cambio y salida de usuario entre organizaciones. Mantenga reversión ante error o interrupción.

Cuentas antiguas tienen dueño y fecha de revisión. Privilegios se tratan aparte. Trabajadores y proveedores externos pueden tener cuentas en ambos entornos. Alinee vencimiento de contrato con retiro de acceso.

## Gobierne proveedor y resiliencia

Puede surgir concentración oculta: ambas empresas usan mismo alojamiento o identidad con contratos diferentes. Una falla afecta al negocio combinado más que a cada firma. Mapee proveedores críticos, terceros, soporte y supuestos de recuperación.

Los contratos pueden contradecirse: distinto aviso o evidencia. Legal y compras revisan cambios. Negocio decide si términos apoyan arquitectura. Seguridad aconseja riesgo y controles.

Pruebe recuperación combinada. La copia puede depender de identidad en migración. El transportista quizá acepte direcciones antiguas únicamente. Ejercite transacciones y relevos antes de retirar ruta anterior.

## Registre decisiones y disparadores

La decisión documenta contexto, opciones, límites, consecuencias, dueños y aprobación. Enlace riesgos e inversión. Si una unidad se aparta del objetivo, registre motivo y revisión. Excepción sin registro se vuelve arquitectura permanente.

Defina disparadores de revisión: proveedor nuevo, flujo cambiado, incidente de acceso, demora, requisito legal o recuperación fallida. Diríjalos a responsables. Mantenga arquitectura e inventario conforme avance transición.

## Aplique el enfoque del examen

Ante adquisición, mapee capacidades y dependencias actuales antes de elegir integración. Defina objetivo y estados, sobre todo identidad, datos, proveedor y recuperación. Asigne dueños y gestione exposición temporal con salvaguardas y salida.

No conecte todo solo por velocidad. Use objetivos del negocio y riesgo para secuenciar, validar supuestos y conservar decisiones revisables.

:::brief Puerta de integración
El patrocinador aprueba federación para un grupo limitado, conserva cuentas privilegiadas separadas y exige conciliar bajas. Una transacción con transportista y una prueba de recuperación deben pasar antes de retirar identidad antigua.
:::

## Gobierne estándares y excepciones

La empresa puede fijar patrones para federación, intercambio, registros y recuperación. Reducen trabajo repetido, pero sistemas adquiridos quizá no los cumplan enseguida. Distinga excepción temporal de diseño final. Registre servicio, motivo, controles, aprobación y revisión.

Si una cuenta local debe seguir durante migración, indique quién la revisa, acceso y fecha de retirada. La excepción no debe cubrir otras cuentas. Pruebe baja antes de desactivar identidad antigua. Enlace excepción con hito que la termina.

Un foro resuelve tensión entre velocidad y riesgo. Muestra opciones y consecuencias. Puede aprobar estado temporal bajo autoridad delegada o escalar si cruza umbral. Guarde decisión y actualice diagramas. Revisar arquitectura es gobierno continuo, no puerta única del proyecto.

Antes de aprobar estado intermedio, defina qué evidencia permite avanzar. Puede ser conciliación de usuarios, acceso probado, retiro de cuentas, prueba de transportista y recuperación validada. El dueño de servicio confirma operación, seguridad revisa exposición y patrocinador decide si se cumple condición.

Si la transición se retrasa, reevalúe dependencias y acceso; no permita que una extensión se renueve automáticamente. La revisión identifica qué riesgo adicional aparece, quién lo acepta y qué control provisional se agrega. Al completar hito, retire excepciones y actualice inventario para evitar que un diseño transitorio parezca objetivo vigente.
