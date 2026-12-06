---
id: jse-l-2.1b
exam: jse
lang: es
title: "Ámbito, sombreado y elevación"
summary: "Dónde puede verse una variable (ámbito global, de función y de bloque), cómo un nombre interno oculta a uno externo, y cómo la elevación (hoisting) y la zona muerta temporal tratan a var, let y const."
---

## Escenario

Llega un informe de error para el sitio de reservas: "La etiqueta de descuento muestra un número incorrecto cuando termina el bucle." Tomás encuentra un bucle `for` que declara su contador con `var`, y más adelante un código que lee el mismo nombre fuera del bucle. Un segundo ticket dice que una variable está `undefined` cuando "ya debería estar ahí", aunque el código la declara unas líneas más abajo. Los dos errores tienen la misma causa: el ámbito y la elevación. Para corregirlos, Tomás necesita saber exactamente dónde es visible cada declaración y cuándo se puede usar.

## Lo que necesita saber

### Qué significa el ámbito

El **ámbito** (scope) de una variable es la parte del programa en la que se puede usar su nombre. Fuera de esa parte, el nombre no existe. El ámbito evita que un fragmento de código cambie por accidente las variables de otro. JavaScript tiene tres tipos que debe conocer.

- **Ámbito global.** Una variable declarada fuera de cualquier función o bloque es visible en todo el script.
- **Ámbito de función.** Una variable declarada dentro de una función es visible solo dentro de esa función.
- **Ámbito de bloque.** Un **bloque** es el código comprendido entre `{` y `}`, por ejemplo, el cuerpo de un `if` o de un `for`. Las variables `let` y `const` declaradas en un bloque solo son visibles dentro de él.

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

La salida es `booking Ada inside block`, luego `undefined` y luego `undefined`. La constante `note` vive solo en el bloque `if`, y `user` vive solo en la función. El operador `typeof` devuelve `"undefined"` para un nombre que está fuera de su ámbito, en lugar de generar un error.

### var ignora los bloques

`var` tiene **ámbito de función**. Una `var` declarada dentro de un `if` o de un `for` es visible en toda la función, no solo en el bloque. Esta es la causa del primer error de Tomás.

```js
for (var i = 0; i < 3; i++) {
  // loop body
}
console.log(i);
```

Esto imprime `3`. El contador `i` sigue existiendo después del bucle y conserva el último valor. Con `let`, el mismo código falla, y ese es el comportamiento más seguro.

```js
for (let j = 0; j < 3; j++) {
  // loop body
}
console.log(typeof j);
```

Esto imprime `undefined`, porque `j` existe solo dentro del bucle. Use `let` para los contadores, de modo que no puedan filtrarse hacia fuera.

### Sombreado

El **sombreado** (shadowing) ocurre cuando un ámbito interno declara un nombre que ya existe en un ámbito externo. Dentro del ámbito interno, el nombre nuevo oculta al externo. La variable externa no cambia.

```js
let level = "outer";
function demo() {
  let level = "inner";
  console.log(level);
}
demo();
console.log(level);
```

La salida es `inner` y luego `outer`. El `level` de la función oculta al global mientras la función se ejecuta. El sombreado es válido y a veces útil, pero puede confundir a quien lee el código. Si ve un valor inesperado, compruebe si una declaración interna está ocultando el nombre que usted quería usar.

Hay una restricción: no puede usar `var` y `let` con el mismo nombre en el mismo ámbito. `let x = 1; var x = 2;` en un mismo ámbito es un error de sintaxis. Un `let` dentro de un bloque anidado puede sombrear una `var` o una `let` externa, porque es un ámbito distinto.

### Elevación (hoisting)

La **elevación** (hoisting) describe cómo se procesan las declaraciones antes de que se ejecute el código. El motor lee primero el ámbito y registra los nombres, y después ejecuta línea por línea. En el caso de `var`, el nombre se registra y recibe el valor `undefined` al principio de su función. La asignación permanece donde usted la escribió.

```js
console.log(price);
var price = 20;
console.log(price);
```

Esto imprime `undefined` y luego `20`. No genera un error, porque `price` ya existe cuando se ejecuta la primera línea, pero su valor todavía no se ha asignado. Así se explica el segundo ticket de Tomás.

Las declaraciones de función se elevan por completo: puede llamarlas antes de la línea en la que están escritas. Las expresiones de función asignadas a una variable no se elevan, porque solo se eleva el nombre de la variable.

### La zona muerta temporal

`let` y `const` también se procesan antes de la ejecución, pero no reciben un valor inicial. Desde el inicio del bloque hasta que se ejecuta la línea de declaración, el nombre está en la **zona muerta temporal (TDZ, temporal dead zone)**. Leerlo durante ese periodo genera un `ReferenceError`.

```js
try {
  console.log(discount);
  let discount = 10;
} catch (error) {
  console.log(error.name);
}
```

La salida es `ReferenceError`. Esto es mejor que el `undefined` silencioso de `var`, porque el error se notifica de inmediato. MDN indica que las declaraciones `let` solo pueden accederse después de alcanzar el lugar de la declaración.

|| Comportamiento | `var` | `let` | `const` |
||---|---|---|---|
|| Ámbito | Función | Bloque | Bloque |
|| Uso antes de la declaración | `undefined` | `ReferenceError` (TDZ) | `ReferenceError` (TDZ) |
|| Redeclarar en el mismo ámbito | Permitido | Error de sintaxis | Error de sintaxis |
|| Se filtra fuera de un bucle o `if` | Sí | No | No |

### Variables globales y buenas prácticas

Las variables del ámbito global pueden leerlas y cambiarlas cualquier código, incluidos los scripts de otros archivos de la página. Si hay demasiadas, los errores son difíciles de rastrear. Mantenga las variables lo más locales posible, declárelas al principio del ámbito en el que se usan y dé a cada variable interna un nombre propio y significativo, en lugar de reutilizar uno externo.

## Cómo funciona en la práctica

Tomás reproduce el primer error en un archivo pequeño. Un descuento se calcula dentro de un bucle, y después la página muestra el valor posterior al bucle.

```js
var discount = 5;
for (var i = 0; i < 3; i++) {
  var discount = i * 10;
}
console.log(discount);
```

La salida es `20`, no `5`. La segunda `var discount` es la misma variable que la primera, porque `var` ignora el bloque del bucle. El bucle sobrescribió el valor original. La reescribe con `let`, dando al bucle su propia variable.

```js
let discount = 5;
for (let i = 0; i < 3; i++) {
  const stepDiscount = i * 10;
  console.log(stepDiscount);
}
console.log(discount);
```

El bucle imprime `0`, `10`, `20`, y la última línea imprime `5`. El `discount` externo no cambia, porque el bucle trabaja con su propia `stepDiscount`.

Para el segundo ticket, encuentra una llamada a una variable auxiliar antes de su línea `var`. Mueve la declaración al principio de la función y la cambia a `const`. Si alguien vuelve a mover esa línea hacia abajo, el código ahora genera un `ReferenceError` de inmediato, y el fallo aparece en la primera prueba.

Escribe una regla de tres líneas para la wiki del equipo: declarar con `const` o `let` al principio del ámbito más pequeño que necesite el nombre, nunca reutilizar un nombre externo y tratar cualquier `var` en una revisión de código como una pregunta que hay que responder. Los tickets se cierran, y la etiqueta de descuento muestra el número correcto.

## Errores comunes

- **Leer un contador `var` de un bucle después del bucle.** Sigue existiendo y guarda el valor final. Use `let` en `for`.
- **Reutilizar un nombre externo dentro de una función.** El nombre interno oculta al externo, y el valor externo parece no cambiar o ser ignorado. Cambie el nombre de la variable interna.
- **Esperar que `var` genere un error antes de su línea.** Produce `undefined`. El valor incorrecto puede propagarse mucho antes de causar un error visible.
- **Llamar a una expresión de función antes de asignarla.** `const run = function() {}` no se eleva como una declaración de función. Llamar a `run()` antes genera un error.
- **Crear globales por accidente.** Asignar a un nombre que nunca se declaró puede crear una variable global en modo no estricto. Declare siempre con `let` o `const`.
- **Usar una `let` o una `const` antes de su línea.** La zona muerta temporal genera un `ReferenceError`. Declare primero y use después.

## Enfoque del examen

- Nombre los tres ámbitos e indique qué palabras clave tienen ámbito de bloque y cuáles ámbito de función.
- Prediga la salida de un código en el que una declaración interna oculta a una externa.
- Explique la elevación de `var` y la zona muerta temporal de `let` y `const`.
- Sepa que `typeof` sobre un nombre no declarado devuelve `"undefined"`, mientras que leerlo directamente genera un `ReferenceError`.
- Indique por qué un contador `var` sigue siendo legible después de un bucle.

## Resumen

- El ámbito es la parte de un programa donde un nombre es visible: global, de función o de bloque.
- `let` y `const` tienen ámbito de bloque. `var` tiene ámbito de función e ignora los bloques.
- Una declaración interna con el mismo nombre oculta a la externa sin cambiarla.
- `var` se eleva con el valor `undefined`. `let` y `const` están en la zona muerta temporal hasta que se ejecuta su línea.
- Leer un nombre en la zona muerta temporal genera un `ReferenceError`.
- Mantenga los ámbitos pequeños y los nombres únicos para evitar sorpresas.
