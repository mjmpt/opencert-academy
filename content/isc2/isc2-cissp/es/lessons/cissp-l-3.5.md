---
id: cissp-l-3.5
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-3.5
lang: es
title: Vulnerabilidades de las arquitecturas de seguridad y de los elementos de solución
summary: Puntos débiles de los sistemas cliente, servidor, de base de datos, criptográficos, ICS, en la nube, distribuidos, IoT, de microservicios,
  de contenedores, sin servidor, embebidos, de borde y virtualizados.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/82/r3/final
  title: SP 800-82 Rev. 3, Guide to Operational Technology (OT) Security (NIST)
  checked: 2026-11-23
  expect:
  - operational technology
- url: https://csrc.nist.gov/pubs/sp/800/190/final
  title: SP 800-190, Application Container Security Guide (NIST)
  checked: 2026-11-23
  expect:
  - container
- url: https://csrc.nist.gov/pubs/sp/800/145/final
  title: SP 800-145, The NIST Definition of Cloud Computing (NIST)
  checked: 2026-11-23
  expect:
  - cloud computing
- url: https://csrc.nist.gov/glossary/term/aggregation
  title: Aggregation (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - aggregation
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Escenario
Una empresa de suministro de agua conecta su red de control con la red corporativa para que los directivos vean los paneles de producción. Un proyecto de migración a la nube pasa la aplicación de facturación a contenedores y a una base de datos gestionada. Un grupo de producto incrusta una cámara con interfaz web en un producto de consumo. Durante una revisión de diseño, un evaluador dice que los tres comparten un tema: cada arquitectura introduce debilidades que no vienen de errores de código, sino de la forma del diseño. La arquitecta de seguridad tiene que encontrar y reducir esas debilidades según el tipo de arquitectura, y decidir qué corregir, qué compensar y qué aceptar.
:::

## Lo que necesita saber
### Evaluar arquitecturas, no solo código

La evaluación de arquitectura examina componentes, fronteras de confianza, flujos de datos, dependencias y modos de fallo para encontrar debilidades que existen sea cual sea la calidad del código. Las técnicas incluyen la revisión de diseño, el modelado de amenazas, el análisis de riesgos de arquitectura, el análisis de superficie de ataque, las pruebas de penetración contra el diseño y la comparación con arquitecturas de referencia.

### Temas comunes de vulnerabilidad

| Tema | Debilidad | Mitigación |
|---|---|---|
| Punto único de fallo | La caída de un componente detiene todo | Redundancia, conmutación por error, recuperación probada |
| Exceso de confianza entre componentes | El compromiso de uno se extiende | Segmentación, autenticación entre servicios, mínimo privilegio |
| Aislamiento débil o inexistente | Los inquilinos o las capas se filtran entre sí | Separación fuerte, recursos dedicados para cargas sensibles |
| Secretos codificados o compartidos | Una filtración abre muchas puertas | Bóveda, credenciales de corta duración, identidad por servicio |
| Valores por defecto inseguros y gestión expuesta | La interfaz de administración es accesible desde fuera | Red de gestión fuera de banda, MFA |
| Partes sin parches o sin soporte | Vulnerabilidades permanentes | Sustituir, aislar, parchear virtualmente |
| Falta de registro y monitorización | Los ataques pasan desapercibidos | Registro centralizado, reglas de detección |
| Dependencia de la oscuridad | Interfaces ocultas pero desprotegidas | Autenticación y autorización en cada interfaz |

### Fuga de información por diseño

- **Agregación**: combinar elementos de baja sensibilidad para revelar algo sensible, por ejemplo, muchos registros públicos que juntos revelan los hábitos de una persona.
- **Inferencia**: deducir hechos restringidos a partir de los resultados permitidos de las consultas, por ejemplo, estadísticas sobre un grupo pequeño.
- **Canales encubiertos**: rutas no previstas para el flujo de información, por almacenamiento o por temporización.
- Las mitigaciones incluyen restricciones de consultas, tamaños mínimos de grupo, ruido, controles de acceso sobre los agregados y monitorización.

### Sistemas de control industrial y tecnología operativa

Los sistemas SCADA, los sistemas de control distribuido y los controladores lógicos programables (PLC) dirigen procesos físicos. Sus características difieren de las de TI: vida útil larga, necesidades de tiempo real, prioridad de la seguridad, protocolos propietarios y parcheo limitado. La NIST SP 800-82 trata la seguridad de la tecnología operativa (OT). Las debilidades típicas son las redes planas, el acceso remoto sin autenticación sólida y los protocolos sin autenticación. Las mitigaciones son la segmentación de red con una zona desmilitarizada entre TI y OT, flujos de datos unidireccionales cuando sea posible, lista de aplicaciones permitidas, acceso remoto estricto con autenticación multifactor y monitorización ajustada a los protocolos de OT. Los sistemas de seguridad se mantienen independientes de la red de negocio.

### Arquitecturas en la nube

La nube añade un modelo de responsabilidad compartida y nuevas debilidades: almacenamiento o identidades mal configurados, permisos excesivos, consolas de gestión expuestas, API inseguras, preocupaciones sobre el aislamiento de inquilinos, gestión débil de claves y falta de visibilidad. La NIST SP 800-145 define las características esenciales (autoservicio bajo demanda, acceso amplio a la red, agrupación de recursos, elasticidad rápida y servicio medido), los modelos de servicio (IaaS, PaaS, SaaS) y los modelos de despliegue (público, privado, comunitario, híbrido). Mitigue con un acceso centrado en la identidad, barreras, escaneo de configuración, cifrado con claves gestionadas por el cliente cuando haga falta y registro en todas las cuentas.

### Contenedores y microservicios

La NIST SP 800-190 cubre los riesgos de los contenedores: imágenes vulnerables, entornos de ejecución mal configurados, privilegios excesivos, aislamiento débil del núcleo compartido, ajustes inseguros del orquestador y secretos incrustados. Las mitigaciones incluyen escanear y firmar imágenes, usar imágenes base mínimas, ejecutar como no root, sistemas de archivos de solo lectura, políticas de red entre pods, gestión de secretos y acceso restringido al orquestador. La computación sin servidor añade la inyección de eventos y los problemas de permisos de las funciones.

### Internet de las cosas y dispositivos embebidos

Debilidades habituales: credenciales por defecto o codificadas, ausencia de un mecanismo de actualización, protocolos sin autenticación, interfaces de depuración expuestas, criptografía débil y propiedad poco clara. Las mitigaciones incluyen credenciales únicas por dispositivo, actualizaciones firmadas, arranque seguro, segmentación de red, servicios reducidos al mínimo y un compromiso del fabricante de un periodo de soporte.

### Sistemas distribuidos y móviles

Los sistemas distribuidos afrontan problemas de consistencia, confianza y comunicación. La computación móvil y la computación en el borde añaden la pérdida de dispositivos, las redes no confiables y los permisos de las aplicaciones. Use gestión de dispositivos móviles, revisión de aplicaciones, autenticación sólida y almacenamiento cifrado.

### Áreas emergentes

Los flujos de aprendizaje automático pueden sufrir datos de entrenamiento envenenados, robo de modelos y manipulación de instrucciones o entradas. La computación de alto rendimiento, los riesgos cuánticos para la criptografía de clave pública actual y los fallos de los contratos inteligentes en blockchain también aparecen en los temarios. El examen espera conocer los riesgos y los controles típicos, no un detalle especializado profundo.

## Cómo funciona en la práctica

### Revisar el enlace de la empresa de agua

Hallazgos de una revisión del diagrama:

| Hallazgo | Riesgo | Corrección |
|---|---|---|
| Ruta enrutada directa desde la red corporativa a los controladores | Un PC de oficina comprometido puede llegar a los controladores | Cortafuegos con denegación por defecto, historiador en DMZ, sin enrutamiento directo |
| Acceso remoto del proveedor con cuenta compartida y sin MFA | El robo de credenciales da control de acceso | Cuentas personales, MFA, host de salto, grabación de sesiones, acceso con caducidad |
| Estación de ingeniería usada también para el correo | El malware llega a la lógica de control | Estación dedicada y reforzada, sin internet |
| El controlador heredado no se puede parchear | Fallos conocidos quedan abiertos | Aislamiento, lista de permitidos en la frontera, monitorización |
| El sistema instrumentado de seguridad comparte red con el control de proceso | Un fallo afecta a la seguridad | Red y lógica independientes para las funciones de seguridad |

### Un esbozo de segmentación

```
Internet -- cortafuegos -- TI corporativa
                              |
                       cortafuegos (denegación por defecto)
                              |
                       DMZ: réplica del historiador, servidor de parches, host de salto
                              |
                       cortafuegos (denegación por defecto, consciente del protocolo)
                              |
                       Red de control (servidores SCADA, PLC)
                              |
                       Red de seguridad (separada, sin enrutamiento)
```

Los datos fluyen solo desde el control hacia el historiador de la DMZ. Los usuarios de negocio ven los paneles desde la réplica.

### Revisión de diseño del contenedor

Para la aplicación de facturación: escanear las imágenes en el pipeline, firmarlas, desplegarlas con un usuario no root y un sistema de archivos raíz de solo lectura, aplicar políticas de red para que los pods web solo accedan a los pods de la aplicación, guardar los secretos en la bóveda de la plataforma y restringir quién puede cambiar los ajustes del clúster. El acceso a la base de datos gestionada usa puntos finales privados y autenticación basada en identidad, no contraseñas compartidas.

### Comparación de hallazgos de arquitectura

Una revisión de diseño debe registrar el activo afectado, el límite que se atravesó, la condición que permite la debilidad y la consecuencia para el negocio. «El almacenamiento en la nube es arriesgado» es demasiado general para orientar un cambio. «El bucket de exportación de facturación es accesible para una identidad que usan servicios no relacionados» identifica una ruta de acceso que una persona responsable puede probar. Distinga las limitaciones inherentes de los defectos de configuración. Puede que un controlador heredado no tenga una ruta segura para aplicar parches, mientras que una consola de administración expuesta quizá solo necesite una ruta restringida y una autenticación más sólida. El tratamiento puede variar, pero ambos hallazgos necesitan una persona responsable, una fecha límite y evidencia de que el control compensatorio funciona. Vuelva a evaluar después de cambios importantes, porque las nuevas integraciones pueden reabrir un límite que una revisión anterior había cerrado.

:::predict Evidencia: el panel de la empresa de servicios públicos cruza desde TI corporativa a un entorno de control, mientras que el servicio de facturación incorpora contenedores y una base de datos administrada. ¿Qué debe verificar primero la persona evaluadora?
Trace los flujos de datos y los límites de confianza de ambas arquitecturas antes de aceptar la configuración de los componentes como garantía. Para la empresa de servicios públicos, verifique la ruta del historiador, el límite OT y la independencia de las funciones de seguridad. Para facturación, revise la identidad del contenedor, la procedencia de la imagen, los privilegios de ejecución, el acceso a la base de datos y la cobertura de auditoría. Clasifique cada hallazgo según su impacto operativo y pruebe el control pertinente en el límite.
:::

:::warning Errores comunes
- **Suponer que un buen código elimina el riesgo de arquitectura.** Los fallos de diseño persisten.
- **Tratar la OT como si fuera TI.** El parcheo y el escaneo pueden romper procesos. La seguridad va primero.
- **Confiar en el proveedor de nube para todo.** La configuración del cliente sigue siendo su responsabilidad.
- **Ignorar la agregación y la inferencia.** Los elementos individuales parecen inofensivos.
- **Lanzar dispositivos IoT con contraseñas compartidas por defecto.** Los atacantes construyen botnets con ellos.
- **Pasar por alto los planos de gestión.** Las consolas y los orquestadores tienen mucho poder.
:::

:::exam-lens Enfoque del examen
- Identifique debilidades arquitectónicas en un escenario de TI, OT, nube, contenedores o IoT.
- Elija mitigaciones como la segmentación, la DMZ, el acceso remoto sólido, las actualizaciones firmadas y el escaneo de imágenes.
- Explique la agregación, la inferencia y los canales encubiertos.
- Conoce los modelos de servicio y de despliegue de la nube y el modelo de responsabilidad compartida.
- Seleccione controles compensatorios para sistemas que no se pueden parchear.
:::

## Resumen

- Las debilidades de la arquitectura vienen de la estructura: confianza, aislamiento, valores por defecto, dependencias y visibilidad.
- La segmentación, el mínimo privilegio y la monitorización reducen la propagación de un compromiso.
- La OT necesita diseños que pongan la seguridad primero, con una separación estricta entre TI y OT.
- Los riesgos de la nube y de los contenedores se centran en la identidad, la configuración y los núcleos compartidos.
- Los dispositivos IoT necesitan credenciales únicas y actualizaciones firmadas.
- La agregación y la inferencia filtran información aunque los elementos individuales parezcan inofensivos.
