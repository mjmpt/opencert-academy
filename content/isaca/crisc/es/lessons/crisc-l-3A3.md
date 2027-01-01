---
id: crisc-l-3A3
exam: crisc
lang: es
title: "Gestionar el riesgo en proveedores y la cadena de suministro"
summary: "Muestra cómo el riesgo de proveedores crece hacia el riesgo de cadena de suministro cuando productos y servicios dependen de subcontratistas, sistemas de compilación y componentes, y cómo la debida diligencia, los términos contractuales y el monitoreo abordan esa exposición."
review:
  expert: { by: "Hermes Spanish technical review AI", date: "2027-01-01" }
  second: { by: "Hermes Spanish editorial review AI", date: "2027-01-01" }
status: published
---

:::brief Un proveedor de analizadores de laboratorio con un subprocesador oculto

Una red hospitalaria compra un componente de software que lee resultados de analizadores de laboratorio en el registro electrónico. El cuestionario de seguridad del proveedor está completo y el contrato incluye el derecho a auditoría. Seis meses después, un investigador reporta que una biblioteca dentro del producto no tiene parche y que el servidor de compilación del proveedor lo administra un subcontratista en otro país. El equipo de compras dice que el contrato transfirió el riesgo. El equipo de seguridad dice que el cuestionario se aprobó. Ningún equipo puede describir cómo se construyó el componente ni qué proveedores hay detrás.

:::

## El riesgo de cadena de suministro es más amplio que una revisión de proveedor

Una revisión de proveedor suele preguntar si un proveedor puede cumplir los requisitos de la organización en el momento de la compra. El riesgo de cadena de suministro hace una pregunta mayor: ¿qué más tiene que funcionar, o puede fallar, para que el producto o servicio sea confiable a lo largo de su vida? NIST SP 800-161 enmarca la preocupación en productos y servicios que pueden contener funcionalidad maliciosa, ser falsificados o ser vulnerables por prácticas deficientes de fabricación y desarrollo. También nombra la dificultad central: las organizaciones a menudo tienen una visibilidad reducida sobre cómo se desarrolla, integra y despliega la tecnología que adquieren.

Esa definición importa para el hospital. El proveedor es un nodo. El mantenedor de la biblioteca, el subcontratista de la plataforma de compilación, el proveedor de alojamiento y el canal de envío o actualización son otros nodos. Un cuestionario respondido por el proveedor describe los controles del proveedor en un momento dado. No describe el acceso del subcontratista al servidor de compilación, el historial de parches de la biblioteca ni la ruta por la que una actualización llega al hospital.

El objetivo usa la frase combinada de gestión de riesgo de proveedores y cadena de suministro porque las dos actividades comparten un proceso. Usted evalúa al proveedor, fija requisitos, monitorea el desempeño y planifica una salida. La diferencia es el alcance. La gestión de proveedores se detiene en el límite del contrato. La gestión del riesgo de cadena de suministro sigue las dependencias que lo cruzan.

## Por qué la visibilidad es la parte difícil

La visibilidad falla de maneras ordinarias. Un equipo de producto compra un componente y registra el nombre del proveedor pero no las bibliotecas de código abierto que contiene. Un contrato permite subcontratar sin notificación. Una tubería de compilación toma un paquete de un repositorio público sin comprobación de integridad. Un proveedor cambia su región de alojamiento y actualiza una página de estado que nadie lee. Ninguno de estos eventos parece un ataque. Cada uno quita una pieza de la imagen que la organización necesita para juzgar la exposición.

NIST IR 8272 describe el trabajo de gestión de riesgo de cadena de suministro cibernético que evalúa el impacto potencial de un evento de ciberseguridad en cadenas de suministro interconectadas. La herramienta de interdependencia de esa publicación fue marcada posteriormente como retirada por NIST, así que trate el documento como una descripción del problema y no como una recomendación de producto. El problema sigue: un evento en un proveedor puede propagarse por servicios compartidos, credenciales compartidas o código compartido. Un hospital que mapea solo a sus proveedores directos se perderá la ruta que pasa por un proveedor de identidad común o un servicio de actualización compartido.

Una respuesta práctica es construir un mapa de dependencias antes de un incidente. Para cada producto crítico, registre el proveedor directo, los subprocesadores que tocan datos o código, los componentes que se mantienen fuera del contrato y la parte que controla las actualizaciones. Marque cuáles de esas partes pueden alcanzar los datos, las credenciales o el entorno de producción del hospital. El mapa no necesita ser perfecto. Necesita mostrar dónde una sola falla podría alcanzar más de un servicio crítico.

## Un ejemplo trabajado: rastrear el componente de laboratorio

El equipo de seguridad del hospital arma una tabla de dependencias para el componente de laboratorio. La tabla usa cuatro columnas: nivel, parte, rol en el servicio y evidencia en poder del hospital.

| Nivel | Parte | Rol en el servicio | Evidencia en poder |
|---|---|---|---|
| Proveedor directo | Proveedor del software de analizadores | Vende y da soporte al componente | Cuestionario de seguridad, contrato, contactos de soporte |
| Subcontratista | Operador de compilación externo | Administra el servidor de compilación del proveedor | Lista de subprocesadores, descripción de acceso, informe de auditoría |
| Fuente del componente | Mantenedor de biblioteca de código abierto | Publica una biblioteca de análisis usada por el producto | Inventario de componentes, registro de versión, flujo de parches |
| Alojamiento | Proveedor de nube | Ejecuta el servicio de actualización del proveedor | Informe de certificación, aviso de región, contactos de incidentes |

La tabla expone tres brechas. El hospital no tiene un requisito contractual de notificación para el subcontratista. El inventario de componentes vino de la hoja de marketing del proveedor, no de una lista de materiales de software. La región de alojamiento cambió el año pasado sin notificación al hospital. Cada brecha se convierte en una entrada de riesgo con un dueño: compras para la cláusula de notificación, el dueño de la aplicación para el inventario de componentes y el gerente de proveedores para el aviso de región.

El equipo luego hace una pregunta distinta para cada nivel. Para el proveedor directo, ¿puede el proveedor demostrar prácticas de desarrollo seguro? Para el subcontratista, ¿quién puede acceder al sistema de compilación y cómo se revisa ese acceso? Para la biblioteca, ¿con qué rapidez puede el hospital enterarse de una corrección y desplegarla? Para el alojamiento, ¿qué ocurre con el servicio si falla la región? Estas preguntas convierten una revisión genérica de proveedor en un conjunto de requisitos comprobables.

## Debida diligencia antes de la firma

La debida diligencia debe ajustarse al acceso y la criticidad del producto. Un componente que lee resultados de laboratorio y escribe en el registro de pacientes merece más que un cuestionario estándar. Pida evidencia, no afirmaciones: una evaluación independiente reciente, un inventario de componentes, el proceso de divulgación de vulnerabilidades del proveedor, su cronograma de parches para defectos críticos y la lista de subcontratistas que manejan datos o código.

NIST SP 800-218 brinda un vocabulario común para el desarrollo seguro de software. Su marco de desarrollo seguro de software es un conjunto central de prácticas de alto nivel que se pueden integrar en cada ciclo de vida de desarrollo de software, y NIST señala que los compradores pueden usar el marco para comunicar expectativas a los proveedores durante la adquisición. Para el hospital, eso significa pedir al proveedor que describa cómo revisa el código, gestiona dependencias, protege el entorno de compilación y produce evidencia para cada práctica. El marco no certifica al proveedor. Da a ambas partes la misma lista de preguntas.

El resultado de la debida diligencia es una decisión con condiciones. El hospital puede firmar, firmar con un plan de remediación o rechazar. Debe registrar qué requisitos se cumplen con evidencia, cuáles se cumplen por contrato y cuáles quedan como riesgos abiertos aceptados por un dueño nombrado. Una puntuación de cuestionario sin esa división le dice muy poco al comité de riesgos.

## Términos contractuales y monitoreo después de la firma

Los contratos asignan obligaciones; no eliminan la responsabilidad del hospital por los datos de pacientes. Términos útiles incluyen un requisito de notificación para subcontratistas y cambios materiales, un derecho a auditar o recibir informes independientes, plazos mínimos de parche y notificación, una obligación de proporcionar inventario de componentes a solicitud y un proceso claro de salida o devolución de datos. Cada término debe tener un dueño en el hospital que lo monitoree. Una cláusula que nadie lee no es un control.

El monitoreo después de la firma es donde los programas de riesgo de proveedores suelen perder impulso. Fije disparadores en lugar de un calendario anual. Reevalúe cuando el proveedor cambie un subprocesador, cuando una vulnerabilidad crítica afecte un componente en uso, cuando se introduzca una nueva región o modelo de alojamiento o cuando cambie la criticidad del servicio. Agregue una ruta de retroalimentación desde la gestión de incidentes y desde la mesa de servicio. Un ticket de soporte que dice que el servicio de actualización del proveedor estuvo caído un día es evidencia de cadena de suministro, incluso cuando no se perdió ningún dato.

:::predict Un proveedor aprueba su evaluación anual de seguridad y luego revela que un nuevo subcontratista administrará su tubería de compilación el próximo mes. El contrato no tiene cláusula de notificación. ¿Qué debe recomendar el profesional de riesgos?

Tratar la revelación como un cambio que requiere evaluación antes de que el subcontratista asuma el control. El hospital necesita saber qué puede acceder el subcontratista, cómo se investiga a su personal, dónde corre la compilación y qué evidencia respalda sus controles. Si el contrato carece de cláusula de notificación, agregue una para cambios futuros y use la revelación actual como palanca para obtener la información. El dueño del riesgo decide entonces si acepta el nuevo arreglo, exige controles o retrasa la transición. La evaluación anual no cubre a una parte que nunca examinó.

:::

:::exam-lens Gestionar dependencias y responsabilidad en la cadena de suministro

En la práctica, usted gestiona el riesgo de proveedores y cadena de suministro distinguiendo tres situaciones: un problema de proveedor directo, una dependencia que pasa por un subcontratista o componente y una asignación contractual que deja la responsabilidad en la organización. Un escenario puede describir a un proveedor que aprueba un cuestionario mientras una cuarta parte tiene acceso a la compilación, o un contrato que se trata como transferencia de todo el riesgo. Separe la obligación del riesgo residual. Confusiones comunes incluyen suponer que la subcontratación elimina la responsabilidad, tratar una evaluación única como monitoreo continuo e ignorar componentes que se mantienen fuera del contrato. Otra trampa es mapear solo proveedores de primer nivel cuando la exposición pasa por código compartido o infraestructura compartida.

:::

:::warning El riesgo de concentración se oculta detrás de una lista sana de proveedores

Una lista de proveedores puede mostrar veinte proveedores y aún ocultar un único punto de falla. Compruebe si varios servicios críticos dependen del mismo proveedor de identidad, la misma región de nube, la misma herramienta de compilación o la misma biblioteca de código abierto. Si un solo evento podría interrumpir más de un servicio crítico, la concentración pertenece al registro de riesgos con su propio dueño y un plan de salida o respaldo. Una lista sana de evaluaciones de proveedores no mostrará esa exposición.

:::

## Vuelta al componente de laboratorio del hospital

El hospital reabre el expediente del proveedor con un mapa de dependencias y tres requisitos. El proveedor agrega una cláusula de notificación de subcontratistas, proporciona un inventario de componentes para la biblioteca de análisis y se compromete a una ventana de notificación de parches para defectos críticos. El dueño de la aplicación del hospital toma el inventario, el gerente de proveedores toma la cláusula de notificación y el dueño del riesgo acepta la exposición restante hasta la próxima reevaluación. El contrato sigue asignando obligaciones al proveedor. El hospital ahora sabe qué riesgos sigue cargando y quién puede verlos venir.
