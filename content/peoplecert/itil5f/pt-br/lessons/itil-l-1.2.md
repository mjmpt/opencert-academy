---
id: itil-l-1.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.2]
lang: pt-br
title: "Termos de experiência, estratégia e transformação"
summary: "Explicar experiência, estratégia e transformação e como cada termo muda uma decisão de gestão."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Digital product and service management concepts", "value creation"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisão de governança do programa
O comitê de um programa de ambiente digital revisa um portal de funcionários recém-lançado. A disponibilidade do sistema é de **99,9 %**, mas a presença nos treinamentos caiu e dois departamentos financeiros continuam usando planilhas antigas em paralelo, porque o envio de dados no fechamento do mês parece mais lento e menos claro. Na reunião, uma executiva chama qualquer atualização de software de “transformação”, outra trata a planilha anual de orçamento como “estratégia” e Suporte aponta a frustração dos usuários. Antes de aprovar recursos para a segunda fase, o comitê precisa de definições operacionais precisas que orientem decisões de investimento e desativação.
:::

## Definir experiência, estratégia e transformação com testes observáveis

No ITIL Foundation (Version 5), o vocabulário só é útil quando muda a forma como líderes avaliam evidências e comprometem recursos. Cada termo corresponde a um teste concreto de governança:

| Termo de governança | Definição operacional | Teste concreto | Imitação fraca a rejeitar |
|---|---|---|---|
| **Experiência** | Como o consumidor percebe e avalia uma oferta ao realizar tarefas reais | Tarefas concluídas sem contornos paralelos, instruções claras, confiança na recuperação de falhas | Disponibilidade técnica ou milissegundos para carregar uma página, isoladamente |
| **Estratégia** | Conjunto deliberado de escolhas que direciona recursos finitos para resultados definidos durante um período | Resultado prioritário nomeado, mudança de financiamento **e exclusões explícitas** do que não será feito | Planilha anual de orçamento ou lista de desejos que aprova toda solicitação |
| **Transformação** | Mudança sustentada na forma de criar e entregar valor, abrangendo estrutura, habilidades, tecnologia, parceiros e métricas | Meses de comportamento diário diferente, contornos antigos desativados e resultados melhores estáveis | Trocar uma ferramenta no lançamento e manter hábitos, incentivos e métricas antigos |

## A experiência é avaliada no momento do uso

Disponibilidade técnica e resposta rápida do servidor importam, mas não garantem uma boa experiência. Um portal que carrega em **200 milissegundos**, com rótulos confusos e erros silenciosos, ainda pode frustrar durante o fechamento do mês. Por outro lado, um fluxo um pouco mais lento pode inspirar confiança se as atualizações de estado forem claras, as mensagens explicarem como corrigir o dado e o suporte estiver disponível na semana de fechamento.

A experiência inclui três momentos práticos:

- **Clareza antes da ação:** A pessoa da área financeira identifica rapidamente campos obrigatórios, prazo de envio e destino do valor informado?
- **Confiança durante a execução:** O portal confirma o recebimento com carimbo de data e ID de referência, em vez de ficar carregando ou apagar linhas não salvas?
- **Suporte durante a recuperação:** Quando surge um erro inesperado no **dia 28 do mês**, a pessoa consegue ajuda competente antes do prazo do relatório?

Trate **contornos de processo** como evidência objetiva da experiência. Se funcionários mantêm planilhas paralelas junto ao sistema oficial, estão sinalizando que o caminho oficial custa tempo, clareza ou confiança. Interpretar isso como teimosia ou exigir conformidade por memorandos oculta lacunas reais de projeto e suporte.

## Estratégia exige escolhas e exclusões explícitas

Um orçamento permite executar uma estratégia, mas não é uma estratégia por si só. Da mesma forma, uma apresentação com **doze** prioridades desejáveis e sem renúncias não orienta decisões quando Engenharia e Suporte atingem limites de capacidade. Uma estratégia real declara:

1. **O resultado escolhido** e o período definido, descritos em termos de negócio mensuráveis, não pelo nome de uma ferramenta.
2. **As prioridades financiadas** que recebem primeiro a equipe escassa, capacidade de fornecedores e atenção executiva.
3. **As exclusões deliberadas:** o que será adiado, deixará de receber recursos ou será desativado quando os objetivos competirem.

Teste qualquer documento estratégico perguntando o que deixa de ser feito. Se nada foi excluído ou repriorizado, o documento é um catálogo de atividades, não uma escolha estratégica. Na revisão do portal, adiar por **dois trimestres** os portais iniciais personalizados de cada departamento libera capacidade de Engenharia para corrigir a validação guiada e formar uma escala de suporte durante o fechamento mensal. Sem essa exclusão, a equipe divide horas entre cinco portais personalizados, enquanto o fluxo central continua quebrado.

## Transformação muda o padrão operacional, não apenas o software

Substituir um portal antigo por uma ferramenta SaaS mais recente e manter as mesmas cadeias de aprovação, silos de equipe e métricas de atividade é uma **atualização técnica**, não uma **transformação**. Uma transformação real altera funções, habilidades, fluxos, regras para parceiros, incentivos e medidas em conjunto, para que hábitos antigos não reconstruam o mesmo gargalo no software novo.

Para o portal dos funcionários representar uma transformação real, várias mudanças precisam se sustentar juntas:

- **Estrutura e funções:** substituir filas de ajuda isoladas por uma pessoa responsável pelo serviço do portal entre departamentos, responsável pela conclusão do fechamento mensal.
- **Habilidades e comportamentos:** treinar a equipe financeira no fluxo guiado e orientar analistas de suporte a resolver bloqueios do fechamento, em vez de apenas redefinir senhas.
- **Processos e fluxos:** trocar aprovações por e-mail em várias etapas por validação automática e um único estado de envio auditável.
- **Métricas e incentivos:** deixar de usar volume de tickets fechados como KPI principal e gerir o serviço pela conclusão correta na primeira tentativa e pela eliminação de planilhas paralelas.

Só quando essas mudanças conectadas durarem por vários ciclos operacionais, demonstradas aqui por **três fechamentos mensais consecutivos** sem planilhas paralelas, o comitê poderá confirmar que a transformação ocorreu.

```text
Registro de decisão do comitê (revisão Q2 do ambiente de trabalho):
- Evidência de experiência: 2 departamentos mantêm planilhas paralelas apesar de 99,9 % de disponibilidade
- Resultado estratégico: um fluxo confiável no portal para fechar o mês em 2 trimestres
- Prioridade financiada: validação guiada das tarefas + suporte ao vivo no fechamento mensal
- Exclusão explícita: portais iniciais personalizados adiados até o fluxo central ser confiável
- Prova de transformação: planilhas paralelas eliminadas e zero abandono no fechamento por 3 ciclos consecutivos
```

### Verificar o financiamento da segunda fase com os três testes

Antes de liberar o dinheiro da segunda fase, a pessoa responsável pelo serviço avalia três verificações ligadas ao registro de decisão Q2:

1. **Experiência:** Observar **cinco** envios reais do fechamento com funcionários dos dois departamentos atrasados. Confirmar se as orientações de validação evitam erros sem que as pessoas recorram a planilhas privadas de cálculo.
2. **Estratégia:** Verificar se os portais iniciais personalizados permanecem visivelmente adiados segundo a exclusão explícita, concentrando horas de Engenharia em validação guiada e suporte de fechamento.
3. **Transformação:** Acompanhar a eliminação das planilhas, a conclusão dos treinamentos e a taxa de envios corretos na primeira tentativa durante **três ciclos mensais consecutivos** antes de declarar que o padrão operacional mudou.

Se a disponibilidade continuar em **99,9 %**, mas as planilhas paralelas permanecerem, o comitê considera a transformação incompleta e segura a expansão da segunda fase. Métricas do lançamento não bastam para declarar vitória.

### Diferenciar opções semelhantes sobre itil-1.2

Questões sobre esses três termos costumam contrapor uma métrica superficial a uma falha mais profunda de governança:

- Avalie **experiência** por conclusão de tarefas, clareza, confiança e ausência de contornos, não apenas por tempo de resposta ou disponibilidade.
- Defina **estratégia** por escolhas, prioridades de recursos e **exclusões explícitas**, não pela aprovação de toda solicitação em uma planilha de orçamento.
- Trate **transformação** como mudança sustentada, ao longo de vários ciclos, em pessoas, estrutura, fluxos, tecnologia, parceiros e métricas, não como uma migração de software em um dia.

:::predict Pense antes de conferir: uma organização substitui sua ferramenta antiga de tickets de ITSM por uma plataforma moderna na nuvem em **seis semanas**, mantendo os mesmos gargalos de aprovação, transferências entre departamentos e KPIs de volume de tickets. No dia do go-live, o patrocinador declara “transformação digital concluída”. Isso atende à definição de transformação do ITIL?
**Não.** Trocar a ferramenta sem mudar estrutura operacional, habilidades, fluxos, incentivos e medidas é uma mudança ou atualização tecnológica. A transformação só se comprova quando o padrão de criação de valor muda e permanece diferente ao longo do tempo.
:::

:::warning Armadilhas comuns do conselho sobre esses três termos
- **Confundir disponibilidade técnica com experiência:** disponibilidade mede uma saída do sistema; experiência inclui confiança, clareza e recuperação em tarefas reais.
- **Tratar uma lista orçamentária como estratégia:** financiamento sem prioridade e exclusão explícitas põe equipes em disputa pelos mesmos recursos escassos.
- **Declarar transformação no lançamento:** o go-live comprova entrega de uma mudança; comportamento sustentado e contornos eliminados comprovam transformação.
- **Ignorar planilhas paralelas:** contornos não oficiais são forte evidência de que a experiência oficial falha sob pressão.
:::

:::exam-lens ITIL Foundation (Version 5), pontos de verificação de itil-1.2
- Avalie cada afirmação sobre **experiência** por tarefas reais, julgamento do usuário e presença ou ausência de contornos.
- Reconheça **estratégia** por prioridade explícita, direcionamento de recursos e **exclusão deliberada** de solicitações concorrentes.
- Diferencie troca pontual de ferramenta de **transformação**, que muda estrutura, habilidades, tecnologia, parceiros e métricas de forma sustentável.
:::
