---
id: jse-l-2.3
exam: jse
lang: es
title: "Conversión explícita de tipos"
summary: "Conversión de valores de forma deliberada con Number, String, Boolean, parseInt, parseFloat y toString, y lo que devuelve cada una para texto, valores vacíos y entradas no válidas."
---

## Escenario

El sitio de reservas tiene un campo para la cantidad. Un cliente escribe 3 y el total sale 33 en lugar de 9 euros. Otro cliente escribe "abc" y el total muestra `NaN`. Tomas encuentra la causa: el valor leído de un campo de formulario siempre es **texto**, y el código hacía operaciones aritméticas con texto. La solución es convertir el valor de forma deliberada, comprobar el resultado y mostrar un mensaje cuando la entrada no sea un número. Esto se llama **conversión explícita de tipos**, también conocida como type casting.

## Lo que necesita saber

### Por qué se necesita la conversión

Los datos que llegan desde fuera del programa, por ejemplo desde un campo de formulario, un cuadro de diálogo, una URL o un archivo, normalmente llegan como cadenas de texto. Los cálculos necesitan números, y las condiciones necesitan booleanos. La **conversión explícita** consiste en escribir la llamada que cambia el tipo, para que el código muestre su intención. Esto es distinto de la **conversión implícita**, que el motor realiza sin que se la pidan, y que es el tema de la siguiente lección.

### Number()

`Number(value)` convierte su argumento en un número, usando el valor completo. Si alguna parte no puede leerse como número, el resultado es `NaN`.

```js
console.log(Number("42"));
console.log(Number("  7.5  "));
console.log(Number("12px"));
console.log(Number(""));
console.log(Number(true));
console.log(Number(null));
console.log(Number(undefined));
```

La salida es `42`, `7.5`, `NaN`, `0`, `1`, `0` y `NaN`. Los espacios al principio y al final se ignoran. Una cadena vacía se convierte en `0`, lo que puede ocultar un campo sin completar, así que compruebe si el texto está vacío antes de convertirlo.

### parseInt() y parseFloat()

`parseInt(text)` y `parseFloat(text)` leen un número desde el **inicio** de una cadena y se detienen en el primer carácter que no encaja. Solo devuelven `NaN` si los primeros caracteres no son un número.

```js
console.log(parseInt("12px"));
console.log(parseInt("3.9"));
console.log(parseFloat("3.9kg"));
console.log(parseInt("abc"));
console.log(parseInt("101", 2));
```

La salida es `12`, `3`, `3.9`, `NaN` y `5`. `parseInt` elimina la parte decimal sin redondear. Su segundo argumento opcional es la **radix**, es decir, la base numérica. `parseInt("101", 2)` lee el texto como binario y da 5. MDN recomienda indicar siempre la base, normalmente `10`, para que la intención quede clara.

Las dos familias difieren en su rigor, como muestra la tabla.

|| Entrada | `Number()` | `parseInt()` | `parseFloat()` |
||---|---|---|---|
|| `"42"` | `42` | `42` | `42` |
|| `"42.7"` | `42.7` | `42` | `42.7` |
|| `"12px"` | `NaN` | `12` | `12` |
|| `""` | `0` | `NaN` | `NaN` |
|| `"abc"` | `NaN` | `NaN` | `NaN` |

Use `Number()` para comprobaciones estrictas ("¿es todo el texto un número?") y `parseInt` o `parseFloat` cuando quiera el número inicial de un texto como `"20px"`.

### Comprobar NaN

Una conversión fallida da `NaN`, y `NaN` no es igual a nada. Compruébelo con `Number.isNaN(value)`. La función global antigua `isNaN(value)` convierte primero su argumento en número, así que `isNaN("hello")` es `true` porque `"hello"` se convierte en `NaN`. `Number.isNaN("hello")` es `false`, porque la cadena en sí no es el valor `NaN`.

```js
console.log(Number.isNaN(Number("hello")));
console.log(Number.isNaN("hello"));
console.log(isNaN("hello"));
```

La salida es `true`, `false` y `true`.

### String() y toString()

`String(value)` convierte cualquier valor en texto. `value.toString()` hace lo mismo para los valores que tienen el método, pero falla con `null` y `undefined`. `toFixed(n)` sobre un número devuelve una cadena con un número fijo de decimales.

```js
console.log(String(123));
console.log(String(true));
console.log(String(null));
console.log((255).toString(16));
console.log((9.5).toFixed(2));
```

La salida es `123`, `true`, `null`, `ff` y `9.50`. El argumento de `toString` es la base, así que `(255).toString(16)` da texto hexadecimal.

### Boolean()

`Boolean(value)` convierte un valor en `true` o `false`. Hay una lista fija de valores que se convierten en `false`, y se llaman **falsy**: `false`, `0`, `-0`, `0n`, `""`, `null`, `undefined` y `NaN`. Todo lo demás da `true`.

```js
console.log(Boolean(0));
console.log(Boolean("0"));
console.log(Boolean(""));
console.log(Boolean(" "));
console.log(Boolean([]));
console.log(Boolean({}));
```

La salida es `false`, `true`, `false`, `true`, `true` y `true`. El texto `"0"` es verdadero porque es una cadena no vacía. Un array vacío y un objeto vacío también son verdaderos. La doble negación, `!!value`, es una forma breve de escribir `Boolean(value)`.

### Convertir otros tipos

Las mismas funciones funcionan con arrays, objetos y booleanos, y sus resultados conviene conocerlos porque aparecen en el código que leerá.

```js
console.log(Number([]));
console.log(Number([5]));
console.log(Number([1, 2]));
console.log(Number({}));
console.log(String([1, 2, 3]));
console.log(String({}));
console.log(Number(false));
```

La salida es `0`, `5`, `NaN`, `NaN`, `1,2,3`, `[object Object]` y `0`. Un array con un elemento se convierte como ese elemento, un array vacío se convierte en `0`, y un array más largo se convierte en `NaN` como número o en texto con comas como cadena. Los objetos simples se convierten en el texto inútil `[object Object]`. Si alguna vez ve ese texto en una página, se imprimió un objeto completo donde debería haberse mostrado una propiedad.

### Elegir la conversión correcta

Una lista corta de decisiones ayuda en las revisiones de código. Cuando la entrada debe ser un número limpio, como una cantidad o una edad, use `Number()` y luego compruebe `Number.isNaN()` y el rango. Cuando la entrada tiene una unidad u otro texto al final, como `"20px"` o `"3 items"`, use `parseInt()` o `parseFloat()`. Cuando necesite texto para mostrar, use una plantilla literal o `String()`. Cuando necesite un sí o un no a partir de cualquier valor, use `Boolean()` o `!!`. Escribir la conversión de forma explícita, cerca del punto donde los datos entran al programa, mantiene el resto del código libre de sorpresas.

## Cómo funciona en la práctica

Tomas corrige el campo de la cantidad en tres pasos: leer, convertir y validar.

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

La salida es `3`, `null`, `null`, `null` y `9`. El texto en blanco, el texto que no es un número, los decimales y los números menores que uno se rechazan antes de hacer cualquier cálculo. El error original también queda claro: con texto, `"3" + 3` une los textos en `"33"`, mientras que después de convertir, `3 * 3` es `9`.

Después escribe un pequeño formateador de precios para la pantalla, que devuelve una cadena con dos decimales.

```js
const price = Number("19.9");
const display = price.toFixed(2) + " EUR";
console.log(display);
console.log(typeof price.toFixed(2));
console.log(parseFloat("19.90 EUR"));
```

La salida es `19.90 EUR`, `string` y `19.9`. Usa `Number()` para el campo del formulario, porque un campo con texto adicional debe rechazarse, y `parseFloat` solo para un texto importado que tiene una unidad al final.

Tras la publicación, el soporte ya no informa de totales `NaN`. El equipo añade `parseQuantity` al archivo de funciones auxiliares compartido.

## Errores comunes

- **Olvidar que los valores de formulario son texto.** `"3" + 3` es `"33"`. Convierta primero.
- **Confiar en `Number("")`.** Es `0`, no `NaN`. Compruebe si el texto está vacío.
- **Usar `parseInt` sin base.** Indique siempre 10 para que la intención quede clara.
- **Esperar que `parseInt` redondee.** `parseInt("3.9")` es `3`. Elimina los decimales.
- **Llamar a `toString()` sobre `null` o `undefined`.** Lanza un `TypeError`. Use `String(value)`.
- **Usar la función global `isNaN` con texto.** Convierte primero. Use `Number.isNaN` sobre el valor convertido.

## Enfoque del examen

- Prediga el resultado de `Number()`, `parseInt()`, `parseFloat()`, `String()` y `Boolean()` con entradas dadas.
- Sepa que `Number()` rechaza cualquier texto incorrecto, mientras que `parseInt` y `parseFloat` leen la parte inicial.
- Enumere los valores falsy y reconozca sorpresas verdaderas como `"0"` y `[]`.
- Compruebe `NaN` correctamente.
- Sepa que los datos leídos de campos de formulario y de cuadros de diálogo son cadenas.

## Resumen

- La conversión explícita significa llamar usted mismo a `Number()`, `String()`, `Boolean()`, `parseInt()` o `parseFloat()`.
- `Number("12px")` es `NaN`, `parseInt("12px")` es `12`, y `Number("")` es `0`.
- `parseInt` acepta una base como segundo argumento. Indíquela siempre.
- Los valores falsy son `false`, `0`, `-0`, `0n`, `""`, `null`, `undefined` y `NaN`.
- Use `Number.isNaN()` para comprobar un valor convertido.
- Valide la entrada después de convertirla.
