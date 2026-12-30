---
id: ctfl-l-5.1b
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.1]
lang: pt-br
title: "Técnicas de estimativa, priorização de testes, pirâmide de testes e quadrantes de teste"
summary: "Calcule o esforço de teste usando proporções, extrapolação, Wideband Delphi e estimativa de três pontos PERT; priorize suítes de teste por risco, cobertura e requisitos; e aplique a pirâmide de testes e os quadrantes de teste."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Visão geral do Certified Tester Foundation Level (CTFL) v4.0 (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Managing The Test Activities"]
  - url: https://sre.google/sre-book/testing-reliability/
    title: "Livro Google SRE: Testando para Confiabilidade"
    checked: '2026-12-30'
    expect: ["unit test", "integration test", "system test", "regression"]
  - url: https://agilemanifesto.org/principles.html
    title: "Princípios por trás do Manifesto Ágil"
    checked: '2026-12-30'
    expect: ["continuous delivery", "changing requirements", "regular intervals"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Estimando e ordenando QA para o lançamento de um otimizador de rotas logísticas
Uma transportadora prepara uma grande release de sua plataforma de otimização de rotas de despacho. A gestão faz duas perguntas imediatas: quantas pessoas-hora de testadores são necessárias e quais testes rodam primeiro se a janela de lançamento for cortada pela metade? Dados históricos mostram que releases anteriores gastaram 2 horas de teste para cada 3 horas de desenvolvimento, enquanto engenheiros seniores divergem bastante sobre quanto tempo o novo motor de rotas de cargas perigosas levará para ser verificado. Combinar estimativa estruturada, regras explícitas de priorização, a pirâmide de testes e os quadrantes de teste entrega números honestos e uma ordem de execução defensável aos stakeholders.
:::

## Estimando o esforço de teste com precisão usando quatro técnicas

A **estimativa de esforço de teste** prevê a quantidade de trabalho de teste necessária para atingir os objetivos de um projeto ou release (FL-5.1.4, K3). Toda estimativa parte de premissas e carrega incerteza; por isso, as equipes devem sempre apresentar as premissas junto com o número. Uma regra prática melhora a precisão imediatamente: **tarefas menores são mais fáceis de estimar do que tarefas grandes**. Quebre iniciativas amplas ("testar a reescrita de cobrança") em tarefas concretas menores antes de atribuir horas.

O ISTQB CTFL v4.0 cobre quatro técnicas de estimativa agrupadas em **baseadas em métricas** (guiadas por dados históricos ou observados) e **baseadas em especialistas** (guiadas pela experiência humana):

| Técnica | Categoria | Como funciona | Exemplo prático |
|---|---|---|---|
| **Proporções (*Ratios*)** | Baseada em métricas | Deriva proporções padrão de projetos internos passados (a fonte mais confiável) e as multiplica pelas estimativas conhecidas do novo projeto. | A proporção histórica desenvolvimento:teste é `3:2`. Se o desenvolvimento levar 600 pessoas-dia, o esforço estimado de teste é `600*(2/3)=400` pessoas-dia. |
| **Extrapolação** | Baseada em métricas | Coleta medições cedo dentro do *projeto atual* e projeta matematicamente o esforço restante. Se encaixa muito bem em SDLCs iterativos. | O teste levou 38, 42 e 40 horas nas últimas três sprints. O esforço extrapolado para a próxima sprint é a média: `(38+42+40)/3=40` horas. |
| **Wideband Delphi** | Baseada em especialistas | Técnica iterativa de consenso: especialistas estimam de forma independente e isolada, compartilham resultados, discutem desvios fora dos limites acordados e estimam novamente isoladamente até surgir consenso. O **Planning Poker** é sua variante ágil popular com cartas. | Cinco testadores estimam uma migração de segurança individualmente (`4, 6, 8, 8, 21` horas). Após discutir por que um especialista previu preparo extra para teste de penetração, a segunda rodada anônima converge em `13` horas. |
| **Estimativa de três pontos (PERT)** | Baseada em especialistas | Coleta três números por tarefa: otimista (`a`), mais provável (`m`) e pessimista (`b`). Calcula a média ponderada `E=(a+4*m+b)/6` e o desvio padrão `SD=(b-a)/6`. | Para `a=6`, `m=9`, `b=18` horas: `E=(6+4*9+18)/6=10` horas, `SD=(18-6)/6=2` horas, reportado como `10±2` pessoas-hora (`8` a `12`). |

Lembre-se de que o **desvio padrão (`SD`)** é a principal vantagem da estimativa de três pontos: diferentemente de um número único plano, `SD=(b-a)/6` mostra aos stakeholders a largura da faixa de incerteza. Duas tarefas podem ter exatamente a mesma estimativa esperada (`E=10` horas), mas uma tarefa com `a=8, m=10, b=12` (`SD=0,67`) é muito mais previsível do que uma tarefa com `a=2, m=8, b=26` (`SD=4`).

:::predict Suponha que uma tarefa de teste de migração tenha estimativas `a=5`, `m=8` e `b=23` pessoas-hora. Quais são o esforço esperado `E` e o erro de medição `SD`?
`E=(5+4*8+23)/6=60/6=10` pessoas-hora e `SD=(23-5)/6=18/6=3` pessoas-hora. Reporte a estimativa como `10±3` pessoas-hora (`7` a `13`). Note como a estimativa pessimista assimétrica puxa `E` (`10`) para cima do valor mais provável (`8`).
:::

## Laboratório prático: corrija o estimador PERT de três pontos em Python

Complete `pert_expected` e `pert_sd` em `estimate_pert.py` usando as fórmulas do CTFL v4.0 para média aritmética ponderada e desvio padrão. Clique em **Run & Check** para verificar sua saída nos dois casos de estimativa.

```oca-lab
{
  "id": "ctfl-l-5-1b-pert-lab",
  "type": "code",
  "lang": "python",
  "file": "estimate_pert.py",
  "title": "Calcule o esforço e o desvio padrão PERT de três pontos",
  "prompt": "Atualize pert_expected para calcular (a+4*m+b)/6 e pert_sd para calcular (b-a)/6 para que ambos os casos de teste imprimam os resultados inteiros esperados.",
  "trademark": "ISTQB é uma marca registrada do International Software Testing Qualifications Board. A OpenCert Academy é independente e não é afiliada nem endossada pelo ISTQB.",
  "hint": "Use (a+4*m+b)/6 em pert_expected e (b-a)/6 em pert_sd. Mantenha int(...) ao redor dos valores retornados.",
  "starter": "def pert_expected(a, m, b):\n    # TODO: replace unweighted average with (a+4*m+b)/6\n    e = (a+m+b)/3\n    return int(e)\n\ndef pert_sd(a, b):\n    # TODO: replace /3 with /6 for standard deviation\n    sd = (b-a)/3\n    return int(sd)\n\nprint(pert_expected(6, 9, 18), pert_sd(6, 18), pert_expected(4, 10, 28), pert_sd(4, 28))\n",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Substitua ambos os cálculos marcados com TODO pelas fórmulas PERT de média ponderada e desvio padrão."
    }
  ],
  "tests": [
    {
      "name": "Calcula média ponderada e SD PERT corretamente",
      "mustMatch": "4\\s*\\*\\s*m",
      "expectOutput": "10 2 12 4",
      "okMsg": "Caso 1 (E=10, SD=2) e Caso 2 (E=12, SD=4) correspondem às fórmulas PERT.",
      "failMsg": "Saída esperada: '10 2 12 4'. Verifique (a+4*m+b)/6 e (b-a)/6."
    },
    {
      "name": "Divide (b-a) por 6 para o desvio padrão",
      "mustMatch": "\\(\\s*b\\s*-\\s*a\\s*\\)\\s*/\\s*6",
      "okMsg": "A fórmula de desvio padrão corresponde a SD=(b-a)/6.",
      "failMsg": "Use (b-a)/6 dentro de pert_sd."
    }
  ]
}
```

## Priorizando casos de teste quando o tempo aperta

Quando os casos e procedimentos de teste estão reunidos em suítes, a equipe precisa definir uma ordem de execução (FL-5.1.5, K3). Três estratégias dominam a prática:

1. **Priorização baseada em riscos:** executa primeiro os casos de teste que cobrem os maiores níveis de risco, conforme a análise de risco de produto. No app de logística, testes que verificam restrições de túnel para cargas perigosas rodam antes de checagens cosméticas de cor de pinos no mapa.
2. **Priorização baseada em cobertura:** ordena os casos de teste pela quantidade de cobertura (por exemplo, cobertura de instruções ou de ramos) que cada caso alcança. Na variante refinada, **priorização por cobertura adicional**, o primeiro caso selecionado alcança a maior cobertura total e cada caso seguinte é aquele que adiciona a *maior quantidade de linhas ou ramos ainda não cobertos*.
3. **Priorização baseada em requisitos:** segue as prioridades de requisitos definidas pelos stakeholders de negócio, executando casos de teste ligados a requisitos críticos antes de melhorias de menor valor.

Cronogramas reais impõem duas **restrições práticas de substituição** sobre a ordenação pura por prioridade:

- **Dependências:** se um caso de teste de alta prioridade depende de um caso de baixa prioridade (por exemplo, aprovar um embarque exige criar primeiro uma conta válida de transportadora), o pré-requisito de menor prioridade *precisa* rodar antes.
- **Disponibilidade de recursos:** se um ambiente de teste especializado, dispositivo de hardware ou especialista de domínio estiver reservado apenas na terça-feira pela manhã, os casos dependentes rodam nessa janela independentemente da ordem pura de prioridade.

## A pirâmide de testes: equilibrando velocidade, isolamento e escopo

A **pirâmide de testes** (popularizada originalmente por Mike Cohn) orienta a alocação do esforço de automação de testes organizando os testes em camadas de diferentes granularidades (FL-5.1.6, K1):

- **Camada inferior (testes unitários / de componente):** verificações pequenas, fortemente isoladas e rápidas que exercitam uma única função, classe ou módulo. Como cada teste cobre uma fatia estreita, as equipes escrevem **muitos** deles e os executam em segundos a cada commit.
- **Camada intermediária (testes de serviço / integração de componente / API):** velocidade e escopo moderados, verificando contratos e regras de negócio entre serviços ou bancos de dados que interagem, sem acionar um navegador gráfico completo.
- **Camada superior (testes de UI / ponta a ponta):** verificações grandes, lentas e menos isoladas que atravessam o sistema inteiro como um usuário final. Como cada teste ponta a ponta cobre uma ampla faixa de funcionalidades e tende a ser mais lento e frágil, as equipes mantêm **poucos** deles, focados nos fluxos centrais.

À medida que você sobe da base ao topo, a **granularidade cai** (cada teste exercita mais código combinado), o **isolamento cai** (mais dependências externas podem quebrar a execução) e o **tempo de execução sobe**. Inverter a pirâmide para um "cone de sorvete" cheio de testes lentos de UI atrasa o feedback e dispara os custos de manutenção.

## Quadrantes de teste: mapeando tipos de teste ágeis ao seu propósito

Propostos por Brian Marick e popularizados por Lisa Crispin e Janet Gregory, os **quadrantes de teste** ajudam equipes ágeis a visualizar níveis e tipos de teste em dois eixos (FL-5.1.7, K2): se um teste é **orientado à tecnologia** ou **orientado ao negócio**, e se ele **apoia a equipe** (guiando o desenvolvimento para frente) ou **critica o produto** (avaliando o comportamento concluído frente às expectativas).

| Quadrante | Orientação e propósito | Níveis e tipos típicos de teste | Tendência de automação |
|---|---|---|---|
| **Q1** | **Orientado à tecnologia**, **apoia a equipe** | Testes de componente (unitários) e testes de integração de componente | Deve ser automatizado e integrado diretamente à CI |
| **Q2** | **Orientado ao negócio**, **apoia a equipe** | Testes funcionais, exemplos, testes de história de usuário, protótipos de UX, testes de API, simulações (verificando critérios de aceitação) | Automatizado ou manual dependendo do contexto |
| **Q3** | **Orientado ao negócio**, **critica o produto** | Teste exploratório, teste de usabilidade, teste de aceitação do usuário (UAT) | Voltado ao usuário e frequentemente manual |
| **Q4** | **Orientado à tecnologia**, **critica o produto** | Testes de fumaça (*smoke tests*) e testes não funcionais *exceto* usabilidade (desempenho, carga, segurança, confiabilidade, portabilidade) | Frequentemente automatizado com ferramentas especializadas |

Observe a clássica nota de rodapé de exame entre Q3 e Q4: o **teste de usabilidade fica em Q3** (crítica orientada ao negócio que exige perspectiva humana), enquanto **todos os demais testes não funcionais** (carga, segurança, estresse, compatibilidade) ficam em **Q4** (crítica orientada à tecnologia).

:::warning Os rótulos dos quadrantes descrevem propósito, não uma ordem estrita de execução
As equipes não terminam completamente Q1 para só então avançar para Q2, Q3 e Q4 em sequência rígida. Squads ágeis rodam verificações de Q1 e Q2 continuamente enquanto constroem histórias, exploram usabilidade em Q3 conforme fatias ficam utilizáveis e executam testes de fumaça e não funcionais de Q4 com regularidade nas pipelines de CI e homologação.
:::

:::exam-lens O que o CTFL v4.0 costuma cobrar nas seções 5.1.4 a 5.1.7
Espere pelo menos um **cálculo K3** sobre PERT de três pontos (`E=(a+4*m+b)/6` e `SD=(b-a)/6`) ou proporções/extrapolação. Em **priorização (K3)**, espere uma pequena tabela de casos de teste com restrições de risco/cobertura/dependência em que você precisa entregar a sequência válida de execução respeitando pré-requisitos. Na **pirâmide de testes**, associe camadas mais altas a *menor isolamento, menor granularidade, execução mais lenta e menos testes*. Nos **quadrantes de teste**, lembre-se de **Q1 = tecnologia/apoio**, **Q2 = negócio/apoio**, **Q3 = negócio/crítica (incl. usabilidade)** e **Q4 = tecnologia/crítica (smoke + não funcionais exceto usabilidade)**.
:::
