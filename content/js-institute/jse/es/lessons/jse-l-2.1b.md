---
id: jse-l-2.1b
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-2.1]
lang: es
title: "Ámbito, sombreado y elevación"
summary: "Dónde puede verse una variable (ámbito global, de función y de bloque), cómo un nombre interno oculta a uno externo, y cómo la elevación (hoisting) y la zona muerta temporal tratan a var, let y const."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/let
    title: "let (MDN)"
    checked: 2026-12-06
    expect: ["temporal dead zone", "block-scoped"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/var
    title: "var (MDN)"
    checked: 2026-12-06
    expect: ["function-scoped", "hoist"]
  - url: https://developer.mozilla.org/en-US/docs/Glossary/Hoisting
    title: "Hoisting (MDN glossary)"
    checked: 2026-12-06
    expect: ["hoist"]
  - url: https://developer.mozilla.org/en-US/docs/Glossary/Scope
    title: "Scope (MDN glossary)"
    checked: 2026-12-06
    expect: ["scope"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incidencia: contador de bucle que se filtra y descuento `undefined` prematuro
Dos reportes de error llegan al tablero del sitio de reservas. Primero: "La etiqueta final de descuento muestra `20` en vez de `5` cuando termina el bucle". Tomas encuentra un bucle `for` que declara `var discount` dentro del cuerpo, sobrescribiendo una variable externa con el mismo nombre. Segundo: "Un asistente imprime `undefined` aunque `price` se asigna tres líneas más abajo". Ambos fallos proceden de cómo JavaScript resuelve el ámbito, el sombreado y el hoisting.
:::

## Los tres niveles de ámbito

El **ámbito (scope)** de una variable define la región del código donde su identificador es visible y utilizable. Los ámbitos reducidos evitan que partes no relacionadas del programa colisionen por accidente con los mismos nombres. JavaScript utiliza tres ámbitos principales:

- **Ámbito global:** Declarado fuera de cualquier función o bloque; visible en todo el script.
- **Ámbito de función:** Declarado dentro del cuerpo de una función; visible solo dentro de ella.
- **Ámbito de bloque:** Declarado dentro de `{ ... }` (como una rama `if` o un bucle `for`) con `let` o `const`; visible solo dentro de ese bloque.

```js
const site = "booking";
function showUser() {
  const user = "Ada";
  if (true) {
    const note = "inside block";
    console.log(site, user, note);
  }
  console.log(typeof note);
}
showUser();
console.log(typeof user);
```

Salida: `booking Ada inside block`, luego `undefined`, luego `undefined`. `note` termina al cerrar la llave del bloque `if` y `user` termina al cerrar `showUser`. Llamar a `typeof` sobre un identificador fuera de ámbito devuelve `"undefined"` sin lanzar error.

### Por qué `var` escapa de los bloques

Como `var` tiene **ámbito de función**, ignora límites de bloque como sentencias `if` y bucles `for`:

```js
for (var i = 0; i < 3; i++) {
  // loop body
}
console.log(i);
```

Esto imprime `3` una vez terminado el bucle. Reemplazar `var` por `let` mantiene `j` confinado al bucle:

```js
for (let j = 0; j < 3; j++) {
  // loop body
}
console.log(typeof j);
```

Esto imprime `undefined`. Declare siempre los contadores de bucle con `let` para que no contaminen la función circundante.

## Sombreado de variables (shadowing)

El **sombreado** ocurre cuando un ámbito interno declara una variable con exactamente el mismo nombre que un ámbito externo. Dentro del ámbito interno, las referencias se resuelven hacia el enlace interno mientras el externo queda intacto.

```js
let level = "outer";
function demo() {
  let level = "inner";
  console.log(level);
}
demo();
console.log(level);
```

Salida: `inner` y después `outer`. El sombreado es legal, pero confunde durante la depuración. Prefiera nombres distintos y descriptivos en ámbitos anidados. Tenga en cuenta que no puede mezclar `let` y `var` para el mismo identificador en el *mismo* ámbito (`let x = 1; var x = 2;` lanza un `SyntaxError`). Un bloque anidado sí puede sombrear un enlace externo porque crea un ámbito nuevo.

## Elevación (hoisting) y zona muerta temporal

Antes de ejecutar un ámbito línea por línea, el motor JavaScript registra las declaraciones durante una fase de creación. Ese comportamiento se conoce como **hoisting**.

- Las **declaraciones `var`** se elevan al inicio de su función envolvente (o ámbito global) y se inicializan en `undefined`. La asignación permanece en su línea original.
- Las **declaraciones de función** (`function greet() {}`) se elevan con todo su cuerpo, por lo que pueden llamarse antes de la línea donde aparecen.
- Las **expresiones de función** asignadas a una variable (`const run = function() {}`) siguen la regla de hoisting de la variable, no la de declaración de función.
- Las **declaraciones `let` y `const`** se registran en el ámbito de bloque, pero permanecen **sin inicializar** hasta que la ejecución alcanza su línea de declaración. La región desde el inicio del bloque hasta esa línea es la **zona muerta temporal (TDZ)**. Leer un enlace en TDZ lanza un `ReferenceError`.

```oca-walkthrough
{
  "id": "jse-l-2-1b-scope-tdz",
  "mode": "flow",
  "platform": "Contexto de ejecución JavaScript",
  "title": "Fase de creación frente a fase de ejecución para var, let y const",
  "caption": "Por qué leer var antes de tiempo devuelve undefined mientras que leer let o const antes lanza ReferenceError en la zona muerta temporal.",
  "trademark": "Diagrama de ejecución ilustrativo. JavaScript es una marca registrada de Oracle Corporation. ECMAScript es un estándar de Ecma International.",
  "nodes": [
    { "id": "create", "role": "Fase 1", "label": "Creación (hoisting)" },
    { "id": "tdz", "role": "Estado", "label": "TDZ (let / const)" },
    { "id": "varInit", "role": "Estado", "label": "var = undefined" },
    { "id": "exec", "role": "Fase 2", "label": "Ejecución línea a línea" }
  ],
  "edges": [
    { "from": "create", "to": "tdz", "label": "registrar let/const" },
    { "from": "create", "to": "varInit", "label": "registrar var" },
    { "from": "tdz", "to": "exec", "label": "inicializada en línea" },
    { "from": "varInit", "to": "exec", "label": "asignada en línea" }
  ],
  "steps": [
    {
      "label": "1. El motor escanea el ámbito antes de ejecutar la línea 1",
      "note": "Las declaraciones se registran en el registro de entorno del ámbito. Todavía no se ejecuta código del usuario.",
      "activeNodes": ["create"],
      "states": { "create": "escaneando ámbito" },
      "badge": "Aplica a cada función y bloque"
    },
    {
      "label": "2. var se inicializa en undefined; let y const entran en TDZ",
      "note": "Leer var antes de su declaración devuelve undefined en silencio. Leer let o const antes de su línea falla con ReferenceError.",
      "activeNodes": ["tdz", "varInit"],
      "activeEdge": "create->tdz",
      "states": { "tdz": "sin inicializar", "varInit": "undefined" },
      "badge": "TDZ evita errores silenciosos con undefined"
    },
    {
      "label": "3. La ejecución llega a las líneas de declaración",
      "note": "Las asignaciones corren en orden fuente. Cuando la línea de let o const se ejecuta, sale de TDZ y guarda su valor el resto del bloque.",
      "activeNodes": ["exec"],
      "activeEdge": "tdz->exec",
      "states": { "exec": "enlaces activos" },
      "badge": "Declare al inicio del ámbito más pequeño"
    }
  ]
}
```

Compare `var` y `let` cuando se leen antes de sus líneas de declaración:

```js
console.log(price);
var price = 20;
console.log(price);

try {
  console.log(discount);
  let discount = 10;
} catch (error) {
  console.log(error.name);
}
```

Salida: `undefined`, `20` y `ReferenceError`. Fallar de inmediato con `ReferenceError` detecta errores de orden al instante en vez de propagar `undefined` hacia cálculos aritméticos donde se convierte en `NaN`.

| Comportamiento | `var` | `let` | `const` |
|---|---|---|---|
| Límite de ámbito | Función | Bloque | Bloque |
| Lectura antes de declarar | `undefined` | `ReferenceError` (TDZ) | `ReferenceError` (TDZ) |
| Redeclarar en el mismo ámbito | Permitido | `SyntaxError` | `SyntaxError` |
| Se filtra fuera de `if` / `for` | Sí | No | No |

:::predict Prediga la salida: si existe un `let x = 1` global y una función ejecuta `console.log(x); let x = 2;`, ¿imprime `1` o lanza un `ReferenceError`?
Lanza un `ReferenceError`. El `let x = 2` interno sombrea al `x` externo en todo el cuerpo de la función, de modo que `console.log(x)` accede al `x` interno mientras sigue en la zona muerta temporal.
:::

## Recorrido práctico: corregir ambas incidencias

Esta es la reproducción mínima del fallo del descuento:

```js
var discount = 5;
for (var i = 0; i < 3; i++) {
  var discount = i * 10;
}
console.log(discount);
```

Como `var` ignora el bloque `for`, `var discount` dentro del bucle sobrescribe la variable externa e imprime `20` en lugar de `5`. Cambiar a `let` y a un nombre interno distinto corrige el problema por completo:

```js
let discount = 5;
for (let i = 0; i < 3; i++) {
  const stepDiscount = i * 10;
  console.log(stepDiscount);
}
console.log(discount);
```

Ahora el bucle imprime `0`, `10`, `20` y la línea final imprime `5`.

Para la segunda incidencia, Tomas mueve la declaración de la variable por encima de su primera lectura y la cambia a `const`. Incluso si alguien reordena las líneas más adelante, la TDZ lanza un `ReferenceError` inmediato en las pruebas unitarias en vez de producir `undefined` en silencio.

### Variables globales, límites de módulo y nombres mantenibles

Las variables declaradas en ámbito global pueden ser leídas y modificadas por cualquier script cargado en la misma página. En una aplicación real con scripts de analítica, pago y chat, dos archivos no relacionados que declaren la misma variable global chocarán y se sobrescribirán entre sí. Mantener las declaraciones dentro de funciones o bloques limita el alcance de cada variable.

Tomas redacta una breve lista de control para el equipo:

- Declare cada enlace con `const` por defecto y `let` solo cuando haga falta reasignar.
- Coloque las declaraciones al inicio del bloque más pequeño que las necesite.
- No reutilice un nombre externo para un contador interno, valor temporal o parámetro de bucle.
- Trate cualquier `var` en una revisión como un riesgo que debe justificarse antes de aprobar.

:::warning Trampas de ámbito y hoisting
- **Leer un contador `var` después del bucle.** Sigue vivo y conserva el último valor incrementado. Use `let`.
- **Esperar variables externas dentro de una función que declara el mismo nombre con `let`.** El hoisting local coloca el enlace interno en TDZ desde el principio del bloque.
- **Asignar sin declarar.** En modo no estricto crea una variable global accidental. Use siempre `const` o `let`.
- **Llamar a una expresión de función antes de inicializarla.** `const run = () => {}` no puede invocarse antes de la línea donde se asigna.
:::

:::exam-lens Qué evalúa JSE-2.1 (ámbito y hoisting)
Espere preguntas de trazado sobre sombreado de variables (valores internos frente a externos), `var` escapando de bloques, `undefined` al leer un `var` elevado, `ReferenceError` en la TDZ para `let`/`const`, y `typeof` devolviendo `"undefined"` sobre un identificador no declarado.
:::

## Repaso rápido

- El ámbito controla dónde es visible un identificador: global, de función o de bloque.
- `let` y `const` tienen ámbito de bloque; `var` tiene ámbito de función y se filtra fuera de `if` y `for`.
- El sombreado oculta un enlace externo dentro de un ámbito interno sin modificar el valor externo.
- `var` se eleva con valor `undefined`; `let` y `const` permanecen en la zona muerta temporal hasta que se ejecuta su línea.
- Mantenga ámbitos reducidos y evite reutilizar nombres externos.
