---
id: cc-l-1.2
exam: isc2-cc
exam_version: exam outline effective 2026-09-01
objective_ids:
- cc-1.2
lang: es
title: 'Gestión de riesgos: activos, amenazas, vulnerabilidades, probabilidad, impacto y tratamiento'
summary: El vocabulario del riesgo (activo, amenaza, vulnerabilidad, probabilidad, impacto), cómo funciona una evaluación de riesgos cualitativa y sencilla, las cuatro formas de tratar un riesgo, y cómo el apetito y la tolerancia al riesgo guían la elección.
sources:
- url: https://csrc.nist.gov/glossary/term/risk
  title: Risk (NIST CSRC glossary)
  checked: 2026-12-23
  expect:
  - risk
- url: https://csrc.nist.gov/glossary/term/risk_assessment
  title: Risk assessment (NIST CSRC glossary)
  checked: 2026-12-23
  expect:
  - risk assessment
- url: https://csrc.nist.gov/glossary/term/risk_tolerance
  title: Risk tolerance (NIST CSRC glossary)
  checked: 2026-12-23
  expect:
  - risk tolerance
- url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
  title: SP 800-30 Rev. 1, Guide for Conducting Risk Assessments (NIST)
  checked: 2026-12-23
  expect:
  - risk assessments
---

:::brief Un servidor sin parche obliga a documentar una decisión de riesgo
Una cadena regional de panaderías con 12 tiendas recibe pedidos en línea a través de una tienda web que funciona en un solo servidor alquilado. El dueño tiene un presupuesto pequeño de TI y una larga lista de preocupaciones tras leer un boletín reciente del sector: ransomware, fraude con tarjetas, un incendio en la oficina central, un empleado descontento, una laptop que falla. El nuevo coordinador de TI no puede arreglarlo todo a la vez. Se le pide una lista priorizada para la próxima reunión de la junta: qué riesgos importan más y qué hacer con cada uno.
:::

## Conectar activos, amenazas, vulnerabilidades, probabilidad e impacto

### El vocabulario del riesgo

- **Activo**: cualquier cosa de valor para la organización. Datos (pedidos de clientes, recetas), sistemas (el servidor de la tienda web), personas, edificios, reputación.
- **Amenaza**: cualquier cosa que pueda causar daño a un activo. Las fuentes de amenaza pueden ser adversarias (delincuentes, internos maliciosos), accidentales (un error del personal), estructurales (falla de hardware) o ambientales (incendio, inundación).
- **Vulnerabilidad**: una debilidad que una amenaza podría explotar. Un servidor web sin parches, una contraseña débil, la falta de copias de seguridad, una sala de servidores sin sistema de supresión de incendios.
- **Probabilidad**: qué tan probable es que una amenaza explote una vulnerabilidad en un periodo determinado.
- **Impacto**: cuánto daño resulta si ocurre, en dinero, tiempo de inactividad, sanciones legales o reputación.
- **Riesgo**: la combinación de probabilidad e impacto. NIST describe el riesgo como una medida de cuánto se ve amenazada una entidad por un evento potencial, en función del impacto y la probabilidad.

Una amenaza sin una vulnerabilidad correspondiente, o una vulnerabilidad que ninguna amenaza puede alcanzar, genera poco riesgo. El riesgo existe donde ambas se encuentran con un activo de valor.

### Evaluación de riesgos

Una **evaluación de riesgos** identifica, estima y prioriza los riesgos. Un proceso sencillo:

1. **Identificar los activos** y su valor para el negocio.
2. **Identificar amenazas y vulnerabilidades** para cada activo.
3. **Estimar la probabilidad y el impacto**, a menudo en una escala como baja, media o alta.
4. **Determinar el riesgo** combinando ambos, por ejemplo en una matriz de 3 por 3 o de 5 por 5.
5. **Priorizar** para que los riesgos más altos reciban atención primero.

Las evaluaciones pueden ser **cualitativas** (calificaciones como alta, media, baja; rápidas y útiles para equipos pequeños) o **cuantitativas** (valores monetarios, como la pérdida anual esperada; más precisas pero que requieren buenos datos). Muchas organizaciones usan una combinación de ambas.

### Tratamiento del riesgo

Una vez evaluado un riesgo, la organización decide cómo tratarlo. Hay cuatro opciones clásicas:

- **Mitigar (reducir)**: aplicar controles para bajar la probabilidad o el impacto. Parchear el servidor, agregar MFA, instalar supresión de incendios.
- **Transferir (compartir)**: trasladar parte del impacto financiero a otra parte, normalmente mediante un **seguro** o un contrato. El riesgo no desaparece, y el daño a la reputación normalmente no puede transferirse.
- **Evitar**: dejar de realizar la actividad que genera el riesgo. Por ejemplo, dejar de almacenar números de tarjeta y usar un proveedor de pagos.
- **Aceptar**: asumir el riesgo a sabiendas, sin más acciones, porque tratarlo cuesta más que la pérdida esperada o el riesgo está dentro de la tolerancia. La aceptación debe ser una decisión documentada de alguien con autoridad, no una omisión.

Después del tratamiento siempre queda cierto **riesgo residual**. El objetivo es llevarlo a límites aceptables, no a cero.

### Apetito y tolerancia al riesgo

- **Apetito de riesgo**: la cantidad y el tipo amplios de riesgo que una organización está dispuesta a asumir o mantener para alcanzar sus objetivos. Una startup puede tener un apetito alto; un hospital, uno bajo.
- **Tolerancia al riesgo**: el nivel aceptable de variación para un objetivo o riesgo específico, por ejemplo "no más de cuatro horas de inactividad de la tienda web por trimestre".

La dirección establece el apetito y la tolerancia. El personal de seguridad los usa para decidir qué riesgos necesitan tratamiento.

### Registros de riesgos y revisión continua

Un **registro de riesgos** anota cada riesgo con su descripción, responsable, calificaciones, tratamiento elegido y estado. Los riesgos cambian a medida que evolucionan las amenazas y cambia el negocio, por eso el registro se revisa con regularidad y no se llena una sola vez.

### Riesgos de la IA

Las nuevas herramientas de IA agregan riesgos al registro: personal que pega recetas confidenciales en un chatbot público, un asistente de IA que toma decisiones erróneas sobre pedidos, o un proveedor que usa datos de clientes para entrenar sus modelos. Se evalúan de la misma forma: activo, amenaza, vulnerabilidad, probabilidad, impacto.

### Quién es responsable de un riesgo

Cada riesgo del registro necesita un **responsable del riesgo**: un gerente con la autoridad y el presupuesto para decidir sobre el tratamiento. El personal de seguridad asesora y mide, pero el dueño de negocio del activo decide. Cuando el riesgo de la tienda web de la panadería se califica como alto, el responsable es el jefe de ventas en línea, no el coordinador de TI.

```oca-lab
{
  "id": "cc-l-1-2-risk-treatment",
  "type": "branch",
  "title": "Seleccionar un tratamiento de riesgo para un servicio heredado",
  "prompt": "Una unidad de negocio depende de un servidor de informes sin parches con vulnerabilidades de alto impacto. Evalúe las opciones.",
  "trademark": "Simulación en navegador alineada con el esquema oficial del examen ISC2 Certified in Cybersecurity (CC). ISC2 y Certified in Cybersecurity son marcas comerciales de ISC2, Inc. OpenCert Academy no está afiliada a ISC2.",
  "start": "assess",
  "nodes": {
    "assess": {
      "prompt": "El parche del proveedor se retrasa 60 días. ¿Qué opción reduce la probabilidad de inmediato sin detener la nómina?",
      "choices": [
        {
          "label": "Mitigar con aislamiento de red, acceso restringido y monitorización reforzada",
          "next": "residual",
          "verdict": "best",
          "outcome": "La exposición disminuye mientras la operación continúa durante la transición",
          "explain": "La mitigación aplica controles compensatorios para reducir probabilidad o impacto."
        },
        {
          "label": "Aceptar el riesgo de manera informal sin aprobación directiva",
          "verdict": "avoid",
          "outcome": "La exposición de alto impacto queda sin documentar ni aprobar",
          "explain": "La aceptación requiere aprobación formal de la dirección autorizada."
        }
      ]
    },
    "residual": {
      "prompt": "Los controles compensatorios están activos, pero queda riesgo. ¿Qué debe registrar el equipo?",
      "choices": [
        {
          "label": "Documentar el riesgo residual, el responsable y la fecha de revisión del parche",
          "verdict": "best",
          "outcome": "La dirección realiza un seguimiento transparente del riesgo pendiente",
          "explain": "Siempre queda riesgo residual tras aplicar controles y debe controlarse formalmente."
        },
        {
          "label": "Cerrar el ticket de riesgo de forma definitiva tras añadir una regla de firewall",
          "verdict": "avoid",
          "outcome": "El equipo pierde visibilidad sobre la vulnerabilidad sin corregir",
          "explain": "Los controles compensatorios no eliminan la necesidad de vigilar y remediar."
        }
      ]
    }
  }
}
```

## Documentar opciones de tratamiento y riesgo residual

El coordinador de TI elabora un registro de riesgos breve para la junta:

```text
ID  Activo            Amenaza / vulnerabilidad                         P   I   Riesgo Tratamiento
R1  Servidor tienda   Ransomware por CMS sin parchear, sin copia offline  A   A   Alto   Mitigar: parchear, copias offline, MFA
R2  Datos de tarjetas Fraude; la tienda guarda números de tarjeta         M   A   Alto   Evitar: pasar a página de pago alojada
R3  Oficina central   Incendio; sin copia externa de la contabilidad      B   A   Medio  Mitigar + transferir: copia en la nube, seguro
R4  Recetas           Fuga interna por personal que se va                 B   M   Bajo   Mitigar: acceso por necesidad, lista de salida
R5  Laptops tiendas   Falla de hardware                                  M   B   Bajo   Aceptar: laptop de repuesto en cada región
R6  Datos de pedidos  El personal pega datos en un chatbot público de IA  M   M   Medio  Mitigar: política, herramienta de IA aprobada
Responsable nombrado para cada riesgo; revisión cada trimestre
```

### Explicar las decisiones

La junta pregunta por qué los datos de tarjetas están en "evitar" y no en "mitigar". El coordinador explica que asegurar los números de tarjeta almacenados según los estándares del sector sería caro, mientras que una página de pago alojada significa que la panadería nunca ve los números. El riesgo no necesita gestionarse porque la actividad se detiene. En cuanto a las laptops, una de repuesto en cada región cuesta menos que cualquier control, así que la junta firma una aceptación.

### Riesgo residual

Incluso después de parchear y de hacer copias de seguridad, el ransomware sigue siendo posible. El coordinador registra el riesgo residual como medio, contrata un seguro cibernético y programa una prueba de restauración para comprobar que las copias realmente funcionarían.

### Hacer que el registro se pueda revisar

Un registro de riesgos solo es útil si otro gerente puede entender por qué se eligieron una calificación y un tratamiento. Para el servidor de la panadería, anote primero el activo y el servicio de negocio. Después indique la amenaza, la debilidad, el periodo evaluado y el daño posible. Añada las evidencias que respaldan la calificación de probabilidad, como el aviso de parches del proveedor o el resultado de la última prueba de restauración. Separe los hechos observados de las estimaciones. Una calificación de impacto alto debe describir una consecuencia que el negocio reconozca, como la indisponibilidad de pedidos en línea o la exposición de datos de clientes, en vez de limitarse a decir «grave».

La persona responsable del riesgo debe registrar la decisión y el riesgo residual. Si el aislamiento es la mitigación provisional mientras no haya un parche, indique qué rutas de red se bloquean, quién aprobó la excepción, cuándo se volverá a evaluar el parche y qué evento exige una revisión anticipada. Una prueba de restauración comprueba si funciona el control de copias de seguridad; una póliza cubre solo determinadas pérdidas económicas y no restaura el servicio ni elimina la vulnerabilidad. Revise el registro tras un cambio importante del sistema, una prueba fallida, un nuevo aviso del proveedor o un cambio de negocio que altere el valor del activo. Así, la lista se convierte en un registro de decisiones con evidencias y próximos pasos, no en una clasificación puntual.

:::predict Una empresa contrata un seguro cibernético frente a pérdidas por ransomware. ¿Qué tratamiento es y elimina la vulnerabilidad?
Es transferencia de riesgo. Desplaza parte del impacto financiero, pero no elimina la vulnerabilidad ni la interrupción operativa.
:::

:::warning No confundir aceptar un riesgo con ignorar un hallazgo
- **Confundir amenaza y vulnerabilidad.** La amenaza es el atacante o el evento. La vulnerabilidad es la debilidad.
- **Pensar que transferir elimina el riesgo.** El seguro cubre dinero, no reputación ni tiempo de inactividad.
- **Aceptar por defecto.** La aceptación debe ser una decisión documentada de una persona autorizada.
- **Buscar un riesgo cero.** El riesgo residual siempre permanece.
- **Hacer una evaluación una vez y nunca actualizarla.**
:::

:::exam-lens Elegir el tratamiento acorde al apetito de riesgo del negocio
- Definir activo, amenaza, vulnerabilidad, probabilidad, impacto y riesgo.
- Describir los pasos de una evaluación de riesgos y los métodos cualitativo frente a cuantitativo.
- Elegir entre mitigar, transferir, evitar y aceptar para un escenario.
- Explicar el apetito de riesgo, la tolerancia al riesgo y el riesgo residual.

Puntos clave:

- El riesgo combina la probabilidad y el impacto de que una amenaza explote una vulnerabilidad en un activo.
- Las evaluaciones identifican, califican y priorizan los riesgos.
- Los tratamientos son mitigar, transferir, evitar y aceptar.
- El apetito y la tolerancia, fijados por la dirección, guían qué riesgos requieren acción.
- El riesgo residual permanece y se registra en un registro de riesgos.
:::
