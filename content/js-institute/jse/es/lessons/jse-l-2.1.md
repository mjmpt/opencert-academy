---
id: jse-l-2.1
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-2.1]
lang: es
title: "Declarar variables y constantes con let, const y var"
summary: "Cómo declarar variables con let, constantes con const y por qué var es la forma antigua, con reglas de nombres, valores iniciales, reasignación y los errores que acompañan a cada una."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/let
    title: "let (MDN)"
    checked: 2026-12-23
    expect: ["block-scoped", "temporal dead zone"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/const
    title: "const (MDN)"
    checked: 2026-12-23
    expect: ["reassign"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Grammar_and_types
    title: "Grammar and types (MDN)"
    checked: 2026-12-23
    expect: ["hoisting", "undefined"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisión de código: declaraciones heredadas con `var` bloquean el lanzamiento
Un compañero deja un comentario en la solicitud de cambios de Tomas: "¿Por qué `total` está declarado con `var` y redeclarado dos líneas después? Use `const` para entradas fijas, `let` para valores que cambian y renombre `x1` y `x2` a identificadores claros". Tomas ha copiado `var` de tutoriales antiguos y necesita un modelo mental preciso sobre las diferencias entre `let`, `const` y `var`.
:::

## Variables y tipado dinámico

Una **variable** es un enlace con nombre que guarda un valor. JavaScript tiene **tipado dinámico**: las variables no llevan un tipo fijo declarado. Los valores tienen tipo, de modo que una misma variable declarada con `let` o `var` puede contener un número en una línea y una cadena en la siguiente.

```js
let count = 3;
console.log(count);
count = "three";
console.log(count);
```

Esto imprime `3` y luego `three`. Aunque JavaScript permite cambiar el tipo del valor en tiempo de ejecución, mezclar tipos en la misma variable dificulta rastrear errores. Mantenga un solo tipo lógico por variable siempre que sea posible.

## Comparación entre `let`, `const` y `var`

JavaScript moderno ofrece `const` y `let` (introducidos en ES2015 / ES6), junto con la palabra clave heredada `var`.

### Enlaces reasignables con `let`

`let` declara una variable con **ámbito de bloque** que puede reasignarse después. Si omite el valor inicial, JavaScript la inicializa en `undefined`. Redeclarar el mismo nombre con `let` en el mismo ámbito lanza un `SyntaxError` antes de iniciar la ejecución.

```js
let score = 10;
score = score + 5;
console.log(score);

let pending;
console.log(pending);
```

Esto imprime `15` y después `undefined`.

### Enlaces inmutables con `const`

`const` declara una constante con **ámbito de bloque** que debe inicializarse al declararse y no puede reasignarse después. Omitir el inicializador (por ejemplo, `const rate;`) es un `SyntaxError`. Intentar reasignar una constante en tiempo de ejecución lanza un `TypeError`.

```js
const TAX_RATE = 0.2;
console.log(TAX_RATE);
try {
  TAX_RATE = 0.25;
} catch (error) {
  console.log(error.name);
}
```

Esto imprime `0.2` y después `TypeError`.

Una trampa frecuente en el examen: `const` bloquea el **enlace**, no el contenido interno de un objeto o arreglo. Usted puede mutar propiedades o añadir elementos a un arreglo declarado con `const`; simplemente no puede reasignar el nombre de la variable a otra referencia.

```js
const cart = ["pen"];
cart.push("book");
console.log(cart);
```

Salida: `[ 'pen', 'book' ]`. La variable `cart` sigue apuntando a la misma instancia del arreglo.

### Declaraciones heredadas con `var`

Antes de ES2015, `var` era la única palabra clave disponible. A diferencia de `let` y `const`, `var` tiene **ámbito de función** (ignora bloques `if` y `for`) y permite en silencio redeclarar el mismo nombre en el mismo ámbito. En código nuevo, use `const` por defecto, cambie a `let` solo cuando necesite reasignar y evite `var` salvo al mantener código heredado.

| Palabra clave | Reasignación permitida | Redeclaración en el mismo ámbito | Ámbito | Requiere valor inicial |
|---|---|---|---|---|
| `let` | Sí | No (`SyntaxError`) | Bloque | No (`undefined` por defecto) |
| `const` | No (`TypeError`) | No (`SyntaxError`) | Bloque | Sí (`SyntaxError`) |
| `var` | Sí | Sí (sobrescribe en silencio) | Función | No (`undefined` por defecto) |

:::predict Prediga el tipo de error: ¿qué ocurre al escribir `const limit;` sin asignar un valor? ¿Y qué ocurre al asignar `limit = 10` después de `const limit = 5;`?
`const limit;` falla en tiempo de análisis con un `SyntaxError` porque una declaración `const` exige inicializador. Reasignar `limit = 10` después de `const limit = 5;` falla en tiempo de ejecución con un `TypeError`.
:::

## Reglas y convenciones para nombres de identificadores

Todo nombre de variable (**identificador**) debe cumplir las reglas sintácticas de ECMAScript:

- Caracteres permitidos: letras, dígitos, guion bajo (`_`) y signo de dólar (`$`).
- No puede comenzar con un dígito: `1stPlace` es un `SyntaxError`, mientras que `place1` es válido.
- Distingue **mayúsculas y minúsculas**: `total`, `Total` y `TOTAL` son tres enlaces distintos.
- No se pueden usar palabras reservadas como `let`, `const`, `if`, `for` o `function`.
- Los espacios y guiones medios son inválidos: JavaScript interpreta `user-name` como `user` menos `name`.

Por convención, las variables comunes se escriben en **camelCase** (`unitPrice`, `ticketCount`, `isLoggedIn`) y las constantes fijas de configuración en **UPPER_SNAKE_CASE** (`MAX_ITEMS`, `DEFAULT_TIMEOUT_MS`). Los nombres descriptivos evitan malentendidos durante las revisiones de código.

## Recorrido práctico: refactorizar el fragmento de pago

El código original que generó el comentario de revisión usaba `var` y nombres poco claros:

```js
var total = 0;
var x1 = 12.5;
var x2 = 4;
var total = x1 * x2;
console.log(total);
```

Aunque imprime `50`, `var` ocultó en silencio la redeclaración accidental de `total`, y `x1` y `x2` obligan a adivinar cuál es el precio y cuál la cantidad. Tomas lo refactoriza:

```js
const unitPrice = 12.5;
const quantity = 4;
let total = 0;
total = unitPrice * quantity;
console.log(total);
```

La salida sigue siendo `50`, y ahora el motor impone la intención. Cualquier reasignación accidental de `unitPrice` o `quantity` lanza un `TypeError` de inmediato.

Tomas también verifica los tres errores de declaración en Node.js para citar los tipos exactos en la solicitud de cambios:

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

Las tres líneas imprimen `SyntaxError`, `SyntaxError` y `TypeError`. Los errores de análisis (redeclarar `let` o falta de inicializador en `const`) producen `SyntaxError`; la reasignación de `const` en ejecución produce `TypeError`.

También tenga en cuenta que declarar varias variables en una línea (`let firstName, lastName;`) es sintaxis válida, aunque una declaración por línea se lee mejor y genera diferencias más limpias en git. Declare siempre las variables de forma explícita antes de asignarlas; asignar a un nombre no declarado lanza un `ReferenceError` en modo estricto y crea por accidente una variable global en modo no estricto.

### Por qué `let` y `const` detectan errores antes en revisiones de código

Al revisar módulos heredados de pago en el repositorio, Tomas observa con qué frecuencia `var` encubre errores de copia y pega. Un desarrollador declara `var fee = 2.5;` al inicio de una función de cincuenta líneas, baja por el archivo, olvida que la variable ya existe y declara `var fee = 0;` para una exención promocional opcional. JavaScript ejecuta el archivo sin advertencias y sobrescribe en silencio la tarifa original. Con `let` o `const`, el analizador rechaza el nombre duplicado de inmediato con un `SyntaxError` antes de que ningún usuario vea una factura errónea.

De forma similar, distinguir `const` de `let` comunica la intención a cada lector futuro. Cuando una solicitud de cambios usa `const` para `unitPrice`, `quantity` y `taxRate`, los revisores saben al instante que esos enlaces son entradas fijas durante toda la función. Solo deben seguir las rutas de reasignación en las pocas variables marcadas explícitamente con `let`, como `subtotal` o `runningTotal`.

### Ámbito e inicialización en una revisión de mantenimiento

Las palabras clave también se diferencian antes de asignar un valor. Una declaración `var` pertenece a la función que la contiene y se inicializa en `undefined` antes de que la ejecución llegue a la declaración. La asignación posterior ocurre en la línea donde se escribe. Un enlace `let` o `const` pertenece a su bloque. Desde el comienzo del bloque hasta que se inicializa la declaración, el enlace está en la zona temporal muerta (temporal dead zone). Si se lee durante ese periodo, se produce un `ReferenceError`, incluso si existe el mismo nombre en un ámbito externo.

Este ejemplo de revisión muestra por qué hay que comprobar por separado el ámbito y la inicialización. Imprime el valor de un `var` elevado, muestra que un `var` dentro de un bloque `if` sigue modificando el enlace de la función y contrasta ese resultado con dos constantes de ámbito de bloque.

```js
function reviewLegacyFee() {
  console.log("var before assignment:", legacyFee);
  var legacyFee = 12;
  if (true) {
    var legacyFee = 8;
  }
  console.log("var after block:", legacyFee);
}
reviewLegacyFee();

{
  const fee = 12;
  {
    const fee = 8;
    console.log("inner const:", fee);
  }
  console.log("outer const:", fee);
}

function checkInitialization() {
  try {
    console.log(plan);
  } catch (error) {
    console.log("before initialization:", error.name);
  }
  const plan = "approved";
  console.log("after initialization:", plan);
}
checkInitialization();
```

Las dos primeras líneas son `var before assignment: undefined` y `var after block: 8`. Las constantes interna y externa imprimen `8` y `12`. La última función informa `ReferenceError` antes de imprimir `approved`. El nombre `plan` ya está reservado por el enlace léxico interno, por lo que la búsqueda no puede usar otro enlace mientras la zona temporal muerta siga activa.

Cuando una revisión pregunta si se puede mover una declaración, compruebe todo el bloque que la contiene y cada lectura anterior. Sustituir `var` por `let` puede evitar que un nombre se filtre fuera de un `if` o un bucle, pero también puede revelar una declaración duplicada o una lectura anterior a la inicialización. Por eso, una refactorización segura revisa primero el ámbito previsto más pequeño y después ejecuta las pruebas afectadas. No resuelva una duplicación cambiando solo el nombre si ambas líneas debían actualizar el mismo valor compartido. Decida si el código necesita un único enlace mutable o dos valores independientes de ámbito local, y deje clara la decisión con `let` o `const`.

:::warning Errores frecuentes en declaraciones
- **Asumir que `const` congela objetos y arreglos.** `const` impide reasignar el identificador, no mutar elementos o propiedades.
- **Usar `var` por costumbre.** La redeclaración y el ámbito de función ocultan fallos sutiles en funciones extensas.
- **Omitir el inicializador de `const`.** Escribir `const total;` siempre lanza un `SyntaxError`.
- **Inconsistencia en mayúsculas.** `userName` y `username` son variables completamente distintas.
:::

:::exam-lens Qué evalúa JSE-2.1 (declaraciones)
Prepárese para distinguir `SyntaxError` (redeclarar `let`/`const` en el mismo ámbito, `const` sin inicializador, identificador inválido) de `TypeError` (reasignar `const`), confirmar que `let` sin inicializador vale `undefined`, y explicar por qué `cart.push("item")` funciona aunque `cart` se declare con `const`.
:::

## Repaso rápido

- Use `const` por defecto para enlaces que no deban reasignarse; use `let` cuando necesite reasignación; evite `var` en código nuevo.
- `const` protege la referencia del enlace, no la inmutabilidad interna de objetos o arreglos.
- Las variables `let` y `var` sin inicializar valen `undefined`; un `const` sin inicializar causa un `SyntaxError`.
- Los identificadores distinguen mayúsculas y minúsculas, admiten letras, dígitos, `_` y `$`, no pueden empezar por dígito ni ser palabras reservadas.
