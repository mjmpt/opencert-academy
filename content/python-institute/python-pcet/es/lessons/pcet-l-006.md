---
id: pcet-l-006
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-2.2
lang: es
title: Elegir el nivel de pruebas adecuado
summary: Distinga las pruebas unitarias, de integración, del sistema y de aceptación por su alcance, dependencias y responsable de la decisión.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/unittest.html
  title: unittest, Unit testing framework
  checked: '2026-12-13'
  expect:
  - A test case is the individual unit of testing
  - A test suite is a collection of test cases
- url: https://docs.python.org/3/library/doctest.html
  title: doctest, Test interactive Python examples
  checked: '2026-12-13'
  expect:
  - To perform regression testing
  - This won’t display anything unless an example fails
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
Una clínica regional reemplaza un pequeño servicio de recordatorios de citas escrito en Python. El desarrollador ha probado la función que da formato a un recordatorio, pero el servicio también lee citas de una base de datos, envía mensajes mediante un proveedor externo y debe ajustarse a un flujo de trabajo de la clínica acordado con el personal de recepción. El coordinador de la versión necesita saber qué comprobaciones corresponden a cada nivel de pruebas y por qué una prueba satisfactoria de la función por sí sola no puede autorizar la implementación.
:::

## Lo que necesita saber

### Nivel unitario

Las pruebas unitarias comprueban una parte pequeña y aislada de un programa, como una función o un método. Una prueba unitaria ofrece comentarios rápidos sobre una regla específica y ayuda a identificar el origen de un fallo. La unidad puede ser una sola función o un componente pequeño y cohesivo, según el diseño. El aislamiento es importante: si una prueba depende de una base de datos activa o de un proveedor de mensajería, el fallo puede deberse a esa dependencia y no a la lógica propia de la unidad.

Una `unittest.TestCase` de Python representa un caso de prueba y proporciona métodos de aserción. Por convención, los métodos de prueba comienzan con `test`. Un fixture puede preparar y limpiar recursos. En este nivel, use valores ordinarios en memoria o sustitutos controlados cuando corresponda. Una prueba unitaria del formato puede verificar la cadena exacta para una fecha y el nombre de un paciente sin abrir una conexión de red.

### Nivel de integración

Las pruebas de integración comprueban las interacciones entre componentes, servicios o sistemas. Pueden revelar supuestos incompatibles en los límites, como que una base de datos devuelva una marca de tiempo con zona horaria cuando la aplicación espera un valor sin zona horaria. Una prueba de integración debe ejercitar la interfaz real entre las partes seleccionadas. El alcance puede incluir dos módulos, un servicio con su base de datos o una aplicación y un sistema externo, según el objetivo.

Las comprobaciones de integración suelen ser más lentas y requieren más preparación que las pruebas unitarias aisladas. Deben conocerse el entorno y las dependencias. Una prueba que afirma comprobar la integración con una base de datos no debe sustituir silenciosamente la base por un objeto en memoria cuyo comportamiento sea distinto. En cambio, probar un proveedor externo puede ser costoso o inseguro, por lo que un entorno de pruebas documentado o un endpoint de prueba pueden ser adecuados si se entiende su comportamiento.

### Niveles de sistema y de aceptación

Las pruebas del sistema evalúan el sistema integrado en su conjunto frente a los requisitos especificados. Pueden abarcar flujos de trabajo completos, configuración, interfaces, gestión de errores y comportamiento operativo en un entorno representativo. Una prueba del sistema para los recordatorios podría comenzar con una cita que cumpla los requisitos y confirmar que el servicio crea el mensaje saliente correcto y registra un intento de entrega.

Las pruebas de aceptación evalúan si el sistema satisface las necesidades de los usuarios, las necesidades empresariales o las condiciones contractuales, y si resulta adecuado para el uso previsto. El personal de recepción de la clínica o un representante autorizado puede validar si los plazos, la redacción de los mensajes y la gestión de excepciones se ajustan al flujo de trabajo acordado. Los criterios de aceptación deben definirse antes de la prueba. Una prueba técnica del sistema puede aprobarse mientras una parte interesada del negocio rechaza una redacción poco clara o un flujo de trabajo inadecuado.

Los nombres son útiles, pero los equipos pueden establecer los límites de distintas maneras. La forma fiable de clasificar una prueba es indicar su objetivo, alcance, dependencias y autoridad de aceptación. «Prueba de integración» debe significar algo más que «una prueba que, por casualidad, llama a dos funciones». El registro de la prueba debe dejar explícito su límite.

### Relación entre los niveles y las evidencias de prueba

Los niveles se complementan. Las pruebas unitarias detectan errores de lógica local. Las pruebas de integración comprueban conexiones importantes. Las pruebas del sistema ejercitan el comportamiento de extremo a extremo en un entorno controlado. Las pruebas de aceptación permiten que los usuarios previstos decidan si el producto satisface las necesidades acordadas. Ningún nivel sustituye a los demás, porque cada uno observa un límite o una decisión distinta.

La documentación de las pruebas ayuda a la siguiente persona a entender qué se comprobó. Registre el objetivo de la prueba, las condiciones previas, los datos, los pasos o el punto de entrada de la automatización, el resultado esperado, el resultado real, el entorno y el estado. En las pruebas automatizadas, el código y la salida del ejecutor pueden aportar gran parte de estas evidencias. `unittest` de Python admite conjuntos que agrupan casos de prueba y ejecutores que coordinan la ejecución e informan de los resultados. `doctest` resulta útil cuando los ejemplos de la documentación deben seguir siendo ejecutables, pero que un ejemplo de documentación se ejecute correctamente no valida el flujo de trabajo completo del servicio.

Una prueba de regresión repite una comprobación después de un cambio para identificar efectos no deseados. Las pruebas de regresión pueden realizarse en cualquier nivel. Una prueba unitaria de regresión puede ser rápida y precisa; una prueba de regresión de extremo a extremo puede ofrecer evidencias amplias, pero tardar más y tener más puntos de fallo. Seleccione un conjunto equilibrado según las consecuencias de un fallo y el costo de ejecutar y mantener cada prueba.

## Cómo funciona en la práctica

El equipo de la clínica primero escribe una pequeña prueba unitaria del formato y la comprueba sin dependencias externas. Después prueba la asignación de datos de la base de datos y el adaptador de mensajería en sus respectivos límites. Por último, ejecuta un flujo de trabajo en un entorno representativo y pide al personal de recepción que evalúe el resultado según los criterios aprobados.

```python
import unittest
from datetime import date


def reminder_text(patient_name, appointment_day):
    return f"Hello {patient_name}, your appointment is on {appointment_day:%Y-%m-%d}."


class ReminderTextTests(unittest.TestCase):
    def test_formats_date_and_name(self):
        actual = reminder_text("Ari", date(2026, 12, 20))
        self.assertEqual(actual, "Hello Ari, your appointment is on 2026-12-20.")


if __name__ == "__main__":
    unittest.main()
```

Esta comprobación unitaria se centra en una función y no depende de una base de datos, un reloj ni una red. Su alcance es deliberadamente reducido. No demuestra que la consulta a la base de datos seleccione la cita correcta, que un proveedor acepte la carga útil ni que el personal apruebe la redacción. Esas son afirmaciones distintas y requieren evidencias diferentes.

En el límite de integración, el equipo puede ejecutar el adaptador con una base de datos de prueba desechable y un endpoint local simulado de mensajería que implemente la interfaz documentada. La configuración debe incluir datos representativos de zonas horarias y la misma versión del esquema prevista para la implementación. La prueba debe verificar tanto la carga útil enviada como el estado registrado. Si el proveedor externo tiene un entorno de pruebas seguro, una ejecución de integración aparte puede verificar el comportamiento específico del proveedor. Las credenciales y los datos reales de pacientes no deben copiarse al control de código fuente ni a los registros de prueba.

Una prueba del sistema inicia el servicio configurado con la base de datos de prueba y ejecuta un flujo completo de recordatorio. Comprueba los requisitos de elegibilidad, la generación del mensaje, el registro del intento de entrega y una vía de error, como un tiempo de espera agotado del proveedor. Después, las pruebas de aceptación piden al personal de recepción autorizado que evalúe el flujo de trabajo con datos sintéticos de pacientes y criterios acordados previamente. La decisión de aceptación corresponde al representante empresarial designado, no a un desarrollador simplemente porque las pruebas automatizadas hayan pasado.

| Nivel | Alcance principal | Ejemplo habitual en la clínica | Pregunta principal que responde |
|---|---|---|---|
| Unitario | Una función o un componente | Dar formato a un recordatorio de cita | ¿Se comporta esta regla local según lo esperado? |
| Integración | Componentes o sistemas conectados | Convertir una fila de la base de datos en una carga útil para el proveedor | ¿Intercambian estas partes los datos correctos? |
| Sistema | Aplicación integrada | Procesar de principio a fin una cita que cumple los requisitos | ¿Cumple el sistema configurado sus requisitos? |
| Aceptación | Necesidad del usuario o del negocio | El personal de recepción revisa los plazos y la redacción | ¿Es adecuado el resultado para el flujo de trabajo acordado? |

Cuando una comprobación falla, clasifique las evidencias antes de asignar responsabilidades. Un fallo unitario suele apuntar a la lógica local o a una expectativa incorrecta. Un fallo de integración puede revelar una incompatibilidad de contrato. Un fallo del sistema podría implicar la configuración o varios componentes. Una objeción de aceptación puede indicar que el requisito está incompleto o que el flujo de trabajo entregado no lo satisface. Son tendencias, no reglas rígidas; investigue las evidencias reales.

### Diagnóstico resuelto: el límite que falla está entre la consulta y el adaptador

La prueba unitaria de formato de recordatorios pasa con la fecha de cita esperada, pero una ejecución de integración controlada envía la fecha de creación de la reserva a un endpoint local simulado de mensajes. El formateador produce el resultado correcto cuando recibe la fecha adecuada, y el endpoint simulado recibe exactamente el contenido que construyó el adaptador. Esta evidencia apunta a la asignación entre la fila de la base de datos y la entrada del adaptador, no a la unidad de formato. Inspeccione la columna seleccionada y la conversión de zona horaria en ese límite; después añada una aserción de integración con fechas de creación y de cita distintas. Una prueba de sistema puede verificar más adelante la elegibilidad, el registro del intento de envío y la configuración en conjunto. La aceptación de recepción sigue respondiendo si la redacción y el horario se ajustan al flujo de la clínica. Clasifique según el límite ejercitado, no según el nombre del archivo de prueba.

:::predict La prueba unitaria de formato pasa, pero una ejecución de integración envía `created_at` a un endpoint local simulado en lugar de `appointment_at`. ¿Dónde se debe investigar el defecto y qué debe afirmar la comprobación de integración?
Inspeccione la asignación entre la base de datos y el adaptador y cualquier conversión de fecha en ese límite. Use fechas de creación y de cita distintas, y afirme que el contenido enviado incluya la fecha de cita y que el endpoint simulado registre la solicitud esperada. Una prueba unitaria de formato que pasa no demuestra que la asignación de integración sea correcta.
:::

:::warning Errores frecuentes
- **Llamar a una prueba «prueba de integración» porque importa dos módulos.** Identifique el límite real que se ejercita y si interviene un comportamiento externo.
- **Tratar una prueba unitaria como prueba del flujo de trabajo completo.** Añada comprobaciones de dependencias y del comportamiento de extremo a extremo cuando el riesgo lo justifique.
- **Usar datos de producción en las comprobaciones de aceptación.** Prepare datos sintéticos que cubran casos realistas sin exponer información personal.
- **Pedir a los usuarios que acepten criterios sin definir.** Acuerde el flujo de trabajo y los resultados esperados antes de ejecutar las pruebas de aceptación.
- **Hacer que todas las pruebas sean de extremo a extremo.** Las pruebas amplias son más lentas y pueden fallar por varios motivos; mantenga comprobaciones específicas para agilizar el diagnóstico.
:::

:::exam-lens Enfoque del examen
- Clasifique una comprobación según el alcance y el límite que ejercita.
- Explique qué pueden revelar las pruebas unitarias y de integración sobre una aplicación Python.
- Distinga las pruebas del sistema integrado de la aceptación de las necesidades empresariales por parte de los usuarios.
- Reconozca que las pruebas de regresión pueden realizarse en varios niveles.
- Asocie las evidencias de prueba y la responsabilidad de la decisión con el propósito indicado.
:::

## Resumen

- Los niveles de pruebas describen el alcance y el límite, desde una unidad pequeña hasta la aceptación por parte de los usuarios.
- Las pruebas unitarias aíslan la lógica local; las pruebas de integración examinan las interacciones.
- Las pruebas del sistema evalúan la aplicación configurada en su conjunto frente a los requisitos.
- Las pruebas de aceptación determinan si los usuarios o las partes interesadas autorizados aceptan el uso previsto.
- El registro de una prueba debe indicar su alcance, los datos, el entorno, el resultado esperado y el resultado obtenido.
