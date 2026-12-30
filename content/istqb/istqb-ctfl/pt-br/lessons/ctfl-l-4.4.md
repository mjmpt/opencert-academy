---
id: ctfl-l-4.4
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.4]
lang: pt-br
title: "Técnicas de teste baseadas na experiência: suposição de erro, teste exploratório e checklists"
summary: "Diferencie suposição de erro e ataques de falhas, conduza testes exploratórios estruturados baseados em sessão usando cartas de teste e debriefings, e crie checklists concisos e de alto valor que complementam os testes formais de caixa-preta e caixa-branca."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Visão geral do Certified Tester Foundation Level (CTFL) v4.0 (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Test Analysis
  - url: https://csrc.nist.gov/glossary/term/defect
    title: "Termo de glossário: defeito (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - defect
  - url: https://csrc.nist.gov/glossary/term/penetration_testing
    title: "Termo de glossário: teste de penetração (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - penetration testing
      - security
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief O defeito que nenhuma especificação mencionou
Uma ferramenta de upload de documentos passa em todas as partições de equivalência, valores limite e testes unitários de ramo. Minutos após o lançamento beta, um engenheiro de QA experiente arrasta um PDF de zero bytes chamado `Q4 report (final)%.pdf` para o uploader, perde o Wi-Fi no meio da operação e se reconecta. A barra de progresso congela permanentemente em 99% e bloqueia a pasta de rascunhos do usuário. Especificações formais raramente listam redes móveis instáveis ou nomes de arquivo com caracteres codificados em porcentagem; as técnicas baseadas na experiência capturam esses casos de forma deliberada.
:::

## Visão geral das técnicas baseadas na experiência

As **técnicas de teste baseadas na experiência** aproveitam o conhecimento de domínio do testador, sua intuição, seu histórico de defeitos e suas habilidades investigativas para projetar e executar testes. Elas não substituem técnicas de caixa-preta ou de caixa-branca; elas as **complementam** ao expor modos de falha inesperados que modelos sistemáticos e verificações de estrutura de código deixam passar.

| Técnica | Mecanismo central | Nível de estrutura | Principal ponto forte | Principal limitação |
|---|---|---|---|---|
| **Suposição de erro** | Antecipar equívocos prováveis e construir **ataques de falhas** direcionados | Baixo (ou guiado por listas via taxonomias de falhas) | Atinge rapidamente armadilhas clássicas de programação e clusters recorrentes de defeitos | Fortemente ligada à memória pessoal de falhas anteriores |
| **Teste exploratório** | Projetar, executar e avaliar testes **simultaneamente** enquanto aprende | Baixo a moderado (maior quando **baseado em sessão** com cartas de teste) | Ideal diante de especificações escassas, mudanças rápidas ou prazos apertados | Mais difícil de reproduzir de forma idêntica; depende da habilidade do testador |
| **Teste baseado em checklist** | Percorrer uma lista curada de condições ou perguntas de teste baseadas na experiência | Moderado | Diretrizes repetíveis sem scripts detalhados e lentos | Risco de desatualização, inchaço ou profundidade inconsistente se for vaga demais |

## Suposição de erro e ataques de falhas (FL-4.4.1)

A **suposição de erro** antecipa onde erros, defeitos e falhas têm maior probabilidade de aparecer com base em três fontes principais de conhecimento:

1. **Como a aplicação funcionou no passado** (áreas com regressões recorrentes ou módulos legados frágeis).
2. **Tipos de erros que desenvolvedores costumam cometer** (laços *off-by-one*, desreferência de nulos, suposições de fuso horário, verificações de autorização ausentes).
3. **Falhas observadas em aplicações semelhantes** (incidentes do setor, peculiaridades de navegadores, retentativas de webhooks de pagamento, condições de corrida em escritas concorrentes).

### Categorias comuns de ataques de falhas

O syllabus CTFL v4.0 destaca seis categorias recorrentes em que testes de suposição de erro costumam expor defeitos:

| Categoria | Exemplos clássicos para sondar |
|---|---|
| **Entrada** | Entrada válida rejeitada indevidamente, strings vazias, parâmetros obrigatórios ausentes, Unicode ou emoji inesperado, espaços no início/fim |
| **Saída** | Arredondamento decimal truncado, codificação de caracteres quebrada, formato de data de localidade incorreto, resumo em cache desatualizado |
| **Lógica** | Caso `else`/padrão ausente, condição booleana invertida, operador errado (`&&` em vez de `||`), verificação de estado ignorada |
| **Cálculo** | Divisão por zero, estouro de inteiro (*overflow*), perda de precisão em ponto flutuante (`0.1 + 0.2`), operando errado na fórmula de imposto |
| **Interfaces** | Incompatibilidade de quantidade ou tipo de parâmetro, argumentos invertidos, token de API expirado, tratamento incorreto de HTTP `429` ou timeout com retry |
| **Dados** | Valor padrão não inicializado, chave primária duplicada, chave estrangeira órfã, migração corrompida de nulo para zero |

### Suposição de erro estruturada com ataques de falhas

Os **ataques de falhas** transformam a intuição ad hoc em uma prática repetível. Os testadores criam ou adotam uma **lista escrita de erros, defeitos e falhas plausíveis** construída a partir de:

- Experiência pessoal e da equipe de testes
- Rastreadores históricos de defeitos e postmortems de incidentes em produção
- Conhecimento público de falhas comuns (por exemplo, padrões de segurança da OWASP durante testes de penetração e revisões de segurança)

Para cada entrada na lista de falhas, o testador projeta casos de teste direcionados destinados a disparar aquele erro específico ou expor a falha correspondente. Por exemplo, um ataque de falhas contra um seletor de datas testa sistematicamente 29 de fevereiro em anos bissextos e não bissextos, saltos de horário de verão e viradas de meia-noite em UTC.

:::predict Uma equipe continua enfrentando defeitos em produção causados por caches antigos do navegador após deploys. Como ela pode converter esse histórico doloroso em um ataque de falhas?
Adicione um item concreto de invalidação de cache à lista de falhas da equipe (por exemplo: *"Carregue a aplicação antes do deploy, publique uma mudança incompatível no payload da API e envie o formulário sem recarregar a página forçadamente"*). Toda release importante executa esse ataque de forma explícita, transformando lições do passado em prevenção estruturada.
:::

## Teste exploratório e teste baseado em sessão (FL-4.4.2)

No **teste exploratório**, o testador **projeta, executa e avalia testes simultaneamente** enquanto aprende ativamente como o software se comporta. Em vez de seguir scripts rígidos passo a passo, cada observação orienta o próximo experimento. Um testador pode tentar enviar um arquivo CSV grande, notar um indicador de pré-visualização lento e investigar imediatamente o cancelamento no meio do upload ou a abertura de uma segunda aba do navegador apontando para o mesmo registro.

O teste exploratório entrega valor máximo quando:

- As especificações estão **ausentes, incompletas ou mudando rapidamente**
- Os testes ocorrem sob **forte pressão de tempo**
- As equipes querem **complementar suítes formais baseadas em scripts** com investigação humana atenta

Sua eficácia depende fortemente de **testadores experientes** que combinam conhecimento de domínio com forte pensamento analítico, curiosidade e criatividade. Testadores costumam entrelaçar técnicas formais diretamente dentro das sessões exploratórias (por exemplo, identificando um campo inteiro e aplicando valores limite na hora).

### Estruturando a descoberta com o teste baseado em sessão

Explorar sem limites pode fazer o foco se perder ou deixar os stakeholders sem saber o que foi coberto. O **teste baseado em sessão** acrescenta uma estrutura leve sem sacrificar a adaptabilidade:

1. **Carta de teste (*test charter*)**: uma declaração concisa de missão que define **objetivos de teste** claros (tratados como condições de teste de alto nível).
2. **Time box**: uma duração fixa (normalmente de 45 a 90 minutos) que protege o foco ininterrupto.
3. **Folha de sessão de teste**: notas leves registrando passos explorados, itens de cobertura exercitados, dúvidas abertas, defeitos encontrados e divisão do tempo.
4. **Debriefing**: uma conversa curta após a sessão em que o testador compartilha descobertas, riscos e ideias de acompanhamento com os stakeholders (como desenvolvedores ou o product owner).

| Elemento da carta de teste | Exemplo concreto (módulo de cupom no checkout) |
|---|---|
| **Alvo / escopo** | Campo de código promocional e recálculo do subtotal do carrinho na web móvel |
| **Recursos / ferramentas** | Duas contas de teste (visitante, fidelidade), códigos expirados/válidos/acumuláveis, limitação de rede (*throttling*) |
| **Missão / objetivo** | Descobrir erros de arredondamento, falhas por envio duplo e mensagens de rejeição confusas ao aplicar ou remover códigos promocionais |
| **Time box** | 60 minutos (mais 10 minutos de debriefing com o desenvolvedor do checkout) |

O teste baseado em sessão oferece aos gerentes acompanhamento transparente de progresso enquanto mantém testadores experientes livres para investigar anomalias assim que aparecem.

:::warning Não confunda teste exploratório com cliques aleatórios
Clicar aleatoriamente não tem carta de teste, nem ciclo de aprendizado, nem anotações, nem debriefing. O **teste exploratório** eficaz é uma investigação disciplinada e orientada por hipóteses, guiada por um objetivo de teste claro e por descobertas registradas.
:::

## Teste baseado em checklist (FL-4.4.3)

No **teste baseado em checklist**, os testadores projetam, implementam e executam testes cobrindo **condições de teste extraídas de um checklist**. Checklists destilam conhecimento prático sobre o que importa para os usuários, o que costuma quebrar ou quais heurísticas de qualidade se aplicam a funcionalidades semelhantes (por exemplo, heurísticas de usabilidade ou verificações de acessibilidade).

Checklists apoiam tanto testes **funcionais** quanto **não funcionais**:

- **Checklist de validação de formulário**: *"Remover espaços em branco extras preserva entradas válidas? As mensagens de erro são acessíveis via teclado?"*
- **Checklist de segurança de release**: *"Todo endpoint autenticado retorna `403` quando acessado com o ID de recurso de outro locatário (tenant)?"*
- **Checklist de usabilidade**: *"A interface exibe passos claros de recuperação quando uma ação destrutiva falha?"*

### Regras para escrever checklists eficazes

Checklists bem construídos seguem uma disciplina editorial clara:

- **Formule os itens como perguntas diretas** que possam ser verificadas de forma independente e inequívoca (evite lembretes vagos como *"Testar segurança"*).
- **Exclua verificações automatizadas**: não desperdice a atenção humana do checklist em regras que linters de CI ou testes automatizados já garantem com confiabilidade.
- **Exclua critérios de entrada e saída**: mantenha os portões de prontidão nos planos de teste, não dentro de checklists de condições de teste.
- **Mantenha os itens concisos e atualizados**: aposente itens que deixam de capturar defeitos depois que a equipe internaliza o hábito e adicione itens referentes a defeitos recentes de alta severidade.
- **Evite o inchaço do checklist**: checklists longos demais geram fadiga e leitura superficial; divida-os por área de funcionalidade ou nível de risco.

### O compromisso entre variabilidade e repetibilidade

Quando não existem casos de teste detalhados em script, checklists oferecem orientação prática e consistência básica entre testadores. Contudo, **checklists de alto nível convidam à interpretação**: dois testadores executando o mesmo item (*"Verificar o comportamento de estado vazio"*) podem testar entradas e fluxos de usuário diferentes.

- **Vantagem**: maior variedade de exploração costuma gerar uma **cobertura geral de defeitos mais ampla** na equipe.
- **Desvantagem**: **menor repetibilidade** e menor comparabilidade idêntica passo a passo entre ciclos de release.

Se conformidade legal ou regras de auditoria exigirem execução idêntica no nível de passo todas as vezes, combine checklists com casos formais em script.

:::exam-lens Reconhecendo técnicas baseadas na experiência no CTFL v4.0 FL-4.4
- **Design, execução e avaliação simultâneos** -> **Teste exploratório**.
- **Time box + carta de teste + folha de sessão + debriefing** -> **Teste baseado em sessão**.
- **Antecipação de erros/defeitos comuns + listas curadas de falhas** -> **Suposição de erro / ataques de falhas**.
- **Perguntas diretas verificáveis, revisadas com frequência, sem itens automatizados nem critérios de entrada/saída, maior variabilidade de cobertura** -> **Teste baseado em checklist**.
- Lembre-se: **nenhuma** dessas técnicas substitui métodos de caixa-preta ou caixa-branca em contextos regulados; elas complementam abordagens formais e se destacam quando as especificações estão incompletas ou os prazos são apertados.
:::
