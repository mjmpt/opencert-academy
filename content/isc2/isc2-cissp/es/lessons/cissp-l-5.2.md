---
id: cissp-l-5.2
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-5.2
lang: es
title: Diseñar una estrategia de identificación y autenticación
summary: Grupos y roles, factores de autenticación y errores biométricos, MFA, niveles de garantía de NIST, gestión de sesiones, registro y verificación,
  gestión de credenciales, SSO, acceso JIT e identidades para dispositivos y servicios.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/63/4/final
  title: SP 800-63-4, Digital Identity Guidelines (NIST)
  checked: 2026-11-25
  expect:
  - digital identity
- url: https://csrc.nist.gov/pubs/sp/800/63/b/4/final
  title: SP 800-63B-4, Authentication and Authenticator Management (NIST)
  checked: 2026-11-25
  expect:
  - authenticator
- url: https://csrc.nist.gov/glossary/term/biometrics
  title: Biometrics (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - biometric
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
Un banco minorista fija tres objetivos para el año que viene. Los clientes deben poder iniciar sesión sin contraseñas. El personal debe usar un único inicio de sesión para todas las aplicaciones internas, con comprobaciones más estrictas para aprobar pagos. Y las 300 cuentas de servicio que ejecutan trabajos por lotes, muchas con contraseñas guardadas en scripts, deben dejar de usar secretos estáticos compartidos. El CISO pide al arquitecto de identidad una única estrategia que cubra a las personas, los dispositivos y los servicios. El arquitecto parte de las Digital Identity Guidelines de NIST y construye la estrategia en torno a los niveles de garantía, la elección de autenticadores y la gestión del ciclo de vida.
:::

## Lo que necesita saber
### Identificación frente a autenticación

La **identificación** es la afirmación de una identidad: un nombre de usuario, una dirección de correo, un número de cliente. La **autenticación** demuestra esa afirmación. Una estrategia tiene que definir ambas cosas: cómo se crean y se nombran las identidades, y cómo se comprueban en cada inicio de sesión.

### Registro, verificación y establecimiento

Antes de emitir una credencial, la organización debe saber a quién se la emite. La **verificación de identidad (identity proofing)** recoge y comprueba pruebas, como la revisión de un documento oficial, la consulta a bases de datos o la verificación presencial. NIST SP 800-63-4 describe los **niveles de garantía de identidad (IAL)**: los niveles más altos exigen pruebas más sólidas y verificaciones más rigurosas. Un banco que abre cuentas en línea necesita una verificación fuerte; un formulario para suscribirse a un boletín no necesita ninguna.

### Factores de autenticación

| Factor | Ejemplos | Notas |
|---|---|---|
| Algo que sabe | Contraseña, frase de contraseña, PIN | Pueden ser objeto de phishing y adivinarse; NIST prefiere la longitud y las comprobaciones de filtraciones frente a las reglas de complejidad y la rotación forzada |
| Algo que tiene | App de autenticación, llave de seguridad de hardware, tarjeta inteligente, passkey en un dispositivo | La solidez varía; los códigos de un solo uso pueden robarse por phishing, los autenticadores criptográficos resisten el phishing |
| Algo que es | Huella dactilar, rostro, iris, voz | Normalmente activa un autenticador local; no se puede cambiar si se compromete |

El contexto adicional, como la ubicación, el estado del dispositivo o el comportamiento, se usa a menudo como señal de riesgo, no como factor por sí solo. La **autenticación multifactor (MFA)** combina tipos de factores distintos. Dos contraseñas no son MFA.

### Precisión biométrica

Los sistemas biométricos cometen dos tipos de errores:

- **Tasa de falso rechazo (FRR)**, error de tipo I: se rechaza a un usuario legítimo. Molesta a los usuarios.
- **Tasa de falsa aceptación (FAR)**, error de tipo II: se acepta a un impostor. Es el error más grave desde el punto de vista de la seguridad.
- **Tasa de error cruzado (CER)**, o tasa de error igual: el punto en el que FRR y FAR son iguales. Un CER más bajo significa un sistema más preciso, y se usa para comparar productos.

Aumentar la sensibilidad reduce la FAR pero eleva la FRR. Las puertas de alta seguridad aceptan más falsos rechazos para mantener las falsas aceptaciones en niveles muy bajos.

### Garantía de autenticación

NIST SP 800-63B-4 define los **niveles de garantía de autenticación (AAL)**. Los niveles más altos exigen MFA y, en el nivel máximo, autenticadores respaldados por hardware y resistentes al phishing. Hoy, la **resistencia al phishing** es lo que más importa: las llaves de seguridad FIDO2, las passkeys y los certificados PIV o de tarjeta inteligente vinculan el inicio de sesión al sitio real, de modo que un sitio falso no puede reutilizarlo.

### Gestión de sesiones

La autenticación no es un evento único. Las sesiones necesitan tiempos de espera por inactividad y absolutos, protección de los tokens de sesión (cookies seguras, vinculación al dispositivo cuando sea posible), nueva autenticación para acciones sensibles como la aprobación de pagos, y un cierre de sesión fiable que invalide los tokens en el servidor.

### Grupos, roles y escala

Asignar acceso a personas individuales no escala. Los **grupos** y los **roles** permiten a los administradores conceder acceso una vez a una función laboral. La estrategia de identidad define quién es el propietario de cada rol, cómo se asigna a las personas a los roles y con qué frecuencia se revisa la pertenencia.

### Gestión de credenciales

- Guarde las contraseñas de los usuarios solo en el servidor, como hashes con sal y lentos.
- Use gestores de contraseñas corporativos para las credenciales administrativas compartidas, con reserva y rotación.
- Elimine los secretos escritos directamente en el código y en los scripts; use gestores de secretos.
- Para servicios y cargas de trabajo, prefiera **identidades gestionadas**, certificados o **federación de identidades de carga de trabajo**, que emiten credenciales de corta duración en lugar de claves estáticas.

### SSO, federación y acceso just-in-time

El **inicio de sesión único (SSO)** permite a un usuario autenticarse una sola vez ante un proveedor de identidad y acceder a muchas aplicaciones. Reduce la proliferación de contraseñas y hace que la MFA y el proceso de bajas sean coherentes, pero concentra el riesgo en el proveedor de identidad, que necesita la protección más sólida. La **federación** extiende el SSO entre organizaciones. El **acceso just-in-time (JIT)** concede derechos superiores solo cuando hacen falta y los retira automáticamente después, reduciendo la ventana para un uso indebido.

## Cómo funciona en la práctica

### La estrategia del banco en una página

```text
Clientes
  Verificación: comprobación en línea del documento de identidad + coincidencia
                con los registros del banco (IAL más alto para cuentas nuevas)
  Inicio de sesión: passkeys en el teléfono del cliente; alternativa con
                aprobación mediante app
  Pagos: nueva autenticación con la passkey para beneficiarios nuevos

Personal
  Verificación: incorporación de RR. HH. con comprobación presencial del documento
  Inicio de sesión: SSO con MFA resistente al phishing (llaves de seguridad o
                passkeys de plataforma)
  Pagos: nueva autenticación de paso adicional para las aprobaciones; tiempo de
         espera por inactividad de 15 minutos
  Administradores: identidades de administración separadas, elevación JIT
                   mediante PAM, grabación de sesiones

Servicios y dispositivos
  Trabajos por lotes: identidades gestionadas o certificados; sin contraseñas en los scripts
  Dispositivos: certificados emitidos por la PKI del banco, comprobados en el acceso a la red
  Secretos: gestor central de secretos, rotación automática, acceso registrado
```

### Comparar autenticadores para el personal

| Autenticador | Resistente al phishing | Esfuerzo del usuario | Notas |
|---|---|---|---|
| Solo contraseña | No | Bajo | No aceptable para el personal |
| Código por SMS | No | Medio | Vulnerable al intercambio de SIM y al phishing |
| Código de app de autenticación | No | Medio | Mejor que SMS; sigue siendo vulnerable al phishing |
| Notificación push con coincidencia de número | Parcialmente | Bajo | Reduce los ataques por fatiga de notificaciones |
| Llave FIDO2 o passkey | Sí | Bajo | Preferido para el personal y los administradores |

:::predict Una persona encargada de nómina recibe una solicitud inesperada de aprobación cuando no está registrando ninguna operación. Luego, su gerente informa que recibió la misma solicitud en un segundo dispositivo. ¿Qué debería aconsejar el equipo de identidad?
Indique a la persona que rechace la solicitud y la informe por el canal aprobado. El gerente debe hacer lo mismo, y el equipo de identidad debe revisar los registros de inicio de sesión y aprobación antes de restablecer credenciales o cambiar accesos. Las solicitudes repetidas son evidencia de un evento de autenticación que las personas no iniciaron, no un motivo para aprobar una por comodidad. Si los registros muestran un inicio de sesión correcto, revoque las sesiones pertinentes e investigue la cuenta conforme al proceso de incidentes. Compruebe si la cuenta tiene privilegios elevados o permisos para aprobar pagos, porque el impacto depende tanto de la autorización como de la autenticación. Para el personal y los administradores, dé preferencia a autenticadores resistentes al phishing, como llaves de seguridad o claves de acceso. Configure las vías de recuperación con un nivel de control comparable, ya que un método principal robusto puede quedar debilitado por una alternativa débil. El equipo también debe explicar cómo informar estas solicitudes y asegurarse de que la mesa de ayuda no pida revelar códigos de un solo uso. Registre el resultado y ajuste el tratamiento de alertas para que las solicitudes repetidas y no iniciadas por el usuario lleguen pronto a una persona analista.
:::

:::warning Errores comunes
- **Llamar MFA a dos factores de conocimiento.** Una contraseña y una pregunta de seguridad son del mismo tipo de factor.
- **Forzar cambios frecuentes de contraseña.** La guía de NIST prefiere frases de contraseña largas, comprobaciones de filtraciones y cambios solo cuando hay pruebas de compromiso.
- **Tratar el SSO como una debilidad en lugar de proteger el IdP.** El SSO es sólido cuando el proveedor de identidad tiene MFA resistente al phishing y monitorización.
- **Ignorar las identidades no humanas.** Las cuentas de servicio y las claves de API a menudo superan en número a las personas y tienen privilegios altos.
- **Saltarse la verificación de identidad.** Un autenticador sólido emitido a la persona equivocada no protege nada.
- **Configurar la biometría por comodidad en áreas de alta seguridad.** Ajuste la FAR a un valor bajo cuando el activo lo exija.
:::

:::exam-lens Enfoque del examen
- Distingue la identificación, la autenticación y la verificación de identidad.
- Clasifique los autenticadores por tipo de factor y juzgue su resistencia al phishing.
- Interprete la FRR, la FAR y la CER y elija una configuración biométrica.
- Diseñe la gestión de sesiones y la autenticación de paso adicional.
- Recomienda la gestión de credenciales para personas, dispositivos y servicios, incluidos el SSO y el acceso JIT.
:::

## Resumen

- La identificación afirma una identidad; la autenticación la demuestra; la verificación ocurre antes de emitir las credenciales.
- La MFA combina tipos de factores distintos; los autenticadores resistentes al phishing son la opción más sólida.
- La FAR (tipo II) es el error biométrico crítico para la seguridad; un CER más bajo indica un sistema mejor.
- Las sesiones necesitan tiempos de espera, protección de tokens y nueva autenticación para acciones sensibles.
- Los servicios y los dispositivos necesitan credenciales gestionadas y de corta duración, no secretos estáticos.
- El SSO y el acceso JIT reducen el riesgo cuando el proveedor de identidad está bien protegido.
