---
id: clf-l-1.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.3]
lang: pt-br
title: "Planejar uma migração: AWS CAF e estratégias de migração"
summary: "Benefícios de migrar para a AWS, seis perspectivas do AWS CAF, sete estratégias comuns de migração e serviços para mover servidores, bancos de dados e grandes volumes de dados."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/overview-aws-cloud-adoption-framework/welcome.html
    title: "An Overview of the AWS Cloud Adoption Framework (AWS whitepaper)"
    checked: 2026-11-24
    expect: ["AWS Cloud Adoption Framework (AWS CAF)"]
  - url: https://docs.aws.amazon.com/prescriptive-guidance/latest/large-migration-guide/migration-strategies.html
    title: "Migration strategies (AWS Prescriptive Guidance)"
    checked: 2026-11-24
    expect: ["Rehost", "Replatform", "Refactor", "Retire", "Retain", "Relocate", "Repurchase"]
  - url: https://docs.aws.amazon.com/mgn/latest/ug/what-is-application-migration-service.html
    title: "What is AWS Transform MGN? (AWS documentation)"
    checked: 2026-12-24
    expect: ["continuous block-level replication"]
  - url: https://docs.aws.amazon.com/prescriptive-guidance/latest/transitioning-from-vmware-to-the-aws-cloud/introduction.html
    title: "Transitioning from VMware to the AWS Cloud (AWS Prescriptive Guidance)"
    checked: 2026-12-24
    expect: ["no longer resold by AWS", "available through Broadcom"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Plano de saída do datacenter em 18 meses
Um grupo hospitalar tem 220 servidores em um datacenter antigo cujo contrato termina em 18 meses. Algumas aplicações são pacotes de fornecedores com licenças anuais. Outras são aplicações Java internas em Linux. Um cluster VMware roda cerca de 60 máquinas virtuais pequenas. A equipe deve confirmar um destino suportado antes de colocar a realocação no cronograma. Alguns sistemas não têm login há anos. O CIO pede um plano de migração que cubra pessoas, orçamento e risco, e não apenas servidores, e quer que cada aplicação esteja em um grupo claro antes da próxima reunião do comitê de direção.
:::

## As seis perspectivas do AWS Cloud Adoption Framework (AWS CAF)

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

## As sete estratégias de migração (os 7 Rs)

O AWS Prescriptive Guidance lista sete estratégias comuns de migração, muitas vezes chamadas de 7 Rs. Você escolhe uma para cada aplicação, depois de analisar seu valor, custo e risco.

| Estratégia | O que acontece | Esforço típico |
|---|---|---|
| **Rehost** (lift and shift, levantar e mover) | Move o servidor como está para o Amazon EC2 | Baixo; é o caminho mais rápido |
| **Relocate** (realocar) | Move um ambiente VMware no nível do hipervisor para um destino compatível confirmado, sem modificar as VMs | Baixo |
| **Replatform** (lift and reshape, levantar e ajustar) | Faz pequenas mudanças para usar um serviço gerenciado, como um banco de dados no Amazon RDS | Médio |
| **Refactor** (re-architect, redesenhar) | Redesenha a aplicação para usar recursos nativos da nuvem, como serverless ou contêineres | Alto; traz mais benefício a longo prazo |
| **Repurchase** (drop and shop, descartar e comprar) | Substitui a aplicação por um produto SaaS | Médio; licença e dados são movidos |
| **Retain** (revisit, manter) | Mantém onde está por enquanto, muitas vezes por causa de uma dependência ou de um investimento recente | Nenhum agora |
| **Retire** (desativar) | Desliga porque ninguém mais precisa dela | Mínimo; economiza dinheiro imediatamente |

## Associar serviços de migração da AWS às cargas de trabalho

- **AWS Transform MGN** (antes AWS Application Migration Service) faz replicação contínua em nível de bloco dos servidores de origem para a AWS. Você lança instâncias de teste, verifica-as e depois faz o cutover. É o principal serviço para rehost. Materiais de estudo mais antigos usam o nome anterior.
- **AWS Database Migration Service (AWS DMS)** move bancos de dados com tempo de parada mínimo, entre mecanismos iguais ou diferentes. A origem continua online durante a mudança.
- **AWS DataSync** copia dados de arquivos pela rede, do armazenamento local para serviços de armazenamento da AWS, como Amazon S3 e Amazon EFS.

## Definir uma primeira onda reversível com evidências mensuráveis

O líder da migração executa uma descoberta e separa os 220 servidores em uma planilha de portfólio.

```text
Sequência de migração do hospital em 4 ondas:
- Onda 1 (Retire): validar dependências, retenção e aprovações do responsável pelo serviço para os 18 candidatos; depois, retirar as cargas aprovadas
- Onda 2 (Rehost + Relocate): usar AWS Transform MGN para 92 servidores Java; migrar 60 VMs VMware somente se houver confirmação de um destino de realocação compatível
- Onda 3 (Replatform + Repurchase): AWS DMS -> Amazon RDS para 24 bancos PostgreSQL + SaaS de e-mail/RH
- Onda 4 (Refactor + Retain): modernizar a API de reservas após a saída; manter 6 sistemas de laboratório vinculados a hardware
```

A contagem de VMs VMware identifica uma possibilidade de realocação, mas o destino precisa ser confirmado antes da aprovação do cronograma. A AWS deixou de vender novas assinaturas e renovações do VMware Cloud on AWS por meio da AWS. Em um contrato existente e suportado, confira termos do fornecedor, capacidade do destino e conectividade. Se esse caminho não estiver disponível, avalie rehost individual ou outra estratégia adequada para cada VM.

A primeira aplicação deve ser pequena o bastante para gerar aprendizado e importante o bastante para testar o processo. Escolha um serviço interno de relatórios de baixo risco entre os servidores Linux Java, depois de confirmar com o responsável que ele não está entre os sistemas esquecidos marcados para desativação. O AWS Transform MGN pode replicar continuamente servidores de origem compatíveis para um caminho de rehost. Ainda é necessário avaliar rede, security groups, identidade, licenças, DNS e dependências da aplicação antes de declarar o destino pronto.

Antes da janela, registre a linha de base: volume normal de solicitações, taxa de erros, latência, atraso do banco se houver e último backup bem-sucedido. Defina uma lista de validação para saúde do serviço, leitura representativa, gravação autorizada em registro de teste e integração esperada. Mantenha a origem disponível durante a primeira validação se o projeto e o plano permitirem. A mudança só é aceita quando o destino passa pelos mesmos testes e o responsável confirma o fluxo de negócio, não apenas quando a máquina virtual inicia.

Por exemplo, o comitê pode exigir 30 minutos de saúde estável no destino, latência de percentil 95 abaixo de 500 milissegundos, aumento de no máximo 0,5 ponto percentual em erros e uma transação de teste bem-sucedida. São critérios desse cenário, não garantias da AWS. Se algum limite falhar, pare de direcionar tráfego de produção, reúna logs e estado da replicação e retorne DNS ou roteamento conforme o plano aprovado. O método exato de reversão depende da aplicação e de já haver gravações no destino. Se os dois sistemas aceitarem gravações, uma simples troca de DNS pode divergir os dados. O plano precisa dizer como pausar gravações, reconciliar ou descartar dados de teste e identificar a cópia autoritativa.

Depois da janela, compare métricas de origem e destino e guarde as evidências no registro da migração. Confirme o backup do destino, o encaminhamento de alertas ao responsável de operações e o acesso de privilégio mínimo. Não desative a origem logo que a nova instância estiver saudável. Um período de observação definido e um exercício bem-sucedido de restauração ou recuperação oferecem um ponto mais seguro para remover capacidade antiga.

As perspectivas do CAF tornam a mudança coordenada. Plataforma valida landing zone, rotas e controles de conta; Segurança verifica identidade, logs, criptografia e resposta a incidentes; Operações atualiza alertas e runbooks. Negócio e Governança confirmam objetivo do serviço, orçamento, risco e benefício. Pessoas garante que a equipe responsável praticou o novo fluxo. Uma migração pode funcionar tecnicamente sem que a organização esteja pronta para sustentá-la.

### Cutover de um servidor em rehost

Para cada servidor Java, a equipe instala o agente de replicação. O AWS Transform MGN copia os discos continuamente para uma área de staging na conta de destino. A equipe lança uma instância de teste, verifica a aplicação e agenda o cutover em uma janela de mudança. No cutover, a replicação alcança o estado atual, a equipe lança a instância final, atualiza o DNS e mantém o servidor de origem desligado, mas intacto, durante um período de rollback.

### Cuidando do lado das pessoas

Usando a perspectiva de Pessoas, o RH e os líderes de equipe planejam o treinamento da equipe de operações antes da onda 2. A perspectiva de Governança define um orçamento por onda e um benefício a acompanhar, como horas economizadas com aplicação de patches. A perspectiva de Segurança define a estrutura de contas e os logs antes de o primeiro servidor ser movido. É isso que o CIO quis dizer com "não apenas servidores".

:::predict Preveja antes de conferir: uma equipe planeja mover um cluster VMware de 60 VMs diretamente para o VMware Cloud on AWS, sem alterar sistemas operacionais ou aplicações, e também mover um servidor MySQL autogerenciado para o Amazon RDS sem mudar o código. Quais estratégias dos 7 Rs se aplicam?
Resposta: consulte os critérios de evidência e os conceitos comparados nesta lição antes de escolher.
:::

:::warning Armadilhas comuns

- **Fazer rehost de tudo por padrão.** O rehost é rápido, mas algumas aplicações são melhores para desativar ou substituir, o que economiza mais dinheiro.
- **Confundir relocate com rehost.** Relocate move um ambiente VMware no nível do hipervisor para um destino compatível confirmado, sem tocar nas VMs. Rehost move servidores individuais para o EC2.
- **Planejar apenas as perspectivas técnicas.** Treinamento esquecido e falta de dono do orçamento travam migrações tanto quanto os problemas técnicos.
- **Misturar os serviços de migração.** Replicação de servidores é o AWS Transform MGN. Bancos de dados são o AWS DMS. Arquivos pela rede são o AWS DataSync.
- **Esquecer o retain.** Manter uma aplicação no local por enquanto é uma decisão válida e documentada.
:::

:::exam-lens Pontos de verificação do CLF-C02

- Nomeie as seis perspectivas do AWS CAF e diferencie as de negócio das técnicas.
- Associe uma descrição curta a uma das sete estratégias de migração.
- Reconheça os benefícios da adoção da nuvem que a AWS lista, como menor risco para o negócio e maior eficiência operacional.
- Escolha o serviço certo para mover servidores, bancos de dados ou dados de arquivos.
- Saiba que a perspectiva de Pessoas cobre treinamento, papéis e gestão da mudança.
:::

## Resumo

- O AWS CAF agrupa as orientações de adoção em seis perspectivas: negócio, pessoas, governança, plataforma, segurança e operações.
- As sete estratégias são rehost, relocate, replatform, refactor, repurchase, retain e retire.
- Cada aplicação recebe sua própria estratégia, depois de analisar valor, esforço e risco.
- O AWS Transform MGN faz rehost de servidores com replicação contínua em nível de bloco; o AWS DMS move bancos de dados com pouco tempo de parada.
- Um plano de migração cobre pessoas, orçamento e governança, além dos servidores.
