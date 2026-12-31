---
id: cisa-l-5B3
exam: cisa
lang: es
title: Evaluar herramientas y técnicas de pruebas de seguridad
summary: Un escaneo de vulnerabilidades encuentra pocas porque no autentica en servidores clave, pero gerentes tratan el conteo
  bajo como evidencia de corrección completa.
---
:::brief Caso operativo
Un escaneo encuentra pocas vulnerabilidades porque no puede autenticarse en servidores clave. Gerentes consideran el conteo bajo evidencia de corrección. Seguridad no concilió alcance, credenciales, exclusiones ni inventario.
:::

## Elija una prueba para una pregunta definida

Las pruebas de seguridad usan herramientas y técnicas para evaluar controles, debilidades y exposición. Una herramienta genera evidencia dentro de su alcance y capacidades; no determina automáticamente la conclusión. El auditor define primero pregunta, activos, criterios, autorización e impacto tolerable.

Cada técnica responde preguntas diferentes. Revisión de configuración compara ajustes con requisitos. Escaneo identifica debilidades conocidas bajo condiciones especificadas. Prueba de penetración puede explorar impacto de combinar debilidades seleccionadas. Revisión de código examina implementación. Simulación social evalúa procesos humanos. Entrevistas y documentos aportan contexto, pero no prueban operación técnica por sí solos.

Elija métodos según riesgo, criticidad, entorno y tolerancia de cambio. Una prueba productiva necesita coordinación para evitar interrupciones. Un entorno de prueba puede diferir. Documente límites, supuestos y activos excluidos para que interesados entiendan lo que respaldan resultados.

## Gobierne autorización y alcance

Las pruebas necesitan aprobación escrita, límites, contactos, horario, métodos permitidos, manejo de datos y condiciones de detención. Defina sistemas, cuentas, redes, proveedores y entornos incluidos. Confirme autoridad para probar servicios alojados o de terceros y requisitos del proveedor.

Compare alcance con inventario y mapa de servicio. Revise exclusiones, destinos inaccesibles, segmentos no probados y requisitos de credencial. En este caso, no se probaron servidores clave con autenticación. La limitación debe ser visible antes de usar el bajo conteo para decidir.

Proteja información de pruebas. Los resultados revelan arquitectura sensible o debilidades explotables. Revise almacenamiento, distribución, retención, acceso y eliminación segura. Confirme que se escalen problemas críticos y que testers conozcan ruta. El plan debe explicar cómo controlar impacto productivo.

## Valide herramientas y ejecución

Revise selección, configuración, actualizaciones, credenciales, complementos, perfiles y salidas. Determine competencia de operadores y conocimiento de límites. Compare ajustes con plan e inspeccione errores, activos inaccesibles y verificaciones omitidas.

Para escaneos, evalúe cobertura autenticada y no autenticada, puntos de red, descubrimiento, exclusiones y frecuencia. Confirme suministro seguro y permisos adecuados de credenciales. Sin credenciales pueden omitirse configuración local y parches. Privilegios excesivos también generan exposición.

Pruebe hallazgos y ausencias. Valide resultados manualmente o con evidencia independiente. Revise falsos positivos y negativos, duplicados, gravedad y estado de corrección. Un hallazgo cerrado necesita nueva prueba u otra evidencia de resolución.

## Interprete resultados con contexto

Una puntuación de gravedad orienta prioridad, pero no decide riesgo. Considere explotación, exposición, datos, criticidad, controles compensatorios y amenaza. Asigne responsables y fechas. Las excepciones necesitan aprobación y reconsideración periódica.

Un informe limpio puede indicar buenos controles, alcance incompleto, detección débil o prueba inadecuada. Compare resultados con inventarios, configuraciones, incidentes, cambios y evaluaciones. Busque brechas inexplicadas. Informe cobertura y límites, no solo totales.

| Evidencia de prueba | Qué respalda | Qué no demuestra por sí sola |
| --- | --- | --- |
| Resumen de escáner | Hallazgos del alcance configurado | Cobertura completa de activos |
| Registro autenticado | Acceso a algunos detalles locales | Prueba correcta de cada ajuste |
| Informe de penetración | Resultados de rutas definidas | Ausencia de otras rutas explotables |
| Ticket de corrección | Se registró una acción | Se desplegó y verificó la solución |
| Reprueba | El problema seleccionado no se reprodujo | Se resolvieron debilidades relacionadas |

## Llegue a conclusión basada en evidencia

Para servidores, concilie destinos con inventario y verifique autenticación. Revise exclusiones y errores. Seleccione sistemas para comparar configuración y corrección con estado desplegado. Pregunte qué debía demostrar el conteo y si gerencia conocía límites.

Informe si el programa está autorizado, basado en riesgo, técnicamente confiable y vinculado con corrección. Si la cobertura está incompleta, indique población afectada y efecto decisorio. Recomiende escaneo autenticado, conciliación, informes claros o validación independiente. El seguimiento confirma prueba y acciones.

## Evalúe priorización y cierre de correcciones

Las pruebas sirven si generan acción informada. Revise responsables, gravedad, fechas, aceptación y escalamiento. Compare cola con criticidad y exposición. Una debilidad de puntuación baja en servicio expuesto puede necesitar atención antes que una puntuación mayor en activo aislado, según contexto y salvaguardas.

Muestree hallazgos cerrados y verifique cambio en entorno objetivo. Compruebe condiciones de repetición y otras instancias afectadas. Si se aceptó riesgo, revise aprobación, activos, fecha de vencimiento o reevaluación y controles compensatorios. Los asuntos de alto impacto atrasados deben llegar a gerencia.

Para el escaneo no autenticado, pregunte si se demoró corrección por malinterpretar cobertura. Compare distribución del informe con éxito de credenciales, responsables y estado de parches. «No se encontró» no debe confundirse con «no existe debilidad».

## Concilie evidencia con propiedad de activos

El informe identifica activos de forma reconocible para sus responsables. Compare nombres, direcciones, identificadores de nube y tiempos con inventario vigente. Resuelva duplicados o retirados y omisiones por direcciones dinámicas. Asigne resultado al equipo que puede cambiar el sistema.

Proteja credenciales de las herramientas. Limítelas, guárdelas de forma aprobada, rótelas y retírelas después. Inspeccione registros para que secretos no aparezcan en informes ni scripts compartidos. Una prueba completa puede crear otro problema si expone credenciales.

## Informe confianza y alcance

Indique fecha, entorno, métodos, exclusiones, estado de credenciales y límites importantes. Presente hallazgos de manera útil sin revelar detalles explotables a audiencia amplia. Distinga debilidad confirmada, condición sospechada y área no probada. Así se evita tratar evaluación parcial como aseguramiento completo.
 Los métodos también pueden generar evidencia engañosa si se ejecutan sin considerar el comportamiento del sistema. Una ventana de mantenimiento, balanceo de carga o regla de exclusión puede alterar lo que ve el escáner. Compare el perfil del escaneo con la configuración aprobada y revise si un cambio reciente afectó resultados. Para pruebas de penetración, examine autorización, reglas de participación, protección de datos, límites de impacto y comunicación de hallazgos críticos. El equipo debe separar una limitación metodológica de una debilidad confirmada. Cuando se utilicen proveedores de pruebas, confirme la competencia, independencia, tratamiento de datos y trazabilidad de hallazgos. La selección de herramienta no sustituye un objetivo claro ni una evaluación profesional de resultados.
:::exam-lens Pruebe la prueba misma
Evalúe objetivos, autorización, alcance, configuración, competencia, calidad de evidencia, límites y seguimiento. El resultado de herramienta respalda aseguramiento solo si se entienden método y cobertura.
:::
