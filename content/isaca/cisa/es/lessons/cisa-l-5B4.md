---
id: cisa-l-5B4
exam: cisa
lang: es
title: Evaluar herramientas y operaciones de monitoreo de seguridad
summary: La consola recibe eventos de servidores, pero registros de identidad se retrasan y la cola de alertas no tiene responsable
  de fin de semana.
---
:::brief Caso operativo
La consola recibe eventos de servidores centrales, pero los registros de identidad se demoran y la cola no tiene responsable documentado para fines de semana. El gerente dice que el monitoreo está centralizado, aunque analistas no vinculan de forma confiable autenticación con cambios de servidor.
:::

## Defina resultados de monitoreo

El monitoreo recoge y evalúa información para detectar actividad sospechosa, fallas de control o condiciones que requieren respuesta. Debe respaldar decisiones oportunas y exactas. Herramientas agregan eventos y generan alertas, pero responsabilidad, calidad de datos, casos de uso y respuesta determinan eficacia.

Comience con activos críticos, amenazas, objetivos y escenarios. Identifique qué detectar, cuándo y quién actúa. Monitorear cambios privilegiados puede requerir otras fuentes y escalamiento que detectar malware. Relacione resultados con riesgo e impacto comercial.

La consola centralizada no garantiza cobertura. Los datos de identidad se retrasan y no se vinculan bien con cambios de servidores. Auditoría examina fuentes, tiempos, contexto de identidad, reglas, responsables y respuesta.

## Evalúe cobertura de fuentes y calidad de datos

Inventaríe fuentes y compare con arquitectura, activos, identidad, aplicaciones, nube, red, terminales y proveedores. Identifique fuentes faltantes u obsoletas y sistemas que no generan eventos esperados. Confirme que fallas de recopilación se monitoreen y asignen.

Revise campos, tiempos, identificadores, gravedad y retención. Tiempo e identidad consistentes ayudan a reconstruir actividad. Determine sincronización, demora y pérdida de contexto en normalización. Compare registros originales con consola.

Evalúe protección y acceso. Los datos pueden incluir información sensible. Revise quién ve, altera, exporta o elimina; cómo se registran acciones administrativas y cómo retención respalda investigación. La plataforma de monitoreo puede ser un objetivo valioso.

## Evalúe casos de detección y alertas

Un caso de uso define conducta, fuentes, lógica, umbral, gravedad, dueño y respuesta. Revise correspondencia con amenazas, arquitectura y procesos vigentes. Una regla copiada puede generar ruido u omitir conducta pertinente.

Inspeccione cambios, pruebas, ajuste y aprobación de reglas. Determine evaluación de falsos positivos y negativos. Menos alertas puede reflejar mejor ajuste o menor detección. Compare desempeño con incidentes, pruebas y comentarios de analistas.

La gravedad orienta acciones, pero no reemplaza criterio. Revise prioridad, objetivos de respuesta, escalamiento y cobertura fuera de horario. La cola de fin de semana no tiene dueño. Determine si proveedor o equipo de guardia responde y pruebe entrega. Sin receptor responsable, es solo un buzón.

## Siga alertas por la investigación

Muestree alertas de creación a cierre. Revise acuse, triage, recopilación, escalamiento, contención, disposición y lecciones. Confirme justificación y que patrones recurrentes lleguen a gerencia. Inspeccione casos reducidos o suprimidos.

Analistas necesitan contexto y autoridad. Revise guías, capacitación, personal y límites con respuesta, operaciones, privacidad y proveedores. Determine si pueden aislar dispositivo, deshabilitar cuenta o pedir acción urgente y quién aprueba medidas disruptivas.

Si identidad llega tarde, pruebe efecto en investigación. Compare tiempos de origen, ingesta y alerta. Determine si la plataforma monitorea su propia salud. Establezca qué investigaciones pueden quedar incompletas y qué fuentes compensan.

| Capa de monitoreo | Evidencia | Prueba de auditoría |
| --- | --- | --- |
| Fuentes | Inventario, conectores, eventos | ¿Están representados activos críticos? |
| Integridad | Tiempos, identificadores, accesos | ¿Se pueden confiar y correlacionar eventos? |
| Detección | Casos, ajuste, pruebas | ¿Se cubren escenarios pertinentes? |
| Operación | Cola, guardias, casos | ¿Toda alerta llega a responsable? |
| Mejora | Tendencias, lecciones, reglas | ¿La evidencia cambia el monitoreo? |

## Evalúe acuerdos con proveedores

Si se externaliza monitoreo, revise alcance, horario, acceso, escalamiento, retención, cooperación y rendimiento. Determine qué inspecciona el cliente y qué depende de informes. La organización debe saber si se detectan y atienden eventos críticos.

Compare compromisos con operación. Examine alertas, tiempos, casos abiertos y acceso del proveedor. Confirme recepción oportuna para decidir. Un informe que cuenta tickets quizá no muestre si las fuentes correctas se recopilaron o si investigaciones funcionaron.

## Forme una conclusión

Evalúe cobertura, calidad, diseño de detección, manejo de alertas, personal, proveedor y mejora. No mida solo cantidad de herramientas o alertas. Indique qué probó y qué evidencia faltaba.

En el caso, determine si demora de identidad y falta de responsable crean brechas. Recomiende monitoreo de salud, correlación, guardia definida y pruebas de identidad a servidor. El seguimiento revisa cronologías y casos reales.

## Pruebe confiabilidad del servicio de monitoreo

Las plataformas tienen dependencias: colectores, capacidad, conectividad, tiempo, almacenamiento y conmutación. Determine si se detecta una fuente que deja de enviar. Siga un evento conocido desde origen por consola, regla, cola y caso. Mida demoras frente a necesidades.

Revise mantenimiento e interrupciones de ingesta. Una fuente puede quedar desconectada durante cambio aprobado, pero la brecha debe verse y cerrarse. Compruebe uso de fuentes alternativas y declaración de evidencia faltante. La disponibilidad de monitoreo entra en continuidad porque un incidente puede coincidir con una falla de plataforma.

Para la cola, inspeccione calendario, contactos, proveedor y acuses reales. Pida a la persona de guardia explicar entrega de alerta grave. Un rol nombrado no basta si el contacto falla o carece de autoridad. Un ejercicio puede validar entrega sin generar alerta productiva no controlada.

## Revise personal y carga de analistas

Examine volumen, personal, capacidades, antigüedad de cola, escalamiento y casos sin asignar. Un equipo puede cumplir respuesta cerrando alertas débiles mientras investigaciones complejas esperan. Muestree cerradas y abiertas, compare gravedad y pregunte cómo se prioriza. La gerencia debe conocer si cobertura o carga amenazan la revisión oportuna.
 Una regla de detección puede depender de campos normalizados o una secuencia entre fuentes. Verifique que la transformación no elimine usuario, dirección de origen, recurso o tiempo necesarios para investigar. Pruebe al menos un caso esperado y uno que debería quedar fuera para comprobar sensibilidad y ruido. Revise cómo se aprueba una excepción temporal a una regla y quién la restablece al vencer. Si el equipo suprime una alerta repetida, solicite evidencia de que comprendió la causa y conservó otra vía de detección. La dirección debe ver brechas de cobertura y fuentes silenciosas, no solo el total mensual de alertas. Estos detalles ayudan a distinguir una herramienta instalada de una capacidad de monitoreo operativa.
:::exam-lens Siga un evento desde fuente hasta acción
Evalúe integridad de fuentes, datos, casos, propiedad de alertas, investigación, escalamiento y mejora. La recopilación central solo sirve si permite decisiones oportunas.
:::
