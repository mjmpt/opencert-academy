---
id: jse-l-5.2
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-5.2]
lang: es
title: "Expresiones de función y funciones flecha"
summary: "Cómo una función puede guardarse en una variable, cómo la sintaxis flecha acorta una función, qué permite y qué no permite el hoisting, y por qué una función flecha no tiene this ni arguments propios."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/function
    title: "function expression (MDN)"
    checked: 2026-12-06
    expect: ["function expression", "hoisted"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Functions/Arrow_functions
    title: "Arrow functions (MDN)"
    checked: 2026-12-06
    expect: ["this", "arguments"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Functions
    title: "Functions (MDN)"
    checked: 2026-12-06
    expect: ["function expression", "arrow function"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisión de código: auxiliar flecha falla antes de declararse y pierde `this`
El equipo del sitio de reservas tiene una nueva regla de estilo: los auxiliares cortos se escriben como funciones flecha. Tomás convierte seis auxiliares del módulo de reservas. Dos cosas salen mal. En un archivo llama a un auxiliar por encima de la línea donde lo guardó en un `const`, y la página se detiene con un `ReferenceError`. En otro lugar convierte un método del objeto carrito en una función flecha, y `this.items` dentro de ella ya no es el carrito. Ninguno de los dos problemas es un misterio cuando se conocen dos hechos. Una función guardada en una variable es un **valor**, y ese valor se crea cuando se ejecuta su línea. Una función flecha toma su `this` del ámbito que la rodea, no del objeto que la llama. La lección 5.1 cubrió declaraciones, parámetros y `return`. Esta lección cubre las otras dos formas de escribir una función.
:::

## Expresiones de función frente a funciones flecha

### Una expresión de función guarda una función en una variable

Una **expresión de función** es una función escrita como parte de otra expresión, sobre todo en el lado derecho de una asignación. La variable contiene entonces la función, y se llama como cualquier otro valor.

```js
const double = function (n) {
  return n * 2;
};
console.log(double(4));
```

La salida es `8`. La variable `double` y el objeto función son dos cosas distintas: la variable es un nombre, y la función es el valor que contiene. Por eso una función puede pasarse a otra función, guardarse en un array o devolverse desde una función, como muestran las lecciones siguientes.

### Las declaraciones se elevan, las expresiones no

Una declaración de función está disponible en todo su ámbito, incluidas las líneas por encima de ella. La lección 5.1 mostró que puede llamar a una declaración antes de su propia línea. Una expresión de función no tiene esa ventaja. Su variable se crea cuando se ejecuta la línea, así que el código situado por encima de esa línea no puede usarla.

```js
const greet = function (name) {
  return "Hello, " + name;
};
console.log(greet("Ada"));
```

La salida es `Hello, Ada`. Ahora mueva la llamada por encima de la definición.

```js
console.log(greet("Ada"));
const greet = function (name) {
  return "Hello, " + name;
};
```

Este bloque no imprime nada. Lanza `ReferenceError: Cannot access 'greet' before initialization`. El nombre existe en el ámbito, pero no es utilizable hasta que se ejecuta su línea; ese tramo es la **zona muerta temporal** (temporal dead zone). Con `var` el fallo es distinto, pero igual de real: la variable existe como `undefined`, así que la llamada lanza `TypeError: greet is not a function`. La regla que hay que recordar: **use una expresión de función solo después de la línea que la crea**.

### Expresiones de función con nombre

Una expresión de función puede tener un nombre.

```js
const sumTo = function total(n) {
  if (n <= 1) {
    return 1;
  }
  return n + total(n-1);
};
console.log(sumTo(4));
```

La salida es `10`. El nombre `total` pertenece a la propia función y solo es visible **dentro de su cuerpo**. Es útil para una función que se llama a sí misma, lo que explica la lección 5.2c, y para las trazas de pila, donde la línea muestra el nombre en lugar de la palabra «anonymous». Fuera de la función el nombre no existe, así que `console.log(total)` lanza un `ReferenceError`. Una función flecha no puede tener nombre de esta forma. Obtiene su `name` de la variable a la que se asigna, así que no puede llamarse a sí misma mediante un nombre privado.

### Sintaxis flecha

Una función flecha pone la lista de parámetros a la izquierda de `=>` y el cuerpo a la derecha.

```js
const square = n => n * n;
const add = (a, b) => a + b;
const shout = () => "ready";
console.log(square(5));
console.log(add(2, 3));
console.log(shout());
```

La salida es `25`, `5` y `ready`. Tres detalles de la lista de parámetros:

- Con **un parámetro** puede omitir los paréntesis: `n => n * n`.
- Sin **ningún parámetro** debe mantenerlos: `() => "ready"`.
- Con **dos o más parámetros** son obligatorios: `(a, b) => a + b`.

Un cuerpo sin llaves es un **cuerpo conciso**. Su valor se devuelve automáticamente, sin la palabra `return`, y allí no se puede escribir `return`, porque `return n * n` no es una expresión. Un cuerpo entre llaves es un **cuerpo de bloque**. Ejecuta varias sentencias y necesita un `return` explícito.

```js
const label = (text) => {
  const upper = text.toUpperCase();
  return upper + "!";
};
console.log(label("hi"));
```

La salida es `HI!`. El cuerpo pasa el texto a mayúsculas y añade el signo de exclamación.

Un literal de objeto no puede ser un cuerpo conciso, porque la llave de apertura inicia un bloque. Enciérrelo entre paréntesis.

```js
const makeSeat = (row, number) => ({ row: row, number: number });
console.log(makeSeat(3, 12));
```

La salida es `{ row: 3, number: 12 }`. Sin los paréntesis externos, el motor interpreta las llaves como un bloque, y la función devuelve `undefined`.

### Una flecha no tiene this ni arguments propios

Un método escrito con la forma abreviada `function` obtiene su `this` del objeto que lo llama. Una función flecha no. Toma `this` del ámbito donde se escribió, y ese ámbito nunca cambia.

```js
const cart = {
  items: 2,
  describePlain: function () {
    return "plain: " + this.items;
  },
  describeArrow: () => "arrow: " + this.items
};
console.log(cart.describePlain());
console.log(cart.describeArrow());
```

La salida es `plain: 2` y `arrow: undefined`. La flecha se escribió en el nivel superior del script, así que su `this` es el nivel superior, y allí no hay ninguna propiedad `items`. Por eso una flecha es la herramienta equivocada para un método que necesita el objeto, y la adecuada para un callback dentro de un método, donde se quiere que el objeto siga al alcance.

Dentro de una función ordinaria, `arguments` contiene los argumentos de **esa** función. Una función flecha no tiene `arguments` propio, así que el nombre se resuelve a los argumentos de la función que la rodea.

```js
function outer(a) {
  const readFirst = () => arguments[0];
  const readOwn = function () {
    return arguments[0];
  };
  return readFirst() + " " + readOwn();
}
console.log(outer(7));
```

La salida es `7 undefined`. La flecha vio el `7` de `outer`, y la función ordinaria vio su propio `arguments` vacío. Una flecha tampoco puede usarse con `new`, porque no tiene `prototype` y no es un constructor.

### Qué forma usar

| Forma | Utilizable por encima de su línea | `this` propio | `arguments` propio | Funciona con `new` |
|---|---|---|---|---|
| Declaración de función | Sí | Sí | Sí | Sí |
| Expresión de función | No | Sí | Sí | Sí |
| Función flecha | No | No, toma el `this` exterior | No | No |

:::predict Prediga la salida: `const make = () => { id: 1 }; console.log(make());`
Imprime `undefined`. Sin paréntesis envolventes, `{ id: 1 }` se analiza como un cuerpo de bloque con una etiqueta `id:` y sin sentencia `return`. Escriba `() => ({ id: 1 })` para devolver un literal de objeto.
:::

## Recorrido práctico: convertir auxiliares y corregir `this` en métodos

Tomás reescribe los auxiliares de reserva. Mantiene una declaración para los auxiliares que otros archivos llaman, y usa flechas para los pequeños que se quedan junto a su uso.

```js
const priceWithFee = (price, feePercent = 5) => price + price * feePercent / 100;
const formatTicket = (first, last) => last.toUpperCase() + ", " + first;
const isWeekend = (day) => day === "Sat" || day === "Sun";
const summary = (items) => {
  let total = 0;
  for (let i = 0; i < items.length; i++) {
    total += items[i];
  }
  return { count: items.length, total: total };
};

console.log(priceWithFee(20));
console.log(formatTicket("Ada", "Lovelace"));
console.log(isWeekend("Sun"));
console.log(isWeekend("Mon"));
console.log(summary([20, 8, 15]));
```

La salida es `21`, `LOVELACE, Ada`, `true`, `false` y `{ count: 3, total: 43 }`. Las tres primeras son cuerpos concisos, así que no necesitan `return`. La última cuenta con un bucle y devuelve un objeto, así que usa un cuerpo de bloque y paréntesis alrededor del objeto.

Después corrige los dos errores del ticket. El auxiliar que se llamaba demasiado pronto se mueve **debajo** de su definición, y el archivo ahora se carga en el orden correcto.

```js
const seatLabel = (row, number) => "row " + row + ", seat " + number;
console.log(seatLabel(3, 12));
```

La salida es `row 3, seat 12`. La segunda corrección es el método que necesitaba el objeto. Tomás lo mantiene como un método normal, porque lee `this.items`, y escribe dentro de él el callback como flecha para que `this` siga significando el carrito.

```js
const cart = {
  items: 3,
  describeLater: function () {
    const say = () => "cart with " + this.items + " items";
    return say();
  }
};
console.log(cart.describeLater());
```

La salida es `cart with 3 items`. La flecha tomó `this` de `describeLater`, donde es el carrito. Si `say` se hubiera escrito como `function` normal, su `this` también habría sido el carrito, porque quien la llama es el método; la flecha simplemente elimina la duda. El revisor fusiona el cambio con una nota en la guía de estilo: flechas para callbacks cortos, funciones normales para métodos.

:::warning Errores comunes con expresiones y funciones flecha
- **Usar una expresión de función antes de su línea.** La variable está en su zona muerta temporal, así que la llamada lanza un `ReferenceError`. Declare primero, llame después.
- **Olvidar los paréntesis alrededor de un objeto devuelto.** `() => { row: 3 }` es un bloque, y el resultado es `undefined`. Escriba `() => ({ row: 3 })`.
- **Escribir `return` en un cuerpo conciso.** `n => return n * 2` es un `SyntaxError`. Un cuerpo conciso devuelve su valor por sí mismo.
- **Esperar que `this` sea el objeto.** Una flecha toma `this` del ámbito que la rodea. Use un método normal cuando el cuerpo necesite el objeto.
- **Usar una flecha como constructor.** `new` sobre una flecha lanza un `TypeError`, porque una flecha no es un constructor.
- **Leer `arguments` dentro de una flecha.** Obtiene los argumentos de la función que la rodea, que pueden estar vacíos o pertenecer a otra función.
:::

:::exam-lens Qué evalúa JSE-5.2 (expresiones y funciones flecha)
- Distinga una declaración de función de una expresión de función, e indique cuál se eleva.
- Prediga el `ReferenceError` cuando se usa una expresión de función por encima de su línea.
- Escriba una función flecha con un parámetro, sin parámetros y con varios.
- Prediga el valor de un cuerpo conciso y de un cuerpo de bloque, incluido el caso del literal de objeto.
- Explique por qué `this` dentro de una flecha no es el objeto que la llama.
- Indique qué significa `arguments` dentro de una función flecha.
:::

## Repaso rápido

- Una expresión de función guarda una función en una variable, así que la función es un valor como cualquier otro.
- Las declaraciones se elevan y pueden llamarse por encima de su línea. Las expresiones no, y usarlas demasiado pronto lanza un `ReferenceError`.
- Una expresión de función con nombre conserva su nombre solo dentro del cuerpo, lo que ayuda a la recursión y a las trazas de pila.
- La sintaxis flecha omite los paréntesis con un solo parámetro, y un cuerpo conciso devuelve su valor sin `return`.
- Un cuerpo de bloque necesita `return`, y un literal de objeto devuelto necesita paréntesis.
- Una función flecha no tiene `this` propio, ni `arguments` propio, ni `prototype`, y no puede usarse con `new`.
