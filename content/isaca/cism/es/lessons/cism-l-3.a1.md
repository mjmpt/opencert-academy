---
id: cism-l-3.a1
exam: cism
lang: es
title: Diseñe arquitectura de seguridad con confianza y flujos de información
summary: Convierta riesgo del servicio en decisiones de identidad, datos, límites y recuperación.
---
## Diseñe desde el servicio y su información

La arquitectura de seguridad expresa cómo se protegen sistemas e información en tecnología que sostiene servicios. Convierte objetivos en patrones, límites y ubicación de controles. Se alinea con arquitectura empresarial y riesgo del servicio. Productos o zonas no bastan si no se explican identidad, uso de datos, dueños y fallos.

La plataforma universitaria combina datos con propósitos distintos. Expedientes apoyan administración; salud apoya investigación; socios envían archivos. La arquitectura muestra qué usuarios y cargas acceden a cada conjunto, cómo circulan datos y qué evita que investigación exponga registros estudiantiles a servicio no relacionado.

Empiece con resultado y restricciones. Identifique dueño, usuarios, activos, deberes, dependencias y necesidad de disponibilidad. Mapee estado actual y objetivo. Si el sistema es nuevo, describa ciclo de datos y supuestos. No seleccione controles antes de comprender rutas.

## Mapee identidad y límites de confianza

Límite de confianza es punto donde se revisan identidad, autorización, protección o responsabilidad: internet, equipos de investigación, socio externo o plano administrativo. El mapa lo muestra y asigna dueño.

En cada límite pregunte quién inicia acceso, cómo valida identidad, permisos necesarios y registro de acción. Identidades humanas y de carga pueden requerir controles distintos. Una tarea no debe usar credenciales humanas duraderas por conveniencia. El socio no hereda supuestos de confianza interna.

Segmentación limita rutas, pero ubicación no prueba autorización. Revise roles de aplicación, identidades de servicio, acceso administrativo y permiso a datos. Explique límites de privilegio y aprobación de cambios. Si socio carga archivos, defina datos permitidos y destino tras validación.

## Proteja información durante su ciclo

La protección depende de clasificación, propósito y sensibilidad. Considere recopilación, transferencia, almacenamiento, procesamiento, uso compartido, archivo y eliminación. Proteger almacenamiento no necesariamente protege exportación o copia analítica. Trace derivaciones, logs, archivos de prueba y respaldos.

La plataforma distingue conjuntos aprobados de investigación de registros administrativos. Define desidentificación, autoridad para reidentificar y validación de datos de socio. Privacidad y negocio aclaran autoridad de uso. Arquitectura diseña acceso y monitoreo, pero no inventa permiso de uso.

Elija controles por amenaza y consecuencia: autenticación, autorización, cifrado, claves, logs, validación y recuperación. Diga objetivo. Si hay cifrado, nombre dueño de clave y dependencias de recuperación. Si hay logs, defina acciones, revisor y retención.

## Incluya fallos en el diseño

Un diseño seguro considera caídas de identidad, red, logs y dependencias externas. Fallo abierto preserva flujo pero puede exponer datos. Fallo cerrado protege, pero detiene procesos. El dueño decide según propósito y riesgo.

Si falla identidad de socio, el pipeline puede poner archivos en cola para validar después, en vez de liberarlos a espacio compartido. Documente quién libera y qué evidencia necesita. Así conserva integridad y evita pérdida.

Recuperación depende de arquitectura. Identifique dependencias y orden. Compruebe protección de copias y si restauración reintroduce permisos obsoletos. La prueba valida servicio empresarial, no solo inicio de componente.

| Vista | Preguntas | Evidencia |
| --- | --- | --- |
| Identidad | ¿Qué usuarios y cargas acceden? | Flujo y roles |
| Datos | ¿Qué cruza límites y por qué? | Flujo y clasificación |
| Operación | ¿Quién cambia, monitorea y soporta? | Responsabilidad y privilegio |
| Fallo | ¿Qué conducta segura sigue? | Escenario y prueba de recuperación |
| Proveedor | ¿Quién opera componente y control? | Límite de servicio y contrato |

## Cree decisiones arquitectónicas útiles

El diagrama sirve si etiquetas y alcance son claros. Incluya dueños, versión, fecha, límite, flujos, dependencias y supuestos. Use vistas para dirección, arquitectura y operación. Ejecutivos ven resultados e impacto; técnicos ven identidades, interfaces y fallos.

Registre decisiones importantes aparte: contexto, opciones, límites, consecuencias y aprobador. Si se aparta de patrón empresarial, documente razón y escale excepción. Si es temporal, fije disparador y fin. Una solución de emergencia no debe volverse diseño permanente sin registro.

Las decisiones mueven riesgo. Centralizar identidad mejora coherencia, pero crea dependencia común. Separar investigación reduce exposición, pero añade complejidad. Analítica de socio reduce infraestructura local y requiere supervisión. Presente compromisos al dueño, no una topología supuestamente segura en todos los casos.

## Pruebe arquitectura con rutas reales

Siga una carga de socio desde verificación, cuarentena y validación hasta almacenamiento, análisis, exportación y borrado. Compare mapa con implementación y asigne dueños. Aparecen límites que diagrama estático oculta.

Pruebe escenarios: cuenta de socio comprometida, investigador exporta a dispositivo personal, identidad falla en fecha límite o logs no están disponibles. El diseño declara qué controles continúan y qué requiere escalamiento humano.

Antes de lanzar, pruebe rutas, destinos aprobados, monitoreo y recuperación. Revise cambios posteriores; nuevos datos, socios o flujos invalidan supuestos.

Documente qué sistema es fuente autorizada para cada atributo. Un inventario, mapa de datos y configuración pueden no coincidir. Defina quién resuelve conflictos y qué evidencia prevalece. Si los expedientes se copian para análisis, el dueño de la copia debe saber si se actualiza, conserva o elimina. Sin ciclo claro, los registros quedan desfasados y los equipos toman decisiones de acceso con información vieja.

La arquitectura también debe cubrir cambios pequeños que alteran confianza. Una nueva API, identidad técnica, ruta de soporte o archivo compartido puede añadir límite aunque el diagrama general no cambie. El proceso de cambio pide actualizar la vista, identificar controles afectados y revisar si el nuevo camino queda monitoreado. Esto evita que el mapa aprobado se convierta en documento decorativo.

Mantenga historial de versiones y cambios aprobados para que respuesta a incidentes pueda reconstruir el diseño vigente.

La revisión periódica confirma que cambios de uso, proveedores y dependencias quedaron reflejados en la vista vigente.

## Aplique el enfoque del examen

Ante arquitectura, identifique objetivos, activos, flujos, identidades, límites, dependencias y fallos. Alinee con capacidades y deberes aprobados. Un control importa si ubicación y dueño atienden riesgo definido.

La respuesta sólida aclara supuestos y valida flujo real. No confunde zonas con control completo ni diagrama con evidencia operativa. Si compromiso afecta negocio, presente opciones al dueño autorizado y documente decisión.

:::brief Revisión de investigación
La universidad separa identidades administrativas y de investigación, valida archivos de socio antes del análisis y limita exportación a ruta revisada. Un ejercicio prueba pipeline y permisos. El registro nombra dueño por límite y condiciones de rediseño.
:::
