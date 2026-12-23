---
id: jse-l-5.2b
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-5.2]
lang: es
title: "Callbacks"
summary: "Cómo se puede pasar una función a otra función, la diferencia entre fn y fn(), qué hacen forEach, map, filter y sort con un callback, y cómo setTimeout ejecuta un callback más tarde."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Glossary/Callback_function
    title: "Callback function (MDN glossary)"
    checked: 2026-12-06
    expect: ["callback function"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/forEach
    title: "Array.prototype.forEach() (MDN)"
    checked: 2026-12-06
    expect: ["forEach", "callbackFn"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/map
    title: "Array.prototype.map() (MDN)"
    checked: 2026-12-06
    expect: ["map", "callbackFn"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/filter
    title: "Array.prototype.filter() (MDN)"
    checked: 2026-12-06
    expect: ["filter", "callbackFn"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/sort
    title: "Array.prototype.sort() (MDN)"
    checked: 2026-12-06
    expect: ["compareFn", "sort"]
  - url: https://developer.mozilla.org/en-US/docs/Web/API/Window/setTimeout
    title: "Window.setTimeout() (MDN)"
    checked: 2026-12-06
    expect: ["setTimeout", "delay"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incidencia: `tickets.forEach(printTicket())` lanza TypeError
El sitio de reservas guarda una lista de entradas y tiene cuatro tareas con ella: imprimir cada entrada, obtener la lista de precios, conservar solo las entradas baratas y ordenar las funciones por precio. Tomás escribe cuatro bucles `for`, y el revisor le pide que pase una función a cada tarea en su lugar. Tomás convierte una línea y la página se rompe: escribió `tickets.forEach(printTicket())` con paréntesis, así que la función se ejecutó de inmediato y `forEach` recibió su resultado. El revisor señala la línea y dice: "Un **callback** es una función que se entrega a otra función, para que esa función decida cuándo ejecutarla." Esta lección trata sobre esa idea y sobre los métodos de array que se construyen sobre ella.
:::

## Pasar funciones como callbacks

### Una función es un valor, así que se pasa en lugar de llamarla

La lección 5.2 mostró que una función se puede guardar en una variable. El mismo hecho le da una **función callback**: una función que se pasa como argumento a otra función. La función que la recibe la llama cuando está lista.

```js
function greet(name) {
  return "Hello, " + name;
}
const shout = greet;
console.log(shout("Ada"));
```

La salida es `Hello, Ada`. El nombre `shout` y el nombre `greet` ahora se refieren al mismo objeto función. Nada se ejecutó hasta la llamada. Un callback se usa de la misma manera: usted no llama a la función que pasa, la llama el código que la recibe.

Este es el error del ticket. Escriba solo el nombre para pasar la función, y escriba paréntesis para llamarla.

```js
function printTicket(ticket) {
  console.log(ticket.show + " has " + ticket.seats + " seats");
}
const tickets = [{ show: "Hamlet", seats: 2 }];
tickets.forEach(printTicket);
```

La salida es `Hamlet has 2 seats`. Esta es la versión incorrecta.

```js
function report(name) {
  console.log("report for " + name);
}
const names = ["Ada", "Grace"];
names.forEach(report());
```

Este bloque imprime `report for undefined` y luego lanza `TypeError: undefined is not a function`. Los paréntesis llamaron a `report` de inmediato, sin argumento, y `forEach` recibió el resultado de esa llamada, que es `undefined`. La regla: **pase `printTicket`, no pase `printTicket()`**.

### forEach

`forEach` ejecuta un callback una vez por cada elemento del array, en orden. El callback recibe el elemento, su índice y el propio array, y la mayoría de las veces usted solo usa el primero. `forEach` devuelve `undefined`; su función es el efecto secundario, como imprimir. Un `return` dentro del callback actúa como `continue`, porque termina solo esa pasada. No existe `break`, así que use un bucle `for` normal cuando deba detenerse antes.

```js
const prices = [20, 8, 15];
prices.forEach(function (price, index) {
  console.log(index + ": " + price);
});
```

La salida es `0: 20`, `1: 8` y `2: 15`. El callback aquí es una expresión de función escrita directamente en la llamada. La lección 5.2 mostró la forma con flecha, que es más corta para la misma tarea: `prices.forEach((price) => console.log(price))`.

### map y filter

`map` construye un array **nuevo** con los valores que devuelve su callback. `filter` construye un array **nuevo** con los elementos cuyo resultado de callback es verdadero (truthy). Ninguno de los dos modifica el array original.

```js
const prices = [20, 8, 15];
const withFee = prices.map((p) => p * 1.05);
const cheap = prices.filter((p) => p < 15);
console.log(withFee);
console.log(cheap);
```

La salida es `[ 21, 8.4, 15.75 ]` y `[ 8 ]`. `map` devolvió un valor por elemento, y `filter` conservó solo el elemento que superó la prueba. Ambos dejaron `prices` sin cambios, lo que puede comprobar imprimiéndolo.

### sort y la función de comparación

`sort` ordena los elementos del array. Por defecto convierte los elementos en texto y los compara, lo que sorprende a todos una vez: `[10, 9, 2].sort()` devuelve `[ 10, 2, 9 ]`, porque `"10"` va antes que `"2"` como texto. Para comparar números, pase una **función de comparación** que devuelva un número negativo cuando el primer elemento va primero, cero cuando son iguales, y un número positivo cuando el segundo elemento va primero.

```js
const numbers = [10, 9, 2];
console.log(numbers.sort());
console.log([10, 9, 2].sort((a, b) => a-b));
```

La salida es `[ 10, 2, 9 ]` y `[ 2, 9, 10 ]`. Tenga en cuenta que `sort` cambia el array sobre el que se llama y devuelve ese mismo array. Por lo tanto, la primera línea también reordenó `numbers`. Copie primero con `slice()` cuando deba conservar el orden original.

### setTimeout y los callbacks posteriores

Hasta ahora el callback se ejecuta mientras su código sigue en marcha. `setTimeout` es distinto: programa el callback para ejecutarse **más tarde**, después de que termine el código actual y después de al menos el retardo indicado. El retardo es un número de **milisegundos**.

```js
console.log("start");
setTimeout(() => console.log("later"), 0);
console.log("end");
```

La consola muestra `start`, luego `end`, y `later` al final, aunque esté escrito en medio. El retardo `0` no significa "ahora"; significa "en cuanto termine el código actual". Un retardo de `200` espera aproximadamente una quinta parte de segundo. Así es como una página sigue funcionando mientras espera otra cosa.

### Qué método hace qué

| Método | Qué hace con el callback | Devuelve | Cambia el array original |
|---|---|---|---|
| `forEach` | lo ejecuta una vez por elemento | `undefined` | no |
| `map` | lo ejecuta una vez por elemento y recoge los resultados | un array nuevo | no |
| `filter` | lo ejecuta una vez por elemento y conserva los verdaderos | un array nuevo | no |
| `sort` | compara pares de elementos | el mismo array, ordenado | sí |
| `setTimeout` | lo ejecuta una vez, más tarde | un identificador de temporizador | no |

:::predict Prediga el orden de salida: `console.log("A"); setTimeout(() => console.log("B"), 0); console.log("C");`
Imprime `A`, `C` y luego `B`. Incluso con retardo `0`, `setTimeout` encola el callback para ejecutarse después de que termine el código síncrono actual.
:::

## Recorrido práctico: sustituir bucles por `forEach`, `map`, `filter` y `sort`

Tomás reemplaza los cuatro bucles por callbacks, y el código se vuelve más corto y más fácil de leer.

```js
const tickets = [
  { show: "Hamlet", seats: 2, price: 20 },
  { show: "Cats", seats: 4, price: 15 },
  { show: "Chess", seats: 1, price: 8 }
];

function printTicket(ticket) {
  console.log(ticket.show + ": " + ticket.seats + " seats");
}

tickets.forEach(printTicket);

const prices = tickets.map((t) => t.price);
const cheap = tickets.filter((t) => t.price < 15);
tickets.sort((a, b) => a.price-b.price);

console.log(prices);
console.log(cheap.map((t) => t.show));
console.log(tickets.map((t) => t.show));
```

La salida es `Hamlet: 2 seats`, `Cats: 4 seats`, `Chess: 1 seats`, `[ 20, 15, 8 ]`, `[ 'Chess' ]` y `[ 'Chess', 'Cats', 'Hamlet' ]`. La última línea muestra que `sort` cambió el propio `tickets`: ahora las funciones están en orden de precio. Tomás añade `const ordered = tickets.slice().sort(...)` en cualquier lugar donde el orden original deba conservarse.

El callback de `forEach` es una función con nombre, porque la misma función también se usa en otros lugares. Los callbacks de `map`, `filter` y `sort` son flechas escritas en el punto de uso, porque ocupan una línea y pertenecen solo a esa llamada.

La última tarea es el recordatorio que se envía después de guardar la reserva.

```js
console.log("booking saved");
setTimeout(function () {
  console.log("reminder sent");
}, 0);
console.log("done with the booking");
```

La consola muestra `booking saved`, luego `done with the booking`, y `reminder sent` al final. El recordatorio es un callback que se ejecuta después del código actual, que es exactamente lo que pedía el ticket: la página no debe esperar al sistema de correo.

:::warning Errores comunes con callbacks
- **Llamar al callback en lugar de pasarlo.** `forEach(print())` ejecuta la función de inmediato y pasa su resultado, que normalmente es `undefined`, y luego lanza un `TypeError`.
- **Esperar que `return` dentro de `forEach` detenga el bucle.** Solo termina esa llamada del callback. Use un bucle `for...of` con `break` cuando necesite detenerse antes.
- **Usar una función normal como callback y esperar que `this` sea su objeto.** Dentro de un callback normal, `this` no es el objeto. Una función flecha toma `this` del ámbito que la rodea, como explica la lección 5.2.
- **Cambiar el array mientras `forEach` lo recorre.** Añadir o quitar elementos durante el bucle da resultados impredecibles. Construya un array nuevo con `map` o `filter`.
- **Olvidar que `sort` cambia el array original.** Copie primero con `slice()` cuando importe el orden anterior.
- **Esperar que el orden por defecto compare números.** Sin función de comparación, los elementos se comparan como texto, así que `10` va antes que `2`.
- **Confiar en el momento exacto de `setTimeout`.** El callback se ejecuta después de al menos el retardo, y el navegador puede ejecutarlo incluso más tarde.
:::

:::exam-lens Qué evalúa JSE-5.2 (callbacks)
- Distinga un callback de una llamada, y escriba `forEach(fn)` en lugar de `forEach(fn())`.
- Prediga la salida de `forEach`, `map` y `filter` sobre un array pequeño.
- Escriba una función de comparación que ordene números, y explique qué significan un resultado negativo, cero y positivo.
- Sepa que `sort` cambia el array y que el orden por defecto compara texto.
- Explique que `setTimeout` ejecuta su callback más tarde, después del código actual, y que el retardo está en milisegundos.
:::

## Repaso rápido

- Un callback es una función que se pasa a otra función, la cual decide cuándo ejecutarla.
- Pase el nombre `fn`; escribir `fn()` la llama de inmediato y pasa el resultado.
- `forEach` ejecuta el callback por elemento y devuelve `undefined`; `map` y `filter` devuelven arrays nuevos.
- `sort` recibe una función de comparación y cambia el array en su lugar; sin ella, compara texto.
- `setTimeout` ejecuta un callback más tarde, después del código actual, con un retardo en milisegundos.
- Los callbacks son la base tanto de los métodos de array como del código temporizado que verá a continuación.
