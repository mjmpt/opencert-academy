---
exam: github-actions
lang: es
id: ghactions-l-030
title: Haga predecibles las cadenas de herramientas de los ejecutores alojados
summary: Inspeccione la imagen exacta del ejecutor utilizada, fije las versiones de las herramientas importantes, instale
  el software que falte durante la ejecución y reserve las imágenes personalizadas para los ejecutores de mayor tamaño.
---

## Escenario

Una empresa financiera observa que su conjunto de pruebas de integración en Linux pasa el lunes y falla el jueves debido a una discrepancia entre compiladores. El flujo de trabajo utiliza una imagen alojada por GitHub y depende del compilador que esté preinstalado en ese momento. El responsable de lanzamientos necesita encontrar la imagen que realmente se utilizó, estabilizar la cadena de herramientas requerida y decidir si se justifica una imagen personalizada.

## Lo que necesita saber

### Las imágenes alojadas son entornos mantenidos

Un ejecutor alojado por GitHub proporciona a un trabajo una máquina virtual con un sistema operativo, una aplicación de ejecutor, herramientas, paquetes y configuraciones. GitHub mantiene y actualiza estos entornos. Hay imágenes estándar disponibles para Ubuntu Linux, Windows y macOS. El inventario de software no constituye un contrato permanente para cada versión preinstalada: GitHub actualiza semanalmente las herramientas en las imágenes que administra y las etiquetas de imagen como `ubuntu-latest` pueden pasar con el tiempo a una imagen más reciente del sistema operativo estable.

Esto explica por qué «estaba instalado el mes pasado» es una prueba débil durante un fallo. La compilación exacta de la imagen importa. En una ejecución del flujo de trabajo, expanda `Set up job`, luego `Runner Image` y abra el enlace `Included Software`. Ese registro identifica las herramientas del ejecutor que ejecutó ese trabajo. El repositorio runner-images documenta el contenido de las imágenes y los anuncios, pero su rama principal puede reflejar un despliegue posterior a una ejecución determinada. Para diagnosticar una compilación específica, utilice el registro de imagen de esa ejecución.

### Instalación durante la ejecución frente a preinstalación

En muchos flujos de trabajo, instalar o seleccionar una versión en el trabajo es la forma más clara de hacer explícita la intención. Las acciones de configuración pueden seleccionar versiones de herramientas y aceptar parámetros. Un gestor de paquetes o un paso de instalación directa y verificada puede añadir una utilidad que falte. La instalación durante la ejecución es fácil de mantener y funciona en imágenes estándar, pero consume tiempo del trabajo y depende de la red y del origen de los paquetes. Cuando la reproducibilidad importa, la selección de versiones debe ser explícita. No dé por sentado que el nombre de un paquete del sistema o su versión predeterminada se mantendrán estables entre generaciones de imágenes.

Un flujo de trabajo puede especificar explícitamente la etiqueta del sistema operativo y, por separado, solicitar una versión de la herramienta. Son controles distintos. Una etiqueta del sistema operativo acota la familia de imágenes del sistema operativo, pero no congela todos los paquetes de esa imagen. Una acción de configuración de herramientas puede seleccionar el entorno de ejecución del lenguaje, pero no necesariamente fija el compilador, la biblioteca del sistema ni todas las utilidades transitivas. Registre ambos tipos de requisitos cuando ambos afecten a la compilación.

El registro del trabajo debe mostrar las versiones seleccionadas antes de que comience la compilación. Por ejemplo:

```yaml
jobs:
  test:
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: '22.14.0'
      - run: node --version
      - run: npm ci
      - run: npm test
```

Este ejemplo muestra una selección explícita. En un repositorio de producción, siga su política de fijación de acciones, incluido cualquier SHA de confirmación completo que se requiera. `npm ci` utiliza el archivo de bloqueo para instalar el árbol de dependencias; seleccionar Node no sustituye el bloqueo de dependencias. Mantenga en el registro la salida de las versiones de las herramientas para que un operador pueda comparar una ejecución correcta con una fallida.

### Las imágenes personalizadas intercambian trabajo de configuración por gestión de imágenes

Las imágenes personalizadas de los ejecutores alojados por GitHub permiten que una organización prepare una imagen de máquina virtual con herramientas, parches y dependencias aprobados. Según la documentación actual, las imágenes personalizadas solo son compatibles con ejecutores de mayor tamaño. Pueden proporcionar una base coherente y reducir el tiempo de configuración repetida, pero ahora la organización se hace cargo de la construcción de imágenes, la validación, la selección de versiones y las decisiones de despliegue. Una imagen necesita un proceso de aplicación de parches y una forma de identificar qué revisión de imagen utilizó un trabajo.

Utilice una imagen personalizada cuando un entorno estable y preconfigurado resuelva un problema operativo recurrente y el equipo pueda mantener el ciclo de vida de la imagen. No cree una solo para evitar un paso de configuración breve. Si falta una herramienta en una imagen estándar, primero decida si es aceptable instalarla durante la ejecución. Una imagen personalizada puede ser adecuada para una configuración costosa que se repite en muchos trabajos o para una configuración requerida a nivel del sistema. El software preinstalado de los ejecutores alojados estándar y las imágenes personalizadas para ejecutores de mayor tamaño son características distintas.

| Enfoque | Adecuado principalmente cuando | Costo o limitación |
|---|---|---|
| Herramienta preinstalada | Las herramientas comunes ya están en la imagen seleccionada | Las versiones y el contenido de la imagen pueden cambiar |
| Paso de configuración durante la ejecución | Se necesita una versión explícita del lenguaje o de la herramienta por trabajo | Añade tiempo de configuración y depende de los orígenes de instalación |
| Imagen personalizada | Se necesita un entorno de máquina controlado y recurrente | Requiere gobernanza de imágenes y ejecutores de mayor tamaño |

## Cómo funciona en la práctica

El responsable de lanzamientos comienza con la ejecución fallida, abre el trabajo y expande `Set up job` seguido de `Runner Image`. El enlace al software incluido muestra la versión del compilador presente en esa máquina. El responsable la compara con una ejecución correcta y confirma que el flujo de trabajo no tenía una selección explícita del compilador. Esto señala un valor predeterminado preinstalado cambiante como causa plausible, en vez de suponer que un cambio en el código fuente introdujo la regresión.

A continuación, el equipo documenta la versión mínima del compilador admitida y añade un paso de instalación o configuración que la seleccione. Si el compilador se proporciona mediante un gestor de paquetes, el equipo comprueba que el origen de paquetes ofrezca una versión fija y que el comando se comporte de forma coherente en la imagen de Ubuntu seleccionada. Si no existe un paso de configuración compatible adecuado, el flujo de trabajo puede instalar una versión conocida del editor oficial y verificar la descarga antes de ejecutarla. No se deben copiar credenciales ni sumas de verificación de un origen que no sea de confianza.

El flujo de trabajo también cambia `ubuntu-latest` por una imagen de Ubuntu específica y compatible durante el período de estabilización. Esto reduce la exposición a una migración de la etiqueta del sistema operativo, mientras que la selección explícita del compilador controla la dependencia clave de la compilación. El equipo añade un paso que imprime las versiones antes de la compilación, confirma el archivo de bloqueo y ejecuta el mismo trabajo en una solicitud de incorporación de cambios. El registro ahora incluye la familia del sistema operativo, la versión del compilador y el resultado de la instalación de dependencias. El responsable de mantenimiento programa una revisión posterior para pasar deliberadamente a una imagen más reciente del sistema operativo, en lugar de dejar la versión fijada indefinidamente.

Un segundo servicio tiene 40 trabajos paralelos, cada uno de los cuales dedica varios minutos a configurar un SDK con licencia y certificados del sistema. El equipo calcula el tiempo de configuración y lo compara con el esfuerzo de mantenimiento de imágenes. Como la configuración se repite y es a nivel del sistema, evalúan una imagen personalizada en un ejecutor de mayor tamaño. Definen un proceso de versionado y aplicación de parches de la imagen, prueban una imagen candidata con trabajos representativos y registran su identificador en la documentación operativa del flujo de trabajo. Si solo un trabajo necesitara una pequeña utilidad de línea de comandos, la instalación durante la ejecución seguiría siendo más sencilla.

Ante un fallo inexplicable, conserve pruebas suficientes para reproducirlo: revisión del flujo de trabajo, etiqueta del ejecutor, registro exacto del software incluido en la imagen, versiones de las acciones de configuración y versiones de las herramientas impresas. Compare dos ejecuciones campo por campo. El archivo README actual de runner-images puede explicar la política general, pero no debe sustituir el enlace a la imagen de la ejecución exacta. Si existe un aviso de migración, compruebe si cambió el sistema operativo; si sigue siendo el mismo, revise a continuación la configuración de herramientas y el bloqueo de dependencias.

## Errores comunes

- **Tratar `-latest` como una imagen inmutable.** Identifica la imagen más reciente del sistema operativo estable y puede migrar. Fije una versión del sistema operativo cuando sea necesario controlar una migración.
- **Suponer que fijar el sistema operativo congela los paquetes.** Esto acota la familia de imágenes, pero las herramientas de la imagen siguen recibiendo actualizaciones. Seleccione explícitamente las versiones de las herramientas críticas.
- **Leer únicamente el README actual del repositorio.** Puede describir un despliegue posterior. Para el diagnóstico forense, utilice el registro `Included Software` de la ejecución.
- **Instalar una herramienta sin registrar su versión.** Imprima la versión seleccionada y compruebe el origen de instalación para poder comparar fallos posteriores.
- **Crear una imagen personalizada sin asignarle un responsable.** Las imágenes requieren aplicación de parches y gestión de su ciclo de vida. Defina un responsable y un proceso de validación antes de adoptarla ampliamente.

## Enfoque del examen

- Localice en una ejecución del flujo de trabajo las pruebas exactas del software preinstalado.
- Explique por qué pueden cambiar las imágenes de los ejecutores alojados y las etiquetas `-latest`.
- Seleccione la instalación durante la ejecución para un requisito pequeño o específico de un trabajo.
- Reconozca que las imágenes personalizadas requieren ejecutores de mayor tamaño y un proceso de mantenimiento de imágenes.

## Resumen

- Las imágenes alojadas por GitHub incluyen herramientas, pero GitHub actualiza su contenido con el tiempo.
- La sección de imagen de la ejecución del flujo de trabajo aporta pruebas sobre la máquina que lo ejecutó.
- Fije las versiones de las herramientas importantes e imprímalas en los registros para facilitar diagnósticos reproducibles.
- Una etiqueta de versión del sistema operativo no congela todos los paquetes instalados.
- Las imágenes personalizadas pueden estandarizar la configuración, pero requieren gobernanza y están disponibles con ejecutores de mayor tamaño.
