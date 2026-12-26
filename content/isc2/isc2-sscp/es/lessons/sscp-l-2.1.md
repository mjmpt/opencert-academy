---
id: sscp-l-2.1
exam: isc2-sscp
exam_version: exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)
objective_ids:
- sscp-2.1
lang: es
title: Métodos de autenticación y sus fortalezas
summary: La autenticación prueba una afirmación de identidad mediante conocimiento, posesión, inherencia o contexto. La autenticación multifactor
  combina factores independientes para que un solo robo no baste. La política de contraseñas y la limitación de ritmo frenan el adivinaje, mientras
  los gestores de contraseñas apoyan secretos únicos. La biometría y los tokens necesitan un diseño de respaldo que no debilite en silencio todo
  el sistema. Los registros de autenticación y el comportamiento de bloqueo revelan ataques contra cuentas.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/63/b/final
  title: NIST SP 800-63B, Digital Identity Guidelines (NIST)
  checked: 2026-12-10
  expect:
  - Digital Identity Guidelines
- url: https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html
  title: OWASP Authentication Cheat Sheet (OWASP)
  checked: 2026-12-10
  expect:
  - Authentication
- url: https://csrc.nist.gov/glossary/term/authentication
  title: NIST glossary, authentication (NIST)
  checked: 2026-12-10
  expect:
  - authentication
- url: https://www.rfc-editor.org/rfc/rfc6238.txt
  title: RFC 6238, TOTP One Time Password Algorithm (IETF)
  checked: 2026-12-10
  expect:
  - Time-Based One-Time Password Algorithm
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
Atacantes prueban miles de contraseñas comunes contra cuentas de correo del personal durante una noche, y la mesa de ayuda ve a la mañana siguiente un pico de bloqueos. La dirección pregunta si contraseñas más largas por sí solas habrían detenido el intento y si la empresa debería comprar lectores de huellas para cada escritorio. Esta lección explica qué prueba cada factor de autenticación, por qué combinar factores independientes cambia las cuentas y qué controles de apoyo como la limitación de ritmo, la comprobación frente a brechas y el registro deben acompañar a las reglas de contraseñas.
:::

## Lo que necesita saber

### Factores de autenticación

La autenticación verifica una identidad afirmada comprobando la evidencia que la persona solicitante presenta. Algo conocido incluye contraseñas y PIN. Algo poseído incluye tarjetas inteligentes, llaves de hardware, aplicaciones autenticadoras de teléfono y tokens que generan códigos. Algo inherente incluye biometría como huellas dactilares, rostros y patrones de iris, que mide a la persona en lugar de un secreto que porta. Las señales de contexto como ubicación habitual, dispositivo y hora de inicio de sesión pueden elevar o bajar la confianza, aunque el contexto solo rara vez autentica. Un sistema de un solo factor falla cuando esa única cosa es robada, adivinada o compartida. La autenticación multifactor, abreviada habitualmente MFA, combina al menos dos tipos de factor distintos, de modo que un atacante debe comprometer categorías separadas. Una contraseña capturada por phishing más una aprobación push a un teléfono robado sigue fallando la prueba de separación si ambas llegaron por el mismo dispositivo, y por eso los métodos resistentes al phishing que vinculan la prueba al sitio genuino importan para cuentas sensibles. Los enunciados de examen ponen a prueba con cuidado el conteo de factores. Una contraseña más una pregunta de seguridad sigue siendo un factor de conocimiento. Una tarjeta más su PIN es posesión más conocimiento, un par verdadero de dos factores.

### Contraseñas bien hechas

Las contraseñas siguen siendo el factor de conocimiento más común, de modo que sus reglas de apoyo deciden la seguridad real. La longitud resiste el adivinaje mejor que las reglas artificiosas de composición, y las frases de contraseña formadas por varias palabras son más fáciles de teclear y más difíciles de forzar por brute force. Comprobar las contraseñas nuevas frente a listas conocidas de brechas elimina secretos que los atacantes ya poseen. El almacenamiento debe usar un hash lento con sal diseñado para contraseñas, nunca texto plano ni un hash general rápido, para que el robo de una base de datos no entregue contraseñas utilizables a los atacantes. La limitación de ritmo y el bloqueo o retraso tras fallos frenan el adivinaje en línea, mientras las alertas ante ráfagas revelan campañas. La reutilización es el asesino silencioso: una contraseña de un sitio vulnerado probada en correo, banca y cuentas laborales causa la mayoría de las apropiaciones de cuentas. Los gestores de contraseñas resuelven la reutilización al generar un secreto único por sitio, y las organizaciones deben facilitar su adopción. La rotación forzada por calendario fomenta incrementos previsibles como Summer2025 que se convierte en Summer2026, de modo que muchos estándares ahora exigen el cambio ante evidencia de compromiso en lugar de por fecha. Las respuestas de examen deben combinar longitud, comprobación frente a brechas, almacenamiento seguro y limitación de ritmo, y tratar el teatro de composición como debilidades.

### Tokens, biometría y respaldos

Los factores de posesión van desde aplicaciones de teléfono que calculan códigos temporales, descritas en RFC 6238, hasta llaves de hardware que responden a desafíos criptográficos desde el origen genuino. Los códigos temporales de un solo uso vencen en unos treinta segundos y resisten la repetición, pero una persona que hace phishing puede retransmitir un código vivo durante una llamada. Las aprobaciones push añaden comodidad y una petición de coincidencia numérica puede detener ataques de fatiga donde las víctimas aprueban peticiones inesperadas. Las llaves de hardware resisten mejor el phishing porque el navegador y el origen quedan vinculados en la prueba, al costo de la compra de dispositivos y su sustitución. La biometría añade comodidad y no puede olvidarse, pero es probabilística, despareja entre usuarios e imposible de reemitir tras el robo de una plantilla. Una huella tampoco es un secreto en el sentido de contraseña, ya que las trazas quedan por todas partes. El diseño de respaldo decide la fuerza real. Si un lector biométrico perdido ofrece una sola pregunta débil, los atacantes simplemente eligen la vía de respaldo. Toda ruta de recuperación, restablecimiento de mesa de ayuda y cuenta de rotura de cristal necesita una autenticación al menos tan sólida como la ruta principal, con alertas ante su uso.

### Operar la autenticación a diario

La operación diaria decide si los métodos buenos permanecen buenos. La provisión inscribe factores con seguridad, la recuperación prueba la identidad antes de restablecerlos y los procesos de salida retiran las inscripciones junto con la cuenta. La prueba de identidad en mesa de ayuda merece cuidado especial porque las personas de ingeniería social atacan los restablecimientos, no las pantallas de inicio de sesión. Los registros anotan éxitos, fallos, tipos de factor, dispositivos y direcciones de origen, y alimentan alertas para pulverización de contraseñas, viajes imposibles y patrones de fatiga de aprobación. La política de bloqueo equilibra seguridad frente a denegación de servicio: un atacante que puede bloquear cada cuenta fallando inicios de sesión daña la disponibilidad, de modo que los retrasos progresivos y los desafíos basados en riesgo suelen superar a los bloqueos duros para servicios expuestos a Internet. Las cuentas dormidas, las cuentas de servicio compartidas y las cuentas de prueba necesitan inventario y o bien inscripción MFA o bien aislamiento, porque los atacantes cazan la inscripción más débil del entorno. En los enunciados de examen, siga la vía de recuperación y la lista de excepciones. La cuenta más débil que puede alcanzar el activo define la fuerza real de autenticación, diga lo que diga el documento de política.

## Cómo funciona en la práctica

La empresa responde a la noche de pulverización de contraseñas con cambios por capas en autenticación. El extracto siguiente muestra los ajustes y registros que usa la administración de guardia.

```text
Extracto de refuerzo de autenticación, servicio de correo del personal
Protecciones de inicio de sesión ahora activas:
  Comprobación de contraseñas comprometidas al registrarse y cambiar la contraseña
  Retraso progresivo después de 5 fallos; alerta después de 50 fallos por minuto en todo el entorno
  MFA obligatorio para correo, VPN y sistemas financieros; aplicación de autenticación o llave de hardware
  La solicitud de aprobación push exige coincidir un número para reducir la fatiga de aprobación
Registros revisados cada mañana:
2026-12-09 02:14:10  user=a.smith svc=imap src=203.0.113.44 result=fail reason=bad_password
2026-12-09 02:14:31  user=b.jones  svc=imap src=203.0.113.44 result=fail reason=bad_password
2026-12-09 02:21:05  user=a.smith svc=webmail src=198.51.100.9 result=success factor=mfa_push
Regla de restablecimiento del servicio de asistencia: verificar mediante devolución de llamada del gerente y comprobación de identificación oficial para el personal de finanzas
```

La respuesta superpone defensas independientes en lugar de discutir solo sobre la longitud de contraseña. La comprobación frente a brechas elimina secretos conocidos, los retrasos frenan la pulverización, la MFA derrota las contraseñas que aún aciertan y la coincidencia numérica reduce la fatiga de aprobación. La revisión de registros se centra en patrones entre cuentas desde un origen, que es como se diferencia la pulverización de una persona usuaria olvidadiza. Observe la regla de restablecimiento: la prueba de identidad de mesa de ayuda se reforzó para finanzas porque los atacantes prefieren la puerta de recuperación. Para el examen, cuente los tipos de factor antes de aceptar una afirmación de MFA y después inspeccione almacenamiento, limitación de ritmo, recuperación y registro. Una inscripción sólida con una vía débil de restablecimiento es un sistema débil con una etiqueta sólida.

### Comparación

| Método | Tipo de factor | Debilidad principal a gestionar |
| --- | --- | --- |
| Contraseña o frase de contraseña | Conocimiento | Reutilización, phishing y adivinaje sin comprobación frente a brechas ni limitación de ritmo |
| Aplicación de código temporal | Posesión | Retransmisión de código vivo durante llamadas de phishing |
| Llave de seguridad de hardware | Posesión con vínculo al origen | Costo, manejo de pérdidas y comprobaciones de sustitución de dispositivo |
| Aprobación push con coincidencia numérica | Posesión más contexto de usuario | Fatiga de aprobación si las peticiones carecen de números coincidentes |
| Huella dactilar o rostro | Inherencia | No puede reemitirse, varía por usuario, necesita respaldo sólido |

Cuente tipos de factor independientes, no el número de peticiones. Dos preguntas de conocimiento son un factor, y una vía débil de recuperación puede reducir cualquier método a un factor.

:::predict Un portal solicita una contraseña y un segundo PIN memorizado. ¿Cuántas categorías de factores distintas están representadas?
Ambos secretos son factores de conocimiento. Para cumplir un requisito de categorías de factores distintas, verifique que también se exija otra categoría, como la posesión de un autenticador registrado.
:::

```oca-lab
{
  "id": "sscp-2.1-review",
  "type": "branch",
  "title": "Compruebe el proceso de recuperación",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "El inicio de sesión normal requiere un autenticador registrado. El servicio de recuperación solo acepta una respuesta memorizada. ¿Qué proceso necesita revisión?",
      "choices": [
        {
          "label": "Compruebe únicamente si el inicio de sesión normal solicita el autenticador.",
          "verdict": "avoid",
          "outcome": "La recuperación queda fuera de la prueba.",
          "explain": "Una solicitud en el inicio de sesión normal no permite establecer cómo se autorizan los reemplazos."
        },
        {
          "label": "Evalúe cómo el servicio verifica la identidad antes de reemplazar el autenticador.",
          "verdict": "best",
          "outcome": "La revisión abarca la decisión de inscripción.",
          "explain": "La recuperación puede determinar quién recibe el siguiente factor de confianza.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Se inscribió un reemplazo aprobado. ¿Qué evidencia debe cerrar el caso?",
      "choices": [
        {
          "label": "Cierre el caso cuando la página de seguimiento del envío indique que fue entregado.",
          "verdict": "avoid",
          "outcome": "Se desconoce la vinculación con la cuenta.",
          "explain": "La entrega no demuestra la inscripción ni la revocación."
        },
        {
          "label": "Confirme que se revocó el dispositivo anterior y que el reemplazo funciona para el usuario verificado.",
          "verdict": "best",
          "outcome": "Solo el dispositivo previsto sigue siendo utilizable.",
          "explain": "Se deben verificar tanto la eliminación como la inscripción."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Contar una contraseña más una pregunta de seguridad como dos factores.
- Imponer reglas complejas de composición e ignorar la comprobación frente a brechas y la reutilización.
- Guardar contraseñas con un hash rápido o en texto plano tras un incidente de base de datos.
- Comprar biometría mientras la vía de respaldo de restablecimiento acepta una sola pregunta débil.
- Forzar MFA en todas partes excepto en cuentas dormidas, compartidas y de restablecimiento de mesa de ayuda.
:::

:::exam-lens Enfoque del examen
- Clasifique correctamente los métodos como conocimiento, posesión, inherencia o contexto.
- Exija tipos de factor independientes y opciones resistentes al phishing para accesos sensibles.
- Aplique longitud, comprobación frente a brechas, almacenamiento seguro con sal y limitación de ritmo a las contraseñas.
- Asegure inscripción, recuperación y restablecimientos de mesa de ayuda al estándar principal de autenticación.
- Use registros de autenticación para detectar pulverización, aprobaciones por fatiga y viajes imposibles.
:::

## Resumen

- La autenticación prueba una afirmación de identidad mediante conocimiento, posesión, inherencia o contexto.
- La autenticación multifactor combina factores independientes para que un solo robo no baste.
- La política de contraseñas y la limitación de ritmo frenan el adivinaje, mientras los gestores de contraseñas apoyan secretos únicos.
- La biometría y los tokens necesitan un diseño de respaldo que no debilite en silencio todo el sistema.
- Los registros de autenticación y el comportamiento de bloqueo revelan ataques contra cuentas.
