---
id: pcet-l-017
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-4.1
lang: es
title: Depuración de un programa Python con pdb
summary: Siga un fallo reproducible mediante puntos de interrupción, marcos de pila y valores locales con Python pdb.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/pdb.html
  title: pdb, The Python Debugger (Python documentation)
  checked: '2026-12-13'
  expect:
  - interactive source code debugger
  - inspection of stack frames
- url: https://docs.python.org/3/library/traceback.html
  title: traceback, Print or retrieve a stack traceback (Python documentation)
  checked: '2026-12-13'
  expect:
  - extract, format and print stack traces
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
Una pequeña empresa de logística implementa un servicio Python que calcula la fecha de despacho de cada entrega. Un cliente informa que un envío programado justo antes de la medianoche aparece con un día de retraso en el panel de la mañana. Los datos de prueba pasan de forma aislada, por lo que el ingeniero de soporte necesita reproducir la entrada, localizar el primer valor incorrecto y conservar un registro de diagnóstico seguro sin modificar los datos de producción.
:::

## Lo que necesita saber

### La depuración comienza con un fallo observable

Un depurador le ayuda a inspeccionar la ejecución de un programa mientras se ejecuta. Puede detenerse en una línea elegida, examinar variables locales, seguir llamadas y avanzar por las instrucciones. El módulo estándar `pdb` de Python proporciona este depurador interactivo de código fuente. La depuración es un método de investigación, no una prueba de que la corrección sea adecuada. Después de identificar una causa, añada o actualice una prueba automatizada que reproduzca el comportamiento informado.

Comience con pruebas. Registre la entrada, el resultado esperado, el resultado real, la versión del programa y la configuración pertinente del entorno. Reduzca el caso sin perder el fallo. Si el informe depende de una zona horaria, una marca de tiempo límite o un registro específico, conserve esa condición en un accesorio de prueba saneado. Evite copiar secretos de clientes en el historial local del shell o en un ticket compartido. Un caso reproducible más pequeño facilita comprender el seguimiento de valores.

### Siga el valor a través de los marcos

Un marco de pila representa un punto de una llamada a función. Sus nombres locales muestran las entradas y los valores intermedios actuales de la función. La pila de llamadas explica cómo llegó la ejecución a ese punto. Un rastreo de pila de una excepción proporciona un registro estático de la ruta de llamada y de la línea que falló. `pdb` añade inspección interactiva en un punto seleccionado o después de una excepción no controlada.

Use un punto de interrupción cerca del límite donde divergen el comportamiento esperado y el real. Avance por unas pocas instrucciones, inspeccione los valores antes y después de las transformaciones y compárelos con el contrato de datos. El comando `next` avanza sin entrar en una función llamada. `step` entra en ella. `where` muestra la pila, mientras que `up` y `down` permiten moverse entre marcos. `p expression` evalúa una expresión en el marco seleccionado. Estos comandos responden preguntas concretas; avanzar repetidamente por código no relacionado añade ruido.

Un depurador puede ejecutar expresiones en el marco activo. Esto resulta útil para inspeccionar, pero los comandos pueden llamar funciones o modificar objetos. Trate el proceso como código de aplicación activo. Use un entorno local desechable y copias de solo lectura de los registros de producción. No se conecte sin cuidado a un servicio activo ni evalúe una expresión que escriba en una base de datos, envíe un mensaje o active una solicitud externa.

### Puntos de interrupción y modos de inicio

Para una detención local temporal, inserte `breakpoint()` en la línea sospechosa o ejecute el script bajo el depurador con `python -m pdb path/to/script.py`. Un punto de interrupción en el código fuente es fácil de entender, pero no debe confirmarse por accidente. El comando de módulo evita modificar el código fuente e inicia el programa bajo el control del depurador. El módulo `pdb` también admite `pdb.pm()` después de una excepción en una sesión interactiva, lo que permite inspeccionar el último rastreo de pila.

Un punto de interrupción puede ser condicional cuando un bucle procesa muchos registros. Por ejemplo, deténgase solo cuando el identificador de entrega coincida con el caso saneado. Prefiera una condición que no altere el estado. Si la ejecución se detiene con demasiada frecuencia, desactive o borre el punto de interrupción después de recopilar las pruebas necesarias. Mantenga los pasos de diagnóstico reproducibles en el registro del incidente: comando, identificador del accesorio de prueba, ubicación del punto de interrupción, valores observados y revisión del código.

### Elija la herramienta de diagnóstico adecuada

Un rastreo de pila suele bastar cuando una excepción ya identifica el fallo. El registro es mejor para el comportamiento que ocurre en un servicio donde no se dispone de una consola interactiva. Una prueba unitaria es mejor para la verificación repetible. Un depurador resulta más útil cuando necesita inspeccionar una secuencia de valores que el registro actual no recoge. Las herramientas se complementan: los registros revelan cuándo y dónde, una prueba mínima conserva el caso y el depurador expone la transición de estado oculta.

| Método | Mejor uso | Limitación |
| --- | --- | --- |
| Rastreo de pila | Localizar una excepción y su ruta de llamada | Muestra solo el contexto capturado |
| Registro estructurado | Observar el comportamiento implementado a lo largo del tiempo | Requiere que se hayan registrado campos útiles |
| `pdb` | Inspeccionar la ejecución local activa y los marcos | Es interactivo y puede cambiar el estado |
| Prueba de regresión | Volver a comprobar la corrección en cada ejecución | Debe representar con precisión las condiciones del fallo |

## Cómo funciona en la práctica

El ingeniero de soporte reproduce el fallo con una marca de tiempo saneada e inicia la función del servicio bajo `pdb`. Este pequeño ejemplo hace visible la condición límite. Usa código de la biblioteca estándar y se puede ejecutar con Python 3.

```python
from datetime import datetime, timedelta, timezone


def dispatch_day(created_at, cutoff_hour=23):
    local_time = created_at.astimezone(timezone.utc)
    if local_time.hour >= cutoff_hour:
        return (local_time + timedelta(days=1)).date()
    return local_time.date()


sample = datetime(2026, 12, 12, 23, 40, tzinfo=timezone.utc)
breakpoint()
print(dispatch_day(sample))
```

Ejecute el archivo con `python -m pdb dispatch.py`. En la consola, use `where` para confirmar el marco actual y luego `p sample` para inspeccionar la marca de tiempo. Use `step` para entrar en `dispatch_day`, inspeccione `created_at` y `local_time` y use `next` para evaluar la condición. La comparación revela si la regla de corte o el incremento de fecha produce el día inesperado. El ejemplo es intencionalmente sencillo. Un servicio real también debe definir su zona horaria empresarial y cómo se gestionan los cambios al horario de verano. No deduzca esos requisitos a partir de una prueba que solo usa UTC.

Una investigación útil registra el primer valor incorrecto, no solo la cadena final del panel. Si `local_time` ya es incorrecto, inspeccione el análisis sintáctico y la conversión de zona horaria. Si es correcto, pero la fecha devuelta es incorrecta, inspeccione la política de corte. Si la función devuelve la fecha esperada, pero la página muestra otra cosa, siga el valor hasta la serialización o el formato de visualización. Así se divide la ruta en límites comprobables y se evita aplicar una corrección especulativa en la capa equivocada.

Después de localizar un defecto, elimine el punto de interrupción temporal y escriba una prueba de regresión con la entrada saneada y la expectativa empresarial acordada. Ejecute esa prueba y luego el conjunto pertinente. Una observación del depurador no es una protección permanente. Si no puede reproducir el informe localmente, recopile contexto adicional seguro mediante el registro aprobado y reproduzca el caso con un accesorio representativo, en lugar de conectar una consola a producción.

### Diagnóstico resuelto: el primer valor incorrecto aparece antes de la fecha final

Un informe de despacho muestra un día de entrega incorrecto para una marca de tiempo saneada cerca del límite de las 23:00 UTC. La función convierte `created_at` a UTC, compara la hora y puede sumar un día. Inspeccione primero la entrada y luego avance por `local_time`, la condición del límite y la fecha devuelta. Si la marca de tiempo ya tiene un desplazamiento inesperado, investigue el análisis o los datos de origen. Si `local_time` es correcto pero se toma la rama equivocada, compare el código con la política de despacho. Si la función devuelve la fecha esperada pero el informe difiere, siga el valor hasta la serialización o la presentación. Registre el primer punto donde el estado real diverge de lo esperado. Así, la siguiente prueba de regresión tendrá una entrada y un contrato precisos en lugar de un parche especulativo.

:::predict Una marca de tiempo saneada es `2026-12-12 23:40 UTC` y la regla de despacho avanza la fecha a partir de las 23:00 UTC, inclusive. El panel muestra el 12 de diciembre. ¿Qué valores se deben inspeccionar primero en el depurador?
Inspeccione `created_at` ya analizado, `local_time` convertido a UTC, la comparación con la hora límite 23 y la fecha devuelta. Con la regla indicada, la fecha esperada es el 13 de diciembre. Si la función devuelve esa fecha, siga después la serialización o la presentación en vez de cambiar el cálculo del límite.
:::

:::warning Errores comunes
- **Avanzar sin una pregunta concreta.** Indique qué valor o rama está comprobando antes de usar `step` o `next`.
- **Leer solo la última línea del rastreo de pila.** Inspeccione la ruta de llamada circundante para encontrar dónde entraron por primera vez datos no válidos en el cálculo.
- **Tratar el depurador como si fuera de solo lectura.** Las expresiones pueden llamar funciones que modifican el estado, así que use un proceso desechable y datos saneados.
- **Dejar `breakpoint()` en una ruta implementada.** Busque en el cambio antes de revisarlo y elimine las detenciones temporales.
- **Suponer que el entorno local coincide con producción.** Registre la versión de Python, la zona horaria, la configuración y la revisión; luego reproduzca de forma segura la configuración pertinente.
- **Cerrar el incidente sin una prueba de regresión.** Codifique el caso límite descubierto para que una edición posterior no restablezca el defecto de manera silenciosa.
:::

:::exam-lens Enfoque del examen
- Seleccione `pdb` cuando necesite una inspección interactiva línea por línea.
- Use los marcos de pila y los valores locales para seguir un fallo a través de las llamadas.
- Distinga entre entrar en una función y avanzar sin entrar en ella.
- Use un rastreo de pila para consultar el contexto registrado de una excepción y una prueba para una verificación repetible.
:::

## Resumen

- Un depurador inspecciona un programa en ejecución en puntos seleccionados.
- `pdb` permite establecer puntos de interrupción, avanzar por el código fuente, inspeccionar marcos y evaluar expresiones.
- Comience con una reproducción mínima y saneada y una pregunta de diagnóstico concreta.
- Los comandos del depurador pueden afectar al proceso, así que evite conectarse sin cuidado a producción.
- Convierta el diagnóstico en una prueba de regresión y elimine los puntos de interrupción temporales.
