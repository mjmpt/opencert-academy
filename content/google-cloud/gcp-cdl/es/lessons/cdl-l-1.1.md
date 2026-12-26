---
id: cdl-l-1.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-1.1]
lang: es
title: "Por qué la nube cambia la forma de trabajar de las empresas"
summary: "Términos clave (nube, IA agéntica, infraestructura, transformación digital, código abierto, estándar abierto), los beneficios que impulsan el cambio, los obstáculos y riesgos, y lo que distingue a Google Cloud."
origin: ai-draft
sources:
  - url: https://cloud.google.com/learn/what-is-cloud-computing
    title: "What is cloud computing? (Google Cloud)"
    checked: 2026-11-24
    expect: ["cloud computing"]
  - url: https://cloud.google.com/learn/what-is-digital-transformation
    title: "What is digital transformation? (Google Cloud)"
    checked: 2026-11-24
    expect: ["digital transformation"]
  - url: https://cloud.google.com/discover/what-is-agentic-ai
    title: "What is agentic AI? (Google Cloud)"
    checked: 2026-11-24
    expect: ["agentic AI"]
  - url: https://services.google.com/fh/files/misc/cloud_digital_leader_exam_guide_english.pdf
    title: "Cloud Digital Leader certification exam guide (Google Cloud, launched 2026-08-12)"
    checked: 2026-11-24
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Ticket de junta directiva: renovar el centro de datos o modernizar
Una aseguradora regional opera su sistema principal de reclamos dentro de un centro de datos de colocación arrendado cuyo contrato de hardware vence en dieciocho meses. Cada nueva función digital solicitada por los equipos de producto espera casi un trimestre entero para la compra y el cableado de servidores. Mientras tanto, una aseguradora competidora lanzó una aplicación móvil de reclamos que resuelve choques menores en un día analizando fotografías con IA. En la revisión trimestral, la junta directiva le pregunta directamente al director de TI: "Renovamos el arrendamiento del centro de datos o migramos a la nube, y qué valor de negocio medible obtenemos?"
:::

## Vocabulario fundamental para líderes de nube orientados al negocio

Responder preguntas ejecutivas con claridad exige vocabulario de negocio en lugar de especificaciones crudas de servidores:

- **Cloud computing (computación en la nube)**: acceso bajo demanda a recursos informáticos (servidores, almacenamiento, bases de datos, redes, analítica y servicios de IA) entregados por internet y facturados por consumo en lugar de comprarse con años de anticipación.
- **Infraestructura**: la base física y virtual que sostiene las aplicaciones, abarcando centros de datos, servidores, arreglos de almacenamiento, refrigeración, energía y redes de fibra. En la nube, el proveedor posee y mantiene el hardware físico mientras los clientes consumen capacidad como servicio.
- **Transformación digital**: aplicar tecnología digital moderna para rediseñar procesos empresariales, cultura organizacional y productos para el cliente. Mover una máquina virtual antigua a una región en la nube es migración; rediseñar la recepción de reclamos para que los asegurados reciban pagos verificados por foto en minutos es transformación digital.
- **IA agéntica (agentic AI)**: sistemas de IA capaces de perseguir objetivos de varios pasos con autonomía acotada. Un agente planifica pasos, invoca herramientas y APIs empresariales aprobadas, evalúa respuestas y escala los casos ambiguos al personal humano para su revisión.
- **Código abierto (open source)**: software cuyo código fuente se publica bajo una licencia que permite a cualquiera inspeccionarlo, usarlo, modificarlo y redistribuirlo (como Kubernetes, PostgreSQL y TensorFlow).
- **Estándar abierto (open standard)**: una especificación técnica documentada públicamente que cualquier fabricante puede implementar para que sistemas independientes interoperen con claridad (como SQL, HTTP y las imágenes de contenedores OCI).

## Beneficios de negocio, impulsores y obstáculos reales de adopción

Las organizaciones migran cuando convergen **impulsores de negocio** concretos: los clientes esperan experiencias móviles instantáneas, los competidores ágiles publican funciones cada semana, los volúmenes de datos superan los arreglos heredados, la IA abre modelos de servicio nuevos o los contratos de hardware llegan al final de su vida útil.

| Beneficio de la nube | Resultado concreto de negocio |
|---|---|
| Escalabilidad | Ampliar capacidad de cómputo en minutos cuando una tormenta dispara los reclamos, y reducirla después |
| Rentabilidad | Pagar únicamente por la capacidad consumida en lugar de mantener hardware ocioso once meses al año |
| Agilidad y velocidad | Probar pilotos de nuevos productos en días sin esperar cotizaciones ni envíos de hardware |
| Flexibilidad | Elegir entre diversas regiones, servicios administrados, motores open source y modelos de compromiso |
| Seguridad mejorada | Aprovechar equipos dedicados de seguridad en la nube, cifrado por defecto y controles administrados |
| Alcance global y alta disponibilidad | Desplegar cerca de los clientes en todo el mundo y sobrevivir a fallos aislados de centros de datos |
| Perspectivas basadas en datos | Consolidar registros en silos dentro de plataformas unificadas de analítica e IA a escala empresarial |
| Valor estratégico y enfoque | Redirigir al personal de TI hacia innovación para el cliente en lugar de instalar servidores y cambiar discos |

Ese último beneficio pesa más en las salas de juntas. Los asegurados rara vez eligen a una aseguradora porque mantiene bastidores ordenados; la eligen porque resuelve reclamos con rapidez, precisión y transparencia.

Al mismo tiempo, los líderes realistas anticipan **obstáculos de adopción** antes de migrar la primera carga de trabajo:

- **Brechas de habilidades**: el personal actual domina virtualización tradicional y almacenamiento local, pero no IAM en la nube, IaC ni servicios administrados.
- **Acoplamiento de aplicaciones heredadas**: los mainframes o sistemas antiguos fuertemente acoplados resisten migraciones simples lift-and-shift.
- **Cultura y ansiedad por el rol**: los equipos dudan cuando sus responsabilidades pasan de mantener hardware a gobernar plataformas automatizadas.
- **Ambigüedad en la propiedad de costos**: sin presupuestos claros, etiquetas ni alertas de facturación, los equipos descentralizados generan facturas sorpresa.
- **Dudas de seguridad, cumplimiento y residencia**: los responsables legales y de auditoría necesitan respuestas verificadas sobre cifrado, límites de acceso y ubicación regional de los datos.

Ignorar la adopción en la nube también conlleva un **costo de oportunidad**. Postergar la modernización inmoviliza capital en servidores que se deprecian, frena los ciclos de entrega frente a competidores nativos de la nube, dificulta contratar talento moderno y bloquea iniciativas de IA que requieren cómputo elástico.

:::predict La junta argumenta que "mover las VMs de reclamos a Google Cloud completa la transformación digital". Cómo debe responder usted?
Aclare que **la migración es un paso, mientras que la transformación es el resultado de negocio**. Rehospedar VMs idénticas cambia al propietario del centro de datos, pero la velocidad de liquidación de reclamos apenas mejora hasta que el equipo adopta bases de datos administradas, APIs orientadas a eventos, analítica unificada y flujos asistidos por IA que rediseñan la experiencia del cliente.
:::

## Qué diferencia a Google Cloud para la adopción empresarial

Cuando los ejecutivos comparan grandes proveedores, la guía del examen Cloud Digital Leader destaca seis diferenciadores clave de Google Cloud:

- **Innovación empresarial en IA**: modelos de frontera propios (como Gemini) basados en décadas de investigación fundamental, junto con plataformas flexibles de desarrollo y fundamentación empresarial (grounding).
- **Apertura e interoperabilidad**: profundo compromiso con el código abierto (Google creó originalmente Kubernetes), los estándares abiertos y las herramientas híbridas o multicloud que reducen el riesgo de dependencia de un solo fabricante.
- **AI Hypercomputer**: arquitectura integrada de supercómputo que combina TPUs propias, GPUs de alto rendimiento, pilas de software optimizadas y modelos de consumo flexibles para entrenamiento e inferencia a escala.
- **Plataforma de datos lista para IA**: BigQuery y servicios unificados de gobernanza que conectan datos por lotes, streaming y no estructurados directamente con analítica y modelos de IA.
- **Infraestructura segura desde el diseño**: chips de seguridad propios, cifrado por defecto, Google Threat Intelligence y Security Command Center protegiendo cargas en cada capa.
- **Red privada global de fibra**: una de las redes privadas más grandes del mundo conectando regiones y ubicaciones perimetrales para lograr baja latencia y rendimiento constante.

## Redactar el memorando de decisión para cada parte interesada

Un buen líder de nube traduce el mismo plan de modernización a las métricas exactas que cada ejecutivo gestiona:

```text
Nota para la junta: decisión sobre el arrendamiento del centro de datos (plan gradual de 18 meses)

Objetivo 1: Lanzar la app móvil de reclamaciones con fotos en 6 meses
  Beneficio de la nube: agilidad y rapidez (servicios administrados, sin espera por hardware)
Objetivo 2: Absorber sin problemas los picos repentinos de reclamaciones tras una tormenta
  Beneficio de la nube: escalabilidad (escalado automático elástico, reducción al terminar el evento)
Objetivo 3: Automatizar la clasificación de daños con revisión humana
  Beneficio de la nube: información basada en datos y modelos de IA de Google Cloud
Objetivo 4: Eliminar los picos de renovación de hardware cada 5 años
  Beneficio de la nube: rentabilidad (precios por consumo, de CapEx a OpEx)

Obstáculos y responsables asignados:
  Falta de habilidades -> RR. HH. + TI: capacitación por rol y rutas de certificación
  Mainframe heredado -> Arquitectura: conservar temporalmente; reevaluar en el año 2
  Gobernanza de costos -> Finanzas + FinOps: presupuestos, etiquetas y alertas desde el día 1
  Residencia de datos -> Legal: aprobar las regiones de destino antes de copiar los datos
```

Observe cómo cada ejecutivo escucha lo que importa para su mandato: el **CFO** se enfoca en reemplazar compras de capital irregulares por gasto operativo predecible; el **director de reclamos** se enfoca en acelerar pagos; el **CISO** valora el cifrado por defecto, los registros de auditoría y el control centralizado con IAM. Anclar cada propuesta a resultados de negocio medibles (menor tiempo de resolución, mayor disponibilidad en picos, menor costo por póliza) asegura respaldo ejecutivo continuo mucho mejor que debatir especificaciones de servidores. Establezca puntos de revisión trimestrales claros para que negocio y TI sigan el avance real juntos.

:::warning Evite tratar código abierto y estándar abierto como sinónimos
**Código abierto** significa código fuente publicado con licencia para usarse, inspeccionarse y modificarse (por ejemplo, Kubernetes). Un **estándar abierto** es una especificación pública que cualquier fabricante puede implementar de forma independiente (por ejemplo, SQL o HTTP). Y recuerde que la **IA agéntica** nunca elimina la responsabilidad humana; mantenga personas en el ciclo para reclamos regulados, pagos financieros y decisiones de alto impacto.
:::

:::exam-lens Qué evalúa Cloud Digital Leader en cdl-1.1
Espere escenarios breves de negocio que le pidan definir **transformación digital**, **IA agéntica**, **open source** y **open standard**, asociar necesidades empresariales (picos de tráfico, lanzamientos lentos, datos en silos) al **beneficio de la nube** adecuado, reconocer el **riesgo de no actuar** y distinguir los **diferenciadores de Google Cloud** (AI Hypercomputer, apertura, datos e IA unificados, red global privada e infraestructura segura desde el diseño).
:::
