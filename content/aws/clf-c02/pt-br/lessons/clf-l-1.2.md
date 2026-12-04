---
id: clf-l-1.2
exam: clf-c02
lang: pt-br
title: "Projetar bem na AWS: os seis pilares do Well-Architected Framework"
summary: "Excelência operacional, segurança, confiabilidade, eficiência de desempenho, otimização de custos e sustentabilidade, os princípios de projeto por trás deles e como uma revisão Well-Architected transforma achados em correções."
---

## Cenário

Uma empresa de software vende um aplicativo de agendamento para clínicas odontológicas. No último trimestre ela teve duas quedas. A primeira veio de uma alteração manual em um balanceador de carga, feita às 2 da manhã por um engenheiro cansado. A segunda veio do único servidor de banco de dados, que falhou sem standby, e a restauração do backup levou cinco horas. No mesmo trimestre, a conta mensal da AWS subiu 40 por cento enquanto o tráfego ficou estável. O CTO abre um chamado: "Revise a carga de trabalho de agendamento com o AWS Well-Architected Framework, liste os achados por pilar e proponha as três correções de maior valor."

## O que você precisa saber

### O que é o framework

O **AWS Well-Architected Framework** é um conjunto de princípios de projeto, perguntas e boas práticas para construir e operar cargas de trabalho na nuvem. A AWS descreve seu objetivo como ajudar você a construir sistemas seguros, confiáveis, eficientes, econômicos e sustentáveis. O framework está organizado em **seis pilares**. Uma revisão é uma conversa sobre trade-offs entre os pilares, não uma auditoria de aprovação ou reprovação. Por exemplo, uma segunda Zona de Disponibilidade aumenta a confiabilidade e também aumenta o custo, e a equipe decide se esse trade-off vale a pena.

### Os seis pilares

| Pilar | Foco | Práticas típicas |
|---|---|---|
| **Excelência operacional** | Operar e monitorar sistemas, e melhorar processos | Fazer mudanças pequenas, frequentes e reversíveis. Automatizar implantações. Conduzir revisões pós-incidente |
| **Segurança** | Proteger dados, sistemas e ativos | Privilégio mínimo, rastreabilidade com logs, criptografia, segurança em todas as camadas |
| **Confiabilidade** | Recuperar-se de falhas e atender à demanda | Recuperação automática, escalabilidade horizontal, backups e failover testados |
| **Eficiência de desempenho** | Usar recursos com eficiência conforme a demanda muda | Escolher o tipo de recurso certo, usar serviços gerenciados e sem servidor, testar opções novas |
| **Otimização de custos** | Evitar custos desnecessários | Pagar só pelo que usa, medir gastos, dimensionar corretamente, desligar recursos ociosos |
| **Sustentabilidade** | Reduzir o impacto ambiental | Aumentar a utilização, escolher hardware e serviços gerenciados eficientes, manter apenas os dados necessários |

### Excelência operacional

Este pilar trata de como você opera a carga de trabalho no dia a dia. As mudanças devem passar por código e pipelines, e não por cliques manuais. Cada mudança deve ser pequena, para ser fácil de desfazer. As equipes documentam runbooks, acompanham métricas e fazem revisões sem culpados após incidentes, para que a mesma falha não aconteça duas vezes. A alteração manual do balanceador às 2 da manhã é um achado clássico de excelência operacional.

### Segurança

O pilar de segurança pergunta como você protege identidades, dados e infraestrutura. As ideias principais são uma base sólida de identidade com privilégio mínimo, rastreabilidade por meio de logs, segurança aplicada em cada camada (rede, instância, aplicação, dados), criptografia em trânsito e em repouso, e preparação para eventos de segurança. A segurança também é onde o modelo de responsabilidade compartilhada encontra o projeto: a AWS protege a infraestrutura, e você protege o que constrói sobre ela.

### Confiabilidade

Confiabilidade significa que a carga de trabalho faz o que deve, quando deve, e se recupera quando algo quebra. As práticas incluem rodar em várias Zonas de Disponibilidade, substituir componentes com falha automaticamente, escalar horizontalmente em vez de usar um servidor grande único, e testar os procedimentos de recuperação antes de precisar deles. O servidor de banco de dados único é um achado de confiabilidade.

### Eficiência de desempenho

Este pilar pergunta se você usa os recursos certos para o trabalho e se continua verificando conforme as necessidades e os serviços mudam. Serviços sem servidor e gerenciados muitas vezes eliminam a necessidade de ajustar servidores. Usar Regiões e locais de borda próximos aos usuários reduz a latência. Testar um novo tipo de instância é barato na nuvem, então as equipes devem fazer isso.

### Otimização de custos

Otimização de custos significa pagar apenas pelo que entrega valor. As práticas incluem medir o custo por carga de trabalho, dimensionar corretamente, usar o modelo de preço certo, parar recursos ociosos e atribuir custos a responsáveis. Uma conta que cresce 40 por cento com tráfego estável aponta diretamente para este pilar.

### Sustentabilidade

Sustentabilidade é o pilar mais recente. Ele foca no impacto ambiental da carga de trabalho: maximizar a utilização para que menos servidores façam o mesmo trabalho, usar serviços gerenciados que compartilham infraestrutura, escolher hardware eficiente e apagar dados que você não precisa mais. Muitas práticas de sustentabilidade também economizam dinheiro.

### Princípios de projeto que aparecem na prova

- **Projetar para falhas**: presuma que qualquer componente pode falhar e planeje a recuperação automática.
- **Desacoplar componentes**: uma fila entre a camada web e o processador de pedidos significa que um processador lento não derruba o site.
- **Implementar elasticidade**: escale para cima e para baixo conforme a demanda, em vez de dimensionar para o pico.
- **Pensar em paralelo**: muitas instâncias pequenas costumam superar uma grande.
- **Automatizar**: use infraestrutura como código e pipelines para que os ambientes sejam repetíveis.

### A AWS Well-Architected Tool

A **AWS Well-Architected Tool** no console é gratuita. Você define uma carga de trabalho, responde às perguntas de cada pilar, e a ferramenta lista os problemas de alto e médio risco, com links para orientações de melhoria. As **lentes** acrescentam perguntas para tipos específicos de carga de trabalho, como serverless ou SaaS.

## Como funciona na prática

A equipe faz uma revisão na Well-Architected Tool e registra o resultado.

```text
Carga de trabalho: booking-app (produção, eu-west-1)
Data da revisão: janela de mudança 14

Pilar                    Achado                                     Risco
Excelência operacional   Alterações manuais no console em produção  Alto
Confiabilidade           Instância única de banco, sem standby      Alto
Confiabilidade           Restauração do backup nunca testada        Médio
Otimização de custos     Instâncias de dev e teste rodam 24x7       Alto
Otimização de custos     Instâncias dimensionadas para o pico do ano passado  Médio
Segurança                Usuário administrador compartilhado por três engenheiros  Alto
Sustentabilidade         Arquivos de log antigos mantidos para sempre em armazenamento quente  Médio

Três principais correções
  1. Banco de dados: ativar um standby Multi-AZ    (confiabilidade)
  2. Mudanças: implantar apenas por meio de modelos (excelência operacional)
  3. Agendar dev e teste para parar à noite        (otimização de custos)
```

### Por que essas três

O CTO pediu valor. O standby Multi-AZ elimina a causa da queda de cinco horas. As mudanças baseadas em modelos eliminam a causa da queda das 2 da manhã, e tornam cada alteração revisável. Parar dev e teste fora do horário de expediente corta a maior parte do crescimento de custo em uma única etapa. O usuário administrador compartilhado também é de alto risco, então o líder de segurança agenda sua correção para a próxima sprint, com identidades individuais e MFA.

### Trade-offs que a equipe registra

O banco de dados em standby praticamente dobra o custo do banco, o que vai contra a otimização de custos. A equipe aceita isso porque o tempo parado custa mais caro às clínicas. Ela registra isso na revisão, para que o trade-off seja uma decisão, não um acidente. Depois das correções, a equipe refaz a revisão e a salva como marco na ferramenta, para mostrar o progresso.

## Armadilhas comuns

- **Colocar criptografia e privilégio mínimo em confiabilidade.** Eles pertencem à segurança. Confiabilidade trata de recuperar-se de falhas e atender à demanda.
- **Esquecer a sustentabilidade.** É o sexto pilar e o mais fácil de deixar de fora de uma lista.
- **Tratar a revisão como auditoria.** É uma conversa estruturada que leva a um plano de melhoria, e a ferramenta em si é gratuita.
- **Confundir eficiência de desempenho com otimização de custos.** Escolher o tipo de instância certo para ganhar velocidade é desempenho. Pagar menos pelo mesmo resultado é custo.
- **Corrigir tudo de uma vez.** O framework espera que você priorize os problemas de alto risco e aceite alguns trade-offs.

## Foco do exame

- Nomeie os seis pilares e associe uma prática ou um achado ao pilar certo.
- Reconheça princípios de projeto como projetar para falhas, desacoplamento, elasticidade e pensar em paralelo.
- Saiba que a Well-Architected Tool é um serviço gratuito do console para fazer revisões.
- Entenda que os pilares podem entrar em conflito e que a revisão registra os trade-offs.
- Identifique práticas de sustentabilidade, como aumentar a utilização e usar serviços gerenciados.

## Resumo

- O Well-Architected Framework tem seis pilares: excelência operacional, segurança, confiabilidade, eficiência de desempenho, otimização de custos e sustentabilidade.
- Cada pilar tem princípios de projeto e perguntas; uma revisão encontra riscos altos e médios.
- Mudanças manuais e arriscadas são problemas de excelência operacional; pontos únicos de falha são problemas de confiabilidade.
- Recursos ociosos ou superdimensionados são problemas de custo, e muitas vezes também de sustentabilidade.
- A Well-Architected Tool gratuita registra revisões, riscos, planos de melhoria e marcos.
