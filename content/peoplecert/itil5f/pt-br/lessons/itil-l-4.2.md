---
id: itil-l-4.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-4.2]
lang: pt-br
title: "Os sete princípios orientadores"
summary: "Explique os sete princípios orientadores e como eles interagem nas decisões."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["ITIL Guiding Principles", "make better decisions"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["The guiding principles that inform practical decision-making", "The practices that enable digital product and service delivery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Os sete princípios orientadores
Um serviço compartilhado financeiro introduz conciliação automatizada de faturas. Uma equipe cita o princípio de foco no valor para justificar um processo mais rápido, outra cita manter as coisas simples para defender as verificações manuais antigas e uma terceira avisa que o progresso precisa ser visível antes que os auditores aceitem as economias. O responsável pelo serviço precisa dos sete princípios declarados claramente, com orientação sobre qual princípio lidera em qual situação e como os conflitos são resolvidos sem transformar princípios em slogans para projetos favoritos.
:::

## O que você precisa saber

### Sete princípios direcionam sem roteirizar

Os sete princípios orientadores são: foque no valor (focus on value), comece onde você está (start where you are), avance iterativamente com retorno (progress iteratively with feedback), colabore e promova visibilidade (collaborate and promote visibility), pense e trabalhe de forma holística (think and work holistically), mantenha simples e prático (keep it simple and practical) e otimize e automatize (optimise and automate). Eles orientam decisões em vez de prescrever etapas para cada tarefa. Um princípio lidera quando o cenário enfatiza sua preocupação, enquanto os outros princípios permanecem como verificações. As opções do exame frequentemente citam um princípio corretamente e os outros seis incorretamente, então cada princípio precisa de redação exata na memória.

Memorize os sete nomes exatamente e associe um comportamento observável a cada um. A velocidade de reconhecimento importa porque a redação do cenário varia enquanto os nomes dos princípios permanecem estáveis.

### Princípios interagem como um conjunto

Decisões reais raramente honram um princípio isoladamente. Automação sem visibilidade preocupa auditores. Simplificação sem análise do ponto de partida pode quebrar controles que existem por razões legais. Iteração sem pensamento holístico pode acelerar uma etapa enquanto sobrecarrega parceiros financeiros a jusante. A habilidade é sequenciar: liderar com o princípio que corresponde ao risco dominante e depois aplicar os princípios restantes como restrições e medidas.

Quando dois princípios parecem entrar em conflito, procure a opção que os sequencia com retorno e visibilidade. Absolutismo de princípio único é um padrão confiável de resposta errada.

### Princípios se tornam hábitos por meio de rotinas

Princípios orientadores mudam pouco como cartazes. Eles mudam o comportamento quando rotinas os invocam: revisões de planejamento perguntam o que valor significa para quem, revisões de arquitetura perguntam o que o estado atual sustenta e revisões de melhoria perguntam que retorno chegou. Equipes que incorporam verificações de princípios em cerimônias existentes obtêm o benefício sem burocracia extra. Equipes que recitam princípios anualmente e decidem por hábito não obtêm nenhum dos dois.

Procure princípios dentro de decisões e revisões recorrentes. Quadros de parede sem rotinas são decoração.

### Princípios se conectam ao sistema de valor

Princípios ficam acima da governança e das práticas como orientação de decisão. A governança define limites dentro dos quais escolhas lideradas por princípios operam. As práticas fornecem métodos comprovados que os princípios ajudam a selecionar e adaptar. A melhoria contínua testa escolhas lideradas por princípios contra resultados e revisa hábitos. Esse posicionamento explica por que princípios aparecem ao mesmo tempo em respostas sobre estratégia, governança e melhoria.

Classifique uma ação de princípio como direção, e não como execução. Escolher pilotar com retorno é governança liderada por princípio sobre o trabalho, enquanto executar o piloto é atividade da cadeia de valor.


## Como funciona na prática

Aplique todos os sete princípios à decisão de conciliação de faturas e escreva a justificativa de sequenciamento.

1. Foque no valor: defina economias aceitas por auditores e ganho de tempo de ciclo em termos do consumidor.
2. Comece onde você está: inventarie verificações atuais, exceções e especialização da equipe antes de redesenhar.
3. Avance iterativamente: faça um piloto em uma família de faturas com retorno antes da implantação em toda a frota.
4. Colabore e promova visibilidade: publique as medidas do piloto para financeiro, auditoria e fornecedores.
5. Pense e trabalhe de forma holística: inclua risco de pagamento, relações com fornecedores e picos de fim de mês.
6. Mantenha simples e prático e depois otimize e automatize apenas as etapas estáveis e comprovadas.

```text
Piloto de conciliação de faturas com os 7 princípios
- Valor: encurtar o prazo de pagamento sem gerar exceções de auditoria.
- Ponto de partida: das 19 etapas observadas, manter 6 verificações legais e eliminar 7 aprovações redundantes.
- Iteração e visibilidade: testar 1 categoria de fornecedor por 14 dias e abrir o registro diário de exceções à auditoria.
- Visão do todo e otimização: padronizar o recebimento de PDFs antes de configurar a conciliação por RPA.
```

A equipe pode retirar aprovações repetidas sem perder os controles exigidos por lei. Ao final dos 14 dias, compare o prazo de pagamento e as exceções de auditoria com os dados anteriores. Se a leitura do PDF falhar em um fornecedor, corrija a entrada antes de ampliar a automação. Assim, a regra de conciliação recebe dados consistentes.

| Princípio | Comportamento observável | Verificação em conjunto |
|---|---|---|
| Foque no valor | Medidas de resultado primeiro | Inclua o custo do consumidor |
| Comece onde você está | Inventarie a realidade atual | Reutilize forças comprovadas |
| Avance iterativamente | Piloto com retorno | Amplie a visibilidade |
| Colabore e promova visibilidade | Medidas e decisões compartilhadas | Visão holística do resultado |
| Pense e trabalhe de forma holística | Fluxo completo considerado | Etapas simples e práticas |
| Mantenha simples e prático | Remova etapas desnecessárias | Automatize trabalho estável |
| Otimize e automatize | Automatize etapas comprovadas | Retorno após a mudança |


:::predict Antes de conferir: a TI quer implantar RPA imediatamente em um processo manual de aprovação de faturas com 19 etapas, 35% de retrabalho e três assinaturas gerenciais redundantes. Quais dois princípios mostram que a sequência está errada?
**Mantenha simples e prático** e **Otimize e automatize**. Simplifique o fluxo e trate as causas dos 35% de retrabalho antes de automatizá-lo. Automatizar um processo defeituoso apenas reproduz erros mais depressa.
:::

:::warning Armadilhas comuns
- **Memorizar slogans sem comportamento.** Cenários de exame testam ação observável, e não recitação.
- **Permitir que um princípio vete todos os outros.** Princípios interagem, então sequenciamento geralmente vence absolutismo.
- **Automatizar antes de simplificar.** Automatizar um processo confuso preserva a confusão em velocidade maior.
- **Ocultar resultados do piloto.** A visibilidade é o que permite que auditores e parceiros confiem na iteração.
- **Ignorar o ponto de partida.** Controles atuais podem existir por razões legais que o desenho deve respeitar.



:::


:::exam-lens ITIL Foundation (Version 5), objetivo itil-4.2
- Recite os sete princípios exatamente e associe um comportamento a cada nome.
- Lidere com o princípio que corresponde ao risco dominante e depois aplique os restantes como verificações.
- Sequencie simplificação antes de automação em cenários de eficiência.
- Use visibilidade e retorno para resolver conflitos de princípios.
:::

## Resumo

- **Sete princípios direcionam sem roteirizar**: Os sete princípios orientadores são: foque no valor, comece onde você está, avance iterativamente com retorno, colabore e promova visibilidade, pense e trabalhe de forma holística, mantenha simples e prático e otimize e automatize.
- **Princípios interagem como um conjunto**: Decisões reais raramente honram um princípio isoladamente.
- **Princípios se tornam hábitos por meio de rotinas**: Princípios orientadores mudam pouco como cartazes.
- **Princípios se conectam ao sistema de valor**: Princípios ficam acima da governança e das práticas como orientação de decisão.
