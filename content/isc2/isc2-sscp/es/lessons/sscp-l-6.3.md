---
id: sscp-l-6.3
exam: isc2-sscp
exam_version: exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)
objective_ids:
- sscp-6.3
lang: es
title: 'Control de acceso a la red: ACL, segmentación y admisión'
summary: El control de acceso a la red decide qué dispositivos y usuarios pueden comunicarse, dónde y cuándo. Las ACL filtran el tráfico por dirección,
  puerto y protocolo en puntos de aplicación definidos. La segmentación limita el radio de explosión separando zonas con niveles de confianza
  distintos. La admisión al estilo 802.1X autentica dispositivos antes de conceder acceso a la red. Las reglas necesitan responsables, revisiones,
  registro y pruebas como cualquier otro control de seguridad.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/41/r1/final
  title: NIST SP 800-41 Rev. 1, Guidelines on Firewalls and Firewall Policy (NIST)
  checked: 2026-12-10
  expect:
  - Guidelines on Firewalls and Firewall Policy
- url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
  title: NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)
  checked: 2026-12-10
  expect:
  - Security and Privacy Controls for Information Systems and Organizations
- url: https://www.rfc-editor.org/rfc/rfc2865.txt
  title: RFC 2865, RADIUS (IETF)
  checked: 2026-12-10
  expect:
  - Remote Authentication Dial In User Service (RADIUS)
- url: https://www.rfc-editor.org/rfc/rfc3748.txt
  title: RFC 3748, Extensible Authentication Protocol (IETF)
  checked: 2026-12-10
  expect:
  - Extensible Authentication Protocol (EAP)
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
Una red escolar permite que cada portátil de aula alcance el servidor de finanzas porque comparten una única red plana, y un contratista conecta un portátil personal en un enchufe de pasillo para probar una impresora. La gerencia de red quiere reglas que mantengan útiles los dispositivos docentes, mantengan finanzas aislado e impidan que dispositivos desconocidos se unan libremente. Esta lección cubre el control de acceso a escala de red: filtrado de tráfico, segmentación, admisión autenticada y las revisiones que mantienen honestas las reglas.
:::

## Lo que necesita saber

### Filtrado con listas de control de acceso

Las listas de control de acceso, abreviadas habitualmente ACL, permiten o deniegan paquetes por campos como dirección de origen y destino, protocolo y puerto. Las ACL sin estado de un router juzgan cada paquete de forma independiente, mientras los firewalls con estado siguen conexiones y admiten tráfico de retorno para sesiones establecidas. La colocación importa tanto como la sintaxis. Los filtros pertenecen a los límites de confianza: borde de Internet, cruces de zonas, segmentos de servidores y puntos de entrada de acceso remoto. El comportamiento de denegar por última coincidencia significa que el orden de las reglas decide los resultados, y las líneas amplias de permiso situadas pronto anulan en silencio las denegaciones cuidadosas de abajo. Registrar los aciertos de ACL en reglas de denegación revela escaneos y tráfico legítimo mal direccionado, aunque el registro detallado necesita planificación de capacidad. Los filtros IPv6 deben cubrir los mismos límites con disciplina equivalente en lugar de suponer oscuridad. Los enunciados de examen ponen a prueba el orden de reglas, la colocación y el estado. Una regla correcta en el lugar equivocado no protege nada, y una vía de retorno permitida que ignora el estado de conexión amplía la exposición. Nombre el límite, la dirección y la lógica de coincidencia antes de avalar cualquier conjunto de reglas.

### Segmentación y zonas

La segmentación divide las redes en zonas con confianza y reglas distintas, para que el compromiso en una área no pueda vagar libremente por todas partes. Las zonas habituales separan Internet, servicios públicos, estaciones de trabajo de usuarios, servidores, interfaces de gestión y almacenes de datos sensibles. Las VLAN prestan separación en la capa dos, los firewalls imponen la política de la capa tres en adelante entre zonas, y los controles de enrutamiento limitan qué zonas pueden siquiera intentar contacto. La microsegmentación extiende la idea hacia cargas de trabajo individuales en entornos de nube y centro de datos. Las redes planas fallan auditorías y contención de incidentes por igual porque un portátil infectado puede sondear cada servidor. El diseño de segmentación parte de los flujos de datos: quién debe hablar con quién, en qué puertos, iniciado desde qué lado. Las reglas fuera de ese mapa se cierran por defecto. Las redes de gestión necesitan las vías más estrictas, con hosts de salto y sesiones registradas. Los enunciados de examen que describen impresoras alcanzando servidores de nómina o invitados alcanzando bases de datos apuntan a una segmentación ausente. El remedio es un diseño de zonas con denegación por defecto entre zonas, no una monitorización más amplia de una red plana.

### Admisión autenticada y NAC

El control de admisión a la red decide si un dispositivo puede unirse antes de preocuparse por las reglas de tráfico. La autenticación cableada e inalámbrica 802.1X usa un conmutador o punto de acceso autenticador, un suplicante en el dispositivo y un servicio de autenticación RADIUS que aplica la política. Una autenticación correcta puede situar el dispositivo en la VLAN adecuada, aplicar comprobaciones de postura por estado de parches o cifrado y registrar la identidad para los registros. La autenticación fallida o ausente aterriza en un segmento de remediación o de invitado con alcanzabilidad mínima, o sin acceso en absoluto. Los certificados para autenticación de dispositivo y usuario resisten mejor el uso compartido de credenciales que las contraseñas solas. Las excepciones para impresoras, teléfonos y dispositivos heredados necesitan perfilado, segmentos limitados y fechas de revisión, porque los puertos de excepción se convierten en el punto favorito de conexión. Los enunciados de examen sobre portátiles desconocidos que ganan acceso completo apuntan a un fallo de admisión. Elija la admisión autenticada con vías de cuarentena frente a nombres de red protegidos por contraseña, que no autentican nada sobre el dispositivo.

### Ciclo de vida de las reglas y revisión

Las reglas de acceso decaen cuando cambian aplicaciones, personal y amenazas. Cada regla necesita una persona responsable de negocio, un propósito ligado a un flujo de datos, fechas de creación y revisión, y registro para mostrar uso real. Las revisiones periódicas retiran reglas sin aciertos, reglas ampliadas creadas durante incidentes y aperturas temporales vencidas. Las pruebas de cambio usan tráfico representativo y comprobaciones de casos denegados, porque una regla puede parecer correcta mientras el estado de la vía de retorno o un permiso temprano la derrota. La documentación mapea zonas y flujos para auditorías y personas administradoras nuevas. La monitorización vigila picos de denegación que señalan rutas legítimas rotas tras las que se ocultan atacantes, más tráfico permitido que nunca debería cruzar zonas. Las respuestas de examen deben combinar reglas técnicas con disciplina de ciclo de vida: petición, aprobación, implementación, prueba, revisión de registros y vencimiento. Los conjuntos estáticos de reglas en organizaciones cambiantes se convierten en arqueología con poderes de aplicación. El mejor diseño de acceso a la red es aburrido, mapeado, probado y podado.

## Cómo funciona en la práctica

La escuela implementa zonas y admisión. El extracto siguiente muestra un patrón de filtro al estilo de router y las decisiones de admisión registradas.

```text
Patrón de filtro de zonas, red escolar, sintaxis ilustrativa de enrutador
Mapa de zonas: Internet -> DMZ Web -> VLAN del personal -> VLAN de finanzas -> host de salto de administración
Denegar el acceso a finanzas desde las zonas del personal y de aulas, salvo a través del servidor de aplicaciones aprobado.
Permitir tráfico Web saliente desde la VLAN del personal solo por tcp 443.
Denegar en todos los puertos las conexiones entrantes a la VLAN de finanzas desde la zona de aulas.
Registrar semanalmente para revisión los intentos denegados en los límites entre zonas.
Decisiones de admisión desde puertos de conmutador de tipo 802.1X:
  Portátil del personal con certificado válido: VLAN del personal, reglas normales
  Portátil desconocido sin certificado: VLAN de cuarentena, solo ticket al servicio de asistencia
  Perfil de impresora coincidente por proveedor y puerto: VLAN de impresoras, solo puertos de impresión
  Toma del pasillo con portátil del personal trasladado: certificado válido, VLAN del personal, evento registrado
```

Las zonas acotaron el radio de explosión antes de que la admisión comprobara la identidad. Los dispositivos de aula perdieron toda vía hacia finanzas, el personal ganó solo los flujos que sus funciones necesitan, y los dispositivos desconocidos aterrizaron en cuarentena donde hay ayuda sin alcanzabilidad de red. La revisión de reglas y el registro de denegaciones cierran el ciclo de vida, mostrando qué reglas se ganan su sitio. Para el examen, parta de los flujos de datos, sitúe el filtrado con estado en los límites, segmente por confianza, autentique dispositivos antes de admitirlos y pode las reglas con responsables y vencimiento. Una red plana con monitorización heroica es un fallo de contención esperando su informe de incidente.

### Comparación

| Mecanismo | Punto de decisión | Ejemplo escolar |
| --- | --- | --- |
| Reglas de ACL y firewall | Paquetes que cruzan un límite | La zona de aula denegada en todas las vías hacia finanzas |
| Segmentación | Membresía en zonas por función y confianza | Zonas de personal, aula, finanzas y gestión |
| Admisión 802.1X | Dispositivo que se une a la red cableada o inalámbrica | Dispositivo con certificado a personal, desconocido a cuarentena |
| Acceso basado en postura | Comprobaciones de salud del dispositivo en la admisión | Dispositivo sin parches dirigido al segmento de remediación |
| Revisión de reglas | Poda periódica por responsable y uso | Apertura sin uso y vencida retiradas cada trimestre |

Segmente primero por confianza, filtre en los límites con reglas con estado y autentique antes de admitir. Cada regla necesita una persona responsable, evidencia de prueba y una fecha de revisión.

:::predict Un dispositivo de invitados recibe una dirección válida y puede navegar por sitios públicos. También puede abrir una página interna de nóminas. ¿Qué control debe verificar el operador?
Revise la política de segmentación efectiva entre la red de invitados y las aplicaciones internas. La asignación correcta de una dirección confirma la conectividad, mientras que el acceso a nóminas contradice el límite previsto.
:::

```oca-lab
{
  "id": "sscp-6.3-review",
  "type": "branch",
  "title": "Verifique un cambio en la red de invitados",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "El diseño aprobado permite navegar por sitios públicos y deniega el acceso a aplicaciones internas. ¿Qué debe incluir la prueba de aceptación?",
      "choices": [
        {
          "label": "Use un dispositivo de prueba de invitados autorizado para verificar la navegación y la denegación en un servicio interno de prueba designado.",
          "verdict": "best",
          "outcome": "La prueba comprueba ambos requisitos.",
          "explain": "Una prueba positiva por sí sola no demuestra que se mantenga el límite interno.",
          "next": "second"
        },
        {
          "label": "Confirme únicamente que el dispositivo recibe una dirección.",
          "verdict": "avoid",
          "outcome": "El límite de la aplicación sigue sin probarse.",
          "explain": "La asignación de una dirección no dice nada sobre la política del destino."
        }
      ]
    },
    "second": {
      "prompt": "Se deniega la prueba interna, pero el portal de invitados ahora falla. ¿Se puede aprobar el cambio?",
      "choices": [
        {
          "label": "Apruebe el cambio porque el acceso interno está bloqueado.",
          "verdict": "avoid",
          "outcome": "Los invitados todavía no pueden completar el registro de acceso.",
          "explain": "La denegación satisface solo una parte del diseño."
        },
        {
          "label": "Mantenga el cambio abierto y revise la dependencia del portal con el responsable de red.",
          "verdict": "best",
          "outcome": "La regresión del servicio queda registrada para seguimiento.",
          "explain": "El flujo de invitados aún debe funcionar dentro de las restricciones aprobadas."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Ejecutar una sola red plana donde los dispositivos de aula pueden sondear libremente servidores de finanzas.
- Situar reglas correctas en el límite equivocado o tras permisos amplios que coinciden primero.
- Permitir que dispositivos desconocidos se unan conectándose a puertos vivos sin autenticación.
- Crear puertos de excepción permanentes para impresoras y dispositivos heredados sin alcance.
- Mantener para siempre aperturas de la era de un incidente porque nadie revisa el uso y el vencimiento de las reglas.
:::

:::exam-lens Enfoque del examen
- Sitúe las ACL y el filtrado con estado en límites de confianza con orden y registro correctos.
- Diseñe zonas desde flujos de datos con denegación por defecto entre niveles distintos de confianza.
- Autentique dispositivos con admisión al estilo 802.1X y ponga en cuarentena los fallos.
- Limite los dispositivos de excepción por perfil a segmentos mínimos con fechas de revisión.
- Revise, pruebe y pode las reglas por responsable, propósito, aciertos y vencimiento.
:::

## Resumen

- El control de acceso a la red decide qué dispositivos y usuarios pueden comunicarse, dónde y cuándo.
- Las ACL filtran el tráfico por dirección, puerto y protocolo en puntos de aplicación definidos.
- La segmentación limita el radio de explosión separando zonas con niveles de confianza distintos.
- La admisión al estilo 802.1X autentica dispositivos antes de conceder acceso a la red.
- Las reglas necesitan responsables, revisiones, registro y pruebas como cualquier otro control de seguridad.
