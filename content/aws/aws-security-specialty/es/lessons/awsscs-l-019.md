---
exam: aws-security-specialty
lang: es
id: awsscs-l-019
title: Crear imágenes de cómputo reforzadas y asignar roles a las cargas de trabajo
summary: Establezca una línea base de imágenes repetible y separe los permisos de máquina, tarea y ejecución.
---

## Escenario

Una empresa regional de pagos tiene tres equipos que lanzan instancias EC2 desde imágenes mantenidas manualmente. Una imagen contiene un agente de diagnóstico antiguo y una clave SSH compartida. El equipo de seguridad necesita una línea base controlada y un límite de permisos claro para las aplicaciones.

## Lo que necesita saber

### Trate una imagen como una versión controlada

Una imagen de máquina es un punto de partida, no una prueba de que una carga de trabajo en ejecución siga siendo segura. Una Amazon Machine Image (AMI) de EC2 empaqueta el sistema operativo y el software instalado que se usan para lanzar instancias. Una imagen de contenedor empaqueta un sistema de archivos de aplicación y sus dependencias. Ambas necesitan un propietario, una versión, un registro de revisión y un proceso para volver a crearlas cuando cambie una dependencia o una imagen base.

Una línea base reforzada elimina paquetes y servicios innecesarios, aplica una configuración aprobada y evita incluir credenciales en la imagen. Debe incluir los agentes necesarios para la administración y la supervisión, pero cada agente debe tener un propósito definido. Eliminar un paquete sin comprender sus dependencias puede interrumpir la aplicación de parches o la telemetría. Mantenga reproducible el proceso de creación de imágenes para que un revisor pueda rastrear qué se incluyó en una versión.

EC2 Image Builder automatiza la creación, distribución y mantenimiento de imágenes. Systems Manager puede administrar instancias después del lanzamiento. Estas herramientas resuelven problemas relacionados, pero diferentes. Image Builder crea un artefacto inicial conocido. La administración de la flota observa y modifica los nodos implementados. Un buen proceso usa ambas: crea y prueba una imagen, la implementa gradualmente y luego realiza un seguimiento de la flota activa para detectar desviaciones y comprobar el estado de los parches.

Los controles de imágenes de contenedor también necesitan una canalización. Fije las imágenes base en versiones revisadas, minimice las herramientas incluidas y analice el artefacto resultante. Una etiqueta como `latest` es mutable, por lo que no es un buen identificador para auditorías. Registre el resumen criptográfico inmutable de la imagen asociado con la implementación. Una imagen pequeña no es segura automáticamente, pero suele reducir los paquetes innecesarios y la cantidad que se debe revisar.

### Separe las identidades según su propósito

Un perfil de instancia EC2 proporciona credenciales temporales de rol al software de una instancia. Una carga de trabajo debe obtener credenciales del rol que tiene asignado, en lugar de usar una clave de acceso incluida en una imagen, un archivo de entorno o datos de usuario. La política del rol debe conceder únicamente las acciones y los recursos que necesita la aplicación. Las flotas de aplicaciones no relacionadas no deben compartir un rol amplio solo por comodidad.

Los servicios de contenedores distinguen entre el rol de tarea y el rol de ejecución de tarea. El rol de tarea concede permisos al código que se ejecuta en el contenedor. El rol de ejecución concede permisos que el servicio de contenedores o el agente usa para iniciar la tarea, como extraer una imagen y enviar los registros configurados. Si el código de la aplicación puede usar un rol de ejecución con permisos adicionales, se ha desdibujado el límite del servicio. Mantenga los roles separados e inspeccione tanto las políticas de confianza como las políticas de permisos.

Las funciones de Lambda también tienen un rol de ejecución. La función recibe permisos de ese rol mientras se ejecuta. La identidad de implementación y la identidad de la función son entidades principales distintas. Conceder permisos amplios a un desarrollador no reemplaza un rol de tiempo de ejecución con alcance adecuado, y limitar el rol del desarrollador no limita automáticamente el de la función.

### Evalúe el límite, no solo el nombre de la política

Un rol solo es útil si su relación de confianza permite que el servicio o la entidad principal previstos lo asuman. Luego, su política de permisos restringe lo que puede hacer la identidad que lo asumió. Revise ambas. En EC2, compruebe qué perfil de instancia está asociado y si los procesos de usuario pueden acceder a los metadatos de la instancia. En contenedores, compruebe qué rol está asociado con cada definición de tarea y a qué recursos puede acceder el código de la tarea.

Cuando una carga de trabajo abarca varias cuentas, use un diseño explícito de confianza entre cuentas y una política de recursos cuando el servicio lo requiera. Evite copiar claves de larga duración en la carga de trabajo para eludir la asunción de roles. Las credenciales rotan automáticamente cuando se proporcionan mediante mecanismos de rol compatibles, mientras que una clave estática persiste hasta que alguien la reemplaza o revoca.

## Cómo funciona en la práctica

El equipo de pagos crea una canalización de imágenes EC2 revisada. Esta lanza una instancia temporal de compilación a partir de una imagen base aprobada, aplica un conjunto definido de parches, instala solo los requisitos previos de supervisión y de la aplicación, ejecuta validaciones y publica una AMI con versiones en las cuentas designadas. Las instancias de producción se lanzan desde la versión aprobada y usan un rol limitado a leer una ruta de configuración específica y escribir en una cola de aplicaciones.

Una revisión puede plantear cuatro preguntas concretas: ¿Qué imagen de origen se usó? ¿Qué paquetes cambiaron? ¿Qué pruebas se aprobaron? ¿Qué cuenta y Región recibieron la imagen? Almacene los resultados de la compilación y las pruebas de aprobación junto con el registro de la versión. Si la compilación no supera la validación, no marque la imagen como apta para producción.

En ECS, defina roles separados en la definición de tarea. El rol de ejecución permite que el agente del servicio recupere la imagen y publique registros. El rol de tarea concede a la aplicación solo los permisos necesarios para su actividad. Por ejemplo, un proceso de facturas podría leer un prefijo de objetos cifrados y escribir registros de estado, sin tener permiso para modificar IAM ni administrar su clúster.

Una comprobación de implementación debe comparar los ARN de los roles de la definición de tarea con la lista de roles aprobados. También debe verificar que la referencia de la imagen sea un resumen criptográfico aprobado, no una etiqueta mutable. Después de la implementación, inspeccione la configuración real de la tarea y el comportamiento de la aplicación. Una plantilla correcta puede quedar anulada por un cambio manual posterior o por una ruta de implementación distinta.

### Compare los controles de imágenes y roles

| Control | Propósito principal | Evidencia para la revisión |
| --- | --- | --- |
| Canalización de EC2 Image Builder | Produce una AMI uniforme | Origen, componentes, pruebas, versión, destinos de distribución |
| Controles de flota de Systems Manager | Administra los nodos lanzados | Inventario, asociaciones, estado de parches y cumplimiento |
| Rol de tarea de ECS | Autoriza el código de la aplicación | Relación de confianza y permisos de alcance limitado |
| Rol de ejecución de ECS | Habilita integraciones de inicio del servicio | Permisos para extraer imágenes y para el registro configurado |
| Rol de ejecución de Lambda | Autoriza el código de la función | Asignación entre función y rol, y alcance de los recursos |

### Valide un cambio de privilegios mínimos

Cuando una aplicación informa de un acceso denegado, no resuelva el incidente asociando una política de administrador. Identifique la acción de la API, el recurso y la identidad que realiza la llamada a partir de los registros. Confirme qué rol asumió realmente el proceso. Luego ajuste la declaración de política específica y pruebe la ruta de la aplicación. Si el acceso sigue denegándose, inspeccione la política de confianza, el límite de permisos, la política de la organización y la política de recursos antes de ampliar el conjunto de acciones.

## Errores comunes

- Incluir una clave de desarrollador en una imagen crea una credencial que hereda cada copia. Elimínela, rótela y use un rol asociado.
- Considerar que un análisis de imagen equivale a una revisión de seguridad completa pasa por alto las configuraciones inseguras y los permisos excesivos en tiempo de ejecución. Revise por separado la compilación y la identidad.
- Dar al código del contenedor el rol de ejecución puede exponer permisos de inicio a la aplicación. Use el rol de tarea para el código y el rol de ejecución para las operaciones del servicio.
- Reutilizar un rol en cargas de trabajo no relacionadas dificulta contener incidentes. Separe los roles por aplicación y propósito.
- Suponer que una imagen conforme garantiza que las instancias también lo sean ignora los cambios posteriores al lanzamiento. Supervise la flota activa y vuelva a crear las imágenes desde una línea base limpia.

## Enfoque del examen

- Seleccione procesos de imágenes AMI reforzadas o de imágenes de contenedor que se puedan repetir y validar.
- Distinga un perfil de instancia EC2 de los permisos del rol IAM que proporciona.
- Distinga los permisos de tarea de ECS de los permisos de ejecución.
- Rastree la entidad principal que utiliza el código de la aplicación antes de cambiar una política.
- Combine la procedencia de las imágenes con la visibilidad de la flota en tiempo de ejecución.

## Resumen

- Las imágenes proporcionan un punto de partida revisado, mientras que los controles de flota administran los sistemas implementados.
- Cree imágenes de forma reproducible y mantenga las credenciales fuera de los artefactos.
- Asigne credenciales temporales de rol a las cargas de trabajo en vez de usar claves estáticas.
- Separe los permisos de la aplicación de los permisos de inicio del servicio.
- Verifique tanto la confianza del rol como sus permisos y, luego, supervise la carga de trabajo en ejecución.
