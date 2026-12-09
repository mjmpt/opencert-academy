---
id: ccst-l-6.3
exam: ccst-net
lang: es
title: "Seguridad inalámbrica en un router doméstico"
summary: "Configurar la seguridad inalámbrica básica en un router doméstico comparando WPA, WPA2 y WPA3 en modos Personal y Enterprise."
---

## Escenario

Una familia instala un router nuevo, conserva el nombre de red de fábrica y comparte una contraseña corta escrita en la etiqueta hace años. Los vecinos ven la red en cada escaneo. Una tableta de invitados y una laptop del trabajo pelean por la misma credencial. Las pantallas del router doméstico parecen sencillas para el consumidor, pero cada elección conlleva peso de protocolo: debilidades del WPA heredado, secretos compartidos de WPA2 Personal, autenticación simultánea de iguales en WPA3 Personal y variantes Enterprise respaldadas por servidores de autenticación. Los fundamentos aplicados deliberadamente terminan la mayoría de los incidentes inalámbricos domésticos antes de que empiecen, desde fricciones por compartir contraseñas hasta un extraño en la LAN.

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
Windows wireless audit
netsh wlan show interfaces
netsh wlan show profiles

Router setup checklist
Firmware current
WPA3 Personal or WPA3 transition mode
Long unique passphrase recorded in manager
WPS PIN disabled
Administration password changed
Guest network enabled for visitors
```

La vista de interfaz demuestra que la laptop se unió con la seguridad y tasa previstas. Los listados de perfiles exponen redes vecinas guardadas que la conexión automática podría preferir tras desplazamientos. La lista de verificación convierte la búsqueda en menús en resultados de política: firmware actual, modo personal moderno, manejo robusto del secreto compartido y separación de invitados. Cualquier elemento sin marcar se convierte en una acción fechada en las notas del hogar en lugar de una intención vaga.

| Modo | Credencial | Ideas clave | Ajuste típico |
| --- | --- | --- | --- |
| WPA | Frase de contraseña compartida heredada | Mejora provisional sobre WEP | Evitar en configuraciones nuevas |
| WPA2 Personal | Frase de contraseña compartida PSK | AES CCMP generalizado | Respaldo para dispositivos heredados |
| WPA3 Personal | Frase de contraseña compartida SAE | Resistencia fuera de línea, secreto directo | Predeterminado doméstico moderno |
| WPA2 o WPA3 Enterprise | 802.1X por usuario y RADIUS | Revocación y auditoría individuales | Escuelas y organizaciones |
| Red de invitados | Frase de contraseña separada | Aislamiento de clientes frente a la LAN | Visitantes y segregación IoT |

## Errores comunes

- Dejar habilitado WPS PIN en un router doméstico orientado a internet.
- Compartir una frase de contraseña corta entre invitados, inquilinos y antiguos ocupantes durante años.
- Elegir el modo de transición WPA3 para siempre sin un plan de migración.
- Tratar el modo Enterprise como un ajuste doméstico de frase de contraseña más fuerte.
- Pegar con cinta la contraseña de administrador en el router en lugar de usar un gestor.

## Enfoque del examen

- WPA2 Personal usa una PSK compartida con AES CCMP.
- WPA3 Personal usa intercambio de claves SAE.
- El modo Enterprise usa autenticación por usuario 802.1X.
- Las redes de invitados aíslan el acceso de visitantes.
- La higiene de firmware, frase de contraseña y credencial de administración completa lo básico.

## Resumen

- La elección de modo sigue al soporte de dispositivos y al modelo de credenciales.
- Personal se adapta a hogares. Enterprise se adapta a organizaciones con RADIUS.
- La rotación sigue eventos de divulgación, no solo calendarios.
- Los detalles del cliente verifican el modo negociado tras la configuración.
- Segregue deliberadamente invitados y dispositivos IoT frágiles.
