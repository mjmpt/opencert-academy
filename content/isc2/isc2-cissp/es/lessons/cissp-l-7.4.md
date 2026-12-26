---
id: cissp-l-7.4
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-7.4
lang: es
title: Aplicar los conceptos fundamentales de las operaciones de seguridad
summary: Necesidad de conocer, mínimo privilegio, separación de funciones y responsabilidades, gestión de cuentas privilegiadas, rotación de puestos,
  vacaciones obligatorias y acuerdos de nivel de servicio, aplicados a las operaciones diarias.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/need_to_know
  title: Need-to-know (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - need-to-know
- url: https://csrc.nist.gov/glossary/term/separation_of_duty
  title: Separation of duty (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - separation
- url: https://csrc.nist.gov/glossary/term/service_level_agreement
  title: Service level agreement (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - service level agreement
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Escenario
Un banco regional descubre que un administrador de TI con muchos años de servicio llevaba años leyendo en silencio el correo de los directivos. Era la única persona que administraba el sistema de correo, nunca se tomó más de dos días de permiso, aprobaba sus propios cambios y tenía derechos de administrador de dominio "porque era más fácil". Cuando por fin se tomó dos semanas de vacaciones por una boda familiar, su sustituto detectó una regla de reenvío que copiaba la bandeja de entrada del CEO a un buzón oculto. El consejo pregunta qué controles operativos básicos faltaban. La respuesta incluye la mayoría de los conceptos fundamentales de las operaciones de seguridad.
:::

## Lo que necesita saber
### Necesidad de conocer

La **necesidad de conocer** limita el acceso a la información a lo que una persona necesita para sus funciones actuales, aunque su autorización o su rol permitan más. Un administrador de correo necesita gestionar el sistema de correo, no leer los mensajes del CEO. La necesidad de conocer se aplica mediante el diseño de los accesos, la monitorización y, para el contenido sensible, controles técnicos como el cifrado que los administradores no puedan saltarse.

### Mínimo privilegio

El **mínimo privilegio** concede a usuarios, procesos y sistemas solo los permisos que necesitan para realizar sus tareas, y solo durante el tiempo necesario. En operaciones, esto significa cuentas de administrador separadas, roles de administración acotados (el administrador de correo no es administrador de dominio), elevación just-in-time y retirada periódica de los derechos que no se usan.

### Separación de funciones y de responsabilidades

La **separación de funciones (SoD)** divide una tarea sensible para que ninguna persona pueda completarla sola, reduciendo la probabilidad de fraude y error. Ejemplos: una persona solicita un cambio y otra lo aprueba; una persona crea un proveedor y otra aprueba los pagos; una persona escribe código y otra lo despliega. Una idea relacionada, el **control dual** (dual control), exige que dos personas actúen juntas, como dos llaves para una bóveda o dos aprobaciones para una transferencia grande. La SoD solo funciona si la **colusión** es más difícil que actuar solo, por lo que la monitorización y la rotación la respaldan.

### Gestión de cuentas privilegiadas

Las cuentas privilegiadas pueden cambiar sistemas y leer datos. Los controles incluyen un inventario de cuentas privilegiadas, identidades de administración separadas, guardado en bóveda y rotación de credenciales, grabación de sesiones, elevación just-in-time y revisiones frecuentes. La actividad privilegiada se registra en un sistema que los usuarios privilegiados no pueden alterar.

### Rotación de puestos y vacaciones obligatorias

La **rotación de puestos** traslada a las personas entre roles periódicamente. Reduce la dependencia de una sola persona, distribuye el conocimiento y dificulta los fraudes prolongados, porque un sucesor puede notar irregularidades. Las **vacaciones obligatorias** exigen que las personas en puestos sensibles se tomen un periodo consecutivo de ausencia, a menudo de una o dos semanas, durante el cual otra persona hace su trabajo. Los esquemas de fraude que necesitan atención diaria se descubren a menudo durante estas ausencias, exactamente como en el escenario.

### Acuerdos de nivel de servicio

Un **acuerdo de nivel de servicio (SLA)** es un contrato o acuerdo que define el nivel de servicio esperado entre un proveedor y un cliente, con objetivos medibles como la disponibilidad, los tiempos de respuesta y los tiempos de resolución de incidentes, y con consecuencias cuando no se cumplen. Términos relacionados: un **acuerdo de nivel operativo (OLA)** entre equipos internos, y **contratos de soporte** con los proveedores. En las operaciones de seguridad, los SLA cubren aspectos como el tiempo de respuesta a incidentes de seguridad, los plazos de parcheado, la retención de registros y la notificación de brechas por parte de los proveedores.

### Cómo encajan los conceptos

| Concepto | Riesgo que reduce | Ejemplo de control |
|---|---|---|
| Necesidad de conocer | Exposición innecesaria de datos | Acceso a buzones solo mediante un proceso aprobado y registrado |
| Mínimo privilegio | Uso indebido e impacto de un ataque | Roles de administración acotados, elevación JIT |
| Separación de funciones | Fraude y errores no detectados | Quien solicita un cambio y quien lo aprueba son personas distintas |
| Gestión de cuentas privilegiadas | Abuso de cuentas poderosas | Bóveda, grabación de sesiones, revisión |
| Rotación de puestos | Puntos únicos de conocimiento y fraude oculto | Rotación planificada cada 12 a 24 meses |
| Vacaciones obligatorias | Fraude oculto continuado | Dos semanas consecutivas de permiso al año |
| SLA | Expectativas poco claras con los proveedores | Objetivos de respuesta a incidentes y de notificación |

### Aplicar estos conceptos en un equipo pequeño

Las organizaciones pequeñas suelen decir que la separación de funciones es imposible con tres personas de TI. Es más difícil, pero no imposible. Use controles compensatorios: un responsable o un proveedor externo revisa los registros de la actividad privilegiada, los cambios necesitan la aprobación de una segunda persona aunque no sea técnica, y las acciones críticas, como los cambios en los pagos, requieren a dos personas del negocio. La automatización también ayuda, porque un pipeline de despliegue puede impedir que nadie suba código sin una revisión entre pares.

## Cómo funciona en la práctica

### El plan correctivo del banco

```text
1. Retirar el rol permanente de administrador de dominio al administrador de correo; crear un rol de
   administrador de correo acotado; administrador de dominio solo mediante JIT con aprobación.
2. Acceso a los correos de otros usuarios solo mediante una solicitud registrada y aprobada por
   jurídico o RR. HH.; alertas ante nuevas reglas de reenvío hacia buzones ocultos o externos.
3. Cambios en el sistema de correo: el solicitante y el aprobador deben ser personas distintas
   (forzado en la herramienta de tickets).
4. Un segundo administrador de correo formado; plan de rotación de puestos para los roles de
   infraestructura.
5. Dos semanas consecutivas obligatorias de vacaciones para el personal de TI privilegiado y para
   el personal de finanzas con autoridad de pago; accesos suspendidos durante las vacaciones.
6. Bóveda PAM y grabación de sesiones para todas las sesiones de administración; revisión mensual
   por parte de seguridad, no por los propios administradores.
7. Actualizar el SLA con el proveedor de correo gestionado: notificación de brechas en 24 h,
   registros de actividad de administración enviados al SIEM del banco.
```

### Comprobar que los controles funcionan

La auditoría interna toma una muestra de cambios para confirmar que el solicitante y el aprobador son distintos, revisa los registros de vacaciones para comprobar el cumplimiento de las vacaciones obligatorias y verifica que las alertas de reglas de reenvío llegan al SOC.

:::predict Un equipo pequeño de TI tiene un único administrador de correo con amplios privilegios permanentes, y ese mismo administrador puede solicitar y aprobar cambios. ¿Qué control debería implementar primero la dirección para reducir la exposición inmediata?
La dirección debe retirar los privilegios permanentes innecesarios y exigir una persona aprobadora distinta para los cambios sensibles. El administrador de correo puede usar un rol limitado para el trabajo rutinario y solicitar una elevación temporal de privilegios para una tarea que requiera más autoridad. Un gerente puede aprobar el cambio aunque no tenga conocimientos técnicos profundos, comprobando su propósito, alcance, horario y plan de reversión. Las acciones privilegiadas deben registrarse en un lugar que el administrador no pueda modificar y luego una persona independiente debe revisarlas. La rotación de puestos y las vacaciones obligatorias ayudan a revelar dependencias ocultas con el tiempo, pero hoy no sustituyen el mínimo privilegio ni la aprobación independiente. El equipo debe documentar una vía de emergencia con una segunda persona revisora después del evento, para que la urgencia no se convierta en una excepción rutinaria. Para una solicitud de mantenimiento de fin de semana, nombre a otro gerente que pueda aprobar el cambio y a una persona revisora que compare el registro de actividad con la solicitud. Documente cuándo vence el acceso temporal y confírmelo al cerrar la ventana.
:::

:::warning Errores comunes
- **Conceder derechos de administración amplios por comodidad.** Acote los roles y eleve los derechos solo cuando hacen falta.
- **Una persona que lo sabe y lo controla todo.** Crea un riesgo de fraude y un riesgo de disponibilidad a la vez.
- **Vacaciones obligatorias sin suspender el acceso.** Si la persona sigue entrando cada día, el encubrimiento continúa.
- **Separación de funciones que las herramientas no hacen cumplir.** La política por sí sola se evita con facilidad.
- **Administradores que revisan su propia actividad.** La revisión debe ser independiente.
- **SLA sin cláusulas de seguridad.** Incluya obligaciones de notificación, respuesta y aportación de evidencias.
:::

:::exam-lens Enfoque del examen
- Distingue la necesidad de conocer del mínimo privilegio.
- Aplique la separación de funciones y el control dual a un proceso.
- Explique cómo la rotación de puestos y las vacaciones obligatorias detectan el fraude.
- Describa los controles de gestión de cuentas privilegiadas.
- Explique los SLA, los OLA y las cláusulas de seguridad que deben incluir.
:::

## Resumen

- La necesidad de conocer limita la información; el mínimo privilegio limita los permisos y el tiempo.
- La separación de funciones impide que una persona complete sola una tarea sensible.
- Las cuentas privilegiadas necesitan inventario, bóveda, JIT, grabación y revisión independiente.
- La rotación de puestos y las vacaciones obligatorias sacan a la luz el fraude oculto y reducen el riesgo de depender de una persona clave.
- Los SLA fijan expectativas medibles de servicio y de seguridad con los proveedores.
- Haga cumplir estos conceptos en las herramientas y verifíquelos mediante auditoría.
