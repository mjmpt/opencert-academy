---
id: itil-l-1.1
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.1]
lang: pt-br
title: "Conceitos de gestão de produtos e serviços"
summary: "Definir produto, serviço e gestão de produtos e serviços em termos operacionais claros."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Digital product and service management concepts", "value creation"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["A shared understanding of how value is defined and delivered", "Measurable performance and informed decision-making"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisão de governança do sistema de folha de pagamento
Uma gerente de Service Desk abre a revisão trimestral depois que três departamentos descrevem a mesma plataforma de folha de pagamento de formas conflitantes. Engenharia a chama de produto porque desenvolve e publica código. Suporte a chama de serviço porque as pessoas dependem dela em todo ciclo de pagamento. Finanças pergunta por que as licenças de software ficam em um orçamento e a escala de plantão em outro. O objetivo é criar um vocabulário operacional comum que conecte o que é desenvolvido, o valor percebido pelos consumidores e quem responde pelas decisões de todo o ciclo de vida, da criação à desativação.
:::

## Diferenciar produto, serviço, resultado e recursos

No ITIL Foundation (Version 5), a gestão de produtos e serviços digitais depende de uma compreensão compartilhada de como o valor é definido e entregue entre equipes:

- **Produto:** uma oferta tangível ou digital que a organização disponibiliza, como um aplicativo de folha de pagamento, um ambiente de nuvem gerenciado ou um notebook corporativo. O produto é uma configuração de recursos criada ou adquirida para ser oferecida aos consumidores. Um binário sem configuração ou uma conta de nuvem ainda não provisionada permanece parado, sem produzir resultados diários para o negócio.
- **Serviço:** um meio de entregar valor aos consumidores, facilitando os resultados que desejam alcançar sem exigir que sejam donos ou administradores de todos os custos e riscos operacionais subjacentes. No exemplo, inclui suporte ao ciclo de pagamento, administração de acesso, operação da hospedagem e recuperação de incidentes. Assim, especialistas de folha podem se concentrar na precisão dos pagamentos e nas regras legais, não em aplicar correções ao banco de dados ou assumir o failover dos servidores.
- **Resultado:** aquilo que realmente importa ao consumidor: pessoas pagas corretamente no dia previsto, declarações fiscais enviadas sem falhas e registros de auditoria disponíveis quando solicitados. O resultado atende aos objetivos de negócio do consumidor. Disponibilidade técnica e funcionalidades publicadas são **saídas** produzidas pelo provedor.
- **Recursos:** insumos finitos usados na gestão, incluindo pessoas, orçamento, instalações, fornecedores, tecnologia e informações corretas. Cada mudança, turno de suporte e renovação de licença consome essa capacidade limitada. Por isso, limites de equipe e financiamento devem orientar decisões durante todo o ciclo de vida.

Muitas ofertas combinam bens e serviços. Um notebook é um bem físico; a instalação de imagem, aplicação de correções de segurança, substituição em garantia e suporte de Service Desk são os serviços que mantêm a pessoa produtiva. Da mesma forma, a plataforma de folha combina um produto de software, com motor de cálculo, tabelas fiscais e telas de relatório, e serviços contínuos de teste de versões, provisionamento de identidade e acesso, monitoramento do ciclo de pagamento e recuperação urgente de incidentes. Separar o que é desenvolvido daquilo que o mantém utilizável evita que Engenharia e Suporte falem de coisas diferentes.

| Camada de gestão | Exemplo da folha de pagamento | Pergunta central |
|---|---|---|
| Produto | Aplicativo de folha, módulo de relatórios, ambiente de hospedagem | Qual configuração foi criada ou adquirida? |
| Serviço | Suporte ao ciclo de pagamento, provisionamento de acesso, recuperação de incidentes | Que capacidade contínua protege o consumidor a cada ciclo? |
| Resultado | Funcionários pagos corretamente e no prazo | Que valor é perdido quando isso falha? |
| Recurso | Horas de engenharia especializada, taxas de fornecedor, dados confiáveis de RH | Quais insumos escassos limitam a entrega e geram custo? |

### Conectar decisões de desenvolvimento, custos operacionais e risco ao consumidor

Quando Engenharia avalia uma funcionalidade apenas como uma versão do produto, é fácil ignorar o trabalho de suporte que virá depois. Imagine que a equipe publique uma tela nova de exportação fiscal sem validação automatizada nem mensagens de erro claras. A lista de lançamento fica verde porque a funcionalidade compila e passa nos testes unitários. Porém, em cada ciclo mensal de pagamento, a equipe da folha recebe falhas de exportação difíceis de entender, abre **40 tickets urgentes** e gasta **30 horas de trabalho** conciliando arquivos CSV manualmente. Essas horas e o atraso nas declarações fazem parte do custo e do risco reais da oferta.

Um ponto de vista comum para todo o ciclo de vida, incluindo licenças e suporte, obriga as equipes a comparar atalhos de desenvolvimento com o esforço operacional futuro. Investir **dois dias adicionais** em validação de entrada e runbooks de suporte durante o desenvolvimento pode eliminar centenas de horas de suporte nos próximos **três anos**. Por outro lado, manter um módulo personalizado antigo de folha apenas porque a licença já foi paga ignora o aumento das horas de engenharia, do risco de conformidade e do desgaste da equipe em cada ciclo.

## Gestão de ponta a ponta e criação de valor mensurável

A gestão de produtos e serviços cobre todo o ciclo de vida: decidir o que desenvolver ou adquirir, projetar e fazer a transição, operar e dar suporte em produção, medir desempenho, melhorar continuamente e desativar ou substituir quando o valor diminuir. Tratar o lançamento como ponto final deixa a oferta sem financiamento claro para atualizações, conformidade de segurança ou desativação futura.

Para governar o ciclo completo, cada etapa responde a uma pergunta de gestão antes de avançar:

1. **Conceito e financiamento:** Qual resultado para o consumidor justifica gastar pessoas e dinheiro escassos? Que alternativas foram rejeitadas?
2. **Projeto e desenvolvimento ou aquisição:** O desenho inclui capacidade de operação, como monitoramento, controle de acesso, backup e runbooks, junto com as funcionalidades?
3. **Transição e operação real:** As equipes de suporte estão treinadas, os fluxos de dados foram verificados e os gatilhos de escalonamento estão ativos antes de os consumidores dependerem da oferta?
4. **Medição e melhoria contínua:** Prazo do resultado, custo por ciclo, risco operacional e experiência do usuário confirmam que o valor se mantém?
5. **Desativação ou substituição:** Quando esforço de manutenção, risco do fornecedor ou lacunas regulatórias superam os benefícios, como arquivar registros históricos da folha e migrar usuários corretamente?

```oca-walkthrough
{
  "id": "itil-l-1-1-lifecycle",
  "mode": "flow",
  "platform": "ITIL (Version 5) Value Lifecycle",
  "title": "Como a gestão de produtos e serviços conecta decisões de desenvolvimento ao valor contínuo",
  "caption": "Criar valor exige resultados mensuráveis e responsabilidade clara, do conceito à desativação, não apenas no lançamento.",
  "trademark": "Esquema ilustrativo de gestão de serviços. ITIL é uma marca registrada da PeopleCert. A OpenCert Academy não é afiliada à PeopleCert nem endossada por ela.",
  "nodes": [
    { "id": "plan", "role": "Decidir", "label": "Escopo e recursos" },
    { "id": "build", "role": "Criar", "label": "Versão do produto" },
    { "id": "run", "role": "Operar", "label": "Entrega do serviço" },
    { "id": "eval", "role": "Governar", "label": "Medir e desativar" }
  ],
  "edges": [
    { "from": "plan", "to": "build", "label": "orçamento e responsável" },
    { "from": "build", "to": "run", "label": "transição" },
    { "from": "run", "to": "eval", "label": "métricas de resultado" }
  ],
  "steps": [
    {
      "label": "1. Definir desde o início o resultado, o responsável e os recursos escassos",
      "note": "Registre pessoas, custos de fornecedores e resultados esperados antes de desenvolver. O plano não deve presumir horas ilimitadas de equipe.",
      "activeNodes": ["plan"],
      "states": { "plan": "Responsável e orçamento definidos" },
      "badge": "Evita transferir suporte sem financiamento"
    },
    {
      "label": "2. Entregar o produto e fazer a transição para o serviço em produção",
      "note": "Um desenvolvimento barato sem monitoramento ou runbooks pode criar anos de suporte caro depois do lançamento.",
      "activeNodes": ["build", "run"],
      "activeEdge": "build->run",
      "states": { "build": "Aplicativo publicado", "run": "Suporte ativo" },
      "badge": "O produto participa do valor contínuo do serviço"
    },
    {
      "label": "3. Medir resultados e decidir continuar, melhorar ou desativar",
      "note": "Use desempenho mensurável em custo, risco, experiência e resultado para governar a oferta durante toda a sua vida útil.",
      "activeNodes": ["run", "eval"],
      "activeEdge": "run->eval",
      "states": { "eval": "Revisão trimestral" },
      "badge": "Resultados provam valor, não aplausos ou volume de uso"
    }
  ]
}
```

## Cenário interativo de decisão: conduzir a revisão da folha de pagamento

Acompanhe a reunião trimestral de governança abaixo. Escolha a ação que melhor alinha produto, serviço, recursos e responsabilidade durante o ciclo de vida.

```oca-lab
{
  "id": "itil-l-1-1-branch",
  "type": "branch",
  "title": "Resolver a divisão de responsabilidade entre produto e serviço de folha",
  "prompt": "Tome duas decisões de governança consecutivas para estabelecer valor mensurável e responsabilidade clara por todo o ciclo de vida.",
  "trademark": "Cenário gerencial ilustrativo. ITIL é uma marca registrada da PeopleCert.",
  "start": "n1",
  "nodes": {
    "n1": {
      "prompt": "Etapa 1: Engenharia afirma que sua responsabilidade terminou porque o aplicativo foi lançado no prazo e sem defeitos de versão. Suporte relata 40 tickets urgentes a cada ciclo de pagamento. O que a gerente do Service Desk deve propor?",
      "choices": [
        {
          "label": "Definir um registro compartilhado do serviço, ligando versões do produto, suporte contínuo, recursos escassos e resultado no dia de pagamento a uma pessoa responsável",
          "outcome": "Governança sólida do ciclo de vida",
          "verdict": "best",
          "explain": "A gestão de produtos e serviços inclui desenvolvimento, operação, melhoria e desativação. Ligar versões a custo de suporte e resultado do consumidor elimina a divisão entre desenvolvimento e operação.",
          "next": "n2"
        },
        {
          "label": "Aprovar orçamentos separados para Engenharia acompanhar métricas de lançamento e Suporte contar tickets de forma independente",
          "outcome": "Reforça os silos organizacionais",
          "verdict": "avoid",
          "explain": "Separar métricas de desenvolvimento dos resultados operacionais esconde o custo real de lançamentos baratos que geram muito trabalho recorrente de suporte."
        }
      ]
    },
    "n2": {
      "prompt": "Etapa 2: Seis meses depois, o uso é alto porque todos precisam acessar os contracheques, mas contornos manuais consomem 30 horas de trabalho por mês e ameaçam atrasar declarações. Finanças pergunta se a plataforma entrega valor. Como a pessoa responsável deve responder?",
      "choices": [
        {
          "label": "Dizer que o alto volume de acessos comprova valor e adiar mudanças até o próximo ano",
          "outcome": "Confunde uso obrigatório com valor",
          "verdict": "avoid",
          "explain": "Popularidade ou uso obrigatório não comprovam valor. Custo operacional crescente, trabalho manual e risco de conformidade indicam queda de valor."
        },
        {
          "label": "Apresentar dados mensuráveis de resultado, custo, risco e horas da equipe para decidir entre melhorar ou substituir",
          "outcome": "Decisão de ciclo de vida baseada em evidências",
          "verdict": "best",
          "explain": "O ITIL Version 5 enfatiza desempenho mensurável e decisões informadas sobre custo, risco, experiência e sustentabilidade para decidir se a oferta continua, melhora ou é desativada."
        }
      ]
    }
  }
}
```

## Manter um único registro compartilhado de gestão

Para alinhar Engenharia, Suporte e Finanças em torno de uma oferta, mantenha um registro conciso e auditável, não uma apresentação extensa:

```text
oferta: plataforma de folha de pagamento
produto: aplicativo de folha, módulo de relatórios, ambiente de hospedagem
serviço: suporte ao ciclo de pagamento, administração de acesso, recuperação de incidentes
resultado: funcionários pagos corretamente no dia previsto
recursos: escala de suporte de 0,5 FTE, licença do fornecedor, qualidade do fluxo de RH
responsável pela decisão: responsável pelo serviço de folha
próxima revisão do ciclo de vida: fim do trimestre
```

Esse único registro permite que Finanças acompanhe licenças e equipe juntas, dá ao Suporte clareza sobre o resultado protegido pela escala de plantão e identifica quem pode investir em correções ou aposentar a oferta quando o risco superar o valor.

### Conduzir a revisão trimestral com evidências verificáveis

Na revisão trimestral, a pessoa responsável pelo serviço de folha testa o registro com quatro verificações concretas, sem depender de confiança baseada em relatos:

1. **Confirmar resultados:** Verificar se todos os ciclos previstos terminaram corretamente no dia de pagamento e se as declarações legais foram enviadas no prazo, sem ajustes emergenciais manuais.
2. **Conciliar recursos e custos:** Somar licenças do fornecedor, hospedagem em nuvem, horas de uma escala de suporte de **0,5 FTE** e as **30 horas mensais** de contornos manuais do pessoal da folha para estimar o custo real por ciclo.
3. **Inspecionar risco e resiliência:** Revisar incidentes quase ocorridos, dependências sem correção e lacunas de conhecimento que criem um ponto único de falha na escala de suporte.
4. **Verificar experiência e contornos:** Conversar diretamente com a equipe da folha para identificar planilhas paralelas ou reclamações recorrentes ao Service Desk que os gráficos de disponibilidade escondem.

Se os contornos manuais ficarem acima da tolerância por **dois trimestres consecutivos**, ou se o risco de conformidade aumentar, a pessoa responsável usa as evidências para financiar automação direcionada ou planejar a substituição ordenada da plataforma. A decisão, o impacto no orçamento e a próxima data de revisão ficam no registro compartilhado.

### Diferenciar opções semelhantes sobre itil-1.1

Questões desse objetivo costumam testar a diferença entre **saídas** e **resultados**, e entre um projeto de lançamento isolado e a gestão do ciclo de vida completo. Quando duas opções parecem úteis, compare-as por três critérios:

- Se uma opção se concentra em concluir o código no prazo e a outra liga decisões de desenvolvimento a capacidade de suporte e resultados no dia de pagamento, escolha a opção de ciclo de vida.
- Se uma usa volume de acessos, velocidade de funcionalidades ou disponibilidade de servidor de **99,95 %** como prova de valor, e a outra pondera o resultado para o consumidor em relação a custo, risco e experiência, escolha a opção de valor mensurável.
- Se uma trata as horas de Engenharia como gratuitas porque os salários já são pagos e a outra conta o tempo das pessoas como recurso finito, escolha a opção que considera os recursos.

:::predict Pense antes de conferir: um aplicativo tem disponibilidade de **99,95 %** e **10.000 acessos diários**, mas exige contornos manuais contínuos para evitar erros de cobrança. A disponibilidade alta prova que o serviço entrega bom valor?
Não. Disponibilidade mede uma saída técnica do produto, e o volume de acessos pode refletir apenas uso obrigatório. O valor depende de o consumidor alcançar o resultado desejado com custo, risco e experiência aceitáveis.
:::

:::warning Armadilhas de governança de serviços e de prova
- **Tratar produto como sinônimo de serviço:** um binário saudável ainda pode falhar como serviço se suporte, provisionamento de acesso ou recuperação não funcionarem.
- **Encerrar responsabilidade no go-live:** a gestão continua durante operação, melhoria e desativação futura.
- **Ignorar recursos escassos:** planos que omitem capacidade da equipe, custos de fornecedores ou qualidade da informação falham sob carga operacional.
- **Confundir volume de uso com valor:** pessoas sem alternativa podem gerar tráfego alto mesmo quando a oferta é cara e sujeita a erros.
- **Deixar a responsabilidade de decisão vaga entre comitês:** colaboração é útil, mas uma pessoa responsável deve decidir entre continuar, mudar ou desativar.
:::

:::exam-lens ITIL Foundation (Version 5), pontos de decisão de itil-1.1
- Classifique exemplos corretamente como produto, serviço, resultado ou recurso antes de escolher uma resposta.
- Prefira gestão do ciclo de vida de ponta a ponta, do conceito à desativação, em vez de marcos isolados de lançamento.
- Decisões informadas usam desempenho mensurável em resultado, custo, risco e experiência, não apenas popularidade.
- Prefira opções que contem recursos finitos e indiquem claramente quem responde pela decisão.
:::
