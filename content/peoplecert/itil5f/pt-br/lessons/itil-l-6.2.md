---
id: itil-l-6.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-6.2]
lang: pt-br
title: "Governança e capacidade de IA"
summary: "Explique a governança de IA e use a avaliação de capacidade para crescer o uso de IA com responsabilidade dentro do sistema de valor."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["AI governance does not operate in isolation", "Complexity-Ready ITIL (Version 5)", "automate work, enhance decision-making", "designing, delivering, managing, and improving"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Governança e capacidade de IA
Um banco permite que unidades de negócio adotem assistentes de IA em velocidade. Em um trimestre, uma unidade rascunha cartas a clientes sem revisão, outra alimenta dados de contratos em uma ferramenta não aprovada e uma terceira relata excelente economia de tempo que ninguém pode auditar. O diretor de risco não proíbe a IA. Em vez disso, o banco define governança de IA: casos de uso aprovados, regras de dados, responsabilidade humana, níveis de risco e evidência de capacidade por unidade. O uso de IA continua, mas agora cada unidade precisa mostrar capacidade para executar seu caso de uso com segurança antes que o escopo se amplie.
:::

## O que você precisa saber

### Governança de IA direciona e controla o uso de IA

Governança de IA é o sistema de responsabilidades, políticas, controles de risco e evidência que direciona como a IA é selecionada, implantada e monitorada em produtos e serviços. Ela conecta decisões de IA à governança organizacional para que a velocidade não ultrapasse supervisão, responsabilidade, gestão de risco e confiança. A governança classifica casos de uso por dano potencial: rascunhar um resumo interno precisa de controle mais leve do que ações que afetam clientes, dinheiro ou registros regulados. A governança de IA não opera isoladamente; ela se liga à governança de serviços existente, ao gerenciamento de fornecedores e à melhoria contínua.

Selecione opções de governança que nomeiem responsáveis, níveis de risco, regras de dados e evidência de revisão. Rejeite proibições gerais e permissões gerais igualmente.

### O modelo de capacidade de IA avalia a prontidão para escalar

O Modelo de Capacidade de IA do ITIL (ITIL AI Capability Model) ajuda uma organização a julgar onde sua capacidade de IA é forte ou fraca antes de estender o uso de IA. A avaliação observa a capacidade prática de executar IA dentro de fluxos de valor reais: liderança e responsabilidade, qualidade de dados e regras de acesso, ferramentas sob controle, pessoas qualificadas e medição de resultados e riscos. As unidades pontuam sua capacidade atual, identificam o elemento mais fraco e melhoram esse elemento antes da adoção mais ampla. A avaliação de capacidade transforma a conversa sobre maturidade em um plano sequenciado de investimento.

Use linguagem de capacidade quando um cenário pergunta o que corrigir antes de escalar a IA. O elemento avaliado mais fraco define o ritmo, e não o mais forte.

### Governança se liga ao sistema de valor

As atividades de governança de IA se distribuem pelo sistema de valor. Princípios orientadores mantêm o uso alinhado ao valor e ao apetite de risco. A governança define política e limiares de escalonamento. As atividades da cadeia de valor aplicam controles onde a IA apoia o trabalho, da descoberta ao suporte. As práticas de gerenciamento são donas do detalhe: controles de fornecedores para provedores de modelos, revisões de segurança para fluxos de dados e melhoria contínua que amostra a qualidade da saída de IA e aposenta usos que falham. Essa distribuição impede que a governança se torne um gargalo central que as equipes contornam.

Rastreie um controle de IA até sua casa no sistema de valor. Política vive na governança. Execução vive nas atividades da cadeia e nas práticas. Aprendizado vive na melhoria contínua.

### Evidência mantém o uso de IA confiável

Uso confiável de IA produz evidência: inventários de casos de uso, decisões de nível de risco, amostras de precisão, registros de incidentes por falhas de IA e revisões periódicas de capacidade. A evidência permite que líderes ampliem o escopo onde os resultados se sustentam e o estreitem onde não se sustentam. O caso do banco substituiu a improvisação no nível da unidade por um registro de casos de uso, revisão por níveis e evidência trimestral de capacidade. Afirmações de economia de tempo sobreviveram somente onde a amostragem as apoiou, e dois usos de alto risco passaram à redação humana até que a qualidade dos dados melhorasse.

Prefira respostas que exijam registros, amostras e revisões a respostas que dependam de intenções ou afirmações de fabricantes.


## Como funciona na prática

Construa a governança de IA e uma linha de base de capacidade para unidades de negócio do banco que adotam assistentes.

1. Registre cada caso de uso de IA com responsável, atividade do ciclo de vida, dados usados e nível de risco.
2. Defina regras de aprovação por nível: o que pode executar automaticamente, o que precisa de revisão e o que precisa de aprovação executiva.
3. Avalie a capacidade por unidade em responsabilidade, dados, ferramentas, habilidades e medição.
4. Financie primeiro o elemento de capacidade mais fraco e retenha a implantação mais ampla até que a evidência melhore.
5. Amostre a qualidade da saída e registre incidentes de IA dentro dos registros normais de gerenciamento de serviços.
6. Revise o registro trimestralmente: aposente usos que falham, amplie os que são comprovados e publique a evidência.

```text
Registro de usos de IA do banco regional na revisão de governança do 2º trimestre
- UC-01 Resumo de operações internas: risco baixo, líder de Operações, precisão de 96%. Ampliar acesso.
- UC-02 Conferência de cláusulas de compras: risco médio, líder jurídico, endpoint aprovado obrigatório. Monitorar.
- UC-03 Cartas de crédito ao cliente: risco alto, diretor de Crédito, aprovação humana obrigatória em vigor.
- UC-04 Orientação sobre financiamento imobiliário: suspensa por dados frágeis e falta de amostragem. Corrigir antes de ampliar.
```

A taxa de acerto do resumo interno justifica ampliar esse uso nas condições avaliadas. Ela não mede a precisão das cartas de crédito. Para autorizar uma carta, confira o registro da revisão humana e quem aprovou o envio. No caso da orientação imobiliária, defina uma amostra de casos reais com dados protegidos e registre os erros antes de propor nova expansão.

| Elemento de governança | Decisão que ele controla | Evidência que ele produz |
|---|---|---|
| Níveis de risco e aprovações | Quanta supervisão cada caso de uso precisa | Decisões de nível registradas por caso de uso |
| Avaliação de capacidade | Qual fraqueza corrigir antes de escalar | Pontuações de linha de base e ações financiadas |
| Monitoramento e melhoria | Se o uso de IA permanece, amplia ou para | Amostras de qualidade e tendências de incidentes |

:::predict Antes de conferir: por que provedores externos de modelos de IA devem ser governados pelas práticas existentes de gerenciamento de fornecedores e segurança da informação, em vez de compras informais com cartão da equipe?
Eles tratam dados organizacionais, têm termos de disponibilidade e preço e criam obrigações de retenção e conformidade, como qualquer fornecedor estratégico de tecnologia. Práticas existentes tornam contratos, limites de dados e caminhos de incidente aplicáveis.
:::

:::exam-lens ITIL Foundation (Version 5), objetivo itil-6.2
- Defina governança de IA como responsabilidade, política, controle de risco e evidência.
- Use o modelo de capacidade para encontrar o elemento mais fraco antes de escalar o uso de IA.
- Coloque controles de IA dentro de governança, atividades da cadeia, práticas e melhoria.
- Exija registros, amostras e revisões como base de evidência para confiança.
:::

## Resumo

- **Governança de IA direciona e controla o uso de IA**: Governança de IA é o sistema de responsabilidades, políticas, controles de risco e evidência que direciona como a IA é selecionada, implantada e monitorada em produtos e serviços.
- **O modelo de capacidade de IA avalia a prontidão para escalar**: O Modelo de Capacidade de IA do ITIL ajuda uma organização a julgar onde sua capacidade de IA é forte ou fraca antes de estender o uso de IA.
- **Governança se liga ao sistema de valor**: As atividades de governança de IA se distribuem pelo sistema de valor.
- **Evidência mantém o uso de IA confiável**: Uso confiável de IA produz evidência: inventários de casos de uso, decisões de nível de risco, amostras de precisão, registros de incidentes por falhas de IA e revisões periódicas de capacidade.



## Exercício interativo

```oca-lab
{
  "id": "itil-l-6-2-aigov-branch",
  "type": "branch",
  "title": "Governar o uso de IA no banco regional",
  "prompt": "Tome duas decisões para controlar riscos e ampliar IA de forma responsável dentro do sistema de valor.",
  "trademark": "Exercício ilustrativo de gerenciamento de serviços. ITIL é marca registrada da PeopleCert. OpenCert Academy não é afiliada nem endossada pela PeopleCert.",
  "start": "g1",
  "nodes": {
    "g1": {
      "prompt": "Etapa 1: operações envia cartas de empréstimo redigidas por IA sem revisão, enquanto equipes usam dados de clientes em ferramentas externas. Qual medida vem primeiro?",
      "choices": [
        {
          "label": "Registrar cada caso de uso, responsável, dados, risco e regra de aprovação; aplicar práticas existentes de segurança e gerenciamento de fornecedores.",
          "outcome": "Governança integrada ao sistema de valor",
          "verdict": "best",
          "explain": "Registro e controles conectam política a riscos reais, dados e fornecedores, mantendo responsabilidade clara.",
          "next": "g2"
        },
        {
          "label": "Suspender toda IA e criar uma comissão central que aprove cada solicitação de cada equipe.",
          "outcome": "Bloqueio amplo sem controle contextual",
          "verdict": "avoid",
          "explain": "Uma proibição geral não cria critérios de risco nem corrige contratos, dados ou responsabilidades."
        }
      ]
    },
    "g2": {
      "prompt": "Etapa 2: o piloto de resumo de chamados tem avaliações de qualidade inconsistentes e pouca formação para revisores. O que fazer antes de expandir?",
      "choices": [
        {
          "label": "Expandir para toda a organização porque o fornecedor afirma que o modelo tem alto desempenho.",
          "outcome": "Escala baseada em promessa",
          "verdict": "avoid",
          "explain": "Afirmações do fornecedor não substituem evidência nos dados, fluxos e controles da organização."
        },
        {
          "label": "Avaliar capacidade, financiar primeiro a lacuna mais fraca, revisar amostras e incidentes e ampliar somente quando a evidência atender aos critérios.",
          "outcome": "Crescimento gradual comprovado",
          "verdict": "best",
          "explain": "A avaliação de capacidade define a sequência. Amostras e incidentes verificam se o uso é suficientemente seguro e útil."
        }
      ]
    }
  }
}
```
