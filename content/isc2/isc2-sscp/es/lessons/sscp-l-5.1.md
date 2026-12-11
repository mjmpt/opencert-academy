---
id: sscp-l-5.1
exam: isc2-sscp
lang: es
title: "Por qué se exige criptografía y qué debe lograr"
summary: "['La criptografía protege la confidencialidad, la integridad, la autenticidad y el no repudio de datos y sesiones.', 'Los deberes legales, contractuales y de riesgo suelen imponer el cifrado para información sensible.', 'Las elecciones de algoritmo y clave deben resistir los costos actuales de ataque y retirar primitivas débiles.', 'Los fallos criptográficos suelen venir de la gestión de claves y la implementación, no de matemáticas rotas.', 'Los requisitos declaran propósito, clases de datos, vidas útiles y algoritmos aprobados antes de elegir herramientas.']"
---

## Escenario

Un proveedor de una aplicación de salud cifra su base de datos pero envía tokens de sesión por conexiones en claro desde clínicas socias más viejas, guarda las claves de copia junto a las copias y permite que las personas desarrolladoras elijan cifradores caseros para cada función. Una revisión de seguridad de un cliente pregunta por qué existen requisitos criptográficos más allá de comprar una biblioteca y qué fallos importan más. Esta lección explica los servicios de seguridad que la criptografía presta, los deberes que la imponen y las preguntas de requisitos que deben responderse antes de la implementación.

## Lo que necesita saber

### Servicios de seguridad que presta la criptografía

La criptografía transforma datos y mensajes para que servicios de seguridad definidos se mantengan frente a adversarios definidos. La confidencialidad oculta el contenido a lectores no autorizados mediante cifrado. La integridad detecta alteraciones mediante hashes y códigos de autenticación de mensajes, y el cifrado autenticado combina ambos en diseños modernos. La autenticidad prueba origen o identidad mediante firmas y canales autenticados. El no repudio dificulta la negación al vincular una acción con quien posee una clave privada, lo cual apoya disputas sobre aprobaciones y transacciones. La disponibilidad rara vez es un servicio criptográfico directo, y cifrar sin copia puede dañar la disponibilidad cuando se pierden las claves. Cada servicio necesita la primitiva coincidente: cifrado para el secreto, hashing para huellas de datos, firmas para prueba de origen e intercambio de claves para establecer secretos compartidos en redes abiertas. Los enunciados de examen anuncian el servicio necesario con verbos claros: mantener secreto, probar que no cambió, probar quién lo envió o probar un acuerdo. Haga corresponder el verbo con la primitiva antes de hablar de algoritmos. Elegir cifrado para probar origen, o hashing para ocultar contenido, falla esa primera prueba.

### Deberes y motivos de riesgo para exigirla

Los requisitos proceden juntos de la ley, el contrato, la regulación y el análisis de riesgo. Los deberes sobre datos personales esperan cifrado y seudonimización como salvaguardas apropiadas, las reglas de pago imponen transmisión y almacenamiento protegidos, y los contratos con clientes suelen especificar algoritmos, longitudes de clave y evidencia de auditoría. El análisis de riesgo añade casos donde la ley guarda silencio: secretos comerciales en redes compartidas, tráfico de autenticación que cruza enlaces no confiables, copias que salen del edificio y firmware cuya autenticidad decide la confianza en el dispositivo. La criptografía permite también controles más allá del secreto, como actualizaciones firmadas que derrotan la manipulación de la cadena de suministro y registros sellados que apoyan investigaciones. Los requisitos deben ser bastante precisos para probarse. Las declaraciones vagas como use cifrado fallan las auditorías, mientras las declaraciones comprobables nombran clases de datos, entornos, algoritmos aprobados, tamaños mínimos de clave, prácticas de certificados y deberes de custodia de claves. Las respuestas de examen deben rastrear cada requisito criptográfico hasta un deber o una ruta de riesgo, y después exigir evidencia como exportaciones de configuración y registros de gestión de claves. La criptografía sin trazabilidad consume esfuerzo mientras las rutas impuestas permanecen expuestas.

### Fortaleza, agilidad y retirada

La fortaleza criptográfica es un objetivo móvil. Los atacantes ganan cómputo, las personas investigadoras publican roturas y los organismos de estándares retiran algoritmos y longitudes de clave que ya no resisten a adversarios plausibles. Los documentos de requisitos especifican por ello algoritmos aprobados de estándares vigentes, fortalezas mínimas de seguridad y una vía de migración cuando cambia la orientación. La agilidad de algoritmos significa que los sistemas pueden intercambiar primitivas sin rediseño, propiedad que los protocolos modernos construyen mediante negociación de suites de cifrado. La agilidad debe estar cercada por la política, ya que los ataques de degradación en la negociación fuerzan a los pares de vuelta a opciones débiles cuando los servidores las aceptan. Los diseños obsoletos como cifradores caseros, hashes rápidos sin sal para contraseñas y transportes anticuados fallan las revisiones aunque nadie haya explotado aún esta instancia. La evidencia incluye configuración que muestra solo suites aprobadas, vidas de certificados bastante breves para limitar la exposición y un inventario de dónde se ejecuta cada algoritmo. Los enunciados de examen plantan primitivas retiradas como atajos familiares. Elija algoritmos de estándares vigentes, imponga mínimos, planifique la migración y trate la agilidad sin suelos como una invitación a la degradación.

### Dónde suele fallar la criptografía

Los fallos reales rara vez rompen matemáticas sólidas. Explotan la gestión de claves, la generación aleatoria, los errores de implementación y el mal uso de protocolos. Las claves guardadas junto a los datos cifrados no protegen nada. Los generadores aleatorios débiles crean secretos previsibles. Los protocolos a medida omiten la autenticación e invitan ataques de intermediario. Las contraseñas con hash mediante funciones rápidas sin sal caen rápido tras el robo de una base de datos. Los certificados aceptados sin verificación convierten TLS en decoración. Los requisitos cubren por ello el ciclo de vida completo: genere claves con aleatoriedad aprobada, guárdelas en custodia protegida separada de los datos, rótelas y retírelas según calendario, revoque el material comprometido y destruya las claves cuando termine la retención. La copia y recuperación de claves necesitan control dual para que la disponibilidad sobreviva a la pérdida de personal sin omnipotencia de una sola persona. Las auditorías ponen a prueba estos comportamientos mediante registros de custodia y evidencia de configuración. Las respuestas de examen que nombran matemáticas débiles e ignoran custodia, aleatoriedad y verificación suelen perder el fallo plantado. Algoritmos sólidos en custodia indisciplinada son una puerta cerrada con la llave pegada al lado.

## Cómo funciona en la práctica

El proveedor escribe requisitos criptográficos comprobables para la aplicación de salud. El extracto siguiente mapea cada servicio a mecanismos aprobados y deberes de custodia.

```text
Cryptography requirements extract, health app
Data at rest, patient records:
  Service: confidentiality plus integrity
  Mechanism: approved authenticated encryption, keys in managed key store
  Custody: keys separate from backups, dual control for key export
Data in transit, clinic connections:
  Service: confidentiality, integrity and server authenticity
  Mechanism: TLS 1.2 or newer with approved cipher suites only, certificates verified
  Requirement: plain connections refused, downgrade suites disabled
Passwords and tokens:
  Passwords hashed with slow salted password function, breached lists screened
  Session tokens random with at least 128 bits, expire and rotate on sign in risk
Updates:
  Service: authenticity of code origin
  Mechanism: vendor signatures verified on device before install
```

Los requisitos nombran ahora primero el servicio y segundo el mecanismo, que es el orden que ponen a prueba las auditorías. La separación de custodia y los deberes de verificación aparecen junto a los algoritmos porque ahí ocurren los fallos. Las suites de degradación están explícitamente desactivadas, lo cual muestra la agilidad cercada por suelos. El manejo de contraseñas usa una función lenta dedicada en lugar de cifrado genérico o hashing rápido. Para el examen, traduzca todo enunciado criptográfico a qué servicio se necesita, qué deber lo impone, qué mecanismo aprobado lo presta y cómo se generan, guardan, rotan y revocan las claves. Las matemáticas elegantes con custodia descuidada fallan.

### Comparación

| Servicio necesario | Familia de primitivas | Requisito típico |
| --- | --- | --- |
| Ocultar contenido | Cifrado, simétrico para datos masivos | Cifrado autenticado aprobado para registros en reposo |
| Detectar alteración | Hashes y códigos de autenticación de mensajes | Comprobaciones de integridad en archivos, copias y mensajes |
| Probar origen | Firmas digitales y TLS verificado | Actualizaciones firmadas y canales autenticados de servidor |
| Acordar un secreto a distancia | Protocolos de intercambio de claves | El handshake de TLS deriva claves de sesión frescas |
| Negar después el repudio | Firmas con claves privadas controladas | Aprobaciones vinculadas a claves protegidas de firma |

Nombre el servicio desde el verbo del enunciado y después haga corresponder la primitiva. La custodia, la aleatoriedad y la verificación deciden si las matemáticas sólidas sobreviven al contacto con las operaciones.

## Errores comunes

- Usar cifrado para probar origen o hashing para ocultar contenido, con servicio y primitiva inadecuados entre sí.
- Aceptar cifradores caseros o algoritmos retirados porque aún no se conoce explotación alguna.
- Guardar claves junto a los datos o copias que protegen.
- Dejar activadas las suites de degradación para que la agilidad se vuelva una vía forzada de debilitamiento.
- Escribir requisitos vagos de cifrado que las auditorías no pueden probar contra configuraciones.

## Enfoque del examen

- Haga corresponder los verbos de confidencialidad, integridad, autenticidad y no repudio con las primitivas.
- Rastre los deberes criptográficos hasta la ley, el contrato, la regulación y rutas concretas de riesgo.
- Especifique algoritmos aprobados, fortalezas mínimas y vías de migración y retirada.
- Exija generación disciplinada de claves, custodia, rotación, revocación y destrucción.
- Cerque la negociación de algoritmos con suites mínimas para bloquear ataques de degradación.

## Resumen

- La criptografía protege la confidencialidad, la integridad, la autenticidad y el no repudio de datos y sesiones.
- Los deberes legales, contractuales y de riesgo suelen imponer el cifrado para información sensible.
- Las elecciones de algoritmo y clave deben resistir los costos actuales de ataque y retirar primitivas débiles.
- Los fallos criptográficos suelen venir de la gestión de claves y la implementación, no de matemáticas rotas.
- Los requisitos declaran propósito, clases de datos, vidas útiles y algoritmos aprobados antes de elegir herramientas.
