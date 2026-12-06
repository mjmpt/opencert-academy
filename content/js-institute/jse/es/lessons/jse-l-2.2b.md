---
id: jse-l-2.2b
exam: jse
lang: es
title: "Booleanos, null, undefined y typeof"
summary: "Los primitivos restantes: los valores booleanos, null como valor vacío intencionado, undefined como ausencia de valor, y el operador typeof, incluida su célebre respuesta para null."
---

## Escenario

Un formulario del sitio de reservas tiene un campo opcional de "nombre de la empresa". Algunos pedidos llegan con `null`, otros con `undefined` y otros con una cadena vacía, y el código de facturación imprime la palabra "undefined" en las facturas en papel de tres clientes. El ticket dice: "Dejen de imprimir undefined, y explíquenme cuál es la diferencia entre todos estos valores vacíos." Tomás necesita entender los últimos tres primitivos, `boolean`, `null` y `undefined`, y el operador `typeof` que usará para distinguirlos.

## Lo que necesita saber

### Los siete tipos primitivos

Un **primitivo** es un valor que no es un objeto y no tiene métodos propios que lo modifiquen. El glosario de MDN enumera los tipos de datos primitivos: string, number, bigint, boolean, undefined, symbol y null. Este curso cubre seis de ellos, porque el objetivo del examen menciona boolean, number, bigint, string, null y undefined. Un valor primitivo es inmutable: se puede reemplazar, pero no cambiar en el mismo sitio.

### Boolean

El tipo **boolean** tiene exactamente dos valores: `true` y `false`. Se escriben en minúsculas, sin comillas. Un booleano es el resultado de cada comparación, y controla cada condición de `if` y de bucle.

```js
const stock = 0;
const isAvailable = stock > 0;
console.log(isAvailable);
console.log(typeof isAvailable);
console.log("false" === false);
```

La salida es `false`, `boolean` y `false`. La cadena `"false"` es texto, y no es el booleano `false`. Un error habitual de principiantes es guardar `"false"` como texto y luego usarlo como condición, porque en una condición cualquier cadena no vacía es verdadera.

### undefined

`undefined` es el valor de algo que todavía no tiene valor. Aparece de cuatro formas cotidianas.

1. Una variable declarada sin valor contiene `undefined`.
2. Leer una propiedad que no existe en un objeto devuelve `undefined`.
3. Una función que no tiene sentencia `return` devuelve `undefined`.
4. Un parámetro que no se pasa en la llamada vale `undefined` dentro de la función.

```js
let company;
const order = { id: 7 };
function logIt() {}
console.log(company);
console.log(order.company);
console.log(logIt());
```

Las tres líneas imprimen `undefined`. Esto es lo que Tomás encuentra en la factura: el código imprimía la propiedad `company`, que nunca existió en esos pedidos.

### null

`null` es un valor que usted asigna **a propósito** para indicar "aquí no hay ningún valor". El desarrollador escribe `null`. El motor no lo produce para una propiedad ausente. Por ejemplo, una función de búsqueda puede devolver `null` cuando no encuentra nada, y un campo de formulario puede ponerse en `null` después de que el usuario lo borre.

```js
let selectedSeat = null;
console.log(selectedSeat);
console.log(typeof selectedSeat);
```

La salida es `null` y luego `object`. Esa segunda línea es una peculiaridad histórica bien conocida: `typeof null` es `"object"`, aunque `null` sea un primitivo y no un objeto. Tenga presente este dato. Es uno de los detalles favoritos de los exámenes.

### typeof

El operador `typeof` devuelve una cadena que indica el tipo de su operando. Puede escribirse con o sin paréntesis: `typeof x` o `typeof(x)`.

|| Valor | Resultado de `typeof` |
||---|---|
|| `42`, `NaN` | `"number"` |
|| `42n` | `"bigint"` |
|| `"text"` | `"string"` |
|| `true` | `"boolean"` |
|| `undefined` | `"undefined"` |
|| `null` | `"object"` |
|| `[1, 2]` | `"object"` |
|| `{ a: 1 }` | `"object"` |
|| una función | `"function"` |

Las últimas filas muestran una limitación: `typeof` no distingue un arreglo de un objeto simple. Para los arreglos, use `Array.isArray(value)`. Para `null`, compare directamente con `value === null`.

### undefined frente a null frente a cadena vacía

Estos tres valores se confunden con frecuencia.

|| Valor | Significado | Quién lo crea | En una condición |
||---|---|---|---|
|| `undefined` | Nunca se asignó ningún valor | El motor | Se trata como false |
|| `null` | Vacío intencionadamente | El desarrollador | Se trata como false |
|| `""` | Una cadena con cero caracteres | El usuario o el desarrollador | Se trata como false |

Los tres son valores distintos, así que `===` los trata como diferentes. Las siguientes lecciones explican por qué todos se comportan como `false` en una condición, y qué hace `==` con ellos.

### Comprobar un valor de forma segura

Para saber si una variable tiene un valor real, compare de la manera que corresponda a su intención.

```js
const company = undefined;
console.log(company === undefined);
console.log(company === null);
console.log(company == null);
```

La salida es `true`, `false` y `true`. La última línea usa igualdad no estricta, donde `null == undefined` es `true` y solo esos dos valores coinciden. Muchos equipos permiten `== null` precisamente para este propósito, mientras que la forma estricta es más fácil de leer. Elija un estilo y utilícelo en todo el proyecto.

## Cómo funciona en la práctica

Tomás abre el código de facturación. Construye la línea de la empresa así.

```js
const order = { id: 7, name: "Ada" };
console.log("Company: " + order.company);
```

La salida es `Company: undefined`, porque `order.company` no existe, y el operador de suma convierte `undefined` en el texto `"undefined"`. Lo corrige con una comprobación y un valor alternativo para la cadena vacía y para los otros dos valores vacíos.

```js
function companyLine(order) {
  if (order.company === undefined || order.company === null || order.company === "") {
    return "Company: not given";
  }
  return "Company: " + order.company;
}
console.log(companyLine({ id: 7 }));
console.log(companyLine({ id: 8, company: null }));
console.log(companyLine({ id: 9, company: "" }));
console.log(companyLine({ id: 10, company: "Acme" }));
```

Las cuatro líneas imprimen `Company: not given` tres veces y `Company: Acme`. Los tres tipos de vacío se gestionan en un solo lugar.

Para averiguar qué envía realmente el formulario, añade una línea de depuración con `typeof` para cada campo.

```js
const fields = [undefined, null, "", 0, false, "false"];
for (const value of fields) {
  console.log(typeof value);
}
```

Las seis líneas imprimen `undefined`, `object`, `string`, `number`, `boolean` y `string`. La lista muestra que `null` informa `object`, y que `"false"` es una cadena. El ticket se cierra con un comentario breve: la propiedad faltaba, no era null.

## Errores comunes

- **Usar `typeof` para detectar `null`.** Devuelve `"object"`. Use `value === null`.
- **Usar `typeof` para detectar arreglos.** También devuelve `"object"`. Use `Array.isArray()`.
- **Escribir booleanos como texto.** `"true"` y `"false"` son cadenas, y ambas son verdaderas en una condición. Use los valores reales.
- **Imprimir una propiedad que puede no existir.** El texto `undefined` aparece en pantalla. Compruebe antes o defina un valor predeterminado.
- **Asignar `undefined` a propósito.** Use `null` para "vacío por intención", y deje que `undefined` signifique "nunca asignado".
- **Escribir `True` o `False` con mayúscula inicial.** JavaScript distingue mayúsculas de minúsculas. `True` es un nombre que no existe, y genera un `ReferenceError`.

## Enfoque del examen

- Enumere los tipos primitivos e indique el resultado de `typeof` para un valor dado, incluido `null`.
- Distinga `undefined` de `null` y nombre las situaciones en las que aparece cada uno.
- Conozca las cuatro fuentes habituales de `undefined`.
- Elija una forma correcta de comprobar `null`, `undefined` o un arreglo.
- Sepa que `true` y `false` van en minúsculas y no son cadenas.

## Resumen

- Boolean tiene dos valores, `true` y `false`, que se escriben sin comillas.
- `undefined` significa que no se asignó ningún valor. El motor lo produce para los valores ausentes.
- `null` es un valor que el desarrollador asigna para indicar "vacío a propósito".
- `typeof null` es `"object"`, una peculiaridad histórica. `typeof` de un arreglo también es `"object"`.
- `typeof` de una función es `"function"`.
- Compare con `=== null` o `=== undefined`, y use `Array.isArray()` para los arreglos.
