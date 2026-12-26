---
id: ccst-l-6.3
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-6.3
lang: es
title: Seguridad inalámbrica en un router doméstico
summary: Configurar la seguridad inalámbrica básica en un router doméstico comparando WPA, WPA2 y WPA3 en modos Personal y Enterprise.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc8446.txt
  title: Transport Layer Security Protocol Version 1.3 (RFC 8446)
  checked: 2026-12-09
  expect:
  - Transport Layer Security
  - TLS 1.3
- url: https://www.rfc-editor.org/rfc/rfc2131.txt
  title: Dynamic Host Configuration Protocol (RFC 2131)
  checked: 2026-12-09
  expect:
  - Dynamic Host Configuration Protocol
  - subnet mask
- url: https://www.wireshark.org/docs/wsug_html_chunked/ChapterCapture.html
  title: Capturing Live Network Data (Wireshark User Guide)
  checked: 2026-12-09
  expect:
  - Capturing live network data
  - capture engine
  - network interfaces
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
Una familia instala un router nuevo, conserva el nombre de red de fábrica y comparte una contraseña corta escrita en la etiqueta hace años. Los vecinos ven la red en cada escaneo. Una tableta de invitados y una laptop del trabajo pelean por la misma credencial. Las pantallas del router doméstico parecen sencillas para el consumidor, pero cada elección conlleva peso de protocolo: debilidades del WPA heredado, secretos compartidos de WPA2 Personal, autenticación simultánea de iguales en WPA3 Personal y variantes Enterprise respaldadas por servidores de autenticación. Los fundamentos aplicados deliberadamente terminan la mayoría de los incidentes inalámbricos domésticos antes de que empiecen, desde fricciones por compartir contraseñas hasta un extraño en la LAN.
:::

## Lo que necesita saber

### Generaciones WPA en términos claros

WPA llegó como una enmienda de seguridad provisional sobre restricciones de hardware inalámbrico antiguo, mejorando el diseño roto de Wired Equivalent Privacy mediante gestión de claves más sólida y comprobaciones de integridad. WPA2 trajo el diseño completo IEEE 802.11i basado en cifrado AES con modo contador y protocolo de autenticación de mensajes de encadenamiento de bloques de cifrado, conocido generalmente como CCMP. WPA2 Personal, también etiquetado PSK, deriva claves a partir de una frase de contraseña compartida y el nombre de red. Todos los que conocen la frase pueden unirse y todos comparten una credencial, lo que vuelve dolorosa la revocación en hogares concurridos y oficinas pequeñas.

WPA3 Personal utiliza Simultaneous Authentication of Equals, un intercambio de claves autenticado por contraseña que resiste ataques de diccionario fuera de línea contra apretones de manos capturados y ofrece confidencialidad directa para claves de sesión. Los modos de transición de WPA3 permiten que clientes antiguos se unan a segmentos WPA2 de la misma red durante la migración, cediendo algo de protección en el límite por compatibilidad. Protected Management Frames son obligatorios en diseños WPA3 y un endurecimiento opcional en ajustes de WPA2. Los reactivos del examen esperan esos contrastes: WPA heredado, WPA2 AES generalizado y WPA3 SAE modo personal moderno.

Los fundamentos de configuración se aplican en todas las generaciones. Establezca una frase de contraseña larga y única, idealmente una frase aleatoria de varias palabras guardada en un gestor de contraseñas. Deshabilite modos heredados que el hogar ya no necesite. Deshabilite la inscripción por PIN de WPS en routers domésticos expuestos a internet porque su diseño ha sido atacado repetidamente. Actualice el firmware del router mediante la ruta del fabricante. Cambie la contraseña de administración del router respecto al valor predeterminado y restrinja la administración al lado LAN. Cada paso elimina una clase documentada de fallas en redes domésticas.

### Autenticación Personal frente a Enterprise

El modo Personal autentica toda una red con un secreto compartido. La simplicidad se adapta a hogares. La debilidad aparece cuando el secreto se difunde entre invitados, inquilinos, antiguo personal y etiquetas impresas que nunca vencen. El compromiso de la frase de contraseña compromete la membresía hasta su rotación, y la rotación alcanza a todos los dispositivos. No existe rendición de cuentas por usuario en modo Personal. Los compromisos en oficinas pequeñas suelen comenzar años después de que una frase de contraseña quedara pegada con cinta debajo de un escritorio.

El modo Enterprise reemplaza el secreto compartido por autenticación IEEE 802.1X contra un servidor RADIUS, respaldado comúnmente por un directorio. Cada usuario o dispositivo presenta credenciales o certificados individuales, recibe claves de sesión únicas y puede revocarse sin tocar a nadie más. Escuelas, empresas y hospitales usan el modo Enterprise por esa granularidad. La carga de configuración aumenta: servidor de autenticación, certificados, perfiles de cliente y resolución de problemas para ajustes del suplicante. Un router doméstico admite modo Enterprise únicamente cuando el hogar opera la infraestructura de identidad de respaldo.

Las redes de invitados separan a los visitantes de los recursos del propietario en el router con ajustes de clientes aislados donde se admita. Las bandas y dispositivos de Internet of Things con interfaces de gestión débiles suelen necesitar redes segregadas bajo guía del fabricante. La ubicación por segmento sigue la misma lógica de firewall que las LAN cableadas. Los nombres de menú del router varían según el fabricante. Las preguntas de política permanecen constantes: quién puede unirse, con qué credencial, en qué segmento y por cuánto tiempo.

### Una secuencia segura de configuración doméstica

La secuencia importa durante la configuración. Conéctese por cable siempre que sea posible. Inicie sesión con la credencial de administración modificada. Actualice el firmware antes de ajustar la parte inalámbrica. Elija WPA3 Personal donde todos los clientes lo admitan, o modo de transición WPA3 durante una migración por etapas, recurriendo a WPA2 AES únicamente para un dispositivo heredado documentado. Establezca la frase de contraseña larga. Confirme Protected Management Frames donde se ofrezca. Deshabilite WPS PIN. Renombre la red lejos de valores predeterminados de modelo y dirección que anuncian el hardware. Registre los ajustes en el gestor de contraseñas del hogar en lugar de en papel pegado al router.

La verificación sigue cliente por cliente. Una cada dispositivo del hogar. Confirme el modo de seguridad negociado en los detalles del cliente donde se muestre. Pruebe la alcanzabilidad a internet. Pruebe la ruta a una impresora local o dispositivo multimedia. Una un dispositivo de invitado a la red de invitados y confirme que los dispositivos del propietario permanecen invisibles según lo diseñado. Reinicie el router una vez y confirme que los ajustes persisten. Anote el contacto de soporte y la versión de firmware en la documentación del hogar. La secuencia toma minutos y evita la deriva lenta hacia la seguridad en notas adhesivas compartidas.

Los disparadores de rotación merecen eventos concretos en lugar de superstición de calendario. Rote la frase de contraseña tras una divulgación sospechosa, la salida de un integrante del hogar que deba perder acceso, un dispositivo perdido con la credencial almacenada o cualquier restablecimiento del router a valores de fábrica. El modo Enterprise revoca cuentas individuales en su lugar. Las actualizaciones de firmware corrigen fallas de la pila inalámbrica sin cambiar las credenciales de membresía. Las copias de seguridad de configuración del router contienen secretos en muchos diseños, por lo que su almacenamiento sigue el mismo cuidado que las contraseñas.

## Cómo funciona en la práctica

Audite la postura de un router doméstico desde una laptop Windows leyendo los detalles inalámbricos conectados y luego aplique la secuencia de configuración mediante las páginas de administración del router.

```
Auditoría inalámbrica en Windows
netsh wlan show interfaces
netsh wlan show profiles

Lista de comprobación de configuración del enrutador
Firmware actualizado
WPA3 Personal o modo de transición de WPA3
Frase de acceso larga y única guardada en el administrador
PIN de WPS deshabilitado
Contraseña de administración cambiada
Red de invitados habilitada para visitantes
```

La vista de interfaz demuestra que la laptop se unió con la seguridad y tasa previstas. Los listados de perfiles exponen redes vecinas guardadas que la conexión automática podría preferir tras desplazamientos. La lista de verificación convierte la búsqueda en menús en resultados de política: firmware actual, modo personal moderno, manejo robusto del secreto compartido y separación de invitados. Cualquier elemento sin marcar se convierte en una acción fechada en las notas del hogar en lugar de una intención vaga.

| Modo | Credencial | Ideas clave | Ajuste típico |
| --- | --- | --- | --- |
| WPA | Frase de contraseña compartida heredada | Mejora provisional sobre WEP | Evitar en configuraciones nuevas |
| WPA2 Personal | Frase de contraseña compartida PSK | AES CCMP generalizado | Respaldo para dispositivos heredados |
| WPA3 Personal | Frase de contraseña compartida SAE | Resistencia fuera de línea, secreto directo | Predeterminado doméstico moderno |
| WPA2 o WPA3 Enterprise | 802.1X por usuario y RADIUS | Revocación y auditoría individuales | Escuelas y organizaciones |
| Red de invitados | Frase de contraseña separada | Aislamiento de clientes frente a la LAN | Visitantes y segregación IoT |

### Conectar dispositivos antiguos a una red doméstica

Haz el cambio desde una conexión local de confianza y actualiza primero el firmware del router mediante el procedimiento admitido por el fabricante. Cambia la contraseña de administración de fábrica y confirma que la administración remota esté limitada a la ruta local prevista. Después, selecciona el modo inalámbrico más seguro que puedan usar los dispositivos del hogar. WPA3 Personal usa SAE y ofrece más resistencia a los intentos de adivinar contraseñas sin conexión que los modos personales anteriores. El modo de transición puede admitir un dispositivo antiguo durante la migración, pero mantiene una excepción de compatibilidad que debe tener un responsable y una condición para darla por terminada.

Elige una frase de contraseña larga y exclusiva, y guárdala en el administrador de contraseñas del hogar. Desactiva el PIN de WPS, ya que ofrece una vía de conexión innecesaria en esta configuración. Conecta a las visitas a la red de invitados y comprueba que el aislamiento funcione como se espera. Un nombre de red distinto no demuestra que haya separación; usa la configuración de invitados del router y prueba desde un dispositivo de invitados si se puede acceder a los dispositivos de los residentes. Mantén los dispositivos de trabajo y los equipos IoT en los segmentos recomendados por el fabricante del router y por la política del hogar.

Verifica el resultado en cada dispositivo. Comprueba el modo de seguridad de la conexión cuando el dispositivo lo indique, confirma el acceso a internet y prueba los servicios locales necesarios, como una impresora, desde el segmento adecuado. Reinicia durante una ventana planificada y confirma que la configuración se mantenga. Registra la versión del firmware, el modo de red, la configuración de invitados y la excepción del dispositivo antiguo. Si el dispositivo antiguo no admite el modo seleccionado, sustitúyelo o aplica un plan de compatibilidad acotado en vez de debilitar indefinidamente toda la red. Cambia la frase de contraseña compartida después de que se divulgue o de un cambio en los miembros del hogar que requiera retirar el acceso.

### Verificar la red después del cambio en el router

La pantalla del router puede mostrar un modo seleccionado sin demostrar que todos los dispositivos se hayan conectado con ese modo. Revisa los detalles de conexión de cada dispositivo cuando estén disponibles y anota cuáles siguen usando un modo de compatibilidad. Si se espera aislamiento, prueba un dispositivo de invitados desde la red de invitados para confirmar que no pueda acceder a los dispositivos de los residentes. Prueba los servicios necesarios, como la impresión, desde el segmento previsto para los residentes, para que un cambio de seguridad no interrumpa una necesidad del hogar sin avisar. Si el router no puede proporcionar el aislamiento solicitado, documenta la limitación y elige una alternativa compatible.

Trata la frase de contraseña inalámbrica como una credencial compartida que requiere un ciclo de gestión. Guárdala en un administrador de contraseñas, compártela mediante un método doméstico aprobado y cámbiala después de una posible divulgación o de un cambio de miembros que requiera retirar el acceso. Cambiarla afecta a todos los dispositivos en modo Personal, así que planifica la actualización y verifica que vuelvan a conectarse en lugar de dejar dispositivos antiguos en una opción de respaldo insegura. El modo Enterprise permite revocar por separado el acceso de una persona, pero requiere infraestructura de identidad y configuración que muchos routers domésticos no ofrecen. Elige el método según las capacidades reales en vez de seleccionar en el menú un modo no compatible.

:::predict Un router doméstico ofrece WPA3 Personal, WPA2 y un PIN de WPS habilitado. Los dispositivos más recientes del hogar admiten WPA3, pero un dispositivo antiguo requiere una migración por etapas. ¿Qué debe configurar primero el responsable?
Usa WPA3 Personal en los dispositivos compatibles o el modo de transición WPA3 del router durante la migración planificada, establece una frase de contraseña larga y exclusiva y desactiva el PIN de WPS. Verifica que cada dispositivo se conecte con el modo previsto y traslada a las visitas a la red de invitados aislada. Documenta la excepción del dispositivo antiguo y elimina el modo de compatibilidad cuando lo sustituyas.
:::

:::warning Errores comunes
- Dejar habilitado WPS PIN en un router doméstico orientado a internet.
- Compartir una frase de contraseña corta entre invitados, inquilinos y antiguos ocupantes durante años.
- Elegir el modo de transición WPA3 para siempre sin un plan de migración.
- Tratar el modo Enterprise como un ajuste doméstico de frase de contraseña más fuerte.
- Pegar con cinta la contraseña de administrador en el router en lugar de usar un gestor.
:::

:::exam-lens Enfoque del examen
- WPA2 Personal usa una PSK compartida con AES CCMP.
- WPA3 Personal usa intercambio de claves SAE.
- El modo Enterprise usa autenticación por usuario 802.1X.
- Las redes de invitados aíslan el acceso de visitantes.
- La higiene de firmware, frase de contraseña y credencial de administración completa lo básico.
:::

## Resumen

- La elección de modo sigue al soporte de dispositivos y al modelo de credenciales.
- Personal se adapta a hogares. Enterprise se adapta a organizaciones con RADIUS.
- La rotación sigue eventos de divulgación, no solo calendarios.
- Los detalles del cliente verifican el modo negociado tras la configuración.
- Segregue deliberadamente invitados y dispositivos IoT frágiles.
