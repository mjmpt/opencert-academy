---
id: ace-l-3.1
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.1]
lang: pt-br
title: "Grupos de instâncias gerenciados, templates e autoscaling"
summary: "Execute frotas de VMs sem estado com templates de instância e grupos de instâncias gerenciados, configure autoscaling e autohealing e faça a implantação de atualizações."
origin: ai-draft
sources:
  - url: https://cloud.google.com/compute/docs/instance-templates
    title: "Instance templates (Google Cloud)"
    checked: 2026-11-23
    expect: ["instance template"]
  - url: https://cloud.google.com/compute/docs/instance-groups
    title: "Instance groups (Google Cloud)"
    checked: 2026-11-23
    expect: ["managed instance group"]
  - url: https://cloud.google.com/compute/docs/autoscaler
    title: "Autoscaling groups of instances (Google Cloud)"
    checked: 2026-11-23
    expect: ["autoscal"]
  - url: https://cloud.google.com/compute/docs/instance-groups/rolling-out-updates-to-managed-instance-groups
    title: "Rolling out updates to MIGs (Google Cloud)"
    checked: 2026-11-23
    expect: ["rolling"]
  - url: https://docs.cloud.google.com/compute/docs/instance-groups/regional-migs
    title: "About regional managed instance groups"
    checked: 2026-12-23
    expect: ["remaining zones"]
  - url: https://docs.cloud.google.com/compute/docs/instance-groups/about-repair
    title: "About repairing Compute Engine VMs"
    checked: 2026-12-23
    expect: ["original zone"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário operacional
As VMs web da loja foram criadas à mão. Durante a última campanha, duas delas ficaram sem CPU enquanto as outras ficavam ociosas, uma travou e ficou fora do ar por uma hora, e uma correção derrubou o site porque todas as VMs reiniciaram juntas. Você as substitui por um grupo de instâncias gerenciado que escala conforme a carga, substitui as VMs não saudáveis e atualiza algumas por vez.
:::

## Templates de instância, MIGs e autoscaling

### Templates de instância

Um **template de instância** é uma definição imutável de uma VM: tipo de máquina, imagem de inicialização, discos, rede, rótulos, conta de serviço, metadados e script de inicialização. Você não edita um template. Para alterar uma frota, cria-se um novo template e aponta-se o grupo para ele. Os templates são recursos globais, a menos que você os restrinja a uma região.

### Grupos de instâncias gerenciados (MIGs)

Um **grupo de instâncias gerenciado** cria e mantém VMs idênticas a partir de um template. Um MIG oferece:

- **Autoscaling**, que altera o número de VMs conforme a carga.
- **Autohealing**, que recria VMs que falham em uma verificação de integridade da aplicação.
- **Distribuição regional (multizona)**, para que a perda de uma zona deixe capacidade nas outras zonas.
- **Atualizações contínuas**, que substituem as VMs gradualmente, com controle de quantas podem ser adicionadas ou ficar indisponíveis ao mesmo tempo.
- **Integração com balanceador de carga** como backend.

Um **grupo de instâncias não gerenciado** é apenas um conjunto de VMs que você adiciona manualmente, sem nenhum desses recursos. Use MIGs para frotas sem estado. Um **MIG com estado** mantém discos, IPs ou metadados escolhidos por VM entre recriações, o que serve para alguns bancos de dados e aplicações legadas.

### Sinais de autoscaling

| Sinal | Uso |
|---|---|
| Alvo de utilização de CPU | Computação geral, o mais simples |
| Capacidade de atendimento do balanceador de carga | Escalar conforme o volume de requisições |
| Métrica do Cloud Monitoring (por instância ou por grupo) | Profundidade de fila, carga personalizada |
| Agendamentos | Picos diários ou semanais conhecidos |

O autoscaler usa um **alvo** (por exemplo, 60 por cento de CPU), um número **mínimo** e **máximo** de instâncias e um **período de resfriamento (cool-down)**, que informa quanto tempo uma nova VM precisa para inicializar antes que as suas métricas contem. A redução de escala pode ser desacelerada com um **controle de redução de escala**, para evitar oscilações. Escolha uma distribuição que espalhe as VMs entre zonas. Defina um número mínimo que permita às zonas restantes atender à carga necessária se uma zona falhar.

### Autohealing

Uma **verificação de integridade do autohealing** é separada da verificação do balanceador de carga, e deve testar a aplicação (por exemplo, `/healthz`), não apenas se a porta abre. Um **atraso inicial** dá às novas VMs tempo para iniciar antes que as verificações contem, e deve ser maior que o tempo real de boot e de inicialização. Se for curto demais, um serviço de inicialização lenta é derrubado em loop.

### Atualizações contínuas

Uma **atualização contínua** move um MIG para um novo template. Você escolhe:

| Configuração | Significado |
|---|---|
| `maxSurge` | VMs extras permitidas acima do alvo durante a atualização |
| `maxUnavailable` | VMs que podem estar fora do ar ao mesmo tempo |
| Tipo de atualização | `proactive` (substitui agora) ou `opportunistic` (aplica conforme as VMs são recriadas) |
| Ação mínima | `replace` ou `restart` |

Uma **atualização canário** usa dois templates, com um tamanho alvo para o novo, de modo que apenas uma parte das VMs receba a nova versão primeiro.

## Escalar e autorreparar frotas de VM

Crie o template, com um script de inicialização que instala a aplicação e sem IP externo:

```bash
gcloud compute instance-templates create web-tpl-v1 \
  --machine-type=e2-standard-2 \
  --image-family=debian-12 --image-project=debian-cloud \
  --subnet=app-eu4 --region=europe-west4 --no-address \
  --service-account=web-sa@ecom-web-prod-4821.iam.gserviceaccount.com --scopes=cloud-platform \
  --tags=web --labels=env=prod,team=ecommerce \
  --metadata-from-file=startup-script=install-web.sh
```

Crie um MIG regional em três zonas com autohealing e depois adicione o autoscaling:

```bash
gcloud compute health-checks create http web-hc --port=8080 --request-path=/healthz \
  --check-interval=10s --unhealthy-threshold=3

gcloud compute instance-groups managed create web-mig --region=europe-west4 \
  --template=web-tpl-v1 --size=3 \
  --health-check=web-hc --initial-delay=180

gcloud compute instance-groups managed set-autoscaling web-mig --region=europe-west4 \
  --min-num-replicas=3 --max-num-replicas=20 \
  --target-cpu-utilization=0.6 --cool-down-period=120
```

Leve um novo template para 25 por cento primeiro (canário), depois para todas as VMs:

```bash
gcloud compute instance-templates create web-tpl-v2 --source-instance-template=web-tpl-v1 \
  --metadata-from-file=startup-script=install-web-v2.sh   # or recreate with new flags

gcloud compute instance-groups managed rolling-action start-update web-mig --region=europe-west4 \
  --version=template=web-tpl-v1 \
  --canary-version=template=web-tpl-v2,target-size=25% \
  --max-surge=3 --max-unavailable=0

# After checking error rates and latency:
gcloud compute instance-groups managed rolling-action start-update web-mig --region=europe-west4 \
  --version=template=web-tpl-v2 --max-surge=3 --max-unavailable=0
```

Para voltar atrás, inicie uma atualização com o template anterior. Acompanhe o progresso:

```bash
gcloud compute instance-groups managed list-instances web-mig --region=europe-west4
gcloud compute instance-groups managed describe web-mig --region=europe-west4 --format="value(status.versionTarget)"
```

No Terraform, use `google_compute_instance_template` com `lifecycle { create_before_destroy = true }` e `google_compute_region_instance_group_manager` com os blocos `version` e `auto_healing_policies`.

### Investigando a falha da campanha

A falha que ficou fora do ar por uma hora seria detectada agora pela verificação de autohealing em poucos ciclos de sondagem, e a VM seria recriada a partir do template. A carga desigual desaparece porque o balanceador de carga distribui as requisições e o autoscaler adiciona VMs a 60 por cento de CPU. A interrupção causada pela correção é evitada com `max-unavailable=0` e `max-surge=3`, que adicionam novas VMs antes de remover as antigas, então a capacidade nunca cai.

### Dimensionando o grupo a partir de um requisito

Tanto as provas quanto os desenhos reais partem de números. Suponha que uma VM atenda 200 requisições por segundo com 60 por cento de CPU, que o pico seja de 3.000 requisições por segundo e que o negócio precise sobreviver à perda de uma zona em três. O pico precisa de 15 VMs. Se uma zona falhar, as outras duas precisam continuar atendendo o pico, então cada zona precisa de 8 VMs, 24 no total, ou você aceita um serviço degradado. É por isso que o máximo do autoscaler deve prever o caso de perda de zona, e por que o mínimo de um grupo regional em três zonas costuma ser três, uma por zona. Uma configuração de **formato de distribuição** controla se o grupo se espalha uniformemente ou mantém as VMs no menor número de zonas que a capacidade permitir.

Também defina a **política de atualização** e o comportamento de **redistribuição de instâncias**. Quando uma zona se recupera, um MIG regional pode redistribuir as VMs para rebalancear, o que exclui e recria algumas brevemente. Para aplicações com estado, desative a redistribuição. Por fim, associe o MIG a uma **porta nomeada**, para que o serviço de backend do balanceador de carga saiba qual porta usar, e marque as VMs para as regras de firewall que permitem os intervalos de verificação de integridade.

## Pontos de atenção operacionais

- **Editar uma VM à mão dentro de um MIG.** As alterações se perdem quando a VM é recriada. Altere o template.
- **Atraso inicial curto no autohealing.** O grupo derruba VMs que ainda estão iniciando.
- **Regra de firewall da verificação de integridade ausente.** As sondagens falham e VMs saudáveis são recriadas para sempre.
- **Autoscaling de um serviço com estado.** A redução de escala exclui as VMs e o estado local delas.
- **Definir max-unavailable alto.** Uma atualização contínua então remove capacidade demais.
- **Um MIG zonal em produção.** Uma falha de zona derruba tudo. Use um MIG regional.

:::warning Templates de instância são imutáveis depois de criados
Para alterar tipo de máquina, imagem, startup script ou conta de serviço de um **Managed Instance Group (MIG)**, crie um **novo template de instância** e faça uma **atualização gradual** do MIG. Não tente editar um template existente no próprio lugar.
:::

:::predict Uma camada web sem estado está em um **MIG regional** que abrange três zonas em `europe-west1`. Uma zona sofre uma interrupção. Como o MIG reage?
As instâncias saudáveis nas outras zonas continuam atendendo. Durante a interrupção, um MIG regional sem autoscaling não adiciona nem redistribui instâncias. Normalmente, o reparo recria uma VM com falha na zona original. Se o reparo em zonas alternativas estiver ativado, verifique a capacidade e a cota nelas. Meça se as zonas sobreviventes conseguem suportar a carga antes de contar com uma substituição.
:::

:::exam-lens O que o exame testa
- Explique templates, MIGs, autoscaling e autohealing e quando usar cada um.
- Escolha um sinal de autoscaling e os valores mínimo e máximo a partir de um requisito.
- Selecione uma estratégia de atualização contínua que mantenha a capacidade ou teste um canário.
- Identifique por que o autohealing recria VMs saudáveis.
- Escolha MIGs regionais para disponibilidade.
:::
