---
id: ghc-l-6.1b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-6.1
lang: pt-br
title: Propriedade dos outputs, proteções contratuais e limitações
summary: Entenda a propriedade das sugestões do GitHub Copilot, a responsabilidade do cliente pelo código gerado e os requisitos de elegibilidade
  do Copilot Copyright Commitment.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/training/modules/github-copilot-management-and-customizations/
  title: Management and customization considerations with GitHub Copilot (Microsoft Learn)
  checked: 2026-12-18
  expect:
  - contractual protections in github copilot
  - disabling matching public code
  - github copilot plans
- url: https://docs.github.com/en/site-policy/github-terms/github-terms-for-additional-products-and-features
  title: GitHub Terms for Additional Products and Features (GitHub Docs)
  checked: 2026-12-18
  expect:
  - github generative ai services terms
  - microsoft's product terms
  - section j
- url: https://docs.github.com/en/copilot/responsible-use/inline-suggestions
  title: 'Application card: GitHub Copilot inline suggestions (GitHub Docs)'
  checked: 2026-12-18
  expect:
  - public code matching
  - limitations
  - human review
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
A assessoria jurídica de um fabricante de software empresarial analisa sua implantação do Copilot Business antes de aprovar o uso em toda a empresa. Ela faz três perguntas diretas: o GitHub reivindica direitos autorais ou propriedade de licença sobre o código produzido usando sugestões do Copilot? O que acontece se um autor de software open source alegar que o código gerado pelo Copilot se parece com o repositório dele? Quais configurações técnicas devem permanecer ativadas para que a organização mantenha a proteção contratual de propriedade intelectual? Você precisa explicar com precisão a propriedade dos outputs, a responsabilidade do cliente e as proteções contratuais.
:::

## O que você precisa saber

### Propriedade e responsabilidade pelos outputs do Copilot

Em todos os planos do GitHub Copilot, os termos do GitHub seguem dois princípios fundamentais:

1. **Você mantém a propriedade do seu código e das sugestões que aceita**: o GitHub **não** reivindica a propriedade das sugestões do Copilot nem do código resultante em seus repositórios. O output gerado em resposta aos seus prompts e incorporado ao seu projeto pertence a você (sujeito aos GitHub Generative AI Services Terms aplicáveis, aos Microsoft Product Terms quando a compra é feita pela Microsoft ou à Seção J dos GitHub Terms of Service para planos individuais).
2. **Você continua responsável pelo que entrega**: como os outputs generativos são probabilísticos e você é proprietário da base de código final, **você continua totalmente responsável** por verificar a correção, a segurança, a compatibilidade de licenças e a conformidade do código com os requisitos do projeto antes de fazer merge ou distribuir o software.

### Proteções contratuais e Copilot Copyright Commitment

De acordo com o **Copilot Copyright Commitment** da Microsoft e do GitHub (parte das proteções contratuais de indenização por propriedade intelectual para serviços comerciais do Copilot):

- **O que cobre**: se um terceiro processar um cliente comercial elegível por violação de direitos autorais (ou de propriedade intelectual coberta) com base no uso do GitHub Copilot ou do output que ele gera, o GitHub/Microsoft defende o cliente e cobre sentenças desfavoráveis ou acordos resultantes, conforme os termos comerciais aplicáveis.
- **Quem é elegível**: a proteção se aplica a **planos comerciais e empresariais pagos** (como **Copilot Business** e **Copilot Enterprise**) regidos por termos comerciais de IA generativa ou de produto. Ela **não** cobre planos gratuitos (como Copilot Free) nem o uso pessoal não gerenciado fora dos termos comerciais.
- **Mitigações obrigatórias (as proteções devem permanecer ativadas)**: para continuar elegível à indenização por propriedade intelectual, os clientes **não devem desativar os filtros de segurança integrados nem as mitigações obrigatórias**. Especificamente, devem manter ativado o filtro **Suggestions matching public code** (`Block`), respeitar os filtros de conteúdo e **não solicitar intencionalmente que o Copilot reproduza obras de terceiros protegidas por direitos autorais ou que infrinjam direitos**, nem fornecer inputs que não tenham direito de usar.

### Limitações práticas dos outputs e salvaguardas jurídicas

Mesmo com a proteção contratual de propriedade intelectual nos planos comerciais, as equipes de engenharia precisam entender os limites práticos dos outputs:

- **Não há garantia de originalidade para trechos curtos**: expressões idiomáticas padrão (como um loop `for` de 5 linhas ou um comparador de ordenação padrão) aparecem naturalmente, de forma idêntica, em milhares de projetos; o filtro de duplicação de aproximadamente 150 caracteres busca correspondências substanciais, literais ou quase literais, e não expressões triviais.
- **Superfícies sem filtragem ou bloqueio desativado**: se uma organização mudar `Suggestions matching public code` para `Allow` ou usar uma superfície/ferramenta que não aplique o modo `Block`, os desenvolvedores devem inspecionar as citações de `[Public Code References]` e verificar a compatibilidade das licenças (por exemplo, GPL vs MIT/Apache) antes de aceitar os blocos correspondentes.
- **A legislação de direitos autorais varia conforme a jurisdição**: embora o GitHub não reivindique direitos sobre seus outputs, textos gerados puramente por IA sem autoria humana suficiente podem estar sujeitos a particularidades jurisdicionais quanto ao registro de direitos autorais; o projeto de engenharia, a edição e a curadoria feitas por pessoas continuam sendo fundamentais.

| Tópico | Business / Enterprise comercial | Free / Pro individual | Requisito operacional |
| --- | --- | --- | --- |
| O GitHub é proprietário do output do Copilot? | Não; o cliente é proprietário de "Your Code" | Não; o usuário é proprietário de "Your Code" | O usuário/a organização continua responsável pela revisão e pelo QA |
| Copilot Copyright Commitment / indenização por propriedade intelectual | Coberto pelos termos comerciais | Não coberto pela indenização empresarial comercial | Contratar pelo acordo comercial Business/Enterprise |
| Filtro de correspondência com código público (`Block`) | Mitigação obrigatória para indenização | Configurável pelo usuário (recomenda-se `Block` para trabalho proprietário) | Manter definido como `Block` na política da empresa/organização |
| Infração intencional / inputs de má-fé | Excluídos da proteção | Proibidos pela Acceptable Use / pelos Terms | Orientar os desenvolvedores a nunca solicitar código protegido por direitos autorais de forma literal |

## Como funciona na prática

Garanta que sua organização mantenha a proteção contratual integral e registros claros de propriedade com quatro medidas concretas de governança:

1. **Defina `Suggestions matching public code` como `Blocked` no nível empresarial**: abra **Enterprise > AI controls > Copilot > Policies** e selecione **Disabled** (isso significa que a correspondência com código público é bloqueada e não pode ser permitida por organizações individuais). Isso garante que a mitigação obrigatória permaneça ativa para todas as licenças.
2. **Mantenha os filtros de segurança e de conteúdo intactos**: não tente contornar filtros de proxy ou de toxicidade, nem ative wrappers de terceiros não aprovados que encaminhem prompts para fora das proteções gerenciadas do Copilot pelo GitHub.
3. **Oriente os desenvolvedores sobre prompts aceitáveis**: documente nas diretrizes internas de engenharia que os engenheiros nunca devem colar código proprietário de terceiros que não estejam licenciados para usar nem pedir ao Copilot para "reproduzir a biblioteca X literalmente".
4. **Verifique a exposição a licenças ao testar `Allow` em ambientes isolados de open source**: se uma organização separada de laboratório open source usar intencionalmente o modo `Allow`, exija que os engenheiros inspecionem os logs de `[Public Code References]` e confirmem a compatibilidade das licenças antes de fazer commit dos blocos sugeridos.

Documente esses quatro controles no memorando de aprovação jurídica e de segurança, citando o link exato dos termos aplicáveis (`GitHub Generative AI Services Terms` ou `Microsoft Product Terms`, conforme o canal de cobrança) junto ao snapshot de auditoria da política empresarial (`action:copilot`).

### Diagnóstico guiado: separar a titularidade da saída da responsabilidade pela revisão

A equipe deve fazer duas afirmações quando o Copilot contribui para uma alteração: quem é titular do código aceito segundo os termos aplicáveis e quem responde por verificá-lo antes da entrega. A titularidade da saída e a responsabilidade do desenvolvedor são princípios distintos. A afirmação de que o usuário é titular da saída não demonstra que o código está correto, seguro, compatível com a licença do projeto ou pronto para a entrega. A revisão não transfere a titularidade para a ferramenta.

Em uma dúvida sobre plano comercial, verifique o plano e os termos aplicáveis antes de invocar o Copyright Commitment. Confirme se a mitigação exigida de correspondência com código público e as outras salvaguardas indicadas continuam habilitadas; encaminhe a interpretação jurídica ao consultor designado da organização. Não prometa que o compromisso cobre todas as saídas, planos, jurisdições ou disputas. Mantenha o registro operacional factual: tipo de plano, estado da política, evidências de revisão e referência aos termos. Não registre suposições como garantias contratuais.

A revisão de código pode então se concentrar no artefato. Inspecione o diff, os testes gerados, as dependências, as referências a código público quando disponíveis e as descobertas de segurança. Peça à pessoa autora que explique o comportamento não coberto por testes. Se a equipe experimentar deliberadamente com Allow em um ambiente de testes de código aberto separado, mantenha essa atividade distinta do trabalho com código proprietário e siga o processo de revisão de licenças correspondente. Isso conecta os controles contratuais às verificações humanas de engenharia sem tratar uns como substitutos dos outros.

:::predict Evidência: um assento comercial está com o filtro de código público bloqueado, mas o diff não tem teste para uma ramificação de autorização e a pessoa autora diz que a empresa é titular do código, então ele está pronto. Qual conclusão é sustentada?
A evidência da política aborda uma mitigação indicada, mas não demonstra correção nem prontidão. Revise o comportamento de autorização e os testes antes de fazer o merge. A titularidade e as proteções contratuais não substituem a responsabilidade do desenvolvedor de verificar o código.
:::

:::warning Erros comuns
- **Definir `Suggestions matching public code` como `Allow` em uma organização comercial Business/Enterprise e presumir que a indenização por propriedade intelectual continua valendo sem condições**: desativar a filtragem obrigatória de código público invalida uma condição essencial do Copilot Copyright Commitment.
- **Usar licenças Copilot Free ou Pro pessoais para trabalho em produtos comerciais**: os planos gratuitos e de consumo não oferecem controles administrativos empresariais nem indenização contratual comercial por propriedade intelectual.
- **Achar que o GitHub é proprietário do código gerado pelo Copilot**: o GitHub renuncia expressamente à propriedade das sugestões geradas; a responsabilidade por testar, verificar licenças e distribuir o código é do cliente.
- **Supor que o Copilot Copyright Commitment cobre infrações intencionais**: solicitar ao Copilot que copie uma base de código específica protegida por direitos autorais ou fornecer inputs sem licença desqualifica o cliente para a proteção.
- **Ignorar as citações de licenças em superfícies com `Allow` ativo**: aceitar correspondências sinalizadas de GPL-3.0 em um repositório proprietário de código fechado cria contaminação de licença evitável.
:::

:::exam-lens Foco do exame
- Saiba que **os clientes mantêm a propriedade** do código gerado pelo Copilot e a **responsabilidade integral** por validá-lo, testá-lo e distribuí-lo.
- Entenda o **Copilot Copyright Commitment** e as proteções contratuais de propriedade intelectual: aplicam-se aos níveis comerciais pagos (**Copilot Business** e **Copilot Enterprise**), não aos planos gratuitos/de consumo, e exigem que as **mitigações de segurança integradas** permaneçam ativadas, especialmente o bloqueio de sugestões que correspondam a código público, sem uso intencional indevido.
- Identifique quais termos regem os planos (`GitHub Generative AI Services Terms`, `Microsoft Product Terms` e a `Seção J` dos GitHub Terms of Service).
:::

## Resumo

- O GitHub não reivindica a propriedade das sugestões do Copilot nem do código resultante; desenvolvedores e organizações continuam responsáveis por cada linha entregue.
- Os planos comerciais (Copilot Business e Enterprise) incluem proteção contratual de propriedade intelectual pelo Copilot Copyright Commitment, desde que as proteções obrigatórias permaneçam ativas.
- Manter a correspondência com código público definida como `Block` e evitar infrações intencionais são condições essenciais para a cobertura de indenização.
- Sempre combine proteções contratuais com controles técnicos: exclusões de conteúdo, CodeQL, revisão de dependências e revisão humana por pares.
