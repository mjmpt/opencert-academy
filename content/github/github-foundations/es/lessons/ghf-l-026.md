---
id: ghf-l-026
exam: github-foundations
objective_ids:
- ghf-6.1
lang: es
title: Proteja el acceso a la cuenta con 2FA y claves de acceso
summary: Elija y mantenga métodos de autenticación de dos factores y claves de acceso mientras planifica la recuperación.
origin: ai-draft
sources:
- url: https://docs.github.com/en/authentication/securing-your-account-with-two-factor-authentication-2fa
  title: Securing your account with two-factor authentication (2FA) (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - You can set up your account on GitHub to require an authentication code in addition to your password when you sign in.
  - You can set up a variety of recovery methods to access your account if you lose your two-factor authentication credentials.
- url: https://docs.github.com/en/authentication/securing-your-account-with-two-factor-authentication-2fa/configuring-two-factor-authentication
  title: Configuring two-factor authentication (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Passkeys allow you to sign in securely to GitHub in your browser
  - passkeys satisfy both password and 2FA requirements
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Skills measured as of January 2026
---

:::brief Escenario
El ingeniero de versiones de una organización sin fines de lucro tiene una cuenta de GitHub que permite publicar versiones firmadas y administrar varios repositorios. El ingeniero habilitó una aplicación de autenticación en un teléfono que ahora va a reemplazar y pregunta si una clave de acceso puede simplificar el inicio de sesión sin crear un riesgo de recuperación de la cuenta. Debe explicar los factores, las opciones de inscripción y la preparación para la recuperación antes de borrar el dispositivo antiguo.
:::

## Lo que necesita saber

### La autenticación de dos factores agrega una segunda prueba

La autenticación de dos factores, o 2FA, requiere una prueba adicional a la contraseña de la cuenta al iniciar sesión. El factor adicional puede ser un código de autenticación, una clave de seguridad, una aprobación de GitHub Mobile u otro método admitido. El objetivo es que una contraseña robada no sea suficiente por sí sola. Un segundo factor solo ayuda si el usuario lo protege y aún puede acceder a una vía de recuperación.

GitHub describe varias formas de configurar 2FA. Una aplicación de contraseñas de un solo uso basadas en tiempo genera códigos. GitHub Mobile puede aprobar un inicio de sesión. Una clave de seguridad física puede autenticar en un navegador compatible. Los SMS se admiten solo en ciertos países, debido a limitaciones de entrega. El usuario debe elegir métodos adecuados a su modelo de amenazas y sus dispositivos, y luego verificarlos antes de depender de ellos para acceder a la cuenta.

### Las claves de acceso combinan requisitos de inicio de sesión

Una clave de acceso es un método de inicio de sesión del navegador asociado a un autenticador, como un autenticador de plataforma o una clave de seguridad compatible. La documentación de GitHub explica que, cuando 2FA está habilitada, una clave de acceso satisface tanto los requisitos de contraseña como los de 2FA, lo que permite iniciar sesión en un solo paso. Los autenticadores de plataforma pueden incluir Windows Hello, Face ID o Touch ID. La comodidad de una clave de acceso no elimina la necesidad de planificar ante la pérdida o el reemplazo del dispositivo.

La documentación de configuración de GitHub requiere que una cuenta haya configurado 2FA mediante una aplicación móvil TOTP o SMS antes de agregar una clave de acceso. La ruta de configuración es Foto de perfil, Configuración, Contraseña y autenticación y, luego, Agregar una clave de acceso. Es posible que durante la configuración se solicite autenticación con la contraseña o un método existente. Como los flujos y las etiquetas pueden cambiar, siga la página de configuración actual en lugar de una captura de pantalla interna antigua.

### La recuperación forma parte de la inscripción

Los códigos de recuperación y los métodos adicionales son importantes porque un autenticador puede perderse, dañarse o no estar disponible durante un viaje. GitHub documenta los métodos de recuperación y los procedimientos de recuperación de cuentas. Guarde los códigos de recuperación en un lugar protegido y separado del dispositivo principal. No los almacene en un repositorio público, una incidencia ni una nota compartida sin protección. Si la cuenta pertenece a una organización, la pérdida de acceso también puede impedir el trabajo en los repositorios, por lo que el plan de recuperación tiene consecuencias operativas.

Al cambiar de teléfono, primero confirme que el dispositivo nuevo puede generar un código o aprobar un inicio de sesión. Confirme un segundo método y los códigos de recuperación mientras el método antiguo aún funciona. Luego, elimine o retire el autenticador antiguo mediante la configuración de seguridad actual de la cuenta. Si un usuario elimina la aplicación de autenticación antes de confirmar el acceso de reemplazo, podría verse obligado a recurrir a la recuperación.

### La autenticación varía según el canal de acceso

El inicio de sesión en el navegador solicita el método de 2FA configurado cuando es necesario. El acceso desde la línea de comandos utiliza su propio mecanismo de autenticación. Para las operaciones de Git mediante HTTPS, GitHub requiere un token de acceso personal en lugar de la contraseña de la cuenta. Las operaciones SSH utilizan la clave SSH configurada; habilitar 2FA no cambia ese flujo de autenticación SSH. No pegue la contraseña de la cuenta en un indicador de Git ni trate la clave de acceso del navegador como una clave SSH.

| Método | Uso habitual | Consideración operativa |
|---|---|---|
| Aplicación TOTP | Introducir un código generado en un flujo del navegador | Mantenga una alternativa de recuperación probada |
| GitHub Mobile | Aprobar un inicio de sesión en el navegador | El dispositivo móvil con sesión iniciada debe seguir disponible |
| Clave de seguridad | Autenticar en un navegador compatible | Cuando sea práctico, conserve una segunda clave o una opción de recuperación |
| Clave de acceso | Iniciar sesión con un autenticador inscrito | Proteja el acceso al dispositivo y planifique su reemplazo |
| Token HTTPS o clave SSH | Autenticar herramientas de Git o API | Gestione el ciclo de vida de las credenciales por separado de 2FA del navegador |

## Cómo funciona en la práctica

El ingeniero de versiones aún tiene el teléfono antiguo y puede iniciar sesión. No debe empezar por eliminar el autenticador. Primero, abra Configuración de la cuenta y el área Contraseña y autenticación. Revise los métodos de 2FA actuales y asegúrese de que los códigos de recuperación estén disponibles. Si los códigos se descargaron anteriormente, verifique que estén guardados en el administrador de contraseñas aprobado o en otra ubicación de acceso restringido. Genere un conjunto nuevo si es necesario, teniendo en cuenta que regenerar los códigos reemplaza el conjunto anterior.

A continuación, configure 2FA en el dispositivo de reemplazo mediante el método admitido. Si elige una aplicación TOTP, escanee el código QR que se muestra con esa aplicación e introduzca un código generado para completar el registro. La comprobación del código confirma que la nueva aplicación tiene la configuración compartida correcta. Mantenga activo el dispositivo antiguo hasta probar el método nuevo. Si agrega una clave de acceso, siga la secuencia de configuración actual de GitHub y complete la solicitud del autenticador de plataforma o de la clave de seguridad. Es posible que GitHub solicite una credencial existente para autorizar el cambio.

Pruebe un inicio de sesión nuevo en el navegador en una sesión separada antes de retirar el teléfono antiguo. Confirme que el método nuevo funciona y verifique que los códigos de recuperación sigan siendo accesibles. Pruebe también el flujo de versiones por separado. Si usa SSH, compruebe la clave SSH implementada y su ámbito de acceso; la inscripción de 2FA del navegador no configura la autenticación de la línea de comandos. Si usa HTTPS, confirme que el token aprobado esté disponible mediante el administrador de credenciales del equipo y no en un archivo de texto sin formato.

Cuando las comprobaciones sean satisfactorias, elimine el autenticador del teléfono antiguo o revoque su acceso según corresponda. Registre la fecha y el cambio de método en el proceso de acceso de la organización sin anotar secretos. Si el dispositivo nuevo falla durante la configuración, conserve el método actual que funciona y resuelva el problema de inscripción antes de borrar el dispositivo antiguo.

Ante un incidente que implique la pérdida de un teléfono, use otro método registrado o un código de recuperación. Si no hay ninguno disponible, siga las instrucciones de recuperación de cuenta de GitHub. Los propietarios de la organización no deben pedir al usuario que envíe códigos de recuperación por chat. Después de recuperar la cuenta, deben revisar la membresía de la organización y el acceso a los repositorios, en especial si hay indicios de que el dispositivo o la sesión se vieron comprometidos.

### Diagnóstico práctico: conservar una vía de recuperación operativa al sustituir un dispositivo

La persona ingeniera aún puede iniciar sesión con el teléfono antiguo, así que conserva ese método mientras registra el sustituto. Confirma que los códigos de recuperación están en una ubicación protegida y aprobada, configura el nuevo factor admitido y pruébalo en otra sesión del navegador. Retira el autenticador antiguo solo después de comprobar el inicio de sesión nuevo y la recuperación. Regenerar códigos sustituye el conjunto anterior, así que actualiza la copia protegida si realizas esa operación.

Después comprueba por separado las herramientas del repository. Registrar 2FA en el navegador no configura autenticación SSH y las operaciones Git por HTTPS usan un token de acceso personal aprobado en vez de la contraseña de cuenta. No envíes códigos de recuperación por chat ni los pongas en una issue. Si falla la configuración del dispositivo nuevo, conserva el método antiguo que funciona y resuelve el registro antes de borrarlo o sustituirlo.

:::predict Evidencia: la persona ingeniera todavía inicia sesión con el teléfono antiguo, pero no ha probado el autenticador sustituto. Hoy está previsto restablecer el teléfono a fábrica. ¿Qué secuencia reduce el riesgo de bloqueo?
Antes de restablecer el teléfono antiguo, confirma los códigos de recuperación protegidos, registra el nuevo método y prueba un inicio de sesión nuevo en otra sesión. Retira el autenticador antiguo solo después de confirmar el método nuevo y la recuperación. Si falla el registro, conserva el método que funciona y resuelve el problema primero.
:::

```oca-lab
{
  "id": "ghf-026-safe-authenticator-replacement",
  "type": "branch",
  "title": "Sustituir un autenticador sin perder la recuperación",
  "prompt": "Caso sintético de cuenta: la persona responsable de release aún puede iniciar sesión con el teléfono antiguo, no ha probado el autenticador nuevo y planea restablecer hoy el teléfono antiguo a fábrica. Elige la primera acción y después la comprobación de finalización segura.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "¿Qué debe ocurrir antes de restablecer el teléfono antiguo?",
      "choices": [
        {
          "label": "Elimina el autenticador actual y confía en la recuperación de cuenta si hace falta.",
          "verdict": "avoid",
          "outcome": "Eliminar el único método probado antes de confirmar el acceso sustituto puede provocar un bloqueo.",
          "explain": "Conserva un método operativo durante el registro."
        },
        {
          "label": "Confirma que los códigos de recuperación están protegidos y registra el método nuevo mientras aún funciona el antiguo.",
          "verdict": "best",
          "outcome": "El método actual permanece disponible mientras se establece el acceso sustituto.",
          "explain": "La recuperación forma parte del registro, no es una ocurrencia tardía.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "¿Qué confirma que es seguro retirar el autenticador antiguo?",
      "choices": [
        {
          "label": "Prueba un inicio de sesión nuevo en el navegador con el método nuevo y confirma que se puede acceder a la vía de recuperación.",
          "verdict": "best",
          "outcome": "Un inicio de sesión nuevo correcto y una opción de recuperación protegida reducen el riesgo de bloqueo.",
          "explain": "Prueba antes de eliminar el método antiguo."
        },
        {
          "label": "Da por terminada la configuración porque el dispositivo mostró un aviso de passkey.",
          "verdict": "avoid",
          "outcome": "Ver un aviso no demuestra que el registro o inicio de sesión haya tenido éxito.",
          "explain": "Verifica la ruta de inicio de sesión real."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Eliminar primero el factor antiguo.** Inscriba y pruebe el reemplazo antes de retirar un método que funciona.
- **Tratar una clave de acceso como un plan de recuperación.** La pérdida de un dispositivo aún puede requerir un método de respaldo o la recuperación de la cuenta.
- **Guardar los códigos de recuperación junto al dispositivo.** Almacénelos en un lugar protegido con controles de acceso independientes.
- **Confundir 2FA del navegador con la autenticación de Git.** Use un token para HTTPS o una clave SSH para las operaciones SSH.
- **Suponer que los SMS funcionan en todas partes.** Compruebe los países admitidos y prefiera un método confiable para la situación del usuario.
:::

:::exam-lens Enfoque del examen
- Explique cómo 2FA agrega una prueba adicional a la contraseña.
- Reconozca los tipos de factores disponibles y la función de las claves de acceso.
- Planifique la recuperación antes de reemplazar o perder un dispositivo autenticador.
- Distinga el inicio de sesión en el navegador de la autenticación mediante token HTTPS y SSH.
:::

## Resumen

- 2FA hace que la contraseña por sí sola sea insuficiente para iniciar sesión en un navegador.
- Cuando 2FA está habilitada, las claves de acceso pueden satisfacer tanto los requisitos de contraseña como los de 2FA.
- Los códigos de recuperación y los métodos alternativos deben verificarse antes de reemplazar un dispositivo.
- Los métodos de seguridad del navegador no reemplazan los tokens HTTPS ni las claves SSH para el acceso desde la línea de comandos.
- Pruebe el acceso nuevo antes de eliminar el factor antiguo.
