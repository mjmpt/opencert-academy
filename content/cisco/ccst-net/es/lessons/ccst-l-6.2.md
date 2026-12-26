---
id: ccst-l-6.2
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-6.2
lang: es
title: Conceptos fundamentales de seguridad
summary: Describir CIA confidencialidad integridad disponibilidad, AAA, MFA, cifrado, certificados, complejidad de contraseñas, almacenes de identidad
  y amenazas comunes.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc8446.txt
  title: Transport Layer Security Protocol Version 1.3 (RFC 8446)
  checked: 2026-12-09
  expect:
  - Transport Layer Security
  - TLS 1.3
- url: https://www.rfc-editor.org/rfc/rfc4251.txt
  title: SSH Protocol Architecture (RFC 4251)
  checked: 2026-12-09
  expect:
  - Secure Shell
  - transport layer
- url: https://www.rfc-editor.org/rfc/rfc9110.txt
  title: HTTP Semantics (RFC 9110)
  checked: 2026-12-09
  expect:
  - Hypertext Transfer Protocol
  - HTTP semantics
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
El personal hace clic en un enlace pulido de factura, un servidor rechaza un certificado válido y una cuenta bloqueada restablece la contraseña tres veces en una mañana. Los conceptos de seguridad se entrelazan en cada historia de usuario. Confidencialidad, integridad y disponibilidad nombran lo que significa protección. Autenticación, autorización y contabilidad nombran la maquinaria de acceso. El cifrado y los certificados transportan identidad y secreto por los cables. Phishing, malware, spam y denegación de servicio nombran las fuerzas opuestas. La fluidez de nivel inicial significa traducir con calma el pánico del usuario a esos términos y luego enrutar el incidente sin alterar la evidencia por descuido.
:::

## Lo que necesita saber

### Objetivos CIA para cada decisión de control

La confidencialidad significa que solo las partes autorizadas pueden leer los datos. El cifrado, el control de acceso y la seguridad física sirven a la confidencialidad. La integridad significa que los datos y sistemas permanecen exactos y sin alteraciones salvo por cambios autorizados. Los resúmenes hash, las firmas, el control de cambios y las copias de seguridad sirven a la integridad. La disponibilidad significa que los usuarios autorizados pueden alcanzar los sistemas cuando los necesitan. La redundancia, la planificación de capacidad, las copias de seguridad y la resistencia ante denegación de servicio sirven a la disponibilidad. Los controles a menudo equilibran objetivos unos contra otros. Un bloqueo agresivo de cuentas protege la confidencialidad y la integridad mientras arriesga la disponibilidad durante ataques de contraseñas. Los reactivos del examen nombran el objetivo al que sirve principalmente un control descrito.

La autenticación responde quién es usted. La autorización responde qué puede hacer tras demostrar su identidad. La contabilidad registra qué se hizo para auditoría y facturación. La tríada AAA estructura los sistemas de identidad desde servidores de inicio de sesión hasta control de acceso a la red. Un inicio de sesión exitoso con acceso denegado a un archivo es un límite de autorización, no un fallo de autenticación. Los registros completan la tríada conservando evidencia para investigaciones. La falta de contabilidad convierte los incidentes en recuerdos sin respaldo.

En listas extendidas aparecen a veces objetivos adicionales, incluidos el no repudio mediante firmas y la auditabilidad mediante registros. El alcance de nivel inicial se centra en los tres de CIA y los tres de AAA. La redacción de los escenarios asigna controles a objetivos: la transferencia cifrada de archivos sirve a la confidencialidad en tránsito. Las firmas digitales sirven a la integridad y al no repudio. El balanceo de carga y las copias de seguridad sirven a la disponibilidad. Nombrar el objetivo evita respuestas vagas llenas de palabras de seguridad sin precisión.

### Maquinaria de identidad: contraseñas, MFA, almacenes y certificados

Las reglas de complejidad de contraseñas combinan longitud, unicidad y resistencia a las adivinaciones. La guía moderna favorece frases de contraseña largas, verificación frente a listas filtradas, limitación de tasa y controles de bloqueo o retardo por encima de la rotación ritual de símbolos que impulsa la reutilización. La autenticación multifactor añade una segunda clase de prueba más allá del conocimiento, como una aplicación autenticadora o token de hardware de posesión, un factor biométrico de inherencia o una señal de ubicación en diseños basados en riesgo. MFA frena el robo de contraseñas y la reutilización en phishing, aunque los proxies de phishing en tiempo real aún capturan sesiones y los flujos de inscripción necesitan protección.

Los almacenes de identidad guardan cuentas y atributos. Los almacenes locales viven en un dispositivo. Los servicios de directorio centralizan muchos sistemas con replicación y políticas de grupo. Los proveedores de identidad en la nube federan el inicio de sesión entre aplicaciones con protocolos de inicio de sesión único. Cada almacén rige el aprovisionamiento, la velocidad de desaprovisionamiento, la política de contraseñas y las rutas de recuperación. Las cuentas huérfanas de personal saliente son hallazgos de auditoría en todos los modelos. Los restablecimientos de mesa de ayuda siguen reglas de verificación de identidad porque la recuperación de cuentas es la puerta de autenticación más débil en la mayoría de las organizaciones.

Los certificados vinculan claves públicas a identidades mediante autoridades de certificación. Los certificados TLS autentican servidores web y cifran sesiones. Los certificados de dispositivo autentican el acceso a la red. Los certificados de firma de código autentican a editores de software. El vencimiento, los nombres incorrectos, los emisores no confiables y los relojes desfasados producen las conocidas advertencias del navegador. La salud de certificados es higiene operativa con calendarios de renovación e inventario. Los algoritmos de cifrado se dividen en diseños simétricos para secreto masivo con claves compartidas y diseños asimétricos para intercambio de claves y firmas. TLS combina ambas familias en la práctica.

### Amenazas que el personal encuentra realmente

Los mensajes de phishing suplantan a remitentes confiables para capturar credenciales, pagos o ejecución de malware. El spam es correo masivo no solicitado que transporta phishing y malware a escala. Los señuelos modernos usan facturas verosímiles, avisos de entrega, avisos de documentos compartidos y suplantación de ejecutivos. Las credenciales capturadas alimentan toma de control de cuentas, reglas de buzón y oleadas internas de phishing. Las rutas de reporte importan tanto como los filtros. Los botones de reporte en un clic y las cabeceras preservadas aceleran la baja de campañas y las advertencias a otros usuarios.

El malware abarca virus, gusanos, troyanos, ransomware, software espía y cargadores entregados mediante adjuntos, descargas, medios extraíbles y servicios explotados. El ransomware cifra o roba datos para extorsión y convierte fallos de disponibilidad y confidencialidad en presión de pago. La defensa combina detección en puntos finales, aplicación de parches, mínimo privilegio, filtrado de correo, copias de seguridad probadas mediante restauración y segmentación de red. Los ataques de denegación de servicio inundan ancho de banda, servicios o recursos de aplicación para destruir la disponibilidad. Las inundaciones volumétricas apuntan a enlaces. Los ataques de protocolo y aplicación apuntan a servidores y tablas de estado.

Los primeros pasos ante un incidente protegen a las personas y la evidencia. Desconecte un punto final sospechoso de compromiso de las redes alcanzables bajo dirección de la política. Preserve pantallas, horas, direcciones de remitentes y hashes de archivos en lugar de borrar con entusiasmo. Restablezca credenciales mediante rutas aprobadas cuando el compromiso sea plausible. Escale a los responsables de seguridad con hechos en línea de tiempo. Las hazañas de mesa de ayuda que borran registros destruyen investigaciones. Los escenarios del examen premian la contención más la preservación de evidencia por encima de correcciones locales apresuradas.

## Cómo funciona en la práctica

Inspeccione una sospecha de advertencia de certificado en Windows comprobando la salud del reloj y los datos de dirección antes de culpar al servidor web.

```
Comprobaciones de identidad en Windows
ipconfig /all
w32tm /query /status
ping -n 4 gateway-name

Evidencia de advertencia del navegador que se debe registrar
Nombre del certificado mostrado
Emisor mostrado
Fechas de validez mostradas
Fecha y hora del reloj del dispositivo
```

Los datos de puerta de enlace y DNS provistos por DHCP verifican lo básico de direccionamiento. El estado del reloj revela desfases que pueden hacer que un certificado válido parezca aún no válido o vencido. Los campos del texto de advertencia identifican discrepancia de nombre frente a vencimiento frente a fallo de confianza. Cada veredicto enruta el trabajo de manera distinta: reparación del servicio de hora, renovación de certificado, corrección DNS o escalación de seguridad cuando la suplantación es plausible. La maquinaria de identidad se vuelve visible mediante esos cuatro campos.

| Concepto | Pregunta respondida | Control de ejemplo | Objetivo servido |
| --- | --- | --- | --- |
| Autenticación | Quién es usted | Contraseña más MFA | Compuerta de confidencialidad |
| Autorización | Qué puede hacer | Permisos de grupo en recursos | Acceso de mínimo privilegio |
| Contabilidad | Qué ocurrió | Registros centralizados con hora | Evidencia de investigación |
| Cifrado | Quién puede leer el contenido | TLS en puerto 443 | Confidencialidad en tránsito |
| Certificados | De quién es esta clave | Identidad de servidor firmada por CA | Integridad y confianza |

### Responder ante una posible divulgación de credenciales

Clasifica el incidente según lo que se sabe, no según lo que teme la persona. La contraseña introducida y la aprobación inesperada de MFA son indicios de que la cuenta puede estar expuesta. No demuestran a qué datos se accedió ni si se ejecutó malware. Registra el informe de la persona, el remitente y la hora del mensaje, la dirección de la página si se puede obtener de forma segura, la cuenta implicada y la hora del evento de MFA. Conserva el mensaje y los encabezados pertinentes según la política para que el equipo de seguridad pueda investigar el señuelo y avisar a otras personas.

Contén el incidente mediante los controles de identidad aprobados. El personal de seguridad puede revocar sesiones, restablecer o cambiar credenciales, confirmar la inscripción en MFA y revisar los registros de inicio de sesión y auditoría. Si también puede estar comprometido un endpoint, sigue el procedimiento de respuesta para endpoints y aíslalo solo según lo indique la política. No pidas a la persona que vuelva a visitar la página ni que reenvíe el enlace por un canal no aprobado. Restablecer la contraseña desde la mesa de ayuda quizá no invalide las sesiones activas ni elimine una regla maliciosa del buzón. Por eso, el responsable de identidad debe verificar el estado de la cuenta después de contener el incidente.

Explica en el ticket los objetivos de seguridad afectados. La confidencialidad puede estar en riesgo porque alguien podría leer datos de la cuenta. La integridad puede estar en riesgo si la cuenta permite cambiar registros o la configuración de reenvío. La disponibilidad puede verse afectada si se bloquea la cuenta o se interrumpe el acceso al servicio durante la respuesta. Registra qué se comprobó realmente, incluida la revocación de sesiones y la actividad pertinente de la cuenta, y qué sigue sin saberse. Este traspaso basado en evidencia evita tanto restar importancia a la divulgación de credenciales como afirmar una vulneración no confirmada.

:::predict Una persona del personal introdujo una contraseña en una página sospechosa de facturas y luego aprobó una solicitud inesperada de MFA. ¿Qué debe hacer primero la mesa de ayuda según el proceso de gestión de incidentes?
Escala el caso sin demora, conserva el mensaje y la evidencia disponible, y usa el procedimiento aprobado de respuesta de identidad para revocar o restablecer las credenciales expuestas y revisar las sesiones activas. No borres el mensaje ni limpies el dispositivo antes de que el personal de seguridad conserve lo que necesita. El incidente puede afectar la confidencialidad y la integridad. Una contención rápida ayuda a proteger la disponibilidad y las demás cuentas.
:::

```oca-lab
{
  "id": "ccst-net-credential-disclosure-response",
  "type": "branch",
  "title": "Contener una posible divulgación de credenciales y clasificar la evidencia",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Una persona del personal introdujo una contraseña en una página sospechosa de facturas y aprobó una solicitud inesperada de MFA. ¿Qué debe hacer primero la mesa de ayuda?",
      "choices": [
        {
          "label": "Conserva el mensaje y las horas de los eventos, escala el caso y usa el proceso aprobado para revocar o restablecer las credenciales y revisar las sesiones.",
          "verdict": "best",
          "outcome": "El responsable del incidente puede contener la posible exposición de la cuenta y conservar la evidencia para la investigación.",
          "explain": "La contraseña introducida y la aprobación de MFA justifican una revisión inmediata de identidad, pero no demuestran a qué datos se accedió. Conserva la evidencia y verifica el estado de la sesión y de la cuenta después de contener el incidente.",
          "next": "second"
        },
        {
          "label": "Pide a la persona que borre el mensaje y reinicie el equipo; después, espera a que vuelva a informar.",
          "verdict": "avoid",
          "outcome": "Se puede perder evidencia útil del mensaje mientras la credencial expuesta y cualquier sesión activa siguen sin atenderse.",
          "explain": "No destruyas evidencia ni des por hecho que reiniciar el equipo contiene un incidente de identidad. Conserva el mensaje y escala el caso mediante el procedimiento aprobado de respuesta de identidad."
        }
      ]
    },
    "second": {
      "prompt": "El registro de inicio de sesión muestra una comprobación de identidad correcta, pero aún no hay evidencia de que la persona haya abierto el recurso compartido de finanzas. ¿Qué debe concluir quien responde al incidente?",
      "choices": [
        {
          "label": "El inicio de sesión correcto demuestra que se copiaron los datos financieros, así que informa de un robo de datos confirmado.",
          "verdict": "avoid",
          "outcome": "El informe afirma más de lo que permite concluir la evidencia disponible sobre el inicio de sesión.",
          "explain": "Un evento de identidad correcto no demuestra que se haya accedido a archivos ni que se hayan extraído datos. Revisa la evidencia de permisos y auditoría, y señala como desconocidos los hechos que sigan sin confirmarse."
        },
        {
          "label": "La autenticación se completó correctamente; comprueba los registros de autorización y auditoría antes de afirmar que hubo acceso a los datos.",
          "verdict": "best",
          "outcome": "El registro del incidente distingue entre la comprobación de identidad, el permiso para leer el recurso compartido y la evidencia de que se usó.",
          "explain": "La autenticación responde quién inició sesión. La autorización determina a qué puede acceder esa identidad, y la contabilidad registra lo ocurrido. Un inicio de sesión correcto por sí solo no demuestra que se haya leído un archivo."
        }
      ]
    }
  }
}
```

### Registrar la diferencia entre el impacto confirmado y el posible

Un buen traspaso distingue un evento observado de sus posibles consecuencias. La persona informa que introdujo una contraseña y aprobó una solicitud inesperada. Quien responde puede confirmar la cuenta, el mensaje, la hora de la solicitud y los eventos de inicio de sesión, pero no debe afirmar que se copiaron registros sin evidencia de la fuente de auditoría pertinente. Indica qué se conservó, qué acciones de respuesta se completaron, quién se encarga de la investigación y cuándo tendrá lugar la siguiente revisión. Esa precisión ayuda al equipo de seguridad a decidir y evita alarmar innecesariamente a otras personas.

MFA es un segundo factor, no una garantía de que toda solicitud sea legítima. Quien apruebe una solicitud inesperada debe informarlo de inmediato, aunque el inicio de sesión parezca conocido. El equipo de identidad debe revisar las sesiones recientes y los cambios de la cuenta, incluidos el reenvío y las opciones de recuperación cuando esos registros estén disponibles. Si es necesario restablecer una credencial, usa el proceso de identidad aprobado y confirma que la sesión anterior ya no tenga acceso. No recopiles la contraseña de una persona ni le pidas que envíe un código de un solo uso a la mesa de ayuda. El personal de soporte nunca debe convertirse en una nueva vía de exposición de credenciales.

Después de contener el incidente, expresa la evidencia con los términos CIA y AAA usados en el ticket. El inicio de sesión de una cuenta corresponde a la autenticación. El acceso a un archivo concreto corresponde a la autorización. Un registro que muestra que se abrió el archivo es evidencia de contabilidad. La confidencialidad está en riesgo si una persona no autorizada puede leer información; la integridad está en riesgo si puede modificarla. La disponibilidad describe si las personas autorizadas aún pueden usar el servicio. Mantener claras estas distinciones hace que el informe del incidente sea útil tanto para quienes responden como para quienes auditan.

:::warning Errores comunes
- Llamar fallo de autenticación a todo problema de acceso cuando la autorización denegó el recurso.
- Tratar rituales de complejidad de contraseñas como sustituto de MFA y verificación de filtraciones.
- Borrar un mensaje sospechoso antes de preservar cabeceras y evidencia.
- Culpar a servidores por advertencias de certificado causadas por relojes de cliente desfasados.
- Reportar phishing reenviando el señuelo fuera de la ruta de reporte.
:::

:::exam-lens Enfoque del examen
- CIA nombra objetivos de protección. AAA nombra la maquinaria de acceso.
- MFA añade una segunda clase de prueba más allá de las contraseñas.
- Los almacenes de identidad centralizan cuentas, grupos y recuperación.
- Los certificados vinculan claves a nombres mediante autoridades.
- Phishing, malware, spam y denegación de servicio amenazan objetivos distintos.
:::

## Resumen

- Nombre el objetivo antes de elogiar un control.
- Autenticación, autorización y contabilidad fallan por separado.
- Los flujos de recuperación merecen el mismo rigor que los inicios de sesión.
- Los reportes de amenazas preservan evidencia por diseño.
- Escale el compromiso con la línea de tiempo y los artefactos intactos.
