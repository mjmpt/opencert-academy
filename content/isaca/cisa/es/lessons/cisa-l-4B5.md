---
id: cisa-l-4B5
exam: cisa
lang: es
title: Evaluar planificación de recuperación ante desastres
summary: Una falla de alojamiento activa el procedimiento de recuperación, pero las credenciales dependen del servicio de
  identidad no disponible y nadie ha practicado la ruta alterna.
---
:::brief Caso operativo
Una falla de alojamiento activa un procedimiento de recuperación. Los equipos descubren que credenciales de recuperación dependen del proveedor de identidad no disponible y nadie practicó acceso alterno. El comandante debe decidir si espera, usa credenciales de emergencia o restaura primero otro servicio.
:::

## Defina alcance de recuperación

Un plan de recuperación ante desastres organiza restauración de sistemas y capacidades de apoyo después de una interrupción. Debe reflejar prioridades, metas aprobadas, dependencias y estrategias disponibles. No promete que todos los servicios vuelvan instantáneamente. Describe funciones, orden, procedimientos, comunicaciones y validación para condiciones contempladas.

Comience por identificar sistemas, instalaciones, datos, proveedores y equipos operativos incluidos. Relacione cada servicio tecnológico con actividades comerciales. Confirme cobertura de infraestructura, aplicaciones, identidad, red, herramientas de seguridad, datos y componentes externos. Un manual técnico puede omitir una dependencia crítica como acceso privilegiado, licencias, DNS o comunicación externa.

En la falla, identidad es dependencia del proceso de recuperación. Auditoría determina si el acceso de emergencia está diseñado, protegido, disponible y probado. Un procedimiento que supone autenticación normal durante la falla de ese sistema tiene dependencia circular.

## Revise autoridad y secuencia de recuperación

Los planes definen quién declara desastre, coordina recuperación, aprueba decisiones y transfiere funciones si alguien falta. Identifique suplentes y contactos. Compruebe autoridad para activar entorno secundario, aceptar operación degradada, llamar a proveedor y regresar a servicio normal.

La secuencia debe seguir impacto comercial y dependencia técnica. Algunos servicios base deben volver antes que aplicaciones, con justificación. Examine si equipos conocen orden y requisitos y coordinan trabajo paralelo. Procedimientos contradictorios pueden provocar acciones inseguras, como restaurar sistemas dependientes con datos inconsistentes.

El plan explica cómo informar estado y escalar. Quienes deciden necesitan servicios afectados, brechas frente a metas, límites de recursos y alternativas. Separe hechos confirmados de estimaciones. Un tablero de infraestructura que omite validación comercial puede llevar a declarar recuperación prematuramente.

## Examine capacidad alterna y acceso

Evalúe estrategia de recuperación para cada componente crítico. El entorno alterno puede ser otra instalación, región, proveedor o reconstrucción. Determine capacidad, configuración, acceso del personal, rutas, datos y soporte. Verifique independencia suficiente del escenario de falla y considere costos y complejidad de mantenimiento.

Las cuentas y credenciales de emergencia necesitan atención especial. Revise creación, custodia, aprobación, monitoreo, rotación y evaluación posterior al uso. Deben estar disponibles para personal autorizado si fallan servicios normales, pero no expuestas ampliamente ni guardadas solo dentro del sistema protegido. Compruebe que la ruta conserve atribución y evidencia.

Considere claves de cifrado, certificados, respaldos de configuración, artefactos, licencias y herramientas. Un servidor restaurado quizá no atienda usuarios si venció un certificado o falta una ruta externa. Inventaríe requisitos y pruebe acceso desde entorno alterno.

## Valide procedimientos y datos

Los procedimientos deben ser exactos, ordenados y utilizables. Revise pasos de consola cuando corresponda y pruébelos bajo controles. Compruebe entradas, resultados, errores, decisiones y reversión. Un manual copiado de un entorno antiguo puede fallar después de cambios arquitectónicos.

Restaurar datos requiere elegir punto y validar integridad. Determine cómo se evita sobrescribir datos buenos, conciliar transacciones y coordinar sistemas dependientes. Una réplica puede estar al día y contener datos dañados. Un respaldo puede ser válido y tardar en transferirse. La gerencia debe conocer disyuntivas por escenario.

La restauración incluye pruebas de extremo a extremo. Confirme inicio, identidad, integraciones, coherencia, monitoreo y transacciones prioritarias. Use datos de prueba o salvaguardas para no afectar clientes. Defina quién acepta recuperación y qué evidencia respalda la decisión.

## Ejercite y mantenga el plan

Los ejercicios prueban objetivos y supuestos realistas. Restauración de componente, conmutación o escenario coordinado revelan problemas distintos. Revise alcance, participantes, límites, duración, hallazgos y acciones. Si una conmutación real es demasiado riesgosa, una mesa aún puede probar autoridad y dependencias, pero declare sus límites.

En el escenario, un ejercicio debe simular pérdida de identidad normal y pedir a respondedores acceso de emergencia controlado. Verifique monitoreo y registros y luego pruebe secuencia de recuperación. Confirmar que existe una credencial sellada no demuestra que personal la obtenga y use bajo presión.

Actualice planes tras pruebas, incidentes y cambios materiales. Revise propiedad, calendario, versiones, distribución y retiro de copias viejas. Si un proveedor cambia responsabilidades o se migra una región, revise el plan y contactos. Los hallazgos necesitan responsables, fechas y evidencia de cierre.

| Evidencia de recuperación | Enfoque de auditoría | Límite posible |
| --- | --- | --- |
| Manual | Pasos, requisitos previos, responsable | Documento vigente puede no estar probado |
| Registro de conmutación | Funcionó una ruta alterna definida | Puede omitir transacciones comerciales |
| Evidencia de restauración | Se recuperaron y cargaron datos | No prueba servicios dependientes |
| Revisión de acceso | Se gobiernan credenciales | No prueba disponibilidad en falla |
| Registro de acciones | Se asignaron brechas | El cierre necesita evidencia de eficacia |

## Concluya sobre capacidad de recuperación

Combine revisión de plan con observaciones, evidencia técnica, ejercicios, datos de proveedor y validación comercial. Confirme que procedimientos coincidan con arquitectura y metas estén aprobadas. Informe supuestos sin sustento, dependencias faltantes y capacidad no probada con precisión. No infiera eficacia de una sola prueba de infraestructura.

Ante la falla de alojamiento, gerencia debe resolver dependencia de identidad y demostrar la ruta alterna. También debe validar recuperación en la secuencia requerida y conservar evidencia de uso de emergencia. La recomendación puede pedir credenciales independientes, procedimiento controlado y ejercicio que pruebe acceso y servicio comercial.

## Controle el regreso a operación normal

El plan debe explicar cómo decidir si el entorno primario es seguro. La decisión puede depender de eliminar causa, conciliar datos, revisar seguridad, capacidad, monitoreo y aceptación. Regresar pronto puede reintroducir falla o dividir transacciones. Mantener el alterno demasiado tiempo puede agotar capacidad o crear problemas de licencia y soporte.

Revise cómo se preservan cambios hechos durante operación alterna. Identifique copia autoritativa, corte de transacciones, responsable de conciliación y resolución de conflictos. Muestree ejercicio o incidente en modo degradado. Confirme quién aprobó la transición, qué validación ocurrió y qué riesgo pendiente quedó.

:::exam-lens Pruebe el camino a través de la falla
Evalúe alcance, autoridad, secuencia, capacidad alterna, dependencias, acceso, integridad, validación y seguimiento de ejercicios. El plan debe funcionar cuando los servicios ordinarios no están disponibles.
:::
