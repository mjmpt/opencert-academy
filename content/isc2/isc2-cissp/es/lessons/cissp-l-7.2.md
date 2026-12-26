---
id: cissp-l-7.2
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-7.2
lang: es
title: Realizar actividades de registro y monitorización
summary: Cómo trabajan juntos la gestión de registros, SIEM, SOAR, IDPS, la monitorización continua, la monitorización de salida, la inteligencia
  sobre amenazas y UEBA para detectar ataques, y cómo planificar qué registrar, conservar y revisar.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/92/r1/ipd
  title: SP 800-92 Rev. 1 (initial public draft), Cybersecurity Log Management Planning Guide (NIST)
  checked: 2026-11-25
  expect:
  - log management
- url: https://csrc.nist.gov/glossary/term/security_information_and_event_management
  title: Security information and event management (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - event management
- url: https://csrc.nist.gov/glossary/term/user_and_entity_behavior_analytics
  title: User and entity behavior analytics (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - behavior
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
Una aseguradora se entera por un socio de que los datos de sus clientes se venden en un foro criminal. La investigación demuestra que los atacantes estuvieron dentro durante 74 días. Entraron con una contraseña de VPN robada, crearon una cuenta de administrador nueva, comprimieron datos en un servidor de archivos y los enviaron por HTTPS por la noche. Cada uno de esos pasos quedó registrado en algún sitio. Nadie lo miró: los registros de la VPN se quedaron en el equipo, los registros del controlador de dominio se sobrescribían a los tres días y el SIEM solo recibía registros del cortafuegos. El consejo pregunta cómo se puede prevenir esto. La respuesta es un programa de registro y monitorización, no otra herramienta.
:::

## Lo que necesita saber
### Primero, la gestión de registros

La monitorización depende de registros que existen, se recopilan, son fiables y se conservan el tiempo suficiente. La guía de gestión de registros de NIST trata esto como un trabajo de planificación:

- **Qué registrar**: eventos de autenticación, cambios de privilegios, creación de cuentas, acceso a datos sensibles, cambios de configuración, alertas de herramientas de seguridad, conexiones de red en los límites y consultas DNS.
- **Dónde recopilar**: envíe los registros a una plataforma central, para que un atacante en un sistema no pueda borrar la única copia.
- **Sincronización horaria**: todas las fuentes usan NTP, de modo que los eventos de distintos sistemas se alineen.
- **Integridad**: proteja los registros frente a cambios, con acceso restringido, almacenamiento de escritura única o hashes.
- **Retención**: conserve los registros el tiempo suficiente para las investigaciones y los requisitos legales; tres días nunca son suficientes.
- **Privacidad**: los registros contienen datos personales, así que su acceso y su retención siguen las normas de privacidad.

### SIEM

Un sistema de **gestión de información y eventos de seguridad (SIEM)** recopila registros de muchas fuentes, los normaliza, correlaciona los eventos entre fuentes y genera alertas. La correlación es lo que faltó en el escenario, porque solo había datos del cortafuegos. Una regla como "inicio de sesión en la VPN desde un país nuevo seguido de la creación de una cuenta de administrador en menos de una hora" necesita registros de la VPN y del directorio en el mismo sitio.

### SOAR

Las herramientas de **orquestación, automatización y respuesta de seguridad (SOAR)** ejecutan playbooks: enriquecen las alertas con contexto, abren tickets y pueden realizar acciones como desactivar una cuenta o aislar un equipo. SOAR acelera la respuesta y reduce el trabajo repetitivo de los analistas, pero las acciones automatizadas necesitan pruebas cuidadosas y reglas de aprobación.

### IDS e IPS

Los **sistemas de detección de intrusiones (IDS)** detectan y alertan; los **sistemas de prevención de intrusiones (IPS)** se colocan en línea y pueden bloquear. Funcionan en redes (NIDS, NIPS) o en equipos (HIDS, HIPS). Los métodos de detección son **basados en firmas** (patrones conocidos; pocos falsos positivos, pero no detectan ataques nuevos) y **basados en anomalías o comportamiento** (desviaciones respecto a una línea base; pueden detectar ataques nuevos, pero generan más falsos positivos). Las herramientas de detección y respuesta en los equipos (EDR) amplían la detección en los equipos con funciones de investigación y respuesta.

### Monitorización continua

La monitorización continua significa una conciencia permanente, casi en tiempo real, del estado de la seguridad: vulnerabilidades, desviaciones de configuración, amenazas y rendimiento de los controles. Convierte la monitorización de un proyecto ocasional en una rutina.

### Monitorización de salida

La **monitorización de salida** observa el tráfico que sale de la organización. Busca subidas grandes o inusuales, conexiones a destinos nuevos o sospechosos, túneles DNS y datos que coinciden con patrones sensibles. Las herramientas de **prevención de pérdida de datos (DLP)** inspeccionan el contenido que sale por el correo, la web y los equipos finales. En el escenario, una gran transferencia saliente desde un servidor de archivos por la noche fue la señal más clara.

### Inteligencia sobre amenazas

La **inteligencia sobre amenazas** proporciona información sobre adversarios, sus técnicas e indicadores, como direcciones IP maliciosas, dominios y hashes de archivos. Puede ser estratégica (tendencias para los responsables), operativa (campañas), táctica (técnicas) o técnica (indicadores). La inteligencia hace que las reglas de detección sean más pertinentes y ayuda a priorizar las alertas. La caza de amenazas usa la inteligencia y las hipótesis para buscar atacantes que no dispararon alertas.

### UEBA

El análisis del comportamiento de usuarios y entidades (**UEBA**) construye líneas base del comportamiento normal de usuarios, equipos y cuentas de servicio, y marca las desviaciones: un usuario que descarga muchos más archivos de lo habitual, una cuenta de servicio que inicia sesión de forma interactiva, inicios de sesión a horas inusuales. UEBA ayuda a detectar a personas internas y atacantes que usan credenciales válidas.

### Comparación

| Capacidad | Pregunta principal que responde |
|---|---|
| Gestión de registros | ¿Tenemos registros fiables de lo que ocurrió? |
| SIEM | ¿Qué eventos de distintos sistemas están relacionados y necesitan atención? |
| SOAR | ¿Cómo respondemos de forma rápida y coherente? |
| IDS / IPS | ¿Hay tráfico de ataque conocido o anómalo, y podemos bloquearlo? |
| Monitorización de salida y DLP | ¿Están saliendo datos que no deberían salir? |
| Inteligencia sobre amenazas | ¿Quién es probable que nos ataque y cómo? |
| UEBA | ¿Alguien se comporta de forma distinta a como suele hacerlo? |

## Cómo funciona en la práctica

### Reconstruir el programa de la aseguradora

```text
Fuentes añadidas al SIEM: VPN, controladores de dominio, IdP en la nube, servidores de archivos
  (auditoría), EDR, proxy, DNS, cortafuegos, pasarela de correo, PAM
Retención: 90 días consultables, 1 año archivado (revisión jurídica confirmada)
Tiempo: NTP en todas las fuentes; el SIEM alerta de las fuentes que dejan de enviar
Casos de uso de detección (los primeros 10):
  1. Inicio de sesión en la VPN desde un país nuevo + dispositivo nuevo
  2. Nuevo miembro de grupos privilegiados sin ticket de cambio
  3. Cuenta creada por un administrador que no es de IAM
  4. Archivos comprimidos grandes creados en servidores de archivos
  5. Transferencia saliente de más de 2 GB desde un servidor a un destino nuevo
  6. Inicio de sesión interactivo de una cuenta de servicio
  7. Desplazamiento imposible de cualquier usuario
  8. Indicadores maliciosos conocidos procedentes de los feeds de inteligencia sobre amenazas
  9. Alertas EDR de gravedad alta
 10. Fuente de registros silenciosa durante más de 1 hora
Playbook SOAR para el caso de uso 2: enriquecer con la consulta de tickets; si no hay ticket,
  desactivar la cuenta afectada y avisar al analista de guardia
```

### Comprobar que la detección funciona

Cada trimestre, el equipo ejecuta pasos simulados de un atacante y comprueba qué casos de uso se dispararon, con qué rapidez y si un analista actuó.

:::predict El SIEM recibe eventos del cortafuegos, pero los registros de auditoría del directorio dejan de llegar cada tarde y la alerta de nuevas cuentas privilegiadas depende de ambas fuentes. ¿Qué debe hacer el responsable de supervisión antes de ajustar la alerta?
El responsable debe restablecer y verificar la recopilación de registros del directorio, comprobar la sincronización horaria y la retención, y generar una alerta si alguna fuente deja de informar en el futuro. La regla no puede correlacionar un cambio de privilegios con un evento perimetral cuando falta una fuente. Los analistas deben probar el recorrido completo mediante un cambio de cuenta aprobado en una ventana controlada, confirmar que el evento aparece con la marca de tiempo correcta y documentar quién recibe la alerta. El equipo debe proteger el acceso a los registros centralizados para que un administrador del sistema supervisado no pueda borrar discretamente la única evidencia. Solo después de comprobar la calidad de los datos deben los analistas ajustar los umbrales y revisar los falsos positivos. Una medida útil del servicio es el porcentaje de fuentes requeridas que informan según el calendario, junto con el tiempo de respuesta a las alertas. Así se hace visible el estado de la supervisión, en vez de dar por hecho que un conector instalado funciona. Compare el último evento del directorio en el origen con el último recibido por el SIEM. Guarde ambas marcas de tiempo en el registro del incidente para que el siguiente turno pueda confirmar que se cerró la brecha.
:::

```oca-lab
{
  "id": "cissp-72-log-triage",
  "type": "branch",
  "title": "Restablezca la evidencia útil para la supervisión",
  "start": "source",
  "nodes": {
    "source": {
      "prompt": "La alerta de cuentas privilegiadas necesita eventos del directorio y del cortafuegos, pero los registros del directorio dejan de llegar a las 18:00. ¿Cuál es la primera medida?",
      "choices": [
        {
          "label": "Baje el umbral de la alerta para compensar los eventos que faltan.",
          "verdict": "avoid",
          "outcome": "La evidencia que falta sigue sin estar disponible.",
          "explain": "Cambiar los umbrales no sustituye una fuente que dejó de informar."
        },
        {
          "label": "Revise el recopilador del directorio y restablezca la entrega verificada.",
          "verdict": "best",
          "outcome": "La regla podrá usar las dos fuentes de eventos requeridas.",
          "explain": "La correlación depende de datos completos y oportunos.",
          "next": "alert"
        }
      ]
    },
    "alert": {
      "prompt": "Se restableció la recopilación. ¿Cómo debe confirmar el equipo que la alerta funciona?",
      "choices": [
        {
          "label": "Dé por hecho que el estado del conector demuestra que la alerta es eficaz.",
          "verdict": "avoid",
          "outcome": "El equipo no tiene evidencia de que la correlación o el enrutamiento funcionen.",
          "explain": "Un conector en buen estado no basta para probar el caso de uso."
        },
        {
          "label": "Realice un cambio de prueba aprobado y verifique el evento, la marca de tiempo, la alerta y el enrutamiento al analista.",
          "verdict": "best",
          "outcome": "Queda demostrado el recorrido completo de detección.",
          "explain": "Una prueba controlada verifica conjuntamente los datos y la respuesta."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Comprar un SIEM antes de decidir qué registrar.** Sin las fuentes adecuadas, la correlación no encuentra nada.
- **Retención corta.** Los atacantes suelen quedarse semanas; los registros deben sobrevivirles.
- **Relojes sin sincronizar.** Las cronologías se vuelven imposibles de construir.
- **Avalanchas de alertas sin ajustar.** Los analistas ignoran las reglas ruidosas; ajústelas y priorícelas.
- **Ignorar el tráfico de salida.** La exfiltración suele ser el paso más visible.
- **No monitorizar el propio sistema de monitorización.** Las fuentes de registros silenciosas deben generar alertas.
:::

:::exam-lens Enfoque del examen
- Describa las necesidades de gestión de registros: fuentes, centralización, sincronización horaria, integridad y retención.
- Explique la correlación de un SIEM, la automatización de SOAR y los métodos de detección de IDS/IPS.
- Explique la monitorización de salida, DLP y UEBA para detectar el robo de datos y a personas internas.
- Describa los tipos de inteligencia sobre amenazas y su uso en la detección y la caza.
:::

## Resumen

- La monitorización empieza con buenos registros: las fuentes adecuadas, recopilación centralizada, relojes sincronizados, integridad protegida y retención suficiente.
- El SIEM correlaciona eventos de distintas fuentes; SOAR automatiza los playbooks de respuesta.
- La detección basada en firmas encuentra ataques conocidos; la detección de anomalías puede encontrar los nuevos.
- La monitorización de salida y DLP vigilan los datos que salen de la organización.
- La inteligencia sobre amenazas y UEBA hacen la detección pertinente y detectan el uso indebido de cuentas válidas.
- Pruebe la detección con regularidad y genere alertas cuando una fuente de registros se queda en silencio.
