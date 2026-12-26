---
id: cdl-l-1.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-1.2]
lang: pt-br
title: "A rede global do Google: endereços IP, DNS, latência, largura de banda, regiões, zonas e pontos de borda"
summary: "As palavras de rede que o exame usa e como regiões, zonas e pontos de borda do Google Cloud trabalham juntos para dar velocidade e disponibilidade."
origin: ai-draft
sources:
  - url: https://cloud.google.com/docs/geography-and-regions
    title: "Geography and regions (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["regions", "zones", "edge"]
  - url: https://cloud.google.com/compute/docs/regions-zones
    title: "Regions and zones (Compute Engine documentation)"
    checked: 2026-11-24
    expect: ["regions", "zones"]
  - url: https://cloud.google.com/dns/docs/overview
    title: "Cloud DNS overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["DNS", "domain"]
  - url: https://cloud.google.com/vpc/docs/ip-addresses
    title: "IP addresses (VPC documentation)"
    checked: 2026-11-24
    expect: ["IP address", "external"]
  - url: https://cloud.google.com/cdn/docs/overview
    title: "Cloud CDN overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud CDN", "cache"]
  - url: https://docs.cloud.google.com/load-balancing/docs/application-load-balancer
    title: "Application Load Balancer overview (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["healthy backend", "capacity"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Ticket da liquidação: páginas lentas na UE e risco de datacenter único
Um varejista brasileiro passa a vender em Portugal e na Espanha. Clientes europeus reclamam que páginas de produto levam mais de quatro segundos para abrir. O gerente de operações pergunta: "Por que o site está lento na UE com nosso link de 10 Gbps, e o que ocorre se o único datacenter cair durante a promoção?"
:::

## Termos de rede, regiões, zonas e pontos de borda

Responder dúvidas de desempenho geográfico começa por quatro conceitos essenciais:

- **Endereços IP**: identificadores numéricos únicos usados para entregar pacotes ao destino (`203.0.113.10` no IPv4; espaço muito maior no IPv6). Dentro de redes **VPC** do Google Cloud, **IPs internos (privados)** conectam VMs sem sair para a internet, enquanto **IPs externos (públicos)** expõem balanceadores aos compradores. Podem ser **efêmeros** (temporários) ou **estáticos** (reservados).
- **Cloud DNS**: traduz nomes legíveis como `shop.example.com` em IPs com zonas gerenciadas autoritativas distribuídas globalmente.
- **Latência**: atraso de ida e volta entre usuário e servidor em milissegundos. A distância física domina a latência: pacotes cruzando o Atlântico entre Lisboa e São Paulo acumulam atraso inevitável.
- **Largura de banda**: volume máximo de dados que um link transporta por segundo (como 1 Gbps ou 10 Gbps). Pense em uma rodovia: **largura de banda** é o número de faixas; **latência** é o tempo de viagem. Subir de 1 Gbps para 10 Gbps alarga a pista sem encurtar o oceano.

| Componente | Definição | Valor principal |
|---|---|---|
| **Região** | Área geográfica com múltiplas zonas (`europe-southwest1`, `southamerica-east1`) | Baixa latência e **residência de dados** |
| **Zona** | Área isolada dentro de uma região (`europe-southwest1-a`) | Isolamento de falhas, energia e rede próprias |
| **Ponto de borda (PoP)** | Entrada na rede privada de fibra do Google | Cache com **Cloud CDN** próximo aos usuários |
| **Rede privada global** | Backbone próprio submarino e terrestre | Tráfego rápido fora da internet pública |

Os recursos operam em três **escopos**: **zonais** (uma única zona, como VM e disco persistente), **regionais** (múltiplas zonas na mesma região, como managed instance group regional) e **multirregionais ou globais** (Cloud Storage multi-region, Spanner multi-region, Cloud DNS e global external Application Load Balancer).

Regra arquitetural: **distribua em múltiplas zonas** para alta disponibilidade zonal e **replique entre regiões** para recuperação regional contra desastres. Ao escolher regiões, pondere quatro critérios: **latência até os usuários**, **residência de dados e conformidade**, **disponibilidade e preços de serviços** e **pegada de carbono** regional publicada pelo Google.

## Acelerando tráfego global com Cloud CDN e balanceamento

As solicitações de um comprador em Madri entram na rede do Google por um ponto de presença próximo, por meio do provedor de internet. O **Cloud CDN** pode servir imagens ou folhas de estilo do cache de borda. Uma resposta ausente no cache ou uma solicitação dinâmica de pagamento pode chegar à origem. Neste exemplo, o **global external Application Load Balancer** usa Premium Tier e pode escolher um backend próximo, saudável e com capacidade. Se o mais próximo não puder atender, pode usar outra região configurada.

## Redesenho da loja em duas regiões

```text
1. DNS (Cloud DNS):
   shop.example.com  A  ->  um único endereço IP externo estático global

2. Roteamento (Global external Application Load Balancer):
   Backend 1: southamerica-east1 (grupo gerenciado de instâncias nas zonas a, b, c)
   Backend 2: europe-southwest1  (grupo gerenciado de instâncias nas zonas a, b, c)
   Política: priorizar backends regionais saudáveis próximos com capacidade disponível

3. Cache de borda (Cloud CDN):
   Armazenar imagens de produtos, CSS, JS e fontes em PoPs de borda próximos

4. Camada de dados:
   Catálogo replicado nas duas regiões; pedidos globais em um banco de dados multirregional
```

Evite pontos únicos de falha em uma única zona e prefira **IPs estáticos** ligados a balanceadores gerenciados. Conecte escritórios à VPC via **Cloud VPN** ou **Cloud Interconnect**, e teste failovers drenando uma zona trimestralmente.

## Entendendo escopos de recursos e continuidade de negócios

No Google Cloud, cada serviço opera em um escopo específico que determina tanto seu desempenho quanto sua tolerância a falhas:

- **Recursos zonais**: vivem em uma única zona (por exemplo, uma VM do **Compute Engine** ou um disco persistente zonal). Se aquela zona sofrer falha de energia ou rede, o recurso fica indisponível até a recuperação. Para proteger aplicações críticas, execute múltiplas réplicas em zonas distintas atrás de um balanceador de carga.
- **Recursos regionais**: replicam automaticamente entre várias zonas dentro da mesma região (por exemplo, um managed instance group regional ou um bucket regional do Cloud Storage). Uma falha isolada de zona não derruba o serviço.
- **Recursos multirregionais e globais**: abrangem várias regiões geográficas ao mesmo tempo (como **Cloud DNS**, **global external Application Load Balancer**, **Cloud Storage multi-region** e **Spanner multi-region**). Mesmo diante de um desastre regional completo, usuários continuam acessando a aplicação com mínimo impacto.

## Como escolher a região certa para cada carga

Ao implantar um novo serviço no Google Cloud, a escolha da região impacta diretamente experiência do usuário, conformidade e custo mensal:

1. **Proximidade com os usuários**: reduza a **latência** posicionando backends perto da maior concentração de clientes. Para o varejista que vende no Brasil e na Península Ibérica, atender tráfego europeu em `europe-southwest1` corta o atraso transatlântico pela metade ou mais.
2. **Residência de dados e regulações**: leis locais (como LGPD ou GDPR) frequentemente determinam onde dados pessoais podem ser armazenados e processados. Regiões e configurações multirregionais específicas ajudam a manter conformidade verificável.
3. **Disponibilidade de serviços e preços**: nem todos os recursos (como determinados aceleradores GPU/TPU) existem em todas as regiões, e as tarifas variam conforme energia, impostos e infraestrutura local.
4. **Sustentabilidade**: o Google publica indicadores de energia livre de carbono (CFE) por região, permitindo alinhar escolhas técnicas às metas ambientais da empresa.

## Rede privada do Google e boas práticas de operação

Ao contrário de provedores que devolvem tráfego à internet pública o tempo todo, o Google opera uma ampla rede privada de fibra óptica terrestre e submarina. Quando uma requisição entra por um **ponto de borda (PoP)** próximo ao cliente, o **Cloud CDN** entrega arquivos estáticos do cache local e encaminha requisições dinâmicas pelo backbone privado do Google até o backend regional saudável e com capacidade disponível.

Para equipes de operação, três hábitos simples evitam incidentes em datas de pico: reserve **IPs externos estáticos** para balanceadores e gateways DNS; use **Cloud DNS** com TTLs curtos durante migrações planejadas; e execute testes periódicos de failover simulando a indisponibilidade de uma zona completa. Assim, a arquitetura global deixa de ser apenas um diagrama no papel e se torna resiliência comprovada durante liquidações reais.

Além disso, monitore métricas de latência por região e taxa de acerto do cache (**cache hit ratio**) do **Cloud CDN** após cada grande campanha. Quedas no acerto de cache geralmente indicam cabeçalhos HTTP mal configurados ou excesso de parâmetros variáveis nas URLs, que obrigam o tráfego a atravessar novamente até o backend regional e elevam tanto o tempo de resposta quanto o custo de rede.

:::predict O time sugere subir o link em São Paulo de 1 Gbps para 10 Gbps para acelerar acessos em Lisboa. Isso resolve?
**Não.** Isso aumenta **largura de banda**, não **latência**. Implante um backend na Europa (`europe-southwest1`) atrás de um balanceador global e ative **Cloud CDN**.
:::

:::warning Pontos de borda não executam todo o seu aplicativo
Pontos de borda fazem cache (**Cloud CDN**) e terminam conexões. Computação dinâmica e bancos de dados continuam rodando em **regiões e zonas**.
:::

:::exam-lens O que o Cloud Digital Leader avalia em cdl-1.2b
Explique **IP**, **Cloud DNS**, **latência vs. largura de banda**, **regiões, zonas e pontos de borda**. Lembre: **multizona = HA zonal**, **multirregião = DR regional** e **Cloud CDN = cache próximo ao usuário**.
:::
