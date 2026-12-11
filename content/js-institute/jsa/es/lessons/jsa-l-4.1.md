---
id: jsa-l-4.1
exam: jsa
lang: es
title: "Parámetros predeterminados, parámetros rest y llamadas con spread"
summary: "Fije valores de parámetro predeterminados, recoja argumentos finales con rest y expanda iterables u objetos con spread en llamadas y literales."
---

## Escenario

Una función de formato acepta un prefijo, un sufijo y una lista variable de valores para unir. Algunos llamadores envían argumentos opcionales como undefined, y una primera implementación trata los valores ausentes como el texto literal undefined. Una segunda función debe reenviar sus argumentos recibidos a un registrador que acepta cualquier conteo. Un arreglo de valores debe luego volverse argumentos separados de llamada sin escribir un bucle. El ticket pide predeterminados, recolección con rest y expansión con spread con reglas precisas de argumentos.

## Lo que necesita saber

### Ideas centrales

**Parámetros predeterminados**: Un valor de parámetro predeterminado se aplica cuando el argumento entrante es undefined, incluido un undefined pasado explícitamente. Pasar null no activa el predeterminado, así que null llega al cuerpo como valor real. Los predeterminados se evalúan en el momento de la llamada en el ámbito de parámetros, y permiten expresiones basadas en parámetros anteriores. Active los valores predeterminados solo con undefined y evalúelos por llamada.

**Orden y expresiones de parámetros**: Los parámetros se inicializan de izquierda a derecha, así que un predeterminado posterior puede referirse a un parámetro anterior. Un predeterminado que se refiere a un parámetro posterior lanza error por la zona muerta temporal de parámetros. La longitud de la función cuenta parámetros antes del primer predeterminado, lo que afecta a código reflexivo que inspecciona la aridad. Ordene los predeterminados para que cada uno se refiera solo a nombres anteriores.

**Parámetros rest**: Un parámetro rest escrito con tres puntos recoge los argumentos restantes en un arreglo nuevo propiedad de la función. Debe aparecer último en la lista de parámetros y captura un conteo variable en un arreglo nombrado. Los arreglos rest son arreglos reales, así que map, filter y reduce funcionan directamente en ellos dentro del cuerpo. Recoja los argumentos finales variables en un arreglo rest.

### Cómo encajan las piezas

**Spread en llamadas**: La sintaxis spread en una llamada expande un iterable en argumentos separados en esa posición. Los arreglos aportan comúnmente listas de argumentos construidas desde datos, siempre que el iterable produzca valores en el orden deseado. Spread en llamadas sustituye al antiguo patrón apply en la mayoría de invocaciones guiadas por arreglos y respeta posicionalmente el mapeo de parámetros del llamado. Expanda iterables en argumentos posicionales de llamada con spread.

**Spread en literales**: Spread en literales de arreglo copia elementos a un arreglo nuevo, y en literales de objeto copia propiedades enumerables propias a un objeto nuevo. Ninguna forma recursiona en valores anidados, así que las copias siguen superficiales. En la construcción de objetos, las propiedades de literales posteriores sustituyen a propiedades expandidas anteriores con la misma clave. Use spread en literales para composición superficial consciente del orden de sustitución.

**Contraste con el objeto arguments**: Las funciones clásicas exponen un objeto arguments con cada valor pasado, mientras que los parámetros rest aportan un arreglo verdadero con métodos modernos. Las funciones flecha carecen de enlace arguments y deben usar rest para acceder. Elegir rest sobre arguments da herramientas de arreglo e intención más clara en las firmas. Prefiera arreglos rest al objeto arguments heredado.

| Forma | Entrada | Resultado |
|---|---|---|
| Parámetro predeterminado | argumento undefined | valor predeterminado declarado |
| Argumento null | valor null | null llega al cuerpo |
| Parámetro rest | argumentos finales | arreglo nuevo del resto |
| Llamada con spread | iterable | argumentos posicionales |
| Literal con spread | arreglo u objeto | contenedor superficial nuevo |

### Comprobar su comprensión

Construya una tabla de contrato de parámetros para una función llamándola sin argumentos, con undefined explícito, con null, con valores finales extra y con spread desde un arreglo. Registre los valores de parámetro dentro del cuerpo en cada llamada. La tabla separa la activación de predeterminados de la recolección con rest en filas visibles. Un segundo ejercicio usa un predeterminado que se refiere a un parámetro anterior, como un predeterminado de anchura derivado de un valor base suministrado, e intenta luego el orden inverso de referencia para observar el error. Ese contraste enseña el orden de inicialización de parámetros como regla de ejecución, no como preferencia de estilo, y prepara para preguntas de escenario que esconden referencias inválidas dentro de firmas plausibles.

Trabaje en orden fijo en cada ejercicio: escriba primero el ejemplo ejecutable más pequeño, prediga la salida antes de ejecutarlo y cambie un detalle cada vez. Las respuestas de JavaScript suelen depender de una sola distinción, como propiedad propia frente a heredada o llamada a método frente a referencia extraída. Aislarla en un script mínimo evita que un ejemplo grande oculte la regla exacta que examina el examen, y le da una comprobación repetible tras cada edición.

## Cómo funciona en la práctica

El predeterminado de prefijo se activa con undefined y con un argumento ausente, rest recoge los valores, y spread suministra argumentos de llamada desde un arreglo.

```js
function joinValues(prefix = "item", ...values) {
  return prefix + ":" + values.join(",");
}
const parts = ["a", "b", "c"];
console.log(joinValues(undefined, ...parts));
console.log(joinValues("pet", "x"));
console.log(joinValues());
```

Pasar undefined para prefix activa el predeterminado, así que la primera línea imprime item:a,b,c, con el arreglo expandido volviéndose valores rest en orden. La segunda llamada conserva el prefijo pet y recoge un valor. La tercera llamada muestra el prefijo predeterminado con un arreglo rest vacío, así que join produce una cola vacía tras los dos puntos. Pasar null para prefix no activaría el predeterminado y, en su lugar, imprimiría el texto null mediante concatenación. Las preguntas del examen dependen de la activación con undefined frente a null, de las reglas de posición de rest y del orden de expansión con spread, y cada resultado sigue del contrato de parámetros aquí declarado.

Una comprobación más merece hacerse en revisión. Llame la función una vez sin argumentos, una vez con los valores deseados y una vez con valores extra, y anote qué contiene cada parámetro en cada caso. Los predeterminados se aplican solo cuando el argumento es `undefined`, rest recoge lo que queda y spread expande una lista en posiciones separadas. Esos tres resultados describen todo el contrato de la función. Si un llamador puede pasar menos o más valores de los que espera la firma, la prueba anterior muestra el comportamiento antes de que lo encuentre un usuario.

## Errores comunes

- **Esperar que los predeterminados se activen con null.** Los predeterminados se aplican solo a undefined, así que null fluye al cuerpo como valor suministrado.
- **Colocar un parámetro rest antes que otros parámetros.** La sintaxis rest exige la última posición y recoge todo lo posterior a parámetros anteriores.
- **Referirse en predeterminados a parámetros posteriores.** El ámbito de parámetros es temporal, así que las referencias hacia adelante lanzan errores.
- **Confundir llamadas con spread con recolección rest.** Spread expande argumentos salientes, mientras rest recoge argumentos finales entrantes en un arreglo.
- **Tratar el spread de literales como copia profunda.** El spread de objetos y arreglos copia referencias solo en niveles anidados.

## Enfoque del examen

- Prediga la activación de predeterminados para argumentos ausentes, undefined y null.
- Recoja argumentos finales variables con un parámetro rest final.
- Expanda un arreglo en argumentos de llamada con la sintaxis spread.
- Componga arreglos y objetos nuevos con spread en literales y un orden de sustitución declarado.

## Resumen

- **Parámetros predeterminados**: Active los valores predeterminados solo con undefined y evalúelos por llamada.
- **Orden y expresiones de parámetros**: Ordene los predeterminados para que cada uno se refiera solo a nombres anteriores.
- **Parámetros rest**: Recoja los argumentos finales variables en un arreglo rest.
- **Spread en llamadas**: Expanda iterables en argumentos posicionales de llamada con spread.
- **Spread en literales**: Use spread en literales para composición superficial consciente del orden de sustitución.
- **Contraste con el objeto arguments**: Prefiera arreglos rest al objeto arguments heredado.
