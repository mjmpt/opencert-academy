---
id: cisa-l-4B3
exam: cisa
lang: es
title: Auditar respaldo, almacenamiento y restauración
summary: El tablero de respaldo de una clínica indica éxito, pero la última prueba de restauración no incluyó responsables
  de aplicaciones ni verificó búsquedas de registros de pacientes.
---
:::brief Caso operativo
El tablero de respaldo de una clínica informa éxito. La última prueba de restauración no incluyó responsables de aplicaciones y nunca comprobó si se podían buscar registros de pacientes. Infraestructura dice que el almacenamiento está saludable, pero nadie demuestra que se pueda recuperar un servicio clínico utilizable.
:::

## Comience por requisitos de recuperación

Los controles de respaldo y restauración conservan información y permiten recuperarla después de pérdida, corrupción, error o interrupción. Auditoría empieza por datos y servicios que la gerencia necesita recuperar. Identifique responsables, clasificación, dependencias, retención, prioridades y metas aprobadas. Un trabajo exitoso solo tiene significado frente al resultado esperado.

Mapee datos importantes entre producción, réplicas, repositorios de respaldo, archivos, terminales y proveedores. Confirme qué copias son autoritativas y cómo se propagan cambios. Incluya configuración, claves de cifrado, dependencias de identidad, código y documentación necesarios para restaurar. Un inventario de archivos de base puede omitir lo que hace utilizables los datos.

En la clínica hay señal técnica de éxito, pero no validación de aplicación. Determine qué registros y flujos de pacientes son esenciales, qué punto de restauración es aceptable y en qué secuencia deben volver sistemas. Personal clínico debe definir qué significa «utilizable». Buscar un registro, revisar historial y realizar una actualización de prueba pueden ser pasos, con controles de prueba seguros.

## Evalúe diseño y protección de respaldos

Revise cómo frecuencia y cobertura se relacionan con objetivos de recuperación y cambios de datos. Identifique métodos completos, incrementales u otros, pero concéntrese en resultado, no etiqueta. Examine horarios, alcance, exclusiones, fallas, capacidad y monitoreo. Compruebe si responsables reciben y resuelven fallas con rapidez.

Evalúe protección contra borrado, cambios no autorizados, ransomware y eventos ambientales. Considere separación de accesos administrativos, credenciales, redes, ubicaciones y herramientas de recuperación. Un respaldo bajo la misma identidad comprometida o accesible desde producción puede ser vulnerable al mismo evento. Verifique modelo de acceso real y monitoreo de excepciones.

El cifrado protege confidencialidad, pero restaurar depende de claves y configuraciones válidas. Confirme custodios, procedimientos y separación de funciones. No recomiende cifrado como sustituto de gobernanza de acceso. Una copia geográficamente separada aún puede compartir proveedor, cuenta, plano de control o credencial administrativa que crea riesgo correlacionado.

La retención y eliminación deben seguir necesidad y obligaciones aprobadas. Conservar más no siempre es más seguro; aumenta costo y exposición. Determine copias conservadas, propósito, acceso y eliminación al vencer. Las retenciones legales o de incidentes necesitan dueño y liberación documentada.

## Verifique monitoreo y manejo de excepciones

Un tablero es una interfaz operativa, no una pista de auditoría completa. Compare su estado con registros de trabajo, almacenamiento, alertas y muestras de datos protegidos. Compruebe si se detectan archivos faltantes, ejecución parcial, volumen inusual, demoras y problemas de capacidad. Determine cómo distinguir respaldo vacío válido de falla de recopilación.

Revise excepciones desde detección hasta resolución. Una falla necesita responsable, prioridad, alternativa y evidencia de cierre. Fallas repetidas pueden señalar problema de diseño y no eventos aislados. Examine informes para comprobar que dueños comerciales y responsables de riesgo vean brechas sin resolver.

Rastree datos críticos de muestra por origen, selección, finalización, repositorio, retención y recuperación. Confirme que correspondan al sistema y periodo previstos. Si se afirma inmutabilidad o bloqueo de retención, inspeccione configuración o evidencia independiente en vez de confiar solo en una descripción de producto.

## Pruebe restauración, no solo creación de respaldo

Una prueba debe indicar objetivo, alcance, datos, entorno, dependencias, resultado esperado, participantes y criterios. Según riesgo, pruebe archivo, base, aplicación o servicio más amplio. Leer encabezado de respaldo demuestra menos que restaurar y validar integridad y uso comercial.

Observe si los datos restaurados están completos, son consistentes y se encuentran dentro del punto aprobado. Revise tiempos, conteos, sumas cuando correspondan, comportamiento de aplicación, acceso e interfaces posteriores. Incluya dependencias realistas con controles contra riesgo en producción. Documente límites como proveedores no disponibles o datos simplificados.

Los procedimientos deben poder ejecutarlos las personas asignadas. Revise manuales, contactos, credenciales, secuencia y escalamiento. Un procedimiento correcto puede fallar si falta personal clave o depende del mismo sistema que se recupera. Los ejercicios deben revelar brechas y producir mejoras rastreadas.

| Evidencia | Qué indica | Prueba posterior |
| --- | --- | --- |
| Registro de finalización | Una tarea configurada terminó según el sistema | ¿Cubrió origen y periodo previstos? |
| Inventario del repositorio | Hay objetos de respaldo | ¿Personal autorizado puede recuperarlos independientemente? |
| Registro de restauración | Se ejecutó una restauración | ¿Validó datos el dueño o aplicación? |
| Informe de ejercicio | Se realizó una prueba planeada | ¿Se rastrearon límites y correcciones? |
| Ajustes de retención | Existe un plazo configurado | ¿Copias se protegen, vencen y eliminan como se requiere? |

## Evalúe dependencias y ciclo de almacenamiento

La gestión de almacenamiento abarca capacidad, integridad, disponibilidad, acceso, ubicación, ciclo y dependencias de proveedores. Confirme que pronósticos contemplen crecimiento de producción y copias retenidas. Investigue si alertas de capacidad dan tiempo suficiente y si la falla interrumpe recolección o recuperación.

Para almacenamiento externo o de nube, identifique límite del servicio, responsabilidades del cliente, métodos de exportación, evidencia de acceso y ayuda de recuperación. Un contrato o informe del proveedor aporta evidencia, pero quizá no demuestra que la clínica pueda recuperar sus propios datos en formato utilizable. Evalúe portabilidad, credenciales, capacidad de red y dependencia de herramientas del proveedor.

Revise manejo de medios cuando se usan unidades removibles o transportadas. Determine cómo se identifican, rastrean, protegen, trasladan, almacenan, reutilizan y destruyen. La cadena de custodia puede ser necesaria para registros sensibles o probatorios. Verifique salvaguardas físicas y lógicas del flujo real.

## Llegue a una conclusión para la clínica

Compare requisitos aprobados con cobertura, protección, monitoreo, evidencia de restauración y validación comercial. La prueba actual es incompleta porque ninguna persona clínica confirmó que los registros recuperados sirvan para trabajo requerido. Esto no demuestra que los respaldos sean inutilizables, pero deja una brecha importante de aseguramiento.

Recomiende un ejercicio de restauración basado en riesgo con responsables clínicos y de aplicaciones, criterios explícitos, dependencias y correcciones rastreadas. Muestree fallas y verifique que gerencia conozca brechas pendientes. El seguimiento debe revisar una prueba posterior y confirmar que se puede usar el servicio, no solo que se copiaron datos.

:::exam-lens Siga una copia durante recuperación
Evalúe alcance, frecuencia, protección, monitoreo, retención, restauración y validación comercial. El estado del respaldo es solo una parte de la evidencia de que se puede recuperar información de forma segura.
:::
