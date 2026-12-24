---
id: pmp-l-prc-8b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-8]
lang: pt-br
title: "Planejar e gerenciar cronograma: analisar e controlar"
summary: "Execute o plano de gestão do cronograma, analise variações e recupere o caminho crítico."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["People 33%", "Process 41%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "New PMP exam (PMI)"
    checked: 2026-12-11
    expect: ["July 2026"]
  - url: https://www.pmi.org/learning/library/schedule-101-basic-best-practices-6701
    title: "Scheduling 101 (PMI)"
    checked: 2026-12-24
    expect: ["longest path through the project", "critical path"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário do projeto
No fim da semana de status 30, a equipe de ampliação do terminal analisa dois atrasos de caminho. A fabricação dos guindastes prevê término na semana 30. O envio leva seis semanas. O reforço e prontidão do cais é um predecessor paralelo, também planejado para terminar na semana 36, mas sua previsão atual é semana 38, duas semanas atrasado. A montagem só pode iniciar após envio e prontidão do cais, leva seis semanas e é seguida por duas semanas de comissionamento. Dragagem e berço formam um caminho separado de 42 semanas com entrega três dias úteis atrasada. O portão aprovado de comissionamento é a semana 48. Use cinco dias úteis por semana, vínculos término-início, sem antecipações ou esperas e sem nivelamento de recursos neste modelo simplificado. O gerente precisa distinguir folga de rede de margem até o portão.
:::

## Análise de variações e controle do cronograma

### Análise de caminho crítico mostra onde o atraso realmente morde

**Análise de caminho crítico mostra onde o atraso realmente morde**: analisar variações começa pela lógica de rede, não pela atividade atrasada mais ruidosa. A precedência é explícita: fabricação de guindastes termina semana 30 e envio segue até semana 36. Reforço e prontidão do cais é predecessor paralelo com término base semana 36 e previsão atual semana 38. Montagem espera ambos os predecessores, começando semana 38, terminando semana 44, e comissionamento termina semana 46. A linha de base aprovada era 30 + 6 + 6 + 2 = 44 semanas. Agora o ramo atrasado de prontidão do cais controla a previsão na semana 46. Envio tem duas semanas, ou 10 dias úteis, de folga relativa de rede frente ao cais. A previsão ainda atende o portão semana 48 com duas semanas, ou 10 dias úteis, de margem. O atraso consumiu metade da margem original de 20 dias úteis sem mover o portão externo. Outros 10 dias úteis consumiriam o resto e chegariam exatamente ao portão; mais atraso o violaria sem recuperação ou mudança aprovada. O atraso de três dias da dragagem está no outro caminho e não altera a previsão controladora enquanto sua folga for positiva.

Avalie a análise verificando se o impacto do atraso é calculado pela rede, caminho por caminho.

### Folga é propriedade compartilhada gasta com deliberação

**Folga é propriedade compartilhada gasta com deliberação**: reporte folga sempre contra referência nomeada. No caminho de guindaste e cais, a previsão semana 46 fica 10 dias úteis antes do portão semana 48. O envio termina semana 36, duas semanas antes do cais na semana 38, tendo 10 dias úteis de folga relativa. São medidas distintas: folga antes do portão e folga antes de a sucessora iniciar. No caminho de berço, base semana 42 mais três dias úteis dá previsão semana 42.6, com 27 dias úteis até o portão semana 48 e 17 dias úteis relativos ao término controlador semana 46. O atraso consome três dias de cada medida do berço.

Avalie gestão de folga verificando se o consumo é acompanhado por caminho com limites de alerta.

### Opções de recuperação são precificadas contra o portão

**Opções de recuperação são precificadas contra o portão**: recuperar um portão ameaçado exige escolher entre resequenciamento, recursos extras, faseamento de escopo e mudança aceita de data, precificando custo, risco e qualidade. Como a previsão atual é semana 46, não afirme que o portão já se moveu. Avalie segundo turno no cais, preparação paralela de engenharia/inspeção que respeite a lógica ou comissionamento em fases. Paralelismo não pode iniciar montagem antes de ambos os predecessores terminarem; comprimir sem avaliar cura do concreto repete o erro original.

Avalie recuperação verificando se opções citam efeito no portão, custo e risco de qualidade antes de pedir decisão.

### Executar o plano mantém a variação visível toda semana

**Executar o plano mantém a variação visível toda semana**: atualizações semanais por inícios e términos reais, recálculo de rede e reporte frente a limites mantêm o cronograma vivo. Duas semanas previstas de atraso no cais excedem o limite de escalonamento de cinco dias úteis. Na semana 30 a equipe registra semana 38, checa envio e recursos e escala os 10 dias úteis restantes de margem até o portão. Mudanças na linha de base ocorrem apenas por controle de mudanças preservando a variação original para lições aprendidas.

Avalie execução verificando se recálculo semanal move decisões de recuperação em um ciclo após violação de limite.

## Uso seguro de compressão e execução rápida

Analise a variação do terminal na semana trinta e prepare opções precificadas de recuperação para o portão de comissionamento.

1. Recalcule a rede a partir dos realizados e calcule comprimentos para achar o caminho crítico.
2. Aloque atrasos de cais e dragagem aos respectivos caminhos informando efeitos separados.
3. Acompanhe consumo de folga por caminho colocando caminhos quase críticos em alerta.
4. Precifique opções: turno noturno, preparação paralela, comissionamento em fases e mudança de data.
5. Apresente opções a operações portuárias com custo, risco, qualidade e folga.
6. Registre a recuperação escolhida, atualize previsões semanalmente e preserve o histórico base.

```text
checagem de caminho crítico (extrato trabalhado)
data de status: fim da semana 30; portão aprovado de comissionamento: semana 48
calendário: 5 dias úteis/semana; vínculos término-início; sem esperas/antecipações; sem nivelamento
fabricação dos guindastes: término semana 30; envio: 6 semanas, término semana 36
reforço/prontidão do cais: término base semana 36; previsão atual semana 38, 2 semanas atrasado
montagem espera envio e cais pronto; 6 semanas da semana 38 à semana 44
comissionamento: 2 semanas; término controlador atual semana 46
caminho controlador base: 30 + max(6 envio, 6 cais pronto) + 6 montagem + 2 comissionamento = 44 semanas
margem base ao portão: 48 - 44 = 4 semanas = 20 dias úteis
margem atual ao portão: 48 - 46 = 2 semanas = 10 dias úteis; atraso consumiu 10 de 20 dias
mais 10 dias úteis atingem semana 48; atraso adicional viola portão sem recuperação/mudança
folga relativa ramo envio: semana 38 - semana 36 = 2 semanas = 10 dias úteis
caminho do berço: base semana 42 + 3 dias úteis = previsão semana 42.6
folga do berço ao portão: 48 - 42.6 = 5.4 semanas = 27 dias úteis
folga relativa do berço: 46 - 42.6 = 3.4 semanas = 17 dias úteis
```

O cálculo mostra o atraso do cais consumindo metade da margem original mantendo intacto o marco externo da semana 48. Envio e cais são paralelos, então duas semanas entre seus términos são folga relativa do envio. O berço tem 27 dias úteis até o portão e 17 relativos à semana 46.

| Caminho | Duração | Efeito no portão |
|---|---|---|
| Envio e cais pronto em paralelo | Envio semana 36, cais semana 38 | Ramo envio tem 10 dias úteis de folga relativa |
| Montagem e comissionamento | Início semana 38, fim semana 46 | Restam 10 dias úteis até portão semana 48 |
| Obras de berço | Base semana 42, previsão semana 42.6 | 17 dias úteis relativos, 27 até o portão |
| Incrementos de software | Alinhados à integração | Protegidos por opção de fases |

## Erros comuns a evitar

- **Atender primeiro o atraso mais ruidoso.** Atenção segue reclamações em vez da lógica de rede.
- **Gastar folga em silêncio.** Consumo não rastreado torna críticos caminhos saudáveis sem aviso.
- **Recuperar sem precificar.** Comprimir sem medir custo troca risco de prazo por falha de qualidade.
- **Atualizar só por mês.** Violações descobertas tarde perdem a janela barata de recuperação.
- **Refazer linha de base para esconder desvíos.** Apagar datas originais destrói responsabilidade e aprendizado.

```oca-walkthrough
{
  "id": "pmp-l-prc-8b-schedule-control",
  "mode": "flow",
  "platform": "PMI Schedule Control",
  "title": "Fluxo de monitoramento de caminho crítico e compressão de cronograma",
  "caption": "Protegendo marcos acompanhando folga, variação e opções controladas de compressão.",
  "trademark": "Simulação de cenário ilustrativa baseada no PMP Examination Content Outline (atualização de julho de 2026). PMP e PMI são marcas registradas da Project Management Institute, Inc. A OpenCert Academy não é afiliada nem endossada pelo PMI.",
  "nodes": [
    {
      "id": "cp",
      "label": "Caminho crítico",
      "sub": "Folga de caminho e portão"
    },
    {
      "id": "var",
      "label": "Variação de cronograma",
      "sub": "Real vs linha de base"
    },
    {
      "id": "comp",
      "label": "Opções de compressão",
      "sub": "Compressão ou paralelismo"
    },
    {
      "id": "upd",
      "label": "Refazer base / monitorar",
      "sub": "Checagens de risco e custo"
    }
  ],
  "steps": [
    {
      "label": "1. Monitorar caminho crítico",
      "note": "Compare o caminho previsto mais longo ao portão semana 48; término semana 46 deixa 10 dias úteis de margem.",
      "activeNodes": [
        "cp"
      ]
    },
    {
      "label": "2. Medir variação",
      "note": "Na semana 30, registre previsão semana 38 de cais pronto frente à base semana 36 e recalcule caminhos.",
      "activeNodes": [
        "var"
      ]
    },
    {
      "label": "3. Avaliar compressão",
      "note": "Avalie compressão ou paralelismo só após checar lógica predecessora, recursos, custo e risco de retrabalho.",
      "activeNodes": [
        "comp"
      ]
    },
    {
      "label": "4. Atualizar e comunicar",
      "note": "A previsão é semana 46 frente ao portão semana 48 inalterado; escale se a margem se aproximar de zero.",
      "activeNodes": [
        "upd"
      ]
    }
  ]
}
```

:::predict Um patrocinador exige recuperar duas semanas em lançamento de data fixa. Você considera **execução rápida** (revisão de segurança em paralelo à codificação). Qual compensação deve apontar primeiro?
**Execução rápida** evita custo imediato extra de equipe frente à **compressão**, mas eleva risco de **retrabalho, defeitos e falhas de conformidade**. Documente o risco extra e obtenha aprovação do patrocinador antes.
:::

:::warning Comprima apenas atividades do caminho crítico
Adicionar horas extras ou recursos a uma tarefa com folga ampla gasta dinheiro sem encurtar o término do projeto em um único dia.
:::

### Comunicação honesta de opções de recuperação

Quando atraso no caminho crítico ameaça marco comprometido, apresente alternativas concretas comparando custo extra (**compressão**), risco extra de retrabalho (**execução rápida**), entrega em fases (**redução de escopo**) ou nova data base. Trocas transparentes mantêm confiança e evitam cronogramas inviáveis.

:::exam-lens O que o ECO de julho de 2026 avalia
- Analisar variação pela lógica de rede e comprimentos calculados.
- Acompanhar folga por caminho como bem compartilhado com limites de alerta.
- Precificar opções de recuperação frente ao portão citando custo e risco de qualidade.
- Atualizar semanalmente por realizados mantendo variação base sob controle de mudanças.
:::

## Nota sobre as fontes

O artigo [Scheduling 101 do PMI](https://www.pmi.org/learning/library/schedule-101-basic-best-practices-6701) descreve o caminho mais longo em uma rede de atividades e a necessidade de revisar caminhos com pouca folga. Durações trabalhadas e portão são premissas deste caso. Valide calendários, vínculos, restrições e recursos no cronograma aprovado antes de comprometer nova data.
