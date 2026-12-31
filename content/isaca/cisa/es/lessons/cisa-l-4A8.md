---
id: cisa-l-4A8
exam: cisa
lang: es
title: Controlar cambios, configuración y parches en operaciones
summary: Un banco informa que aplicó una actualización crítica, pero su inventario está incompleto y un responsable observa
  un cambio de configuración.
---
:::brief Caso operativo
Un banco informa que aplicó una actualización crítica, pero su inventario de activos está incompleto y un responsable de servicio observó un cambio de configuración.
:::

## Controle el estado de sistemas de producción

La gestión de cambios gobierna modificaciones a sistemas, configuraciones, servicios y procesos operativos. La gestión de configuración registra estados aprobados y rastrea diferencias. La gestión de parches evalúa y aplica actualizaciones que corrigen defectos o vulnerabilidades. Se relacionan, pero responden preguntas distintas: qué cambió, qué estado está aprobado y qué actualización debe aplicarse.

El banco informa que completó un parche crítico, pero el inventario está incompleto y un responsable observó un cambio de configuración. El auditor debe determinar qué activos estaban incluidos, qué versiones se aplicaron, si se autorizaron cambios y si producción coincide con la línea base aprobada.

:::brief El estado de parches es verde, pero falta un servidor
El tablero muestra 98 por ciento de finalización. El dos por ciento restante incluye un servidor expuesto a internet que no está en el inventario. El equipo no sabe si fue retirado u omitido. La organización necesita conciliar activos y asignar una persona responsable de la excepción antes de concluir que terminó el parcheo.
:::

## Mantenga líneas base de configuración

Una línea base registra configuración aprobada de un sistema o componente. Debe incluir versiones, ajustes, roles, servicios y dependencias pertinentes. Debe tener responsables y revisarse cuando cambian sistemas. Compárela con producción mediante registros técnicos confiables o monitoreo de configuración.

Investigue diferencias. Algunas pueden ser excepciones aprobadas, cambios de emergencia o desviación. Una diferencia no siempre es falla, pero debe tener motivo, responsable, aprobación y evaluación de riesgo. Desviaciones inexplicadas debilitan seguridad y complican recuperación.

Los registros respaldan respuesta a incidentes y parcheo. Si la organización desconoce qué sistema operativo o versión ejecuta un dispositivo, no puede evaluar confiablemente exposición a actualizaciones. Concilie inventario con herramientas de terminales, registros de red, cuentas de nube y compras.

## Evalúe y apruebe cambios

Una solicitud debe explicar propósito, activos afectados, riesgo, pasos, pruebas, aprobación y reversión. La revisión ocurre antes de implementar salvo proceso de emergencia controlado. Quien aprueba necesita entender impacto comercial y dependencias.

El cambio de configuración del banco puede afectar un servicio aunque no sea parte del parche. Rastree la solicitud y determine si se probó y aprobó. Compruebe quién puede modificar producción, si los registros identifican actor y si se necesita revisión independiente.

Los cambios de emergencia deben limitarse a lo necesario y documentarse. La revisión posterior debe examinar cambio real, pruebas, impacto y necesidad continua. Un ajuste temporal no debe volverse permanente sin evaluación.

| Proceso | Pregunta clave de control | Evidencia |
| --- | --- | --- |
| Inventario | ¿Se conocen todos los activos pertinentes? | Inventarios conciliados, descubrimiento |
| Línea base | ¿Está aprobado el estado previsto? | Registro, dueño y versión |
| Cambio | ¿Se evaluó y autorizó la modificación? | Solicitud, riesgo, aprobación, prueba |
| Parche | ¿Se aplicó la actualización correcta al activo adecuado? | Aplicabilidad, despliegue, versión |
| Excepción | ¿El trabajo aplazado o fallido tiene responsable? | Justificación, medida compensatoria, revisión |
| Verificación | ¿Producción coincide con estado esperado? | Escaneo, comparación, prueba del servicio |

## Priorice parches según riesgo

El programa identifica actualizaciones aplicables, evalúa riesgo, prioriza, prueba, despliega y verifica. La prioridad puede depender de gravedad, exposición, información de explotación, criticidad, controles compensatorios y límites operativos. Un calendario uniforme es fácil de gestionar, pero puede dejar sin tratar un sistema expuesto de alto riesgo.

El auditor debe inspeccionar cómo se determina aplicabilidad y fechas límite. Un aviso puede afectar algunas versiones, no todas. Un resultado de escáner debe validarse con la configuración del activo. Si no se puede aplicar una actualización, documente motivo, autoridad que acepta, salvaguardas y fecha de revisión.

Las pruebas deben ser proporcionales. Los servicios críticos quizá necesiten validación en un entorno representativo. Los resultados deben identificar compilación, configuración, dependencias y defectos. Una prueba exitosa de otra versión no respalda el despliegue actual.

## Verifique despliegue y monitoree excepciones

La evidencia debe identificar activo objetivo, paquete o versión, fecha, operador o automatización y resultado. Verifique una muestra de forma independiente. Un tablero puede reportar éxito aunque el dispositivo no haya conectado o el escáner no vea un componente. Concilie resultados con versiones reales y estado del servicio.

Los activos con falla, aplazamiento o exclusión necesitan atención. Asigne responsables y fechas. Determine si el dispositivo sigue activo, puede aislarse y tiene monitoreo compensatorio. Las excepciones vencidas deben escalarse en vez de renovarse silenciosamente.

Monitoree deriva de configuración y cambios no autorizados después del despliegue. Un parche puede cambiar ajustes o interrumpir servicio. Confirme que el sistema permanezca dentro de la línea base y que responsables revisen cambios importantes. Repita pruebas tras cambios importantes de configuración.

## Analice el informe del banco

El auditor concilia la lista de parches con inventario y descubrimiento de terminales. Selecciona un servidor crítico y compara el paquete informado con su versión real. El equipo examina ticket, pruebas, registro de despliegue y aviso del responsable sobre configuración.

El servidor faltante está activo y expuesto a internet. El informe debe indicar que la población está incompleta y ese activo no se verificó. No debe afirmar que fallaron todos los demás parches. La respuesta debe asignar responsabilidad, evaluar exposición, aplicar actualización o control compensatorio aprobado y conciliar el inventario.

## Revise medidas y denominador

Los informes deben mostrar población aplicable, estado, antigüedad, gravedad y excepciones. Un porcentaje alto puede ocultar pocos sistemas críticos expuestos. Confirme cómo se calcula el denominador, si se incluyen dispositivos que no reportan y si los que carecen de escaneo se consideran desconocidos en vez de conformes. Analice excepciones por responsable y antigüedad. La dirección necesita información suficiente para priorizar y verificar correcciones.

## Confirme que las excepciones sigan siendo temporales

Una actualización diferida necesita motivo, medida compensatoria, responsable y fecha de revisión. Reevalúe cuando cambien exposición, información de explotación, uso o condiciones comerciales. Si se aísla un dispositivo temporalmente, confirme que el aislamiento se monitorea y no se puede eludir por otra interfaz. La excepción debe cerrarse al aplicar la actualización, retirar el activo o aprobar un tratamiento distinto.

## Qué evalúa este objetivo

Busque alcance exacto de activos, líneas base aprobadas, cambios controlados, prioridad basada en riesgo, despliegue verificado y excepciones gestionadas. Un porcentaje completado no es confiable cuando la población está incompleta.

:::exam-lens Verifique el activo y su estado real
Elija la acción que concilia población, revisa cambio y versión aprobados y da seguimiento a excepciones. Un informe verde solo sirve si alcance y datos son confiables.
:::
