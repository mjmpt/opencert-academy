---
id: jse-l-4.1d
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-4.1]
lang: es
title: "Recorrer propiedades y valores con for...in y for...of"
summary: "Cómo for...in recorre las claves de propiedad enumerables de un objeto y for...of recorre los valores de un iterable como un array o una cadena, con los casos en que cada uno encaja y los errores que evitan o provocan."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/for...in
    title: "for...in (MDN)"
    checked: 2026-12-06
    expect: ["for...in", "enumerable"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/for...of
    title: "for...of (MDN)"
    checked: 2026-12-06
    expect: ["for...of", "iterable"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Loops_and_iteration
    title: "Loops and iteration (MDN)"
    checked: 2026-12-06
    expect: ["for...in", "for...of"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incidencia: el total de precios devuelve `"0012"` en lugar de `60`
Tomás tiene un objeto de cliente y una lista de números de asiento. El equipo de soporte quiere una impresión de cada campo del cliente, y el mapa de asientos necesita las letras de un código de fila como `"B12"`. Su primer intento usa el bucle con contador de la lección anterior para ambos casos, y solo funciona con el array. Para el objeto no hay índice, y para la cadena el código resulta torpe. JavaScript tiene dos bucles especiales para esto: `for...in` para las **claves** de un objeto, y `for...of` para los **valores** de una colección. Usar el equivocado es un tema muy habitual en el examen, así que esta lección presta atención a la diferencia.
:::

## Claves frente a valores: `for...in` y `for...of`

### for...in: las claves de un objeto

El bucle `for...in` recorre las **claves de propiedad enumerables** de un objeto. En cada iteración, la variable contiene una clave, como **cadena**.

```js
const customer = { name: "Ada", age: 36, city: "London" };
for (const key in customer) {
  console.log(key + " = " + customer[key]);
}
```

La salida es `name = Ada`, `age = 36` y `city = London`. Como la variable contiene la clave, lea el valor con la notación de corchetes `customer[key]`. La notación de punto buscaría una propiedad llamada literalmente `key`. Declare la variable con `const` o `let`, para que sea local al bucle.

El orden sigue la regla habitual para las claves de un objeto: las claves que son números enteros van primero, en orden creciente, y después las claves de texto en el orden en que se añadieron.

### for...in y arrays

Un array es un objeto cuyas claves son los números de índice. Por tanto, un bucle `for...in` sobre un array da los índices, y llegan como **cadenas**.

```js
const seats = ["A1", "A2", "A3"];
for (const i in seats) {
  console.log(i, typeof i, seats[i]);
}
```

La salida es `0 string A1`, `1 string A2` y `2 string A3`. Como el índice es texto, `i + 1` concatenaría y daría `"01"`. Además, `for...in` visita **todas** las claves enumerables, incluidas las propiedades extra añadidas al array o las heredadas. Por estas razones es la herramienta equivocada para arrays. Use `for...of` o un bucle por índice.

### for...of: los valores de un iterable

El bucle `for...of` recorre los valores de un objeto **iterable**. Los arrays, las cadenas, `Map`, `Set` y los resultados de métodos como `Object.keys()` son iterables. En cada iteración, la variable contiene un valor.

```js
const seats = ["A1", "A2", "A3"];
for (const seat of seats) {
  console.log(seat);
}
for (const letter of "B12") {
  console.log(letter);
}
```

La salida es `A1`, `A2`, `A3`, y luego `B`, `1` y `2`. No hay índice que gestionar, así que no hay errores de un paso. `break` y `continue` funcionan igual que en otros bucles.

### Un objeto simple no es iterable

Un objeto simple no tiene un comportamiento de iteración propio, así que usar `for...of` sobre él lanza un `TypeError`.

```js
const customer = { name: "Ada", age: 36 };
try {
  for (const value of customer) {
    console.log(value);
  }
} catch (error) {
  console.log(error.name);
}
```

La salida es `TypeError`. Para recorrer un objeto con `for...of`, primero conviértalo en un array: `Object.keys(obj)` da las claves, `Object.values(obj)` da los valores, y `Object.entries(obj)` da pares `[key, value]`.

```js
const customer = { name: "Ada", age: 36 };
for (const key of Object.keys(customer)) {
  console.log(key);
}
for (const [key, value] of Object.entries(customer)) {
  console.log(key + ":" + value);
}
```

La salida es `name`, `age`, `name:Ada` y `age:36`. Los corchetes de `const [key, value]` desempaquetan cada par en dos variables.

### Obtener el índice con for...of

Cuando necesite a la vez el índice y el valor, use el método de array `entries()`, o mantenga un bucle `for` normal.

```js
const seats = ["A1", "A2"];
for (const [index, seat] of seats.entries()) {
  console.log(index + 1 + ". " + seat);
}
```

La salida es `1. A1` y `2. A2`.

### Elegir el bucle adecuado

| Tarea | Mejor bucle | Qué contiene la variable |
|---|---|---|
| Visitar cada clave de un objeto | `for...in` | Una clave (cadena) |
| Visitar cada valor de un array o cadena | `for...of` | Un valor |
| Visitar claves y valores de un objeto | `for...of` con `Object.entries()` | Un par `[key, value]` |
| Necesitar el índice y una condición de parada | `for` | Un contador que usted controla |
| Ejecutar un número desconocido de veces | `while` | No aplica |

Una ayuda para recordarlo: `in` se usa con **claves** (nombres o índices), y `of` se usa con **valores**.

:::predict Prediga la salida: `let s = 0; for (const x in [10, 20]) { s += x; } console.log(s);`
Imprime `001`. `for...in` entrega los índices del arreglo como cadenas (`"0"` y `"1"`), de modo que `0 + "0" + "1"` concatena `"001"` en vez de sumar números.
:::

## Laboratorio de código: reemplace `for...in` por `for...of` en un arreglo

Corrija la función que suma precios para que recorra los valores numéricos usando `for...of` en lugar de las claves de índice en texto con `for...in`.

```oca-lab
{
  "id": "jse-l-4-1d-for-of",
  "type": "code",
  "lang": "javascript",
  "file": "sum-prices.js",
  "title": "Sumar un arreglo correctamente con for...of",
  "prompt": "Reemplace el bucle for...in por for (const price of prices) y sume price a total.",
  "trademark": "Validador de patrones JavaScript en el navegador. JavaScript es una marca registrada de Oracle Corporation. OpenCert Academy no está afiliada a Oracle.",
  "starter": "const prices = [10, 20, 30];\nlet total = 0;\nfor (const item in prices) {\n  total += item;\n}\nconsole.log(total);",
  "hint": "Cambie `in` por `of`: for (const price of prices) { total += price; }",
  "diagnostics": [
    { "match": "for\\s*\\(\\s*const\\s+\\w+\\s+in\\s+prices\\s*\\)", "why": "for...in produce claves en cadena (\"0\", \"1\", \"2\") en arreglos y provoca concatenación \"0012\". Use for...of en su lugar." }
  ],
  "tests": [
    {
      "name": "Usar for...of para recorrer valores",
      "mustMatch": "for\\s*\\(\\s*const\\s+\\w+\\s+of\\s+prices\\s*\\)",
      "okMsg": "El bucle ahora lee directamente cada precio numérico.",
      "failMsg": "Cambie la cabecera del bucle de for...in a for...of."
    },
    {
      "name": "Eliminar for...in del bucle sobre el arreglo",
      "mustNotMatch": "in\\s+prices",
      "okMsg": "No queda ninguna iteración por clave en cadena sobre prices.",
      "failMsg": "Elimine for...in del bucle sobre prices."
    }
  ]
}
```

## Recorrido práctico: fichas de soporte, códigos de fila y totales

Tomás imprime la ficha de soporte de un cliente y construye las etiquetas del mapa de asientos con los dos bucles.

```js
const customer = { name: "Ada", plan: "basic", seats: 2 };
const lines = [];
for (const field in customer) {
  lines.push(`${field}: ${customer[field]}`);
}
console.log(lines.join(" | "));

const row = "B12";
const parts = [];
for (const ch of row) {
  parts.push(/[0-9]/.test(ch) ? "digit " + ch : "letter " + ch);
}
console.log(parts.join(", "));
```

La salida es `name: Ada | plan: basic | seats: 2` y `letter B, digit 1, digit 2`. El primer bucle lee las claves, y el segundo lee los caracteres de la cadena.

Después corrige un error en una función que suma una lista de precios. Usaba `for...in`, y el total salía como un texto largo.

```js
const prices = [10, 20, 30];
let wrong = 0;
for (const i in prices) {
  wrong += i;
}
console.log(wrong);

let right = 0;
for (const price of prices) {
  right += price;
}
console.log(right);
```

La salida es `0012` y `60`. En el primer bucle, `i` es el texto `"0"`, `"1"` y `"2"`, y sumar texto al número `0` los concatena. El segundo bucle recibe los valores, y la suma es `60`. También añade una regla a la lista de revisión de código: `for...in` es solo para objetos.

Por último, filtra un valor de marcador con `continue` dentro de un bucle `for...of`.

```js
const tickets = ["adult", "none", "child", "none", "senior"];
let valid = 0;
for (const type of tickets) {
  if (type === "none") {
    continue;
  }
  valid++;
}
console.log(valid);
```

La salida es `3`. La impresión de soporte y el mapa de asientos se publican el mismo día.

### Regla rápida de decisión para revisiones de código

Antes de fusionar cualquier bucle, verifique que el tipo de colección coincida con la sintaxis elegida. Use `for...of` para arreglos, cadenas, `Set`, `Map` y `Object.entries(obj)` o `Object.keys(obj)`. Reserve `for...in` estrictamente para inspeccionar claves enumerables de objetos planos y lea el valor con corchetes (`obj[key]`).

:::warning Errores comunes con `for...in` y `for...of`
- **Usar `for...in` en un array.** Da los índices como cadenas y puede incluir claves extra. Use `for...of`.
- **Usar `for...of` en un objeto simple.** Lanza un `TypeError`. Use antes `Object.entries()`.
- **Usar `customer.key` dentro de `for...in`.** Lee una propiedad llamada `key`. Escriba `customer[key]`.
- **Hacer aritmética con la variable de `for...in`.** Es una cadena, así que `i + 1` concatena el texto.
- **Olvidar `const` o `let` en la cabecera del bucle.** La variable puede volverse global. Declárela siempre.
- **Depender del orden de las claves.** Las claves que son números enteros van primero, aunque se hayan añadido al final.
:::

:::exam-lens Qué evalúa JSE-4.1 (`for...in` y `for...of`)
- Prediga la salida de `for...in` y `for...of` sobre objetos, arrays y cadenas.
- Sepa que `for...in` entrega claves como cadenas y `for...of` entrega valores.
- Reconozca el `TypeError` de `for...of` sobre un objeto simple.
- Use `Object.keys()`, `Object.values()` y `Object.entries()` para recorrer objetos.
- Elija el bucle adecuado para una tarea descrita.
:::

## Repaso rápido

- `for...in` recorre las claves enumerables de un objeto, como cadenas.
- `for...of` recorre los valores de un iterable como un array, una cadena, un `Map` o un `Set`.
- En los arrays, `for...in` da índices como cadenas, lo que rara vez es lo que se quiere.
- Un objeto simple no es iterable, así que `for...of` sobre él lanza un `TypeError`.
- `Object.keys()`, `Object.values()` y `Object.entries()` convierten un objeto en arrays para `for...of`.
- `break` y `continue` funcionan en ambos bucles.
