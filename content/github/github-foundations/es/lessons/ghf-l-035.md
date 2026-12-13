---
exam: github-foundations
lang: es
id: ghf-l-035
title: InnerSource hace que el trabajo interno sea reutilizable
summary: InnerSource permite la reutilización y las contribuciones dentro de los límites de una empresa.
---

## Escenario

Un equipo de plataforma ha creado un flujo de trabajo de implementación que necesitan cinco grupos de productos. Cada grupo mantiene una copia ligeramente distinta, y las correcciones llegan en momentos diferentes. El director de ingeniería quiere que los equipos colaboren más allá de sus límites, pero que el código de la empresa permanezca dentro de ella.

## Lo que necesita saber

### Prácticas de código abierto dentro de un límite

InnerSource aplica prácticas conocidas de colaboración abierta al trabajo que se mantiene dentro de una organización o empresa. Los equipos facilitan la búsqueda de repositorios útiles, documentan cómo utilizarlos, invitan a contribuir y mantienen componentes compartidos con responsabilidades claras. El objetivo es reutilizar y aprender en conjunto. InnerSource no significa publicar código fuente propietario en la Internet pública. La visibilidad del repositorio y los controles de acceso definen el límite.

### Visibilidad y audiencia

Un repositorio interno puede ser visible para los miembros de toda una empresa, según la configuración del producto y de la empresa. Esta audiencia más amplia permite que un equipo inspeccione y reutilice el trabajo sin unirse a la organización propietaria. Un repositorio privado limita el acceso a personas y equipos con autorización explícita. Los repositorios públicos son visibles fuera de la empresa. Seleccione la visibilidad según la información y la audiencia prevista; luego, confirme las políticas y los permisos. No considere que la visibilidad interna sea adecuada para secretos ni que sustituya a la clasificación.

### Aclare la ruta para contribuir

Un repositorio debe explicar su propósito, las interfaces compatibles, la configuración, las responsabilidades y cómo proponer cambios. Utilice un archivo README y temas para facilitar las búsquedas. Cuando sea útil, proporcione instrucciones para contribuir, plantillas de incidencias y un proceso de revisión. Un equipo puede compartir Actions, flujos de trabajo, paquetes o plantillas reutilizables mediante repositorios internos. Los recursos compartidos necesitan control de versiones y expectativas de soporte. Un flujo de trabajo común sin responsable puede convertirse en una dependencia cuyo mantenimiento nadie asume.

### Administración responsable y permisos

La contribución abierta no requiere acceso de escritura sin restricciones. Los colaboradores pueden proponer cambios mediante incidencias y solicitudes de incorporación de cambios, mientras los responsables del mantenimiento revisan y fusionan las contribuciones. Los equipos pueden recibir acceso de lectura o escritura según sus responsabilidades. Limite los derechos administrativos. Un grupo de responsables del mantenimiento debe evaluar la compatibilidad, el impacto en la seguridad y las notas de la versión de los cambios que utilizan muchos equipos. Decida quién responderá las preguntas y cómo se anunciarán los cambios incompatibles. Esta gobernanza hace que la colaboración sea sostenible sin prescindir de la revisión.

### Mida la reutilización, no la cantidad de repositorios

Un programa útil de InnerSource reduce el trabajo duplicado y facilita encontrar trabajo confiable. Busque equipos que adopten un componente compartido, contribuciones de personas ajenas al equipo propietario y menos divergencias entre copias. Las estrellas o la visibilidad de un repositorio, por sí solas, no demuestran que la reutilización haya tenido éxito. Pregunte a los consumidores qué impidió la adopción: documentación poco clara, configuración difícil, falta de soporte o permisos inadecuados. Mejore el proceso de contribución y mantenimiento antes de crear otro repositorio.

## Cómo funciona en la práctica

El equipo de plataforma publica su flujo de trabajo en un repositorio interno con un archivo README claro, instrucciones de configuración, un canal de soporte y responsables del mantenimiento identificados. Añade temas pertinentes para que los ingenieros puedan encontrarlo mediante las búsquedas. Los equipos de productos pueden leer y reutilizar el flujo de trabajo. Un equipo consumidor detecta que falta una entrada, abre una incidencia y propone una solicitud de incorporación de cambios. Los responsables del mantenimiento revisan el cambio, lo prueban con un servicio representativo y documentan una versión publicada.

El equipo mantiene el repositorio como interno porque el flujo de trabajo contiene detalles de implementación específicos de la empresa. No incluye credenciales. Si un proyecto necesita un acceso más limitado, su responsable elige un repositorio privado y concede acceso al equipo pertinente. El ejemplo utiliza prácticas de contribución abierta y mantiene los límites de acceso de la empresa.

| Necesidad | Función de GitHub adecuada | Relación con el código fuente |
|---|---|---|
| Compartir código de la empresa | Repositorio interno | Audiencia de la empresa |
| Restringir un proyecto sensible | Repositorio privado | Colaboradores autorizados |
| Publicar trabajo público | Repositorio público | Audiencia visible en Internet |

### Qué cambia cuando cambia la visibilidad

InnerSource depende de una audiencia definida deliberadamente. La visibilidad interna puede permitir que los miembros de una empresa descubran trabajo más allá de los límites organizativos, mientras que la visibilidad privada es adecuada para un grupo más reducido. El plan y la configuración de la empresa determinan qué opciones de visibilidad están disponibles. Confirme que la empresa admite el tipo de repositorio previsto antes de diseñar un programa en torno a él. Si el proyecto contiene credenciales, información personal o registros regulados, elimine o proteja esos datos por separado. Una etiqueta de visibilidad establece un límite de acceso; no sustituye a una revisión para prevenir la pérdida de datos.

El permiso base de una organización puede influir en lo que sus miembros pueden ver. Después, los equipos pueden recibir acceso adicional para trabajos específicos. Este modelo permite que una organización ofrezca acceso amplio de lectura y reserve los permisos de escritura para los responsables del mantenimiento. Si un equipo utiliza una organización exclusiva para proyectos más sensibles, documente en qué se diferencia del área general de InnerSource. De lo contrario, los colaboradores podrían suponer que todos los repositorios siguen las mismas reglas de búsqueda y contribución.

### Diseño de las contribuciones

La ruta para contribuir debe reducir la incertidumbre. Indique si se aceptan incidencias, si las solicitudes de incorporación de cambios requieren una incidencia vinculada, qué pruebas deben ejecutar los colaboradores y quién revisa los cambios. Un flujo de trabajo reutilizable puede afectar a muchas canalizaciones de implementación, por lo que los responsables del mantenimiento deben explicar la compatibilidad y cómo se anunciarán los cambios. Una persona colaboradora de otro grupo necesita contexto suficiente para presentar una propuesta útil sin tener que averiguar el proceso informal del equipo propietario mediante mensajes privados.

El repositorio puede seguir bajo control y, a la vez, aceptar ideas. El acceso de lectura permite que los equipos conozcan la implementación. Las incidencias les permiten describir una necesidad. Las solicitudes de incorporación de cambios proporcionan una propuesta revisable. Los responsables del mantenimiento conservan la responsabilidad de fusionar y publicar los cambios. Esta división ayuda a evitar la falsa disyuntiva entre un equipo central cerrado y las modificaciones sin restricciones. La responsabilidad compartida crece mediante interfaces documentadas y revisión, no al eliminar todos los controles de permisos.

### Reutilización y mantenimiento

Cuando varios equipos adoptan un componente, aumenta su impacto operativo. El responsable debe definir un canal de soporte, un contacto para escalamientos y expectativas respecto a los cambios incompatibles. Si una Action reutilizable cambia su comportamiento, los consumidores necesitan información sobre la versión y una forma de probarla antes de actualizarla. Si se comparte un paquete internamente, los consumidores deben saber cómo se publican las versiones y dónde se notifican las vulnerabilidades. Esto refleja la administración responsable habitual del código abierto, pero mantiene una audiencia limitada.

El archivo README de un repositorio puede describir los casos de uso admitidos y las limitaciones del proyecto. Los temas ayudan a encontrar trabajo relacionado, pero no demuestran que el proyecto se mantenga. Un debate puede hacer visibles las decisiones para otros equipos. Una plantilla puede distribuir una estructura inicial. Cada función ayuda en una etapa distinta de la reutilización. El programa tiene éxito cuando un consumidor puede encontrar, evaluar, adoptar y ampliar un proyecto sin depender de contactos personales ni de información no documentada.

## Errores comunes

- **Hacer que todos los repositorios sean ampliamente visibles.** Revise primero la clasificación.
- **Tratar la visibilidad interna como si fuera pública.** Confirme quién forma parte de la audiencia de la empresa.
- **Permitir la reutilización sin asignar responsabilidades de soporte.** Identifique a los responsables del mantenimiento y las expectativas de respuesta.
- **Dar acceso de escritura a todos los colaboradores.** Utilice revisiones y límites de permisos.

## Enfoque del examen

- Explique cómo InnerSource adapta las prácticas de colaboración abierta dentro de una empresa.
- Elija la visibilidad del repositorio según la audiencia prevista.
- Reconozca que la documentación y los responsables del mantenimiento son requisitos para la reutilización.

## Resumen

- InnerSource permite la reutilización y las contribuciones dentro de los límites de una empresa.
- La visibilidad determina la audiencia y debe ser adecuada para la sensibilidad de los datos.
- La documentación, los responsables del mantenimiento y las rutas para contribuir facilitan la adopción.
- Los recursos compartidos necesitan una administración continua.
