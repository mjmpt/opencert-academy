---
id: itil-l-1.4
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.4]
lang: pt-br
title: "Valor e cocriação de valor"
summary: "Explicar valor, seus componentes e como provedor e consumidor criam valor juntos."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Discover how value is co-created", "Value co-creation"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["A shared understanding of how value is defined and delivered", "Measurable performance and informed decision-making"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisão mensal de relatórios
Uma equipe de análise entregou um painel financeiro que seguia cada linha da especificação original. Três meses depois, gerentes de departamentos ainda exportam números brutos para planilhas privadas, ajustam totais à mão e enviam valores conflitantes ao diretor financeiro horas depois do prazo. A construção passou por todos os testes técnicos, mas a organização quase não obtém valor. É preciso diagnosticar por que cumprir a especificação não produziu valor e como provedor e consumidor criam ou reduzem valor durante o uso real.
:::

## Valor compara benefício percebido com custo e risco

No ITIL Foundation (Version 5), **valor** é o benefício, a utilidade e a importância percebidos de algo, avaliados continuamente em relação a **custo**, **risco**, **experiência** e **sustentabilidade**. Nenhuma saída técnica ou preço de licença comprova valor por si só:

| Componente de valor | Contribuição do provedor | Contribuição do consumidor | O que destrói valor |
|---|---|---|---|
| **Benefício (resultado)** | Recursos confiáveis, cálculos precisos e orientações claras | Usar o painel diretamente para decisões do conselho no prazo | Software correto que ainda deixa o relatório atrasado e sem confiança |
| **Custo** | Desenvolvimento, licenças, hospedagem e capacidade contínua de suporte | Tempo da equipe para aprender, inserir dados e manter hábitos | Licença barata compensada por **25 horas mensais** de conciliação manual em planilhas |
| **Risco** | Controle de defeitos, segurança, disponibilidade de dados e avisos de mudança | Enviar dados de origem no prazo, cumprir aprovações combinadas e relatar defeitos | Entradas tardias ou sem verificação que geram totais financeiros conflitantes no conselho |

## O valor é cocriado no uso, não entregue em uma só direção

A gestão de serviços já não trata o provedor de TI como alguém que entrega uma caixa pronta no balcão. A **cocriação de valor** acontece quando **provedor** e **consumidor** cumprem seus papéis durante o uso real do serviço:

- O **provedor** fornece recursos confiáveis da plataforma, regras transparentes de cálculo, definições documentadas de dados e suporte responsivo na semana de fechamento.
- O **consumidor** envia dados corretos e no prazo, segue procedimentos acordados, participa de verificações rápidas de prontidão e relata divergências em vez de contorná-las em silêncio.

Se a equipe de análise publica um painel impecável, mas gerentes regionais enviam lançamentos atrasados e se recusam a conciliar definições, o valor cai. Se os gerentes enviam dados perfeitos no prazo, mas fórmulas opacas exigem conferência manual dupla, também cai. As duas partes participam do resultado.

A cocriação muda as perguntas de revisão. Em vez de perguntar apenas “a equipe de TI cumpriu a especificação?”, a revisão mensal conjunta verifica:

1. **Os recursos e orientações do provedor atendem ao fluxo real de fechamento?** Confirmar se regras de arredondamento na exportação e origem das fórmulas aparecem no painel, não apenas nas notas técnicas da versão.
2. **Os dados do consumidor chegaram completos e no prazo?** Verificar se gerentes respeitaram o corte **T-2** e usaram códigos de centro de custo compartilhados em vez de mandar correções manuais atrasadas.
3. **Onde a confiança entre as partes se rompeu?** Cada planilha privada exportada do painel marca uma fronteira concreta em que faltou clareza do provedor ou disciplina do consumidor.

## O valor muda com o tempo e não se prova pelo número de acessos

Valor é dinâmico. Uma oferta que trouxe bons resultados no lançamento pode perdê-los em um ano, quando regras de negócio, exigências de conformidade ou rotinas da equipe mudam. Três erros distorcem revisões de valor:

1. **Tratar o business case do lançamento como verdade permanente:** necessidades mudam, regras regulatórias evoluem e a confiabilidade varia. O valor precisa ser revisto periodicamente com resultados, custos e riscos atuais, não presumido com base em uma apresentação aprovada há dois anos.
2. **Confundir muitos acessos com muito valor:** ferramentas corporativas obrigatórias têm tráfego alto mesmo quando usuários não confiam nelas. Muitos acessos junto com planilhas privadas sinalizam **uso cativo**, não criação saudável de valor.
3. **Ignorar trabalho oculto do consumidor no cálculo de custo:** licenças e hospedagem aparecem nas faturas de TI; já as **25 horas mensais** de pessoas da área financeira redigitando e conciliando números ficam escondidas na folha do departamento. A governança deve somar o esforço do provedor e do consumidor para calcular o benefício líquido.

```text
Diagnóstico de valor para relatórios (registro conjunto de provedor e consumidor):
- Resultado-alvo:      um pacote confiável para o conselho, entregue no prazo mensal
- Ações do provedor:   publicar origem das fórmulas, corrigir arredondamento e escalar suporte no fechamento
- Ações do consumidor: cumprir corte T-2 e aposentar planilhas privadas de ajustes
- Prova de valor:      nenhum total divergente e nenhuma planilha paralela por 2 ciclos
```

### Fechar a lacuna de valor na revisão mensal de relatórios

Para transformar conformidade com a especificação em valor comprovado, a pessoa responsável pelo serviço analítico e o diretor financeiro executam uma correção conjunta de dois ciclos:

- **Semana 1 (transparência e arredondamento):** O provedor publica, ao lado de cada métrica do conselho, a origem clicável da fórmula e corrige a diferença de arredondamento na exportação CSV que gerava edições manuais. Cada KPI mostra tabela contábil de origem, horário de atualização e regra de arredondamento na dica da tela. Os gerentes deixam de ter de adivinhar a origem de um subtotal.
- **Semana 2 (disciplina de dados):** Finanças aplica a todas as regiões o corte **T-2** e destaca lançamentos atrasados. Dados de origem ausentes não são confundidos com defeito do painel. Uma analista nomeada verifica o mapeamento de centros de custo antes do fechamento; gerentes usam códigos padronizados em vez de substituições por texto livre.
- **Verificações dos meses 1 e 2:** As duas partes comparam totais do pacote final com o razão oficial e confirmam a retirada das planilhas paralelas de ajustes. O provedor registra tempos de resposta na semana de fechamento; Finanças mede as horas de conciliação poupadas. A pessoa responsável só informa que o valor foi restaurado depois de **dois fechamentos consecutivos** sem conciliação manual.

### Diferenciar opções semelhantes sobre itil-1.4

Questões sobre valor e cocriação costumam contrapor a entrega unilateral de TI à responsabilidade compartilhada:

- Rejeite respostas que encerram a responsabilidade do provedor quando o software atende à especificação inicial. O valor é julgado pelo resultado do consumidor durante o uso real.
- Rejeite acessos, visualizações de página ou economia bruta de licença como prova isolada, sem considerar retrabalho manual, risco e experiência.
- Prefira opções que combinem **ações explícitas do provedor** e **responsabilidades explícitas do consumidor** em torno de um resultado comum.

:::predict Pense antes de conferir: uma nova ferramenta de despesas registra **98 %** de adesão e reduz o gasto com licenças em **15 %**, mas a equipe financeira passa a gastar **40 horas extras por mês** corrigindo recibos classificados incorretamente, pois as categorias confundem os funcionários. O valor total aumentou com clareza?
**Não.** Economia de licença e acesso obrigatório são métricas parciais. Quando se inclui o custo oculto de retrabalho, atrasos de aprovação e experiência ruim, o valor líquido provavelmente caiu até que orientação e prática do consumidor melhorem.
:::

:::warning Erros comuns ao avaliar valor
- **Confundir cumprimento da especificação com valor:** entregar todas as funcionalidades no prazo não cria valor se os consumidores não confiam no resultado.
- **Atribuir 100 % da responsabilidade ao provedor:** ignorar qualidade de dados, prazos e hábitos do consumidor quebra a cocriação.
- **Ocultar custos de trabalho do consumidor:** correções manuais em planilhas são custos reais, mesmo fora da fatura de TI.
- **Comemorar uso obrigatório:** combine acessos com pontualidade dos resultados, taxa de erros e eliminação de contornos.
:::

:::exam-lens ITIL Foundation (Version 5), pontos de verificação de itil-1.4
- Avalie **valor** equilibrando **benefício/resultado** percebido com **custo**, **risco** e **experiência** para provedor e consumidor.
- Identifique explicitamente a **cocriação de valor**: as duas partes precisam contribuir durante o uso real.
- Rejeite lançamento técnico e contagem bruta de acessos como prova isolada de valor contínuo.
:::
