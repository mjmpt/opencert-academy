---
id: jse-l-2.1
exam: jse
lang: es
title: "Declarar variables y constantes con let, const y var"
summary: "Cómo declarar variables con let, constantes con const y por qué var es la forma antigua, con reglas de nombres, valores iniciales, reasignación y los errores que acompañan a cada una."
---

## Escenario

Un compañero envía a Tomás un comentario de revisión de código: "¿Por qué `total` se declara con `var`? Use `const` aquí y `let` allá, y cambie el nombre de `x1` por algo legible." Tomás ha usado `var` en todos los tutoriales que ha seguido. Ahora debe aprender qué hacen las tres palabras clave, cuándo es la opción correcta cada una y qué reglas de nombres impone el lenguaje. La revisión bloquea una publicación, así que quiere hacerlo bien.

## Lo que necesita saber

### Qué es una variable

Una **variable** es un espacio con nombre en memoria que guarda un valor. Se le asigna un nombre, se almacena un valor y después se usa ese nombre. El valor puede ser un número, un texto, una lista y más. JavaScript es **tipado dinámicamente**: la variable en sí no tiene un tipo fijo. El valor sí tiene uno, y una misma variable puede contener un número ahora y un texto después (si se declara de forma que permita la reasignación).

```js
let count = 3;
console.log(count);
count = "three";
console.log(count);
```

Esto imprime `3` y luego `three`. Cambiar el tipo de esta forma es válido, pero es fuente de errores, así que conserve un solo tipo de valor por variable.

### let: una variable que puede cambiar

`let` declara una variable reasignable y de ámbito de bloque. Puede asignarle un valor al declararla o más tarde.

```js
let score = 10;
score = score + 5;
console.log(score);

let pending;
console.log(pending);
```

La primera llamada a `console.log` imprime `15`. Una variable `let` declarada sin valor contiene `undefined`, así que la segunda imprime `undefined`. No se puede declarar dos veces el mismo nombre con `let` en el mismo ámbito. Hacerlo produce un `SyntaxError`, que se detecta antes de que el script se ejecute.

### const: un nombre que no puede reasignarse

`const` declara una **constante**: un nombre que no puede volver a recibir una asignación después de su primer valor. Una `const` debe recibir un valor en la misma sentencia. Intentar asignarle un valor nuevo más tarde genera un `TypeError`.

```js
const TAX_RATE = 0.2;
console.log(TAX_RATE);
try {
  TAX_RATE = 0.25;
} catch (error) {
  console.log(error.name);
}
```

La salida es `0.2` y luego `TypeError`. Una declaración `const` sin valor, como `const a;`, es un `SyntaxError`.

Un detalle importante: `const` protege el **enlace**, no el valor que contiene. Si la constante guarda un objeto o un arreglo, todavía puede cambiar el contenido. Lo que no puede hacer es apuntar el nombre a otro objeto.

```js
const cart = ["pen"];
cart.push("book");
console.log(cart);
```

Esto imprime `[ 'pen', 'book' ]`. El arreglo cambió, y el nombre `cart` sigue apuntando al mismo arreglo.

### var: la forma antigua

Antes de 2015, la única palabra clave era `var`. Sigue funcionando, y la encontrará en código antiguo. Se diferencia de `let` y `const` en dos aspectos importantes. Tiene ámbito de función en lugar de ámbito de bloque, y permite declarar dos veces el mismo nombre en un mismo ámbito. La siguiente lección trata el ámbito en detalle. Por ahora, la regla práctica es: en código nuevo, use `const` por defecto, use `let` cuando el valor deba cambiar, y evite `var`.

|| Palabra clave | Permite reasignar | Redeclarar en el mismo ámbito | Ámbito | Requiere valor al declarar |
||---|---|---|---|---|
|| `let` | Sí | No | Bloque | No |
|| `const` | No | No | Bloque | Sí |
|| `var` | Sí | Sí | Función | No |

### Reglas de nombres

Un nombre (un **identificador**) debe cumplir estas reglas.

- Puede contener letras, dígitos, el guion bajo `_` y el signo de dólar `$`.
- No debe empezar por un dígito. `1stPlace` es un error de sintaxis, `place1` es válido.
- Distingue **mayúsculas de minúsculas**: `total`, `Total` y `TOTAL` son tres nombres diferentes.
- No debe ser una palabra reservada, como `let`, `const`, `if`, `for` o `function`.
- No puede contener espacios ni guiones: `user-name` se lee como `user` menos `name`.

Por convención, los nombres de variables comunes usan **camelCase** (`totalPrice`, `isLoggedIn`). Las constantes que guardan ajustes fijos suelen escribirse en mayúsculas con guiones bajos (`MAX_ITEMS`). Elija nombres que indiquen qué significa el valor. `x1` no le dice nada a la siguiente persona que lea el código, mientras que `ticketCount` sí.

### Declarar varias variables y asignar después

Puede declarar varias variables en una sola sentencia separándolas con comas, pero una declaración por línea se lee mejor. También puede declarar primero y asignar después.

```js
let firstName, lastName;
firstName = "Ada";
lastName = "Lovelace";
console.log(firstName + " " + lastName);
```

La salida es `Ada Lovelace`. Declarar un nombre lo crea. Una asignación simple, como `firstName = "Ada"`, solo funciona sobre un nombre que ya existe. Asignar a un nombre que nunca se declaró es un error en modo estricto y un accidente riesgoso en modo no estricto, así que declare siempre primero.

## Cómo funciona en la práctica

Tomás reescribe el script de pago que señaló el revisor. La versión anterior era así.

```js
var total = 0;
var x1 = 12.5;
var x2 = 4;
var total = x1 * x2;
console.log(total);
```

Funciona, pero `var` permitió declarar `total` dos veces sin ninguna advertencia, y `x1` y `x2` no tienen significado. Lo reescribe.

```js
const unitPrice = 12.5;
const quantity = 4;
let total = 0;
total = unitPrice * quantity;
console.log(total);
```

La salida es `50`. Usó `const` para los valores que no cambian (`unitPrice`, `quantity`) y `let` para `total`, que recibe un valor más tarde. Si él o un compañero intenta cambiar `quantity` por error, el motor genera un `TypeError` en lugar de usar en silencio un número incorrecto.

Después escribe en la descripción de la solicitud de cambios una tabla rápida con las reglas, para que el equipo tenga una referencia. También ejecuta tres comprobaciones en la consola para ver los errores con sus propios ojos.

```js
try {
  eval("let a = 1; let a = 2;");
} catch (error) {
  console.log(error.name);
}
try {
  eval("const b;");
} catch (error) {
  console.log(error.name);
}
try {
  const c = 1;
  c = 2;
} catch (error) {
  console.log(error.name);
}
```

Las tres líneas imprimen `SyntaxError`, `SyntaxError` y `TypeError`. Redeclarar con `let` y una `const` sin valor se detectan al analizar el código, por eso son errores de sintaxis. Reasignar una `const` se detecta cuando se ejecuta la asignación, por eso es un error de tipo. El comentario de revisión queda resuelto, y la solicitud de cambios se fusiona esa misma tarde.

## Errores comunes

- **Usar `var` por costumbre.** Permite la redeclaración y tiene ámbito de función, y ambas cosas ocultan errores. Prefiera `const` y `let`.
- **Declarar una `const` sin valor.** `const rate;` es un error de sintaxis. Asígnele un valor de inmediato.
- **Pensar que `const` congela un objeto.** Solo impide reasignar el nombre. El contenido de un arreglo o de un objeto todavía puede cambiar.
- **Empezar un nombre con un dígito o usar un guion.** `2ndTry` y `user-name` no son identificadores válidos.
- **Mezclar mayúsculas y minúsculas.** `userName` y `username` son variables distintas. Una errata genera un `ReferenceError` o una variable nueva y vacía.
- **Redeclarar un nombre `let`.** Declare una vez y luego asigne. Escribir `let` dos veces para el mismo nombre en un mismo ámbito es un error de sintaxis.

## Enfoque del examen

- Elija entre `let`, `const` y `var` para una situación descrita.
- Prediga el resultado de reasignar una `const` y de declarar una `const` sin valor.
- Reconozca identificadores válidos e inválidos, y recuerde que distinguen mayúsculas de minúsculas.
- Sepa que una variable `let` sin valor contiene `undefined`.
- Sepa que `const` no impide cambios en el contenido de un arreglo o de un objeto.

## Resumen

- `let` declara una variable que puede cambiar. `const` declara un nombre que no puede reasignarse.
- `var` es la palabra clave antigua: tiene ámbito de función, permite redeclarar y conviene evitarla en código nuevo.
- Una `const` necesita un valor al declararse. Reasignarla genera un `TypeError`.
- Los nombres distinguen mayúsculas de minúsculas, no pueden empezar por un dígito y no pueden ser palabras reservadas.
- `const` protege el nombre, no el contenido de un objeto o de un arreglo.
- Use `const` por defecto y `let` solo cuando el valor deba cambiar.
