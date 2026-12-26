---
id: awsscs-l-020
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-infra-3.2
lang: es
title: Encuentre vulnerabilidades de cómputo y gestione el cumplimiento de parches
summary: Combine los hallazgos de imágenes y del entorno de ejecución con una implementación de parches controlada y evidencia de cumplimiento
  significativa.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain3.html
  title: 'Content Domain 3: Infrastructure Security'
  checked: '2026-12-13'
  expect:
  - Scan compute resources for known vulnerabilities
  - Deploy patches across compute resources to maintain secure and compliant environments
- url: https://docs.aws.amazon.com/AmazonECR/latest/userguide/image-scanning.html
  title: Scan images for software vulnerabilities in Amazon ECR
  checked: '2026-12-13'
  expect:
  - Amazon ECR integrates with Amazon Inspector to provide automated, continuous scanning of your repositories
  - 'Basic scanning provides the following:'
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/patch-manager.html
  title: AWS Systems Manager Patch Manager
  checked: '2026-12-13'
  expect:
  - automates the process of patching managed nodes
  - patch compliance data represents a point-in-time snapshot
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
Una empresa de medios detecta una falla crítica en una biblioteca incluida en una imagen que usan varios servicios. La misma cuenta tiene instancias EC2 antiguas a las que les faltan actualizaciones del sistema operativo. El equipo de respuesta necesita identificar la exposición, aplicar parches de forma segura y mostrar qué sistemas siguen en riesgo.
:::

## Lo que necesita saber

### Diferencie los hallazgos de artefactos de los hallazgos del entorno de ejecución

Un proceso de gestión de vulnerabilidades debe cubrir lo que está a punto de implementarse y lo que ya está en ejecución. El análisis del registro de contenedores identifica componentes vulnerables en las imágenes almacenadas. El análisis básico de Amazon ECR cubre vulnerabilidades del sistema operativo. El análisis mejorado se integra con Amazon Inspector y cubre vulnerabilidades de paquetes del sistema operativo y de lenguajes de programación. El análisis mejorado puede ejecutarse al publicar una imagen o de forma continua, por lo que la nueva información sobre vulnerabilidades puede actualizar los hallazgos después de que se publique una imagen.

Un hallazgo del registro no demuestra que una carga de trabajo en ejecución sea explotable. Sí establece que un artefacto contiene un paquete con una vulnerabilidad conocida y que debe evaluarse antes de promoverlo. A la inversa, una imagen que superó un análisis el mes pasado puede volverse relevante cuando se divulga una nueva vulnerabilidad. El análisis continuo ayuda a identificar ese cambio de contexto. Las imágenes archivadas no se pueden analizar hasta que se restauren, por lo que una organización debe comprender cómo afectan las políticas del ciclo de vida de las imágenes a la evidencia.

Amazon Inspector puede descubrir vulnerabilidades en recursos de cómputo compatibles, incluidas instancias EC2, imágenes de contenedores y funciones de Lambda. El alcance de la evaluación depende de la habilitación del servicio, la cobertura de los recursos y el método de descubrimiento compatible. La supervisión del entorno de ejecución de GuardDuty aborda el comportamiento sospechoso en tiempo de ejecución. Estas señales responden preguntas diferentes: un escáner de vulnerabilidades informa de debilidades conocidas; la detección en tiempo de ejecución identifica actividades que pueden indicar un compromiso. Ninguna sustituye a la otra.

Priorice los hallazgos según su explotabilidad, exposición, importancia empresarial y controles compensatorios. Un problema grave en una biblioteca de un servicio expuesto a Internet puede requerir una solución más rápida que el mismo paquete en un entorno de compilación aislado. Conserve el identificador del hallazgo, el artefacto o recurso afectado, el propietario, la decisión y la evidencia de corrección. Una etiqueta de gravedad por sí sola no constituye un plan de respuesta completo.

### Defina qué significa el cumplimiento de parches

Systems Manager Patch Manager aplica actualizaciones a los nodos administrados de acuerdo con una línea base de parches o una lista de anulación de instalación. Una línea base define qué parches están aprobados, posiblemente por clasificación, gravedad, inclusión o rechazo explícitos y demora de aprobación. Por lo tanto, el cumplimiento refleja la política elegida por la organización. Un nodo que cumple con una línea base tiene los parches aprobados por esa línea base, pero esto no establece que el nodo sea seguro en todos los aspectos.

Un análisis informa sobre los parches que faltan sin instalarlos. Una operación de análisis e instalación aplica los parches faltantes que cumplen las reglas de la línea base. Esta diferencia es útil para el control de cambios. Los equipos pueden analizar primero, revisar el impacto y la ventana de mantenimiento, y luego instalar mediante una operación aprobada. Para una emergencia crítica, una organización puede optar por un proceso acelerado más acotado, pero debe registrar el alcance, las pruebas y las consideraciones de reversión.

Patch Manager no prueba los parches antes de ponerlos a disposición. Tampoco realiza actualizaciones a versiones principales del sistema operativo. La migración a una versión principal requiere un plan, una validación y un enfoque de implementación independientes. La automatización de parches no debe confundirse con las pruebas de compatibilidad de aplicaciones.

Los informes de cumplimiento de parches son instantáneas de la operación exitosa más reciente. Compruebe la hora de captura antes de presentar un panel como actualizado. Un resultado verde de un análisis antiguo puede omitir instancias lanzadas posteriormente o sistemas que dejaron de informar. La cobertura y la actualidad forman parte de la evidencia.

### Cierre el ciclo desde el hallazgo hasta la corrección verificada

Un flujo de trabajo de gestión de vulnerabilidades debe conectar el escáner con el propietario del sistema y la canalización de implementación. En el caso de un contenedor, reconstruya la imagen a partir de una base o dependencia corregida, analice el nuevo artefacto e implemente su resumen criptográfico. En EC2, pruebe el parche en un entorno representativo y luego aplíquelo mediante un calendario controlado. Después, confirme que el recurso informa la versión esperada y que el escáner ya no informa del componente afectado.

No todas las correcciones consisten en actualizar un paquete. Una debilidad de configuración puede requerir cambiar la configuración de lanzamiento, los permisos de roles, la exposición de red o el comportamiento de la aplicación. Registre los riesgos aceptados junto con un propietario, una fecha de vencimiento o revisión y un control compensatorio. No marque un hallazgo como resuelto porque se haya cerrado un ticket.

## Cómo funciona en la práctica

La empresa de medios utiliza el análisis mejorado de ECR para sus repositorios de producción y la cobertura de Inspector para las cargas de trabajo implementadas. Un hallazgo hace referencia a una versión de biblioteca en el resumen criptográfico de producción actual. El propietario del servicio reconstruye la imagen con una versión aprobada, ejecuta las pruebas, revisa los resultados del análisis y realiza una implementación gradual. El registro de lanzamiento vincula el resumen criptográfico con la implementación para que los investigadores puedan encontrar las tareas afectadas si surge otro problema.

Para la flota de EC2, primero verifique la cobertura de nodos administrados por Systems Manager. Agrupe los nodos por aplicación, entorno y ventana de mantenimiento. Use una línea base que refleje las clasificaciones y la demora aprobadas por la organización. Ejecute una operación de análisis, revise las actualizaciones faltantes e instálelas en un grupo canario. Supervise el estado del servicio antes de extender la implementación al resto de la flota.

Un registro operativo útil incluye la versión de la línea base, la hora de la operación, el conjunto de destinos, los nodos con errores, el comportamiento de reinicio y la validación posterior al cambio. Si no se puede acceder a un nodo, no considere que la mayoría de los nodos que tuvo éxito representa el cumplimiento total. Restablezca la conectividad de administración o documente una excepción con un propietario y una fecha de seguimiento.

### Compare los controles de detección y corrección

| Control | Qué detecta o cambia | Uso operativo |
| --- | --- | --- |
| Análisis básico de ECR | CVE de paquetes del sistema operativo en imágenes | Análisis al publicar o comprobaciones manuales |
| Análisis mejorado de ECR | Vulnerabilidades de paquetes del sistema operativo y de lenguajes de programación | Hallazgos continuos o análisis al publicar |
| Amazon Inspector | Hallazgos en recursos de cómputo compatibles | Priorizar y hacer seguimiento de recursos vulnerables implementados |
| Supervisión del entorno de ejecución de GuardDuty | Actividad sospechosa en tiempo de ejecución | Investigar comportamientos que pueden indicar un compromiso |
| Análisis de Patch Manager | Parches faltantes según una línea base | Evaluar la exposición sin instalar actualizaciones |
| Análisis e instalación de Patch Manager | Instala los parches aprobados que faltan | Corregir nodos administrados bajo controles de cambios |

### Solucione resultados obsoletos o ausentes

Si faltan hallazgos, compruebe la habilitación del servicio, la cobertura de recursos compatibles, la configuración de análisis del repositorio y si el artefacto está archivado. Para el estado de los parches, compruebe si el nodo está administrado, si la operación se completó correctamente y cuándo se capturó su instantánea de cumplimiento. La falta de un resultado puede indicar falta de cobertura y no ausencia de vulnerabilidades.

:::predict El resumen criptográfico de la imagen de producción actual tiene un hallazgo crítico en una biblioteca, y varios nodos EC2 muestran cumplimiento de parches según una operación antigua. ¿Qué pruebas hacen falta antes de informar que se corrigió?
Vincule el hallazgo con el resumen criptográfico desplegado y los servicios afectados, reconstruya y pruebe una imagen aprobada, y luego confirme el despliegue de su nuevo resumen y los resultados actualizados del análisis. Para EC2, compruebe la cobertura de los nodos administrados y la hora de cada instantánea de cumplimiento, ejecute un análisis actual con la base aprobada y despliegue los parches mediante una instancia canaria y un proceso de mantenimiento controlado. Verifique la versión real del paquete y el estado del servicio después del cambio. No describa la flota como libre de problemas si faltan nodos, no están disponibles o solo figuran en datos de cumplimiento obsoletos.
:::

:::warning Errores comunes
- Considerar que un análisis exitoso de una imagen constituye una aprobación permanente ignora las vulnerabilidades divulgadas posteriormente. Use un enfoque que actualice los hallazgos después de la publicación.
- Equiparar el cumplimiento de parches con la seguridad general pasa por alto la identidad, la configuración y la exposición. Mantenga esos controles en líneas de revisión separadas.
- Instalar de inmediato todas las actualizaciones disponibles puede interrumpir las cargas de trabajo. Use líneas base, grupos canarios y validación del estado.
- Esperar que Patch Manager realice una actualización principal del sistema operativo confunde la aplicación de parches con la migración. Planifique las actualizaciones como un cambio independiente.
- Cerrar una excepción sin comprobar el recurso real deja la exposición sin resolver. Confirme la versión corregida o conserve una decisión de riesgo documentada.
:::

:::exam-lens Enfoque del examen
- Elija un tipo de análisis que cubra las clases de paquetes y los plazos necesarios.
- Distinga los hallazgos de vulnerabilidades conocidas del comportamiento sospechoso en tiempo de ejecución.
- Use líneas base de parches para definir el cumplimiento y comprenda sus límites.
- Elija entre solo análisis y análisis e instalación según los requisitos del cambio.
- Compruebe la cobertura de administración y la actualidad de los hallazgos antes de concluir que una flota está libre de problemas.
:::

## Resumen

- Analice los artefactos antes de implementarlos y vuelva a evaluarlos a medida que cambien los datos sobre vulnerabilidades.
- Use la detección en tiempo de ejecución para investigar comportamientos, no como sustituto del análisis de vulnerabilidades.
- El cumplimiento de parches se define mediante la línea base aprobada y la operación exitosa más reciente.
- La automatización de parches no prueba los cambios ni realiza actualizaciones principales del sistema operativo.
- Verifique la corrección en el recurso realmente implementado y conserve la evidencia.
