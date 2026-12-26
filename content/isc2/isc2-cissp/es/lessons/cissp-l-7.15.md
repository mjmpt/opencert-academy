---
id: cissp-l-7.15
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-7.15
lang: es
title: Atender las preocupaciones de seguridad y protección del personal
summary: 'Mantener a las personas seguras: seguridad en los viajes, formación y concienciación en seguridad personal, gestión de emergencias,
  sistemas de coacción y códigos, violencia en el trabajo y riesgos internos, siempre con la seguridad de la vida en primer lugar.'
origin: ai-draft
sources:
- url: https://www.cisa.gov/topics/physical-security
  title: Physical Security (CISA)
  checked: 2026-11-25
  expect:
  - physical security
- url: https://csrc.nist.gov/glossary/term/insider_threat
  title: Insider threat (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - insider threat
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
Una empresa de servicios energéticos envía a sus ingenieros a emplazamientos remotos y a países con alta criminalidad y controles fronterizos estrictos. En un solo trimestre, copian el portátil de un ingeniero durante una inspección fronteriza, otro ingeniero sufre el robo de un teléfono que guarda los códigos de acceso a los emplazamientos de clientes y una oficina regional recibe una llamada amenazante tras una disputa pública con un contratista. El CEO pide al CISO y al responsable de seguridad laboral que creen un único programa para la seguridad de las personas, tanto en casa como en el extranjero. El principio rector es sencillo y absoluto: la vida y la seguridad humanas están antes que cualquier activo o dato.
:::

## Lo que necesita saber
### La seguridad de la vida primero

Toda decisión de seguridad que afecte a las personas empieza por la seguridad. La evacuación está por encima de la protección de activos, las puertas deben permitir la salida y nunca se debe esperar que el personal se ponga en peligro para proteger equipos o datos. Los programas de seguridad apoyan la seguridad laboral: advierten a las personas, las guían y controlan dónde están en una emergencia.

### Seguridad en los viajes

Los viajes exponen al personal y a sus dispositivos a riesgos que no encuentran en casa.

**Antes del viaje**:

- comprobar el riesgo del destino con los avisos de viaje y con el servicio de riesgos de la organización;
- informar a los viajeros sobre las leyes locales, la cultura, los riesgos sanitarios y de delincuencia;
- entregar **dispositivos de préstamo** con datos mínimos para destinos de alto riesgo, con cifrado de disco completo y protección actualizada;
- registrar el viaje para que la organización sepa dónde está el personal.

**Durante el viaje**:

- llevar los dispositivos consigo; no dejarlos en las habitaciones del hotel;
- usar VPN en redes no fiables; evitar los puertos de carga públicos o usar adaptadores que bloqueen los datos;
- tener presente que los funcionarios de frontera de algunos países pueden inspeccionar o copiar los dispositivos; llevar solo los datos necesarios;
- seguir los procedimientos de registro con el servicio de seguridad de viajes.

**Después del viaje**:

- tratar los dispositivos de viajes de alto riesgo como posiblemente comprometidos: devolver los préstamos para reinstalarlos, cambiar las contraseñas usadas durante el viaje y notificar cualquier cosa inusual.

### Formación y concienciación en seguridad personal

Los programas de concienciación cubren la seguridad personal además de la seguridad de la información: cómo reconocer y notificar comportamientos sospechosos, cómo pedir identificación a los desconocidos de forma segura, qué hacer en una evacuación o en un confinamiento, cómo responder a una llamada amenazante y cómo gestionar una situación de coacción. La formación se adapta a cada rol: recepcionistas, personal de campo, directivos y viajeros frecuentes tienen necesidades concretas.

### Gestión de emergencias

Los planes de gestión de emergencias cubren incendios, fenómenos meteorológicos adversos, emergencias médicas, amenazas activas, vertidos químicos y otros sucesos. Elementos clave:

- **Planes de acción de emergencia** para cada sede, con rutas de evacuación, puntos de reunión y zonas de refugio en el lugar.
- **Roles**: responsables de planta, personal de primeros auxilios y un coordinador de emergencias de la sede.
- **Control de personas**: quién está en la sede (datos de credenciales, registros de visitantes) y quién está a salvo tras la evacuación.
- **Notificación masiva**: sistemas que llegan al personal por mensaje de texto, llamada, aplicación y megafonía.
- **Simulacros**: simulacros periódicos de evacuación y de confinamiento.
- **Coordinación** con los servicios de emergencia y con los planes de BC y de gestión de crisis.

### Coacción

La **coacción** es una situación en la que una persona se ve obligada a actuar contra su voluntad, por ejemplo, cuando un intruso armado exige acceso. Controles:

- **Alarmas de coacción** (botones de pánico) en recepción, en las cajas y en las zonas sensibles.
- **Códigos de coacción**: un PIN o una frase alternativos que parecen cumplir la orden, pero que avisan en silencio para pedir ayuda, por ejemplo, un código especial en un panel de alarma o una palabra clave en una llamada telefónica.
- Formación: obedecer, mantenerse a salvo, señalar en silencio, observar. Nunca se espera que el personal se resista.

### Violencia en el trabajo y riesgos internos

Las amenazas pueden venir del exterior o de personal actual o antiguo, de contratistas o de socios. Una **amenaza interna** es el riesgo de que una persona de dentro use su acceso autorizado, de forma consciente o inconsciente, para dañar a la organización. Un programa reúne a RR. HH., seguridad, jurídico y la dirección para evaluar las señales de alerta y responder: equipos de evaluación de amenazas, canales de notificación claros, apoyo al personal que atraviesa dificultades y un manejo seguro de los despidos. Hay que respetar la privacidad y el trato justo a los empleados.

### Comparación de controles clave

| Preocupación | Controles principales |
|---|---|
| Viajes | Comprobaciones de riesgo, dispositivos de préstamo, informes previos, registros durante el viaje, reinstalación tras el viaje |
| Emergencias | Planes de acción, responsables de planta, notificación masiva, simulacros, control de personas |
| Coacción | Botones de pánico, códigos de coacción, formación para obedecer y señalar |
| Amenazas y violencia | Canales de notificación, equipo de evaluación de amenazas, control de acceso, despidos seguros |
| Concienciación | Formación en seguridad y seguridad laboral según el rol |

### Protección de directivos

Los directivos afrontan un riesgo personal mayor porque son figuras públicas y tienen un acceso valioso. Las medidas incluyen limitar la información pública sobre los planes de viaje y las direcciones particulares, un transporte seguro para los viajes de alto riesgo y un cuidado extra con las redes sociales.

## Cómo funciona en la práctica

### El programa de la empresa energética

```text
Viajes:      países de alto riesgo -> portátil y teléfono de préstamo con solo los datos del proyecto;
             códigos de acceso a los emplazamientos guardados en una aplicación móvil protegida con MFA,
             no en notas; registro diario mediante la aplicación; dispositivos reinstalados al volver
Robo:        teléfono robado borrado de forma remota en menos de 1 hora (MDM); códigos rotados
             para los emplazamientos listados
Oficinas:    botones de pánico en recepción; PIN de coacción en los paneles de alarma; recepcionistas
             formados para registrar las llamadas amenazantes con una lista de comprobación y
             avisar a seguridad
Amenaza:     equipo de evaluación de amenazas (RR. HH., seguridad, jurídico) revisa la disputa con el
             contratista; la credencial del contratista se desactiva; recepción recibe foto e instrucciones
Emergencias: simulacros de evacuación y de confinamiento dos veces al año; notificación masiva probada
             cada trimestre; los datos de las credenciales se usan para controlar al personal
```

### Gestionar la inspección fronteriza

La ingeniera informa de la inspección el mismo día, como se le había formado. Como llevaba un portátil de préstamo con solo los documentos de ese trabajo, la exposición es pequeña. El dispositivo se reinstala y se cambian las contraseñas que usó durante el viaje.

:::predict Un ingeniero viaja con un equipo prestado que solo contiene datos del viaje. En la frontera inspeccionan el dispositivo y el viajero informa que lo dejó fuera de su vista. ¿Cuál es la primera respuesta de la organización cuando el viajero ya está a salvo?
El contacto de seguridad para viajes debe registrar el incidente, coordinar la devolución del equipo prestado para evaluarlo y volver a instalar su imagen, y ayudar al viajero a cambiar las credenciales utilizadas durante el viaje. La organización debe revisar qué información había en el dispositivo y si es necesario revocar el acceso a alguna cuenta o a datos de clientes. Debe seguir el proceso establecido de notificación y el asesoramiento jurídico aplicable, en vez de pedir al viajero que confronte a los funcionarios o intente una inspección técnica. El plan de viaje debe incluir un canal claro para comunicarse y una forma de informar cuanto antes sobre coacción, pérdida o inspección. Una revisión posterior puede determinar si el dispositivo contenía más datos de los necesarios y si la sesión informativa preparó al viajero para los requisitos locales. La respuesta protege primero a la persona, luego limita la posible exposición y registra los hechos mientras aún están frescos.
:::

:::warning Errores comunes
- **Poner los activos por delante de las personas.** La seguridad de la vida va siempre primero.
- **Viajar con portátiles corporativos completos a países de alto riesgo.** Use dispositivos de préstamo con datos mínimos.
- **No reinstalar los dispositivos tras viajes de alto riesgo.** Trátelos como posiblemente comprometidos.
- **Controles de coacción que nadie conoce.** Forme al personal y pruebe las señales.
- **Simulacros que nunca se hacen.** La gente sigue lo que ha practicado.
- **Ignorar las señales de alerta de violencia o de riesgo interno.** Ofrece canales y un equipo que actúe sobre los avisos.
:::

:::exam-lens Enfoque del examen
- Aplique el principio de que la seguridad de la vida está antes que la protección de los activos.
- Recomienda medidas de seguridad en los viajes antes, durante y después de los desplazamientos.
- Describa los elementos de la gestión de emergencias, incluido el control de personas.
- Explique los botones de coacción y los códigos de coacción y cómo debe responder el personal.
- Describa cómo las organizaciones abordan la violencia en el trabajo y las amenazas internas.
:::

## Resumen

- La seguridad humana siempre tiene prioridad sobre los activos y los datos.
- La seguridad en los viajes usa comprobaciones de riesgo, dispositivos de préstamo, registros y reinstalación tras el viaje.
- Los planes de emergencia necesitan responsables de planta, rutas de evacuación, notificación, simulacros y control de personas.
- Las alarmas y los códigos de coacción permiten al personal pedir ayuda mientras obedece.
- Las preocupaciones por la violencia y por los riesgos internos necesitan canales de notificación y un equipo de evaluación de amenazas.
- La formación en concienciación según el rol prepara al personal para los sucesos de seguridad y de seguridad laboral.
