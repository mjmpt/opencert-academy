---
id: cc-l-3.1
exam: isc2-cc
exam_version: exam outline effective 2026-09-01
objective_ids:
- cc-3.1
lang: es
title: 'Ciclo de vida de las identidades: altas, cambios de puesto, bajas y revisiones de acceso'
summary: Cómo se crea, verifica, aprovisiona, modifica y elimina una identidad a lo largo de su vida (alta, cambio de puesto, baja), cómo se gestionan las cuentas privilegiadas y de servicio, y por qué las revisiones periódicas de acceso detectan los accesos que los procesos dejan pasar.
sources:
- url: https://csrc.nist.gov/glossary/term/identity_proofing
  title: Identity proofing (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - identity proofing
- url: https://csrc.nist.gov/glossary/term/provisioning
  title: Provisioning (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - provisioning
- url: https://csrc.nist.gov/pubs/sp/800/63/4/final
  title: SP 800-63-4, Digital Identity Guidelines (NIST)
  checked: 2026-11-24
  expect:
  - digital identity
---

:::brief Un traslado interno deja privilegios administrativos obsoletos
La auditoría interna de un hospital revisa una muestra de 50 cuentas de usuario. Siete pertenecen a personas que se fueron hace meses, entre ellas un contratista cuya cuenta de VPN se usó la semana pasada. Una enfermera que pasó de urgencias a radiología todavía tiene acceso completo a los historiales de los pacientes de urgencias. Y nadie puede decir quién es el dueño de una cuenta llamada "svc_lab_export" que tiene derechos de administrador de dominio. El CIO pide al equipo de identidad que corrija el ciclo de vida de las identidades de extremo a extremo antes de la auditoría externa, dentro de tres meses.
:::

## Gestionar altas, cambios, bajas y revisiones de acceso

### Qué es el ciclo de vida de una identidad

Una **identidad** representa a una persona, un dispositivo o un servicio dentro de los sistemas de una organización. Tiene un ciclo de vida: se crea, se usa, se modifica y finalmente se elimina. La **gestión de identidades y accesos (IAM)** gobierna este ciclo para que cada identidad tenga el acceso correcto en el momento correcto, y ni uno más.

El ciclo de vida suele resumirse como **alta, cambio de puesto y baja (JML, por sus siglas en inglés: joiner, mover, leaver)**.

### Alta: crear una identidad

1. **Solicitud y aprobación**: RR. HH. o un gerente inicia una solicitud basada en una contratación o contrato real.
2. **Verificación de identidad**: confirmar que la persona es quien dice ser, por ejemplo revisando un documento de identidad oficial durante la incorporación. Las guías de identidad digital de NIST describen niveles de garantía para la verificación.
3. **Registro y emisión de credenciales**: crear la cuenta con un identificador único y emitir credenciales (contraseña, inscripción en MFA, credencial, tarjeta inteligente).
4. **Aprovisionamiento**: otorgar acceso a los sistemas y datos que necesita el puesto. NIST describe el aprovisionamiento como la creación y asignación de derechos de acceso. La buena práctica es aprovisionar mediante **roles** (por ejemplo "Enfermera de radiología") en lugar de copiar el acceso de otra persona.

El principio de **mínimo privilegio** se aplica desde el primer día: dar solo lo que necesita el puesto.

### Cambio de puesto: cambiar de rol

Cuando alguien cambia de puesto, de equipo o de ubicación:

- Otorgar el acceso que necesita el nuevo puesto.
- **Retirar el acceso que el nuevo puesto no necesita.** Este paso suele olvidarse, así que el personal de largo tiempo acumula accesos durante años, un problema llamado **acumulación de privilegios** o acumulación de accesos.
- Los cambios deben activarse por eventos de RR. HH., no porque el empleado recuerde pedirlos.

### Baja: retirar el acceso

Cuando alguien se va:

- **Deshabilitar las cuentas sin demora**, idealmente en el momento exacto de la salida, y de inmediato en los despidos no voluntarios.
- Revocar el acceso remoto, los certificados de VPN, los tokens y las credenciales.
- Transferir la propiedad de archivos y buzones según lo exija la política.
- **Eliminar** las cuentas más tarde, según las reglas de retención, después de conservar los datos que se necesiten por motivos de registro o legales.

Los contratistas, el personal temporal y los becarios necesitan **fechas de fin** definidas al crear la cuenta, para que expire automáticamente.

### Cuentas privilegiadas

Las **cuentas privilegiadas**, como los administradores de dominio, los administradores de bases de datos y las cuentas root, pueden cambiar los sistemas y la configuración de seguridad. Necesitan cuidados adicionales:

- Separar las cuentas de administración de las cuentas de uso diario (el administrador revisa el correo con una cuenta normal).
- MFA reforzada en cada inicio de sesión privilegiado.
- Acceso **justo a tiempo (just-in-time)**: derechos concedidos solo durante el tiempo necesario y luego retirados.
- Registro y revisión de la actividad privilegiada.
- Herramientas de **gestión de accesos privilegiados (PAM)** para guardar las contraseñas en una bóveda y grabar las sesiones.

### Cuentas de servicio y cuentas no humanas

Las aplicaciones, los scripts y los dispositivos también tienen identidades: cuentas de servicio, claves de API, certificados, bots y agentes de IA. A menudo tienen acceso amplio y ningún propietario humano, así que deben tener:

- Un **propietario nombrado** responsable de ellas.
- Solo los permisos que necesita el servicio.
- Credenciales almacenadas de forma segura y rotadas.
- Revisión periódica, y eliminación cuando el servicio se retire.

### Revisiones de acceso (recertificación)

Incluso con buenos procesos, el acceso se desvía. Las **revisiones periódicas de acceso** piden a los gerentes o a los dueños de los datos que confirmen, para cada persona, que su acceso sigue siendo necesario. Los ciclos típicos son trimestrales para el acceso privilegiado y sensible, y anuales para el resto. Todo lo que no se confirma se elimina. Las revisiones generan **evidencia** para los auditores.

### Automatización

Una herramienta de **gobierno de identidades** puede conectar los sistemas de RR. HH. con los directorios y las aplicaciones, de modo que las contrataciones, los cambios de puesto y las bajas activen cambios en las cuentas automáticamente. La automatización reduce las demoras y los pasos olvidados, que son la principal causa de las cuentas huérfanas.

### Tipos de cuentas que deben controlarse

El inventario de identidades debe incluir todos los tipos, porque cada uno tiene su propio ciclo de vida:

- **Cuentas de usuario estándar** para los empleados.
- **Cuentas privilegiadas** para los administradores.
- **Cuentas de invitados y externas** para socios y contratistas, con fechas de fin.
- **Cuentas compartidas**, que deben evitarse porque rompen la rendición de cuentas; cuando son inevitables (como una cuenta de emergencia "break-glass"), se guardan en una bóveda y cada uso se registra.
- **Cuentas de servicio, claves de API y certificados** que usan las aplicaciones.
- **Agentes de IA y bots** que actúan en nombre de usuarios o sistemas.

Un informe trimestral de cada tipo, con cantidades y responsables, muestra rápidamente un crecimiento que nadie planificó.

## Prevenir la acumulación de privilegios en identidades humanas y no humanas

El plan del equipo de identidad:

```text
Alta
  - El sistema de RR. HH. es la fuente de verdad; el evento de nueva contratación crea la cuenta
  - Verificación de identidad en la mesa de incorporación (documento con foto revisado y registrado)
  - Paquetes de acceso por rol: "Enfermera de urgencias", "Enfermera de radiología", "Técnico de laboratorio"
Cambio de puesto
  - Evento de cambio de puesto en RR. HH.: agregar el nuevo paquete de rol, retirar el anterior tras 14 días
Baja
  - Evento de baja en RR. HH.: deshabilitar la cuenta, la VPN y la credencial en 1 hora
  - Contratistas: fecha de fin obligatoria; las cuentas expiran automáticamente
Privilegiadas
  - Cuentas de administración separadas, MFA, bóveda PAM, revisión trimestral
Cuentas de servicio
  - Inventario; se asigna un propietario; svc_lab_export pasa de administrador de dominio
    a acceso de lectura solo a la carpeta de exportación del laboratorio
Revisiones de acceso
  - Trimestrales para sistemas clínicos y administradores; anuales para el resto
```

### Limpiar el pasado

Antes de que la automatización entre en funcionamiento, el equipo hace una limpieza única. Compara cada cuenta activa con la lista de RR. HH. Hay 312 cuentas sin un empleado vigente que les corresponda. Tras verificar con los gerentes, se deshabilitan 280, y se descubre que 32 son cuentas de servicio que reciben propietarios. El inicio de sesión de VPN del antiguo contratista se reporta al equipo de incidentes.

### Lo que ven los auditores

En la auditoría externa, el equipo muestra el flujo de trabajo impulsado por RR. HH., el informe de la limpieza y la primera revisión trimestral de accesos con las firmas de los gerentes. Una muestra de diez bajas muestra que todas las cuentas se deshabilitaron en menos de una hora desde la salida.

:::predict Una persona pasa de Finanzas a Marketing. ¿Qué debe ocurrir con sus privilegios de Finanzas?
Deben revocarse de inmediato los privilegios que ya no necesite al mismo tiempo que se aprovisionan los de Marketing.
:::

:::warning No añadir nuevos permisos sin revocar los anteriores
- **Copiar el acceso de un compañero** para una persona que se incorpora, lo que extiende derechos excesivos.
- **Olvidar retirar el acceso antiguo** cuando las personas cambian de puesto.
- **Procesar las bajas con lentitud**, sobre todo en el caso de los contratistas.
- **Cuentas de servicio sin propietario** y con derechos de administrador.
- **Tratar las revisiones de acceso como un trámite automático.**
:::

:::exam-lens Detectar brechas del ciclo de vida en cambios de puesto y bajas
- Describir el ciclo de vida de la identidad: verificación, aprovisionamiento, cambios, desaprovisionamiento.
- Explicar el alta, el cambio de puesto, la baja y la acumulación de privilegios.
- Describir los controles para las cuentas privilegiadas y de servicio.
- Explicar el propósito de las revisiones periódicas de acceso.

Puntos clave:

- Las identidades se crean, verifican, aprovisionan, modifican y eliminan.
- El mínimo privilegio se aplica desde el primer día.
- Quien cambia de puesto debe perder el acceso anterior; quien se va debe ser deshabilitado sin demora.
- Las cuentas privilegiadas y de servicio necesitan propietarios, MFA, límites y revisión.
- Las revisiones de acceso y la automatización impulsada por RR. HH. mantienen el acceso preciso.
:::
