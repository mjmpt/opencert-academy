---
id: pmp-l-prc-6b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-6]
lang: pt-br
title: "Planejar e gerenciar finanças: controlar gastos e prever"
summary: "Monitore variações financeiras, trabalhe com governança e projete o custo final com valor agregado."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "New PMP exam (PMI)"
    checked: 2026-12-11
    expect: ["July 2026"]
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["People 33%", "Process 41%"]
  - url: https://www.pmi.org/blog/earned-value-management
    title: "Earned Value Management: Reading the Numbers (PMI)"
    checked: 2026-12-23
    expect: ["Estimate at completion (EAC)", "Cost Performance Index (CPI)"]
  - url: https://www.pmi.org/learning/library/make-earned-value-work-project-6001
    title: "How to make earned value work on your project (PMI)"
    checked: 2026-12-23
    expect: ["Estimate at Completion (EAC)", "To Complete Performance Index"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário do projeto
Dezoito meses após o início da obra do laboratório, o relatório mensal alerta problemas. O trabalho planejado do período devia custar 100000, agregou valor de 85000 e gastou 95000. O orçamento total ao término (BAC) é 400000 para o escopo medido. O risco de solo se materializou e preços de equipamento oscilaram. O comitê financeiro pergunta se será necessária mais verba, quem a libera e se o desempenho se recupera ou deve ser previsto honestamente. O gerente precisa monitorar variações pela governança, gerir reservas pelas regras e apresentar previsão acionável ao comitê.
:::

## Controle de gastos e previsão de término

### Análise de variação separa efeitos de custo, prazo e escopo

**Análise de variação separa efeitos de custo, prazo e escopo**: monitorar variações financeiras começa decompondo causas. Variação de custo (CV) compara valor agregado ao custo real: 85000 menos 95000 = -10000, indicando que o trabalho executado custou mais do que agregou. Variação de cronograma (SV) compara agregado ao planejado: 85000 menos 100000 = -15000, menos trabalho entregue que o previsto. Estouro com entrega completa sugere eficiência ou preço; menor gasto com entrega baixa sugere atraso. Ambas negativas aqui indicam causa composta: solo atrasou a obra e encareceu execução, pedindo respostas distintas para custo e prazo.

Avalie análises verificando se variações de custo e prazo aparecem separadas com causas nomeadas.

### Índices transformam variação em sinais comparáveis

**Índices transformam variação em sinais comparáveis**: CPI divide valor agregado por custo real: 85000 / 95000 = 0.895, indicando cerca de 0.89 de valor agregado por unidade gasta. SPI divide agregado por planejado: 85000 / 100000 = 0.850. Índices abaixo de um confirmam ineficiência em formato comparável entre períodos e pacotes. A tendência pesa tanto quanto o nível: três meses perto de 0.89 estabelecem padrão improvável de correção espontânea, justificando prever na eficiência atual em vez de torcer por reversão.

Avalie reportes verificando se CPI e SPI são calculados, acompanhados em tendência e explicados com causas.

### Previsão aplica desempenho honestamente ao trabalho restante

**Previsão aplica desempenho honestamente ao trabalho restante**: estimar custo final projeta eficiência atual sobre o trabalho restante. EAC pelo índice de custo é BAC dividido por CPI: 400000 / (85000/95000) ≈ 447059. ETC é essa previsão menos gasto realizado: 447059 − 95000 ≈ 352059. VAC é 400000 − 447059 ≈ -47059, estouro previsto na eficiência atual. Se o risco de solo encerrou e o restante tem outro perfil, monte um ETC ascendente documentado (escopo restante aceito, pedidos abertos, reajustes, testes e encerramento) e calcule EAC = AC + ETC. Compare ambos os métodos explicando qual representa melhor o restante. Qualquer mudança de linha base exige aprovação via controle de mudanças.

Avalie previsões verificando se EAC, ETC e VAC constam com a premissa de eficiência explícita.

### Reservas e governança transformam previsões em decisões

**Reservas e governança transformam previsões em decisões**: monitorada pela governança, a previsão aciona decisões de reserva pelas regras. Risco precificado de solo usa contingência retida exatamente para esse fim, liberada pelo conselho do projeto com registro anexado. Estouro residual além da contingência vai ao comitê financeiro como decisão de reserva de gestão, redução de escopo ou refinanciamento. Apresente índices, previsão, saldos e opções valoradas juntos. Controle financeiro termina em decisão governada, não gráfico vermelho sem consequência.

Avalie o fechamento verificando se liberações de reserva e decisões de verba constam vinculadas à previsão geradora.

## Interpretação de variações com valor agregado

Apresente ao comitê financeiro variação, índices, previsão e decisão de reserva do laboratório.

1. Calcule variações de custo e cronograma separadas para o período nomeando causas compostas.
2. Calcule CPI e SPI, mostre tendência trimestral e anexe causas no pacote.
3. Projete EAC, ETC e VAC na eficiência atual declarando a premissa no documento.
4. Exiba saldos de contingência e reserva de gestão com regras de liberação junto à previsão.
5. Ofereça opções governadas: liberar reservas, reduzir escopo, resequenciar ou refinanciar, todas orçadas.
6. Registre a decisão do comitê e atualize linha de base e plano de controle.

```text
pacote do comitê financeiro (extrato, mês 18)
PV 100000, EV 85000, AC 95000, BAC 400000
CV -10000 (85000-95000), SV -15000 (85000-100000)
CPI 85000/95000 = 0.895, SPI 85000/100000 = 0.850
EAC 400000/(85000/95000) ≈ 447059, ETC 352059, VAC -47059
decisão pedida: liberar contingência de solo, decisão do comitê sobre o residual
```

O pacote entrega aritmética auditável rapidamente. Variações separadas mostram o problema de solo atrasando e encarecendo ao mesmo tempo, apontando para remediação específica. Previsão na eficiência demonstrada evita falsa tranquilidade e saldos de reserva junto à previsão transformam a reunião em governança real.

| Sinal | Valor | Significado |
|---|---|---|
| Variação de custo | -10000 | Agregou menos que gastou |
| CPI | 0.895 | Abaixo de 1, custo ineficiente |
| Estouro previsto | Cerca de 47059 | VAC na eficiência atual |

## Erros comuns a evitar

- **Um único número vermelho misturado.** Oculta se deve corrigir custo, prazo ou ambos.
- **Esquecer tendências.** Um mês isolado sem série convida previsões baseadas em torcida.
- **Prever eficiência planejada.** Supor recuperação mágica esconde estouros até zerar reservas.
- **Gastar reservas informalmente.** Liberações sem registro destroem a lógica das reservas.
- **Reportar sem decisão.** Gráficos vermelhos sem opções desperdiçam reuniões do comitê.

```oca-walkthrough
{
  "id": "pmp-l-prc-6b-evm-control",
  "mode": "flow",
  "platform": "PMI Financial Control",
  "title": "Ciclo de controle por valor agregado e previsão de custos",
  "caption": "Comparando desempenho planejado, agregado e real para prever o custo total do projeto.",
  "trademark": "Simulação de cenário ilustrativa baseada no PMP Examination Content Outline (atualização de julho de 2026). PMP e PMI são marcas registradas da Project Management Institute, Inc. A OpenCert Academy não é afiliada nem endossada pelo PMI.",
  "nodes": [
    {
      "id": "base",
      "label": "Linha de base de custo",
      "sub": "PV e BAC"
    },
    {
      "id": "ev",
      "label": "Medir trabalho",
      "sub": "EV vs AC"
    },
    {
      "id": "var",
      "label": "Índices de variação",
      "sub": "CPI e SPI"
    },
    {
      "id": "fc",
      "label": "Prever e agir",
      "sub": "EAC, VAC e mudanças"
    }
  ],
  "steps": [
    {
      "label": "1. Orçamento em linha de base",
      "note": "Acompanhe Valor Planejado (PV) ao longo do tempo somando o Orçamento ao Término (BAC).",
      "activeNodes": [
        "base"
      ]
    },
    {
      "label": "2. Capturar realizados",
      "note": "Compare Valor Agregado (EV do trabalho concluído) contra Custo Real (AC) pago.",
      "activeNodes": [
        "ev"
      ]
    },
    {
      "label": "3. Analisar índices",
      "note": "CPI = EV/AC (< 1 indica acima do orçamento); SPI = EV/PV (< 1 indica atraso).",
      "activeNodes": [
        "var"
      ]
    },
    {
      "label": "4. Reprever",
      "note": "Calcule Estimativa ao Término (EAC) e proponha ações corretivas antes de esgotar reservas.",
      "activeNodes": [
        "fc"
      ]
    }
  ]
}
```

:::predict No meio do projeto, `EV = $400k`, `AC = $500k` e `PV = $400k`. O que indicam `CPI` e `SPI`?
`CPI = EV / AC = 0.80` (acima do orçamento: agrega \$0.80 de valor por \$1.00 gasto) e `SPI = EV / PV = 1.00` (no prazo). Foque correção em eficiência de custo e recalcule a **EAC** imediatamente.
:::

:::warning Não presuma que estouros iniciais se corrigem sozinhos
CPI acumulado baixo é alerta, não lei universal sobre quando o desempenho se estabiliza. Artigos da biblioteca do PMI debatem observações históricas sobre estabilização do CPI, mas não garantem que este laboratório siga o padrão. Compare vários períodos consistentes, confirme corte contábil e inspecione trabalho restante antes de escolher a previsão.
:::

### Combinação de valor agregado com realidade operacional

Métricas quantitativas como `CPI`, `SPI` e `EAC` sinalizam desvios rápido, mas números sozinhos nunca explicam causa raiz. Junte tendências com relatos da equipe, fornecedores e logs de escopo para corrigir gargalos reais em vez de mascarar sintomas.

Ao avaliar opções em cenários, identifique primeiro o ambiente (preditivo, adaptativo ou híbrido) e o limite de governança aplicável. Compare ações frente às linhas de base, acordos e evidências verificadas para escolher o passo proativo e ético que protege valor, registrando decisão, responsável e data de revisão.

:::exam-lens O que o ECO de julho de 2026 avalia
- Decompor variações em efeitos de custo e prazo com causas.
- Calcular e acompanhar tendência de CPI e SPI com explicações à governança.
- Prever EAC, ETC e VAC em premissas declaradas de eficiência.
- Rotear liberações de reserva e decisões de verba pela governança com registros.
:::

## Notas sobre as fontes

A [visão geral de valor agregado do PMI](https://www.pmi.org/blog/earned-value-management) define as medidas comuns e apresenta EAC como projeção na eficiência atual. O [artigo prático do PMI](https://www.pmi.org/learning/library/make-earned-value-work-project-6001) discute medição de progresso, premissas de previsão e observações históricas de CPI. Trate essas observações como contexto de investigação, não garantia para este projeto.
