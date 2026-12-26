---
id: ghf-l-006
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-1.6
lang: es
title: Redacte incidencias y solicitudes de incorporación de cambios con Markdown útil
summary: Use encabezados, listas, enlaces, tablas y formato de código para que sea fácil revisar la evidencia de las incidencias y las solicitudes
  de incorporación de cambios.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/writing-on-github/getting-started-with-writing-and-formatting-on-github
  title: Getting started with writing and formatting on GitHub
  checked: '2026-12-13'
  expect:
  - GitHub Flavored Markdown
  - issues, pull requests, and wikis
- url: https://docs.github.com/en/get-started/writing-on-github/working-with-advanced-formatting
  title: Working with advanced formatting
  checked: '2026-12-13'
  expect:
  - You can build tables to organize information in comments, issues, pull requests, and wikis
  - Share samples of code with fenced code blocks and enabling syntax highlighting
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
Un equipo municipal de TI mantiene un repositorio para su sitio público de estado del servicio. Las solicitudes de soporte llegan como incidencias de GitHub, y los cambios se revisan mediante solicitudes de incorporación de cambios. Los informes del equipo son difíciles de revisar porque los registros, los resultados esperados y las tareas pendientes aparecen mezclados. Una persona encargada del mantenimiento estandariza el uso de Markdown conciso para que los lectores encuentren rápidamente la evidencia y las decisiones.
:::

## Lo que necesita saber


### Markdown añade estructura con texto sin formato

GitHub admite GitHub Flavored Markdown, una sintaxis de texto que se usa en incidencias, solicitudes de incorporación de cambios y wikis. Los encabezados crean un esquema claro, las listas separan las acciones y el énfasis destaca un término clave. Como el contenido de origen sigue siendo texto, es fácil editarlo en la interfaz web o en un editor local. Si la estructura es compleja, revise la vista previa del contenido con formato antes de enviarlo.

### El formato de código protege los detalles técnicos

Use código en línea para identificadores cortos, como `HTTP 503`, un comando o un nombre de archivo. Use bloques de código delimitados para comandos de varias líneas, registros o configuraciones. Esto separa visualmente la evidencia literal de la prosa y conserva los saltos de línea. Nunca incluya credenciales ni datos de producción confidenciales en una incidencia solo porque un bloque de código se vea ordenado.

### Los enlaces y las referencias facilitan la navegación

Los enlaces de Markdown pueden dirigir a documentación o a una incidencia relacionada. GitHub también reconoce muchas referencias a incidencias y solicitudes de incorporación de cambios, y puede conectarlas entre sí en el trabajo del repositorio. Use un texto descriptivo para el enlace, de modo que el lector sepa cuál es el destino. Un enlace debe respaldar el informe, no sustituir la explicación necesaria de lo ocurrido.

### Las tablas y las listas de tareas son adecuadas para el seguimiento conciso

Una tabla puede comparar el comportamiento esperado con el observado cuando cada fila contiene poca información. Las listas de tareas registran los pasos que se deben realizar y su finalización. Por lo general, los relatos extensos o los registros grandes son más fáciles de leer con encabezados y bloques delimitados que en una tabla abarrotada. Elija la estructura más sencilla que permita entender claramente la pregunta y la evidencia.

### El formato requiere una revisión final

Markdown se interpreta para generar una página con formato. La falta de una línea en blanco, un delimitador sin pareja o una tabla mal formada pueden cambiar el resultado. Compruebe que los niveles de los encabezados estén anidados de forma coherente, que los bloques de código estén cerrados y que los enlaces funcionen. Las extensiones específicas de GitHub pueden mostrarse de manera distinta en un visor genérico de Markdown, así que revise el resultado en el contexto de GitHub si el destino final es una incidencia o una solicitud de incorporación de cambios.

## Cómo funciona en la práctica

Una incidencia concisa puede separar el relato de la evidencia de esta manera:

```markdown
## Summary
The public status page returned an error after the latest deployment.

## Steps to reproduce
1. Open the status page.
2. Select the regional availability panel.

## Expected and observed
| Expected | Observed |
| --- | --- |
| `HTTP 200` | `HTTP 503` |

## Evidence
~~~text
GET /api/region/status
HTTP/1.1 503 Service Unavailable
~~~
```

En la incidencia real, asegúrese de representar correctamente el delimitador interno de código mediante un delimitador externo más largo, o coloque la muestra por separado. Anonimice los nombres de host, los tokens, los identificadores de clientes y cualquier dato que no deba hacerse público. La incidencia debe explicar qué debe inferir el lector del fragmento; el fragmento por sí solo no permite determinar la causa. En la solicitud de incorporación de cambios, enlace la incidencia e indique qué cambios en el código o la configuración abordan el comportamiento. Use una lista de tareas para las acciones pendientes, como añadir una prueba de regresión. Antes de enviarla, revise la vista previa con formato: los separadores de tabla mal formados, un delimitador sin cerrar o encabezados con niveles incoherentes pueden dificultar la revisión de información útil. Evite usar tablas para párrafos o registros grandes, porque las celdas densas son difíciles de leer en pantallas estrechas.

El formato forma parte del traspaso de información, porque muchos lectores llegan más tarde, con poco tiempo y sin la presencia de quien redactó el informe. Coloque el síntoma clave cerca del principio y, a continuación, proporcione los pasos para reproducirlo y la evidencia en un orden predecible. Use encabezados que indiquen qué información sigue. Limite cada elemento de una lista a una sola acción. Si una tabla compara valores, etiquete claramente ambas columnas e incluya las unidades cuando corresponda. Un bloque delimitado debe contener un fragmento pequeño y anonimizado, no un volcado completo. Explique fuera del bloque la hora, el entorno y el contexto de la solicitud cuando esos datos sean necesarios para interpretarlo. Los enlaces deben dirigir a documentación estable o a registros relacionados del repositorio, y el texto que los rodea debe explicar por qué son pertinentes. Estas decisiones hacen que el informe sea útil para las personas encargadas del mantenimiento, el personal de soporte y los revisores con distintos niveles de familiaridad. También reducen la posibilidad de que una advertencia importante o el siguiente paso se pierdan en un bloque enorme de texto sin estructura.

Antes de publicar, tenga en cuenta el público y la visibilidad del repositorio. Cualquier persona puede ver una incidencia de un repositorio público, mientras que el acceso a un repositorio privado está limitado según sus permisos. En ambos casos, no incluya secretos, datos personales ni detalles confidenciales de clientes. Si no puede compartir la evidencia exacta, proporcione un fragmento anonimizado y describa el contexto omitido. Un informe bien estructurado sigue siendo útil sin exponer información que no debería formar parte del registro del repositorio.



## Comparación

El equipo del sitio municipal de estado del servicio usa una plantilla de incidencia recurrente con un resumen breve, pasos para reproducir el problema, el resultado esperado, el resultado observado y el impacto. La persona encargada del mantenimiento añade encabezados para cada sección, una lista numerada para los pasos reproducibles y un bloque delimitado para un fragmento anonimizado de la respuesta. Una tabla pequeña compara los códigos de estado esperados y observados. La solicitud de incorporación de cambios que corrige el comportamiento enlaza la incidencia y resume el cambio. Ahora, los revisores pueden localizar la evidencia del fallo sin confundir el texto del registro con la explicación de quien redactó el informe. La estructura también ayuda a quienes respondan en el futuro a distinguir un defecto reproducible de un informe general sobre el servicio.

| Elemento de Markdown | Útil para | Ejemplo de contenido |
|---|---|---|
| Encabezado | Separar las secciones del informe | Resumen, Pasos, Resultado esperado |
| Lista numerada | Pasos ordenados para reproducir el problema | Inicie sesión, abra la página, envíe la solicitud |
| Código en línea | Valor literal corto | `HTTP 503` o `status.json` |
| Bloque delimitado | Código de varias líneas o evidencia de registros | Cuerpo de respuesta anonimizado |
| Tabla | Comparación concisa en paralelo | Resultado esperado frente al observado |
| Lista de tareas | Seguimiento del trabajo pendiente | Confirmar la corrección, añadir una prueba de regresión |

:::predict Una issue contiene un mensaje de error de tres líneas y compara los valores esperados y observados en dos sistemas operativos. ¿Qué elementos Markdown facilitarían revisar la evidencia?
Usa un bloque de código cercado para conservar el mensaje de error y una tabla con una fila por sistema operativo. Pon encabezados claros a las columnas para comparar valores esperados y observados.
:::

```oca-lab
{
  "id": "ghf-006-review",
  "type": "branch",
  "title": "Mejorar un informe reproducible",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Un log pegado perdió la indentación y sus caracteres iniciales parecen marcadores de lista. ¿Qué debe cambiar quien informa?",
      "choices": [
        {
          "label": "Convierte cada línea del log en un encabezado.",
          "verdict": "avoid",
          "outcome": "El esquema de la issue ahora contiene fragmentos del log.",
          "explain": "Los encabezados organizan secciones, pero no conservan el formato original del texto."
        },
        {
          "label": "Coloca las líneas originales en un bloque de código cercado.",
          "verdict": "best",
          "outcome": "Las personas que lo leen pueden inspeccionar el formato literal del log.",
          "explain": "El bloque cercado conserva saltos de línea y separa el log del Markdown circundante.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Quien mantiene el proyecto pregunta cuáles de los tres pasos de reproducción se verificaron. ¿Qué debe añadir quien informa?",
      "choices": [
        {
          "label": "Usa una lista de tareas y marca solo los pasos realmente verificados.",
          "verdict": "best",
          "outcome": "Quienes lo leen pueden ver qué comprobaciones faltan.",
          "explain": "Cada paso tiene un estado de finalización explícito."
        },
        {
          "label": "Pon una sola marca junto al título de la issue.",
          "verdict": "avoid",
          "outcome": "Los estados de verificación individuales siguen siendo ambiguos.",
          "explain": "Una marca no distingue tres comprobaciones separadas."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Usar encabezados sin una jerarquía clara. Mantenga los detalles relacionados bajo la sección que los explica.
- Poner registros de varias líneas en código en línea. Use un bloque delimitado y elimine primero los secretos.
- Pegar resultados sin procesar sin interpretarlos. Indique qué demuestra la evidencia y qué se desconoce todavía.
- Usar una tabla para prosa extensa. Reserve las tablas para valores breves que se puedan comparar.
- Suponer que Markdown se muestra igual en todas partes. Revise el resultado final con el formato de GitHub.
- Usar textos de enlace imprecisos como «aquí». Describa el destino para que los lectores entiendan el enlace fuera de contexto.
:::

:::exam-lens Enfoque del examen
- Identifique GitHub Flavored Markdown como la sintaxis de formato disponible en las áreas de colaboración de GitHub.
- Elija encabezados, listas y listas de tareas para organizar la comunicación de incidencias y solicitudes de incorporación de cambios.
- Use código en línea y bloques delimitados para distinguir los valores técnicos literales de la prosa.
- Use enlaces y referencias para conectar incidencias, solicitudes de incorporación de cambios y documentación de respaldo.
- Revise el Markdown con formato y proteja la evidencia confidencial antes de publicarla.
:::

## Resumen

- GitHub Flavored Markdown permite dar formato al texto de colaboración en incidencias, solicitudes de incorporación de cambios y wikis.
- Los encabezados y las listas facilitan la revisión de los informes y la ejecución de las acciones.
- El formato de código distingue los comandos y resultados literales de las explicaciones.
- Las tablas sirven para comparaciones concisas, mientras que la prosa o los bloques delimitados presentan con más claridad la evidencia extensa.
- Obtenga una vista previa y anonimice el contenido antes de incorporarlo a un registro compartido.
