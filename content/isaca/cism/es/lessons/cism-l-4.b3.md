---
id: cism-l-4.b3
exam: cism
lang: es
title: Contenga incidentes sin ampliar el daño al negocio
summary: Elija acciones oportunas y proporcionales que limiten propagación y protejan servicios y evidencia.
---
## Limite propagación y proteja operación esencial

La contención evita que un incidente se extienda o cause más daño. Es una decisión inmediata con incertidumbre. Opciones: aislar equipo, deshabilitar cuenta, restringir ruta, bloquear servicio o aumentar vigilancia. La elección depende de amenaza, evidencia, impacto, seguridad y autoridad.

La planta tiene una estación afectada y operaciones quiere desconectar toda la red. Puede detener comunicación, pero interrumpir controles de producción o seguridad. Seguridad comprueba con rapidez función, conducta, conexiones e indicadores de propagación. El comandante coordina con operaciones y seguridad física antes de fijar alcance.

Actúe a tiempo y proporcionalmente. Esperar puede aumentar daño. Ser demasiado amplio puede crear caída o destruir evidencia. Use acciones preaprobadas que encajen. Escale si impacto excede autoridad o seguridad y producción requieren decisión ejecutiva.

## Elija nivel adecuado

La contención puede ser local o amplia. Aísle un endpoint si no soporta función crítica. Restrinja identidad comprometida, bloquee ruta maliciosa o aísle sitio si evidencia muestra propagación y riesgo justifica interrupción.

| Opción | Beneficio | Riesgo |
| --- | --- | --- |
| Aislar equipo | Limita propagación local | Interrumpe función o retira evidencia |
| Restringir cuenta | Detiene uso indebido | Bloquea identidad crítica |
| Bloquear ruta | Evita comunicación | Afecta tráfico ajeno |
| Aislar sitio | Limita propagación amplia | Interrumpe seguridad y producción |
| Aumentar vigilancia | Mantiene servicio y recoge datos | Puede dejar amenaza activa |

Antes de actuar, indique efecto esperado, reversión, autorización y verificación. Si urge, use ruta de emergencia documentada. Que un comando termine no demuestra contención: revise conducta y estado del servicio.

## Preserve evidencia durante contención

La contención cambia sistemas. Aislar altera red; suspender cuenta cambia sesiones; reconstruir borra artefactos. Coordine con investigadores para preservar lo posible. No retrase salvaguarda crítica para recoger todo, pero registre cambio y hora.

En la planta, capture alertas, procesos, conexiones y hora antes de aislar si el líder considera seguro y práctico. Registre identidad del dispositivo, dueño, lugar y acción. Ante peligro a seguridad, contenga primero y preserve después.

Use expediente para aprobación y resultados: quién pidió, quién autorizó, alcance, evidencia y verificación. Esto facilita revisión y reversión segura.

## Coordine dueños técnicos y del negocio

Se necesita conocimiento técnico y contexto. Seguridad entiende indicadores; operaciones conoce dependencias; dueño mide efecto; legal o privacidad orienta evidencia y comunicación.

Consultar no debe crear demora innecesaria. Defina contactos y acciones anticipadas. Si la acción cae en autoridad delegada, actúe y notifique. Si excede umbral, escale opciones y urgencia.

La planta puede tener segmento aislado que bloquea estación y mantiene comunicación del controlador. Operaciones confirma dependencia, seguridad revisa indicador y comandante autoriza una acción acotada con revisión posterior.

## Verifique y adapte

Después revise si paró actividad, si afecta otros sistemas y si el servicio sigue seguro. Vigile rutas alternas e indicadores. Actualice alcance cuando cambie evidencia.

Si la primera acción no basta, amplíe o cambie contención. Si causa daño imprevisto, revierta o use otro control. Registre por qué cambia decisión. El plan permite reevaluar.

Asigne dueño y condición de salida a restricciones temporales. No deje cuenta o ruta bloqueada indefinidamente. Antes de quitar contención, coordine recuperación y dueños. Confirme tratamiento de amenaza y seguridad del acceso.

## Aplique el enfoque del examen

Evalúe propagación, evidencia, efecto de servicio, seguridad y autoridad. Elija acción eficaz más limitada que proteja operación, salvo evidencia para medidas amplias. Documente y verifique resultado.

No aísle todo por una alerta ni espere certeza perfecta ante daño creíble. La respuesta es proporcional, coordinada y se adapta a evidencia.

:::brief Aislamiento de planta
El líder confirma aislamiento de una estación por control segmentado que conserva monitoreo de producción. Revisa equipos vecinos, registra la acción y fija revisión. Aislamiento más amplio queda disponible si aparece propagación.
:::

## Prepare opciones antes del evento

Defina acciones frecuentes por servicio. Una guía puede indicar qué cuenta se suspende, qué segmento se aísla y qué requiere aprobación del dueño. Fije límites y reversión. Responde rápido sin dar autoridad ilimitada.

Revise opciones con operaciones y seguridad. Equipo aparentemente común puede apoyar vigilancia productiva o comunicaciones de emergencia. Mantenga inventario exacto y dependencias críticas. Si no se sabe el dueño, escale pronto en vez de apagar todo.

Después concilie cambios temporales. Retire cuentas de emergencia, restaure rutas aprobadas y cierre excepciones cuando se entienda amenaza y servicio. El registro apunta al dueño de retorno normal y evidencia revisada.

## Ejemplo práctico: contener una cuenta de proveedor

Una cuenta de proveedor comienza a consultar registros de clientes desde una subred de soporte. La cuenta se usa en un proceso por lotes, así que deshabilitarla de inmediato podría detener el procesamiento de pedidos. El líder del incidente solicita registros recientes de autenticación, consultas y tareas mientras el responsable del servicio confirma la dependencia empresarial.

El equipo encuentra dos sesiones: una desde la pasarela de soporte aprobada y otra desde una dirección nueva. Conserva los registros de ambas, bloquea la nueva dirección en la pasarela y revoca solo la sesión sospechosa. Contacta al proveedor mediante la ruta alternativa del contrato. No supone que todas las acciones sean seguras solo porque se originan en la pasarela aprobada.

El responsable del servicio confirma que el proceso por lotes puede continuar con una identidad limitada a lectura mientras el proveedor investiga. Seguridad monitorea la cuenta y comprueba si la sesión sospechosa accedió a registros fuera de su alcance. Operaciones valida que el procesamiento de pedidos siga disponible después del cambio.

La decisión de contención registra autoridad, alcance, efecto esperado en el servicio y hora de revisión. Si vuelve la sesión sospechosa o falla la ruta restringida, el siguiente paso preaprobado es suspender la identidad del proveedor y escalar el impacto en el servicio.
