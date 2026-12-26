---
id: ghc-l-5.2
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-5.2
lang: es
title: Generación de pruebas unitarias e integración, casos límite y aserciones
summary: Use GitHub Copilot para crear pruebas unitarias, de integración y de extremo a extremo, detectar casos límite ocultos, simular dependencias
  y escribir aserciones precisas.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/tutorials/write-tests
  title: Writing tests with GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - unit and integration tests
  - edge cases
  - bankaccount
- url: https://docs.github.com/en/copilot/tutorials/copilot-cookbook/testing-code/generate-unit-tests
  title: Generating unit tests (GitHub Docs)
  checked: 2026-12-18
  expect:
  - /tests
  - success and failure
  - edge cases
- url: https://docs.github.com/en/copilot/tutorials/copilot-cookbook/testing-code/create-mock-objects
  title: Creating mock objects (GitHub Docs)
  checked: 2026-12-18
  expect:
  - mock object
  - vitest
  - /tests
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
Un equipo de pagos lanza un nuevo servicio `BankAccount` y de pago, pero la cobertura de código está en el 32% y la CI carece de pruebas para importes cero, límites de sobregiro, fallos simulados de base de datos y renderizado de errores en la interfaz. Cuando un desarrollador ejecuta `/tests` sin detalles, Copilot genera tres pruebas triviales de ruta feliz que omiten todas las ramas de fallo. Usted debe guiar al equipo para generar pruebas exhaustivas unitarias, de integración y de extremo a extremo con Copilot, incluyendo casos límite, mocks y aserciones significativas.
:::

## Lo que necesita saber

### Generación de pruebas unitarias y de integración con Copilot

GitHub Copilot respalda las pruebas en tres niveles de la pirámide de pruebas:

- **Pruebas unitarias**: Validan funciones o clases aisladas en memoria. En el Chat del IDE, el comando de barra `/tests` (o prompts dirigidos en lenguaje natural que referencien `#file`) genera suites de pruebas adaptadas al ejecutor de su proyecto (`pytest`, `unittest`, `jest`, `vitest`, `xUnit`, `go test`).
- **Simulación de dependencias externas (mocking)**: Para servicios que llaman a bases de datos, pasarelas de pago o API HTTP, Copilot genera **objetos simulados (mocks)** y stubs para que las pruebas unitarias se ejecuten de manera determinista sin conexión ni bases de datos activas. Aportar un archivo de prueba existente con `#file:path/to/example.test.ts` garantiza que Copilot use la biblioteca de mocking y la configuración de su equipo.
- **Pruebas de integración y de extremo a extremo (E2E)**: Copilot Chat y el modo Agente pueden generar pruebas de integración multicomponente (por ejemplo, probar una ruta de API contra un contenedor de pruebas o enrutador en memoria) y pruebas E2E en navegador (como scripts de Playwright o Cypress que simulan respuestas de API y comprueban el renderizado del DOM para estados de carga, éxito y error).

### Identificación de casos límite y redacción de aserciones estrictas

Un error habitual es dejar que Copilot genere pruebas que solo confirman la ruta feliz. Los prompts de pruebas de alto valor exigen explícitamente **rutas tanto de éxito como de fallo** y enumeran categorías de frontera:

1. **Valores límite**: Cero (`0`), números negativos (`-10`), umbrales máximos permitidos (por ejemplo `1000` exacto frente a `1000.01`), cadenas vacías y arreglos vacíos.
2. **Aserciones de excepciones y errores**: Verifique no solo que se lance un error, sino que el **tipo y el mensaje exacto de la excepción** (o el código de estado HTTP y la carga de error) coincidan con la especificación.
3. **Entradas nulas, faltantes y malformadas**: Campos obligatorios ausentes, tipos erróneos, entradas duplicadas y transiciones de estado inválidas.
4. **Concurrencia y orden**: Idempotencia ante solicitudes duplicadas, desempate en ordenaciones y limpieza tras fallos parciales.

### Desarrollo guiado por pruebas (TDD) con Copilot

Copilot se complementa especialmente bien con el **desarrollo guiado por pruebas (TDD)**: escriba (o genere y verifique) pruebas unitarias que describan las entradas, salidas y excepciones esperadas *antes* de escribir la implementación. Una vez que revise y fije las aserciones de prueba, pida a Copilot que implemente la función para satisfacer esas pruebas y luego ejecute la suite para demostrar que cada caso pasa. Como las pruebas actúan como especificaciones few-shot ejecutables, la implementación respeta los casos límite con mucha mayor precisión.

| Objetivo de prueba | Enfoque recomendado con Copilot | Detalle requerido en el prompt | Comprobación de verificación |
| --- | --- | --- | --- |
| Pruebas unitarias para lógica pura | `/tests` o Chat con `#file` | Framework destino + casos de éxito, fallo y frontera | Inspeccione aserciones; verifique que una mutación rompa una prueba |
| Aislar llamadas a BD / API | Chat con `#file:existing.test.ts` | Nombre la biblioteca de mocking (`vitest`, `unittest.mock`) + modo de fallo | Confirme que los mocks se reinician y las ramas de error se prueban |
| Flujo E2E de interfaz web | Modo Chat / Agente | Especifique herramienta (Playwright), estados de carga/éxito/error en UI | Ejecute pruebas en navegador headless contra API simulada o staging |
| Desarrollo guiado por pruebas | Generar pruebas primero, implementar después | Revise y fije aserciones antes de generar código | Observe primero el fallo en rojo y luego el paso en verde |

## Cómo funciona en la práctica

Tome una clase `BankAccount` en Python y genere una suite completa de pruebas que cubra operaciones normales, límites de frontera y registro de auditoría simulado.

```python
# bank_account.py
class BankAccount:
    def __init__(self, initial_balance: float = 0):
        if initial_balance < 0:
            raise ValueError("Initial balance cannot be negative.")
        self.balance = initial_balance

    def deposit(self, amount: float) -> None:
        if amount <= 0:
            raise ValueError("Deposit amount must be positive.")
        self.balance += amount

    def withdraw(self, amount: float) -> None:
        if amount <= 0:
            raise ValueError("Withdrawal amount must be positive.")
        if amount > self.balance:
            raise ValueError("Cannot withdraw more than the current balance.")
        self.balance -= amount
```

En lugar de escribir solo `/tests`, especifique el framework, los casos límite y las aserciones de excepciones:

```text
/tests Develop a pytest unit test suite for #file:bank_account.py.
Include:
1. Happy-path deposit and withdrawal updates to `balance`.
2. Boundary cases: `initial_balance=0`, withdrawing the exact full balance (`balance == 0` afterward), and `deposit(0)` / `withdraw(0)` raising `ValueError`.
3. Exception handling: negative initial balance, negative deposit, negative withdrawal, and overdraft withdrawal, asserting exact `ValueError` messages with `pytest.raises(..., match=...)`.
4. Parameterized tests for multiple invalid amounts using `@pytest.mark.parametrize`.
```

Copilot genera pruebas enfocadas y verificables que comprueban tanto la clase de excepción como el texto del mensaje:

```python
import pytest
from bank_account import BankAccount


def test_withdraw_exact_balance_leaves_zero():
    account = BankAccount(100)
    account.withdraw(100)
    assert account.balance == 0


@pytest.mark.parametrize("bad_amount", [0, -0.01, -50])
def test_deposit_non_positive_raises(bad_amount):
    account = BankAccount(50)
    with pytest.raises(ValueError, match="Deposit amount must be positive."):
        account.deposit(bad_amount)


def test_overdraft_raises_value_error():
    account = BankAccount(25)
    with pytest.raises(ValueError, match="Cannot withdraw more than the current balance."):
        account.withdraw(25.01)
```

Para cobertura de integración y E2E (como probar un componente de pago en React con Playwright), especifique los puntos de conexión de API simulados y compruebe los estados visibles de error:

```text
Using Playwright and following #file:tests/e2e/cart.spec.ts, write an E2E test for `ProductDetails` covering:
1. Mocking `/api/product/1` with HTTP 200 and asserting name, description, and formatted price render.
2. Mocking `/api/product/99` with HTTP 404 and asserting the loading indicator disappears and the error banner renders.
```

Ejecute `pytest` y `npx playwright test` en el terminal (o deje que el modo Agente los ejecute tras su aprobación) e inspeccione las brechas de cobertura.

### Diagnóstico guiado: convertir una suite de pruebas en verde en evidencia

Una suite de pruebas generada puede ser sintácticamente válida y aun así dejar ramas importantes sin probar. En el ejemplo de BankAccount, probar depósitos positivos y retiros por debajo del saldo no establece el comportamiento para cero, un importe negativo, un retiro del saldo exacto ni un sobregiro. Revisa la implementación y enumera cada condición que cambie el resultado. Para cada condición, identifica una prueba con una aserción que fallaría si se invirtiera o eliminara el comportamiento.

Mantén los resultados esperados independientes del código generado por Copilot. Los mensajes de excepción exactos de la lección provienen de la clase proporcionada. Afirma esos mensajes solo cuando el texto forme parte del contrato previsto; de lo contrario, afirmar el tipo de excepción puede ser menos frágil. En las pruebas de integración, distingue el límite simulado de la lógica de la aplicación que se está ejercitando. Un fallo simulado de base de datos aún debe verificar la respuesta del servicio, mientras que una prueba de integración debe dejar suficiente enrutamiento o serialización real para detectar errores de conexión.

En TDD, revisa las aserciones antes de pedirle a Copilot que implemente la función. Una prueba que solo dice que un resultado no es None ofrece poca orientación. Indica los saldos, códigos de estado o categorías de error exactos cuando sean importantes. Ejecuta primero las pruebas nuevas contra la implementación actual y luego comprueba si cada fallo señala un comportamiento realmente ausente, en lugar de una expectativa generada incorrecta. El resultado de la prueba es evidencia sobre el código y las aserciones en conjunto, así que hay que revisar ambos.

:::predict Evidencia: la suite generada para BankAccount tiene tres pruebas aprobadas, todas de depósitos positivos y retiros; no afirma nada sobre deposit(0), el retiro del saldo completo ni el sobregiro. ¿El resultado en verde demuestra la cobertura de los casos límite solicitados?
No. Solo demuestra que pasaron las aserciones del caso normal. Agrega los casos límite y de error indicados, con aserciones derivadas del contrato de la clase, y luego comprueba si cada prueba detectaría un cambio en el límite.
:::

:::warning Errores comunes
- **Ejecutar `/tests` sin nombrar el framework ni escenarios de fallo**: Los prompts `/tests` sin restricciones suelen elegir por defecto otro ejecutor de pruebas o probar únicamente entradas válidas.
- **Aceptar aserciones débiles (`assert result is not None`)**: Las aserciones débiles pasan incluso cuando los valores son erróneos; solicite aserciones exactas de valor, código de estado y mensaje de excepción.
- **Generar pruebas contra código con errores y confiar en ejecuciones en verde**: Si Copilot deduce las aserciones a partir de líneas de implementación defectuosas, las pruebas consolidan el error; verifique las salidas esperadas de forma independiente según los requisitos.
- **Abusar de los mocks dentro de pruebas de integración**: Simular cada capa interna en una prueba de integración oculta fallos reales de serialización, SQL o enrutamiento; reserve los mocks para los límites externos.
- **Olvidar preguntar a Copilot qué casos límite *faltan***: Tras generar pruebas, lance un prompt de seguimiento preguntando qué condiciones de frontera o rutas de fallo siguen sin probarse.
:::

:::exam-lens Enfoque del examen
- Use Copilot (`/tests`, Chat, modo Agente, comentarios en línea) para generar **pruebas unitarias**, **objetos simulados (mocks)** y **pruebas de integración / E2E** (como Playwright).
- Redacte prompts de prueba que especifiquen el framework de pruebas, **rutas de éxito y de fallo**, **casos límite y de frontera** (cero, negativo, máximo exacto, nulo) y **aserciones estrictas de excepciones y valores**.
- Explique cómo funciona **TDD con Copilot** (escribir y revisar primero pruebas unitarias como contexto ejecutable antes de generar la implementación).
- Identifique por qué las aserciones de prueba generadas por IA deben seguir siendo revisadas por los desarrolladores frente a los requisitos del negocio.
:::

## Resumen

- Copilot genera rápidamente pruebas unitarias, mocks de dependencias y pruebas de integración/E2E cuando recibe el framework objetivo y un archivo ejemplar.
- Los prompts de pruebas sólidos solicitan explícitamente valores límite, rutas de error y aserciones exactas en lugar de comprobaciones de ruta feliz únicamente.
- Escribir pruebas unitarias antes de la implementación proporciona a Copilot expectativas few-shot concretas bajo TDD.
- Los desarrolladores deben inspeccionar las aserciones generadas y ejecutar las pruebas para garantizar que los fallos se detectan realmente.
