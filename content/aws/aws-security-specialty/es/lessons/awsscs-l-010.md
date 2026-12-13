---
exam: aws-security-specialty
lang: es
id: awsscs-l-010
title: Prepare a las personas, los procesos y la tecnología para la respuesta
summary: Defina quiénes responderán, la autoridad para tomar decisiones, los accesos y el manejo de evidencias antes de que
  ocurra un evento de seguridad.
---

## Escenario

Una empresa regional de servicios de salud tiene GuardDuty habilitado en sus cuentas de producción, pero nadie atendió una detección fuera del horario laboral durante 47 minutos. El ingeniero de guardia no sabía quién podía aislar la carga de trabajo afectada, dónde se conservaban los registros ni si el propietario de la aplicación podía aprobar una interrupción. El director de seguridad solicita un plan de respuesta que pueda usarse en todas las cuentas y probarse antes del próximo incidente.

## Lo que necesita saber

### La preparación es una capacidad diseñada

AWS organiza la respuesta a incidentes en torno a la preparación, las operaciones y las actividades posteriores al incidente. La preparación abarca a las personas, los procesos y la tecnología. Estos elementos deben funcionar en conjunto. Una alerta no sirve si nadie se hace cargo de ella. Un respondedor designado no puede actuar si nunca se probó su acceso. Un manual de procedimientos no es seguro si supone una arquitectura que ha cambiado. Desarrolle la capacidad de respuesta antes de que ocurra un evento y revísela cuando cambien los sistemas y el personal.

La preparación de las personas identifica al comandante del incidente, al responsable de seguridad, al propietario de la carga de trabajo, al contacto de comunicaciones y a quienes tienen autoridad para tomar decisiones. Defina contactos principales y suplentes, reglas de escalamiento y expectativas para los traspasos. Un equipo pequeño puede asignar varios roles a una persona, pero el plan debe indicar qué decisiones requieren la aprobación de otra persona. Por ejemplo, el responsable de seguridad puede poner en cuarentena una instancia sospechosa, mientras que el propietario del servicio decide si se detiene un servicio orientado a los clientes. Evite depender de un solo empleado o de un solo buzón.

La preparación de los procesos describe cómo una señal se convierte en un incidente gestionado. Debe definir los criterios de gravedad, el manejo de evidencias, las notificaciones internas, las aprobaciones y el cierre. Un plan de incidentes no es una lista de productos de AWS. Explica quién hace qué cuando la información está incompleta. Mantenga manuales de procedimientos concisos para las acciones repetibles y una ruta de decisión para los casos que requieren criterio. Incluya cómo registra el equipo las marcas de tiempo, la cuenta y la Región afectadas, los identificadores de los recursos y las acciones realizadas.

La preparación de la tecnología proporciona visibilidad confiable y capacidad de acción autorizada. Confirme que los controles de detección generen hallazgos, que los registros necesarios lleguen a un destino protegido y que quienes responden puedan consultarlos. Confirme que quienes responden puedan acceder a las cuentas y herramientas necesarias para la investigación. Use rutas de acceso dedicadas con privilegios mínimos. Pruebe el método de acceso real, incluidas la asunción de roles y la escalación de emergencia, en lugar de suponer que una política es correcta porque existe.

### La contención debe preservar opciones

El plan debe distinguir la contención de la erradicación y la recuperación. La contención limita el impacto y, a la vez, conserva información suficiente para entender lo ocurrido. Deshabilitar una clave de acceso expuesta puede ser adecuado, pero eliminar una instancia potencialmente comprometida antes de recopilar evidencias volátiles puede destruir contexto útil. El aislamiento de red, las instantáneas, la revocación de credenciales y la interrupción del servicio tienen efectos distintos. Adapte las acciones al tipo de incidente y registre el motivo de la elección.

La respuesta en la nube abarca distintas cuentas y Regiones. El plan debe identificar la cuenta central de seguridad, las cuentas de las cargas de trabajo, el archivo de registros y las configuraciones de administrador delegado. Debe explicar cómo encuentran quienes responden al propietario de una cuenta y quién puede aprobar una acción que afecta la infraestructura compartida. Un equipo central puede coordinar la respuesta sin tener permisos permanentes de escritura amplios en todas las cuentas.

### Revisar después de las operaciones

El trabajo posterior al incidente convierte los resultados de la respuesta en cambios. Registre qué funcionó, qué traspasos se demoraron y si las evidencias fueron suficientes. Asigne responsables y fechas a las mejoras. Un ejercicio que revela falta de acceso solo es útil si se corrige la brecha y se vuelve a probar. Mantenga actualizadas las versiones del plan y las referencias a la arquitectura. Considere los cambios en la estructura de las cuentas, los servicios y la titularidad de los equipos como motivos para revisar el plan.

## Cómo funciona en la práctica

La empresa de salud empieza por trazar la ruta de una alerta. La entrega de un hallazgo de GuardDuty genera un evento. La cola de seguridad asigna un analista. El analista valida el hallazgo, abre un registro del incidente y avisa al comandante del incidente en un caso de gravedad alta. El comandante confirma el alcance con el propietario de la carga de trabajo. Se elige una acción de contención de una tabla de decisiones documentada. El custodio de evidencias verifica los registros pertinentes y anota los identificadores antes de que comience la recuperación.

El equipo redacta una matriz de contactos y autoridades de una página. Un respondedor de seguridad puede deshabilitar una clave de acceso comprometida y aplicar un control de cuarentena aprobado. El propietario de la carga de trabajo aprueba detener una base de datos de producción. El comandante del incidente puede declarar un incidente y coordinar una respuesta entre equipos. Se notifica a los contactos legales y de privacidad de acuerdo con los umbrales internos de la empresa. Cada rol tiene un suplente y una vía de contacto probada.

Para cada servicio importante, el equipo guarda una breve ficha de arquitectura: ID de cuenta, Región, propietario, dependencias críticas, clasificación de datos, ubicaciones de registros y ruta de recuperación. La ficha no contiene credenciales. Dirige a quienes responden al archivo de registros protegido y al procedimiento documentado para asumir roles. El equipo comprueba que quienes responden puedan acceder al destino de los registros y que los operadores habituales de las cargas de trabajo no puedan modificarlo.

Un plan de respuesta puede usar esta secuencia de decisiones:

```text
Validate finding and affected resource
  -> classify severity and assign incident commander
  -> preserve relevant evidence
  -> select containment action with service owner
  -> verify containment and monitor for spread
  -> remove cause and recover from known-good state
  -> document decisions, gaps, and follow-up owners
```

Esta secuencia es una guía, no un proceso rígido en cascada. Si la contención falla o aparecen nuevos indicadores, vuelva al análisis. AWS describe la detección, el análisis, la contención, la erradicación y la recuperación como fases que pueden repetirse y no necesariamente ocurren una sola vez ni en una secuencia estricta. Registre por qué el equipo volvió a una fase anterior.

Durante la primera revisión, el analista descubre que el número del contacto suplente está desactualizado y que el rol de seguridad no puede leer el archivo de registros en una Región. El plan no está listo solo porque el documento esté completo. El responsable de operaciones actualiza el directorio de contactos; el equipo de la nube concede la ruta de acceso de lectura aprobada; un ejercicio posterior demuestra que ambos cambios funcionan. Haga un seguimiento de estos hallazgos como brechas de preparación operativa, separados de los hallazgos de seguridad sobre una amenaza real.

### Comparar los componentes del plan

| Componente | Responde a | Evidencias que deben mantenerse actualizadas |
|---|---|---|
| Personas | ¿Quién dirige, aprueba, investiga y comunica? | Roles principales y suplentes designados, ruta de escalamiento |
| Proceso | ¿Cómo se clasifica y gestiona un evento? | Reglas de gravedad, puntos de decisión, plantilla de registro |
| Tecnología | ¿Qué datos y acciones están disponibles? | Rutas de registros, acceso mediante roles, herramientas y controles probados |
| Mejora | ¿Cómo se corrigen las brechas? | Hallazgos, responsables, fechas límite, resultados de nuevas pruebas |

## Errores comunes

- **Considerar que implementar una herramienta equivale a tener un plan completo.** Un detector no puede asignar autoridad ni aprobar una acción disruptiva. Defina los roles y las decisiones junto con la tecnología.
- **Suponer que la cuenta de administración puede hacerlo todo.** El acceso entre cuentas depende de la configuración de roles y políticas. Pruebe la ruta exacta aprobada para quienes responden.
- **Usar la misma respuesta para todos los eventos.** La exposición de credenciales, el malware y la exposición pública de datos requieren distintas opciones de contención. Use ramificaciones y criterios de decisión.
- **Destruir contexto durante la contención.** Eliminar o reconstruir un recurso demasiado pronto puede borrar evidencias. Preserve los artefactos pertinentes cuando la situación lo permita.
- **Dejar las mejoras en las notas de una reunión.** Asigne responsables y vuelva a probar las correcciones importantes. De lo contrario, persiste la misma brecha de acceso o de contactos.

## Enfoque del examen

- Relacione la preparación de las personas, los procesos y la tecnología con la preparación operativa.
- Distinga la preparación, las operaciones de respuesta a incidentes y la mejora posterior al incidente.
- Elija una contención que reduzca el impacto y, a la vez, preserve opciones para la investigación.
- Reconozca que la respuesta a incidentes en la nube abarca cuentas, Regiones, equipos y fuentes de evidencias.

## Resumen

- Un plan de respuesta conecta a las personas, los procesos y la tecnología antes de un evento.
- Los roles designados necesitan acceso probado, contactos actualizados y autoridad clara para tomar decisiones.
- La contención debe reducir el daño y, cuando sea viable, preservar evidencias útiles.
- Las fases de respuesta pueden repetirse cuando la nueva información modifica la investigación.
- Haga seguimiento de las brechas de preparación mediante asignación de responsables, corrección y nuevas pruebas.
