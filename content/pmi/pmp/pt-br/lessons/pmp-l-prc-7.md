---
id: pmp-l-prc-7
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-7]
lang: pt-br
title: "Planejar e otimizar a qualidade: requisitos e processos"
summary: "Levante requisitos de qualidade, planeje processos e ferramentas, e execute o plano de qualidade."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["180 questions", "4 hours", "People 33%", "Process 41%"]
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
Um fornecedor de dispositivos médicos lança um painel de relatórios alimentado por instrumentos de laboratório. Hospitais se importam sobretudo com sinalizações de precisão e trilhas de auditoria. Reguladores se importam com registros de calibração e histórico de mudanças. Médicos se importam com o tempo entre coleta da amostra e relatório legível. O primeiro release passa em testes funcionais, mas dois hospitais o rejeitam: sinalizações usam convenção de cor errada e a trilha de auditoria não reconstrói quem alterou um resultado. O líder de qualidade precisa levantar requisitos por parte interessada, planejar processos e ferramentas que peguem falhas antes da aceitação hospitalar e executar o plano como sistema vivo em vez de fase de teste no final.
:::

## Requisitos de qualidade e processos adequados

### Requisitos de qualidade vêm de cada parte interessada separadamente

**Requisitos de qualidade vêm de cada parte interessada separadamente**: requisitos de qualidade definem as características exigidas de um entregável e as normas aplicáveis, levantados por grupo porque cada um avalia atributos diferentes. Hospitais exigem sinalizações de precisão na convenção de cores correta e trilhas completas de auditoria. Reguladores exigem rastreabilidade de calibração e histórico controlado de mudanças. Médicos exigem tempo de resposta em minutos definidos. Fundir tudo em meta genérica de satisfação esconderia cada causa de rejeição, já que cada requisito tem um responsável diferente. Cada requisito registra fonte, norma ou cláusula aplicável, medida e ponto de aceitação, transformando qualidade em critério testável.

Avalie requisitos verificando se cada um traz fonte interessada, norma aplicável e critério mensurável.

### Qualidade é planejada nos processos, não testada só no final

**Qualidade é planejada nos processos, não testada só no final**: planejar qualidade escolhe processos e ferramentas para prevenir defeitos e detectá-los com eficiência: revisões de desenho para convenções de cor, verificação automatizada de trilhas de auditoria, portões de calibração ligados à versão e amostragem de tempo de resposta. Ambas as falhas do painel eram detectáveis cedo por processo, revisão de cores no desenho e testes de reconstrução na construção, a uma fração do custo de rejeição hospitalar. Prevenção custa tempo de análise; detecção custa execução; falha custa confiança hospitalar e multas contratuais.

Avalie o plano verificando se cada requisito principal mapeia a um processo de prevenção ou detecção antes do fim da construção.

### Ferramentas e técnicas combinam com o modo de falha

**Ferramentas e técnicas combinam com o modo de falha**: ferramentas são escolhidas para a falha que tratam. Folhas de verificação quantificam erros de sinalização por clínica. Análise de causa e efeito estrutura por que a reconstrução de auditoria falhou. Gráficos de controle acompanham variação de tempo de resposta por hora. Fluxogramas exibem o caminho de alteração expondo a etapa faltante. O líder resiste a modismos e registra o motivo de cada escolha no plano: esta ferramenta, para este requisito, gerando esta evidência neste portão. Saídas alimentam decisões operacionais concretas em vez de virar arquivo.

Avalie escolhas verificando se cada ferramenta nomeia um modo de falha e a decisão que sua saída informa.

### Executar o plano produz evidência nos portões

**Executar o plano produz evidência nos portões**: executar significa rodar os processos planejados e gerar evidência datada em cada portão: registros de revisão com ações fechadas, resultados de teste de reconstrução de auditoria e assinaturas de calibração ligadas a versões. Revisões contínuas na construção captam desvios cedo e verificações regulatórias checam cláusulas vigentes coletadas no planejamento. O relançamento passa na aceitação hospitalar porque a evidência chega junto à versão, não como promessa futura. Quando um hospital questiona uma alteração meses depois, o registro responde em minutos.

Avalie execução verificando se existe evidência datada por requisito ligada à versão aprovada.

## Qualidade embutida em vez de inspeção tardia

Planeje qualidade para o painel com requisitos por parte interessada, processos, ferramentas e evidência de portão.

1. Levante requisitos por grupo interessado com fonte, norma, medida e ponto de aceitação.
2. Mapeie cada requisito a processos de prevenção e detecção considerando custo por etapa.
3. Selecione ferramentas por modo de falha registrando qual decisão cada saída informa.
4. Integre evidência de portão ao release: revisões fechadas, reconstrução e assinaturas de calibração.
5. Rode revisão de convenção de cores e teste de reconstrução na versão atual registrando achados.
6. Reemita aos hospitais com pacote de evidências ligado à versão exata para aceitação.

```text
evidência de portão do plano de qualidade (extrato)
convenção de cores: revisão de desenho assinada, 2 falhas corrigidas antes da construção
trilha de auditoria: teste de reconstrução 40 de 40 alterações rastreadas, versão 2.1
calibração: registro de portão por instrumento, release bloqueado até completar
tempo de resposta: gráfico de controle por hora, variação ligada à escala noturna
aceitação: hospitais aceitam release com pacote de evidência
```

A evidência mostra qualidade executada durante a construção, não afirmada depois. A revisão achou a cor no desenho onde corrigir custa horas em vez de rejeição hospitalar. O teste de reconstrução comprova auditoria por contagem, não opinião. Ligar evidências à versão 2.1 permite responder dúvidas futuras sobre a compilação exata que gerou o resultado contestado.

| Requisito | Processo | Evidência de portão |
|---|---|---|
| Convenção de cores | Revisão de desenho | Revisão assinada, falhas fechadas |
| Trilha de auditoria | Teste de reconstrução | 40 de 40 rastreadas |
| Calibração | Portão de release | Assinatura por instrumento |

## Armadilhas práticas na entrega

- **Qualidade só no teste final.** Defeitos detectáveis no desenho viram rejeições hospitalares caras.
- **Metas de qualidade misturadas.** Uma meta única esconde critérios específicos que falham na aceitação.
- **Escolher ferramentas por moda.** Gráficos sem modo de falha nem decisão viram arquivo morto.
- **Evidência prometida depois.** Alegações sem registros datados e versão caem na primeira dúvida.
- **Revisões sem fechamento.** Achados ignorados ensinam que portões de qualidade são teatro.

:::predict Uma equipe encontra dezenas de defeitos críticos na aceitação final antes do go-live, atrasando o lançamento em três semanas. Que mudança de qualidade evita repetir isso?
Migre de **inspeção tardia** para **prevenção integrada**: critérios claros de aceitação, testes automatizados unitários e de integração, revisões por pares, portões de integração contínua e auditorias de qualidade contínuas confirmando que os processos são seguidos.
:::

:::warning Grau não é qualidade
**Grau** baixo (conjunto básico de recursos para orçamento enxuto) é aceitável quando acordado antes; **qualidade** baixa (erros, quedas, requisitos falhos) nunca é aceitável em nenhum nível de grau.
:::

### Incorporação da qualidade em entregas iterativas

Em projetos ágeis e híbridos, mantenha a **Definição de Pronto** explícita e inegociável em todo sprint. Regressão automatizada, revisões por pares, varreduras de segurança e testes de acessibilidade pegam defeitos enquanto corrigir custa pouco, protegendo cadência e confiança do cliente.

### Transforme os dois achados de rejeição hospitalar em portões de release

O líder de qualidade precisa converter primeiro os motivos de rejeição em requisitos testáveis independentes. O requisito de sinalização nomeia a convenção aprovada de cores, define o significado de cada estado e cobre acessibilidade e impressão sem ambiguidade. Médicos e representantes hospitalares aprovam tela e relatório modelo antes da implementação. O requisito de auditoria define quais alterações são gravadas, identidade do usuário capturada, carimbo de data/hora, valor anterior mantido e quem consulta o histórico. Obrigações regulatórias de calibração seguem separadas com fonte rastreável; nunca presuma que uma cor certa comprova o resultado subjacente ou sua auditabilidade.

Rastreie cada requisito até processo, teste, dono e evidência. Uma revisão de desenho checa o mapeamento de cores antes de codificar. Uma conta de teste faz alteração controlada e confirma reconstrução de ator, data/hora, valor antigo, novo e motivo exigido. Portões de calibração usam o registro atual de cada instrumento e bloqueiam o release se faltar algum registro obrigatório ou estiver vencido. Se dois hospitais adotarem convenções distintas, resolva com partes interessadas em vez de chutar localmente.

O extrato mostra um portão útil: 40 de 40 alterações rastreadas na versão 2.1 e calibração por instrumento. Esses fatos só sustentam aceitação se os testes cobrirem os caminhos exigidos e apontarem para essa versão exata. Guarde resultados aprovados e falhos, revisor, data, identificador da compilação e desvios aprovados para reprodução independente.

Antes de reemitir, rode a suíte acordada com representantes hospitalares ou delegados autorizados. O portão deve falhar se houver estado obrigatório de cor errado, alteração irreconstruível ou calibração ausente. Um gráfico de turno noturno revela causa para ação de escala, mas não isenta limite contratual individual; corrija e meça novamente após a mudança. Aceitação hospitalar acompanha pacote completo de evidências ligado à versão, nunca promessa posterior.

:::exam-lens O que o ECO de julho de 2026 avalia
- Levantar requisitos por parte interessada com normas e critérios mensuráveis.
- Planejar prevenção e detecção alinhadas ao custo de defeito por etapa.
- Selecionar ferramentas por modo de falha ligadas à decisão que informam.
- Executar com evidência datada de portão ligada à versão aprovada.
:::
