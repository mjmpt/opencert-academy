---
id: oci-l-1.2
exam: oracle-1z0-1072-26
lang: pt-br
title: "Escalando frotas de computação com instance configurations, pools e autoscaling"
summary: "Crie instance configurations imutáveis, gerencie instance pools homogêneos entre fault domains e configure políticas de autoscaling baseadas em métricas ou em agendamento."
---

:::brief Pico de login em dias úteis e janela de processamento em lote
Um portal de seguros atende tráfego constante diurno das 08:00 às 18:00 UTC, cai perto de zero durante a madrugada e recebe picos repentinos de cotações durante alertas regionais de tempestade. Ao mesmo tempo, um gerador interno de relatórios executa todas as manhãs de dias úteis em horários previsíveis. Gerenciar VMs individuais manualmente deixa capacidade ociosa à noite enquanto ainda arrisca respostas lentas durante picos repentinos diurnos.
:::

## Instance configurations e instance pools

O escalonamento horizontal no OCI Compute apoia-se em dois blocos fundamentais: **instance configurations** e **instance pools**.

Uma **instance configuration** é um modelo reutilizável para instâncias de computação. Ela define o shape, a imagem, o compartimento, as configurações de VNIC, os metadados (`ssh_authorized_keys`, `user_data`), os anexos de block volume e a associação opcional a uma capacity reservation. Você pode criar uma instance configuration do zero ou capturá-la diretamente de uma instância modelo existente. Instance configurations são modelos imutáveis: para alterar a imagem ou o shape para futuras instâncias, você cria uma nova instance configuration e atualiza o pool para apontar para ela.

Um **instance pool** usa uma instance configuration para provisionar e gerenciar um grupo de instâncias idênticas como uma única unidade lógica. Ao criar um instance pool, você define:

- **Configurações de posicionamento**: Quais availability domains e fault domains recebem instâncias, junto com a sub-rede de destino e as configurações da VNIC primária para cada posicionamento. A OCI distribui os membros do pool uniformemente entre os availability domains e fault domains selecionados. Abranger vários availability domains em uma região multi-AD (ou vários fault domains em uma região de AD único) protege a frota contra falhas localizadas de hardware ou energia.
- **Tamanho alvo do pool**: O número de instâncias em execução mantido pelo pool. Se um membro falhar ou for encerrado manualmente, o pool provisiona uma instância substituta a partir de sua instance configuration vinculada para restaurar o tamanho alvo.
- **Anexo de load balancer**: Um ou mais backend sets do OCI Load Balancer (ou Network Load Balancer). Conforme o pool adiciona ou remove instâncias, a OCI registra automaticamente instâncias íntegras no backend set e remove instâncias encerradas.
- **Ações de ciclo de vida do pool**: Operações como `Start`, `Stop`, `Softstop`, `Reset` ou `Softreset` aplicadas em conjunto a todas as instâncias do pool, ou desanexar uma instância individual do pool para investigação forense isolada sem encerrá-la.

## Comparando opções de escalonamento e capacidade de instance pools

Questões de arquitetura testam com frequência quando o escalonamento horizontal via instance pools supera alterações verticais de shape, e quando uma capacity reservation ainda é necessária junto com o autoscaling.

O **autoscaling horizontal baseado em métricas** atende camadas web stateless, microsserviços e filas de workers que ficam atrás de um load balancer e executam em vários nós sem tempo de inatividade durante scale-in ou scale-out. O **autoscaling baseado em agendamento** atende cargas com ritmos de calendário conhecidos: escalar um pool para cima 15 minutos antes do início dos logins matinais, ou executar ações de estado de ciclo de vida `Stop` e `Start` para desligar pools de desenvolvimento à noite sem perder os arquivos instalados no disco de boot.

Por outro lado, o **redimensionamento vertical** (alterar OCPUs ou memória em um shape flexível) atende aplicações monolíticas ou bancos de dados de nó único que não podem executar em cluster. O redimensionamento vertical sempre exige parar e reiniciar a instância, causando uma breve indisponibilidade. Por fim, uma **capacity reservation** não escala instâncias por conta própria; em vez disso, você a anexa a uma instance configuration para que, quando um instance pool escalar para fora em um availability domain específico, a OCI aloque instâncias do seu hardware pré-reservado em vez de disputar capacidade regional compartilhada.

:::warning Alterando a instance configuration em um pool ativo
Atualizar um instance pool para referenciar uma nova instance configuration **não** reconstrói nem substitui automaticamente as instâncias já em execução no pool. As novas configurações aplicam-se apenas a instâncias iniciadas posteriormente durante scale-out ou substituição manual. Para distribuir uma nova imagem pelos nós existentes, atualize a instance configuration do pool e substitua as instâncias em lotes controlados (ou implante um novo pool atrás do load balancer).
:::

## Autoscaling baseado em métricas vs baseado em agendamento

Uma **autoscaling configuration** conecta-se a um instance pool e ajusta a capacidade automaticamente usando uma ou mais políticas de escalonamento. A OCI suporta dois tipos distintos de política de autoscaling:

1. **Autoscaling baseado em métricas**: Adiciona ou remove instâncias quando uma métrica monitorada de Compute ultrapassa um limite definido por você. As métricas suportadas são **utilização de CPU** e **utilização de memória**.
   - **Período de cooldown**: O tempo mínimo de espera (em segundos) entre ações consecutivas de escalonamento, dando às instâncias recém-iniciadas tempo para inicializar e começar a atender carga antes de outro scale-out ser disparado. O período mínimo de cooldown na OCI é de **300 segundos**.
   - **Contagens inicial, mínima e máxima de instâncias**: Limites que protegem o serviço contra redução abaixo da disponibilidade básica ou expansão além do orçamento e das cotas.
   - **Regras de scale-out e scale-in**: Condições de limite (como CPU > 75 por cento) pareadas com o número de instâncias a adicionar ou subtrair.
2. **Autoscaling baseado em agendamento**: Executa ações de escalonamento em horários fixos de calendário definidos por **expressões Quartz cron** avaliadas em **UTC**.
   - **Escalonamento do tamanho do pool**: Ajusta o número alvo de instâncias antes de picos conhecidos de tráfego (por exemplo, aumentar 15 minutos antes do horário comercial às 08:00 UTC).
   - **Ações de estado de ciclo de vida**: Altera o estado de ciclo de vida de todas as instâncias no pool conforme o agendamento (`Start`, `Stop`, `Reboot` ou `Force stop`), ideal para parar pools de não produção ou de uso apenas diurno durante a noite sem perder o estado da instância.

| Mecanismo de escalonamento | Origem do gatilho | Carga de trabalho mais adequada | Detalhe principal de configuração |
|---|---|---|---|
| **Autoscaling baseado em métricas** | Utilização de CPU ou memória | Picos imprevisíveis de tráfego | Cooldown mínimo de 300 segundos entre eventos |
| **Autoscaling baseado em agendamento** | Expressão Quartz cron (UTC) | Horário comercial previsível ou janelas de lote | Pode redimensionar o pool ou iniciar/parar todas as instâncias |
| **Redimensionamento vertical (edição de shape)** | Stop/edição/start manual ou via script | Apps monolíticos que não escalam horizontalmente | Exige indisponibilidade de parada e reinício da instância |
| **Capacity reservation** | Capacidade pré-alocada no AD | Failover ou margem garantida para scale-out | Reserva hardware em um AD; não escala automaticamente sozinha |

Observe como **autoscaling** e **capacity reservations** se complementam. O autoscaling dispara quando adicionar instâncias, enquanto uma capacity reservation referenciada na instance configuration garante que exista hardware físico disponível no availability domain quando o evento de scale-out ocorrer.

:::predict Preveja antes de conferir: uma equipe quer que um instance pool com quatro servidores web caia para custo zero de execução durante a noite mantendo seus boot volumes anexados intactos e depois volte a ficar online às 07:45 UTC de segunda a sexta-feira. Qual recurso de autoscaling resolve isso sem encerrar e recriar instâncias?
Use **autoscaling baseado em agendamento** com **ações de estado de ciclo de vida** (`Stop` à noite e `Start` às 07:45 UTC usando expressões Quartz cron). Encerrar e recriar instâncias descarta estado efêmero, enquanto ações agendadas de ciclo de vida param e reiniciam as instâncias existentes do pool.
:::

## Criando pools e políticas de autoscaling via CLI

O fluxo abaixo vincula uma instance configuration a um instance pool e anexa uma configuração de autoscaling baseada em métricas.

```bash
# 1. Criar um instance pool em um availability domain e três fault domains
oci compute-management instance-pool create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --instance-configuration-id ocid1.instanceconfiguration.oc1.phx.exampleconfig \
  --size 2 \
  --placement-configurations '[{"availabilityDomain":"Uocm:PHX-AD-1","primarySubnetId":"ocid1.subnet.oc1.phx.examplesubnet","faultDomains":["FAULT-DOMAIN-1","FAULT-DOMAIN-2","FAULT-DOMAIN-3"]}]'

# 2. Anexar uma configuração de autoscaling baseada em métricas (cooldown mínimo de 300 segundos)
oci autoscaling configuration create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --display-name "portal-cpu-autoscale" \
  --cool-down-in-seconds 300 \
  --is-enabled true \
  --resource '{"id":"ocid1.instancepool.oc1.phx.examplepool","type":"instancePool"}' \
  --policies file://autoscale-policy.json
```

Ao escrever `autoscale-policy.json`, verifique se o limite da métrica para scale-in fica confortavelmente abaixo do limite de scale-out (por exemplo, escalar para fora quando CPU > 75 por cento e escalar para dentro quando CPU < 30 por cento) para evitar oscilações rápidas de scale-out e scale-in assim que o cooldown de 300 segundos expirar.

## Laboratório de decisão: escolhendo a estratégia certa de escalonamento

Percorra o cenário de decisão abaixo para escolher entre autoscaling baseado em métricas, autoscaling baseado em agendamento, redimensionamento vertical e capacity reservations para três restrições operacionais reais.

```oca-lab
{
  "id": "oci-l-1-2-scaling-decision",
  "type": "branch",
  "title": "Selecionar o padrão correto de escalonamento no OCI Compute",
  "prompt": "Avalie a arquitetura da carga de trabalho, a tolerância a indisponibilidade e o risco de capacidade para escolher a melhor abordagem de escalonamento no OCI Compute.",
  "trademark": "Exercício local ilustrativo de OCI baseado na documentação da Oracle Cloud Infrastructure. Oracle e Oracle Cloud Infrastructure são marcas comerciais ou marcas registradas da Oracle e/ou de suas afiliadas. A OpenCert Academy não é afiliada nem endossada pela Oracle.",
  "start": "step1",
  "nodes": {
    "step1": {
      "prompt": "Uma API web stateless executa atrás de um OCI Load Balancer. O tráfego aumenta de forma imprevisível em 3x durante alertas meteorológicos, e a equipe precisa que a capacidade de scale-out tenha sucesso imediato no AD-1.",
      "choices": [
        {
          "label": "Usar um instance pool com autoscaling baseado em métricas (cooldown de 300 segundos) apoiado por uma capacity reservation no AD-1",
          "next": "step2",
          "verdict": "best",
          "outcome": "Escalonamento horizontal elástico com capacidade garantida no AD",
          "explain": "O autoscaling baseado em métricas responde a picos repentinos de CPU ou memória, enquanto referenciar uma capacity reservation na instance configuration garante que o AD-1 tenha hardware disponível durante o scale-out."
        },
        {
          "label": "Usar autoscaling baseado em agendamento apenas com regras cron fixas em UTC",
          "verdict": "avoid",
          "outcome": "Deixa de atender picos não agendados de alerta meteorológico",
          "explain": "O escalonamento baseado em agendamento atende janelas previsíveis de calendário, não picos imprevisíveis orientados a eventos."
        },
        {
          "label": "Redimensionar verticalmente a única instância da API para um shape E5.Flex maior durante cada alerta",
          "verdict": "avoid",
          "outcome": "Causa indisponibilidade em um nó único",
          "explain": "O redimensionamento vertical exige parar e reiniciar a instância, interrompendo requisições ativas."
        }
      ]
    },
    "step2": {
      "prompt": "Em seguida, um servidor legado de licenciamento de nó único não pode executar em cluster ativo-ativo e fica sem RAM durante o fechamento trimestral. Uma janela de manutenção de 10 minutos no domingo foi aprovada.",
      "choices": [
        {
          "label": "Parar a instância durante a janela de manutenção, aumentar a memória em seu shape flexível e iniciá-la",
          "next": "step3",
          "verdict": "best",
          "outcome": "Escalonamento vertical limpo dentro da indisponibilidade aprovada",
          "explain": "Shapes flexíveis permitem alterar memória e OCPUs de forma independente por meio de parada, edição e inicialização sem reconstruir a VM."
        },
        {
          "label": "Colocar o servidor legado de licenciamento em um instance pool com autoscaling baseado em métricas",
          "verdict": "avoid",
          "outcome": "Viola a restrição de licenciamento de nó único",
          "explain": "Instance pools escalam horizontalmente adicionando instâncias duplicadas, o que não atende uma carga que não pode executar em cluster."
        }
      ]
    },
    "step3": {
      "prompt": "Por fim, um pool interno de sandbox para desenvolvedores fica sem uso das 20:00 às 07:00 UTC em dias úteis e durante todo o fim de semana. Os desenvolvedores querem seus pacotes instalados preservados quando o trabalho recomeçar.",
      "choices": [
        {
          "label": "Configurar autoscaling baseado em agendamento com ações de ciclo de vida Stop e Start em UTC",
          "verdict": "best",
          "outcome": "Economia noturna previsível sem reconstruir nós",
          "explain": "Ações de ciclo de vida baseadas em agendamento param as instâncias do pool às 20:00 UTC e as iniciam às 07:00 UTC mantendo os boot volumes intactos."
        },
        {
          "label": "Habilitar autoscaling baseado em métricas com tamanho mínimo definido como 0",
          "verdict": "ok",
          "outcome": "Encerra instâncias em vez de apenas pará-las",
          "explain": "O scale-in baseado em métricas encerra instâncias e remove o estado local, a menos que os pacotes estejam incorporados em uma imagem personalizada ou cloud-init."
        }
      ]
    }
  }
}
```

:::exam-lens Armadilhas de escalonamento para observar na prova
Lembre quatro distinções para `oci-1.2`: **300 segundos** é o cooldown mínimo para autoscaling baseado em métricas, **Quartz cron em UTC** controla o autoscaling baseado em agendamento, **ações de ciclo de vida baseadas em agendamento** param e iniciam pools sem encerrar instâncias, e alterar uma **instance configuration** não modifica membros do pool que já estão em execução.
:::
