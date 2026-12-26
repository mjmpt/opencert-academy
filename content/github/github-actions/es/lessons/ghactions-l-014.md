---
id: ghactions-l-014
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-consume-2
lang: es
title: Expandir anclas y alias de YAML en los flujos de trabajo
summary: Siga las anclas y los alias de YAML documentados en los flujos de trabajo de GitHub Actions y revise sus efectos en todos los trabajos.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/reusing-workflow-configurations
  title: Reusing workflow configurations (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - YAML anchors and aliases
  - repeats that content in another location
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  title: Workflow syntax for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - workflow syntax
  - jobs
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
Un equipo de plataforma hereda un flujo de trabajo que define un mapa de entorno compartido en un trabajo y lo referencia desde otros dos trabajos. Durante la revisión de un incidente, parece que un trabajo usa una URL de producción, aunque el valor está definido cerca de un trabajo de pruebas. El revisor debe seguir el alias de YAML y confirmar el valor efectivo antes de decidir qué configuración presenta el flujo de trabajo a ese trabajo.
:::

## Lo que necesita saber

### Las anclas y los alias reutilizan nodos YAML

Se introduce un ancla con `&name` en un nodo YAML. Un alias usa `*name` para hacer referencia a ese nodo. GitHub documenta las anclas y los alias como una forma de reducir la configuración repetida de los flujos de trabajo. Por ejemplo, se puede anclar una asignación de entorno en un trabajo y reutilizarla como valor de `env` en otro trabajo. Los ejemplos documentados de flujos de trabajo de GitHub también muestran cómo anclar la asignación completa de un trabajo en un trabajo y reutilizarla en otro.

Un alias hace referencia al mismo valor YAML en la estructura del documento. No es una cadena literal como `"*shared"` ni llama a otro flujo de trabajo. Al revisar un alias, localice el ancla correspondiente y lea el valor completo al que hace referencia. En el caso de una asignación, tenga en cuenta todas las claves y los valores de esa asignación. Para un escalar, como una etiqueta de ejecutor, siga el alias hasta el texto escalar. GitHub Actions admite el uso documentado de anclas y alias en archivos de flujo de trabajo, pero debe usar las formas descritas en GitHub Docs y validar también los campos específicos del flujo de trabajo.

Las anclas son útiles cuando los valores repetidos deben mantenerse idénticos. Si dos trabajos necesitan las mismas variables de entorno o la misma configuración de trabajo, un alias puede facilitar el mantenimiento de la definición compartida. Cuando los trabajos necesitan valores distintos, puede resultar más claro usar definiciones explícitas separadas que intentar que un nodo compartido cumpla varias funciones. Los revisores deben poder identificar el origen de un valor compartido sin depender de una herramienta de procesamiento YAML aparte.

### Distinga la sintaxis de los flujos de trabajo de las funciones generales de YAML

YAML es un formato general de serialización de datos, y las herramientas pueden implementar funciones adicionales de YAML o convenciones específicas de cada aplicación. Que un analizador YAML de propósito general acepte un documento no demuestra que GitHub Actions acepte todas las construcciones de ese documento como sintaxis de flujo de trabajo. En particular, no dependa de la clave de combinación de YAML `<<` para componer asignaciones de trabajos en un flujo de trabajo de GitHub Actions. La documentación de GitHub sobre la reutilización de flujos de trabajo documenta las anclas y los alias, con ejemplos que usan un alias para un mapa de entorno o un trabajo completo. No documenta la composición con claves de combinación como un patrón de flujo de trabajo admitido.

Este límite es importante durante las revisiones y en los ejemplos de capacitación. Es posible que una herramienta YAML genérica acepte un flujo de trabajo que contenga `<<: *defaults`, pero eso no basta para demostrar que el procesador de flujos de trabajo de GitHub Actions admita esa construcción. Prefiera los patrones de alias documentados. Si un equipo necesita que una configuración de trabajo varíe, defina una asignación de trabajo distinta o use una función documentada del flujo de trabajo que se ajuste al requisito. Si un repositorio depende de una sintaxis que GitHub no documenta para los flujos de trabajo, reemplácela por campos explícitos o por una forma de alias documentada antes de considerar que el flujo de trabajo es portable.

No confunda las anclas YAML con los flujos de trabajo reutilizables ni con las acciones compuestas. Un ancla y un alias reutilizan un nodo dentro de un mismo documento de flujo de trabajo. Un flujo de trabajo reutilizable es un archivo de flujo de trabajo independiente al que se llama desde un trabajo con `uses`; tiene reglas de entradas, secretos, permisos y acceso. Una acción compuesta agrupa pasos en una acción que invoca un paso del trabajo. Estos son límites de reutilización distintos, y sus detalles de ejecución y contratos de configuración difieren.

### Resuelva los valores en el contexto del flujo de trabajo

La resolución de alias YAML indica qué valor está presente en la estructura analizada. Por sí sola, no indica el valor final de cada expresión de GitHub dentro de esa estructura. GitHub evalúa expresiones como `${{ secrets.DATABASE_URL }}` en el contexto donde se ejecuta el flujo de trabajo o el trabajo. Revise los permisos, los contextos, los secretos y la protección del entorno por separado de la mecánica del alias.

Cuando un trabajo recibe una asignación de entorno mediante un alias, inspeccione las variables que recibe y determine si sus valores son literales o expresiones. Compruebe qué contexto está disponible donde aparece una expresión. No copie valores de secretos en un flujo de trabajo confirmado en el repositorio para que un ejemplo parezca completo. Cuando corresponda, use una referencia a un secreto y verifique que el trabajo tenga los permisos de token necesarios y acceso al entorno. Un alias puede reducir el texto fuente duplicado, pero no concede permisos ni hace que un secreto esté disponible para un trabajo que de otro modo no podría acceder a él.

## Cómo funciona en la práctica

El ejemplo sigue el patrón documentado por GitHub para anclas de entorno. El segundo trabajo reutiliza la asignación anclada tal como está escrita. Ambos trabajos reciben las mismas dos entradas de entorno, sujetas a la evaluación normal de expresiones de GitHub y a los permisos de cada trabajo.

```yaml
name: Verify
on: [pull_request]
jobs:
  unit:
    runs-on: ubuntu-latest
    env: &test_env
      API_BASE: https://staging.example.invalid
      LOG_LEVEL: info
    steps:
      - run: ./test-unit.sh

  integration:
    runs-on: ubuntu-latest
    env: *test_env
    steps:
      - run: ./test-integration.sh
```

Para revisar `integration`, busque la definición de `&test_env` y reproduzca mentalmente la asignación o hágalo en una nota de revisión. Su `API_BASE` es la URL de preparación y su `LOG_LEVEL` es `info`. El alias se aplica a toda la asignación. No selecciona solo la primera entrada, no espera una llamada a un flujo de trabajo reutilizable ni pasa el texto del alias como valor de variable. Si más adelante el equipo necesita una base de API distinta para la integración, defina explícitamente el valor necesario con sintaxis de flujo de trabajo admitida por GitHub, en lugar de suponer que una función general de combinación de YAML puede modificar el mapa con alias.

GitHub también documenta la reutilización de un trabajo completo con un ancla y un alias. En ese caso, el revisor debe inspeccionar todos los campos incluidos en ese nodo del trabajo, como `runs-on`, `timeout-minutes`, `env` y `steps`. Reutilizar un trabajo completo significa que ambas definiciones de trabajo parten de la misma configuración. No combina el trabajo con una segunda asignación mediante una clave de combinación. Mantenga distintos los identificadores de los trabajos y considere si realmente se pretende ejecutar dos veces los mismos pasos.

Un registro práctico de revisión puede enumerar el ancla de origen, cada ubicación de alias y el valor que recibe cada trabajo. Por ejemplo:

| Trabajo | Valor compartido | Revisión pertinente |
|---|---|---|
| `unit` | `API_BASE` es la URL de preparación | Confirme que se pretende usar el punto de conexión de pruebas |
| `integration` | Los mismos `API_BASE` y `LOG_LEVEL` mediante `*test_env` | Confirme que ambas variables sean adecuadas para el trabajo de integración |

Cuando una solicitud de incorporación de cambios modifica un ancla, busque el nombre del ancla y todos sus alias en el archivo completo del flujo de trabajo. Inspeccione la revisión del flujo de trabajo correspondiente a la confirmación que está revisando, en lugar de una copia distinta de la rama predeterminada. Después, ejecute la validación del flujo de trabajo del repositorio e inspeccione la ejecución resultante cuando se aplique el cambio. El análisis es útil para detectar errores de sintaxis, mientras que la revisión de los valores efectivos permite establecer el alcance y la intención del cambio.

:::predict Evidencia: un workflow usa un anchor YAML para reutilizar un fragmento de job. El editor analiza el documento, pero quien revisa ve que el alias expandido coloca una clave en una ubicación inesperada del job. ¿Qué demuestra el análisis correcto y qué debe verificar después?
Respuesta: un análisis correcto demuestra sintaxis YAML válida, no una estructura o comportamiento correcto del workflow de GitHub. Inspecciona el mapping expandido frente al schema del workflow y confirma la configuración resultante del job mediante la validación de GitHub.
:::

:::warning Errores comunes
- Tratar un alias como una cadena literal. Siga `*name` hasta el `&name` correspondiente y expanda el valor YAML referenciado.
- Suponer que un analizador YAML genérico demuestra que GitHub Actions admite una construcción de flujo de trabajo. Use los patrones documentados de anclas y alias, y valide la sintaxis específica de GitHub.
- Usar `<<` como mecanismo de combinación de flujos de trabajo. No dependa del comportamiento de las claves de combinación para configurar flujos de trabajo de GitHub Actions.
- Revisar solo el trabajo donde se define un ancla. Busque todos los alias, porque un cambio compartido puede afectar a varios trabajos.
- Confundir las anclas con los flujos de trabajo reutilizables o las acciones compuestas. Determine si la reutilización permanece dentro de un documento YAML, llama a otro archivo de flujo de trabajo o invoca una acción.
- Suponer que un alias concede acceso a secretos o permisos. Resuelva el valor YAML y después revise el contexto de la expresión, los permisos del token y el acceso al entorno.
:::

:::exam-lens Enfoque del examen
- Identifique la definición del ancla y determine a qué nodo hace referencia un alias.
- Expanda los alias documentados de mapas de entorno y trabajos completos para describir los valores reutilizados.
- Siga todos los alias al revisar un cambio en un ancla compartida.
- Distinga los patrones admitidos de anclas y alias de GitHub Actions de las funciones generales de YAML que no están documentadas como sintaxis de flujo de trabajo.
- Distinga la reutilización de nodos YAML de los flujos de trabajo reutilizables y las acciones compuestas.
:::

## Resumen

- `&name` define un ancla, y `*name` crea un alias del nodo YAML anclado.
- GitHub documenta la reutilización mediante alias para asignaciones de entorno y configuraciones de trabajos completos.
- Que un analizador YAML genérico acepte una construcción no demuestra que GitHub Actions la admita como sintaxis de flujo de trabajo.
- No dependa de la clave de combinación de YAML `<<` en los flujos de trabajo de GitHub Actions.
- Revise cada alias y después valide los campos, las expresiones, los permisos y el acceso a secretos efectivos de GitHub.
