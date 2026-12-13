---
exam: github-actions
lang: es
id: ghactions-l-027
title: Operación de ejecutores alojados y autohospedados
summary: Elija y gestione la capacidad de los ejecutores según las necesidades de confianza, conectividad y mantenimiento
---

## Escenario

Una empresa de software sanitario ejecuta comprobaciones de solicitudes de incorporación de cambios en ejecutores Linux alojados en GitHub. Su flujo de trabajo de implementación también necesita acceso a un registro privado de paquetes y a un servicio de migración de bases de datos. El responsable de infraestructura debe elegir entre capacidad alojada en GitHub y autohospedada, controlar la instalación de herramientas y mantener las credenciales de producción alejadas de los trabajos de prueba generales.

## Lo que necesita saber

### Ejecución alojada y autohospedada

Un ejecutor es la máquina o el entorno de ejecución que recibe un trabajo. GitHub administra los ejecutores alojados en GitHub. Un flujo de trabajo selecciona un ejecutor mediante `runs-on`, normalmente con etiquetas como `ubuntu-24.04` o `windows-2025`. GitHub aprovisiona una máquina virtual nueva para cada trabajo alojado y la elimina cuando el trabajo termina. El equipo no aplica parches a su sistema operativo ni mantiene la aplicación del ejecutor.

Los ejecutores autohospedados son máquinas que administra su organización, empresa o repositorio. Pueden ser servidores físicos, máquinas virtuales o un entorno en la nube compatible. Su equipo controla el software instalado, la ubicación de red y el ciclo de vida de las máquinas. El equipo también es responsable de las actualizaciones, la capacidad, la supervisión y la limpieza. El estado persistente de una máquina autohospedada puede afectar a trabajos posteriores, así que trate cada trabajo como potencialmente influido por código anterior, a menos que el ejecutor se restablezca o se aísle.

Elija según los límites de la carga de trabajo. Un ejecutor alojado estándar suele ser adecuado para tareas normales de compilación y prueba que puedan usar su imagen y alcance de red. Un ejecutor autohospedado puede acceder a un sistema interno o usar hardware especializado, pero esa comodidad amplía el límite de confianza. No envíe código de solicitudes de incorporación de cambios no confiables a una máquina que tenga acceso a producción o credenciales persistentes.

### Etiquetas y enrutamiento

Un ejecutor autohospedado se registra con etiquetas. Los flujos de trabajo solicitan etiquetas en `runs-on`; un trabajo solo puede programarse cuando un ejecutor disponible coincide con el conjunto solicitado. La etiqueta `self-hosted` distingue las máquinas autohospedadas, mientras que las etiquetas del sistema operativo y la arquitectura pueden restringir aún más la ubicación. Añada una etiqueta personalizada para una capacidad, como `internal-package-network`, solo cuando esa capacidad exista y esté documentada.

Las etiquetas son indicaciones de enrutamiento, no una política de seguridad. Una etiqueta no demuestra que la máquina tenga los parches aplicados, que un secreto esté protegido ni que un repositorio esté autorizado para ejecutarse allí. Use grupos de ejecutores y políticas de acceso para controlar qué repositorios pueden usar un conjunto de ejecutores. Luego use etiquetas para seleccionar el sistema operativo, la arquitectura o el perfil de carga de trabajo necesarios. Mantenga ambos controles alineados cuando un repositorio cambie de equipo.

Los ejecutores más grandes alojados en GitHub ofrecen más capacidad de cómputo y funciones empresariales como grupos de ejecutores, escalado automático y, en configuraciones compatibles, rangos de IP estáticas o redes privadas. Siguen siendo alojados en GitHub. Un ejecutor más grande es un grupo administrado que puede procesar trabajos simultáneos, no una máquina asignada permanentemente. Por tanto, un ejecutor alojado estándar y uno más grande difieren en sus capacidades, pero ambos delegan a GitHub el mantenimiento del sistema operativo.

### Aprovisionamiento y capacidad

Para los ejecutores autohospedados, instale la aplicación del ejecutor en un sistema operativo compatible, regístrelo en el ámbito previsto del repositorio, la organización o la empresa y manténgalo disponible para aceptar trabajos. Planifique un proceso de mantenimiento para actualizar los ejecutores y los hosts. La supervisión debe abarcar el estado en línea, la presión del disco, la demora en la cola, la duración de los trabajos y la actividad inesperada de procesos o de red. Use ejecutores efímeros o reemplazados automáticamente para las cargas de trabajo en las que el estado persistente podría exponer otro trabajo.

Escale según el trabajo en cola y la duración de los trabajos. Una sola máquina siempre encendida puede ser suficiente para un repositorio interno de poco volumen, pero genera una cola y un punto único de fallo. Una flota más grande requiere un máximo definido, responsabilidades claras y un mecanismo de escalado automático o reemplazo. Evite añadir máquinas sin medir la demanda. Más ejecutores no solucionan un flujo de trabajo que dedica la mayor parte del tiempo a descargar dependencias o esperar servicios externos.

Las imágenes de los ejecutores alojados incluyen herramientas comunes, pero su contenido puede cambiar. Si un flujo de trabajo depende de una versión específica de una herramienta, instálela o selecciónela explícitamente y verifique la versión. Por ejemplo, un trabajo de prueba puede instalar un entorno de ejecución fijado mediante la acción de configuración del proveedor y luego mostrar la versión antes de ejecutar la batería de pruebas. Una imagen personalizada en un ejecutor más grande apto puede reducir el tiempo de configuración repetida, pero la imagen requiere aplicación de parches, procedencia y una frecuencia de reconstrucción.

### Aislamiento y permisos de los trabajos

Un ejecutor ejecuta código de flujo de trabajo controlado por el repositorio. Un colaborador que pueda modificar un flujo de trabajo a menudo puede hacer que se ejecuten comandos en el ejecutor. Esto es especialmente importante para las máquinas autohospedadas conectadas a redes privadas. Separe los ejecutores según el nivel de confianza. No comparta un ejecutor de implementación privilegiado con la validación de solicitudes de incorporación de cambios públicas. Restrinja el acceso a los grupos de ejecutores a los repositorios que lo necesiten y prefiera grupos separados para la implementación en producción, las pruebas de integración internas y las contribuciones no confiables.

Use un `GITHUB_TOKEN` de corta duración con solo los permisos que necesita el trabajo. Establezca los permisos en el nivel del flujo de trabajo o del trabajo, como `contents: read`, y luego conceda permiso de implementación solo al trabajo de implementación. Mantenga las credenciales de la nube fuera de las imágenes de los ejecutores y de las variables de entorno del host. Prefiera la federación de OpenID Connect cuando el proveedor de nube la admita. Si se necesita un secreto, limítelo a un entorno o repositorio y expóngalo solo al trabajo que lo utilice.

### Tabla de comparación

| Opción | Uso habitual | Responsabilidad operativa | Límite principal que se debe revisar |
| --- | --- | --- | --- |
| Ejecutor estándar alojado en GitHub | Trabajos generales de compilación y prueba | GitHub mantiene la imagen y el ciclo de vida del ejecutor | Cambios en la imagen, acceso a la red pública y rangos de IP de los ejecutores alojados |
| Ejecutor más grande alojado en GitHub | Mayor demanda de recursos o funciones de red administrada | GitHub administra el grupo; la organización controla la configuración | Elegibilidad del plan, acceso al grupo de ejecutores y modo de red |
| Ejecutor autohospedado | Conectividad interna, hardware personalizado o software especializado | Su equipo aplica parches, supervisa, escala y reemplaza los hosts | Confianza en el repositorio, alcance de red, persistencia y credenciales |

## Cómo funciona en la práctica

Un equipo de plataforma empieza por trasladar las pruebas normales a un ejecutor alojado estándar. Un grupo autohospedado independiente ejecuta pruebas de integración en un punto de conexión interno de ensayo. El flujo de trabajo muestra la separación:

```yaml
name: Build and integration
on:
  pull_request:
  workflow_dispatch:

permissions:
  contents: read

jobs:
  unit:
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v4
      - run: ./scripts/test-unit.sh

  integration:
    if: github.event_name == 'workflow_dispatch'
    runs-on: [self-hosted, linux, x64, staging-network]
    steps:
      - uses: actions/checkout@v4
      - run: ./scripts/test-integration.sh
```

Este ejemplo muestra el enrutamiento, pero los flujos de trabajo de producción deben fijar las acciones de terceros en SHA de confirmación completos revisados, de acuerdo con la política de la organización. La condición de activación manual no sustituye los controles de acceso al repositorio. El trabajo de integración solo debe estar disponible para operadores y repositorios de confianza, y su ejecutor no debe contener secretos de producción. Si las solicitudes de incorporación de cambios requieren cobertura de integración, use un entorno de ensayo protegido y un grupo de ejecutores diseñado para código no confiable, o disponga el servicio de prueba mediante una red de prueba aislada.

Antes de registrar un ejecutor, decida su ámbito. Un ejecutor a nivel de repositorio está dedicado a un solo repositorio. Un ejecutor a nivel de organización puede servir a repositorios seleccionados mediante grupos de ejecutores. La administración a nivel de empresa puede definir capacidad y políticas compartidas entre organizaciones. Un ámbito más amplio mejora la reutilización, pero aumenta el impacto de una configuración incorrecta. Documente quién puede modificar el acceso a los grupos, las etiquetas, las imágenes de las máquinas y las reglas de red.

Para un ejecutor de implementación autohospedado, use una máquina efímera o un proceso de restablecimiento fiable. El flujo de trabajo debe obtener la identidad de implementación justo antes de implementar, usarla para la operación acotada y descartarla después. La máquina no debe aceptar acceso interactivo de grupos amplios de usuarios. Restrinja el acceso saliente a los servicios necesarios y mantenga un inventario de la versión del ejecutor y del estado de los parches del host. Si la máquina queda fuera de línea, diagnostique el estado de su servicio y la ruta de red antes de aumentar los tiempos de espera del flujo de trabajo.

Una revisión de capacidad debe usar el tiempo de espera en la cola del ejecutor, la cantidad de trabajos activos y la utilización. Si los trabajos esperan mientras todos los ejecutores están ocupados, añada capacidad o reduzca la demanda de trabajos tras comprobar la causa. Si los ejecutores están inactivos pero los trabajos siguen en cola, inspeccione la coincidencia de etiquetas y el acceso a los grupos. Un trabajo que solicita tanto `linux` como `arm64` no puede usar un ejecutor que solo tenga `linux` y `x64`. El historial de ejecuciones y los diagnósticos del ejecutor ayudan a distinguir una falta de capacidad de una discrepancia de enrutamiento.

## Errores habituales

- Tratar las etiquetas como controles de acceso. Las etiquetas seleccionan máquinas coincidentes, mientras que los grupos de ejecutores y las políticas de repositorio controlan quién puede usarlas.
- Ejecutar código de bifurcaciones o de solicitudes de incorporación de cambios públicas en un ejecutor interno persistente. Separe los límites de confianza y evite exponer el acceso a redes privadas a trabajos no confiables.
- Suponer que las imágenes alojadas en GitHub son inmutables. Seleccione o instale explícitamente las versiones de herramientas necesarias y compruebe la versión en el registro del trabajo.
- Instalar credenciales de producción en una imagen de ejecutor. Obtenga credenciales con alcance limitado en tiempo de ejecución y prefiera la federación de corta duración cuando esté disponible.
- Escalar la flota antes de medir las colas. Verifique que los ejecutores coincidentes estén en línea y que los flujos de trabajo soliciten las etiquetas correctas.
- Usar un grupo de ejecutores para todos los entornos. Separe las tareas de implementación de alta confianza del trabajo normal de compilación y prueba.

## Enfoque del examen

- Elija la ejecución alojada o autohospedada según los requisitos de administración, hardware y red.
- Explique qué hacen las etiquetas `runs-on` y por qué las etiquetas no reemplazan los controles de acceso.
- Identifique las responsabilidades operativas que conllevan los ejecutores autohospedados.
- Seleccione el ámbito y los grupos de ejecutores para limitar el acceso a los repositorios.
- Reconozca por qué las máquinas efímeras y los grupos separados por nivel de confianza reducen la exposición entre trabajos.

## Resumen

- Los ejecutores alojados delegan a GitHub la administración del sistema operativo y del ciclo de vida del ejecutor.
- Los ejecutores autohospedados ofrecen control y conectividad, junto con responsabilidades adicionales de aplicación de parches y seguridad.
- Las etiquetas enrutan los trabajos a ejecutores coincidentes; los grupos rigen el acceso a los repositorios.
- Proteja los ejecutores persistentes y conectados a la red frente a código de flujo de trabajo no confiable.
- Mida las colas y la utilización antes de cambiar la capacidad de los ejecutores.
