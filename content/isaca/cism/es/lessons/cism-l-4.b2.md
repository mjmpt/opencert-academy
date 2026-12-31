---
id: cism-l-4.b2
exam: cism
lang: es
title: Investigue incidentes con evidencia y afirmaciones acotadas
summary: Determine alcance y cronología con fuentes confiables, proteja evidencia y registre incertidumbre.
---
## Establezca qué se sabe

La investigación reúne y evalúa información para entender qué pasó, alcance, causa y efecto empresarial. Separe observaciones confirmadas de hipótesis. Deshabilitar la cuenta contiene, pero no determina qué registros se consultaron ni si el atacante usó otra identidad.

La cuenta pudo alcanzar registros mediante varias aplicaciones. Comience con privilegios, autenticación, sesiones, dispositivos y auditoría. Identifique dueños del servicio y dato. Legal y privacidad pueden evaluar avisos según hechos y tiempo.

Defina preguntas: ¿cuándo inició actividad inusual?, ¿qué servicios alcanzó?, ¿qué acciones ocurrieron?, ¿qué datos pudieron verse o cambiarse?, ¿continúa la actividad?, ¿qué control permitió el acceso? Las preguntas ordenan la recolección y evitan búsquedas difusas.

## Preserve evidencia pertinente

Evidencia incluye registros de identidad y aplicaciones, artefactos de endpoint, telemetría, reportes, datos del proveedor e historial de configuración. Preserve fuentes útiles. Anote origen, quién recopiló, hora, protección y transformaciones.

Considere evidencia antes de modificar dispositivo o registro. Una acción puede borrar información volátil o cambiar marcas de tiempo. No significa retrasar contención urgente. El líder coordina con expertos y asesores para equilibrar evidencia y daño. Preserve lo posible y registre acciones.

| Fuente | Pregunta | Límite |
| --- | --- | --- |
| Identidad | ¿Cómo se autenticó? | Retención y reloj |
| Auditoría de aplicación | ¿Qué registros o acciones consultó? | Cobertura y cambios de permisos |
| Endpoint | ¿Se comprometió dispositivo o sesión? | Método y riesgo de alterar |
| Proveedor | ¿Participó acceso externo? | Contrato y demora |
| Reporte humano | ¿Qué observó el usuario? | Memoria y hora aproximada |

No recoja datos de más. Proteja información personal y sensible. Use almacenamiento aprobado. Si el proveedor tiene registros, siga pronto el contrato y ruta de incidentes.

## Construya cronología y alcance

Normalice horas y registre origen. Sistemas difieren en zona, reloj o ingestión. Si la hora exacta es incierta, muestre intervalo y motivo. Una cronología confiable revela uso de cuenta, privilegios y acceso a datos.

Determine alcance correlacionando fuentes independientes. El inicio muestra sesión y auditoría registra acciones. Compare ambas. Revise si se registró todo el periodo y si cambió permiso. Ante faltantes, informe la brecha; no suponga ausencia de actividad.

Busque la cuenta, sesiones y tokens relacionados y acciones privilegiadas. Compare accesos con funciones normales. Busque actividad similar de identidades asociadas. No atribuya acción a una persona solo por uso de cuenta: credenciales pueden compartirse o estar comprometidas.

## Evalúe causa sin culpar de inmediato

La causa raíz identifica condiciones que permitieron o prolongaron el incidente. Puede ser control débil, configuración errónea, proceso, proveedor o interacción. No trate la última acción visible como única causa.

La cuenta quizá tenga privilegios excesivos, autenticación débil, poca supervisión o falla de ciclo de vida. Valide opciones. Si su titular no hizo la actividad, investigue cómo se comprometió ruta y por qué controles no detectaron uso.

Registre confianza y explicaciones alternativas. Se puede concluir que la evidencia respalda un hallazgo sin afirmar más certeza que los datos. Use especialistas en forense y asuntos legales. Mantenga alcance conforme a autoridad y obligaciones.

## Informe hallazgos y límites

El informe útil describe alcance, cronología, servicios y datos afectados, fuentes, conclusiones, incertidumbre, contención y acciones abiertas. Separe hechos de interpretación. No diga que se exfiltró información si solo hay prueba de consulta.

Comparta con quienes actúan. Dueños necesitan remediación. Legal y privacidad necesitan hechos. Ejecutivos necesitan impacto y decisiones. Proteja investigación y datos personales.

Si falta evidencia, explique límite y efecto en riesgo o aviso. Asigne obtención de registros o mejora futura. Preserve originales y análisis para que otro revisor pueda reproducir conclusiones.

## Aplique el enfoque del examen

Preserve evidencia, determine alcance y cronología, y use varias fuentes. Valide supuestos e informe incertidumbre. Contención puede ser rápida, pero no concluye investigación.

La respuesta protege evidencia y reduce daño. Evita conclusión prematura, atribución sin soporte y afirmaciones que exceden registros. Un dueño y seguimiento cubren brechas.

:::brief Revisión de cuenta
El equipo correlaciona identidad y aplicación, confirma periodo de acceso inusual e identifica registros posibles. Informa que expiraron registros de una fuente y asigna al dueño mejorar retención y monitoreo.
:::

## Defina límites y trato justo

La investigación necesita propósito y autoridad definidos. Identifique sistemas, cuentas y periodos incluidos, quién aprobó y cuándo ampliar exige nueva decisión. Si la evidencia señala a otra unidad o proveedor, escale por el líder en vez de iniciar búsqueda ilimitada.

Proteja personas y sistemas. Limite acceso a datos personales, evite atribución sin soporte y preserve registros que expliquen actividad legítima. Personal puede usar dispositivos compartidos o cuentas de servicio. Confirme identidad y contexto antes de decir quién actuó. Siga procedimientos internos y legales de entrevistas y evidencia.

Una revisión independiente fortalece conclusiones delicadas. Otro analista valida cronología o repite consulta clave. Registre método y diferencias. Si no alcanza evidencia, describa límite y fuente adicional posible.

## Ejemplo práctico: investigar un acceso con imparcialidad

Una analista de nómina informa que un gerente abrió una exportación salarial restringida sin una razón laboral. El gerente afirma que abrió el archivo durante una revisión rutinaria. La persona investigadora registra la denuncia como no confirmada, preserva los registros de acceso y el historial de exportaciones, y limita el caso a quienes necesitan conocer los hechos.

Compara la hora del acceso con las funciones asignadas al gerente, el ticket de solicitud y la lista de destinatarios de la exportación. Una segunda persona revisa que el alcance sea proporcional y no incluya datos de otros empleados sin necesidad. El gerente y la persona que hizo el reporte se entrevistan por separado. Ningún recuerdo se considera prueba por sí solo.

Los registros confirman que el gerente abrió la exportación, pero el archivo se generó mediante un proceso programado y aún no se conocen sus destinatarios. El equipo no califica el hecho como mala conducta ni lo cierra como inofensivo. Pide al responsable de los datos que confirme el propósito autorizado y al responsable del sistema que aporte evidencia sobre la ruta de exportación.

Las conclusiones separan el acceso confirmado del propósito y la distribución aún desconocidos. El siguiente paso es revisar la lista de destinatarios con alcance definido y registrar la decisión del responsable de los datos. Así se preserva la imparcialidad y se protege la investigación y a los empleados afectados.
