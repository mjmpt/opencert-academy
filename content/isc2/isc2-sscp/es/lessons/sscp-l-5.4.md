---
id: sscp-l-5.4
exam: isc2-sscp
exam_version: exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)
objective_ids:
- sscp-5.4
lang: es
title: 'Infraestructura de clave pública: certificados, autoridades y confianza'
summary: La infraestructura de clave pública vincula identidades con claves públicas mediante certificados emitidos por autoridades. Las cadenas
  de confianza validan desde el certificado hoja a través de intermedios hasta una raíz confiable. La revocación, el vencimiento y la renovación
  mantienen exactos los certificados en organizaciones cambiantes. La protección de la clave privada y las operaciones de la autoridad deciden
  si todo el sistema merece confianza. Los fallos de PKI suelen implicar errores de validación, claves comprometidas o inventarios no gestionados.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc5280.txt
  title: RFC 5280, Internet X.509 PKI Certificate Profile (IETF)
  checked: 2026-12-10
  expect:
  - Public Key Infrastructure Certificate
- url: https://csrc.nist.gov/pubs/sp/800/57/pt1/r5/final
  title: NIST SP 800-57 Part 1 Rev. 5, Recommendation for Key Management (NIST)
  checked: 2026-12-10
  expect:
  - Recommendation for Key Management
- url: https://csrc.nist.gov/projects/cybersecurity-framework
  title: NIST Cybersecurity Framework (NIST)
  checked: 2026-12-10
  expect:
  - Cybersecurity Framework
- url: https://www.isc2.org/certifications/sscp
  title: SSCP certification (ISC2)
  checked: 2026-12-10
  expect:
  - Systems Security Certified Practitioner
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
Una persona del personal recibe una advertencia del navegador de que un certificado del portal de un proveedor está vencido y emitido para un nombre distinto, hace clic para continuar porque el pedido es urgente y sube documentos de precios. El proveedor dice que el certificado de su sitio web público está bien, mientras el portal de subida funciona bajo un nombre distinto con su propio certificado del que nadie es responsable. Esta lección explica cómo se supone que las autoridades de certificación, las cadenas, el vencimiento y la revocación vinculan nombres con claves, y cómo operar ese sistema para que las advertencias vuelvan a significar algo.
:::

## Lo que necesita saber

### Certificados y qué vinculan

Un certificado de clave pública es una declaración firmada que vincula un nombre o identidad de sujeto con una clave pública, con fechas de validez, usos permitidos e información del emisor. La firma de la autoridad permite que quienes verifican confíen en ese vínculo sin conocer a la persona titular de la clave. Los navegadores y sistemas operativos incluyen almacenes de confianza con autoridades raíz que aceptan por defecto. Los servidores presentan un certificado hoja más intermedios que forman una cadena hasta una raíz confiable, como perfila RFC 5280. La coincidencia de nombre importa: un certificado para un host no autentica a otro, y por eso la advertencia del portal del proveedor era significativa. El uso extendido de claves separa los propósitos de autenticación de servidor, autenticación de cliente, firma de código y firma de correo electrónico. Inspeccionar un certificado muestra emisor, sujeto, fechas y huella, evidencia útil durante incidentes. Los enunciados de examen señalan problemas de PKI con fechas vencidas, nombres erróneos, emisores desconocidos o advertencias superadas con clics. Cada síntoma rompe un enlace distinto del vínculo, de modo que nombre el enlace roto antes de proponer teatro de renovación.

### Autoridades, registro y emisión

Las autoridades de certificación operan procesos de emisión que verifican que la persona solicitante controla el nombre o la identidad antes de firmar. Los certificados con validación de dominio prueban el control de un dominio mediante desafíos, los tipos con validación de organización añaden comprobaciones de identidad legal, y las autoridades internas vinculan identidades de personas empleadas o dispositivos dentro de una empresa. La disciplina de registro decide la seguridad real. Las comprobaciones débiles de control de dominio, los atajos de mesa de ayuda o los buzones de validación robados permiten a atacantes obtener certificados genuinos para nombres de víctimas. La PKI interna añade políticas de inscripción para estaciones de trabajo, tarjetas inteligentes y servidores, con flujos de aprobación acordes con el privilegio. Las autoridades publican también los metadatos que quienes verifican necesitan: cadenas, identificadores de política y endpoints de revocación. La operación raíz está muy custodiada porque el compromiso de una raíz confiable envenena cada cadena bajo ella. Las respuestas de examen deben preguntar quién validó el nombre, qué autoridad firmó y si las claves privadas las generó y guardó la parte correcta. Un certificado solo es tan confiable como las comprobaciones de emisión tras su firma.

### Validación, vencimiento, revocación y renovación

La validación recorre la cadena en el momento de la conexión. El cliente comprueba firmas hasta una raíz confiable, confirma que el nombre coincide con el servicio previsto, verifica que las fechas cubren hoy, comprueba los usos permitidos y consulta el estado de revocación donde se apoye. El vencimiento es una parada dura en clientes bien comportados y protege frente a claves olvidadas que viven para siempre. La renovación sustituye claves y certificados según calendario, con automatización para certificados públicos de vida breve y rotación planificada para los internos. La revocación maneja el compromiso y el cambio organizativo antes del vencimiento: las autoridades publican listas de revocación o respuestas de estado para que quienes verifican rechacen claves sustituidas. Los ajustes de validación con fallo suave socavan la revocación cuando quienes responden no pueden alcanzar los servicios de estado, una tensión operativa conocida que se maneja con una política cuidadosa de endpoints. La disciplina de inventario liga certificados con responsables, sistemas y alertas de vencimiento. El fallo del portal del proveedor fue un fallo de propiedad antes que un fallo de criptografía. Las respuestas de examen deben incluir comprobaciones de validación, vías de revocación y calendarios de renovación con responsable, no solo periodos de validez más largos.

### Claves privadas y operaciones de PKI

La contrapartida de clave privada es la joya de la corona. Las claves de servidor viven en almacenamiento protegido con acceso de privilegio mínimo, las claves de firma de código residen en módulos de hardware bajo control dual y las claves de tarjetas inteligentes de usuario nunca abandonan sus dispositivos. Las reglas de copia y custodia equilibran recuperación frente a robo, con ceremonias documentadas para operaciones raíz. La respuesta al compromiso revoca los certificados afectados, rota las claves, revisa los registros de emisión en busca de certificados fraudulentos y notifica a las partes dependientes por canales de la autoridad. La monitorización vigila horizontes de vencimiento en inventarios públicos e internos, incluidos subdominios olvidados e integraciones con socios. Los registros de transparencia de certificados para certificados web públicos añaden detección de nombres mal emitidos. Las operaciones de PKI también necesitan pensamiento de desastre, ya que una caída de la autoridad puede bloquear la inscripción mientras los certificados existentes siguen funcionando hasta su vencimiento. Los enunciados de examen sobre claves de firma robadas ponen a prueba la rapidez de revocación y el alcance de la auditoría de emisión. La respuesta defendible contiene la clave, revoca con prontitud, caza la emisión indebida y corrige la debilidad de custodia o validación que permitió el mal uso.

## Cómo funciona en la práctica

El portal del proveedor recibe una entrada de inventario de certificados con responsable y prueba de validación. El extracto siguiente muestra los pasos de inspección usando una herramienta estándar.

```text
Patrón de inspección de certificados, portal del proveedor
Consulte el certificado que presenta el portal:
openssl x509 -in portal_cert.pem -noout -subject -issuer -dates -fingerprint -sha256
Comprobaciones registradas en el ticket:
  El nombre del sujeto coincide exactamente con el nombre de host del portal
  La cadena del emisor llega a una raíz de confianza mediante el certificado intermedio presentado
  Las fechas de validez incluyen la fecha actual; se registraron el responsable de renovación y la fecha de alerta
  El endpoint de revocación es accesible desde las redes de usuarios; prueba de validación aprobada
Custodia de clave privada: archivo de clave restringido a la cuenta de servicio del portal; copia de seguridad cifrada
Entrada de inventario creada con responsable, sistema, mes de vencimiento y procedimiento de renovación
```

La inspección convierte una advertencia en cuatro enlaces comprobables: nombre, cadena, fechas y revocación. La propiedad y el calendario de renovación evitan el próximo vencimiento silencioso, mientras la custodia de claves protege la contrapartida que el certificado avala. Observe que la prueba se registró en lugar de suponerse solo por el comportamiento del navegador. Para el examen, recorra la validación en orden desde el nombre hoja a través de cadena, fechas, usos y revocación, y después pregunte quién es responsable de la renovación y dónde viven las claves privadas. La confianza de PKI es un inventario mantenido y una disciplina de emisión con firmas adjuntas, no un icono de candado.

### Comparación

| Comprobación de validación | Síntoma de fallo | Corrección operativa |
| --- | --- | --- |
| Coincidencia de nombre | Certificado emitido para un host distinto | Reemita para el nombre correcto del portal y pruebe desde usuarios |
| Confianza en la cadena | Emisor desconocido o intermedio ausente | Presente la cadena completa hasta una raíz confiable |
| Fechas de validez | Advertencia de vencido o aún no válido | Calendario de renovación con responsable y alertas de vencimiento |
| Usos permitidos | Un certificado de firma ofrecido para autenticación de servidor | Emita certificados limitados a sus usos previstos |
| Estado de revocación | Una clave comprometida aún valida | Revocación pronta por canales de la autoridad y monitorización |

Valide nombre, cadena, fechas, usos y revocación en ese orden ante toda advertencia. La propiedad de la renovación y la custodia de claves mantienen verdadero el vínculo en el tiempo.

:::predict Un certificado renovado es válido por un año más. Los clientes siguen rechazando el servicio porque el nuevo nombre de host público no figura en el certificado. ¿Qué parte del despliegue debe corregirse?
Obtenga e implemente el certificado aprobado que cubra el nombre de host que realmente usan los clientes. Después del cambio, verifique la identidad y la cadena que presenta un cliente. Ampliar el período de validez no corrige una discrepancia de nombre.
:::

```oca-lab
{
  "id": "sscp-5.4-review",
  "type": "branch",
  "title": "Verifique el despliegue del certificado",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Las pruebas internas funcionan, pero los usuarios externos ven el certificado anterior. ¿Qué entrada del inventario importa primero?",
      "choices": [
        {
          "label": "Identifique dónde terminan las sesiones TLS externas e inspeccione el certificado que se presenta allí.",
          "verdict": "best",
          "outcome": "La ruta externa se prueba directamente.",
          "explain": "El endpoint público podría terminar las sesiones antes de que lleguen al servidor de aplicaciones.",
          "next": "second"
        },
        {
          "label": "Renueve otra vez el certificado interno de la aplicación.",
          "verdict": "avoid",
          "outcome": "El certificado externo podría seguir sin cambios.",
          "explain": "El éxito interno no identifica el punto público de terminación."
        }
      ]
    },
    "second": {
      "prompt": "Dos receptores públicos presentan versiones diferentes del certificado. ¿Qué debe verificar el responsable del cambio?",
      "choices": [
        {
          "label": "Cierre el caso cuando una solicitud muestre el certificado renovado.",
          "verdict": "avoid",
          "outcome": "Algunos clientes todavía podrían ver la versión anterior.",
          "explain": "El segundo receptor queda fuera de la muestra de verificación."
        },
        {
          "label": "Compruebe la vinculación aprobada en ambos receptores y vuelva a probar cada ruta del cliente.",
          "verdict": "best",
          "outcome": "El despliegue cubre ambos puntos de entrada.",
          "explain": "Una sola solicitud correcta podría llegar únicamente al receptor actualizado."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Hacer clic superando advertencias de vencido o nombre erróneo porque el pedido parece urgente.
- Presentar un certificado hoja sin la cadena intermedia que los usuarios necesitan.
- Permitir que los certificados venzan sin responsable porque el inventario pierde subdominios y portales.
- Guardar claves privadas legibles por cuentas de servicio amplias o junto a raíces web públicas.
- Retrasar la revocación tras el compromiso de una clave mientras certificados fraudulentos permanecen válidos.
:::

:::exam-lens Enfoque del examen
- Explique los certificados como vínculos firmados entre nombres, claves públicas y usos permitidos.
- Valide cadenas hasta raíces confiables con comprobaciones de nombre, fecha, uso y revocación.
- Gobierne la verificación de emisión por tipo de certificado y nivel de privilegio.
- Proteja las claves privadas con procedimientos de custodia, rotación y revocación ante compromiso.
- Inventaríe certificados con responsables, alertas de vencimiento y automatización de renovación.
:::

## Resumen

- La infraestructura de clave pública vincula identidades con claves públicas mediante certificados emitidos por autoridades.
- Las cadenas de confianza validan desde el certificado hoja a través de intermedios hasta una raíz confiable.
- La revocación, el vencimiento y la renovación mantienen exactos los certificados en organizaciones cambiantes.
- La protección de la clave privada y las operaciones de la autoridad deciden si todo el sistema merece confianza.
- Los fallos de PKI suelen implicar errores de validación, claves comprometidas o inventarios no gestionados.
