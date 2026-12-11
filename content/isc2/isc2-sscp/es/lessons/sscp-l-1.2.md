---
id: sscp-l-1.2
exam: isc2-sscp
lang: es
title: "Conceptos centrales de seguridad: CIA, amenazas y defensa en profundidad"
summary: "['La confidencialidad, la integridad y la disponibilidad describen qué debe proteger un control.', 'Las amenazas explotan vulnerabilidades, y el riesgo combina probabilidad con impacto.', 'La defensa en profundidad superpone controles independientes para que un solo fallo no abra la ruta.', 'El privilegio mínimo y la separación de funciones limitan lo que puede hacer cualquier identidad.', 'Las decisiones de seguridad equilibran la protección frente a la usabilidad, el costo y el trabajo legítimo.']"
---

## Escenario

Una escuela distrital descubre que unas notas de boletines guardadas en un servidor de archivos fueron cambiadas mediante una cuenta de estudiante, mientras el mismo servidor guarda también archivos de nómina que el personal no puede alcanzar durante la respuesta al incidente. La dirección pregunta si se trata de un problema o de tres, y el técnico debe explicar por qué un solo incidente puede dañar a la vez la confidencialidad, la integridad y la disponibilidad. Las familias preguntan por la privacidad, el profesorado pregunta cuándo se podrá volver a confiar en las notas y el personal de nómina solo necesita recuperar el acceso. Esta lección ofrece el vocabulario y el pensamiento por capas necesarios para responder a los tres grupos sin confundir un objetivo con otro.

## Lo que necesita saber

### Confidencialidad, integridad y disponibilidad

La confidencialidad significa controlar quién puede leer la información. El cifrado, el control de acceso y el manejo cuidadoso de las copias sirven a la confidencialidad, y una brecha ocurre cuando ojos no autorizados obtienen acceso, aunque nada se altere. La integridad significa que la información y los sistemas pueden confiarse como fieles a lo que los usuarios autorizados pretendían. Las comprobaciones de hash, los permisos estrictos de escritura, las actualizaciones firmadas y el control de cambios sirven a la integridad, y el caso de las notas escolares es sobre todo un fallo de integridad porque los registros fueron cambiados sin autoridad. La disponibilidad significa que los usuarios autorizados pueden alcanzar los sistemas y los datos cuando los necesitan. La redundancia, las copias de seguridad, la planificación de capacidad y la protección contra denegación de servicio sirven a la disponibilidad, y el personal de nómina bloqueado sufrió un problema de disponibilidad. Un mismo evento puede golpear los tres objetivos, o solo uno. El ransomware suele dañar primero la disponibilidad y puede amenazar la confidencialidad si se roban datos. Una contraseña robada daña primero la confidencialidad y después puede llevar a una pérdida de integridad. Nombrar el objetivo dañado indica qué familia de controles debe aplicarse, y por eso los enunciados de examen mencionan con deliberación las ideas de leer, alterar o alcanzar. 

### Amenazas, vulnerabilidades y riesgo

Una amenaza es una posible causa de daño, como un grupo criminal, una persona interna descontenta, una inundación o un defecto de software combinado con un atacante capaz de usarlo. Una vulnerabilidad es una debilidad que una amenaza puede explotar, por ejemplo un servicio sin parches, una regla débil de contraseñas o una sala de servidores abierta. El riesgo une ambas ideas con la consecuencia: estima qué probabilidad tiene una amenaza de explotar una vulnerabilidad y cuánto daño seguiría. Por eso dos sistemas con el mismo defecto pueden tener riesgos distintos. Un servidor de pagos expuesto a Internet y un portátil aislado de capacitación pueden ejecutar el mismo software desactualizado, pero la exposición y el impacto difieren notablemente. Los profesionales rara vez calculan cifras perfectas. Ordenan los activos por valor, enumeran amenazas creíbles, anotan debilidades y clasifican combinaciones para que el esfuerzo vaya primero a los resultados creíbles peores. El examen usa la misma lógica de clasificación. Busque en el enunciado pistas de valor del activo, exposición e impacto, y elija la respuesta que reduce el riesgo mejor clasificado en lugar del control más de moda.

### Defensa en profundidad y controles por capas

La defensa en profundidad significa superponer controles independientes para que un solo fallo no exponga el activo. Un firewall perimetral, un firewall de host, una autenticación sólida, los parches, los permisos de aplicación y la monitorización detienen cada uno modos de fallo distintos. Si una capa tiene una configuración errónea, la capa siguiente aún puede bloquear o detectar el ataque. Las capas deben diferir en clase, no repetir simplemente la misma comprobación. Dos filtros con la misma regla errónea aportan poco, mientras que un control técnico más una comprobación procedimental más monitorización añade profundidad real. El concepto explica también por qué los incidentes graves rara vez tienen una sola causa raíz. El caso escolar necesitó juntos límites para cuentas de estudiante, revisiones de permisos de archivo, alertas ante cambios de notas y un proceso de restauración probado. Las opciones de examen que ofrecen un solo control milagroso para una ruta compleja suelen ser erróneas. Elija la respuesta por capas que cubra prevención, detección y recuperación, y desconfíe de toda respuesta que afirme que un solo producto elimina la necesidad de los demás.

### Privilegio mínimo, separación de funciones y usabilidad

El privilegio mínimo concede a cada identidad solo el acceso necesario para sus funciones actuales, durante el tiempo útil más breve. Una persona de facturación necesita pantallas de facturas, no exportaciones de nómina. Una persona estudiante necesita acceso de lectura a sus propias notas, no acceso de escritura a la base de datos de notas. La separación de funciones divide los pasos sensibles para que ninguna persona pueda completar sola una acción dañosa: una persona crea un proveedor, otra aprueba el pago. Estos principios limitan el daño tanto de cuentas robadas como de errores honestos. Conllevan un costo, a saber, la fricción. Un acceso demasiado escaso frena el trabajo legítimo y empuja a los usuarios a compartir cuentas, lo cual destruye la responsabilidad individual. El buen diseño combina por ello la restricción con una vía clara de petición, una provisión pronta y una revisión periódica de derechos ya innecesarios. Cuando un enunciado de examen elogia un control que bloquea todo el trabajo o un control que concede derechos amplios por comodidad, someta ambos al privilegio mínimo y a la usabilidad a la vez. La respuesta defendible suele restringir la ruta sensible y mantener la ruta normal rápida y bien supervisada.

## Cómo funciona en la práctica

El técnico escribe tres líneas breves de impacto en el ticket del incidente, una por objetivo de seguridad, y luego enumera los controles por capas que corresponden a cada línea. El extracto siguiente muestra las notas de trabajo.

```text
Incident notes, grade server
Confidentiality impact: grades readable by staff roles only, no evidence of outside disclosure
Integrity impact: 14 grade records altered by a student level account (high concern)
Availability impact: payroll share locked during response, restored from backup at 15:40
Control layers added after review:
  1. File permissions: students read own records only, no write to grade store
  2. Separate duties: grade changes need teacher role plus change log entry
  3. Detection: alert on bulk writes to grade store outside school hours
  4. Recovery: nightly backup tested by restore to isolated folder weekly
```

Las tres líneas de impacto detienen el argumento habitual sobre si importa más la confidencialidad o la disponibilidad. Cada objetivo recibe su propia evidencia y su propio remedio. Los cambios de permisos protegen la integridad, el proceso de restauración protege la disponibilidad y la revisión de accesos protege la confidencialidad. Observe también el equilibrio de usabilidad: el profesorado conserva una vía normal para registrar notas, con una entrada de registro como fricción, mientras la ruta de estudiante que causó el daño se elimina por completo. Ese patrón se repite en todo el curso. Restrinja la capacidad peligrosa, mantenga usable el flujo legítimo, añada detección para la ruta que permanece y pruebe la recuperación antes de necesitarla. En los enunciados de examen, las opciones que mencionan una sola capa para una ruta de ataque de varios pasos deben perder frente a las opciones que superponen prevención, detección y recuperación.

### Comparación

| Objetivo dañado | Síntoma típico en un enunciado | Familia de controles aplicable |
| --- | --- | --- |
| Confidencialidad | Lectura, divulgación o robo no autorizados de datos | Cifrado, control de acceso, reglas de manejo de datos |
| Integridad | Registros, código o registros alterados sin autoridad | Límites de escritura, hashing, actualizaciones firmadas, control de cambios |
| Disponibilidad | Los usuarios no pueden alcanzar un sistema o servicio necesario | Redundancia, copias de seguridad, capacidad y protección contra denegación de servicio |
| Los tres | Ransomware en un servidor con registros sensibles | Prevención por capas, detección, copia de seguridad y pruebas de restauración |
| Ninguno aún, solo riesgo | Defecto conocido en un activo expuesto con datos valiosos | Parche, aislamiento o monitorización adicional antes de la explotación |

Una pista en el enunciado sobre leer apunta a confidencialidad, alterar apunta a integridad y alcanzar apunta a disponibilidad. Los incidentes con varios objetivos necesitan controles por capas, no la afirmación de un solo producto.

## Errores comunes

- Usar confidencialidad, integridad y disponibilidad como palabras intercambiables para la seguridad general.
- Tratar una lista de vulnerabilidades como clasificación de riesgo sin ponderar exposición ni impacto.
- Repetir el mismo control dos veces y llamarlo defensa en profundidad.
- Aplicar el privilegio mínimo con tanta dureza que el personal comparte cuentas para poder trabajar.
- Elegir un solo control potente cuando la ruta de ataque necesita prevención, detección y recuperación juntas.

## Enfoque del examen

- Relacione los síntomas de leer, alterar y alcanzar con confidencialidad, integridad y disponibilidad.
- Combine amenaza, vulnerabilidad, probabilidad e impacto para juzgar el riesgo relativo.
- Seleccione controles por capas que difieran en clase en prevención, detección y recuperación.
- Aplique el privilegio mínimo y la separación de funciones sin romper los flujos legítimos.
- Explique por qué un solo incidente puede dañar varios objetivos de seguridad a la vez.

## Resumen

- La confidencialidad, la integridad y la disponibilidad describen qué debe proteger un control.
- Las amenazas explotan vulnerabilidades, y el riesgo combina probabilidad con impacto.
- La defensa en profundidad superpone controles independientes para que un solo fallo no abra la ruta.
- El privilegio mínimo y la separación de funciones limitan lo que puede hacer cualquier identidad.
- Las decisiones de seguridad equilibran la protección frente a la usabilidad, el costo y el trabajo legítimo.
