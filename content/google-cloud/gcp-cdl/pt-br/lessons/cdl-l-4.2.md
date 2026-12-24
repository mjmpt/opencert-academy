---
id: cdl-l-4.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-4.2]
lang: pt-br
title: "Computação no Google Cloud: Compute Engine, GKE, Cloud Run e Cloud Run functions"
summary: "O valor de negócio de rodar máquinas virtuais no Compute Engine, contêineres no GKE e código serverless no Cloud Run e no Cloud Run functions, e como escolher entre eles."
origin: ai-draft
sources:
  - url: https://cloud.google.com/compute/docs/instances
    title: "Compute Engine instances (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["virtual machine"]
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/kubernetes-engine-overview
    title: "GKE overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Kubernetes", "Autopilot"]
  - url: https://cloud.google.com/run/docs/overview/what-is-cloud-run
    title: "What is Cloud Run (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Run", "scale"]
  - url: https://cloud.google.com/functions/docs/concepts/overview
    title: "Cloud Run functions overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Run functions"]
  - url: https://docs.cloud.google.com/run/docs/configuring/execution-environments
    title: "Cloud Run execution environments"
    checked: 2026-12-23
    expect: ["sandboxed"]
  - url: https://docs.cloud.google.com/run/docs/configuring/billing-settings
    title: "Cloud Run billing settings"
    checked: 2026-12-23
    expect: ["Request-based billing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Pico eleitoral derruba escalonamento manual
Uma empresa de mídia vê o tráfego crescer dez vezes em cinco minutos durante grandes notícias. O time passa metade da semana aplicando patches em VMs manualmente. Você precisa posicionar cada carga no serviço de computação correto do Google Cloud.
:::

## Comparando os quatro serviços de computação do Google Cloud

| Opção | Você gerencia | Escala e cobrança | Melhor uso |
|---|---|---|---|
| **Compute Engine** | SO, patches, apps, escala | Instance groups; paga tempo ligado | Apps legados, controle total de SO ou GPUs |
| **GKE** | Cargas (**Autopilot**) ou nós (**Standard**) | Pods + nós; Autopilot cobra recursos pedidos | Grandes frotas de microsserviços Kubernetes |
| **Cloud Run** | Contêiner ou código | Automático **até zero** | Web apps, APIs e tráfego com picos |
| **Cloud Run functions** | Função leve | Por evento/HTTP | Gatilhos Cloud Storage e Pub/Sub |

```oca-lab
{
  "id": "cdl-4-2-compute-choice-branch",
  "type": "branch",
  "title": "Árvore de decisão: Compute Engine, GKE, Cloud Run ou Cloud Run functions",
  "prompt": "Escolha a opção mais gerenciada do Google Cloud que atenda às restrições técnicas da carga.",
  "trademark": "Exercício ilustrativo de seleção de computação para Google Cloud Digital Leader. Google Cloud, Compute Engine, GKE, Cloud Run e Cloud Run functions são marcas comerciais de Google LLC. OpenCert Academy não é afiliada ao Google.",
  "start": "c1",
  "nodes": {
    "c1": {
      "prompt": "A carga exige controle total de SO, kernels customizados ou imagem VM certificada pelo fabricante?",
      "choices": [
        {
          "label": "Sim, precisa rodar imagem ou kernel específico",
          "outcome": "Compute Engine",
          "verdict": "best",
          "explain": "O Compute Engine permite escolher e gerenciar o sistema operacional convidado. Use um grupo gerenciado para substituir instâncias ou alterar sua quantidade com base no mesmo modelo."
        },
        {
          "label": "Não, podemos implantar código, funções ou contêineres padrão",
          "next": "c2"
        },
        {
          "label": "O aplicativo exige um kernel fornecido pelo fabricante. Implantá-lo como contêiner no Cloud Run",
          "outcome": "O ambiente não carrega o kernel exigido",
          "verdict": "avoid",
          "explain": "O Cloud Run executa contêineres em um ambiente isolado e gerenciado pelo Google. O contêiner não inicializa uma imagem de sistema convidado nem substitui o kernel. Use o Compute Engine quando o aplicativo precisar inicializar uma imagem de VM certificada pelo fabricante."
        }
      ]
    },
    "c2": {
      "prompt": "Qual formato descreve melhor a carga e a equipe?",
      "choices": [
        {
          "label": "Script pequeno disparado por upload ou evento Pub/Sub",
          "outcome": "Cloud Run functions",
          "verdict": "best",
          "explain": "O Cloud Run functions reage a eventos do Cloud Storage ou Pub/Sub em um ambiente gerenciado. Estime os custos da cobrança do Cloud Run e dos serviços que entregam os eventos."
        },
        {
          "label": "Web app stateless, API REST ou microsserviço em contêiner com picos",
          "outcome": "Cloud Run",
          "verdict": "best",
          "explain": "O Cloud Run gerencia as instâncias de contêiner. Um serviço pode reduzir a escala a zero quando seu mínimo de instâncias é zero."
        },
        {
          "label": "Frota complexa exigindo portabilidade Kubernetes",
          "outcome": "GKE (prefira Autopilot primeiro)",
          "verdict": "best",
          "explain": "GKE Autopilot mantém APIs Kubernetes enquanto o Google gerencia os nós."
        }
      ]
    }
  }
}
```

```text
Workload                 Legacy setup          Target Google Cloud    Primary business win
-----------------------  --------------------  ---------------------  -----------------------------------
Breaking-news website    6 manually scaled VMs Cloud Run              10x burst scaling; scale to zero
Video transcoding farm   4 oversized VMs       GKE Autopilot          Parallel batch containers; auto nodes
Upload thumbnail script  Cron job on a VM      Cloud Run functions    Triggered by Cloud Storage finalize
Vendor-certified ad srv  2 legacy VMs          Compute Engine (MIG)   Retains vendor-certified OS build
```


A arquitetura muda junto com o negócio. Uma API sazonal pode começar em Cloud Run e depois justificar outra análise se o uso se tornar constante. Um script em uma VM que passa a maior parte do tempo ociosa pode ser refeito para responder a um evento. Revise relatórios do Cloud Billing, sinais de desempenho e responsabilidades da equipe em intervalos definidos. Mantenha Cloud Logging, Cloud Monitoring e service accounts de privilégio mínimo consistentes para não criar lacunas de visibilidade numa migração.

## Cobrança, inicialização e portabilidade de contêineres

O formato do tráfego influencia o custo e a escolha do serviço. Um serviço com períodos longos sem solicitações pode se beneficiar da escala até zero do Cloud Run, pois deixa de manter instâncias ativas quando não há demanda. Quando uma solicitação chega após um período ocioso, a inicialização pode acrescentar algum atraso. Se o endpoint tiver um requisito rigoroso de latência, a equipe deve avaliar uma quantidade mínima de instâncias e comparar o custo com a experiência esperada.

Uma carga pesada que roda continuamente pode ser mais previsível em Compute Engine ou GKE, especialmente se a organização tiver um compromisso de uso adequado. A escolha não deve partir apenas do preço de uma VM. Inclua tempo de administração do sistema operacional, patching, observabilidade, capacidade ociosa e esforço da equipe no custo total.

Imagens OCI ajudam a manter opções de implantação. Um contêiner compatível com Cloud Run pode ser executado em GKE se a equipe mais tarde precisar de recursos de orquestração do Kubernetes. Isso não significa que uma migração seja sempre sem trabalho. Configuração de rede, armazenamento, identidade e operação pode mudar. A imagem comum reduz a dependência do código em uma infraestrutura específica.

## Reprojetando a plataforma da empresa de mídia

O time pode associar cada workload a um modelo operacional diferente. O site de notícias recebe requisições HTTP imprevisíveis, então Cloud Run oferece implantação de contêiner e escala automática. O processamento de vídeo pode ser dividido em tarefas paralelas e executado em contêineres no GKE. O redimensionamento de miniaturas começa após o upload de um objeto, o que se encaixa em Cloud Run functions. O servidor de anúncios certificado pelo fornecedor ainda depende de uma imagem de sistema operacional específica e pode continuar em Compute Engine.

| Carga | Configuração anterior | Alvo no Google Cloud | Benefício esperado |
|---|---|---|---|
| Site de notícias | Seis VMs escaladas manualmente | Cloud Run | Absorver picos e reduzir capacidade ociosa |
| Transcodificação de vídeo | Quatro VMs superdimensionadas | GKE Autopilot | Executar contêineres paralelos e gerenciar nós |
| Script de miniaturas | Cron em uma VM | Cloud Run functions | Iniciar após evento do Cloud Storage |
| Servidor de anúncios certificado | Duas VMs legadas | Compute Engine com MIG | Preservar a imagem aprovada |

A mudança diminui a quantidade de sistemas operacionais que a equipe precisa corrigir, enquanto a entrada de tráfego é absorvida pelo serviço escolhido para cada perfil. Desenvolvedores também podem reverter uma versão de contêiner com mais rapidez. A equipe ainda precisa observar dependências como banco de dados e fila, pois escalar o frontend não aumenta automaticamente a capacidade delas.

## Controle operacional, segurança e habilidades da equipe

A escolha também depende de quem opera a aplicação. Pergunte se ela precisa de disco local com estado, módulo de kernel específico ou uma imagem de fornecedor certificada. Essas restrições apontam para Compute Engine. Se a carga puder usar um contêiner sem estado e uma equipe pequena cuida de poucas APIs, Cloud Run reduz tarefas de cluster. Uma frota maior de microsserviços com necessidade de APIs Kubernetes, descoberta de serviços e políticas comuns pode justificar GKE. Autopilot reduz tarefas de infraestrutura; Standard oferece mais controle dos node pools.

Tarefas curtas iniciadas por uploads, mensagens de Pub/Sub ou eventos HTTP podem usar Cloud Run functions. Evite manter um servidor que verifica a cada minuto se existe trabalho novo quando um evento pode iniciar a execução. Para cada opção, dê ao workload uma service account própria com apenas as permissões necessárias.

Segurança acompanha todos os modelos. Em VMs, mantenha imagens e sistemas operacionais atualizados e evite portas SSH públicas. Para contêineres, examine imagens na integração contínua, use uma imagem base mantida e execute o processo com privilégios mínimos. Logs e métricas devem continuar disponíveis ao mover uma carga de uma plataforma para outra.

## Evitando gargalos escondidos no pico

Autoscaling não elimina limites em dependências. Se o Cloud Run passar de duas instâncias para duzentas durante uma notícia, cada instância pode tentar abrir conexões com o banco. Um pool dimensionado apenas para o tráfego habitual pode esgotar as conexões disponíveis. A equipe deve definir limites de concorrência, usar connection pooling quando apropriado, armazenar páginas de leitura frequente em Cloud CDN e encaminhar trabalho assíncrono para Pub/Sub.

Teste a carga antes de eventos previsíveis, como eleições, lançamentos e vendas sazonais. O teste precisa observar tanto o serviço de computação quanto os componentes que recebem o trabalho. A equipe deve saber qual dependência vira o primeiro gargalo e qual ação segura reduz a pressão. Não assuma que um teste de pico autoriza tráfego ilimitado em produção.

## Resiliência e velocidade de entrega

## Revisando continuamente a arquitetura depois do lançamento

Cloud Run permite dividir tráfego entre revisões e retornar a uma versão anterior. Uma equipe pode enviar uma parcela pequena de requisições para uma nova revisão e comparar latência e erros antes de ampliar o rollout. Em GKE, estratégias de atualização gradual e manifests declarativos podem ser gerenciados por pipelines GitOps. Managed instance groups usam templates para substituir VMs de maneira consistente, reduzindo dependência de sessões SSH manuais.

Uma matriz de decisão documentada evita rediscutir os mesmos critérios em cada projeto. Registre as restrições de sistema operacional, padrão do tráfego, dependências, requisitos de disponibilidade e quem será responsável pela operação. Depois do lançamento, compare a previsão com logs, métricas e faturas. Uma API sazonal pode começar em Cloud Run e mudar de perfil quando o uso se tornar constante. Um script que ocupa uma VM ociosa pode passar a ser disparado por eventos.

:::predict Uma startup com duas pessoas cria uma API JSON sem estado, usada esporadicamente durante o dia e sem tráfego à noite. Ela precisa provisionar um cluster GKE Standard com vários nós?
**Não.** Para uma única API, a administração de nós acrescentaria trabalho sem atender a uma restrição descrita. Cloud Run executa o contêiner e escala conforme as solicitações, inclusive até zero. A equipe deve confirmar a latência de inicialização e a capacidade do banco antes da entrada em produção.
:::

:::warning Regra prática: escolha o serviço mais gerenciado possível
Use **Compute Engine** apenas quando licenças ou kernels exigirem controle total de SO.
:::

:::exam-lens O que o Cloud Digital Leader avalia em cdl-4.2
Compare **Compute Engine**, **GKE (Autopilot vs. Standard)**, **Cloud Run** e **Cloud Run functions**.
:::
