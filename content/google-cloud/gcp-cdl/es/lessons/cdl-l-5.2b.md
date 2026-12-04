---
id: cdl-l-5.2b
exam: gcp-cdl
lang: es
title: "Productos de protección de red y datos, y cómo Google Cloud se gana la confianza"
summary: "Qué hacen Cloud VPC, los firewalls, Cloud VPN, Cloud Interconnect, Cloud Armor, Identity-Aware Proxy, Certificate Manager, Cloud Logging, IAM, Sensitive Data Protection y Confidential Computing, y cómo la transparencia, las auditorías, la soberanía y la residencia de datos generan confianza."
---

## Escenario

Una aseguradora en Alemania está moviendo su sistema de administración de pólizas a Google Cloud. El comité de empresa, el delegado de protección de datos y el regulador tienen preguntas. El equipo de red debe conectar el centro de datos de la oficina central. El equipo web debe proteger el portal de clientes contra ataques. Los peritos de siniestros que trabajan desde casa necesitan acceso a una app interna sin una VPN incómoda. Y el delegado de protección de datos pregunta: "¿Cómo sabemos que Google hace lo que dice, y podemos mantener nuestros datos en la UE?"

## Lo que necesita saber
### Productos de seguridad de red

- **Cloud VPC (Virtual Private Cloud)**: una red privada definida por software para sus recursos de Google Cloud. Las redes VPC son globales, con subredes en las regiones que elija. Los recursos se comunican por direcciones IP internas sin pasar por internet.
- **Firewalls**: las reglas y políticas de firewall de VPC permiten o niegan el tráfico hacia y desde los recursos según rangos de IP, protocolos, puertos, etiquetas y cuentas de servicio. Negar por defecto el tráfico entrante y abrir solo los puertos necesarios sigue el mínimo privilegio.
- **Cloud VPN**: extiende de forma segura su red local a su red VPC mediante un túnel **IPsec** cifrado sobre internet. Se configura rápido y sirve para un ancho de banda moderado.
- **Cloud Interconnect**: una conexión privada y de alto ancho de banda entre su red y la de Google que no pasa por la internet pública. **Dedicated Interconnect** es un enlace físico directo en una instalación de colocation; **Partner Interconnect** conecta a través de un proveedor de servicios compatible.
- **Cloud Armor**: protege las aplicaciones expuestas a internet detrás de los balanceadores de carga de Google contra ataques **DDoS** y, como **firewall de aplicaciones web (WAF)**, contra ataques web comunes como la inyección SQL y el cross-site scripting.
- **Identity-Aware Proxy (IAP)**: controla el acceso a aplicaciones y VMs según la identidad del usuario y el contexto, en lugar de la ubicación en la red. Una forma de confianza cero de llegar a apps internas sin VPN.
- **Certificate Manager**: obtiene, despliega y administra certificados TLS para sus servicios, incluida la renovación automática, para que las conexiones cifradas no fallen cuando vence un certificado.

| Necesidad | Producto |
|---|---|
| Red privada para los recursos en la nube | Cloud VPC |
| Permitir o bloquear tráfico según reglas | Reglas y políticas de firewall |
| Enlace cifrado con la oficina sobre internet | Cloud VPN |
| Enlace privado y de alto ancho de banda con un centro de datos | Cloud Interconnect |
| Detener ataques DDoS y web en el borde | Cloud Armor |
| Llegar a apps internas por identidad, sin VPN | Identity-Aware Proxy |
| Administrar y renovar certificados TLS | Certificate Manager |

### Productos de datos, identidad y visibilidad

- **IAM**: quién puede hacer qué sobre qué recurso.
- **Cloud Logging**: reúne, guarda y busca registros, incluidos los Cloud Audit Logs, para investigaciones y evidencia de cumplimiento.
- **Sensitive Data Protection**: descubre, clasifica y desidentifica datos sensibles, como nombres, números fiscales o datos de salud, por ejemplo enmascarándolos en conjuntos de datos de prueba.
- **Confidential Computing**: mantiene los datos cifrados mientras se procesan.

### Cómo Google Cloud se gana y mantiene la confianza

La confianza se construye con evidencia, no con promesas. La guía del examen nombra varios mecanismos:

- **Informes de transparencia**: Google publica datos sobre las solicitudes gubernamentales de datos de usuarios y cómo responde, y documenta sus políticas para esas solicitudes.
- **Auditorías de terceros**: auditores independientes evalúan Google Cloud frente a estándares como ISO/IEC 27001, SOC 1, SOC 2 y SOC 3, y PCI DSS.
- **Recursos de cumplimiento**: el centro de recursos de cumplimiento enumera certificaciones y regulaciones, y los clientes pueden descargar informes de auditoría mediante **Compliance Reports Manager**.
- **Soberanía digital**: dar a los clientes control sobre sus datos, operaciones y software, por ejemplo sobre quién puede acceder a los datos y dónde se guardan las claves.
- **Residencia de datos**: elegir la ubicación geográfica donde se guardan los datos. **Assured Workloads** ayuda a imponerla con límites de datos, por ejemplo restringiendo los recursos a regiones de la UE, junto con controles de acceso y de personal.

| Pregunta de confianza | Mecanismo |
|---|---|
| ¿Google sigue sus propias reglas? | Auditorías de terceros y certificaciones |
| ¿Podemos obtener la evidencia? | Compliance Reports Manager |
| ¿Y las solicitudes de gobiernos? | Informes de transparencia y políticas publicadas |
| ¿Nuestros datos pueden quedarse en la UE? | Residencia de datos con límites de datos regionales (Assured Workloads) |
| ¿Mantenemos el control? | Opciones de soberanía: control de claves, controles de acceso |

## Cómo funciona en la práctica

El arquitecto de nube de la aseguradora escribe el diseño de seguridad.

```text
Connectivity
  head office  -> Partner Interconnect (2 links) to europe-west3
  branch sites -> Cloud VPN (IPsec) as backup path
Network
  one VPC, subnets in europe-west3 and europe-west4
  firewall: deny all ingress; allow 443 from load balancer ranges only
Customer portal
  external Application Load Balancer + Cloud Armor (DDoS, WAF rules)
  certificates: Certificate Manager, auto renewal
Adjuster app
  behind Identity-Aware Proxy; group claims-adjusters; managed devices only
Data
  Sensitive Data Protection masks customer data in test projects
  Cloud Logging keeps audit logs for 1 year
Compliance
  Assured Workloads folder with EU data boundary
  download ISO 27001 and SOC 2 reports from Compliance Reports Manager
```

### La respuesta al delegado de protección de datos

Los datos se quedan en regiones de la UE porque el límite de Assured Workloads bloquea recursos en otros lugares. Los informes de auditoría independientes muestran que los controles se prueban. Los informes de transparencia muestran cómo Google maneja las solicitudes de gobiernos. Los registros de auditoría muestran quién accedió a qué. El regulador recibe la misma evidencia.

### La respuesta a los peritos

Abren la app interna en un navegador. IAP verifica su identidad y que su dispositivo esté administrado, y luego los deja entrar. Sin cliente VPN, y la app nunca queda expuesta a la internet abierta.

## Errores comunes

- **Elegir VPN cuando la necesidad es un enlace grande, privado y estable.** Cloud Interconnect da más ancho de banda y no usa la internet pública.
- **Usar reglas de firewall para detener ataques web.** Los firewalls de red filtran puertos y direcciones; el WAF de Cloud Armor inspecciona las solicitudes web.
- **Abrir apps internas a internet o a una VPN amplia.** IAP da acceso basado en la identidad.
- **Dejar que venzan los certificados.** Certificate Manager automatiza la renovación.
- **Confundir residencia de datos con soberanía.** La residencia es dónde se guardan los datos; la soberanía es un control más amplio sobre datos, accesos y operaciones.

## Enfoque del examen

- Relacione Cloud VPC, firewalls, Cloud VPN, Cloud Interconnect, Cloud Armor, IAP y Certificate Manager con casos de uso.
- Reconoce el rol de IAM, Cloud Logging, Sensitive Data Protection y Confidential Computing.
- Describa cómo los informes de transparencia, las auditorías de terceros, los recursos de cumplimiento, la soberanía digital y la residencia de datos generan la confianza de los clientes.

## Resumen

- VPC y los firewalls crean y protegen redes privadas en la nube.
- Cloud VPN usa IPsec sobre internet; Cloud Interconnect es un enlace privado de alto ancho de banda.
- Cloud Armor bloquea ataques DDoS y web; IAP da acceso basado en la identidad sin VPN.
- Certificate Manager mantiene válidos los certificados TLS.
- Sensitive Data Protection encuentra y enmascara datos sensibles.
- Las auditorías, los informes de transparencia, los informes de cumplimiento, la soberanía y la residencia de datos generan confianza.
