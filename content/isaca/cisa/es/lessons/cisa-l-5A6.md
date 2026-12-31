---
id: cisa-l-5A6
exam: cisa
lang: es
title: Auditar controles de cifrado de información
summary: Una empresa cifra archivos de clientes almacenados, pero el mismo equipo administrativo cambia datos y accede a claves;
  nadie probó su recuperación.
---
:::brief Caso operativo
Una empresa cifra archivos de clientes almacenados. El mismo equipo administrativo puede modificar datos y acceder a claves, y nadie probó recuperar claves. La dirección considera el ajuste de cifrado prueba de protección durante todo el ciclo de vida.
:::

## Entienda qué protege el cifrado

El cifrado transforma información para que no sea legible sin claves o mecanismos criptográficos adecuados. Puede proteger confidencialidad en almacenamiento y transmisión, pero depende de implementación correcta, protección de claves, seguridad de terminales, acceso y procedimientos. Por sí solo no garantiza integridad, evita todo abuso autorizado ni demuestra que un destinatario deba recibir datos.

Identifique información, amenaza, ubicación y etapa. Los datos pueden estar en tránsito, en servidores o dispositivos, y en respaldos o archivos. Determine contra qué protege el cifrado. El cifrado completo de disco ayuda ante pérdida de dispositivo, pero puede no proteger contra usuario autorizado o proceso malicioso después de iniciar sesión.

La afirmación sobre archivos almacenados deja preguntas. ¿Se cubren copias y exportaciones? ¿Quién puede descifrarlos? ¿Puede leerlos un administrador? ¿Cómo se protegen al transferirse y procesarse? Auditoría define límites y prueba una muestra en vez de aceptar etiqueta de producto.

## Revise diseño y uso criptográfico

Revise algoritmos, protocolos, configuraciones y criterios aprobados. La organización debe usar mecanismos vigentes y adecuados según riesgo y requisitos. No invente normas ni suponga que valores predeterminados son apropiados. Compare configuración real con arquitectura y orientación autorizadas.

Compruebe dónde se aplica cifrado y dónde existe texto claro. Aplicaciones pueden cifrar campos, almacenamiento volúmenes y transportes conexiones. Cada método tiene exposición y disyuntivas distintas. Determine si quedan datos legibles en archivos temporales, registros, caché, exportaciones, memoria o sistemas posteriores.

Evalúe integridad por separado. El cifrado puede combinarse con mecanismos para detectar cambios, pero verifique qué ofrece el método y cómo lo valida la aplicación. Un archivo confidencial modificado sin detección puede seguir causando riesgo grave.

## Gobierne propiedad y ciclo de claves

La gestión de claves abarca creación, distribución, almacenamiento, acceso, uso, respaldo, rotación, revocación, recuperación y destrucción. Identifique custodios, dueños de sistemas, administradores y autoridades. Asigne responsabilidades y conserve evidencia de acciones sensibles.

Limite y monitoree acceso a claves. Revise si se mantienen separadas de datos, si se separan funciones administrativas y si alguien puede cambiar y descifrar datos sin supervisión. Evalúe el contexto: algunos sistemas necesitan acceso automatizado y pueden protegerse con identidades restringidas y monitoreo.

Evalúe escenarios de recuperación y pérdida. Sin claves, los datos pueden quedar irrecuperables. Copias de recuperación con acceso amplio pueden debilitar protección. Revise ubicación, acceso, cifrado, pruebas y autoridad. Confirme que los procedimientos funcionen durante la caída del servicio normal de identidad o administración.

La rotación necesita motivo y proceso definidos. Considere cómo se manejan datos antiguos, respaldos, réplicas y servicios dependientes. Puede fallar si aplicaciones dependen de material anterior o archivos carecen de ruta de recuperación. Revise evidencia y excepciones.

## Pruebe implementación y evidencia operativa

Seleccione sistemas y rastree datos desde origen por almacenamiento, transferencia, respaldo y acceso autorizado. Inspeccione configuración, política de claves, registros, aprobaciones y monitoreo. Cuando sea técnicamente apropiado, verifique cifrado activo y acceso restringido, usando pruebas autorizadas que no expongan ni alteren producción.

Compare la población que requiere cifrado con configuraciones e inventarios. Busque excepciones sin cifrado, aplicaciones antiguas, terminales, exportaciones, medios removibles y copias de proveedores. Las excepciones necesitan datos, motivo, duración, salvaguardas y aceptación de riesgo documentados.

Examine alertas e incidentes de falla de cifrado, acceso a clave, vencimiento de certificados, error de descifrado o actividad administrativa inusual. Determine cómo se investiga y restaura el servicio. El cifrado puede crear riesgo de disponibilidad si claves inaccesibles interrumpen procesos. Monitoreo y propiedad deben considerar confidencialidad y continuidad.

| Pregunta de auditoría | Evidencia | Riesgo si no se responde |
| --- | --- | --- |
| ¿Qué datos se cubren? | Clasificación e inventario | Copias importantes quedan fuera |
| ¿Quién puede descifrar? | Política y registros de claves | Acceso privilegiado sin responsabilidad |
| ¿Se pueden recuperar datos? | Pruebas de clave y respaldo | Pérdida de clave vuelve inútiles registros |
| ¿Se gobiernan excepciones? | Aprobación, motivo y revisión | Brecha temporal se vuelve permanente |
| ¿Configuración coincide con política? | Ajustes y cambios | Afirmación de cifrado no se implementa |

## Analice el ejemplo de la empresa

El auditor mapea capacidades del equipo administrativo. Determina si puede cambiar datos, acceder a claves o desactivar registros. Examina aprobación y monitoreo. La combinación puede justificarse, pero el riesgo debe comprenderse y reducirse con revisión independiente, roles limitados u otros controles adecuados.

Un ejercicio de recuperación debe incluir dueños de aplicación y validación comercial. Confirme que se restaura acceso a registros mientras se conserva responsabilidad. Documente si condiciones representan producción y si hubo copias excluidas. Un procedimiento de recuperación no probado no demuestra capacidad.

Una conclusión indica datos y sistemas muestreados, qué protege el cifrado y dependencias de gobernanza de claves. Las recomendaciones pueden mejorar cobertura, separación, revisión, monitoreo, pruebas o excepciones. El seguimiento verifica configuración técnica y proceso operativo.

## Evalúe disyuntivas de recuperación operativa

Los ejercicios de clave deben probar confidencialidad y continuidad. El responsable selecciona datos representativos, obtiene la clave por ruta aprobada, restaura en entorno controlado y verifica acceso por roles autorizados. Registre aprobación y si contenido coincide con registros previstos.

Revise respuesta ante sospecha de clave comprometida. Puede requerir limitar uso, emitir material nuevo, volver a cifrar, actualizar dependencias y conservar acceso a registros históricos. Confirme funciones y secuencia. Un plan de rotación que ignora archivos puede impedir acceso a registros antiguos.

:::exam-lens Siga la gestión de claves y del texto cifrado
Evalúe cobertura, configuración, ciclo de claves, acceso privilegiado, recuperación, monitoreo y excepciones. El cifrado protege cuando claves y dependencias operativas se gobiernan.
:::
