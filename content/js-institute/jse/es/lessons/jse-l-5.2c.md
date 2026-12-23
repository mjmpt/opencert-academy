---
id: jse-l-5.2c
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-5.2]
lang: es
title: "Recursión simple"
summary: "Qué es la recursión, cómo trabajan juntos un caso base y un caso recursivo, cómo se escriben con recursión el factorial, una suma y una cuenta regresiva, y qué ocurre cuando falta el caso base."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Glossary/Recursion
    title: "Recursion (MDN glossary)"
    checked: 2026-12-06
    expect: ["recursion", "base case"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Errors/Too_much_recursion
    title: "Too much recursion (MDN)"
    checked: 2026-12-06
    expect: ["too much recursion", "InternalError"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Functions
    title: "Functions (MDN)"
    checked: 2026-12-06
    expect: ["recursion"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incidencia: contador de asientos falla con desbordamiento de pila en datos profundos
El sitio de reservas guarda los asientos de una función como filas de filas: un array cuyos elementos son a su vez arrays. El equipo debe contar cada asiento. Tomás escribe un bucle `for` anidado, y funciona mientras los datos tengan dos niveles. Luego llega una importación con tres niveles, y el código se convierte en tres bucles, y después en cuatro. El revisor sugiere **recursión**: una función que se llama a sí misma, una vez por nivel, con el mismo código en cada profundidad. Tomás lo prueba, olvida la parte que detiene las llamadas, y la página falla con un error de pila. El ticket dice: "el contador de asientos falla con datos profundos". Esta lección explica las dos partes de una función recursiva y qué ocurre cuando falta la segunda.
:::

## Caso base, caso recursivo y la pila de llamadas

### Una función que se llama a sí misma, con dos partes

**La recursión** es una forma de resolver un problema haciendo que una función se llame a sí misma sobre una parte más pequeña del mismo problema. Cada llamada resuelve una parte y deja el resto a la siguiente llamada. El patrón encaja con datos que se contienen a sí mismos, como filas de filas, una carpeta dentro de otra carpeta o un menú dentro de otro menú. También encaja con problemas definidos en función de sí mismos, como el factorial.

Una función recursiva es una función normal. Tiene parámetros, un cuerpo y un `return`, exactamente como describió la lección 5.1. La única idea nueva es la llamada dentro de su propio cuerpo.

Toda función recursiva tiene dos partes:

- El **caso base** es la entrada en la que la respuesta se conoce de inmediato. La función devuelve el valor sin llamarse a sí misma.
- El **caso recursivo** hace un poco de trabajo con la entrada y luego llama de nuevo a la función sobre una parte más pequeña de ella.

El caso base debe comprobarse primero, porque es lo que termina la cadena de llamadas. El caso recursivo debe hacer la entrada más pequeña, o las llamadas nunca terminan.

### Factorial

El factorial de un número lo multiplica por todos los números menores que él. Por definición, `0!` y `1!` valen `1`, y `n!` es `n` por `(n-1)!`. Esa definición ya es recursiva.

```js
function factorial(n) {
  if (n <= 1) {
    return 1;
  }
  return n * factorial(n-1);
}
console.log(factorial(5));
console.log(factorial(0));
```

La salida es `120` y `1`. El caso base es `n <= 1`, y el caso recursivo multiplica `n` por el factorial de `n-1`. Cada llamada hace `n` más pequeño, así que el caso base se alcanza tras cinco llamadas para `factorial(5)`.

### La suma de un array

La misma forma funciona sobre una lista. La suma de un array es el primer elemento más la suma del resto, y la suma de un array vacío es `0`.

```js
function sum(list) {
  if (list.length === 0) {
    return 0;
  }
  return list[0] + sum(list.slice(1));
}
console.log(sum([4, 8, 15, 2, 1]));
```

La salida es `30`. El caso base es el array vacío, y el caso recursivo toma `list[0]` y se llama a sí mismo con `list.slice(1)`, que es el array sin su primer elemento. La lección 5.2b usó `slice()` para copiar un array; aquí hace la entrada más pequeña en uno.

### Una cuenta regresiva

Una función recursiva no tiene que devolver un valor. Puede actuar en cada paso y detenerse en el caso base.

```js
function countdown(n) {
  if (n <= 0) {
    console.log("launch");
    return;
  }
  console.log(n);
  countdown(n-1);
}
countdown(3);
```

La salida es `3`, `2`, `1` y `launch`. El caso base imprime la última línea y devuelve el control, así que no se hace ninguna otra llamada. Es el mismo trabajo que hace un bucle `while` con un contador, como mostró la lección 4.1c.

### La pila de llamadas y un caso base que falta

Cada llamada coloca un marco en la **pila de llamadas**, que contiene el trabajo de esa llamada: sus parámetros, sus variables locales y el punto al que debe volver. Una llamada recursiva añade otro marco encima. Los marcos se retiran a medida que las llamadas regresan, del más profundo hacia atrás.

```js
function trace(n) {
  console.log("enter " + n);
  if (n > 0) {
    trace(n-1);
  }
  console.log("leave " + n);
}
trace(2);
```

La salida es `enter 2`, `enter 1`, `enter 0`, `leave 0`, `leave 1` y `leave 2`. Las líneas "enter" se ejecutan al bajar y las líneas "leave" al subir. Cada marco espera a la llamada que tiene dentro, por eso la pila crece con la profundidad de la recursión.

Si el caso recursivo nunca alcanza el caso base, los marcos se acumulan hasta llenar la pila.

```js
function always(n) {
  return always(n-1);
}
always(5);
```

Este bloque no imprime nada. Lanza `RangeError: Maximum call stack size exceeded`, que es el mensaje de Chrome, Node y los demás motores que usan V8. Firefox informa el mismo problema como `InternalError` con el mensaje "too much recursion". El número exacto de llamadas que caben depende del motor y de cuánto trabajo hace cada llamada, así que una recursión segura en una máquina puede ser demasiado profunda en otra. La solución es siempre la misma: compruebe que la entrada se hace más pequeña y que se alcanza el caso base.

### ¿Recursión o bucle?

| Criterio | Recursión | Bucle |
|---|---|---|
| Datos que se contienen a sí mismos, como filas de filas | un encaje natural | necesita un bucle por nivel |
| Contar sobre un rango conocido | funciona, pero cada paso cuesta un marco de pila | más simple y más barato |
| Riesgo de desbordamiento de pila | sí, cuando falta el caso base o la profundidad es grande | no |
| Memoria usada por paso | un marco de pila por llamada | un único conjunto de variables |
| Legibilidad para una tarea simple | menor, el lector sigue las llamadas | mayor |

```oca-walkthrough
{
  "id": "jse-l-5-2c-recursion-stack",
  "mode": "flow",
  "platform": "Pila de llamadas JavaScript",
  "title": "Cómo la recursión apila y desapila marcos de llamada",
  "caption": "Siga factorial(3) mientras cada llamada apila un marco, alcanza el caso base y devuelve resultados hacia quien llamó.",
  "trademark": "Diagrama ilustrativo de la pila de llamadas. JavaScript es una marca registrada de Oracle Corporation. ECMAScript es un estándar de Ecma International.",
  "nodes": [
    { "id": "f3", "role": "Marco 1", "label": "factorial(3)" },
    { "id": "f2", "role": "Marco 2", "label": "factorial(2)" },
    { "id": "f1", "role": "Caso base", "label": "factorial(1) -> 1" },
    { "id": "ret", "role": "Resultado", "label": "Devolver 6" }
  ],
  "edges": [
    { "from": "f3", "to": "f2", "label": "3 * f(2)" },
    { "from": "f2", "to": "f1", "label": "2 * f(1)" },
    { "from": "f1", "to": "ret", "label": "desapilar" }
  ],
  "steps": [
    {
      "label": "1. Apilar marcos al descender",
      "note": "factorial(3) espera a factorial(2), que espera a factorial(1). Cada llamada en espera ocupa su propio marco en la pila.",
      "activeNodes": ["f3", "f2"],
      "activeEdge": "f3->f2",
      "states": { "f3": "en espera", "f2": "en espera" },
      "badge": "Sin caso base los marcos desbordan la pila"
    },
    {
      "label": "2. Alcanzar el caso base en n <= 1",
      "note": "factorial(1) devuelve 1 de inmediato sin realizar otra llamada recursiva, deteniendo el crecimiento de la pila.",
      "activeNodes": ["f1"],
      "activeEdge": "f2->f1",
      "states": { "f1": "devuelve 1" },
      "badge": "Compruebe siempre el caso base primero"
    },
    {
      "label": "3. Desapilar valores de retorno hacia atrás",
      "note": "factorial(2) calcula 2 * 1 = 2 y luego factorial(3) calcula 3 * 2 = 6. Todos los marcos se retiran limpiamente.",
      "activeNodes": ["f1", "ret"],
      "activeEdge": "f1->ret",
      "states": { "ret": "6" },
      "badge": "Último en entrar, primero en salir (LIFO)"
    }
  ]
}
```

:::predict Prediga la salida: `function up(n) { if (n === 0) return; up(n-1); console.log(n); } up(3);`
Imprime `1`, `2`, `3`. Como `console.log(n)` va *después* de la llamada recursiva, la impresión ocurre solo al desapilar los marcos desde el caso base hacia arriba.
:::

## Recorrido práctico: contador recursivo frente a versión con bucle

Tomás escribe el contador de asientos para el sitio de reservas. La función recibe las filas y devuelve el número de asientos.

```js
function countTickets(rows) {
  if (rows.length === 0) {
    return 0;
  }
  return rows[0].length + countTickets(rows.slice(1));
}
console.log(countTickets([[3, 4], [2], [5, 5]]));
console.log(countTickets([]));
```

La salida es `5` y `0`. El caso base es la lista vacía de filas, y el caso recursivo suma el número de asientos de la primera fila al recuento del resto. Los datos pueden ser tan profundos como traiga la importación, y el código no cambia.

Mantiene la versión con bucle junto a ella, porque el revisor le pide que muestre ambas.

```js
function countTicketsLoop(rows) {
  let total = 0;
  for (let i = 0; i < rows.length; i++) {
    total += rows[i].length;
  }
  return total;
}
console.log(countTicketsLoop([[3, 4], [2], [5, 5]]));
```

La salida es `5`, el mismo resultado con un solo bucle y sin marcos de pila. El equipo acuerda una regla para el módulo: recursión para datos que se anidan, como un menú o un árbol de carpetas, y un bucle para una lista plana. Tomás también añade el caso vacío a sus pruebas, porque ese es el caso base, y un caso base que nunca se prueba puede estar mal.

El último uso es la comprobación de publicación, que cuenta hacia atrás los días que faltan para que se estrene una función.

```js
function daysLeft(days) {
  if (days <= 0) {
    console.log("the show is open");
    return;
  }
  console.log("days left: " + days);
  daysLeft(days-1);
}
daysLeft(2);
```

La salida es `days left: 2`, `days left: 1` y `the show is open`. La función actúa en cada paso y se detiene en el caso base, como la cuenta regresiva anterior.

:::warning Errores comunes con recursión
- **Olvidar el caso base.** Las llamadas nunca terminan, la pila se llena y el motor lanza un error de desbordamiento de pila.
- **No hacer la entrada más pequeña.** `factorial(n)` dentro de `factorial(n)` se llama sin fin. Reduzca la entrada en cada llamada.
- **Comprobar el caso base al final.** Ponga la comprobación al principio, para que la función devuelva el valor antes de recurrir.
- **Recurrir con una profundidad enorme o sin límite.** Cada llamada cuesta un marco de pila. Prefiera un bucle para trabajo largo y plano.
- **Esperar el mismo mensaje en todas partes.** Los motores V8 dicen "Maximum call stack size exceeded" con un `RangeError`; Firefox dice "too much recursion" con un `InternalError`.
- **Usar recursión cuando un bucle es más claro.** Una lista plana no la necesita. Recurra a la recursión cuando los datos se anidan.
:::

:::exam-lens Qué evalúa JSE-5.2 (recursión)
- Nombre las dos partes de una función recursiva e indique cuál termina las llamadas.
- Siga la ejecución de `factorial`, una suma o una cuenta regresiva y prediga la salida.
- Explique que cada llamada añade un marco a la pila de llamadas.
- Diga qué ocurre cuando falta el caso base, y nombre el error del motor que usa.
- Elija entre recursión y bucle para una tarea dada.
:::

## Repaso rápido

- La recursión es una función que se llama a sí misma sobre una parte más pequeña del mismo problema.
- Toda función recursiva necesita un caso base, que devuelve sin llamarse, y un caso recursivo, que hace la entrada más pequeña.
- El factorial, la suma de un array y una cuenta regresiva siguen la misma forma de dos partes.
- Cada llamada añade un marco a la pila de llamadas, y los marcos se retiran a medida que las llamadas regresan.
- Sin caso base la pila desborda: un `RangeError` en los motores V8, un `InternalError` en Firefox.
- Use recursión para datos que se contienen a sí mismos, y un bucle para trabajo plano y largo.
