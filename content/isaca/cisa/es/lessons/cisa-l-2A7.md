---
id: cisa-l-2A7
exam: cisa
lang: es
title: Auditar en la práctica la propiedad y clasificación de datos
summary: Una universidad combina registros estudiantiles de tres sedes, pero el personal usa etiquetas distintas y un grupo
  de investigación guarda exportaciones locales sin responsable documentado.
---
:::brief Caso operativo
Una universidad combina registros estudiantiles de tres sedes. El personal usa etiquetas distintas para la misma información y un grupo de investigación conserva exportaciones locales sin responsable documentado.
:::

## Los datos necesitan responsables durante toda su vida

La gobernanza de datos define quién responde por los datos y cómo la organización gestiona calidad, acceso, uso, protección, retención y cambios. La clasificación permite distinguir información por sensibilidad o importancia comercial. Una etiqueta solo sirve cuando las responsabilidades y reglas de manejo son claras.

La universidad tiene sistemas en tres sedes y exportaciones de investigación. La auditoría debe determinar quién es dueño de los registros estudiantiles, quién mantiene las definiciones, qué sistema es autoritativo y cómo se controlan las copias locales. Si dos departamentos dan significados distintos a «estudiante activo», un informe puede describir mal la matrícula aunque cada sistema opere según su configuración.

:::brief Una copia local se vuelve una nueva fuente
El grupo de investigación exporta registros estudiantiles para estudiar tendencias de matrícula. El archivo se actualiza mensualmente y recibe correcciones manuales. El personal ahora lo utiliza para decidir asesoramiento. El auditor debe determinar si la exportación está autorizada, quién responde por su exactitud, qué clasificación aplica, cómo se limita el acceso y si las correcciones se concilian con el registro oficial.
:::

## Separe propiedad, custodia y administración

El dueño de datos responde por su uso comercial y las decisiones de acceso o calidad. Un administrador de datos puede mantener definiciones y coordinar reglas de calidad. El personal de TI opera sistemas e implementa salvaguardas. Los custodios pueden alojar o almacenar los datos. En una organización pequeña se pueden combinar funciones, pero la responsabilidad debe seguir clara.

Asigne conjuntos de datos importantes a responsables y sistemas. Compruebe si alguien puede aprobar acceso, definir umbrales de calidad, resolver registros contradictorios y autorizar retención. Un dueño que no puede ver dónde se copian sus datos no puede gobernarlos eficazmente. Un proveedor que los almacena puede ser custodio, pero la responsabilidad comercial suele permanecer en la organización.

Inspeccione cómo cambia la propiedad cuando el personal cambia de función o se retira. La salida de un dueño de datos no debe dejar un conjunto crítico sin sucesor responsable. Los registros de gobernanza deben identificar al dueño actual y un proceso de revisión ante cambios en responsabilidades comerciales.

## Aplique clasificación de manera consistente

Las categorías de clasificación deben expresar necesidades de manejo de la información. La organización puede distinguir datos públicos, internos, confidenciales o restringidos, pero las definiciones deben ser utilizables. El personal necesita saber cómo afectan la etiqueta al acceso, cifrado, intercambio, almacenamiento y eliminación. Una etiqueta sin regla de manejo es solo una palabra.

Revise una muestra de conjuntos de datos y compare etiquetas con contenido y uso. Un registro estudiantil puede incluir información pública de cursos y datos personales protegidos. Un archivo combinado debe recibir una clasificación que refleje el contenido pertinente más sensible o dividirse en partes protegidas adecuadamente. La clasificación también debe considerar contexto y agregación, porque varios campos de sensibilidad baja pueden identificar a una persona en conjunto.

Los productos de datos nuevos necesitan clasificación antes de su uso amplio. Los datos copiados a un entorno de prueba, plataforma de analítica o servicio de proveedor deben conservar reglas de manejo apropiadas. El proceso debe impedir que las etiquetas desaparezcan durante una exportación o transformación.

## Gobierne significado y calidad

La calidad de datos comprende exactitud, integridad, consistencia, oportunidad y validez para un uso definido. Distintos conjuntos requieren distintas reglas. Un informe de matrícula puede necesitar estado y periodo correctos. Un análisis de investigación puede permitir valores faltantes si se entiende la limitación. La gobernanza debe establecer expectativas y resolver defectos importantes.

Rastree un elemento de datos importante desde su origen a través de una interfaz hasta un informe. Determine si las transformaciones están documentadas, si los totales se concilian y quién resuelve errores. Si los sistemas de las sedes usan códigos distintos, inspeccione la tabla de correspondencias y el proceso de cambio. Una modificación de mapeo puede afectar informes sin alterar el registro de origen.

Los tableros de calidad necesitan responsables y umbrales. Un gráfico de cantidad de errores no basta si nadie los investiga. Compruebe que los responsables reciben excepciones, corrigen datos en el origen adecuado y evalúan si hay que reparar sistemas posteriores.

| Actividad de gobernanza | Pregunta de auditoría | Evidencia |
| --- | --- | --- |
| Propiedad | ¿Quién puede aprobar uso y acceso? | Asignaciones de funciones y aprobaciones |
| Clasificación | ¿Las etiquetas determinan manejo adecuado? | Definiciones, muestras de datos, reglas de acceso |
| Calidad | ¿Se mide exactitud e integridad para un uso? | Conciliaciones, colas de excepción, correcciones |
| Linaje | ¿Se pueden rastrear valores importantes entre sistemas? | Mapas de interfaz, lógica de transformación, definiciones de informes |
| Retención | ¿Se conservan copias solo según necesidad y permiso? | Calendario, evidencia de eliminación, excepciones aprobadas |

## Rastree linaje y copias

El linaje de datos registra su origen, cambios y usos. Ayuda a evaluar impacto cuando cambia una fuente, corregir errores y ubicar copias. Puede mantenerse mediante diagramas, catálogos de metadatos, documentación de interfaces y registros de sistemas. El formato importa menos que su exactitud y uso.

El auditor debe elegir un elemento utilizado en una decisión importante y rastrearlo. Compare registro de origen, transformación, destino e informe final. Compruebe si la propiedad y clasificación acompañan los datos. Si una hoja de cálculo se ajusta manualmente, determine quién hizo el cambio y cómo fue aprobado.

Las copias sin control aumentan exposición y dificultan correcciones. Busque exportaciones, unidades compartidas, bases de datos locales y copias de proveedores. La auditoría debe usar métodos de descubrimiento autorizados y evitar recopilar datos personales innecesarios. Cuando una copia es legítima, determine su responsable, propósito, acceso, método de actualización y retención.

## Gestione acceso y decisiones del ciclo de vida

El acceso debe reflejar las funciones de trabajo y sensibilidad de los datos. Revise definiciones de roles y acceso privilegiado. Un rol de investigación amplio podría necesitar una extracción limitada en vez de todos los registros estudiantiles. Compruebe que los cambios de acceso se aprueban y revisan periódicamente. La clasificación orienta estas decisiones, pero el acceso también depende de propósito y autorización.

La retención debe reflejar necesidad comercial y requisitos aplicables. Conservar registros indefinidamente puede aumentar exposición de privacidad y seguridad. Eliminarlos demasiado pronto puede perjudicar obligaciones y operaciones. El dueño debe entender reglas, capacidades del sistema, respaldos, archivos y eliminación de proveedores. Las excepciones deben documentarse y revisarse.

Al eliminar, verifique que las copias activas y registros pertinentes de proveedores se gestionen adecuadamente. Un trabajo de eliminación debe registrar fallas. Un conjunto en respaldo puede tener un ciclo distinto al de una aplicación activa. La auditoría debe distinguir retención normal de respaldos de almacenamiento duplicado sin control y declarar qué sistemas examinó.

## Revisión práctica del registro estudiantil combinado

El equipo selecciona un campo de estado estudiantil utilizado en informes de ayuda financiera. Identifica el sistema de origen en cada sede, el dueño comercial y el mapeo a la plataforma consolidada. Compara definiciones, prueba una muestra contra evidencia de origen y examina excepciones con valores en conflicto. Inspecciona quién puede cambiar mapeos y si se prueban los cambios.

Después rastrea una exportación de investigación que contiene el campo. Comprueba aprobación, propósito, dueño, clasificación, lista de acceso, método de actualización y retención. Si los valores corregidos manualmente se usan para asesoramiento, la organización debe decidir si las correcciones pertenecen al sistema autoritativo. El auditor informa la brecha de control y gobernanza sustentada por evidencia, no una afirmación general de que toda investigación es inapropiada.

## Informe brechas de gobernanza con contexto

Describa los datos, sistemas, dueño, clasificación y uso afectados. Explique cómo la falta de responsabilidad clara o de linaje preciso afecta decisiones, privacidad, seguridad o retención. Evite decir «los datos no están gobernados» cuando la evidencia se refiere a un solo conjunto. Recomiende propiedad, reglas de manejo, umbrales de calidad o controles del ciclo de vida que atiendan la causa.

## Qué evalúa este objetivo

Busque dueños responsables, clasificaciones utilizables, reglas de calidad, linaje rastreable y decisiones controladas del ciclo de vida. Un buen trabajo de auditoría sigue un elemento significativo a través de sus usos y copias y prueba si las personas pueden tomar y verificar las decisiones correctas.

:::exam-lens Siga datos por sus usos
Elija la respuesta que identifica dueño y propósito, compara clasificación con el contenido real y rastrea calidad, acceso, copias y retención. Una etiqueta de metadatos por sí sola no demuestra gobernanza eficaz de datos.
:::
