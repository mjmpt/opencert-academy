---
id: crisc-l-4A1
exam: crisc
lang: es
title: "Principios de tecnología: modelos de servicio, límites de confianza y resiliencia"
summary: "Explica los principios de tecnología que un profesional de riesgos usa para juzgar diseños en la nube, acceso zero trust y resiliencia, y muestra cómo convertir esos principios en preguntas de revisión y decisiones."
review:
  expert: { by: "Hermes Spanish technical review AI", date: "2027-01-01" }
  second: { by: "Hermes Spanish editorial review AI", date: "2027-01-01" }
status: published
---

:::brief La revisión de la plataforma de despacho de Northwind Freight

El CIO de Northwind Freight quiere mover la plataforma de despacho a un proveedor antes de la temporada alta. El proveedor llama a la oferta nube privada porque los servidores están en un rack dedicado. La auditoría interna descubre que la capacidad se pide por ticket, tarda tres semanas en llegar y se factura como un bloque anual fijo. Por separado, el equipo de seguridad propone una red privada virtual que confía en cada computadora portátil de la empresa una vez que se conecta. El comité de riesgos tiene una reunión para decidir si el diseño cumple los principios de tecnología de la organización antes de firmar el contrato.

:::

## Para qué sirven los principios de tecnología

Los principios de tecnología son las reglas de diseño que una organización usa para tomar decisiones consistentes sobre sistemas, datos e infraestructura. Responden preguntas como dónde debe ejecutarse un servicio, quién autentica a un usuario, cómo se contiene una falla y qué evidencia muestra que el diseño funciona. Sin ellos, cada proyecto reabre los mismos argumentos.

Para un profesional de riesgos, los principios son una capa de traducción. Los objetivos de negocio describen qué necesita la organización. Los principios de tecnología describen las propiedades que una solución debe tener para sostener esos objetivos sin crear un riesgo inaceptable. La revisión entonces se vuelve concreta: ¿este diseño mantiene los datos recuperables, limita el acceso a la sesión y hace visible la falla?

Esta lección se centra en tres principios que aparecen en la mayoría de las decisiones de infraestructura: el modelo de servicio en la nube, el límite de confianza y la resiliencia. No son características de producto. Son formas de describir un diseño para que el riesgo se pueda evaluar y comparar.

## La nube es un modelo con cinco pruebas

NIST SP 800-145 define la computación en la nube como un modelo para habilitar acceso de red conveniente y bajo demanda a un conjunto compartido de recursos configurables. La misma definición dice que el modelo tiene cinco características esenciales, tres modelos de servicio y cuatro modelos de despliegue. Esa estructura importa porque un proveedor puede usar la palabra nube mientras le faltan las características que crean el perfil de riesgo del servicio.

Las cinco características son autoservicio bajo demanda, amplio acceso a la red, agrupación de recursos, elasticidad rápida y servicio medido. Una plataforma que exige un ticket para cada servidor, tarda semanas en agregar capacidad y factura un bloque anual fijo falla varias de estas pruebas. Puede ser un entorno alojado bien administrado, pero la conversación de riesgo cambia cuando la capacidad no es elástica y el consumo no se mide.

El modelo de servicio fija el límite de control. En infraestructura como servicio, el proveedor suministra bases de cómputo, almacenamiento y red mientras el cliente construye y opera la pila por encima de ellas. En plataforma como servicio, el proveedor ejecuta más del runtime y el middleware. En software como servicio, el proveedor opera la aplicación y el cliente se centra en los datos, las identidades, la configuración y el uso.

| Modelo de servicio | El proveedor opera | El cliente sigue siendo dueño de | Pregunta de riesgo |
|---|---|---|---|
| Infraestructura como servicio | Alojamiento, hardware, red, virtualización | Sistemas operativos, middleware, aplicaciones, datos | ¿Quién parcha la capa invitada y lo demuestra? |
| Plataforma como servicio | Alojamiento, runtime, middleware, algunos servicios | Código de aplicación, configuración, identidades, datos | ¿Qué configuraciones son responsabilidad del cliente? |
| Software como servicio | Aplicación, plataforma, infraestructura | Datos, acceso, integración, decisiones de retención | ¿Cómo se revisa el acceso y se manejan los datos? |

La tabla es un punto de partida. Los contratos reales reparten los deberes de otra manera, así que el profesional de riesgos lee la matriz de responsabilidades y busca brechas entre lo que cubre el proveedor y lo que asume el cliente.

## Zero trust reemplaza la suposición del perímetro

NIST SP 800-207 describe zero trust como un conjunto de paradigmas que trasladan las defensas desde perímetros estáticos basados en red hacia usuarios, activos y recursos. La suposición central es que no se concede confianza implícita a un activo o una cuenta por su ubicación o propiedad. La autenticación y la autorización del sujeto y del dispositivo ocurren antes de establecer una sesión a un recurso.

Considere la propuesta de red privada virtual de Northwind. Una vez que una computadora portátil se conecta, la red confía en ella para llegar a la base de datos de despacho, al recurso compartido de facturación y al planificador de mantenimiento. Si un atacante roba una computadora portátil o un token de sesión, el perímetro no ayuda. Un diseño zero trust formula una pregunta más estrecha en cada solicitud: ¿quién es el usuario, qué dispositivo presenta la solicitud y este recurso debería estar disponible ahora?

Eso no significa que cada acceso necesite una nueva solicitud de contraseña. Significa que el diseño usa identidad, postura del dispositivo y política para decidir el acceso por recurso en lugar de tratar la red local como una zona de confianza. El profesional de riesgos verifica dónde se aplica la decisión, qué ocurre cuando un dispositivo deja de cumplir y si la pista de auditoría muestra tanto al usuario como al dispositivo.

:::predict Se roba una computadora portátil con una sesión activa. ¿Qué diseño limita el daño?

Un diseño que autoriza cada sesión contra la identidad del usuario y la postura del dispositivo, y limita el acceso a los recursos que esa sesión necesita. Un diseño de perímetro que confía en cualquier dispositivo de la red local sigue confiando en la computadora robada hasta que alguien lo nota.
:::

## La resiliencia se diseña antes del incidente

NIST SP 800-160 Vol. 2 describe la ingeniería de resiliencia cibernética como la capacidad de anticipar, resistir, recuperarse y adaptarse a condiciones, tensiones, ataques o compromisos adversos. La definición es útil porque nombra cuatro capacidades, no una. Los respaldos cubren la recuperación. No cubren la anticipación, la resistencia durante un ataque ni la adaptación después del evento.

Para Northwind, las preguntas de resiliencia aparecen en varias capas. ¿Puede el despacho continuar en un tablero manual si la plataforma no está disponible? ¿Están los respaldos aislados de la cuenta que ejecuta producción? ¿Se ha probado una restauración con el equipo de despacho, no solo con el equipo de almacenamiento? ¿El diseño cambia después de un incidente o vuelve a la misma configuración que falló?

Una prueba práctica es preguntar qué hace el servicio en cada fase. Resistir significa que el servicio se degrada de forma controlada en lugar de fallar por completo. Recuperación significa que el equipo tiene una secuencia y evidencia de que funciona. Adaptación significa que las lecciones del evento cambian el diseño.

## Ejemplo trabajado: el diseño de despacho de Northwind

El comité revisa tres afirmaciones de la propuesta contra la evidencia que recibió.

| Afirmación | Evidencia revisada | Brecha | Decisión |
|---|---|---|---|
| La oferta es una nube privada | Rack dedicado, capacidad por ticket, factura anual fija | Autoservicio bajo demanda, elasticidad rápida y servicio medido son débiles o ausentes | Describirla como infraestructura alojada; no depender de la elasticidad de nube en el plan de recuperación |
| La red privada virtual protege el acceso | Un inicio de sesión y luego alcance completo en la red local | La confianza está ligada a la ubicación de red, no al usuario y dispositivo por sesión | Exigir autorización por recurso y verificaciones de postura del dispositivo para despacho y facturación |
| El proveedor se encarga de la disponibilidad | Solo informe de disponibilidad del proveedor | Sin respaldo manual del lado del cliente ni restauración probada | Agregar un procedimiento manual de despacho y una prueba de restauración trimestral con personal de despacho |

El comité no rechaza al proveedor. Corrige las etiquetas y agrega los controles que las etiquetas ocultaban. La capacidad se convierte en una restricción en el plan de recuperación, el acceso pasa a decisiones a nivel de recurso y el despacho gana un respaldo que puede ejecutar cuando la plataforma está caída.

## Preguntas que se deben formular antes de aprobar

Use estas preguntas como una secuencia breve de revisión para cualquier propuesta de infraestructura.

1. ¿Qué modelo de servicio se ofrece realmente y dónde asigna la matriz de responsabilidades el parchado, la identidad, el registro y el manejo de datos?
2. ¿La oferta cumple las características de nube que afirma, o la etiqueta hace un trabajo que el servicio no puede hacer?
3. ¿Dónde se concede la confianza y está ligada a una ubicación de red, un dispositivo, un usuario o una solicitud de recurso específica?
4. ¿Qué ocurre cuando un dispositivo o una cuenta se compromete a mitad de sesión y qué tan rápido se puede retirar el acceso?
5. ¿Qué modos de falla se anticipan, cómo los resiste el servicio y cuándo se probó por última vez la recuperación?
6. ¿Qué evidencia recibirá el comité de riesgos después de la aprobación y quién es dueño de la próxima revisión?

:::warning Una etiqueta no es un control

Llamar a un servicio nube, zero trust o resiliente no crea la propiedad. Pida la evidencia detrás de cada etiqueta: la matriz de responsabilidades, el punto de decisión de política, el registro de la prueba de restauración. Si falta la evidencia, registre la brecha en el registro de riesgos en lugar de aceptar el adjetivo.
:::

## Dónde se decide

:::exam-lens Principios de tecnología: etiquetas, límites y evidencia

Aplicar principios de tecnología significa leer un diseño por lo que realmente ofrece y separar una propiedad real de una etiqueta de marketing. Un escenario puede describir un servicio llamado nube que carece de elasticidad, una red que confía en dispositivos por su ubicación o un plan de recuperación que supone que los respaldos son suficientes. La evaluación se centra en el modelo de servicio real, el límite de confianza, la capacidad de resiliencia y la evidencia que muestra cada uno. Las confusiones comunes incluyen tratar un rack dedicado como un modelo de despliegue en la nube sin verificar las características esenciales, tratar una red privada virtual como zero trust porque autentica una vez, tratar un respaldo como un plan de resiliencia completo y tratar el informe de auditoría de un proveedor como prueba de que los controles del lado del cliente operan.
:::

## De vuelta al contrato de Northwind

Northwind firma una declaración de trabajo revisada. El proveedor conserva el rack dedicado, ahora llamado infraestructura alojada. El equipo de identidad reemplaza la red plana por autorización por recurso y verificaciones de dispositivo. El despacho escribe un respaldo manual y ejecuta una prueba de restauración antes de la temporada alta. El comité registra la exposición restante: la capacidad todavía tarda semanas.

La revisión no necesitó ningún producto nuevo, solo principios claros, evidencia y brechas registradas. Ese es el trabajo que describe el objetivo 4A1.
