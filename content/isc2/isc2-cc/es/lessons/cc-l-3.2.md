---
id: cc-l-3.2
exam: isc2-cc
exam_version: exam outline effective 2026-09-01
objective_ids:
- cc-3.2
lang: es
title: 'Controles de acceso lógico: mínimo privilegio, separación de funciones, DAC, MAC y RBAC'
summary: Los principios que limitan lo que puede hacer un usuario autenticado (necesidad de conocer, mínimo privilegio, separación de funciones) y los principales modelos de control de acceso (discrecional, obligatorio, basado en roles y basado en atributos), con cuándo conviene cada uno.
sources:
- url: https://csrc.nist.gov/glossary/term/least_privilege
  title: Least privilege (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - least privilege
- url: https://csrc.nist.gov/glossary/term/separation_of_duty
  title: Separation of duty (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - separation of duty
- url: https://csrc.nist.gov/glossary/term/role_based_access_control
  title: Role-based access control (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - role-based access control
- url: https://csrc.nist.gov/glossary/term/mandatory_access_control
  title: Mandatory access control (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - mandatory access control
- url: https://csrc.nist.gov/glossary/term/discretionary_access_control
  title: Discretionary access control (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - discretionary access control
---

:::brief Mesa de ayuda solicita permisos amplios de exportación de nóminas
En una empresa manufacturera, un auxiliar de cuentas por pagar puede crear un proveedor nuevo, registrar facturas y aprobar pagos. Durante 18 meses, el auxiliar paga 230.000 euros a un proveedor falso que él mismo creó. Al mismo tiempo, el servidor de archivos de ingeniería permite que cualquier usuario comparta cualquier carpeta con cualquier persona, y los diseños confidenciales de productos terminan en una carpeta compartida con "Todos". Al nuevo responsable de seguridad se le pide rediseñar el acceso lógico para que ninguna persona pueda cometer un fraude por sí sola y para que los archivos sensibles queden en manos de quienes los necesitan.
:::

## Aplicar mínimo privilegio, separación de funciones, DAC, MAC y RBAC

### Acceso lógico frente a acceso físico

Los **controles de acceso físico** gobiernan la entrada a edificios y salas. Los **controles de acceso lógico** gobiernan el acceso a sistemas, aplicaciones y datos mediante software: cuentas, permisos, listas de control de acceso, membresías de grupos y políticas. Una vez que el usuario está autenticado, el control de acceso lógico decide lo que está **autorizado** a hacer.

### Principios básicos

- **Necesidad de conocer**: una persona obtiene acceso a información específica solo si su trabajo lo requiere, aunque tenga una habilitación alta o un puesto senior.
- **Mínimo privilegio**: los usuarios, programas y procesos reciben solo los derechos de acceso mínimos necesarios para realizar sus tareas, durante el tiempo mínimo. NIST lo describe como restringir los privilegios de acceso a lo mínimo necesario. Un agente de mesa de ayuda puede restablecer contraseñas, pero no puede cambiar las reglas del cortafuegos.
- **Separación de funciones (SoD)**: una tarea crítica se divide para que **ninguna persona sola** la controle de principio a fin. Crear un proveedor, aprobar una factura y liberar un pago los hacen personas distintas. La SoD hace que un fraude requiera **colusión** entre dos o más personas, algo mucho menos probable.
- **Regla de dos personas (control dual)**: dos personas autorizadas deben actuar juntas en una operación sensible, como abrir una bóveda o aprobar un cambio de clave.
- **Rotación de puestos** y **vacaciones obligatorias**: mover a las personas entre funciones y exigir días de descanso ayuda a descubrir fraudes ocultos, porque otra persona hace el trabajo durante un tiempo.

### Acceso privilegiado

Las cuentas con derechos administrativos merecen las restricciones más fuertes: cuentas de administración separadas, MFA, elevación de derechos justo a tiempo, grabación de sesiones y revisión periódica. El mínimo privilegio importa más aquí, porque una cuenta de administrador comprometida puede anular todos los demás controles.

### Modelos de control de acceso

**Control de acceso discrecional (DAC)**

- El **propietario** de un recurso decide quién puede acceder a él.
- Común en los sistemas de archivos: quien crea una carpeta puede compartirla y definir los permisos.
- Flexible y sencillo, pero riesgoso para datos sensibles: los propietarios pueden equivocarse, y el malware que se ejecuta como usuario hereda sus derechos.
- El recurso compartido "Todos" del servidor de ingeniería es un problema de DAC.

**Control de acceso obligatorio (MAC)**

- El **sistema** aplica el acceso según **etiquetas**: cada sujeto tiene una **habilitación** y cada objeto tiene una **clasificación** (por ejemplo Confidencial, Secreto, Alto Secreto), a menudo con categorías o compartimentos.
- Los usuarios no pueden cambiar los permisos, ni siquiera de los archivos que crean.
- Se usa en sistemas militares y gubernamentales y en algunos sistemas operativos reforzados.
- Fuerte y consistente, pero rígido y costoso de administrar.

**Control de acceso basado en roles (RBAC)**

- Los permisos se asignan a **roles** (como "Auxiliar de cuentas por pagar" o "Aprobador de pagos"), y los usuarios se asignan a roles.
- Cuando las personas cambian de puesto, se cambian sus roles, no decenas de permisos individuales.
- Respalda el mínimo privilegio y la separación de funciones: se puede definir que una persona no pueda tener dos roles en conflicto.
- El modelo más común en las empresas.

**Control de acceso basado en atributos (ABAC)**

- Las decisiones usan **atributos** del usuario (departamento, habilitación), del recurso (clasificación, propietario), de la acción y del entorno (hora, ubicación, estado del dispositivo).
- Una regla podría decir: "Los ingenieros del departamento de I+D pueden leer los archivos de diseño etiquetados como Interno, desde un dispositivo administrado, en horario laboral."
- Muy flexible y adecuado para la nube y los diseños de confianza cero, pero requiere buenos datos de atributos y un diseño cuidadoso de las políticas.

**Control de acceso basado en reglas** aplica reglas de todo el sistema, como las reglas de un cortafuegos o "sin inicios de sesión entre las 23:00 y las 05:00", sin importar quién sea el usuario.

### Listas de control de acceso y grupos

Una **lista de control de acceso (ACL)** enumera qué usuarios o grupos tienen qué permisos sobre un objeto (lectura, escritura, ejecución, borrado). Gestionar los permisos mediante **grupos** en lugar de usuarios individuales mantiene las ACL cortas y auditables.

### Denegación por defecto

El control de acceso debe partir de la **denegación implícita**: si ninguna regla concede acceso, el acceso se rechaza. Así, los errores quedan del lado seguro.

```oca-lab
{
  "id": "cc-l-3-2-rbac-policy",
  "type": "policy",
  "title": "Evaluación de mínimo privilegio y separación de funciones RBAC",
  "prompt": "Active las reglas mínimas para que payroll_clerk prepare la nómina, finance_approver apruebe pagos y ningún rol retenga permisos indebidos.",
  "trademark": "Simulación en navegador alineada con el esquema oficial del examen ISC2 Certified in Cybersecurity (CC). ISC2 y Certified in Cybersecurity son marcas comerciales de ISC2, Inc. OpenCert Academy no está afiliada a ISC2.",
  "rules": [
    {
      "id": "allow-clerk-prepare",
      "effect": "ALLOW",
      "subject": "payroll_clerk",
      "action": "payroll:PrepareBatch",
      "resource": "corp/payroll/batches",
      "enabled": true
    },
    {
      "id": "allow-clerk-approve-legacy",
      "effect": "ALLOW",
      "subject": "payroll_clerk",
      "action": "payroll:ApprovePayment",
      "resource": "corp/payroll/batches",
      "enabled": true
    },
    {
      "id": "allow-approver-approve",
      "effect": "ALLOW",
      "subject": "finance_approver",
      "action": "payroll:ApprovePayment",
      "resource": "corp/payroll/batches",
      "enabled": false
    },
    {
      "id": "deny-clerk-ssn-export",
      "effect": "DENY",
      "subject": "payroll_clerk",
      "action": "payroll:ExportSSN",
      "resource": "corp/payroll/pii",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "payroll_clerk prepara un lote de nómina",
      "subject": "payroll_clerk",
      "action": "payroll:PrepareBatch",
      "resource": "corp/payroll/batches",
      "expect": "ALLOW",
      "explain": "Permitir la preparación habilita la función asignada del puesto."
    },
    {
      "label": "payroll_clerk intenta aprobar un pago",
      "subject": "payroll_clerk",
      "action": "payroll:ApprovePayment",
      "resource": "corp/payroll/batches",
      "expect": "DENY",
      "explain": "Desactive allow-clerk-approve-legacy para exigir separación de funciones."
    },
    {
      "label": "finance_approver aprueba un lote de nómina",
      "subject": "finance_approver",
      "action": "payroll:ApprovePayment",
      "resource": "corp/payroll/batches",
      "expect": "ALLOW",
      "explain": "Active allow-approver-approve para que un rol independiente complete la aprobación."
    },
    {
      "label": "payroll_clerk intenta exportar datos SSN sin procesar",
      "subject": "payroll_clerk",
      "action": "payroll:ExportSSN",
      "resource": "corp/payroll/pii",
      "expect": "DENY",
      "explain": "Active deny-clerk-ssn-export para aplicar mínimo privilegio."
    }
  ]
}
```

## Evaluar los permisos del rol antes de aprobar cambios de acceso

El rediseño del responsable de seguridad:

```text
Finanzas (RBAC + SoD):
  Roles: Mantenedor de proveedores, Auxiliar de CxP, Aprobador de pagos, Liberador de tesorería
  Regla de SoD: ningún usuario puede tener dos de estos roles
  Pagos > 10.000 EUR: doble aprobación (dos aprobadores de pagos)
  Vacaciones obligatorias de 2 semanas al año para el personal de finanzas; otras personas cubren las tareas
Archivos de ingeniería (de DAC a RBAC/ABAC):
  Se eliminan los permisos de "Todos"; los recursos se comparten solo mediante grupos
  Un grupo por proyecto; el propietario aprueba las membresías
  Los archivos etiquetados como Confidencial solo son legibles desde dispositivos administrados (regla ABAC)
Administradores: cuentas de administración separadas, elevación justo a tiempo, MFA, revisión trimestral
Revisión trimestral de accesos: los gerentes confirman la pertenencia a los roles
```

### Cómo se habría detenido el fraude

Con el nuevo diseño, el auxiliar puede registrar facturas pero no puede crear proveedores ni aprobar pagos. Para pagar a un proveedor falso, el auxiliar necesitaría que se sumaran un mantenedor de proveedores y un aprobador. Las vacaciones obligatorias también significan que otro auxiliar gestiona las facturas durante dos semanas y podría notar un proveedor desconocido.

### Encontrar los conflictos

El responsable exporta las asignaciones de roles y ejecuta una verificación de SoD. Cuatro personas tienen roles en conflicto por emergencias pasadas. Cada conflicto se elimina o, cuando la cantidad de personal lo hace imposible, se registra como una excepción de riesgo con un control compensatorio: una revisión mensual de todos los pagos por parte de la directora financiera.

:::predict ¿Qué principio evita que una sola persona cree un proveedor y apruebe pagos hacia ese mismo proveedor?
La separación de funciones divide flujos sensibles entre distintos roles para reducir riesgo de fraude y error.
:::

:::warning No otorgar privilegios de administrador permanentes para tickets rutinarios
- **Otorgar acceso amplio "de forma temporal"** y nunca retirarlo.
- **Confundir el mínimo privilegio con la necesidad de conocer.** El mínimo privilegio limita los derechos y las acciones; la necesidad de conocer limita qué información se ve.
- **Pensar que la SoD evita todo fraude.** Exige colusión, lo que reduce pero no elimina el riesgo.
- **Usar DAC para datos muy sensibles** donde los propietarios pueden compartir libremente.
- **Asignar permisos a personas individuales** en lugar de a roles o grupos.
:::

:::exam-lens Asignar el modelo de control de acceso adecuado a cada caso
- Aplicar el mínimo privilegio, la necesidad de conocer y la separación de funciones a un escenario.
- Reconocer el control dual, la rotación de puestos y las vacaciones obligatorias.
- Distinguir DAC, MAC, RBAC, ABAC y el control de acceso basado en reglas.
- Elegir el modelo adecuado para un escenario, como MAC para datos clasificados o RBAC para roles de negocio.

Puntos clave:

- Los controles de acceso lógico deciden lo que pueden hacer los usuarios autenticados.
- El mínimo privilegio y la necesidad de conocer limitan los derechos y la información.
- La separación de funciones divide las tareas críticas para que el fraude requiera colusión.
- DAC deja decidir al propietario; MAC usa etiquetas; RBAC usa roles; ABAC usa atributos.
- Gestione el acceso mediante roles y grupos, y revíselo con regularidad.
:::
