---
id: ctfl-l-1.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-1.1]
lang: pt-br
title: "O que o teste abrange: objetivos, verificação, validação e depuração"
summary: "Defina o teste de software além da execução de testes, mapeie os nove objetivos típicos de teste ao contexto do projeto, diferencie verificação de validação e separe teste de depuração."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Visão geral da Certified Tester Foundation Level (CTFL) v4.0 (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Fundamentals of Testing
      - Business Outcomes
  - url: https://csrc.nist.gov/glossary/term/verification
    title: "Verificação (Glossário NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - verification
      - confirmation
  - url: https://csrc.nist.gov/glossary/term/validation
    title: "Validação (Glossário NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - validation
      - confirmation
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Incidente de promoção no checkout da Northwind Shop
Duas horas após a Northwind Shop publicar uma atualização sazonal de checkout, o suporte recebe 140 chamados de clientes cujo cupom de 15% desaparece sempre que eles alteram a modalidade de frete. A engenharia insiste que o código passou em todas as asserções automatizadas no pipeline de pull request, enquanto a pessoa gerente de produto observa que ninguém revisou a especificação revisada de acúmulo de promoções antes do início do desenvolvimento. Antes que alguém comece a alterar o código em produção, a equipe precisa de um vocabulário compartilhado sobre o que o teste deveria ter capturado, o que a depuração fará em seguida e qual decisão as partes interessadas realmente precisam tomar.
:::

## Mais do que clicar em botões ou rodar asserções

Muitas equipes tratam o teste de software como um sinônimo tardio de executar o aplicativo e conferir avisos de aprovação ou falha. Esse equívoco reduz o teste à **execução de teste**, deixando de fora planejamento, monitoramento, análise, modelagem, implementação, conclusão e verificações sem execução, como revisões de requisitos e análise estática de código. Na terminologia do ISTQB Foundation Level, o teste de software é um conjunto coordenado de atividades voltado a descobrir defeitos e avaliar a qualidade de produtos de trabalho de software. Qualquer produto de trabalho avaliado em um dado momento, seja uma história de usuário, um esquema OpenAPI, um script de migração de banco de dados ou um serviço de checkout implantado, é chamado de **objeto de teste**.

O teste assume duas grandes formas. O **teste dinâmico** executa o código em um ambiente de tempo de execução, fornecendo entradas e comparando saídas observadas com resultados esperados por meio de técnicas de teste estruturadas. O **teste estático** examina produtos de trabalho sem executá-los: as equipes realizam revisões estruturadas de especificações de arquitetura ou executam ferramentas de análise estática sobre o código-fonte para apontar falhas antes mesmo de o binário compilar. Como o teste também depende de priorizar riscos, estimar esforço, agendar ambientes e comunicar o status, ele é tanto uma disciplina técnica quanto uma atividade gerenciada. Ferramentas aceleram a execução e os relatórios, mas o teste continua sendo fundamentalmente uma tarefa intelectual que exige conhecimento de domínio, raciocínio analítico, pensamento crítico e pensamento sistêmico.

### Verificação vs. validação em liberações reais

Um segundo equívoco muito comum supõe que o teste confere apenas se o software corresponde às especificações escritas. Isso abrange a **verificação**, que pergunta se o objeto de teste está em conformidade com os requisitos especificados, contratos de interface e regras de projeto. A **validação** vai além: ela avalia se o software realmente satisfaz as necessidades dos usuários e das partes interessadas em seu ambiente operacional real.

Considere o incidente de checkout da Northwind Shop. Suponha que a especificação declarasse explicitamente que selecionar frete expresso remove qualquer cupom promocional ativo, e que os engenheiros implementaram exatamente essa regra sem nenhum erro de codificação. As verificações automatizadas passaram (**a verificação teve sucesso**). Ainda assim, clientes reais abandonam o carrinho porque apagar silenciosamente um desconto causa surpresa e entra em conflito com as expectativas do marketing (**a validação falhou**). Ambas as perspectivas importam antes de uma versão ir para produção.

| Dimensão | Verificação | Validação |
|---|---|---|
| Pergunta central | O objeto de teste atende aos requisitos especificados? | O objeto de teste resolve as necessidades das partes interessadas em operação real? |
| Evidência principal | Especificações de projeto, esquemas de API, critérios de aceitação, regras regulatórias | Fluxos de usuário, testes em ambiente semelhante à produção, feedback de usabilidade, testes de aceitação |
| Modo de falha típico | O código ignora uma regra declarada (por exemplo, rejeita um formato válido de cupom) | A própria especificação é falha ou incompleta (por exemplo, apaga o desconto ao trocar o frete) |
| Momento na entrega | Revisões e verificações de componente/sistema ao longo de toda a entrega | Demonstrações antecipadas com partes interessadas, além de verificações de aceitação e prontidão operacional |

:::exam-lens Formulação de verificação versus validação
Questões da CTFL costumam descrever um sistema que segue rigorosamente um requisito mal escrito e, em seguida, perguntam qual objetivo deixou de ser atendido. Procure expressões como "atende à especificação" (verificação) versus "atende às necessidades operacionais ou às expectativas das partes interessadas" (validação).
:::

## Mapeando os nove objetivos típicos de teste

As equipes testam software por razões específicas, não apenas para se manterem ocupadas até o dia da liberação. Na CTFL v4.0.1, nove objetivos típicos de teste orientam o que uma equipe prioriza ao longo de um projeto:

1. **Avaliar produtos de trabalho**, como requisitos, histórias de usuário, diagramas de arquitetura e código-fonte, antes mesmo de a execução começar.
2. **Causar falhas e encontrar defeitos** durante execuções dinâmicas para que os problemas surjam antes de chegarem aos clientes.
3. **Garantir a cobertura exigida** de um objeto de teste, como cobrir todas as regras de elegibilidade de desconto ou ramos específicos do código-fonte.
4. **Reduzir o nível de risco** de qualidade inadequada do software em fluxos críticos como captura de pagamento ou cálculo de impostos.
5. **Verificar se os requisitos especificados foram cumpridos** por meio de verificações rastreáveis em relação às especificações funcionais e não funcionais.
6. **Verificar a conformidade** com obrigações contratuais, legais e regulatórias, como o tratamento de pagamentos sob PCI DSS ou padrões de acessibilidade.
7. **Fornecer informações às partes interessadas** para que lideranças de produto, engenharia e operações tomem decisões de liberação (go/no-go) baseadas em evidências.
8. **Construir confiança** na qualidade do objeto de teste quando os testes executam de forma confiável nos principais cenários sem revelar problemas graves.
9. **Validar a completude e a adequação ao propósito** para que o produto se comporte conforme as partes interessadas esperam no uso real.

Observe como o **contexto altera a ordem de prioridade** entre esses objetivos. Durante a atualização ágil de um painel administrativo interno, verificar a conclusão do fluxo principal e oferecer retorno rápido sobre riscos pode dominar. Durante a migração de um livro-razão bancário, verificação de conformidade, cobertura respaldada por rastreabilidade e confiança das partes interessadas assumem o centro das atenções. O ciclo de vida de desenvolvimento de software (SDLC) escolhido, o nível de teste, o perfil de risco do produto, a estrutura corporativa, a pressão competitiva e os prazos de lançamento moldam quais objetivos têm o maior peso.

:::predict Uma API de agendamento médico passa em 98% das verificações funcionais, e o departamento jurídico solicita evidências de auditoria provando que os indicadores de consentimento do paciente não podem ser contornados. Quais dois objetivos de teste estão conduzindo essa solicitação?
**Verificar a conformidade com requisitos legais/regulatórios** e **fornecer informações às partes interessadas** (além de reduzir o risco de qualidade inadequada). Mesmo quando o comportamento funcional parece saudável, exigências regulatórias transformam as evidências de conformidade em um bloqueio de liberação.
:::

## Separando teste de depuração

Em equipes de engenharia atarefadas, é comum ouvir "estou testando o bug" quando a pessoa na verdade está conectando um depurador e percorrendo quadros de pilha. Teste e depuração são atividades distintas, com objetivos diferentes, habilidades próprias e, frequentemente, responsáveis distintos.

Quando o **teste dinâmico** executa, seu papel é acionar uma falha causada por um defeito subjacente e registrar evidências claras e observáveis (entradas, ambiente, resultado esperado versus resultado obtido). Uma vez observada a falha, a **depuração** entra em cena como uma atividade de desenvolvimento voltada a localizar, analisar e remover o defeito. A sequência típica de depuração dinâmica possui três etapas:

1. **Reprodução da falha**: recriar as condições exatas que fizeram o cupom promocional desaparecer.
2. **Diagnóstico**: inspecionar logs, rastreamentos e caminhos de código para isolar o defeito (por exemplo, um reset de estado no React disparado quando o seletor de modalidade de frete altera o estado do carrinho).
3. **Correção do defeito**: atualizar a implementação para que mudanças de modalidade de frete preservem os cupons elegíveis.

Quando o **teste estático** descobre um defeito diretamente, como uma verificação de nulo ausente apontada por um linter ou uma frase ambígua identificada em uma revisão de especificação, **a reprodução e o diagnóstico são desnecessários**. O defeito já está visível no produto de trabalho, de modo que a depuração se concentra diretamente em removê-lo.

Depois que a correção é aplicada, o teste recomeça em duas formas focalizadas. Primeiro, o **teste de confirmação** executa novamente o teste que falhou anteriormente (idealmente pela mesma pessoa que executou o teste original) para confirmar que o defeito foi genuinamente resolvido. Segundo, o **teste de regressão** verifica partes não afetadas do sistema, como cálculo de impostos, resgate de vale-presente e e-mails de confirmação de pedido, para garantir que a correção não introduziu efeitos colaterais indesejados em outros pontos.

| Atividade | Gatilho principal | Objetivo central | Responsável típico | Próximo passo após a conclusão |
|---|---|---|---|---|
| Teste dinâmico | Casos de teste / charters em software em execução | Acionar falhas e avaliar a qualidade | Testador ou desenvolvedor | Relatar falha para depuração ou atualizar status da liberação |
| Teste estático | Produto de trabalho em revisão ou análise | Encontrar defeitos diretamente sem executar código | Revisores / desenvolvedores / ferramentas estáticas | Remover defeito diretamente (sem necessidade de reprodução) |
| Depuração | Falha relatada pelo teste dinâmico (ou achado estático direto) | Reproduzir, diagnosticar e corrigir o defeito | Desenvolvedor | Entregar compilação atualizada para teste de confirmação |
| Teste de confirmação | Defeito corrigido entregue em nova compilação | Verificar que a falha original não ocorre mais | Mesmo testador que encontrou o problema (preferencial) | Encerrar defeito e acionar verificações de regressão |
| Teste de regressão | Correção ou mudança em qualquer parte do sistema | Detectar efeitos colaterais indesejados em áreas inalteradas | Suíte automatizada / testador | Relatar prontidão para liberação ou novos defeitos |

:::warning Não misture teste de confirmação com depuração
Um desenvolvedor percorrendo uma correção local na IDE está fazendo depuração, não um teste de confirmação independente. Até que o cenário que falhou originalmente seja executado novamente na compilação integrada (e as verificações de regressão cubram o comportamento vizinho), o defeito não deve ser marcado como resolvido para liberação.
:::

## Laboratório interativo: triagem da falha no checkout

Percorra o incidente da Northwind Shop abaixo para separar objetivos de teste, achados estáticos versus dinâmicos, depuração e verificação pós-correção.

```oca-lab
{
  "id": "ctfl-l-1-1-triage",
  "type": "branch",
  "title": "Falha de cupom no checkout: triagem entre teste e depuração",
  "prompt": "Um cupom promocional desaparece sempre que a modalidade de frete muda na Northwind Shop. Escolha a ação correta em cada etapa.",
  "trademark": "ISTQB é uma marca registrada do International Software Testing Qualifications Board. A OpenCert Academy é independente e não é afiliada nem endossada pelo ISTQB.",
  "start": "s1",
  "nodes": {
    "s1": {
      "prompt": "Chamados de suporte relatam que o cupom de 15% desaparece ao trocar de frete padrão para expresso. O código passou nos testes unitários de CI. Qual é o primeiro passo para sair do chamado e partir para a ação de engenharia?",
      "choices": [
        {
          "label": "Declarar o problema como falha dos testes porque os unitários passaram e enviar um hotfix diretamente",
          "verdict": "avoid",
          "outcome": "Pula o diagnóstico e arrisca novas interrupções",
          "explain": "Testes unitários aprovados apenas reduzem o risco; não provam que não existem defeitos. Publicar um hotfix sem verificação, sem reproduzir nem diagnosticar a falha, arrisca quebrar a lógica de impostos ou pagamentos."
        },
        {
          "label": "Reproduzir a falha com as entradas exatas do carrinho e a troca de frete e, em seguida, diagnosticar a mutação de estado durante a depuração",
          "next": "s2",
          "verdict": "best",
          "outcome": "Fronteira clara entre falha observada e depuração",
          "explain": "O teste dinâmico expõe a falha; a depuração então a reproduz, localiza o defeito subjacente no código ou no gerenciamento de estado e implementa uma correção direcionada."
        },
        {
          "label": "Remover o requisito do recurso de cupom da especificação para que os testes existentes continuem verdes",
          "verdict": "avoid",
          "outcome": "Sacrifica a validação por burocracia",
          "explain": "Enfraquecer requisitos para combinar com um comportamento defeituoso oculta uma necessidade real das partes interessadas. Isso deixa uma verificação verde enquanto garante que a validação falhe."
        }
      ]
    },
    "s2": {
      "prompt": "Durante o diagnóstico, os engenheiros também encontram uma frase ambígua na especificação do PR que diz 'recalcular descontos ao atualizar o carrinho' sem esclarecer a persistência do cupom. Que tipo de achado é esse?",
      "choices": [
        {
          "label": "Uma falha dinâmica em tempo de execução que precisa de reprodução em homologação",
          "verdict": "avoid",
          "outcome": "Confunde defeitos estáticos em produtos de trabalho com falhas dinâmicas",
          "explain": "Uma frase ambígua em uma especificação é um defeito encontrado em um produto de trabalho estático. Não é preciso executar o software nem reproduzir uma falha em tempo de execução para esclarecê-la e corrigi-la."
        },
        {
          "label": "Um defeito identificado em um produto de trabalho estático que pode ser removido diretamente sem reprodução",
          "next": "s3",
          "verdict": "best",
          "outcome": "Tratamento correto de teste estático",
          "explain": "O teste estático identifica defeitos diretamente em documentos ou código-fonte, de modo que a depuração remove a ambiguidade imediatamente sem precisar de uma etapa de reprodução em tempo de execução."
        }
      ]
    },
    "s3": {
      "prompt": "O desenvolvedor envia uma correção preservando cupons válidos durante atualizações de frete. Qual par de testes deve ser executado antes de a Northwind implantar o patch?",
      "choices": [
        {
          "label": "Apenas o desenvolvedor percorrendo a linha alterada localmente em um depurador",
          "verdict": "avoid",
          "outcome": "Para na depuração sem confirmação independente",
          "explain": "A inspeção local no depurador confirma a intenção do desenvolvedor, não a prontidão para liberação. Ela ignora tanto o teste de confirmação formal na compilação quanto a verificação de regressão de caminhos relacionados do checkout."
        },
        {
          "label": "Teste de confirmação do cenário original que falhou com o cupom (de preferência pelo mesmo testador), além de teste de regressão de impostos, totais de frete e vales-presente",
          "verdict": "best",
          "outcome": "Ciclo completo de teste pós-correção",
          "explain": "O teste de confirmação verifica que o defeito original foi eliminado, enquanto o teste de regressão confere se a alteração no estado do carrinho não quebrou cálculos vizinhos do checkout."
        }
      ]
    }
  }
}
```

## Aplicando essa fronteira na sua própria equipe de entrega

Antes de iniciar os testes de um sprint ou de uma liberação, registre explicitamente os dois ou três principais objetivos de teste no plano de teste ou nas notas de início da história. Combine verificações dinâmicas em compilações em execução com verificações estáticas em especificações e pull requests, e mantenha uma regra clara de passagem de bastão: testadores e verificações automatizadas fornecem evidências reproduzíveis de falhas, desenvolvedores depuram para localizar e remover os defeitos raiz, e suítes de confirmação e regressão validam a compilação resultante antes da aprovação da liberação.
