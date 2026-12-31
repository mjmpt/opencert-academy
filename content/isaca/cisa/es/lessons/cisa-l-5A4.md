---
id: cisa-l-5A4
exam: cisa
lang: es
title: Evaluar seguridad de red y terminales
summary: Una laptop remota tiene protección vigente, pero accede a servidores sensibles desde una red no administrada y seguridad
  no confirma que la configuración siga conforme.
---
:::brief Caso operativo
Una laptop remota tiene protección de terminal vigente, pero su usuario accede a servidores sensibles desde una red no administrada. Seguridad no confirma que la configuración cumpla reglas ni que se investiguen alertas. La gerencia cita el agente instalado como prueba de protección.
:::

## Evalúe la ruta completa de comunicación

La seguridad de red y terminal protege sistemas y datos entre dispositivos, conexiones y límites. Comience por mapear activos, usuarios, segmentos, rutas remotas, conexiones externas y sistemas de gestión. Un diagrama de perímetro no muestra toda la ruta. Incluya inalámbricas, acceso remoto, nube, socios, canales administrativos y tráfico entre terminales cuando sea pertinente.

Para un servidor sensible, rastree cómo llega un usuario autorizado: estado del dispositivo, identidad, ruta, puerta de aplicación, permisos de servidor y monitoreo. Identifique controles en cada punto y manejo de fallas. Una ruta protegida no compensa permisos excesivos; el software de terminal no demuestra configuración o monitoreo eficaces.

Revise si los límites de red coinciden con supuestos de confianza. La segmentación limita rutas, pero un diagrama o etiqueta VLAN no prueba que el tráfico se restrinja. Inspeccione reglas, rutas, excepciones y pruebas de conectividad. Confirme requisitos de comunicación permitida y retiro o aprobación de rutas innecesarias.

## Revise ciclo de vida y configuración de terminales

Identifique terminales por tipo, dueño, ubicación, entorno y estado de administración. Incluya laptops, servidores, estaciones móviles, escritorios virtuales y dispositivos especiales. Compare inventario con gestión de activos, identidad, observaciones de red y herramientas. Dispositivos desconocidos pueden quedar fuera de parches, monitoreo y respuesta.

Las líneas base deben reflejar propósito y riesgo. Revise arranque seguro si aplica, cuentas locales, privilegios, firewall, protección de almacenamiento, registros, software y administración remota. Compare configuración observada con requisitos aprobados. Las excepciones necesitan responsables, motivo, salvaguardas y revisión.

Las herramientas de protección pueden prevenir, detectar o responder, pero su eficacia depende de cobertura, configuración, actualizaciones, políticas y respuesta operativa. Muestree dispositivos para verificar salud de agente, asignación, telemetría y alertas. Busque equipos desconectados, excluidos, obsoletos o con datos incompletos. El porcentaje del tablero puede ocultar terminales importantes.

## Evalúe controles de red y acceso remoto

Evalúe cómo se conectan usuarios y administradores remotos. Revise verificación de identidad, estado del dispositivo, alcance, sesión, registro y terminación. Determine si pueden eludir pasarelas o acceder directamente a servicios sensibles. Evalúe la decisión de permitir dispositivos no administrados, incluidos datos y funciones disponibles.

Los dispositivos de red y servicios de seguridad necesitan configuración y cambios controlados. Revise acceso administrativo, respaldos, mantenimiento de firmware o software, monitoreo y cambios urgentes. Muestree cambios frente a aprobaciones y configuración observada. Credenciales compartidas o reglas sin seguimiento dificultan prevención e investigación.

Inspeccione filtrado y detección en límites pertinentes. Comprenda objetivo y pruebe reglas representativas, sin suponer que un firewall demuestra tráfico seguro. Revise reglas de permiso amplias, excepciones temporales, objetos obsoletos, interfaces de gestión expuestas y responsables de recertificación. Confirme que las alertas lleguen a personal con autoridad y contexto.

## Aplique parches, monitoree y responda

Los parches reducen exposición a debilidades conocidas, pero dependen de descubrir activos, priorizar, probar, desplegar y verificar. Revise identificación de actualizaciones, equipos sin soporte y aplazamientos. Compare informes con inventario independiente y vulnerabilidades. El estado «enviado» no demuestra instalación.

El monitoreo debe correlacionar información de terminales y red con identidad, aplicación y amenazas cuando sea posible. Determine eventos recopilados, prioridad y capacidad de reconstruir una cronología. Rastree alertas de creación a triage, contención, escalamiento y cierre. Backlog o falsos positivos repetidos pueden debilitar detección real.

La respuesta debe cubrir pérdida de dispositivos, malware, cuentas comprometidas, red sospechosa y sistemas vulnerables. Confirme que equipos pueden aislar, preservar evidencia, restaurar y comunicar. El aislamiento puede interrumpir trabajo, por lo que autoridad y alternativas deben ser claras.

| Afirmación de control | Evidencia para comparar | Inquietud de auditoría |
| --- | --- | --- |
| Los dispositivos se administran | Inventario, consola, observación de red | Terminales desconocidas u obsoletas quedan fuera |
| Se aplican líneas base | Política y configuración muestreada | Excepciones eluden ajustes sin revisión |
| Se controla acceso remoto | Registros de pasarela y reglas | Rutas directas evitan verificar dispositivo |
| Los parches están vigentes | Despliegue y verificación | Se confunde «enviado» con instalado |
| Se atienden alertas | Casos y cronología | Eventos de detección no tienen dueño |

## Analice la laptop remota

Seleccione la laptop y rastree usuario, administración, configuración, telemetría, ruta y permisos de servidor. Determine si cumple requisitos y si el incumplimiento bloquea o limita acceso. Revise la ruta específica al servidor en vez de aceptar una afirmación general de seguridad remota.

Si no se administra, evalúe qué datos alcanza y cómo se acepta riesgo. Si está administrada pero telemetría está obsoleta, determine si se detecta incumplimiento. Si hay alertas, revise manejo. Distinga controles técnicos faltantes de evidencia faltante y explique efecto.

Una conclusión sólida relaciona controles combinados con objetivo definido. Las recomendaciones pueden mejorar conciliación, condiciones de acceso remoto, verificación o responsabilidad de alertas. El seguimiento debe usar evidencia técnica real, no solo una política actualizada.

## Concilie estado de terminal con acceso de red

Compare estado de administración con decisiones de acceso. Seleccione dispositivos conformes, no conformes y desconocidos. Verifique política, último contacto, actualizaciones y recursos accesibles. Pruebe si un dispositivo que dejó de reportar queda restringido o sigue confiable por un estado antiguo. Revise aprobación y aislamiento de excepciones para equipos especiales.

Las reglas deben tener responsable, propósito, origen, destino, servicio y fecha de revisión cuando lo exige el proceso. Muestree reglas temporales vencidas y verifique su retiro. Para rutas críticas, compare configuración de gateway con diagramas y dependencias aprobadas. Esto detecta permisos amplios agregados para resolver problemas y nunca revisados.

## Revise cambios de límites después de incidentes

Tras un evento de seguridad o rediseño, verifique retiro o renovación aprobada de rutas y excepciones temporales. Compare reglas actuales con registros y pregunte al dueño por su uso. Así se detecta exposición creada por una respuesta de emergencia válida que sobrevivió a su propósito.

:::exam-lens Siga la terminal hasta el recurso protegido
Evalúe inventario, configuración, rutas, acceso remoto, parches, monitoreo y respuesta. Revise controles combinados y pruebe su operación con evidencia de dispositivo y conexión.
:::
