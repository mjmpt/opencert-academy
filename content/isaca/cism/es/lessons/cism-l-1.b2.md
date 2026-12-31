---
id: cism-l-1.b2
exam: cism
lang: es
title: Vincule arquitectura de seguridad con capacidades empresariales
summary: Trace capacidades, información, sistemas y límites de confianza para orientar decisiones de arquitectura.
---
## Lea arquitectura como mapa empresarial

La arquitectura empresarial describe cómo encajan capacidades, información, aplicaciones y tecnología. La arquitectura de seguridad se alinea con esa vista y muestra cómo proteger capacidades e información en los sistemas que las soportan. Un diseño desconectado puede omitir dependencias, duplicar controles o bloquear un proceso necesario.

El servicio de cumplimiento del minorista es más que una aplicación de nube. Depende de identidad, eventos de pago, interfaces de proveedores, almacenes, inventario y comunicación con clientes. Seguridad debe entender qué capacidades dependen de cada componente y qué significa su fallo. El análisis empieza por resultado y dependencias, no por el diagrama de un producto.

Pida a dueños empresariales describir procesos críticos e interrupción aceptable. Dueños de sistemas identifican información, relaciones de confianza y servicios previos y posteriores. Tecnología indica dónde se afirma identidad, dónde se copia dato y qué pasa si una dependencia falla. Juntas, esas perspectivas crean un mapa común. Sin ellas, revisión puede cubrir solo componentes visibles.

## Trace capacidades a sistemas e información

Empiece por capacidades: aceptar pedido, validar pago, actualizar inventario y avisar al cliente. Vincule cada una con procesos, personas, aplicaciones, datos e infraestructura. Marque servicios externos y alternativas manuales. No documente cada detalle técnico; identifique rutas críticas y decisiones de seguridad que las afectan.

En cada flujo importante indique qué dato cruza límites, por qué hace falta, quién accede y cómo se verifica al receptor. Un evento de pago puede ir del sistema de pedidos al procesador y luego a conciliación. Cada traspaso tiene dueño y propósito. Si el diagrama solo dice «integración de pago», no permite evaluar acceso, integridad o fallo.

Use etiquetas consistentes. Distinga producción de prueba, datos de clientes de telemetría y servicios internos de endpoints de proveedor. Si equipos usan la misma etiqueta para cosas distintas, el mapa engaña. Cada vista debe tener dueño y fecha; arquitectura es un modelo de trabajo que evoluciona.

## Identifique límites de confianza y responsabilidades

Un límite de confianza es un punto donde cambian supuestos de identidad, control o responsabilidad: API pública, conexión de proveedor, plano administrativo o traspaso a servicio externo. El diseño identifica qué validar en cada límite. Una ubicación de red no prueba que usuario o carga esté autorizado.

En comercio, dispositivos de almacén pueden tener funciones limitadas y conectarse a pedidos. La API puede operar fuera del control directo del minorista. El procesador devuelve eventos que afectan cumplimiento. La arquitectura debe identificar identidades, datos permitidos, autenticación, verificación de integridad, monitoreo y respuesta a fallos. El control exacto depende de riesgo, pero la decisión debe ser explícita.

El límite de responsabilidad importa tanto como el técnico. Proveedor de nube opera infraestructura, mientras minorista configura identidad y acceso de aplicación. Proveedor asegura su endpoint, pero el cliente controla qué datos envía. Describa responsabilidad compartida para servicio y contrato concretos. «El proveedor se encarga de seguridad» no guía implementación ni revisión.

| Pregunta | Importancia | Evidencia |
| --- | --- | --- |
| ¿Qué capacidad depende del componente? | Define impacto y prioridad | Mapa y confirmación del dueño |
| ¿Qué cruza cada límite? | Revela exposición y protección necesaria | Flujo con propósito y clasificación |
| ¿Qué identidad inicia acción? | Expone supuestos de autorización | Ruta de usuario y carga |
| ¿Quién opera la salvaguarda? | Evita vacíos de propiedad | Mapa de responsabilidad y contrato |
| ¿Qué ocurre si falla dependencia? | Revela resiliencia y alternativa insegura | Escenario de fallo y recuperación |

## Compare estado actual y objetivo

Las decisiones suelen ocurrir durante migración. Documente estado actual con dependencias y controles importantes; después describa destino y transición. El diagrama objetivo puede ocultar riesgos temporales. Puede operar identidad vieja y nueva en paralelo, copiar registros a etapa o permitir conexión temporal.

En cada transición identifique movimiento de datos, acceso, logs, reversión y dueños de excepción. Defina vencimiento de rutas temporales. Si el equipo no llega al diseño objetivo, documente brecha y opciones. La excepción debe tener dueño, motivo, salvaguardas y disparador. No debe convertirse en parte permanente invisible.

Compare opciones con resultados y restricciones. Servicio central puede ser coherente pero concentrar falla. Servicio regional puede reducir latencia o cumplir ubicación, pero crear cobertura desigual. Integración externa reduce carga interna y añade dependencia y aseguramiento. Seguridad presenta compromisos al dueño de decisión, no declara una arquitectura correcta en todo contexto.

## Use arquitectura para orientar controles

Arquitectura ayuda a ubicar controles donde protegen límites reales. Identidad cubre rutas de acceso. Protección sigue datos en reposo, tránsito y uso. Monitoreo cubre acciones y dependencias críticas. Resiliencia refleja cómo falla y se recupera el servicio. No elija controles de catálogo sin comprobar que atienden el riesgo.

Para pedidos, trace entrada de cliente, confirmación de pago, cumplimiento en almacén y aviso. En cada paso pregunte qué se puede alterar, exponer, retrasar o enrutar mal. Identifique cambios administrativos, autenticación de eventos de proveedor y efectos de duplicados o retrasos. Registre decisiones y dueños. Esto revela riesgo de lógica de negocio que un diagrama de red no muestra.

La arquitectura debe ajustarse a estándares empresariales. Reutilice patrones aprobados cuando encajen. Si un requisito nuevo los vuelve inadecuados, documente motivo y escale excepción. Reutilizar no significa copiar sin revisar datos, usuarios, dependencias o amenazas nuevas.

Una vista arquitectónica no sustituye al inventario operativo. Mantenga enlaces a dueños de servicio, clasificación de datos, acuerdos de proveedor y decisiones de riesgo. No agregue información sensible a un diagrama de circulación amplia. Un mapa puede identificar dependencias sin incluir credenciales, secretos o detalles que facilitarían abuso. Guarde la versión autorizada en un repositorio controlado y use una vista resumida para equipos que solo necesitan entender límites y contactos.

## Gobierne cambios de arquitectura

Cambios mayores activan revisión antes de que sea difícil revertir. Puede ser nueva capacidad, adquisición, proveedor, datos, amenaza u obligación legal. Defina quién inicia revisión y qué información necesita. Vincule decisiones arquitectónicas con riesgo e inversión.

Después del lanzamiento, compare servicio desplegado con vista aprobada. Muestree identidades, integraciones, destinos y logs. Si producción difiere, determine si se aprobó, fue accidental o invalida supuestos. Actualice diagramas y registros si se acepta el cambio. Arquitectura obsoleta debilita respuesta y planificación.

Durante incidentes, el mapa ayuda a identificar servicios y terceros afectados, además de dependencias de recuperación. Mantenga una vista compacta y exacta que se use en cambios y caídas, no un diagrama que solo sirva para aprobación.

## Aplique el enfoque del examen

Ante tecnología nueva o migración, identifique capacidad, flujo de datos, ruta de identidad, límite de confianza y dependencias externas. Luego revise alineación con arquitectura empresarial y capacidad de operar controles. Un dibujo de cajas o lista de funciones no basta.

Si el diseño choca con requisitos de negocio, aclare resultado y presente opciones con riesgo e impacto operativo. Si cambia luego de aprobación, reevalúe supuestos y dueños de controles. La respuesta adecuada crea decisión trazable que puedan usar responsables y operadores.

:::brief Revisión de arquitectura
El minorista añade mapa de pedidos, pagos, almacén y proveedor. Cada límite tiene dueño y evidencia. La migración incluye rutas temporales, reversión y fechas de revisión. La junta ve qué resultados dependen de cada decisión de seguridad.
:::
