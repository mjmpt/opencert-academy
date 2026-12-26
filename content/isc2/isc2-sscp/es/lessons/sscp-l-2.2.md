---
id: sscp-l-2.2
exam: isc2-sscp
exam_version: exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)
objective_ids:
- sscp-2.2
lang: es
title: Arquitecturas de confianza entre redes y federación
summary: Las arquitecturas de confianza deciden qué identidades externas aceptará un sistema y en qué condiciones. El inicio de sesión único concentra
  comodidad y riesgo en una sesión autenticada. La federación permite que un socio afirme la identidad mientras el servicio dependiente aplica
  su propia autorización. La confianza debe estar limitada en alcance, limitada en tiempo y revocable, con señales acordadas para incidentes.
  La sincronización de directorios y el acceso de invitados necesitan control de ciclo de vida como cualquier otra vía de identidad.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/63/b/final
  title: NIST SP 800-63B, Digital Identity Guidelines (NIST)
  checked: 2026-12-10
  expect:
  - Digital Identity Guidelines
- url: https://www.rfc-editor.org/rfc/rfc6749.txt
  title: RFC 6749, OAuth 2.0 Authorization Framework (IETF)
  checked: 2026-12-10
  expect:
  - The OAuth 2.0 Authorization Framework
- url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
  title: NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)
  checked: 2026-12-10
  expect:
  - Security and Privacy Controls for Information Systems and Organizations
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
Un fabricante permite que una empresa contratista de mantenimiento inicie sesión en un portal de planta con las cuentas de la empresa contratista, para que el personal de ingeniería de planta deje de emitir contraseñas compartidas. Seis meses después, la persona administradora del portal pregunta qué ocurre cuando la contratista despide a una persona empleada, quién revoca el acceso al portal y si una persona usuaria contratista podría alcanzar el sistema de finanzas mediante la misma confianza. Esta lección explica las arquitecturas de confianza que responden a esas preguntas antes de conceder la confianza: federación, inicio de sesión único, confianza limitada en alcance y deberes de revocación.
:::

## Lo que necesita saber

### Modelos de confianza entre organizaciones

Una arquitectura de confianza define cuyas afirmaciones de identidad acepta un sistema, para qué servicios y en qué condiciones. El modelo más sencillo es el de cuentas locales, donde cada sistema posee sus contraseñas y la lista de usuarios crece con cada socio. El inicio de sesión único mantiene la propiedad local pero centraliza el inicio mediante un proveedor de identidad dentro de la organización, de modo que el personal se autentica una vez y recorre los servicios internos. La federación extiende esa idea a través de límites organizativos: el proveedor de identidad socio autentica a sus propios usuarios y afirma reclamaciones firmadas al servicio dependiente, que aún decide qué puede hacer cada persona usuaria afirmada. Los patrones repetidos incluyen portales empresa a empresa, servicios compartidos de investigación y esquemas gubernamentales de inicio de sesión. Cada modelo intercambia administración, riesgo y fricción de usuario de forma distinta. Las cuentas locales multiplican contraseñas y usuarios obsoletos. La federación evita compartir contraseñas y centraliza el manejo de salidas en el proveedor de origen, pero hace que el servicio dependiente dependa de la calidad de autenticación del socio. Los enunciados de examen señalan el modelo con pistas sobre qué contraseña se teclea, quién afirma la identidad y quién concede derechos de aplicación. Nombre esos roles antes de juzgar el diseño.

### Mecánica de la federación sin magia

En un intercambio típico de federación, la persona usuaria visita el servicio dependiente, es redirigida al proveedor de identidad de origen, se autentica allí y regresa con una afirmación firmada o token que declara identidad, hora de autenticación y reclamaciones de grupo. Los protocolos que portan este patrón incluyen SAML para federación empresarial basada en navegador y OpenID Connect construido sobre flujos de token de OAuth 2.0. El servicio dependiente verifica la firma contra metadatos de confianza, comprueba vencimiento y audiencia, mapea las reclamaciones a roles locales y aplica sus propias reglas de autorización. Las anclas de confianza y la publicación de metadatos deciden qué firmas de proveedor se aceptan, de modo que los metadatos deben llegar por canales protegidos y rotar según calendario. La desviación de reloj, los metadatos obsoletos y el mapeo excesivamente amplio de reclamaciones causan fallos prácticos como usuarios válidos rechazados tras un cambio de clave. La vida de una afirmación debe ser breve, con exigencia de inicio reciente para pasos sensibles. Las opciones de examen confunden a menudo autenticación con autorización. El proveedor de origen prueba quién inició sesión. El servicio dependiente solo decide qué puede tocar esa persona, y ambas mitades deben ser correctas para que el acceso sea seguro.

### Limitación de alcance, revocación y señales de incidente

La confianza debe limitarse a servicios y roles nombrados, limitarse en el tiempo y ser revocable sin reconstruir la relación. Una confianza de portal de mantenimiento debe admitir a técnicos contratistas a los sistemas de planta que atienden, nunca a finanzas, y el mapeo de reclamaciones debe conceder por defecto el rol de privilegio mínimo. La revocación corre con dos relojes: el proveedor de origen desactiva la cuenta contratista al terminar el empleo, y el servicio dependiente hace vencer sesiones y afirmaciones en caché lo bastante rápido para que los derechos obsoletos mueran dentro de una ventana acordada. Las señales de incidente completan el diseño: el servicio dependiente debe poder notificar al proveedor sobre sospechas de compromiso, y el proveedor debe poder empujar o publicar con prontitud la desactivación de cuentas. Los términos contractuales deben declarar mínimos de autenticación, tiempos de notificación y derechos de auditoría, porque la confianza técnica sin obligaciones es esperanza. Las vías de sincronización de directorios e invitados merecen la misma disciplina, ya que las cuentas obsoletas sincronizadas reviven en silencio una confianza que la administración creyó haber retirado. Las respuestas de examen que limitan la confianza, acotan la vida de sesión y ensayan la revocación superan a las que celebran la federación como automáticamente segura.

### Riesgos y controles del inicio de sesión único

El inicio de sesión único mejora la seguridad cuando sustituye la reutilización de contraseñas por una autenticación sólida y concentra el riesgo en el reconocimiento del proveedor de identidad. El compromiso de la cuenta central o de la sesión puede alcanzar cada servicio conectado, el robo de credenciales escala y la caída del proveedor bloquea el entorno. Los controles refuerzan por ello el centro: MFA resistente al phishing para administración y acciones sensibles, políticas estrictas de sesión, acceso condicional por dispositivo y riesgo de ubicación, y monitorización de anomalías en la emisión de tokens. Existen cuentas de rotura de cristal para el fallo del proveedor, aisladas de los procesos normales de incorporación y alarmadas ante cualquier uso. Los servicios dependientes deben aún aplicar el privilegio mínimo por aplicación, de modo que una sesión válida de inicio de sesión único no signifique derechos universales. Los enunciados de examen con un inicio que abre muchas puertas ponen a prueba si se ven ambos lados. Elogie la eliminación de contraseñas compartidas y reutilizadas, y después exija limitación de alcance, monitorización, rapidez de revocación y un respaldo probado. La federación entre empresas hereda la misma lógica con contratos añadidos: confíe en la afirmación solo hasta donde permitan el alcance, la vida útil y los deberes.

## Cómo funciona en la práctica

El fabricante documenta la confianza contratista antes de extenderla. El extracto siguiente muestra el mapeo limitado de reclamaciones y la prueba de revocación usada en la revisión del contrato.

```text
Registro de confianza de federación, portal de planta
Proveedor de origen: proveedor de identidad del contratista; aserciones firmadas mediante metadatos de federación
Afirmaciones aceptadas: ID de usuario, grupo de empleador contractor_tech y hora de autenticación
Asignación local:
  contractor_tech -> portal role maintenance_view_and_ticket only
  Cualquier otro grupo -> sin rol en el portal; acceso denegado y registrado
  Los sistemas financieros no están federados con este proveedor
Reglas de sesión:
  Aserción aceptada durante un máximo de 8 horas; se requiere un inicio de sesión reciente para las exportaciones
  El proveedor debe desactivar a quienes se marchen dentro de las 4 horas laborales posteriores a su salida
Resultado de la prueba de revocación:
  Se desactivó una cuenta de contratista de prueba en el proveedor; el acceso al portal falló dentro de 1 hora
  La sesión existente del portal terminó en la siguiente comprobación de token; se registró el evento
```

El registro responde directamente a las tres preguntas de la administración. El personal contratista se autentica en origen, el portal solo concede derechos y la revocación se probó en lugar de suponerse. La limitación de alcance muestra la segunda defensa: incluso una afirmación genuina de contratista alcanza solo el rol de mantenimiento, y finanzas nunca se conectó a esta confianza. Los límites de sesión acotan los derechos obsoletos entre la desactivación del proveedor y las comprobaciones del portal. Para el examen, divida todo enunciado de federación en tres roles: el proveedor de origen autentica, el servicio dependiente autoriza, y las anclas de confianza de metadatos deciden qué afirmaciones cuentan. Las respuestas que fusionan esos roles, conceden derechos amplios solo por una afirmación o suponen que la revocación es instantánea deben perder.

### Comparación

| Modelo | Quién autentica a la persona usuaria | Quién concede derechos de aplicación |
| --- | --- | --- |
| Cuentas locales | Cada servicio por separado | Cada servicio mediante su propia lista de usuarios |
| Inicio de sesión único | Proveedor central interno de identidad | Cada servicio conectado aún mapea roles |
| Federación | Proveedor de identidad de origen socio | El servicio dependiente mapea reclamaciones a roles locales |
| Acceso de invitado | Proveedor de invitación o cuenta local de invitado | Servicio anfitrión con vencimiento y responsable patrocinador |
| Directorio sincronizado | Las reglas del directorio de origen siguen a las cuentas | El lado receptor aún debe limitar y revisar |

La autenticación y la autorización permanecen separadas en todo modelo sólido. El lado de origen prueba la identidad y el lado dependiente decide los derechos dentro de una confianza limitada y revocable.

:::predict El proveedor de identidad registra un inicio de sesión correcto, pero el proveedor de servicios rechaza la aserción porque indica la audiencia de preparación. ¿Qué equipo debe revisar el siguiente registro?
Pida a los responsables de la federación que comparen la audiencia de producción prevista con la aserción y la configuración del servicio. El usuario ya se autenticó. Restablecer la contraseña dejaría intacta la discrepancia de audiencia.
:::

:::warning Errores comunes
- Confundir un inicio federado válido con derechos automáticos dentro del servicio dependiente.
- Conceder roles amplios desde reclamaciones de grupo sin mapeo de privilegio mínimo por servicio.
- Suponer que la desactivación de una persona que se marcha en el socio revoca al instante las sesiones del portal.
- Confiar en metadatos sin firma u obsoletos cuando rotan las claves del proveedor.
- Federar sistemas de finanzas o administración a una confianza socia construida para acceso estrecho de mantenimiento.
:::

:::exam-lens Enfoque del examen
- Identifique modelos locales, de inicio de sesión único y federados a partir de quién autentica a quién.
- Separe la autenticación del proveedor de origen de la autorización del servicio dependiente.
- Limite las afirmaciones por servicio, reclamación, audiencia, vida útil y frescura para pasos sensibles.
- Pruebe la rapidez de revocación para la desactivación del proveedor y las sesiones existentes.
- Refuerce el proveedor central con monitorización, control de rotura de cristal y diseño de respaldo.
:::

## Resumen

- Las arquitecturas de confianza deciden qué identidades externas aceptará un sistema y en qué condiciones.
- El inicio de sesión único concentra comodidad y riesgo en una sesión autenticada.
- La federación permite que un socio afirme la identidad mientras el servicio dependiente aplica su propia autorización.
- La confianza debe estar limitada en alcance, limitada en tiempo y revocable, con señales acordadas para incidentes.
- La sincronización de directorios y el acceso de invitados necesitan control de ciclo de vida como cualquier otra vía de identidad.
