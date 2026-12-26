---
id: jsa-l-4.3b
exam: jsa
exam_version: 'syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)'
objective_ids:
- jsa-4.3
lang: es
title: Funciones generadoras y secuencias diferidas
summary: Produzca valores de forma diferida con la sintaxis function*, conduzca generadores con argumentos de next y componga secuencias sin evaluación
  ansiosa.
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/function*
  title: function* declarations (MDN)
  checked: 2026-12-09
  expect:
  - generator
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Iteration_protocols
  title: Iteration protocols (MDN)
  checked: 2026-12-09
  expect:
  - iteration protocols
  - iterable
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Symbol/iterator
  title: Symbol.iterator (MDN)
  checked: 2026-12-09
  expect:
  - Symbol.iterator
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
Un generador de informes debe procesar un registro grande por trozos, y producir un párrafo resumen cada vez que quien lee pide más. Una versión ansiosa con arreglo calcula cada párrafo antes de mostrarlo, y desperdicia trabajo cuando quien lee se detiene pronto. Una versión con generador produce de forma diferida, y un script conductor pasa valores de vuelta al generador pausado mediante argumentos de next. El ticket pide mecánica de yield, comunicación en ambos sentidos y manejo de terminación temprana para secuencias diferidas.
:::

## Lo que necesita saber

### Ideas centrales

**Declaraciones de generador**: Una función generadora con function* devuelve un objeto generador sin ejecutar su cuerpo. La ejecución empieza al llamar next y se pausa en cada yield. El objeto devuelto es iterador e iterable mediante Symbol.iterator. Inicie los cuerpos de generador de forma diferida solo mediante llamadas a next.

**Suspensión con yield**: Yield pausa la ejecución y envía un valor a quien llama como siguiente resultado. Reanudar continúa tras el yield con el estado intacto, incluidas variables locales y posiciones de bucle. Lo diferido sigue de la suspensión: yield no solicitados nunca ejecutan su trabajo circundante. Trate yield como punto de pausa y reanudación con estado conservado.

**Enviar valores a generadores**: Next puede aceptar un argumento que se vuelve el resultado del yield suspendido dentro del generador. Ese canal en ambos sentidos permite responder preguntas que el generador plantea a mitad de secuencia. Quien conduce debe manejar aún los valores yield hacia fuera en cada paso. Use argumentos de next para responder deliberadamente a las expresiones yield.

### Cómo encajan las piezas

**Métodos return y throw**: Los generadores exponen return para terminar pronto y throw para inyectar una excepción en la suspensión. Un finally dentro del generador corre durante la finalización por return. La limpieza pertenece por tanto a finally si se esperan paradas tempranas. Termine los generadores mediante return cuando quienes consumen se detengan pronto.

**Composición diferida**: Los generadores se componen produciendo desde otros iterables o consumiendo secuencias bajo demanda en bucles. El trabajo ocurre por solicitud, no para toda la colección por adelantado. Salir pronto evita calcular elementos nunca solicitados. Componga generadores para procesar secuencias grandes según la demanda.

**Valores de finalización**: Al devolver el cuerpo, el resultado final de next tiene done en true y su valor es el retorno. Consumidores con for of ignoran ese valor; conductores manuales pueden observarlo. Distinguirlo de los valores producidos evita expectativas desplazadas en los ejercicios. Separe los valores producidos del valor de retorno de finalización.

| Operación | Efecto en el generador |
|---|---|
| Llamar la función generadora | crea el objeto, el cuerpo no empieza |
| next() | corre hasta el siguiente yield o la finalización |
| next(value) | suministra el resultado de la expresión yield |
| return(value) | termina, corren los bloques finally |
| throw(error) | lanza en el punto de suspensión |

### Comprobar su comprensión

Trace un generador numerando cada yield en el fuente y escriba una tabla de pasos con columnas para la llamada del conductor, el valor producido, el valor enviado de vuelta y el siguiente punto de suspensión alcanzado. Rellenar la tabla para el ejemplo de líneas revela que la respuesta enviada en una llamada se consume en el yield anterior, detalle de tiempos que sorprende a quienes leen por primera vez. Un segundo ejercicio envuelve el cuerpo del bucle en bloques try y finally, llama después a return a mitad de secuencia y observa la línea de registro de finally durante la finalización. Esa observación conecta la terminación temprana con el manejo de limpieza. Terminar con un bucle for of sobre un generador nuevo confirma que consumidores ordinarios ignoran el valor de retorno de finalización y aun así se detienen correctamente en done.

## Cómo funciona en la práctica

El generador produce cada palabra, recibe una respuesta mediante el argumento de next en el punto de suspensión, registra la respuesta y devuelve por último su valor de finalización.

```js
function* lines(words) {
  for (const word of words) {
    const shout = yield word;
    console.log("heard", shout);
  }
  return "finished";
}
const gen = lines(["one", "two"]);
console.log(gen.next().value);
console.log(gen.next("reply-one").value);
console.log(gen.next());
console.log(gen.next());
```

La primera llamada a next ejecuta el cuerpo hasta el primer yield y devuelve one sin registrar nada, lo que prueba el inicio diferido. La segunda llamada suministra reply-one como resultado del yield, así que el cuerpo registra la línea heard y produce después two. La tercera llamada reanuda tras el segundo yield, termina el bucle y devuelve finished con done en true. Una cuarta llamada informaría done en true con un valor undefined. Las preguntas del examen trazan exactamente esta secuencia de intercambios, más la limpieza con return temprano, y cada paso sigue de los puntos de suspensión en lugar del comportamiento de retorno de una función ordinaria. Marcar las posiciones de yield antes de trazar resuelve con fiabilidad los escenarios de generadores.

Un generador es fácil de leer mal porque llamarlo no ejecuta el cuerpo. Cuando un resultado parezca incorrecto, añada una sonda cada vez: confirme la primera llamada a `next()`, confirme el valor que produce cada `yield` y confirme qué pone `return` en el resultado final `done`. Ese orden separa tres fallos distintos que se parecen desde fuera. También muestra por qué un generador que no produce nada sigue siendo una secuencia válida, y por qué consumirlo dos veces no equivale a reproducir un arreglo guardado.

### Seguimiento diagnóstico

El conductor llama next con `reply-one` antes de que el generador alcance su primer `yield`, y la respuesta no se registra. El argumento de `next` pasa a ser el resultado del `yield` suspendido en ese momento; antes de la primera suspensión no hay una expresión yield que lo reciba. Trace cada llamada: la primera `next()` avanza hasta el primer yield, una llamada posterior entrega la respuesta y el resultado final contiene el valor de retorno con `done: true`. Si quien consume se detiene antes, use deliberadamente la ruta de retorno del iterador y cualquier limpieza `finally`. Pruebe la secuencia exacta de llamadas en vez de tratar el generador como arreglo ansioso.

:::predict El conductor pasa `reply-one` a la primera llamada `next()`, pero el generador no lo registra. ¿A dónde va un argumento de `next`?
El argumento de `next` se convierte en el valor del `yield` suspendido en ese momento. La primera llamada inicia la ejecución antes de que haya un yield suspendido, así que ignora su argumento. Llame una vez para llegar al yield y luego envíe la respuesta y revise el resultado final `done`.
:::

```oca-lab
{
  "id": "jsa-l-4.3b-branch",
  "type": "branch",
  "title": "Seguir el envío y la finalización de un generador",
  "prompt": "Seguir los argumentos de `next` solo después de que un yield quede suspendido.",
  "trademark": "Ejercicio ilustrativo de JavaScript basado en la especificación ECMAScript. OpenCert Academy es independiente de los organismos que mantienen los estándares de JavaScript.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Un generador produce primero `one`. El conductor llama next con `reply-one` como primera llamada y no se registra nada. ¿Por qué?",
      "choices": [
        {
          "label": "El generador descartó toda salida de consola porque es diferido.",
          "verdict": "avoid",
          "outcome": "El inicio diferido explica el primer paso, pero no la regla posterior de respuesta.",
          "explain": "Trace cada llamada y punto de suspensión."
        },
        {
          "label": "La primera llamada a `next` inicia la ejecución y llega al yield; su argumento no tiene un yield suspendido que pueda recibirlo.",
          "verdict": "best",
          "outcome": "La traza coincide con el estado inicial del generador.",
          "explain": "Un argumento de una llamada posterior pasa al yield suspendido.",
          "next": "second"
        },
        {
          "label": "El argumento se devuelve automáticamente como valor final del generador.",
          "verdict": "avoid",
          "outcome": "El argumento de next se entrega a un yield suspendido, no a return.",
          "explain": "Revise `done` y `value` en cada resultado."
        }
      ]
    },
    "second": {
      "prompt": "Tras la primera llamada que produce `one`, el conductor envía `reply-one` y luego el generador devuelve `finished`. ¿Qué se observa?",
      "choices": [
        {
          "label": "La respuesta reemplaza la palabra que ya se produjo.",
          "verdict": "avoid",
          "outcome": "El resultado anterior se devolvió antes de enviar el siguiente argumento.",
          "explain": "El argumento pasa a ser el resultado de la expresión yield suspendida."
        },
        {
          "label": "El valor de retorno aparece como una palabra yield normal con done false.",
          "verdict": "avoid",
          "outcome": "Un return del generador termina la iteración con done true.",
          "explain": "Distinga resultados yield del retorno terminal."
        },
        {
          "label": "El generador registra la respuesta, produce la siguiente palabra y termina con `value` `finished` y `done: true`.",
          "verdict": "best",
          "outcome": "La secuencia sigue los puntos de suspensión y retorno.",
          "explain": "Una llamada next posterior devuelve done true y value undefined."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Esperar que el cuerpo del generador corra al crearlo.** Llamarla solo construye el objeto: el trabajo espera al primer next.
- **Tratar yield como return.** Yield suspende y permite reanudar; return completa el generador.
- **Enviar valores en la primera llamada a next esperando efecto.** El primer argumento de next no tiene yield suspendido y queda sin usar.
- **Ignorar la limpieza con finally en paradas tempranas.** Return ejecuta finally, que guarda la liberación de recursos diferidos.
- **Leer el valor de finalización como otro elemento de la secuencia.** Llega con done en true y for of lo salta.
:::

:::exam-lens Enfoque del examen
- Trace llamadas a next a través de puntos yield, incluidos los valores enviados de vuelta a puntos de suspensión.
- Indique el comportamiento de inicio diferido cuando se crea un objeto generador.
- Termine un generador pronto con return y prediga la ejecución del bloque finally.
- Separe los valores producidos del valor de retorno final de finalización.
:::

## Resumen

- **Declaraciones de generador**: Inicie los cuerpos de generador de forma diferida solo mediante llamadas a next.
- **Suspensión con yield**: Trate yield como un punto de pausa y reanudación con estado conservado.
- **Enviar valores a generadores**: Use argumentos de next para responder deliberadamente a las expresiones yield.
- **Métodos return y throw**: Termine los generadores mediante return cuando quienes consumen se detengan pronto.
- **Composición diferida**: Componga generadores para procesar secuencias grandes según la demanda.
- **Valores de finalización**: Separe los valores producidos del valor de retorno de finalización.
