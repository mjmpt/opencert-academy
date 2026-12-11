---
id: jsa-l-4.3b
exam: jsa
lang: es
title: "Funciones generadoras y secuencias diferidas"
summary: "Produzca valores de forma diferida con la sintaxis function*, conduzca generadores con argumentos de next y componga secuencias sin evaluación ansiosa."
---

## Escenario

Un generador de informes debe procesar un registro grande por trozos, y producir un párrafo resumen cada vez que quien lee pide más. Una versión ansiosa con arreglo calcula cada párrafo antes de mostrarlo, y desperdicia trabajo cuando quien lee se detiene pronto. Una versión con generador produce de forma diferida, y un script conductor pasa valores de vuelta al generador pausado mediante argumentos de next. El ticket pide mecánica de yield, comunicación en ambos sentidos y manejo de terminación temprana para secuencias diferidas.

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

Compruebe desde quien llama, no desde la definición. Una función puede parecer correcta al declararla y fallar cuando quien llama la extrae, la pasa como callback o la invoca con otro receptor. Ejecute el mismo código por otra vía de llamada siempre que una lección trate contexto, herencia o finalización asíncrona, porque esos temas se definen por cómo se invoca, no por cómo se escribe.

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

## Errores comunes

- **Esperar que el cuerpo del generador corra al crearlo.** Llamarla solo construye el objeto: el trabajo espera al primer next.
- **Tratar yield como return.** Yield suspende y permite reanudar; return completa el generador.
- **Enviar valores en la primera llamada a next esperando efecto.** El primer argumento de next no tiene yield suspendido y queda sin usar.
- **Ignorar la limpieza con finally en paradas tempranas.** Return ejecuta finally, que guarda la liberación de recursos diferidos.
- **Leer el valor de finalización como otro elemento de la secuencia.** Llega con done en true y for of lo salta.

## Enfoque del examen

- Trace llamadas a next a través de puntos yield, incluidos los valores enviados de vuelta a puntos de suspensión.
- Indique el comportamiento de inicio diferido cuando se crea un objeto generador.
- Termine un generador pronto con return y prediga la ejecución del bloque finally.
- Separe los valores producidos del valor de retorno final de finalización.

## Resumen

- **Declaraciones de generador**: Inicie los cuerpos de generador de forma diferida solo mediante llamadas a next.
- **Suspensión con yield**: Trate yield como un punto de pausa y reanudación con estado conservado.
- **Enviar valores a generadores**: Use argumentos de next para responder deliberadamente a las expresiones yield.
- **Métodos return y throw**: Termine los generadores mediante return cuando quienes consumen se detengan pronto.
- **Composición diferida**: Componga generadores para procesar secuencias grandes según la demanda.
- **Valores de finalización**: Separe los valores producidos del valor de retorno de finalización.
