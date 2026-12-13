---
exam: github-foundations
lang: es
id: ghf-l-020
title: Haga que Codespaces sea reproducible con contenedores de desarrollo
summary: Use la configuración de contenedores de desarrollo para mantener coherentes las cadenas de herramientas y los pasos
  de configuración cuando los colaboradores creen Codespaces.
---

## Escenario

Un equipo de producto mantiene un servicio creado con Node.js, una base de datos local y un conjunto de pruebas de línea de comandos. Los nuevos empleados dedican su primer día a resolver incompatibilidades entre entornos de ejecución y herramientas que faltan. El propietario del repositorio quiere que los colaboradores comiencen en un entorno en la nube que incluya de manera coherente los requisitos del proyecto.

## Lo que necesita saber

### Un codespace es un entorno de desarrollo alojado

GitHub Codespaces proporciona un entorno de desarrollo alojado en la nube. Un codespace se ejecuta en un contenedor Docker en una máquina virtual. Los desarrolladores pueden conectarse desde un navegador, Visual Studio Code o GitHub CLI, mientras que el contenedor de desarrollo ofrece un entorno Linux. Esto proporciona al colaborador capacidad de cómputo y una terminal sin exigir que el proyecto se ejecute en su propio equipo.

Se puede crear un codespace a partir de una rama o una confirmación de un repositorio, o a partir de una plantilla. Esa flexibilidad permite trabajar tanto en proyectos reales como en experimentos temporales. El entorno en la nube está separado del portátil del usuario, por lo que la elección del editor local no determina el sistema operativo dentro del contenedor. Los desarrolladores aún necesitan autorización y acceso de red adecuado para usar el repositorio y los servicios que requiera el proyecto.

### La configuración del contenedor de desarrollo define un entorno compartido

Un contenedor de desarrollo es un contenedor Docker configurado para proporcionar un entorno de desarrollo. La configuración del repositorio puede definir herramientas y entornos de ejecución para los Codespaces creados a partir de ese repositorio. La ubicación habitual es un directorio `.devcontainer`, con `devcontainer.json` como archivo de configuración principal. Este archivo puede hacer referencia a un Dockerfile o especificar una imagen directamente.

Un repositorio sin su propia configuración de contenedor de desarrollo usa una configuración predeterminada que incluye herramientas comunes. Esto puede bastar para un proyecto sencillo, pero no garantiza que estén disponibles el entorno de ejecución exacto o las dependencias que necesita una aplicación específica. Una configuración propia del proyecto hace explícitas las necesidades compartidas. Puede incluir los marcos de trabajo, las herramientas, las extensiones y el reenvío de puertos necesarios, mientras que las preferencias personales, como los temas, suelen corresponder a la configuración de personalización del usuario.

Los repositorios pueden ofrecer más de una configuración cuando diferentes tareas requieren distintos entornos. Por ejemplo, un servicio de backend y un sitio de documentación pueden necesitar cadenas de herramientas distintas. Si hay varias configuraciones disponibles, el usuario elige una al crear el codespace. Cada codespace usa la configuración seleccionada en lugar de combinar automáticamente todas las configuraciones.

### Es necesario aplicar los cambios

Un cambio en la configuración no modifica mágicamente un entorno que ya está en ejecución. Después de editarla, el colaborador aplica el cambio reconstruyendo el contenedor. La reconstrucción proporciona al codespace un entorno basado en la configuración actualizada. Esto es importante al diagnosticar si falta un paquete porque se modificó el archivo, pero nunca se reconstruyó el contenedor en ejecución.

Un contenedor de desarrollo mejora la reproducibilidad, pero no sustituye la administración de dependencias ni la administración segura. Los equipos aún deben fijar las dependencias de forma adecuada, revisar los scripts de configuración, proteger las credenciales y decidir qué acceso de red necesita el entorno. La configuración como código puede estandarizar el desarrollo; por sí sola, no demuestra que el software instalado sea confiable ni que producción coincida con el entorno de desarrollo.

## Cómo funciona en la práctica

El equipo agrega una configuración al repositorio. Un ejemplo mínimo selecciona una imagen de contenedor de desarrollo existente y una función de configuración del proyecto. La imagen exacta debe coincidir con el proyecto y con las políticas de imágenes que tenga configuradas la organización.

```json
{
  "name": "Service development",
  "image": "mcr.microsoft.com/devcontainers/javascript-node:1-20"
}
```

El propietario del repositorio confirma la configuración en `.devcontainer/devcontainer.json`. Después, un compañero abre el repositorio y crea un codespace. GitHub compila el entorno seleccionado en su máquina virtual alojada. Si más adelante el propietario cambia la imagen o agrega herramientas para el proyecto, confirma la revisión y el usuario reconstruye el contenedor para aplicarla.

Para una configuración más compleja, `devcontainer.json` puede hacer referencia a un Dockerfile en el mismo directorio. El Dockerfile puede instalar paquetes del sistema o copiar scripts de configuración del repositorio. Mantenga esa configuración fácil de entender: cada paso adicional de instalación puede aumentar el tiempo de inicio y agregar otra dependencia a la cadena de suministro. Revise los cambios como código y pruebe la configuración desde un codespace limpio, en lugar de depender únicamente del entorno que un responsable ya haya personalizado.

## Comparación

| Enfoque | Qué proporciona | Ideal para |
| --- | --- | --- |
| Configuración predeterminada | Herramientas comunes en un entorno general | Exploración rápida o un proyecto con requisitos habituales |
| Contenedor de desarrollo del repositorio | Herramientas y entorno de ejecución específicos del proyecto | Incorporación coherente y flujos de trabajo compartidos del proyecto |
| Dotfiles personales o Settings Sync | Preferencias individuales del shell y del editor | Personalización en los entornos de un usuario |

El administrador debe mantener los requisitos del equipo en la configuración del repositorio y dejar los alias o temas personales a cada desarrollador. Esa división mantiene el proyecto accesible para colaboradores con distintas preferencias.

### Mantenga la configuración segura y fácil de mantener

La definición de un entorno de desarrollo forma parte de la cadena de suministro de software del repositorio. Los colaboradores pueden ejecutar comandos durante la creación de la imagen o el inicio del contenedor. Revise los Dockerfiles, las funciones, los scripts del ciclo de vida y las imágenes a las que se hace referencia con el mismo cuidado que otros cambios ejecutables del repositorio. Use solo los elementos de configuración que el equipo comprenda y necesite. Una configuración breve y explícita es más fácil de diagnosticar que una colección de fragmentos de instalación sin revisar.

El propietario del repositorio debe documentar las opciones de configuración admitidas. Si el proyecto tiene un servicio de base de datos, indique cómo lo inicia el colaborador y si es seguro usar datos de ejemplo. No incluya credenciales de producción en un archivo del contenedor de desarrollo. La configuración confirmada en un repositorio puede ser visible para cualquiera con acceso de lectura, así que use la administración de secretos aprobada para las credenciales y las cuentas de prueba.

La reproducibilidad también depende del estado de las dependencias externas. Una configuración que instala la versión más reciente de una herramienta en cada compilación puede comportarse de manera diferente el próximo mes. Cuando la estabilidad sea importante, especifique una versión adecuada y actualícela mediante revisión. Esta es una práctica general de mantenimiento; la propiedad exacta y la sintaxis de la versión dependen de la imagen y la herramienta usadas.

Cuando un codespace no se inicie, diagnostique la secuencia de compilación en lugar de cambiar repetidamente configuraciones que no guardan relación. Inspeccione la configuración seleccionada, la imagen o el Dockerfile referenciados y cualquier resultado de compilación. Confirme que los archivos necesarios existan en las rutas indicadas en la configuración. Si el repositorio ofrece varias configuraciones, compruebe que el colaborador haya seleccionado la prevista para su tarea.

Que un codespace se inicie correctamente tampoco constituye una prueba de implementación en producción. El contenedor está destinado al desarrollo. Puede tener permisos, puntos de conexión de servicios y datos distintos de los de producción. Mantenga la validación de implementación en los procesos reales de CI y publicación del proyecto. Este límite ayuda a evitar la creencia errónea de que un entorno de desarrollo puede usar de forma segura credenciales de producción o validar todas las condiciones operativas.

## Errores comunes

- Suponer que un codespace es un contenedor local. GitHub lo aloja en una máquina virtual.
- Suponer que la imagen predeterminada incluye todas las dependencias del proyecto. Describa los requisitos compartidos en la configuración del repositorio.
- Editar `devcontainer.json` y continuar trabajando en el entorno anterior. Reconstruya el contenedor para aplicar el cambio de configuración.
- Incluir temas y alias personales en la configuración compartida del equipo. Use dotfiles o la configuración del editor para las preferencias personales.
- Agregar scripts de instalación sin revisarlos. Trate la configuración de inicio como código ejecutable y revise sus fuentes y efectos.

## Enfoque del examen

- Describa Codespaces como entornos de desarrollo alojados en la nube.
- Reconozca que los archivos de contenedor de desarrollo del repositorio proporcionan una configuración de proyecto reproducible.
- Ubique la configuración principal en `.devcontainer/devcontainer.json`.
- Distinga los requisitos compartidos del proyecto de la personalización individual del editor.
- Comprenda que los cambios en la configuración pueden requerir reconstruir el contenedor.

## Resumen

- Un codespace se ejecuta en un contenedor dentro de una máquina virtual alojada.
- La configuración del repositorio adapta el entorno a los colaboradores del proyecto.
- `devcontainer.json` es el archivo de configuración principal.
- Las configuraciones predeterminadas permiten empezar rápidamente cuando un repositorio no tiene una propia.
- Reconstruya el contenedor después de cambiar la configuración y revise los scripts de inicio.
