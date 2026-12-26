---
id: ccst-l-5.4
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-5.4
lang: es
title: Métodos de acceso para dispositivos de red
summary: Diferenciar RDP, SSH, telnet, VPN, consola, NMS, gestión en la nube y acceso mediante scripts para recopilar datos de dispositivos.
origin: ai-draft
sources:
- url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9200/software/release/17-15/command_reference/b_1715_9200_cr/interface_and_hardware_commands.html
  title: "Interface and Hardware Commands (Catalyst 9200, IOS XE 17.15)"
  checked: 2026-12-26
  expect: ["show ip interface brief", "IP-Address"]
- url: https://www.rfc-editor.org/rfc/rfc4251.txt
  title: SSH Protocol Architecture (RFC 4251)
  checked: 2026-12-09
  expect:
  - Secure Shell
  - transport layer
- url: https://www.rfc-editor.org/rfc/rfc8446.txt
  title: Transport Layer Security Protocol Version 1.3 (RFC 8446)
  checked: 2026-12-09
  expect:
  - Transport Layer Security
  - TLS 1.3
- url: https://www.kernel.org/doc/html/latest/networking/index.html
  title: Networking (Linux Kernel Documentation)
  checked: 2026-12-09
  expect:
  - Networking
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
La pantalla de monitoreo muestra un router de sucursal en rojo. El técnico en sitio tiene una laptop, un cable azul de consola, un teléfono con una aplicación de gestión y credenciales para varias rutas de acceso. Qué puerta debe abrirse primero y qué puerta nunca debe abrirse en una red alcanzable. La elección del método de acceso es una decisión de seguridad y confiabilidad tomada en segundos. Secure Shell cifra la gestión. Telnet envía la misma conversación en texto claro. La consola funciona cuando la red no lo hace. Las VPN transportan rutas privadas a través de redes públicas. Las plataformas de gestión recopilan evidencia sin tocar puerta por puerta en cada dispositivo.
:::

## Lo que necesita saber

### Acceso interactivo: SSH, telnet, RDP y consola

Secure Shell, SSH, proporciona acceso remoto cifrado a la línea de comandos sobre el puerto TCP 22. La autenticación utiliza contraseñas o claves públicas, las claves de host demuestran la identidad del servidor y la sesión transporta comandos y subsistemas de transferencia de archivos bajo cifrado. SSH es la ruta de administración predeterminada para routers, switches, servidores y sistemas Linux. Las advertencias de clave de host deben verificarse a través de un canal confiable porque defienden contra la suplantación. Los algoritmos deshabilitados o débiles pertenecen a la lista de remediación durante las auditorías de dispositivos.

Telnet antecede a SSH con un servicio de terminal remoto en el puerto TCP 23 y sin cifrado. Las credenciales y los comandos cruzan la red legibles para cualquier oyente. Telnet sobrevive en rincones de dispositivos heredados y ejercicios de laboratorio. Las guías de producción deshabilitan telnet siempre que exista SSH. Los reactivos del examen tratan la disponibilidad de telnet como un hallazgo por remediar, no como una opción neutral. Remote Desktop Protocol, RDP, transporta sesiones de escritorio gráfico hacia sistemas Windows típicamente en el puerto TCP 3389. RDP se adapta a consolas de servidor y escritorios, consume más ancho de banda que un shell y exige autenticación a nivel de red más disciplina de puerta de enlace cuando se expone.

El acceso por consola es local y fuera de banda. Una conexión de consola serial o USB llega a la línea de comandos sin importar el estado IP, el enrutamiento o las caídas vecinas. El trabajo por consola recupera dispositivos que no pueden alcanzarse por ninguna ruta de red. La presencia física o un servidor de terminales lo otorgan de forma remota en centros de datos. Por ello, los cables de consola viven en el kit del rack. La ruta es lenta y manual, que es precisamente la razón por la que sigue siendo la última puerta confiable cuando todas las puertas de red están cerradas.

### Rutas de red: VPN, jump hosts y redes de gestión

Una red privada virtual extiende una ruta de red privada a través de una red compartida mediante encapsulación y cifrado. Las VPN sitio a sitio unen redes LAN de sucursales como un circuito privado. Las VPN de acceso remoto brindan a usuarios individuales una ruta gestionada hacia los recursos organizacionales desde redes no confiables. Los diseños basados en IPsec y TLS dominan, con IKEv2 y variantes modernas de TLS comunes en productos actuales. La tunelización dividida envía tráfico seleccionado por el túnel mientras otro tráfico sale localmente. La tunelización completa envía casi todo a través del túnel. Las preguntas sobre métodos de acceso deben indicar qué alcance de túnel aplica.

Los jump hosts y bastiones concentran la administración a través de un sistema endurecido con autenticación robusta, registro y reglas de firewall. Los ingenieros se conectan hacia afuera desde el jump host hacia los dispositivos, de modo que los puertos de gestión de dispositivos nunca quedan expuestos directamente a las redes de usuarios. Las redes de gestión fuera de banda transportan interfaces de administración de dispositivos en infraestructura separada que sobrevive a fallas de tráfico. Las listas de control de acceso restringen aún más qué orígenes pueden abrir SSH o interfaces web de gestión. La defensa en profundidad para la gestión refleja las buenas prácticas de cualquier otra área.

Las plataformas de gestión en la nube, como los controladores basados en panel web, registran dispositivos hacia afuera con nubes de proveedores. Los técnicos obtienen acceso desde navegador a la configuración, monitoreo y topología sin abrir huecos de firewall entrantes. Los diseños estilo Meraki popularizaron ese modelo. Las contrapartidas incluyen dependencia de suscripción, disponibilidad de la nube y cuestiones de residencia de datos. El registro saliente resuelve muchos problemas de cruce de NAT para sitios. El acceso por consola local sigue siendo el respaldo cuando fallan las rutas hacia la nube. Nombrar el plano de gestión en los registros de cambios evita confusiones durante las interrupciones.

### Recopilación automatizada: NMS, scripts y telemetría

Los sistemas de gestión de red sondean dispositivos para obtener estado de interfaces, datos de enrutamiento, valores ambientales y alarmas mediante protocolos como SNMP, con traps o informs enviando notificaciones de eventos. La recopilación produce evidencia de tendencias: picos de utilización, tasas de error e historiales de oscilación de enlace que las visitas puntuales pasan por alto. El reenvío de Syslog transmite registros de dispositivos a recolectores para su correlación. La telemetría de flujos exporta registros de tráfico para análisis de conversaciones. La evidencia de NMS responde preguntas sobre cuándo ocurrió algo, mientras las sesiones interactivas solo responden en tiempo presente.

Los scripts automatizan comprobaciones repetitivas de recopilación y configuración. Los scripts de Secure Shell que recogen salidas de comandos show en toda una flota reemplazan un fin de semana de inicios de sesión manuales. Los sistemas de gestión de configuración hacen cumplir estados aprobados e informan desviaciones. Los controladores orientados a API exponen acceso programático que los scripts consumen. La calidad de la automatización depende del manejo de credenciales, la revisión de cambios y los planes de reversión. Un script que inicia sesión con contraseñas compartidas en todo un sitio escala una fuga de credenciales con la misma eficiencia con la que escala el trabajo. Las bóvedas y credenciales por dispositivo pertenecen al diseño.

Elegir un método sigue criterios de alcance, sensibilidad y escala. Consola cuando la red está caída o la identidad no está comprobada. SSH a través de un jump host para trabajo interactivo en producción. VPN o intermediación de confianza cero para acceso humano remoto a través de rutas no confiables. Sondeo NMS para evidencia continua. Scripts para repetición en toda la flota con revisión. Telnet prácticamente nunca en redes de producción alcanzables. El examen premia esa jerarquía planteada como escenarios.

## Cómo funciona en la práctica

Recopile el mismo estado del dispositivo por dos rutas: consola primero cuando el acceso de gestión es sospechoso, y luego Secure Shell para obtener salida repetible mediante script.

```
Patrón de recuperación por consola
Conectar el cable de consola USB
Abrir una terminal con la configuración serie del dispositivo
Recuperar o verificar la dirección de administración

Patrón de recopilación repetible
ssh admin@192.168.20.1 "show ip interface brief"

Comprobación mediante script en Linux
ssh -o BatchMode=yes ops@192.168.20.1 hostname
```

La ruta de consola funciona sin alcanzabilidad IP y demuestra el estado local del dispositivo. Secure Shell proporciona luego recopilación cifrada y repetible para tickets y scripts. Telnet nunca aparece porque la gestión en texto claro es un hallazgo de auditoría. La comprobación con script del nombre de host demuestra que la autenticación no interactiva funciona para la recolección programada de evidencia. Cada ruta responde una pregunta distinta de alcanzabilidad, y el ticket nombra qué puertas se probaron y en qué orden.

| Método | Cifrado | Mejor momento | Punto de vigilancia |
| --- | --- | --- | --- |
| Consola | Solo enlace físico | Recuperación con red caída | Requiere presencia o servidor de terminales |
| SSH | Sí, puerto 22 | Administración interactiva y scripts | Verifique claves de host |
| Telnet | Ninguno, puerto 23 | Solo laboratorios heredados | Credenciales legibles en la ruta |
| RDP | Sesiones cifradas, puerto 3389 | Administración gráfica de Windows | Disciplina de puerta de enlace y exposición |
| Túnel VPN | Cifrado de túnel | Acceso privado remoto | Alcance dividido frente a completo |
| Sondeo NMS | Depende de la versión del protocolo | Evidencia continua | Credenciales y brechas de cobertura |

### Elegir una ruta aprobada de administración de dispositivos

Primero identifique el dispositivo, la evidencia solicitada, la red de administración aprobada y a la persona que autorizó el cambio o la recopilación de solo lectura. El método de acceso debe corresponder con las capacidades del dispositivo y la ruta de control de la organización. SSH protege durante el tránsito la sesión interactiva de administración, pero por sí solo no demuestra que el operador esté en el dispositivo correcto ni que tenga el permiso adecuado. Verifique el nombre y la dirección del dispositivo en el ticket o el inventario antes de introducir comandos, y use la cuenta asignada en lugar de una credencial compartida.

La VPN y el host de salto crean una ruta controlada desde la sucursal hasta el segmento de administración. Una conexión directa desde cualquier estación puede eludir la supervisión, los controles de acceso o las restricciones de origen. Telnet no protege el contenido de la sesión, así que una nota antigua no es una razón válida para usarlo. Si SSH no está disponible, deténgase y siga el procedimiento aprobado de excepción o consola en vez de cambiar de protocolo sin avisar. Una consola fuera de banda puede ser adecuada durante una interrupción de red si el técnico tiene autorización para usar esa ruta, pero debe registrarse como una ruta de acceso independiente.

Recopile solo la evidencia solicitada. Los comandos de solo lectura reducen la posibilidad de cambiar la configuración por accidente, mientras que NMS o los scripts aprobados pueden ser más adecuados para inventariar muchos dispositivos de forma repetida. Guarde la salida en el ticket aprobado o en la ubicación de evidencias, y evite copiar contraseñas, claves privadas o datos de clientes que no guarden relación con la tarea. Un registro de acceso útil incluye a quien lo solicitó, a quien lo aprobó, al operador, el dispositivo, el método, la ruta de origen, el intervalo y la evidencia recopilada. Ese registro ayuda a distinguir una falla real del dispositivo de una falla de la ruta de acceso y facilita revisiones posteriores sin exponer credenciales.

:::predict Es necesario revisar un switch administrado desde una sucursal, pero la ruta aprobada usa una VPN y un host de salto. El dispositivo admite SSH, mientras que una nota antigua sugiere usar telnet desde cualquier estación. ¿Qué método debe usar el técnico?
Use la ruta aprobada por la VPN y el host de salto, y luego conéctese mediante SSH desde la estación administrada con la cuenta asignada y autorización de privilegios mínimos. Confirme la identidad del destino antes de recopilar datos y registre la hora y el dispositivo. No use el atajo de telnet sin aprobar, que expone la sesión y elude el límite de administración previsto.
:::

```oca-lab
{
  "id": "ccst-net-approved-device-access",
  "type": "branch",
  "title": "Usar la ruta de administración autorizada para obtener evidencia del dispositivo",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Es necesario revisar el switch de la sucursal a través de la VPN y el host de salto aprobados. Se admite SSH, pero una nota antigua sugiere usar telnet desde cualquier estación. ¿Qué método debe elegir el técnico?",
      "choices": [
        {
          "label": "Use la estación administrada a través de la VPN y el host de salto, verifique la identidad del dispositivo y conéctese mediante SSH con la cuenta asignada.",
          "verdict": "best",
          "outcome": "El operador sigue la ruta controlada y crea una sesión de administración atribuible.",
          "explain": "SSH protege la sesión durante el tránsito, mientras que la VPN y el host de salto aplican la ruta de administración prevista. Verifique el destino y use la cuenta asignada con los privilegios mínimos.",
          "next": "second"
        },
        {
          "label": "Conéctese directamente mediante telnet desde la estación más cercana para evitar la demora del host de salto.",
          "verdict": "avoid",
          "outcome": "La sesión elude el límite de administración previsto y expone su contenido durante el tránsito.",
          "explain": "Una nota antigua no autoriza un atajo inseguro. Use la ruta aprobada y un protocolo protegido compatible. Si SSH no está disponible, deténgase y solicite una excepción aprobada."
        }
      ]
    },
    "second": {
      "prompt": "El host de salto no puede comunicarse con el switch en la dirección indicada en el ticket. ¿Qué debe verificar el operador antes de recopilar o cambiar datos del dispositivo?",
      "choices": [
        {
          "label": "Pruebe la dirección de fábrica y una contraseña de administrador compartida desde otra laptop.",
          "verdict": "avoid",
          "outcome": "El intento puede llegar al dispositivo equivocado y usar una credencial que no permite atribuir el acceso.",
          "explain": "Las direcciones sin verificar y las credenciales compartidas impiden confirmar el destino y atribuir el acceso. Mantenga la identidad y la ruta de administración aprobadas."
        },
        {
          "label": "Confirme la dirección de destino y la identidad del dispositivo con el inventario, revise la ruta aprobada y derive la falla de acceso.",
          "verdict": "best",
          "outcome": "El equipo distingue un problema de ruta o autorización de uno del dispositivo, sin eludir el límite.",
          "explain": "Verifique primero el destino previsto y la ruta de administración. Registre el origen, el destino, la hora y el error para el responsable de red o acceso; no cambie de ruta sin avisar."
        }
      ]
    }
  }
}
```

### Evidencia en el límite de acceso

Si falla la sesión SSH, conserve el error exacto y determine si la falla ocurre antes o después de que el host de salto llega al segmento de administración. Un tiempo de espera agotado, un rechazo de autenticación y una advertencia sobre la clave del host señalan límites distintos. Confirme en el inventario la dirección y el nombre de destino, y luego compare la ruta de origen permitida con el servicio de administración esperado del dispositivo. No vuelva a probar credenciales contra un destino incierto. Si la identidad de la clave del host cambia inesperadamente, deténgase y pida al responsable del dispositivo que valide el cambio por un canal de confianza. La observación puede deberse a un reemplazo normal o a un problema de seguridad; el técnico no debe adivinar cuál.

Una conexión exitosa también debe tener un alcance definido. El ticket debe explicar si el operador recopila el estado de solo lectura, aplica un cambio aprobado o responde a una interrupción. Limite los privilegios de los comandos a esa tarea y guarde la salida en un registro protegido. Si NMS ya recopila el estado solicitado, use la ruta de recopilación aprobada en vez de abrir una nueva sesión interactiva. En una sesión de consola puntual, anote quién tuvo acceso físico o a la consola remota y cuándo terminó. Estos datos permiten auditar el método de acceso sin exponer credenciales ni ampliar permisos.

:::warning Errores comunes
- Usar telnet en una red de producción alcanzable por comodidad.
- Tratar los cables de consola como estorbo y descubrir su ausencia durante una caída.
- Exponer RDP directamente a internet sin una puerta de enlace.
- Ejecutar scripts sobre toda la flota con una sola contraseña compartida incrustada.
- Confundir el alcance de túnel dividido con la protección de túnel completo.
:::

:::exam-lens Enfoque del examen
- SSH cifra y autentica la gestión sobre el puerto 22.
- Telnet va en texto claro y pertenece solo a laboratorios.
- La consola funciona fuera de banda cuando fallan las redes.
- Las VPN extienden rutas privadas a través de redes compartidas.
- NMS y scripts escalan la recopilación de evidencia de forma segura.
:::

## Resumen

- El acceso de gestión es un diseño de seguridad, no un menú de conveniencia.
- Los jump hosts concentran y registran la administración.
- Los controladores en la nube intercambian puertas locales por registro saliente.
- La automatización escala tanto el valor como el riesgo de las credenciales.
- Nombre la ruta y el alcance del túnel en cada registro.
