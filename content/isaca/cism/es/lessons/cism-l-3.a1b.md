---
id: cism-l-3.a1b
exam: cism
lang: es
title: Aplique arquitectura de seguridad por capas al ciclo del servicio
summary: Coordine identidad, protección, monitoreo y recuperación para reforzar controles.
---
## Diseñe capas alrededor de objetivo común

La arquitectura por capas combina salvaguardas durante ciclo del servicio. Deben reforzarse: red limita rutas, identidad decide quién actúa, manejo protege datos, monitoreo aporta evidencia y recuperación devuelve servicio confiable. Más capas no significan seguridad mejor si chocan o no tienen dueño.

La plataforma de investigación separa zonas, pero permite exportaciones locales e identidades de carga compartidas. Son fallos distintos. Red no resuelve manejo ni atribución de carga. Defina flujo aprobado y controles desde ingreso hasta exportación.

Empiece por objetivo: permitir investigación aprobada, proteger información y limitar uso ajeno. Identifique categorías, roles, socios y dependencias. Dueños de negocio y privacidad fijan usos permitidos. Arquitectura traduce reglas en límites técnicos y responsabilidades.

## Establezca identidad para usuarios y cargas

Identidades de investigadores se vinculan con proyectos y roles aprobados. Acceso refleja propósito y duración. Líder puede aprobar miembros; dueño de datos aprueba conjuntos sensibles. Servicio central autentica, pero cada aplicación aún autoriza.

Las cargas necesitan identidad propia. Pipeline usa cuenta de servicio dedicada con permisos mínimos. Credenciales compartidas dificultan saber qué proceso leyó o cambió datos. Defina dueño, rotación, monitoreo y revocación.

Separe administración privilegiada de investigación diaria. Limite quién cambia políticas, mueve conjuntos o altera logs. Registre acciones y revise excepciones. Emergencia tiene autoridad, aprobación y evidencia definidas.

## Proteja datos en cada límite

Trace colección, validación, almacenamiento, cálculo, exportación, respaldo y borrado. Identifique copias y acceso. Un almacén protegido no ayuda si exportación local queda libre. Defina entornos de análisis y salida permitida.

El control refleja datos y propósito. Puede usar espacio aislado, revisión de exportación, cifrado y logs. Pruebe que permite investigación legítima y evita uso distinto. Si análisis necesita copia local, defina condiciones, duración y evidencia de borrado.

Cuando sea posible, la clasificación sigue con datos. Si sistema no conserva etiqueta, use proceso y revisión de dueño. Resultados derivados pueden revelar información sensible. Dueño decide uso compartido con asesoría necesaria.

| Capa | Pregunta de diseño | Evidencia |
| --- | --- | --- |
| Identidad | ¿Qué rol permite operación? | Mapa aprobado y registro |
| Carga | ¿Qué pipeline lee o escribe? | Inventario de cuentas y log |
| Datos | ¿Dónde pueden ir registros y resultados? | Flujo y decisión de exportación |
| Monitoreo | ¿Quién revisa acceso y salida? | Alertas y revisiones |
| Recuperación | ¿Puede restaurarse espacio limpio? | Prueba e integridad |

## Haga que controles se refuercen

Regla fuerte de acceso falla si exportación evita revisión. Logs fallan con cuenta compartida. Recuperación puede restaurar permisos viejos. Revise capas como sistema y busque brechas en cruces.

La universidad puede exigir miembros aprobados, espacio controlado y revisión de dueño para exportar. Logs vinculan acciones a identidad humana o de carga. Recuperación restaura datos y permisos confiables, luego valida miembros antes de reanudar.

La fuerza del control corresponde al impacto. Un conjunto público pequeño no necesita restricciones de datos identificables. No imponga ruta más dura a todos si provoca atajos. Ofrezca patrones aprobados para niveles de riesgo diferentes.

## Monitoree y recupere arquitectura

Monitoree accesos sensibles, cambios privilegiados, pipelines, aprobaciones y actividad inusual. Defina quién revisa y qué acción sigue. Log imposible de interpretar no es buena capa.

Recuperación incluye identidad, datos, configuración y flujo. Pruebe espacio limpio y que cuentas obsoletas no reaparezcan. Revise si copias tienen exportaciones o secretos. Decida quién acepta restauración.

Cambios de datos, socios, propósito o infraestructura invalidan premisas. Revise si entra conjunto nuevo, se amplía proyecto, cambia proveedor o incidente revela atajo. Mantenga diagramas con dueño y alcance vigentes.

Asegure que los controles tengan orden y dependencias explícitas. Validación debe ocurrir antes de que dato llegue a almacén confiable. Revisión de exportación debe ejecutarse antes de compartir. Recuperación debe validar permisos después de restaurar, no solo al inicio. Si dos controles dependen de la misma identidad o log, registre esa concentración y la alternativa cuando fallen.

Cuando el diseño no permita una tarea necesaria, registre la solicitud con propósito, datos, duración y aprobador. No deje que un equipo invente ruta alternativa en cada proyecto. Un patrón reutilizable debe incluir condiciones de uso y evidencia de revisión para que la excepción sea limitada y repetible.

La revisión periódica confirma que cambios de uso, proveedores y dependencias quedaron reflejados en la vista vigente.

## Aplique el enfoque del examen

Si una capa es sólida pero queda brecha, trace flujo completo. Considere identidad humana y de carga, datos, monitoreo, recuperación y dueños. Controles refuerzan flujo empresarial aprobado y riesgo real.

El mejor diseño hace usable ruta aprobada y evita atajos. Asigna roles en cada límite y verifica que controles funcionen juntos. Diagrama de red no prueba manejo correcto.

:::brief Diseño de exportación
La universidad sustituye credenciales compartidas por identidades de carga, mantiene análisis en espacios de proyecto y envía exportaciones externas a revisión del dueño. Prueba verifica integridad y permisos restaurados antes de retomar.
:::

## Valide interacciones con caso representativo

Elija caso que incluya usuario, carga, conjunto, exportación y recuperación. Confirme que membresía autoriza espacio correcto, pipeline lee datos necesarios, dueño decide exportación y logs enlazan acción con identidad.

Pregunte qué pasa si falla capa. Si no está identidad, ¿hay ruta de emergencia registrada? Si se detienen logs, ¿se pausan o encolan exportaciones? Si se restaura espacio, ¿cómo se verifican miembros? Documente y pruebe respuestas.

Revise resultado con dueño de investigación, no solo tecnología. Diseño seguro que impide análisis aprobado puede generar atajos. Dueño dice si flujo apoya propósito y dónde hace falta otro patrón. Seguridad ayuda a diseñarlo y confirma que residual está dentro de límites aprobados.
