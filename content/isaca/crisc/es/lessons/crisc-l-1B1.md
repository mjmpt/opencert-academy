---
id: crisc-l-1B1
exam: crisc
lang: es
title: "Cómo la gestión de riesgos empresariales convierte hallazgos de TI en una visión para el consejo"
summary: "Explica qué aporta la gestión de riesgos empresariales al trabajo técnico de riesgos, cómo las entradas de riesgo de sistemas y de negocio se consolidan en un registro empresarial y cómo mantener la cartera vinculada a los objetivos de la misión."
review:
  expert: { by: "Hermes Spanish technical review AI", date: "2027-01-01" }
  second: { by: "Hermes Spanish editorial review AI", date: "2027-01-01" }
status: published
---
:::brief El comité de riesgos del consejo de Meridian Health formula una pregunta

Meridian Health Partners gestiona tres hospitales y un servicio de atención virtual en crecimiento. El comité de riesgos del consejo recibe cada trimestre un registro de 60 páginas con vulnerabilidades técnicas y ha dejado de leerlo. El presidente formula una pregunta directa: ¿cuáles de estos asuntos podrían detener el plan de tres años para trasladar la mitad de la atención ambulatoria al entorno en línea? El director de seguridad de la información tiene puntuaciones, responsables y fechas de remediación, pero ninguna respuesta en términos de negocio. Se pide al equipo de riesgos que reconstruya los informes para que el comité pueda comparar el riesgo cibernético con el riesgo financiero y clínico en la misma página.

:::

## Por qué un registro técnico no es una visión empresarial

El registro de Meridian no está vacío ni es descuidado. Cada entrada tiene una puntuación de gravedad, un nombre de sistema y una fecha objetivo. El problema es que la lista responde a una pregunta que el consejo no formuló. Un consejo no necesita saber que un servidor no recibió una ventana de parches. Necesita saber si la meta de atención virtual se cumplirá, qué podría impedirlo y qué decisión se le pide tomar.

La gestión de riesgos empresariales (ERM) es el conjunto de métodos y procesos que una organización utiliza para gestionar los riesgos de su misión. Esa definición fija la prueba. Una entrada de riesgo se gana su lugar en la visión empresarial cuando alguien puede rastrearla hasta un objetivo de misión, un compromiso o una dependencia que importa en la cúpula de la organización. Una entrada que no logra esa trazabilidad puede seguir importando a un ingeniero, pero todavía no es un riesgo empresarial.

NIST IR 8286 plantea el mismo punto desde el lado de la ciberseguridad. Sostiene que las empresas deben asegurar que el riesgo de ciberseguridad reciba la atención adecuada dentro de sus programas de gestión de riesgos empresariales, y se centra en el uso de registros de riesgos para exponer ese riesgo. El informe también explica por qué las medidas de riesgo registradas a nivel de sistema y de organización deben consolidarse en el nivel empresarial más amplio. Sin esa consolidación, el consejo ve síntomas técnicos mientras los riesgos empresariales que crean permanecen invisibles.

## El camino de un hallazgo de sistema a una entrada empresarial

La traducción de un hallazgo a una entrada de riesgo empresarial es una secuencia, no un cambio de nombre. El equipo de riesgos de Meridian utiliza cinco pasos para cada entrada candidata.

1. Formule el hallazgo en términos sencillos: un servidor de imágenes sin soporte no tiene parches del proveedor y está en el mismo segmento de red que el portal de pacientes.
2. Describa el evento y su consecuencia: un atacante explota el servidor y llega a los registros de citas, lo que retrasa el lanzamiento de la atención virtual y activa un informe regulatorio.
3. Nombre el objetivo o compromiso en riesgo: la meta de atención en línea, la fecha de lanzamiento y la promesa de protección de registros de pacientes.
4. Estime la probabilidad y el impacto en el lenguaje de riesgo de la organización, luego registre el responsable y los controles existentes.
5. Decida qué debe hacer la empresa: financiar el tratamiento, aceptar la exposición dentro de la tolerancia o pedir más evidencia.

La tabla siguiente muestra cómo dos hallazgos brutos del registro de Meridian cambian cuando pasan por esa secuencia.

| Hallazgo bruto | Declaración de riesgo empresarial | Objetivo en riesgo | Responsable | Decisión solicitada |
|---|---|---|---|---|
| 42 servidores sin parches en el clúster de imágenes | Un servidor de imágenes comprometido podría exponer registros de pacientes y retrasar el lanzamiento de la atención en línea | Lanzamiento de atención virtual en nueve meses; protección de datos de pacientes | Director médico de información | Financiar una red aislada de imágenes y un plan de reemplazo |
| Una región de nube aloja el portal y el servicio de programación de citas | Una interrupción regional de la nube podría detener las citas y las visitas virtuales durante dos días | Compromiso de continuidad del servicio; fecha de lanzamiento | Director de operaciones | Aprobar una segunda región y una conmutación por error probada |

Observe que ninguna de las dos filas es una copia del hallazgo. Cada una nombra una consecuencia, un objetivo, un responsable y una opción. Eso es lo que hace utilizable la entrada en una discusión del consejo.

## Qué aporta la ERM que una herramienta no puede

Un error común es tratar la ERM como una compra de software. Una plataforma puede almacenar entradas, calcular puntuaciones y producir gráficos. No puede decidir qué objetivo amenaza un riesgo, resolver dos calificaciones en conflicto ni obligar a un responsable de negocio a aceptar una compensación. Esos son actos de gobernanza.

NIST IR 8286A añade detalle práctico a este trabajo. Complementa el informe principal con orientación sobre identificación y análisis, y describe cómo se pueden documentar escenarios basados en el impacto potencial de amenazas y vulnerabilidades sobre los activos empresariales. También muestra cómo la tolerancia al riesgo y el apetito de riesgo dan forma a los métodos usados para determinar el riesgo. En el caso de Meridian, eso significa que el equipo de riesgos no puntúa cada hallazgo con una única matriz genérica. Utiliza los objetivos y umbrales de tolerancia que el consejo ya fijó y luego estima cómo cada escenario los mueve.

La ERM también da a la organización un solo vocabulario. Finanzas habla de pérdida esperada y capital. Operaciones clínicas habla de seguridad del paciente e interrupción del servicio. Seguridad habla de confidencialidad, integridad y disponibilidad. La visión empresarial traduce las tres a una estructura común: qué puede ocurrir, qué probabilidad tiene, qué afectaría, quién es responsable de la respuesta y qué queda después de la respuesta. Esa estructura permite al comité comparar un escenario de ransomware con una escasez de suministros o una sanción regulatoria sin pretender que los números sean idénticos.

## Ejemplo trabajado: consolidar tres registros en uno

Meridian tiene tres registros: uno del equipo de seguridad, uno de operaciones hospitalarias y uno del programa de atención virtual. Cada uno usa una escala de probabilidad e impacto de cinco puntos. Se pide al equipo de riesgos producir un registro empresarial para el consejo. Empieza con la tabla siguiente.

| Registro de origen | Entradas | Entradas de calificación alta | Dependencia duplicada o compartida |
|---|---|---|---|
| Seguridad | 38 | 9 | El servidor de imágenes sin soporte aparece en dos registros |
| Operaciones hospitalarias | 22 | 5 | La interrupción regional de la nube aparece en los tres |
| Programa de atención virtual | 17 | 6 | El proveedor de identidad compartido aparece en cuatro entradas altas |
| Combinado | 77 | 20 | 7 entradas altas dependen del mismo proveedor de identidad |

Una suma simple diría al consejo que Meridian tiene 20 riesgos altos. Ese número es cierto en un sentido estrecho e inútil para una decisión. El equipo elimina dos duplicados exactos y luego agrupa las entradas restantes por el objetivo que amenazan. Descubre que siete de las entradas altas dependen de un proveedor de identidad y tres dependen de una región de nube. El registro empresarial muestra ahora dos concentraciones que ningún registro individual podía ver.

El equipo también evita sumar puntuaciones ordinales. Una puntuación de 16 en un registro y 12 en otro no producen una exposición de 28. Las puntuaciones ordenan entradas dentro de una escala; no se comportan como dinero. Para el consejo, el equipo informa recuentos, movimiento y concentraciones, y reserva cualquier estimación monetaria para escenarios donde existe un rango de pérdida defendible. Esa moderación mantiene honesta la discusión.

El resultado es un registro más corto, con menos filas y más decisiones. El consejo ve la concentración de identidad, acepta financiar una segunda ruta de autenticación y pide al programa de atención virtual informar el resultado de la prueba de conmutación por error en la próxima reunión. El servidor de imágenes permanece en el registro con un plan de reemplazo financiado y un responsable nombrado.

## El ritmo operativo y quién decide

Un proceso de ERM necesita un ritmo, no solo un informe anual. En Meridian, los responsables de negocio actualizan sus entradas de riesgo cuando cambia un objetivo o ocurre un evento material. El equipo de riesgos valida los datos, busca duplicados y supuestos obsoletos, y prepara la visión agregada. El comité de riesgos empresariales revisa la cartera cada trimestre y recomienda tratamiento cuando la exposición supera la tolerancia. El consejo aprueba el apetito, recibe el perfil y exige cuentas a los responsables.

NIST SP 800-39 describe la gestión del riesgo de seguridad de la información como un programa integrado y de toda la organización para gestionar el riesgo de seguridad de la información. También sitúa ese programa como complementario de un esfuerzo de ERM más amplio, no como su reemplazo. Esa relación importa. El equipo de seguridad aporta escenarios, evidencia y estado de controles. La función de ERM aporta la visión de cartera y la conexión con los objetivos empresariales. Ninguna puede hacer bien el trabajo de la otra.

Un comité de riesgos que solo revisa una lista no está gobernando. Debe ver las principales exposiciones frente a los objetivos, el movimiento desde la última revisión, las concentraciones, los riesgos aceptados que superan los límites delegados y las decisiones solicitadas. Si una reunión no produce ninguna decisión, el informe sigue describiendo el pasado.

## Modos de fallo que convierten la ERM en papeleo

El primer fallo es contar en vez de comparar. Un registro con 400 entradas y sin prioridades consume atención sin mejorar una decisión. La corrección es clasificar por consecuencia para los objetivos y por concentración, no por el número de hallazgos detrás de una entrada.

El segundo fallo es un único responsable para todo. Cuando el director de riesgos figura como responsable de cada riesgo cibernético, los líderes de negocio dejan de sentirse responsables del resultado. La propiedad del riesgo pertenece a la persona con autoridad sobre la actividad que crea la exposición. El equipo de riesgos coordina y cuestiona; no absorbe cada decisión.

El tercer fallo es un vínculo obsoleto. Los objetivos cambian, las adquisiciones se cierran y los reguladores emiten nuevas normas. Un registro construido con las metas del año pasado sigue informando las amenazas del año pasado. El equipo de Meridian comprueba cada trimestre si cada entrada principal sigue apuntando a un objetivo vigente. Las entradas que ya no conectan se cierran o se trasladan a un registro operativo de nivel inferior.

El cuarto fallo es mezclar la pregunta. El riesgo inherente, el riesgo residual, el estado de controles y el avance de remediación son medidas distintas. Ponerlas en una sola puntuación oculta qué parte de la exposición se está gestionando realmente. Manténgalas en columnas separadas e indique cuál está mirando el comité.

:::warning Un registro que crece más rápido que sus decisiones

Si su registro empresarial añade más entradas cada trimestre mientras el número de decisiones permanece igual, el proceso está acumulando trabajo en vez de reducir riesgo. Fije una regla de revisión: cada entrada principal debe nombrar un objetivo, un responsable y una decisión o acción de monitoreo. Las entradas que no pueden aportar las tres se trasladan al registro operativo hasta que alguien pueda hacer la conexión.

:::

:::exam-lens Explicar qué aporta la gestión de riesgos empresariales

La gestión de riesgos empresariales aporta una visión de cartera, y explicar esa contribución significa separarla de tres vecinos cercanos: una lista técnica de vulnerabilidades, una herramienta de gestión de riesgos y un departamento central de riesgos que es dueño de todo. Un escenario puede describir un consejo que no logra conectar los hallazgos cibernéticos con los objetivos de negocio, o un registro que tiene puntuaciones pero ninguna visión empresarial. La acción correcta es consolidar el riesgo desde los niveles de sistema y de negocio, vincular las entradas a los objetivos de misión y agregarlas en una cartera que apoye una decisión. Las confusiones comunes incluyen tratar la ERM como una plataforma de software, tratar la agregación como suma de puntuaciones y suponer que la función de riesgos debe quitar la propiedad a los responsables de negocio. La función de riesgos aporta estructura, cuestionamiento y la visión de cartera; el responsable de negocio conserva el riesgo.

:::

## De vuelta al comité de Meridian

En la siguiente reunión el equipo de riesgos tiene una visión de cartera de dos páginas. Muestra la meta de atención en línea, los cuatro escenarios que podrían retrasarla, las dos concentraciones detrás de la mitad de las calificaciones altas y tres decisiones solicitadas: financiar la segunda ruta de autenticación, aprobar la segunda región de nube y aceptar un riesgo temporal de imágenes con un plan de reemplazo con fecha.

El presidente obtiene la respuesta a la pregunta que inició el trabajo. El comité puede ahora comparar la exposición cibernética con los riesgos clínicos y financieros en la misma página, porque cada entrada nombra el objetivo que amenaza y la decisión que necesita. El registro técnico sigue existiendo. Simplemente ha dejado de ser lo único que ve el consejo.
