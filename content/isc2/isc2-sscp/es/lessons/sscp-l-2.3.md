---
id: sscp-l-2.3
exam: isc2-sscp
lang: es
title: "Ciclo de vida de gestión de identidad desde la incorporación hasta la salida"
summary: "['El ciclo de vida de identidad cubre petición, aprobación, provisión, cambios, revisión y retirada.', 'Los eventos de incorporación, movimiento y salida impulsan cambios de cuenta y acceso dentro de tiempos definidos.', 'Los registros de recursos humanos y contratos son fuentes autorizadas para cambios de identidad.', 'Las revisiones de acceso retiran derechos que los roles ya no necesitan, incluidos derechos dormidos.', 'Las cuentas de servicio y compartidas necesitan responsables, custodia y rotación como las identidades humanas.']"
---

## Escenario

Una persona empleada pasa de ventas a finanzas, conserva los antiguos recursos compartidos de archivos de ventas y las herramientas de informes, gana derechos de aprobación de pagos y nunca se recertifica en ninguno de los dos roles. Un mes después, una auditoría muestrea la cuenta y encuentra acceso dormido del trabajo anterior más una cuenta de servicio propiedad de la misma persona para un script de informes. Nadie cometió un solo error dramático. El ciclo de vida de identidad simplemente carecía de responsable para movimientos, revisiones o cuentas de servicio. Esta lección expone el ciclo de vida completo para que el acceso siga a la persona con exactitud en cada cambio.

## Lo que necesita saber

### Etapas del ciclo de vida y fuentes autorizadas

La gestión de identidad sigue a las personas mientras se incorporan, se mueven y se marchan. Los procesos de incorporación crean cuentas y acceso básico para el rol nuevo tras la aprobación. Los procesos de movimiento ajustan los derechos cuando cambian las funciones, retirando derechos viejos a medida que se conceden otros nuevos. Los procesos de salida desactivan y después eliminan cuentas, revocan sesiones y tokens, recuperan dispositivos y cierran el acceso físico. Las fuentes autorizadas alimentan estos eventos: registros de recursos humanos para personas empleadas, gestión de contratos para contratistas y un registro de personas responsables de servicios para identidades no humanas. Alimentar el ciclo de vida desde peticiones por correo electrónico y la memoria garantiza la deriva, porque los movimientos y salidas que nadie reenvía nunca se convierten en tickets. Las alimentaciones automatizadas desde la fuente autorizada, con confirmación gerencial para derechos por rol, mantienen alineados el registro de la persona y el registro de la cuenta. Los enunciados de examen señalan el fallo del ciclo de vida con frases como cambió de equipo el año pasado, acceso temporal que permaneció o contratista que se marchó en primavera. La respuesta repara la alimentación de eventos o el paso de movimiento, no solo la cuenta infractora.

### Diseño de provisión y derechos

La provisión crea cuentas con el menor acceso que el rol necesita el primer día, usando plantillas ligadas a familias de puestos en lugar de copiar manualmente desde una cuenta predecesora. Copiar una cuenta de una persona que se marcha es rápido e hereda en silencio años de derechos acumulados que nada tienen que ver con el trabajo nuevo. Las plantillas por rol, las peticiones progresivas de acceso y la aprobación gerencial para derechos sensibles evitan esa herencia. El acceso de emergencia sigue una vía separada y alarmada con vencimiento, para que la urgencia no normalice el privilegio permanente. El diseño de derechos separa también la identidad de autenticación de los derechos de aplicación. Una identidad puede tener muchos roles, y las revisiones deben examinar cada rol en cada aplicación. Los proyectos temporales conceden acceso acotado en el tiempo con una persona responsable que confirma la terminación. Las opciones de examen que copian cuentas, conceden membresía amplia en grupos por comodidad o permiten que las personas solicitantes aprueben su propio acceso fallan la disciplina de provisión. Elija el privilegio mínimo con plantillas y aprobaciones acordes con la sensibilidad, y rastree cada derecho permanente hasta una función vigente.

### Revisiones, acceso dormido y movimientos

El acceso se acumula porque las adiciones se piden a voz alta mientras las retiradas no son trabajo de nadie. Las revisiones periódicas piden a las personas propietarias de cuentas y a las gerencias que recertifiquen los derechos, y los informes de acceso dormido sacan a la luz cuentas sin uso durante largos periodos. Las personas que se mueven son el grupo de mayor riesgo porque los derechos viejos y nuevos se solapan durante la transición y después persisten. Una lista de comprobación de movimiento debe conceder el acceso al rol nuevo, revocar el acceso al rol viejo en una fecha declarada, transferir archivos y cuentas de servicio en propiedad, y recapacitar en las funciones nuevas. Las cuentas humanas dormidas se desactivan con rapidez; las cuentas de servicio dormidas se investigan antes de eliminarlas porque las dependencias ocultas se rompen en silencio. Las revisiones fallan cuando quienes certifican firman listas largas sin mirar. Muestrear evidencia, resaltar derechos sensibles y señalar derechos sin uso dan sentido a las revisiones. Los enunciados de examen sobre auditorías que encuentran acceso excesivo suelen querer un ciclo de revisión más manejo de movimientos y limpieza de dormidos, con responsables y fechas. La cuenta que nadie puede explicar es el hallazgo, aunque la persona que la creó actuara con sensatez en su momento.

### Cuentas de servicio e identidades compartidas

Las aplicaciones, los planificadores y las integraciones se ejecutan como cuentas de servicio que pueden tener derechos potentes sin que ninguna persona humana vigile. Cada identidad de servicio necesita una persona responsable nombrada, un registro de propósito, secretos en custodia, rotación según calendario y tras la salida de personal, y monitorización como una cuenta humana. Las cuentas humanas compartidas son peores: varias personas usan una identidad, de modo que los registros no pueden atribuir acciones y la retirada al marcharse se vuelve conjetura. Cuando el acceso compartido resulta inevitable durante una transición, añada responsabilidad individual mediante registros de sesión y retire el uso compartido en cuanto exista una vía de cuentas nombradas. Las identidades de robots y API siguen las mismas reglas, con tokens limitados, vencimiento y alertas ante volúmenes inusuales. Las cuentas de servicio huérfanas propiedad de personas que se marchan son un hallazgo clásico de auditoría y una vía clásica de ataque. Las respuestas de examen deben inventariar identidades no humanas junto a las personas, asignar responsabilidades que sobrevivan a los cambios de personal y rotar secretos cuando se marchan los custodios. La completitud del ciclo de vida de identidad se mide por las cuentas que nadie recuerda haber creado.

## Cómo funciona en la práctica

La empresa corrige el caso de movimiento con una lista de comprobación y un extracto de revisión. Las acciones sobre cuentas siguientes se registraron contra el registro de la persona empleada.

```text
Mover record, sales to finance, effective date agreed with both managers
Granted for new role:
  Finance applications group, payment approval step 1 (limit recorded)
  Finance file shares for current duties only
Removed for old role:
  Sales reporting tools and sales shares, removal date set 5 working days after move
  Sales distribution lists changed to finance lists
Transferred ownership:
  Reporting script service account owner changed to finance systems lead
  Script secret rotated, old value retired, job tested after rotation
Review scheduled:
  Access recertification in 30 days with new manager, dormant check included
  Leaver feed confirmed active from human resources record, no manual ticket needed
```

La lista de comprobación de movimiento ataca directamente la acumulación: los derechos nuevos llegan con fechas de retirada de los viejos, las cuentas de servicio en propiedad cambian de custodio y una recertificación a los treinta días atrapa lo que el movimiento perdió. La alimentación autorizada de recursos humanos retira la memoria del manejo de salidas, mientras la rotación de secretos cierra la vía por la que un custodio ya salido conserva acceso al script. Observe el límite de aprobación de pagos registrado junto a la concesión. Los derechos necesitan límites, no solo nombres de grupo. En los enunciados de examen, siga a la persona a través de los eventos. Incorporación sin plantillas, movimiento sin retirada, salida sin desactivación y cuentas de servicio sin responsables son cuatro formas de la misma brecha del ciclo de vida.

### Comparación

| Evento | Acción sobre la cuenta | Evidencia de que ocurrió |
| --- | --- | --- |
| Incorporación | Crear identidad y acceso con plantilla de rol | Petición aprobada enlazada al registro autorizado |
| Movimiento | Conceder rol nuevo, retirar rol viejo en una fecha | Lista de comprobación con la conformidad de ambas gerencias |
| Salida | Desactivar con prontitud, revocar sesiones y después eliminar | Marca temporal de alimentación y registro de revocación de sesiones |
| Cuenta dormida | Desactivar e investigar antes de retirar | Informe de último inicio de sesión con decisión de la persona responsable |
| Sale la persona responsable de una cuenta de servicio | Transferir responsabilidad y rotar secretos | Actualización del registro más registro de rotación |

El acceso debe seguir eventos autorizados con fechas y responsables. La memoria manual no es un paso del ciclo de vida, y los movimientos necesitan fechas de retirada tan firmes como las de concesión.

## Errores comunes

- Copiar una cuenta predecesora para una incorporación e heredar años de derechos acumulados.
- Conceder acceso al rol nuevo a personas que se mueven mientras los derechos del rol viejo permanecen abiertos sin límite.
- Depender de correos reenviados para eventos de salida en lugar de una alimentación autorizada.
- Firmar revisiones de acceso con listas largas y sin comprobaciones de cuentas dormidas.
- Ignorar cuentas de servicio propiedad de personas que se marchan y sus secretos sin rotar.

## Enfoque del examen

- Impulse las acciones de incorporación, movimiento y salida desde registros autorizados con tiempos definidos.
- Realice la provisión desde plantillas de rol con aprobaciones acordes con la sensibilidad de los derechos.
- Retire derechos viejos a personas que se mueven y recertifique el acceso incluidas cuentas dormidas.
- Inventarie identidades de servicio y compartidas con responsables, custodia y rotación.
- Revoque sesiones y tokens a la salida, no solo al eliminar la cuenta.

## Resumen

- El ciclo de vida de identidad cubre petición, aprobación, provisión, cambios, revisión y retirada.
- Los eventos de incorporación, movimiento y salida impulsan cambios de cuenta y acceso dentro de tiempos definidos.
- Los registros de recursos humanos y contratos son fuentes autorizadas para cambios de identidad.
- Las revisiones de acceso retiran derechos que los roles ya no necesitan, incluidos derechos dormidos.
- Las cuentas de servicio y compartidas necesitan responsables, custodia y rotación como las identidades humanas.
