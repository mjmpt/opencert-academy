---
id: cdl-l-4.1
exam: gcp-cdl
lang: pt-br
title: "Indo para a nuvem: termos de migração e fundamentos de computação"
summary: "Cargas de trabalho, descoberta e avaliação, as abordagens de migração de retire a reimagine, e os termos de computação (VMs, contêineres, microsserviços, serverless, Spot VMs, Kubernetes, escalonamento automático, balanceamento de carga, serviços gerenciados)."
---

## Cenário

Uma indústria tem 220 servidores em duas salas de servidores antigas. Alguns rodam o ERP, alguns rodam uma ferramenta de relatórios do chão de fábrica que ninguém abre há um ano e alguns rodam um portal de pedidos personalizado escrito há dez anos. O CIO assinou um plano para deixar as salas de servidores em dois anos. O primeiro chamado do líder de migração diz: "Inventariar todas as cargas de trabalho e decidir o que acontece com cada uma. Usar as mesmas palavras que o provedor de nuvem, para que finanças e o parceiro nos entendam."

## O que você precisa saber

### Cargas de trabalho e descoberta

Uma **carga de trabalho (workload)** é uma aplicação ou serviço junto com os recursos de que precisa, como seus servidores, bancos de dados e armazenamento. Planos de migração são feitos por carga de trabalho, não por servidor.

**Descoberta e avaliação** é a primeira fase. Você encontra todas as cargas, mede como são usadas, mapeia suas dependências (quais apps conversam com quais bancos de dados) e estima custo e esforço na nuvem. No Google Cloud, o **Migration Center** ajuda a coletar dados de inventário, analisá-los e estimar o custo de rodar tudo no Google Cloud. Pular esta etapa causa surpresas depois, como um app esquecido que depende de um servidor que você acabou de desligar.

### As abordagens de migração

O guia do exame lista os termos abaixo. Aprenda o que cada um significa e quando serve.

- **Retire (desativar)**: desligar a carga porque ninguém precisa dela. A ferramenta de relatórios sem uso é candidata. Economiza dinheiro na hora.
- **Retain (manter)**: deixar a carga onde está por enquanto, porque não pode ou não deve sair ainda (uma regra do regulador, um contrato, um mainframe).
- **Rehost (lift and shift)**: mover a carga para VMs na nuvem com mudanças mínimas ou nenhuma. A forma mais rápida de sair de um datacenter. Você ganha infraestrutura de nuvem, mas poucos benefícios novos.
- **Replatform (move and improve)**: mover com alguma otimização para usar serviços de nuvem, como passar o banco de dados para um serviço gerenciado, sem reescrever o app.
- **Refactor**: alterar o código e a arquitetura da aplicação para usar recursos nativos da nuvem, como dividi-la em serviços ou contêineres.
- **Reimagine**: repensar o processo de negócio e reconstruí-lo com serviços modernos de nuvem, dados e IA, às vezes substituindo o app por completo.

Observe uma diferença de nomes: o Cloud Architecture Center do Google descreve replatform como "lift and optimize" e usa "move and improve" para refactor. O guia do exame associa "move and improve" a replatform. No exame, siga a redação do guia; em projetos reais, combine as definições com o parceiro desde o início.

| Abordagem | Mudança no app | Velocidade | Benefício da nuvem |
|---|---|---|---|
| Retire | Desligado | Imediata | Custo economizado |
| Retain | Nenhuma, fica onde está | n/a | Nenhum por enquanto |
| Rehost | Pouca ou nenhuma | Rápida | Baixo a médio |
| Replatform | Alguns componentes trocados por serviços gerenciados | Média | Médio |
| Refactor | Código e arquitetura mudam | Mais lenta | Alto |
| Reimagine | Processo e app redesenhados | A mais lenta | O mais alto |

### Termos de computação

- **Máquina virtual (VM)**: um computador em software, com seu próprio sistema operacional, rodando em um host físico. O Compute Engine fornece VMs.
- **Contêineres e conteinerização**: empacotar uma aplicação com suas dependências em uma unidade leve e portável que compartilha o kernel do sistema operacional do host. Contêineres iniciam rápido e rodam igual em um notebook, no local ou na nuvem.
- **Aplicações e microsserviços**: uma aplicação monolítica é uma unidade grande. Uma arquitetura de microsserviços a divide em serviços pequenos e independentes que se comunicam por APIs e podem ser implantados e escalados separadamente.
- **Computação serverless**: você roda código ou contêineres sem gerenciar servidores. O provedor cuida do provisionamento e da escala, muitas vezes até zero, e você paga pelo que usa. O Cloud Run é um exemplo.
- **Spot VMs**: VMs oferecidas com descontos significativos a partir de capacidade ociosa. O Compute Engine pode preemptá-las (parar ou excluir) a qualquer momento para recuperar capacidade, então servem a trabalhos tolerantes a falhas, como jobs em lote e renderização, não a um banco de dados que precisa estar sempre no ar.
- **Kubernetes**: um sistema de código aberto para implantar, escalar e gerenciar contêineres. O Google Kubernetes Engine (GKE) é o serviço gerenciado de Kubernetes do Google.
- **Escalonamento automático (autoscaling)**: adicionar ou remover recursos automaticamente conforme a carga. Grupos de instâncias gerenciadas podem adicionar VMs quando o uso de CPU sobe e removê-las quando cai.
- **Balanceamento de carga**: distribuir o tráfego recebido entre muitos backends e enviar tráfego apenas aos saudáveis. O Cloud Load Balancing faz isso.
- **Serviços gerenciados**: serviços em que o provedor opera a infraestrutura, os patches, os backups e a escala, como o Cloud SQL ou o BigQuery. Sua equipe foca em usá-los.

## Como funciona na prática

Depois de quatro semanas de descoberta com o Migration Center, o líder de migração apresenta o plano.

```text
Workload                  Users  Decision     Target
Shop-floor reports (old)  0      Retire       none, archive data to Cloud Storage
Mainframe payroll         HR     Retain       review in year 2
ERP (vendor certified)    600    Rehost       Compute Engine VMs
ERP database              ERP    Replatform   Cloud SQL (managed)
Order portal (monolith)   2,000  Refactor     containers on GKE, split into services
Quote process (email+xls) sales  Reimagine    new app on Cloud Run + Gemini drafting
Nightly batch renders     eng    Rehost       Spot VMs in a managed instance group
```

### Por que essas decisões

O fornecedor do ERP suporta apenas sistemas operacionais específicos, então o rehost é o mais seguro. Passar seu banco de dados para o Cloud SQL elimina o trabalho de patches e backup sem mudar código: essa é a parte de "melhorar". O portal de pedidos tem temporadas de pico e lançamentos frequentes, então dividi-lo em serviços conteinerizados no GKE permite que cada parte escale e seja lançada sozinha. O processo de cotação é lento e manual, então a equipe o redesenha em vez de copiá-lo. As renderizações em lote podem recomeçar se interrompidas, então as Spot VMs reduzem seu custo.

### Ondas

O líder agrupa as cargas em ondas: primeiro os rehosts fáceis, para ganhar habilidade e confiança, depois os replatforms, depois os projetos de refactor e reimagine. Cada onda tem um plano de rollback e uma janela de corte combinada com o negócio.

## Armadilhas comuns

- **Pular a descoberta.** Dependências desconhecidas quebram apps após o corte. Inventarie primeiro.
- **Migrar tudo como está.** Algumas cargas devem ser desativadas; algumas merecem um redesenho.
- **Usar Spot VMs para sistemas críticos sempre ligados.** Elas podem ser preemptadas a qualquer momento.
- **Achar que contêineres e VMs são a mesma coisa.** Contêineres compartilham o kernel do host e são mais leves; cada VM tem um sistema operacional completo.
- **Esperar grandes benefícios de um rehost puro.** É rápido, mas muda pouco; planeje otimização depois.

## Foco do exame

- Definir carga de trabalho e explicar descoberta e avaliação.
- Escolher retire, retain, rehost, replatform, refactor ou reimagine para uma carga descrita.
- Definir VMs, contêineres, microsserviços, serverless, Spot VMs, Kubernetes, escalonamento automático, balanceamento de carga e serviços gerenciados.
- Explicar a troca entre velocidade da migração e benefício da nuvem.

## Resumo

- Planeje migrações por carga de trabalho, começando por descoberta e avaliação.
- Retire e retain decidem o que não mover; rehost, replatform, refactor e reimagine decidem como mover.
- Mais mudança leva mais tempo, mas dá mais benefício da nuvem.
- Contêineres são leves e portáveis; Kubernetes e GKE os rodam em escala.
- Spot VMs são baratas, mas podem ser preemptadas; use-as em trabalhos tolerantes a falhas.
- Escalonamento automático e balanceamento de carga mantêm os apps responsivos e resilientes.
