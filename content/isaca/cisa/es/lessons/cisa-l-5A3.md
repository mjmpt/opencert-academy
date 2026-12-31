---
id: cisa-l-5A3
exam: cisa
lang: es
title: Auditar gestión de identidad y acceso
summary: Una persona de finanzas cambia a informes, pero conserva permisos de pagos. Una cuenta compartida de integración
  no tiene dueño documentado ni historial de revisión.
---
:::brief Caso operativo
Una persona de finanzas cambia a un puesto de informes, pero conserva permisos antiguos de pago. Una cuenta compartida de integración tampoco tiene dueño documentado ni historial de revisión. Los gerentes creen que la certificación anual cubre ambos casos, pero la última revisión omitió identidades de servicio.
:::

## Siga la identidad desde solicitud hasta retiro

La gestión de identidad y acceso (IAM) gobierna quién o qué accede a sistemas e información, con qué propósito y bajo qué condiciones. Auditoría rastrea el ciclo desde comprobación de identidad y solicitud hasta aprobación, aprovisionamiento, autenticación, autorización, revisión, cambios y retiro. Cada paso necesita responsable y evidencia según riesgo.

Comience con fuentes de identidad e inventario de cuentas. Identifique empleados, contratistas, proveedores, clientes, identidades de servicio, cuentas de emergencia y usuarios privilegiados. Compare registros autoritativos de personal y proveedores con directorios y aplicaciones importantes. Inventarios incompletos vuelven poco confiable la revisión porque no se ve toda la población.

Evalúe permisos de la persona de finanzas frente a su función actual, no solo su empleo. Revise cómo se comunican cambios, si se quita acceso anterior y si se aprueba el nuevo. Una persona puede seguir empleada y conservar permisos que ya no son adecuados.

## Evalúe aprobación y privilegio mínimo

Las solicitudes deben indicar recurso, propósito, rol, duración temporal y aprobador responsable. La aprobación debe venir de alguien capaz de evaluar necesidad comercial. Para acceso sensible, considere aprobación separada del dueño de sistema o datos. Compare derechos solicitados con permisos efectivos.

Privilegio mínimo significa limitar acceso a lo necesario para tareas asignadas. Los modelos por roles pueden uniformar permisos, pero deben mantenerse cuando cambia el trabajo. Examine pertenencia, grupos heredados, excepciones y funciones conflictivas. El título por sí solo no demuestra que un rol corresponda.

La separación de funciones reduce la posibilidad de iniciar y ocultar una transacción indebida. Identifique combinaciones críticas, como crear proveedor y aprobar su pago. Pruebe si permisos permiten acciones conflictivas y cómo se aprueban, monitorean y revisan excepciones. Los controles compensatorios necesitan evidencia operativa.

## Pruebe autenticación y acceso privilegiado

La autenticación establece o verifica identidad. Revise métodos para sistemas críticos, acceso remoto, administración y recuperación. Evalúe factores, inscripción, recuperación, sesiones y excepciones según riesgo. Una autenticación más fuerte no compensa autorización amplia posterior.

El acceso privilegiado merece pruebas específicas porque administradores pueden cambiar controles, datos o configuración. Identifique grupos y asignaciones directas en nubes, bases, redes y terminales. Determine si privilegios se atribuyen individualmente, aprueban, monitorean y certifican. Acceso administrativo compartido puede impedir investigación salvo que haya atribución compensatoria.

Las cuentas de emergencia deben controlarse y probarse. Revise custodia, aprobación, aviso de uso, registros, revisión posterior y cambio de credenciales. Determine si funcionan cuando falla identidad normal. Una credencial sellada no sirve si nadie autorizado puede obtenerla; un secreto compartido sin límites crea exposición.

## Revise identidades no humanas y externas

Cuentas de servicio, credenciales de API, identidades de carga y usuarios de integración pueden tener acceso amplio o persistente. Cada una debe tener dueño, propósito, permisos aprobados y ciclo de vida. Revise almacenamiento y rotación de credenciales, restricciones de acceso interactivo, monitoreo y retiro cuando cambie la integración.

La cuenta compartida quizá sea necesaria, pero sin dueño ni revisión hay incertidumbre. Rastreela a aplicación, proceso y equipo responsable. Inspeccione registros para atribuir actividad a carga o persona. Si varias integraciones comparten identidad, evalúe efecto en privilegio mínimo e investigación.

El acceso de terceros debe aprobarse para propósito y periodo definidos. Revise incorporación, autenticación, supervisión, registros de sesión, retiro y vencimiento de contrato. El aseguramiento del proveedor no demuestra configuración correcta del cliente. Muestree cuentas reales y compárelas con contratos vigentes.

## Examine revisiones y monitoreo de acceso

La certificación debe dar información completa y comprensible para que responsables decidan. Revise alcance, frecuencia, autoridad de revisor, contexto de rol, cuentas privilegiadas y de servicio, excepciones y evidencia de retiro. Una casilla marcada sin identidad ni permisos no es evidencia sólida.

Pruebe decisiones de muestra. Verifique que acceso revocado se quitó de todos los sistemas y que excepciones tienen responsable y vencimiento o reevaluación. Compare revisiones con cambios de rol, salidas, incidentes e inventarios. Siga excepciones hasta decisión gerencial.

El monitoreo puede identificar acceso inusual, inicios fallidos, cambios privilegiados y uso indebido. Evalúe eventos recopilados, reglas, responsables y evidencia de investigación. Debe ser proporcional y respetar requisitos laborales y de privacidad. Una alerta sin triage no detecta eficazmente.

| Evidencia de IAM | Prueba de auditoría | Debilidad posible |
| --- | --- | --- |
| Registros de alta, cambio y salida | Compare fecha con cambio de acceso | El cambio conserva permisos anteriores |
| Aprobación y mapa de roles | Rastree necesidad hasta derechos efectivos | Aprobación amplia o sin información |
| Lista privilegiada | Inspeccione pertenencia y actividad | Acceso compartido impide atribución |
| Inventario de identidad de servicio | Rastrear dueño y carga | Credencial persiste tras cambio de integración |
| Certificación | Pruebe decisiones y retiros | El revisor ve población incompleta |

## Concluya sobre riesgo de acceso

Para la persona de finanzas, compare permisos de pago con funciones y determine si el traslado debía iniciar retiro. Para la cuenta de integración, evalúe propiedad, alcance y monitoreo. Analice diseño y operación. No concluya que hay acceso excesivo solo por etiqueta técnica; establezca capacidad real y contexto comercial.

Un hallazgo claro identifica cuentas o población, debilidad y consecuencia posible. Las recomendaciones pueden mejorar procesamiento de cambios, población de certificación, propiedad de cuentas no humanas o monitoreo privilegiado. El seguimiento debe verificar cambios en sistemas y revisiones que incluyan cuentas más allá de empleados.

## Rastree un cambio de acceso entre sistemas

Elija cambios recientes de puesto, salida, solicitud privilegiada e identidad de servicio. Compare la solicitud autoritativa con grupos, permisos de aplicación, roles de nube y fecha real de cambio. Registre demoras y sistemas que requieren acciones separadas. Un flujo central puede cerrar solicitud mientras una cuenta sigue activa.

Para el traslado de finanzas, determine si se retiraron permisos de pago antes de comenzar informes. Compruebe si la certificación del gerente mostró cambio de función y explicó permisos. Si la revisión fue posterior, establezca qué monitoreo compensatorio cubrió el intervalo. Informe duración y capacidad con precisión, sin insinuar abuso no demostrado.

:::exam-lens Pruebe ciclo de identidad y acceso efectivo
Evalúe integridad de población, aprobación, privilegio mínimo, autenticación, cuentas privilegiadas y no humanas, revisiones y monitoreo. La gobernanza funciona cuando permisos vigentes corresponden a una necesidad documentada y los cambios tienen evidencia.
:::
