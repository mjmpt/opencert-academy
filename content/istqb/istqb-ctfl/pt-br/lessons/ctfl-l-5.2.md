---
id: ctfl-l-5.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.2]
lang: pt-br
title: "Gerenciamento de riscos: riscos de projeto, riscos de produto, análise e controle"
summary: "Calcule o nível de risco a partir da probabilidade e do impacto, diferencie riscos de projeto de riscos de produto, use a análise de risco de produto para definir escopo e rigor dos testes e selecione respostas de controle de risco, incluindo mitigação, aceitação, transferência e contingência."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Visão geral do Certified Tester Foundation Level (CTFL) v4.0 (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Managing The Test Activities"]
  - url: https://csrc.nist.gov/glossary/term/risk_management
    title: "Glossário do NIST CSRC: Gerenciamento de riscos"
    checked: '2026-12-30'
    expect: ["risk management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Triagem sob pressão de prazo em uma plataforma de telemedicina
Uma empresa de telemedicina está lançando um módulo atualizado de renovação de receitas que atende 40 clínicas. Com apenas cinco dias de teste antes do lançamento, a equipe de QA identifica doze problemas potenciais: um alerta de interação medicamentosa pode falhar ao disparar, recepcionistas podem achar o modal de confirmação confuso, o fabricante do gateway de SMS em homologação está dois dias atrasado e o engenheiro líder de automação precisou se afastar por licença médica inesperada. Testar todas as telas com a mesma profundidade é inviável. O gerenciamento de riscos oferece à equipe um método disciplinado para separar ameaças à entrega de ameaças à qualidade do software e concentrar as horas limitadas de teste onde o dano seria maior.
:::

## Atributos do risco e como o nível de risco funciona

No teste de software, um **risco** é um evento, perigo, ameaça ou situação futura em potencial cuja ocorrência causaria um efeito adverso (FL-5.2.1, K1). Quando o problema já aconteceu, deixa de ser um risco e passa a ser um **incidente ou problema ativo** que exige tratamento imediato.

Dois atributos fundamentais descrevem todo risco:

- **Probabilidade do risco:** A chance de o evento adverso ocorrer. Matematicamente, a probabilidade fica estritamente entre zero e um (0 < p < 1). Um evento com probabilidade 0 é impossível, e um evento com probabilidade 1 é uma certeza, e não um risco incerto.
- **Impacto do risco (dano):** A gravidade das consequências caso o risco se concretize, medida em prejuízo financeiro, atraso de cronograma, interrupção para usuários, multas regulatórias, dano reputacional ou risco à segurança física.

A combinação de probabilidade e impacto gera o **nível de risco**, que funciona como uma pontuação de prioridade para decidir com que urgência e profundidade responder. Níveis de risco mais altos exigem tratamento mais rigoroso e atenção antecipada.

As equipes determinam o nível de risco usando uma de três abordagens:

- **Abordagem quantitativa:** Multiplica a probabilidade numérica pelo impacto numérico (por exemplo, probabilidade 0,4 multiplicada por um custo de indisponibilidade de R$ 50.000 resulta em uma exposição esperada de R$ 20.000).
- **Abordagem qualitativa:** Mapeia classificações categóricas como Baixo, Médio e Alto em uma **matriz de risco** (por exemplo, probabilidade Alta combinada com impacto Alto resulta em nível de risco Crítico).
- **Abordagem híbrida:** Usa escalas numéricas (como 1 a 5 para probabilidade e impacto) para calcular uma pontuação de 1 a 25 e, em seguida, agrupa os valores em faixas codificadas por cores (Baixo, Médio, Alto, Crítico) para relatórios executivos.

Utilizar análise de risco e controle de risco para selecionar, priorizar e gerenciar atividades de teste recebe o nome de **teste baseado em risco**. Essa prática aplica diretamente o princípio de que o teste exaustivo é impossível, investindo a verificação mais profunda onde uma falha causa maior dano.

## Riscos de projeto versus riscos de produto

O ISTQB CTFL v4.0 divide os riscos de teste em duas categorias distintas (FL-5.2.2, K2). Confundi-las leva a respostas inadequadas, pois não se resolve falta de pessoal de um fabricante executando mais testes de análise de valor limite.

| Dimensão | Riscos de projeto | Riscos de produto |
|---|---|---|
| **Foco central** | Gerenciamento e controle do projeto de teste e do processo de entrega | Características de qualidade do próprio produto de software (alinhadas à ISO/IEC 25010) |
| **Categorias típicas** | Organizacionais (entregas atrasadas, estimativas imprecisas, cortes de orçamento); Pessoas (lacunas de habilidades, conflitos, rotatividade, falhas de comunicação); Técnicas (aumento de escopo, ferramentas inadequadas); Fornecedores (atrasos de terceiros, insolvência de fabricante) | Defeitos funcionais (recursos ausentes ou errados, cálculos incorretos), confiabilidade (falhas em execução), eficiência de desempenho (resposta lenta, algoritmos ruins), usabilidade (interface confusa), segurança (vulnerabilidades), manutenibilidade (arquitetura deficiente) |
| **Consequências quando ocorrem** | Prazos perdidos, orçamento estourado, redução de escopo, incapacidade de atingir os objetivos de teste planejados | Usuários insatisfeitos, perda de receita ou confiança, danos a terceiros, sobrecarga de suporte, altos custos de manutenção, multas regulatórias ou, em sistemas críticos de segurança, ferimentos ou perda de vidas |
| **Exemplos no cenário de telemedicina** | Fabricante do gateway de SMS em homologação está dois dias atrasado; engenheiro líder de automação está de licença | Alerta de interação medicamentosa falha ao disparar; modal de confirmação confunde a equipe da clínica |
| **Principal responsável pela mitigação** | Gerente de teste, gerente de projeto, líder de entrega ou área de compras | Desenvolvedores, arquitetos, product owner, engenheiros de segurança e testadores |

Observe que **riscos de projeto podem causar riscos de produto** se não forem gerenciados. Quando um engenheiro de automação sai de licença (um risco de projeto) e ninguém assume a execução de regressão, um bug de cálculo não detectado pode escapar para produção (um risco de produto concretizado). Ainda assim, mantenha as duas categorias separadas no registro de riscos, porque suas ações iniciais de mitigação são completamente diferentes.

:::predict Uma startup de pagamentos descobre dois riscos na mesma manhã: (1) a licença de sua ferramenta de teste de carga em nuvem expira três dias antes dos testes de alta temporada e (2) a lógica de arredondamento de moedas pode descartar frações de centavo em reembolsos. Qual é risco de projeto e qual é risco de produto?
A licença expirada da ferramenta de teste de carga é um **risco de projeto** (categoria técnica ou de fornecedor, afetando o cronograma e a capacidade de execução dos testes). O erro de arredondamento de moedas é um **risco de produto** (característica de qualidade de correção funcional, afetando clientes e conformidade financeira).
:::

## Análise de risco de produto: identificação e avaliação

O gerenciamento de riscos divide-se em duas fases contínuas: **análise de risco** (entender os riscos) e **controle de risco** (agir sobre eles e verificar os resultados). No contexto de testes, a **análise de risco de produto** busca construir consciência compartilhada para que a equipe concentre o esforço de teste onde ele reduz o risco residual do produto com maior eficácia. Idealmente, isso começa cedo no SDLC, durante o levantamento de requisitos ou o planejamento de lançamento, em vez de esperar o código ficar pronto.

A análise de risco de produto consiste em duas subatividades (FL-5.2.3, K2):

1. **Identificação de risco:** Gerar uma lista abrangente do que pode dar errado no produto. As equipes reúnem perspectivas diversas (product owners, desenvolvedores, testadores, engenheiros de suporte, profissionais de conformidade e, às vezes, usuários finais do domínio) por meio de sessões de brainstorming, workshops estruturados, entrevistas, revisão do histórico de defeitos, checklists ou diagramas de causa e efeito.
2. **Avaliação de risco:** Agrupar os riscos identificados em categorias (como segurança, desempenho ou precisão de faturamento), atribuir classificações de probabilidade e impacto, calcular cada nível de risco, ordenar os riscos por prioridade e propor opções candidatas de tratamento. Categorizar é útil porque riscos da mesma categoria costumam compartilhar uma estratégia comum de mitigação (por exemplo, todos os riscos de contorno de autorização podem compartilhar uma suíte automatizada de segurança de API e uma revisão da matriz de perfis).

Depois de avaliada, a análise de risco de produto molda diretamente tanto o **escopo do teste** quanto o **rigor do teste** de seis maneiras concretas:

- **Escopo do teste:** Decidir quais recursos, integrações e fluxos de usuário devem ser testados e quais áreas de baixo risco recebem apenas verificações rápidas de fumaça.
- **Níveis e tipos de teste:** Selecionar níveis apropriados (componente, integração, sistema, aceitação) e tipos específicos (como teste de carga para riscos de vazão ou teste de penetração para riscos de injeção).
- **Técnicas de teste e metas de cobertura:** Escolher técnicas mais rigorosas (por exemplo, análise de valor limite de 3 valores ou cobertura de ramificação em vez de cobertura de comando) para lógicas de alto risco.
- **Estimativa de esforço:** Alocar mais horas e casos de teste para módulos de alto risco do que para páginas informativas estáticas.
- **Priorização:** Agendar primeiro os testes dos riscos de nível mais alto para que defeitos críticos apareçam cedo, enquanto ainda há tempo para corrigi-los.
- **Atividades além do teste:** Determinar se salvaguardas extras além do teste (como redesenho de arquitetura, auditorias formais de código, implantações canário ou treinamento adicional de desenvolvedores) são necessárias.

## Controle de risco de produto: mitigação, aceitação, transferência e contingência

Após analisar os riscos de produto, a equipe avança para o **controle de risco de produto** (FL-5.2.4, K2), que combina **mitigação de risco** (executar ações escolhidas para reduzir o nível de risco) com **monitoramento de risco** (acompanhar se essas ações realmente reduziram o risco, coletar novos dados para refinar estimativas anteriores e detectar riscos recém-surgidos).

Quatro opções estratégicas de resposta aplicam-se a um risco de produto analisado:

1. **Mitigação de risco (redução):** Tomar medidas proativas para diminuir a probabilidade, o impacto ou ambos. O teste mitiga o risco de produto principalmente encontrando defeitos cedo para que desenvolvedores os corrijam antes do lançamento, mas o próprio teste oferece alavancas específicas: alocar testadores com habilidades especializadas compatíveis, aplicar maior independência de teste, executar revisões e análise estática, exigir técnicas de teste mais fortes e metas mais altas de cobertura, conduzir tipos de teste não funcionais direcionados e executar suítes dinâmicas e de regressão.
2. **Aceitação de risco:** Decidir não investir mais esforço na mitigação de um risco porque o custo da mitigação supera o dano esperado ou porque o risco residual está dentro da tolerância das partes interessadas. A aceitação deve sempre ser deliberada, documentada e aprovada por alguém responsável pelas consequências, nunca por negligência acidental.
3. **Transferência de risco:** Repassar a consequência financeira ou operacional de um risco para um terceiro, como contratar seguro contra responsabilidade cibernética, usar um processador de pagamentos externo para assumir a exposição PCI de armazenamento de cartões ou incluir indenizações de nível de serviço em contrato com um fabricante. Note que a transferência geralmente reduz o impacto para sua organização, sem eliminar o defeito de software em si.
4. **Planejamento de contingência:** Preparar um procedimento alternativo ativado *apenas se* o risco se materializar em produção, como feature flags para rollback imediato, circuit breakers que desativam um widget de recomendação sobrecarregado ou um fluxo manual de envio à farmácia quando a prescrição eletrônica fica indisponível.

:::warning O teste reduz o risco de produto, mas não garante risco zero
Mesmo um teste baseado em risco rigoroso deixa **risco residual**. O teste detecta defeitos nos caminhos e condições examinados; ele não consegue provar a ausência completa de falhas em todas as entradas ou ambientes futuros possíveis. Combine a mitigação por meio de testes com monitoramento e procedimentos claros de rollback ou contingência para caminhos críticos em produção.
:::

## Cenário interativo: triagem de risco de produto em telemedicina

Percorra duas decisões encadeadas do lançamento de renovação de receitas na plataforma de telemedicina usando o cenário interativo abaixo. Concentre-se em alinhar sua resposta ao tipo e ao nível reais de risco.

```oca-lab
{
  "id": "ctfl-l-5-2-risk-triage",
  "type": "branch",
  "title": "Triagem de análise e controle de risco de produto",
  "prompt": "Com cinco dias de teste restantes antes de lançar renovações de receitas em 40 clínicas, faça a triagem do cenário de maior risco e escolha a estratégia de controle de risco mais sólida.",
  "trademark": "ISTQB é uma marca registrada do International Software Testing Qualifications Board. A OpenCert Academy é independente e não é afiliada nem endossada pelo ISTQB.",
  "start": "classify",
  "nodes": {
    "classify": {
      "prompt": "Há quatro riscos no quadro branco. Qual deles exige mitigação imediata de risco de produto por meio de design e execução de teste mais profundos?",
      "choices": [
        {
          "label": "O fabricante do gateway de SMS em homologação entregou seu sandbox de teste com dois dias de atraso",
          "verdict": "avoid",
          "outcome": "Risco de projeto classificado incorretamente como risco de produto",
          "explain": "Um sandbox atrasado pelo fabricante é um risco de projeto (problema de fornecedor) que ameaça o cronograma. Escale para o gerenciamento de projeto ou simule o gateway temporariamente com um stub, em vez de gastar horas de design de teste clínico tratando isso como risco de defeito de software."
        },
        {
          "label": "O alerta de interação medicamentosa pode falhar silenciosamente para medicamentos conflitantes (probabilidade média, impacto catastrófico na segurança do paciente)",
          "next": "control",
          "verdict": "best",
          "outcome": "Maior risco de produto priorizado primeiro",
          "explain": "Mesmo com probabilidade média, um dano catastrófico à segurança do paciente gera um nível de risco Crítico. No teste baseado em risco, esse risco de produto recebe prioridade máxima, revisão clínica especializada e a cobertura de teste mais rigorosa."
        },
        {
          "label": "A fonte de um banner de marketing é renderizada 1 pixel mais estreita em um tablet antigo (probabilidade baixa, impacto cosmético)",
          "verdict": "avoid",
          "outcome": "Risco cosmético de baixo impacto colocado à frente da segurança do paciente",
          "explain": "Probabilidade baixa e impacto desprezível produzem um nível de risco Baixo. Investir dias escassos de pré-lançamento nisso viola o teste baseado em risco; esse risco é um candidato clássico para aceitação documentada ou adiamento."
        }
      ]
    },
    "control": {
      "prompt": "Os desenvolvedores corrigiram o motor de alerta de interações, restando três dias antes do lançamento. Qual combinação de medidas de controle de risco de produto é mais sólida?",
      "choices": [
        {
          "label": "Transferir o risco apenas por meio de seguro do fabricante e pular testes de regressão para cumprir a data de lançamento",
          "verdict": "avoid",
          "outcome": "Dependência perigosa de transferência de risco",
          "explain": "O seguro pode compensar custos legais após o dano ocorrer, mas não impede que um paciente receba medicamentos conflitantes. Alto risco à segurança do paciente exige mitigação ativa antes do lançamento."
        },
        {
          "label": "Alocar um testador independente com experiência no domínio, executar análise estática mais testes de tabela de decisão e de valor limite nas regras de interação, reexecutar verificações de regressão e preparar um rollback de contingência por feature flag",
          "verdict": "best",
          "outcome": "Mitigação em camadas combinada com planejamento de contingência",
          "explain": "Um controle sólido de risco de produto combina verificações estáticas preventivas, testes dinâmicos direcionados de alta cobertura conduzidos por testadores independentes qualificados e um plano de contingência concreto (rollback mais revisão clínica manual) caso surja algum caso extremo inesperado em produção."
        },
        {
          "label": "Aceitar o risco restante verbalmente na reunião diária porque os desenvolvedores estão confiantes na correção",
          "verdict": "avoid",
          "outcome": "Aceitação de risco informal e sem verificação",
          "explain": "A confiança dos desenvolvedores não é evidência de teste, e riscos Críticos à segurança do paciente exigem verificação formal e governança executiva, não aceitação verbal informal."
        }
      ]
    }
  }
}
```

:::exam-lens Reconhecendo armadilhas de gerenciamento de riscos no CTFL v4.0
Em questões da Seção 5.2, verifique primeiro se o enunciado descreve um **risco de projeto** (entrega, orçamento, equipe, fabricante, ferramentas, aumento de escopo) ou um **risco de produto** (falha em atributo de qualidade visível a usuários ou partes interessadas). Em seguida, observe afirmações absolutas: a probabilidade está estritamente entre 0 e 1, a aceitação de risco requer avaliação consciente das partes interessadas em vez de apatia, e a transferência de risco repassa as *consequências* em vez de remover o defeito. Por fim, lembre-se de que o **monitoramento de risco** não é um passo único; ele verifica se as mitigações funcionaram e detecta novos riscos introduzidos por alterações tardias no código.
:::
