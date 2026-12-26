---
id: pcet-l-019
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-4.3
lang: es
title: Trace el comportamiento de las pruebas con registros estructurados
summary: Configure los registradores y capture contexto útil de ejecución mientras mantiene controlada la salida de las pruebas.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/logging.html
  title: logging, Logging facility for Python
  checked: '2026-12-13'
  expect:
  - flexible event logging system
  - all Python modules can participate in logging
  - The root logger is created with level WARNING
- url: https://pythoninstitute.org/pcet-exam-syllabus
  title: PCET-30-01 Exam Syllabus
  checked: '2026-12-13'
  expect:
  - Understand and Apply Logging for Debugging and Testing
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
Un equipo regional de soporte tiene un trabajo de Python que reintenta las actualizaciones de inventario fallidas. Una prueba nocturna solo informa que una actualización falló, por lo que el ingeniero de guardia no puede determinar si el trabajo seleccionó el registro incorrecto, reintentó demasiadas veces o recibió un tiempo de espera agotado. El equipo necesita eventos de diagnóstico útiles sin imprimir secretos ni inundar las ejecuciones normales.
:::

## Lo que necesita saber

### Un registro de log es un evento con contexto

El paquete de Python `logging` permite que los módulos de una aplicación creen registros con distintos niveles de gravedad y los envíen a destinos configurados. Un registro suele incluir un nivel de gravedad, el nombre del registrador, un mensaje y la hora. Los campos contextuales adicionales pueden identificar una tarea o un registro. Esto proporciona al operador una cronología que puede comparar con las aserciones de las pruebas y las respuestas de servicios externos.

El registro de eventos y `print()` responden a necesidades distintas. `print()` escribe texto inmediatamente en un flujo y deja el filtrado y el enrutamiento a cargo de quien lo invoca. Los registros de log pasan por niveles, controladores y formateadores. Un controlador decide adónde van los registros aceptados, por ejemplo, a una consola o a un archivo. Un formateador controla la presentación. Un filtro puede decidir además qué registros acepta un controlador. Separar estas funciones permite que una ejecución de prueba muestre advertencias mientras una ejecución de diagnóstico captura eventos detallados.

### Use los registradores con nombre y los niveles deliberadamente

Cree un registrador de módulo con `logging.getLogger(__name__)`. Los nombres de los módulos forman una jerarquía, por lo que una aplicación puede configurar un registrador principal o el registrador raíz mientras los módulos siguen identificando su origen. Las llamadas repetidas con el mismo nombre de registrador devuelven el mismo objeto de registrador. Evite crear instancias de registrador directamente.

Los niveles convencionales son `DEBUG`, `INFO`, `WARNING`, `ERROR` y `CRITICAL`, de menor a mayor gravedad. El umbral de un registrador filtra los registros inferiores a su nivel efectivo. Un controlador también puede tener su propio umbral, por lo que un registro debe superar ambos controles pertinentes. De forma predeterminada, el registrador raíz comienza en `WARNING`; por lo tanto, es posible que un `logger.info()` sin configuración no sea visible hasta que se reduzca el umbral.

Elija un nivel según su significado operativo. `DEBUG` se usa para detalles útiles durante el diagnóstico. `INFO` registra hitos normales. `WARNING` señala una condición inesperada que no detuvo la operación. `ERROR` indica una operación fallida. `CRITICAL` representa un fallo grave que puede requerir atención inmediata. Son convenciones, por lo que el equipo debe usarlas de manera coherente en vez de tratarlas como acciones automáticas.

### Comprenda los controladores y la propagación

Los registradores crean registros; los controladores los emiten. Un registrador sin un controlador propio puede pasar registros a los registradores antecesores cuando la propagación está habilitada. Este comportamiento jerárquico es útil para las bibliotecas: pueden emitir registros sin decidir si una aplicación los escribe en un archivo, una consola o un servicio. Las aplicaciones suelen configurar el registro en el punto de entrada.

Asociar controladores tanto a un registrador secundario como a uno antecesor puede causar una salida duplicada, porque el registro se gestiona en cada punto de la ruta de propagación. Si aparece duplicación, inspeccione la ubicación de los controladores y el ajuste `propagate` antes de suprimir mensajes. Establecer la propagación en false impide que un registro secundario llegue a los controladores antecesores, lo cual solo es apropiado cuando el registrador secundario tiene un destino separado intencionalmente.

### Pruebe el comportamiento observable del registro

Las pruebas deben verificar un comportamiento significativo, no cada elección incidental de redacción. `unittest` de Python proporciona `assertLogs()` para capturar registros en un registrador determinado y con un nivel mínimo. Una prueba puede comprobar que se emite un error cuando se rechaza una actualización, mientras que la implementación sigue teniendo libertad para modificar frases inocuas del mensaje. Para una prueba que requiera texto exacto o controladores personalizados, asocie un controlador controlado y elimínelo durante la limpieza.

Las pruebas deben aislar la configuración del registro. El estado del registrador raíz se comparte dentro de un proceso, por lo que modificarlo en una prueba puede afectar a otra. Prefiera un registrador con nombre, funciones auxiliares de captura con alcance limitado y limpieza. Evite modificar la configuración global durante la importación. Un módulo debe crear su registrador cuando se importe, mientras que el punto de entrada ejecutable configura los destinos y los umbrales.

### Mantenga los registros de diagnóstico seguros y útiles

Incluya identificadores estables y puntos de decisión, como un ID de solicitud, el número de reintento o el resultado. No registre contraseñas, tokens de acceso, claves privadas ni cargas útiles sensibles completas. Cuando un valor pueda contener datos de usuario, registre un identificador limitado o una versión redactada. Un mensaje de log debe responder qué estaba haciendo el programa y qué sucedió, sin repetir ningún secreto.

No use el registro como sustituto de las aserciones. Una aserción verifica una condición esperada y hace que una prueba falle cuando es falsa. Un registro de log guarda un evento para examinarlo más adelante. Una prueba puede verificar tanto el resultado devuelto como capturar una advertencia cuando se activa una ruta de reintento. Esto hace que el fallo sea determinista y conserva el contexto de diagnóstico.

## Cómo funciona en la práctica

El actualizador de inventario recibe un cliente y registra las decisiones de reintento. El cliente puede ser un doble de prueba sencillo, de modo que la prueba ejercite el código de decisión real sin llamar a un punto de conexión de producción.

```python
import logging

logger = logging.getLogger(__name__)

def update_inventory(client, item_id, attempts=2):
    for attempt in range(1, attempts + 1):
        try:
            client.update(item_id)
            logger.info("inventory update completed", extra={"item_id": item_id})
            return True
        except TimeoutError:
            logger.warning(
                "inventory update timed out",
                extra={"item_id": item_id, "attempt": attempt},
            )
    return False
```

Esta función no configura el registro global. Quien la llama decide adónde van los registros. El mapeo `extra` adjunta atributos al registro, que un formateador personalizado puede incluir. Un formateador que haga referencia a campos personalizados debe asegurarse de que esos campos existan en todos los registros que formatee. En una aplicación más grande, un filtro o un adaptador puede proporcionar contexto coherente.

La prueba siguiente verifica el resultado fallido y captura la advertencia. Ejecútela con Python 3 mediante `python3 -m unittest`.

```python
import logging
import unittest
from updater import update_inventory

class TimeoutClient:
    def update(self, item_id):
        raise TimeoutError("temporary failure")

class UpdateTests(unittest.TestCase):
    def test_timeout_is_reported_for_each_attempt(self):
        with self.assertLogs("updater", level="WARNING") as captured:
            result = update_inventory(TimeoutClient(), "SKU-42", attempts=2)

        self.assertFalse(result)
        self.assertEqual(len(captured.records), 2)
        self.assertEqual(captured.records[0].attempt, 1)
        self.assertEqual(captured.records[1].item_id, "SKU-42")
```

`assertLogs()` captura registros en el registrador con nombre o sus descendientes y comprueba el nivel mínimo solicitado. Las aserciones usan atributos del registro para el contexto estructurado, en vez de depender de la puntuación del texto formateado. El doble de prueba siempre genera una excepción, lo que hace repetible la ruta de reintento. Una segunda prueba debe cubrir una actualización exitosa y confirmar que la función devuelve true.

| Necesidad | Elección de registro | Evidencia de la prueba |
|---|---|---|
| Diagnosticar una rama localmente | Registro `DEBUG` con contexto de decisión | Capturar el registro esperado cuando se toma esa rama |
| Registrar un hito normal | Registro `INFO` | Verificar el resultado de la operación; capturarlo solo si la emisión importa |
| Informar de un tiempo de espera agotado recuperable | Registro `WARNING` | Verificar el número de reintentos y el contexto de la advertencia |
| Informar de una operación fallida | Registro `ERROR` | Verificar el resultado fallido y el registro de diagnóstico pertinente |

### Diagnóstico resuelto: dos registros de advertencia conservan el contexto de reintento

Un actualizador de inventario agota el tiempo de espera dos veces para el artículo saneado `SKU-42` y después devuelve `False`. La función registra una advertencia en cada intento con `item_id` y un valor `attempt` que empieza en uno. Una prueba con `assertLogs('updater', level='WARNING')` captura dos registros, confirma que ambos campos están presentes y verifica que el resultado final sea false. Esto comprueba el comportamiento observable del registro sin configurar un controlador global ni imprimir datos secretos. Si no aparecen registros, inspeccione el nombre del logger, el nivel y la ruta de propagación. Si aparecen los intentos pero falta el identificador, revise el mapeo `extra` y los supuestos del formateador. Un registro útil del incidente puede indicar que hubo dos reintentos para el artículo sintético sin almacenar credenciales ni datos de clientes.

:::predict El actualizador devuelve `False` tras dos tiempos de espera agotados para `SKU-42`, pero la prueba no captura registros del logger `updater` en nivel WARNING. ¿Qué configuración y evidencia de llamada se deben comprobar primero?
Compruebe que la función registre mediante el logger `updater` en nivel WARNING, que la llamada realice dos intentos y que la configuración del controlador y de propagación permita la captura. Después verifique `item_id` y `attempt` en cada registro. No resuelva un problema de captura de pruebas registrando contenido sensible.
:::

:::warning Errores comunes
- Llamar a `logging.info()` y esperar una salida con el umbral raíz predeterminado. Configure la aplicación o capture el registrador y el nivel previstos en la prueba.
- Añadir un controlador a cada registrador de módulo. Use registradores con nombre a nivel de módulo y una configuración centralizada en la aplicación para evitar registros duplicados.
- Probar únicamente la cadena del mensaje representado. Verifique el nivel del evento y los campos útiles del registro cuando formen parte del comportamiento bajo prueba.
- Cambiar el registrador raíz en la configuración de la prueba sin restaurarlo. Limite el alcance de la captura o registre una tarea de limpieza para mantener la independencia de las demás pruebas.
- Registrar objetos de solicitud completos para facilitar la reproducción de fallos. Registre un identificador seguro y redacte los campos sensibles.
- Tratar una advertencia como prueba de que la operación falló. Verifique por separado el valor devuelto o la excepción, porque el registro no controla el flujo del programa.
:::

:::exam-lens Enfoque del examen
- Seleccionar un nivel de gravedad que corresponda a la importancia operativa del evento.
- Distinguir la creación de registradores, la gestión de registros, el formateo y el filtrado.
- Explicar por qué los registros pueden propagarse y por qué los controladores en varios niveles pueden duplicar la salida.
- Usar una captura de prueba con alcance limitado para comprobar que una ruta de código emite un evento de diagnóstico.
- Mantener útil el contexto de los registros y excluir credenciales y cargas útiles sensibles.
:::

## Resumen

- Los registradores con nombre identifican el módulo que emitió un registro.
- Los niveles filtran eventos por gravedad, y el registrador raíz tiene `WARNING` de forma predeterminada.
- Los controladores enrutan los registros y los formateadores controlan su presentación.
- La propagación permite una configuración centralizada, pero puede generar una salida duplicada si se repiten los controladores.
- Las pruebas pueden capturar registros y, por separado, verificar el resultado del programa.
- El contexto de diagnóstico debe ayudar al operador y evitar exponer secretos.
