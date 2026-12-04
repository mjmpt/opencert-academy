---
id: aif-l-2.1b
exam: aif-c01
lang: es
title: "Conceptos de IA agéntica: herramientas, MCP, memoria, patrones multiagente y orquestación"
summary: "Qué hace que un sistema sea agéntico, cómo usan los agentes herramientas y el Model Context Protocol, cómo funciona la memoria, y los patrones habituales de múltiples agentes y de flujos de trabajo en AWS."
---

## Escenario

El chatbot de atención al cliente de una empresa de viajes responde bien las preguntas, pero cada cambio en una reserva sigue necesitando a un agente humano. El responsable de producto quiere un asistente que pueda consultar una reserva, comprobar la disponibilidad de asientos, reprogramar un vuelo, aplicar la diferencia de tarifa y enviar por correo el nuevo itinerario, todo dentro de una misma conversación. La responsable de seguridad está preocupada: "Si puede reprogramar vuelos, ¿qué impide que reprograme el equivocado, o todos?" Al equipo de arquitectura se le pide que explique cómo funciona la IA agéntica, qué partes necesita y cómo encajan los servicios de AWS, antes de empezar a construir nada.

## Lo que necesita saber
### Qué hace que un sistema sea agéntico

Un chatbot responde. Un **agente** actúa. Un sistema agéntico usa un modelo fundacional como motor de razonamiento dentro de un bucle:

1. Leer el objetivo y el contexto actual.
2. **Planear** el siguiente paso.
3. **Llamar a una herramienta** (una API, una consulta a una base de datos, una función de código).
4. **Observar** el resultado.
5. Decidir si el objetivo se ha cumplido o qué hacer a continuación.

El modelo elige qué herramienta llamar y con qué parámetros. El código que lo rodea ejecuta la herramienta y devuelve el resultado al modelo. Este bucle a veces se llama bucle del agente. Strands Agents, un SDK de código abierto que AWS publicó, describe su enfoque como dirigido por el modelo: el modelo hace el razonamiento y el marco ejecuta el bucle.

### Uso de herramientas

Una **herramienta** es cualquier función que el agente puede llamar, descrita por un nombre, una descripción y un esquema de entrada. Ejemplos para el asistente de viajes: `get_booking(booking_id)`, `search_flights(origin, destination, date)`, `change_booking(booking_id, flight_id)`, `send_email(to, body)`. Las descripciones claras de las herramientas importan: el modelo decide qué herramienta usar a partir de ellas. Las herramientas de solo lectura tienen poco riesgo. Las que modifican datos o gastan dinero necesitan controles.

### Model Context Protocol (MCP)

El **Model Context Protocol (MCP)** es un protocolo abierto que estandariza cómo los agentes se conectan a herramientas y fuentes de datos externas. Un **servidor MCP** expone herramientas y recursos; un **cliente MCP** dentro de la aplicación del agente las descubre y las llama. Sin un estándar, cada marco de agentes necesita un código de conexión a medida para cada sistema. Con MCP, una herramienta escrita una vez puede usarla cualquier agente compatible con MCP. **Amazon Bedrock AgentCore Gateway** puede convertir las APIs existentes y las funciones de AWS Lambda en herramientas compatibles con MCP, y conectarse a servidores MCP ya existentes.

### Gestión de la memoria

Los FM no tienen estado: cada llamada empieza de cero. Los agentes necesitan memoria.

| Tipo de memoria | Alcance | Ejemplo |
|---|---|---|
| Memoria a corto plazo | Turno a turno dentro de una sesión | El cliente dijo "el vuelo de las 14:00" hace tres mensajes |
| Memoria a largo plazo | Persiste entre sesiones | El cliente prefiere asientos de pasillo y viaja con un niño |

**AgentCore Memory** ofrece ambas: memoria a corto plazo para conversaciones de varios turnos y memoria a largo plazo que extrae y conserva datos y preferencias clave entre sesiones. La memoria debe manejarse con cuidado: puede contener datos personales, así que necesita control de acceso y reglas de retención.

### Sistemas multiagente

Las tareas complejas suelen repartirse entre varios agentes especializados en lugar de un solo agente con decenas de herramientas.

| Patrón | Cómo funciona | Encaja cuando |
|---|---|---|
| Supervisor (jerárquico) | Un agente supervisor divide la tarea y envía las partes a agentes colaboradores | Hay subdominios claros, como reservas, pagos y fidelización |
| Flujo de trabajo secuencial / grafo | Los agentes se ejecutan en un orden o grafo definido, pasando cada uno su salida al siguiente | Procesos repetibles con pasos conocidos |
| Enjambre / colaboración entre pares | Los agentes comparten contexto y se traspasan el trabajo según haga falta | Problemas abiertos que necesitan experiencias distintas |

Amazon Bedrock Agents documentó el modelo de agente supervisor y agentes colaboradores. Strands Agents enumera patrones multiagente integrados, como enjambre, grafo y flujo de trabajo.

### Comunicación entre agentes

Los agentes se comunican pasándose mensajes: una descripción de la tarea, resultados intermedios y un estado compartido. En el patrón supervisor, la comunicación pasa por el supervisor. En un enjambre, los agentes pueden traspasarse el trabajo directamente. Estándares como MCP (agente a herramienta) y los protocolos de agente a agente ayudan a que distintos agentes y marcos trabajen juntos. Cada salto adicional añade latencia y tokens, así que mantenga los equipos de agentes tan pequeños como permita la tarea.

### Orquestación del flujo de trabajo

La **orquestación** decide el orden de los pasos, gestiona los errores y los reintentos, y aplica puntos de control como la aprobación humana. Algunos pasos es mejor dejarlos al razonamiento del modelo; otros deben fijarse en código. Un paso de pago, por ejemplo, debe ir siempre después de un paso de confirmación, independientemente de lo que planee el modelo.

### Dónde encajan los servicios de AWS

- **Amazon Bedrock AgentCore**: una plataforma para desplegar y operar agentes de forma segura y a escala, con cualquier marco y cualquier modelo. Sus servicios incluyen Runtime (alojamiento sin servidor con aislamiento de sesiones), Memory, Gateway (herramientas y MCP), Identity, Policy, Observability y Evaluations.
- **Strands Agents**: un SDK de código abierto para escribir agentes en código, con soporte de MCP e integraciones con AWS.
- **Amazon Bedrock Agents**: la función de agentes administrados anterior, que ahora se llama Agents Classic. AWS ya no acepta nuevos registros y dirige las nuevas construcciones a AgentCore y Strands Agents. Los usuarios existentes pueden seguir.

## Cómo funciona en la práctica

El equipo de arquitectura esboza el asistente de reprogramación.

```text
Asistente de reprogramación: boceto de diseño (ARCH-907)

Marco         Strands Agents (Python), desplegado en AgentCore Runtime
Modelo        FM de Amazon Bedrock
Agentes       supervisor          -> enruta la solicitud
              booking_agent       -> get_booking, search_flights, change_booking
              payment_agent       -> quote_fare_difference, charge_card
              comms_agent         -> send_email
Herramientas  API REST de reservas existente + Lambda de pagos -> expuestas como herramientas MCP mediante AgentCore Gateway
Memoria       Corto plazo: conversación actual
              Largo plazo: preferencia de asiento, rutas frecuentes (opt-in, retención de 12 meses)
Controles     change_booking y charge_card requieren confirmación explícita del cliente
              Policy: el agente solo puede cambiar reservas del cliente que ha iniciado sesión
              Máximo una reprogramación por conversación; límite de importe por cobro
Observabilidad Trazar cada llamada a herramienta (quién, qué, parámetros, resultado)
```

### Un ejemplo de ejecución

```text
Cliente: ¿Puedes mover mi vuelo del viernes al sábado por la mañana?
supervisor -> booking_agent
booking_agent: get_booking(ABC123) -> LHR-MAD vie 18:05
booking_agent: search_flights(LHR, MAD, sáb) -> 07:40, 10:15
Agente: Encontré el sábado a las 07:40 y a las 10:15. La diferencia de tarifa para la de las 10:15 es de 35,00. ¿La cambio?
Cliente: Sí, la de las 10:15.
supervisor -> payment_agent: quote_fare_difference -> 35,00, charge_card (confirmado) -> OK
supervisor -> booking_agent: change_booking(ABC123, IB3171) -> OK
supervisor -> comms_agent: send_email(nuevo itinerario) -> OK
```

### Responder a la responsable de seguridad

El agente solo puede llamar a las herramientas que se le dan. Esas herramientas están limitadas a las reservas del cliente que ha iniciado sesión, los cambios requieren confirmación, y una política externa al modelo bloquea cualquier otra cosa. Cada llamada queda trazada. El modelo razona, pero los controles deterministas deciden lo que tiene permitido hacer.

## Errores comunes

- **Dar a un agente herramientas amplias "por si acaso".** Cada herramienta es una superficie de ataque. Dé el conjunto mínimo, limitado al usuario.
- **Confiar solo en el prompt para la seguridad.** Las instrucciones pueden ignorarse o manipularse. Aplique los límites en código y en una política externa al modelo.
- **Tratar MCP como un modelo.** MCP es un protocolo para conectar agentes con herramientas y datos, no un modelo de IA.
- **Guardar todo en la memoria a largo plazo.** Conserva solo lo que ayuda al usuario, con consentimiento y límites de retención.
- **Montar un equipo grande de varios agentes para una tarea sencilla.** Cada traspaso añade tokens, latencia y puntos de fallo.

## Enfoque del examen

- Explicar el bucle del agente: planear, llamar a herramientas, observar y repetir.
- Describir MCP y su papel al conectar agentes con sistemas externos.
- Comparar la memoria a corto y a largo plazo de los agentes.
- Reconocer los patrones multiagente (supervisor, flujo de trabajo, enjambre) y cuándo usarlos.
- Identificar AgentCore, Strands Agents y sus funciones al construir agentes en AWS.

## Resumen

- Los agentes usan un FM para planear y llamar a herramientas en un bucle hasta alcanzar un objetivo.
- MCP estandariza cómo los agentes descubren y llaman a herramientas y fuentes de datos.
- La memoria a corto plazo guarda la sesión actual; la memoria a largo plazo conserva datos entre sesiones.
- Los sistemas multiagente reparten el trabajo entre especialistas bajo un supervisor, un flujo de trabajo o un enjambre.
- Bedrock AgentCore ejecuta agentes con memoria, gateway, identidad, políticas y observabilidad; Strands Agents es el SDK de código abierto.
