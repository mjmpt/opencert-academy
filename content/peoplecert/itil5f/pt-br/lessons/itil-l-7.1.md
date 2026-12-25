---
id: itil-l-7.1
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-7.1]
lang: pt-br
title: "ITIL com DevOps"
summary: "Explique como ITIL e DevOps se complementam no ciclo de vida de produto e serviço."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["works alongside frameworks such as PRINCE2", "governance, project management, and delivery frameworks"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["The guiding principles that inform practical decision-making", "The practices that enable digital product and service delivery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief ITIL com DevOps
Um grupo de software publica construções diárias enquanto a operação de serviços ainda executa conselhos mensais de mudança e aprovações em papel. As publicações passam pelo desenvolvimento sem problemas e depois emperram na introdução do serviço porque monitoramento, orientação de suporte e planos de reversão chegam tarde. Os dois líderes param de discutir qual processo vence. Eles mapeiam um único ciclo de vida onde práticas DevOps alimentam práticas ITIL: pipelines produzem evidência, as operações definem objetivos de serviço e incidentes fluem de volta como correções de produto em vez de culpa.
:::

## O que você precisa saber

### Um ciclo de vida, forças complementares

ITIL e DevOps são complementares quando aplicados em um único ciclo de vida de produto e serviço. O DevOps contribui com retorno rápido, pipelines automatizados de construção e teste, infraestrutura como código e propriedade próxima dos resultados pelas equipes de produto. O ITIL contribui com objetivos de serviço, governança, disciplina de fornecedores e risco e práticas estruturadas para incidentes, problemas, mudanças e melhoria contínua. Nenhum substitui o outro. DevOps sem disciplina de serviço publica rápido em dívida operacional. ITIL sem retorno DevOps governa um pipeline lento que aprende tarde demais.

Escolha complementaridade em vez de substituição. Opções de exame que forçam uma escolha entre ITIL e DevOps geralmente descrevem a armadilha, e não a resposta.

### Onde as práticas se encaixam

As práticas ITIL se encaixam com rotinas DevOps em pontos concretos. A habilitação de mudanças consome evidência do pipeline, como testes automatizados, revisão por pares e histórico de implantação, em vez de coletar assinaturas. O gerenciamento de incidentes alimenta backlogs de produto com dados de causa de falha, enquanto a gestão de problemas transforma incidentes repetidos em correções de engenharia. Objetivos de nível de serviço definem metas de confiabilidade contra as quais os pipelines testam. Revisões de melhoria contínua combinam métricas de entrega com resultados de serviço, para que velocidade e estabilidade melhorem juntas em vez de trocar uma pela outra.

Nomeie o ponto de encaixe em um cenário: evidência do pipeline em decisões de mudança, dados de incidentes em itens de backlog, objetivos de serviço em testes do pipeline.

### Responsabilidade compartilhada vence muros de passagem

A propriedade no estilo DevOps significa que equipes de produto levam serviços para a operação com monitoramento, manuais de operação e prontidão de suporte incorporados. A propriedade de serviço ITIL significa que um responsável nomeado observa resultados, experiência e melhoria contínua entre fornecedores e equipes. A combinação remove o muro onde o desenvolvimento declara pronto e as operações herdam surpresas. Escalas de plantão, revisões sem culpa e objetivos de serviço de propriedade conjunta tornam o modelo compartilhado real. A governança então assegura resultados e risco sem reconstruir o muro em forma de papelada.

Prefira opções com propriedade conjunta, objetivos compartilhados e ciclos de retorno. Rejeite modelos de passagem onde cada lado otimiza apenas o seu estágio.

### Automação serve a resultados governados

A automação do pipeline se destaca em mecânica repetível: construir, testar, implantar e reverter. A governança ITIL decide quais resultados a automação precisa provar antes da publicação e quais riscos precisam de julgamento humano. Evidência automatizada permite que a habilitação de mudanças avance na velocidade do pipeline mantendo a qualidade de auditoria. Práticas de confiabilidade, como orçamentos de erro, transformam objetivos de serviço em decisões de publicação. O par funciona quando a automação fornece evidência e a governança fornece limiares, em vez de qualquer lado reivindicar todo o trabalho.

Combine cada afirmação de automação com o resultado governado que ela prova. Velocidade com evidência é o padrão complementar.


## Como funciona na prática

Encaixe um pipeline DevOps com práticas ITIL para um serviço digital.

1. Defina objetivos de serviço e orçamentos de erro com o responsável pelo serviço antes que o trabalho do pipeline comece.
2. Conecte a evidência do pipeline (testes, revisões, histórico de implantação) às decisões de habilitação de mudanças.
3. Encaminhe incidentes e falhas repetidas para o backlog do produto, com dados de causa anexados.
4. Coloque monitoramento, manuais de operação e testes de reversão na definição de pronto para cada publicação.
5. Revise métricas de entrega ao lado de resultados de serviço em um único fórum de melhoria contínua.
6. Mantenha um responsável nomeado pelo serviço, responsável por resultados entre construção, execução e partes de fornecedores.

```text
Acordo de liberação entre DevOps e ITIL
- Serviço: SLO de 99,9% no caixa e orçamento mensal de erros definido pelo responsável pelo serviço.
- Evidências do pipeline: testes automatizados, análise de segurança, revisão por pares e reversão verificada.
- Mudança padrão: autorizar automaticamente quando o pipeline passar e restar mais de 20% do orçamento de erros.
- Retorno: vincular incidentes P1/P2 e registros de problemas ao backlog da próxima sprint.
```

Uma mudança pode passar em todos os testes e ainda exigir análise se restar pouco orçamento de erros. Confira o valor no momento da liberação, guarde o resultado do pipeline e registre a decisão. Se o caixa falhar depois, vincule o incidente à versão implantada. Na próxima sprint, a equipe poderá reproduzir a falha e incluir no pipeline o teste que faltou.

| Capacidade | Contribuição DevOps | Contribuição ITIL |
|---|---|---|
| Decisões de publicação | Testes automatizados e evidência de implantação | Níveis de risco e governança de mudanças |
| Confiabilidade | Observabilidade e reversão rápida | Objetivos de serviço e orçamentos de erro |
| Ciclos de aprendizado | Revisões sem culpa e retorno rápido | Gestão de problemas e melhoria contínua |


:::predict Antes de conferir: uma equipe automatiza implantação contínua para publicar 20 vezes por semana, mas falhas no checkout dobram porque ignorou orçamentos de erro e painéis de monitoramento. Qual parte da parceria DevOps e ITIL faltou?
**Governança de serviço e objetivos de confiabilidade ITIL.** SLOs, orçamentos de erro, operabilidade e retorno da gestão de problemas definem limites que o pipeline precisa comprovar. Automação agiliza mecânica repetível, mas não define sozinha o risco aceitável nem o resultado para consumidores.
:::

:::warning Armadilhas comuns
- **Enquadrar ITIL ou DevOps como vencedor.** O ciclo de vida precisa de velocidade de retorno e disciplina de serviço juntas.
- **Conselhos de mudança em papel sobre evidência do pipeline.** Decisões baseadas em evidência são mais rápidas e mais auditáveis.
- **Passar construções prontas por cima de muros.** A propriedade deve incluir operabilidade desde a primeira sprint.
- **Medir apenas contagens de implantação.** Combine métricas de entrega com resultados de serviço e experiência.
- **Permitir que incidentes morram em chamados.** Falhas repetidas precisam se tornar correções de backlog por meio da gestão de problemas.
:::


:::exam-lens ITIL Foundation (Version 5), objetivo itil-7.1
- Explique a complementaridade: velocidade de retorno DevOps com disciplina de serviço ITIL.
- Nomeie encaixes concretos: evidência em mudanças, incidentes em backlog, objetivos em testes.
- Prefira propriedade compartilhada e objetivos conjuntos a muros de passagem.
- Combine automação com resultados governados e limiares.
:::

## Resumo

- O emperramento de publicação do grupo de software: comece pelo resultado declarado, nomeie o responsável e verifique o registro que prova o resultado.
- **Um ciclo de vida, forças complementares**: ITIL e DevOps são complementares quando aplicados em um único ciclo de vida de produto e serviço.
- **Onde as práticas se encaixam**: As práticas ITIL se encaixam com rotinas DevOps em pontos concretos.
- **Responsabilidade compartilhada vence muros de passagem**: A propriedade no estilo DevOps significa que equipes de produto levam serviços para a operação com monitoramento, manuais de operação e prontidão de suporte incorporados.
- **Automação serve a resultados governados**: A automação do pipeline se destaca em mecânica repetível: construir, testar, implantar e reverter.
