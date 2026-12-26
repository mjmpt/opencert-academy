---
id: cissp-l-5.5
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-5.5
lang: es
title: Gestionar el ciclo de vida del aprovisionamiento de identidades y accesos
summary: Altas, cambios y bajas impulsados por fuentes autorizadas, revisiones de acceso de las cuentas, acumulación de privilegios, control de
  la escalada de privilegios con PAM y JIT, cuentas de servicio y definición de roles.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/privileged_account
  title: Privileged account (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - privileged
- url: https://csrc.nist.gov/glossary/term/least_privilege
  title: Least privilege (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - least privilege
- url: https://csrc.nist.gov/glossary/term/just_in_time
  title: Just-in-time (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - just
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
Un auditor externo comprueba la separación de funciones en una empresa de distribución. Descubre a un empleado que pasó de cuentas por pagar a tesorería hace dos años. Esa persona sigue teniendo el rol de cuentas por pagar, que permite crear y editar proveedores, y ahora también tiene el rol de tesorería, que permite autorizar pagos. Una sola persona puede crear un proveedor falso y pagarle. Nadie hizo nada malo a propósito: el proceso de cambio de puesto añadió el acceso nuevo y nunca eliminó el antiguo. El auditor también encuentra 40 cuentas de servicio sin propietario y una cuenta de administrador de dominio compartida por tres personas. El CIO pide un rediseño del ciclo de vida que resuelva los tres hallazgos.
:::

## Lo que necesita saber
### El ciclo de vida de la identidad

La gestión de identidades y accesos acompaña a las personas y a los sistemas durante toda su relación con la organización. La forma abreviada habitual es **alta, cambio y baja** (joiner, mover, leaver).

| Etapa | Desencadenante | Acciones clave |
|---|---|---|
| Alta (aprovisionamiento) | Nuevo registro de empleado o contratista en RR. HH. o en el sistema de proveedores | Crear la identidad, asignar acceso base según el rol, aprobación del responsable y del propietario de los datos para todo lo demás |
| Cambio (movimiento) | Cambio de puesto, de equipo o ascenso | Conceder el acceso nuevo y retirar el antiguo al mismo tiempo; volver a comprobar la separación de funciones |
| Baja (desaprovisionamiento) | Despido, fin de contrato | Desactivar cuentas, revocar tokens, certificados, claves y credenciales; transferir la propiedad de los datos; recuperar los dispositivos |

El ciclo de vida debe **impulsarse desde una fuente autorizada**, normalmente el sistema de RR. HH., de modo que los cambios ocurran porque cambió el registro, no porque alguien se acordó de abrir un ticket.

### Las bajas en detalle

Las bajas normales se desactivan al final del último día. Las bajas **hostiles** o de alto riesgo se desactivan durante la reunión de despido o justo antes. Desactive primero y elimine después, para que se puedan gestionar las pistas de auditoría y la propiedad de los datos. La revocación debe incluir el acceso remoto, las cuentas de nube y de SaaS, las claves de API creadas por la persona y las credenciales compartidas que conocía, que deben rotarse.

### Acumulación de privilegios

La **acumulación de privilegios** (o acumulación de accesos) es la ganancia gradual de derechos por encima de la necesidad actual, normalmente por cambios de puesto sin retirada de accesos y por accesos temporales que nunca caducan. Viola el mínimo privilegio y crea conflictos de separación de funciones, como en el escenario.

### Revisiones de acceso de las cuentas

Las revisiones periódicas, también llamadas recertificación o atestación, piden a los propietarios que confirmen que cada cuenta y cada derecho siguen siendo necesarios.

- Cuentas de usuario: las revisan los responsables o los propietarios de los datos, a menudo cada trimestre o cada semestre.
- Cuentas privilegiadas: se revisan con más frecuencia y por una segunda línea, como seguridad.
- Cuentas de servicio y de sistema: las revisan sus propietarios nominales.

Las buenas revisiones muestran al revisor en lenguaje sencillo qué significa cada derecho, destacan los cambios y los conflictos, y retiran el acceso automáticamente cuando el revisor dice que no o no responde. El principal fallo es la aprobación automática, cuando los revisores aprueban todo sin mirar.

### Gestión de accesos privilegiados

Las cuentas privilegiadas pueden cambiar sistemas, leer todos los datos o desactivar controles. Controles:

- **Separar las cuentas de administrador** de las cuentas de usuario diarias.
- **Gestión de accesos privilegiados (PAM)**: credenciales guardadas en una bóveda, que se retiran por tarea, se rotan después de usarse y se graban las sesiones.
- **Elevación just-in-time (JIT)**: derechos concedidos durante un tiempo limitado tras la aprobación, y retirados automáticamente después.
- **Sudo y delegación** en Linux y Unix, con reglas por comando y registro.
- Sin cuentas de administrador compartidas; si una cuenta compartida es inevitable, la reserva a través de PAM da responsabilidad individual.

### Cuentas de servicio

Las cuentas de servicio ejecutan aplicaciones y tareas programadas. A menudo tienen derechos altos y ninguna persona las supervisa. Controles: un propietario nominal, ningún inicio de sesión interactivo, mínimo privilegio, identidades gestionadas o secretos rotados automáticamente, monitorización del uso inusual e inclusión en las revisiones.

### Definición de roles y separación de funciones

Los roles deben definirse con sus permisos, un propietario y una lista de **combinaciones peligrosas**: parejas de derechos que nunca debe tener una misma persona, como crear proveedor y autorizar pagos. El sistema de identidad comprueba esas combinaciones al asignar accesos y durante las revisiones.

### Cuentas de emergencia y de acceso "break-glass"

Toda organización necesita un pequeño número de cuentas de emergencia para el día en que falle el proveedor de identidad o el sistema PAM. Estas cuentas son una excepción a las reglas normales del ciclo de vida, así que necesitan controles propios: muy pocas, contraseñas largas y aleatorias divididas entre custodios o guardadas en una bóveda sellada, ningún uso diario, alertas en cada inicio de sesión y una prueba del procedimiento al menos una vez al año. Después de cualquier uso, se cambia la contraseña y se revisa el suceso.

### Evidencias para los auditores

Los auditores piden pruebas, no descripciones. Conserve el registro de aprobación de cada concesión de acceso, los resultados de las revisiones con los nombres y las fechas de los revisores, los registros de retirada de accesos de las personas que se van o cambian de puesto y los registros de sesión de PAM del trabajo privilegiado. Un ciclo de vida que funciona pero no deja pruebas sigue suspendiendo la auditoría.

## Cómo funciona en la práctica

### El rediseño

```text
Alta:    registro de RR. HH. -> plataforma de identidad -> rol base según el código de puesto;
         las solicitudes de acceso adicional necesitan aprobación del responsable + propietario de los datos
Cambio:  cambio de código de puesto -> se concede el rol nuevo, el rol antiguo se programa
         para retirada en 14 días (ventana de traspaso); la comprobación de SoD bloquea
         cuentas por pagar + tesorería en una misma persona
Baja:    baja en RR. HH. -> cuentas desactivadas la misma hora; credencial, VPN y SaaS vía SCIM;
         claves de API revocadas; los secretos compartidos que conocía la persona se rotan
Revisiones: responsables cada trimestre para el acceso de usuarios; seguridad cada mes para las
         cuentas privilegiadas; los elementos de revisión sin respuesta se retiran automáticamente
         a los 10 días
Administradores: se elimina la cuenta compartida de administrador de dominio; tres cuentas de
         administrador nominales con elevación JIT mediante PAM, sesiones grabadas
Servicio: a las 40 cuentas de servicio huérfanas se les asignan propietarios o se desactivan;
         los secretos se rotan y se pasan a la bóveda; se deniega el inicio de sesión interactivo
```

### Medir el resultado

| Métrica | Antes | Objetivo |
|---|---|---|
| Bajas desactivadas en menos de una hora | 60 % | 99 % |
| Cambios de puesto con acceso antiguo retirado en 14 días | Desconocido | 95 % |
| Cuentas de servicio con propietario nominal | 0 de 40 | 100 % |
| Conflictos de SoD abiertos | 12 | 0, o excepción documentada con control compensatorio |

:::predict Una persona cambia de cuentas por pagar a tesorería y el nuevo rol le concede la liberación de pagos antes de que se retire el rol anterior. ¿Qué debería exigir la persona responsable del acceso?
Ejecute la comprobación de separación de funciones antes de que entre en vigor el nuevo permiso y retire los permisos de cuentas por pagar como parte del mismo traslado controlado. La persona no debe conservar ambas capacidades durante un traspaso habitual solo porque los sistemas se actualicen en momentos distintos. Si la operación necesita una transición breve, el gerente y la persona responsable del control deben aprobar una excepción con fecha, una persona revisora identificada y supervisión compensatoria. El flujo de identidad debe seguir la finalización en cada sistema de destino, no solo el cambio en el directorio central. Mantenga juntos la solicitud, las aprobaciones, la comprobación de conflictos, los resultados de aprovisionamiento y la evidencia de retirada. Una revisión periódica de accesos puede detectar derechos obsoletos, pero no sustituye al procesamiento oportuno de los cambios de puesto. Si el nuevo rol se retrasa por un conflicto, remita el caso a la persona responsable que pueda decidir si conviene rediseñar las funciones o aprobar una excepción limitada. En la fecha de vencimiento, retire automáticamente la excepción y verifique que el permiso anterior ya no exista. Así se conserva la rendición de cuentas y se evita acumular privilegios al cambiar de puesto.
:::

:::warning Errores comunes
- **Añadir accesos al cambiar de puesto sin retirar los antiguos.** Es la principal fuente de acumulación de privilegios.
- **Eliminar las cuentas de inmediato al causar baja.** Desactive primero para que sean posibles las pistas de auditoría y la transferencia de datos.
- **Revisiones con aprobación automática.** Haga que las revisiones sean legibles, centradas y de cumplimiento obligatorio.
- **Cuentas de administrador compartidas.** Eliminan la rendición de cuentas; use cuentas nominales y PAM.
- **Cuentas de servicio huérfanas.** Toda cuenta de servicio necesita un propietario.
- **Ignorar las identidades que no vienen de RR. HH.** Los contratistas, los proveedores y los bots también necesitan reglas de ciclo de vida.
:::

:::exam-lens Enfoque del examen
- Describa los procesos de alta, cambio y baja y sus controles.
- Explique la acumulación de privilegios y cómo los procesos de cambio y las revisiones la previenen.
- Diseñe revisiones de acceso para las cuentas de usuario, privilegiadas y de servicio.
- Aplique PAM, la elevación JIT y la separación de funciones a los accesos privilegiados.
- Gestione las cuentas de servicio de forma segura.
:::

## Resumen

- Impulse el ciclo de vida desde fuentes autorizadas: RR. HH. para el personal, los sistemas de proveedores para los contratistas.
- Quien cambia de puesto debe perder el acceso antiguo al obtener el nuevo.
- Las bajas se desactivan con prontitud; las bajas hostiles, antes o en el momento de la notificación.
- Las revisiones recertifican los accesos; las cuentas privilegiadas se revisan con más frecuencia.
- PAM, las cuentas de administrador separadas y la elevación JIT controlan los privilegios.
- Las cuentas de servicio necesitan propietarios, mínimo privilegio y secretos gestionados.
