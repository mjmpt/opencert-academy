---
id: sap-l-4.1
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-4.1
lang: pt-br
title: 'Projetar estratégias de migração usando frameworks da AWS: MAP, os 7 Rs e avaliação de prontidão'
summary: O MAP faseia avaliação, mobilização e migração, com portões financiados. Os padrões vão de aposentar e re-hospedar a refatorar, por aplicativo.
  O mapeamento de dependências decide a ordem das ondas. Uma onda piloto prova o maquinário antes da escala. Aposentar aplicativos é a migração
  mais barata.
origin: ai-draft
sources:
- url: https://aws.amazon.com/migration-acceleration-program/
  title: AWS Migration Acceleration Program (AWS)
  checked: 2026-12-10
  expect:
  - migration acceleration program
- url: https://docs.aws.amazon.com/aws-certification/latest/solutions-architect-professional-03/solutions-architect-professional-03.html
  title: AWS Certified Solutions Architect Professional (SAP-C03) exam guide (AWS)
  checked: 2026-12-10
  expect:
  - aws certified solutions architect
  - sap-c03
- url: https://docs.aws.amazon.com/dms/latest/userguide/Welcome.html
  title: What is AWS Database Migration Service (AWS)
  checked: 2026-12-10
  expect:
  - database migration service
- url: https://docs.aws.amazon.com/mgn/latest/ug/getting-started.html
  title: AWS Transform MGN getting started (AWS)
  checked: 2026-12-10
  expect:
  - migration
- url: https://docs.aws.amazon.com/datasync/latest/userguide/what-is-datasync.html
  title: What is AWS DataSync (AWS)
  checked: 2026-12-10
  expect:
  - datasync
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Cenário
Um varejista com 80 aplicativos planeja sair do seu data center em dezoito meses. A equipe do programa tem uma planilha de servidores, nenhum padrão de migração acordado, e entusiasmo por reescrever tudo de uma vez. O financeiro quer um plano faseado, com financiamento atrelado a marcos. Você precisa de uma estratégia de migração construída sobre avaliação, seleção de padrão por aplicativo e uma mobilização financiada que prove as ondas antes de comprometer o ambiente.
:::

## O que você precisa saber

### Avaliação e caso de negócio antes da movimentação

O AWS Migration Acceleration Program, ou MAP, estrutura grandes migrações pelas fases de avaliar, mobilizar e migrar, com financiamento e suporte de parceiros atrelados ao progresso. A avaliação descobre o ambiente: aplicativos, dependências, volumes de dados, restrições de licença, largura de banda de rede e prontidão operacional. Os dados de descoberta de aplicativos alimentam o mapeamento de dependências, para que o planejamento de ondas respeite a realidade da integração em vez de listas de servidores. O caso de negócio quantifica o custo total, o custo evitado do data center, a redução de risco e o custo do atraso, definindo o envelope de financiamento da migração. Lacunas de prontidão em habilidades, maturidade da landing zone e ferramentas operacionais são pontuadas cedo, porque uma onda de migração que pousa em uma landing zone não pronta cria um novo legado na nuvem.

A saída da avaliação é uma visão de portfólio, em que todo aplicativo tem um dono, criticidade, lista de dependências, gravidade de dados, escopo de conformidade e padrão candidato de migração. Aplicativos ordenados por dependência e prontidão de negócio formam ondas que conseguem de fato ser executadas. A infraestrutura compartilhada, como autenticação, monitoramento e backup, deve entrar primeiro, porque as ondas de carga dependem dela. O exame espera que o MAP seja descrito como um programa faseado, com evidência de avaliação e portões de financiamento, e não como uma compra de ferramenta. Um plano que começa com a replicação de servidores antes da descoberta e da prontidão da landing zone pulou as fases que impedem falhas de onda.

A governança do programa em torno do financiamento no estilo MAP merece atenção, porque o dinheiro da migração molda o comportamento. O financiamento liberado contra a completude da avaliação e a evidência da onda piloto recompensa o rigor da descoberta, enquanto o financiamento liberado contra contagens de servidores movidos recompensa o lift and shift rápido dos servidores mais fáceis e deixa os aplicativos difíceis para o prazo. Métricas de onda relatam, portanto, sistemas de negócio aceitos pelos donos, dados verificados e reversão testada, e não instâncias lançadas. A prontidão de habilidades fica ao lado dos portões de financiamento, porque um padrão de fábrica que só um engenheiro entende se torna uma dependência de pessoa-chave na escala de produção. Contribuições de parceiros e do fabricante em programas de aceleração ajudam com ferramentas e avaliações, porém a responsabilidade pela aceitação da onda permanece com os donos dos aplicativos, que devem verificar a função no destino. A qualidade da descoberta de dependências também decai durante programas longos, conforme os ambientes de origem mudam, então a atualização da descoberta precede cada onda em vez de tratar a avaliação inicial como verdade permanente. Os padrões de cenário de exame para migração se centram nessas mecânicas de programa, em que a resposta vencedora sequencia avaliação, seleção de padrão, prova de mobilização e ondas com portões, sob restrições de prazo e financiamento que uma resposta só de ferramenta ignora.

### Os padrões de migração, conhecidos como os 7 Rs

O Rehost eleva e desloca a carga com mudança mínima, atendendo saídas urgentes e cargas cujo valor é o serviço de negócio em vez da plataforma. O Replatform faz otimizações direcionadas em nuvem, como mover um banco de dados autogerenciado para o RDS mantendo a arquitetura do aplicativo. O Repurchase move para um produto SaaS, encerrando a operação do sistema atual. O Refactor ou rearchitect redesenha o aplicativo para padrões nativos em nuvem, com o maior custo e o maior valor potencial. O Retire desliga sistemas redundantes descobertos durante a avaliação. O Retain mantém uma carga no local por um motivo definido, como latência ou regulamentação, com uma data de revisão. O Relocate move a infraestrutura no nível do hipervisor, sem mudanças no convidado, onde o suporte ao VMware na AWS se aplica, e às vezes é contado entre as variantes do rehost em enumerações mais antigas.

A seleção de padrão é por aplicativo e baseada em evidência. Uma ferramenta interna comoditizada, sem diferenciação, é candidata a repurchase ou retire. Um sistema estável de receita, sob um prazo de saída do data center, é um candidato a rehost, com a otimização adiada. Um sistema pesado em banco de dados, com dor de licença, é um candidato a replatform. Um produto diferenciador com falha de escalonamento é o candidato a refactor, onde o investimento retorna. Aplicar refactor a tudo maximiza o risco e o atraso do programa, enquanto re-hospedar tudo deixa o valor de otimização preso. O portfólio profissional mistura padrões deliberadamente e adia a otimização explicitamente onde o rehost compra tempo.

### Prontidão para mobilização e execução de ondas

A mobilização constrói o maquinário que toda onda usa: contas e barreiras da landing zone, conectividade de rede, federação de identidade, ferramentas de migração, runbooks de onda e equipes treinadas. Uma pequena onda piloto prova o maquinário de ponta a ponta, incluindo reversão, observabilidade e relatórios de custo, antes que as ondas de produção escalem. Fábricas de migração se formam para padrões repetíveis, em que muitos aplicativos similares passam por um pipeline padronizado, com a variação por aplicativo tratada por configuração em vez de projetos sob medida. A governança acompanha os portões de prontidão de onda: liberação de dependências, ensaio de migração de dados, janela de virada, gatilho de reversão e backlog de otimização pós-migração.

O financiamento atrelado a marcos no estilo MAP libera investimento conforme as ondas se comprovam, o que protege o programa de um compromisso de big bang. A prontidão operacional roda em paralelo: runbooks, plantão, backup e monitoramento para padrões em nuvem são ensaiados na onda piloto, para que as ondas de produção herdem operações funcionando. O exame espera que candidatos sequenciem prontidão, piloto, fábrica e ondas, e nomeiem o padrão por aplicativo a partir dos 7 Rs, com uma justificativa atrelada a prazo, diferenciação, licença e evidência de dependência.

## Como funciona na prática

Pontue o portfólio, atribua um padrão por aplicativo e construa a landing zone antes da primeira onda. O bloco de comandos lista tarefas das ferramentas de migração que a onda piloto vai usar para verificar a integridade da replicação.

```bash
aws datasync list-tasks --region us-east-1
aws dms describe-replication-tasks --region us-east-1
```

Passo 1: descubra aplicativos, dependências, volumes de dados e licenças, e registre criticidade, escopo de conformidade e donos. Identifique cedo os candidatos a retire e repurchase, porque eles encolhem todas as ondas posteriores.

Passo 2: atribua um padrão por aplicativo a partir dos 7 Rs, com uma justificativa de um parágrafo referenciando pressão de prazo, diferenciação, custo de licença e restrições de dependência. Sequencie as ondas por ordem de dependência, com os serviços compartilhados primeiro.

Passo 3: mobilize a landing zone, a conectividade, a identidade, o backup, o monitoramento e as ferramentas da fábrica de migração. Execute uma onda piloto contendo um aplicativo representativo por padrão principal, e ensaie a reversão.

Passo 4: execute as ondas de produção pela fábrica, condicione cada onda aos resultados do ensaio, e financie o programa contra marcos de onda, com um backlog de otimização registrado para os aplicativos re-hospedados, em vez de perdê-lo.

### Comparação

| Padrão | Escolha quando | Nota de programa |
| --- | --- | --- |
| Rehost | O prazo de saída do data center domina | Backlog de otimização registrado para depois |
| Replatform | Ganhos claros de serviços gerenciados direcionados | O banco de dados vai para serviços da classe RDS ou Aurora |
| Repurchase | Necessidade comoditizada com um produto SaaS viável | Encerra a operação do sistema atual |
| Refactor | O produto diferenciador falha nos padrões | Maior investimento, faseado por fatias de valor |
| Retire ou retain | Redundante ou restringido por regulamentação | O retain carrega uma data de revisão, o retire é redução imediata de escopo |

:::predict A descoberta do portfólio encontra uma aplicação com prazo para sair do data center, dependências upstream não resolvidas e um piloto da landing zone que ainda não testou o rollback. Ela deve entrar na próxima onda de produção?
Ainda não a coloque em uma onda de produção. Atualize as evidências das dependências, conclua a validação da landing zone e do rollback em um piloto representativo, selecione e justifique o padrão de migração da aplicação e condicione a onda à aprovação do responsável.
:::

```oca-lab
{
  "id": "sap-l-4.1-branch",
  "type": "branch",
  "title": "Estabeleça o gate da onda de migração",
  "prompt": "Leia as evidências em cada ponto de decisão e escolha a ação correspondente.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A descoberta lista uma aplicação com dependências não resolvidas. O piloto da landing zone não testou o rollback. Ela deve avançar para a migração de produção?",
      "choices": [
        {
          "label": "Inicie a replicação agora porque o prazo de saída do data center é mais importante que as evidências de prontidão da onda.",
          "verdict": "avoid",
          "outcome": "A replicação começaria enquanto as dependências e a prontidão para rollback ainda não foram resolvidas.",
          "explain": "Um prazo não substitui a descoberta de dependências nem um teste representativo de rollback; mantenha a carga de trabalho fora da onda até cumprir o gate."
        },
        {
          "label": "Mantenha-a fora da onda de produção, atualize as dependências e primeiro conclua as evidências do piloto representativo e do rollback.",
          "verdict": "best",
          "outcome": "A aplicação fica fora da migração de produção até que suas dependências e seu caminho de rollback sejam compreendidos.",
          "explain": "Atualize o mapa de dependências e colete os resultados do piloto e do rollback antes de aprovar uma onda de produção.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Depois que o piloto comprova a landing zone, a pessoa responsável confirma que a aplicação está estável e não há justificativa de diferenciação para redesenhá-la, mas o prazo de saída está próximo. Qual proposta de migração se encaixa?",
      "choices": [
        {
          "label": "Faça rehost, com um backlog de otimização pós-migração documentado e um gate de aceitação pela pessoa responsável.",
          "verdict": "best",
          "outcome": "O rehost se encaixa em uma aplicação estável, sem justificativa atual para redesenho e com prazo de saída próximo, mantendo a otimização como trabalho de acompanhamento rastreado.",
          "explain": "Registre o backlog de otimização e o gate da pessoa responsável para que a rapidez da migração não apague o trabalho de melhoria posterior."
        },
        {
          "label": "Refatore a aplicação antes da migração, apesar de não haver necessidade de diferenciação e de o prazo estar próximo.",
          "verdict": "avoid",
          "outcome": "Um redesenho desnecessário amplia o escopo e o prazo sem evidências de que ajude a cumprir a data próxima de saída.",
          "explain": "Escolha refatorar quando houver justificativa de diferenciação de negócio ou técnica; as evidências apresentadas favorecem uma proposta de rehost delimitada."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Começar a replicação de servidores antes que descoberta, landing zone e planejamento de dependências das ondas existam.
- Atribuir refactor a todo aplicativo porque nativo em nuvem parece moderno.
- Ignorar candidatos a retire, que encolhem ondas e necessidades de financiamento de graça.
- Pular uma onda piloto e escalar uma fábrica não comprovada para aplicativos de produção.
- Agendar ondas pela ordem de uma lista de servidores, sem mapeamento de dependências.
:::

:::exam-lens Foco do exame
- Avalie o ambiente e monte o caso de negócio antes que a movimentação comece.
- Selecione um padrão de migração por aplicativo a partir dos 7 Rs, com evidência.
- Mobilize landing zone, habilidades e ferramentas, e depois prove-as com uma onda piloto.
- Execute ondas repetíveis por uma fábrica de migração, com portões de prontidão.
- Adie a otimização explicitamente para cargas re-hospedadas, em vez de perdê-la.
:::

## Resumo

- O MAP faseia avaliação, mobilização e migração, com portões financiados.
- Os padrões vão de aposentar e re-hospedar a refatorar, por aplicativo.
- O mapeamento de dependências decide a ordem das ondas.
- Uma onda piloto prova o maquinário antes da escala.
- Aposentar aplicativos é a migração mais barata.
