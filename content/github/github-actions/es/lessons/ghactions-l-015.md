---
id: ghactions-l-015
exam: github-actions
objective_ids:
- gha-consume-3
lang: es
title: Leer expansiones de trabajos de matriz y comparar variantes
summary: Asigne cada trabajo de matriz a sus valores de variables, reconozca las exclusiones y adiciones, y use las nuevas ejecuciones para aislar
  una variante fallida.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/run-job-variations
  title: Running variations of jobs in a workflow
  checked: '2026-12-13'
  expect:
  - A matrix strategy lets you use variables in a single job definition
  - A job will run for each possible combination
- url: https://docs.github.com/en/actions/how-tos/manage-workflow-runs/re-run-workflows-and-jobs
  title: Re-running workflows and jobs
  checked: '2026-12-13'
  expect:
  - Re-runs use the privileges of the actor who initially triggered the workflow
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
---

:::brief Escenario
Un equipo de software ofrece compatibilidad para su herramienta de línea de comandos en Ubuntu y Windows, con tres versiones del entorno de ejecución. Un flujo de trabajo muestra seis trabajos y uno de Windows falló mientras que los otros cinco se completaron correctamente. El responsable de lanzamientos debe identificar la combinación exacta de entorno de ejecución y sistema operativo, y luego volver a ejecutar solo el trabajo afectado después de aplicar una corrección específica del ejecutor.
:::

## Lo que necesita saber

### Una matriz expande una definición de trabajo

El archivo del flujo de trabajo contiene un solo trabajo con un mapa `strategy.matrix`. GitHub Actions crea una ejecución de trabajo por cada combinación de valores entre las variables de la matriz. Si `os` tiene dos valores y `runtime` tiene tres, la matriz inicial contiene seis combinaciones. La página de ejecución las muestra como trabajos separados, a menudo con etiquetas derivadas de sus valores de matriz.

Lea la definición del trabajo antes de sacar conclusiones a partir de la lista de ejecuciones. `runs-on: ${{ matrix.os }}` selecciona un ejecutor para cada expansión. Un paso puede usar `${{ matrix.runtime }}` para seleccionar una versión de herramienta. Los nombres de los trabajos también pueden incluir expresiones de matriz, lo que hace que el valor sea visible en el resumen de la ejecución. Si no hay un nombre personalizado, inspeccione los detalles y los registros del trabajo para determinar la variante.

El orden de los valores en la matriz ayuda a explicar el orden de expansión inicial, pero no use el orden visual para identificar una variante. Compare los valores mostrados con la configuración de la matriz. Una nueva ejecución sigue usando la configuración y los datos del evento de esa ejecución del flujo de trabajo. Si una confirmación más reciente cambió la matriz, la ejecución anterior sigue representando su propia versión del flujo de trabajo.

### Contar e identificar combinaciones

Para dos variables independientes, multiplique la cantidad de valores de cada una. Una matriz con sistemas operativos `[ubuntu-latest, windows-latest]` y entornos de ejecución `[20, 22, 24]` tiene seis combinaciones base. Con tres ejes independientes de dos valores cada uno, hay ocho combinaciones antes de las exclusiones o adiciones.

Este cálculo es una comprobación útil frente al gráfico del flujo de trabajo. Una cantidad menor puede explicarse mediante `exclude`; una cantidad mayor puede explicarse mediante entradas `include` que agregan configuraciones nuevas. Si una matriz se genera a partir de la salida de un trabajo anterior, inspeccione ese trabajo productor y su salida. Es posible que el flujo de trabajo literal no contenga la lista final de valores.

### Comprender include y exclude

Una entrada `exclude` elimina de la matriz original las combinaciones coincidentes. Puede especificar algunos o todos los valores de los ejes. Una exclusión que enumera `os: windows-latest` y `runtime: 20` elimina ese par para todos los demás valores de los ejes, a menos que otra condición limite la coincidencia. Compare los campos excluidos con los ejes originales antes de suponer que se eliminó todo un sistema operativo.

`include` puede agregar campos a combinaciones existentes cuando esos campos no reemplazan los valores originales de los ejes. También puede agregar una combinación nueva cuando no se puede combinar con ninguna combinación original sin reemplazar un valor original. Por lo tanto, el conjunto final no siempre es un producto cartesiano simple. Revise cada entrada include frente a las combinaciones originales y las inclusiones anteriores.

Use la página de ejecución de Actions para asociar los nombres y estados con los valores de la matriz. Abra un trabajo y luego inspeccione sus pasos y registros. Un trabajo puede fallar debido al sistema operativo, a una versión del entorno de ejecución, a un defecto de prueba compartido entre variantes o a una dependencia externa. Un texto de error similar en varias variantes apunta a código o configuración compartidos. Un fallo aislado sugiere una causa específica de la variante, pero los registros permiten confirmarlo.

### Volver a ejecutar en el alcance adecuado

GitHub proporciona controles para volver a ejecutar un flujo de trabajo y sus trabajos fallidos. Volver a ejecutar un trabajo fallido resulta útil cuando solo se necesita otro intento para una expansión de matriz. La nueva ejecución usa el contexto original de la ejecución, incluida su confirmación, evento y configuración del flujo de trabajo. No prueba silenciosamente el contenido más reciente de la rama. Para validar una corrección confirmada después, inicie una nueva ejecución del flujo de trabajo desde esa confirmación.

Volver a ejecutar un trabajo puede repetir sus efectos secundarios. Antes de elegir esta opción, considere si el trabajo implementa, publica un paquete, cambia un sistema externo o consume un recurso de un solo uso. Por lo general, es seguro volver a ejecutar un trabajo de pruebas fallido. Un trabajo de implementación puede requerir que un operador compruebe si el intento anterior tuvo éxito parcial antes de volver a intentarlo.

| Evidencia de la ejecución | Interpretación probable | Acción siguiente |
|---|---|---|
| Falla un par de sistema operativo y entorno de ejecución | Comportamiento específico de la variante o diferencia del ejecutor | Abra el paso fallido de ese trabajo y compare los detalles del entorno |
| Fallan todos los pares en el mismo paso | Problema compartido del flujo de trabajo, dependencia o código | Inspeccione el paso común y los cambios compartidos recientes |
| Hay menos trabajos que el producto de los ejes | Exclusiones o valores generados dinámicamente | Lea `exclude` y el trabajo que genera la matriz |
| Hay más trabajos de los esperados | Combinaciones `include` adicionales | Asocie las entradas include con los ejes originales |
| La corrección solo existe en una confirmación posterior | La ejecución existente sigue probando el contenido anterior | Inicie una nueva ejecución para la confirmación que contiene la corrección |

## Cómo funciona en la práctica

Suponga que un repositorio prueba Node.js 20, 22 y 24 en Ubuntu y Windows. El flujo de trabajo define:

```yaml
jobs:
  test:
    name: Test ${{ matrix.node }} on ${{ matrix.os }}
    runs-on: ${{ matrix.os }}
    strategy:
      fail-fast: false
      matrix:
        os: [ubuntu-latest, windows-latest]
        node: [20, 22, 24]
        exclude:
          - os: windows-latest
            node: 20
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: ${{ matrix.node }}
      - run: npm test
```

Las seis combinaciones base pierden `windows-latest` con Node.js 20, por lo que quedan cinco trabajos. El nombre personalizado proporciona los valores de ambos ejes en la lista de ejecuciones. Si falla el trabajo de Windows con Node.js 24, seleccione ese trabajo por su nombre e inspeccione el primer paso que falló. Compruebe si la configuración se completó correctamente y si la salida de las pruebas identifica una ruta específica de la plataforma o una suposición sobre un comando.

Después de corregir un comando de prueba en una confirmación, vuelva a ejecutar el flujo de trabajo desde esa confirmación para validar la corrección. Volver a ejecutar un trabajo fallido de la ejecución anterior solo repite la confirmación antigua. Si el fallo se debió a un problema transitorio del ejecutor o de una dependencia y no se cambió código, puede ser adecuado volver a ejecutar solo el trabajo fallido. Si la misma aserción determinista vuelve a fallar, conserve los registros y corrija la prueba o implementación subyacente.

Antes de volver a ejecutar un trabajo con efectos secundarios, inspeccione sus pasos. Un trabajo de compilación que carga un artefacto se comporta de manera distinta a un trabajo de implementación que actualiza producción. Confirme si el intento anterior llegó al paso que produce efectos secundarios. El nombre del trabajo de matriz ayuda a identificar el objetivo, pero los permisos y los pasos del trabajo determinan el impacto operativo.

Use el resumen de la ejecución para comparar los trabajos relacionados. Si Ubuntu y Windows fallan en `npm test` para Node.js 24 con la misma aserción, investigue el código compartido. Si solo Windows falla antes de que comiencen las pruebas, inspeccione la configuración del ejecutor, el manejo de rutas, el comportamiento del shell o una dependencia específica de la plataforma. Evite concluir que un eje de matriz es la causa solo porque falló una variante. El paso que falló y la evidencia de sus registros deben respaldar ese diagnóstico.

### Diagnóstico práctico: identificar la variante de matriz que falló

En la matriz de ejemplo, los cinco jobs mostrados resultan de seis combinaciones base menos el par excluido Windows y Node.js 20. Que falle Windows con Node.js 24 no significa que estén dañados todos los jobs de Windows, y el orden en pantalla no identifica una variante de forma fiable. Relaciona el nombre del job con los valores de ambos ejes y después inspecciona el primer step que falla. Si setup-node terminó y npm test informa de una aserción de ruta, la salida de la prueba es más pertinente que la etiqueta del runner por sí sola.

Ahora compara el job fallido con sus hermanos. Si Ubuntu y Windows con Node.js 24 fallan con la misma aserción, investiga el código compartido o las suposiciones de la prueba. Si solo falla Windows y el problema de setup o rutas aparece antes de empezar las pruebas, revisa el comportamiento de los comandos específico de la plataforma. Distingue diagnóstico de validación: volver a ejecutar el job fallido sin cambiar código repite la configuración y el commit originales. Para probar una corrección commitada después, inicia una ejecución nueva desde ese commit.

:::predict Evidencia: la ejecución de matriz tiene cinco jobs porque se excluye Windows con Node.js 20. Windows con Node.js 24 falla en npm test y los otros cuatro jobs pasan. Después de la ejecución se commitea una corrección del comando de prueba. ¿Debe volver a ejecutar solo el job fallido de la ejecución anterior para validar la corrección?
No. Volver a ejecutar un job fallido usa el contexto y el commit originales, así que prueba el contenido antiguo del workflow. Inicia una ejecución nueva desde el commit de la corrección. Primero relaciona el fallo con la variante Windows y Node.js 24; después usa su primer step fallido y los resultados de los demás jobs para decidir si el problema es específico de la plataforma o compartido.
:::

:::warning Errores comunes
- Contar un solo eje ignora la expansión del producto cartesiano. Multiplique la cantidad de valores de todos los ejes antes de aplicar las exclusiones.
- Tratar `include` como una simple adición puede llevar a interpretar mal las entradas que agregan campos a combinaciones existentes. Compruebe si hay conflictos con los valores originales de los ejes.
- Usar la posición de un trabajo en el gráfico para identificarlo no es fiable. Use los valores explícitos de la matriz en el nombre del trabajo o inspeccione los detalles del trabajo.
- Volver a ejecutar un trabajo antiguo después de una corrección más reciente no valida esa corrección. Inicie una nueva ejecución para la confirmación que contiene el cambio.
- Repetir tareas de implementación sin comprobar los efectos parciales puede publicar dos veces o alterar un entorno activo. Inspeccione primero los pasos completados y el estado de la implementación.
- Suponer que una variante fallida demuestra un defecto del ejecutor omite los registros de la aplicación. Compare la salida de los pasos y la evidencia del entorno antes de atribuir una causa.
:::

:::exam-lens Enfoque del examen
- Calcule la cantidad de trabajos de matriz a partir de los valores de los ejes y luego tenga en cuenta `include` y `exclude`.
- Asocie un trabajo fallido con los valores del sistema operativo, el entorno de ejecución u otros elementos de la matriz.
- Distinga un fallo de una sola variante de un fallo compartido entre expansiones.
- Elija volver a ejecutar el trabajo fallido cuando sea adecuado repetir solo la expansión fallida.
- Reconozca que una nueva ejecución usa la confirmación y el contexto de la ejecución original.
:::

## Resumen

- Una matriz convierte una definición de trabajo en ejecuciones de trabajo separadas para cada combinación de valores.
- El gráfico de ejecución y los nombres de los trabajos muestran las variantes individuales.
- Las exclusiones eliminan combinaciones base coincidentes; las inclusiones pueden enriquecer o agregar combinaciones.
- Los registros revelan si un fallo es compartido o está aislado en una variante.
- Una nueva ejecución repite el contexto de la ejecución original, mientras que una confirmación nueva requiere una nueva ejecución.
- Compruebe los efectos secundarios antes de repetir un trabajo que implementa o publica.
