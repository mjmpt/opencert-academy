---
id: sscp-l-5.3
exam: isc2-sscp
exam_version: exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)
objective_ids:
- sscp-5.3
lang: es
title: 'Protocolos seguros: TLS, IPsec, SSH y canales autenticados'
summary: Los protocolos seguros combinan autenticación, intercambio de claves, cifrado e integridad para canales. TLS protege sesiones de aplicación,
  IPsec protege paquetes de red y SSH protege la administración remota. Los suelos de configuración importan más que las funciones de negociación
  dejadas abiertas a la degradación. La validación de certificados y la identidad del endpoint deciden si el cifrado alcanza a la parte correcta.
  La salud de protocolos necesita monitorización de versiones obsoletas, suites débiles y certificados vencidos.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/52/r2/final
  title: NIST SP 800-52 Rev. 2, TLS Implementation Guidelines (NIST)
  checked: 2026-12-10
  expect:
  - Guidelines for the Selection, Configuration, and Use of Transport Layer Security (TLS) Implementations
- url: https://www.rfc-editor.org/rfc/rfc8446.txt
  title: RFC 8446, TLS 1.3 (IETF)
  checked: 2026-12-10
  expect:
  - Transport Layer Security (TLS) Protocol Version 1.3
- url: https://www.rfc-editor.org/rfc/rfc9325.txt
  title: RFC 9325, Recommendations for Secure Use of TLS and DTLS (IETF)
  checked: 2026-12-10
  expect:
  - Recommendations for Secure Use of Transport Layer Security (TLS)
- url: https://www.rfc-editor.org/rfc/rfc4301.txt
  title: RFC 4301, Security Architecture for IP (IETF)
  checked: 2026-12-10
  expect:
  - Security Architecture for the Internet Protocol
- url: https://www.rfc-editor.org/rfc/rfc4251.txt
  title: RFC 4251, Secure Shell Protocol Architecture (IETF)
  checked: 2026-12-10
  expect:
  - Secure Shell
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
Una clínica conecta tres sedes por Internet, permite administrar servidores a distancia a las personas administradoras y publica un portal de pacientes mediante HTTPS. Una revisión encuentra una VPN con ajustes obsoletos, SSH abierto a adivinaje de contraseñas y un certificado del portal cuyo nombre obliga a las visitas a hacer clic superando advertencias para aceptarlo. La gerencia pregunta qué protocolo seguro corresponde a cada lugar y qué configuración demuestra cada uno. Esta lección mapea TLS, IPsec y SSH a sus trabajos apropiados y a los ajustes que los mantienen honestos.
:::

## Lo que necesita saber

### Qué debe unir un protocolo seguro

Un protocolo seguro es más que cifrado en un cable. Debe autenticar el otro endpoint, acordar claves de sesión frescas sin exponer secretos, cifrar el tráfico, detectar manipulaciones y resistir la repetición entre conexiones. Un intercambio de claves que deja la identidad sin autenticar invita a intermediarios a terminar ambos lados por separado. El cifrado sin integridad invita a volteos de bits y trucos de relleno. La negociación que permite versiones obsoletas invita ataques de degradación cuando los servidores aceptan opciones débiles por compatibilidad. Los diseños sólidos vinculan estas piezas en un único handshake autenticado, derivan claves efímeras de sesión para secreto hacia adelante y hacen vencer las sesiones con vidas útiles sensatas. Los enunciados de examen señalan las necesidades de protocolo con descripciones de ruta: datos de aplicación en redes públicas apuntan a TLS, flujos de paquetes entre sedes apuntan a IPsec y administración remota por shell apunta a SSH. Nombrar correctamente la capa y las partes es la primera decisión. Los suelos de configuración deciden después si el protocolo elegido entrega de verdad sus promesas.

### TLS para sesiones de aplicación

Transport Layer Security protege el tráfico cliente servidor de aplicación, más visiblemente HTTPS para navegadores y API. El handshake autentica al servidor mediante certificados, autentica opcionalmente a los clientes, acuerda claves efímeras y deriva claves simétricas de sesión para protección masiva. La orientación moderna favorece TLS 1.3 donde sea posible e impone TLS 1.2 como suelo con suites fuertes con secreto hacia adelante, desactivando cifradores retirados, trucos de compresión y debilidades de renegociación. La validación de certificados forma parte de la promesa del protocolo: coincidencia de nombre de host, confianza en la cadena, vencimiento y conocimiento de revocación. Una advertencia de certificado del portal que obliga a los usuarios a hacer clic destruye la autenticación del servidor aunque el tráfico esté cifrado hacia una persona impostora. TLS mutuo extiende la autenticación de cliente para llamadas de servicio a servicio usando certificados en ambos lados. Las operaciones monitorizan fechas de vencimiento, aceptación de suites desde escaneos externos y tasas de error tras elevar los suelos. Las respuestas de examen deben combinar suelos de versión de protocolo con certificados verificados y secreto hacia adelante, no solo cifrado.

### IPsec y SSH en sus capas

IPsec opera en la capa de red y protege paquetes IP entre hosts, pasarelas o sedes. Las asociaciones de seguridad definen algoritmos, claves y vidas útiles, el intercambio de claves por Internet los negocia, y los modos de encapsulación o transporte deciden qué se protege. Las VPN IPsec de sitio a sitio convienen a enlaces de sucursales, mientras IPsec de host a host puede asegurar flujos sensibles en redes compartidas. Su fortaleza es la transparencia para las aplicaciones; su costo es la complejidad de configuración en torno a asociaciones de seguridad, traducción de direcciones de red y paso por firewall para el tráfico IKE y ESP. Secure Shell, SSH, protege la administración remota y el tunelado en la capa de aplicación. La verificación de clave de host autentica a los servidores, la autenticación de usuario con clave pública resiste el adivinaje de contraseñas y las protecciones de canal transportan shell, transferencia de archivos y conexiones reenviadas. Exponer SSH para inicio de sesión con contraseña sin límites de ritmo repite el problema de adivinaje de la clínica. Los enunciados de examen distinguen las capas por alcance: el tráfico completo de un sitio sugiere IPsec, las sesiones de navegador y API sugieren TLS, y las shells de administración sugieren SSH con inicio basado en claves.

### Configuración, monitorización y retirada

Los protocolos seguros decaen por excepciones de compatibilidad. Clientes viejos exigen suites débiles, los certificados vencidos permanecen en subdominios olvidados y las pasarelas VPN mantienen transformaciones obsoletas activadas para un socio que nadie usa. Los programas de salud escanean la postura de protocolos desde fuera como un atacante, inventarían certificados con alertas de vencimiento, prueban la validación desde dispositivos de usuarios y retiran versiones por fechas publicadas. Registrar los fallos de handshake revela intentos de degradación y clientes rotos antes de que los usuarios se quejen. Los tamaños de intercambio de claves, los algoritmos de firma y las vidas de sesión siguen estándares vigentes en lugar de valores por defecto del proveedor congelados en la compra. La respuesta a incidentes trata el compromiso de protocolos con seriedad, ya que las claves de sesión y las anclas de confianza acotan la exposición. Las respuestas de examen que combinan la elección correcta de capa con suelos probados, identidades verificadas y monitorización de vencimientos superan a las que nombran un protocolo moderno dejando advertencias, contraseñas o suites obsoletas en su lugar. Cifrar hacia la parte equivocada, o mediante una negociación debilitada, es un fallo con una etiqueta premium.

## Cómo funciona en la práctica

La clínica audita cada canal desde fuera y registra las correcciones. El extracto siguiente muestra un patrón de comprobación TLS y las decisiones de configuración resultantes.

```text
Patrón de comprobación de protocolo externo, portal de clínica
Inspeccione los parámetros negociados que se presentan al cliente:
openssl s_client -connect portal.clinic.example:443 -servername portal.clinic.example
Registre de la salida: versión del protocolo, conjunto de cifrado, fechas del certificado y emisor.
Decisiones registradas después de la auditoría:
  Portal: TLS 1.2 como mínimo con conjuntos que ofrecen secreto hacia adelante; nombre del certificado corregido
  API del socio: TLS mutuo para los sistemas de la clínica; se rechazan las llamadas sin cifrar del socio
Vínculos entre sitios: túneles IPsec solo entre puertas de enlace; rutas IKE y ESP limitadas por regla
Administración: inicio de sesión solo con clave SSH, inicio con contraseña deshabilitado y claves de host fijadas en la documentación
```

La elección de capa y la disciplina de configuración aparecen juntas. El portal usa TLS con identidad verificada, los enlaces de sede usan IPsec entre pasarelas donde los flujos completos de tráfico necesitan protección, y la administración usa SSH sin exposición de contraseñas. La comprobación externa importa porque la postura de protocolos debe juzgarse como la ven clientes y atacantes, no como las administraciones esperan haberla configurado. La corrección del certificado restaura la autenticación que el cifrado solo no podía prestar. Para el examen, sitúe el protocolo en la capa correcta, autentique el endpoint, imponga suelos de versión y suite, proteja las claves con secreto hacia adelante donde se apoye y monitorice vencimientos e intentos de degradación. Un protocolo moderno nombrado con advertencias que se superan con clics no es comunicación segura.

### Comparación

| Protocolo | Capa y partes | Configuración característica |
| --- | --- | --- |
| TLS | Sesiones de aplicación, cliente y servidor | Suelo de versión, suites con secreto hacia adelante, certificados verificados |
| IPsec con IKE | Paquetes de red, hosts o pasarelas de sede | Transformaciones fuertes, asociaciones de seguridad limitadas y vidas útiles |
| SSH | Sesiones de administración remota y túneles | Verificación de clave de host e inicio de usuario basado en claves |
| TLS mutuo | Aplicaciones que autentican ambos endpoints | Certificados en cliente y servidor con disciplina de rotación |
| HTTP en claro o estilo telnet | Sin protección de canal | Rechazado para rutas sensibles, sustituido por protocolos seguros |

Haga corresponder el protocolo con capa y partes, y después demuestre la configuración. La verificación de identidad decide si el tráfico cifrado alcanza el endpoint previsto.

:::predict Una transferencia programada usa una conexión cifrada. Después de reemplazar un servidor, el cliente informa que la identidad del host es desconocida. ¿Debe el operador aceptar la nueva identidad basándose únicamente en la ventana de mantenimiento?
Pause la transferencia y verifique la identidad del reemplazo con el registro aprobado mediante un canal independiente. La ventana explica por qué podría producirse un cambio, pero no establece qué servidor respondió.
:::

:::warning Errores comunes
- Elegir TLS para tráfico de sitio o IPsec para sesiones de navegador ignorando las capas.
- Aceptar advertencias de certificado que destruyen la autenticación del servidor mientras el tráfico permanece cifrado.
- Dejar versiones obsoletas y suites débiles activadas por compatibilidad olvidada.
- Exponer el inicio de sesión con contraseña de SSH a adivinaje ilimitado desde redes públicas.
- Negociar cifrado sin integridad, resistencia a repetición ni identidad del endpoint.
:::

:::exam-lens Enfoque del examen
- Sitúe TLS, IPsec y SSH en sus capas correctas para el tráfico de un enunciado.
- Exija intercambio de claves autenticado con secreto hacia adelante y protección de integridad.
- Imponga suelos de versión y cifrado, y monitorice intentos de degradación.
- Verifique certificados, claves de host y ambos endpoints donde se aplique autenticación mutua.
- Siga el vencimiento de certificados, los escaneos de protocolos y la retirada de ajustes obsoletos.
:::

## Resumen

- Los protocolos seguros combinan autenticación, intercambio de claves, cifrado e integridad para canales.
- TLS protege sesiones de aplicación, IPsec protege paquetes de red y SSH protege la administración remota.
- Los suelos de configuración importan más que las funciones de negociación dejadas abiertas a la degradación.
- La validación de certificados y la identidad del endpoint deciden si el cifrado alcanza a la parte correcta.
- La salud de protocolos necesita monitorización de versiones obsoletas, suites débiles y certificados vencidos.
