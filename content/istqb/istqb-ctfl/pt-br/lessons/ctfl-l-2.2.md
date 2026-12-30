---
id: ctfl-l-2.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-2.2]
lang: pt-br
title: "Níveis de teste, tipos de teste, teste de confirmação e teste de regressão"
summary: "Diferencie os cinco níveis de teste do CTFL v4.0.1, classifique os quatro tipos centrais de teste ao longo dos níveis e separe teste de confirmação de teste de regressão em fluxos reais de CI e lançamento."
origin: ai-draft
sources:
  - url: https://sre.google/sre-book/testing-reliability/
    title: "Testes de Confiabilidade (Google SRE Book)"
    checked: '2026-12-30'
    expect:
      - unit test
      - integration test
      - system test
      - regression
      - hermetic
  - url: https://csrc.nist.gov/glossary/term/black_box_testing
    title: "Teste Caixa-Preta (Glossário NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - black box testing
      - functional
  - url: https://csrc.nist.gov/glossary/term/white_box_testing
    title: "Teste Caixa-Branca (Glossário NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - white box testing
      - internal
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Indisponibilidade de fim de ano na PeakGear Commerce
A PeakGear Commerce atualiza seu microsserviço de reserva de estoque antes de uma promoção de inverno. Todos os testes de unidade dos desenvolvedores passam, mas durante o teste de carga a loja virtual descarta 12% dos pedidos ao se comunicar com a API externa do ERP do depósito. Gerentes confusos perguntam por que "os testes passaram" se o contrato da API externa quebrou, se teste de desempenho pertence ao nível de unidade ou de sistema, e por que a equipe continua reexecutando verificações antigas de checkout após corrigir apenas uma linha do código de reserva. Separar **níveis de teste**, **tipos de teste**, **teste de confirmação** e **teste de regressão** traz clareza imediata.
:::

## Os cinco níveis de teste do CTFL v4.0.1

**Níveis de teste** são grupos de atividades de teste organizados e gerenciados em conjunto. Cada nível opera como uma fase ou camada coesa com atributos distintos para que as equipes evitem lacunas ou sobreposição improdutiva: **objeto de teste, objetivos de teste, base de teste, defeitos/falhas típicos e abordagem/responsabilidades**. Observe que os níveis de teste frequentemente se **sobrepõem no tempo** (por exemplo, testes de componente e planejamento de testes de aceite costumam ocorrer em paralelo nas sprints Ágeis).

De forma relevante, o **CTFL v4.0.1 define cinco níveis de teste distintos** (dividindo explicitamente o teste de integração em integração de componentes e integração de sistemas):

| Nível de teste | Objeto de teste | Foco / objetivo principal | Base de teste típica | Responsável típico |
|---|---|---|---|---|
| **1. Teste de componente** *(teste de unidade)* | Módulos, classes ou funções individuais isoladamente | Verificar lógica interna, cálculos e tratamento de erros; capturar defeitos cedo | Design detalhado, código, especificações de componente, modelos de dados | Desenvolvedores (geralmente com frameworks de unidade e *harnesses*) |
| **2. Teste de integração de componentes** *(integração de unidade)* | Interfaces e interações entre componentes internos | Encontrar incompatibilidades de interface, bugs de formato de dados e falhas de ordem de chamada usando estratégias top-down, bottom-up ou big-bang | Design de software/sistema, diagramas de sequência, contratos internos de API | Desenvolvedores (frequentemente com mocks/stubs para vizinhos) |
| **3. Teste de sistema** | O sistema ou produto completo e integrado | Validar comportamento ponta a ponta, fluxos funcionais e qualidades não funcionais em ambiente representativo | Especificações de sistema, histórias de usuário, análise de risco, docs de arquitetura | Equipe de teste independente ou QA integrado (pode simular subsistemas externos) |
| **4. Teste de integração de sistemas** | Interfaces entre o sistema em teste e sistemas/serviços **externos** | Verificar troca real de dados entre sistemas, autenticação, retentativas e timeouts com ERPs terceiros, gateways de pagamento ou APIs parceiras | Especificações de interface, esquemas OpenAPI/mensagens, SLAs, protocolos de rede | Equipe de teste / especialistas de integração em ambiente similar à produção |
| **5. Teste de aceite** | Sistema completo visto sob a ótica de negócio, usuário ou operação | Validação e prontidão para implantação; gerar confiança das partes interessadas de que as necessidades foram atendidas | Processos de negócio, necessidades dos usuários, contratos, regulamentações, procedimentos operacionais | Usuários finais, *product owners*, operações, clientes, reguladores |

### Subformas do teste de aceite

O CTFL v4.0.1 destaca seis formas comuns de teste de aceite, dependendo de quem valida a prontidão:

- **Teste de aceite do usuário (UAT)**: Usuários reais ou representativos de negócio verificam se os fluxos diários atendem às necessidades operacionais.
- **Teste de aceite operacional (OAT)**: Equipes de operações/SRE validam backups, recuperação de desastres, failover, alertas de monitoramento, rotinas de manutenção e patches de segurança.
- **Teste de aceite contratual**: Confirma se as entregas cumprem critérios de aceite explícitos registrados em contrato com fabricante ou cliente.
- **Teste de aceite regulatório**: Demonstra conformidade com normas legais, setoriais ou de segurança (por exemplo, HIPAA, PCI DSS, regras de aviação).
- **Teste alfa**: Conduzido por usuários atuais/potenciais ou por um grupo independente nas instalações da **organização desenvolvedora** antes da liberação ampla.
- **Teste beta**: Conduzido por clientes ou usuários externos em seus **próprios locais**, sob condições reais de uso.

:::exam-lens Integração de componentes versus integração de sistemas
Observe a **fronteira** no enunciado da questão. Testar chamadas entre duas classes internas da PeakGear (`OrderService` -> `DiscountCalculator`) é **teste de integração de componentes**. Testar chamadas entre a plataforma de comércio completa da PeakGear e um ERP de depósito ou processador de pagamentos **externo** é **teste de integração de sistemas**.
:::

## Os quatro tipos centrais de teste (e como atravessam os níveis)

Enquanto os **níveis de teste** definem *onde e em qual escopo* você testa, os **tipos de teste** agrupam atividades de teste voltadas a **características específicas de qualidade**. A maioria dos tipos de teste pode ser aplicada em **qualquer nível de teste** (embora alguns se destaquem mais em níveis específicos, como usabilidade nos níveis de sistema e aceite).

O CTFL v4.0.1 aborda quatro tipos centrais de teste:

1. **Teste funcional**: Avalia *o que* o software deve fazer. Seus objetivos centrais verificam **completude funcional**, **correção funcional** e **adequação funcional** (por exemplo, confirmar que a PeakGear calcula impostos corretamente em cada estado e bloqueia quantidades negativas).
2. **Teste não funcional**: Avalia *quão bem* o software se comporta sob condições realistas, em vez de apenas verificar se um recurso existe. Exemplos incluem eficiência de desempenho, confiabilidade, segurança, usabilidade, compatibilidade, manutenibilidade e portabilidade (frequentemente mapeados às características de qualidade da ISO/IEC 25010). A verificação da PeakGear para suportar 5.000 compradores simultâneos no feriado é teste não funcional.
3. **Teste caixa-preta**: Teste baseado em especificação que deriva testes a partir de **documentação externa** (requisitos, histórias de usuário, especificações de API, fluxos de usuário) **sem inspecionar a estrutura interna ou o código-fonte**. Refatorações internas não alteram as expectativas caixa-preta enquanto os contratos externos permanecerem iguais.
4. **Teste caixa-branca**: Teste baseado em estrutura que deriva testes a partir de **detalhes internos de implementação**, como ramificações de código-fonte, grafos de fluxo de controle, esquemas de banco de dados ou arquitetura do sistema. Medir se os testes de unidade cobrem toda ramificação `if/else` de `DiscountCalculator` é teste caixa-branca.

### Combinando níveis e tipos em uma matriz 2D

Às vezes estudantes tratam equivocadamente tipos de teste e níveis de teste como mutuamente exclusivos. Na prática, eles formam uma **grade**:

| Nível de teste | Exemplo funcional | Exemplo não funcional | Exemplo caixa-preta | Exemplo caixa-branca |
|---|---|---|---|---|
| **Componente** | Calculadora de imposto retorna 8% para um CEP de exemplo | Microbenchmark verifica se o laço executa abaixo de 1 ms | Valores limite extraídos da docstring da função | Alcançar 100% de cobertura de ramificação na lógica de impostos |
| **Sistema** | Comprador conclui checkout com cartão salvo | Teste de carga sustenta 5.000 RPS com p95 abaixo de 300 ms | Cenário de checkout ponta a ponta a partir da história | Verificar nos logs que o caminho do circuit breaker de retentativa foi acionado |
| **Aceite** | Gerente de depósito aprova fluxo de devolução em lote | Auditoria de acessibilidade com leitor de tela atende WCAG | Checklist de fluxo de negócio executado por usuários no UAT | Raramente usado; costuma focar no valor externo |

:::predict Um desenvolvedor inspeciona os blocos `catch` de uma função interna de retentativa de pagamento e escreve testes especificamente para acionar cada ramificação de tratamento de erro, garantindo que a latência fique abaixo de 50 ms no timeout. Quais níveis e tipos de teste se aplicam?
**Teste de componente** (função única isoladamente). Combina **teste caixa-branca** (derivado da estrutura interna dos blocos `catch`) com **teste não funcional** (orçamento de latência/eficiência de desempenho) e comportamento **funcional** de tratamento de erros.
:::

## Teste de confirmação versus teste de regressão

Sempre que uma alteração de código chega (para corrigir um defeito ou adicionar um recurso), duas verificações distintas relacionadas a mudanças protegem a qualidade do lançamento:

| Dimensão | Teste de confirmação *(reteste)* | Teste de regressão |
|---|---|---|
| **Propósito central** | Confirmar que o **defeito original foi realmente corrigido** | Verificar se a mudança **não quebrou partes inalteradas** do software ou sistemas conectados |
| **Quais testes rodam** | O(s) teste(s) exato(s) que anteriormente **falharam** (mais novos testes que reproduzem o bug) | Testes que anteriormente **passavam**, cobrindo áreas afetadas, dependências compartilhadas e fluxos críticos |
| **Escopo** | Estreito, direcionado ao defeito específico resolvido | Mais amplo, abrangendo o componente alterado, módulos vizinhos e às vezes sistemas externos conectados |
| **Quando a automação ajuda** | Útil se o bug se reproduz em um script automatizado, embora frequentemente seja executado manualmente uma vez para confirmação | **Candidato ideal para automação**: suítes executam repetidamente e crescem continuamente entre releases |
| **Papel da análise de impacto** | Em geral não é necessária (o defeito alvo já é conhecido) | Crítico para escolher o subconjunto certo quando rodar toda a suíte em cada commit fica lento demais |

Na PeakGear Commerce, corrigir o pedido de reserva descartado pelo ERP aciona **ambos**:
1. **Teste de confirmação**: reexecutar exatamente o cenário de timeout do ERP que descartava 12% dos pedidos e confirmar que nenhum pedido desaparece.
2. **Teste de regressão**: executar a suíte automatizada mais ampla cobrindo totais do carrinho, acúmulo de promoções, captura de pagamento, recibos por e-mail e reposição de estoque para garantir que o ajuste de retentativa não gerou reservas duplicadas nem deixou o checkout lento.

:::warning Lembre-se do Princípio 5 com suítes de regressão em crescimento
Suítes de regressão expandem-se naturalmente a cada lançamento, de modo que executar todo teste manualmente rapidamente fica inviável. Automatize testes de regressão estáveis e de alto valor dentro do CI/CD (especialmente em DevOps) e use **análise de impacto** aliada à priorização por risco para concentrar execuções mais profundas onde mudanças recentes carregam raio real de impacto.
:::

:::exam-lens Atenção à palavra "reteste"
O CTFL usa **teste de confirmação** (às vezes chamado informalmente de reteste) estritamente para verificar se a *correção de um defeito conhecido funcionou*. Verificar se *outros recursos ainda funcionam* após essa correção é sempre **teste de regressão**. Se uma questão descrever a reexecução de uma suíte após uma atualização de ambiente ou sistema operacional para verificar efeitos colaterais, trata-se de **teste de regressão** (e parte do teste de manutenção, abordado na próxima lição).
:::

## Mantendo níveis, tipos e testes de mudança alinhados

Terminologia clara resolve a confusão da PeakGear imediatamente: testes de unidade mantêm foco em lógica rápida e isolada (com alta precisão caixa-branca), testes de integração de sistemas protegem explicitamente o contrato externo do ERP, testes não funcionais de carga medem a capacidade do pico de vendas, testes de aceite confirmam prontidão operacional real e pipelines de CI executam suítes de confirmação e regressão automaticamente a cada correção.
