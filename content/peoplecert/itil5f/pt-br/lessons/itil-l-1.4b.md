---
id: itil-l-1.4b
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.4]
lang: pt-br
title: "Cocriação de valor na prática"
summary: "Aplicar cocriação de valor no uso do serviço, no feedback e em decisões conjuntas de melhoria."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Discover how value is co-created", "Value co-creation", "Digital product and service management concepts", "value creation"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Crise anual de inscrição em benefícios
Na primeira semana de inscrição em benefícios, os defeitos nos descontos em folha aumentam todo ano. Coordenadores de RH colam listas antigas de funcionários de planilhas legadas, gerentes aprovam alterações de cobertura depois do prazo e funcionários recebem **três** e-mails ambíguos. Ansiosos, reenviam escolhas duplicadas. O provedor de TI ajustou o desempenho do banco de dados **duas vezes**, mas a taxa de erros quase não mudou. Colocar a cocriação em prática exige uma rotina operacional conjunta, compromissos observáveis do consumidor, confirmações sem ambiguidade e ciclos rápidos de feedback compartilhado.
:::

## Projetar a prática do consumidor no serviço

A cocriação de valor falha quando as responsabilidades do consumidor permanecem informais, como “envie dados corretos com antecedência”. Em semanas intensas de campanha, equipes retornam aos velhos hábitos. Quando defeitos nos descontos chegam a **14 %**, ampliar a capacidade do banco de dados ou exigir que TI feche tickets mais rápido trata apenas um lado da relação. Para operacionalizar a cocriação, responsabilidades do consumidor precisam ser tão concretas, programadas e observáveis quanto os níveis de serviço do provedor.

Cada alavanca abaixo corrige uma falha específica entre RH, gerentes, funcionários e TI:

| Alavanca de cocriação | Ação do provedor | Ação do consumidor | Vazamento de valor evitado |
|---|---|---|---|
| **Ritmo combinado da campanha** | Publicar períodos de bloqueio e manter triagem de defeitos no mesmo dia | Aplicar corte de dados **T-48h** e nomear responsável pela pré-verificação de RH | Registros colados incorretos e aprovações atrasadas prejudicarem a folha |
| **Confirmações confiáveis** | Exibir um status final, data de vigência e caminho de correção sem ambiguidade | Informar a regra oficial de confirmação aos funcionários antes da abertura | Reenvios duplicados por ansiedade que sobrecarregam o suporte |
| **Feedback compartilhado rápido** | Compartilhar diariamente com RH as causas dos defeitos | Ajustar lembretes a gerentes e modelos de entrada na mesma semana | Apresentações trimestrais que chegam meses depois dos erros |
| **Métrica de resultado compartilhada** | Medir em conjunto inscrições corretas na primeira tentativa, não apenas tickets de TI | Assumir a parte de precisão dos dados na mesma métrica | Otimização local em que TI fecha tickets enquanto a precisão não muda |

### Registrar compromissos do consumidor no runbook operacional

Expectativas informais desaparecem sob pressão de campanha. Antes de abrir as inscrições, a pessoa responsável pelo serviço documenta três compromissos do consumidor junto aos SLAs técnicos:

1. **Portão de validação antes do envio:** A coordenação de RH nomeada executa verificações automáticas de formato e elegibilidade **48 horas** antes da abertura e resolve IDs de funcionário ausentes antes da importação em lote.
2. **Janela de aprovação de gerentes:** Gerentes concluem aprovações de cobertura antes do horário de bloqueio publicado, em vez de enviar exceções por e-mail à folha depois do fechamento.
3. **Regra de confirmação oficial única:** As comunicações de RH orientam funcionários a confiar no comprovante final do portal e usar o caminho publicado para editar uma seleção. Isso elimina reenvios duplicados causados por ansiedade.

Quando um dos lados deixa de cumprir uma etapa, o registro de defeitos anota o ponto exato da transferência, por exemplo, aprovação atrasada de gerente ou texto confuso na tela. Assim, as equipes corrigem o mecanismo em vez de trocar acusações depois do processamento da folha.

### Diagnosticar por que ajustes técnicos unilaterais param em 14 % de erros

Imagine que a organização responda aos defeitos apenas pela Engenharia de TI. A equipe amplia réplicas de leitura do banco, reduz timeouts da API e estabelece um SLA de fechamento de tickets de **4 horas**. A latência do servidor cai de **450 milissegundos para 120 milissegundos**. Ainda assim, os erros de desconto na primeira semana continuam em **14 %**. Servidores mais rápidos processam planilhas desatualizadas mais depressa. O SLA de fechamento também recompensa agentes que marcam tickets duplicados como “Resolvido (duplicado)”, sem corrigir a confirmação confusa que fez funcionários enviarem a solicitação três vezes.

A cocriação resolve o impasse alinhando quatro elementos:

- **Calendário comum e disciplina de bloqueio:** TI publica o corte do lote; RH nomeia uma pessoa para validar dados **48 horas** antes, evitando que linhas corrompidas entrem na fila da folha.
- **Feedback claro ao consumidor no momento da ação:** O portal substitui três e-mails conflitantes por uma confirmação única, com horário, ciclo de pagamento efetivo e um link “editar escolha”.
- **Responsabilidade conjunta pelas causas:** TI e RH usam uma taxonomia compartilhada: linha de origem desatualizada, aprovação de gerente atrasada, estado confuso da interface ou erro de cálculo.
- **Uma métrica conjunta de resultado:** Pessoa responsável pelo serviço de TI e liderança da campanha de RH acompanham inscrições corretas na primeira tentativa na reunião semanal. Nenhum lado declara sucesso enquanto a folha ainda apresenta erros.

## Laboratório interativo: transformar cocriação em rotina de operação

Tome duas decisões de governança consecutivas durante a revisão das inscrições. Elimine defeitos recorrentes e reconstrua a confiança dos funcionários.

```oca-lab
{
  "id": "itil-l-1-4b-cocreation-branch",
  "type": "branch",
  "title": "Tornar a cocriação de valor operacional na inscrição em benefícios",
  "prompt": "Tome duas decisões consecutivas de gestão de serviços para substituir ajustes técnicos unilaterais por cocriação efetiva entre provedor e consumidor.",
  "trademark": "Exercício ilustrativo de governança. ITIL é uma marca registrada da PeopleCert. A OpenCert Academy não é afiliada à PeopleCert nem endossada por ela.",
  "start": "s1",
  "nodes": {
    "s1": {
      "prompt": "Etapa 1: Após dois meses de ajustes nos servidores de TI, os erros na primeira semana continuam em 14 %. Os registros mostram que metade vem de planilhas antigas de RH e aprovações atrasadas, e metade de telas de confirmação confusas. O que a pessoa responsável pelo serviço deve propor?",
      "choices": [
        {
          "label": "Estabelecer rotina conjunta de campanha: cortes de dados escritos com verificador nomeado em RH, confirmações finais revisadas e análise semanal compartilhada de inscrições corretas na primeira tentativa",
          "outcome": "Rotina real de cocriação conjunta",
          "verdict": "best",
          "explain": "A cocriação de valor exige contribuições observáveis do provedor e do consumidor, conduzidas por uma métrica de resultado comum e um ciclo rápido de feedback.",
          "next": "s2"
        },
        {
          "label": "Pedir à Engenharia de TI mais capacidade de servidor e reduzir metas do SLA de fechamento de tickets de 8 horas para 4 horas",
          "outcome": "Otimização local unilateral",
          "verdict": "avoid",
          "explain": "Servidores e fechamento de tickets mais rápidos não impedem envios antigos do consumidor nem confirmações confusas. A precisão das inscrições continuará igual."
        }
      ]
    },
    "s2": {
      "prompt": "Etapa 2: Durante a campanha, uma pessoa desenvolvedora sugere remover o resumo final de confirmação para poupar 90 segundos no processamento em lote, embora funcionários deixem de ver qual envio é definitivo. O que a pessoa responsável deve decidir?",
      "choices": [
        {
          "label": "Aprovar a remoção para maximizar o processamento em lote no back-office",
          "outcome": "Reduz a confiança e gera trabalho duplicado",
          "verdict": "avoid",
          "explain": "Confirmações ambíguas em uma semana de folha que gera ansiedade fazem funcionários reenviar escolhas e procurar suporte. Confiança é parte central do valor percebido."
        },
        {
          "label": "Manter visível a confirmação final e inequívoca e medir se os envios duplicados diminuem",
          "outcome": "Protege a confiança no momento de uso",
          "verdict": "best",
          "explain": "Em momentos importantes, um estado final claro protege valor percebido e evita tickets duplicados com mais efeito do que poupar 90 segundos em uma tarefa de fundo."
        }
      ]
    }
  }
}
```

## Ler contornos e sinais de confiança

Cada contorno de processo aponta para o ponto em que a cocriação falhou. Quando a coordenação de RH mantém listas privadas de segurança ou funcionários telefonam para seu atendente favorito perguntando “minha alteração foi mesmo enviada?”, o caminho oficial falhou em utilidade, clareza ou confiança. Tratar essas ligações como impaciência ignora a evidência: depois de três e-mails ambíguos, é racional não saber qual desconto aparecerá no contracheque.

Durante ciclos de grande volume, faça uma **reunião semanal curta sobre defeitos**, em vez de esperar pelo comitê trimestral. Ao analisar juntos as causas mais frequentes, o provedor pode esclarecer uma tela e o consumidor corrigir um hábito de entrada na mesma semana.

### Fechar o ciclo de feedback em cinco dias úteis

Durante a campanha, a pessoa responsável pelo serviço de TI e a liderança de RH analisam diariamente um resumo com três números: **inscrições corretas na primeira tentativa**, **envios duplicados** e **exceções de envio atrasado**. No segundo dia, se **40** envios duplicados vierem de um rótulo confuso de uma categoria de benefício, TI altera a confirmação durante a noite. Na manhã seguinte, RH envia uma explicação dirigida aos gerentes afetados.

```text
Registro operacional de cocriação de inscrições (verificação da semana 1):
- Resultado comum:        inscrições corretas na primeira tentativa subiram de 86 % para 97 %
- Correção do provedor:   confirmação final única + data de vigência disponíveis antes do dia 3
- Correção do consumidor: pré-verificação T-48h de RH identificou 22 linhas antigas antes da importação
- Sinal de confiança:     reenvios duplicados por funcionários caíram 70 %
- Próxima revisão:        retrospectiva até 5 dias úteis após o encerramento da campanha
```

Depois das inscrições, as duas equipes fazem uma retrospectiva de **30 minutos** em até **cinco dias úteis**, enquanto os fatos estão frescos. As validações e os modelos de confirmação que funcionaram passam para o runbook anual padrão.

### Diferenciar opções semelhantes sobre itil-1.4

Questões sobre cocriação aplicada podem tentar atrair com ajustes técnicos rápidos ou metas internas mais rígidas para tickets:

- Rejeite respostas em que TI otimiza apenas velocidade do servidor ou SLA de fechamento, sem corrigir qualidade de dados, aprovações ou clareza de confirmação do consumidor.
- Prefira **compromissos observáveis do consumidor**, como verificadores nomeados, cortes de entrada e comunicação clara, junto com **feedback conjunto rápido** do provedor.
- Escolha uma **métrica de resultado compartilhada**, assumida pelos dois lados, em vez de KPIs departamentais separados de atividade.

:::predict Pense antes de conferir: por que medir a rapidez de resolução dos tickets de TI separadamente da precisão dos dados de RH pode manter os erros de inscrição sem mudança por anos?
Porque métricas separadas recompensam cada grupo por otimizar seu silo: TI fecha tickets mais rápido e RH conclui os envios, mas ninguém vê como transferências, aprovações tardias e confirmações confusas interagem. Uma **métrica de resultado compartilhada**, como inscrições corretas na primeira tentativa, obriga as duas partes a corrigir as causas juntas.
:::

:::exam-lens ITIL Foundation (Version 5), pontos práticos de itil-1.4
- Transforme cocriação em **ações observáveis do consumidor** (cortes, verificadores e aprovações) combinadas com ações do provedor (confirmações claras e triagem rápida de defeitos).
- Prefira **ciclos de feedback conjuntos e curtos**, orientados por uma métrica comum, a relatórios departamentais separados e lentos.
- Trate **contornos de processo** e **perda de confiança** em estados finais ambíguos como feedback de projeto, não como erro do usuário.
:::
