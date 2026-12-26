---
id: cissp-l-1.10
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-1.10
lang: es
title: 'Modelado de amenazas: STRIDE, PASTA, árboles de ataque y cuándo modelar'
summary: Qué es el modelado de amenazas, los métodos principales y cómo una revisión de diseño convierte las amenazas en requisitos.
origin: ai-draft
sources:
- url: https://cheatsheetseries.owasp.org/cheatsheets/Threat_Modeling_Cheat_Sheet.html
  title: Threat Modeling Cheat Sheet (OWASP)
  checked: 2026-11-23
  expect:
  - threat modeling
  - stride
- url: https://owasp.org/www-community/Threat_Modeling
  title: Threat Modeling (OWASP Community)
  checked: 2026-11-23
  expect:
  - threat modeling
- url: https://csrc.nist.gov/glossary/term/threat_modeling
  title: Threat modeling (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - threat model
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
Un equipo de una empresa fintech está a punto de empezar a construir una aplicación móvil que permite a los clientes vincular cuentas bancarias y mover dinero. El responsable de producto pide una revisión de seguridad "antes del lanzamiento". La responsable de seguridad propone algo más temprano: un taller de modelado de amenazas de un día durante el diseño, cuando cambiar la arquitectura todavía cuesta poco. Los desarrolladores tienen dudas, porque suponen que modelar significa escribir documentos largos. La responsable tiene que demostrar cómo una sesión breve y estructurada encuentra problemas reales, produce una lista corta de acciones y mantiene el modelo actualizado.
:::

## Lo que necesita saber
### Qué es el modelado de amenazas

El modelado de amenazas es una forma estructurada de identificar lo que puede salir mal en un sistema, decidir qué importa y planificar las defensas. Funciona mejor al principio, cuando las decisiones de diseño todavía están abiertas. No sustituye a las pruebas, pero encuentra fallos de diseño que las pruebas suelen pasar por alto.

Se usan cuatro preguntas de forma amplia, por ejemplo en la guía de OWASP:

1. ¿En qué estamos trabajando?
2. ¿Qué puede salir mal?
3. ¿Qué vamos a hacer al respecto?
4. ¿Hicimos un trabajo suficientemente bueno?

### Paso uno: describir el sistema

Dibuje un diagrama de flujo de datos (DFD) que muestre:

- **Entidades externas**: usuarios, socios, otros sistemas.
- **Procesos**: código que realiza un trabajo.
- **Almacenes de datos**: bases de datos, archivos, colas.
- **Flujos de datos**: cómo se mueven los datos entre ellos.
- **Límites de confianza**: líneas donde cambia el nivel de confianza, como entre internet y la aplicación, o entre la aplicación y la base de datos. La mayoría de los ataques cruzan un límite de confianza.

Añada los activos (lo que quiere el atacante) y los puntos de entrada (por dónde entra la información).

### Paso dos: encontrar amenazas

Varios métodos ayudan a estructurar la búsqueda.

| Método | Idea | Punto fuerte |
|---|---|---|
| STRIDE | Recorrer cada elemento y preguntar por la suplantación (Spoofing), la manipulación (Tampering), el repudio (Repudiation), la divulgación de información (Information disclosure), la denegación de servicio (Denial of service) y la elevación de privilegios (Elevation of privilege) | Lista de comprobación fácil para los desarrolladores |
| PASTA | Process for Attack Simulation and Threat Analysis, un proceso de siete etapas que va desde los objetivos de negocio hasta el análisis centrado en el riesgo | Relaciona las amenazas con el impacto en el negocio |
| DREAD | Esquema de valoración (daño, reproducibilidad, explotabilidad, usuarios afectados, detectabilidad) | Puntuación sencilla, hoy se considera subjetiva y se usa menos |
| Árboles de ataque | Objetivo raíz en la parte superior, las ramas muestran las formas de alcanzarlo | Muestra los caminos y los ataques más baratos |
| LINDDUN | Categorías de amenazas centradas en la privacidad | Encuentra amenazas contra la privacidad |
| VAST | Escala el modelado en grandes organizaciones ágiles | Encaja con la automatización |

STRIDE se asocia a propiedades de seguridad.

| Amenaza STRIDE | Propiedad vulnerada | Mitigación típica |
|---|---|---|
| Suplantación (Spoofing) | Autenticación | Autenticación sólida, TLS mutuo |
| Manipulación (Tampering) | Integridad | Firmas, hashes, validación de entradas, controles de acceso |
| Repudio (Repudiation) | No repudio | Registros de auditoría, firmas |
| Divulgación de información | Confidencialidad | Cifrado, control de acceso, minimización |
| Denegación de servicio | Disponibilidad | Limitación de tasa, redundancia, cuotas |
| Elevación de privilegios | Autorización | Mínimo privilegio, comprobaciones en el servidor |

### Paso tres: decidir qué hacer

Para cada amenaza creíble elija una respuesta: mitigar, transferir, evitar o aceptar, como en la gestión general de riesgos. Ordene por riesgo y convierta las más importantes en elementos del backlog con responsables. Las mitigaciones pueden ser cambios de diseño, cambios de código o controles operativos.

### Paso cuatro: verificar

Compruebe que las mitigaciones se han implementado, pruébelas y revise el modelo cuando cambie el diseño. Trate el modelo como un documento vivo guardado junto con el código o el diseño.

### Ideas relacionadas

- **Superficie de ataque**: la suma de los puntos de entrada y de las funciones expuestas. Reducirla reduce las amenazas.
- **La inteligencia de amenazas** alimenta el lado de la probabilidad. Saber qué actores atacan a los bancos le indica qué amenazas priorizar.
- **Casos de abuso** describen cómo un usuario malintencionado haría mal uso de una función, lo contrario de un caso de uso.
- **El modelado de amenazas para la cadena de suministro, la nube y los sistemas de aprendizaje automático** amplía los mismos pasos con límites de confianza adicionales, como las bibliotecas de terceros o las fuentes de datos de entrenamiento.
- **La descomposición** consiste en dividir el sistema en piezas y niveles de detalle. Empiece en un nivel alto y acérquese a las partes arriesgadas.

### Quién participa

Arquitectos, desarrolladores, testers, operaciones y responsables de producto. Seguridad facilita la sesión. Las personas que hicieron el diseño saben dónde es frágil. Una sesión corta y periódica con todo el equipo funciona mejor que un documento largo escrito por una sola persona.

## Cómo funciona en la práctica

### Modelar la aplicación fintech

Los elementos y los límites de confianza se enumeran en una tabla corta.

| Elemento | Tipo | Límite que cruza |
|---|---|---|
| App móvil | Proceso, se ejecuta en el dispositivo del usuario | Dispositivo a internet |
| Pasarela de API | Proceso | Internet al backend |
| Servicio de vinculación de cuentas | Proceso | Backend a la API del banco socio |
| Bóveda de tokens | Almacén de datos | Interno del backend |
| Libro mayor de transacciones | Almacén de datos | Interno del backend |

Aplique STRIDE al flujo "app móvil a pasarela de API a servicio de vinculación".

| Amenaza | Hallazgo | Mitigación | Prioridad |
|---|---|---|---|
| Suplantación | Un atacante reproduce un token de sesión robado desde otro dispositivo | Vincular los tokens al dispositivo, vida útil corta, autenticación reforzada para las transferencias | Alta |
| Manipulación | Un proxy malicioso cambia el importe de la transferencia en tránsito | TLS con validación de certificados, recálculo en el servidor | Alta |
| Repudio | El usuario niega una transferencia | Confirmación de transacción firmada, registro de auditoría inmutable | Media |
| Divulgación de información | Tokens bancarios en los registros de la app | No registrar nunca tokens, escaneo de secretos en CI | Alta |
| Denegación de servicio | Se satura el endpoint de inicio de sesión | Límites de tasa, protección contra bots, escalado | Media |
| Elevación de privilegios | La API confía en un campo de rol enviado por el cliente | El servidor deriva el rol del token, pruebas de autorización a nivel de objeto | Alta |

### Un árbol de ataque sencillo

```
Objetivo: Mover dinero de una cuenta de la víctima
 |-- Robar credenciales
 |     |-- Página de phishing
 |     |-- Malware en el dispositivo
 |-- Secuestrar la sesión
 |     |-- Robar el token de los registros
 |     |-- Reproducir el token
 |-- Abusar de la API
       |-- Cambiar el ID de cuenta en la petición (fallo de nivel de objeto)
       |-- Saltarse el límite de transferencia
```

La rama más barata para un atacante suele ser un fallo en la API. Eso indica que conviene probar la autorización primero.

### Resultados y seguimiento

Registre cada riesgo aceptado con su responsable. Cree tickets para las mitigaciones. Añada pruebas para cada amenaza alta. Revise el modelo cuando cambie el diseño o cuando una nueva función toque un límite de confianza. Mantenga la sesión breve, unas dos horas para una función y un día para un sistema.

:::predict Evidencia: el diseño de banca móvil incluye una aplicación externa, un servicio de identidad, una API de pagos y una conexión bancaria. La API de pagos acepta solicitudes de la aplicación y modifica saldos de cuentas. ¿Qué límite de diseño requiere primero una acción concreta de revisión?
El equipo debe trazar el límite de confianza entre la aplicación y la API de pagos, identificar el cambio de saldo como una operación de alto impacto y verificar que el servidor aplique la autenticación de identidad, la autorización para la cuenta específica y un estado de transacción válido. El diagrama debe mostrar dónde los datos pasan del dispositivo del cliente a servicios con autoridad. La interfaz del cliente puede orientar a una persona, pero no puede ser la autoridad final para mover dinero. Registre las comprobaciones previstas como requisitos y asigne responsables antes de la implementación. Revise después el modelo cuando cambie el flujo o las responsabilidades del servicio. Aquí, un modelo de amenazas convierte un flujo concreto en decisiones de diseño comprobables, en lugar de una petición general de «proteger la aplicación».
:::

```oca-lab
{
  "id": "cissp-110-model-branch",
  "type": "branch",
  "title": "Revisar un flujo de movimiento de dinero",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "El diseño muestra una aplicación móvil que envía una solicitud de transferencia a una API de pagos. El cliente proporciona un identificador de cuenta y un importe. ¿Qué debe verificar el equipo en este límite de confianza?",
      "choices": [
        {
          "label": "La pantalla del cliente es suficiente porque la persona ya inició sesión.",
          "verdict": "avoid",
          "outcome": "El diseño deja sin verificar una comprobación importante.",
          "explain": "Los datos y controles proporcionados por el cliente requieren validación en el servidor."
        },
        {
          "label": "Exija al servicio que autentique a la persona y autorice la cuenta solicitada antes de aceptar una transferencia.",
          "verdict": "best",
          "outcome": "El modelo especifica comprobaciones que corresponden al lado del servicio.",
          "explain": "El límite es el punto donde el servicio debe hacer cumplir la decisión.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "El servicio comprueba la identidad y el acceso a la cuenta. ¿Qué debe registrar el equipo a continuación?",
      "choices": [
        {
          "label": "Cerrar el modelo porque la API está detrás de un límite de red.",
          "verdict": "avoid",
          "outcome": "El flujo de negocio queda sin una revisión documentada.",
          "explain": "Un límite de red no sustituye la autorización en el servicio."
        },
        {
          "label": "Documente las comprobaciones de autorización y estado de transacción previstas como requisitos con responsables asignados.",
          "verdict": "best",
          "outcome": "El modelo se vuelve práctico y revisable.",
          "explain": "Los responsables pueden implementar y verificar las decisiones de diseño."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Modelar demasiado tarde.** Una vez publicado, cambiar el diseño es caro.
- **Centrarse en las herramientas y los diagramas en lugar de en las amenazas.** El objetivo son los hallazgos y las acciones.
- **Omitir los límites de confianza.** Sin ellos, el análisis carece de estructura.
- **Dejar fuera a los desarrolladores.** Ellos conocen los flujos reales.
- **No actualizar nunca el modelo.** Un modelo desfasado da una falsa sensación de tranquilidad.
- **Tratar las categorías de STRIDE como una puntuación.** Enumeran tipos de amenaza, no gravedad.
:::

:::exam-lens Enfoque del examen
- Asocie una amenaza descrita con la categoría STRIDE y con la propiedad que vulnera.
- Sabe para qué sirven PASTA, DREAD, los árboles de ataque y LINDDUN.
- Sitúa el modelado de amenazas al principio del diseño y describe sus entradas y salidas.
- Identifique en un diagrama los límites de confianza, los puntos de entrada y los activos.
- Elija la mitigación que atiende la amenaza en el diseño, no un parche añadido al final.
:::

## Resumen

- El modelado de amenazas pregunta qué construimos, qué puede salir mal, qué hacemos al respecto y si funcionó.
- Los diagramas de flujo de datos con límites de confianza dan estructura.
- STRIDE, PASTA, los árboles de ataque y otros métodos sirven para encontrar amenazas.
- Ordene las amenazas por riesgo y conviértalas en acciones con responsables.
- Empiece pronto, implique a quien construye el sistema y mantenga el modelo al día.
- Las mitigaciones se asocian a la propiedad de seguridad que se vulnera.
