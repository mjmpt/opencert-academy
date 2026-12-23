---
id: cc-l-1.3
exam: isc2-cc
exam_version: exam outline effective 2026-09-01
objective_ids:
- cc-1.3
lang: es
title: 'Gobierno: políticas, estándares, procedimientos, guías, regulaciones y marcos'
summary: Cómo encajan entre sí los documentos de gobierno (políticas, estándares, procedimientos, guías), dónde entran las leyes, regulaciones y contratos, y cómo los marcos como el Marco de Ciberseguridad de NIST dan una estructura a todo el programa.
sources:
- url: https://www.nist.gov/cyberframework
  title: Cybersecurity Framework (NIST)
  checked: 2026-12-23
  expect:
  - cybersecurity framework
- url: https://csrc.nist.gov/glossary/term/security_control
  title: Security control (NIST CSRC glossary)
  checked: 2026-12-23
  expect:
  - security control
---

:::brief Una auditoría señala la falta de vínculo entre política y pasos diarios
Una startup de logística crece de 20 a 200 empleados en un año. Las reglas de seguridad existen solo en la cabeza del CTO y en algunos mensajes de chat. Un equipo usa contraseñas de 8 caracteres y otro de 16. Un cliente nuevo, una cadena grande de tiendas, envía un cuestionario de seguridad que pide "su política de seguridad de la información, su estándar de contraseñas y su procedimiento de respuesta a incidentes". El CTO le pide al nuevo analista de seguridad que prepare documentos de gobierno adecuados, rápido, sin escribir un clasificador de 200 páginas que nadie leerá.
:::

## Separar políticas, estándares, procedimientos, guías y normativas

### Qué significa gobierno

El **gobierno** es la forma en que una organización dirige y controla sus actividades: quién decide, qué reglas se aplican y cómo saben los líderes que las reglas se cumplen. El gobierno de la seguridad fija la dirección para proteger la información, asigna responsabilidades y verifica los resultados. Empieza por la dirección: sin el respaldo de la gerencia, las reglas de seguridad son solo sugerencias.

### La jerarquía de documentos

Los documentos de gobierno forman una jerarquía, desde los más amplios y estables hasta los más específicos y cambiantes.

- **Políticas**: declaraciones de alto nivel sobre **intención y dirección**, aprobadas por la alta gerencia. Dicen **qué** debe lograrse y **por qué**, no cómo. Ejemplo: "Todo acceso a los sistemas de la empresa debe autenticarse y limitarse a la necesidad del negocio." Las políticas son **obligatorias** y cambian poco.
- **Estándares**: requisitos específicos y **obligatorios** que respaldan una política. Definen reglas medibles. Ejemplo: "Las contraseñas deben tener al menos 14 caracteres; la MFA es obligatoria para todo acceso remoto." Un estándar también puede consistir en adoptar un estándar externo, como un estándar de cifrado del sector.
- **Procedimientos**: **instrucciones obligatorias paso a paso** para realizar una tarea de acuerdo con las políticas y los estándares. Ejemplo: "Cómo dar de alta la cuenta de un nuevo empleado: paso 1, recibir el ticket de RR. HH.; paso 2, crear la cuenta en el directorio" Los procedimientos cambian cuando cambian las herramientas.
- **Guías**: consejos **recomendados, no obligatorios**, que ayudan a aplicar las políticas cuando ninguna regla estricta encaja. Ejemplo: "Consejos para crear frases de contraseña fáciles de recordar."
- **Líneas base** (a menudo agrupadas con los estándares): una configuración mínima que los sistemas deben cumplir, como una imagen de servidor reforzada.

Una forma sencilla de recordarlo: la política dice qué y por qué, el estándar dice exactamente qué, el procedimiento dice cómo, la guía dice "considera esto".

### Leyes, regulaciones y contratos

El gobierno también debe reflejar los requisitos externos:

- **Leyes** aprobadas por los gobiernos, como las leyes de protección de datos y de notificación de brechas.
- **Regulaciones** emitidas por agencias gubernamentales para aplicar las leyes, a menudo con multas por incumplimiento. Ejemplos son las normas sobre datos de salud y las normas del sector financiero.
- **Contratos y estándares del sector**, como el estándar de seguridad de datos de la industria de tarjetas de pago, que los comercios deben cumplir por acuerdo con las marcas de tarjetas.

Las leyes y regulaciones son obligatorias. Las políticas de la organización deben ser coherentes con ellas.

### Marcos

Un **marco** ofrece un conjunto estructurado de prácticas y resultados para construir un programa de seguridad. Ejemplos:

- El **Marco de Ciberseguridad (CSF) de NIST** organiza los resultados de ciberseguridad en funciones: **Gobernar, Identificar, Proteger, Detectar, Responder y Recuperar**. La versión 2.0 agregó Gobernar para subrayar el liderazgo, las políticas y el riesgo de la cadena de suministro. Es voluntario y muy utilizado.
- La **ISO/IEC 27001** especifica los requisitos para un sistema de gestión de seguridad de la información, y las organizaciones pueden certificarse con ella.
- Los catálogos de **controles de seguridad**, como el NIST SP 800-53, enumeran salvaguardas específicas para elegir.

Los marcos ahorran trabajo: en lugar de inventar un programa, la organización se compara con una estructura conocida y encuentra sus brechas.

### Roles en el gobierno

- **La junta y la alta gerencia** aprueban las políticas, fijan el apetito de riesgo y rinden cuentas.
- **El liderazgo de seguridad** (como un CISO) escribe y mantiene el programa.
- **Los dueños de datos y de sistemas** deciden quién obtiene acceso a sus activos.
- **Todo el personal** sigue las políticas y las acepta formalmente, a menudo una vez al año.

### Gobierno de la IA

Muchas organizaciones ya agregan una política de **uso aceptable de la IA**: qué herramientas de IA están aprobadas, qué datos no pueden introducirse en ellas, quién revisa los resultados de IA usados en decisiones. Sigue la misma jerarquía, con una política, estándares para las herramientas aprobadas y procedimientos para solicitar una nueva.

### Debida diligencia y debido cuidado

Dos términos aparecen a menudo junto al gobierno. La **debida diligencia** es el trabajo de entender los riesgos y las obligaciones: investigar, evaluar y planificar antes de actuar, como revisar la seguridad de un proveedor antes de firmar. El **debido cuidado** es hacer lo que haría una organización razonable para proteger sus activos una vez conocidos los riesgos: aplicar los controles, mantenerlos en funcionamiento y actuar sobre los hallazgos. Los tribunales y los reguladores buscan ambos. Una organización que escribió una buena política pero nunca la aplicó mostró diligencia sin cuidado.

### Excepciones

A veces un equipo no puede cumplir un estándar, por ejemplo una máquina antigua que no admite una nueva regla de contraseñas. Un proceso formal de **excepción** registra el motivo, el riesgo, cualquier control compensatorio, quién lo aprueba y una fecha de vencimiento. Las excepciones sin fecha de fin tienden a convertirse en brechas permanentes.

## Alinear los documentos internos con marcos externos

El analista redacta un conjunto ligero de documentos:

```text
Política de seguridad de la información (4 páginas, firmada por el CEO)
  - Propósito, alcance, roles, enfoque de riesgo, consecuencias de las infracciones
Estándares
  - Estándar de contraseñas y MFA: 14 o más caracteres, MFA en todo acceso remoto y administrativo
  - Estándar de cifrado: TLS 1.2 o superior en tránsito, cifrado de disco completo en laptops
  - Estándar de uso aceptable de la IA: lista de herramientas aprobadas; sin datos de clientes en herramientas públicas
Procedimientos
  - Alta y baja de cuentas de empleados
  - Procedimiento de respuesta a incidentes
  - Procedimiento de gestión de parches
Guías
  - Cómo elegir una frase de contraseña; cómo detectar el phishing
Mapeo con el marco
  - Perfil del CSF 2.0 de NIST: situación actual frente a objetivo en cada función
```

### Responder el cuestionario

El cuestionario de la cadena ahora recibe respuestas reales: la política (aprobada por el CEO), el estándar de contraseñas (con reglas medibles) y el procedimiento de incidentes. El analista también adjunta el perfil del CSF, que muestra qué áreas están maduras y cuáles se están mejorando. La cadena acepta con dos acciones de seguimiento.

### Mantenerlo vigente

Cada documento tiene un responsable y una fecha de revisión. Las políticas se revisan cada año; los procedimientos, cada vez que cambian las herramientas. El personal nuevo acepta la política durante la incorporación, y esa aceptación queda registrada.

### Vincular una solicitud externa con sus evidencias

El cuestionario sirve como prueba de revisión para la nueva jerarquía. Para cada solicitud, el analista debe señalar la política aprobada que establece la dirección, el estándar que define un requisito medible y el procedimiento que explica al personal cómo cumplirlo. El minorista solicita documentos sobre contraseñas e incidentes, así que el analista puede identificar el estándar de contraseñas y el procedimiento de respuesta a incidentes sin enviar una colección de archivos internos que no viene al caso. Una tabla breve registra la solicitud, el documento, su responsable, las fechas de aprobación y revisión, y las excepciones pendientes.

La correspondencia con un marco es una ayuda distinta. El perfil del CSF muestra resultados actuales y previstos para detectar brechas y priorizar; no certifica la startup ni sustituye sus reglas internas. El analista puede señalar la política de acceso aprobada y mostrar que el alta de cuentas la sigue y que las revisiones tienen responsable. Si un procedimiento menciona una herramienta que ya se sustituyó, su responsable actualiza el procedimiento y la capacitación relacionada. Así, el conjunto sigue siendo breve y cada afirmación externa se vincula con algo aprobado y demostrable.

:::predict Un documento exige contraseñas de producción de al menos 14 caracteres y rotación de claves API cada 90 días. ¿Qué tipo de documento es?
Es un estándar porque establece requisitos técnicos obligatorios y medibles que respaldan una política superior.
:::

:::warning No incluir pasos de herramientas concretas en políticas de alto nivel
- **Poner detalles paso a paso en una política.** Las políticas deben ser breves y estables.
- **Tratar las guías como obligatorias**, o los estándares como opcionales.
- **Escribir políticas que la dirección no ha aprobado.** No tienen autoridad.
- **Ignorar las leyes y los contratos** al redactar las reglas internas.
- **Pensar que un marco es una ley.** La mayoría de los marcos son voluntarios, salvo que una regulación o un contrato los exijan.
:::

:::exam-lens Distinguir documentos obligatorios de orientación consultiva
- Distinguir políticas, estándares, procedimientos y guías por su propósito y por si son obligatorios.
- Reconocer las leyes, regulaciones y contratos como requisitos externos.
- Describir el propósito de marcos como el CSF de NIST y la ISO/IEC 27001.
- Identificar quién aprueba y quién sigue los documentos de gobierno.

Puntos clave:

- El gobierno dirige y controla la seguridad mediante el liderazgo y los documentos.
- Las políticas expresan la intención; los estándares fijan reglas específicas y obligatorias; los procedimientos dan pasos; las guías aconsejan.
- Las leyes y regulaciones son requisitos externos obligatorios.
- Los marcos como el CSF de NIST dan una estructura: Gobernar, Identificar, Proteger, Detectar, Responder, Recuperar.
- Los documentos necesitan responsables, aprobación y revisión periódica.
:::
