---
id: cc-l-1.4
exam: isc2-cc
exam_version: exam outline effective 2026-09-01
objective_ids:
- cc-1.4
lang: es
title: 'Controles de seguridad: técnicos, administrativos y físicos, y qué hace cada uno'
summary: Cómo clasificar cualquier control de seguridad por categoría (técnico, administrativo, físico) y por función (preventivo, detectivo, correctivo, disuasivo, compensatorio, de recuperación), y cómo combinar controles para la defensa en profundidad.
sources:
- url: https://csrc.nist.gov/pubs/sp/800/111/final
  title: "NIST Guide to Storage Encryption Technologies for End User Devices"
  checked: 2026-12-23
  expect: ["full disk encryption", "restrict access"]
- url: https://csrc.nist.gov/glossary/term/security_control
  title: Security control (NIST CSRC glossary)
  checked: 2026-12-23
  expect:
  - security control
- url: https://csrc.nist.gov/glossary/term/defense_in_depth
  title: Defense-in-depth (NIST CSRC glossary)
  checked: 2026-12-23
  expect:
  - defense
- url: https://csrc.nist.gov/glossary/term/compensating_security_control
  title: Compensating security control (NIST CSRC glossary)
  checked: 2026-12-23
  expect:
  - compensating
---

:::brief Controles en capas protegen un portátil con datos de ensayos clínicos
Una universidad guarda datos sensibles de ensayos clínicos en un laboratorio. Después de que robaran de una oficina un portátil sin cifrar, el informe de auditoría enumera doce «brechas de control» en el laboratorio. La responsable del laboratorio, una científica sin formación en seguridad, le pide al responsable de seguridad de TI que le explique qué es realmente un "control", por qué los auditores siguen usando palabras como "detectivo" y "compensatorio", y cómo decidir qué brechas cerrar primero.
:::

## Clasificar controles técnicos, administrativos y físicos

### Qué es un control

Un **control de seguridad** es una salvaguarda o contramedida que protege la confidencialidad, la integridad o la disponibilidad de un sistema y de su información. Los controles reducen el riesgo al bajar la probabilidad, el impacto o ambos. Una cerradura, una regla de contraseñas, una cámara de seguridad, una copia de seguridad y una sesión de capacitación son todos controles.

Los controles se describen de dos formas: por **categoría** (qué tipo de cosa es) y por **función** (qué hace).

### Categorías de controles

- **Controles técnicos (lógicos)**: implementados en hardware o software. Ejemplos: cifrado, cortafuegos, MFA, listas de control de acceso, antivirus, sistemas de detección de intrusiones.
- **Controles administrativos (de gestión)**: políticas, procedimientos y medidas centradas en las personas. Ejemplos: políticas de seguridad, verificación de antecedentes, capacitación en concienciación de seguridad, separación de funciones, evaluaciones de riesgos.
- **Controles físicos**: protegen edificios, salas y equipos. Ejemplos: cerraduras, lectores de credenciales, cercas, guardias, cámaras, candados de cable para laptops, supresión de incendios.

Algunos marcos también usan controles **operativos** para los procedimientos diarios que realizan las personas, como las copias de seguridad y el manejo de incidentes. En el examen CC, las tres categorías anteriores son el núcleo.

### Funciones de los controles

- **Preventivo**: detiene un incidente antes de que ocurra. Una regla de cortafuegos, una puerta cerrada, la MFA.
- **Detectivo**: identifica un incidente durante o después de que ocurre. Registros, alarmas, cámaras revisadas por personal, detección de intrusiones.
- **Correctivo**: corrige o limita el daño después de un incidente. Restaurar desde una copia de seguridad, parchear la falla explotada, poner en cuarentena un malware.
- **Disuasivo**: desalienta a alguien a intentarlo. Avisos de advertencia, cámaras visibles, un letrero de "esta zona está monitoreada".
- **De recuperación**: restablece las operaciones normales después de un evento grave. Sitios de recuperación ante desastres, copias de seguridad, sistemas reconstruidos. A menudo se agrupa con lo correctivo.
- **Compensatorio**: un control alternativo que se usa cuando el control principal no es posible o no es práctico, y que ofrece una protección similar. Ejemplo: una máquina antigua del laboratorio no puede ejecutar cifrado de disco completo, así que se guarda en una sala cerrada, desconectada de la red y registrada en un inventario.

Un mismo control puede tener más de una función. Una cámara visible es a la vez disuasiva y detectiva.

### Defensa en profundidad

La **defensa en profundidad** superpone varios controles de distintos tipos, para que si uno falla, los demás sigan protegiendo el activo. Para el laboratorio:

- Físico: acceso con credencial al laboratorio, candados de cable en las laptops.
- Técnico: cifrado de disco completo, MFA, datos almacenados en un servidor seguro en lugar de en laptops.
- Administrativo: política de manejo de datos, capacitación, revisión trimestral de accesos.

Un atacante que roba una laptop (saltándose el control físico) aún se enfrenta al cifrado (técnico). Un miembro del personal que ignora la política (fallo administrativo) queda al descubierto gracias a los registros (técnico, detectivo).

### Elegir y evaluar controles

Los buenos controles se eligen según el riesgo: los activos más valiosos y los riesgos más altos reciben las capas más fuertes. Los controles también tienen costos: dinero, tiempo e incomodidad. Un control que los usuarios evitan con frecuencia, como una regla de contraseñas tan compleja que todos la escriben en notas adhesivas, puede dar menos protección que uno más sencillo. Los controles también necesitan verificarse, por ejemplo revisando si los registros se leen de verdad.

### Controles relacionados con la IA

Los sistemas de IA también necesitan controles: técnicos (filtros de entrada y revisión de salidas en un chatbot, límites de acceso a los datos de entrenamiento), administrativos (una política de uso aceptable de la IA, revisión humana de las decisiones de la IA) y físicos (protección de los servidores que alojan los modelos).

### Controles y su costo

Todo control tiene un costo: precio de compra, tiempo del personal, capacitación y fricción para los usuarios. Una pregunta útil antes de agregar uno es "¿qué riesgo reduce este control, y en cuánto?" Un lector de credenciales en un depósito de papel para impresora probablemente sea un mal uso del dinero. El mismo lector en la sala de servidores es indispensable. Comparar el costo del control con la pérdida esperada que previene mantiene el gasto enfocado.

### Comprobar que los controles funcionan

Un control que existe en el papel puede no funcionar en la práctica. Los registros que nadie lee no detectan nada. Una copia de seguridad que nunca se restauró puede estar vacía. Los buenos programas prueban sus controles con regularidad: revisan las alertas de los registros, hacen pruebas de restauración, verifican las alarmas de las puertas y toman muestras de las revisiones de acceso. Los auditores llaman a esto probar la **eficacia operativa**, en contraste con el **diseño**. Un control bien diseñado que no opera da una falsa sensación de seguridad.

```oca-walkthrough
{
  "id": "cc-l-1-4-control-layers",
  "mode": "flow",
  "platform": "ISC2 Security Controls",
  "title": "Funciones de control de defensa en profundidad ante un incidente",
  "caption": "Combinar controles disuasorios, preventivos, detectivos y correctivos evita puntos únicos de fallo.",
  "trademark": "Diagrama ilustrativo alineado con el esquema oficial del examen ISC2 Certified in Cybersecurity (CC). ISC2 y Certified in Cybersecurity son marcas comerciales de ISC2, Inc. OpenCert Academy no está afiliada a ISC2.",
  "nodes": [
    {
      "id": "deter",
      "label": "Disuasorio",
      "sub": "Desalentar mal uso"
    },
    {
      "id": "prevent",
      "label": "Preventivo",
      "sub": "Bloquear accesos"
    },
    {
      "id": "detect",
      "label": "Detectivo",
      "sub": "Alertar y registrar"
    },
    {
      "id": "correct",
      "label": "Correctivo",
      "sub": "Restaurar operación"
    }
  ],
  "steps": [
    {
      "label": "1. Disuasión antes del acceso",
      "note": "Señalización, cámaras y políticas de uso aceptable desalientan infracciones.",
      "activeNodes": [
        "deter"
      ]
    },
    {
      "label": "2. Prevención en el límite",
      "note": "MFA, firewalls, tarjetas de acceso y mínimo privilegio frenan intentos no autorizados.",
      "activeNodes": [
        "prevent"
      ]
    },
    {
      "label": "3. Detección durante la actividad",
      "note": "Alertas SIEM, registros IDS y sensores detectan comportamientos sospechosos.",
      "activeNodes": [
        "detect"
      ]
    },
    {
      "label": "4. Corrección tras el impacto",
      "note": "Copias de seguridad, parches y respuesta a incidentes restauran los sistemas.",
      "activeNodes": [
        "correct"
      ]
    }
  ]
}
```

## Combinar capas preventivas, detectivas y correctivas

El responsable de seguridad convierte las brechas de la auditoría en una tabla:

```text
Brecha                                 Control                          Categoría      Función
Datos en laptops sin cifrar            Cifrado de disco completo        Técnico        Preventivo
Sin registro de quién abrió archivos   Registro de acceso + revisión    Técnico        Detectivo
Sin reglas de manejo de datos          Política de manejo de datos      Administrativo Preventivo/Disuasivo
Puerta del laboratorio abierta         Alarma si se sostiene > 30 s     Físico         Detectivo
PC analizadora antigua sin cifrado     Sala aislada y cerrada, registro Físico/Admin.  Compensatorio
Sin restauración probada               Prueba de restauración trimestral Administrativo Correctivo/Recuperación
Personal sin conciencia de riesgos     Capacitación anual               Administrativo Preventivo
```

### Priorizar

El responsable ordena las brechas por riesgo. El cifrado va primero. El cifrado de disco completo puede proteger los datos en reposo si el portátil estaba apagado y las credenciales y la clave de recuperación permanecen seguras. Notifica el robo y verifica el estado del equipo y de su protección antes de clasificar una posible exposición. El registro y la revisión vienen después, para que el laboratorio sepa quién accede a los datos. El control compensatorio de la máquina analizadora queda documentado y lo acepta la responsable del laboratorio, con un plan para reemplazar la máquina el año que viene.

### Mostrar la defensa en profundidad

A la responsable del laboratorio, el responsable explica las capas con un solo ejemplo. Si se roba otra laptop: la alarma de la puerta puede detectar la intrusión, el cifrado impide el acceso a los datos, la política significa que los datos no deberían haber estado en la laptop, y los registros muestran qué había en ella. Cuatro capas, cuatro oportunidades de detener el daño.

### Verificar el funcionamiento del control, no solo su diseño

El responsable debe convertir cada fila de auditoría en una prueba con una persona responsable y evidencias. La comprobación de diseño pregunta si el control podría tratar el riesgo; la operativa verifica si funcionó en una muestra o prueba definida. Para el registro de acceso, elija una cuenta de prueba autorizada, abra un archivo de muestra designado y confirme que el evento esperado aparece con la cuenta, el recurso y la hora. No consulte historiales clínicos reales fuera del alcance aprobado. Para la alarma de la puerta, use una ventana de prueba autorizada y anote si la alerta llegó a la persona asignada. Para el control de copias de seguridad, restaure una copia de prueba en una ubicación de prueba aislada y pida al responsable de los datos que confirme que los archivos previstos se pueden leer.

Anote fecha, alcance, resultado, persona revisora y excepciones. Una prueba fallida actualiza el riesgo con responsable y fecha para la próxima acción. Las categorías y funciones siguen siendo distintas al registrar el resultado: un registro de acceso es un control técnico y su función es detectiva; una prueba de restauración puede ser un proceso administrativo que verifica un control de recuperación. Una etiqueta no demuestra eficacia. Use el resultado para ajustar la capa, no marque el control como «terminado» solo por comprar un producto o publicar una política.

:::predict La formación de concienciación enseña al personal a reconocer correos de phishing. ¿Qué categoría de control es?
Es un control administrativo porque se apoya en personas, políticas y capacitación en lugar de hardware, software o barreras físicas.
:::

:::warning No depender de una sola categoría de control para activos críticos
- **Confundir categoría con función.** "Técnico" es lo que es; "preventivo" es lo que hace.
- **Llamar preventiva a una cámara.** Las cámaras disuaden y detectan; no impiden físicamente.
- **Usar un control compensatorio sin documentarlo.** Los auditores necesitan saber por qué falta el control principal.
- **Depender de un único control fuerte** en lugar de capas.
- **Olvidar los controles administrativos**, como la capacitación y las políticas.
:::

:::exam-lens Clasificar controles según su tipo de implementación y función
- Clasificar los controles como técnicos, administrativos o físicos.
- Clasificar los controles como preventivos, detectivos, correctivos, disuasivos, de recuperación o compensatorios.
- Explicar la defensa en profundidad con controles en capas.
- Reconocer cuándo es apropiado un control compensatorio.

Puntos clave:

- Los controles son salvaguardas que reducen el riesgo para la confidencialidad, la integridad y la disponibilidad.
- Categorías: técnicos, administrativos, físicos.
- Funciones: preventivo, detectivo, correctivo, disuasivo, de recuperación, compensatorio.
- La defensa en profundidad superpone controles distintos para que un solo fallo no exponga el activo.
- Elija los controles según el riesgo y compruebe que funcionan en la práctica.
:::
