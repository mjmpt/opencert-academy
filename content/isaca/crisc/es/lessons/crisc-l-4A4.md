---
id: crisc-l-4A4
exam: crisc
lang: es
title: "Incorporar seguridad en cada fase del SDLC, no solo en la última"
summary: "Muestra cómo ubicar el trabajo de riesgo y control en cada fase del ciclo de vida del desarrollo de sistemas, desde requisitos comprobables y modelos de amenazas de diseño hasta evidencia de construcción, pruebas y términos de desarrollo con proveedores."
review:
  expert: { by: "Hermes Spanish technical review AI", date: "2027-01-01" }
  second: { by: "Hermes Spanish editorial review AI", date: "2027-01-01" }
status: published
---

:::brief Un portal de beneficios encuentra su falla en el lanzamiento

Una agencia pública planea lanzar un portal de solicitudes de beneficios en ocho semanas. La prueba de penetración está programada para la semana previa al lanzamiento y encuentra que un endpoint de carga de documentos acepta archivos de cualquier dominio y los almacena sin una verificación de contenido. La corrección requiere rediseñar el flujo de carga, una nueva política de almacenamiento y un segundo ciclo de pruebas. El gerente de proyecto pregunta si el hallazgo puede aceptarse como riesgo conocido y corregirse en la primera versión. El profesional de riesgo revisa el expediente del proyecto y encuentra que no se escribieron requisitos de seguridad al inicio, la revisión de diseño no tuvo un participante de seguridad y el plan de pruebas trataba la prueba de penetración como la única actividad de seguridad. La fecha de lanzamiento ahora es una decisión de riesgo y no un hecho del cronograma.

:::

## Por qué el trabajo de seguridad llega tarde

El trabajo de seguridad suele aterrizar al final porque las fases de desarrollo se tratan como una secuencia de entrega con la seguridad como paso de verificación. Los requisitos vienen del negocio, el diseño de los arquitectos, el código de los desarrolladores, y la seguridad llega en las pruebas, cuando el cambio es más costoso.

NIST SP 800-64 Revisión 2 describe los componentes de seguridad de la información del ciclo de vida del desarrollo de sistemas y explica cómo incorporar la seguridad en los procesos de desarrollo de TI. Su propósito es ayudar a las organizaciones a identificar, desarrollar y probar controles de una manera rentable y adecuada al riesgo. El trabajo de control temprano encaja en el diseño. El trabajo de control tardío es una adaptación posterior.

NIST SP 800-218 proporciona el Secure Software Development Framework (SSDF), un conjunto central de prácticas de desarrollo seguro de software de alto nivel que pueden integrarse en cada implementación del SDLC. Señala que pocos modelos abordan la seguridad del software en detalle y da a compradores y proveedores un vocabulario común para las expectativas de desarrollo seguro.

## Las fases y las preguntas de riesgo que responden

Un ciclo de vida de desarrollo genérico tiene fases: inicio o planificación, requisitos, diseño, construcción, pruebas, despliegue y operación con eventual retiro. Distintas metodologías las nombran de otra manera y las superponen, sobre todo en la entrega ágil. Las preguntas de riesgo se mantienen estables. La tabla siguiente asigna a cada fase la pregunta que un profesional de riesgo debería poder responder.

| Fase | Pregunta de riesgo | Evidencia que se espera |
|---|---|---|
| Inicio | ¿El proyecto cambia el perfil de riesgo y quién es dueño del riesgo? | Caso de negocio con sección de riesgo, responsable de riesgo designado |
| Requisitos | ¿Qué requisitos de seguridad, privacidad y regulatorios aplican? | Requisitos de control con fuente y criterios de aceptación |
| Diseño | ¿Qué puede salir mal en este diseño y qué controles lo abordan? | Modelo de amenazas, revisión de arquitectura, flujo de datos |
| Construcción | ¿Se siguen prácticas de codificación segura y de dependencias? | Revisión de código, escaneo de dependencias, registros de construcción |
| Pruebas | ¿Los controles funcionan como se diseñaron? | Casos de prueba, prueba de penetración, cierre de defectos |
| Despliegue | ¿La versión está autorizada y puede revertirse? | Aprobación, plan de reversión, línea base de configuración |
| Operación y retiro | ¿El sistema se monitorea y los datos se eliminan de forma segura? | Monitoreo, registro de parches, evidencia de saneamiento |

## Los requisitos llevan el riesgo hacia adelante

Un requisito de seguridad que no puede probarse es un deseo. Los buenos requisitos nombran el control, el activo o dato que protege, el criterio de aceptación y el responsable. "El portal debe ser seguro" falla las cuatro pruebas. "Los documentos cargados deben limitarse a tipos de archivo aprobados, escanearse antes de almacenarse y conservarse durante siete años" puede diseñarse, construirse, probarse y auditarse.

Dos fuentes son fáciles de pasar por alto. Los datos que el sistema almacenará traen obligaciones que pueden estar fuera del equipo de seguridad. El contrato o la regulación trae términos de certificación, notificación de brechas o retención. Estos requisitos pertenecen al backlog del proyecto, no a una carpeta revisada después del lanzamiento.

## El diseño es donde está el apalancamiento

Un modelo de amenazas en la fase de diseño es más barato que una prueba de penetración al final. El equipo enumera los activos, los puntos de entrada, los límites de confianza y las acciones de amenaza plausibles, y luego elige controles. El resultado puede ser un documento breve y un diagrama. El valor es que obliga a tomar una decisión mientras el diseño aún puede cambiar.

NIST SP 800-64 ubica los roles y responsabilidades de seguridad dentro del proceso de desarrollo. El profesional de riesgo debe confirmar que alguien con autoridad revisó el diseño, que la revisión cubrió los flujos de datos y los límites de confianza, y que las decisiones están registradas. Una revisión sin registro de decisiones es una reunión, no evidencia.

## Construcción y pruebas: la verificación tiene dos significados

La verificación pregunta si el sistema se construyó según su especificación. La validación pregunta si la especificación satisface la necesidad. Ambas importan y fallan de maneras distintas. Un portal puede pasar cada caso de prueba y aun así exponer datos porque los requisitos nunca abordaron el control de acceso. Esa es una falla de validación, no una falla de codificación.

Las prácticas de construcción segura incluyen revisión de código, gestión de dependencias, configuración segura y protección de la canalización de construcción. NIST SP 800-218 las trata como prácticas que pueden integrarse en cualquier modelo de desarrollo que use el equipo. En equipos ágiles, pasan a formar parte de la definición de terminado: ninguna historia está completa hasta que pasan los criterios de aceptación de seguridad.

Las pruebas deben corresponder al riesgo. Un servicio de pagos expuesto al público necesita una prueba de penetración y pruebas de controles. Una herramienta interna de informes puede necesitar verificaciones de configuración y revisión de accesos. El plan de pruebas debe indicar qué riesgo aborda cada prueba y cómo se ve un resultado aprobado.

## Adquisición y desarrollo por proveedores

Las organizaciones compran más software del que construyen. Las mismas preguntas de desarrollo aplican a un proveedor: cómo desarrolla, prueba y aplica parches al producto el proveedor, qué evidencia de aseguramiento proporciona y qué ocurre cuando se encuentra una vulnerabilidad. NIST SP 800-218 señala que un vocabulario común de desarrollo seguro ayuda a los compradores a comunicar expectativas a los proveedores.

Ponga las respuestas en el contrato y el proceso de aceptación, no en un cuestionario archivado después de la selección. Pida la práctica de desarrollo seguro del proveedor, su proceso de divulgación de vulnerabilidades, su cronograma de parches y su evidencia de pruebas. Un derecho de auditoría que nunca se usa no es un control.

## Ejemplo trabajado: el hallazgo tardío del portal de beneficios

El expediente del proyecto de la agencia muestra el patrón de costos con claridad. Faltaban requisitos de seguridad en el inicio. La revisión de diseño no tuvo participante de seguridad. El endpoint de carga se construyó a partir de un ejemplo de biblioteca. La prueba de penetración encontró la falla en la semana previa al lanzamiento.

El equipo compara tres rutas:

| Opción | Qué requiere | Riesgo que queda después del cambio |
|---|---|---|
| Lanzar a tiempo y aceptar el hallazgo | Documentar el riesgo, restringir las cargas por regla de red, agregar monitoreo | Un usuario decidido aún puede cargar un archivo malicioso; el responsable del riesgo debe aceptarlo por escrito |
| Retrasar cuatro semanas y corregir el flujo | Rediseñar la carga, agregar escaneo, volver a probar, actualizar requisitos | La falla se elimina y cambian el cronograma y el costo |
| Lanzar con las cargas deshabilitadas | Quitar la función y agregarla después del lanzamiento | El negocio pierde un servicio prometido; el riesgo pasa a la adopción |

El profesional de riesgo no elige por la agencia. El profesional hace explícita la elección: quién es dueño del riesgo de lanzar, qué control compensatorio es real y cuál es el costo de la corrección frente a la exposición. El patrocinador del proyecto elige el retraso. La lección queda registrada en la lista de verificación de inicio del siguiente proyecto: requisitos de seguridad y un modelo de amenazas de diseño antes de comenzar la construcción.

:::warning Una prueba de penetración no es un control del SDLC

Una prueba de penetración muestrea un sistema en un momento. No prueba que los requisitos estén completos, que el diseño sea sólido ni que la siguiente versión será segura. Los equipos que dependen de una sola prueba previa al lanzamiento tienden a encontrar la misma clase de defecto en la siguiente versión porque nada cambió en el proceso que lo produjo. Ponga el control donde se crea el defecto: requisitos, diseño y construcción. Use las pruebas para confirmar el control, no para reemplazarlo.

:::

:::exam-lens Ubicar los controles en la fase de desarrollo correcta

El trabajo de seguridad y riesgo pertenece dentro de cada fase del ciclo de vida de desarrollo, no en una sola compuerta tardía. Compruebe que puede separar un requisito de una prueba, la verificación de la validación, un modelo de amenazas de diseño de una prueba de penetración, y la evidencia de aseguramiento de un proveedor de la decisión de aceptación de la propia organización. Un escenario puede describir un proyecto que prueba tarde, una brecha de control encontrada después del lanzamiento o un proveedor que no puede explicar su práctica de desarrollo. La decisión suele ser mover el control antes, asignar el riesgo a un responsable y registrar la evidencia en la fase que le corresponde. Las confusiones comunes incluyen tratar las pruebas como la única fase de seguridad, tratar un contrato firmado como prueba de desarrollo seguro y tratar una prueba aprobada como prueba de que los requisitos eran correctos.

:::

## De vuelta al portal de beneficios

El portal se lanza cuatro semanas tarde con un flujo de carga rediseñado, un escaneo de contenido y un informe de pruebas que asigna cada hallazgo a un requisito. El expediente del proyecto incluye un modelo de amenazas, un requisito para el manejo de archivos y una lista de verificación de proveedores para el servicio de almacenamiento administrado. El siguiente proyecto comienza con la misma lista.

El retraso del cronograma fue real. La alternativa era un lanzamiento con una falla conocida y una aceptación no escrita. El trabajo del profesional de riesgo convirtió una sorpresa de último minuto en una decisión que el patrocinador pudo tomar con evidencia.
