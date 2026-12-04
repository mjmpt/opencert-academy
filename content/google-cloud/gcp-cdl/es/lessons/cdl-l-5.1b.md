---
id: cdl-l-5.1b
exam: gcp-cdl
lang: es
title: "Identidad y operaciones de seguridad: autenticación, autorización, auditoría, IAM y términos de SecOps"
summary: "En qué se diferencian la autenticación, la autorización y la auditoría, cómo funcionan la autenticación multifactor y la verificación en 2 pasos, cómo IAM otorga el mínimo privilegio, y los términos de operaciones de seguridad postura, inteligencia de amenazas y respuesta a amenazas."
---

## Escenario

Un auditor revisa la configuración de Google Cloud de una empresa de software y escribe tres hallazgos. Primero, doce ingenieros tienen el rol Owner en el proyecto de producción "porque era más fácil". Segundo, dos excontratistas todavía tienen cuentas. Tercero, cuando el auditor preguntó quién borró una copia de seguridad de la base de datos el mes pasado, nadie pudo responder rápido. El CISO abre un ticket de corrección: "Arreglar quién puede iniciar sesión, qué puede hacer y cómo demostramos lo que pasó."

Esos tres hallazgos corresponden exactamente a las tres ideas que cubre esta lección: **autenticación**, **autorización** y **auditoría**.

## Lo que necesita saber
### Autenticación: ¿quién es?

La **autenticación** verifica la identidad de un usuario o servicio. Las contraseñas solas son débiles, porque pueden adivinarse, reutilizarse o robarse con phishing.

- La **autenticación multifactor (MFA)** exige dos o más tipos distintos de evidencia: algo que sabe (una contraseña), algo que tiene (un teléfono o una llave de seguridad) y algo que es (una huella digital).
- La **verificación en 2 pasos (2SV)** es el nombre que usa Google para agregar un segundo paso después de la contraseña, como un aviso en el teléfono, un código o una llave de seguridad física. Las llaves de seguridad son la opción más fuerte contra el phishing.

Para el segundo hallazgo del auditor, la corrección empieza aquí: eliminar las cuentas de los contratistas y exigir 2SV a todos los demás.

### Autorización: ¿qué puede hacer?

La **autorización** decide qué puede hacer una identidad autenticada. En Google Cloud, esto es **Identity and Access Management (IAM)**.

IAM funciona con tres piezas:

- Un **principal**: quién recibe el acceso, como un usuario, un grupo o una cuenta de servicio (una identidad usada por una aplicación).
- Un **rol**: un conjunto de permisos, como "ver objetos de Cloud Storage" o "administrar Cloud SQL".
- Un **recurso**: a qué se aplica el acceso, como un proyecto, una carpeta, un bucket o una base de datos.

Una **política de permisos (allow policy)** vincula principales con roles sobre un recurso. Las políticas definidas en una organización o carpeta las heredan los proyectos y recursos que están debajo.

Tipos de roles:

| Tipo de rol | Ejemplo | Cuándo usarlo |
|---|---|---|
| Roles básicos | Owner, Editor, Viewer | Muy amplios; evítelos en producción |
| Roles predefinidos | Cloud SQL Client, Storage Object Viewer | La mayoría de las necesidades; los administra Google |
| Roles personalizados | Un rol con exactamente los permisos que enumera usted | Cuando los roles predefinidos dan demasiado |

El **mínimo privilegio** significa otorgar el rol más acotado sobre el recurso más pequeño que permita a alguien hacer su trabajo. Doce Owners en producción lo violan. Un mejor diseño da a la mayoría de los ingenieros Viewer más roles predefinidos específicos, y da roles de administración adicionales a un pequeño grupo de guardia solo cuando hace falta.

### Auditoría: ¿qué pasó?

La **auditoría** registra quién hizo qué, dónde y cuándo, para que pueda investigar y demostrar el cumplimiento. En Google Cloud, **Cloud Audit Logs** registra la actividad en Cloud Logging. Los tipos clave incluyen:

- Registros de **Admin Activity**: cambios de configuración o metadatos, como crear una VM o cambiar una política de IAM. Siempre activos.
- Registros de **Data Access**: lecturas de configuración o datos, y cambios en los datos hechos por usuarios. A menudo hay que activarlos, porque pueden ser grandes.
- Registros de **System Event**: acciones de los sistemas de Google, como la migración en vivo de una VM.
- Registros de **Policy Denied**: solicitudes rechazadas por una política de seguridad.

Con estos registros, la pregunta sobre la copia de seguridad borrada se convierte en una búsqueda de dos minutos.

| Concepto | Pregunta que responde | Ejemplo en Google Cloud |
|---|---|---|
| Autenticación | ¿Quién es? | Inicio de sesión con cuenta de Google y 2SV o llave de seguridad |
| Autorización | ¿Qué puede hacer? | Vínculo de rol de IAM en un proyecto |
| Auditoría | ¿Qué hizo? | Entrada de Cloud Audit Logs en Cloud Logging |

### La confianza cero en la práctica

En un modelo de **confianza cero**, estar en la red corporativa no da acceso. Cada solicitud se verifica usando la identidad, el estado del dispositivo y el contexto. Google creó este enfoque para su propio personal (conocido como BeyondCorp). En Google Cloud, Identity-Aware Proxy lo aplica a las aplicaciones, de modo que los usuarios llegan a las apps internas sin VPN después de verificar su identidad y su contexto.

### Términos de operaciones de seguridad (SecOps)

- **Postura de seguridad**: la fortaleza general de su seguridad en un momento dado: configuraciones, vulnerabilidades, controles y riesgos. Herramientas como Security Command Center la miden y la mejoran.
- **Inteligencia de amenazas**: información sobre los atacantes, sus métodos e indicadores (como direcciones IP maliciosas o hashes de archivos) que le ayuda a anticipar y detectar ataques.
- **Respuesta a amenazas**: las acciones que se toman cuando se detecta una amenaza: investigar, contener, eliminar y recuperar, y luego aprender de ello.

## Cómo funciona en la práctica

El equipo de nube trabaja los hallazgos de la auditoría.

```text
Finding 1: 12 Owners on prod
  remove roles/owner from individuals
  grant group eng-prod-viewers  -> roles/viewer
  grant group eng-oncall        -> specific predefined admin roles
  break-glass account: Owner, security key only, use is alerted
Finding 2: ex-contractors still active
  disable accounts; HR offboarding now triggers removal from all groups
  enforce 2-step verification for every account in the organization
Finding 3: who deleted the backup?
  query Cloud Audit Logs (Admin Activity) for the backup delete method
  result: principal, time, source IP found in under 2 minutes
  enable Data Access logs on production databases
Review: quarterly access review per group owner
```

### Por qué grupos y no personas

Otorgar roles a grupos en lugar de a individuos simplifica las revisiones: el dueño de un grupo confirma la membresía cada trimestre, y quienes se van pierden todos los accesos al salir del grupo.

### Medir el resultado

En la auditoría de seguimiento hay una sola cuenta Owner de emergencia (break-glass) protegida con una llave de seguridad, todas las cuentas humanas usan 2SV y la evidencia de auditoría se produce en minutos. La postura de seguridad mejoró sin frenar a los ingenieros.

## Errores comunes

- **Confundir autenticación con autorización.** Iniciar sesión prueba la identidad; no otorga permisos.
- **Usar roles básicos en producción.** Owner y Editor otorgan mucho más de lo que la mayoría necesita.
- **Otorgar acceso a individuos.** Use grupos para que el acceso siga la pertenencia al equipo.
- **Dejar desactivados los registros de Data Access para datos sensibles.** Sin ellos, no puede mostrar quién leyó los datos.
- **Depender de códigos por SMS para administradores.** Prefiere llaves de seguridad para las cuentas privilegiadas.

## Enfoque del examen

- Diferencie autenticación, autorización y auditoría, con ejemplos.
- Explique la MFA y la verificación en 2 pasos y por qué detienen la mayoría de las tomas de cuentas.
- Describa los principales, roles y recursos de IAM, y cómo se aplica el mínimo privilegio.
- Defina postura de seguridad, inteligencia de amenazas y respuesta a amenazas.

## Resumen

- La autenticación prueba la identidad; la MFA y la 2SV la hacen fuerte.
- La autorización otorga permisos; IAM vincula principales con roles sobre recursos.
- La auditoría registra acciones; Cloud Audit Logs responde quién hizo qué y cuándo.
- Mínimo privilegio: el rol más acotado, el alcance más pequeño, otorgado a grupos.
- La confianza cero verifica cada solicitud sin importar la ubicación en la red.
- Términos de SecOps: postura, inteligencia de amenazas, respuesta a amenazas.
