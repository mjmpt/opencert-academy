---
id: ace-l-3.1c
exam: gcp-ace
lang: pt-br
title: "Operando GKE e Cloud Run em produção"
summary: "Atualize clusters, escale e diagnostique cargas de trabalho e gerencie revisões, tráfego e configuração do Cloud Run."
---

## Cenário

Um Pod do GKE fica reiniciando depois de uma versão, um pool de nós precisa de máquinas maiores antes de uma promoção, e a API de formulários no Cloud Run retorna erros para 5 por cento das requisições depois de uma implantação. Você precisa de um método para encontrar a causa rapidamente, de uma forma segura de alterar a capacidade e de uma maneira de voltar para a última versão boa.

## O que você precisa saber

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

## Como funciona na prática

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

## Armadilhas comuns

- **Depurar antes de reverter.** Em produção, restaure o serviço primeiro e investigue depois.
- **Não ter uma sondagem de prontidão.** O tráfego chega a Pods que não estão prontos, e as primeiras requisições falham.
- **Deixar as requisições sem valor.** O escalonador não consegue posicionar bem os Pods, e o Autopilot cobra os padrões.
- **Esvaziar o último nó de um pool sem substituto.** Os Pods permanecem em Pending.
- **Presumir que uma mudança de variável de ambiente no Cloud Run não é uma implantação.** Ela cria uma revisão e pode alterar o comportamento.
- **Ignorar os PodDisruptionBudgets durante as atualizações.** Todas as réplicas podem ser removidas juntas.

## Foco do exame

- Diagnostique estados de Pods e escolha a ação corretiva.
- Redimensione ou substitua pools de nós sem perder disponibilidade.
- Reverta uma implantação ou direcione o tráfego do Cloud Run para uma revisão anterior.
- Saiba o que as sondagens fazem e por que a prontidão importa.
- Use logs e métricas por revisão para comparar versões.

## Resumo

- Use get, describe e logs para descobrir por que um Pod se comporta mal.
- As sondagens decidem prontidão e reinicializações; os PodDisruptionBudgets protegem a capacidade durante as atualizações.
- Os tipos de máquina de um pool de nós são trocados criando um novo pool e esvaziando o antigo.
- Os canais de lançamento e as janelas de manutenção definem o momento das atualizações.
- As revisões do Cloud Run tornam o rollback uma mudança de tráfego.
- Reverta primeiro e depois investigue com logs e métricas.
