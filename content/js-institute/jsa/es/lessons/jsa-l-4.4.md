---
id: jsa-l-4.4
exam: jsa
exam_version: 'syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)'
objective_ids:
- jsa-4.4
lang: es
title: Callbacks, promesas y encadenar trabajo asíncrono
summary: Ordene operaciones asíncronas con callbacks y promesas, encadene manejadores then, propague errores a catch y resuelva una sola vez con
  finally.
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Promise
  title: Promise (MDN)
  checked: 2026-12-09
  expect:
  - Promise
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/async_function
  title: Async functions (MDN)
  checked: 2026-12-09
  expect:
  - async function
- url: https://developer.mozilla.org/en-US/docs/Glossary/Closure
  title: Closure (MDN)
  checked: 2026-12-09
  expect:
  - closure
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
Un cargador de perfiles debe obtener un usuario, obtener después los pedidos de ese usuario y renderizar totales. Una versión con callbacks anida tres niveles y maneja errores de forma desigual en cada nivel. Una versión con promesas encadena manejadores, y un paso fallido alcanza ahora un solo bloque catch mientras se saltan manejadores posteriores de éxito. Un paso de limpieza debe ejecutarse tanto si la cadena tiene éxito como si falla. El ticket pide estados de promesa, reglas de encadenamiento y propagación de errores mediante manejadores then y catch.
:::

## Lo que necesita saber

### Ideas centrales

**Callbacks asíncronos**: Un callback es una función suministrada a una operación asíncrona para invocarla cuando llegue su resultado. Los callbacks anidados expresan pasos dependientes colocando cada paso siguiente dentro del manejador de finalización anterior. El manejo de errores se repite en cada nivel en ese estilo, lo que produce anidamiento profundo y vías de fallo dispersas. Ordene los pasos dependientes mediante callbacks anidados y espere errores dispersos.

**Estados de una promesa**: Una promesa representa un valor futuro con tres estados: pending, fulfilled con un valor o rejected con una razón. La resolución ocurre como máximo una vez, tras lo cual el estado y el valor resuelto quedan fijos. Quienes consumen adjuntan manejadores que corren tras la resolución en lugar de sondear el estado directamente. Decida los resultados desde la resolución pending, fulfilled o rejected.

**Executor y resolución**: Una promesa se crea con una función executor que recibe callbacks resolve y reject para el resultado eventual. Llamar resolve cumple con un valor, mientras llamar reject resuelve como rejected con una razón. Los lanzamientos síncronos dentro del executor rechazan la promesa automáticamente. Cree promesas mediante executors que resuelvan o rechacen exactamente una vez.

### Cómo encajan las piezas

**Encadenar con then**: Then registra manejadores de cumplimiento y rechazo y devuelve una promesa nueva para el resultado del manejador. Devolver una promesa desde un manejador hace que la cadena adopte su estado eventual, lo que ordena pasos asíncronos dependientes de forma plana. Devolver un valor simple cumple el siguiente vínculo con ese valor tras completarse el manejador. Encadene pasos dependientes devolviendo valores o promesas desde los manejadores.

**Propagación de errores a catch**: Un lanzamiento dentro de un manejador o una promesa devuelta rechazada rechaza la promesa derivada, y salta hacia adelante al siguiente manejador de rechazo. Catch registra el manejo de rechazo y puede recuperar la cadena devolviendo un valor. Los errores viajan así hacia adelante por los vínculos hasta que un catch los maneja o la cadena termina sin manejar. Envíe los fallos hacia catch y recupérese mediante un valor de retorno.

**Manejo de resolución con finally**: Finally registra un manejador que corre tras la resolución independientemente del resultado, sin recibir el valor resuelto ni la razón. Su valor de retorno no sustituye el resultado de la cadena, salvo que el manejador lance un error o devuelva una promesa rechazada. La limpieza, como descartar un indicador de carga, pertenece a manejadores finally. Ejecute la limpieza en finally conservando el resultado resuelto.

| Estado o vínculo | Significado | Qué ve el siguiente consumidor |
|---|---|---|
| pending | aún sin resolver | los manejadores esperan |
| fulfilled | valor disponible | valor en el manejador then |
| rejected | fallo disponible | razón en el manejador catch |
| Retorno de then | estado de promesa nueva | se adopta aguas abajo |

### Comprobar su comprensión

Trace una cadena de promesas en papel como una secuencia de cajas de promesa, y marque cada caja pending, fulfilled o rejected solo después de que su manejador corra. Devolver una promesa desde un manejador vincula la caja siguiente al estado de esa promesa interna, paso de adopción que quien aprende omite más a menudo. Un segundo ejercicio hace lanzar al vínculo intermedio tras registrar, y registra después qué manejadores posteriores corren y confirma que catch recibe la razón lanzada mientras finally aún se ejecuta. Una tercera variación devuelve un valor de recuperación desde catch y observa que la cadena vuelve a fulfilled para cualquier manejador then posterior. Esos tres trazados cubren las vías de éxito, fallo y recuperación que rotan las preguntas de escenario con historias de dominio distintas.

## Cómo funciona en la práctica

La cadena duplica mediante una promesa devuelta, registra el resultado cumplido y ejecuta un manejador finally tras la resolución en la vía de éxito.

```js
function delayValue(value, fail) {
  return new Promise((resolve, reject) => {
    setTimeout(() => {
      if (fail) reject(new Error("failed"));
      else resolve(value);
    }, 5);
  });
}
delayValue(2, false)
  .then((v) => delayValue(v*3, false))
  .then((v) => console.log("result", v))
  .catch((e) => console.log("caught", e.message))
  .finally(() => console.log("settled"));
```

El primer manejador recibe 2 y devuelve una promesa que cumple con 6 tras su temporizador, así que el segundo manejador registra result 6. El manejador catch permanece en silencio en la vía de éxito, porque ningún vínculo rechazó. El manejador finally imprime settled tras los manejadores, porque la resolución ya ocurrió para entonces. Cambiar la segunda llamada a delayValue para que falle saltaría el manejador de resultado, entregaría el error a catch y aún ejecutaría finally, lo que demuestra la propagación hacia adelante de errores en una variación. Las preguntas del examen varían qué vínculo falla y preguntan qué se imprime, y trazar la resolución vínculo a vínculo con las reglas de adopción responde cada variación sin memorizar salidas.

Cuando el código asíncrono se comporte mal, reproduzca con el retardo más pequeño posible primero. Sustituya la red o el temporizador reales por una promesa breve que resuelva a un valor conocido, y registre el orden de las líneas síncronas y los callbacks asíncronos. La mayoría de fallos de orden se vuelven obvios en ese trazado, porque las líneas síncronas siempre terminan antes de que corra cualquier callback. Una vez entendido el orden, amplíe el retardo y confirme que la misma cadena aún produce el mismo resultado sin depender de la suerte con los tiempos.

### Seguimiento diagnóstico

La solicitud del perfil se rechaza, pero la interfaz todavía muestra el total obsoleto de la persona anterior. Trace la cadena de promesas hasta el manejador catch y revise las actualizaciones de estado alrededor de la cadena. Un rechazo omite los manejadores de cumplimiento posteriores hasta alcanzar un manejador de rechazo; `finally` se ejecuta tras la liquidación, pero no convierte el fallo en éxito. Borre o marque el estado mostrado antes de iniciar una solicitud nueva y publique el total solo desde la cadena cumplida actual. Pruebe una solicitud cumplida y otra rechazada en el primer o segundo paso con una promesa determinista y breve.

:::predict La solicitud del perfil se rechaza, pero la interfaz muestra el total de la persona anterior. ¿Qué debe revisar en la cadena y el estado?
Trace qué manejadores de cumplimiento se omiten y dónde se captura el rechazo. `finally` se ejecuta al terminar, pero no crea un resultado exitoso. Limpie o marque el estado anterior antes de cargar y publique el total solo del resultado cumplido actual.
:::

:::warning Errores comunes
- **Anidar callbacks para pasos dependientes sin disciplina.** El anidamiento profundo dispersa el manejo de errores y dificulta revisar el orden.
- **Olvidar devolver promesas dentro de manejadores then.** Sin el retorno, la cadena continúa de inmediato en lugar de adoptar la resolución interna.
- **Esperar que manejadores then posteriores corran tras un rechazo.** El rechazo salta manejadores de cumplimiento hasta que un vínculo catch maneja la razón.
- **Resolver una promesa más de una vez en el razonamiento.** El primer resolve o reject gana y llamadas posteriores se ignoran.
- **Usar finally para sustituir resultados.** Finally ejecuta limpieza mientras el valor resuelto o la razón continúan normalmente aguas abajo.
:::

:::exam-lens Enfoque del examen
- Trace el cumplimiento a través de cadenas then donde los manejadores devuelven valores o promesas.
- Prediga qué manejadores se saltan cuando un vínculo intermedio rechaza o lanza.
- Recupere una cadena rechazada devolviendo un valor desde catch.
- Ejecute limpieza en finally tanto en la vía de éxito como en la de fallo.
:::

## Resumen

- **Callbacks asíncronos**: Ordene los pasos dependientes mediante callbacks anidados y espere errores dispersos.
- **Estados de una promesa**: Decida los resultados desde la resolución pending, fulfilled o rejected.
- **Executor y resolución**: Cree promesas mediante executors que resuelvan o rechacen exactamente una vez.
- **Encadenar con then**: Encadene pasos dependientes devolviendo valores o promesas desde los manejadores.
- **Propagación de errores a catch**: Envíe los fallos hacia catch y recupérese mediante un valor de retorno.
- **Manejo de resolución con finally**: Ejecute la limpieza en finally conservando el resultado resuelto.
