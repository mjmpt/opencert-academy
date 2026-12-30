---
id: ctfl-l-2.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-2.1]
lang: pt-br
title: "Testes em modelos de SDLC: abordagens test-first e pipelines DevOps"
summary: "Explique como ciclos de vida sequenciais, iterativos e incrementais moldam os testes, recorde as boas práticas universais de SDLC, diferencie TDD, ATDD e BDD e avalie os benefícios e riscos de DevOps para testes."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/software_development_life_cycle
    title: "Ciclo de Vida de Desenvolvimento de Software (Glossário NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - software development life cycle
  - url: https://dora.dev/capabilities/continuous-integration/
    title: "Integração Contínua (DORA)"
    checked: '2026-12-30'
    expect:
      - continuous integration
      - automated
      - trunk
  - url: https://dora.dev/capabilities/test-automation/
    title: "Automação de Testes (DORA)"
    checked: '2026-12-30'
    expect:
      - test automation
      - automated tests
      - feedback
  - url: https://agilemanifesto.org/
    title: "Manifesto para Desenvolvimento Ágil de Software"
    checked: '2026-12-30'
    expect:
      - working software
      - responding to change
      - customer collaboration
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Dois modelos de entrega dentro de uma mesma fintech na LedgerLink
A LedgerLink opera dois produtos muito diferentes. Seu gateway central de liquidação bancária é entregue duas vezes por ano sob rigorosa supervisão regulatória, usando um ciclo de vida sequencial com portões de fase, enquanto sua aplicação web de faturamento voltada ao cliente faz implantações várias vezes ao dia por meio de um pipeline CI/CD. Quando um diretor de engenharia recém-promovido tenta impor cerimônias de sprint, cronogramas de regressão e planilhas de aprovação manual idênticos às duas equipes, a aplicação web trava e o time de liquidação entra em pânico por temer perder portões de saída regulatórios. Compreender como a escolha do SDLC remodela os testes evita esse desalinhamento.
:::

## Como o SDLC escolhido molda os testes

Um modelo de **ciclo de vida de desenvolvimento de software (SDLC)** descreve as etapas, o sequenciamento e a cadência de feedback usados para transformar ideias em software em produção. Quer a equipe siga um **modelo sequencial** (como Cascata ou Modelo V), um **modelo iterativo** (como prototipagem ou Espiral) ou um **modelo incremental/Ágil** (como Scrum ou Kanban), o SDLC escolhido determina diretamente cinco aspectos dos testes:

- **Escopo e momento das atividades de teste**: Modelos sequenciais concentram a execução de testes dinâmicos perto do fim do projeto, após a conclusão das fases, enquanto modelos iterativos e incrementais executam atividades de teste continuamente dentro de cada ciclo curto.
- **Nível de detalhe da documentação de teste**: Projetos com portões de fase costumam manter planos de teste detalhados, matrizes de rastreabilidade e relatórios formais de saída definidos antecipadamente; equipes Ágeis preferem documentação viva leve, critérios de história de usuário compartilhados e verificações executáveis automatizadas.
- **Escolha de técnicas e abordagem de teste**: Entregas sequenciais de alta criticidade enfatizam projeto formal baseado em especificação e evidências completas de auditoria; equipes incrementais com mudanças frequentes apoiam-se mais em verificações baseadas em risco, teste exploratório e proteção automatizada contra regressão.
- **Extensão da automação de testes**: Lançamentos frequentes tornam a automação intensa essencial para que suítes de regressão rodem em minutos em vez de dias. Compilações pontuais ou que mudam raramente podem justificar um investimento menor em automação.
- **Papel e responsabilidades do testador**: Em equipes sequenciais, times dedicados de teste costumam atuar em fases isoladas após a entrega do código. Em equipes Ágeis/DevOps, testadores integram-se de forma multifuncional, trabalham em par nos requisitos e orientam desenvolvedores em práticas de qualidade.

| Estilo de SDLC | Ritmo de entrega | Momento da execução dinâmica | Documentação típica | Estratégia de regressão |
|---|---|---|---|---|
| **Sequencial (Cascata / Modelo V)** | Fases lineares; lançamentos grandes e raros | Após a implementação de cada fase ou build correspondente | Planos de teste formais, matrizes, aprovações de fase | Regressão manual ou automatizada agendada antes de grandes releases |
| **Iterativo** | Ciclos repetidos refinando o sistema completo ou um protótipo | Dentro de cada iteração, conforme os recursos evoluem | Moderada, atualizada à medida que os protótipos amadurecem | Suíte de regressão em expansão nos fluxos estabilizados |
| **Incremental / Ágil (Scrum, Kanban)** | Iterações curtas e fixas entregando incrementos publicáveis | Contínua dentro de cada sprint; níveis de teste se sobrepõem | Leve, critérios de aceite, documentação viva | Regressão em CI fortemente automatizada a cada merge ou diariamente |

## Boas práticas de teste válidas em todo SDLC

Apesar das diferenças de cadência e ferramentas, **quatro boas práticas de teste se aplicam a todo modelo de SDLC**, seja sequencial, Ágil ou DevOps:

1. **Toda atividade de desenvolvimento de software possui uma atividade de teste correspondente**, garantindo controle de qualidade sobre cada artefato produzido, dos requisitos iniciais aos pacotes de implantação.
2. **Cada nível de teste possui objetivos específicos para aquele nível** (por exemplo, testes de componente isolam funções individuais, enquanto testes de aceite validam a prontidão para usuários reais de negócio), evitando pontos cegos ou duplicações desnecessárias.
3. **A análise e o projeto de teste para um nível começam durante a atividade de desenvolvimento correspondente** (uma aplicação concreta de shift left: redigir condições de teste de sistema enquanto as especificações de sistema são escritas, e não após o código ficar pronto).
4. **Testadores participam da revisão de produtos de trabalho assim que existirem rascunhos**, identificando ambiguidades, casos extremos ausentes e problemas de testabilidade enquanto as alterações ainda custam pouco.

:::exam-lens Boas práticas versus escolhas específicas de SDLC
Se uma questão da CTFL perguntar qual prática de teste se aplica a **todos os modelos de SDLC**, procure esses quatro princípios universais: atividades de teste pareadas, objetivos específicos por nível, análise/projeto antecipados alinhados às fases de desenvolvimento e participação precoce do testador em revisões de rascunhos. Documentação pesada e cerimônias Scrum dependem do *contexto*, não são universais.
:::

## Abordagens test-first: TDD, ATDD e BDD

Três abordagens populares de desenvolvimento usam testes para **guiar** a codificação e o design, em vez de tratá-los como etapa tardia escrita após o fim da implementação. Todas as três exemplificam o **princípio do teste antecipado** e o **shift left**, pois as equipes definem expectativas executáveis *antes* de escrever código de produção.

### Desenvolvimento Orientado a Testes (TDD)

O **TDD** opera no nível de desenvolvedor/componente em um ciclo curto de vermelho-verde-refatoração:
1. Escreva um pequeno teste automatizado descrevendo um comportamento desejado que atualmente falha (vermelho).
2. Escreva apenas o código de produção necessário para fazer esse teste passar (verde).
3. Refatore o código de forma limpa mantendo todos os testes passando.

O TDD orienta um design de código mais limpo e modular e gera automaticamente uma suíte rápida de testes de regressão no nível de componente.

### Desenvolvimento Orientado a Testes de Aceite (ATDD)

O **ATDD** reúne desenvolvedores, testadores e partes interessadas de negócio (os "três amigos") *antes* da codificação de uma história de usuário. Juntos, eles derivam critérios de aceite concretos e testes de aceite executáveis que descrevem como a funcionalidade deve se comportar para usuários reais. A codificação avança guiada por esses testes compartilhados, reduzindo mal-entendidos entre expectativas de negócio e código implementado.

### Desenvolvimento Orientado a Comportamento (BDD)

O **BDD** expressa o comportamento desejado da aplicação em **linguagem natural simples e estruturada** (frequentemente no formato Dado/Quando/Então, *Given/When/Then*) que partes interessadas não técnicas, *product owners*, testadores e desenvolvedores conseguem ler e concordar. Esses cenários legíveis costumam ser traduzidos diretamente em testes de aceite automatizados, servindo como documentação viva do comportamento do sistema.

| Abordagem | Nível principal de foco | Principais colaboradores | Artefato central escrito primeiro | Principal benefício |
|---|---|---|---|---|
| **TDD** | Código / comportamento de componente | Desenvolvedores | Teste de unidade/componente falhando | Design modular limpo e feedback rápido ao desenvolvedor |
| **ATDD** | História de usuário / aceite | Negócio, desenvolvimento e testes | Testes de aceite compartilhados a partir dos critérios da história | Elimina requisitos mal compreendidos antes da codificação |
| **BDD** | Comportamento do sistema em termos de domínio | Partes interessadas, produto, desenvolvimento e testes | Cenários estruturados em linguagem natural (por exemplo, Dado/Quando/Então) | Entendimento compartilhado em linguagem simples e documentação viva |

:::predict A equipe de faturamento da LedgerLink quer que gerentes de produto, analistas de conformidade e engenheiros concordem sobre regras de aprovação de faturas em linguagem simples antes de escrever qualquer código de API e, depois, automatizem exatamente esses cenários. Qual abordagem test-first se encaixa melhor?
**Desenvolvimento Orientado a Comportamento (BDD)** (em estreita parceria com a colaboração do ATDD). O BDD usa explicitamente cenários em linguagem natural que tanto partes interessadas técnicas quanto não técnicas compreendem, e que ferramentas podem automatizar diretamente como verificações executáveis.
:::

## DevOps e seu impacto nos testes

**DevOps** é uma abordagem organizacional e cultural que alinha desenvolvimento (incluindo testes) e operações em torno de metas compartilhadas de entrega. Em vez de tratar QA e operações como barreiras separadas após o término da codificação, DevOps enfatiza **autonomia das equipes, ciclos rápidos de feedback, cadeias de ferramentas integradas, integração contínua (CI) e entrega contínua (CD)**.

### Como DevOps beneficia os testes

- **Feedback rápido sobre a qualidade do código**: Builds automatizados de CI executam verificações de unidade, componente, análise estática e integração em cada commit na *trunk*, identificando regressões em minutos.
- **Shift left mais forte**: Desenvolvedores enviam código de maior qualidade acompanhado de verificações automatizadas antes do merge, evitando que builds quebrados bloqueiem colegas.
- **Pipelines automatizados de entrega e ambientes repetíveis**: Infraestrutura como código e automação de implantação eliminam discrepâncias do tipo "funciona na minha máquina" entre ambientes de teste e produção.
- **Visibilidade não funcional**: Pipelines automatizados expõem métricas de desempenho, segurança e confiabilidade continuamente, em vez de aguardar um ciclo tardio de testes antes do lançamento.
- **Menor risco de regressão repetitiva**: Executar suítes de regressão automatizadas com frequência reduz a chance de commits pequenos quebrarem funcionalidades consolidadas.

### Riscos e desafios que DevOps introduz para os testes

DevOps exige disciplina e gestão consciente; a CTFL destaca compensações concretas que as equipes precisam administrar:

- **Custo de configuração e manutenção do pipeline**: Projetar, proteger e manter um pipeline CI/CD confiável em funcionamento exige investimento dedicado de engenharia.
- **Demandas de ferramentas de integração contínua**: Equipes precisam introduzir, configurar e manter frameworks de teste automatizado, ambientes efêmeros e registros de artefatos.
- **Alto esforço de automação e instabilidade**: Alcançar suítes rápidas e confiáveis requer manutenção disciplinada; testes automatizados mal construídos geram alarmes falsos e atrasam cada merge.
- **O teste manual continua relevante**: Alta automação **não** elimina a necessidade de teste exploratório manual, avaliação de usabilidade ou análise de fluxos complexos voltados ao usuário, especialmente quando requisitos mudam rapidamente.

:::warning Um pipeline CI verde não significa zero testes manuais
A equipe de faturamento da LedgerLink às vezes comemora 100% de automação no pipeline enquanto ignora sessões exploratórias. Verificações automatizadas se destacam ao capturar regressões conhecidas rapidamente; profissionais humanos qualificados continuam necessários para descobrir atritos inesperados de fluxo, mensagens de erro confusas e casos extremos não previstos em roteiro.
:::

## Alinhando a estratégia aos dois produtos da LedgerLink

Ao reconhecer como o SDLC orienta os testes, a LedgerLink deixa de impor um único modelo rígido aos dois produtos. Seu gateway semestral de liquidação bancária mantém rastreabilidade estruturada em Modelo V, relatórios formais de saída de fase e verificações regulatórias de aceite, ao mesmo tempo em que antecipa revisões estáticas e análise de teste para a redação dos requisitos. Enquanto isso, a aplicação web de faturamento apoia-se em TDD, cenários BDD, portões automatizados de regressão em CI/CD e testes exploratórios direcionados dentro de incrementos curtos. Ambos os produtos seguem as quatro boas práticas universais de SDLC, expressas na cadência e na profundidade que cada contexto realmente exige.
