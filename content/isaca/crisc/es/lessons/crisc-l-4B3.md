---
id: crisc-l-4B3
exam: crisc
lang: es
title: "Separar el riesgo de privacidad de los controles de protección de datos"
summary: "Explica cómo el riesgo de privacidad, la información de identificación personal, la minimización de datos, la retención y la gestión de claves criptográficas encajan en una revisión de protección de datos."
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
---

:::brief La solicitud de datos de lealtad de Alder Retail

El equipo de marketing de Alder Retail quiere agregar datos de estilo de vida de terceros a los perfiles de lealtad de clientes y enviar el conjunto de datos combinado a un nuevo proveedor de analítica. El conjunto incluye nombres, direcciones de correo, historial de compras y datos parciales de pago. Los datos están cifrados en reposo y un administrador tiene las claves de la plataforma de clientes. El equipo de privacidad recibe la solicitud un lunes y debe responder antes del viernes. Un regulador también preguntó cuánto tiempo se conservan los registros de lealtad. Piden al profesional de riesgo revisar la solicitud y separar las preguntas de privacidad de los controles de protección.

:::

## El riesgo de privacidad y la protección de datos están relacionados, no son idénticos

El riesgo de privacidad se refiere a lo que ocurre a las personas cuando su información se recolecta, usa, comparte o pierde. Incluye exposición no deseada, uso para un propósito que la persona no esperaba, perfiles inexactos y pérdida de confianza. La protección de datos es el conjunto de controles que reducen esos resultados: reglas de acceso, cifrado, retención, registro y eliminación.

El NIST Privacy Framework es una herramienta voluntaria desarrollada con las partes interesadas para ayudar a las organizaciones a entender y manejar el riesgo de privacidad mientras protegen la privacidad de las personas. Trata el riesgo de privacidad como una consecuencia de cómo una organización procesa datos, no solo como una brecha en los controles de seguridad. NIST Privacy Framework 1.1 establece tres partes en su sección 1. El Core comprende Funciones, Categorías y Subcategorías: cinco Funciones, Identify-P, Govern-P, Control-P, Communicate-P y Protect-P, describen resultados para manejar el riesgo de privacidad del procesamiento de datos. Los Perfiles Organizacionales describen las actividades de privacidad que una organización ejecuta actualmente y el estado objetivo que quiere. Los Niveles de Implementación reflejan una progresión desde respuestas informales y reactivas hasta enfoques ágiles e informados por el riesgo. Use el marco como un conjunto de preguntas de análisis: qué datos se procesan, en qué contexto y qué problemas podrían experimentar las personas. No es una lista de verificación de ajustes de cifrado.

NIST SP 800-122 aborda cómo mantener confidencial la información de identificación personal (PII) dentro de los sistemas de información y dice que la PII necesita protección contra acceso, uso o divulgación inapropiados. Esa redacción es más amplia que una brecha. Un uso de marketing que excede lo que el cliente acordó es un problema de privacidad aunque no haya un atacante involucrado.

Una revisión práctica, por lo tanto, comienza con tres preguntas del marco: qué datos procesa la organización, qué contexto rodea ese procesamiento y qué problemas podrían experimentar las personas. Luego formula dos conjuntos de preguntas. Las preguntas de privacidad son sobre propósito, consentimiento, equidad y expectativas individuales. Las preguntas de protección son sobre acceso, almacenamiento, transmisión, retención y eliminación. La solicitud de Alder falla si cualquiera de los dos conjuntos queda sin respuesta.

## Sepa qué cuenta como PII y cuánta protección necesita

La PII es información que puede identificar a una persona, directamente o en combinación con otros datos. Un nombre y una dirección de correo son obvios. Un número de lealtad, un identificador de dispositivo, un historial de compras o un rastro de ubicación pueden volverse identificables cuando se unen con otros registros.

NIST SP 800-122 proporciona guía basada en el contexto para identificar PII y para decidir cuánta protección merece una instancia dada. Ese es un matiz importante. No todo elemento de PII necesita el mismo control. Una lista de correo pública necesita menos protección que un archivo que combina un nombre, un token de pago y una compra relacionada con la salud.

Construya un inventario antes de decidir. Para cada conjunto de datos, registre qué se recolecta, por qué, quién puede acceder, dónde se almacena, cuánto tiempo se conserva y con quién se comparte. El inventario convierte una revisión vaga de privacidad en un conjunto de decisiones específicas.

El equipo de Alder encuentra que la plataforma de lealtad tiene tres categorías: datos de contacto, historial de transacciones y un token de pago. La solicitud de marketing agregaría una cuarta categoría de una fuente externa. El inventario muestra que la regla de retención cubre los datos de contacto pero no los datos de estilo de vida inferidos, que es la brecha que expone la pregunta del regulador.

## Los principios de privacidad impulsan las elecciones de protección de datos

Los principios de privacidad dan dirección a la revisión. Recolecte solo lo que el propósito necesita. Use los datos solo para el propósito para el que se recolectaron, a menos que se establezca una nueva base. Manténgalos exactos. Consérvelos solo el tiempo necesario. Dé a las personas una forma de preguntar qué se guarda y de corregirlo. Limite quién puede verlo.

Cada principio se convierte en un control. La minimización de datos se convierte en una revisión de campos y un valor predeterminado que rechaza atributos innecesarios. La limitación de propósito se convierte en una regla en el contrato de analítica y una verificación del nuevo uso. La retención se convierte en un calendario con un trabajo de eliminación y un proceso de excepciones. La exactitud se convierte en un flujo de corrección. El acceso se convierte en permiso basado en roles y revisión periódica.

La solicitud de marketing de Alder implica un nuevo propósito. Aunque el proveedor sea cuidadoso, combinar datos de lealtad con datos externos de estilo de vida puede ir más allá de lo que los clientes esperaban cuando se unieron. La revisión debe preguntar si el nuevo propósito es compatible con el original, si el aviso o el consentimiento deben renovarse y si los datos pueden limitarse a un conjunto más pequeño.

## La gestión de claves y el cifrado son controles operativos

El cifrado protege los datos solo mientras las claves están protegidas. NIST Special Publication 800-57 Part 1, Revision 5 proporciona guía de gestión de claves criptográficas y cubre cómo se gestiona el material de clave criptográfica, incluida la protección que necesita cada tipo de clave y las funciones involucradas en la gestión de claves.

El modelo de administrador único de Alder es un punto débil. Una persona puede leer las claves, restaurar los datos y cambiar las reglas de acceso sin una segunda verificación. Si esa cuenta se ve comprometida, el cifrado en reposo no ayuda. Si el administrador se va, la organización puede no poder recuperar los datos.

Un proceso de claves viable cubre toda la vida de la clave: generarla en un sistema aprobado, inventariarla, restringir quién puede usarla, separar funciones entre custodios de claves y administradores de datos, rotarla según un calendario, recuperarla mediante un proceso controlado y destruirla cuando se retiran los datos. El proceso también debe cubrir las claves en manos de proveedores y las claves usadas en copias de seguridad.

El cifrado es un control entre varios. Reduce el efecto de un disco perdido o una base de datos copiada. No impide que un usuario autorizado exporte datos a una cuenta personal, y no responde si los datos debieron recolectarse en absoluto.

## Ejemplo trabajado: revisar la solicitud de enriquecimiento

El equipo de riesgo de Alder construye una tabla de decisión para la solicitud. Cada fila es un elemento de datos o una pregunta de control, con una decisión adjunta.

| Elemento | Propósito en la solicitud | Pregunta de privacidad | Decisión de protección |
|---|---|---|---|
| Nombre y correo electrónico | Identificar al cliente para contacto | ¿Se divulgó este propósito al registrarse? | Mantener, limitar a clientes que aceptaron |
| Historial de compras | Construir segmentos | ¿El nuevo uso es compatible con el original? | Permitir en agregado, no a nivel de cliente |
| Datos de estilo de vida inferidos | Enriquecer perfiles | ¿La fuente es lícita y exacta? | Aplazar hasta confirmar la fuente y el aviso |
| Datos parciales de pago | Coincidir transacciones | ¿Se necesita para el propósito? | Eliminar, no es necesario |
| Acceso del proveedor de analítica | Alojar el conjunto combinado | ¿Quién puede verlo y dónde? | Contrato, revisión de acceso y cláusula de eliminación |

La tabla cambia la respuesta. La solicitud no se aprueba tal como se presentó. El equipo aprueba una versión más estrecha: solo clientes que aceptaron, segmentos de compras agregados, sin datos de pago y un contrato con el proveedor que limite el uso, exija eliminación al final y permita una auditoría. Los datos de estilo de vida inferidos esperan hasta que se confirmen la fuente y el aviso al cliente.

La secuencia para la revisión es lo bastante corta para repetirla:

1. Defina el propósito y la necesidad de negocio.
2. Revise el aviso y la base para el nuevo uso.
3. Minimice los elementos de datos a lo que el propósito requiere.
4. Evalúe al proveedor y el flujo de datos.
5. Fije términos de retención y eliminación.
6. Apruebe con condiciones y registre la fecha de revisión.

## Terceros y el ciclo de vida de los datos

Un proveedor extiende el ciclo de vida de los datos de la organización. Los datos siguen siendo responsabilidad de Alder después de salir del edificio. El contrato debe decir qué puede hacer el proveedor con los datos, quién puede acceder, dónde se procesan, cuánto tiempo se conservan, cómo se devuelven o eliminan, cómo se reporta una brecha y qué derechos de auditoría conserva la organización.

La vista del ciclo de vida ayuda a detectar brechas. La recolección ocurre en el registro. El uso ocurre en marketing y analítica. El uso compartido ocurre con el proveedor. El almacenamiento ocurre en la nube. La retención y la eliminación ocurren al final. Cada etapa necesita un responsable y un control. Un programa que solo controla la recolección y el almacenamiento se perderá los riesgos de compartir y eliminar.

La retención merece una fecha específica y una acción específica. "Conservado el tiempo que sea necesario" no es un calendario. Un tipo de registro debe tener un periodo de retención, un disparador para que empiece el periodo y un método de eliminación. El mismo calendario debe cubrir copias de seguridad, archivos y copias de proveedores.

:::warning El cifrado no responde una pregunta de privacidad

Un equipo que dice "los datos están cifrados" ha respondido una pregunta de protección. No ha respondido si los datos debieron recolectarse, si el nuevo uso coincide con la expectativa del cliente, cuánto tiempo se conserva el registro ni quién dentro del proveedor puede verlo. Trate el cifrado como un control que reduce un tipo de daño. Mantenga separadas las preguntas de propósito, minimización, retención y acceso, y haga que cada una produzca una decisión con un responsable.

:::

:::exam-lens Distinguir el riesgo de privacidad de los controles de protección de datos

El riesgo de privacidad no es lo mismo que un control de protección de datos, la PII difiere de otros datos y una política no es evidencia de que un control opere. Un escenario puede describir un nuevo uso de datos de clientes, una solicitud de un proveedor, una pregunta de retención o una debilidad de gestión de claves. Las decisiones que deben separarse son la pregunta de propósito y aviso, la decisión de minimización y retención, el control de acceso y cifrado, y el proceso de gestión de claves. Las confusiones comunes incluyen tratar el cifrado como una respuesta completa de privacidad, tratar la privacidad como solo confidencialidad, suponer que los datos agregados o inferidos son siempre inofensivos, tratar el consentimiento como la única base posible para el procesamiento y tratar la gestión de claves como un detalle técnico y no como un control con responsables y evidencia.

:::

## De vuelta a la decisión de Alder Retail

Para el viernes, el equipo de riesgo devuelve una aprobación condicional y una lista de preguntas abiertas. Marketing puede avanzar con clientes que aceptaron, segmentos de compras agregados, sin datos de pago y un contrato con el proveedor con términos de eliminación y auditoría. Los datos de estilo de vida inferidos se aplazan hasta que la fuente esté documentada y el aviso al cliente se actualice.

El regulador recibe un calendario de retención con un disparador de inicio, un método de eliminación y un responsable de los registros de lealtad. El hallazgo de gestión de claves va al responsable de la plataforma con un plan para separar la custodia de claves de la administración de datos y agregar rotación y recuperación. La solicitud es más pequeña de lo que propuso marketing, y la organización puede explicar por qué se recolecta cada elemento.
