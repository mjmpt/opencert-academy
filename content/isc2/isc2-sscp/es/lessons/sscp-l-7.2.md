---
id: sscp-l-7.2
exam: isc2-sscp
exam_version: exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)
objective_ids:
- sscp-7.2
lang: es
title: 'Seguridad de dispositivos endpoint: reforzado, detección y control'
summary: La seguridad de endpoints combina reforzado, parcheo, anti-malware, firewall de host y cifrado. Las herramientas de detección y respuesta
  observan el comportamiento de procesos y apoyan el aislamiento. El control de aplicaciones y el privilegio mínimo reducen lo que los endpoints
  pueden ejecutar. Las líneas base de configuración y las comprobaciones de cumplimiento atrapan la deriva en flotas. Los endpoints perdidos o
  robados necesitan vías de bloqueo remoto, borrado y revocación de credenciales.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/83/r1/final
  title: NIST SP 800-83 Rev. 1, Guide to Malware Incident Prevention and Handling (NIST)
  checked: 2026-12-10
  expect:
  - Guide to Malware Incident Prevention and Handling for Desktops and Laptops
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
Un portátil de una persona de ingeniería de campo pierde el parcheo durante cuatro meses, ejecuta una cuenta local de administración por comodidad y guarda exportaciones de clientes sin cifrado. Cuando roban el portátil de un vehículo, la empresa no puede decir si los datos estaban cifrados, qué cuentas deben rotar o si el borrado remoto alcanzará un dispositivo apagado. Esta lección construye la seguridad de endpoints como un ciclo de vida gestionado: reforzado de línea base al entregar, protección y detección continuas durante el uso, comprobaciones de cumplimiento en todo momento y procedimientos decisivos de pérdida.
:::

## Lo que necesita saber

### Reforzado de línea base al entregar

Los endpoints deben llegar reforzados en lugar de repararse después. Las imágenes estándar desactivan servicios sin uso, imponen el cifrado de disco con claves gestionadas de recuperación, configuran firewalls de host, exigen el bloqueo de pantalla, retiran derechos permanentes de administrador local donde sea factible, y aplican parches vigentes antes de que el primer dato toque el dispositivo. Los certificados únicos de dispositivo apoyan la admisión a la red, y el registro en inventario vincula el número de serie con la persona custodia. La capacitación del usuario al entregar cubre informar la pérdida de inmediato, porque los poderes de MDM y EDR dependen de una notificación rápida. Las comprobaciones de cumplimiento de la línea base verifican los ajustes continuamente en lugar de confiar en el día de construcción. Los enunciados de examen sobre portátiles que acumulan años de cambios por comodidad apuntan a la disciplina de imagen. Entregue bien, registre la propiedad, y permita que las alertas de deriva de políticas atrapen desviaciones posteriores. Un dispositivo confiable es un dispositivo mantenido, no uno comprado.

### Controles protectores y detectivos de endpoint

Los controles por capas de endpoint protegen momentos distintos. El parcheo retira defectos conocidos. El anti-malware y las plataformas de detección de endpoints vigilan el comportamiento de procesos, las escrituras de archivos y las conexiones de red, y alertan y aíslan hosts sospechosos. El control de aplicaciones restringe qué programas pueden ejecutarse y amortigua cargadores y el mal uso de herramientas confiables. Los firewalls de host limitan rutas entrantes y entre pares entre portátiles. Los controles de navegador y scripts reducen las vías de ejecución de adjuntos. El cifrado protege los datos en reposo si se pierden dispositivos. La gestión central hace consistente la política de la flota e informa brechas de cobertura como sensores desactivados. Los atacantes apuntan primero a los agentes, de modo que la protección antimanipulación y las alertas de salud importan. Las respuestas de examen superponen prevención, detección y respuesta en el endpoint en lugar de confiar solo en controles de pasarela. Las métricas de cobertura deben mostrar por separado dispositivos inscritos, sanos y conformes, porque cada brecha cuenta una historia distinta.

### Privilegio mínimo y comportamiento del usuario en endpoints

Las personas usuarias necesitan derechos suficientes para trabajar y tan pocos como limiten el daño. Las cuentas estándar con elevación temporal mediante aprobación sustituyen a la administración local permanente. Las políticas de ejecución de scripts, los ajustes de macros y las reglas de medios extraíbles dan forma al riesgo diario sin fricción constante. El almacenamiento personal en la nube y las vías no gestionadas de uso compartido necesitan alternativas sancionadas, o los datos de clientes migran a lugares que la monitorización no puede ver. La usabilidad aún importa: los controles que rompen el trabajo de campo enseñan hábitos de derivación. Los pilotos con usuarios reales, vías claras de elevación y soporte rápido de mesa de ayuda mantienen viva la política. La capacitación debe enseñar pasos concretos de notificación para pérdida, clics de phishing y mensajes emergentes raros, ensayando los minutos que deciden la contención. Los enunciados de examen que mencionan contraseñas compartidas de administrador local o ingenieros que guardan exportaciones localmente apuntan al diseño de privilegios y rutas de datos. Corrija el método de trabajo, no solo a la persona usuaria.

### Cumplimiento, respuesta a pérdidas y retirada

Los programas de cumplimiento comparan flotas contra líneas base según calendarios y tras cambios. Los dispositivos no conformes que enfrentan datos sensibles pasan a segmentos restringidos de red hasta su corrección. La antigüedad de parches, el estado del cifrado, la salud del agente y el estado del firewall alimentan las decisiones de riesgo. La respuesta a pérdidas ensaya el bloqueo remoto y el borrado selectivo, la revocación de credenciales, la terminación de sesiones y los pasos de recuperación física, con el límite honesto de que los dispositivos apagados no pueden recibir comandos hasta reconectarse o registrarse según la política. Los incidentes de dispositivo robado rotan los secretos que el dispositivo guardaba y revisan los sistemas accesibles mediante registros de autenticación. La retirada sanitiza unidades, retira certificados y licencias, y cierra filas de inventario con evidencia. Las respuestas de examen deben secuenciar notificación, contención, deberes de credenciales y clasificación de datos cuando un dispositivo desaparece. Un botón de borrado sin revocación y cierre de inventario es teatro.

## Cómo funciona en la práctica

La empresa audita la flota de campo contra la línea base de endpoints. El extracto siguiente muestra un patrón de comprobación de cumplimiento y los pasos del simulacro de pérdida.

```text
Extracto de comprobación de referencia de endpoint, portátiles de campo
Comprobaciones desde la consola de administración:
  Cifrado de disco activado: 96 por ciento; 3 dispositivos restringidos hasta corregirlos
  Estado de agentes informado: 98 por ciento; esta semana se asignaron responsables a los dispositivos silenciosos
  Antigüedad de parches superior a 30 días en funciones confidenciales: lista enviada a los líderes de equipo
  Se retiraron los permisos permanentes de administrador local; elevación mediante ticket con vencimiento
Pasos del simulacro de pérdida registrados:
  1. El custodio informa de la pérdida al centro de guardia; se abre un ticket con el dispositivo y la clase de datos
  2. Se revocan las sesiones de cuenta, se suspende el certificado VPN y se pone en cola el bloqueo remoto
  3. Se evalúa la exposición de datos del cliente según su clasificación y el estado del cifrado
  4. Solo se entrega un reemplazo después de aprobar las comprobaciones de referencia; el registro antiguo se cierra al devolverlo o al demostrar su borrado
```

El cumplimiento convirtió anécdotas sobre un portátil en hechos de flota con responsables y acciones. Restringir dispositivos no conformes protegió el trabajo sensible sin fingir una imposición perfecta. El simulacro de pérdida expuso la secuencia honesta: la notificación activa la revocación y la evaluación de datos, mientras el borrado sigue siendo una herramienta entre varias y puede esperar conectividad. Para el examen, construya endpoints desde imágenes reforzadas, superponga prevención con detección y respuesta, mantenga a los usuarios con derechos estándar y elevación usable, monitorice el cumplimiento continuamente y ensaye la pérdida mediante revocación y clasificación. La confianza en dispositivos es un estado mantenido con evidencia. Los informes de flota deben separar dispositivos inscritos de conformes y sanos, porque cada estado necesita una acción distinta de responsable. Un dispositivo puede estar inscrito pero sin parches, parcheado pero silencioso, o sano pero con derechos permanentes de administrador. Dividir esos estados en el informe semanal impide que los promedios oculten al subgrupo más arriesgado. Las personas líderes de equipo reciben listas de dispositivos de sus personas, mientras las personas propietarias de la plataforma corrigen las caídas de sensores centralmente. Esa división mantiene la responsabilidad cerca de la persona usuaria sin pedir a supervisoras que depuren agentes. El cierre de cada excepción necesita evidencia de cumplimiento restaurado, no una garantía verbal en una reunión de equipo.

### Comparación

| Control de endpoint | Momento que protege | Evidencia de flota |
| --- | --- | --- |
| Imagen reforzada y cifrado | Entrega y uso diario | Porcentaje de cumplimiento de línea base por grupo de dispositivos |
| Parcheo y control de aplicaciones | Intentos de explotación y ejecución | Informes de antigüedad de parches y ejecuciones bloqueadas |
| Detección y respuesta de endpoints | Comportamiento sospechoso tras la llegada | Salud del agente, acciones de aislamiento y colas de alertas |
| Privilegio mínimo | Mal uso y sesiones robadas | Conteo de administradores permanentes con tendencia a cero |
| Procedimientos de pérdida | Robo o desaparición | Tiempos del simulacro para revocación, bloqueo y cola de borrado |

Los endpoints inspiran confianza mediante líneas base mantenidas, protección por capas, vías usables de privilegio y respuesta ensayada a pérdidas con evidencia de revocación.

:::predict Una consola informa que se implementó correctamente una política en 400 portátiles. Solo 371 dispositivos se conectaron desde la actualización. ¿Cuántos dispositivos han confirmado la nueva configuración?
Como máximo, 371 podrían haber informado de su configuración efectiva desde la implementación. Inspeccione los valores reales y la revisión de la política en esos informes. Considere los otros 29 como no verificados, asigne seguimiento y vuelva a comparar cuando se reconecten. Una tarea de distribución completada no equivale a una aplicación verificada.
:::

```oca-lab
{
  "id": "sscp-7.2-review",
  "type": "branch",
  "title": "Revise el cumplimiento de los endpoints",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Un portátil informa la versión de la política de ayer después de su última conexión. ¿Qué debe verificar el administrador?",
      "choices": [
        {
          "label": "Compare el grupo asignado y la política efectiva con el despliegue aprobado.",
          "verdict": "best",
          "outcome": "La revisión distingue la asignación de la entrega.",
          "explain": "Un dispositivo puede conectarse y recibir un perfil distinto.",
          "next": "second"
        },
        {
          "label": "Marque el portátil como conforme porque se comunicó con la consola.",
          "verdict": "avoid",
          "outcome": "La política antigua sigue vigente.",
          "explain": "El contacto reciente no demuestra que se aplicara la versión correcta."
        }
      ]
    },
    "second": {
      "prompt": "Se corrige la asignación. ¿Qué evidencia respalda el cierre?",
      "choices": [
        {
          "label": "Use únicamente el ticket de asignación.",
          "verdict": "avoid",
          "outcome": "Se desconocen los valores reales.",
          "explain": "El ticket describe la intención, pero no verifica el resultado."
        },
        {
          "label": "Solicite un informe nuevo que muestre la revisión aprobada y la configuración requerida.",
          "verdict": "best",
          "outcome": "El dispositivo confirma la aplicación de la política.",
          "explain": "El resultado procede del endpoint después del cambio."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Entregar portátiles con derechos permanentes de administrador local por comodidad.
- Confiar en el estado de cifrado de registros de compra sin comprobaciones continuas de cumplimiento.
- Permitir que agentes silenciosos de endpoint permanezcan sin investigar en toda la flota.
- Prometer el borrado remoto como toda la respuesta a pérdidas sin pasos de revocación.
- Retirar dispositivos sin sanitización, retirada de certificados y cierre de inventario.
:::

:::exam-lens Enfoque del examen
- Entregue endpoints desde imágenes reforzadas cifradas registradas a personas custodias.
- Superponga parcheo, anti-malware, detección y respuesta, control de aplicaciones y firewall de host.
- Sustituya los derechos permanentes de administrador por vías aprobadas de elevación temporal.
- Monitorice el cumplimiento de la flota en cifrado, antigüedad de parches, salud del agente y deriva.
- Ensaye la respuesta a pérdidas mediante notificación, revocación, bloqueo, borrado y evaluación.
:::

## Resumen

- La seguridad de endpoints combina reforzado, parcheo, anti-malware, firewall de host y cifrado.
- Las herramientas de detección y respuesta observan el comportamiento de procesos y apoyan el aislamiento.
- El control de aplicaciones y el privilegio mínimo reducen lo que los endpoints pueden ejecutar.
- Las líneas base de configuración y las comprobaciones de cumplimiento atrapan la deriva en flotas.
- Los endpoints perdidos o robados necesitan vías de bloqueo remoto, borrado y revocación de credenciales.
