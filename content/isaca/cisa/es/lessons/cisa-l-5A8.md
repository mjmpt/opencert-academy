---
id: cisa-l-5A8
exam: cisa
lang: es
title: Auditar entornos de nube y virtualización
summary: Un equipo supone que el proveedor protege la plataforma alojada, pero almacenamiento público y roles administrativos
  sin revisar exponen archivos de clientes.
---
:::brief Caso operativo
Un equipo supone que el proveedor protege la plataforma de nube. Acceso público al almacenamiento y roles de administrador sin revisar exponen archivos de clientes fuera del límite previsto. El contrato menciona controles del proveedor y aplicaciones cree que configuración es responsabilidad ajena.
:::

## Establezca servicio y límites de responsabilidad

La nube y virtualización cambian cómo se aprovisiona, opera y comparte infraestructura. El auditor identifica modelo de servicio, despliegue, activos, datos, identidades, interfaces y responsabilidades operativas. Etiquetas como nube pública o privada no indican quién ejecuta un control.

Documente el modelo de responsabilidad compartida para ese servicio. Determine quién gestiona instalaciones, hipervisor, sistemas operativos, redes, identidad, código, datos, configuración y respuesta. La responsabilidad cambia entre infraestructura, plataforma y software, incluso entre ofertas de un mismo proveedor. Compare contrato y documentación con arquitectura real.

En el caso, el cliente quizá configura acceso de almacenamiento y administradores aunque el proveedor opere plataforma. Confírmelo con ajustes y contrato. No suponga que un informe del proveedor cubre identidad, clasificación o políticas de acceso del cliente.

## Revise gobernanza y arquitectura

Mantenga inventario pertinente de cuentas, suscripciones, tenants, regiones, proyectos, máquinas virtuales, contenedores, servicios, almacenamiento y conexiones. Asigne dueños técnicos y comerciales. Compare registros centrales con consolas, facturación, repositorios de infraestructura como código y observaciones de red. Recursos desconocidos o abandonados pueden quedar expuestos y generar costo.

Revise aprobación de servicios y cambios. Plantillas e infraestructura como código mejoran consistencia, pero necesitan fuente, revisión, pruebas, derechos de despliegue y detección de deriva. Compare configuración prevista con estado desplegado. Cambios urgentes en consola pueden alejarse de plantillas aprobadas.

Evalúe límites de red y confianza. Examine puntos públicos, reglas de entrada y salida, conexión privada, acceso administrativo, separación de cargas y servicios compartidos. Redes virtuales y contenedores ofrecen aislamiento lógico, pero pruebe aplicación y supuestos entre tenants. Revise que interfaces de gestión solo sean alcanzables por rutas aprobadas.

## Evalúe identidad, datos y cargas de trabajo

Identidades de nube pueden otorgar permisos amplios. Revise roles administrativos, grupos, identidades de servicio, federación y acciones privilegiadas. Determine si acceso se aprueba, limita, monitorea y retira pronto. Compare registros de identidad con permisos asignados en plataforma y aplicaciones.

La protección de datos incluye clasificación, ubicación, acceso, cifrado, claves, respaldo, retención y eliminación. Rastree información desde creación hasta almacenamiento e intercambio. Confirme que acceso público sea intencional y aprobado y que se detecte exposición inesperada. Evalúe si los registros muestran quién cambió acceso y cuándo.

Máquinas virtuales, contenedores y servicios administrados necesitan imágenes seguras, parches, configuración, manejo de vulnerabilidades y monitoreo en ejecución. Revise creación, escaneo, aprobación y actualización de imágenes base. Determine cómo se guardan secretos y si cargas tienen privilegios innecesarios. Un contenedor efímero aún puede alcanzar datos valiosos o ejecutar código malicioso.

## Examine monitoreo y resiliencia

El monitoreo puede incluir eventos de plano de control, configuración, comportamiento de carga, actividad de identidad y resultados de servicio. Revise cobertura, retención, acceso, umbrales, responsables e integración con incidentes. Los registros del proveedor sirven, pero la organización necesita acceso y retención adecuados.

Evalúe respuesta entre cliente y proveedor. Contratos y procedimientos deben aclarar avisos, acceso a evidencia, autoridad de contención y comunicación. Pruebe si equipos identifican cuenta o región afectada y qué parte actúa. La página de estado del proveedor no indica si una carga concreta fue comprometida.

Revise respaldo y recuperación entre regiones o proveedores. Replicación, instantáneas y afirmaciones de durabilidad no sustituyen prueba de restauración. Determine si hay credenciales, red, capacidad y dependencias disponibles cuando se afecta cuenta o plano de control. Revise portabilidad y salida.

| Área de aseguramiento de nube | Evidencia | Pregunta de auditoría |
| --- | --- | --- |
| Responsabilidad | Contrato, modelo, matriz | ¿Quién configura y opera cada salvaguarda? |
| Inventario | Registros y lista de responsables | ¿Se detectan recursos desconocidos y dormidos? |
| Identidad | Roles, aprobaciones, registros | ¿Se atribuyen y revisan cambios privilegiados? |
| Configuración | Plantillas y estado desplegado | ¿Se detectan exposición pública y deriva? |
| Resiliencia | Restauración y salida | ¿Se recupera fuera de operación normal? |

## Pruebe el almacenamiento expuesto

Identifique recurso, clasificación, ajuste público, historial de acceso y responsable. Determine si la exposición provino de valor predeterminado, cambio, rol heredado o interpretación equivocada. Revise cronología y alertas. Establezca qué parte podía y debía cambiar el ajuste.

Muestree almacenamiento comparable para saber si el problema es aislado. Compare política con configuración y verifique excepciones vigentes. Evalúe acceso a datos, pero distinga acceso confirmado de exposición sin evidencia. Preserve registros según respuesta a incidentes.

La conclusión explica brecha de responsabilidad, debilidad de configuración y riesgo para información de clientes. Recomiende propiedad, plantillas aprobadas, detección pública, revisión administrativa y respuesta probada. El seguimiento verifica configuración real y evidencia de monitoreo.

## Concilie evidencia de identidad y configuración

Seleccione identidad privilegiada y rastree dueño, origen, permisos, aprobación, actividad y revisión. Compare roles del proveedor con directorio y flujo organizacional. Revise vencimiento de concesiones temporales y visibilidad de cambios urgentes. Una etiqueta de rol puede ocultar permisos heredados, por lo que evalúe acceso efectivo.

Compare versiones del repositorio con recursos desplegados. Revise alertas de deriva y excepciones. Determine si los equipos corrigen, actualizan plantilla o aceptan diferencia documentada. Si un cambio urgente fue necesario, verifique revisión posterior y que despliegues futuros no deshagan corrección esencial.

## Revise aislamiento de tenants y recuperación de cuenta

Determine si límites administrativos separan desarrollo, pruebas y producción y si una carga comprometida puede acceder a otros proyectos. Revise roles entre cuentas, imágenes, flujos y redes de administración. Pruebe restricciones representativas. Para servicio administrado, establezca qué aislamiento se verifica y qué aseguramiento independiente hay.

Examine recuperación de cuenta tras compromiso de administrador. Puede depender de correo, federación, contacto de facturación o soporte. Confirme contactos vigentes y protegidos, conocidos por respondedores. Practique la ruta sin cambiar producción para establecer autoridad y comunicación bajo presión.

:::exam-lens Pruebe controles configurados a través del límite
Evalúe responsabilidad, inventario, identidad, datos, cargas, monitoreo y recuperación. Aseguramiento del proveedor y configuración del cliente se consideran juntos para el servicio específico.
:::
