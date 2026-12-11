---
id: sscp-l-6.3
exam: isc2-sscp
lang: es
title: "Control de acceso a la red: ACL, segmentación y admisión"
summary: "['El control de acceso a la red decide qué dispositivos y usuarios pueden comunicarse, dónde y cuándo.', 'Las ACL filtran el tráfico por dirección, puerto y protocolo en puntos de aplicación definidos.', 'La segmentación limita el radio de explosión separando zonas con niveles de confianza distintos.', 'La admisión al estilo 802.1X autentica dispositivos antes de conceder acceso a la red.', 'Las reglas necesitan responsables, revisiones, registro y pruebas como cualquier otro control de seguridad.']"
---

## Escenario

Una red escolar permite que cada portátil de aula alcance el servidor de finanzas porque comparten una única red plana, y un contratista conecta un portátil personal en un enchufe de pasillo para probar una impresora. La gerencia de red quiere reglas que mantengan útiles los dispositivos docentes, mantengan finanzas aislado e impidan que dispositivos desconocidos se unan libremente. Esta lección cubre el control de acceso a escala de red: filtrado de tráfico, segmentación, admisión autenticada y las revisiones que mantienen honestas las reglas.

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
Zone filter pattern, school network, illustrative router syntax
Zone map: internet -> web DMZ -> staff VLAN -> finance VLAN -> management jump host
Deny finance access from staff and classroom zones except through approved application server.
Allow outbound web from staff VLAN on tcp 443 only.
Deny inbound connections to finance VLAN from classroom zone on all ports.
Log denied attempts at zone boundaries for review each week.
Admission decisions from 802.1X style switch ports:
  Staff laptop with valid certificate: staff VLAN, normal rules
  Unknown laptop no certificate: quarantine VLAN, help desk ticket only
  Printer profile matched by vendor and port: printer VLAN, print ports only
  Corridor socket with moved staff laptop: certificate valid, staff VLAN, event logged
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

## Errores comunes

- Ejecutar una sola red plana donde los dispositivos de aula pueden sondear libremente servidores de finanzas.
- Situar reglas correctas en el límite equivocado o tras permisos amplios que coinciden primero.
- Permitir que dispositivos desconocidos se unan conectándose a puertos vivos sin autenticación.
- Crear puertos de excepción permanentes para impresoras y dispositivos heredados sin alcance.
- Mantener para siempre aperturas de la era de un incidente porque nadie revisa el uso y el vencimiento de las reglas.

## Enfoque del examen

- Sitúe las ACL y el filtrado con estado en límites de confianza con orden y registro correctos.
- Diseñe zonas desde flujos de datos con denegación por defecto entre niveles distintos de confianza.
- Autentique dispositivos con admisión al estilo 802.1X y ponga en cuarentena los fallos.
- Limite los dispositivos de excepción por perfil a segmentos mínimos con fechas de revisión.
- Revise, pruebe y pode las reglas por responsable, propósito, aciertos y vencimiento.

## Resumen

- El control de acceso a la red decide qué dispositivos y usuarios pueden comunicarse, dónde y cuándo.
- Las ACL filtran el tráfico por dirección, puerto y protocolo en puntos de aplicación definidos.
- La segmentación limita el radio de explosión separando zonas con niveles de confianza distintos.
- La admisión al estilo 802.1X autentica dispositivos antes de conceder acceso a la red.
- Las reglas necesitan responsables, revisiones, registro y pruebas como cualquier otro control de seguridad.
