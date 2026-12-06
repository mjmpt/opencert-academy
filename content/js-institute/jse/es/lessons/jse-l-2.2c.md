---
id: jse-l-2.2c
exam: jse
lang: es
title: "Arreglos"
summary: "Creación de arreglos, lectura y escritura de elementos por índice, length, push, pop, includes y slice, y por qué los arreglos son objetos que cambian en el mismo sitio."
---

## Escenario

El sitio de reservas necesita un carrito de compra. A Tomás le piden: "El carrito es una lista de artículos. Muestre cuántos hay, añada uno nuevo, quite el último y compruebe si el cupón ya está en la lista." Una lista ordenada de valores es exactamente para lo que sirve un arreglo. Hasta ahora solo había usado variables sueltas, y la idea de una variable con muchos valores, cada uno con su propia posición, es nueva para él.

## Lo que necesita saber

### Qué es un arreglo

Un **arreglo** (array) es una lista ordenada de valores. Se crea con corchetes, separando los valores con comas. Los valores se llaman **elementos**, y pueden ser de cualquier tipo, mezclados o no.

```js
const cart = ["pen", "notebook", "stapler"];
const mixed = [1, "two", true, null];
const empty = [];
console.log(cart);
console.log(mixed.length);
console.log(empty.length);
```

La salida es `[ 'pen', 'notebook', 'stapler' ]`, `4` y `0`.

### Índice y length

Cada elemento tiene un **índice**, su posición, y los índices empiezan en **0**. MDN describe los arreglos como indexados desde cero: el primer elemento está en el índice 0 y el último en `length-1`. Se lee o se cambia un elemento con corchetes.

```js
const cart = ["pen", "notebook", "stapler"];
console.log(cart[0]);
console.log(cart[2]);
console.log(cart[3]);
cart[1] = "folder";
console.log(cart);
console.log(cart[cart.length - 1]);
```

La salida es `pen`, `stapler`, `undefined`, `[ 'pen', 'folder', 'stapler' ]` y `stapler`. Leer un índice que no existe devuelve `undefined`, no un error. El último elemento siempre está en `array.length-1`.

La propiedad `length` es el número de elementos, y siempre es uno más que el índice más alto. Se actualiza sola cuando se añaden elementos.

### Añadir y quitar al final

Dos métodos trabajan sobre el final del arreglo.

- `push(value)` añade uno o más elementos al final y devuelve la **nueva longitud**.
- `pop()` elimina el último elemento y lo devuelve.

```js
const cart = ["pen"];
const newLength = cart.push("book");
console.log(newLength);
console.log(cart);
const removed = cart.pop();
console.log(removed);
console.log(cart);
```

La salida es `2`, `[ 'pen', 'book' ]`, `book` y `[ 'pen' ]`. Ambos métodos cambian el propio arreglo. Hay dos métodos más que trabajan al inicio: `shift()` elimina el primer elemento y `unshift(value)` añade uno al inicio.

### Búsqueda

`includes(value)` devuelve `true` si el arreglo contiene el valor, y `false` si no. El método `indexOf(value)` devuelve el índice de la primera coincidencia, o `-1` si no hay ninguna.

```js
const cart = ["pen", "voucher", "book"];
console.log(cart.includes("voucher"));
console.log(cart.includes("lamp"));
console.log(cart.indexOf("book"));
console.log(cart.indexOf("lamp"));
```

La salida es `true`, `false`, `2` y `-1`. Estas comprobaciones comparan con igualdad estricta, así que `"1"` y `1` son distintos.

### Copiar una parte de un arreglo

`slice(start, end)` devuelve un arreglo **nuevo** con una copia superficial de los elementos desde `start` hasta `end`, sin incluir este último. El arreglo original no cambia. Sin argumentos, copia todo el arreglo.

```js
const items = ["a", "b", "c", "d"];
console.log(items.slice(1, 3));
console.log(items.slice(2));
console.log(items);
```

La salida es `[ 'b', 'c' ]`, `[ 'c', 'd' ]` y `[ 'a', 'b', 'c', 'd' ]`.

### Los arreglos son objetos

El `typeof` de un arreglo es `"object"`. Los arreglos se almacenan por referencia. Si asigna un arreglo a una segunda variable, ambos nombres apuntan a la **misma** lista, y un cambio a través de uno de ellos se ve también en el otro.

```js
const a = [1, 2];
const b = a;
b.push(3);
console.log(a);
console.log(a === [1, 2, 3]);
console.log(Array.isArray(a));
```

La salida es `[ 1, 2, 3 ]`, `false` y `true`. Dos arreglos separados con el mismo contenido nunca son iguales con `===`, porque la comparación mira la identidad, no el contenido. Para comprobar si un valor es un arreglo, use `Array.isArray()`.

|| Método | Cambia el arreglo | Devuelve |
||---|---|---|
|| `push(x)` | Sí | Nueva longitud |
|| `pop()` | Sí | El último elemento eliminado |
|| `shift()` | Sí | El primer elemento eliminado |
|| `unshift(x)` | Sí | Nueva longitud |
|| `includes(x)` | No | `true` o `false` |
|| `indexOf(x)` | No | Índice o `-1` |
|| `slice(a, b)` | No | Un arreglo nuevo |

### Arreglos anidados

Un elemento puede ser a su vez un arreglo. Una tabla de filas y columnas es un arreglo de arreglos. Se lee con dos índices: `grid[1][0]` es el primer elemento de la segunda fila.

## Cómo funciona en la práctica

Tomás construye el carrito del sitio de reservas y pone en orden las cuatro peticiones del ticket.

```js
const cart = [];
cart.push("ticket-adult");
cart.push("ticket-child");
cart.push("voucher");
console.log(`Items in cart: ${cart.length}`);

if (cart.includes("voucher")) {
  console.log("Voucher already added");
}

const lastItem = cart.pop();
console.log(`Removed: ${lastItem}`);
console.log(cart);
```

La salida es `Items in cart: 3`, `Voucher already added`, `Removed: voucher` y `[ 'ticket-adult', 'ticket-child' ]`. Cada función pedida es una línea de código.

Después añade una vista previa de "los dos primeros artículos", y comprueba que no altera el carrito.

```js
const cart = ["ticket-adult", "ticket-child", "voucher"];
const preview = cart.slice(0, 2);
preview.push("extra");
console.log(preview);
console.log(cart);
console.log(cart[10]);
```

La salida es `[ 'ticket-adult', 'ticket-child', 'extra' ]`, luego el carrito con sus tres artículos, y `undefined`. La vista previa es un arreglo separado, así que añadir algo en ella no afectó al carrito. La última línea muestra que leer una posición más allá del final devuelve `undefined`.

Por último, advierte a su compañero sobre la regla de referencia. En una rama anterior, una función recibía el carrito y llamaba a `push` sobre él, y la lista del llamador crecía sin que nadie lo notara. Pasar `cart.slice()` crea una copia cuando la función no debe cambiar el original. El ticket queda cerrado.

## Errores comunes

- **Contar desde 1.** El primer elemento es el índice 0. `cart[1]` es el segundo elemento.
- **Usar `array.length` como último índice.** El último índice es `length-1`. `cart[cart.length]` es `undefined`.
- **Suponer que `slice` cambia el arreglo.** Devuelve una copia. El original permanece igual.
- **Comparar arreglos con `===`.** Dos arreglos con el mismo contenido son objetos distintos. Compare elemento por elemento.
- **Pensar que `const` vuelve fijo un arreglo.** `const` impide reasignar el nombre, pero `push` y `pop` siguen funcionando.
- **Copiar con `=`.** `const b = a` crea un segundo nombre para el mismo arreglo. Use `slice()` para copiar.

## Enfoque del examen

- Cree arreglos, lea y escriba elementos por índice, y prediga `undefined` para un índice inexistente.
- Sepa qué métodos cambian el arreglo y qué devuelven.
- Use `length` correctamente, incluido el modismo del último elemento.
- Explique por qué `typeof []` es `"object"` y cómo comprobar si algo es un arreglo.
- Prediga el efecto de asignar un arreglo a una segunda variable.

## Resumen

- Un arreglo es una lista ordenada escrita con corchetes e indexada desde 0.
- `length` es el número de elementos. El último elemento está en `length-1`.
- `push` y `pop` cambian el final del arreglo, y `push` devuelve la nueva longitud.
- `includes` e `indexOf` buscan sin cambiar el arreglo. `slice` devuelve una copia de una parte de él.
- Los arreglos son objetos y se comparten por referencia, así que asignar uno no lo copia.
- Dos arreglos con el mismo contenido no son estrictamente iguales.
