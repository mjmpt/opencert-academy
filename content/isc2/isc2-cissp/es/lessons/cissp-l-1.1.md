---
id: cissp-l-1.1
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-1.1
lang: es
title: 'Ética profesional: el Código de Ética de ISC2 y el código de su organización'
summary: Los cuatro cánones en orden de prioridad, cómo aplicarlos cuando entran en conflicto y qué pasa cuando un miembro los incumple.
origin: ai-draft
sources:
- url: https://www.isc2.org/ethics
  title: ISC2 Code of Ethics
  checked: 2026-11-23
  expect:
  - code of ethics
  - protect society
  - act honorably
- url: https://www.isc2.org/about/governance/professional-conduct-committee
  title: ISC2 Professional Conduct (Ethics) Committee
  checked: 2026-12-12
  expect:
  - ethical misconduct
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
Una titular de CISSP trabaja como responsable de seguridad en una empresa de pagos. Durante una revisión de diseño descubre que una nueva función guarda números de tarjeta completos en texto plano, en una base de datos que pueden consultar tres contratistas externos. El director comercial dice que la fecha de lanzamiento está fijada por un contrato con un socio minorista y le pide que "lo mantenga en silencio hasta después del lanzamiento". Su propio jefe está de baja durante dos semanas. Ella no tiene autoridad por escrito para detener la publicación, pero sabe lo que esos datos valen para un atacante y lo que pueden perder los titulares de las tarjetas. Tiene que decidir qué le debe a la sociedad, a su empleador, a la profesión y a su propia integridad, y en qué orden.
:::

## Lo que necesita saber
### Por qué la ética es un tema del examen

Un profesional de la seguridad tiene conocimientos privilegiados. Puede leer correos, ver salarios, desactivar el registro de eventos y decidir qué riesgos llegan a la junta directiva. Nadie puede supervisar todo eso, así que la profesión depende de un código compartido. ISC2 exige que cada miembro acepte su Código de Ética. El examen no comprueba si puede recitarlo. Comprueba si elige la respuesta que escogería un profesional de confianza cuando el deber hacia el empleador, la ley, el público y su propia carrera apuntan en direcciones distintas.

### El preámbulo y los cuatro cánones

El código de ISC2 tiene un breve preámbulo y cuatro cánones. El preámbulo dice que la seguridad y el bienestar de la sociedad, así como el deber hacia nuestros mandantes, van primero, y que actuar éticamente es una condición para mantener la certificación. Los cánones aparecen en un orden de prioridad que importa cuando chocan entre sí.

| Orden | Canon (nuestra paráfrasis) | Qué le pide |
|---|---|---|
| 1 | Proteger a la sociedad, el bien común, la confianza pública necesaria y la infraestructura | La seguridad pública y la integridad de los sistemas compartidos pesan más que cualquier empleador o cliente |
| 2 | Actuar con honor, honestidad, justicia, responsabilidad y legalidad | No mientas, no oculte riesgos conocidos, cumple la ley de los lugares donde trabaja |
| 3 | Prestar un servicio diligente y competente a los mandantes | Haga lo que su empleador o cliente le contrató para hacer, con la habilidad que dice tener |
| 4 | Promover y proteger la profesión | Comparte conocimiento, orienta a otros y evita actos que dañen la confianza en el trabajo de seguridad |

La regla es sencilla de enunciar. Cuando dos cánones entran en conflicto, gana el número más bajo. Una instrucción del cliente (canon 3) nunca justifica engañar al público (cánones 1 y 2). El deseo de proteger la reputación de la profesión (canon 4) nunca justifica ocultar una brecha a las personas afectadas.

### Mandantes, y quién cuenta como tal

Un mandante es la parte a la que sirve: su empleador, un cliente o una persona a la que asesora. El canon 3 dice que debe servir bien a los mandantes, pero solo dentro de los límites de los cánones 1 y 2. Por eso "mi jefe me lo ordenó" nunca es una defensa completa en el examen.

### Códigos organizativos y otros códigos

Su empleador normalmente tiene un código de conducta con reglas de ética. Los organismos profesionales publican otros, como los códigos que usan las asociaciones de auditoría de TI y de análisis forense. Un buen líder de seguridad ayuda a redactar y hacer cumplir el código organizativo, forma a la gente en él y lo usa para resolver los casos grises. El código organizativo añade deberes (por ejemplo, no usar para fines personales los datos de monitorización) pero nunca rebaja el listón que fijan la ley o los cánones de ISC2. Cuando ambos chocan, primero va la ley, después los cánones de ISC2 y por último las normas del empleador.

### Puntos de presión ética habituales en el trabajo de seguridad

- **Acceso privilegiado**: leer datos que no necesita por razones de trabajo, aunque pueda hacerlo.
- **Monitorización**: vigilar al personal más allá de lo que permiten la política y la ley, o usar los datos de monitorización para vengarte.
- **Divulgación**: decidir cómo y cuándo informar de una vulnerabilidad o de una brecha.
- **Competencia**: aceptar trabajo en un ámbito que no domina, como el análisis forense o un sector regulado, y presentar suposiciones como hechos.
- **Conflictos de interés**: recomendar un producto de un proveedor que le paga, o auditar un sistema que usted mismo construyó.
- **Uso indebido de herramientas**: probar sistemas para los que no tenía autorización.

### Denuncias y reclamaciones

Para presentar una queja formal ante ISC2, identifique el canon afectado y explique qué perjuicio le causó la conducta. Para los cánones 1 y 2, cualquier persona que alegue haber sufrido un perjuicio puede presentar una queja. Para el canon 3, solo puede hacerlo el empleador del miembro o un cliente con una relación contractual. Para el canon 4, debe hacerlo otro profesional certificado o con licencia que se adhiera a un código de ética. El Professional Conduct Committee examina las pruebas aportadas y formula recomendaciones a la junta. No investiga por cuenta del denunciante.

## Cómo funciona en la práctica

### Aplicar el orden al caso de los pagos

Un método corto de decisión sirve para la mayoría de los escenarios del examen y de los casos reales.

1. Enuncie los hechos sin opiniones: números de tarjeta en texto plano, tres contratistas con acceso de lectura, lanzamiento en cinco días.
2. Enumere quién puede resultar perjudicado o beneficiado: titulares de tarjetas, la empresa, el socio minorista, los auditores, la profesión.
3. Asocie cada presión a un canon: la petición del director es una presión del canon 3; el daño a los titulares de las tarjetas es una cuestión del canon 1; callar una falla conocida es una cuestión del canon 2.
4. Elija la acción que satisfaga el canon de número más bajo en juego y que cause el menor daño adicional.
5. Registre la decisión y el camino seguido.

Así se vería una entrada del registro de decisiones éticas para este caso.

```
Fecha:       2026-11-23
Asunto:      Números de tarjeta (PAN) almacenados en texto claro, lectura de contratistas
Hechos:      Detectado en la revisión de diseño; lanzamiento en 5 días; jefe de baja
Cánones:     1 (confianza pública) y 2 (honestidad) pesan más que 3 (plazo)
Opciones:    a) callar  b) escalar internamente por escrito
             c) no firmar la aprobación  d) acudir a la prensa
Decisión:    b) y c). Informe de riesgo por escrito al CISO adjunto y al comité de riesgos;
             aprobación retenida hasta que haya tokenización o cifrado
Resultado:   Lanzamiento retrasado 12 días; se añadió un servicio de tokenización
Seguimiento: Añadir una comprobación del almacenamiento de PAN a la plantilla de revisión de diseño
```

Fíjese en lo que el registro evita. No filtra la información a la prensa como primer paso, porque existen canales internos y todavía no han fallado. No corrige la falla en silencio y oculta que existió. No acepta el encuadre del director.

### La escalera de escalado

Escale en este orden, salvo que el peligro sea inmediato: su jefe directo, el siguiente nivel de dirección, el CISO o el comité de riesgos, auditoría interna o el departamento jurídico, el comité de auditoría de la junta y, por último, organismos externos como un regulador o las fuerzas de seguridad. Suba un peldaño cuando el anterior no actúa y el daño es probable. Solo se saltan peldaños cuando hay una amenaza inmediata para la vida o para una infraestructura crítica, o cuando una persona de la escalera forma parte de la irregularidad. Deje constancia por escrito de cada paso.

### Casos relacionados para practicar

Un consultor encuentra fotos personales de un ejecutivo en un portátil que está en reparación. Cierra los archivos, no se lo cuenta a nadie y anota el acceso en la orden de trabajo: eso es honesto, competente y respeta al mandante. Un administrador recibe la petición de leer el correo de una persona que se va de la empresa "para ver con quién habla". Ella pide autorización por escrito a jurídico y a recursos humanos, porque su acceso existe para las operaciones, no para la curiosidad. Un investigador de vulnerabilidades encuentra una falla en el portal de un proveedor y se la comunica al proveedor por su canal de divulgación antes de publicar nada.

:::predict Evidencia: la función de pagos almacena números completos de tarjetas en texto sin cifrar, contratistas externos pueden consultarlos y el director de ventas pide a la responsable de seguridad que espere hasta después del lanzamiento. ¿Qué deber debe guiar la siguiente decisión?
La responsable de seguridad debe documentar la exposición y escalarla por un canal interno adecuado de riesgos o de dirección, y retener la aprobación de seguridad hasta que haya una protección suficiente. La fecha de lanzamiento es una preocupación comercial, pero no elimina el daño previsible a los titulares de tarjetas. Registrar los hechos, las partes afectadas y la decisión permite rendir cuentas. La responsable debe evitar afirmaciones sin fundamento sobre obligaciones legales de notificación e involucrar al departamento jurídico cuando esas obligaciones puedan ser aplicables. Esta respuesta protege el interés público y la conducta honesta, y ofrece a la empresa una vía práctica para reducir el riesgo.
:::

:::warning Errores comunes
- **Tratar la lealtad al empleador como el deber principal.** El canon 3 es el tercero. Si seguir la instrucción daña al público o exige deshonestidad, la instrucción pierde.
- **Ir directamente a la prensa o a las redes sociales.** La divulgación pública puede causar un daño propio. Use primero los canales internos y formales, y documéntelos.
- **Arreglar el problema en silencio y no decir nada.** Ocultar la falla rompe el canon 2, aunque el resultado técnico sea bueno.
- **Aceptar trabajo para el que no está capacitado.** Dilo, trae a un especialista o rechaza el encargo. El canon 3 incluye la competencia.
- **Confundir lo legal con lo ético.** Una acción puede ser legal y aun así poco ética, como leer el correo de alguien que no le cae bien porque su rol técnicamente lo permite. Y lo contrario también es cierto: no infrinja una ley para hacer lo correcto.
- **Suponer que el código de ISC2 reemplaza el código de la empresa.** Ambos se aplican, y la regla más estricta rige su conducta.
:::

:::exam-lens Enfoque del examen
- Ordene los cánones y resuelva los conflictos por prioridad: primero la sociedad, después la honestidad y la legalidad, luego los mandantes y por último la profesión.
- Elija la respuesta que escala por los canales internos adecuados y documente la decisión, no la que oculta el problema ni la que lo hace público de inmediato.
- Reconoce que la orden de un jefe, un plazo o una cláusula de contrato no justifican infringir la ley ni dañar al público.
- Distinga los problemas de competencia, de conflicto de interés y de uso indebido de privilegios, y nombra el canon que afecta a cada uno.
- Sabe que los miembros pueden denunciar a otros, que las infracciones pueden costar la certificación, y que los códigos organizativos complementan pero nunca anulan el código de ISC2 ni la ley.
:::

## Resumen

- El Código de Ética de ISC2 tiene cuatro cánones ordenados: la sociedad, la conducta honorable y legal, el servicio a los mandantes y la profesión.
- Cuando dos cánones entran en conflicto, gana el anterior, así que el interés público está por encima del plazo del empleador.
- Escale por los canales internos y por escrito, y acuda a instancias externas solo cuando esos canales fallen o el peligro sea inmediato.
- No oculte riesgos conocidos, no acepte trabajo que esté fuera de su competencia ni haga un uso indebido del acceso privilegiado.
- Los códigos organizativos complementan el código de ISC2 y están limitados por la ley y por los cánones.
- Lleve un registro de decisiones para poder demostrar después que actuó de forma deliberada y honesta.
