---
id: jse-l-5.1
exam: jse
lang: es
title: "Definir y llamar funciones"
summary: "Cómo declarar funciones, llamarlas con argumentos, usar parámetros y valores de retorno, qué ocurre cuando faltan o sobran argumentos, y cómo termina una función en return."
---

## Escenario

Tomás observa que el código de reservas tiene las mismas líneas en seis lugares: calcular un precio con comisión, dar formato a un nombre, comprobar un correo. Cada cambio hay que hacerlo seis veces, y siempre se olvida uno. Su responsable le dice: "Póngalo en una función." Una **función** es un bloque de código con nombre que se escribe una vez y se usa tantas veces como haga falta. Es el bloque de construcción más importante del lenguaje, y una gran parte del examen trata sobre ella.

## Lo que necesita saber

### Declarar una función

Una **declaración de función** usa la palabra clave `function`, un nombre, una lista de parámetros entre paréntesis y un cuerpo entre llaves.

```js
function greet(name) {
  return "Hello, " + name;
}
```

Escribir la declaración solo **define** la función. No se ejecuta nada hasta que la **llama**. Los nombres de función siguen las mismas reglas que los nombres de variables, y por convención son verbos en camelCase: `calculateTotal`, `formatName`, `isValidEmail`.

### Llamar a una función

Se llama a una función escribiendo su nombre seguido de paréntesis, con los valores que se pasan.

```js
function greet(name) {
  return "Hello, " + name;
}
const message = greet("Ada");
console.log(message);
console.log(greet("Grace"));
```

La salida es `Hello, Ada` y `Hello, Grace`. La llamada es una **expresión**: su valor es lo que devuelve la función. Si escribe el nombre sin paréntesis, `greet`, obtiene la propia función, no una llamada.

### Parámetros y argumentos

Los nombres de la declaración son **parámetros**. Los valores que pasa en la llamada son **argumentos**. Cada argumento se asocia al parámetro que ocupa la misma posición.

```js
function total(price, quantity) {
  return price * quantity;
}
console.log(total(4, 3));
console.log(total(4));
console.log(total(4, 3, 99));
```

La salida es `12`, `NaN` y `12`. Con un solo argumento, `quantity` es `undefined`, y `4 * undefined` es `NaN`. Un tercer argumento que ningún parámetro recibe se ignora. JavaScript no comprueba el número de argumentos. Un **valor por defecto de parámetro** rellena un argumento que falta.

```js
function total(price, quantity = 1) {
  return price * quantity;
}
console.log(total(4));
console.log(total(4, 3));
console.log(total(4, undefined));
```

La salida es `4`, `12` y `4`. Se usa un valor por defecto cuando el argumento falta o es `undefined`.

### La sentencia return

La sentencia `return` termina la función y devuelve un valor a quien la llamó. El código que sigue a `return` en el mismo camino nunca se ejecuta.

```js
function check(n) {
  if (n < 0) {
    return "negative";
  }
  return "ok";
  console.log("never reached");
}
console.log(check(-1));
console.log(check(5));
```

La salida es `negative` y `ok`. Una función sin `return`, o con un `return` sin valor, devuelve `undefined`.

```js
function noReturn() {
  const x = 5;
}
function emptyReturn() {
  return;
}
console.log(noReturn());
console.log(emptyReturn());
```

Ambas llamadas imprimen `undefined`. Un error frecuente es una función que imprime con `console.log` pero no devuelve nada, así que quien la llama recibe `undefined`.

Una función solo puede devolver un valor, pero ese valor puede ser un array o un objeto que contenga varios.

```js
function minMax(list) {
  return { min: Math.min(...list), max: Math.max(...list) };
}
console.log(minMax([4, 9, 2]));
```

La salida es `{ min: 2, max: 9 }`.

Una trampa más: un `return` seguido de un salto de línea devuelve `undefined`, porque el motor añade un punto y coma después de `return`. Empiece la expresión devuelta en la misma línea.

### Las funciones se elevan (hoisting)

Una declaración de función está disponible en todo su ámbito, incluso **antes** de la línea donde se escribe. Puede llamarla por encima de su declaración.

```js
console.log(double(4));
function double(n) {
  return n * 2;
}
```

La salida es `8`. Esto no es cierto para las funciones guardadas en variables, como muestra la lección siguiente.

### Argumentos: valores y referencias

Los argumentos primitivos se pasan como **copias del valor**. Cambiar el parámetro no cambia la variable de quien llama. Los objetos y los arrays se pasan como **referencias** al mismo objeto, así que cambiar una propiedad dentro de la función también cambia el objeto de quien llama.

```js
function changeAll(n, list, obj) {
  n = 99;
  list.push("new");
  obj.done = true;
}
let num = 1;
const arr = ["old"];
const o = {};
changeAll(num, arr, o);
console.log(num, arr, o);
```

La salida es `1 [ 'old', 'new' ] { done: true }`. El número se mantuvo igual, mientras que el array y el objeto cambiaron.

|| Concepto | Dónde aparece | Ejemplo |
||---|---|---|
|| Parámetro | En la declaración | `price`, `quantity` en `function total(price, quantity)` |
|| Argumento | En la llamada | `4`, `3` en `total(4, 3)` |
|| Valor de retorno | Después de `return` | `price * quantity` |
|| Valor por defecto | Después de `=` en el parámetro | `quantity = 1` |

## Cómo funciona en la práctica

Tomás convierte los seis bloques repetidos en tres funciones pequeñas, y las llama desde todas partes.

```js
function calculateTotal(price, quantity = 1, feePercent = 5) {
  const subtotal = price * quantity;
  return subtotal + subtotal * feePercent / 100;
}

function formatName(first, last) {
  return last.toUpperCase() + ", " + first;
}

function isValidEmail(text) {
  return text.includes("@") && text.indexOf("@") > 0;
}

console.log(calculateTotal(20));
console.log(calculateTotal(20, 3));
console.log(calculateTotal(20, 3, 0));
console.log(formatName("Ada", "Lovelace"));
console.log(isValidEmail("ada@example.com"));
console.log(isValidEmail("@example.com"));
```

La salida es `21`, `63`, `60`, `LOVELACE, Ada`, `true` y `false`. Cada función hace un solo trabajo, tiene un nombre claro y devuelve un valor en lugar de imprimirlo. Quien llama decide qué hacer con el resultado: mostrarlo, guardarlo o probarlo. Una función que devuelve un valor es mucho más fácil de probar que una que escribe en la página.

Al probar el código antiguo, encuentra el error de argumento faltante en el cálculo de precios. Un cliente que pasaba solo el precio obtenía `NaN` en la página. El valor por defecto `quantity = 1` soluciona el problema.

También escribe una función corta que muestra la diferencia entre imprimir y devolver.

```js
function printDouble(n) {
  console.log(n * 2);
}
function returnDouble(n) {
  return n * 2;
}
const a = printDouble(4);
const b = returnDouble(4);
console.log(a);
console.log(b);
```

La salida es `8`, `undefined` y `8`. La primera llamada imprimió `8` como efecto secundario y devolvió `undefined`, así que `a` contiene `undefined`. La segunda llamada devolvió `8`, y `b` lo contiene. El revisor pide que la regla pase a la guía del equipo: una función debe calcular y devolver, o actuar sin devolver nada, y el nombre debe indicar cuál de las dos es.

## Errores comunes

- **Imprimir en lugar de devolver.** Quien llama recibe entonces `undefined`. Use `return`.
- **Olvidar los paréntesis en una llamada.** `greet` es la función, y `greet()` es la llamada.
- **Argumentos faltantes.** El parámetro es `undefined`, y la aritmética da `NaN`. Use valores por defecto o compruebe la entrada.
- **Poner código después de `return`.** Nunca se ejecuta.
- **Empezar el valor devuelto en una línea nueva.** `return` seguido de un salto de línea devuelve `undefined`.
- **Cambiar sin querer un argumento objeto.** El objeto de quien llama también cambia. Cópielo primero si no debe alterarlo.

## Enfoque del examen

- Escriba y llame a una función, y distinga parámetros de argumentos.
- Prediga el valor de retorno, incluido `undefined` cuando falta `return`.
- Sepa qué ocurre con demasiados o demasiado pocos argumentos, y use valores por defecto.
- Explique que una declaración de función se eleva (hoisting).
- Prediga si la variable de quien llama cambia cuando una función modifica su parámetro.

## Resumen

- Una función se declara con `function name(parameters) { ... }` y se ejecuta llamando a `name(arguments)`.
- `return` termina la función y devuelve un valor. Sin él, el resultado es `undefined`.
- Los argumentos que faltan son `undefined`, y los argumentos sobrantes se ignoran.
- Los valores por defecto rellenan los argumentos que faltan.
- Las declaraciones de función se elevan y pueden llamarse antes de su línea.
- Los primitivos se pasan por valor, y los objetos y arrays por referencia.
