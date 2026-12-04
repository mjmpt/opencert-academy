---
id: cdl-l-1.1
exam: gcp-cdl
lang: es
title: "Por qué la nube cambia la forma de trabajar de las empresas"
summary: "Términos clave (nube, IA agéntica, infraestructura, transformación digital, código abierto, estándar abierto), los beneficios que impulsan el cambio, los obstáculos y riesgos, y lo que distingue a Google Cloud."
---

## Escenario

Una aseguradora regional ejecuta su sistema de siniestros en un centro de datos alquilado. El contrato de alquiler del hardware vence en dieciocho meses. Cada nueva idea de producto del negocio tarda un trimestre en conseguir servidores. Un competidor acaba de lanzar una app de siniestros que liquida siniestros pequeños en un día, usando IA para leer fotos de daños en autos. El consejo hace una pregunta directa al director de TI en la revisión trimestral: "¿Renovamos el contrato del centro de datos o pasamos a la nube, y qué ganamos realmente?"

El director de TI debe responder en términos de negocio, no en especificaciones de servidores. Eso es lo que evalúa este objetivo: debe explicar por qué la nube cambia la forma de trabajar de una empresa, qué palabras se usan para ello, qué lo frena y por qué una organización podría elegir Google Cloud.

## Lo que necesita saber
### Los términos principales

- **Nube** (computación en la nube): acceso bajo demanda a recursos de computación por internet, como servidores, almacenamiento, bases de datos, redes, software y servicios de IA. Alquila capacidad a un proveedor y paga por lo que usa, en lugar de comprar y operar hardware propio.
- **Infraestructura**: la base física y virtual donde corren las aplicaciones. Centros de datos, servidores, almacenamiento, redes, energía y refrigeración. En la nube, el proveedor es dueño de la capa física y la opera, y usted la consume como servicio.
- **Transformación digital**: usar tecnología digital moderna para cambiar cómo trabaja la organización y cómo entrega valor a los clientes. Es más que mover servidores. Cambia procesos, cultura y productos. Un banco que permite abrir una cuenta desde el celular en cinco minutos transformó un proceso, no solo su hardware.
- **IA agéntica**: sistemas de IA que pueden perseguir un objetivo con cierta autonomía. Un agente puede planificar pasos, llamar herramientas y otros sistemas y actuar según los resultados, con supervisión humana. Un agente de siniestros podría leer una foto, revisar la póliza, redactar una decisión y derivar los casos especiales a un ajustador humano.
- **Código abierto (open source)**: software cuyo código fuente se publica bajo una licencia que permite a cualquiera usarlo, estudiarlo, cambiarlo y compartirlo. Kubernetes, TensorFlow y PostgreSQL son ejemplos.
- **Estándar abierto**: una especificación pública que cualquier proveedor puede implementar, como SQL, HTTP o el formato de imagen de contenedor. Los estándares abiertos permiten que productos de distintos proveedores funcionen juntos.

### Por qué las organizaciones migran: los beneficios

La guía del examen enumera los beneficios que se esperan de la nube. Apréndalos como conjunto y sea capaz de asociar cada uno con una necesidad de negocio.

| Beneficio | Qué significa para el negocio |
|---|---|
| Escalabilidad | Agregar o quitar capacidad en minutos cuando cambia la demanda, como una tormenta que triplica los siniestros |
| Rentabilidad | Pagar por uso en lugar de comprar para el pico; sin hardware ocioso |
| Agilidad y velocidad | Los equipos prueban ideas en días porque no esperan hardware |
| Flexibilidad | Elegir entre muchos servicios, regiones y modelos de precios |
| Seguridad reforzada | Usar los grandes equipos de seguridad del proveedor, el cifrado por defecto y los controles administrados |
| Alcance global y alta disponibilidad | Ejecutar cerca de los clientes en muchas regiones y sobrevivir a la pérdida de una zona |
| Información basada en datos | Reunir datos en una plataforma y analizarlos a escala, también con IA |
| Valor estratégico y enfoque | El personal dedica tiempo a productos que ven los clientes en lugar de parchear servidores |

La última fila es la que más importa a los ejecutivos. Operar un centro de datos rara vez es lo que hace especial a una aseguradora. Liquidar siniestros más rápido sí.

### Impulsores y obstáculos

Los **impulsores** son las fuerzas que empujan a una organización a cambiar. Los clientes esperan un servicio digital e inmediato. Los competidores y los nuevos actores avanzan rápido. Los volúmenes de datos crecen y la IA crea nuevas posibilidades. El hardware llega al final de su vida útil, y los contratos de alquiler y de soporte terminan.

Los **obstáculos** son lo que frena el cambio. Los más comunes son:

- Brechas de habilidades: el personal conoce la plataforma antigua y no la nueva.
- Aplicaciones heredadas difíciles de mover o cambiar.
- Cultura y miedo al cambio, incluida la preocupación por los puestos de trabajo.
- Responsabilidad poco clara sobre los costos de la nube, lo que genera facturas sorpresa.
- Preguntas de seguridad, cumplimiento y residencia de datos que nadie ha respondido aún.

### El riesgo de no adoptar la nube

No hacer nada también tiene un costo. Una organización que se queda quieta puede quedar atrás de competidores que lanzan más rápido, gastar capital en hardware que envejece, tener más dificultad para contratar personas que quieren herramientas modernas y perder las oportunidades de datos e IA que requieren computación elástica. El examen puede describir una empresa que posterga el cambio y preguntar cuál es el riesgo de negocio. La respuesta suele ser pérdida de competitividad y de agilidad, no una falla técnica.

### Diferenciadores de Google Cloud

La guía menciona varios aspectos que distinguen a Google Cloud:

- **IA líder a nivel mundial**: los modelos propios de Google, como Gemini, y décadas de investigación en IA.
- **Apertura e interoperabilidad**: soporte para código abierto (Kubernetes nació en Google), estándares abiertos y productos multicloud, para que los clientes eviten quedar atados a un proveedor.
- **AI Hypercomputer**: un sistema integrado de hardware (GPU y TPU de Google), software y modelos de consumo diseñado para cargas de IA.
- **Plataforma de datos lista para IA**: BigQuery y servicios relacionados que reúnen datos e IA.
- **Seguridad**: una infraestructura segura desde el diseño y servicios como Google Threat Intelligence y Security Command Center.
- **Red global**: la red privada de fibra de Google que conecta sus regiones y ubicaciones perimetrales.

## Cómo funciona en la práctica

El director de TI escribe un memorando de una página para el consejo. Vincule cada objetivo de negocio con un beneficio de la nube y asigne un responsable a cada obstáculo.

```text
Board memo: datacenter lease decision
Goal 1: launch a mobile claims app in 6 months
  Benefit: agility and speed (managed services, no hardware wait)
Goal 2: survive claim spikes after storms
  Benefit: scalability (scale out in minutes, scale back after)
Goal 3: use AI to assess photo claims
  Benefit: data-driven insights, Google AI models
Goal 4: stop buying hardware every 5 years
  Benefit: cost-effectiveness (pay per use, CapEx -> OpEx)
Hurdles and owners
  Skills gap        -> HR + IT: training plan, certifications
  Legacy mainframe  -> Architecture: retain for now, review in year 2
  Cost control      -> Finance: budgets and alerts from day one
  Data residency    -> Legal: confirm allowed regions
Recommendation: do not renew; migrate in phases over 18 months
```

### Hablar con cada audiencia

El mismo cambio se ve distinto para cada parte interesada. Al CFO le importan un gasto predecible y el fin de las grandes compras de hardware. Al responsable de siniestros le importa liquidar más rápido. Al CISO le importa quién puede acceder a los datos de los clientes. Un buen líder de nube explica el beneficio en los términos de cada persona. Esa es la habilidad central que verifica el examen Cloud Digital Leader.

### La transformación es más que la migración

Mover el sistema de siniestros a máquinas virtuales en Google Cloud ahorra algo de costo de hardware. No cambia la velocidad con que se liquidan los siniestros. La transformación ocurre cuando la aseguradora usa bases de datos administradas, analítica e IA para rediseñar el propio proceso de siniestros. Tenga presente la diferencia: la migración es un paso, la transformación es el resultado.

## Errores comunes

- **Tratar la transformación digital como un proyecto de hardware.** Mover servidores, por sí solo, rara vez cambia la forma en que la empresa atiende a los clientes. Vincule el cambio a un proceso o producto.
- **Confundir código abierto con estándar abierto.** El código abierto es código publicado que puede cambiar. Un estándar abierto es una especificación publicada que cualquier proveedor puede implementar.
- **Mencionar solo el costo como beneficio.** El ahorro es real, pero a menudo es menor que las ganancias en velocidad, escala e información. Los ejecutivos responden a resultados de negocio.
- **Ignorar la cultura y las habilidades.** Muchos programas de nube se estancan porque las personas no se capacitaron o no confiaron en el cambio. Planifique capacitación y comunicación.
- **Suponer que la IA agéntica significa ausencia de personas.** Los agentes actúan con cierta autonomía, pero las organizaciones mantienen personas en el circuito para supervisar y para decisiones de alto impacto.

## Enfoque del examen

- Definir nube, infraestructura, transformación digital, IA agéntica, código abierto y estándar abierto con palabras simples.
- Asociar una necesidad de negocio (picos, velocidad, clientes globales, información) con el beneficio de la nube que la atiende.
- Reconocer impulsores y obstáculos comunes y el riesgo de negocio de no adoptar la nube.
- Nombrar diferenciadores de Google Cloud como IA, apertura, AI Hypercomputer, una plataforma de datos lista para IA, seguridad y la red global.

## Resumen

- La computación en la nube es computación bajo demanda por internet, pagada por uso.
- La transformación digital cambia procesos y productos; la migración es solo un paso.
- Los beneficios incluyen escalabilidad, rentabilidad, agilidad, flexibilidad, seguridad, alcance global e información.
- Los obstáculos incluyen habilidades, sistemas heredados, cultura, responsabilidad de costos y preguntas de cumplimiento.
- No cambiar tiene su propio riesgo: quedar atrás de la competencia.
- Google Cloud se destaca por IA, apertura, AI Hypercomputer, su plataforma de datos, seguridad y su red.
