---
exam: github-actions
lang: es
id: ghactions-l-020
title: Seleccione un tipo de acción personalizada para el trabajo
summary: Compare las acciones de JavaScript, contenedor de Docker y compuestas según sus necesidades de ejecución y empaquetado.
---

## Escenario

Un equipo de software tiene tres repositorios que repiten las mismas comprobaciones de notas de la versión. Una comprobación solo necesita comandos de shell que ya están disponibles en el ejecutor. Una segunda requiere una biblioteca del sistema específica, mientras que una tercera llama a las API de GitHub y debe ejecutarse en Linux, macOS y Windows. El ingeniero de plataforma debe elegir tipos de acciones que empaqueten cada requisito de forma adecuada, sin tratar cada paso repetido como si planteara el mismo problema de implementación.

## Lo que necesita saber

### Una acción es una tarea reutilizable

Una acción es una tarea individual que un flujo de trabajo puede combinar con otros pasos para completar un trabajo. Una acción personalizada puede interactuar con un repositorio, usar las API de GitHub o llamar a otra API disponible. Puede definir entradas, salidas y variables de entorno. El archivo de metadatos de la acción declara cómo debe invocarla GitHub, y su nombre de archivo es `action.yml` o `action.yaml`; GitHub documenta `action.yml` como la forma de escritura preferida.

Hay tres tipos de acciones personalizadas que debe reconocer: JavaScript, contenedor de Docker y compuesta. Seleccione el tipo según el límite de ejecución que requiera el trabajo. Una acción compuesta agrupa varios pasos del flujo de trabajo en una sola llamada a la acción. JavaScript ejecuta código directamente en el ejecutor. Una acción de Docker empaqueta código con un entorno de contenedor y está limitada a ejecutores Linux. Estas diferencias afectan la portabilidad, las dependencias y la sobrecarga de ejecución.

### Las acciones compuestas empaquetan pasos

Una acción compuesta resulta útil cuando un equipo quiere empaquetar varios pasos existentes del flujo de trabajo, como configurar una herramienta local, ejecutar una comprobación y escribir un resumen. Reduce la repetición de YAML y mantiene el trabajo como una secuencia de pasos ejecutados por el ejecutor. No proporciona una imagen de sistema operativo independiente. El ejecutor debe tener las herramientas necesarias para esos pasos, o la acción debe instalarlas.

Los metadatos de las acciones compuestas usan `runs.using: composite`, con los pasos individuales debajo de `runs.steps`. En la acción compuesta, se puede acceder a las entradas mediante el contexto `inputs`. No dé por sentado que una acción compuesta recibe automáticamente la misma convención de variables de entorno `INPUT_<NAME>` que las acciones de JavaScript o Docker. La referencia de metadatos señala esta diferencia.

### Las acciones de JavaScript se ejecutan en el ejecutor

Las acciones de JavaScript separan el código de la acción del entorno del flujo de trabajo y se ejecutan directamente en el ejecutor. GitHub las describe como más rápidas que las acciones de contenedor de Docker porque evitan la latencia de crear y recuperar contenedores. Para garantizar la compatibilidad con los ejecutores alojados de GitHub en Ubuntu, Windows y macOS, el JavaScript empaquetado debe ser puro y no debe depender de que haya otros binarios instalados.

Los metadatos `runs` especifican un entorno de ejecución de Node y el punto de entrada empaquetado, por ejemplo, `using: node24` y `main: dist/index.js` en el tutorial actual. Adapte el entorno de ejecución y el empaquetado al entorno admitido por la acción. Si la tarea depende de un programa nativo que quizá no esté instalado en todas las imágenes de destino, elegir el tipo JavaScript no hace que esa dependencia esté disponible.

### Las acciones de Docker empaquetan un entorno

Una acción de contenedor de Docker es adecuada cuando la tarea necesita un sistema operativo, dependencias, herramientas o código controlados y agrupados en una imagen. Esto puede ofrecer a los consumidores un entorno de ejecución más uniforme. La contrapartida es la latencia de crear y recuperar el contenedor, que hace que las acciones de Docker sean más lentas que las de JavaScript según la comparación de la documentación.

Las acciones de contenedor de Docker solo se ejecutan en ejecutores Linux. Un ejecutor autohospedado debe usar Linux y tener Docker instalado. Se trata de una restricción estricta de plataforma, no solo de una preferencia de rendimiento. Un flujo de trabajo con una matriz que incluya Windows o macOS no puede ejecutar una acción de Docker en todas las variantes; el equipo debe cambiar la matriz, elegir otro tipo o separar el trabajo específico de cada plataforma.

| Tipo de acción | Empaquetado y ejecución | Restricción de plataforma | Adecuada para |
|---|---|---|---|
| Compuesta | Varios pasos del flujo de trabajo se ejecutan en el ejecutor | Usa la plataforma y las herramientas instaladas en el ejecutor | Reutilizar comandos existentes y pasos de configuración |
| JavaScript | JavaScript empaquetado se ejecuta directamente en el ejecutor | JavaScript puro es compatible con Ubuntu, Windows y macOS alojados | Lógica de API con pocas suposiciones sobre binarios externos |
| Contenedor de Docker | El código y las dependencias se ejecutan en un contenedor | Ejecutores Linux; los ejecutores autohospedados necesitan Docker | Un entorno controlado de sistema operativo y dependencias |

### Los metadatos describen la interfaz

Los tres tipos requieren metadatos de acción en YAML. El archivo asigna un nombre a la acción y la describe. Las entradas opcionales describen los valores que espera la acción en el momento de la ejecución. Las salidas describen los valores que puede consumir un flujo de trabajo. La sección `runs` identifica el modelo de ejecución y el punto de entrada o los pasos. A menudo basta con leer estos metadatos para identificar el tipo de acción antes de examinar los archivos de implementación.

Una entrada marcada como `required: true` constituye metadatos para los usuarios y las herramientas, pero GitHub no devuelve automáticamente un error solo porque se haya omitido la entrada. Es posible que la implementación de la acción tenga que validarla. Esto es importante al crear acciones reutilizables seguras: defina metadatos útiles y gestione también los casos en que falte un valor obligatorio o tenga un formato incorrecto, mostrando un error claro.

## Cómo funciona en la práctica

La comprobación de notas de la versión consta de tres comandos que ya funcionan en los ejecutores alojados del equipo. El ingeniero crea un directorio para la acción compuesta con un archivo `action.yml` y coloca los comandos debajo de `runs.steps`. Después, el flujo de trabajo que la usa llama a la acción local mediante `uses: ./.github/actions/release-check`. Su interfaz puede aceptar una entrada de directorio mediante el contexto `inputs`, mientras que cada paso sigue ejecutándose en el ejecutor seleccionado.

El anotador de API se implementa como una acción de JavaScript. Sus metadatos declaran el entorno de ejecución de Node y un punto de entrada `dist/index.js` empaquetado. Si la acción necesita dependencias, el proceso de compilación debe incluirlas en el resultado empaquetado. Para admitir los tres sistemas operativos alojados, el código evita suponer que hay instalado un comando externo sin agrupar. Así, una matriz de pruebas puede ejecutar la acción en Ubuntu, Windows y macOS.

El verificador de bibliotecas del sistema requiere un paquete de distribución de Linux que no está disponible de forma uniforme en las imágenes de los ejecutores. El equipo empaqueta la biblioteca y el verificador en una acción de Docker. Los metadatos apuntan a su Dockerfile, que instala la dependencia y define el punto de entrada. El flujo de trabajo ejecuta esta acción solo en el trabajo de Linux. El equipo acepta el mayor tiempo de inicio del contenedor a cambio de disponer de un entorno explícito.

Una acción compuesta abreviada ilustra la estructura de los metadatos:

```yaml
name: Release note check
description: Validate release notes with runner tools
runs:
  using: composite
  steps:
    - name: Check release notes
      shell: bash
      run: ./scripts/check-release-notes.sh
```

Antes de compartir la acción, el ingeniero revisa el límite entre quien la invoca y su implementación. Las entradas deben estar documentadas, las salidas deben tener nombres estables y la acción no debe dar por sentado que tiene acceso a secretos que no necesita. En una acción compuesta, especifique un shell para cada paso `run`. En las acciones de JavaScript o Docker, verifique que los campos `runs` apunten al archivo empaquetado o a la definición del contenedor presente en el repositorio.

La referencia del flujo de trabajo usa una ruta local cuando la acción está en el mismo repositorio, o una referencia a propietario/repositorio cuando se publica por separado. Los consumidores deben saber si están invocando un conjunto de pasos del flujo de trabajo o código que se ejecuta en un entorno de ejecución. Al investigar una ejecución fallida, primero revise el tipo de acción y sus metadatos; después, examine el punto de entrada, el Dockerfile o los pasos compuestos pertinentes.

## Errores comunes

- **Elegir Docker para un trabajo multiplataforma.** Las acciones de contenedor de Docker requieren ejecutores Linux, así que limítelas a Linux o use otro diseño.
- **Suponer que una acción compuesta proporciona una imagen.** Agrupa pasos que siguen dependiendo de las herramientas del ejecutor.
- **Depender de binarios externos en JavaScript portátil.** Use JavaScript puro o restrinja y aprovisione explícitamente el entorno de ejecución.
- **Tratar `required: true` como validación en tiempo de ejecución.** Compruebe las entradas en el código de la acción y devuelva un error claro para los valores no válidos.
- **Apuntar los metadatos a un punto de entrada sin agrupar.** Confirme que el archivo principal declarado exista en la acción empaquetada.

## Enfoque del examen

- Identifique las acciones de JavaScript, contenedor de Docker y compuestas a partir de sus metadatos `runs`.
- Elija acciones compuestas para agrupar pasos del flujo de trabajo que se ejecutan en el ejecutor anfitrión.
- Elija JavaScript para código empaquetado que deba ejecutarse directamente en las plataformas alojadas admitidas.
- Tenga en cuenta la restricción de Linux al seleccionar acciones de contenedor de Docker.
- Explique cómo el YAML de metadatos define las entradas, las salidas y la configuración de ejecución.

## Resumen

- Las acciones personalizadas hacen que una tarea sea reutilizable y declaran su interfaz mediante un archivo YAML de metadatos de acción.
- Las acciones compuestas combinan pasos, pero no empaquetan un entorno de sistema operativo independiente.
- Las acciones de JavaScript se ejecutan directamente en el ejecutor y, para ser portátiles, deben evitar suposiciones sobre binarios no disponibles.
- Las acciones de Docker empaquetan dependencias, pero requieren ejecutores Linux y añaden sobrecarga de inicio del contenedor.
- Seleccione el tipo de acción según las dependencias, las plataformas de destino y el límite de ejecución necesario.
