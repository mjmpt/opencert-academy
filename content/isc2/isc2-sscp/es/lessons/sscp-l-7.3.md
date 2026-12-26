---
id: sscp-l-7.3
exam: isc2-sscp
exam_version: exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)
objective_ids:
- sscp-7.3
lang: es
title: Gestión y administración de dispositivos móviles
summary: Las flotas móviles necesitan inscripción, modelos de propiedad, líneas base de política y control de ciclo de vida. La separación en
  contenedores protege los datos organizativos en dispositivos personales usados para trabajar. El cifrado, los códigos y el borrado remoto abordan
  la pérdida, mientras los controles de aplicaciones limitan la fuga de datos. El acceso a la red de dispositivos móviles necesita autenticación
  con certificados y alcanzabilidad limitada. Los procesos de salida y cambio de rol deben retirar con prontitud el acceso organizativo.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/124/r2/final
  title: NIST SP 800-124 Rev. 2, Guidelines for Managing Mobile Device Security (NIST)
  checked: 2026-12-10
  expect:
  - Guidelines for Managing the Security of Mobile Devices in the Enterprise
- url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
  title: NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)
  checked: 2026-12-10
  expect:
  - Security and Privacy Controls for Information Systems and Organizations
- url: https://www.cisecurity.org/controls/v8
  title: CIS Critical Security Controls Version 8 (CIS)
  checked: 2026-12-10
  expect:
  - CIS Critical Security Controls Version 8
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
Personas asesoras usan teléfonos personales para correo, documentos y llamadas con clientes, mientras la empresa no tiene una línea clara entre fotos privadas y archivos de clientes. Una persona asesora se marcha para unirse a una competidora, y nadie sabe si quedan documentos de la empresa en el teléfono o qué cuentas aún aceptan sesiones desde él. Esta lección cubre la administración móvil que respeta los modelos de propiedad: dispositivos corporativos bajo control completo, dispositivos personales con un contenedor de trabajo gestionado, y pasos de ciclo de vida que retiran limpiamente el acceso organizativo al marcharse.
:::

## Lo que necesita saber

### Modelos de propiedad e inscripción

La administración móvil empieza nombrando quién es dueño del dispositivo y de los datos. Los dispositivos corporativos totalmente gestionados aceptan los controles más fuertes: inscripción antes de la entrega, cifrado del dispositivo, política de códigos, despliegue de aplicaciones y borrado remoto de todo el dispositivo. Los dispositivos personales usados para trabajar, a menudo denominados dispositivos aportados por la persona usuaria, aceptan un contenedor gestionado que guarda correo laboral, documentos y aplicaciones, mientras las áreas privadas permanecen fuera del control organizativo. Los dispositivos compartidos como escáneres de almacén necesitan perfiles de quiosco y procedimientos de traspaso por turno. La inscripción vincula certificados del dispositivo con usuarios y registra el modelo de propiedad, lo cual decide qué pueden inspeccionar o borrar las administraciones. El acceso no inscrito a sistemas sensibles debe fallar en cerrado. Los enunciados de examen señalan la propiedad con teléfonos personales y datos de clientes. Respete el límite del contenedor en dispositivos personales, exija inscripción para datos corporativos, y nunca finja que un teléfono privado está totalmente gestionado solo por la redacción de una política.

### Líneas base de política y protección de contenedores

Las líneas base gestionadas abordan las amenazas que los dispositivos móviles enfrentan en realidad. El cifrado del dispositivo y los códigos fuertes protegen el hardware perdido. La imposición de actualizaciones del sistema operativo y de aplicaciones cierra defectos conocidos mientras las excepciones llevan fecha. La detección de jailbreak o root restringe el acceso sensible a dispositivos comprometidos. Los contenedores de trabajo separan documentos y credenciales corporativas, bloquean la copia a aplicaciones personales donde la política lo exige, aplican VPN por aplicación para un alcance limitado de red, y borran solo el contenedor al marcharse o ante compromiso. La evaluación de aplicaciones controla qué aplicaciones de negocio pueden manejar datos, y las vías no gestionadas de uso compartido de aplicaciones se bloquean para contenido regulado. Los servicios de ubicación necesitan límites de propósito y honestidad en el aviso de privacidad. Las respuestas de examen deben combinar comprobaciones de salud del dispositivo con deberes del contenedor. Una regla de códigos en un teléfono personal no gestionado protege poco, mientras un contenedor gestionado con acceso basado en salud protege los datos que la empresa realmente posee.

### Autenticación y alcance de red

El acceso móvil debe autenticar a la vez al usuario, el certificado del dispositivo y la sesión de la aplicación. Los proveedores modernos de identidad emiten tokens breves condicionados al cumplimiento del dispositivo, y añaden factores resistentes al phishing para acciones sensibles. Los túneles VPN por aplicación transportan solo tráfico gestionado de aplicaciones hacia redes acotadas, en lugar de extender la LAN de oficina a un teléfono en red inalámbrica pública. El acceso condicional puede elevar los desafíos o denegar cuando fallan la antigüedad de parches, el estado de jailbreak o las comprobaciones de cifrado. Los procedimientos para dispositivo perdido revocan tokens y certificados más rápido que borrar hardware que puede estar sin conexión. Las vías de restablecimiento de mesa de ayuda para la inscripción móvil necesitan el mismo rigor de prueba de identidad que los restablecimientos de escritorio. Los enunciados de examen sobre teléfonos que alcanzan sistemas de finanzas desde redes inalámbricas de cafeterías apuntan a una confianza de red demasiado amplia. Limite la alcanzabilidad móvil por aplicación, verifique continuamente la salud del dispositivo y revoque las sesiones ante compromiso o salida.

### Ciclo de vida, límites de privacidad y retirada

Las flotas móviles cambian a diario mediante sustituciones, movimientos de rol y salidas. Las incorporaciones se inscriben antes del acceso sensible, las personas que se mueven conservan solo los contenedores y aplicaciones que su rol nuevo necesita, y las personas que se marchan pierden los datos del contenedor, los certificados y las sesiones en la fecha de salida con confirmación registrada. Las reparaciones y sustituciones transfieren la inscripción con cuidado para que los dispositivos restablecidos de fábrica no se reincorporen como hardware desconocido. Los límites de privacidad son controles operativos, no cortesías: la gestión de dispositivos personales debe declarar qué datos de inventario y ubicación pueden ver las administraciones, sobre todo bajo la ley laboral y las reglas de consejos de empresa en algunas jurisdicciones. La retirada de dispositivos corporativos retira la inscripción, las cuentas y los datos con evidencia de sanitización antes de la reventa o eliminación. Las respuestas de examen deben secuenciar inscripción, acceso basado en salud, borrado del contenedor al marcharse para dispositivos personales, y borrado completo más sanitización para la retirada corporativa. La honestidad sobre la propiedad hace lícitos y eficaces esos pasos.

## Cómo funciona en la práctica

La empresa asesora separa los modelos corporativo y personal. El extracto siguiente muestra registros de inscripción y acciones de salida para dispositivos personales.

```text
Extracto de inscripción móvil, empresa de asesoría
Modelos de propiedad en uso:
  Tabletas corporativas para asesores en instalaciones de clientes, perfil totalmente administrado
  Teléfonos personales para correo y calendario, solo contenedor laboral administrado
Comprobaciones de referencia antes del acceso confidencial:
  Cifrado del dispositivo activado, código de acceso presente y sistema operativo dentro del período de soporte
  Comprobación de jailbreak aprobada; solo aplicaciones administradas para documentos de clientes
  Certificado de dispositivo válido y vinculado al usuario inscrito
Acciones de baja para teléfonos personales:
  Contenedor laboral borrado, certificados revocados, sesiones terminadas y confirmación registrada
  Las fotos privadas y las cuentas personales no se tocan por diseño
  El servicio de asistencia confirma que no quedan documentos de clientes fuera del contenedor en las aplicaciones administradas
```

La claridad sobre la propiedad hizo posibles todos los controles posteriores. Las tabletas corporativas aceptaron gestión completa, los teléfonos personales aceptaron deberes de contenedor con las áreas privadas respetadas, y el manejo de salidas borró los datos de la empresa sin tocar el contenido personal. El acceso basado en salud ligó los tokens al cifrado, al estado de parches y a las comprobaciones de jailbreak en lugar de confiar para siempre en el día de inscripción. Para el examen, nombre primero el modelo de propiedad y después aplique los deberes de contenedor, autenticación y ciclo de vida que ese modelo permite. Las políticas escritas para hardware corporativo fallan en dispositivos personales, y viceversa. La protección de datos sigue al contenedor y a los certificados, no a las intenciones. Los guiones de mesa de ayuda deben seguir la misma lógica de propiedad durante las llamadas de soporte. Las personas asesoras en dispositivos personales reciben correcciones del contenedor y ayuda de inscripción, nunca instrucciones que exijan entregar el lado privado del teléfono. Las personas asesoras en tabletas corporativas reciben soporte completo del dispositivo, incluidas actualizaciones y diagnósticos remotos dentro de la política declarada. Registrar qué modelo produjo cada aumento de tickets ayuda a la gerencia a mejorar la orientación de inscripción donde se agrupan los fallos. La calidad del soporte y la honestidad en privacidad se refuerzan mutuamente cuando los guiones respetan el límite desde la primera pregunta.

### Comparación

| Modelo de propiedad | Alcance de la administración | Acción al marcharse |
| --- | --- | --- |
| Corporativo totalmente gestionado | Política de todo el dispositivo, aplicaciones y borrado | Borrado completo, retirada de cuentas y registro de sanitización |
| Personal con contenedor de trabajo | Solo aplicaciones gestionadas y datos del contenedor | Borrado del contenedor con áreas privadas intactas |
| Dispositivo operativo compartido | Perfil de quiosco y aplicaciones por rol | Fin de sesión, limpieza de datos y comprobación de traspaso |
| Personal no gestionado | Sin controles organizativos | Sin acceso sensible, retire cuentas manualmente al marcharse |
| Dispositivo corporativo perdido | Bloqueo y borrado remotos cuando sea alcanzable | Revoque certificados y sesiones de inmediato en cualquier caso |

Haga corresponder la fuerza de control con la propiedad con honestidad. El borrado del contenedor protege los datos de la empresa en teléfonos personales, mientras la retirada corporativa necesita evidencia completa de sanitización.

:::predict Un empleado informa que perdió un teléfono personal inscrito para el correo laboral. La consola de administración muestra un perfil de trabajo separado y el dispositivo está desconectado. ¿Puede el equipo informar que se eliminaron todos los datos laborales?
Siga el procedimiento aprobado para dispositivos perdidos, revoque el acceso laboral y solicite la acción de administración permitida. Registre el estado pendiente hasta que llegue la confirmación. Un comando en cola no demuestra que se haya entregado. Respete el alcance del acuerdo para dispositivos personales y distinga la revocación del acceso en el servidor de la eliminación de datos del teléfono.
:::

:::warning Errores comunes
- Exigir derechos de borrado completo sobre teléfonos personales que la empresa no posee.
- Permitir que dispositivos personales no inscritos alcancen sistemas sensibles con confianza y contraseñas.
- Comprobar la salud del dispositivo solo en la inscripción mientras parches y jailbreaks derivan después.
- Dejar contenedores, certificados y sesiones activos tras la marcha de una persona asesora.
- Inspeccionar áreas privadas del dispositivo más allá del alcance declarado y lícito de gestión.
:::

:::exam-lens Enfoque del examen
- Clasifique los modelos de propiedad corporativo, contenedor personal y dispositivo compartido.
- Imponga cifrado, códigos, actualizaciones y comprobaciones de salud antes del acceso sensible.
- Separe los datos de trabajo en contenedores gestionados con vías controladas de uso compartido.
- Limite el alcance de red móvil por aplicación con autenticación de certificado del dispositivo.
- Retire contenedores, certificados y sesiones con prontitud al marcharse o ante compromiso.
:::

## Resumen

- Las flotas móviles necesitan inscripción, modelos de propiedad, líneas base de política y control de ciclo de vida.
- La separación en contenedores protege los datos organizativos en dispositivos personales usados para trabajar.
- El cifrado, los códigos y el borrado remoto abordan la pérdida, mientras los controles de aplicaciones limitan la fuga de datos.
- El acceso a la red de dispositivos móviles necesita autenticación con certificados y alcanzabilidad limitada.
- Los procesos de salida y cambio de rol deben retirar con prontitud el acceso organizativo.
