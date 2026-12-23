---
id: jse-l-4.1b
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-4.1]
lang: es
title: "Elegir entre muchos casos con switch"
summary: "Cómo la sentencia switch compara un valor con varias etiquetas case usando igualdad estricta, cómo funcionan break, default y la caída (fall-through), y cuándo switch es más claro que una cadena if."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/switch
    title: "switch (MDN)"
    checked: 2026-12-06
    expect: ["switch", "break"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Control_flow_and_error_handling
    title: "Control flow and error handling (MDN)"
    checked: 2026-12-06
    expect: ["switch", "break"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/break
    title: "break (MDN)"
    checked: 2026-12-06
    expect: ["break"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incidencia: solicitudes de soporte de reservas también llegan a técnico
El sitio de reservas tiene un formulario de soporte con una lista de temas: "billing", "booking", "technical" y "other". Cada tema va al buzón de un equipo distinto. Tomás escribe el enrutamiento como una cadena larga de sentencias `else if` que comparan la misma variable una y otra vez. El revisor sugiere un `switch`. Al reescribirlo, los tickets de "booking" también llegan al buzón de "technical". Había olvidado las sentencias `break`. Esta lección explica cómo funciona `switch`, para que pueda usarlo con confianza.
:::

## Coincidencia con valores exactos mediante `switch`

### La sentencia switch

Una **sentencia switch** evalúa una expresión una sola vez, y después compara el resultado con el valor de cada etiqueta `case`, de arriba abajo. Cuando encuentra una coincidencia, ejecuta el código que sigue a esa etiqueta. Si ningún `case` coincide, ejecuta la etiqueta `default`, si existe.

```js
const topic = "booking";
switch (topic) {
  case "billing":
    console.log("billing team");
    break;
  case "booking":
    console.log("booking team");
    break;
  case "technical":
    console.log("technical team");
    break;
  default:
    console.log("general inbox");
}
```

La salida es `booking team`. La estructura tiene estas partes: la palabra clave `switch` y la expresión entre paréntesis, un bloque entre llaves, una o más etiquetas `case value:`, el código de cada caso, un `break` y una etiqueta `default:` opcional.

### Comparación estricta

Un `switch` compara con **igualdad estricta**, la misma regla que `===`. No se produce ninguna conversión de tipos. El número `1` no coincide con el texto `"1"`.

```js
const choice = "1";
switch (choice) {
  case 1:
    console.log("number one");
    break;
  case "1":
    console.log("text one");
    break;
}
```

La salida es `text one`. Si la primera etiqueta hubiera sido la única, no se habría ejecutado nada, porque `"1" === 1` es `false`. Esto importa cuando el valor llega desde un formulario o un prompt, que proporcionan texto: escriba las etiquetas case como texto, o convierta antes el valor a número.

### break

La sentencia `break` sale del `switch` de inmediato. Sin ella, el código **cae en el caso siguiente** (fall-through): sigue ejecutando las sentencias del siguiente case, coincida o no, hasta llegar a un `break` o al final del bloque.

```js
const level = 2;
switch (level) {
  case 1:
    console.log("one");
  case 2:
    console.log("two");
  case 3:
    console.log("three");
    break;
  default:
    console.log("other");
}
```

La salida es `two` y `three`. El caso coincidente era el 2, y sin `break` el código continuó en el caso 3. Este es exactamente el error de Tomás: el `break` que faltaba después de "booking" hizo que también se ejecutara el código de la etiqueta siguiente.

### Caída intencionada

La caída (fall-through) es útil cuando varios casos comparten el mismo código. Apile las etiquetas sin código entre ellas.

```js
const day = "Sat";
switch (day) {
  case "Sat":
  case "Sun":
    console.log("weekend rate");
    break;
  case "Mon":
  case "Tue":
  case "Wed":
  case "Thu":
  case "Fri":
    console.log("weekday rate");
    break;
  default:
    console.log("unknown day");
}
```

La salida es `weekend rate`. Añada un comentario cuando la caída sea intencionada, para que el siguiente lector no la tome por un error.

### default

La etiqueta `default` gestiona cada valor que ningún `case` ha coincidido. Es opcional, pero es buena práctica incluirla, para informar de entradas inesperadas. Normalmente se escribe al final, donde no necesita `break`. Si se coloca en otro lugar, el motor sigue comprobando primero todas las etiquetas `case`, pero entonces necesita un `break` para evitar que la ejecución caiga en los casos que están debajo.

### Declarar variables dentro de un case

Todos los casos de un `switch` comparten **un único ámbito de bloque**. Dos casos que declaran el mismo nombre con `let` provocan un `SyntaxError`. Encierre el código de un caso entre sus propias llaves cuando declare una variable.

```js
const kind = "a";
switch (kind) {
  case "a": {
    const message = "first";
    console.log(message);
    break;
  }
  case "b": {
    const message = "second";
    console.log(message);
    break;
  }
}
```

La salida es `first`. Cada par de llaves da a ese caso su propio ámbito, así que las dos constantes `message` son legales.

### switch (true)

Un `switch` compara valores, no rangos. Para usarlo con condiciones, un patrón conocido es `switch (true)` con una condición en cada case: gana la primera condición cuyo valor sea exactamente `true`. Muchos equipos prefieren una cadena `if` para los rangos, porque es más fácil de leer.

```js
const age = 30;
switch (true) {
  case age < 18:
    console.log("minor");
    break;
  case age < 65:
    console.log("adult");
    break;
  default:
    console.log("senior");
}
```

La salida es `adult`.

### ¿switch o if?

| Situación | Mejor opción |
|---|---|
| Un valor comparado con muchos valores exactos | `switch` |
| Rangos como `age < 18` | `if` / `else if` |
| Variables distintas en cada prueba | `if` / `else if` |
| Varios valores comparten la misma acción | `switch` con casos apilados |
| Solo dos resultados | `if` / `else` |

:::predict Prediga la salida: `switch ("1") { case 1: console.log("num"); break; default: console.log("other"); }`
Imprime `other`. `switch` compara usando igualdad estricta (`===`), así que la cadena `"1"` no coincide con el número `1`.
:::

## Laboratorio de código: corrija la caída en `switch` y añada `default`

Agregue las sentencias `break` faltantes para que `"booking"` se enrute solo al buzón de reservas y añada una rama `default` para temas desconocidos.

```oca-lab
{
  "id": "jse-l-4-1b-switch-break",
  "type": "code",
  "lang": "javascript",
  "file": "route-topic.js",
  "title": "Corregir errores de caída y default faltante en switch",
  "prompt": "Asegúrese de que cada case asigne team y termine con break, y añada una rama default que asigne \"help@example.com\".",
  "trademark": "Validador de patrones JavaScript en el navegador. JavaScript es una marca registrada de Oracle Corporation. OpenCert Academy no está afiliada a Oracle.",
  "starter": "function routeTeam(topic) {\n  let team = \"\";\n  switch (topic) {\n    case \"billing\":\n      team = \"billing@example.com\";\n    case \"booking\":\n      team = \"booking@example.com\";\n    case \"technical\":\n      team = \"tech@example.com\";\n  }\n  return team;\n}",
  "hint": "Añada break; después de cada asignación de case y agregue default: team = \"help@example.com\"; al final.",
  "tests": [
    {
      "name": "Incluir break tras el caso billing",
      "mustMatch": "billing@example\\.com[\"']\\s*;\\s*break\\s*;",
      "okMsg": "billing ya no cae hacia booking.",
      "failMsg": "Añada break; tras team = \"billing@example.com\";"
    },
    {
      "name": "Incluir break tras el caso booking",
      "mustMatch": "booking@example\\.com[\"']\\s*;\\s*break\\s*;",
      "okMsg": "booking ya no cae hacia technical.",
      "failMsg": "Añada break; tras team = \"booking@example.com\";"
    },
    {
      "name": "Incluir una rama default",
      "mustMatch": "default\\s*:",
      "okMsg": "Los temas inesperados ahora caen de forma segura en help@example.com.",
      "failMsg": "Añada un caso default: al final del switch."
    }
  ]
}
```

## Recorrido práctico: enrutamiento de buzones con `return` y `break`

Tomás reescribe la función de enrutamiento. Cada caso devuelve un resultado, así que no hay caída que vigilar, porque `return` también sale de la función.

```js
function routeTopic(topic) {
  switch (topic) {
    case "billing":
      return "billing@example.com";
    case "booking":
      return "booking@example.com";
    case "technical":
    case "bug":
      return "tech@example.com";
    default:
      return "help@example.com";
  }
}
console.log(routeTopic("billing"));
console.log(routeTopic("bug"));
console.log(routeTopic("other"));
console.log(routeTopic("Booking"));
```

La salida es `billing@example.com`, `tech@example.com`, `help@example.com` y `help@example.com`. La última línea muestra que la comparación distingue mayúsculas y minúsculas: `"Booking"` no es `"booking"`. Añade `topic.toLowerCase()` en la llamada para que ambas grafías lleguen al buzón correcto.

Después prueba la variante con `break` que tenía el error.

```js
function label(code) {
  let text = "";
  switch (code) {
    case 1:
      text += "A";
      break;
    case 2:
      text += "B";
    case 3:
      text += "C";
      break;
    default:
      text += "?";
  }
  return text;
}
console.log(label(1));
console.log(label(2));
console.log(label(3));
console.log(label(9));
```

La salida es `A`, `BC`, `C` y `?`. El caso 2 no tiene `break`, así que cae en el caso 3 y produce `BC`. En su código de soporte, la misma situación envió correos a dos equipos. Añade una prueba unitaria para cada tema que comprueba que se devuelve exactamente un buzón. El cambio se fusiona con la regla de que cada caso termina en `break`, en `return` o en un comentario que indique que la caída es intencionada.

### Revisión de código: normalizar la entrada antes de `switch`

Antes de comparar cadenas del usuario en un `switch`, normalice espacios y mayúsculas una sola vez al inicio (`switch (topic.trim().toLowerCase())`). Así `"Billing"`, `" billing "` y `"billing"` coinciden exactamente con `case "billing":` sin duplicar etiquetas.

:::warning Errores comunes con `switch`
- **Olvidar `break`.** La ejecución cae en el caso siguiente. Termine cada caso con `break` o `return`.
- **Esperar conversión de tipos.** `switch` usa igualdad estricta, así que `"1"` no coincide con `1`.
- **Usar un rango en un case.** `case age < 18:` compara el valor con `true`. Use `switch (true)` o una cadena `if`.
- **Declarar la misma variable en dos casos.** Los casos comparten un ámbito. Use llaves alrededor de cada caso.
- **Omitir `default`.** Las entradas inesperadas pasan en silencio. Añada un default que lo informe.
- **Ignorar mayúsculas y minúsculas.** `"Booking"` y `"booking"` son distintos. Normalice primero.
:::

:::exam-lens Qué evalúa JSE-4.1 (`switch`)
- Siga la salida de un `switch` con y sin `break`.
- Sepa que la coincidencia usa igualdad estricta, y qué ocurre con tipos mezclados.
- Use casos apilados para acciones compartidas, y `default` para valores inesperados.
- Elija entre `switch` y cadenas `if`.
- Reconozca errores de ámbito por declaraciones `let` en los casos.
:::

## Repaso rápido

- `switch` evalúa una expresión una vez y la compara con cada `case` usando `===`.
- `break` sale del switch. Sin él, la ejecución cae en el caso siguiente.
- Las etiquetas case apiladas comparten un mismo bloque de código.
- `default` se ejecuta cuando nada coincide, y debería informar de valores inesperados.
- Todos los casos comparten un ámbito. Use llaves si un caso declara una variable.
- Use `switch` para valores exactos e `if` para rangos.
