---
id: jse-l-5.1b
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-5.1]
lang: es
title: "Ámbito en las funciones, parámetros por defecto y parámetros rest"
summary: "Cómo funcionan el ámbito local y global dentro de las funciones, cómo las funciones anidadas leen variables externas, cómo un closure conserva su variable, y cómo los parámetros por defecto y rest hacen flexibles las firmas."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Functions
    title: "Functions (MDN)"
    checked: 2026-12-06
    expect: ["scope", "return"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Functions/Default_parameters
    title: "Default parameters (MDN)"
    checked: 2026-12-06
    expect: ["default"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Functions/rest_parameters
    title: "Rest parameters (MDN)"
    checked: 2026-12-06
    expect: ["rest"]
  - url: https://developer.mozilla.org/en-US/docs/Glossary/Scope
    title: "Scope (MDN glossary)"
    checked: 2026-12-06
    expect: ["scope"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisión de código: `discount` global compartido y lista de parámetros rígida
Una revisión de código del módulo de reservas encuentra tres problemas. Una variable `discount` se declara al principio del archivo y la cambian dos funciones distintas, así que nadie sabe su valor en un momento dado. Un auxiliar que suma precios toma exactamente tres parámetros, así que una reserva con cuatro artículos se calcula mal. Un contador de números de entrada debe recordar su último valor entre llamadas sin ser global. Estos problemas tratan sobre el ámbito y sobre la forma de las listas de parámetros, y Tomás necesita las herramientas para corregirlos: variables locales, parámetros rest y closures.
:::

## Ámbito de función, closures, parámetros por defecto y rest

### Variables locales y globales en las funciones

Una variable declarada dentro de una función con `let`, `const` o `var` es **local**: existe solo mientras se ejecuta la función, y solo el código dentro de la función puede verla. Los parámetros también son locales. Cada llamada crea variables locales nuevas, así que dos llamadas no las comparten.

```js
let counter = 100;
function show() {
  const counter = 5;
  console.log(counter);
}
show();
console.log(counter);
```

La salida es `5` y `100`. La `counter` de la función oculta a la global. Una función **puede leer** una variable de un ámbito externo, y también puede cambiarla si se declaró con `let` o `var`.

```js
let total = 0;
function add(n) {
  total += n;
}
add(5);
add(10);
console.log(total);
```

La salida es `15`. Es exactamente el patrón que hace difícil seguir `discount` en la revisión: cualquier función puede cambiarla, desde cualquier lugar. Un diseño más seguro pasa el valor como argumento y devuelve el nuevo valor.

### Ámbito léxico

JavaScript usa **ámbito léxico**: lo que puede ver una función lo decide el lugar donde está **escrita**, no el lugar desde el que se llama. Una función escrita dentro de otra puede usar las variables de la función externa.

```js
function outer() {
  const city = "Lisbon";
  function inner() {
    return "Hello from " + city;
  }
  return inner();
}
console.log(outer());
console.log(typeof city);
```

La salida es `Hello from Lisbon` y `undefined`. La función interna lee `city`, pero el código fuera de `outer` no puede. Cuando un nombre no se encuentra en el ámbito actual, el motor busca en el ámbito externo, y luego en el siguiente hacia fuera, hasta el ámbito global. Esta cadena es la **cadena de ámbitos** (scope chain).

### Globales accidentales

Si asigna un valor a un nombre que nunca se declaró, el modo no estricto crea una variable **global**. Es un error clásico, y en modo estricto la asignación lanza un `ReferenceError`.

```js
function setPrice() {
  price = 20;
}
setPrice();
console.log(price);
```

En un script clásico esto imprime `20`, porque `price` se volvió global. Declare siempre las variables con `const` o `let`.

### Closures

Un **closure** es una función junto con las variables que puede ver desde el lugar donde se escribió. Si la función interna se devuelve, sigue usando la variable externa incluso después de que la función externa haya terminado. Esto permite mantener un estado privado sin usar una global.

```js
function makeTicketCounter() {
  let last = 1000;
  return function next() {
    last++;
    return last;
  };
}
const counterA = makeTicketCounter();
const counterB = makeTicketCounter();
console.log(counterA());
console.log(counterA());
console.log(counterB());
```

La salida es `1001`, `1002` y `1001`. Cada llamada a `makeTicketCounter` crea su propia `last`, y cada función devuelta conserva la suya. Nadie fuera puede cambiar `last` directamente.

### Parámetros por defecto

Un valor por defecto después de `=` se usa cuando el argumento falta o es `undefined`. Un valor por defecto puede ser cualquier expresión, y puede usar parámetros anteriores.

```js
function priceWithFee(price, fee = price * 0.1) {
  return price + fee;
}
console.log(priceWithFee(100));
console.log(priceWithFee(100, 5));
console.log(priceWithFee(100, null));
```

La salida es `110`, `105` y `100`. El valor `null` **no** se reemplaza, porque solo `undefined` activa el valor por defecto. Con `null` como comisión, `100 + null` es `100`.

### Parámetros rest

Un **parámetro rest** tiene tres puntos delante de su nombre y debe ser el último parámetro. Recoge todos los argumentos restantes en un array real.

```js
function sum(...numbers) {
  let result = 0;
  for (const n of numbers) {
    result += n;
  }
  return result;
}
console.log(sum());
console.log(sum(1, 2));
console.log(sum(1, 2, 3, 4));

function label(prefix, ...parts) {
  return prefix + ":" + parts.join("/");
}
console.log(label("seat", "A", 12));
```

La salida es `0`, `3`, `10` y `seat:A/12`. Esto resuelve la reserva de cuatro artículos, ya que la función acepta cualquier número de precios. En sentido contrario, la sintaxis **spread** `...list` en una llamada expande un array en argumentos separados: `Math.max(...[4, 9, 2])` es `9`.

| Característica | Sintaxis | Propósito |
|---|---|---|
| Variable local | `const x` dentro de la función | Privada para una sola llamada |
| Parámetro por defecto | `function f(a, b = 1)` | Rellenar un argumento que falta o es `undefined` |
| Parámetro rest | `function f(...args)` | Recoger cualquier número de argumentos en un array |
| Spread en una llamada | `f(...list)` | Pasar los elementos de un array como argumentos separados |
| Closure | Función interna devuelta | Mantener estado privado entre llamadas |

:::predict Prediga la salida: `function addFee(price, fee = 10) { return price + fee; } console.log(addFee(100, undefined), addFee(100, null));`
Imprime `110 100`. Los parámetros por defecto se activan solo cuando falta el argumento o vale `undefined`. Pasar `null` omite el valor por defecto y convierte `null` a `0` en `100 + null`.
:::

## Laboratorio de código: refactorizar a parámetros por defecto y rest

Actualice el código para que use un parámetro rest (`...prices`) en lugar de tres parámetros fijos y añada un parámetro por defecto `discount = 0` en `applyDiscount(price, discount = 0)` sin leer ninguna variable global.

```oca-lab
{
  "id": "jse-l-5-1b-rest-default",
  "type": "code",
  "lang": "javascript",
  "file": "pricing-helpers.js",
  "title": "Usar parámetros rest y parámetros por defecto puros",
  "prompt": "Actualice sumPrices para aceptar (...prices) y actualice applyDiscount para aceptar (price, discount = 0) sin depender de globalDiscount.",
  "trademark": "Validador de patrones JavaScript en el navegador. JavaScript es una marca registrada de Oracle Corporation. OpenCert Academy no está afiliada a Oracle.",
  "starter": "let globalDiscount = 10;\nfunction applyDiscount(price) {\n  return price - price * globalDiscount / 100;\n}\nfunction sumPrices(a, b, c) {\n  return a + b + c;\n}",
  "hint": "Use function applyDiscount(price, discount = 0) y function sumPrices(...prices) { return prices.reduce((s, p) => s + p, 0); }.",
  "diagnostics": [
    { "match": "globalDiscount", "why": "Elimine las referencias a globalDiscount para que applyDiscount dependa solo de sus parámetros." }
  ],
  "tests": [
    {
      "name": "Añadir parámetro por defecto discount = 0",
      "mustMatch": "function\\s+applyDiscount\\s*\\(\\s*price\\s*,\\s*discount\\s*=\\s*0\\s*\\)",
      "okMsg": "applyDiscount es ahora pura y usa 0 como descuento por defecto.",
      "failMsg": "Escriba function applyDiscount(price, discount = 0)."
    },
    {
      "name": "Usar parámetro rest ...prices",
      "mustMatch": "function\\s+sumPrices\\s*\\(\\s*\\.\\.\\.prices\\s*\\)",
      "okMsg": "sumPrices ahora acepta cualquier cantidad de precios.",
      "failMsg": "Escriba function sumPrices(...prices)."
    },
    {
      "name": "Eliminar dependencia de globalDiscount",
      "mustNotMatch": "globalDiscount",
      "okMsg": "Ya no queda estado global oculto.",
      "failMsg": "Elimine globalDiscount por completo."
    }
  ]
}
```

## Recorrido práctico: reemplazar globales, parámetros fijos y estado compartido

Tomás corrige los tres hallazgos de la revisión. Primero elimina el `discount` compartido y lo pasa como parámetro, con un valor por defecto.

```js
function applyDiscount(price, discountPercent = 0) {
  return price - price * discountPercent / 100;
}
console.log(applyDiscount(200));
console.log(applyDiscount(200, 10));
console.log(applyDiscount(200, 25));
```

La salida es `200`, `180` y `150`. No se lee ni se escribe ninguna variable global, así que cada llamada puede entenderse solo a partir de sus argumentos, y probarse sin preparación.

Después, el total de precios. Reemplaza la lista fija de tres parámetros por un parámetro rest.

```js
function totalPrice(...prices) {
  return prices.reduce((sum, p) => sum + p, 0);
}
console.log(totalPrice(10, 20, 30));
console.log(totalPrice(10, 20, 30, 40));
const cart = [5, 5, 5, 5, 5];
console.log(totalPrice(...cart));
```

La salida es `60`, `100` y `25`. El auxiliar funciona con un carrito de cualquier longitud, y la llamada con spread pasa un array. (El método `reduce` se explica junto con los demás métodos de array; aquí suma los números empezando desde 0.)

Por último, los números de entrada con un closure, como se mostró en la sección anterior. Pone el contador en un pequeño módulo, de modo que la única forma de obtener un número es llamar a `next()`. La comprobación final es una prueba con dos contadores, para demostrar que no interfieren entre sí. La revisión se cierra, y el equipo acuerda una regla para las funciones: sin variables compartidas ocultas, y cada variable declarada en el ámbito más pequeño que la necesite.

:::warning Errores comunes de ámbito, valores por defecto y rest
- **Cambiar una variable global dentro de una función.** Hace que el código sea difícil de seguir. Pase valores y devuelva resultados.
- **Olvidar que los parámetros son locales.** Reasignar un parámetro primitivo no cambia la variable de quien llama.
- **Asignar a un nombre no declarado.** Crea una global en modo no estricto. Declárelo.
- **Esperar que `null` active un valor por defecto.** Solo lo hace `undefined`.
- **Colocar un parámetro rest en cualquier lugar que no sea el último.** Es un error de sintaxis.
- **Leer una variable interna desde fuera.** Está fuera de su ámbito. Devuélvala o reestructure el código.
:::

:::exam-lens Qué evalúa JSE-5.1 (ámbito, valores por defecto, rest y closures)
- Siga a qué variable se refiere un nombre cuando los nombres locales y globales son iguales.
- Explique que las funciones internas pueden leer variables externas, pero no al revés.
- Use parámetros por defecto, y sepa que solo `undefined` los activa.
- Escriba y llame a una función con un parámetro rest.
- Reconozca un closure que mantiene un contador privado.
:::

## Repaso rápido

- Las variables y parámetros declarados en una función son locales a cada llamada.
- Una función puede leer variables de sus ámbitos externos, siguiendo la cadena de ámbitos de dentro hacia fuera.
- Asignar a un nombre no declarado puede crear una global. Declare siempre.
- Un closure mantiene vivas las variables externas, lo que da un estado privado.
- Un parámetro por defecto se usa cuando el argumento falta o es `undefined`.
- Un parámetro rest, escrito `...name` y siempre al final, recoge los argumentos sobrantes en un array.
