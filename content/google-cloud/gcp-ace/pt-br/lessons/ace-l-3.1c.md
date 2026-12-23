---
id: ace-l-3.1c
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.1]
lang: pt-br
title: "Operando GKE e Cloud Run em produção"
summary: "Atualize clusters, escale e diagnostique cargas de trabalho e gerencie revisões, tráfego e configuração do Cloud Run."
origin: ai-draft
sources:
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/horizontalpodautoscaler
    title: "Horizontal Pod autoscaling (Google Cloud)"
    checked: 2026-11-23
    expect: ["horizontal pod autoscaler"]
  - url: https://cloud.google.com/run/docs/managing/revisions
    title: "Managing revisions (Google Cloud)"
    checked: 2026-11-23
    expect: ["revision"]
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/choose-cluster-mode
    title: "Compare GKE Autopilot and Standard (Google Cloud)"
    checked: 2026-11-23
    expect: ["autopilot", "standard"]
  - url: https://docs.cloud.google.com/artifact-registry/docs/analysis
    title: "Artifact Analysis for container images"
    checked: 2026-12-23
    expect: ["vulnerability scanning"]
  - url: https://docs.cloud.google.com/kubernetes-engine/docs/concepts/cluster-autoscaler
    title: "About GKE cluster autoscaling"
    checked: 2026-12-23
    expect: ["node pools"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário operacional
Um Pod do GKE fica reiniciando depois de uma versão, um pool de nós precisa de máquinas maiores antes de uma promoção, e a API de formulários no Cloud Run retorna erros para 5 por cento das requisições depois de uma implantação. Você precisa de um método para encontrar a causa rapidamente, de uma forma segura de alterar a capacidade e de uma maneira de voltar para a última versão boa.
:::

## Operação diária de GKE e Cloud Run

### Lendo o estado de uma carga de trabalho Kubernetes

Comece de fora para dentro. `kubectl get pods` mostra o status, as reinicializações e a idade. `kubectl describe pod` mostra eventos como falhas de escalonamento, de download de imagem e de sondagens. `kubectl logs` mostra a saída da aplicação, e `--previous` mostra os logs do último contêiner que travou. Estados comuns de Pods e o que normalmente significam:

| Estado | Causa provável |
|---|---|
| `Pending` | Nenhum nó tem espaço (CPU, memória), volume não vinculado, incompatibilidade de seletor de nó |
| `ImagePullBackOff` | Nome ou tag de imagem errados, ou sem permissão no Artifact Registry |
| `CrashLoopBackOff` | A aplicação encerra, configuração ruim, inicialização falhando |
| `OOMKilled` | Limite de memória baixo demais |
| `Running` mas não pronto | A sondagem de prontidão falha, então o Service não envia tráfego |

As **sondagens** são importantes: uma **sondagem de prontidão** controla se um Pod recebe tráfego, uma **sondagem de vivacidade** reinicia um contêiner travado, e uma **sondagem de inicialização** dá tempo aos serviços de inicialização lenta antes que as outras sondagens passem a valer.

### Alterando a capacidade

Nos clusters Standard, você redimensiona os pools de nós (`gcloud container clusters resize`), altera os limites de autoscaling ou adiciona um pool com um tipo de máquina diferente. Pools existentes não podem trocar o tipo de máquina no lugar, então você cria um novo pool, isola (cordon) e esvazia (drain) os nós antigos e depois o exclui. No Autopilot, você altera as requisições dos Pods, e o Google fornece os nós. Os HPAs ajustam as réplicas, e um **PodDisruptionBudget** mantém um número mínimo de Pods disponível durante interrupções voluntárias, como atualizações.

### Atualizações

O GKE atualiza primeiro o plano de controle e depois os nós. Os **canais de lançamento** (Rapid, Regular, Stable) e as **janelas de manutenção** controlam o momento. Para os pools de nós Standard, as **atualizações com surge** adicionam nós temporários (surge) e limitam quantos nós podem ficar indisponíveis. O Autopilot cuida das atualizações dos nós para você.

### Operações do Cloud Run

Toda implantação cria uma **revisão**. O serviço envia tráfego para a **revisão mais recente** ou para uma porcentagem fixa entre várias. Você pode marcar uma revisão para dar a ela uma URL privada para testes antes que ela receba tráfego. Alterar uma variável de ambiente ou um limite de memória também cria uma nova revisão. Os logs e as métricas são por revisão, e é assim que você compara um canário com a versão estável. As principais métricas incluem contagem de requisições, latência de requisições, número de instâncias de contêiner e utilização de CPU e memória.

## Implantar, inspecionar e recuperar workloads

Diagnostique o Pod que está travando:

```bash
kubectl get pods -l app=catalog
kubectl describe pod catalog-6d9c7b8f5-abcde | tail -20
kubectl logs catalog-6d9c7b8f5-abcde --previous
kubectl rollout history deployment/catalog
kubectl rollout undo deployment/catalog --to-revision=3
```

Se a saída do `describe` mostrar `OOMKilled` e um limite de 256Mi, aumente a requisição e o limite de memória no manifesto e aplique-o. Se mostrar `FailedScheduling: Insufficient cpu`, um cluster Standard precisa de mais nós ou de um pool maior:

```bash
gcloud container clusters resize retail-std --node-pool=default-pool --num-nodes=3 --region=europe-west4
gcloud container node-pools create big-pool --cluster=retail-std --region=europe-west4 \
  --machine-type=e2-standard-8 --num-nodes=1 --enable-autoscaling --min-nodes=1 --max-nodes=6
kubectl cordon -l cloud.google.com/gke-nodepool=default-pool
kubectl drain -l cloud.google.com/gke-nodepool=default-pool --ignore-daemonsets --delete-emptydir-data
gcloud container node-pools delete default-pool --cluster=retail-std --region=europe-west4
```

Mantenha um mínimo de dois Pods durante o esvaziamento:

```yaml
apiVersion: policy/v1
kind: PodDisruptionBudget
metadata:
  name: catalog-pdb
spec:
  minAvailable: 2
  selector:
    matchLabels: { app: catalog }
```

Trate o pico de erros do Cloud Run. Compare as revisões e depois devolva o tráfego enquanto investiga:

```bash
gcloud run revisions list --service=form-api --region=europe-west4
gcloud run services update-traffic form-api --region=europe-west4 --to-revisions=form-api-00041-xyz=100
gcloud run services describe form-api --region=europe-west4 --format="value(status.traffic)"
gcloud logging read 'resource.type="cloud_run_revision" AND resource.labels.service_name="form-api" AND severity>=ERROR' --limit=20 --freshness=1h
```

Ajuste o escalonamento e a concorrência quando a causa for saturação, e não código:

```bash
gcloud run services update form-api --region=europe-west4 --max-instances=40 --concurrency=40 --memory=1Gi
```

Reduzir a concorrência dá a cada requisição uma fatia maior de CPU, e aumentar a memória evita reinicializações por falta de memória. Verifique os gráficos de **Contagem de instâncias de contêiner** e **Utilização de CPU** no Cloud Monitoring depois da mudança.

### Escolhendo a resposta

| Sintoma | Primeira ação |
|---|---|
| Nova versão quebra o serviço | Reverta (kubectl undo, ou direcione o tráfego para a revisão antiga) |
| Pods em Pending, sem capacidade | Adicione nós ou um pool maior, ou reduza as requisições |
| Falhas por memória | Aumente o limite e procure vazamentos |
| Latência durante um pico | Aumente as instâncias mínimas ou os limites do HPA |
| Impacto de atualização de nó | Adicione PodDisruptionBudgets e janelas de manutenção |

### Observabilidade durante a operação

Use o Google Cloud Observability para as duas plataformas. Por padrão, o GKE envia os logs do sistema e da aplicação ao Cloud Logging e as métricas ao Cloud Monitoring, e você pode adicionar o **Google Cloud Managed Service for Prometheus** para coletar métricas do Prometheus sem executar o servidor. Filtre os logs por `resource.type="k8s_container"` com o cluster, o namespace e o nome do Pod. No Cloud Run, os logs são gravados na saída padrão e aparecem em `cloud_run_revision`, e o painel integrado mostra a contagem de requisições, os percentis de latência e a contagem de instâncias por revisão.

Os alertas devem refletir a experiência do usuário: uma taxa de erro acima de um limite, uma latência no percentil 95 acima de um valor, ou um aumento no número de reinicializações dos Pods. Associe uma política de alerta a um canal de notificação para a equipe de plantão. Durante uma versão, observe a nova revisão ou o ReplicaSet por dez minutos antes de mover todo o tráfego, porque muitas falhas só aparecem sob carga real. Documente o comando de rollback ao lado do comando de implantação no runbook, para que a pessoa de plantão não precise procurá-lo sob pressão.

```oca-lab
{
  "id": "ace-l-3-1c-gke-kubectl",
  "type": "terminal",
  "title": "Diagnosticar um rollout travado no GKE",
  "prompt": "Verifique o status do rollout, liste Pods em checkout, leia os logs anteriores e reverta a revisão.",
  "trademark": "Simulação ilustrativa baseada na documentação do Google Cloud. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage e Cloud IAM são marcas comerciais da Google LLC. A OpenCert Academy não é afiliada nem endossada pelo Google.",
  "promptText": "gke-admin$",
  "hostTitle": "Laboratório kubectl no GKE",
  "envBadge": "Simulação kubectl / GKE",
  "welcome": "Um rollout travou no namespace checkout. Inspecione as evidências antes de reverter.",
  "helpText": "Use Hint para os comandos exatos suportados neste console.",
  "commands": {
    "kubectl -n checkout rollout status deployment/cart": "Waiting for deployment \"cart\" rollout to finish: 1 old replicas are pending termination...",
    "kubectl -n checkout get pods -l app=cart": "NAME                    READY   STATUS             RESTARTS   AGE\ncart-6c9d8f4b2-k8x2p    1/1     Running            0          3d\ncart-7b4f9c1d5-m9p4q    0/1     CrashLoopBackOff   4          3m",
    "kubectl -n checkout logs cart-7b4f9c1d5-m9p4q --previous": "Error: missing required env var PAYMENT_API_URL",
    "kubectl -n checkout rollout undo deployment/cart": "deployment.apps/cart rolled back"
  },
  "tasks": [
    {
      "id": "status",
      "prompt": "Verifique o status do rollout de deployment/cart em checkout.",
      "hint": "kubectl -n checkout rollout status deployment/cart",
      "accept": [
        "^kubectl -n checkout rollout status deployment/cart$"
      ],
      "success": "O rollout aguarda porque a nova réplica não está pronta."
    },
    {
      "id": "pods",
      "prompt": "Liste Pods com label app=cart em checkout.",
      "hint": "kubectl -n checkout get pods -l app=cart",
      "accept": [
        "^kubectl -n checkout get pods -l app=cart$"
      ],
      "success": "O novo Pod está em CrashLoopBackOff enquanto o antigo segue Running."
    },
    {
      "id": "logs",
      "prompt": "Leia os logs anteriores do Pod cart-7b4f9c1d5-m9p4q.",
      "hint": "kubectl -n checkout logs cart-7b4f9c1d5-m9p4q --previous",
      "accept": [
        "^kubectl -n checkout logs cart-7b4f9c1d5-m9p4q --previous$"
      ],
      "success": "Variável de ambiente ausente PAYMENT_API_URL identificada."
    },
    {
      "id": "undo",
      "prompt": "Reverta deployment/cart no namespace checkout.",
      "hint": "kubectl -n checkout rollout undo deployment/cart",
      "accept": [
        "^kubectl -n checkout rollout undo deployment/cart$"
      ],
      "success": "Deployment revertido enquanto o ConfigMap é corrigido."
    }
  ]
}
```

## Pontos de atenção operacionais

- **Depurar antes de reverter.** Em produção, restaure o serviço primeiro e investigue depois.
- **Não ter uma sondagem de prontidão.** O tráfego chega a Pods que não estão prontos, e as primeiras requisições falham.
- **Deixar as requisições sem valor.** O escalonador não consegue posicionar bem os Pods, e o Autopilot cobra os padrões.
- **Esvaziar o último nó de um pool sem substituto.** Os Pods permanecem em Pending.
- **Presumir que uma mudança de variável de ambiente no Cloud Run não é uma implantação.** Ela cria uma revisão e pode alterar o comportamento.
- **Ignorar os PodDisruptionBudgets durante as atualizações.** Todas as réplicas podem ser removidas juntas.

:::warning Verifique a revisão do Cloud Run antes de transferir todo o tráfego
Uma implantação no Cloud Run cria uma revisão imutável. Envie uma pequena parte do tráfego, por exemplo 10%, para a revisão nova. Verifique a taxa de erros e a latência p95 por revisão antes da promoção. Mantenha a revisão anterior disponível para reversão.
:::

:::predict Um Deployment no GKE com maxUnavailable em zero recebe uma imagem que falha na inicialização. Por que as réplicas anteriores ainda atendem requisições?
A verificação de prontidão mantém os Pods com falha fora do tráfego do Service. A atualização gradual preserva as réplicas disponíveis enquanto as novas não atingem o estado Ready. Use `kubectl` para examinar eventos e logs anteriores. Depois de confirmar que a atualização causou a falha, use `kubectl rollout undo` para voltar à última versão funcional.
:::

Ajuste as solicitações de CPU e memória às necessidades dos Pods. Horizontal Pod Autoscaling ajusta a quantidade de réplicas. No GKE Standard, o escalonamento automático do cluster pode redimensionar os pools de nós de acordo com as solicitações dos Pods. No Autopilot, o GKE gerencia o provisionamento e a capacidade dos nós. Verifique se o Cloud Logging recebe stdout e stderr. Registre o Deployment ou a revisão afetada.

Use tempos medidos de inicialização para configurar as sondas e compare os limites de instâncias do Cloud Run com a capacidade de conexão do banco. Durante a implantação, registre a taxa de erros e a latência p95. Inclua no runbook os comandos de reversão, os painéis e os contatos de plantão. Armazene as imagens no Artifact Registry, habilite a verificação de vulnerabilidades pelo Artifact Analysis e analise os resultados antes da implantação.

:::exam-lens O que o exame testa
- Diagnostique estados de Pods e escolha a ação corretiva.
- Redimensione ou substitua pools de nós sem perder disponibilidade.
- Reverta uma implantação ou direcione o tráfego do Cloud Run para uma revisão anterior.
- Saiba o que as sondagens fazem e por que a prontidão importa.
- Use logs e métricas por revisão para comparar versões.
:::
