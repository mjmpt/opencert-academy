---
id: itil-l-4.4
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-4.4]
lang: es
title: "Términos y actividades de la cadena de valor"
summary: "Explicar los términos de la cadena de valor y las actividades que transforman la demanda en valor."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["ITIL Value System", "value chain activities"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["The ITIL Value System and its role in translating opportunity and demand into value", "The four dimensions shaping digital product and service management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Colapso de capacidad en una red de paquetería
Una empresa nacional de paquetería incumple de forma reiterada sus promesas de entrega vespertina. Los equipos comerciales venden mejoras urgentes al día siguiente tras la hora límite sin comprobar la carga del centro de clasificación, los depósitos regionales absorben el desbordamiento de manera informal con horas extra costosas y finanzas no logra identificar dónde se fuga el margen. Cada departamento defiende sus propios números locales, pero el cliente percibe una única promesa rota. Mapear la **cadena de valor** y sus **flujos de valor** deja al descubierto dónde fallan realmente las señales de demanda, los traspasos entre actividades y los bucles de retroalimentación.
:::

## Cadena de valor frente a flujo de valor: conocer la distinción exacta

Las preguntas de examen evalúan con frecuencia la diferencia entre la **cadena de valor** a nivel de sistema y un **flujo de valor** operativo específico:

| Concepto | Alcance | Definición | Ejemplo en la red de paquetería |
|---|---|---|---|
| **Cadena de valor** | Modelo operativo (nivel de sistema) | El conjunto conectado de actividades centrales (**Planificar**, **Mejorar**, **Implicar**, **Diseñar y realizar la transición**, **Obtener o construir**, **Entregar y dar soporte**) que juntas convierten la demanda y oportunidad en productos, servicios y valor | El modelo operativo completo del transportista que vincula la captación comercial, la planificación de capacidad, la entrega por clasificación y transporte, y la mejora del servicio |
| **Flujo de valor** | Ruta específica de demanda (nivel de flujo) | Un recorrido concreto de extremo a extremo compuesto por una combinación específica de actividades de la cadena de valor y prácticas para **un tipo particular de demanda** | Tres rutas distintas: *Flujo de paquetería estándar*, *Flujo de mejora prioritaria vespertina* y *Flujo de devoluciones por daños* |

Recuerde la regla práctica: **las cuestiones de coherencia sistémica pertenecen al nivel de la cadena de valor; las cuestiones de demora de flujo, colas y traspasos pertenecen al nivel del flujo de valor**.

## Conectar actividades mediante criterios de entrada, criterios de salida y retroalimentación

Las actividades de la cadena de valor no operan en una secuencia fija rígida ni tampoco de forma aislada. Cada actividad recibe **entradas** (demanda, restricciones, recursos, salidas de socios, retroalimentación) y produce **salidas** para actividades posteriores o consumidores.

La mayoría de los fallos operativos se sitúan **en la frontera entre actividades**, no dentro de un único equipo:
- **Implicar** debe pasar promesas al cliente claras y verificadas en capacidad hacia **Planificar** y **Entregar y dar soporte**. Cuando ventas comercializa mejoras vespertinas sin consultar los topes de clasificación del depósito, la frontera de traspaso falla.
- **Diseñar y realizar la transición** debe entregar procedimientos probados y listos para soporte a **Entregar y dar soporte**.
- **Entregar y dar soporte** debe devolver tasas reales de excepciones, costes de horas extra y quejas de consumidores hacia **Mejorar** e **Implicar** para que las promesas comerciales sigan siendo honestas.

Definir **criterios de entrada y salida** explícitos en cada frontera entre actividades impide que los equipos trasladen aguas abajo compromisos incompletos o imposibles ocultando el daño en horas extra informales de depósito.

Observe cómo interactúan las seis actividades de la cadena de valor de ITIL cuando la red de paquetería procesa una sola demanda de **mejora prioritaria vespertina**:
1. **Implicar**: ventas o el portal de reservas capta la solicitud de mejora del cliente, consulta la capacidad viva del centro de clasificación y confirma una hora límite honesta de entrega.
2. **Planificar**: los planificadores de red asignan franjas nocturnas de clasificación y oleadas de furgonetas de reparto según las previsiones regionales de volumen y la plantilla estacional.
3. **Diseñar y realizar la transición**: los ingenieros de operaciones actualizan las reglas de enrutamiento de los escáneres portátiles y verifican los procedimientos del personal de depósito antes de activar las mejoras de temporada alta.
4. **Obtener o construir**: ingeniería configura la API de capacidad en tiempo real entre el portal de ventas y los controladores de clasificación, o contrata furgonetas de refuerzo.
5. **Entregar y dar soporte**: los depósitos clasifican los paquetes, los repartidores completan las entregas vespertinas y atención al cliente resuelve en vivo las excepciones de reentrega.
6. **Mejorar**: cada promesa vespertina incumplida, turno de horas extra y error de escáner regresa semanalmente hacia **Planificar** e **Implicar** para ajustar horas límite y capacidades antes del pico de la semana siguiente.

Advierta que un **flujo de valor** no recorre ciegamente las seis casillas cada vez: un envío estándar ordinario fluye principalmente por **Implicar** y **Entregar y dar soporte**, mientras que una reclamación por artículo dañado combina **Entregar y dar soporte**, **Mejorar** y reglas de compensación con socios.

```text
Auditoría de traspasos en la cadena de valor de paquetería:
- Señal de entrada: mejoras de prioridad vespertina vendidas por zona postal
- Límite débil: Engage (promesa de ventas) -> Deliver (límite de capacidad de clasificación del depósito)
- Coste oculto: horas extra informales por la tarde y redireccionamiento manual de mensajeros
- Corrección del límite: comprobación en directo de capacidad del centro como criterio de salida obligatorio antes de confirmar la hora límite
- Resultado de feedback: tasa real de entregas a tiempo y coste de excepciones devueltos semanalmente a Engage y Plan
```

### Reparar la frontera rota sin generar culpas entre departamentos

Para comprobar que la reparación de la frontera entre **Implicar** y **Entregar y dar soporte** funciona en la operación en vivo, el responsable de la red de paquetería audita semanalmente tres métricas concretas:
- **Tasa de rechazo en frontera**: frecuencia con que el portal de ventas bloqueó automáticamente las mejoras vespertinas tardías en cuanto un centro regional alcanzó el 95 % de capacidad, sustituyendo las reasignaciones manuales de urgencia tras el cierre.
- **Horas extra ocultas**: si las horas extra nocturnas de depósito descendieron junto con las llamadas manuales de reenvío, demostrando que la fuga de coste se cerró de verdad en lugar de desplazarse al presupuesto de otro turno.
- **Exactitud de promesa de extremo a extremo**: porcentaje de mejoras prioritarias vespertinas entregadas dentro de la ventana prometida al cliente, revisado conjuntamente cada lunes por la mañana por los responsables comerciales y los jefes de depósito.

Cuando las promesas comerciales respetan la capacidad real de los centros y las excepciones de entrega regresan directamente a Implicar y Planificar, la fuga de margen se detiene en todo el flujo de valor.

### Comparar los tres flujos de valor distintos de la empresa de paquetería

Observe por qué una misma cadena de valor sostiene múltiples flujos de valor con velocidades, controles y bucles de retroalimentación diferentes:
- **Flujo de paquetería estándar**: clasificación automatizada de alto volumen y rutas del día hábil siguiente gobernadas por topes de capacidad estándar y salidas por lotes.
- **Flujo de mejora prioritaria vespertina**: validación estricta de hora límite entre **Implicar** y **Entregar y dar soporte**, comprobación en vivo de carga en furgonetas antes de confirmar el pedido y clasificación prioritaria en el centro.
- **Flujo de devoluciones por daños**: admisión de logística inversa, captura de evidencia fotográfica, comprobación de responsabilidad del socio y abono rápido al cliente canalizado hacia **Mejorar** para corregir fallos de embalaje.

Tratar los tres flujos como una única cola operativa indiferenciada ralentiza la paquetería estándar con comprobaciones manuales o deja desprotegidas las mejoras prioritarias durante los picos vespertinos.

### Diferenciar opciones similares del examen en itil-4.4

Las preguntas sobre términos y actividades de la cadena de valor evalúan la precisión estructural y el enfoque en fronteras:
- Distinga la **cadena de valor** (el conjunto a nivel de sistema de seis actividades interconectadas: Planificar, Mejorar, Implicar, Diseñar y realizar la transición, Obtener o construir, Entregar y dar soporte) de un **flujo de valor** (un recorrido específico de extremo a extremo desencadenado por un tipo concreto de demanda).
- Descarte respuestas que afirmen que las seis actividades de la cadena de valor deben ejecutarse en cascada secuencial fija para cada petición, o que acelerar a un equipo aislado mejora automáticamente los resultados del cliente.
- Prefiera respuestas que examinen **entradas, salidas, criterios de entrada y salida, trabajo compensatorio oculto y bucles de retroalimentación** en las fronteras de traspaso entre actividades.

:::predict Anticipe antes de comprobar: el centro de clasificación del transportista adquiere escáneres de códigos de barras más rápidos que aumentan un 25 % la velocidad de clasificación, pero la entrega puntual al día siguiente no mejora porque ventas sigue sobrevendiendo furgonetas tras el corte de las 18:00. ¿Qué principio de la cadena de valor explica por qué fracasó la rapidez local?
**Optimizar un eslabón aislado de actividad no puede mejorar el valor de extremo a extremo cuando domina una restricción posterior o un traspaso roto.** Los cambios en la cadena de valor deben juzgarse por el resultado final para el consumidor y su impacto aguas abajo, no por la velocidad departamental aislada.
:::

:::warning Antipatrones de la cadena de valor y los flujos de valor
- **Mapear casillas del organigrama en lugar del flujo integral**: los diagramas departamentales ocultan exactamente los traspasos donde se acumulan esperas y retrabajo.
- **Ignorar el trabajo compensatorio informal**: las horas extra fuera de registro y los incendios manuales ocultan el verdadero coste de la actividad.
- **Confundir la cadena de valor con un único flujo de valor**: múltiples flujos distintos (estándar, prioritario, devoluciones) recorren la misma cadena de valor con velocidades y controles diferentes.
- **Perder las salidas de retroalimentación**: sin devolver las excepciones de entrega hacia Implicar y Planificar, las promesas comerciales repiten la misma sobrecarga cada temporada alta.
:::

:::exam-lens Puntos de decisión del objetivo itil-4.4 sobre la cadena de valor de ITIL Foundation (Version 5)
- Distinga la **cadena de valor** (actividades operativas conectadas a nivel de sistema) de un **flujo de valor** (una ruta específica de extremo a extremo para un tipo definido de demanda).
- Trace la demanda de extremo a extremo a través de **entradas -> actividades -> traspasos -> salidas -> retroalimentación**, incluido el coste informal oculto de las excepciones.
- Diagnostique los fallos recurrentes en fronteras comprobando qué **criterios de entrada y salida** faltan entre actividades, en lugar de culpar solo al último equipo de la línea.
:::
