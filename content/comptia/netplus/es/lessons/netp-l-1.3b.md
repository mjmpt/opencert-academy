---
id: netp-l-1.3b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.3]
lang: es
title: "Conectividad en la nube: VPN, enlaces directos y puertas de enlace"
summary: "Cómo una organización llega a su red en la nube mediante VPN, circuitos dedicados y endpoints privados, y los compromisos entre ellos."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc4301
    title: "RFC 4301, Security Architecture for the Internet Protocol (IETF)"
    checked: 2026-11-23
    expect: ["ipsec"]
  - url: https://csrc.nist.gov/glossary/term/virtual_private_network
    title: "Virtual private network (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["virtual private network"]
  - url: https://www.rfc-editor.org/rfc/rfc4364
    title: "RFC 4364, BGP/MPLS IP Virtual Private Networks (IETF)"
    checked: 2026-11-23
    expect: ["vpn"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Picos de latencia en VPN de internet motivan evaluar un enlace directo
La tienda web del minorista funciona, pero el tráfico de compra hacia la base de datos local cruza una VPN IPsec sobre Internet público. Durante una rebaja el túnel se cae dos veces, la latencia pasa de 20 ms a 140 ms y los pedidos caducan. El director de sistemas pregunta si una "conexión directa" sería mejor y cuánto cuesta. El técnico tiene que comparar las opciones de conectividad disponibles y recomendar una, incluido un diseño resiliente.
:::

## Comparar VPN sitio a sitio, enlaces privados directos y gateways

### Opción 1: VPN por Internet

Una VPN IPsec crea un túnel cifrado a través de Internet entre su puerta de enlace y la puerta de enlace privada virtual del proveedor. IPsec (RFC 4301) ofrece autenticación y cifrado en la capa IP. En modo túnel se encapsula el paquete original completo; en modo transporte solo se protege la carga útil. Puntos clave:

- Rápida de desplegar (minutos u horas), de bajo coste y cifrada.
- El rendimiento depende de la ruta por Internet. El ancho de banda lo limita la puerta de enlace y suele estar en el rango de un gigabit por túnel en servicios habituales.
- Use dos túneles a dos extremos del proveedor y enrutamiento dinámico (BGP) para la conmutación por error.

### Opción 2: Conexión privada dedicada

Los proveedores ofrecen un circuito físico o virtual que evita Internet público. Cada nube lo llama de forma distinta (por ejemplo Direct Connect, ExpressRoute o Interconnect), pero el concepto es el mismo: un circuito de capa 2 o capa 3 entre su sede o su espacio de colocación y el borde del proveedor.

- Latencia y rendimiento predecibles.
- El tráfico es privado, pero **no está cifrado por defecto**. Añada IPsec o MACsec si la política exige cifrado.
- Tarda semanas en aprovisionarse y tiene un coste recurrente de puerto o de circuito.
- A menudo usa por debajo la red MPLS de un operador. Las VPN MPLS (RFC 4364) separan a los clientes mediante instancias de enrutamiento y reenvío virtual (VRF).

### Opción 3: Endpoints privados y enlaces de servicio

Un **endpoint privado** expone un servicio de la plataforma (por ejemplo almacenamiento de objetos o una base de datos) con una dirección IP privada dentro de su VPC, de modo que el tráfico nunca toca Internet público. Un enlace de **peering de VPC** une dos VPC y enruta entre ellas, pero no es transitivo: si A tiene peering con B y B con C, A no puede llegar a C a través de B. Una **puerta de enlace de tránsito** es un centro que conecta muchas VPC y VPN, y elimina el problema del peering en malla completa.

### Opción 4: Conectividad desde el lado del usuario

Los usuarios remotos llegan a los SaaS directamente por Internet, por eso muchas empresas añaden un **servicio de acceso seguro en el borde (SASE)** o una **puerta de enlace web segura** en lugar de hacer retorno hacia la sede central. El **acceso de red de confianza cero (ZTNA)** da a cada usuario un túnel por aplicación en lugar de un acceso amplio a la red.

### Comparación de las opciones

| Opción | Latencia | Cifrada | Tiempo de puesta en marcha | Coste | Ideal para |
|---|---|---|---|---|---|
| VPN por Internet | Variable | Sí | Horas | Bajo | Sedes pequeñas, ruta de respaldo, arranque de proyectos |
| Circuito dedicado | Estable, baja | No por defecto | Semanas | Alto | Bases de datos, transferencias grandes de datos |
| Endpoint privado | Baja (dentro del proveedor) | Red del proveedor | Minutos | Bajo | Servicios de plataforma |
| Peering | Baja | Red del proveedor | Minutos | Bajo | Dos VPC en un diseño pequeño |
| Puerta de enlace de tránsito | Baja | Red del proveedor | Minutos | Por conexión | Muchas VPC y sedes |

### Enrutamiento a través del enlace

Las rutas estáticas funcionan para una subred en cada sentido. El enrutamiento dinámico con BGP (RFC 4271) anuncia los prefijos automáticamente y le permite preferir una ruta. Diseño típico: circuito dedicado principal con una preferencia BGP más alta (preferencia local) y una VPN como respaldo. Recuerde configurar la **MTU**: un túnel IPsec la reduce, y fijar el tamaño máximo de segmento (MSS) en unos 1350 a 1400 bytes evita que las conexiones se queden bloqueadas.

## Equilibrar costo, cifrado y rendimiento WAN determinista

El arquitecto propone un circuito dedicado como principal, con la VPN existente como respaldo:

```
Head office router  ==== dedicated circuit (BGP AS 65010) ====  Cloud gateway
                    ---- IPsec VPN (backup, BGP AS 65010)  ----
```

Idea de configuración en un router de borde (estilo Cisco, simplificada):

```
router bgp 65010
 neighbor 169.254.10.1 remote-as 64512
 neighbor 169.254.10.1 route-map PREFER-CIRCUIT in
 neighbor 169.254.20.1 remote-as 64512
route-map PREFER-CIRCUIT permit 10
 set local-preference 200
```

El vecino del circuito recibe preferencia local 200, mientras que el vecino de la VPN mantiene el valor por defecto de 100, de modo que el circuito gana mientras la sesión esté activa. Cuando el circuito falla, BGP retira sus rutas y el tráfico pasa a la VPN en segundos.

Para verificar la ruta en un host Linux de la nube:

```
$ traceroute -n 192.168.5.20
 1  10.20.2.1  0.4 ms
 2  169.254.10.1  1.1 ms
 3  192.168.5.20  3.2 ms
```

El salto 2 es la dirección de enlace del circuito dedicado. Tras una prueba de conmutación por error, el salto 2 mostraría en su lugar la dirección del túnel VPN y la latencia subiría.

Antes de contratar, el equipo comprueba: el ancho de banda necesario (solo la copia de seguridad nocturna son 800 GB), si hay un proveedor de colocación cercano, el plazo de entrega y si la política exige cifrado en el circuito. Los datos clasificados como confidenciales van con IPsec sobre el circuito.

### Coste y factores de decisión

Compare las opciones por algo más que el precio mensual. Pregunte cuántos datos se mueven cada día, si la aplicación es muy conversacional (muchas idas y vueltas pequeñas sufren con la latencia), cuál debe ser el tiempo de recuperación si el enlace falla y si una norma de cumplimiento exige que el tráfico nunca toque Internet público. Una réplica de base de datos que envía 800 GB cada noche encaja bien con un circuito dedicado, porque las tarifas de transferencia por gigabyte suelen ser más bajas en él. Un entorno de desarrollo que usan diez ingenieros encaja bien con una VPN. Mida antes de decidir: ejecute `ping` e `iperf3` a través de la VPN existente en hora punta y anote latencia, jitter y rendimiento para que el caso de negocio se apoye en cifras.

```
$ iperf3 -c 192.168.5.20 -t 10
[ ID] Interval        Transfer     Bitrate         Retr
[  5] 0.00-10.00 sec   412 MBytes   346 Mbits/sec   87
```

Un número alto de retransmisiones (`Retr`) en una ruta VPN sugiere pérdida o una discrepancia de MTU, y eso es una prueba a favor de una ruta mejor.

Verifique números ASN BGP, interconexiones redundantes en instalaciones distintas y temporizadores de conmutación.

:::predict ¿Por qué un equipo sigue ejecutando IPsec sobre un enlace privado dedicado a la nube?
El enlace dedicado evita internet público y estabiliza la latencia, mientras IPsec aporta cifrado extremo a extremo.
:::

:::warning Evitar depender de un solo enlace en la nube sin enrutamiento de respaldo
- **Suponer que un circuito dedicado está cifrado.** Privado no significa cifrado.
- **Un solo circuito, un solo proveedor.** Una avería del operador lo tumba. Planifique una segunda ruta.
- **Esperar que el peering de VPC sea transitivo.** Usa una puerta de enlace de tránsito cuando muchas redes deben comunicarse.
- **Olvidar la MTU y el MSS.** La sobrecarga del túnel provoca bloqueos en transferencias grandes.
- **Prefijos solapados.** BGP no puede arreglar dos sedes con la misma subred.
- **Hacer retorno del tráfico SaaS.** Enviar Microsoft 365 o tráfico similar por el centro de datos añade latencia sin beneficio.
:::

:::exam-lens Elegir conectividad cloud según SLA, rendimiento y seguridad
- Elija entre VPN, conexión directa, peering y endpoints privados según los requisitos (coste, latencia, velocidad de despliegue, privacidad).
- Explique que los enlaces dedicados son privados, pero es posible que haya que añadir cifrado.
- Identifique la función de una puerta de enlace de tránsito y la naturaleza no transitiva del peering.
- Describa la VPN de sitio a sitio frente a la VPN de cliente en un escenario de nube.
- Use una ruta principal y una de respaldo con enrutamiento dinámico.

Puntos clave:

- Las VPN por Internet son rápidas y cifradas, pero comparten la imprevisibilidad de Internet.
- Los circuitos dedicados ofrecen un rendimiento estable y necesitan cifrado aparte si se exige.
- Los endpoints privados mantienen el tráfico de servicios fuera de Internet público, y las puertas de enlace de tránsito simplifican los diseños de centro y radios.
- La preferencia BGP permite que un circuito sea el principal y una VPN el respaldo.
- Planifique rangos de direcciones únicos, la MTU y la redundancia antes de contratar el circuito.
:::
