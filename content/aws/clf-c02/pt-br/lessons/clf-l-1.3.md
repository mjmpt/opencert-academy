---
id: clf-l-1.3
exam: clf-c02
lang: pt-br
title: "Planejar uma migração: o AWS CAF e as estratégias de migração"
summary: "Os benefícios de migrar para a AWS, as seis perspectivas do AWS CAF, as sete estratégias comuns de migração e os serviços que movem servidores, bancos de dados e grandes volumes de dados."
---

## Cenário

Um grupo hospitalar tem 220 servidores em um datacenter antigo cujo contrato termina em 18 meses. Algumas aplicações são pacotes de fornecedores com licenças anuais. Outras são aplicações Java internas em Linux. Um cluster VMware roda cerca de 60 máquinas virtuais pequenas. Alguns sistemas não têm login há anos. O CIO pede um plano de migração que cubra pessoas, orçamento e risco, e não apenas servidores, e quer que cada aplicação esteja em um grupo claro antes da próxima reunião do comitê de direção.

## O que você precisa saber

### Por que migrar

A prova espera que você entenda os benefícios de migrar para a AWS, não apenas a parte mecânica. A AWS lista benefícios da adoção da nuvem, como menor risco para o negócio, melhor desempenho em ambiental, social e governança (ESG), aumento de receita e maior eficiência operacional. No caso do hospital, o fim do contrato do datacenter é o gatilho, mas o caso de negócio é a entrega mais rápida de novos serviços aos pacientes, menos quedas e menos tempo da equipe com hardware.

### O AWS Cloud Adoption Framework (AWS CAF)

O **AWS CAF** organiza as orientações da AWS para uma transformação em nuvem em **seis perspectivas**. Cada perspectiva agrupa capacidades e tem seus próprios stakeholders. Uma migração que planeja apenas o lado técnico geralmente trava em orçamento, habilidades ou governança.

| Perspectiva | Stakeholders | Preocupação típica |
|---|---|---|
| **Negócio** | CEO, CFO, donos de negócio | Gastos em nuvem ligados a resultados de negócio |
| **Pessoas** | RH, líderes de equipe, colaboradores | Treinamento, novos papéis, cultura e gestão da mudança |
| **Governança** | CIO, gerentes de programa, responsáveis por riscos | Portfólio, orçamento, acompanhamento de benefícios, risco e conformidade |
| **Plataforma** | Arquitetos, engenheiros | Landing zone, rede, ambientes, padrões |
| **Segurança** | CISO, equipe de segurança | Identidade, detecção, proteção de dados, resposta a incidentes |
| **Operações** | Equipes de operações e suporte | Monitoramento, tratamento de incidentes, aplicação de patches, capacidade |

Negócio, pessoas e governança são as capacidades de negócio. Plataforma, segurança e operações são as capacidades técnicas. O CAF também descreve domínios de transformação (tecnologia, processo, organização e produto) e um conjunto de fases: visualizar, alinhar, lançar e escalar.

### As sete estratégias de migração

O AWS Prescriptive Guidance lista sete estratégias comuns de migração, muitas vezes chamadas de 7 Rs. Você escolhe uma para cada aplicação, depois de analisar seu valor, custo e risco.

| Estratégia | O que acontece | Esforço típico |
|---|---|---|
| **Rehost** (lift and shift, levantar e mover) | Move o servidor como está para o Amazon EC2 | Baixo; é o caminho mais rápido |
| **Relocate** (realocar) | Move um ambiente VMware inteiro para o VMware Cloud on AWS, sem mudanças nas VMs | Baixo |
| **Replatform** (lift and reshape, levantar e ajustar) | Faz pequenas mudanças para usar um serviço gerenciado, como um banco de dados no Amazon RDS | Médio |
| **Refactor** (re-architect, redesenhar) | Redesenha a aplicação para usar recursos nativos da nuvem, como serverless ou contêineres | Alto; traz mais benefício a longo prazo |
| **Repurchase** (drop and shop, descartar e comprar) | Substitui a aplicação por um produto SaaS | Médio; licença e dados são movidos |
| **Retain** (revisit, manter) | Mantém onde está por enquanto, muitas vezes por causa de uma dependência ou de um investimento recente | Nenhum agora |
| **Retire** (desativar) | Desliga porque ninguém mais precisa dela | Mínimo; economiza dinheiro imediatamente |

### Serviços que movem cargas de trabalho e dados

- **AWS Transform MGN** (antes AWS Application Migration Service) faz replicação contínua em nível de bloco dos servidores de origem para a AWS. Você lança instâncias de teste, verifica-as e depois faz o cutover. É o principal serviço para rehost. Materiais de estudo mais antigos usam o nome anterior.
- **AWS Database Migration Service (AWS DMS)** move bancos de dados com tempo de parada mínimo, entre mecanismos iguais ou diferentes. A origem continua online durante a mudança.
- **AWS DataSync** copia dados de arquivos pela rede, do armazenamento local para serviços de armazenamento da AWS, como Amazon S3 e Amazon EFS.

## Como funciona na prática

O líder da migração executa uma descoberta e separa os 220 servidores em uma planilha de portfólio.

```text
Portfólio de aplicações (220 servidores)

Grupo          Qtd.  Exemplos                             Ferramenta
Retire           18  Servidores antigos de relatórios, sem login  nenhuma; arquive os dados antes
Retain            6  Sistema de laboratório ligado a equipamentos locais  permanece; revisar no ano 2
Relocate         60  Cluster VMware (VMs pequenas)        VMware Cloud on AWS
Rehost           92  Aplicações Java internas em Linux    AWS Transform MGN
Replatform       24  Servidores PostgreSQL autogerenciados  Amazon RDS, AWS DMS
Repurchase       12  Pacotes antigos de e-mail e RH       produtos SaaS
Refactor          8  API de agendamento de consultas      redesenho serverless, fase 2

Plano de ondas
  Onda 1: retire (libera licenças e espaço no rack)
  Onda 2: rehost e relocate (cumpre o prazo do contrato)
  Onda 3: replatform e repurchase
  Onda 4: refactor depois da saída do datacenter
```

### Cutover de um servidor em rehost

Para cada servidor Java, a equipe instala o agente de replicação. O AWS Transform MGN copia os discos continuamente para uma área de staging na conta de destino. A equipe lança uma instância de teste, verifica a aplicação e agenda o cutover em uma janela de mudança. No cutover, a replicação alcança o estado atual, a equipe lança a instância final, atualiza o DNS e mantém o servidor de origem desligado, mas intacto, durante um período de rollback.

### Cuidando do lado das pessoas

Usando a perspectiva de Pessoas, o RH e os líderes de equipe planejam o treinamento da equipe de operações antes da onda 2. A perspectiva de Governança define um orçamento por onda e um benefício a acompanhar, como horas economizadas com aplicação de patches. A perspectiva de Segurança define a estrutura de contas e os logs antes de o primeiro servidor ser movido. É isso que o CIO quis dizer com "não apenas servidores".

## Armadilhas comuns

- **Fazer rehost de tudo por padrão.** O rehost é rápido, mas algumas aplicações são melhores para desativar ou substituir, o que economiza mais dinheiro.
- **Confundir relocate com rehost.** Relocate move um ambiente VMware inteiro para o VMware Cloud on AWS sem tocar nas VMs. Rehost move servidores individuais para o EC2.
- **Planejar apenas as perspectivas técnicas.** Treinamento esquecido e falta de dono do orçamento travam migrações tanto quanto os problemas técnicos.
- **Misturar os serviços de migração.** Replicação de servidores é o AWS Transform MGN. Bancos de dados são o AWS DMS. Arquivos pela rede são o AWS DataSync.
- **Esquecer o retain.** Manter uma aplicação no local por enquanto é uma decisão válida e documentada.

## Foco do exame

- Nomeie as seis perspectivas do AWS CAF e diferencie as de negócio das técnicas.
- Associe uma descrição curta a uma das sete estratégias de migração.
- Reconheça os benefícios da adoção da nuvem que a AWS lista, como menor risco para o negócio e maior eficiência operacional.
- Escolha o serviço certo para mover servidores, bancos de dados ou dados de arquivos.
- Saiba que a perspectiva de Pessoas cobre treinamento, papéis e gestão da mudança.

## Resumo

- O AWS CAF agrupa as orientações de adoção em seis perspectivas: negócio, pessoas, governança, plataforma, segurança e operações.
- As sete estratégias são rehost, relocate, replatform, refactor, repurchase, retain e retire.
- Cada aplicação recebe sua própria estratégia, depois de analisar valor, esforço e risco.
- O AWS Transform MGN faz rehost de servidores com replicação contínua em nível de bloco; o AWS DMS move bancos de dados com pouco tempo de parada.
- Um plano de migração cobre pessoas, orçamento e governança, além dos servidores.
