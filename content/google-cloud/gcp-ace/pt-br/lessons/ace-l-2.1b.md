---
id: ace-l-2.1b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.1]
lang: pt-br
title: "Google Kubernetes Engine: Autopilot, Standard e cargas de trabalho"
summary: "Planeje e crie clusters GKE, escolha entre Autopilot e Standard e implante e exponha uma carga de trabalho com kubectl."
origin: ai-draft
sources:
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/choose-cluster-mode
    title: "Compare GKE Autopilot and Standard (Google Cloud)"
    checked: 2026-11-23
    expect: ["autopilot", "standard"]
  - url: https://cloud.google.com/kubernetes-engine/docs/how-to/creating-an-autopilot-cluster
    title: "Create an Autopilot cluster (Google Cloud)"
    checked: 2026-11-23
    expect: ["gcloud container clusters create-auto"]
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/horizontalpodautoscaler
    title: "Horizontal Pod autoscaling (Google Cloud)"
    checked: 2026-11-23
    expect: ["horizontal pod autoscaler"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário operacional
O serviço de catálogo de um varejista está empacotado como contêiner e precisa rodar várias réplicas, publicar novas versões sem indisponibilidade e escalar durante as promoções. A equipe tem pouca experiência com Kubernetes e não quer gerenciar nós. Você deve escolher um modo do GKE, criar o cluster, implantar o serviço e expô-lo à internet por meio de um balanceador de carga.
:::

## GKE Autopilot, Standard e workloads

### O que o GKE oferece

O **Google Kubernetes Engine (GKE)** executa o Kubernetes para você. O Google opera o **plano de controle** (servidor de API, escalonador, etcd). Os seus contêineres rodam em **Pods**, que ficam em **nós**, que são VMs do Compute Engine. Você descreve o estado desejado em YAML (Deployments, Services, ConfigMaps) e o Kubernetes mantém esse estado: substitui Pods que falharam, faz as atualizações de versão e escala as réplicas.

Um **cluster** pode ser regional ou zonal. Um cluster **regional** roda o plano de controle em várias zonas e distribui os nós entre elas, oferecendo maior disponibilidade. Um cluster **zonal** usa uma única zona e custa menos, mas uma falha dessa zona o derruba.

### Autopilot e Standard

O GKE tem dois modos de operação:

| | Autopilot | Standard |
|---|---|---|
| Quem gerencia os nós | O Google (os nós são gerenciados para você) | Você configura e gerencia os pools de nós |
| Cobrança | Por requisições de recursos dos Pods | Por VM de nó |
| Configurações de nó | Não configuráveis | Tipo de máquina, disco, imagem, taints |
| Padrões de segurança | Reforçados por padrão | Você aplica o reforço |
| Ideal para | A maioria das cargas novas, equipes pequenas | Necessidades especiais de nó, custo ajustado em grande escala |

O Autopilot é o padrão recomendado para a maioria das cargas de trabalho. Escolha o Standard quando precisar controlar a configuração dos nós, por exemplo, hardware específico ou cargas privilegiadas que o Autopilot restringe. Uma consequência importante do Autopilot é que você precisa definir **requisições de recursos** para os Pods, porque a cobrança e o escalonamento as usam.

### Objetos principais do Kubernetes

- **Pod**: um ou mais contêineres que compartilham rede e armazenamento.
- **Deployment**: declara quantas réplicas de um Pod rodar e cuida das atualizações contínuas e dos rollbacks.
- **Service**: um endereço estável na frente dos Pods. `ClusterIP` é interno, `LoadBalancer` provisiona um balanceador de carga do Google Cloud, e o **Ingress** ou o **Gateway** oferecem roteamento HTTP.
- **ConfigMap e Secret**: configuração e valores sensíveis.
- **HorizontalPodAutoscaler (HPA)**: altera o número de réplicas com base em CPU, memória ou métricas personalizadas.

### Escalonamento

Existem três níveis. O HPA escala os Pods. No modo Standard, o **cluster autoscaler** adiciona ou remove nós de um pool quando Pods não podem ser escalonados. No Autopilot, os nós aparecem automaticamente conforme os Pods são escalonados. O **Vertical Pod Autoscaler** ajusta as requisições de recursos de um Pod.

## Implantar e expor um workload no GKE

Crie um cluster Autopilot em uma região:

```bash
gcloud container clusters create-auto retail-apps \
  --region=europe-west4 \
  --project=ecom-web-dev-4822

gcloud container clusters get-credentials retail-apps --region=europe-west4
kubectl get nodes
```

Implante o serviço. O Autopilot exige requisições de recursos, então o manifesto as define:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: catalog
spec:
  replicas: 3
  selector:
    matchLabels: { app: catalog }
  template:
    metadata:
      labels: { app: catalog }
    spec:
      containers:
      - name: catalog
        image: europe-west4-docker.pkg.dev/ecom-web-dev-4822/apps/catalog:1.4.0
        ports:
        - containerPort: 8080
        resources:
          requests: { cpu: "250m", memory: "512Mi" }
---
apiVersion: v1
kind: Service
metadata:
  name: catalog
spec:
  type: LoadBalancer
  selector: { app: catalog }
  ports:
  - port: 80
    targetPort: 8080
```

Aplique o manifesto e adicione o autoscaling:

```bash
kubectl apply -f catalog.yaml
kubectl autoscale deployment catalog --cpu-percent=60 --min=3 --max=15
kubectl get service catalog --watch
```

Quando o Service mostrar um IP externo, o balanceador de carga está pronto. Para publicar uma nova versão sem indisponibilidade, atualize a imagem e acompanhe a implantação:

```bash
kubectl set image deployment/catalog catalog=europe-west4-docker.pkg.dev/ecom-web-dev-4822/apps/catalog:1.5.0
kubectl rollout status deployment/catalog
kubectl rollout undo deployment/catalog     # if the new version misbehaves
```

Para um cluster Standard, o comando de criação define as configurações dos nós, e você pode adicionar pools especializados:

```bash
gcloud container clusters create retail-std --region=europe-west4 \
  --num-nodes=1 --machine-type=e2-standard-4 --enable-autoscaling --min-nodes=1 --max-nodes=5
gcloud container node-pools create gpu-pool --cluster=retail-std --region=europe-west4 \
  --machine-type=g2-standard-8 --accelerator=type=nvidia-l4,count=1 --num-nodes=0 \
  --enable-autoscaling --min-nodes=0 --max-nodes=2
```

Em um cluster regional, `--num-nodes` é por zona, então o total de nós é multiplicado pelo número de zonas. Essa é uma surpresa frequente na fatura.

### Notas sobre acesso e rede

Os Pods acessam as APIs do Google com o **Workload Identity Federation for GKE**, que associa uma conta de serviço do Kubernetes a uma identidade do IAM, de modo que nenhum arquivo de chave fica guardado em um Secret (lição 4.2b). Um **cluster privado** dá aos nós apenas IPs internos, e você pode restringir o endpoint do plano de controle a redes autorizadas.

### Canais de lançamento e atualizações

O GKE atualiza o plano de controle e os nós para você. Um **canal de lançamento** (Rapid, Regular ou Stable) define a rapidez com que novas versões do Kubernetes chegam, e o Regular é o padrão para clusters novos. Você também pode definir **janelas de manutenção** e exclusões para que as atualizações evitem o seu período de pico de vendas. No modo Standard, os pools de nós usam atualizações com surge: alguns nós extras são criados, os Pods são retirados dos nós antigos e os nós antigos são removidos. Como a retirada remove Pods, um **PodDisruptionBudget** que mantém um número mínimo de réplicas disponíveis protege o serviço durante a atualização. Escolha o canal Stable para um cluster de produção que precisa mudar devagar, e o Regular para a maioria dos outros.

### Escolhendo o GKE em vez do Cloud Run

As equipes costumam perguntar por que rodar o GKE quando o Cloud Run é mais simples. A resposta honesta é controle. O GKE serve para cargas que precisam de muitos serviços cooperando com sidecars, política de rede personalizada, StatefulSets com volumes persistentes, GPUs escalonadas entre pools ou uma cadeia de ferramentas Kubernetes existente (charts do Helm, operators). Se o serviço é um contêiner sem estado que responde a requisições HTTP, o Cloud Run geralmente exige menos esforço. No exame, um requisito que cite objetos Kubernetes, pools de nós ou kubectl aponta para o GKE, e um requisito de nenhuma gestão de infraestrutura com escala até zero aponta para o Cloud Run.

```oca-walkthrough
{
  "id": "ace-l-2-1b-gke-deployment",
  "mode": "flow",
  "platform": "Google Kubernetes Engine (GKE)",
  "title": "Fluxo de rollout no GKE: Deployment, ReplicaSet, Pod e Service",
  "caption": "Como um Deployment declarativo gerencia ReplicaSets e Pods atrás de um Service no GKE Autopilot ou Standard.",
  "trademark": "Simulação ilustrativa baseada na documentação do Google Cloud. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage e Cloud IAM são marcas comerciais da Google LLC. A OpenCert Academy não é afiliada nem endossada pelo Google.",
  "nodes": [
    {
      "id": "dep",
      "label": "Deployment",
      "sub": "Réplicas e imagem"
    },
    {
      "id": "rs",
      "label": "ReplicaSet",
      "sub": "Template versionado"
    },
    {
      "id": "pod",
      "label": "Pods",
      "sub": "Agendados em nós GKE"
    },
    {
      "id": "svc",
      "label": "Service / LB",
      "sub": "Roteamento estável"
    }
  ],
  "steps": [
    {
      "label": "1. Aplicar Deployment",
      "note": "Atualizar a imagem do contêiner cria uma nova revisão no Deployment.",
      "activeNodes": [
        "dep"
      ]
    },
    {
      "label": "2. Criar ReplicaSet",
      "note": "O controlador cria um novo ReplicaSet e o escala mantendo os Pods antigos saudáveis.",
      "activeNodes": [
        "rs"
      ]
    },
    {
      "label": "3. Agendar Pods",
      "note": "O GKE agenda os Pods (o Autopilot provisiona compute automaticamente) e aguarda os readiness probes.",
      "activeNodes": [
        "pod"
      ]
    },
    {
      "label": "4. Rotear pelo Service",
      "note": "Apenas Pods Ready entram no EndpointSlice do Service, evitando indisponibilidade.",
      "activeNodes": [
        "svc"
      ]
    }
  ]
}
```

## Pontos de atenção operacionais

- **Omitir requisições de recursos no Autopilot.** O Autopilot define padrões e cobra pelas requisições. Requisições ausentes ou baixas causam limitação e surpresas.
- **Escolher um cluster zonal para produção.** Uma falha de zona para o plano de controle e os nós. Use clusters regionais em produção.
- **Rodar uma única réplica.** Uma atualização contínua então não tem capacidade sobrando. Use pelo menos duas ou três réplicas.
- **Guardar chaves de conta de serviço em um Secret.** Use o Workload Identity Federation for GKE.
- **Esquecer que `--num-nodes` é por zona em clusters regionais.** Custo e cota são multiplicados.
- **Expor serviços diretamente com LoadBalancer quando existem muitos.** Um único Ingress ou Gateway pode atender a muitos hosts.

:::warning O Autopilot aplica automaticamente boas práticas de segurança e recursos
No **GKE Autopilot**, o Google gerencia os worker nodes, o escalonamento, a aplicação de patches e a segurança do sistema operacional dos nós. Você paga pela CPU, memória e armazenamento efêmero solicitados pelos Pods. Contêineres privilegiados e algumas personalizações no nível do host são restritos. Escolha **GKE Standard** somente quando as cargas exigirem explicitamente node pools personalizados, módulos de kernel especializados ou ajustes diretos nos nós.
:::

:::predict Uma carga no GKE em modo **Autopilot** fica em `Pending` após a implantação, embora o YAML tenha passado nas verificações de sintaxe. Qual é a primeira explicação a verificar?
Execute `kubectl describe pod` para examinar os eventos de agendamento. No Autopilot, cargas que solicitam proporções de recursos incompatíveis ou opções de host sem suporte, ou que atingem as cotas de CPU/GPU do projeto, permanecem em `Pending` até que as solicitações sejam ajustadas ou os limites de capacidade sejam resolvidos.
:::

:::exam-lens O que o exame testa
- Escolha Autopilot ou Standard a partir do requisito de controle dos nós, esforço e modelo de custo.
- Crie um cluster, obtenha as credenciais e implante um Deployment e um Service com kubectl.
- Escolha regional em vez de zonal para disponibilidade.
- Distinga o HPA (Pods) do cluster autoscaler (nós).
- Use os comandos de atualização contínua e de rollback para uma versão com problemas.
:::
