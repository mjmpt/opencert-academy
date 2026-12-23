---
id: jse-l-2.3
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-2.3]
lang: es
title: "Conversión explícita de tipos"
summary: "Conversión de valores de forma deliberada con Number, String, Boolean, parseInt, parseFloat y toString, y lo que devuelve cada una para texto, valores vacíos y entradas no válidas."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/parseInt
    title: "parseInt() (MDN)"
    checked: 2026-12-06
    expect: ["radix", "NaN"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/parseFloat
    title: "parseFloat() (MDN)"
    checked: 2026-12-06
    expect: ["parseFloat", "NaN"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Number
    title: "Number (MDN)"
    checked: 2026-12-06
    expect: ["NaN"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Boolean
    title: "Boolean (MDN)"
    checked: 2026-12-06
    expect: ["Boolean", "falsy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incidencia: el campo de cantidad produce "33" y totales NaN
Un cliente escribe `3` en la casilla de cantidad del sitio de reservas y ve un subtotal de `33` en vez de `9` euros. Otro escribe `"abc"` y el pago muestra `NaN EUR`. Tomas revisa el manejador de entrada y encuentra la causa raíz: los campos de formulario, parámetros de URL y cuadros `prompt()` siempre entregan **cadenas**. Operar directamente sobre texto sin validar invita a errores. La solución es la **conversión explícita de tipos** junto con validación en el borde de entrada.
:::

## Convertir valores deliberadamente a números

JavaScript ofrece tres funciones principales para convertir texto en valores numéricos: `Number()`, `parseInt()` y `parseFloat()`. Elegir la adecuada depende de cuán estricta deba ser la validación.

### Conversión estricta con `Number()`

`Number(value)` analiza la **totalidad** de la entrada como un valor numérico. Ignora espacios al inicio y al final, pero cualquier carácter inesperado al final hace que el resultado sea `NaN`:

```js
console.log(Number("42"));
console.log(Number("  7.5  "));
console.log(Number("12px"));
console.log(Number(""));
console.log(Number(true));
console.log(Number(null));
console.log(Number(undefined));
```

Salida: `42`, `7.5`, `NaN`, `0`, `1`, `0` y `NaN`. Preste atención a `Number("")` devolviendo `0`: un campo vacío puede hacerse pasar por un cero válido si no comprueba antes si el texto está en blanco.

### Lectura del número inicial con `parseInt()` y `parseFloat()`

`parseInt(text, radix)` y `parseFloat(text)` leen desde el **inicio** de una cadena y se detienen en el primer carácter que no pueda formar parte del número. Devuelven `NaN` solo si la cadena no comienza con un número válido:

```js
console.log(parseInt("12px", 10));
console.log(parseInt("3.9", 10));
console.log(parseFloat("3.9kg"));
console.log(parseInt("abc", 10));
console.log(parseInt("101", 2));
```

Salida: `12`, `3`, `3.9`, `NaN` y `5`. Recuerde dos reglas esenciales: `parseInt()` trunca decimales sin redondear (`"3.9"` pasa a `3`) y su segundo argumento opcional fija la **base (radix)**. `parseInt("101", 2)` interpreta binario y devuelve `5`. MDN recomienda indicar siempre la base de forma explícita (normalmente `10`).

| Entrada | `Number()` | `parseInt(x, 10)` | `parseFloat()` |
|---|---|---|---|
| `"42"` | `42` | `42` | `42` |
| `"42.7"` | `42.7` | `42` | `42.7` |
| `"12px"` | `NaN` | `12` | `12` |
| `""` | `0` | `NaN` | `NaN` |
| `"abc"` | `NaN` | `NaN` | `NaN` |

### Validar `NaN` de forma segura: `Number.isNaN()` frente a `isNaN()` global

Una conversión fallida produce `NaN`. Nunca pruebe `x === NaN` (siempre es `false`). Prefiera **`Number.isNaN(value)`**, que comprueba si `value` es literalmente el valor numérico `NaN` sin coerciones previas. En contraste, la función global heredada `isNaN(value)` convierte no números a número antes de evaluar, generando resultados inesperados con cadenas:

```js
console.log(Number.isNaN(Number("hello")));
console.log(Number.isNaN("hello"));
console.log(isNaN("hello"));
```

Salida: `true`, `false` y `true`.

## Convertir a cadenas y booleanos

### `String()` frente a `.toString()`

`String(value)` convierte de forma segura *cualquier* valor, incluidos `null` y `undefined`, en texto. Llamar a `value.toString()` funciona en números, booleanos, arreglos y objetos, pero lanza un `TypeError` si se llama sobre `null` o `undefined`. En números, `toString(radix)` formatea en otra base y `toFixed(n)` devuelve una cadena con decimales fijos:

```js
console.log(String(123));
console.log(String(true));
console.log(String(null));
console.log((255).toString(16));
console.log((9.5).toFixed(2));
```

Salida: `123`, `true`, `null`, `ff` y `9.50`.

### `Boolean()` y los ocho valores falsy

`Boolean(value)` devuelve `false` únicamente para los ocho valores **falsy** exactos de JavaScript: `false`, `0`, `-0`, `0n`, `""`, `null`, `undefined` y `NaN`. Todo lo demás se convierte a `true`:

```js
console.log(Boolean(0));
console.log(Boolean("0"));
console.log(Boolean(""));
console.log(Boolean(" "));
console.log(Boolean([]));
console.log(Boolean({}));
```

Salida: `false`, `true`, `false`, `true`, `true` y `true`. Observe que `"0"`, un espacio `" "`, un arreglo vacío `[]` y un objeto vacío `{}` son todos truthy. Escribir `!!value` es una forma compacta equivalente a `Boolean(value)`.

### Convertir arreglos y objetos planos

También encontrará conversiones explícitas aplicadas a objetos y arreglos en preguntas del examen:

```js
console.log(Number([]));
console.log(Number([5]));
console.log(Number([1, 2]));
console.log(Number({}));
console.log(String([1, 2, 3]));
console.log(String({}));
console.log(Number(false));
```

Salida: `0`, `5`, `NaN`, `NaN`, `1,2,3`, `[object Object]` y `0`. Ver `[object Object]` impreso en una página web casi siempre indica que el código concatenó un objeto completo en lugar de acceder a una de sus propiedades.

:::predict Prediga la salida: `console.log(Number(""), parseInt("", 10), Number("15px"), parseInt("15px", 10));`
Imprime `0 NaN NaN 15`. `Number("")` convierte el texto vacío en `0`, mientras que `parseInt("", 10)` devuelve `NaN`. Con `"15px"`, `Number()` rechaza las letras finales (`NaN`), mientras que `parseInt()` extrae el `15` inicial.
:::

## Recorrido práctico: validar la casilla de cantidad

Tomas escribe una función reutilizable `parseQuantity(text)` que recorta espacios, rechaza cadenas vacías, convierte estrictamente con `Number()` y valida que sea un entero positivo:

```js
function parseQuantity(text) {
  const trimmed = text.trim();
  if (trimmed === "") {
    return null;
  }
  const quantity = Number(trimmed);
  if (Number.isNaN(quantity) || !Number.isInteger(quantity) || quantity < 1) {
    return null;
  }
  return quantity;
}

const unitPrice = 3;
console.log(parseQuantity("3"));
console.log(parseQuantity("abc"));
console.log(parseQuantity(" "));
console.log(parseQuantity("2.5"));
console.log(unitPrice * parseQuantity("3"));
```

Salida: `3`, `null`, `null`, `null` y `9`. Entradas en blanco, texto no numérico y cantidades fraccionarias se rechazan antes de ejecutar ninguna operación aritmética.

Para mostrar precios y leer pesos importados con sufijo de unidad, Tomas separa ambas estrategias:

```js
const price = Number("19.9");
const display = price.toFixed(2) + " EUR";
console.log(display);
console.log(typeof price.toFixed(2));
console.log(parseFloat("19.90 EUR"));
```

Salida: `19.90 EUR`, `string` y `19.9`. El uso estricto de `Number()` protege los campos escritos por usuarios donde el texto extra debe fallar, mientras que `parseFloat()` extrae el número inicial de cadenas estructuradas con unidad al final.

### Lista de decisión práctica y combinaciones engañosas

Antes de convertir, defina qué debe ocurrir ante datos inválidos:

- Rechazar `"12px"` y aceptar solo texto numérico puro: use `Number(trimmed)` tras comprobar `trimmed !== ""`.
- Extraer un entero inicial de `"20px"` o `"08"` en base 10: use `parseInt(text, 10)` indicando siempre la base.
- Extraer un decimal inicial de `"3.9kg"`: use `parseFloat(text)`.
- Convertir cualquier valor a texto de forma segura (incluidos `null` o `undefined`): use `String(value)`.
- Convertir explícitamente a booleano: use `Boolean(value)` o `!!value`.

En preguntas de examen con casos límite, evalúe paso a paso: `Number(" ")` es `0`, `parseInt(" ", 10)` es `NaN`, `Number("0x10")` es `16`, `parseInt("0x10", 10)` es `0`, `String(null)` es `"null"`, `Boolean(" ")` es `true` y `Boolean(NaN)` es `false`. Al depurar formularios, registrar `typeof value` junto con `JSON.stringify(value)` deja al descubierto espacios sueltos o valores `null` al instante.

:::warning Errores comunes de conversión
- **Asumir que `Number("")` devuelve `NaN`.** Devuelve `0`. Rechace siempre cadenas vacías antes de llamar a `Number()`.
- **Llamar a `toString()` sobre `null` o `undefined`.** Lanza un `TypeError`. Use `String(value)`.
- **Esperar que `parseInt()` redondee decimales.** `parseInt("3.9", 10)` trunca a `3`.
- **Usar el `isNaN()` global con cadenas.** `isNaN("abc")` devuelve `true` tras coerción; prefiera `Number.isNaN()`.
- **Olvidar que `Boolean("0")` y `Boolean([])` son `true`.** Solo los ocho valores falsy se convierten en `false`.
:::

:::exam-lens Qué evalúa JSE-2.3 (conversión explícita)
Espere preguntas comparando `Number()`, `parseInt(text, radix)` y `parseFloat()` con entradas como `"12px"`, `"3.9"`, `""` y `"abc"`, uso de base `2` o `16` en `parseInt()` y `toString()`, lista de los ocho valores falsy y diferencia entre `Number.isNaN()` y `isNaN()` global.
:::

## Repaso rápido

- Los formularios, URL y `prompt()` entregan cadenas; conviértalas explícitamente en la entrada.
- `Number()` valida toda la cadena (`"12px"` -> `NaN`, `""` -> `0`); `parseInt()` y `parseFloat()` leen solo la parte inicial.
- Indique siempre la base en `parseInt()` (por ejemplo, `parseInt(text, 10)`).
- Use `String(value)` para evitar `TypeError` con `null` y `undefined`.
- Use `Number.isNaN()` para detectar conversiones numéricas fallidas con fiabilidad.
