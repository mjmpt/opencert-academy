---
id: pcet-l-008
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-2.4
lang: es
title: Ejecute un proceso de pruebas estructurado, desde el riesgo hasta el informe
summary: Convierta una solicitud de cambio en condiciones de prueba trazables, comprobaciones ejecutables, decisiones sobre defectos y un informe
  conciso de finalización.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/unittest.html
  title: unittest, Unit testing framework
  checked: '2026-12-13'
  expect:
  - sharing of setup and shutdown code for tests
  - A test runner is a component which orchestrates the execution of tests
- url: https://docs.python.org/3/library/doctest.html
  title: doctest, Test interactive Python examples
  checked: '2026-12-13'
  expect:
  - executes those sessions to verify that they work exactly as shown
  - regression testing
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
Una biblioteca municipal está modificando su tarea de Python que importa las actualizaciones nocturnas de membresía de las sucursales. El cambio añade una regla según la cual las cuentas suspendidas no deben recibir avisos de renovación, mientras que las fechas con formato incorrecto deben notificarse para su corrección. La persona responsable de la publicación necesita pruebas de que se entendió el requisito, se ejecutaron los casos correctos, se gestionaron los fallos y la decisión de publicación podrá reconstruirse más adelante.
:::

## Lo que necesita saber

### Empiece con una base de pruebas

Un proceso de pruebas estructurado comienza con algo que se pueda comprobar. La base de pruebas puede ser un requisito, un contrato de interfaz, un diseño, un cambio de código o un riesgo operativo. Léala y resuelva las ambigüedades antes de redactar los resultados esperados. «No se debe contactar con los miembros suspendidos» requiere definir el estado de suspensión, decidir qué hacer con los registros que omiten el estado y precisar en qué punto se suprime el aviso. Una prueba no puede resolver una cuestión de política que el requisito deja abierta.

A partir de la base de pruebas, derive las condiciones de prueba. Una condición es un comportamiento o característica que debe examinarse. Para la importación de la biblioteca, las condiciones incluyen membresía activa válida, membresía suspendida, estado ausente, fecha con formato incorrecto, entrada duplicada y archivo sin registros. Seleccione datos que permitan observar cada condición. Los resultados esperados deben ser explícitos, incluido si la tarea importa un registro, lo omite, emite un mensaje de validación o produce un fallo en el lote.

A continuación, diseñe e implemente las comprobaciones. Un caso de prueba registra la preparación, la entrada, la acción, el resultado esperado y el resultado real. En Python, los métodos `unittest.TestCase` pueden comprobar entradas y salidas concretas. Cuando sea necesario, los fixtures proporcionan preparación y limpieza, por ejemplo, de un directorio de entrada temporal. Una suite de pruebas agrupa casos para una ejecución relacionada, mientras que un ejecutor de pruebas los ejecuta y comunica los resultados. Estos conceptos de los frameworks respaldan un proceso, pero no sustituyen las decisiones humanas sobre alcance, prioridad y riesgo aceptable.

### Ejecute, compare e informe

Ejecute las pruebas en un entorno controlado y conserve suficiente contexto para reproducir los fallos. Registre la revisión del código, el comando de prueba pertinente, las suposiciones sobre el entorno y el resultado. Compare el comportamiento real con el resultado esperado. Un fallo es evidencia de una discrepancia, no una prueba automática de que la implementación sea incorrecta. El resultado esperado puede estar desactualizado, el fixture puede ser inválido o el entorno puede diferir de la configuración documentada. Investigue y registre cómo se resolvió el caso, en lugar de cambiar silenciosamente la expectativa para que la ejecución dé resultados satisfactorios.

Cuando una comprobación detecte un defecto, describa su impacto, las entradas reproducibles y el resultado observado. Asigne una decisión mediante el flujo de trabajo de incidencias o publicaciones del equipo. Después de la corrección, vuelva a ejecutar la prueba fallida y las comprobaciones de regresión pertinentes. Una prueba de regresión debe conservar el comportamiento que falló anteriormente para que sea más probable detectar el mismo defecto si vuelve a aparecer. Una ejecución de pruebas satisfactoria aporta evidencia sobre las condiciones probadas; no demuestra que no existan defectos en comportamientos no probados.

### Use deliberadamente el riesgo y la cobertura

Las pruebas tienen límites. El tiempo es limitado, las combinaciones de entradas pueden ser numerosas y las pruebas funcionan con modelos del comportamiento esperado. Priorice las condiciones según su impacto y probabilidad. Un aviso de renovación incorrecto puede exponer información privada y perjudicar la confianza, por lo que el comportamiento de supresión merece comprobaciones directas. Una diferencia estética de orden en un informe interno puede tener menor prioridad. La prioridad del riesgo influye en la selección y la profundidad de las pruebas, pero un riesgo alto no hace seguro un requisito sin probar.

La cobertura puede ayudar a identificar código que no se ejecutó, pero la cobertura de ejecución no equivale a la cobertura de requisitos ni a la corrección. Una prueba puede ejecutar una línea y, aun así, comprobar el resultado equivocado. La trazabilidad vincula los requisitos o riesgos con las condiciones y los casos de prueba, y luego vincula los resultados y defectos con ellos. Esto permite detectar brechas durante la revisión y respalda una decisión de publicación justificable.

### Mantenga útil la evidencia de pruebas

La documentación debe ser lo bastante concisa para mantenerla y lo bastante específica para actuar en consecuencia. Mantenga los nombres de las pruebas alineados con el comportamiento. Separe los resultados esperados de los observados. Vincule cada fallo con su entrada, revisión y registro de defecto. Evite mantener un segundo registro manual de pruebas que contradiga la suite de pruebas ejecutable. En las comprobaciones exploratorias, registre el objetivo, los datos utilizados, las observaciones y los problemas encontrados, ya que quizá no estén representados por una prueba automatizada repetible.

El `doctest` de Python resulta útil cuando los ejemplos en docstrings o texto forman parte del comportamiento prometido. Ejecuta ejemplos interactivos y comprueba que la salida observada coincida con el resultado mostrado. Puede proporcionar protección de regresión para ejemplos de uso publicados. No sustituye de forma general las pruebas del estado de la base de datos, los límites de seguridad, la concurrencia ni todas las entradas posibles. Elija un método porque responde a la condición de prueba, no porque sea fácil de automatizar.

## Cómo funciona en la práctica

Para el cambio de membresía, primero confirme con la persona responsable del servicio si la ausencia de estado significa «no enviar» u otra regla explícita. Supongamos que la regla aprobada es que solo los miembros activos reciben avisos; se suprimen los avisos para estados suspendidos o desconocidos, y las fechas con formato incorrecto se rechazan y se incluyen en un informe de revisión. Cree una tabla compacta de condiciones y resultados e implemente casos representativos.

```python
import unittest


def should_send_notice(record: dict) -> bool:
    return record.get("status") == "active"


def parse_joined_on(value: str):
    from datetime import date
    return date.fromisoformat(value)


class TestRenewalRules(unittest.TestCase):
    def test_active_member_can_receive_notice(self):
        self.assertTrue(should_send_notice({"status": "active"}))

    def test_suspended_member_is_suppressed(self):
        self.assertFalse(should_send_notice({"status": "suspended"}))

    def test_unknown_status_is_suppressed(self):
        self.assertFalse(should_send_notice({}))

    def test_malformed_date_is_rejected(self):
        with self.assertRaises(ValueError):
            parse_joined_on("31/13/2026")


if __name__ == "__main__":
    unittest.main()
```

Este ejemplo prueba una regla de decisión acotada y el comportamiento del analizador de fechas de Python. La tarea de importación de producción aún necesita comprobaciones para leer el archivo, generar un informe de revisión e interactuar con el servicio de avisos. No deduzca que un `ValueError` genera automáticamente el informe correcto. Añada una prueba en el límite del importador que proporcione una fila incorrecta y compruebe el registro efectivamente notificado, además de una comprobación de integración controlada que verifique que un miembro cuyo aviso se suprimió nunca llegue al adaptador de notificaciones.

Una secuencia práctica para la publicación es:

1. Revise el requisito aprobado y enumere las suposiciones que requieren una decisión de la persona responsable.
2. Identifique las condiciones que implican riesgos y los resultados esperados antes de la implementación.
3. Prepare datos de prueba independientes para registros activos, suspendidos, sin estado, duplicados, vacíos y con fechas de formato incorrecto.
4. Ejecute comprobaciones unitarias específicas, luego comprobaciones de integración del importador y el adaptador y, después, la ruta de importación completa acordada.
5. Compare los resultados reales con los esperados, investigue los fallos y cree registros de defectos con detalles para reproducirlos.
6. Vuelva a ejecutar los casos corregidos y el conjunto de regresión pertinente en la versión candidata.
7. Informe la revisión, los comandos, el entorno, los resultados, las limitaciones conocidas, los riesgos sin resolver y la decisión de publicación.

### Compare los artefactos del proceso

| Artefacto | Pregunta a la que responde | Ejemplo para este cambio |
|---|---|---|
| Requisito o base de pruebas | ¿Qué comportamiento se espera? | Solo los miembros activos pueden recibir avisos |
| Condición de prueba | ¿Qué comportamiento debe examinarse? | Se suprime el aviso si falta el estado |
| Caso y datos de prueba | ¿Cómo se prueba la condición? | Un registro sin `status` no genera ningún aviso |
| Resultado y registro de defecto | ¿Qué ocurrió y qué medidas se necesitan? | El importador reenvió un estado desconocido |
| Informe de finalización | ¿Qué evidencia respalda la decisión? | Revisión candidata, ejecución de pruebas, fallos y riesgos abiertos |

### Decida cuándo la evidencia es suficiente

Un informe de finalización debe indicar el alcance en lugar de afirmar una calidad absoluta. Si una prueba sigue bloqueada, identifique el comportamiento afectado y la mitigación o la persona responsable de decidir. La decisión de publicación puede aceptar el riesgo residual, posponer la implementación o requerir otra comprobación. Conserve el razonamiento y el comando para revisarlos más adelante.

:::predict La regla aprobada de la biblioteca suprime los avisos para miembros suspendidos o desconocidos. En el registro de ejecución, el caso de estado desconocido figura como aprobado, pero el registro del adaptador muestra una llamada para esa persona. ¿Qué debe concluir la revisión del lanzamiento y qué debe solicitar a continuación?

**Respuesta:** El caso falló aunque figure como «aprobado». Conserve el registro y la revisión, corrija el dato esperado frente al real e investigue la ruta entre el importador y el adaptador antes de aceptar el lanzamiento.
:::

:::warning Errores frecuentes
- **Empezar con código de prueba antes de aclarar la regla.** Resuelva con la persona responsable los requisitos ausentes o contradictorios y luego registre el resultado esperado.
- **Tratar una ejecución satisfactoria como prueba de corrección.** Informe las condiciones ejercitadas y los límites de la evidencia.
- **Cambiar un resultado esperado después de un fallo sin revisión.** Confirme si cambió el requisito o la implementación y conserve la decisión.
- **Registrar solo si se aprobó o falló.** Incluya la revisión, el alcance, el comando, el entorno y las referencias a los fallos necesarias para reproducir el resultado.
- **Contar las líneas ejecutadas como cobertura de requisitos.** Asocie las pruebas con los comportamientos y riesgos y use la cobertura de código solo como diagnóstico independiente.
- **Incluir registros personales reales en los fixtures de prueba.** Use datos sintéticos, salvo que un proceso controlado requiera explícitamente lo contrario.
:::

:::exam-lens Enfoque del examen
- Avance desde los requisitos y riesgos hasta las condiciones, los casos, la ejecución, la evaluación y los informes.
- Distinga los resultados esperados de los observados e investigue las discrepancias.
- Explique cómo las nuevas pruebas del defecto y las pruebas de regresión respaldan una compilación modificada.
- Use la trazabilidad y la cobertura como ayuda y reconozca sus límites.
- Seleccione `unittest` o `doctest` según el comportamiento que necesite evidenciar.
:::

## Resumen

- Un proceso de pruebas convierte una base de pruebas en condiciones, casos, ejecución, evaluación e informe.
- Los resultados esperados claros dependen de resolver los requisitos ambiguos antes de la ejecución.
- Un ejecutor de pruebas comunica los resultados, mientras que las personas priorizan los riesgos y deciden qué evidencia es adecuada.
- Las nuevas pruebas del defecto comprueban una corrección; las pruebas de regresión buscan efectos no deseados en comportamientos existentes.
- La cobertura y los resultados satisfactorios respaldan una decisión, pero no permiten establecer que no haya defectos.
- Los registros útiles vinculan el requisito, la revisión, los datos de prueba, el resultado y la resolución de cualquier defecto.
