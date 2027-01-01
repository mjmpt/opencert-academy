---
id: crisc-l-4A5
exam: crisc
lang: es
title: "Gestión del ciclo de vida de los datos: de la recolección a la eliminación saneada"
summary: "Muestra cómo gestionar el riesgo durante toda la vida de los datos, incluida la clasificación, las copias, la información personal, la retención y eliminación, y la evidencia de saneamiento en la eliminación."
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
---

:::brief El archivo de una minorista guarda más de lo que puede explicar

Una cadena minorista se prepara para migrar su sistema de gestión de pedidos a una plataforma nueva. El equipo de migración descubre que la base de datos actual guarda doce años de registros de pedidos de clientes, incluidos datos de pago que debían eliminarse después de 90 días. Tres conjuntos de copias de seguridad de servidores dados de baja siguen en una sala de almacenamiento. Un equipo de analítica de marketing tiene una copia de la tabla de clientes con nombres, direcciones de correo y números de lealtad en una unidad compartida. Nadie puede decir qué copia está cubierta por el calendario de retención ni cuál describe el aviso de privacidad. La oficial de protección de datos pide al profesional de riesgo que mapee los datos antes de que la migración copie todo al entorno nuevo.

:::

## El ciclo de vida es más amplio que el almacenamiento

Los datos tienen una vida desde el momento en que se recolectan o generan hasta el momento en que se archivan o eliminan. El glosario de ISACA describe el ciclo de vida de los datos como el orden de las etapas por las que pasan los datos. Un modelo práctico usa etapas: recolectar, crear o derivar, usar, compartir, almacenar, archivar y eliminar. Cada etapa tiene una pregunta de riesgo y un control.

La mayoría de los programas de riesgo de datos se centran en el almacenamiento porque allí viven la base de datos y la copia de seguridad. El problema de la minorista muestra por qué eso es demasiado estrecho. El mismo registro de cliente existe en la base de datos de producción, una copia de seguridad, una extracción de marketing y posiblemente un sistema de un proveedor. Cada copia tiene su propia ruta de acceso, periodo de retención y responsable. Si el inventario solo enumera la base de datos, la organización no puede responder con confianza una pregunta de notificación de brecha, una solicitud de acceso del titular o una solicitud de eliminación.

## La clasificación decide qué protección sigue

La clasificación de datos asigna un nivel de sensibilidad y conecta ese nivel con controles. El punto no es la etiqueta. El punto es que una etiqueta indica al responsable de un sistema qué reglas de manejo aplican: cifrado, aprobación de acceso, retención, registro, restricciones para compartir y método de eliminación.

Público, interno, confidencial y restringido es suficiente para muchas organizaciones. La elección de diseño importante es que la definición nombre ejemplos y los controles requeridos para cada nivel. Un esquema con cinco niveles y sin reglas para ninguno es una taxonomía, no un control.

La clasificación también tiene que sobrevivir a las copias. Una extracción confidencial colocada en una unidad compartida no se vuelve interna porque la carpeta esté abierta. El control que importa es cómo se etiquetan, descubren y rastrean los datos cuando se mueven. Las herramientas de prevención de pérdida de datos, la catalogación y las revisiones de acceso pueden ayudar, pero el requisito subyacente es que el dueño de los datos sepa dónde están las copias.

## La información personal eleva las apuestas

NIST SP 800-122 aborda cómo mantener confidencial la información de identificación personal (PII) dentro de los sistemas de información. Dice que las organizaciones deben proteger la PII contra acceso, uso o divulgación inapropiados, y explica la relación entre confidencialidad y privacidad mediante prácticas de información justas. También recomienda protección basada en el contexto y planes de respuesta para incidentes que involucren PII.

Dos lecciones de esa guía importan para el ciclo de vida. Primera, la protección se basa en el contexto. Un nombre y una dirección en un directorio público y los mismos campos en un sistema de nómina necesitan un manejo distinto. Segunda, un plan de respuesta a incidentes que no aborda la PII tendrá dificultades cuando los datos afectados se identifiquen tarde. La minorista no puede decir qué clientes estaban en el conjunto de copia de seguridad, así que no puede responder la pregunta de notificación sin una búsqueda amplia y costosa.

El riesgo de privacidad no es idéntico al riesgo de seguridad. El NIST Privacy Framework es una herramienta voluntaria creada con las partes interesadas para que las organizaciones puedan encontrar y manejar el riesgo de privacidad mientras protegen la privacidad de las personas. Un sistema puede proteger los datos de atacantes y aun así crear un problema de privacidad al recolectar más de lo que necesita, conservarlo demasiado tiempo o usarlo para un propósito que el aviso nunca describió. El profesional de riesgo debe incluir ambas preguntas: puede alguien acceder a esto que no debería, y debería la organización guardar esto en absoluto.

## La retención y la eliminación son decisiones de riesgo

Un calendario de retención establece cuánto tiempo se conserva cada tipo de registro y qué activa la eliminación. Por lo general se construye a partir de requisitos legales, regulatorios, contractuales y del negocio. El calendario no es una sugerencia. Conservar datos más allá de su periodo de retención aumenta la exposición sin agregar valor. Eliminar datos demasiado pronto destruye evidencia y puede incumplir una obligación.

La falla común es un calendario sin ejecución. La política dice 90 días para los datos de pago y la base de datos tiene doce años. Nadie construyó el trabajo, o el trabajo falló en silencio, o se otorgó una excepción hace años y nunca se revisó. La pregunta de riesgo no es si existe una política. Es si los datos de producción coinciden con el calendario, quién lo comprueba y qué ocurre cuando no coinciden.

La eliminación debe cubrir cada copia: producción, copias de seguridad, archivos, extracciones de analítica, datos de prueba y sistemas de proveedores. Una copia de seguridad que se conserva siete años para recuperación ante desastres sigue siendo una copia de los datos. Una orden de retención legal puede suspender la eliminación de registros específicos, y la orden debe documentarse con un alcance y una fecha de fin. Una posición indefinida de "conservar todo por si legal lo pide" es una aceptación de riesgo que nadie firmó.

## La eliminación necesita evidencia, no un comando de borrado

NIST SP 800-88 Revisión 2 describe el saneamiento de medios como un proceso que hace inviable el acceso a los datos objetivo del medio para un nivel de esfuerzo determinado. El estándar ayuda a las organizaciones a tomar decisiones de saneamiento basadas en la confidencialidad de la información.

Sobrescribir un disco puede ser suficiente para reutilización interna. La destrucción física puede ser necesaria para medios que contuvieron datos restringidos y salen de la organización. El borrado criptográfico puede ser apropiado para medios cifrados cuando se destruye la clave. La elección depende del tipo de medio, la clasificación de los datos y el destino del activo.

La evidencia importa tanto como el método. Conserve el identificador del activo, el método de saneamiento, la fecha, el operador y el resultado de la verificación. Un proveedor que destruye medios debe proporcionar un certificado y estar sujeto a auditoría. Un portátil dado de baja que desaparece del inventario sin un registro de saneamiento es un riesgo abierto, aunque alguien recuerde haberlo borrado.

## Ejemplo trabajado: mapear las copias de la minorista

El profesional construye un inventario simple de los datos de clientes, para que cada copia sea visible con un responsable.

| Copia | Datos | Regla de retención | Responsable | Acción |
|---|---|---|---|---|
| Base de datos de pedidos | Pedidos, nombres, direcciones, datos de tarjeta enmascarados | 7 años para pedidos, 90 días para datos de tarjeta | Gerente de sistemas de pedidos | Purgar datos de tarjeta, confirmar alcance |
| Conjuntos de copia de seguridad | Imágenes de copia de seguridad de la base de datos de pedidos, incluidos tres conjuntos de servidores dados de baja | 90 días | Gerente de infraestructura | Verificar vencimiento, prueba de restauración, sanear los tres conjuntos huérfanos |
| Extracción de marketing | Nombres, correo electrónico, números de lealtad | Basada en consentimiento, 24 meses | Operaciones de marketing | Revisar consentimiento, eliminar filas vencidas |
| Servidores dados de baja | Desconocidos, posiblemente disco completo | Eliminar al retirar | Gerente de activos | Localizar, sanear, registrar evidencia |

La tabla expone cuatro problemas distintos. La base de datos de pedidos tiene datos que ya deberían haberse ido. Las copias de seguridad son un control de recuperación legítimo pero necesitan un vencimiento que coincida con la política. La extracción de marketing puede tener una base lícita, pero los registros de consentimiento deben sustentarla. Los servidores son una brecha de gestión de activos que podría convertirse en una brecha de seguridad si los discos salen del edificio.

:::warning "Conservarlo por si acaso" no es una política de retención

Conservar datos antiguos es barato hasta que deja de serlo. Una brecha, una solicitud legal o una migración convierten cada copia olvidada en costo y divulgación. Una regla de retención sin trabajo de eliminación, una excepción sin vencimiento y una copia de seguridad sin fecha de fin producen el mismo resultado: datos que la organización no puede justificar conservar. Revise las excepciones según un calendario, pruebe que los trabajos de eliminación se ejecutan e incluya archivos y copias de seguridad en el alcance.

:::

:::exam-lens Gestionar el riesgo durante toda la vida de los datos

Gestionar el riesgo durante toda la vida de los datos significa dar cuenta de cada copia, desde el primer registro hasta la eliminación final. Compruebe que puede separar una clasificación de datos de un calendario de retención, el riesgo de privacidad del riesgo de seguridad, la eliminación del saneamiento y una copia de seguridad de un archivo. La decisión es localizar cada copia, asignar un responsable, aplicar la regla de retención y conservar evidencia de la eliminación. Las confusiones comunes incluyen tratar la base de datos de producción como la única copia, tratar un documento de política como prueba de eliminación y tratar la privacidad como sinónimo de confidencialidad.

:::

## De vuelta a la migración de la minorista

La migración comienza con el inventario en lugar del trabajo de copia. Los datos de tarjeta se purgan de la base de datos de pedidos y el vencimiento de las copias de seguridad se confirma con una prueba de restauración. El equipo de marketing elimina las filas vencidas y documenta la base de consentimiento para el resto. Los tres conjuntos de copia de seguridad huérfanos se localizan, se sanean y se registran en el registro de activos.

La plataforma nueva recibe solo los datos que el calendario de retención permite. La oficial de protección de datos tiene un mapa de dónde viven los datos restantes y quién es su dueño. La migración tarda dos semanas más y es más estrecha por cinco años de historial de pedidos y los datos de tarjeta vencidos. Esa compensación es el punto de la gestión del ciclo de vida.
