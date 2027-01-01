---
id: crisc-l-4B1
exam: crisc
lang: es
title: "Elegir controles de un marco sin tratar el catálogo como una lista de verificación"
summary: "Separa los conceptos de seguridad, los marcos, los estándares y los catálogos de controles, y muestra cómo seleccionar y probar controles a partir de objetivos de riesgo y control."
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
---

:::brief La hoja de cálculo de 400 controles de Calder Manufacturing

Calder Manufacturing se prepara para una auditoría de certificación en diez semanas. El nuevo director de seguridad de la información pide el entorno de control y recibe una hoja de cálculo con 412 controles copiados de un catálogo publicado. El sesenta por ciento de las filas no tiene responsable, referencia de riesgo ni resultado de prueba. El equipo anterior contaba las filas como progreso. El auditor hará una pregunta distinta: qué riesgos abordan estos controles y qué evidencia muestra que funcionan. Piden al profesional de riesgo reconstruir la selección y la cadena de evidencia antes de que se abra la ventana de auditoría.

:::

## Conceptos, marcos y estándares son herramientas distintas

Un concepto de seguridad es una idea sobre cómo funciona la protección. Confidencialidad, integridad y disponibilidad son conceptos. Privilegio mínimo, defensa en profundidad y separación de funciones son conceptos. Guían el diseño y no le dicen qué producto comprar ni qué control probar.

Un marco organiza el trabajo. Se describe el NIST Cybersecurity Framework como una forma para que las organizaciones afinen su comprensión del riesgo de ciberseguridad y fortalezcan cómo lo manejan. Da una estructura común para resultados, perfiles y prioridades. Un marco no es una certificación y no reemplaza las decisiones de riesgo de la propia organización.

Un estándar declara un requisito. Una línea base de configuración, una regla de contraseñas o un perfil de cifrado es un estándar. Los estándares son donde los conceptos se vuelven comprobables. Un control es el mecanismo que implementa el requisito: un ajuste de configuración, una revisión, un registro, una copia de seguridad, un módulo de capacitación o una barrera física.

La hoja de cálculo de Calder redujo los cuatro a una sola lista. Por eso las filas no tenían referencia de riesgo. Un control copiado de un catálogo es un mecanismo sin propósito. Cuando el auditor pregunta por qué existe, la única respuesta honesta es que el catálogo lo contenía.

## Un marco organiza el trabajo de riesgo; no certifica el resultado

El NIST Cybersecurity Framework tiene un centro de recursos para la versión 2.0 y se construye en torno a resultados que una organización puede mapear a sus propios riesgos. Un equipo puede usarlo para estructurar un programa, comparar el estado actual y el objetivo y presentar un informe a la junta. No le dice al equipo que un control particular sea suficiente para un sistema particular.

NIST SP 800-53 Rev. 5 es una colección de controles para seguridad y privacidad, escrita para sistemas de información y las organizaciones que los operan. La publicación declara que sus controles se pueden ajustar y adaptar, y que las organizaciones los aplican mediante un proceso de gestión de riesgos que cubre toda la empresa. Esa frase es la clave para usarlo bien. El catálogo ofrece opciones. La organización aporta el contexto de riesgo, la adaptación y la evidencia.

Adaptar significa decidir qué controles aplican, cuáles se heredan de un proveedor común, cuáles no son aplicables y cuáles necesitan una medida compensatoria. Cada decisión necesita una razón y un responsable. Un control marcado como no aplicable sin una razón es un hallazgo, no una decisión.

## Seleccione controles a partir de objetivos de riesgo y control

La selección de controles comienza con un riesgo y un objetivo de control. El objetivo de control es una declaración del resultado que el proceso debe lograr. El riesgo describe qué podría ocurrir sin él. El control es el mecanismo elegido para alcanzar el objetivo a un costo aceptable.

Una secuencia simple mantiene visible la lógica:

1. Declare el riesgo en términos de negocio, con el activo, la amenaza y el impacto.
2. Escriba el objetivo de control como el resultado deseado.
3. Enumere controles candidatos, incluidas opciones preventivas, detectivas y correctivas.
4. Elija el diseño que se ajuste al riesgo y al entorno operativo.
5. Asigne un dueño del control y registre la evidencia que producirá el responsable.
6. Decida cómo y cuándo se probará el control.

Los controles preventivos detienen un evento. Los controles detectivos lo encuentran. Los controles correctivos reducen el efecto después de que ocurre. Una selección madura suele combinarlos. Un proceso de cambio de pagos podría requerir verificación por devolución de llamada (preventiva), revisión de registros de cambios (detectiva) y un procedimiento de reversión (correctiva). Un solo control rara vez cubre todo el riesgo.

Los controles comunes merecen atención especial. Si un servicio central de identidad aplica autenticación para diez aplicaciones, un control respalda diez riesgos. Registre la herencia para que un evaluador pueda ver tanto el control compartido como la dependencia local de él.

## Ejemplo trabajado: reconstruir la matriz de Calder

El equipo de riesgos elige una unidad de negocio y reconstruye su vista de controles a partir de cuatro riesgos. La tabla conecta cada riesgo con un objetivo, un control y evidencia. El dueño del control se nombra en el registro para cada fila.

| Riesgo | Objetivo de control | Control seleccionado | Tipo | Evidencia |
|---|---|---|---|---|
| El acceso remoto de proveedores no se revisa | El acceso se concede solo a proveedores aprobados en ventanas aprobadas | Acceso remoto con tiempo limitado y ticket de aprobación | Preventivo | Muestra de tickets y registro de acceso |
| Cambio no autorizado en producción | Los cambios llegan a producción solo después de aprobación y pruebas | Registro de cambio con revisión por pares y plan de reversión | Preventivo y detectivo | Registros de cambio y resultados de pruebas |
| La copia de seguridad no se puede restaurar | La recuperación cumple el objetivo acordado | Prueba de restauración trimestral con tiempo medido | Detectivo | Informe de prueba con tiempo transcurrido |
| Cuenta de administrador compartida | Las acciones son atribuibles a una persona | Cuentas con nombre y registro de sesiones privilegiadas | Preventivo y detectivo | Registros de sesión y revisión de accesos |

La tabla hace más que enumerar controles. Da al auditor una ruta del riesgo al objetivo, al mecanismo y a la evidencia. En la fila de cambio en producción, el registro de cambios y los resultados de las pruebas permiten al evaluador comprobar si hubo aprobación y pruebas.

El equipo luego revisa las filas restantes. Una fila que no puede nombrar un riesgo es un requisito legal o contractual, que debe etiquetarse como tal, o es ruido. El ruido no es inofensivo. Consume la atención de los responsables, infla la solicitud de evidencia y oculta los controles que importan.

## Zero trust como concepto de diseño para controles de acceso

Zero trust es un ejemplo útil de un concepto que cambia la selección de controles. NIST SP 800-207 declara que bajo zero trust un activo o una cuenta no recibe confianza automática solo por dónde está o de quién es. El acceso se decide por sesión, según la identidad, el estado del dispositivo y el recurso al que se llega.

Para Calder, ese concepto convierte un control de red en un problema de identidad y registro. En lugar de confiar en cada dispositivo de la red de la planta, el equipo pregunta qué usuarios y dispositivos necesitan qué aplicación, qué prueba que la solicitud es legítima y qué registro se conserva. Una regla de firewall puede seguir existiendo, pero ya no es el único punto de decisión.

El concepto no nombra un producto. Dos proveedores pueden afirmar que admiten zero trust e implementar distintos niveles de control de sesión. La selección de controles debe describir el resultado: autorización por sesión, privilegio mínimo, postura del dispositivo y registro. Luego la decisión de producto sigue al requisito, no al revés.

## Evidencia y eficacia operativa

Un control existe en papel cuando está documentado. Está implementado cuando está configurado. Opera eficazmente cuando produce el resultado esperado durante un periodo. Estos tres estados son distintos, y los auditores prueban el tercero.

La evidencia debe ser producida por el control como parte normal de su operación. Un ticket de cambio, un informe de restauración, una revisión de accesos o una extracción de registro es más sólido que una narrativa escrita para la auditoría. La selección de la muestra y los resultados de las pruebas deben mostrar quién probó, qué se examinó y qué se encontró.

Los mapeos entre marcos son útiles para planificar, pero no son prueba de equivalencia. NIST advierte que un mapeo o una tabla de correspondencia rara vez coincide exactamente, y que juzgar la relación puede implicar llamadas subjetivas. Un equipo que trata una tabla de mapeo como garantía exagerará su cobertura.

:::warning Un catálogo de controles no es un entorno de control

Una hoja de cálculo con 412 controles prueba que alguien puede copiar un estándar. No muestra que los controles aborden los riesgos de la organización, que los responsables los comprendan ni que operen. Cuando un auditor pide evidencia, una fila sin responsable y sin resultado de prueba es un hallazgo esperando una fecha. Reduzca la lista a los controles vinculados a un riesgo y un objetivo de control, asigne un responsable y registre cómo se probará cada uno.

:::

:::exam-lens Usar marcos, estándares y catálogos de seguridad en orden

Los conceptos de seguridad, los marcos, los estándares, los catálogos y los controles cumplen cada uno un papel distinto, y el trabajo es usarlos en el orden correcto. Un escenario puede describir un equipo que adopta un catálogo en bloque, una junta que trata un marco como una certificación o un auditor que pide evidencia de que un control documentado opera. La decisión suele ser comenzar por los objetivos de riesgo y control, adaptar el conjunto de controles, asignar propiedad y definir la evidencia. Las confusiones comunes incluyen tratar un marco como un estándar, tratar un catálogo como una lista de verificación, tratar un mapeo como equivalencia, tratar un control documentado como un control operativo y tratar zero trust como un producto en lugar de un principio de diseño de acceso.

:::

## De vuelta a la auditoría de Calder

Diez semanas después, Calder lleva 90 controles a la auditoría en lugar de 412. Cada uno está vinculado a un riesgo, un objetivo de control, un responsable y una fuente de evidencia. Las otras filas se mapearon a requisitos legales o contractuales o se retiraron con una nota. El auditor aún encuentra brechas, incluida una prueba de restauración que no se repitió después de un cambio de plataforma.

La diferencia es que las brechas ahora tienen forma. Cada una nombra el riesgo, el objetivo de control, el responsable y la evidencia que falta. El director de seguridad de la información puede financiar la corrección y rastrearla. Una copia de catálogo no podía hacer eso, porque nunca decía qué estaba tratando de proteger la organización.
