---
id: jsa-l-4.4b
exam: jsa
lang: es
title: "async y await con solicitudes basadas en fetch"
summary: "Escriba funciones asíncronas que esperen promesas en secuencia o en paralelo, maneje el rechazo con try catch y envíe solicitudes con fetch."
---

## Escenario

Un panel carga datos de cuenta con fetch, luego preferencias solo tras tener éxito la cuenta, y renderiza ambas secciones. La versión secuencial con await funciona, pero detiene llamadas independientes unas tras otras. Una paralela inicia ambas solicitudes antes de esperar. Una respuesta con estado de error del servidor resuelve de todos modos la promesa de fetch, y la primera versión renderiza un cuerpo de error como datos. El ticket pide secuenciar con async y await, iniciar en paralelo y manejar el estado.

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

Prefiera leer los valores con las mismas operaciones que usará el examen: acceso a propiedades, iteración, llamadas explícitas a métodos en instancias y salida de consola de typeof o de resultados de Object.keys. Cuando un resultado sorprenda, reduzca el fragmento hasta que quede un solo mecanismo, como búsqueda en el prototype, coerción o enlace del receptor. Los experimentos pequeños con una sola pieza móvil resuelven estas preguntas más rápido que releer una definición.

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

## Errores comunes

- **Esperar de inmediato cada solicitud independiente.** Los awaits inmediatos reserializan lo que podría solaparse iniciado junto.
- **Esperar que las funciones async lancen síncronamente.** Sus fallos rechazan la promesa devuelta en su lugar.
- **Manejar el éxito de fetch sin comprobación de estado.** Estados HTTP de error cumplen fetch con respuesta no ok.
- **Leer un cuerpo de respuesta dos veces en formatos distintos.** Cada cuerpo se consume una vez: elija json o text deliberadamente.
- **Colocar catch solo fuera de la función que espera por hábito.** El try catch en el sitio de await decide los respaldos con más claridad.

## Enfoque del examen

- Ordene pasos dependientes con await y solape pasos independientes iniciando promesas primero.
- Atrape rechazos de promesas esperadas en el sitio de await con try catch.
- Compruebe response.ok tras fetch antes de leer el cuerpo como datos.
- Indique que las funciones async devuelven promesas para resultados simples, adoptados y lanzados.

## Resumen

- **Funciones async**: Trate cada llamada asíncrona como productora de una promesa.
- **Suspensión con await**: Ordene los pasos dependientes con await en el orden de lectura.
- **Try catch alrededor de awaits**: Maneje los fallos esperados con try catch en el sitio de await.
- **Inicios en paralelo**: Inicie primero las promesas independientes y espérelas después.
- **Comportamiento de la promesa de fetch**: Compruebe el estado antes de consumir el cuerpo con fetch.
- **Leer cuerpos de respuesta**: Espere lectores del cuerpo acordes con el formato esperado.
