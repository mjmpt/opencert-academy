---
id: jsa-l-4.4b
exam: jsa
exam_version: 'syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)'
objective_ids:
- jsa-4.4
lang: es
title: async y await con solicitudes basadas en fetch
summary: Escriba funciones asíncronas que esperen promesas en secuencia o en paralelo, maneje el rechazo con try catch y envíe solicitudes con
  fetch.
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/async_function
  title: Async functions (MDN)
  checked: 2026-12-09
  expect:
  - async function
- url: https://developer.mozilla.org/en-US/docs/Web/API/Fetch_API/Using_Fetch
  title: Using the Fetch API (MDN)
  checked: 2026-12-09
  expect:
  - fetch
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Promise
  title: Promise (MDN)
  checked: 2026-12-09
  expect:
  - Promise
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Escenario
Un panel carga datos de cuenta con fetch, luego preferencias solo tras tener éxito la cuenta, y renderiza ambas secciones. La versión secuencial con await funciona, pero detiene llamadas independientes unas tras otras. Una paralela inicia ambas solicitudes antes de esperar. Una respuesta con estado de error del servidor resuelve de todos modos la promesa de fetch, y la primera versión renderiza un cuerpo de error como datos. El ticket pide secuenciar con async y await, iniciar en paralelo y manejar el estado.
:::

## Lo que necesita saber

### Ideas centrales

**Funciones async**: Una función async devuelve siempre una promesa: envuelve valores simples como fulfilled y adopta promesas devueltas por resolución. Puede usar await para suspenderse hasta la resolución y reanudar con el valor cumplido. Un lanzamiento dentro rechaza su promesa en lugar de lanzar síncronamente a quien llama. Trate cada llamada asíncrona como productora de un resultado de promesa.

**Suspensión con await**: Await pausa la función hasta que la promesa se resuelva, y continúa con el valor o lanza la razón de rechazo allí. El código tras un await corre después aunque se lea en secuencia. Awaits secuenciales imponen espera ordenada: operaciones independientes una a una suman latencias. Ordene los pasos dependientes con await en el orden de lectura.

**Try catch alrededor de awaits**: Envolver awaits en try catch dirige rechazos al bloque catch como errores lanzados. Catch puede dar respaldo, registrar el fallo o relanzar a un manejador externo. Sin catch circundante, el rechazo se propaga a la promesa devuelta. Maneje los fallos esperados con try catch en el sitio de await.

### Cómo encajan las piezas

**Inicios en paralelo**: Iniciar promesas antes de esperarlas solapa trabajo independiente en concurrencia mientras la función espera. El patrón asigna promesas primero y las espera cuando hacen falta los resultados. Esperar tras iniciar reserializa en secuencia. Inicie primero las promesas independientes y espérelas después.

**Comportamiento de la promesa de fetch**: Fetch cumple con una Response al completarse la red, también con estados HTTP de error. El rechazo señala fallo de red, no error del servidor. Compruebe response.ok antes de tratar el cuerpo como datos. Compruebe el estado antes de consumir el cuerpo con fetch.

**Leer cuerpos de respuesta**: Los cuerpos se leen asíncronamente con json y text, cada uno promesa del contenido. Esperar json analiza el cuerpo y puede rechazar si está malformado. Cada cuerpo se lee una vez, así que el formato debe coincidir con el plan. Espere los lectores acordes con el formato esperado.

| Patrón | Comportamiento de espera | Mejor para |
|---|---|---|
| Await dentro de try | secuencial, errores atrapados | pasos dependientes |
| Iniciar y luego esperar | operaciones solapadas | solicitudes independientes |
| Fetch y luego comprobación ok | cuerpos según el estado | manejo de errores del servidor |
| Sin catch | el rechazo se propaga | manejo propiedad de quien llama |

### Comprobar su comprensión

Mida la secuenciación con promesas falsas que registran inicio y fin, sin temporizadores reales. Cree dos operaciones que registren invocación y resolución, y ejecute tres patrones: esperar cada una de inmediato, iniciar ambas antes de esperar, y esperar en try catch con un rechazo. El orden de registro distingue secuencial, paralelo y atrapado. Añada una respuesta falsa con ok en false y cuerpo json, y observe que renderizar ramifica por estado antes de analizar. Esa barrera es la regla de fetch más olvidada en escenario, porque se espera erróneamente que errores del servidor rechacen. Ver una respuesta de error cumplida fija el modelo.

## Cómo funciona en la práctica

Ambas solicitudes falsas inician antes de cualquier await, el bloque try espera sus resultados en orden, y un respaldo catch cubre el rechazo de cualquiera de las promesas esperadas.

```js
async function loadBoth(getUser, getPrefs) {
  const userPromise = getUser();
  const prefsPromise = getPrefs();
  try {
    const user = await userPromise;
    const prefs = await prefsPromise;
    return [user, prefs];
  } catch (error) {
    return ["fallback", String(error.message)];
  }
}
const fakeUser = () => Promise.resolve("Ada");
const fakePrefs = () => Promise.resolve("dark");
loadBoth(fakeUser, fakePrefs).then(console.log);
```

Ambas promesas inician antes del primer await, y su trabajo se solapa en lugar de sumarse. Try reanuda con user y luego prefs, y devuelve el arreglo que registra el then externo. Un rechazo lanzaría error en su await, saltaría a catch y devolvería el respaldo. Fetch real añade response.ok tras su await y antes del cuerpo json, porque estados HTTP de error cumplen en lugar de rechazar. El examen prueba orden de inicio, colocación de catch y estado como decisiones separadas en una función async.

Un hábito final cubre el código de red. Haga fallar la solicitud a propósito, con una dirección equivocada, y confirme que corre catch sin estado medio actualizado en pantalla. Después hágala tener éxito con datos conocidos y confirme que el cuerpo analizado se comprueba antes de usarlo. Esas pruebas cubren los olvidos típicos: suponer JSON válido en toda respuesta y suponer que un rechazo se anunciará solo sin catch.

### Seguimiento diagnóstico

Las funciones de solicitud simuladas se inician de inmediato, pero el panel real recibe HTTP 503 y muestra el cuerpo de error como datos de cuenta. `fetch` se cumple con un objeto Response para estados HTTP de error; no se rechaza solo porque el estado sea 503. Compruebe `response.ok` después de que fetch se cumpla y antes de usar el cuerpo JSON, y lance o devuelva un error controlado si es false. Compruebe además que las promesas independientes se inician antes de esperar y que ambos rechazos quedan cubiertos. Pruebe una respuesta correcta y otra 503 con fetch simulado, sin realizar una solicitud de red.

:::predict El panel recibe HTTP 503, pero fetch no entra en catch y se muestra el cuerpo de error. ¿Qué comprobación falta?
Revise `response.ok` después de que fetch resuelva y antes de consumir JSON. Un 503 normalmente cumple la promesa fetch. Convierta el estado no correcto en la ruta de error de la aplicación y pruebe éxito y 503 con un stub, no con una solicitud real.
:::

```oca-lab
{
  "id": "jsa-l-4.4b-branch",
  "type": "branch",
  "title": "Manejar estados HTTP fallidos y llamadas paralelas",
  "prompt": "Separar el cumplimiento de la promesa fetch del estado HTTP de la respuesta.",
  "trademark": "Ejercicio ilustrativo de JavaScript basado en la especificación ECMAScript. OpenCert Academy es independiente de los organismos que mantienen los estándares de JavaScript.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Un fetch simulado devuelve una Response con estado 503. La promesa se cumple y el código lee su JSON como datos de cuenta. ¿Qué debe ocurrir?",
      "choices": [
        {
          "label": "Compruebe `response.ok` antes de analizar y dirija una respuesta no correcta a la ruta de error controlada.",
          "verdict": "best",
          "outcome": "El estado HTTP se valida por separado del rechazo de la promesa.",
          "explain": "No se necesita una solicitud de red real para probar esta rama.",
          "next": "second"
        },
        {
          "label": "Suponga que fetch rechaza automáticamente ante todo estado 5xx.",
          "verdict": "avoid",
          "outcome": "Fetch normalmente se cumple con una Response para errores HTTP.",
          "explain": "Revise explícitamente ok o status."
        },
        {
          "label": "Muestre el cuerpo de error porque es JSON válido.",
          "verdict": "avoid",
          "outcome": "JSON válido no convierte una respuesta fallida en datos de cuenta utilizables.",
          "explain": "Valide el estado HTTP antes de usar el cuerpo."
        }
      ]
    },
    "second": {
      "prompt": "La ruta de error está corregida. Dos solicitudes independientes deben solaparse y cualquier rechazo debe producir un respaldo. ¿Qué secuencia debe verificarse?",
      "choices": [
        {
          "label": "Espere la solicitud de usuario antes de llamar a preferencias.",
          "verdict": "avoid",
          "outcome": "Eso serializa trabajo independiente y retrasa la segunda solicitud.",
          "explain": "Cree ambas promesas antes de esperar."
        },
        {
          "label": "Compruebe solo la primera respuesta y deje sin gestionar el rechazo de la segunda.",
          "verdict": "avoid",
          "outcome": "Cualquiera de las operaciones esperadas puede fallar.",
          "explain": "Cubra ambas respuestas y rutas de rechazo."
        },
        {
          "label": "Inicie ambas promesas antes del primer await, compruebe cada estado y capture rechazos o errores por estado no correcto alrededor de las operaciones esperadas.",
          "verdict": "best",
          "outcome": "El patrón mantiene el solapamiento y controla ambos caminos de fallo.",
          "explain": "Pruebe ambas respuestas correctas, un rechazo y un 503 con stubs."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Esperar de inmediato cada solicitud independiente.** Los awaits inmediatos reserializan lo que podría solaparse iniciado junto.
- **Esperar que las funciones async lancen síncronamente.** Sus fallos rechazan la promesa devuelta en su lugar.
- **Manejar el éxito de fetch sin comprobación de estado.** Estados HTTP de error cumplen fetch con respuesta no ok.
- **Leer un cuerpo de respuesta dos veces en formatos distintos.** Cada cuerpo se consume una vez: elija json o text deliberadamente.
- **Colocar catch solo fuera de la función que espera por hábito.** El try catch en el sitio de await decide los respaldos con más claridad.
:::

:::exam-lens Enfoque del examen
- Ordene pasos dependientes con await y solape pasos independientes iniciando promesas primero.
- Atrape rechazos de promesas esperadas en el sitio de await con try catch.
- Compruebe response.ok tras fetch antes de leer el cuerpo como datos.
- Indique que las funciones async devuelven promesas para resultados simples, adoptados y lanzados.
:::

## Resumen

- **Funciones async**: Trate cada llamada asíncrona como productora de una promesa.
- **Suspensión con await**: Ordene los pasos dependientes con await en el orden de lectura.
- **Try catch alrededor de awaits**: Maneje los fallos esperados con try catch en el sitio de await.
- **Inicios en paralelo**: Inicie primero las promesas independientes y espérelas después.
- **Comportamiento de la promesa de fetch**: Compruebe el estado antes de consumir el cuerpo con fetch.
- **Leer cuerpos de respuesta**: Espere lectores del cuerpo acordes con el formato esperado.
