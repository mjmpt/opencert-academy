---
id: jsa-l-2.2b
exam: jsa
lang: es
title: "Polimorfismo, instanceof e identidad del prototype"
summary: "Use la sustitución y la composición con super en jerarquías, compruebe el tipo con instanceof y reconozca dónde pueden cambiarse los vínculos de prototype."
---

## Escenario

Un módulo de notificaciones envía mediante objetos de correo, sms y push que comparten el método send con implementaciones distintas. El bucle del llamador invoca send sin importarle la subclase que contiene: ese polimorfismo es el diseño. Una validación compara después cadenas de nombre y falla en subclases, mientras una comparación de referencia directa se rompe tras un cambio de prototype en un doble de prueba. El ticket pide envío por sustitución, comprobaciones instanceof correctas y límites claros de la identidad del prototype.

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

Prefiera leer los valores con las mismas operaciones que usará el examen: acceso a propiedades, iteración, llamadas explícitas a métodos en instancias y salida de consola de typeof o de resultados de Object.keys. Cuando un resultado sorprenda, reduzca el fragmento hasta que quede un solo mecanismo, como búsqueda en el prototype, coerción o enlace del receptor. Los experimentos pequeños con una sola pieza móvil resuelven estas preguntas más rápido que releer una definición.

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

## Errores comunes

- **Tratar instanceof como prueba exacta de clase.** Informa de pertenencia a la cadena: la subclase supera comprobaciones del padre.
- **Comparar cadenas de nombre de tipo para validar.** Los nombres de subclase difieren del padre aunque el contrato se cumpla.
- **Sustituir un objeto prototype esperando que instancias viejas se actualicen.** Las existentes conservan el vínculo anterior de la cadena.
- **Leer constructor como etiqueta de tipo garantizada.** Prototypes hechos a mano pueden llevar constructor engañoso.
- **Ignorar diferencias de realm en comprobaciones de incorporados.** Constructores de realms distintos rompen instanceof por identidad.

## Enfoque del examen

- Prediga el envío polimórfico con un mismo método en instancias mezcladas de subclases.
- Indique los resultados de instanceof para instancias de subclase comprobadas contra clases padre y propias.
- Explique cómo sustituir el prototype de un constructor afecta a instancias existentes.
- Trace instance.constructor a través de propiedades heredadas del prototype.

## Resumen

- **Envío polimórfico**: Describa el envío como búsqueda en el prototype más específica por receptor.
- **Comprobaciones con instanceof**: Use instanceof para pertenencia a la cadena, no para igualdad exacta de clase.
- **Identidad de la cadena de prototype**: Recuerde que instanceof sigue vínculos vivos de cadena e identidad del prototype.
- **Propiedad constructor**: Trace instance.constructor como una propiedad heredada del prototype.
- **Herencia estática y envío**: Reconozca el envío estático mediante el receptor subclase.
- **Sustituir prototypes**: Distinga sustituir un objeto prototype de añadir al existente.
