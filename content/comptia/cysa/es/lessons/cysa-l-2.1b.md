---
id: cysa-l-2.1b
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-2.1
lang: es
title: 'Planificación de escaneos: alcance, programación, sensibilidad e integración con desarrollo seguro'
summary: Cómo planificar escaneos según ventanas de negocio, ubicación de escáneres, alcance y canalización de desarrollo de software.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/115/final
  title: SP 800-115, Technical Guide to Information Security Testing and Assessment (NIST)
  checked: 2026-11-23
  expect:
  - technical guide to information security testing
- url: https://www.cisecurity.org/cis-benchmarks
  title: CIS Benchmarks (CIS)
  checked: 2026-11-23
  expect:
  - benchmarks
- url: https://owasp.org/www-project-top-ten/
  title: OWASP Top 10 (OWASP)
  checked: 2026-11-23
  expect:
  - web application security risks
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
Una empresa de comercio electrónico ejecutó un escaneo completo un viernes por la tarde, durante la hora de más ventas de la semana. El escáner abrió miles de conexiones con el servicio de pago, los tiempos de respuesta se triplicaron y el servicio de asistencia recibió quejas de clientes. Por separado, el equipo de desarrollo publica dos veces al día y el escaneo mensual permite que una biblioteca vulnerable permanezca semanas en producción. Necesita un plan con escaneos suficientemente frecuentes y cuidadosos para que sean seguros.
:::

## Lo que necesita saber

### Alcance

El alcance define qué activos, redes, cuentas y aplicaciones incluye un escaneo, y cuáles excluye. Documentarlo protege al negocio, porque evita escaneos inesperados de sistemas de socios, y al analista, porque define una autorización clara. Debe incluir:

- Rangos IP, dominios y cuentas de nube incluidos.
- Exclusiones, como sistemas de terceros que la organización no posee, y el motivo.
- Sistemas que requieren manejo especial, como OT, dispositivos médicos y sistemas heredados.
- Quién aprueba cambios en el alcance.

Escanear sin permiso sistemas que no posee puede incumplir la ley o un contrato. Para servicios de nube y SaaS, siga la política de pruebas de penetración y escaneo del proveedor.

### Programación y frecuencia

La frecuencia debe depender del riesgo, la tasa de cambios y la exposición. Los sistemas expuestos a Internet y los activos que cambian a diario necesitan revisiones más frecuentes que los sistemas internos estables. Las normas de cumplimiento pueden establecer mínimos, pero el mínimo no es un objetivo. Combine escaneos programados con escaneos por evento: después de crear un servidor, aplicar un parche para verificarlo o anunciarse una vulnerabilidad importante.

Las ventanas de mantenimiento evitan cargar los sistemas de producción. Elija momentos de menor impacto para el negocio, avise a los responsables del servicio y acuerde quién detendrá el escaneo si causa problemas.

### Ubicación del escáner y diseño de red

- **Escáneres internos** dentro de las zonas muestran lo que ve un usuario interno y pueden autenticarse en los hosts. Ubíquelos donde las reglas de firewall no oculten los destinos. Un firewall entre el escáner y los destinos puede generar falsos negativos.
- **Escáneres externos**, a menudo alojados en la nube por un proveedor, muestran la perspectiva de Internet.
- **Motores de escaneo remotos** o agentes cubren sucursales y redes de nube sin abrir reglas amplias.
- **Ancho de banda y rendimiento.** Limite la cantidad de hosts y comprobaciones simultáneos. Use comprobaciones seguras para evitar caídas del servicio y límites de tasa en aplicaciones frágiles.

### Sensibilidad y plantillas

Los escáneres ofrecen plantillas de descubrimiento, red básica, auditoría completa, aplicaciones web y cumplimiento. Un escaneo con todos los plugins y cuentas predeterminadas puede causar interrupciones. La opción de sensibilidad determina el nivel de agresividad y si se prueban ataques de denegación de servicio. Mantenga políticas separadas por grupo de activos en vez de un solo perfil global.

### Integración con el desarrollo de software

Es menos costoso escanear antes de publicar. Las etapas habituales de una canalización de desarrollo seguro son:

| Etapa | Método | Detecta |
| --- | --- | --- |
| Confirmación de código | Pruebas estáticas de seguridad de aplicaciones (SAST) y búsqueda de secretos | Patrones de código inseguro y claves incluidas en el repositorio |
| Compilación | Análisis de composición de software (SCA) | Bibliotecas abiertas vulnerables y problemas de licencias |
| Empaquetado | Escaneo de imágenes de contenedores e infraestructura como código | Imágenes base vulnerables y plantillas inseguras |
| Pruebas | Pruebas dinámicas de seguridad de aplicaciones (DAST) | Fallas en ejecución, como inyección y errores de configuración |
| Publicación | Comprobaciones de políticas y líneas base de configuración | Desviaciones de las normas |
| Ejecución | Escaneo de vulnerabilidades en tiempo de ejecución y gestión de postura en nube | Nuevas CVE en software desplegado |

Una lista de materiales de software (SBOM) enumera los componentes de una compilación. Cuando aparece una CVE nueva, permite responder en minutos «¿Dónde usamos esta biblioteca?». OWASP Top 10 aporta un vocabulario compartido para problemas de aplicaciones que buscan los escáneres, como inyección, controles de acceso deficientes y componentes vulnerables.

### Escaneo de cumplimiento

El escaneo frente a una línea base, como CIS Benchmark o una norma interna, comprueba la configuración, no solo los parches. Adapte la línea base al entorno y registre las desviaciones aprobadas.

## Cómo funciona en la práctica

Resuelva ambos problemas de la empresa de comercio electrónico.

**1. Documente el alcance y la programación.**

```text
Estándar de análisis v2
Expuestos a Internet (shop.example.com, api.example.com): análisis externo semanal (martes 03:00 UTC), además de después de cada lanzamiento
Servidores internos: análisis semanal autenticado, sábados 01:00-05:00 hora local
Portátiles: agente continuo, informe diario
Servicio de pago: analizar solo con el analizador a 5 solicitudes/segundo, comprobaciones seguras, nunca los viernes de 12:00-20:00 hora local
Cuentas en la nube: análisis diario de postura mediante API y después de cada cambio de IaC
Fuera del alcance: páginas alojadas por el procesador de pagos (prohibidas por contrato), puerta de enlace de API del socio
```

**2. Ubique los escáneres.** Coloque uno interno en la VLAN de servidores, un motor remoto en la red virtual de nube y programe un escaneo externo desde un proveedor fuera de la red. Una regla de firewall permite que la dirección del escáner llegue a los puertos de gestión de los destinos y registra el acceso.

**3. Añada comprobaciones a la canalización.** La configuración de CI hace fallar una compilación si SCA encuentra una falla crítica con solución disponible y genera una advertencia para hallazgos medios.

```text
# CI job (generic)
- run: sca-scan --fail-on critical --only-fixed
- run: sast-scan --baseline main --fail-on high
- run: iac-scan terraform/ --fail-on high
- run: image-scan registry.example/shop:$BUILD --fail-on critical
```

**4. Verifique después de aplicar parches.** Cuando un equipo instala una corrección, vuelva a escanear solo ese activo, compare el resultado con el anterior y cierre el hallazgo cuando el escáner ya no lo detecte.

```text
Hallazgo: openssl 1.1.1k en web-04 (CVE-2021-3711)
Nuevo análisis 2026-11-23 02:40: paquete openssl 3.0.13 instalado -> RESOLVED
```

**5. Consulte la SBOM.** Aparece una vulnerabilidad crítica nueva en una biblioteca. Busque en el repositorio SBOM.

```text
$ grep -l '"name": "log4j-core"' sbom/*.json
sbom/shop-2026-11-20.json
sbom/inventory-api-2026-11-18.json
```

Dos aplicaciones la usan. Ahora sabe dónde aplicar parches sin escanear todo el entorno.

### Tabla de planificación

| Decisión | Preguntas |
| --- | --- |
| Alcance | ¿Qué se incluye y excluye, y quién lo aprobó? |
| Frecuencia | ¿Qué exposición tiene, cuánto cambia y qué exige la norma? |
| Ventana | ¿Cuándo es menor el impacto en el negocio y quién está de guardia? |
| Ubicación | ¿Puede el escáner alcanzar los destinos? ¿El firewall lo bloquea? |
| Intensidad | ¿Qué protegen las comprobaciones seguras y los límites de tasa? |
| Canalización | ¿En qué etapa es más barato detectar el problema? |

:::predict El servicio de pago se ralentiza durante un análisis programado y ese mismo día se despliega una nueva versión. ¿Qué debe hacer el responsable del análisis antes de reanudarlo?
Pause o reduzca el análisis según las condiciones de detención acordadas, avise al responsable del servicio y registre la hora y el impacto observado. Confirme los límites de concurrencia y solicitudes del analizador y elija una ventana de bajo impacto aprobada para el servicio de pago. La nueva versión también justifica una comprobación activada por el evento, pero debe usar un perfil seguro y un destino de preparación o producción autorizado. Verifique la disponibilidad del analizador y el alcance antes de interpretar un resultado sin hallazgos. Mantenga excluidos al procesador de pagos y otros sistemas de terceros, salvo que el contrato y el responsable autoricen explícitamente las pruebas. Después del análisis ajustado, compare el estado del servicio y la cobertura; documente las comprobaciones aplazadas y prográmelas en lugar de contar el trabajo interrumpido como completo.
:::

```oca-lab
{
  "id": "cysa-scan-plan-branch-01",
  "type": "branch",
  "title": "Recupérese de un análisis que interrumpe el servicio",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "El tiempo de respuesta del servicio de pago aumenta durante un análisis autorizado y el responsable informa de impacto en los clientes. ¿Qué debe hacer el responsable del análisis?",
      "choices": [
        {
          "label": "Pausar o limitar la velocidad según el plan de detención, avisar al responsable y registrar el impacto.",
          "verdict": "best",
          "outcome": "Se protege el servicio y se documenta la interrupción del análisis.",
          "explain": "La condición de detención acordada existe para limitar el daño operativo.",
          "next": "second"
        },
        {
          "label": "Continuar a la misma velocidad hasta que finalicen todas las comprobaciones.",
          "verdict": "avoid",
          "outcome": "El impacto en clientes podría continuar o aumentar.",
          "explain": "La exhaustividad no justifica ignorar los controles aprobados para el impacto en el servicio."
        }
      ]
    },
    "second": {
      "prompt": "Se interrumpió el análisis y hay una nueva versión programada. ¿Cómo debe planificarse la evaluación restante?",
      "choices": [
        {
          "label": "Marque el análisis como completo porque el analizador generó un informe.",
          "verdict": "avoid",
          "outcome": "El informe podría ocultar una cobertura incompleta.",
          "explain": "Una evaluación interrumpida requiere registros explícitos de cobertura y seguimiento."
        },
        {
          "label": "Acuerde una ventana y un perfil más seguros, verifique el alcance y luego registre y ejecute las comprobaciones aplazadas.",
          "verdict": "best",
          "outcome": "El equipo reanuda con carga controlada y un registro claro de cobertura.",
          "explain": "Un análisis reprogramado debe considerar la sensibilidad del servicio y el cambio de versión."
        }
      ]
    }
  }
}
```

:::warning Errores habituales
- **Escanear durante las horas de mayor actividad.** Acuerde ventanas y límites de tasa con los responsables del servicio.
- **Permitir que los firewalls oculten destinos.** Un escaneo desde una ubicación incorrecta puede producir un informe tranquilo y una falsa sensación de seguridad.
- **Hacer fallar compilaciones por cada hallazgo medio.** Los equipos buscarán formas de eludir el control. Bloquee lo importante y haga seguimiento del resto.
- **No tener SBOM ni inventario.** No podrá encontrar sistemas afectados cuando se anuncie una falla en una biblioteca.
- **Escanear a terceros sin permiso.** Revise los contratos y la política del proveedor.
- **No verificar las correcciones.** Un ticket cerrado es una afirmación. Un nuevo escaneo es una prueba.
:::

:::exam-lens Enfoque del examen
- Prepare un plan de escaneo según alcance, frecuencia, ventana, ubicación e intensidad.
- Explique en qué etapa del desarrollo encaja cada tipo de escaneo.
- Describa por qué se escanea de nuevo después de corregir.
- Reconozca cómo afectan los firewalls, el ancho de banda y la sensibilidad a los resultados.
- Identifique límites legales y contractuales para el escaneo.
:::

## Resumen

- Documente y apruebe alcance, horario, ubicación e intensidad, vinculándolos al riesgo.
- Los escaneos por evento complementan los programados.
- Adelante las comprobaciones: SAST, SCA, imágenes, IaC y DAST en la etapa más económica.
- La SBOM convierte una CVE de biblioteca en una búsqueda rápida.
- Verifique cada corrección con otro escaneo.
