---
id: sscp-l-6.6
exam: isc2-sscp
exam_version: exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)
objective_ids:
- sscp-6.6
lang: es
title: Seguridad de las comunicaciones inalámbricas
summary: La seguridad inalámbrica autentica usuarios y dispositivos antes de conceder acceso a la red. Las protecciones al estilo WPA3 y la autenticación
  empresarial sustituyen la debilidad de la frase compartida. La cobertura de radio se extiende más allá de los muros, por lo que la colocación
  y la potencia dan forma a la exposición. Los puntos de acceso fraudulentos y las redes gemelas maliciosas imitan señales confiables. La segmentación
  inalámbrica mantiene separados a invitados, dispositivos y sistemas sensibles.
origin: ai-draft
sources:
- url: https://standards.ieee.org/ieee/802.11/7028/
  title: IEEE 802.11, Wireless LAN (IEEE)
  checked: 2026-12-10
  expect:
  - '802.11'
- url: https://www.rfc-editor.org/rfc/rfc3748.txt
  title: RFC 3748, Extensible Authentication Protocol (IETF)
  checked: 2026-12-10
  expect:
  - Extensible Authentication Protocol (EAP)
- url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
  title: NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)
  checked: 2026-12-10
  expect:
  - Security and Privacy Controls for Information Systems and Organizations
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
Una red de invitados en la sala de espera de una clínica puede alcanzar el sistema de citas porque ambas usan la misma frase inalámbrica impresa en recepción. Un contratista informa también de un segundo nombre de red de la clínica con señal más fuerte en el aparcamiento, operado por nadie del personal. La gerencia pregunta si el cifrado inalámbrico por sí solo resuelve ambos problemas. Esta lección cubre la autenticación inalámbrica, la realidad de la radio, la detección de dispositivos fraudulentos y la segmentación para que la comodidad de invitados nunca se convierta en una vía hacia sistemas clínicos.
:::

## Lo que necesita saber

### Modelos de autenticación inalámbrica

Las redes inalámbricas autentican los endpoints antes de que las claves de cifrado protejan el tráfico. Los modos personales protegen una frase compartida, cómoda para hogares y redes pequeñas de invitados, pero cada titular comparte un secreto que se filtra y resiste la revocación. Los modos empresariales autentican a cada usuario o dispositivo mediante 802.1X con un servicio RADIUS, y asignan credenciales individuales, certificados y resultados de autorización a VLAN. WPA3 personal mejora la resistencia al adivinaje sin conexión con autenticación simultánea de iguales, y las variantes empresariales refuerzan aún más el intercambio de claves. La protección de tramas de gestión defiende frente a acciones falsificadas de desconexión. La frase de la clínica impresa para invitados no es un control para sistemas del personal, porque la posesión por cualquier visitante equivale a posesión por un atacante. Los enunciados de examen contrastan frases compartidas con certificados por usuario y apuntan a la autenticación empresarial para redes organizativas. El cifrado sin autenticación y autorización individuales resuelve solo parte del problema inalámbrico.

### Realidad de la radio y cobertura

Las ondas de radio ignoran muros y linderos. Los puntos de acceso colocados para cobertura interior sirven también aparcamientos, edificios vecinos y zonas de espera de pacientes. Los atacantes solo necesitan estar dentro del alcance para asociarse a redes abiertas o débilmente protegidas, sondear clientes u operar equipos fraudulentos. Los estudios de sitio mapean la señal en los límites, las elecciones de antena y la potencia de transmisión ajustan los tamaños de celda, y las áreas sensibles evitan lo inalámbrico por completo donde el cableado es práctico. El aislamiento de clientes impide que los dispositivos invitados hablen directamente entre sí. La planificación de bandas y canales reduce las excusas de interferencia para desactivar funciones de seguridad. La protección física importa porque un punto de acceso montado en el techo puede desconectarse y llevarse. Las pistas de examen que mencionan señal más fuerte fuera, frases impresas en recepción o alcanzabilidad desde la sala de espera apuntan a fallos de cobertura y segmentación. Diseñe el alcance de radio como un límite de seguridad, porque la física no respetará el plano de planta.

### Puntos fraudulentos y gemelos maliciosos

Los puntos de acceso fraudulentos son radios no autorizadas dentro del entorno, conectadas por personal servicial por comodidad o unidas a puertos vivos por atacantes. Las redes gemelas maliciosas suplantan nombres confiables desde equipos de atacantes y cosechan credenciales de clientes que se unen automáticamente a identificadores familiares. La detección compara el inventario autorizado con las radios observadas, busca enlaces ascendentes cableados inesperados, monitoriza anomalías de asociación de clientes y vigila nombres duplicados con hardware desconocido. La prevención de intrusiones inalámbrica puede intentar la contención, aunque interferir radios vecinas plantea preocupaciones legales y operativas en muchos lugares. La prevención combina autenticación de puertos de conmutador, inspecciones físicas, educación del personal contra puntos calientes personales para trabajo sensible y ajustes de cliente que prefieren redes empresariales autenticadas. Los enunciados de examen con redes misteriosas de la clínica o señales más fuertes en el aparcamiento apuntan aquí. El inventario, el control de puertos cableados y la política autenticada de clientes responden juntos. Un nombre por sí solo nunca prueba que una red sea suya.

### Segmentación de invitados, dispositivos y sensibles

La segmentación inalámbrica refleja las zonas cableadas. Las redes de invitados alcanzan solo Internet, con aislamiento de clientes y términos de portal donde corresponda. Las redes del personal autentican personas y dispositivos en zonas por rol. Las redes de dispositivos médicos, de pago o industriales usan identificadores dedicados, certificados y reglas estrictas este oeste. Las redes de voz priorizan el tráfico sin heredar derechos de la red de datos. Moverse entre redes debe exigir autenticación nueva, no compartir contraseñas en recepción. La monitorización enlaza las asociaciones inalámbricas con los registros de identidad, para que los incidentes puedan atribuir dispositivos y usuarios. Las políticas del controlador pueden poner en cuarentena a clientes con mal comportamiento y alertar ante inscripciones de dispositivos nuevos. Las respuestas de examen deben separar la comodidad de invitados de la confianza organizativa por fuerza de autenticación y zonas alcanzables. Una frase para pacientes y personal clínico es una red plana difundida por radio, con consecuencias previsibles.

## Cómo funciona en la práctica

La clínica separa el acceso de invitados y caza la red misteriosa. El extracto siguiente muestra el nuevo diseño inalámbrico registrado tras un estudio de sitio.

```text
Extracto del diseño inalámbrico, clínica
Redes después del rediseño:
  ClinicGuest: solo Internet, aislamiento de clientes activado, sin ruta a sistemas del personal
  ClinicStaff: autenticación empresarial con certificados, solo VLAN del personal
  ClinicDevices: dispositivos con certificado para el segmento de equipos médicos aprobados
Hallazgos de radio:
  Un estudio del estacionamiento detectó la red no autorizada Clinic con señal más fuerte
  El rastreo de la red no autorizada encontró un puerto de conmutador en la pared de la sala de espera; se retiró el dispositivo y se deshabilitó el puerto
  Se redujo la potencia del punto de acceso del personal cerca de las ventanas; se mantuvo la cobertura interior
Política de clientes:
  Los dispositivos del personal rechazan redes abiertas y otras redes Clinic de nombre parecido que no sean conocidas
  La frase de acceso para invitados rota a diario y no concede acceso interno
Supervisión: el líder de guardia de TI revisa semanalmente las alertas de nuevas radios y dispositivos
```

La separación corrigió lo que el cifrado solo no podía. Los invitados conservaron un acceso cómodo a Internet sin rutas internas, el personal se autenticó individualmente en zonas limitadas, y los dispositivos se unieron a un segmento acotado. La investigación del dispositivo fraudulento siguió el enlace ascendente cableado, porque las radios usadas por comodidad suelen conectarse a algo. La reducción de potencia encogió la huella exterior sin romper la cobertura clínica. Para el examen, autentique por identidad para el acceso organizativo, trate la cobertura de radio como un límite, cace los enlaces ascendentes fraudulentos y segmente invitados y dispositivos por alcanzabilidad. Las frases compartidas que cruzan niveles de confianza fallan cada vez que el secreto se imprime. Los procedimientos de recepción merecen la misma atención de auditoría que los ajustes del controlador. Los códigos diarios de invitados impresos nunca deben reutilizarse para el cambio de turno del personal, y los códigos viejos deben dejar de funcionar cuando cambia la hoja de bienvenida. El personal que necesita ayudar a visitas puede dirigir a los invitados a la red de invitados por nombre sin entregar credenciales propias. Las comprobaciones periódicas deben confirmar que los clientes invitados aún no pueden resolver nombres internos de host ni alcanzar segmentos del personal. Esos pequeños hábitos de recepción cierran brechas que el rediseño técnico solo dejaría abiertas.

### Comparación

| Población inalámbrica | Fuerza de autenticación | Zonas alcanzables |
| --- | --- | --- |
| Invitados | Frase rotativa o términos del portal | Solo Internet con aislamiento de clientes |
| Personal usuario | Certificados empresariales por usuario y dispositivo | VLAN por rol con solo derechos de aplicación |
| Dispositivos aprobados | Certificados de dispositivo y comprobaciones de perfil | Segmento acotado de dispositivos con flujos mínimos |
| Dispositivo desconocido | Sin autenticación válida | Cuarentena o sin asociación, alerta levantada |
| Punto de acceso fraudulento | Radio no autorizada en un enlace ascendente cableado | Retire el dispositivo, desactive el puerto, revise registros |

El alcance de radio cruza muros, de modo que la autenticación y la segmentación deben hacer el trabajo que los muros no pueden. El acceso de invitados nunca debe compartir confianza con sistemas del personal.

:::predict Los empleados se autentican correctamente en la red inalámbrica corporativa, pero en una planta se los coloca en el segmento de invitados. ¿Qué debe comparar el equipo de redes inalámbricas entre las plantas?
Compare los perfiles asignados a los puntos de acceso afectados y el rol o la asignación de red que se devuelve después de la autenticación. Use un dispositivo autorizado conocido y compare la dirección resultante y los servicios permitidos. Un inicio de sesión correcto no garantiza la ubicación de red correcta.
:::

:::warning Errores comunes
- Imprimir una frase de recepción que abre también el acceso inalámbrico del personal.
- Suponer que los muros del edificio contienen una cobertura de radio que atacantes en aparcamientos pueden usar.
- Ignorar puntos de acceso fraudulentos conectados a puertos de pared vivos por comodidad.
- Permitir que dispositivos del personal se unan automáticamente a nombres de redes gemelas maliciosas similares.
- Cifrar una red plana de invitados y personal dejando la alcanzabilidad sin cambios.
:::

:::exam-lens Enfoque del examen
- Use autenticación empresarial por identidad para redes inalámbricas organizativas.
- Estudie la cobertura de radio y la potencia tratando el derrame exterior como exposición.
- Detecte radios fraudulentas y siga los enlaces ascendentes cableados hasta puertos y responsables.
- Impida que los clientes se unan automáticamente a redes similares no autenticadas.
- Segmente invitados, personal y dispositivos por fuerza de autenticación y zonas alcanzables.
:::

## Resumen

- La seguridad inalámbrica autentica usuarios y dispositivos antes de conceder acceso a la red.
- Las protecciones al estilo WPA3 y la autenticación empresarial sustituyen la debilidad de la frase compartida.
- La cobertura de radio se extiende más allá de los muros, por lo que la colocación y la potencia dan forma a la exposición.
- Los puntos de acceso fraudulentos y las redes gemelas maliciosas imitan señales confiables.
- La segmentación inalámbrica mantiene separados a invitados, dispositivos y sistemas sensibles.
