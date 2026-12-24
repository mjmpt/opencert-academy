---
id: pmp-l-prc-7b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-7]
lang: pt-br
title: "Planejar e otimizar a qualidade: custo, conformidade e melhoria"
summary: "Gerencie custo da qualidade, garanta conformidade regulatória e impulsione melhoria contínua a partir das revisões."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["People 33%", "Process 41%", "Business Environment 26%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "PMP exam update and domain weights (PMI)"
    checked: 2026-12-12
    expect: ["Business Environment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário do projeto
Um ano após o relançamento do painel, o líder de qualidade revisa o livro de custos. Revisões preventivas e testes de avaliação custam 50000 por ano. Falhas internas pegas antes do release custam 45000 em retrabalho. Falhas externas chegando a hospitais custam 60000 em suporte, créditos e uma multa contratual. Uma auditoria regulatória acha registros de calibração completos, mas histórico de mudanças guardado em trocas de e-mail em vez do sistema controlado. O líder precisa otimizar o custo da qualidade, fechar a lacuna de arquivamento e converter revisões em melhorias que reduzam o custo total em vez de apenas adicionar peso ao processo.
:::

## Custo da qualidade, conformidade e melhoria

### Custo da qualidade torna a otimização um problema numérico

**Custo da qualidade torna a otimização um problema numérico**: custo da qualidade soma prevenção, avaliação, falha interna e falha externa para otimizar gastos com números em vez de opiniões. O livro registra prevenção 20000, avaliação 30000, falha interna 45000 e falha externa 60000, somando 155000 ao ano. Falha externa domina, indicando subinvestimento em prevenção e avaliação apesar do custo visível delas. Deslocar 15000 para revisões de desenho e testes automatizados de reconstrução tende a cortar falhas internas e externas acima do gasto adicionado. A regra é marginal: invista a próxima unidade onde mais cai o custo total e pare quando prevenir superar a falha evitada. Sem o livro, debates sobre qualidade trocam anedotas enquanto a categoria mais cara fica escondida.

Avalie custo da qualidade verificando se as quatro categorias estão somadas e o próximo gasto busca redução marginal.

### Sustentabilidade entra no custo da qualidade

**Sustentabilidade entra no custo da qualidade**: custos incluem desperdício e retrabalho além das faturas diretas. Releases rejeitados queimam tempo clínico hospitalar, corridas repetidas gastam reagentes e correções emergenciais geram risco de incidente. Por isso revisões registram efeitos de sustentabilidade ao lado do dinheiro: corridas repetidas evitadas, energia poupada em recompilações e horas clínicas devolvidas. Essas entradas fortalecem casos de prevenção que licenças isoladas subestimam e privilegiam verificações automatizadas baratas frente a ciclos manuais que desgastam especialistas escassos. Qualidade otimizada protege pacientes, orçamento e equipe ao mesmo tempo.

Avalie sustentabilidade verificando se desperdício evitado e horas aparecem junto aos valores financeiros no livro de qualidade.

### Conformidade regulatória exige evidência controlada, não e-mail

**Conformidade regulatória exige evidência controlada, não e-mail**: conformidade falha em silêncio quando evidências vivem em locais sem controle. Os registros de calibração estavam completos na substância, mas o histórico de mudanças em trocas de e-mail não permitia confiança auditável. A correção é sistêmica: definir local controlado por tipo de registro, migrar o histórico, restringir direitos de edição e incluir checagem de arquivo no portão de release. Em setores regulados o registro é parte do produto, pois hospitais e reguladores agem sobre o histórico tanto quanto sobre a leitura atual.

Avalie conformidade verificando se um auditor amostra registros controlados diretamente sem pedir exportações de e-mail.

### Melhoria contínua vem da evidência das revisões

**Melhoria contínua vem da evidência das revisões**: achados de revisão geram melhoria quando viram mudanças com dono e efeito esperado em custo. Aqui nascem três ações: checagem automatizada de cores no pipeline, checagem de arquivo de calibração no portão e orientação de escala baseada em gráfico de controle. Cada melhoria declara a categoria de falha que ataca e qual linha do livro deve cair no próximo ano. Aposentar ferramentas que não dão mais retorno mantém o sistema proporcional conforme o padrão de falhas muda.

Avalie melhoria verificando se achados viram ações com dono visando uma categoria nomeada de custo.

## Comparação entre custos de prevenção e custos de falha

Otimize o custo da qualidade do painel, feche a lacuna de conformidade e converta revisões em ações de melhoria.

1. Some o custo da qualidade por categoria e destaque a falha dominante no total.
2. Mova verba para prevenção e avaliação onde a redução marginal de falha supere o gasto adicionado.
3. Inclua desperdício, corridas repetidas e horas clínicas junto aos valores monetários no livro.
4. Migre histórico de mudanças ao sistema controlado com controle de acesso e checagem de portão.
5. Converta achados de revisão em melhorias com dono atacando categoria específica de custo.
6. Remeça o livro no próximo trimestre e aposente atividades de qualidade sem retorno.

```text
livro de custo da qualidade (extrato, anual)
prevenção 20000, avaliação 30000, falha interna 45000, falha externa 60000
total 155000, falha externa é 39 por cento do total
decisão: somar 15000 em prevenção, checagens automatizadas de cor e reconstrução
sustentabilidade: corridas repetidas evitadas e horas clínicas por release
conformidade: histórico migrado, checagem de arquivo ativa no portão
```

O livro transforma otimização em aritmética. Falha externa de 60000 frente a 50000 em prevenção e avaliação comprova que o equilíbrio atual compra falha a preço alto. O ajuste de 15000 ataca diretamente o gasto dominante e será testado pela nova medição trimestral.

| Categoria | Custo | Sinal de otimização |
|---|---|---|
| Prevenção + avaliação | 50000 | Subfinanciada frente às falhas |
| Falha interna | 45000 | Retrabalho ainda alto |
| Falha externa | 60000 | Dominante, atacar primeiro |

## Onde os planos de projeto falham

- **Debater qualidade sem livro de custos.** Anedotas protegem hábitos enquanto o custo dominante se esconde.
- **Mais prevenção em tudo.** Gastar além do retorno marginal sobe o custo total.
- **Conformidade por e-mail.** Conteúdo certo em local sem controle ainda falha na auditoria.
- **Revisões que só arquivam achados.** Resultados sem ação viram teatro de atas.
- **Ignorar custos de desperdício.** Retrabalho e repetições pertencem à economia da qualidade.

:::predict Finanças questiona por que o projeto orça tempo extra para testes automatizados, revisão por pares e checagem de viés de IA antes de lançar. Como o Custo da Qualidade (COQ) justifica?
Custos de prevenção e avaliação (custo de conformidade) são bem menores que **custos de falha** internos e externos (retrabalho, quedas em produção, multas regulatórias, perda de clientes e dano reputacional) quando defeitos escapam.
:::

:::warning Verifique conformidade junto com defeitos de produto
Um entregável pode passar em todo teste funcional e falhar em acessibilidade, privacidade ou sustentabilidade. Inclua critérios de conformidade explicitamente nos checklists e auditorias de qualidade.
:::

### Equilíbrio entre orçamento de prevenção e risco

Ajuste o investimento em qualidade proporcionalmente ao custo da falha. Dispositivos de segurança do paciente ou livros financeiros regulados exigem verificação rigorosa, rastreabilidade e auditorias independentes, enquanto protótipos internos admitem checagens mais leves sem abrir mão de segurança e privacidade.

### Feche a lacuna de auditoria e teste o investimento em qualidade

O líder de qualidade detém o livro de custos e o registro de ações corretivas; o gerente de releases detém a checagem de arquivo no sistema controlado; e o custodiante de calibração migra o histórico dos e-mails antes do próximo portão. O controle de acesso impede edições sem rastro, permitindo que o auditor amostre direto no sistema controlado sem pedir exportações de e-mail.

O livro é a linha base: 20,000 prevenção + 30,000 avaliação, 45,000 falha interna e 60,000 falha externa (total anual 155,000). O líder pode deslocar 15,000 para revisão de desenho e reconstrução automatizada, sem alegar economia antes de observar resultados reais. Na próxima revisão trimestral, compare as quatro categorias frente à linha base: se a redução somada de falhas internas e externas não superar os 15,000 adicionados, revise a intervenção em vez de mantê-la apenas por ter sido aprovada. Registre cada achado com dono, prazo, categoria-alvo e próxima data de medição.

:::exam-lens O que o ECO de julho de 2026 avalia
- Somar as quatro categorias do custo da qualidade otimizando na margem.
- Incluir desperdício, retrabalho e tempo clínico junto à sustentabilidade.
- Manter evidências de conformidade em sistemas controlados amostrados diretamente.
- Converter achados em melhorias com dono em categorias nomeadas e medir de novo.
:::
