---
id: cdl-l-4.2
exam: gcp-cdl
lang: pt-br
title: "Computação no Google Cloud: Compute Engine, GKE, Cloud Run e Cloud Run functions"
summary: "O valor de negócio de rodar máquinas virtuais no Compute Engine, contêineres no GKE e código serverless no Cloud Run e no Cloud Run functions, e como escolher entre eles."
---

## Cenário

Uma empresa de mídia roda um site de notícias, um serviço de transcodificação de vídeo e um conjunto de scripts pequenos que redimensionam imagens quando os editores as enviam. O tráfego aumenta dez vezes quando surge uma grande notícia. A equipe de plataforma gasta metade da semana aplicando patches em servidores e redimensionando clusters à mão. Em uma revisão pós-incidente, depois que o site ficou lento em uma noite de eleição, o chefe de engenharia escreve: "Precisamos da opção de computação certa para cada trabalho, e ela precisa escalar sem nós."

## O que você precisa saber

### Compute Engine: máquinas virtuais na infraestrutura do Google

O **Compute Engine** permite criar e rodar máquinas virtuais na infraestrutura do Google. Você escolhe o tipo de máquina (CPU, memória, GPUs), a imagem do sistema operacional, os discos e a rede.

Valor de negócio:

- **Controle e compatibilidade**: rodar quase qualquer software, inclusive apps comerciais que exigem um sistema operacional específico.
- **Migração rápida**: fazer rehost de servidores existentes com poucas mudanças.
- **Escolha de tipos de máquina**, de VMs pequenas de uso geral a máquinas otimizadas para memória e para aceleradores.
- **Preços flexíveis**: sob demanda, descontos por uso contínuo para cargas estáveis e Spot VMs para trabalhos interrompíveis.
- **Escala e resiliência** com grupos de instâncias gerenciadas, escalonamento automático e balanceamento de carga.

A contrapartida: você gerencia o sistema operacional, os patches e boa parte do desenho de escala.

### GKE: Kubernetes gerenciado para contêineres

O **Google Kubernetes Engine (GKE)** é o serviço de Kubernetes gerenciado do Google. O Kubernetes nasceu no Google, e o GKE opera o plano de controle para você. O GKE oferece dois modos:

- **Autopilot**: o Google gerencia os nós, a escala e boa parte da configuração de segurança. Você implanta cargas e paga pelos recursos que elas solicitam.
- **Standard**: você gerencia os pools de nós e tem mais controle sobre a configuração.

Valor de negócio: os contêineres rodam iguais em qualquer lugar, muitos serviços compartilham infraestrutura com eficiência, implantações e rollbacks são rápidos, e a plataforma escala e se recupera sozinha. O GKE serve a organizações que rodam muitos serviços conteinerizados ou precisam da portabilidade do Kubernetes.

### Cloud Run: contêineres serverless

O **Cloud Run** é uma plataforma serverless totalmente gerenciada para rodar contêineres. Você implanta uma imagem de contêiner ou código-fonte; o Cloud Run dá a ele um endpoint HTTPS, escala conforme as requisições e pode escalar até zero quando não há tráfego.

Valor de negócio: nenhum servidor ou cluster para gerenciar, pagamento pelo uso, implantação rápida e escala automática para tráfego com picos. Serve a apps web, APIs e jobs em segundo plano empacotados como contêineres.

### Cloud Run functions: código orientado a eventos

O **Cloud Run functions** (antes Cloud Functions) roda pequenos trechos de código em resposta a eventos ou requisições HTTP, como um arquivo chegando a um bucket do Cloud Storage ou uma mensagem em um tópico do Pub/Sub. Você escreve uma função; o Google a constrói e a executa no Cloud Run.

Valor de negócio: quase nada para gerenciar, rapidez para construir lógica de integração e automações, e custo ligado aos eventos reais.

### Escolhendo

| Opção | Você gerencia | Escala | Melhor para |
|---|---|---|---|
| Compute Engine | SO, software, desenho de escala | Com grupos de instâncias | Apps legados e comerciais, controle total, hardware especial |
| GKE | Cargas (Autopilot) ou também os nós (Standard) | Pods e nós | Muitos serviços conteinerizados, portabilidade do Kubernetes |
| Cloud Run | Contêiner ou código-fonte | Automaticamente, até zero | Apps web e APIs em contêineres, tráfego com picos |
| Cloud Run functions | Uma função | Por evento | Código de integração e automação orientado a eventos |

Uma regra prática: escolha a opção mais gerenciada que atende à necessidade técnica. Vá em direção às VMs só quando precisar do controle.

### Escala e cobrança em cada opção

Cada opção escala e cobra de forma diferente, e isso muitas vezes decide a escolha. O Compute Engine cobra pelo tempo de VM enquanto a VM roda, ocupada ou não, então VMs ociosas custam dinheiro. Grupos de instâncias gerenciadas podem adicionar e remover VMs, mas sempre há um mínimo. O GKE Autopilot cobra pelos recursos que suas cargas solicitam, e o Standard cobra pelos nós que você roda. O Cloud Run cobra pelos recursos usados enquanto as requisições são atendidas (ou pelo tempo de instância, se você escolher isso) e pode escalar até zero, então um serviço sem tráfego à noite custa pouco. O Cloud Run functions cobra por invocação e tempo de computação. Para cargas com longos períodos tranquilos e picos curtos, as opções serverless costumam ganhar em custo. Para cargas estáveis e pesadas que rodam o dia todo, VMs ou GKE com descontos por uso contínuo podem ser mais baratos. Os líderes devem pedir o padrão de tráfego antes de aprovar uma plataforma.

### Portabilidade

Os contêineres são um fio condutor. Uma imagem de contêiner feita para o Cloud Run também roda no GKE, e vice-versa, porque os dois usam imagens de contêiner padrão. Isso mantém opções abertas: uma equipe pode começar no Cloud Run e ir para o GKE depois, se precisar de mais controle.

## Como funciona na prática

O chefe de engenharia distribui cada carga.

```text
Workload                    Today                Target                Reason
News website (stateless)    6 VMs, manual scale  Cloud Run             10x spikes, scale to zero at night
Video transcoding           4 big VMs            GKE Autopilot         many parallel container jobs
Image resize on upload      cron script on VM    Cloud Run functions   trigger: Cloud Storage object finalized
Licensed ad server          2 VMs (vendor OS)    Compute Engine        vendor certifies only its OS image
```

### Noite de eleição, de novo

No próximo grande evento, o Cloud Run adiciona instâncias em segundos à medida que as requisições sobem, e depois as remove quando o tráfego cai. O serviço de transcodificação enfileira jobs que o GKE roda em contêineres paralelos. Cada envio de imagem dispara uma função que grava miniaturas, sem nenhum servidor esperando ocioso. Só o servidor de anúncios continua em VMs, em um grupo de instâncias gerenciadas com escalonamento automático.

### O que a equipe ganha

Os patches se reduzem às duas VMs do servidor de anúncios. A conta acompanha o tráfego em vez da capacidade de pico. Os lançamentos viram implantações de contêineres que podem ser revertidas em minutos. A equipe agora dedica tempo a recursos do produto.

## Armadilhas comuns

- **Usar VMs para tudo.** Muitas cargas web rodam melhor e mais barato no Cloud Run.
- **Escolher GKE para um app pequeno.** O Kubernetes acrescenta conceitos; o Cloud Run pode bastar.
- **Esquecer que escalar até zero tem um custo.** A primeira requisição após o ócio pode ser mais lenta; defina instâncias mínimas se isso importar.
- **Tratar functions como plataforma completa de aplicações.** Functions servem a tarefas pequenas orientadas a eventos; serviços maiores ficam no Cloud Run ou no GKE.
- **Ignorar licenciamento.** Alguns softwares comerciais têm suporte apenas em VMs específicas.

## Foco do exame

- Explicar o valor de negócio do Compute Engine para rodar VMs.
- Explicar o valor de negócio do GKE para implantar e gerenciar contêineres, incluindo o Autopilot.
- Explicar o valor de negócio do serverless com Cloud Run e Cloud Run functions.
- Escolher a opção de computação que atende às necessidades de controle, ao padrão de tráfego e ao esforço da equipe.

## Resumo

- Compute Engine: VMs com controle total e preços flexíveis.
- GKE: Kubernetes gerenciado; o Autopilot gerencia os nós por você.
- Cloud Run: contêineres serverless que escalam com as requisições, até zero.
- Cloud Run functions: código orientado a eventos com gestão mínima.
- Escolha a opção mais gerenciada que ainda atende ao requisito.
