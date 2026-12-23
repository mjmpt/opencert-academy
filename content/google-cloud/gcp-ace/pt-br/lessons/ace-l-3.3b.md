---
id: ace-l-3.3b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.3]
lang: pt-br
title: "Operações de DNS e de balanceadores de carga"
summary: "Opere balanceadores de carga e DNS: alterações de backends, ajuste de verificações de integridade, certificados, Cloud CDN, logs e falhas comuns."
origin: ai-draft
sources:
  - url: https://cloud.google.com/load-balancing/docs/health-checks
    title: "Health checks overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["health check"]
  - url: https://cloud.google.com/dns/docs/overview
    title: "Cloud DNS overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["cloud dns"]
  - url: https://cloud.google.com/load-balancing/docs/load-balancing-overview
    title: "Cloud Load Balancing overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["load balancer"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário operacional
Depois da versão de sexta-feira, os clientes veem erros 502 intermitentes na loja. O balanceador de carga mostra um grupo de backends como não saudável, um certificado está para expirar, e a equipe de marketing mudou o site para um novo IP, mas reclama que alguns usuários ainda chegam ao antigo. Você precisa ler o estado do balanceador de carga, corrigir a causa e fazer as mudanças de DNS sem indisponibilidade.
:::

## Operação de Cloud DNS e balanceadores

### Lendo a integridade do balanceador de carga

Cada serviço de backend mostra quantos backends estão saudáveis. Um backend é marcado como **não saudável** quando as sondagens falham com mais frequência do que o **limite de não saudável**, e volta a ser saudável depois de sucessos suficientes. Configurações que você pode ajustar em uma verificação de integridade:

| Configuração | Significado |
|---|---|
| Intervalo de verificação | Tempo entre as sondagens de cada sondador |
| Tempo limite | Quanto tempo esperar por uma resposta |
| Limite de saudável | Sucessos consecutivos antes de marcar como saudável |
| Limite de não saudável | Falhas consecutivas antes de marcar como não saudável |
| Porta e caminho da requisição | O que é sondado, idealmente um endpoint real de prontidão |

As sondagens vêm dos intervalos do Google, que o firewall precisa permitir. Se **todos** os backends estiverem não saudáveis, um Application Load Balancer externo global devolve 502 ou 503. Se apenas uma zona estiver ruim, o tráfego migra para os backends saudáveis conforme as configurações de capacidade.

A **drenagem de conexões** (nos serviços de backend) dá a um backend removido ou não saudável tempo para terminar as requisições em andamento, até um número de segundos. Ela evita erros durante as atualizações contínuas.

### Comportamento de backends e de capacidade

Os backends têm um **modo de balanceamento** (utilização, taxa ou conexões) e uma **capacidade**. O tráfego é enviado para a região mais próxima com capacidade, e depois transborda para as outras. A **afinidade de sessão** mantém um cliente no mesmo backend quando a aplicação precisa disso, ao custo de uma carga desigual. Um **tempo limite** no serviço de backend controla quanto tempo o balanceador de carga espera por uma resposta, e uploads longos ou relatórios podem precisar de um valor maior.

### Certificados

Um **certificado gerenciado pelo Google** é emitido e renovado automaticamente para domínios que apontam para o balanceador de carga, e leva algum tempo para ficar ativo depois que o DNS está correto. Um **certificado autogerenciado** exige que você envie novos arquivos antes da expiração. Use o **Certificate Manager** para gerenciar muitos certificados e casos de curinga. O monitoramento pode alertar sobre os dias até a expiração.

### Cloud CDN e Cloud Armor

O **Cloud CDN** armazena conteúdo em cache nos pontos de borda do Google para um serviço de backend ou bucket, controlado por modos de cache e cabeçalhos. O **Cloud Armor** aplica regras de WAF e de DDoS, limites de taxa e regras geográficas na borda. Ambos são ativados por serviço de backend.

### Operações de DNS

No Cloud DNS, você edita **conjuntos de registros** em uma **zona gerenciada**. O **TTL** (tempo de vida) controla por quanto tempo os resolvedores guardam uma resposta em cache. Planeje as mudanças: reduza o TTL para 60 segundos um dia antes da mudança, troque o registro e aumente o TTL depois. As **políticas de roteamento** permitem ponderar ou geolocalizar as respostas, e as políticas de failover apontam para um backup quando uma verificação de integridade falha. As alterações são aplicadas em **transações**, para que vários registros mudem juntos.

## Verificar health checks, certificados e rotas

Descubra quais backends estão não saudáveis, e por quê:

```bash
gcloud compute backend-services get-health web-be --global
gcloud compute health-checks describe web-hc
gcloud compute firewall-rules list --filter="allowed.ports:8080" --format="table(name,sourceRanges.list(),targetTags.list())"
```

Se a saída mostrar `UNHEALTHY` para todas as instâncias de um MIG, compare o caminho da sondagem com o que a nova versão serve. Uma versão que trocou `/healthz` por `/health` explicaria o problema. Corrija a verificação de integridade ou a aplicação, e depois acompanhe a recuperação:

```bash
gcloud compute health-checks update http web-hc --request-path=/health --unhealthy-threshold=3 --timeout=5s
gcloud compute backend-services update web-be --global --connection-draining-timeout=60
```

Verifique o status do certificado e a validação do domínio:

```bash
gcloud compute ssl-certificates describe web-cert --global --format="value(managed.status,managed.domainStatus)"
```

Um status `PROVISIONING` por muito tempo normalmente significa que o registro de DNS ainda não aponta para o IP do balanceador de carga. Corrija o DNS e aguarde.

Mova o site para um novo IP com o mínimo de impacto para os usuários. Reduza o TTL, troque o registro em uma única transação e verifique:

```bash
gcloud dns record-sets update shop.retail.example. --zone=retail-zone --type=A --ttl=60 --rrdatas=203.0.113.20
gcloud dns record-sets list --zone=retail-zone --name=shop.retail.example.
dig +short shop.retail.example @ns-cloud-a1.googledomains.com
```

Mantenha o IP antigo servindo tráfego até que o TTL antigo tenha expirado em todos os lugares, o que explica os usuários que ainda chegam ao endereço antigo. Ative o registro de requisições no serviço de backend para ver os códigos de resposta e a latência por requisição:

```bash
gcloud compute backend-services update web-be --global --enable-logging --logging-sample-rate=0.5
```

Consulte os logs dos 502:

```bash
gcloud logging read 'resource.type="http_load_balancer" AND httpRequest.status=502' --limit=10 --format="value(timestamp,jsonPayload.statusDetails)"
```

O campo `statusDetails` informa o motivo, por exemplo `backend_connection_closed_before_data_sent_to_client` ou `failed_to_connect_to_backend`, o que separa uma queda de um problema de firewall.

### Sintomas típicos

| Sintoma | Causa provável | Correção |
|---|---|---|
| 502 com todos os backends não saudáveis | A verificação de integridade falha ou o firewall bloqueia as sondagens | Verifique o caminho, a porta e os intervalos do firewall |
| 502 depois de um período ocioso | O backend fecha a conexão keep-alive antes do LB | Aumente o keep-alive do servidor acima do tempo limite do LB |
| 404 vindo do balanceador de carga | O mapa de URLs não tem uma regra correspondente | Corrija a regra de host ou de caminho |
| Certificado preso em provisionamento | O DNS não aponta para o LB | Atualize o registro A |
| Usuários veem o site antigo | DNS em cache | Aguarde o TTL, e reduza-o antes das mudanças |

### Capacidade e comportamento de failover

Um Application Load Balancer externo global envia cada requisição para o backend mais próximo com capacidade livre, medida pelo modo de balanceamento que você configurou. Se você definir a utilização em 80 por cento de um grupo de três VMs e uma zona falhar, a carga migra para as zonas restantes até que elas atinjam a capacidade configurada, e depois transborda para outra região. Confirme que as configurações de capacidade prevejam uma falha, ou os clientes verão erros durante um incidente que o desenho deveria ter absorvido. O failover é automático quando as verificações de integridade falham, e os **grupos de failover** para balanceadores de carga passthrough internos permitem indicar backends de reserva que recebem tráfego quando o conjunto ativo cai abaixo de um limite.

Para os Application Load Balancers internos, lembre-se da sub-rede somente-proxy e do escopo regional. Para os Network Load Balancers passthrough, o IP do cliente é preservado e a resposta vai direto do backend, então o backend precisa aceitar o tráfego para o IP do balanceador de carga, e as regras de firewall devem ter como alvo os intervalos reais dos clientes. Um item comum de prova contrasta o caso de proxy, em que o backend vê o endereço do proxy e o IP real do cliente chega no cabeçalho `X-Forwarded-For`, com o caso passthrough.

## Pontos de atenção operacionais

- **Verificação de integridade na página raiz que depende de um banco de dados.** Uma falha momentânea do banco remove todos os backends. Use uma verificação leve.
- **Mudar o DNS com um TTL longo.** A reversão leva horas.
- **Nenhum log no serviço de backend.** Você então adivinha as causas dos erros 5xx.
- **Deixar um certificado gerenciado expirar ao remover o registro de DNS.** A renovação exige que o domínio continue apontando para o balanceador de carga.
- **Afinidade de sessão em todo lugar.** Ela desbalanceia a carga e esconde problemas de desenho com estado.
- **Remover um backend de imediato.** Sem drenagem de conexões, as requisições em andamento falham.

:::warning Erros HTTP 502 do balanceador geralmente apontam para backends ou health checks
Quando um Application Load Balancer retorna HTTP `502` ou marca todo um pool de backends como `UNHEALTHY`, verifique se as regras de firewall permitem as sondas de health check do Google Cloud (`35.191.0.0/16` e `130.211.0.0/22`), se o backend está realmente ouvindo na **named port** configurada e se o caminho da solicitação de health check retorna HTTP `200`.
:::

:::exam-lens O que o exame testa
- Diagnostique backends não saudáveis a partir das verificações de integridade e das regras de firewall.
- Ajuste verificações de integridade, tempos limite e drenagem de conexões.
- Entenda o provisionamento de certificados gerenciados e a dependência do DNS.
- Planeje as mudanças de DNS usando TTLs.
- Leia os logs do balanceador de carga para encontrar as causas dos erros 5xx.
:::
