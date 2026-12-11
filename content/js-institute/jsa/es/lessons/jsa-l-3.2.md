---
id: jsa-l-3.2
exam: jsa
lang: es
title: "Serialización JSON, análisis y seguridad de datos"
summary: "Serialice valores con las opciones de JSON.stringify, analice el texto de vuelta con seguridad y tenga en cuenta las pérdidas de conversión y el manejo de errores."
---

## Escenario

Un exportador de ajustes escribe el estado de un formulario en almacenamiento local como texto JSON. Un campo con valor de callback desaparece del texto guardado sin aviso, una fecha se vuelve una cadena simple, y el estado recargado contiene valores de tipos inesperados. Un texto malformado de una versión anterior llega luego al analizador y lanza error, lo que hace fallar al cargador. El ticket pide un patrón de serialización que declare qué conserva JSON, qué elimina o convierte, y cómo se contienen los fallos del análisis.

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

Prefiera leer los valores con las mismas operaciones que usará el examen: acceso a propiedades, iteración, llamadas explícitas a métodos en instancias y salida de consola de typeof o de resultados de Object.keys. Cuando un resultado sorprenda, reduzca el fragmento hasta que quede un solo mecanismo, como búsqueda en el prototype, coerción o enlace del receptor. Los experimentos pequeños con una sola pieza móvil resuelven estas preguntas más rápido que releer una definición.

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

## Errores comunes

- **Esperar que las funciones sobrevivan a la serialización.** Se eliminan en objetos y se vuelven null en arreglos.
- **Guardar Dates sin un plan de recuperación.** Llegan como cadenas salvo reviver que las convierta.
- **Serializar Maps y Sets directamente.** Se vuelven objetos vacíos y el contenido se pierde en silencio.
- **Analizar sin contención de errores.** El texto malformado lanza SyntaxError y tumba cargadores sin respaldo.
- **Serializar grafos circulares.** Las referencias circulares lanzan TypeError: JSON no codifica enlaces atrás.

## Enfoque del examen

- Enumere los valores eliminados, convertidos o rechazados por JSON.stringify en cada posición contenedora.
- Use funciones replacer y reviver para filtrar campos y restaurar tipos ricos.
- Maneje un SyntaxError de texto malformado con una vía segura de respaldo.
- Explique por qué Maps, Sets y grafos circulares necesitan codificación propia para guardarse con JSON.

## Resumen

- **Fundamentos de stringify**: Nombre los tipos perdidos y convertidos antes de confiar en un viaje de ida y vuelta.
- **Replacer y espaciado**: Use replacers para filtrar y espaciado para un texto guardado legible.
- **Análisis y recuperación**: Use revivers deliberadamente cuando el texto deba volver a tipos ricos.
- **Pérdidas de conversión**: Enumere los tipos que JSON no puede restaurar fielmente.
- **Errores de análisis y seguridad**: Envuelva el análisis en errores y valide la forma antes de usarla.
- **Estructuras circulares**: Compruebe si hay ciclos antes de serializar grafos de objetos.
