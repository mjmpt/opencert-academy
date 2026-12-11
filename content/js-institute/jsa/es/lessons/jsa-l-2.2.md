---
id: jsa-l-2.2
exam: jsa
lang: es
title: "Herencia con extends, super y constructores derivados"
summary: "Extienda clases base, inicialice campos derivados en el orden correcto con super y sustituya métodos reutilizando el comportamiento del padre."
---

## Escenario

Una jerarquía de vehículos empieza con una base que guarda un modelo y un método start. Una subclase eléctrica añade battery y sustituye start con un mensaje más silencioso. El primer borrador fija battery antes de super y lanza error, porque this en la derivada no existe hasta que el padre devuelve. Un segundo borrador sustituye start sin llamar al padre y pierde su preparación. El ticket exige una derivada que se inicialice en orden legal y componga el comportamiento del padre.

## Lo que necesita saber

### Ideas centrales

**Extender una clase**: Extends vincula la cadena de prototypes de la derivada con la del padre, y las instancias heredan métodos y estáticos del padre. La derivada sigue siendo función constructora bajo las reglas de new. La herencia extiende la búsqueda en lugar de copiar miembros del padre a la subclase. Describa extends como vínculo de cadena de prototype entre clases.

**Llamadas a super en el constructor**: En una derivada, this no puede usarse antes de que super() complete, porque el padre establece la superficie de la instancia. Super(argumentos) ejecuta el constructor padre con el contexto nuevo y devuelve la instancia para la inicialización derivada. Omitir super en una derivada que devuelve this produce un ReferenceError. Llame a super antes de tocar this en todo constructor derivado.

**Orden de inicialización de campos**: Los campos derivados se instalan tras el retorno de super, en orden de declaración, y pueden sobrescribir valores del padre. Los campos base se instalan al principio de la construcción base. El orden combina así el momento del padre con la posición de declaración. Trace campos base, constructor padre, retorno de super y luego campos derivados.

### Cómo encajan las piezas

**Sustitución de métodos**: Un método derivado con el nombre de un método del padre lo oculta para instancias de la subclase por búsqueda normal. La versión del padre sigue alcanzable mediante super.method() dentro del método derivado. Sustituir sin super es legal si el comportamiento del padre se reemplaza a propósito, pero la preparación puede perderse en silencio. Sustituya por nombre y reutilice el comportamiento del padre mediante llamadas a super.

**Acceso a propiedades con super**: Super también alcanza propiedades del prototype padre y sus accesores desde métodos y accesores derivados. Da una vía deliberada hacia arriba, distinta de this, que permanece con el receptor real. Importa cuando un método del padre se toma prestado en varios receptores. Use super para alcanzar el miembro del padre mientras this sigue siendo el receptor.

**Construcción sin constructores explícitos**: Una derivada sin constructor explícito llama implícitamente a super con todos los argumentos recibidos. Una base sin él no asigna nada. Un constructor explícito que nunca llama a super en una derivada hace fallar la construcción, así que el predeterminado debe reconocerse, no tratarse como código ausente. Indique el reenvío del constructor predeterminado en derivadas.

| Fase | Se ejecuta | this usable |
|---|---|---|
| Campos base | al principio de la construcción base | tras crear la superficie base |
| Constructor padre | durante la llamada a super | dentro del código padre |
| Campos derivados | tras el retorno de super | sí |
| Resto del constructor derivado | tras el retorno de super | sí |

### Comprobar su comprensión

Escriba en papel la línea temporal del vehículo antes de ejecutarlo. Marque campos base, asignación del padre, retorno de super, campos derivados y asignaciones restantes como cinco pasos ordenados. Cambie un elemento cada vez, como quitar el parámetro battery para que sobreviva el campo, y prediga antes de repetir. Un segundo ejercicio llama a super.start() y sustituye la sustitución por un retorno simple, observando qué preparación desaparece. Ese contraste enseña composición deliberada frente a pérdida accidental, y la línea temporal se generaliza a jerarquías profundas.

Mantenga el hábito de llevar un cuaderno breve de laboratorio: registre el fragmento, el valor predicho, el valor real y una frase que nombre la regla que explique cualquier diferencia. Ese hábito convierte una salida sorprendente en una regla con nombre, la habilidad exacta que miden las preguntas de escenario. Revise las diferencias al día siguiente con un fragmento nuevo construido solo desde la regla, para que esta se recuerde en lugar de solo reconocerse en la página.

## Cómo funciona en la práctica

El constructor derivado llama primero a super, asigna después battery y sustituye al inicializador de campo, y la sustitución de start compone el resultado del padre mediante una llamada a super.

```js
class Vehicle {
  constructor(model) { this.model = model; }
  start() { return this.model + " ready"; }
}
class Electric extends Vehicle {
  battery = 80;
  constructor(model, battery) {
    super(model);
    this.battery = battery;
  }
  start() { return super.start() + " quiet"; }
}
const car = new Electric("Volt", 95);
console.log(car.start(), car.battery);
```

Start devuelve Volt ready quiet, porque el método derivado recibe la cadena del padre mediante super.start() y añade su texto. Battery devuelve 95: la asignación tras super sobrescribió el 80 del inicializador que corrió al volver super. Tocar this antes de super lanzaría error, porque la superficie derivada aún no existe. El examen dispone trampas: campo antes de super, sustitución sin reutilizar a super y predeterminados que reenvían argumentos. Trazar las fases responde cada trampa por momento, no por consignas memorizadas.

## Errores comunes

- **Tocar this antes de super en un constructor derivado.** La derivada está en zona muerta hasta que el padre devuelve.
- **Olvidar super en un constructor derivado explícito.** La construcción lanza error, salvo retorno válido de objeto.
- **Sustituir sin pensar en los pasos perdidos del padre.** El reemplazo elimina en silencio la preparación base sin super.
- **Suponer que los campos derivados corren antes de la construcción del padre.** Se instalan tras super, y pueden sobrescribir valores del padre.
- **Confundir this con super.** This es el receptor; super alcanza el miembro del padre en ese receptor.

## Enfoque del examen

- Ordene campos y sentencias del constructor entre base y derivadas.
- Indique por qué this no existe antes de super en una derivada.
- Reutilice un método del padre mediante super mientras lo sustituye en una subclase.
- Describa el reenvío de argumentos del predeterminado en derivadas.

## Resumen

- **Extender una clase**: Describa extends como un vínculo de cadena de prototype entre clases.
- **Llamadas a super en el constructor**: Llame a super antes de tocar this en todo constructor derivado.
- **Orden de inicialización de campos**: Trace campos base, constructor padre, retorno de super y luego campos derivados.
- **Sustitución de métodos**: Sustituya por nombre y reutilice al padre mediante llamadas a super.
- **Acceso a propiedades con super**: Use super para alcanzar el miembro del padre mientras this sigue siendo el receptor.
- **Construcción sin constructores explícitos**: Indique el reenvío del constructor predeterminado en derivadas.
