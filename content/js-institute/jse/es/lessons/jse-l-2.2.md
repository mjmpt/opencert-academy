---
id: jse-l-2.2
exam: jse
lang: es
title: "Números, BigInt y cadenas"
summary: "El tipo number (dobles IEEE 754, NaN, Infinity, enteros seguros), el tipo BigInt para enteros muy grandes, y las cadenas: comillas, plantillas literales, length, indexado e inmutabilidad."
---

## Escenario

El sitio de reservas muestra un precio total, y una clienta escribe: "Su página dice que mis dos artículos cuestan 0.30000000000000004 euros." Un segundo informe llega del generador de números de pedido: después del número 9007199254740993, los últimos dígitos son incorrectos. Y la plantilla del correo de confirmación necesita unir en una sola frase un nombre y un total, sin un lío de signos más. Tomás debe explicar los tres casos, y las explicaciones llevan directamente a cómo JavaScript almacena los números, para qué sirve BigInt y cómo funcionan las cadenas y las plantillas literales.

## Lo que necesita saber

### El tipo number

JavaScript tiene un único tipo de número ordinario para enteros y decimales. Un valor de este tipo es un número en **formato binario IEEE 754 de 64 bits en doble precisión**. Se escriben como literales: `42`, `3.14`, `-7`, `2e3` (que equivale a 2000).

Como el formato es binario, algunas fracciones decimales no pueden almacenarse de forma exacta. Esto no es un error de JavaScript. Así funcionan los números de punto flotante en muchos lenguajes.

```js
console.log(0.1 + 0.2);
console.log(0.1 + 0.2 === 0.3);
console.log((0.1 + 0.2).toFixed(2));
```

Las tres líneas imprimen `0.30000000000000004`, `false` y `0.30`. El método `toFixed(2)` devuelve una **cadena** con dos decimales, lo cual sirve para mostrar un precio, pero es texto, no un número. Nunca compare dos resultados decimales con `===`. Para el dinero, una práctica habitual es guardar los importes en céntimos enteros y dividir solo al mostrarlos.

### Valores numéricos especiales

El tipo number incluye tres valores especiales.

- `Infinity` y `-Infinity` son el resultado de dividir entre cero, o de valores demasiado grandes para almacenarse.
- `NaN` significa "Not a Number" (no es un número). Es el resultado de una operación numérica fallida, como `0 / 0` o `Number("hello")`. `NaN` es de tipo number, y no es igual a nada, ni siquiera a sí mismo.

```js
console.log(1 / 0);
console.log(0 / 0);
console.log(typeof NaN);
console.log(NaN === NaN);
console.log(Number.isNaN(NaN));
```

La salida es `Infinity`, `NaN`, `number`, `false`, `true`. Para comprobar si un valor es `NaN`, use `Number.isNaN(value)`.

### Enteros seguros y el límite

Los enteros son exactos solo hasta un límite: `Number.MAX_SAFE_INTEGER`, que es 9007199254740991 (2 elevado a 53, menos 1). A partir de ese valor, enteros distintos pueden terminar con el mismo valor almacenado. Esa es la causa de los números de pedido incorrectos del escenario.

```js
console.log(Number.MAX_SAFE_INTEGER);
console.log(9007199254740992 === 9007199254740993);
```

La salida es `9007199254740991` y después `true`, lo que muestra que dos enteros distintos se han vuelto iguales.

### BigInt

El tipo **BigInt** almacena enteros de cualquier tamaño de forma exacta. Se crea un BigInt añadiendo `n` al final de un literal entero o llamando a `BigInt()`.

```js
const big = 9007199254740993n;
console.log(big + 2n);
console.log(typeof big);
```

La salida es `9007199254740995n` y `bigint`. Hay dos reglas importantes. Primera: no se pueden mezclar BigInt y Number en una operación aritmética. `1n + 1` genera un `TypeError`. Convierta primero uno de los dos lados. Segunda: un BigInt no tiene decimales: `5n / 2n` da `2n`. Use BigInt solo cuando realmente necesite enteros grandes exactos, como números de pedido largos.

### Cadenas

Una **cadena** (string) es una secuencia de caracteres, que se usa para texto. Se escribe entre comillas simples, comillas dobles o acentos graves (backticks). Las comillas simples y dobles se comportan igual. MDN describe las cadenas como secuencias de unidades de código UTF-16, por eso algunos caracteres especiales cuentan como dos en `length`.

```js
const first = 'Ada';
const last = "Lovelace";
console.log(first.length);
console.log(first[0]);
console.log(first + " " + last);
console.log(last.toUpperCase());
```

La salida es `3`, `A`, `Ada Lovelace` y `LOVELACE`. Los índices empiezan en 0. La propiedad `length` indica el número de caracteres. Las cadenas son **inmutables**: métodos como `toUpperCase()` devuelven una cadena nueva y dejan la original sin cambios, y asignar algo a `first[0]` no hace nada.

Para poner dentro de una cadena una comilla del mismo tipo, use el otro tipo, o un **escape** con una barra invertida: `"She said \"hi\""`. Los escapes habituales son `\n` para un salto de línea y `\\` para una barra invertida.

### Plantillas literales

Una **plantilla literal** (template literal) usa acentos graves. Puede contener saltos de línea, e inserta el valor de cualquier expresión escrita como `${...}`.

```js
const name = "Ada";
const total = 12.5 * 2;
console.log(`Hello ${name}, your total is ${total} euros.`);
```

La salida es `Hello Ada, your total is 25 euros.` Sustituye las cadenas largas de signos `+` y es la solución limpia para la plantilla del correo.

|| Tipo | Ejemplo de literal | `typeof` | Notas |
||---|---|---|---|
|| Number | `42`, `3.14`, `NaN` | `number` | Doble IEEE 754, enteros exactos hasta `MAX_SAFE_INTEGER` |
|| BigInt | `42n` | `bigint` | Enteros grandes exactos, no se mezcla con Number |
|| String | `"hi"`, `'hi'`, `` `hi` `` | `string` | Inmutable, índices desde 0 |

## Cómo funciona en la práctica

Tomás resuelve los tres tickets uno por uno. Para el precio, el equipo guarda los importes como céntimos enteros y construye el texto de visualización al final.

```js
const itemOneCents = 10;
const itemTwoCents = 20;
const totalCents = itemOneCents + itemTwoCents;
const euros = (totalCents / 100).toFixed(2);
console.log(`Total: ${euros} EUR`);
```

La salida es `Total: 0.30 EUR`. Todas las sumas se hacen con enteros exactos, y solo la última línea produce una cadena decimal.

Para los números de pedido, comprueba si un valor sigue siendo seguro, y usa BigInt para los largos.

```js
const orderId = 9007199254740993n;
const next = orderId + 1n;
console.log(next);
console.log(Number.isSafeInteger(9007199254740993));
```

La salida es `9007199254740994n` y `false`. El BigInt conserva todos los dígitos. La función `Number.isSafeInteger()` devuelve `false` para el número normal, lo que le advierte que no debe guardar el identificador como Number.

Para el correo, construye la frase con una plantilla literal y algunas operaciones de cadenas.

```js
const customer = "  ada lovelace ";
const clean = customer.trim();
const label = clean[0].toUpperCase() + clean.slice(1);
console.log(`Dear ${label}, your order is confirmed.`);
console.log(label.length);
```

La salida es `Dear Ada lovelace, your order is confirmed.` y `12`. El método `trim()` elimina los espacios de ambos extremos. Anota que el resultado solo pone en mayúscula la primera letra, y comunica al responsable que dar formato al nombre completo requiere más código. Los tres tickets quedan cerrados.

## Errores comunes

- **Comparar decimales con `===`.** `0.1 + 0.2 === 0.3` es `false`. Redondee para mostrar, o trabaje en céntimos enteros.
- **Tratar `toFixed()` como un número.** Devuelve una cadena. Convertirla de nuevo con `Number()` es posible, pero entonces vuelven los problemas de redondeo.
- **Comprobar NaN con `===`.** `NaN === NaN` es `false`. Use `Number.isNaN()`.
- **Mezclar BigInt y Number.** `10n + 1` genera un `TypeError`. Convierta de forma deliberada.
- **Guardar identificadores muy largos como números.** A partir de `Number.MAX_SAFE_INTEGER` se pierden dígitos. Use una cadena o un BigInt.
- **Esperar que un método de cadena cambie la cadena.** Las cadenas son inmutables. Guarde el valor devuelto.

## Enfoque del examen

- Nombre los tipos primitivos tratados aquí y dé un literal para cada uno.
- Explique por qué `0.1 + 0.2` no es exactamente `0.3`, y qué significan `NaN` e `Infinity`.
- Use `length`, el indexado, la concatenación, las plantillas literales y algunos métodos de cadenas.
- Sepa que BigInt usa el sufijo `n` y que no se puede mezclar con Number.
- Use `Number.isNaN()` en lugar de `=== NaN`.

## Resumen

- Los números son dobles IEEE 754. Los resultados decimales pueden tener errores mínimos.
- `NaN` no es igual a sí mismo. `Infinity` resulta de dividir entre cero.
- Los enteros son exactos hasta `Number.MAX_SAFE_INTEGER`. BigInt (`123n`) almacena enteros más grandes de forma exacta.
- Las cadenas son secuencias inmutables de caracteres, con índice desde cero y una propiedad `length`.
- Las plantillas literales usan acentos graves y `${...}` para insertar valores.
- Los métodos de cadenas devuelven valores nuevos.
