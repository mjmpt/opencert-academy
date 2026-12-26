---
id: ccst-l-4.3
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-4.3
lang: es
title: Puertos en dispositivos de red
summary: Identifique puertos de consola, seriales, de fibra, Ethernet, USB, SFP y PoE en dispositivos de red y explique sus funciones de administración
  y tráfico.
origin: ai-draft
sources:
- url: https://www.kernel.org/doc/html/latest/networking/index.html
  title: Networking (Linux Kernel Documentation)
  checked: 2026-12-09
  expect:
  - Networking
  - Ethernet
- url: https://www.rfc-editor.org/rfc/rfc4251.txt
  title: SSH Protocol Architecture (RFC 4251)
  checked: 2026-12-09
  expect:
  - Secure Shell
  - transport layer
- url: https://www.rfc-editor.org/rfc/rfc894.txt
  title: Transmission of IP Datagrams over Ethernet Networks (RFC 894)
  checked: 2026-12-09
  expect:
  - Standard for the Transmission of IP Datagrams over Ethernet Networks
  - Ethernet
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
Llega un switch de reemplazo en una caja sencilla. El frente muestra filas de tomas idénticas, dos ranuras más pequeñas con transceptores ya insertados, un puerto de consola azul, un conector USB y una etiqueta que menciona PoE. El ingeniero pide al técnico nuevo que conecte el portátil, la fibra de enlace ascendente y un teléfono de escritorio sin abrir el manual. La identificación de puertos es visión profesional. Los puertos de administración difieren de los puertos de tráfico. Los transceptores extraíbles difieren de los puertos eléctricos fijos. La entrega de energía cambia lo que un cable puede hacer. Los errores van desde un teléfono mudo hasta un bloqueo de administración durante una ventana de cambio.
:::

## Lo que necesita saber

### Puertos de tráfico: Ethernet, fibra y bahías SFP

Los puertos Ethernet fijos transportan tráfico de cobre a través de tomas RJ-45. Las velocidades abarcan desde Fast Ethernet hasta gigabit, multigigabit y cobre a 10 gigabits en hardware compatible. Los puertos de doble propósito combinan una toma de cobre con una ranura de fibra de modo que solo una ruta está activa, un diseño que confunde al personal que conecta ambas esperando agregación. Las agrupaciones del panel frontal a veces comparten etiquetas entre puertos adyacentes. Lea los números impresos en lugar de contar tomas a simple vista.

SFP es un estándar de transceptor conectable de factor de forma pequeño. Una bahía SFP acepta un módulo intercambiable en caliente por enlace para que un mismo diseño de switch sirva cobre, fibra multimodo, fibra monomodo u ópticas de largo alcance según la elección del módulo. SFP+ cubre clases de 10 gigabits y las familias QSFP cubren tasas agregadas mayores mediante cables divisorios u ópticas paralelas. El módulo instalado en la bahía decide el medio y la distancia. El cobre Cat6 mediante un transceptor eléctrico de estilo SFP obedece los límites de distancia del cobre. La fibra mediante la misma bahía obedece las reglas de la fibra. La bahía es intercambiable. El módulo es la especificación.

Los enlaces ascendentes merecen especial cuidado porque unen switches o conectan con entregas de proveedor. Los módulos SFP de fibra suelen servir enlaces entre edificios donde importan el aislamiento eléctrico y la distancia. Los enlaces ascendentes de cobre sirven conexiones cortas dentro del bastidor entre un switch y un router. Etiquete el tipo de módulo y el modo de fibra en el mapa de puertos. Un SFP de repuesto del modo equivocado en la bahía produce un enlace apagado que se comporta como una falla de cable hasta que se lee la etiqueta del módulo.

### Puertos de administración: consola, serial, USB y rutas auxiliares

El puerto de consola ofrece acceso local fuera de banda a la interfaz de línea de comandos con independencia del direccionamiento IP y del estado de la red. Los puertos de consola Cisco históricamente usan un conector tipo serial propietario con un cable plano azul a juego, ahora acompañado por puertos de consola USB en muchos modelos. El acceso por consola recupera contraseñas olvidadas, repara configuraciones corruptas y administra dispositivos durante interrupciones de red. Por lo tanto, la seguridad física protege el acceso por consola. Cualquiera que pueda conectarse a la consola controla la configuración del dispositivo.

Los puertos seriales aparecen como interfaces heredadas, remanentes de entrega WAN serial y variantes seriales de consola según la época y el modelo. Los puertos AUX históricamente soportaban administración por módem. La administración moderna prefiere interfaces Ethernet de administración, secure shell sobre la red y plataformas de administración en la nube. Los puertos USB en switches y routers sirven para transferir archivos de imágenes de firmware, respaldos de configuración, recuperación de arranque y en ocasiones almacenamiento externo o adaptadores de módem celular para rutas fuera de banda. El almacenamiento USB guarda configuraciones sin cifrar en muchos diseños, por lo que aplican reglas de manejo.

Los puertos Ethernet de administración en algunos dispositivos permanecen separados del reenvío de tráfico y responden únicamente a subredes de administración. Las redes de administración fuera de banda mantienen alcanzables los switches durante incidentes de tráfico. Nombrar la ruta de administración en los tickets evita el error clásico de configurar una dirección IP de tráfico y perder luego las suposiciones de alcance a la consola. Guarde las configuraciones antes de experimentar. La consola es la red de seguridad que hace recuperable una resolución de problemas audaz.

### Puertos de alimentación y suministro PoE

Power over Ethernet entrega energía eléctrica y datos sobre el mismo cableado de par trenzado. Las generaciones del estándar aumentan la potencia disponible por puerto para puntos de acceso exigentes, cámaras motorizadas y teléfonos con pantalla. Un puerto PoE de switch alimenta un dispositivo conectado solo después de que la detección y la clasificación negocien el contrato, salvo que intervengan modos forzados heredados. El presupuesto PoE total del switch limita cuántos dispositivos de alto consumo pueden funcionar a plena carga de manera simultánea. Un teléfono que arranca y luego se reinicia bajo carga puede exceder el presupuesto después de que vecinos se conectaron al switch.

Los indicadores de puerto PoE y los contadores de administración pertenecen a los tickets de teléfonos y puntos de acceso. Verifique la categoría del cable y el estado de los pares porque pares dañados que pasan datos a baja velocidad pueden fallar en la entrega de energía. Verifique el consumo del dispositivo frente al presupuesto. Verifique el estado de energía del puerto en la interfaz de administración con guía del ingeniero. Los inyectores intermedios añaden PoE a switches sin PoE para dispositivos individuales. Los divisores extraen energía para dispositivos finales sin PoE, con advertencias sobre coincidencia de tensión en los manuales.

Los puertos de alimentación de red completan el panorama. La entrada de CA y los cables de alimentación extraíbles alimentan la fuente del dispositivo. Los modelos alimentados en CC sirven en contextos de telecomunicaciones y vehículos. Las fuentes redundantes comparten carga o quedan en espera según el diseño. La secuencia de encendido tras cortes puede sobrecargar circuitos cuando todas las fuentes toman corriente de arranque a la vez. El restablecimiento escalonado en bastidores grandes es tarea de instalaciones coordinada con planes de red. El conocimiento de energía en el panel frontal incluye saber qué cable pertenece a qué etiqueta de fuente.

## Cómo funciona en la práctica

Conecte un portátil por consola para recuperación mientras la red de tráfico está caída y luego conecte un enlace ascendente identificando el tipo de módulo SFP instalado.

```
Concepto de sesión de consola en Terminal
screen /dev/ttyUSB0 9600

Enumeración de puertos serie en Linux
ls /dev/ttyUSB*
Se omitieron las líneas finales de dmesg en las notas del ticket

Entrada de mapa de puertos
Módulo multimodo SFP LC instalado en Gi1/1/1
Gi1/0/48, toma de teléfono con PoE y RJ-45.
```

El acceso por terminal mediante el dispositivo serial USB alcanza la consola sin ninguna ruta IP. La entrada del mapa de puertos registra que Gi1/1/1 espera fibra porque el módulo instalado es óptico, mientras que Gi1/0/48 espera cobre con alimentación. Las decisiones de parcheo siguen la evidencia de módulo y etiqueta en lugar de suposiciones por la forma del zócalo. Un enlace ascendente de fibra apagado comienza entonces con comprobaciones de modo, polaridad y conector. Un teléfono muerto comienza con comprobaciones de presupuesto PoE y pares de cable. Cada clase de puerto tiene una primera pregunta.

| Clase de puerto | Transporta | Conector típico | Primera pregunta |
| --- | --- | --- | --- |
| Consola | Sesión de administración | Estilo serial o USB | ¿Puedo acceder a la CLI si cae la red? |
| Tráfico Ethernet | Tramas sobre cobre | RJ-45 | ¿Está el enlace activo a la velocidad diseñada? |
| Bahía SFP | Tráfico según módulo | Módulo con cara LC, SC o RJ-45 | ¿Qué módulo está instalado? |
| Dispositivo USB | Archivos, imágenes, recuperación | Toma tipo USB | ¿Qué permite la política aquí? |
| Ethernet PoE | Tráfico más alimentación | RJ-45 con estado de energía | ¿Son adecuados el presupuesto y el suministro? |

:::predict Un teléfono de escritorio conectado a Gi1/0/48 se reinicia repetidamente aunque tiene enlace, y el puerto está marcado como PoE. ¿Qué debería revisar con el ingeniero?
Revisa el estado de alimentación del puerto, el estado de los pares del cable y el presupuesto PoE disponible del switch, porque un enlace de datos por sí solo no demuestra que la alimentación sea estable.
:::
```oca-lab
{
  "id": "ccst-43-port-review",
  "type": "branch",
  "title": "Identifica la ruta del puerto",
  "start": "phone",
  "nodes": {
    "phone": {
      "prompt": "Un teléfono se reinicia al recibir carga en un puerto RJ-45 marcado como PoE. El enlace sigue activo. ¿Cuál es la siguiente comprobación útil con el ingeniero?",
      "choices": [
        {
          "label": "Mueve el cable a un puerto sin etiqueta y déjalo allí.",
          "verdict": "avoid",
          "outcome": "Se pierden el mapa de puertos y la evidencia de alimentación, y el servicio podría trasladarse al puerto equivocado.",
          "explain": "Registra el puerto etiquetado y comprueba la alimentación configurada antes de hacer cualquier cambio aprobado."
        },
        {
          "label": "Revisa el estado de alimentación del puerto, el estado del cable y el presupuesto PoE del switch.",
          "verdict": "best",
          "outcome": "La evidencia permite comprobar si la alimentación del teléfono es estable.",
          "explain": "Que el enlace de datos funcione no demuestra que el dispositivo reciba suficiente alimentación estable.",
          "next": "uplink"
        }
      ]
    },
    "uplink": {
      "prompt": "Un enlace ascendente de fibra sigue apagado después de volver a insertar el módulo. El mapa de puertos indica una ranura SFP, pero no se ha leído la etiqueta del módulo instalado. ¿Qué debería verificarse?",
      "choices": [
        {
          "label": "Lee el tipo de módulo y confirma el modo de fibra, el conector y la polaridad con respecto al extremo remoto.",
          "verdict": "best",
          "outcome": "Se comprueba el enlace físico con respecto a las especificaciones ópticas del módulo instalado.",
          "explain": "La ranura no determina el medio. Lo determinan el módulo instalado y la ruta de fibra correspondiente."
        },
        {
          "label": "Supón que todas las ranuras SFP admiten la misma ruta de fibra.",
          "verdict": "avoid",
          "outcome": "Una incompatibilidad de modo o de módulo puede mantener caído el enlace ascendente.",
          "explain": "El módulo instalado determina el medio, el modo y la distancia."
        }
      ]
    }
  }
}
```

### Ejemplo resuelto: elegir una ruta de consola segura

Durante una interrupción del servicio en el sitio, el switch no tiene una dirección de administración accesible. El mapa de puertos identifica un puerto de consola USB y el técnico tiene el kit de consola aprobado. La sesión de consola proporciona acceso de administración local sin depender de la red de tráfico que ha fallado. Antes de conectarse, el técnico confirma la etiqueta del dispositivo y utiliza la configuración serial documentada. Registra en el ticket la hora de la sesión y las indicaciones del ingeniero. El cable de consola permanece conectado solo durante la tarea de recuperación aprobada; después se desconecta y se devuelve al almacenamiento controlado. Esta secuencia conserva la evidencia, mantiene bajo control la ruta física de administración y evita confundir una toma de consola con un puerto Ethernet para tráfico.

:::warning Errores comunes
- Conectar ambas mitades de un par de puertos de doble propósito esperando dos enlaces.
- Leer la bahía SFP e ignorar el tipo de módulo instalado.
- Dejar el acceso de consola físicamente expuesto en zonas públicas.
- Culpar a un teléfono antes de comprobar el presupuesto y la entrega PoE.
- Transportar archivos de configuración en medios USB sueltos sin política.
:::

:::exam-lens Enfoque del examen
- Los puertos de consola ofrecen acceso CLI fuera de banda.
- Ethernet fijo es cobre. Las bahías SFP aceptan módulos intercambiables.
- El módulo instalado decide medio, modo y distancia.
- USB sirve para imágenes, recuperación y archivos según política del modelo.
- PoE añade alimentación negociada dentro de un presupuesto de switch.
:::

## Resumen

- Las rutas de administración permanecen separadas de las rutas de tráfico en la planificación.
- Las etiquetas de módulos pertenecen a los mapas de puertos.
- Los puertos de doble propósito activan una sola ruta.
- Los kits de consola son infraestructura de recuperación, no estorbo.
- La evidencia de alimentación pertenece a los tickets de dispositivos finales.
