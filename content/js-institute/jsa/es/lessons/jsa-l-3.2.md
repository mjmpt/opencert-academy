---
id: jsa-l-3.2
exam: jsa
exam_version: 'syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)'
objective_ids:
- jsa-3.2
lang: es
title: Serialización JSON, análisis y seguridad de datos
summary: Serialice valores con las opciones de JSON.stringify, analice el texto de vuelta con seguridad y tenga en cuenta las pérdidas de conversión
  y el manejo de errores.
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/JSON
  title: JSON (MDN)
  checked: 2026-12-09
  expect:
  - JSON
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Date
  title: Date (MDN)
  checked: 2026-12-09
  expect:
  - Date
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Map
  title: Map (MDN)
  checked: 2026-12-09
  expect:
  - Map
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
Un exportador de ajustes escribe el estado de un formulario en almacenamiento local como texto JSON. Un campo con valor de callback desaparece del texto guardado sin aviso, una fecha se vuelve una cadena simple, y el estado recargado contiene valores de tipos inesperados. Un texto malformado de una versión anterior llega luego al analizador y lanza error, lo que hace fallar al cargador. El ticket pide un patrón de serialización que declare qué conserva JSON, qué elimina o convierte, y cómo se contienen los fallos del análisis.
:::

## Lo que necesita saber

### Ideas centrales

**Fundamentos de stringify**: JSON.stringify convierte un valor compatible en texto JSON, entrecomilla cadenas, escribe números, booleanos y null, y recorre arreglos y objetos planos. Undefined, funciones y símbolos superiores producen undefined en lugar de texto y no se reanalizan. Lo no compatible anidado se elimina en objetos y se vuelve null en arreglos. Nombre los tipos perdidos y convertidos antes de confiar en un viaje.

**Replacer y espaciado**: El segundo argumento de stringify puede ser una función replacer o un arreglo de claves permitidas, y el tercero indenta para legibilidad. Un replacer puede omitir campos sensibles o convertir valores especiales antes de escribir. El espaciado cambia solo la presentación, nunca el significado analizado. Use replacers para filtrar y espaciado para un texto guardado legible.

**Análisis y recuperación**: JSON.parse convierte texto válido en valores nuevos, construidos sin referencias con la fuente. Un reviver opcional puede volver cadenas en fechas u otros tipos ricos durante el análisis. Los revivers corren de abajo hacia arriba, y eso importa si el padre depende de hijos convertidos. Use revivers deliberadamente cuando el texto deba volver a tipos ricos.

### Cómo encajan las piezas

**Pérdidas de conversión**: Las fechas se serializan a cadenas ISO vía toJSON, las expresiones regulares se vuelven objetos vacíos simples, y Maps y Sets objetos vacíos sin tratamiento propio. Los números siguen reglas JSON: los especiales se vuelven null. El viaje conserva formas de datos planos, no tipos en ejecución. Enumere los tipos que JSON no puede restaurar fielmente.

**Errores de análisis y seguridad**: Un JSON malformado lanza SyntaxError desde JSON.parse, así que el cargador debe atrapar fallos y recurrir a predeterminados o informar corrupción. Texto no confiable nunca debe evaluarse como código, y analizar no hace seguras claves hostiles para mezclar después. Contener es atrapar, validar la forma y solo entonces usar los datos. Envuelva el análisis en manejo de errores y valide la forma antes de usarla.

**Estructuras circulares**: Stringify lanza TypeError con referencias circulares, porque el texto no representa grafos con enlaces hacia atrás. Las referencias compartidas no circulares se duplican al serializar y pierden su identidad al analizar. Datos con forma de grafo necesitan codificación deliberada, no stringify directo. Compruebe si hay ciclos antes de serializar grafos.

| Tipo original | Tras el viaje de ida y vuelta | Nota |
|---|---|---|
| Objetos planos y arreglos | mismas formas | referencias nuevas |
| Date | Cadena ISO | un reviver puede restaurarla |
| Map o Set | objeto vacío | necesita codificación propia |
| Propiedad de función | eliminada en objetos | se vuelve null en arreglos |

### Comprobar su comprensión

Construya una tabla de viaje de ida y vuelta para valores con una fecha, una expresión regular, un Map, una función, un símbolo, undefined en un objeto y undefined en un arreglo. Serialice una vez, analice una vez y registre el tipo y el valor de cada entrada tras el viaje. La tabla completa se vuelve una referencia para decidir si el guardado con JSON conviene a una forma de datos antes de escribir código. Un segundo ejercicio alimenta texto truncado y corrupto al analizador y registra el tipo de error lanzado, y envuelve después la llamada con una validación que recurre a valores predeterminados. Observar la excepción una vez vuelve concretos los hábitos de contención, porque los errores de análisis sin manejar aparecen como fallos del cargador en escenarios estilo producción.

## Cómo funciona en la práctica

La serialización elimina el callback, convierte la fecha a texto, vuelve null el undefined dentro de un arreglo, y el análisis revive después la fecha mediante un reviver.

```js
const state = {
  name: "Ada",
  when: new Date(Date.UTC(2026, 0, 15)),
  tags: ["a", undefined, "b"],
  callback: () => 1,
  nested: { level: 2 }
};
const text = JSON.stringify(state, null, 2);
const restored = JSON.parse(text, (key, value) =>
  key === "when" ? new Date(value) : value);
console.log(restored.when instanceof Date, restored.tags, "callback" in restored);
```

El valor when restaurado es de nuevo una Date, porque el reviver convirtió su clave durante el análisis. El arreglo tags contiene null en el centro, donde undefined estaba antes de serializar. La clave callback falta en el objeto restaurado, tras eliminarse de los objetos durante stringify. El espaciado bonito con dos espacios afecta solo al diseño del texto guardado. Las preguntas del examen enumeran exactamente estas clases de conversión y las emparejan con un escenario de análisis que lanza error, así que quien aprende debe declarar tanto la vía fiel de datos planos como los tipos con pérdida que necesitan tratamiento propio.

Un hábito práctico une esta sección. Tras cualquier llamada a `JSON.parse`, inspeccione el resultado con una muestra pequeña conocida antes de confiar en producción: compruebe el tipo del valor superior, el tipo de un campo anidado y el manejo de una clave ausente. Esa comprobación de treinta segundos atrapa pronto los fallos más comunes: texto que nunca fue JSON, un número que llegó como cadena y un campo cuyo nombre cambió entre quien escribe y quien lee. Imprima la forma, no todo el contenido, cuando los datos sean grandes.

### Seguimiento diagnóstico

El estado guardado contiene la fecha como texto, omite el callback y convierte en null la posición undefined del arreglo. Una cadena antigua malformada hace que `JSON.parse` lance una excepción antes de que el cargador valide su forma. Separe los hallazgos: `JSON.stringify` tiene conversiones documentadas y el fallo del análisis necesita un límite protegido. Capture `SyntaxError` alrededor del análisis y luego compruebe el tipo superior y los campos requeridos antes de usar el resultado. Si la validación falla, aplique un valor predeterminado o una recuperación documentada; un análisis correcto no demuestra que el esquema sea válido. Mantenga una prueba pequeña con fecha revivida, propiedad omitida, null en el arreglo y texto malformado.

:::predict El callback guardado no aparece, una posición undefined del arreglo pasó a null y una cadena antigua malformada hace fallar `JSON.parse`. ¿Qué debe distinguir el cargador?
Espere las conversiones documentadas de stringify; después capture `SyntaxError` en el límite de almacenamiento y valide la forma analizada por separado. Que el análisis termine no demuestra que el esquema sea válido. Pruebe el reviver, la propiedad ausente, la posición del arreglo y el texto malformado con un valor sintético.
:::

```oca-lab
{
  "id": "jsa-l-3.2-branch",
  "type": "branch",
  "title": "Proteger el límite de almacenamiento JSON",
  "prompt": "Distinguir texto malformado de JSON válido con una forma de aplicación incorrecta.",
  "trademark": "Ejercicio ilustrativo de JavaScript basado en la especificación ECMAScript. OpenCert Academy es independiente de los organismos que mantienen los estándares de JavaScript.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "La cadena guardada es `{\"name\":` y `JSON.parse` lanza error antes de leer un campo. ¿Qué debe ocurrir primero?",
      "choices": [
        {
          "label": "Use el texto parcial como objeto porque su inicio parece válido.",
          "verdict": "avoid",
          "outcome": "Un análisis fallido no produjo un objeto confiable.",
          "explain": "No continúe con datos malformados."
        },
        {
          "label": "Capture el error de análisis en el límite de almacenamiento y use la recuperación documentada sin confiar en datos parciales.",
          "verdict": "best",
          "outcome": "El texto malformado queda contenido antes de usarse en la aplicación.",
          "explain": "El fallo de análisis es distinto de validar el esquema.",
          "next": "second"
        },
        {
          "label": "Desactive el error y conserve la referencia anterior sin comprobar su antigüedad.",
          "verdict": "avoid",
          "outcome": "Un objeto obsoleto puede no coincidir con la versión o esquema guardado.",
          "explain": "Use un respaldo explícito y valídelo."
        }
      ]
    },
    "second": {
      "prompt": "La cadena sí se analiza como `[]`, pero el cargador requiere un objeto con `name` de tipo cadena. ¿Qué evidencia completa la validación?",
      "choices": [
        {
          "label": "Considere válido cualquier registro cuyo análisis termine bien.",
          "verdict": "avoid",
          "outcome": "La sintaxis JSON no impone el esquema de la aplicación.",
          "explain": "Valide el tipo superior y los campos requeridos."
        },
        {
          "label": "Agregue un reviver que convierta toda cadena en Date.",
          "verdict": "avoid",
          "outcome": "Una conversión amplia altera valores no relacionados y no valida la forma.",
          "explain": "Reviva solo campos documentados."
        },
        {
          "label": "Compruebe `Array.isArray` y el tipo del campo requerido; rechace o recupere el JSON válido con esquema incorrecto.",
          "verdict": "best",
          "outcome": "El éxito sintáctico se separa de la validación de la forma de aplicación.",
          "explain": "Pruebe un objeto válido y este valor superior válido pero incorrecto."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Esperar que las funciones sobrevivan a la serialización.** Se eliminan en objetos y se vuelven null en arreglos.
- **Guardar Dates sin un plan de recuperación.** Llegan como cadenas salvo reviver que las convierta.
- **Serializar Maps y Sets directamente.** Se vuelven objetos vacíos y el contenido se pierde en silencio.
- **Analizar sin contención de errores.** El texto malformado lanza SyntaxError y tumba cargadores sin respaldo.
- **Serializar grafos circulares.** Las referencias circulares lanzan TypeError: JSON no codifica enlaces atrás.
:::

:::exam-lens Enfoque del examen
- Enumere los valores eliminados, convertidos o rechazados por JSON.stringify en cada posición contenedora.
- Use funciones replacer y reviver para filtrar campos y restaurar tipos ricos.
- Maneje un SyntaxError de texto malformado con una vía segura de respaldo.
- Explique por qué Maps, Sets y grafos circulares necesitan codificación propia para guardarse con JSON.
:::

## Resumen

- **Fundamentos de stringify**: Nombre los tipos perdidos y convertidos antes de confiar en un viaje de ida y vuelta.
- **Replacer y espaciado**: Use replacers para filtrar y espaciado para un texto guardado legible.
- **Análisis y recuperación**: Use revivers deliberadamente cuando el texto deba volver a tipos ricos.
- **Pérdidas de conversión**: Enumere los tipos que JSON no puede restaurar fielmente.
- **Errores de análisis y seguridad**: Envuelva el análisis en errores y valide la forma antes de usarla.
- **Estructuras circulares**: Compruebe si hay ciclos antes de serializar grafos de objetos.
