---
id: jsa-l-2.2b
exam: jsa
exam_version: 'syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)'
objective_ids:
- jsa-2.2
lang: es
title: Polimorfismo, instanceof e identidad del prototype
summary: Use la sustitución y la composición con super en jerarquías, compruebe el tipo con instanceof y reconozca dónde pueden cambiarse los
  vínculos de prototype.
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Classes/extends
  title: extends (MDN)
  checked: 2026-12-09
  expect:
  - extends
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object/prototype
  title: Object.prototype (MDN)
  checked: 2026-12-09
  expect:
  - prototype
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Classes
  title: Classes (MDN)
  checked: 2026-12-09
  expect:
  - class
  - constructor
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
Un módulo de notificaciones envía mediante objetos de correo, sms y push que comparten el método send con implementaciones distintas. El bucle del llamador invoca send sin importarle la subclase que contiene: ese polimorfismo es el diseño. Una validación compara después cadenas de nombre y falla en subclases, mientras una comparación de referencia directa se rompe tras un cambio de prototype en un doble de prueba. El ticket pide envío por sustitución, comprobaciones instanceof correctas y límites claros de la identidad del prototype.
:::

## Lo que necesita saber

### Ideas centrales

**Envío polimórfico**: Con la misma llamada a método en subclases distintas, la búsqueda encuentra en cada prototype su sustitución más específica. Quien llama depende del contrato compartido, no de los tipos concretos. Añadir una subclase es aportar los métodos del contrato, y los bucles del llamador funcionan sin cambios. Describa el envío como búsqueda en el prototype más específica por receptor.

**Comprobaciones con instanceof**: Instanceof recorre la cadena de prototypes del receptor buscando el prototype del constructor de la derecha. Las instancias de subclase superan comprobaciones del padre y de su propia clase. Responde pertenencia a la cadena, no identidad exacta de clase, algo a recordar en validación. Use instanceof para pertenencia a la cadena, no para igualdad exacta de clase.

**Identidad de la cadena de prototype**: Instanceof depende del vínculo actual y de la identidad del objeto prototype del constructor de la derecha. Sustituir Constructor.prototype rompe instancias anteriores, cuya cadena aún apunta al prototype viejo. Objetos de otro realm también fallan, con copias de realm distinto de constructores incorporados. Recuerde que instanceof sigue vínculos vivos e identidad del prototype.

### Cómo encajan las piezas

**Propiedad constructor**: Las instancias alcanzan su constructor mediante la propiedad heredada constructor, que apunta de vuelta a la función de clase. Los prototypes de subclase llevan una propiedad constructor fijada para la subclase por la semántica de clase. Leer instance.constructor puede así revelar la clase creadora en jerarquías ordinarias, con advertencias cuando los prototypes se construyen a mano. Trace instance.constructor como una propiedad heredada del prototype.

**Herencia estática y envío**: Los estáticos los heredan las subclases por la cadena de clases, y this dentro de un estático llamado en una subclase es esa subclase. Una factoría estática en una clase base puede así crear instancias de subclase cuando se invoca mediante el nombre de la subclase. El polimorfismo se aplica al lado de la clase además de a las instancias. Reconozca el envío estático mediante el receptor subclase.

**Sustituir prototypes**: Asignar un objeto nuevo a Constructor.prototype sustituye el objeto al que se vincularán instancias futuras, mientras que las existentes conservan la cadena anterior. Los métodos añadidos al objeto de reemplazo no aparecen en instancias anteriores. Las declaraciones de clase gestionan objetos prototype durante la evaluación, mientras que las asignaciones manuales posteriores llevan esta consecuencia de identidad. Distinga sustituir un objeto prototype de añadir al existente.

| Comprobación | Resultado en instancia de subclase | Razón |
|---|---|---|
| inst instanceof Sub | true | clase propia en la cadena |
| inst instanceof Base | true | clase padre en la cadena |
| inst.constructor === Sub | normalmente true | propiedad constructor heredada |
| Prueba de clase exacta | necesita comparación extra | instanceof tiene en cuenta la cadena |

### Comprobar su comprensión

Construya en papel una cadena de tres niveles: instancia, prototype de subclase y prototype del padre, y marque dónde viven send y constructor en cada caja. Simule send buscando desde la instancia a la derecha hasta el primer send, e instanceof Sender buscando el objeto prototype exacto de Sender. El dibujo explica por qué superan ambas comprobaciones y aun así el envío alcanza primero la sustitución de la subclase. Sustituya el prototype de la subclase en un ejemplo y observe que instancias viejas conservan la cadena anterior: su instanceof cambia y sus métodos ya vinculados siguen funcionando. El dibujo convierte preguntas de identidad en búsquedas visibles.

## Cómo funciona en la práctica

Ambos objetos de canal reciben la misma llamada a send en una sola expresión de bucle, y las comprobaciones confirman la pertenencia a la cadena del padre y la alcanzabilidad del constructor.

```js
class Sender {
  send() { return "base send"; }
}
class Email extends Sender {
  send() { return "email send"; }
}
class Sms extends Sender {
  send() { return "sms send"; }
}
const channels = [new Email(), new Sms()];
console.log(channels.map((c) => c.send()));
console.log(channels[0] instanceof Sender, channels[0].constructor.name);
```

Los resultados mapeados son email send y sms send, lo que prueba que cada receptor envió a su propia sustitución mientras quien llama usó una sola expresión. La comprobación instanceof contra Sender devuelve true para la instancia de Email, porque Email.prototype se encadena a Sender.prototype y de ahí a la instancia. Leer constructor.name devuelve Email mediante la propiedad heredada constructor en el prototype de la subclase. Las preguntas del examen prueban juntos estos tres hechos y añaden trampas con prototypes sustituidos, donde las instancias anteriores dejan de coincidir con instanceof aunque sus métodos siguen funcionando por la cadena anterior. Seguir los vínculos vivos en lugar de etiquetas de tipo guardadas resuelve esas trampas.

Una comprobación rápida ayuda antes de avanzar. Escriba el padre y el hijo en papel, nombre el método que posee cada uno y prediga el resultado de una llamada polimórfica antes de ejecutarla. Confirme después con un script mínimo y con una prueba `instanceof`. Si la predicción y la salida discrepan, la causa es casi siempre un prototype compartido, un método redefinido o un valor comprobado contra el constructor equivocado. Nombrar primero esos tres sospechosos ahorra más tiempo que releer toda la cadena.

### Diagnóstico resuelto: se ejecuta una sobrescritura y la cadena de prototipos sigue intacta

`PriorityTicket` sobrescribe `describe()` y antepone el resultado de `super.describe()`. Quien llama confirma que el texto devuelto contiene la marca de prioridad y que `ticket instanceof Ticket` es `true`. Estas observaciones muestran dos mecanismos distintos: el despacho de métodos selecciona la sobrescritura derivada, mientras que `instanceof` comprueba si el prototipo del constructor aparece en la cadena de prototipos del objeto. `super.describe()` invoca la implementación padre dentro del contexto léxico de clase del método derivado; no cambia la identidad del ticket. Si `instanceof` pasa a ser falso de forma inesperada, inspeccione la construcción del objeto y cualquier cambio explícito de prototipo, no solo el cuerpo del método. Evite cambiar `__proto__` para forzar un resultado; construya el objeto mediante la jerarquía prevista y verifique tanto su comportamiento como su identidad.

:::predict `ticket.describe()` devuelve `"priority: ticket 42"` y `ticket instanceof Ticket` es true. ¿Qué establecen estos resultados y qué se debería inspeccionar si luego falla la comprobación de tipo?
La sobrescritura se ejecutó y compuso el método padre mediante `super`, mientras el prototipo de `Ticket` permanece en la cadena de la instancia. Si después falla la comprobación, inspeccione cómo se creó el objeto y si se cambió explícitamente su cadena de prototipos. El texto del método, por sí solo, no demuestra la identidad que comprueba `instanceof`.
:::

```oca-lab
{
  "id": "jsa-l-2-2b-trace-override-and-identity",
  "type": "branch",
  "title": "Seguir la sobrescritura y la identidad de instancia",
  "prompt": "Use el valor devuelto y la relación de prototipos como evidencias distintas.",
  "trademark": "Ejercicio ilustrativo de JavaScript basado en el lenguaje ECMAScript.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Dada una clase base `Ticket` y una subclase `PriorityTicket` cuya sobrescritura antepone el resultado de `super.describe()`, ¿qué devuelven la llamada y la comprobación de tipo?",
      "choices": [
        {"label": "el texto priority: ticket 42 y el booleano true.", "verdict": "best", "outcome": "La sobrescritura compone el resultado padre y el prototipo base permanece en la cadena.", "explain": "El despacho del método y instanceof responden preguntas distintas.", "next": "second"},
        {"label": "el texto ticket 42 y false, porque una sobrescritura elimina el método padre.", "verdict": "avoid", "outcome": "La sobrescritura reemplaza el despacho de esta llamada, pero no elimina la relación de prototipos.", "explain": "La llamada explícita a `super.describe()` invoca la implementación padre."},
        {"label": "el texto priority: ticket 42 y false, porque super crea otro objeto base.", "verdict": "avoid", "outcome": "`super` llama al comportamiento padre durante la ejecución del método del mismo objeto.", "explain": "Compruebe la cadena de prototipos del objeto construido."}
      ]
    },
    "second": {
      "prompt": "Una prueba cambia el prototipo de `t` por un objeto no relacionado y luego `t instanceof Ticket` pasa a ser false. ¿Cuál es el seguimiento útil más pequeño?",
      "choices": [
        {"label": "Seguir cambiando el prototipo hasta que `instanceof` devuelva true.", "verdict": "avoid", "outcome": "Los cambios manuales de prototipo pueden separar métodos y alterar el comportamiento esperado.", "explain": "Construya el valor mediante la jerarquía prevista."},
        {"label": "Crear de nuevo `t` con `new PriorityTicket()` y comprobar `describe()` e `instanceof`.", "verdict": "best", "outcome": "La construcción restablece la cadena de prototipos definida por la clase y permite revisar el comportamiento por separado.", "explain": "No deduzca la identidad solo por el texto que devuelve la sobrescritura."},
        {"label": "Cambiar el texto devuelto para incluir la palabra `Ticket`.", "verdict": "avoid", "outcome": "El texto no cambia la identidad del objeto ni sus vínculos de prototipo.", "explain": "`instanceof` inspecciona la cadena de prototipos del objeto."}
      ]
    }
  }
}
```

:::warning Errores comunes
- **Tratar instanceof como prueba exacta de clase.** Informa de pertenencia a la cadena: la subclase supera comprobaciones del padre.
- **Comparar cadenas de nombre de tipo para validar.** Los nombres de subclase difieren del padre aunque el contrato se cumpla.
- **Sustituir un objeto prototype esperando que instancias viejas se actualicen.** Las existentes conservan el vínculo anterior de la cadena.
- **Leer constructor como etiqueta de tipo garantizada.** Prototypes hechos a mano pueden llevar constructor engañoso.
- **Ignorar diferencias de realm en comprobaciones de incorporados.** Constructores de realms distintos rompen instanceof por identidad.
:::

:::exam-lens Enfoque del examen
- Prediga el envío polimórfico con un mismo método en instancias mezcladas de subclases.
- Indique los resultados de instanceof para instancias de subclase comprobadas contra clases padre y propias.
- Explique cómo sustituir el prototype de un constructor afecta a instancias existentes.
- Trace instance.constructor a través de propiedades heredadas del prototype.
:::

## Resumen

- **Envío polimórfico**: Describa el envío como búsqueda en el prototype más específica por receptor.
- **Comprobaciones con instanceof**: Use instanceof para pertenencia a la cadena, no para igualdad exacta de clase.
- **Identidad de la cadena de prototype**: Recuerde que instanceof sigue vínculos vivos de cadena e identidad del prototype.
- **Propiedad constructor**: Trace instance.constructor como una propiedad heredada del prototype.
- **Herencia estática y envío**: Reconozca el envío estático mediante el receptor subclase.
- **Sustituir prototypes**: Distinga sustituir un objeto prototype de añadir al existente.
